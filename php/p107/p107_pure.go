//go:build !arm64 && !amd64

package p107

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p106"
	"math"
	"unsafe"
)

func Fn137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, c, P, Q, aR, v, aS, aT, R, S, aU, r, s, w, T int32
	var aV, U, aW, aX, V, W, X, Y, Z, aa, ab, aY, aZ, x, a0, y int32
	var a1, i, a2, a3, b, a4, z, ac, ad, a5, a6, a7, A, a8, a9, ae int32
	var af, B, ba, ag, C, ah, t, bb, bc, bd, be, ai, aj, ak, al, D int32
	var bf, d, j, am, an, e, bg, g, bh, bi, k, bj, bk, l, bl, bm int32
	var ao, bn, bo, E, ap, f, aq, bp, bq, br, bs, n, bt, bu, h, bv int32
	var ar, as, bw, bx, F, by int32
	var at, au, av, bz, G, H, aw, ax, ay, az, aA, I, aB, aC, aD, o int64
	var bA, bB, aE, bC, J, bD, bE, aF, aG, aH, aI, aJ, aK, aL, bF, bG int64
	var bH, bI, bJ, aM, aN, u, K, L, bK, N, aO, aP, aQ, bL, O, bM int64
	var bN, bO, bP, bQ, bR, bS int64
	_ = a2
	p = 0
	q = m.G0
	c = q + -64
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P-3) <= 4294967293 {
		goto m
	}
	v = l0 + 48
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS == 6 {
		goto n
	}
	R = 1
	S = Fn9547(m, v, R)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if S != 0 {
		r = S
		goto e
	}
	V = v
	W = 4
	X = R
o:
	Y = 9
	Z = V
	aa = W
	ab = X
p:
	Fn9530(m, Y, ab, 0, aa, Z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return
c:
	b = Fn324(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if l2 != 0 {
		goto q
	}
	A = Fn122(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	bG = int64(*(*int32)(unsafe.Add(a, uint32(c)+60)))
	Fn347(m, b, bG)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = A
r:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bH)
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(bI)
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(bJ)
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(aM)
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_wrap_i64(aN) - 1
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.I32_wrap_i64(u) - 1900
	K = base.I64_rem_s(u, int64(100))
	L = base.I64_rem_s(u, int64(400))
	if u&3 == 0 {
		goto s
	}
t:
	B = 9367408
f:
	bK = int64(*(*int32)(unsafe.Add(a, uint32(B+base.I32_wrap_i64(aN)<<2))))
	N = 63
	aO = K>>(uint(N)%64)&100 + K
	ba = base.I32_div_u_s(base.I32_wrap_i64(L>>(uint(N)%64)&400+L)&65535, int32(100))
	aP = 7
	aQ = base.I64_rem_s(bK+(aM+aO+int64(uint64(aO)>>2)-base.I64_extend_i32_u(ba<<1))+6, aP)
	bL = aQ>>(uint(N)%64)&aP + aQ
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(bL)
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if O&3 == 0 {
		goto u
	}
v:
	C = 9367152
g:
	bQ = int64(*(*int32)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(bM)<<2))))
	bR = bN + bQ - 1
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(bR)
	if l2 != 0 {
		goto w
	}
	bS = int64(*(*int32)(unsafe.Add(a, uint32(c)+60)))
	t = Fn315(m, bS, ae)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ai = bc
	aj = bd
	ak = t
	al = be
x:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = al
	D = Fn9478(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	d = D
	j = 256
	am = -5
y:
	an = d + 16
	e = Fn27858(m, an, j, r+16, q+-56)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if e&j == e {
		goto z
	}
	f = d
	aq = j
A:
	Fn325(m, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if l2 == 0 {
		goto B
	}
C:
	if e == 0 {
		goto h
	}
	if aq == e {
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if br&64 != 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs != 1 {
		goto i
	}
	n = Fn9495(m, f, 1, e, 24)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bu & -513
	F = n
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto b
D:
	*(*uint32)(unsafe.Add(a, uint32(c)+60)) = uint32(bz)
	goto c
E:
	bz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	goto D
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a0 == 0 {
		goto k
	}
	if x == 0 {
		goto c
	}
	y = q + -56
	a1 = m.G0
	i = a1 - 16
	m.G0 = i
	if y != 0 {
		goto F
	}
G:
	m.G0 = i + 16
	goto E
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aZ != 0 {
		goto c
	}
	goto k
m:
	Q = 1
	Fn9529(m, Q, 2)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		Y = Q
		Z = p
		aa = p
		ab = p
		goto p
	}
a:
	return
e:
	s = 1
	if P == s {
		x = s
		goto d
	}
	w = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T != 4 {
		goto I
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aV
	x = 0
	goto d
n:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	r = aT
	goto e
J:
	U = 2
	aW = Fn9553(m, w, q+-4, U)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto H
	}
	V = w
	W = s
	X = U
	goto o
I:
	if T != 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	x = s
	goto d
F:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	a2 = Fn27780(m, 0, 1000, i+8)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(i)+8))
	au = 1000000000
	av = base.I64_div_u_s(at, au)
	*(*int64)(unsafe.Add(a, uint32(y))) = av
	a3 = base.I32_div_u_s(base.I32_wrap_i64(at-av*au), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(a3)
	goto G
q:
	G = int64(*(*int32)(unsafe.Add(a, uint32(c)+60)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	H = 86400
	aw = base.I64_div_s(G, H)
	ax = G - aw*H
	ay = ax >> 63
	az = ay&H + ax
	ac = base.I32_wrap_i64(az)
	ad = 60
	a5 = base.I32_rem_u_s(ac, ad)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(a5)
	a6 = base.I32_div_u_s(ac, int32(3600))
	aA = base.I64_extend_i32_u(a6)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	a7 = base.I32_div_s(base.I32_wrap_i64(aA*4294963696+az), ad)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(a7)
	I = aw + ay
	aB = I + 719468
	if I < -719468 {
		goto K
	}
	aC = aB
L:
	aD = base.I64_div_s(aC, int64(146097))
	o = aD*-146097 + aB
	bA = base.I64_div_u_s(o, int64(36524))
	bB = base.I64_div_u_s(o, int64(146096))
	aE = 1460
	bC = base.I64_div_u_s(o, aE)
	J = o + bA - (bB + bC)
	bD = base.I64_div_u_s(J, aE)
	bE = base.I64_div_u_s(J, int64(36500))
	aF = base.I64_div_u_s(J, int64(365))
	aG = o - bD + bE + aF*-365
	aH = aG*5 + 2
	if uint64(aH) < 1530 {
		goto M
	}
	aI = -9
N:
	aJ = 153
	aK = base.I64_div_u_s(aH, aJ)
	aL = aI + aK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	bF = base.I64_div_u_s(aK*aJ+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG - bF + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(base.B2i32(aL < 3)) + (aF + aD*400)
	ae = 0
	goto r
K:
	aC = I + 573372
	goto L
M:
	aI = 3
	goto N
s:
	af = 9367344
	if K != 0 {
		B = af
		goto f
	}
	if L == 0 {
		B = af
		goto f
	}
	goto t
u:
	ag = 9367088
	bO = base.I64_rem_s(O, int64(100))
	if bO != 0 {
		C = ag
		goto g
	}
	bP = base.I64_rem_s(O, int64(400))
	if bP == 0 {
		C = ag
		goto g
	}
	goto v
w:
	ah = 0
	ai = 9026568
	aj = ah
	ak = p
	al = ah
	goto x
z:
	g = j << 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bh&64 != 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if bi != 1 {
		goto l
	}
	k = Fn9495(m, d, 1, g, 24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bk & -513
	E = k
O:
	ap = am + 1
	if ap != 0 {
		d = E
		j = g
		am = ap
		goto y
	}
	f = E
	aq = g
	goto A
l:
	l = Fn9490(m, g|24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = bm + 1
	if ao != 0 {
		goto P
	}
Q:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bn&64 == 0 {
		goto R
	}
S:
	E = l
	goto O
P:
	base.MemoryCopy(m, l+16, an, ao)
	goto Q
R:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bo - 1
	goto S
B:
	Fn333(m, ak)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto C
h:
	Fn9443(m, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	h = Fn9490(m, e&-8+24)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ar = e + 1
	if ar != 0 {
		goto T
	}
U:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bw&64 != 0 {
		F = h
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bx - 1
	F = h
	goto j
T:
	as = 16
	base.MemoryCopy(m, h+as, f+as, ar)
	goto U
}
func Fn354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dU, f, dV, dW, dX, dY, dZ, d0, d1, b, d2, bf, bg, g, h, d3 int32
	var d4, d5, d6, d7, d8, d9, d, e, ea, eb, ar, ec, q, bh, ed, ee int32
	var ef, bi, eg, eh, ei, ej, ek, el, em, I, bj, as, en, u, eo, ep int32
	var eq, er, v, es, et, eu, ev, bk, bl, at, bm, bn, ew, bo, bp, bq int32
	var o, ex, br, au, ey, ez, bs, av, eA, eB, eC, eD, aw, bt, bu, ax int32
	var eE, J, bv, eF, bw, K, bx, by, bz, ay, eG, L, bA, eH, bB, N int32
	var eI, eJ, c, eK, bC, i, j, eL, eM, eN, eO, eP, eQ, eR, k, l int32
	var eS, eT, az, eU, r, bD, eV, eW, eX, bE, eY, eZ, e0, e1, e2, e3 int32
	var e4, O, bF, aA, e5, w, e6, e7, e8, e9, x, fa, fb, fc, fd, bG int32
	var bH, fe, p, ff, bI, aB, fg, fh, bJ, aC, n int32
	var bK, bL, bM, bN, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, bO, bP, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, bQ, bR, f4, f5, P, f6, f7, f8, f9, aD int64
	var bS, bT, aE, ga, bU, gb, bV, bW, Q, gc, bX, aF, bY, bZ, R, b0 int64
	var b1, gd, b2, ge, y, gf, b3, aG, b4, b5, S, b6, b7, gg, b8, gh int64
	var z, gi, b9, aH, ca, cb, T, cc, cd, gj, ce, gk, A, gl, cf, aI int64
	var cg, ch, U, ci, cj, gm, V, gn, ck, aJ, cl, cm, W, cn, co, gp int64
	var cp, X, aK, cq, cr, cs, aL, B, ct, cu, cv, cw, aM, aN, Y, Z int64
	var C, aa, cx, cy, gq, gr, aO, cz, cA, gs, aP, cB, aQ, cC, cD, aR int64
	var aS, ab, gt, gu, cE, gv, aT, aU, cF, s, gw, cG, aV, cH, cI, ac int64
	var cJ, cK, gx, gy, gz, gA, gB, gC, gD, cL, cM, ad, aW, gE, gF, gG int64
	var cN, gH, gI, gJ, cO, cP, gK, cQ, cR, cS, cT, gL, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, hb, hc, hd, he, cU, cV, hf, hg, hh, hi, hj int64
	var hk, hl, hm, hn, ho, aX, hp, cW, cX, hq, hr, hs, ht, hu, hv, hw int64
	var hx, hy, hz, hA, cY, cZ, hB, hC, ae, hD, c0, aY, c1, c2, af, c3 int64
	var c4, hE, c5, hF, D, hG, c6, aZ, c7, c8, ag, c9, da, hH, db, hI int64
	var E, hJ, dc, a0, dd, de, ah, df, dg, hK, dh, hL, F, hM, di, a1 int64
	var dj, dk, ai, dl, dm, hN, aj, hO, dn, a2, do, dp, ak, dq, dr, hP int64
	var ds, al, a3, dt, du, dv, a4, G, dw, dx, dy, dz, a5, a6, am, an int64
	var H, ao, dA, dB, hQ, hR, a7, dC, dD, hS, a8, dE, a9, dF, dG, ba int64
	var bb, ap, hT, hU, dH, hV, bc, bd, dI, t, hW, dJ, be, dK, dL, aq int64
	var dM, dN, hX int64
	var hY, hZ, dO, dP, dQ, h0, h1, dR, dS, dT float64
	_, _ = en, e5
	dU = m.G0
	f = dU - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if dV != 3 {
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if dW != 3 {
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = Fn28015(m, dY, d0)
	a = m.M
	if d1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l1
	b = Fn328(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bf = f + 28
	bg = f + 24
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	h = *(*int32)(unsafe.Add(a, uint32(bf)))
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+216))
	if d3 != 3 {
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+216))
	if d4 != 3 {
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = Fn28015(m, d6, d8)
	a = m.M
	if d9 != 0 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(h)))
	bL = *(*int64)(unsafe.Add(a, uint32(g)))
	if bL < bK {
		goto b
	}
	if bK != bL {
		goto c
	}
	bM = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if bN < bM {
		goto b
	}
	if bM != bN {
		goto c
	}
	fi = *(*int64)(unsafe.Add(a, uint32(h)+16))
	fj = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if fj < fi {
		goto b
	}
	fk = *(*int64)(unsafe.Add(a, uint32(h)+16))
	fl = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if fk == fl {
		goto y
	}
z:
	fo = *(*int64)(unsafe.Add(a, uint32(h)+16))
	fp = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if fo != fp {
		goto p
	}
	fq = *(*int64)(unsafe.Add(a, uint32(h)+24))
	fr = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if fq != fr {
		goto p
	}
	fs = *(*int64)(unsafe.Add(a, uint32(h)+32))
	ft = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if ft < fs {
		goto b
	}
p:
	fu = *(*int64)(unsafe.Add(a, uint32(h)+16))
	fv = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if fu != fv {
		goto h
	}
	fw = *(*int64)(unsafe.Add(a, uint32(h)+24))
	fx = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if fw != fx {
		goto h
	}
	fy = *(*int64)(unsafe.Add(a, uint32(h)+32))
	fz = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if fy != fz {
		goto h
	}
	fA = *(*int64)(unsafe.Add(a, uint32(h)+40))
	fB = *(*int64)(unsafe.Add(a, uint32(g)+40))
	if fB < fA {
		goto b
	}
h:
	fC = *(*int64)(unsafe.Add(a, uint32(h)+16))
	fD = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if fC != fD {
		goto c
	}
	fE = *(*int64)(unsafe.Add(a, uint32(h)+24))
	fF = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if fE != fF {
		goto c
	}
	fG = *(*int64)(unsafe.Add(a, uint32(h)+32))
	fH = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if fG != fH {
		goto c
	}
	fI = *(*int64)(unsafe.Add(a, uint32(h)+40))
	fJ = *(*int64)(unsafe.Add(a, uint32(g)+40))
	if fI != fJ {
		goto c
	}
	fK = *(*int64)(unsafe.Add(a, uint32(h)+48))
	fL = *(*int64)(unsafe.Add(a, uint32(g)+48))
	if fL < fK {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fO = *(*int64)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fP = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fO - fP
	fQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	fR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fQ - fR
	fS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	fT = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fS - fT
	fU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	fV = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fU - fV
	ea = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	fW = *(*int64)(unsafe.Add(a, uint32(d)+32))
	fX = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fW - fX
	fY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	fZ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fY - fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	f1 = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f0 - f1
	ar = 0
	ec = m.G0
	q = ec - 16
	m.G0 = q
	bh = *(*int32)(unsafe.Add(a, uint32(e)+216))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+216))
	if bh != ed {
		I = ar
		goto i
	}
	switch bh - 1 {
	case 0, 1:
		goto A
	case 2:
		goto B
	default:
		I = ar
	}
i:
	bj = I
C:
	if bj != 0 {
		goto D
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(e)+176))
	f5 = *(*int64)(unsafe.Add(a, uint32(d)+176))
	dO = base.F64_abs(base.F64_div(base.F64_convert_i64_s(f4-f5), float64(86400)))
	dP = float64(2.147483647e+09)
	if base.F64_le(dO, dP) != 0 {
		goto E
	}
	dQ = dP
F:
	bl = base.I32_trunc_sat_f64_s(dQ)
G:
	m.G0 = q + 16
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_s(bl)
	at = eb - ea
	bm = 3600
	bn = base.I32_div_s(at, bm)
	ew = base.I32_div_s(base.I32_extend16_s(at-bn*bm), int32(60))
	P = base.I64_extend_i32_s(at)
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f6 = *(*int64)(unsafe.Add(a, uint32(d)+176))
	f7 = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if f6 < f7 {
		goto H
	}
	bq = bo
I:
	bV = base.I64_extend16_s(base.I64_extend_i32_u(ew))
	bW = base.I64_extend_i32_s(bn)
	if bq != 0 {
		goto J
	}
	o = d
K:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if Q < 0 {
		goto L
	}
	R = Q
M:
	if 1000000 <= R {
		goto N
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+40))
	y = ge
O:
	if y < 0 {
		goto P
	}
	S = y
Q:
	if 60 <= S {
		goto R
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	z = gh
S:
	if z < 0 {
		goto T
	}
	T = z
U:
	if 60 <= T {
		goto V
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	A = gk
W:
	if A < 0 {
		goto X
	}
	U = A
Y:
	if 24 <= U {
		goto Z
	}
aa:
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if V < 0 {
		goto ab
	}
	W = V
ac:
	if 12 <= W {
		goto ad
	}
ae:
	cp = *(*int64)(unsafe.Add(a, uint32(o)))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+68))
	X = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if X <= 0 {
		goto af
	}
	aL = cp
	B = X
ag:
	if 13 <= B {
		goto ah
	}
	aM = aL
	aN = B
ai:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if ex != 0 {
		goto aj
	}
	if 0 <= Z {
		s = Y
		goto q
	}
	cB = aM
	aQ = aN
	cC = Y
	cD = Z
ak:
	aR = aQ - 1
	ez = base.B2i32(aR <= 0)
	if aR <= 0 {
		goto al
	}
	aS = aR
am:
	ab = cB - base.I64_extend_i32_u(ez)
	if ab&3 == 0 {
		goto an
	}
ao:
	av = 9750304
r:
	cE = cC - 1
	gv = int64(*(*int32)(unsafe.Add(a, uint32(av+base.I32_wrap_i64(aS)<<2))))
	aT = cD + gv
	if aT < 0 {
		cB = ab
		aQ = aS
		cC = cE
		cD = aT
		goto ak
	}
	aU = cE
	cF = aT
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	s = aU
q:
	if s < 0 {
		goto aq
	}
	ac = s
ar:
	if 12 <= ac {
		goto as
	}
at:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+68))
	switch eA {
	case 0:
		goto au
	case 1:
		goto av
	default:
	}
s:
	cN = *(*int64)(unsafe.Add(a, uint32(d)+176))
	gH = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if cN-gH < 86400 {
		n = b
		goto a
	}
	gI = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	by = f + 20
	bz = f + 8
	ay = 0
	eG = m.G0
	L = eG - 16
	m.G0 = L
	if bx == ay {
		N = ay
		goto j
	}
	bA = Fn314(m, bx, cN-gI, L+8)
	a = m.M
	if bA == 0 {
		N = ay
		goto j
	}
	if by != 0 {
		goto aw
	}
ax:
	bB = 1
	if bz == 0 {
		N = bB
		goto j
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(bz))) = gJ
	N = bB
j:
	m.G0 = L + 16
	if N == 0 {
		n = b
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(d)+176))
	cP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if cP <= cO {
		n = b
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cO < cP-base.I64_extend_i32_s(eI-eJ) {
		n = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24
	gK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gK - 1
	n = b
a:
	m.G0 = f + 32
	return n
f:
	c = Fn328(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	bC = f + 4
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(bC)))
	eL = *(*int32)(unsafe.Add(a, uint32(j)+216))
	if eL != 3 {
		goto k
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)+216))
	if eM != 3 {
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)+64))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(i)+64))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = Fn28015(m, eO, eQ)
	a = m.M
	if eR != 0 {
		goto k
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(j)))
	cR = *(*int64)(unsafe.Add(a, uint32(i)))
	if cR < cQ {
		goto d
	}
	if cQ != cR {
		goto e
	}
	cS = *(*int64)(unsafe.Add(a, uint32(j)+8))
	cT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if cT < cS {
		goto d
	}
	if cS != cT {
		goto e
	}
	gL = *(*int64)(unsafe.Add(a, uint32(j)+16))
	gM = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if gM < gL {
		goto d
	}
	gN = *(*int64)(unsafe.Add(a, uint32(j)+16))
	gO = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if gN == gO {
		goto ay
	}
az:
	gR = *(*int64)(unsafe.Add(a, uint32(j)+16))
	gS = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if gR != gS {
		goto t
	}
	gT = *(*int64)(unsafe.Add(a, uint32(j)+24))
	gU = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if gT != gU {
		goto t
	}
	gV = *(*int64)(unsafe.Add(a, uint32(j)+32))
	gW = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if gW < gV {
		goto d
	}
t:
	gX = *(*int64)(unsafe.Add(a, uint32(j)+16))
	gY = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if gX != gY {
		goto l
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(j)+24))
	g0 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if gZ != g0 {
		goto l
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	g2 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if g1 != g2 {
		goto l
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	g4 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	if g4 < g3 {
		goto d
	}
l:
	g5 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	g6 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if g5 != g6 {
		goto e
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	g8 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if g7 != g8 {
		goto e
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	ha = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if g9 != ha {
		goto e
	}
	hb = *(*int64)(unsafe.Add(a, uint32(j)+40))
	hc = *(*int64)(unsafe.Add(a, uint32(i)+40))
	if hb != hc {
		goto e
	}
	hd = *(*int64)(unsafe.Add(a, uint32(j)+48))
	he = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if he < hd {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	hh = *(*int64)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hi = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = hh - hi
	hj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	hk = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hj - hk
	hl = *(*int64)(unsafe.Add(a, uint32(k)+16))
	hm = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hl - hm
	hn = *(*int64)(unsafe.Add(a, uint32(k)+24))
	ho = *(*int64)(unsafe.Add(a, uint32(l)+24))
	aX = hn - ho
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	eS = *(*int32)(unsafe.Add(a, uint32(l)+216))
	if eS != 3 {
		goto aA
	}
	cX = aX
aB:
	eT = *(*int32)(unsafe.Add(a, uint32(k)+216))
	if eT != 3 {
		goto aC
	}
aD:
	hr = *(*int64)(unsafe.Add(a, uint32(k)+32))
	hs = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hr - hs
	ht = *(*int64)(unsafe.Add(a, uint32(k)+48))
	hu = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ht - hu
	hv = int64(*(*int32)(unsafe.Add(a, uint32(l)+56)))
	hw = *(*int64)(unsafe.Add(a, uint32(k)+40))
	hx = *(*int64)(unsafe.Add(a, uint32(l)+40))
	hy = int64(*(*int32)(unsafe.Add(a, uint32(k)+56)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hv + (hw - (hx + hy))
	az = 0
	eU = m.G0
	r = eU - 16
	m.G0 = r
	bD = *(*int32)(unsafe.Add(a, uint32(l)+216))
	eV = *(*int32)(unsafe.Add(a, uint32(k)+216))
	if bD != eV {
		O = az
		goto m
	}
	switch bD - 1 {
	case 0, 1:
		goto aE
	case 2:
		goto aF
	default:
		O = az
	}
m:
	bF = O
aG:
	if bF != 0 {
		goto aH
	}
	hB = *(*int64)(unsafe.Add(a, uint32(l)+176))
	hC = *(*int64)(unsafe.Add(a, uint32(k)+176))
	dR = base.F64_abs(base.F64_div(base.F64_convert_i64_s(hB-hC), float64(86400)))
	dS = float64(2.147483647e+09)
	if base.F64_le(dR, dS) != 0 {
		goto aI
	}
	dT = dS
aJ:
	bH = base.I32_trunc_sat_f64_s(dT)
aK:
	m.G0 = r + 16
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_s(bH)
	fe = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if fe != 0 {
		goto aL
	}
	p = k
aM:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if ae < 0 {
		goto aN
	}
	af = ae
aO:
	if 1000000 <= af {
		goto aP
	}
	hF = *(*int64)(unsafe.Add(a, uint32(c)+40))
	D = hF
aQ:
	if D < 0 {
		goto aR
	}
	ag = D
aS:
	if 60 <= ag {
		goto aT
	}
	hI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	E = hI
aU:
	if E < 0 {
		goto aV
	}
	ah = E
aW:
	if 60 <= ah {
		goto aX
	}
	hL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	F = hL
aY:
	if F < 0 {
		goto aZ
	}
	ai = F
a0:
	if 24 <= ai {
		goto a1
	}
a2:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aj < 0 {
		goto a3
	}
	ak = aj
a4:
	if 12 <= ak {
		goto a5
	}
a6:
	ds = *(*int64)(unsafe.Add(a, uint32(p)))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+68))
	al = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if al <= 0 {
		goto a7
	}
	a4 = ds
	G = al
a8:
	if 13 <= G {
		goto a9
	}
	a5 = a4
	a6 = G
ba:
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if ff != 0 {
		goto bb
	}
	if 0 <= an {
		t = am
		goto u
	}
	dE = a5
	a9 = a6
	dF = am
	dG = an
bc:
	ba = a9 - 1
	fh = base.B2i32(ba <= 0)
	if ba <= 0 {
		goto bd
	}
	bb = ba
be:
	ap = dE - base.I64_extend_i32_u(fh)
	if ap&3 == 0 {
		goto bf
	}
bg:
	aC = 9750304
v:
	dH = dF - 1
	hV = int64(*(*int32)(unsafe.Add(a, uint32(aC+base.I32_wrap_i64(bb)<<2))))
	bc = dG + hV
	if bc < 0 {
		dE = ap
		a9 = bb
		dF = dH
		dG = bc
		goto bc
	}
	bd = dH
	dI = bc
bh:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dI
	t = bd
u:
	if t < 0 {
		goto bi
	}
	aq = t
bj:
	if 12 <= aq {
		goto bk
	}
bl:
	n = c
	goto a
o:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(bg))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g
	goto c
g:
	bO = *(*int64)(unsafe.Add(a, uint32(h)+176))
	bP = *(*int64)(unsafe.Add(a, uint32(g)+176))
	if bP < bO {
		goto b
	}
	if bO != bP {
		goto c
	}
	fM = *(*int64)(unsafe.Add(a, uint32(h)+48))
	fN = *(*int64)(unsafe.Add(a, uint32(g)+48))
	if fM <= fN {
		goto c
	}
	goto b
y:
	fm = *(*int64)(unsafe.Add(a, uint32(h)+24))
	fn = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if fn < fm {
		goto b
	}
	goto z
B:
	ei = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+64))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = Fn28015(m, ej, el)
	a = m.M
	if em != 0 {
		I = ar
		goto i
	}
	I = 1
	goto i
A:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+68))
	bi = 3600
	eg = *(*int32)(unsafe.Add(a, uint32(d)+56))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bj = base.B2i32(ee+ef*bi == eg+eh*bi)
	goto C
D:
	as = Fn326(m, e, d)
	a = m.M
	en = base.B2i32(as < 0)
	if as < 0 {
		goto bm
	}
	u = d
bn:
	eo = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eq = *(*int32)(unsafe.Add(a, uint32(u)+40))
	er = *(*int32)(unsafe.Add(a, uint32(u)+48))
	Fn336(m, eo, ep, eq, er, q+8)
	a = m.M
	if as < 0 {
		goto bo
	}
	v = e
bp:
	es = *(*int32)(unsafe.Add(a, uint32(v)+24))
	et = *(*int32)(unsafe.Add(a, uint32(v)+32))
	eu = *(*int32)(unsafe.Add(a, uint32(v)+40))
	ev = *(*int32)(unsafe.Add(a, uint32(v)+48))
	Fn336(m, es, et, eu, ev, q)
	a = m.M
	f2 = Fn342(m, e)
	a = m.M
	f3 = Fn342(m, d)
	a = m.M
	bQ = f2 - f3
	bR = bQ >> 63
	bk = base.I32_wrap_i64(bQ ^ bR - bR)
	hY = *(*float64)(unsafe.Add(a, uint32(q)))
	hZ = *(*float64)(unsafe.Add(a, uint32(q)+8))
	bl = bk - base.B2i32(0 < bk)&base.F64_lt(hY, hZ)
	goto G
bm:
	u = e
	goto bn
bo:
	v = d
	goto bp
E:
	dQ = dO
	goto F
H:
	bp = 1 - bo
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aD = 60
	bS = f8 - P + f9*aD
	bT = bS >> 63
	aE = bS ^ bT - bT
	ga = base.I64_rem_s(aE, aD)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ga
	bU = base.I64_div_s(aE, int64(3600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	gb = base.I64_div_s(bU*-3600+aE, aD)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb
	bq = bp
	goto I
J:
	o = e
	goto K
L:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bX = -1
	aF = 1000000
	bY = base.I64_div_u_s(Q^bX, aF)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gc + (bY ^ bX)
	bZ = Q + bY*aF + aF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	R = bZ
	goto M
N:
	b0 = 1000000
	b1 = base.I64_div_u_s(R, b0)
	gd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	b2 = b1 + gd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R - b1*b0
	y = b2
	goto O
P:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	b3 = -1
	aG = 60
	b4 = base.I64_div_u_s(y^b3, aG)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gf + (b4 ^ b3)
	b5 = y + b4*aG + aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	S = b5
	goto Q
R:
	b6 = 60
	b7 = base.I64_div_u_s(S, b6)
	gg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	b8 = b7 + gg
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S - b7*b6
	z = b8
	goto S
T:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b9 = -1
	aH = 60
	ca = base.I64_div_u_s(z^b9, aH)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gi + (ca ^ b9)
	cb = z + ca*aH + aH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	T = cb
	goto U
V:
	cc = 60
	cd = base.I64_div_u_s(T, cc)
	gj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ce = cd + gj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T - cd*cc
	A = ce
	goto W
X:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cf = -1
	aI = 24
	cg = base.I64_div_u_s(A^cf, aI)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gl + (cg ^ cf)
	ch = A + cg*aI + aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	U = ch
	goto Y
Z:
	ci = 24
	cj = base.I64_div_u_s(U, ci)
	gm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj + gm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U - cj*ci
	goto aa
ab:
	gn = *(*int64)(unsafe.Add(a, uint32(b)))
	ck = -1
	aJ = 12
	cl = base.I64_div_u_s(V^ck, aJ)
	*(*int64)(unsafe.Add(a, uint32(b))) = gn + (cl ^ ck)
	cm = V + cl*aJ + aJ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	W = cm
	goto ac
ad:
	cn = 12
	co = base.I64_div_u_s(W, cn)
	gp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = co + gp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W - co*cn
	goto ae
af:
	aK = 12
	cq = base.I64_div_s(0-X, aK)
	cr = cp + (cq ^ -1)
	*(*int64)(unsafe.Add(a, uint32(o))) = cr
	cs = X + cq*aK + aK
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cs
	aL = cr
	B = cs
	goto ag
ah:
	ct = 12
	cu = base.I64_div_u_s(B, ct)
	cv = aL + cu
	*(*int64)(unsafe.Add(a, uint32(o))) = cv
	cw = B - cu*ct
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cw
	aM = cv
	aN = cw
	goto ai
aj:
	if 0 <= Z {
		s = Y
		goto q
	}
	C = aM
	aa = aN
	cx = Y
	cy = Z
bq:
	if C&3 == 0 {
		goto br
	}
bs:
	au = 9750304
w:
	aO = aa + 1
	ey = base.B2i32(12 < aO)
	if 12 < aO {
		goto bt
	}
	cz = aO
bu:
	cA = cx - 1
	gs = int64(*(*int32)(unsafe.Add(a, uint32(au+base.I32_wrap_i64(aa)<<2))))
	aP = cy + gs
	if aP < 0 {
		C = C + base.I64_extend_i32_u(ey)
		aa = cz
		cx = cA
		cy = aP
		goto bq
	}
	aU = cA
	cF = aP
	goto ap
br:
	gq = base.I64_rem_s(C, int64(400))
	br = 9750240
	gr = base.I64_rem_s(C, int64(100))
	if gr != 0 {
		au = br
		goto w
	}
	if gq == 0 {
		au = br
		goto w
	}
	goto bs
bt:
	cz = aa - 11
	goto bu
al:
	aS = aQ + 11
	goto am
an:
	gt = base.I64_rem_s(ab, int64(400))
	bs = 9750240
	gu = base.I64_rem_s(ab, int64(100))
	if gu != 0 {
		av = bs
		goto r
	}
	if gt == 0 {
		av = bs
		goto r
	}
	goto ao
aq:
	gw = *(*int64)(unsafe.Add(a, uint32(b)))
	cG = -1
	aV = 12
	cH = base.I64_div_u_s(s^cG, aV)
	*(*int64)(unsafe.Add(a, uint32(b))) = gw + (cH ^ cG)
	cI = s + cH*aV + aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	ac = cI
	goto ar
as:
	cJ = 12
	cK = base.I64_div_u_s(ac, cJ)
	gx = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK + gx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac - cK*cJ
	goto at
au:
	eD = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if eD != 1 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if aw == 0 {
		n = b
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bt = f + 20
	bu = f + 8
	ax = 0
	eE = m.G0
	J = eE - 16
	m.G0 = J
	if aw == ax {
		K = ax
		goto n
	}
	bv = Fn314(m, aw, gC, J+8)
	a = m.M
	if bv == 0 {
		K = ax
		goto n
	}
	if bt != 0 {
		goto bv
	}
bw:
	bw = 1
	if bu == 0 {
		K = bw
		goto n
	}
	gD = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(bu))) = gD
	K = bw
n:
	m.G0 = J + 16
	if K == 0 {
		n = b
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(e)+176))
	cM = cL + 86400
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(ad < cM)&base.B2i32(cM <= P+ad) != 0 {
		n = b
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(d)+176))
	if aW < ad {
		n = b
		goto a
	}
	gE = base.I64_rem_s(P-cL+aW, int64(86400))
	if gE <= aW-ad {
		n = b
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gF - bW
	gG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gG - bV
	n = b
	goto a
av:
	eB = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if eB != 0 {
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if eC == 0 {
		n = b
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(d)+176))
	gz = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if 86399 < gy+P-gz {
		n = b
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gA - bW
	gB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gB - bV
	n = b
	goto a
bv:
	eF = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = eF
	goto bw
aw:
	eH = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(by))) = eH
	goto ax
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = i
	goto e
k:
	cU = *(*int64)(unsafe.Add(a, uint32(j)+176))
	cV = *(*int64)(unsafe.Add(a, uint32(i)+176))
	if cV < cU {
		goto d
	}
	if cU != cV {
		goto e
	}
	hf = *(*int64)(unsafe.Add(a, uint32(j)+48))
	hg = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if hf <= hg {
		goto e
	}
	goto d
ay:
	gP = *(*int64)(unsafe.Add(a, uint32(j)+24))
	gQ = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if gQ < gP {
		goto d
	}
	goto az
aA:
	hp = int64(*(*int32)(unsafe.Add(a, uint32(l)+68)))
	cW = aX + hp
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cW
	cX = cW
	goto aB
aC:
	hq = int64(*(*int32)(unsafe.Add(a, uint32(k)+68)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cX - hq
	goto aD
aF:
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+64))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = Fn28015(m, e1, e3)
	a = m.M
	if e4 != 0 {
		O = az
		goto m
	}
	O = 1
	goto m
aE:
	eW = *(*int32)(unsafe.Add(a, uint32(l)+56))
	eX = *(*int32)(unsafe.Add(a, uint32(l)+68))
	bE = 3600
	eY = *(*int32)(unsafe.Add(a, uint32(k)+56))
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+68))
	bF = base.B2i32(eW+eX*bE == eY+eZ*bE)
	goto aG
aH:
	aA = Fn326(m, l, k)
	a = m.M
	e5 = base.B2i32(aA < 0)
	if aA < 0 {
		goto bx
	}
	w = k
by:
	e6 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+40))
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+48))
	Fn336(m, e6, e7, e8, e9, r+8)
	a = m.M
	if aA < 0 {
		goto bz
	}
	x = l
bA:
	fa = *(*int32)(unsafe.Add(a, uint32(x)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(x)+32))
	fc = *(*int32)(unsafe.Add(a, uint32(x)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(x)+48))
	Fn336(m, fa, fb, fc, fd, r)
	a = m.M
	hz = Fn342(m, l)
	a = m.M
	hA = Fn342(m, k)
	a = m.M
	cY = hz - hA
	cZ = cY >> 63
	bG = base.I32_wrap_i64(cY ^ cZ - cZ)
	h0 = *(*float64)(unsafe.Add(a, uint32(r)))
	h1 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	bH = bG - base.B2i32(0 < bG)&base.F64_lt(h0, h1)
	goto aK
bx:
	w = l
	goto by
bz:
	x = k
	goto bA
aI:
	dT = dR
	goto aJ
aL:
	p = l
	goto aM
aN:
	hD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	c0 = -1
	aY = 1000000
	c1 = base.I64_div_u_s(ae^c0, aY)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hD + (c1 ^ c0)
	c2 = ae + c1*aY + aY
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c2
	af = c2
	goto aO
aP:
	c3 = 1000000
	c4 = base.I64_div_u_s(af, c3)
	hE = *(*int64)(unsafe.Add(a, uint32(c)+40))
	c5 = c4 + hE
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c5
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = af - c4*c3
	D = c5
	goto aQ
aR:
	hG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	c6 = -1
	aZ = 60
	c7 = base.I64_div_u_s(D^c6, aZ)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hG + (c7 ^ c6)
	c8 = D + c7*aZ + aZ
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c8
	ag = c8
	goto aS
aT:
	c9 = 60
	da = base.I64_div_u_s(ag, c9)
	hH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	db = da + hH
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = db
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ag - da*c9
	E = db
	goto aU
aV:
	hJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dc = -1
	a0 = 60
	dd = base.I64_div_u_s(E^dc, a0)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hJ + (dd ^ dc)
	de = E + dd*a0 + a0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = de
	ah = de
	goto aW
aX:
	df = 60
	dg = base.I64_div_u_s(ah, df)
	hK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dh = dg + hK
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dh
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ah - dg*df
	F = dh
	goto aY
aZ:
	hM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	di = -1
	a1 = 24
	dj = base.I64_div_u_s(F^di, a1)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hM + (dj ^ di)
	dk = F + dj*a1 + a1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dk
	ai = dk
	goto a0
a1:
	dl = 24
	dm = base.I64_div_u_s(ai, dl)
	hN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dm + hN
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai - dm*dl
	goto a2
a3:
	hO = *(*int64)(unsafe.Add(a, uint32(c)))
	dn = -1
	a2 = 12
	do = base.I64_div_u_s(aj^dn, a2)
	*(*int64)(unsafe.Add(a, uint32(c))) = hO + (do ^ dn)
	dp = aj + do*a2 + a2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dp
	ak = dp
	goto a4
a5:
	dq = 12
	dr = base.I64_div_u_s(ak, dq)
	hP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dr + hP
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak - dr*dq
	goto a6
a7:
	a3 = 12
	dt = base.I64_div_s(0-al, a3)
	du = ds + (dt ^ -1)
	*(*int64)(unsafe.Add(a, uint32(p))) = du
	dv = al + dt*a3 + a3
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dv
	a4 = du
	G = dv
	goto a8
a9:
	dw = 12
	dx = base.I64_div_u_s(G, dw)
	dy = a4 + dx
	*(*int64)(unsafe.Add(a, uint32(p))) = dy
	dz = G - dx*dw
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dz
	a5 = dy
	a6 = dz
	goto ba
bb:
	if 0 <= an {
		t = am
		goto u
	}
	H = a5
	ao = a6
	dA = am
	dB = an
bB:
	if H&3 == 0 {
		goto bC
	}
bD:
	aB = 9750304
x:
	a7 = ao + 1
	fg = base.B2i32(12 < a7)
	if 12 < a7 {
		goto bE
	}
	dC = a7
bF:
	dD = dA - 1
	hS = int64(*(*int32)(unsafe.Add(a, uint32(aB+base.I32_wrap_i64(ao)<<2))))
	a8 = dB + hS
	if a8 < 0 {
		H = H + base.I64_extend_i32_u(fg)
		ao = dC
		dA = dD
		dB = a8
		goto bB
	}
	bd = dD
	dI = a8
	goto bh
bC:
	hQ = base.I64_rem_s(H, int64(400))
	bI = 9750240
	hR = base.I64_rem_s(H, int64(100))
	if hR != 0 {
		aB = bI
		goto x
	}
	if hQ == 0 {
		aB = bI
		goto x
	}
	goto bD
bE:
	dC = ao - 11
	goto bF
bd:
	bb = a9 + 11
	goto be
bf:
	hT = base.I64_rem_s(ap, int64(400))
	bJ = 9750240
	hU = base.I64_rem_s(ap, int64(100))
	if hU != 0 {
		aC = bJ
		goto v
	}
	if hT == 0 {
		aC = bJ
		goto v
	}
	goto bg
bi:
	hW = *(*int64)(unsafe.Add(a, uint32(c)))
	dJ = -1
	be = 12
	dK = base.I64_div_u_s(t^dJ, be)
	*(*int64)(unsafe.Add(a, uint32(c))) = hW + (dK ^ dJ)
	dL = t + dK*be + be
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dL
	aq = dL
	goto bj
bk:
	dM = 12
	dN = base.I64_div_u_s(aq, dM)
	hX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dN + hX
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq - dN*dM
	goto bl
}
func Fn464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, ar, g, H, as, l, at, c, I, A, b, n, au, J, av, B int32
	var C, K, L, N, o, O, p, P, aw, ax, Q, ay, R, az, S, aA int32
	var aB, aC, T, q, h, D, aD, aE, U, aF, V, aG, W, X, aH, aI int32
	var r, s, aJ, Y, aK, Z, t, aL, aM, aa, aN, aO, aP, ab, aQ, d int32
	var aR, E, aS, aT, u, aU, ac, ad, aV, F, v, G, aW, w, aX, aY int32
	var aZ, a0, a1, i, a2, ae, a3, a4, a5, a6, af, a7, j, k, a8, ag int32
	var a9, ah, ba, ai, aj, bb, e, ak, bc, x, bd, be, al, bf, bg, bh int32
	var bi, am, bj, an, ao, bk, f, ap, bl, y, bm, bn, aq, bo, bp, bq int32
	var br int32
	_ = bg
	z = 0
	ar = m.G0
	g = ar - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-6) <= 4294967293 {
		goto n
	}
	c = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto o
	}
	Q = I
p:
	if Q&255 == 6 {
		goto q
	}
	R = Fn9547(m, c, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn9530(m, 5, 1, aB+16, 0, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	return
n:
	Fn9529(m, 4, 5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = 0
	Fn9530(m, 1, l, l, l, l)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto b
	}
a:
	return
c:
	D = l0 + 96
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aD == 6 {
		goto s
	}
	U = Fn9547(m, D, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if U != 0 {
		W = U
		goto h
	}
	V = 4
	Fn9530(m, 9, V, 0, V, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
g:
	q = 0
	h = T
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == 0 {
		q = A
		h = z
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if n == b {
		q = A
		h = z
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if au&1 != 0 {
		goto t
	}
	N = n
u:
	o = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(o == b)
	if o == b {
		p = O
		goto e
	}
	if o != 0 {
		N = o
		goto u
	}
	p = O
e:
	P = p
v:
	if P != 0 {
		goto w
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	Q = ax
	goto p
t:
	J = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if J == 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+288))
	B = av
	C = J - 1
y:
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	L = base.B2i32(K == b)
	if K == b {
		p = L
		goto e
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto y
	}
	p = L
	goto e
x:
	P = 0
	goto v
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	q = aw
	h = z
	goto c
q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	T = ay
	goto g
r:
	Fn9530(m, 9, 1, 0, 34, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
h:
	if H == 4 {
		goto z
	}
	X = l0 + 112
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aH == 7 {
		r = X
		goto i
	}
	Fn9530(m, 9, 5, 0, 6, X)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
s:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	W = aE
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	s = Fn521(m, q, h, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if s == 0 {
		goto A
	}
	Z = 0
	t = Fn531(m, l0+80, Z, 9357320, Z, 3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if t == 0 {
		goto B
	}
	aO = Fn16903(m, s, t)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto C
	}
	d = 0
	if r == d {
		F = d
		v = d
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	E = Fn11258(m, aR, 8824598, 13)
	a = m.M
	if E == 0 {
		u = d
		goto k
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if aS != 6 {
		u = d
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	u = aT + 16
k:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = Fn11258(m, aU, 8501572, 10)
	a = m.M
	if ac == 0 {
		F = u
		v = d
		goto j
	}
	ad = Fn528(m, ac)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ad == 0 {
		goto d
	}
	F = u
	v = ad
j:
	G = Fn16232(m, W+16, F, t, s, v)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if G != 0 {
		goto D
	}
	am = Fn15016(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if am == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if an == 0 {
		goto E
	}
	f = an
F:
	ap = am
G:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+64))
	y = base.I32_rem_s(bl+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = y
	bm = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bm == y {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(f+y<<2))) = ap
	aq = Fn15016(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if aq != 0 {
		ap = aq
		goto G
	}
l:
	Fn527(m, v)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
d:
	Fn15665(m, t)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	Fn17095(m, s)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
z:
	r = 0
	goto i
A:
	Y = 0
	Fn8929(m, Y, 2, 8898850, Y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
B:
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if aM != 0 {
		goto d
	}
	aa = 0
	Fn8929(m, aa, 2, 9189609, aa)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
C:
	ab = 0
	Fn8929(m, ab, 2, 8449675, ab)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
D:
	w = Fn14296(m, 23331388)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	aY = Fn16247(m, w, G)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto f
	}
	a0 = Fn14304(m, w, 115, 0, g+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if a2 != 0 {
		goto J
	}
	Fn11806(m, i+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j = *(*int32)(unsafe.Add(a, uint32(af)))
	k = Fn9490(m, j&-8+24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if j != 0 {
		goto K
	}
L:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ag))) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
m:
	bg = Fn14297(m, w)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn16221(m, G)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto l
f:
	ah = Fn15016(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ah == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if ai == 0 {
		goto N
	}
	e = ai
O:
	ak = ah
P:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+64))
	x = base.I32_rem_s(bc+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = x
	bd = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if bd == x {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(e+x<<2))) = ak
	al = Fn15016(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if al != 0 {
		ak = al
		goto P
	}
	goto m
J:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn9645(m, i, a3, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto M
K:
	base.MemoryCopy(m, ag, a7, j)
	goto L
N:
	aj = Fn9519(m, 1, 72)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = aj
	e = aj
	goto O
Q:
	be = base.I32_rem_s(base.I32_extend8_s(x+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = be
	goto R
E:
	ao = Fn9519(m, 1, 72)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ao
	f = ao
	goto F
H:
	bn = base.I32_rem_s(base.I32_extend8_s(y+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bn
	goto I
}
func Fn466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, ao, b, B, ap, i, aq, d, C, x, c, j, ar, D, as, y int32
	var z, E, F, G, k, H, l, I, at, au, J, av, K, aw, L, ax int32
	var ay, az, N, n, h, o, aA, O, aB, aC, P, aD, p, Q, aE, aF int32
	var R, A, S, T, U, aG, aH, q, r, aI, V, aJ, aK, W, aL, aM int32
	var aN, X, Y, aO, aP, aQ, s, aR, aS, aT, Z, aU, aa, ab, aV, e int32
	var ac, aW, t, aX, aY, ad, aZ, a0, a1, a2, ae, a3, af, ag, a4, f int32
	var ah, a5, u, a6, a7, ai, a8, a9, ba, aj, bb, ak, al, bc, g, am int32
	var bd, v, be, bf, an, bg, bh, bi int32
	_ = a9
	w = 0
	ao = m.G0
	b = ao - 4144
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto l
	}
	d = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto m
	}
	J = C
n:
	if J&255 == 6 {
		goto o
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
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	if L == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn9530(m, 5, 1, ay+16, 0, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 4144
	return
l:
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
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 0 {
		p = P
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, 12))
	R = 0
	A = aD
r:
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
		goto s
	}
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	r = Fn530(m, n, h)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if r == 0 {
		goto t
	}
	if A == 0 {
		goto u
	}
	W = R + 16
	aL = Fn28022(m, W)
	a = m.M
	if aL != A {
		goto v
	}
	aM = Fn8910(m, W, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto w
	}
	X = 2
	Y = 8739154
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn448(m, 2, X, 8580673, b+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	if h == 0 {
		goto b
	}
	Fn17088(m, r)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
h:
	n = 0
	h = N
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, _consts[3]))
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
		goto y
	}
	G = j
z:
	k = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(k == c)
	if k == c {
		l = H
		goto g
	}
	if k != 0 {
		G = k
		goto z
	}
	l = H
g:
	I = l
A:
	if I != 0 {
		goto B
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	J = au
	goto n
y:
	D = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if D == 0 {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+288))
	y = as
	z = D - 1
D:
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	F = base.B2i32(E == c)
	if E == c {
		l = F
		goto g
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto D
	}
	l = F
	goto g
C:
	I = 0
	goto A
B:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	n = at
	h = w
	goto c
o:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	N = av
	goto h
p:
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
		goto r
	}
	Fn9530(m, 9, 2, 0, 16, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
q:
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
s:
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
t:
	V = 0
	Fn8929(m, V, 2, 8898715, V)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
j:
	s = Fn14348(m, b+48, 8425811)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s != 0 {
		goto E
	}
	aj = Fn15016(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aj != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	Fn8929(m, 0, 2, 8568305, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
u:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aK)
	goto j
w:
	aP = Fn8912(m, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto f
	}
	goto j
v:
	X = 1
	Y = 8540610
	goto x
E:
	if q != 0 {
		goto k
	}
	aS = Fn16594(m, s, r)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto k
	}
	Z = Fn15016(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if aa == 0 {
		goto H
	}
	e = aa
I:
	ac = Z
J:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+64))
	t = base.I32_rem_s(aW+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = t
	aX = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aX == t {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e+t<<2))) = ac
	ad = Fn15016(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ad != 0 {
		ac = ad
		goto J
	}
d:
	a9 = Fn14297(m, s)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
k:
	a0 = Fn16187(m, s, r)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
H:
	ab = Fn9519(m, 1, 72)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	e = ab
	goto I
K:
	aY = base.I32_rem_s(base.I32_extend8_s(t+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aY
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	Fn8929(m, 0, 2, 8568253, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = Fn15016(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if af == 0 {
		goto N
	}
	f = af
O:
	ah = ae
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	u = base.I32_rem_s(a5+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = u
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if a6 == u {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f+u<<2))) = ah
	ai = Fn15016(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ai != 0 {
		ah = ai
		goto P
	}
	goto d
N:
	ag = Fn9519(m, 1, 72)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ag
	f = ag
	goto O
Q:
	a7 = base.I32_rem_s(base.I32_extend8_s(u+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = a7
	goto R
F:
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if ak == 0 {
		goto S
	}
	g = ak
T:
	am = aj
U:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+64))
	v = base.I32_rem_s(bd+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = v
	be = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if be == v {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(g+v<<2))) = am
	an = Fn15016(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if an != 0 {
		am = an
		goto U
	}
	goto G
S:
	al = Fn9519(m, 1, 72)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = al
	g = al
	goto T
V:
	bf = base.I32_rem_s(base.I32_extend8_s(v+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bf
	goto W
}
func Fn735(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, J, b, j, t, K, L, k, u, N, c, v, O, P, d, n int32
	var Q, R, w, S, T, U, V, x, W, X, Y, Z, y, aa, ab, ac int32
	var ad, ae, z, af, A, o, ag, ah, h, ai, aj, ak, al, am, an, ao int32
	var ap, aq, B, ar, as, at, i, au, av, aw, ax, p, e, ay, az, aA int32
	var C, aB, aC, aD, D, aE, aF, aG, aH, aI, aJ, E, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, q, aS, aT, aU, F, aV, aW, aX, aY, aZ, a0, a1 int32
	var r, f, a2, a3, a4, G, a5, a6, a7, a8, a9, ba, H, bb, I, g int32
	var s float64
	l = 0
	J = m.G0
	b = J - 144
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == l {
		g = l
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t == 0 {
		g = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = L
	u = t
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if N == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	v = c + 16
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if O == 10 {
		goto j
	}
	d = v
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 1 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch x - 1 {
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
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn697(m, aZ, 0, 8956394, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = -1
c:
	m.G0 = b + 144
	return g
r:
	g = 0
	goto c
b:
	I = u - 1
	if I != 0 {
		k = k + (K<<1&8 ^ 24)
		u = I
		goto i
	}
	goto r
j:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	d = P + 8
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Fn20096(m, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn697(m, T, w, 8956566, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return 0
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	G = Fn20097(m, a2, a3, r+16, a4, -1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if G != 0 {
		goto s
	}
e:
	if f == 0 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a9&64 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	H = ba - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	Fn9443(m, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	F = Fn20096(m, aT, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	Fn697(m, aW, F, 8956566, b+128)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
o:
	if n == 6 {
		goto t
	}
	q = Fn11650(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if q != 0 {
		r = q
		f = q
		goto d
	}
	g = -1
	goto c
p:
	switch n - 6 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
	aw = Fn11655(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = aw
w:
	if p == 0 {
		goto x
	}
	e = p
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = Fn20091(m, ay, az, e+16, aA, -1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aC&64 != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	D = aD - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto g
	}
	Fn9443(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	if C == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	Fn697(m, aF, C, 8956566, b+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
n:
	Fn11643(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	A = af - 1
	o = Fn20092(m, z, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if o != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)+100))
	h = ah + A*40
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ai&144 != 0 {
		goto y
	}
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(ak)
z:
	if base.F64_ne(s, s) != 0 {
		goto h
	}
	al = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(al)
	*(*float64)(unsafe.Add(a, uint32(h))) = s
h:
	if o == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	Fn697(m, am, o, 8956566, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
m:
	Fn11641(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	y = Fn20094(m, X, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn697(m, ab, y, 8956566, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
y:
	Fn19989(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto z
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn697(m, aO, 0, 8890387, b+96)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = -1
	goto c
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	E = Fn20096(m, aI, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	Fn697(m, aL, E, 8956566, b - -64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
u:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if au&64 != 0 {
		e = i
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	e = i
	goto f
v:
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	B = Fn11512(m, d, 8702188, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if B == 0 {
		goto A
	}
	as = Fn9257(m, B, -1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
	goto w
t:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aR
	f = 0
	goto d
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	Fn697(m, a6, G, 8956566, b+112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aG, b, R, S, G, k, l, H, aH, aI, T, U, V, u, v int32
	var aJ, aK, aL, aM, W, X, aN, Y, Z, aO, aP, aQ, aa, d, aR, aS int32
	var aT, aU, aV, aW, aX, ab, aY, aZ, a0, a1, w, a2, a3, I, x, a4 int32
	var ac, a5, ad, a6, a7, y, z, a8, ae, a9, A, ba, bb, af, bc, bd int32
	var ag, be, bf, j, J, K, bg, bh, bi, bj, bk, bl, ah, L, ai, N int32
	var n, o, O, bm, bn, aj, ak, al, B, C, bo, bp, bq, br, bs, bt int32
	var bu, bv, am, bw, bx, by, bz, D, bA, bB, an, E, bC, ao, bD, p int32
	var bE, P, bF, bG, ap, aq, bH, ar, as, bI, bJ, bK, at, e, bL, bM int32
	var q, F, bN, au, bO, r, bP, Q, bQ, bR, av, aw, bS, ax, ay, bT int32
	var bU, bV, az, f, bW, bX, aA, aB, bY, aC, aD, bZ, b0, b1, aE, g int32
	var b2, s, t, h, b3, b4, b5, aF, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, i int32
	c = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	R = 8509916
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S == c {
		u = R
		v = c
		goto j
	}
	G = l0 + 1
	k = R
	l = S
w:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H == 0 {
		goto x
	}
	if l == H {
		goto p
	}
	aH = Fn27873(m, l)
	a = m.M
	aI = Fn27873(m, H)
	a = m.M
	if aH == aI {
		goto p
	}
	u = k
	v = l
j:
	aJ = Fn27873(m, v)
	a = m.M
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aL = Fn27873(m, aK)
	a = m.M
	if aJ-aL == 0 {
		goto y
	}
	ah = 8510280
	L = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai == L {
		B = ah
		C = L
		goto k
	}
	N = l0 + 1
	n = ah
	o = ai
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O == 0 {
		goto A
	}
	if o == O {
		goto q
	}
	bm = Fn27873(m, o)
	a = m.M
	bn = Fn27873(m, O)
	a = m.M
	if bm == bn {
		goto q
	}
	B = n
	C = o
k:
	bo = Fn27873(m, C)
	a = m.M
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bq = Fn27873(m, bp)
	a = m.M
	if bo-bq != 0 {
		i = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 3
	if l1 == 0 {
		goto B
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch br - 7 {
	case 0:
		goto r
	case 1:
		goto C
	default:
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aA == 10 {
		goto D
	}
	aC = l1
	aD = aA
E:
	switch aD&255 - 2 {
	case 0, 1, 16:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8, 9, 13, 15:
		goto M
	case 10:
		goto N
	case 11:
		goto O
	case 12:
		goto P
	case 14:
		goto Q
	case 17:
		goto R
	default:
		aE = 8710982
	}
S:
	g = aE
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn8929(m, 8667603, 2, 8679709, b+16)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
f:
	i = 0
g:
	m.G0 = b + 96
	return i
T:
	u = U
	v = c
	goto j
x:
	u = k
	v = l
	goto j
p:
	T = 1
	U = k + T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if V != 0 {
		G = G + T
		k = U
		l = V
		goto w
	}
	goto T
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 3
	if l1 == 0 {
		A = c
		goto h
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aM - 2 {
	case 0:
		A = c
		goto h
	case 1:
		goto s
	default:
	case 5:
		goto t
	case 6:
		goto U
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W == 10 {
		goto V
	}
	Y = l1
	Z = W
W:
	switch Z&255 - 2 {
	case 0, 1, 16:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8, 9, 13, 15:
		goto ae
	case 10:
		goto af
	case 11:
		goto ag
	case 12:
		goto ah
	case 14:
		goto ai
	case 17:
		goto aj
	default:
		aa = 8710982
	}
ak:
	d = aa
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn8929(m, 8667603, 2, 8680606, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto f
l:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+66)) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+65)))
	bi = bh&252 | (J | K)
	*(*uint8)(unsafe.Add(a, uint32(j)+65)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bk = Fn9155(m, 9901692, j, l2, 1, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	i = bk
	goto g
u:
	bc = Fn11668(m, af)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc&1 != 0 {
		goto al
	}
	ag = 0
am:
	be = Fn931(m, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = be
	J = y
	K = ag
	goto l
h:
	ba = Fn931(m, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	j = ba
	J = A
	K = c
	goto l
m:
	a2 = Fn9156(m, l1, b+92)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == -1 {
		goto f
	}
	I = 0
	x = Fn11258(m, w, 8909063, 12)
	a = m.M
	if x == I {
		y = I
		goto v
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if a4 == 12 {
		goto an
	}
	ad = x
ao:
	a6 = Fn11668(m, ad)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	y = a6
v:
	z = Fn11258(m, w, 8712430, 5)
	a = m.M
	if z != 0 {
		goto ap
	}
aq:
	A = y
	goto h
ar:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+56))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	w = a0
	goto m
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = aX
	goto m
s:
	aV = Fn931(m, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	j = aV
	J = c
	K = 2
	goto l
U:
	Fn8929(m, 8667603, 8192, 8939173, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	if aT != 0 {
		i = c
		goto g
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aU - 2 {
	case 0:
		A = c
		goto h
	case 1:
		goto s
	default:
		w = c
		goto m
	case 5:
		goto t
	case 6:
		goto ar
	}
X:
	aa = 8705109
	goto ak
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	d = 8493992
	goto c
ai:
	d = 8896023
	goto c
ah:
	d = 8891287
	goto c
ab:
	d = 8414685
	goto c
ag:
	d = 8839066
	goto c
af:
	d = 8839331
	goto c
ad:
	d = 8869551
	goto c
aa:
	d = 8758555
	goto c
Z:
	d = 8494133
	goto c
Y:
	d = 8459864
	goto c
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d = aQ + 16
	goto c
V:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	Y = X + 8
	Z = aN
	goto W
a:
	return 0
an:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if a5 == 0 {
		y = I
		goto v
	}
	ad = ac
	goto ao
ap:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if a8 != 12 {
		af = z
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if a9 != 0 {
		af = ae
		goto u
	}
	goto aq
al:
	ag = 2
	goto am
as:
	B = ak
	C = L
	goto k
A:
	B = n
	C = o
	goto k
q:
	aj = 1
	ak = n + aj
	al = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if al != 0 {
		N = N + aj
		n = ak
		o = al
		goto z
	}
	goto as
i:
	h = Fn931(m, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = s
	b4 = Fn12184(m, h, s, t)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto at
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+65)))
	cc = cb | 4
	*(*uint8)(unsafe.Add(a, uint32(h)+65)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ce = Fn9155(m, 9901708, h, l2, 1, cd)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	i = ce
	goto g
B:
	s = 4
	t = c
	goto i
n:
	bA = Fn9156(m, l1, b+92)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == -1 {
		goto f
	}
	an = 4
	E = Fn11258(m, D, 8534022, 6)
	a = m.M
	if E == 0 {
		q = an
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bC == 12 {
		goto au
	}
	p = E
av:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+91)) = uint8(bE)
	P = Fn11639(m, p, b+91)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	if bG == 1 {
		goto aw
	}
	if 4294967286 < uint32(P-10) {
		q = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	Fn8929(m, 8667603, 2, 8683556, b+80)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto f
ax:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(am)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	D = by
	goto n
r:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = bv
	goto n
C:
	Fn8929(m, 8667603, 8192, 8939286, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	if bt != 0 {
		i = c
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bu - 7 {
	case 0:
		goto r
	case 1:
		goto ax
	default:
		D = 0
		goto n
	}
o:
	F = Fn11258(m, D, 8720824, 4)
	a = m.M
	if F == 0 {
		s = q
		t = c
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if bN == 12 {
		goto ay
	}
	r = F
az:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+91)) = uint8(bP)
	Q = Fn11639(m, r, b+91)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	if bR == 1 {
		goto aA
	}
	if uint32(Q) < 251 {
		s = q
		t = Q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn8929(m, 8667603, 2, 8683619, b+48)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto f
au:
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bD == 0 {
		q = an
		goto o
	}
	p = ao
	goto av
aw:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ap == 10 {
		goto aB
	}
	ar = p
	as = ap
aC:
	switch as&255 - 2 {
	case 0, 1, 16:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	case 8, 9, 13, 15:
		goto aK
	case 10:
		goto aL
	case 11:
		goto aM
	case 12:
		goto aN
	case 14:
		goto aO
	case 17:
		goto aP
	default:
		at = 8710982
	}
aQ:
	e = at
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Fn8929(m, 8667603, 2, 8678994, b - -64)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	i = c
	goto g
aD:
	at = 8705109
	goto aQ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	e = 8493992
	goto d
aO:
	e = 8896023
	goto d
aN:
	e = 8891287
	goto d
aH:
	e = 8414685
	goto d
aM:
	e = 8839066
	goto d
aL:
	e = 8839331
	goto d
aJ:
	e = 8869551
	goto d
aG:
	e = 8758555
	goto d
aF:
	e = 8494133
	goto d
aE:
	e = 8459864
	goto d
aI:
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	e = bK + 16
	goto d
aB:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	ar = aq + 8
	as = bH
	goto aC
ay:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if bO == 0 {
		s = q
		t = c
		goto i
	}
	r = au
	goto az
aA:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if av == 10 {
		goto aR
	}
	ax = r
	ay = av
aS:
	switch ay&255 - 2 {
	case 0, 1, 16:
		goto aT
	case 2:
		goto aU
	case 3:
		goto aV
	case 4:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	case 7:
		goto aZ
	case 8, 9, 13, 15:
		goto a0
	case 10:
		goto a1
	case 11:
		goto a2
	case 12:
		goto a3
	case 14:
		goto a4
	case 17:
		goto a5
	default:
		az = 8710982
	}
a6:
	f = az
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn8929(m, 8667603, 2, 8679051, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto f
aT:
	az = 8705109
	goto a6
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	f = 8493992
	goto e
a4:
	f = 8896023
	goto e
a3:
	f = 8891287
	goto e
aX:
	f = 8414685
	goto e
a2:
	f = 8839066
	goto e
a1:
	f = 8839331
	goto e
aZ:
	f = 8869551
	goto e
aW:
	f = 8758555
	goto e
aV:
	f = 8494133
	goto e
aU:
	f = 8459864
	goto e
aY:
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	f = bV + 16
	goto e
aR:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	ax = aw + 8
	ay = bS
	goto aS
F:
	aE = 8705109
	goto S
M:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	g = 8493992
	goto b
Q:
	g = 8896023
	goto b
P:
	g = 8891287
	goto b
J:
	g = 8414685
	goto b
O:
	g = 8839066
	goto b
N:
	g = 8839331
	goto b
L:
	g = 8869551
	goto b
I:
	g = 8758555
	goto b
H:
	g = 8494133
	goto b
G:
	g = 8459864
	goto b
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	g = b1 + 16
	goto b
D:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	aC = aB + 8
	aD = bY
	goto E
at:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if l2 != 0 {
		goto a7
	}
	Fn9443(m, aF)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn9443(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn9443(m, h)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto f
a7:
	Fn28045(m, aF)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn28045(m, b6)
	a = m.M
	Fn28045(m, h)
	a = m.M
	goto f
}
func Fn2595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, aV, b, U, V, W, aW, X, aX, B, aY, aZ, Y, Z, a0, aa int32
	var ab, ac, ad, a1, C, a2, a3, a4, a5, a6, a7, c, D, ae, af, d int32
	var a8, a9, k, ba, ag, bb, g, bc, bd, be, bf, bg, bh, bi, ah, ai int32
	var e, bj, bk, E, bl, bm, aj, bn, bo, ak, al, i, bp, bq, am, br int32
	var bs, an, bt, bu, bv, ao, ap, s, bw, h, aq, ar, as, at, F, au int32
	var av, t, G, bx, aw, u, by, H, ax, ay, az, bz, I, v, J, aA int32
	var aB, aC, l, bA, aD, aE, bB, o, bC, K, L, aF, aG, N, aH, O int32
	var aI, aJ, aK, aL, aM, p, aN, bD, aO, aP, bE, bF, bG, bH, bI, q int32
	var bJ, bK, aQ, P, Q, R, bL, aR, bM, bN, aS, w, bO, bP, x, y int32
	var z, bQ, bR, n, f, aT, bS, bT, bU, aU, bV, A, S, bW, bX, T int32
	var bY, bZ, b0, b1, b2, j, b3, b4, b5, b6 int32
	_, _, _, _, _, _ = be, bF, bH, bQ, b3, b5
	r = 0
	aV = m.G0
	b = aV - 144
	m.G0 = b
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(U)
	V = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aW != W {
		goto m
	}
	B = l0 + 48
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aY == 6 {
		goto n
	}
	Y = 1
	Z = Fn9547(m, B, Y)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if Z != 0 {
		C = Z
		goto f
	}
	aa = B
	ab = 9
	ac = Y
	ad = 4
o:
	Fn9530(m, ab, ac, 0, ad, aa)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = b
b:
	b3 = Fn26714(m, j+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn26714(m, j+80)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.G0 = j + 144
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a3 = Fn2395(m, b+80, C+16, a2, b+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	a7 = m.G0
	c = a7 - 144
	m.G0 = c
	D = b + 16
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if ae&1 != 0 {
		goto q
	}
	af = ae & 30
r:
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(af)
	d = b + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8 <= 0 {
		goto s
	}
	n = l1
	f = b
	aT = c
t:
	m.G0 = aT + 144
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, _consts[6])) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < bT {
		goto u
	}
	aU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	A = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	if A < aU {
		goto v
	}
	S = A >> 5
w:
	if S == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	if A&17 != 0 {
		T = aU
		goto g
	}
	if A&2 != 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+32))
	T = bX
g:
	bY = Fn2370(m, T, S, f+12)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, _consts[6])) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < b1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	j = f
	goto b
m:
	X = 1
	Fn9529(m, X, X)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		aa = r
		ab = W
		ac = r
		ad = 0
		goto o
	}
a:
	return
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aZ
	goto f
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2381(m, a5, 9174817)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	j = b
	goto b
q:
	af = 2
	goto r
s:
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 24309316
	k = Fn24786(m, b+80, c+80, c+79, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag <= 0 {
		goto A
	}
B:
	if ag != 1 {
		x = l1
		y = b
		z = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	x = l1
	y = b
	z = c
d:
	bQ = Fn26714(m, k)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	n = x
	f = y
	aT = z
	goto t
C:
	g = Fn26872(m, 0, 8545321, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bd {
		goto h
	}
	be = Fn26859(m, g, 8545308, g, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bg {
		goto h
	}
	if g == 0 {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+104))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+108))
	ah = base.B2i32(bh < bi-1)
E:
	if ah == 0 {
		w = r
		goto e
	}
	ai = r
F:
	e = Fn26847(m, g, ai, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bk {
		w = e
		goto e
	}
	E = 1
	if e == 0 {
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+88))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bl)>>28))+uint32(_consts[7]))))
	aj = bm
H:
	if aj == 2 {
		goto I
	}
	aR = E
J:
	if g == 0 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+104))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+108))
	aS = base.B2i32(bM < bN-1)
L:
	if aR == 0 {
		w = e
		goto e
	}
	if aS != 0 {
		ai = e
		goto F
	}
	w = e
e:
	Fn26834(m, w)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
h:
	if g == 0 {
		x = l1
		y = b
		z = c
		goto d
	}
	Fn26834(m, g)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	x = l1
	y = b
	z = c
	goto d
A:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+79)))
	if bb != 0 {
		goto C
	}
	goto B
D:
	ah = 0
	goto E
G:
	aj = -1
	goto H
I:
	if e == 0 {
		goto M
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ak = base.B2i32(bn < bo-1)
N:
	if ak == 0 {
		goto O
	}
	al = 0
P:
	i = Fn26847(m, e, al, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bq {
		goto Q
	}
	am = 0
	if i == am {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)+88))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(br)>>28))+uint32(_consts[7]))))
	an = bs
S:
	if an != 0 {
		q = am
		goto i
	}
	if d != 0 {
		goto T
	}
U:
	s = 0
j:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bw {
		Q = i
		R = E
		goto k
	}
	h = s
V:
	aq = 32
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ar == aq {
		av = h
		goto W
	}
	as = h
	at = ar
X:
	if at == 0 {
		goto Y
	}
	F = as + 2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if au != aq {
		as = F
		at = au
		goto X
	}
	av = F
W:
	t = av
Z:
	G = 0
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	if aw < G {
		goto aa
	}
	u = aw >> 5
ab:
	by = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if t != 0 {
		goto ac
	}
	H = s + by<<1
ad:
	ax = 1
	ay = (H - h) >> (uint(ax) % 32)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if az&ax != 0 {
		p = 255
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = base.I32_extend16_s(az)
	if I < 0 {
		goto ae
	}
	v = I >> 5
af:
	if G < v {
		goto ag
	}
	J = v
ah:
	aA = v - J
	if u < aA {
		goto ai
	}
	aB = aA
aj:
	aC = 0
	if aC <= u {
		goto ak
	}
	l = aC
al:
	if h == 0 {
		goto am
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aD = 0
	aE = h + aD
	if ay < aD {
		goto an
	}
	o = ay
ao:
	bC = base.B2i32(l < o)
	K = base.B2i32(o < l) - bC
	if l < o {
		goto ap
	}
	L = o
aq:
	if L <= 0 {
		p = K
		goto c
	}
	if I&2 != 0 {
		goto ar
	}
	aF = bA
as:
	aG = J<<1 + aF
	if aG == aE {
		p = K
		goto c
	}
	N = aG
	aH = L + 1
	O = aE
at:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if aI == aJ {
		goto au
	}
	p = int32(uint32(aI-aJ)>>15) | 1
c:
	aN = base.I32_extend8_s(p)
av:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if aN == 0 {
		goto aw
	}
	if t != 0 {
		h = H + 2
		goto V
	}
	q = 0
i:
	if e == 0 {
		goto ax
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aQ = base.B2i32(bJ < bK-1)
ay:
	if q != 0 {
		P = q
		goto l
	}
	if aQ != 0 {
		al = i
		goto P
	}
	P = q
l:
	Q = i
	R = base.B2i32(P == 0)
k:
	Fn26834(m, Q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aR = R
	goto J
M:
	ak = 0
	goto N
O:
	Q = 0
	R = E
	goto k
Q:
	P = 0
	goto l
R:
	an = -1
	goto S
T:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bt {
		s = 0
		goto j
	}
	if i != 0 {
		goto az
	}
	ap = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	goto U
az:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+88))
	ao = Fn26887(m, bu+20, bv, c+72)
	a = m.M
	if ao != 0 {
		s = ao
		goto j
	}
	ap = 17
	goto aA
aw:
	if e == 0 {
		goto aB
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = bD
aC:
	aP = Fn26705(m, c+8, aO, -1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn26722(m, D, aP)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn26714(m, aP)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	q = 1
	goto i
Y:
	t = 0
	goto Z
aa:
	u = bx
	goto ab
ac:
	H = t
	goto ad
ae:
	v = bz
	goto af
ag:
	J = G
	goto ah
ai:
	aB = u
	goto aj
ak:
	l = aB
	goto al
am:
	aN = base.I32_extend8_s(base.B2i32(l != 0))
	goto av
an:
	bB = Fn26959(m, h+0)
	a = m.M
	o = bB
	goto ao
ap:
	L = l
	goto aq
ar:
	aF = k + 6
	goto as
au:
	aK = 2
	aL = 1
	aM = aH - aL
	if aL < aM {
		N = N + aK
		aH = aM
		O = O + aK
		goto at
	}
	p = K
	goto c
aB:
	aO = 0
	goto aC
ax:
	aQ = 0
	goto ay
K:
	aS = 0
	goto L
u:
	Fn2377(m, 0, 9122613)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 2
	j = f
	goto b
v:
	S = bV
	goto w
x:
	Fn2381(m, 1, 8817615)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 2
	j = f
	goto b
y:
	T = f + 22
	goto g
z:
	Fn2377(m, 0, 9165595)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 2
	j = f
	goto b
}
func Fn2802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, L, b, N, q, O, r, P, s, Q, t, u, v, w, R, c int32
	var S, x, T, n, U, V, W, y, X, Y, d, Z, aa, z, ab, A int32
	var ac, ad, e, ae, af, B, ag, ah, ai, f, aj, ak, C, al, am, an int32
	var ao, ap, g, aq, ar, D, as, at, au, av, aw, h, ax, ay, E, az int32
	var aA, aB, aC, aD, i, aE, aF, F, aG, aH, aI, aJ, aK, j, aL, aM int32
	var G, aN, aO, aP, o, aQ, aR, k, aS, aT, H, aU, I, J, p, aV int32
	var aW, aX, K int32
	l = 0
	L = m.G0
	b = L - 16
	m.G0 = b
	Fn2376(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	q = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != q {
		goto j
	}
	s = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 7 {
		goto k
	}
	t = s
	u = 9
	v = 1
	w = 6
l:
	Fn9530(m, u, v, 0, w, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
k:
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if c != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	r = 1
	Fn9529(m, r, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = l
	u = q
	v = l
	w = 0
	goto l
o:
	x = Fn2803(m, b+8, c, 8919626)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x == 0 {
		goto p
	}
	Fn2376(m, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x == -1 {
		goto q
	}
	A = Fn2803(m, b+8, c, 8847876)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if A == 1 {
		goto r
	}
	Fn2376(m, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if A == -1 {
		goto s
	}
	am = Fn2804(m, b+8, c, 8765490)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2376(m, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if am == -1 {
		goto t
	}
	at = Fn2803(m, b+8, c, 8453792)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2376(m, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if at == -1 {
		goto u
	}
	aA = Fn2803(m, b+8, c, 8673542)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2376(m, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aA == -1 {
		goto v
	}
	aH = Fn2804(m, b+8, c, 8470767)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2376(m, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aH == -1 {
		goto w
	}
	aO = Fn2804(m, b+8, c, 8789122)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = b + 8
	Fn2376(m, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aO == -1 {
		goto x
	}
	J = 1
y:
	if J == 0 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto A
	}
	K = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S != 0 {
		goto o
	}
	goto n
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto C
	}
	y = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto b
C:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(n+U)+16)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = W
	goto D
q:
	Fn2381(m, 1, 8757500)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8847876
	Fn9538(m, 1, 8410754, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&64 != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	Fn9443(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
s:
	Fn2381(m, 1, 8757500)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aj&64 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ak - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto d
	}
	Fn9443(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	Fn2381(m, 1, 8757500)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aq&64 != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto e
	}
	Fn9443(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	Fn2381(m, 1, 8757500)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ax&64 != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto f
	}
	Fn9443(m, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	Fn2381(m, 1, 8757500)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto g
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aE&64 != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	F = aF - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto g
	}
	Fn9443(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	Fn2381(m, 1, 8757500)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aL&64 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	G = aM - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto h
	}
	Fn9443(m, j)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	Fn2381(m, 1, 8757500)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(o)))
	if k != 0 {
		goto E
	}
F:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	J = I
	goto y
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aS&64 != 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	H = aT - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto i
	}
	Fn9443(m, k)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aV)+16)) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = aX
	goto B
}
func Fn2844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, av, q, aw, L, ax, N, ay, O, y, az, aA, P, Q, aB, R int32
	var S, T, U, aC, V, z, aD, n, W, aE, e, aF, k, aG, X, o int32
	var aH, aI, aJ, aK, aL, i, d, s, aM, b, f, aN, aO, Y, t, A int32
	var Z, aa, ab, aP, B, h, C, ac, aQ, u, ad, D, l, aR, ae, af int32
	var aS, E, v, aT, w, aU, aV, ag, r, aW, p, ah, aX, ai, g, aY int32
	var F, aj, aZ, a0, a1, a2, ak, a3, a4, a5, al, am, G, a6, a7, a8 int32
	var a9, an, ba, ao, bb, bc, bd, be, ap, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, H, br, aq, bs, ar, bt, bu, bv, bw, as, bx int32
	var by, bz, bA, bB, bC, bD, bE, at, c, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, au, j, bN int32
	var I, J, K int64
	_, _, _, _, _, _, _, _ = a0, a3, bd, bk, bn, bv, bB, bD
	x = 0
	av = m.G0
	q = av - 16
	m.G0 = q
	Fn2376(m, x)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ax != L {
		goto m
	}
	y = l0 + 48
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 6 {
		goto n
	}
	P = 1
	Q = Fn9547(m, y, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if Q != 0 {
		V = Q
		goto f
	}
	R = y
	S = 9
	T = P
	U = 4
o:
	Fn9530(m, S, T, 0, U, R)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	m.G0 = q + 16
	return
a:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, z-16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(z-8)))
	if n == 0 {
		goto p
	}
	e = z - 12
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 0 {
		goto q
	}
r:
	d = 0
g:
	if d != 0 {
		goto s
	}
t:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = at
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(c) <= 31 {
		goto u
	}
	if uint32(c+128) <= 8 {
		goto v
	}
	if uint32(c-65536) <= 34 {
		goto w
	}
	if uint32(c-65792) <= 32 {
		goto x
	}
	if uint32(c-66048) <= 13 {
		goto y
	}
	if uint32(c-66304) <= 21 {
		goto z
	}
	if uint32(c-66560) <= 8 {
		goto A
	}
	if c&-2 == 66816 {
		goto B
	}
	au = 9007263
C:
	j = au
b:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	Fn8929(m, 0, 2, 8580322, q)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
m:
	N = 1
	Fn9529(m, N, N)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = 0
	R = O
	S = L
	T = x
	U = O
	goto o
n:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	V = aA
	goto f
p:
	W = 0
	Fn11878(m, W, 8605265, W)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
q:
	if n == 0 {
		goto D
	}
	k = 3
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aG != 944111087 {
		i = k
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X == 0 {
		d = n
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	if o == 0 {
		i = k
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if aH != 944111087 {
		i = k
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI != 2 {
		i = k
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if aJ != 0 {
		i = k
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if aK != 0 {
		i = k
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	if aL == 0 {
		d = n
		goto g
	}
	i = k
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	goto r
D:
	i = 1
	goto c
s:
	s = V + 16
	aM = m.G0
	b = aM - 304
	m.G0 = b
	f = b + 152
	I = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = I
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 204
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309032
	aO = Fn28022(m, s)
	a = m.M
	Y = aO + s
	t = s
	A = x
E:
	Z = 0
	aa = 44
	ab = Fn28014(m, t, aa)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aP == aa {
		goto F
	}
	B = Z
G:
	h = t
	C = Z - t
H:
	ac = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ == 32 {
		h = h + ac
		C = C - ac
		goto H
	}
	if B != 0 {
		goto I
	}
	u = Y
J:
	ad = u - 1
	if uint32(ad) <= uint32(h) {
		goto h
	}
	D = ad
	l = C + u
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aR == 32 {
		goto L
	}
	if l < 0 {
		goto M
	}
	w = Fn25472(m, l+1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if w == 0 {
		r = 0
		goto e
	}
	if l != 0 {
		goto N
	}
O:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(w+l))) = uint8(aV)
	ag = w
P:
	r = ag
e:
	aW = m.G0
	p = aW - 288
	m.G0 = p
	ah = Fn26911(m, r, p+160, 30, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ai {
		goto i
	}
	if ai == -127 {
		goto Q
	}
	g = p + 8
	J = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p + 60
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309032
	if 0 < ah {
		goto R
	}
S:
	a3 = Fn26607(m, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
i:
	m.G0 = p + 288
	Fn25474(m, r)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < al {
		goto j
	}
	am = 1
	if al <= 0 {
		goto T
	}
	G = h
U:
	if uint32(G) < uint32(Y) {
		t = G
		A = A + am
		goto E
	}
j:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	bk = Fn26681(m, b, 4106, 0, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn26627(m, f, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn26681(m, b, 4106, 1, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn26627(m, f, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bq {
		goto k
	}
	H = Fn26611(m, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aq = Fn25483(m, s)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aq != 0 {
		goto V
	}
	ar = 0
W:
	if ar == 0 {
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn25474(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	bv = Fn26648(m, H)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if as != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bA | 64
k:
	bB = Fn26607(m, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
l:
	bD = Fn26607(m, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.G0 = b + 304
	goto t
aa:
	if A != 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn25474(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn25483(m, 9357320)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a8
	an = Fn25472(m, 152)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if an != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto l
F:
	B = ab
	goto G
h:
	goto aa
I:
	u = B
	goto J
L:
	ae = 1
	af = D - ae
	if uint32(h) < uint32(af) {
		D = af
		l = l - ae
		goto K
	}
	goto h
M:
	aS = Fn28022(m, h)
	a = m.M
	E = aS + 1
	v = Fn25472(m, E)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if v == 0 {
		r = 0
		goto e
	}
	if E == 0 {
		ag = v
		goto P
	}
	base.MemoryCopy(m, v, h, E)
	r = v
	goto e
N:
	base.MemoryCopy(m, w, h, l)
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto i
R:
	F = p + 160
	aj = ah
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	a0 = Fn26681(m, g, 4106, aZ, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn26627(m, f, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ak = aj - 1
	if ak != 0 {
		F = F + 4
		aj = ak
		goto ad
	}
	goto S
T:
	G = u + am
	goto U
ae:
	bd = Fn26648(m, ao)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi & -65
	goto l
ab:
	ao = Fn26596(m, an, 0, 1114111)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bc != 0 {
		goto ae
	}
	goto ac
af:
	bf = Fn26607(m, ap)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn24939(m, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto ag
V:
	ar = H
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto k
Y:
	bx = Fn26607(m, as)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn24939(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto Z
u:
	bF = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[8])))
	j = bF
	goto b
v:
	bG = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[9])))
	j = bG
	goto b
w:
	bH = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[10])))
	j = bH
	goto b
x:
	bI = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[11])))
	j = bI
	goto b
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[12])))
	j = bJ
	goto b
z:
	bK = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[13])))
	j = bK
	goto b
A:
	bL = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	j = bL
	goto b
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[15])))
	au = bM
	goto C
}
func Fn3655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ag, b, y, C, ah, z, ai, aj, D, E, ak, r, s, F, al int32
	var G, H, am, an, e, f, I, J, K, L, N, ao, t, u, v, w int32
	var ap, j, aq, ar, as, at, au, av, O, P, aw, Q, R, ax, S, T int32
	var U, V, c, g, x, k, h, W, X, ay, i, Y, az, l, A, n int32
	var B, Z, aA, o, aB, aC, aD, aa, aE, aF, aG, aH, ab, ac, aI, aJ int32
	var aK, aL, ad, ae, p, q, aM, af, aN int32
	d = 0
	ag = m.G0
	b = ag - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-4) <= 4294967292 {
		goto n
	}
	z = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 6 {
		goto o
	}
	D = 1
	E = Fn9547(m, z, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if E != 0 {
		r = E
		goto h
	}
	t = 9
	u = z
	v = 4
	w = D
d:
	Fn9530(m, t, w, 0, v, u)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	if g != 0 {
		goto p
	}
	Fn9443(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn9538(m, 2, 8763238, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
j:
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = *(*int32)(unsafe.Add(a, _consts[17]))
	R = Fn9493(m, Q, 4, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	S = Q << 2
	if S != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	T = P
	U = 1
	V = 25540240
	goto i
c:
	if e != 0 {
		goto s
	}
	if f == 0 {
		P = j
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = Fn3615(m, f+16, at, b+4, b, 0, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		goto b
	}
	O = 1
t:
	T = j
	U = O
	V = b
	goto i
u:
	j = base.B2i32(N != 0)
	goto c
v:
	j = 0
	goto c
n:
	C = 1
	Fn9529(m, C, 3)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		t = C
		u = d
		v = 0
		w = d
		goto d
	}
a:
	return
h:
	if y == 1 {
		P = d
		goto j
	}
	s = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 6 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	e = d
	f = an
e:
	if y != 3 {
		j = 0
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 3 {
		j = 1
		goto c
	}
	J = 2
	if I == J {
		goto v
	}
	K = 3
	L = l0 + 80
	N = Fn9550(m, L, K)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if N != 2 {
		goto u
	}
	t = 9
	u = L
	v = J
	w = K
	goto d
o:
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	r = aj
	goto h
w:
	switch F - 1 {
	case 0:
		e = d
		f = d
		goto e
	default:
	case 6:
		goto x
	}
	G = 2
	H = Fn9547(m, s, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if H != 0 {
		e = d
		f = H
		goto e
	}
	t = 9
	u = s
	v = 27
	w = G
	goto d
x:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	e = al
	f = d
	goto e
s:
	aq = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = Fn3614(m, e, b+4, b, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto b
	}
	O = base.B2i32(e != aq)
	goto t
q:
	base.MemoryCopy(m, R, aw, S)
	goto r
k:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	p = Fn28022(m, ae)
	a = m.M
	q = Fn9490(m, p&-8+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	af = q + 16
	if p != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(p+af))) = uint8(aN)
	goto b
p:
	x = 0
	if g != 1 {
		goto A
	}
	n = x
	B = x
B:
	Z = *(*int32)(unsafe.Add(a, uint32(c+B<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 9 <= aA {
		goto C
	}
	o = n + 1
f:
	if o == g {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aa = g - o
	if aa != 1 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE != 22731904 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if aF&2 == 0 {
		goto g
	}
	Fn9443(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ad = 22731904
	goto k
A:
	k = x
	h = c
	W = x
E:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if ay <= 8 {
		goto F
	}
	if k == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h-k<<2))) = X
	i = k
l:
	Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 9 <= az {
		goto H
	}
	l = i + 1
m:
	A = W + 2
	if g&-2 != A {
		k = l
		h = h + 8
		W = A
		goto E
	}
	if g&1 == 0 {
		o = l
		goto f
	}
	n = l
	B = A
	goto B
F:
	i = k + 1
	goto l
G:
	i = 0
	goto l
H:
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(h-i<<2+4))) = Y
		l = i
		goto m
	}
	l = 0
	goto m
C:
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(c+(B-n)<<2))) = Z
		o = n
		goto f
	}
	o = 0
	goto f
D:
	Fn9443(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	if uint32(aC) < 3 {
		goto I
	}
	ab = T
J:
	ac = Fn3641(m, b+12, b+8, 1, c, aa, ab&1, U)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if ac != 0 {
		ad = ac
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	ab = aD
	goto J
y:
	base.MemoryCopy(m, af, ae, p)
	goto z
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, k, l, N, O, P, Q, R, S, t, av, aw, T, U, u, v int32
	var w, V, e, j, x, b, ax, ay, az, W, aA, aB, X, y, Y, Z int32
	var c, g, aC, f, d, aa, z, A, B, ab, ac, C, D, E, F, G int32
	var ad, ae, H, I, aD, J, n, o, af, ag, ah, ai, aj, ak, K, aE int32
	var aF, al, am, an, ao, ap, aq, ar, p, as, at, aG, L, au, h, i int32
	var q, r int32
	s = l1 << 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(k-l) < uint32(s) {
		goto j
	}
	u = l
	v = k
k:
	if l1 == 0 {
		q = u
		r = v
		goto d
	}
	w = l0
	V = l1
	e = u
	j = v
l:
	x = V - 1
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(b) <= 1119 {
		goto m
	}
	if b == 8254 {
		goto n
	}
	if uint32(b+-8192) <= 4351 {
		goto o
	}
	if uint32(b-19968) <= 20991 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(b) < uint32(W) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(aA) <= uint32(b) {
		goto f
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32((b-W)<<1)+uint32(_consts[22]))))
	c = 0
	g = aB
b:
	if b <= 65292 {
		goto q
	}
	switch b - 65504 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if b != 65293 {
		goto u
	}
	f = c
	d = 8541
a:
	if f|base.B2i32(uint32(d) < 32896) != 0 {
		goto v
	}
	aa = 0
w:
	if aa == 0 {
		goto x
	}
	if 255 < uint32(d) {
		p = d
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	h = e + 1
	i = j
c:
	if x != 0 {
		w = w + 4
		V = x
		e = h
		j = i
		goto l
	}
	q = h
	r = i
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	return
j:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	O = 1
	P = k - N - 16
	Q = int32(uint32(P) >> (uint(O) % 32))
	if uint32(s) < uint32(Q) {
		goto y
	}
	R = s
z:
	S = R + P
	t = Fn9507(m, N, O, S, 17)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	if t == 0 {
		q = l
		r = k
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	T = 16
	U = t + T
	u = U + (l - aw) - T
	v = S + U
	goto k
y:
	R = Q
	goto z
e:
	return
g:
	as = int32(uint32(p)>>8) & 255
	if uint32(as) < 95 {
		goto A
	}
	at = 177
B:
	aG = int32(uint32(as+511)>>1) + at
	L = p & 255
	if p&256 != 0 {
		goto C
	}
	au = L + 126
D:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	h = e + 2
	i = j
	goto c
h:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+2)))
	aq = 94
	ar = base.I32_div_u_s(ap, aq)
	p = ar<<8 + (ap-ar*aq+an)&65535
	goto g
m:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[23]))))
	c = 0
	g = ax
	goto b
n:
	f = 0
	d = 126
	goto a
o:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[24]))))
	c = 0
	g = ay
	goto b
p:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[25]))))
	c = 0
	g = az
	goto b
f:
	X = 0
	y = b - 57344
	if 1879 < uint32(y) {
		c = X
		g = X
		goto b
	}
	Y = 94
	Z = base.I32_div_u_s(y&65535, Y)
	c = 1
	g = Z<<8 | (y - Z*Y) + 32545
	goto b
E:
	f = c
	d = 8514
	goto a
i:
	f = c
	d = g & 65535
	goto a
F:
	if b == 8741 {
		goto E
	}
	goto i
G:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aC)
	h = e + 1
	i = j
	goto c
q:
	if b == 0 {
		goto G
	}
	if b != 165 {
		goto F
	}
	f = c
	d = 92
	goto a
t:
	f = c
	d = 8780
	goto a
s:
	f = c
	d = 8562
	goto a
r:
	f = c
	d = 8561
	goto a
u:
	if b != 65340 {
		goto i
	}
	f = c
	d = 8512
	goto a
v:
	aa = d
	goto w
x:
	z = 84
	A = 0
H:
	B = (z + A) >> 1
	ab = B << 2
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[26]))))
	if uint32(b) < uint32(ac) {
		goto I
	}
	if uint32(b) <= uint32(ac) {
		goto J
	}
	C = z
	D = B + 1
K:
	if D < C {
		z = C
		A = D
		goto H
	}
	E = 388
	F = 0
L:
	G = (E + F) >> 1
	ad = G << 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+uint32(_consts[27]))))
	if uint32(b) < uint32(ae) {
		goto M
	}
	if uint32(b) <= uint32(ae) {
		goto N
	}
	H = E
	I = G + 1
O:
	if I < H {
		E = H
		F = I
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3937(m, b, 2754, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	J = x << 1
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(J) <= uint32(n-o) {
		h = o
		i = n
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ag = 1
	ah = n - af - 16
	ai = int32(uint32(ah) >> (uint(ag) % 32))
	if uint32(J) < uint32(ai) {
		goto P
	}
	aj = J
Q:
	ak = aj + ah
	K = Fn9507(m, af, ag, ak, 17)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	if K == 0 {
		q = o
		r = n
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = K
	al = 16
	am = K + al
	h = am + (o - aF) - al
	i = ak + am
	goto c
I:
	C = B
	D = A
	goto K
J:
	an = 11553
	ao = ab + 22140400
	goto h
M:
	H = G
	I = F
	goto O
N:
	an = 37665
	ao = ad + 22142272
	goto h
P:
	aj = ai
	goto Q
A:
	at = 113
	goto B
C:
	au = L - base.B2i32(uint32(L) < 96) + 32
	goto D
}
func Fn3770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, i, j, F, G, H, I, J, K, r, ai, aj, L, N, s, t int32
	var u, O, e, h, v, a, ak, al, am, an, k, w, x, y, z, P int32
	var ao, A, B, ap, aq, ar, Q, as, at, d, au, av, C, l, n, R int32
	var S, T, U, V, W, D, aw, ax, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, c, E, ah, ay, f, g, o, p int32
	q = l1 << 1
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(i-j) < uint32(q) {
		goto i
	}
	s = j
	t = i
j:
	if l1 == 0 {
		o = s
		p = t
		goto d
	}
	u = l0
	O = l1
	e = s
	h = t
k:
	v = O - 1
	a = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(a) <= 1105 {
		goto l
	}
	if uint32(a+-8192) <= 1602 {
		goto m
	}
	if uint32(a-12288) <= 981 {
		goto n
	}
	if uint32(a-19968) <= 20991 {
		goto o
	}
	k = a - 57344
	if uint32(k) <= 2148 {
		goto p
	}
	if a == 63733 {
		E = 255
		goto g
	}
	if uint32(a-63744) <= 302 {
		goto q
	}
	if uint32(a-65072) <= 31 {
		goto r
	}
	if uint32(a-65104) <= 31 {
		goto s
	}
	if 254 < uint32(a-65280) {
		goto e
	}
	Q = a & 255
	if Q == 4 {
		goto t
	}
	if Q != 94 {
		goto u
	}
v:
	c = 41387
b:
	if uint32(c) < 129 {
		E = c
		goto g
	}
	if c != 255 {
		goto w
	}
	E = c
g:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(E)
	f = e + 1
	g = h
c:
	if v != 0 {
		u = u + 4
		O = v
		e = f
		h = g
		goto k
	}
	o = f
	p = g
d:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	return
i:
	F = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	G = 1
	H = i - F - 16
	I = int32(uint32(H) >> (uint(G) % 32))
	if uint32(q) < uint32(I) {
		goto x
	}
	J = q
y:
	K = J + H
	r = Fn9507(m, F, G, K, 17)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto f
	}
	if r == 0 {
		o = j
		p = i
		goto d
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = r
	L = 16
	N = r + L
	s = N + (j - aj) - L
	t = K + N
	goto j
x:
	J = I
	goto y
f:
	return
w:
	ah = 8
	ay = c<<(uint(ah)%32) | int32(uint32(c&65280)>>(uint(ah)%32))
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(ay)
	f = e + 2
	g = h
	goto c
z:
	if uint32(a) <= 58565 {
		goto A
	}
	ab = a + 6970
	ac = 65535
	ad = 96
	ae = base.I32_div_u_s(ab&ac, ad)
	af = (ab - ae*ad) & ac
	if 62 < uint32(af) {
		goto B
	}
	ag = 64
C:
	c = ae<<8 + (ag + af) + 41216
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	Fn3937(m, a, 2764, l2)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	C = v << 1
	l = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(C) <= uint32(l-n) {
		f = n
		g = l
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	S = 1
	T = l - R - 16
	U = int32(uint32(T) >> (uint(S) % 32))
	if uint32(C) < uint32(U) {
		goto D
	}
	V = C
E:
	W = V + T
	D = Fn9507(m, R, S, W, 17)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto f
	}
	if D == 0 {
		o = n
		p = l
		goto d
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = D
	X = 16
	Y = D + X
	f = Y + (n - ax) - X
	g = W + Y
	goto c
e:
	if a != 0 {
		goto h
	}
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(au)
	f = e + 1
	g = h
	goto c
a:
	if d != 0 {
		c = d
		goto b
	}
	goto e
l:
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[28]))))
	d = ak
	goto a
F:
	at = int32(*(*uint16)(unsafe.Add(b, uint32(z)+uint32(_consts[29]))))
	d = at + (a - P)
	goto a
u:
	if uint32(a-65281) <= 92 {
		goto G
	}
	if 5 < uint32(a-65504) {
		goto h
	}
	as = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[30]))))
	d = as
	goto a
m:
	if a == 8254 {
		goto H
	}
	if a == 8764 {
		goto v
	}
	if a == 8728 {
		goto I
	}
	al = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[31]))))
	d = al
	goto a
H:
	c = 41982
	goto b
I:
	c = 41443
	goto b
n:
	am = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[32]))))
	d = am
	goto a
o:
	an = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[33]))))
	d = an
	goto a
p:
	if uint32(a) < 59238 {
		goto z
	}
	w = 27
	x = 0
J:
	y = int32(uint32(w+x) >> 1)
	z = y * 6
	P = int32(*(*uint16)(unsafe.Add(b, uint32(z)+uint32(_consts[34]))))
	if uint32(a) < uint32(P) {
		goto K
	}
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(z)+uint32(_consts[35]))))
	if uint32(a&65535) <= uint32(ao) {
		goto F
	}
	A = w
	B = y + 1
L:
	if uint32(B) < uint32(A) {
		w = A
		x = B
		goto J
	}
	goto e
K:
	A = y
	B = x
	goto L
q:
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[36]))))
	d = ap
	goto a
r:
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[37]))))
	d = aq
	goto a
s:
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[37]))))
	d = ar
	goto a
t:
	c = 41447
	goto b
G:
	c = a - 23392
	goto b
D:
	V = U
	goto E
A:
	Z = base.I32_div_u_s(k&65535, int32(94))
	if uint32(k) < 564 {
		goto M
	}
	aa = 242
N:
	c = (Z+aa)<<8 | (k-Z*94+161)&65535
	goto b
M:
	aa = 170
	goto N
B:
	ag = 65
	goto C
}
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, b, p, C, D, E, F, G, H, I, J, q, K, L, N int32
	var r, O, P, Q, R, s, i, g, h, l, n, S, T, U, V, j int32
	var o, e, t, u, c, W, X, Y, Z, v, aa, ab, ac, ad, w, ae int32
	var af, ag, ah, x, ai, aj, ak, al, y, am, an, ao, ap, z, aq, ar int32
	var as, at, d, f, k, au int32
	_ = U
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto k
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch b & 15 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	default:
	}
a:
	f = 0
e:
	k = f
g:
	au = m.G0
	m.G0 = au + 32
	return k
k:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto a
r:
	d = b + 1
	goto d
q:
	if l0&-9 == 66 {
		d = 0
		goto d
	}
	if l0 == 73 {
		d = 32
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	z = -1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, z, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if 0 <= as {
		goto a
	}
	f = z
	goto e
p:
	if l0&-3 == 64 {
		d = 128
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	y = -1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, y, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if 0 <= ao {
		goto a
	}
	f = y
	goto e
o:
	if l0&-3 == 64 {
		d = 128
		goto d
	}
	if l0 == 40 {
		d = b + 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	x = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, x, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if 0 <= ak {
		goto a
	}
	f = x
	goto e
n:
	switch l0 - 36 {
	case 0:
		goto r
	default:
	case 4:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	w = -1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, w, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if 0 <= ag {
		goto a
	}
	f = w
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	if uint32(l0-33) <= 93 {
		goto t
	}
	v = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, v, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if 0 <= ac {
		goto a
	}
	f = v
	goto e
l:
	if l0 == 27 {
		d = b + 2
		goto d
	}
	p = l0 - 33
	if 62 < uint32(p) {
		goto i
	}
	if b != 32 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0+65344, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if 0 <= E {
		goto a
	}
	k = -1
	goto g
i:
	if 94 < uint32(p) {
		goto j
	}
	if b != 128 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = 129
	goto d
b:
	return 0
j:
	if uint32(l0) <= 127 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto v
	}
	r = -1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = m.T0[q].(func(*base.Module, int32, int32) int32)(m, r, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= P {
		goto a
	}
	f = r
	goto e
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if 0 <= I {
		goto a
	}
	k = -1
	goto g
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0+65216, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if 0 <= L {
		goto a
	}
	k = -1
	goto g
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + R*94
	i = s - 3135
	g = s - 3102
	if g <= 170 {
		goto w
	}
	if 657 < uint32(g-7929) {
		e = i
		goto f
	}
	h = g + 2035
	if 8304 < uint32(g) {
		e = h
		goto f
	}
	if h == 10064 {
		goto x
	}
	if uint32(g-8115) <= 8 {
		goto y
	}
	if h == 10231 {
		goto z
	}
	if h != 10288 {
		goto A
	}
	l = 48
	n = 8419
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = n
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if 0 <= Y {
		goto a
	}
	k = -1
	goto g
f:
	if uint32(e-1128) <= 93 {
		goto B
	}
	if 7807 < uint32(e) {
		goto C
	}
	t = e<<1 + 22056768
D:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if u != 0 {
		c = u
		goto c
	}
C:
	c = -1
	goto c
w:
	switch i - 31 {
	case 0:
		c = 65340
		goto c
	case 1:
		goto E
	case 2:
		goto F
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		e = i
		goto f
	case 29:
		goto G
	case 49:
		goto H
	case 50:
		goto I
	default:
	}
	if i != 137 {
		e = i
		goto f
	}
	c = 65506
	goto c
I:
	c = 65505
	goto c
H:
	c = 65504
	goto c
G:
	c = 65293
	goto c
F:
	c = 8741
	goto c
E:
	c = 65374
	goto c
A:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[38]))))
	if 61440 < uint32(j) {
		goto J
	}
	if 57344 < uint32(j) {
		goto K
	}
	o = j
L:
	if o != 0 {
		c = o
		goto c
	}
	e = h
	goto f
x:
	l = 127471
	n = 127477
	goto h
y:
	l = g - 8066
	n = 8419
	goto h
z:
	l = 127482
	n = 127480
	goto h
J:
	c = j | 65536
	goto c
K:
	o = j | 983040
	goto L
B:
	t = e<<1 + 22137952
	goto D
s:
	d = b + 3
	goto d
}
func Fn4156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, ap, g, w, k, aq, x, ar, y, z, A, h, as, at, B, au int32
	var av, l, C, aw, D, ax, ay, b, n, az, i, d, E, aA, aB, aC int32
	var aD, F, G, H, aE, aF, I, J, K, L, N, aG, aH, O, o, c int32
	var p, q, aI, j, e, P, Q, aJ, aK, aL, R, S, T, aM, aN, U int32
	var V, W, X, Y, aO, aP, Z, r, aQ, aa, aR, ab, f, aS, ac, ad int32
	var s, ae, aT, t, af, ag, ah, aU, ai, aj, aV, ak, al, u, am, aW int32
	var an, aX, aY, aZ, a0, a1, a2, a3, ao, a4, a5, a6 int32
	_ = aX
	v = 0
	Fn11414(m, l1, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[39]))
	if g == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[40]))
	if 0 < w {
		goto o
	}
	y = g
p:
	Fn28045(m, y)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = z
	A = *(*int32)(unsafe.Add(a, _consts[41]))
	if A == z {
		goto d
	}
	h = A
q:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn595(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn28045(m, h)
	a = m.M
	if B != 0 {
		h = B
		goto q
	}
d:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if au == 1 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(a, _consts[43]))
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if C&64 != 0 {
		goto e
	}
	if C&128 != 0 {
		goto t
	}
	Fn9443(m, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	D = *(*int32)(unsafe.Add(a, _consts[44]))
	if D == 0 {
		goto f
	}
	Fn28045(m, D)
	a = m.M
f:
	return 0
a:
	return 0
o:
	k = g
u:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn28045(m, aq)
	a = m.M
	x = k + 12
	if uint32(x) < uint32(g+w*12) {
		k = x
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, _consts[39]))
	y = ar
	goto p
v:
	ax = *(*int32)(unsafe.Add(a, _consts[45]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	if ay == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	if b != 0 {
		goto w
	}
x:
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	if c == 0 {
		goto g
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q == p {
		r = p
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = q
	e = aI + q*24
y:
	P = e - 24
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e-16))))
	if Q == 0 {
		goto b
	}
	if Q == 14 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aK != 1 {
		goto i
	}
	r = j
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
g:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aa = *(*int32)(unsafe.Add(a, _consts[49]))
	if aa != 0 {
		goto z
	}
A:
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if am&64 != 0 {
		goto j
	}
	if am&128 != 0 {
		goto B
	}
	Fn9443(m, u)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	an = *(*int32)(unsafe.Add(a, _consts[44]))
	if an != 0 {
		goto C
	}
D:
	if aQ&1 == 0 {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn28045(m, aZ)
	a = m.M
F:
	a0 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[51])) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[55])) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[56]))
	ao = Fn11258(m, a3, 8738925, 12)
	a = m.M
	if ao != 0 {
		goto G
	}
H:
	a6 = 0
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(a6)
	goto f
r:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if av&1 != 0 {
		goto v
	}
	goto s
t:
	Fn28045(m, l)
	a = m.M
	goto e
w:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n == 0 {
		o = v
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = n
	d = az + n*24
I:
	E = d - 24
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d-16))))
	if aA == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == 1 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD - 1
	F = 24
	G = i*F - F
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d-8)))
	I = H + (aE|aF)<<2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if G != J {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
l:
	O = i - 1
	if O != 0 {
		i = O
		d = E
		goto I
	}
	o = v
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	goto x
J:
	o = i
	goto k
K:
	K = J
L:
	L = K + H
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N != G {
		K = N
		goto L
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aG
	goto l
M:
	r = p
	goto h
b:
	Z = j - 1
	if Z != 0 {
		j = Z
		e = P
		goto y
	}
	goto M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL - 1
	R = 24
	S = j*R - R
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e-8)))
	U = T + (aM|aN)<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if S == V {
		aP = *(*int32)(unsafe.Add(a, uint32(e-12)))
		*(*int32)(unsafe.Add(a, uint32(U))) = aP
		goto b
	}
	W = V
N:
	X = W + T
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y != S {
		W = Y
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aO
	goto b
z:
	aR = *(*int32)(unsafe.Add(a, _consts[58]))
	ab = aa * 24
	f = aR
O:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if aS == 0 {
		goto m
	}
	ac = f + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	s = *(*int32)(unsafe.Add(a, _consts[59]))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ae <= 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aT
	af = ae
P:
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if uint32(ad) < uint32(ah) {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if uint32(ah+aU) <= uint32(ad) {
		goto n
	}
	aj = 1
Q:
	if aj == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	Fn11315(m, 25533056, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
m:
	ak = 24
	al = ab - ak
	if al != 0 {
		ab = al
		f = f + ak
		goto O
	}
	goto A
c:
	aj = 0
	goto Q
n:
	ai = af - 1
	if ai != 0 {
		t = t + 4
		af = ai
		goto P
	}
	goto c
B:
	Fn28045(m, u)
	a = m.M
	goto j
C:
	Fn28045(m, an)
	a = m.M
	goto D
E:
	aX = 25648844
	aY = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[61])) = aY
	*(*int32)(unsafe.Add(a, _consts[60])) = 3181
	goto F
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a5 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a5
	goto H
}
func Fn4200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, h, X, d, Y, z, Z, aa, v, i, ab, A, j, B, ac int32
	var C, ad, D, ae, k, af, e, ag, E, ah, ai, w, l, aj, F, n int32
	var G, ak, H, al, I, am, o, an, f, ao, J, ap, aq, x, p, ar int32
	var K, q, L, as, N, at, O, au, av, r, P, c, s, aw, g, ax int32
	var Q, ay, az, y, t, aA, R, u, S, aB, T, aC, U, aD, aE, V int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l2 + W
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto b
	}
	if h&1 != 0 {
		goto f
	}
	j = h + l2
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ac == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B | 64
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ad & -257
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ae & -33
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto c
	}
	if k&1 != 0 {
		goto i
	}
	n = k + l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ak == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G | 64
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = al & -257
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = am & -33
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto d
	}
	if o&1 != 0 {
		goto l
	}
	q = o + l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if as == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L | 64
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = at & -257
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = au & -33
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if av != 0 {
		goto o
	}
p:
	return
q:
	Fn4241(m, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn12165(m, aQ, -1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn4241(m, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn12165(m, aN, -1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn4241(m, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn12165(m, aK, -1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn4241(m, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn12165(m, aH, -1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = *(*int32)(unsafe.Add(a, _consts[64]))
	d = X + h&-2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if Y != 0 {
		goto u
	}
	z = Fn4243(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d == z {
		goto v
	}
	A = z
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	goto b
a:
	return
v:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = aa + 17
	i = Fn4227(m, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if i == 0 {
		goto t
	}
	if v != 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(i))) = 2018634629121
	A = i
	goto w
x:
	base.MemoryCopy(m, i, d, v)
	goto y
g:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B | 320
	goto h
i:
	af = *(*int32)(unsafe.Add(a, _consts[64]))
	e = af + k&-2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ag != 0 {
		goto z
	}
	E = Fn4243(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e == E {
		goto A
	}
	F = E
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	goto c
A:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = ai + 17
	l = Fn4227(m, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if l == 0 {
		goto s
	}
	if w != 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l))) = 2018634629121
	F = l
	goto B
C:
	base.MemoryCopy(m, l, e, w)
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G | 320
	goto k
l:
	an = *(*int32)(unsafe.Add(a, _consts[64]))
	f = an + o&-2
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ao != 0 {
		goto E
	}
	J = Fn4243(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f == J {
		goto F
	}
	K = J
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	goto d
F:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = aq + 17
	p = Fn4227(m, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if p == 0 {
		goto r
	}
	if x != 0 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(p))) = 2018634629121
	K = p
	goto G
H:
	base.MemoryCopy(m, p, f, x)
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L | 320
	goto n
o:
	r = b + 40
	P = 0
J:
	c = r - 8
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto e
	}
	if s&1 != 0 {
		goto K
	}
	u = l2 + s
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	S = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if aB == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = S | 64
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aC & -257
M:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aD & -33
e:
	Fn4198(m, r, l1, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	V = P + 1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(V) < uint32(aF) {
		r = r + 24
		P = V
		goto J
	}
	goto p
K:
	aw = *(*int32)(unsafe.Add(a, _consts[64]))
	g = aw + s&-2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ax != 0 {
		goto N
	}
	Q = Fn4243(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if g == Q {
		goto O
	}
	R = Q
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto e
O:
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = az + 17
	t = Fn4227(m, y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if t == 0 {
		goto q
	}
	if y != 0 {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(t))) = 2018634629121
	R = t
	goto P
Q:
	base.MemoryCopy(m, t, g, y)
	goto R
L:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = S | 320
	goto M
}
func Fn4501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, bz, q, e, av, bA, bB, bC, aw, bD, bE, b, bF, bG, bH, c int32
	var bI, bJ, ax, bK, ay, G, r, Z, az, aA, aB, bL, aC, aD, aE, aF int32
	var aG, aa, aH, aI, aJ, aK, bM, aL, ab, aM, ac, bN, bO, bP, bQ, aN int32
	var bR, H, bS, s, h, bT, bU, aO, bV, j, bW, bX, bY, aP, bZ, b0 int32
	var b1, b2, b3, b4, b5, i, I, b6, b7, ad, aQ, aR, t, aS, aT, ae int32
	var f, J, aU, u, aV, af, aW, b8, v, K, b9, L, ag, N, aX, O int32
	var w, k, x, ah, aY, ai, aZ, a0, aj, ak, y, z, P, Q, a1, R int32
	var A, B, d, ca, a2, cb, a3, al, cc, cd, ce, cf, a4, cg, a5, ch int32
	var C, ci, a6, cj, ck, cl, cm, S, cn, a7, a8, a9, ba, am, l, an int32
	var D, bb, ao, bc, bd, T, U, be, bf, co, bg, bh, bi, bj, ap, n int32
	var aq, E, bk, ar, bl, bm, V, W, bn, bo, cp, bp, bq, br, bs, as int32
	var o, at, F, bt, au, bu, bv, X, Y, bw, bx, cq, by, cr, g int32
	var cs float64
	_ = b0
	p = 0
	bz = m.G0
	q = bz - 16
	m.G0 = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av == p {
		g = p
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bB = Fn27190(m, av, bA-1, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b = Fn27188(m, bD, bE-1, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c = Fn27189(m, bG, bH-1, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(bJ+l1<<2)))
	switch ax - 16 {
	case 0:
		goto t
	case 1:
		goto u
	case 2, 3, 4, 6, 8, 9:
		goto v
	case 5, 7:
		goto w
	case 10:
		goto x
	default:
	}
	if uint32(ax-700) < 2 {
		goto y
	}
v:
	if 2 <= uint32(c) {
		goto z
	}
	if c == 0 {
		goto A
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cm = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[65])))
	S = cm
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	cn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if cn&64 != 0 {
		goto B
	}
	a7 = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a7
b:
	g = 1
c:
	m.G0 = q + 16
	return g
a:
	return 0
s:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aw
	g = aw
	goto c
y:
	a8 = 8393360
	if c == 0 {
		goto D
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a9 == 0 {
		goto E
	}
	ba = 1
	am = b + ba
	l = a8
	an = c - ba
	D = a9
F:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if D != bb {
		T = l
		U = D
		goto d
	}
	if bb == 0 {
		T = l
		U = D
		goto d
	}
	if an == 0 {
		T = l
		U = D
		goto d
	}
	ao = 1
	bc = l + ao
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bd != 0 {
		am = am + ao
		l = bc
		an = an - ao
		D = bd
		goto F
	}
	T = bc
	U = 0
d:
	be = T
	bf = U
G:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	bg = bf - co
H:
	if bg == 0 {
		goto I
	}
	bh = 8393359
	if c == 0 {
		goto J
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bi == 0 {
		goto K
	}
	bj = 1
	ap = b + bj
	n = bh
	aq = c - bj
	E = bi
L:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if E != bk {
		V = n
		W = E
		goto e
	}
	if bk == 0 {
		V = n
		W = E
		goto e
	}
	if aq == 0 {
		V = n
		W = E
		goto e
	}
	ar = 1
	bl = n + ar
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bm != 0 {
		ap = ap + ar
		n = bl
		aq = aq - ar
		E = bm
		goto L
	}
	V = bl
	W = 0
e:
	bn = V
	bo = W
M:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	bp = bo - cp
N:
	if bp == 0 {
		goto O
	}
	bq = 9069352
	if c == 0 {
		goto P
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if br == 0 {
		goto Q
	}
	bs = 1
	as = b + bs
	o = bq
	at = c - bs
	F = br
R:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != bt {
		X = o
		Y = F
		goto f
	}
	if bt == 0 {
		X = o
		Y = F
		goto f
	}
	if at == 0 {
		X = o
		Y = F
		goto f
	}
	au = 1
	bu = o + au
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bv != 0 {
		as = as + au
		o = bu
		at = at - au
		F = bv
		goto R
	}
	X = bu
	Y = 0
f:
	bw = X
	bx = Y
S:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	by = bx - cq
T:
	if by == 0 {
		goto U
	}
	cs = Fn11789(m, b, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l2))) = cs
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac
	goto b
u:
	i = 0
	if b == i {
		R = i
		goto g
	}
	I = Fn28022(m, b)
	a = m.M
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b6 != 92 {
		goto l
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if b7 != 120 {
		goto l
	}
	ad = 1
	aQ = int32(uint32(I-2) >> (uint(ad) % 32))
	if uint32(aQ) <= uint32(ad) {
		goto V
	}
	aR = aQ
W:
	t = Fn28044(m, aR)
	a = m.M
	if t == 0 {
		R = i
		goto g
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aS != 0 {
		goto X
	}
	aX = t
Y:
	P = aX - t
	Q = t
m:
	a1 = Fn28047(m, Q, P+1)
	a = m.M
	if a1 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q+8))) = P
	R = a1
g:
	A = R
aa:
	if A == 0 {
		g = p
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d = Fn9490(m, B&-8+24)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	a2 = d + 16
	if B != 0 {
		goto ab
	}
ac:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+B))) = uint8(cb)
	a3 = 1
	al = Fn9175(m, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(al)+88))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l2))) = cd
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(al)+64)))
	cf = ce | 16
	*(*uint16)(unsafe.Add(a, uint32(al)+64)) = uint16(cf)
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a4&64 != 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = cg - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto n
	}
	if a4&128 != 0 {
		goto ad
	}
	Fn9443(m, d)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
n:
	Fn28045(m, A)
	a = m.M
	g = a3
	goto c
x:
	ac = Fn28006(m, b, q+12, 10)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if l3 == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bO != 3 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aN = Fn27202(m, bQ, ac, 262144)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if aN < 0 {
		g = p
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bS = m.G0
	s = bS - 16
	m.G0 = s
	h = Fn9498(m, 1, 32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H-8)))
	aO = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aN
	bV = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bV
	j = Fn9233(m, 22762416, h, 0, 8994880)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if j != 0 {
		goto ae
	}
	Fn9443(m, h)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
af:
	m.G0 = s + 16
	if j == 0 {
		g = p
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l2))) = b3
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+64)))
	b5 = b4 | 16
	*(*uint16)(unsafe.Add(a, uint32(j)+64)) = uint16(b5)
	goto b
w:
	G = b
o:
	r = G + 1
	Z = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	az = Z & 255
	if az == 32 {
		G = r
		goto o
	}
	if 4294967290 < uint32(Z-14) {
		G = r
		goto o
	}
	aA = 1
	switch az - 43 {
	case 0:
		aB = aA
		goto p
	default:
	case 2:
		goto ag
	}
	aC = r - 1
	aD = Z
	aE = aA
ah:
	aF = 0
	aG = aD - 48
	if uint32(aG) <= 9 {
		goto ai
	}
	ab = aF
aj:
	if aE != 0 {
		goto ak
	}
	aM = ab
al:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = aM
	goto b
t:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bK == 116 {
		goto am
	}
	ay = 2
an:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ay
	goto b
am:
	ay = 3
	goto an
p:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	aC = r
	aD = bL
	aE = aB
	goto ah
ag:
	aB = 0
	goto p
ai:
	aa = aC + 1
	aH = aG
	aI = aF
ao:
	aJ = 10
	aK = aI*aJ - aH
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aL = bM - 48
	if uint32(aL) < uint32(aJ) {
		aa = aa + 1
		aH = aL
		aI = aK
		goto ao
	}
	ab = aK
	goto aj
ak:
	aM = 0 - ab
	goto al
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bX + 1
	bY = *(*int32)(unsafe.Add(a, uint32(aO)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	b0 = Fn11304(m, bY, bZ, s)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto af
l:
	O = Fn28044(m, I+1)
	a = m.M
	if O == 0 {
		R = i
		goto g
	}
	if I == 0 {
		P = i
		Q = O
		goto m
	}
	w = i
	k = i
ap:
	x = w + 1
	ah = b + w
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aY != 92 {
		aj = aY
		ak = x
		goto q
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	if ai == 92 {
		goto aq
	}
	if ai&252 != 48 {
		goto ar
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+2))))
	if aZ&248 != 48 {
		goto as
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+3))))
	if a0&248 != 48 {
		goto at
	}
	aj = ai<<6 + aZ<<3 + a0 + 80
	ak = w + 4
q:
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(aj)
	y = ak
	z = k + 1
h:
	if uint32(y) < uint32(I) {
		w = y
		k = z
		goto ap
	}
	P = z
	Q = O
	goto m
V:
	aR = ad
	goto W
X:
	aT = aS
	ae = b + 2
	f = t
au:
	J = ae + 1
	aU = aT & 255
	if 126 < uint32(aU) {
		goto av
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if u == 0 {
		goto aw
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[66]))))
	if aV == 255 {
		goto ax
	}
	af = ae + 2
	if 126 < uint32(u) {
		v = af
		K = f
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[66]))))
	if aW == 255 {
		v = af
		K = f
		goto i
	}
	b8 = aW | aV<<4
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b8)
	v = af
	K = f + 1
i:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	L = b9
	ag = v
	N = K
r:
	if L&255 != 0 {
		aT = L
		ae = ag
		f = N
		goto au
	}
	aX = N
	goto Y
av:
	v = J
	K = f
	goto i
aw:
	L = u
	ag = J
	N = f
	goto r
ax:
	L = u
	ag = J
	N = f
	goto r
aq:
	aj = 92
	ak = w + 2
	goto q
ar:
	y = x
	z = k
	goto h
as:
	y = x
	z = k
	goto h
at:
	y = x
	z = k
	goto h
Z:
	Fn28045(m, Q)
	a = m.M
	A = 0
	goto aa
ab:
	base.MemoryCopy(m, a2, A, B)
	goto ac
ad:
	Fn28045(m, d)
	a = m.M
	Fn28045(m, A)
	a = m.M
	g = a3
	goto c
z:
	C = Fn9493(m, c, 1, 24)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	a6 = C + 16
	if c != 0 {
		goto ay
	}
az:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(c+a6))) = uint8(cj)
	S = C
	goto j
ay:
	base.MemoryCopy(m, a6, b, c)
	goto az
A:
	ck = *(*int32)(unsafe.Add(a, _consts[67]))
	S = ck
	goto j
B:
	a7 = 6
	goto C
D:
	bg = 0
	goto H
E:
	be = a8
	bf = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9218868437227405312
	goto b
J:
	bp = 0
	goto N
K:
	bn = bh
	bo = 0
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l2))) = -4503599627370496
	goto b
P:
	by = 0
	goto T
Q:
	bw = bq
	bx = 0
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto b
}
func Fn4567(m *base.Module, l0 int32) {
	a := m.M
	var n, o, g, p, q, c, r, s, t, f, u, v, h, w, x, y int32
	var i, z, A, j, B, C, k, D, E, d, F, G, H, b, I, J int32
	var K, l, L, N, e, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	n = 0
	base.MemoryFill(m, l0, n, int32(204))
	Fn11260(m, l0+160, n, n, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = Fn9441(m, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+38)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	Q = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	S = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(g)+30)) = S
	c = Fn9441(m, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 184683593728
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	T = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
	W = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
	X = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = X
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+55)) = t
	f = Fn9441(m, 56)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	Y = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ab
	h = Fn9441(m, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+27)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	ac = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ac
	y = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(h)+23)) = y
	i = Fn9441(m, 128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 468151435264
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	base.MemoryCopy(m, i+16, int32(8690096), int32(109))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+125)) = uint8(A)
	j = Fn9441(m, 696)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2916282793984
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	base.MemoryCopy(m, j+16, int32(8690206), int32(679))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+695)) = uint8(C)
	k = Fn9441(m, 208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 807453851648
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	base.MemoryCopy(m, k+16, int32(8728733), int32(188))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+204)) = uint8(E)
	d = Fn9441(m, 64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 188978561024
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	ad = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ah
	H = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = H
	b = Fn9441(m, 80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 244813135872
	*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
	ai = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	J = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(K)
	l = Fn9441(m, 560)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2306397437952
	*(*int64)(unsafe.Add(a, uint32(l))) = 644245094401
	base.MemoryCopy(m, l+16, int32(8728922), int32(537))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+553)) = uint8(N)
	e = Fn9441(m, 64)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 171798691840
		*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
		P = 0
		*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(P)
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
		ap = *(*int64)(unsafe.Add(a, _consts[97]))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = ap
		aq = *(*int64)(unsafe.Add(a, _consts[98]))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aq
		ar = *(*int64)(unsafe.Add(a, _consts[99]))
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ar
		as = *(*int64)(unsafe.Add(a, _consts[100]))
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = as
		at = *(*int64)(unsafe.Add(a, _consts[101]))
		*(*int64)(unsafe.Add(a, uint32(e)+48)) = at
		return
	}
a:
	return
}
func Fn4758(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, al, am, an, D, ao, ap, c, E, aq, F, ar, as, at, au int32
	var av, G, aw, ax, n, H, I, J, ay, az, K, aA, aB, o, d, aC int32
	var aD, p, q, r, L, N, O, s, P, t, aE, Q, aF, aG, u, v int32
	var aH, R, w, S, h, i, aI, T, aJ, aK, U, x, V, y, j, W int32
	var aL, aM, aN, aO, aP, aQ, aR, z, e, f, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, X, a3, a4, a5, Y, a6, a7, a8, a9, k, A int32
	var Z, aa, ba, bb, B, ab, bc, bd, be, bf, bg, g, C, ac, ad, ae int32
	var l, bh, af, bi, bj, bk, bl, ag, ah, ai, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, aj, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, aw, ay, aA, aE, aF, aQ, a1, a8, be, bp, bB, bE, bK
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 76
	am = Fn9565(m, al, 9053415, b - -64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	c = D - ap
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E == 0 {
		goto n
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if at != 1 {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(E)+228)))
	if au&128 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[103]))
	G = 0
	aw = Fn10008(m, av, G, 8402222, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
n:
	aq = *(*int32)(unsafe.Add(a, _consts[104]))
	F = 0
	ar = Fn10008(m, aq, F, 8490653, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
e:
	*(*int64)(unsafe.Add(a, _consts[105])) = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(n)+228)))
	if H&128 != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o != aC {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = 0
	if o == p {
		t = p
		goto g
	}
	q = d + 16
	r = aD
	L = o
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if N == O {
		goto q
	}
	t = N - O
g:
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	if H&64 != 0 {
		goto r
	}
	K = 0
	aA = Fn10008(m, I, K, 8779884, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
r:
	J = 0
	ay = Fn10008(m, I, J, 8779530, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	aE = 25547412
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == 0 {
		goto s
	}
	u = Q
t:
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	aH = *(*int32)(unsafe.Add(a, _consts[108]))
	R = *(*int32)(unsafe.Add(a, uint32(v+(aH|u)<<2)))
	if R == -1 {
		goto u
	}
	w = R + v
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S == d {
		y = w
		goto h
	}
	h = w
	i = S
v:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aI != u {
		goto d
	}
	if i == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != aJ {
		goto d
	}
	aK = Fn28009(m, i+16, d+16, T)
	a = m.M
	if aK == 0 {
		y = h
		goto h
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U == -1 {
		goto w
	}
	x = U + v
	V = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if V != d {
		h = x
		i = V
		goto v
	}
	y = x
h:
	j = y
i:
	if j != 0 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = z + 16
	f = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aS = Fn28008(m, e, 47, f)
	a = m.M
	if aS != 0 {
		goto c
	}
	aT = Fn28008(m, e, 92, f)
	a = m.M
	if aT != 0 {
		goto c
	}
	aU = Fn28008(m, e, 58, f)
	a = m.M
	if aU != 0 {
		goto c
	}
	aV = Fn28008(m, e, 59, f)
	a = m.M
	if aV != 0 {
		goto c
	}
	aW = Fn28008(m, e, 10, f)
	a = m.M
	if aW != 0 {
		goto c
	}
	aX = Fn28008(m, e, 13, f)
	a = m.M
	if aX == 0 {
		goto j
	}
c:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[103]))
	a1 = Fn10008(m, a0, 0, 9284811, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
q:
	s = 1
	P = L - s
	if P != 0 {
		q = q + s
		r = r + s
		L = P
		goto p
	}
	t = p
	goto g
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+229)))
	if a3&1 == 0 {
		k = X
		goto k
	}
	a4 = Fn4885(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != -1 {
		k = Y
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int32)(unsafe.Add(a, _consts[109]))
	a8 = Fn10008(m, a7, 0, 8787984, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
s:
	aF = Fn11774(m, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = aG
	goto t
u:
	j = 0
	goto i
w:
	j = 0
	goto i
x:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = Fn4895(m, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aP = *(*int32)(unsafe.Add(a, _consts[109]))
	aQ = Fn10008(m, aP, 0, 8538214, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
k:
	A = 0
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if Z == A {
		g = k
		C = A
		goto l
	}
	aa = 25547412
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = Fn11258(m, aa, ba, Z)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = 0
	if bb == ab {
		g = B
		C = ab
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	be = Fn11318(m, aa, bc, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bg
	C = 1
l:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ae
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(g)+228)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if bi != 0 {
		goto y
	}
	ag = A
	ah = af
z:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ag
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+228)))
	bn = bm & 65534
	*(*uint16)(unsafe.Add(a, uint32(ai)+228)) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = Fn4823(m, bo, b+72)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if br != 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bK = Fn11291(m, 25547412, bJ, b+80)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if l != 0 {
		goto B
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	bj = Fn9500(m, ad+16, ae)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = bj
	ah = bl
	goto z
A:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn9443(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = l
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = ac
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+228)))
	by = bx&65534 | bh&1
	*(*uint16)(unsafe.Add(a, uint32(aj)+228)) = uint16(by)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int32)(unsafe.Add(a, _consts[109]))
	bB = Fn10008(m, bA, 0, 8580673, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if C != 0 {
		goto C
	}
D:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9443(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
C:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = Fn11298(m, 25547412, l, ac, b+80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto D
B:
	Fn9443(m, l)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn4833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var X, c, e, i, Y, Z, B, aa, f, s, ab, ac, ad, C, D, ae int32
	var af, j, k, ag, ah, E, ai, l, aj, ak, F, al, am, an, G, ao int32
	var ap, aq, ar, b, as, g, at, au, h, av, n, H, I, t, J, K int32
	var u, aw, L, ax, ay, az, o, aA, N, aB, aC, aD, aE, O, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, P, aO, aP, v, w, aQ, Q, x, R int32
	var p, q, aR, S, aS, aT, T, y, U, z, r, aU, aV, aW, aX, A int32
	var aY, aZ, a0, a1, a2, V, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, W, be, bf, bg, bh, bi, d int32
	_, _, _, _, _, _, _, _, _ = aq, aD, aJ, aN, aO, aY, a1, a9, bc
	X = m.G0
	c = X - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	e = -1
	i = l0 + 16
	Y = Fn8912(m, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = e
		goto b
	}
	B = Fn9269(m, i, 8992232, 18, c+60, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if B != 0 {
		goto l
	}
	if f == 0 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto c
	}
	Fn9443(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	if l2 != 0 {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ap&1 == 0 {
		goto e
	}
	if l3&8 == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	aq = Fn11852(m, l5, 0, 8401689, c+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 80
	return d
a:
	return 0
l:
	if f != 0 {
		goto m
	}
	s = l0
n:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ac = Fn4836(m, B, s+16, ab, l1, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l == 0 {
		d = e
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aj&64 != 0 {
		d = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	F = ak - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		d = e
		goto b
	}
	Fn9443(m, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = e
	goto b
m:
	s = f
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+228)))
	if D&128 == 0 {
		goto p
	}
q:
	af = D | 4
	*(*uint16)(unsafe.Add(a, uint32(C)+228)) = uint16(af)
r:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k == j {
		d = j
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ag&64 != 0 {
		d = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	E = ah - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		d = j
		goto b
	}
	Fn9443(m, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = j
	goto b
p:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if ae&1 != 0 {
		goto r
	}
	goto q
e:
	b = Fn9498(m, 1, 232)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = Fn8910(m, i, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	h = Fn28022(m, g)
	a = m.M
	av = Fn28022(m, g)
	a = m.M
	n = Fn28010(m, g, 47, av+1)
	a = m.M
	if n == 0 {
		goto f
	}
	H = h + g
	I = H - n
	t = Fn28008(m, n, 46, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if n == t {
		goto t
	}
	u = t
u:
	if u == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H - u
f:
	Fn11260(m, b+36, 112, 3602, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = 0
	Fn11260(m, b+124, 4, L, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	Fn11260(m, b+80, 4, 0, int32(uint32(ay&256)>>8))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = Fn9490(m, h&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	N = o + 16
	if h != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(h+N))) = uint8(aB)
	Fn9443(m, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9206784
	aD = Fn9116(m, b+20, 12, 8580673, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	aG = base.B2i32(l1 == O) | aF&65522 | 12
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aG)
	Fn4834(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	aJ = Fn11291(m, 25547364, aI, c - -64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if l2 != 0 {
		goto x
	}
	if l1 != 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bf = Fn9500(m, W+16, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	d = 0
	goto b
s:
	Fn9443(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = e
	goto b
t:
	J = 1
	K = Fn28008(m, n+J, 46, I-J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	u = K
	goto u
v:
	base.MemoryCopy(m, N, g, h)
	goto w
x:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	aM = aL | 192
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aM)
	goto g
y:
	aN = 25547412
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto z
	}
	v = P
A:
	w = *(*int32)(unsafe.Add(a, _consts[107]))
	aQ = *(*int32)(unsafe.Add(a, _consts[108]))
	Q = *(*int32)(unsafe.Add(a, uint32(w+(aQ|v)<<2)))
	if Q == -1 {
		goto B
	}
	x = Q + w
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if R == l1 {
		z = x
		goto h
	}
	p = x
	q = R
C:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != v {
		goto d
	}
	if q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S != aS {
		goto d
	}
	aT = Fn28009(m, q+16, l1+16, S)
	a = m.M
	if aT == 0 {
		z = p
		goto h
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if T == -1 {
		goto D
	}
	y = T + w
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U != l1 {
		p = y
		q = U
		goto C
	}
	z = y
h:
	r = z
i:
	if r == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = Fn4895(m, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX + A
	aY = Fn11852(m, l5, 4096, 8779629, c+A)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = Fn11316(m, 25547364, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = e
	goto b
j:
	V = l1 + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = Fn9500(m, V, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	a7 = Fn11291(m, 25547412, l1, c - -64)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto g
	}
	if l3&8 != 0 {
		goto E
	}
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = Fn11316(m, 25547364, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = e
	goto b
z:
	aO = Fn11774(m, l1)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = aP
	goto A
B:
	r = 0
	goto i
D:
	r = 0
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	a9 = Fn11852(m, l5, 0, 8797741, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aq, ar, K, g, as, L, t, at, N, k, au, av, u, b, aw int32
	var O, P, l, f, Q, n, R, v, ax, C, S, T, U, V, W, w int32
	var ay, az, aA, aB, aC, aD, aE, aF, o, aG, X, aH, x, y, D, z int32
	var E, c, A, h, F, aI, Y, Z, B, aJ, aa, ab, G, p, aK, aL int32
	var aM, aN, H, ac, e, i, ad, j, ae, q, aO, I, af, ag, ah, ai int32
	var aj, ak, al, d, am, aP, aQ, aR, r, aS, aT, s, aU, an, ao, ap int32
	var aV, aW int32
	if uint32(l1) < 3 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[110]))
	if J == 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aq != 46 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ar != 47 {
		goto b
	}
	K = l1 + J + 1
	g = Fn9490(m, K&-8+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	L = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	t = *(*int32)(unsafe.Add(a, _consts[110]))
	if t == L {
		u = t
		b = g
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[111]))
	base.MemoryCopy(m, g+16, at, t)
	u = t
	b = g
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	O = 47
	P = base.B2i32(aw == O)
	l = l0 + P
	f = l0 + l1
	Q = Fn28008(m, l, O, f-l)
	a = m.M
	if Q == 0 {
		goto l
	}
	n = Q
	R = l0 + P
	v = l
m:
	if n != v {
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ax != 47 {
		goto g
	}
	C = 1
	S = R + C
	T = v + C
	U = n + C
	V = Fn28008(m, U, 47, f-U)
	a = m.M
	if V != 0 {
		n = V
		R = S
		v = T
		goto m
	}
	W = S
	w = T
n:
	switch f - W {
	case 0:
		d = u
		goto c
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn9443(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = Fn9490(m, l1&-8+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	X = o + 16
	if l1 != 0 {
		goto q
	}
r:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+X))) = uint8(aH)
	return o
b:
	N = l1 + 2
	k = Fn9490(m, N&-8+24)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		av = 47
		*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(av)
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
		u = 1
		b = k
		goto f
	}
a:
	return 0
c:
	am = b + 16
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(am+d))) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aQ&64 != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if aR != 1 {
		goto h
	}
	r = Fn9495(m, b, 1, d, 24)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	aT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aT & -513
	return r
g:
	x = b + 16
	y = n
	D = u
	z = v
i:
	E = y
	c = D
	A = z
	h = y - z
s:
	if uint32(h) < 2 {
		goto j
	}
	F = h
t:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F+(A-1)))))
	if aI != 46 {
		goto j
	}
	Y = F - 1
	if Y != 0 {
		F = Y
		goto t
	}
	Z = 0
	if uint32(c) < 2 {
		G = Z
		p = c
		goto k
	}
	B = c
u:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B+(b+15)))))
	if aJ == 47 {
		goto v
	}
	aa = 1
	ab = B - aa
	if uint32(aa) < uint32(ab) {
		B = ab
		goto u
	}
	G = Z
	p = 1
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aK != 47 {
		goto w
	}
	e = G + p
e:
	if E == f {
		d = e
		goto c
	}
	i = E + 1
	ad = Fn28008(m, i, 47, f-i)
	a = m.M
	if ad == 0 {
		goto x
	}
	j = ad
	ae = i
	q = i
y:
	if j != q {
		y = j
		D = e
		z = q
		goto i
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aO != 47 {
		y = j
		D = e
		z = q
		goto i
	}
	I = 1
	af = ae + I
	ag = q + I
	ah = j + I
	ai = Fn28008(m, ah, 47, f-ah)
	a = m.M
	if ai != 0 {
		j = ai
		ae = af
		q = ag
		goto y
	}
	aj = af
	ak = ag
z:
	al = l0 - aj + l1
	if al != 0 {
		E = f
		c = e
		A = ak
		h = al
		goto s
	}
	d = e
	goto c
l:
	W = l
	w = l
	goto n
p:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aB != 46 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if aC != 46 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn9443(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[112]))
	return aE
o:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ay != 46 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn9443(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[112]))
	return aA
q:
	base.MemoryCopy(m, X, l0, l1)
	goto r
j:
	if h == 1 {
		goto A
	}
B:
	if 2 <= uint32(c) {
		goto C
	}
	H = c
D:
	ac = h + 1
	if ac != 0 {
		goto E
	}
F:
	e = H + h
	goto e
v:
	G = -1
	p = B
	goto k
w:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(p+x))) = uint8(aL)
	e = p
	goto e
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aM == 46 {
		e = c
		goto e
	}
	goto B
C:
	aN = 47
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(aN)
	H = c + 1
	goto D
E:
	base.MemoryCopy(m, H+x, A, ac)
	goto F
x:
	aj = i
	ak = i
	goto z
h:
	s = Fn9490(m, d&-8+24)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(an) {
		goto G
	}
	ao = an
H:
	ap = ao + 1
	if ap != 0 {
		goto I
	}
J:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aV&64 == 0 {
		goto K
	}
L:
	return s
G:
	ao = d
	goto H
I:
	base.MemoryCopy(m, s+16, am, ap)
	goto J
K:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW - 1
	goto L
}
func Fn5224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, aH, d, aI, aJ, b, aK, aL, aM, aN, aO, aP, aQ, c, N, O int32
	var P, aR, q, aS, aT, Q, R, aU, e, r, aV, aW, S, aX, aY, T int32
	var U, V, W, X, Y, Z, aZ, aa, k, ab, s, t, ac, a0, ad, a1 int32
	var ae, u, af, v, ag, ah, w, x, ai, a2, aj, a3, ak, y, al, z int32
	var a4, A, am, an, B, C, ao, a5, ap, a6, aq, D, ar, E, a7, as int32
	var a8, at, a9, ba, bb, bc, bd, be, bf, bg, bh, F, f, l, bi, au int32
	var bj, av, bk, bl, bm, G, aw, bn, bo, bp, bq, ax, br, bs, bt, n int32
	var bu, ay, az, H, g, I, i, aA, J, aB, aC, o, p, aD, aE, bv int32
	var bw, bx, K, by, bz, h, bA, bB, aF, bC, L, bD, aG, bE int32
	_, _ = aL, bs
	j = 0
	aH = m.G0
	d = aH - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aI == 8 {
		goto o
	}
p:
	aK = *(*int32)(unsafe.Add(a, _consts[113]))
	aL = Fn9987(m, aK, 8413250, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
r:
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(O-3) <= 4294967293 {
		goto s
	}
	q = l0 + 48
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS == 6 {
		goto t
	}
	Q = 1
	R = Fn9547(m, q, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if R != 0 {
		e = R
		goto f
	}
	T = q
	U = Q
	V = 4
u:
	W = 9
	X = V
	Y = T
	Z = U
v:
	Fn9530(m, W, Z, 0, X, Y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	F = -1
g:
	m.G0 = c + 32
	if F == -1 {
		goto w
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if bi&2 != 0 {
		goto x
	}
	bn = Fn5451(m, b, l, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if 0 <= bn {
		goto h
	}
	Fn9443(m, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	aN = Fn5550(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 0 <= aN {
		goto r
	}
	Fn5017(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto q
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(aJ-8)))
	if b != 0 {
		goto y
	}
	goto p
a:
	return
c:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != 3 {
		A = aa
		goto i
	}
	k = e + 16
	ab = 9029883
	if k == ab {
		goto z
	}
	s = k
	t = ab
	ac = 3
A:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[114]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[114]))))
	if ad == ae {
		goto B
	}
	v = ad - ae
j:
	if v == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ag != 3 {
		A = ag
		goto i
	}
	ah = 9075498
	if k == ah {
		goto D
	}
	w = k
	x = ah
	ai = 3
E:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[114]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[114]))))
	if aj == ak {
		goto F
	}
	z = aj - ak
k:
	if z == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = a4
i:
	if A == 5 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	Fn8929(m, 0, 2, 9264559, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	F = -1
	goto g
s:
	P = 1
	Fn9529(m, P, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	W = P
	X = j
	Y = j
	Z = j
	goto v
f:
	if O == 1 {
		goto c
	}
	r = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV == 4 {
		goto I
	}
	S = 2
	aX = Fn9553(m, r, c+12, S)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto c
	}
	T = r
	U = S
	V = 0
	goto u
t:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	e = aT
	goto f
I:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	goto c
d:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bh
	F = 0
	goto g
l:
	Fn5445(m, c+16, 1, 9095164, 7)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn5484(m, c+16, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto d
C:
	as = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a8 == as {
		goto J
	}
	at = 1
K:
	Fn5445(m, c+16, at, 9095164, 7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn5484(m, c+16, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bb != 2 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5481(m, c+16, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
z:
	v = 0
	goto j
L:
	v = 0
	goto j
B:
	u = 1
	af = ac - u
	if af != 0 {
		s = s + u
		t = t + u
		ac = af
		goto A
	}
	goto L
D:
	z = 0
	goto k
M:
	z = 0
	goto k
F:
	y = 1
	al = ai - y
	if al != 0 {
		w = w + y
		x = x + y
		ai = al
		goto E
	}
	goto M
G:
	am = e + 16
	an = 9029223
	if am == an {
		goto N
	}
	B = am
	C = an
	ao = 5
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[114]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[114]))))
	if ap == aq {
		goto P
	}
	E = ap - aq
m:
	if E == 0 {
		goto l
	}
	goto H
N:
	E = 0
	goto m
Q:
	E = 0
	goto m
P:
	D = 1
	ar = ao - D
	if ar != 0 {
		B = B + D
		C = C + D
		ao = ar
		goto O
	}
	goto Q
J:
	at = as
	goto K
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Fn9443(m, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if ax == 0 {
		goto R
	}
	if ax&2 != 0 {
		goto n
	}
	n = Fn5463(m, b, d+12)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if n != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	au = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if au != 0 {
		goto U
	}
V:
	Fn11750(m, b+136, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	G = bm
	aw = bl
W:
	if f != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f + G
	goto h
U:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(f) < uint32(bj-av) {
		G = av
		aw = au
		goto W
	}
	goto V
X:
	base.MemoryCopy(m, G+aw, l, f)
	goto Y
R:
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = Fn5470(m, l0, l1, b, 0, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
n:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = Fn5554(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(K))) = 3825
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(bz)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bA != 10 {
		goto Z
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	if aG&65280 == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bE + 1
	goto b
S:
	ay = 9123169
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if az == 0 {
		goto aa
	}
	H = n + 1
	g = ay
	I = 6
	i = az
ab:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i != aA {
		o = g
		p = i
		goto e
	}
	if aA == 0 {
		o = g
		p = i
		goto e
	}
	if I == 0 {
		o = g
		p = i
		goto e
	}
	J = 1
	aB = g + J
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aC != 0 {
		H = H + J
		g = aB
		I = I - J
		i = aC
		goto ab
	}
	o = aB
	p = 0
e:
	aD = o
	aE = p
ac:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	Fn9443(m, n)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aE-bv == 0 {
		goto n
	}
	goto T
aa:
	aD = ay
	aE = 0
	goto ac
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if aF&65280 == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bC + 1
	goto b
}
func Fn5640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, ad, b, n, ae, x, o, j, af, y, ag, d, ah, e, ai, aj int32
	var c, ak, al, f, am, an, k, ao, ap, z, A, B, aq, ar, as, C int32
	var at, D, au, av, aw, E, ax, F, ay, az, aA, l, G, aB, H, aC int32
	var I, g, h, aD, J, aE, aF, aG, aH, K, aI, L, aJ, aK, aL, N int32
	var aM, O, aN, aO, P, aP, aQ, i, Q, aR, R, aS, S, aT, aU, aV int32
	var p, q, aW, r, s, t, T, U, V, u, W, v, X, aX, aY, Y int32
	var aZ, Z, a0, aa, a1, a2, ab, ac, a3 int32
	var a4, a5, a6 int64
	_, _ = aq, aF
	w = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n == w {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae <= 0 {
		goto e
	}
	x = 0
	o = n
	j = w
k:
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	y = af + j<<4
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ag+j<<2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ah == 1 {
		goto l
	}
	f = Fn9464(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1398359371
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	k = Fn9464(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 42
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ap)
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	z = k
m:
	A = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	aq = Fn10036(m, y, b+32, b+16, B, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if as == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	D = at - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if aw == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ax - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aA == 7 {
		goto n
	}
o:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aB == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aC - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I == 0 {
		goto h
	}
b:
	ab = j + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ab < a3 {
		o = ac
		j = ab
		goto k
	}
e:
	m.G0 = b + 96
	return
l:
	e = Fn9465(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 6003937404304837971
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = Fn9467(m)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 103079215104
		*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
		al = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(al)
		a4 = *(*int64)(unsafe.Add(a, _consts[115]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = a4
		a5 = *(*int64)(unsafe.Add(a, _consts[116]))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = a5
		a6 = *(*int64)(unsafe.Add(a, _consts[117]))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a6
		z = c
		goto m
	}
a:
	return
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
p:
	if base.B2i32(l1 != x)&base.B2i32(l2 != x) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = Fn9490(m, g&-8+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	J = h + 16
	if g != 0 {
		goto q
	}
r:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(g+J))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 80
	aF = Fn10037(m, l1, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if aH == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aI - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11804(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
i:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if aL == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aM - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11804(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if P != 0 {
		goto s
	}
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aZ == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto b
	}
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if G != 0 {
		goto p
	}
	goto o
q:
	base.MemoryCopy(m, J, d+16, g)
	goto r
s:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	i = aQ
	Q = P
u:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if aR == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = Fn5631(m, l0, R+16, aS, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(aU+aV<<2)))
	if d == p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q == aW {
		goto v
	}
w:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn5637(m, X+16, aX, y, S)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
c:
	Y = Q - 1
	if Y != 0 {
		i = i + (aP<<1&8 ^ 24)
		Q = Y
		goto u
	}
	goto t
v:
	r = 0
	if q == r {
		v = r
		goto j
	}
	s = d + 16
	t = p + 16
	T = q
x:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if U == V {
		goto y
	}
	v = U - V
j:
	if v == 0 {
		goto c
	}
	goto w
y:
	u = 1
	W = T - u
	if W != 0 {
		s = s + u
		t = t + u
		T = W
		goto x
	}
	v = r
	goto j
}
func Fn7186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, ar, B, as, at, au, d, av, C, aw, D, ax, g, E, F, G int32
	var ay, H, I, az, aA, J, K, aB, h, L, aC, N, O, aD, P, Q int32
	var R, aE, aF, aG, S, T, c, e, aH, aI, U, i, aJ, V, aK, aL int32
	var aM, aN, W, X, aO, Y, b, aP, f, Z, aQ, j, k, aR, aS, p int32
	var aT, aa, q, r, s, ab, ac, ad, t, ae, u, aU, aV, aW, aX, aY int32
	var aZ, a0, af, ag, a1, ah, l, a2, ai, a3, a4, n, o, a5, a6, v int32
	var a7, aj, w, x, y, ak, al, am, z, an, A, a8, a9, ao, ap int32
	var ba, bb, bc, bd float64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aq != 7 {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if B == 3 {
		goto p
	}
	if B == 2 {
		goto i
	}
	as = Fn9551(m, l3, 3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	switch as {
	case 0:
		goto i
	default:
	case 2:
		goto q
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if av == 4 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = aB
	L = K
s:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch N {
	case 0:
		goto j
	default:
		P = N
		Q = h
	case 10:
		goto t
	}
u:
	R = P & 255
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R != aE {
		goto j
	}
	if uint32(R) < 4 {
		goto k
	}
	aF = Fn11691(m, l1, Q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto k
	}
j:
	if aC&4 != 0 {
		goto v
	}
	S = 24
w:
	T = L - 1
	if T != 0 {
		h = h + S
		L = T
		goto s
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return
o:
	Fn9535(m, 2, 6, l2)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		return
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aH - 4 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
	if e == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = e
	b = aO
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Z != 4 {
		goto A
	}
	if f == 4 {
		goto B
	}
	if f == 5 {
		goto C
	}
g:
	aZ = Fn11685(m, l1, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		goto d
	}
c:
	if aP&4 != 0 {
		goto D
	}
	af = 24
E:
	ag = Y - 1
	if ag != 0 {
		Y = ag
		b = b + af
		goto z
	}
	goto a
q:
	Fn9535(m, 3, 2, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	return
r:
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if C == 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aw&4 != 0 {
		goto F
	}
	D = 24
G:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = ax
	E = C
H:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	switch F {
	case 0:
		goto l
	default:
		H = g
		I = F
	case 10:
		goto I
	}
J:
	if I&255 != 4 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if az == aA {
		goto K
	}
l:
	J = E - 1
	if J != 0 {
		g = g + D
		E = J
		goto H
	}
	goto a
F:
	D = 16
	goto G
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return
I:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	I = ay
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return
k:
	goto L
t:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = aD
	Q = O + 8
	goto u
v:
	S = 16
	goto w
y:
	if e == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = e
	l = a1
M:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ai != 6 {
		goto N
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == o {
		goto f
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(n)+16)))
	if a5 <= 57 {
		goto O
	}
P:
	v = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if v != a7 {
		goto e
	}
	aj = 16
	w = 0
	if v == w {
		A = w
		goto m
	}
	x = n + aj
	y = o + aj
	ak = v
Q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if al == am {
		goto R
	}
	A = al - am
m:
	if A != 0 {
		goto e
	}
	goto f
x:
	if e == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = e
	i = aI
S:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if V != 4 {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if aM != aN {
		goto h
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return
h:
	if aJ&4 != 0 {
		goto V
	}
	W = 24
W:
	X = U - 1
	if X != 0 {
		U = X
		i = i + W
		goto S
	}
	goto a
T:
	if V == 0 {
		goto h
	}
	aK = Fn11685(m, l1, i)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == 0 {
		goto U
	}
	goto h
V:
	W = 16
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return
d:
	goto X
Y:
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(bc, bd) != 0 {
		goto c
	}
	goto d
B:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX != aY {
		goto c
	}
	goto d
C:
	bb = *(*float64)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(bb, base.F64_convert_i32_s(aW)) != 0 {
		goto d
	}
	goto c
Z:
	if f != 6 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == k {
		goto d
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if aR <= 57 {
		goto aa
	}
ab:
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p != aT {
		goto c
	}
	aa = 16
	q = 0
	if p == q {
		u = q
		goto n
	}
	r = j + aa
	s = k + aa
	ab = p
ac:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ac == ad {
		goto ad
	}
	u = ac - ad
n:
	if u != 0 {
		goto c
	}
	goto d
ae:
	if f == 5 {
		goto Y
	}
	if f != 4 {
		goto g
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(ba, base.F64_convert_i32_s(aQ)) != 0 {
		goto c
	}
	goto d
A:
	switch Z - 5 {
	case 0:
		goto ae
	case 1:
		goto Z
	default:
		goto g
	}
af:
	aU = Fn11716(m, j, k)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU == 0 {
		goto c
	}
	goto d
aa:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if aS < 58 {
		goto af
	}
	goto ab
ad:
	t = 1
	ae = ab - t
	if ae != 0 {
		r = r + t
		s = s + t
		ab = ae
		goto ac
	}
	u = q
	goto n
D:
	af = 16
	goto E
e:
	if a2&4 != 0 {
		goto ag
	}
	ao = 24
ah:
	ap = ah - 1
	if ap != 0 {
		ah = ap
		l = l + ao
		goto M
	}
	goto a
N:
	if ai == 0 {
		goto e
	}
	a3 = Fn11685(m, l1, l)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if a3 == 0 {
		goto f
	}
	goto e
ai:
	a8 = Fn11716(m, n, o)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto f
	}
	goto e
O:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	if a6 < 58 {
		goto ai
	}
	goto P
R:
	z = 1
	an = ak - z
	if an != 0 {
		x = x + z
		y = y + z
		ak = an
		goto Q
	}
	A = w
	goto m
ag:
	ao = 16
	goto ah
}
func Fn7195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, at, I, p, au, av, aw, J, bF, ax, A, q, ay, az, aA, K int64
	var bG, aB int64
	var b, c, aC, aD, L, aE, bH, B, aF, d, aG, bI, aH, bJ, aI, aJ int32
	var bK, bL, aK, N, bM, O, P, aL, C, bN, bO, aM, Q, bP, bQ, bR int32
	var aN, R, S, T, bS, aO, bT, bU, aP, D, bV, aQ, aR, U, bW, bX int32
	var aS, bY, bZ, aT, E, e, aU, r, V, aV, aW, b0, b1, W, aX, aY int32
	var aZ, X, a0, s, f, b2, Y, a1, a2, t, b3, Z, a3, a4, aa, a5 int32
	var ab, ac, b4, ad, u, a6, g, a7, F, b5, b6, G, a8, ae, b7, b8 int32
	var b9, a9, h, af, ba, bb, ca, cb, cc, bc, i, cd, bd, ce, cf, be int32
	var cg, bf, ag, j, bg, v, ah, bh, bi, ch, ci, ai, bj, bk, bl, aj int32
	var bm, w, k, cj, ak, bn, bo, x, ck, al, bp, bq, am, br, an, ao int32
	var cl, ap, bs, l, aq, cm, y, cn, co, bt, H, cp, bu, bv, ar, cq int32
	var cr, bw, cs, ct, bx, cu, by, n, as, bz, bA, cv, cw, cx, bB, o int32
	var cy, bC, cz, cA, bD, cB, bE int32
	z = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L&4 != 0 {
		goto r
	}
	if L&16 != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aE <= 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = bH + 20
	aF = aE + 1
s:
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	if d != 0 {
		goto t
	}
u:
	aI = 1
	aJ = aF - aI
	if aI < aJ {
		B = B + 24
		aF = aJ
		goto s
	}
e:
	Fn11276(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aK = bL
v:
	at = base.I64_extend_i32_u(c)
	if aK&255 == 0 {
		goto w
	}
	E = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = *(*int32)(unsafe.Add(a, _consts[118]))
	if aU == E {
		ab = e
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[119]))
	V = 12
	aV = aU * V
	aW = aV - V
	b0 = base.I32_div_u_s(aW, V)
	if b0&1 != 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == b1 {
		goto y
	}
	aZ = e
z:
	X = aZ
	a0 = r + 12
A:
	if uint32(aW) < 12 {
		ab = X
		goto f
	}
	s = X
	f = a0
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == b2 {
		goto C
	}
	t = s
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if b == b3 {
		goto E
	}
	aa = t
F:
	a5 = f + 24
	if a5 != r+aV {
		s = aa
		f = a5
		goto B
	}
	ab = aa
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ac == b4 {
		goto g
	}
	if ac == 0 {
		goto g
	}
	ad = 8
	u = 0
	a6 = ac
	A = z
	q = z
	g = ab
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = a7 + ad
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b5 != 0 {
		goto H
	}
	ap = a6
	ay = q
	bs = g
I:
	az = A + 1
	if uint64(az) < uint64(base.I64_extend_i32_u(ap)) {
		ad = ad + 16
		u = u + 1
		a6 = ap
		A = az
		q = ay
		g = bs
		goto G
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aA = at - 1
	if aA == 0 {
		goto a
	}
	l = c - 1
	aq = c<<4 - 8
	K = aA
J:
	cm = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	y = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, aC, 0, l)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	if co != 0 {
		goto a
	}
	if K == base.I64_extend_i32_s(y) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = bt + aq
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	bu = 4
	bv = y << (uint(bu) % 32)
	ar = bt + bv
	cq = *(*int32)(unsafe.Add(a, uint32(ar)))
	cr = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	bw = H - 8
	bG = *(*int64)(unsafe.Add(a, uint32(bw)))
	cs = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(H-bu))) = cs
	*(*int32)(unsafe.Add(a, uint32(bw))) = cq
	ct = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = ct + bv
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(bx))) = bG
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if cu == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, _consts[118]))
	if by == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[119]))
	as = 12
	bz = by * as
	bA = bz - as
	cv = base.I32_div_u_s(bA, as)
	if cv&1 == 0 {
		goto K
	}
	bB = n
L:
	if uint32(bA) < 12 {
		goto c
	}
	o = bB
M:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if cy != b {
		goto h
	}
	bC = o + 4
	cz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cz != y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = l
h:
	cA = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cA != b {
		goto i
	}
	bD = o + 16
	cB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if cB != y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = l
i:
	bE = o + 24
	if bE != n+bz {
		o = bE
		goto M
	}
c:
	aB = K - 1
	if aB != 0 {
		l = l - 1
		aq = aq - 16
		K = aB
		goto J
	}
a:
	return
r:
	aK = int32(uint32(L) >> 16)
	goto v
t:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG&64 != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = bI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto d
	}
	if aG&128 != 0 {
		goto N
	}
	Fn9443(m, d)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	goto u
N:
	Fn28045(m, d)
	a = m.M
	goto d
b:
	return
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == bM {
		goto j
	}
	if N == 0 {
		goto j
	}
	O = 8
	P = N
	I = z
	p = z
O:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = aL + O
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bN != 0 {
		goto P
	}
	R = P
	au = p
Q:
	av = I + 1
	if uint64(av) < uint64(base.I64_extend_i32_u(R)) {
		O = O + 16
		P = R
		I = av
		p = au
		goto O
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aw = at - 1
	if aw == 0 {
		goto a
	}
	S = c - 1
	T = c<<4 - 8
	J = aw
R:
	bS = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aO = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, aC, 0, S)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, _consts[2]))
	if bU != 0 {
		goto a
	}
	if base.I64_extend_i32_s(aO) != J {
		goto S
	}
T:
	ax = J - 1
	if ax != 0 {
		S = S - 1
		T = T - 16
		J = ax
		goto R
	}
	goto a
P:
	if I != p {
		goto U
	}
	aN = P
V:
	R = aN
	au = p + 1
	goto Q
U:
	bO = *(*int32)(unsafe.Add(a, uint32(C-8)))
	aM = 4
	Q = aL + base.I32_wrap_i64(p)<<(uint(aM)%32)
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(C-aM)))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aN = bR
	goto V
S:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = aP + T
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = 4
	aR = aO << (uint(aQ) % 32)
	U = aP + aR
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	bX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	aS = D - 8
	bF = *(*int64)(unsafe.Add(a, uint32(aS)))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(D-aQ))) = bY
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = bZ + aR
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(aT))) = bF
	goto T
x:
	X = e
	a0 = r
	goto A
y:
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(W) < uint32(e) {
		goto W
	}
	aX = e
X:
	if uint32(W) < uint32(E) {
		goto Y
	}
	aY = aX
Z:
	aZ = aY
	goto z
W:
	aX = W
	goto X
Y:
	aY = e
	goto Z
C:
	Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(Y) < uint32(s) {
		goto aa
	}
	a1 = s
ab:
	if uint32(Y) < uint32(E) {
		goto ac
	}
	a2 = a1
ad:
	t = a2
	goto D
aa:
	a1 = Y
	goto ab
ac:
	a2 = s
	goto ad
E:
	Z = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if uint32(Z) < uint32(t) {
		goto ae
	}
	a3 = t
af:
	if uint32(Z) < uint32(E) {
		goto ag
	}
	a4 = a3
ah:
	aa = a4
	goto F
ae:
	a3 = Z
	goto af
ag:
	a4 = t
	goto ah
H:
	if A == q {
		ao = g
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F-8)))
	G = base.I32_wrap_i64(q)
	a8 = 4
	ae = a7 + G<<(uint(a8)%32)
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(F-a8)))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ae))) = b6
	if A != base.I64_extend_i32_s(g) {
		ao = g
		goto k
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if b9 != 0 {
		goto ai
	}
aj:
	ag = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = *(*int32)(unsafe.Add(a, _consts[118]))
	if bg == 0 {
		an = j
		goto l
	}
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	ah = 12
	bh = bg * ah
	bi = bh - ah
	ch = base.I32_div_u_s(bi, ah)
	if ch&1 != 0 {
		goto ak
	}
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if b == ci {
		goto al
	}
	bl = j
am:
	aj = bl
	bm = v + 12
an:
	if uint32(bi) < 12 {
		an = aj
		goto l
	}
	w = aj
	k = bm
ao:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == cj {
		goto ap
	}
	x = w
aq:
	ck = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if b == ck {
		goto ar
	}
	am = x
as:
	br = k + 24
	if br != v+bh {
		w = am
		k = br
		goto ao
	}
	an = am
l:
	ao = an
k:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = cl
	ay = q + 1
	bs = ao
	goto I
ai:
	a9 = *(*int32)(unsafe.Add(a, _consts[118]))
	if a9 == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, _consts[119]))
	af = 12
	ba = a9 * af
	bb = ba - af
	ca = base.I32_div_u_s(bb, af)
	if ca&1 == 0 {
		goto at
	}
	bc = h
au:
	if uint32(bb) < 12 {
		goto m
	}
	i = bc
av:
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if cd != b {
		goto n
	}
	bd = i + 4
	ce = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ce != u {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = G
n:
	cf = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cf != b {
		goto o
	}
	be = i + 16
	cg = *(*int32)(unsafe.Add(a, uint32(be)))
	if cg != u {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = G
o:
	bf = i + 24
	if bf != h+ba {
		i = bf
		goto av
	}
m:
	goto aj
at:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if cb != b {
		goto p
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cc != u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
p:
	bc = h + 12
	goto au
ak:
	aj = j
	bm = v
	goto an
al:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(ai) < uint32(j) {
		goto aw
	}
	bj = j
ax:
	if uint32(ai) < uint32(ag) {
		goto ay
	}
	bk = bj
az:
	bl = bk
	goto am
aw:
	bj = ai
	goto ax
ay:
	bk = j
	goto az
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if uint32(ak) < uint32(w) {
		goto aA
	}
	bn = w
aB:
	if uint32(ak) < uint32(ag) {
		goto aC
	}
	bo = bn
aD:
	x = bo
	goto aq
aA:
	bn = ak
	goto aB
aC:
	bo = w
	goto aD
ar:
	al = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if uint32(al) < uint32(x) {
		goto aE
	}
	bp = x
aF:
	if uint32(al) < uint32(ag) {
		goto aG
	}
	bq = bp
aH:
	am = bq
	goto as
aE:
	bp = al
	goto aF
aG:
	bq = x
	goto aH
K:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if cw != b {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cx != y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
q:
	bB = n + 12
	goto L
}
func Fn7579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, d, G, H, I, J, j, K, L, N, O, k, P, Q, R int32
	var l, S, g, T, U, V, W, n, X, Y, Z, aa, ab, o, ac, p int32
	var ad, ae, af, ag, q, ah, ai, r, aj, ak, s, al, am, an, ao, ap int32
	var t, u, aq, v, ar, as, at, au, av, h, aw, ax, ay, az, aA, w int32
	var aB, aC, aD, aE, aF, x, y, aG, aH, z, e, f, i, aI, A, B int32
	var C, aJ, aK, aL, aM, aN, aO, D, E, b int32
	var aP, aQ, aR int64
	F = m.G0
	c = F - 160
	m.G0 = c
	d = c + 80
	G = Fn9240(m, l0, d, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 3 {
		goto d
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	j = c + 82
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J^18759|(K^70) == 0 {
		goto e
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L^55551|(N^255) == 0 {
		b = 2
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	k = c + 82
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O^20617|(P^78) == 0 {
		goto f
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if U^22342|(V^83) == 0 {
		goto g
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	n = c + 82
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W^22339|(X^83) == 0 {
		goto h
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Y^16952|(Z^80) == 0 {
		goto i
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aa == 19778 {
		goto j
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	o = c + 82
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab^20479|(ac^255) == 0 {
		goto k
	}
	p = c + 83
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ad^18770|(ae^70) == 0 {
		goto l
	}
	aj = Fn9240(m, l0, p, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 1 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am == 2771273 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an == 704662861 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == 1297239878 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap == 65536 {
		goto q
	}
	t = c + 84
	u = Fn9240(m, l0, t, 8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if u != 8 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(d)))
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(c+88))))
	if aQ^2314938624866516992|(aR^176622093) != 0 {
		goto c
	}
	b = 10
a:
	m.G0 = c + 160
	return b
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	Fn8929(m, 0, 8, 9288829, c - -64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = 0
	goto a
e:
	b = 1
	goto a
f:
	Q = Fn9240(m, l0, c+83, 5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 5 {
		goto r
	}
	aP = *(*int64)(unsafe.Add(a, uint32(d)))
	if aP == 727905341920923785 {
		b = 3
		goto a
	}
	g = 0
	Fn8929(m, g, 2, 8668954, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = g
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	l = 0
	Fn8929(m, l, 8, 9288829, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	b = l
	goto a
g:
	b = 4
	goto a
h:
	b = 13
	goto a
i:
	b = 5
	goto a
j:
	b = 6
	goto a
k:
	b = 9
	goto a
l:
	af = Fn9240(m, l0, p, 9)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 9 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == 1346520407 {
		goto t
	}
	r = 0
u:
	b = r
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	q = 0
	Fn8929(m, q, 8, 9288829, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	b = q
	goto a
t:
	r = 18
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	s = 0
	Fn8929(m, s, 8, 9288829, c+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	b = s
	goto a
n:
	b = 7
	goto a
o:
	b = 8
	goto a
p:
	b = 14
	goto a
q:
	b = 17
	goto a
c:
	v = 0
	ar = Fn9253(m, l0, v, v)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0
	at = Fn7664(m, c+92)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		b = 19
		goto a
	}
v:
	if u == 8 {
		goto w
	}
	w = 0
	aB = Fn7580(m, l0, w, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	Fn8929(m, 0, 8, 9288829, c+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	b = w
	goto a
y:
	aE = Fn7581(m, l0, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		goto z
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[120]))
	if y == x {
		b = x
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[121]))
	aH = *(*int32)(unsafe.Add(a, _consts[122]))
	z = y
	e = aH
	f = 0
	i = aG
A:
	if i&4 != 0 {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = aI
	B = e + 24
	C = f
C:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aJ != 0 {
		goto D
	}
	D = i
E:
	E = z - 1
	if E != 0 {
		z = E
		e = B
		f = C
		i = D
		goto A
	}
	b = 0
	goto a
w:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if av == 1887007846 {
		goto F
	}
G:
	az = Fn7580(m, l0, 0, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		goto y
	}
	b = 15
	goto a
F:
	h = 20
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aw == 828795245 {
		b = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax == 1667851624 {
		b = h
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay == 2020173160 {
		b = h
		goto a
	}
	goto G
x:
	b = 15
	goto a
z:
	b = 16
	goto a
B:
	A = f
	B = e + 16
	C = f + 1
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		b = A
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[121]))
	D = aO
	goto E
}
func Fn7864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, ax, f, J, K, ay, x, az, aA, L, N, aB, y, z, e, A int32
	var aC, O, P, aD, aE, Q, R, S, T, U, V, W, aF, aG, j, aH int32
	var aI, c, aJ, X, q, B, Y, Z, aK, C, aa, aL, ab, aM, r, aN int32
	var ac, aO, aP, aQ, h, k, aR, ad, aS, aT, aU, aV, s, aW, ae, aX int32
	var af, b, aY, D, aZ, ag, l, E, F, t, a0, ah, g, a1, i, n int32
	var a2, ai, a3, aj, ak, a4, a5, al, a6, o, p, a7, am, a8, an, a9 int32
	var ba, u, ao, bb, bc, bd, ap, be, bf, aq, bg, bh, d, bi, ar, v int32
	var G, as, at, bj, H, au, bk, av, bl, w, bm, aw, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv int32
	I = 0
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 15
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-3) <= 4294967293 {
		goto o
	}
	x = l0 + 48
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 6 {
		goto p
	}
	L = 1
	N = Fn9547(m, x, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if N != 0 {
		y = N
		goto e
	}
	T = 9
	U = x
	V = L
	W = 4
q:
	Fn9530(m, T, V, 0, W, U)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
f:
	af = 0
	b = Fn7859(m, z, e, af, af)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D == 2 {
		goto r
	}
	l = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 0
	if E == F {
		g = F
		goto g
	}
	t = E
s:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+(l-1)))))
	if 46 != a0 {
		goto t
	}
	g = l + t - 1
g:
	if g == 0 {
		goto u
	}
	i = E + l + (g ^ -1)
	if D != 4 {
		goto v
	}
	n = Fn9490(m, i&-8+24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ai = n + 16
	if i != 0 {
		goto w
	}
x:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+i))) = uint8(a3)
	aj = n
	ak = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a4&64 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	al = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
h:
	if uint32(j-16) <= 4294967280 {
		goto z
	}
	if 14 < uint32(j) {
		goto i
	}
	if uint32(base.I32_popcnt(j)) < 2 {
		goto i
	}
	Fn9538(m, 2, 8506123, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
A:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = aG
	goto h
j:
	T = Q
	U = R
	V = S
	W = 0
	goto q
o:
	K = 1
	Fn9529(m, K, 2)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		Q = K
		R = I
		S = I
		goto j
	}
a:
	return
e:
	z = y + 16
	e = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if J == 1 {
		goto f
	}
	A = l0 - -64
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC == 4 {
		goto B
	}
	P = 2
	aD = Fn9553(m, A, f+12, P)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto A
	}
	Q = 9
	R = A
	S = P
	goto j
p:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aA
	goto e
B:
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	j = O
	goto h
z:
	Fn9538(m, 2, 8506168, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
i:
	if j != 1 {
		goto f
	}
	c = Fn9500(m, z, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = 0
	if e == X {
		goto c
	}
	q = c + e
	B = X
C:
	Y = B + (q - 1)
	if uint32(Y) < uint32(c) {
		goto D
	}
	Z = B - 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aK == 47 {
		B = Z
		goto C
	}
	C = Z
E:
	aa = C + (q - 1)
	if uint32(aa) < uint32(c) {
		goto F
	}
	ab = C - 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aM != 47 {
		C = ab
		goto E
	}
	r = ab
G:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r+q))))
	if aN != 47 {
		goto H
	}
	ac = r - 1
	if uint32(c) <= uint32(q+ac) {
		r = ac
		goto G
	}
	aO = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aO)
c:
	h = Fn28022(m, c)
	a = m.M
	if 2 <= uint32(h) {
		goto I
	}
	if h == 0 {
		goto J
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[65])))
	s = aV
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aW&64 != 0 {
		goto K
	}
	ae = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	Fn9443(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
D:
	aQ = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aQ)
	goto c
F:
	aL = 46
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aL)
	goto c
H:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r+c+1))) = uint8(aP)
	goto c
I:
	k = Fn9493(m, h, 1, 24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ad = k + 16
	if h != 0 {
		goto M
	}
N:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(h+ad))) = uint8(aS)
	s = k
	goto k
M:
	base.MemoryCopy(m, ad, c, h)
	goto N
J:
	aT = *(*int32)(unsafe.Add(a, _consts[67]))
	s = aT
	goto k
K:
	ae = 6
	goto L
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aZ&64 != 0 {
		goto O
	}
	ag = 262
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	goto b
O:
	ag = 6
	goto P
l:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bb == 8 {
		goto Q
	}
	bg = Fn11261(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bg
	d = Fn9500(m, z, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ar = 0
	if e == ar {
		goto d
	}
	v = d + e
	G = ar
R:
	as = G + (v - 1)
	if uint32(as) < uint32(d) {
		goto S
	}
	at = G - 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bj == 47 {
		G = at
		goto R
	}
	H = at
T:
	au = H + (v - 1)
	if uint32(au) < uint32(d) {
		goto U
	}
	av = H - 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bl != 47 {
		H = av
		goto T
	}
	w = av
V:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	if bm != 47 {
		goto W
	}
	aw = w - 1
	if uint32(d) <= uint32(v+aw) {
		w = aw
		goto V
	}
	bn = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bn)
d:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bq != 0 {
		goto X
	}
Y:
	Fn9443(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn9581(m, l1, 8823935, 8, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if g != 0 {
		goto Z
	}
m:
	Fn9581(m, l1, 8824417, 8, u)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
aa:
	an = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a9&64 == an {
		goto ab
	}
ac:
	u = b
	ao = an
	goto l
v:
	o = g - l
	p = Fn9490(m, o&-8+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	am = p + 16
	if o != 0 {
		goto ad
	}
ae:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+am))) = uint8(a8)
	u = p
	ao = i
	goto l
t:
	ah = t - 1
	if ah != 0 {
		t = ah
		goto s
	}
	g = F
	goto g
u:
	if D != 4 {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[67]))
	aj = a1
	ak = 6
	goto y
w:
	base.MemoryCopy(m, ai, g+1, i)
	goto x
ad:
	base.MemoryCopy(m, am, l, o)
	goto ae
ab:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 1
	goto ac
Q:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bc&64 != 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = bd - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto n
	}
	Fn9443(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	bf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bf&64 != 0 {
		goto af
	}
	aq = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	goto b
af:
	aq = 6
	goto ag
S:
	bp = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bp)
	goto d
U:
	bk = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bk)
	goto d
W:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w+d+1))) = uint8(bo)
	goto d
X:
	Fn9582(m, l1, 8823578, 7, d)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto Y
Z:
	Fn9583(m, l1, 8672826, 9, g+1, ao)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn8647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, e, G, H, I, J, f, K, L, N, O, P, Q, g, R int32
	var h, S, i, T, U, j, V, W, X, Y, Z, k, aa, ab, ac, ad int32
	var ae, l, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, d, n, aq int32
	var c, ar, as, o, at, p, q, au, av, aw, ax, ay, az, aA, r, s int32
	var aB, aC, aD, aE, t, aF, u, aG, v, aH, aI, aJ, aK, aL, w, x int32
	var y, aM, aN, aO, aP, z, aQ, A, aR, B, aS, aT, C, aU, aV, D int32
	var aW, aX, aY, b, aZ int32
	_ = aX
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto f
	}
	switch l1 {
	case 0, 11, 12, 21, 203, 204, 205, 206, 207, 208:
		goto g
	case 1, 35, 202:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4, 5:
		goto c
	default:
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 32:
		goto n
	case 34:
		goto o
	case 37:
		goto p
	case 43:
		goto q
	case 201:
		goto r
	case 210:
		goto s
	case 211:
		goto t
	}
u:
	b = 1
a:
	aZ = m.G0
	m.G0 = aZ + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = 0
	goto a
o:
	if l2 == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	D = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	if D == 0 {
		goto c
	}
	aW = Fn28022(m, l2)
	a = m.M
	aX = Fn11318(m, D, l2, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto c
n:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	C = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if C == 0 {
		goto c
	}
	Fn11323(m, C)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	b = 0
	goto a
p:
	if l2 == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aQ == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aR | 4194304
	b = 0
	goto a
t:
	if l2 != 0 {
		goto v
	}
	w = 0
w:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if y != 0 {
		goto x
	}
	z = x
y:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = w
	b = 0
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v) < 65537 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(aH)+48)) = v
	b = 0
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 4 < uint32(u) {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(aG)+40)) = u
	b = 0
	goto a
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(aF)+40)) = 3
	b = 0
	goto a
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	ay = *(*int32)(unsafe.Add(a, _consts[123]))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l2, ax)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if s != 0 {
		goto A
	}
	t = r
B:
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = az
	b = 0
	goto a
k:
	if l2 != 0 {
		goto C
	}
D:
	p = 0
E:
	if p != 0 {
		goto z
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	au = *(*int32)(unsafe.Add(a, uint32(q)+556))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32, int32, int32, int32))(m, q, 2019, 9210829, 8483100)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto u
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	ai = *(*int32)(unsafe.Add(a, _consts[124]))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, af, ag<<2+4, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aj
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	an = *(*int32)(unsafe.Add(a, _consts[123]))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l2, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n + 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aq+n<<2))) = ao
	b = 0
	goto a
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	j = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if j != 0 {
		goto F
	}
G:
	if l2 != 0 {
		goto H
	}
I:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = k
	b = k
	goto a
l:
	if l2 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S | 128
	b = 0
	goto a
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+52)) = uint8(base.B2i32(Q != g))
	b = g
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+40))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = N
	goto a
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+96))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, e, l1, l2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		b = I
		goto a
	}
b:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T & -129
	b = 0
	goto a
F:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	W = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[W].(func(*base.Module, int32, int32))(m, j, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto G
J:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	ab = *(*int32)(unsafe.Add(a, _consts[123]))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l2, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = ac
	b = 0
	goto a
H:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Y != 0 {
		goto J
	}
	goto I
C:
	c = 23111200
K:
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	as = Fn28011(m, ar, l2)
	a = m.M
	if as == 0 {
		goto L
	}
	o = c + 28
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at != 0 {
		c = o
		goto K
	}
	goto D
L:
	p = c
	goto E
A:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	aC = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[aC].(func(*base.Module, int32, int32))(m, s, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	t = aE
	goto B
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	aJ = *(*int32)(unsafe.Add(a, _consts[123]))
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, l2, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	w = aK
	goto w
x:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	aN = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[aN].(func(*base.Module, int32, int32))(m, y, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	z = aP
	goto y
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aS & -4194305
	b = 0
	goto a
}
func Fn8756(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, P, d, b, f, Q, R, S, T, U, V, u, W, v, X, Y int32
	var Z, aa, ab, ac, w, ad, ae, af, x, ag, ah, ai, y, j, aj, k int32
	var ak, al, n, z, am, an, ao, ap, aq, o, A, p, B, ar, as, at int32
	var au, e, C, D, i, av, q, aw, c, ax, ay, az, r, aA, E, s int32
	var aB, F, aC, G, aD, aE, aF, aG, aH, aI, aJ, aK, l, aL, aM, aN int32
	var H, I, aO, aP, aQ, J, aR, aS, aT, t, K, L, aU, aV, aW, N int32
	var aX, aY, aZ, O, a0, a1, g int32
	var a2, a3, a4, a5, a6, a7, a8 int64
	h = 0
	P = m.G0
	d = P - 32
	m.G0 = d
	if l0 == h {
		g = h
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		g = h
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		g = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q == 0 {
		g = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 0 {
		g = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 3 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+645)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+696))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	u = m.T0[V].(func(*base.Module, int32) int32)(m, f+692)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if T == 0 {
		goto k
	}
	if u == 1 {
		goto f
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, _consts[126]))
	Y = *(*int32)(unsafe.Add(a, uint32(v)+556))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.T0[Z].(func(*base.Module, int32, int32, int32, int32))(m, v, 2014, 9210829, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = d + 32
	return g
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = ac
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+556))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.T0[ae].(func(*base.Module, int32))(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+128))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+556))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.T0[ah].(func(*base.Module, int32))(m, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if y != 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[128]))
	if j == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj == 28 {
		goto c
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(j)+232))
	*(*int64)(unsafe.Add(a, uint32(j)+232)) = a2 + 1
c:
	if y == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+780))
	if k == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak == 28 {
		goto d
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(k)+232))
	*(*int64)(unsafe.Add(a, uint32(k)+232)) = a3 + 1
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+645)))
	if al != 1 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	z = 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 24
	an = *(*int32)(unsafe.Add(a, uint32(n)+852))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+52))
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, n, d+z)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 1 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = *(*int32)(unsafe.Add(a, uint32(o)+556))
	p = *(*int32)(unsafe.Add(a, uint32(n)+128))
	B = *(*int32)(unsafe.Add(a, uint32(p)+520))
	if B != 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	m.T0[at].(func(*base.Module, int32))(m, o)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	g = 0
	goto b
a:
	return 0
k:
	if u != 4 {
		goto e
	}
	goto f
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+32))
	av = *(*int32)(unsafe.Add(a, _consts[129]))
	q = av<<(uint(C)%32) + 648
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if q != 0 {
		goto m
	}
n:
	Fn8608(m, c+52, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	az = *(*int32)(unsafe.Add(a, _consts[130]))
	r = m.T0[az].(func(*base.Module) int32)(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a7
	if b != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6998
	s = D << 2
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, i, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	if s != 0 {
		goto p
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	if c == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, e, aH, c+24, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aJ == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+572))
	if H != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+128))
	aR = *(*int32)(unsafe.Add(a, uint32(J)+556))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.T0[aS].(func(*base.Module, int32))(m, J)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	K = *(*int32)(unsafe.Add(a, uint32(t)+572))
	if K != 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(N)+556))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.T0[aY].(func(*base.Module, int32))(m, N)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+112))
	m.T0[a0].(func(*base.Module, int32))(m, O)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1
	goto h
l:
	ar = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[ar].(func(*base.Module, int32, int32, int32, int32))(m, o, B, p+513, p)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
m:
	base.MemoryFill(m, c, int32(0), q)
	goto n
o:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6997
	goto i
p:
	base.MemoryFill(m, F, int32(0), s)
	goto i
q:
	G = *(*int32)(unsafe.Add(a, uint32(f)+128))
	aD = *(*int32)(unsafe.Add(a, _consts[131]))
	aE = *(*int32)(unsafe.Add(a, uint32(G)+556))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	m.T0[aF].(func(*base.Module, int32, int32, int32, int32))(m, G, 2008, 9210829, aD)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = 0
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(l)+624)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	a8 = *(*int64)(unsafe.Add(a, uint32(aN)+32))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = a8
	g = e
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(f)+128))
	aO = *(*int32)(unsafe.Add(a, uint32(I)+556))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.T0[aP].(func(*base.Module, int32, int32, int32, int32))(m, I, H, l+565, l+52)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(L)+556))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32))(m, L, K, t+565, t+52)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn9831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, s, d, U, V, t, u, v, W, w, X, x, Y, Z, y int32
	var g, aa, ab, n, h, z, ac, ad, A, ae, af, ag, ah, i, ai, aj int32
	var B, ak, al, am, an, C, ao, D, ap, aq, ar, as, at, au, o, av int32
	var aw, p, E, ax, F, ay, e, G, H, az, I, aA, J, j, q, aB int32
	var K, aC, aD, aE, aF, L, N, aG, O, aH, aI, aJ, aK, aL, aM, k int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, P, r, l, aZ int32
	var a0, Q, f, a1, R, a2, a3, a4, a5, a6, a7, a8, S, a9, T, ba int32
	var bb int32
	_, _, _, _, _, _, _, _ = ag, am, ar, aE, aK, aQ, a5, ba
	c = m.G0
	b = c + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = Fn11261(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if V&128 != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	z = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ac&64 != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	A = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	ae = *(*int32)(unsafe.Add(a, _consts[132]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+196))
	ag = Fn11293(m, d, af, c+-16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ai&64 != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	B = 262
j:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	ak = *(*int32)(unsafe.Add(a, _consts[132]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = Fn11293(m, d, al, c+-16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	D = C
k:
	ap = *(*int32)(unsafe.Add(a, _consts[132]))
	aq = *(*int32)(unsafe.Add(a, uint32(D+ap)))
	ar = Fn11293(m, d, aq, c+-16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if at != 2 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if au == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o&1 != 0 {
		goto l
	}
	p = o
m:
	E = Fn11261(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if F != 0 {
		goto n
	}
	O = E
o:
	aH = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if aH != 0 {
		goto p
	}
	Fn11805(m, c+-16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if k != 0 {
		goto q
	}
r:
	if s == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aS == 0 {
		goto s
	}
t:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aV = Fn11261(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	P = aX + int32(uint32(aY)>>14)&1
	if P != 0 {
		goto u
	}
v:
	ba = Fn11300(m, d, 8601650, 9, c+-16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return d
a:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t != 0 {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aa&64 != 0 {
		n = 6
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
	n = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	D = 8
	goto k
w:
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = 16
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = Fn11788(m, u+v, W, 9159636, 2, w+v, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if Z&64 != 0 {
		goto x
	}
	y = 262
y:
	n = y
	goto d
x:
	y = 6
	goto y
g:
	A = z
	goto h
i:
	B = z
	goto j
l:
	av = *(*int32)(unsafe.Add(a, _consts[133]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+o)))
	p = aw
	goto m
n:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = ay
	G = F * 24
z:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if H != 0 {
		goto A
	}
B:
	L = 24
	N = G - L
	if N != 0 {
		e = e + L
		G = N
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	O = aG
	goto o
A:
	az = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if H == 10 {
		goto C
	}
	j = e
D:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	if K&65280 != 0 {
		goto E
	}
F:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aE = Fn11292(m, aD, az, c+-32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto B
C:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if aA == 1 {
		goto G
	}
	J = e
H:
	j = J
	goto D
G:
	J = I + 8
	goto H
E:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
	goto F
p:
	aI = *(*int32)(unsafe.Add(a, _consts[132]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	aK = Fn11293(m, d, aJ, c+-16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
q:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	aO = *(*int32)(unsafe.Add(a, _consts[132]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	aQ = Fn11293(m, d, aP, c+-32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto r
s:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if aT&64 == 0 {
		goto c
	}
	goto t
u:
	r = 0
	l = s
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	if aZ&100663296 != 0 {
		goto J
	}
	Q = 9357320
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	f = Fn11854(m, 0, 9032552, c+-48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if uint32(r) < uint32(aU) {
		goto L
	}
	R = 9140885
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	a2 = Fn11854(m, 0, 8580673, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a5 = Fn11293(m, a4, f, c+-32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a7&64 != 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	S = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto e
	}
	Fn9443(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	T = r + 1
	if P != T {
		r = T
		l = l + 20
		goto I
	}
	goto v
J:
	Q = 9273732
	goto K
L:
	R = 9141430
	goto M
}
func Fn9874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, av, g, aw, ax, ay, o, w, N, p, h, az, O, aA, aB, aC int32
	var x, aD, P, aE, aF, aG, aH, Q, aI, aJ, aK, k, R, y, aL, aM int32
	var aN, z, A, q, b, aO, aP, B, S, aQ, d, T, U, aR, aS, r int32
	var V, aT, W, aU, aV, aW, aX, aY, X, aZ, Y, Z, aa, a0, ab, ac int32
	var a1, a2, a3, ad, c, a4, a5, ae, a6, i, a7, af, l, C, s, a8 int32
	var D, E, j, ag, F, ah, G, ai, H, aj, ak, al, I, a9, am, J int32
	var an, ao, t, ba, f, bb, bc, bd, be, bf, u, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, ap, bu, aq, bv, bw, bx, by int32
	var bz, bA, bB, ar, as, bC, n int32
	var e, at, K, au, bD, L float64
	_, _, _, _, _, _, _ = aU, bc, be, bh, bk, bn, bA
	v = 0
	av = m.G0
	g = av - 16
	m.G0 = g
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aw == 1 {
		goto m
	}
n:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23161624
	n = 1
e:
	m.G0 = g + 16
	return n
m:
	Fn11872(m, 64, 8667393, 0)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto n
	}
a:
	return 0
q:
	aL = Fn11264(m, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == 0 {
		goto r
	}
	z = v
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1+12+z<<2)))
	q = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b = q + 8
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aO == 258 {
		goto t
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if a5 != 0 {
		goto u
	}
v:
	i = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if i != 0 {
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = Fn11308(m, bq, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto c
	}
i:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if bt == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	bu = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bu - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
g:
	Fn11805(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	n = 0
	goto e
o:
	o = v
	w = l1 + 12
	N = v
	p = 1
x:
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if h == 0 {
		goto y
	}
z:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	x = h + 8
	Fn9872(m, x)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 258 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	k = base.B2i32(aK == 64) & p
h:
	R = N + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(R) < uint32(y) {
		o = h
		w = w + 4
		N = R
		p = k
		goto x
	}
	if k&1 == 0 {
		goto B
	}
	if y != 0 {
		goto q
	}
	goto p
y:
	if o != 0 {
		goto C
	}
D:
	Fn11872(m, 64, 8497239, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto z
C:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if az&65534 == 64 {
		goto E
	}
	O = 4
F:
	aA = *(*int32)(unsafe.Add(a, uint32(o+O)))
	*(*int32)(unsafe.Add(a, _consts[134])) = aA
	goto D
E:
	O = 20
	goto F
A:
	P = h + 12
	Fn9872(m, P)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if aF != 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if aH != 64 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		k = p
		goto h
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if aI == 64 {
		k = p
		goto h
	}
j:
	k = 0
	goto h
B:
	n = 0
	goto e
r:
	n = 1
	goto e
G:
	n = ar
	goto e
c:
	ar = 1
	as = z + ar
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(as) < uint32(bC) {
		z = as
		goto s
	}
	goto G
H:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bA = Fn11310(m, by, bz, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
t:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if aP == 7 {
		goto I
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Z == 10 {
		goto J
	}
	ab = b
	ac = Z
K:
	switch ac&255 - 2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	case 8, 9, 13, 15:
		goto T
	case 10:
		goto U
	case 11:
		goto V
	case 12:
		goto W
	case 14:
		goto X
	case 16:
		goto Y
	case 17:
		goto Z
	default:
		ad = 8710982
	}
aa:
	c = ad
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	Fn11874(m, 64, 8681985, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if S == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	d = aQ
	T = 0
	U = S
ab:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aR&4 != 0 {
		goto ac
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = aS
	V = d + 24
ad:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aT == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto ae
	}
	aW = Fn11308(m, W, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto g
	}
af:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aY == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ + 1
k:
	Y = U - 1
	if Y != 0 {
		d = V
		T = r
		U = Y
		goto ab
	}
	goto c
ac:
	r = T
	V = d + 16
	goto ad
ae:
	aU = Fn11293(m, W, r, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto af
Y:
	ad = 8705109
	goto aa
M:
	c = 8780740
	goto b
L:
	c = 8800673
	goto b
T:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	c = 8493992
	goto b
X:
	c = 8896023
	goto b
W:
	c = 8891287
	goto b
Q:
	c = 8414685
	goto b
V:
	c = 8839066
	goto b
U:
	c = 8839331
	goto b
S:
	c = 8869551
	goto b
P:
	c = 8758555
	goto b
O:
	c = 8494133
	goto b
N:
	c = 8459864
	goto b
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	c = a3 + 16
	goto b
J:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	ab = aa + 8
	ac = a0
	goto K
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a6 + 1
	goto v
w:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch a7 - 1 {
	case 0:
		goto i
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto H
	case 4:
		goto ai
	case 5:
		goto aj
	default:
	}
	Fn11874(m, 64, 8811353, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = Fn11310(m, bm, 1, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = Fn11310(m, bj, 0, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
ai:
	e = *(*float64)(unsafe.Add(a, uint32(i)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(e)<<1) {
		goto ak
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto al
	}
	u = base.I32_trunc_sat_f64_s(e)
	L = e
l:
	if base.F64_ne(L, base.F64_convert_i32_s(u)) != 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = Fn11310(m, bg, u, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
aj:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < C {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if C <= 47 {
		goto am
	}
an:
	D = l + 16
	E = g + 12
	j = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = base.B2i32(ag == 45)
	ah = D + F
	G = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(G == 48)&base.B2i32(2 <= uint32(s)) != 0 {
		f = j
		goto d
	}
	ai = s - F
	if 10 < ai {
		f = j
		goto d
	}
	if base.B2i32(ai == 10)&base.B2i32(51 <= G) != 0 {
		f = j
		goto d
	}
	H = G - 48
	*(*int32)(unsafe.Add(a, uint32(E))) = H
	if ag == 45 {
		goto ao
	}
	aj = 1
ap:
	if s != aj {
		goto aq
	}
	t = H
ar:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ba == 45 {
		goto as
	}
	if t < 0 {
		f = j
		goto d
	}
at:
	f = 1
d:
	if f == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bc = Fn11310(m, af, bb, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
f:
	be = Fn11293(m, af, l, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto c
am:
	if C != 45 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((a8-58)&255) < 246 {
		goto f
	}
	goto an
ao:
	aj = 2
	goto ap
aq:
	ak = F ^ -1 + s
	al = H
	I = ah + 1
au:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	am = (a9 - 48) & 255
	if 9 < uint32(am) {
		f = j
		goto d
	}
	J = al*10 + am
	*(*int32)(unsafe.Add(a, uint32(E))) = J
	an = 1
	ao = ak - an
	if ao != 0 {
		ak = ao
		al = J
		I = I + an
		goto au
	}
	t = J
	goto ar
as:
	if t-1 < 0 {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0 - t
	goto at
ak:
	u = 0
	L = e
	goto l
al:
	at = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), at)), e)
	if base.F64_lt(K, float64(0)) != 0 {
		goto av
	}
	au = K
aw:
	bD = *(*float64)(unsafe.Add(a, uint32(i)+8))
	u = base.I32_trunc_sat_f64_u(au)
	L = bD
	goto l
av:
	au = base.F64_add(base.F64_ceil(K), at)
	goto aw
}
func Fn10297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, f, aa, q, B, C, ab, k, o, D, E, F, G, b, r, H int32
	var ac, ad, ae, g, af, I, J, ag, K, L, s, ah, ai, aj, t, ak int32
	var al, N, am, O, an, ao, ap, aq, ar, h, as, at, au, av, aw, P int32
	var ax, ay, c, i, az, Q, aA, aB, aC, aD, u, aE, d, aF, R, S int32
	var aG, aH, l, aI, aJ, v, aK, aL, aM, aN, aO, T, aP, w, aQ, e int32
	var aR, aS, p, x, aT, U, aU, n, aV, y, aW, aX, z, V, aY, j int32
	var aZ, W, a0, a1, a2, a3, a4, a5, A, a6, X, a7, Y, a8, a9, ba int32
	Z = m.G0
	f = Z - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aa
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if B == 12 {
		goto l
	}
	k = q
	o = B
m:
	D = o & 255
	if D == 7 {
		goto n
	}
	if D == 10 {
		goto o
	}
	b = k
	r = o
p:
	H = r & 255
	if H != 8 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = af + I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if ag == I {
		goto r
	}
	K = 0
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + L
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch ah {
	case 0:
		goto t
	default:
		t = s
	case 10:
		goto u
	}
f:
	Fn10293(m, g, J+K, t, l1, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	N = al - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if a6 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn11804(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return ba + 56
l:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	o = ab
	goto m
d:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(az) < 2 {
		goto v
	}
	Q = Fn11286(m, i)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aB&64 != 0 {
		u = Q
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aC - 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aD
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10295(m, u, aE, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = l0 + R
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aG == 0 {
		goto w
	}
	l = S
x:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aI == 0 {
		e = d
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ == 10 {
		goto y
	}
	w = d
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aQ
	e = w
i:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aR == 10 {
		goto A
	}
	p = l
B:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if U&65280 == 0 {
		n = e
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	n = e
j:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aX
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if V&65280 == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aY + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	W = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a1&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
n:
	c = k
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		c = F
		goto c
	}
	b = F
	r = G
	goto p
D:
	if uint32(r&255) <= 2 {
		goto E
	}
	Fn10294(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
q:
	if H != 6 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, ac, l0+ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto b
	}
a:
	return 0
r:
	K = 16
	goto s
u:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aj + 8
	goto f
t:
	Fn10105(m, L, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = 25638056
	goto f
E:
	if o&255 != 10 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if an == 0 {
		goto e
	}
	ao = Fn10102(m, O)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq&6 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if at != 2 {
		c = b
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		c = b
		goto c
	}
	Fn11322(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
v:
	u = i
	goto h
w:
	Fn10105(m, R, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	l = 25638056
	goto x
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aK != 0 {
		goto F
	}
	T = v + 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aP == 0 {
		e = T
		goto i
	}
	w = T
	goto z
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aN = Fn10107(m, d, l, 8, int32(uint32(aM)>>31), f+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = aN
	goto j
A:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	p = aS + 8
	goto B
C:
	Fn11804(m, j)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, e, W, j, l, A, B, C, b, n, X, Y, Z, aa, p, ab int32
	var D, ac, E, ad, ae, f, af, ag, ah, ai, aj, q, ak, F, al, G int32
	var am, an, ao, H, ap, I, aq, ar, as, at, r, au, J, av, K, aw int32
	var ax, ay, az, g, aA, aB, aC, aD, aE, L, aF, aG, c, h, aH, N int32
	var aI, aJ, aK, aL, s, aM, d, aN, aO, t, aP, aQ, u, aR, aS, aT int32
	var aU, aV, O, aW, v, aX, k, aY, o, aZ, w, a0, a1, x, P, a2 int32
	var i, a3, Q, a4, a5, a6, a7, y, a8, R, a9, S, ba, bb, bc, bd int32
	var be, z, bf, T, bg, U, bh, bi, bj int32
	var bk int64
	V = m.G0
	e = V - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + W
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if l == 7 {
		goto m
	}
	if l == 10 {
		goto n
	}
	b = j
	n = l
o:
	if n != 8 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, f, l0+ag, l0+ah, l1, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ak == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	G = al - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	H = ao - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	Fn11600(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bf == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bg - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn11804(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bj + 56
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = l0 + a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if a8 == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11804(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
h:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bc == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bd)+8)) = 1
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aH) < 2 {
		goto q
	}
	N = Fn11286(m, h)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aJ&64 != 0 {
		s = N
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	s = aL
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, s, l0+aM, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aP == 0 {
		k = d
		goto j
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ == 10 {
		goto r
	}
	v = d
s:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aX
	k = v
j:
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(k))) = bk
	o = k
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + a1
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if P&65280 == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 1
k:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q == 0 {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a5&-1008 != 0 {
		goto b
	}
	Fn11215(m, i)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
m:
	c = j
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		c = B
		goto c
	}
	b = B
	n = C
	goto o
v:
	if uint32(n) <= 2 {
		goto w
	}
	Fn10294(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
p:
	if n != 6 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+X, l0+Y, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ab == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ac - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto b
	}
a:
	return 0
w:
	if l != 10 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if aq == 0 {
		goto e
	}
	ar = Fn10102(m, I)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if au == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	K = av - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay&6 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+az)+8)) = 0
	goto b
e:
	g = Fn11261(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aB != 2 {
		c = b
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aC + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	L = aE - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		c = b
		goto c
	}
	Fn11322(m, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
q:
	s = h
	goto i
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aR != 0 {
		goto x
	}
	O = u + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if aW == 0 {
		k = O
		goto j
	}
	v = O
	goto s
x:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aU = Fn10107(m, d, t, 2, int32(uint32(aT)>>31), e+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = aU
	goto t
u:
	Fn11804(m, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, f, b, ap, o, O, P, aq, Q, c, R, ar, as, p, at, q int32
	var au, av, i, aw, v, ax, ay, d, w, az, aA, aB, aC, j, S, aD int32
	var T, aE, x, y, U, aF, V, z, W, r, s, aG, X, aH, aI, Y int32
	var A, Z, B, t, aa, aJ, aK, aL, ab, aM, aN, aO, aP, aQ, C, aR int32
	var aS, D, ac, aT, E, aU, ad, aV, aW, aX, F, ae, G, aY, aZ, a0 int32
	var g, a1, a2, H, a3, a4, a5, a6, a7, af, a8, I, a9, h, J, ba int32
	var ag, bb, n, bc, K, bd, be, L, ah, bf, k, bg, bh, bi, bj, bk int32
	var bl, bm, bn, e, bo, ai, aj, ak, bp, N, al, bq, u, br, am, bs int32
	var l, bt, an, bu, bv, bw, bx int32
	var by int64
	_, _ = aB, aO
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ap
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if O != 8 {
		goto o
	}
	Q = o
p:
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = ar + as
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if R != at {
		k = c
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto q
	}
	if q < 0 {
		goto r
	}
	if q&4 == 0 {
		k = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aU&33554431 != 0 {
		goto s
	}
	ad = 0
t:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ad
	ae = aV
u:
	G = c + ae
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aY == 0 {
		k = c
		goto c
	}
	if F == 0 {
		g = G
		goto g
	}
	aZ = Fn10323(m, F, G, b, f+12, 0, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = aZ
e:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bo == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ai&65280 == 0 {
		u = e
		goto h
	}
	if ai&255 == 10 {
		goto v
	}
	N = e
w:
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
	u = N
h:
	by = *(*int64)(unsafe.Add(a, uint32(u)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + br
	bs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(am))) = by
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	an = bt - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bv&-1008 != 0 {
		goto d
	}
	Fn11215(m, l)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
d:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bx + 56
c:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bh, b, bi+bj)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	e = bm
	goto e
g:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a1 == 0 {
		h = g
		goto i
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a2 == 10 {
		goto y
	}
	I = g
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a9
	h = I
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if ag&65280 == 0 {
		n = h
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	n = h
j:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bc == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + be
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ah&65280 == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bf + 1
	goto b
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, o, aW, l1, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = 25638056
	goto e
o:
	if O != 10 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if aq != 8 {
		goto k
	}
	Q = P + 8
	goto p
q:
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	F = au
	ae = q
	goto u
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aw) {
		goto A
	}
	d = c
	w = R
B:
	az = *(*int32)(unsafe.Add(a, uint32(w)+204))
	if az != 0 {
		goto l
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if aA&128 == 0 {
		goto l
	}
	aB = Fn11542(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto C
	}
D:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+204))
	if aJ != 0 {
		k = d
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aK&128 == 0 {
		k = d
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aL != 0 {
		goto E
	}
F:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aO = Fn11292(m, aN, i, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aS
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if ac&65280 == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aT + 1
	goto b
A:
	v = Fn11500(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if v == 0 {
		e = 25638056
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = ay
	goto B
a:
	return 0
C:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(S) {
		goto G
	}
	x = j
H:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	V = *(*int32)(unsafe.Add(a, uint32(y+(U|aF)<<2)))
	if V == -1 {
		goto I
	}
	z = V + y
	W = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if W == i {
		B = z
		goto m
	}
	r = z
	s = W
J:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aG != U {
		goto f
	}
	if s == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if X != aH {
		goto f
	}
	aI = Fn28009(m, s+16, i+16, X)
	a = m.M
	if aI == 0 {
		B = r
		goto m
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Y == -1 {
		goto K
	}
	A = Y + y
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z != i {
		r = A
		s = Z
		goto J
	}
	B = A
m:
	t = B
n:
	if t != 0 {
		g = t
		goto g
	}
	goto D
G:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aD&64 == 0 {
		goto L
	}
M:
	T = Fn11286(m, j)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = T
	x = T
	goto H
L:
	*(*int32)(unsafe.Add(a, uint32(j))) = S - 1
	goto M
I:
	t = 0
	goto n
K:
	t = 0
	goto n
E:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
	goto F
s:
	ad = E
	goto t
y:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a3 != 0 {
		goto N
	}
	af = H + 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a8 == 0 {
		h = af
		goto i
	}
	I = af
	goto z
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a6 = Fn10107(m, g, b, 1, int32(uint32(a5)>>31), f+12)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = a6
	goto j
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = aj + 8
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if bp == 0 {
		u = ak
		goto h
	}
	N = ak
	goto w
x:
	Fn11804(m, l)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, b, o, p, q, r, s, h, I, t, J, K, L, u, v int32
	var i, w, e, f, N, O, P, Q, R, S, T, x, j, y, z, A int32
	var c, U, B, V, C, W, X, D, E, k, F, G, Y, l, Z, aa int32
	var ab, ac, g, ad, ae, n int32
	var af int64
	_ = K
	d = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	o = l0 + 38
	p = d
	q = d
	r = -1
	s = d
	h = d
f:
	if r != 1 {
		goto g
	}
	i = p
	w = q
	e = s
	f = h
h:
	if w == 0 {
		goto i
	}
	x = 1
j:
	*(*int32)(unsafe.Add(a, _consts[63])) = f
	j = i
	y = x
	z = e
	A = f
k:
	if l1 != 16 {
		goto b
	}
	if y == 0 {
		goto b
	}
	n = -1
c:
	m.G0 = b + 192
	return n
l:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(g)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	n = g
	goto c
a:
	goto l
d:
	X = int32(m.ExcTag)
	af = int64(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return 0
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if I != 1 {
		n = 0
		goto c
	}
	t = l0 + 4
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J == 0 {
		goto o
	}
	K = 25638312
	L = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = b + 16
	u = b + 16
	v = b + 12
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	i = o
	w = 0
	e = t
	f = L
	goto h
o:
	j = o
	y = 1
	z = t
	A = h
	goto k
p:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, O, P, Q, R, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	x = base.B2i32(S == -1)
	goto j
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == U {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	if B&128 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	Fn9443(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto a
q:
	Fn28045(m, c)
	a = m.M
	goto a
m:
	D = int32(af)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 12
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G == 0 {
		goto e
	}
	if F == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y == F {
		goto r
	}
	l = 0
s:
	if l != 0 {
		goto t
	}
	Fn12165(m, k, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = G
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+180))
	p = Z
	q = E
	r = l
	s = aa
	h = ab
	goto f
}
func Fn11621(m *base.Module, l0 int32) {
	a := m.M
	var ac, j, ad, u, ae, d, af, ag, v, ah, k, ai, w, aj, x, q int32
	var r, y, ak, l, al, am, z, an, A, ao, B, ap, aq, ar, C, D int32
	var n, as, at, c, au, av, E, aw, ax, ay, F, o, G, e, az, H int32
	var aA, I, aB, aC, J, aD, K, aE, aF, aG, p, aH, aI, L, aJ, f int32
	var aK, aL, N, aM, b, aN, aO, O, aP, aQ, aR, P, aS, Q, aT, aU int32
	var aV, aW, R, s, S, aX, T, g, U, h, aY, aZ, V, a0, i, a1 int32
	var a2, W, a3, a4, X, a5, Y, a6, a7, Z, t, aa, a8, a9, ba, ab int32
	var bb, bc, bd int32
	var be int64
	ac = m.G0
	j = ac - 16
	m.G0 = j
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ad&4 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u == 0 {
		goto j
	}
	Fn9443(m, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	v = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	Fn9443(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if k == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	w = ai - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		goto e
	}
	Fn9485(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x != 0 {
		goto p
	}
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aq&16 == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = D
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if as != 210 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(n+32)))
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	E = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	Fn11320(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&128 != 0 {
		goto s
	}
	Fn9443(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	F = n + 28
	if uint32(F) < uint32(D+C*28) {
		n = F
		goto r
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if o != 0 {
		goto t
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn9443(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aH&64 != 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	L = aI - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto k
	}
	Fn9443(m, p)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		goto g
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aK&64 != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	N = aL - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto g
	}
	Fn9443(m, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aN&64 != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	O = aO - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto c
	}
	Fn11320(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aQ&128 != 0 {
		goto v
	}
	Fn9443(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if P != 0 {
		goto w
	}
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Q != 0 {
		goto y
	}
z:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if aU&2 == 0 {
		goto l
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aV&2 == 0 {
		goto l
	}
	Fn11528(m, 25641804, 8564, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 0 {
		goto A
	}
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if Y != 0 {
		goto C
	}
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a7 == 0 {
		goto e
	}
	Z = 0
	t = Z
	aa = Z
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+t)))
	Fn11621(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = aa + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(ab) < uint32(bb) {
		t = t + 4
		aa = ab
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn9443(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
e:
	m.G0 = j + 16
	return
a:
	return
p:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q != 0 {
		goto E
	}
	B = x
F:
	Fn9443(m, B)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
E:
	r = q<<2 - 4
	y = q
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(a, uint32(ak+r)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if al&64 != 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	z = am - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto n
	}
	Fn9443(m, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
n:
	A = y - 1
	if A != 0 {
		r = r - 4
		y = A
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	B = ao
	goto F
s:
	Fn28045(m, c)
	a = m.M
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if G != 0 {
		goto H
	}
	K = o
I:
	Fn9443(m, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto u
H:
	e = o
J:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if az == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aA - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
o:
	J = e + 16
	if uint32(J) < uint32(o+G<<4) {
		e = J
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	K = aD
	goto I
v:
	Fn28045(m, b)
	a = m.M
	goto c
w:
	Fn9443(m, P)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto x
y:
	Fn9443(m, Q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto z
A:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = R + s<<18>>31&-20
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = aX + int32(uint32(s&8192)>>13) + int32(uint32(s)>>14)&1
	if T != 0 {
		goto K
	}
L:
	Fn9443(m, S)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto B
K:
	g = S
	U = T
M:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aY&64 != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto h
	}
	Fn9443(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if i == 0 {
		goto i
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a1&64 != 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	W = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto i
	}
	Fn9443(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	be = *(*int64)(unsafe.Add(a, uint32(g+4)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = be
	Fn11623(m, j+8, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	X = U - 1
	if X != 0 {
		g = g + 20
		U = X
		goto M
	}
	goto L
C:
	Fn11322(m, Y)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn12421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, ad, v, ae, w, af, p, ag, h, x, b, y, z, ah, ai, A int32
	var B, aj, ak, C, al, i, j, D, E, F, am, G, H, an, k, g int32
	var I, ao, ap, J, aq, ar, K, L, as, N, at, au, av, l, n, O int32
	var P, Q, aw, R, S, ax, o, T, ay, az, U, aA, aB, aC, V, aD int32
	var W, aE, q, aF, r, s, X, aG, Y, aH, Z, aI, aa, aJ, aK, ab int32
	var aL, aM, aN, d, aO, aP, e, aQ, c int32
	var t, ac, u int64
	f = -1
	if l0 == 0 {
		c = f
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if ad == 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto h
	}
	h = w
i:
	if l1 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if ah == -554844497 {
		goto k
	}
	base.MemoryFill(m, h, int32(0), int32(128))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, ai, l1, int32(112))
l:
	if l2 != 0 {
		goto m
	}
	A = l0
n:
	B = A
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+300)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aj == 0 {
		goto p
	}
q:
	i = 0
	if l0 == i {
		k = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j <= 0 {
		k = i
		goto c
	}
	D = 1
	E = j - D
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != D {
		goto r
	}
	G = i
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	H = F + E<<2
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	k = an
c:
	if k != 0 {
		goto t
	}
u:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = t
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 4294967295
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ay == T {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if aB == 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if W == 0 {
		goto z
	}
	r = W
A:
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+356)) = 17592186044417
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = s
	X = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = X
	if X != 0 {
		goto B
	}
C:
	Y = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Y
	if Y != 0 {
		goto D
	}
E:
	Z = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = Z
	if Z != 0 {
		goto F
	}
G:
	aa = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = aa
	if aa == 0 {
		goto H
	}
I:
	ab = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ab
	if ab != 0 {
		goto J
	}
K:
	aM = *(*int32)(unsafe.Add(a, _consts[141]))
	if aM == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 8799
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 8800
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0)+464)) = 1
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if aO != 0 {
		c = d
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[142]))
	e = m.T0[aP].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if e != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = e
	if e != 0 {
		c = d
		goto b
	}
	c = -1
b:
	return c
f:
	v = Fn12218(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = v
	if v == 0 {
		c = f
		goto b
	}
	goto g
a:
	return 0
h:
	af = *(*int32)(unsafe.Add(a, _consts[142]))
	p = m.T0[af].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p == 0 {
		c = f
		goto b
	}
	h = p
	goto i
j:
	x = 0
	base.MemoryFill(m, h, x, int32(128))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == x {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8836
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8837
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8819
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8818
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8826
	*(*int32)(unsafe.Add(a, uint32(b))) = 8804
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8824
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8809
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8808
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8807
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8806
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8813
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8812
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8810
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8825
	y = 8821
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8820
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8817
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8816
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8815
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8811
	z = 8802
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8801
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8823
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8822
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
P:
	B = l0
	goto o
k:
	base.MemoryCopy(m, h, l1, int32(128))
	goto l
m:
	A = l2
	goto n
p:
	ak = *(*int32)(unsafe.Add(a, _consts[142]))
	C = m.T0[ak].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	if C == 0 {
		c = f
		goto b
	}
	goto q
r:
	am = *(*int32)(unsafe.Add(a, uint32(F+j<<2-8)))
	G = am
	goto s
t:
	g = k
Q:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I != 0 {
		goto R
	}
S:
	J = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if J != 0 {
		goto T
	}
U:
	K = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if K == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L == 0 {
		goto d
	}
	m.T0[K].(func(*base.Module, int32))(m, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N != 0 {
		goto V
	}
W:
	au = *(*int32)(unsafe.Add(a, _consts[143]))
	m.T0[au].(func(*base.Module, int32))(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = 0
	if l0 == l {
		o = l
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n <= 0 {
		o = l
		goto e
	}
	O = 1
	P = n - O
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n != O {
		goto X
	}
	R = l
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	S = Q + P<<2
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	o = ax
e:
	if o != 0 {
		g = o
		goto Q
	}
	goto u
R:
	ao = *(*int32)(unsafe.Add(a, _consts[143]))
	m.T0[ao].(func(*base.Module, int32))(m, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto S
T:
	aq = *(*int32)(unsafe.Add(a, _consts[143]))
	m.T0[aq].(func(*base.Module, int32))(m, J)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto U
V:
	Fn12661(m, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto W
X:
	aw = *(*int32)(unsafe.Add(a, uint32(Q+n<<2-8)))
	R = aw
	goto Y
v:
	az = *(*int32)(unsafe.Add(a, _consts[142]))
	U = m.T0[az].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = U
	if U == 0 {
		c = f
		goto b
	}
	goto w
x:
	aC = *(*int32)(unsafe.Add(a, _consts[142]))
	V = m.T0[aC].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = V
	if V == 0 {
		c = f
		goto b
	}
	goto y
z:
	aE = *(*int32)(unsafe.Add(a, _consts[142]))
	q = m.T0[aE].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = q
	if q == 0 {
		c = f
		goto b
	}
	r = q
	goto A
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aG | 4
	goto C
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aH | 16
	goto E
F:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aI | 128
	goto G
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+72)) = 8834
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aK | 256
	goto I
J:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aL | 2
	goto K
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = aN | 64
	goto M
N:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 2147483647
	goto O
}
func Fn13238(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, au, av, aw, ax, ay, l, q, r, az, aA, aB, aC, I, aD, aE int32
	var aF, aG, aH, aI, aJ, J, aK, aL, aM, b, K, L, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, N, O, P, aW, aX, s, Q, n, R, t, S int32
	var u, h, aY, aZ, v, a0, i, a1, T, U, w, x, V, W, X, a2 int32
	var a3, j, a4, Y, y, Z, aa, ab, a5, ac, ad, ae, o, af, ag, z int32
	var A, ah, ai, a6, aj, a7, B, a8, a9, ba, k, bb, bc, ak int32
	var c, d, al, am, f, C, D, an, ao, ap, E, F, g, aq, ar, p float64
	var bd, e, as, at, G int64
	_ = aW
	H = 0
	if l0 == H {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aw {
	case 0:
		goto m
	case 1, 9:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
		ak = H
	case 8:
		goto r
	}
s:
	return ak
l:
	au = Fn12689(m, 9357320)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		return au
	}
a:
	return 0
r:
	bb = Fn12689(m, 9357320)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ak = bb
	goto s
p:
	c = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	aM = m.G0
	b = aM - 192
	m.G0 = b
	if base.F64_gt(c, float64(0)) != 0 {
		goto t
	}
	K = -1
u:
	d = base.F64_abs(c)
	if base.F64_eq(d, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	L = 0
w:
	switch L + 1 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
	if base.F64_ne(c, c) != 0 {
		goto z
	}
	if base.F64_eq(c, float64(0)) != 0 {
		goto A
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto h
	}
	if base.F64_ne(d, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aV)
	bd = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
b:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+147)) = uint8(a8)
	a9 = Fn12689(m, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	k = a9
c:
	m.G0 = b + 192
	return k
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ != 0 {
		goto B
	}
	J = 8800673
C:
	aK = Fn12689(m, J)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return aK
q:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aH = Fn12689(m, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return aH
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if q == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if r != 0 {
		goto D
	}
i:
	az = Fn12689(m, 9357320)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return az
m:
	ax = Fn12689(m, 9357320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return ax
D:
	if 2 <= q {
		goto E
	}
	I = r
F:
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	aE = Fn12523(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return aE
E:
	Fn13225(m, r, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	I = aC
	goto F
B:
	J = 8780740
	goto C
x:
	aP = Fn12689(m, 8393359)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	k = aP
	goto c
y:
	aN = Fn12689(m, 8393360)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = aN
	goto c
t:
	K = 1
	goto u
v:
	L = K
	goto w
z:
	aR = Fn12689(m, 9069352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = aR
	goto c
A:
	aT = Fn12689(m, 9213763)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = aT
	goto c
h:
	if base.F64_gt(c, float64(-2.147483648e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto d
	}
	N = base.I32_trunc_sat_f64_s(c)
	if N == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	aW = Fn27984(m, b+160, 29, 8963206, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = b + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if Q == 0 {
		u = s
		h = s
		goto j
	}
	n = 0
	R = Q
H:
	*(*uint8)(unsafe.Add(a, uint32(b+48+n))) = uint8(R)
	t = n + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n+(b+160|1)))))
	if S == 0 {
		goto I
	}
	if t < 99 {
		n = t
		R = S
		goto H
	}
I:
	u = s
	h = b + 48 + t
j:
	if h-u <= 98 {
		goto J
	}
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(h-1))) = uint8(aZ)
	goto b
d:
	if base.F64_lt(d, float64(1e-05))|base.F64_gt(d, float64(1e+09)) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = c
	e = base.I64_reinterpret_f64(d)
	if e <= 4503599627370495 {
		goto L
	}
	if 9218868437227405311 < uint64(e) {
		ar = d
		goto k
	}
	U = -1023
	as = int64(uint64(e) >> 32)
	if as != 1072693248 {
		goto M
	}
	if base.I32_wrap_i64(e) != 0 {
		G = e
		w = U
		x = 1072693248
		goto e
	}
	p = float64(0)
f:
	W = base.I32_trunc_sat_f64_s(p)
	if 0 < W {
		goto N
	}
	X = 15
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X - W
	a2 = Fn27984(m, b+160, 28, 8773005, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	j = a2
g:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if a4 == 32 {
		goto P
	}
	ac = j
Q:
	ad = b + 160 + ac
	ae = ad
R:
	o = ae - 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if af == 48 {
		ae = o
		goto R
	}
	if af != 46 {
		goto S
	}
	ag = o
T:
	z = ag
	A = ad
U:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ah)
	ai = 1
	if ah != 0 {
		z = z + ai
		A = A + ai
		goto U
	}
	a6 = Fn28022(m, b+160)
	a = m.M
	aj = a6 + 1
	if 100 <= aj {
		goto V
	}
	B = aj
W:
	if B == 0 {
		goto b
	}
	base.MemoryCopy(m, b+48, b+160, B)
	goto b
G:
	O = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(O)
	P = b + O
	u = P
	h = P | 1
	goto j
J:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aY)
	goto b
K:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60129542165
	v = Fn27984(m, b+160, 28, 8876744, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if v <= 0 {
		j = v
		goto g
	}
	i = v
X:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+160+i))))
	if a1 == 101 {
		j = i
		goto g
	}
	T = 1
	if T < i {
		i = i - T
		goto X
	}
	j = 0
	goto g
k:
	p = ar
	goto f
e:
	V = x + 614242
	al = base.F64_convert_i32_s(int32(uint32(V)>>20) + w)
	am = base.F64_mul(al, float64(0.30102999566361177))
	f = base.F64_add(base.F64_reinterpret_i64(G&4294967295|base.I64_extend_i32_u(V&1048575+1072079006)<<32), float64(-1))
	C = base.F64_mul(f, base.F64_mul(f, float64(0.5)))
	D = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(f, C)) & -4294967296)
	an = float64(0.4342944818781689)
	ao = base.F64_mul(D, an)
	ap = base.F64_add(am, ao)
	E = base.F64_div(f, base.F64_add(f, float64(2)))
	F = base.F64_mul(E, E)
	g = base.F64_mul(F, F)
	aq = base.F64_add(base.F64_mul(E, base.F64_add(C, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(F, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(f, D), C))
	ar = base.F64_add(ap, base.F64_add(base.F64_add(ao, base.F64_sub(am, ap)), base.F64_add(base.F64_mul(aq, an), base.F64_add(base.F64_mul(al, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(aq, D), float64(2.5082946711645275e-11))))))
	goto k
Y:
	at = base.I64_reinterpret_f64(base.F64_mul(d, float64(1.8014398509481984e+16)))
	G = at
	w = -1077
	x = base.I32_wrap_i64(int64(uint64(at) >> 32))
	goto e
L:
	if base.F64_eq(d, float64(0)) != 0 {
		goto Z
	}
	if 0 <= e {
		goto Y
	}
	p = base.F64_div(base.F64_sub(d, d), float64(0))
	goto f
Z:
	p = math.Float64frombits(uint64(0xfff0000000000000))
	goto f
M:
	G = e
	w = U
	x = base.I32_wrap_i64(as)
	goto e
N:
	X = 14
	goto O
P:
	Y = j
aa:
	y = b + 160
ab:
	Z = y + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aa)
	if aa != 0 {
		y = Z
		goto ab
	}
	ab = Y - 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if a5 == 32 {
		Y = ab
		goto aa
	}
	ac = ab
	goto Q
S:
	ag = o + 1
	goto T
V:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(a7)
	B = 99
	goto W
}
func Fn13291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, az, e, H, Q, l, f, aA, aB, aC, aD, b, aE, aF, y, aG int32
	var aH, aI, aJ, n, aK, z, aL, aM, aN, R, S, g, o, T, U, A int32
	var aO, V, W, aP, X, aQ, p, I, Y, Z, aa, q, J, ab, r, h int32
	var aR, aS, ac, aT, c, aU, B, aV, aW, aX, C, aY, aZ, a0, a1, ad int32
	var a2, ae, a3, a4, af, a5, a6, D, ag, ah, ai, a7, aj, ak, al, K int32
	var L, am, i, s, an, ao, E, a8, ap, aq, a9, ar, ba, t, N, as int32
	var at, au, u, O, av, v, j, bb, bc, aw, bd, d, be, F, bf, bg int32
	var bh, G, bi, bj, bk, bl int32
	var k, w, x int64
	var ax, ay float64
	P = 0
	az = m.G0
	e = az - 48
	m.G0 = e
	if l1 == P {
		goto p
	}
	if l0 == 0 {
		goto b
	}
	if l1 != 1 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ad <= 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a3 != 4 {
		goto s
	}
	D = ad
t:
	ag = 1
	ah = D - ag
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != ag {
		goto u
	}
	aj = P
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = ai + ah<<2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = K
	L = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if L == K {
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if am == 0 {
		goto x
	}
	i = L
	s = am
	an = K
y:
	ao = i + 1
	if 0 <= base.I32_extend8_s(s) {
		t = ao
		goto f
	}
	E = -1
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if -65 < a8 {
		u = E
		goto c
	}
	ap = i + 2
	aq = 224
	if s&aq != aq {
		t = ap
		goto f
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if -65 < a9 {
		u = E
		goto c
	}
	ar = 240
	if s&ar == ar {
		goto z
	}
	t = i + 3
f:
	N = an + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if as != 0 {
		i = t
		s = as
		an = N
		goto y
	}
	at = 0
	if at < N {
		goto A
	}
	au = at
B:
	u = au
c:
	O = u
l:
	ay = base.F64_convert_i32_s(O)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(av)+200))
	if v == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if j == 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(j))) = 3
	bb = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bc - 1
	G = j
h:
	Fn13234(m, l0, G)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, bj, al)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	m.G0 = e + 48
	return
p:
	if l0 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if Q == 0 {
		goto C
	}
	n = Fn12523(m, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if n != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+132))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+128))
	Fn12269(m, aL, 0, aM, 12, z+136)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
m:
	R = 0
	if n == R {
		goto D
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if S == 0 {
		goto E
	}
	g = n
	o = S
	T = R
F:
	U = g + 1
	if 0 <= base.I32_extend8_s(o) {
		p = U
		goto i
	}
	A = -1
	aO = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if -65 < aO {
		q = A
		goto d
	}
	V = g + 2
	W = 224
	if o&W != W {
		p = V
		goto i
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if -65 < aP {
		q = A
		goto d
	}
	X = 240
	if o&X == X {
		goto G
	}
	p = g + 3
i:
	I = T + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y != 0 {
		g = p
		o = Y
		T = I
		goto F
	}
	Z = 0
	if Z < I {
		goto H
	}
	aa = Z
I:
	q = aa
d:
	J = q
n:
	ax = base.F64_convert_i32_s(J)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(ab)+200))
	if r == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if h == 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	aR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aS - 1
	C = h
k:
	Fn13234(m, l0, C)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[143]))
	m.T0[aZ].(func(*base.Module, int32))(m, n)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
C:
	l = *(*int32)(unsafe.Add(a, uint32(H)+200))
	if l == 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if f == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	aA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aB - 1
	Fn13234(m, l0, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
o:
	aD = *(*int32)(unsafe.Add(a, _consts[142]))
	b = m.T0[aD].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if b != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		goto K
	}
L:
	Fn13234(m, l0, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto b
	}
a:
	return
J:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	Fn13234(m, l0, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
K:
	aG = *(*int32)(unsafe.Add(a, uint32(y)+132))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+128))
	Fn12269(m, aG, 0, aH, 12, y+136)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto L
D:
	J = -1
	goto n
E:
	J = 0
	goto n
G:
	if o&248 != 240 {
		q = A
		goto d
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	if -65 < aQ {
		q = A
		goto d
	}
	p = g + 4
	goto i
H:
	aa = I
	goto I
j:
	ac = 0
	aT = *(*int32)(unsafe.Add(a, _consts[142]))
	c = m.T0[aT].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if c != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B == 0 {
		C = ac
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)+132))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+128))
	Fn12269(m, aV, 0, aW, 12, B+136)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	C = ac
	goto k
M:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	C = c
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, e+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8592135
	Fn13230(m, l0, 23, 9315432, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, e+16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
s:
	Fn13289(m, l0, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a5 != 4 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = a6
	goto t
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(ai+D<<2-8)))
	aj = a7
	goto v
w:
	O = -1
	goto l
x:
	O = 0
	goto l
z:
	if s&248 != 240 {
		u = E
		goto c
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	if -65 < ba {
		u = E
		goto c
	}
	t = i + 4
	goto f
A:
	au = N
	goto B
g:
	aw = 0
	bd = *(*int32)(unsafe.Add(a, _consts[142]))
	d = m.T0[bd].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if d != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		G = aw
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)+132))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+128))
	Fn12269(m, bf, 0, bg, 12, F+136)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	G = aw
	goto h
N:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	G = d
	goto h
}
func Fn14464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, dY, r, dZ, d0, d1, aX, d2, d3, d4, aY, d5, h, d6, b, d7 int32
	var d8, d9, ea, eb, aZ, a0, a1, a2, w, x, G, H, I, a3, ec, ed int32
	var ee, ef, a4, a5, a6, J, a7, eg, a8, a9, ba, bb, bc, c, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, K int32
	var eh, ei, ej, ek, bK, bL, bM, d, el, em, en, eo, ep, eq, er, es int32
	var bN, L, et, bO, eu, k, e, bP, ev, bQ, ew, bR, ex, bS, ey, bT int32
	var ez, bU, bV, s, l, bW, eA, bX, bY, eB, bZ, N, eC, b0, b1, b2 int32
	var eD, b3, O, b4, b5, P, eE, b6, b7, b8, eF, Q, R, S, eG, b9 int32
	var eH, T, y, ca, cb, cc, U, cd, ce, V, W, cf, cg, X, Y, ch int32
	var Z, aa, ci, ab, ac, cj, ck, cl, cm, cn, co, cp, cq, eI, ad, cr int32
	var cs, ae, ct, af, ag, cu, ah, ai, cv, aj, ak, cw, cx, z, al, am int32
	var an, eJ, cy, eK, ao, A, cz, cA, cB, ap, cC, cD, aq, ar, cE, cF int32
	var as, at, cG, au, av, cH, aw, ax, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var eL, ay, cQ, cR, az, cS, aA, aB, cT, aC, aD, cU, aE, aF, cV, cW int32
	var B, aG, cX, cY, cZ, c0, c1, aH, c2, eM, eN, C, c3, c4, eO, c5 int32
	var D, eP, eQ, c6, eR, n, f, c7, eS, c8, eT, c9, eU, da, eV, db int32
	var eW, dc, dd, t, o, de, eX, df, dg, eY, dh, aI, eZ, di, dj, dk int32
	var e0, dl, aJ, dm, dn, aK, e1, do, dp, dq, e2, e3, e4, u, e5, e6 int32
	var aL, e7, e8, p, g, dr, e9, ds, fa, dt, fb, du, fc, dv, fd, dw int32
	var dx, v, q, dy, fe, dz, dA, ff, dB, aM, fg, dC, dD, dE, fh, dF int32
	var aN, dG, dH, aO, fi, dI, dJ, dK, fj, fk, fl, dL, dM, dN, dO, dP int32
	var fm, fn, fo, fp, i, dQ, fq, dR, aP, fr, E, dS, F, aQ, aR, dT int32
	var dU, fs, ft, aS, aT, aU, dV, fu, fv, aV, fw, fx, dW, dX, aW int32
	j = 0
	dY = m.G0
	r = dY - 16
	m.G0 = r
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dZ == j {
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d2 == 0 {
		goto m
	}
	Fn14384(m, l3)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h = Fn14386(m, l3)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b = Fn14386(m, l3)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if b == 0 {
		i = j
		goto b
	}
	d8 = Fn14484(m, b, l2)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		i = j
		goto b
	}
	ea = Fn14484(m, l0, l1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		i = j
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aZ <= 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = 0
	if a1 < a0 {
		goto o
	}
	a2 = a1
p:
	w = 1
	x = 0
	G = a2
	H = j
	I = j
	a3 = aZ
q:
	if G != 0 {
		goto r
	}
	bb = H
	bc = I
s:
	c = bc ^ -1
	bd = bb << 5
t:
	be = 1
	bf = c & be
	bg = int32(uint32(c)>>(uint(be)%32)) & bf
	bh = int32(uint32(c)>>2) & bg
	bi = int32(uint32(c)>>3) & bh
	bj = int32(uint32(c)>>4) & bi
	bk = int32(uint32(c)>>5) & bj
	bl = int32(uint32(c)>>6) & bk
	bm = int32(uint32(c)>>7) & bl
	bn = int32(uint32(c)>>8) & bm
	bo = int32(uint32(c)>>9) & bn
	bp = int32(uint32(c)>>10) & bo
	bq = int32(uint32(c)>>11) & bp
	br = int32(uint32(c)>>12) & bq
	bs = int32(uint32(c)>>13) & br
	bt = int32(uint32(c)>>14) & bs
	bu = int32(uint32(c)>>15) & bt
	bv = int32(uint32(c)>>16) & bu
	bw = int32(uint32(c)>>17) & bv
	bx = int32(uint32(c)>>18) & bw
	by = int32(uint32(c)>>19) & bx
	bz = int32(uint32(c)>>20) & by
	bA = int32(uint32(c)>>21) & bz
	bB = int32(uint32(c)>>22) & bA
	bC = int32(uint32(c)>>23) & bB
	bD = int32(uint32(c)>>24) & bC
	bE = int32(uint32(c)>>25) & bD
	bF = int32(uint32(c)>>26) & bE
	bG = int32(uint32(c)>>27) & bF
	bH = int32(uint32(c)>>28) & bG
	bI = int32(uint32(c)>>29) & bH
	bJ = int32(uint32(c)>>30) & bI
	K = bd | bf + bg + bh + bi + bj + bk + bl + bm + bn + bo + bp + bq + br + bs + bt + bu + bv + bw + bx + by + bz + bA + bB + bC + bD + bE + bF + bG + bH + bI + bJ + int32(uint32(c)>>31)&bJ
	eh = Fn14488(m, l0, l0, K)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		i = j
		goto b
	}
	ej = Fn14488(m, b, b, K)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		i = j
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bL < bK {
		goto u
	}
	bM = bL
v:
	d = bM + 1
	el = Fn14412(m, l0, d)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		i = j
		goto b
	}
	en = Fn14412(m, b, d)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		i = j
		goto b
	}
	ep = Fn14412(m, h, d)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		i = j
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bN = -1
	L = 0
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eu = m.G0
	k = eu - 16
	if (es^bN)&1 != 0 {
		goto w
	}
	e = L
x:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bP = e & (bO ^ et)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO ^ bP
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bR = e & (bQ ^ ew)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bQ ^ bR
	ex = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ex ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bT = e & (bS ^ ey) & 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bS ^ bT
	ez = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ez ^ bT
	if d <= 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 1 {
		goto y
	}
	b4 = L
z:
	b5 = b4 << 2
	P = bU + b5
	eE = *(*int32)(unsafe.Add(a, uint32(P)))
	b6 = b5 + bV
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	b8 = e & (b7 ^ eE)
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7 ^ b8
	eF = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = eF ^ b8
c:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = R - 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if eG&4 != 0 {
		goto A
	}
	if R == 0 {
		goto B
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(eI+S<<2)))
	cr = 0
	cs = 16
	ae = int32(uint32(ad) >> (uint(cs) % 32))
	if ae != 0 {
		goto C
	}
	ct = cr
D:
	if ae != 0 {
		goto E
	}
	af = ad
F:
	ag = int32(uint32(af) >> 8)
	if ag != 0 {
		goto G
	}
	cu = 0
H:
	if ag != 0 {
		goto I
	}
	ah = af
J:
	ai = int32(uint32(ah) >> 4)
	if ai != 0 {
		goto K
	}
	cv = 0
L:
	if ai != 0 {
		goto M
	}
	aj = ah
N:
	ak = int32(uint32(aj) >> 2)
	if ak != 0 {
		goto O
	}
	cw = 0
P:
	if ak != 0 {
		goto Q
	}
	cx = aj
R:
	z = S<<5 | base.B2i32(ad != cr) | ct | cu | cv | cw + base.B2i32(1 < uint32(cx))
d:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = am - 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eJ&4 != 0 {
		goto S
	}
	if am == 0 {
		goto T
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(eL+an<<2)))
	cQ = 0
	cR = 16
	az = int32(uint32(ay) >> (uint(cR) % 32))
	if az != 0 {
		goto U
	}
	cS = cQ
V:
	if az != 0 {
		goto W
	}
	aA = ay
X:
	aB = int32(uint32(aA) >> 8)
	if aB != 0 {
		goto Y
	}
	cT = 0
Z:
	if aB != 0 {
		goto aa
	}
	aC = aA
ab:
	aD = int32(uint32(aC) >> 4)
	if aD != 0 {
		goto ac
	}
	cU = 0
ad:
	if aD != 0 {
		goto ae
	}
	aE = aC
af:
	aF = int32(uint32(aE) >> 2)
	if aF != 0 {
		goto ag
	}
	cV = 0
ah:
	if aF != 0 {
		goto ai
	}
	cW = aE
aj:
	B = an<<5 | base.B2i32(ay != cQ) | cS | cT | cU | cV + base.B2i32(1 < uint32(cW))
e:
	if B < z {
		goto ak
	}
	aG = B
al:
	if aG < -1 {
		goto am
	}
	cX = 3
	cY = aG*cX + cX
	cZ = 0
	if cZ < cY {
		goto an
	}
	c0 = cZ
ao:
	c1 = 1
	aH = c1
	c2 = c0 + c1
ap:
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	C = 0
	c3 = C - aH
	c4 = 31
	eO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = -1
	D = eN & int32(uint32(c3)>>(uint(c4)%32)) & (int32(uint32(eO-1)>>(uint(c4)%32)) ^ c5)
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D ^ eP
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = m.G0
	n = eR - 16
	if D != 0 {
		goto aq
	}
	f = C
ar:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	c7 = f & (c6 ^ eQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c6 ^ c7
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS ^ c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	c9 = f & (c8 ^ eT)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c8 ^ c9
	eU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eU ^ c9
	da = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	db = f & (da ^ eV) & 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = da ^ db
	eW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eW ^ db
	if d <= 0 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 1 {
		goto as
	}
	dm = C
at:
	dn = dm << 2
	aK = dc + dn
	e1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	do = dn + dd
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	dq = f & (dp ^ e1)
	*(*int32)(unsafe.Add(a, uint32(do))) = dp ^ dq
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = e2 ^ dq
f:
	e3 = Fn14447(m, h, b, l0)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		goto au
	}
	u = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(b)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e8 = m.G0
	p = e8 - 16
	if e6&int32(uint32(u-aL)>>31) != 0 {
		goto av
	}
	g = u
aw:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dr = g & (aL ^ e7)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL ^ dr
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e9 ^ dr
	ds = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dt = g & (ds ^ fa)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ds ^ dt
	fb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fb ^ dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dv = g & (du ^ fc) & 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = du ^ dv
	fd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fd ^ dv
	if d <= 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 1 {
		goto ax
	}
	dG = u
ay:
	dH = dG << 2
	aO = dw + dH
	fi = *(*int32)(unsafe.Add(a, uint32(aO)))
	dI = dH + dx
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dK = g & (dJ ^ fi)
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ ^ dK
	fj = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = fj ^ dK
g:
	fk = Fn14485(m, b, b)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk == 0 {
		i = u
		goto b
	}
	dL = 0
	if D != 0 {
		goto az
	}
	dM = aH
aA:
	dN = 1
	dO = c2 - dN
	if dO != 0 {
		aH = (dL-D)&c3 | dM + dN
		c2 = dO
		goto ap
	}
am:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dP
	fm = Fn14486(m, l0, l0, K)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm == 0 {
		i = dP
		goto b
	}
	fo = Fn14485(m, l0, l0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	i = base.B2i32(fo != 0)
b:
	if l3 != 0 {
		goto aB
	}
h:
	aW = i
i:
	m.G0 = r + 16
	return aW
l:
	d0 = Fn14411(m, l0, l1)
	a = m.M
	d1 = m.ExcPending
	if d1 == 0 {
		aX = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX
		aW = base.B2i32(d0 != aX)
		goto i
	}
a:
	return 0
m:
	d3 = Fn14411(m, l0, l2)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	aW = base.B2i32(d3 != aY)
	goto i
n:
	c = -1
	bd = 0
	goto t
o:
	a2 = a0
	goto p
r:
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+x)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+x)))
	a4 = w - 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a4
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a5 - w
	a6 = ed | ef
	if a6 != 0 {
		goto aC
	}
	J = w
aD:
	a7 = J + H
	eg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a8 = eg&a6 | I&a4
	a9 = 1
	ba = a3 - a9
	if ba != 0 {
		w = J
		x = x + 4
		G = G - a9
		H = a7
		I = a8
		a3 = ba
		goto q
	}
	bb = a7
	bc = a8
	goto s
aC:
	J = a5
	goto aD
u:
	bM = bK
	goto v
w:
	e = bN
	goto x
y:
	s = bV
	l = bU
	bW = L
aE:
	eA = *(*int32)(unsafe.Add(a, uint32(l)))
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bY = e & (bX ^ eA)
	*(*int32)(unsafe.Add(a, uint32(s))) = bX ^ bY
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = eB ^ bY
	bZ = 4
	N = l + bZ
	eC = *(*int32)(unsafe.Add(a, uint32(N)))
	b0 = s + bZ
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	b2 = e & (b1 ^ eC)
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1 ^ b2
	eD = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = eD ^ b2
	b3 = 8
	O = bW + 2
	if d&2147483646 != O {
		s = s + b3
		l = l + b3
		bW = O
		goto aE
	}
	if d&1 == 0 {
		goto c
	}
	b4 = O
	goto z
A:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < b9 {
		goto aF
	}
	cp = Q
aG:
	if R != 0 {
		goto aH
	}
	cq = 0
aI:
	z = cq
	goto d
aF:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = eH
	y = S
	ca = Q
	cb = b9
	cc = Q
aJ:
	if y != 0 {
		goto aK
	}
	U = -1
aL:
	cd = 0
	ce = 16
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	W = int32(uint32(V) >> (uint(ce) % 32))
	if W != 0 {
		goto aM
	}
	cf = cd
aN:
	cg = 0
	if W != 0 {
		goto aO
	}
	X = V
aP:
	Y = int32(uint32(X) >> 8)
	if Y != 0 {
		goto aQ
	}
	ch = cg
aR:
	if Y != 0 {
		goto aS
	}
	Z = X
aT:
	aa = int32(uint32(Z) >> 4)
	if aa != 0 {
		goto aU
	}
	ci = 0
aV:
	if aa != 0 {
		goto aW
	}
	ab = Z
aX:
	ac = int32(uint32(ab) >> 2)
	if ac != 0 {
		goto aY
	}
	cj = 0
aZ:
	if ac != 0 {
		goto a0
	}
	ck = ab
a1:
	if y != 0 {
		goto a2
	}
	cl = cf | base.B2i32(V != cg) | ch | ci | cj + base.B2i32(1 < uint32(ck))
a3:
	cm = (U^-1)&32 + ca + cl
	cn = 1
	co = cb - cn
	if co != 0 {
		T = T + 4
		y = y - cn
		ca = cm
		cb = co
		cc = U
		goto aJ
	}
	cp = cm
	goto aG
aK:
	U = cc
	goto aL
aM:
	cf = ce
	goto aN
aO:
	X = W
	goto aP
aQ:
	ch = 8
	goto aR
aS:
	Z = Y
	goto aT
aU:
	ci = 4
	goto aV
aW:
	ab = aa
	goto aX
aY:
	cj = 2
	goto aZ
a0:
	ck = ac
	goto a1
a2:
	cl = cd
	goto a3
aH:
	cq = cp
	goto aI
B:
	z = 0
	goto d
C:
	ct = cs
	goto D
E:
	af = ae
	goto F
G:
	cu = 8
	goto H
I:
	ah = ag
	goto J
K:
	cv = 4
	goto L
M:
	aj = ai
	goto N
O:
	cw = 2
	goto P
Q:
	cx = ak
	goto R
S:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < cy {
		goto a4
	}
	cO = al
a5:
	if am != 0 {
		goto a6
	}
	cP = 0
a7:
	B = cP
	goto e
a4:
	eK = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = eK
	A = an
	cz = al
	cA = cy
	cB = al
a8:
	if A != 0 {
		goto a9
	}
	ap = -1
ba:
	cC = 0
	cD = 16
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	ar = int32(uint32(aq) >> (uint(cD) % 32))
	if ar != 0 {
		goto bb
	}
	cE = cC
bc:
	cF = 0
	if ar != 0 {
		goto bd
	}
	as = aq
be:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto bf
	}
	cG = cF
bg:
	if at != 0 {
		goto bh
	}
	au = as
bi:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto bj
	}
	cH = 0
bk:
	if av != 0 {
		goto bl
	}
	aw = au
bm:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto bn
	}
	cI = 0
bo:
	if ax != 0 {
		goto bp
	}
	cJ = aw
bq:
	if A != 0 {
		goto br
	}
	cK = cE | base.B2i32(aq != cF) | cG | cH | cI + base.B2i32(1 < uint32(cJ))
bs:
	cL = (ap^-1)&32 + cz + cK
	cM = 1
	cN = cA - cM
	if cN != 0 {
		ao = ao + 4
		A = A - cM
		cz = cL
		cA = cN
		cB = ap
		goto a8
	}
	cO = cL
	goto a5
a9:
	ap = cB
	goto ba
bb:
	cE = cD
	goto bc
bd:
	as = ar
	goto be
bf:
	cG = 8
	goto bg
bh:
	au = at
	goto bi
bj:
	cH = 4
	goto bk
bl:
	aw = av
	goto bm
bn:
	cI = 2
	goto bo
bp:
	cJ = ax
	goto bq
br:
	cK = cC
	goto bs
a6:
	cP = cO
	goto a7
T:
	B = 0
	goto e
U:
	cS = cR
	goto V
W:
	aA = az
	goto X
Y:
	cT = 8
	goto Z
aa:
	aC = aB
	goto ab
ac:
	cU = 4
	goto ad
ae:
	aE = aD
	goto af
ag:
	cV = 2
	goto ah
ai:
	cW = aF
	goto aj
ak:
	aG = z
	goto al
an:
	c0 = cY
	goto ao
au:
	i = 0
	goto b
aq:
	f = c5
	goto ar
as:
	t = dd
	o = dc
	de = C
bt:
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	dg = f & (df ^ eX)
	*(*int32)(unsafe.Add(a, uint32(t))) = df ^ dg
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = eY ^ dg
	dh = 4
	aI = o + dh
	eZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	di = t + dh
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	dk = f & (dj ^ eZ)
	*(*int32)(unsafe.Add(a, uint32(di))) = dj ^ dk
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = e0 ^ dk
	dl = 8
	aJ = de + 2
	if d&2147483646 != aJ {
		t = t + dl
		o = o + dl
		de = aJ
		goto bt
	}
	if d&1 == 0 {
		goto f
	}
	dm = aJ
	goto at
av:
	g = -1
	goto aw
ax:
	v = dx
	q = dw
	dy = u
bu:
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dA = g & (dz ^ fe)
	*(*int32)(unsafe.Add(a, uint32(v))) = dz ^ dA
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ff ^ dA
	dB = 4
	aM = q + dB
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	dC = v + dB
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dE = g & (dD ^ fg)
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD ^ dE
	fh = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh ^ dE
	dF = 8
	aN = dy + 2
	if d&2147483646 != aN {
		v = v + dF
		q = q + dF
		dy = aN
		goto bu
	}
	if d&1 == 0 {
		goto g
	}
	dG = aN
	goto ay
az:
	dM = dL
	goto aA
aB:
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if dQ != 0 {
		goto bv
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dR = fq - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = dR
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	E = *(*int32)(unsafe.Add(a, uint32(fr+dR<<2)))
	if uint32(aP) <= uint32(E) {
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = aP - E
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = dS - F
	aQ = 1
	aR = (dS - aQ) & 15
	if F&aQ == 0 {
		aS = F
		aT = aR
		goto k
	}
	dT = 1
	dU = F - dT
	if aR != 0 {
		aS = dU
		aT = aR - dT
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ft
	aS = dU
	aT = 15
k:
	if aP == E+aQ {
		goto j
	}
	aU = aT
	dV = aS
bw:
	if aU == 0 {
		goto bx
	}
	aV = aU - 1
by:
	if aV != 0 {
		goto bz
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fx
	dW = 15
bA:
	dX = dV - 2
	if dX != 0 {
		aU = dW
		dV = dX
		goto bw
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = E
	goto h
bv:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = dQ - 1
	goto h
bx:
	fu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fv
	aV = 15
	goto by
bz:
	dW = aV - 1
	goto bA
}
func Fn14545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, as, b, i, at, au, av, U, aw, ax, ay, v, j, k, p, g int32
	var C, V, W, q, X, az, aA, aB, r, aC, D, E, w, h, f, aD int32
	var c, F, aE, Y, Z, G, aF, aa, H, aG, ab, I, aH, ac, J, aI int32
	var ad, ae, aJ, n, aK, af, l, o, ag, K, ah, aL, ai, aM, aj, aN int32
	var aO, aP, aQ, aR, s, t, aS, ak, al, am, an, x, u, y, L, z int32
	var aT, aU, ao, N, O, aV, P, aW, Q, ap, aX, A, R, S, T, d int32
	var e, aY, aZ, aq, a0, a1, a2, a3, a4, a5, ar int32
	_, _, _, _, _ = ax, aN, aP, a1, a4
	B = 0
	as = m.G0
	b = as - 16
	m.G0 = b
	i = Fn14499(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	ax = Fn15030(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	v = B
	j = B
	k = B
e:
	p = 2
	g = v
f:
	C = g - j
	if uint32(C) <= uint32(p) {
		goto l
	}
	h = C
	f = g
m:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aD + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if uint32(h) < 2 {
		goto n
	}
	F = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Y = 31
	if aE&Y != Y {
		goto o
	}
	Z = h - 2
	if Z == 0 {
		n = F
		goto d
	}
	G = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if 0 <= aF {
		l = G
		o = Z
		goto c
	}
	aa = h - 3
	if aa == 0 {
		n = G
		goto d
	}
	H = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aG {
		l = H
		o = aa
		goto c
	}
	ab = h - 4
	if ab == 0 {
		n = H
		goto d
	}
	I = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if 0 <= aH {
		l = I
		o = ab
		goto c
	}
	ac = h - 5
	if ac == 0 {
		n = I
		goto d
	}
	J = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	if 0 <= aI {
		l = J
		o = ac
		goto c
	}
	ad = h - 6
	if ad == 0 {
		n = J
		goto d
	}
	ae = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	if 0 <= aJ {
		l = ae
		o = ad
		goto c
	}
	d = 123
	e = 190
b:
	Fn15026(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15027(m, 8980247, e, 8635449)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 13, d, aq, aq)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	a1 = Fn15033(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14500(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
p:
	ar = -1
q:
	m.G0 = b + 16
	return ar
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	a4 = Fn15033(m)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		ar = T
		goto q
	}
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8980247, 125, 8635449)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 13, 524295, U, U)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
s:
	if 0 <= T {
		goto r
	}
	d = 155
	e = 314
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ah = Fn14142(m, b+12, b+8, b+4, b, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ah&128 != 0 {
		goto u
	}
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = aR - c + j
	if ah&1 != 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto g
	}
	if t != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aS != 0 {
		goto g
	}
	ak = k - 1
	if ak != 0 {
		v = f
		j = s
		k = ak
		goto e
	}
	T = s
x:
	goto s
l:
	V = 524295
	W = 138
	q = p - C
	X = q + g
	if uint32(X) < uint32(q) {
		d = V
		e = W
		goto b
	}
	az = Fn14502(m, i, X)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		d = V
		e = W
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = Fn14306(m, l0, aB+g, q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if r <= 0 {
		goto y
	}
	w = r + g
	if uint32(w) < uint32(r) {
		goto z
	}
	if uint32(r) < uint32(q) {
		p = q
		g = w
		goto f
	}
	h = w - j
	f = w
	goto m
y:
	D = 142
	E = 157
	if g != j {
		d = D
		e = E
		goto b
	}
	if r != 0 {
		d = D
		e = E
		goto b
	}
	if k != 0 {
		d = D
		e = E
		goto b
	}
	goto h
z:
	d = 155
	e = 163
	goto b
n:
	d = 142
	e = 179
	goto b
c:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= ag {
		goto i
	}
	K = ag & 127
	if 4 < uint32(K) {
		goto A
	}
	if uint32(K) <= uint32(o-1) {
		goto i
	}
	p = l - c + K + 1
	g = f
	goto f
o:
	l = F
	o = h - 1
	goto c
d:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if aK < 0 {
		goto B
	}
	af = 2
C:
	p = n - c + af
	g = f
	goto f
B:
	af = 3
	goto C
i:
	goto t
A:
	d = 155
	e = 216
	goto b
u:
	ai = Fn15019(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ai < 0 {
		goto D
	}
	aj = 8388607
E:
	if aj&ai != 155 {
		goto h
	}
	aN = Fn15031(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn15030(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto v
D:
	aj = 2147483647
	goto E
w:
	if k != -1 {
		v = f
		j = s
		k = k + 1
		goto e
	}
	d = 123
	e = 246
	goto b
g:
	al = f - s
	if uint32(t) <= uint32(al) {
		A = t
		R = f
		goto j
	}
	am = 155
	an = 266
	x = t - al
	if x < 0 {
		d = am
		e = an
		goto b
	}
	if uint32(f^-1) < uint32(x) {
		d = am
		e = an
		goto b
	}
	if x == 0 {
		A = t
		R = f
		goto j
	}
	u = 16384
	y = x
	L = f
F:
	if uint32(y) < uint32(u) {
		goto G
	}
	z = u
H:
	aT = Fn14502(m, i, z+L)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto I
	}
	ao = y - z
	N = z
	O = L
J:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = Fn14306(m, l0, aV+O, N)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if P <= 0 {
		goto K
	}
	Q = P + O
	ap = N - P
	if ap != 0 {
		N = ap
		O = Q
		goto J
	}
	if ao != 0 {
		u = u << (uint(base.B2i32(uint32(u) < 1073741823)) % 32)
		y = ao
		L = Q
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = aX
	R = Q
j:
	S = A + s
	if uint32(S) < uint32(A) {
		goto L
	}
	if k != 0 {
		v = R
		j = S
		goto e
	}
	T = S
	goto x
G:
	z = y
	goto H
I:
	d = 524295
	e = 280
	goto b
K:
	d = 142
	e = 287
	goto b
L:
	d = 155
	e = 302
	goto b
}
func Fn14902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, aU, l, W, n, aV, aW, X, aX, aY, aZ, Y, a0, u, Z, aa int32
	var a1, v, a2, a3, ab, a4, i, a5, a6, a7, w, a8, a9, ba, d, bb int32
	var bc, ac, bd, be, ad, bf, bg, b, bh, c, bi, bj, bk, ae, bl, k int32
	var bm, bn, af, bo, x, y, z, bp, ag, bq, A, r, ah, ai, aj, B int32
	var ak, al, C, D, am, an, E, F, ao, G, H, ap, I, J, aq, ar int32
	var as, at, au, av, aw, ax, br, K, ay, az, L, aA, N, O, aB, P int32
	var Q, aC, R, S, aD, aE, o, bs, s, bt, bu, bv, bw, T, bx, by int32
	var bz, bA, bB, U, bC, p, V, aF, t, bD, bE, bF, bG, aG, bH, bI int32
	var bJ, bK, bL, bM, bN, aH, bO, aI, j, aJ, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, aK, bY, bZ, b0, b1, b2, aL, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, aM, cc, cd, ce, cf, aN, cg, aO, ch, ci, aP, cj, e int32
	var f, g, ck, aQ, aR, aS, aT, cl, cm, cn, q int32
	h = 0
	aU = m.G0
	l = aU - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	W = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if n == h {
		goto h
	}
	if W == 0 {
		goto i
	}
	u = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if Z == u {
		v = u
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		v = u
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = int32(uint32(a1^-1)>>2) & 1
d:
	if v == 0 {
		goto j
	}
	i = Fn14803(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	a9 = Fn14407(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	d = Fn14407(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto l
	}
	ac = 0
m:
	if ac == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	b = Fn14379(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
p:
	Fn15026(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn15027(m, 8982367, 313, 8766185)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 16, 524291, ae, ae)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = h
	f = b
	g = 0
b:
	Fn14804(m, i)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aQ = 0
	aR = e
	aS = f
	aT = g
q:
	Fn14383(m, aS)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn14404(m, aT)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn14404(m, aR)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	q = aQ
c:
	m.G0 = l + 16
	return q
h:
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8982367, 285, 8766185)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	X = 0
	Fn15028(m, 16, 786690, X, X)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		q = h
		goto c
	}
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15027(m, 8982367, 289, 8766185)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 16, 125, Y, Y)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	q = h
	goto c
j:
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8982367, 294, 8766185)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 16, 159, ab, ab)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	q = h
	goto c
k:
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8982367, 300, 8766185)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 16, 524330, w, w)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	q = w
	goto c
l:
	ac = bc
	goto m
n:
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15027(m, 8982367, 306, 8766185)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 16, 524291, ad, ad)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = h
	f = h
	g = h
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if k == 0 {
		goto s
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = y - 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bp&4 != 0 {
		goto t
	}
	if y == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(br+z<<2)))
	ay = 0
	az = 16
	L = int32(uint32(K) >> (uint(az) % 32))
	if L != 0 {
		goto v
	}
	aA = ay
w:
	if L != 0 {
		goto x
	}
	N = K
y:
	O = int32(uint32(N) >> 8)
	if O != 0 {
		goto z
	}
	aB = 0
A:
	if O != 0 {
		goto B
	}
	P = N
C:
	Q = int32(uint32(P) >> 4)
	if Q != 0 {
		goto D
	}
	aC = 0
E:
	if Q != 0 {
		goto F
	}
	R = P
G:
	S = int32(uint32(R) >> 2)
	if S != 0 {
		goto H
	}
	aD = 0
I:
	if S != 0 {
		goto J
	}
	aE = R
K:
	o = z<<5 | base.B2i32(K != ay) | aA | aB | aC | aD + base.B2i32(1 < uint32(aE))
e:
	if o < l1<<3 {
		goto L
	}
	s = l1
M:
	bt = Fn14416(m, l0, s, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto N
	}
	if s<<3 <= o {
		goto f
	}
	by = Fn14488(m, c, c, 8-o&7)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15027(m, 8982367, 334, 8766185)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 16, 524291, U, U)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	e = U
	f = b
	g = c
	goto b
o:
	c = Fn14407(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	goto p
s:
	Fn15026(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn15027(m, 8982367, 318, 8766185)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 16, 524304, af, af)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = h
	f = b
	g = c
	goto b
t:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < ag {
		goto O
	}
	aw = x
P:
	if y != 0 {
		goto Q
	}
	ax = 0
R:
	o = ax
	goto e
O:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	A = bq
	r = z
	ah = x
	ai = ag
	aj = x
S:
	if r != 0 {
		goto T
	}
	B = -1
U:
	ak = 0
	al = 16
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	D = int32(uint32(C) >> (uint(al) % 32))
	if D != 0 {
		goto V
	}
	am = ak
W:
	an = 0
	if D != 0 {
		goto X
	}
	E = C
Y:
	F = int32(uint32(E) >> 8)
	if F != 0 {
		goto Z
	}
	ao = an
aa:
	if F != 0 {
		goto ab
	}
	G = E
ac:
	H = int32(uint32(G) >> 4)
	if H != 0 {
		goto ad
	}
	ap = 0
ae:
	if H != 0 {
		goto af
	}
	I = G
ag:
	J = int32(uint32(I) >> 2)
	if J != 0 {
		goto ah
	}
	aq = 0
ai:
	if J != 0 {
		goto aj
	}
	ar = I
ak:
	if r != 0 {
		goto al
	}
	as = am | base.B2i32(C != an) | ao | ap | aq + base.B2i32(1 < uint32(ar))
am:
	at = (B^-1)&32 + ah + as
	au = 1
	av = ai - au
	if av != 0 {
		A = A + 4
		r = r - au
		ah = at
		ai = av
		aj = B
		goto S
	}
	aw = at
	goto P
T:
	B = aj
	goto U
V:
	am = al
	goto W
X:
	E = D
	goto Y
Z:
	ao = 8
	goto aa
ab:
	G = F
	goto ac
ad:
	ap = 4
	goto ae
af:
	I = H
	goto ag
ah:
	aq = 2
	goto ai
aj:
	ar = J
	goto ak
al:
	as = ak
	goto am
Q:
	ax = aw
	goto R
u:
	o = 0
	goto e
v:
	aA = az
	goto w
x:
	N = L
	goto y
z:
	aB = 8
	goto A
B:
	P = O
	goto C
D:
	aC = 4
	goto E
F:
	R = Q
	goto G
H:
	aD = 2
	goto I
J:
	aE = S
	goto K
L:
	bs = base.I32_div_s(o+7, int32(8))
	s = bs
	goto M
N:
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8982367, 329, 8766185)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 16, 524291, T, T)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = T
	f = b
	g = c
	goto b
f:
	p = 0
	V = p
	aF = 10
an:
	if base.B2i32(l2 == p)|base.B2i32(l3 == p) != 0 {
		goto ao
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = Fn14411(m, bJ, l3)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		j = V
		aJ = l2
		goto g
	}
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8982367, 348, 8766185)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 16, 524291, aH, aH)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	e = V
	f = b
	g = c
	goto b
ap:
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8982367, 390, 8766185)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aP = 0
	Fn15028(m, 16, 176, aP, aP)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	e = j
	f = b
	g = c
	goto b
g:
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+92))
	bR = Fn14470(m, d, bP, bQ, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto aq
	}
ar:
	Fn15026(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15027(m, 8982367, 362, 8766185)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aK = 0
	Fn15028(m, 16, 524291, aK, aK)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = j
	f = b
	g = c
	goto b
as:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	j = aI
	aJ = aI
	goto g
ao:
	t = 0
	bD = Fn14900(m, l4, b, l+12, i, l0, s, t, t, t, t)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto as
	}
	Fn15026(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn15027(m, 8982367, 341, 8766185)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aG = 0
	Fn15028(m, 16, 524330, aG, aG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = bI
	f = b
	g = c
	goto b
at:
	bZ = Fn14453(m, d, d, c, k)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto au
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	b5 = Fn14470(m, d, d, b4, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto av
	}
aw:
	Fn15026(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15027(m, 8982367, 375, 8766185)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aM = 0
	Fn15028(m, 16, 524291, aM, aM)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	e = j
	f = b
	g = c
	goto b
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	bU = Fn14466(m, d, d, W, bT, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		goto at
	}
	goto ar
au:
	Fn15026(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn15027(m, 8982367, 366, 8766185)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 16, 524291, aL, aL)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e = j
	f = b
	g = c
	goto b
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(cd == 0) == 0 {
		aQ = i
		aR = j
		aS = b
		aT = c
		goto q
	}
	if base.B2i32(l2 != p)&base.B2i32(l3 != p) != 0 {
		goto ay
	}
	aO = aF - 1
	if aO != 0 {
		V = j
		aF = aO
		goto an
	}
	goto ap
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	b8 = Fn14465(m, d, d, aJ, b7, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto ax
	}
	goto aw
ay:
	Fn15026(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn15027(m, 8982367, 385, 8766185)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aN = 0
	Fn15028(m, 16, 157, aN, aN)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	e = j
	f = b
	g = c
	goto b
}
func Fn15163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, j, B, e, C, D, E, ah, ai, aj, F, G, ak, al, am, H int32
	var an, ao, I, J, ap, v, aq, ar, as, d, K, at, au, av, f, L int32
	var aw, b, k, l, N, ax, w, ay, h, az, aA, O, aB, P, x, aC int32
	var Q, R, aD, S, y, aE, T, U, aF, V, g, aG, z, p, aH, n int32
	var aI, aJ, aK, aL, W, aM, aN, aO, q, r, s, aP, aQ, c, aR, aS int32
	var aT, aU, aV, X, aW, t, aX, Y, aY, aZ, a0, a1, Z, aa, ab, a2 int32
	var A, a3, a4, ac, a5, u, o, a6, a7, ad, a8, i int32
	var a9, ba, ae, bb, bc, bd, be, af int64
	ag = m.G0
	j = ag - 16
	m.G0 = j
	B = -1
	if l0 == 0 {
		o = B
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		o = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if C&16777216 == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if av == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	L = j + 8
	aw = m.G0
	b = aw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	k = b + 32
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(k))) = 8700517
	l = b + 12
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(l))) = 8531600
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ba
	w = b + 12
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(w))) = ae
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	bb = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	h = -1
	az = Fn15142(m, l0, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		r = f
		s = h
		goto e
	}
	O = b + 32
	if O == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(O)+16))
	P = base.B2i32(aB != -1)
j:
	x = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = base.B2i32(P == x) | base.B2i32(aC == x)
	R = b + 52
	if R == x {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R)+16))
	S = base.B2i32(aD != -1)
l:
	y = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	T = base.B2i32(S == y) | base.B2i32(aE == y)
	if Q != 0 {
		goto m
	}
	U = y
n:
	if U != 0 {
		r = f
		s = h
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if T != 0 {
		goto o
	}
	V = 1
p:
	g = b + 32 + V*20
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = Fn15905(m, z, 8988440, 1112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if p == 0 {
		r = f
		s = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	n = b + 12
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aI
	bd = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(g))) = be
	aJ = Fn15142(m, l0, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		q = h
		goto f
	}
	if g == 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	W = base.B2i32(aL != -1)
r:
	if W == 0 {
		q = h
		goto f
	}
	aM = Fn14221(m, b+92, b+8, z)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		q = h
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aO
	q = 1
f:
	r = p
	s = q
e:
	Fn15908(m, r, 8988440, 1130)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.G0 = b + 96
	u = s
s:
	if 0 < u {
		i = u
		goto d
	}
	o = u
b:
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8988440, 139, 8420611)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 6, 122, ad, ad)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	i = o
d:
	m.G0 = j + 16
	return i | i>>31
c:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8988440, 137, 8420611)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 6, 107, ac, ac)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = -2
	goto d
g:
	if A != -2 {
		u = A
		goto s
	}
	goto c
t:
	aQ = m.G0
	c = aQ - 48
	m.G0 = c
	if l1 != 0 {
		goto u
	}
	ab = 0
v:
	m.G0 = c + 48
	A = ab
	goto g
h:
	D = C & 983047
	switch D - 65537 {
	case 0, 2:
		goto c
	case 1:
		goto w
	default:
	}
	switch D - 6 {
	case 0:
	case 1:
		goto c
	default:
		goto t
	}
	v = 0
	if l1 == v {
		o = v
		goto b
	}
	if l2 == 0 {
		o = v
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	as = m.G0
	d = as - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	K = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	at = Fn14138(m, 23377736, d+20, d+28)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.G0 = d + 32
	A = base.B2i32(at != 0)
	goto g
w:
	E = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if E != 0 {
		goto x
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if G != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = Fn16136(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = al
z:
	an = Fn15154(m, F, F, H, 8630685)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	I = an
A:
	J = 1
	if I == 0 {
		i = J
		goto d
	}
	Fn14135(m, l1, 5, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = J
	goto d
x:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ai = Fn15154(m, E, ah, 0, 8630685)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		I = ai
		goto A
	}
a:
	return 0
y:
	H = G
	goto z
i:
	P = 0
	goto j
k:
	S = 0
	goto l
m:
	U = T
	goto n
o:
	V = 0 - Q
	goto p
q:
	W = 0
	goto r
B:
	Fn15864(m, 9229355, 8988440, 75)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 8426990
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	af = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = af
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aT = Fn15489(m, aR, aS, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	X = Fn15166(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if 17 <= uint32(X) {
		goto B
	}
	t = Fn14153(m, 4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if t != 0 {
		goto C
	}
	aa = 0
D:
	ab = aa
	goto v
C:
	if aT != 0 {
		goto E
	}
	Y = 0
F:
	aY = Fn14148(m, t, Y, X)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto G
	}
	Fn14135(m, l1, 4, t)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Z = 1
H:
	aa = Z
	goto D
E:
	Y = aV
	goto F
G:
	Fn14151(m, t)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Z = 0
	goto H
}
func Fn17143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, aw, b, n, X, ax, Y, i, o, Z, ay, aa, az, j, p, ab int32
	var aA, ac, aB, s, A, aC, aD, aE, t, aF, c, u, aG, B, C, D int32
	var E, ad, aH, e, ae, aI, F, G, H, I, af, aJ, f, J, aK, aL int32
	var k, aM, ag, g, d, K, l, ah, L, q, v, aN, ai, aO, aP, w int32
	var N, aQ, O, aR, aj, ak, aS, al, am, P, aT, an, Q, aU, R, aV int32
	var x, y, ao, ap, S, aq, ar, T, r, z, aW, as, at, au, aX, aY int32
	var U, aZ, h, a0, a1, a2, V int32
	var a3, a4, a5, a6, av, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi int64
	W = 0
	aw = m.G0
	b = aw - 144
	m.G0 = b
	if l2 != 0 {
		goto h
	}
	i = b + 32
i:
	if l1 != 0 {
		goto j
	}
	j = i
k:
	if l3 != 0 {
		goto l
	}
	s = j
m:
	A = b + 12
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(A))) = av
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aC
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(s))) = a8
	if l4 == 0 {
		goto n
	}
	t = 0
	aF = m.G0
	c = aF - 1056
	m.G0 = c
	u = b + 32
	if l4|u == t {
		goto o
	}
	if u == 0 {
		e = W
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG == 0 {
		e = W
		goto c
	}
	B = t
	C = u
	D = c + 528
p:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	E = B + 1
	ad = C + 20
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aH == 0 {
		e = E
		goto c
	}
	if uint32(B) < 127 {
		B = E
		C = ad
		D = D + 4
		goto p
	}
	e = E
c:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c+528+e<<2))) = ae
	if l4 == ae {
		f = t
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aI == 0 {
		f = t
		goto d
	}
	F = c
	G = l4
	H = 0
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	I = H + 1
	af = G + 20
	aJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aJ == 0 {
		f = I
		goto d
	}
	if uint32(H) < 127 {
		F = F + 4
		G = af
		H = I
		goto q
	}
	f = I
d:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c+f<<2))) = J
	if f|e == J {
		goto r
	}
	Fn27998(m, c+528, e, 4, 10135)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn27998(m, c, f, 4, 10135)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	k = Fn15811(m, f+e+1, 20, 8980029, 192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if k == 0 {
		h = J
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if ag == 0 {
		goto s
	}
	g = c
	d = k
	K = ag
	l = c + 528
t:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah == 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = aO
	N = aP
v:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	O = Fn15868(m, aQ)
	a = m.M
	aR = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aj = Fn15868(m, aR)
	a = m.M
	if O != aj {
		al = aj
		goto w
	}
	ak = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aS != 0 {
		w = w + ak
		N = N + ak
		goto v
	}
	al = O
w:
	am = O - al
	if am == 0 {
		goto x
	}
	if 0 < am {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV
	bf = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	x = g
	y = l + 4
e:
	ao = d + 20
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap != 0 {
		g = x
		d = ao
		K = ap
		l = y
		goto t
	}
	S = x
	aq = ao
z:
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if ar == 0 {
		goto A
	}
	T = S + 4
	r = aq
	z = ar
B:
	aW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aW
	bh = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bi
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if as != 0 {
		T = T + 4
		r = r + 20
		z = as
		goto B
	}
	h = k
b:
	m.G0 = c + 1056
	if h == 0 {
		goto C
	}
	a0 = Fn15560(m, l0, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn16014(m, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = a0
f:
	m.G0 = b + 144
	return V
h:
	n = b + 32
	X = 0
	if l2 == X {
		Y = X
		goto D
	}
	ax = Fn28022(m, l2)
	a = m.M
	Y = ax
D:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = 8445663
	i = b + 52
	goto i
j:
	o = b + 12
	Z = 0
	if l1 == Z {
		aa = Z
		goto E
	}
	ay = Fn28022(m, l1)
	a = m.M
	aa = ay
E:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 8608060
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = a4
	j = i + 20
	goto k
l:
	p = b + 12
	ab = 0
	if l3 == ab {
		ac = ab
		goto F
	}
	aA = Fn28022(m, l3)
	a = m.M
	ac = aA
F:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = 8549627
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aB
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(j))) = a6
	s = j + 20
	goto m
n:
	aD = Fn15560(m, l0, b+32)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		V = aD
		goto f
	}
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8980029, at, 8844362)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 15, au, U, U)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = U
	goto b
o:
	at = 165
	au = 786690
	goto g
r:
	at = 183
	au = 131
	goto g
s:
	S = c
	aq = k
	goto z
u:
	L = l + 4
	q = d
	v = K
G:
	aN = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aN
	a9 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(q))) = ba
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if ai != 0 {
		L = L + 4
		q = q + 20
		v = ai
		goto G
	}
	h = k
	goto b
x:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	bb = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bc
	an = 4
	x = g + an
	y = l + an
	goto e
y:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU
	bd = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	x = g + 4
	y = l
	goto e
A:
	h = k
	goto b
C:
	V = 0
	goto f
}
func Fn17466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bd, b, G, H, I, J, K, L, N, O, P, Q, R, be, j, k int32
	var h, l, o, p, S, q, r, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, c, ag, ah, d, ai, aj, ak, al, am, an, ao, e int32
	var ap, aq, f, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, s, t, u, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var v, w, x, aR, aS, aT, aU, aV, aW, aX, y, z, A, aY, aZ, a0 int32
	var a1, a2, a3, B, C, D, a4, a5, a6, a7, g, a8, i, a9, ba, bf int32
	var bb, bg, bh, E, bi, bj, bk, F, n, bl, bm, bn, bc int32
	if l2 != 0 {
		goto a
	}
b:
	return
a:
	bd = m.G0
	b = bd + -64
	G = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = l0
	k = l1
	h = l2
	l = be
c:
	o = R
	p = Q
	S = l
	q = P
	r = O
	T = 1634760805
	U = N
	V = 857760878
	W = I
	X = 2036477234
	Y = K
	Z = G
	aa = J
	ab = L
	ac = H
	ad = 1797285236
	ae = 22
d:
	af = r + ad
	c = 16
	ag = base.I32_rotl(Z^af, c)
	ah = ag + aa
	d = 12
	ai = base.I32_rotl(ah^r, d)
	aj = ai + af
	ak = o + T
	al = base.I32_rotl(S^ak, c)
	am = al + U
	an = base.I32_rotl(am^o, d)
	ao = an + ak
	e = 8
	ap = base.I32_rotl(ao^al, e)
	aq = ap + am
	f = 7
	ar = base.I32_rotl(aq^an, f)
	as = aj + ar
	at = q + X
	au = base.I32_rotl(ac^at, c)
	av = au + Y
	aw = base.I32_rotl(av^q, d)
	ax = aw + at
	ay = base.I32_rotl(ax^au, e)
	az = base.I32_rotl(as^ay, c)
	aA = p + V
	aB = base.I32_rotl(W^aA, c)
	aC = aB + ab
	aD = base.I32_rotl(aC^p, d)
	aE = aD + aA
	aF = base.I32_rotl(aE^aB, e)
	aG = aF + aC
	aH = az + aG
	aI = base.I32_rotl(aH^ar, d)
	s = aI + as
	t = base.I32_rotl(s^az, e)
	u = t + aH
	aJ = base.I32_rotl(u^aI, f)
	aK = base.I32_rotl(ag^aj, e)
	aL = aK + ah
	aM = base.I32_rotl(aL^ai, f)
	aN = aM + ax
	aO = base.I32_rotl(aN^aF, c)
	aP = aO + aq
	aQ = base.I32_rotl(aP^aM, d)
	v = aQ + aN
	w = base.I32_rotl(v^aO, e)
	x = w + aP
	aR = base.I32_rotl(x^aQ, f)
	aS = av + ay
	aT = base.I32_rotl(aS^aw, f)
	aU = aT + aE
	aV = base.I32_rotl(aU^ap, c)
	aW = aV + aL
	aX = base.I32_rotl(aW^aT, d)
	y = aX + aU
	z = base.I32_rotl(y^aV, e)
	A = z + aW
	aY = base.I32_rotl(A^aX, f)
	aZ = base.I32_rotl(aD^aG, f)
	a0 = aZ + ao
	a1 = base.I32_rotl(aK^a0, c)
	a2 = a1 + aS
	a3 = base.I32_rotl(a2^aZ, d)
	B = a3 + a0
	C = base.I32_rotl(B^a1, e)
	D = C + a2
	a4 = base.I32_rotl(D^a3, f)
	a5 = 2
	a6 = ae - a5
	if uint32(a5) < uint32(a6) {
		o = aJ
		p = a4
		S = z
		q = aY
		r = aR
		T = B
		U = x
		V = y
		W = w
		X = v
		Y = D
		Z = C
		aa = A
		ab = u
		ac = t
		ad = s
		ae = a6
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t + H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D + K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + N
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR + O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY + P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4 + Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ + R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 1797285236
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + 2036477234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 857760878
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1634760805
	a7 = 64
	if uint32(a7) <= uint32(h) {
		goto e
	}
	g = h
f:
	a8 = 0
	if h != 1 {
		goto g
	}
	n = a8
h:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n+b))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	bn = bl ^ bm
	*(*uint8)(unsafe.Add(a, uint32(j+n))) = uint8(bn)
i:
	bc = h - g
	if bc != 0 {
		j = j + g
		k = k + g
		h = bc
		l = l + 1
		goto c
	}
	goto b
e:
	g = a7
	goto f
g:
	i = a8
j:
	a9 = j + i
	ba = i + b
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bb = k + i
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bh = bf ^ bg
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(bh)
	E = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ba+E))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bb+E))))
	bk = bi ^ bj
	*(*uint8)(unsafe.Add(a, uint32(a9+E))) = uint8(bk)
	F = i + 2
	if g&126 != F {
		i = F
		goto j
	}
	if g&1 == 0 {
		goto i
	}
	n = F
	goto h
}
func Fn17781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, ck, gg, cl, dR, gh, b, gi, gj, gk, gl, gm, gn, gp, gq, f int32
	var dS, J, Q, bC, bL, bZ, b0, cm, cn, l, co, E, d, dT, gr, gs int32
	var gt, cp, gu, dU, gv, gw, gx, gy, dV, gz, gA, gB, gC, dW, cq, dX int32
	var cr, dY, cs, dZ, ct, d0, cu, d1, cv, d2, cw, d3, cx, d4, cy, d5 int32
	var cz, d6, cA, d7, cB, d8, q, r, s, d9, t, u, v, aa, aQ, ea int32
	var ab, aR, eb, ac, aS, ec, ad, aT, ed, ae, aU, ee, af, aV, ef, ag int32
	var aW, eg, ah, aX, eh, ai, aY, ei, aj, aZ, ej, ak, a0, ek, al, a1 int32
	var el, am, a2, em, bD, bM, en, b1, b2, eo, R, b9, ep, ca, bN, an int32
	var S, b3, eq, j, cC, n, gD, er, es, cb, h, gE, cD, et, F, cE int32
	var a3, K, ao, T, cc, L, eu, ev, gF, cF, gG, gH, cd, bO, cG, ew int32
	var ex, gI, cH, gJ, cI, cJ, ey, ez, gK, gL, cK, cL, eA, eB, gM, cM int32
	var cN, eC, eD, gN, cO, cP, eE, ap, eF, gO, cQ, cR, eG, gP, a4, a5 int32
	var eH, a6, a7, aq, gQ, a8, eI, ar, gR, a9, eJ, as, gS, ba, eK, at int32
	var gT, bb, eL, U, gU, au, eM, bc, gV, bE, eN, bP, gW, bQ, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, cS, e0, cT, e1, e2, ce int32
	var cU, gX, c, gY, gZ, g0, g1, g2, g3, g4, g5, g, e3, N, V, bF int32
	var bR, b4, b5, cV, cW, o, cX, G, e, e4, g6, g7, g8, cY, g9, e5 int32
	var ha, hb, hc, hd, e6, he, hf, hg, hh, e7, cZ, e8, c0, e9, c1, fa int32
	var c2, fb, c3, fc, c4, fd, c5, fe, c6, ff, c7, fg, c8, fh, c9, fi int32
	var da, fj, w, x, y, fk, z, A, B, av, bd, fl, aw, be, fm, ax int32
	var bf, fn, ay, bg, fo, az, bh, fp, aA, bi, fq, aB, bj, fr, aC, bk int32
	var fs, aD, bl, ft, aE, bm, fu, aF, bn, fv, aG, bo, fw, aH, bp, fx int32
	var bG, bS, fy, b6, b7, fz, W, cf, fA, cg, bT, aI, X, b8, fB, k int32
	var db, p, hi, fC, fD, ch, i, hj, dc, fE, H, dd, bq, O, aJ, Y int32
	var ci, P, fF, fG, hk, de, hl, hm, cj, bU, df, fH, fI, hn, dg, ho int32
	var dh, di, fJ, fK, hp, hq, dj, dk, fL, fM, hr, dl, dm, fN, fO, hs int32
	var dn, do, fP, aK, fQ, ht, dp, dq, fR, hu, br, bs, fS, bt, bu, aL int32
	var hv, bv, fT, aM, hw, bw, fU, aN, hx, bx, fV, aO, hy, by, fW, Z int32
	var hz, aP, fX, bz, hA, bH, fY, bV, hB, bW, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, hC, dr, ds, bA, bB, C, dt, du, dv, dw int32
	var dx, dy, dz, dA, bI, bJ, D, dB, dC, dD, dE, dF, dG, dH, bX, bY int32
	var I, dI, dJ, dK, dL, dM, dN, dO, gb, dP, gc, gd, ge, gf, hD, dQ int32
	bK = l1 + 40
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	gg = 128
	*(*uint8)(unsafe.Add(a, uint32(bK+ck))) = uint8(gg)
	cl = ck + 1
	if uint32(cl) < 57 {
		cS = cl
	} else {
		dR = 63 - ck
		if dR != 0 {
			base.MemoryFill(m, bK+cl, int32(0), dR)
		} else {
		}
		gh = m.G0
		b = gh + -64
		gi = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		gj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		gk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		gl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		gm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		gn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		gp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		gq = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = bK
		dS = 1
		J = gq
		Q = gl
		bC = gp
		bL = gk
		bZ = gj
		b0 = gn
		cm = gi
		cn = gm
		for {
			l = 16
			co = *(*int32)(unsafe.Add(a, uint32(f)))
			E = -16711936
			d = 8
			dT = int32(uint32((co^base.I32_rotr(co, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(co, d)
			*(*int32)(unsafe.Add(a, uint32(b))) = dT
			gr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
			gs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
			gt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
			cp = 24
			gu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
			dU = gr | (gs<<(uint(l)%32) | gt<<(uint(cp)%32) | gu<<(uint(d)%32))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
			gv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
			gw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
			gx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
			gy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
			dV = gv | (gw<<(uint(l)%32) | gx<<(uint(cp)%32) | gy<<(uint(d)%32))
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = dV
			gz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
			gA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
			gB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
			gC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
			dW = gz | (gA<<(uint(l)%32) | gB<<(uint(cp)%32) | gC<<(uint(d)%32))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = dW
			cq = *(*int32)(unsafe.Add(a, uint32(f)+16))
			dX = int32(uint32((cq^base.I32_rotr(cq, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cq, d)
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
			cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
			dY = int32(uint32((cr^base.I32_rotr(cr, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cr, d)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = dY
			cs = *(*int32)(unsafe.Add(a, uint32(f)+24))
			dZ = int32(uint32((cs^base.I32_rotr(cs, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cs, d)
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ
			ct = *(*int32)(unsafe.Add(a, uint32(f)+28))
			d0 = int32(uint32((ct^base.I32_rotr(ct, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(ct, d)
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = d0
			cu = *(*int32)(unsafe.Add(a, uint32(f)+32))
			d1 = int32(uint32((cu^base.I32_rotr(cu, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cu, d)
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = d1
			cv = *(*int32)(unsafe.Add(a, uint32(f)+36))
			d2 = int32(uint32((cv^base.I32_rotr(cv, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cv, d)
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = d2
			cw = *(*int32)(unsafe.Add(a, uint32(f)+40))
			d3 = int32(uint32((cw^base.I32_rotr(cw, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cw, d)
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
			cx = *(*int32)(unsafe.Add(a, uint32(f)+44))
			d4 = int32(uint32((cx^base.I32_rotr(cx, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cx, d)
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = d4
			cy = *(*int32)(unsafe.Add(a, uint32(f)+48))
			d5 = int32(uint32((cy^base.I32_rotr(cy, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cy, d)
			*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
			cz = *(*int32)(unsafe.Add(a, uint32(f)+52))
			d6 = int32(uint32((cz^base.I32_rotr(cz, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cz, d)
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = d6
			cA = *(*int32)(unsafe.Add(a, uint32(f)+56))
			d7 = int32(uint32((cA^base.I32_rotr(cA, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cA, d)
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = d7
			cB = *(*int32)(unsafe.Add(a, uint32(f)+60))
			d8 = int32(uint32((cB^base.I32_rotr(cB, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cB, d)
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = d8
			q = 26
			r = 21
			s = 7
			d9 = base.I32_rotl(Q, q) ^ base.I32_rotl(Q, r) ^ base.I32_rotl(Q, s) + cm + ((bL^bZ)&Q ^ bZ) + dT + 1116352408
			t = 30
			u = 19
			v = 10
			aa = d9 + ((bC^b0)&J ^ bC&b0 + (base.I32_rotl(J, t) ^ base.I32_rotl(J, u) ^ base.I32_rotl(J, v)))
			aQ = d9 + cn
			ea = bZ + (aQ&(Q^bL) ^ bL) + (base.I32_rotl(aQ, q) ^ base.I32_rotl(aQ, r) ^ base.I32_rotl(aQ, s)) + dU + 1899447441
			ab = base.I32_rotl(aa, t) ^ base.I32_rotl(aa, u) ^ base.I32_rotl(aa, v) + (aa&(J^bC) ^ J&bC) + ea
			aR = ea + b0
			eb = dV + bL + (aR&(aQ^Q) ^ Q) + (base.I32_rotl(aR, q) ^ base.I32_rotl(aR, r) ^ base.I32_rotl(aR, s)) - 1245643825
			ac = base.I32_rotl(ab, t) ^ base.I32_rotl(ab, u) ^ base.I32_rotl(ab, v) + (ab&(aa^J) ^ aa&J) + eb
			aS = eb + bC
			ec = dW + Q + (aS&(aQ^aR) ^ aQ) + (base.I32_rotl(aS, q) ^ base.I32_rotl(aS, r) ^ base.I32_rotl(aS, s)) - 373957723
			ad = base.I32_rotl(ac, t) ^ base.I32_rotl(ac, u) ^ base.I32_rotl(ac, v) + (ac&(aa^ab) ^ aa&ab) + ec
			aT = J + ec
			ed = aQ + dX + (aT&(aR^aS) ^ aR) + (base.I32_rotl(aT, q) ^ base.I32_rotl(aT, r) ^ base.I32_rotl(aT, s)) + 961987163
			ae = base.I32_rotl(ad, t) ^ base.I32_rotl(ad, u) ^ base.I32_rotl(ad, v) + (ad&(ab^ac) ^ ab&ac) + ed
			aU = aa + ed
			ee = aR + dY + (aU&(aT^aS) ^ aS) + (base.I32_rotl(aU, q) ^ base.I32_rotl(aU, r) ^ base.I32_rotl(aU, s)) + 1508970993
			af = base.I32_rotl(ae, t) ^ base.I32_rotl(ae, u) ^ base.I32_rotl(ae, v) + (ae&(ad^ac) ^ ad&ac) + ee
			aV = ab + ee
			ef = aS + dZ + (aV&(aT^aU) ^ aT) + (base.I32_rotl(aV, q) ^ base.I32_rotl(aV, r) ^ base.I32_rotl(aV, s)) - 1841331548
			ag = base.I32_rotl(af, t) ^ base.I32_rotl(af, u) ^ base.I32_rotl(af, v) + (af&(ae^ad) ^ ae&ad) + ef
			aW = ac + ef
			eg = aT + d0 + (aW&(aU^aV) ^ aU) + (base.I32_rotl(aW, q) ^ base.I32_rotl(aW, r) ^ base.I32_rotl(aW, s)) - 1424204075
			ah = base.I32_rotl(ag, t) ^ base.I32_rotl(ag, u) ^ base.I32_rotl(ag, v) + (ag&(af^ae) ^ af&ae) + eg
			aX = ad + eg
			eh = aU + d1 + (aX&(aW^aV) ^ aV) + (base.I32_rotl(aX, q) ^ base.I32_rotl(aX, r) ^ base.I32_rotl(aX, s)) - 670586216
			ai = base.I32_rotl(ah, t) ^ base.I32_rotl(ah, u) ^ base.I32_rotl(ah, v) + (ah&(af^ag) ^ af&ag) + eh
			aY = ae + eh
			ei = aV + d2 + (aY&(aX^aW) ^ aW) + (base.I32_rotl(aY, q) ^ base.I32_rotl(aY, r) ^ base.I32_rotl(aY, s)) + 310598401
			aj = base.I32_rotl(ai, t) ^ base.I32_rotl(ai, u) ^ base.I32_rotl(ai, v) + (ai&(ag^ah) ^ ag&ah) + ei
			aZ = af + ei
			ej = aW + d3 + (aZ&(aY^aX) ^ aX) + (base.I32_rotl(aZ, q) ^ base.I32_rotl(aZ, r) ^ base.I32_rotl(aZ, s)) + 607225278
			ak = base.I32_rotl(aj, t) ^ base.I32_rotl(aj, u) ^ base.I32_rotl(aj, v) + (aj&(ai^ah) ^ ai&ah) + ej
			a0 = ag + ej
			ek = aX + d4 + (a0&(aY^aZ) ^ aY) + (base.I32_rotl(a0, q) ^ base.I32_rotl(a0, r) ^ base.I32_rotl(a0, s)) + 1426881987
			al = base.I32_rotl(ak, t) ^ base.I32_rotl(ak, u) ^ base.I32_rotl(ak, v) + (ak&(ai^aj) ^ ai&aj) + ek
			a1 = ek + ah
			el = aY + d5 + (a1&(a0^aZ) ^ aZ) + (base.I32_rotl(a1, q) ^ base.I32_rotl(a1, r) ^ base.I32_rotl(a1, s)) + 1925078388
			am = base.I32_rotl(al, t) ^ base.I32_rotl(al, u) ^ base.I32_rotl(al, v) + (al&(ak^aj) ^ ak&aj) + el
			a2 = el + ai
			em = aZ + d6 + (a2&(a0^a1) ^ a0) + (base.I32_rotl(a2, q) ^ base.I32_rotl(a2, r) ^ base.I32_rotl(a2, s)) - 2132889090
			bD = base.I32_rotl(am, t) ^ base.I32_rotl(am, u) ^ base.I32_rotl(am, v) + (am&(ak^al) ^ ak&al) + em
			bM = em + aj
			en = a0 + d7 + (bM&(a1^a2) ^ a1) + (base.I32_rotl(bM, q) ^ base.I32_rotl(bM, r) ^ base.I32_rotl(bM, s)) - 1680079193
			b1 = base.I32_rotl(bD, t) ^ base.I32_rotl(bD, u) ^ base.I32_rotl(bD, v) + (bD&(am^al) ^ am&al) + en
			b2 = ak + en
			eo = a1 + d8 + (b2&(bM^a2) ^ a2) + (base.I32_rotl(b2, q) ^ base.I32_rotl(b2, r) ^ base.I32_rotl(b2, s)) - 1046744716
			R = base.I32_rotl(b1, t) ^ base.I32_rotl(b1, u) ^ base.I32_rotl(b1, v) + (b1&(bD^am) ^ bD&am) + eo
			b9 = bD
			ep = am
			ca = bM
			bN = b1
			an = eo + al
			S = 23644816
			b3 = b2
			eq = a2
			j = l
			for {
				cC = 9
				n = 2
				gD = *(*int32)(unsafe.Add(a, uint32(b+(j+cC)&cC<<(uint(n)%32))))
				er = 1
				es = b + (j+er)&cC<<(uint(n)%32)
				cb = *(*int32)(unsafe.Add(a, uint32(es)))
				h = 10
				gE = *(*int32)(unsafe.Add(a, uint32(b+(j+h)&h<<(uint(n)%32))))
				cD = 8
				et = j & cD
				F = b + et<<(uint(n)%32)
				cE = *(*int32)(unsafe.Add(a, uint32(F)+8))
				a3 = 25
				K = 14
				ao = 3
				T = 15
				cc = *(*int32)(unsafe.Add(a, uint32(b+(j-er)&T<<(uint(n)%32))))
				L = 13
				eu = cb + gE + (base.I32_rotl(cE, a3) ^ base.I32_rotl(cE, K) ^ int32(uint32(cE)>>(uint(ao)%32))) + (base.I32_rotl(cc, T) ^ base.I32_rotl(cc, L) ^ int32(uint32(cc)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(es))) = eu
				ev = b + (j+n)&h<<(uint(n)%32)
				gF = *(*int32)(unsafe.Add(a, uint32(ev)))
				cF = 11
				gG = *(*int32)(unsafe.Add(a, uint32(b+(j+cF)&cF<<(uint(n)%32))))
				gH = *(*int32)(unsafe.Add(a, uint32(F)))
				cd = *(*int32)(unsafe.Add(a, uint32(b+(j+K)&K<<(uint(n)%32))))
				bO = gH + (gD + (base.I32_rotl(cb, a3) ^ base.I32_rotl(cb, K) ^ int32(uint32(cb)>>(uint(ao)%32)))) + (base.I32_rotl(cd, T) ^ base.I32_rotl(cd, L) ^ int32(uint32(cd)>>(uint(h)%32)))
				cG = *(*int32)(unsafe.Add(a, uint32(F)+12))
				ew = gF + (gG + (base.I32_rotl(bO, T) ^ base.I32_rotl(bO, L) ^ int32(uint32(bO)>>(uint(h)%32)))) + (base.I32_rotl(cG, a3) ^ base.I32_rotl(cG, K) ^ int32(uint32(cG)>>(uint(ao)%32)))
				*(*int32)(unsafe.Add(a, uint32(ev))) = ew
				ex = b + (j+ao)&cF<<(uint(n)%32)
				gI = *(*int32)(unsafe.Add(a, uint32(ex)))
				cH = 12
				gJ = *(*int32)(unsafe.Add(a, uint32(b+(j+cH)&cH<<(uint(n)%32))))
				cI = *(*int32)(unsafe.Add(a, uint32(F)+16))
				cJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
				ey = gI + (gJ + (base.I32_rotl(cI, a3) ^ base.I32_rotl(cI, K) ^ int32(uint32(cI)>>(uint(ao)%32)))) + (base.I32_rotl(cJ, T) ^ base.I32_rotl(cJ, L) ^ int32(uint32(cJ)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(ex))) = ey
				*(*int32)(unsafe.Add(a, uint32(F))) = bO
				ez = b + (j+4)&cH<<(uint(n)%32)
				gK = *(*int32)(unsafe.Add(a, uint32(ez)))
				gL = *(*int32)(unsafe.Add(a, uint32(b+(j+L)&L<<(uint(n)%32))))
				cK = *(*int32)(unsafe.Add(a, uint32(F)+20))
				cL = *(*int32)(unsafe.Add(a, uint32(F)+8))
				eA = gK + (gL + (base.I32_rotl(cK, a3) ^ base.I32_rotl(cK, K) ^ int32(uint32(cK)>>(uint(ao)%32)))) + (base.I32_rotl(cL, T) ^ base.I32_rotl(cL, L) ^ int32(uint32(cL)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(ez))) = eA
				eB = b + (j+5)&L<<(uint(n)%32)
				gM = *(*int32)(unsafe.Add(a, uint32(eB)))
				cM = *(*int32)(unsafe.Add(a, uint32(F)+24))
				cN = *(*int32)(unsafe.Add(a, uint32(F)+12))
				eC = cd + gM + (base.I32_rotl(cM, a3) ^ base.I32_rotl(cM, K) ^ int32(uint32(cM)>>(uint(ao)%32))) + (base.I32_rotl(cN, T) ^ base.I32_rotl(cN, L) ^ int32(uint32(cN)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(eB))) = eC
				eD = b + (j+6)&K<<(uint(n)%32)
				gN = *(*int32)(unsafe.Add(a, uint32(eD)))
				cO = *(*int32)(unsafe.Add(a, uint32(F)+28))
				cP = *(*int32)(unsafe.Add(a, uint32(F)+16))
				eE = cc + gN + (base.I32_rotl(cO, a3) ^ base.I32_rotl(cO, K) ^ int32(uint32(cO)>>(uint(ao)%32))) + (base.I32_rotl(cP, T) ^ base.I32_rotl(cP, L) ^ int32(uint32(cP)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(eD))) = eE
				ap = 7
				eF = b + (j+ap)&T<<(uint(n)%32)
				gO = *(*int32)(unsafe.Add(a, uint32(eF)))
				cQ = *(*int32)(unsafe.Add(a, uint32(b+(et^cD)<<(uint(n)%32))))
				cR = *(*int32)(unsafe.Add(a, uint32(F)+20))
				eG = gO + bO + (base.I32_rotl(cQ, a3) ^ base.I32_rotl(cQ, K) ^ int32(uint32(cQ)>>(uint(ao)%32))) + (base.I32_rotl(cR, T) ^ base.I32_rotl(cR, L) ^ int32(uint32(cR)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(eF))) = eG
				gP = *(*int32)(unsafe.Add(a, uint32(S - -64)))
				a4 = 26
				a5 = 21
				eH = gP + (eq + (base.I32_rotl(an, a4) ^ base.I32_rotl(an, a5) ^ base.I32_rotl(an, ap)) + ((ca^b3)&an ^ ca)) + bO
				a6 = 30
				a7 = 19
				aq = eH + (base.I32_rotl(R, a6) ^ base.I32_rotl(R, a7) ^ base.I32_rotl(R, h) + (R&(b9^bN) ^ b9&bN))
				gQ = *(*int32)(unsafe.Add(a, uint32(S+68)))
				a8 = ep + eH
				eI = gQ + ca + (a8&(an^b3) ^ b3) + (base.I32_rotl(a8, a4) ^ base.I32_rotl(a8, a5) ^ base.I32_rotl(a8, ap)) + eu
				ar = base.I32_rotl(aq, a6) ^ base.I32_rotl(aq, a7) ^ base.I32_rotl(aq, h) + (aq&(R^bN) ^ R&bN) + eI
				gR = *(*int32)(unsafe.Add(a, uint32(S+72)))
				a9 = b9 + eI
				eJ = gR + b3 + ew + (a9&(a8^an) ^ an) + (base.I32_rotl(a9, a4) ^ base.I32_rotl(a9, a5) ^ base.I32_rotl(a9, ap))
				as = base.I32_rotl(ar, a6) ^ base.I32_rotl(ar, a7) ^ base.I32_rotl(ar, h) + (ar&(aq^R) ^ aq&R) + eJ
				gS = *(*int32)(unsafe.Add(a, uint32(S+76)))
				ba = bN + eJ
				eK = gS + an + ey + (ba&(a9^a8) ^ a8) + (base.I32_rotl(ba, a4) ^ base.I32_rotl(ba, a5) ^ base.I32_rotl(ba, ap))
				at = base.I32_rotl(as, a6) ^ base.I32_rotl(as, a7) ^ base.I32_rotl(as, h) + (as&(aq^ar) ^ aq&ar) + eK
				gT = *(*int32)(unsafe.Add(a, uint32(S+80)))
				bb = R + eK
				eL = gT + a8 + eA + (bb&(a9^ba) ^ a9) + (base.I32_rotl(bb, a4) ^ base.I32_rotl(bb, a5) ^ base.I32_rotl(bb, ap))
				U = base.I32_rotl(at, a6) ^ base.I32_rotl(at, a7) ^ base.I32_rotl(at, h) + (at&(ar^as) ^ ar&as) + eL
				gU = *(*int32)(unsafe.Add(a, uint32(S+84)))
				au = aq + eL
				eM = gU + a9 + eC + (au&(bb^ba) ^ ba) + (base.I32_rotl(au, a4) ^ base.I32_rotl(au, a5) ^ base.I32_rotl(au, ap))
				bc = base.I32_rotl(U, a6) ^ base.I32_rotl(U, a7) ^ base.I32_rotl(U, h) + (U&(at^as) ^ at&as) + eM
				gV = *(*int32)(unsafe.Add(a, uint32(S+88)))
				bE = eM + ar
				eN = gV + ba + eE + (bE&(bb^au) ^ bb) + (base.I32_rotl(bE, a4) ^ base.I32_rotl(bE, a5) ^ base.I32_rotl(bE, ap))
				bP = base.I32_rotl(bc, a6) ^ base.I32_rotl(bc, a7) ^ base.I32_rotl(bc, h) + (bc&(U^at) ^ U&at) + eN
				gW = *(*int32)(unsafe.Add(a, uint32(S+92)))
				bQ = eN + as
				eO = gW + bb + eG + (bQ&(bE^au) ^ au) + (base.I32_rotl(bQ, a4) ^ base.I32_rotl(bQ, a5) ^ base.I32_rotl(bQ, ap))
				eP = base.I32_rotl(bP, a6) ^ base.I32_rotl(bP, a7) ^ base.I32_rotl(bP, h) + (bP&(bc^U) ^ bc&U) + eO
				eQ = eO + at
				if uint32(j) < 56 {
					R = eP
					b9 = bc
					ep = U
					ca = bE
					bN = bP
					an = eQ
					S = S + 32
					b3 = bQ
					eq = au
					j = j + cD
					continue
				}
				break
				break
			}
			eR = au + cm
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = eR
			eS = bE + bZ
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = eS
			eT = bQ + bL
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eT
			eU = eQ + Q
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = eU
			eV = U + cn
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = eV
			eW = bc + b0
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eW
			eX = bP + bC
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eX
			eY = eP + J
			*(*int32)(unsafe.Add(a, uint32(l1))) = eY
			eZ = dS - 1
			if eZ != 0 {
				f = f - -64
				dS = eZ
				J = eY
				Q = eU
				bC = eX
				bL = eT
				bZ = eS
				b0 = eW
				cm = eR
				cn = eV
				continue
			}
			break
			break
		}
		cS = 0
	}
	e0 = 56 - cS
	if e0 != 0 {
		base.MemoryFill(m, bK+cS, int32(0), e0)
	} else {
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e1 = 16
	e2 = -16711936
	ce = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32((cT^base.I32_rotr(cT, e1))&e2)>>(uint(ce)%32)) ^ base.I32_rotr(cT, ce)
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = int32(uint32((cU^base.I32_rotr(cU, e1))&e2)>>(uint(ce)%32)) ^ base.I32_rotr(cU, ce)
	gX = m.G0
	c = gX + -64
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = bK
	e3 = 1
	N = g5
	V = g1
	bF = g4
	bR = g0
	b4 = gZ
	b5 = g3
	cV = gY
	cW = g2
	for {
		o = 16
		cX = *(*int32)(unsafe.Add(a, uint32(g)))
		G = -16711936
		e = 8
		e4 = int32(uint32((cX^base.I32_rotr(cX, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(cX, e)
		*(*int32)(unsafe.Add(a, uint32(c))) = e4
		g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
		g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
		g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
		cY = 24
		g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
		e5 = g6 | (g7<<(uint(o)%32) | g8<<(uint(cY)%32) | g9<<(uint(e)%32))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e5
		ha = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
		hb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
		hc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
		hd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
		e6 = ha | (hb<<(uint(o)%32) | hc<<(uint(cY)%32) | hd<<(uint(e)%32))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e6
		he = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
		hf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
		hg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
		hh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
		e7 = he | (hf<<(uint(o)%32) | hg<<(uint(cY)%32) | hh<<(uint(e)%32))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e7
		cZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
		e8 = int32(uint32((cZ^base.I32_rotr(cZ, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(cZ, e)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e8
		c0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
		e9 = int32(uint32((c0^base.I32_rotr(c0, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c0, e)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = e9
		c1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
		fa = int32(uint32((c1^base.I32_rotr(c1, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c1, e)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = fa
		c2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
		fb = int32(uint32((c2^base.I32_rotr(c2, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c2, e)
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = fb
		c3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
		fc = int32(uint32((c3^base.I32_rotr(c3, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c3, e)
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = fc
		c4 = *(*int32)(unsafe.Add(a, uint32(g)+36))
		fd = int32(uint32((c4^base.I32_rotr(c4, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c4, e)
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = fd
		c5 = *(*int32)(unsafe.Add(a, uint32(g)+40))
		fe = int32(uint32((c5^base.I32_rotr(c5, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c5, e)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = fe
		c6 = *(*int32)(unsafe.Add(a, uint32(g)+44))
		ff = int32(uint32((c6^base.I32_rotr(c6, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c6, e)
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = ff
		c7 = *(*int32)(unsafe.Add(a, uint32(g)+48))
		fg = int32(uint32((c7^base.I32_rotr(c7, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c7, e)
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = fg
		c8 = *(*int32)(unsafe.Add(a, uint32(g)+52))
		fh = int32(uint32((c8^base.I32_rotr(c8, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c8, e)
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = fh
		c9 = *(*int32)(unsafe.Add(a, uint32(g)+56))
		fi = int32(uint32((c9^base.I32_rotr(c9, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c9, e)
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = fi
		da = *(*int32)(unsafe.Add(a, uint32(g)+60))
		fj = int32(uint32((da^base.I32_rotr(da, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(da, e)
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = fj
		w = 26
		x = 21
		y = 7
		fk = base.I32_rotl(V, w) ^ base.I32_rotl(V, x) ^ base.I32_rotl(V, y) + cV + ((bR^b4)&V ^ b4) + e4 + 1116352408
		z = 30
		A = 19
		B = 10
		av = fk + ((bF^b5)&N ^ bF&b5 + (base.I32_rotl(N, z) ^ base.I32_rotl(N, A) ^ base.I32_rotl(N, B)))
		bd = fk + cW
		fl = b4 + (bd&(V^bR) ^ bR) + (base.I32_rotl(bd, w) ^ base.I32_rotl(bd, x) ^ base.I32_rotl(bd, y)) + e5 + 1899447441
		aw = base.I32_rotl(av, z) ^ base.I32_rotl(av, A) ^ base.I32_rotl(av, B) + (av&(N^bF) ^ N&bF) + fl
		be = fl + b5
		fm = e6 + bR + (be&(bd^V) ^ V) + (base.I32_rotl(be, w) ^ base.I32_rotl(be, x) ^ base.I32_rotl(be, y)) - 1245643825
		ax = base.I32_rotl(aw, z) ^ base.I32_rotl(aw, A) ^ base.I32_rotl(aw, B) + (aw&(av^N) ^ av&N) + fm
		bf = fm + bF
		fn = e7 + V + (bf&(bd^be) ^ bd) + (base.I32_rotl(bf, w) ^ base.I32_rotl(bf, x) ^ base.I32_rotl(bf, y)) - 373957723
		ay = base.I32_rotl(ax, z) ^ base.I32_rotl(ax, A) ^ base.I32_rotl(ax, B) + (ax&(av^aw) ^ av&aw) + fn
		bg = N + fn
		fo = bd + e8 + (bg&(be^bf) ^ be) + (base.I32_rotl(bg, w) ^ base.I32_rotl(bg, x) ^ base.I32_rotl(bg, y)) + 961987163
		az = base.I32_rotl(ay, z) ^ base.I32_rotl(ay, A) ^ base.I32_rotl(ay, B) + (ay&(aw^ax) ^ aw&ax) + fo
		bh = av + fo
		fp = be + e9 + (bh&(bg^bf) ^ bf) + (base.I32_rotl(bh, w) ^ base.I32_rotl(bh, x) ^ base.I32_rotl(bh, y)) + 1508970993
		aA = base.I32_rotl(az, z) ^ base.I32_rotl(az, A) ^ base.I32_rotl(az, B) + (az&(ay^ax) ^ ay&ax) + fp
		bi = aw + fp
		fq = bf + fa + (bi&(bg^bh) ^ bg) + (base.I32_rotl(bi, w) ^ base.I32_rotl(bi, x) ^ base.I32_rotl(bi, y)) - 1841331548
		aB = base.I32_rotl(aA, z) ^ base.I32_rotl(aA, A) ^ base.I32_rotl(aA, B) + (aA&(az^ay) ^ az&ay) + fq
		bj = ax + fq
		fr = bg + fb + (bj&(bh^bi) ^ bh) + (base.I32_rotl(bj, w) ^ base.I32_rotl(bj, x) ^ base.I32_rotl(bj, y)) - 1424204075
		aC = base.I32_rotl(aB, z) ^ base.I32_rotl(aB, A) ^ base.I32_rotl(aB, B) + (aB&(aA^az) ^ aA&az) + fr
		bk = ay + fr
		fs = bh + fc + (bk&(bj^bi) ^ bi) + (base.I32_rotl(bk, w) ^ base.I32_rotl(bk, x) ^ base.I32_rotl(bk, y)) - 670586216
		aD = base.I32_rotl(aC, z) ^ base.I32_rotl(aC, A) ^ base.I32_rotl(aC, B) + (aC&(aA^aB) ^ aA&aB) + fs
		bl = az + fs
		ft = bi + fd + (bl&(bk^bj) ^ bj) + (base.I32_rotl(bl, w) ^ base.I32_rotl(bl, x) ^ base.I32_rotl(bl, y)) + 310598401
		aE = base.I32_rotl(aD, z) ^ base.I32_rotl(aD, A) ^ base.I32_rotl(aD, B) + (aD&(aB^aC) ^ aB&aC) + ft
		bm = aA + ft
		fu = bj + fe + (bm&(bl^bk) ^ bk) + (base.I32_rotl(bm, w) ^ base.I32_rotl(bm, x) ^ base.I32_rotl(bm, y)) + 607225278
		aF = base.I32_rotl(aE, z) ^ base.I32_rotl(aE, A) ^ base.I32_rotl(aE, B) + (aE&(aD^aC) ^ aD&aC) + fu
		bn = aB + fu
		fv = bk + ff + (bn&(bl^bm) ^ bl) + (base.I32_rotl(bn, w) ^ base.I32_rotl(bn, x) ^ base.I32_rotl(bn, y)) + 1426881987
		aG = base.I32_rotl(aF, z) ^ base.I32_rotl(aF, A) ^ base.I32_rotl(aF, B) + (aF&(aD^aE) ^ aD&aE) + fv
		bo = fv + aC
		fw = bl + fg + (bo&(bn^bm) ^ bm) + (base.I32_rotl(bo, w) ^ base.I32_rotl(bo, x) ^ base.I32_rotl(bo, y)) + 1925078388
		aH = base.I32_rotl(aG, z) ^ base.I32_rotl(aG, A) ^ base.I32_rotl(aG, B) + (aG&(aF^aE) ^ aF&aE) + fw
		bp = fw + aD
		fx = bm + fh + (bp&(bn^bo) ^ bn) + (base.I32_rotl(bp, w) ^ base.I32_rotl(bp, x) ^ base.I32_rotl(bp, y)) - 2132889090
		bG = base.I32_rotl(aH, z) ^ base.I32_rotl(aH, A) ^ base.I32_rotl(aH, B) + (aH&(aF^aG) ^ aF&aG) + fx
		bS = fx + aE
		fy = bn + fi + (bS&(bo^bp) ^ bo) + (base.I32_rotl(bS, w) ^ base.I32_rotl(bS, x) ^ base.I32_rotl(bS, y)) - 1680079193
		b6 = base.I32_rotl(bG, z) ^ base.I32_rotl(bG, A) ^ base.I32_rotl(bG, B) + (bG&(aH^aG) ^ aH&aG) + fy
		b7 = aF + fy
		fz = bo + fj + (b7&(bS^bp) ^ bp) + (base.I32_rotl(b7, w) ^ base.I32_rotl(b7, x) ^ base.I32_rotl(b7, y)) - 1046744716
		W = base.I32_rotl(b6, z) ^ base.I32_rotl(b6, A) ^ base.I32_rotl(b6, B) + (b6&(bG^aH) ^ bG&aH) + fz
		cf = bG
		fA = aH
		cg = bS
		bT = b6
		aI = fz + aG
		X = 23644816
		b8 = b7
		fB = bp
		k = o
		for {
			db = 9
			p = 2
			hi = *(*int32)(unsafe.Add(a, uint32(c+(k+db)&db<<(uint(p)%32))))
			fC = 1
			fD = c + (k+fC)&db<<(uint(p)%32)
			ch = *(*int32)(unsafe.Add(a, uint32(fD)))
			i = 10
			hj = *(*int32)(unsafe.Add(a, uint32(c+(k+i)&i<<(uint(p)%32))))
			dc = 8
			fE = k & dc
			H = c + fE<<(uint(p)%32)
			dd = *(*int32)(unsafe.Add(a, uint32(H)+8))
			bq = 25
			O = 14
			aJ = 3
			Y = 15
			ci = *(*int32)(unsafe.Add(a, uint32(c+(k-fC)&Y<<(uint(p)%32))))
			P = 13
			fF = ch + hj + (base.I32_rotl(dd, bq) ^ base.I32_rotl(dd, O) ^ int32(uint32(dd)>>(uint(aJ)%32))) + (base.I32_rotl(ci, Y) ^ base.I32_rotl(ci, P) ^ int32(uint32(ci)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fD))) = fF
			fG = c + (k+p)&i<<(uint(p)%32)
			hk = *(*int32)(unsafe.Add(a, uint32(fG)))
			de = 11
			hl = *(*int32)(unsafe.Add(a, uint32(c+(k+de)&de<<(uint(p)%32))))
			hm = *(*int32)(unsafe.Add(a, uint32(H)))
			cj = *(*int32)(unsafe.Add(a, uint32(c+(k+O)&O<<(uint(p)%32))))
			bU = hm + (hi + (base.I32_rotl(ch, bq) ^ base.I32_rotl(ch, O) ^ int32(uint32(ch)>>(uint(aJ)%32)))) + (base.I32_rotl(cj, Y) ^ base.I32_rotl(cj, P) ^ int32(uint32(cj)>>(uint(i)%32)))
			df = *(*int32)(unsafe.Add(a, uint32(H)+12))
			fH = hk + (hl + (base.I32_rotl(bU, Y) ^ base.I32_rotl(bU, P) ^ int32(uint32(bU)>>(uint(i)%32)))) + (base.I32_rotl(df, bq) ^ base.I32_rotl(df, O) ^ int32(uint32(df)>>(uint(aJ)%32)))
			*(*int32)(unsafe.Add(a, uint32(fG))) = fH
			fI = c + (k+aJ)&de<<(uint(p)%32)
			hn = *(*int32)(unsafe.Add(a, uint32(fI)))
			dg = 12
			ho = *(*int32)(unsafe.Add(a, uint32(c+(k+dg)&dg<<(uint(p)%32))))
			dh = *(*int32)(unsafe.Add(a, uint32(H)+16))
			di = *(*int32)(unsafe.Add(a, uint32(H)+4))
			fJ = hn + (ho + (base.I32_rotl(dh, bq) ^ base.I32_rotl(dh, O) ^ int32(uint32(dh)>>(uint(aJ)%32)))) + (base.I32_rotl(di, Y) ^ base.I32_rotl(di, P) ^ int32(uint32(di)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
			*(*int32)(unsafe.Add(a, uint32(H))) = bU
			fK = c + (k+4)&dg<<(uint(p)%32)
			hp = *(*int32)(unsafe.Add(a, uint32(fK)))
			hq = *(*int32)(unsafe.Add(a, uint32(c+(k+P)&P<<(uint(p)%32))))
			dj = *(*int32)(unsafe.Add(a, uint32(H)+20))
			dk = *(*int32)(unsafe.Add(a, uint32(H)+8))
			fL = hp + (hq + (base.I32_rotl(dj, bq) ^ base.I32_rotl(dj, O) ^ int32(uint32(dj)>>(uint(aJ)%32)))) + (base.I32_rotl(dk, Y) ^ base.I32_rotl(dk, P) ^ int32(uint32(dk)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fK))) = fL
			fM = c + (k+5)&P<<(uint(p)%32)
			hr = *(*int32)(unsafe.Add(a, uint32(fM)))
			dl = *(*int32)(unsafe.Add(a, uint32(H)+24))
			dm = *(*int32)(unsafe.Add(a, uint32(H)+12))
			fN = cj + hr + (base.I32_rotl(dl, bq) ^ base.I32_rotl(dl, O) ^ int32(uint32(dl)>>(uint(aJ)%32))) + (base.I32_rotl(dm, Y) ^ base.I32_rotl(dm, P) ^ int32(uint32(dm)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fM))) = fN
			fO = c + (k+6)&O<<(uint(p)%32)
			hs = *(*int32)(unsafe.Add(a, uint32(fO)))
			dn = *(*int32)(unsafe.Add(a, uint32(H)+28))
			do = *(*int32)(unsafe.Add(a, uint32(H)+16))
			fP = ci + hs + (base.I32_rotl(dn, bq) ^ base.I32_rotl(dn, O) ^ int32(uint32(dn)>>(uint(aJ)%32))) + (base.I32_rotl(do, Y) ^ base.I32_rotl(do, P) ^ int32(uint32(do)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fO))) = fP
			aK = 7
			fQ = c + (k+aK)&Y<<(uint(p)%32)
			ht = *(*int32)(unsafe.Add(a, uint32(fQ)))
			dp = *(*int32)(unsafe.Add(a, uint32(c+(fE^dc)<<(uint(p)%32))))
			dq = *(*int32)(unsafe.Add(a, uint32(H)+20))
			fR = ht + bU + (base.I32_rotl(dp, bq) ^ base.I32_rotl(dp, O) ^ int32(uint32(dp)>>(uint(aJ)%32))) + (base.I32_rotl(dq, Y) ^ base.I32_rotl(dq, P) ^ int32(uint32(dq)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
			hu = *(*int32)(unsafe.Add(a, uint32(X - -64)))
			br = 26
			bs = 21
			fS = hu + (fB + (base.I32_rotl(aI, br) ^ base.I32_rotl(aI, bs) ^ base.I32_rotl(aI, aK)) + ((cg^b8)&aI ^ cg)) + bU
			bt = 30
			bu = 19
			aL = fS + (base.I32_rotl(W, bt) ^ base.I32_rotl(W, bu) ^ base.I32_rotl(W, i) + (W&(cf^bT) ^ cf&bT))
			hv = *(*int32)(unsafe.Add(a, uint32(X+68)))
			bv = fA + fS
			fT = hv + cg + (bv&(aI^b8) ^ b8) + (base.I32_rotl(bv, br) ^ base.I32_rotl(bv, bs) ^ base.I32_rotl(bv, aK)) + fF
			aM = base.I32_rotl(aL, bt) ^ base.I32_rotl(aL, bu) ^ base.I32_rotl(aL, i) + (aL&(W^bT) ^ W&bT) + fT
			hw = *(*int32)(unsafe.Add(a, uint32(X+72)))
			bw = cf + fT
			fU = hw + b8 + fH + (bw&(bv^aI) ^ aI) + (base.I32_rotl(bw, br) ^ base.I32_rotl(bw, bs) ^ base.I32_rotl(bw, aK))
			aN = base.I32_rotl(aM, bt) ^ base.I32_rotl(aM, bu) ^ base.I32_rotl(aM, i) + (aM&(aL^W) ^ aL&W) + fU
			hx = *(*int32)(unsafe.Add(a, uint32(X+76)))
			bx = bT + fU
			fV = hx + aI + fJ + (bx&(bw^bv) ^ bv) + (base.I32_rotl(bx, br) ^ base.I32_rotl(bx, bs) ^ base.I32_rotl(bx, aK))
			aO = base.I32_rotl(aN, bt) ^ base.I32_rotl(aN, bu) ^ base.I32_rotl(aN, i) + (aN&(aL^aM) ^ aL&aM) + fV
			hy = *(*int32)(unsafe.Add(a, uint32(X+80)))
			by = W + fV
			fW = hy + bv + fL + (by&(bw^bx) ^ bw) + (base.I32_rotl(by, br) ^ base.I32_rotl(by, bs) ^ base.I32_rotl(by, aK))
			Z = base.I32_rotl(aO, bt) ^ base.I32_rotl(aO, bu) ^ base.I32_rotl(aO, i) + (aO&(aM^aN) ^ aM&aN) + fW
			hz = *(*int32)(unsafe.Add(a, uint32(X+84)))
			aP = aL + fW
			fX = hz + bw + fN + (aP&(by^bx) ^ bx) + (base.I32_rotl(aP, br) ^ base.I32_rotl(aP, bs) ^ base.I32_rotl(aP, aK))
			bz = base.I32_rotl(Z, bt) ^ base.I32_rotl(Z, bu) ^ base.I32_rotl(Z, i) + (Z&(aO^aN) ^ aO&aN) + fX
			hA = *(*int32)(unsafe.Add(a, uint32(X+88)))
			bH = fX + aM
			fY = hA + bx + fP + (bH&(by^aP) ^ by) + (base.I32_rotl(bH, br) ^ base.I32_rotl(bH, bs) ^ base.I32_rotl(bH, aK))
			bV = base.I32_rotl(bz, bt) ^ base.I32_rotl(bz, bu) ^ base.I32_rotl(bz, i) + (bz&(Z^aO) ^ Z&aO) + fY
			hB = *(*int32)(unsafe.Add(a, uint32(X+92)))
			bW = fY + aN
			fZ = hB + by + fR + (bW&(bH^aP) ^ aP) + (base.I32_rotl(bW, br) ^ base.I32_rotl(bW, bs) ^ base.I32_rotl(bW, aK))
			f0 = base.I32_rotl(bV, bt) ^ base.I32_rotl(bV, bu) ^ base.I32_rotl(bV, i) + (bV&(bz^Z) ^ bz&Z) + fZ
			f1 = fZ + aO
			if uint32(k) < 56 {
				W = f0
				cf = bz
				fA = Z
				cg = bH
				bT = bV
				aI = f1
				X = X + 32
				b8 = bW
				fB = aP
				k = k + dc
				continue
			}
			break
			break
		}
		f2 = aP + cV
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = f2
		f3 = bH + b4
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f3
		f4 = bW + bR
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f4
		f5 = f1 + V
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f5
		f6 = Z + cW
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f6
		f7 = bz + b5
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f7
		f8 = bV + bF
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f8
		f9 = f0 + N
		*(*int32)(unsafe.Add(a, uint32(l1))) = f9
		ga = e3 - 1
		if ga != 0 {
			g = g - -64
			e3 = ga
			N = f9
			V = f5
			bF = f8
			bR = f4
			b4 = f3
			b5 = f7
			cV = f2
			cW = f6
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	Fn15911(m, bK, 64)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		return 0
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	switch dr - 24 {
	case 0:
		dH = *(*int32)(unsafe.Add(a, uint32(l1)))
		bX = 16
		bY = -16711936
		I = 8
		*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((dH^base.I32_rotr(dH, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dH, I)
		dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((dI^base.I32_rotr(dI, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dI, I)
		dJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((dJ^base.I32_rotr(dJ, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dJ, I)
		dK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((dK^base.I32_rotr(dK, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dK, I)
		dL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((dL^base.I32_rotr(dL, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dL, I)
		dM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((dM^base.I32_rotr(dM, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dM, I)
		return 1
	default:
		if 32 < uint32(dr) {
			dQ = 0
		} else {
			if uint32(dr) < 4 {
				dQ = 1
			} else {
				dN = l0
				dO = l1
				gb = 0
				for {
					dP = *(*int32)(unsafe.Add(a, uint32(dO)))
					gc = 8
					*(*int32)(unsafe.Add(a, uint32(dN))) = int32(uint32((dP^base.I32_rotr(dP, int32(16)))&-16711936)>>(uint(gc)%32)) ^ base.I32_rotr(dP, gc)
					gd = 1
					ge = 4
					gf = gb + gd
					hD = *(*int32)(unsafe.Add(a, uint32(l1)+108))
					if uint32(gf) < uint32(int32(uint32(hD)>>2)) {
						dN = dN + ge
						dO = dO + ge
						gb = gf
						continue
					}
					break
					break
				}
				dQ = gd
			}
		}
		return dQ
	case 4:
		dA = *(*int32)(unsafe.Add(a, uint32(l1)))
		bI = 16
		bJ = -16711936
		D = 8
		*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((dA^base.I32_rotr(dA, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dA, D)
		dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((dB^base.I32_rotr(dB, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dB, D)
		dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((dC^base.I32_rotr(dC, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dC, D)
		dD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((dD^base.I32_rotr(dD, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dD, D)
		dE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((dE^base.I32_rotr(dE, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dE, D)
		dF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((dF^base.I32_rotr(dF, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dF, D)
		dG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((dG^base.I32_rotr(dG, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dG, D)
		return 1
	case 8:
		ds = *(*int32)(unsafe.Add(a, uint32(l1)))
		bA = 16
		bB = -16711936
		C = 8
		*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((ds^base.I32_rotr(ds, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(ds, C)
		dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((dt^base.I32_rotr(dt, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dt, C)
		du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((du^base.I32_rotr(du, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(du, C)
		dv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((dv^base.I32_rotr(dv, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dv, C)
		dw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((dw^base.I32_rotr(dw, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dw, C)
		dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((dx^base.I32_rotr(dx, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dx, C)
		dy = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((dy^base.I32_rotr(dy, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dy, C)
		dz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = int32(uint32((dz^base.I32_rotr(dz, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dz, C)
		return 1
	}
}
func Fn19112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, ab, x, I, J, g, j, b, k, l, n, o, p, q, r, ac int32
	var ad, K, L, ae, B, af, N, O, ag, C, P, Q, ah, D, A, ai int32
	var aj, ak, s, t, u, v, d, e, f, i, R, S, al, am, T, an int32
	var ao, ap, E, aq, w, ar, as, F, at, U, au, V, av, y, aw, ax int32
	var G, ay, az, W, X, Y, aA, z, aB, aC, H, aD, aE, Z, aa, c int32
	h = 0
	ab = m.G0
	x = ab - 16
	m.G0 = x
	if l0 == h {
		c = h
		goto b
	}
	I = 1
	if l1 == 0 {
		c = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		c = I
		goto b
	}
	g = l1
	j = 0
	b = J
	k = h
	l = h
	n = h
	o = h
	p = h
	q = h
	r = h
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ac - 99 {
	case 0:
		goto m
	default:
		s = j
		t = k
		u = l
		v = n
		d = o
		e = p
		f = q
		i = r
	case 8:
		goto n
	case 16:
		goto o
	}
c:
	R = g + 20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		g = R
		j = s
		b = S
		k = t
		l = u
		n = v
		o = d
		p = e
		q = f
		r = i
		goto l
	}
	if i != 0 {
		goto p
	}
q:
	if e == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an == 5 {
		goto r
	}
	c = 0
b:
	m.G0 = x + 16
	return c
d:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8966438, A, 8611011)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b
	Fn15028(m, 57, 252, 8909657, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = 0
	goto b
s:
	if k == 0 {
		s = j
		t = g
		u = l
		v = n
		d = o
		e = p
		f = q
		i = g
		goto c
	}
	A = 142
	goto d
e:
	s = j
	t = k
	u = l
	v = n
	d = o
	e = p
	f = q
	i = r
	goto c
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch af - 97 {
	case 0:
		goto t
	default:
		s = j
		t = k
		u = l
		v = n
		d = o
		e = p
		f = q
		i = r
		goto c
	case 8:
		goto u
	}
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if K != 101 {
		goto v
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if L != 121 {
		goto w
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	B = ae
g:
	if B != 0 {
		goto e
	}
	if n == 0 {
		s = j
		t = k
		u = l
		v = g
		d = o
		e = g
		f = q
		i = r
		goto c
	}
	A = 116
	goto d
m:
	ad = Fn28015(m, 8694884, b+1)
	a = m.M
	if ad != 0 {
		goto e
	}
	if j == 0 {
		s = g
		t = k
		u = l
		v = n
		d = g
		e = p
		f = q
		i = r
		goto c
	}
	A = 105
	goto d
v:
	B = 101 - K
	goto g
w:
	B = 121 - L
	goto g
u:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if P != 122 {
		goto x
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Q != 101 {
		goto y
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	D = 0 - ah
h:
	if D == 0 {
		goto s
	}
	goto e
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if N != 108 {
		goto z
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if O != 116 {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	C = ag
i:
	if C != 0 {
		goto e
	}
	if l == 0 {
		s = j
		t = k
		u = g
		v = n
		d = o
		e = p
		f = g
		i = r
		goto c
	}
	A = 131
	goto d
z:
	C = 108 - N
	goto i
A:
	C = 116 - O
	goto i
x:
	D = 122 - P
	goto h
y:
	D = 101 - Q
	goto h
a:
	return 0
f:
	if d != 0 {
		goto B
	}
C:
	Y = 1
	if f == 0 {
		c = Y
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA != 5 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 17 <= uint32(z) {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = l0 + 264
	if z != 0 {
		goto F
	}
G:
	aa = 16 - z
	if aa != 0 {
		goto H
	}
I:
	c = Y
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(w-65) <= 4294967231 {
		goto J
	}
	U = l0 + 296
	if w != 0 {
		goto K
	}
L:
	if 63 < uint32(w) {
		goto j
	}
	V = 64 - w
	if V == 0 {
		goto j
	}
	base.MemoryFill(m, w+U, int32(0), V)
j:
	*(*uint8)(unsafe.Add(a, uint32(l0+232)+1)) = uint8(w)
	goto f
k:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8982669, 197, 8530017)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, 113, E, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = E
	goto b
p:
	al = Fn15979(m, i, x+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 63 < uint32(T-1) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+232))) = uint8(T)
	goto q
J:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8982669, 96, 8405566)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 57, 105, F, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = F
	goto b
K:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, U, au, w)
	goto L
B:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av != 5 {
		goto M
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 17 <= uint32(y) {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = l0 + 280
	if y != 0 {
		goto O
	}
P:
	X = 16 - y
	if X != 0 {
		goto Q
	}
R:
	goto C
M:
	c = 0
	goto b
N:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8982669, 216, 8530017)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 57, 111, G, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = G
	goto b
O:
	base.MemoryCopy(m, W, az, y)
	goto P
Q:
	base.MemoryFill(m, y+W, int32(0), X)
	goto R
D:
	c = 0
	goto b
E:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8982669, 231, 8530017)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 57, 112, H, H)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = H
	goto b
F:
	base.MemoryCopy(m, Z, aE, z)
	goto G
H:
	base.MemoryFill(m, Z+z, int32(0), aa)
	goto I
}
func Fn19122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, ab, x, I, J, g, j, b, k, l, n, o, p, q, r, ac int32
	var ad, K, L, ae, B, af, N, O, ag, C, P, Q, ah, D, A, ai int32
	var aj, ak, s, t, u, v, d, e, f, i, R, S, al, am, T, an int32
	var ao, ap, E, aq, w, ar, as, F, at, U, au, V, av, y, aw, ax int32
	var G, ay, az, W, X, Y, aA, z, aB, aC, H, aD, aE, Z, aa, c int32
	h = 0
	ab = m.G0
	x = ab - 16
	m.G0 = x
	if l0 == h {
		c = h
		goto b
	}
	I = 1
	if l1 == 0 {
		c = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		c = I
		goto b
	}
	g = l1
	j = 0
	b = J
	k = h
	l = h
	n = h
	o = h
	p = h
	q = h
	r = h
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ac - 99 {
	case 0:
		goto m
	default:
		s = j
		t = k
		u = l
		v = n
		d = o
		e = p
		f = q
		i = r
	case 8:
		goto n
	case 16:
		goto o
	}
c:
	R = g + 20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		g = R
		j = s
		b = S
		k = t
		l = u
		n = v
		o = d
		p = e
		q = f
		r = i
		goto l
	}
	if i != 0 {
		goto p
	}
q:
	if e == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an == 5 {
		goto r
	}
	c = 0
b:
	m.G0 = x + 16
	return c
d:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8966438, A, 8611011)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b
	Fn15028(m, 57, 252, 8909657, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = 0
	goto b
s:
	if k == 0 {
		s = j
		t = g
		u = l
		v = n
		d = o
		e = p
		f = q
		i = g
		goto c
	}
	A = 142
	goto d
e:
	s = j
	t = k
	u = l
	v = n
	d = o
	e = p
	f = q
	i = r
	goto c
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch af - 97 {
	case 0:
		goto t
	default:
		s = j
		t = k
		u = l
		v = n
		d = o
		e = p
		f = q
		i = r
		goto c
	case 8:
		goto u
	}
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if K != 101 {
		goto v
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if L != 121 {
		goto w
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	B = ae
g:
	if B != 0 {
		goto e
	}
	if n == 0 {
		s = j
		t = k
		u = l
		v = g
		d = o
		e = g
		f = q
		i = r
		goto c
	}
	A = 116
	goto d
m:
	ad = Fn28015(m, 8694884, b+1)
	a = m.M
	if ad != 0 {
		goto e
	}
	if j == 0 {
		s = g
		t = k
		u = l
		v = n
		d = g
		e = p
		f = q
		i = r
		goto c
	}
	A = 105
	goto d
v:
	B = 101 - K
	goto g
w:
	B = 121 - L
	goto g
u:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if P != 122 {
		goto x
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Q != 101 {
		goto y
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	D = 0 - ah
h:
	if D == 0 {
		goto s
	}
	goto e
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if N != 108 {
		goto z
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if O != 116 {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	C = ag
i:
	if C != 0 {
		goto e
	}
	if l == 0 {
		s = j
		t = k
		u = g
		v = n
		d = o
		e = p
		f = g
		i = r
		goto c
	}
	A = 131
	goto d
z:
	C = 108 - N
	goto i
A:
	C = 116 - O
	goto i
x:
	D = 122 - P
	goto h
y:
	D = 101 - Q
	goto h
a:
	return 0
f:
	if d != 0 {
		goto B
	}
C:
	Y = 1
	if f == 0 {
		c = Y
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA != 5 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 9 <= uint32(z) {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = l0 + 136
	if z != 0 {
		goto F
	}
G:
	aa = 8 - z
	if aa != 0 {
		goto H
	}
I:
	c = Y
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(w-33) <= 4294967263 {
		goto J
	}
	U = l0 + 152
	if w != 0 {
		goto K
	}
L:
	if 31 < uint32(w) {
		goto j
	}
	V = 32 - w
	if V == 0 {
		goto j
	}
	base.MemoryFill(m, w+U, int32(0), V)
j:
	*(*uint8)(unsafe.Add(a, uint32(l0+120)+1)) = uint8(w)
	goto f
k:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8982669, 197, 8530017)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, 113, E, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = E
	goto b
p:
	al = Fn15979(m, i, x+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 31 < uint32(T-1) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+120))) = uint8(T)
	goto q
J:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8982669, 96, 8405566)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 57, 105, F, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = F
	goto b
K:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, U, au, w)
	goto L
B:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av != 5 {
		goto M
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 9 <= uint32(y) {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = l0 + 144
	if y != 0 {
		goto O
	}
P:
	X = 8 - y
	if X != 0 {
		goto Q
	}
R:
	goto C
M:
	c = 0
	goto b
N:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8982669, 216, 8530017)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 57, 111, G, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = G
	goto b
O:
	base.MemoryCopy(m, W, az, y)
	goto P
Q:
	base.MemoryFill(m, y+W, int32(0), X)
	goto R
D:
	c = 0
	goto b
E:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8982669, 231, 8530017)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 57, 112, H, H)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = H
	goto b
F:
	base.MemoryCopy(m, Z, aE, z)
	goto G
H:
	base.MemoryFill(m, Z+z, int32(0), aa)
	goto I
}
func Fn20106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, ao, ap, aq, d, z, l, A, ar, B, C, p, as, D, E int32
	var q, at, F, r, au, G, H, s, av, I, J, t, aw, K, u, ax int32
	var L, N, O, v, ay, P, e, f, az, aA, i, aB, w, n, Q, x int32
	var R, c, y, S, T, U, V, W, X, Y, Z, aa, aC, ab, h, ac int32
	var j, o, ad, ae, af, ag, ah, ai, aj, ak, al, am, b, an int64
	g = 0
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 45 {
		goto e
	}
	switch k - 43 {
	case 0:
		goto f
	default:
		w = l0
		n = k
		ad = j
	case 5:
		goto g
	}
h:
	if uint32((n-58)&255) < 246 {
		h = g
		goto c
	}
	if n&255 == 48 {
		goto i
	}
	c = w
	y = n
j:
	if 10 <= uint32((y-48)&255) {
		b = j
		goto a
	}
	ae = base.I64_extend_i32_u(y) & 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((S-48)&255) {
		b = ae
		goto a
	}
	af = ae*10 + base.I64_extend_i32_u(S)&15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((T-48)&255) {
		b = af
		goto a
	}
	ag = af*10 + base.I64_extend_i32_u(T)&15
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 9 < uint32((U-48)&255) {
		b = ag
		goto a
	}
	ah = ag*10 + base.I64_extend_i32_u(U)&15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 9 < uint32((V-48)&255) {
		b = ah
		goto a
	}
	ai = ah*10 + base.I64_extend_i32_u(V)&15
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 9 < uint32((W-48)&255) {
		b = ai
		goto a
	}
	aj = ai*10 + base.I64_extend_i32_u(W)&15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 9 < uint32((X-48)&255) {
		b = aj
		goto a
	}
	ak = aj*10 + base.I64_extend_i32_u(X)&15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 9 < uint32((Y-48)&255) {
		b = ak
		goto a
	}
	al = ak*10 + base.I64_extend_i32_u(Y)&15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 9 < uint32((Z-48)&255) {
		b = al
		goto a
	}
	am = al*10 + base.I64_extend_i32_u(Z)&15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 9 < uint32((aa-48)&255) {
		b = am
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if uint32((aC-48)&255) < 10 {
		h = g
		goto c
	}
	b = am*10 + base.I64_extend_i32_u(aa)&15
a:
	if 2147483647 < b+ad {
		h = g
		goto c
	}
	if k == 45 {
		goto k
	}
	an = b
l:
	ab = base.I32_wrap_i64(an)
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	h = 1
c:
	return h
d:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = i
	n = aB
	ad = o
	goto h
e:
	i = l0 + 1
	o = -1
	goto d
f:
	i = l0 + 1
	o = j
	goto d
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ao|32 != 120 {
		i = l0
		o = j
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[146]))))
	if aq&8 == 0 {
		i = l0
		o = j
		goto d
	}
	d = l0
n:
	z = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if l == 48 {
		d = z
		goto n
	}
	A = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[146]))))
	if ar&8 == A {
		e = A
		f = g
		goto b
	}
	B = 1
	C = (int32(uint32(base.I32_extend8_s(l<<(uint(B)%32)))>>7)&9 + l) & 15
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[146]))))
	if as&8 == 0 {
		e = C
		f = B
		goto b
	}
	D = 4
	E = (int32(uint32(base.I32_extend8_s(p<<1))>>7)&9+p)&15 | C<<(uint(D)%32)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[146]))))
	if at&8 == 0 {
		goto o
	}
	F = (int32(uint32(base.I32_extend8_s(q<<1))>>7)&9+q)&15 | E<<4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[146]))))
	if au&8 == 0 {
		e = F
		f = 3
		goto b
	}
	G = 4
	H = (int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15 | F<<(uint(G)%32)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[146]))))
	if av&8 == 0 {
		e = H
		f = G
		goto b
	}
	I = 7
	J = (int32(uint32(base.I32_extend8_s(s<<1))>>(uint(I)%32))&9+s)&15 | H<<4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[146]))))
	if aw&8 == 0 {
		goto p
	}
	K = (int32(uint32(base.I32_extend8_s(t<<1))>>7)&9+t)&15 | J<<4
	ac = 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+ac))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[146]))))
	if ax&ac == 0 {
		e = K
		f = 6
		goto b
	}
	L = 7
	N = 9
	O = (int32(uint32(base.I32_extend8_s(u<<1))>>(uint(L)%32))&N+u)&15 | K<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+N))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[146]))))
	if ay&8 == 0 {
		e = O
		f = L
		goto b
	}
	P = O << 4
	if P < 0 {
		h = g
		goto c
	}
	e = P | (int32(uint32(base.I32_extend8_s(v<<1))>>7)&9+v)&15
	f = 8
b:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z+f+1))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[146]))))
	if aA&8 == 0 {
		ab = e
		goto m
	}
	h = g
	goto c
o:
	e = E
	f = 2
	goto b
p:
	e = J
	f = 5
	goto b
i:
	Q = w
q:
	x = Q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if R == 48 {
		Q = x
		goto q
	}
	c = x
	y = R
	goto j
k:
	an = 0 - b
	goto l
}
func Fn20147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dS, f, d, b, C, dT, bK, ar, dU, bL, dV, dW, as, dX, dY, dZ int32
	var bM, R, bN, d0, bO, d1, d2, d3, d4, d5, bP, d6, bQ, d7, bR, bS int32
	var d8, d9, ea, at, au, eb, av, bT, aw, ec, bU, bV, ax, ed, ay, S int32
	var bW, ee, ef, bX, eg, eh, az, bY, ei, ej, ek, bZ, b0, b1, T, aA int32
	var el, em, en, aB, aC, eo, ep, b2, b3, eq, er, b4, aD, b5, es, aE int32
	var aF, et, eu, aG, ev, ew, U, V, D, b6, b7, b8, ex, b9, aH, E int32
	var aI, aJ, ca, aK, aL, cb, aM, cc, F, cd, ce, cf, ey, aN, aO, G int32
	var ez, aP, eA, eB, cg, ch, e, c, H, eC, ci, aQ, eD, cj, eE, eF int32
	var aR, eG, eH, eI, ck, W, cl, eJ, cm, eK, eL, eM, eN, eO, cn, eP int32
	var co, eQ, cp, cq, eR, eS, eT, aS, aT, eU, aU, cr, aV, eV, cs, ct int32
	var aW, eW, aX, X, cu, eX, eY, cv, eZ, e0, aY, cw, e1, e2, e3, cx int32
	var cy, cz, Y, aZ, e4, e5, e6, a0, a1, e7, e8, cA, cB, e9, fa, cC int32
	var a2, cD, fb, a3, a4, fc, fd, a5, fe, ff, Z, aa, I, cE, cF, cG int32
	var fg, cH, a6, J, a7, a8, cI, a9, ba, cJ, bb, cK, K, cL, cM, cN int32
	var fh, bc, bd, L, fi, be, fj, fk, cO, N, fl, cP, fm, cQ, fn, fo int32
	var k, cR, fp, fq, fr, fs, cS, ft, fu, cT, fv, fw, fx, j, fy, cU int32
	var fz, cV, fA, fB, O, fC, fD, fE, fF, fG, cW, bf, fH, fI, ab, bg int32
	var bh, cX, v, cY, fJ, i, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, o, f1, ac, f2, f3, f4, f5, ad, f6 int32
	var f7, cZ, f8, f9, c0, ga, gb, gc, c1, gd, ae int32
	var af, P, c2, c3, bi, c4, ag, c5, c6, bj, ah, c7, bk, c8, bl, bm int64
	var c9, da, db, p, w, bn, dc, dd, de, bo, bp, ai, bq, df, dg, l int64
	var ge, gf, gg, gh, dh, di, dj, aj, dk, br, dl, dm, q, dn, do, ak int64
	var bs, bt, dp, bu, x, bv, r, dq, dr, y, g, al, Q, ds, dt, bw int64
	var du, am, dv, dw, bx, an, dx, by, dy, bz, bA, dz, dA, dB, s, z int64
	var bB, dC, dD, dE, bC, bD, ao, bE, dF, dG, n, gi, gj, gk, gl, dH int64
	var dI, dJ, ap, dK, bF, dL, dM, t, dN, dO, aq, bG, bH, dP, bI, A int64
	var bJ, u, dQ, dR, B, h int64
	_, _, _ = fV, fX, f3
	dS = m.G0
	f = dS - 320
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	d = l1
ab:
	b = f + 36
	af = 0
	P = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[147]))))
	switch dT {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2, 27:
		q = P
		goto f
	case 3:
		goto t
	case 4, 5:
		goto ae
	case 6:
		goto af
	case 7:
		goto ag
	case 8:
		goto ah
	case 9:
		goto ai
	case 10:
		goto aj
	case 11:
		goto ak
	case 12:
		goto al
	case 13:
		goto am
	case 14:
		goto an
	case 15:
		goto ao
	case 16:
		goto ap
	case 17:
		goto aq
	case 18:
		goto ar
	case 19:
		goto as
	case 20:
		goto at
	case 21:
		goto au
	case 22:
		goto av
	case 23:
		goto aw
	case 24:
		goto ax
	case 25:
		goto ay
	case 26:
		goto az
	default:
	case 29:
		goto aA
	case 30:
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
c:
	y = 1
h:
	g = y
a:
	cg = d + base.I32_wrap_i64(g)
	ch = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ch&-2 == 184 {
		d = cg
		goto ab
	}
	if ch != 17 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	e = cg
aC:
	c = f + 36
	al = 0
	Q = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[147]))))
	switch eC {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2, 27:
		t = Q
		goto g
	case 3:
		goto v
	case 4, 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	case 8:
		goto aI
	case 9:
		goto aJ
	case 10:
		goto aK
	case 11:
		goto aL
	case 12:
		goto aM
	case 13:
		goto aN
	case 14:
		goto aO
	case 15:
		goto aP
	case 16:
		goto aQ
	case 17:
		goto aR
	case 18:
		goto aS
	case 19:
		goto aT
	case 20:
		goto aU
	case 21:
		goto aV
	case 22:
		goto aW
	case 23:
		goto aX
	case 24:
		goto aY
	case 25:
		goto aZ
	case 26:
		goto a0
	default:
	case 29:
		goto a1
	case 30:
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
d:
	B = 1
i:
	h = B
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cO&-2 == 184 {
		e = e + base.I32_wrap_i64(h)
		goto aC
	}
	if cO != 16 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if N != 0 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 162738
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8796958
	cP = 21
	Fn19918(m, cP, 9006668, f+16)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto e
	}
	cQ = 21
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cQ
	Fn19992(m, l0, cQ)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 162740
	*(*int32)(unsafe.Add(a, uint32(f))) = 8796958
	Fn19918(m, 21, 9006668, f)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto e
	}
	ae = cP
o:
	m.G0 = f + 320
	return ae
j:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(G&255)+uint32(_consts[146]))))
	if ez&70 == 0 {
		y = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	aP = base.I32_wrap_i64(r) + d + 1
	dq = r
a5:
	dr = dq + 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[146]))))
	if eB&70 != 0 {
		aP = aP + 1
		dq = dr
		goto a5
	}
	y = dr
	goto h
p:
	U = 0
	ak = af
	V = bS
	D = bR
a6:
	if uint32((V-58)&255) <= 245 {
		goto a7
	}
	b8 = D
a8:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(U+(d+1)))))
	U = U + 1
	ak = ak + 1
	V = ex
	D = b8
	goto a6
f:
	aG = d + base.I32_wrap_i64(q)
	dn = q - 1
a9:
	do = dn + 1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[146]))))
	if ew&70 != 0 {
		aG = aG + 1
		dn = do
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	g = do
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 110
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	g = 0
	goto a
aB:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if et != 187 {
		q = P
		goto f
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eu != 191 {
		q = P
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	g = 3
	goto a
ac:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if er != 39 {
		q = P
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 155
	b4 = d + 1
	dj = 1
ba:
	aj = dj + 1
	aD = b4 + 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[146]))))
	if es&8 != 0 {
		b4 = aD
		dj = aj
		goto ba
	}
	if b5 == 39 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	aE = aD
	br = aj
bd:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF == 0 {
		goto x
	}
	if aF == 39 {
		goto x
	}
	aE = aE + 1
	br = br + 1
	goto bd
ad:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[147]))))
	if 2 < uint32(eh) {
		q = P
		goto f
	}
	az = d + 2
	dg = 1
be:
	l = dg + 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[147]))))
	if uint32(ei) < 3 {
		az = az + 1
		dg = l
		goto be
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[146]))))
	if ej&70 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(l)-1))))
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[148]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[148]))))
	gg = base.I64_rem_s(l^(ge*3^gf<<2), int64(127))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gg))+uint32(_consts[149]))))
	if b0 != 0 {
		goto bg
	}
y:
	g = l
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bU == 0 {
		goto bh
	}
	bV = bU
	p = 1
	w = af
bi:
	ax = bV & 255
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[146]))))
	if ed&70 != 0 {
		goto bj
	}
	if ax != 40 {
		goto z
	}
	if w <= 0 {
		goto z
	}
	ay = d + base.I32_wrap_i64(p) + 1
	bn = p + 1
bk:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if S == 0 {
		goto bl
	}
	dc = bn + 1
	if S != 41 {
		goto bm
	}
bn:
	if S == 41 {
		y = dc
		goto h
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	g = bn
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	aw = d + 1
	da = af
bo:
	db = da + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if 246 <= uint32((ec-58)&255) {
		aw = aw + 1
		da = db
		goto bo
	}
	y = db
	goto h
bp:
	av = d + 1
	bm = 1
bq:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bT == 0 {
		goto br
	}
	c9 = bm + 1
	if bT != 93 {
		av = av + 1
		bm = c9
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	g = c9
	goto a
t:
	bR = 156
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bS != 48 {
		goto p
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d8|32 != 120 {
		goto p
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[146]))))
	if ea&8 == 0 {
		goto p
	}
	at = d + 3
	bl = 3
bs:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[146]))))
	if eb&8 == 0 {
		goto bt
	}
bu:
	at = at + 1
	bl = bl + 1
	goto bs
az:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 245 < uint32((d7-58)&255) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 142
	goto c
bv:
	if C == 39 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	g = ah
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	g = c8
	goto a
bx:
	bj = 1
	bP = bK
by:
	if C == bP&255 {
		goto bz
	}
	c7 = bj
bA:
	bk = c7 + 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bk)))))
	if bQ != 0 {
		bj = bk
		bP = bQ
		goto by
	}
	c8 = bk
	goto A
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = 115
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = 103
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	goto c
aj:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d5 != 124 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 112
	g = 2
	goto a
ao:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d4 != 61 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	g = 2
	goto a
am:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch d3 - 61 {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55
	goto c
al:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch d2 - 60 {
	case 0:
		goto bF
	case 1:
		goto bG
	case 2:
		goto bH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = 54
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d1 == 61 {
		goto bI
	}
	c6 = 1
bJ:
	g = c6
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b))) = 111
	goto c
ap:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dZ != 42 {
		goto w
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bM == 0 {
		goto w
	}
	R = d + 3
	ag = 3
	bN = bM
bK:
	if bN&255 == 42 {
		goto bL
	}
bM:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bO == 0 {
		c5 = ag
		goto B
	}
	R = R + 1
	ag = ag + 1
	bN = bO
	goto bK
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = 109
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(b))) = 107
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	goto c
ak:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dW - 45 {
	case 0:
		goto bN
	default:
	case 17:
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 108
	goto c
ag:
	ar = d + 1
	c2 = af
bP:
	c3 = c2 + 1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bL = 1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[146]))))
	if dV&bL != 0 {
		ar = ar + bL
		c2 = c3
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	g = c3
	goto a
ah:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bK != 0 {
		goto bx
	}
	c8 = 1
	goto A
ai:
	if C != 93 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	g = 1
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(b))) = 113
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dY == 62 {
		goto bQ
	}
	c4 = 2
bR:
	g = c4
	goto a
bN:
	as = d + 2
	bi = 2
bS:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	switch dX {
	case 0, 10:
		goto bT
	default:
	}
	as = as + 1
	bi = bi + 1
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	g = bi
	goto a
bQ:
	c4 = 3
	goto bR
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	g = c5
	goto a
bU:
	c5 = ag + 1
	goto B
bL:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if d0 == 47 {
		goto bU
	}
	goto bM
bI:
	c6 = 2
	goto bJ
bF:
	*(*int32)(unsafe.Add(a, uint32(b))) = 105
	g = 2
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	g = 2
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(b))) = 56
	g = 2
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(b))) = 106
	g = 2
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(b))) = 58
	g = 2
	goto a
bC:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	goto c
bB:
	*(*int32)(unsafe.Add(a, uint32(b))) = 104
	goto c
bz:
	ah = bj + 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(ah)))))
	if d6 != C {
		goto bv
	}
	c7 = ah
	goto bA
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = 118
	g = ah
	goto a
bt:
	if au != 95 {
		r = bl
		G = au
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 183
	goto bu
br:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	g = bm
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	g = df
	goto a
bh:
	df = 1
	goto C
bV:
	if bq != 0 {
		y = ai
		goto h
	}
	df = ai
	goto C
q:
	goto bV
D:
	bp = de + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bp)))))
	if bX != 0 {
		bV = bX
		p = bp
		w = bo
		goto bi
	}
	ai = bp
	bq = bo
	goto q
bj:
	de = p
	bo = w + 1
	goto D
z:
	if ax != 58 {
		ai = p
		bq = w
		goto q
	}
	dd = p + 1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(dd)))))
	if ef != 58 {
		ai = p
		bq = w
		goto q
	}
	de = dd
	bo = w
	goto D
bm:
	bW = 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[146]))))
	if ee&bW == 0 {
		ay = ay + bW
		bn = dc
		goto bk
	}
	goto bn
bf:
	q = l + 1
	goto f
E:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[150]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = eq
	goto y
bg:
	b1 = b0
bW:
	T = b1 & 255
	gh = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[151]))))
	if l != gh {
		goto m
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[152]))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[153]))))
	if bZ&223 != el {
		goto m
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[154]))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if em != en&223 {
		goto m
	}
	if l < 3 {
		goto E
	}
	dh = l - 2
	aB = d + 2
	aC = aA + 23764818
bX:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eo != ep&223 {
		goto m
	}
	b2 = 1
	di = dh - 1
	if di != 0 {
		dh = di
		aB = aB + b2
		aC = aC + b2
		goto bX
	}
	goto E
m:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[155]))))
	if b3 != 0 {
		b1 = b3
		goto bW
	}
	goto y
F:
	g = dm + dl
	goto a
bb:
	dk = 1
	if aj&dk == 0 {
		dl = aj
		dm = dk
		goto F
	}
	goto bc
bY:
	dl = br
	dm = base.I64_extend_i32_u(base.B2i32(aF != 0))
	goto F
x:
	goto bY
G:
	if (F|32)&255 != 101 {
		r = x
		G = F
		goto j
	}
	ce = d + cc
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+1))))
	if uint32((cf-58)&255) <= 245 {
		goto bZ
	}
b0:
	if cd == 156 {
		goto b1
	}
b2:
	aN = base.I32_wrap_i64(x) + d + 2
	bv = x + 2
b3:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32((aO-58)&255) <= 245 {
		goto b4
	}
b5:
	aN = aN + 1
	bv = bv + 1
	goto b3
H:
	E = b9
	bt = ak
	aJ = 154
	aK = D
	aH = E
	bs = bt
	aI = aJ
	ca = aK
I:
	if aH == 0 {
		goto b6
	}
	aL = base.I32_wrap_i64(bs)
	dp = bs
b7:
	cb = aL + 1
	bu = dp + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+(d+1)))))
	if 245 < uint32((aM-58)&255) {
		aL = cb
		dp = bu
		goto b7
	}
	if aM&255 != 95 {
		cc = cb
		x = bu
		F = aM
		cd = ca
		goto G
	}
	E = 0
	bt = bu
	aJ = 183
	aH = E
	bs = bt
	aI = aJ
	goto I
b8:
	b9 = 1
	goto H
a7:
	b6 = V & 255
	if b6 == 95 {
		b7 = 183
		*(*int32)(unsafe.Add(a, uint32(b))) = b7
		b8 = b7
		goto a8
	}
	if b6 != 46 {
		cc = U
		x = ak
		F = V
		cd = D
		goto G
	}
	if D != 156 {
		goto b8
	}
	b9 = 0
	goto H
b6:
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	E = 1
	aK = aI
	aH = E
	ca = aK
	goto I
bZ:
	switch cf - 43 {
	case 0, 2:
	default:
		r = x
		G = F
		goto j
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ce+2))))
	if uint32((ey-58)&255) < 246 {
		r = x
		G = F
		goto j
	}
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(b))) = 154
	goto b2
b4:
	if aO&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 183
		goto b5
	}
	r = bv
	G = aO
	goto j
u:
	c1 = 1
	Fn19997(m, l0, c1, 8588996, 0)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto e
	}
	ae = c1
	goto o
k:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(L&255)+uint32(_consts[146]))))
	if fi&70 == 0 {
		B = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	be = base.I32_wrap_i64(u) + e + 1
	dQ = u
b9:
	dR = dQ + 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[146]))))
	if fk&70 != 0 {
		be = be + 1
		dQ = dR
		goto b9
	}
	B = dR
	goto i
r:
	Z = 0
	aq = al
	aa = cq
	I = cp
ca:
	if uint32((aa-58)&255) <= 245 {
		goto cb
	}
	cG = I
cc:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(Z+(e+1)))))
	Z = Z + 1
	aq = aq + 1
	aa = fg
	I = cG
	goto ca
g:
	a5 = e + base.I32_wrap_i64(t)
	dN = t - 1
cd:
	dO = dN + 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[146]))))
	if ff&70 != 0 {
		a5 = a5 + 1
		dN = dO
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	h = dO
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto d
a1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	h = 0
	goto b
a2:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fc != 187 {
		t = Q
		goto g
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fd != 191 {
		t = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	h = 3
	goto b
aD:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fa != 39 {
		t = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	cC = e + 1
	dJ = 1
ce:
	ap = dJ + 1
	a2 = cC + 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[146]))))
	if fb&8 != 0 {
		cC = a2
		dJ = ap
		goto ce
	}
	if cD == 39 {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	a3 = a2
	bF = ap
ch:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a4 == 0 {
		goto K
	}
	if a4 == 39 {
		goto K
	}
	a3 = a3 + 1
	bF = bF + 1
	goto ch
aE:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[147]))))
	if 2 < uint32(e0) {
		t = Q
		goto g
	}
	aY = e + 2
	dG = 1
ci:
	n = dG + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[147]))))
	if uint32(e1) < 3 {
		aY = aY + 1
		dG = n
		goto ci
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[146]))))
	if e2&70 != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(n)-1))))
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[148]))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[148]))))
	gk = base.I64_rem_s(n^(gi*3^gj<<2), int64(127))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gk))+uint32(_consts[149]))))
	if cy != 0 {
		goto ck
	}
L:
	h = n
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cs == 0 {
		goto cl
	}
	ct = cs
	s = 1
	z = al
cm:
	aW = ct & 255
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[146]))))
	if eW&70 != 0 {
		goto cn
	}
	if aW != 40 {
		goto M
	}
	if z <= 0 {
		goto M
	}
	aX = e + base.I32_wrap_i64(s) + 1
	bB = s + 1
co:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if X == 0 {
		goto cp
	}
	dC = bB + 1
	if X != 41 {
		goto cq
	}
cr:
	if X == 41 {
		B = dC
		goto i
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	h = bB
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	aV = e + 1
	dA = al
cs:
	dB = dA + 1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if 246 <= uint32((eV-58)&255) {
		aV = aV + 1
		dA = dB
		goto cs
	}
	B = dB
	goto i
ct:
	aU = e + 1
	bA = 1
cu:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if cr == 0 {
		goto cv
	}
	dz = bA + 1
	if cr != 93 {
		aU = aU + 1
		bA = dz
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	h = dz
	goto b
v:
	cp = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cq != 48 {
		goto r
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eR|32 != 120 {
		goto r
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[146]))))
	if eT&8 == 0 {
		goto r
	}
	aS = e + 3
	bz = 3
cw:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[146]))))
	if eU&8 == 0 {
		goto cx
	}
cy:
	aS = aS + 1
	bz = bz + 1
	goto cw
a0:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((eQ-58)&255) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto d
cz:
	if H == 39 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	h = an
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	h = dy
	goto b
cB:
	bx = 1
	cn = ci
cC:
	if H == cn&255 {
		goto cD
	}
	dx = bx
cE:
	by = dx + 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(by)))))
	if co != 0 {
		bx = by
		cn = co
		goto cC
	}
	dy = by
	goto N
aZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto d
aY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto d
aX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto d
aK:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eO != 124 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	h = 2
	goto b
aP:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eN != 61 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	h = 2
	goto b
aN:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch eM - 61 {
	case 0:
		goto cH
	case 1:
		goto cI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto d
aM:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch eL - 60 {
	case 0:
		goto cJ
	case 1:
		goto cK
	case 2:
		goto cL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto d
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eK == 61 {
		goto cM
	}
	dw = 1
cN:
	h = dw
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto d
aQ:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eI != 42 {
		goto J
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ck == 0 {
		goto J
	}
	W = e + 3
	am = 3
	cl = ck
cO:
	if cl&255 == 42 {
		goto cP
	}
cQ:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cm == 0 {
		dv = am
		goto O
	}
	W = W + 1
	am = am + 1
	cl = cm
	goto cO
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto d
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto d
aS:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto d
aL:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch eF - 45 {
	case 0:
		goto cR
	default:
	case 17:
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto d
aH:
	aQ = e + 1
	ds = al
cT:
	dt = ds + 1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cj = 1
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[146]))))
	if eE&cj != 0 {
		aQ = aQ + cj
		ds = dt
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	h = dt
	goto b
aI:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ci != 0 {
		goto cB
	}
	dy = 1
	goto N
aJ:
	if H != 93 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	h = 1
	goto b
cS:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if eH == 62 {
		goto cU
	}
	du = 2
cV:
	h = du
	goto b
cR:
	aR = e + 2
	bw = 2
cW:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	switch eG {
	case 0, 10:
		goto cX
	default:
	}
	aR = aR + 1
	bw = bw + 1
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	h = bw
	goto b
cU:
	du = 3
	goto cV
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	h = dv
	goto b
cY:
	dv = am + 1
	goto O
cP:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if eJ == 47 {
		goto cY
	}
	goto cQ
cM:
	dw = 2
	goto cN
cJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	h = 2
	goto b
cL:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	h = 2
	goto b
cK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	h = 2
	goto b
cI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	h = 2
	goto b
cH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	h = 2
	goto b
cG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto d
cF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto d
cD:
	an = bx + 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(an)))))
	if eP != H {
		goto cz
	}
	dx = an
	goto cE
cA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	h = an
	goto b
cx:
	if aT != 95 {
		u = bz
		L = aT
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto cy
cv:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	h = bA
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	h = dF
	goto b
cl:
	dF = 1
	goto P
cZ:
	if bE != 0 {
		B = ao
		goto i
	}
	dF = ao
	goto P
s:
	goto cZ
Q:
	bD = dE + 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bD)))))
	if cv != 0 {
		ct = cv
		s = bD
		z = bC
		goto cm
	}
	ao = bD
	bE = bC
	goto s
cn:
	dE = s
	bC = z + 1
	goto Q
M:
	if aW != 58 {
		ao = s
		bE = z
		goto s
	}
	dD = s + 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(dD)))))
	if eY != 58 {
		ao = s
		bE = z
		goto s
	}
	dE = dD
	bC = z
	goto Q
cq:
	cu = 1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[146]))))
	if eX&cu == 0 {
		aX = aX + cu
		bB = dC
		goto co
	}
	goto cr
cj:
	t = n + 1
	goto g
R:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[150]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	goto L
ck:
	cz = cy
c0:
	Y = cz & 255
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[151]))))
	if n != gl {
		goto n
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[152]))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[153]))))
	if cx&223 != e4 {
		goto n
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154]))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if e5 != e6&223 {
		goto n
	}
	if n < 3 {
		goto R
	}
	dH = n - 2
	a0 = e + 2
	a1 = aZ + 23764818
c1:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if e7 != e8&223 {
		goto n
	}
	cA = 1
	dI = dH - 1
	if dI != 0 {
		dH = dI
		a0 = a0 + cA
		a1 = a1 + cA
		goto c1
	}
	goto R
n:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[155]))))
	if cB != 0 {
		cz = cB
		goto c0
	}
	goto L
S:
	h = dM + dL
	goto b
cf:
	dK = 1
	if ap&dK == 0 {
		dL = ap
		dM = dK
		goto S
	}
	goto cg
c2:
	dL = bF
	dM = base.I64_extend_i32_u(base.B2i32(a4 != 0))
	goto S
K:
	goto c2
T:
	if (K|32)&255 != 101 {
		u = A
		L = K
		goto k
	}
	cM = e + cK
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+1))))
	if uint32((cN-58)&255) <= 245 {
		goto c3
	}
c4:
	if cL == 156 {
		goto c5
	}
c6:
	bc = base.I32_wrap_i64(A) + e + 2
	bJ = A + 2
c7:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if uint32((bd-58)&255) <= 245 {
		goto c8
	}
c9:
	bc = bc + 1
	bJ = bJ + 1
	goto c7
U:
	J = cH
	bH = aq
	a8 = 154
	a9 = I
	a6 = J
	bG = bH
	a7 = a8
	cI = a9
V:
	if a6 == 0 {
		goto da
	}
	ba = base.I32_wrap_i64(bG)
	dP = bG
db:
	cJ = ba + 1
	bI = dP + 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+(e+1)))))
	if 245 < uint32((bb-58)&255) {
		ba = cJ
		dP = bI
		goto db
	}
	if bb&255 != 95 {
		cK = cJ
		A = bI
		K = bb
		cL = cI
		goto T
	}
	J = 0
	bH = bI
	a8 = 183
	a6 = J
	bG = bH
	a7 = a8
	goto V
dc:
	cH = 1
	goto U
cb:
	cE = aa & 255
	if cE == 95 {
		cF = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = cF
		cG = cF
		goto cc
	}
	if cE != 46 {
		cK = Z
		A = aq
		K = aa
		cL = I
		goto T
	}
	if I != 156 {
		goto dc
	}
	cH = 0
	goto U
da:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	J = 1
	a9 = a7
	a6 = J
	cI = a9
	goto V
c3:
	switch cN - 43 {
	case 0, 2:
	default:
		u = A
		L = K
		goto k
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cM+2))))
	if uint32((fh-58)&255) < 246 {
		u = A
		L = K
		goto k
	}
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto c6
c8:
	if bd&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto c9
	}
	u = bJ
	L = bd
	goto k
dd:
	k = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cR = 0
	base.MemoryFill(m, f+40, cR, int32(132))
	base.MemoryFill(m, f+244, cR, int32(76))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l0
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = fp
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = f + 36
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if fq != 0 {
		goto de
	}
	cS = 1
df:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+181)))
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+181)) = uint8(fu)
	*(*uint16)(unsafe.Add(a, uint32(f)+63)) = uint16(cS)
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+256)) = uint8(cT)
	*(*uint16)(unsafe.Add(a, uint32(f)+52)) = uint16(cT)
	fv = Fn20148(m, f+36, l1)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto e
	}
	if fv == 0 {
		goto dg
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cX
	v = 1
	if cX != 0 {
		goto dh
	}
	cY = 0
di:
	Fn19997(m, l0, v, cY, f+32)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if i == 0 {
		o = v
		goto l
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(fK) <= uint32(i) {
		goto W
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(fL) <= uint32(i) {
		goto dj
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(i) < uint32(fN) {
		goto W
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(i))) = fO
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = i
	o = v
l:
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+256)) = uint8(f1)
	ac = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if ac != 0 {
		goto dk
	}
dl:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+284))
	if ad == 0 {
		goto X
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if f6 == 0 {
		goto dm
	}
dn:
	Fn19920(m, l0, ad)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto e
	}
X:
	Fn20003(m, f+36)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+181)) = uint8(ft)
	if o == 0 {
		goto do
	}
Y:
	gb = Fn19983(m, l0, o)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto e
	}
	ae = gb
	goto o
a3:
	fl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if fl == 0 {
		goto dd
	}
	goto a4
e:
	return 0
de:
	Fn19984(m, f+36, 8397351, 0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto e
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(f)+63)))
	cS = fs | 1
	goto df
dg:
	fx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fx != 0 {
		bh = 0
		goto Z
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = fy
	cU = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if cU != 0 {
		goto dp
	}
dq:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(j)+34)))
	*(*uint16)(unsafe.Add(a, uint32(k)+34)) = uint16(cV)
	*(*uint16)(unsafe.Add(a, uint32(k)+36)) = uint16(cV)
	fA = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fB = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = fA | fB&640
	O = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*uint16)(unsafe.Add(a, uint32(j)+34)) = uint16(O)
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if fC&128 == O {
		ab = O
		goto aa
	}
	fD = *(*int32)(unsafe.Add(a, uint32(N)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+52))
	if fG == 0 {
		ab = O
		goto aa
	}
	cW = j + 8
dr:
	bf = *(*int32)(unsafe.Add(a, uint32(cW)))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+55)))
	if fH&3 != 2 {
		cW = bf + 20
		goto dr
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+50)))
	ab = base.B2i32(fI != 1)
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bg == 0 {
		bh = ab
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	bh = ab
Z:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 1
	o = bh
	goto l
dp:
	Fn20133(m, l0, cU)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto e
	}
	goto dq
dh:
	cY = 8580673
	goto di
W:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if fP != 0 {
		goto ds
	}
	fR = *(*int32)(unsafe.Add(a, _consts[156]))
	if fR != 0 {
		goto dt
	}
du:
	fZ = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[fZ].(func(*base.Module, int32))(m, i)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto e
	}
	o = v
	goto l
dj:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(i))) = fM
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = i
	o = v
	goto l
ds:
	Fn19923(m, l0, i)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto e
	}
	o = v
	goto l
dt:
	fS = *(*int32)(unsafe.Add(a, _consts[158]))
	fT = m.T0[fS].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto e
	}
	fV = 25704416
	fW = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = fW - fT
	fX = 25704452
	fY = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = fY - 1
	goto du
dk:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+151)))
	if f2 != 0 {
		goto dv
	}
dw:
	Fn19921(m, ac)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto e
	}
	goto dl
dv:
	f3 = Fn19982(m, ac)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto e
	}
	goto dw
dm:
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	cZ = f7 - 1
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = cZ
	if cZ != 0 {
		goto X
	}
	goto dn
do:
	c0 = 0
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if ga == c0 {
		ae = c0
		goto o
	}
	goto Y
	goto Y
}
func Fn20475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, y, g, W, z, A, X, n, Y, Z, aa, ab, B, ac, ad, ae int32
	var h, af, ag, ah, ai, aj, o, ak, al, am, p, an, ao, ap, aq, q int32
	var d, i, C, e, ar, D, E, as, at, au, av, F, aw, ax, ay, j int32
	var az, aA, aB, aC, aD, r, aE, aF, aG, s, aH, aI, aJ, aK, t, b int32
	var aL, aM, aN, G, aO, aP, f, aQ, u, aR, H, k, aS, I, J, c int32
	var K, aT, aU, aV, v, w, aW, l int32
	var L, N, O, P, x, Q, R, S, T, U, aX int64
	_, _ = al, aF
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(V)+228))
	if y == 0 {
		goto h
	}
	g = y
k:
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W != -429938 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A != 0 {
		c = A
		goto i
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if n != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, _consts[156]))
	if aa != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, _consts[161]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = ap
o:
	if q != 0 {
		d = q
		goto c
	}
	return 7
b:
	return l
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= K {
		goto p
	}
	v = K
q:
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+38)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v + w
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aW + w
	*(*int32)(unsafe.Add(a, uint32(c+v<<2+8))) = l1
	l = 0
	goto b
l:
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if z != 0 {
		g = z
		goto k
	}
	goto h
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(i)+228))
	if C != 0 {
		goto r
	}
s:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E != 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, _consts[156]))
	if au != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, _consts[161]))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = aJ
v:
	if t == 0 {
		goto d
	}
	b = t
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -429938
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+228))
	*(*int32)(unsafe.Add(a, uint32(i)+228)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aN != 0 {
		f = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	f = b
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 14106
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
w:
	u = 7
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aR)+228))
	if H == 0 {
		l = u
		goto b
	}
	k = H
x:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aS != -429938 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if J == 0 {
		l = u
		goto b
	}
	c = J
	goto i
m:
	Y = Fn19943(m, n, 24)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		q = Y
		goto o
	}
a:
	return 0
n:
	ab = *(*int32)(unsafe.Add(a, _consts[162]))
	B = m.T0[ab].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(ad) <= 23 {
		goto z
	}
A:
	L = *(*int64)(unsafe.Add(a, _consts[164]))
	if L <= 0 {
		goto f
	}
	N = base.I64_extend_i32_s(B)
	O = int64(*(*uint32)(unsafe.Add(a, _consts[159])))
	if L-N <= O {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = 0
f:
	ae = *(*int32)(unsafe.Add(a, _consts[161]))
	h = m.T0[ae].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, _consts[158]))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[159]))
	o = ah + aj
	*(*int32)(unsafe.Add(a, _consts[159])) = o
	ak = *(*int32)(unsafe.Add(a, _consts[166]))
	if uint32(ak) < uint32(o) {
		goto D
	}
E:
	al = 25704452
	am = *(*int32)(unsafe.Add(a, _consts[160]))
	p = am + 1
	*(*int32)(unsafe.Add(a, _consts[160])) = p
	an = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(p) <= uint32(an) {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = p
	d = h
	goto c
z:
	*(*int32)(unsafe.Add(a, _consts[163])) = 24
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[165])) = 1
	P = *(*int64)(unsafe.Add(a, _consts[168]))
	if P == 0 {
		goto f
	}
	if O < P-N {
		goto f
	}
	return 7
C:
	return 7
D:
	*(*int32)(unsafe.Add(a, _consts[166])) = o
	goto E
d:
	Fn20476(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto w
F:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == 0 {
		f = e
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.T0[G].(func(*base.Module, int32))(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = e
	goto e
r:
	e = C
G:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == -429938 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D != 0 {
		e = D
		goto G
	}
	goto s
t:
	as = Fn19943(m, E, 20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = as
	goto v
u:
	av = *(*int32)(unsafe.Add(a, _consts[162]))
	F = m.T0[av].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(ax) <= 19 {
		goto H
	}
I:
	Q = *(*int64)(unsafe.Add(a, _consts[164]))
	if Q <= 0 {
		goto g
	}
	R = base.I64_extend_i32_s(F)
	S = int64(*(*uint32)(unsafe.Add(a, _consts[159])))
	if Q-R <= S {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = 0
g:
	ay = *(*int32)(unsafe.Add(a, _consts[161]))
	j = m.T0[ay].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, _consts[158]))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[159]))
	r = aB + aD
	*(*int32)(unsafe.Add(a, _consts[159])) = r
	aE = *(*int32)(unsafe.Add(a, _consts[166]))
	if uint32(aE) < uint32(r) {
		goto K
	}
L:
	aF = 25704452
	aG = *(*int32)(unsafe.Add(a, _consts[160]))
	s = aG + 1
	*(*int32)(unsafe.Add(a, _consts[160])) = s
	aH = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(s) <= uint32(aH) {
		b = j
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = s
	b = j
	goto j
H:
	*(*int32)(unsafe.Add(a, _consts[163])) = 20
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[165])) = 1
	T = *(*int64)(unsafe.Add(a, _consts[168]))
	if T == 0 {
		goto g
	}
	if S < T-R {
		goto g
	}
	goto d
K:
	*(*int32)(unsafe.Add(a, _consts[166])) = r
	goto L
y:
	I = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if I != 0 {
		k = I
		goto x
	}
	l = u
	goto b
p:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn20477(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
	v = 3
	goto q
}
func Fn20658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, ao, ap, aq, t, ar, as, at, au, J, i, av, u, aw, v int32
	var w, K, ax, L, ay, x, N, az, g, O, P, h, Q, R, S, aA int32
	var T, aB, y, U, V, W, aC, X, j, z, d, A, B, aD, c, C int32
	var aE, Y, D, aF, E, aG, Z, aH, aI, aJ, aK, aL, aM, k, aN, F int32
	var l, aa, e, ab, aO, n, o, p, aP, aQ, aR, G, H, ac, ad, ae int32
	var I, af, aS, ag, ah, ai, q, aT, aU, r, aV, aW, aX, s, f, aj int32
	var ak, al, am, aY, aZ int32
	_ = aI
	an = m.G0
	b = an - 32
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn20560(m, ao, l2, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if aq&64 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if as == 0 {
		goto i
	}
	i = 25704920
j:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch av - 97 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	g = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if g <= 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = 0
	if g != 1 {
		goto m
	}
	U = P
n:
	V = O + U*12
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V)+10)))
	if W&96 == 0 {
		goto d
	}
	aC = W | 128
	*(*uint16)(unsafe.Add(a, uint32(V)+10)) = uint16(aC)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0 - l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	X = g
o:
	if base.I32_extend16_s(X) <= 0 {
		goto f
	}
	j = 0
	z = j
	d = j
	A = j
	B = j
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = aD + d*12
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if C&128 == 0 {
		s = z
		f = B
		goto g
	}
	aE = C | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(aE)
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(Y)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if D == Y {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+43)))
	if aF != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if E == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if aG < D {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E+D<<4-8)))
	if Z != 0 {
		goto q
	}
c:
	aH = C & 65279
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(aH)
r:
	k = base.I32_extend16_s(d)
	if k < 0 {
		r = k
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if aN&32 == 0 {
		r = k
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d&65535 == 0 {
		goto s
	}
	l = 0
	if 3 <= uint32(d-1) {
		goto t
	}
	ac = l
	ad = l
u:
	ae = ac
	I = F + ad*12 + 10
	af = A & 3
v:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	ag = 1
	ah = int32(uint32(aS^-1)>>5)&ag + ae
	ai = af - ag
	if ai != 0 {
		ae = ah
		I = I + 12
		af = ai
		goto v
	}
	q = ah
h:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F+k*12)+10)))
	if aT&32 == 0 {
		goto w
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+36)))
	r = aU + (d - q)
e:
	Fn20705(m, l0, l2, c, l1+base.I32_extend16_s(r))
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	aX = aW & 65407
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(aX)
	s = 1
	f = B
g:
	aj = 1
	ak = d + aj
	al = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if ak < al {
		z = s
		d = ak
		A = A + aj
		B = f
		goto p
	}
	if s != 0 {
		goto x
	}
	am = 0
y:
	if am != 0 {
		X = al
		goto o
	}
	if f == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	Fn19984(m, l0, 9279893, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	m.G0 = b + 32
	return
a:
	return
i:
	at = *(*int32)(unsafe.Add(a, uint32(t)+104))
	au = *(*int32)(unsafe.Add(a, uint32(t)+108))
	J = 20
	i = at + au*J - J
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aw == 0 {
		goto b
	}
	v = 0
	w = 10
	K = u
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(ax+w))))
	if L&32 == 0 {
		goto A
	}
	x = v
B:
	N = x + u
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if az != 0 {
		v = x
		w = w + 12
		K = N
		goto z
	}
	goto b
A:
	if L&64 != 0 {
		goto C
	}
D:
	x = v + 1
	goto B
C:
	ay = 64
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ay)
	goto D
m:
	h = O + 22
	Q = P
E:
	R = h - 12
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if S&96 != 0 {
		goto F
	}
G:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if T&96 != 0 {
		goto H
	}
I:
	y = Q + 2
	if g&32766 != y {
		h = h + 24
		Q = y
		goto E
	}
	if g&1 == 0 {
		goto d
	}
	U = y
	goto n
F:
	aA = S | 128
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(aA)
	goto G
H:
	aB = T | 128
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aB)
	goto I
q:
	aI = Fn20528(m, b+4, Z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	aL = aK & 65279
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(aL)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if aM&128 == 0 {
		goto r
	}
	s = z
	f = c
	goto g
s:
	q = 0
	goto h
t:
	aa = l
	e = F + 46
	ab = l
J:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e-36))))
	n = -1
	o = 5
	p = 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e-24))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(e-12))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	G = int32(uint32(aO^n)>>(uint(o)%32))&p + aa + int32(uint32(aP^n)>>(uint(o)%32))&p + int32(uint32(aQ^n)>>(uint(o)%32))&p + int32(uint32(aR^n)>>(uint(o)%32))&p
	H = ab + 4
	if d&2147450876 != H {
		aa = G
		e = e + 48
		ab = H
		goto J
	}
	if d&3 == 0 {
		q = G
		goto h
	}
	ac = G
	ad = H
	goto u
w:
	r = q
	goto e
x:
	am = f
	goto y
}
func Fn21179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aO, d, c, aP, T, aQ, f, b, aR, aS, e, U, aT, aU, aV, x int32
	var aW, aX, aY, V, W, X, y, z, A, Y, Z, aa, B, ab, C, ac int32
	var ad, aZ, a0, o, a1, p, g, a2, a3, a4, a5, a6, a7, ae, a8, a9 int32
	var q, D, ba, af, E, h, ag, ah, F, ai, bb, aj, ak, r, bc, bd int32
	var G, al, be, i, am, an, s, bf, ao, ap, aq, ar, bg, bh, j, t int32
	var bi, as, u, bj, v, bk, H, I, J, bl, bm, at, au, bn, bo, av int32
	var K, aw, ax, k, ay, bp, bq, br, L, az, bs, aA, bt, N, l, bu int32
	var bv, aB, bw, bx, by, bz, aC, bA, aD, aE, aF, aG, O, aH, P, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, Q, aI, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV int32
	var aJ, aK, R, w, aL, n, S, aM, aN, bW int64
	_, _, _, _ = bF, bH, bQ, bS
	aO = m.G0
	d = aO - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	c = Fn21081(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if l4 != 0 {
		goto m
	}
	T = 48
n:
	Fn21173(m, l0, c, T, l1, l2, l3, -1, 0, d+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	f = l0 + 44
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn21172(m, f, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aS != 0 {
		goto b
	}
	e = b + 80
	U = 1
o:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+4)))
	x = e + aV*104
	aW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.T0[aW].(func(*base.Module, int32, int32))(m, b, x)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY != 0 {
		goto b
	}
	if U == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+76))
	if W < l3 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+72))
	y = 0
	if l3 == y {
		C = y
		goto c
	}
	z = l2
	A = X
	Y = l3
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Z == aa {
		goto r
	}
	C = Z - aa
c:
	if C != 0 {
		goto b
	}
	ac = W
	ad = X
s:
	m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l6, b, ad, ac)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a0 != 0 {
		goto b
	}
	o = 0
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = e + p*104
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.T0[a2].(func(*base.Module, int32, int32, int32))(m, l0, g, d+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a4 != 0 {
		goto t
	}
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = a6 + p
v:
	if G < 2 {
		goto e
	}
	al = G
w:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if be != 0 {
		goto e
	}
	i = int32(uint32(al) >> 1)
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = 2
	s = am + i<<(uint(an)%32)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = base.I32_div_s(bf, an)
	if ao <= i {
		goto x
	}
	ar = am + i<<3
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+4)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	j = bg
	t = bh
y:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bi)
	as = b + 80
	u = as + t*104
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bj != 0 {
		goto z
	}
	ax = j
A:
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ax)
	k = 0
f:
	if k != 0 {
		goto B
	}
	L = i
C:
	if 1 < L {
		al = L
		goto w
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(az)+4)))
	aA = e + bs*104
	bW = *(*int64)(unsafe.Add(a, uint32(aA)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	bt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(base.B2i32(bt == 0))
	N = az
	l = 1
g:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if bu != 0 {
		goto h
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	aB = e + bv*104
	bw = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bw == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)+96))
	if bx == 0 {
		o = l
		goto d
	}
h:
	by = Fn21157(m, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if by != 0 {
		goto D
	}
	if aC == 0 {
		U = l
		goto o
	}
b:
	Fn21127(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD - aE
	if aE < aD {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < aF {
		goto E
	}
F:
	bM = *(*int32)(unsafe.Add(a, _consts[156]))
	if bM != 0 {
		goto G
	}
H:
	bU = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[bU].(func(*base.Module, int32))(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	return
a:
	return
m:
	T = 56
	goto n
p:
	V = 0
	ac = V
	ad = V
	goto s
r:
	B = 1
	ab = Y - B
	if ab != 0 {
		z = z + B
		A = A + B
		Y = ab
		goto q
	}
	C = y
	goto c
I:
	aJ = *(*int64)(unsafe.Add(a, uint32(g)+88))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if aJ == aK {
		goto J
	}
	ae = base.B2i32(aJ < aK)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == a8 {
		q = ae
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = a9
	l = o
	goto g
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a5 == 0 {
		goto I
	}
	goto u
j:
	if q != 0 {
		goto K
	}
	R = 9223372036854775807
L:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	af = ba + p
	E = af
	h = g
	ag = p ^ 1
	w = R
M:
	ah = 2
	F = base.I32_div_s(E, ah)
	ai = D + F<<(uint(ah)%32)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	if bb == 0 {
		r = h
		S = w
		goto k
	}
	aL = *(*int64)(unsafe.Add(a, uint32(h)+88))
	aj = e + ag*104
	n = *(*int64)(unsafe.Add(a, uint32(aj)+88))
	if aL == n {
		G = af
		goto v
	}
	if base.B2i32(aL < n) != q {
		goto N
	}
	ak = aj
O:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	r = ak
	S = n
k:
	bc = base.I32_div_s(r-e, int32(104))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(bc)
	if E&-2 == 2 {
		N = D
		l = o
		goto g
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(D+(F^1)<<2))))
	E = F
	h = r
	ag = bd
	w = S
	goto M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = a7
	goto j
K:
	R = int64(-9223372036854775807 - 1)
	goto L
N:
	if q != base.B2i32(w < n) {
		r = h
		S = w
		goto k
	}
	ak = h
	goto O
x:
	ap = 1
	aq = (i - ao) << (uint(ap) % 32)
	j = aq | ap
	t = aq
	goto y
z:
	v = as + j*104
	bk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bk == 0 {
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+76))
	I = *(*int32)(unsafe.Add(a, uint32(v)+76))
	if H < I {
		goto Q
	}
	J = I
R:
	if 0 < J {
		goto S
	}
T:
	au = H - I
	if au != 0 {
		K = au
		goto l
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bn)
	aM = *(*int64)(unsafe.Add(a, uint32(u)+88))
	aN = *(*int64)(unsafe.Add(a, uint32(v)+88))
	if aM == aN {
		goto U
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bo == base.B2i32(aN < aM) {
		goto V
	}
	av = 1
W:
	K = av
l:
	if K < 0 {
		goto X
	}
	aw = j
Y:
	ax = aw
	goto A
P:
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(t)
	k = 0
	goto f
Q:
	J = H
	goto R
S:
	bl = *(*int32)(unsafe.Add(a, uint32(u)+72))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+72))
	at = Fn28009(m, bl, bm, J)
	a = m.M
	if at != 0 {
		K = at
		goto l
	}
	goto T
U:
	k = j
	goto f
V:
	av = -1
	goto W
X:
	aw = t
	goto Y
B:
	ay = e + k*104
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	m.T0[bp].(func(*base.Module, int32, int32, int32))(m, l0, ay, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = br + k
	goto C
D:
	if aC == 0 {
		o = l
		goto d
	}
	goto b
E:
	aG = 0
	O = c + 40
	aH = aF
Z:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto aa
	}
	Q = aH
ab:
	aI = aG + 1
	if aI < Q {
		aG = aI
		O = O + 12
		aH = Q
		goto Z
	}
	goto F
aa:
	bB = *(*int32)(unsafe.Add(a, _consts[156]))
	if bB != 0 {
		goto ac
	}
ad:
	bJ = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[bJ].(func(*base.Module, int32))(m, P)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = bL
	goto ab
ac:
	bC = *(*int32)(unsafe.Add(a, _consts[158]))
	bD = m.T0[bC].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = 25704416
	bG = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = bG - bD
	bH = 25704452
	bI = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = bI - 1
	goto ad
G:
	bN = *(*int32)(unsafe.Add(a, _consts[158]))
	bO = m.T0[bN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 25704416
	bR = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = bR - bO
	bS = 25704452
	bT = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = bT - 1
	goto H
}
func Fn21182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, aV, g, l, aW, aX, aY, aZ, Y, a0, a1, a2, n, a3, a4, a5 int32
	var a6, a7, q, a8, a9, ba, r, bb, bc, Z, bd, b, aa, ab, be, s int32
	var ac, h, bf, t, u, v, ad, ae, af, w, ag, x, ah, ai, aj, y int32
	var c, d, i, ak, z, A, B, C, D, E, al, am, an, F, ao, o int32
	var ap, bg, bh, aq, ar, G, as, H, I, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, J, K, aE, aF, e, f, j, aG, L, N, O, P int32
	var Q, R, aH, aI, aJ, S, aK, p, aL, bi, bj, aM, aN, T, aO, U int32
	var V, aP, bk, W, aQ, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, k int32
	var aR, aS, aT, aU int64
	_, _, _ = a9, bp, br
	X = 0
	aV = m.G0
	g = aV - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
	l = 7
	aW = Fn19928(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		k = l
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[156]))
	if aY != 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, _consts[161]))
	Z = m.T0[bc].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Z == 0 {
		k = l
		goto b
	}
	b = Z
d:
	aa = 0
	base.MemoryFill(m, b, aa, int32(128))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa < ab {
		goto l
	}
m:
	aD = 0
	J = aD
	K = aD
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b+K<<2)))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	if aE|J != 0 {
		goto o
	}
	W = aF
p:
	aQ = K + 1
	if aQ != 32 {
		J = W
		K = aQ
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, _consts[156]))
	if bl != 0 {
		goto q
	}
r:
	bt = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[bt].(func(*base.Module, int32))(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	k = 0
b:
	m.G0 = g + 16
	return k
a:
	return 0
k:
	aZ = *(*int32)(unsafe.Add(a, _consts[162]))
	Y = m.T0[aZ].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(a1) <= 127 {
		goto s
	}
t:
	aR = *(*int64)(unsafe.Add(a, _consts[164]))
	if aR <= 0 {
		goto c
	}
	aS = base.I64_extend_i32_s(Y)
	aT = int64(*(*uint32)(unsafe.Add(a, _consts[159])))
	if aR-aS <= aT {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = 0
c:
	a2 = *(*int32)(unsafe.Add(a, _consts[161]))
	n = m.T0[a2].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if n == 0 {
		k = l
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[158]))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[159]))
	q = a5 + a7
	*(*int32)(unsafe.Add(a, _consts[159])) = q
	a8 = *(*int32)(unsafe.Add(a, _consts[166]))
	if uint32(a8) < uint32(q) {
		goto v
	}
w:
	a9 = 25704452
	ba = *(*int32)(unsafe.Add(a, _consts[160]))
	r = ba + 1
	*(*int32)(unsafe.Add(a, _consts[160])) = r
	bb = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(r) <= uint32(bb) {
		b = n
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = r
	b = n
	goto d
s:
	*(*int32)(unsafe.Add(a, _consts[163])) = 128
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[165])) = 1
	aU = *(*int64)(unsafe.Add(a, _consts[168]))
	if aU == 0 {
		goto c
	}
	if aT < aU-aS {
		goto c
	}
	k = l
	goto b
v:
	*(*int32)(unsafe.Add(a, _consts[166])) = q
	goto w
l:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = X
x:
	ac = *(*int32)(unsafe.Add(a, uint32(be+s<<2)))
	if ac != 0 {
		goto y
	}
z:
	aC = s + 1
	if aC != ab {
		s = aC
		goto x
	}
	goto m
y:
	h = ac
A:
	if l1 != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah != 0 {
		goto D
	}
	az = h
	aA = b
E:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
e:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB != 0 {
		h = aB
		goto A
	}
	goto z
B:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bf < l2 {
		goto e
	}
	t = 0
	if l2 == t {
		x = t
		goto f
	}
	u = h + 40
	v = l1
	ad = l2
F:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ae == af {
		goto G
	}
	x = ae - af
f:
	if x != 0 {
		goto e
	}
	goto C
G:
	w = 1
	ag = ad - w
	if ag != 0 {
		u = u + w
		v = v + w
		ad = ag
		goto F
	}
	x = t
	goto f
D:
	ai = ah
	aj = h
	y = 0
H:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	c = ai
	d = aj
	i = g + 8
I:
	if d == 0 {
		goto J
	}
	if c == 0 {
		goto K
	}
	ak = 40
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z < A {
		goto L
	}
	B = A
M:
	C = 0
	if B == C {
		o = C
		goto g
	}
	D = d + ak
	E = c + ak
	al = B
N:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if am == an {
		goto O
	}
	o = am - an
g:
	if o != 0 {
		goto P
	}
	ap = z - A
Q:
	if 0 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = c
	ar = bh
	G = d + 4
S:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = aq
	I = ar
	at = G
T:
	if H|I != 0 {
		c = H
		d = I
		i = at
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = 2
	*(*int32)(unsafe.Add(a, uint32(b+y<<(uint(av)%32)))) = 0
	aw = y + 1
	ax = b + aw<<(uint(av)%32)
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 0 {
		ai = ay
		aj = au
		y = aw
		goto H
	}
	az = au
	aA = ax
	goto E
h:
	as = 0
	H = as
	I = as
	at = i
	goto T
J:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	goto h
L:
	B = z
	goto M
O:
	F = 1
	ao = al - F
	if ao != 0 {
		D = D + F
		E = E + F
		al = ao
		goto N
	}
	o = C
	goto g
P:
	ap = o
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = bg
	ar = d
	G = c + 4
	goto S
o:
	e = aE
	f = J
	j = g + 12
U:
	if f == 0 {
		goto V
	}
	if e == 0 {
		goto W
	}
	aG = 40
	L = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if L < N {
		goto X
	}
	O = N
Y:
	P = 0
	if O == P {
		p = P
		goto i
	}
	Q = f + aG
	R = e + aG
	aH = O
Z:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aI == aJ {
		goto aa
	}
	p = aI - aJ
i:
	if p != 0 {
		goto ab
	}
	aL = L - N
ac:
	if 0 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = e
	aN = bj
	T = f + 4
ae:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = aM
	V = aN
	aP = T
af:
	if U|V != 0 {
		e = U
		f = V
		j = aP
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = bk
	goto p
j:
	aO = 0
	U = aO
	V = aO
	aP = j
	goto af
V:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	goto j
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	goto j
X:
	O = L
	goto Y
aa:
	S = 1
	aK = aH - S
	if aK != 0 {
		Q = Q + S
		R = R + S
		aH = aK
		goto Z
	}
	p = P
	goto i
ab:
	aL = p
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = bi
	aN = f
	T = e + 4
	goto ae
q:
	bm = *(*int32)(unsafe.Add(a, _consts[158]))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 25704416
	bq = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = bq - bn
	br = 25704452
	bs = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = bs - 1
	goto r
}
func Fn21331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, c, g, X, Y, Z, aa, z, h, A, B, ab, ac, ad, ae, l int32
	var C, D, af, E, d, s, F, t, u, v, G, ag, ah, H, n, w int32
	var I, ai, aj, ak, J, al, K, L, o, N, p, O, i, P, Q, am int32
	var an, ao, ap, j, e, q, x, aq, R, ar, b, as, at, au, av, aw int32
	var ax, ay, az, y, S, aA, T, aB, aC, aD, aE, aF, k, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, U, V, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, f int32
	var a4, a5, r float64
	var a6 int64
	_, _, _, _, _ = Z, aK, aM, aW, aY
	W = m.G0
	c = W - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn21330(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = Fn19978(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	if l1&1 != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = z
	L = al
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	o = K
m:
	N = 0
	if l1&2 == N {
		goto n
	}
	p = o + 1
	O = 0
	i = *(*int32)(unsafe.Add(a, uint32(l4+o<<2)))
	if i == O {
		j = p
		e = O
		goto d
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	Q = 514
	if P&Q != Q {
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if am != 1 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = p
	e = an
d:
	if l1&4 != 0 {
		goto o
	}
	R = N
p:
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(R)
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = Fn19947(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	Fn19939(m, b, 9250157, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e != 0 {
		goto q
	}
r:
	if l1&8 != 0 {
		goto s
	}
t:
	y = 7
	if b == 0 {
		f = y
		goto c
	}
	if b == 25512496 {
		f = y
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(S+aA))) = uint8(T)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB == T {
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if aC&4 != 0 {
		goto e
	}
	aD = Fn19946(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = aD
u:
	aG = *(*int32)(unsafe.Add(a, _consts[156]))
	if aG != 0 {
		goto v
	}
w:
	aO = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[aO].(func(*base.Module, int32))(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if k == 0 {
		f = y
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = 0
	V = Fn19971(m, aQ, k, -1, 128, U, l0+4, U)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[156]))
	if aS != 0 {
		goto x
	}
y:
	a0 = *(*int32)(unsafe.Add(a, _consts[157]))
	m.T0[a0].(func(*base.Module, int32))(m, k)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if V != 0 {
		f = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1296)) = -1
	a2 = Fn21332(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = a2
c:
	m.G0 = c + 32
	return f
a:
	return 0
k:
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h == 0 {
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	B = 514
	if A&B != B {
		goto h
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if ab != 1 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = ac
z:
	if l == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if D <= 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = D - 1
	d = E
	s = af + E<<4
A:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F == 0 {
		goto i
	}
	t = F
	u = l
B:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == G {
		goto C
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[148]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[148]))))
	if ag != ah {
		goto i
	}
D:
	H = 1
	t = t + H
	u = u + H
	goto B
b:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ak)
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	f = J
	goto c
h:
	if A&1 != 0 {
		goto b
	}
	ad = Fn19937(m, h, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = ad
	goto z
i:
	if d != 0 {
		goto j
	}
	n = 0
E:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[169]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n+l))))
	if w == I {
		goto F
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[148]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[148]))))
	if ai != aj {
		goto j
	}
G:
	n = n + 1
	goto E
C:
	if v != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d < 0 {
		goto b
	}
	o = 1
	goto m
j:
	if 0 < d {
		d = d - 1
		s = s - 16
		goto A
	}
	goto b
F:
	if w != 0 {
		goto G
	}
	K = 1
	L = 0
	goto l
n:
	j = o
	e = 0
	goto d
g:
	if P&1 != 0 {
		j = p
		e = 0
		goto d
	}
	ao = Fn19937(m, i, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = p
	e = ao
	goto d
o:
	q = *(*int32)(unsafe.Add(a, uint32(l4+j<<2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if x&8 != 0 {
		goto H
	}
	if x&36 != 0 {
		goto I
	}
	if x&18 == 0 {
		r = float64(0)
		goto f
	}
	a5 = Fn19936(m, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = a5
f:
	R = base.F64_ne(r, float64(0))
	goto p
H:
	a4 = *(*float64)(unsafe.Add(a, uint32(q)))
	r = a4
	goto f
I:
	a6 = *(*int64)(unsafe.Add(a, uint32(q)))
	r = base.F64_convert_i64_s(a6)
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn19939(m, b, 9064200, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto r
s:
	Fn19939(m, b, 8827857, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto t
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = aF
	goto u
v:
	aH = *(*int32)(unsafe.Add(a, _consts[158]))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 25704416
	aL = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = aL - aI
	aM = 25704452
	aN = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = aN - 1
	goto w
x:
	aT = *(*int32)(unsafe.Add(a, _consts[158]))
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 25704416
	aX = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = aX - aU
	aY = 25704452
	aZ = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = aZ - 1
	goto y
}
func Fn21491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, av, b, aw, ax, h, H, I, J, ay, K, L, N, az, aA, s int32
	var O, P, aB, t, u, Q, aC, R, v, c, i, aD, S, aE, T, aF int32
	var j, U, V, aG, aH, W, aI, aJ, X, Y, aK, d, aL, w, x, Z int32
	var y, k, aa, aM, z, ab, f, ac, aN, ad, A, e, l, B, ae, aO int32
	var af, n, C, D, ag, ah, aP, ai, aj, ak, al, am, E, aQ, aR, aS int32
	var aT, aU, aV, aW, an, aX, aY, aZ, a0, a1, o, ao, a2, g, ap, a3 int32
	var a4, aq, a5, F, ar, a6, a7, p, a8, a9, ba, q, bb, as, bc, bd int32
	var at, be, r, au, bf, bg, bh, bi, bj int32
	var bk int64
	_, _, _, _ = aI, a0, a3, a7
	G = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	Fn21498(m, l0, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if ax == 0 {
		goto c
	}
	h = l0 + 780
	H = 27
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+62)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[170]))))
	L = K & H
	N = *(*int32)(unsafe.Add(a, uint32(J+L<<2)))
	if N == I {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = L
	O = N
	P = I
k:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s+az))))
	if aB == H {
		v = O
		goto f
	}
	t = 0
	u = (s + 1) & K
	Q = *(*int32)(unsafe.Add(a, uint32(J+u<<2)))
	if Q == t {
		v = t
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u+aA))))
	R = P + 1
	if uint32(R&255) <= uint32(aC) {
		s = u
		O = Q
		P = R
		goto k
	}
	v = t
f:
	c = v
l:
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1024)))
	if aD&1 == 0 {
		goto b
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	Fn21484(m, i)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T != 45 {
		goto m
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j = 0 - aF
n:
	if j == 0 {
		goto o
	}
	V = Fn21482(m, l0, c, b+76, b+72)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if V != 0 {
		g = V
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = aH
p:
	aI = Fn27978(m, 9356462, 131, 1, W)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+1016))
	if X != 0 {
		goto q
	}
r:
	if j == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a0 = Fn27952(m, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == o {
		p = o
		goto e
	}
	a2 = Fn27815(m, ao, c)
	a = m.M
	if a2 == 0 {
		p = o
		goto e
	}
	g = 23
d:
	if j == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto g
	}
	a3 = Fn27952(m, ap)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		goto t
	}
	a5 = m.G0
	F = a5 - 16
	m.G0 = F
	ar = Fn27799(m, aq, F+12, 25711556, 25711560, 1)
	a = m.M
	if ar == -1 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[171]))
	a7 = Fn27795(m, ar, a6)
	a = m.M
v:
	m.G0 = F + 16
	p = g
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9 = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[a9].(func(*base.Module, int32))(m, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = p
w:
	if l0 == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bb&8 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if as != 0 {
		goto x
	}
y:
	if uint32(q) <= 101 {
		goto z
	}
	at = 8590163
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn21517(m, l0, 8571583, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	if l1 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if au != 0 {
		goto B
	}
C:
	if r != 0 {
		goto D
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = 0
c:
	Fn21500(m, l0, 2)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
j:
	c = 0
	goto l
m:
	j = 45 - T
	goto n
o:
	U = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	W = U
	goto p
q:
	Y = 27
	aK = *(*int32)(unsafe.Add(a, _consts[174]))
	d = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, 1, X<<2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if d == 0 {
		g = Y
		goto d
	}
	w = G
	x = G
E:
	Z = *(*int32)(unsafe.Add(a, uint32(i+x<<4)))
	if Z != 0 {
		goto F
	}
	f = w
G:
	ac = x + 1
	if ac != 63 {
		w = f
		x = ac
		goto E
	}
	Fn27998(m, d, f, 4, 14629)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if f != 0 {
		goto H
	}
I:
	aX = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[aX].(func(*base.Module, int32))(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
F:
	y = Z
	k = w
J:
	aa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if aM != 0 {
		goto K
	}
	z = k
L:
	ab = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ab != 0 {
		y = ab
		k = z
		goto J
	}
	f = z
	goto G
K:
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = aa
	z = k + 1
	goto L
H:
	ad = f
	A = d
M:
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+44))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	if B&1 == 0 {
		goto N
	}
	ae = 9104459
	if l == 0 {
		goto O
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aO == 46 {
		goto P
	}
	af = 9226930
Q:
	n = l
	C = ae
	D = af
i:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bk = *(*int64)(unsafe.Add(a, uint32(e)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = aP
	*(*int64)(unsafe.Add(a, uint32(b+56))) = bk
	if ah != 0 {
		goto R
	}
	ai = 9357320
S:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = ai
	if B&2 != 0 {
		goto T
	}
	aj = 9107552
U:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aj
	if ag != 0 {
		goto V
	}
	ak = 9216739
W:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	if n != 0 {
		goto X
	}
	al = 8641315
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if B&8 != 0 {
		goto Z
	}
	am = 9357320
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	E = Fn21687(m, 8580649, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if E == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn21689(m, aT, 9315432, b+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[aV].(func(*base.Module, int32))(m, E)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	an = ad - 1
	if an != 0 {
		ad = an
		A = A + 4
		goto M
	}
	goto I
N:
	n = l
	C = 9107552
	D = 9357320
	goto i
O:
	n = 0
	C = ae
	D = 9357320
	goto i
P:
	af = 9357320
	goto Q
R:
	ai = ah
	goto S
T:
	aj = 9104459
	goto U
V:
	ak = ag
	goto W
X:
	al = n
	goto Y
Z:
	am = 9006323
	goto aa
ab:
	aR = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[aR].(func(*base.Module, int32))(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = Y
	goto d
s:
	p = 0
	goto e
t:
	q = g
	goto w
u:
	*(*int32)(unsafe.Add(a, _consts[175])) = 44
	goto v
x:
	bc = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bc <= 0 {
		goto b
	}
	goto y
z:
	bd = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[176])))
	at = bd
	goto A
B:
	bf = *(*int32)(unsafe.Add(a, uint32(au)+152))
	if r == bf {
		goto c
	}
	goto C
D:
	Fn21489(m, r)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[bh].(func(*base.Module, int32))(m, r)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn21587(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, J, l, e, K, L, s, o, t, u, N, b, O, P, Q, R int32
	var S, p, v, T, U, f, V, W, w, x, g, y, X, Y, z, Z int32
	var aa, ab, ac, ad, ae, af, d, q, A, ag, ah, ai, aj, ak, r, B int32
	var al, am, i, C, D, E, F, h, an, ao, ap, aq, ar, as, at, G int32
	var au, H, av, aw, ax, ay, az, I, aA, aB, aC, aD, j, n, aE, aF int32
	var aG, aH, aI, aJ, aK, c int32
	var aL int64
	k = 0
	J = m.G0
	l = J - 16
	m.G0 = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	if e != 0 {
		goto o
	}
p:
	s = 0
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	t = 100
	if uint32(o-t) < uint32(t) {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if u&64 != 0 {
		goto s
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		d = k
		goto b
	}
	if o != 401 {
		goto t
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == 0 {
		goto v
	}
	p = 1
w:
	v = 4
	T = *(*int32)(unsafe.Add(a, uint32(l0)+1672))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1680))
	f = T & U
	if f&v != 0 {
		g = v
		goto f
	}
	if s&f == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if W == 0 {
		goto j
	}
	g = 64
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+1676)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+2272)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+1680)) = 0
	d = 1
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if q == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if A != 407 {
		goto x
	}
y:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai == 0 {
		goto z
	}
	r = 1
A:
	B = 4
	al = *(*int32)(unsafe.Add(a, uint32(l0)+1688))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+1696))
	i = al & am
	if i&B != 0 {
		h = B
		goto h
	}
	C = 2
	if r&int32(uint32(i&C)>>1) != 0 {
		h = C
		goto h
	}
	D = 8
	if i&D != 0 {
		h = D
		goto h
	}
	E = 1
	if r&i&E != 0 {
		h = E
		goto h
	}
	F = 128
	if i&F == 0 {
		goto B
	}
	h = F
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+1692)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+2268)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+1696)) = 0
C:
	Fn21588(m, l0, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	aq = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[aq].(func(*base.Module, int32))(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	at = *(*int32)(unsafe.Add(a, _consts[177]))
	G = m.T0[at].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = G
	if G != 0 {
		goto d
	}
	c = 27
a:
	m.G0 = l + 16
	return c
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L != 0 {
		s = 64
		goto q
	}
	goto p
r:
	c = 0
	goto a
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	c = N << 12 >> 31 & 22
	goto a
t:
	if 299 < o {
		d = k
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if O&2 == 0 {
		d = k
		goto b
	}
	goto u
v:
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	p = base.B2i32(S != 0)
	goto w
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+1676)) = 1073741824
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = u | 64
	d = k
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+2272)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+1676)) = 8
	y = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if uint32(X) < 12 {
		d = y
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if Y&8 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if z != 0 {
		goto F
	}
G:
	Fn21517(m, l0, 9078014, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
k:
	if b == 0 {
		goto e
	}
	switch int32(1) {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
e:
	af = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+2065)) = uint16(af)
	d = y
	goto b
j:
	w = 2
	if p&int32(uint32(f&w)>>1) != 0 {
		g = w
		goto f
	}
	if f&8 != 0 {
		goto E
	}
	if f&p != 0 {
		g = 1
		goto f
	}
	x = 128
	if f&x == 0 {
		goto D
	}
	g = x
	goto f
F:
	Z = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Z <= 0 {
		goto k
	}
	goto G
c:
	return 0
J:
	ad = Fn21384(m, b)
	a = m.M
	if ad != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ae | 4
	goto e
I:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ac | 4
	goto e
H:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ab & -5
	goto e
l:
	n = 0
	if j < 400 {
		c = n
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if aE&524288 == 0 {
		c = n
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if aL == 0 {
		goto m
	}
	if j != 416 {
		goto m
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if aF == 0 {
		c = n
		goto a
	}
m:
	switch j - 401 {
	case 0:
		goto K
	default:
	case 6:
		goto L
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	Fn21514(m, l0, 8962024, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	c = 22
	goto a
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	j = aD
	goto l
M:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if 299 < H {
		j = H
		goto l
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1684)))
	if av&1 != 0 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if aw&2 == 0 {
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	switch ax {
	case 0, 5:
		goto d
	default:
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	az = *(*int32)(unsafe.Add(a, _consts[177]))
	I = m.T0[az].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = I
	if I == 0 {
		goto N
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1684)))
	aC = aB | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1684)) = uint8(aC)
	goto d
g:
	if d == 0 {
		goto M
	}
	goto C
x:
	if 299 < A {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if ag&2 == 0 {
		goto g
	}
	goto y
z:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	r = base.B2i32(ak != 0)
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+1692)) = 1073741824
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = an | 64
	goto g
N:
	c = 27
	goto a
n:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2076)))
	if aJ&64 == 0 {
		c = n
		goto a
	}
	goto i
L:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+184))
	if aI == 0 {
		goto i
	}
	goto n
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	if aG != 0 {
		goto n
	}
	goto i
	goto i
}
func Fn22096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, T, n, j, k, U, s, t, V, B, W, c, o, X, Y, u int32
	var v, w, Z, aa, x, C, ab, ac, i, ad, y, ae, af, ag, p, ah int32
	var D, E, ai, aj, F, ak, d, al, am, an, ao, ap, z, aq, G, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, l, aD, aE, q, H int32
	var e, aF, b, aG, aH, aI, aJ, aK, aL, I, aM, J, aN, aO, K, aP int32
	var L, aQ, aR, N, aS, O, aT, P, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, A, Q, r, a7, a8, a9, g, h, ba, bb, bc int32
	var bd, be, bf, bg, R, bh, bi int32
	var S, bj, bk, bl, bm, bn, bo int64
	_ = ah
	f = 0
	T = m.G0
	n = T - 16
	m.G0 = n
	j = Fn15875(m, l0+24, f)
	a = m.M
	if j == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+32))
	s = *(*int32)(unsafe.Add(a, uint32(k)+36))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	V = *(*int32)(unsafe.Add(a, uint32(k)+16))
	B = *(*int32)(unsafe.Add(a, uint32(k)+64))
	W = m.G0
	c = W - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	o = n + 12
	if o != 0 {
		goto l
	}
m:
	if j == 0 {
		g = f
		h = f
		goto b
	}
	if s == 0 {
		g = f
		h = f
		goto b
	}
	X = Fn22158(m, j, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		g = f
		h = f
		goto b
	}
	u = 27
	v = *(*int32)(unsafe.Add(a, uint32(U)+4))
	w = 0
	if v == w {
		x = w
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z != 0 {
		x = w
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)+36))
	x = aa
g:
	C = Fn13459(m, l1, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C == 0 {
		g = u
		h = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[178]))
	i = m.T0[ac].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if i == 0 {
		goto n
	}
	y = Fn13459(m, l1, c+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y == 0 {
		g = u
		h = i
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+756))
	ag = m.G0
	p = ag - 16
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	S = 1000000000
	ah = Fn27780(m, 0, S, p+8)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(p)+8))
	bk = base.I64_div_u_s(bj, S)
	m.G0 = p + 16
	if l1 == 0 {
		goto o
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+688))
	bm = base.I64_div_u_s(bl, int64(1000000000))
	D = base.I32_wrap_i64(bm)
p:
	if y != 0 {
		goto q
	}
	E = 0
r:
	if E == 0 {
		goto s
	}
	F = c + 12
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	ak = *(*int32)(unsafe.Add(a, _consts[174]))
	d = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, 1, 56)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bk + base.I64_extend_i32_s(D)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if B == z {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, _consts[177]))
	G = m.T0[aq].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	if G != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[at].(func(*base.Module, int32))(m, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aw = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[aw].(func(*base.Module, int32))(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[az].(func(*base.Module, int32))(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[aB].(func(*base.Module, int32))(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 27
c:
	if o == 0 {
		r = l
		goto i
	}
	if l != 0 {
		r = l
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	bn = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	if bn != 4 {
		goto u
	}
	q = c + 8
	H = 43
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		A = H
		goto j
	}
	if q == 0 {
		A = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	aF = *(*int32)(unsafe.Add(a, _consts[174]))
	b = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 1, 56)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if b != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
d:
	A = 27
j:
	Q = A
w:
	r = Q
i:
	if r != 0 {
		g = r
		h = 0
		goto b
	}
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = Fn22162(m, j, s, V, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	g = a8
	h = 0
b:
	ba = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[ba].(func(*base.Module, int32))(m, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	if g != 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
k:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn22155(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn22155(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.G0 = c + 16
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+40))
	Fn22155(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = R
f:
	m.G0 = n + 16
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto m
a:
	return 0
n:
	g = u
	h = 0
	goto b
o:
	D = 0
	goto p
q:
	E = i
	goto r
s:
	ai = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[ai].(func(*base.Module, int32))(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = 43
	goto c
t:
	am = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[am].(func(*base.Module, int32))(m, i)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[ao].(func(*base.Module, int32))(m, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = 27
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	l = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	P = b + 36
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if aU != 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[aX].(func(*base.Module, int32))(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a0 = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[a0].(func(*base.Module, int32))(m, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[a3].(func(*base.Module, int32))(m, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[a5].(func(*base.Module, int32))(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto d
v:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	bo = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	aI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	aL = aJ&254 | aK&1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aL)
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I != 0 {
		goto y
	}
z:
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if K != 0 {
		goto A
	}
B:
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if N != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	Q = 0
	goto w
y:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	J = Fn22179(m, aM, I)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	goto z
A:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	L = Fn22179(m, aP, K)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	if L == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[177]))
	O = m.T0[aS].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	if O == 0 {
		goto e
	}
	goto D
x:
	Fn21636(m, P)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aA, k, aB, aC, b, l, d, j, F, aD, o, aE, p, aF, n, aG int32
	var q, G, H, aH, aI, I, J, aJ, r, aK, K, L, s, N, O, aL int32
	var aM, t, aN, aO, u, P, aP, aQ, v, Q, aR, aS, w, R, S, e int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, f, c, x, aT int32
	var g, y, af, z, ag, aU, A, B, ah, ai, aV, aj, ak, al, C, D int32
	var E, am, an, ao, h, i, aW, aX, ap, aq, ar, as, aY, aZ, at, au int32
	var av, aw, a0, a1, ax, ay, a2, a3, a4, az int32
	aA = m.G0
	k = aA - 288
	m.G0 = k
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	l = 0
	for {
		d = l + k
		j = l + aC
		F = 128
		aD = *(*int32)(unsafe.Add(a, uint32(j+F)))
		o = -64
		aE = int32(*(*int16)(unsafe.Add(a, uint32(b-o))))
		p = aD * aE
		aF = *(*int32)(unsafe.Add(a, uint32(j-o)))
		n = 32
		aG = int32(*(*int16)(unsafe.Add(a, uint32(b+n))))
		q = aF * aG
		G = (p + q) * 10887
		H = p * 2012
		aH = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		aI = *(*int32)(unsafe.Add(a, uint32(j)))
		I = aH*aI<<13 | 1024
		J = 192
		aJ = *(*int32)(unsafe.Add(a, uint32(j+J)))
		r = 96
		aK = int32(*(*int16)(unsafe.Add(a, uint32(b+r))))
		K = aJ * aK
		L = 5793
		s = I + K*L
		N = G - H + s
		O = 160
		aL = *(*int32)(unsafe.Add(a, uint32(j+O)))
		aM = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		t = aL * aM
		aN = *(*int32)(unsafe.Add(a, uint32(j+n)))
		aO = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		u = aN * aO
		P = (t + u) * 7447
		aP = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
		aQ = *(*int32)(unsafe.Add(a, uint32(j+r)))
		v = aP * aQ * -10033
		Q = 224
		aR = *(*int32)(unsafe.Add(a, uint32(j+Q)))
		aS = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
		w = aR * aS
		R = (w + u) * 3962
		S = P - v + R
		e = 11
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (N - S) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (N + S) >> (uint(e) % 32)
		T = -11586
		U = K*T + I
		V = q - p
		W = U + V*L
		X = (u - (w + t)) * 10033
		*(*int32)(unsafe.Add(a, uint32(d+Q))) = (W - X) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+n))) = (X + W) >> (uint(e) % 32)
		Y = (t - w) * 11409
		Z = v - Y + P
		aa = q * 8875
		ab = aa + (s - G)
		*(*int32)(unsafe.Add(a, uint32(d-o))) = (Z + ab) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+J))) = (ab - Z) >> (uint(e) % 32)
		ac = Y + v + R
		ad = s - aa + H
		*(*int32)(unsafe.Add(a, uint32(d+r))) = (ac + ad) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+O))) = (ad - ac) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+F))) = (U + V*T) >> (uint(e) % 32)
		ae = l + 4
		if ae != n {
			b = b + 2
			l = ae
			continue
		}
		break
		break
	}
	f = aB + 128
	c = k
	x = 0
	for {
		aT = *(*int32)(unsafe.Add(a, uint32(l3+x)))
		g = aT + l4
		y = *(*int32)(unsafe.Add(a, uint32(c+20)))
		af = 4
		z = *(*int32)(unsafe.Add(a, uint32(c+af)))
		ag = (y + z) * 7447
		aU = *(*int32)(unsafe.Add(a, uint32(c+12)))
		A = aU * -10033
		B = *(*int32)(unsafe.Add(a, uint32(c+28)))
		ah = (B + z) * 3962
		ai = ag - A + ah
		aV = *(*int32)(unsafe.Add(a, uint32(c)))
		aj = aV<<13 + 131072
		ak = *(*int32)(unsafe.Add(a, uint32(c+24)))
		al = 5793
		C = aj + ak*al
		D = *(*int32)(unsafe.Add(a, uint32(c+16)))
		E = *(*int32)(unsafe.Add(a, uint32(c+8)))
		am = (D + E) * 10887
		an = D * 2012
		ao = C + (am - an)
		h = 18
		i = 1023
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(ai+ao)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aW)
		aX = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(ao-ai)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aX)
		ap = (z - (y + B)) * 10033
		aq = ak*-11586 + aj
		ar = E - D
		as = aq + ar*al
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(ap+as)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aY)
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(as-ap)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(aZ)
		at = (y - B) * 11409
		au = A - at + ag
		av = E * 8875
		aw = av + (C - am)
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(au+aw)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(a0)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(aw-au)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(a1)
		ax = at + A + ah
		ay = C - av + an
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(ax+ay)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(a2)
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(ay-ax)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(a3)
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(aq+ar*268423870)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(a4)
		az = x + af
		if az != 36 {
			c = c + 32
			x = az
			continue
		}
		break
		break
	}
	m.G0 = k + 288
	return
}
func Fn25749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ay, f, k, az, aA, aB, P, aC, aD, p, aE, aF, Q, R, S, aG int32
	var z, u, T, l, c, aH, aI, aJ, aK, U, b, g, aL, aM, aN, A int32
	var aO, aP, aQ, aR, aS, B, aT, aU, d, aV, q, aW, aX, h, aY, aZ int32
	var e, a0, a1, a2, a3, v, a4, V, a5, W, X, C, Y, Z, a6, D int32
	var aa, ab, a7, ac, a8, ad, a9, ba, w, x, bb, E, ae, F, af, ag int32
	var bc, r, ah, G, bd, ai, n, H, be, aj, I, bf, bg, ak, y, al int32
	var am, J, bh, o, K, i, bi, bj, bk, L, bl, bm, bn, bo, bp, N int32
	var bq, br, s, bs, bt, j, bu, bv, bw, bx, O, an, ao, by, bz, bA int32
	var ap, bB, bC, aq, bD, bE, ar, as, bF, t, at, au, bG, bH, bI, bJ int32
	var bK, bL, bM, av, aw, ax int32
	_, _ = aC, bK
	ay = m.G0
	f = ay - 16
	m.G0 = f
	k = Fn25472(m, 32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	aA = Fn26545(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	aC = Fn27066(m, k+8, 15819, P, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	p = l0 + 52
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE <= 0 {
		goto l
	}
	t = k
	at = p
	au = f
m:
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn26546(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn25474(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn27067(m, t+8)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn24939(m, t)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	av = at
	aw = au
n:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	ax = aw
o:
	m.G0 = ax + 16
	return
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	av = l0 + 52
	aw = f
	goto n
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = 0
	R = 1
	S = Fn26387(m, aF, Q, R, R, Q, f+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 <= S {
		goto p
	}
q:
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ap = 1
	bB = Fn26550(m, bA, ap, ap, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bB
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	Fn26546(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bF <= as {
		ax = f
		goto o
	}
	t = ar
	at = p
	au = f
	goto m
p:
	z = 0
	u = S
r:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if T != 1 {
		goto s
	}
t:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = 1
	an = u + O
	ao = Fn26387(m, bx, an, O, O, 0, f+12)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if 0 <= ao {
		z = an
		u = ao
		goto r
	}
	goto q
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = T & 65535
	if c == 1 {
		goto c
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(aH) <= uint32(c) {
		goto u
	}
v:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if base.B2i32(uint32(aJ) <= uint32(c))&base.B2i32(uint32(c) < uint32(aK)) != 0 {
		goto c
	}
	if u < z {
		goto c
	}
	if uint32(c) < 64512 {
		goto w
	}
	U = -2147483648
x:
	b = z
y:
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1114112 <= uint32(b) {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if aM <= b {
		goto A
	}
	A = int32(uint32(b) >> 4)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g+A)+52)))
	if aO == 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	B = 2
	aT = *(*int32)(unsafe.Add(a, uint32(aS+A<<(uint(B)%32))))
	aU = *(*int32)(unsafe.Add(a, uint32(aR+aT<<(uint(B)%32)+b&15<<(uint(B)%32))))
	d = aU
d:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(aV) <= uint32(c) {
		goto C
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(c) < uint32(q) {
		goto D
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(c) < uint32(aW) {
		goto g
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(aX) <= uint32(c) {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	e = b + int32(uint32(c)>>3) - aZ
	if uint32(e) <= 65535 {
		goto E
	}
	if uint32(e) <= 1114111 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	w = ba - 1
	x = q
e:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(aY+w<<1))))
	E = e
	ae = x
	F = bb
G:
	af = 65535
	ag = F & af
	if uint32(ag) <= uint32(ae&af) {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = bc + F&65534
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	G = ah & 31
	if E != b {
		n = d
		goto h
	}
	if ah&128 == 0 {
		n = d
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r-2))))
	if bd != 0 {
		goto I
	}
	ai = d
J:
	n = ai
h:
	if G == 0 {
		j = n
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if H&64512 == 55296 {
		goto K
	}
	aj = H
	I = 1
L:
	Fn25769(m, l, b, aj, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(ag) < uint32(bg) {
		j = n
		goto b
	}
	if uint32(G) <= uint32(I) {
		j = n
		goto b
	}
	ak = r + 2
	y = I
M:
	al = 1
	am = y + al
	J = int32(*(*uint16)(unsafe.Add(a, uint32(ak+y<<(uint(al)%32)))))
	if J&64512 != 55296 {
		goto N
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ak+am<<1))))
	o = bh + J<<10 - 56613888
	K = y + 2
O:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1114112 <= uint32(o) {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if bj <= o {
		goto Q
	}
	L = int32(uint32(o) >> 4)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+L)+52)))
	if bl == 0 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	N = 2
	bq = *(*int32)(unsafe.Add(a, uint32(bp+L<<(uint(N)%32))))
	br = *(*int32)(unsafe.Add(a, uint32(bo+bq<<(uint(N)%32)+o&15<<(uint(N)%32))))
	s = br
f:
	if 0 <= s {
		goto S
	}
i:
	if K < G {
		y = K
		goto M
	}
	j = n
b:
	if d == j {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn26548(m, bu, b, j, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
j:
	if u != b {
		b = b + 1
		goto y
	}
c:
	goto t
u:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(c) < uint32(aI) {
		goto c
	}
	goto v
w:
	U = -1073741824
	goto x
z:
	aL = *(*int32)(unsafe.Add(a, uint32(g+36)))
	d = aL
	goto d
A:
	aN = *(*int32)(unsafe.Add(a, uint32(g+44)))
	d = aN
	goto d
B:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+A<<2)))
	d = aQ
	goto d
H:
	Fn25769(m, l, b, E, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto j
C:
	j = d | U
	goto b
D:
	j = d | 1073741824
	goto b
g:
	E = b
	ae = q
	F = c
	goto G
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0+int32(uint32(e)>>5)&134217726))))
	w = a1 + e&63
	x = q
	goto e
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a2 <= e {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	if a4 != 0 {
		goto U
	}
	V = 2040
V:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(v+e>>14<<1+V))))
	W = int32(*(*int16)(unsafe.Add(a, uint32(v+int32(uint32(e)>>8)&62+a5<<1))))
	X = W & 65535
	C = int32(uint32(e) >> 4)
	Y = C & 31
	if 0 <= W {
		goto W
	}
	D = 1
	aa = 2
	ab = v + X&32767<<(uint(D)%32) + C&24<<(uint(D)%32) + int32(uint32(Y)>>(uint(aa)%32))&6
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	ac = C & 7 << (uint(D) % 32)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ab+ac)+2)))
	ad = a7<<(uint(ac+aa)%32)&196608 | a8
X:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	w = ad + e&15
	x = a9
	goto e
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	w = a3 - 2
	x = q
	goto e
U:
	V = 128
	goto V
W:
	Z = 1
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(v+Y<<(uint(Z)%32)+X<<(uint(Z)%32)))))
	ad = a6
	goto X
I:
	ai = d | -2147483648
	goto J
K:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	aj = be + H<<10 - 56613888
	I = 2
	goto L
N:
	o = J
	K = am
	goto O
P:
	bi = *(*int32)(unsafe.Add(a, uint32(i+36)))
	s = bi
	goto f
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(i+44)))
	s = bk
	goto f
R:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+L<<2)))
	s = bn
	goto f
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn26548(m, bs, o, s|-2147483648, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn26100(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, af, d, C, ag, D, e, E, ah, F, G, f, g, ai, h, H int32
	var aj, I, i, J, ak, K, L, j, k, al, l, N, am, O, n, an int32
	var o, P, ao, Q, p, R, ap, S, T, q, r, aq, s, U, ar, V int32
	var t, W, as, X, Y, u, v, at, w, Z, au, aa, x, av, y, ab int32
	var aw, ac, z, ax, A, ad, ay, ae, B, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c == 122 {
		a = 1
		goto a
	}
	if c == 101 {
		goto c
	}
	if 97 <= base.I32_extend8_s(c) {
		goto d
	}
	switch c - 65 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	case 7:
		goto g
	case 11:
		goto h
	case 13:
		goto i
	case 19:
		goto j
	}
b:
	a = 1
a:
	return a
c:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if af&223 != 76 {
		goto b
	}
	d = 4
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if C&223 == 76 {
		goto k
	}
	D = C
l:
	e = D & 255
	if e == 0 {
		a = d
		goto a
	}
	if e == 45 {
		a = d
		goto a
	}
	if e != 95 {
		goto b
	}
	a = d
	goto a
k:
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	D = ag
	goto l
d:
	switch c - 97 {
	case 0:
		goto m
	default:
		goto b
	case 7:
	case 11:
		goto n
	case 13:
		goto o
	case 19:
		goto p
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if an&223 != 89 {
		goto b
	}
	o = 6
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if P&223 == 69 {
		goto q
	}
	Q = P
r:
	p = Q & 255
	if p == 0 {
		a = o
		goto a
	}
	if p == 45 {
		a = o
		goto a
	}
	if p != 95 {
		goto b
	}
	a = o
	goto a
o:
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if al&223 != 76 {
		goto b
	}
	l = 5
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if N&223 == 68 {
		goto s
	}
	O = N
t:
	n = O & 255
	if n == 0 {
		a = l
		goto a
	}
	if n == 45 {
		a = l
		goto a
	}
	if n != 95 {
		goto b
	}
	a = l
	goto a
n:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if J&223 != 73 {
		goto u
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	K = ak
	L = l0 + 3
v:
	if K&223 != 84 {
		goto b
	}
	j = 3
	k = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if k == 0 {
		a = j
		goto a
	}
	if k == 45 {
		a = j
		goto a
	}
	if k != 95 {
		goto b
	}
	a = j
	goto a
m:
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if ai&223 != 90 {
		goto b
	}
	h = 2
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if H&223 == 69 {
		goto w
	}
	I = H
x:
	i = I & 255
	if i == 0 {
		a = h
		goto a
	}
	if i == 45 {
		a = h
		goto a
	}
	if i != 95 {
		goto b
	}
	a = h
	goto a
p:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if E&223 != 85 {
		goto y
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	F = ah
	G = l0 + 3
z:
	if F&223 != 82 {
		goto b
	}
	f = 2
	g = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if g == 0 {
		a = f
		goto a
	}
	if g == 45 {
		a = f
		goto a
	}
	if g != 95 {
		goto b
	}
	a = f
	goto a
y:
	F = E
	G = l0 + 2
	goto z
w:
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	I = aj
	goto x
u:
	K = J
	L = l0 + 2
	goto v
s:
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	O = am
	goto t
q:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	Q = ao
	goto r
g:
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if ax&223 != 89 {
		goto b
	}
	A = 6
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if ad&223 == 69 {
		goto A
	}
	ae = ad
B:
	B = ae & 255
	if B == 0 {
		a = A
		goto a
	}
	if B == 45 {
		a = A
		goto a
	}
	if B == 95 {
		a = A
		goto a
	}
	goto b
i:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if av&223 != 76 {
		goto b
	}
	y = 5
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if ab&223 == 68 {
		goto C
	}
	ac = ab
D:
	z = ac & 255
	if z == 0 {
		a = y
		goto a
	}
	if z == 45 {
		a = y
		goto a
	}
	if z != 95 {
		goto b
	}
	a = y
	goto a
f:
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if at&223 != 76 {
		goto b
	}
	w = 4
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if Z&223 == 76 {
		goto E
	}
	aa = Z
F:
	x = aa & 255
	if x == 0 {
		a = w
		goto a
	}
	if x == 45 {
		a = w
		goto a
	}
	if x != 95 {
		goto b
	}
	a = w
	goto a
h:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if W&223 != 73 {
		goto G
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	X = as
	Y = l0 + 3
H:
	if X&223 != 84 {
		goto b
	}
	u = 3
	v = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if v == 0 {
		a = u
		goto a
	}
	if v == 45 {
		a = u
		goto a
	}
	if v != 95 {
		goto b
	}
	a = u
	goto a
e:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if aq&223 != 90 {
		goto b
	}
	s = 2
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if U&223 == 69 {
		goto I
	}
	V = U
J:
	t = V & 255
	if t == 0 {
		a = s
		goto a
	}
	if t == 45 {
		a = s
		goto a
	}
	if t != 95 {
		goto b
	}
	a = s
	goto a
j:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if R&223 != 85 {
		goto K
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	S = ap
	T = l0 + 3
L:
	if S&223 != 82 {
		goto b
	}
	q = 2
	r = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if r == 0 {
		a = q
		goto a
	}
	if r == 45 {
		a = q
		goto a
	}
	if r != 95 {
		goto b
	}
	a = q
	goto a
K:
	S = R
	T = l0 + 2
	goto L
I:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	V = ar
	goto J
G:
	X = W
	Y = l0 + 2
	goto H
E:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	aa = au
	goto F
C:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	ac = aw
	goto D
A:
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	ae = ay
	goto B
}
func Fn26575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c4, b, Q, c5, ba, bb, R, r, bc, bd, be, bf, S, T, c6, U int32
	var bg, V, W, l, bh, j, bi, bj, n, e, bk, bl, X, bm, s, c7 int32
	var Y, c8, bn, bo, bp, t, Z, aa, bq, br, ab, ac, bs, bt, bu, u int32
	var ad, bv, c9, bw, ae, af, bx, by, ag, bz, bA, bB, v, ah, w, bC int32
	var ai, bD, aj, bE, da, ak, db, dc, dd, bF, f, x, bG, al, de, df int32
	var dg, dh, bH, di, o, bI, dj, dk, k, bJ, bK, am, g, bL, bM, an int32
	var bN, y, dl, ao, dm, bO, bP, bQ, z, ap, aq, bR, bS, ar, as, bT int32
	var bU, bV, A, at, bW, dn, bX, au, av, bY, bZ, aw, b0, b1, b2, B int32
	var ax, C, b3, ay, b4, az, b5, do, aA, dp, dq, dr, b6, d, aB, b7 int32
	var p, b8, D, ds, dt, q, b9, ca, cb, cc, cd, aC, h, ce, cf, aD int32
	var cg, E, du, aE, dv, ch, ci, cj, F, aF, aG, ck, cl, aH, aI, cm int32
	var cn, co, G, aJ, cp, dw, cq, aK, aL, cr, cs, aM, ct, cu, cv, H int32
	var aN, I, cw, aO, cx, aP, cy, dx, aQ, dy, dz, dA, cz, aR, cA, aS int32
	var cB, dB, dC, J, aT, cC, dD, cD, cE, aU, cF, aV, i, cG, cH, aW int32
	var cI, K, dE, aX, dF, cJ, cK, cL, L, aY, aZ, cM, cN, a0, a1, cO int32
	var cP, cQ, N, a2, cR, dG, cS, a3, a4, cT, cU, a5, cV, cW, cX, O int32
	var a6, P, cY, a7, cZ, a8, c0, dH, a9, c1, dI, dJ, c2, c3, c int32
	_ = c6
	c4 = m.G0
	b = c4 - 208
	m.G0 = b
	Q = int32(uint32(l1) >> 5)
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = l0 + c5
	bb = ba + 2
	R = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if uint32(R) <= 1 {
		goto v
	}
	r = Q & 65535
	bc = R
	bd = 0
	be = 0
	bf = R
w:
	S = int32(uint32(bd+bf) >> 1)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(bb+S*6))))
	c6 = base.B2i32(uint32(r) < uint32(T))
	if uint32(r) < uint32(T) {
		goto x
	}
	U = bc
y:
	bg = U & 65535
	if uint32(r) < uint32(T) {
		goto z
	}
	V = S
A:
	W = V & 65535
	if W < bg-1 {
		bc = U
		bd = W
		be = V
		bf = bg
		goto w
	}
	l = r
	bh = W * 6
B:
	j = bh + bb
	if l5 != 2 {
		goto C
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(bi) <= uint32(l) {
		goto D
	}
	bj = bi << 5
	if bj < l2 {
		goto E
	}
	n = l2
F:
	if l3 == 0 {
		f = n
		goto d
	}
	if n <= l1 {
		f = n
		goto d
	}
	e = l1
G:
	if e < 64976 {
		goto k
	}
	bk = 30
	if uint32(e) < 65008 {
		s = bk
		goto f
	}
	if 1114111 < uint32(e) {
		goto k
	}
	bl = 65534
	if e&bl == bl {
		s = bk
		goto f
	}
k:
	X = Fn26108(m, e)
	a = m.M
	if X == 18 {
		goto H
	}
	if 32 < uint32(X) {
		Y = 8641315
		goto I
	}
	s = X
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[179])))
	Y = c7
I:
	c8 = 60
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c8)
	bn = b + 1
	bo = 199
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bp != 0 {
		goto J
	}
	u = bn
	ad = bo
	bv = 3
K:
	if ad&65535 != 0 {
		goto L
	}
	ae = u
	af = 0
M:
	if e != 0 {
		goto N
	}
	v = 4
O:
	if af&65535 == 0 {
		goto l
	}
	ah = e
	w = v
	bC = af
P:
	ai = ah & 15
	if uint32(ai) < 10 {
		goto Q
	}
	bD = ai + 55
R:
	*(*uint8)(unsafe.Add(a, uint32(w+(ae-1)))) = uint8(bD)
	aj = bC - 1
	bE = ah >> 4
	if base.B2i32(bE == 0)&base.B2i32(w < 2) != 0 {
		goto S
	}
	if aj&65535 != 0 {
		ah = bE
		w = w - 1
		bC = aj
		goto P
	}
S:
	if aj&65535 == 0 {
		goto l
	}
	da = 62
	*(*uint8)(unsafe.Add(a, uint32(ae+v))) = uint8(da)
l:
	ak = (v + bv) & 65535
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ak))) = uint8(db)
	if ak != 0 {
		goto T
	}
U:
	bF = e + 1
	if n != bF {
		e = bF
		goto G
	}
	f = n
d:
	x = l2 - 1
	bG = int32(uint32(x) >> 5)
	al = bG & 65535
	if al == l {
		goto V
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = l0 + dh
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	o = bH + di*6 + 2
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bI == l {
		goto W
	}
	if uint32(l) <= uint32(bI) {
		d = j
		goto b
	}
	k = j + 6
	if uint32(o) <= uint32(k) {
		d = k
		goto b
	}
	if l5 != 2 {
		d = k
		goto b
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(bJ) <= uint32(l) {
		d = k
		goto b
	}
	if l3 == 0 {
		d = k
		goto b
	}
	bK = bJ << 5
	if bK < l2 {
		goto X
	}
	am = l2
Y:
	if am <= f {
		d = k
		goto b
	}
	g = f
Z:
	if g < 64976 {
		goto m
	}
	bL = 30
	if uint32(g) < 65008 {
		y = bL
		goto g
	}
	if 1114111 < uint32(g) {
		goto m
	}
	bM = 65534
	if g&bM == bM {
		y = bL
		goto g
	}
m:
	an = Fn26108(m, g)
	a = m.M
	if an == 18 {
		goto aa
	}
	if 32 < uint32(an) {
		ao = 8641315
		goto ab
	}
	y = an
g:
	dl = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[179])))
	ao = dl
ab:
	dm = 60
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dm)
	bO = b + 1
	bP = 199
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bQ != 0 {
		goto ac
	}
	A = bO
	at = bP
	bW = 3
ad:
	if at&65535 != 0 {
		goto ae
	}
	au = A
	av = 0
af:
	if g != 0 {
		goto ag
	}
	B = 4
ah:
	if av&65535 == 0 {
		goto n
	}
	ax = g
	C = B
	b3 = av
ai:
	ay = ax & 15
	if uint32(ay) < 10 {
		goto aj
	}
	b4 = ay + 55
ak:
	*(*uint8)(unsafe.Add(a, uint32(C+(au-1)))) = uint8(b4)
	az = b3 - 1
	b5 = ax >> 4
	if base.B2i32(b5 == 0)&base.B2i32(C < 2) != 0 {
		goto al
	}
	if az&65535 != 0 {
		ax = b5
		C = C - 1
		b3 = az
		goto ai
	}
al:
	if az&65535 == 0 {
		goto n
	}
	do = 62
	*(*uint8)(unsafe.Add(a, uint32(au+B))) = uint8(do)
n:
	aA = (B + bW) & 65535
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aA))) = uint8(dp)
	if aA != 0 {
		goto am
	}
an:
	b6 = g + 1
	if am != b6 {
		g = b6
		goto Z
	}
	d = k
b:
	if uint32(o) <= uint32(d) {
		J = f
		aT = d
		goto h
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(aB) < uint32(al) {
		goto ao
	}
	cA = f
	aS = d
	cB = aB
ap:
	if cB != bG&65535 {
		J = cA
		aT = aS
		goto h
	}
	dB = Fn26576(m, l0, aS, x&-32, x, l3, l4, l5)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto c
	}
	c = dB
a:
	m.G0 = b + 208
	return c
v:
	l = Q & 65535
	bh = 0
	goto B
x:
	U = S
	goto y
z:
	V = be
	goto A
o:
	if l3 == 0 {
		goto aq
	}
	cF = 1114112
	if cF <= l2 {
		goto ar
	}
	aV = l2
as:
	if aV <= aU {
		goto at
	}
	i = aU
au:
	if i < 64976 {
		goto p
	}
	cG = 30
	if uint32(i) < 65008 {
		K = cG
		goto i
	}
	if 1114111 < uint32(i) {
		goto p
	}
	cH = 65534
	if i&cH == cH {
		K = cG
		goto i
	}
p:
	aW = Fn26108(m, i)
	a = m.M
	if aW == 18 {
		goto av
	}
	if 32 < uint32(aW) {
		aX = 8641315
		goto aw
	}
	K = aW
i:
	dE = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[179])))
	aX = dE
aw:
	dF = 60
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dF)
	cJ = b + 1
	cK = 199
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cL != 0 {
		goto ax
	}
	N = cJ
	a2 = cK
	cR = 3
ay:
	if a2&65535 != 0 {
		goto az
	}
	a3 = N
	a4 = 0
aA:
	if i != 0 {
		goto aB
	}
	O = 4
aC:
	if a4&65535 == 0 {
		goto q
	}
	a6 = i
	P = O
	cY = a4
aD:
	a7 = a6 & 15
	if uint32(a7) < 10 {
		goto aE
	}
	cZ = a7 + 55
aF:
	*(*uint8)(unsafe.Add(a, uint32(P+(a3-1)))) = uint8(cZ)
	a8 = cY - 1
	c0 = a6 >> 4
	if base.B2i32(c0 == 0)&base.B2i32(P < 2) != 0 {
		goto aG
	}
	if a8&65535 != 0 {
		a6 = c0
		P = P - 1
		cY = a8
		goto aD
	}
aG:
	if a8&65535 == 0 {
		goto q
	}
	dH = 62
	*(*uint8)(unsafe.Add(a, uint32(a3+O))) = uint8(dH)
q:
	a9 = (O + cR) & 65535
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b+a9))) = uint8(c1)
	if a9 == c1 {
		goto r
	}
	dI = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, i, 2, b, a9)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto c
	}
	if dI != 0 {
		goto r
	}
	c = 0
	goto a
aH:
	c = 0
	goto a
C:
	f = l1
	goto d
D:
	f = l1
	goto d
E:
	n = bj
	goto F
H:
	if e&-1024 == 55296 {
		goto aI
	}
	bm = 32
aJ:
	s = bm
	goto f
aI:
	bm = 31
	goto aJ
J:
	t = bn
	Z = bo
	aa = 1
	bq = bp
aK:
	if Z&65535 != 0 {
		goto aL
	}
	ab = t
	ac = 0
aM:
	bs = 1
	bt = aa + bs
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bt&65535-bs))))
	if bu != 0 {
		t = ab
		Z = ac
		aa = bt
		bq = bu
		goto aK
	}
	u = ab
	ad = ac
	bv = aa + 3
	goto K
aL:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bq)
	br = 1
	ab = t + br
	ac = Z - br
	goto aM
L:
	c9 = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c9)
	bw = 1
	ae = u + bw
	af = ad - bw
	goto M
N:
	bx = 0
	by = e
aN:
	ag = bx + 1
	bz = by >> 4
	if bz != 0 {
		bx = ag
		by = bz
		goto aN
	}
	bA = 4
	if uint32(ag) <= uint32(bA) {
		goto aO
	}
	bB = ag
aP:
	v = bB
	goto O
aO:
	bB = bA
	goto aP
Q:
	bD = ai | 48
	goto R
T:
	dc = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, e, 2, b, ak)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto c
	}
	if dc == 0 {
		goto aH
	}
	goto U
c:
	return 0
aQ:
	if l5 == 2 {
		aU = f
		goto o
	}
	c = 1
	goto a
V:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if de != Q&65535 {
		goto aQ
	}
	df = Fn26576(m, l0, j, f, x, l3, l4, l5)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	c = df
	goto a
aR:
	d = j + 6
	goto b
W:
	if f&31 == 0 {
		d = j
		goto b
	}
	dj = Fn26576(m, l0, j, f, l<<5|31, l3, l4, l5)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	if dj != 0 {
		goto aR
	}
	c = 0
	goto a
X:
	am = bK
	goto Y
aS:
	c = 0
	goto a
aa:
	if g&-1024 == 55296 {
		goto aT
	}
	bN = 32
aU:
	y = bN
	goto g
aT:
	bN = 31
	goto aU
ac:
	z = bO
	ap = bP
	aq = 1
	bR = bQ
aV:
	if ap&65535 != 0 {
		goto aW
	}
	ar = z
	as = 0
aX:
	bT = 1
	bU = aq + bT
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bU&65535-bT))))
	if bV != 0 {
		z = ar
		ap = as
		aq = bU
		bR = bV
		goto aV
	}
	A = ar
	at = as
	bW = aq + 3
	goto ad
aW:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bR)
	bS = 1
	ar = z + bS
	as = ap - bS
	goto aX
ae:
	dn = 45
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(dn)
	bX = 1
	au = A + bX
	av = at - bX
	goto af
ag:
	bY = 0
	bZ = g
aY:
	aw = bY + 1
	b0 = bZ >> 4
	if b0 != 0 {
		bY = aw
		bZ = b0
		goto aY
	}
	b1 = 4
	if uint32(aw) <= uint32(b1) {
		goto aZ
	}
	b2 = aw
a0:
	B = b2
	goto ah
aZ:
	b2 = b1
	goto a0
aj:
	b4 = ay | 48
	goto ak
am:
	dq = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, g, 2, b, aA)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto c
	}
	if dq == 0 {
		goto aS
	}
	goto an
h:
	cC = 1
	if l5 != 2 {
		c = cC
		goto a
	}
	if aT != o {
		c = cC
		goto a
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(o-6))))
	cD = dD<<5 + 32
	if J < cD {
		goto a1
	}
	cE = J
a2:
	aU = cE
	goto o
ao:
	b7 = 0
	p = d
	b8 = aB
a3:
	D = b8 << 5
	ds = Fn26576(m, l0, p, D, D|31, l3, l4, l5)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	if ds == 0 {
		c = b7
		goto a
	}
	q = p + 6
	if uint32(o) <= uint32(q) {
		J = D
		aT = q
		goto h
	}
	if l5 != 2 {
		goto e
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32(b9) <= uint32(ca+1) {
		goto e
	}
	if l3 == 0 {
		goto e
	}
	cb = 5
	cc = ca<<(uint(cb)%32) + 32
	cd = b9 << (uint(cb) % 32)
	if cd < l2 {
		goto a4
	}
	aC = l2
a5:
	if aC <= cc {
		goto e
	}
	h = cc
a6:
	if h < 64976 {
		goto s
	}
	ce = 30
	if uint32(h) < 65008 {
		E = ce
		goto j
	}
	if 1114111 < uint32(h) {
		goto s
	}
	cf = 65534
	if h&cf == cf {
		E = ce
		goto j
	}
s:
	aD = Fn26108(m, h)
	a = m.M
	if aD == 18 {
		goto a7
	}
	if 32 < uint32(aD) {
		aE = 8641315
		goto a8
	}
	E = aD
j:
	du = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[179])))
	aE = du
a8:
	dv = 60
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dv)
	ch = b + 1
	ci = 199
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if cj != 0 {
		goto a9
	}
	G = ch
	aJ = ci
	cp = 3
ba:
	if aJ&65535 != 0 {
		goto bb
	}
	aK = G
	aL = 0
bc:
	if h != 0 {
		goto bd
	}
	H = 4
be:
	if aL&65535 == 0 {
		goto t
	}
	aN = h
	I = H
	cw = aL
bf:
	aO = aN & 15
	if uint32(aO) < 10 {
		goto bg
	}
	cx = aO + 55
bh:
	*(*uint8)(unsafe.Add(a, uint32(I+(aK-1)))) = uint8(cx)
	aP = cw - 1
	cy = aN >> 4
	if base.B2i32(cy == 0)&base.B2i32(I < 2) != 0 {
		goto bi
	}
	if aP&65535 != 0 {
		aN = cy
		I = I - 1
		cw = aP
		goto bf
	}
bi:
	if aP&65535 == 0 {
		goto t
	}
	dx = 62
	*(*uint8)(unsafe.Add(a, uint32(aK+H))) = uint8(dx)
t:
	aQ = (H + cp) & 65535
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aQ))) = uint8(dy)
	if aQ != 0 {
		goto bj
	}
bk:
	cz = h + 1
	if aC != cz {
		h = cz
		goto a6
	}
e:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(aR) < uint32(al) {
		p = q
		b8 = aR
		goto a3
	}
	cA = D
	aS = q
	cB = aR
	goto ap
a4:
	aC = cd
	goto a5
a7:
	if h&-1024 == 55296 {
		goto bl
	}
	cg = 32
bm:
	E = cg
	goto j
bl:
	cg = 31
	goto bm
a9:
	F = ch
	aF = ci
	aG = 1
	ck = cj
bn:
	if aF&65535 != 0 {
		goto bo
	}
	aH = F
	aI = 0
bp:
	cm = 1
	cn = aG + cm
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cn&65535-cm))))
	if co != 0 {
		F = aH
		aF = aI
		aG = cn
		ck = co
		goto bn
	}
	G = aH
	aJ = aI
	cp = aG + 3
	goto ba
bo:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ck)
	cl = 1
	aH = F + cl
	aI = aF - cl
	goto bp
bb:
	dw = 45
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(dw)
	cq = 1
	aK = G + cq
	aL = aJ - cq
	goto bc
bd:
	cr = 0
	cs = h
bq:
	aM = cr + 1
	ct = cs >> 4
	if ct != 0 {
		cr = aM
		cs = ct
		goto bq
	}
	cu = 4
	if uint32(aM) <= uint32(cu) {
		goto br
	}
	cv = aM
bs:
	H = cv
	goto be
br:
	cv = cu
	goto bs
bg:
	cx = aO | 48
	goto bh
bj:
	dz = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, h, 2, b, aQ)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto c
	}
	if dz == 0 {
		c = b7
		goto a
	}
	goto bk
a1:
	cE = cD
	goto a2
aq:
	c = 1
	goto a
ar:
	aV = cF
	goto as
at:
	c = 1
	goto a
u:
	c = c2
	goto a
av:
	if i&-1024 == 55296 {
		goto bt
	}
	cI = 32
bu:
	K = cI
	goto i
bt:
	cI = 31
	goto bu
ax:
	L = cJ
	aY = cK
	aZ = 1
	cM = cL
bv:
	if aY&65535 != 0 {
		goto bw
	}
	a0 = L
	a1 = 0
bx:
	cO = 1
	cP = aZ + cO
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cP&65535-cO))))
	if cQ != 0 {
		L = a0
		aY = a1
		aZ = cP
		cM = cQ
		goto bv
	}
	N = a0
	a2 = a1
	cR = aZ + 3
	goto ay
bw:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cM)
	cN = 1
	a0 = L + cN
	a1 = aY - cN
	goto bx
az:
	dG = 45
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(dG)
	cS = 1
	a3 = N + cS
	a4 = a2 - cS
	goto aA
aB:
	cT = 0
	cU = i
by:
	a5 = cT + 1
	cV = cU >> 4
	if cV != 0 {
		cT = a5
		cU = cV
		goto by
	}
	cW = 4
	if uint32(a5) <= uint32(cW) {
		goto bz
	}
	cX = a5
bA:
	O = cX
	goto aC
bz:
	cX = cW
	goto bA
aE:
	cZ = a7 | 48
	goto aF
r:
	c2 = 1
	c3 = i + c2
	if aV != c3 {
		i = c3
		goto au
	}
	goto u
	goto u
}
func Fn27042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, B, ad, ae, C, aC, aD, aE, aF, aG, f, u, v, af, D, aH int32
	var l, aI, ag, g, b, n, w, R, o, E, aJ, aK, aL, F, ah, ai int32
	var aj, ak, x, h, aM, aN, al, am, an, S, i, d, y, T, G, aO int32
	var aP, ao, aQ, p, H, q, U, I, V, aR, aS, ap, W, aT, aU, aV int32
	var J, K, aq, ar, aW, aX, X, L, N, O, P, as, at, au, av, aw int32
	var j, c, k, z, A, ax, r, e, s, Q, ay, az, aY, aZ, aA, a0 int32
	var a1, a2, Y, Z, a3, aB, a4, a5, aa, ab, ac, a6, a7 int32
	_ = a6
	t = 0
	if l4 == t {
		goto b
	}
	if l3 != 0 {
		goto l
	}
	B = 18268
m:
	ad = base.B2i32(l1 < l2)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if C == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181])))
	f = t
	u = aF
	v = aG
	af = C + 144128
o:
	D = *(*int32)(unsafe.Add(a, uint32(af)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l5, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if l2 <= l1 {
		goto p
	}
	if ae <= l1 {
		goto q
	}
	ag = -1
	g = l1
	b = l1
	n = t
	w = ag
	R = ag
r:
	o = b + 2048
	if l2 < o {
		goto s
	}
	E = o
t:
	if b <= 65535 {
		goto u
	}
	if f != 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+int32(uint32(b)>>9)&8388604)))
	F = aL
w:
	if F != R {
		x = E
		h = F
		goto c
	}
	if b-g <= 2047 {
		x = E
		h = F
		goto c
	}
	j = g
	c = o
	k = n
	z = w
	A = R
d:
	ax = base.B2i32(c < l2)
	if l2 <= c {
		r = j
		e = c
		s = k
		Q = ax
		goto e
	}
	if c < ae {
		g = j
		b = c
		n = k
		w = z
		R = A
		goto r
	}
	r = j
	e = c
	s = k
	Q = ax
e:
	if Q == 0 {
		goto x
	}
	if f != 0 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[182])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[183])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+a1<<2-16)))
	Y = a2
f:
	Z = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l5, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if Z != s {
		goto z
	}
	aB = l2
A:
	aa = aB
	ab = s
	ac = r
g:
	a6 = m.T0[l4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, ac, aa-1, ab)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	return
l:
	B = l3
	goto m
n:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aE
	u = aC
	v = aD
	af = l0 + 8
	goto o
a:
	return
p:
	r = l1
	e = l1
	s = t
	Q = ad
	goto e
q:
	r = l1
	e = l1
	s = t
	Q = ad
	goto e
s:
	E = l2
	goto t
c:
	if h == v {
		goto B
	}
	al = 5
	am = 63
	an = int32(uint32(b)>>(uint(al)%32)) & am
	if 2048 <= uint32(b^x) {
		goto C
	}
	S = int32(uint32(x)>>(uint(al)%32)) & am
D:
	if uint32(an) < uint32(S) {
		goto E
	}
	at = g
	au = b
	av = n
	aw = w
F:
	j = at
	c = au
	k = av
	z = aw
	A = h
	goto d
G:
	ah = b & 1024
	ai = ah + 56320
	if ai < l2 {
		goto H
	}
	aj = l2
I:
	if ah != 0 {
		goto J
	}
	ak = 2048
K:
	x = aj
	h = ak
	goto c
u:
	if b&-2048 == 55296 {
		goto G
	}
	x = E
	h = b >> 5
	goto c
v:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>10)&4194302)+uint32(_consts[184]))))
	F = aJ
	goto w
H:
	aj = ai
	goto I
J:
	ak = 1728
	goto K
B:
	if n == l {
		goto L
	}
	if b <= g {
		goto M
	}
	aM = m.T0[l4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, g, b-1, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		j = b
		c = o
		k = l
		z = u
		A = v
		goto d
	}
	goto b
L:
	j = g
	c = o
	k = l
	z = w
	A = v
	goto d
M:
	j = b
	c = o
	k = l
	z = u
	A = v
	goto d
C:
	S = 64
	goto D
E:
	i = g
	d = b
	y = n
	T = w
	G = an
N:
	if f != 0 {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ao = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+h<<(uint(ao)%32)+G<<(uint(ao)%32)+2176)))
	p = aQ
P:
	if p != T {
		goto h
	}
	if d-i < 32 {
		goto h
	}
	L = i
	N = d + 32
	O = y
	P = T
i:
	as = G + 1
	if as != S {
		i = L
		d = N
		y = O
		T = P
		G = as
		goto N
	}
	at = L
	au = N
	av = O
	aw = P
	goto F
h:
	if u != p {
		goto Q
	}
	if y == l {
		goto R
	}
	if d <= i {
		X = d
		goto j
	}
	aW = m.T0[l4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, i, d-1, y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	X = d
j:
	L = X
	N = d + 32
	O = l
	P = u
	goto i
O:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(f+h<<1+G<<1))))
	p = aO << 2
	goto P
Q:
	H = i
	q = d
	U = D + p<<2
	I = y
	V = 0
S:
	if D != 0 {
		goto T
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(V+(f+p<<1)))))
	ap = aS
U:
	W = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l5, ap)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if W == I {
		J = H
		K = I
		goto k
	}
	if q <= H {
		goto V
	}
	aU = m.T0[l4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, H, q-1, I)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	J = q
	K = W
k:
	aq = q + 1
	ar = V + 2
	if ar != 64 {
		H = J
		q = aq
		U = U + 4
		I = K
		V = ar
		goto S
	}
	L = J
	N = aq
	O = K
	P = p
	goto i
T:
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	ap = aR
	goto U
V:
	J = q
	K = W
	goto k
R:
	X = i
	goto j
z:
	if e <= r {
		aa = l2
		ab = Z
		ac = e
		goto g
	}
	a4 = m.T0[l4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, r, e-1, s)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto b
	}
	aa = l2
	ab = Z
	ac = e
	goto g
x:
	if e < l2 {
		goto W
	}
	ay = l2
X:
	aB = ay
	goto A
W:
	ay = e
	goto X
y:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D == 0 {
		aZ = int32(*(*uint16)(unsafe.Add(a, uint32(f+az<<1))))
		Y = aZ
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D+az<<2)))
	Y = aY
	goto f
}
func Fn27242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aF, b6, b7, aG, fd, fe, ff, S, d, fg, b8, b9, aH, ca, cb, aI int32
	var cc, cd, ce, aJ, cf, w, E, T, cg, ch, ci, aK, cj, ck, aL, U int32
	var cl, aM, V, W, aN, cm, cn, co, cp, fh, cq, cr, cs, l, aO, fi int32
	var ct, cu, fj, aP, p, e, fk, cv, cw, cx, aQ, cy, cz, cA, aR, cB int32
	var aS, cC, aT, cD, cE, x, F, X, cF, cG, cH, aU, cI, cJ, aV, Y int32
	var cK, aW, Z, aa, aX, cL, cM, cN, cO, fl, cP, aY, fm, cQ, n, aZ int32
	var fn, cR, cS, fo, a0, q, f, fp, cT, cU, cV, a1, cW, cX, cY, a2 int32
	var cZ, a3, c0, a4, c1, c2, y, G, ab, c3, c4, c5, a5, c6, c7, a6 int32
	var ac, c8, a7, ad, ae, a8, c9, da, db, dc, fq, dd, a9, fr, de, o int32
	var ba, fs, df, bb, r, g, ft, dg, dh, di, bc, dj, dk, dl, bd, dm int32
	var be, dn, bf, do, dp, z, H, af, dq, dr, ds, bg, dt, du, bh, ag int32
	var dv, bi, ah, ai, bj, dw, dx, dy, dz, fu, dA, bk, fv, dB, h, fw int32
	var dC, dD, c, fx, dE, bl, fy, bm, s, fz, dF, dG, dH, bn, dI, dJ int32
	var dK, bo, dL, bp, dM, bq, dN, dO, A, I, aj, dP, dQ, dR, br, dS int32
	var dT, bs, ak, dU, bt, al, am, bu, dV, dW, dX, dY, bv, fA, dZ, i int32
	var bw, fB, d0, d1, bx, t, j, fC, d2, d3, d4, by, d5, d6, d7, bz int32
	var d8, bA, d9, bB, ea, eb, B, J, an, ec, ed, ee, bC, ef, eg, bD int32
	var ao, eh, bE, ap, aq, bF, ei, ej, ek, el, fD, em, bG, fE, en, ar int32
	var eo, K, L, P, as, ep, bH, fF, bI, eq, bJ, bK, fG, er, fH, es int32
	var Q, b, bL, bM, R, at, au, bN, et, eu, ev, u, k, fI, ew, ex int32
	var ey, bO, ez, eA, eB, bP, eC, bQ, eD, bR, eE, eF, C, N, av, eG int32
	var eH, eI, bS, eJ, eK, bT, aw, eL, bU, ax, ay, bV, eM, eN, eO, eP int32
	var eQ, fJ, fK, az, v, fL, eR, eS, eT, bW, eU, eV, eW, bX, eX, bY int32
	var eY, bZ, eZ, e0, D, O, aA, e1, e2, e3, b0, e4, e5, b1, aB, e6 int32
	var b2, aC, aD, b3, e7, e8, e9, fa, fM, fb, aE, fc, b4, fN, b5 int32
	var fO, fP, fQ, fR, fS, fT int64
	if l1 != 0 {
		goto I
	}
J:
	b7 = 4
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aG == 0 {
		l = b7
		goto s
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if fd == 0 {
		l = b7
		goto s
	}
	if l1 != 0 {
		goto K
	}
	cq = aG
L:
	cr = Fn28022(m, cq)
	a = m.M
	cs = cr + 10
	if uint32(cr+1) <= uint32(cs) {
		l = cs
		goto s
	}
	return 0
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	b6 = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((aF^base.I32_rotr(aF, int32(16)))&-16711936)>>(uint(b6)%32)) ^ base.I32_rotr(aF, b6)
	goto J
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aO == 0 {
		n = l
		goto t
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fi == 0 {
		n = l
		goto t
	}
	if l1 == 0 {
		goto M
	}
	cu = l1 + l
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	*(*uint8)(unsafe.Add(a, uint32(cu)+8)) = uint8(fj)
	fO = *(*int64)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, uint32(cu))) = fO
	aP = l + 9
	if uint32(aP) < uint32(l) {
		goto N
	}
	p = l1 + aP
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if (e^p)&3 != 0 {
		goto O
	}
	if e&3 == 0 {
		x = e
		F = p
		goto i
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cv)
	if cv == 0 {
		goto a
	}
	cw = 1
	cx = p + cw
	aQ = e + cw
	if aQ&3 == 0 {
		goto P
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(cy)
	if cy == 0 {
		goto a
	}
	cz = 2
	cA = p + cz
	aR = e + cz
	if aR&3 == 0 {
		goto Q
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(cB)
	if cB == 0 {
		goto a
	}
	aS = 3
	cC = p + aS
	aT = e + aS
	if aT&aS == 0 {
		goto R
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(cD)
	if cD == 0 {
		goto a
	}
	cE = 4
	x = e + cE
	F = p + cE
i:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	cF = -2139062144
	if (16843008-X|X)&cF != cF {
		aW = x
		Z = X
		aa = F
		goto x
	}
	cG = x
	cH = X
	aU = F
S:
	*(*int32)(unsafe.Add(a, uint32(aU))) = cH
	cI = 4
	cJ = aU + cI
	aV = cG + cI
	Y = *(*int32)(unsafe.Add(a, uint32(aV)))
	cK = -2139062144
	if (16843008-Y|Y)&cK == cK {
		cG = aV
		cH = Y
		aU = cJ
		goto S
	}
	aW = aV
	Z = Y
	aa = cJ
x:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	if Z&255 == 0 {
		goto a
	}
	aX = aW + 1
	cL = aa
T:
	cM = 1
	cN = cL + cM
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(cO)
	if cO != 0 {
		aX = aX + cM
		cL = cN
		goto T
	}
a:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cP = fl
	aY = aP
U:
	fm = Fn28022(m, cP)
	a = m.M
	cQ = fm + aY + 1
	if uint32(aY) <= uint32(cQ) {
		n = cQ
		goto t
	}
	return 0
K:
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ff
	S = l1 + 9
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if (d^S)&3 != 0 {
		goto V
	}
	if d&3 == 0 {
		w = d
		E = S
		goto j
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(b8)
	if b8 == 0 {
		goto b
	}
	b9 = l1 + 10
	aH = d + 1
	if aH&3 == 0 {
		goto W
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(ca)
	if ca == 0 {
		goto b
	}
	cb = l1 + 11
	aI = d + 2
	if aI&3 == 0 {
		goto X
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(cc)
	if cc == 0 {
		goto b
	}
	cd = 3
	ce = l1 + 12
	aJ = d + cd
	if aJ&cd == 0 {
		goto Y
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(cf)
	if cf == 0 {
		goto b
	}
	w = d + 4
	E = l1 + 13
j:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	cg = -2139062144
	if (16843008-T|T)&cg != cg {
		aM = w
		V = T
		W = E
		goto y
	}
	ch = w
	ci = T
	aK = E
Z:
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci
	cj = 4
	ck = aK + cj
	aL = ch + cj
	U = *(*int32)(unsafe.Add(a, uint32(aL)))
	cl = -2139062144
	if (16843008-U|U)&cl == cl {
		ch = aL
		ci = U
		aK = ck
		goto Z
	}
	aM = aL
	V = U
	W = ck
y:
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(V)
	if V&255 == 0 {
		goto b
	}
	aN = aM + 1
	cm = W
aa:
	cn = 1
	co = cm + cn
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(cp)
	if cp != 0 {
		aN = aN + cn
		cm = co
		goto aa
	}
b:
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cq = fh
	goto L
V:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aM = d
	V = fg
	W = S
	goto y
W:
	w = aH
	E = b9
	goto j
X:
	w = aI
	E = cb
	goto j
Y:
	w = aJ
	E = ce
	goto j
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aZ == 0 {
		o = n
		goto u
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fn == 0 {
		o = n
		goto u
	}
	if l1 == 0 {
		goto ab
	}
	cS = l1 + n
	fo = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = fo
	fP = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(cS))) = fP
	a0 = n + 12
	if uint32(a0) < uint32(n) {
		goto ac
	}
	q = l1 + a0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if (f^q)&3 != 0 {
		goto ad
	}
	if f&3 == 0 {
		y = f
		G = q
		goto k
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cT)
	if cT == 0 {
		goto c
	}
	cU = 1
	cV = q + cU
	a1 = f + cU
	if a1&3 == 0 {
		goto ae
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(cW)
	if cW == 0 {
		goto c
	}
	cX = 2
	cY = q + cX
	a2 = f + cX
	if a2&3 == 0 {
		goto af
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(cZ)
	if cZ == 0 {
		goto c
	}
	a3 = 3
	c0 = q + a3
	a4 = f + a3
	if a4&a3 == 0 {
		goto ag
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(c1)
	if c1 == 0 {
		goto c
	}
	c2 = 4
	y = f + c2
	G = q + c2
k:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	c3 = -2139062144
	if (16843008-ab|ab)&c3 != c3 {
		a7 = y
		ad = ab
		ae = G
		goto z
	}
	c4 = y
	c5 = ab
	a5 = G
ah:
	*(*int32)(unsafe.Add(a, uint32(a5))) = c5
	c6 = 4
	c7 = a5 + c6
	a6 = c4 + c6
	ac = *(*int32)(unsafe.Add(a, uint32(a6)))
	c8 = -2139062144
	if (16843008-ac|ac)&c8 == c8 {
		c4 = a6
		c5 = ac
		a5 = c7
		goto ah
	}
	a7 = a6
	ad = ac
	ae = c7
z:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(ad)
	if ad&255 == 0 {
		goto c
	}
	a8 = a7 + 1
	c9 = ae
ai:
	da = 1
	db = c9 + da
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(dc)
	if dc != 0 {
		a8 = a8 + da
		c9 = db
		goto ai
	}
c:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dd = fq
	a9 = a0
aj:
	fr = Fn28022(m, dd)
	a = m.M
	de = fr + a9 + 1
	if uint32(a9) <= uint32(de) {
		o = de
		goto u
	}
	return 0
M:
	ct = l + 9
	if uint32(l) <= uint32(ct) {
		cP = aO
		aY = ct
		goto U
	}
	return 0
N:
	return 0
O:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aW = e
	Z = fk
	aa = p
	goto x
P:
	x = aQ
	F = cx
	goto i
Q:
	x = aR
	F = cA
	goto i
R:
	x = aT
	F = cC
	goto i
u:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ba == 0 {
		h = o
		goto v
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if fs == 0 {
		h = o
		goto v
	}
	if l1 == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(l1+o))) = 32491047111389295
	bb = o + 8
	if uint32(bb) < uint32(o) {
		goto al
	}
	r = l1 + bb
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if (g^r)&3 != 0 {
		goto am
	}
	if g&3 == 0 {
		z = g
		H = r
		goto l
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dg)
	if dg == 0 {
		goto d
	}
	dh = 1
	di = r + dh
	bc = g + dh
	if bc&3 == 0 {
		goto an
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dj)
	if dj == 0 {
		goto d
	}
	dk = 2
	dl = r + dk
	bd = g + dk
	if bd&3 == 0 {
		goto ao
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(dm)
	if dm == 0 {
		goto d
	}
	be = 3
	dn = r + be
	bf = g + be
	if bf&be == 0 {
		goto ap
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(do)
	if do == 0 {
		goto d
	}
	dp = 4
	z = g + dp
	H = r + dp
l:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	dq = -2139062144
	if (16843008-af|af)&dq != dq {
		bi = z
		ah = af
		ai = H
		goto A
	}
	dr = z
	ds = af
	bg = H
aq:
	*(*int32)(unsafe.Add(a, uint32(bg))) = ds
	dt = 4
	du = bg + dt
	bh = dr + dt
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	dv = -2139062144
	if (16843008-ag|ag)&dv == dv {
		dr = bh
		ds = ag
		bg = du
		goto aq
	}
	bi = bh
	ah = ag
	ai = du
A:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ah)
	if ah&255 == 0 {
		goto d
	}
	bj = bi + 1
	dw = ai
ar:
	dx = 1
	dy = dw + dx
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(dz)
	if dz != 0 {
		bj = bj + dx
		dw = dy
		goto ar
	}
d:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dA = fu
	bk = bb
as:
	fv = Fn28022(m, dA)
	a = m.M
	dB = fv + bk + 1
	if uint32(bk) <= uint32(dB) {
		h = dB
		goto v
	}
	return 0
ab:
	cR = n + 12
	if uint32(n) <= uint32(cR) {
		dd = aZ
		a9 = cR
		goto aj
	}
	return 0
ac:
	return 0
ad:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a7 = f
	ad = fp
	ae = q
	goto z
ae:
	y = a1
	G = cV
	goto k
af:
	y = a2
	G = cY
	goto k
ag:
	y = a4
	G = c0
	goto k
v:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+540)))
	if fw != 1 {
		i = h
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dC == 0 {
		goto at
	}
	c = dC
au:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fx == 0 {
		i = h
		goto m
	}
	if l1 == 0 {
		goto av
	}
	bl = l1 + h
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	*(*uint8)(unsafe.Add(a, uint32(bl)+16)) = uint8(fy)
	fQ = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(bl))) = fR
	bm = h + 17
	if uint32(bm) < uint32(h) {
		goto aw
	}
	s = l1 + bm
	if (c^s)&3 != 0 {
		goto ax
	}
	if c&3 == 0 {
		A = c
		I = s
		goto n
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(dF)
	if dF == 0 {
		goto e
	}
	dG = 1
	dH = s + dG
	bn = c + dG
	if bn&3 == 0 {
		goto ay
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(dI)
	if dI == 0 {
		goto e
	}
	dJ = 2
	dK = s + dJ
	bo = c + dJ
	if bo&3 == 0 {
		goto az
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(dL)
	if dL == 0 {
		goto e
	}
	bp = 3
	dM = s + bp
	bq = c + bp
	if bq&bp == 0 {
		goto aA
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(dN)
	if dN == 0 {
		goto e
	}
	dO = 4
	A = c + dO
	I = s + dO
n:
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	dP = -2139062144
	if (16843008-aj|aj)&dP != dP {
		bt = A
		al = aj
		am = I
		goto B
	}
	dQ = A
	dR = aj
	br = I
aB:
	*(*int32)(unsafe.Add(a, uint32(br))) = dR
	dS = 4
	dT = br + dS
	bs = dQ + dS
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	dU = -2139062144
	if (16843008-ak|ak)&dU == dU {
		dQ = bs
		dR = ak
		br = dT
		goto aB
	}
	bt = bs
	al = ak
	am = dT
B:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(al)
	if al&255 == 0 {
		goto e
	}
	bu = bt + 1
	dV = am
aC:
	dW = 1
	dX = dV + dW
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(dY)
	if dY != 0 {
		bu = bu + dW
		dV = dX
		goto aC
	}
e:
	bv = bm
aD:
	fA = Fn28022(m, c)
	a = m.M
	dZ = fA + bv + 1
	if uint32(bv) <= uint32(dZ) {
		i = dZ
		goto m
	}
	return 0
ak:
	df = o + 8
	if uint32(o) <= uint32(df) {
		dA = ba
		bk = df
		goto as
	}
	return 0
al:
	return 0
am:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bi = g
	ah = ft
	ai = r
	goto A
an:
	z = bc
	H = di
	goto l
ao:
	z = bd
	H = dl
	goto l
ap:
	z = bf
	H = dn
	goto l
m:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bw == 0 {
		ar = i
		goto w
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if fB == 0 {
		ar = i
		goto w
	}
	if l1 == 0 {
		goto aE
	}
	d1 = l1 + i
	fS = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(d1)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(d1))) = fT
	bx = i + 16
	if uint32(bx) < uint32(i) {
		goto aF
	}
	t = l1 + bx
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if (j^t)&3 != 0 {
		goto aG
	}
	if j&3 == 0 {
		B = j
		J = t
		goto o
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(d2)
	if d2 == 0 {
		goto f
	}
	d3 = 1
	d4 = t + d3
	by = j + d3
	if by&3 == 0 {
		goto aH
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(d5)
	if d5 == 0 {
		goto f
	}
	d6 = 2
	d7 = t + d6
	bz = j + d6
	if bz&3 == 0 {
		goto aI
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(d8)
	if d8 == 0 {
		goto f
	}
	bA = 3
	d9 = t + bA
	bB = j + bA
	if bB&bA == 0 {
		goto aJ
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(d9))) = uint8(ea)
	if ea == 0 {
		goto f
	}
	eb = 4
	B = j + eb
	J = t + eb
o:
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	ec = -2139062144
	if (16843008-an|an)&ec != ec {
		bE = B
		ap = an
		aq = J
		goto C
	}
	ed = B
	ee = an
	bC = J
aK:
	*(*int32)(unsafe.Add(a, uint32(bC))) = ee
	ef = 4
	eg = bC + ef
	bD = ed + ef
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	eh = -2139062144
	if (16843008-ao|ao)&eh == eh {
		ed = bD
		ee = ao
		bC = eg
		goto aK
	}
	bE = bD
	ap = ao
	aq = eg
C:
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ap)
	if ap&255 == 0 {
		goto f
	}
	bF = bE + 1
	ei = aq
aL:
	ej = 1
	ek = ei + ej
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(el)
	if el != 0 {
		bF = bF + ej
		ei = ek
		goto aL
	}
f:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	em = fD
	bG = bx
aM:
	fE = Fn28022(m, em)
	a = m.M
	en = fE + bG + 1
	if uint32(bG) <= uint32(en) {
		ar = en
		goto w
	}
	return 0
at:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if dD == 0 {
		i = h
		goto m
	}
	c = dD
	goto au
av:
	dE = h + 17
	if uint32(h) <= uint32(dE) {
		bv = dE
		goto aD
	}
	return 0
aw:
	return 0
ax:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bt = c
	al = fz
	am = s
	goto B
ay:
	A = bn
	I = dH
	goto n
az:
	A = bo
	I = dK
	goto n
aA:
	A = bq
	I = dM
	goto n
w:
	eo = *(*int32)(unsafe.Add(a, _consts[196]))
	if eo != 0 {
		goto aN
	}
	b4 = ar
aO:
	if l1 != 0 {
		goto aP
	}
aQ:
	b5 = b4 + 1
D:
	return b5
aE:
	d0 = i + 16
	if uint32(i) <= uint32(d0) {
		em = bw
		bG = d0
		goto aM
	}
	return 0
aF:
	return 0
aG:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bE = j
	ap = fC
	aq = t
	goto C
aH:
	B = by
	J = d4
	goto o
aI:
	B = bz
	J = d7
	goto o
aJ:
	B = bB
	J = d9
	goto o
aN:
	K = ar
	L = eo
	P = 25521476
aR:
	as = 0
	Fn27800(m)
	a = m.M
	ep = Fn28014(m, L, 61)
	a = m.M
	if L == ep {
		goto aS
	}
	bH = ep - L
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(L+bH))))
	if fF != 0 {
		Q = as
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, _consts[197]))
	if bI == 0 {
		Q = as
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if eq == 0 {
		Q = as
		goto p
	}
	bJ = eq
	bK = bI + 4
aT:
	fG = Fn28025(m, L, bJ, bH)
	a = m.M
	if fG == 0 {
		goto aU
	}
aV:
	es = *(*int32)(unsafe.Add(a, uint32(bK)))
	if es != 0 {
		bJ = es
		bK = bK + 4
		goto aT
	}
	Q = as
p:
	b = Q
aW:
	if b == 0 {
		aE = K
		goto E
	}
	bL = b
	bM = 8472840
aX:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if R == at {
		et = R
		goto F
	}
	if uint32((R-65)&255) < 26 {
		goto aY
	}
	au = R
aZ:
	if uint32((at-65)&255) < 26 {
		goto a0
	}
	bN = at
a1:
	if au == bN {
		et = au
		goto F
	}
	ev = au - bN
a2:
	if ev == 0 {
		aE = K
		goto E
	}
	if l1 != 0 {
		goto a3
	}
a4:
	eQ = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(P)))
	fK = Fn28022(m, fJ)
	a = m.M
	az = fK + K + 1
	if uint32(az) < uint32(K) {
		b5 = eQ
		goto D
	}
	if l1 != 0 {
		goto a5
	}
a6:
	fM = Fn28022(m, b)
	a = m.M
	fb = fM + az + 1
	if uint32(fb) < uint32(az) {
		b5 = eQ
		goto D
	}
	aE = fb
E:
	fc = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if fc != 0 {
		K = aE
		L = fc
		P = P + 8
		goto aR
	}
	b4 = aE
	goto aO
aS:
	b = 0
	goto aW
a7:
	Q = er + 1
	goto p
aU:
	er = bJ + bH
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if fH == 61 {
		goto a7
	}
	goto aV
a8:
	ev = 0
	goto a2
F:
	eu = 1
	if et != 0 {
		bL = bL + eu
		bM = bM + eu
		goto aX
	}
	goto a8
aY:
	au = R | 32
	goto aZ
a0:
	bN = at | 32
	goto a1
a3:
	u = l1 + K
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	if (k^u)&3 != 0 {
		goto a9
	}
	if k&3 == 0 {
		C = k
		N = u
		goto q
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ew)
	if ew == 0 {
		goto g
	}
	ex = 1
	ey = u + ex
	bO = k + ex
	if bO&3 == 0 {
		goto ba
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(ez)
	if ez == 0 {
		goto g
	}
	eA = 2
	eB = u + eA
	bP = k + eA
	if bP&3 == 0 {
		goto bb
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(eC)
	if eC == 0 {
		goto g
	}
	bQ = 3
	eD = u + bQ
	bR = k + bQ
	if bR&bQ == 0 {
		goto bc
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(eE)
	if eE == 0 {
		goto g
	}
	eF = 4
	C = k + eF
	N = u + eF
q:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	eG = -2139062144
	if (16843008-av|av)&eG != eG {
		bU = C
		ax = av
		ay = N
		goto G
	}
	eH = C
	eI = av
	bS = N
bd:
	*(*int32)(unsafe.Add(a, uint32(bS))) = eI
	eJ = 4
	eK = bS + eJ
	bT = eH + eJ
	aw = *(*int32)(unsafe.Add(a, uint32(bT)))
	eL = -2139062144
	if (16843008-aw|aw)&eL == eL {
		eH = bT
		eI = aw
		bS = eK
		goto bd
	}
	bU = bT
	ax = aw
	ay = eK
G:
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(ax)
	if ax&255 == 0 {
		goto g
	}
	bV = bU + 1
	eM = ay
be:
	eN = 1
	eO = eM + eN
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(eP)
	if eP != 0 {
		bV = bV + eN
		eM = eO
		goto be
	}
g:
	goto a4
a9:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bU = k
	ax = fI
	ay = u
	goto G
ba:
	C = bO
	N = ey
	goto q
bb:
	C = bP
	N = eB
	goto q
bc:
	C = bR
	N = eD
	goto q
a5:
	v = l1 + az
	if (b^v)&3 != 0 {
		goto bf
	}
	if b&3 == 0 {
		D = b
		O = v
		goto r
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eR)
	if eR == 0 {
		goto h
	}
	eS = 1
	eT = v + eS
	bW = b + eS
	if bW&3 == 0 {
		goto bg
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(eU)
	if eU == 0 {
		goto h
	}
	eV = 2
	eW = v + eV
	bX = b + eV
	if bX&3 == 0 {
		goto bh
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(eX)
	if eX == 0 {
		goto h
	}
	bY = 3
	eY = v + bY
	bZ = b + bY
	if bZ&bY == 0 {
		goto bi
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(eZ)
	if eZ == 0 {
		goto h
	}
	e0 = 4
	D = b + e0
	O = v + e0
r:
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	e1 = -2139062144
	if (16843008-aA|aA)&e1 != e1 {
		b2 = D
		aC = aA
		aD = O
		goto H
	}
	e2 = D
	e3 = aA
	b0 = O
bj:
	*(*int32)(unsafe.Add(a, uint32(b0))) = e3
	e4 = 4
	e5 = b0 + e4
	b1 = e2 + e4
	aB = *(*int32)(unsafe.Add(a, uint32(b1)))
	e6 = -2139062144
	if (16843008-aB|aB)&e6 == e6 {
		e2 = b1
		e3 = aB
		b0 = e5
		goto bj
	}
	b2 = b1
	aC = aB
	aD = e5
H:
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aC)
	if aC&255 == 0 {
		goto h
	}
	b3 = b2 + 1
	e7 = aD
bk:
	e8 = 1
	e9 = e7 + e8
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*uint8)(unsafe.Add(a, uint32(e9))) = uint8(fa)
	if fa != 0 {
		b3 = b3 + e8
		e7 = e9
		goto bk
	}
h:
	goto a6
bf:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	b2 = b
	aC = fL
	aD = v
	goto H
bg:
	D = bW
	O = eT
	goto r
bh:
	D = bX
	O = eW
	goto r
bi:
	D = bZ
	O = eY
	goto r
aP:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b4))) = uint8(fN)
	goto aQ
}
func Fn27569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, c, aQ, cc, cd, aR, v, ce, cf, aS, o, cg, ch, aT, w int32
	var ci, cj, aU, p, ck, cl, aV, x, cm, cn, aW, q, co, cp, aX, y int32
	var cq, cr, aY, r, cs, ct, aZ, z, cu, cv, a0, s, cw, cx, a1, A int32
	var cy, cz, a2, t, cA, cB, a3, B, cC, cD, a4, u, cE, cF, a5, C int32
	var cG, cH, a6, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, ak, al, am, an, D, E, F, G, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, e, H, f, ao, g, bg, I, ap, bh, h, aq, J, K int32
	var L, ar, N, as, bi, at, bj, au, O, P, av, bk, bl, aw, Q, R int32
	var ax, bm, ay, S, T, az, bn, bo, cX, bp, cY, bq, cZ, br, c0, bs int32
	var c1, bt, c2, bu, c3, bv, c4, bw, c5, bx, c6, by, c7, bz, c8, bA int32
	var c9, bB, da, bC, db, bD, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, aA, aB, aC, aD, U, V, W, X, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, i, Y, j, aE, k, bN, Z, aF int32
	var bO, l, aG, aa, ab, ac, aH, ad, aI, bP, aJ, bQ, aK, ae, af, aL int32
	var bR, bS, aM, ag, ah, aN, bT, aO, ai, aj, aP, bU, bV, dZ, bW, d0 int32
	var bX, d1, bY, d2, bZ, d3, b0, d4, b1, d5, b2, d6, b3, d7, b4, d8 int32
	var b5, d9, b6, ea, b7, eb, b8, ec, b9, ed, ca, ee, n, cb int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC int64
	d = l0 + l3<<7 + -64
	ef = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = em
	b = l0
	c = l1
	aQ = 0
	for {
		cc = *(*int32)(unsafe.Add(a, uint32(l2)))
		cd = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = cc ^ cd
		aR = 4
		v = l2 + aR
		ce = *(*int32)(unsafe.Add(a, uint32(v)))
		cf = *(*int32)(unsafe.Add(a, uint32(b+aR)))
		*(*int32)(unsafe.Add(a, uint32(v))) = ce ^ cf
		aS = 8
		o = l2 + aS
		cg = *(*int32)(unsafe.Add(a, uint32(o)))
		ch = *(*int32)(unsafe.Add(a, uint32(b+aS)))
		*(*int32)(unsafe.Add(a, uint32(o))) = cg ^ ch
		aT = 12
		w = l2 + aT
		ci = *(*int32)(unsafe.Add(a, uint32(w)))
		cj = *(*int32)(unsafe.Add(a, uint32(b+aT)))
		*(*int32)(unsafe.Add(a, uint32(w))) = ci ^ cj
		aU = 16
		p = l2 + aU
		ck = *(*int32)(unsafe.Add(a, uint32(p)))
		cl = *(*int32)(unsafe.Add(a, uint32(b+aU)))
		*(*int32)(unsafe.Add(a, uint32(p))) = ck ^ cl
		aV = 20
		x = l2 + aV
		cm = *(*int32)(unsafe.Add(a, uint32(x)))
		cn = *(*int32)(unsafe.Add(a, uint32(b+aV)))
		*(*int32)(unsafe.Add(a, uint32(x))) = cm ^ cn
		aW = 24
		q = l2 + aW
		co = *(*int32)(unsafe.Add(a, uint32(q)))
		cp = *(*int32)(unsafe.Add(a, uint32(b+aW)))
		*(*int32)(unsafe.Add(a, uint32(q))) = co ^ cp
		aX = 28
		y = l2 + aX
		cq = *(*int32)(unsafe.Add(a, uint32(y)))
		cr = *(*int32)(unsafe.Add(a, uint32(b+aX)))
		*(*int32)(unsafe.Add(a, uint32(y))) = cq ^ cr
		aY = 32
		r = l2 + aY
		cs = *(*int32)(unsafe.Add(a, uint32(r)))
		ct = *(*int32)(unsafe.Add(a, uint32(b+aY)))
		*(*int32)(unsafe.Add(a, uint32(r))) = cs ^ ct
		aZ = 36
		z = l2 + aZ
		cu = *(*int32)(unsafe.Add(a, uint32(z)))
		cv = *(*int32)(unsafe.Add(a, uint32(b+aZ)))
		*(*int32)(unsafe.Add(a, uint32(z))) = cu ^ cv
		a0 = 40
		s = l2 + a0
		cw = *(*int32)(unsafe.Add(a, uint32(s)))
		cx = *(*int32)(unsafe.Add(a, uint32(b+a0)))
		*(*int32)(unsafe.Add(a, uint32(s))) = cw ^ cx
		a1 = 44
		A = l2 + a1
		cy = *(*int32)(unsafe.Add(a, uint32(A)))
		cz = *(*int32)(unsafe.Add(a, uint32(b+a1)))
		*(*int32)(unsafe.Add(a, uint32(A))) = cy ^ cz
		a2 = 48
		t = l2 + a2
		cA = *(*int32)(unsafe.Add(a, uint32(t)))
		cB = *(*int32)(unsafe.Add(a, uint32(b+a2)))
		*(*int32)(unsafe.Add(a, uint32(t))) = cA ^ cB
		a3 = 52
		B = l2 + a3
		cC = *(*int32)(unsafe.Add(a, uint32(B)))
		cD = *(*int32)(unsafe.Add(a, uint32(b+a3)))
		*(*int32)(unsafe.Add(a, uint32(B))) = cC ^ cD
		a4 = 56
		u = l2 + a4
		cE = *(*int32)(unsafe.Add(a, uint32(u)))
		cF = *(*int32)(unsafe.Add(a, uint32(b+a4)))
		*(*int32)(unsafe.Add(a, uint32(u))) = cE ^ cF
		a5 = 60
		C = l2 + a5
		cG = *(*int32)(unsafe.Add(a, uint32(C)))
		cH = *(*int32)(unsafe.Add(a, uint32(b+a5)))
		a6 = cG ^ cH
		*(*int32)(unsafe.Add(a, uint32(C))) = a6
		cI = *(*int32)(unsafe.Add(a, uint32(u)))
		cJ = *(*int32)(unsafe.Add(a, uint32(B)))
		cK = *(*int32)(unsafe.Add(a, uint32(t)))
		cL = *(*int32)(unsafe.Add(a, uint32(A)))
		cM = *(*int32)(unsafe.Add(a, uint32(s)))
		cN = *(*int32)(unsafe.Add(a, uint32(z)))
		cO = *(*int32)(unsafe.Add(a, uint32(r)))
		cP = *(*int32)(unsafe.Add(a, uint32(y)))
		cQ = *(*int32)(unsafe.Add(a, uint32(q)))
		cR = *(*int32)(unsafe.Add(a, uint32(x)))
		cS = *(*int32)(unsafe.Add(a, uint32(p)))
		cT = *(*int32)(unsafe.Add(a, uint32(w)))
		cU = *(*int32)(unsafe.Add(a, uint32(o)))
		cV = *(*int32)(unsafe.Add(a, uint32(v)))
		cW = *(*int32)(unsafe.Add(a, uint32(l2)))
		ak = cQ
		al = cV
		am = cK
		an = cL
		D = cM
		E = cR
		F = cW
		G = a6
		a7 = cP
		a8 = cS
		a9 = cT
		ba = cU
		bb = cO
		bc = cJ
		bd = cI
		be = cN
		bf = -2
		for {
			e = 7
			H = base.I32_rotl(am+F, e) ^ a8
			f = 9
			ao = base.I32_rotl(H+F, f) ^ bb
			g = 13
			bg = base.I32_rotl(ao+H, g) ^ am
			I = base.I32_rotl(an+G, e) ^ a9
			ap = base.I32_rotl(I+G, f) ^ a7
			bh = base.I32_rotl(ap+I, g) ^ an
			h = 18
			aq = base.I32_rotl(bh+ap, h) ^ G
			J = base.I32_rotl(ak+D, e) ^ bd
			K = bg ^ base.I32_rotl(aq+J, e)
			L = base.I32_rotl(al+E, e) ^ be
			ar = base.I32_rotl(L+E, f) ^ bc
			N = base.I32_rotl(K+aq, f) ^ ar
			as = base.I32_rotl(N+K, g) ^ J
			bi = base.I32_rotl(as+N, h) ^ aq
			at = base.I32_rotl(J+D, f) ^ ba
			bj = base.I32_rotl(J+at, g) ^ ak
			au = base.I32_rotl(bj+at, h) ^ D
			O = bh ^ base.I32_rotl(au+L, e)
			P = base.I32_rotl(O+au, f) ^ ao
			av = base.I32_rotl(P+O, g) ^ L
			bk = base.I32_rotl(av+P, h) ^ au
			bl = base.I32_rotl(L+ar, g) ^ al
			aw = base.I32_rotl(ar+bl, h) ^ E
			Q = bj ^ base.I32_rotl(aw+H, e)
			R = ap ^ base.I32_rotl(Q+aw, f)
			ax = base.I32_rotl(R+Q, g) ^ H
			bm = base.I32_rotl(ax+R, h) ^ aw
			ay = base.I32_rotl(ao+bg, h) ^ F
			S = base.I32_rotl(I+ay, e) ^ bl
			T = base.I32_rotl(S+ay, f) ^ at
			az = base.I32_rotl(T+S, g) ^ I
			bn = base.I32_rotl(az+T, h) ^ ay
			bo = bf + 2
			if uint32(bo) < 6 {
				ak = Q
				al = S
				am = K
				an = O
				D = bk
				E = bm
				F = bn
				G = bi
				a7 = R
				a8 = ax
				a9 = az
				ba = T
				bb = P
				bc = N
				bd = as
				be = av
				bf = bo
				continue
			}
			break
			break
		}
		cX = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = cX + bn
		bp = l2 + 4
		cY = *(*int32)(unsafe.Add(a, uint32(bp)))
		*(*int32)(unsafe.Add(a, uint32(bp))) = cY + S
		bq = l2 + 8
		cZ = *(*int32)(unsafe.Add(a, uint32(bq)))
		*(*int32)(unsafe.Add(a, uint32(bq))) = cZ + T
		br = l2 + 12
		c0 = *(*int32)(unsafe.Add(a, uint32(br)))
		*(*int32)(unsafe.Add(a, uint32(br))) = c0 + az
		bs = l2 + 16
		c1 = *(*int32)(unsafe.Add(a, uint32(bs)))
		*(*int32)(unsafe.Add(a, uint32(bs))) = c1 + ax
		bt = l2 + 20
		c2 = *(*int32)(unsafe.Add(a, uint32(bt)))
		*(*int32)(unsafe.Add(a, uint32(bt))) = c2 + bm
		bu = l2 + 24
		c3 = *(*int32)(unsafe.Add(a, uint32(bu)))
		*(*int32)(unsafe.Add(a, uint32(bu))) = c3 + Q
		bv = l2 + 28
		c4 = *(*int32)(unsafe.Add(a, uint32(bv)))
		*(*int32)(unsafe.Add(a, uint32(bv))) = c4 + R
		bw = l2 + 32
		c5 = *(*int32)(unsafe.Add(a, uint32(bw)))
		*(*int32)(unsafe.Add(a, uint32(bw))) = c5 + P
		bx = l2 + 36
		c6 = *(*int32)(unsafe.Add(a, uint32(bx)))
		*(*int32)(unsafe.Add(a, uint32(bx))) = c6 + av
		by = l2 + 40
		c7 = *(*int32)(unsafe.Add(a, uint32(by)))
		*(*int32)(unsafe.Add(a, uint32(by))) = c7 + bk
		bz = l2 + 44
		c8 = *(*int32)(unsafe.Add(a, uint32(bz)))
		*(*int32)(unsafe.Add(a, uint32(bz))) = c8 + O
		bA = l2 + 48
		c9 = *(*int32)(unsafe.Add(a, uint32(bA)))
		*(*int32)(unsafe.Add(a, uint32(bA))) = c9 + K
		bB = l2 + 52
		da = *(*int32)(unsafe.Add(a, uint32(bB)))
		*(*int32)(unsafe.Add(a, uint32(bB))) = da + N
		bC = l2 + 56
		db = *(*int32)(unsafe.Add(a, uint32(bC)))
		*(*int32)(unsafe.Add(a, uint32(bC))) = db + as
		bD = l2 + 60
		dc = *(*int32)(unsafe.Add(a, uint32(bD)))
		*(*int32)(unsafe.Add(a, uint32(bD))) = dc + bi
		en = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = en
		eo = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = eo
		ep = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ep
		eq = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = eq
		er = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = er
		es = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = es
		et = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(c))) = eu
		dd = *(*int32)(unsafe.Add(a, uint32(l2)))
		de = *(*int32)(unsafe.Add(a, uint32(b - -64)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = dd ^ de
		df = *(*int32)(unsafe.Add(a, uint32(v)))
		dg = *(*int32)(unsafe.Add(a, uint32(b+68)))
		*(*int32)(unsafe.Add(a, uint32(v))) = df ^ dg
		dh = *(*int32)(unsafe.Add(a, uint32(o)))
		di = *(*int32)(unsafe.Add(a, uint32(b+72)))
		*(*int32)(unsafe.Add(a, uint32(o))) = dh ^ di
		dj = *(*int32)(unsafe.Add(a, uint32(w)))
		dk = *(*int32)(unsafe.Add(a, uint32(b+76)))
		*(*int32)(unsafe.Add(a, uint32(w))) = dj ^ dk
		dl = *(*int32)(unsafe.Add(a, uint32(p)))
		dm = *(*int32)(unsafe.Add(a, uint32(b+80)))
		*(*int32)(unsafe.Add(a, uint32(p))) = dl ^ dm
		dn = *(*int32)(unsafe.Add(a, uint32(x)))
		do = *(*int32)(unsafe.Add(a, uint32(b+84)))
		*(*int32)(unsafe.Add(a, uint32(x))) = dn ^ do
		dp = *(*int32)(unsafe.Add(a, uint32(q)))
		dq = *(*int32)(unsafe.Add(a, uint32(b+88)))
		*(*int32)(unsafe.Add(a, uint32(q))) = dp ^ dq
		dr = *(*int32)(unsafe.Add(a, uint32(y)))
		ds = *(*int32)(unsafe.Add(a, uint32(b+92)))
		*(*int32)(unsafe.Add(a, uint32(y))) = dr ^ ds
		dt = *(*int32)(unsafe.Add(a, uint32(r)))
		du = *(*int32)(unsafe.Add(a, uint32(b+96)))
		*(*int32)(unsafe.Add(a, uint32(r))) = dt ^ du
		dv = *(*int32)(unsafe.Add(a, uint32(z)))
		dw = *(*int32)(unsafe.Add(a, uint32(b+100)))
		*(*int32)(unsafe.Add(a, uint32(z))) = dv ^ dw
		dx = *(*int32)(unsafe.Add(a, uint32(s)))
		dy = *(*int32)(unsafe.Add(a, uint32(b+104)))
		*(*int32)(unsafe.Add(a, uint32(s))) = dx ^ dy
		dz = *(*int32)(unsafe.Add(a, uint32(A)))
		dA = *(*int32)(unsafe.Add(a, uint32(b+108)))
		*(*int32)(unsafe.Add(a, uint32(A))) = dz ^ dA
		dB = *(*int32)(unsafe.Add(a, uint32(t)))
		dC = *(*int32)(unsafe.Add(a, uint32(b+112)))
		*(*int32)(unsafe.Add(a, uint32(t))) = dB ^ dC
		dD = *(*int32)(unsafe.Add(a, uint32(B)))
		dE = *(*int32)(unsafe.Add(a, uint32(b+116)))
		*(*int32)(unsafe.Add(a, uint32(B))) = dD ^ dE
		dF = *(*int32)(unsafe.Add(a, uint32(u)))
		dG = *(*int32)(unsafe.Add(a, uint32(b+120)))
		*(*int32)(unsafe.Add(a, uint32(u))) = dF ^ dG
		dH = *(*int32)(unsafe.Add(a, uint32(C)))
		dI = *(*int32)(unsafe.Add(a, uint32(b+124)))
		*(*int32)(unsafe.Add(a, uint32(C))) = dH ^ dI
		dJ = *(*int32)(unsafe.Add(a, uint32(l2+60)))
		dK = *(*int32)(unsafe.Add(a, uint32(l2+56)))
		dL = *(*int32)(unsafe.Add(a, uint32(l2+52)))
		dM = *(*int32)(unsafe.Add(a, uint32(l2+48)))
		dN = *(*int32)(unsafe.Add(a, uint32(l2+44)))
		dO = *(*int32)(unsafe.Add(a, uint32(l2+40)))
		dP = *(*int32)(unsafe.Add(a, uint32(l2+36)))
		dQ = *(*int32)(unsafe.Add(a, uint32(l2+32)))
		dR = *(*int32)(unsafe.Add(a, uint32(l2+28)))
		dS = *(*int32)(unsafe.Add(a, uint32(l2+24)))
		dT = *(*int32)(unsafe.Add(a, uint32(l2+20)))
		dU = *(*int32)(unsafe.Add(a, uint32(l2+16)))
		dV = *(*int32)(unsafe.Add(a, uint32(l2+12)))
		dW = *(*int32)(unsafe.Add(a, uint32(l2+8)))
		dX = *(*int32)(unsafe.Add(a, uint32(l2+4)))
		dY = *(*int32)(unsafe.Add(a, uint32(l2)))
		aA = dS
		aB = dX
		aC = dM
		aD = dN
		U = dO
		V = dT
		W = dY
		X = dJ
		bE = dR
		bF = dU
		bG = dV
		bH = dW
		bI = dQ
		bJ = dL
		bK = dK
		bL = dP
		bM = -2
		for {
			i = 7
			Y = base.I32_rotl(aC+W, i) ^ bF
			j = 9
			aE = base.I32_rotl(Y+W, j) ^ bI
			k = 13
			bN = base.I32_rotl(aE+Y, k) ^ aC
			Z = base.I32_rotl(aD+X, i) ^ bG
			aF = base.I32_rotl(Z+X, j) ^ bE
			bO = base.I32_rotl(aF+Z, k) ^ aD
			l = 18
			aG = base.I32_rotl(bO+aF, l) ^ X
			aa = base.I32_rotl(aA+U, i) ^ bK
			ab = bN ^ base.I32_rotl(aG+aa, i)
			ac = base.I32_rotl(aB+V, i) ^ bL
			aH = base.I32_rotl(ac+V, j) ^ bJ
			ad = base.I32_rotl(ab+aG, j) ^ aH
			aI = base.I32_rotl(ad+ab, k) ^ aa
			bP = base.I32_rotl(aI+ad, l) ^ aG
			aJ = base.I32_rotl(aa+U, j) ^ bH
			bQ = base.I32_rotl(aa+aJ, k) ^ aA
			aK = base.I32_rotl(bQ+aJ, l) ^ U
			ae = bO ^ base.I32_rotl(aK+ac, i)
			af = base.I32_rotl(ae+aK, j) ^ aE
			aL = base.I32_rotl(af+ae, k) ^ ac
			bR = base.I32_rotl(aL+af, l) ^ aK
			bS = base.I32_rotl(ac+aH, k) ^ aB
			aM = base.I32_rotl(aH+bS, l) ^ V
			ag = bQ ^ base.I32_rotl(aM+Y, i)
			ah = aF ^ base.I32_rotl(ag+aM, j)
			aN = base.I32_rotl(ah+ag, k) ^ Y
			bT = base.I32_rotl(aN+ah, l) ^ aM
			aO = base.I32_rotl(aE+bN, l) ^ W
			ai = base.I32_rotl(Z+aO, i) ^ bS
			aj = base.I32_rotl(ai+aO, j) ^ aJ
			aP = base.I32_rotl(aj+ai, k) ^ Z
			bU = base.I32_rotl(aP+aj, l) ^ aO
			bV = bM + 2
			if uint32(bV) < 6 {
				aA = ag
				aB = ai
				aC = ab
				aD = ae
				U = bR
				V = bT
				W = bU
				X = bP
				bE = ah
				bF = aN
				bG = aP
				bH = aj
				bI = af
				bJ = ad
				bK = aI
				bL = aL
				bM = bV
				continue
			}
			break
			break
		}
		dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = dZ + bU
		bW = l2 + 4
		d0 = *(*int32)(unsafe.Add(a, uint32(bW)))
		*(*int32)(unsafe.Add(a, uint32(bW))) = d0 + ai
		bX = l2 + 8
		d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
		*(*int32)(unsafe.Add(a, uint32(bX))) = d1 + aj
		bY = l2 + 12
		d2 = *(*int32)(unsafe.Add(a, uint32(bY)))
		*(*int32)(unsafe.Add(a, uint32(bY))) = d2 + aP
		bZ = l2 + 16
		d3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
		*(*int32)(unsafe.Add(a, uint32(bZ))) = d3 + aN
		b0 = l2 + 20
		d4 = *(*int32)(unsafe.Add(a, uint32(b0)))
		*(*int32)(unsafe.Add(a, uint32(b0))) = d4 + bT
		b1 = l2 + 24
		d5 = *(*int32)(unsafe.Add(a, uint32(b1)))
		*(*int32)(unsafe.Add(a, uint32(b1))) = d5 + ag
		b2 = l2 + 28
		d6 = *(*int32)(unsafe.Add(a, uint32(b2)))
		*(*int32)(unsafe.Add(a, uint32(b2))) = d6 + ah
		b3 = l2 + 32
		d7 = *(*int32)(unsafe.Add(a, uint32(b3)))
		*(*int32)(unsafe.Add(a, uint32(b3))) = d7 + af
		b4 = l2 + 36
		d8 = *(*int32)(unsafe.Add(a, uint32(b4)))
		*(*int32)(unsafe.Add(a, uint32(b4))) = d8 + aL
		b5 = l2 + 40
		d9 = *(*int32)(unsafe.Add(a, uint32(b5)))
		*(*int32)(unsafe.Add(a, uint32(b5))) = d9 + bR
		b6 = l2 + 44
		ea = *(*int32)(unsafe.Add(a, uint32(b6)))
		*(*int32)(unsafe.Add(a, uint32(b6))) = ea + ae
		b7 = l2 + 48
		eb = *(*int32)(unsafe.Add(a, uint32(b7)))
		*(*int32)(unsafe.Add(a, uint32(b7))) = eb + ab
		b8 = l2 + 52
		ec = *(*int32)(unsafe.Add(a, uint32(b8)))
		*(*int32)(unsafe.Add(a, uint32(b8))) = ec + ad
		b9 = l2 + 56
		ed = *(*int32)(unsafe.Add(a, uint32(b9)))
		*(*int32)(unsafe.Add(a, uint32(b9))) = ed + aI
		ca = l2 + 60
		ee = *(*int32)(unsafe.Add(a, uint32(ca)))
		*(*int32)(unsafe.Add(a, uint32(ca))) = ee + bP
		n = c + l3<<6
		ev = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(n)+56)) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(n)+48)) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = ez
		eA = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = eA
		eB = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(n))) = eC
		cb = aQ + 2
		if uint32(cb) < uint32(l3<<1) {
			b = b + 128
			c = c - -64
			aQ = cb
			continue
		}
		break
		break
	}
	return
}
