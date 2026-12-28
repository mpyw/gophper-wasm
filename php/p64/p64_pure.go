//go:build !arm64 && !amd64

package p64

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p63"
	"unsafe"
)

func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, bU, c, bV, bW, bX, bY, bZ, aU, au, b0, b1, b2, b3, b4, av int32
	var aw, b5, ax, b6, ay, b7, az, b8, v, aA, N, b9, ca, aV, cb, aW int32
	var cc, cd, ce, aB, cf, i, cg, O, ch, ci, P, cj, Q, ck, cl, cm int32
	var cn, co, aC, aD, w, x, aX, A, aY, aZ, j, cp, cq, cr, a0, cs int32
	var aE, a1, ct, f, b, cu, cv, a2, cw, cx, cy, o, aF, cz, p, cA int32
	var q, cB, r, cC, s, a3, R, S, a4, a5, B, a6, C, a7, a8, a9 int32
	var cD, ba, cE, bb, bc, aG, cF, bd, T, cG, be, aH, cH, cI, e, bf int32
	var bg, U, cJ, bh, V, cK, cL, bi, cM, bj, cN, D, cO, bk, cP, cQ int32
	var cR, cS, k, cT, cU, aI, bl, bm, W, cV, bn, aJ, bo, cW, cX, bp int32
	var cY, bq, cZ, aK, y, c0, br, c1, c2, X, g, l, bs, c3, bt, c4 int32
	var aL, c5, c6, h, c7, c8, bu, c9, da, bv, t, bw, db, bx, dc, dd int32
	var by, de, df, dg, dh, di, dj, dk, dl, dm, aM, dn, do, bz, E, dp int32
	var dq, dr, ds, dt, bA, du, dv, dw, bB, dx, bC, dy, dz, dA, dB, dC int32
	var dD, dE, aN, dF, bD, dG, bE, F, dH, dI, dJ, dK, dL, dM, dN, aO int32
	var dO, bF, dP, bG, G, dQ, dR, dS, Y, bH, Z, bI, bJ, aP, z, dT int32
	var dU, dV, dW, dX, dY, dZ, aQ, d0, bK, d1, bL, H, d2, d3, d4, bM int32
	var d5, d6, d7, d8, d9, aR, ea, bN, eb, bO, I, ec, ed, ee, bP, ef int32
	var eg, eh, ei, bQ, ej, ek, aS, el, em, en, eo, ep, aT, eq, bR, er int32
	var bS, J, es, et, eu, d, ev, ew, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, u, ao, ap, aq, ar, as, at, K, ex, ey int32
	var ez, eA, eB, bT, n int32
	_, _, _, _, _, _, _, _, _, _ = b4, b5, b6, b7, b8, cy, cz, cA, cB, cC
	L = 0
	bU = m.G0
	c = bU - 4192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = L
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 4180
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 4184
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 4188
	bW = Fn9560(m, bV, 8701594, c+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == -1 {
		n = c
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	if bY == 0 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = aU - 16
	b0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if b0 == 0 {
		goto E
	}
	b4 = 25695164
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aw
	b5 = 25695152
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = aw
	b6 = 25695168
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = aw
	b7 = 25695172
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	b8 = 25695160
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	if l2 == 1 {
		goto F
	}
	aB = 0
	if N == aB {
		aC = aB
		goto k
	}
	if aA <= 0 {
		aC = aB
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, _consts[8]))
	i = m.T0[cf].(func(*base.Module, int32) int32)(m, 140)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if i == 0 {
		goto G
	}
	base.MemoryFill(m, i+4, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	P = m.T0[ci].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if P == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = P
	cn = Fn12151(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = cn
	aC = i
k:
	aD = aC
l:
	w = aD
I:
	x = w
J:
	if x == 0 {
		goto m
	}
	aX = 172
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w
	A = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if A == 0 {
		goto m
	}
	aY = 172
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if aZ != 0 {
		x = aZ
		goto J
	}
m:
	j = Fn12940(m, w)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn12921(m, w)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = av
	*(*int32)(unsafe.Add(a, _consts[4])) = ax
	*(*int32)(unsafe.Add(a, _consts[5])) = ay
	*(*int32)(unsafe.Add(a, _consts[6])) = az
	*(*int32)(unsafe.Add(a, _consts[7])) = v
	if v == 0 {
		goto K
	}
L:
	if j == 0 {
		goto M
	}
	aE = 0
	if au == aE {
		f = aE
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a1 == 0 {
		f = aE
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(a1)))
	f = ct
n:
	b = Fn12988(m, j)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if b == 0 {
		goto N
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	cy = 25695164
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aF
	cz = 25695152
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = aF
	cA = 25695168
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = aF
	cB = 25695172
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	cC = 25695160
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	a3 = cx & 1
	if b == 0 {
		goto d
	}
	R = 1
O:
	S = int32(uint32(a3) >> (uint(R) % 32))
	if S&1 != 0 {
		goto d
	}
	if S&2 != 0 {
		goto d
	}
	if S&4 != 0 {
		goto d
	}
	if R != 29 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
d:
	if b == 0 {
		goto e
	}
	a4 = 172
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		goto e
	}
	B = a5
Q:
	a6 = 172
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b
	C = *(*int32)(unsafe.Add(a, uint32(B)+92))
	if C == 0 {
		goto e
	}
	a7 = 172
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+88))
	if a8 != 0 {
		B = a8
		goto Q
	}
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 != 0 {
		goto R
	}
S:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(cE)
f:
	cI = m.G0
	e = cI - 16
	m.G0 = e
	bf = -1
	if b == 0 {
		al = b
		am = l1
		an = bf
		u = c
		ao = e
		ap = j
		aq = o
		ar = p
		as = q
		at = r
		K = s
		goto g
	}
	if f == 0 {
		al = b
		am = l1
		an = bf
		u = c
		ao = e
		ap = j
		aq = o
		ar = p
		as = q
		at = r
		K = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bg == 0 {
		goto o
	}
	U = bg
T:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if cJ == 1 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if bh != 0 {
		U = bh
		goto T
	}
o:
	V = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	if V == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	cS = m.G0
	k = cS - 16
	m.G0 = k
	cT = Fn12991(m, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT < 0 {
		goto X
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aI != 0 {
		goto Y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eg != 0 {
		goto Z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ei == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bQ == 0 {
		goto p
	}
	ej = Fn12302(m, bQ)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aS = ej
aa:
	Fn12997(m, b)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if aS == 0 {
		goto q
	}
	aa = b
	ab = l1
	ac = c
	ad = e
	ae = aS
	af = j
	ag = o
	ah = p
	ai = q
	aj = r
	ak = s
h:
	m.G0 = k + 16
	al = aa
	am = ab
	an = ae
	u = ac
	ao = ad
	ap = af
	aq = ag
	ar = ah
	as = ai
	at = aj
	K = ak
g:
	m.G0 = ao + 16
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(u)+76)))
	if ex == 1 {
		goto ab
	}
ac:
	Fn12916(m, ap)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	Fn12922(m, al)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = aq
	*(*int32)(unsafe.Add(a, _consts[4])) = ar
	*(*int32)(unsafe.Add(a, _consts[5])) = as
	*(*int32)(unsafe.Add(a, _consts[6])) = at
	*(*int32)(unsafe.Add(a, _consts[7])) = K
	if K == 0 {
		goto ad
	}
ae:
	if an != 0 {
		goto af
	}
	bT = 3
ag:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bT
	n = u
c:
	m.G0 = n + 4192
	return
a:
	return
D:
	Fn9538(m, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	n = c
	goto c
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	Fn11869(m, 0, 9034556, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	n = c
	goto c
F:
	b9 = Fn27955(m, N)
	a = m.M
	if b9 != aA {
		goto ah
	}
	aV = Fn1154(m, N, c+80)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aV == 0 {
		goto ai
	}
	cd = Fn12920(m, aV)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	w = cd
	goto I
ah:
	*(*int32)(unsafe.Add(a, _consts[3])) = av
	*(*int32)(unsafe.Add(a, _consts[4])) = ax
	*(*int32)(unsafe.Add(a, _consts[5])) = ay
	*(*int32)(unsafe.Add(a, _consts[6])) = az
	*(*int32)(unsafe.Add(a, _consts[7])) = v
	if v == 0 {
		goto aj
	}
ak:
	Fn9533(m, 1, 8540414, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	n = c
	goto c
aj:
	*(*int32)(unsafe.Add(a, _consts[9])) = 1
	goto ak
ai:
	*(*int32)(unsafe.Add(a, _consts[3])) = av
	*(*int32)(unsafe.Add(a, _consts[4])) = ax
	*(*int32)(unsafe.Add(a, _consts[5])) = ay
	*(*int32)(unsafe.Add(a, _consts[6])) = az
	*(*int32)(unsafe.Add(a, _consts[7])) = v
	if v == 0 {
		goto al
	}
am:
	aW = 0
	Fn8924(m, aW, 2, 8868499, aW)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	n = c
	goto c
al:
	*(*int32)(unsafe.Add(a, _consts[9])) = 1
	goto am
G:
	O = 0
	Fn12202(m, O, O, O, 16, O)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aD = 0
	goto l
H:
	Q = 0
	Fn12202(m, Q, Q, Q, 16, Q)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = 0
	cl = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[cl].(func(*base.Module, int32))(m, i)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aD = 0
	goto l
K:
	*(*int32)(unsafe.Add(a, _consts[9])) = 1
	goto L
M:
	cr = *(*int32)(unsafe.Add(a, _consts[11]))
	if cr == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	n = c
	goto c
an:
	a0 = 0
	Fn8924(m, a0, 2, 9001927, a0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ao
N:
	Fn12916(m, j)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a2 = 0
	Fn11869(m, a2, 8435303, a2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	n = c
	goto c
P:
	if S&8 != 0 {
		goto d
	}
	R = R + 4
	goto O
ap:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+24)))
	bc = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(base.B2i32(bb == bc))
	if bb != bc {
		goto f
	}
	aG = 0
	Fn11252(m, c+32, aG, aG, aG)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bd == 0 {
		goto r
	}
	T = bd
aq:
	cG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if cG == 1 {
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if be != 0 {
		T = be
		goto aq
	}
r:
	aH = 0
as:
	if aH == 0 {
		goto f
	}
	Fn1358(m, c+32, aH)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto f
R:
	cD = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if ba != 0 {
		goto ap
	}
	goto S
ar:
	aH = T
	goto as
U:
	V = U
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	Fn12939(m, e+12, b, f)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = Fn12636(m, cL, 8468449)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bi
	bj = Fn12636(m, bi, 9343065)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj
	D = 0
	Fn12930(m, b, 2, 1872, f, D, bj, D, D, D, D)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bk != 0 {
		goto at
	}
au:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	al = b
	am = l1
	an = cR
	u = c
	ao = e
	ap = j
	aq = o
	ar = p
	as = q
	at = r
	K = s
	goto g
at:
	cP = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[cP].(func(*base.Module, int32))(m, bk)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto au
X:
	aa = b
	ab = l1
	ac = c
	ad = e
	ae = -1
	af = j
	ag = o
	ah = p
	ai = q
	aj = r
	ak = s
	goto h
q:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aa = b
	ab = l1
	ac = c
	ad = e
	ae = ew
	af = j
	ag = o
	ah = p
	ai = q
	aj = r
	ak = s
	goto h
b:
	Fn12997(m, b)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aa = b
	ab = l1
	ac = c
	ad = e
	ae = d
	af = j
	ag = o
	ah = p
	ai = q
	aj = r
	ak = s
	goto h
p:
	em = Fn12622(m, 9297755)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn12636(m, em, 8792706)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	aT = Fn12636(m, eo, 9343065)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bR = -1
	er = *(*int32)(unsafe.Add(a, uint32(b)))
	switch er - 1 {
	case 0:
		goto av
	case 1:
		bS = 1818
		goto s
	default:
	}
aw:
	if aT == 0 {
		d = bR
		goto b
	}
	et = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[et].(func(*base.Module, int32))(m, aT)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	d = bR
	goto b
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bl != 0 {
		X = bl
		goto t
	}
	if aI == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if bm == 0 {
		goto u
	}
	W = bm
ax:
	cV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if cV == 1 {
		goto ay
	}
	bn = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if bn != 0 {
		W = bn
		goto ax
	}
u:
	aJ = 0
az:
	if aJ != 0 {
		X = aJ
		goto t
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bo
	Fn12939(m, k+12, b, bo)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bp = Fn12636(m, cX, 8468449)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bp
	bq = Fn12636(m, bp, 9343065)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bq
	aK = 1
	y = 0
	Fn12930(m, b, 2, aK, y, y, bq, y, y, y, y)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if br == 0 {
		d = aK
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[c1].(func(*base.Module, int32))(m, br)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	d = aK
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	g = X
	l = L
v:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bs != -1 {
		goto aA
	}
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch bt - 1 {
	case 0:
		goto aC
	default:
		Z = l
	case 2, 3:
		goto aD
	case 4, 5:
		goto aE
	}
i:
	bI = Z
	bJ = 0
aF:
	aP = bJ
	z = g
w:
	if aP == 0 {
		goto aG
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if bP != 0 {
		g = bP
		l = bI
		goto v
	}
	ef = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aP = 0
	z = ef
	goto w
ay:
	aJ = W
	goto az
j:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bH != 0 {
		g = bH
		l = Y
		goto v
	}
	Z = Y
	goto i
aH:
	bI = l
	bJ = 1
	goto aF
aA:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bs <= c3 {
		goto aH
	}
	goto aB
aE:
	dK = Fn12622(m, 9297755)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = Fn12636(m, dK, 9217737)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aO = Fn12636(m, dM, 9343065)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bF = -1
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	switch dP - 1 {
	case 0:
		goto aI
	case 1:
		bG = 1818
		goto x
	default:
	}
aJ:
	if aO == 0 {
		d = bF
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[dR].(func(*base.Module, int32))(m, aO)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	d = bF
	goto b
aD:
	if l == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if bC&32 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bC & -33
y:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dz = Fn12995(m, b, bt, dy, -1, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if 0 <= dz {
		Y = l
		goto j
	}
	dB = Fn12622(m, 9297755)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = Fn12636(m, dB, 9250967)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aN = Fn12636(m, dD, 9343065)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bD = -1
	dG = *(*int32)(unsafe.Add(a, uint32(b)))
	switch dG - 1 {
	case 0:
		goto aK
	case 1:
		bE = 1818
		goto z
	default:
	}
aL:
	if aN == 0 {
		d = bD
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[dI].(func(*base.Module, int32))(m, aN)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	d = bD
	goto b
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4 + 1
	aL = -1
	c5 = Fn12992(m, b)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == -1 {
		d = aL
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+56)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c8
	bu = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bu != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = da | 32
	bv = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if bv != 0 {
		goto aO
	}
aP:
	du = Fn12994(m, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	switch du + 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		Z = h
		goto i
	}
aM:
	c9 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c9
	goto aN
aO:
	t = bv
aS:
	bw = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if bw != 0 {
		goto aT
	}
	bx = 0
aU:
	dc = *(*int32)(unsafe.Add(a, uint32(t)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	by = Fn12422(m, dc, dd, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dh = Fn12993(m, b, t, df, dg, bx, by)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == -1 {
		goto aV
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if bA != 0 {
		t = bA
		goto aS
	}
	goto aP
aT:
	db = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bx = db
	goto aU
aV:
	dj = Fn12622(m, 9297755)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn12636(m, dj, 9255019)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aM = Fn12636(m, dl, 9343065)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	switch do - 1 {
	case 0:
		goto aW
	case 1:
		bz = 1818
		goto A
	default:
	}
aX:
	if aM != 0 {
		goto aY
	}
aZ:
	ds = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[ds].(func(*base.Module, int32))(m, by)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	d = aL
	goto b
A:
	E = 0
	Fn12930(m, b, 2, bz, E, E, aM, 8721731, E, E, E)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aX
aW:
	bz = 3069
	goto A
aY:
	dq = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[dq].(func(*base.Module, int32))(m, aM)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aZ
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bB == -1 {
		Y = h
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB <= dx {
		Z = h
		goto i
	}
	Y = h
	goto j
aQ:
	Fn12927(m, b, 8721731, 9254004)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	d = aL
	goto b
z:
	F = 0
	Fn12930(m, b, 2, bE, F, F, aN, 8721748, F, F, F)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aL
aK:
	bE = 3069
	goto z
x:
	G = 0
	Fn12930(m, b, 2, bG, G, G, aO, 8721748, G, G, G)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aJ
aI:
	bG = 3069
	goto x
aG:
	dT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dT == 1 {
		goto a0
	}
a1:
	aP = 1
	goto w
a0:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if dV != z {
		goto a2
	}
	bM = Fn12996(m, b)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if bM < 0 {
		goto a3
	}
	if X == z {
		aS = bM
		goto aa
	}
	goto a1
a2:
	dW = Fn12622(m, 9297755)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = Fn12636(m, dW, 8741707)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aQ = Fn12636(m, dY, 9343065)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bK = -1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)))
	switch d1 - 1 {
	case 0:
		goto a4
	case 1:
		bL = 1818
		goto B
	default:
	}
a5:
	if aQ == 0 {
		d = bK
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[d3].(func(*base.Module, int32))(m, aQ)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d = bK
	goto b
B:
	H = 0
	Fn12930(m, b, 2, bL, H, H, aQ, 8721748, H, H, H)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto a5
a4:
	bL = 3069
	goto B
a3:
	d6 = Fn12622(m, 9297755)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = Fn12636(m, d6, 9253931)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aR = Fn12636(m, d8, 9343065)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bN = -1
	eb = *(*int32)(unsafe.Add(a, uint32(b)))
	switch eb - 1 {
	case 0:
		goto a6
	case 1:
		bO = 1818
		goto C
	default:
	}
a7:
	if aR == 0 {
		d = bN
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[ed].(func(*base.Module, int32))(m, aR)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	d = bN
	goto b
C:
	I = 0
	Fn12930(m, b, 2, bO, I, I, aR, 8721748, I, I, I)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto a7
a6:
	bO = 3069
	goto C
Z:
	Fn12997(m, b)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto q
s:
	J = 0
	Fn12930(m, b, 2, bS, J, J, aT, 8450377, J, J, J)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto aw
av:
	bS = 3069
	goto s
ab:
	Fn1360(m, u+32)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn11312(m, u+32)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[9])) = 1
	goto ae
af:
	bT = 2
	goto ag
}
func Fn1768(m *base.Module, l0 int32) {
	a := m.M
	var bQ, b, bR, bS, bT, bU, aL, c, bV, bW, aM, aN, aO, bX, aP, bY int32
	var bZ, aQ, b0, b1, b2, aR, b3, b4, b5, b6, b7, aS, aT, aU, b8, aV int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, aW, ci, cj, ck, G, cl, cm int32
	var cn, H, co, cp, cq, I, cr, cs, ct, J, cu, cv, cw, K, cx, cy int32
	var cz, L, cA, cB, cC, N, cD, cE, cF, O, cG, cH, cI, P, cJ, cK int32
	var cL, Q, cM, cN, cO, R, cP, cQ, cR, aX, cS, cT, aY, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, S, c6, c7, c8, c9, da, db int32
	var dc, q, dd, T, d, de, df, dg, e, U, dh, di, V, W, aZ, dj int32
	var a0, a1, a2, X, Y, dk, Z, a3, r, dl, dm, a4, dn, do, aa, a5 int32
	var dp, ab, f, dq, dr, ds, g, ac, dt, du, ad, ae, a6, dv, a7, a8 int32
	var a9, af, ag, dw, ah, ba, s, dx, dy, bb, dz, dA, t, dB, ai, h int32
	var dC, dD, dE, i, aj, dF, dG, ak, al, bc, dH, bd, be, bf, am, an int32
	var dI, ao, bg, u, dJ, dK, bh, dL, dM, ap, bi, dN, aq, j, dO, dP int32
	var dQ, k, ar, dR, dS, as, at, bj, dT, bk, bl, bm, au, av, dU, aw int32
	var bn, v, dV, dW, bo, dX, dY, w, dZ, ax, l, d0, d1, d2, n, ay int32
	var d3, d4, az, aA, bp, d5, bq, br, bs, aB, aC, d6, aD, bt, x, d7 int32
	var d8, bu, d9, ea, eb, ec, ed, ee, bv, ef, y, o, aE, bw, eg, bx int32
	var aF, by, bz, aG, bA, bB, bC, eh, ei, ej, ek, aH, bD, bE, el, em int32
	var en, eo, aI, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI int32
	var bF, eJ, eK, eL, z, eM, eN, eO, bG, eP, A, eQ, eR, bH, eS, B int64
	var eT, eU, bI, bJ, eV, C, eW, eX, eY, bK, eZ, D, e0, e1, E, bL int64
	var e2, bM, bN, bO, bP, aJ, aK, p, e3, e4, F, e5, e6 int64
	var e7 float32
	var e8 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bV, bY, b0, b5, b9, cc, cg, ci, cl, co, cr, cu, cx, cA, cD, cG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cJ, cM, cP, cS, cU, cY, c0, c3, c7, c9, df, dn, dr, dz, dD, dL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dP, dX, d1, d9, eb, ed, eh, ej, en, er, ev, ex, eA, eD, eF, eH
	bQ = m.G0
	b = bQ - 672
	m.G0 = b
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b+336))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 9154495
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bT
	if bS != 0 {
		goto q
	}
	aL = l0 + 161
r:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR&7 + 1
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	bV = Fn27900(m, c, 8954464, b+320)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if aN&1 != 0 {
		goto s
	}
	aS = aN
t:
	if aS&8 != 0 {
		goto u
	}
	aT = 9355702
v:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(aU) < uint32(aM) {
		goto w
	}
	aV = 8813831
x:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aT
	b9 = Fn27900(m, c, 8559506, b+272)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if cb&64 != 0 {
		goto y
	}
z:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	switch ce - 5 {
	case 0, 8, 12, 13, 14, 15, 36, 40, 41, 56:
		goto A
	default:
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	cX = int32(*(*int8)(unsafe.Add(a, uint32(cW&7)+uint32(_consts[14]))))
	cY = Fn27903(m, cX, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if bF == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	c0 = Fn27900(m, c, 8416736, b+240)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
c:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c2
	c3 = Fn27900(m, c, 8989065, b+224)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if c5 == 120 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	switch S - 1 {
	case 0, 1, 3, 6, 7, 9, 10, 22, 40:
		goto B
	case 2:
		goto b
	case 4, 12, 16, 17, 18, 19:
		goto C
	case 5, 8, 11, 20:
		goto D
	case 13, 14, 15, 21:
		goto E
	case 23, 24, 25, 51:
		goto F
	case 26, 27, 28:
		goto G
	case 29, 30, 31:
		goto H
	case 32, 33, 34:
		goto I
	case 35, 36, 37:
		goto J
	default:
	case 41, 42, 43:
		goto K
	case 44, 45, 47:
		goto L
	case 48, 49:
		goto M
	case 50:
		goto N
	case 52, 53:
		goto O
	case 54, 55, 56:
		goto P
	case 57, 58, 59:
		goto Q
	case 60:
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	eF = Fn27900(m, c, 9226121, b+16)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 160
	eH = Fn27900(m, c, 9326505, b)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.G0 = b + 672
	return
q:
	aL = 9226021
	goto r
a:
	return
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if uint32(aO) < uint32(aM) {
		goto S
	}
	aP = 9226062
T:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aP
	bY = Fn27900(m, c, 9225786, b+304)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aQ&64 != 0 {
		goto U
	}
	aR = aQ
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b3
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(aR&7)+uint32(_consts[14]))))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b4
	b5 = Fn27900(m, c, 9225946, b+288)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	aS = b7
	goto t
S:
	bX = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[15])))
	aP = bX
	goto T
U:
	b0 = Fn27903(m, 126, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aR = b2
	goto V
u:
	aT = 8433156
	goto v
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[15])))
	aV = b8
	goto x
y:
	cc = Fn27903(m, 126, c)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto z
A:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cf == 0 {
		goto l
	}
	cg = Fn27903(m, 47, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aW&1 != 0 {
		goto W
	}
	G = aW
X:
	if G&2 != 0 {
		goto Y
	}
	H = G
Z:
	if H&4 != 0 {
		goto aa
	}
	I = H
ab:
	if I&8 != 0 {
		goto ac
	}
	J = I
ad:
	if J&16 != 0 {
		goto ae
	}
	K = J
af:
	if K&32 != 0 {
		goto ag
	}
	L = K
ah:
	if L&64 != 0 {
		goto ai
	}
	N = L
aj:
	if N&128 != 0 {
		goto ak
	}
	O = N
al:
	if O&256 != 0 {
		goto am
	}
	P = O
an:
	if P&512 != 0 {
		goto ao
	}
	Q = P
ap:
	if Q&1024 != 0 {
		goto aq
	}
	R = Q
ar:
	if R&2048 != 0 {
		goto as
	}
	aX = R
at:
	if aX&4096 == 0 {
		goto l
	}
	cS = Fn27903(m, 74, c)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
l:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aY == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aY
	cU = Fn27900(m, c, 8431220, b+256)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
W:
	ci = Fn27903(m, 87, c)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = ck
	goto X
Y:
	cl = Fn27903(m, 119, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = cn
	goto Z
aa:
	co = Fn27903(m, 99, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = cq
	goto ab
ac:
	cr = Fn27903(m, 67, c)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = ct
	goto ad
ae:
	cu = Fn27903(m, 115, c)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = cw
	goto af
ag:
	cx = Fn27903(m, 116, c)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = cz
	goto ah
ai:
	cA = Fn27903(m, 98, c)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = cC
	goto aj
ak:
	cD = Fn27903(m, 66, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = cF
	goto al
am:
	cG = Fn27903(m, 72, c)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = cI
	goto an
ao:
	cJ = Fn27903(m, 104, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = cL
	goto ap
aq:
	cM = Fn27903(m, 76, c)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = cO
	goto ar
as:
	cP = Fn27903(m, 108, c)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aX = cR
	goto at
N:
	Fn1757(m, b+352, 256, l0+32)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = Fn27904(m, b+352, c)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto b
M:
	Fn1756(m, b+352, 256, l0+32)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = Fn27904(m, b+352, c)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0 + 32
	ex = Fn27900(m, c, 9265089, b+208)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
R:
	et = Fn1769(m, b+352, 256, l0+32)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = Fn27904(m, et, c)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto b
Q:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+660)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+644)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+636)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = int32(uint32(aI) >> 11)
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = int32(uint32(aI)>>5) & 63
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = aI << 1 & 62
	ep = Fn27791(m, b+352, 256, 9029980, b+624)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 352
	er = Fn27900(m, c, 9225801, b+192)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto b
P:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = int32(uint32(aH)>>9) + 80
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = aH & 31
	bD = int32(uint32(aH)>>5) & 15
	if 4294967284 <= uint32(bD-13) {
		goto aw
	}
	bE = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = bE
	el = Fn27791(m, b+352, 256, 9012263, b+624)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 352
	en = Fn27900(m, c, 9225801, b+176)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto b
O:
	bv = b + 352
	ef = m.G0
	y = ef - 16
	m.G0 = y
	o = l0 + 32
	E = 0
	if S == 54 {
		goto aA
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bz == 0 {
		aJ = E
		goto m
	}
	aG = bz
	bN = E
	bA = o
aB:
	bO = bN | base.I64_extend_i32_u(aG)&127
	if 0 <= base.I32_extend8_s(aG) {
		aJ = bO
		goto m
	}
	bP = bO << 7
	bB = bA + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC != 0 {
		aG = bC
		bN = bP
		bA = bB
		goto aB
	}
	aJ = bP
m:
	aK = aJ
n:
	*(*int64)(unsafe.Add(a, uint32(y))) = aK
	eh = Fn9111(m, bv, 256, 8889398, y)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.G0 = y + 16
	ej = Fn27904(m, bv, c)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto b
J:
	e8 = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = e8
	ed = Fn27900(m, c, 9098753, b+160)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
I:
	e7 = *(*float32)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_promote_f32(e7)
	eb = Fn27900(m, c, 9098753, b+144)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto b
K:
	eY = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	Fn1734(m, b+352, eY)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	if 253402318799 < bK {
		goto d
	}
	w = b + 624
	eZ = *(*int64)(unsafe.Add(a, uint32(b+616)))
	dZ = Fn27782(m, eZ, w)
	a = m.M
	if dZ < 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = 24458854
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = 0
	ax = w
aD:
	if ax == 0 {
		goto d
	}
	l = Fn27781(m, ax, b+352)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	d1 = 9355080
	d2 = m.G0
	n = d2 - 32
	m.G0 = n
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ay != 0 {
		goto aE
	}
aF:
	d4 = Fn27947(m, l, base.I32_extend8_s(ay))
	a = m.M
	x = d4
e:
	m.G0 = n + 32
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(x-l+l))) = uint8(d7)
	bu = l
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	d9 = Fn27900(m, c, 9225801, b+128)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto b
H:
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	if 253402318799 < bI {
		goto f
	}
	ap = b + 624
	bJ = *(*int64)(unsafe.Add(a, uint32(b+616)))
	if 18310926899920143615 <= uint64(bJ-67908586878892801) {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, _consts[17])) = 61
	aq = 0
aJ:
	if aq == 0 {
		goto f
	}
	j = Fn27781(m, aq, b+352)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	dP = 9355080
	dQ = m.G0
	k = dQ - 32
	m.G0 = k
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ar != 0 {
		goto aK
	}
aL:
	dS = Fn27947(m, j, base.I32_extend8_s(ar))
	a = m.M
	v = dS
g:
	m.G0 = k + 32
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(v-j+j))) = uint8(dV)
	bo = j
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	dX = Fn27900(m, c, 9225801, b+112)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
G:
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bH
	if 253402318799 < bH {
		goto h
	}
	t = b + 624
	eS = *(*int64)(unsafe.Add(a, uint32(b+616)))
	dB = Fn27782(m, eS, t)
	a = m.M
	if dB < 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 24458854
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 0
	ai = t
aO:
	if ai == 0 {
		goto h
	}
	h = Fn27781(m, ai, b+352)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	dD = 9355080
	dE = m.G0
	i = dE - 32
	m.G0 = i
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if aj != 0 {
		goto aP
	}
aQ:
	dG = Fn27947(m, h, base.I32_extend8_s(aj))
	a = m.M
	u = dG
i:
	m.G0 = i + 32
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(u-h+h))) = uint8(dJ)
	bh = h
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	dL = Fn27900(m, c, 9225801, b+96)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
E:
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO
	aa = b + 624
	bG = *(*int64)(unsafe.Add(a, uint32(b+616)))
	if 18310926899920143615 <= uint64(bG-67908586878892801) {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, _consts[17])) = 61
	ab = 0
aU:
	if ab == 0 {
		goto o
	}
	f = Fn27781(m, ab, b+352)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	dr = 9355080
	ds = m.G0
	g = ds - 32
	m.G0 = g
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ac != 0 {
		goto aV
	}
aW:
	du = Fn27947(m, f, base.I32_extend8_s(ac))
	a = m.M
	s = du
j:
	m.G0 = g + 32
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(s-f+f))) = uint8(dx)
	bb = f
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	dz = Fn27900(m, c, 9225801, b+80)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto b
D:
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eK
	q = b + 624
	eL = *(*int64)(unsafe.Add(a, uint32(b+616)))
	dd = Fn27782(m, eL, q)
	a = m.M
	if dd < 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 24458854
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 0
	T = q
aZ:
	if T == 0 {
		goto p
	}
	d = Fn27781(m, T, b+352)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	df = 9355080
	dg = m.G0
	e = dg - 32
	m.G0 = e
	U = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if U != 0 {
		goto a0
	}
a1:
	di = Fn27947(m, d, base.I32_extend8_s(U))
	a = m.M
	r = di
k:
	m.G0 = e + 32
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(r-d+d))) = uint8(dl)
	a4 = d
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	dn = Fn27900(m, c, 9225801, b - -64)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto b
C:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	Fn1722(m, c, l0+32, db)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
F:
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	c9 = Fn27900(m, c, 8886096, b+48)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
B:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c6
	c7 = Fn27900(m, c, 8961680, b+32)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
p:
	dm = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+367)) = dm
	eM = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eM
	eN = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eN
	a4 = b + 352
	goto a2
aY:
	*(*int32)(unsafe.Add(a, _consts[17])) = 61
	T = 0
	goto aZ
a3:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	V = 9355081
	W = U
a4:
	aZ = e + int32(uint32(W)>>3)&28
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = int32(int64(dj) | int64(a0<<(uint(W)%32)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a1 != 0 {
		V = V + a0
		W = a1
		goto a4
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a2 == 0 {
		r = d
		goto k
	}
	X = d
	Y = a2
a5:
	dk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(Y)>>3)&28)))
	if int32(uint32(dk)>>(uint(Y)%32))&1 != 0 {
		r = X
		goto k
	}
	Z = X + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a3 != 0 {
		X = Z
		Y = a3
		goto a5
	}
	r = Z
	goto k
a0:
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if dh != 0 {
		goto a3
	}
	goto a1
o:
	dy = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+367)) = dy
	eQ = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eQ
	eR = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eR
	bb = b + 352
	goto aX
aS:
	a5 = 0
	Fn27785(m, b+656, b+660, a5, b+664)
	a = m.M
	eP = int64(*(*int32)(unsafe.Add(a, uint32(aa)+36)))
	dp = Fn27782(m, bG+eP, aa)
	a = m.M
	if a5 <= dp {
		ab = aa
		goto aU
	}
	goto aT
a6:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	ad = 9355081
	ae = ac
a7:
	a6 = g + int32(uint32(ae)>>3)&28
	dv = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = int32(int64(dv) | int64(a7<<(uint(ae)%32)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a8 != 0 {
		ad = ad + a7
		ae = a8
		goto a7
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a9 == 0 {
		s = f
		goto j
	}
	af = f
	ag = a9
a8:
	dw = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ag)>>3)&28)))
	if int32(uint32(dw)>>(uint(ag)%32))&1 != 0 {
		s = af
		goto j
	}
	ah = af + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ba != 0 {
		af = ah
		ag = ba
		goto a8
	}
	s = ah
	goto j
aV:
	dt = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if dt != 0 {
		goto a6
	}
	goto aW
h:
	dK = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+367)) = dK
	eT = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eU
	bh = b + 352
	goto aR
aN:
	*(*int32)(unsafe.Add(a, _consts[17])) = 61
	ai = 0
	goto aO
a9:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(i))) = B
	ak = 9355081
	al = aj
ba:
	bc = i + int32(uint32(al)>>3)&28
	dH = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = int32(int64(dH) | int64(bd<<(uint(al)%32)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if be != 0 {
		ak = ak + bd
		al = be
		goto ba
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bf == 0 {
		u = h
		goto i
	}
	am = h
	an = bf
bb:
	dI = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(an)>>3)&28)))
	if int32(uint32(dI)>>(uint(an)%32))&1 != 0 {
		u = am
		goto i
	}
	ao = am + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bg != 0 {
		am = ao
		an = bg
		goto bb
	}
	u = ao
	goto i
aP:
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if dF != 0 {
		goto a9
	}
	goto aQ
f:
	dW = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+367)) = dW
	eW = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eW
	eX = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eX
	bo = b + 352
	goto aM
aH:
	bi = 0
	Fn27785(m, b+656, b+660, bi, b+664)
	a = m.M
	eV = int64(*(*int32)(unsafe.Add(a, uint32(ap)+36)))
	dN = Fn27782(m, bJ+eV, ap)
	a = m.M
	if bi <= dN {
		aq = ap
		goto aJ
	}
	goto aI
bc:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(k))) = C
	as = 9355081
	at = ar
bd:
	bj = k + int32(uint32(at)>>3)&28
	dT = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = int32(int64(dT) | int64(bk<<(uint(at)%32)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bl != 0 {
		as = as + bk
		at = bl
		goto bd
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bm == 0 {
		v = j
		goto g
	}
	au = j
	av = bm
be:
	dU = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(av)>>3)&28)))
	if int32(uint32(dU)>>(uint(av)%32))&1 != 0 {
		v = au
		goto g
	}
	aw = au + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bn != 0 {
		au = aw
		av = bn
		goto be
	}
	v = aw
	goto g
aK:
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if dR != 0 {
		goto bc
	}
	goto aL
d:
	d8 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+367)) = d8
	e0 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e0
	e1 = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e1
	bu = b + 352
	goto aG
aC:
	*(*int32)(unsafe.Add(a, _consts[17])) = 61
	ax = 0
	goto aD
bf:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(n))) = D
	az = 9355081
	aA = ay
bg:
	bp = n + int32(uint32(aA)>>3)&28
	d5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = int32(int64(d5) | int64(bq<<(uint(aA)%32)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if br != 0 {
		az = az + bq
		aA = br
		goto bg
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bs == 0 {
		x = l
		goto e
	}
	aB = l
	aC = bs
bh:
	d6 = *(*int32)(unsafe.Add(a, uint32(n+int32(uint32(aC)>>3)&28)))
	if int32(uint32(d6)>>(uint(aC)%32))&1 != 0 {
		x = aB
		goto e
	}
	aD = aB + 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bt != 0 {
		aB = aD
		aC = bt
		goto bh
	}
	x = aD
	goto e
aE:
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if d3 != 0 {
		goto bf
	}
	goto aF
aA:
	aE = 0
bi:
	bw = aE + 1
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aE+o))))
	if eg < 0 {
		aE = bw
		goto bi
	}
	bx = bw + o - 1
	if uint32(bx) < uint32(o) {
		aK = E
		goto n
	}
	aF = bx
	bL = E
bj:
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bM = (bL | e2&127) << 7
	by = aF - 1
	if uint32(o) <= uint32(by) {
		aF = by
		bL = bM
		goto bj
	}
	aK = bM
	goto n
aw:
	bE = bD - 1
	goto ax
ay:
	e3 = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+359)) = e3
	e4 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e4
	goto az
au:
	e5 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+359)) = e5
	e6 = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e6
	goto av
}
func Fn6322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, cF, O, Y, aY, cG, ah, aZ, cH, a0, cI, cJ, cK, Z, aa, ap int32
	var a1, a2, a3, cL, cM, N, a4, aq, a5, a6, a7, cN, cO, P, cP, ar int32
	var a8, a9, ba, cQ, ab, ac, bb, bc, bd, be, cR, bf, bg, Q, R, S int32
	var T, U, V, cS, bh, cT, cU, cV, cW, cX, cY, cZ, c0, c1, bi, c2 int32
	var as, at, bj, f, x, y, bk, z, A, r, s, W, t, u, v, w int32
	var c3, c4, c, bl, bm, c5, d, bn, bo, bp, au, av, bq, c6, br, c7 int32
	var bs, aw, bt, ax, c8, ad, c9, da, bu, db, dc, bv, dd, ay, bw, bx int32
	var az, aA, by, de, bz, df, bA, aB, bB, aC, dg, aD, ai, bC, aE, aF int32
	var bD, dh, bE, di, bF, aG, bG, aH, dj, ae, dk, dl, bH, dm, af, dn int32
	var do, bI, dp, dq, bJ, dr, ds, bK, bL, bM, aI, aJ, bN, dt, bO, du int32
	var bP, aK, bQ, aL, dv, dw, dx, aj, bR, bS, aM, aN, bT, dy, bU, dz int32
	var bV, aO, bW, aP, dA, dB, dC, bX, ak, bY, aQ, aR, bZ, dD, b0, dE int32
	var b1, aS, b2, aT, dF, dG, dH, b3, aU, aV, b4, dI, b5, dJ, b6, aW int32
	var b7, aX, dK, ag, dL, dM, b8, dN, dO, b9, dP, ca, dQ, e, g, h int32
	var i, j, k, l, n, o, p, q, cb, dR, dS, dT, dU, cc, I, J int32
	var K, L, cd, ce, cf, cg, ch, ci, dV, C, dW, dX, dY, dZ, d0, d1 int32
	var cj, d2, D, d3, d4, d5, d6, d7, d8, d9, ck, ea, E, eb, ec, ed int32
	var ee, ef, eg, cl, eh, F, ei, ej, cm, ek, el, em, en, eo, cn, ep int32
	var B, eq, er, es, co, et, eu, ev, ew, ex, cp, ey, G, ez, eA, cq int32
	var eB, eC, eD, eE, eF, cr, eG, H, eH, eI, eJ, eK, eL, eM, cs, eN int32
	var X, ct, eO, cu, eP, cv, eQ, cw, eR, cx, eS, cy, eT, cz, eU, cA int32
	var eV, cB, cC, cD, cE, al, am, an, ao, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int64
	var fd, fe, ff, fg int64
	b = 0
	cF = m.G0
	O = cF - 16
	m.G0 = O
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Y-6) <= 4294967290 {
		goto K
	}
	ah = l0 + 48
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aZ != 7 {
		goto L
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ah)))
	Z = cK
M:
	aa = 1
	if Y != aa {
		goto N
	}
	a4 = b
O:
	Q = a4
	R = b
	S = aa
	T = 1
	U = b
	V = b
e:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if cS == 0 {
		goto P
	}
	cU = *(*int32)(unsafe.Add(a, _consts[27]))
	if cU == 2 {
		goto Q
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cW == 1 {
		goto R
	}
	if Z != 0 {
		goto S
	}
	dS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dT = Fn11639(m, dS)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cc = b
	I = Q
	J = R
	K = dT
	L = b
	cd = S
	ce = T
	cf = U
	cg = 1
	ch = V
	ci = b
T:
	dV = *(*int32)(unsafe.Add(a, _consts[11]))
	if dV == 0 {
		goto U
	}
V:
	if K == 0 {
		goto f
	}
W:
	ct = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ct&64 != 0 {
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	cu = eO - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto f
	}
	if ct&128 != 0 {
		goto X
	}
	Fn9438(m, K)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
f:
	if cc <= 0 {
		goto b
	}
	if I == 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if cv&64 != 0 {
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(I)))
	cw = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = cw
	if cw != 0 {
		goto g
	}
	if cv&128 != 0 {
		goto Y
	}
	Fn9438(m, I)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
g:
	if J == 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if cx&64 != 0 {
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(J)))
	cy = eS - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = cy
	if cy != 0 {
		goto h
	}
	if cx&128 != 0 {
		goto Z
	}
	Fn9438(m, J)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
h:
	if L == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if cz&64 != 0 {
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(L)))
	cA = eU - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = cA
	if cA != 0 {
		goto b
	}
	if cz&128 != 0 {
		goto aa
	}
	Fn9438(m, L)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
b:
	m.G0 = O + 16
	return
i:
	Fn9525(m, al, an, 0, ao, am)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto b
K:
	aY = 1
	Fn9524(m, aY, 5)
	a = m.M
	cG = m.ExcPending
	if cG == 0 {
		al = aY
		am = b
		an = b
		ao = 0
		goto i
	}
a:
	return
l:
	Z = 0
	goto M
L:
	if aZ == 4 {
		goto ab
	}
	a0 = 1
	cI = Fn9548(m, ah, O+12, a0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto l
	}
	al = 9
	am = ah
	an = a0
	ao = 8
	goto i
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cH
	goto l
m:
	al = 9
	am = cD
	an = cE
	ao = 5
	goto i
n:
	al = 9
	am = cB
	an = cC
	ao = 3
	goto i
ac:
	aq = l0 + 80
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a5 != 6 {
		goto ad
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aq)))
	P = cO
o:
	if Y == 3 {
		goto ae
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	ar = (cP - 1) & 255
	if 3 <= uint32(ar) {
		goto af
	}
	ab = base.B2i32(ar == 0)
	ac = base.B2i32(ar == 2)
ag:
	if Y != 5 {
		Q = N
		R = P
		S = aa
		T = ab
		U = b
		V = ac
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bb == 3 {
		goto ah
	}
	switch bb - 1 {
	case 0:
		bg = aa
		goto p
	case 1:
		goto ai
	default:
	}
	bc = 5
	bd = l0 + 112
	be = Fn9545(m, bd, bc)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if be == 2 {
		cB = bd
		cC = bc
		goto n
	}
	bf = 0
	Q = N
	R = P
	S = bf
	T = ab
	U = base.B2i32(be != bf)
	V = ac
	goto e
N:
	ap = l0 - -64
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a1 != 6 {
		goto aj
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	N = cM
q:
	if 3 <= uint32(Y) {
		goto ac
	}
	a4 = N
	goto O
aj:
	if a1 == 1 {
		N = b
		goto q
	}
	a2 = 2
	a3 = Fn9542(m, ap, a2)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if a3 != 0 {
		N = a3
		goto q
	}
	cD = ap
	cE = a2
	goto m
ad:
	if a5 == 1 {
		P = b
		goto o
	}
	a6 = 3
	a7 = Fn9542(m, aq, a6)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if a7 == 0 {
		cD = aq
		cE = a6
		goto m
	}
	P = a7
	goto o
ae:
	Q = N
	R = P
	S = aa
	T = 1
	U = b
	V = b
	goto e
af:
	a8 = 4
	a9 = l0 + 96
	ba = Fn9545(m, a9, a8)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if ba == 2 {
		cB = a9
		cC = a8
		goto n
	}
	ab = b
	ac = base.B2i32(ba != 0)
	goto ag
ah:
	Q = N
	R = P
	S = 0
	T = ab
	U = 1
	V = ac
	goto e
p:
	Q = N
	R = P
	S = bg
	T = ab
	U = b
	V = ac
	goto e
ai:
	bg = 0
	goto p
P:
	bh = 0
	Fn8924(m, bh, 2, 8927883, bh)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
Q:
	Fn6317(m, 2, 8775899)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	Fn6315(m, 8461932)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
S:
	if Q != 0 {
		goto ak
	}
	if R != 0 {
		goto al
	}
	if T == 0 {
		goto am
	}
	if S == 0 {
		goto an
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if bi != 0 {
		goto ao
	}
ap:
	Fn9533(m, 1, 8409393, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
ak:
	Fn9533(m, 2, 8414135, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
al:
	Fn9533(m, 3, 8414135, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
am:
	Fn9533(m, 4, 8414135, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
an:
	Fn9533(m, 5, 8414135, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto b
ao:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	as = 1
	at = 0
	bj = at
	f = b
	x = at
	y = at
	bk = bi
	z = b
	A = b
	r = as
	s = as
	W = c2
	t = U
	u = as
	v = V
	w = b
aq:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if c3&4 != 0 {
		goto ar
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	c = c4
	bl = W + 24
as:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if bm == 0 {
		e = f
		g = x
		h = y
		i = z
		j = A
		k = r
		l = s
		n = t
		o = u
		p = v
		q = w
		goto c
	}
	if c != 0 {
		goto at
	}
	ca = 0
	Fn8924(m, ca, 2, 8496670, ca)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	e = f
	g = x
	h = y
	i = z
	j = A
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
c:
	cb = bk - 1
	if cb != 0 {
		bj = c
		f = e
		x = g
		y = h
		bk = cb
		z = i
		A = j
		r = k
		s = l
		W = bl
		t = n
		u = o
		v = p
		w = q
		goto aq
	}
	if e != 0 {
		cc = e
		I = g
		J = h
		K = i
		L = j
		cd = k
		ce = l
		cf = n
		cg = o
		ch = p
		ci = q
		goto T
	}
	goto ap
ar:
	c = bj
	bl = W + 16
	goto as
at:
	if bm == 10 {
		goto au
	}
	d = W
av:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bn == 8 {
		goto aw
	}
	ay = bn
ax:
	if ay == 4 {
		goto ay
	}
	aD = ay
az:
	if aD != 6 {
		aj = aD
		goto j
	}
	ai = c + 16
	bC = 8675213
	if ai == bC {
		goto aA
	}
	aE = ai
	aF = bC
	bD = 6
aB:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[29]))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[29]))))
	if bE == bF {
		goto aC
	}
	aH = bE - bF
r:
	if aH != 0 {
		goto aD
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dj != 6 {
		goto aE
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if dk&64 != 0 {
		bK = ae
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ae)))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dl + bH
	e = f + bH
	g = x
	h = ae
	i = z
	j = A
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
	goto c
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	d = c5 + 8
	goto av
aw:
	bo = c + 16
	bp = 8819526
	if bo == bp {
		goto aF
	}
	au = bo
	av = bp
	bq = 8
aG:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[29]))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[29]))))
	if br == bs {
		goto aH
	}
	ax = br - bs
t:
	if ax == 0 {
		goto aI
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = dd
	goto ax
aF:
	ax = 0
	goto t
aJ:
	ax = 0
	goto t
aH:
	aw = 1
	bt = bq - aw
	if bt != 0 {
		au = au + aw
		av = av + aw
		bq = bt
		goto aG
	}
	goto aJ
aI:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if c8 == 6 {
		goto aK
	}
	db = Fn11646(m, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bv = db
aL:
	e = f + 1
	g = x
	h = y
	i = bv
	j = A
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
	goto c
aK:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if c9&64 != 0 {
		bv = ad
		goto aL
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = da + bu
	e = f + bu
	g = x
	h = y
	i = ad
	j = A
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
	goto c
j:
	if aj == 11 {
		goto aM
	}
	bX = aj
aN:
	if bX != 8 {
		goto k
	}
	ak = c + 16
	bY = 8401484
	if ak == bY {
		goto aO
	}
	aQ = ak
	aR = bY
	bZ = 8
aP:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[29]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[29]))))
	if b0 == b1 {
		goto aQ
	}
	aT = b0 - b1
u:
	if aT == 0 {
		goto aR
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dH != 8 {
		goto k
	}
	b3 = 8786856
	if ak == b3 {
		goto aS
	}
	aU = ak
	aV = b3
	b4 = 8
aT:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[29]))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[29]))))
	if b5 == b6 {
		goto aU
	}
	aX = b5 - b6
v:
	if aX != 0 {
		goto k
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dK == 6 {
		goto aV
	}
	dN = Fn11646(m, d)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b9 = dN
aW:
	e = f + 1
	g = x
	h = y
	i = z
	j = b9
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
	goto c
aD:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bL != 6 {
		aj = bL
		goto j
	}
	bM = 8805228
	if ai == bM {
		goto aX
	}
	aI = ai
	aJ = bM
	bN = 6
aY:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[29]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[29]))))
	if bO == bP {
		goto aZ
	}
	aL = bO - bP
w:
	if aL == 0 {
		goto a0
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = dx
	goto j
s:
	e = f + 1
	g = x
	h = bK
	i = z
	j = A
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
	goto c
aE:
	dr = Fn11646(m, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bK = dr
	goto s
a1:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dm == 6 {
		goto a2
	}
	dp = Fn11646(m, d)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bJ = dp
a3:
	e = f + 1
	g = bJ
	h = y
	i = z
	j = A
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
	goto c
ay:
	bw = c + 16
	bx = 8738387
	if bw == bx {
		goto a4
	}
	az = bw
	aA = bx
	by = 4
a5:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[29]))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(df)+uint32(_consts[29]))))
	if bz == bA {
		goto a6
	}
	aC = bz - bA
x:
	if aC == 0 {
		goto a1
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = dg
	goto az
a4:
	aC = 0
	goto x
a7:
	aC = 0
	goto x
a6:
	aB = 1
	bB = by - aB
	if bB != 0 {
		az = az + aB
		aA = aA + aB
		by = bB
		goto a5
	}
	goto a7
aA:
	aH = 0
	goto r
a8:
	aH = 0
	goto r
aC:
	aG = 1
	bG = bD - aG
	if bG != 0 {
		aE = aE + aG
		aF = aF + aG
		bD = bG
		goto aB
	}
	goto a8
a2:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if dn&64 != 0 {
		bJ = af
		goto a3
	}
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(af))) = do + bI
	e = f + bI
	g = af
	h = y
	i = z
	j = A
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
	goto c
aX:
	aL = 0
	goto w
a9:
	aL = 0
	goto w
aZ:
	aK = 1
	bQ = bN - aK
	if bQ != 0 {
		aI = aI + aK
		aJ = aJ + aK
		bN = bQ
		goto aY
	}
	goto a9
a0:
	dv = Fn11659(m, d)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	e = f + 1
	g = x
	h = y
	i = z
	j = A
	k = r
	l = 0
	n = t
	o = u
	p = dv
	q = w
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	Fn8924(m, 0, 2, 9283015, O)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	e = f
	g = x
	h = y
	i = z
	j = A
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
	goto c
aM:
	bR = c + 16
	bS = 8920470
	if bR == bS {
		goto ba
	}
	aM = bR
	aN = bS
	bT = 11
bb:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[29]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[29]))))
	if bU == bV {
		goto bc
	}
	aP = bU - bV
y:
	if aP == 0 {
		goto bd
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = dC
	goto aN
ba:
	aP = 0
	goto y
be:
	aP = 0
	goto y
bc:
	aO = 1
	bW = bT - aO
	if bW != 0 {
		aM = aM + aO
		aN = aN + aO
		bT = bW
		goto bb
	}
	goto be
bd:
	dA = Fn11659(m, d)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	e = f + 1
	g = x
	h = y
	i = z
	j = A
	k = r
	l = s
	n = t
	o = 0
	p = v
	q = dA
	goto c
aO:
	aT = 0
	goto u
bf:
	aT = 0
	goto u
aQ:
	aS = 1
	b2 = bZ - aS
	if b2 != 0 {
		aQ = aQ + aS
		aR = aR + aS
		bZ = b2
		goto aP
	}
	goto bf
aR:
	dF = Fn11659(m, d)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	e = f + 1
	g = x
	h = y
	i = z
	j = A
	k = 0
	l = s
	n = dF
	o = u
	p = v
	q = w
	goto c
aS:
	aX = 0
	goto v
bg:
	aX = 0
	goto v
aU:
	aW = 1
	b7 = b4 - aW
	if b7 != 0 {
		aU = aU + aW
		aV = aV + aW
		b4 = b7
		goto aT
	}
	goto bg
aV:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if dL&64 != 0 {
		b9 = ag
		goto aW
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM + b8
	e = f + b8
	g = x
	h = y
	i = z
	j = ag
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
	goto c
U:
	if K == 0 {
		goto bh
	}
	C = Fn9461(m)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 98784247808
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+39)) = uint8(dX)
	eX = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(C)+31)) = eZ
	dY = Fn11407(m, C, K)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if d0&64 != 0 {
		goto z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	cj = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto z
	}
	Fn9438(m, C)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
z:
	if dY == -1 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto W
	}
bh:
	if I == 0 {
		goto A
	}
	D = Fn9461(m)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+35)) = uint8(d4)
	e0 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = e0
	e1 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = e1
	d5 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(D)+31)) = d5
	d6 = Fn11407(m, D, I)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if d8&64 != 0 {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(D)))
	ck = d9 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ck
	if ck != 0 {
		goto B
	}
	Fn9438(m, D)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
B:
	if d6 != -1 {
		goto A
	}
	X = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	goto V
A:
	if J == 0 {
		goto bi
	}
	E = Fn9461(m)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+37)) = uint8(ec)
	e2 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = e3
	e4 = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(E)+29)) = e4
	ed = Fn11407(m, E, J)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if ef&64 != 0 {
		goto C
	}
	eg = *(*int32)(unsafe.Add(a, uint32(E)))
	cl = eg - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto C
	}
	Fn9438(m, E)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
C:
	if ed == -1 {
		X = 2
		goto d
	}
bi:
	if ce != 0 {
		goto bj
	}
	F = Fn9461(m)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+37)) = uint8(ej)
	e5 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = e6
	e7 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(F)+29)) = e7
	if ch&1 != 0 {
		goto bk
	}
	cm = 192
bl:
	ek = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[42])))
	el = Fn11407(m, F, ek)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if en&64 != 0 {
		goto D
	}
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	cn = eo - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto D
	}
	Fn9438(m, F)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
D:
	if el == -1 {
		X = 2
		goto d
	}
bj:
	if cg != 0 {
		goto E
	}
	B = Fn9462(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 111669149696
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+42)) = uint8(er)
	e8 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = e8
	e9 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = e9
	fa = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = fa
	es = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(B)+40)) = uint16(es)
	if ci&1 != 0 {
		goto bm
	}
	co = 192
bn:
	et = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[42])))
	eu = Fn11407(m, B, et)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if ew&64 != 0 {
		goto F
	}
	ex = *(*int32)(unsafe.Add(a, uint32(B)))
	cp = ex - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto F
	}
	Fn9438(m, B)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
F:
	if eu != -1 {
		goto E
	}
	X = 2
	goto d
bk:
	cm = 196
	goto bl
E:
	if cd != 0 {
		goto G
	}
	G = Fn9461(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 98784247808
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+39)) = uint8(eA)
	fb = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fc
	fd = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(G)+31)) = fd
	if cf&1 != 0 {
		goto bo
	}
	cq = 192
bp:
	eB = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[42])))
	eC = Fn11407(m, G, eB)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if eE&64 != 0 {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	cr = eF - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = cr
	if cr != 0 {
		goto H
	}
	Fn9438(m, G)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
H:
	if eC != -1 {
		goto G
	}
	X = 2
	goto d
bm:
	co = 196
	goto bn
G:
	if L == 0 {
		goto I
	}
	H = Fn9461(m)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 98784247808
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+39)) = uint8(eI)
	fe = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = fe
	ff = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(H)+31)) = fg
	eJ = Fn11407(m, H, L)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if eL&64 != 0 {
		goto J
	}
	eM = *(*int32)(unsafe.Add(a, uint32(H)))
	cs = eM - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = cs
	if cs != 0 {
		goto J
	}
	Fn9438(m, H)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
J:
	if eJ != -1 {
		goto I
	}
	X = 2
	goto d
bo:
	cq = 196
	goto bp
I:
	X = 3
	goto d
X:
	Fn27978(m, K)
	a = m.M
	goto f
Y:
	Fn27978(m, I)
	a = m.M
	goto g
Z:
	Fn27978(m, J)
	a = m.M
	goto h
aa:
	Fn27978(m, L)
	a = m.M
	goto b
}
func Fn6535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, n, bf, bg int32
	var bh, bi, c, bj, o, p, q, S, r, bk, T, bl, U, bm, V, bn int32
	var W, X, bo, bp, Y, i, bq, b, z, s, Z, aa, ab, ac, ad, A int32
	var ae, af, ag, ah, B, ai, aj, ak, al, am, C, an, ao, ap, aq, D int32
	var ar, as, at, au, av, E, aw, ax, ay, az, F, aA, aB, aC, aD, G int32
	var t, u, aE, aF, H, br, aG, bs, aH, bt, aI, bu, aJ, aK, I, aL int32
	var v, bv, aM, J, aN, K, bw, aO, bx, L, aP, aQ, by, aR, bz, aS int32
	var aT, bA, aU, aV, N, bB, bC, aW, aX, w, e, k, x, f, O, bD int32
	var g, l, aY, aZ, bE, P, Q, bF, h, R, y, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, a0, bS, a1, a2, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, j int64
	_ = bV
	a3 = m.G0
	d = a3 - 32
	m.G0 = d
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 28
	a5 = Fn9560(m, a4, 8514385, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == -1 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a9 != 32 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bc != 32 {
		goto e
	}
	n = Fn9463(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	bg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bi = m.G0
	c = bi - 320
	m.G0 = c
	bj = Fn27435(m, c, bh)
	a = m.M
	if bj == 0 {
		goto f
	}
	a2 = -1
g:
	m.G0 = c + 320
	if a2 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+48)) = uint8(bX)
b:
	m.G0 = d + 32
	return
a:
	return
c:
	a7 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn6476(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
d:
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9536(m, ba, 1, 8748556, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
e:
	bd = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9536(m, bd, 2, 8746367, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
f:
	o = n + 16
	p = -32
i:
	q = p + o
	S = 32
	r = p + bg
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r+S))))
	*(*uint8)(unsafe.Add(a, uint32(q+S))) = uint8(bk)
	T = 33
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r+T))))
	*(*uint8)(unsafe.Add(a, uint32(q+T))) = uint8(bl)
	U = 34
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r+U))))
	*(*uint8)(unsafe.Add(a, uint32(q+U))) = uint8(bm)
	V = 35
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r+V))))
	*(*uint8)(unsafe.Add(a, uint32(q+V))) = uint8(bn)
	W = p + 4
	if W != 0 {
		p = W
		goto i
	}
	X = n + 47
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bp = bo & 127
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bp)
	Y = 160
	i = c + Y
	bq = m.G0
	b = bq - 4032
	m.G0 = b
	Fn27421(m, b+Y, c)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c+56)))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c+72)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(c+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(c+104)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(c+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(c+88)))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(c+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = cc
	z = b + 3528
	s = b + 3808
	Fn27424(m, z, s)
	a = m.M
	Z = b + 2408
	aa = b + 3648
	Fn27416(m, Z, z, aa)
	a = m.M
	ab = b + 3568
	ac = b + 3608
	Fn27416(m, b+2448, ab, ac)
	a = m.M
	Fn27416(m, b+2488, ac, aa)
	a = m.M
	Fn27416(m, b+2528, z, ab)
	a = m.M
	ad = b + 320
	Fn27421(m, ad, Z)
	a = m.M
	A = b + 3368
	Fn27417(m, A, c, ad)
	a = m.M
	ae = b + 2248
	af = b + 3488
	Fn27416(m, ae, A, af)
	a = m.M
	ag = b + 3408
	ah = b + 3448
	Fn27416(m, b+2288, ag, ah)
	a = m.M
	Fn27416(m, b+2328, ah, af)
	a = m.M
	Fn27416(m, b+2368, A, ag)
	a = m.M
	Fn27421(m, b+480, ae)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = cr
	B = b + 3208
	Fn27424(m, B, s)
	a = m.M
	ai = b + 2088
	aj = b + 3328
	Fn27416(m, ai, B, aj)
	a = m.M
	ak = b + 3248
	al = b + 3288
	Fn27416(m, b+2128, ak, al)
	a = m.M
	Fn27416(m, b+2168, al, aj)
	a = m.M
	Fn27416(m, b+2208, B, ak)
	a = m.M
	am = b + 640
	Fn27421(m, am, ai)
	a = m.M
	C = b + 3048
	Fn27417(m, C, c, am)
	a = m.M
	an = b + 1928
	ao = b + 3168
	Fn27416(m, an, C, ao)
	a = m.M
	ap = b + 3088
	aq = b + 3128
	Fn27416(m, b+1968, ap, aq)
	a = m.M
	Fn27416(m, b+2008, aq, ao)
	a = m.M
	Fn27416(m, b+2048, C, ap)
	a = m.M
	Fn27421(m, b+800, an)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = cG
	D = b + 2888
	Fn27424(m, D, s)
	a = m.M
	ar = b + 1768
	as = b + 3008
	Fn27416(m, ar, D, as)
	a = m.M
	at = b + 2928
	au = b + 2968
	Fn27416(m, b+1808, at, au)
	a = m.M
	Fn27416(m, b+1848, au, as)
	a = m.M
	Fn27416(m, b+1888, D, at)
	a = m.M
	av = b + 960
	Fn27421(m, av, ar)
	a = m.M
	E = b + 2728
	Fn27417(m, E, c, av)
	a = m.M
	aw = b + 1608
	ax = b + 2848
	Fn27416(m, aw, E, ax)
	a = m.M
	ay = b + 2768
	az = b + 2808
	Fn27416(m, b+1648, ay, az)
	a = m.M
	Fn27416(m, b+1688, az, ax)
	a = m.M
	Fn27416(m, b+1728, E, ay)
	a = m.M
	Fn27421(m, b+1120, aw)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = cV
	F = b + 2568
	Fn27424(m, F, s)
	a = m.M
	aA = b + 1448
	aB = b + 2688
	Fn27416(m, aA, F, aB)
	a = m.M
	aC = b + 2608
	aD = b + 2648
	Fn27416(m, b+1488, aC, aD)
	a = m.M
	Fn27416(m, b+1528, aD, aB)
	a = m.M
	Fn27416(m, b+1568, F, aC)
	a = m.M
	Fn27421(m, b+1280, aA)
	a = m.M
	G = 0
	t = o
j:
	u = b + 3968 + G
	aE = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = 4
	br = int32(uint32(aF) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+aE))) = uint8(br)
	aG = 15
	bs = aF & aG
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bs)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t+aE))))
	bt = int32(uint32(aH) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+3))) = uint8(bt)
	aI = 2
	bu = aH & aG
	*(*uint8)(unsafe.Add(a, uint32(u+aI))) = uint8(bu)
	aJ = G + H
	if aJ != 64 {
		G = aJ
		t = t + aI
		goto j
	}
	aK = 0
	I = aK
	aL = aK
k:
	v = b + 3968 + I
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aM = bv + aL
	J = 8
	aN = aM + J
	K = 240
	bw = aM - aN&K
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bw)
	aO = v + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	L = 4
	aP = bx + base.I32_extend8_s(aN)>>(uint(L)%32)
	aQ = aP + J
	by = aP - aQ&K
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(by)
	aR = v + 2
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = bz + base.I32_extend8_s(aQ)>>(uint(L)%32)
	aT = aS + J
	bA = aS - aT&K
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(bA)
	aU = base.I32_extend8_s(aT) >> (uint(L) % 32)
	aV = I + 3
	if aV != 63 {
		I = aV
		aL = aU
		goto k
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = j
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c+204))) = j
	N = c + 200
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*int64)(unsafe.Add(a, uint32(c+212))) = j
	*(*int64)(unsafe.Add(a, uint32(c+220))) = j
	*(*int64)(unsafe.Add(a, uint32(c+228))) = j
	*(*int64)(unsafe.Add(a, uint32(c+236))) = 4294967296
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4031)))
	bC = bB + aU
	*(*uint8)(unsafe.Add(a, uint32(b)+4031)) = uint8(bC)
	base.MemoryFill(m, c+244, int32(0), int32(76))
	aW = c + 280
	aX = c + 240
	w = b + 3768
	e = b + 3888
	k = b + 3848
	x = b + 3728
	f = b + 3928
	O = 63
l:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(b+3968+O))))
	Fn27426(m, b, b+160, bD)
	a = m.M
	g = b + 3808
	Fn27417(m, g, i, b)
	a = m.M
	l = b + 3688
	Fn27416(m, l, g, f)
	a = m.M
	Fn27416(m, x, k, e)
	a = m.M
	Fn27416(m, w, e, f)
	a = m.M
	Fn27424(m, g, l)
	a = m.M
	Fn27416(m, l, g, f)
	a = m.M
	Fn27416(m, x, k, e)
	a = m.M
	Fn27416(m, w, e, f)
	a = m.M
	Fn27424(m, g, l)
	a = m.M
	Fn27416(m, l, g, f)
	a = m.M
	Fn27416(m, x, k, e)
	a = m.M
	Fn27416(m, w, e, f)
	a = m.M
	Fn27424(m, g, l)
	a = m.M
	Fn27416(m, l, g, f)
	a = m.M
	Fn27416(m, x, k, e)
	a = m.M
	Fn27416(m, w, e, f)
	a = m.M
	Fn27424(m, g, l)
	a = m.M
	Fn27416(m, i, g, f)
	a = m.M
	Fn27416(m, N, k, e)
	a = m.M
	Fn27416(m, aX, e, f)
	a = m.M
	Fn27416(m, aW, g, k)
	a = m.M
	aY = O - 1
	if aY != 0 {
		O = aY
		goto l
	}
	aZ = 160
	bE = int32(*(*int8)(unsafe.Add(a, uint32(b)+3968)))
	Fn27426(m, b, b+aZ, bE)
	a = m.M
	P = b + 3808
	Fn27417(m, P, i, b)
	a = m.M
	Fn27416(m, i, P, f)
	a = m.M
	Fn27416(m, N, k, e)
	a = m.M
	Fn27416(m, aX, e, f)
	a = m.M
	Fn27416(m, aW, P, k)
	a = m.M
	m.G0 = b + 4032
	Fn27437(m, o, c+aZ)
	a = m.M
	Q = 0
	bF = m.G0
	h = bF - 16
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(Q)
	R = Q
m:
	y = o + R
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	bI = bG | bH
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(bI)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	bL = bJ | bK
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	bO = bM | bN
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	bR = bP | bQ
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(bR)
	a0 = R + 4
	if 32 != a0 {
		R = a0
		goto m
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	if int32(uint32(bS-1)>>31) != 0 {
		goto n
	}
	a1 = Q
o:
	a2 = a1
	goto g
n:
	a1 = -1
	goto o
h:
	Fn9438(m, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[53]))
	bV = Fn9980(m, bU, 8468391, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, u, bM, eG, eH, bN, aM, eI, bO, i, eJ, v, eK, bP, bQ, eL int32
	var w, bR, bS, al, eM, bT, R, eN, eO, eP, eQ, eR, aN, aO, S, x int32
	var T, U, j, aP, aQ, bU, bV, eS, y, bW, V, eT, eU, eV, eW, eX int32
	var bX, bY, bZ, b0, b1, b2, b3, r, b4, b5, aR, aS, b6, b7, b8, am int32
	var an, ao, aT, aU, b9, o, ap, c, eY, eZ, d, aV, ca, e0, e1, e2 int32
	var cb, e3, e4, e5, cc, e6, e7, cd, ce, cf, cg, ch, ci, cj, s, ck int32
	var e, e8, cl, aW, e9, cm, cn, co, cp, z, A, cq, cr, aX, aY, aZ int32
	var a0, a1, cs, ct, a2, B, fa, aq, ar, cu, fb, a3, fc, cv, cw, fd int32
	var a4, fe, cx, a5, cy, cz, ff, a6, fg, W, C, as, fh, fi, cA, at int32
	var cB, a7, au, cC, fj, fk, av, fl, fm, a8, cD, cE, fn, cF, D, cG int32
	var cH, aw, fo, fp, a9, fq, ba, cI, cJ, cK, cL, cM, ax, E, F, fr int32
	var cN, ay, cO, fs, cP, ft, cQ, fu, cR, bb, bc, bd, be, cS, fv, cT int32
	var cU, cV, fw, fx, cW, G, b, cX, fy, cY, cZ, X, c0, az, aA, bf int32
	var fz, bg, fA, bh, c1, fB, c2, fC, c3, fD, c4, bi, fE, fF, c5, fG int32
	var c6, c7, fH, c8, fI, c9, bj, bk, da, db, fJ, dc, aB, dd, fK, de int32
	var df, dg, dh, g, fL, fM, fN, fO, di, fP, dj, dk, fQ, Y, Z, fR int32
	var dl, aC, dm, dn, fS, fT, do, fU, fV, fW, dp, fX, fY, aD, dq, bl int32
	var fZ, f0, dr, f1, f2, f3, bm, bn, ds, f4, f, h, aa, f5, dt, H int32
	var du, bo, I, p, dv, dw, f6, f7, dx, f8, f9, ga, dy, gb, bp, bq int32
	var dz, dA, dB, ab, br, dC, dD, gc, gd, bs, dE, dF, dG, dH, bt, J int32
	var ac, ge, bu, dI, dJ, ad, gf, bv, dK, dL, bw, dM, bx, dN, q, dO int32
	var ae, af, k, K, dP, dQ, gg, gh, dR, gi, gj, gk, dS, gl, l, aE int32
	var ag, by, dT, dU, bz, gm, dV, ah, gn, gp, gq, aF, L, gr, dW, gs int32
	var gt, dX, gu, dY, n, bA, gv, bB, dZ, d0, bC, aG, ai, N, gw, bD int32
	var d1, d2, aj, gx, bE, d3, d4, bF, d5, d6, aH, O, d7, d8, d9, bG int32
	var ea, bH, eb, ak, aI, gy, ec, P, bI, ed, ee, gz, gA, gB, ef, Q int32
	var gC, eg, gD, gE, eh, gF, ei, ej, aJ, aK, ek, el, em, gG, en, gH int32
	var eo, ep, gI, gJ, eq, gK, er, gL, bJ, bK, gM, es, gN, et, gO, eu int32
	var bL, ev, t, gP, ew, gQ, ex, gR, ey, gS, ez, eA, gT, eB, gU, gV int32
	var gW, gX, gY, eC, gZ, eD, g0, eE, g1, eF, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg int64
	_ = e6
	aL = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == aL {
		goto E
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if eH&8 == 0 {
		goto F
	}
	bN = 10
G:
	aM = 0
	Fn9525(m, bN, u, aM, aM, aM)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	return
F:
	bO = l0 + 48
	i = Fn9493(m, u, 4)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	v = Fn9493(m, u, 4)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bP == 10 {
		goto H
	}
	w = bO
	bR = bP
I:
	bS = bR & 255
	if bS != 7 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	eN = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(eN) < 2 {
		goto m
	}
	eO = Fn11278(m, R)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(w))) = eO
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if eQ&64 != 0 {
		goto m
	}
	eR = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = eR - 1
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	aN = 1
	if u == aN {
		goto K
	}
	aO = 1
	S = l0 - -64
	x = aN
	T = aL
	U = aO
	j = 4
	aP = aO
	aQ = aO
L:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(S+8))))
	if bU == 10 {
		goto M
	}
	y = S
	bW = bU
N:
	switch bW&255 - 4 {
	case 0:
		goto O
	default:
	case 3:
		goto P
	}
	eC = x + 1
Q:
	Fn9532(m, eC, 8766874, 0)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
e:
	Fn9438(m, v)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	return
E:
	bM = 1
	Fn9524(m, bM, -1)
	a = m.M
	eG = m.ExcPending
	if eG == 0 {
		bN = bM
		goto G
	}
a:
	return
n:
	Fn9532(m, eF, 8930689, 0)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto e
o:
	Fn9532(m, eE, 8930689, 0)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto e
p:
	Fn9533(m, eD, 8766848, 0)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto e
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+16)))
	w = bQ + 8
	bR = eL
	goto I
J:
	al = 1
	if bS != 4 {
		eC = al
		goto Q
	}
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	bT = eM & -9
	if 6 < uint32(bT) {
		eD = al
		goto p
	}
	if int32(1)<<(uint(bT)%32)&103 == 0 {
		eF = al
		goto n
	}
	eE = al
	goto o
q:
	eY = *(*int32)(unsafe.Add(a, uint32(i)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	d = *(*int32)(unsafe.Add(a, uint32(eZ)+24))
	if uint32(c) < 2 {
		goto r
	}
	aV = i + 4
	ca = c - 1
R:
	e0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+24))
	if d == e2 {
		goto S
	}
	Fn11873(m, 8460011, 0)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto e
K:
	o = aN
	ap = aL
	c = 1
	goto q
T:
	o = base.B2i32(ao == 4)
	ap = am
	c = an
	goto q
f:
	b9 = x + 1
	if u != b9 {
		S = S + 16
		x = b9
		T = am
		U = an
		j = ao
		aP = aT
		aQ = aU
		goto L
	}
	goto T
O:
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	b6 = aS & -9
	if uint32(b6) <= 6 {
		goto U
	}
	eD = x + 1
	goto p
P:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	eT = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(eT) < 2 {
		goto s
	}
	eU = Fn11278(m, V)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(y))) = eU
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if eW&64 != 0 {
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = eX - 1
s:
	switch T&-9 - 1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	case 4:
		goto X
	case 5:
		goto Y
	}
	if j == 4 {
		goto Z
	}
	b3 = 5657
aa:
	r = b3
c:
	b4 = U << 2
	*(*int32)(unsafe.Add(a, uint32(i+b4))) = y
	b5 = 4
	*(*int32)(unsafe.Add(a, uint32(b4+v-b5))) = r
	aR = 1
	am = 0
	an = U + aR
	ao = b5
	aT = aR
	aU = aR
	goto f
M:
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+16)))
	y = bV + 8
	bW = eS
	goto N
X:
	if j == 4 {
		goto ab
	}
	b2 = 5656
ac:
	r = b2
	goto c
Y:
	if j == 4 {
		goto ad
	}
	b0 = 5654
ae:
	if T&8 != 0 {
		r = b0
		goto c
	}
	if j == 4 {
		goto af
	}
	b1 = 5655
ag:
	r = b1
	goto c
W:
	if j == 4 {
		goto ah
	}
	bY = 5652
ai:
	if T&8 != 0 {
		r = bY
		goto c
	}
	if j == 4 {
		goto aj
	}
	bZ = 5653
ak:
	r = bZ
	goto c
V:
	if j == 4 {
		goto al
	}
	bX = 5651
am:
	r = bX
	goto c
al:
	bX = 5637
	goto am
ah:
	bY = 5638
	goto ai
aj:
	bZ = 5639
	goto ak
ad:
	b0 = 5640
	goto ae
af:
	b1 = 5641
	goto ag
ab:
	b2 = 5642
	goto ac
Z:
	b3 = 5643
	goto aa
U:
	if int32(1)<<(uint(b6)%32)&103 == 0 {
		goto an
	}
	if aP == 1 {
		am = aS
		an = U
		ao = j
		aT = 0
		aU = aQ
		goto f
	}
	eE = x + 1
	goto o
an:
	if aQ != 1 {
		eF = x + 1
		goto n
	}
	b7 = 3
	if aS == b7 {
		goto ao
	}
	b8 = 4
ap:
	am = T
	an = U
	ao = b8
	aT = aP
	aU = 0
	goto f
ao:
	b8 = b7
	goto ap
r:
	if d == 0 {
		goto aq
	}
	cc = 0
	e6 = 25551848
	e7 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = v
	switch ap&-9 - 1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	case 4:
		goto at
	case 5:
		goto au
	}
	if o != 0 {
		goto av
	}
	cj = 5657
aw:
	s = cj
d:
	*(*int32)(unsafe.Add(a, uint32(v+c<<2-4))) = s
	ck = d & 3
	e = Fn9488(m, d, 4, 0)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cl = c + 1
	aW = Fn9488(m, d, cl*24, 0)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if 4 <= uint32(d) {
		goto ax
	}
	aY = cc
ay:
	aZ = 24
	a0 = e + aY<<2
	a1 = aW + aY*cl*aZ
	cs = ck
az:
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	ct = cs - 1
	if ct != 0 {
		a0 = a0 + 4
		a1 = a1 + (c*aZ + aZ)
		cs = ct
		goto az
	}
aA:
	a2 = 0
	B = Fn9488(m, c, 4, a2)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if c != 0 {
		goto aB
	}
aC:
	cL = d & 3
	cM = 0
	if 4 <= uint32(d) {
		goto aD
	}
	bc = cM
aE:
	bd = bc
	be = e + bc<<2
	cS = cL
aF:
	fv = *(*int32)(unsafe.Add(a, uint32(be)))
	cT = fv + c*24
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = 0
	cU = 1
	cV = cS - cU
	if cV != 0 {
		bd = bd + cU
		be = be + 4
		cS = cV
		goto aF
	}
aG:
	Fn11744(m, e, d, 4, 5658, 5659)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, _consts[11]))
	if fx == 0 {
		goto aH
	}
aI:
	if c != 0 {
		goto aJ
	}
aK:
	Fn9438(m, B)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	Fn9438(m, aW)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	Fn9438(m, v)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = e7
	return
S:
	cb = ca - 1
	if cb != 0 {
		aV = aV + 4
		ca = cb
		goto R
	}
	goto r
aq:
	Fn9438(m, v)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
at:
	if o != 0 {
		goto aL
	}
	ci = 5656
aM:
	s = ci
	goto d
au:
	if o != 0 {
		goto aN
	}
	cg = 5654
aO:
	if ap&8 != 0 {
		s = cg
		goto d
	}
	if o != 0 {
		goto aP
	}
	ch = 5655
aQ:
	s = ch
	goto d
as:
	if o != 0 {
		goto aR
	}
	ce = 5652
aS:
	if ap&8 != 0 {
		s = ce
		goto d
	}
	if o != 0 {
		goto aT
	}
	cf = 5653
aU:
	s = cf
	goto d
ar:
	if o != 0 {
		goto aV
	}
	cd = 5651
aW:
	s = cd
	goto d
aV:
	cd = 5637
	goto aW
aR:
	ce = 5638
	goto aS
aT:
	cf = 5639
	goto aU
aN:
	cg = 5640
	goto aO
aP:
	ch = 5641
	goto aQ
aL:
	ci = 5642
	goto aM
av:
	cj = 5643
	goto aw
ax:
	cm = 24
	cn = 48
	co = 96
	cp = 72
	z = e
	A = aW
	cq = cc
aX:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	*(*int32)(unsafe.Add(a, uint32(z+12))) = A + (c*cp + cp)
	*(*int32)(unsafe.Add(a, uint32(z+8))) = A + (c*cn + cn)
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(z+cr))) = A + (c*cm + cm)
	aX = cq + cr
	if d&-4 != aX {
		z = z + 16
		A = A + (c*co + co)
		cq = aX
		goto aX
	}
	if ck == 0 {
		goto aA
	}
	aY = aX
	goto ay
aB:
	if c != 1 {
		goto aY
	}
	cy = a2
aZ:
	cz = cy << 2
	ff = *(*int32)(unsafe.Add(a, uint32(cz+i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(B+cz))) = a6
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = fg + 1
a0:
	W = 0
a1:
	C = *(*int32)(unsafe.Add(a, uint32(B+W<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if fh&4 != 0 {
		goto a2
	}
	if as == 0 {
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cF = 0
	D = fn
	cG = as
	cH = cF
	aw = cF
a3:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if fo != 0 {
		goto a4
	}
	ba = cG
	cI = aw
a5:
	cJ = cH + 1
	if uint32(cJ) < uint32(ba) {
		D = D + 24
		cG = ba
		cH = cJ
		aw = cI
		goto a3
	}
g:
	cK = W + 1
	if cK != c {
		W = cK
		goto a1
	}
	goto aC
aY:
	aq = B
	ar = i
	cu = a2
a6:
	fb = *(*int32)(unsafe.Add(a, uint32(ar)))
	a3 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a3
	fc = *(*int32)(unsafe.Add(a, uint32(a3)))
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fc + cv
	cw = 4
	fd = *(*int32)(unsafe.Add(a, uint32(ar+cw)))
	a4 = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aq+cw))) = a4
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = fe + cv
	cx = 8
	a5 = cu + 2
	if c&-2 != a5 {
		aq = aq + cx
		ar = ar + cx
		cu = a5
		goto a6
	}
	if c&1 == 0 {
		goto a0
	}
	cy = a5
	goto aZ
a2:
	if as == 0 {
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cA = 0
	at = fi
	cB = as
	a7 = cA
	au = cA
a7:
	cC = at + 8
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if fj != 0 {
		goto a8
	}
	a8 = cB
	cD = au
a9:
	cE = a7 + 1
	if uint32(cE) < uint32(a8) {
		at = at + 16
		cB = a8
		a7 = cE
		au = cD
		goto a7
	}
	goto g
a8:
	g5 = *(*int64)(unsafe.Add(a, uint32(at)))
	fk = *(*int32)(unsafe.Add(a, uint32(e+au<<2)))
	av = fk + W*24
	fl = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = fl
	*(*int64)(unsafe.Add(a, uint32(av))) = g5
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(C)+20))
	a8 = fm
	cD = au + 1
	goto a9
a4:
	fp = *(*int32)(unsafe.Add(a, uint32(e+aw<<2)))
	a9 = fp + W*24
	g6 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = g8
	fq = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ba = fq
	cI = aw + 1
	goto a5
aD:
	ax = c * 24
	E = cM
	F = e
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	cN = fr + ax
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = E
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = ay
	cO = 4
	fs = *(*int32)(unsafe.Add(a, uint32(F+cO)))
	cP = fs + ax
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = ay
	ft = *(*int32)(unsafe.Add(a, uint32(F+8)))
	cQ = ft + ax
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = E + 2
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = ay
	fu = *(*int32)(unsafe.Add(a, uint32(F+12)))
	cR = fu + ax
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = E + 3
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = ay
	bb = E + cO
	if bb != d&-4 {
		E = bb
		F = F + 16
		goto ba
	}
	if cL == 0 {
		goto aG
	}
	bc = bb
	goto aE
aH:
	if c != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto aI
bb:
	cW = 1
	G = 0
bd:
	b = *(*int32)(unsafe.Add(a, uint32(B+G<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cX
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if fy&4 == cX {
		goto be
	}
	ej = 0
	if d != 1 {
		goto bf
	}
	bK = ej
bg:
	gM = *(*int32)(unsafe.Add(a, uint32(e+bK<<2)))
	es = gM + G*24
	hg = *(*int64)(unsafe.Add(a, uint32(es)))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	et = gN + bK<<4
	gO = *(*int32)(unsafe.Add(a, uint32(es)+8))
	*(*int32)(unsafe.Add(a, uint32(et)+8)) = gO
	*(*int64)(unsafe.Add(a, uint32(et))) = hg
h:
	eu = G + 1
	if eu != c {
		G = eu
		goto bd
	}
	goto bc
be:
	cY = 0
	cZ = cY
	X = cY
	c0 = 1
bh:
	az = X * 24
	aA = 0
	bf = e + X<<2
bi:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = fz + az
	fA = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = fA + G*24
	g9 = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = hb
	c1 = aA + cZ
	fB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c2 = fB + az
	fC = *(*int32)(unsafe.Add(a, uint32(c2+20)))
	if fC != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c2+16))) = c1
	c3 = aA + 1
	if d-X != c3 {
		az = az + 24
		aA = c3
		bf = bf + 4
		goto bi
	}
	if c0 == 0 {
		goto t
	}
	Fn11268(m, b)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto h
bk:
	bi = 0
	fE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fE == bi {
		goto bl
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dj = fP << 2
	dk = 0 - dj
	if dk != 0 {
		goto bm
	}
bn:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == fR {
		goto bo
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if fY == 0 {
		goto bp
	}
	aD = 0
	dq = bi
bq:
	bl = aD + Y
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	dr = (fZ | f0) << 2
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(dr+f1)))
	*(*int32)(unsafe.Add(a, uint32(bl+12))) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f3+dr))) = aD
	bm = dq + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bn) <= uint32(bm) {
		goto br
	}
	ds = aD + 24
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+32))))
	if f4 != 0 {
		aD = ds
		dq = bm
		goto bq
	}
	f = bn
	h = bm
	aa = ds + Y
bs:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if f5 == 0 {
		goto bt
	}
	dB = *(*int32)(unsafe.Add(a, _consts[55]))
	if dB == 0 {
		bx = f
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, _consts[56]))
	br = 12
	dC = dB * br
	dD = dC - br
	gc = base.I32_div_u_s(dD, br)
	if gc&1 == 0 {
		goto bu
	}
	dH = ab
	bt = f
bv:
	if uint32(dD) < 12 {
		bx = bt
		goto u
	}
	J = dH
	ac = bt
bw:
	ge = *(*int32)(unsafe.Add(a, uint32(J)))
	if b == ge {
		goto bx
	}
	ad = ac
by:
	gf = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if b == gf {
		goto bz
	}
	bw = ad
bA:
	dM = J + 24
	if dM != ab+dC {
		J = dM
		ac = bw
		goto bw
	}
	bx = bw
u:
	dN = h + 1
	if uint32(f) <= uint32(dN) {
		ak = h
		goto i
	}
	q = aa
	dO = f
	ae = dN
	af = bx
	k = h
	K = aa
bB:
	dP = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if dP != 0 {
		goto bC
	}
	d9 = q
	bG = dO
	ea = af
	bH = k
bD:
	eb = ae + 1
	if uint32(eb) < uint32(bG) {
		q = d9
		dO = bG
		ae = eb
		af = ea
		k = bH
		K = K + 24
		goto bB
	}
	ak = bH
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	aI = ak
bE:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if gy == 0 {
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, _consts[55]))
	if ec == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[56]))
	bI = 12
	ed = ec * bI
	ee = ed - bI
	gz = base.I32_div_u_s(ee, bI)
	if gz&1 == 0 {
		goto bF
	}
	ef = P
bG:
	if uint32(ee) < 12 {
		goto b
	}
	Q = ef
bH:
	gC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gC != b {
		goto v
	}
	eg = Q + 4
	gD = *(*int32)(unsafe.Add(a, uint32(eg)))
	if gD != Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = aI
v:
	gE = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if gE != b {
		goto w
	}
	eh = Q + 16
	gF = *(*int32)(unsafe.Add(a, uint32(eh)))
	if gF != Z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = aI
w:
	ei = Q + 24
	if ei != ed+P {
		Q = ei
		goto bH
	}
b:
	goto h
t:
	goto bk
bj:
	c4 = aA + X
	if c4+(cW-d) != 0 {
		cZ = c1
		X = c4 + 1
		c0 = 0
		goto bh
	}
	goto t
bl:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if fF&8 != 0 {
		goto b
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c5
	fG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c6 = fG << 2
	c7 = c5 - c6
	if c7 != 0 {
		goto bI
	}
bJ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if fI == c8 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[55]))
	if c9 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, _consts[56]))
	bk = 12
	da = c9 * bk
	db = da - bk
	fJ = base.I32_div_u_s(db, bk)
	dc = (fJ + 1) & 3
	if dc != 0 {
		goto bK
	}
	dh = bj
bL:
	if uint32(db) < 36 {
		goto b
	}
	g = dh
bM:
	fL = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == fL {
		goto bN
	}
bO:
	fM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b == fM {
		goto bP
	}
bQ:
	fN = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if b == fN {
		goto bR
	}
bS:
	fO = *(*int32)(unsafe.Add(a, uint32(g+36)))
	if b == fO {
		goto bT
	}
bU:
	di = g + 48
	if di != da+bj {
		g = di
		goto bM
	}
	goto b
bI:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, fH+c6, int32(255), c7)
	goto bJ
bK:
	aB = bj
	dd = dc * 12
bV:
	fK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if b == fK {
		goto bW
	}
bX:
	de = 12
	df = aB + de
	dg = dd - de
	if dg != 0 {
		aB = df
		dd = dg
		goto bV
	}
	dh = df
	goto bL
bW:
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = 0
	goto bX
bN:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 0
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(g+40))) = 0
	goto bU
bm:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, fQ+dj, int32(255), dk)
	goto bn
bo:
	dl = 0
	aC = dl
	dm = dl
bY:
	dn = aC + Y
	fS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(dn+16)))
	do = (fS | fT) << 2
	fU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(do+fU)))
	*(*int32)(unsafe.Add(a, uint32(dn+12))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fW+do))) = aC
	dp = dm + 1
	fX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(dp) < uint32(fX) {
		aC = aC + 24
		dm = dp
		goto bY
	}
	goto b
br:
	aI = bn
	goto bE
bp:
	f = Z
	h = bi
	aa = Y
	goto bs
bt:
	dt = h + 1
	if uint32(f) <= uint32(dt) {
		ak = h
		goto i
	}
	H = aa + 24
	du = f
	bo = dt
	I = h
	p = aa
bZ:
	dv = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if dv != 0 {
		goto b0
	}
	bp = du
	bq = I
	dz = p
b1:
	dA = bo + 1
	if uint32(dA) < uint32(bp) {
		H = H + 24
		du = bp
		bo = dA
		I = bq
		p = dz
		goto bZ
	}
	ak = bq
	goto i
b0:
	hc = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dv
	*(*int64)(unsafe.Add(a, uint32(p))) = hc
	dw = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dw
	f6 = *(*int32)(unsafe.Add(a, uint32(H+20)))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dx = (dw | f7) << 2
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(dx+f8)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ga+dx))) = I * 24
	dy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(dy) <= uint32(I) {
		goto x
	}
	if uint32(bo) < uint32(dy) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
x:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = gb
	bq = I + 1
	dz = p + 24
	goto b1
bu:
	gd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b == gd {
		goto b2
	}
	dG = f
b3:
	dH = ab + 12
	bt = dG
	goto bv
b2:
	bs = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(bs) < uint32(f) {
		goto b4
	}
	dE = f
b5:
	if uint32(h) < uint32(bs) {
		goto b6
	}
	dF = f
b7:
	dG = dF
	goto b3
b4:
	dE = bs
	goto b5
b6:
	dF = dE
	goto b7
bx:
	bu = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(bu) < uint32(ac) {
		goto b8
	}
	dI = ac
b9:
	if uint32(h) < uint32(bu) {
		goto ca
	}
	dJ = ac
cb:
	ad = dJ
	goto by
b8:
	dI = bu
	goto b9
ca:
	dJ = dI
	goto cb
bz:
	bv = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if uint32(bv) < uint32(ad) {
		goto cc
	}
	dK = ad
cd:
	if uint32(h) < uint32(bv) {
		goto ce
	}
	dL = ad
cf:
	bw = dL
	goto bA
cc:
	dK = bv
	goto cd
ce:
	dL = dK
	goto cf
bC:
	hd = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dP
	*(*int64)(unsafe.Add(a, uint32(q))) = hd
	dQ = *(*int32)(unsafe.Add(a, uint32(K)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dQ
	gg = *(*int32)(unsafe.Add(a, uint32(K)+44))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dR = (dQ | gh) << 2
	gi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(dR+gi)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(gk+dR))) = k * 24
	dS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(dS) <= uint32(k) {
		goto y
	}
	if uint32(ae) < uint32(dS) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
y:
	if uint32(ae) < uint32(af) {
		goto cg
	}
	l = *(*int32)(unsafe.Add(a, _consts[56]))
	aE = 12
	ag = l + aE
	by = *(*int32)(unsafe.Add(a, _consts[55]))
	dT = by * aE
	dU = l + dT
	bz = dT - aE
	gm = base.I32_div_u_s(bz, aE)
	dV = gm & 1
	ah = af
ch:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if gn == 0 {
		goto z
	}
	if by == 0 {
		goto ci
	}
	if dV != 0 {
		aF = l
		goto j
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l)))
	if gp != b {
		aF = ag
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if gq != ah {
		aF = ag
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	aF = ag
j:
	if uint32(bz) < 12 {
		goto z
	}
	L = aF
cj:
	gr = *(*int32)(unsafe.Add(a, uint32(L)))
	if gr != b {
		goto A
	}
	dW = L + 4
	gs = *(*int32)(unsafe.Add(a, uint32(dW)))
	if gs != ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = k
A:
	gt = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if gt != b {
		goto B
	}
	dX = L + 16
	gu = *(*int32)(unsafe.Add(a, uint32(dX)))
	if gu != ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = k
B:
	dY = L + 24
	if dY != dU {
		L = dY
		goto cj
	}
z:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if by == 0 {
		goto ck
	}
	bA = ah + 1
	if dV != 0 {
		bC = l
		aG = n
		goto C
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	if gv != b {
		bC = ag
		aG = n
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(bB) < uint32(n) {
		goto cl
	}
	dZ = n
cm:
	if uint32(bB) < uint32(bA) {
		goto cn
	}
	d0 = dZ
co:
	bC = ag
	aG = d0
C:
	if uint32(bz) < 12 {
		aH = n
		O = aG
		goto k
	}
	ai = aG
	N = bC
cp:
	gw = *(*int32)(unsafe.Add(a, uint32(N)))
	if b == gw {
		goto cq
	}
	aj = ai
cr:
	gx = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if b == gx {
		goto cs
	}
	bF = aj
ct:
	d5 = N + 24
	if d5 != dU {
		ai = bF
		N = d5
		goto cp
	}
	aH = n
	O = bF
k:
	if uint32(O) <= uint32(ae) {
		ah = O
		goto ch
	}
	d7 = aH
	d8 = O
cu:
	d9 = q + 24
	bG = d7
	ea = d8
	bH = k + 1
	goto bD
cg:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d7 = gl
	d8 = af
	goto cu
ci:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = d6
	O = d6
	goto k
ck:
	aH = n
	O = n
	goto k
cl:
	dZ = bB
	goto cm
cn:
	d0 = n
	goto co
cq:
	bD = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if uint32(bD) < uint32(ai) {
		goto cv
	}
	d1 = ai
cw:
	if uint32(bD) < uint32(bA) {
		goto cx
	}
	d2 = d1
cy:
	aj = d2
	goto cr
cv:
	d1 = bD
	goto cw
cx:
	d2 = ai
	goto cy
cs:
	bE = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if uint32(bE) < uint32(aj) {
		goto cz
	}
	d3 = aj
cA:
	if uint32(bE) < uint32(bA) {
		goto cB
	}
	d4 = d3
cC:
	bF = d4
	goto ct
cz:
	d3 = bE
	goto cA
cB:
	d4 = aj
	goto cC
bF:
	gA = *(*int32)(unsafe.Add(a, uint32(P)))
	if gA != b {
		goto D
	}
	gB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if gB != Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aI
D:
	ef = P + 12
	goto bG
bf:
	aJ = 0
	aK = e
	ek = ej
cD:
	el = 24
	em = G * el
	gG = *(*int32)(unsafe.Add(a, uint32(aK)))
	en = em + gG
	he = *(*int64)(unsafe.Add(a, uint32(en)))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eo = gH + aJ
	ep = 8
	gI = *(*int32)(unsafe.Add(a, uint32(en)+8))
	*(*int32)(unsafe.Add(a, uint32(eo+ep))) = gI
	*(*int64)(unsafe.Add(a, uint32(eo))) = he
	gJ = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	eq = gJ + em
	hf = *(*int64)(unsafe.Add(a, uint32(eq)))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	er = gK + aJ
	gL = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	*(*int32)(unsafe.Add(a, uint32(er+el))) = gL
	*(*int64)(unsafe.Add(a, uint32(er+16))) = hf
	bJ = ek + 2
	if d&-2 != bJ {
		aJ = aJ + 32
		aK = aK + ep
		ek = bJ
		goto cD
	}
	if d&cW == 0 {
		goto h
	}
	bK = bJ
	goto bg
aJ:
	bL = B
	ev = c
cE:
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	gP = *(*int32)(unsafe.Add(a, uint32(t)))
	ew = gP - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ew
	if ew == 0 {
		goto cF
	}
	ex = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ex == 26 {
		goto cG
	}
	ez = t
	eA = ex
cH:
	if eA&-1008 != 0 {
		goto l
	}
	Fn11207(m, ez)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
l:
	eB = ev - 1
	if eB != 0 {
		bL = bL + 4
		ev = eB
		goto cE
	}
	goto aK
cF:
	Fn11314(m, t)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto l
cG:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if gR&2 == 0 {
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(t)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ez = ey
	eA = gS
	goto cH
}
func Fn7882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c4, c, bh, c5, ai, bi, c6, bj, bk, c7, c8, bl, u, aj, ak int32
	var bm, c9, bn, bo, da, db, bp, I, h, X, bq, dc, br, dd, de, df int32
	var v, J, bs, dg, bt, bu, dh, di, dj, Y, bv, dk, bw, bx, by, K int32
	var bz, dl, dm, bA, dn, aM, do, L, d, N, e, f, bB, O, bC, w int32
	var al, dp, dq, dr, x, bD, bE, bF, bG, ds, dt, bH, du, P, g, o int32
	var dv, bI, bJ, aN, am, dw, bK, aO, an, bL, bM, bN, bO, bP, aP, aQ int32
	var ao, dx, bQ, D, p, dy, dz, dA, dB, Z, aR, bR, bS, bT, bU, aS int32
	var aT, aU, b, aa, ab, q, dC, bV, bW, ap, aV, dD, bX, bY, aW, aq int32
	var aX, dE, bZ, dF, r, E, dG, dH, dI, dJ, dK, aY, aZ, dL, ac, F int32
	var ad, ar, b0, b1, b2, a0, y, Q, s, dM, b3, b4, as, a1, dN, b5 int32
	var b6, a2, at, a3, dO, b7, i, R, dP, dQ, b8, dR, S, ae, dS, af int32
	var t, dT, b9, ca, cb, cc, cd, dU, ce, dV, au, dW, dX, cf, dY, dZ int32
	var d0, av, T, d1, cg, ch, ci, cj, ck, d2, cl, d3, aw, ax, U, d4 int32
	var cm, cn, co, d5, cp, j, z, A, B, d6, cq, a4, ay, d7, a5, a6 int32
	var V, cr, a7, cs, a8, ct, a9, cu, cv, cw, ba, d8, cx, bb, cy, cz int32
	var az, d9, G, ea, eb, ec, ed, ee, ef, ag, eg, cA, eh, ei, ej, ek int32
	var el, cB, em, cC, cD, cE, cF, cG, cH, cI, en, aA, k, aB, cJ, cK int32
	var cL, cM, n, cN, cO, cP, bc, bd, aC, cQ, ah, eo, ep, aD, be, eq int32
	var cR, er, aE, bf, es, cS, aF, cT, et, eu, cU, ev, ew, ex, aG, H int32
	var C, ey, cV, W, ez, cW, cX, aH, bg, eA, cY, eB, cZ, eC, c0, eD int32
	var eE, c1, eF, eG, c2, c3, aI, aJ, aK, aL, eH int32
	_, _, _ = eb, ed, ei
	l = 0
	c4 = m.G0
	c = c4 - 32
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bh-5) <= 4294967293 {
		goto A
	}
	ai = l0 + 48
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bi != 6 {
		goto B
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bl = c8
C:
	u = bl
	aj = 0
D:
	ak = l0 - -64
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bm != 6 {
		goto E
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	bp = db
F:
	I = bp
	h = 0
G:
	X = l0 + 80
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bq != 7 {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	v = df
I:
	if bh == 3 {
		bx = X
		goto r
	}
	J = l0 + 96
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bs != 7 {
		goto J
	}
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	Y = dj
s:
	bv = 0
	if u == bv {
		by = J
		K = Y
		bz = bv
		goto t
	}
	if v != 0 {
		goto u
	}
	if Y != 0 {
		goto K
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Y != 0 {
		goto L
	}
	bw = dk
M:
	aA = bw
N:
	k = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aB < 0 {
		goto O
	}
	if uint32(aB) < uint32(k) {
		goto P
	}
	cM = k
Q:
	n = cM
R:
	cN = aA - n + k
	cO = 0
	if cO < cN {
		goto S
	}
	cP = cO
T:
	if aA < 0 {
		goto U
	}
	bc = aA
V:
	if uint32(bc) < uint32(k) {
		goto W
	}
	bd = k
X:
	if k < bd+n {
		goto Y
	}
	aC = bd
Z:
	cQ = 0
	if h == cQ {
		aG = k
		H = I
		C = cQ
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if eo&4 != 0 {
		goto aa
	}
	if ah == 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = er
	bf = 0
ab:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aE+8))))
	if es != 0 {
		aF = aE
		cT = bf
		goto v
	}
	cS = bf + 1
	if cS != ah {
		aE = aE + 24
		bf = cS
		goto ab
	}
e:
	ex = *(*int32)(unsafe.Add(a, _consts[57]))
	aG = k
	H = ex
	C = 0
m:
	ey = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cV = ey + (aG - aC)
	W = Fn9488(m, 1, cV, 24)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cW = 16
	cX = u + cW
	aH = W + cW
	if n != 0 {
		goto ac
	}
ad:
	bg = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bg != 0 {
		goto ae
	}
	cY = l
af:
	eB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cZ = eB - (aC + n)
	if cZ != 0 {
		goto ag
	}
ah:
	eC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+eC))) = uint8(c0)
	if C == c0 {
		goto n
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if eD&64 != 0 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(C)))
	c1 = eE - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto n
	}
	Fn9438(m, C)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
c:
	m.G0 = c + 32
	return
f:
	Fn9525(m, aI, aL, 0, aJ, aK)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto c
A:
	Fn9524(m, 3, 4)
	a = m.M
	c5 = m.ExcPending
	if c5 == 0 {
		aI = 1
		aJ = 0
		aK = l
		aL = l
		goto f
	}
a:
	return
w:
	aI = 9
	aJ = 26
	aK = c2
	aL = c3
	goto f
B:
	if bi == 7 {
		goto ai
	}
	bj = 1
	bk = Fn9542(m, ai, bj)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if bk != 0 {
		bl = bk
		goto C
	}
	c2 = ai
	c3 = bj
	goto w
ai:
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = l
	aj = c6
	goto D
E:
	if bm == 7 {
		goto aj
	}
	bn = 2
	bo = Fn9542(m, ak, bn)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if bo == 0 {
		c2 = ak
		c3 = bn
		goto w
	}
	bp = bo
	goto F
aj:
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	I = l
	h = c9
	goto G
x:
	v = 0
	goto I
H:
	if bq == 4 {
		goto ak
	}
	br = 3
	dd = Fn9548(m, X, c+24, br)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 0 {
		goto x
	}
	aI = 9
	aJ = 8
	aK = X
	aL = br
	goto f
ak:
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dc
	goto x
u:
	Fn9532(m, 3, 8756335, 0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto c
al:
	if v != 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aA = en
	goto N
am:
	L = aM
	d = aM
	N = by
	e = aM
	f = l
	bB = l
	O = l
	bC = bA
	w = dn
	al = l
an:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dp&4 != 0 {
		goto ao
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = dq
	bD = al
	bE = dr
	bF = w + 24
ap:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if bG != 0 {
		goto aq
	}
	cC = L
	cD = d
	cE = N
	cF = e
	cG = f
	cH = O
ar:
	cI = bC - 1
	if cI != 0 {
		L = cC
		d = cD
		N = cE
		e = cF
		f = cG
		bB = x
		O = cH
		bC = cI
		w = bF
		al = bD
		goto an
	}
	goto c
K:
	Fn9532(m, 4, 8756335, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto c
t:
	dl = Fn11253(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = dl
	bA = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bA == 0 {
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	aM = 0
	goto am
r:
	if u != 0 {
		goto al
	}
	by = bx
	K = l
	bz = 1
	goto t
J:
	switch bs - 1 {
	case 0:
		bx = J
		goto r
	default:
	case 3:
		goto as
	}
	bt = 9
	bu = 4
	dh = Fn9548(m, J, c+20, bu)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		aI = bt
		aJ = bt
		aK = J
		aL = bu
		goto f
	}
	Y = 0
	goto s
as:
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dg
	Y = 0
	goto s
L:
	bw = 0
	goto M
ao:
	x = bB
	bD = al + 1
	bE = al
	bF = w + 16
	goto ap
aq:
	ds = *(*int32)(unsafe.Add(a, _consts[58]))
	if ds != 0 {
		goto c
	}
	if bG == 6 {
		goto at
	}
	bH = Fn11646(m, w)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	P = bH
	g = bH
au:
	if v != 0 {
		goto av
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if an < 0 {
		goto aw
	}
	if an < aO {
		goto ax
	}
	bO = aO
ay:
	aS = d
	aT = bO
	aU = O
y:
	b = aT
	aa = aS
	ab = aU
g:
	if K != 0 {
		goto az
	}
	if bz != 0 {
		aY = L
		aZ = e
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = L
	F = dK
	ad = e
h:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b0 = ar + (F - b)
	b1 = 0
	if b1 < b0 {
		goto aA
	}
	b2 = b1
aB:
	if F < 0 {
		goto aC
	}
	a0 = F
aD:
	if uint32(ar) < uint32(a0+b) {
		goto aE
	}
	y = a0
aF:
	Q = ar - y
	if h != 0 {
		goto aG
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	av = d0 + Q
	T = Fn9488(m, 1, av, 24)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(T))) = 94489280513
	cg = 16
	ch = g + cg
	ci = T + cg
	if b != 0 {
		goto aH
	}
aI:
	cj = b + ci
	ck = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ck != 0 {
		goto aJ
	}
aK:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cl = d2 - (b + y)
	if cl == 0 {
		j = T
		z = N
		A = av
		B = f
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	base.MemoryCopy(m, cj+d3, b+ch+y, cl)
	j = T
	z = N
	A = av
	B = f
b:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+A)+16)) = uint8(d6)
	if x != 0 {
		goto aL
	}
	ef = m.G0
	ag = ef - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	eg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eg&64 != 0 {
		goto aM
	}
	cA = 262
aN:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = cA
	eh = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = Fn11302(m, eh, bE, ag)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.G0 = ag + 16
z:
	if P == 0 {
		goto p
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if ek&64 != 0 {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(P)))
	cB = el - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = cB
	if cB != 0 {
		goto p
	}
	Fn9438(m, P)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
p:
	cC = ac
	cD = aa
	cE = z
	cF = ad
	cG = B
	cH = ab
	goto ar
at:
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	P = 0
	g = dt
	goto au
i:
	if uint32(o) <= uint32(D) {
		goto aO
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dy == 4 {
		goto aP
	}
	dA = Fn11633(m, p, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Z = dA
aQ:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Z < 0 {
		goto aR
	}
	if Z < aR {
		goto aS
	}
	bU = aR
aT:
	b = bU
	aa = D + 1
	ab = p
	goto g
aU:
	if uint32(o) <= uint32(d) {
		D = d
		p = O
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aP = 24
	aQ = d
	ao = bP + d*aP
aV:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ao+8))))
	if dx != 0 {
		goto aW
	}
	bQ = aQ + 1
	if o != bQ {
		aQ = bQ
		ao = ao + 24
		goto aV
	}
	b = 0
	aa = o
	ab = bP + o*aP - aP
	goto g
av:
	o = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if dv&4 == 0 {
		goto aU
	}
	if uint32(o) <= uint32(d) {
		D = d
		p = O
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bJ = 4
	aN = d
	am = bI + d<<(uint(bJ)%32)
aX:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(am+8))))
	if dw != 0 {
		goto aY
	}
	bK = aN + 1
	if o != bK {
		aN = bK
		am = am + 16
		goto aX
	}
	b = 0
	aa = o
	ab = bI + o<<(uint(bJ)%32) - 16
	goto g
aY:
	D = aN
	p = am
	goto i
aw:
	bL = an + aO
	bM = 0
	if bM < bL {
		goto aZ
	}
	bN = bM
a0:
	aS = d
	aT = bN
	aU = O
	goto y
aZ:
	bN = bL
	goto a0
ax:
	bO = an
	goto ay
aW:
	D = aQ
	p = ao
	goto i
aO:
	aS = D
	aT = 0
	aU = p
	goto y
aP:
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = dz
	goto aQ
aR:
	bR = aR + Z
	bS = 0
	if bS < bR {
		goto a1
	}
	bT = bS
a2:
	b = bT
	aa = D + 1
	ab = p
	goto g
a1:
	bT = bR
	goto a2
aS:
	bU = Z
	goto aT
o:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = aY
	F = dL
	ad = aZ
	goto h
az:
	q = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if dC&4 != 0 {
		goto a3
	}
	if uint32(q) <= uint32(e) {
		r = L
		E = e
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aW = 24
	aq = bY + e*aW
	aX = e
a4:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	if dE != 0 {
		r = aq
		E = aX
		goto j
	}
	bZ = aX + 1
	if q != bZ {
		aq = aq + 24
		aX = bZ
		goto a4
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = bY + q*aW - aW
	F = dF
	ad = q
	goto h
j:
	if uint32(q) <= uint32(E) {
		aY = r
		aZ = E
		goto o
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if dG == 4 {
		goto a5
	}
	dI = Fn11633(m, r, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ac = r
	F = dI
	ad = E + 1
	goto h
a3:
	if uint32(q) <= uint32(e) {
		r = L
		E = e
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bW = 4
	ap = bV + e<<(uint(bW)%32)
	aV = e
a6:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ap+8))))
	if dD != 0 {
		r = ap
		E = aV
		goto j
	}
	bX = aV + 1
	if q != bX {
		ap = ap + 16
		aV = bX
		goto a6
	}
	aY = bV + q<<(uint(bW)%32) - 16
	aZ = q
	goto o
a5:
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = r
	F = dH
	ad = E + 1
	goto h
aA:
	b2 = b0
	goto aB
aC:
	a0 = b2
	goto aD
aE:
	y = ar - b
	goto aF
q:
	U = Fn9488(m, 1, Q, 24)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(U))) = 94489280513
	cm = 16
	cn = U + cm
	co = g + cm
	if b != 0 {
		goto a7
	}
a8:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cp = d5 - (b + y)
	if cp == 0 {
		j = U
		z = aw
		A = Q
		B = ax
		goto b
	}
	base.MemoryCopy(m, b+cn, b+co+y, cp)
	j = U
	z = aw
	A = Q
	B = ax
	goto b
aG:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dM&4 != 0 {
		goto a9
	}
	if uint32(s) <= uint32(f) {
		i = N
		R = f
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a2 = 24
	at = b6 + f*a2
	a3 = f
ba:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	if dO != 0 {
		i = at
		R = a3
		goto k
	}
	b7 = a3 + 1
	if s != b7 {
		at = at + 24
		a3 = b7
		goto ba
	}
	aw = b6 + s*a2 - a2
	ax = s
	goto q
k:
	if uint32(s) <= uint32(R) {
		aw = i
		ax = R
		goto q
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if dP == 6 {
		goto bb
	}
	b8 = Fn11646(m, i)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	S = b8
	ae = b8
bc:
	dS = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = dS + Q
	t = Fn9488(m, 1, af, 24)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	b9 = 16
	ca = g + b9
	cb = t + b9
	if b != 0 {
		goto bd
	}
be:
	cc = b + cb
	cd = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cd != 0 {
		goto bf
	}
bg:
	dU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ce = dU - (b + y)
	if ce != 0 {
		goto bh
	}
bi:
	au = R + 1
	if S == 0 {
		j = t
		z = i
		A = af
		B = au
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if dW&64 != 0 {
		j = t
		z = i
		A = af
		B = au
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	cf = dX - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		j = t
		z = i
		A = af
		B = au
		goto b
	}
	Fn9438(m, S)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = t
	z = i
	A = dZ
	B = au
	goto b
a9:
	if uint32(s) <= uint32(f) {
		i = N
		R = f
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b4 = 4
	as = b3 + f<<(uint(b4)%32)
	a1 = f
bj:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(as+8))))
	if dN != 0 {
		i = as
		R = a1
		goto k
	}
	b5 = a1 + 1
	if s != b5 {
		as = as + 16
		a1 = b5
		goto bj
	}
	aw = b3 + s<<(uint(b4)%32) - 16
	ax = s
	goto q
bb:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	S = 0
	ae = dQ
	goto bc
bd:
	base.MemoryCopy(m, cb, ca, b)
	goto be
bf:
	base.MemoryCopy(m, cc, ae+16, cd)
	goto bg
bh:
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	base.MemoryCopy(m, cc+dV, b+ca+y, ce)
	goto bi
aH:
	base.MemoryCopy(m, ci, ch, b)
	goto aI
aJ:
	base.MemoryCopy(m, cj, I+16, ck)
	goto aK
a7:
	base.MemoryCopy(m, cn, co, b)
	goto a8
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(x)+16)))
	if 57 < a4 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if a4 <= 47 {
		goto bk
	}
bl:
	a5 = x + 16
	a6 = c + 28
	V = 0
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a7 = base.B2i32(cr == 45)
	cs = a5 + a7
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	if base.B2i32(a8 == 48)&base.B2i32(2 <= uint32(ay)) != 0 {
		G = V
		goto d
	}
	ct = ay - a7
	if 10 < ct {
		G = V
		goto d
	}
	if base.B2i32(ct == 10)&base.B2i32(51 <= a8) != 0 {
		G = V
		goto d
	}
	a9 = a8 - 48
	*(*int32)(unsafe.Add(a, uint32(a6))) = a9
	if cr == 45 {
		goto bm
	}
	cu = 1
bn:
	if ay != cu {
		goto bo
	}
	az = a9
bp:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if d9 == 45 {
		goto bq
	}
	if az < 0 {
		G = V
		goto d
	}
br:
	G = 1
d:
	if G == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eb = Fn11302(m, cq, ea, c)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto z
l:
	ed = Fn11285(m, cq, x, c)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto z
bk:
	if a4 != 45 {
		goto l
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if uint32((d7-58)&255) < 246 {
		goto l
	}
	goto bl
bm:
	cu = 2
	goto bn
bo:
	cv = a7 ^ -1 + ay
	cw = a9
	ba = cs + 1
bs:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	cx = (d8 - 48) & 255
	if 9 < uint32(cx) {
		G = V
		goto d
	}
	bb = cw*10 + cx
	*(*int32)(unsafe.Add(a, uint32(a6))) = bb
	cy = 1
	cz = cv - cy
	if cz != 0 {
		cv = cz
		cw = bb
		ba = ba + cy
		goto bs
	}
	az = bb
	goto bp
bq:
	if az-1 < 0 {
		G = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0 - az
	goto br
aM:
	cA = 6
	goto aN
O:
	cJ = k + aB
	cK = 0
	if cK < cJ {
		goto bt
	}
	cL = cK
bu:
	n = cL
	goto R
bt:
	cL = cJ
	goto bu
P:
	cM = aB
	goto Q
S:
	cP = cN
	goto T
U:
	bc = cP
	goto V
W:
	bd = bc
	goto X
Y:
	aC = k - n
	goto Z
v:
	if uint32(ah) <= uint32(cT) {
		goto e
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if et == 6 {
		goto bv
	}
	cU = Fn11646(m, aF)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aG = ew
	H = cU
	C = cU
	goto m
aa:
	if ah == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = ep
	be = 0
bw:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aD+8))))
	if eq != 0 {
		aF = aD
		cT = be
		goto v
	}
	cR = be + 1
	if ah != cR {
		aD = aD + 16
		be = cR
		goto bw
	}
	goto e
bv:
	eu = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = k
	H = eu
	C = 0
	goto m
ac:
	base.MemoryCopy(m, aH, cX, n)
	goto ad
ae:
	if bg != 0 {
		goto bx
	}
by:
	eA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cY = eA
	goto af
bx:
	base.MemoryCopy(m, aH+n, H+16, bg)
	goto by
ag:
	base.MemoryCopy(m, aH+n+cY, cX+n+aC, cZ)
	goto ah
}
func Fn7981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bY, i, f, bZ, aR, c, b, an, T, aS, aT, ao, aU, aV, b0, b1 int32
	var k, t, u, b2, ap, aW, b3, U, aX, b4, aY, b5, aZ, V, a0, b6 int32
	var a1, a2, v, b7, w, x, b8, aq, a3, b9, W, a4, ca, a5, y, q int32
	var cb, z, a6, cc, X, a7, cd, a8, a9, ce, l, cf, ba, ar, as, bb int32
	var cg, bc, ch, bd, at, be, au, ci, A, cj, av, Y, ck, aw, Z, cl int32
	var ax, aa, cm, ay, ab, cn, bf, az, aA, co, bg, bh, g, h, cp, aB int32
	var bi, bj, bk, bl, cq, cr, cs, ct, cu, bm, cv, cw, cx, cy, bn, bo int32
	var bp, cz, cA, d, bq, aC, br, aD, bs, j, bt, aE, ac, cB, bu, n int32
	var r, ad, B, C, cC, aF, bv, cD, ae, bw, cE, bx, aG, D, E, cF int32
	var aH, by, cG, af, bz, cH, bA, F, cI, aI, bB, cJ, ag, bC, cK, bD int32
	var o, cL, cM, bE, aJ, ah, cN, bF, p, cO, bG, G, bH, bI, bJ, bK int32
	var cP, cQ, cR, H, bL, s, cS, I, cT, aK, bM, cU, ai, bN, cV, bO int32
	var e, aL, aM, J, K, cW, aN, bP, cX, aj, bQ, cY, bR, cZ, L, ak int32
	var aO, N, O, c0, aP, bS, c1, al, bT, c2, bU, c3, P, Q, R, c4 int32
	var aQ, bV, c5, am, bW, c6, bX, c7, c8, S int32
	_ = co
	bY = m.G0
	i = bY - 16
	m.G0 = i
	f = Fn9493(m, 1, 32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aR)
	c = l0 + l1
	b = Fn27941(m, l0, 58, l1)
	a = m.M
	if b == aR {
		goto m
	}
	if l0 == b {
		goto m
	}
	if uint32(b) <= uint32(l0) {
		goto x
	}
	an = l0
y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if uint32((T-45)&255) < 2 {
		goto i
	}
	if T&255 == 43 {
		goto i
	}
	if uint32((T-48)&255) < 10 {
		goto i
	}
	if 26 <= uint32((T|32-97)&255) {
		goto z
	}
i:
	aS = an + 1
	if b != aS {
		an = aS
		goto y
	}
x:
	k = b + 1
	if c == k {
		goto A
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if b5 != 47 {
		goto B
	}
	y = b - l0
	q = Fn9485(m, y&-8+24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	z = q + 16
	if y != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	a6 = y + z
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cc)
	X = z
E:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(a7 == 127)|base.B2i32(uint32(a7) < 32) != 0 {
		goto F
	}
G:
	a8 = X + 1
	if uint32(a8) < uint32(a6) {
		X = a8
		goto E
	}
	a9 = b + 2
	if uint32(c) <= uint32(a9) {
		e = k
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ce != 47 {
		e = k
		goto b
	}
	l = b + 3
	cf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cf != 4 {
		d = l
		goto c
	}
	ba = 8833270
	if z == ba {
		goto H
	}
	ar = z
	as = ba
	bb = 4
I:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[29]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[29]))))
	if bc == bd {
		goto J
	}
	au = bc - bd
n:
	if au != 0 {
		d = l
		goto c
	}
	if uint32(c) <= uint32(l) {
		d = l
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ci != 47 {
		d = l
		goto c
	}
	if uint32(b+5) < uint32(c) {
		goto K
	}
	e = l
b:
	aL = Fn27941(m, e, 35, c-e)
	a = m.M
	if aL != 0 {
		goto L
	}
	L = c
M:
	ak = Fn27941(m, e, 63, L-e)
	a = m.M
	if ak == 0 {
		goto N
	}
	aO = ak + 1
	if uint32(aO) < uint32(L) {
		goto O
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = c3
	P = ak
o:
	if base.B2i32(e != c)&base.B2i32(uint32(P) <= uint32(e)) != 0 {
		goto e
	}
	Q = P - e
	R = Fn9485(m, Q&-8+24)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 94489280513
	aQ = R + 16
	if Q != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	bV = aQ + Q
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(c5)
	if P == e {
		goto e
	}
	am = aQ
R:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if base.B2i32(bW == 127)|base.B2i32(uint32(bW) < 32) != 0 {
		goto S
	}
T:
	bX = am + 1
	if uint32(bX) < uint32(bV) {
		am = bX
		goto R
	}
e:
	S = f
f:
	m.G0 = i + 16
	return S
a:
	return 0
p:
	Fn7980(m, f)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	S = 0
	goto f
q:
	Fn7980(m, f)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	S = bH
	goto f
c:
	bq = Fn27941(m, d, 47, c-d)
	a = m.M
	if bq != 0 {
		goto U
	}
	aC = c
V:
	br = Fn27941(m, d, 63, aC-d)
	a = m.M
	if br != 0 {
		goto W
	}
	aD = aC
X:
	bs = Fn27941(m, d, 35, aD-d)
	a = m.M
	if bs != 0 {
		goto Y
	}
	j = aD
Z:
	bt = j - d
	aE = 0
	if bt == aE {
		n = aE
		goto r
	}
	ac = bt
aa:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ac+(d-1)))))
	if 64 != cB {
		goto ab
	}
	n = d + ac - 1
r:
	if n != 0 {
		goto ac
	}
	o = d
ad:
	if uint32(c) <= uint32(o) {
		goto j
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if cL != 91 {
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if cM != 93 {
		goto j
	}
	H = j
g:
	bL = 0
	s = H - o
	if s <= bL {
		goto ae
	}
	I = Fn9485(m, s&2147483640+24)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	aK = I + 16
	if s != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	bM = aK + s
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(cU)
	ai = aK
ah:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if base.B2i32(bN == 127)|base.B2i32(uint32(bN) < 32) != 0 {
		goto ai
	}
aj:
	bO = ai + 1
	if uint32(bO) < uint32(bM) {
		ai = bO
		goto ah
	}
	if j == c {
		goto e
	}
	e = j
	goto b
k:
	if uint32(l1) < 2 {
		goto ak
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cz != 47 {
		goto al
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cA != 47 {
		goto am
	}
	d = l0 + 2
	goto c
s:
	if bp != 1 {
		goto k
	}
	if bo == c {
		goto p
	}
	goto k
K:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if cy == 58 {
		goto an
	}
	bn = l
ao:
	e = bn
	goto b
ap:
	if uint32(l1) < 2 {
		goto aq
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cw != 47 {
		goto ar
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cx != 47 {
		goto as
	}
	d = l0 + 2
	goto c
h:
	A = b + 1
	if uint32(c) <= uint32(A) {
		goto at
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 9 < uint32((cj-48)&255) {
		g = 1
		h = A
		goto d
	}
	av = 2
	Y = b + av
	if uint32(c) <= uint32(Y) {
		g = av
		h = Y
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 9 < uint32((ck-48)&255) {
		g = av
		h = Y
		goto d
	}
	aw = 3
	Z = b + aw
	if uint32(c) <= uint32(Z) {
		g = aw
		h = Z
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if 9 < uint32((cl-48)&255) {
		g = aw
		h = Z
		goto d
	}
	ax = 4
	aa = b + ax
	if uint32(c) <= uint32(aa) {
		g = ax
		h = aa
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 9 < uint32((cm-48)&255) {
		g = ax
		h = aa
		goto d
	}
	ay = 5
	ab = b + ay
	if uint32(c) <= uint32(ab) {
		g = ay
		h = ab
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 9 < uint32((cn-48)&255) {
		g = ay
		h = ab
		goto d
	}
	bf = 6
	az = b + bf
	if uint32(c) <= uint32(az) {
		g = bf
		h = az
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	co = base.B2i32(uint32((aA-48)&255) < 10)
	if uint32((aA-48)&255) < 10 {
		goto au
	}
	bg = az
av:
	if uint32((aA-48)&255) < 10 {
		goto aw
	}
	bh = 6
ax:
	g = bh
	h = bg
d:
	if 4 < uint32(g-2) {
		goto ay
	}
	if h != c {
		goto az
	}
aA:
	aB = g - 1
	if aB != 0 {
		goto aB
	}
aC:
	bi = 0
	bj = 10
	bk = i + bj
	*(*uint8)(unsafe.Add(a, uint32(bk+aB))) = uint8(bi)
	bl = Fn27940(m, bk, i+4, bj)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if 65535 < uint32(bl) {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cr == i+10 {
		goto t
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bl)
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cs)
	if uint32(l1) < 2 {
		d = l0
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ct != 47 {
		d = l0
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cu == 47 {
		goto aD
	}
	bm = 0
aE:
	d = l0 + bm
	goto c
m:
	if b == 0 {
		goto ap
	}
	goto h
z:
	if uint32(b+1) < uint32(c) {
		goto aF
	}
aG:
	if uint32(l1) < 2 {
		goto aH
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b0 != 47 {
		goto aI
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b1 != 47 {
		goto aJ
	}
	d = l0 + 2
	goto c
aF:
	aT = Fn27941(m, l0, 63, l1)
	a = m.M
	if aT != 0 {
		goto aK
	}
	ao = c
aL:
	aU = Fn27941(m, l0, 35, ao-l0)
	a = m.M
	if aU != 0 {
		goto aM
	}
	aV = ao
aN:
	if uint32(b) < uint32(aV) {
		goto h
	}
	goto aG
aK:
	ao = aT
	goto aL
aM:
	aV = aU
	goto aN
aH:
	e = l0
	goto b
aI:
	e = l0
	goto b
aJ:
	e = l0
	goto b
A:
	t = b - l0
	u = Fn9485(m, t&-8+24)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	ap = u + 16
	if t != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	aW = ap + t
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(b3)
	U = ap
aQ:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(aX == 127)|base.B2i32(uint32(aX) < 32) != 0 {
		goto aR
	}
aS:
	aY = U + 1
	if uint32(aY) < uint32(aW) {
		U = aY
		goto aQ
	}
	goto e
aO:
	base.MemoryCopy(m, ap, l0, t)
	goto aP
aR:
	b4 = 95
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(b4)
	goto aS
B:
	if uint32(c) <= uint32(k) {
		v = k
		goto u
	}
	aZ = l0 + l1
	V = k
	a0 = aZ + (b ^ -1)
aT:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 9 < uint32((b6-48)&255) {
		v = V
		goto u
	}
	a1 = 1
	a2 = a0 - a1
	if a2 != 0 {
		V = V + a1
		a0 = a2
		goto aT
	}
	v = aZ
u:
	if v != c {
		goto aU
	}
	if c-b < 7 {
		goto h
	}
v:
	w = b - l0
	x = Fn9485(m, w&-8+24)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aq = x + 16
	if w != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	a3 = w + aq
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(b9)
	W = aq
aX:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(a4 == 127)|base.B2i32(uint32(a4) < 32) != 0 {
		goto aY
	}
aZ:
	a5 = W + 1
	if uint32(a5) < uint32(a3) {
		W = a5
		goto aX
	}
	e = k
	goto b
aU:
	if 6 < v-b {
		goto v
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b7 != 47 {
		goto v
	}
	goto h
aV:
	base.MemoryCopy(m, aq, l0, w)
	goto aW
aY:
	ca = 95
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ca)
	goto aZ
C:
	base.MemoryCopy(m, z, l0, y)
	goto D
F:
	cd = 95
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cd)
	goto G
H:
	au = 0
	goto n
a0:
	au = 0
	goto n
J:
	at = 1
	be = bb - at
	if be != 0 {
		ar = ar + at
		as = as + at
		bb = be
		goto I
	}
	goto a0
at:
	bo = A
	bp = 1
	goto s
au:
	bg = b + 7
	goto av
aw:
	bh = 7
	goto ax
ay:
	bo = h
	bp = g
	goto s
az:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cp != 47 {
		goto k
	}
	goto aA
aB:
	base.MemoryCopy(m, i+10, A, aB)
	goto aC
t:
	Fn7980(m, f)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	S = bi
	goto f
aD:
	bm = 2
	goto aE
aq:
	e = l0
	goto b
ar:
	e = l0
	goto b
as:
	e = l0
	goto b
an:
	bn = b + 4
	goto ao
ak:
	e = l0
	goto b
al:
	e = l0
	goto b
am:
	e = l0
	goto b
U:
	aC = bq
	goto V
W:
	aD = br
	goto X
Y:
	j = bs
	goto Z
ab:
	bu = ac - 1
	if bu != 0 {
		ac = bu
		goto aa
	}
	n = aE
	goto r
ac:
	r = n - d
	ad = Fn27941(m, d, 58, r)
	a = m.M
	if ad != 0 {
		goto a1
	}
	F = Fn9485(m, r&-8+24)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	aI = F + 16
	if r != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	bB = aI + r
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(cJ)
	if d == n {
		goto l
	}
	ag = aI
a4:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(bC == 127)|base.B2i32(uint32(bC) < 32) != 0 {
		goto a5
	}
a6:
	bD = ag + 1
	if uint32(bD) < uint32(bB) {
		ag = bD
		goto a4
	}
l:
	o = n + 1
	goto ad
a1:
	B = ad - d
	C = Fn9485(m, B&-8+24)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	aF = C + 16
	if B != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	bv = aF + B
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(cD)
	if d != ad {
		goto a9
	}
ba:
	aG = ad + 1
	D = n - aG
	E = Fn9485(m, D&-8+24)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	aH = E + 16
	if D != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	by = D + aH
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(cG)
	if n == aG {
		goto l
	}
	af = aH
bd:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if base.B2i32(bz == 127)|base.B2i32(uint32(bz) < 32) != 0 {
		goto be
	}
bf:
	bA = af + 1
	if uint32(bA) < uint32(by) {
		af = bA
		goto bd
	}
	goto l
a7:
	base.MemoryCopy(m, aF, d, B)
	goto a8
a9:
	ae = aF
bg:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if base.B2i32(bw == 127)|base.B2i32(uint32(bw) < 32) != 0 {
		goto bh
	}
bi:
	bx = ae + 1
	if uint32(bx) < uint32(bv) {
		ae = bx
		goto bg
	}
	goto ba
bh:
	cE = 95
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(cE)
	goto bi
bb:
	base.MemoryCopy(m, aH, aG, D)
	goto bc
be:
	cH = 95
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(cH)
	goto bf
a2:
	base.MemoryCopy(m, aI, d, r)
	goto a3
a5:
	cK = 95
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(cK)
	goto a6
j:
	bE = j - o
	aJ = 0
	if bE == aJ {
		p = aJ
		goto w
	}
	ah = bE
bj:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(o-1)))))
	if 58 != cN {
		goto bk
	}
	p = o + ah - 1
w:
	if p == 0 {
		goto bl
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if cO != 0 {
		H = p
		goto g
	}
	bG = p + 1
	G = j - bG
	if 6 <= G {
		goto p
	}
	if G <= 0 {
		H = p
		goto g
	}
	if G != 0 {
		goto bm
	}
bn:
	bH = 0
	bI = 10
	bJ = i + bI
	*(*uint8)(unsafe.Add(a, uint32(bJ+G))) = uint8(bH)
	bK = Fn27940(m, bJ, i, bI)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if 65535 < uint32(bK) {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if cQ == i+10 {
		goto q
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bK)
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cR)
	H = p
	goto g
bk:
	bF = ah - 1
	if bF != 0 {
		ah = bF
		goto bj
	}
	p = aJ
	goto w
bl:
	H = j
	goto g
bm:
	base.MemoryCopy(m, i+10, bG, G)
	goto bn
ae:
	Fn7980(m, f)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	S = bL
	goto f
af:
	base.MemoryCopy(m, aK, o, s)
	goto ag
ai:
	cV = 95
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cV)
	goto aj
L:
	aM = aL + 1
	if uint32(aM) < uint32(c) {
		goto bo
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cZ
bp:
	L = aL
	goto M
bo:
	J = c - aM
	K = Fn9485(m, J&-8+24)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	aN = K + 16
	if J != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	bP = J + aN
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(cX)
	aj = aN
bs:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if base.B2i32(bQ == 127)|base.B2i32(uint32(bQ) < 32) != 0 {
		goto bt
	}
bu:
	bR = aj + 1
	if uint32(bR) < uint32(bP) {
		aj = bR
		goto bs
	}
	goto bp
bq:
	base.MemoryCopy(m, aN, aM, J)
	goto br
bt:
	cY = 95
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(cY)
	goto bu
N:
	P = L
	goto o
O:
	N = L - aO
	O = Fn9485(m, N&-8+24)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 94489280513
	aP = O + 16
	if N != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	bS = N + aP
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(c1)
	al = aP
bx:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if base.B2i32(bT == 127)|base.B2i32(uint32(bT) < 32) != 0 {
		goto by
	}
bz:
	bU = al + 1
	if uint32(bU) < uint32(bS) {
		al = bU
		goto bx
	}
	P = ak
	goto o
bv:
	base.MemoryCopy(m, aP, aO, N)
	goto bw
by:
	c2 = 95
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(c2)
	goto bz
P:
	base.MemoryCopy(m, aQ, e, Q)
	goto Q
S:
	c6 = 95
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(c6)
	goto T
}
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ba, bb, bc, aj, bd, be, bf, A, G, ak, al, am, bg, bh, p int32
	var bi, t, B, bj, an, o, bk, ao, bl, bm, bn, bo, ap, bp, aq, bq int32
	var br, c, q, ar, as, at, H, bs, bt, au, b, d, h, I, i, g int32
	var av, bu, bv, bw, bx, by, bz, j, aw, u, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, ax, bK, bL, bM, C, k, bN, bO, ay, v, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, az, bZ, b0, b1, D, aA, J, r int32
	var K, b2, b3, b4, b5, aB, L, b6, b7, aC, aD, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, N, cj, ck, cl, aE, cm, cn, aF, aG, co int32
	var cp, cq, l, aH, w, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aI int32
	var cB, cC, cD, E, n, cE, x, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, aJ, cP, cQ, cR, F, O, P, cS, cT, cU, cV, cW, Q, R, cX int32
	var aK, aL, cY, aM, cZ, c0, c1, aN, aO, S, T, c2, U, V, W, X int32
	var Y, Z, aP, c3, c4, aQ, y, e, s, f, aa, aR, aS, c5, c6, c7 int32
	var c8, aT, c9, da, ab, db, dc, dd, aU, de, df, aV, ac, ad, dg, aW int32
	var aX, dh, aY, di, dj, dk, ae, dl, dm, dn, aZ, do, dp, a0, a1, af int32
	var dq, ag, ah, dr, a2, a3, ds, a4, dt, du, dv, dw, dx, a5, a6, a7 int32
	var dy, dz, ai, dA, dB, dC, dD, a8, a9 int32
	z = 0
	if uint32(l2) <= uint32(l1) {
		goto x
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bc - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 17, 18, 19, 20, 21, 22, 45, 49, 50, 51, 52, 53, 54:
		goto y
	default:
	case 38, 70:
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, dA, l3)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
c:
	a9 = 0
A:
	return a9
x:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, ba, l3)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		goto c
	}
a:
	return 0
B:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, dC, l3)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + a8
	goto c
y:
	bo = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l3, 16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = ap
	if ap == 0 {
		goto C
	}
	br = m.G0
	c = br - 32
	m.G0 = c
	q = l1
	ar = 0
	as = z
	at = z
	H = z
D:
	if uint32(l2) <= uint32(q) {
		goto E
	}
	if ar&1 != 0 {
		goto F
	}
	au = 0
	b = q
	d = au
	h = as
	I = au
	i = at
	g = H
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch av - 46 {
	case 0:
		goto H
	default:
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto I
	case 12:
		goto J
	case 19, 20, 21, 22, 23, 24:
		goto K
	case 47:
		goto L
	case 51, 52, 53, 54, 55, 56:
		goto M
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, cV, l3)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
b:
	ai = 0
l:
	m.G0 = c + 32
	return ai
z:
	aj = l2 - l1
	if aj <= 1 {
		goto N
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch bf - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto O
	default:
		goto B
	}
N:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, bd, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto c
O:
	if uint32(l2) <= uint32(l1+2) {
		goto m
	}
	A = z
P:
	G = l1 + A
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	switch ak - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto Q
	default:
	}
	am = G + 2
	if uint32(am) < uint32(l2) {
		goto R
	}
m:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, bg, l3)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto c
R:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak != 46 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	t = G + 3
	if uint32(t) < uint32(l2) {
		goto T
	}
U:
	Fn8267(m, p, l3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	goto c
Q:
	al = A + 1
	if l1+al+2 != l2 {
		A = al
		goto P
	}
	goto m
S:
	Fn8267(m, p, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	goto c
V:
	ao = 0
	if o == ao {
		a9 = ao
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = o
	if uint32(l2) <= uint32(o) {
		goto W
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bm != 93 {
		goto X
	}
	return o + 1
T:
	B = t
Y:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch bj - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto Z
	default:
		o = B
	}
aa:
	if t != o {
		goto V
	}
	goto U
ab:
	o = aj - A + t - 3
	goto aa
Z:
	an = B + 1
	if an != l2 {
		B = an
		goto Y
	}
	goto ab
W:
	Fn8267(m, p, l3)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	return 0
X:
	Fn8267(m, p, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	return 0
C:
	Fn8267(m, aq, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto b
F:
	aQ = 0
	y = aQ
	e = aQ
	s = 1
ac:
	f = q + y
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aR = aa - 48
	if 10 <= uint32(aR) {
		goto ad
	}
	if e != 4 {
		goto ae
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, c7, l3)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	goto b
af:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, c3, l3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto d
E:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, bs, l3)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto d
n:
	goto af
i:
	aP = U + 1
	if uint32(aP) < uint32(l2) {
		b = aP
		d = V
		h = W
		I = X
		i = Y
		g = Z
		goto G
	}
	goto n
j:
	c2 = av + S
	*(*uint8)(unsafe.Add(a, uint32(c+28+d))) = uint8(c2)
	U = b
	V = d + 1
	W = h
	X = T
	Y = i
	Z = g
	goto i
o:
	Q = c + 28
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch d - 1 {
	case 0:
		aM = R
		goto ag
	case 1:
		goto ah
	default:
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	aK = cX*10 + R*100
	aL = 2
ai:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aL+Q))))
	aM = cY + aK
ag:
	cZ = aM & 255
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+28))
	*(*uint8)(unsafe.Add(a, uint32(c1)+12)) = uint8(cZ)
	aN = 1
	aO = b + aN
	if uint32(aO) < uint32(l2) {
		q = aO
		ar = aN
		as = h
		at = i
		H = g
		goto D
	}
	goto n
L:
	if i == 0 {
		goto aj
	}
	if d <= 0 {
		O = g
		goto p
	}
	if 7 <= h {
		goto ak
	}
	l = c + 28
	aH = 1
	w = c + 14 + g<<(uint(aH)%32)
	switch d - aH {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	default:
	}
ap:
	O = g + 1
p:
	P = O << 1
	if P != 0 {
		goto aq
	}
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cU)+20)) = b
	ai = b + 1
	goto l
H:
	if 6 < h+i {
		goto k
	}
	if base.B2i32(i == 0)&base.B2i32(h < 6) != 0 {
		goto k
	}
	if I != 0 {
		goto k
	}
	if d&-5 != 0 {
		goto as
	}
k:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, ch, l3)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
J:
	if 0 < d {
		goto at
	}
	J = d
	r = h
	K = g
au:
	if 8-i <= r {
		goto av
	}
	if l2-b <= 1 {
		goto aw
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aB == 58 {
		goto ax
	}
	if r == 0 {
		goto q
	}
	if aB == 93 {
		goto q
	}
	U = b
	V = J
	W = r
	X = 0
	Y = i
	Z = K
	goto i
I:
	if d != 4 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, by, l3)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
K:
	if d != 4 {
		goto az
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, bw, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
M:
	if d != 4 {
		goto aA
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, bu, l3)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
aA:
	S = 169
	T = 1
	goto j
az:
	S = 201
	T = 1
	goto j
ay:
	S = 208
	T = I
	goto j
at:
	if i != 0 {
		goto aB
	}
	k = c + 28
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	ay = 1
	v = bO + h<<(uint(ay)%32)
	switch d - ay {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	default:
	}
aG:
	aA = g
aH:
	J = 0
	r = h + 1
	K = aA
	goto au
aB:
	j = c + 28
	aw = 1
	u = c + 14 + g<<(uint(aw)%32)
	switch d - aw {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	default:
	}
aM:
	aA = g + 1
	goto aH
e:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(C)
	goto aM
aL:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ax = 4
	bK = bI + bJ<<(uint(ax)%32)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bK)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	C = bL + bM<<(uint(ax)%32)
	goto e
aK:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	C = bG + bH<<4
	goto e
aJ:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = bD + bE<<4
	goto e
aI:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = bB
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(D)
	goto aG
aF:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	az = 4
	bZ = bX + bY<<(uint(az)%32)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	D = b0 + b1<<(uint(az)%32)
	goto f
aE:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	D = bV + bW<<4
	goto f
aD:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	D = bS + bT<<4
	goto f
aC:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	D = bQ
	goto f
av:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, b2, l3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, b4, l3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto d
ax:
	L = b + 1
	if i != 0 {
		goto aN
	}
	aC = r << 1
	aD = 16 - aC
	if aD != 0 {
		goto aO
	}
aP:
	if l2-L <= 1 {
		goto aQ
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cc != 58 {
		goto aR
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, cd, l3)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 2
	goto b
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, b6, l3)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	goto b
aO:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	base.MemoryFill(m, b9+aC, int32(0), aD)
	goto aP
aQ:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, ca, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto d
aR:
	U = L
	V = J
	W = r
	X = 0
	Y = 1
	Z = K
	goto i
q:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, cf, l3)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
as:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if d < 2 {
		goto r
	}
	if N != 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, cj, l3)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - d
	goto b
r:
	if d != 3 {
		goto o
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if uint32(cl+(aE*10+N*100)) < 256 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, cm, l3)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if 3 <= uint32(N) {
		goto aS
	}
	if 6 <= uint32(aE) {
		goto aT
	}
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - aF
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - 3
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - 2
	goto b
aU:
	n = c + 28
	cE = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	x = cE + 14
	switch d - 1 {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2:
		goto aX
	case 3:
		goto aY
	default:
	}
aZ:
	O = g
	goto p
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(h == 7)&base.B2i32(0 < d) != 0 {
		goto aU
	}
	Fn8267(m, aG, l3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
ak:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, cp, l3)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
g:
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(E)
	goto ap
ao:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aI = 4
	cB = cz + cA<<(uint(aI)%32)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	E = cC + cD<<(uint(aI)%32)
	goto g
an:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	E = cx + cy<<4
	goto g
am:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ct)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = cu + cv<<4
	goto g
al:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = cs
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(F)
	goto aZ
aY:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aJ = 4
	cP = cN + cO<<(uint(aJ)%32)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	F = cQ + cR<<(uint(aJ)%32)
	goto h
aX:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	F = cL + cM<<4
	goto h
aW:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = cI + cJ<<4
	goto h
aV:
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = cG
	goto h
aq:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+28))
	base.MemoryCopy(m, cT-P+16, c+14, P)
	goto ar
ah:
	aK = R * 10
	aL = 1
	goto ai
a0:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, dy, l3)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto d
s:
	a7 = y + 1
	if l2-q != a7 {
		y = a7
		e = a6
		s = a5
		goto ac
	}
	goto a0
ae:
	*(*uint8)(unsafe.Add(a, uint32(c+28+e))) = uint8(aR)
	a5 = s
	a6 = e + 1
	goto s
a1:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, dw, l3)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	goto b
a2:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if e < 2 {
		goto t
	}
	if ae != 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, dl, l3)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q - e + y
	goto b
a3:
	if e&-5 != 0 {
		goto a4
	}
	aT = 0
a5:
	if aT == 0 {
		goto a6
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if e < 2 {
		goto u
	}
	if ab != 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, db, l3)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q - e + y
	goto b
ad:
	if aa == 46 {
		goto a3
	}
	if aa != 93 {
		goto a1
	}
	if e&-5 != 0 {
		goto a7
	}
	aS = 0
a8:
	if aS != 0 {
		goto a2
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, c5, l3)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	goto b
a7:
	aS = base.B2i32(s == 3)
	goto a8
a4:
	aT = base.B2i32(s != 4)
	goto a5
a6:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, c9, l3)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	goto b
u:
	if e != 3 {
		goto v
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if uint32(dd+(aU*10+ab*100)) < 256 {
		goto v
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, de, l3)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if 3 <= uint32(ab) {
		goto a9
	}
	if 6 <= uint32(aU) {
		goto ba
	}
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f - aV
	goto b
v:
	ac = c + 28
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch e - 1 {
	case 0:
		aY = ad
		goto bb
	case 1:
		goto bc
	default:
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	aW = dg*10 + ad*100
	aX = 2
bd:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ac))))
	aY = dh + aW
bb:
	di = aY & 255
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+28))
	*(*uint8)(unsafe.Add(a, uint32(dk+s+12))) = uint8(di)
	a5 = s + 1
	a6 = 0
	goto s
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f - 3
	goto b
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f - 2
	goto b
bc:
	aW = ad * 10
	aX = 1
	goto bd
t:
	if e != 3 {
		goto w
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if uint32(dn+(aZ*10+ae*100)) < 256 {
		goto w
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, do, l3)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if 3 <= uint32(ae) {
		goto be
	}
	if 6 <= uint32(aZ) {
		goto bf
	}
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f - a0
	goto b
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = f
	af = H << 1
	if af != 0 {
		goto bg
	}
bh:
	ag = c + 28
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	switch e - 1 {
	case 0:
		a4 = ah
		goto bi
	case 1:
		goto bj
	default:
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	a2 = dr*10 + ah*100
	a3 = 2
bk:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(a3+ag))))
	a4 = ds + a2
bi:
	dt = a4 & 255
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+28))
	*(*uint8)(unsafe.Add(a, uint32(dv)+15)) = uint8(dt)
	ai = f + 1
	goto l
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f - 3
	goto b
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f - 2
	goto b
bg:
	dq = *(*int32)(unsafe.Add(a, uint32(a1)+28))
	base.MemoryCopy(m, dq-af+12, c+14, af)
	goto bh
bj:
	a2 = ah * 10
	a3 = 1
	goto bk
}
func Fn8565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var bL, av, bM, d, aw, z, bN, A, bO, bP, ax, ay, bQ, az, bR, q int32
	var h, i, J, bS, bT, f, bU, bV, bW, bX, bY, bZ, j, B, aA, b0 int32
	var b1, b2, b3, b4, aB, b5, b6, b7, b8, b9, ca, r, cb, cc, K, aC int32
	var aD, Z, L, cd, b, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, aE, cr, cs, ct, cu, cv, aF, cw, cx, aG, cy, cz, cA, cB int32
	var aH, cC, aa, N, cD, cE, aI, cF, ab, cG, ac, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, aJ, cQ, cR, ad, aK, aL, aM, aN, cS, aO, cT, aP int32
	var cU, cV, p, cW, cX, cY, cZ, aQ, aR, aS, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, aT, c9, aU, da, aV, db, aW, dc, C, D, s, ae, aX int32
	var af, aY, O, aZ, ag, ah, P, a0, ai, a1, Q, a2, k, g, l, E int32
	var dd, R, S, aj, ak, a3, al, a4, a5, am, F, G, H, t, u, v int32
	var T, U, a6, a7, an, a8, a9, ba, V, W, de, df, ao, bb, bc, dg int32
	var dh, di, dj, bd, be, bf, dk, dl, bg, dm, dn, do, e, dp, bh, dq int32
	var bi, bj, ap, X, dr, c, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, bk, dG, dH, dI, dJ, dK, bl, dL, dM, bm, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, bn, d8, d9, ea, eb, ec, bo, ed, ee, bp, ef, bq, eg int32
	var eh, ei, ej, ek, el, br, bs, em, en, eo, bt, ep, eq, er, es, bu int32
	var bv, et, eu, ev, ew, ex, ey, ez, eA, eB, bw, eC, bx, eD, by, eE int32
	var bz, aq, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, bA, eX, eY, eZ, e0, e1, bB, e2, e3, bC, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, ar, fg, bD, fh, fi, fj int32
	var n, fk, bE, fl, Y, fm, fn, fo, fp, o, fq, fr, I, fs, ft, fu int32
	var fv, bF, fw, fx, fy, fz, fA, fB, bG, fC, fD, fE, fF, fG, fH, bH int32
	var w, x, y, bI, bJ, bK, fI, fJ, as, at, fK, fL, au int32
	_, _, _, _, _ = df, eU, e0, fu, fA
	bL = l10
	av = 0
	bM = m.G0
	d = bM - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	aw = 1
	z = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	bN = *(*int32)(unsafe.Add(a, _consts[59]))
	A = m.T0[bN].(func(*base.Module, int32) int32)(m, z+aw)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if A == 0 {
		au = aw
		goto m
	}
	if z != 0 {
		goto s
	}
t:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(z+A))) = uint8(ax)
	if l7 != 0 {
		goto u
	}
	ay = 8876743
v:
	bQ = *(*int32)(unsafe.Add(a, _consts[60]))
	az = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, ay, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if az == 0 {
		goto w
	}
	q = az
	h = z
	i = A
	J = 1
x:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+236))
	f = m.T0[bT].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if f == 0 {
		goto y
	}
	j = q
z:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aA != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	b4 = *(*int32)(unsafe.Add(a, _consts[61]))
	aB = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, h, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aB
	if h != 0 {
		goto C
	}
D:
	if f != 0 {
		goto E
	}
	r = 0
F:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+520))
	if cc != 0 {
		bH = j
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l11 == 0 {
		goto G
	}
	bi = d + 28
	bj = d + 24
	ap = d + 20
	X = d + 16
	dr = m.G0
	c = dr - 1168
	m.G0 = c
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+56))
	m.T0[du].(func(*base.Module, int32))(m, c+568)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if J == 0 {
		goto H
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	m.T0[dP].(func(*base.Module, int32))(m, c)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(dR)
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if dS&16 != 0 {
		goto I
	}
J:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+88))
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if 50123 <= uint32(dX) {
		goto K
	}
L:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	d3 = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		goto M
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	if bp == 0 {
		goto h
	}
	m.T0[bp].(func(*base.Module, int32))(m, c)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
h:
	if f == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bq == 0 {
		goto o
	}
	eg = m.T0[bq].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, l0, i, h, l2, l3, bi, bj, ap, X)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 1 {
		n = 1
		goto c
	}
o:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+576))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, l0, c+568)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+1108))
	if br != 0 {
		goto N
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ep = *(*int32)(unsafe.Add(a, uint32(bt)+556))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.T0[eq].(func(*base.Module, int32))(m, bt)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
O:
	es = *(*int32)(unsafe.Add(a, uint32(c)+580))
	if es == 254 {
		goto P
	}
	aq = ek
Q:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+520))
	if eG != 0 {
		goto R
	}
	switch aq {
	case 0:
		goto S
	case 1:
		goto e
	default:
		n = aq
	}
c:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+576))
	bE = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	if bE != 0 {
		goto T
	}
U:
	m.G0 = c + 1168
	Y = n
V:
	Fn27978(m, r)
	a = m.M
	if j == 0 {
		o = j
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if fm == 0 {
		o = j
		goto p
	}
	fn = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[fn].(func(*base.Module, int32))(m, j)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = fp
p:
	if i != 0 {
		goto W
	}
X:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Y != 1 {
		goto Y
	}
	bF = 1
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+520))
	if fx != 0 {
		w = o
		x = bF
		y = I
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if fz != 0 {
		q = o
		h = fy
		i = I
		J = 0
		goto x
	}
	w = o
	x = bF
	y = I
f:
	if y == 0 {
		as = w
		at = x
		goto Z
	}
	bI = w
	bJ = x
	bK = y
aa:
	fI = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[fI].(func(*base.Module, int32))(m, bK)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	as = bI
	at = bJ
Z:
	if as == 0 {
		au = at
		goto m
	}
	fK = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[fK].(func(*base.Module, int32))(m, as)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	au = at
m:
	m.G0 = d + 32
	return au
a:
	return 0
s:
	bP = *(*int32)(unsafe.Add(a, uint32(l6)))
	base.MemoryCopy(m, A, bP, z)
	goto t
u:
	ay = l7
	goto v
w:
	bI = ax
	bJ = 1
	bK = A
	goto aa
n:
	w = bH
	x = 1
	y = i
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	fA = Fn11843(m, d+20, 0, 9005294, d)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fD = *(*int32)(unsafe.Add(a, uint32(bG)+556))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	m.T0[fE].(func(*base.Module, int32, int32, int32, int32))(m, bG, 2054, 9209277, fC)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn9438(m, fG)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	bH = q
	goto n
y:
	if J == 0 {
		goto ab
	}
	bV = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[bV].(func(*base.Module, int32, int32))(m, q, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, _consts[60]))
	bY = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, 8876743, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	j = bY
	goto z
A:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	b1 = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[b1].(func(*base.Module, int32, int32))(m, aA, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto B
C:
	base.MemoryCopy(m, aB, i, h)
	goto D
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, 0, d+12, l0, l1, l2, l3, i, h, b7, l9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	r = b9
	goto F
G:
	aC = d + 28
	aD = d + 24
	Z = d + 20
	L = d + 16
	cd = m.G0
	b = cd - 640
	m.G0 = b
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	m.T0[cf].(func(*base.Module, int32))(m, b+56)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if J == 0 {
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	m.T0[cA].(func(*base.Module, int32))(m, b+4)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l9
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	cC = *(*int32)(unsafe.Add(a, uint32(aH)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cC
	aa = *(*int32)(unsafe.Add(a, uint32(aH)+44))
	if aa == 0 {
		ac = l8
		goto q
	}
	if aa != 0 {
		goto ad
	}
ae:
	ab = 0
af:
	if ab == 0 {
		ac = l8
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = cG
q:
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if cI&16 != 0 {
		goto ag
	}
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cN = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, l0, b+4)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto ai
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	ad = 23109536
	aK = 1
aj:
	if cR == aK {
		aN = ad
		goto ak
	}
	aL = ad + 28
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != 0 {
		ad = aL
		aK = aM
		goto aj
	}
	aN = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aN
	cS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if aO == 0 {
		goto i
	}
	m.T0[aO].(func(*base.Module, int32))(m, b+4)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
i:
	if f == 0 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if aP == 0 {
		goto r
	}
	cU = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, l0, i, h, l2, l3, aC, aD, Z, L)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU == 1 {
		e = 1
		goto b
	}
r:
	p = 1
	cW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, l0, b+56)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if base.B2i32(cY != 1)&base.B2i32(uint32(aQ) < 254) == 0 {
		goto al
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bf != 0 {
		goto am
	}
an:
	if be == 0 {
		goto ao
	}
	bg = 0
	dm = *(*int32)(unsafe.Add(a, _consts[64]))
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, be, bd, bg)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = dn
	e = bg
b:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if bh != 0 {
		goto ap
	}
aq:
	m.G0 = b + 640
	Y = e
	goto V
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	m.T0[ci].(func(*base.Module, int32))(m, b+4)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cm = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l0, b+4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto ar
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if aG == 0 {
		goto i
	}
	m.T0[aG].(func(*base.Module, int32))(m, b+4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto i
ar:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	m.T0[cp].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cr = *(*int32)(unsafe.Add(a, _consts[65]))
	cs = *(*int32)(unsafe.Add(a, uint32(aE)+556))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	m.T0[ct].(func(*base.Module, int32, int32, int32, int32))(m, aE, 2006, 9209277, cr)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if aF != 0 {
		goto as
	}
at:
	e = 1
	goto b
as:
	m.T0[aF].(func(*base.Module, int32))(m, b+4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto at
ad:
	N = 23109536
au:
	cD = *(*int32)(unsafe.Add(a, uint32(N+4)))
	cE = Fn27944(m, cD, aa)
	a = m.M
	if cE == 0 {
		goto av
	}
	aI = N + 28
	cF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cF != 0 {
		N = aI
		goto au
	}
	goto ae
av:
	ab = N
	goto af
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK
	goto ah
ai:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if aJ != 0 {
		goto aw
	}
ax:
	e = 1
	goto b
aw:
	m.T0[aJ].(func(*base.Module, int32))(m, b+4)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto ax
al:
	switch aQ - 254 {
	case 0:
		goto ay
	case 1:
	default:
		e = p
		goto b
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+613)))
	if dc != 0 {
		goto az
	}
aA:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+556))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+620))
	if bc != 0 {
		goto aB
	}
	di = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.T0[di].(func(*base.Module, int32))(m, ao)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	e = p
	goto b
ay:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+624))
	if aR == 0 {
		goto aC
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+628))
	c4 = *(*int32)(unsafe.Add(a, _consts[64]))
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, aR, c3, 0)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c5
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if c8 != 0 {
		goto aD
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = aW
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW
	e = p
	goto b
aC:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	c0 = *(*int32)(unsafe.Add(a, uint32(aS)+556))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	m.T0[c1].(func(*base.Module, int32, int32, int32, int32))(m, aS, 2000, 9209277, 8832261)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e = p
	goto b
aD:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(L))) = aT
	c9 = *(*int32)(unsafe.Add(a, _consts[59]))
	aU = m.T0[c9].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if aV == 0 {
		e = p
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+632))
	base.MemoryCopy(m, aU, db, aV)
	e = p
	goto b
az:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	D = C + 513
	s = b + 613
	ae = 5
	if (D^s)&3 != 0 {
		goto aE
	}
	if s&3 == 0 {
		goto aF
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aX)
	if aX == 0 {
		goto aG
	}
	af = C + 514
	aY = 4
	O = b + 614
	if O&3 == 0 {
		k = af
		g = O
		l = aY
		E = 1
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aZ)
	if aZ == 0 {
		t = af
		u = O
		v = aY
		goto d
	}
	ag = C + 515
	ah = 3
	P = b + 615
	if P&ah == 0 {
		k = ag
		g = P
		l = ah
		E = 1
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(a0)
	if a0 == 0 {
		t = ag
		u = P
		v = ah
		goto d
	}
	ai = C + 516
	a1 = 2
	Q = b + 616
	if Q&3 == 0 {
		k = ai
		g = Q
		l = a1
		E = 1
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(a2)
	if a2 == 0 {
		t = ai
		u = Q
		v = a1
		goto d
	}
	k = C + 517
	g = b + 617
	l = 1
	E = 1
g:
	if E == 0 {
		V = k
		W = g
		goto j
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dd == 0 {
		F = k
		G = g
		H = l
		goto k
	}
	if uint32(l) < 4 {
		F = k
		G = g
		H = l
		goto k
	}
	R = k
	S = g
	aj = l
aH:
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = -2139062144
	if (16843008-ak|ak)&a3 != a3 {
		t = R
		u = S
		v = aj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak
	al = 4
	a4 = R + al
	a5 = S + al
	am = aj - al
	if 3 < uint32(am) {
		R = a4
		S = a5
		aj = am
		goto aH
	}
	F = a4
	G = a5
	H = am
k:
	if H == 0 {
		V = F
		W = G
		goto j
	}
	t = F
	u = G
	v = H
d:
	T = t
	U = u
	a6 = v
aI:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a7)
	if a7 == 0 {
		V = T
		W = U
		goto j
	}
	an = 1
	a8 = T + an
	a9 = U + an
	ba = a6 - an
	if ba != 0 {
		T = a8
		U = a9
		a6 = ba
		goto aI
	}
	V = a8
	W = a9
j:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(de)
	df = Fn27955(m, W)
	a = m.M
	goto aA
aE:
	F = D
	G = s
	H = ae
	goto k
aF:
	k = D
	g = s
	l = ae
	E = 1
	goto g
aG:
	t = D
	u = s
	v = ae
	goto d
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.T0[dg].(func(*base.Module, int32, int32, int32, int32))(m, ao, bc, 9209277, b+100)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	e = p
	goto b
am:
	dk = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[dk].(func(*base.Module, int32))(m, bf)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto an
ao:
	e = 0
	goto b
ap:
	m.T0[bh].(func(*base.Module, int32))(m, b+56)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aq
H:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	m.T0[dx].(func(*base.Module, int32))(m, c)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dB = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == 0 {
		goto aJ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	if bm == 0 {
		goto h
	}
	m.T0[bm].(func(*base.Module, int32))(m, c)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto h
aJ:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	m.T0[dE].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	dG = *(*int32)(unsafe.Add(a, _consts[65]))
	dH = *(*int32)(unsafe.Add(a, uint32(bk)+556))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	m.T0[dI].(func(*base.Module, int32, int32, int32, int32))(m, bk, 2006, 9209277, dG)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if bl != 0 {
		goto aK
	}
aL:
	n = 1
	goto c
aK:
	m.T0[bl].(func(*base.Module, int32))(m, c)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aL
I:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dU
	goto J
K:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(d0)
	goto L
M:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	m.T0[d6].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d8 = *(*int32)(unsafe.Add(a, _consts[65]))
	d9 = *(*int32)(unsafe.Add(a, uint32(bn)+556))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	m.T0[ea].(func(*base.Module, int32, int32, int32, int32))(m, bn, 2006, 9209277, d8)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	if bo != 0 {
		goto aM
	}
aN:
	n = 1
	goto c
aM:
	m.T0[bo].(func(*base.Module, int32))(m, c)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aN
N:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	em = *(*int32)(unsafe.Add(a, uint32(bs)+556))
	en = *(*int32)(unsafe.Add(a, uint32(em)+4))
	m.T0[en].(func(*base.Module, int32, int32, int32, int32))(m, bs, br, c+1101, c+588)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto O
P:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+1152))
	if bu == 0 {
		goto aO
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+1156))
	ex = *(*int32)(unsafe.Add(a, _consts[64]))
	ey = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, bu, ew, 0)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ey
	eA = *(*int32)(unsafe.Add(a, uint32(c)+1156))
	*(*int32)(unsafe.Add(a, uint32(bj))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(c)+1160))
	if eB != 0 {
		goto aP
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = bz
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz
l:
	aq = 1
	goto Q
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	et = *(*int32)(unsafe.Add(a, uint32(bv)+556))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	m.T0[eu].(func(*base.Module, int32, int32, int32, int32))(m, bv, 2000, 9209277, 8832261)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto l
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+1164))
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	eC = *(*int32)(unsafe.Add(a, _consts[59]))
	bx = m.T0[eC].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	if by == 0 {
		goto l
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+1160))
	base.MemoryCopy(m, bx, eE, by)
	goto l
e:
	ar = 1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1148)))
	if fg != ar {
		n = ar
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	fh = *(*int32)(unsafe.Add(a, uint32(bD)+556))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	m.T0[fi].(func(*base.Module, int32, int32, int32, int32))(m, bD, 2000, 9209277, 8832261)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	n = ar
	goto c
R:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+88))
	eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if uint32(eJ) < 50114 {
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+88))
	eN = m.T0[eM].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if 50117 < uint32(eN) {
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+24))
	m.T0[eQ].(func(*base.Module, int32))(m, c)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	if bA != 0 {
		goto aQ
	}
aR:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+88))
	e0 = m.T0[eZ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto e
aQ:
	m.T0[bA].(func(*base.Module, int32))(m, c)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto aR
S:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bB != 0 {
		goto aS
	}
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e4 = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.T0[e5].(func(*base.Module, int32))(m, bC)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+88))
	e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if 50122 < uint32(e9) {
		n = 0
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	fe = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, l0, fb)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	n = fe
	goto c
aS:
	e2 = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[e2].(func(*base.Module, int32))(m, bB)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto aT
T:
	m.T0[bE].(func(*base.Module, int32))(m, c+568)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto U
W:
	fq = *(*int32)(unsafe.Add(a, _consts[62]))
	m.T0[fq].(func(*base.Module, int32))(m, i)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto X
Y:
	if Y != 0 {
		w = o
		x = Y
		y = I
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+144))
	fu = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, l0, 211, o)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	w = o
	x = 0
	y = I
	goto f
}
func Fn8930(m *base.Module) int32 {
	a := m.M
	var K, bC, b, am, an, L, d, bD, bE, bF, ao, ap, aq, c, bG, N int32
	var bH, bI, bJ, x, bK, e, bL, O, bM, y, bN, ar, h, bO, P, bP int32
	var bQ, bR, z, bS, Q, A, bT, as, i, bU, at, au, av, bV, bW, aw int32
	var bX, ax, bY, n, bZ, b0, b1, ay, b2, az, b3, f, aA, b4, b5, b6 int32
	var b7, b8, b9, R, ca, B, cb, cc, cd, ce, cf, aB, cg, ch, ci, aC int32
	var aD, aE, cj, ck, aF, aG, C, aH, cl, cm, aI, aJ, aK, cn, co, cp int32
	var aL, cq, cr, o, aM, p, j, cs, aN, ct, aO, D, aP, aQ, cu, cv int32
	var S, aR, aS, cw, cx, cy, cz, k, T, cA, U, aT, q, V, W, aU int32
	var cB, cC, X, cD, cE, aV, aW, l, cF, Y, cG, cH, aX, cI, Z, cJ int32
	var cK, aY, aZ, cL, E, a0, cM, r, cN, cO, cP, cQ, cR, cS, a1, a2 int32
	var cT, F, a3, a4, s, aa, cU, cV, cW, cX, cY, a5, cZ, c0, c1, c2 int32
	var a6, G, c3, H, I, a7, ab, c4, ac, a8, ad, ae, c5, a9, c6, ba int32
	var t, af, J, u, ag, bb, bc, bd, c7, be, bf, bg, bh, bi, ah, bj int32
	var bk, bl, bm, c8, bn, ai, bo, c9, da, db, bp, bq, aj, br, bs, dc int32
	var ak, dd, de, df int32
	var v, w, bt, bu, bv, bw, dg, dh, di, g, bx, dj, by, al, bz, bA int64
	var bB, dk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bE, bH, bI, bP, bQ, bR, bZ, b0, b1, ce, cg, ch, cq, cy
	K = 0
	bC = m.G0
	b = bC - 208
	m.G0 = b
	am = K
	an = -1
	L = K
	d = K
m:
	if an != 1 {
		goto n
	}
	aq = am
	c = L
o:
	if aq == 0 {
		goto p
	}
	a6 = -1
	G = d
q:
	*(*int32)(unsafe.Add(a, _consts[66])) = c
	c3 = 1
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	H = 9050898
	I = 0
	Fn27733(m)
	a = m.M
	a7 = Fn27947(m, H, 61)
	a = m.M
	if H == a7 {
		goto r
	}
	ab = a7 - H
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[68]))))
	if c4 != 0 {
		t = I
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[69]))
	if ac == 0 {
		t = I
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a8 == 0 {
		t = I
		goto b
	}
	ad = a8
	ae = ac + 4
s:
	c5 = Fn27958(m, H, ad, ab)
	a = m.M
	if c5 == 0 {
		goto t
	}
u:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba != 0 {
		ad = ba
		ae = ae + 4
		goto s
	}
	t = I
b:
	af = t
v:
	if af == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = G
	J = af
e:
	u = J + 1
	ag = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	bb = ag & 255
	if bb == 32 {
		J = u
		goto e
	}
	if 4294967290 < uint32(ag-14) {
		J = u
		goto e
	}
	bc = 1
	switch bb - 43 {
	case 0:
		bd = bc
		goto f
	default:
	case 2:
		goto x
	}
	be = u - 1
	bf = ag
	bg = bc
y:
	bh = 0
	bi = bf - 48
	if uint32(bi) <= 9 {
		goto z
	}
	ai = bh
A:
	if bg != 0 {
		goto B
	}
	bo = ai
C:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = G
	c9 = 0
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(da)+240)) = base.I64_extend_i32_s(bo)
w:
	m.G0 = b + 208
	return a6
a:
	db = int32(m.ExcTag)
	dk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if db == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	Fn11252(m, 25635812, 1024, 8593, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 25636280
	bF = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = b + 32
	ao = b + 32
	ap = b + 12
	if ap != 0 {
		*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(ao))) = ap
		aq = 0
		c = bF
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bG = 1
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(bG)
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, _consts[74])) = N
	v = 0
	*(*int64)(unsafe.Add(a, _consts[75])) = v
	*(*int64)(unsafe.Add(a, _consts[76])) = v
	*(*int64)(unsafe.Add(a, _consts[77])) = v
	bH = 25633856
	*(*int64)(unsafe.Add(a, _consts[78])) = v
	*(*int32)(unsafe.Add(a, _consts[79])) = N
	*(*int64)(unsafe.Add(a, _consts[80])) = v
	*(*int32)(unsafe.Add(a, _consts[78])) = 4
	bI = 25633888
	bJ = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bJ | 1048576
	x = 0
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(x)
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(x)
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(x)
	*(*uint16)(unsafe.Add(a, _consts[84])) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	bK = m.G0
	e = bK - 16
	m.G0 = e
	bL = *(*int32)(unsafe.Add(a, _consts[85]))
	if bL != 0 {
		goto F
	}
G:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(e))) = bt
	bM = m.G0
	y = bM - 16
	m.G0 = y
	bN = *(*int32)(unsafe.Add(a, _consts[86]))
	ar = Fn27713(m, bN, 1, y+8)
	a = m.M
	if ar != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bu = *(*int64)(unsafe.Add(a, uint32(y)+8))
	bv = 1000000000
	bw = base.I64_div_u_s(bu, bv)
	*(*int64)(unsafe.Add(a, uint32(e))) = bw
	dg = bu - bw*bv
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(dg)
I:
	m.G0 = y + 16
	dh = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	di = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[87])) = dh + di*1000000000
	m.G0 = e + 16
	h = Fn9477(m, 65536)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, _consts[88])) = h
	g = 0
	*(*int64)(unsafe.Add(a, _consts[89])) = g
	*(*int32)(unsafe.Add(a, _consts[90])) = P
	*(*int64)(unsafe.Add(a, _consts[91])) = g
	*(*int64)(unsafe.Add(a, _consts[92])) = g
	*(*int64)(unsafe.Add(a, _consts[93])) = g
	*(*int64)(unsafe.Add(a, _consts[94])) = g
	*(*int64)(unsafe.Add(a, _consts[95])) = g
	*(*int64)(unsafe.Add(a, _consts[96])) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 65536
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 16
	bP = 25635584
	*(*int32)(unsafe.Add(a, _consts[97])) = P
	*(*int64)(unsafe.Add(a, _consts[98])) = g
	*(*int32)(unsafe.Add(a, _consts[99])) = 12
	bQ = 25635876
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	*(*int64)(unsafe.Add(a, _consts[101])) = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = 28
	bR = 25635944
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	*(*int64)(unsafe.Add(a, _consts[104])) = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = 4
	*(*int64)(unsafe.Add(a, _consts[106])) = 0
	z = 0
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(z)
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(z)
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(z)
	*(*int32)(unsafe.Add(a, _consts[110])) = z
	Fn11507(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn11513(m, 25635636, 40, 8589, 0)
	a = m.M
	bx = 0
	*(*int64)(unsafe.Add(a, _consts[111])) = bx
	Q = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(Q)
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(Q)
	*(*int64)(unsafe.Add(a, _consts[114])) = bx
	*(*int32)(unsafe.Add(a, _consts[115])) = Q
	A = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = A
	*(*int32)(unsafe.Add(a, _consts[117])) = 15
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(A)
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(A)
	*(*int32)(unsafe.Add(a, _consts[121])) = A
	*(*int32)(unsafe.Add(a, _consts[122])) = 25636056
	bT = 25636184
	*(*int32)(unsafe.Add(a, _consts[123])) = bT
	dj = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, _consts[125])) = dj
	by = 0
	*(*int64)(unsafe.Add(a, _consts[126])) = by
	as = 262144
	*(*int32)(unsafe.Add(a, _consts[127])) = as
	*(*int64)(unsafe.Add(a, _consts[128])) = by
	i = Fn9477(m, as)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = at
	*(*int32)(unsafe.Add(a, _consts[129])) = i
	au = i + 262144
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = au
	av = i + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	*(*int32)(unsafe.Add(a, _consts[130])) = au
	*(*int32)(unsafe.Add(a, _consts[131])) = av
	Fn11252(m, 25636192, 64, 1104, at)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn11518(m, 25639772, 7435)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aw = 0
	Fn11252(m, 25636236, 8, aw, aw)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ax = 0
	Fn11252(m, 25636384, 8, ax, ax)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = n
	*(*int32)(unsafe.Add(a, _consts[133])) = n
	*(*int32)(unsafe.Add(a, _consts[134])) = n
	*(*int32)(unsafe.Add(a, _consts[135])) = n
	bZ = 25636568
	*(*int32)(unsafe.Add(a, _consts[136])) = n
	*(*int64)(unsafe.Add(a, _consts[137])) = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = 4
	b0 = 25636584
	*(*int32)(unsafe.Add(a, _consts[139])) = 0
	*(*int64)(unsafe.Add(a, _consts[140])) = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = 16
	b1 = 25636600
	*(*int32)(unsafe.Add(a, _consts[142])) = 0
	*(*int64)(unsafe.Add(a, _consts[143])) = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = 16
	ay = Fn9485(m, 4096)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = -1
	*(*int32)(unsafe.Add(a, _consts[146])) = 1024
	*(*int32)(unsafe.Add(a, _consts[147])) = 1
	*(*int32)(unsafe.Add(a, _consts[148])) = ay
	az = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	Fn11252(m, 25636660, 8, 8530, az)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = f
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(f)
	*(*uint16)(unsafe.Add(a, _consts[150])) = uint16(f)
	*(*int32)(unsafe.Add(a, _consts[151])) = f
	*(*int32)(unsafe.Add(a, _consts[152])) = f
	aA = 25636820
	*(*int32)(unsafe.Add(a, _consts[56])) = aA
	*(*int64)(unsafe.Add(a, _consts[153])) = 16
	base.MemoryFill(m, aA, f, int32(192))
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(f)
	*(*int32)(unsafe.Add(a, _consts[155])) = f
	al = 0
	*(*int64)(unsafe.Add(a, _consts[156])) = al
	*(*int32)(unsafe.Add(a, _consts[157])) = -1
	b4 = *(*int32)(unsafe.Add(a, _consts[158]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+20))
	*(*int32)(unsafe.Add(a, _consts[159])) = b5
	b6 = *(*int32)(unsafe.Add(a, _consts[160]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	b8 = *(*int32)(unsafe.Add(a, _consts[125]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	*(*int64)(unsafe.Add(a, _consts[161])) = al
	*(*int64)(unsafe.Add(a, _consts[162])) = al
	*(*int32)(unsafe.Add(a, _consts[163])) = b9
	*(*int32)(unsafe.Add(a, _consts[164])) = b7
	R = Fn9493(m, 1, 52)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = B
	*(*int32)(unsafe.Add(a, _consts[166])) = R
	*(*int32)(unsafe.Add(a, _consts[167])) = R
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 1
	*(*int32)(unsafe.Add(a, _consts[168])) = B
	Fn11252(m, 25637200, 8, B, B)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn11252(m, 25637356, 8, 1104, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn11252(m, 25637400, 8, 7436, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 25637444
	*(*int32)(unsafe.Add(a, _consts[169])) = 0
	*(*int64)(unsafe.Add(a, _consts[170])) = 0
	*(*int32)(unsafe.Add(a, _consts[171])) = 4
	cf = 1
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(cf)
	bz = 0
	*(*int64)(unsafe.Add(a, _consts[173])) = bz
	aB = 0
	*(*uint8)(unsafe.Add(a, _consts[174])) = uint8(aB)
	cg = 25640724
	*(*int32)(unsafe.Add(a, _consts[175])) = aB
	*(*int64)(unsafe.Add(a, _consts[176])) = bz
	*(*int32)(unsafe.Add(a, _consts[177])) = 4
	ch = 25640760
	*(*int32)(unsafe.Add(a, _consts[178])) = 0
	*(*int64)(unsafe.Add(a, _consts[179])) = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = 8
	ci = 0
	*(*uint8)(unsafe.Add(a, _consts[181])) = uint8(ci)
	bA = 0
	*(*int64)(unsafe.Add(a, _consts[182])) = bA
	*(*int64)(unsafe.Add(a, _consts[183])) = bA
	aC = 0
	*(*uint8)(unsafe.Add(a, _consts[184])) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, _consts[185]))
	if aD == aC {
		goto g
	}
	aE = aD << 2
	if aE == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, _consts[186]))
	ck = *(*int32)(unsafe.Add(a, _consts[187]))
	base.MemoryFill(m, cj+ck<<2, int32(0), aE)
g:
	aF = *(*int32)(unsafe.Add(a, _consts[188]))
	if aF == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, _consts[189]))
	if aG == 0 {
		goto h
	}
	base.MemoryFill(m, aF, int32(0), aG)
h:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[190])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, _consts[191])) = C
	bB = 0
	*(*int64)(unsafe.Add(a, _consts[192])) = bB
	*(*int64)(unsafe.Add(a, _consts[193])) = bB
	aH = 88
	base.MemoryFill(m, int32(25552672), C, aH)
	base.MemoryFill(m, int32(25552808), C, aH)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	Fn9092(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	cm = *(*int32)(unsafe.Add(a, _consts[194]))
	aI = *(*int32)(unsafe.Add(a, _consts[195]))
	if aI == -1 {
		goto J
	}
	aJ = aI
K:
	Fn10042(m, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[196]))
	if aK == 0 {
		goto i
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cn == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[197])) = 0
i:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	if co != 1 {
		goto j
	}
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cp&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	aL = 1
	cq = Fn9095(m, 9210297, 23, aL, aL)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
j:
	o = *(*int32)(unsafe.Add(a, _consts[199]))
	if o != 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, _consts[200]))
	if S != 0 {
		goto M
	}
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[201])))
	if cx != 1 {
		k = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	cy = 25633888
	cz = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cz&-2 | 1
	k = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	T = 0
	base.MemoryFill(m, int32(25633640), T, int32(96))
	Fn9065(m, T, T)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[202]))
	aT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aT != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	cT = m.G0
	F = cT - 16
	m.G0 = F
	a3 = *(*int32)(unsafe.Add(a, _consts[203]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 == 0 {
		goto k
	}
	s = a4
	aa = a3 + 4
P:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+76)))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+84))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+36))
	cX = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, cU, cV)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX != -1 {
		goto Q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	Fn11863(m, 2, 8925881, F)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn27763(m, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	w = 0
	*(*int64)(unsafe.Add(a, _consts[204])) = w
	*(*int64)(unsafe.Add(a, _consts[205])) = w
	*(*int64)(unsafe.Add(a, _consts[206])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[207])) = w
	*(*int64)(unsafe.Add(a, _consts[208])) = w
	*(*int64)(unsafe.Add(a, _consts[209])) = w
	*(*int32)(unsafe.Add(a, _consts[210])) = 1
	O = 0
	*(*int32)(unsafe.Add(a, _consts[211])) = O
	*(*int32)(unsafe.Add(a, _consts[212])) = O
	*(*uint8)(unsafe.Add(a, _consts[213])) = uint8(O)
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[17])) = ar
	goto I
J:
	aJ = cm
	goto K
L:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aM&64 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j = Fn9485(m, p&-8+24)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	aN = j + 16
	if p != 0 {
		goto S
	}
T:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aN))) = uint8(ct)
	aO = 22
	D = j
	aP = j
U:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	if aO&64 != 0 {
		goto V
	}
	aQ = 262
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	Fn8999(m, b+16, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	Fn11796(m, b+16)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	k = D
	goto c
R:
	aO = aM
	D = d
	aP = o
	goto U
S:
	base.MemoryCopy(m, aN, o+16, p)
	goto T
V:
	aQ = 6
	goto W
M:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	aR = 0
	if 1 < S {
		goto X
	}
	aS = aR
Y:
	Fn8999(m, aR, aS)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	k = d
	goto c
X:
	aS = S
	goto Y
N:
	q = *(*int32)(unsafe.Add(a, uint32(U)+16))
	V = 24
	W = aT * V
	aU = W - V
	cB = base.I32_div_u_s(aU, V)
	if cB&1 == 0 {
		goto Z
	}
	aW = q
aa:
	if 24 <= uint32(aU) {
		goto ab
	}
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(U)+16))
	E = cL
	a0 = W
ad:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if cM == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if cN != 1 {
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cO != 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, cP)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+9)) = uint8(cR)
d:
	a1 = 24
	a2 = a0 - a1
	if a2 != 0 {
		E = E + a1
		a0 = a2
		goto ad
	}
	goto O
Z:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if cC != 0 {
		goto ae
	}
af:
	aW = q + 24
	goto aa
ae:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if cD == 0 {
		goto ag
	}
	aV = 1
ah:
	*(*uint8)(unsafe.Add(a, uint32(X)+9)) = uint8(aV)
	goto af
ag:
	cE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aV = base.B2i32(cE != 0)
	goto ah
ab:
	l = aW
ai:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if cF != 0 {
		goto aj
	}
ak:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	if cI != 0 {
		goto al
	}
am:
	aZ = l + 48
	if aZ != q+W {
		l = aZ
		goto ai
	}
	goto ac
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if cG == 0 {
		goto an
	}
	aX = 1
ao:
	*(*uint8)(unsafe.Add(a, uint32(Y)+9)) = uint8(aX)
	goto ak
an:
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aX = base.B2i32(cH != 0)
	goto ao
al:
	Z = *(*int32)(unsafe.Add(a, uint32(l+24)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if cJ == 0 {
		goto ap
	}
	aY = 1
aq:
	*(*uint8)(unsafe.Add(a, uint32(Z)+9)) = uint8(aY)
	goto am
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aY = base.B2i32(cK != 0)
	goto aq
k:
	m.G0 = F + 16
	c2 = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(c2)
	a6 = 0
	G = k
	goto q
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a5 != 0 {
		s = a5
		aa = aa + 4
		goto P
	}
	goto k
r:
	af = 0
	goto v
ar:
	t = a9 + 1
	goto b
t:
	a9 = ad + ab
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if c6 == 61 {
		goto ar
	}
	goto u
f:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	be = u
	bf = c7
	bg = bd
	goto y
x:
	bd = 0
	goto f
z:
	ah = be + 1
	bj = bi
	bk = bh
as:
	bl = 10
	bm = bk*bl - bj
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	bn = c8 - 48
	if uint32(bn) < uint32(bl) {
		ah = ah + 1
		bj = bn
		bk = bm
		goto as
	}
	ai = bm
	goto A
B:
	bo = 0 - ai
	goto C
D:
	bp = int32(dk)
	m.G0 = b
	bq = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = b + 12
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bs == 0 {
		goto l
	}
	if br == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dc == br {
		goto at
	}
	ak = 0
au:
	if ak != 0 {
		goto av
	}
	Fn12098(m, aj, bq)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ak = bs
	goto au
av:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+204))
	de = *(*int32)(unsafe.Add(a, uint32(b)+200))
	am = bq
	an = ak
	L = dd
	d = de
	goto m
}
func Fn9330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, dA, e, N, aQ, dB, aR, b, aS, aT, f, O, P, aU, aV, aW int32
	var ap, aq, aX, ar, as, at, aY, au, aZ, a0, d, a1, g, dC, a2, dD int32
	var dE, dF, av, Q, a3, a4, a5, aw, i, a6, R, a7, a8, a9, ax, j int32
	var ba, S, bb, bc, bd, be, bf, bg, bh, bi, bj, dG, dH, ay, dI, bk int32
	var dJ, c, k, bl, l, bm, n, T, bn, bo, bp, az, o, bq, br, bs int32
	var aA, p, bt, U, bu, bv, bw, aB, q, bx, V, by, bz, bA, bB, bC int32
	var bD, bE, bF, W, bG, bH, bI, aC, r, bJ, X, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, s, t, bS, bT, bU, aD, u, bV, Y, bW, bX, bY, aE int32
	var v, bZ, Z, b0, b1, b2, b3, b4, b5, b6, b7, w, b8, x, b9, ca int32
	var cb, aF, y, cc, aa, cd, ce, cf, aG, z, cg, ab, ch, ci, cj, ck int32
	var cl, cm, cn, co, A, ac, cp, B, ad, cq, cr, cs, aH, C, ct, cu int32
	var cv, aI, D, cw, ae, cx, cy, cz, aJ, E, cA, af, cB, cC, cD, cE int32
	var cF, cG, cH, cI, F, ag, cJ, cK, cL, aK, G, cM, ah, cN, cO, cP int32
	var aL, H, cQ, ai, cR, cS, cT, cU, cV, cW, cX, cY, aj, cZ, c0, c1 int32
	var aM, I, c2, ak, c3, c4, c5, c6, c7, c8, c9, da, dK, al, db, dc int32
	var dd, aN, J, de, am, df, dg, dh, aO, K, di, an, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, h, ds, dt, du, dv, aP, L, dw, dx, dy, dL int32
	var dz int64
	ao = m.G0
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	N = e << 2
	if 32769 <= uint32(N) {
		goto m
	}
	aR = ao - (N+15)&-16
	m.G0 = aR
	b = aR
n:
	if 0 < e {
		goto o
	}
p:
	if 32769 <= uint32(N) {
		goto q
	}
f:
	m.G0 = ao
	return 0
m:
	aQ = Fn9485(m, N)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto g
	}
	if aQ != 0 {
		b = aQ
		goto n
	}
	m.G0 = ao
	return -1
g:
	return 0
o:
	aS = e & 3
	aT = 0
	if 4 <= uint32(e) {
		goto r
	}
	aq = aT
s:
	aX = aq << 2
	ar = aq
	as = l0 + aX
	at = aX + b
	aY = aS
t:
	au = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	aZ = 4
	a0 = aY - au
	if a0 != 0 {
		ar = ar + au
		as = as + aZ
		at = at + aZ
		aY = a0
		goto t
	}
u:
	d = 0
v:
	a1 = dA + d<<5
	g = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if g != 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if ay < 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	bk = dI + ay*28
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	c = dJ + ay*36
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k < 0 {
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+24)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= l {
		goto x
	}
	if bl&255 != 22 {
		goto b
	}
y:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n < 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+T<<2)))
	if T != bn {
		goto z
	}
	U = T
A:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+n<<2)))
	if bu != n {
		goto B
	}
	V = n
C:
	if V == U {
		goto b
	}
	by = 2
	bz = V << (uint(by) % 32)
	bA = b + bz
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = U << (uint(by) % 32)
	bD = b + bC
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = bB + bE
	if bE < bB {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF
	*(*int32)(unsafe.Add(a, uint32(l0+bz))) = U
b:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s < 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t < 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+s<<2)))
	if bS != s {
		goto E
	}
	Y = s
F:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+t<<2)))
	if bW != t {
		goto G
	}
	Z = t
H:
	if Y == Z {
		goto c
	}
	b0 = 2
	b1 = Z << (uint(b0) % 32)
	b2 = b + b1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = Y << (uint(b0) % 32)
	b5 = b + b4
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = b3 + b6
	if b6 < b3 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7
	*(*int32)(unsafe.Add(a, uint32(l0+b1))) = Y
c:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w < 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+24)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x < 0 {
		goto e
	}
	if b8 == 31 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+w<<2)))
	if b9 != w {
		goto J
	}
	aa = w
K:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+x<<2)))
	if cd != x {
		goto L
	}
	ab = x
M:
	if aa == ab {
		goto e
	}
	ch = 2
	ci = ab << (uint(ch) % 32)
	cj = b + ci
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = aa << (uint(ch) % 32)
	cm = b + cl
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = ck + cn
	if cn < ck {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = co
	*(*int32)(unsafe.Add(a, uint32(l0+ci))) = aa
e:
	switch b8 - 22 {
	case 0:
		goto O
	default:
	case 9:
		goto h
	}
a:
	dr = d + 1
	if dr != e {
		d = dr
		goto v
	}
	h = 0
P:
	ds = l0 + h<<2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if h != dt {
		goto Q
	}
	dx = h
R:
	*(*int32)(unsafe.Add(a, uint32(ds))) = dx
	dy = h + 1
	if dy != e {
		h = dy
		goto P
	}
	goto p
r:
	f = aT
	O = 0
S:
	P = l0 + O
	*(*int32)(unsafe.Add(a, uint32(P))) = f
	aU = O + b
	dz = 4294967297
	*(*int64)(unsafe.Add(a, uint32(aU))) = dz
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(P+aV))) = f + 1
	aW = 8
	*(*int32)(unsafe.Add(a, uint32(P+aW))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(P+12))) = f + 3
	*(*int64)(unsafe.Add(a, uint32(aU+aW))) = dz
	ap = f + aV
	if ap != e&2147483644 {
		f = ap
		O = O + 16
		goto S
	}
	if aS == 0 {
		goto u
	}
	aq = ap
	goto s
T:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+64))
	al = *(*int32)(unsafe.Add(a, uint32(dK)))
	db = *(*int32)(unsafe.Add(a, uint32(l0+d<<2)))
	if d != db {
		goto U
	}
	am = d
V:
	df = *(*int32)(unsafe.Add(a, uint32(l0+al<<2)))
	if df != al {
		goto W
	}
	an = al
X:
	if an == am {
		goto a
	}
	dj = 2
	dk = an << (uint(dj) % 32)
	dl = b + dk
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = am << (uint(dj) % 32)
	do = b + dn
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = dm + dp
	if dp < dm {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = dq
	*(*int32)(unsafe.Add(a, uint32(l0+dk))) = am
	goto a
w:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 <= dC {
		goto T
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dE = *(*int32)(unsafe.Add(a, uint32(a2+dD*56)+20))
	if dE == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+64))
	av = 0
Z:
	Q = *(*int32)(unsafe.Add(a, uint32(dF+av<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+d<<2)))
	if d != a3 {
		goto aa
	}
	R = d
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+Q<<2)))
	if a7 != Q {
		goto ac
	}
	S = Q
ad:
	if S == R {
		goto i
	}
	bb = 2
	bc = S << (uint(bb) % 32)
	bd = b + bc
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = R << (uint(bb) % 32)
	bg = b + bf
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = be + bh
	if bh < be {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	*(*int32)(unsafe.Add(a, uint32(l0+bc))) = R
i:
	bj = av + 1
	dG = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(a2+dG*56)+20))
	if uint32(bj) < uint32(dH) {
		av = bj
		goto Z
	}
	goto a
aa:
	a4 = d
	a5 = a3
af:
	aw = 2
	i = *(*int32)(unsafe.Add(a, uint32(l0+a5<<(uint(aw)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+a4<<(uint(aw)%32)))) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+i<<(uint(aw)%32))))
	if i != a6 {
		a4 = i
		a5 = a6
		goto af
	}
	R = i
	goto ab
ac:
	a8 = Q
	a9 = a7
ag:
	ax = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0+a9<<(uint(ax)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+a8<<(uint(ax)%32)))) = j
	ba = *(*int32)(unsafe.Add(a, uint32(l0+j<<(uint(ax)%32))))
	if j != ba {
		a8 = j
		a9 = ba
		goto ag
	}
	S = j
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bi
	*(*int32)(unsafe.Add(a, uint32(l0+bf))) = S
	goto i
j:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+l<<2)))
	if bG != l {
		goto ah
	}
	X = l
ai:
	if W == X {
		goto b
	}
	bK = 2
	bL = X << (uint(bK) % 32)
	bM = b + bL
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = W << (uint(bK) % 32)
	bP = b + bO
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = bN + bQ
	if bQ < bN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR
	*(*int32)(unsafe.Add(a, uint32(l0+bL))) = W
	goto b
z:
	br = T
	bs = bn
ak:
	aA = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0+bs<<(uint(aA)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+br<<(uint(aA)%32)))) = p
	bt = *(*int32)(unsafe.Add(a, uint32(l0+p<<(uint(aA)%32))))
	if p != bt {
		br = p
		bs = bt
		goto ak
	}
	U = p
	goto A
al:
	bo = k
	bp = bm
am:
	az = 2
	o = *(*int32)(unsafe.Add(a, uint32(l0+bp<<(uint(az)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+bo<<(uint(az)%32)))) = o
	bq = *(*int32)(unsafe.Add(a, uint32(l0+o<<(uint(az)%32))))
	if o != bq {
		bo = o
		bp = bq
		goto am
	}
	W = o
	goto j
x:
	if bl&255 == 22 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	if k != bm {
		goto al
	}
	W = k
	goto j
B:
	bv = n
	bw = bu
an:
	aB = 2
	q = *(*int32)(unsafe.Add(a, uint32(l0+bw<<(uint(aB)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+bv<<(uint(aB)%32)))) = q
	bx = *(*int32)(unsafe.Add(a, uint32(l0+q<<(uint(aB)%32))))
	if q != bx {
		bv = q
		bw = bx
		goto an
	}
	V = q
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(bA))) = bF
	*(*int32)(unsafe.Add(a, uint32(l0+bC))) = V
	goto b
ah:
	bH = l
	bI = bG
ao:
	aC = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0+bI<<(uint(aC)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+bH<<(uint(aC)%32)))) = r
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+r<<(uint(aC)%32))))
	if r != bJ {
		bH = r
		bI = bJ
		goto ao
	}
	X = r
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bR
	*(*int32)(unsafe.Add(a, uint32(l0+bO))) = X
	goto b
E:
	bT = s
	bU = bS
ap:
	aD = 2
	u = *(*int32)(unsafe.Add(a, uint32(l0+bU<<(uint(aD)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+bT<<(uint(aD)%32)))) = u
	bV = *(*int32)(unsafe.Add(a, uint32(l0+u<<(uint(aD)%32))))
	if u != bV {
		bT = u
		bU = bV
		goto ap
	}
	Y = u
	goto F
G:
	bX = t
	bY = bW
aq:
	aE = 2
	v = *(*int32)(unsafe.Add(a, uint32(l0+bY<<(uint(aE)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+bX<<(uint(aE)%32)))) = v
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+v<<(uint(aE)%32))))
	if v != bZ {
		bX = v
		bY = bZ
		goto aq
	}
	Z = v
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b2))) = b7
	*(*int32)(unsafe.Add(a, uint32(l0+b4))) = Z
	goto c
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+A<<2)))
	if cZ != A {
		goto ar
	}
	ak = A
as:
	if ak == aj {
		goto a
	}
	c3 = 2
	c4 = ak << (uint(c3) % 32)
	c5 = b + c4
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = aj << (uint(c3) % 32)
	c8 = b + c7
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = c6 + c9
	if c9 < c6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = da
	*(*int32)(unsafe.Add(a, uint32(l0+c4))) = aj
	goto a
d:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F < 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+ag<<2)))
	if ag != cJ {
		goto au
	}
	ah = ag
av:
	cN = *(*int32)(unsafe.Add(a, uint32(l0+F<<2)))
	if cN != F {
		goto aw
	}
	ai = F
ax:
	if ai == ah {
		goto a
	}
	cR = 2
	cS = ai << (uint(cR) % 32)
	cT = b + cS
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = ah << (uint(cR) % 32)
	cW = b + cV
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = cU + cX
	if cX < cU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY
	*(*int32)(unsafe.Add(a, uint32(l0+cS))) = ah
	goto a
l:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+B<<2)))
	if cx != B {
		goto az
	}
	af = B
aA:
	if af == ae {
		goto d
	}
	cB = 2
	cC = af << (uint(cB) % 32)
	cD = b + cC
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = ae << (uint(cB) % 32)
	cG = b + cF
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = cE + cH
	if cH < cE {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI
	*(*int32)(unsafe.Add(a, uint32(l0+cC))) = ae
	goto d
aC:
	cu = ad
	cv = cq
aD:
	aI = 2
	D = *(*int32)(unsafe.Add(a, uint32(l0+cv<<(uint(aI)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+cu<<(uint(aI)%32)))) = D
	cw = *(*int32)(unsafe.Add(a, uint32(l0+D<<(uint(aI)%32))))
	if D != cw {
		cu = D
		cv = cw
		goto aD
	}
	ae = D
	goto l
aE:
	cr = ac
	cs = cp
aF:
	aH = 2
	C = *(*int32)(unsafe.Add(a, uint32(l0+cs<<(uint(aH)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+cr<<(uint(aH)%32)))) = C
	ct = *(*int32)(unsafe.Add(a, uint32(l0+C<<(uint(aH)%32))))
	if C != ct {
		cr = C
		cs = ct
		goto aF
	}
	aj = C
	goto k
O:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B < 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(l0+ad<<2)))
	if ad != cq {
		goto aC
	}
	ae = ad
	goto l
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A < 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(l0+ac<<2)))
	if ac != cp {
		goto aE
	}
	aj = ac
	goto k
J:
	ca = w
	cb = b9
aG:
	aF = 2
	y = *(*int32)(unsafe.Add(a, uint32(l0+cb<<(uint(aF)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+ca<<(uint(aF)%32)))) = y
	cc = *(*int32)(unsafe.Add(a, uint32(l0+y<<(uint(aF)%32))))
	if y != cc {
		ca = y
		cb = cc
		goto aG
	}
	aa = y
	goto K
L:
	ce = x
	cf = cd
aH:
	aG = 2
	z = *(*int32)(unsafe.Add(a, uint32(l0+cf<<(uint(aG)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+ce<<(uint(aG)%32)))) = z
	cg = *(*int32)(unsafe.Add(a, uint32(l0+z<<(uint(aG)%32))))
	if z != cg {
		ce = z
		cf = cg
		goto aH
	}
	ab = z
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(cj))) = co
	*(*int32)(unsafe.Add(a, uint32(l0+cl))) = ab
	goto e
az:
	cy = B
	cz = cx
aI:
	aJ = 2
	E = *(*int32)(unsafe.Add(a, uint32(l0+cz<<(uint(aJ)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+cy<<(uint(aJ)%32)))) = E
	cA = *(*int32)(unsafe.Add(a, uint32(l0+E<<(uint(aJ)%32))))
	if E != cA {
		cy = E
		cz = cA
		goto aI
	}
	af = E
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(cD))) = cI
	*(*int32)(unsafe.Add(a, uint32(l0+cF))) = af
	goto d
au:
	cK = ag
	cL = cJ
aJ:
	aK = 2
	G = *(*int32)(unsafe.Add(a, uint32(l0+cL<<(uint(aK)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+cK<<(uint(aK)%32)))) = G
	cM = *(*int32)(unsafe.Add(a, uint32(l0+G<<(uint(aK)%32))))
	if G != cM {
		cK = G
		cL = cM
		goto aJ
	}
	ah = G
	goto av
aw:
	cO = F
	cP = cN
aK:
	aL = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0+cP<<(uint(aL)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+cO<<(uint(aL)%32)))) = H
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+H<<(uint(aL)%32))))
	if H != cQ {
		cO = H
		cP = cQ
		goto aK
	}
	ai = H
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(cT))) = cY
	*(*int32)(unsafe.Add(a, uint32(l0+cV))) = ai
	goto a
ar:
	c0 = A
	c1 = cZ
aL:
	aM = 2
	I = *(*int32)(unsafe.Add(a, uint32(l0+c1<<(uint(aM)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+c0<<(uint(aM)%32)))) = I
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+I<<(uint(aM)%32))))
	if I != c2 {
		c0 = I
		c1 = c2
		goto aL
	}
	ak = I
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c5))) = da
	*(*int32)(unsafe.Add(a, uint32(l0+c7))) = ak
	goto a
U:
	dc = d
	dd = db
aM:
	aN = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0+dd<<(uint(aN)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+dc<<(uint(aN)%32)))) = J
	de = *(*int32)(unsafe.Add(a, uint32(l0+J<<(uint(aN)%32))))
	if J != de {
		dc = J
		dd = de
		goto aM
	}
	am = J
	goto V
W:
	dg = al
	dh = df
aN:
	aO = 2
	K = *(*int32)(unsafe.Add(a, uint32(l0+dh<<(uint(aO)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+dg<<(uint(aO)%32)))) = K
	di = *(*int32)(unsafe.Add(a, uint32(l0+K<<(uint(aO)%32))))
	if K != di {
		dg = K
		dh = di
		goto aN
	}
	an = K
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(dl))) = dq
	*(*int32)(unsafe.Add(a, uint32(l0+dn))) = an
	goto a
Q:
	du = h
	dv = dt
aO:
	aP = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0+dv<<(uint(aP)%32))))
	*(*int32)(unsafe.Add(a, uint32(l0+du<<(uint(aP)%32)))) = L
	dw = *(*int32)(unsafe.Add(a, uint32(l0+L<<(uint(aP)%32))))
	if L != dw {
		du = L
		dv = dw
		goto aO
	}
	dx = L
	goto R
q:
	Fn9438(m, b)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto g
	}
	goto f
	goto f
}
func Fn10952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aF, cj, b, aG, F, Q, R, aH, S, i, d, T, k, U, ck, aI int32
	var aJ, cl, cm, aK, V, v, cn, aL, co, cp, w, W, aM, aN, cq, q int32
	var aO, cr, X, Y, cs, Z, G, aa, ab, ct, ac, ad, ae, aP, aQ, aR int32
	var af, aS, ag, aT, cu, aU, ah, ai, aV, aj, aW, cv, aX, cw, cx, aY int32
	var aZ, a0, cy, cz, cA, cB, l, a1, cC, a2, c, a3, ak, a4, cD, cE int32
	var x, a5, cF, a6, cG, cH, cI, al, cJ, a7, cK, a8, cL, cM, cN, cO int32
	var a9, cP, cQ, cR, am, cS, ba, cT, bb, cU, cV, cW, an, cX, bc, y int32
	var j, bd, cY, ao, be, cZ, bf, c0, c1, c2, bg, c3, c4, c5, r, c6 int32
	var c7, bh, c8, c9, bi, da, z, db, dc, bj, bk, bl, dd, ap, bm, de int32
	var H, df, I, bn, bo, dg, J, bp, bq, br, dh, bs, bt, di, dj, dk int32
	var bu, f, dl, h, dm, dn, do, aq, dp, bv, dq, bw, dr, ds, dt, du int32
	var bx, dv, dw, dx, s, by, dy, dz, dA, dB, dC, A, bz, dD, t, dE int32
	var dF, bA, dG, dH, bB, bC, dI, dJ, dK, e, ar, K, dL, as, at, u int32
	var bD, au, bE, av, bF, aw, bG, bH, bI, ax, dM, bJ, ay, bK, bL, L int32
	var dN, n, N, dO, bM, dP, bN, dQ, dR, dS, o, dT, bO, dU, O, bP int32
	var dV, B, bQ, dW, bR, dX, dY, bS, bT, dZ, bU, bV, d0, d1, C, d2 int32
	var d3, d4, bW, bX, d5, bY, d6, d7, d8, bZ, d9, ea, az, eb, b0, ec int32
	var ed, b1, ee, aA, ef, eg, p, eh, b2, ei, aB, D, b3, ej, b4, ek int32
	var el, b5, b6, em, b7, b8, en, eo, E, ep, eq, er, b9, ca, es, aC int32
	var aD, et, eu, cb, ev, ew, ex, ey, ez, eA, eB, cc, cd, eC, ce, cf int32
	var eD, eE, eF, cg, g, eG, eH, eI, aE, eJ, ch, eK, ci, eL, eM, eN int32
	var P int32
	var eO, eP, eQ, eR, eS, eT, eU int64
	_ = dv
	aF = 0
	cj = m.G0
	b = cj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if F&6 != 0 {
		goto q
	}
	switch F - 1 {
	case 0:
		goto A
	default:
		Q = aF
	case 7:
		goto q
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+28))
	S = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	i = l0 + 4
	d = Q
B:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T != 7 {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ck = *(*int32)(unsafe.Add(a, _consts[130]))
	aI = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(U) < uint32((ck-aI)>>4) {
		goto D
	}
	aJ = Fn10111(m, R, aH, U)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	aK = cm
	V = aJ
E:
	if aK&12 == 0 {
		l = k
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(cn) < 2 {
		l = k
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aL == 0 {
		l = k
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	w = cp
	W = S
	aM = aL
	aN = aF
F:
	if co&4 != 0 {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	q = cq
	aO = w + 24
H:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if cr != 0 {
		goto I
	}
	aY = W
J:
	aZ = aM - 1
	if aZ != 0 {
		w = aO
		W = aY
		aM = aZ
		aN = q
		goto F
	}
	l = k
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if a1 == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a2 = 0
	c = cC
	a3 = a2
	ak = a2
	a4 = a1
K:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if cD&4 != 0 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = cE
	a5 = c + 24
M:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cF != 0 {
		goto N
	}
	bn = ak
O:
	bo = a4 - 1
	if bo != 0 {
		c = a5
		a3 = x
		ak = bn
		a4 = bo
		goto K
	}
d:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if eH&6 == 0 {
		goto h
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = l0 + eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+9)))
	if eJ == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	eK = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = eK - 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	if ci != 0 {
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aE)))
	Fn11795(m, eL)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
h:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = eN + 28
i:
	m.G0 = b + 112
	return P
q:
	Q = l0 + aG
	goto r
A:
	Q = aG
	goto r
P:
	if F != 8 {
		goto s
	}
	if T != 0 {
		goto s
	}
	Fn10091(m, l0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
s:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cc == 10 {
		goto Q
	}
	ce = d
	cf = cc
R:
	switch cf&255 - 2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8, 9, 13, 15:
		goto aa
	case 10:
		goto ab
	case 11:
		goto ac
	case 12:
		goto ad
	case 14:
		goto ae
	case 16:
		goto af
	case 17:
		goto ag
	default:
		cg = 8710061
	}
ah:
	g = cg
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn11871(m, 8681204, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto d
ai:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	d = eA + 8
	goto B
aj:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	if J != 0 {
		goto ak
	}
al:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bq == 10 {
		goto am
	}
	bs = d
	bt = bq
an:
	switch bt&255 - 2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 7:
		goto av
	case 8, 9, 13, 15:
		goto aw
	case 10:
		goto ax
	case 11:
		goto ay
	case 12:
		goto az
	case 14:
		goto aA
	case 16:
		goto aB
	case 17:
		goto aC
	default:
		bu = 8710061
	}
aD:
	f = bu
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn11871(m, 8681204, b+16)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto d
C:
	switch T - 8 {
	case 0:
		goto aj
	default:
		goto P
	case 2:
		goto ai
	}
D:
	*(*int32)(unsafe.Add(a, _consts[131])) = aI + U<<4
	aK = F
	V = R
	goto E
a:
	return 0
aE:
	a0 = Fn11278(m, v)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cz&64 != 0 {
		l = a0
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cA - 1
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	l = cB
	goto g
G:
	q = aN
	aO = w + 16
	goto H
I:
	if q != 0 {
		goto aF
	}
	ai = W
aG:
	aV = ai - 1
	aj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if uint32(aW) <= uint32(aV) {
		goto aH
	}
	aX = aV
aI:
	cw = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+aX*20)+11)))
	if cx&6 != 0 {
		goto aE
	}
aJ:
	aY = ai + 1
	goto J
aF:
	X = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if Y != 0 {
		goto aK
	}
aL:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	if cu&64 != 0 {
		goto aM
	}
	aU = -1
aN:
	ah = aU
t:
	ai = ah + 1
	goto aG
aK:
	cs = *(*int32)(unsafe.Add(a, uint32(X)+28))
	Z = cs
	G = 0
aO:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if q == aa {
		ah = G
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab == ct {
		goto aP
	}
aQ:
	aT = G + 1
	if Y != aT {
		Z = Z + 20
		G = aT
		goto aO
	}
	goto aL
aP:
	ac = 0
	if ab == ac {
		ag = ac
		goto u
	}
	ad = q + 16
	ae = aa + 16
	aP = ab
aR:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aQ == aR {
		goto aS
	}
	ag = aQ - aR
u:
	if ag == 0 {
		ah = G
		goto t
	}
	goto aQ
aS:
	af = 1
	aS = aP - af
	if aS != 0 {
		ad = ad + af
		ae = ae + af
		aP = aS
		goto aR
	}
	ag = ac
	goto u
aM:
	aU = Y
	goto aN
aH:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+5)))
	if cv&64 == 0 {
		goto aJ
	}
	aX = aW
	goto aI
L:
	x = a3
	a5 = c + 16
	goto M
N:
	if x != 0 {
		goto aT
	}
	if ak&1 != 0 {
		goto aU
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	cX = *(*int32)(unsafe.Add(a, uint32(an)+28))
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = cX + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = bc
	j = an + bc<<4 + 32
aV:
	bd = y - 1
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if uint32(be) <= uint32(bd) {
		goto aW
	}
	bf = bd
aX:
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+bf*20)+11)))
	if c1&6 == 0 {
		goto v
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c2 == 10 {
		goto aY
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if c5&12 != 0 {
		goto aZ
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if c9 != 0 {
		goto a0
	}
a1:
	z = Fn9460(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = 111669149697
	eP = *(*int64)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dc
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	I = y
j:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	bn = base.B2i32(x != 0)
	goto O
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a6 = Fn10116(m, i, x, b+108, b+88)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if a6 != 0 {
		cO = *(*int32)(unsafe.Add(a, uint32(b)+108))
		y = cO
		j = a6
		goto aV
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cH&6 == 0 {
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = l0 + cI
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+9)))
	if cJ == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	cK = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cK - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a8 != 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn11795(m, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
k:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = cN
	goto i
aU:
	a9 = 0
	Fn11869(m, a9, 8760823, a9)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cQ&6 == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = l0 + cR
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(am)+9)))
	if cS == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	cT = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cT - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb != 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(am)))
	Fn11795(m, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
l:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = cW
	goto i
v:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj&65280 == 0 {
		H = c
		goto w
	}
	if bj&255 == 10 {
		goto a2
	}
	ap = c
a3:
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	de = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = de + 1
	H = ap
w:
	eQ = *(*int64)(unsafe.Add(a, uint32(H)))
	df = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = df
	*(*int64)(unsafe.Add(a, uint32(j))) = eQ
	I = y
	goto j
aW:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+5)))
	if cZ&64 == 0 {
		goto v
	}
	bf = be
	goto aX
aY:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = c3 + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	I = y
	goto j
aZ:
	r = Fn9460(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 111669149698
	eO = *(*int64)(unsafe.Add(a, uint32(c)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eO
	bh = 778
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = c8
	goto j
a0:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = da + 1
	goto a1
a2:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = bk + 8
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+17)))
	if dd == 0 {
		H = bl
		goto w
	}
	ap = bl
	goto a3
a4:
	h = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, J, d, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if h == 0 {
		goto a5
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+64))
	by = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if by != 0 {
		goto a6
	}
a7:
	dz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dA = m.T0[dz].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, _consts[11]))
	if dC != 0 {
		goto e
	}
	A = S
	bz = 0
a8:
	dD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = m.T0[dD].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, _consts[11]))
	if dF != 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bA == 0 {
		goto m
	}
	m.T0[bA].(func(*base.Module, int32, int32))(m, h, b+88)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, _consts[11]))
	if dH != 0 {
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bB == 4 {
		goto m
	}
	if bB != 6 {
		goto a9
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < ar {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar <= 47 {
		goto ba
	}
bb:
	as = e + 16
	at = b + 84
	u = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	au = base.B2i32(bD == 45)
	bE = as + au
	av = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	if base.B2i32(av == 48)&base.B2i32(2 <= uint32(K)) != 0 {
		n = u
		goto f
	}
	bF = K - au
	if 10 < bF {
		n = u
		goto f
	}
	if base.B2i32(bF == 10)&base.B2i32(51 <= av) != 0 {
		n = u
		goto f
	}
	aw = av - 48
	*(*int32)(unsafe.Add(a, uint32(at))) = aw
	if bD == 45 {
		goto bc
	}
	bG = 1
bd:
	if K != bG {
		goto be
	}
	L = aw
bf:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if dN == 45 {
		goto bg
	}
	if L < 0 {
		n = u
		goto f
	}
bh:
	n = 1
f:
	if n != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	N = Fn10116(m, i, e, b+108, b+88)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if N == 0 {
		goto bi
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if dR == 10 {
		goto bj
	}
	o = t
bk:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if dT != 0 {
		goto bl
	}
bm:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bP = O - 1
	dV = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if uint32(bQ) <= uint32(bP) {
		goto bn
	}
	bR = bP
bo:
	dX = *(*int32)(unsafe.Add(a, uint32(B)+28))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX+bR*20)+11)))
	if dY&2 == 0 {
		goto x
	}
	bS = 9355702
	bT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bT != 0 {
		goto bp
	}
	bU = bS
	bV = bS
bq:
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	Fn11863(m, 2, 8940282, b - -64)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	C = Fn9460(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 111669149697
	eR = *(*int64)(unsafe.Add(a, uint32(o)))
	d3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d3
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(N))) = C
	bW = 778
br:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bX&64 != 0 {
		goto o
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto o
	}
	if bX&128 == 0 {
		goto bs
	}
	Fn27978(m, e)
	a = m.M
	aC = O
	aD = 1
y:
	et = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.T0[et].(func(*base.Module, int32))(m, h)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cb = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	ev = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ew = m.T0[ev].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew != 0 {
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, _consts[11]))
	if ey == 0 {
		A = cb
		bz = aD
		goto a8
	}
e:
	Fn11459(m, h)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto d
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(J)+256))
	if bp != 0 {
		goto a4
	}
	goto al
aB:
	bu = 8704188
	goto aD
ap:
	f = 8779819
	goto c
ao:
	f = 8799752
	goto c
aw:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	f = 8493834
	goto c
aA:
	f = 8894789
	goto c
az:
	f = 8890053
	goto c
at:
	f = 8414624
	goto c
ay:
	f = 8837936
	goto c
ax:
	f = 8838188
	goto c
av:
	f = 8868385
	goto c
as:
	f = 8757634
	goto c
ar:
	f = 8493975
	goto c
aq:
	f = 8459706
	goto c
au:
	di = *(*int32)(unsafe.Add(a, uint32(bs)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	f = dk + 16
	goto c
am:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(br)+16)))
	bs = br + 8
	bt = dh
	goto an
a5:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dn&6 == 0 {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = l0 + do
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if dp == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	dq = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = dq - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aq)))
	Fn11795(m, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
p:
	dt = *(*int32)(unsafe.Add(a, _consts[11]))
	if dt == 0 {
		goto bt
	}
bu:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = dx
	goto i
bt:
	du = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = du
	bx = 0
	dv = Fn10001(m, bx, bx, 8586347, b+32)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto bu
a6:
	m.T0[by].(func(*base.Module, int32))(m, h)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto a7
m:
	if bz&1 != 0 {
		goto bv
	}
	az = A - 1
	eb = *(*int32)(unsafe.Add(a, _consts[130]))
	b0 = *(*int32)(unsafe.Add(a, _consts[131]))
	if 17 <= uint32(eb-b0) {
		goto bw
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = Fn10111(m, ed, az, 1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	aA = b1
bx:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ef == 10 {
		goto by
	}
	p = t
bz:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if eh != 0 {
		goto bA
	}
bB:
	aB = aA + A<<4
	D = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if uint32(b3) <= uint32(az) {
		goto bC
	}
	b4 = az
bD:
	ek = *(*int32)(unsafe.Add(a, uint32(D)+28))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+b4*20)+11)))
	if el&2 == 0 {
		goto z
	}
	b5 = 9355702
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if b6 != 0 {
		goto bE
	}
	b7 = b5
	b8 = b5
bF:
	en = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	Fn11863(m, 2, 8940282, b+48)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	E = Fn9460(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 111669149697
	eT = *(*int64)(unsafe.Add(a, uint32(p)))
	eq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = eq
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(aB+32))) = E
	b9 = 778
bG:
	*(*int32)(unsafe.Add(a, uint32(aB+40))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	es = *(*int32)(unsafe.Add(a, uint32(ca)+28))
	*(*int32)(unsafe.Add(a, uint32(ca)+28)) = es + 1
	aC = A
	aD = 0
	goto y
a9:
	bC = 0
	Fn11869(m, bC, 8760765, bC)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn11796(m, b+88)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn11459(m, h)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto d
ba:
	if ar != 45 {
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((dL-58)&255) < 246 {
		goto n
	}
	goto bb
bc:
	bG = 2
	goto bd
be:
	bH = au ^ -1 + K
	bI = aw
	ax = bE + 1
bH:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bJ = (dM - 48) & 255
	if 9 < uint32(bJ) {
		n = u
		goto f
	}
	ay = bI*10 + bJ
	*(*int32)(unsafe.Add(a, uint32(at))) = ay
	bK = 1
	bL = bH - bK
	if bL != 0 {
		bH = bL
		bI = ay
		ax = ax + bK
		goto bH
	}
	L = ay
	goto bf
bg:
	if L-1 < 0 {
		n = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0 - L
	goto bh
o:
	aC = O
	aD = 1
	goto y
bs:
	Fn9438(m, e)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto o
bI:
	Fn9438(m, e)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	Fn11459(m, h)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto d
bi:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bM&64 != 0 {
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	bN = dP - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto e
	}
	if bM&128 == 0 {
		goto bI
	}
	Fn27978(m, e)
	a = m.M
	Fn11459(m, h)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto d
bj:
	dS = *(*int32)(unsafe.Add(a, uint32(t)))
	o = dS + 8
	goto bk
bl:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	dU = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dU + 1
	goto bm
x:
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(N))) = eS
	bW = d4
	goto br
bn:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if dW&64 == 0 {
		goto x
	}
	bR = bQ
	goto bo
bp:
	dZ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = 9158084
	bV = dZ + 16
	goto bq
bv:
	bZ = 0
	Fn11869(m, bZ, 8760823, bZ)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn11459(m, h)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto d
bw:
	*(*int32)(unsafe.Add(a, _consts[131])) = b0 + 16
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = ec
	goto bx
by:
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	p = eg + 8
	goto bz
bA:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	ei = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ei + 1
	goto bB
z:
	er = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(aB+32))) = eU
	b9 = er
	goto bG
bC:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	if ej&64 == 0 {
		goto z
	}
	b4 = b3
	goto bD
bE:
	em = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = em + 16
	b8 = 9158084
	goto bF
af:
	cg = 8704188
	goto ah
T:
	g = 8779819
	goto b
S:
	g = 8799752
	goto b
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	g = 8493834
	goto b
ae:
	g = 8894789
	goto b
ad:
	g = 8890053
	goto b
X:
	g = 8414624
	goto b
ac:
	g = 8837936
	goto b
ab:
	g = 8838188
	goto b
Z:
	g = 8868385
	goto b
W:
	g = 8757634
	goto b
V:
	g = 8493975
	goto b
U:
	g = 8459706
	goto b
Y:
	eD = *(*int32)(unsafe.Add(a, uint32(ce)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	g = eF + 16
	goto b
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+16)))
	ce = cd + 8
	cf = eC
	goto R
}
func Fn11554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, b, ao, ap, f, aq, ch, ci, cj, ck, a8, a9, cl, cm, ar, as int32
	var cn, ba, at, bb, T, U, co, bc, cp, cq, bd, au, be, av, V, cr int32
	var cs, bf, ct, w, x, bg, bh, aw, ax, ay, cu, bi, az, h, cv, W int32
	var bj, X, bk, aA, cw, cx, n, aB, cy, cz, aC, bl, bm, Y, bn, Z int32
	var aD, bo, j, aE, bp, bq, cA, cB, cC, cD, aF, br, o, y, bs, d int32
	var cE, bt, cF, cG, cH, cI, cJ, bu, cK, aa, aG, bv, bw, cL, cM, bx int32
	var aH, cN, cO, s, by, cP, cQ, cR, cS, aI, cT, cU, cV, bz, cW, aJ int32
	var bA, cX, aK, cY, cZ, c0, c1, c2, aL, c3, c4, bB, c5, aM, c6, c7 int32
	var bC, c8, aN, g, F, k, G, ab, c9, da, db, dc, aO, dd, de, df int32
	var H, I, dg, dh, di, aP, bD, dj, aQ, dk, dl, dm, dn, do, aR, dp int32
	var bE, bF, bG, bH, p, q, t, J, K, dq, dr, bI, ds, bJ, dt, bK int32
	var du, L, aS, dv, bL, aT, z, A, aU, B, bM, dw, bN, dx, aV, bO int32
	var dy, dz, aW, aX, dA, bP, aY, bQ, ac, ad, dB, bR, dC, dD, bS, aZ int32
	var bT, a0, N, dE, bU, dF, O, C, P, dG, dH, dI, dJ, dK, dL, ae int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, D, dX, dY, dZ, d0 int32
	var d1, bV, bW, d2, a1, d3, d4, d5, bX, d6, d7, d8, d9, ea, eb, ec int32
	var ed, Q, R, ee, bY, ef, af, eg, bZ, b0, eh, ei, ej, ek, b1, el int32
	var em, en, eo, ep, eq, er, es, ag, ah, et, eu, a2, b2, b3, ev, a3 int32
	var ew, ex, ey, b4, ez, r, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var b5, eK, S, l, ai, aj, ak, b6, b7, eL, a4, eM, eN, a5, eO, eP int32
	var eQ, b8, eR, a6, eS, E, eT, eU, eV, e, i, eW, b9, al, ca, eX int32
	var am, eY, eZ, cb, cc, cd, e0, a7, ce, e1, an, e2, cf, e3, e4, u int32
	var v, e5, e6, e7, c int32
	var e8, e9, fa, fb int64
	_, _, _ = cl, dy, eD
	cg = m.G0
	b = cg - 96
	m.G0 = b
	ao = l2 + 4
	ap = l2 + 8
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if l3 == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f != ch {
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = ci
	y = cj
R:
	if 15 < o {
		goto S
	}
	if o < 0 {
		z = y
		A = o
		goto e
	}
	if o == 0 {
		L = y
		goto f
	}
	d = y
u:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if bt == 0 {
		goto T
	}
	aa = 1
	aG = *(*int32)(unsafe.Add(a, _consts[135]))
	if aG == 0 {
		s = aa
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if bv == 0 {
		s = aa
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	if bw == 0 {
		s = aa
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	if cL != cM {
		s = aa
		goto c
	}
	bx = 0
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if aH == l0 {
		s = bx
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if cN&-1073741824 == 1073741824 {
		goto U
	}
V:
	s = 1
c:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s != 0 {
		goto W
	}
	if by&512 != 0 {
		goto X
	}
	if l3 == 0 {
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, _consts[135]))
	aI = *(*int32)(unsafe.Add(a, uint32(cS)))
	if aI == 0 {
		goto g
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+24)))
	if cT != 24 {
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+25)))
	if cU != 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cV | 4
g:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cW&33554431 != 0 {
		aN = bz
		goto v
	}
	aJ = bz
Y:
	bF = l0 + aJ
	bG = aJ
Z:
	bH = 0
	p = bF
	q = bH
	t = bG
	J = bH
	K = 1
h:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dq != 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bJ&1 == 0 {
		O = q
		C = t
		P = J
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dt) < 1073741824 {
		Q = q
		R = t
		goto j
	}
	if bJ&4 == 0 {
		Q = q
		R = t
		goto j
	}
ab:
	er = Fn11556(m, l0, l1, l2, l3, 0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	c = er
b:
	m.G0 = b + 96
	return c
k:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	b6 = *(*int32)(unsafe.Add(a, _consts[135]))
	if b6 == ak {
		a4 = ak
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if b7 == 0 {
		a4 = ak
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	a4 = int32(uint32(eL) >> 31)
w:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if eM == 0 {
		E = l
		goto x
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if eN == 10 {
		goto ac
	}
	a6 = l
ad:
	eS = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eS
	E = a6
x:
	eT = *(*int32)(unsafe.Add(a, uint32(S)))
	eU = *(*int32)(unsafe.Add(a, uint32(ai)))
	eV = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(E))) = eT
	e = E
ae:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == 0 {
		c = e
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = eW - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 == 0 {
		goto af
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e6&-1008 != 0 {
		c = e
		goto b
	}
	Fn11207(m, i)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	c = e
	goto b
y:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	et = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fa
	a2 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[135]))
	if b2 == a2 {
		a3 = a2
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if b3 == 0 {
		a3 = a2
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	a3 = int32(uint32(ev) >> 31)
z:
	ew = Fn10065(m, ah, b+48, a3)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = ey - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b4
	if b4 == 0 {
		goto ag
	}
	if ew == 0 {
		goto ah
	}
	b5 = b + 48
	eK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eK & -4
	S = b5
	l = ag
	ai = b5 | 4
	aj = b + 56
	goto k
A:
	Fn11591(m, l0)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	c = l2
	goto b
j:
	if 16 <= R {
		goto ai
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if b0&8192 != 0 {
		goto aj
	}
	if b0&32768 != 0 {
		goto B
	}
	ei = Fn11558(m, l0, l1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei != 0 {
		goto B
	}
	c = 25636040
	goto b
ak:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(ed) {
		goto ab
	}
	Q = O
	R = C
	goto j
al:
	if C != 0 {
		goto am
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11553(m, eb, l1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	c = 25636040
	goto b
C:
	Fn11207(m, l0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	c = l2
	goto b
i:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dG&-1073741824 != 1073741824 {
		goto m
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if dH&64 != 0 {
		goto an
	}
	ae = l0
ao:
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+19)))
	if dN&64 == 0 {
		goto m
	}
	dO = Fn11547(m, ae, l1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if dQ&2 == 0 {
		goto m
	}
	dR = Fn11554(m, ae, l1, l2, l3)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	c = dR
	goto b
e:
	aU = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == aU {
		O = z
		C = A
		P = aU
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 2 <= uint32(bM) {
		goto ap
	}
	aV = B
aq:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bO == 0 {
		goto ar
	}
	aW = bO
as:
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aX+(dA|aW)<<2)))
	if bP == -1 {
		goto at
	}
	aY = bP + aX
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if bQ == l1 {
		a0 = aY
		goto D
	}
	ac = aY
	ad = bQ
au:
	dB = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if dB != aW {
		goto n
	}
	if ad == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bR != dC {
		goto n
	}
	dD = Fn27942(m, ad+16, l1+16, bR)
	a = m.M
	if dD == 0 {
		a0 = ac
		goto D
	}
n:
	bS = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bS == -1 {
		goto av
	}
	aZ = bS + aX
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if bT != l1 {
		ac = aZ
		ad = bT
		goto au
	}
	a0 = aZ
D:
	N = a0
E:
	if N == 0 {
		O = z
		C = A
		P = aU
		goto i
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if dE == 0 {
		S = l2
		l = N
		ai = ao
		aj = ap
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	dF = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dF + 1
	S = l2
	l = N
	ai = ao
	aj = ap
	goto k
o:
	bL = -1
	aT = 0
	if l3 == aT {
		z = aT
		A = bL
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	z = aT
	A = bL
	goto e
f:
	aS = 0
	dv = *(*int32)(unsafe.Add(a, _consts[11]))
	if dv == aS {
		O = L
		C = aS
		P = aS
		goto i
	}
	c = 25636040
	goto b
F:
	bK = 0
	if aq != 0 {
		L = bK
		goto f
	}
	Fn11544(m, w, f, l1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	L = bK
	goto f
G:
	G = 0
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ab&7296 == G {
		goto aw
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if c9 != 0 {
		H = G
		I = ab
		goto p
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if da&1 != 0 {
		H = G
		I = ab
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+204))
	if dc == 0 {
		H = G
		I = ab
		goto p
	}
	aO = Fn11547(m, l0, l1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if de&2 == 0 {
		goto ax
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = aO
	I = df
p:
	if I&128 == 0 {
		goto q
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if dg == 0 {
		goto q
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if dh&2 != 0 {
		goto q
	}
	Fn10060(m, g)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	c = 25636040
	goto b
t:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if ck != 0 {
		goto ay
	}
az:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cr != 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cs == 0 {
		goto o
	}
	bf = 0
	if aq != 0 {
		L = bf
		goto f
	}
	Fn11541(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	L = bf
	goto f
aA:
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x&14 == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, _consts[152]))
	if bg == 0 {
		goto aB
	}
	h = bg
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if cv == h {
		goto r
	}
	if x&8 != 0 {
		goto aD
	}
aE:
	if x&4 != 0 {
		goto aF
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if h == 0 {
		goto aG
	}
	bl = 1
	if aC == h {
		aD = bl
		goto H
	}
	bm = aC
aH:
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if Y != 0 {
		goto aI
	}
aJ:
	if Y != 0 {
		aD = bl
		goto H
	}
	bn = h
aK:
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if aC != Z {
		goto aL
	}
aM:
	aD = base.B2i32(Z != 0)
H:
	bo = aD
aN:
	if bo == 0 {
		goto F
	}
r:
	j = w
	aE = x
I:
	if aE&16 != 0 {
		goto aO
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if cC != 0 {
		goto aP
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if cD&33554431 != 0 {
		goto aQ
	}
	aF = 0
aR:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 != 0 {
		goto aS
	}
aT:
	o = br
	y = aF
	goto R
ay:
	a8 = f + 88
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a9 == 0 {
		goto aU
	}
	ar = a9
aV:
	as = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(as+(cn|ar)<<2)))
	if ba == -1 {
		goto aW
	}
	at = ba + as
	bb = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if bb == l1 {
		av = at
		goto J
	}
	T = at
	U = bb
aX:
	co = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if co != ar {
		goto s
	}
	if U == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bc != cp {
		goto s
	}
	cq = Fn27942(m, U+16, l1+16, bc)
	a = m.M
	if cq == 0 {
		av = T
		goto J
	}
s:
	bd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bd == -1 {
		goto aY
	}
	au = bd + as
	be = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if be != l1 {
		T = au
		U = be
		goto aX
	}
	av = au
J:
	V = av
K:
	if V != 0 {
		goto aA
	}
	goto az
aU:
	cl = Fn11765(m, l1)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = cm
	goto aV
aW:
	V = 0
	goto K
aY:
	V = 0
	goto K
a:
	return 0
aB:
	bh = *(*int32)(unsafe.Add(a, _consts[135]))
	if bh != 0 {
		goto aZ
	}
a0:
	az = 0
L:
	h = az
	goto aC
aZ:
	aw = bh
a1:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ax != 0 {
		goto a2
	}
a3:
	bi = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if bi != 0 {
		aw = bi
		goto a1
	}
	goto a0
a2:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cu != 1 {
		az = ay
		goto L
	}
	if ay != 0 {
		az = ay
		goto L
	}
	goto a3
aD:
	W = 0
	if h == W {
		n = W
		goto l
	}
	if h == f {
		n = W
		goto l
	}
	bj = f
a4:
	X = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if X != 0 {
		goto a5
	}
a6:
	if X == 0 {
		n = W
		goto l
	}
	bk = Fn11323(m, h+88, l1)
	a = m.M
	if bk == 0 {
		goto M
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bk)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if cw&4 == 0 {
		goto M
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if cx == h {
		n = aA
		goto l
	}
M:
	n = 0
l:
	if n != 0 {
		goto a7
	}
a8:
	if x&1 != 0 {
		goto r
	}
	goto aE
a5:
	if h != X {
		bj = X
		goto a4
	}
	goto a6
a7:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if x&16 != 0 {
		j = n
		aE = aB
		goto I
	}
	if aB&16 == 0 {
		j = n
		aE = aB
		goto I
	}
	goto a8
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if cy != f {
		goto o
	}
	goto F
aG:
	bo = 0
	goto aN
aI:
	if h != Y {
		bm = Y
		goto aH
	}
	goto aJ
aL:
	if Z != 0 {
		bn = Z
		goto aK
	}
	goto aM
aO:
	bp = -1
	bq = 0
	if aq != 0 {
		z = bq
		A = bp
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	Fn11863(m, 8, 8968118, b+32)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	z = bq
	A = bp
	goto e
aP:
	if l3 == 0 {
		d = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	d = j
	goto u
aQ:
	aF = j
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto aT
S:
	bs = l0 + o
	if y != 0 {
		g = y
		F = o
		k = bs
		goto G
	}
	bF = bs
	bG = o
	goto Z
v:
	g = d
	F = aN
	k = l0 + aN
	goto G
W:
	if by&7168 == 0 {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, _consts[152]))
	if bA == 0 {
		goto a9
	}
	aK = bA
ba:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aK == cY {
		goto bb
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cZ&8 == 0 {
		goto bc
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+20))
	c2 = Fn11543(m, c1, aK)
	a = m.M
	aL = c2
O:
	if aL != 0 {
		goto N
	}
	Fn10064(m, d, 8405037)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c = 25636040
	goto b
T:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cF&2 != 0 {
		goto bd
	}
	if l3 != 0 {
		goto be
	}
bf:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cK&33554431 == 0 {
		aJ = bu
		goto Y
	}
	aN = bu
	goto v
bd:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	Fn11869(m, 0, 9031394, b)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	c = 25636040
	goto b
be:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cJ | 4
	goto bf
U:
	cO = Fn11489(m, aH)
	a = m.M
	if cO == l0 {
		s = bx
		goto c
	}
	goto V
X:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8632294
	Fn11869(m, 0, 9031446, b+16)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	c = 25636040
	goto b
N:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c4 + bB
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = 0
	Fn10032(m, bt, l0, c5, aM, bB, l2, aM, aM)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bC
	if bC == 0 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c8&-1008 == 0 {
		goto C
	}
	c = l2
	goto b
a9:
	cX = Fn10026(m)
	a = m.M
	aK = cX
	goto ba
bb:
	aL = 1
	goto O
bc:
	aL = 0
	goto O
aw:
	p = k
	q = g
	t = F
	J = G
	K = 0
	goto h
ax:
	p = k
	q = g
	t = F
	J = aO
	K = 0
	goto h
q:
	aP = 0
	if I&7168 == aP {
		p = k
		q = g
		t = F
		J = H
		K = aP
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, _consts[152]))
	if bD == 0 {
		goto bg
	}
	aQ = bD
bh:
	dk = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aQ == dk {
		goto bi
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if dl&8 == 0 {
		goto bj
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+20))
	do = Fn11543(m, dn, aQ)
	a = m.M
	aR = do
P:
	if aR != 0 {
		p = k
		q = g
		t = F
		J = H
		K = aP
		goto h
	}
	Fn10064(m, g, 8405037)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bE = 25636040
	if l3 == 0 {
		c = bE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	c = bE
	goto b
bg:
	dj = Fn10026(m)
	a = m.M
	aQ = dj
	goto bh
bi:
	aR = 1
	goto P
bj:
	aR = 0
	goto P
aa:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if dr != 0 {
		goto bk
	}
bl:
	if K != 0 {
		S = l2
		l = p
		ai = ao
		aj = ap
		goto k
	}
	ag = p
	ah = q
	goto y
bk:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ds + 1
	goto bl
ap:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dw&64 == 0 {
		goto bm
	}
bn:
	bN = Fn11278(m, B)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bN
	aV = bN
	goto aq
bm:
	*(*int32)(unsafe.Add(a, uint32(B))) = bM - 1
	goto bn
ar:
	dy = Fn11765(m, l1)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = dz
	goto as
at:
	N = 0
	goto E
av:
	N = 0
	goto E
m:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+204))
	if dU == 0 {
		goto ak
	}
	if P == 0 {
		goto bo
	}
	D = P
bp:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dX&2 != 0 {
		goto al
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dY + 1
	dZ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ | 2
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d0
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d1&64 != 0 {
		goto bq
	}
	bV = 262
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(bW)+204))
	a1 = 0
	Fn10032(m, d2, l0, bW, a1, 2, b - -64, a1, a1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d4 & -3
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX
	if bX == 0 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d6&-1008 == 0 {
		goto C
	}
	c = l2
	goto b
an:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dJ = Fn11325(m, 25636660, dI)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ae = dL
	goto ao
bo:
	dV = Fn11547(m, l0, l1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	D = dV
	goto bp
bq:
	bV = 6
	goto br
am:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d8) < 1073741824 {
		Q = O
		R = C
		goto j
	}
	d9 = Fn11556(m, l0, l1, l2, l3, 1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	c = d9
	goto b
ai:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if ee != 0 {
		goto bs
	}
bt:
	af = l0 + R
	if Q != 0 {
		ag = af
		ah = Q
		goto y
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = eg
	*(*int64)(unsafe.Add(a, uint32(af))) = e9
	c = af
	goto b
bs:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	ef = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ef + 1
	goto bt
aj:
	Fn11557(m, bZ, l1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	c = 25636040
	goto b
B:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if ek != 0 {
		goto bu
	}
bv:
	em = Fn11536(m, l0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn11284(m, em, l1, l2)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	c = eo
	goto b
bu:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	el = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = el + 1
	goto bv
ag:
	ez = m.G0
	r = ez - 16
	m.G0 = r
	eA = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eD = Fn9852(m, eC, r+12, r+8, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eB
	eF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eF
	Fn11869(m, 0, 8562957, r)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	m.G0 = r + 16
	Fn11591(m, l0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	c = 25636040
	goto b
ah:
	Fn11796(m, b+48)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	c = 25636040
	goto b
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	eO = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if eO != 0 {
		goto bw
	}
	b8 = a5 + 8
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+17)))
	if eR == 0 {
		E = b8
		goto x
	}
	a6 = b8
	goto ad
bw:
	eP = Fn10099(m, l, S, 2, a4, b+44)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	e = eP
	goto ae
af:
	al = *(*int32)(unsafe.Add(a, _consts[135]))
	if al == 0 {
		u = i
		v = e
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if ca == 0 {
		u = i
		v = e
		goto d
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if eX == 1 {
		u = i
		v = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		u = i
		v = e
		goto d
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(am)+24)))
	if eY != 24 {
		u = i
		v = e
		goto d
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+27)))
	if eZ == 0 {
		u = i
		v = e
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cb&65280 == 0 {
		an = e
		goto Q
	}
	if cb&255 == 10 {
		goto bx
	}
	a7 = e
by:
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = e1 + 1
	an = a7
Q:
	fb = *(*int64)(unsafe.Add(a, uint32(an)))
	e2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	cf = al + e2
	e3 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = e3
	*(*int64)(unsafe.Add(a, uint32(cf))) = fb
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = e4
	v = 0
d:
	Fn11795(m, u)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	c = v
	goto b
bx:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = cc + 8
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+17)))
	if e0 == 0 {
		an = cd
		goto Q
	}
	a7 = cd
	goto by
}
func Fn11556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, g, l, e, n, c, o, p, q, d, r, h, s, t, u int32
	var v, w, f, i, j, x int32
	k = m.G0
	b = k - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if g&65280 != 0 {
		goto c
	}
d:
	c = Fn11492(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	j = 25636040
f:
	Fn11796(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = b + 16
	return j
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	goto d
a:
	return 0
e:
	if l4 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+19)))
	if q&64 == 0 {
		goto b
	}
	d = Fn11547(m, c, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h&2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h | 2
	s = Fn11554(m, c, l1, b, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u & -3
	f = s
g:
	if f == b {
		goto h
	}
	i = f
i:
	j = i
	goto f
b:
	v = Fn11554(m, c, l1, b, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto g
h:
	i = l2
	goto i
}
func Fn12002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, l, g, n, h, b, u, i, v, o, d, w, f, p int32
	var q, r, c, x, s, y, z, A, t, B int32
	_, _ = z, B
	e = l1 & -24577
	j = l0 - 1
	switch j {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	if uint32(j) < 3 {
		goto f
	}
	n = 5
g:
	*(*int32)(unsafe.Add(a, _consts[17])) = n
	return -1
a:
	b = Fn12033(m, 8484008, 67108864, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	if 0 <= b {
		goto i
	}
	t = -1
j:
	return t
b:
	if g != 0 {
		h = g
		goto a
	}
	goto e
d:
	if e == 6 {
		h = 3
		goto a
	}
	if e == 5 {
		goto k
	}
	l = 0
l:
	g = l
	goto b
c:
	if e == 6 {
		h = 1
		goto a
	}
	if e == 5 {
		goto m
	}
	k = 0
n:
	g = k
	goto b
m:
	k = 2
	goto n
k:
	l = 4
	goto l
f:
	n = 66
	goto g
o:
	B = Fn27712(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = 48
	return -1
h:
	return 0
i:
	i = *(*int32)(unsafe.Add(a, _consts[214]))
	if b < i {
		goto p
	}
	if i != 0 {
		goto q
	}
	o = 64
r:
	d = o
s:
	if d <= b {
		d = d << 1
		goto s
	}
	w = *(*int32)(unsafe.Add(a, _consts[215]))
	f = Fn27980(m, w, d*12)
	a = m.M
	if f == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, _consts[214]))
	q = (d - p) * 12
	if q != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[214])) = d
	*(*int32)(unsafe.Add(a, _consts[215])) = f
	r = f
v:
	c = r + b*12
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
	s = m.Gophper.Sock_open(m, b, h)
	a = m.M
	if s != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	A = int32(uint32(l1)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(A)
	t = b
	goto j
p:
	v = *(*int32)(unsafe.Add(a, _consts[215]))
	r = v
	goto v
q:
	o = i
	goto r
t:
	base.MemoryFill(m, f+p*12, int32(0), q)
	goto u
w:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
	z = Fn27712(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[17])) = s
	return -1
}
func Fn12165(m *base.Module, l0 int32) {
	a := m.M
	var h, u, e, f, v, w, b, i, c, j, d, x, k, l, g, n int32
	var y, o, z, A, p, B, C, q, D, E, r, F, G, s, H, I int32
	var t, J, K, L, N int32
	if l0 != 0 {
		goto f
	}
g:
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		goto h
	}
	e = 0
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if l0 != v {
		goto b
	}
	Fn12415(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto c
	}
	if e != 0 {
		goto j
	}
	o = b
k:
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[z].(func(*base.Module, int32))(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if p != 0 {
		goto l
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if q != 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if r != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s != 0 {
		goto r
	}
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t != 0 {
		goto t
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(h)+80))
	e = u
	goto i
a:
	return
j:
	i = -1
	if b == 0 {
		g = i
		goto e
	}
	c = e
u:
	if c == 0 {
		g = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j != 0 {
		goto v
	}
w:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 0 {
		c = l
		goto u
	}
	g = 0
e:
	n = g
x:
	if n != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = y
	goto k
v:
	d = j
y:
	if uint32(b) < uint32(d+20) {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(uint32(x) < uint32(b)) {
		n = 1
		goto x
	}
z:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		d = k
		goto y
	}
	goto w
l:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[B].(func(*base.Module, int32))(m, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto m
n:
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[D].(func(*base.Module, int32))(m, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto o
p:
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[F].(func(*base.Module, int32))(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto q
r:
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[H].(func(*base.Module, int32))(m, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto s
t:
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[J].(func(*base.Module, int32))(m, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var at, cf, r, cg, aT, aU, aV, c, au, ch, A, ci, B, cj, C, ck int32
	var D, cl, E, cm, F, cn, G, co, H, cp, I, cq, aW, aX, d, aY int32
	var cr, J, cs, aZ, ct, ab, ac, ad, av, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, a0, a1, cI, cJ, cK, cL, cM, cN, cO int32
	var ae, e, f, k, cP, b, aw, ax, i, a2, cQ, o, cR, cS, K, a3 int32
	var L, a4, s, t, a5, a6, cT, ay, a7, az, a8, a9, cU, cV, cW, af int32
	var cX, aA, N, ag, cY, cZ, g, h, c0, aB, c1, c2, c3, c4, ba, bb int32
	var bc, aC, c5, c6, c7, c8, bd, c9, da, db, dc, be, dd, de, df, dg int32
	var bf, dh, di, dj, dk, bg, dl, dm, dn, do, bh, dp, dq, dr, ds, dt int32
	var bi, du, O, ah, p, P, ai, dv, bj, l, Q, aj, dw, bk, aD, aE int32
	var bl, bm, ak, dx, aF, u, al, dy, bn, v, R, w, bo, bp, dz, dA int32
	var bq, br, bs, bt, bu, bv, aG, dB, bw, bx, dC, S, by, bz, aH, T int32
	var dD, dE, bA, dF, dG, bB, dH, dI, bC, dJ, dK, aI, bD, am, bE, dL int32
	var dM, bF, bG, aJ, bH, dN, dO, bI, dP, dQ, dR, dS, dT, bJ, dU, U int32
	var an, q, V, ao, dV, bK, n, W, ap, dW, bL, aK, aL, bM, bN, aq int32
	var dX, aM, x, ar, dY, bO, y, X, z, bP, bQ, dZ, d0, bR, bS, bT int32
	var bU, bV, bW, aN, d1, bX, bY, d2, Y, bZ, b0, aO, Z, d3, d4, b1 int32
	var d5, d6, b2, d7, d8, b3, d9, ea, aP, b4, as, b5, eb, ec, b6, b7 int32
	var aQ, b8, ed, ee, aR, b9, ca, cb, cc, cd, ef, eg, aa, aS, ce, eh int32
	var ei, ej, ek, j int32
	at = 0
	cf = m.G0
	r = cf - 32
	m.G0 = r
	if l6 == at {
		j = at
		goto c
	}
	if l7 == 1 {
		goto I
	}
J:
	aT = 25695100
	if 23 < uint32(l5) {
		c = aT
		au = 0
		goto r
	}
	aU = 0
	if int32(1)<<(uint(l5)%32)&8388922 == aU {
		c = aT
		au = aU
		goto r
	}
	if l3 != 0 {
		goto K
	}
	aV = 25695100
L:
	c = aV
	au = l3
r:
	if l4 == 0 {
		goto M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if ch == 1 {
		d = l4
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if A == 0 {
		d = l4
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ci == 1 {
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if B == 0 {
		d = A
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cj == 1 {
		goto O
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C == 0 {
		d = B
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ck == 1 {
		goto P
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if D == 0 {
		d = C
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if cl == 1 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if E == 0 {
		d = D
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cm == 1 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if F == 0 {
		d = E
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cn == 1 {
		goto S
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G == 0 {
		d = F
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if co == 1 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H == 0 {
		d = G
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cp == 1 {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if I == 0 {
		d = H
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if cq == 1 {
		goto V
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aW != 0 {
		goto W
	}
	aX = I
X:
	d = aX
b:
	if l8 != 0 {
		J = l8
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aY == 0 {
		goto Y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	J = cr
s:
	if l9 != 0 {
		ab = d
		ac = J
		ad = l9
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cs == 1 {
		goto Z
	}
aa:
	ct = Fn12465(m, d, 0)
	a = m.M
	ab = d
	ac = J
	ad = ct
i:
	av = -1
	cu = Fn12206(m, c, au, ab, l5, l6, l7, ac, ad, l10, l11, l12, l13, l14, l15, l16)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		j = av
		goto c
	}
	if c != 25695100 {
		goto ab
	}
ac:
	if l0 != 0 {
		goto ad
	}
	cL = *(*int32)(unsafe.Add(a, _consts[216]))
	if cL != 0 {
		goto ae
	}
	ae = 0
	if l1 == ae {
		j = ae
		goto c
	}
	switch l1 - 8775 {
	case 0, 1, 2, 3:
		goto af
	default:
	}
	if l1 != 8779 {
		goto ag
	}
af:
	e = *(*int32)(unsafe.Add(a, _consts[217]))
	f = *(*int32)(unsafe.Add(a, _consts[218]))
	k = 0
	cP = m.G0
	b = cP - 496
	m.G0 = b
	if c == k {
		goto d
	}
	if e == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aw == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 23 < uint32(i) {
		o = 0
		goto t
	}
	a2 = 0
	if int32(1)<<(uint(i)%32)&8388922 == a2 {
		o = a2
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	o = cQ
t:
	if ax == 0 {
		K = k
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if cR != 1 {
		K = k
		goto j
	}
	if i == 17 {
		K = k
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	K = cS
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if t == 0 {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a5 != 0 {
		goto ah
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if a6 < 2 {
		goto ai
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)+48))
	ay = *(*int32)(unsafe.Add(a, uint32(cT+a6<<2-8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if a7 == 0 {
		N = ay
		ag = t
		goto v
	}
	az = ay
	a8 = t
	a9 = a7
aj:
	cU = *(*int32)(unsafe.Add(a, uint32(az)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a9
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9297266, b+304)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	g = az
	h = a8
e:
	if K != 0 {
		goto ak
	}
al:
	aB = i - 1
	if 29 < uint32(aB) {
		goto w
	}
	if int32(base.Ui32(int32(1048558845))>>(uint(aB)%32))&1 == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[219])))
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, c1, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
w:
	if uint32(a3) <= 3 {
		goto am
	}
an:
	if s != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8934241
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9313814, b+192)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
x:
	if o == 0 {
		goto f
	}
	if g == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if bd != 0 {
		goto ap
	}
	if aw != 81 {
		goto g
	}
aq:
	da = *(*int32)(unsafe.Add(a, uint32(g)+16))
	db = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(db) <= uint32(da) {
		goto g
	}
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9157057, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(dd) <= uint32(be) {
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9014735, b+176)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = dg + 1
	dh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(dh) <= uint32(bf) {
		goto h
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9014735, b+160)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bg = dk + 2
	dl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(dl) <= uint32(bg) {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dm
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9014735, b+144)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bh = do + 3
	dp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(dp) <= uint32(bh) {
		goto h
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dq
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9014735, b+128)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
h:
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9355080, 0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
g:
	dt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dt == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 80
	bi = b + 488
	du = m.G0
	O = du - 16
	m.G0 = O
	ah = *(*int32)(unsafe.Add(a, uint32(bi)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(p) <= uint32(P) {
		l = p
		goto y
	}
	ai = p
ar:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	switch dv - 10 {
	case 0, 3:
		goto as
	default:
		l = ai
	}
y:
	if ah <= 0 {
		goto z
	}
	if uint32(l) <= uint32(P) {
		goto z
	}
	Q = l
	aj = 0
at:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch dw - 10 {
	case 0, 3:
		goto au
	default:
	}
	bk = 1
	aD = aj + bk
	aE = Q - bk
	if base.B2i32(aD < ah)&base.B2i32(uint32(P) < uint32(aE)) != 0 {
		Q = aE
		aj = aD
		goto at
	}
	bm = l - aD
	ak = aE
av:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	switch dx - 10 {
	case 0, 3:
		goto aw
	default:
		aF = bm
		u = ak
	}
A:
	if uint32(p) <= uint32(u) {
		v = u
		goto l
	}
	al = u
ax:
	dy = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if -65 < dy {
		v = al
		goto l
	}
	bn = al + 1
	if bn != p {
		al = bn
		goto ax
	}
	v = u + (p - aF)
l:
	R = v
	w = 0
ay:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if int32(1)<<(uint(bo)%32)&9217 != 0 {
		goto az
	}
	bp = 0
aA:
	if bp != 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = dz - R
	dA = Fn12639(m, R, O+12)
	a = m.M
	if dA < 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	br = bq + w
	if ah < br {
		goto m
	}
	R = R + bq
	w = br
	goto ay
c:
	m.G0 = r + 32
	return j
I:
	cg = *(*int32)(unsafe.Add(a, _consts[220]))
	if cg == 0 {
		j = at
		goto c
	}
	goto J
K:
	aV = l3 + 384
	goto L
M:
	ab = 0
	ac = l8
	ad = l9
	goto i
N:
	d = A
	goto b
O:
	d = B
	goto b
P:
	d = C
	goto b
Q:
	d = D
	goto b
R:
	d = E
	goto b
S:
	d = F
	goto b
T:
	d = G
	goto b
U:
	d = H
	goto b
V:
	d = I
	goto b
W:
	aX = aW
	goto X
Y:
	J = 0
	goto s
Z:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if uint32((aZ-1)&65535) < 65534 {
		ab = d
		ac = J
		ad = aZ
		goto i
	}
	goto aa
a:
	return 0
ab:
	if c == 0 {
		j = av
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = a0
	if a0 != 0 {
		goto aB
	}
	a1 = 0
aC:
	cI = Fn12207(m, 25695100, cH, cG, cF, cE, cD, cC, cB, cA, cz, cy, cx, cw, a1, r+16)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI < 0 {
		j = av
		goto c
	}
	goto ac
aB:
	a1 = 8580213
	goto aC
ad:
	m.T0[l0].(func(*base.Module, int32, int32))(m, l2, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	j = 0
	goto c
ae:
	cM = *(*int32)(unsafe.Add(a, _consts[221]))
	cN = *(*int32)(unsafe.Add(a, _consts[216]))
	m.T0[cN].(func(*base.Module, int32, int32))(m, cM, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	j = 0
	goto c
ag:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = ej
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, l2, 8580213, r)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	j = ae
	goto c
d:
	m.G0 = b + 496
	j = ae
	goto c
v:
	if L == 0 {
		g = N
		h = ag
		goto e
	}
	if i != 1 {
		g = N
		h = ag
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(N)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cY
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9297306, b+288)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	g = N
	h = ag
	goto e
u:
	if a4 != 0 {
		goto aD
	}
	af = 0
	if L == af {
		aA = af
		goto n
	}
	if i&-4 == 16 {
		goto B
	}
	switch i - 1 {
	case 0, 3:
		goto B
	default:
		g = af
		h = k
		goto e
	}
ah:
	az = t
	a8 = k
	a9 = a5
	goto aj
ai:
	N = t
	ag = k
	goto v
n:
	g = aA
	h = k
	goto e
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a4
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9297266, b+272)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aA = 0
	goto n
B:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = L
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9297306, b+256)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aA = af
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = K
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9295791, b+240)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto al
am:
	c3 = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[222])))
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, c3, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto an
ao:
	if s == 0 {
		goto aE
	}
	ba = Fn27955(m, s)
	a = m.M
	bb = 0
	if bb < ba {
		goto aF
	}
	bc = bb
aG:
	aC = bc
aH:
	if aC <= 0 {
		goto C
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+aC-1))))
	if c5 == 10 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9313814, b+224)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto x
C:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = s
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 8580213, b+208)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto x
aE:
	aC = 0
	goto aH
aF:
	bc = ba
	goto aG
f:
	if i != 12 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aR == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 99 < b9 {
		goto d
	}
	if aR == 0 {
		goto aI
	}
	ca = Fn27955(m, aR)
	a = m.M
	cb = 0
	if cb < ca {
		goto aJ
	}
	cc = cb
aK:
	cd = cc
aL:
	if cd <= b9 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ef
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9313814, b+16)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aa <= 0 {
		goto aM
	}
	if aa == 0 {
		aS = aa
		goto D
	}
	base.MemoryFill(m, b+320, int32(32), aa)
	aS = aa
D:
	ce = b + 320
	eh = 94
	*(*uint16)(unsafe.Add(a, uint32(ce+aS))) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9313814, b)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto d
k:
	if h == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bI != 0 {
		goto aN
	}
	if L == 0 {
		goto o
	}
	if i&-4 == 16 {
		goto E
	}
	switch i - 1 {
	case 0, 3:
		goto E
	default:
	}
o:
	dT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dT == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 80
	bJ = b + 488
	dU = m.G0
	U = dU - 16
	m.G0 = U
	an = *(*int32)(unsafe.Add(a, uint32(bJ)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(q) <= uint32(V) {
		n = q
		goto F
	}
	ao = q
aO:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	switch dV - 10 {
	case 0, 3:
		goto aP
	default:
		n = ao
	}
F:
	if an <= 0 {
		goto G
	}
	if uint32(n) <= uint32(V) {
		goto G
	}
	W = n
	ap = 0
aQ:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch dW - 10 {
	case 0, 3:
		goto aR
	default:
	}
	bL = 1
	aK = ap + bL
	aL = W - bL
	if base.B2i32(aK < an)&base.B2i32(uint32(V) < uint32(aL)) != 0 {
		W = aL
		ap = aK
		goto aQ
	}
	bN = n - aK
	aq = aL
aS:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	switch dX - 10 {
	case 0, 3:
		goto aT
	default:
		aM = bN
		x = aq
	}
H:
	if uint32(q) <= uint32(x) {
		y = x
		goto p
	}
	ar = x
aU:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if -65 < dY {
		y = ar
		goto p
	}
	bO = ar + 1
	if bO != q {
		ar = bO
		goto aU
	}
	y = x + (q - aM)
p:
	X = y
	z = 0
aV:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if int32(1)<<(uint(bP)%32)&9217 != 0 {
		goto aW
	}
	bQ = 0
aX:
	if bQ != 0 {
		goto q
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dZ - X
	d0 = Fn12639(m, X, U+12)
	a = m.M
	if d0 < 0 {
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bS = bR + z
	if an < bS {
		goto q
	}
	X = X + bR
	z = bS
	goto aV
ap:
	if aw != 81 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if c9 == 0 {
		goto aq
	}
	goto g
aY:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aG != 0 {
		goto aZ
	}
a0:
	bw = 0
	bx = b + 320
	*(*uint8)(unsafe.Add(a, uint32(bx+aG))) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9313814, b+112)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if 0 < S {
		goto a1
	}
	aJ = bw
a2:
	bH = b + 320
	dN = 94
	*(*uint16)(unsafe.Add(a, uint32(bH+aJ))) = uint16(dN)
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9313814, b+96)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto k
a3:
	l = P
	goto y
as:
	bj = ai - 1
	if uint32(P) < uint32(bj) {
		ai = bj
		goto ar
	}
	goto a3
z:
	aF = l
	u = l
	goto A
au:
	bl = l - aj
	if aj == 0 {
		aF = bl
		u = Q
		goto A
	}
	bm = bl
	ak = Q
	goto av
aw:
	v = ak + 1
	goto l
a4:
	*(*int32)(unsafe.Add(a, uint32(bi))) = w
	*(*int32)(unsafe.Add(a, uint32(b+492))) = v
	bs = p - v
	bt = ah - 1
	if w < bt {
		goto a5
	}
	bu = bt
a6:
	if bs < w {
		goto a7
	}
	bv = bu
a8:
	*(*int32)(unsafe.Add(a, uint32(b+484))) = bv
	m.G0 = O + 16
	goto aY
m:
	goto a4
az:
	bp = base.B2i32(uint32(bo) <= 13)
	goto aA
a5:
	bu = w
	goto a6
a7:
	bv = bs
	goto a8
aZ:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+492))
	base.MemoryCopy(m, b+320, dB, aG)
	goto a0
a1:
	by = S & 3
	bz = 0
	if 4 <= uint32(S) {
		goto a9
	}
	bD = bz
ba:
	am = b + 320 + bD
	bE = by
bb:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if dL != 9 {
		goto bc
	}
bd:
	bF = 1
	bG = bE - bF
	if bG != 0 {
		am = am + bF
		bE = bG
		goto bb
	}
be:
	aJ = S
	goto a2
a9:
	aH = bz
bf:
	T = b + 320 + aH
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dD != 9 {
		goto bg
	}
bh:
	bA = T + 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dF != 9 {
		goto bi
	}
bj:
	bB = T + 2
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dH != 9 {
		goto bk
	}
bl:
	bC = T + 3
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dJ != 9 {
		goto bm
	}
bn:
	aI = aH + 4
	if S&2147483644 != aI {
		aH = aI
		goto bf
	}
	if by == 0 {
		goto be
	}
	bD = aI
	goto ba
bg:
	dE = 32
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dE)
	goto bh
bi:
	dG = 32
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(dG)
	goto bj
bk:
	dI = 32
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(dI)
	goto bl
bm:
	dK = 32
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(dK)
	goto bn
bc:
	dM = 32
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(dM)
	goto bd
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9349492, b+80)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto o
E:
	dR = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9349501, b - -64)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto o
bo:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aN != 0 {
		goto bp
	}
bq:
	bX = 0
	bY = b + 320
	*(*uint8)(unsafe.Add(a, uint32(bY+aN))) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9313814, b+48)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if 0 < Y {
		goto br
	}
	aQ = bX
bs:
	b8 = b + 320
	ed = 94
	*(*uint16)(unsafe.Add(a, uint32(b8+aQ))) = uint16(ed)
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, f, 9313814, b+32)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto f
bt:
	n = V
	goto F
aP:
	bK = ao - 1
	if uint32(V) < uint32(bK) {
		ao = bK
		goto aO
	}
	goto bt
G:
	aM = n
	x = n
	goto H
aR:
	bM = n - ap
	if ap == 0 {
		aM = bM
		x = W
		goto H
	}
	bN = bM
	aq = W
	goto aS
aT:
	y = aq + 1
	goto p
bu:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = z
	*(*int32)(unsafe.Add(a, uint32(b+492))) = y
	bT = q - y
	bU = an - 1
	if z < bU {
		goto bv
	}
	bV = bU
bw:
	if bT < z {
		goto bx
	}
	bW = bV
by:
	*(*int32)(unsafe.Add(a, uint32(b+484))) = bW
	m.G0 = U + 16
	goto bo
q:
	goto bu
aW:
	bQ = base.B2i32(uint32(bP) <= 13)
	goto aX
bv:
	bV = z
	goto bw
bx:
	bW = bT
	goto by
bp:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	base.MemoryCopy(m, b+320, d1, aN)
	goto bq
br:
	bZ = Y & 3
	b0 = 0
	if 4 <= uint32(Y) {
		goto bz
	}
	b4 = b0
bA:
	as = b + 320 + b4
	b5 = bZ
bB:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eb != 9 {
		goto bC
	}
bD:
	b6 = 1
	b7 = b5 - b6
	if b7 != 0 {
		as = as + b6
		b5 = b7
		goto bB
	}
bE:
	aQ = Y
	goto bs
bz:
	aO = b0
bF:
	Z = b + 320 + aO
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if d3 != 9 {
		goto bG
	}
bH:
	b1 = Z + 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if d5 != 9 {
		goto bI
	}
bJ:
	b2 = Z + 2
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if d7 != 9 {
		goto bK
	}
bL:
	b3 = Z + 3
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if d9 != 9 {
		goto bM
	}
bN:
	aP = aO + 4
	if Y&2147483644 != aP {
		aO = aP
		goto bF
	}
	if bZ == 0 {
		goto bE
	}
	b4 = aP
	goto bA
bG:
	d4 = 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(d4)
	goto bH
bI:
	d6 = 32
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(d6)
	goto bJ
bK:
	d8 = 32
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(d8)
	goto bL
bM:
	ea = 32
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(ea)
	goto bN
bC:
	ec = 32
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(ec)
	goto bD
aI:
	cd = 0
	goto aL
aJ:
	cc = ca
	goto aK
aM:
	aS = 0
	goto D
}
func Fn12409(m *base.Module, l0 int32) {
	a := m.M
	var k, C, D, l, E, h, F, G, H, I, n, b, c, o, d, J int32
	var K, L, N, i, O, e, p, f, q, g, P, r, s, j, t, Q int32
	var u, R, S, v, T, U, w, V, W, x, X, y, Y, z, Z, A int32
	var aa, B, ab, ac, ad, ae int32
	k = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < k {
		goto g
	}
	if l0 != 0 {
		goto h
	}
i:
	ae = m.G0
	m.G0 = ae + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		goto j
	}
	h = k
k:
	F = *(*int32)(unsafe.Add(a, _consts[223]))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[224]))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[224]))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto l
	}
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto d
	}
	if h != 0 {
		goto n
	}
	u = e
o:
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[R].(func(*base.Module, int32))(m, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		goto p
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if w != 0 {
		goto r
	}
s:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if x != 0 {
		goto t
	}
u:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y != 0 {
		goto v
	}
w:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if z != 0 {
		goto x
	}
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto z
	}
A:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B != 0 {
		goto B
	}
e:
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+80))
	h = E
	goto k
a:
	return
l:
	b = n
C:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 3 <= uint32(o-15) {
		goto D
	}
E:
	if c != 0 {
		b = c
		goto C
	}
	goto m
D:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto F
	}
G:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c != 0 {
		goto H
	}
I:
	if i != 0 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn12410(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto E
F:
	if o == 2 {
		goto L
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == K {
		goto M
	}
N:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if L != b {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto G
L:
	J = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if J != b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = c
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	goto N
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	goto K
n:
	p = -1
	if e == 0 {
		j = p
		goto f
	}
	f = h
O:
	if f == 0 {
		j = p
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 0 {
		goto P
	}
Q:
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if s != 0 {
		f = s
		goto O
	}
	j = 0
f:
	t = j
R:
	if t != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = Q
	goto o
P:
	g = q
S:
	if uint32(e) < uint32(g+20) {
		goto T
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(uint32(P) < uint32(e)) {
		t = 1
		goto R
	}
T:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		g = r
		goto S
	}
	goto Q
p:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[T].(func(*base.Module, int32))(m, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
r:
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[V].(func(*base.Module, int32))(m, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
t:
	Fn12220(m, x, 8821)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto u
v:
	Fn12220(m, y, 8817)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto w
x:
	Fn12220(m, z, 8819)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto y
z:
	Fn12169(m, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto A
B:
	Fn12169(m, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12410(m *base.Module, l0 int32) {
	a := m.M
	var o, N, O, P, Q, p, R, S, q, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, r, ad, c, s, t, ae, af, f, u, k, v, ag, w int32
	var d, x, y, ah, ai, z, aj, ak, al, am, b, A, g, B, h, an int32
	var C, D, l, E, ao, F, ap, aq, e, ar, G, i, H, j, as, I int32
	var J, n, K, at, L, au, av, aw, ax, ay int32
	o = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < o {
		goto j
	}
	if l0 != 0 {
		goto k
	}
c:
	ay = m.G0
	m.G0 = ay + 32
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch P - 2 {
	case 0:
		goto l
	default:
	case 12:
		goto m
	case 15:
		goto n
	case 16:
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, _consts[223]))
	if Z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[224]))
	if aa == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[224]))
	m.T0[ab].(func(*base.Module, int32))(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r != 0 {
		goto p
	}
	c = o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		goto r
	}
	f = s
s:
	if 20 < uint32(f) {
		goto f
	}
	if int32(1)<<(uint(f)%32)&1572866 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if u != 0 {
		goto t
	}
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if w == 0 {
		goto b
	}
	d = w
v:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		goto w
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != 0 {
		goto y
	}
z:
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[al].(func(*base.Module, int32))(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto v
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ar - 3 {
	case 0, 5:
		goto d
	default:
	}
	if c != 0 {
		goto A
	}
	L = e
B:
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[au].(func(*base.Module, int32))(m, L)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aw].(func(*base.Module, int32))(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
n:
	Fn12165(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
l:
	Fn12414(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		goto C
	}
D:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto E
	}
F:
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[V].(func(*base.Module, int32))(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
m:
	Fn12409(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	return
C:
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[R].(func(*base.Module, int32))(m, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto D
E:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[T].(func(*base.Module, int32))(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto F
p:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+80))
	c = ad
	goto q
r:
	if s == 5 {
		goto b
	}
	Fn12415(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = af
	goto s
f:
	if f == 5 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto b
	}
	if b == l0+44 {
		goto b
	}
	if c != 0 {
		goto G
	}
	F = b
H:
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[ap].(func(*base.Module, int32))(m, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
t:
	k = u
I:
	v = *(*int32)(unsafe.Add(a, uint32(k)+24))
	Fn12414(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if v != 0 {
		k = v
		goto I
	}
	goto u
w:
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[ah].(func(*base.Module, int32))(m, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto x
y:
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aj].(func(*base.Module, int32))(m, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto z
G:
	A = -1
	if b == 0 {
		l = A
		goto g
	}
	g = c
J:
	if g == 0 {
		l = A
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if B != 0 {
		goto K
	}
L:
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if D != 0 {
		g = D
		goto J
	}
	l = 0
g:
	E = l
M:
	if E != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = ao
	goto H
K:
	h = B
N:
	if uint32(b) < uint32(h+20) {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(an) < uint32(b)) {
		E = 1
		goto M
	}
O:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != 0 {
		h = C
		goto N
	}
	goto L
A:
	G = -1
	if e == 0 {
		n = G
		goto h
	}
	i = c
P:
	if i == 0 {
		n = G
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if H != 0 {
		goto Q
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if J != 0 {
		i = J
		goto P
	}
	n = 0
h:
	K = n
R:
	if K != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = at
	goto B
Q:
	j = H
S:
	if uint32(e) < uint32(j+20) {
		goto T
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(uint32(as) < uint32(e)) {
		K = 1
		goto R
	}
T:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I != 0 {
		j = I
		goto S
	}
	goto i
	goto i
}
func Fn12414(m *base.Module, l0 int32) {
	a := m.M
	var g, q, e, r, s, t, u, h, v, w, i, x, b, j, c, k int32
	var d, y, l, n, f, o, z, p, A, B, C, D int32
	if l0 != 0 {
		goto g
	}
h:
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto i
	}
	e = 0
j:
	r = *(*int32)(unsafe.Add(a, _consts[223]))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[224]))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[224]))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == 0 {
		goto c
	}
	Fn12556(m, h, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto k
	}
l:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto d
	}
	if e != 0 {
		goto m
	}
	p = b
n:
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[A].(func(*base.Module, int32))(m, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(g)+80))
	e = q
	goto j
a:
	return
k:
	Fn12415(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
m:
	j = -1
	if b == 0 {
		f = j
		goto e
	}
	c = e
o:
	if c == 0 {
		f = j
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		goto p
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n != 0 {
		c = n
		goto o
	}
	f = 0
e:
	o = f
q:
	if o != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = z
	goto n
p:
	d = k
r:
	if uint32(b) < uint32(d+20) {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(uint32(y) < uint32(b)) {
		o = 1
		goto q
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		d = l
		goto r
	}
	goto f
	goto f
}
func Fn12415(m *base.Module, l0 int32) {
	a := m.M
	var s, al, am, an, e, E, F, ao, ap, G, aq, ar, as, at, H, au int32
	var f, g, j, I, t, u, k, v, w, x, J, K, L, N, O, P int32
	var b, l, y, Q, R, av, aw, ax, ay, az, aA, c, S, z, T, aB int32
	var aC, n, U, A, d, V, o, W, p, aD, X, Y, B, Z, aE, aa int32
	var aF, aG, aH, aI, C, ab, h, ac, ad, aJ, aK, ae, aL, aM, aN, aO int32
	var i, aP, af, q, ag, r, aQ, ah, ai, D, aj, aR, ak, aS, aT, aU int32
	var aV, aW int32
	s = 0
	al = m.G0
	m.G0 = al - 32
	am = m.G0
	if am < s {
		goto m
	}
	if l0 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if an == 18 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if H != 0 {
		goto o
	}
	f = s
p:
	g = l0
	j = s
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I == 0 {
		O = g
		P = j
		goto h
	}
	u = g
	v = I
	x = j
	t = u
	k = v
	w = x
q:
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if int32(1)<<(uint(J)%32)&25120 != 0 {
		goto r
	}
	K = 0
s:
	if K != 0 {
		O = t
		P = w
		goto h
	}
	L = w + 1
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N != 0 {
		u = k
		v = N
		x = L
		t = u
		k = v
		w = x
		goto q
	}
	b = k
	l = L
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch R - 9 {
	case 0, 4:
		goto u
	default:
	case 5:
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, _consts[223]))
	if aw != 0 {
		goto w
	}
	c = R
x:
	if 20 < uint32(c) {
		n = c
		goto c
	}
	if int32(1)<<(uint(c)%32)&1572866 == 0 {
		n = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S == 0 {
		n = c
		goto c
	}
	z = S
y:
	T = *(*int32)(unsafe.Add(a, uint32(z)+24))
	Fn12414(m, z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if T != 0 {
		z = T
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = aC
c:
	U = 1
	A = n - U
	if base.B2i32(uint32(A) <= 19)&(int32(base.Ui32(int32(786449))>>(uint(A)%32))&U) == 0 {
		goto z
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[225]))))
	C = aI
A:
	if 20 < uint32(C) {
		goto d
	}
	if int32(1)<<(uint(C)%32)&1572866 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab == 0 {
		goto d
	}
	h = ab
B:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ad != 0 {
		goto C
	}
D:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ae != 0 {
		goto E
	}
F:
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aN].(func(*base.Module, int32))(m, h)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ac != 0 {
		h = ac
		goto B
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aP - 3 {
	case 0, 5:
		goto e
	default:
	}
	if f != 0 {
		goto G
	}
	ak = i
H:
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aS].(func(*base.Module, int32))(m, ak)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aU].(func(*base.Module, int32))(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
i:
	if Q != 0 {
		g = Q
		j = l
		goto g
	}
	if l == 0 {
		goto b
	}
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	g = y
	j = l - 1
	goto g
m:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aW = m.G0
	m.G0 = aW + 32
	return
b:
	goto I
n:
	e = l0
J:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F != 0 {
		goto K
	}
L:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != 0 {
		goto M
	}
N:
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[as].(func(*base.Module, int32))(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if E != 0 {
		e = E
		goto J
	}
	goto b
K:
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[ao].(func(*base.Module, int32))(m, F)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto L
	}
a:
	return
M:
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aq].(func(*base.Module, int32))(m, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto N
o:
	au = *(*int32)(unsafe.Add(a, uint32(H)+80))
	f = au
	goto p
h:
	b = O
	l = P
	goto t
r:
	K = base.B2i32(uint32(J) <= 14)
	goto s
v:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto i
u:
	Fn12417(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
w:
	ax = *(*int32)(unsafe.Add(a, _consts[224]))
	if ax != 0 {
		goto O
	}
P:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = aA
	goto x
O:
	ay = *(*int32)(unsafe.Add(a, _consts[224]))
	m.T0[ay].(func(*base.Module, int32))(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto P
z:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d == b+44 {
		goto f
	}
	if d == 0 {
		goto f
	}
	if f != 0 {
		goto Q
	}
	aa = d
R:
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aF].(func(*base.Module, int32))(m, aa)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = aH
	goto A
Q:
	V = -1
	if d == 0 {
		B = V
		goto j
	}
	o = f
S:
	if o == 0 {
		B = V
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if W != 0 {
		goto T
	}
U:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if Y != 0 {
		o = Y
		goto S
	}
	B = 0
j:
	Z = B
V:
	if Z != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = aE
	goto R
T:
	p = W
W:
	if uint32(d) < uint32(p+20) {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(uint32(aD) < uint32(d)) {
		Z = 1
		goto V
	}
X:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if X != 0 {
		p = X
		goto W
	}
	goto U
C:
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aJ].(func(*base.Module, int32))(m, ad)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto D
E:
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aL].(func(*base.Module, int32))(m, ae)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto F
G:
	af = -1
	if i == 0 {
		D = af
		goto k
	}
	q = f
Y:
	if q == 0 {
		D = af
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ag != 0 {
		goto Z
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ai != 0 {
		q = ai
		goto Y
	}
	D = 0
k:
	aj = D
aa:
	if aj != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = aR
	goto H
Z:
	r = ag
ab:
	if uint32(i) < uint32(r+20) {
		goto ac
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if !(uint32(aQ) < uint32(i)) {
		aj = 1
		goto aa
	}
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if ah != 0 {
		r = ah
		goto ab
	}
	goto l
	goto l
}
func Fn12417(m *base.Module, l0 int32) {
	a := m.M
	var I, J, h, K, L, N, O, r, P, s, Q, t, k, b, d, R int32
	var S, T, U, V, W, X, l, n, Y, c, e, Z, aa, ab, ac, ad int32
	var ae, af, o, p, ag, u, ah, v, f, w, x, ai, aj, y, ak, al int32
	var am, an, g, z, i, A, j, ao, B, C, q, D, ap, E, aq, ar int32
	var F, as, at, G, au, av, H, aw, ax, ay, az, aA, aB int32
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto j
	}
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	K = *(*int32)(unsafe.Add(a, _consts[223]))
	if K == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[224]))
	if L == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[224]))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if r != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if s != 0 {
		goto m
	}
n:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b == t {
		goto f
	}
	if b == k {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		goto q
	}
r:
	if l != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn12409(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	if k != 0 {
		goto u
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != 0 {
		goto w
	}
x:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if v != 0 {
		goto y
	}
z:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto g
	}
	if h != 0 {
		goto A
	}
	E = g
B:
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aq].(func(*base.Module, int32))(m, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if F != 0 {
		goto C
	}
D:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if G != 0 {
		goto E
	}
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if H != 0 {
		goto G
	}
h:
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[ay].(func(*base.Module, int32))(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	Fn12153(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	aB = m.G0
	m.G0 = aB + 32
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	Fn12553(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
m:
	Fn12560(m, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R == 2 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == U {
		goto I
	}
J:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W != b {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto p
H:
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if S != b {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = T
	goto b
I:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	goto J
q:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = n
	goto t
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e != 0 {
		goto K
	}
L:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p != 0 {
		goto M
	}
N:
	if o != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	Fn12409(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto v
K:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z == 2 {
		goto Q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == ac {
		goto R
	}
S:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ae != c {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto L
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aa != c {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ab
	goto c
R:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	goto S
M:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = o
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	goto P
w:
	Fn12415(m, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto x
y:
	f = v
T:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x != 0 {
		goto U
	}
V:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != 0 {
		goto W
	}
X:
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[am].(func(*base.Module, int32))(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto T
	}
	goto z
U:
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[ai].(func(*base.Module, int32))(m, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[ak].(func(*base.Module, int32))(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto X
A:
	z = -1
	if g == 0 {
		q = z
		goto i
	}
	i = h
Y:
	if i == 0 {
		q = z
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if A != 0 {
		goto Z
	}
aa:
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if C != 0 {
		i = C
		goto Y
	}
	q = 0
i:
	D = q
ab:
	if D != 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = ap
	goto B
Z:
	j = A
ac:
	if uint32(g) < uint32(j+20) {
		goto ad
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(uint32(ao) < uint32(g)) {
		D = 1
		goto ab
	}
ad:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		j = B
		goto ac
	}
	goto aa
C:
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[as].(func(*base.Module, int32))(m, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto D
E:
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[au].(func(*base.Module, int32))(m, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto F
G:
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[aw].(func(*base.Module, int32))(m, H)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn16698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cM, d, be, cN, cO, bf, bg, bh, an, bi, cP, x, cQ, J, cR, y int32
	var ao, K, z, cS, bj, bk, ap, cT, cU, bl, cV, cW, bm, L, aq, ar int32
	var as, bn, N, O, at, au, av, bo, bp, aw, cX, cY, cZ, c0, ax, c1 int32
	var ay, az, aA, bq, P, Q, aB, aC, aD, br, bs, aE, h, c2, R, S int32
	var c3, c4, c5, c6, c7, c8, T, c9, U, da, db, aF, aG, bt, bu, bv int32
	var aH, bw, aI, bx, aJ, by, A, bz, aK, bA, bB, aL, dc, dd, aM, aN int32
	var aO, bC, V, W, bD, bE, aP, bF, bG, bH, e, j, B, de, bI, bJ int32
	var q, r, n, C, df, bK, X, aQ, bL, dg, aR, aS, Y, Z, bM, bN int32
	var bO, bP, D, dh, di, bQ, bR, aT, s, aU, E, bS, aV, bT, bU, aa int32
	var ab, bV, bW, dj, bX, ac, bY, aW, aX, bZ, aY, ad, ae, b0, b1, aZ int32
	var b2, b3, a0, b4, dk, dl, c, dm, o, dn, i, p, do, dp, b5, dq int32
	var b6, dr, b7, b8, k, b9, ca, ds, cb, dt, a1, cc, cd, du, a2, dv int32
	var ce, cf, f, t, dw, cg, dx, a3, dy, a4, ch, g, dz, ci, dA, cj int32
	var dB, a5, dC, u, a6, ck, dD, F, dE, dF, dG, a7, a8, cl, dH, cm int32
	var G, cn, co, dI, dJ, dK, dL, dM, cp, dN, dO, dP, cq, dQ, dR, cr int32
	var cs, dS, a9, ct, dT, cu, dU, cv, dV, dW, dX, cw, dY, dZ, d0, af int32
	var d1, ba, d2, d3, d4, cx, d5, d6, d7, d8, d9, ea, eb, l, H, ag int32
	var ec, cy, bb, bc, ah, ai, cz, cA, cB, cC, cD, aj, ak, al, cE, cF int32
	var cG, v, w, ed, cH, cI, am, cJ, cK, ee, bd, I, ef, eg, eh, cL int32
	var b int32
	_, _, _, _ = dv, dD, dR, dT
	cM = m.G0
	d = cM - 288
	m.G0 = d
	be = 51
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cN {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		b = be
	case 4:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	}
b:
	m.G0 = d + 288
	return b
c:
	b = 47
	goto b
H:
	cH = 53
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cI)))
	switch am - 4 {
	case 0, 12:
		goto I
	default:
		b = cH
		goto b
	}
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(b4)))
	c = Fn15853(m, dk, dl, 8977097, 788)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if c == 0 {
		goto J
	}
	o = d + 284
	dn = m.G0
	i = dn - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	p = d + 16
	if p != 0 {
		goto K
	}
L:
	if o != 0 {
		goto M
	}
N:
	if c == 0 {
		goto O
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if uint32(b6) <= 127 {
		goto P
	}
	b7 = 0
Q:
	if b7 == 0 {
		f = c
		t = c
		goto e
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b8 == 0 {
		f = c
		t = c
		goto e
	}
	k = c
	b9 = b8
R:
	ca = base.I32_extend8_s(b9)
	if uint32(ca) <= 127 {
		goto S
	}
	cb = 0
T:
	if cb != 0 {
		goto k
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if uint32(dt-48) < 10 {
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 63 < uint32(a1) {
		goto l
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(a1))%64)&114349209288705 == 0 {
		goto l
	}
k:
	cc = k + 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if cd != 0 {
		k = cc
		b9 = cd
		goto R
	}
	f = c
	t = c
e:
	dw = Fn27950(m, f, 9272397)
	a = m.M
	cg = dw + f
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if dx != 0 {
		goto U
	}
	a3 = 0
V:
	if a3 == 0 {
		goto W
	}
	a4 = a3
X:
	ch = Fn27941(m, f, 64, a4-f)
	a = m.M
	if ch != 0 {
		goto Y
	}
	g = f
Z:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dz == 91 {
		goto aa
	}
	dA = Fn27950(m, g, 9272396)
	a = m.M
	cj = dA + g
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if dB != 0 {
		goto ab
	}
	a5 = 0
ac:
	if a5 != 0 {
		u = a5
		goto m
	}
	dC = Fn27955(m, g)
	a = m.M
	u = dC + g
m:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = i + 44
	ck = u + 1
	dD = base.B2i32(a6 == 58)
	if a6 == 58 {
		goto ad
	}
	F = 9212211
ae:
	dE = Fn27919(m, F, 8433155, i+32)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE <= 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if 65535 < uint32(dG) {
		goto n
	}
	if a6 == 58 {
		goto af
	}
	a7 = u
ag:
	a8 = 0
ah:
	cl = a8 + 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(a8+F))))
	if uint32((dH-48)&255) < 10 {
		a8 = cl
		goto ah
	}
	if F == a7 {
		goto ai
	}
	cm = 0
aj:
	G = a7 + cm
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	co = cn - 35
	if 28 < uint32(co) {
		goto o
	}
	if int32(1)<<(uint(co)%32)&268439553 == 0 {
		goto o
	}
ak:
	dR = Fn27955(m, G)
	a = m.M
	cr = 63
	cs = Fn27947(m, G, cr)
	a = m.M
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if dS == cr {
		goto al
	}
	a9 = 0
am:
	if a9 != 0 {
		goto an
	}
	ct = G
ao:
	dT = Fn27947(m, ct, 35)
	a = m.M
	if p == 0 {
		goto p
	}
	cu = Fn15853(m, c, t-c, 8986909, 43)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto p
	}
	cw = 0
ap:
	Fn15841(m, cw, 8986909, 49)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
aq:
	if o != 0 {
		goto ar
	}
as:
	af = 0
h:
	m.G0 = i + 48
	if af == 0 {
		goto at
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ba != 0 {
		goto au
	}
av:
	Fn14959(m)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn14960(m, 8977097, 798, 8726545)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	cx = 53
	Fn14961(m, 34, cx, 9312846, d)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn15841(m, d6, 8977097, 800)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn15841(m, c, 8977097, 801)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+284))
	v = cx
	w = d9
f:
	Fn15841(m, w, 8977097, 832)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	b = v
	goto b
D:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	j = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 0 < j {
		goto aw
	}
	if j != 0 {
		bJ = j
		goto q
	}
	q = 0
r:
	r = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	n = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 0 < n {
		goto ax
	}
	if n != 0 {
		X = n
		goto s
	}
	b = 53
	goto b
E:
	aJ = 0
	by = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(by)))
	if A == aJ {
		b = aJ
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if aK < A {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if aK <= A {
		aM = bA
		goto t
	}
	aL = bA + (aK - A)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dc == 46 {
		aM = aL
		goto t
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aL-1))))
	if dd != 46 {
		goto c
	}
	aM = aL
t:
	aN = aM
	aO = bB
	bC = A
ay:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if V != W {
		goto az
	}
aA:
	aP = 1
	bF = bC - aP
	if bF != 0 {
		aN = aN + aP
		aO = aO + aP
		bC = bF
		goto ay
	}
	b = aJ
	goto b
F:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if c3 == 0 {
		goto u
	}
	c4 = Fn16986(m, S, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if 0 <= c4 {
		goto u
	}
	b = 17
	goto b
C:
	if l0 != 1 {
		b = be
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	an = *(*int32)(unsafe.Add(a, uint32(bg)))
	if an <= 0 {
		goto aB
	}
	bi = 0
	cP = Fn27941(m, bh, bi, an)
	a = m.M
	if cP != bi {
		b = 53
		goto b
	}
aB:
	x = Fn15853(m, bh, an, 8977097, 680)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if x == 0 {
		goto aC
	}
	J = 53
	cR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cR != 12 {
		h = J
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < K {
		goto aD
	}
	if K == 0 {
		h = J
		goto d
	}
	bk = K
aE:
	ap = bk + ao
	if ap == 1 {
		h = J
		goto d
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cT == 46 {
		goto aF
	}
	cX = Fn16690(m, x, d+16, 256)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX <= 0 {
		h = 1
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ax = cZ + (c0 - ap)
	c1 = Fn27955(m, d+16)
	a = m.M
	if ax != c1 {
		goto g
	}
	ay = 0
	if ax == ay {
		aE = ay
		goto v
	}
	az = d + 16
	aA = ap
	bq = ax
aG:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if P != Q {
		goto aH
	}
aI:
	aD = 1
	br = bq - aD
	if br != 0 {
		az = az + aD
		aA = aA + aD
		bq = br
		goto aG
	}
	aE = ay
v:
	if aE != 0 {
		goto g
	}
	h = 0
d:
	Fn15841(m, x, 8977097, 730)
	a = m.M
	c2 = m.ExcPending
	if c2 == 0 {
		b = h
		goto b
	}
a:
	return 0
aC:
	b = 17
	goto b
aD:
	z = K
aJ:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ao-1+z))))
	if cS == 64 {
		bk = z
		goto aE
	}
	bj = 1
	if bj < z {
		z = z - bj
		goto aJ
	}
	h = J
	goto d
g:
	h = 47
	goto d
aF:
	cU = 46
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cU)
	bl = 1
	cV = Fn16690(m, x, d+16|bl, 255)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV <= 0 {
		h = bl
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	L = Fn27955(m, d+16)
	a = m.M
	if uint32(bm) <= uint32(L) {
		goto g
	}
	aq = 0
	if L == aq {
		aw = aq
		goto w
	}
	ar = d + 16
	as = ao + (bm - L)
	bn = L
aK:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if N != O {
		goto aL
	}
aM:
	av = 1
	bo = bn - av
	if bo != 0 {
		ar = ar + av
		as = as + av
		bn = bo
		goto aK
	}
	aw = aq
w:
	if aw != 0 {
		goto g
	}
	h = 0
	goto d
aN:
	if uint32(at) < uint32(au) {
		goto aO
	}
	bp = 1
aP:
	aw = bp
	goto w
aL:
	if uint32((N-65)&255) < 26 {
		goto aQ
	}
	at = N
aR:
	if uint32((O-65)&255) < 26 {
		goto aS
	}
	au = O
aT:
	if at != au {
		goto aN
	}
	goto aM
aQ:
	at = N | 32
	goto aR
aS:
	au = O | 32
	goto aT
aO:
	bp = -1
	goto aP
aU:
	if uint32(aB) < uint32(aC) {
		goto aV
	}
	bs = 1
aW:
	aE = bs
	goto v
aH:
	if uint32((P-65)&255) < 26 {
		goto aX
	}
	aB = P
aY:
	if uint32((Q-65)&255) < 26 {
		goto aZ
	}
	aC = Q
a0:
	if aB != aC {
		goto aU
	}
	goto aI
aX:
	aB = P | 32
	goto aY
aZ:
	aC = Q | 32
	goto a0
aV:
	bs = -1
	goto aW
u:
	c6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if c6 == 0 {
		goto a1
	}
	c7 = Fn16986(m, R, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if !(0 <= c7) {
		b = 17
		goto b
	}
a1:
	T = *(*int32)(unsafe.Add(a, uint32(R)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if c9 < T {
		goto c
	}
	if T == 0 {
		goto a2
	}
	U = 0
	da = *(*int32)(unsafe.Add(a, uint32(R)+12))
	db = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == U {
		aI = U
		goto x
	}
	aF = da
	aG = db
	bt = T
a3:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bu == bv {
		goto a4
	}
	aI = bu - bv
x:
	if aI != 0 {
		goto a5
	}
	bx = U
a6:
	b = bx
	goto b
a2:
	b = 0
	goto b
a4:
	aH = 1
	bw = bt - aH
	if bw != 0 {
		aF = aF + aH
		aG = aG + aH
		bt = bw
		goto a3
	}
	aI = U
	goto x
a5:
	bx = 47
	goto a6
az:
	if uint32((V-65)&255) < 26 {
		goto a7
	}
	bD = V
a8:
	if uint32((W-65)&255) < 26 {
		goto a9
	}
	bE = W
ba:
	if bD != bE {
		goto c
	}
	goto aA
a7:
	bD = V | 32
	goto a8
a9:
	bE = W | 32
	goto ba
q:
	q = e + bJ - 1
	goto r
aw:
	B = j
bb:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(B+(e-1)))))
	if de == 64 {
		bJ = B
		goto q
	}
	bI = 1
	if bI < B {
		B = B - bI
		goto bb
	}
	q = 0
	goto r
s:
	aQ = 53
	bL = X + r
	if bL == 1 {
		b = aQ
		goto b
	}
	if q == 0 {
		goto bc
	}
	if e != q {
		goto bd
	}
be:
	ac = q + 1
y:
	bY = 47
	aW = e + j - ac
	if aW != n-X {
		b = bY
		goto b
	}
	if aW == 0 {
		goto bf
	}
	aX = bL
	bZ = aW
	aY = ac
bg:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if ad != ae {
		goto bh
	}
bi:
	aZ = 1
	b2 = bZ - aZ
	if b2 != 0 {
		aX = aX + aZ
		bZ = b2
		aY = aY + aZ
		goto bg
	}
	b = 0
	goto b
ax:
	C = n
bj:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(C+(r-1)))))
	if df == 64 {
		X = C
		goto s
	}
	bK = 1
	if bK < C {
		C = C - bK
		goto bj
	}
	b = 53
	goto b
bc:
	if j <= 0 {
		ac = e
		goto y
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dg != 46 {
		ac = e
		goto y
	}
	if n <= j {
		goto c
	}
	aR = e
	aS = 0 - j
bk:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aS+(n+r)))))
	if Y != Z {
		goto bl
	}
bm:
	bO = 1
	bP = aS + bO
	if bP != 0 {
		aR = aR + bO
		aS = bP
		goto bk
	}
	b = 0
	goto b
bl:
	if uint32((Y-65)&255) < 26 {
		goto bn
	}
	bM = Y
bo:
	if uint32((Z-65)&255) < 26 {
		goto bp
	}
	bN = Z
bq:
	if bM != bN {
		goto c
	}
	goto bm
bn:
	bM = Y | 32
	goto bo
bp:
	bN = Z | 32
	goto bq
bd:
	D = q - e
	if D != X-1 {
		goto c
	}
	dh = Fn27941(m, e, 0, D)
	a = m.M
	if dh != 0 {
		b = aQ
		goto b
	}
	di = Fn27941(m, r, 0, D)
	a = m.M
	if di != 0 {
		b = aQ
		goto b
	}
	if D == 0 {
		goto br
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bQ == 0 {
		goto bs
	}
	bR = 1
	aT = e + bR
	s = r
	aU = D - bR
	E = bQ
bt:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if E != bS {
		aa = s
		ab = E
		goto i
	}
	if bS == 0 {
		aa = s
		ab = E
		goto i
	}
	if aU == 0 {
		aa = s
		ab = E
		goto i
	}
	aV = 1
	bT = s + aV
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if bU != 0 {
		aT = aT + aV
		s = bT
		aU = aU - aV
		E = bU
		goto bt
	}
	aa = bT
	ab = 0
i:
	bV = aa
	bW = ab
bu:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bX = bW - dj
bv:
	if bX != 0 {
		b = 47
		goto b
	}
	goto be
br:
	bX = 0
	goto bv
bs:
	bV = r
	bW = 0
	goto bu
bf:
	b = 0
	goto b
bh:
	if uint32((ad-65)&255) < 26 {
		goto bw
	}
	b0 = ad
bx:
	if uint32((ae-65)&255) < 26 {
		goto by
	}
	b1 = ae
bz:
	if b0 != b1 {
		b = bY
		goto b
	}
	goto bi
bw:
	b0 = ad | 32
	goto bx
by:
	b1 = ae | 32
	goto bz
J:
	b = 1
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto N
O:
	Fn14959(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn14960(m, 8986909, 79, 8702690)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	b5 = 0
	Fn14961(m, 61, 786690, b5, b5)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	af = 0
	goto h
P:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[226]))))
	b7 = base.B2i32(3&dr != 0)
	goto Q
l:
	if a1 != 58 {
		f = c
		t = c
		goto e
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if du != 47 {
		f = c
		t = c
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	dv = base.B2i32(a2 == 47)
	if a2 == 47 {
		goto bA
	}
	ce = c
bB:
	if a2 == 47 {
		goto bC
	}
	cf = c
bD:
	f = ce
	t = cf
	goto e
S:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[226]))))
	cb = base.B2i32(3&ds != 0)
	goto T
bA:
	ce = k + 3
	goto bB
bC:
	cf = k
	goto bD
U:
	a3 = cg
	goto V
W:
	dy = Fn27955(m, f)
	a = m.M
	a4 = dy + f
	goto X
j:
	if p == 0 {
		goto aq
	}
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	cw = dX
	goto ap
z:
	Fn14959(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn14960(m, 8986909, 189, 8702690)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cq = 0
	Fn14961(m, 61, 101, cq, cq)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto j
Y:
	g = ch + 1
	goto Z
aa:
	ci = Fn27941(m, g+1, 93, g^-1+a4)
	a = m.M
	if ci == 0 {
		goto z
	}
	u = ci + 1
	goto m
ab:
	a5 = cj
	goto ac
o:
	if cn == 0 {
		goto ak
	}
	Fn14959(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn14960(m, 8986909, 143, 8702690)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cp = 0
	Fn14961(m, 61, 125, cp, cp)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto z
n:
	Fn14959(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn14960(m, 8986909, 132, 8702690)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	Fn14961(m, 61, 123, 8580213, i)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto j
ad:
	F = ck
	goto ae
af:
	a7 = ck
	goto ag
ai:
	cm = cl - 1
	goto aj
al:
	a9 = cs
	goto am
an:
	ct = a9
	goto ao
p:
	if o != 0 {
		goto bE
	}
bF:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dW == 47 {
		goto bG
	}
	af = 1
	goto h
bE:
	cv = Fn15853(m, g, u-g, 8986909, 43)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv == 0 {
		goto j
	}
	goto bF
bG:
	af = 1
	goto h
ar:
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn15841(m, dZ, 8986909, 49)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto as
at:
	Fn15841(m, c, 8977097, 792)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	b = 53
	goto b
bH:
	Fn15841(m, ba, 8977097, 807)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn15841(m, c, 8977097, 808)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+284))
	H = Fn27955(m, l)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ag <= 0 {
		goto A
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ec != 46 {
		goto A
	}
	cy = 47
	if H <= ag {
		v = cy
		w = l
		goto f
	}
	bb = 0 - ag
	bc = a0
bI:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bb+(H+l)))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if ah != ai {
		goto bJ
	}
bK:
	cB = 1
	cC = bb + cB
	if cC != 0 {
		bb = cC
		bc = bc + cB
		goto bI
	}
B:
	v = 0
	w = l
	goto f
au:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if d2 != 0 {
		goto bH
	}
	goto av
A:
	cD = 47
	if ag != H {
		v = cD
		w = l
		goto f
	}
	if H == 0 {
		goto B
	}
	aj = 0
bL:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+l))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aj+a0))))
	if ak != al {
		goto bM
	}
bN:
	cG = aj + 1
	if H != cG {
		aj = cG
		goto bL
	}
	goto B
bJ:
	if uint32((ah-65)&255) < 26 {
		goto bO
	}
	cz = ah
bP:
	if uint32((ai-65)&255) < 26 {
		goto bQ
	}
	cA = ai
bR:
	if cz != cA {
		v = cy
		w = l
		goto f
	}
	goto bK
bO:
	cz = ah | 32
	goto bP
bQ:
	cA = ai | 32
	goto bR
bM:
	if uint32((ak-65)&255) < 26 {
		goto bS
	}
	cE = ak
bT:
	if uint32((al-65)&255) < 26 {
		goto bU
	}
	cF = al
bV:
	if cE != cF {
		v = cD
		w = l
		goto f
	}
	goto bN
bS:
	cE = ak | 32
	goto bT
bU:
	cF = al | 32
	goto bV
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if base.B2i32(bd != 32)&base.B2i32(bd != 8) != 0 {
		b = cH
		goto b
	}
	if am<<1 != bd {
		goto c
	}
	I = 0
bW:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(I+(am+cK)))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(I+cK))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(I+ee))))
	if ef&(eg^eh) != 0 {
		goto c
	}
	cL = I + 1
	if cL != am {
		I = cL
		goto bW
	}
	b = 0
	goto b
}
func Fn20418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bP, s, d, c, bQ, bR, bS, bT, bU, E, aa, bV, bW, ab, aJ, bX int32
	var bY, aK, aL, t, ac, u, aM, l, ad, ae, af, ag, ah, ai, v, w int32
	var bZ, n, o, b0, b1, x, i, F, b2, aN, A, aO, f, aj, ak, al int32
	var am, an, ao, ap, aq, j, k, b3, g, h, b4, b5, aP, aQ, G, b6 int32
	var b7, aR, aS, B, ar, y, C, b8, b9, aT, as, ca, cb, aU, aV, D int32
	var at, p, cc, aW, H, aX, au, aY, aZ, cd, a0, I, a1, ce, cf, a2 int32
	var a3, a4, a5, cg, a6, a7, J, K, L, a8, q, a9, ba, N, ch, ci int32
	var cj, ck, b, cl, cm, cn, bb, av, co, O, P, Q, bc, bd, cp, be int32
	var bf, bg, cq, R, S, bh, bi, bj, aw, cr, bk, bl, T, cs, bm, bn int32
	var bo, bp, ct, cu, ax, ay, az, bq, cv, cw, br, bs, bt, bu, U, bv int32
	var cx, cy, aA, aB, aC, bw, cz, cA, bx, by, aD, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, r, cT, cU int32
	var cV, cW, cX, cY, cZ, aE, c0, V, aF, e, bz, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, bA, aG, bB, di int32
	var bC, bD, bE, dj, bF, z, dk, bG, aH, dl, W, X, Y, bH, bI, dm int32
	var bJ, bK, bL, dn, do, dp, dq, aI, dr, bM, ds, dt, du int32
	var bN, bO, Z, dv int64
	_, _, _, _ = cN, cP, dc, de
	bP = m.G0
	s = bP - 32
	m.G0 = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if bQ <= bR {
		goto y
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 1 < uint32(bU) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(E) < 2 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(bV)+uint32(_consts[227]))))
	if 0 <= bW {
		goto g
	}
	if 2 <= uint32(E-1) {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E - 2
g:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(t) < 16 {
		B = t
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = ac + t
	aM = u - 6
	if aM == 0 {
		ar = t
		goto i
	}
	l = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if ad == l {
		goto B
	}
	if ad&223 != 65 {
		goto C
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u-5))))
	if ae == 0 {
		goto D
	}
	if ae&223 != 76 {
		goto E
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u-4))))
	if af == 0 {
		goto F
	}
	if af&223 != 87 {
		goto G
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u-3))))
	if ag == 0 {
		goto H
	}
	if ag&223 != 65 {
		goto I
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u-2))))
	if ah == 0 {
		goto J
	}
	if ah&223 != 89 {
		goto K
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u-1))))
	if ai == 0 {
		goto L
	}
	if ai&223 == 83 {
		goto M
	}
	v = ai + 23762144
	w = 8497048
f:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	n = w
	o = bZ
e:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[228]))))
	if o != b1 {
		ar = t
		goto i
	}
M:
	x = t - 16
N:
	i = x + ac
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[227]))))
	if b2&1 == 0 {
		goto O
	}
	aN = x - 1
	if aN != -10 {
		x = aN
		goto N
	}
	aQ = 65
P:
	J = 1
	K = 0
	L = aQ
j:
	a8 = J
	q = K
	a9 = L
	ba = 0
Q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = base.I64_extend_i32_u(base.B2i32(q != 0)) + (base.I64_extend_i32_u(N) + base.I64_extend_i32_u(q)) + 1
	if c != 0 {
		goto R
	}
	cj = Fn19863(m, bN)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	b = cj
S:
	if b == 0 {
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(cl) {
		goto T
	}
U:
	if N != 0 {
		goto V
	}
W:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(N+b))) = uint8(bb)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	co = int32(*(*int8)(unsafe.Add(a, uint32(av)+uint32(_consts[227]))))
	if co < bb {
		goto X
	}
Y:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	if R == 0 {
		goto o
	}
	S = 0
	if b == S {
		T = S
		goto p
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bh == 0 {
		T = S
		goto p
	}
	bi = bh
	bj = S
	aw = b + 1
Z:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bi&255)+uint32(_consts[228]))))
	bk = cr + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bl != 0 {
		bi = bl
		bj = bk
		aw = aw + 1
		goto Z
	}
	T = bk
p:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	bm = T & 255
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d+T&15)+64)))
	bp = bn + bo*12
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+7)))
	if bm != ct {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bp)))
	ax = cu
	ay = b
aa:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if az == bq {
		goto ab
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[228]))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[228]))))
	if cv != cw {
		goto q
	}
ac:
	br = 1
	ax = ax + br
	ay = ay + br
	goto aa
a:
	m.G0 = s + 32
	return
y:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bS
	Fn19917(m, l0, 8566175, s+16)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		goto a
	}
b:
	return
z:
	ab = aa + 1
	aJ = E - 2
ad:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX)+uint32(_consts[227]))))
	if bY < 0 {
		goto g
	}
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		ab = ab + aK
		aJ = aL
		goto ad
	}
	goto A
ae:
	J = 1
	K = B
	L = 65
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[227]))))
	if 0 <= b9 {
		goto af
	}
	aT = 2
	as = aT
ag:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(as+C-1))))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(ca)+uint32(_consts[227]))))
	if 0 <= cb {
		goto ah
	}
	D = y
	at = C
r:
	p = 0
ai:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[229]))))
	if D != cc {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[230])))
	if aW == 0 {
		goto l
	}
	H = aW
	aX = D + 1
	au = at
aj:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if aY != 0 {
		goto ak
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[228]))))
	a2 = cf
	a3 = 0
al:
	if a3 != a2&255 {
		goto l
	}
am:
	a4 = 1
	if p&3 == a4 {
		goto an
	}
	a5 = a4
ao:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[231]))))
	a8 = a5
	q = 0
	a9 = cg
	ba = p<<4 + 16
	goto Q
i:
	y = ar
	goto k
h:
	if uint32(B) < 3 {
		goto ae
	}
	ar = B
	goto i
B:
	n = 8497043
	o = l
	goto e
C:
	v = ad + 23762144
	w = 8497043
	goto f
D:
	n = 8497044
	o = l
	goto e
E:
	v = ae + 23762144
	w = 8497044
	goto f
F:
	n = 8497045
	o = l
	goto e
G:
	v = af + 23762144
	w = 8497045
	goto f
H:
	n = 8497046
	o = l
	goto e
I:
	v = ag + 23762144
	w = 8497046
	goto f
J:
	n = 8497047
	o = l
	goto e
K:
	v = ah + 23762144
	w = 8497047
	goto f
L:
	n = 8497048
	o = l
	goto e
ap:
	G = x
aq:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(G+ac))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[227]))))
	if b7&1 != 0 {
		goto ar
	}
	B = G + 1
	goto h
O:
	A = x + 10
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
	if uint32(A) < 9 {
		goto as
	}
	aO = i + 1
	if aO == 0 {
		y = A
		goto k
	}
	f = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if aj == f {
		goto at
	}
	if aj&223 != 71 {
		goto au
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if ak == 0 {
		goto av
	}
	if ak&223 != 69 {
		goto aw
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if al == 0 {
		goto ax
	}
	if al&223 != 78 {
		goto ay
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if am == 0 {
		goto az
	}
	if am&223 != 69 {
		goto aA
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	if an == 0 {
		goto aB
	}
	if an&223 != 82 {
		goto aC
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if ao == 0 {
		goto aD
	}
	if ao&223 != 65 {
		goto aE
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	if ap == 0 {
		goto aF
	}
	if ap&223 != 84 {
		goto aG
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if aq == 0 {
		goto aH
	}
	if aq&223 != 69 {
		goto aI
	}
	if F == 0 {
		goto aJ
	}
	if F&223 == 68 {
		goto aK
	}
	j = F + 23762144
	k = 8907541
d:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = k
	h = b3
c:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[228]))))
	if h != b5 {
		y = A
		goto k
	}
aK:
	aP = 65
	if x != -1 {
		goto ap
	}
	aQ = aP
	goto P
as:
	B = A
	goto h
at:
	g = 8907533
	h = f
	goto c
au:
	j = aj + 23762144
	k = 8907533
	goto d
av:
	g = 8907534
	h = f
	goto c
aw:
	j = ak + 23762144
	k = 8907534
	goto d
ax:
	g = 8907535
	h = f
	goto c
ay:
	j = al + 23762144
	k = 8907535
	goto d
az:
	g = 8907536
	h = f
	goto c
aA:
	j = am + 23762144
	k = 8907536
	goto d
aB:
	g = 8907537
	h = f
	goto c
aC:
	j = an + 23762144
	k = 8907537
	goto d
aD:
	g = 8907538
	h = f
	goto c
aE:
	j = ao + 23762144
	k = 8907538
	goto d
aF:
	g = 8907539
	h = f
	goto c
aG:
	j = ap + 23762144
	k = 8907539
	goto d
aH:
	g = 8907540
	h = f
	goto c
aI:
	j = aq + 23762144
	k = 8907540
	goto d
aJ:
	g = 8907541
	h = f
	goto c
ar:
	aR = 1
	aS = G - aR
	if aS != -1 {
		G = aS
		goto aq
	}
	J = aR
	K = 0
	L = aP
	goto j
af:
	D = y
	at = C
	goto r
aL:
	aV = C + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
	D = y - aT
	at = aV
	goto r
ah:
	aU = as + 1
	if aU != y {
		as = aU
		goto ag
	}
	goto aL
aM:
	J = a6
	K = D
	L = 65
	goto j
l:
	a6 = 1
	a7 = p + a6
	if a7 != 6 {
		p = a7
		goto ai
	}
	goto aM
ak:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[228]))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[228]))))
	if aZ != a0 {
		a2 = a0
		a3 = aZ
		goto al
	}
	I = 1
	a1 = aX - I
	if uint32(I) < uint32(a1) {
		H = H + I
		aX = a1
		au = au + I
		goto aj
	}
	goto am
an:
	a5 = 5
	goto ao
R:
	ch = Fn19876(m, c, bN)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	b = ch
	goto S
T:
	Fn20439(m, l0, b, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	goto U
V:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, b, cn, N)
	goto W
X:
	if av == 91 {
		goto aN
	}
	O = av
aO:
	P = 1
	Q = b
aP:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(P+b))))
	if O == bc {
		goto aQ
	}
	be = P
	bf = bc
aR:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bf)
	bg = 1
	P = be + bg
	Q = Q + bg
	goto aP
aN:
	O = 93
	goto aO
aS:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cq)
	goto Y
aQ:
	bd = P + 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b+bd))))
	if cp != O {
		goto aS
	}
	be = bd
	bf = O
	goto aR
o:
	bO = 12
	Z = base.I64_extend16_s(base.I64_extend_i32_u(R))*bO + bO
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r == 0 {
		goto aT
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(cV) <= uint32(r) {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(cW) <= uint32(r) {
		goto aU
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(r) < uint32(cX) {
		goto m
	}
	dv = int64(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	if uint64(Z) <= uint64(dv) {
		V = r
		aF = R
		goto s
	}
m:
	cY = Fn19877(m, c, r, Z)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto b
	}
	aE = cY
aV:
	if aE == 0 {
		goto aW
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+34)))
	V = aE
	aF = c0
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	e = V + base.I32_extend16_s(aF)*12
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bz != 0 {
		goto aX
	}
	bE = 0
aY:
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bE)
	if q == 0 {
		goto aZ
	}
	dj = Fn27955(m, b)
	a = m.M
	bF = b + dj&1073741823
	z = bF + 1
	if q != 0 {
		goto a0
	}
a1:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(z+q))) = uint8(bG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	dl = int32(*(*int8)(unsafe.Add(a, uint32(aH)+uint32(_consts[227]))))
	if dl < bG {
		goto a2
	}
a3:
	do = Fn20414(m, z, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(do)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	dq = dp | 4
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(dq)
a4:
	aI = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if aI <= 255 {
		goto a5
	}
a6:
	bM = 1
	ds = aI + bM
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(ds)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(d)+36)))
	du = dt + bM
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(du)
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	goto a
a7:
	if aD < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	Fn19917(m, l0, 8574066, s)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	if c == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(cC) <= uint32(b) {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(cD) <= uint32(b) {
		goto a8
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(cF) {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	goto a
n:
	goto a7
q:
	bs = 1
	bt = base.I32_extend16_s(cs)
	if bt <= bs {
		goto a9
	}
	bu = bt
ba:
	U = 0
bb:
	bv = bn + U*12
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+7)))
	if cx != bm {
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bv)))
	aA = cy
	aB = b
bc:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == bw {
		goto bd
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[228]))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[228]))))
	if cz != cA {
		goto v
	}
be:
	bx = 1
	aA = aA + bx
	aB = aB + bx
	goto bc
ab:
	if az != 0 {
		goto ac
	}
	aD = bo
	goto n
a9:
	bu = bs
	goto ba
bf:
	aD = -1
	goto n
v:
	by = U + 1
	if by != bu {
		U = by
		goto bb
	}
	goto bf
bd:
	if aC != 0 {
		goto be
	}
	aD = U
	goto n
t:
	cJ = *(*int32)(unsafe.Add(a, _consts[232]))
	if cJ != 0 {
		goto bg
	}
bh:
	cR = *(*int32)(unsafe.Add(a, _consts[233]))
	m.T0[cR].(func(*base.Module, int32))(m, b)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	goto a
u:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if cH == 0 {
		goto t
	}
	Fn19856(m, c, b)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	goto a
a8:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
bg:
	cK = *(*int32)(unsafe.Add(a, _consts[234]))
	cL = m.T0[cK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	cN = 25702016
	cO = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, _consts[235])) = cO - cL
	cP = 25702052
	cQ = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, _consts[236])) = cQ - 1
	goto bh
aX:
	bA = bz
	aG = b + 1
	bB = 0
bi:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bA&255)+uint32(_consts[228]))))
	bC = di + bB
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bD != 0 {
		bA = bD
		aG = aG + 1
		bB = bC
		goto bi
	}
	bE = bC
	goto aY
aW:
	if c == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(c1) <= uint32(b) {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(c2) <= uint32(b) {
		goto bj
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(c4) {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	goto a
aT:
	cT = Fn19876(m, c, Z)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	aE = cT
	goto aV
aU:
	if 129 <= uint64(Z) {
		goto m
	}
	V = r
	aF = R
	goto s
w:
	c8 = *(*int32)(unsafe.Add(a, _consts[232]))
	if c8 != 0 {
		goto bk
	}
bl:
	dg = *(*int32)(unsafe.Add(a, _consts[233]))
	m.T0[dg].(func(*base.Module, int32))(m, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	goto a
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if c6 == 0 {
		goto w
	}
	Fn19856(m, c, b)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	goto a
bj:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
bk:
	c9 = *(*int32)(unsafe.Add(a, _consts[234]))
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	dc = 25702016
	dd = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, _consts[235])) = dd - da
	de = 25702052
	df = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, _consts[236])) = df - 1
	goto bl
aZ:
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(a9)
	goto a4
a0:
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, z, dk, q)
	goto a1
a2:
	if aH == 91 {
		goto bm
	}
	W = aH
bn:
	X = 1
	Y = z
bo:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(X+z))))
	if W == bH {
		goto bp
	}
	bJ = X
	bK = bH
bq:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bK)
	bL = 1
	X = bJ + bL
	Y = Y + bL
	goto bo
bm:
	W = 93
	goto bn
br:
	dn = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(dn)
	goto a3
bp:
	bI = X + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(z+bI))))
	if dm != W {
		goto br
	}
	bJ = bI
	bK = W
	goto bq
a5:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d+dr&15)+64)) = uint8(aI)
	goto a6
}
func Fn20594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bC, d, b, bD, bE, bF, aq, H, I, ar, as, bG, n, at, au, av int32
	var aw, c, J, K, ax, L, N, O, ay, bH, bI, az, aA, P, aB, aC int32
	var bJ, bK, aD, aE, bL, bM, bN, bO, h, bP, bQ, bR, aF, bS, bT, bU int32
	var bV, bW, bX, bY, g, aG, aH, aI, Q, u, o, R, bZ, S, aJ, T int32
	var v, p, aK, aL, b0, w, x, y, b1, b2, b3, U, V, aM, aN, W int32
	var aO, aP, b4, aQ, aR, aS, z, b5, b6, A, aT, X, b7, b8, b9, ca int32
	var r, aU, aV, cb, cc, B, aW, cd, ce, cf, f, cg, C, ch, Y, aX int32
	var D, Z, aY, aZ, ci, cj, ck, cl, cm, cn, a0, co, cp, cq, cr, aa int32
	var a1, cs, ab, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, a2, a3, a4 int32
	var a5, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, E, a6, c1, s, e, ac, a7 int32
	var a8, ad, a9, ba, bb, ae, bc, c2, c3, bd, be, bf, bg, bh, bi, bj int32
	var F, c4, c5, af, ag, ah, bk, c6, c7, bl, bm, ai, bn, i, aj, bo int32
	var bp, ak, bq, t, c8, c9, da, br, db, al, am, an, bs, dc, dd, bt int32
	var de, bu, bv, df, dg, dh, di, dj, dk, dl, dm, j, dn, bw, bx, ao int32
	var by, G, do, bz, dp, dq, dr, ds, dt, du, dv, dw, dx, bA, ap, dy int32
	var dz, dA, k, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, bB, l int32
	var q, dS int64
	_, _, _, _, _, _ = b8, ce, cU, cW, dM, dO
	bC = m.G0
	d = bC - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if bD&64 == 0 {
		l = d
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bE != 0 {
		l = d
		goto d
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if H == 0 {
		goto v
	}
	I = aq + 12
	ar = -1
w:
	as = ar + 1
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if bG != H {
		I = I + 16
		ar = as
		goto w
	}
	n = as
x:
	at = bF & 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if au != 0 {
		goto y
	}
	s = H
	e = d
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a7 == 0 {
		goto A
	}
	a8 = a7
	ad = ac + 1
	a9 = 0
B:
	ba = (a9 + a8&223) * -1640531535
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bb != 0 {
		a8 = bb
		ad = ad + 1
		a9 = ba
		goto B
	}
	ae = ba
C:
	bc = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if bc != 0 {
		goto D
	}
	be = s + 60
	bf = s - -64
E:
	bg = 25702500
	bh = *(*int32)(unsafe.Add(a, uint32(be)))
	if bh == 0 {
		ai = bg
		goto f
	}
	bi = bf
	bj = bh
F:
	F = *(*int32)(unsafe.Add(a, uint32(bi)))
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ae != c4 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	af = c5
	ag = ac
G:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah == bk {
		goto H
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[228]))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[228]))))
	if c6 != c7 {
		goto n
	}
I:
	bl = 1
	af = af + bl
	ag = ag + bl
	goto G
d:
	m.G0 = l + 16
	return
v:
	n = -32768
	goto x
y:
	av = n << 4
	aw = *(*int32)(unsafe.Add(a, uint32(aq+av)))
	c = au
J:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if l4 == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		goto K
	}
	if K == 0 {
		goto g
	}
	L = K
	N = ax
L:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if O == ay {
		goto M
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[228]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[228]))))
	if bH != bI {
		goto g
	}
N:
	az = 1
	L = L + az
	N = N + az
	goto L
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	s = c1
	e = d
	goto z
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a6 != 0 {
		c = a6
		goto J
	}
	goto O
e:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bL&1 != 0 {
		goto P
	}
	bN = Fn20045(m, l0, 0, aE, aw)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	h = bN
Q:
	if h != 0 {
		goto R
	}
S:
	if at == 0 {
		l = d
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if bR != 0 {
		l = d
		goto d
	}
	if h != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == 0 {
		goto T
	}
	g = aF
U:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+108))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < aH {
		goto V
	}
	B = aG
W:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if B < cd {
		goto X
	}
	ce = Fn20060(m, g, 160, aW, -1, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
g:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aA <= 0 {
		goto b
	}
	P = c + 36
	aB = aA
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l4+aC<<2)))
	if 0 <= bJ {
		goto e
	}
	if l5 != 0 {
		goto Z
	}
aa:
	aD = aB - 1
	if aD != 0 {
		P = P + 8
		aB = aD
		goto Y
	}
	goto b
K:
	if K == 0 {
		goto e
	}
	goto g
M:
	if O != 0 {
		goto N
	}
	goto e
Z:
	bK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if aC == bK {
		goto e
	}
	goto aa
X:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = B + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	E = c0 + B*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(E))) = 160
	goto b
ab:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == 0 {
		goto ac
	}
	C = f
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ch <= 0 {
		goto ae
	}
	Y = 0
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C
	Z = Y
	aY = Y
	aZ = Y
af:
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	cj = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if ci == cj {
		goto ag
	}
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ck != 0 {
		goto ai
	}
	aa = aY
aj:
	a1 = aZ + 1
	cs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a1 < cs {
		D = D + 4
		Z = Z + 2
		aY = aa
		aZ = a1
		goto af
	}
	ab = aa
ak:
	if n == 1 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+av)+4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+9)))
	if cw == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn20637(m, l0, n, cx, 0, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
o:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cA + 1
	if l2 != 0 {
		goto al
	}
am:
	if l3 == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a2 != 0 {
		goto an
	}
	a3 = l0
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if a4 == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a5 == cD {
		goto ap
	}
aq:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if a5 != cF {
		goto p
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if cG == 8 {
		goto h
	}
p:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn20773(m, l0, n, h, cH, c, C, l3, 1, ab)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
h:
	if f == 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(cJ) <= uint32(f) {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(cK) <= uint32(f) {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(f) < uint32(cM) {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	goto b
P:
	bM = Fn20055(m, b, aE, aw)
	a = m.M
	h = bM
	goto Q
a:
	return
R:
	bP = Fn20620(m, l0, h, c, d+12, d+8)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto ab
	}
	goto S
T:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bS != 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+80)))
	if bU&8 != 0 {
		goto r
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	bW = bV | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(bW)
r:
	bX = Fn20048(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = bX
	goto U
V:
	aI = aG + aH + 1
	Q = 0
as:
	u = *(*int32)(unsafe.Add(a, uint32(c+36+Q<<3)))
	o = base.I32_extend16_s(u)
	if o < 0 {
		A = o
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if bZ&32 == 0 {
		A = o
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if u&65535 == 0 {
		goto at
	}
	aJ = 3
	T = u & aJ
	v = 0
	if uint32(aJ) <= uint32(o-1) {
		goto au
	}
	aM = v
	aN = v
av:
	W = S + aN*12 + 10
	aO = aM
	aP = T
aw:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aQ = 1
	aR = int32(uint32(b4^-1)>>5)&aQ + aO
	aS = aP - aQ
	if aS != 0 {
		W = W + 12
		aO = aR
		aP = aS
		goto aw
	}
	z = aR
s:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(S+o*12)+10)))
	if b5&32 == 0 {
		goto ax
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+36)))
	A = b6 + (u - z)
i:
	aT = l2 + 1 + base.I32_extend16_s(A)
	X = *(*int32)(unsafe.Add(a, uint32(g)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if b7 <= X {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = X + 1
	ca = *(*int32)(unsafe.Add(a, uint32(g)+104))
	r = ca + X*20
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(r))) = 51
az:
	aV = Q + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aV < cb {
		Q = aV
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+108))
	B = cc
	goto W
at:
	z = 0
	goto s
au:
	p = S + 46
	aK = v
	aL = v
aA:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(p-36))))
	w = -1
	x = 5
	y = 1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(p-24))))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(p-12))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	U = int32(uint32(b0^w)>>(uint(x)%32))&y + aK + int32(uint32(b1^w)>>(uint(x)%32))&y + int32(uint32(b2^w)>>(uint(x)%32))&y + int32(uint32(b3^w)>>(uint(x)%32))&y
	V = aL + 4
	if o-T != V {
		p = p + 48
		aK = U
		aL = V
		goto aA
	}
	if T == 0 {
		z = U
		goto s
	}
	aM = U
	aN = V
	goto av
ax:
	A = z
	goto i
ay:
	b8 = Fn20060(m, g, 51, aT, aI, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto az
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cg
	C = d + 4
	goto ad
ae:
	ab = 0
	goto ak
ag:
	*(*int32)(unsafe.Add(a, uint32(D))) = -1
	goto ah
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aX != 0 {
		goto aB
	}
	a0 = h + 32
aC:
	co = int32(*(*int16)(unsafe.Add(a, uint32(a0))))
	cp = *(*int32)(unsafe.Add(a, uint32(cm+co*12)))
	cq = Fn20685(m, l0, cl, cp, n)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aa = base.B2i32(cq == 2)
	goto aj
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	a0 = cn + Z
	goto aC
al:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn20773(m, l0, n, h, cB, c, C, l2, -1, ab)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto am
an:
	a3 = a2
	goto ao
ap:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if cE == 8 {
		goto h
	}
	goto aq
q:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if cO != 0 {
		goto aD
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[232]))
	if cQ != 0 {
		goto aE
	}
aF:
	cY = *(*int32)(unsafe.Add(a, _consts[233]))
	m.T0[cY].(func(*base.Module, int32))(m, f)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
ar:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	goto b
aD:
	Fn19856(m, b, f)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
aE:
	cR = *(*int32)(unsafe.Add(a, _consts[234]))
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = 25702016
	cV = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, _consts[235])) = cV - cS
	cW = 25702052
	cX = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, _consts[236])) = cX - 1
	goto aF
A:
	ae = 0
	goto C
D:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	c3 = base.I32_rem_u_s(ae, c2)
	bd = bc + c3<<3
	be = bd
	bf = bd + 4
	goto E
f:
	bn = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if bn == 0 {
		l = e
		goto d
	}
	i = bn
aG:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	if l4 == aj {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bo <= 0 {
		goto c
	}
	bp = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if bp <= 0 {
		goto c
	}
	ak = 0
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(i+ak<<3)+40))
	t = 0
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(l4+t<<2)))
	if c8 < 0 {
		goto aJ
	}
aK:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = da + t*12
	if bq != 0 {
		goto aL
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(br)+10)))
	if de&1 != 0 {
		goto j
	}
k:
	bu = t + 1
	if bu != bp {
		t = bu
		goto aI
	}
	bv = ak + 1
	if bv != bo {
		ak = bv
		goto aH
	}
c:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bB != 0 {
		i = bB
		goto aG
	}
	l = e
	goto d
aM:
	ai = bg
	goto f
n:
	bm = bj - 1
	if bm != 0 {
		bi = F
		bj = bm
		goto F
	}
	goto aM
H:
	if ah != 0 {
		goto I
	}
	ai = F
	goto f
j:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if df != 0 {
		goto l
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	if dg&8 != 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if dh != 0 {
		goto l
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if di == 0 {
		goto c
	}
l:
	dj = Fn20620(m, l0, l1, i, e+12, e+8)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 0 {
		goto aN
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn19876(m, dm, 56)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if j != 0 {
		goto aO
	}
aP:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k == 0 {
		goto c
	}
	if b == 0 {
		goto t
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(dB) <= uint32(k) {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(dC) <= uint32(k) {
		goto aQ
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(k) < uint32(dE) {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k
	goto c
aJ:
	if l5 == 0 {
		goto k
	}
	c9 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if t != c9 {
		goto k
	}
	goto aK
aL:
	db = *(*int32)(unsafe.Add(a, uint32(br)))
	al = db
	am = bq
aR:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if an == bs {
		goto aS
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[228]))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[228]))))
	if dc != dd {
		goto k
	}
aT:
	bt = 1
	al = al + bt
	am = am + bt
	goto aR
aS:
	if an != 0 {
		goto aT
	}
	goto j
aN:
	if at == 0 {
		l = e
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if dl == 0 {
		goto c
	}
	l = e
	goto d
aO:
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	q = 0
	*(*int64)(unsafe.Add(a, uint32(j+32))) = q
	*(*int64)(unsafe.Add(a, uint32(j+40))) = q
	*(*int64)(unsafe.Add(a, uint32(j+48))) = q
	bw = j + 24
	*(*int64)(unsafe.Add(a, uint32(bw))) = q
	bx = j + 16
	*(*int64)(unsafe.Add(a, uint32(bx))) = q
	ao = j + 8
	*(*int64)(unsafe.Add(a, uint32(ao))) = q
	by = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = G
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = do
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = by + bz
	dp = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = dp + bz
	if l3 != 0 {
		goto aU
	}
aV:
	if l2 == 0 {
		goto m
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.B2i32(l4 != 0))+25)))
	dS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	du = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn20774(m, l0, j, l1, du, i, dv, l2, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if dx != 0 {
		goto m
	}
	if base.I32_wrap_i64(int64(uint64(dS&34359738368)>>35))|base.B2i32(dt&253 != 8) == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bA != 0 {
		goto aW
	}
	ap = l0
aX:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+27)))
	dz = dy | 2
	*(*uint16)(unsafe.Add(a, uint32(ap)+27)) = uint16(dz)
m:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	Fn20319(m, b, j)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto aP
aU:
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn20774(m, l0, j, l1, dq, i, dr, l3, -1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aV
aW:
	ap = bA
	goto aX
t:
	dI = *(*int32)(unsafe.Add(a, _consts[232]))
	if dI != 0 {
		goto aY
	}
aZ:
	dQ = *(*int32)(unsafe.Add(a, _consts[233]))
	m.T0[dQ].(func(*base.Module, int32))(m, k)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto c
u:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if dG == 0 {
		goto t
	}
	Fn19856(m, b, k)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto c
aQ:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(k))) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k
	goto c
aY:
	dJ = *(*int32)(unsafe.Add(a, _consts[234]))
	dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = 25702016
	dN = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, _consts[235])) = dN - dK
	dO = 25702052
	dP = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, _consts[236])) = dP - 1
	goto aZ
}
func Fn20725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var au, j, bo, Y, av, k, f, aw, d, ax, bp, g, b, bq, ay, az int32
	var aA, br, aB, aC, Z, bs, bt, bu, bv, l, aD, aE, n, bw, aa, bx int32
	var by, bz, o, ab, bA, D, p, aF, ac, bB, bC, bD, bE, aG, aH, ad int32
	var bF, bG, bH, bI, q, aI, aJ, aK, E, bJ, aL, bK, bL, bM, F, aM int32
	var G, bN, aN, bO, bP, bQ, H, I, J, aO, ae, bR, bS, bT, bU, r int32
	var bV, bW, bX, bY, K, bZ, b0, c, aP, b1, aQ, b2, b3, b4, aR, e int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, af, aS, co, cp, cq, cr, aT, aU, aV, cs, ct, L, cu int32
	var ag, N, ah, cv, aW, cw, cx, cy, aX, cz, cA, aY, O, s, cB, cC int32
	var cD, cE, t, aZ, cF, a0, P, cG, Q, ai, cH, cI, cJ, cK, u, a1 int32
	var a2, aj, cL, a3, cM, cN, cO, R, a4, ak, cP, cQ, cR, cS, v, a5 int32
	var cT, cU, cV, cW, a6, a7, w, cX, al, cY, cZ, c0, x, c1, c2, c3 int32
	var c4, a8, am, S, a9, i, c5, c6, c7, c8, y, ba, an, c9, bb, da int32
	var db, dc, T, bc, bd, U, dd, de, df, dg, z, ao, ap, dh, be, di int32
	var dj, dk, V, W, dl, A, B, bf, aq, dm, dn, do, dp, bg, bh, ar int32
	var dq, dr, ds, dt, C, X, du, as, bi, bj, bk, at, dv, dw, dx, dy int32
	var h, dz, dA, bl, dB, bm, dC, dD, dE, bn int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bt, bx, bG, bS, cg, ci, cC, cI, cM, cQ, cY, c6, da, di, dr, dw
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Y = bo & 1
	av = base.B2i32(Y == 0)
	k = j + (l5 + av)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l6 != 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aw + k
	d = aw + 1
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ax != 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = bp
n:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ay = 1
	az = bq - ay
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = az
	if l4 != 0 {
		goto o
	}
	aA = ay
p:
	Fn20549(m, l0, au, d, l4, aA)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	aB = d + j
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bs <= Z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = bv + Z*20
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l))) = 128
e:
	if l5 <= 0 {
		goto c
	}
	if l6 != 0 {
		goto c
	}
	aE = av + j + d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+112))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if bw <= aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = aa + 1
	bz = *(*int32)(unsafe.Add(a, uint32(n)+104))
	o = bz + aa*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(o))) = 81
c:
	ab = 0
	if ab < f {
		goto s
	}
	am = ab
t:
	if g == 0 {
		W = ab
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a9 = S + 4
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c5 <= S {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = c8 + S*20
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y))) = 62
v:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c9 <= an {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an + 1
	dc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = dc + an*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(T))) = 32
x:
	bc = j - f
	bd = d + f
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dd <= U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	dg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = dg + U*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z))) = 64809
	ao = U
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dh <= ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = dk + ap*20
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(V))) = 132
	W = ao
f:
	if am != 0 {
		X = am
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = dl + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aq != 0 {
		goto B
	}
C:
	bg = k - bf
	bh = bf + d
	ar = *(*int32)(unsafe.Add(a, uint32(B)+108))
	dq = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if dq <= ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B)+108)) = ar + 1
	dt = *(*int32)(unsafe.Add(a, uint32(B)+104))
	C = dt + ar*20
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(C))) = 99
	X = A
g:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if du&1 != 0 {
		goto E
	}
	as = 140
F:
	bi = k - f
	bj = d + f
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dv <= at {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 1
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = dy + at*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bk
	dz = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(dz)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(as)
	dA = 253
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(dA)
H:
	if W == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if bl == 0 {
		goto I
	}
	bm = bl
J:
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+87)))
	if dD != 0 {
		goto K
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = dE + W*20
L:
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
h:
	return
k:
	d = l3 - l6
	goto l
m:
	g = ax + 1
	goto n
o:
	aA = 5
	goto p
a:
	return
q:
	bt = Fn20060(m, b, 128, aC, aB, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
r:
	bx = Fn20060(m, n, 81, l3, aE, l5)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto c
s:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	D = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ac != 0 {
		goto M
	}
N:
	aG = k - aF
	aH = aF + d
	ad = *(*int32)(unsafe.Add(a, uint32(p)+108))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+112))
	if bF <= ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = ad + 1
	bI = *(*int32)(unsafe.Add(a, uint32(p)+104))
	q = bI + ad*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(q))) = 99
P:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aI + aJ
	if Y == 0 {
		goto Q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bN <= G {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = bQ + G*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(H))) = 122
	I = G
d:
	J = aJ + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bR <= ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = bU + ae*20
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(r))) = 92
T:
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if bW == 0 {
		goto U
	}
	K = 25702520
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+87)))
	if b0 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k - aI
	c = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if aP != 0 {
		goto W
	}
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+87)))
	if b2 != 0 {
		goto Y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = cm + cn*20
	aS = af - 19
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if co != 0 {
		goto Z
	}
	cq = 247
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(af-4))) = c
b:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = aU - f
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	L = Fn20567(m, cr, aV, cs-ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aU <= f {
		goto i
	}
	if L == 0 {
		goto i
	}
	ag = 0
	N = aT + f<<4 + 8
	ah = L + 20
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	aW = Fn20086(m, l0, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if aW != 0 {
		goto ab
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	aX = cy
ac:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX
	cz = *(*int32)(unsafe.Add(a, uint32(L)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(N+8))))
	*(*uint8)(unsafe.Add(a, uint32(cz+ag))) = uint8(cA)
	aY = ag + 1
	if aV != aY {
		ag = aY
		N = N + 16
		ah = ah + 4
		goto aa
	}
i:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = L
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	s = O + 1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cB <= O {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	cE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = cE + O*20
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = 14
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = 1
	P = cF - a0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = P
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = cG + a0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cH <= ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai + 1
	cK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = cK + ai*20
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(u))) = 10
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cL <= aj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj + 1
	cO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = cO + aj*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(R))) = 148
ai:
	if g == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cP <= ak {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak + 1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = cS + ak*20
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v))) = 17
j:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+87)))
	if cV != 0 {
		goto ak
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a6 = cW + I*20
al:
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cT
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+112))
	al = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if cX <= al {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w)+108)) = al + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+104))
	x = c0 + al*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = 81
an:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+87)))
	if c3 != 0 {
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a8 = c4 + O*20
ap:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = c1
	am = D
	goto t
M:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	Fn20549(m, l0, bB, bC, 0, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto N
O:
	bG = Fn20060(m, p, 99, aH, aG, D)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto P
Q:
	aK = d + j
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bJ <= E) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
		bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
		F = bM + E*20
		*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(F)+4)) = aK
		*(*int32)(unsafe.Add(a, uint32(F))) = 17
		I = E
		goto d
	}
	aL = 0
	bK = Fn20060(m, b, 17, aK, aL, aL)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	I = bK
	goto d
R:
	aN = 0
	bO = Fn20060(m, b, 122, aM, aN, aN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	I = bO
	goto d
S:
	bS = Fn20060(m, b, 92, J, d, aO)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto T
U:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = bX + bY*20
	goto V
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryFill(m, b1, int32(0), aP)
	goto X
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ)+528))
	if b3 != 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(b5) <= uint32(c) {
		goto aq
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(b6) <= uint32(c) {
		goto ar
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if !(uint32(c) < uint32(b8)) {
		b9 = *(*int32)(unsafe.Add(a, uint32(e)+336))
		*(*int32)(unsafe.Add(a, uint32(c))) = b9
		*(*int32)(unsafe.Add(a, uint32(e)+336)) = c
		goto b
	}
aq:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if ca != 0 {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, _consts[232]))
	if cc != 0 {
		goto at
	}
au:
	ck = *(*int32)(unsafe.Add(a, _consts[233]))
	m.T0[ck].(func(*base.Module, int32))(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
ar:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = c
	goto b
as:
	Fn19856(m, e, c)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
at:
	cd = *(*int32)(unsafe.Add(a, _consts[234]))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 25702016
	ch = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, _consts[235])) = ch - ce
	ci = 25702052
	cj = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, _consts[236])) = cj - 1
	goto au
Z:
	Fn20051(m, b, af-20, c, -9)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
ab:
	aX = aW
	goto ac
ad:
	cC = Fn20060(m, b, 14, s, 0, s)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto ae
af:
	cI = Fn20060(m, b, 10, Q, P, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto ag
ah:
	a3 = 0
	cM = Fn20060(m, b, 148, a2, a3, a3)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto ai
aj:
	cQ = Fn20060(m, b, 17, g, a4, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto j
ak:
	a6 = 25702520
	goto al
am:
	cY = Fn20060(m, w, 81, d, J, a7)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto an
ao:
	a8 = 25702520
	goto ap
u:
	c6 = Fn20060(m, b, 62, g, a9, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto v
w:
	bb = 0
	da = Fn20060(m, b, 32, i, bb, bb)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto x
y:
	de = Fn20049(m, b, 41, i, 0, bd, bc)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ao = de
	goto z
A:
	be = 0
	di = Fn20060(m, b, 132, i, be, be)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	W = ao
	goto f
B:
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	Fn20549(m, l0, dm, dn, 0, do)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto C
D:
	dr = Fn20060(m, B, 99, bh, bg, A)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	X = A
	goto g
E:
	as = 141
	goto F
G:
	dw = Fn20049(m, b, as, bk, X, bj, bi)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto H
I:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bm = dB
	goto J
K:
	bn = 25702520
	goto L
}
func Fn22871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, c1, b, c2, c3, c4, c5, c6, aZ, c7, a0, o, d, G, a1, H int32
	var I, J, K, a2, L, a3, N, a4, a5, a6, a7, x, a8, a9, ba, bb int32
	var c8, bc, O, bd, p, c9, P, c, da, db, dc, dd, de, df, dg, dh int32
	var be, di, bf, q, e, Q, bg, R, S, T, U, bh, V, bi, W, bj int32
	var bk, bl, bm, y, bn, bo, bp, bq, dj, br, X, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, bs, du, bt, r, f, Y, bu, Z, aa, ab, ac int32
	var bv, ad, bw, ae, bx, by, bz, bA, z, bB, bC, bD, bE, dv, bF, af int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, bG, dH, bH, s, g int32
	var ag, bI, ah, ai, aj, ak, bJ, al, bK, am, bL, bM, bN, bO, A, bP int32
	var bQ, bR, bS, dI, bT, an, dJ, dK, dL, bU, t, h, ao, bV, ap, aq int32
	var ar, as, bW, at, bX, au, bY, bZ, b0, b1, B, b2, b3, b4, b5, dM int32
	var b6, dN, av, aw, dO, b7, dP, dQ, dR, dS, ax, b8, dT, b9, ca, ay int32
	var cb, dU, dV, dW, dX, cc, cd, dY, az, ce, dZ, cf, d0, i, j, d1 int32
	var d2, d3, cg, d4, ch, u, k, aA, ci, aB, aC, aD, aE, cj, aF, ck int32
	var aG, cl, cm, cn, co, C, cp, cq, cr, cs, d5, ct, aH, d6, d7, d8 int32
	var cu, cv, cw, cx, cy, d9, cz, v, l, aI, cA, aJ, aK, aL, aM, cB int32
	var aN, cC, aO, cD, cE, cF, cG, D, cH, cI, cJ, cK, ea, cL, eb, cM int32
	var aP, ec, E, ed, ee, ef, eg, eh, ei, ej, ek, cN, el, cO, w, n int32
	var aQ, cP, aR, aS, aT, aU, cQ, aV, cR, aW, cS, cT, cU, cV, F, cW int32
	var cX, cY, cZ, em, c0, aX, en, eo, ep int32
	aY = 0
	c1 = m.G0
	b = c1 - 16
	m.G0 = b
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aY < c2 {
		goto d
	}
	if 24 <= uint32(l1) {
		goto f
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if c3&8 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if aZ == 127 {
		goto i
	}
	O = aZ
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+121)) = uint8(O)
	bd = 1
	p = O + bd
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(p)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	P = c9 & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(P)
	c = l0 + 100
	switch l1 - bd {
	case 0, 18:
		goto k
	case 1:
		goto e
	case 2, 3:
		goto l
	default:
	case 7:
		goto m
	case 16:
		goto n
	}
o:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	ef = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if eh&8 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0+4+l1<<2))) = ef
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if cN == 127 {
		goto r
	}
	aX = cN
s:
	en = aX + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(en)
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(aX)
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ep = eo & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ep)
d:
	m.G0 = b + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+128))
	m.T0[c5].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	c6 = m.ExcPending
	if c6 == 0 {
		goto h
	}
a:
	return
i:
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(c7)
	a0 = aY
t:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	G = 127
	a1 = -1
u:
	H = l0 + d
	I = int32(*(*int8)(unsafe.Add(a, uint32(H+102))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(H+101))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(H+100))))
	a2 = base.B2i32(o < K) & base.B2i32(K < G)
	if a2 != 0 {
		goto v
	}
	L = G
w:
	a3 = base.B2i32(o < J) & base.B2i32(J < L)
	if a3 != 0 {
		goto x
	}
	N = L
y:
	a4 = base.B2i32(o < I) & base.B2i32(I < N)
	if a4 != 0 {
		goto z
	}
	a5 = N
A:
	if a2 != 0 {
		goto B
	}
	a6 = a1
C:
	if a3 != 0 {
		goto D
	}
	a7 = a6
E:
	if a4 != 0 {
		goto F
	}
	x = a7
G:
	a8 = d + 3
	if a8 != 24 {
		d = a8
		G = a5
		a1 = x
		goto u
	}
	if x < 0 {
		bc = o
		goto H
	}
	a9 = 1
	ba = o + a9
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(x+(l0+100)))) = uint8(ba)
	bb = a0 + a9
	if bb != 24 {
		a0 = bb
		goto t
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bc = c8
H:
	O = bc + 1
	goto j
v:
	L = K
	goto w
x:
	N = J
	goto y
z:
	a5 = I
	goto A
B:
	a6 = d
	goto C
D:
	a7 = d + 1
	goto E
F:
	x = d + 2
	goto G
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(E)
	goto o
l:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	cu = int32(uint32(d8)>>3) & 15
	if l2 != 0 {
		goto I
	}
	cy = cu
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cy
	if p&255 == 127 {
		goto K
	}
	cM = P
	aP = p
L:
	*(*uint8)(unsafe.Add(a, uint32(l0)+107)) = uint8(aP)
	ec = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ec)
	E = cM
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	if p&255 == 127 {
		goto M
	}
	av = P
	aw = p
N:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(aw)
	dO = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dO)
	b7 = 0
	dP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b7 < dP {
		i = av
		j = b7
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+124))
	m.T0[dR].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	b8 = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b8 < dT {
		i = ax
		j = b8
		goto b
	}
	if ax&20 == 4 {
		goto O
	}
	b9 = -12
P:
	ca = b9 & ax
	ay = ca | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ay)
	cb = 0
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cb < dU {
		i = ay
		j = cb
		goto b
	}
	if ca&2 == 0 {
		goto Q
	}
	cf = ay
R:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = cf
	j = d0
b:
	if i&8 != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if cg == 127 {
		goto U
	}
	aH = cg
V:
	*(*uint8)(unsafe.Add(a, uint32(l0)+107)) = uint8(aH)
	d6 = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(d6)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	E = d7 & -12
	goto c
e:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	dB = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, l0, 5)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if dD&8 != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dB
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if bG == 127 {
		goto Y
	}
	an = bG
Z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(an)
	dJ = an + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	E = dK & -12
	goto c
n:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	do = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if dq&8 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = do
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if bs == 127 {
		goto ac
	}
	af = bs
ad:
	*(*uint8)(unsafe.Add(a, uint32(l0)+103)) = uint8(af)
	dw = af + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	dy = dx & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dy)
	goto e
k:
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+72))
	dc = m.T0[db].(func(*base.Module, int32, int32) int32)(m, l0, 6)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if de&8 != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dc
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if be == 127 {
		goto ag
	}
	X = be
ah:
	*(*uint8)(unsafe.Add(a, uint32(l0)+106)) = uint8(X)
	dk = X + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	E = dl & -12
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+128))
	m.T0[dg].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto af
ag:
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(di)
	bf = 0
ai:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	e = 0
	Q = 127
	bg = -1
aj:
	R = l0 + e
	S = int32(*(*int8)(unsafe.Add(a, uint32(R+102))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(R+101))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(R+100))))
	bh = base.B2i32(q < U) & base.B2i32(U < Q)
	if bh != 0 {
		goto ak
	}
	V = Q
al:
	bi = base.B2i32(q < T) & base.B2i32(T < V)
	if bi != 0 {
		goto am
	}
	W = V
an:
	bj = base.B2i32(q < S) & base.B2i32(S < W)
	if bj != 0 {
		goto ao
	}
	bk = W
ap:
	if bh != 0 {
		goto aq
	}
	bl = bg
ar:
	if bi != 0 {
		goto as
	}
	bm = bl
at:
	if bj != 0 {
		goto au
	}
	y = bm
av:
	bn = e + 3
	if bn != 24 {
		e = bn
		Q = bk
		bg = y
		goto aj
	}
	if y < 0 {
		br = q
		goto aw
	}
	bo = 1
	bp = q + bo
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(y+c))) = uint8(bp)
	bq = bf + bo
	if bq != 24 {
		bf = bq
		goto ai
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	br = dj
aw:
	X = br + 1
	goto ah
ak:
	V = U
	goto al
am:
	W = T
	goto an
ao:
	bk = S
	goto ap
aq:
	bl = e
	goto ar
as:
	bm = e + 1
	goto at
au:
	y = e + 2
	goto av
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+128))
	m.T0[ds].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ab
ac:
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(du)
	bt = 0
ax:
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	f = 0
	Y = 127
	bu = -1
ay:
	Z = l0 + f
	aa = int32(*(*int8)(unsafe.Add(a, uint32(Z+102))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(Z+101))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(Z+100))))
	bv = base.B2i32(r < ac) & base.B2i32(ac < Y)
	if bv != 0 {
		goto az
	}
	ad = Y
aA:
	bw = base.B2i32(r < ab) & base.B2i32(ab < ad)
	if bw != 0 {
		goto aB
	}
	ae = ad
aC:
	bx = base.B2i32(r < aa) & base.B2i32(aa < ae)
	if bx != 0 {
		goto aD
	}
	by = ae
aE:
	if bv != 0 {
		goto aF
	}
	bz = bu
aG:
	if bw != 0 {
		goto aH
	}
	bA = bz
aI:
	if bx != 0 {
		goto aJ
	}
	z = bA
aK:
	bB = f + 3
	if bB != 24 {
		f = bB
		Y = by
		bu = z
		goto ay
	}
	if z < 0 {
		bF = r
		goto aL
	}
	bC = 1
	bD = r + bC
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(z+c))) = uint8(bD)
	bE = bt + bC
	if bE != 24 {
		bt = bE
		goto ax
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bF = dv
aL:
	af = bF + 1
	goto ad
az:
	ad = ac
	goto aA
aB:
	ae = ab
	goto aC
aD:
	by = aa
	goto aE
aF:
	bz = f
	goto aG
aH:
	bA = f + 1
	goto aI
aJ:
	z = f + 2
	goto aK
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+128))
	m.T0[dF].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto X
Y:
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dH)
	bH = 0
aM:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	g = 0
	ag = 127
	bI = -1
aN:
	ah = l0 + g
	ai = int32(*(*int8)(unsafe.Add(a, uint32(ah+102))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(ah+101))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(ah+100))))
	bJ = base.B2i32(s < ak) & base.B2i32(ak < ag)
	if bJ != 0 {
		goto aO
	}
	al = ag
aP:
	bK = base.B2i32(s < aj) & base.B2i32(aj < al)
	if bK != 0 {
		goto aQ
	}
	am = al
aR:
	bL = base.B2i32(s < ai) & base.B2i32(ai < am)
	if bL != 0 {
		goto aS
	}
	bM = am
aT:
	if bJ != 0 {
		goto aU
	}
	bN = bI
aV:
	if bK != 0 {
		goto aW
	}
	bO = bN
aX:
	if bL != 0 {
		goto aY
	}
	A = bO
aZ:
	bP = g + 3
	if bP != 24 {
		g = bP
		ag = bM
		bI = A
		goto aN
	}
	if A < 0 {
		bT = s
		goto a0
	}
	bQ = 1
	bR = s + bQ
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(A+c))) = uint8(bR)
	bS = bH + bQ
	if bS != 24 {
		bH = bS
		goto aM
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bT = dI
a0:
	an = bT + 1
	goto Z
aO:
	al = ak
	goto aP
aQ:
	am = aj
	goto aR
aS:
	bM = ai
	goto aT
aU:
	bN = g
	goto aV
aW:
	bO = g + 1
	goto aX
aY:
	A = g + 2
	goto aZ
M:
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dL)
	bU = 0
a1:
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	h = 0
	ao = 127
	bV = -1
a2:
	ap = l0 + h
	aq = int32(*(*int8)(unsafe.Add(a, uint32(ap+102))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(ap+101))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(ap+100))))
	bW = base.B2i32(t < as) & base.B2i32(as < ao)
	if bW != 0 {
		goto a3
	}
	at = ao
a4:
	bX = base.B2i32(t < ar) & base.B2i32(ar < at)
	if bX != 0 {
		goto a5
	}
	au = at
a6:
	bY = base.B2i32(t < aq) & base.B2i32(aq < au)
	if bY != 0 {
		goto a7
	}
	bZ = au
a8:
	if bW != 0 {
		goto a9
	}
	b0 = bV
ba:
	if bX != 0 {
		goto bb
	}
	b1 = b0
bc:
	if bY != 0 {
		goto bd
	}
	B = b1
be:
	b2 = h + 3
	if b2 != 24 {
		h = b2
		ao = bZ
		bV = B
		goto a2
	}
	if B < 0 {
		b6 = t
		goto bf
	}
	b3 = 1
	b4 = t + b3
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(B+c))) = uint8(b4)
	b5 = bU + b3
	if b5 != 24 {
		bU = b5
		goto a1
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	b6 = dM
bf:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	av = dN & -12
	aw = b6 + 1
	goto N
a3:
	at = as
	goto a4
a5:
	au = ar
	goto a6
a7:
	bZ = aq
	goto a8
a9:
	b0 = h
	goto ba
bb:
	b1 = h + 1
	goto bc
bd:
	B = h + 2
	goto be
O:
	b9 = -10
	goto P
Q:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+128))
	m.T0[dW].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	cd = 0
	dY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cd < dY {
		i = cc
		j = cd
		goto b
	}
	az = cc | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(az)
	ce = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ce < dZ {
		i = az
		j = ce
		goto b
	}
	cf = az
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+128))
	m.T0[d2].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto T
U:
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(d4)
	ch = 0
bg:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	k = 0
	aA = 127
	ci = -1
bh:
	aB = l0 + k
	aC = int32(*(*int8)(unsafe.Add(a, uint32(aB+102))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(aB+101))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(aB+100))))
	cj = base.B2i32(u < aE) & base.B2i32(aE < aA)
	if cj != 0 {
		goto bi
	}
	aF = aA
bj:
	ck = base.B2i32(u < aD) & base.B2i32(aD < aF)
	if ck != 0 {
		goto bk
	}
	aG = aF
bl:
	cl = base.B2i32(u < aC) & base.B2i32(aC < aG)
	if cl != 0 {
		goto bm
	}
	cm = aG
bn:
	if cj != 0 {
		goto bo
	}
	cn = ci
bp:
	if ck != 0 {
		goto bq
	}
	co = cn
br:
	if cl != 0 {
		goto bs
	}
	C = co
bt:
	cp = k + 3
	if cp != 24 {
		k = cp
		aA = cm
		ci = C
		goto bh
	}
	if C < 0 {
		ct = u
		goto bu
	}
	cq = 1
	cr = u + cq
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(C+c))) = uint8(cr)
	cs = ch + cq
	if cs != 24 {
		ch = cs
		goto bg
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ct = d5
bu:
	aH = ct + 1
	goto V
bi:
	aF = aE
	goto bj
bk:
	aG = aD
	goto bl
bm:
	cm = aC
	goto bn
bo:
	cn = k
	goto bp
bq:
	co = k + 1
	goto br
bs:
	C = k + 2
	goto bt
I:
	cv = 7
	cw = base.I32_rem_u_s(cu+6, cv)
	if cw != 0 {
		goto bv
	}
	cx = cv
bw:
	cy = cx
	goto J
bv:
	cx = cw
	goto bw
K:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(d9)
	cz = 0
bx:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	l = 0
	aI = 127
	cA = -1
by:
	aJ = l0 + l
	aK = int32(*(*int8)(unsafe.Add(a, uint32(aJ+102))))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(aJ+101))))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(aJ+100))))
	cB = base.B2i32(v < aM) & base.B2i32(aM < aI)
	if cB != 0 {
		goto bz
	}
	aN = aI
bA:
	cC = base.B2i32(v < aL) & base.B2i32(aL < aN)
	if cC != 0 {
		goto bB
	}
	aO = aN
bC:
	cD = base.B2i32(v < aK) & base.B2i32(aK < aO)
	if cD != 0 {
		goto bD
	}
	cE = aO
bE:
	if cB != 0 {
		goto bF
	}
	cF = cA
bG:
	if cC != 0 {
		goto bH
	}
	cG = cF
bI:
	if cD != 0 {
		goto bJ
	}
	D = cG
bK:
	cH = l + 3
	if cH != 24 {
		l = cH
		aI = cE
		cA = D
		goto by
	}
	if D < 0 {
		cL = v
		goto bL
	}
	cI = 1
	cJ = v + cI
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cJ)
	*(*uint8)(unsafe.Add(a, uint32(D+c))) = uint8(cJ)
	cK = cz + cI
	if cK != 24 {
		cz = cK
		goto bx
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	cL = ea
bL:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	cM = eb & -12
	aP = cL + 1
	goto L
bz:
	aN = aM
	goto bA
bB:
	aO = aL
	goto bC
bD:
	cE = aK
	goto bE
bF:
	cF = l
	goto bG
bH:
	cG = l + 1
	goto bI
bJ:
	D = l + 2
	goto bK
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+128))
	m.T0[ej].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto q
r:
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(el)
	cO = 0
bM:
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	n = 0
	aQ = 127
	cP = -1
bN:
	aR = l0 + n
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR+102))))
	aT = int32(*(*int8)(unsafe.Add(a, uint32(aR+101))))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(aR+100))))
	cQ = base.B2i32(w < aU) & base.B2i32(aU < aQ)
	if cQ != 0 {
		goto bO
	}
	aV = aQ
bP:
	cR = base.B2i32(w < aT) & base.B2i32(aT < aV)
	if cR != 0 {
		goto bQ
	}
	aW = aV
bR:
	cS = base.B2i32(w < aS) & base.B2i32(aS < aW)
	if cS != 0 {
		goto bS
	}
	cT = aW
bT:
	if cQ != 0 {
		goto bU
	}
	cU = cP
bV:
	if cR != 0 {
		goto bW
	}
	cV = cU
bX:
	if cS != 0 {
		goto bY
	}
	F = cV
bZ:
	cW = n + 3
	if cW != 24 {
		n = cW
		aQ = cT
		cP = F
		goto bN
	}
	if F < 0 {
		c0 = w
		goto b0
	}
	cX = 1
	cY = w + cX
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(F+c))) = uint8(cY)
	cZ = cO + cX
	if cZ != 24 {
		cO = cZ
		goto bM
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	c0 = em
b0:
	aX = c0 + 1
	goto s
bO:
	aV = aU
	goto bP
bQ:
	aW = aT
	goto bR
bS:
	cT = aS
	goto bT
bU:
	cU = n
	goto bV
bW:
	cV = n + 1
	goto bX
bY:
	F = n + 2
	goto bZ
}
func Fn23544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, P, B, as, Q, at, c, R, S, bi, bj, bk, b, bl, C, au int32
	var o, T, bm, bn, l, bo, av, aw, ax, D, U, bp, bq, ay, az, h int32
	var aA, aB, i, V, W, br, p, X, bs, bt, bu, aC, bv, q, Y, Z int32
	var aD, bw, bx, by, aE, aF, aa, bz, r, ab, bA, bB, bC, aG, u, E int32
	var bD, s, ac, aH, bE, bF, bG, aI, ad, ae, aJ, aK, aL, F, G, aM int32
	var d, e, f, bH, bI, af, v, t, aN, aO, H, aP, aQ, w, x, j int32
	var bJ, I, aR, g, aS, aT, bK, bL, bM, J, ag, bN, aU, bO, K, ah int32
	var ai, bP, bQ, aV, aW, aj, bR, aX, bS, y, bT, L, bU, aY, aZ, bV int32
	var a0, bW, bX, bY, bZ, b0, b1, a1, a2, k, b2, b3, a3, a4, b4, a5 int32
	var ak, b5, a6, b6, al, a7, am, an, ao, b7, b8, a8, a9, b9, ap, ca int32
	var cb, cc, cd, ce, ba, z, cf, N, cg, bb, bc, ch, bd, ci, cj, ck int32
	var cl, cm, be, aq, A, cn, co, cp, cq, cr, bf, cs, ct, bg, O, ar int64
	var cu, cv, cw, bh int64
	n = base.B2i32(3 < uint32(l2))
H:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = l1 - P
	if l1 < B {
		goto I
	}
	as = B
J:
	if 0 < P {
		goto K
	}
	Q = B
L:
	if B < l1 {
		goto M
	}
	at = Q
N:
	if P < 0 {
		goto O
	}
	c = Q
P:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 1 {
		goto Q
	}
	if 15 < uint32(c) {
		b = 0
		goto g
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	b = base.I32_wrap_i64(int64(uint64(cl)>>(uint(base.I64_extend_i32_u(c<<2))%64))) & 15
g:
	if 0 < c {
		goto s
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if bl != 0 {
		goto s
	}
	if l3 == 0 {
		goto d
	}
	switch b {
	case 0, 5:
		goto d
	default:
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto d
	}
	au = c - 1
	if c <= au {
		goto R
	}
	o = au
S:
	if R != 0 {
		goto T
	}
	if 15 < uint32(o) {
		l = 0
		goto h
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	l = base.I32_wrap_i64(int64(uint64(cm)>>(uint(base.I64_extend_i32_u(o<<2))%64))) & 15
h:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if bo == 0 {
		goto U
	}
	az = c - 2
	if c <= az {
		goto V
	}
	h = az
W:
	aA = 0
	aB = C - 14
	if aB < aA {
		goto X
	}
	i = aB
Y:
	switch l & 255 {
	case 0:
		goto Z
	default:
	case 4:
		goto aa
	case 5:
		goto ab
	case 9:
		goto ac
	}
	if l3 == 0 {
		goto i
	}
	switch b - 2 {
	case 0, 5:
		goto i
	default:
	}
j:
	ad = 1
	ae = 0
	if base.I32_extend8_s(b) < 2 {
		goto ad
	}
	if uint32(b) < 5 {
		goto ae
	}
	if uint32(b) < 7 {
		goto af
	}
	aJ = 3
ag:
	d = aJ
	e = ad
	f = ae
a:
	if e == 0 {
		goto t
	}
	if f != 0 {
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bH-14 <= o {
		goto ah
	}
t:
	Fn23567(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	goto H
d:
	return
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bJ {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aR = 0
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto l
	case 3:
		g = aR
		goto b
	case 4:
		goto ak
	case 5:
		goto al
	case 6:
		goto am
	default:
	case 8:
		goto an
	case 9:
		goto ao
	case 10:
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65809
	return
u:
	w = aP
	x = b
	j = aQ
	goto k
q:
	w = base.B2i32(b == 7) & base.B2i32(H == 3)
	x = b
	j = H
	goto k
r:
	aN = 1
	if uint32((b-8)&255) < 250 {
		aP = aN
		aQ = t
		goto u
	}
	aO = 2
	if b != aO {
		H = t
		goto q
	}
	if t != 3 {
		w = aN
		x = aO
		j = t
		goto k
	}
	H = t
	goto q
e:
	if l3 != 0 {
		t = v
		goto r
	}
	aP = base.B2i32(b&1 == 0)
	aQ = v
	goto u
v:
	v = 2
	goto e
ah:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(af)
	if af < c {
		v = d
		goto e
	}
	if l3 == 0 {
		goto d
	}
	switch b {
	case 0, 5:
		goto d
	default:
		t = d
		goto r
	}
I:
	as = -2147483648
	goto J
K:
	Q = as
	goto L
M:
	at = 2147483647
	goto N
O:
	c = at
	goto P
Q:
	S = 0
	if c < S {
		b = S
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bi <= c {
		b = S
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+c))))
	b = bk
	goto g
R:
	o = -2147483648
	goto S
T:
	T = 0
	if o < T {
		l = T
		goto h
	}
	if C <= o {
		l = T
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+o))))
	l = bn
	goto h
U:
	if l3 == 0 {
		goto w
	}
	switch b - 2 {
	case 0, 5:
		goto w
	default:
	}
	if base.I32_extend8_s(b) < 2 {
		goto aq
	}
	if uint32(b) < 5 {
		H = 3
		goto q
	}
	if uint32(b) < 7 {
		goto ar
	}
	av = 3
as:
	t = av
	goto r
w:
	if base.I32_extend8_s(l) < 5 {
		v = 1
		goto e
	}
	aw = 3
	if l&255 != 5 {
		v = aw
		goto e
	}
	ax = c - 2
	if c <= ax {
		goto at
	}
	D = ax
au:
	if D < 0 {
		goto v
	}
	be = base.I64_extend_i32_u(D)
	U = D
	aq = be << 2
	A = be
av:
	if R != 0 {
		goto aw
	}
	if 15 < uint64(A) {
		goto x
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ay = base.I32_wrap_i64(int64(uint64(cn)>>(uint(aq)%64))) & 15
ax:
	if ay&255 != 0 {
		v = aw
		goto e
	}
x:
	if 0 < A {
		U = U - 1
		aq = aq - 4
		A = A - 1
		goto av
	}
	goto v
aq:
	w = 1
	x = b
	j = 1
	goto k
ar:
	av = 1
	goto as
at:
	D = -2147483648
	goto au
aw:
	if base.I64_extend_i32_s(C) <= A {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+U))))
	ay = bq
	goto ax
V:
	h = -2147483648
	goto W
X:
	i = aA
	goto Y
y:
	d = 2
	e = 1
	f = n
	goto a
z:
	aM = 1
	d = aM
	e = aM
	f = 0
	goto a
m:
	d = F
	e = G
	f = 0
	goto a
i:
	aK = 1
	if base.I32_extend8_s(l) < 5 {
		goto ay
	}
	aL = 3
az:
	F = aL
	G = aK
	goto m
ac:
	if l3 == 0 {
		goto A
	}
	switch b - 2 {
	case 0, 5:
		goto i
	default:
		goto j
	case 2, 7:
		goto A
	}
ab:
	if l3 == 0 {
		goto B
	}
	switch b - 2 {
	case 0, 5:
		goto B
	default:
		goto j
	}
aa:
	if l3 == 0 {
		goto C
	}
	switch b - 2 {
	case 0, 5:
		goto C
	default:
		goto j
	}
Z:
	if l3 == 0 {
		goto aA
	}
	switch b {
	case 0, 5:
	default:
		goto j
	case 2, 7:
		goto i
	}
aA:
	V = 1
	W = 0
	if h < i {
		goto aB
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	p = h
	X = h << 2
aC:
	if br&1 != 0 {
		goto aD
	}
	if 15 < uint32(p) {
		goto n
	}
	co = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aC = base.I32_wrap_i64(int64(uint64(co)>>(uint(base.I64_extend_i32_u(X))%64))) & 15
aE:
	if aC&255 == 0 {
		goto n
	}
	d = V
	e = 1
	f = W
	goto a
aB:
	d = V
	e = n
	f = W
	goto a
aF:
	d = V
	e = n
	f = W
	goto a
n:
	if i < p {
		p = p - 1
		X = X - 4
		goto aC
	}
	goto aF
aD:
	if p < 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bs <= p {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+p))))
	aC = bu
	goto aE
C:
	if h < i {
		goto y
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	q = h
	Y = h << 2
aG:
	if bv&1 != 0 {
		goto aH
	}
	if 15 < uint32(q) {
		goto z
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aE = base.I32_wrap_i64(int64(uint64(cp)>>(uint(base.I64_extend_i32_u(Y))%64))) & 15
aI:
	if aE&255 != 9 {
		goto z
	}
	if base.B2i32(q <= i) == 0 {
		q = q - 1
		Y = Y - 4
		goto aG
	}
	goto y
aH:
	Z = 0
	aD = 1
	if q < Z {
		goto aJ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bw <= q {
		d = 1
		e = aD
		f = Z
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+q))))
	aE = by
	goto aI
aJ:
	d = 1
	e = aD
	f = Z
	goto a
B:
	aF = 2
	aa = 1
	if h < i {
		goto aK
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	r = h
	ab = h << 2
aL:
	if bz&1 != 0 {
		goto aM
	}
	if 15 < uint32(r) {
		goto o
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aG = base.I32_wrap_i64(int64(uint64(cq)>>(uint(base.I64_extend_i32_u(ab))%64))) & 15
aN:
	if aG&255 == 0 {
		goto o
	}
	F = 3
	G = aa
	goto m
aK:
	d = aF
	e = aa
	f = n
	goto a
aO:
	d = aF
	e = aa
	f = n
	goto a
o:
	if i < r {
		r = r - 1
		ab = ab - 4
		goto aL
	}
	goto aO
aM:
	if r < 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bA <= r {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+r))))
	aG = bC
	goto aN
A:
	u = 3
	E = 0
	if h < i {
		goto aP
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	s = h
	ac = h << 2
aQ:
	if bD&1 != 0 {
		goto aR
	}
	if 15 < uint32(s) {
		goto aS
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aI = base.I32_wrap_i64(int64(uint64(cr)>>(uint(base.I64_extend_i32_u(ac))%64))) & 15
aT:
	if aI&255 != 9 {
		goto aU
	}
	if base.B2i32(s <= i) == 0 {
		s = s - 1
		ac = ac - 4
		goto aQ
	}
	d = u
	e = n
	f = E
	goto a
aP:
	d = u
	e = n
	f = E
	goto a
aU:
	d = u
	e = 1
	f = E
	goto a
aR:
	aH = 1
	if s < 0 {
		F = u
		G = aH
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bE <= s {
		F = u
		G = aH
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+s))))
	aI = bG
	goto aT
aS:
	d = u
	e = 1
	f = E
	goto a
ad:
	d = 1
	e = ad
	f = ae
	goto a
ae:
	d = 3
	e = ad
	f = ae
	goto a
af:
	aJ = 1
	goto ag
ay:
	aL = aK
	goto az
c:
	return
b:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aT <= c {
		goto aV
	}
	if aS&1 != 0 {
		goto aW
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(cs) >> (uint(base.I64_extend_i32_u(c<<2)) % 64))
	aj = aT
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj - c
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bR + c
aX:
	if l3 != 0 {
		goto aY
	}
	if g&1 != 0 {
		goto p
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x&255 != 9 {
		goto aZ
	}
	a2 = a1
a0:
	bg = 0
	k = 0
	O = bg
	ar = bg
a1:
	if a2&1 != 0 {
		goto a2
	}
	if 15 < uint64(O) {
		goto E
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	a3 = base.I32_wrap_i64(int64(uint64(cv)>>(uint(ar)%64))) & 15
a3:
	if a3&255 == 9 {
		k = k + 1
		O = O + 1
		ar = ar + 4
		goto a1
	}
E:
	a4 = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b4 == 1 {
		goto a4
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(cw) >> (uint(base.I64_extend_i32_u(k<<2)) % 64))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = b9
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap - k
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ca + k
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cb != 0 {
		goto G
	}
a5:
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bh&15 + 1 | bh&-16
a6:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cj + 1
p:
	Fn23539(m, l0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto c
	}
	goto d
ai:
	g = I
	goto b
f:
	g = 0
	goto b
ap:
	switch j - 2 {
	case 0:
		goto a7
	case 1:
		goto f
	default:
		g = 1
		goto b
	}
l:
	g = 1
	goto b
am:
	if j != 1 {
		g = aR
		goto b
	}
	goto l
ao:
	switch j - 2 {
	case 0:
		g = I
		goto b
	case 1:
		goto f
	default:
		goto l
	}
an:
	switch j - 2 {
	case 0:
		goto a8
	case 1:
		goto f
	default:
		g = 1
		goto b
	}
ak:
	switch j - 2 {
	case 0:
		g = w
		goto b
	case 1:
		goto f
	default:
		goto l
	}
al:
	if j == 3 {
		goto f
	}
	g = 1
	goto b
aj:
	g = I ^ 1
	goto b
a8:
	g = w ^ 1
	goto b
a7:
	g = I ^ 1
	goto b
aV:
	if aS&1 != 0 {
		goto a9
	}
ba:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bf
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	goto aX
a9:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25407(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(bM)
	goto ba
aW:
	ag = 0
bb:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aU = bN + ag
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aU+c))))
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bO)
	K = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K < ah-c {
		ag = K
		goto bb
	}
	if ah <= K {
		aj = ah
		goto D
	}
	ai = K
bc:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(bP+ai))) = uint8(bQ)
	aV = ai + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aV < aW {
		ai = aV
		goto bc
	}
	aj = aW
	goto D
G:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < cc {
		goto bd
	}
	ba = 1
be:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < z {
		goto bf
	}
	N = Fn25405(m, 2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z != 0 {
		goto bg
	}
bh:
	bc = 1 - z
	if bc != 0 {
		goto bi
	}
bj:
	Fn25407(m, bb)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = N
	bd = N
bk:
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(ba)
	goto a6
aZ:
	if a1&1 == 0 {
		goto a5
	}
	goto G
aY:
	aX = base.B2i32(4 < base.I32_extend8_s(x))
	if (aX|(g^-1))&1 == 0 {
		goto bl
	}
	if aX&(g^1) == 0 {
		goto bm
	}
	Fn23570(m, l0, 9)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	if g&1 != 0 {
		goto p
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	a2 = b1
	goto a0
bl:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bS != 1 {
		ct = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ct & -16
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < y {
		goto bn
	}
	L = Fn25405(m, 2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if y != 0 {
		goto bo
	}
bp:
	aZ = 1 - y
	if aZ != 0 {
		goto bq
	}
br:
	Fn25407(m, aY)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = L
	a0 = L
bs:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(bW)
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(bX)
	goto p
bn:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a0 = bT
	goto bs
bo:
	base.MemoryCopy(m, L, aY, y)
	goto bp
bq:
	base.MemoryFill(m, L+y, int32(0), aZ)
	goto br
bm:
	Fn23570(m, l0, 5)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bZ != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	return
a2:
	cu = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
	if cu <= O {
		goto E
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+k))))
	a3 = b3
	goto a3
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k < a5 {
		goto bt
	}
	am = a4
	an = a5
bu:
	if an <= am {
		ap = an
		goto F
	}
	ao = am
bv:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b7+ao))) = uint8(b8)
	a8 = ao + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a8 < a9 {
		ao = a8
		goto bv
	}
	ap = a9
	goto F
bt:
	ak = a4
bw:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a6 = b5 + ak
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+k))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(b6)
	al = ak + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if al < a7-k {
		ak = al
		goto bw
	}
	am = al
	an = a7
	goto bu
bd:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ba = ce + 1
	goto be
bf:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bd = cf
	goto bk
bg:
	base.MemoryCopy(m, N, bb, z)
	goto bh
bi:
	base.MemoryFill(m, N+z, int32(0), bc)
	goto bj
}
func Fn24590(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, aE, aF, P, b1, b2, b3, c, aG, aH, Q, b4, b5, b6, d, aI int32
	var aJ, R, b7, b8, b9, e, aK, aL, S, ca, cb, cc, f, aM, aN, T int32
	var cd, ce, cf, g, aO, aP, U, cg, ch, ci, h, aQ, aR, V, cj, ck int32
	var cl, i, aS, aT, W, cm, cn, co, j, aU, aV, X, cp, cq, cr, k int32
	var aW, aX, Y, cs, ct, cu, l, aY, aZ, Z, cv, cw, cx, n, a0, a1 int32
	var aa, cy, cz, cA, o, a2, a3, ab, cB, cC, cD, p, a4, a5, ac, cE int32
	var cF, cG, q, a6, a7, ad, cH, cI, cJ, r, a8, a9, ae, cK, cL, cM int32
	var s, ba, bb, af, cN, cO, cP, t, bc, bd, ag, cQ, cR, cS, u, be int32
	var bf, ah, cT, cU, cV, v, bg, bh, ai, cW, cX, cY, w, bi, bj, aj int32
	var cZ, c0, c1, x, bk, bl, ak, c2, c3, c4, y, bm, bn, al, c5, c6 int32
	var c7, z, bo, bp, am, c8, c9, da, A, bq, br, an, db, dc, dd, B int32
	var bs, bt, ao, de, df, dg, C, bu, bv, ap, dh, di, dj, D, bw, bx int32
	var aq, dk, dl, dm, E, by, bz, ar, dn, do, dp, F, bA, bB, as, dq int32
	var dr, ds, G, bC, bD, at, dt, du, dv, H, bE, bF, au, dw, dx, dy int32
	var I, bG, bH, av, dz, dA, dB, J, bI, bJ, aw, dC, dD, dE, K, bK int32
	var bL, ax, dF, dG, dH, dI, dJ, dK, dL, dM, dN, L, bM, bN, bO, ay int32
	var dO, N, bP, bQ, az, dP, dQ, dR, dS, aA, bR, dT, bS, dU, bT, bU int32
	var bV, aB, dV, O, bW, bX, aC, dW, dX, dY, dZ, aD, bY, d0, bZ, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var b0 int64
	_, _, _, _, _ = d2, d4, d6, d8, ea
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i != 0 {
		goto q
	}
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if j != 0 {
		goto s
	}
t:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if k != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l != 0 {
		goto w
	}
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if n != 0 {
		goto y
	}
z:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if o != 0 {
		goto A
	}
B:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if p != 0 {
		goto C
	}
D:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if q != 0 {
		goto E
	}
F:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if r != 0 {
		goto G
	}
H:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if s != 0 {
		goto I
	}
J:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if t != 0 {
		goto K
	}
L:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if u != 0 {
		goto M
	}
N:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if v != 0 {
		goto O
	}
P:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if w != 0 {
		goto Q
	}
R:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if x != 0 {
		goto S
	}
T:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if y != 0 {
		goto U
	}
V:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if z != 0 {
		goto W
	}
X:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if A != 0 {
		goto Y
	}
Z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if B != 0 {
		goto aa
	}
ab:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if C != 0 {
		goto ac
	}
ad:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if D != 0 {
		goto ae
	}
af:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if E != 0 {
		goto ag
	}
ah:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if F != 0 {
		goto ai
	}
aj:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if G != 0 {
		goto ak
	}
al:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if H != 0 {
		goto am
	}
an:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if I != 0 {
		goto ao
	}
ap:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if J != 0 {
		goto aq
	}
ar:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if K != 0 {
		goto as
	}
at:
	dI = Fn25541(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn25530(m, l0+528, dI)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = Fn25541(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn25530(m, l0+492, dL)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	L = l0 + 300
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if bM != 0 {
		goto au
	}
av:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if bT != 0 {
		goto aw
	}
ax:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(L))) = b0
	d2 = Fn25523(m, l0+528)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = Fn25523(m, l0+492)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = Fn26647(m, l0+352)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = Fn25523(m, l0+316)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = Fn26647(m, l0+164)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	return l0
c:
	aE = b - 4
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF != 0 {
		goto ay
	}
az:
	Fn24872(m, aE)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto d
ay:
	P = aF<<6 + b + -64
aA:
	b1 = Fn26647(m, P)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b != b1 {
		P = P + -64
		goto aA
	}
	goto az
a:
	return 0
e:
	aG = c - 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		goto aB
	}
aC:
	Fn24872(m, aG)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto f
aB:
	Q = aH<<6 + c + -64
aD:
	b4 = Fn26647(m, Q)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if c != b4 {
		Q = Q + -64
		goto aD
	}
	goto aC
g:
	aI = d - 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		goto aE
	}
aF:
	Fn24872(m, aI)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto h
aE:
	R = aJ<<6 + d + -64
aG:
	b7 = Fn26647(m, R)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if d != b7 {
		R = R + -64
		goto aG
	}
	goto aF
i:
	aK = e - 4
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 0 {
		goto aH
	}
aI:
	Fn24872(m, aK)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto j
aH:
	S = aL<<6 + e + -64
aJ:
	ca = Fn26647(m, S)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if e != ca {
		S = S + -64
		goto aJ
	}
	goto aI
k:
	aM = f - 4
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		goto aK
	}
aL:
	Fn24872(m, aM)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto l
aK:
	T = aN<<6 + f + -64
aM:
	cd = Fn26647(m, T)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if f != cd {
		T = T + -64
		goto aM
	}
	goto aL
m:
	aO = g - 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != 0 {
		goto aN
	}
aO:
	Fn24872(m, aO)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto n
aN:
	U = aP<<6 + g + -64
aP:
	cg = Fn26647(m, U)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if g != cg {
		U = U + -64
		goto aP
	}
	goto aO
o:
	aQ = h - 4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 0 {
		goto aQ
	}
aR:
	Fn24872(m, aQ)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto p
aQ:
	V = aR<<6 + h + -64
aS:
	cj = Fn26647(m, V)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if h != cj {
		V = V + -64
		goto aS
	}
	goto aR
q:
	aS = i - 4
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		goto aT
	}
aU:
	Fn24872(m, aS)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto r
aT:
	W = aT<<6 + i + -64
aV:
	cm = Fn26647(m, W)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if i != cm {
		W = W + -64
		goto aV
	}
	goto aU
s:
	aU = j - 4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 0 {
		goto aW
	}
aX:
	Fn24872(m, aU)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto t
aW:
	X = aV<<6 + j + -64
aY:
	cp = Fn26647(m, X)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if j != cp {
		X = X + -64
		goto aY
	}
	goto aX
u:
	aW = k - 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		goto aZ
	}
a0:
	Fn24872(m, aW)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto v
aZ:
	Y = aX<<6 + k + -64
a1:
	cs = Fn26647(m, Y)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if k != cs {
		Y = Y + -64
		goto a1
	}
	goto a0
w:
	aY = l - 4
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ != 0 {
		goto a2
	}
a3:
	Fn24872(m, aY)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto x
a2:
	Z = aZ<<6 + l + -64
a4:
	cv = Fn26647(m, Z)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if l != cv {
		Z = Z + -64
		goto a4
	}
	goto a3
y:
	a0 = n - 4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 != 0 {
		goto a5
	}
a6:
	Fn24872(m, a0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto z
a5:
	aa = a1<<6 + n + -64
a7:
	cy = Fn26647(m, aa)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if n != cy {
		aa = aa + -64
		goto a7
	}
	goto a6
A:
	a2 = o - 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != 0 {
		goto a8
	}
a9:
	Fn24872(m, a2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto B
a8:
	ab = a3<<6 + o + -64
ba:
	cB = Fn26647(m, ab)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if o != cB {
		ab = ab + -64
		goto ba
	}
	goto a9
C:
	a4 = p - 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != 0 {
		goto bb
	}
bc:
	Fn24872(m, a4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto D
bb:
	ac = a5<<6 + p + -64
bd:
	cE = Fn26647(m, ac)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if p != cE {
		ac = ac + -64
		goto bd
	}
	goto bc
E:
	a6 = q - 4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		goto be
	}
bf:
	Fn24872(m, a6)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto F
be:
	ad = a7<<6 + q + -64
bg:
	cH = Fn26647(m, ad)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if q != cH {
		ad = ad + -64
		goto bg
	}
	goto bf
G:
	a8 = r - 4
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != 0 {
		goto bh
	}
bi:
	Fn24872(m, a8)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto H
bh:
	ae = a9<<6 + r + -64
bj:
	cK = Fn26647(m, ae)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if r != cK {
		ae = ae + -64
		goto bj
	}
	goto bi
I:
	ba = s - 4
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb != 0 {
		goto bk
	}
bl:
	Fn24872(m, ba)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto J
bk:
	af = bb<<6 + s + -64
bm:
	cN = Fn26647(m, af)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if s != cN {
		af = af + -64
		goto bm
	}
	goto bl
K:
	bc = t - 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd != 0 {
		goto bn
	}
bo:
	Fn24872(m, bc)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto L
bn:
	ag = bd<<6 + t + -64
bp:
	cQ = Fn26647(m, ag)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if t != cQ {
		ag = ag + -64
		goto bp
	}
	goto bo
M:
	be = u - 4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf != 0 {
		goto bq
	}
br:
	Fn24872(m, be)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto N
bq:
	ah = bf<<6 + u + -64
bs:
	cT = Fn26647(m, ah)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if u != cT {
		ah = ah + -64
		goto bs
	}
	goto br
O:
	bg = v - 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh != 0 {
		goto bt
	}
bu:
	Fn24872(m, bg)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto P
bt:
	ai = bh<<6 + v + -64
bv:
	cW = Fn26647(m, ai)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if v != cW {
		ai = ai + -64
		goto bv
	}
	goto bu
Q:
	bi = w - 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 0 {
		goto bw
	}
bx:
	Fn24872(m, bi)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto R
bw:
	aj = bj<<6 + w + -64
by:
	cZ = Fn26647(m, aj)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if w != cZ {
		aj = aj + -64
		goto by
	}
	goto bx
S:
	bk = x - 4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		goto bz
	}
bA:
	Fn24872(m, bk)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto T
bz:
	ak = bl<<6 + x + -64
bB:
	c2 = Fn26647(m, ak)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if x != c2 {
		ak = ak + -64
		goto bB
	}
	goto bA
U:
	bm = y - 4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn != 0 {
		goto bC
	}
bD:
	Fn24872(m, bm)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto V
bC:
	al = bn<<6 + y + -64
bE:
	c5 = Fn26647(m, al)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if y != c5 {
		al = al + -64
		goto bE
	}
	goto bD
W:
	bo = z - 4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		goto bF
	}
bG:
	Fn24872(m, bo)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto X
bF:
	am = bp<<6 + z + -64
bH:
	c8 = Fn26647(m, am)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if z != c8 {
		am = am + -64
		goto bH
	}
	goto bG
Y:
	bq = A - 4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != 0 {
		goto bI
	}
bJ:
	Fn24872(m, bq)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto Z
bI:
	an = br<<6 + A + -64
bK:
	db = Fn26647(m, an)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if A != db {
		an = an + -64
		goto bK
	}
	goto bJ
aa:
	bs = B - 4
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt != 0 {
		goto bL
	}
bM:
	Fn24872(m, bs)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto ab
bL:
	ao = bt<<6 + B + -64
bN:
	de = Fn26647(m, ao)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if B != de {
		ao = ao + -64
		goto bN
	}
	goto bM
ac:
	bu = C - 4
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != 0 {
		goto bO
	}
bP:
	Fn24872(m, bu)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto ad
bO:
	ap = bv<<6 + C + -64
bQ:
	dh = Fn26647(m, ap)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if C != dh {
		ap = ap + -64
		goto bQ
	}
	goto bP
ae:
	bw = D - 4
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx != 0 {
		goto bR
	}
bS:
	Fn24872(m, bw)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto af
bR:
	aq = bx<<6 + D + -64
bT:
	dk = Fn26647(m, aq)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if D != dk {
		aq = aq + -64
		goto bT
	}
	goto bS
ag:
	by = E - 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz != 0 {
		goto bU
	}
bV:
	Fn24872(m, by)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto ah
bU:
	ar = bz<<6 + E + -64
bW:
	dn = Fn26647(m, ar)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if E != dn {
		ar = ar + -64
		goto bW
	}
	goto bV
ai:
	bA = F - 4
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB != 0 {
		goto bX
	}
bY:
	Fn24872(m, bA)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aj
bX:
	as = bB<<6 + F + -64
bZ:
	dq = Fn26647(m, as)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if F != dq {
		as = as + -64
		goto bZ
	}
	goto bY
ak:
	bC = G - 4
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD != 0 {
		goto b0
	}
b1:
	Fn24872(m, bC)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto al
b0:
	at = bD<<6 + G + -64
b2:
	dt = Fn26647(m, at)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if G != dt {
		at = at + -64
		goto b2
	}
	goto b1
am:
	bE = H - 4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bF != 0 {
		goto b3
	}
b4:
	Fn24872(m, bE)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto an
b3:
	au = bF<<6 + H + -64
b5:
	dw = Fn26647(m, au)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if H != dw {
		au = au + -64
		goto b5
	}
	goto b4
ao:
	bG = I - 4
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != 0 {
		goto b6
	}
b7:
	Fn24872(m, bG)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto ap
b6:
	av = bH<<6 + I + -64
b8:
	dz = Fn26647(m, av)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if I != dz {
		av = av + -64
		goto b8
	}
	goto b7
aq:
	bI = J - 4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ != 0 {
		goto b9
	}
ca:
	Fn24872(m, bI)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto ar
b9:
	aw = bJ<<6 + J + -64
cb:
	dC = Fn26647(m, aw)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if J != dC {
		aw = aw + -64
		goto cb
	}
	goto ca
as:
	bK = K - 4
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL != 0 {
		goto cc
	}
cd:
	Fn24872(m, bK)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto at
cc:
	ax = bL<<6 + K + -64
ce:
	dF = Fn26647(m, ax)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if K != dF {
		ax = ax + -64
		goto ce
	}
	goto cd
au:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if 0 < bN {
		goto cf
	}
	bS = bM
cg:
	Fn25407(m, bS)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto av
cf:
	bO = bN
	ay = 0
ch:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(dO+ay<<2)))
	if N != 0 {
		goto ci
	}
	aA = bO
cj:
	bR = ay + 1
	if bR < aA {
		bO = aA
		ay = bR
		goto ch
	}
	dT = *(*int32)(unsafe.Add(a, uint32(L)))
	bS = dT
	goto cg
ci:
	bP = N - 4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ != 0 {
		goto ck
	}
cl:
	Fn24872(m, bP)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	aA = dS
	goto cj
ck:
	az = N + bQ<<6 + -64
cm:
	dP = Fn26647(m, az)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if N != dP {
		az = az + -64
		goto cm
	}
	goto cl
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if 0 < bU {
		goto cn
	}
	bZ = bT
co:
	Fn25407(m, bZ)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto ax
cn:
	bV = bU
	aB = 0
cp:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	O = *(*int32)(unsafe.Add(a, uint32(dV+aB<<2)))
	if O != 0 {
		goto cq
	}
	aD = bV
cr:
	bY = aB + 1
	if bY < aD {
		bV = aD
		aB = bY
		goto cp
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	bZ = d0
	goto co
cq:
	bW = O - 4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX != 0 {
		goto cs
	}
b:
	Fn24872(m, bW)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	aD = dZ
	goto cr
cs:
	aC = O + bX<<6 + -64
ct:
	dW = Fn26647(m, aC)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if O != dW {
		aC = aC + -64
		goto ct
	}
	goto b
	goto b
}
func Fn27331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var dG, d9, b, I, dH, J, z, A, B, C, D, K, L, ea, eb, ec int32
	var ed, N, O, P, ee, Q, R, f, ef, S, T, eg, U, V, eh, W int32
	var X, Y, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, Z, aa, ab, ey, ac, ad, g, ez, ae, af, eA, ag, ah, eB int32
	var ai, aj, ak, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, al, am, an, eS, ao, ap, h, eT, aq, ar, eU, as, at int32
	var eV, au, av, aw, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, ax, ay, az, fc, aA, aB, i, fd, aC, aD, fe, aE int32
	var aF, ff, aG, aH, aI, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, aJ, aK, aL, fw, aM, aN, j, fx, aO, aP, fy int32
	var aQ, aR, fz, aS, aT, aU, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, aV, aW, aX, fQ, aY, aZ, k, fR, a0, a1 int32
	var fS, a2, a3, fT, a4, a5, a6, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, dI, dJ, F, dK, ge int32
	var gf, gg, gh, a7, a8, a9, gi, ba, bb, l, gj, bc, bd, gk, be, bf int32
	var gl, bg, bh, bi, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, gC, bj, bk, bl, gD, bm, bn, n, gE, bo, bp, gF, bq int32
	var br, gG, bs, bt, bu, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, bv, bw, bx, gX, by, bz, o, gY, bA, bB, gZ int32
	var bC, bD, g0, bE, bF, bG, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, bH, bI, bJ, hh, bK, bL, p, hi, bM, bN int32
	var hj, bO, bP, hk, bQ, bR, bS, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, hz, hA, bT, bU, bV, hB, bW, bX, q, hC, bY int32
	var bZ, hD, b0, b1, hE, b2, b3, b4, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, b5, b6, hV, b7, b8, r, hW, b9 int32
	var ca, hX, cb, cc, hY, cd, ce, cf, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, dL, G, dM, dN int32
	var cg, dO, H, E, dP, y, ik, c, dQ, dE, dR, dS, dT, dU, ch, il int32
	var ci, im, cj, in, ck, io, cl, ip, iq, ir, is, it, iu, cm, iv, cn int32
	var iw, co, ix, cp, iy, cq, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, iM, cr, cs, ct, iN, cu, cv, s, iO, cw, cx, iP, cy int32
	var cz, iQ, cA, cB, cC, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, cD, cE, cF, i7, cG, cH, t, i8, cI, cJ, i9 int32
	var cK, cL, ja, cM, cN, cO, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, cP, cQ, cR, jr, cS, cT, u, js, cU, cV int32
	var jt, cW, cX, ju, cY, cZ, c0, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, c1, c2, c3, jL, c4, c5, v, jM, c6 int32
	var c7, jN, c8, c9, jO, da, db, dc, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, j3, j4, dd, de, df, j5, dg, dh, w, j6 int32
	var di, dj, j7, dk, dl, j8, dm, dn, do, j9, ka, kb, kc, kd, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, kn, ko, dp, dq, kp, dr, ds, x, kq int32
	var dt, du, kr, dv, dw, ks, dx, dy, dz, kt, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, dV, kN, d int32
	var dA, kO, kP, dW, kQ, kR, dX, kS, kT, kU, dY, kV, kW, kX, dZ, kY int32
	var kZ, d0, k0, k1, k2, k3, k4, d1, k5, e, dB, k6, k7, d2, k8, k9 int32
	var d3, la, lb, lc, d4, ld, le, lf, d5, lg, lh, d6, li, lj, lk, ll int32
	var lm, dF, dC, dD int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int64
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int64
	var lT, lU, lV, lW, d7, d8, lX, lY, lZ, l9, ma, mb, mc, md, me, mf int64
	var mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv int64
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL int64
	var mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1 int64
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb int64
	dG = 0
	d9 = m.G0
	b = d9 - 544
	m.G0 = b
	Fn27327(m, l8, l7, b+432)
	a = m.M
	if 32 <= uint32(l6) {
		goto d
	}
	J = dG
e:
	if uint32(J|16) <= uint32(l6) {
		goto f
	}
	dJ = J
g:
	F = l6 & 15
	if F != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
	dN = 0
	if uint32(l2) < 16 {
		H = dN
		goto a
	}
	cg = dN
k:
	Fn27332(m, b+528, l1+cg, b+432)
	a = m.M
	dO = cg + 16
	if uint32(cg+32) <= uint32(l2) {
		cg = dO
		goto k
	}
	H = dO
a:
	E = l2 & 15
	if E != 0 {
		goto l
	}
m:
	Fn27330(m, b+384, l4, base.I64_extend_i32_u(l6), base.I64_extend_i32_u(l2), b+432)
	a = m.M
	switch l4 - 16 {
	case 0:
		goto n
	default:
		dC = -1
	case 16:
		goto o
	}
p:
	if l0 == 0 {
		dD = dC
		goto b
	}
	if l2 == 0 {
		dD = dC
		goto b
	}
	base.MemoryFill(m, l0, int32(0), l2)
	dD = dC
b:
	m.G0 = b + 544
	return dD
d:
	I = dG
q:
	Fn27328(m, l5+I, b+432)
	a = m.M
	dH = I + 32
	if uint32(I - -64) <= uint32(l6) {
		I = dH
		goto q
	}
	J = dH
	goto e
f:
	z = b + 448
	A = b + 464
	B = b + 480
	C = b + 496
	D = b + 512
	K = J
r:
	L = l5 + K
	ea = *(*int32)(unsafe.Add(a, uint32(L)))
	eb = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ec = *(*int32)(unsafe.Add(a, uint32(L+8)))
	ed = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ln = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ls
	N = b + 528
	O = b + 368
	P = b + 352
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+12))
	R = 22
	f = 1020
	ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&f)+uint32(_consts[237])))
	S = *(*int32)(unsafe.Add(a, uint32(O)+8))
	T = 14
	eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(T)%32))&f)+uint32(_consts[238])))
	U = *(*int32)(unsafe.Add(a, uint32(O)+4))
	V = 6
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&f)+uint32(_consts[239])))
	W = *(*int32)(unsafe.Add(a, uint32(O)))
	X = 255
	Y = 2
	ei = *(*int32)(unsafe.Add(a, uint32(W&X<<(uint(Y)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(N))) = ee ^ (ef ^ (eg ^ (eh ^ ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&f)+uint32(_consts[237])))
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(T)%32))&f)+uint32(_consts[238])))
	em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(V)%32))&f)+uint32(_consts[239])))
	en = *(*int32)(unsafe.Add(a, uint32(U&X<<(uint(Y)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ej ^ (ek ^ (el ^ (em ^ en)))
	eo = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(R)%32))&f)+uint32(_consts[237])))
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&f)+uint32(_consts[238])))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(V)%32))&f)+uint32(_consts[239])))
	es = *(*int32)(unsafe.Add(a, uint32(S&X<<(uint(Y)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = eo ^ (ep ^ (eq ^ (er ^ es)))
	et = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(R)%32))&f)+uint32(_consts[237])))
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(T)%32))&f)+uint32(_consts[238])))
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&f)+uint32(_consts[239])))
	ex = *(*int32)(unsafe.Add(a, uint32(Q&X<<(uint(Y)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = et ^ (eu ^ (ev ^ (ew ^ ex)))
	lt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(D))) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ly
	Z = b + 528
	aa = b + 336
	ab = b + 320
	ey = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ad = 22
	g = 1020
	ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ad)%32))&g)+uint32(_consts[237])))
	ae = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	af = 14
	eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(af)%32))&g)+uint32(_consts[238])))
	ag = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ah = 6
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(ah)%32))&g)+uint32(_consts[239])))
	ai = *(*int32)(unsafe.Add(a, uint32(aa)))
	aj = 255
	ak = 2
	eC = *(*int32)(unsafe.Add(a, uint32(ai&aj<<(uint(ak)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ey ^ (ez ^ (eA ^ (eB ^ eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ad)%32))&g)+uint32(_consts[237])))
	eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(af)%32))&g)+uint32(_consts[238])))
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ah)%32))&g)+uint32(_consts[239])))
	eH = *(*int32)(unsafe.Add(a, uint32(ag&aj<<(uint(ak)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = eD ^ (eE ^ (eF ^ (eG ^ eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(ad)%32))&g)+uint32(_consts[237])))
	eK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(af)%32))&g)+uint32(_consts[238])))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ah)%32))&g)+uint32(_consts[239])))
	eM = *(*int32)(unsafe.Add(a, uint32(ae&aj<<(uint(ak)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = eI ^ (eJ ^ (eK ^ (eL ^ eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ad)%32))&g)+uint32(_consts[237])))
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(af)%32))&g)+uint32(_consts[238])))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ah)%32))&g)+uint32(_consts[239])))
	eR = *(*int32)(unsafe.Add(a, uint32(ac&aj<<(uint(ak)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = eN ^ (eO ^ (eP ^ (eQ ^ eR)))
	lz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(C))) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lE
	al = b + 528
	am = b + 304
	an = b + 288
	eS = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ap = 22
	h = 1020
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ap)%32))&h)+uint32(_consts[237])))
	aq = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ar = 14
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ar)%32))&h)+uint32(_consts[238])))
	as = *(*int32)(unsafe.Add(a, uint32(am)+4))
	at = 6
	eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(at)%32))&h)+uint32(_consts[239])))
	au = *(*int32)(unsafe.Add(a, uint32(am)))
	av = 255
	aw = 2
	eW = *(*int32)(unsafe.Add(a, uint32(au&av<<(uint(aw)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(al))) = eS ^ (eT ^ (eU ^ (eV ^ eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ap)%32))&h)+uint32(_consts[237])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ar)%32))&h)+uint32(_consts[238])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(at)%32))&h)+uint32(_consts[239])))
	e1 = *(*int32)(unsafe.Add(a, uint32(as&av<<(uint(aw)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = eX ^ (eY ^ (eZ ^ (e0 ^ e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(ap)%32))&h)+uint32(_consts[237])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ar)%32))&h)+uint32(_consts[238])))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(at)%32))&h)+uint32(_consts[239])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aq&av<<(uint(aw)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = e2 ^ (e3 ^ (e4 ^ (e5 ^ e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ap)%32))&h)+uint32(_consts[237])))
	e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(ar)%32))&h)+uint32(_consts[238])))
	fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(at)%32))&h)+uint32(_consts[239])))
	fb = *(*int32)(unsafe.Add(a, uint32(ao&av<<(uint(aw)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = e7 ^ (e8 ^ (e9 ^ (fa ^ fb)))
	lF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(B))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lK
	ax = b + 528
	ay = b + 272
	az = b + 256
	fc = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aB = 22
	i = 1020
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(aB)%32))&i)+uint32(_consts[237])))
	aC = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aD = 14
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(aD)%32))&i)+uint32(_consts[238])))
	aE = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aF = 6
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aF)%32))&i)+uint32(_consts[239])))
	aG = *(*int32)(unsafe.Add(a, uint32(ay)))
	aH = 255
	aI = 2
	fg = *(*int32)(unsafe.Add(a, uint32(aG&aH<<(uint(aI)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fc ^ (fd ^ (fe ^ (ff ^ fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aB)%32))&i)+uint32(_consts[237])))
	fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(aD)%32))&i)+uint32(_consts[238])))
	fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(aF)%32))&i)+uint32(_consts[239])))
	fl = *(*int32)(unsafe.Add(a, uint32(aE&aH<<(uint(aI)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = fh ^ (fi ^ (fj ^ (fk ^ fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aB)%32))&i)+uint32(_consts[237])))
	fo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aD)%32))&i)+uint32(_consts[238])))
	fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(aF)%32))&i)+uint32(_consts[239])))
	fq = *(*int32)(unsafe.Add(a, uint32(aC&aH<<(uint(aI)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = fm ^ (fn ^ (fo ^ (fp ^ fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(aB)%32))&i)+uint32(_consts[237])))
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aD)%32))&i)+uint32(_consts[238])))
	fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32))&i)+uint32(_consts[239])))
	fv = *(*int32)(unsafe.Add(a, uint32(aA&aH<<(uint(aI)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = fr ^ (fs ^ (ft ^ (fu ^ fv)))
	lL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(A))) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lQ
	aJ = b + 528
	aK = b + 240
	aL = b + 224
	fw = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aN = 22
	j = 1020
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aN)%32))&j)+uint32(_consts[237])))
	aO = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aP = 14
	fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aP)%32))&j)+uint32(_consts[238])))
	aQ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aR = 6
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aR)%32))&j)+uint32(_consts[239])))
	aS = *(*int32)(unsafe.Add(a, uint32(aK)))
	aT = 255
	aU = 2
	fA = *(*int32)(unsafe.Add(a, uint32(aS&aT<<(uint(aU)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fw ^ (fx ^ (fy ^ (fz ^ fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aN)%32))&j)+uint32(_consts[237])))
	fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aP)%32))&j)+uint32(_consts[238])))
	fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aR)%32))&j)+uint32(_consts[239])))
	fF = *(*int32)(unsafe.Add(a, uint32(aQ&aT<<(uint(aU)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = fB ^ (fC ^ (fD ^ (fE ^ fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aN)%32))&j)+uint32(_consts[237])))
	fI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aP)%32))&j)+uint32(_consts[238])))
	fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aR)%32))&j)+uint32(_consts[239])))
	fK = *(*int32)(unsafe.Add(a, uint32(aO&aT<<(uint(aU)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = fG ^ (fH ^ (fI ^ (fJ ^ fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aN)%32))&j)+uint32(_consts[237])))
	fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aP)%32))&j)+uint32(_consts[238])))
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aR)%32))&j)+uint32(_consts[239])))
	fP = *(*int32)(unsafe.Add(a, uint32(aM&aT<<(uint(aU)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = fL ^ (fM ^ (fN ^ (fO ^ fP)))
	lR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(z))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lW
	aV = b + 528
	aW = b + 208
	aX = b + 192
	fQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aZ = 22
	k = 1020
	fR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aZ)%32))&k)+uint32(_consts[237])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	a1 = 14
	fS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(a1)%32))&k)+uint32(_consts[238])))
	a2 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	a3 = 6
	fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a3)%32))&k)+uint32(_consts[239])))
	a4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	a5 = 255
	a6 = 2
	fU = *(*int32)(unsafe.Add(a, uint32(a4&a5<<(uint(a6)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(aV))) = fQ ^ (fR ^ (fS ^ (fT ^ fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(aZ)%32))&k)+uint32(_consts[237])))
	fX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(a1)%32))&k)+uint32(_consts[238])))
	fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(a3)%32))&k)+uint32(_consts[239])))
	fZ = *(*int32)(unsafe.Add(a, uint32(a2&a5<<(uint(a6)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = fV ^ (fW ^ (fX ^ (fY ^ fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(aZ)%32))&k)+uint32(_consts[237])))
	f2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a1)%32))&k)+uint32(_consts[238])))
	f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(a3)%32))&k)+uint32(_consts[239])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a0&a5<<(uint(a6)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = f0 ^ (f1 ^ (f2 ^ (f3 ^ f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aZ)%32))&k)+uint32(_consts[237])))
	f7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a1)%32))&k)+uint32(_consts[238])))
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a3)%32))&k)+uint32(_consts[239])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aY&a5<<(uint(a6)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = f5 ^ (f6 ^ (f7 ^ (f8 ^ f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = ed ^ ga
	gb = *(*int32)(unsafe.Add(a, uint32(b)+536))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ec ^ gb
	gc = *(*int32)(unsafe.Add(a, uint32(b)+532))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eb ^ gc
	gd = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ea ^ gd
	dI = K + 16
	if uint32(K+32) <= uint32(l6) {
		K = dI
		goto r
	}
	dJ = dI
	goto g
h:
	dK = 16 - F
	if dK != 0 {
		goto s
	}
t:
	if F != 0 {
		goto u
	}
v:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+416))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+420))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+424))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+428))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d8
	lX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d7
	a7 = b + 528
	a8 = b + 176
	a9 = b + 160
	gi = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	bb = 22
	l = 1020
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bb)%32))&l)+uint32(_consts[237])))
	bc = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	bd = 14
	gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bd)%32))&l)+uint32(_consts[238])))
	be = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	bf = 6
	gl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bf)%32))&l)+uint32(_consts[239])))
	bg = *(*int32)(unsafe.Add(a, uint32(a8)))
	bh = 255
	bi = 2
	gm = *(*int32)(unsafe.Add(a, uint32(bg&bh<<(uint(bi)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(a7))) = gi ^ (gj ^ (gk ^ (gl ^ gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bb)%32))&l)+uint32(_consts[237])))
	gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bd)%32))&l)+uint32(_consts[238])))
	gr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bf)%32))&l)+uint32(_consts[239])))
	gs = *(*int32)(unsafe.Add(a, uint32(be&bh<<(uint(bi)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = gn ^ (gp ^ (gq ^ (gr ^ gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bb)%32))&l)+uint32(_consts[237])))
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bd)%32))&l)+uint32(_consts[238])))
	gw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bf)%32))&l)+uint32(_consts[239])))
	gx = *(*int32)(unsafe.Add(a, uint32(bc&bh<<(uint(bi)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = gt ^ (gu ^ (gv ^ (gw ^ gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bb)%32))&l)+uint32(_consts[237])))
	gA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bd)%32))&l)+uint32(_consts[238])))
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bf)%32))&l)+uint32(_consts[239])))
	gC = *(*int32)(unsafe.Add(a, uint32(ba&bh<<(uint(bi)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = gy ^ (gz ^ (gA ^ (gB ^ gC)))
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lZ
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = md
	bj = b + 528
	bk = b + 144
	bl = b + 128
	gD = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bn = 22
	n = 1020
	gE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bn)%32))&n)+uint32(_consts[237])))
	bo = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	bp = 14
	gF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(bp)%32))&n)+uint32(_consts[238])))
	bq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	br = 6
	gG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(br)%32))&n)+uint32(_consts[239])))
	bs = *(*int32)(unsafe.Add(a, uint32(bk)))
	bt = 255
	bu = 2
	gH = *(*int32)(unsafe.Add(a, uint32(bs&bt<<(uint(bu)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bj))) = gD ^ (gE ^ (gF ^ (gG ^ gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(bn)%32))&n)+uint32(_consts[237])))
	gK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bp)%32))&n)+uint32(_consts[238])))
	gL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(br)%32))&n)+uint32(_consts[239])))
	gM = *(*int32)(unsafe.Add(a, uint32(bq&bt<<(uint(bu)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = gI ^ (gJ ^ (gK ^ (gL ^ gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bn)%32))&n)+uint32(_consts[237])))
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(bp)%32))&n)+uint32(_consts[238])))
	gQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(br)%32))&n)+uint32(_consts[239])))
	gR = *(*int32)(unsafe.Add(a, uint32(bo&bt<<(uint(bu)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = gN ^ (gO ^ (gP ^ (gQ ^ gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(bn)%32))&n)+uint32(_consts[237])))
	gU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bp)%32))&n)+uint32(_consts[238])))
	gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(br)%32))&n)+uint32(_consts[239])))
	gW = *(*int32)(unsafe.Add(a, uint32(bm&bt<<(uint(bu)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = gS ^ (gT ^ (gU ^ (gV ^ gW)))
	me = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mj
	bv = b + 528
	bw = b + 112
	bx = b + 96
	gX = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bz = 22
	o = 1020
	gY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bz)%32))&o)+uint32(_consts[237])))
	bA = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bB = 14
	gZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(bB)%32))&o)+uint32(_consts[238])))
	bC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	bD = 6
	g0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(bD)%32))&o)+uint32(_consts[239])))
	bE = *(*int32)(unsafe.Add(a, uint32(bw)))
	bF = 255
	bG = 2
	g1 = *(*int32)(unsafe.Add(a, uint32(bE&bF<<(uint(bG)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bv))) = gX ^ (gY ^ (gZ ^ (g0 ^ g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(bz)%32))&o)+uint32(_consts[237])))
	g4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bB)%32))&o)+uint32(_consts[238])))
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(bD)%32))&o)+uint32(_consts[239])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bC&bF<<(uint(bG)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = g2 ^ (g3 ^ (g4 ^ (g5 ^ g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(bz)%32))&o)+uint32(_consts[237])))
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(bB)%32))&o)+uint32(_consts[238])))
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(bD)%32))&o)+uint32(_consts[239])))
	hb = *(*int32)(unsafe.Add(a, uint32(bA&bF<<(uint(bG)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = g7 ^ (g8 ^ (g9 ^ (ha ^ hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(bz)%32))&o)+uint32(_consts[237])))
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(bB)%32))&o)+uint32(_consts[238])))
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(bD)%32))&o)+uint32(_consts[239])))
	hg = *(*int32)(unsafe.Add(a, uint32(by&bF<<(uint(bG)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = hc ^ (hd ^ (he ^ (hf ^ hg)))
	mk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mp
	bH = b + 528
	bI = b + 80
	bJ = b - -64
	hh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bL = 22
	p = 1020
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(bL)%32))&p)+uint32(_consts[237])))
	bM = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	bN = 14
	hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(bN)%32))&p)+uint32(_consts[238])))
	bO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bP = 6
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(bP)%32))&p)+uint32(_consts[239])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bR = 255
	bS = 2
	hl = *(*int32)(unsafe.Add(a, uint32(bQ&bR<<(uint(bS)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bH))) = hh ^ (hi ^ (hj ^ (hk ^ hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(bL)%32))&p)+uint32(_consts[237])))
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(bN)%32))&p)+uint32(_consts[238])))
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(bP)%32))&p)+uint32(_consts[239])))
	hq = *(*int32)(unsafe.Add(a, uint32(bO&bR<<(uint(bS)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = hm ^ (hn ^ (ho ^ (hp ^ hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(bL)%32))&p)+uint32(_consts[237])))
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(bN)%32))&p)+uint32(_consts[238])))
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(bP)%32))&p)+uint32(_consts[239])))
	hv = *(*int32)(unsafe.Add(a, uint32(bM&bR<<(uint(bS)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = hr ^ (hs ^ (ht ^ (hu ^ hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(bL)%32))&p)+uint32(_consts[237])))
	hy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(bN)%32))&p)+uint32(_consts[238])))
	hz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(bP)%32))&p)+uint32(_consts[239])))
	hA = *(*int32)(unsafe.Add(a, uint32(bK&bR<<(uint(bS)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = hw ^ (hx ^ (hy ^ (hz ^ hA)))
	mq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mv
	bT = b + 528
	bU = b + 48
	bV = b + 32
	hB = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bX = 22
	q = 1020
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bX)%32))&q)+uint32(_consts[237])))
	bY = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bZ = 14
	hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(bZ)%32))&q)+uint32(_consts[238])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	b1 = 6
	hE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(b1)%32))&q)+uint32(_consts[239])))
	b2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	b3 = 255
	b4 = 2
	hF = *(*int32)(unsafe.Add(a, uint32(b2&b3<<(uint(b4)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bT))) = hB ^ (hC ^ (hD ^ (hE ^ hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(bX)%32))&q)+uint32(_consts[237])))
	hI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(bZ)%32))&q)+uint32(_consts[238])))
	hJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(b1)%32))&q)+uint32(_consts[239])))
	hK = *(*int32)(unsafe.Add(a, uint32(b0&b3<<(uint(b4)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = hG ^ (hH ^ (hI ^ (hJ ^ hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(bX)%32))&q)+uint32(_consts[237])))
	hN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(bZ)%32))&q)+uint32(_consts[238])))
	hO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(b1)%32))&q)+uint32(_consts[239])))
	hP = *(*int32)(unsafe.Add(a, uint32(bY&b3<<(uint(b4)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = hL ^ (hM ^ (hN ^ (hO ^ hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(bX)%32))&q)+uint32(_consts[237])))
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(bZ)%32))&q)+uint32(_consts[238])))
	hT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(b1)%32))&q)+uint32(_consts[239])))
	hU = *(*int32)(unsafe.Add(a, uint32(bW&b3<<(uint(b4)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = hQ ^ (hR ^ (hS ^ (hT ^ hU)))
	mw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mB
	b5 = b + 528
	b6 = b + 16
	hV = *(*int32)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b8 = 22
	r = 1020
	hW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(b8)%32))&r)+uint32(_consts[237])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ca = 14
	hX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(ca)%32))&r)+uint32(_consts[238])))
	cb = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	cc = 6
	hY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(cc)%32))&r)+uint32(_consts[239])))
	cd = *(*int32)(unsafe.Add(a, uint32(b6)))
	ce = 255
	cf = 2
	hZ = *(*int32)(unsafe.Add(a, uint32(cd&ce<<(uint(cf)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b5))) = hV ^ (hW ^ (hX ^ (hY ^ hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(b8)%32))&r)+uint32(_consts[237])))
	h2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(ca)%32))&r)+uint32(_consts[238])))
	h3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(cc)%32))&r)+uint32(_consts[239])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cb&ce<<(uint(cf)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = h0 ^ (h1 ^ (h2 ^ (h3 ^ h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(b8)%32))&r)+uint32(_consts[237])))
	h7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(ca)%32))&r)+uint32(_consts[238])))
	h8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(cc)%32))&r)+uint32(_consts[239])))
	h9 = *(*int32)(unsafe.Add(a, uint32(b9&ce<<(uint(cf)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = h5 ^ (h6 ^ (h7 ^ (h8 ^ h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(b8)%32))&r)+uint32(_consts[237])))
	ic = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(ca)%32))&r)+uint32(_consts[238])))
	id = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(cc)%32))&r)+uint32(_consts[239])))
	ie = *(*int32)(unsafe.Add(a, uint32(b7&ce<<(uint(cf)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = ia ^ (ib ^ (ic ^ (id ^ ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = gh ^ ig
	ih = *(*int32)(unsafe.Add(a, uint32(b)+536))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = gg ^ ih
	ii = *(*int32)(unsafe.Add(a, uint32(b)+532))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = gf ^ ii
	ij = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ge ^ ij
	goto i
s:
	base.MemoryFill(m, b+416|F, int32(0), dK)
	goto t
u:
	base.MemoryCopy(m, b+416, l5+dJ, F)
	goto v
j:
	dL = 0
	if uint32(l2) < 16 {
		H = dL
		goto a
	}
	G = dL
w:
	Fn27332(m, l0+G, l1+G, b+432)
	a = m.M
	dM = G + 16
	if uint32(G+32) <= uint32(l2) {
		G = dM
		goto w
	}
	H = dM
	goto a
l:
	if l0 != 0 {
		goto x
	}
	dP = b + 528
y:
	y = b + 432
	ik = m.G0
	c = ik - 240
	m.G0 = c
	dQ = c + 192 + E
	dE = 16 - E
	dR = 0
	dS = base.B2i32(dE == dR)
	if dS == dR {
		goto z
	}
A:
	dT = 0
	dU = base.B2i32(E == dT)
	if dU == dT {
		goto B
	}
C:
	ch = b + 448
	il = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = y - -64
	im = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = b + 512
	in = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = b + 464
	io = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = b + 480
	ip = *(*int32)(unsafe.Add(a, uint32(cl)))
	iq = *(*int32)(unsafe.Add(a, uint32(b+452)))
	ir = *(*int32)(unsafe.Add(a, uint32(b+500)))
	is = *(*int32)(unsafe.Add(a, uint32(b+516)))
	it = *(*int32)(unsafe.Add(a, uint32(b+468)))
	iu = *(*int32)(unsafe.Add(a, uint32(b+484)))
	cm = b + 456
	iv = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = b + 504
	iw = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = b + 520
	ix = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = b + 472
	iy = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = b + 488
	iz = *(*int32)(unsafe.Add(a, uint32(cq)))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+192))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+196))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+200))
	iD = *(*int32)(unsafe.Add(a, uint32(b+476)))
	iE = *(*int32)(unsafe.Add(a, uint32(b+492)))
	iF = *(*int32)(unsafe.Add(a, uint32(b+460)))
	iG = *(*int32)(unsafe.Add(a, uint32(b+508)))
	iH = *(*int32)(unsafe.Add(a, uint32(b+524)))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = iD&iE ^ (iF ^ (iG ^ (iH ^ iI)))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = iy&iz ^ (iv ^ (iw ^ (ix ^ iC)))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = it&iu ^ (iq ^ (ir ^ (is ^ iB)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = io&ip ^ (il ^ (im ^ (in ^ iA)))
	if dS == 0 {
		goto D
	}
E:
	if dU == 0 {
		goto F
	}
G:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+192))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+196))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+200))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+204))
	mC = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = mH
	cr = c + 208
	cs = c + 176
	ct = c + 160
	iN = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cv = 22
	s = 1020
	iO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cu)>>(uint(cv)%32))&s)+uint32(_consts[237])))
	cw = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	cx = 14
	iP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cw)>>(uint(cx)%32))&s)+uint32(_consts[238])))
	cy = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	cz = 6
	iQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cy)>>(uint(cz)%32))&s)+uint32(_consts[239])))
	cA = *(*int32)(unsafe.Add(a, uint32(cs)))
	cB = 255
	cC = 2
	iR = *(*int32)(unsafe.Add(a, uint32(cA&cB<<(uint(cC)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cr))) = iN ^ (iO ^ (iP ^ (iQ ^ iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cA)>>(uint(cv)%32))&s)+uint32(_consts[237])))
	iU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cu)>>(uint(cx)%32))&s)+uint32(_consts[238])))
	iV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cw)>>(uint(cz)%32))&s)+uint32(_consts[239])))
	iW = *(*int32)(unsafe.Add(a, uint32(cy&cB<<(uint(cC)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = iS ^ (iT ^ (iU ^ (iV ^ iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cy)>>(uint(cv)%32))&s)+uint32(_consts[237])))
	iZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cA)>>(uint(cx)%32))&s)+uint32(_consts[238])))
	i0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cu)>>(uint(cz)%32))&s)+uint32(_consts[239])))
	i1 = *(*int32)(unsafe.Add(a, uint32(cw&cB<<(uint(cC)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = iX ^ (iY ^ (iZ ^ (i0 ^ i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cw)>>(uint(cv)%32))&s)+uint32(_consts[237])))
	i4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cy)>>(uint(cx)%32))&s)+uint32(_consts[238])))
	i5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cA)>>(uint(cz)%32))&s)+uint32(_consts[239])))
	i6 = *(*int32)(unsafe.Add(a, uint32(cu&cB<<(uint(cC)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = i2 ^ (i3 ^ (i4 ^ (i5 ^ i6)))
	mI = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(co))) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(cj))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = mN
	cD = c + 208
	cE = c + 144
	cF = c + 128
	i7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cH = 22
	t = 1020
	i8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cG)>>(uint(cH)%32))&t)+uint32(_consts[237])))
	cI = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	cJ = 14
	i9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cI)>>(uint(cJ)%32))&t)+uint32(_consts[238])))
	cK = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cL = 6
	ja = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cK)>>(uint(cL)%32))&t)+uint32(_consts[239])))
	cM = *(*int32)(unsafe.Add(a, uint32(cE)))
	cN = 255
	cO = 2
	jb = *(*int32)(unsafe.Add(a, uint32(cM&cN<<(uint(cO)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cD))) = i7 ^ (i8 ^ (i9 ^ (ja ^ jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cM)>>(uint(cH)%32))&t)+uint32(_consts[237])))
	je = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cG)>>(uint(cJ)%32))&t)+uint32(_consts[238])))
	jf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cI)>>(uint(cL)%32))&t)+uint32(_consts[239])))
	jg = *(*int32)(unsafe.Add(a, uint32(cK&cN<<(uint(cO)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = jc ^ (jd ^ (je ^ (jf ^ jg)))
	jh = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cK)>>(uint(cH)%32))&t)+uint32(_consts[237])))
	jj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cM)>>(uint(cJ)%32))&t)+uint32(_consts[238])))
	jk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cG)>>(uint(cL)%32))&t)+uint32(_consts[239])))
	jl = *(*int32)(unsafe.Add(a, uint32(cI&cN<<(uint(cO)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = jh ^ (ji ^ (jj ^ (jk ^ jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cI)>>(uint(cH)%32))&t)+uint32(_consts[237])))
	jo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cK)>>(uint(cJ)%32))&t)+uint32(_consts[238])))
	jp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cM)>>(uint(cL)%32))&t)+uint32(_consts[239])))
	jq = *(*int32)(unsafe.Add(a, uint32(cG&cN<<(uint(cO)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = jm ^ (jn ^ (jo ^ (jp ^ jq)))
	mO = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(cn))) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(ci))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = mT
	cP = c + 208
	cQ = c + 112
	cR = c + 96
	jr = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cT = 22
	u = 1020
	js = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cT)%32))&u)+uint32(_consts[237])))
	cU = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	cV = 14
	jt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cV)%32))&u)+uint32(_consts[238])))
	cW = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	cX = 6
	ju = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>(uint(cX)%32))&u)+uint32(_consts[239])))
	cY = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cZ = 255
	c0 = 2
	jv = *(*int32)(unsafe.Add(a, uint32(cY&cZ<<(uint(c0)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cP))) = jr ^ (js ^ (jt ^ (ju ^ jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cY)>>(uint(cT)%32))&u)+uint32(_consts[237])))
	jy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cV)%32))&u)+uint32(_consts[238])))
	jz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cX)%32))&u)+uint32(_consts[239])))
	jA = *(*int32)(unsafe.Add(a, uint32(cW&cZ<<(uint(c0)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = jw ^ (jx ^ (jy ^ (jz ^ jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>(uint(cT)%32))&u)+uint32(_consts[237])))
	jD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cY)>>(uint(cV)%32))&u)+uint32(_consts[238])))
	jE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cS)>>(uint(cX)%32))&u)+uint32(_consts[239])))
	jF = *(*int32)(unsafe.Add(a, uint32(cU&cZ<<(uint(c0)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = jB ^ (jC ^ (jD ^ (jE ^ jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cU)>>(uint(cT)%32))&u)+uint32(_consts[237])))
	jI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>(uint(cV)%32))&u)+uint32(_consts[238])))
	jJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cY)>>(uint(cX)%32))&u)+uint32(_consts[239])))
	jK = *(*int32)(unsafe.Add(a, uint32(cS&cZ<<(uint(c0)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = jG ^ (jH ^ (jI ^ (jJ ^ jK)))
	mU = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(cq))) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(cl))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = mZ
	c1 = c + 208
	c2 = c + 80
	c3 = c - -64
	jL = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c5 = 22
	v = 1020
	jM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c4)>>(uint(c5)%32))&v)+uint32(_consts[237])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	c7 = 14
	jN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c6)>>(uint(c7)%32))&v)+uint32(_consts[238])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	c9 = 6
	jO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c8)>>(uint(c9)%32))&v)+uint32(_consts[239])))
	da = *(*int32)(unsafe.Add(a, uint32(c2)))
	db = 255
	dc = 2
	jP = *(*int32)(unsafe.Add(a, uint32(da&db<<(uint(dc)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(c1))) = jL ^ (jM ^ (jN ^ (jO ^ jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(da)>>(uint(c5)%32))&v)+uint32(_consts[237])))
	jS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c4)>>(uint(c7)%32))&v)+uint32(_consts[238])))
	jT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c6)>>(uint(c9)%32))&v)+uint32(_consts[239])))
	jU = *(*int32)(unsafe.Add(a, uint32(c8&db<<(uint(dc)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = jQ ^ (jR ^ (jS ^ (jT ^ jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c8)>>(uint(c5)%32))&v)+uint32(_consts[237])))
	jX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(da)>>(uint(c7)%32))&v)+uint32(_consts[238])))
	jY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c4)>>(uint(c9)%32))&v)+uint32(_consts[239])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c6&db<<(uint(dc)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = jV ^ (jW ^ (jX ^ (jY ^ jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c6)>>(uint(c5)%32))&v)+uint32(_consts[237])))
	j2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c8)>>(uint(c7)%32))&v)+uint32(_consts[238])))
	j3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(da)>>(uint(c9)%32))&v)+uint32(_consts[239])))
	j4 = *(*int32)(unsafe.Add(a, uint32(c4&db<<(uint(dc)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = j0 ^ (j1 ^ (j2 ^ (j3 ^ j4)))
	m0 = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(cp))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(ck))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = m5
	dd = c + 208
	de = c + 48
	df = c + 32
	j5 = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(de)+12))
	dh = 22
	w = 1020
	j6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dg)>>(uint(dh)%32))&w)+uint32(_consts[237])))
	di = *(*int32)(unsafe.Add(a, uint32(de)+8))
	dj = 14
	j7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(di)>>(uint(dj)%32))&w)+uint32(_consts[238])))
	dk = *(*int32)(unsafe.Add(a, uint32(de)+4))
	dl = 6
	j8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dk)>>(uint(dl)%32))&w)+uint32(_consts[239])))
	dm = *(*int32)(unsafe.Add(a, uint32(de)))
	dn = 255
	do = 2
	j9 = *(*int32)(unsafe.Add(a, uint32(dm&dn<<(uint(do)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(dd))) = j5 ^ (j6 ^ (j7 ^ (j8 ^ j9)))
	ka = *(*int32)(unsafe.Add(a, uint32(df)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dm)>>(uint(dh)%32))&w)+uint32(_consts[237])))
	kc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dg)>>(uint(dj)%32))&w)+uint32(_consts[238])))
	kd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(di)>>(uint(dl)%32))&w)+uint32(_consts[239])))
	ke = *(*int32)(unsafe.Add(a, uint32(dk&dn<<(uint(do)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = ka ^ (kb ^ (kc ^ (kd ^ ke)))
	kf = *(*int32)(unsafe.Add(a, uint32(df)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dk)>>(uint(dh)%32))&w)+uint32(_consts[237])))
	kh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dm)>>(uint(dj)%32))&w)+uint32(_consts[238])))
	ki = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dg)>>(uint(dl)%32))&w)+uint32(_consts[239])))
	kj = *(*int32)(unsafe.Add(a, uint32(di&dn<<(uint(do)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = kf ^ (kg ^ (kh ^ (ki ^ kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(df)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(di)>>(uint(dh)%32))&w)+uint32(_consts[237])))
	km = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dk)>>(uint(dj)%32))&w)+uint32(_consts[238])))
	kn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dm)>>(uint(dl)%32))&w)+uint32(_consts[239])))
	ko = *(*int32)(unsafe.Add(a, uint32(dg&dn<<(uint(do)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = kk ^ (kl ^ (km ^ (kn ^ ko)))
	m6 = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(cm))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(ch))) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = na
	nb = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = nb
	dp = c + 208
	dq = c + 16
	kp = *(*int32)(unsafe.Add(a, uint32(c)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	ds = 22
	x = 1020
	kq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dr)>>(uint(ds)%32))&x)+uint32(_consts[237])))
	dt = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	du = 14
	kr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dt)>>(uint(du)%32))&x)+uint32(_consts[238])))
	dv = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	dw = 6
	ks = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dv)>>(uint(dw)%32))&x)+uint32(_consts[239])))
	dx = *(*int32)(unsafe.Add(a, uint32(dq)))
	dy = 255
	dz = 2
	kt = *(*int32)(unsafe.Add(a, uint32(dx&dy<<(uint(dz)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(dp))) = kp ^ (kq ^ (kr ^ (ks ^ kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dx)>>(uint(ds)%32))&x)+uint32(_consts[237])))
	kw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dr)>>(uint(du)%32))&x)+uint32(_consts[238])))
	kx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dt)>>(uint(dw)%32))&x)+uint32(_consts[239])))
	ky = *(*int32)(unsafe.Add(a, uint32(dv&dy<<(uint(dz)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = ku ^ (kv ^ (kw ^ (kx ^ ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dv)>>(uint(ds)%32))&x)+uint32(_consts[237])))
	kB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dx)>>(uint(du)%32))&x)+uint32(_consts[238])))
	kC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dr)>>(uint(dw)%32))&x)+uint32(_consts[239])))
	kD = *(*int32)(unsafe.Add(a, uint32(dt&dy<<(uint(dz)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = kz ^ (kA ^ (kB ^ (kC ^ kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dt)>>(uint(ds)%32))&x)+uint32(_consts[237])))
	kG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dv)>>(uint(du)%32))&x)+uint32(_consts[238])))
	kH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dx)>>(uint(dw)%32))&x)+uint32(_consts[239])))
	kI = *(*int32)(unsafe.Add(a, uint32(dr&dy<<(uint(dz)%32))+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(dp)+12)) = kE ^ (kF ^ (kG ^ (kH ^ kI)))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = iM ^ kJ
	kK = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = iL ^ kK
	kL = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = iK ^ kL
	kM = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(y))) = iJ ^ kM
	m.G0 = c + 240
	goto m
x:
	dP = l0 + H
	goto y
z:
	base.MemoryFill(m, dQ, int32(0), dE)
	goto A
B:
	base.MemoryCopy(m, c+192, l1+H, E)
	goto C
D:
	base.MemoryFill(m, dQ, int32(0), dE)
	goto E
F:
	base.MemoryCopy(m, dP, c+192, E)
	goto G
H:
	dD = 0
	goto b
c:
	if dF == 0 {
		goto H
	}
	dC = dF
	goto p
o:
	d1 = 0
	k5 = m.G0
	e = k5 - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(d1)
	dB = d1
I:
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = k7 + dB
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d3 = k9 + dB
	la = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	lb = k6 | (k8 ^ la)
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(lb)
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	d4 = 1
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d2+d4))))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(d3+d4))))
	lf = lc | (ld ^ le)
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(lf)
	d5 = dB + 2
	if d5 != 32 {
		dB = d5
		goto I
	}
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(lg)
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	d6 = 1
	li = lh - d6
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(li)
	lj = int32(*(*uint16)(unsafe.Add(a, _consts[241])))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	ll = int32(uint32(lj)>>2) ^ int32(uint32(lk)>>15)
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ll)
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	dF = lm - d6
	goto c
n:
	dV = 0
	kN = m.G0
	d = kN - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(dV)
	dA = dV
J:
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	kP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dW = kP + dA
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	kR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dX = kR + dA
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	kT = kO | (kQ ^ kS)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(kT)
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	dY = 1
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(dW+dY))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(dX+dY))))
	kX = kU | (kV ^ kW)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(kX)
	dZ = dA + 2
	if dZ != 16 {
		dA = dZ
		goto J
	}
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(kY)
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	d0 = 1
	k0 = kZ - d0
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k0)
	k1 = int32(*(*uint16)(unsafe.Add(a, _consts[241])))
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	k3 = int32(uint32(k1)>>2) ^ int32(uint32(k2)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k3)
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	dF = k4 - d0
	goto c
}
