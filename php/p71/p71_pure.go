//go:build !arm64 && !amd64

package p71

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p70"
	"math"
	"unsafe"
)

func Fn287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, u, d, v, i, j, e, k, w, x, y, l, z, A, B, C int32
	var D, n, f, E, F, G, o, p, H, q, I, J, K, L, r, g int32
	var N, O, h, s, P, Q, R, t, S, T, U, V, W, X, c int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((u-48)&255) <= 10 {
		goto c
	}
	j = b
d:
	e = 0
	switch b ^ -1 + j {
	case 0, 1:
		goto e
	case 2, 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
		c = e
	case 7:
		goto i
	}
b:
	return c
c:
	d = b + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = d + 1
	if uint32((v-48)&255) < 11 {
		d = i
		goto j
	}
	j = i - 1
	goto d
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Q != 58 {
		c = e
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if R != 58 {
		c = e
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	S = Fn27940(m, b, t, 10)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn27940(m, b+3, 0, 10)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn27940(m, b+6, 0, 10)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = U*60 + S*3600 + W
	goto b
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	g = Fn27940(m, b, r, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = base.I32_div_s(g, int32(10000))
	h = 100
	s = base.I32_div_s(g, h)
	P = base.I32_rem_s(s, h)
	return O*3600 + (g - s*h) + P*60
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if H != 58 {
		c = e
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	I = Fn27940(m, b, q, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn27940(m, b+3, 0, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K*60 + I*3600
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if y == 58 {
		goto k
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	f = Fn27940(m, b, n, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 58 {
		goto l
	}
	o = 100
	p = base.I32_div_s(f, o)
	return p*3600 + (f-p*o)*60
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	w = Fn27940(m, b, k, 10)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w * 3600
	}
a:
	return 0
k:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	z = Fn27940(m, b, l, 10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn27940(m, b+2, 0, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return B*60 + z*3600
l:
	F = Fn27940(m, b+3, 0, 10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F*60 + f*3600
}
func Fn487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, bE, d, au, ad, bF, E, bG, av, aw, bH, ax, bI, F, ay, az int32
	var bJ, aA, aB, G, aC, bK, aD, aE, bL, aF, bM, H, aG, bN, aH, aI int32
	var bO, I, ae, bP, bQ, aJ, bR, bS, J, K, L, af, ag, ah, ai, bT int32
	var u, aK, aL, b, bU, aj, bV, aM, aN, aO, c, bW, v, bX, aP, bY int32
	var g, bZ, aQ, aR, h, b0, b1, b2, b3, b4, b5, b6, b7, b8, f, aS int32
	var b9, aT, aU, ca, w, aV, cb, N, cc, cd, aW, ce, cf, aX, cg, ch int32
	var ci, aY, cj, aZ, ck, cl, cm, cn, a0, co, a1, cp, a2, ak, cq, a3 int32
	var cr, a4, a5, cs, ct, a6, cu, cv, cw, cx, cy, i, y, cz, cA, cB int32
	var cC, cD, z, al, cE, cF, a7, a8, A, O, cG, cH, cI, e, am, cJ int32
	var P, a9, ba, cK, cL, cM, bb, cN, an, bc, cO, cP, cQ, bd, cR, cS int32
	var cT, n, cU, be, B, Q, cV, cW, cX, C, ao, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, bf, bg, bh, bi, c6, bj, c7, R, c8, o, bk, c9, da int32
	var db, dc, dd, de, df, dg, S, dh, di, dj, dk, dl, dm, ap, T, dn int32
	var do, dp, dq, dr, bl, ds, dt, du, dv, dw, dx, bm, dy, aq, dz, dA int32
	var dB, dC, dD, bn, dE, dF, dG, dH, dI, bo, bp, bq, dJ, br, dK, dL int32
	var dM, dN, bs, dO, bt, j, bu, dP, bv, U, dQ, dR, ar, dS, D, dT int32
	var dU, bw, dV, dW, t, bx, as, dX, dY, dZ, d0, at, V, W, X, Y int32
	var Z, aa, ab, by, d1, bz, bA, d2, x, bB, d3, ac, d4, d5, bC, d6 int32
	var d7, p, q, r, k, l, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var bD int32
	_, _, _ = d9, eb, ed
	s = 0
	bE = m.G0
	d = bE - 16
	m.G0 = d
	au = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ad-6) <= 4294967292 {
		goto C
	}
	E = l0 + 48
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bG != 6 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	if ax != 0 {
		F = ax
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, 12))
	aA = 0
	aB = bI
E:
	G = l0 - -64
	aC = 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bK != 6 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if aF != 0 {
		H = aF
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, 12))
	aH = bM
	aI = 0
G:
	if ad == 3 {
		u = 0
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bO != 1 {
		goto H
	}
	I = 0
I:
	if ad != 5 {
		u = I
		goto e
	}
	ae = l0 + 112
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bP == 4 {
		goto J
	}
	aJ = 5
	bR = Fn9548(m, ae, d+8, aJ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		u = I
		goto e
	}
	J = 0
	K = ae
	L = aJ
g:
	af = J
	ag = K
	ah = L
	ai = 9
o:
	Fn9525(m, ai, ah, 0, af, ag)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bD = d
K:
	m.G0 = bD + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aK = l0 + 80
	aL = 0
	b = Fn517(m, aK, d+15, 3, aL, aL)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if b == 0 {
		goto L
	}
	if u != 0 {
		goto M
	}
	aM = aK
N:
	aN = 0
	if u != 0 {
		goto O
	}
	aO = 3
P:
	c = Fn526(m, aM, aN, 9355702, aN, aO)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if c == 0 {
		goto Q
	}
	g = Fn531(m, aA+16, aB, 1, 8622652)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if g != 0 {
		goto R
	}
	aQ = c
S:
	aR = 0
	p = aQ
	q = aR
	r = aR
	k = d
	l = b
b:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d9 = Fn14230(m, d8)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = Fn14230(m, q)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = Fn14230(m, r)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if l == 0 {
		goto p
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if ef&1 == 0 {
		goto p
	}
	Fn17028(m, l)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
p:
	Fn15598(m, p)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bD = k
	goto K
C:
	Fn9524(m, 3, 5)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		af = s
		ag = s
		ah = s
		ai = au
		goto o
	}
a:
	return
m:
	ay = 16
	az = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bJ = Fn27955(m, F+ay)
	a = m.M
	if az == bJ {
		aA = F
		aB = az
		goto E
	}
	J = ay
	K = E
	L = 1
	goto g
D:
	av = 1
	aw = Fn9542(m, E, av)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aw != 0 {
		F = aw
		goto m
	}
	J = 16
	K = E
	L = av
	goto g
n:
	aG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bN = Fn27955(m, H+16)
	a = m.M
	if aG == bN {
		aH = aG
		aI = H
		goto G
	}
	af = aC
	ag = G
	ah = 2
	ai = 9
	goto o
F:
	aD = 2
	aE = Fn9542(m, G, aD)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aE == 0 {
		J = aC
		K = G
		L = aD
		goto g
	}
	H = aE
	goto n
H:
	I = l0 + 96
	goto I
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bQ
	u = I
	goto e
R:
	h = Fn531(m, aI+16, aH, 2, 8425703)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if h == 0 {
		goto T
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch b1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	Fn9533(m, 5, 8470206, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	p = c
	q = g
	r = h
	k = d
	l = b
	goto b
L:
	aj = 0
	Fn8924(m, aj, 2, 8897616, aj)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aQ = aj
	goto S
M:
	aM = u
	goto N
O:
	aO = 4
	goto P
Q:
	v = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if bX != 0 {
		p = v
		q = v
		r = v
		k = d
		l = b
		goto b
	}
	aP = 0
	Fn8924(m, aP, 2, 8408324, aP)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	p = v
	q = v
	r = v
	k = d
	l = b
	goto b
T:
	p = c
	q = g
	r = 0
	k = d
	l = b
	goto b
h:
	if f == 0 {
		goto X
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = Fn16077(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aX == 23 {
		goto q
	}
	if aX == 1059 {
		goto q
	}
	Fn14959(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn14960(m, 8984962, 921, 8452454)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aY = 0
	Fn14961(m, 46, 146, aY, aY)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	V = c
	W = g
	X = f
	Y = h
	Z = d
	aa = b
	ab = 0
i:
	if ab != 0 {
		goto Y
	}
	by = Fn14949(m)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if by == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	if bz == 0 {
		goto Z
	}
	x = bz
aa:
	bB = by
ab:
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+64))
	ac = base.I32_rem_s(d3+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = ac
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if d4 == ac {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(x+ac<<2))) = bB
	bC = Fn14949(m)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if bC != 0 {
		bB = bC
		goto ab
	}
r:
	Fn14552(m, X)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	p = V
	q = W
	r = Y
	k = Z
	l = aa
	goto b
U:
	b7 = Fn554(m, g)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	f = b7
	goto h
V:
	b4 = Fn555(m, g, d+4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	f = b4
	goto h
W:
	b2 = Fn553(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	f = b2
	goto h
X:
	aS = Fn14949(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aS == 0 {
		p = c
		q = g
		r = h
		k = d
		l = b
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if aT == 0 {
		goto ae
	}
	w = aT
af:
	aV = aS
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(w)+64))
	N = base.I32_rem_s(cb+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = N
	cc = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if cc == N {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(w+N<<2))) = aV
	aW = Fn14949(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aW != 0 {
		aV = aW
		goto ag
	}
	p = c
	q = g
	r = h
	k = d
	l = b
	goto b
ae:
	aU = Fn9514(m, 1, 72)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = aU
	w = aU
	goto af
ah:
	cd = base.I32_rem_s(base.I32_extend8_s(N+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = cd
	goto ai
q:
	aZ = Fn14557(m, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aZ != 0 {
		goto aj
	}
ak:
	Fn14959(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn14960(m, 8984962, 122, 8460137)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a0 = 0
	Fn14961(m, 46, 127, a0, a0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	V = c
	W = g
	X = f
	Y = h
	Z = d
	aa = b
	ab = 0
	goto i
al:
	a1 = Fn14543(m, f)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = base.B2i32(b == a2)
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = a2
	if b != 0 {
		goto s
	}
	if c != 0 {
		goto s
	}
	if h == 0 {
		at = 1
		goto t
	}
s:
	if c != 0 {
		goto am
	}
an:
	bx = 0
	as = Fn14559(m, f, bx)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if as == 0 {
		V = c
		W = g
		X = f
		Y = h
		Z = d
		aa = b
		ab = bx
		goto i
	}
	dY = Fn14597(m, h, as, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn14256(m, as)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	at = dY
t:
	V = c
	W = g
	X = f
	Y = h
	Z = d
	aa = b
	ab = at
	goto i
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cl != 0 {
		goto al
	}
	goto ak
am:
	ak = 0
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = Fn16077(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if a3 == 1059 {
		goto ao
	}
	a4 = ak
ap:
	if a3 == 23 {
		goto aq
	}
	a5 = a4
ar:
	switch a5 - 1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	Fn14959(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn14960(m, 8974657, 57, 8808534)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a6 = 0
	Fn14961(m, 46, 107, a6, a6)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	i = 0
u:
	y = Fn14543(m, f)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if y == 0 {
		z = s
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+20))
	Fn15843(m, cA, cB, 8984962, 760)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	if i == 0 {
		z = s
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(y)+32))
	z = base.B2i32(cD != 0)
v:
	al = Fn14545(m, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if al != -1 {
		goto au
	}
	Fn14959(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn14960(m, 8984962, 770, 8609757)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bw = 0
	Fn14961(m, 46, 125, bw, bw)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	t = 0
d:
	if t == 0 {
		at = ak
		goto t
	}
	goto an
at:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	i = cy
	goto u
as:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	i = cw
	goto u
ao:
	a4 = 2
	goto ap
aq:
	a5 = 1
	goto ar
w:
	Fn14946(m)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	t = 1
	goto d
au:
	if i == 0 {
		goto av
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = cF
aw:
	if 0 < a7 {
		goto ax
	}
ay:
	Fn14959(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn14960(m, 8984962, 837, 8609757)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 46, 132, ar, ar)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	D = ar
f:
	t = D
	goto d
av:
	a7 = -1
	goto aw
ax:
	a8 = ak
	A = s
az:
	O = 0
	if i == O {
		e = O
		goto j
	}
	if A < 0 {
		e = O
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if cG <= A {
		e = O
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+A<<2)))
	e = cI
j:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cJ = m.G0
	P = cJ - 16
	m.G0 = P
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	if ba == 0 {
		goto k
	}
	cK = m.T0[ba].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 11, am, P+12)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK <= 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	an = cM
x:
	m.G0 = P + 16
	if an == 0 {
		j = a8
		goto c
	}
	switch am - 1 {
	case 0:
		goto aA
	default:
	case 4:
		goto aB
	}
	if b == 0 {
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dB != 0 {
		goto aC
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dH = Fn14587(m, dG, b)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bo = dH
aD:
	if bo == 0 {
		goto y
	}
	j = 1
c:
	bu = A + 1
	if i == 0 {
		goto aE
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = dP
aF:
	if bu < bv {
		a8 = j
		A = bu
		goto az
	}
	U = 0
	if z|(base.B2i32(j == U)|base.B2i32(b|al != U)) == U {
		goto w
	}
	if j != 0 {
		D = U
		goto f
	}
	goto ay
k:
	bb = Fn14545(m, c)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if bb < 0 {
		an = 0
		goto x
	}
	an = base.B2i32(bb == am)
	goto x
aB:
	if b == 0 {
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp != 5 {
		goto aG
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	dw = Fn14587(m, dv, b)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bm = dw
aH:
	if bm == 0 {
		goto z
	}
	j = 1
	goto c
aA:
	bc = 1
	cO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cO != bc {
		goto aI
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	n = cT
aJ:
	if n == 0 {
		goto aK
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	be = cU
aL:
	if be <= 0 {
		j = bc
		goto c
	}
	B = 0
aM:
	Q = 0
	if n == Q {
		C = Q
		goto l
	}
	if B < 0 {
		C = Q
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if cV <= B {
		C = Q
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+B<<2)))
	C = cX
l:
	if b == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	switch cY {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
		bf = -1
	}
aP:
	bg = bf
aQ:
	if bg == 0 {
		goto A
	}
	bh = 1
	bi = B + bh
	if n == 0 {
		goto aR
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = c6
aS:
	if bi < bj {
		B = bi
		goto aM
	}
	j = bh
	goto c
aI:
	Fn14959(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn14960(m, 8981903, 43, 8533740)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bd = 0
	Fn14961(m, 46, 181, bd, bd)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	n = 0
	goto aJ
aK:
	be = -1
	goto aL
aT:
	Fn14537(m, e, c)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	R = 0
	c8 = m.G0
	o = c8 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	bk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	db = Fn14542(m, e, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		ap = R
		T = R
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = Fn14539(m, o+12, o+8, c9, da, dd, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		goto aU
	}
	S = Fn14543(m, f)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+20))
	Fn15843(m, di, dj, 8981903, 275)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = dm
	ap = R
	T = 1
B:
	Fn15841(m, ap, 8981903, 281)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.G0 = o + 16
	Fn14537(m, e, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if T <= 0 {
		goto aV
	}
aW:
	t = base.B2i32(0 < T)
	goto d
A:
	goto aT
aO:
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = Fn14569(m, c3, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bf = c4
	goto aP
aN:
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c0 = Fn14568(m, cZ, b)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bg = c0
	goto aQ
aR:
	bj = -1
	goto aS
aU:
	dg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ap = dg
	T = 0
	goto B
aV:
	if b == 0 {
		j = 1
		goto c
	}
	goto aW
z:
	Fn14532(m, e, c)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aq = Fn14548(m, f, e)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn14532(m, e, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if b != 0 {
		D = aq
		goto f
	}
	if 0 < aq {
		D = aq
		goto f
	}
	j = 1
	goto c
aG:
	Fn14959(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn14960(m, 8981880, 43, 8627060)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bl = 0
	Fn14961(m, 46, 197, bl, bl)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bm = -2
	goto aH
y:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bq + 1
	if base.B2i32(bp < bq) == 0 {
		t = bp
		goto d
	}
	Fn14547(m, e, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	br = Fn14548(m, f, e)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn14547(m, e, 0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if b != 0 {
		goto aX
	}
	bt = 1
	if base.B2i32(0 < br)&(z|base.B2i32(al != 0)) != 0 {
		D = bt
		goto f
	}
	j = bt
	goto c
aC:
	Fn14959(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn14960(m, 8974657, 511, 8627028)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bn = 0
	Fn14961(m, 46, 124, bn, bn)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bo = -2
	goto aD
aX:
	if z == 0 {
		goto w
	}
	if 0 < br {
		t = 1
		goto d
	}
	Fn14959(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn14960(m, 8984962, 815, 8609757)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bs = 0
	Fn14961(m, 46, 112, bs, bs)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	t = 0
	goto d
aE:
	bv = -1
	goto aF
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto r
Z:
	bA = Fn9514(m, 1, 72)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bA
	x = bA
	goto aa
ac:
	d5 = base.I32_rem_s(base.I32_extend8_s(ac+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = d5
	goto ad
}
func Fn1965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eS, l, at, eT, au, eU, av, o, eV, eW, aw, eX, b5, eY, bj, bk int32
	var b6, b7, b8, ax, b9, ay, ca, eZ, bl, e0, e1, e2, bm, e3, e4, e5 int32
	var e6, cb, e7, bn, e8, e9, fa, bo, fb, fc, fd, fe, cc, ff, fg, b int32
	var bp, c, fh, fi, fj, ac, p, g, fk, fl, cd, ce, s, t, az, fm int32
	var fn, fo, fp, fq, fr, cf, fs, ft, fu, fv, fw, ad, I, fx, J, cg int32
	var ch, ci, cj, ck, cl, aA, fy, aB, fz, cm, fA, fB, cn, fC, fD, co int32
	var fE, fF, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, aC, aD, K, L, aE, fG, fH, fI, fJ, fK, fL, cE, fM, fN, fO int32
	var fP, fQ, ae, N, fR, O, cF, cG, cH, cI, cJ, cK, aF, fS, aG, fT int32
	var cL, fU, fV, cM, fW, fX, cN, fY, fZ, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, u, af, bq, br, v, c1, P, aH, f0, f1 int32
	var f2, f3, f4, f5, c2, f6, f7, f8, f9, ga, ag, Q, gb, R, c3, c4 int32
	var c5, c6, c7, c8, aI, gc, aJ, gd, c9, ge, gf, da, gg, gh, db, gi int32
	var gj, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, bs int32
	var bt, S, T, aK, gk, gl, gm, gn, gp, gq, dq, gr, gs, gt, gu, gv int32
	var ah, U, gw, V, dr, ds, dt, du, dv, dw, aL, gx, aM, gy, dx, gz int32
	var gA, dy, gB, gC, dz, gD, gE, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, aN, bu, dN, bv, bw, gF, gG, gH, gI, gJ, w, gK int32
	var bx, aO, by, gL, q, h, x, gM, dO, y, bz, bA, aP, bB, gN, gO int32
	var dP, gP, dQ, gQ, dR, gR, dS, dT, dU, dV, dW, dX, bC, dY, dZ, bD int32
	var bE, aQ, gS, d0, z, bF, bG, aR, bH, gT, gU, d1, gV, d2, gW, d3 int32
	var gX, d4, d5, d6, d7, d8, d9, bI, ea, eb, bJ, n, gY, gZ, g0, g1 int32
	var g2, g3, ec, g4, g5, g6, g7, g8, ai, d, g9, aS, W, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, aj, f, A, hl, aT, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, ak, i, hx, ed, aU, hy, aV, aW int32
	var hz, hA, hB, hC, hD, hE, ee, hF, hG, hH, hI, hJ, al, k, hK, aX int32
	var aY, B, j, aZ, a0, a1, r, a2, hL, a3, hM, a4, hN, a5, hO, hP int32
	var hQ, a6, hR, bK, hS, a7, hT, hU, hV, hW, hX, a8, hY, hZ, h0, h1 int32
	var h2, h3, bL, ef, bM, bN, eg, eh, bO, h4, ei, C, bP, bQ, a9, bR int32
	var h5, h6, ej, h7, ek, h8, el, h9, em, en, eo, ep, eq, er, bS, es int32
	var et, bT, ia, e, bU, eu, D, E, ba, ib, ic, id, ie, ig, ih, ev int32
	var ii, ij, ik, il, im, am, ew, ex, ey, bb, ez, eA, bc, X, Y, bd int32
	var in, io, ip, iq, ir, is, eB, it, iu, iv, iw, ix, an, eC, eD, F int32
	var bV, ao, bW, G, eE, Z, be, iy, iz, iA, iB, iC, iD, eF, iE, iF int32
	var iG, iH, iI, ap, eG, eH, eI, bX, bY, aa, ab, bf, iJ, iK, iL, iM int32
	var iN, iO, eJ, iP, iQ, iR, iS, iT, aq, eK, eL, bg, bZ, eM, b0, b1 int32
	var iU, iV, iW, iX, iY, H, iZ, b2, bh, b3, i0, i1, i2, i3 int32
	var eN, i4, b4, bi, ar float64
	var as, eO, eP, eQ, eR float32
	_ = i1
	eS = m.G0
	l = eS - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = -1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(at-5) <= 4294967291 {
		goto K
	}
	av = l0 + 48
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eV == 8 {
		goto L
	}
	bl = o
M:
	if bl == 0 {
		goto N
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Fn9525(m, 3, 1, e1+16, 0, av)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
c:
	m.G0 = l + 16
	return
K:
	Fn9524(m, 1, 4)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	au = 0
	Fn9525(m, 1, au, au, au, au)
	a = m.M
	eU = m.ExcPending
	if eU == 0 {
		goto c
	}
a:
	return
q:
	eN = float64(0.5)
	if at == 1 {
		ar = eN
		goto d
	}
	bm = l0 - -64
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if e3 == 4 {
		goto O
	}
	e5 = Fn9548(m, bm, l+12, 2)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 != 0 {
		goto u
	}
	cb = 0
	Fn9525(m, 9, 2, cb, cb, bm)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto c
L:
	if o == 0 {
		goto q
	}
	eW = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if aw == o {
		goto q
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if eX&1 != 0 {
		goto P
	}
	b8 = aw
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = base.B2i32(ax == o)
	if ax == o {
		ay = b9
		goto r
	}
	if ax != 0 {
		b8 = ax
		goto Q
	}
	ay = b9
r:
	ca = ay
R:
	if ca != 0 {
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[2]))
	bl = eZ
	goto M
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)+272))
	if b5 == 0 {
		goto S
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+288))
	bj = eY
	bk = b5 - 1
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	b7 = base.B2i32(b6 == o)
	if b6 == o {
		ay = b7
		goto r
	}
	if bk != 0 {
		bj = bj + 4
		bk = bk - 1
		goto T
	}
	ay = b7
	goto r
S:
	ca = 0
	goto R
N:
	Fn9525(m, 9, 1, 0, 18, av)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto c
d:
	fg = *(*int32)(unsafe.Add(a, uint32(av)))
	b = *(*int32)(unsafe.Add(a, uint32(fg-8)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 5 <= uint32(bp) {
		goto U
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bp - 2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	e = ia
b:
	if 0 < q {
		goto Y
	}
	eA = 0
	if h|q == eA {
		bh = eA
		goto s
	}
	F = 0
	bV = q - 1
	ao = q
v:
	bW = 0
	if h <= bW {
		goto Z
	}
	G = bW
aa:
	eE = base.B2i32(ao <= F)
	if eE == 0 {
		goto ab
	}
ac:
	eI = G + 1
	if eI != h {
		G = eI
		goto aa
	}
	bX = h
ad:
	bY = h
ae:
	aa = bY - 1
	if eE == 0 {
		goto af
	}
ag:
	if 2 <= bY {
		bY = aa
		goto ae
	}
	bg = bX
	bZ = -1
w:
	eM = 1
	b0 = bV - F + eM
	b1 = bZ - bg + eM
	iU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if iU != 0 {
		goto ah
	}
	iX = Fn2106(m, b1, b0)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	H = iX
ai:
	if H == 0 {
		bh = 0
		goto s
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))) = b2
	Fn2133(m, H, b, b2, b2, bg, F, b1, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))) = iZ
	bh = H
s:
	b3 = bh
aj:
	if b3 == 0 {
		goto ak
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[2]))
	i1 = Fn9569(m, l1, i0)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(i3-8))) = b3
	goto c
u:
	if uint32(at) < 3 {
		ar = eN
		goto d
	}
	bn = l0 + 80
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if e8 == 5 {
		goto al
	}
	b4 = Fn9551(m, bn, 3)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if base.F64_eq(b4, b4) != 0 {
		bi = b4
		goto x
	}
	Fn9525(m, 9, 3, 0, 20, bn)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto c
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e4
	goto u
x:
	if at != 4 {
		ar = bi
		goto d
	}
	bo = l0 + 96
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if fb == 4 {
		goto am
	}
	fd = Fn9548(m, bo, l+8, 4)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != 0 {
		ar = bi
		goto d
	}
	cc = 0
	Fn9525(m, 9, 4, cc, cc, bo)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
al:
	i4 = *(*float64)(unsafe.Add(a, uint32(bn)))
	bi = i4
	goto x
am:
	fc = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = fc
	ar = bi
	goto d
U:
	if bp == 5 {
		goto an
	}
	Fn9533(m, 2, 8853634, 0)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto c
an:
	c = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 <= c {
		goto ao
	}
ap:
	Fn9533(m, 4, 8853556, 0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto c
y:
	ac = 0
	as = base.F32_demote_f64(ar)
	if base.F32_gt(as, float32(100)) != 0 {
		aO = ac
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if fk == 0 {
		goto aq
	}
ar:
	if 0 < p {
		goto as
	}
	if g|p == 0 {
		aO = ac
		goto t
	}
	u = ac
	af = p
	bq = p - 1
z:
	br = 0
	if g <= br {
		goto at
	}
	v = br
au:
	c1 = base.B2i32(af <= u)
	if c1 == 0 {
		goto av
	}
aw:
	dp = v + 1
	if dp != g {
		v = dp
		goto au
	}
	bs = g
ax:
	bt = g
ay:
	S = bt - 1
	if c1 == 0 {
		goto az
	}
aA:
	if 2 <= bt {
		bt = S
		goto ay
	}
	aN = bs
	bu = -1
A:
	dN = 1
	bv = bq - u + dN
	bw = bu - aN + dN
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gF != 0 {
		goto aB
	}
	gI = Fn2106(m, bw, bv)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	w = gI
aC:
	if w == 0 {
		by = 0
		goto B
	}
	gK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5]))) = bx
	Fn2133(m, w, b, bx, bx, aN, u, bw, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5]))) = gK
	aO = w
t:
	by = aO
B:
	b3 = by
	goto aj
ao:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if fh != 0 {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < fi {
		goto y
	}
	goto ap
aq:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fl) <= uint32(c) {
		aO = ac
		goto t
	}
	goto ar
C:
	aD = p
aD:
	K = aD - 1
	if g <= 0 {
		goto D
	}
	L = 0
aE:
	aE = 0
	fG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if K < fG {
		ae = aE
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if fH < K {
		ae = aE
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if L < fI {
		ae = aE
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if fJ < L {
		ae = aE
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if fK != 0 {
		goto aF
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+K<<2)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+L))))
	ae = fQ
e:
	N = ae
aG:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if fR != 0 {
		goto aH
	}
	cJ = b + 6200
	cK = 2
	aF = N << (uint(cK) % 32)
	fS = *(*int32)(unsafe.Add(a, uint32(cJ+aF)))
	aG = c << (uint(cK) % 32)
	fT = *(*int32)(unsafe.Add(a, uint32(cJ+aG)))
	cL = b + 2064
	fU = *(*int32)(unsafe.Add(a, uint32(cL+aF)))
	fV = *(*int32)(unsafe.Add(a, uint32(aG+cL)))
	cM = b + 1040
	fW = *(*int32)(unsafe.Add(a, uint32(cM+aF)))
	fX = *(*int32)(unsafe.Add(a, uint32(aG+cM)))
	cN = b + 16
	fY = *(*int32)(unsafe.Add(a, uint32(cN+aF)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cN+aG)))
	cO = fY
	cP = fU
	cQ = fV
	cR = fX
	cS = fS
	cT = fT
	cU = fW
	cV = fZ
aI:
	eP = base.F32_div(as, float32(100))
	cW = cR - cU
	cX = cV - cO
	cY = cQ - cP
	cZ = (cT - cS) << 1
	if cW*cW+cX*cX+cY*cY+cZ*cZ <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eP, eP), float32(260100))) {
		goto aJ
	}
	u = aC
	af = aD
	bq = K
	goto z
as:
	cd = 0
	if cd < g {
		goto aK
	}
	ce = cd
aL:
	s = ac
aM:
	if base.B2i32(g <= 0) == 0 {
		goto aN
	}
aO:
	cC = s + 1
	if cC != p {
		s = cC
		goto aM
	}
	cD = ce
	aC = p
aP:
	if aC != p {
		goto C
	}
	if cD != g {
		goto C
	}
	by = 0
	goto B
aK:
	ce = g
	goto aL
aN:
	t = 0
aQ:
	az = 0
	fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if s < fm {
		ad = az
		goto f
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if fn < s {
		ad = az
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if t < fo {
		ad = az
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if fp < t {
		ad = az
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if fq != 0 {
		goto aR
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+s<<2)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv+t))))
	ad = fw
f:
	I = ad
aS:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if fx != 0 {
		goto aT
	}
	ck = b + 6200
	cl = 2
	aA = I << (uint(cl) % 32)
	fy = *(*int32)(unsafe.Add(a, uint32(ck+aA)))
	aB = c << (uint(cl) % 32)
	fz = *(*int32)(unsafe.Add(a, uint32(ck+aB)))
	cm = b + 2064
	fA = *(*int32)(unsafe.Add(a, uint32(cm+aA)))
	fB = *(*int32)(unsafe.Add(a, uint32(aB+cm)))
	cn = b + 1040
	fC = *(*int32)(unsafe.Add(a, uint32(cn+aA)))
	fD = *(*int32)(unsafe.Add(a, uint32(aB+cn)))
	co = b + 16
	fE = *(*int32)(unsafe.Add(a, uint32(co+aA)))
	fF = *(*int32)(unsafe.Add(a, uint32(co+aB)))
	cp = fE
	cq = fA
	cr = fB
	cs = fD
	ct = fy
	cu = fz
	cv = fC
	cw = fF
aU:
	eO = base.F32_div(as, float32(100))
	cx = cs - cv
	cy = cw - cp
	cz = cr - cq
	cA = (cu - ct) << 1
	if base.B2i32(cx*cx+cy*cy+cz*cz+cA*cA <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eO, eO), float32(260100)))) == 0 {
		cD = t
		aC = s
		goto aP
	}
	cB = t + 1
	if g != cB {
		t = cB
		goto aQ
	}
	goto aO
aR:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	cf = 2
	fs = *(*int32)(unsafe.Add(a, uint32(fr+s<<(uint(cf)%32))))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+t<<(uint(cf)%32))))
	I = ft
	goto aS
aT:
	J = 255
	cg = 24
	ch = 127
	ci = 8
	cj = 16
	cp = int32(uint32(I)>>(uint(cj)%32)) & J
	cq = I & J
	cr = c & J
	cs = int32(uint32(c)>>(uint(ci)%32)) & J
	ct = int32(uint32(I)>>(uint(cg)%32)) & ch
	cu = int32(uint32(c)>>(uint(cg)%32)) & ch
	cv = int32(uint32(I)>>(uint(ci)%32)) & J
	cw = int32(uint32(c)>>(uint(cj)%32)) & J
	goto aU
aV:
	u = aC
	af = 0
	bq = -1
	goto z
D:
	if base.B2i32(aD < 2) == 0 {
		aD = K
		goto aD
	}
	goto aV
aF:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	cE = 2
	fM = *(*int32)(unsafe.Add(a, uint32(fL+K<<(uint(cE)%32))))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+L<<(uint(cE)%32))))
	N = fN
	goto aG
aH:
	O = 255
	cF = 24
	cG = 127
	cH = 8
	cI = 16
	cO = int32(uint32(N)>>(uint(cI)%32)) & O
	cP = N & O
	cQ = c & O
	cR = int32(uint32(c)>>(uint(cH)%32)) & O
	cS = int32(uint32(N)>>(uint(cF)%32)) & cG
	cT = int32(uint32(c)>>(uint(cF)%32)) & cG
	cU = int32(uint32(N)>>(uint(cH)%32)) & O
	cV = int32(uint32(c)>>(uint(cI)%32)) & O
	goto aI
aJ:
	c0 = L + 1
	if c0 != g {
		L = c0
		goto aE
	}
	goto D
at:
	aN = br
	bu = g - 1
	goto A
av:
	P = u
aW:
	aH = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if P < f0 {
		ag = aH
		goto g
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if f1 < P {
		ag = aH
		goto g
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if v < f2 {
		ag = aH
		goto g
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if f3 < v {
		ag = aH
		goto g
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if f4 != 0 {
		goto aX
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+P<<2)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9+v))))
	ag = ga
g:
	Q = ag
aY:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gb != 0 {
		goto aZ
	}
	c7 = b + 6200
	c8 = 2
	aI = Q << (uint(c8) % 32)
	gc = *(*int32)(unsafe.Add(a, uint32(c7+aI)))
	aJ = c << (uint(c8) % 32)
	gd = *(*int32)(unsafe.Add(a, uint32(c7+aJ)))
	c9 = b + 2064
	ge = *(*int32)(unsafe.Add(a, uint32(c9+aI)))
	gf = *(*int32)(unsafe.Add(a, uint32(aJ+c9)))
	da = b + 1040
	gg = *(*int32)(unsafe.Add(a, uint32(da+aI)))
	gh = *(*int32)(unsafe.Add(a, uint32(aJ+da)))
	db = b + 16
	gi = *(*int32)(unsafe.Add(a, uint32(db+aI)))
	gj = *(*int32)(unsafe.Add(a, uint32(db+aJ)))
	dc = gi
	dd = ge
	de = gf
	df = gh
	dg = gc
	dh = gd
	di = gg
	dj = gj
a0:
	eQ = base.F32_div(as, float32(100))
	dk = df - di
	dl = dj - dc
	dm = de - dd
	dn = (dh - dg) << 1
	if base.B2i32(dk*dk+dl*dl+dm*dm+dn*dn <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eQ, eQ), float32(260100)))) == 0 {
		bs = v
		goto ax
	}
	do = P + 1
	if af != do {
		P = do
		goto aW
	}
	goto aw
aX:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	c2 = 2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+P<<(uint(c2)%32))))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+v<<(uint(c2)%32))))
	Q = f7
	goto aY
aZ:
	R = 255
	c3 = 24
	c4 = 127
	c5 = 8
	c6 = 16
	dc = int32(uint32(Q)>>(uint(c6)%32)) & R
	dd = Q & R
	de = c & R
	df = int32(uint32(c)>>(uint(c5)%32)) & R
	dg = int32(uint32(Q)>>(uint(c3)%32)) & c4
	dh = int32(uint32(c)>>(uint(c3)%32)) & c4
	di = int32(uint32(Q)>>(uint(c5)%32)) & R
	dj = int32(uint32(c)>>(uint(c6)%32)) & R
	goto a0
az:
	T = u
a1:
	aK = 0
	gk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if T < gk {
		ah = aK
		goto h
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if gl < T {
		ah = aK
		goto h
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if S < gm {
		ah = aK
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if gn < S {
		ah = aK
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gp != 0 {
		goto a2
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+T<<2)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu+S))))
	ah = gv
h:
	U = ah
a3:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gw != 0 {
		goto a4
	}
	dv = b + 6200
	dw = 2
	aL = U << (uint(dw) % 32)
	gx = *(*int32)(unsafe.Add(a, uint32(dv+aL)))
	aM = c << (uint(dw) % 32)
	gy = *(*int32)(unsafe.Add(a, uint32(dv+aM)))
	dx = b + 2064
	gz = *(*int32)(unsafe.Add(a, uint32(dx+aL)))
	gA = *(*int32)(unsafe.Add(a, uint32(aM+dx)))
	dy = b + 1040
	gB = *(*int32)(unsafe.Add(a, uint32(dy+aL)))
	gC = *(*int32)(unsafe.Add(a, uint32(aM+dy)))
	dz = b + 16
	gD = *(*int32)(unsafe.Add(a, uint32(dz+aL)))
	gE = *(*int32)(unsafe.Add(a, uint32(dz+aM)))
	dA = gD
	dB = gz
	dC = gA
	dD = gC
	dE = gx
	dF = gy
	dG = gB
	dH = gE
a5:
	eR = base.F32_div(as, float32(100))
	dI = dD - dG
	dJ = dH - dA
	dK = dC - dB
	dL = (dF - dE) << 1
	if base.B2i32(dI*dI+dJ*dJ+dK*dK+dL*dL <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eR, eR), float32(260100)))) == 0 {
		aN = bs
		bu = S
		goto A
	}
	dM = T + 1
	if af != dM {
		T = dM
		goto a1
	}
	goto aA
a2:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	dq = 2
	gr = *(*int32)(unsafe.Add(a, uint32(gq+T<<(uint(dq)%32))))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+S<<(uint(dq)%32))))
	U = gs
	goto a3
a4:
	V = 255
	dr = 24
	ds = 127
	dt = 8
	du = 16
	dA = int32(uint32(U)>>(uint(du)%32)) & V
	dB = U & V
	dC = c & V
	dD = int32(uint32(c)>>(uint(dt)%32)) & V
	dE = int32(uint32(U)>>(uint(dr)%32)) & ds
	dF = int32(uint32(c)>>(uint(dr)%32)) & ds
	dG = int32(uint32(U)>>(uint(dt)%32)) & V
	dH = int32(uint32(c)>>(uint(du)%32)) & V
	goto a5
aB:
	gG = Fn2107(m, bw, bv)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	w = gG
	goto aC
X:
	n = 0
	gY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if n < gY {
		ai = n
		goto i
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if gZ < n {
		ai = n
		goto i
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if n < g0 {
		ai = n
		goto i
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if g1 < n {
		ai = n
		goto i
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if g2 != 0 {
		goto a6
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+0)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+n))))
	ai = g8
i:
	d = ai
a7:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = g9 - 1
	W = 0
	ha = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if W < ha {
		aj = W
		goto j
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if hb < W {
		aj = W
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if aS < hc {
		aj = W
		goto j
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if hd < aS {
		aj = W
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if he != 0 {
		goto a8
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+0)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+aS))))
	aj = hk
j:
	f = aj
a9:
	A = 0
	hl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = hl - 1
	hm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if aT < hm {
		ak = A
		goto k
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if hn < aT {
		ak = A
		goto k
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if A < ho {
		ak = A
		goto k
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if hp < A {
		ak = A
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if hq != 0 {
		goto ba
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu+aT<<2)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+A))))
	ak = hw
k:
	i = ak
bb:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ed = 1
	aU = hx - ed
	hy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = hy - ed
	aW = 0
	hz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if aV < hz {
		al = aW
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if hA < aV {
		al = aW
		goto l
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if aU < hB {
		al = aW
		goto l
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if hC < aU {
		al = aW
		goto l
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if hD != 0 {
		goto bc
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+aV<<2)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+aU))))
	al = hJ
l:
	k = al
bd:
	if base.B2i32(f == i)&base.B2i32(k == f) != 0 {
		e = f
		goto b
	}
	if d != i {
		goto E
	}
	if d != k {
		goto E
	}
	e = d
	goto b
W:
	bE = 255
	aQ = 0
	gS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gS == aQ {
		goto be
	}
	bJ = 16777215
F:
	e = bJ
	goto b
V:
	x = 0
	gM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if gM == x {
		goto bf
	}
	bD = 0
G:
	e = bD
	goto b
bg:
	y = b + 6200
	bz = 1
	bA = -1
	aP = x
	bB = x
bh:
	gN = *(*int32)(unsafe.Add(a, uint32(y-3112)))
	if gN == 0 {
		goto bi
	}
	dX = bz
	bC = bA
	dY = aP
bj:
	dZ = bB + 1
	if dO != dZ {
		y = y + 4
		bz = dX
		bA = bC
		aP = dY
		bB = dZ
		goto bh
	}
	bD = bC
	goto G
bf:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < dO {
		goto bg
	}
	bD = -1
	goto G
bi:
	gO = *(*int32)(unsafe.Add(a, uint32(y-5160)))
	dP = gO - x
	gP = *(*int32)(unsafe.Add(a, uint32(y-6184)))
	dQ = gP - x
	gQ = *(*int32)(unsafe.Add(a, uint32(y-4136)))
	dR = gQ - x
	gR = *(*int32)(unsafe.Add(a, uint32(y)))
	dS = gR - x
	dT = dP*dP + dQ*dQ + dR*dR + dS*dS
	dU = bz | base.B2i32(dT < aP)
	if dU != 0 {
		goto bk
	}
	dV = aP
bl:
	if dU != 0 {
		goto bm
	}
	dW = bA
bn:
	dX = 0
	bC = dW
	dY = dV
	goto bj
bk:
	dV = dT
	goto bl
bm:
	dW = bB
	goto bn
bo:
	z = b + 6200
	bF = 1
	bG = -1
	aR = aQ
	bH = aQ
bp:
	gT = *(*int32)(unsafe.Add(a, uint32(z-3112)))
	if gT == 0 {
		goto bq
	}
	d9 = bF
	bI = bG
	ea = aR
br:
	eb = bH + 1
	if d0 != eb {
		z = z + 4
		bF = d9
		bG = bI
		aR = ea
		bH = eb
		goto bp
	}
	bJ = bI
	goto F
be:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < d0 {
		goto bo
	}
	bJ = -1
	goto F
bq:
	gU = *(*int32)(unsafe.Add(a, uint32(z-5160)))
	d1 = gU - bE
	gV = *(*int32)(unsafe.Add(a, uint32(z-6184)))
	d2 = gV - bE
	gW = *(*int32)(unsafe.Add(a, uint32(z-4136)))
	d3 = gW - bE
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	d4 = gX - aQ
	d5 = d1*d1 + d2*d2 + d3*d3 + d4*d4
	d6 = bF | base.B2i32(d5 < aR)
	if d6 != 0 {
		goto bs
	}
	d7 = aR
bt:
	if d6 != 0 {
		goto bu
	}
	d8 = bG
bv:
	d9 = 0
	bI = d8
	ea = d7
	goto br
bs:
	d7 = d5
	goto bt
bu:
	d8 = bH
	goto bv
a6:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	ec = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+ec)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+ec)))
	d = g5
	goto a7
a8:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	hg = *(*int32)(unsafe.Add(a, uint32(hf+0)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg+aS<<2)))
	f = hh
	goto a9
ba:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	hs = *(*int32)(unsafe.Add(a, uint32(hr+aT<<2)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+0)))
	i = ht
	goto bb
bc:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	ee = 2
	hF = *(*int32)(unsafe.Add(a, uint32(hE+aV<<(uint(ee)%32))))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+aU<<(uint(ee)%32))))
	k = hG
	goto bd
E:
	if d == f {
		goto bw
	}
	if d == i {
		goto bx
	}
	if d == k {
		goto by
	}
	if i == f {
		e = f
		goto b
	}
	if k == f {
		e = f
		goto b
	}
	if i == k {
		goto bz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if hK != 0 {
		goto bA
	}
	a1 = b + 6200
	r = 2
	a2 = d << (uint(r) % 32)
	hL = *(*int32)(unsafe.Add(a, uint32(a1+a2)))
	a3 = f << (uint(r) % 32)
	hM = *(*int32)(unsafe.Add(a, uint32(a1+a3)))
	a4 = i << (uint(r) % 32)
	hN = *(*int32)(unsafe.Add(a, uint32(a1+a4)))
	a5 = b + 2064
	hO = *(*int32)(unsafe.Add(a, uint32(a5+a2)))
	hP = *(*int32)(unsafe.Add(a, uint32(a3+a5)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a4+a5)))
	a6 = k << (uint(r) % 32)
	hR = *(*int32)(unsafe.Add(a, uint32(a5+a6)))
	bK = 4
	hS = base.I32_div_s(hO+hP+hQ+hR+r, bK)
	a7 = b + 1040
	hT = *(*int32)(unsafe.Add(a, uint32(a7+a2)))
	hU = *(*int32)(unsafe.Add(a, uint32(a3+a7)))
	hV = *(*int32)(unsafe.Add(a, uint32(a4+a7)))
	hW = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	hX = base.I32_div_s(hT+hU+hV+hW+r, bK)
	a8 = b + 16
	hY = *(*int32)(unsafe.Add(a, uint32(a2+a8)))
	hZ = *(*int32)(unsafe.Add(a, uint32(a8+a3)))
	h0 = *(*int32)(unsafe.Add(a, uint32(a8+a4)))
	h1 = *(*int32)(unsafe.Add(a, uint32(a8+a6)))
	h2 = base.I32_div_s(hY+hZ+h0+h1+r, bK)
	h3 = *(*int32)(unsafe.Add(a, uint32(a6+a1)))
	bL = h2
	ef = hL + hM + hN + r
	bM = hX
	bN = hS
	eg = h3
bB:
	eh = base.I32_div_s(eg+ef, int32(4))
	bO = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if h4 == bO {
		goto bC
	}
	bT = bM<<8 + bL<<16 + bN + eh<<24
H:
	e = bT
	goto b
bw:
	e = d
	goto b
bx:
	e = d
	goto b
by:
	e = d
	goto b
bz:
	e = i
	goto b
bA:
	aX = 24
	aY = 127
	B = 2
	j = 255
	aZ = 8
	a0 = 16
	bL = int32(uint32(int32(uint32(d)>>(uint(a0)%32))&j+int32(uint32(f)>>(uint(a0)%32))&j+int32(uint32(i)>>(uint(a0)%32))&j+int32(uint32(k)>>(uint(a0)%32))&j+B) >> (uint(B) % 32))
	ef = int32(uint32(d)>>(uint(aX)%32))&aY + int32(uint32(f)>>(uint(aX)%32))&aY + int32(uint32(i)>>(uint(aX)%32))&aY + B
	bM = int32(uint32(int32(uint32(d)>>(uint(aZ)%32))&j+int32(uint32(f)>>(uint(aZ)%32))&j+int32(uint32(i)>>(uint(aZ)%32))&j+int32(uint32(k)>>(uint(aZ)%32))&j+B) >> (uint(B) % 32))
	bN = int32(uint32(d&j+f&j+i&j+k&j+B) >> (uint(B) % 32))
	eg = int32(uint32(k)>>(uint(aX)%32)) & aY
	goto bB
bD:
	C = b + 6200
	bP = 1
	bQ = -1
	a9 = bO
	bR = bO
bE:
	h5 = *(*int32)(unsafe.Add(a, uint32(C-3112)))
	if h5 == 0 {
		goto bF
	}
	er = bP
	bS = bQ
	es = a9
bG:
	et = bR + 1
	if ei != et {
		C = C + 4
		bP = er
		bQ = bS
		a9 = es
		bR = et
		goto bE
	}
	bT = bS
	goto H
bC:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ei {
		goto bD
	}
	bT = -1
	goto H
bF:
	h6 = *(*int32)(unsafe.Add(a, uint32(C-5160)))
	ej = h6 - bM
	h7 = *(*int32)(unsafe.Add(a, uint32(C-6184)))
	ek = h7 - bL
	h8 = *(*int32)(unsafe.Add(a, uint32(C-4136)))
	el = h8 - bN
	h9 = *(*int32)(unsafe.Add(a, uint32(C)))
	em = h9 - eh
	en = ej*ej + ek*ek + el*el + em*em
	eo = bP | base.B2i32(en < a9)
	if eo != 0 {
		goto bH
	}
	ep = a9
bI:
	if eo != 0 {
		goto bJ
	}
	eq = bQ
bK:
	er = 0
	bS = eq
	es = ep
	goto bG
bH:
	ep = en
	goto bI
bJ:
	eq = bR
	goto bK
I:
	bc = q
bL:
	X = bc - 1
	if h <= 0 {
		goto J
	}
	Y = 0
bM:
	bd = 0
	in = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if X < in {
		an = bd
		goto m
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if io < X {
		an = bd
		goto m
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if Y < ip {
		an = bd
		goto m
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if iq < Y {
		an = bd
		goto m
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if ir != 0 {
		goto bN
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv+X<<2)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw+Y))))
	an = ix
m:
	eC = an
bO:
	if eC == e {
		goto bP
	}
	F = bb
	bV = X
	ao = bc
	goto v
Y:
	bU = 0
	if bU < h {
		goto bQ
	}
	eu = bU
bR:
	D = bU
bS:
	if base.B2i32(h <= 0) == 0 {
		goto bT
	}
bU:
	ey = D + 1
	if ey != q {
		D = ey
		goto bS
	}
	bb = q
	ez = eu
bV:
	if bb != q {
		goto I
	}
	if ez != h {
		goto I
	}
	bh = 0
	goto s
bQ:
	eu = h
	goto bR
bT:
	E = 0
bW:
	ba = 0
	ib = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if D < ib {
		am = ba
		goto n
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if ic < D {
		am = ba
		goto n
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if E < id {
		am = ba
		goto n
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if ie < E {
		am = ba
		goto n
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if ig != 0 {
		goto bX
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)))
	il = *(*int32)(unsafe.Add(a, uint32(ik+D<<2)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(il+E))))
	am = im
n:
	ew = am
bY:
	if ew != e {
		bb = D
		ez = E
		goto bV
	}
	ex = E + 1
	if h != ex {
		E = ex
		goto bW
	}
	goto bU
bX:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	ev = 2
	ii = *(*int32)(unsafe.Add(a, uint32(ih+D<<(uint(ev)%32))))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+E<<(uint(ev)%32))))
	ew = ij
	goto bY
bZ:
	F = bb
	bV = -1
	ao = 0
	goto v
J:
	if base.B2i32(bc < 2) == 0 {
		bc = X
		goto bL
	}
	goto bZ
bN:
	is = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	eB = 2
	it = *(*int32)(unsafe.Add(a, uint32(is+X<<(uint(eB)%32))))
	iu = *(*int32)(unsafe.Add(a, uint32(it+Y<<(uint(eB)%32))))
	eC = iu
	goto bO
bP:
	eD = Y + 1
	if eD != h {
		Y = eD
		goto bM
	}
	goto J
Z:
	bg = bW
	bZ = h - 1
	goto w
ab:
	Z = F
b0:
	be = 0
	iy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if Z < iy {
		ap = be
		goto o
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if iz < Z {
		ap = be
		goto o
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if G < iA {
		ap = be
		goto o
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if iB < G {
		ap = be
		goto o
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if iC != 0 {
		goto b1
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG+Z<<2)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH+G))))
	ap = iI
o:
	eG = ap
b2:
	if eG != e {
		bX = G
		goto ad
	}
	eH = Z + 1
	if ao != eH {
		Z = eH
		goto b0
	}
	goto ac
b1:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	eF = 2
	iE = *(*int32)(unsafe.Add(a, uint32(iD+Z<<(uint(eF)%32))))
	iF = *(*int32)(unsafe.Add(a, uint32(iE+G<<(uint(eF)%32))))
	eG = iF
	goto b2
af:
	ab = F
b3:
	bf = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if ab < iJ {
		aq = bf
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if iK < ab {
		aq = bf
		goto p
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if aa < iL {
		aq = bf
		goto p
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if iM < aa {
		aq = bf
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if iN != 0 {
		goto b4
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR+ab<<2)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(iS+aa))))
	aq = iT
p:
	eK = aq
b5:
	if eK != e {
		bg = bX
		bZ = aa
		goto w
	}
	eL = ab + 1
	if ao != eL {
		ab = eL
		goto b3
	}
	goto ag
b4:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	eJ = 2
	iP = *(*int32)(unsafe.Add(a, uint32(iO+ab<<(uint(eJ)%32))))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+aa<<(uint(eJ)%32))))
	eK = iQ
	goto b5
ah:
	iV = Fn2107(m, b1, b0)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	H = iV
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn3737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, I, x, y, am, an, ao, ap, aq, ar, J, bB, bC, as, at, bD int32
	var K, au, av, aw, d, c, L, b, g, f, ax, bE, ay, bF, z, az int32
	var N, aA, aB, aC, aD, v, A, B, bG, bH, aE, p, q, bI, bJ, bK int32
	var bL, aF, w, aG, aH, aI, aJ, e, bM, aK, O, aL, aM, aN, bN, bO int32
	var bP, h, i, aO, aP, aQ, bQ, C, D, aR, aS, aT, aU, aV, aW, P int32
	var bR, bS, aX, aY, Q, R, aZ, S, a0, T, U, a1, a2, a3, a4, V int32
	var W, a5, X, a6, Y, Z, a7, a8, a9, ba, aa, ab, bb, ac, bc, ad int32
	var ae, bd, E, af, ag, bT, F, G, be, bf, bg, bh, bi, bj, ah, bU int32
	var bV, bk, bl, bm, bn, bo, l, k, j, bp, bq, bW, ai, br, aj, bs int32
	var bt, bu, bv, bw, bx, ak, bX, bY, by, bz, bA, H, r, s, t, u int32
	var n, o int32
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = l1 + base.B2i32(al != 0)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(x-y) < uint32(I) {
		goto q
	}
	K = al
	au = x
	av = y
r:
	if K != 0 {
		goto s
	}
	aw = 0
t:
	d = l0
	c = l1
	L = aw
	b = K
	g = au
	f = av
k:
	if L == 0 {
		goto u
	}
	if uint32(b) <= 1119 {
		z = b<<1 + 22085152
		goto i
	}
	if uint32(b+-8192) <= 4351 {
		z = b<<1 + 22071008
		goto i
	}
	if uint32(b-19968) <= 20991 {
		z = b<<1 + 22056160
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(b) < uint32(ay) {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bF) <= uint32(b) {
		goto l
	}
	z = (b-ay)<<1 + 22138080
i:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if az == 0 {
		goto m
	}
	v = az
n:
	if b != 0 {
		goto v
	}
	e = v
a:
	if base.B2i32(b != 35)&base.B2i32(9 < uint32(b-48)) == 0 {
		goto w
	}
	if uint32(b-127464) <= 18 {
		goto x
	}
	switch b - 169 {
	case 0:
		l = d
		k = c
		j = 36181
		goto f
	default:
	case 5:
		goto y
	}
	if uint32(b-8194) <= 4759 {
		goto z
	}
	if uint32(b-126980) <= 1724 {
		goto A
	}
	if 1565 < uint32(b-1042477) {
		goto g
	}
	ba = b - 983040
	aa = 13
	ab = 0
B:
	bb = aa + ab
	ac = int32(uint32(bb) >> 1)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb&-2)+uint32(_consts[13]))))
	if ba < bc {
		goto C
	}
	if uint32(ba) <= uint32(bc) {
		goto D
	}
	ad = aa
	ae = ac + 1
E:
	if ae <= ad {
		aa = ad
		ab = ae
		goto B
	}
g:
	if e != 0 {
		goto F
	}
	bd = b
G:
	if bd != 0 {
		goto H
	}
	E = e
	af = d
	ag = c
I:
	if uint32(E) <= 255 {
		goto J
	}
	l = af
	k = ag
	j = E
f:
	bp = int32(uint32(j)>>8) & 255
	if uint32(bp) < 95 {
		goto K
	}
	bq = 177
L:
	bW = int32(uint32(bp+511)>>1) + bq
	ai = j & 255
	if j&256 != 0 {
		goto M
	}
	br = ai + 126
N:
	aj = k + 2
	if uint32(g-f) < uint32(aj) {
		goto O
	}
	bA = g
	H = f
P:
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bW)
	r = l
	s = k
	t = bA
	u = H + 2
h:
	d = r
	c = s
	L = 0
	g = t
	f = u
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
q:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	an = 1
	ao = x - am - 16
	ap = int32(uint32(ao) >> (uint(an) % 32))
	if uint32(I) < uint32(ap) {
		goto Q
	}
	aq = I
R:
	ar = aq + ao
	J = Fn9502(m, am, an, ar, 17)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto e
	}
	if J == 0 {
		n = x
		o = y
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	as = 16
	at = J + as
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = bD
	au = ar + at
	av = at + (y - bC) - as
	goto r
Q:
	aq = ap
	goto R
e:
	return
S:
	aw = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	n = g
	o = f
	goto d
u:
	if c == 0 {
		n = g
		o = f
		goto d
	}
	ax = 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	d = d + 4
	c = c - ax
	L = ax
	b = bE
	goto k
v:
	if 4294934400 < uint32(v-32896) {
		e = v
		goto a
	}
	A = 22138544
	B = 1
U:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if bG == b {
		goto V
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if b == bH {
		aJ = B
		goto o
	}
	aE = B + 2
	if aE != 95 {
		A = A + 4
		B = aE
		goto U
	}
	p = 22139072
	q = 3
W:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bI == b {
		goto X
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if b == bJ {
		goto Y
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if bK != b {
		goto Z
	}
	w = q - 1
j:
	aG = 65535
	aH = 94
	aI = base.I32_div_u_s(w&aG, aH)
	e = (w - aI*aH + aI<<8 + 31009) & aG
	goto a
aa:
	e = 8780
	goto a
ab:
	e = 8562
	goto a
ac:
	e = 8561
	goto a
ad:
	e = 8514
	goto a
ae:
	e = 8512
	goto a
m:
	aD = 0
	if b <= 65339 {
		goto af
	}
	switch b - 65504 {
	case 0:
		goto ac
	case 1:
		goto ab
	case 2:
		goto aa
	default:
	}
	if b == 65340 {
		goto ae
	}
	v = aD
	goto n
l:
	N = b - 57344
	if 1879 < uint32(N) {
		goto m
	}
	aA = 65535
	aB = 94
	aC = base.I32_div_u_s(N&aA, aB)
	e = (aC<<8 | (N - aC*aB) + 32545) & aA
	goto a
af:
	if b == 165 {
		e = 8559
		goto a
	}
	if b == 8741 {
		goto ad
	}
	if b != 65293 {
		v = aD
		goto n
	}
	e = 8541
	goto a
o:
	e = aJ + 11553
	goto a
V:
	aJ = B - 1
	goto o
Y:
	w = q - 2
	goto j
X:
	w = q - 3
	goto j
Z:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	if b == bL {
		w = q
		goto j
	}
	aF = q + 4
	if aF != 379 {
		p = p + 8
		q = aF
		goto W
	}
	e = 0
	goto a
p:
	goto T
D:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[14]))))
	bn = 94
	bo = base.I32_div_u_s(bm, bn)
	l = d
	k = c
	j = bo<<8 + (bm-bo*bn+33)&65535 + 8448
	goto f
y:
	l = d
	k = c
	j = 36182
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, b, 2751, l2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(F-G) {
		r = d
		s = c
		t = F
		u = G
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bf = 1
	bg = F - be - 16
	bh = int32(uint32(bg) >> (uint(bf) % 32))
	if uint32(c) < uint32(bh) {
		goto ag
	}
	bi = c
ah:
	bj = bi + bg
	ah = Fn9502(m, be, bf, bj, 17)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	if ah == 0 {
		n = F
		o = G
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ah
	bk = 16
	bl = ah + bk
	r = d
	s = c
	t = bl + bj
	u = bl + (G - bV) - bk
	goto h
w:
	if c == 0 {
		goto ai
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM != 8419 {
		goto g
	}
	if b == 48 {
		goto aj
	}
	aK = b + 10101
ak:
	if b == 35 {
		goto al
	}
	O = aK
am:
	aL = 65535
	aM = 94
	aN = base.I32_div_u_s(O&aL, aM)
	l = d + 4
	k = c - 1
	j = (O - aN*aM + aN<<8 + 8481) & aL
	goto f
ai:
	if l3 != 0 {
		goto g
	}
	goto p
aj:
	aK = 10288
	goto ak
al:
	O = 9660
	goto am
x:
	if c == 0 {
		goto an
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 19 < uint32(h-127463) {
		goto b
	}
	switch b - 127464 {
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
	default:
	case 6:
		goto at
	case 7:
		goto au
	case 8:
		goto av
	case 15:
		goto aw
	case 18:
		goto ax
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, b, 2751, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(C-D) {
		r = d
		s = c
		t = C
		u = D
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = 1
	aT = C - aR - 16
	aU = int32(uint32(aT) >> (uint(aS) % 32))
	if uint32(c) < uint32(aU) {
		goto ay
	}
	aV = c
az:
	aW = aV + aT
	P = Fn9502(m, aR, aS, aW, 17)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto e
	}
	if P == 0 {
		n = C
		o = D
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aX = 16
	aY = P + aX
	r = d
	s = c
	t = aY + aW
	u = aY + (D - bS) - aX
	goto h
an:
	if l3 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, b, 2751, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = bO
	o = bP
	goto d
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[15])))
	aP = 94
	aQ = base.I32_div_u_s(aO, aP)
	E = aQ<<8 | (aO - aQ*aP) + 8481
	af = d + 4
	ag = c - 1
	goto I
ao:
	if h != 127475 {
		goto b
	}
	i = 0
	goto c
ax:
	if h != 127480 {
		goto b
	}
	i = 9
	goto c
aw:
	if h == 127482 {
		i = 8
		goto c
	}
	goto b
av:
	if h == 127479 {
		i = 7
		goto c
	}
	goto b
au:
	if h == 127477 {
		i = 6
		goto c
	}
	goto b
at:
	if h == 127481 {
		i = 5
		goto c
	}
	goto b
as:
	if h == 127463 {
		i = 4
		goto c
	}
	goto b
ar:
	if h == 127479 {
		i = 3
		goto c
	}
	goto b
aq:
	if h == 127480 {
		i = 2
		goto c
	}
	goto b
ap:
	if h == 127466 {
		i = 1
		goto c
	}
	goto b
ay:
	aV = aU
	goto az
z:
	Q = 111
	R = 0
aA:
	aZ = Q + R
	S = int32(uint32(aZ) >> 1)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ&-2)+uint32(_consts[16]))))
	if b < a0 {
		goto aB
	}
	if uint32(b) <= uint32(a0) {
		goto aC
	}
	T = Q
	U = S + 1
aD:
	if U <= T {
		Q = T
		R = U
		goto aA
	}
	goto g
aC:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[17]))))
	a2 = 94
	a3 = base.I32_div_u_s(a1, a2)
	l = d
	k = c
	j = a3<<8 + (a1-a3*a2+33)&65535 + 8448
	goto f
aB:
	T = S - 1
	U = R
	goto aD
A:
	a4 = b - 65536
	V = 507
	W = 0
aE:
	a5 = V + W
	X = int32(uint32(a5) >> 1)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5&-2)+uint32(_consts[18]))))
	if a4 < a6 {
		goto aF
	}
	if uint32(a4) <= uint32(a6) {
		goto aG
	}
	Y = V
	Z = X + 1
aH:
	if Z <= Y {
		V = Y
		W = Z
		goto aE
	}
	goto g
aG:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[19]))))
	a8 = 94
	a9 = base.I32_div_u_s(a7, a8)
	l = d
	k = c
	j = a9<<8 + (a7-a9*a8+33)&65535 + 8448
	goto f
aF:
	Y = X - 1
	Z = W
	goto aH
C:
	ad = ac - 1
	ae = ab
	goto E
F:
	bd = 0
	goto G
J:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	r = af
	s = ag
	t = g
	u = f + 1
	goto h
ag:
	bi = bh
	goto ah
K:
	bq = 113
	goto L
M:
	br = ai - base.B2i32(uint32(ai) < 96) + 32
	goto N
O:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bt = 1
	bu = g - bs - 16
	bv = int32(uint32(bu) >> (uint(bt) % 32))
	if uint32(aj) < uint32(bv) {
		goto aI
	}
	bw = aj
aJ:
	bx = bw + bu
	ak = Fn9502(m, bs, bt, bx, 17)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto e
	}
	if ak == 0 {
		n = g
		o = f
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ak
	by = 16
	bz = ak + by
	bA = bz + bx
	H = bz + (f - bY) - by
	goto P
aI:
	bw = bv
	goto aJ
}
func Fn3739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, I, x, y, am, an, ao, ap, aq, ar, J, bB, bC, as, at, bD int32
	var K, au, av, aw, d, c, L, b, g, f, ax, bE, ay, bF, z, az int32
	var N, aA, aB, aC, aD, v, A, B, bG, bH, aE, p, q, bI, bJ, bK int32
	var bL, aF, w, aG, aH, aI, aJ, e, bM, aK, O, aL, aM, aN, bN, bO int32
	var bP, h, i, aO, aP, aQ, bQ, C, D, aR, aS, aT, aU, aV, aW, P int32
	var bR, bS, aX, aY, Q, R, aZ, S, a0, T, U, a1, a2, a3, a4, V int32
	var W, a5, X, a6, Y, Z, a7, a8, a9, ba, aa, ab, bb, ac, bc, ad int32
	var ae, bd, E, af, ag, bT, F, G, be, bf, bg, bh, bi, bj, ah, bU int32
	var bV, bk, bl, bm, bn, bo, l, k, j, bp, bq, bW, ai, br, aj, bs int32
	var bt, bu, bv, bw, bx, ak, bX, bY, by, bz, bA, H, r, s, t, u int32
	var n, o int32
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = l1 + base.B2i32(al != 0)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(x-y) < uint32(I) {
		goto q
	}
	K = al
	au = x
	av = y
r:
	if K != 0 {
		goto s
	}
	aw = 0
t:
	d = l0
	c = l1
	L = aw
	b = K
	g = au
	f = av
k:
	if L == 0 {
		goto u
	}
	if uint32(b) <= 1119 {
		z = b<<1 + 22085152
		goto i
	}
	if uint32(b+-8192) <= 4351 {
		z = b<<1 + 22071008
		goto i
	}
	if uint32(b-19968) <= 20991 {
		z = b<<1 + 22056160
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(b) < uint32(ay) {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bF) <= uint32(b) {
		goto l
	}
	z = (b-ay)<<1 + 22138080
i:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if az == 0 {
		goto m
	}
	v = az
n:
	if b != 0 {
		goto v
	}
	e = v
a:
	if base.B2i32(b != 35)&base.B2i32(9 < uint32(b-48)) == 0 {
		goto w
	}
	if uint32(b-127464) <= 18 {
		goto x
	}
	switch b - 169 {
	case 0:
		l = d
		k = c
		j = 36464
		goto f
	default:
	case 5:
		goto y
	}
	if uint32(b-8482) <= 4471 {
		goto z
	}
	if uint32(b-126980) <= 1724 {
		goto A
	}
	if 2488 < uint32(b-1041605) {
		goto g
	}
	ba = b - 983040
	aa = 14
	ab = 0
B:
	bb = aa + ab
	ac = int32(uint32(bb) >> 1)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb&-2)+uint32(_consts[20]))))
	if ba < bc {
		goto C
	}
	if uint32(ba) <= uint32(bc) {
		goto D
	}
	ad = aa
	ae = ac + 1
E:
	if ae <= ad {
		aa = ad
		ab = ae
		goto B
	}
g:
	if e != 0 {
		goto F
	}
	bd = b
G:
	if bd != 0 {
		goto H
	}
	E = e
	af = d
	ag = c
I:
	if uint32(E) <= 255 {
		goto J
	}
	l = af
	k = ag
	j = E
f:
	bp = int32(uint32(j)>>8) & 255
	if uint32(bp) < 95 {
		goto K
	}
	bq = 177
L:
	bW = int32(uint32(bp+511)>>1) + bq
	ai = j & 255
	if j&256 != 0 {
		goto M
	}
	br = ai + 126
N:
	aj = k + 2
	if uint32(g-f) < uint32(aj) {
		goto O
	}
	bA = g
	H = f
P:
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bW)
	r = l
	s = k
	t = bA
	u = H + 2
h:
	d = r
	c = s
	L = 0
	g = t
	f = u
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
q:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	an = 1
	ao = x - am - 16
	ap = int32(uint32(ao) >> (uint(an) % 32))
	if uint32(I) < uint32(ap) {
		goto Q
	}
	aq = I
R:
	ar = aq + ao
	J = Fn9502(m, am, an, ar, 17)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto e
	}
	if J == 0 {
		n = x
		o = y
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	as = 16
	at = J + as
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = bD
	au = ar + at
	av = at + (y - bC) - as
	goto r
Q:
	aq = ap
	goto R
e:
	return
S:
	aw = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	n = g
	o = f
	goto d
u:
	if c == 0 {
		n = g
		o = f
		goto d
	}
	ax = 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	d = d + 4
	c = c - ax
	L = ax
	b = bE
	goto k
v:
	if 4294934400 < uint32(v-32896) {
		e = v
		goto a
	}
	A = 22138544
	B = 1
U:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if bG == b {
		goto V
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if b == bH {
		aJ = B
		goto o
	}
	aE = B + 2
	if aE != 95 {
		A = A + 4
		B = aE
		goto U
	}
	p = 22139072
	q = 3
W:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bI == b {
		goto X
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if b == bJ {
		goto Y
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if bK != b {
		goto Z
	}
	w = q - 1
j:
	aG = 65535
	aH = 94
	aI = base.I32_div_u_s(w&aG, aH)
	e = (w - aI*aH + aI<<8 + 31009) & aG
	goto a
aa:
	e = 8780
	goto a
ab:
	e = 8562
	goto a
ac:
	e = 8561
	goto a
ad:
	e = 8514
	goto a
ae:
	e = 8512
	goto a
m:
	aD = 0
	if b <= 65339 {
		goto af
	}
	switch b - 65504 {
	case 0:
		goto ac
	case 1:
		goto ab
	case 2:
		goto aa
	default:
	}
	if b == 65340 {
		goto ae
	}
	v = aD
	goto n
l:
	N = b - 57344
	if 1879 < uint32(N) {
		goto m
	}
	aA = 65535
	aB = 94
	aC = base.I32_div_u_s(N&aA, aB)
	e = (aC<<8 | (N - aC*aB) + 32545) & aA
	goto a
af:
	if b == 165 {
		e = 8559
		goto a
	}
	if b == 8741 {
		goto ad
	}
	if b != 65293 {
		v = aD
		goto n
	}
	e = 8541
	goto a
o:
	e = aJ + 11553
	goto a
V:
	aJ = B - 1
	goto o
Y:
	w = q - 2
	goto j
X:
	w = q - 3
	goto j
Z:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	if b == bL {
		w = q
		goto j
	}
	aF = q + 4
	if aF != 379 {
		p = p + 8
		q = aF
		goto W
	}
	e = 0
	goto a
p:
	goto T
D:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[21]))))
	bn = 94
	bo = base.I32_div_u_s(bm, bn)
	l = d
	k = c
	j = bo<<8 + (bm-bo*bn+33)&65535 + 8448
	goto f
y:
	l = d
	k = c
	j = 36465
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, b, 2752, l2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(F-G) {
		r = d
		s = c
		t = F
		u = G
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bf = 1
	bg = F - be - 16
	bh = int32(uint32(bg) >> (uint(bf) % 32))
	if uint32(c) < uint32(bh) {
		goto ag
	}
	bi = c
ah:
	bj = bi + bg
	ah = Fn9502(m, be, bf, bj, 17)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	if ah == 0 {
		n = F
		o = G
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ah
	bk = 16
	bl = ah + bk
	r = d
	s = c
	t = bl + bj
	u = bl + (G - bV) - bk
	goto h
w:
	if c == 0 {
		goto ai
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM != 8419 {
		goto g
	}
	if b == 48 {
		goto aj
	}
	aK = b + 10226
ak:
	if b == 35 {
		goto al
	}
	O = aK
am:
	aL = 65535
	aM = 94
	aN = base.I32_div_u_s(O&aL, aM)
	l = d + 4
	k = c - 1
	j = (aN<<8 | (O - aN*aM) + 8481) & aL
	goto f
ai:
	if l3 != 0 {
		goto g
	}
	goto p
aj:
	aK = 10284
	goto ak
al:
	O = 10263
	goto am
x:
	if c == 0 {
		goto an
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 19 < uint32(h-127463) {
		goto b
	}
	switch b - 127464 {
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
	default:
	case 6:
		goto at
	case 7:
		goto au
	case 8:
		goto av
	case 15:
		goto aw
	case 18:
		goto ax
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, b, 2752, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(C-D) {
		r = d
		s = c
		t = C
		u = D
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = 1
	aT = C - aR - 16
	aU = int32(uint32(aT) >> (uint(aS) % 32))
	if uint32(c) < uint32(aU) {
		goto ay
	}
	aV = c
az:
	aW = aV + aT
	P = Fn9502(m, aR, aS, aW, 17)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto e
	}
	if P == 0 {
		n = C
		o = D
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aX = 16
	aY = P + aX
	r = d
	s = c
	t = aY + aW
	u = aY + (D - bS) - aX
	goto h
an:
	if l3 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, b, 2752, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = bO
	o = bP
	goto d
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[22])))
	aP = 94
	aQ = base.I32_div_u_s(aO, aP)
	E = aQ<<8 | (aO - aQ*aP) + 8481
	af = d + 4
	ag = c - 1
	goto I
ao:
	if h != 127475 {
		goto b
	}
	i = 0
	goto c
ax:
	if h != 127480 {
		goto b
	}
	i = 9
	goto c
aw:
	if h == 127482 {
		i = 8
		goto c
	}
	goto b
av:
	if h == 127479 {
		i = 7
		goto c
	}
	goto b
au:
	if h == 127477 {
		i = 6
		goto c
	}
	goto b
at:
	if h == 127481 {
		i = 5
		goto c
	}
	goto b
as:
	if h == 127463 {
		i = 4
		goto c
	}
	goto b
ar:
	if h == 127479 {
		i = 3
		goto c
	}
	goto b
aq:
	if h == 127480 {
		i = 2
		goto c
	}
	goto b
ap:
	if h == 127466 {
		i = 1
		goto c
	}
	goto b
ay:
	aV = aU
	goto az
z:
	Q = 69
	R = 0
aA:
	aZ = Q + R
	S = int32(uint32(aZ) >> 1)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ&-2)+uint32(_consts[23]))))
	if b < a0 {
		goto aB
	}
	if uint32(b) <= uint32(a0) {
		goto aC
	}
	T = Q
	U = S + 1
aD:
	if U <= T {
		Q = T
		R = U
		goto aA
	}
	goto g
aC:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[24]))))
	a2 = 94
	a3 = base.I32_div_u_s(a1, a2)
	l = d
	k = c
	j = a3<<8 + (a1-a3*a2+33)&65535 + 8448
	goto f
aB:
	T = S - 1
	U = R
	goto aD
A:
	a4 = b - 65536
	V = 386
	W = 0
aE:
	a5 = V + W
	X = int32(uint32(a5) >> 1)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5&-2)+uint32(_consts[25]))))
	if a4 < a6 {
		goto aF
	}
	if uint32(a4) <= uint32(a6) {
		goto aG
	}
	Y = V
	Z = X + 1
aH:
	if Z <= Y {
		V = Y
		W = Z
		goto aE
	}
	goto g
aG:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[26]))))
	a8 = 94
	a9 = base.I32_div_u_s(a7, a8)
	l = d
	k = c
	j = a9<<8 + (a7-a9*a8+33)&65535 + 8448
	goto f
aF:
	Y = X - 1
	Z = W
	goto aH
C:
	ad = ac - 1
	ae = ab
	goto E
F:
	bd = 0
	goto G
J:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	r = af
	s = ag
	t = g
	u = f + 1
	goto h
ag:
	bi = bh
	goto ah
K:
	bq = 113
	goto L
M:
	br = ai - base.B2i32(uint32(ai) < 96) + 32
	goto N
O:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bt = 1
	bu = g - bs - 16
	bv = int32(uint32(bu) >> (uint(bt) % 32))
	if uint32(aj) < uint32(bv) {
		goto aI
	}
	bw = aj
aJ:
	bx = bw + bu
	ak = Fn9502(m, bs, bt, bx, 17)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto e
	}
	if ak == 0 {
		n = g
		o = f
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ak
	by = 16
	bz = ak + by
	bA = bz + bx
	H = bz + (f - bY) - by
	goto P
aI:
	bw = bv
	goto aJ
}
func Fn6346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, bg, bh, ah, bi, bj, ai, bk, bl, b, k, aj, bm, G, bn, bo int32
	var bp, bq, w, br, ak, al, d, am, bs, l, H, I, J, an, ao, ap int32
	var K, aq, L, bt, bu, bv, p, bw, ar, bx, as, by, N, O, P, at int32
	var au, av, Q, aw, R, x, q, bz, bA, ax, bB, ay, az, n, bC, bD int32
	var aA, bE, aB, aC, bF, bG, y, bH, bI, bJ, aD, bK, aE, aF, aG, bL int32
	var bM, bN, aH, bO, bP, aI, bQ, bR, bS, aJ, i, aK, bT, bU, S, T int32
	var bV, aL, U, aM, z, A, bW, aN, bX, bY, aO, V, aP, W, f, bZ int32
	var b0, aQ, aR, aS, b1, X, aT, b2, B, b3, b4, b5, aU, b6, b7, b8 int32
	var aV, j, aW, b9, ca, Y, Z, cb, aX, aa, aY, C, D, cc, aZ, cd int32
	var ce, a0, ab, a1, ac, g, cf, cg, a2, a3, a4, ch, ad, a5, ci, E int32
	var cj, ck, cl, cm, r, ae, cn, co, a6, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, F, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, h, cM, cN, cO, cP, cQ, cR, cS, cT, cU, s, cV, cW, cX, cY int32
	var cZ, c0, c1, a7, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var a8, de, a9, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, t, dt, o, du, ba, dv, dw, dx, dy, af, dz, dA, dB, dC, dD int32
	var dE, dF, bb, u, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, v, dT, dU, bc, dV, dW, e, dX, dY, dZ, d0, d1, bd, d2, c int32
	var d3, be, d4 int32
	var d5, d6, bf, d7, d8 int64
	var d9 float64
	_, _, _, _, _, _, _, _ = bC, bI, bT, b9, cV, cZ, dA, dC
	ag = 0
	bg = m.G0
	m.G0 = bg - 32
	bh = m.G0
	if bh < ag {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, _consts[27]))
	if ah != 0 {
		goto z
	}
	ai = ag
A:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if bk != 1 {
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if bl&1 != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[30]))
	switch l0 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	default:
	}
	if b == 0 {
		goto c
	}
	c = b
b:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if d3 != 0 {
		be = -1
		goto H
	}
c:
	be = ai
H:
	d4 = m.G0
	m.G0 = d4 + 32
	return be
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		ai = bi
		goto A
	}
a:
	return 0
G:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dl == 0 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dm == 0 {
		goto h
	}
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if dn == 1 {
		goto I
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dF == 0 {
		goto i
	}
	bb = b + 48
	u = *(*int32)(unsafe.Add(a, uint32(bb)))
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(dG) < 2 {
		goto j
	}
	dH = Fn11278(m, u)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dJ&64 != 0 {
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dK - 1
j:
	Fn9574(m, bb, 8817375, 4, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	Fn6359(m, b, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
i:
	Fn6304(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
h:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dQ != 0 {
		goto J
	}
K:
	Fn11796(m, b)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn9438(m, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
	e = Fn9460(m)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dY)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 5642809480346686303
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	Fn10049(m, e)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d0&64 != 0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto c
	}
	Fn9438(m, e)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto c
F:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dc == 0 {
		c = b
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dd == 0 {
		c = b
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a8 != 0 {
		goto N
	}
O:
	a9 = b + 88
	df = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9572(m, a9, 8592375, 5, df)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn9574(m, a9, 8817375, 4, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	Fn6359(m, b, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	c = b
	goto b
E:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c4 == 0 {
		c = b
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c5 == 0 {
		c = b
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7 + c8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	Fn6359(m, b, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	c = b
	goto b
D:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ck == 0 {
		c = b
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cl == 0 {
		c = b
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if cm == 0 {
		goto P
	}
Q:
	cK = Fn11253(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	h = b + 88
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9577(m, h, 8824477, 10, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	Fn9577(m, h, 8826753, 4, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn9573(m, h, 8824171, 8)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn9572(m, h, 8592375, 5, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn9574(m, h, 8817375, 4, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = m.G0
	s = cU - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	bf = 1000000000
	cV = Fn27713(m, 0, bf, s+8)
	a = m.M
	d7 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	d8 = base.I64_div_u_s(d7, bf)
	m.G0 = s + 16
	Fn9572(m, h, 8819577, 10, base.I32_wrap_i64(d8))
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn9572(m, h, 8913914, 15, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cZ = Fn11300(m, cY, h)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = Fn11250(m, c1, 8913914, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = c2
	Fn6359(m, b, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c = b
	goto b
C:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bp != 0 {
		goto R
	}
S:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 0 {
		c = b
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if br == 0 {
		c = b
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ak != 0 {
		goto T
	}
	al = l1 + 12
U:
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if d == 0 {
		c = b
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[32]))
	bs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	l = Fn27955(m, w)
	a = m.M
	if bs != l {
		goto k
	}
	H = 0
	if l == H {
		L = H
		goto l
	}
	I = am + 16
	J = w
	an = l
V:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ao == ap {
		goto W
	}
	L = ao - ap
l:
	if L != 0 {
		goto k
	}
	Fn11796(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	p = Fn9485(m, d&-8+24)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ar = p + 16
	if d != 0 {
		goto X
	}
Y:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+d))) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c = b
	goto b
B:
	k = 0
	*(*uint16)(unsafe.Add(a, _consts[33])) = uint16(k)
	*(*int32)(unsafe.Add(a, _consts[34])) = k
	*(*uint16)(unsafe.Add(a, _consts[35])) = uint16(k)
	*(*int64)(unsafe.Add(a, _consts[36])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[37])) = k
	aj = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(aj)
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(k)
	*(*int32)(unsafe.Add(a, _consts[40])) = k
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	bm = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bm
	G = Fn9493(m, aj, 104)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = G
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = bo
	c = G
	goto b
R:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bq != 0 {
		c = b
		goto b
	}
	goto S
T:
	al = ak
	goto U
k:
	as = *(*int32)(unsafe.Add(a, _consts[44]))
	by = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if by != l {
		c = b
		goto b
	}
	N = 0
	if l == N {
		R = N
		goto m
	}
	O = as + 16
	P = w
	at = l
Z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if au == av {
		goto aa
	}
	R = au - av
m:
	if R != 0 {
		c = b
		goto b
	}
	x = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 0 {
		goto ab
	}
ac:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, _consts[45]))
	n = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bC = Fn11736(m, x, n, ay)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if n != 0 {
		goto ad
	}
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = n
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	y = n + d
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bH) <= uint32(y) {
		goto af
	}
	aE = n
	aF = aC
ag:
	if d != 0 {
		goto ah
	}
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = y
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+y)+16)) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	aH = 1
	bO = bM & (bN ^ aH)
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bP != aH {
		goto d
	}
	aI = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[bQ].(func(*base.Module, int32, int32, int32))(m, 2, aI, aI)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if bS == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[51]))
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aK == 0 {
		goto aj
	}
	S = aK
ak:
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(T+(bV|S)<<2)))
	if aL == -1 {
		goto al
	}
	U = aL + T
	aM = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aM == i {
		W = U
		goto n
	}
	z = U
	A = aM
am:
	bW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bW != S {
		goto f
	}
	if A == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aN != bX {
		goto f
	}
	bY = Fn27942(m, A+16, i+16, aN)
	a = m.M
	if bY == 0 {
		W = z
		goto n
	}
f:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aO == -1 {
		goto an
	}
	V = aO + T
	aP = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aP != i {
		z = V
		A = aP
		goto am
	}
	W = V
n:
	f = W
o:
	if f == 0 {
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bZ != 6 {
		goto d
	}
	Fn11796(m, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aQ&65280 == 0 {
		B = f
		goto p
	}
	if aQ&255 == 10 {
		goto ao
	}
	X = f
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b2 + 1
	B = X
p:
	d5 = *(*int64)(unsafe.Add(a, uint32(B)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(b))) = d5
aq:
	c = b
	goto b
W:
	K = 1
	aq = an - K
	if aq != 0 {
		I = I + K
		J = J + K
		an = aq
		goto V
	}
	L = H
	goto l
X:
	base.MemoryCopy(m, ar, bv, d)
	goto Y
aa:
	Q = 1
	aw = at - Q
	if aw != 0 {
		O = O + Q
		P = P + Q
		at = aw
		goto Z
	}
	R = N
	goto m
ab:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bz&64 != 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = bA - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto q
	}
	Fn9438(m, q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = 16
	base.MemoryCopy(m, aA+bE+aB, az+aB, n)
	goto ae
af:
	bI = Fn11736(m, x, y, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = bK
	aF = aD
	goto ag
ah:
	base.MemoryCopy(m, aE+aF+16, bG, d)
	goto ai
d:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if b5 != 0 {
		goto e
	}
	aU = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[b6].(func(*base.Module, int32, int32, int32))(m, 1, aU, aU)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if b8 == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[53]))
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aW == 0 {
		goto ar
	}
	Y = aW
as:
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(Z+(cb|Y)<<2)))
	if aX == -1 {
		goto at
	}
	aa = aX + Z
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aY == j {
		ac = aa
		goto r
	}
	C = aa
	D = aY
au:
	cc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cc != Y {
		goto g
	}
	if D == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aZ != cd {
		goto g
	}
	ce = Fn27942(m, D+16, j+16, aZ)
	a = m.M
	if ce == 0 {
		ac = C
		goto r
	}
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a0 == -1 {
		goto av
	}
	ab = a0 + Z
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if a1 != j {
		C = ab
		D = a1
		goto au
	}
	ac = ab
r:
	g = ac
s:
	if g == 0 {
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cf != 6 {
		goto e
	}
	Fn11796(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a2&65280 == 0 {
		E = g
		goto t
	}
	if a2&255 == 10 {
		goto aw
	}
	ad = g
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ci = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ci + 1
	E = ad
t:
	d6 = *(*int64)(unsafe.Add(a, uint32(E)))
	cj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(b))) = d6
e:
	goto aq
aj:
	bT = Fn11765(m, i)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = bU
	goto ak
al:
	f = 0
	goto o
an:
	f = 0
	goto o
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = aR + 8
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	if b1 == 0 {
		B = aS
		goto p
	}
	X = aS
	goto ap
ar:
	b9 = Fn11765(m, j)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = ca
	goto as
at:
	g = 0
	goto s
av:
	g = 0
	goto s
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = a3 + 8
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+17)))
	if ch == 0 {
		E = a4
		goto t
	}
	ad = a4
	goto ax
P:
	r = b + 48
	ae = *(*int32)(unsafe.Add(a, _consts[54]))
	if ae < 0 {
		goto ay
	}
	a6 = ae
az:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	cp = Fn11253(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	cr = Fn11253(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	d9 = Fn9104(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn9572(m, r, 8819577, 10, base.I32_trunc_sat_f64_s(d9))
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9572(m, r, 8735113, 14, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9572(m, r, 8913914, 15, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn9574(m, r, 8817375, 4, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn9579(m, r, 8547883, 5, b - -64)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cC = Fn11250(m, cB, 8913914, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	Fn6350(m, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cE&64 == 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[34])) = F
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if cG == 1 {
		goto aC
	}
aD:
	cJ = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(cJ)
	goto Q
ay:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	co = base.I32_div_u_s(0-ae*cn, int32(100))
	a6 = co
	goto az
aA:
	cF = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cF + 1
	goto aB
aC:
	cH = 0
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(cH)
	cI = 1
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(cI)
	goto aD
N:
	Fn9577(m, b+88, 8824171, 8, a8)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto O
I:
	do = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(do)
	dp = Fn6318(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == -1 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, _consts[56]))
	if dr != 2 {
		goto u
	}
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ds != 10 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if dt != 7 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(t)+8))
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(du) < 2 {
		goto aE
	}
	ba = Fn11278(m, o)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ba
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dw&64 != 0 {
		af = ba
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = dx - 1
	dy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = dy
w:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dA = Fn11308(m, af, dz)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
v:
	dC = Fn6321(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
u:
	dE = 0
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(dE)
	goto i
aE:
	af = o
	goto w
J:
	Fn11796(m, b+48)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto K
L:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dT&64 != 0 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(v)))
	bc = dU - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto x
	}
	Fn9438(m, v)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto M
}
func Fn7441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var X, cG, bv, cH, aM, Y, E, aN, bw, cI, bx, cJ, aO, cK, ao, ap int32
	var aq, by, bz, bA, ar, bB, Z, bC, cL, cM, cN, cO, aP, bD, bE, bF int32
	var aQ, f, k, aR, o, aa, v, aS, as, ab, cP, cQ, bG, bH, aT, aU int32
	var bI, aV, bJ, at, aW, bK, bL, bM, F, au, bN, aX, cR, bO, q, c int32
	var ac, ad, d, e, p, l, r, aY, aZ, b, s, av, ae, aw, w, a0 int32
	var cS, bP, a1, g, ax, af, cT, a2, a3, bQ, G, bR, cU, cV, x, bS int32
	var cW, cX, H, bT, bU, bV, a4, a5, bW, a6, a7, a8, a9, ba, h, i int32
	var cY, cZ, ag, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, ay, bb, I, j, ah, bc, bd, J, az, cc, cd, y, c0, c1 int32
	var ce, cf, c2, c3, be, cg, bf, ai, K, bg, c4, ch, c5, bh, c6, aA int32
	var aB, aC, ci, cj, ck, aD, cl, aj, L, N, n, t, O, P, Q, R int32
	var c7, c8, cm, aE, bi, S, T, z, A, B, U, bj, c9, cn, da, co int32
	var C, db, dc, bk, bl, aF, cp, u, V, bm, dd, cq, de, cr, D, df int32
	var dg, cs, aG, ct, W, bn, bo, ak, dh, cu, di, bp, dj, aH, aI, aJ int32
	var cv, cw, aK, cx, cy, aL, dk, cz, cA, bq, cB, al, cC, br, cD, cE int32
	var am, an, dl, cF, dm, dn, do, dp, bs, bt, bu, dq, dr int32
	_, _, _, _, _, _, _, _ = cH, cK, cS, c6, c9, dd, dj, dn
	X = 0
	cG = m.G0
	bv = cG - 32
	m.G0 = bv
	cH = Fn27861(m, X, X, X)
	a = m.M
	if l4 == 0 {
		Z = l5
		goto d
	}
	aM = l4
	Y = X
	E = l5
	aN = X
L:
	bw = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cI == 0 {
		goto M
	}
	bx = Fn27861(m, 0, E, aM)
	a = m.M
	switch bx + 2 {
	case 0, 1:
		goto N
	case 2:
		bA = Y
		ar = E
		bB = aN
		goto O
	default:
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ao = bx
	ap = cJ
	aq = Y
m:
	by = ao + E
	bz = aM - ao
	if bz != 0 {
		aM = bz
		Y = ap
		E = by
		aN = aq
		goto L
	}
	bA = ap
	ar = by
	bB = aq
O:
	switch bA&255 - 10 {
	case 0:
		goto P
	default:
		Z = ar
	case 3:
		goto n
	}
d:
	bC = l5 - Z + l4
	cL = Fn9485(m, l4+bC+1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn11253(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aP = l0
	bD = l1
	bE = l2
	bF = l3
	aQ = l4
	f = l5
	k = Z
	aR = 1
	o = cL
	aa = l1 & 255
	v = bv
	aS = bC
	as = cN
	ab = l5
Q:
	cP = *(*int32)(unsafe.Add(a, _consts[58]))
	if cP != 0 {
		bs = o
		bt = as
		bu = ab
		goto e
	}
	if uint32(f) < uint32(k) {
		goto R
	}
	if base.B2i32(f == k)&aR != 0 {
		goto o
	}
	bN = f
S:
	aF = bN
	cp = 0
T:
	u = aF
	V = cp
f:
	switch V + 2 {
	case 0, 1:
		goto U
	case 2:
		cs = V
		goto p
	case 3:
		goto q
	default:
		cr = V
	}
V:
	D = u + cr
	if uint32(k) <= uint32(D) {
		u = D
		V = 0
		goto f
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if df == 0 {
		u = D
		V = 1
		goto f
	}
	dg = Fn27861(m, 0, D, k-D)
	a = m.M
	u = D
	V = dg
	goto f
M:
	ao = bw
	ap = 0
	aq = Y
	goto m
N:
	aO = 0
	cK = Fn27861(m, aO, aO, aO)
	a = m.M
	ao = bw
	ap = Y
	aq = aN
	goto m
n:
	Z = ar - 1
	goto d
P:
	if bB&255 != 13 {
		goto n
	}
	Z = ar - 2
	goto d
a:
	return 0
e:
	Fn9438(m, bs)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if aP != 0 {
		goto W
	}
r:
	m.G0 = v + 32
	return bt
X:
	Fn11314(m, as)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bs = o
	bt = 0
	bu = ab
	goto e
o:
	goto X
s:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(cE)
	am = bq - al
	an = Fn9485(m, am&-8+24)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 94489280513
	cF = an + 16
	if am != 0 {
		goto Y
	}
Z:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(am+cF))) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = an
	dn = Fn11301(m, as, v+8)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if 0 < cA {
		aQ = cz
		f = cD
		k = cB
		aR = cE
		o = al
		aS = cC
		ab = br
		goto Q
	}
	bs = al
	bt = as
	bu = br
	goto e
aa:
	aX = bE & 255
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aX != cR {
		aF = F
		cp = au
		goto T
	}
	bO = F + 1
	q = aQ
	c = bO
	ac = bO
	ad = au
	d = k
	e = o
	p = o
	l = aS
	r = ab
g:
	aY = 0
	switch ad + 2 {
	case 0, 1:
		goto ab
	case 2:
		I = c
		j = ac
		ah = e
		goto h
	case 3:
		goto ac
	default:
	}
	aZ = 2
t:
	b = ac
	s = ad
	av = aY
	ae = aY
	aw = aZ
	w = aY
i:
	switch aw {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	switch w - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	h = b + s
	i = w
ah:
	if uint32(d) <= uint32(h) {
		goto u
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cY != 0 {
		goto ai
	}
	ag = 1
aj:
	switch ag + 2 {
	case 0, 1:
		bX = h
		bY = ag
		bZ = i
		b0 = i
		b1 = i
		goto v
	case 2:
		goto u
	case 3:
		b2 = h
		b3 = ag
		b4 = i
		b5 = i
		b6 = i
		goto w
	default:
		b7 = h
		b8 = ag
		b9 = i
		ca = i
		cb = i
	}
ak:
	b = b7
	s = b8
	av = b9
	ae = ca
	aw = 2
	w = cb
	goto i
al:
	if au != 0 {
		goto aa
	}
	bN = F
	goto S
R:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cQ != 0 {
		goto am
	}
an:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bH == aa {
		at = f
		aW = bD
		goto x
	}
	aT = bH
	aU = f
ao:
	bI = aT & 255
	if base.B2i32(5 <= uint32(bI-9))&base.B2i32(bI != 32) != 0 {
		goto ap
	}
	aV = aU + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if bJ != aa {
		aT = bJ
		aU = aV
		goto ao
	}
	at = aV
	aW = bD
x:
	if uint32(at) < uint32(k) {
		goto aq
	}
	bK = f
ar:
	bL = 255
	if aW&bL == bE&bL {
		goto as
	}
	bM = f
at:
	F = bM
	au = 1
au:
	if aR&base.B2i32(F == k) == 0 {
		goto al
	}
	goto o
am:
	bG = Fn27861(m, 0, f, k-f)
	a = m.M
	if bG != 1 {
		F = f
		au = bG
		goto au
	}
	goto an
ap:
	at = aU
	aW = aT
	goto x
aq:
	bK = at
	goto ar
as:
	bM = bK
	goto at
b:
	B = S
	U = T
j:
	switch U + 2 {
	case 0, 1:
		goto av
	case 2:
		bk = U
		goto y
	case 3:
		goto z
	default:
		co = U
	}
aw:
	C = B + co
	if uint32(d) <= uint32(C) {
		B = C
		U = 0
		goto j
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if db == 0 {
		B = C
		U = 1
		goto j
	}
	dc = Fn27861(m, 0, C, d-C)
	a = m.M
	B = C
	U = dc
	goto j
A:
	bi = aE + (c ^ -1)
	if bi != 0 {
		goto ax
	}
ay:
	S = aE
	T = 0
	z = bi + e
	A = aE
	goto b
az:
	aE = h
	goto A
aA:
	cm = base.B2i32(uint32(d) < uint32(j))
	S = j - cm
	T = 0
	z = az
	A = J - cm&base.B2i32(j == J)
	goto b
c:
	if uint32(t) <= uint32(n) {
		q = L
		c = N
		ac = n
		ad = 0
		d = t
		e = O
		p = P
		l = Q
		r = R
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if c7 == 0 {
		q = L
		c = N
		ac = n
		ad = 1
		d = t
		e = O
		p = P
		l = Q
		r = R
		goto g
	}
	c8 = Fn27861(m, 0, n, t-n)
	a = m.M
	q = L
	c = N
	ac = n
	ad = c8
	d = t
	e = O
	p = P
	l = Q
	r = R
	goto g
h:
	if I == d {
		goto aB
	}
	bc = j - I
	if bc != 0 {
		goto aC
	}
aD:
	bd = bc + ah
	J = j
aE:
	if l != 0 {
		goto aF
	}
aG:
	az = bd + l
	if aP == 0 {
		goto aH
	}
	cd = 0
	y = Fn9244(m, aP, cd, cd, v+28)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if y == 0 {
		goto aA
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ce = c1 + q
	cf = Fn9486(m, p, ce)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9438(m, r)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if be == 0 {
		aj = y
		goto k
	}
	cg = 0
	bf = be
	ai = cg
	K = y
	bg = cg
aI:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if c4 == 0 {
		goto aJ
	}
	ch = Fn27861(m, 0, K, bf)
	a = m.M
	switch ch + 2 {
	case 0, 1:
		goto aK
	case 2:
		ck = ai
		aD = K
		cl = bg
		goto aL
	default:
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aA = ch
	aB = c5
	aC = ai
B:
	ci = aA + K
	cj = bf - aA
	if cj != 0 {
		bf = cj
		ai = aB
		K = ci
		bg = aC
		goto aI
	}
	ck = aB
	aD = ci
	cl = aC
aL:
	switch ck&255 - 10 {
	case 0:
		goto aM
	default:
		aj = aD
	case 3:
		goto C
	}
k:
	L = ce
	N = y
	n = y
	t = aj
	O = cf + (az - p)
	P = cf
	Q = y + be - aj
	R = y
	goto c
ac:
	aZ = 1
	goto t
ab:
	aZ = 0
	goto t
D:
	bb = ay - c
	if bb != 0 {
		goto aN
	}
aO:
	I = ay
	j = ay
	ah = bb + e
	goto h
aP:
	switch i - 1 {
	case 0:
		ay = h
		goto D
	case 1:
		goto az
	default:
		I = c
		j = h
		ah = e
		goto h
	}
u:
	goto aP
w:
	b = b2
	s = b3
	av = b4
	ae = b5
	aw = 1
	w = b6
	goto i
v:
	b = bX
	s = bY
	av = bZ
	ae = b0
	aw = 0
	w = b1
	goto i
ae:
	bP = s
	a1 = av
	g = 0
	ax = b ^ -1 + d
aQ:
	af = b + g
	switch a1 - 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	G = af + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aX != bR {
		goto aT
	}
	if uint32(G) < uint32(d) {
		goto aU
	}
aV:
	aE = b + g + 1
	goto A
ad:
	a0 = 0
	cS = Fn27861(m, a0, a0, a0)
	a = m.M
	b2 = b
	b3 = s
	b4 = ae
	b5 = ae
	b6 = w
	goto w
E:
	b7 = b + g + 1
	b8 = a6
	b9 = a6
	ca = a7
	cb = a7
	goto ak
F:
	bX = b + g + 1
	bY = a5
	bZ = a5
	b0 = bW
	b1 = w
	goto v
aW:
	a4 = 2
	switch H + a4 {
	case 0, 1:
		a5 = H
		bW = a4
		goto F
	case 2:
		goto aV
	default:
		a6 = H
		a7 = a4
		goto E
	}
aX:
	goto aW
G:
	bV = 1
	bP = bT
	a1 = bU
	g = g + bV
	ax = ax - bV
	goto aQ
aU:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cW != 0 {
		goto aY
	}
	H = 1
aZ:
	if H != 1 {
		goto aX
	}
	bT = H
	bU = 2
	goto G
H:
	ay = b + g + 1
	goto D
a0:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cU != 0 {
		goto a1
	}
	x = 1
a2:
	if x == 1 {
		goto a3
	}
	bS = 1
	switch x + 2 {
	case 0, 1:
		a5 = x
		bW = bS
		goto F
	case 2:
		goto H
	default:
		a6 = x
		a7 = bS
		goto E
	}
aR:
	L = q
	N = c
	n = b + g + 1
	t = d
	O = e
	P = p
	Q = l
	R = r
	goto c
aS:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aX != cT {
		goto a4
	}
	a3 = b - c + g
	if a3 != 0 {
		goto a5
	}
a6:
	bQ = b + g + 1
	L = q
	N = bQ
	n = bQ
	t = d
	O = a3 + e
	P = p
	Q = l
	R = r
	goto c
a4:
	a2 = b - c + g - 1
	if a2 != 0 {
		goto a7
	}
a8:
	S = af
	T = bP
	z = a2 + e
	A = af
	goto b
a7:
	base.MemoryCopy(m, e, c, a2)
	goto a8
a5:
	base.MemoryCopy(m, e, c, a3)
	goto a6
aT:
	if bF == -1 {
		goto I
	}
	if bF != base.I32_extend8_s(bR) {
		goto I
	}
	if uint32(G) < uint32(d) {
		goto a0
	}
	goto H
I:
	h = b + g + 1
	i = a1
	goto ah
a1:
	cV = Fn27861(m, 0, G, ax)
	a = m.M
	x = cV
	goto a2
a3:
	bT = x
	bU = x
	goto G
aY:
	cX = Fn27861(m, 0, G, ax)
	a = m.M
	H = cX
	goto aZ
af:
	a9 = b + s
	ba = a9 - c
	if ba != 0 {
		goto a9
	}
ba:
	L = q
	N = a9
	n = a9
	t = d
	O = ba + e
	P = p
	Q = l
	R = r
	goto c
ag:
	a8 = b + (c ^ -1)
	if a8 != 0 {
		goto bb
	}
bc:
	S = b
	T = s
	z = a8 + e
	A = b
	goto b
bb:
	base.MemoryCopy(m, e, c, a8)
	goto bc
a9:
	base.MemoryCopy(m, e, c, ba)
	goto ba
ai:
	cZ = Fn27861(m, 0, h, d-h)
	a = m.M
	ag = cZ
	goto aj
aN:
	base.MemoryCopy(m, e, c, bb)
	goto aO
aB:
	bd = ah
	J = I
	goto aE
aC:
	base.MemoryCopy(m, ah, I, bc)
	goto aD
aF:
	base.MemoryCopy(m, bd, d, l)
	goto aG
aH:
	cc = 0
	if uint32(j) <= uint32(d) {
		S = j
		T = cc
		z = az
		A = J
		goto b
	}
	S = j - 1
	T = cc
	z = az
	A = J - base.B2i32(j == J)
	goto b
aJ:
	aA = 1
	aB = 0
	aC = ai
	goto B
aK:
	bh = 0
	c6 = Fn27861(m, bh, bh, bh)
	a = m.M
	aA = 1
	aB = ai
	aC = bg
	goto B
C:
	aj = aD - 1
	goto k
aM:
	if cl&255 != 13 {
		goto C
	}
	aj = aD - 2
	goto k
ax:
	base.MemoryCopy(m, e, c, bi)
	goto ay
bd:
	bl = B - A
	if bl != 0 {
		goto be
	}
bf:
	cz = q
	cA = bk
	bq = z + bl
	cB = d
	al = p
	cC = l
	br = r
	cD = B + bk
	goto s
y:
	goto bd
z:
	cn = 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if da == aa {
		bk = cn
		goto y
	}
	co = cn
	goto aw
av:
	bj = 0
	c9 = Fn27861(m, bj, bj, bj)
	a = m.M
	goto z
be:
	base.MemoryCopy(m, z, A, bl)
	goto bf
bg:
	aG = u - aF
	if aG != 0 {
		goto bh
	}
bi:
	if aG == 0 {
		aL = o
		goto l
	}
	ct = 0
	W = o
	bn = aG
	bo = ct
	ak = ct
bj:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dh == 0 {
		goto bk
	}
	cu = Fn27861(m, 0, W, bn)
	a = m.M
	switch cu + 2 {
	case 0, 1:
		goto bl
	case 2:
		aK = W
		cx = bo
		cy = ak
		goto bm
	default:
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aH = cu
	aI = ak
	aJ = di
J:
	cv = aH + W
	cw = bn - aH
	if cw != 0 {
		W = cv
		bn = cw
		bo = aI
		ak = aJ
		goto bj
	}
	aK = cv
	cx = aI
	cy = aJ
bm:
	switch cy&255 - 10 {
	case 0:
		goto bn
	default:
		aL = aK
	case 3:
		goto K
	}
l:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cz = aQ
	cA = cs
	bq = aL
	cB = k
	al = o
	cC = aS
	br = ab
	cD = u + base.B2i32(dk == aa)
	goto s
p:
	goto bg
q:
	cq = 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if de == aa {
		cs = cq
		goto p
	}
	cr = cq
	goto V
U:
	bm = 0
	dd = Fn27861(m, bm, bm, bm)
	a = m.M
	goto q
bh:
	base.MemoryCopy(m, o, aF, aG)
	goto bi
bk:
	aH = 1
	aI = ak
	aJ = 0
	goto J
bl:
	bp = 0
	dj = Fn27861(m, bp, bp, bp)
	a = m.M
	aH = 1
	aI = bo
	aJ = ak
	goto J
K:
	aL = aK - 1
	goto l
bn:
	if cx&255 != 13 {
		goto K
	}
	aL = aK - 2
	goto l
Y:
	base.MemoryCopy(m, cF, al, am)
	goto Z
W:
	Fn9438(m, bu)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn8026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, aP, b, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, O, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, c, x, bj, bk, bl, bm, y, P, bn, bo, bp, bq, br, bs, bt int32
	var Q, z, bu, R, S, h, s, bv, bw, bx, p, T, U, V, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, W, A, bM, X int32
	var bN, bO, bP, bQ, bR, bS, k, Y, bT, bU, i, Z, aa, bV, bW, d int32
	var bX, ab, bY, bZ, e, b0, B, ac, ad, C, ae, af, D, b1, ag, b2 int32
	var b3, ah, E, b4, b5, b6, b7, b8, b9, ai, ca, aj, t, cb, g, ak int32
	var al, u, cc, cd, ce, q, am, an, ao, cf, f, l, cg, j, F, ap int32
	var ch, ci, aq, ar, G, cj, ck, cl, as, cm, r, at, cn, co, au, av int32
	var cp, v, cq, cr, aw, ax, ay, cs, w, az, ct, aA, cu, aB, aC, aD int32
	var H, I, cv, n, cw, aE, J, aF, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, K, aG, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, o int32
	var cS, cT, cU, aH, cV, aI, cW, cX, aJ, cY, cZ, aK, c0, c1, c2, c3 int32
	var c4, c5, aL, c6, c7, c8, c9, da, db, dc, dd, de, aM, df, dg, L int32
	var aN, dh, di, aO, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw int32
	var dx float64
	var dy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aT, aV, aX, a0, a3, a7, ba, bf, bh, bj, bq, bs, bA, bC, bE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bH, bJ, bP, bR, bV, b6, cy, cA, cC, cE, cH, cJ, cM, cP, cT, c2
	_, _, _, _, _, _, _ = c7, c9, dj, dn, dr, dt, dv
	N = 0
	aP = m.G0
	b = aP - 432
	m.G0 = b
	if 2 <= l1 {
		goto q
	}
r:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aS - 1 {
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
	case 8:
		goto A
	case 9:
		goto B
	default:
	}
	dv = Fn8985(m, 9337952, 10)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
b:
	m.G0 = b + 432
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l1 - 1
	aQ = Fn8921(m, 8988942, b+416)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto r
	}
a:
	return
B:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dm
	dn = Fn8921(m, 9300427, b+400)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8026(m, dp+8, l1+2)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if 2 <= l1 {
		goto C
	}
h:
	dt = Fn8985(m, 9299942, 2)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
A:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	aM = Fn11325(m, 25640828, de)
	a = m.M
	if aM == 0 {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(aM)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	L = dg
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	di = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = di
	if L != 0 {
		goto F
	}
	aO = 8640633
G:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dh
	dj = Fn8921(m, 9343503, b+368)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
z:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+19)))
	if bT&64 != 0 {
		goto H
	}
	i = 0
I:
	if i != 0 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aa&32 == 0 {
		goto K
	}
L:
	bV = Fn8985(m, 9343324, 12)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 == 0 {
		goto M
	}
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bm&4 != 0 {
		goto O
	}
	y = 9355702
P:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bn != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	bs = Fn8921(m, 9300097, b+128)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
R:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q != 0 {
		goto S
	}
T:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&64 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A & -97
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	X = bM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X == 0 {
		goto U
	}
	if A&-1008 != 0 {
		goto e
	}
	Fn11207(m, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
e:
	if 2 <= l1 {
		goto V
	}
W:
	bR = Fn8985(m, 9299942, 2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = Fn8921(m, 9286275, b+48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ba = Fn8985(m, O+16, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bc != 0 {
		goto X
	}
	bh = Fn8985(m, 9323556, 11)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
w:
	dx = *(*float64)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = dx
	a3 = Fn8921(m, 9344628, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = Fn8921(m, 9344408, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
s:
	aX = Fn8985(m, 9327316, 5)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
u:
	aV = Fn8985(m, 9344093, 11)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
t:
	aT = Fn8985(m, 9344107, 12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
X:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	bf = Fn8921(m, 9343543, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
M:
	if x&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = x | 32
		bl = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
		goto N
	}
	bj = Fn8985(m, 9343324, 12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
O:
	y = 9293183
	goto P
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp - 1
	bq = Fn8921(m, 9299945, b+144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto R
S:
	z = l1 + 1
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = 0
	S = Q
	h = bu
	s = N
Y:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv&4 != 0 {
		goto Z
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = bw
	T = s
	U = bx
	V = h + 24
aa:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if by == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(b) <= uint32(bz) {
		goto ab
	}
	if p == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	bE = Fn8921(m, 9282834, b+96)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bH = Fn8985(m, p+16, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn8921(m, 9335959, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
ad:
	Fn8026(m, h, l1+2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
i:
	W = S - 1
	if W != 0 {
		R = p
		S = W
		h = V
		s = T
		goto Y
	}
	goto T
Z:
	p = R
	T = s + 1
	U = s
	V = h + 16
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	bA = Fn8921(m, 8629654, b+112)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	bC = Fn8921(m, 9335948, b+80)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto ad
U:
	Fn11795(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 - 1
	bP = Fn8921(m, 8988942, b - -64)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto W
j:
	d = Fn11588(m, l0, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+68))
	e = m.T0[bZ].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if 1073741824 <= uint32(ac) {
		goto ae
	}
	C = 9355702
af:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if d != 0 {
		goto ag
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b+192))) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	c2 = Fn8921(m, 9299972, b+176)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if c4&64 != 0 {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto d
	}
	Fn9438(m, e)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
d:
	if 2 <= l1 {
		goto ah
	}
ai:
	c9 = Fn8985(m, 9299942, 2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if i != 0 {
		goto aj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dc & -33
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aa | 32
	goto j
H:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	i = k + bU<<4 + 44
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z&32 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z | 32
	goto j
ae:
	if ac&1073741824 != 0 {
		goto ak
	}
	ad = 9290714
al:
	C = ad
	goto af
ak:
	ad = 9290117
	goto al
ag:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af&32 != 0 {
		goto am
	}
	ag = 25636192
	if ag == d {
		goto an
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = b3
ao:
	E = ah
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b+352))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e
	b6 = Fn8921(m, 9299972, b+336)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b8&64 != 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto l
	}
	Fn9438(m, e)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
l:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aj != 0 {
		goto ap
	}
aq:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cY&64 != 0 {
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto d
	}
	Fn11314(m, d)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto d
am:
	D = Fn11272(m, d)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D != b1 {
		ah = D
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af & -33
	E = D
	goto k
an:
	b2 = Fn11272(m, ag)
	a = m.M
	E = b2
	goto k
ap:
	t = l1 + 1
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = cb
	ak = 0
	al = aj
	u = N
ar:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cc&4 != 0 {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = cd
	am = ce
	an = u
	ao = g + 24
at:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch cf {
	case 0:
		goto c
	default:
		n = g
	case 12:
		goto au
	}
f:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if cw == 0 {
		goto c
	}
	aE = n
	J = 0
	aF = n + 8
av:
	cx = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(b) <= uint32(cx) {
		goto aw
	}
	if q == 0 {
		goto ax
	}
	cC = Fn9852(m, q, b+424, b+428, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = t
	cE = Fn8921(m, 9006232, b+304)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if K != 0 {
		goto ay
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cL
	cM = Fn8921(m, 9281914, b+256)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
m:
	cO = *(*int32)(unsafe.Add(a, _consts[61]))
	cP = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, 9335960, 4)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
az:
	if J == 0 {
		goto n
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cR != 0 {
		goto n
	}
	dy = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dy
	o = Fn9850(m, b+232)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t
	cT = Fn8921(m, 9344470, b+208)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aH&64 != 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = cV - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto c
	}
	if aH&128 != 0 {
		goto aA
	}
	Fn9438(m, o)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
c:
	aJ = al - 1
	if aJ != 0 {
		g = ao
		ak = q
		al = aJ
		u = an
		goto ar
	}
	goto aq
as:
	q = ak
	am = u
	an = u + 1
	ao = g + 16
	goto at
au:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		n = f
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if cg&64 != 0 {
		goto aB
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+184))
	aw = *(*int32)(unsafe.Add(a, uint32(cr+(f-l-32)>>2)))
	if aw != 0 {
		I = aw
		goto aC
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+108))
	if ay != 0 {
		goto aD
	}
aE:
	aD = 0
aF:
	H = aD
aG:
	if H == 0 {
		n = f
		goto f
	}
	I = H
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if cv&33554431 == 0 {
		n = f
		goto f
	}
	aE = f
	J = I
	aF = f + 8
	goto av
aB:
	j = l
aH:
	F = (f - j - 32) >> 4
	if F < 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if ch <= F {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ap)+184))
	aq = *(*int32)(unsafe.Add(a, uint32(ci+F<<2)))
	if aq == 0 {
		av = j
		goto p
	}
	v = aq
g:
	H = v
	goto aG
p:
	cp = Fn11592(m, av, f)
	a = m.M
	v = cp
	goto g
aI:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+184))
	au = *(*int32)(unsafe.Add(a, uint32(co+(f-r-32)>>2)))
	if au != 0 {
		v = au
		goto g
	}
	av = r
	goto p
o:
	ar = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if G < ar {
		v = ar
		goto g
	}
	if 1073741824 <= uint32(G) {
		goto aJ
	}
	r = j
	at = G
aK:
	if at&1073741824 != 0 {
		j = r
		goto aH
	}
	goto aI
aJ:
	cj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ck = Fn11325(m, 25636660, cj)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	as = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(as)+12))
	r = as
	at = cm
	goto aK
aD:
	cs = *(*int32)(unsafe.Add(a, uint32(ax)+104))
	w = cs
	az = ay * 24
aL:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if ct != 0 {
		goto aM
	}
aN:
	aB = 24
	aC = az - aB
	if aC != 0 {
		w = w + aB
		az = aC
		goto aL
	}
	goto aE
aM:
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	cu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if cu == f-l {
		aD = aA
		goto aF
	}
	goto aN
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t
	cy = Fn8921(m, 8629654, b+320)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = t
	cA = Fn8921(m, 9335948, b+240)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto az
ay:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cG == 42 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aG
	cJ = Fn8921(m, 8787717, b+288)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto m
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aG
	cH = Fn8921(m, 8905811, b+272)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto m
n:
	Fn8026(m, aE, l1+2)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
aA:
	Fn27978(m, o)
	a = m.M
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1 - 1
	c7 = Fn8921(m, 8988942, b+160)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto ai
aj:
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = db & -33
	goto b
D:
	L = 0
	goto E
F:
	aO = L
	goto G
C:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l1 - 1
	dr = Fn8921(m, 8988942, b+384)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aR, b, P, j, k, aS, aT, aU, aV, Q, aW, aX, aY, B, aZ, a0 int32
	var a1, a2, a3, R, S, a4, T, U, a5, V, a6, a7, a8, W, a9, ba int32
	var bb, bc, bd, X, be, bf, bg, Y, l, bh, d, n, e, Z, o, bi int32
	var aa, ab, bj, bk, bl, bm, bn, C, ac, bo, bp, bq, ad, br, bs, bt int32
	var bu, bv, bw, ae, af, bx, by, bz, p, bA, bB, bC, bD, bE, D, bF int32
	var ag, ah, bG, ai, bH, bI, aj, bJ, bK, bL, bM, bN, ak, bO, E, al int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, am, bZ, b0, an, b1, b2 int32
	var b3, b4, b5, ao, b6, F, ap, b7, b8, b9, ca, q, G, aq, ar, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, as, g, at, cl, au, av, cm int32
	var cn, co, aw, r, cp, s, cq, ax, ay, cr, cs, ct, t, cu, cv, az int32
	var aA, aB, cw, cx, cy, cz, cA, cB, cC, aC, cD, cE, cF, u, aD, v int32
	var cG, w, cH, aE, cI, cJ, aF, x, cK, y, cL, aG, cM, cN, cO, aH int32
	var cP, cQ, cR, cS, cT, cU, z, cV, cW, aI, cX, f, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, H, i, aJ, db, dc, dd, de int32
	var df, dg, dh, I, di, dj, dk, J, dl, dm, dn, do, dp, K, dq, dr int32
	var ds, aK, A, dt, aL, h, aM, L, du, aN, N, dv, aO, dw, aP, dx int32
	var O, dy, dz, dA, c, dB, aQ, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	_, _, _, _, _ = bk, bv, bX, c4, dz
	aR = m.G0
	b = aR - 1168
	m.G0 = b
	if l1 != 0 {
		goto r
	}
	j = 0
	k = 0
s:
	aS = base.B2i32(k == 0)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+36))
	m.T0[aU].(func(*base.Module, int32))(m, b+560)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.T0[aX].(func(*base.Module, int32))(m, Q)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	B = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+568))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l0, b+560)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 1 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if T != 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(bc)+520)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+572))
	switch bd + 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aE != 0 {
		goto x
	}
y:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aF != 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[63]))
	if x == 0 {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if cK == 21 {
		goto e
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(x)+176))
	*(*int64)(unsafe.Add(a, uint32(x)+176)) = dJ + 1
e:
	if aF == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if y == 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if cL == 21 {
		goto f
	}
	dK = *(*int64)(unsafe.Add(a, uint32(y)+176))
	*(*int64)(unsafe.Add(a, uint32(y)+176)) = dK + 1
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cM = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.T0[cN].(func(*base.Module, int32))(m, aG)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cP = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	m.T0[cQ].(func(*base.Module, int32))(m, aH)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = 1
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	m.T0[cT].(func(*base.Module, int32, int32))(m, l0+692, 4)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = z
	if k == 0 {
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z == c2 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	c4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, f, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+188))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, c6)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	H = c9
C:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	i = H
D:
	if i != 0 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	db = *(*int32)(unsafe.Add(a, _consts[64]))
	dc = *(*int32)(unsafe.Add(a, uint32(aJ)+556))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	m.T0[dd].(func(*base.Module, int32, int32, int32, int32))(m, aJ, 2008, 9209277, db)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	c = 1
b:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+568))
	aQ = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if aQ != 0 {
		goto F
	}
k:
	m.G0 = b + 1168
	return c
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = P
	k = P
	goto s
a:
	return 0
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	R = *(*int32)(unsafe.Add(a, uint32(a3)+520))
	if R == 2006 {
		c = B
		goto b
	}
	if R == 4031 {
		c = B
		goto b
	}
	S = 0
	Fn8924(m, S, 2, 8616238, S)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = B
	goto b
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a5 & -9
	V = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+556))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.T0[a7].(func(*base.Module, int32, int32, int32, int32))(m, V, T, b+1121, b+608)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	W = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.T0[ba].(func(*base.Module, int32, int32))(m, l0+692, W)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = W
	goto b
w:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cr = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.T0[cs].(func(*base.Module, int32))(m, ay)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+576)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+578)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cv
	dF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dG
	az = *(*int32)(unsafe.Add(a, uint32(b)+604))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+600))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aB != 0 {
		goto G
	}
H:
	if aA != 0 {
		goto I
	}
J:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if cC&8 != 0 {
		goto K
	}
	aC = 1
L:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	m.T0[cE].(func(*base.Module, int32, int32))(m, l0+692, aC)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	u = 0
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aD != 1 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	if v == 0 {
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if cG == 22 {
		goto g
	}
	dH = *(*int64)(unsafe.Add(a, uint32(v)+184))
	*(*int64)(unsafe.Add(a, uint32(v)+184)) = dH + 1
g:
	if aD == 0 {
		c = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if w == 0 {
		c = u
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if cH == 22 {
		c = u
		goto b
	}
	dI = *(*int64)(unsafe.Add(a, uint32(w)+184))
	*(*int64)(unsafe.Add(a, uint32(w)+184)) = dI + 1
	c = u
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = 2
	X = l0 + 692
	be = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.T0[bf].(func(*base.Module, int32, int32))(m, X, 3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+600))
	l = b + 15
	bh = m.G0
	d = bh - 528
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+520)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	o = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bi & 128
	if aa != 0 {
		goto l
	}
	if o != 0 {
		goto l
	}
	C = 9007612
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bo = *(*int32)(unsafe.Add(a, uint32(ac)+556))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.T0[bp].(func(*base.Module, int32, int32, int32, int32))(m, ac, 2068, 9209277, C)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ad = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, e, n, d+524, ad, br, bs)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ae)
	q = ad
	G = ae
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cd = *(*int32)(unsafe.Add(a, uint32(aq)+76))
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, aq, 4, ar, 3, ar, cb, cc, l0+120)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+520))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.T0[ch].(func(*base.Module, int32))(m, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if q != 0 {
		goto M
	}
N:
	m.G0 = d + 528
	as = 1
	if ce == as {
		goto O
	}
	g = G
P:
	at = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if cl&at != 0 {
		goto Q
	}
	au = 6
R:
	if g != 0 {
		goto S
	}
	av = 1
T:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.T0[cn].(func(*base.Module, int32, int32))(m, X, av)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aw != 1 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[63]))
	if r == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if cp == 22 {
		goto h
	}
	dD = *(*int64)(unsafe.Add(a, uint32(r)+184))
	*(*int64)(unsafe.Add(a, uint32(r)+184)) = dD + 1
h:
	if aw == 0 {
		c = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if s == 0 {
		c = g
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if cq == 22 {
		c = g
		goto b
	}
	dE = *(*int64)(unsafe.Add(a, uint32(s)+184))
	*(*int64)(unsafe.Add(a, uint32(s)+184)) = dE + 1
	c = g
	goto b
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bz = *(*int32)(unsafe.Add(a, _consts[65]))
	p = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, 1, 4096)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bB)
	bC = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d+520, Y)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto o
	}
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(d)+520))
	ak = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, bN, d, 513)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	al = *(*int32)(unsafe.Add(a, uint32(E)+556))
	if ak != 0 {
		goto U
	}
	bR = *(*int32)(unsafe.Add(a, uint32(al)))
	m.T0[bR].(func(*base.Module, int32))(m, E)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
V:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+52))
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, e, n, d+524, 0, bT, bU)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
d:
	q = p
	G = 1
	goto n
l:
	if o == 0 {
		goto i
	}
	ab = Fn9262(m, o, 8, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ab == 0 {
		C = 8395569
		goto m
	}
	bk = Fn9230(m, ab, 3)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if aa != 0 {
		goto i
	}
	bm = Fn8906(m, o, Y)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != -1 {
		goto i
	}
	C = 8831866
	goto m
W:
	am = 0
	bZ = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, e, n, d+524, am, ah, ag)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto X
	}
	if 0 <= D {
		q = p
		G = am
		goto n
	}
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+520))
	ao = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, b5, d, 513)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ap = *(*int32)(unsafe.Add(a, uint32(F)+556))
	if ao != 0 {
		goto Y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.T0[b9].(func(*base.Module, int32))(m, F)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
o:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+520))
	D = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, bE, p+4, 4092)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(bG)+52))
	if D <= 0 {
		goto W
	}
	bH = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, e, n, p, D, ah, ag)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+556))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	m.T0[bK].(func(*base.Module, int32, int32, int32, int32))(m, aj, 2013, 9209277, 8831969)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
U:
	bP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[bP].(func(*base.Module, int32, int32, int32, int32))(m, E, ak, 9209277, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto V
X:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(an)+556))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	m.T0[b2].(func(*base.Module, int32, int32, int32, int32))(m, an, 2013, 9209277, 8831969)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto d
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m.T0[b7].(func(*base.Module, int32, int32, int32, int32))(m, F, ao, 9209277, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto d
M:
	cj = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[cj].(func(*base.Module, int32))(m, q)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto N
O:
	g = as
	goto P
Q:
	au = at
	goto R
S:
	av = au
	goto T
G:
	cw = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[cw].(func(*base.Module, int32))(m, aB)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto H
I:
	cy = *(*int32)(unsafe.Add(a, _consts[67]))
	cz = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, aA, az, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cz
	goto J
K:
	aC = 5
	goto L
x:
	cI = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[cI].(func(*base.Module, int32))(m, aE)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto y
Z:
	if aS == 0 {
		c = I
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	if O == 0 {
		c = I
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(O)+108))
	dz = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, O, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 0
	c = I
	goto b
p:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	m.T0[dm].(func(*base.Module, int32))(m, b+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	K = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, l0, b+16)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if K == 1 {
		goto aa
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = A
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = dt
	if A&16 != 0 {
		h = 24
		goto q
	}
	if A&32 != 0 {
		h = 23
		goto q
	}
	if A&2048 != 0 {
		goto ab
	}
	aL = 163
ac:
	h = aL
q:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aM != 1 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, _consts[63]))
	if L == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	if h == du {
		goto j
	}
	aN = L + h<<3
	dL = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = dL + 1
j:
	if aM == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if N == 0 {
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if h == dv {
		goto c
	}
	aO = N + h<<3
	dM = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = dM + 1
c:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if aP == 0 {
		c = K
		goto b
	}
	m.T0[aP].(func(*base.Module, int32))(m, b+16)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	c = K
	goto b
E:
	I = 1
	di = *(*int32)(unsafe.Add(a, uint32(i)+92))
	dj = m.T0[di].(func(*base.Module, int32, int32) int32)(m, i, l0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 1 {
		goto Z
	}
	J = i
	goto p
B:
	df = *(*int32)(unsafe.Add(a, uint32(f)+92))
	dg = m.T0[df].(func(*base.Module, int32, int32) int32)(m, f, l0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 1 {
		J = f
		goto p
	}
	c = 1
	goto b
z:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+188))
	aI = m.T0[cW].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = aI
	i = aI
	goto D
A:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+188))
	c0 = m.T0[cZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	H = c0
	goto C
aa:
	dr = *(*int32)(unsafe.Add(a, uint32(J)+112))
	m.T0[dr].(func(*base.Module, int32))(m, J)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if k != 0 {
		base.MemoryFill(m, j, int32(0), int32(704))
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 0
	goto c
ab:
	aL = 25
	goto ac
F:
	m.T0[aQ].(func(*base.Module, int32))(m, b+560)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, bG, b, bH, bI, W, X, f, g, Y, Z, aa, ab, ac, ad, r int32
	var s, aE, bJ, H, I, aF, ae, bK, af, aG, ag, ah, bL, aH, bM, aI int32
	var y, ai, bN, bO, bP, bQ, bR, aJ, bS, aK, k, z, aL, aj, bT, aM int32
	var aN, bU, aO, bV, t, J, ak, aP, aQ, aR, aS, al, bW, K, u, c int32
	var A, l, B, aT, n, bX, aU, C, aV, am, aW, bY, aX, bZ, b0, aY int32
	var b1, L, D, an, E, b2, o, p, ao, F, v, aZ, a0, b3, a1, a2 int32
	var N, ap, aq, ar, a3, a4, b4, a5, a6, b5, a7, b6, b7, b8, O, as int32
	var a8, b9, d, e, q, ca, a9, ba, cb, cc, cd, bb, at, au, bc, bd int32
	var av, be, ce, cf, cg, ch, bf, bg, ci, P, bh, cj, bi, bj, ck, i int32
	var bk, bl, bm, bn, G, h, cl, Q, bo, bp, bq, br, bs, w, R, S int32
	var bt, aw, cm, cn, co, ax, cp, ay, az, bu, bv, cq, cr, cs, bw, bx int32
	var by, bz, x, T, U, bA, ct, aA, cu, aB, cv, cw, aC, aD, bB, bC int32
	var cx, cy, cz, cA, bD, cB, j, cC, cD, cE, cF, cG, cH, bE int32
	var bF int64
	_, _ = bO, bQ
	V = 0
	bG = m.G0
	b = bG - 16416
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = V
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if bH != 126 {
		K = l0
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if bI&8 == 0 {
		K = l0
		goto g
	}
	W = V
	X = V
z:
	f = b + X
	g = l0 + W
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if Y == 0 {
		goto j
	}
	if Y == 47 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if Z == 0 {
		goto k
	}
	if Z == 47 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(Z)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if aa == 0 {
		goto l
	}
	if aa == 47 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(aa)
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g+8))))
	if ab == 0 {
		goto m
	}
	if ab == 47 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g+10))))
	if ac == 0 {
		goto n
	}
	if ac == 47 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(f+4))) = uint8(ac)
	ad = W + 10
	if ad != 16380 {
		W = ad
		X = X + 5
		goto z
	}
	r = b + 8190
	s = l0 + ad + 2
c:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aE)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bJ == aE {
		goto A
	}
	bQ = Fn12055(m, 2, 0, b, b+8196, b+8224, 4096, b - -8192)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if aJ == 0 {
		K = l0
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	aK = bS
C:
	k = 0
	z = aK
D:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aL == 0 {
		t = k
		goto h
	}
	aj = k + b
	bT = base.I32_extend8_s(aL)
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bT)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	if aM == 0 {
		goto E
	}
	aN = 2
	bU = base.I32_extend8_s(aM)
	*(*uint16)(unsafe.Add(a, uint32(aj+aN))) = uint16(bU)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z+aN))))
	if aO == 0 {
		goto F
	}
	bV = base.I32_extend8_s(aO)
	*(*uint16)(unsafe.Add(a, uint32(aj+4))) = uint16(bV)
	if uint32(k) < 8184 {
		k = k + 6
		z = z + 3
		goto D
	}
	t = 8190
h:
	if 8189 < uint32(t) {
		al = t + b
		goto o
	}
	J = t
	ak = s
G:
	aP = J + b
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aQ)
	if aQ == 0 {
		goto H
	}
	aR = 2
	aS = J + aR
	if base.B2i32(8187 < uint32(J)) == 0 {
		J = aS
		ak = ak + aR
		goto G
	}
	al = aS + b
o:
	bW = 0
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(bW)
	K = b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = b
	A = K
e:
	l = A + 4
I:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l-4))))
	if B != 42 {
		goto J
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cD | 256
	if c != b {
		goto K
	}
p:
	cF = 32810
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cF)
q:
	bE = 2
	c = c + bE
	A = l - bE
	goto e
j:
	r = f
	s = g + 2
	goto c
k:
	r = f + 1
	s = g + 4
	goto c
l:
	r = f + 2
	s = g + 6
	goto c
m:
	r = f + 3
	s = g + 8
	goto c
n:
	r = f + 4
	s = g + 10
	goto c
A:
	H = 9109123
	I = 0
	Fn27733(m)
	a = m.M
	aF = Fn27947(m, H, 61)
	a = m.M
	if H == aF {
		goto L
	}
	ae = aF - H
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[69]))))
	if bK != 0 {
		y = I
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[70]))
	if af == 0 {
		y = I
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if aG == 0 {
		y = I
		goto f
	}
	ag = aG
	ah = af + 4
M:
	bL = Fn27958(m, H, ag, ae)
	a = m.M
	if bL == 0 {
		goto N
	}
O:
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aI != 0 {
		ag = aI
		ah = ah + 4
		goto M
	}
	y = I
f:
	ai = y
P:
	if ai != 0 {
		aK = ai
		goto C
	}
	bN = Fn12051(m)
	a = m.M
	bO = Fn12054(m, bN, b+8196, b+8224, 4096, b - -8192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto d
	}
	goto B
L:
	ai = 0
	goto P
Q:
	y = aH + 1
	goto f
N:
	aH = ag + ae
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bM == 61 {
		goto Q
	}
	goto O
d:
	return 0
F:
	t = k + 4
	goto h
E:
	t = k + 2
	goto h
H:
	al = aP + 2
	goto o
R:
	cG = 32831
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cH | 256
	goto q
J:
	if B != 0 {
		goto S
	}
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cg)
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ch != 0 {
		goto T
	}
U:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bh&16 != 0 {
		goto r
	}
	if bh&768 == 512 {
		goto r
	}
	j = -3
a:
	m.G0 = b + 16416
	return j
V:
	cC = B & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cC)
	goto q
S:
	if B == 63 {
		goto R
	}
	if B != 91 {
		goto V
	}
	aT = l - 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if n != 33 {
		goto W
	}
X:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aU = bX
	C = l
Y:
	if aU&65535 != 0 {
		goto Z
	}
aa:
	bY = 91
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bY)
	if n == 94 {
		goto s
	}
	if n == 33 {
		goto s
	}
	c = c + 2
	A = C
	goto e
W:
	if n != 94 {
		aU = n
		C = aT
		goto Y
	}
	goto X
ab:
	bZ = 32859
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bZ)
	if n == 94 {
		goto t
	}
	if n == 33 {
		goto t
	}
	aY = c + 2
ac:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	L = aY
	D = aV
	an = b1
ad:
	if an&65535 != 91 {
		d = L
		e = D
		q = an
		goto b
	}
	E = 91
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if b2 != 58 {
		d = L
		e = D
		q = E
		goto b
	}
	o = L
	p = D
ae:
	ao = 2
	F = 0
af:
	v = p + F
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(v+2))))
	if aZ != 58 {
		goto ag
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(v+4))))
	if b3 != 93 {
		d = o
		e = p
		q = E
		goto b
	}
	a1 = 2
	a2 = F >> 1
	N = 23125360
	ap = 8690366
ah:
	if F == 0 {
		goto u
	}
	aq = p + a1
	ar = ap
	a3 = a2
ai:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if a4 != b4 {
		goto aj
	}
	if a4 == 0 {
		goto u
	}
	a5 = 1
	a6 = a3 - a5
	if a6 != 0 {
		aq = aq + 2
		ar = ar + a5
		a3 = a6
		goto ai
	}
u:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+a2))))
	if b5 == 0 {
		goto ak
	}
aj:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if a7 != 0 {
		N = N + 8
		ap = a7
		goto ah
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if b6&16 != 0 {
		d = o
		e = p
		q = E
		goto b
	}
	j = -3
	goto a
Z:
	aV = C + 2
	am = aV
al:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if aW == 93 {
		goto ab
	}
	if aW != 0 {
		am = am + 2
		goto al
	}
	goto aa
s:
	aX = 2
	c = c + aX
	A = C - aX
	goto e
t:
	b0 = 32801
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(b0)
	aY = c + 4
	goto ac
am:
	ce = 32861
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cf | 256
	c = av + 2
	A = be
	goto e
v:
	goto am
w:
	bd = bc + 2
	if au&65535 != 93 {
		L = at
		D = bd
		an = au
		goto ad
	}
	av = at
	be = bd
	goto v
x:
	at = d + 2
	au = bb
	bc = e
	goto w
an:
	av = O
	be = v + 8
	goto v
b:
	ca = q & 255
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ca)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if a9 != 45 {
		bb = a9
		goto x
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if ba == 93 {
		bb = 45
		goto x
	}
	cb = 32813
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cb)
	cc = ba & 255
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cc)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	at = d + 6
	au = cd
	bc = e + 4
	goto w
ao:
	d = O
	e = v + 8
	q = E
	goto b
ag:
	a0 = 2
	if aZ != 0 {
		ao = ao + a0
		F = F + a0
		goto af
	}
	d = o
	e = p
	q = E
	goto b
ak:
	b7 = 32826
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(b7)
	b8 = int32(uint32(N-23125360) >> 3)
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(b8)
	O = o + 4
	as = int32(*(*uint16)(unsafe.Add(a, uint32(v+6))))
	if as != 91 {
		goto ap
	}
	a8 = v + 8
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if b9 == 58 {
		o = O
		p = a8
		goto ae
	}
	goto ao
ap:
	if as == 93 {
		goto an
	}
	d = O
	e = p + (ao - a1) + 8
	q = as
	goto b
aq:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bj&32 != 0 {
		j = bi
		goto a
	}
	if bj&16384 != 0 {
		goto ar
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = 2
	Fn27931(m, cz+cA<<(uint(bD)%32)+u<<(uint(bD)%32), P-u, 4, 7161)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto d
	}
	j = bi
	goto a
T:
	bf = b + 8224
	bg = Fn9042(m, bf, bf, b+16414, b, l1, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto d
	}
	if bg != 0 {
		j = bg
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P != u {
		goto aq
	}
	goto U
r:
	cj = Fn9043(m, l0, l1, l2, 0)
	a = m.M
	j = cj
	goto a
ar:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = P - u
	bk = 8
	bl = 0
	if i == bl {
		G = bl
		goto y
	}
	bF = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(bk)
	bm = base.I32_wrap_i64(bF)
	if uint32(i|bk) < 65536 {
		G = bm
		goto y
	}
	if base.I32_wrap_i64(int64(uint64(bF)>>32)) != 0 {
		goto as
	}
	bn = bm
at:
	G = bn
y:
	h = Fn27977(m, G)
	a = m.M
	if h == 0 {
		goto i
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if cl&3 == 0 {
		goto i
	}
	if G == 0 {
		goto i
	}
	base.MemoryFill(m, h, int32(0), G)
i:
	if h == 0 {
		goto au
	}
	Q = ck + u
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = P + (u ^ -1)
	if bq != 0 {
		goto av
	}
	az = 0
aw:
	bu = h + az<<3
	bv = (az + Q) << 2
	cq = *(*int32)(unsafe.Add(a, uint32(bp+bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(bv+bo)))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cr
ax:
	Fn27931(m, h, i, 8, 7160)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bq != 0 {
		goto ay
	}
	aD = 0
az:
	bB = (Q + aD) << 2
	bC = h + aD<<3
	cx = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bx+bB))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, uint32(bB+bw))) = cy
aA:
	Fn27978(m, h)
	a = m.M
	j = 0
	goto a
as:
	bn = -1
	goto at
au:
	j = -1
	goto a
av:
	br = Q << 2
	bs = 0
	w = h
	R = bo + br
	S = br + bp
	bt = bs
aB:
	aw = 4
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(w+aw))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(R+aw)))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = co
	ax = 8
	cp = *(*int32)(unsafe.Add(a, uint32(S+aw)))
	*(*int32)(unsafe.Add(a, uint32(w+ax))) = cp
	ay = bt - 2
	if bs-i&-2 != ay {
		w = w + 16
		R = R + ax
		S = S + ax
		bt = ay
		goto aB
	}
	if i&1 == 0 {
		goto ax
	}
	az = 0 - ay
	goto aw
ay:
	by = Q << 2
	bz = 0
	x = h
	T = bx + by
	U = by + bw
	bA = bz
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	aA = 4
	cu = *(*int32)(unsafe.Add(a, uint32(x+aA)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	aB = 8
	cv = *(*int32)(unsafe.Add(a, uint32(x+aB)))
	*(*int32)(unsafe.Add(a, uint32(T+aA))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(U+aA))) = cw
	aC = bA - 2
	if bz-i&-2 != aC {
		x = x + 16
		T = T + aB
		U = U + aB
		bA = aC
		goto aC
	}
	if i&1 == 0 {
		goto aA
	}
	aD = 0 - aC
	goto az
K:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c-2))))
	if cE == 32810 {
		l = l + 2
		goto I
	}
	goto p
	goto p
}
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bK, ep, b, eq, J, v, n, er, bL, f, es, et, eu, bM, ev, bN int32
	var ew, ex, bO, e, g, X, az, ey, ez, bP, bQ, bR, eA, bS, eB, bT int32
	var eC, eD, bU, K, bV, eE, eF, eG, eH, bW, eI, eJ, bX, eK, bY, eL int32
	var eM, bZ, eN, eO, eP, b0, eQ, b1, eR, eS, eT, o, c, k, h, b2 int32
	var eU, eV, b3, eW, b4, eX, eY, aA, aB, b5, aC, b6, eZ, b7, b8, e0 int32
	var Y, e1, Z, b9, aD, e2, e3, e4, e5, e6, aE, aF, aG, e7, e8, ca int32
	var e9, fa, fb, fc, cb, fd, cc, fe, ff, cd, ce, aH, w, aI, L, cf int32
	var aJ, cg, ch, aa, ab, ci, cj, fg, ck, cl, aK, x, aL, N, cm, aM int32
	var cn, co, ac, ad, cp, cq, fh, cr, cs, aN, y, aO, O, ct, aP, cu int32
	var cv, ae, af, cw, cx, fi, cy, cz, aQ, z, aR, P, cA, aS, cB, cC int32
	var ag, ah, cD, cE, fj, fk, cF, fl, cG, fm, fn, aT, fo, aU, A, cH int32
	var aV, cI, aW, cJ, aX, cK, cL, cM, aY, fp, cN, aZ, cO, cP, ai, fq int32
	var p, aj, cQ, fr, fs, ft, cR, fu, cS, fv, cT, cU, ak, fw, fx, cV int32
	var a0, a1, fy, Q, fz, fA, a2, fB, a3, B, cW, a4, cX, a5, cY, a6 int32
	var cZ, c0, c1, a7, fC, c2, a8, c3, c4, al, fD, q, fE, fF, fG, fH int32
	var fI, c5, c6, fJ, i, c7, fK, c8, fL, c9, fM, fN, fO, fP, R, fQ int32
	var fR, fS, fT, fU, r, da, fV, db, dc, fW, dd, fX, de, a9, ba, df int32
	var fY, fZ, f0, dg, f1, dh, f2, f3, j, d, l, di, dj, bb, C, bc int32
	var S, dk, bd, dl, dm, am, an, dn, do, f4, dp, dq, be, D, bf, T int32
	var dr, bg, ds, dt, ao, ap, du, dv, f5, dw, dx, bh, E, bi, U, dy int32
	var bj, dz, dA, aq, ar, dB, dC, f6, dD, dE, bk, F, bl, V, dF, bm int32
	var dG, dH, as, at, dI, dJ, f7, f8, dK, f9, dL, ga, gb, gc, gd, bn int32
	var ge, bo, G, dM, bp, dN, bq, dO, br, dP, dQ, dR, bs, gf, dS, bt int32
	var dT, dU, au, gg, s, av, dV, gh, gi, gj, dW, gk, dX, gl, dY, dZ int32
	var aw, gm, gn, d0, bu, bv, gp, gq, d1, gr, d2, gs, gt, bw, gu, bx int32
	var H, d3, by, d4, bz, d5, bA, d6, d7, d8, bB, gv, d9, bC, ea, eb int32
	var ax, gw, t, gx, gy, gz, gA, W, gB, gC, gD, gE, ec, gF, ed, bD int32
	var gG, bE, I, ee, bF, ef, bG, eg, bH, eh, ei, ej, bI, gH, ek, bJ int32
	var el, em, ay, gI, u, gJ, gK, gL, gM, gN, gO, en, gP, eo, gQ, gR int32
	var gS, gT, gU, gV int32
	_, _, _ = gy, gK, gM
	bK = 0
	ep = m.G0
	b = ep - 48
	m.G0 = b
	if l2 == bK {
		goto s
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if eq != 7 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J == 0 {
		goto s
	}
	v = l0 - 1
aa:
	n = v + 1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if er == 32 {
		v = n
		goto aa
	}
	bL = Fn27955(m, n)
	a = m.M
	f = bL + 1
	if uint32(f) < 32769 {
		goto ab
	}
	es = Fn9485(m, f)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	e = es
ac:
	if f != 0 {
		goto ad
	}
ae:
	g = 0
af:
	X = g + e
	az = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch az - 32 {
	case 0, 14:
		goto ag
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto t
	default:
	}
	if az == 0 {
		goto ah
	}
	if az != 91 {
		goto t
	}
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ey)
	bQ = X
	bR = 1
ai:
	if g == 0 {
		goto aj
	}
	if g != 4 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, _consts[71]))
	if bU == 0 {
		goto f
	}
	K = bU
ak:
	bV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bV == 0 {
		goto H
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if eE == 1 {
		goto H
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+26)))
	if eF&16 == 0 {
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if eG != J {
		goto f
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if eH != 1936287860 {
		goto f
	}
	bW = 0
	Fn11869(m, bW, 8534630, bW)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eJ == 0 {
		goto I
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	eK = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eK - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto I
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, eL)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
I:
	if 32769 <= uint32(f) {
		goto d
	}
b:
	m.G0 = b + 48
	return
ab:
	bO = b - (bL+16)&-16
	m.G0 = bO
	e = bO
	goto ac
s:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eu == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = ev - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, ew)
	a = m.M
	ex = m.ExcPending
	if ex == 0 {
		goto b
	}
a:
	return
ad:
	base.MemoryCopy(m, e, n, f)
	goto ae
ah:
	bP = 0
	bQ = bP
	bR = bP
	goto ai
t:
	g = g + 1
	goto af
ag:
	ez = 95
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ez)
	goto t
d:
	Fn9438(m, e)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto b
aj:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eA == 0 {
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eB = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = eB - 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto J
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, eC)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
J:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
f:
	if J != 25636192 {
		goto u
	}
	if g != 7 {
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	eO = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if eN^1112493127|(eO^1397506370) != 0 {
		goto u
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eP == 0 {
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	if b1 != 0 {
		goto K
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, eR)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
K:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if bZ != 0 {
		K = bZ
		goto ak
	}
	goto f
u:
	if bR != 0 {
		goto al
	}
	de = g
	a9 = J
	ba = e
am:
	if ba != 0 {
		j = de
		d = ba
		l = a9
		goto L
	}
	df = a9
an:
	fY = Fn11300(m, df, l1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != 0 {
		goto c
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if f0 == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	f1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = f1 - 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	if dh != 0 {
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, f2)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
c:
	if uint32(f) < 32769 {
		goto b
	}
	goto d
M:
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < bD {
		goto l
	}
	if bD <= 47 {
		goto ao
	}
ap:
	bE = b + 8
	I = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bF = base.B2i32(ee == 45)
	ef = e + bF
	bG = int32(*(*int8)(unsafe.Add(a, uint32(ef))))
	if base.B2i32(bG == 48)&base.B2i32(2 <= uint32(g)) != 0 {
		u = I
		goto g
	}
	eg = g - bF
	if 10 < eg {
		u = I
		goto g
	}
	if base.B2i32(eg == 10)&base.B2i32(51 <= bG) != 0 {
		u = I
		goto g
	}
	bH = bG - 48
	*(*int32)(unsafe.Add(a, uint32(bE))) = bH
	if ee == 45 {
		goto aq
	}
	eh = 1
ar:
	if g != eh {
		goto as
	}
	ay = bH
at:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gI == 45 {
		goto au
	}
	if ay < 0 {
		u = I
		goto g
	}
av:
	u = 1
g:
	if u == 0 {
		goto l
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gK = Fn11311(m, ed, gJ)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
aw:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if gO == 0 {
		goto N
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	gP = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = gP - 1
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	if eo != 0 {
		goto N
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, gQ)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
N:
	gS = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if gS == 0 {
		goto ax
	}
O:
	if uint32(f) < 32769 {
		goto b
	}
	goto d
L:
	if uint32(j) < 7 {
		goto m
	}
	di = 9225394
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dj == 0 {
		goto ay
	}
	bb = d + 1
	C = di
	bc = 6
	S = dj
az:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if S != dk {
		am = C
		an = S
		goto v
	}
	if dk == 0 {
		am = C
		an = S
		goto v
	}
	if bc == 0 {
		am = C
		an = S
		goto v
	}
	bd = 1
	dl = C + bd
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if dm != 0 {
		bb = bb + bd
		C = dl
		bc = bc - bd
		S = dm
		goto az
	}
	am = dl
	an = 0
v:
	dn = am
	do = an
aA:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if do-f4 == 0 {
		goto aB
	}
aC:
	if uint32(j) < 9 {
		goto m
	}
	dw = 9225461
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dx == 0 {
		goto aD
	}
	bh = d + 1
	E = dw
	bi = 8
	U = dx
aE:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if U != dy {
		aq = E
		ar = U
		goto w
	}
	if dy == 0 {
		aq = E
		ar = U
		goto w
	}
	if bi == 0 {
		aq = E
		ar = U
		goto w
	}
	bj = 1
	dz = E + bj
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if dA != 0 {
		bh = bh + bj
		E = dz
		bi = bi - bj
		U = dA
		goto aE
	}
	aq = dz
	ar = 0
w:
	dB = aq
	dC = ar
aF:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if dC-f6 != 0 {
		goto m
	}
	dD = 9225461
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dE == 0 {
		goto aG
	}
	bk = v + 2
	F = dD
	bl = 8
	V = dE
aH:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if V != dF {
		as = F
		at = V
		goto x
	}
	if dF == 0 {
		as = F
		at = V
		goto x
	}
	if bl == 0 {
		as = F
		at = V
		goto x
	}
	bm = 1
	dG = F + bm
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if dH != 0 {
		bk = bk + bm
		F = dG
		bl = bl - bm
		V = dH
		goto aH
	}
	as = dG
	at = 0
x:
	dI = as
	dJ = at
aI:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if dJ-f7 == 0 {
		goto m
	}
aJ:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if f8 == 0 {
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = f9 - 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	if dL != 0 {
		goto P
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, ga)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
P:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
al:
	eT = *(*int32)(unsafe.Add(a, _consts[73]))
	if eT <= 0 {
		goto M
	}
	o = bQ
	c = e
	k = J
	h = g
	b2 = bK
aK:
	eU = *(*int32)(unsafe.Add(a, _consts[58]))
	if eU != 0 {
		goto aL
	}
	aA = o + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	b5 = base.B2i32(aB != 32) & base.B2i32(uint32((aB-14)&255) < 251)
	if b5 != 0 {
		goto aM
	}
	aC = o + 2
aN:
	if b5 != 0 {
		goto aO
	}
	b6 = 2
aP:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(o+b6))))
	if eZ == 93 {
		goto aQ
	}
	b7 = 93
	b8 = Fn27947(m, aC, b7)
	a = m.M
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if e0 == b7 {
		goto aR
	}
	Y = 0
aS:
	if Y == 0 {
		goto aT
	}
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(e5)
	e6 = Fn27955(m, aA)
	a = m.M
	aE = Y
	aF = aA
	aG = e6
aU:
	if c == 0 {
		goto aV
	}
	if uint32(h) < 7 {
		goto n
	}
	cd = 9225394
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ce == 0 {
		goto aW
	}
	aH = c + 1
	w = cd
	aI = 6
	L = ce
aX:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if L != cf {
		aa = w
		ab = L
		goto y
	}
	if cf == 0 {
		aa = w
		ab = L
		goto y
	}
	if aI == 0 {
		aa = w
		ab = L
		goto y
	}
	aJ = 1
	cg = w + aJ
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if ch != 0 {
		aH = aH + aJ
		w = cg
		aI = aI - aJ
		L = ch
		goto aX
	}
	aa = cg
	ab = 0
y:
	ci = aa
	cj = ab
aY:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if cj-fg == 0 {
		goto aZ
	}
a0:
	if uint32(h) < 9 {
		goto n
	}
	cr = 9225461
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cs == 0 {
		goto a1
	}
	aN = c + 1
	y = cr
	aO = 8
	O = cs
a2:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if O != ct {
		ae = y
		af = O
		goto z
	}
	if ct == 0 {
		ae = y
		af = O
		goto z
	}
	if aO == 0 {
		ae = y
		af = O
		goto z
	}
	aP = 1
	cu = y + aP
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cv != 0 {
		aN = aN + aP
		y = cu
		aO = aO - aP
		O = cv
		goto a2
	}
	ae = cu
	af = 0
z:
	cw = ae
	cx = af
a3:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cx-fi != 0 {
		goto n
	}
	cy = 9225461
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cz == 0 {
		goto a4
	}
	aQ = v + 2
	z = cy
	aR = 8
	P = cz
a5:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if P != cA {
		ag = z
		ah = P
		goto A
	}
	if cA == 0 {
		ag = z
		ah = P
		goto A
	}
	if aR == 0 {
		ag = z
		ah = P
		goto A
	}
	aS = 1
	cB = z + aS
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cC != 0 {
		aQ = aQ + aS
		z = cB
		aR = aR - aS
		P = cC
		goto a5
	}
	ag = cB
	ah = 0
A:
	cD = ag
	cE = ah
a6:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if cE-fj == 0 {
		goto n
	}
a7:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if fk == 0 {
		goto Q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	fl = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = fl - 1
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	if cG != 0 {
		goto Q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, fm)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
Q:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
a8:
	de = aG
	a9 = da
	ba = aF
	goto am
aL:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eV == 0 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eW = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = eW - 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	if b4 != 0 {
		goto R
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
R:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
aM:
	aC = aA
	goto aN
aO:
	b6 = 1
	goto aP
aQ:
	aE = aC
	aF = 0
	aG = 0
	goto aU
aR:
	Y = b8
	goto aS
aT:
	e1 = 95
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(e1)
	Z = o + 2
	b9 = aB
a9:
	aD = b9 & 255
	switch aD - 32 {
	case 0, 14:
		goto S
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto B
	default:
	}
	if aD == 91 {
		goto S
	}
	if aD != 0 {
		goto B
	}
	if c == 0 {
		df = k
		goto an
	}
	e2 = Fn27955(m, c)
	a = m.M
	j = e2
	d = c
	l = k
	goto L
B:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	Z = Z + 1
	b9 = e4
	goto a9
S:
	e3 = 95
	*(*uint8)(unsafe.Add(a, uint32(Z-1))) = uint8(e3)
	goto B
e:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if fV == 91 {
		goto ba
	}
	goto a8
aV:
	e7 = Fn11255(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e7
	ca = Fn11300(m, k, b+24)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if ca != 0 {
		r = ca
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11314(m, fa)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if fc == 0 {
		goto T
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = fd - 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if cc != 0 {
		goto T
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, fe)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
T:
	if 32769 <= uint32(f) {
		goto d
	}
	goto b
n:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < aT {
		goto o
	}
	if aT <= 47 {
		goto bb
	}
bc:
	aU = b + 8
	A = 0
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aV = base.B2i32(cH == 45)
	cI = c + aV
	aW = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	if base.B2i32(aW == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		p = A
		goto h
	}
	cJ = h - aV
	if 10 < cJ {
		p = A
		goto h
	}
	if base.B2i32(cJ == 10)&base.B2i32(51 <= aW) != 0 {
		p = A
		goto h
	}
	aX = aW - 48
	*(*int32)(unsafe.Add(a, uint32(aU))) = aX
	if cH == 45 {
		goto bd
	}
	cK = 1
be:
	if h != cK {
		goto bf
	}
	ai = aX
bg:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fq == 45 {
		goto bh
	}
	if ai < 0 {
		p = A
		goto h
	}
bi:
	p = 1
h:
	if p == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = 0
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if fr&4 != 0 {
		goto bj
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+(fv|aj)<<2)))
	if cT == -1 {
		a0 = cQ
		goto C
	}
	cU = cT
bk:
	ak = cU + cS
	fw = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if fw != aj {
		goto U
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if fx != 0 {
		goto U
	}
	a1 = ak
V:
	Q = a1
bl:
	if Q == 0 {
		goto bm
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if c5 == 12 {
		goto bn
	}
	i = Q
	c7 = c5
bo:
	if c7&255 != 7 {
		goto bp
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	fQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(fQ) < 2 {
		r = i
		goto e
	}
	fR = Fn11278(m, R)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = fR
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if fT&64 != 0 {
		r = i
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = fU - 1
	r = i
	goto e
aW:
	ci = cd
	cj = 0
	goto aY
aZ:
	ck = 9225394
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cl == 0 {
		goto bq
	}
	aK = v + 2
	x = ck
	aL = 6
	N = cl
br:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if N != cm {
		ac = x
		ad = N
		goto D
	}
	if cm == 0 {
		ac = x
		ad = N
		goto D
	}
	if aL == 0 {
		ac = x
		ad = N
		goto D
	}
	aM = 1
	cn = x + aM
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if co != 0 {
		aK = aK + aM
		x = cn
		aL = aL - aM
		N = co
		goto br
	}
	ac = cn
	ad = 0
D:
	cp = ac
	cq = ad
bs:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if cq-fh != 0 {
		goto a7
	}
	goto a0
bq:
	cp = ck
	cq = 0
	goto bs
a1:
	cw = cr
	cx = 0
	goto a3
a4:
	cD = cy
	cE = 0
	goto a6
o:
	fy = Fn11250(m, k, c, h)
	a = m.M
	Q = fy
	goto bl
bb:
	if aT != 45 {
		goto o
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((fo-58)&255) < 246 {
		goto o
	}
	goto bc
bd:
	cK = 2
	goto be
bf:
	cL = aV ^ -1 + h
	cM = aX
	aY = cI + 1
bt:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cN = (fp - 48) & 255
	if 9 < uint32(cN) {
		p = A
		goto h
	}
	aZ = cM*10 + cN
	*(*int32)(unsafe.Add(a, uint32(aU))) = aZ
	cO = 1
	cP = cL - cO
	if cP != 0 {
		cL = cP
		cM = aZ
		aY = aY + cO
		goto bt
	}
	ai = aZ
	goto bg
bh:
	if ai-1 < 0 {
		p = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0 - ai
	goto bi
C:
	a1 = a0
	goto V
bj:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aj) < uint32(fs) {
		goto bu
	}
bv:
	a1 = 0
	goto V
bu:
	ft = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cR = ft + aj<<4
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+8)))
	if fu != 0 {
		a0 = cR
		goto C
	}
	goto bv
bw:
	a0 = cQ
	goto C
U:
	cV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cV != -1 {
		cU = cV
		goto bk
	}
	goto bw
bm:
	fz = Fn11255(m)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < a2 {
		goto p
	}
	if a2 <= 47 {
		goto bx
	}
by:
	a3 = b + 44
	B = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a4 = base.B2i32(cW == 45)
	cX = c + a4
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	if base.B2i32(a5 == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		q = B
		goto i
	}
	cY = h - a4
	if 10 < cY {
		q = B
		goto i
	}
	if base.B2i32(cY == 10)&base.B2i32(51 <= a5) != 0 {
		q = B
		goto i
	}
	a6 = a5 - 48
	*(*int32)(unsafe.Add(a, uint32(a3))) = a6
	if cW == 45 {
		goto bz
	}
	cZ = 1
bA:
	if h != cZ {
		goto bB
	}
	al = a6
bC:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fD == 45 {
		goto bD
	}
	if al < 0 {
		q = B
		goto i
	}
bE:
	q = 1
i:
	if q == 0 {
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fF = Fn11302(m, k, fE, b+8)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	r = fF
	goto e
p:
	fH = Fn11293(m, k, c, h, b+8)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	r = fH
	goto e
bx:
	if a2 != 45 {
		goto p
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((fB-58)&255) < 246 {
		goto p
	}
	goto by
bz:
	cZ = 2
	goto bA
bB:
	c0 = a4 ^ -1 + h
	c1 = a6
	a7 = cX + 1
bF:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	c2 = (fC - 48) & 255
	if 9 < uint32(c2) {
		q = B
		goto i
	}
	a8 = c1*10 + c2
	*(*int32)(unsafe.Add(a, uint32(a3))) = a8
	c3 = 1
	c4 = c0 - c3
	if c4 != 0 {
		c0 = c4
		c1 = a8
		a7 = a7 + c3
		goto bF
	}
	al = a8
	goto bC
bD:
	if al-1 < 0 {
		q = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0 - al
	goto bE
bn:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+8)))
	i = c6
	c7 = fJ
	goto bo
bp:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if fK == 0 {
		goto W
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	fL = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = fL - 1
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if c9 != 0 {
		goto W
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, fM)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
W:
	fO = Fn11255(m)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = fO
	r = i
	goto e
ba:
	db = 1
	dc = aE + db
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(fW)
	dd = b2 + db
	fX = *(*int32)(unsafe.Add(a, _consts[73]))
	if fX <= dd {
		goto M
	}
	o = dc
	c = aF
	k = da
	h = aG
	b2 = dd
	goto aK
m:
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if gc == 0 {
		goto E
	}
	gd = *(*int32)(unsafe.Add(a, _consts[51]))
	if l != gd {
		goto E
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 57 < bn {
		goto q
	}
	if bn <= 47 {
		goto bG
	}
bH:
	bo = b + 8
	G = 0
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bp = base.B2i32(dM == 45)
	dN = d + bp
	bq = int32(*(*int8)(unsafe.Add(a, uint32(dN))))
	if base.B2i32(bq == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		s = G
		goto j
	}
	dO = j - bp
	if 10 < dO {
		s = G
		goto j
	}
	if base.B2i32(dO == 10)&base.B2i32(51 <= bq) != 0 {
		s = G
		goto j
	}
	br = bq - 48
	*(*int32)(unsafe.Add(a, uint32(bo))) = br
	if dM == 45 {
		goto bI
	}
	dP = 1
bJ:
	if j != dP {
		goto bK
	}
	au = br
bL:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gg == 45 {
		goto bM
	}
	if au < 0 {
		s = G
		goto j
	}
bN:
	s = 1
j:
	if s == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dV = 0
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if gh&4 != 0 {
		goto bO
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+(gl|av)<<2)))
	if dY == -1 {
		bu = dV
		goto F
	}
	dZ = dY
bP:
	aw = dZ + dX
	gm = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if gm != av {
		goto X
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if gn != 0 {
		goto X
	}
	bv = aw
Y:
	if bv != 0 {
		goto Z
	}
E:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 57 < bw {
		goto r
	}
	if bw <= 47 {
		goto bQ
	}
bR:
	bx = b + 8
	H = 0
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	by = base.B2i32(d3 == 45)
	d4 = d + by
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d4))))
	if base.B2i32(bz == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		t = H
		goto k
	}
	d5 = j - by
	if 10 < d5 {
		t = H
		goto k
	}
	if base.B2i32(d5 == 10)&base.B2i32(51 <= bz) != 0 {
		t = H
		goto k
	}
	bA = bz - 48
	*(*int32)(unsafe.Add(a, uint32(bx))) = bA
	if d3 == 45 {
		goto bS
	}
	d6 = 1
bT:
	if j != d6 {
		goto bU
	}
	ax = bA
bV:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gw == 45 {
		goto bW
	}
	if ax < 0 {
		t = H
		goto k
	}
bX:
	t = 1
k:
	if t == 0 {
		goto r
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gy = Fn11302(m, l, gx, l1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto c
ay:
	dn = di
	do = 0
	goto aA
aB:
	dp = 9225394
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dq == 0 {
		goto bY
	}
	be = v + 2
	D = dp
	bf = 6
	T = dq
bZ:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if T != dr {
		ao = D
		ap = T
		goto G
	}
	if dr == 0 {
		ao = D
		ap = T
		goto G
	}
	if bf == 0 {
		ao = D
		ap = T
		goto G
	}
	bg = 1
	ds = D + bg
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if dt != 0 {
		be = be + bg
		D = ds
		bf = bf - bg
		T = dt
		goto bZ
	}
	ao = ds
	ap = 0
G:
	du = ao
	dv = ap
b0:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if dv-f5 != 0 {
		goto aJ
	}
	goto aC
bY:
	du = dp
	dv = 0
	goto b0
aD:
	dB = dw
	dC = 0
	goto aF
aG:
	dI = dD
	dJ = 0
	goto aI
Z:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if gq == 0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gr = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = gr - 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	if d2 != 0 {
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, gs)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto c
q:
	gp = Fn11250(m, l, d, j)
	a = m.M
	if gp == 0 {
		goto E
	}
	goto Z
bG:
	if bn != 45 {
		goto q
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((ge-58)&255) < 246 {
		goto q
	}
	goto bH
bI:
	dP = 2
	goto bJ
bK:
	dQ = bp ^ -1 + j
	dR = br
	bs = dN + 1
b1:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dS = (gf - 48) & 255
	if 9 < uint32(dS) {
		s = G
		goto j
	}
	bt = dR*10 + dS
	*(*int32)(unsafe.Add(a, uint32(bo))) = bt
	dT = 1
	dU = dQ - dT
	if dU != 0 {
		dQ = dU
		dR = bt
		bs = bs + dT
		goto b1
	}
	au = bt
	goto bL
bM:
	if au-1 < 0 {
		s = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0 - au
	goto bN
F:
	bv = bu
	goto Y
bO:
	gi = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(av) < uint32(gi) {
		goto b2
	}
b3:
	bv = 0
	goto Y
b2:
	gj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dW = gj + av<<4
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+8)))
	if gk != 0 {
		bu = dW
		goto F
	}
	goto b3
b4:
	bu = dV
	goto F
X:
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if d0 != -1 {
		dZ = d0
		goto bP
	}
	goto b4
r:
	gA = *(*int32)(unsafe.Add(a, _consts[74]))
	W = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, d, j, 0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	Fn11286(m, l, W, l1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if gD&64 != 0 {
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	ec = gE - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ec
	if ec != 0 {
		goto c
	}
	Fn9438(m, W)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto c
bQ:
	if bw != 45 {
		goto r
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((gu-58)&255) < 246 {
		goto r
	}
	goto bR
bS:
	d6 = 2
	goto bT
bU:
	d7 = by ^ -1 + j
	d8 = bA
	bB = d4 + 1
b5:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	d9 = (gv - 48) & 255
	if 9 < uint32(d9) {
		t = H
		goto k
	}
	bC = d8*10 + d9
	*(*int32)(unsafe.Add(a, uint32(bx))) = bC
	ea = 1
	eb = d7 - ea
	if eb != 0 {
		d7 = eb
		d8 = bC
		bB = bB + ea
		goto b5
	}
	ax = bC
	goto bV
bW:
	if ax-1 < 0 {
		t = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0 - ax
	goto bX
l:
	gM = Fn11310(m, ed, e, g)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto aw
ao:
	if bD != 45 {
		goto l
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((gG-58)&255) < 246 {
		goto l
	}
	goto ap
aq:
	eh = 2
	goto ar
as:
	ei = bF ^ -1 + g
	ej = bH
	bI = ef + 1
b6:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	ek = (gH - 48) & 255
	if 9 < uint32(ek) {
		u = I
		goto g
	}
	bJ = ej*10 + ek
	*(*int32)(unsafe.Add(a, uint32(bE))) = bJ
	el = 1
	em = ei - el
	if em != 0 {
		ei = em
		ej = bJ
		bI = bI + el
		goto b6
	}
	ay = bJ
	goto at
au:
	if ay-1 < 0 {
		u = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0 - ay
	goto av
ax:
	gT = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b))) = gT
	Fn8924(m, 0, 2, 9219175, b)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto O
	goto O
}
func Fn9405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b5, e, ab, b6, b7, b8, b9, ca, cb, cc, cd, ac, ce, cf, cg int32
	var ch, ci, cj, ck, cl, ad, cm, D, cn, co, p, j, cp, ae, af, cq int32
	var ag, cr, ah, cs, ct, cu, ai, E, aj, cv, ak, cw, al, am, cx, cy int32
	var an, cz, k, cA, cB, cC, cD, cE, ao, ap, cF, aq, cG, ar, as, at int32
	var cH, cI, au, cJ, cK, q, cL, av, aw, r, cM, cN, ax, ay, cO, cP int32
	var az, cQ, aA, cR, aB, cS, cT, aC, cU, cV, aD, cW, b, aE, aF, F int32
	var s, cX, aG, G, cY, aH, cZ, aI, c0, c1, c2, aJ, aK, aL, aM, t int32
	var l, c3, c4, c5, c6, c7, c8, c9, da, aN, db, dc, dd, de, df, dg int32
	var dh, di, dj, aO, dk, dl, dm, dn, do, dp, dq, dr, aP, aQ, ds, H int32
	var aR, dt, aS, du, aT, aU, dv, dw, aV, aW, dx, dy, dz, aX, aY, dA int32
	var dB, dC, aZ, dD, dE, u, I, v, dF, J, n, a0, K, a1, L, a2 int32
	var N, a3, a4, a5, O, dG, a6, P, a7, a8, w, dH, h, Q, a9, dI int32
	var dJ, ba, dK, bb, bc, bd, dL, be, x, dM, dN, dO, bf, bg, dP, bh int32
	var dQ, bi, bj, bk, dR, dS, dT, dU, R, bl, dV, bm, dW, bn, bo, dX int32
	var dY, dZ, y, S, z, d0, T, o, bp, U, bq, V, br, W, bs, bt int32
	var bu, X, d1, bv, Y, bw, bx, A, d2, i, d3, by, d4, bz, d5, d6 int32
	var d7, Z, bA, d8, bB, d9, bC, bD, ea, eb, bE, ec, ed, bF, ee, ef int32
	var aa, bG, eg, bH, eh, bI, bJ, ei, ej, B, ek, el, bK, em, C, en int32
	var eo, ep, c int32
	var eq, er, es, et, eu, ev, ew, ex, ey, bL, f, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, ez int64
	var eA, eB, eC, eD int64
	d = 0
	b5 = m.G0
	e = b5 - 16
	m.G0 = e
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch ab - 8 {
	case 0, 45, 46, 47, 48:
		goto p
	default:
	case 15, 19, 67, 73, 76, 79, 82, 85, 88, 90, 107, 147:
		goto q
	case 16, 24, 68, 74, 77, 80, 83, 86, 89, 124, 125, 126, 127:
		goto r
	case 17, 21, 25, 30, 31, 32, 33, 165, 166, 167, 168, 169, 170, 171, 172:
		goto s
	case 20:
		goto t
	case 22, 154:
		c = d
		goto c
	case 51:
		goto u
	case 53:
		goto v
	case 63, 64:
		goto w
	case 101, 130:
		goto x
	case 104:
		goto y
	case 105:
		goto z
	case 120:
		goto A
	case 140:
		goto B
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bG = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bG
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bH = Fn9486(m, eg, bG<<4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bH
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	bI = aa << 4
	bJ = bH + bI
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(bJ))) = eD
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(ej+bI)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
b:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(B)
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	el = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = ek + el<<4
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+8)))
	if em != 6 {
		c = B
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(bK)))
	en = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if en != 0 {
		c = B
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ep = Fn11766(m, C+16, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ep
	c = B
c:
	m.G0 = e + 16
	return c
p:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(bE) {
		c = d
		goto c
	}
	if bE != 6 {
		goto C
	}
	bF = ab
D:
	if bF&255 != 8 {
		goto i
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ee != 1 {
		goto i
	}
	ef = 53
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ef)
	goto i
w:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dZ != 6 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	if 57 < S {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if S <= 47 {
		goto E
	}
F:
	T = y + 16
	o = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = base.B2i32(bp == 45)
	bq = T + U
	V = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	if base.B2i32(V == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		i = o
		goto d
	}
	br = z - U
	if 10 < br {
		i = o
		goto d
	}
	if base.B2i32(br == 10)&base.B2i32(51 <= V) != 0 {
		i = o
		goto d
	}
	W = V - 48
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if bp == 45 {
		goto G
	}
	bs = 1
H:
	if z != bs {
		goto I
	}
	A = W
J:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d2 == 45 {
		goto K
	}
	if A < 0 {
		i = o
		goto d
	}
L:
	i = 1
d:
	if i == 0 {
		goto f
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if d3 == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = d4 - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11795(m, d5)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d7
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bA = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bA
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bB = Fn9486(m, d8, bA<<4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bC = Z << 4
	bD = bB + bC
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(bD))) = eC
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(eb+bC)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto b
q:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dE != 6 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(u)+16)))
	if 57 < I {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if I <= 47 {
		goto M
	}
N:
	J = u + 16
	n = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = base.B2i32(a0 == 45)
	a1 = J + K
	L = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	if base.B2i32(L == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		h = n
		goto e
	}
	a2 = v - K
	if 10 < a2 {
		h = n
		goto e
	}
	if base.B2i32(a2 == 10)&base.B2i32(51 <= L) != 0 {
		h = n
		goto e
	}
	N = L - 48
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if a0 == 45 {
		goto O
	}
	a3 = 1
P:
	if v != a3 {
		goto Q
	}
	w = N
R:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dH == 45 {
		goto S
	}
	if w < 0 {
		h = n
		goto e
	}
T:
	h = 1
e:
	if h == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	a9 = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = a9
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ba = Fn9486(m, dJ, a9<<4)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ba
	bb = 4
	bc = Q << (uint(bb) % 32)
	bd = ba + bc
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(bd))) = dI
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(dL+bc)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	dM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if dM == be {
		goto U
	}
V:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bg
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bh = Fn9486(m, dP, bg<<4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bh
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	bi = 4
	bj = bf << (uint(bi) % 32)
	bk = bh + bj
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(bk))) = eA
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(dS+bj)+12)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(dT+dU<<(uint(bi)%32))+12)) = 1
	goto b
B:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(aY) {
		c = d
		goto c
	}
	if aY != 6 {
		goto W
	}
X:
	dB = Fn9401(m, l0, l2)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dB
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aZ + 12
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aZ | dD&1
	goto b
t:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(aW) {
		c = d
		goto c
	}
	if aW != 6 {
		goto Y
	}
Z:
	dy = Fn9401(m, l0, l2)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dy
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aX + 12
	goto b
r:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(aQ) {
		c = d
		goto c
	}
	if aQ != 6 {
		goto aa
	}
ab:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aR = H + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aR
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aS = Fn9486(m, dt, aR<<4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aS
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	aT = H << 4
	aU = aS + aT
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = dv
	*(*int64)(unsafe.Add(a, uint32(aU))) = ez
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(dw+aT)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aV + 12
	goto b
z:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dk != 6 {
		c = d
		goto c
	}
	dl = Fn9401(m, l0, l2)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dl
	dn = *(*int32)(unsafe.Add(a, uint32(l2)))
	do = Fn11703(m, dn, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn9404(m, l0, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dr == 1 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aP + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aP
	goto b
y:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dd != 6 {
		c = d
		goto c
	}
	de = Fn9401(m, l0, l2)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = de
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	dh = Fn11703(m, dg, 0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn9404(m, l0, dh)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aO + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aO
	goto b
A:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cW == 6 {
		goto ac
	}
	db = Fn9401(m, l0, l2)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = db
	goto b
v:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cK != 6 {
		c = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if cL == 1 {
		goto ad
	}
	ay = Fn11703(m, q, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	cP = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if cP&64 != 0 {
		goto ae
	}
	az = 262
af:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if cQ == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cR - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11795(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
l:
	aC = e
ag:
	cU = Fn9401(m, l0, aC)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cU
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aD + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aD
	goto b
s:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cm != 6 {
		c = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if cn == 92 {
		goto ah
	}
ai:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aj = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aj
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ak = Fn9486(m, cv, aj<<4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ak
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	al = E << 4
	am = ak + al
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(am))) = eq
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(cy+al)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = Fn11703(m, cz, an)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cC == 0 {
		goto aj
	}
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ap
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aq = Fn9486(m, cF, ap<<4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aq
	ar = ao << 4
	as = aq + ar
	if cB&64 != 0 {
		goto al
	}
	at = 262
am:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(as))) = k
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(cH+ar)+12)) = 0
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cI == 1 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = au + 4
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = au | cJ&3
	goto b
u:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ce != 6 {
		c = d
		goto c
	}
	Fn9403(m, l2)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn9401(m, l0, l2)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	cj = Fn11703(m, ci, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn9404(m, l0, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ad + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ad
	goto b
x:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if b6 != 6 {
		c = d
		goto c
	}
	Fn9403(m, l2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn9401(m, l0, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = Fn11703(m, ca, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn9404(m, l0, cb)
	a = m.M
	cd = m.ExcPending
	if cd == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ac
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ac + 4
		goto b
	}
a:
	return 0
ah:
	co = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = co - 1
	j = Fn9485(m, p&-8+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ae = j + 16
	if p != 0 {
		goto an
	}
ao:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ae))) = uint8(af)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if cq == af {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cr - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11795(m, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cu&64 != 0 {
		goto ap
	}
	ai = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ai
	goto ai
an:
	base.MemoryCopy(m, ae, D+17, p)
	goto ao
ap:
	ai = 6
	goto aq
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cE = Fn11766(m, k+16, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cE
	goto ak
al:
	at = 6
	goto am
ad:
	av = q + 16
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aw != 0 {
		goto ar
	}
as:
	aC = l2
	goto ag
ar:
	r = av
at:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cN)
	ax = r + 1
	if uint32(ax) < uint32(av+aw) {
		r = ax
		goto at
	}
	goto as
ae:
	az = 6
	goto af
ac:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = b + 16
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 0
	if aF == F {
		G = F
		goto n
	}
	s = aF
au:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(s+(aE-1)))))
	if 58 != cX {
		goto av
	}
	G = aE + s - 1
n:
	if G != 0 {
		c = d
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch cY - 7 {
	case 0:
		goto aw
	default:
		t = 0
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 9:
		goto aA
	}
j:
	l = t
h:
	if l != 0 {
		c = d
		goto c
	}
	c3 = 59
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(c3)
	Fn9403(m, l2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn9401(m, l0, l2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c5
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c8 = Fn11703(m, c7, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9404(m, l0, c8)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aN + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aN
	goto b
av:
	aG = s - 1
	if aG != 0 {
		s = aG
		goto au
	}
	G = F
	goto n
o:
	l = 0
	goto h
aB:
	bL = 7382928537225225588
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bM = 56
	bN = 65280
	bO = 40
	bP = 16711680
	bQ = 24
	bR = 4278190080
	bS = 8
	bT = f<<(uint(bM)%64) | f&bN<<(uint(bO)%64) | (f&bP<<(uint(bQ)%64) | f&bR<<(uint(bS)%64)) | (int64(uint64(f)>>(uint(bS)%64))&bR | int64(uint64(f)>>(uint(bQ)%64))&bP | (int64(uint64(f)>>(uint(bO)%64))&bN | int64(uint64(f)>>(uint(bM)%64))))
	if bT == bL {
		goto aC
	}
	b3 = bT
	b4 = bL
aD:
	if uint64(b3) < uint64(b4) {
		goto aE
	}
	aK = 1
aF:
	aL = aK
aG:
	if aL != 0 {
		goto aH
	}
	aM = 4
aI:
	t = aM
	goto j
ay:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(b+24))))
	if ex^8387223540435154278|(ey^1735549279) == 0 {
		goto aJ
	}
	aJ = 0
aK:
	l = aJ
	goto h
az:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ew = *(*int64)(unsafe.Add(a, uint32(b+21)))
	if ev^7887331678378423654|(ew^8315740999501313390) != 0 {
		goto aB
	}
	l = 4
	goto h
ax:
	et = *(*int64)(unsafe.Add(a, uint32(b)+16))
	eu = *(*int64)(unsafe.Add(a, uint32(b+19)))
	l = base.B2i32(et^7162263159186809444|(eu^7310597164893758815) == 0)
	goto h
aA:
	er = *(*int64)(unsafe.Add(a, uint32(b)+16))
	es = *(*int64)(unsafe.Add(a, uint32(b+24)))
	if er^7594869303379518823|(es^8318818622741177710) != 0 {
		goto o
	}
	l = 1
	goto h
aw:
	aH = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aI = b + 19
	c0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cZ^1920235621|(c0^1952670066) == 0 {
		t = aH
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if c1^1886220131|(c2^1952670064) == 0 {
		t = aH
		goto j
	}
	goto o
aJ:
	aJ = 4
	goto aK
aC:
	bU = 7450489111559956339
	g = *(*int64)(unsafe.Add(a, uint32(b+21)))
	bV = 56
	bW = 65280
	bX = 40
	bY = 16711680
	bZ = 24
	b0 = 4278190080
	b1 = 8
	b2 = g<<(uint(bV)%64) | g&bW<<(uint(bX)%64) | (g&bY<<(uint(bZ)%64) | g&b0<<(uint(b1)%64)) | (int64(uint64(g)>>(uint(b1)%64))&b0 | int64(uint64(g)>>(uint(bZ)%64))&bY | (int64(uint64(g)>>(uint(bX)%64))&bW | int64(uint64(g)>>(uint(bV)%64))))
	if b2 == bU {
		aL = 0
		goto aG
	}
	b3 = b2
	b4 = bU
	goto aD
aE:
	aK = -1
	goto aF
aH:
	aM = 0
	goto aI
aa:
	Fn11638(m, l2)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto ab
Y:
	Fn11638(m, l2)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto Z
W:
	Fn11638(m, l2)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto X
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bl = R + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bl
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bm = Fn9486(m, dV, bl<<4)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bm
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	bn = R << 4
	bo = bm + bn
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = dX
	*(*int64)(unsafe.Add(a, uint32(bo))) = eB
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(dY+bn)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto b
M:
	if I != 45 {
		goto g
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if uint32((dF-58)&255) < 246 {
		goto g
	}
	goto N
O:
	a3 = 2
	goto P
Q:
	a4 = K ^ -1 + v
	a5 = N
	O = a1 + 1
aL:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	a6 = (dG - 48) & 255
	if 9 < uint32(a6) {
		h = n
		goto e
	}
	P = a5*10 + a6
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	a7 = 1
	a8 = a4 - a7
	if a8 != 0 {
		a4 = a8
		a5 = P
		O = O + a7
		goto aL
	}
	w = P
	goto R
S:
	if w-1 < 0 {
		h = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0 - w
	goto T
U:
	dN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dO = Fn11766(m, x+16, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dO
	goto V
E:
	if S != 45 {
		goto f
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if uint32((d0-58)&255) < 246 {
		goto f
	}
	goto F
G:
	bs = 2
	goto H
I:
	bt = U ^ -1 + z
	bu = W
	X = bq + 1
aM:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bv = (d1 - 48) & 255
	if 9 < uint32(bv) {
		i = o
		goto d
	}
	Y = bu*10 + bv
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	bw = 1
	bx = bt - bw
	if bx != 0 {
		bt = bx
		bu = Y
		X = X + bw
		goto aM
	}
	A = Y
	goto J
K:
	if A-1 < 0 {
		i = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0 - A
	goto L
C:
	Fn11638(m, l2)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	bF = ed
	goto D
}
func Fn10571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bi, bj, bk, u, bl, bm, j, bn, n, aC, bo, e, aD, bp, bq, b int32
	var br, v, aE, h, w, aF, aG, ab, bs, aH, bt, aI, bu, bv, aJ, bw int32
	var K, aK, bx, aL, by, x, i, bz, bA, ac, ad, bB, aM, bC, ae, af int32
	var bD, aN, y, bE, L, bF, bG, f, ag, aO, aP, aQ, bH, bI, bJ, bK int32
	var aR, bL, bM, aS, bN, bO, o, p, bP, bQ, bR, k, bS, bT, aT, bU int32
	var bV, ah, bW, bX, bY, bZ, b0, b1, z, A, b2, aU, aV, b3, aW, b4 int32
	var b5, aX, N, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ai, ck, cl, cm, cn, co, cp, cq, aj, aY, cr, cs, ct, cu, cv int32
	var cw, cx, c, q, cy, cz, r, cA, cB, ak, cC, cD, cE, cF, aZ, cG int32
	var B, C, cH, cI, O, al, cJ, a0, cK, cL, a1, cM, cN, cO, P, cP int32
	var cQ, Q, am, cR, a2, cS, cT, a3, cU, an, ao, ap, cV, cW, aq, cX int32
	var cY, cZ, c0, a4, c1, a5, c2, c3, c4, l, s, R, S, c5, c6, D int32
	var T, ar, a6, c7, c8, a7, c9, a8, da, db, dc, dd, de, a9, df, g int32
	var as, E, ba, dg, dh, bb, di, bc, dj, dk, dl, dm, dn, F, G, do int32
	var dp, dq, U, V, W, X, d, at, dr, ds, t, dt, du, au, dv, dw int32
	var dx, dy, bd, dz, H, I, dA, dB, Y, av, dC, be, dD, dE, bf, dF int32
	var dG, dH, Z, dI, dJ, aa, aw, dK, bg, dL, dM, dN, bh, dO, ax, ay int32
	var az, dP, dQ, aA, dR, aB, J, dS int32
	var dT int64
	_, _, _, _ = bY, cZ, c7, dg
	bi = m.G0
	m.G0 = bi - 32
	bj = m.G0
	if bj < 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bl != 7 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(u)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if c5&4 != 0 {
		goto v
	}
	if uint32(s) < uint32(S) {
		goto w
	}
x:
	dg = 25491588
	dh = *(*int32)(unsafe.Add(a, _consts[76]))
	bb = dh - 1
	*(*int32)(unsafe.Add(a, _consts[76])) = bb
	di = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bb == 0 {
		goto y
	}
z:
	bc = l1 + di
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if dj != 1 {
		aB = bc
		goto k
	}
	dk = Fn10119(m, l0, bc)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	J = dk
f:
	dS = m.G0
	m.G0 = dS + 32
	return J
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bm = m.G0
	j = bm - 16
	m.G0 = j
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = bn + l0
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if bo == 23163904 {
		goto A
	}
	e = 0
B:
	if e == 0 {
		goto C
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aX = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aX
	N = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if aX == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m.T0[b6].(func(*base.Module, int32))(m, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b8 != 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cd = m.T0[cc].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != -1 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	if cf == 0 {
		goto g
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cg&6 != 0 {
		goto E
	}
F:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = ci
c:
	m.G0 = j + 16
	J = l
	goto f
g:
	cZ = 25491588
	c0 = *(*int32)(unsafe.Add(a, _consts[76]))
	a4 = c0 - 1
	*(*int32)(unsafe.Add(a, _consts[76])) = a4
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a4 == 0 {
		goto G
	}
H:
	a5 = l1 + c1
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if c2 != 1 {
		l = a5
		goto c
	}
	c3 = Fn10119(m, l0, a5)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	l = c3
	goto c
d:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cy == 8 {
		goto I
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cT == 10 {
		goto J
	}
	an = c
	ao = q
K:
	ap = *(*int32)(unsafe.Add(a, uint32(an)))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = l0 + cW
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if ao&65280 == 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX + 1
b:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = cY + 28
	goto c
A:
	e = aC
	goto B
C:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+56))
	b = m.T0[bq].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[78]))
	h = aE + v*12
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if b != w {
		goto L
	}
M:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = bE
N:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bF) <= uint32(L) {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bG + L*24
	ag = L
O:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	switch aO {
	case 0:
		goto h
	default:
	case 12:
		goto P
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	bL = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	if bM == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if aS == 0 {
		goto n
	}
	bN = Fn11545(m, aR, aS, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto h
	}
n:
	o = f
	p = aO
Q:
	bP = *(*int32)(unsafe.Add(a, _consts[78]))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(bP+bQ*12)+4)) = ag + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bR == 0 {
		c = o
		q = p
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if k == 0 {
		goto R
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bU != 0 {
		goto S
	}
	bY = Fn9852(m, k, j+12, j+8, j+4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = Fn9485(m, z&-8+24)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	aU = A + 16
	if z != 0 {
		goto T
	}
U:
	aV = l0 + b0
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(aV))) = A
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+z))) = uint8(b3)
	c = o
	q = p
	goto d
a:
	return 0
L:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if v != aF {
		goto V
	}
	K = w
W:
	if 4294967293 < uint32(K-1) {
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+10)))
	if aK == 255 {
		goto o
	}
	bx = aK - 1
	*(*uint8)(unsafe.Add(a, uint32(K)+10)) = uint8(bx)
o:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aL != 255 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bz&4 != 0 {
		goto Z
	}
	if uint32(x) <= uint32(i) {
		y = i
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = i
	af = bC + i*24 + 8
aa:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bD != 0 {
		y = ae
		goto i
	}
	aN = ae + 1
	if x != aN {
		ae = aN
		af = af + 24
		goto aa
	}
ab:
	y = x
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	goto M
V:
	aG = aF
ac:
	ab = aE + aG*12
	bs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b == bs {
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aJ != v {
		aG = aJ
		goto ac
	}
	Fn11276(m, v)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	K = bw
	goto W
ad:
	if 4294967293 < uint32(w-1) {
		goto p
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+10)))
	if aH == 255 {
		goto p
	}
	bt = aH - 1
	*(*uint8)(unsafe.Add(a, uint32(w)+10)) = uint8(bt)
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aI != 255 {
		goto ae
	}
af:
	dT = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dT
	Fn11276(m, v)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = bv
	goto N
ae:
	bu = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bu)
	goto af
X:
	by = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(by)
	goto Y
Z:
	if uint32(x) <= uint32(i) {
		y = i
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = i
	ad = bA + i<<4 + 8
ag:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bB != 0 {
		y = ac
		goto i
	}
	aM = ac + 1
	if x != aM {
		ac = aM
		ad = ad + 16
		goto ag
	}
	goto ab
h:
	aW = ag + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aW) < uint32(b4) {
		f = f + 24
		ag = aW
		goto O
	}
	goto g
P:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bJ = Fn11545(m, bH, bI, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		o = aP
		p = aQ
		goto Q
	}
	goto h
R:
	bS = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = l0 + bT
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = bS
	c = o
	q = p
	goto d
S:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + bV
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bW&64 == 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = bX + 1
		*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 262
		c = o
		q = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 6
	c = o
	q = p
	goto d
T:
	base.MemoryCopy(m, aU, b1, z)
	goto U
m:
	cj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ai = m.T0[cj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	if cl != 0 {
		goto ah
	}
	if ai == 0 {
		goto g
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cp == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = l0 + cq
	aY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aY != 0 {
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
q:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	c = ai
	q = cx
	goto d
D:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if b9&6 != 0 {
		goto aj
	}
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = cb
	goto c
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ca)+8)) = 0
	goto ak
E:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ch)+8)) = 0
	goto F
ah:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cm&6 != 0 {
		goto al
	}
am:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = co
	goto c
al:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cn)+8)) = 0
	goto am
ai:
	m.T0[aY].(func(*base.Module, int32, int32))(m, e, aj)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	if cs == 0 {
		goto q
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ct&6 != 0 {
		goto an
	}
ao:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = cv
	goto c
an:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cu)+8)) = 0
	goto ao
I:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + cz
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if cA == 0 {
		P = r
		goto r
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cB == 10 {
		goto ap
	}
	B = r
aq:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cH == 10 {
		goto ar
	}
	O = c
as:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	if a0&65280 != 0 {
		goto at
	}
au:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	a1 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 == 0 {
		goto av
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cN&-1008 != 0 {
		goto b
	}
	Fn11207(m, C)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
r:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cP == 10 {
		goto aw
	}
	Q = c
ax:
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(P))) = am
	if a2&65280 == 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = cS + 1
	goto b
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if cC != 0 {
		goto ay
	}
	aZ = ak + 8
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+17)))
	if cG == 0 {
		P = aZ
		goto r
	}
	B = aZ
	goto aq
ay:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	Fn10100(m, r, c, 8, int32(uint32(cE)>>31))
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
ar:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	O = cI + 8
	goto as
at:
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cK + 1
	goto au
av:
	Fn11795(m, C)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
aw:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = cQ + 8
	goto ax
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	an = a3 + 8
	ao = cU
	goto K
G:
	*(*int32)(unsafe.Add(a, _consts[76])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto H
k:
	J = aB
	goto f
l:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if dr == 8 {
		goto az
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dN == 10 {
		goto aA
	}
	ax = d
	ay = at
aB:
	az = *(*int32)(unsafe.Add(a, uint32(ax)))
	dP = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = l0 + dQ
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	if ay&65280 != 0 {
		goto aC
	}
aD:
	aB = l1 + 28
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = X
	d = U
	at = W
	goto l
v:
	if uint32(s) < uint32(S) {
		goto aE
	}
aF:
	c7 = 25491588
	c8 = *(*int32)(unsafe.Add(a, _consts[76]))
	a7 = c8 - 1
	*(*int32)(unsafe.Add(a, _consts[76])) = a7
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a7 == 0 {
		goto aG
	}
aH:
	a8 = l1 + c9
	da = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if da != 1 {
		aB = a8
		goto k
	}
	db = Fn10119(m, l0, a8)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	J = db
	goto f
aI:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = T + 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if dd == 0 {
		d = D
		at = ar
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = l0 + de
	*(*int32)(unsafe.Add(a, uint32(a9))) = T
	U = D
	V = a9
	W = ar
	X = 4
	goto j
aE:
	c6 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	D = c6 + s<<4
	T = s
aJ:
	ar = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ar != 0 {
		goto aI
	}
	a6 = T + 1
	if S != a6 {
		D = D + 16
		T = a6
		goto aJ
	}
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[76])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aH
aK:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = as + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if dm == 0 {
		d = g
		at = E
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + dn
	G = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if G == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if dp&64 != 0 {
		U = g
		V = F
		W = E
		X = 6
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dq + 1
	U = g
	V = F
	W = E
	X = 262
	goto j
w:
	df = *(*int32)(unsafe.Add(a, uint32(R)+16))
	g = df + s*24
	as = s
aM:
	E = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if E != 0 {
		goto aK
	}
	ba = as + 1
	if S != ba {
		g = g + 24
		as = ba
		goto aM
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[76])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
aL:
	do = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	U = g
	V = F
	W = E
	X = 4
	goto j
az:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = l0 + ds
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if dt == 0 {
		Z = t
		goto s
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if du == 10 {
		goto aN
	}
	H = t
aO:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dA == 10 {
		goto aP
	}
	Y = d
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	be = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	if be&65280 != 0 {
		goto aR
	}
aS:
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	bf = dE - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf == 0 {
		goto aT
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dG&-1008 != 0 {
		goto e
	}
	Fn11207(m, I)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
e:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = dM + 28
	goto f
s:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dI == 10 {
		goto aU
	}
	aa = d
aV:
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw
	if bg&65280 == 0 {
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dL + 1
	goto e
aN:
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if dv != 0 {
		goto aW
	}
	bd = au + 8
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(au)+17)))
	if dz == 0 {
		Z = bd
		goto s
	}
	H = bd
	goto aO
aW:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Fn10100(m, t, d, 8, int32(uint32(dx)>>31))
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto e
aP:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = dB + 8
	goto aQ
aR:
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = dD + 1
	goto aS
aT:
	Fn11795(m, I)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto e
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = dJ + 8
	goto aV
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	dO = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	ax = bh + 8
	ay = dO
	goto aB
aC:
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dR + 1
	goto aD
}
func Fn12381(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bQ, b, A, bR, bS, bT, v, bU, bV, bW, bX, B, bY, w, bZ, b0 int32
	var b1, aD, d, b2, b3, b4, b5, b6, C, b7, X, b8, b9, ca, cb, cc int32
	var cd, r, Y, ce, aE, aF, aG, aH, cf, cg, ch, ci, aI, cj, ck, aJ int32
	var Z, cl, D, aa, aK, cm, x, cn, aL, ab, aM, co, E, aN, aO, ac int32
	var aP, ad, aQ, cp, cq, cr, f, cs, ct, aR, cu, cv, cw, ae, aS, cx int32
	var af, cy, aT, cz, cA, cB, ag, aU, cC, ah, aV, aW, cD, aX, cE, cF int32
	var cG, cH, cI, cJ, cK, l, aY, F, ai, aj, ak, aZ, cL, a0, y, a1 int32
	var cM, a2, a3, cN, cO, cP, a4, cQ, al, g, cR, G, a5, am, an, a6 int32
	var cS, a7, H, cT, ao, a8, ap, aq, a9, cU, ba, I, cV, cW, bb, cX int32
	var cY, cZ, ar, bc, c0, J, bd, c1, c2, n, c3, be, K, as, at, au int32
	var bf, c4, bg, z, bh, c5, c6, c7, c8, c9, da, bi, L, db, bj, bk int32
	var dc, N, c, bl, bm, O, s, bn, dd, de, df, dg, dh, di, dj, bo int32
	var bp, dk, dl, dm, dn, do, dp, dq, dr, ds, av, aw, P, dt, du, ax int32
	var dv, dw, dx, Q, R, bq, dy, dz, dA, br, bs, bt, S, t, bu, dB int32
	var dC, dD, dE, dF, dG, bv, bw, dH, dI, bx, dJ, by, dK, bz, dL, dM int32
	var dN, dO, dP, bA, dQ, dR, bB, i, dS, dT, dU, dV, dW, dX, dY, bC int32
	var dZ, u, ay, d0, bD, bE, bF, bG, d1, d2, d3, d4, bH, e, T, bI int32
	var d5, bJ, o, d6, d7, bK, p, d8, bL, d9, ea, bM, eb, ec, U, ed int32
	var az, j, k, ee, q, aA, ef, eg, aB, bN, eh, V, ei, ej, W, ek int32
	var aC, el, em, en, eo, bO, ep, eq, er, es, et, eu, ev, ew, ex, bP int32
	var h int32
	_ = eu
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	if l0 == 0 {
		h = b
		goto b
	}
	if l1 == 0 {
		h = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		h = b
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bR == 0 {
		goto Q
	}
	bB = 0
	i = Fn12429(m, A, bB, l1, bB)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if i == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch dU - 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bC != 0 {
		u = bC
		goto q
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = dZ
q:
	ay = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ay == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = i
V:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if d0 == 3 {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bD == 0 {
		goto B
	}
	bE = 65535
	bF = *(*int32)(unsafe.Add(a, uint32(bD)+28))
	if uint32(bE) <= uint32(bF) {
		goto W
	}
	bG = bF
X:
	*(*uint16)(unsafe.Add(a, uint32(i)+56)) = uint16(bG)
B:
	d1 = Fn12247(m, l0, i)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 < 0 {
		goto Y
	}
	if l2 == 0 {
		h = b
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bH == 0 {
		h = b
		goto b
	}
	e = bH
	T = l2 + 4
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bJ = 0
	o = Fn12425(m, d5, bJ, e, bJ)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if o == 0 {
		goto aa
	}
	bK = 0
	if bI != 0 {
		aB = bK
		bN = bI
		goto C
	}
	p = 0
	if e == p {
		q = p
		goto d
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch d8 | 32 - 99 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		q = p
	case 6:
		j = 8630554
		k = e
		goto c
	case 10:
		goto ad
	case 11:
		goto ae
	case 15:
		goto af
	case 16:
		goto ag
	}
d:
	if q == 0 {
		goto ah
	}
	aA = Fn12622(m, e)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if aA != 0 {
		aB = aA
		bN = aA
		goto C
	}
	Fn12324(m, l0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
r:
	bP = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if bP != 0 {
		e = bP
		T = T + 8
		goto Z
	}
	h = b
b:
	m.G0 = h + 112
	return
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bS == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if bT != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if v != 0 {
		goto ai
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	B = 0
	Fn12326(m, l0, 4, 94, 2, B, B, B, B, 9290044, b+32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
f:
	w = Fn12400(m, l1, b+44)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if w == 0 {
		goto ak
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = 0
	d = Fn12429(m, b1, aD, w, aD)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if d == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if C == 0 {
		goto am
	}
	X = C
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch b8 - 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	if C != 0 {
		r = C
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = cd
s:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if Y == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = d
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ce == 3 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aE == 0 {
		goto D
	}
	aF = 65535
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if uint32(aF) <= uint32(aG) {
		goto as
	}
	aH = aG
at:
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(aH)
D:
	cf = Fn12247(m, l0, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf < 0 {
		goto au
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	if Z == 0 {
		goto av
	}
aw:
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = 0
	if Z == aa {
		x = aa
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if aK == 0 {
		x = aa
		goto E
	}
	cm = Fn12232(m, aK, w, D)
	a = m.M
	x = cm
E:
	if x == 0 {
		goto ax
	}
	aN = x
ay:
	aO = l2 + 8
	ac = aN
	aP = base.B2i32(x != 0)
az:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	if cp == 1 {
		goto aA
	}
	al = ad
aB:
	if al != 0 {
		goto aC
	}
aD:
	if aP == 0 {
		c = b
		goto j
	}
	L = 0
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(db)+48))
	if bj == L {
		N = L
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+40))
	if bk == 0 {
		N = L
		goto F
	}
	dc = Fn12232(m, bk, w, D)
	a = m.M
	N = dc
F:
	if N != 0 {
		ac = N
		aP = L
		goto az
	}
	c = b
j:
	if l2 == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bl == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bm == 0 {
		goto k
	}
	O = l2 + 8
	s = bl
	bn = bm
aE:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if dd != 120 {
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if de != 109 {
		goto h
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if df != 108 {
		goto h
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if dg != 110 {
		goto h
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dh != 115 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn12382(m, l0, s, bn, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
h:
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if bo == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if bp != 0 {
		O = O + 8
		s = bo
		bn = bp
		goto aE
	}
k:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dl = Fn12453(m, d, dk, c+48)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl < 0 {
		goto aF
	}
aG:
	do = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if do != 0 {
		goto t
	}
	if X == 0 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dq = Fn12453(m, X, dp, c+48)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if 0 <= dq {
		goto t
	}
	Fn12324(m, l0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aw == 0 {
		Q = av
		goto G
	}
	if av != 0 {
		Q = av
		goto G
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	Fn12326(m, l0, 3, 201, 1, aw, P, P, P, 9323861, c)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ax = Fn12404(m, d, 0, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax
	if ax != 0 {
		R = ax
		goto aH
	}
	Fn12324(m, l0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = dx
G:
	if Q == 0 {
		goto i
	}
	R = Q
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bq == 0 {
		goto i
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dy == 0 {
		goto aI
	}
aJ:
	if d == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = 1
	if uint32(br) < uint32(dA-br) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
i:
	if l2 == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bt == 0 {
		goto l
	}
	S = l2 + 8
	t = bs
	bu = bt
aK:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dB != 120 {
		goto m
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dC != 109 {
		goto m
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if dD != 108 {
		goto m
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if dE != 110 {
		goto m
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dF == 115 {
		goto aL
	}
m:
	Fn12382(m, l0, t, bu, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if bv == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if bw != 0 {
		S = S + 8
		t = bv
		bu = bw
		goto aK
	}
l:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if dH == 0 {
		goto H
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if dI&1 != 0 {
		goto H
	}
	bx = l0 + 108
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	by = Fn12581(m, bx, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if 0 < by {
		goto I
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bz
	if bz <= by {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
I:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dM = Fn12577(m, bx, dL)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dM & dO
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dP | 1
H:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bA == 0 {
		h = c
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[79]))
	m.T0[dQ].(func(*base.Module, int32))(m, bA)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	h = c
	goto b
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if bU != 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if bV != 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if bW != 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if bX != 0 {
		goto f
	}
	goto aj
a:
	return
ak:
	Fn12324(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	h = b
	goto b
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b4 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.T0[b4].(func(*base.Module, int32))(m, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn12324(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	h = b
	goto b
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = b7
	goto an
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+48))
	r = cc
	goto s
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	r = ca
	goto s
aq:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	goto ar
as:
	aH = aF
	goto at
au:
	Fn12449(m, d)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn12410(m, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI == 0 {
		h = b
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, _consts[79]))
	m.T0[cj].(func(*base.Module, int32))(m, aI)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	h = b
	goto b
av:
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	if cl == 0 {
		c = b
		goto j
	}
	goto aw
ax:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(cn)+48))
	ab = 0
	if aL == ab {
		E = ab
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	if aM == 0 {
		E = ab
		goto J
	}
	co = Fn12232(m, aM, w, D)
	a = m.M
	E = co
J:
	if E == 0 {
		c = b
		goto j
	}
	aN = E
	goto ay
aA:
	cq = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	if cq == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cr == 0 {
		goto n
	}
	if ad == 0 {
		goto n
	}
	f = ad
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if cs == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ct)+48))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ae = 0
	if aR == ae {
		af = ae
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	if aS == 0 {
		af = ae
		goto K
	}
	cx = Fn12231(m, aS, cv, cw, cu)
	a = m.M
	af = cx
K:
	if af != f {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(cy)+44))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ag = 0
	if aT == ag {
		ah = ag
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	if aU == 0 {
		ah = ag
		goto L
	}
	cC = Fn12231(m, aU, cA, cB, cz)
	a = m.M
	ah = cC
L:
	if ah != 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if aV != 0 {
		goto aN
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cJ = Fn12622(m, cI)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	l = cJ
aO:
	if l == 0 {
		goto v
	}
	if l2 == 0 {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aY == 0 {
		goto M
	}
	F = aY
	ai = aO
aP:
	if F == l {
		goto aQ
	}
	if F == 0 {
		goto aR
	}
	if l == 0 {
		goto aS
	}
	aj = F
	ak = l
aT:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aZ != cL {
		goto aU
	}
	a0 = 1
	if aZ != 0 {
		aj = aj + a0
		ak = ak + a0
		goto aT
	}
	y = 1
o:
	if y != 0 {
		goto aV
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a1 != 0 {
		F = a1
		ai = ai + 8
		goto aP
	}
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	a3 = 0
	Fn12326(m, l0, 4, 538, 2, l, a2, a3, a3, 9304773, b+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
aV:
	cO = *(*int32)(unsafe.Add(a, _consts[79]))
	m.T0[cO].(func(*base.Module, int32))(m, l)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if a4 != 0 {
		f = a4
		goto aM
	}
n:
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	al = cQ
	goto aB
v:
	Fn12324(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto n
aN:
	aW = Fn12622(m, aV)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if aW == 0 {
		goto v
	}
	aX = Fn12636(m, aW, 9158226)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aX == 0 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cG = Fn12636(m, aX, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	l = cG
	goto aO
aQ:
	y = 1
	goto o
aR:
	y = 0
	goto o
aS:
	y = 0
	goto o
aU:
	y = 0
	goto o
aC:
	g = al
aW:
	cR = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if cR == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if G != 0 {
		goto aX
	}
aY:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = 8527451
	if ao == a8 {
		goto aZ
	}
	if ao == 0 {
		goto a0
	}
	ap = ao
	aq = a8
a1:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a9 != cU {
		goto a2
	}
	ba = 1
	if a9 != 0 {
		ap = ap + ba
		aq = aq + ba
		goto a1
	}
	I = 1
w:
	if I != 0 {
		goto N
	}
a3:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cV&4 == 0 {
		goto g
	}
N:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(cW)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+60))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ar = 0
	if bb == ar {
		J = ar
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	if bc == 0 {
		J = ar
		goto O
	}
	c0 = Fn12231(m, bc, cY, cZ, cX)
	a = m.M
	J = c0
O:
	if J != 0 {
		goto a4
	}
	bd = 0
a5:
	if bd != 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	n = Fn12397(m, c1, c2, b+48, 50)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if n != 0 {
		goto a6
	}
	Fn12324(m, l0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c = b
	goto j
g:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bi != 0 {
		g = bi
		goto aW
	}
	goto aD
aX:
	a5 = 8527451
	if G == a5 {
		goto a7
	}
	if G == 0 {
		goto a8
	}
	am = G
	an = a5
a9:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a6 != cS {
		goto ba
	}
	a7 = 1
	if a6 != 0 {
		am = am + a7
		an = an + a7
		goto a9
	}
	H = 1
x:
	if H != 0 {
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if cT != 0 {
		goto a3
	}
	goto aY
a7:
	H = 1
	goto x
a8:
	H = 0
	goto x
ba:
	H = 0
	goto x
aZ:
	I = 1
	goto w
a0:
	I = 0
	goto w
a2:
	I = 0
	goto w
a4:
	bd = base.B2i32(g != J)
	goto a5
P:
	if n == b+48 {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n == c8 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.T0[c9].(func(*base.Module, int32))(m, n)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto g
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	Fn12382(m, l0, n, c6, D)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto P
a6:
	if l2 == 0 {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if be == 0 {
		goto y
	}
	K = be
	as = aO
bb:
	if K == n {
		goto bc
	}
	if K == 0 {
		goto bd
	}
	if n == 0 {
		goto be
	}
	at = K
	au = n
bf:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bf != c4 {
		goto bg
	}
	bg = 1
	if bf != 0 {
		at = at + bg
		au = au + bg
		goto bf
	}
	z = 1
p:
	if z != 0 {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(as)))
	if bh != 0 {
		K = bh
		as = as + 8
		goto bb
	}
	goto y
bc:
	z = 1
	goto p
bd:
	z = 0
	goto p
be:
	z = 0
	goto p
bg:
	z = 0
	goto p
aF:
	Fn12324(m, l0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aG
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if dz == 0 {
		goto i
	}
	goto aJ
R:
	Fn12324(m, l0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	h = b
	goto b
T:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	u = dY
	goto q
S:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+44))
	u = dW
	goto q
U:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	goto V
W:
	bG = bE
	goto X
Y:
	Fn12449(m, i)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn12410(m, i)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	h = b
	goto b
aa:
	Fn12324(m, l0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto r
z:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if ek&8 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aC == 0 {
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if el != 3 {
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if em != 0 {
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bO = Fn12554(m, en, eo, o)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if bO < 0 {
		goto bh
	}
	if bO == 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	es = *(*int32)(unsafe.Add(a, uint32(o)+12))
	et = *(*int32)(unsafe.Add(a, uint32(es)+40))
	eu = Fn12552(m, l0+108, er, et, o)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
e:
	if W == 0 {
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, _consts[79]))
	m.T0[ew].(func(*base.Module, int32))(m, W)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto r
C:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = Fn12419(m, eh, bN)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	if V == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = V
	W = aB
	goto z
c:
	ee = Fn12628(m, k+1, j)
	a = m.M
	q = base.B2i32(ee == 0)
	goto d
A:
	j = az
	k = e
	goto c
ag:
	az = 8907443
	goto A
af:
	az = 8401880
	goto A
ae:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ec&223 != 79 {
		q = p
		goto d
	}
	U = e + 2
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch ed | 32 - 104 {
	case 0:
		j = 8770851
		k = U
		goto c
	default:
		q = p
		goto d
	case 10:
		goto bj
	case 11:
		goto bk
	case 15:
		goto bl
	}
ad:
	az = 8829085
	goto A
ac:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch ea | 32 - 101 {
	case 0:
		goto bm
	default:
		q = p
		goto d
	case 4:
		j = 8928131
		k = e + 1
		goto c
	}
ab:
	bL = e + 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch d9 | 32 - 104 {
	case 0:
		j = 8929413
		k = bL
		goto c
	default:
		q = p
		goto d
	case 7:
	}
	j = 8493571
	k = bL
	goto c
bm:
	bM = e + 2
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch eb | 32 - 99 {
	case 0:
		j = 8806962
		k = bM
		goto c
	default:
		q = p
		goto d
	case 3:
	}
	j = 8619087
	k = bM
	goto c
bl:
	j = 8630371
	k = U
	goto c
bk:
	j = 8867781
	k = U
	goto c
bj:
	j = 8772241
	k = U
	goto c
ah:
	W = bK
	goto z
bi:
	Fn12324(m, l0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	W = aB
	goto z
bh:
	Fn12324(m, l0)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aL, h, aM, aN, aO, aP, aQ, aR, aS, P, aT, A, aU, aV, aW int32
	var Q, aX, aY, aZ, a0, a1, a2, R, a3, a4, a5, a6, S, a7, a8, a9 int32
	var ba, bb, T, U, bc, bd, be, B, bf, V, bg, bh, bi, C, bj, bk int32
	var bl, W, bm, bn, bo, bp, q, X, D, bq, br, bs, u, E, bt, bu int32
	var bv, Y, bw, bx, F, by, Z, p, bz, aa, bA, bB, bC, bD, G, bE int32
	var ab, ac, bF, H, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, ad, bW, ae, bX, i, bY, bZ, b0, af, ag, b1, v int32
	var I, b2, r, ah, b3, b4, ai, aj, b5, s, b6, w, ak, J, al, b7 int32
	var K, am, b8, x, an, b9, ao, y, j, ap, d, ca, cb, cc, cd, ce int32
	var aq, cf, cg, ch, ci, cj, k, ck, ar, as, cl, cm, cn, co, cp, g int32
	var cq, at, e, cr, cs, ct, cu, cv, au, cw, cx, cy, cz, cA, l, av int32
	var cB, cC, aw, cD, cE, ax, ay, cF, L, n, az, f, cG, cH, cI, cJ int32
	var cK, aA, cL, cM, cN, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, z, c9, da, aB, aC int32
	var aD, db, t, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aE int32
	var do, aF, dp, aG, dq, aH, dr, ds, N, aI, dt, du, O, aJ, dv, aK int32
	var dw, dx, dy, b int32
	_ = bC
	c = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	if l0 != 0 {
		goto o
	}
p:
	b = c
a:
	m.G0 = h + 16
	return b
q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	switch l1 - 3 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		b = c
		goto a
	case 3:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 13:
		goto y
	case 52:
		goto z
	case 54:
		goto A
	case 62:
		goto B
	case 63:
		goto C
	case 64:
		goto D
	case 65:
		goto E
	case 66:
		goto F
	case 67:
		goto G
	case 68:
		goto H
	case 85:
		goto I
	case 86:
		goto J
	case 87:
		goto K
	case 88:
		goto L
	case 89:
		goto M
	case 90:
		goto N
	case 94:
		goto O
	case 95:
		goto P
	case 98:
		goto Q
	case 99:
		goto R
	case 100:
		goto S
	case 101:
		goto T
	case 102:
		goto U
	case 103:
		goto V
	case 104:
		goto W
	case 105:
		goto X
	case 106:
		goto Y
	case 108:
		goto Z
	case 112:
		goto aa
	case 113:
		goto ab
	case 114:
		goto ac
	case 115:
		goto ad
	case 124:
		goto ae
	case 129:
		goto af
	case 130:
		goto ag
	case 131:
		goto ah
	case 132:
		goto ai
	case 134:
		goto aj
	case 135:
		goto ak
	case 137:
		goto al
	case 138:
		goto am
	case 139:
		goto an
	case 140:
		goto ao
	}
o:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto q
	}
	goto p
c:
	b = 1
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+948)) = l3
	goto c
ai:
	if l3 != 0 {
		goto ap
	}
aq:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+2164))
	b = dy
	goto a
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	if aK == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aK
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+2148))
	b = dw
	goto a
ag:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if du == 0 {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if O == 0 {
		b = c
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = aJ + 1
	if base.B2i32(0 < aJ) == 0 {
		b = c
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dv
	goto c
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if ds == 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	if N == 0 {
		b = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aI + 1
	if base.B2i32(0 < aI) == 0 {
		b = c
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dt
	goto c
af:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if aH == 0 {
		b = c
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dr
	goto c
al:
	if l3 == 0 {
		b = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if aG == 0 {
		b = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dq
	goto c
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if aF == 0 {
		b = c
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dp
	goto c
am:
	if l3 == 0 {
		b = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if aE == 0 {
		b = c
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = do
	goto c
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+60)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dn
	b = 1
	goto a
aj:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+64)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dl
	b = 1
	goto a
W:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	di = Fn13420(m, dh, l3, 1, l2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	b = di
	goto a
V:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	df = Fn13420(m, de, l3, 0, l2)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	b = df
	goto a
U:
	dc = Fn13419(m, l0, 0, l2)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	b = dc
	goto a
T:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c8 == 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	Fn15841(m, c9, 8987442, 5049)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = 0
	aB = 1
	if l3 == 0 {
		t = aB
		goto g
	}
	if l2 == 0 {
		t = aB
		goto g
	}
	aC = 0
	if 255 < uint32(l2) {
		t = aC
		goto g
	}
	aD = Fn15855(m, l3, l2, 8987442, 5056)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = aD
	if aD == 0 {
		t = aC
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = l2
	t = 1
g:
	b = t
	goto a
S:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c4 != 0 {
		b = c
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if c5 == 0 {
		b = c
		goto a
	}
	if l3 != 0 {
		goto ar
	}
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	b = c7
	goto a
R:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	c2 = Fn13661(m, c0, c1, l3, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	b = c2
	goto a
Q:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cY = Fn13664(m, cX, l3, l2, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto b
	}
	b = cY
	goto a
P:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cV = Fn13661(m, cT, cU, l3, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	b = cV
	goto a
O:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cR = Fn13664(m, cQ, l3, l2, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	b = cR
	goto a
ah:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(av)+116))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+40)))
	if cC&8 != 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw < 772 {
		goto h
	}
	if aw == 65536 {
		goto h
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+929)))
	if cD == 0 {
		goto h
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	L = cE
j:
	n = L & 65535
	az = 0
	if n == az {
		goto at
	}
	f = az
au:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))))
	if n != cG {
		goto av
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	o = cL
d:
	b = o
	goto a
N:
	g = Fn13631(m, l0, l2, 2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if l2 == -1 {
		b = g
		goto a
	}
	at = 0
	if g == at {
		goto aw
	}
	e = at
ax:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))))
	if g != cr {
		goto ay
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	l = cw
e:
	b = l
	goto a
M:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	co = Fn13633(m, cn, l0+2160, l0+2156, l0+2176, l0+2172, l0+2184, l0+2180, l3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	b = co
	goto a
L:
	cl = Fn13632(m, l0+2160, l0+2156, l0+2176, l0+2172, l0+2184, l0+2180, l3, l2)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	b = cl
	goto a
K:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if b5 == 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2164))
	if l3 == 0 {
		b = s
		goto a
	}
	if s == 0 {
		b = s
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	w = b6
	ak = s
	J = l3
az:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	K = 0
	am = *(*int32)(unsafe.Add(a, uint32(al)+980))
	if am == K {
		y = K
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(al)+976))
	x = b8
	an = am
aA:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(x+16))))
	if b7 != b9 {
		goto aB
	}
	y = x
k:
	if y != 0 {
		goto aC
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	ar = ck | 16777216
aD:
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	as = ak - 1
	if as != 0 {
		w = w + 2
		ak = as
		J = J + 4
		goto az
	}
	b = s
	goto a
ac:
	if l2 == 3 {
		goto aE
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if i == 0 {
		goto i
	}
	switch l2 - 1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
i:
	aj = 0
aH:
	b = aj
	goto a
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bT = Fn13405(m, bS, l3)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	b = bT
	goto a
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bR
	goto c
J:
	if l2 != 0 {
		goto aI
	}
	bN = Fn13403(m, l0, 0, l3)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	b = bN
	goto a
I:
	if l2 != 0 {
		goto aJ
	}
	bJ = Fn13401(m, l0, 0, l3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	b = bJ
	goto a
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	if ac != 0 {
		goto aK
	}
aL:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if H != 0 {
		goto aM
	}
aN:
	Fn16460(m, H, 9022)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = l3
	goto c
an:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	if G == 0 {
		goto aO
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = bE
aP:
	b = ab
	goto a
H:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	Fn15841(m, bw, 8987442, 4116)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2120)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if F != 0 {
		goto aQ
	}
aR:
	Fn16460(m, F, 9022)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = Z
	if l3 == Z {
		goto c
	}
	p = Fn16445(m, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if p != 0 {
		goto aS
	}
aT:
	if p != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = p
	if p == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	aa = Fn16098(m, h+12, l2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if aa != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+2124)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+2120)) = l3
	goto c
G:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	X = -1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if D == q {
		u = q
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if bq <= q {
		u = q
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br+0)))
	u = bs
l:
	if u == 0 {
		b = X
		goto a
	}
	E = Fn16099(m, u, h+12)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if E <= 0 {
		b = X
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	Fn15841(m, bu, 8987442, 4099)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+2120)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+2124)) = E
	*(*int32)(unsafe.Add(a, uint32(l3))) = Y
	b = E
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+2112)) = l3
	goto c
E:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+2112))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bp
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+2116)) = l3
	goto c
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+2116))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bo
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+2096)) = l2
	goto c
ae:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+2096))
	b = bn
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+2088)) = l3
	goto c
z:
	if l2 == 0 {
		goto aY
	}
	Fn14959(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	Fn14960(m, 8987442, 4050, 8702900)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	W = 0
	Fn14961(m, 20, 320, W, W)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	b = c
	goto a
s:
	if l3 == 0 {
		goto aZ
	}
	a8 = Fn13690(m, l0+2160, l0+2156, l0+2176, l0+2172, l0+2184, l0+2180, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	b = a8
	goto a
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = l2
	goto c
t:
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	Fn14960(m, 8987442, 4000, 8702900)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	R = 0
	Fn14961(m, 20, 786689, R, R)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	b = c
	goto a
r:
	if l3 == 0 {
		goto a0
	}
	A = Fn13689(m, l3)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if A == 0 {
		goto a1
	}
	aY = Fn13541(m, l0, A)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY != 0 {
		goto c
	}
	Fn15598(m, A)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	b = c
	goto a
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	b = aQ
	goto a
w:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	b = aP
	goto a
v:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = 0
	b = aO
	goto a
u:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	b = aN
	goto a
a0:
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	Fn14960(m, 8987442, 3985, 8702900)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	P = 0
	Fn14961(m, 20, 786690, P, P)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		b = c
		goto a
	}
b:
	return 0
a1:
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	Fn14960(m, 8987442, 3990, 8702900)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	Q = 0
	Fn14961(m, 20, 524293, Q, Q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	b = c
	goto a
aZ:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	Fn14960(m, 8987442, 4010, 8702900)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	S = 0
	Fn14961(m, 20, 786690, S, S)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	b = c
	goto a
aY:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	Fn15841(m, ba, 8987442, 4034)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2092)) = T
	U = 1
	if l3 == T {
		b = U
		goto a
	}
	bc = Fn27955(m, l3)
	a = m.M
	if uint32(bc-256) <= 4294967040 {
		goto a2
	}
	V = Fn15852(m, l3, 8987442, 4045)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2092)) = V
	if V != 0 {
		b = U
		goto a
	}
	Fn14959(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	Fn14960(m, 8987442, 4046, 8702900)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	C = 0
	Fn14961(m, 20, 786691, C, C)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	b = C
	goto a
a2:
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	Fn14960(m, 8987442, 4042, 8702900)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	B = 0
	Fn14961(m, 20, 319, B, B)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	b = B
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 9021
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 9023
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 9021
	goto aV
aW:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	bC = Fn16457(m, bB, aa)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto aX
aO:
	ab = -1
	goto aP
aK:
	Fn15841(m, ac, 8987442, 4156)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2120)) = 0
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 9021
	goto aN
aJ:
	bH = Fn13402(m, l0, 0, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	b = bH
	goto a
aI:
	bL = Fn13404(m, l0, 0, l3)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	b = bL
	goto a
aE:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bV == 0 {
		b = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if ad == 0 {
		b = c
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+20)))
	if bW&68 != 0 {
		goto a3
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if ae == 0 {
		b = c
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ae
	goto c
a3:
	b = 2
	goto a
m:
	if uint32(I) <= uint32(v) {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = b2 + v*20
	ah = I - v
a4:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b4 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	aj = 1
	goto aH
aF:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	v = 0
	I = b1
	goto m
aG:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b0 = base.I32_div_s(bY-bZ, int32(20))
	af = b0 + 1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(af) < uint32(ag) {
		v = af
		I = ag
		goto m
	}
	goto i
n:
	ai = ah - 1
	if ai != 0 {
		r = r + 20
		ah = ai
		goto a4
	}
	goto i
aB:
	ao = an - 1
	if ao != 0 {
		x = x + 40
		an = ao
		goto aA
	}
	y = K
	goto k
aC:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	ap = 0
	if j == ap {
		goto a5
	}
	d = ap
a6:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))))
	if j != ca {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	k = cf
f:
	ar = k
	goto aD
a5:
	k = 0
	goto f
a8:
	k = j | 16777216
	goto f
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	k = cj
	goto f
ba:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	k = ci
	goto f
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	k = ch
	goto f
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	k = cg
	goto f
a7:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	if cb == j {
		goto a9
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))))
	if cc == j {
		goto ba
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))))
	if cd == j {
		goto bb
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))))
	if ce == j {
		goto bc
	}
	aq = d + 40
	if aq != 360 {
		d = aq
		goto a6
	}
	goto a8
aw:
	l = 0
	goto e
bd:
	l = g | 16777216
	goto e
be:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	l = cA
	goto e
bf:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	l = cz
	goto e
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	l = cy
	goto e
bh:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	l = cx
	goto e
ay:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))))
	if cs == g {
		goto be
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))))
	if ct == g {
		goto bf
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))))
	if cu == g {
		goto bg
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))))
	if cv == g {
		goto bh
	}
	au = e + 40
	if au != 360 {
		e = au
		goto ax
	}
	goto bd
h:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if ay == ax {
		L = ax
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ay)+724))
	L = cF
	goto j
at:
	o = 0
	goto d
bi:
	o = n | 16777216
	goto d
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	o = cP
	goto d
bk:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	o = cO
	goto d
bl:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	o = cN
	goto d
bm:
	cM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	o = cM
	goto d
av:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
	if cH == n {
		goto bj
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))))
	if cI == n {
		goto bk
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
	if cJ == n {
		goto bl
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))))
	if cK == n {
		goto bm
	}
	aA = f + 40
	if aA != 360 {
		f = aA
		goto au
	}
	goto bi
ar:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	*(*int32)(unsafe.Add(a, uint32(l3))) = c6
	goto as
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dx
	goto aq
}
func Fn14326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bD, bE, ab, bF, bG, bH, bI, b, ac, c, ad, bJ, bK, bL, bM, bN int64
	var bO, ae, af, ag, bP, bQ, bR, bS, bT, bU, bV, bW, ah, ai, aj, ak int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, al, am, an, ao, ap, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, aq, ar, as, at, au int64
	var av, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aw int64
	var ax, ay, az, aA, aB, aC, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, aD, aE, aF, aG, aH, aI, aJ, aK, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aL, aM, aN, aO int64
	var aP, aQ, aR, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aS int64
	var aT, aU, aV, aW, aX, dd, de, df, dg, dh, di, dj, dk, dl, dm, aY int64
	var aZ, a0, a1, a2, dn, do, dp, dq, dr, ds, dt, du, a3, a4, a5, a6 int64
	var dv, dw, dx, dy, dz, dA, a7, a8, a9, dB, dC, dD, dE, ba, bb, dF int64
	var dG, bc int64
	var bd, be, bf, d, e, bg, bh, f, g, h, bi, bj, i, j, k, l int32
	var bk, bl, n, o, p, q, r, bm, bn, s, t, u, v, w, x, bo int32
	var bp, y, z, A, B, C, D, E, bq, br, F, G, H, I, J, K int32
	var bs, bt, L, N, O, P, Q, bu, bv, R, S, T, U, bw, bx, V int32
	var W, X, by, bz, Y, Z, bA, bB, aa, bC int32
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ab = bD * bE
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(ab)
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b = 32
	ac = bH*bI + int64(uint64(ab)>>(uint(b)%64))
	c = 4294967295
	ad = bF*bG + ac&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(ad)
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bd = base.I32_wrap_i64(int64(uint64(ad) >> (uint(b) % 64)))
	be = bd + base.I32_wrap_i64(int64(uint64(ac)>>(uint(b)%64)))
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ae = base.I64_extend_i32_u(be) + bN*bO
	af = bL*bM + ae&c
	ag = bJ*bK + af&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(ag)
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bf = base.I32_wrap_i64(int64(uint64(ae) >> (uint(b) % 64)))
	d = bf + base.B2i32(uint32(be) < uint32(bd))
	e = d + base.I32_wrap_i64(int64(uint64(af)>>(uint(b)%64)))
	bg = e + base.I32_wrap_i64(int64(uint64(ag)>>(uint(b)%64)))
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ah = base.I64_extend_i32_u(bg) + bV*bW
	ai = bT*bU + ah&c
	aj = bR*bS + ai&c
	ak = bP*bQ + aj&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(ak)
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	bh = base.B2i32(uint32(d) < uint32(bf)) + base.B2i32(uint32(e) < uint32(d)) + base.B2i32(uint32(bg) < uint32(e))
	f = bh + base.I32_wrap_i64(int64(uint64(ah)>>(uint(b)%64)))
	g = f + base.I32_wrap_i64(int64(uint64(ai)>>(uint(b)%64)))
	h = g + base.I32_wrap_i64(int64(uint64(aj)>>(uint(b)%64)))
	bi = h + base.I32_wrap_i64(int64(uint64(ak)>>(uint(b)%64)))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	al = base.I64_extend_i32_u(bi) + b5*b6
	am = b3*b4 + al&c
	an = b1*b2 + am&c
	ao = bZ*b0 + an&c
	ap = bX*bY + ao&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(ap)
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bj = base.B2i32(uint32(f) < uint32(bh)) + base.B2i32(uint32(g) < uint32(f)) + base.B2i32(uint32(h) < uint32(g)) + base.B2i32(uint32(bi) < uint32(h))
	i = bj + base.I32_wrap_i64(int64(uint64(al)>>(uint(b)%64)))
	j = i + base.I32_wrap_i64(int64(uint64(am)>>(uint(b)%64)))
	k = j + base.I32_wrap_i64(int64(uint64(an)>>(uint(b)%64)))
	l = k + base.I32_wrap_i64(int64(uint64(ao)>>(uint(b)%64)))
	bk = l + base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64)))
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aq = base.I64_extend_i32_u(bk) + ch*ci
	ar = cf*cg + aq&c
	as = cd*ce + ar&c
	at = cb*cc + as&c
	au = b9*ca + at&c
	av = b7*b8 + au&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(av)
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	bl = base.B2i32(uint32(i) < uint32(bj)) + base.B2i32(uint32(j) < uint32(i)) + base.B2i32(uint32(k) < uint32(j)) + base.B2i32(uint32(l) < uint32(k)) + base.B2i32(uint32(bk) < uint32(l))
	n = bl + base.I32_wrap_i64(int64(uint64(aq)>>(uint(b)%64)))
	o = n + base.I32_wrap_i64(int64(uint64(ar)>>(uint(b)%64)))
	p = o + base.I32_wrap_i64(int64(uint64(as)>>(uint(b)%64)))
	q = p + base.I32_wrap_i64(int64(uint64(at)>>(uint(b)%64)))
	r = q + base.I32_wrap_i64(int64(uint64(au)>>(uint(b)%64)))
	bm = r + base.I32_wrap_i64(int64(uint64(av)>>(uint(b)%64)))
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	aw = base.I64_extend_i32_u(bm) + cv*cw
	ax = ct*cu + aw&c
	ay = cr*cs + ax&c
	az = cp*cq + ay&c
	aA = cn*co + az&c
	aB = cl*cm + aA&c
	aC = cj*ck + aB&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(aC)
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bn = base.B2i32(uint32(n) < uint32(bl)) + base.B2i32(uint32(o) < uint32(n)) + base.B2i32(uint32(p) < uint32(o)) + base.B2i32(uint32(q) < uint32(p)) + base.B2i32(uint32(r) < uint32(q)) + base.B2i32(uint32(bm) < uint32(r))
	s = bn + base.I32_wrap_i64(int64(uint64(aw)>>(uint(b)%64)))
	t = s + base.I32_wrap_i64(int64(uint64(ax)>>(uint(b)%64)))
	u = t + base.I32_wrap_i64(int64(uint64(ay)>>(uint(b)%64)))
	v = u + base.I32_wrap_i64(int64(uint64(az)>>(uint(b)%64)))
	w = v + base.I32_wrap_i64(int64(uint64(aA)>>(uint(b)%64)))
	x = w + base.I32_wrap_i64(int64(uint64(aB)>>(uint(b)%64)))
	bo = x + base.I32_wrap_i64(int64(uint64(aC)>>(uint(b)%64)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aD = base.I64_extend_i32_u(bo) + cL*cM
	aE = cJ*cK + aD&c
	aF = cH*cI + aE&c
	aG = cF*cG + aF&c
	aH = cD*cE + aG&c
	aI = cB*cC + aH&c
	aJ = cz*cA + aI&c
	aK = cx*cy + aJ&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(aK)
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bp = base.B2i32(uint32(s) < uint32(bn)) + base.B2i32(uint32(t) < uint32(s)) + base.B2i32(uint32(u) < uint32(t)) + base.B2i32(uint32(v) < uint32(u)) + base.B2i32(uint32(w) < uint32(v)) + base.B2i32(uint32(x) < uint32(w)) + base.B2i32(uint32(bo) < uint32(x))
	y = bp + base.I32_wrap_i64(int64(uint64(aD)>>(uint(b)%64)))
	z = y + base.I32_wrap_i64(int64(uint64(aE)>>(uint(b)%64)))
	A = z + base.I32_wrap_i64(int64(uint64(aF)>>(uint(b)%64)))
	B = A + base.I32_wrap_i64(int64(uint64(aG)>>(uint(b)%64)))
	C = B + base.I32_wrap_i64(int64(uint64(aH)>>(uint(b)%64)))
	D = C + base.I32_wrap_i64(int64(uint64(aI)>>(uint(b)%64)))
	E = D + base.I32_wrap_i64(int64(uint64(aJ)>>(uint(b)%64)))
	bq = E + base.I32_wrap_i64(int64(uint64(aK)>>(uint(b)%64)))
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	aL = base.I64_extend_i32_u(bq) + cZ*c0
	aM = cX*cY + aL&c
	aN = cV*cW + aM&c
	aO = cT*cU + aN&c
	aP = cR*cS + aO&c
	aQ = cP*cQ + aP&c
	aR = cN*cO + aQ&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(aR)
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	da = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	br = base.B2i32(uint32(y) < uint32(bp)) + base.B2i32(uint32(z) < uint32(y)) + base.B2i32(uint32(A) < uint32(z)) + base.B2i32(uint32(B) < uint32(A)) + base.B2i32(uint32(C) < uint32(B)) + base.B2i32(uint32(D) < uint32(C)) + base.B2i32(uint32(E) < uint32(D)) + base.B2i32(uint32(bq) < uint32(E))
	F = br + base.I32_wrap_i64(int64(uint64(aL)>>(uint(b)%64)))
	G = F + base.I32_wrap_i64(int64(uint64(aM)>>(uint(b)%64)))
	H = G + base.I32_wrap_i64(int64(uint64(aN)>>(uint(b)%64)))
	I = H + base.I32_wrap_i64(int64(uint64(aO)>>(uint(b)%64)))
	J = I + base.I32_wrap_i64(int64(uint64(aP)>>(uint(b)%64)))
	K = J + base.I32_wrap_i64(int64(uint64(aQ)>>(uint(b)%64)))
	bs = K + base.I32_wrap_i64(int64(uint64(aR)>>(uint(b)%64)))
	db = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aS = base.I64_extend_i32_u(bs) + db*dc
	aT = c9*da + aS&c
	aU = c7*c8 + aT&c
	aV = c5*c6 + aU&c
	aW = c3*c4 + aV&c
	aX = c1*c2 + aW&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(aX)
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	de = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	df = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	di = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bt = base.B2i32(uint32(F) < uint32(br)) + base.B2i32(uint32(G) < uint32(F)) + base.B2i32(uint32(H) < uint32(G)) + base.B2i32(uint32(I) < uint32(H)) + base.B2i32(uint32(J) < uint32(I)) + base.B2i32(uint32(K) < uint32(J)) + base.B2i32(uint32(bs) < uint32(K))
	L = bt + base.I32_wrap_i64(int64(uint64(aS)>>(uint(b)%64)))
	N = L + base.I32_wrap_i64(int64(uint64(aT)>>(uint(b)%64)))
	O = N + base.I32_wrap_i64(int64(uint64(aU)>>(uint(b)%64)))
	P = O + base.I32_wrap_i64(int64(uint64(aV)>>(uint(b)%64)))
	Q = P + base.I32_wrap_i64(int64(uint64(aW)>>(uint(b)%64)))
	bu = Q + base.I32_wrap_i64(int64(uint64(aX)>>(uint(b)%64)))
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	aY = base.I64_extend_i32_u(bu) + dl*dm
	aZ = dj*dk + aY&c
	a0 = dh*di + aZ&c
	a1 = df*dg + a0&c
	a2 = dd*de + a1&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(a2)
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	bv = base.B2i32(uint32(L) < uint32(bt)) + base.B2i32(uint32(N) < uint32(L)) + base.B2i32(uint32(O) < uint32(N)) + base.B2i32(uint32(P) < uint32(O)) + base.B2i32(uint32(Q) < uint32(P)) + base.B2i32(uint32(bu) < uint32(Q))
	R = bv + base.I32_wrap_i64(int64(uint64(aY)>>(uint(b)%64)))
	S = R + base.I32_wrap_i64(int64(uint64(aZ)>>(uint(b)%64)))
	T = S + base.I32_wrap_i64(int64(uint64(a0)>>(uint(b)%64)))
	U = T + base.I32_wrap_i64(int64(uint64(a1)>>(uint(b)%64)))
	bw = U + base.I32_wrap_i64(int64(uint64(a2)>>(uint(b)%64)))
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	du = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	a3 = base.I64_extend_i32_u(bw) + dt*du
	a4 = dr*ds + a3&c
	a5 = dp*dq + a4&c
	a6 = dn*do + a5&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(a6)
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bx = base.B2i32(uint32(R) < uint32(bv)) + base.B2i32(uint32(S) < uint32(R)) + base.B2i32(uint32(T) < uint32(S)) + base.B2i32(uint32(U) < uint32(T)) + base.B2i32(uint32(bw) < uint32(U))
	V = bx + base.I32_wrap_i64(int64(uint64(a3)>>(uint(b)%64)))
	W = V + base.I32_wrap_i64(int64(uint64(a4)>>(uint(b)%64)))
	X = W + base.I32_wrap_i64(int64(uint64(a5)>>(uint(b)%64)))
	by = X + base.I32_wrap_i64(int64(uint64(a6)>>(uint(b)%64)))
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	a7 = base.I64_extend_i32_u(by) + dz*dA
	a8 = dx*dy + a7&c
	a9 = dv*dw + a8&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(a9)
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bz = base.B2i32(uint32(V) < uint32(bx)) + base.B2i32(uint32(W) < uint32(V)) + base.B2i32(uint32(X) < uint32(W)) + base.B2i32(uint32(by) < uint32(X))
	Y = bz + base.I32_wrap_i64(int64(uint64(a7)>>(uint(b)%64)))
	Z = Y + base.I32_wrap_i64(int64(uint64(a8)>>(uint(b)%64)))
	bA = Z + base.I32_wrap_i64(int64(uint64(a9)>>(uint(b)%64)))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	ba = base.I64_extend_i32_u(bA) + dD*dE
	bb = dB*dC + ba&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(bb)
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bB = base.B2i32(uint32(Y) < uint32(bz)) + base.B2i32(uint32(Z) < uint32(Y)) + base.B2i32(uint32(bA) < uint32(Z))
	aa = bB + base.I32_wrap_i64(int64(uint64(ba)>>(uint(b)%64)))
	bC = aa + base.I32_wrap_i64(int64(uint64(bb)>>(uint(b)%64)))
	bc = dF*dG + base.I64_extend_i32_u(bC)
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(bc)>>(uint(b)%64))) + (base.B2i32(uint32(aa) < uint32(bB)) + base.B2i32(uint32(bC) < uint32(aa)))
	return
}
func Fn16704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, w, aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, W, aX, X int32
	var aY, aZ, a0, Y, a1, a2, a3, a4, a5, a6, a7, a8, a9, y, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, z, bj, bk, bl, bm, bn, n, bo, d int32
	var A, B, bp, C, Z, aa, D, e, E, j, ab, F, ac, ad, o, p int32
	var ae, af, bq, q, br, bs, bt, bu, bv, ag, bw, bx, by, G, bz, bA int32
	var bB, bC, bD, ah, ai, bE, bF, bG, bH, aj, ak, bI, H, bJ, bK, al int32
	var bL, bM, bN, am, an, I, f, J, k, ao, K, ap, aq, r, s, ar int32
	var as, bO, g, bP, at, h, bQ, bR, bS, bT, bU, bV, bW, au, bX, bY int32
	var L, bZ, N, b0, b1, av, aw, b2, b3, b4, b5, b6, b7, O, b8, ax int32
	var ay, b9, ca, cb, cc, az, cd, ce, cf, cg, ch, aA, aB, P, i, Q int32
	var l, aC, R, aD, aE, t, u, aF, aG, ci, cj, v, ck, S, cl, T int32
	var cm, cn, U, co, aH, cp, cq, cr, cs, aI, aJ, ct, cu, cv, cw, cx int32
	var cy, aK, cz, cA, cB, cC, cD, cE, cF, V, cG, cH, cI, cJ, cK, cL int32
	var cM, aL, cN, cO, cP, cQ, cR, cS, cT, aM, c int32
	aN = m.G0
	b = aN - 2480
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = Fn27948(m, w, 8846710)
	a = m.M
	if aO == 0 {
		goto h
	}
	a6 = Fn27948(m, w, 8685900)
	a = m.M
	if a6 == 0 {
		goto i
	}
	n = 1
	bo = Fn27948(m, w, 8412358)
	a = m.M
	if bo != 0 {
		c = n
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if A == 0 {
		goto j
	}
	C = A
k:
	Z = 9156755
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aa == 0 {
		goto l
	}
	D = d + 1
	e = Z
	E = 3
	j = aa
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != ab {
		o = e
		p = j
		goto d
	}
	if ab == 0 {
		o = e
		p = j
		goto d
	}
	if E == 0 {
		o = e
		p = j
		goto d
	}
	F = 1
	ac = e + F
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ad != 0 {
		D = D + F
		e = ac
		E = E - F
		j = ad
		goto m
	}
	o = ac
	p = 0
d:
	ae = o
	af = p
n:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af-bq == 0 {
		goto o
	}
	am = 9157775
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an == 0 {
		goto p
	}
	I = d + 1
	f = am
	J = 4
	k = an
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != ao {
		r = f
		s = k
		goto e
	}
	if ao == 0 {
		r = f
		s = k
		goto e
	}
	if J == 0 {
		r = f
		s = k
		goto e
	}
	K = 1
	ap = f + K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aq != 0 {
		I = I + K
		f = ap
		J = J - K
		k = aq
		goto q
	}
	r = ap
	s = 0
e:
	ar = r
	as = s
r:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-bO == 0 {
		goto s
	}
	aA = 9156786
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB == 0 {
		goto t
	}
	P = d + 1
	i = aA
	Q = 4
	l = aB
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l != aC {
		t = i
		u = l
		goto f
	}
	if aC == 0 {
		t = i
		u = l
		goto f
	}
	if Q == 0 {
		t = i
		u = l
		goto f
	}
	R = 1
	aD = i + R
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aE != 0 {
		P = P + R
		i = aD
		Q = Q - R
		l = aE
		goto u
	}
	t = aD
	u = 0
f:
	aF = t
	aG = u
v:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG-ci == 0 {
		goto w
	}
	Fn14959(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn14960(m, 8982092, 226, 8780280)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aK = 0
	Fn14961(m, 34, 152, aK, aK)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+404))) = cC
	*(*int32)(unsafe.Add(a, uint32(b+400))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 9157243
	Fn14957(m, 6, b+384)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
c:
	if A != 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn14084(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM
	c = aM
b:
	m.G0 = b + 2480
	return c
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aP != 0 {
		goto y
	}
	W = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = Fn16071(m, aX, W)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	if X != 0 {
		goto z
	}
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8982092, 107, 8780280)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 34, 110, Y, Y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = 9157243
	Fn14957(m, 6, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	c = W
	goto b
y:
	Fn14959(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn14960(m, 8982092, 102, 8780280)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 34, 155, x, x)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9157243
	Fn14957(m, 6, b+32)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		c = x
		goto b
	}
a:
	return 0
z:
	c = 1
	goto b
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a7 != 0 {
		goto A
	}
	bf = Fn16795(m, l0, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto B
	}
	Fn14959(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn14960(m, 8982092, 119, 8780280)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 34, 156, z, z)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = bm
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9157243
	Fn14957(m, 6, b - -64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = z
	goto b
A:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8982092, 114, 8780280)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 34, 157, y, y)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+116))) = bd
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 9157243
	Fn14957(m, 6, b+96)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = y
	goto b
B:
	c = 1
	goto b
C:
	Fn14959(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn14960(m, 8982092, 171, 8780280)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 34, 524320, aL, aL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+244))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b+240))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 9157243
	Fn14957(m, 6, b+224)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto c
D:
	Fn14959(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn14960(m, 8982092, 131, 8780280)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 34, 524301, V, V)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+148))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 9157243
	Fn14957(m, 6, b+128)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	c = V
	goto b
j:
	B = Fn14086(m, 4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	if B == 0 {
		goto D
	}
	C = B
	goto k
l:
	ae = Z
	af = 0
	goto n
o:
	q = Fn15861(m, d+4, b+2476)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if q == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+2476))
	G = Fn15840(m, bw, bx+by+1, 8982092, 146)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if G == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = G
	ak = *(*int32)(unsafe.Add(a, uint32(b)+2476))
	if ak != 0 {
		goto G
	}
H:
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+2476))
	al = bJ + bK
	*(*int32)(unsafe.Add(a, uint32(H))) = al
	bL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(bL+al))) = uint8(bM)
	Fn15841(m, q, 8982092, 165)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = n
	goto b
E:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+180))) = bu
	*(*int32)(unsafe.Add(a, uint32(b+176))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 9157243
	Fn14957(m, 6, b+160)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
F:
	Fn15841(m, q, 8982092, 154)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	Fn15841(m, bC, 8982092, 159)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+212))) = bG
	*(*int32)(unsafe.Add(a, uint32(b+208))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 9157243
	Fn14957(m, 6, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto c
G:
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	base.MemoryCopy(m, G+bI, q, ak)
	goto H
p:
	ar = am
	as = 0
	goto r
s:
	g = Fn14281(m, d+5, 8622652)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if g == 0 {
		goto C
	}
	at = 1
g:
	h = Fn14239(m, g, b+416, 2048)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if h <= 0 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	bX = *(*int32)(unsafe.Add(a, uint32(au)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	L = Fn15840(m, bX, h+bY+1, 8982092, 181)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	if h != 0 {
		goto K
	}
L:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	ax = b8 + h
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	ay = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*uint8)(unsafe.Add(a, uint32(b9+ax))) = uint8(ay)
	at = ay
	goto g
M:
	Fn14256(m, g)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14960(m, 8982092, 200, 8780280)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	az = 0
	Fn14961(m, 34, 524320, az, az)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+340))) = cg
	*(*int32)(unsafe.Add(a, uint32(b+336))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 9157243
	Fn14957(m, 6, b+320)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto c
I:
	if h != 0 {
		goto M
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bR&8 != 0 {
		goto g
	}
	Fn14256(m, g)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if at&1 == 0 {
		c = n
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+308))) = bV
	*(*int32)(unsafe.Add(a, uint32(b+304))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 9157243
	Fn14957(m, 6, b+288)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	Fn15841(m, b0, 8982092, 184)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+276))) = b4
	*(*int32)(unsafe.Add(a, uint32(b+272))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 9157243
	Fn14957(m, 6, b+256)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn14256(m, g)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	base.MemoryCopy(m, L+b7, b+416, h)
	goto L
t:
	aF = aA
	aG = 0
	goto v
w:
	cj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	v = Fn27955(m, d+5)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	S = Fn15840(m, cj, v+ck+1, 8982092, 207)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if S != 0 {
		goto N
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	Fn15841(m, cr, 8982092, 219)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b+372))) = cv
	*(*int32)(unsafe.Add(a, uint32(b+368))) = 9157539
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 9157759
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 9157243
	Fn14957(m, 6, b+352)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	if v != 0 {
		goto O
	}
P:
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	aH = co + v
	*(*int32)(unsafe.Add(a, uint32(U))) = aH
	cp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(cp+aH))) = uint8(cq)
	c = n
	goto b
O:
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, S+cm, cn+5, v)
	goto P
x:
	c = 0
	goto b
}
func Fn20416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bp, h, b, bq, br, n, bs, B, bt, C, ae, af, bu, ag, bv, bw int32
	var bx, ah, by, j, D, ai, bz, E, bA, bB, F, r, aj, s, i, bC int32
	var ak, G, bD, t, u, v, al, am, bE, an, ao, ap, bF, k, bG, bH int32
	var aq, d, e, ar, bI, bJ, as, bK, H, bL, at, I, au, bM, bN, av int32
	var bO, aw, bP, J, bQ, ax, ay, bR, K, az, bS, bT, aA, bU, bV, bW int32
	var L, bX, aB, aC, bY, bZ, b0, w, f, b1, aD, b2, aE, b3, b4, b5 int32
	var aF, aG, b6, N, aH, O, P, b7, b8, b9, aI, ca, aJ, aK, cb, o int32
	var cc, cd, aL, ce, aM, cf, cg, ch, aN, aO, ci, p, aP, aQ, x, cj int32
	var Q, R, S, aR, ck, cl, aS, y, T, aT, cm, cn, aU, aV, U, aW int32
	var aX, aY, V, aZ, co, cp, a0, a1, a2, a3, a4, a5, a6, z, cq, cr int32
	var W, X, Y, a7, cs, ct, a8, a9, Z, ba, bb, bc, cu, g, cv, cw int32
	var bd, cx, cy, cz, cA, cB, c, cC, cD, cE, cF, aa, be, ab, ac, q int32
	var cG, cH, bf, bg, cI, cJ, cK, cL, cM, cN, cO, cP, bh, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, bi, cZ, c0, c1, c2, bj, c3, c4, c5, c6 int32
	var c7, c8, c9, l, da, db, dc, dd, bk, de, ad, df, dg, dh, bl, di int32
	var A, dj, dk, dl, dm, dn, do, dp, bm, dq, dr, ds, dt, du, bn, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR int32
	var bo, dS, dT, dU, dV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bs, cE, cG, cQ, cT, cZ, dg, dk, dm, do, ds, dM, dO
	bp = m.G0
	h = bp - 48
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if bq != 0 {
		goto x
	}
	af = l2 + 4
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bu == 0 {
		ah = af
		goto l
	}
	ag = Fn20480(m, b, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if 0 <= ag {
		j = l2
		D = ag
		ai = af
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l1
	Fn19917(m, l0, 9029876, h+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
b:
	m.G0 = h + 48
	return
n:
	if l4 != 0 {
		goto y
	}
	ar = 8837524
z:
	bI = Fn20481(m, l0, d, ar, d)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto A
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	dA = dz | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(dA)
	if b == 0 {
		goto o
	}
B:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(dB) <= uint32(d) {
		goto p
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(dC) <= uint32(d) {
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(dE) {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	goto b
f:
	r = 0
	if j == r {
		k = r
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj == 0 {
		k = r
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = Fn19876(m, b, base.I64_extend_i32_u(s)+1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if i == 0 {
		k = r
		goto g
	}
	if s != 0 {
		goto D
	}
E:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(s+i))) = uint8(ak)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(G)+uint32(_consts[90]))))
	if bD < ak {
		goto F
	}
G:
	k = i
g:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(bG) {
		goto H
	}
I:
	dU = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = dU
	if k == 0 {
		goto b
	}
	aq = j
	d = k
	e = F
	goto n
J:
	E = 1
	if D == E {
		F = E
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bA == 0 {
		F = E
		goto f
	}
	Fn19917(m, l0, 8929937, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
K:
	Fn19917(m, l0, 8801117, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
m:
	if l3 != 0 {
		goto J
	}
	F = D
	goto f
l:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	j = l1
	D = by
	ai = ah
	goto m
L:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bx != 0 {
		goto K
	}
	ah = l2 + 4
	goto l
x:
	br = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if br != 1 {
		goto L
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	bs = base.B2i32(n == 1)
	if n == 1 {
		goto M
	}
	bo = 14
N:
	B = Fn19876(m, b, bo)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if B == 0 {
		goto O
	}
	if n == 1 {
		goto P
	}
	C = 14
Q:
	if C != 0 {
		goto R
	}
S:
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = dT
	aq = l1
	d = B
	e = n
	goto n
M:
	bo = 19
	goto N
a:
	return
O:
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = dS
	goto b
P:
	C = 19
	goto Q
R:
	if n == 1 {
		goto T
	}
	ae = 8598279
U:
	base.MemoryCopy(m, B, ae, C)
	goto S
T:
	ae = 8598260
	goto U
D:
	base.MemoryCopy(m, i, aj, s)
	goto E
F:
	if G == 91 {
		goto V
	}
	t = G
W:
	u = i
	v = 1
X:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v+i))))
	if t == al {
		goto Y
	}
	an = v
	ao = al
Z:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ao)
	ap = 1
	u = u + ap
	v = an + ap
	goto X
V:
	t = 93
	goto W
aa:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bF)
	goto G
Y:
	am = v + 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i+am))))
	if t != bE {
		goto aa
	}
	an = am
	ao = t
	goto Z
H:
	Fn20439(m, l0, k, j)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto I
o:
	dI = *(*int32)(unsafe.Add(a, _consts[91]))
	if dI != 0 {
		goto ab
	}
ac:
	dQ = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[dQ].(func(*base.Module, int32))(m, d)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
y:
	ar = 8425445
	goto z
A:
	as = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	if bK == as {
		goto ad
	}
	H = l3
ae:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(bL+e<<4)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(I)+364))
	if au == 0 {
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+181)))
	if bM != 0 {
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if bN != 0 {
		goto e
	}
	av = 1
	bO = *(*int32)(unsafe.Add(a, uint32(I)+368))
	if H == av {
		goto af
	}
	aw = 8598279
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	J = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bO, 18, aw, 0, at, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if J == 1 {
		goto ah
	}
	if J&-3 == 0 {
		goto ai
	}
	ax = av
	ay = 8651362
aj:
	Fn19917(m, l0, ay, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax
c:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	dy = dx | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(dy)
	goto B
ad:
	H = as
	goto ae
e:
	if l5 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(K)+364))
	if az == 0 {
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(K)+181)))
	if bS != 0 {
		goto d
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if bT != 0 {
		goto d
	}
	aA = 1
	bU = *(*int32)(unsafe.Add(a, uint32(K)+368))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(H+l4<<(uint(aA)%32))+uint32(_consts[93]))))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	L = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bU, bV, d, 0, at, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if L == 1 {
		goto ak
	}
	if L&-3 == 0 {
		goto al
	}
	aB = aA
	aC = 8651362
am:
	Fn19917(m, l0, aC, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	goto c
ai:
	if J != 0 {
		goto c
	}
	goto e
af:
	aw = 8598260
	goto ag
ah:
	ax = 23
	ay = 8893576
	goto aj
d:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if bZ != 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = *(*int32)(unsafe.Add(a, uint32(b0+e<<4)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+181)))
	if b1 != 0 {
		goto r
	}
	aD = l0 + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+77)))
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+78)))
	if b5&1 == 0 {
		goto an
	}
ao:
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if 2 <= N {
		goto ap
	}
aq:
	aK = 0
	if b4&1 != 0 {
		o = aK
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cb & -2
	o = aK
h:
	if o != 0 {
		goto ar
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+95)))
	if cc == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cd | 16
r:
	aL = Fn20055(m, b, d, w)
	a = m.M
	if aL != 0 {
		goto as
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aN < aO {
		goto at
	}
au:
	bc = 0
av:
	if bc == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	Fn19917(m, l0, 8568452, h)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
al:
	if L != 0 {
		goto c
	}
	goto d
ak:
	aB = 23
	aC = 8893576
	goto am
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dw + 1
	goto c
q:
	g = Fn19876(m, b, 80)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if g == 0 {
		goto aw
	}
	bd = 4
	base.MemoryFill(m, g+bd, int32(0), int32(76))
	cx = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+32)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	cy = 200
	*(*uint16)(unsafe.Add(a, uint32(g)+38)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = g
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+e<<(uint(bd)%32))+12))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = cA
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if cB != 0 {
		goto s
	}
	c = Fn20476(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	Fn20484(m, l0, 1, e)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if l5 != 0 {
		goto ax
	}
ay:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	be = 2
	ab = aa + be
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ab
	ac = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = ac
	q = aa + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	cG = Fn20354(m, c, 101, e, q, be)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bf = 1
	bg = bf << (uint(e) % 32)
	cI = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = int32(int64(bg) | int64(cI))
	if e == bf {
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+e<<4)+4))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+9)))
	if cM == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = int32(int64(cN) | int64(bg))
t:
	cO = Fn20486(m, c, 16, q)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if dV&2 == 0 {
		goto az
	}
	bh = 1
aA:
	cQ = Fn20354(m, c, 102, e, 2, bh)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	cT = Fn20354(m, c, 102, e, 5, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+87)))
	if cX != 0 {
		goto aB
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bi = cY + cO*20
aC:
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cV
	if l4|l5 != 0 {
		goto aD
	}
	c1 = Fn20354(m, c, 149, e, ab, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c1
aE:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bj == 0 {
		goto aF
	}
	l = bj
aG:
	if e == 1 {
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db+e<<4)+4))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+9)))
	if dd == 0 {
		goto u
	}
	bk = 1
	Fn20637(m, l0, e, bk, bk, 8598279)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+108))
	df = *(*int32)(unsafe.Add(a, uint32(l)+112))
	if df <= ad {
		goto aH
	}
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = ad + bl
	di = *(*int32)(unsafe.Add(a, uint32(l)+104))
	A = di + ad*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(A))) = 64884
aI:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dj == 0 {
		goto aJ
	}
aK:
	dk = Fn20353(m, c, 129, 0, ac)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn20477(m, c, 79, 6, q, 0, 23784072, -1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = Fn20354(m, c, 130, 0, q, ac)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < bm {
		goto aL
	}
aM:
	ds = Fn20485(m, c, 124)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
an:
	aF = 0
	aG = Fn20054(m, f, aF, aD, aF)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aG != 0 {
		o = aG
		goto h
	}
	goto ao
ap:
	aH = 4
	O = N + 1
	P = N<<(uint(aH)%32) - aH
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+P)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+78)))
	if b9&1 == 0 {
		goto aO
	}
aP:
	aJ = O - 1
	if 2 < uint32(aJ) {
		O = aJ
		P = P - 16
		goto aN
	}
	goto aq
aO:
	aI = Fn20054(m, f, O-2, aD, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aI != 0 {
		o = aI
		goto h
	}
	goto aP
as:
	if l6 == 0 {
		goto aQ
	}
	Fn20482(m, l0, e)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn20483(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto c
aQ:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+43)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aq
	if ce == 2 {
		goto aR
	}
	aM = 8837524
aS:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aM
	Fn19917(m, l0, 8500443, h+16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto c
aR:
	aM = 8425445
	goto aS
at:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = aN
aT:
	aP = base.B2i32(uint32(p) < 2)
	aQ = ci + (p^aP)<<4
	x = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if w == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Q = cj
	R = w
aU:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == aR {
		goto aV
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[94]))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[94]))))
	if ck != cl {
		goto aW
	}
aX:
	aS = 1
	Q = Q + aS
	R = R + aS
	goto aU
j:
	bb = p + 1
	if bb != aO {
		p = bb
		goto aT
	}
	goto au
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aU == 0 {
		goto aY
	}
	aV = aU
	U = d + 1
	aW = 0
aZ:
	aX = (aW + aV&223) * -1640531535
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aY != 0 {
		aV = aY
		U = U + 1
		aW = aX
		goto aZ
	}
	V = aX
a0:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if aZ != 0 {
		goto a1
	}
	a1 = x + 28
	a2 = x + 32
a2:
	a3 = 25702500
	a4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a4 == 0 {
		Z = a3
		goto k
	}
	a5 = a2
	a6 = a4
a3:
	z = *(*int32)(unsafe.Add(a, uint32(a5)))
	cq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if V != cq {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	W = cr
	X = d
a4:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y == a7 {
		goto a5
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[94]))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[94]))))
	if cs != ct {
		goto v
	}
a6:
	a8 = 1
	W = W + a8
	X = X + a8
	goto a4
aW:
	if aP != p {
		goto j
	}
	y = 0
a7:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[95]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y+w))))
	if T == aT {
		goto a8
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[94]))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[94]))))
	if cm != cn {
		goto j
	}
a9:
	y = y + 1
	goto a7
aV:
	if S != 0 {
		goto aX
	}
	goto i
a8:
	if T != 0 {
		goto a9
	}
	goto i
aY:
	V = 0
	goto a0
a1:
	co = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cp = base.I32_rem_u_s(V, co)
	a0 = aZ + cp<<3
	a1 = a0
	a2 = a0 + 4
	goto a2
k:
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ba != 0 {
		bc = ba
		goto av
	}
	goto j
ba:
	Z = a3
	goto k
v:
	a9 = a6 - 1
	if a9 != 0 {
		a5 = z
		a6 = a9
		goto a3
	}
	goto ba
a5:
	if Y != 0 {
		goto a6
	}
	Z = z
	goto k
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cw + 1
	goto c
s:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+182)))
	if du&6 == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bn | 131072
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+182)))
	if dv&4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bn | 131073
	goto b
ax:
	cE = Fn20485(m, c, 172)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto ay
az:
	bh = 4
	goto aA
aB:
	bi = 25702520
	goto aC
aD:
	cZ = Fn20353(m, c, 73, 0, ab)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aE
aF:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c3 != 0 {
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+80)))
	if c5&8 != 0 {
		goto w
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	c7 = c6 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(c7)
w:
	c8 = Fn20048(m, l0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	l = c8
	goto aG
aH:
	dg = Fn20049(m, l, 116, 0, 1, e, 5)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
	goto aK
aL:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dr = 8
	*(*uint16)(unsafe.Add(a, uint32(dq+bm*20-18))) = uint16(dr)
	goto aM
p:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if dG == 0 {
		goto o
	}
	Fn19856(m, b, d)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
C:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
ab:
	dJ = *(*int32)(unsafe.Add(a, _consts[96]))
	dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = 25702016
	dN = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = dN - dK
	dO = 25702052
	dP = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = dP - 1
	goto ac
}
func Fn20722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, c, ai, f, d, C, b, a1, s, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, aj, ak, bf, u, t, bg, bh, n, o, bi int32
	var bj, bk, Q, bl, al, am, an, ao, ap, bm, aq, ar, as, at, au, bn int32
	var p, g, av, bo, bp, bq, br, v, aw, ax, R, bs, bt, bu, bv, w int32
	var ay, S, bw, bx, by, bz, x, bA, az, bB, bC, bD, bE, y, aA, aB int32
	var T, bF, bG, bH, bI, z, U, bJ, V, bK, bL, bM, bN, W, D, X int32
	var Y, bO, bP, bQ, bR, E, bS, bT, Z, F, bU, aC, aa, bV, bW, bX int32
	var bY, G, bZ, b0, e, q, H, b1, b2, aD, b3, b4, b5, I, J, b6 int32
	var b7, i, aE, b8, b9, ca, cb, A, aF, K, cc, ab, cd, ce, aG, aH int32
	var cf, cg, ch, ci, B, aI, ac, ad, cj, aJ, ck, cl, cm, L, aK, cn int32
	var N, co, ae, r, aL, aM, j, aN, aO, cp, aP, aQ, aR, cq, aS, aT int32
	var aU, h, k, cr, cs, ct, af, cu, cv, l, ag, cw, aV, cx, cy, cz int32
	var O, aW, aX, aY, P, cA, cB, cC, cD, cE, aZ int32
	var a0 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bd, bp, bt, bx, bC, bG, bP, bW, b3, b9, cg, ck, cx
	ah = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 2 {
		goto n
	}
o:
	if l2 <= 0 {
		t = ah
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 90 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc <= s {
		goto q
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + aj
	ak = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = s*20 + bf
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(u))) = 61
	t = ak
h:
	if l1 != 1 {
		n = t
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bg != 0 {
		n = t
		goto f
	}
	Fn20719(m, l0, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	n = t
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l2 == 0 {
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bi != bj {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bk != 90 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if Q == 0 {
		goto r
	}
	am = Q - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(am)
	an = c + 136
	ao = am & 255
	ap = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	if ao != 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aq = bm
	ar = ap
t:
	as = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as
	p = as
	g = ar
u:
	if l1 == 2 {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bA == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bB <= o {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = bE + o*20
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(y))) = 137
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bF <= T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T + 1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = bI + T*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(z))) = 58
g:
	if g == 0 {
		goto i
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(U) {
		goto i
	}
	bJ = U + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(c+U<<2)+136)) = g
i:
	if p == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(V) {
		goto d
	}
	bK = V + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(c+V<<2)+136)) = p
d:
	switch l1 - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bU != 0 {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn20767(m, l0, d, F, 0, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e = F
	q = Z
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 != b1 {
		i = H
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 <= H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = b5 + H*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(I))) = 132
D:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J <= 0 {
		i = J
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b7 = 2
	*(*uint16)(unsafe.Add(a, uint32(b6+J*20-18))) = uint16(b7)
	i = J
j:
	if l3 != 0 {
		goto E
	}
	aG = i + 1
	aH = aG + base.B2i32(C != 77)
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cf <= i {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	ci = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = ci + i*20
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B))) = 40
G:
	ac = 0
	if C == 77 {
		l = ac
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cj <= ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = cm + ad*20
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(L))) = 9
	r = ac
k:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aL == 0 {
		goto I
	}
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	switch j {
	case 0:
		h = j
		k = j
		goto e
	case 1:
		goto J
	default:
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j <= aS {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU + j
	h = aU + 1
	k = j
e:
	Fn20766(m, l0, e, h)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn20721(m, c, cs, h, q, o)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if k == 1 {
		goto L
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k <= cv {
		l = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	l = r
c:
	if n == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cw <= ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag + 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = cz + ag*20
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(O))) = 9
l:
	aX = 0
	aY = aX - ai
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(P)+64))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+68))
	if cA+cB < aX {
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(P)+72))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(cD+aY<<2))) = cE
	aZ = l
O:
	return aZ
n:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if a1 == 91 {
		aZ = ah
		goto O
	}
	goto o
p:
	if l1 == 2 {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn20723(m, l0, 55, a9, l2, ba, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = s
	goto h
P:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if a2 == 87 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn20723(m, l0, 58, a6, l2, a7, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = s
	goto f
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn20723(m, l0, 56, a3, l2, a4, f)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		n = s
		goto f
	}
a:
	return 0
q:
	bd = Fn20060(m, b, 61, l2, f, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = 0
	goto h
s:
	at = 2
	au = Q - at
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(au)
	bn = *(*int32)(unsafe.Add(a, uint32(an+au&255<<(uint(at)%32))))
	p = bn
	g = ap
	goto u
r:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	al = bl + 1
	aq = al
	ar = al
	goto t
v:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo <= o {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = br + o*20
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(v))) = 137
S:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bs <= R {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = bv + R*20
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(w))) = 137
U:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw <= S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = bz + S*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x))) = 58
	goto g
R:
	bp = Fn20060(m, b, 137, av, g, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto S
T:
	bt = Fn20060(m, b, 137, ax, p, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto U
V:
	bx = Fn20060(m, b, 58, p, f, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto g
w:
	bC = Fn20060(m, b, 137, az, g, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto x
y:
	bG = Fn20060(m, b, 58, aB, f, g)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto g
A:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if X != 0 {
		goto W
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn20767(m, l0, d, D, 1, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = D
	q = W
	goto b
z:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn20720(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = bM
	q = bL
	goto b
W:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bO <= Y) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 1
		bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
		E = bR + Y*20
		*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
		*(*int32)(unsafe.Add(a, uint32(E))) = 88
		e = D
		q = W
		goto b
	}
	bP = Fn20060(m, b, 88, X, 1, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = D
	q = W
	goto b
B:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bV <= aa) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
		bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
		G = bY + aa*20
		*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC
		*(*int32)(unsafe.Add(a, uint32(G))) = 88
		e = F
		q = Z
		goto b
	}
	bW = Fn20060(m, b, 88, aC, 1, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e = F
	q = Z
	goto b
C:
	aD = 0
	b3 = Fn20060(m, b, 132, e, aD, aD)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto D
m:
	if C == 77 {
		l = ae
		goto c
	}
	r = ae
	goto k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K + 1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = cn + K*20
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(N)+1)) = a0
	co = 9
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(N)+9)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	ae = K
	goto m
E:
	aE = i + 2
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b8 <= i {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	cb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = cb + i*20
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A))) = 40
Z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K < cc {
		goto X
	}
	ab = 0
	cd = Fn20060(m, b, 9, ab, ab, ab)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ae = cd
	goto m
Y:
	b9 = Fn20060(m, b, 40, e, aE, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto Z
F:
	cg = Fn20060(m, b, 40, e, aH, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto G
H:
	aJ = 0
	ck = Fn20060(m, b, 9, aJ, f, aJ)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = ac
	goto k
I:
	aM = 0
	h = aM
	k = aM
	goto e
J:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aN != 0 {
		aQ = 1
		aR = aN - aQ
		*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aR)
		cq = *(*int32)(unsafe.Add(a, uint32(c+aR&255<<2)+136))
		h = cq
		k = aQ
		goto e
	}
	aO = 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = cp + aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	h = aP
	k = aO
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS - j
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT + j
	h = aT
	k = j
	goto e
L:
	if h == 0 {
		l = r
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(af) {
		l = r
		goto c
	}
	cu = af + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(c+af<<2)+136)) = h
	l = r
	goto c
M:
	aV = 0
	cx = Fn20060(m, b, 9, aV, n, aV)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto l
N:
	Fn20617(m, P, b, aY)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	return l
}
func Fn20769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aA, b, j, U, V, W, X, aB, aC, Y, f, aD, q, aE, h int32
	var aF, Z, C, aa, aG, aH, aI, aJ, aK, D, ab, aL, aM, aN, ac, aO int32
	var aP, E, c, g, aQ, n, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, F, ad, bb, bc, bd, ae int32
	var af, t, be, bf, bg, bh, bi, G, bj, u, bk, v, ag, i, d, H int32
	var e, bl, ah, ai, bm, bn, bo, bp, bq, aj, br, bs, bt, bu, bv, bw int32
	var ak, al, bx, by, am, bz, bA, I, bB, J, bC, bD, bE, w, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, K, bU, L int32
	var bV, bW, bX, x, bY, an, bZ, b0, b1, ao, ap, b2, b3, aq, b4, N int32
	var b5, O, b6, b7, b8, y, b9, ca, P, cb, cc, cd, ce, cf, ar, as int32
	var z, cg, ch, ci, cj, ck, Q, cl, R, cm, cn, co, A, cp, cq, cr int32
	var at, cs, k, o, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, au, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, l, p, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, B int32
	var S, T, s, av, aw, ax, ay, az, dd int64
	_, _, _, _, _, _, _, _, _, _, _, _ = a3, a5, bo, bC, bV, b6, cd, cm, cE, cG, c6, c8
	r = 0
	aA = m.G0
	b = aA - 368
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = -1
	V = l0
n:
	W = U + 1
	X = *(*int32)(unsafe.Add(a, uint32(V)+168))
	if X != 0 {
		U = W
		V = X
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if aB <= W {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	f = Fn19876(m, j, 24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(f))) = S
	if Y != 0 {
		goto q
	}
	q = l0
r:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = f
	h = Fn19876(m, j, 28)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if h == 0 {
		goto s
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	T = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+224))
	*(*int32)(unsafe.Add(a, uint32(aa)+224)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aG
	base.MemoryFill(m, b+24, C, int32(132))
	base.MemoryFill(m, b+228, C, int32(76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	aH = *(*int32)(unsafe.Add(a, uint32(j)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+268)) = b + 20
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if aI != 0 {
		goto t
	}
	D = r
u:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ab
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aL)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b + 20
	if D == 0 {
		goto v
	}
	E = ab
	c = D
w:
	if E == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	g = Fn20047(m, j, 8569172, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if aR != 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+108))
	F = a9 + ba*20
	ad = F - 19
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bb != 0 {
		goto y
	}
	if g == 0 {
		goto b
	}
	bd = 249
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(F-4))) = g
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ae == 0 {
		goto z
	}
	af = 0
	t = Fn20498(m, j, ae, af, af)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if bf != 0 {
		u = r
		goto g
	}
	bg = Fn20489(m, b+304, t)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		u = r
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = bi - 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	Fn20554(m, b+20, t, G, 16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	u = G
g:
	if t == 0 {
		v = u
		goto h
	}
	Fn19857(m, j, t)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	v = u
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag != 0 {
		goto A
	}
B:
	if v == 0 {
		goto i
	}
	as = v ^ -1
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+64))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if cg+ch < 0 {
		goto C
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)+72))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(cj+as<<2))) = ck
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cl <= Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Q + 1
	co = *(*int32)(unsafe.Add(a, uint32(c)+104))
	A = co + Q*20
	az = 0
	*(*int64)(unsafe.Add(a, uint32(A)+1)) = az
	cp = 72
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(A)+9)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
E:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cq == 0 {
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(ct) <= uint32(k) {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)+348))
	if uint32(cu) <= uint32(k) {
		goto G
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)+352))
	if uint32(k) < uint32(cw) {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)+336))
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	*(*int32)(unsafe.Add(a, uint32(o)+336)) = k
e:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = cK
H:
	if au == 0 {
		goto I
	}
J:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_rotl(dd, int64(32))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cO
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l1
	cP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cP
	Fn19854(m, c)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
d:
	Fn19936(m, b+20)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	B = f
f:
	m.G0 = b + 368
	return B
o:
	Fn19917(m, l0, 8629699, 0)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		B = r
		goto f
	}
a:
	return 0
p:
	B = 0
	goto f
q:
	q = Y
	goto r
s:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	B = Z
	goto f
t:
	Fn19917(m, b+20, 8397341, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = aK
	goto u
K:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cR == 0 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(cV) <= uint32(l) {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)+348))
	if uint32(cW) <= uint32(l) {
		goto M
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)+352))
	if uint32(l) < uint32(cY) {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+336))
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	*(*int32)(unsafe.Add(a, uint32(p)+336)) = l
	goto d
v:
	ac = Fn20048(m, b+20)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ac == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = aP
	c = ac
	goto w
x:
	if g == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+356))
	if uint32(aS) <= uint32(g) {
		goto N
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+348))
	if uint32(aT) <= uint32(g) {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+352))
	if !(uint32(g) < uint32(aV)) {
		aW = *(*int32)(unsafe.Add(a, uint32(n)+336))
		*(*int32)(unsafe.Add(a, uint32(g))) = aW
		*(*int32)(unsafe.Add(a, uint32(n)+336)) = g
		goto b
	}
N:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+528))
	if aX != 0 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[91]))
	if aZ != 0 {
		goto Q
	}
R:
	a7 = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[a7].(func(*base.Module, int32))(m, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
O:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+344)) = g
	goto b
P:
	Fn19856(m, n, g)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
Q:
	a0 = *(*int32)(unsafe.Add(a, _consts[96]))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 25702016
	a4 = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = a4 - a1
	a5 = 25702052
	a6 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = a6 - 1
	goto R
y:
	Fn20051(m, c, F-20, g, -7)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
z:
	v = r
	goto h
A:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = b + 344
	e = ag
S:
	if l3 != 11 {
		goto T
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ah = bl
U:
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ai != 0 {
		goto V
	}
W:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch bq - 128 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = Fn20512(m, i, ca, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = ay
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	cc = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+340)) = uint8(cc)
	cd = Fn20429(m, b+20, P, b+340)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	Fn20320(m, i, P, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ar != 0 {
		e = ar
		goto S
	}
	goto B
T:
	ah = l3
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	bm = Fn20047(m, i, 8578735, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn20477(m, d, 186, 2147483647, 1, 0, bm, -7)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto W
Y:
	an = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = Fn20622(m, i, bZ, an)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ao != 0 {
		goto aa
	}
	aq = an
ab:
	Fn20443(m, b+20, b0, aq)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if b5 <= N {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = N + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	y = b8 + N*20
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(y)+1)) = ax
	b9 = 133
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b9)
	*(*int64)(unsafe.Add(a, uint32(y)+9)) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	goto c
X:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = Fn20622(m, i, bG, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = Fn20512(m, i, bJ, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = Fn20672(m, i, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bR = Fn20775(m, i, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn20448(m, b+20, bH, bK, bN, bP, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bU <= K {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = K + 1
	bX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	x = bX + K*20
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(x)+1)) = aw
	bY = 133
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(x)+9)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	goto c
Z:
	aj = 0
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bs = Fn20622(m, i, br, aj)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bv = Fn20513(m, i, bu, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ak != 0 {
		goto ae
	}
	am = aj
af:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	Fn20446(m, b+20, bs, bv, am, bz, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bB <= I {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = I + 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	w = bE + I*20
	av = 0
	*(*int64)(unsafe.Add(a, uint32(w)+1)) = av
	bF = 133
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(w)+9)) = av
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	goto c
ae:
	al = 0
	bx = Fn20498(m, i, ak, al, al)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	am = bx
	goto af
ag:
	J = 0
	bC = Fn20060(m, d, 133, J, J, J)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto c
ad:
	L = 0
	bV = Fn20060(m, d, 133, L, L, L)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
aa:
	ap = 0
	b2 = Fn20498(m, i, ao, ap, ap)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aq = b2
	goto ab
ac:
	O = 0
	b6 = Fn20060(m, d, 133, O, O, O)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
C:
	Fn20617(m, z, c, as)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto i
D:
	R = 0
	cm = Fn20060(m, c, 72, R, R, R)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto E
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cr
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = at
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cs
	au = at
	goto H
j:
	cA = *(*int32)(unsafe.Add(a, _consts[91]))
	if cA != 0 {
		goto ah
	}
ai:
	cI = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[cI].(func(*base.Module, int32))(m, k)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto e
k:
	cy = *(*int32)(unsafe.Add(a, uint32(o)+528))
	if cy == 0 {
		goto j
	}
	Fn19856(m, o, k)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto e
G:
	cv = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = k
	goto e
ah:
	cB = *(*int32)(unsafe.Add(a, _consts[96]))
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 25702016
	cF = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = cF - cC
	cG = 25702052
	cH = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = cH - 1
	goto ai
I:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn20065(m, c, q+96)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	cN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cN
	goto J
L:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cU
	goto d
l:
	c2 = *(*int32)(unsafe.Add(a, _consts[91]))
	if c2 != 0 {
		goto aj
	}
ak:
	da = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[da].(func(*base.Module, int32))(m, l)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto d
m:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+528))
	if c0 == 0 {
		goto l
	}
	Fn19856(m, p, l)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto d
M:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = l
	goto d
aj:
	c3 = *(*int32)(unsafe.Add(a, _consts[96]))
	c4 = m.T0[c3].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = 25702016
	c7 = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = c7 - c4
	c8 = 25702052
	c9 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = c9 - 1
	goto ak
}
func Fn21110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aZ, d9, b, cb, cc, cd, f, ce, a0, a1, ea, y, eb, ec, a2, ed int32
	var z, a3, cf, cg, ch, ci, ee, ef, a4, a5, cj, a6, ck, af, cl, d int32
	var a7, cm, a8, a9, eg, A, eh, ei, ba, ej, B, bb, cn, co, cp, cq int32
	var ek, el, bc, bd, cr, be, cs, em, ct, ag, ah, ai, aj, ak, en, bf int32
	var cu, bg, eo, cv, ep, eq, cw, er, q, cx, cy, bh, c, h, cz, es int32
	var et, eu, P, Q, bi, al, ev, bj, bk, ew, ex, cA, cB, C, bl, am int32
	var cC, ey, cD, cE, ez, eA, eB, cF, an, cG, cH, bm, bn, cI, eC, bo int32
	var cJ, bp, r, eD, eE, eF, eG, eH, eI, eJ, eK, cK, bq, s, cL, cM int32
	var g, br, bs, eL, eM, cN, cO, eN, eO, eP, cP, ao, ap, aq, ar, as int32
	var cQ, cR, cS, cT, bt, k, cU, cV, eQ, eR, bu, cW, cX, eS, eT, eU int32
	var cY, eV, eW, v, l, cZ, eX, bv, c0, eY, eZ, e0, at, c1, e1, e2 int32
	var e3, bw, e4, c2, c3, e5, au, c4, e6, e7, e8, bx, e9, fa, fb, fc int32
	var c5, av, aw, ax, ay, fd, R, fe, t, by, n, c6, ff, bz, c7, fg int32
	var fh, fi, az, c8, fj, fk, fl, bA, fm, c9, da, fn, aA, db, fo, fp int32
	var fq, bB, fr, fs, ft, fu, D, dc, aB, aC, aD, aE, fv, S, fw, E int32
	var o, dd, fx, bC, de, fy, fz, fA, aF, df, fB, fC, fD, bD, fE, dg int32
	var dh, fF, aG, di, fG, fH, fI, bE, fJ, aH, fK, fL, T, dj, fM, dk int32
	var fN, fO, i, F, fP, fQ, fR, U, V, bF, aI, fS, bG, bH, fT, fU int32
	var dl, dm, G, bI, aJ, dn, fV, do, dp, fW, fX, fY, dq, aK, dr, ds int32
	var bJ, bK, dt, fZ, bL, du, bM, u, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var dv, bN, dw, f8, bO, f9, ga, dx, aL, e, gb, gc, H, gd, ge, gf int32
	var bP, dy, gg, I, bQ, dz, dA, dB, dC, gh, gi, bR, bS, dD, bT, dE int32
	var gj, dF, aM, aN, aO, aP, aQ, gk, gl, dG, gm, dH, dI, gn, J, gp int32
	var bU, dJ, gq, K, bV, dK, dL, dM, dN, gr, gs, bW, bX, dO, bY, dP int32
	var L, dQ, gt, dR, aR, aS, aT, aU, dS, gu, bZ, b0, w, x, b1, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, b2, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, aV int32
	var aW, gP, gQ, aX, gR, gS, dT, gT, gU, W, dU, gV, j, b3, dV, aY int64
	var gW, gX, dW, b4, gY, gZ, X, Y, b5, dX, dY, Z, dZ, aa, b6, g0 int64
	var g1, N, g2, b7, d0, d1, ab, d2, ac, b8, g3, g4, O, g5, b9, d3 int64
	var d4, ad, d5, ae, p, ca, d6, g6, g7, g8, d7, g9, ha, hb, hc, d8 int64
	var hd, he int64
	_, _, _, _, _, _, _ = eO, fc, fu, gz, gB, gJ, gL
	aZ = 0
	d9 = m.G0
	b = d9 - 944
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	cb = 56
	cc = l2 * cb
	cd = cc + cb
	if cd != 0 {
		goto C
	}
D:
	f = b + 48 + cc
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = aW
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ce {
		goto E
	}
F:
	if l2 <= 0 {
		aV = b
		goto c
	}
	af = 0
	cl = aZ
G:
	d = b + 48 + af*56
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(d))) = aX
	a7 = l3 + af*12
	cm = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if cm <= 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a8
	a9 = cm + a8
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	eg = m.G0
	A = eg - 16
	m.G0 = A
	eh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = eh + (a8 + ei)
	if uint32(a9) <= uint32(ba) {
		goto H
	}
	ej = Fn21085(m, ba, A)
	a = m.M
	gR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	gS = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gR + gS
	B = ej + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cn = base.I32_extend8_s(bb)
	if cn < 0 {
		goto I
	}
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cr
	be = int32(uint32(cn&254) >> (uint(cr) % 32))
J:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = be
	if uint32(be+B) <= uint32(a9) {
		goto K
	}
	cs = 0
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cs
M:
	m.G0 = A + 16
	em = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if em == 0 {
		goto k
	}
	ct = b + 44
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag == 0 {
		goto N
	}
	dT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	gT = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if dT <= gT {
		aj = ag
		ak = ct
		goto d
	}
	ah = ag
O:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if ai != 0 {
		goto P
	}
	aj = 0
	ak = ah + 48
d:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
k:
	en = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	bf = en + cl
	cu = af + 1
	if cu != l2 {
		af = cu
		cl = bf
		goto G
	}
	if bf == 0 {
		aV = b
		goto c
	}
	bg = 0
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = eo + (l2*10 + bf) + 9
	if cv == bg {
		goto Q
	}
	W = 64
R:
	if uint64(W) < uint64(base.I64_extend_i32_u(cv)) {
		W = W << 1
		goto R
	}
	ep = Fn19861(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != 0 {
		goto l
	}
	cw = Fn19865(m, 0, W)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if cw == 0 {
		goto l
	}
	q = cw
	cx = base.I32_wrap_i64(W)
S:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cy == 0 {
		w = bg
		x = b
		goto b
	}
	bh = bg
	c = cy
	dU = 0
T:
	h = bh + q
	gV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = gV - dU
	if uint64(j) <= 127 {
		goto U
	}
	if uint64(j) <= 16383 {
		goto V
	}
	if uint64(j) <= 72057594037927935 {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(j)
	bp = base.I32_wrap_i64(j)
	r = 128
	eD = int32(uint32(bp)>>8) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(eD)
	eE = int32(uint32(bp)>>15) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(eE)
	eF = int32(uint32(bp)>>22) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(eF)
	eG = base.I32_wrap_i64(int64(uint64(j)>>29)) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(eG)
	eH = base.I32_wrap_i64(int64(uint64(j)>>36)) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(eH)
	eI = base.I32_wrap_i64(int64(uint64(j)>>43)) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(eI)
	eJ = base.I32_wrap_i64(int64(uint64(j)>>50)) | r
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(eJ)
	eK = base.I32_wrap_i64(int64(uint64(j)>>57)) | r
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(eK)
	cK = 9
X:
	bq = cK
m:
	s = bq + bh
	aY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cL == 0 {
		goto n
	}
	gW = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	if aY != gW {
		goto n
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	g = c
	br = cM
	bs = 8
Y:
	gX = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if gX != aY {
		cS = g
		cT = br
		bt = bs
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dW
	eL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cN = eL + eM
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+48))
	eN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eO = Fn21091(m, cN, eN, g+40, g+32)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b4 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if dW <= b4 {
		goto aa
	}
ab:
	cQ = br + 1
	cR = bs + eP + 10
	if cO != 0 {
		g = cO
		br = cQ
		bs = cR
		goto Y
	}
	cS = 0
	cT = cQ
	bt = cR
Z:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eQ
	Fn21031(m, cV, 9280574, b)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	w = s
	x = b
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b1 != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if b2 != 0 {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(w+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aV = x
c:
	m.G0 = aV + 944
	return
C:
	base.MemoryFill(m, b+48, int32(0), cd)
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a0
	a1 = ce + a0
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	ea = m.G0
	y = ea - 16
	m.G0 = y
	eb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a2 = eb + (a0 + ec)
	if uint32(a1) <= uint32(a2) {
		goto ai
	}
	ed = Fn21085(m, a2, y)
	a = m.M
	gP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	gQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gP + gQ
	z = ed + a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cf = base.I32_extend8_s(a3)
	if cf < 0 {
		goto aj
	}
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cj
	a6 = int32(uint32(cf&254) >> (uint(cj) % 32))
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a6
	if uint32(a6+z) <= uint32(a1) {
		goto al
	}
	ck = 0
am:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ck
an:
	m.G0 = y + 16
	goto F
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	goto an
aj:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	ch = cg & 255
	if 0 <= cg {
		goto ao
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if 0 <= ci {
		goto ap
	}
	ee = Fn21085(m, z, y+8)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a4 = ef & 2147483647
	a5 = ee
o:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a5
	a6 = int32(uint32(a4) >> 1)
	goto ak
ao:
	a4 = a3<<7&16256 | ch
	a5 = 2
	goto o
ap:
	a4 = ch<<7&16256 | a3<<14&2080768 | ci
	a5 = 3
	goto o
al:
	ck = z
	goto am
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto M
I:
	co = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	cp = co & 255
	if 0 <= co {
		goto aq
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if 0 <= cq {
		goto ar
	}
	ek = Fn21085(m, B, A+8)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bc = el & 2147483647
	bd = ek
p:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bd
	be = int32(uint32(bc) >> 1)
	goto J
aq:
	bc = bb<<7&16256 | cp
	bd = 2
	goto p
ar:
	bc = cp<<7&16256 | bb<<14&2080768 | cq
	bd = 3
	goto p
K:
	cs = B
	goto L
N:
	aj = 0
	ak = ct
	goto d
as:
	aj = ai
	ak = ah + 48
	goto d
P:
	gU = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if gU < dT {
		ah = ai
		goto O
	}
	goto as
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	aV = b
	goto c
Q:
	q = aZ
	cx = 0
	goto S
a:
	return
at:
	w = bZ
	x = b
	goto b
U:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(j)
	bq = 1
	goto m
V:
	cz = base.I32_wrap_i64(j)
	es = cz & 127
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(es)
	et = int32(uint32(cz)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(et)
	bq = 2
	goto m
W:
	eu = m.G0
	P = eu - 16
	b3 = j
	Q = 1
	bi = P + 3
	al = 0
au:
	ev = base.I32_wrap_i64(b3) | 128
	*(*uint8)(unsafe.Add(a, uint32(al+(P+6)))) = uint8(ev)
	bj = 1
	bk = al + bj
	dV = int64(uint64(b3) >> 7)
	if dV != 0 {
		b3 = dV
		Q = Q + bj
		bi = bi + bj
		al = bk
		goto au
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	ex = ew & 127
	*(*uint8)(unsafe.Add(a, uint32(P)+6)) = uint8(ex)
	cA = Q & 3
	cB = 0
	if 4 <= uint32(Q) {
		goto av
	}
	cG = al
	cH = cB
aw:
	bm = h + cH
	bn = P + 6 + cG
	cI = cA
ax:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(eC)
	bo = 1
	cJ = cI - bo
	if cJ != 0 {
		bm = bm + bo
		bn = bn - bo
		cI = cJ
		goto ax
	}
ay:
	cK = bk
	goto X
av:
	C = bi
	bl = cB
az:
	am = h + bl
	cC = 3
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(C+cC))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ey)
	cD = 1
	cE = 2
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(C+cE))))
	*(*uint8)(unsafe.Add(a, uint32(am+cD))) = uint8(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(C+cD))))
	*(*uint8)(unsafe.Add(a, uint32(am+cE))) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(am+cC))) = uint8(eB)
	cF = 4
	an = bl + cF
	if Q&-4 != an {
		C = C - cF
		bl = an
		goto az
	}
	if cA == 0 {
		goto ay
	}
	cG = an ^ -1 + bk
	cH = an
	goto aw
q:
	if b0 != 0 {
		bh = bZ
		c = b0
		dU = aY
		goto T
	}
	goto at
r:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bZ = dS
	b0 = gu
	goto q
n:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dG = gk + gl
	if dG != 0 {
		goto aA
	}
aB:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gn = m.G0
	J = gn - 16
	m.G0 = J
	gp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bU = dI + (gp + dH)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dJ) <= uint32(bU) {
		goto aC
	}
	gq = Fn21085(m, bU, J)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hb + hc
	K = gq + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	dK = base.I32_extend8_s(bV)
	if dK < 0 {
		goto aD
	}
	dO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dO
	bY = int32(uint32(dK&254) >> (uint(dO) % 32))
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bY
	if uint32(bY+K) <= uint32(dJ) {
		goto aF
	}
	dP = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dP
aH:
	m.G0 = J + 16
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	dQ = dH + (s + dI)
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gt == 0 {
		bZ = dQ
		b0 = L
		goto q
	}
	dR = b + 44
	if L == 0 {
		goto aI
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if d8 <= hd {
		aT = L
		aU = dR
		goto e
	}
	aR = L
aJ:
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if aS != 0 {
		goto aK
	}
	aT = 0
	aU = aR + 48
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU))) = c
	dS = dQ
	goto r
aa:
	cP = b + 44
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ao == 0 {
		goto aL
	}
	gY = *(*int64)(unsafe.Add(a, uint32(ao)+32))
	if b4 <= gY {
		ar = ao
		as = cP
		goto f
	}
	ap = ao
aM:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if aq != 0 {
		goto aN
	}
	ar = 0
	as = ap + 48
f:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = g
	goto ab
aL:
	ar = 0
	as = cP
	goto f
aO:
	ar = aq
	as = ap + 48
	goto f
aN:
	gZ = *(*int64)(unsafe.Add(a, uint32(aq)+32))
	if gZ < b4 {
		ap = aq
		goto aM
	}
	goto aO
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = cT*10 + bt
	if uint32(bu) < uint32(cW) {
		goto aQ
	}
	v = cU
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	l = b + 32
	cZ = b + 24
	Y = *(*int64)(unsafe.Add(a, uint32(k)+32))
	b5 = *(*int64)(unsafe.Add(a, uint32(cZ)))
	if b5 <= Y {
		goto aS
	}
aT:
	fa = *(*int32)(unsafe.Add(a, uint32(k)+44))
	fb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fc = Fn21091(m, fa, fb, k+40, k+32)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if 0 <= b6 {
		goto aU
	}
	R = v
aV:
	fe = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if fe != 0 {
		goto aW
	}
	E = R
aX:
	O = *(*int64)(unsafe.Add(a, uint32(E)+32))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if O != g5 {
		goto aY
	}
aZ:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+40))
	T = fK - fL
	dj = aH + T
	if bt-8 < dj {
		goto a0
	}
	i = s + q
	F = dj << 1
	if uint32(F) <= 127 {
		goto a1
	}
	if uint32(F) <= 16383 {
		goto a2
	}
	p = base.I64_extend_i32_s(F)
	if uint64(p) <= 72057594037927935 {
		goto a3
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(p)
	bM = base.I32_wrap_i64(p)
	u = 128
	f0 = int32(uint32(bM)>>8) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(f0)
	f1 = int32(uint32(bM)>>15) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(f1)
	f2 = int32(uint32(bM)>>22) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(f2)
	f3 = base.I32_wrap_i64(int64(uint64(p)>>29)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(f3)
	f4 = base.I32_wrap_i64(int64(uint64(p)>>36)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(f4)
	f5 = base.I32_wrap_i64(int64(uint64(p)>>43)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(f5)
	f6 = base.I32_wrap_i64(int64(uint64(p)>>50)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(f6)
	f7 = base.I32_wrap_i64(int64(uint64(p)>>57)) | u
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f7)
	dv = 9
a4:
	bN = dv
s:
	dw = bN + s
	if aH != 0 {
		goto a5
	}
a6:
	bO = aH + dw
	if 0 < T {
		goto a7
	}
	dx = bO
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cS
	aL = 0
a9:
	e = b + 48 + aL*56
	gb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if gb == 0 {
		goto g
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if g6 != aY {
		goto g
	}
	gc = m.G0
	H = gc - 16
	m.G0 = H
	gd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = gd + (ge + gf)
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dy) <= uint32(bP) {
		goto ba
	}
	gg = Fn21085(m, bP, H)
	a = m.M
	g7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	g8 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g7 + g8
	I = gg + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	dz = base.I32_extend8_s(bQ)
	if dz < 0 {
		goto bb
	}
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dD
	bT = int32(uint32(dz&254) >> (uint(dD) % 32))
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bT
	if uint32(bT+I) <= uint32(dy) {
		goto bd
	}
	dE = 0
be:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dE
bf:
	m.G0 = H + 16
	gj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if gj == 0 {
		goto g
	}
	dF = b + 44
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aM == 0 {
		goto bg
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	g9 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if d7 <= g9 {
		aP = aM
		aQ = dF
		goto h
	}
	aN = aM
bh:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+48))
	if aO != 0 {
		goto bi
	}
	aP = 0
	aQ = aN + 48
h:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e
g:
	if l2 != aL {
		aL = aL + 1
		goto a9
	}
	dS = dx
	goto r
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if cU != 0 {
		goto aP
	}
	goto ad
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	w = s
	x = b
	goto b
aQ:
	if bu != 0 {
		goto bj
	}
	cX = 64
bk:
	X = base.I64_extend_i32_s(cX)
bl:
	if uint64(X) < uint64(base.I64_extend_i32_u(cW)) {
		X = X << 1
		goto bl
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eT = Fn19861(m)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto t
	}
	cY = Fn19865(m, eS, X)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if cY == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(X)
	eW = *(*int32)(unsafe.Add(a, uint32(k)+48))
	v = eW
	goto aR
bj:
	cX = bu
	goto bk
aS:
	dX = 9223372032559808512
	dY = Y & dX
	if dY == b5&dX {
		goto bm
	}
	bv = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c0 + bv
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*uint8)(unsafe.Add(a, uint32(c0+eY))) = uint8(bv)
	eZ = *(*int32)(unsafe.Add(a, uint32(l)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = eZ + e0
	Z = Y >> 32
	if uint64(Z) <= 127 {
		goto bn
	}
	if uint64(Z) <= 16383 {
		goto bo
	}
	e3 = Fn20280(m, at, Z)
	a = m.M
	bw = e3
u:
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c2 = e4 + bw
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c2
	c3 = c2
	dZ = dY
bp:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)))
	au = e5 + c3
	aa = Y - dZ + 2
	if uint64(aa) <= 127 {
		goto bq
	}
	if uint64(aa) <= 16383 {
		goto br
	}
	e8 = Fn20280(m, au, aa)
	a = m.M
	bx = e8
v:
	*(*int64)(unsafe.Add(a, uint32(cZ))) = Y
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e9 + bx
	goto aT
bm:
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c3 = eX
	dZ = b5
	goto bp
bn:
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(Z)
	bw = bv
	goto u
bo:
	c1 = base.I32_wrap_i64(Z)
	e1 = c1 & 127
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(e1)
	e2 = int32(uint32(c1)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(e2)
	bw = 2
	goto u
bq:
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(aa)
	bx = 1
	goto v
br:
	c4 = base.I32_wrap_i64(aa)
	e6 = c4 & 127
	*(*uint8)(unsafe.Add(a, uint32(au)+1)) = uint8(e6)
	e7 = int32(uint32(c4)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(e7)
	bx = 2
	goto v
aU:
	c5 = b + 44
	if v == 0 {
		goto bs
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(v)+32))
	if b6 <= g0 {
		ax = v
		ay = c5
		goto i
	}
	av = v
bt:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+48))
	if aw != 0 {
		goto bu
	}
	ax = 0
	ay = av + 48
i:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = k
	fd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = fd
	goto aV
bs:
	ax = 0
	ay = c5
	goto i
bv:
	ax = aw
	ay = av + 48
	goto i
bu:
	g1 = *(*int64)(unsafe.Add(a, uint32(aw)+32))
	if g1 < b6 {
		av = aw
		goto bt
	}
	goto bv
aW:
	t = R
	by = R + 48
bw:
	N = *(*int64)(unsafe.Add(a, uint32(t)+32))
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if N != g2 {
		goto bx
	}
by:
	fs = *(*int32)(unsafe.Add(a, uint32(t)+44))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fu = Fn21091(m, fs, ft, t+40, t+32)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	b8 = *(*int64)(unsafe.Add(a, uint32(t)+32))
	if b8 < 0 {
		goto bz
	}
	dc = b + 44
	if D == 0 {
		goto bA
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(D)+32))
	if b8 <= g3 {
		aD = D
		aE = dc
		goto j
	}
	aB = D
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+48))
	if aC != 0 {
		goto bC
	}
	aD = 0
	aE = aB + 48
j:
	*(*int32)(unsafe.Add(a, uint32(by))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = t
	fv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = fv
bD:
	fw = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if fw != 0 {
		t = S
		by = S + 48
		goto bw
	}
	E = S
	goto aX
bx:
	n = b + 32
	c6 = b + 24
	b7 = *(*int64)(unsafe.Add(a, uint32(c6)))
	if b7 <= N {
		goto bE
	}
bF:
	goto by
bE:
	d0 = 9223372032559808512
	d1 = N & d0
	if d1 == b7&d0 {
		goto bG
	}
	bz = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c7 + bz
	fg = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*uint8)(unsafe.Add(a, uint32(c7+fg))) = uint8(bz)
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	fi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	az = fh + fi
	ab = N >> 32
	if uint64(ab) <= 127 {
		goto bH
	}
	if uint64(ab) <= 16383 {
		goto bI
	}
	fl = Fn20280(m, az, ab)
	a = m.M
	bA = fl
w:
	fm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c9 = fm + bA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c9
	da = c9
	d2 = d1
bJ:
	fn = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = fn + da
	ac = N - d2 + 2
	if uint64(ac) <= 127 {
		goto bK
	}
	if uint64(ac) <= 16383 {
		goto bL
	}
	fq = Fn20280(m, aA, ac)
	a = m.M
	bB = fq
x:
	*(*int64)(unsafe.Add(a, uint32(c6))) = N
	fr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = fr + bB
	goto bF
bG:
	ff = *(*int32)(unsafe.Add(a, uint32(n)+4))
	da = ff
	d2 = b7
	goto bJ
bH:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(ab)
	bA = bz
	goto w
bI:
	c8 = base.I32_wrap_i64(ab)
	fj = c8 & 127
	*(*uint8)(unsafe.Add(a, uint32(az)+1)) = uint8(fj)
	fk = int32(uint32(c8)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(fk)
	bA = 2
	goto w
bK:
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ac)
	bB = 1
	goto x
bL:
	db = base.I32_wrap_i64(ac)
	fo = db & 127
	*(*uint8)(unsafe.Add(a, uint32(aA)+1)) = uint8(fo)
	fp = int32(uint32(db)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(fp)
	bB = 2
	goto x
bz:
	S = D
	goto bD
bA:
	aD = 0
	aE = dc
	goto j
bM:
	aD = aC
	aE = aB + 48
	goto j
bC:
	g4 = *(*int64)(unsafe.Add(a, uint32(aC)+32))
	if g4 < b8 {
		aB = aC
		goto bB
	}
	goto bM
aY:
	o = b + 32
	dd = b + 24
	b9 = *(*int64)(unsafe.Add(a, uint32(dd)))
	if b9 <= O {
		goto bN
	}
bO:
	goto aZ
bN:
	d3 = 9223372032559808512
	d4 = O & d3
	if d4 == b9&d3 {
		goto bP
	}
	bC = 1
	de = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = de + bC
	fy = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(de+fy))) = uint8(bC)
	fz = *(*int32)(unsafe.Add(a, uint32(o)))
	fA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = fz + fA
	ad = O >> 32
	if uint64(ad) <= 127 {
		goto bQ
	}
	if uint64(ad) <= 16383 {
		goto bR
	}
	fD = Fn20280(m, aF, ad)
	a = m.M
	bD = fD
y:
	fE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dg = fE + bD
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dg
	dh = dg
	d5 = d4
bS:
	fF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = fF + dh
	ae = O - d5 + 2
	if uint64(ae) <= 127 {
		goto bT
	}
	if uint64(ae) <= 16383 {
		goto bU
	}
	fI = Fn20280(m, aG, ae)
	a = m.M
	bE = fI
z:
	*(*int64)(unsafe.Add(a, uint32(dd))) = O
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = fJ + bE
	goto bO
bP:
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dh = fx
	d5 = b9
	goto bS
bQ:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(ad)
	bD = bC
	goto y
bR:
	df = base.I32_wrap_i64(ad)
	fB = df & 127
	*(*uint8)(unsafe.Add(a, uint32(aF)+1)) = uint8(fB)
	fC = int32(uint32(df)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(fC)
	bD = 2
	goto y
bT:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(ae)
	bE = 1
	goto z
bU:
	di = base.I32_wrap_i64(ae)
	fG = di & 127
	*(*uint8)(unsafe.Add(a, uint32(aG)+1)) = uint8(fG)
	fH = int32(uint32(di)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(fH)
	bE = 2
	goto z
a0:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if fM != 0 {
		w = s
		x = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	fN = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fN
	Fn21031(m, dk, 9280574, b+16)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	w = s
	x = b
	goto b
a1:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(F)
	bN = 1
	goto s
a2:
	fP = F & 126
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(fP)
	fQ = int32(uint32(F)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fQ)
	bN = 2
	goto s
a3:
	fR = m.G0
	U = fR - 16
	ca = p
	V = 1
	bF = U + 3
	aI = 0
bV:
	fS = base.I32_wrap_i64(ca) | 128
	*(*uint8)(unsafe.Add(a, uint32(aI+(U+6)))) = uint8(fS)
	bG = 1
	bH = aI + bG
	d6 = int64(uint64(ca) >> 7)
	if d6 != 0 {
		ca = d6
		V = V + bG
		bF = bF + bG
		aI = bH
		goto bV
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	fU = fT & 127
	*(*uint8)(unsafe.Add(a, uint32(U)+6)) = uint8(fU)
	dl = V & 3
	dm = 0
	if 4 <= uint32(V) {
		goto bW
	}
	dr = aI
	ds = dm
bX:
	bJ = i + ds
	bK = U + 6 + dr
	dt = dl
bY:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(fZ)
	bL = 1
	du = dt - bL
	if du != 0 {
		bJ = bJ + bL
		bK = bK - bL
		dt = du
		goto bY
	}
bZ:
	dv = bH
	goto a4
bW:
	G = bF
	bI = dm
b0:
	aJ = i + bI
	dn = 3
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(G+dn))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(fV)
	do = 1
	dp = 2
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(G+dp))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+do))) = uint8(fW)
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(G+do))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dp))) = uint8(fX)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dn))) = uint8(fY)
	dq = 4
	aK = bI + dq
	if V&-4 != aK {
		G = G - dq
		bI = aK
		goto b0
	}
	if dl == 0 {
		goto bZ
	}
	dr = aK ^ -1 + bH
	ds = aK
	goto bX
a5:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, dw+q, f8, aH)
	goto a6
a7:
	if T != 0 {
		goto b1
	}
b2:
	dx = bO + T
	goto a8
b1:
	f9 = *(*int32)(unsafe.Add(a, uint32(E)+44))
	ga = *(*int32)(unsafe.Add(a, uint32(E)+40))
	base.MemoryCopy(m, bO+q, f9+ga, T)
	goto b2
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	goto bf
bb:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(I)+1)))
	dB = dA & 255
	if 0 <= dA {
		goto b3
	}
	dC = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if 0 <= dC {
		goto b4
	}
	gh = Fn21085(m, I, H+8)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bR = gi & 2147483647
	bS = gh
A:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bS
	bT = int32(uint32(bR) >> 1)
	goto bc
b3:
	bR = bQ<<7&16256 | dB
	bS = 2
	goto A
b4:
	bR = dB<<7&16256 | bQ<<14&2080768 | dC
	bS = 3
	goto A
bd:
	dE = I
	goto be
bg:
	aP = 0
	aQ = dF
	goto h
b5:
	aP = aO
	aQ = aN + 48
	goto h
bi:
	ha = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if ha < d7 {
		aN = aO
		goto bh
	}
	goto b5
aA:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, s+q, gm, dG)
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto aH
aD:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(K)+1)))
	dM = dL & 255
	if 0 <= dL {
		goto b6
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if 0 <= dN {
		goto b7
	}
	gr = Fn21085(m, K, J+8)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bW = gs & 2147483647
	bX = gr
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bX
	bY = int32(uint32(bW) >> 1)
	goto aE
b6:
	bW = bV<<7&16256 | dM
	bX = 2
	goto B
b7:
	bW = dM<<7&16256 | bV<<14&2080768 | dN
	bX = 3
	goto B
aF:
	dP = K
	goto aG
aI:
	aT = 0
	aU = dR
	goto e
b8:
	aT = aS
	aU = aR + 48
	goto e
aK:
	he = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	if he < d8 {
		aR = aS
		goto aJ
	}
	goto b8
ae:
	gv = *(*int32)(unsafe.Add(a, _consts[91]))
	if gv != 0 {
		goto b9
	}
ca:
	gD = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[gD].(func(*base.Module, int32))(m, b1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto af
b9:
	gw = *(*int32)(unsafe.Add(a, _consts[96]))
	gx = m.T0[gw].(func(*base.Module, int32) int32)(m, b1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = 25702016
	gA = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = gA - gx
	gB = 25702052
	gC = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = gC - 1
	goto ca
ag:
	gF = *(*int32)(unsafe.Add(a, _consts[91]))
	if gF != 0 {
		goto cb
	}
cc:
	gN = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[gN].(func(*base.Module, int32))(m, b2)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto ah
cb:
	gG = *(*int32)(unsafe.Add(a, _consts[96]))
	gH = m.T0[gG].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = 25702016
	gK = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = gK - gH
	gL = 25702052
	gM = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = gM - 1
	goto cc
}
func Fn23130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, bG, c, az, bH, Q, aA, aB, aC, aD, bI, aE, aF, E, aG, bJ int32
	var aH, bK, bL, aI, aJ, bM, aK, aL, F, aM, bN, aN, bO, bP, aO, aP int32
	var bQ, n, bR, R, aQ, bS, aR, S, aS, aT, o, T, aU, U, bT, G int32
	var bU, V, W, bV, v, aV, X, aW, bW, Y, H, Z, aX, aY, aZ, s int32
	var bX, a0, aa, bY, w, bZ, ab, ac, a1, a2, ad, a3, ae, a4, a5, a6 int32
	var a7, a8, x, a9, ba, b0, bb, af, ag, b1, b2, b3, bc, f, I, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, g int32
	var bd, ah, be, bf, y, l, ck, bg, z, cl, cm, cn, co, A, b, bh int32
	var ai, k, cp, aj, bi, cq, bj, t, bk, J, i, cr, cs, ct, cu, cv int32
	var cw, bl, cx, d, cy, cz, cA, cB, cC, ak, cD, cE, cF, p, al, bm int32
	var am, cG, K, cH, an, ao, cI, B, bn, ap, bo, cJ, aq, L, ar, bp int32
	var bq, br, u, cK, bs, as, cL, C, cM, at, au, bt, bu, av, bv, aw int32
	var bw, bx, by, bz, bA, D, bB, bC, h, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, bD, N, O, bE, j, dj, dk int32
	var dl, dm, dn, do, bF, dp, e, dq, dr, ds, dt, du, ax, dv, dw, dx int32
	var dy, dz, dA, dB, ay, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var q, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, r, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez int64
	_, _, _, _, _, _, _, _, _, _ = bK, bO, b2, cl, ct, cv, dl, dn, dz, dM
	P = 0
	bG = m.G0
	c = bG - 352
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if P < az {
		goto q
	}
	bH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+292)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 23894060
	Q = 0
	aA = 65
	base.MemoryFill(m, c+220, Q, aA)
	base.MemoryFill(m, c+84, Q, aA)
	aB = c + 132
	aC = c + 116
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l2 == Q {
		goto r
	}
	Fn23133(m, c+12, l2, aD, c+152)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+292)))
	if aK&1 != 0 {
		goto s
	}
	aL = aK & 30
t:
	*(*uint16)(unsafe.Add(a, uint32(c)+292)) = uint16(aL)
	F = P
u:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(F+aB))))
	if 0 < aM {
		goto v
	}
w:
	aP = F + 1
	if aP != 16 {
		F = aP
		goto u
	}
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = c + 288
	bR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if R < 0 {
		goto y
	}
	aQ = R >> 5
z:
	if aQ == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if R&2 != 0 {
		goto A
	}
	aR = bS
B:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if uint32((S-65)&65535) < 26 {
		goto C
	}
	if 25 < uint32((S-97)&65535) {
		goto j
	}
	aS = -280
D:
	aT = *(*int32)(unsafe.Add(a, uint32(aS+bQ+S<<2)))
	if aT == 0 {
		goto j
	}
	o = aT
E:
	T = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	if aU&1 != 0 {
		goto F
	}
	U = 0
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if T < U {
		goto G
	}
	G = T >> 5
H:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	V = base.I32_extend16_s(aU)
	if V&2 != 0 {
		goto I
	}
	W = bU
J:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V < 0 {
		goto K
	}
	v = V >> 5
L:
	aV = 0
	if aV < v {
		goto M
	}
	X = aV
N:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if aW&1 != 0 {
		x = 255
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = base.I32_extend16_s(aW)
	if Y < 0 {
		goto O
	}
	H = Y >> 5
P:
	if U < H {
		goto Q
	}
	Z = H
R:
	aX = H - Z
	if G < aX {
		goto S
	}
	aY = aX
T:
	aZ = 0
	if aZ <= G {
		goto U
	}
	s = aZ
V:
	if W == 0 {
		goto W
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a0 = v & (v >> 31) << 1
	aa = W + a0
	if X < 0 {
		goto X
	}
	w = X
Y:
	bZ = base.B2i32(s < w)
	ab = base.B2i32(w < s) - bZ
	if s < w {
		goto Z
	}
	ac = w
aa:
	if ac <= 0 {
		x = ab
		goto e
	}
	if Y&2 != 0 {
		goto ab
	}
	a1 = bX
ac:
	a2 = Z<<1 + a1
	if a2 == aa {
		x = ab
		goto e
	}
	ad = a2
	a3 = ac + 1
	ae = aa
ad:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if a4 == a5 {
		goto ae
	}
	x = int32(uint32(a4-a5)>>15) | 1
e:
	a9 = base.I32_extend8_s(x)
af:
	ba = a9
ag:
	if ba == 0 {
		goto ah
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)+140))
	if bb != 0 {
		o = bb
		goto E
	}
j:
	af = 0
ai:
	if af == 0 {
		goto l
	}
	ag = 0
	if base.B2i32(l3 == ag)&base.B2i32(l2 != ag) == ag {
		goto aj
	}
ak:
	b2 = Fn26653(m, l4, af)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = c + 152
	I = c + 4
	if I != 0 {
		goto al
	}
am:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+116)))
	if b4 != 0 {
		g = 0
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+117)))
	if b5 != 0 {
		g = 1
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+118)))
	if b6 != 0 {
		g = 2
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+119)))
	if b7 != 0 {
		g = 3
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	if b8 != 0 {
		g = 4
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+121)))
	if b9 != 0 {
		g = 5
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+122)))
	if ca != 0 {
		g = 6
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+123)))
	if cb != 0 {
		g = 7
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if cc != 0 {
		g = 8
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+125)))
	if cd != 0 {
		g = 9
		goto c
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+126)))
	if ce != 0 {
		g = 10
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+127)))
	if cf != 0 {
		g = 11
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	if cg != 0 {
		g = 12
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+129)))
	if ch != 0 {
		g = 13
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f)+130)))
	if ci != 0 {
		g = 14
		goto c
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+131)))
	if cj == 0 {
		goto an
	}
	g = 15
c:
	bd = c + 252
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g+bd))))
	if uint32(ah-65) < 26 {
		goto ao
	}
	if 25 < uint32(ah-97) {
		goto ap
	}
	be = -280
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(be+bc+ah&65535<<2)))
	if bf != 0 {
		goto ar
	}
as:
	z = 0
k:
	if z != 0 {
		goto at
	}
	A = bc
au:
	b = c + 152
	bh = 0
	ai = base.B2i32(l2 != bh)
	k = c + 288
	cp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if aj < bh {
		goto av
	}
	bi = aj >> 5
aw:
	if bi == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	if aj&2 != 0 {
		goto ax
	}
	bj = cq
ay:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if uint32((t-65)&65535) < 26 {
		goto az
	}
	if 26 <= uint32((t-97)&65535) {
		goto m
	}
	bk = -280
aA:
	J = *(*int32)(unsafe.Add(a, uint32(bk+A+t<<2)))
	if J == 0 {
		goto aB
	}
	if J != 0 {
		goto aC
	}
aD:
	N = 0
aE:
	if N == 0 {
		goto aF
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(A)+212)))
	if dy == 0 {
		goto d
	}
	dz = Fn26653(m, N+72, l1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(N)+136)) = uint8(ai)
d:
	dM = Fn26647(m, c+288)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
aG:
	m.G0 = c + 352
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = az
	goto aG
r:
	Fn23133(m, c+12, l1, aD, c+152)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+292)))
	if aE&1 != 0 {
		goto aH
	}
	aF = aE & 30
aI:
	*(*uint16)(unsafe.Add(a, uint32(c)+292)) = uint16(aF)
	E = P
aJ:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(E+aB))))
	if 0 < aG {
		goto aK
	}
aL:
	aJ = E + 1
	if aJ != 16 {
		E = aJ
		goto aJ
	}
	goto x
a:
	return
aH:
	aF = 2
	goto aI
aK:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(aC+E))))
	aH = aG
aM:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bJ)
	bK = Fn26628(m, c+288, c+4, 0, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aI = aH - 1
	if aI != 0 {
		aH = aI
		goto aM
	}
	goto aL
s:
	aL = 2
	goto t
v:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(aC+F))))
	aN = aM
aN:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bN)
	bO = Fn26628(m, c+288, c+4, 0, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aO = aN - 1
	if aO != 0 {
		aN = aO
		goto aN
	}
	goto w
y:
	aQ = bR
	goto z
A:
	aR = c + 294
	goto B
C:
	aS = -256
	goto D
F:
	ba = (T ^ -1) & 1
	goto ag
G:
	G = bT
	goto H
I:
	W = o + 10
	goto J
K:
	v = bV
	goto L
M:
	X = v
	goto N
O:
	H = bW
	goto P
Q:
	Z = U
	goto R
S:
	aY = G
	goto T
U:
	s = aY
	goto V
W:
	a9 = base.I32_extend8_s(base.B2i32(s != 0))
	goto af
X:
	bY = Fn26892(m, aa+a0)
	a = m.M
	w = bY
	goto Y
Z:
	ac = s
	goto aa
ab:
	a1 = c + 294
	goto ac
ae:
	a6 = 2
	a7 = 1
	a8 = a3 - a7
	if a7 < a8 {
		ad = ad + a6
		a3 = a8
		ae = ae + a6
		goto ad
	}
	x = ab
	goto e
ah:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+136)))
	*(*uint8)(unsafe.Add(a, uint32(c+11))) = uint8(b0)
	af = o + 72
	goto ai
aj:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if b1 != 0 {
		goto l
	}
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto am
an:
	z = 0
	goto k
ao:
	be = -256
	goto aq
ap:
	z = 0
	goto k
ar:
	y = bf
aO:
	l = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if I != 0 {
		goto aP
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l)+100))
	dX = *(*int64)(unsafe.Add(a, uint32(bd)))
	dY = *(*int64)(unsafe.Add(a, uint32(l+108)))
	dZ = *(*int64)(unsafe.Add(a, uint32(c+260)))
	if dW^dX|(dY^dZ) != 0 {
		goto f
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l)+116))
	d1 = *(*int64)(unsafe.Add(a, uint32(f)+116))
	d2 = *(*int64)(unsafe.Add(a, uint32(l+124)))
	d3 = *(*int64)(unsafe.Add(a, uint32(c+276)))
	if d0^d1|(d2^d3) != 0 {
		goto f
	}
n:
	z = y + 72
	goto k
f:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+140))
	if bg != 0 {
		y = bg
		goto aO
	}
	goto as
aP:
	dO = *(*int64)(unsafe.Add(a, uint32(l)+68))
	dP = *(*int64)(unsafe.Add(a, uint32(f)+68))
	dQ = *(*int64)(unsafe.Add(a, uint32(l+76)))
	dR = *(*int64)(unsafe.Add(a, uint32(c+228)))
	if dO^dP|(dQ^dR) != 0 {
		goto f
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l)+84))
	dT = *(*int64)(unsafe.Add(a, uint32(f)+84))
	dU = *(*int64)(unsafe.Add(a, uint32(l+92)))
	dV = *(*int64)(unsafe.Add(a, uint32(c+244)))
	if dS^dT|(dU^dV) != 0 {
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(y)+136)))
	if ck == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	goto n
at:
	cl = Fn26653(m, l4, z)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	if l2 != 0 {
		goto aQ
	}
aR:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = co
	goto au
aQ:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cn != 0 {
		goto d
	}
	goto aR
aS:
	*(*uint8)(unsafe.Add(a, uint32(i)+136)) = uint8(ai)
	if 97 <= uint32(t) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(A+t<<2-256))) = i
	goto d
g:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	m.T0[dK].(func(*base.Module, int32))(m, i)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto d
o:
	dI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if dI <= 0 {
		goto aS
	}
	goto g
h:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	m.T0[dG].(func(*base.Module, int32))(m, j)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto d
p:
	dB = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < dB {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+136)) = uint8(ai)
	ay = *(*int32)(unsafe.Add(a, uint32(O)+140))
	if ay != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(O)+140)) = j
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65567
	goto d
av:
	bi = cp
	goto aw
ax:
	bj = c + 294
	goto ay
az:
	bk = -256
	goto aA
aB:
	i = Fn25405(m, 144)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if i == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 23894076
	ct = Fn26640(m, i+4, k)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = 0
	cv = Fn26640(m, i+72, l1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = bl
	cx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bl < cx {
		goto g
	}
	d = Fn25405(m, 136)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if d != 0 {
		goto aX
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cC {
		goto g
	}
aY:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ak != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = d
	if d != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto g
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cs {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto d
aX:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = 23894060
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = q
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = ej
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	*(*uint8)(unsafe.Add(a, uint32(d)+132)) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cA <= 0 {
		goto aY
	}
	Fn24872(m, d)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto o
aZ:
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	m.T0[cE].(func(*base.Module, int32))(m, ak)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto a0
aC:
	p = J
a1:
	al = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	if bm&1 != 0 {
		goto a2
	}
	am = 0
	cG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if al < am {
		goto a3
	}
	K = al >> 5
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	an = base.I32_extend16_s(bm)
	if an&2 != 0 {
		goto a5
	}
	ao = cH
a6:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if an < 0 {
		goto a7
	}
	B = an >> 5
a8:
	bn = 0
	if bn < B {
		goto a9
	}
	ap = bn
ba:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bo&1 != 0 {
		D = 255
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = base.I32_extend16_s(bo)
	if aq < 0 {
		goto bb
	}
	L = aq >> 5
bc:
	if am < L {
		goto bd
	}
	ar = L
be:
	bp = L - ar
	if K < bp {
		goto bf
	}
	bq = bp
bg:
	br = 0
	if br <= K {
		goto bh
	}
	u = br
bi:
	if ao == 0 {
		goto bj
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bs = B & (B >> 31) << 1
	as = ao + bs
	if ap < 0 {
		goto bk
	}
	C = ap
bl:
	cM = base.B2i32(u < C)
	at = base.B2i32(C < u) - cM
	if u < C {
		goto bm
	}
	au = C
bn:
	if au <= 0 {
		D = at
		goto i
	}
	if aq&2 != 0 {
		goto bo
	}
	bt = cK
bp:
	bu = ar<<1 + bt
	if bu == as {
		D = at
		goto i
	}
	av = bu
	bv = au + 1
	aw = as
bq:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bw == bx {
		goto br
	}
	D = int32(uint32(bw-bx)>>15) | 1
i:
	bB = base.I32_extend8_s(D)
bs:
	bC = bB
bt:
	if bC != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)+68))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cN != cO {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cP != cQ {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cR != cS {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cT != cU {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cV != cW {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cX != cY {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cZ != c0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c1 != c2 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c3 != c4 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c5 != c6 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c7 != c8 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	da = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c9 != da {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if db != dc {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+56))
	de = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dd != de {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+60))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if df != dg {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)+64))
	di = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dh == di {
		N = p
		goto aE
	}
b:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+140))
	if bD != 0 {
		p = bD
		goto a1
	}
	goto aD
a2:
	bC = (al ^ -1) & 1
	goto bt
a3:
	K = cG
	goto a4
a5:
	ao = p + 10
	goto a6
a7:
	B = cI
	goto a8
a9:
	ap = B
	goto ba
bb:
	L = cJ
	goto bc
bd:
	ar = am
	goto be
bf:
	bq = K
	goto bg
bh:
	u = bq
	goto bi
bj:
	bB = base.I32_extend8_s(base.B2i32(u != 0))
	goto bs
bk:
	cL = Fn26892(m, as+bs)
	a = m.M
	C = cL
	goto bl
bm:
	au = u
	goto bn
bo:
	bt = c + 294
	goto bp
br:
	by = 2
	bz = 1
	bA = bv - bz
	if bz < bA {
		av = av + by
		bv = bA
		aw = aw + by
		goto bq
	}
	D = at
	goto i
aF:
	O = J
bu:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+140))
	if bE != 0 {
		O = bE
		goto bu
	}
	j = Fn25405(m, 144)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if j == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 23894076
	dl = Fn26640(m, j+4, k)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = 0
	dn = Fn26640(m, j+72, l1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = bF
	dp = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bF < dp {
		goto h
	}
	e = Fn25405(m, 136)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if e != 0 {
		goto bw
	}
	du = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < du {
		goto h
	}
bx:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ax != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = e
	if e != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto h
bv:
	dk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < dk {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto d
bw:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = 23894060
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = r
	ek = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = ez
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	*(*uint8)(unsafe.Add(a, uint32(e)+132)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ds <= 0 {
		goto bx
	}
	Fn24872(m, e)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto p
by:
	dv = *(*int32)(unsafe.Add(a, uint32(ax)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	m.T0[dw].(func(*base.Module, int32))(m, ax)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto bz
aU:
	dC = *(*int32)(unsafe.Add(a, uint32(ay)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	m.T0[dD].(func(*base.Module, int32))(m, ay)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto aV
aT:
	*(*int32)(unsafe.Add(a, uint32(A+t<<2-280))) = i
	goto d
}
func Fn23489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	a := m.M
	var Y, cm, d, cn, co, aU, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var aV, cz, cA, cB, p, aW, cC, n, cD, cE, cF, j, cG, aX, cH, cI int32
	var cJ, Z, cK, aY, F, aa, cL, aZ, cM, ab, ac, cN, ad, ae, cO, t int32
	var a0, af, a1, cP, ag, G, a2, a3, ah, a4, a5, a6, q, cQ, a7, ai int32
	var cR, u, cS, aj, ak, a8, a9, al, ba, am, bb, bc, bd, be, bf, v int32
	var bg, bh, an, ao, cT, H, bi, bj, bk, ap, cU, cV, I, w, aq, cW int32
	var ar, x, bl, as, bm, at, bn, J, cX, au, cY, K, cZ, av, aw, c0 int32
	var ax, c1, bo, y, bp, ay, bq, c2, az, L, br, bs, aA, bt, bu, bv int32
	var r, c3, bw, aB, c4, z, c5, aC, aD, bx, by, aE, bz, aF, bA, bB int32
	var bC, bD, bE, A, bF, bG, c6, N, bH, bI, bJ, O, c7, bK, c8, c9 int32
	var da, P, bL, s, db, dc, dd, de, df, bM, Q, dg, aG, dh, di, bN int32
	var dj, dk, dl, dm, dn, do, bO, aH, dp, b, aI, dq, f, dr, ds, dt int32
	var aJ, c, aK, R, du, bP, dv, dw, dx, dy, dz, dA, dB, aL, dC, dD int32
	var dE, dF, bQ, dG, dH, dI, dJ, dK, dL, dM, dN, bR, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, o, e, dZ, h, d0, d1, S, B, aM int32
	var bS, bT, bU, d2, bV, bW, bX, bY, bZ, aN, b0, b1, b2, b3, d3, b4 int32
	var aO, b5, b6, d4, aP, b7, d5, b8, i, l, d6, b9, ca, d7, cb, d8 int32
	var cc, d9, aQ, ea, T, cd, ce, eb, ec int32
	var C, D, E, aR, ed, ee, ef, U, cf, g, aS, eg, cg, ch, aT, eh int64
	var V int64
	var ei, ej, k, ci, cj, ck, W, ek, cl, el, X float64
	_, _, _, _, _, _, _ = cU, dn, dt, dK, dR, dV, d0
	Y = 0
	C = 0
	cm = m.G0
	d = cm - 112
	m.G0 = d
	cn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y < cn {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cs != 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cv = Fn24252(m, ct+76, cu, l4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cv
	cx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cx <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 23905808
	cy = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	aV = *(*int32)(unsafe.Add(a, uint32(d+104)))
	if aV == 0 {
		goto t
	}
	cA = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aV
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cA)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
u:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cB
c:
	m.G0 = d + 112
	return
s:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 23905808
	co = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	aU = *(*int32)(unsafe.Add(a, uint32(d+108)))
	if aU == 0 {
		goto v
	}
	cq = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aU
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
w:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cr
	goto c
v:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cp)
	goto w
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	cC = m.G0
	n = cC - 80
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 23905808
	cD = *(*int32)(unsafe.Add(a, uint32(p)+188))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+aW<<4)))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+192))
	j = n + 16
	cG = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24307284
	aX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aX == 0 {
		goto x
	}
	cI = 168
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aX
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
y:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cJ
	Z = p + 120
	cK = *(*int32)(unsafe.Add(a, uint32(p)+188))
	aY = cK
	F = aW + base.B2i32(cE&-2 == 12)
z:
	aa = aY + F<<4
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cL == 6 {
		ap = Y
		goto j
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if aZ&1 != 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+8)))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ad = base.I32_extend16_s(aZ)
	if ad&2 != 0 {
		goto B
	}
	ae = cN
C:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ad < 0 {
		goto D
	}
	t = ad >> 5
E:
	a0 = 0
	if a0 < t {
		goto F
	}
	af = a0
G:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if a1&1 != 0 {
		v = 255
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ag = base.I32_extend16_s(a1)
	if ag < 0 {
		goto H
	}
	G = ag >> 5
I:
	if ab < G {
		goto J
	}
	a2 = G
K:
	a3 = 0
	if a3 <= ab {
		goto L
	}
	ah = a3
M:
	a4 = G - ah
	if ac < a4 {
		goto N
	}
	a5 = a4
O:
	a6 = 0
	if a6 <= ac {
		goto P
	}
	q = a6
Q:
	if ae == 0 {
		goto R
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	a7 = t & (t >> 31) << 1
	ai = ae + a7
	if af < 0 {
		goto S
	}
	u = af
T:
	cS = base.B2i32(q < u)
	aj = base.B2i32(u < q) - cS
	if q < u {
		goto U
	}
	ak = u
V:
	if ak <= 0 {
		v = aj
		goto d
	}
	if ag&2 != 0 {
		goto W
	}
	a8 = cQ
X:
	a9 = ah<<1 + a8
	if a9 == ai {
		v = aj
		goto d
	}
	al = a9
	ba = ak + 1
	am = ai
Y:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if bb == bc {
		goto Z
	}
	v = int32(uint32(bb-bc)>>15) | 1
d:
	bg = base.I32_extend8_s(v)
aa:
	bh = bg
ab:
	an = F + 1
	if bh == 0 {
		goto ac
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+188))
	cT = *(*int32)(unsafe.Add(a, uint32(ao+an<<4)))
	if cT&-2 == 12 {
		goto ad
	}
	H = an
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(ao+H<<4)+12))
	if H < bi {
		goto af
	}
	bj = H
ag:
	bk = bj + 1
	if bk < cF {
		aY = ao
		F = bk
		goto z
	}
	ap = Y
j:
	cU = Fn26647(m, j)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.G0 = n + 80
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = w + 120
	cW = *(*int32)(unsafe.Add(a, uint32(w)+188))
	ar = ap
	x = cW
ah:
	bl = ar
	as = ar << 4
ai:
	bm = 16
	at = as + bm
	bn = 1
	J = bl + bn
	cX = *(*int32)(unsafe.Add(a, uint32(as+x+bm)))
	switch cX - bn {
	case 0:
		goto aj
	default:
		bl = J
		as = at
		goto ai
	case 3:
		goto ak
	case 4:
		goto al
	}
a:
	return
t:
	cz = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cz)
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = O
	if O <= 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(c7)+244))
	if bK == 0 {
		goto l
	}
	c8 = Fn26376(m, bK, O)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = c8
l:
	da = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if da == 0 {
		goto am
	}
an:
	aG = l2 + 8
	ei = Fn23185(m, aG, l4)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if base.F64_ne(ei, l3) != 0 {
		goto ao
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	dn = Fn23201(m, dm, aG, l2+120, l4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if bO == 0 {
		goto m
	}
	aH = Fn12103(m, bO, 23895640, 23892336, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if aH == 0 {
		goto m
	}
	b = d + 32
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aI)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23908372
	dq = m.G0
	f = dq - 368
	m.G0 = f
	dr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dr {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if ds == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 23895680
	dt = Fn23205(m, f+4)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+280)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = f + 152
	*(*uint8)(unsafe.Add(a, uint32(f)+136)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23911364
	c = f + 288
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aK)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	R = f + 352
	du = 17
	*(*uint8)(unsafe.Add(a, uint32(R)+10)) = uint8(du)
	bP = 0
	*(*uint16)(unsafe.Add(a, uint32(R)+8)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(R))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = 9355702
	Fn23194(m, aG, c, l4)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	Fn23587(m, dw+752, f, l4)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if b != c {
		goto aq
	}
ar:
	dK = Fn23760(m, f)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
n:
	m.G0 = f + 368
	dM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dM {
		goto as
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn24254(m, l0, dT, b)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = Fn23530(m, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto c
x:
	cH = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cH)
	goto y
A:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+124)))
	bh = (cM ^ -1) & 1
	goto ab
B:
	ae = n + 22
	goto C
D:
	t = cO
	goto E
F:
	af = t
	goto G
H:
	G = cP
	goto I
J:
	a2 = ab
	goto K
L:
	ah = a2
	goto M
N:
	a5 = ac
	goto O
P:
	q = a5
	goto Q
R:
	bg = base.I32_extend8_s(base.B2i32(q != 0))
	goto aa
S:
	cR = Fn26892(m, ai+a7)
	a = m.M
	u = cR
	goto T
U:
	ak = q
	goto V
W:
	a8 = p + 126
	goto X
Z:
	bd = 2
	be = 1
	bf = ba - be
	if be < bf {
		al = al + bd
		ba = bf
		am = am + bd
		goto Y
	}
	v = aj
	goto d
ac:
	ap = an
	goto j
ad:
	H = F + 2
	goto ae
af:
	bj = bi
	goto ag
o:
	O = bJ
	goto k
ak:
	bJ = -1
	goto o
aj:
	O = 0
	goto k
al:
	au = at + x
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(au+10))))
	if 1 < uint32(cY) {
		N = x
		goto p
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if uint32(K) < 32 {
		N = x
		goto p
	}
	if K&1 != 0 {
		goto at
	}
	av = *(*int32)(unsafe.Add(a, uint32(au+20)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(au+24))))
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if K&2 != 0 {
		goto au
	}
	ax = c0
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bo = base.I32_extend16_s(K)
	if bo < 0 {
		goto aw
	}
	y = bo >> 5
ax:
	bp = 0
	if bp < y {
		goto ay
	}
	ay = bp
az:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if bq&1 != 0 {
		A = 255
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	az = base.I32_extend16_s(bq)
	if az < 0 {
		goto aA
	}
	L = az >> 5
aB:
	if av < L {
		goto aC
	}
	br = L
aD:
	bs = 0
	if bs <= av {
		goto aE
	}
	aA = bs
aF:
	bt = L - aA
	if aw < bt {
		goto aG
	}
	bu = bt
aH:
	bv = 0
	if bv <= aw {
		goto aI
	}
	r = bv
aJ:
	if ax == 0 {
		goto aK
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bw = y & (y >> 31) << 1
	aB = ax + bw
	if ay < 0 {
		goto aL
	}
	z = ay
aM:
	c5 = base.B2i32(r < z)
	aC = base.B2i32(z < r) - c5
	if r < z {
		goto aN
	}
	aD = z
aO:
	if aD <= 0 {
		A = aC
		goto e
	}
	if az&2 != 0 {
		goto aP
	}
	bx = c3
aQ:
	by = aA<<1 + bx
	if by == aB {
		A = aC
		goto e
	}
	aE = by
	bz = aD + 1
	aF = aB
aR:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if bA == bB {
		goto aS
	}
	A = int32(uint32(bA-bB)>>15) | 1
e:
	bF = base.I32_extend8_s(A)
aT:
	bG = bF
aU:
	if bG == 0 {
		bJ = J
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+188))
	N = c6
p:
	bH = *(*int32)(unsafe.Add(a, uint32(at+N+12)))
	if J < bH {
		goto aV
	}
	bI = J
aW:
	ar = bI
	x = N
	goto ah
at:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+124)))
	bG = (cZ ^ -1) & 1
	goto aU
au:
	ax = I + 6
	goto av
aw:
	y = c1
	goto ax
ay:
	ay = y
	goto az
aA:
	L = c2
	goto aB
aC:
	br = av
	goto aD
aE:
	aA = br
	goto aF
aG:
	bu = aw
	goto aH
aI:
	r = bu
	goto aJ
aK:
	bF = base.I32_extend8_s(base.B2i32(r != 0))
	goto aT
aL:
	c4 = Fn26892(m, aB+bw)
	a = m.M
	z = c4
	goto aM
aN:
	aD = r
	goto aO
aP:
	bx = w + 126
	goto aQ
aS:
	bC = 2
	bD = 1
	bE = bz - bD
	if bD < bE {
		aE = aE + bC
		bz = bE
		aF = aF + bC
		goto aR
	}
	A = aC
	goto e
aV:
	bI = bH
	goto aW
am:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(P)+236))
	if bL != 0 {
		Q = bL
		goto f
	}
	s = Fn23918(m, P+76, l4)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+236)) = s
	dc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dc {
		goto aX
	}
	if s != 0 {
		Q = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Q = 0
f:
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+184)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = Q
	goto an
aX:
	if s != 0 {
		goto aY
	}
aZ:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(P)+236)) = bM
	Q = bM
	goto f
aY:
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	m.T0[de].(func(*base.Module, int32))(m, s)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aZ
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 23905808
	di = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	bN = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if bN == 0 {
		goto a0
	}
	dk = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bN
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dk)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
a1:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dl
	goto c
a0:
	dj = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dj)
	goto a1
m:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dY = m.G0
	o = dY - 80
	m.G0 = o
	e = o + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 23927948
	*(*int32)(unsafe.Add(a, uint32(e))) = 23927916
	dZ = m.G0
	h = dZ - 48
	m.G0 = h
	k = base.F64_abs(l3)
	if base.F64_eq(base.F64_trunc(k), k) != 0 {
		l = 0
		g = C
		goto b
	}
	ci = base.F64_mul(k, float64(10))
	if base.F64_eq(base.F64_trunc(ci), ci) != 0 {
		i = 1
		goto g
	}
	cj = base.F64_mul(k, float64(100))
	if base.F64_eq(base.F64_trunc(cj), cj) != 0 {
		i = 2
		goto g
	}
	ck = base.F64_mul(k, float64(1000))
	if base.F64_eq(base.F64_trunc(ck), ck) != 0 {
		i = 3
		goto g
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(h)+38)) = U
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = U
	*(*float64)(unsafe.Add(a, uint32(h))) = k
	d0 = Fn27917(m, h+16, 30, 8875518, h)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	S = h + 34
q:
	B = S + 1
	aM = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	bS = aM & 255
	if bS == 32 {
		S = B
		goto q
	}
	if 4294967290 < uint32(aM-14) {
		S = B
		goto q
	}
	bT = 1
	switch bS - 43 {
	case 0:
		bU = bT
		goto r
	default:
	case 2:
		goto a2
	}
	bV = B - 1
	bW = aM
	bX = bT
a3:
	bY = 0
	bZ = bW - 48
	if uint32(bZ) <= 9 {
		goto a4
	}
	aO = bY
a5:
	if bX != 0 {
		goto a6
	}
	b5 = aO
a7:
	b6 = 15
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if d4 == 48 {
		goto a8
	}
	b8 = b6
a9:
	i = b8 - b5
g:
	if base.F64_eq(base.F64_trunc(l3), l3) != 0 {
		l = i
		g = C
		goto b
	}
	if i == 0 {
		l = i
		g = C
		goto b
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l3)&9223372036854775807) {
		l = i
		g = C
		goto b
	}
	if base.F64_eq(l3, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		l = i
		g = C
		goto b
	}
	W = base.F64_sub(k, base.F64_floor(k))
	switch i - 1 {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2:
		goto bc
	default:
	}
	ek = Fn27848(m, float64(10), base.F64_convert_i32_s(i))
	a = m.M
	cl = base.F64_floor(base.F64_add(base.F64_mul(W, ek), float64(0.5)))
	if base.F64_ge(cl, float64(9.223372036854776e+18)) != 0 {
		goto bd
	}
	cf = base.I64_trunc_sat_f64_s(cl)
be:
	l = i
	g = cf
b:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = k
	d6 = base.F64_lt(l3, float64(0))
	*(*uint8)(unsafe.Add(a, uint32(e)+53)) = uint8(d6)
	*(*uint8)(unsafe.Add(a, uint32(e)+54)) = uint8(base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807)))
	el = *(*float64)(unsafe.Add(a, uint32(e)+8))
	b9 = base.F64_eq(base.F64_abs(el), math.Float64frombits(uint64(0x7ff0000000000000)))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ca
	*(*uint8)(unsafe.Add(a, uint32(e)+55)) = uint8(b9)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if (b9|d7)&255 == ca {
		goto bf
	}
bg:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+52)) = uint8(cb)
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cb
	V = aS
h:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = V
	m.G0 = h + 48
	cc = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	if cc == 0 {
		goto bh
	}
	Fn24253(m, l0, cc, o+16)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
bi:
	m.G0 = o + 80
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto n
aq:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dy == 1 {
		goto bj
	}
bk:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if dC == 1 {
		goto bl
	}
	ed = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ed
bm:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dH
	ee = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ee
	ej = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ej
	ef = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	goto ar
bj:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn25407(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(dB)
	goto bk
bl:
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dF
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bQ
	goto bm
as:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 23905808
	dN = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	bR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bR == 0 {
		goto bn
	}
	dP = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bR
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dP)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
bo:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dQ
	dR = Fn23530(m, b)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto c
bn:
	dO = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dO)
	goto bo
r:
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	bV = B
	bW = d2
	bX = bU
	goto a3
a2:
	bU = 0
	goto r
a4:
	aN = bV + 1
	b0 = bZ
	b1 = bY
bp:
	b2 = 10
	b3 = b1*b2 - b0
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	b4 = d3 - 48
	if uint32(b4) < uint32(b2) {
		aN = aN + 1
		b0 = b4
		b1 = b3
		goto bp
	}
	aO = b3
	goto a5
a6:
	b5 = 0 - aO
	goto a7
a8:
	aP = b6
bq:
	b7 = aP - 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+(h+16)))))
	if d5 == 48 {
		aP = b7
		goto bq
	}
	b8 = b7
	goto a9
bc:
	l = 3
	g = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(W, float64(1000)), float64(0.5)))
	goto b
bb:
	l = 2
	g = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(W, float64(100)), float64(0.5)))
	goto b
ba:
	l = 1
	g = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(W, float64(10)), float64(0.5)))
	goto b
bd:
	cf = 9223372036854775807
	goto be
br:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_trunc_sat_f64_s(X)
	d8 = base.F64_eq(X, base.F64_trunc(X))
	*(*uint8)(unsafe.Add(a, uint32(e)+52)) = uint8(d8)
	if g == 0 {
		goto bs
	}
	eg = base.I64_rem_s(g, int64(10))
	if eg != 0 {
		V = g
		goto h
	}
	cg = g
bt:
	ch = 10
	aT = base.I64_div_s(cg, ch)
	eh = base.I64_rem_s(aT, ch)
	if eh == 0 {
		cg = aT
		goto bt
	}
	V = aT
	goto h
bf:
	X = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_gt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto br
	}
	goto bg
bs:
	V = 0
	goto h
bh:
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = 23927632
	d9 = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d9)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	aQ = *(*int32)(unsafe.Add(a, uint32(o+76)))
	if aQ == 0 {
		goto bu
	}
	T = Fn26892(m, aQ)
	a = m.M
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if T <= 1023 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	ce = cd | -32
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aQ
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T + 1
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(o)+76))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eb
	goto bi
bu:
	ea = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ea)
	goto bx
bv:
	ce = cd&31 | T<<5
	goto bw
}
func Fn24600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, dE, b, dF, dG, dH, dI, dJ, A, bu, dK, bv, B, bw, av, dL int32
	var dM, aa, dN, bx, aw, dO, dP, C, ab, by, ax, bz, dQ, bA, dR, dS int32
	var bB, bC, e, bD, bE, g, ay, dT, i, dU, dV, bF, bG, ac, az, bH int32
	var dW, aA, ad, bI, bJ, aB, bK, ae, dX, bL, bM, bN, bO, dY, aC, aD int32
	var dZ, d0, d1, d2, aE, q, d3, r, aF, d4, bP, aG, bQ, bR, d5, d6 int32
	var d7, d8, d9, s, ea, bS, eb, aH, bT, bU, bV, ec, ed, bW, ee, t int32
	var ef, eg, eh, aI, ei, ej, ek, el, em, en, aJ, eo, ep, eq, er, es int32
	var f, et, o, eu, af, ev, ew, ex, ey, ez, u, ag, bX, eA, eB, eC int32
	var aK, eD, eE, eF, eG, eH, eI, bY, eJ, eK, eL, bZ, eM, b0, b1, eN int32
	var eO, b2, aL, b3, eP, aM, ah, aN, b4, ai, eQ, b5, b6, b7, b8, eR int32
	var aO, aP, d, eS, b9, ca, cb, v, cc, eT, aQ, aj, aR, cd, D, eU int32
	var ce, eV, aS, aT, cf, cg, aU, ch, aV, ci, cj, ck, cl, cm, E, cn int32
	var w, co, eW, aW, ak, aX, cp, F, eX, cq, eY, aY, aZ, cr, cs, a0 int32
	var ct, a1, cu, cv, cw, cx, cy, G, cz, x, cA, eZ, a2, al, a3, cB int32
	var H, e0, cC, e1, a4, a5, cD, cE, a6, cF, a7, cG, cH, cI, cJ, cK int32
	var I, j, cL, a8, cM, cN, y, cO, e2, a9, am, cP, cQ, ba, cR, J int32
	var e3, cS, e4, bb, bc, cT, cU, bd, cV, be, cW, cX, cY, cZ, c0, K int32
	var c1, e5, c2, c3, c4, c5, an, c6, z, c7, e6, bf, ao, c8, c9, bg int32
	var da, L, e7, db, e8, bh, bi, dc, dd, bj, de, bk, df, dg, dh, di int32
	var dj, N, O, e9, fa, P, fb, fc, fd, dk, fe, Q, ff, fg, fh, R int32
	var fi, fj, fk, fl, fm, fn, fo, fp, S, fq, fr, T, fs, ft, fu, dl int32
	var fv, U, fw, fx, fy, V, fz, fA, fB, fC, fD, dm, fE, fF, fG, fH int32
	var fI, fJ, dn, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, k int32
	var do, dp, bl, fW, W, dq, ap, dr, fX, ds, dt, du, c, l, n, dv int32
	var aq, fY, bm, fZ, f0, f1, f2, f3, f4, f5, bn, f6, f7, f8, f9, ga int32
	var ar, dw, dx, bo, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, h int32
	var gm, gn, X, p, bp, gp, dy, Y, dz, bq, gq, gr, as, gs, br, gt int32
	var gu, Z, at, dA, bs, dB, gv, dC, gw, gx, dD, bt, gy, gz int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ef, ej, eE, eN, fb, ff, fi, fs, fw, fz, f1, f7, gm, gy
	au = 0
	dE = m.G0
	b = dE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	dF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if au < dF {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l3)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
	m.T0[dH].(func(*base.Module, int32, int32, int32))(m, b+100, l3, l4)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dJ {
		goto d
	}
	A = b + 100
	bu = 0
	dK = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if dK <= bu {
		bC = bu
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if bv != 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = 0
	aw = *(*int32)(unsafe.Add(a, uint32(dN+bx)))
	if bx <= aw {
		goto J
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	C = aa
	ab = dP + aw&2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = ab
	by = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if by != 0 {
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+0)))
	bB = dS
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bB
	bC = 1
H:
	if bC == 0 {
		goto d
	}
	e = l0 + 172
	bD = l0 + 220
	bE = l0 + 4
	g = au
	ay = au
M:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	i = Fn26638(m, b+36, dT, -1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bF = int32(*(*int16)(unsafe.Add(a, uint32(b)+40)))
	if bF < 0 {
		goto N
	}
	bG = bF >> 5
O:
	ac = 8
	az = bG - ac
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if bH&1 != 0 {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = base.I32_extend16_s(bH)
	if aA < 0 {
		goto Q
	}
	ad = aA >> 5
R:
	if az < ad {
		goto S
	}
	bI = ad
T:
	bJ = 0
	if bJ <= az {
		goto U
	}
	aB = bJ
V:
	bK = ad - aB
	if ac < bK {
		goto W
	}
	ae = bK
X:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bL = 23936528
	if ac != ae {
		goto Y
	}
	bM = 1
	if ae == 0 {
		aC = bM
		goto o
	}
	if aA&2 != 0 {
		goto Z
	}
	bN = dX
aa:
	bO = aB<<1 + bN
	if bO == bL {
		aC = bM
		goto o
	}
	dY = Fn26903(m, bO, bL, ae)
	a = m.M
	aC = base.B2i32(dY == 0)
o:
	aD = aC
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23936528
	if aD != 0 {
		h = g
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		goto ab
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	eJ = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eJ)
	eK = Fn26628(m, l1, b+16, 0, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bZ = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(b)+40)))
	if b0 < bZ {
		goto ac
	}
	b1 = b0 >> 5
ad:
	eN = Fn26686(m, eK, i, bZ, b1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b2 = 0
	aL = 14
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if b3&1 != 0 {
		goto ae
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = base.I32_extend16_s(b3)
	if aM < 0 {
		goto af
	}
	ah = aM >> 5
ag:
	if b2 < ah {
		goto ah
	}
	aN = ah
ai:
	b4 = ah - aN
	if aL < b4 {
		goto aj
	}
	ai = b4
ak:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b5 = 23936544
	if aL != ai {
		goto al
	}
	b6 = 1
	if ai == 0 {
		aO = b6
		goto q
	}
	if aM&2 != 0 {
		goto am
	}
	b7 = eQ
an:
	b8 = aN<<1 + b7
	if b8 == b5 {
		aO = b6
		goto q
	}
	eR = Fn26903(m, b8, b5, ai)
	a = m.M
	aO = base.B2i32(eR == 0)
q:
	aP = aO
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23936544
	if bY < 0 {
		goto ao
	}
	d = bY >> 5
ap:
	if aP == 0 {
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if b9 < 0 {
		goto aq
	}
	ca = b9 >> 5
ar:
	if ca == 14 {
		j = 14
		goto l
	}
	cb = 14
	v = 8
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if cc&1 != 0 {
		E = 255
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = base.I32_extend16_s(cc)
	if aQ < 0 {
		goto as
	}
	aj = aQ >> 5
at:
	if cb < aj {
		goto au
	}
	aR = aj
av:
	cd = aj - aR
	if v < cd {
		goto aw
	}
	D = cd
ax:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = 23936576
	eV = base.B2i32(D < v)
	aS = base.B2i32(v < D) - eV
	if D < v {
		goto ay
	}
	aT = v
az:
	if aT <= 0 {
		E = aS
		goto e
	}
	if aQ&2 != 0 {
		goto aA
	}
	cf = eU
aB:
	cg = aR<<1 + cf
	if cg == ce {
		E = aS
		goto e
	}
	aU = cg
	ch = aT + 1
	aV = ce
aC:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if ci == cj {
		goto aD
	}
	E = int32(uint32(ci-cj)>>15) | 1
e:
	if base.I32_extend8_s(E) == 0 {
		j = 22
		goto l
	}
	cn = 14
	w = 6
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if co&1 != 0 {
		G = 255
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = base.I32_extend16_s(co)
	if aW < 0 {
		goto aE
	}
	ak = aW >> 5
aF:
	if cn < ak {
		goto aG
	}
	aX = ak
aH:
	cp = ak - aX
	if w < cp {
		goto aI
	}
	F = cp
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cq = 23936592
	eY = base.B2i32(F < w)
	aY = base.B2i32(w < F) - eY
	if F < w {
		goto aK
	}
	aZ = w
aL:
	if aZ <= 0 {
		G = aY
		goto f
	}
	if aW&2 != 0 {
		goto aM
	}
	cr = eX
aN:
	cs = aX<<1 + cr
	if cs == cq {
		G = aY
		goto f
	}
	a0 = cs
	ct = aZ + 1
	a1 = cq
aO:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if cu == cv {
		goto aP
	}
	G = int32(uint32(cu-cv)>>15) | 1
f:
	if base.I32_extend8_s(G) == 0 {
		j = 20
		goto l
	}
	cz = 14
	x = 9
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if cA&1 != 0 {
		I = 255
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = base.I32_extend16_s(cA)
	if a2 < 0 {
		goto aQ
	}
	al = a2 >> 5
aR:
	if cz < al {
		goto aS
	}
	a3 = al
aT:
	cB = al - a3
	if x < cB {
		goto aU
	}
	H = cB
aV:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cC = 23936608
	e1 = base.B2i32(H < x)
	a4 = base.B2i32(x < H) - e1
	if H < x {
		goto aW
	}
	a5 = x
aX:
	if a5 <= 0 {
		I = a4
		goto g
	}
	if a2&2 != 0 {
		goto aY
	}
	cD = e0
aZ:
	cE = a3<<1 + cD
	if cE == cC {
		I = a4
		goto g
	}
	a6 = cE
	cF = a5 + 1
	a7 = cC
a0:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if cG == cH {
		goto a1
	}
	I = int32(uint32(cG-cH)>>15) | 1
g:
	if base.I32_extend8_s(I) != 0 {
		goto s
	}
	j = 23
l:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	cM = a8 >> 5
	if a8 < 0 {
		goto a2
	}
	cN = cM
a3:
	if j != cN {
		goto a4
	}
	c2 = cL
	c3 = a8
	c4 = cM
	c5 = 0
a5:
	an = c5 + j
	if c3 < 0 {
		goto a6
	}
	c6 = c4
a7:
	if an == c6 {
		goto k
	}
	z = 12
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if c7&1 != 0 {
		N = 255
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = base.I32_extend16_s(c7)
	if bf < 0 {
		goto a8
	}
	ao = bf >> 5
a9:
	if an < ao {
		goto ba
	}
	c8 = ao
bb:
	c9 = 0
	if c9 <= an {
		goto bc
	}
	bg = c9
bd:
	da = ao - bg
	if z < da {
		goto be
	}
	L = da
bf:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = 23936640
	e8 = base.B2i32(L < z)
	bh = base.B2i32(z < L) - e8
	if L < z {
		goto bg
	}
	bi = z
bh:
	if bi <= 0 {
		N = bh
		goto h
	}
	if bf&2 != 0 {
		goto bi
	}
	dc = e7
bj:
	dd = bg<<1 + dc
	if dd == db {
		N = bh
		goto h
	}
	bj = dd
	de = bi + 1
	bk = db
bk:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if df == dg {
		goto bl
	}
	N = int32(uint32(df-dg)>>15) | 1
h:
	if base.I32_extend8_s(N) == 0 {
		goto k
	}
s:
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d != 0 {
		goto t
	}
	if O&1 == 0 {
		goto t
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if e9&1 != 0 {
		goto bm
	}
bn:
	P = 0
	fb = Fn26644(m, l1, P, P, P, P, P)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	h = g
b:
	gm = Fn26647(m, i)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	X = b + 100
	p = ay + 1
	bp = 0
	if p < bp {
		bt = bp
		goto u
	}
	gp = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if gp <= p {
		bt = bp
		goto u
	}
	dy = *(*int32)(unsafe.Add(a, uint32(X)))
	if dy != 0 {
		goto bo
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	br = *(*int32)(unsafe.Add(a, uint32(gs+p<<2)))
	if 0 <= br {
		goto bp
	}
	gu = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Z = as
	at = gu + br&2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = at
	dA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if dA != 0 {
		goto bq
	}
	gw = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+p<<2)))
	dD = gx
br:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = dD
	bt = 1
u:
	if bt != 0 {
		g = h
		ay = p
		goto M
	}
d:
	m.G0 = b + 128
	return
a:
	return
I:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(B)+20))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bv+0))))
	if !(av < bw) {
		dM = *(*int32)(unsafe.Add(a, uint32(B)+12))
		C = B
		ab = dM + av - bw
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = B
	ab = dL + av
	goto j
J:
	dO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	C = aa
	ab = dO + aw
	goto j
K:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(by+0))))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if bz <= ax {
		goto bs
	}
	bA = ax
bt:
	bB = bA | 1610612736
	goto L
bs:
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bA = dQ + (ax - bz)
	goto bt
bu:
	gy = Fn26647(m, i)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto d
c:
	goto bu
N:
	bG = dV
	goto O
P:
	aD = 0
	goto p
Q:
	ad = dW
	goto R
S:
	bI = az
	goto T
U:
	aB = bI
	goto V
W:
	ae = ac
	goto X
Y:
	aD = 0
	goto p
Z:
	bN = i + 6
	goto aa
ab:
	if ay == 0 {
		goto bv
	}
	aJ = g
bw:
	eo = *(*int32)(unsafe.Add(a, uint32(l3)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, l3, b+16, l4)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < es {
		goto c
	}
	f = Fn25405(m, 64)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if f != 0 {
		goto bx
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eB {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
v:
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = Fn25405(m, 64)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if aK != 0 {
		goto by
	}
bz:
	Fn26378(m, eC, aK, f, l4)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eH {
		goto c
	}
	h = aJ
	goto b
bv:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aE)
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == d3 {
		goto bA
	}
bB:
	s = Fn25405(m, 56)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if s == 0 {
		goto w
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	eb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bS < eb {
		goto w
	}
	aH = s + 4
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if bT != 0 {
		goto bC
	}
	bU = 15812
bD:
	if bT != 0 {
		goto bE
	}
	bV = 15813
bF:
	Fn26369(m, aH, bU, bV, 0, l4)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l4)))
	if !(0 < ed) {
		*(*int32)(unsafe.Add(a, uint32(s))) = aH
		*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 15796
	}
w:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bW + 1
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ee+bW<<2))) = s
	t = s
x:
	if t == 0 {
		goto bG
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aI = Fn25405(m, 64)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if aI != 0 {
		goto bH
	}
bI:
	Fn26378(m, eh, aI, t, l4)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < em {
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(en)+20)) = 15796
	aJ = t
	goto bw
bA:
	if q == 8 {
		goto bJ
	}
	r = q << 1
bK:
	if r <= 0 {
		t = aE
		goto x
	}
	aF = Fn25405(m, r<<2)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if aF == 0 {
		t = aE
		goto x
	}
	if q <= 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q < bP {
		goto bL
	}
	aG = bP
bM:
	if aG < r {
		goto bN
	}
	bQ = r
bO:
	bR = bQ << 2
	if bR == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, aF, d5, bR)
y:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if d6 != 0 {
		goto bP
	}
bQ:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	goto bB
bJ:
	r = 32
	goto bK
bL:
	aG = q
	goto bM
bN:
	bQ = aG
	goto bO
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn25407(m, d7)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto bQ
bC:
	bU = 15794
	goto bD
bE:
	bV = 15795
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	ef = Fn26647(m, i)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto d
bH:
	ej = Fn26640(m, aI, l1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto bI
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eq
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eu = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(eu)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	af = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if af == 0 {
		goto bR
	}
	if o < -1 {
		goto n
	}
	if 0&base.B2i32(o == -1) != 0 {
		goto n
	}
	if o == -1 {
		goto bS
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(af+o<<1))))
	if ew != 0 {
		goto n
	}
	u = o
	ag = 8
z:
	if u <= 1023 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	bX = ag | -32
bU:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + 1
A:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	goto v
bR:
	ev = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ev)
	goto A
bS:
	if o != -1 {
		u = o
		ag = 8
		goto z
	}
	ey = Fn26892(m, af)
	a = m.M
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	u = ey
	ag = ez
	goto z
n:
	ex = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ex)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto A
bT:
	bX = ag&31 | u<<5
	goto bU
by:
	eE = Fn26640(m, aK, i)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto bz
ac:
	b1 = eM
	goto ad
ae:
	aP = 0
	goto r
af:
	ah = eP
	goto ag
ah:
	aN = b2
	goto ai
aj:
	ai = aL
	goto ak
al:
	aP = 0
	goto r
am:
	b7 = l1 + 6
	goto an
ao:
	d = eI
	goto ap
k:
	fk = *(*int32)(unsafe.Add(a, uint32(bE)))
	fl = Fn26376(m, fk, l1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl == 0 {
		goto bV
	}
bW:
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d != 0 {
		goto B
	}
	if S&1 == 0 {
		goto B
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if fq&1 != 0 {
		goto bX
	}
bY:
	T = 0
	fs = Fn26644(m, l1, T, T, T, T, T)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	h = g
	goto b
aq:
	ca = eS
	goto ar
as:
	aj = eT
	goto at
au:
	aR = cb
	goto av
aw:
	D = v
	goto ax
ay:
	aT = D
	goto az
aA:
	cf = l1 + 6
	goto aB
aD:
	ck = 2
	cl = 1
	cm = ch - cl
	if cl < cm {
		aU = aU + ck
		ch = cm
		aV = aV + ck
		goto aC
	}
	E = aS
	goto e
aE:
	ak = eW
	goto aF
aG:
	aX = cn
	goto aH
aI:
	F = w
	goto aJ
aK:
	aZ = F
	goto aL
aM:
	cr = l1 + 6
	goto aN
aP:
	cw = 2
	cx = 1
	cy = ct - cx
	if cx < cy {
		a0 = a0 + cw
		ct = cy
		a1 = a1 + cw
		goto aO
	}
	G = aY
	goto f
aQ:
	al = eZ
	goto aR
aS:
	a3 = cz
	goto aT
aU:
	H = x
	goto aV
aW:
	a5 = H
	goto aX
aY:
	cD = l1 + 6
	goto aZ
a1:
	cI = 2
	cJ = 1
	cK = cF - cJ
	if cJ < cK {
		a6 = a6 + cI
		cF = cK
		a7 = a7 + cI
		goto a0
	}
	I = a4
	goto g
a2:
	cN = cL
	goto a3
a4:
	y = 7
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if cO&1 != 0 {
		K = 255
		goto i
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = base.I32_extend16_s(cO)
	if a9 < 0 {
		goto bZ
	}
	am = a9 >> 5
b0:
	if j < am {
		goto b1
	}
	cP = am
b2:
	cQ = 0
	if cQ <= j {
		goto b3
	}
	ba = cQ
b4:
	cR = am - ba
	if y < cR {
		goto b5
	}
	J = cR
b6:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cS = 23936626
	e4 = base.B2i32(J < y)
	bb = base.B2i32(y < J) - e4
	if J < y {
		goto b7
	}
	bc = y
b8:
	if bc <= 0 {
		K = bb
		goto i
	}
	if a9&2 != 0 {
		goto b9
	}
	cT = e3
ca:
	cU = ba<<1 + cT
	if cU == cS {
		K = bb
		goto i
	}
	bd = cU
	cV = bc + 1
	be = cS
cb:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if cW == cX {
		goto cc
	}
	K = int32(uint32(cW-cX)>>15) | 1
i:
	if base.I32_extend8_s(K) != 0 {
		goto s
	}
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = e5
	c3 = c1
	c4 = c1 >> 5
	c5 = 7
	goto a5
bZ:
	am = e2
	goto b0
b1:
	cP = j
	goto b2
b3:
	ba = cP
	goto b4
b5:
	J = y
	goto b6
b7:
	bc = J
	goto b8
b9:
	cT = l1 + 6
	goto ca
cc:
	cY = 2
	cZ = 1
	c0 = cV - cZ
	if cZ < c0 {
		bd = bd + cY
		cV = c0
		be = be + cY
		goto cb
	}
	K = bb
	goto i
a6:
	c6 = c2
	goto a7
a8:
	ao = e6
	goto a9
ba:
	c8 = an
	goto bb
bc:
	bg = c8
	goto bd
be:
	L = z
	goto bf
bg:
	bi = L
	goto bh
bi:
	dc = l1 + 6
	goto bj
bl:
	dh = 2
	di = 1
	dj = de - di
	if di < dj {
		bj = bj + dh
		de = dj
		bk = bk + dh
		goto bk
	}
	N = bh
	goto h
t:
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O < 0 {
		goto cd
	}
	dk = O >> 5
ce:
	if uint32(d) < uint32(dk) {
		goto cf
	}
cg:
	R = 0
	fi = Fn26644(m, l1, R, R, R, R, R)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	h = g
	goto b
bm:
	fa = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fa)
	goto bn
cd:
	dk = fd
	goto ce
cf:
	if !(d <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
		fh = O | 65504
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fh)
		goto cg
	}
	fe = O&31 | d<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fe)
	Q = 0
	ff = Fn26644(m, l1, Q, Q, Q, Q, Q)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	h = g
	goto b
ch:
	fB = Fn24599(m, l0, l1, l3, l4)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fD {
		goto c
	}
	if fB == 0 {
		goto ci
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l3)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if fR == 8 {
		goto cj
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l3)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	gg = m.T0[gf].(func(*base.Module, int32) int32)(m, l3)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg != 2 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn24600(m, l0, l1, gi, l3, l4)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gk {
		goto c
	}
C:
	Fn24601(m, l1, d)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	h = g
	goto b
bV:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	fo = Fn26376(m, fn, l1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo == 0 {
		goto ch
	}
	goto bW
B:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S < 0 {
		goto ck
	}
	dl = S >> 5
cl:
	if uint32(d) < uint32(dl) {
		goto cm
	}
cn:
	V = 0
	fz = Fn26644(m, l1, V, V, V, V, V)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	h = g
	goto b
bX:
	fr = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fr)
	goto bY
ck:
	dl = fu
	goto cl
cm:
	if !(d <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
		fy = S | 65504
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fy)
		goto cn
	}
	fv = S&31 | d<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fv)
	U = 0
	fw = Fn26644(m, l1, U, U, U, U, U)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	h = g
	goto b
ci:
	dm = Fn26646(m, l0+376)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if dm != 0 {
		goto D
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fF {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
D:
	Fn27005(m, bD, dm, l4)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fH {
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+28))
	dn = m.T0[fJ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if dn != 0 {
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fL {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
E:
	Fn27005(m, bD, dn, l4)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fN {
		goto c
	}
	Fn24601(m, l1, d)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	h = g
	goto b
cj:
	fT = *(*int32)(unsafe.Add(a, uint32(l3)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+40))
	m.T0[fU].(func(*base.Module, int32, int32, int32))(m, b+16, l3, l4)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	do = k << 6
	if 67108863 < uint32(k) {
		goto co
	}
	dp = do | 4
cp:
	bl = Fn25405(m, dp)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if bl != 0 {
		goto cq
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	fY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aq < fY {
		bm = aq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	bm = aq
F:
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+52))
	f1 = m.T0[f0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, bm, k, l4)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23042(m, bE, l1, f3, l4)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bn = Fn25405(m, 64)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if bn != 0 {
		goto cr
	}
cs:
	Fn26382(m, f5, bn, k, l4)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l4)))
	ar = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ar != 0 {
		goto ct
	}
cu:
	if ga <= 0 {
		goto C
	}
	goto c
co:
	dp = -1
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(bl))) = k
	W = bl + 4
	if k == 0 {
		goto G
	}
	dq = k & 7
	if dq != 0 {
		goto cv
	}
	du = W
cw:
	if uint32((k-1)&67108863) < 7 {
		goto G
	}
	c = du
cx:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(l)
	n = 24307284
	*(*int32)(unsafe.Add(a, uint32(c+448))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = n
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	dv = c + 512
	if dv != W+do {
		c = dv
		goto cx
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	bm = W
	goto F
cv:
	ap = W
	dr = dq
cy:
	fX = 2
	*(*uint16)(unsafe.Add(a, uint32(ap+4))) = uint16(fX)
	*(*int32)(unsafe.Add(a, uint32(ap))) = 24307284
	ds = ap - -64
	dt = dr - 1
	if dt != 0 {
		ap = ds
		dr = dt
		goto cy
	}
	du = ds
	goto cw
cr:
	f7 = Fn26640(m, bn, l1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto cs
ct:
	dw = ar - 4
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx != 0 {
		goto cz
	}
cA:
	Fn24872(m, dw)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto cu
cz:
	bo = dx<<6 + ar + -64
cB:
	gb = Fn26647(m, bo)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if ar != gb {
		bo = bo + -64
		goto cB
	}
	goto cA
bo:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(dy+p<<1))))
	if !(bq < dz) {
		gr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		Z = Y
		at = gr + bq - dz
		goto m
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = Y
	at = gq + bq
	goto m
bp:
	gt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Z = as
	at = gt + br
	goto m
bq:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(dA+p<<1))))
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if dB <= bs {
		goto cC
	}
	dC = bs
cD:
	dD = dC | 1610612736
	goto br
cC:
	gv = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	dC = gv + (bs - dB)
	goto cD
}
func Fn26174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eu, e, bI, ev, n, d, f, ew, bJ, aa, bK, bL, bM, J, aJ, h int32
	var o, s, aK, K, bN, b, bO, aL, bP, k, bQ, bR, p, bS, aM, bT int32
	var bU, bV, bW, ab, bX, bY, ac, aN, bZ, L, b0, b1, aO, q, b2, b3 int32
	var b4, aP, b5, b6, b7, t, aQ, ex, ad, ey, ez, ae, eA, eB, aR, eC int32
	var b8, b9, eD, ca, cb, aS, cc, cd, ce, cf, cg, N, c, ch, eE, af int32
	var ci, cj, ck, u, r, v, aT, eF, ag, eG, eH, ah, eI, eJ, aU, eK int32
	var cl, cm, eL, cn, co, aV, cp, cq, cr, cs, ct, O, w, aW, eM, ai int32
	var eN, eO, aj, eP, eQ, aX, eR, cu, cv, eS, cw, cx, aY, cy, cz, cA int32
	var cB, cC, P, cD, x, aZ, eT, ak, eU, eV, al, eW, eX, a0, eY, cE int32
	var cF, eZ, cG, cH, a1, cI, cJ, cK, cL, cM, Q, y, a2, e0, am, e1 int32
	var e2, an, e3, e4, a3, e5, cN, cO, e6, cP, cQ, a4, cR, cS, cT, cU int32
	var cV, R, z, a5, e7, ao, e8, e9, ap, fa, fb, a6, fc, cW, cX, fd int32
	var cY, cZ, a7, c0, c1, c2, c3, c4, S, A, a8, fe, aq, ff, fg, ar int32
	var fh, fi, a9, fj, c5, c6, fk, c7, c8, ba, c9, da, db, dc, dd, T int32
	var B, bb, fl, as, fm, fn, at, fo, fp, bc, fq, de, df, fr, dg, dh int32
	var bd, di, dj, dk, dl, dm, U, C, be, fs, au, ft, fu, av, fv, fw int32
	var bf, fx, dn, do, fy, dp, dq, bg, dr, ds, dt, du, dv, V, D, bh int32
	var fz, aw, fA, fB, ax, fC, fD, bi, fE, dw, dx, fF, dy, dz, bj, dA int32
	var dB, dC, dD, dE, W, E, bk, fG, ay, fH, fI, az, fJ, fK, bl, fL int32
	var dF, dG, fM, dH, dI, bm, dJ, dK, dL, dM, dN, X, i, g, dO, fN int32
	var aA, dP, dQ, dR, dS, dT, fO, bn, bo, dU, fP, bp, dV, dW, F, bq int32
	var fQ, aB, fR, fS, aC, fT, fU, br, fV, dX, dY, fW, dZ, d0, bs, d1 int32
	var d2, d3, d4, d5, l, Y, d6, bt, bu, d7, fX, d8, d9, ea, bv, bw int32
	var bx, eb, G, aD, fY, ec, fZ, f0, f1, by, ed, ee, j, H, ef, eg int32
	var bz, bA, bB, eh, aE, f2, aF, ei, ej, ek, bC, f3, I, aG, el, em int32
	var bD, en, f4, f5, bE, aH, eo, bF, ep, bG, f6, eq, f7, bH, er, f8 int32
	var f9, es, et, Z, aI int32
	eu = m.G0
	e = eu - 16
	m.G0 = e
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = int32(*(*int8)(unsafe.Add(a, uint32(n)+35)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+80))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bK) < uint32(aa) {
		goto R
	}
	bL = 0
S:
	if bL != 0 {
		goto T
	}
	bM = 0
U:
	J = bJ
	aJ = bM
	h = ev
	o = ew
	s = bK
D:
	if aJ == 0 {
		goto V
	}
	if uint32(h) < uint32(bI) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = J
	Z = h
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = o
	m.G0 = e + 16
	return
R:
	bL = bJ
	goto S
T:
	bM = 1
	goto U
q:
	J = b
	aJ = 0
	h = bO
	o = H
	s = aI
	goto D
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Z = h
	goto p
E:
	aL = 0
	if int32(1)<<(uint(b)%32)&1537 != 0 {
		goto Y
	}
	bP = aL
Z:
	if bP != 0 {
		c = aL
		goto a
	}
	if uint32(b&-160-32) < 96 {
		c = aL
		goto a
	}
	k = 16
	bQ = b - 258
	if base.B2i32(uint32(bQ) <= 15)&(int32(base.Ui32(int32(64575))>>(uint(bQ)%32))&1) != 0 {
		c = k
		goto a
	}
	bR = b & -6
	if bR == 336 {
		c = k
		goto a
	}
	p = b & -4
	if p == 280 {
		c = k
		goto a
	}
	if uint32(b&-5-313) < 2 {
		c = k
		goto a
	}
	bS = b - 321
	if base.B2i32(uint32(bS) <= 6)&(int32(base.Ui32(int32(79))>>(uint(bS)%32))&1) != 0 {
		c = k
		goto a
	}
	if p == 344 {
		c = k
		goto a
	}
	aM = b & -2
	if aM == 350 {
		c = k
		goto a
	}
	bT = b - 352
	if int32(1)<<(uint(bT)%32)&2114175039 != 0 {
		goto aa
	}
	bU = 0
ab:
	if bU != 0 {
		c = k
		goto a
	}
	bV = b - 711
	if int32(1)<<(uint(bV)%32)&5636097 != 0 {
		goto ac
	}
	bW = 0
ad:
	if bW != 0 {
		c = k
		goto a
	}
	ab = 17
	if p == 264 {
		c = ab
		goto a
	}
	bX = b - 284
	if base.B2i32(uint32(bX) < 6)&int32(base.Ui32(int32(51))>>(uint(bX)%32)) != 0 {
		c = ab
		goto a
	}
	if p == 292 {
		c = ab
		goto a
	}
	bY = b - 308
	if uint32(bY) < 58 {
		goto ae
	}
af:
	ac = 18
	if p == 372 {
		c = ac
		goto a
	}
	switch b - 7690 {
	case 0, 1, 20, 21, 54, 55, 76, 77, 86, 87, 96, 97:
		c = ac
		goto a
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 78, 79, 80, 81, 82, 83, 84, 85, 88, 89, 90, 91, 92, 93, 94, 95:
		goto ag
	default:
	}
	if uint32(b-7922) < 2 {
		c = ac
		goto a
	}
ag:
	if uint32(b-7808) < 6 {
		c = ac
		goto a
	}
	aN = 19
	if uint32(b-338) < 2 {
		c = aN
		goto a
	}
	if b == 376 {
		c = aN
		goto a
	}
	if b == 8364 {
		c = aN
		goto a
	}
	bZ = 15
	if uint32(b-3585) < 58 {
		c = bZ
		goto a
	}
	if uint32(b-3647) < 29 {
		c = bZ
		goto a
	}
	L = 14
	if bR == 274 {
		c = L
		goto a
	}
	b0 = b - 256
	if uint32(b0) < 36 {
		goto ah
	}
ai:
	if p == 296 {
		c = L
		goto a
	}
	if aM == 302 {
		c = L
		goto a
	}
	b1 = b - 310
	if uint32(b1) < 62 {
		goto aj
	}
ak:
	aO = 2
	if aM == 700 {
		c = aO
		goto a
	}
	if b == 8213 {
		c = aO
		goto a
	}
	if uint32(b-900) < 75 {
		c = aO
		goto a
	}
	q = 3
	b2 = b - 1548
	if int32(1)<<(uint(b2)%32)&557057 != 0 {
		goto al
	}
	b3 = 0
am:
	if b3 != 0 {
		c = q
		goto a
	}
	if uint32(b-1569) < 26 {
		c = q
		goto a
	}
	if uint32(b-1600) < 19 {
		c = q
		goto a
	}
	if b == 8203 {
		c = q
		goto a
	}
	if uint32(b-1632) < 14 {
		c = q
		goto a
	}
	b4 = b - 65136
	if base.B2i32(uint32(b4) < 5)&int32(base.Ui32(int32(23))>>(uint(b4)%32)) != 0 {
		c = q
		goto a
	}
	if uint32(b-65142) < 73 {
		c = q
		goto a
	}
	aP = 13
	if uint32(b-1488) < 27 {
		c = aP
		goto a
	}
	if b == 8215 {
		c = aP
		goto a
	}
	if b == 8254 {
		c = aP
		goto a
	}
	b5 = 12
	if b == 8470 {
		c = b5
		goto a
	}
	if uint32(b-1025) < 95 {
		c = b5
		goto a
	}
	b6 = 1
	b7 = b - 286
	if base.B2i32(uint32(b7) < 20)&int32(base.Ui32(int32(786435))>>(uint(b7)%32)) != 0 {
		c = b6
		goto a
	}
	if p == 536 {
		c = b6
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = e + 4
	if 65536 <= b {
		goto an
	}
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+52))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(t)+200)))
	switch ey {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		cg = -1
	}
ar:
	N = cg
r:
	if N <= 0 {
		goto as
	}
	i = N
	g = 1
b:
	if g != o {
		goto at
	}
	dS = 0
	dT = o
au:
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = dS
	bo = i<<3 - 8
	dU = i + 1
av:
	fP = int32(uint32(fO) >> (uint(bo) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e+9+bn))) = uint8(fP)
	bp = 1
	dV = bn + bp
	dW = dU - bp
	if uint32(bp) < uint32(dW) {
		bn = dV
		bo = bo - 8
		dU = dW
		goto av
	}
	j = dV
	H = dT
c:
	ef = 0
	if ef < j {
		goto aw
	}
	ek = ef
	bC = s
ax:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f3 != 15 {
		aI = bC
		goto q
	}
	I = ek
	aG = bC
ay:
	if j <= I {
		aI = aG
		goto q
	}
	el = 1
	em = I + el
	if (j-I)&el != 0 {
		goto az
	}
	bE = I
aA:
	if j == em {
		aI = aG
		goto q
	}
	aH = e + 9 + bE
	eo = j - bE
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = int32(*(*int8)(unsafe.Add(a, uint32(bF)+63)))
	bG = 1
	f6 = ep + bG
	*(*uint8)(unsafe.Add(a, uint32(bF)+63)) = uint8(f6)
	eq = 76
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(bF+ep+eq))) = uint8(f7)
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = int32(*(*int8)(unsafe.Add(a, uint32(bH)+63)))
	f8 = er + bG
	*(*uint8)(unsafe.Add(a, uint32(bH)+63)) = uint8(f8)
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+bG))))
	*(*uint8)(unsafe.Add(a, uint32(bH+er+eq))) = uint8(f9)
	es = 2
	et = eo - es
	if et != 0 {
		aH = aH + es
		eo = et
		goto aB
	}
	aI = aG
	goto q
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	b = J<<10 + bN - 56613888
	bO = h + 2
	goto E
aD:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	Z = aK
	goto p
V:
	if uint32(bI) <= uint32(h) {
		Z = h
		goto p
	}
	if uint32(aa) <= uint32(s) {
		goto X
	}
	aK = h + 2
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if K&63488 != 55296 {
		b = K
		bO = aK
		goto E
	}
	if K&1024 != 0 {
		goto aD
	}
	J = K
	aJ = 1
	h = aK
	goto D
W:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bN&64512 == 56320 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	Z = h
	goto p
aE:
	F = *(*int32)(unsafe.Add(a, uint32(f+r<<2)))
	bq = e + 4
	if 65536 <= b {
		goto aF
	}
aG:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+52))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(F)+200)))
	switch fR {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
		d5 = -1
	}
aJ:
	l = d5
s:
	if l <= 0 {
		j = u
		H = r
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = l & 3
	if d6 == 0 {
		goto aK
	}
	bt = u
	bu = l<<3 - 8
	d7 = d6
aL:
	fX = int32(uint32(Y) >> (uint(bu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e+9+bt))) = uint8(fX)
	d8 = 1
	d9 = bt + d8
	ea = d7 - d8
	if ea != 0 {
		bt = d9
		bu = bu - 8
		d7 = ea
		goto aL
	}
	bv = d9
	bw = l & -4
aM:
	if uint32(l) < 4 {
		j = bv
		H = r
		goto c
	}
	bx = bv
	eb = bw + 4
	G = bw<<3 - 16
aN:
	aD = e + 9 + bx
	fY = int32(uint32(Y) >> (uint(G-16) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD+3))) = uint8(fY)
	ec = 8
	fZ = int32(uint32(Y) >> (uint(G-ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD+2))) = uint8(fZ)
	f0 = int32(uint32(Y) >> (uint(G) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD+1))) = uint8(f0)
	f1 = int32(uint32(Y) >> (uint(G+ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(f1)
	by = 4
	ed = bx + by
	ee = eb - by
	if by < ee {
		bx = ed
		eb = ee
		G = G - 32
		goto aN
	}
	j = ed
	H = r
	goto c
as:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = e + 4
	if 65536 <= b {
		goto aO
	}
aP:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+52))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+200)))
	switch eG {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		ct = -1
	}
aS:
	O = ct
t:
	if 0 < O {
		i = O
		g = 2
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = e + 4
	if 65536 <= b {
		goto aT
	}
aU:
	ai = *(*int32)(unsafe.Add(a, uint32(w)+52))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(w)+200)))
	switch eN {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
		cC = -1
	}
aX:
	P = cC
u:
	if 0 < P {
		i = P
		g = 3
		goto b
	}
	cD = 4
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = e + cD
	if 65536 <= b {
		goto aY
	}
aZ:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+52))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+200)))
	switch eU {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
		cM = -1
	}
a2:
	Q = cM
v:
	if 0 < Q {
		i = Q
		g = cD
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a2 = e + 4
	if 65536 <= b {
		goto a3
	}
a4:
	am = *(*int32)(unsafe.Add(a, uint32(y)+52))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+200)))
	switch e1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
		cV = -1
	}
a7:
	R = cV
w:
	if 0 < R {
		i = R
		g = 5
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a5 = e + 4
	if 65536 <= b {
		goto a8
	}
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(z)+52))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+200)))
	switch e8 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
		c4 = -1
	}
bc:
	S = c4
x:
	if 0 < S {
		i = S
		g = 6
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a8 = e + 4
	if 65536 <= b {
		goto bd
	}
be:
	aq = *(*int32)(unsafe.Add(a, uint32(A)+52))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(A)+200)))
	switch ff {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
		dd = -1
	}
bh:
	T = dd
y:
	if 0 < T {
		i = T
		g = 7
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bb = e + 4
	if 65536 <= b {
		goto bi
	}
bj:
	as = *(*int32)(unsafe.Add(a, uint32(B)+52))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(B)+200)))
	switch fm {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
		dm = -1
	}
bm:
	U = dm
z:
	if 0 < U {
		i = U
		g = 8
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+36))
	be = e + 4
	if 65536 <= b {
		goto bn
	}
bo:
	au = *(*int32)(unsafe.Add(a, uint32(C)+52))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(C)+200)))
	switch ft {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
		dv = -1
	}
br:
	V = dv
A:
	if 0 < V {
		i = V
		g = 9
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bh = e + 4
	if 65536 <= b {
		goto bs
	}
bt:
	aw = *(*int32)(unsafe.Add(a, uint32(D)+52))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+200)))
	switch fA {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
		dE = -1
	}
bw:
	W = dE
B:
	if 0 < W {
		i = W
		g = 10
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bk = e + 4
	if 65536 <= b {
		goto bx
	}
by:
	ay = *(*int32)(unsafe.Add(a, uint32(E)+52))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(E)+200)))
	switch fH {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
		dN = -1
	}
bB:
	X = dN
C:
	if X <= 0 {
		j = 0
		H = o
		goto c
	}
	i = X
	g = 11
	goto b
a:
	if c != o {
		goto bC
	}
	u = 0
	r = o
bD:
	if r != 0 {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(e+9+u))) = uint8(b)
	j = u + 1
	H = r
	goto c
Y:
	bP = base.B2i32(uint32(b) <= 10)
	goto Z
aa:
	bU = base.B2i32(uint32(bT) <= 30)
	goto ab
ac:
	bW = base.B2i32(uint32(bV) <= 22)
	goto ad
ae:
	if base.I32_wrap_i64(int64(base.Ui64(int64(216176080648667139))>>(uint(base.I64_extend_i32_u(bY))%64)))&1 != 0 {
		c = ab
		goto a
	}
	goto af
ah:
	if base.I32_wrap_i64(int64(base.Ui64(int64(51539607555))>>(uint(base.I64_extend_i32_u(b0))%64)))&1 != 0 {
		c = L
		goto a
	}
	goto ai
aj:
	if base.I32_wrap_i64(int64(base.Ui64(int64(3476497450254041191))>>(uint(base.I64_extend_i32_u(b1))%64)))&1 != 0 {
		c = L
		goto a
	}
	goto ak
al:
	b3 = base.B2i32(uint32(b2) <= 19)
	goto am
d:
	cd = *(*int32)(unsafe.Add(a, uint32(t)+224))
	if cd == 0 {
		goto bE
	}
	ce = Fn26182(m, cd, b, aQ, d)
	a = m.M
	cf = ce >> 31
	cg = ce ^ cf - cf
	goto ar
an:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(t)+201)))
	if ex&1 == 0 {
		goto d
	}
	goto ao
aq:
	eC = *(*int32)(unsafe.Add(a, uint32(t)+188))
	b8 = 2
	b9 = 1
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(ad+b>>10<<(uint(b9)%32)))))
	ca = *(*int32)(unsafe.Add(a, uint32(ad+int32(uint32(b)>>(uint(b8)%32))&252+eD<<(uint(b8)%32))))
	cb = b & 15
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(eC+ca<<5&2097120+cb<<(uint(b9)%32)))))
	if int32(uint32(ca)>>(uint(cb)%32))&65536 == 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS
	if uint32(aS) < 256 {
		goto bH
	}
	cc = 2
bI:
	N = cc
	goto r
ap:
	ez = *(*int32)(unsafe.Add(a, uint32(t)+188))
	ae = 1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ad+b>>10<<(uint(ae)%32)))))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(ad+int32(uint32(b)>>3)&126+eA<<(uint(ae)%32)))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(ez+b&15<<(uint(ae)%32)+eB<<(uint(ae)%32)))))
	if d != 0 {
		goto bJ
	}
	if uint32(aR&65535) < 3072 {
		goto d
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR & 255
	N = 1
	goto r
bJ:
	if 2047 < uint32(aR&65535) {
		goto bK
	}
	goto d
bF:
	if d != 0 {
		goto F
	}
	if uint32(b-57344) < 6400 {
		goto F
	}
	if 131071 < uint32(b-983040) {
		goto d
	}
F:
	if aS == 0 {
		goto d
	}
	goto bG
bH:
	cc = 1
	goto bI
bE:
	N = 0
	goto r
bC:
	ch = c * 5
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[100]))))
	af = 0
	ci = eE
bL:
	*(*uint8)(unsafe.Add(a, uint32(af+(e+9)))) = uint8(ci)
	cj = af + 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(af+(ch+24281681)))))
	if ck != 0 {
		af = cj
		ci = ck
		goto bL
	}
	u = cj
	r = c
	goto bD
e:
	cq = *(*int32)(unsafe.Add(a, uint32(v)+224))
	if cq == 0 {
		goto bM
	}
	cr = Fn26182(m, cq, b, aT, d)
	a = m.M
	cs = cr >> 31
	ct = cr ^ cs - cs
	goto aS
aO:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+201)))
	if eF&1 == 0 {
		goto e
	}
	goto aP
aR:
	eK = *(*int32)(unsafe.Add(a, uint32(v)+188))
	cl = 2
	cm = 1
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(ag+b>>10<<(uint(cm)%32)))))
	cn = *(*int32)(unsafe.Add(a, uint32(ag+int32(uint32(b)>>(uint(cl)%32))&252+eL<<(uint(cl)%32))))
	co = b & 15
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(eK+cn<<5&2097120+co<<(uint(cm)%32)))))
	if int32(uint32(cn)>>(uint(co)%32))&65536 == 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV
	if uint32(aV) < 256 {
		goto bP
	}
	cp = 2
bQ:
	O = cp
	goto t
aQ:
	eH = *(*int32)(unsafe.Add(a, uint32(v)+188))
	ah = 1
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(ag+b>>10<<(uint(ah)%32)))))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ag+int32(uint32(b)>>3)&126+eI<<(uint(ah)%32)))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(eH+b&15<<(uint(ah)%32)+eJ<<(uint(ah)%32)))))
	if d != 0 {
		goto bR
	}
	if uint32(aU&65535) < 3072 {
		goto e
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU & 255
	O = 1
	goto t
bR:
	if 2047 < uint32(aU&65535) {
		goto bS
	}
	goto e
bN:
	if d != 0 {
		goto G
	}
	if uint32(b-57344) < 6400 {
		goto G
	}
	if 131071 < uint32(b-983040) {
		goto e
	}
G:
	if aV == 0 {
		goto e
	}
	goto bO
bP:
	cp = 1
	goto bQ
bM:
	O = 0
	goto t
f:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+224))
	if cz == 0 {
		goto bT
	}
	cA = Fn26182(m, cz, b, aW, d)
	a = m.M
	cB = cA >> 31
	cC = cA ^ cB - cB
	goto aX
aT:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+201)))
	if eM&1 == 0 {
		goto f
	}
	goto aU
aW:
	eR = *(*int32)(unsafe.Add(a, uint32(w)+188))
	cu = 2
	cv = 1
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(ai+b>>10<<(uint(cv)%32)))))
	cw = *(*int32)(unsafe.Add(a, uint32(ai+int32(uint32(b)>>(uint(cu)%32))&252+eS<<(uint(cu)%32))))
	cx = b & 15
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(eR+cw<<5&2097120+cx<<(uint(cv)%32)))))
	if int32(uint32(cw)>>(uint(cx)%32))&65536 == 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY
	if uint32(aY) < 256 {
		goto bW
	}
	cy = 2
bX:
	P = cy
	goto u
aV:
	eO = *(*int32)(unsafe.Add(a, uint32(w)+188))
	aj = 1
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(ai+b>>10<<(uint(aj)%32)))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(ai+int32(uint32(b)>>3)&126+eP<<(uint(aj)%32)))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(eO+b&15<<(uint(aj)%32)+eQ<<(uint(aj)%32)))))
	if d != 0 {
		goto bY
	}
	if uint32(aX&65535) < 3072 {
		goto f
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX & 255
	P = 1
	goto u
bY:
	if 2047 < uint32(aX&65535) {
		goto bZ
	}
	goto f
bU:
	if d != 0 {
		goto H
	}
	if uint32(b-57344) < 6400 {
		goto H
	}
	if 131071 < uint32(b-983040) {
		goto f
	}
H:
	if aY == 0 {
		goto f
	}
	goto bV
bW:
	cy = 1
	goto bX
bT:
	P = 0
	goto u
g:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+224))
	if cJ == 0 {
		goto b0
	}
	cK = Fn26182(m, cJ, b, aZ, d)
	a = m.M
	cL = cK >> 31
	cM = cK ^ cL - cL
	goto a2
aY:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+201)))
	if eT&1 == 0 {
		goto g
	}
	goto aZ
a1:
	eY = *(*int32)(unsafe.Add(a, uint32(x)+188))
	cE = 2
	cF = 1
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(ak+b>>10<<(uint(cF)%32)))))
	cG = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>(uint(cE)%32))&252+eZ<<(uint(cE)%32))))
	cH = b & 15
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(eY+cG<<5&2097120+cH<<(uint(cF)%32)))))
	if int32(uint32(cG)>>(uint(cH)%32))&65536 == 0 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1
	if uint32(a1) < 256 {
		goto b3
	}
	cI = 2
b4:
	Q = cI
	goto v
a0:
	eV = *(*int32)(unsafe.Add(a, uint32(x)+188))
	al = 1
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(ak+b>>10<<(uint(al)%32)))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>3)&126+eW<<(uint(al)%32)))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(eV+b&15<<(uint(al)%32)+eX<<(uint(al)%32)))))
	if d != 0 {
		goto b5
	}
	if uint32(a0&65535) < 3072 {
		goto g
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 & 255
	Q = 1
	goto v
b5:
	if 2047 < uint32(a0&65535) {
		goto b6
	}
	goto g
b1:
	if d != 0 {
		goto I
	}
	if uint32(b-57344) < 6400 {
		goto I
	}
	if 131071 < uint32(b-983040) {
		goto g
	}
I:
	if a1 == 0 {
		goto g
	}
	goto b2
b3:
	cI = 1
	goto b4
b0:
	Q = 0
	goto v
h:
	cS = *(*int32)(unsafe.Add(a, uint32(y)+224))
	if cS == 0 {
		goto b7
	}
	cT = Fn26182(m, cS, b, a2, d)
	a = m.M
	cU = cT >> 31
	cV = cT ^ cU - cU
	goto a7
a3:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+201)))
	if e0&1 == 0 {
		goto h
	}
	goto a4
a6:
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+188))
	cN = 2
	cO = 1
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(am+b>>10<<(uint(cO)%32)))))
	cP = *(*int32)(unsafe.Add(a, uint32(am+int32(uint32(b)>>(uint(cN)%32))&252+e6<<(uint(cN)%32))))
	cQ = b & 15
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(e5+cP<<5&2097120+cQ<<(uint(cO)%32)))))
	if int32(uint32(cP)>>(uint(cQ)%32))&65536 == 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4
	if uint32(a4) < 256 {
		goto ca
	}
	cR = 2
cb:
	R = cR
	goto w
a5:
	e2 = *(*int32)(unsafe.Add(a, uint32(y)+188))
	an = 1
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(am+b>>10<<(uint(an)%32)))))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(am+int32(uint32(b)>>3)&126+e3<<(uint(an)%32)))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(e2+b&15<<(uint(an)%32)+e4<<(uint(an)%32)))))
	if d != 0 {
		goto cc
	}
	if uint32(a3&65535) < 3072 {
		goto h
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 & 255
	R = 1
	goto w
cc:
	if 2047 < uint32(a3&65535) {
		goto cd
	}
	goto h
b8:
	if d != 0 {
		goto J
	}
	if uint32(b-57344) < 6400 {
		goto J
	}
	if 131071 < uint32(b-983040) {
		goto h
	}
J:
	if a4 == 0 {
		goto h
	}
	goto b9
ca:
	cR = 1
	goto cb
b7:
	R = 0
	goto w
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+224))
	if c1 == 0 {
		goto ce
	}
	c2 = Fn26182(m, c1, b, a5, d)
	a = m.M
	c3 = c2 >> 31
	c4 = c2 ^ c3 - c3
	goto bc
a8:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+201)))
	if e7&1 == 0 {
		goto i
	}
	goto a9
bb:
	fc = *(*int32)(unsafe.Add(a, uint32(z)+188))
	cW = 2
	cX = 1
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(ao+b>>10<<(uint(cX)%32)))))
	cY = *(*int32)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>(uint(cW)%32))&252+fd<<(uint(cW)%32))))
	cZ = b & 15
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fc+cY<<5&2097120+cZ<<(uint(cX)%32)))))
	if int32(uint32(cY)>>(uint(cZ)%32))&65536 == 0 {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7
	if uint32(a7) < 256 {
		goto ch
	}
	c0 = 2
ci:
	S = c0
	goto x
ba:
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+188))
	ap = 1
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(ao+b>>10<<(uint(ap)%32)))))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>3)&126+fa<<(uint(ap)%32)))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+b&15<<(uint(ap)%32)+fb<<(uint(ap)%32)))))
	if d != 0 {
		goto cj
	}
	if uint32(a6&65535) < 3072 {
		goto i
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 & 255
	S = 1
	goto x
cj:
	if 2047 < uint32(a6&65535) {
		goto ck
	}
	goto i
cf:
	if d != 0 {
		goto K
	}
	if uint32(b-57344) < 6400 {
		goto K
	}
	if 131071 < uint32(b-983040) {
		goto i
	}
K:
	if a7 == 0 {
		goto i
	}
	goto cg
ch:
	c0 = 1
	goto ci
ce:
	S = 0
	goto x
j:
	da = *(*int32)(unsafe.Add(a, uint32(A)+224))
	if da == 0 {
		goto cl
	}
	db = Fn26182(m, da, b, a8, d)
	a = m.M
	dc = db >> 31
	dd = db ^ dc - dc
	goto bh
bd:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(A)+201)))
	if fe&1 == 0 {
		goto j
	}
	goto be
bg:
	fj = *(*int32)(unsafe.Add(a, uint32(A)+188))
	c5 = 2
	c6 = 1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(aq+b>>10<<(uint(c6)%32)))))
	c7 = *(*int32)(unsafe.Add(a, uint32(aq+int32(uint32(b)>>(uint(c5)%32))&252+fk<<(uint(c5)%32))))
	c8 = b & 15
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(fj+c7<<5&2097120+c8<<(uint(c6)%32)))))
	if int32(uint32(c7)>>(uint(c8)%32))&65536 == 0 {
		goto cm
	}
cn:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba
	if uint32(ba) < 256 {
		goto co
	}
	c9 = 2
cp:
	T = c9
	goto y
bf:
	fg = *(*int32)(unsafe.Add(a, uint32(A)+188))
	ar = 1
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(aq+b>>10<<(uint(ar)%32)))))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(aq+int32(uint32(b)>>3)&126+fh<<(uint(ar)%32)))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(fg+b&15<<(uint(ar)%32)+fi<<(uint(ar)%32)))))
	if d != 0 {
		goto cq
	}
	if uint32(a9&65535) < 3072 {
		goto j
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9 & 255
	T = 1
	goto y
cq:
	if 2047 < uint32(a9&65535) {
		goto cr
	}
	goto j
cm:
	if d != 0 {
		goto L
	}
	if uint32(b-57344) < 6400 {
		goto L
	}
	if 131071 < uint32(b-983040) {
		goto j
	}
L:
	if ba == 0 {
		goto j
	}
	goto cn
co:
	c9 = 1
	goto cp
cl:
	T = 0
	goto y
k:
	dj = *(*int32)(unsafe.Add(a, uint32(B)+224))
	if dj == 0 {
		goto cs
	}
	dk = Fn26182(m, dj, b, bb, d)
	a = m.M
	dl = dk >> 31
	dm = dk ^ dl - dl
	goto bm
bi:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(B)+201)))
	if fl&1 == 0 {
		goto k
	}
	goto bj
bl:
	fq = *(*int32)(unsafe.Add(a, uint32(B)+188))
	de = 2
	df = 1
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(as+b>>10<<(uint(df)%32)))))
	dg = *(*int32)(unsafe.Add(a, uint32(as+int32(uint32(b)>>(uint(de)%32))&252+fr<<(uint(de)%32))))
	dh = b & 15
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(fq+dg<<5&2097120+dh<<(uint(df)%32)))))
	if int32(uint32(dg)>>(uint(dh)%32))&65536 == 0 {
		goto ct
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd
	if uint32(bd) < 256 {
		goto cv
	}
	di = 2
cw:
	U = di
	goto z
bk:
	fn = *(*int32)(unsafe.Add(a, uint32(B)+188))
	at = 1
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(as+b>>10<<(uint(at)%32)))))
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(as+int32(uint32(b)>>3)&126+fo<<(uint(at)%32)))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(fn+b&15<<(uint(at)%32)+fp<<(uint(at)%32)))))
	if d != 0 {
		goto cx
	}
	if uint32(bc&65535) < 3072 {
		goto k
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc & 255
	U = 1
	goto z
cx:
	if 2047 < uint32(bc&65535) {
		goto cy
	}
	goto k
ct:
	if d != 0 {
		goto M
	}
	if uint32(b-57344) < 6400 {
		goto M
	}
	if 131071 < uint32(b-983040) {
		goto k
	}
M:
	if bd == 0 {
		goto k
	}
	goto cu
cv:
	di = 1
	goto cw
cs:
	U = 0
	goto z
l:
	ds = *(*int32)(unsafe.Add(a, uint32(C)+224))
	if ds == 0 {
		goto cz
	}
	dt = Fn26182(m, ds, b, be, d)
	a = m.M
	du = dt >> 31
	dv = dt ^ du - du
	goto br
bn:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(C)+201)))
	if fs&1 == 0 {
		goto l
	}
	goto bo
bq:
	fx = *(*int32)(unsafe.Add(a, uint32(C)+188))
	dn = 2
	do = 1
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(au+b>>10<<(uint(do)%32)))))
	dp = *(*int32)(unsafe.Add(a, uint32(au+int32(uint32(b)>>(uint(dn)%32))&252+fy<<(uint(dn)%32))))
	dq = b & 15
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(fx+dp<<5&2097120+dq<<(uint(do)%32)))))
	if int32(uint32(dp)>>(uint(dq)%32))&65536 == 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
	if uint32(bg) < 256 {
		goto cC
	}
	dr = 2
cD:
	V = dr
	goto A
bp:
	fu = *(*int32)(unsafe.Add(a, uint32(C)+188))
	av = 1
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(au+b>>10<<(uint(av)%32)))))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(au+int32(uint32(b)>>3)&126+fv<<(uint(av)%32)))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(fu+b&15<<(uint(av)%32)+fw<<(uint(av)%32)))))
	if d != 0 {
		goto cE
	}
	if uint32(bf&65535) < 3072 {
		goto l
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(be))) = bf & 255
	V = 1
	goto A
cE:
	if 2047 < uint32(bf&65535) {
		goto cF
	}
	goto l
cA:
	if d != 0 {
		goto N
	}
	if uint32(b-57344) < 6400 {
		goto N
	}
	if 131071 < uint32(b-983040) {
		goto l
	}
N:
	if bg == 0 {
		goto l
	}
	goto cB
cC:
	dr = 1
	goto cD
cz:
	V = 0
	goto A
m:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+224))
	if dB == 0 {
		goto cG
	}
	dC = Fn26182(m, dB, b, bh, d)
	a = m.M
	dD = dC >> 31
	dE = dC ^ dD - dD
	goto bw
bs:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(D)+201)))
	if fz&1 == 0 {
		goto m
	}
	goto bt
bv:
	fE = *(*int32)(unsafe.Add(a, uint32(D)+188))
	dw = 2
	dx = 1
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(aw+b>>10<<(uint(dx)%32)))))
	dy = *(*int32)(unsafe.Add(a, uint32(aw+int32(uint32(b)>>(uint(dw)%32))&252+fF<<(uint(dw)%32))))
	dz = b & 15
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(fE+dy<<5&2097120+dz<<(uint(dx)%32)))))
	if int32(uint32(dy)>>(uint(dz)%32))&65536 == 0 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj
	if uint32(bj) < 256 {
		goto cJ
	}
	dA = 2
cK:
	W = dA
	goto B
bu:
	fB = *(*int32)(unsafe.Add(a, uint32(D)+188))
	ax = 1
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(aw+b>>10<<(uint(ax)%32)))))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(aw+int32(uint32(b)>>3)&126+fC<<(uint(ax)%32)))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(fB+b&15<<(uint(ax)%32)+fD<<(uint(ax)%32)))))
	if d != 0 {
		goto cL
	}
	if uint32(bi&65535) < 3072 {
		goto m
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi & 255
	W = 1
	goto B
cL:
	if 2047 < uint32(bi&65535) {
		goto cM
	}
	goto m
cH:
	if d != 0 {
		goto O
	}
	if uint32(b-57344) < 6400 {
		goto O
	}
	if 131071 < uint32(b-983040) {
		goto m
	}
O:
	if bj == 0 {
		goto m
	}
	goto cI
cJ:
	dA = 1
	goto cK
cG:
	W = 0
	goto B
n:
	dK = *(*int32)(unsafe.Add(a, uint32(E)+224))
	if dK == 0 {
		goto cN
	}
	dL = Fn26182(m, dK, b, bk, d)
	a = m.M
	dM = dL >> 31
	dN = dL ^ dM - dM
	goto bB
bx:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+201)))
	if fG&1 == 0 {
		goto n
	}
	goto by
bA:
	fL = *(*int32)(unsafe.Add(a, uint32(E)+188))
	dF = 2
	dG = 1
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(ay+b>>10<<(uint(dG)%32)))))
	dH = *(*int32)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>(uint(dF)%32))&252+fM<<(uint(dF)%32))))
	dI = b & 15
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(fL+dH<<5&2097120+dI<<(uint(dG)%32)))))
	if int32(uint32(dH)>>(uint(dI)%32))&65536 == 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm
	if uint32(bm) < 256 {
		goto cQ
	}
	dJ = 2
cR:
	X = dJ
	goto C
bz:
	fI = *(*int32)(unsafe.Add(a, uint32(E)+188))
	az = 1
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(ay+b>>10<<(uint(az)%32)))))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>3)&126+fJ<<(uint(az)%32)))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(fI+b&15<<(uint(az)%32)+fK<<(uint(az)%32)))))
	if d != 0 {
		goto cS
	}
	if uint32(bl&65535) < 3072 {
		goto n
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl & 255
	X = 1
	goto C
cS:
	if 2047 < uint32(bl&65535) {
		goto cT
	}
	goto n
cO:
	if d != 0 {
		goto P
	}
	if uint32(b-57344) < 6400 {
		goto P
	}
	if 131071 < uint32(b-983040) {
		goto n
	}
P:
	if bm == 0 {
		goto n
	}
	goto cP
cQ:
	dJ = 1
	goto cR
cN:
	X = 0
	goto C
at:
	dO = g * 5
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[100]))))
	aA = 0
	dP = fN
cU:
	*(*uint8)(unsafe.Add(a, uint32(aA+(e+9)))) = uint8(dP)
	dQ = aA + 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aA+(dO+24281681)))))
	if dR != 0 {
		aA = dQ
		dP = dR
		goto cU
	}
	dS = dQ
	dT = g
	goto au
o:
	d2 = *(*int32)(unsafe.Add(a, uint32(F)+224))
	if d2 == 0 {
		goto cV
	}
	d3 = Fn26182(m, d2, b, bq, d)
	a = m.M
	d4 = d3 >> 31
	d5 = d3 ^ d4 - d4
	goto aJ
aF:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+201)))
	if fQ&1 == 0 {
		goto o
	}
	goto aG
aI:
	fV = *(*int32)(unsafe.Add(a, uint32(F)+188))
	dX = 2
	dY = 1
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(aB+b>>10<<(uint(dY)%32)))))
	dZ = *(*int32)(unsafe.Add(a, uint32(aB+int32(uint32(b)>>(uint(dX)%32))&252+fW<<(uint(dX)%32))))
	d0 = b & 15
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(fV+dZ<<5&2097120+d0<<(uint(dY)%32)))))
	if int32(uint32(dZ)>>(uint(d0)%32))&65536 == 0 {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs
	if uint32(bs) < 256 {
		goto cY
	}
	d1 = 2
cZ:
	l = d1
	goto s
aH:
	fS = *(*int32)(unsafe.Add(a, uint32(F)+188))
	aC = 1
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(aB+b>>10<<(uint(aC)%32)))))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(aB+int32(uint32(b)>>3)&126+fT<<(uint(aC)%32)))))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(fS+b&15<<(uint(aC)%32)+fU<<(uint(aC)%32)))))
	if d != 0 {
		goto c0
	}
	if uint32(br&65535) < 3072 {
		goto o
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(bq))) = br & 255
	l = 1
	goto s
c0:
	if 2047 < uint32(br&65535) {
		goto c1
	}
	goto o
cW:
	if d != 0 {
		goto Q
	}
	if uint32(b-57344) < 6400 {
		goto Q
	}
	if 131071 < uint32(b-983040) {
		goto o
	}
Q:
	if bs == 0 {
		goto o
	}
	goto cX
cY:
	d1 = 1
	goto cZ
cV:
	l = 0
	goto s
aK:
	bv = u
	bw = l
	goto aM
c2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	I = bz
	aG = aE
	goto ay
aw:
	eg = aa - s
	if uint32(eg) <= uint32(aa) {
		goto c3
	}
	bz = 0
c4:
	bA = bz
	bB = e + 9
	eh = j
	aE = s
c5:
	if bA == 0 {
		goto c2
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(f2)
	aF = 1
	ei = aE + aF
	ej = eh - aF
	if ej != 0 {
		bA = bA - aF
		bB = bB + aF
		eh = ej
		aE = ei
		goto c5
	}
	ek = j
	bC = ei
	goto ax
c3:
	bz = eg
	goto c4
az:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = int32(*(*int8)(unsafe.Add(a, uint32(bD)+63)))
	f4 = en + 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+63)) = uint8(f4)
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+9+I))))
	*(*uint8)(unsafe.Add(a, uint32(bD+en+76))) = uint8(f5)
	bE = em
	goto aA
}
func Fn26870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var E, bI, d, aO, bJ, Y, aP, k, Z, l, aQ, n, aR, F, aS, b int32
	var h, aT, bK, aU, bL, bM, bN, G, bO, aV, au, aW, aX, aY, aZ, bP int32
	var bQ, bR, a0, bS, s, H, a1, t, a2, aa, av, aw, ax, ay, bT, a3 int32
	var bU, ab, a4, a5, a6, a7, i, o, u, a8, a9, I, ba, J, K, bb int32
	var c, ac, bV, bc, bW, bX, bY, L, bZ, bd, be, ad, az, bf, bg, N int32
	var ae, O, af, aA, b0, bh, b1, bi, aB, P, b2, bj, bk, bl, aC, bm int32
	var b3, b4, ag, b5, w, b6, x, bn, bo, ah, aD, b7, aE, bp, bq, Q int32
	var ai, R, aj, br, aF, S, ak, al, v, e, j, f, aG, bs, bt, b8 int32
	var aH, aI, bu, am, bv, y, b9, aJ, bw, bx, p, by, aK, bz, ca, z int32
	var an, T, U, ao, ap, aq, ar, A, g, B, q, V, bA, r, as, bB int32
	var cb, C, cc, aL, bC, bD, W, cd, bE, ce, D, cf, aM, bF, bG, X int32
	var at, cg, ch, bH int32
	var aN int64
	E = 0
	bI = m.G0
	d = bI - 32
	m.G0 = d
	if l0 == 4 {
		goto G
	}
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aN
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aN
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	if l0 == 2 {
		goto H
	}
	br = 24074320
I:
	aF = l1 & 16384
	S = 0
	ak = E
	al = E
u:
	if l6 <= S {
		goto J
	}
	v = S
	e = ak
	j = al
K:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l5+v<<1))))
	if uint32(f) <= 382 {
		goto L
	}
	if 55295 < uint32(f) {
		ao = v
		ap = f
		aq = e
		ar = j
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, _consts[101]))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(bt+int32(uint32(f)>>4)&4094))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(bt+b8<<3+f&31<<1))))
	if aH&8 != 0 {
		ao = v
		ap = f
		aq = e
		ar = j
		goto e
	}
	aI = v + 1
	bu = base.I32_extend16_s(aH) >> 7
	if bu == 0 {
		z = aI
		an = f
		T = e
		U = j
		goto f
	}
	if aH&3 != 1 {
		z = aI
		an = f
		T = e
		U = j
		goto f
	}
	am = aI
	bv = bu
M:
	y = am + (j ^ -1)
	if y <= 0 {
		goto N
	}
	if l7 != 0 {
		goto O
	}
P:
	if aF != 0 {
		goto Q
	}
	if uint32(e^2147483647) < uint32(y) {
		goto v
	}
	aJ = e + y
	if l4 < aJ {
		p = aJ
		goto k
	}
	bw = 1
	if y <= 0 {
		goto w
	}
	bx = y << 1
	if bx == 0 {
		goto w
	}
	base.MemoryCopy(m, l3+e<<(uint(bw)%32), l5+j<<(uint(bw)%32), bx)
w:
	p = aJ
k:
	if p < 0 {
		goto v
	}
	by = f + bv
	if p < l4 {
		goto R
	}
	if p == 2147483647 {
		aK = -1
		goto S
	}
T:
	aK = p + 1
S:
	if l7 != 0 {
		goto U
	}
V:
	if 0 <= aK {
		z = am
		an = by
		T = aK
		U = am
		goto f
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
x:
	at = 0
y:
	cg = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < cg {
		goto b
	}
	if l4 < at {
		goto W
	}
	if l7 == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < ch {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l7)+20))
	if bH <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = bH
b:
	m.G0 = d + 32
	return at
G:
	aO = 0
	bJ = m.G0
	Y = bJ - 16
	m.G0 = Y
	if l6 <= aO {
		aj = E
		goto l
	}
	aP = l1 & 16384
	k = aO
	Z = E
	l = E
X:
	aQ = 1
	n = k + aQ
	aR = l5 + k<<(uint(aQ)%32)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if F&64512 != 55296 {
		b = F
		h = n
		goto m
	}
	if l6 == n {
		b = F
		h = n
		goto m
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l5+n<<1))))
	if aS&64512 != 56320 {
		b = F
		h = n
		goto m
	}
	b = F<<10 + aS - 56613888
	h = k + 2
m:
	aT = Z & 1
	if uint32(b) <= 55295 {
		goto Y
	}
	if uint32(b) <= 65535 {
		goto Z
	}
	if 1114111 < uint32(b) {
		G = 3596
		goto g
	}
	if 919551 < uint32(b) {
		G = 13540
		goto g
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[102]))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bM<<1)+uint32(_consts[103]))))
	G = b&31 + bN<<2
g:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[103]))))
	aV = bO & 7
	if aV&4 != 0 {
		goto aa
	}
	au = base.B2i32(aV != 0)
ab:
	if uint32(b-8487) < 4294959689 {
		goto h
	}
	if uint32(b-1024) < 6912 {
		goto h
	}
	if uint32(b) < 1024 {
		goto ac
	}
	if 8192 <= uint32(b) {
		goto ad
	}
	aW = 24327200
	aX = -15872
ae:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+(aW+b<<1)))))
	if aY == 0 {
		goto h
	}
	s = aY
af:
	H = s & 1023
	if s&4096 == 0 {
		t = s
		goto n
	}
	if Z&6 == 0 {
		t = s
		goto n
	}
	switch H - 921 {
	case 0, 12:
		goto ag
	default:
		t = s
	}
n:
	a2 = int32(uint32(t)>>13) & 1
	aa = t & 16384
	if l6 <= h {
		i = h
		o = t
		u = a2
		goto z
	}
	av = h
	aw = l5 + h<<1
	ax = t
	ay = a2
ah:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	a3 = bT - 768
	if uint32(a3) <= 69 {
		goto ai
	}
	ab = 0
aj:
	if ab == 0 {
		i = av
		o = ax
		u = ay
		goto z
	}
	a4 = ab | ax
	a5 = 1
	a6 = int32(uint32(ab)>>13)&a5 + ay
	a7 = av + a5
	if l6 != a7 {
		av = a7
		aw = aw + 2
		ax = a4
		ay = a6
		goto ah
	}
	i = l6
	o = a4
	u = a6
z:
	if aa != 0 {
		goto ak
	}
	a8 = 2
al:
	if o&53248 == 20480 {
		goto am
	}
	a9 = 0
an:
	if H != 919 {
		goto c
	}
	if o&16384 == 0 {
		goto c
	}
	if u != 0 {
		goto c
	}
	if aT != 0 {
		goto c
	}
	I = i
ao:
	if l6 <= I {
		goto ap
	}
	ba = 1
	J = I + ba
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l5+I<<(uint(ba)%32)))))
	if K&64512 != 55296 {
		c = K
		ac = J
		goto o
	}
	if l6 == J {
		c = K
		ac = J
		goto o
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l5+J<<1))))
	if bb&64512 != 56320 {
		c = K
		ac = J
		goto o
	}
	c = K<<10 + bb - 56613888
	ac = I + 2
o:
	if uint32(c) <= 55295 {
		goto aq
	}
	if uint32(c) <= 65535 {
		goto ar
	}
	if 1114111 < uint32(c) {
		L = 3596
		goto i
	}
	if 919551 < uint32(c) {
		L = 13540
		goto i
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[102]))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bX<<1)+uint32(_consts[103]))))
	L = c&31 + bY<<2
i:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[103]))))
	bd = bZ & 7
	if bd&4 != 0 {
		I = ac
		goto ao
	}
	if bd != 0 {
		goto c
	}
ap:
	if aa != 0 {
		goto as
	}
	be = 919
at:
	N = o
	ae = base.B2i32(aa != 0)
	O = be
	af = base.B2i32(aa == 0)
p:
	aA = au | a9
	if aP|l7 == 0 {
		goto j
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	bh = base.B2i32(O != b0) | base.B2i32(u != 0)
	if N&98304 != 0 {
		goto au
	}
	aB = bh
	P = n
av:
	if ae == 0 {
		goto aw
	}
	bk = aB
	bl = P
ax:
	aC = i - k
	bm = bl - k + u
	if bk|base.B2i32(aC != bm) != 0 {
		goto ay
	}
	if l7 != 0 {
		goto az
	}
aA:
	if aP == 0 {
		goto j
	}
	Q = i
	ai = aA
	R = l
q:
	if Q < l6 {
		k = Q
		Z = ai
		l = R
		goto X
	}
	aj = R
l:
	m.G0 = Y + 16
	at = aj
	goto y
Y:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[103]))))
	G = b&31 + bK<<2
	goto g
Z:
	if uint32(b) < 56320 {
		goto aB
	}
	aU = 0
aC:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aU)+uint32(_consts[103]))))
	G = b&31 + bL<<2
	goto g
aB:
	aU = 640
	goto aC
aa:
	au = aT
	goto ab
h:
	aZ = 0
	bP = Fn26036(m, b, aZ, aZ, Y+12, 4)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	a0 = Fn26867(m, l3, l, l4, bP, bR, h-k, l1, l7)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if a0 < 0 {
		goto aD
	}
	Q = h
	ai = au
	R = a0
	goto q
ad:
	if b == 8486 {
		s = 5033
		goto af
	}
	goto h
ac:
	aW = 24326912
	aX = -1760
	goto ae
a:
	return 0
aD:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	aj = 0
	goto l
ag:
	if Z&4 != 0 {
		goto aE
	}
	a1 = 65536
aF:
	t = a1 | s
	goto n
aE:
	a1 = 32768
	goto aF
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[104])))
	ab = bU
	goto aj
ak:
	a8 = 4
	goto al
am:
	a9 = a8
	goto an
c:
	ad = 0
	az = 1
	if o&32768 == ad {
		N = o
		ae = az
		O = H
		af = ad
		goto p
	}
	switch H - 921 {
	case 0:
		goto aG
	default:
		N = o
		ae = az
		O = H
		af = ad
		goto p
	case 12:
		goto aH
	}
aq:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[103]))))
	L = c&31 + bV<<2
	goto i
ar:
	if uint32(c) < 56320 {
		goto aI
	}
	bc = 0
aJ:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bc)+uint32(_consts[103]))))
	L = c&31 + bW<<2
	goto i
aI:
	bc = 640
	goto aJ
as:
	be = 905
	goto at
A:
	N = bg
	ae = az
	O = bf
	af = ad
	goto p
aH:
	bf = 939
	bg = 0
	goto A
aG:
	bf = 938
	bg = 0
	goto A
j:
	if l < l4 {
		goto aK
	}
	if l == 2147483647 {
		goto d
	}
aL:
	ag = l + 1
	if N&98304 != 0 {
		goto aM
	}
	w = ag
aN:
	if af != 0 {
		goto aO
	}
	x = w
aP:
	if x < 0 {
		goto B
	}
	if u <= 0 {
		goto B
	}
	bn = 1
	bo = u + bn
	ah = x
	aD = l3 + x<<(uint(bn)%32)
aQ:
	if ah < l4 {
		goto aR
	}
	if ah == 2147483647 {
		goto d
	}
aS:
	aE = 1
	bp = ah + aE
	bq = bo - aE
	if uint32(aE) < uint32(bq) {
		bo = bq
		ah = bp
		aD = aD + 2
		goto aQ
	}
	Q = i
	ai = aA
	R = bp
	goto q
au:
	if n < i {
		goto aT
	}
	bi = 1
aU:
	aB = bh | bi
	P = k + 2
	goto av
aT:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l5+n<<1))))
	bi = base.B2i32(b1 != 776)
	goto aU
aw:
	if P < i {
		goto aV
	}
	bj = 1
aW:
	bk = aB | bj
	bl = P + 1
	goto ax
aV:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l5+P<<1))))
	bj = base.B2i32(b2 != 769)
	goto aW
ay:
	if l7 == 0 {
		goto j
	}
	Fn25420(m, l7, aC, bm)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto j
az:
	Fn25419(m, l7, aC)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto aA
d:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	aj = 0
	goto l
aK:
	*(*uint16)(unsafe.Add(a, uint32(l3+l<<1))) = uint16(O)
	goto aL
aM:
	if ag < l4 {
		goto aX
	}
	if ag == 2147483647 {
		goto d
	}
aY:
	w = l + 2
	goto aN
aX:
	b5 = 776
	*(*uint16)(unsafe.Add(a, uint32(l3+ag<<1))) = uint16(b5)
	goto aY
B:
	if 0 <= x {
		Q = i
		ai = aA
		R = x
		goto q
	}
	goto d
aO:
	if w < l4 {
		goto aZ
	}
	if w == 2147483647 {
		goto d
	}
a0:
	x = w + 1
	goto aP
aZ:
	b6 = 769
	*(*uint16)(unsafe.Add(a, uint32(l3+w<<1))) = uint16(b6)
	goto a0
aR:
	b7 = 921
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(b7)
	goto aS
H:
	br = 24074704
	goto I
a1:
	D = q - B
	if D <= 0 {
		goto a2
	}
	if l7 != 0 {
		goto a3
	}
a4:
	if aF != 0 {
		goto a5
	}
	if uint32(g^2147483647) < uint32(D) {
		goto a6
	}
	aM = D + g
	if l4 < aM {
		X = aM
		goto r
	}
	bF = 1
	if D <= 0 {
		goto C
	}
	bG = D << 1
	if bG == 0 {
		goto C
	}
	base.MemoryCopy(m, l3+g<<(uint(bF)%32), l5+B<<(uint(bF)%32), bG)
C:
	X = aM
r:
	if 0 <= X {
		at = X
		goto y
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	goto x
a7:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	goto x
D:
	if l6 <= q {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	V = q + 1
	if A&64512 != 55296 {
		r = V
		as = A
		goto s
	}
	if l6 <= V {
		r = V
		as = A
		goto s
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l5+V<<1))))
	if bA&64512 != 56320 {
		r = V
		as = A
		goto s
	}
	r = q + 2
	as = A<<10 + bA - 56613888
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bB = Fn26036(m, as, 18210, d, d+28, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if bB < 0 {
		S = r
		ak = g
		al = B
		goto u
	}
	C = q - B
	if C <= 0 {
		goto a8
	}
	if l7 != 0 {
		goto a9
	}
ba:
	if aF != 0 {
		goto bb
	}
	if uint32(g^2147483647) < uint32(C) {
		goto E
	}
	aL = g + C
	if l4 < aL {
		W = aL
		goto t
	}
	bC = 1
	if C <= 0 {
		goto F
	}
	bD = C << 1
	if bD == 0 {
		goto F
	}
	base.MemoryCopy(m, l3+g<<(uint(bC)%32), l5+B<<(uint(bC)%32), bD)
F:
	W = aL
t:
	if W < 0 {
		goto E
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bE = Fn26867(m, l3, W, l4, bB, cd, r-q, l1, l7)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if 0 <= bE {
		S = r
		ak = bE
		al = r
		goto u
	}
E:
	goto a7
J:
	A = 0
	g = ak
	B = al
	q = S
	goto D
e:
	A = ap
	g = aq
	B = ar
	q = ao
	goto D
bc:
	ao = z
	ap = an & 65535
	aq = T
	ar = U
	goto e
f:
	if z < l6 {
		v = z
		e = T
		j = U
		goto K
	}
	goto bc
L:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f+br))))
	if aG == 128 {
		ao = v
		ap = f
		aq = e
		ar = j
		goto e
	}
	bs = v + 1
	if aG == 0 {
		z = bs
		an = f
		T = e
		U = j
		goto f
	}
	am = bs
	bv = base.I32_extend8_s(aG)
	goto M
N:
	p = e
	goto k
O:
	Fn25419(m, l7, y)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto P
Q:
	p = e
	goto k
R:
	*(*uint16)(unsafe.Add(a, uint32(l3+p<<1))) = uint16(by)
	goto T
U:
	bz = 1
	Fn25420(m, l7, bz, bz)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto V
a8:
	W = g
	goto t
a9:
	Fn25419(m, l7, C)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto ba
bb:
	W = g
	goto t
a2:
	X = g
	goto r
a3:
	Fn25419(m, l7, D)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto a4
a5:
	X = g
	goto r
W:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 15
	goto b
}
func Fn27424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fb, b, bm, bn, bo, x, bp, bq, br, bs, bt, aD, bu, bv, aE, bw int32
	var bx, by, bz, bA, bB, aF, bC, aG, aH, bD, bE, y, bF, bG, aI, bH int32
	var aJ, bI, bJ, bK, bL, aK, aL, aM, bM, bN, bO, c, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, aN, U, bX, bY, at, aO, bZ, b0, b1, aP, fc, b2 int32
	var fd, fe, b3, ff, fg, b4, fh, fi, b5, fj, fk, b6, fl, fm, b7, fn int32
	var fo, b8, fp, fq, b9, fr, fs, ft, ca, aQ, fu, fv, aR, aS, cb, aT int32
	var aU, aV, aW, aX, cc, aY, cd, ce, cf, aZ, cg, a0, ch, ci, a1, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, df, fH, dg, fI, dh, fJ, di, fK, dj, fL, dk, fM int32
	var dl, fN, dm, fO, dn, fP int32
	var z, a2, A, V, W, k, H, l, I, au, n, a3, av, ad, ae, a4 int64
	var do, J, dp, K, dq, af, dr, ag, ds, dt, ah, fQ, du, a5, a6, dv int64
	var dw, dx, dy, dz, dA, dB, fR, dC, dD, ai, fS, dE, dF, fT, dG, dH int64
	var dI, fU, dJ, dK, dL, fV, fW, dM, dN, fX, dO, dP, fY, fZ, B, a7 int64
	var C, X, Y, o, L, p, N, aw, q, a8, ax, aj, ak, a9, dQ, O int64
	var dR, P, dS, al, dT, am, dU, dV, an, f0, dW, ba, bb, dX, dY, dZ int64
	var d0, d1, d2, d3, f1, d4, d5, ao, f2, d6, d7, f3, d8, d9, ea, f4 int64
	var eb, ec, ed, f5, f6, ee, ef, f7, eg, eh, f8, f9, D, r, ap, E int64
	var s, aq, bc, Q, t, Z, f, ei, d, ej, e, aa, bd, ay, be, R int64
	var ek, g, el, h, az, em, en, i, ga, eo, bf, bg, ep, eq, er, es int64
	var et, eu, ev, gb, ew, ex, j, gc, ey, ez, gd, eA, eB, eC, ge, aA int64
	var eD, eE, gf, gg, eF, eG, gh, eH, eI, eJ, gi, gj, F, bh, G, ab int64
	var ac, u, S, v, T, aB, w, bi, aC, ar, as, bj, eK, eL, eM, eN int64
	var eO, eP, gk, eQ, bk, bl, eR, eS, eT, eU, eV, eW, eX, gl, eY, eZ int64
	var gm, e0, e1, gn, e2, e3, e4, gp, e5, e6, gq, gr, e7, e8, gs, e9 int64
	var fa, gt, gu int64
	fb = m.G0
	b = fb - 48
	m.G0 = b
	bm = 24
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(l1+bn)))
	x = 1
	z = base.I64_extend_i32_s(bo << (uint(x) % 32))
	a2 = base.I64_extend_i32_s(bo)
	bp = 16
	bq = *(*int32)(unsafe.Add(a, uint32(l1+bp)))
	A = base.I64_extend_i32_s(bq)
	br = 8
	bs = *(*int32)(unsafe.Add(a, uint32(l1+br)))
	V = base.I64_extend_i32_s(bs << (uint(x) % 32))
	bt = 20
	aD = *(*int32)(unsafe.Add(a, uint32(l1+bt)))
	W = base.I64_extend_i32_s(aD << (uint(x) % 32))
	bu = 4
	bv = *(*int32)(unsafe.Add(a, uint32(l1+bu)))
	k = base.I64_extend_i32_s(bv << (uint(x) % 32))
	aE = *(*int32)(unsafe.Add(a, uint32(l1+bm)))
	H = base.I64_extend_i32_s(aE)
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = base.I64_extend_i32_s(bw << (uint(x) % 32))
	bx = 32
	by = *(*int32)(unsafe.Add(a, uint32(l1+bx)))
	bz = 19
	I = base.I64_extend_i32_s(by * bz)
	au = base.I64_extend_i32_s(by)
	bA = 36
	bB = *(*int32)(unsafe.Add(a, uint32(l1+bA)))
	aF = 38
	n = base.I64_extend_i32_s(bB * aF)
	bC = 28
	aG = *(*int32)(unsafe.Add(a, uint32(l1+bC)))
	a3 = base.I64_extend_i32_s(aG << (uint(x) % 32))
	av = base.I64_extend_i32_s(aD)
	ad = base.I64_extend_i32_s(bs)
	ae = base.I64_extend_i32_s(aG * aF)
	a4 = base.I64_extend_i32_s(aG)
	do = k*z + ad*ad + l*A + ae*a4 + I*base.I64_extend_i32_s(aE<<(uint(x)%32)) + n*W
	J = 33554432
	dp = do + J
	K = 26
	dq = k*A + V*a2 + av*l + I*a3 + n*H + dp>>(uint(K)%64)
	af = 16777216
	dr = dq + af
	ag = 25
	ds = z*a2 + A*V + W*k + H*l + I*au + n*a3 + dr>>(uint(ag)%64)
	dt = ds + J
	ah = 4227858432
	fQ = ds - dt&ah
	*(*uint32)(unsafe.Add(a, uint32(l0+bm))) = uint32(fQ)
	du = base.I64_extend_i32_s(bv)
	a5 = base.I64_extend_i32_s(aE * bz)
	a6 = base.I64_extend_i32_s(bq << (uint(x) % 32))
	dv = base.I64_extend_i32_s(bw)
	dw = base.I64_extend_i32_s(aD*aF)*av + dv*dv + a5*a6 + z*ae + I*V + k*n
	dx = dw + J
	dy = W*a5 + l*du + A*ae + I*z + n*ad + dx>>(uint(K)%64)
	dz = dy + af
	dA = l*ad + k*du + a5*H + W*ae + I*a6 + n*z + dz>>(uint(ag)%64)
	dB = dA + J
	fR = dA - dB&ah
	*(*uint32)(unsafe.Add(a, uint32(l0+br))) = uint32(fR)
	dC = V*av + A*z + k*H + l*a4 + n*au + dt>>(uint(K)%64)
	dD = dC + af
	ai = 4261412864
	fS = dC - dD&ai
	*(*uint32)(unsafe.Add(a, uint32(l0+bC))) = uint32(fS)
	dE = l*a2 + k*ad + H*ae + I*W + n*A + dB>>(uint(K)%64)
	dF = dE + af
	fT = dE - dF&ai
	*(*uint32)(unsafe.Add(a, uint32(l0+bn))) = uint32(fT)
	dG = base.I64_extend_i32_s(bB)
	dH = H*V + A*A + z*W + k*a3 + l*au + n*dG + dD>>(uint(ag)%64)
	dI = dH + J
	fU = dH - dI&ah
	*(*uint32)(unsafe.Add(a, uint32(l0+bx))) = uint32(fU)
	dJ = -67108864
	dK = do - dp&dJ + dF>>(uint(ag)%64)
	dL = dK + J
	fV = dq - dr&ai + int64(uint64(dL)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+bt))) = uint32(fV)
	fW = dK - dL&ah
	*(*uint32)(unsafe.Add(a, uint32(l0+bp))) = uint32(fW)
	dM = z*H + av*a6 + V*a4 + k*au + l*dG + dI>>(uint(K)%64)
	dN = dM + af
	fX = dM - dN&ai
	*(*uint32)(unsafe.Add(a, uint32(l0+bA))) = uint32(fX)
	dO = dw - dx&dJ + dN>>(uint(ag)%64)*19
	dP = dO + J
	fY = dy - dz&ai + int64(uint64(dP)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+bu))) = uint32(fY)
	fZ = dO - dP&ah
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(fZ)
	aH = l0 + 80
	bD = l1 + 40
	bE = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	y = 1
	B = base.I64_extend_i32_s(bE << (uint(y) % 32))
	a7 = base.I64_extend_i32_s(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	C = base.I64_extend_i32_s(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	X = base.I64_extend_i32_s(bG << (uint(y) % 32))
	aI = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	Y = base.I64_extend_i32_s(aI << (uint(y) % 32))
	bH = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	o = base.I64_extend_i32_s(bH << (uint(y) % 32))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	L = base.I64_extend_i32_s(aJ)
	bI = *(*int32)(unsafe.Add(a, uint32(bD)))
	p = base.I64_extend_i32_s(bI << (uint(y) % 32))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+72)))
	bK = 19
	N = base.I64_extend_i32_s(bJ * bK)
	aw = base.I64_extend_i32_s(bJ)
	bL = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	aK = 38
	q = base.I64_extend_i32_s(bL * aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l1+68)))
	a8 = base.I64_extend_i32_s(aL << (uint(y) % 32))
	ax = base.I64_extend_i32_s(aI)
	aj = base.I64_extend_i32_s(bG)
	ak = base.I64_extend_i32_s(aL * aK)
	a9 = base.I64_extend_i32_s(aL)
	dQ = o*B + aj*aj + p*C + ak*a9 + N*base.I64_extend_i32_s(aJ<<(uint(y)%32)) + q*Y
	O = 33554432
	dR = dQ + O
	P = 26
	dS = o*C + X*a7 + ax*p + N*a8 + q*L + dR>>(uint(P)%64)
	al = 16777216
	dT = dS + al
	am = 25
	dU = B*a7 + C*X + Y*o + L*p + N*aw + q*a8 + dT>>(uint(am)%64)
	dV = dU + O
	an = 4227858432
	f0 = dU - dV&an
	*(*uint32)(unsafe.Add(a, uint32(l0+104))) = uint32(f0)
	dW = base.I64_extend_i32_s(bH)
	ba = base.I64_extend_i32_s(aJ * bK)
	bb = base.I64_extend_i32_s(bF << (uint(y) % 32))
	dX = base.I64_extend_i32_s(bI)
	dY = base.I64_extend_i32_s(aI*aK)*ax + dX*dX + ba*bb + B*ak + N*X + o*q
	dZ = dY + O
	d0 = Y*ba + p*dW + C*ak + N*B + q*aj + dZ>>(uint(P)%64)
	d1 = d0 + al
	d2 = p*aj + o*dW + ba*L + Y*ak + N*bb + q*B + d1>>(uint(am)%64)
	d3 = d2 + O
	f1 = d2 - d3&an
	*(*uint32)(unsafe.Add(a, uint32(l0+88))) = uint32(f1)
	d4 = X*ax + C*B + o*L + p*a9 + q*aw + dV>>(uint(P)%64)
	d5 = d4 + al
	ao = 4261412864
	f2 = d4 - d5&ao
	*(*uint32)(unsafe.Add(a, uint32(l0+108))) = uint32(f2)
	d6 = p*a7 + o*aj + L*ak + N*Y + q*C + d3>>(uint(P)%64)
	d7 = d6 + al
	f3 = d6 - d7&ao
	*(*uint32)(unsafe.Add(a, uint32(l0+92))) = uint32(f3)
	d8 = base.I64_extend_i32_s(bL)
	d9 = L*X + C*C + B*Y + o*a8 + p*aw + q*d8 + d5>>(uint(am)%64)
	ea = d9 + O
	f4 = d9 - ea&an
	*(*uint32)(unsafe.Add(a, uint32(l0+112))) = uint32(f4)
	eb = -67108864
	ec = dQ - dR&eb + d7>>(uint(am)%64)
	ed = ec + O
	f5 = dS - dT&ao + int64(uint64(ed)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+100))) = uint32(f5)
	f6 = ec - ed&an
	*(*uint32)(unsafe.Add(a, uint32(l0+96))) = uint32(f6)
	ee = B*L + ax*bb + X*a9 + o*aw + p*d8 + ea>>(uint(P)%64)
	ef = ee + al
	f7 = ee - ef&ao
	*(*uint32)(unsafe.Add(a, uint32(l0+116))) = uint32(f7)
	eg = dY - dZ&eb + ef>>(uint(am)%64)*19
	eh = eg + O
	f8 = d0 - d1&ao + int64(uint64(eh)>>(uint(P)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+84))) = uint32(f8)
	f9 = eg - eh&an
	*(*uint32)(unsafe.Add(a, uint32(aH))) = uint32(f9)
	aM = l0 + 120
	bM = 24
	bN = 12
	bO = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	c = 1
	D = base.I64_extend_i32_s(bO << (uint(c) % 32))
	bP = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	r = base.I64_extend_i32_s(bQ << (uint(c) % 32))
	bR = 8
	bS = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	ap = base.I64_extend_i32_s(bS)
	bT = 16
	bU = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	E = base.I64_extend_i32_s(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	s = base.I64_extend_i32_s(bV << (uint(c) % 32))
	bW = 28
	aN = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	U = 38
	aq = base.I64_extend_i32_s(aN * U)
	bc = base.I64_extend_i32_s(aN)
	bX = 32
	bY = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	at = 19
	Q = base.I64_extend_i32_s(bY * at)
	aO = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	bZ = 36
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+116)))
	t = base.I64_extend_i32_s(b0 * U)
	b1 = 20
	aP = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	Z = base.I64_extend_i32_s(aP << (uint(c) % 32))
	f = 1
	ei = (D*r + ap*ap + E*s + aq*bc + Q*base.I64_extend_i32_s(aO<<(uint(c)%32)) + t*Z) << (uint(f) % 64)
	d = 33554432
	ej = ei + d
	e = 26
	aa = base.I64_extend_i32_s(bS << (uint(c) % 32))
	bd = base.I64_extend_i32_s(bO)
	ay = base.I64_extend_i32_s(aP)
	be = base.I64_extend_i32_s(aN << (uint(c) % 32))
	R = base.I64_extend_i32_s(aO)
	ek = ej>>(uint(e)%64) + (r*E+aa*bd+ay*s+Q*be+t*R)<<(uint(f)%64)
	g = 16777216
	el = ek + g
	h = 25
	az = base.I64_extend_i32_s(bY)
	em = el>>(uint(h)%64) + (D*bd+E*aa+r*Z+s*R+Q*az+t*be)<<(uint(f)%64)
	en = em + d
	i = 4227858432
	ga = em - en&i
	*(*uint32)(unsafe.Add(a, uint32(l0+144))) = uint32(ga)
	eo = base.I64_extend_i32_s(bV)
	bf = base.I64_extend_i32_s(aO * at)
	bg = base.I64_extend_i32_s(bU << (uint(c) % 32))
	ep = (base.I64_extend_i32_s(aP*U)*ay + eo*eo + bf*bg + D*aq + Q*aa + r*t) << (uint(f) % 64)
	eq = ep + d
	er = base.I64_extend_i32_s(bQ)
	es = eq>>(uint(e)%64) + (bf*Z+s*er+E*aq+Q*D+t*ap)<<(uint(f)%64)
	et = es + g
	eu = et>>(uint(h)%64) + (s*ap+r*er+bf*R+Z*aq+Q*bg+t*D)<<(uint(f)%64)
	ev = eu + d
	gb = eu - ev&i
	*(*uint32)(unsafe.Add(a, uint32(l0+128))) = uint32(gb)
	ew = (aa*ay+E*D+r*R+s*bc+t*az)<<(uint(f)%64) + en>>(uint(e)%64)
	ex = ew + g
	j = 4261412864
	gc = ew - ex&j
	*(*uint32)(unsafe.Add(a, uint32(l0+148))) = uint32(gc)
	ey = (s*bd+r*ap+R*aq+Q*Z+t*E)<<(uint(f)%64) + ev>>(uint(e)%64)
	ez = ey + g
	gd = ey - ez&j
	*(*uint32)(unsafe.Add(a, uint32(l0+132))) = uint32(gd)
	eA = base.I64_extend_i32_s(b0)
	eB = (R*aa+E*E+D*Z+r*be+s*az+t*eA)<<(uint(f)%64) + ex>>(uint(h)%64)
	eC = eB + d
	ge = eB - eC&i
	*(*uint32)(unsafe.Add(a, uint32(l0+152))) = uint32(ge)
	aA = -67108864
	eD = ei - ej&aA + ez>>(uint(h)%64)
	eE = eD + d
	gf = ek - el&j + int64(uint64(eE)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+140))) = uint32(gf)
	gg = eD - eE&i
	*(*uint32)(unsafe.Add(a, uint32(l0+136))) = uint32(gg)
	eF = (D*R+ay*bg+aa*bc+r*az+s*eA)<<(uint(f)%64) + eC>>(uint(e)%64)
	eG = eF + g
	gh = eF - eG&j
	*(*uint32)(unsafe.Add(a, uint32(l0+156))) = uint32(gh)
	eH = 19
	eI = ep - eq&aA + eG>>(uint(h)%64)*eH
	eJ = eI + d
	gi = es - et&j + int64(uint64(eJ)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+124))) = uint32(gi)
	gj = eI - eJ&i
	*(*uint32)(unsafe.Add(a, uint32(aM))) = uint32(gj)
	fc = *(*int32)(unsafe.Add(a, uint32(bD)))
	b2 = 44
	fd = *(*int32)(unsafe.Add(a, uint32(l1+b2)))
	fe = *(*int32)(unsafe.Add(a, uint32(l1+bP)))
	b3 = 48
	ff = *(*int32)(unsafe.Add(a, uint32(l1+b3)))
	fg = *(*int32)(unsafe.Add(a, uint32(l1+bR)))
	b4 = 52
	fh = *(*int32)(unsafe.Add(a, uint32(l1+b4)))
	fi = *(*int32)(unsafe.Add(a, uint32(l1+bN)))
	b5 = 56
	fj = *(*int32)(unsafe.Add(a, uint32(l1+b5)))
	fk = *(*int32)(unsafe.Add(a, uint32(l1+bT)))
	b6 = 60
	fl = *(*int32)(unsafe.Add(a, uint32(l1+b6)))
	fm = *(*int32)(unsafe.Add(a, uint32(l1+b1)))
	b7 = -64
	fn = *(*int32)(unsafe.Add(a, uint32(l1-b7)))
	fo = *(*int32)(unsafe.Add(a, uint32(l1+bM)))
	b8 = 68
	fp = *(*int32)(unsafe.Add(a, uint32(l1+b8)))
	fq = *(*int32)(unsafe.Add(a, uint32(l1+bW)))
	b9 = 72
	fr = *(*int32)(unsafe.Add(a, uint32(l1+b9)))
	fs = *(*int32)(unsafe.Add(a, uint32(l1+bX)))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = 76
	aQ = l0 + ca
	fu = *(*int32)(unsafe.Add(a, uint32(l1+ca)))
	fv = *(*int32)(unsafe.Add(a, uint32(l1+bZ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fu + fv
	aR = l0 + b9
	*(*int32)(unsafe.Add(a, uint32(aR))) = fr + fs
	aS = l0 + b8
	*(*int32)(unsafe.Add(a, uint32(aS))) = fp + fq
	cb = l0 - b7
	*(*int32)(unsafe.Add(a, uint32(cb))) = fn + fo
	aT = l0 + b6
	*(*int32)(unsafe.Add(a, uint32(aT))) = fl + fm
	aU = l0 + b5
	*(*int32)(unsafe.Add(a, uint32(aU))) = fj + fk
	aV = l0 + b4
	*(*int32)(unsafe.Add(a, uint32(aV))) = fh + fi
	aW = l0 + b3
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff + fg
	aX = l0 + b2
	*(*int32)(unsafe.Add(a, uint32(aX))) = fd + fe
	cc = l0 + 40
	aY = fc + ft
	*(*int32)(unsafe.Add(a, uint32(cc))) = aY
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	F = base.I64_extend_i32_s(cd << (uint(c) % 32))
	bh = base.I64_extend_i32_s(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(aU)))
	G = base.I64_extend_i32_s(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(aW)))
	ab = base.I64_extend_i32_s(cf << (uint(c) % 32))
	aZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	ac = base.I64_extend_i32_s(aZ << (uint(c) % 32))
	cg = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = base.I64_extend_i32_s(cg << (uint(c) % 32))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	S = base.I64_extend_i32_s(a0)
	v = base.I64_extend_i32_s(aY << (uint(c) % 32))
	ch = *(*int32)(unsafe.Add(a, uint32(aR)))
	T = base.I64_extend_i32_s(ch * at)
	aB = base.I64_extend_i32_s(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = base.I64_extend_i32_s(ci * U)
	a1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	bi = base.I64_extend_i32_s(a1 << (uint(c) % 32))
	aC = base.I64_extend_i32_s(aZ)
	ar = base.I64_extend_i32_s(cf)
	as = base.I64_extend_i32_s(a1 * U)
	bj = base.I64_extend_i32_s(a1)
	eK = u*F + ar*ar + v*G + as*bj + T*base.I64_extend_i32_s(a0<<(uint(c)%32)) + w*ac
	eL = eK + d
	eM = u*G + ab*bh + aC*v + T*bi + w*S + eL>>(uint(e)%64)
	eN = eM + g
	eO = F*bh + G*ab + ac*u + S*v + T*aB + w*bi + eN>>(uint(h)%64)
	eP = eO + d
	gk = eO - eP&i
	*(*uint32)(unsafe.Add(a, uint32(b+bM))) = uint32(gk)
	eQ = base.I64_extend_i32_s(cg)
	bk = base.I64_extend_i32_s(a0 * at)
	bl = base.I64_extend_i32_s(ce << (uint(c) % 32))
	eR = base.I64_extend_i32_s(aY)
	eS = base.I64_extend_i32_s(aZ*U)*aC + eR*eR + bk*bl + F*as + T*ab + u*w
	eT = eS + d
	eU = ac*bk + v*eQ + G*as + T*F + w*ar + eT>>(uint(e)%64)
	eV = eU + g
	eW = v*ar + u*eQ + bk*S + ac*as + T*bl + w*F + eV>>(uint(h)%64)
	eX = eW + d
	gl = eW - eX&i
	*(*uint32)(unsafe.Add(a, uint32(b+bR))) = uint32(gl)
	eY = ab*aC + G*F + u*S + v*bj + w*aB + eP>>(uint(e)%64)
	eZ = eY + g
	gm = eY - eZ&j
	*(*uint32)(unsafe.Add(a, uint32(b+bW))) = uint32(gm)
	e0 = v*bh + u*ar + S*as + T*ac + w*G + eX>>(uint(e)%64)
	e1 = e0 + g
	gn = e0 - e1&j
	*(*uint32)(unsafe.Add(a, uint32(b+bN))) = uint32(gn)
	e2 = base.I64_extend_i32_s(ci)
	e3 = S*ab + G*G + F*ac + u*bi + v*aB + w*e2 + eZ>>(uint(h)%64)
	e4 = e3 + d
	gp = e3 - e4&i
	*(*uint32)(unsafe.Add(a, uint32(b+bX))) = uint32(gp)
	e5 = eK - eL&aA + e1>>(uint(h)%64)
	e6 = e5 + d
	gq = eM - eN&j + int64(uint64(e6)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+b1))) = uint32(gq)
	gr = e5 - e6&i
	*(*uint32)(unsafe.Add(a, uint32(b+bT))) = uint32(gr)
	e7 = F*S + aC*bl + ab*bj + u*aB + v*e2 + e4>>(uint(e)%64)
	e8 = e7 + g
	gs = e7 - e8&j
	*(*uint32)(unsafe.Add(a, uint32(b+bZ))) = uint32(gs)
	e9 = eS - eT&aA + e8>>(uint(h)%64)*eH
	fa = e9 + d
	gt = eU - eV&j + int64(uint64(fa)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+bP))) = uint32(gt)
	gu = e9 - fa&i
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(gu)
	cj = *(*int32)(unsafe.Add(a, uint32(aH)))
	ck = l0 + 4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = l0 + 84
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = l0 + 8
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = l0 + 88
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = l0 + 12
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = l0 + 92
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = l0 + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = l0 + 96
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = l0 + 20
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = l0 + 100
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = l0 + 24
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = l0 + 104
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = l0 + 28
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = l0 + 108
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = l0 + 32
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = l0 + 112
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = l0 + 116
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = l0 + 36
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = cS - cU
	*(*int32)(unsafe.Add(a, uint32(cR))) = cV
	cW = cP - cN
	*(*int32)(unsafe.Add(a, uint32(cO))) = cW
	cX = cL - cJ
	*(*int32)(unsafe.Add(a, uint32(cK))) = cX
	cY = cH - cF
	*(*int32)(unsafe.Add(a, uint32(cG))) = cY
	cZ = cD - cB
	*(*int32)(unsafe.Add(a, uint32(cC))) = cZ
	c0 = cz - cx
	*(*int32)(unsafe.Add(a, uint32(cy))) = c0
	c1 = cv - ct
	*(*int32)(unsafe.Add(a, uint32(cu))) = c1
	c2 = cr - cp
	*(*int32)(unsafe.Add(a, uint32(cq))) = c2
	c3 = cn - cl
	*(*int32)(unsafe.Add(a, uint32(cm))) = c3
	c4 = cj - cQ
	*(*int32)(unsafe.Add(a, uint32(aH))) = c4
	c5 = cS + cU
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c5
	c6 = cN + cP
	*(*int32)(unsafe.Add(a, uint32(aR))) = c6
	c7 = cJ + cL
	*(*int32)(unsafe.Add(a, uint32(aS))) = c7
	c8 = cF + cH
	*(*int32)(unsafe.Add(a, uint32(cb))) = c8
	c9 = cB + cD
	*(*int32)(unsafe.Add(a, uint32(aT))) = c9
	da = cx + cz
	*(*int32)(unsafe.Add(a, uint32(aU))) = da
	db = ct + cv
	*(*int32)(unsafe.Add(a, uint32(aV))) = db
	dc = cp + cr
	*(*int32)(unsafe.Add(a, uint32(aW))) = dc
	dd = cl + cn
	*(*int32)(unsafe.Add(a, uint32(aX))) = dd
	de = cj + cQ
	*(*int32)(unsafe.Add(a, uint32(cc))) = de
	fw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cM))) = fw - c6
	fx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cI))) = fx - c7
	fy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cE))) = fy - c8
	fz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cA))) = fz - c9
	fA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(cw))) = fA - da
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fB - db
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(co))) = fC - dc
	fD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ck))) = fD - dd
	fE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = fE - de
	fF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cT))) = fF - c5
	fG = *(*int32)(unsafe.Add(a, uint32(aM)))
	df = l0 + 124
	fH = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = l0 + 128
	fI = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = l0 + 132
	fJ = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = l0 + 136
	fK = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = l0 + 140
	fL = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = l0 + 144
	fM = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = l0 + 148
	fN = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = l0 + 152
	fO = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = l0 + 156
	fP = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = fP - cV
	*(*int32)(unsafe.Add(a, uint32(dm))) = fO - cW
	*(*int32)(unsafe.Add(a, uint32(dl))) = fN - cX
	*(*int32)(unsafe.Add(a, uint32(dk))) = fM - cY
	*(*int32)(unsafe.Add(a, uint32(dj))) = fL - cZ
	*(*int32)(unsafe.Add(a, uint32(di))) = fK - c0
	*(*int32)(unsafe.Add(a, uint32(dh))) = fJ - c1
	*(*int32)(unsafe.Add(a, uint32(dg))) = fI - c2
	*(*int32)(unsafe.Add(a, uint32(df))) = fH - c3
	*(*int32)(unsafe.Add(a, uint32(aM))) = fG - c4
	m.G0 = b + 48
	return
}
func Fn27481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, c, b, cB, cC, T, cD, cE, a7, a8, cF, U, E, V, au, a9 int32
	var ba, cG, av, W, aw, ax, cH, bb, X, bc, ay, g, h, bd, be, cI int32
	var cJ, bf, bg, cK, cL, bh, bi, F, cM, cN, bj, G, Y, H, az, Z int32
	var bk, bl, cO, aA, aa, aB, aC, cP, bm, ab, bn, aD, i, j, bo, cQ int32
	var bp, bq, cR, cS, br, cT, bs, bt, I, cU, cV, bu, J, ac, K, aE int32
	var ad, bv, bw, cW, aF, ae, aG, aH, cX, bx, af, by, aI, k, l, bz int32
	var cY, bA, bB, cZ, c0, bC, c1, bD, bE, L, c2, c3, bF, N, ag, O int32
	var aJ, ah, bG, bH, c4, aK, ai, aL, aM, c5, bI, aj, bJ, aN, n, o int32
	var bK, c6, bL, bM, c7, c8, bN, c9, bO, bP, aO, aP, bQ, bR, aQ, p int32
	var ak, q, da, db, dc, bS, bT, bU, r, aR, s, al, dd, de, df, bV int32
	var bW, bX, t, aS, u, am, dg, dh, di, bY, bZ, b0, v, aT, w, an int32
	var dj, dk, dl, b1, b2, b3, x, aU, y, ao, dm, dn, do, b4, b5, b6 int32
	var z, aV, A, ap, dp, dq, dr, b7, b8, b9, P, ca, Q, cb, ds, cc int32
	var aW, aq, cd, e, f, dt, du, d, aX, ce, B, ar, aY, cf, cg, ch int32
	var aZ, ci, cj, ck, cl, R, S, cm, cn, a0, a1, co, dv, a2, cp, cq int32
	var cr, a3, cs, C, D, ct, dw, cu, cv, dx, dy, cw, dz, cx, cy, as int32
	var a4, cz, a5, a6, cA, dA int32
	var dB, dC int64
	_, _, _, _, _, _, _ = dc, df, di, dl, do, dr, ds
	at = 0
	c = m.G0
	b = c + -64
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if dB|(dC^4294901760) != 0 {
		goto j
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	U = cF
	E = at
	V = b
	au = 1
k:
	a9 = 10
	ba = base.I32_div_u_s(U, a9)
	cG = U - ba*a9 | 48
	*(*uint8)(unsafe.Add(a, uint32(E+(c+-4)))) = uint8(cG)
	av = 1
	W = E + av
	if 9 < uint32(U) {
		U = ba
		E = W
		V = V + av
		au = au + av
		goto k
	}
	if 2147483646 < uint32(E) {
		F = b
		goto b
	}
	if (V+1)&3 != 0 {
		goto l
	}
	bc = W
	ay = b
m:
	if uint32(E) < 3 {
		F = ay
		goto b
	}
	g = bc + b + 56
	h = ay
n:
	bd = 3
	be = h + bd
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+bd))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cJ)
	bf = 1
	bg = 2
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(g+bg))))
	*(*uint8)(unsafe.Add(a, uint32(h+bf))) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(g+bf))))
	*(*uint8)(unsafe.Add(a, uint32(h+bg))) = uint8(cL)
	bh = 4
	bi = h + bh
	if be != V {
		g = g - bh
		h = bi
		goto n
	}
	F = bi
b:
	cM = 46
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	bj = 1
	G = F + bj
	Y = cN
	H = 0
	az = bj
	Z = G
o:
	bk = 10
	bl = base.I32_div_u_s(Y, bk)
	cO = Y - bl*bk | 48
	*(*uint8)(unsafe.Add(a, uint32(H+(c+-4)))) = uint8(cO)
	aA = 1
	aa = H + aA
	if 9 < uint32(Y) {
		Y = bl
		H = aa
		az = az + aA
		Z = Z + aA
		goto o
	}
	if 2147483646 < uint32(H) {
		I = G
		goto c
	}
	if (Z-F)&3 != 0 {
		goto p
	}
	bn = aa
	aD = G
q:
	if uint32(H) < 3 {
		I = aD
		goto c
	}
	i = bn + b + 56
	j = aD
r:
	bo = 3
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+bo))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cQ)
	bp = 1
	bq = 2
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i+bq))))
	*(*uint8)(unsafe.Add(a, uint32(j+bp))) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(i+bp))))
	*(*uint8)(unsafe.Add(a, uint32(j+bq))) = uint8(cS)
	br = j + bo
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(cT)
	bs = 4
	bt = j + bs
	if br != Z {
		i = i - bs
		j = bt
		goto r
	}
	I = bt
c:
	cU = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	bu = 1
	J = I + bu
	ac = cV
	K = 0
	aE = bu
	ad = J
s:
	bv = 10
	bw = base.I32_div_u_s(ac, bv)
	cW = ac - bw*bv | 48
	*(*uint8)(unsafe.Add(a, uint32(K+(c+-4)))) = uint8(cW)
	aF = 1
	ae = K + aF
	if 9 < uint32(ac) {
		ac = bw
		K = ae
		aE = aE + aF
		ad = ad + aF
		goto s
	}
	if 2147483646 < uint32(K) {
		L = J
		goto d
	}
	if (ad-I)&3 != 0 {
		goto t
	}
	by = ae
	aI = J
u:
	if uint32(K) < 3 {
		L = aI
		goto d
	}
	k = by + b + 56
	l = aI
v:
	bz = 3
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k+bz))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cY)
	bA = 1
	bB = 2
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+bB))))
	*(*uint8)(unsafe.Add(a, uint32(l+bA))) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bA))))
	*(*uint8)(unsafe.Add(a, uint32(l+bB))) = uint8(c0)
	bC = l + bz
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(c1)
	bD = 4
	bE = l + bD
	if bC != ad {
		k = k - bD
		l = bE
		goto v
	}
	L = bE
d:
	c2 = 46
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	bF = 1
	N = L + bF
	ag = c3
	O = 0
	aJ = bF
	ah = N
w:
	bG = 10
	bH = base.I32_div_u_s(ag, bG)
	c4 = ag - bH*bG | 48
	*(*uint8)(unsafe.Add(a, uint32(O+(c+-4)))) = uint8(c4)
	aK = 1
	ai = O + aK
	if 9 < uint32(ag) {
		ag = bH
		O = ai
		aJ = aJ + aK
		ah = ah + aK
		goto w
	}
	if 2147483646 < uint32(O) {
		aO = N
		goto e
	}
	if (ah-L)&3 != 0 {
		goto x
	}
	bJ = ai
	aN = N
y:
	if uint32(O) < 3 {
		aO = aN
		goto e
	}
	n = bJ + b + 56
	o = aN
z:
	bK = 3
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bK))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(c6)
	bL = 1
	bM = 2
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bM))))
	*(*uint8)(unsafe.Add(a, uint32(o+bL))) = uint8(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bL))))
	*(*uint8)(unsafe.Add(a, uint32(o+bM))) = uint8(c8)
	bN = o + bK
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(c9)
	bO = 4
	bP = o + bO
	if ah != bN {
		n = n - bO
		o = bP
		goto z
	}
	aO = bP
e:
	aP = aO - b
	if uint32(aP) < 46 {
		goto A
	}
	return 0
f:
	if a6 != 0 {
		goto B
	}
C:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+cA))) = uint8(dA)
	return l0
A:
	a6 = aP + 1
	cA = aP
	goto f
g:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if da|db != 0 {
		goto D
	}
	if ak < 0 {
		goto E
	}
	bU = ak
F:
	r = q
	aR = aQ
	s = p + 1
	al = bU
G:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	if dd|de != 0 {
		goto H
	}
	if al < 0 {
		goto I
	}
	bX = al
J:
	t = r
	aS = aR
	u = s + 1
	am = bX
K:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if dg|dh != 0 {
		goto L
	}
	if am < 0 {
		goto M
	}
	b0 = am
N:
	v = t
	aT = aS
	w = u + 1
	an = b0
O:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1+10))))
	if dj|dk != 0 {
		goto P
	}
	if an < 0 {
		goto Q
	}
	b3 = an
R:
	x = v
	aU = aT
	y = w + 1
	ao = b3
S:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if dm|dn != 0 {
		goto T
	}
	if ao < 0 {
		goto U
	}
	b6 = ao
V:
	z = x
	aV = aU
	A = y + 1
	ap = b6
W:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	if dp|dq != 0 {
		goto X
	}
	if ap < 0 {
		goto Y
	}
	b9 = ap
Z:
	P = z
	ca = aV
	Q = A + 1
	cb = b9
aa:
	ds = base.B2i32(uint32(P) < uint32(Q))
	if uint32(P) < uint32(Q) {
		goto ab
	}
	cc = ca
ac:
	if uint32(P) < uint32(Q) {
		goto ad
	}
	aW = P
ae:
	if uint32(aW) < 2 {
		goto af
	}
	aq = cc
ag:
	cd = aq + aW
	e = b
	f = at
ah:
	if aq == f {
		goto ai
	}
	if f == 0 {
		d = e
		goto h
	}
	if base.B2i32(f == cd)&base.B2i32(0 <= aq) != 0 {
		d = e
		goto h
	}
	du = 58
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(du)
	d = e + 1
h:
	aX = 1
	ce = l1 + f<<(uint(aX)%32)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ce+aX))))
	aY = ar & 15
	if uint32(aY) < 10 {
		goto aj
	}
	cf = aY + 87
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cf)
	if uint32(ar|B<<8) < 16 {
		R = aX
		S = d
		goto a
	}
	cg = int32(uint32(ar) >> 4)
	if uint32(ar) < 160 {
		goto al
	}
	ch = cg + 87
am:
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(ch)
	if B == 0 {
		goto an
	}
	aZ = B & 15
	if uint32(aZ) < 10 {
		goto ao
	}
	ci = aZ + 87
ap:
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(ci)
	if uint32(B) < 16 {
		goto aq
	}
	cj = 4
	ck = int32(uint32(B) >> (uint(cj) % 32))
	if uint32(B) < 160 {
		goto ar
	}
	cl = ck + 87
as:
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(cl)
	R = cj
	S = d + 3
a:
	cm = S - d
	cn = (cm + 1) & 3
	if cn != 0 {
		goto at
	}
	a3 = d
	cs = R
au:
	if uint32(cm) < 3 {
		as = a3
		a4 = f
		goto i
	}
	C = a3
	D = cs + (c + -8)
av:
	ct = 3
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(D+ct))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(dw)
	cu = 1
	cv = 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(D+cv))))
	*(*uint8)(unsafe.Add(a, uint32(C+cu))) = uint8(dx)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(D+cu))))
	*(*uint8)(unsafe.Add(a, uint32(C+cv))) = uint8(dy)
	cw = C + ct
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(dz)
	cx = 4
	cy = C + cx
	if cw != S {
		C = cy
		D = D - cx
		goto av
	}
	as = cy
	a4 = f
i:
	cz = a4 + 1
	if cz < 8 {
		e = as
		f = cz
		goto ah
	}
	a5 = as - b
	if uint32(a5) < 46 {
		a6 = a5
		cA = a5
		goto f
	}
	return 0
aw:
	if T != 0 {
		goto ax
	}
	bQ = 2
ay:
	bR = 0
	aQ = -1
	p = bQ
	ak = base.B2i32(T != bR)
	q = bR
	goto g
j:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	T = cB | cC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if cD|cE == 0 {
		goto aw
	}
	a7 = -1
	if T != 0 {
		goto az
	}
	a8 = 0
aA:
	aQ = a8
	p = at
	ak = a7
	q = base.B2i32(T == 0)
	goto g
az:
	a8 = a7
	goto aA
l:
	aw = 0
	ax = c + -5
aB:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(W+ax))))
	*(*uint8)(unsafe.Add(a, uint32(aw+b))) = uint8(cH)
	bb = 1
	X = aw + bb
	if au&3 != X {
		aw = X
		ax = ax - bb
		goto aB
	}
	bc = W - X
	ay = X + b
	goto m
p:
	aB = 0
	aC = c + -5
aC:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+G))) = uint8(cP)
	bm = 1
	ab = aB + bm
	if az&3 != ab {
		aB = ab
		aC = aC - bm
		goto aC
	}
	bn = aa - ab
	aD = ab + G
	goto q
t:
	aG = 0
	aH = c + -5
aD:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+J))) = uint8(cX)
	bx = 1
	af = aG + bx
	if aE&3 != af {
		aG = af
		aH = aH - bx
		goto aD
	}
	by = ae - af
	aI = af + J
	goto u
x:
	aL = 0
	aM = c + -5
aE:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+N))) = uint8(c5)
	bI = 1
	aj = aL + bI
	if aJ&3 != aj {
		aL = aj
		aM = aM - bI
		goto aE
	}
	bJ = ai - aj
	aN = aj + N
	goto y
ax:
	bQ = 1
	goto ay
D:
	dc = base.B2i32(uint32(q) < uint32(p))
	if uint32(q) < uint32(p) {
		goto aF
	}
	bS = q
aG:
	if uint32(q) < uint32(p) {
		goto aH
	}
	bT = aQ
aI:
	r = bS
	aR = bT
	s = 0
	al = -1
	goto G
aF:
	bS = p
	goto aG
aH:
	bT = ak
	goto aI
E:
	bU = 2
	goto F
H:
	df = base.B2i32(uint32(r) < uint32(s))
	if uint32(r) < uint32(s) {
		goto aJ
	}
	bV = r
aK:
	if uint32(r) < uint32(s) {
		goto aL
	}
	bW = aR
aM:
	t = bV
	aS = bW
	u = 0
	am = -1
	goto K
aJ:
	bV = s
	goto aK
aL:
	bW = al
	goto aM
I:
	bX = 3
	goto J
L:
	di = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aN
	}
	bY = t
aO:
	if uint32(t) < uint32(u) {
		goto aP
	}
	bZ = aS
aQ:
	v = bY
	aT = bZ
	w = 0
	an = -1
	goto O
aN:
	bY = u
	goto aO
aP:
	bZ = am
	goto aQ
M:
	b0 = 4
	goto N
P:
	dl = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aR
	}
	b1 = v
aS:
	if uint32(v) < uint32(w) {
		goto aT
	}
	b2 = aT
aU:
	x = b1
	aU = b2
	y = 0
	ao = -1
	goto S
aR:
	b1 = w
	goto aS
aT:
	b2 = an
	goto aU
Q:
	b3 = 5
	goto R
T:
	do = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto aV
	}
	b4 = x
aW:
	if uint32(x) < uint32(y) {
		goto aX
	}
	b5 = aU
aY:
	z = b4
	aV = b5
	A = 0
	ap = -1
	goto W
aV:
	b4 = y
	goto aW
aX:
	b5 = ao
	goto aY
U:
	b6 = 6
	goto V
X:
	dr = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto aZ
	}
	b7 = z
a0:
	if uint32(z) < uint32(A) {
		goto a1
	}
	b8 = aV
a2:
	P = b7
	ca = b8
	Q = 0
	cb = -1
	goto aa
aZ:
	b7 = A
	goto a0
a1:
	b8 = ap
	goto a2
Y:
	b9 = 7
	goto Z
ab:
	cc = cb
	goto ac
ad:
	aW = Q
	goto ae
af:
	aq = -1
	goto ag
ai:
	dt = 14906
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dt)
	as = e + 2
	a4 = cd - 1
	goto i
aj:
	cf = aY | 48
	goto ak
al:
	ch = cg | 48
	goto am
an:
	R = 2
	S = d + 1
	goto a
ao:
	ci = aZ | 48
	goto ap
aq:
	R = 3
	S = d + 2
	goto a
ar:
	cl = ck | 48
	goto as
at:
	a0 = d
	a1 = R
	co = cn
a3:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(a1+(c+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dv)
	a2 = 1
	cp = a0 + a2
	cq = a1 - a2
	cr = co - a2
	if cr != 0 {
		a0 = cp
		a1 = cq
		co = cr
		goto a3
	}
	a3 = cp
	cs = cq
	goto au
B:
	base.MemoryCopy(m, l0, b, a6)
	goto C
}
func Fn27539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int64 {
	a := m.M
	var af, aG, ag, f7, cv, f8, b, f9, cw, cx, aH, ga, cy, gb, gc, gd int32
	var Y, ge, cz, cA, cB, gf, aI, cC, gg, cD, cE, cF, gh, aJ, gi, gj int32
	var cG, cH, cI, gk, aK, gl, gm, cJ, cK, cL, gn, aL, gp, cM, cN, cO int32
	var gq, aM, gr, gs, cP, cQ, cR, gt, aN, gu, gv, cS, cT, gw, aO, gx int32
	var cU, cV, gy, aP, gz, cW, cX, gA, aQ, gB, cY, cZ, c0, gC, aR, aS int32
	var gD, c1, c2, c3, gE, aT, ah, aU, gF, c4, c5, c6, gG, aV, gH, c7 int32
	var c8, c9, gI, aW, gJ, da, db, dc, gK, aX, gL, gM, dd, de, gN, aY int32
	var gO, df, dg, gP, aZ, ai, gQ, gR, gS, dh, di, dj, dk, gT, dl, gU int32
	var gV, gW, dm, gX, d, w, gY, gZ, g0, g1, g2, a0, dn, a1, g3, I int32
	var aj, h, ak, l, do, J, a2, g4, a3, a4, al, g5, g6, dp, g7, K int32
	var x, y, dq, dr, ds, r, s, z, dt, du, dv, dw, dx, dy, dz, A int32
	var dA, dB, g8, g9, am, a5, ha, hb, hc, dC, hd, he, hf, hg, B, hh int32
	var hi, hj, hk, a6, dD, a7, hl, L, an, i, ao, n, dE, N, a8, hm int32
	var a9, ba, ap, hn, ho, dF, hp, O, C, D, dG, dH, dI, t, u, E int32
	var dJ, dK, dL, dM, dN, dO, dP, F, dQ, dR, hq, hr, j, dS, hs, aq int32
	var ht, bb, dT, hu, P, hv, hw, hx, hy, dU, o, hz, bc, hA, dV, hB int32
	var bd, be, dW, dX, dY, dZ, ar, as, at, bf, Q, hC, hD, hE, k, d0 int32
	var hF, au, hG, bg, d1, hH, R, hI, hJ, hK, hL, d2, p, hM, bh, hN int32
	var d3, hO, bi, bj, d4, d5, d6, d7, av, aw, ax, bk, S, hP, hQ, hR int32
	var d8, bl, d9, ea, eb, T, Z, hS, hT, bm, ec, ed, ee, hU, U, bn int32
	var bo, ef, eg, G, eh, hV, ay, c, hW, hX, ei, ej, bp, hY, hZ, ek int32
	var h0, h1, el, h2, h3, em, en, h4, bq, h5, eo, h6, h7, h8, h9, ep int32
	var eq, ia, br, er, ib, ic, id, ie, es, ig, ih, et, ii, ij, eu, ik int32
	var il, im, in, bs, io, ip, bt, iq, ir, is, it, iu, iv, iw, ix, e int32
	var iy, iz, ev, iA, ew, iB, ex, bu, iC, ey, ez, iD, az, iE, iF, eA int32
	var iG, iH, eB, iI, eC, eD, iJ, bv, iK, eE, eF, iL, bw, iM, iN, iO int32
	var iP, iQ, eG, eH, eI, iR, aa, iS, bx, eJ, eK, V, ab, iT, iU, by int32
	var eL, eM, eN, iV, W, eO, bz, bA, eP, eQ, H, eR, iW, aA, f, eS int32
	var iX, eT, eU, eV, iY, bB, eW, iZ, i0, eX, i1, eY, eZ, bC, i2, e0 int32
	var i3, i4, i5, e1, e2, e3, i6, bD, e4, e5, i7, i8, i9, ja, jb, jc int32
	var jd, e6, e7, e8, je, bE, jf, jg, v, bF, e9, q, ac, aB, aC, ad int32
	var jh, bG, ae, aD, fa int32
	var ji, jj, fb, bH, bI, jk, fc, X, bJ, fd, jl, bK, fe, jm, bL, ff int64
	var jn, bM, fg, jo, bN, fh, jp, bO, fi, jq, bP, fj, jr, bQ, fk, js int64
	var bR, fl, jt, bS, fm, ju, bT, fn, jv, bU, fo, jw, bV, fp, jx, bW int64
	var fq, jy, bX, fr, jz, bY, fs, jA, ft, fu, fv, jB, jC, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, jD, jE, jF, aE, jG, bZ, fH, jH int64
	var jI, b0, fI, b1, jJ, jK, b2, fJ, jL, jM, b3, jN, b4, fK, jO, jP int64
	var b5, b6, fL, jQ, jR, jS, fM, fN, jT, b7, fO, jU, fP, jV, jW, b8 int64
	var fQ, jX, jY, b9, jZ, ca, fR, j0, j1, cb, j2, cc, fS, j3, j4, cd int64
	var fT, aF, ce, fU, j5, fV, cf, j6, cg, fW, j7, ch, fX, j8, j9, ci int64
	var cj, fY, ka, kb, ck, cl, fZ, kc, cm, f0, kd, cn, co, f1, f2, f3 int64
	var ke, cp, cq, f4, kf, cr, cs, kg, f5, ct, kh, cu, f6, ki, g int64
	_, _, _, _ = g4, hm, hv, hI
	af = m.G0
	aG = af + -64
	m.G0 = aG
	if l3 != 0 {
		goto bb
	}
	ag = 46
bc:
	if l2 != 0 {
		goto bd
	}
	cv = Fn27517(m, l1, base.I64_extend_i32_u(ag), af+-48, l6)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto b
	}
	if cv == 0 {
		goto j
	}
	b = cv
be:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f9 != 1 {
		goto z
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bI = bH + 4
	if uint64(bI) < uint64(bH) {
		goto z
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bI) <= uint64(jk) {
		goto bf
	}
z:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cw)
	aH = cw
A:
	ga = *(*int32)(unsafe.Add(a, uint32(aH)))
	if l3 != 0 {
		goto bg
	}
	cy = 9355682
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(cy)))
	if ga != gb {
		goto bi
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(l0))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = X
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Y
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -2118778880
	if l3 != 0 {
		goto bj
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ge != 1 {
		goto B
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bJ) {
		goto B
	}
	fd = bJ + 2
	jl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fd) <= uint64(jl) {
		goto bk
	}
B:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cz)
	aI = cz
C:
	cC = aI & 65535
bl:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(cC)
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gg != 1 {
		goto D
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bK) {
		goto D
	}
	fe = bK + 2
	jm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fe) <= uint64(jm) {
		goto bm
	}
D:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cD)
	aJ = cD
E:
	gi = aJ & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(gi)
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gj != 1 {
		goto F
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bL) {
		goto F
	}
	ff = bL + 2
	jn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ff) <= uint64(jn) {
		goto bn
	}
F:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cG)
	aK = cG
G:
	gl = aK & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(gl)
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gm != 1 {
		goto H
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bM) {
		goto H
	}
	fg = bM + 2
	jo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fg) <= uint64(jo) {
		goto bo
	}
H:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cJ)
	aL = cJ
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL & 65535
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gp != 1 {
		goto J
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bN) {
		goto J
	}
	fh = bN + 2
	jp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fh) <= uint64(jp) {
		goto bp
	}
J:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cM)
	aM = cM
K:
	gr = aM & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(gr)
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gs != 1 {
		goto L
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bO) {
		goto L
	}
	fi = bO + 2
	jq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fi) <= uint64(jq) {
		goto bq
	}
L:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cP)
	aN = cP
M:
	gu = aN & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(gu)
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gv != 1 {
		goto N
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bP) {
		goto N
	}
	fj = bP + 4
	jr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fj) <= uint64(jr) {
		goto br
	}
N:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cS)
	aO = cS
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aO
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gx != 1 {
		goto P
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bQ) {
		goto P
	}
	fk = bQ + 4
	js = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fk) <= uint64(js) {
		goto bs
	}
P:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cU)
	aP = cU
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_u(aP)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gz != 1 {
		goto R
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bR) {
		goto R
	}
	fl = bR + 4
	jt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fl) <= uint64(jt) {
		goto bt
	}
R:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cW)
	aQ = cW
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(aQ)
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gB != 1 {
		goto T
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bS) {
		goto T
	}
	fm = bS + 2
	ju = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fm) <= uint64(ju) {
		goto bu
	}
T:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cY)
	aR = cY
U:
	aS = aR & 65535
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gD != 1 {
		goto V
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bT) {
		goto V
	}
	fn = bT + 2
	jv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fn) <= uint64(jv) {
		goto bv
	}
V:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c1)
	aT = c1
W:
	ah = aT & 65535
	if l3 != 0 {
		goto bw
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gF != 1 {
		goto X
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bU) {
		goto X
	}
	fo = bU + 2
	jw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fo) <= uint64(jw) {
		goto bx
	}
X:
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c4)
	aV = c4
Y:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gH != 1 {
		goto Z
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bV) {
		goto Z
	}
	fp = bV + 2
	jx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fp) <= uint64(jx) {
		goto by
	}
Z:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c7)
	aW = c7
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aW & 65535
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gJ != 1 {
		goto ab
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bW) {
		goto ab
	}
	fq = bW + 2
	jy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fq) <= uint64(jy) {
		goto bz
	}
ab:
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(da)
	aX = da
ac:
	gL = aX & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(gL)
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gM != 1 {
		goto ad
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bX) {
		goto ad
	}
	fr = bX + 4
	jz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fr) <= uint64(jz) {
		goto bA
	}
ad:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dd)
	aY = dd
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aY
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gO != 1 {
		goto af
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bY) {
		goto af
	}
	fs = bY + 4
	jA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(fs) <= uint64(jA) {
		goto bB
	}
af:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(df)
	aZ = df
ag:
	ai = aV & 65535
	ft = base.I64_extend_i32_u(aZ)
bC:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ft
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gQ == 0 {
		goto bD
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dh
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	dj = 1
	if di&64 != 0 {
		goto bE
	}
	dk = dj
bF:
	gT = (dh - di&dj) & dk
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(gT)
	dl = ah + aS + ai
	fv = base.I64_extend_i32_u(dl)
	if l2 != 0 {
		goto bG
	}
	if b != 0 {
		goto bH
	}
bI:
	dm = Fn27517(m, l1, fv, 0, l6)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto b
	}
	if dm == 0 {
		goto j
	}
	d = dm
bJ:
	if aS == 0 {
		goto o
	}
	w = Fn27590(m, d, l1, aS, 1, l6)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	if w == 0 {
		goto bK
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if g2&8 == 0 {
		goto o
	}
	a0 = 0
	if w == a0 {
		goto bL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if dn == 0 {
		goto bM
	}
	dA = dn
bN:
	dB = dA
bO:
	if dB != 5 {
		goto o
	}
	if l6 != 0 {
		goto bP
	}
bQ:
	fy = -1
	if l2 != 0 {
		g = fy
		goto a
	}
	if d != 0 {
		goto bR
	}
bS:
	g = fy
a:
	m.G0 = aG - -64
	return g
bb:
	ag = 30
	goto bc
p:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if iq == 0 {
		goto bT
	}
	if l2 == 0 {
		goto bU
	}
bV:
	if l3 == 0 {
		goto q
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if iv&8 == 0 {
		goto q
	}
	aF = -1
	iw = Fn27653(m, l1, l4, 1)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto b
	}
	if iw != 0 {
		g = aF
		goto a
	}
	e = Fn27517(m, l1, 24, af+-48, l6)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto b
	}
	if e == 0 {
		g = aF
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iz != 1 {
		goto ah
	}
	ce = *(*int64)(unsafe.Add(a, uint32(e)+16))
	fU = ce + 4
	if uint64(fU) < uint64(ce) {
		goto ah
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fU) <= uint64(j5) {
		goto bW
	}
ah:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ev)
	ew = ev
bX:
	iB = *(*int32)(unsafe.Add(a, uint32(ew)))
	if iB == 134695760 {
		goto bY
	}
bZ:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iC != 1 {
		goto ai
	}
	cg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551611 < uint64(cg) {
		goto ai
	}
	fW = cg + 4
	j7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fW) <= uint64(j7) {
		goto b0
	}
ai:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ey)
	az = ey
aj:
	if bt != 0 {
		goto b1
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iI != 1 {
		goto ak
	}
	cl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551611 < uint64(cl) {
		goto ak
	}
	fZ = cl + 4
	kc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fZ) <= uint64(kc) {
		goto b2
	}
ak:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eC)
	bv = eC
al:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iK != 1 {
		goto am
	}
	cm = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551611 < uint64(cm) {
		goto am
	}
	f0 = cm + 4
	kd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(f0) <= uint64(kd) {
		goto b3
	}
am:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(eE)
	bw = eE
an:
	cn = base.I64_extend_i32_u(bv)
	co = base.I64_extend_i32_u(bw)
b4:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iM == 0 {
		goto b5
	}
	if e != 0 {
		goto b6
	}
b7:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if az != eG {
		goto b8
	}
	eH = 0
b9:
	if eH != 0 {
		goto ao
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(d8)))
	if base.B2i32(f1 != 0)&base.B2i32(cn != f1) != 0 {
		goto ao
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if f2 == 0 {
		goto ap
	}
	if co == f2 {
		goto ap
	}
ao:
	eI = 21
	if l6 != 0 {
		goto ca
	}
cb:
	g = aF
	goto a
j:
	g = -1
	goto a
bd:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if f7 == 1 {
		goto cc
	}
	fb = 0
cd:
	if uint64(base.I64_extend_i32_u(ag)) <= uint64(fb) {
		b = l2
		goto be
	}
	if l6 != 0 {
		goto ce
	}
cf:
	g = -1
	goto a
cc:
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	fb = ji - jj
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 19
	goto cf
b:
	return 0
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cx != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
		aH = cx + base.I32_wrap_i64(bH)
		goto A
	}
	aH = 0
	goto A
bg:
	cy = 9355677
	goto bh
bi:
	if l6 != 0 {
		goto cg
	}
ch:
	fc = -1
	if l2 != 0 {
		g = fc
		goto a
	}
	if b != 0 {
		goto ci
	}
cj:
	g = fc
	goto a
cg:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 19
	goto ch
ci:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gc == 1 {
		goto ck
	}
cl:
	Fn27978(m, b)
	a = m.M
	goto cj
ck:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, gd)
	a = m.M
	goto cl
bj:
	cC = 0
	goto bl
bk:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cB == cA {
		aI = cA
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fd
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(cB+base.I32_wrap_i64(bJ)))))
	aI = gf
	goto C
bm:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cF == cE {
		aJ = cE
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fe
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(cF+base.I32_wrap_i64(bK)))))
	aJ = gh
	goto E
bn:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cI == cH {
		aK = cH
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ff
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(cI+base.I32_wrap_i64(bL)))))
	aK = gk
	goto G
bo:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cL == cK {
		aL = cK
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fg
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(cL+base.I32_wrap_i64(bM)))))
	aL = gn
	goto I
bp:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cO == cN {
		aM = cN
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fh
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(cO+base.I32_wrap_i64(bN)))))
	aM = gq
	goto K
bq:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cR == cQ {
		aN = cQ
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fi
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(cR+base.I32_wrap_i64(bO)))))
	aN = gt
	goto M
br:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cT != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fj
		gw = *(*int32)(unsafe.Add(a, uint32(cT+base.I32_wrap_i64(bP))))
		aO = gw
		goto O
	}
	aO = 0
	goto O
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cV != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fk
		gy = *(*int32)(unsafe.Add(a, uint32(cV+base.I32_wrap_i64(bQ))))
		aP = gy
		goto Q
	}
	aP = 0
	goto Q
bt:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cX != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fl
		gA = *(*int32)(unsafe.Add(a, uint32(cX+base.I32_wrap_i64(bR))))
		aQ = gA
		goto S
	}
	aQ = 0
	goto S
bu:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c0 == cZ {
		aR = cZ
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fm
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(c0+base.I32_wrap_i64(bS)))))
	aR = gC
	goto U
bv:
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c3 == c2 {
		aT = c2
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(c3+base.I32_wrap_i64(bT)))))
	aT = gE
	goto W
bw:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aU
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aU
	ai = 0
	ft = 0
	goto bC
bx:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c6 == c5 {
		aV = c5
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fo
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(c6+base.I32_wrap_i64(bU)))))
	aV = gG
	goto Y
by:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c9 == c8 {
		aW = c8
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c9+base.I32_wrap_i64(bV)))))
	aW = gI
	goto aa
bz:
	db = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dc == db {
		aX = db
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fq
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(dc+base.I32_wrap_i64(bW)))))
	aX = gK
	goto ac
bA:
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if de != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fr
		gN = *(*int32)(unsafe.Add(a, uint32(de+base.I32_wrap_i64(bX))))
		aY = gN
		goto ae
	}
	aY = 0
	goto ae
bB:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dg != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fs
		gP = *(*int32)(unsafe.Add(a, uint32(dg+base.I32_wrap_i64(bY))))
		aZ = gP
		goto ag
	}
	aZ = 0
	goto ag
bD:
	if l6 != 0 {
		goto cm
	}
cn:
	fu = -1
	if l2 != 0 {
		g = fu
		goto a
	}
	if b != 0 {
		goto co
	}
cp:
	g = fu
	goto a
cm:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 20
	goto cn
co:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gR == 1 {
		goto cq
	}
cr:
	Fn27978(m, b)
	a = m.M
	goto cp
cq:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, gS)
	a = m.M
	goto cr
bE:
	dk = -1
	goto bF
bG:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gU == 1 {
		goto cs
	}
	fw = 0
ct:
	if uint64(fv) <= uint64(fw) {
		d = b
		goto bJ
	}
	if l6 != 0 {
		goto cu
	}
cv:
	g = -1
	goto a
cs:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fw = jB - jC
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto cv
bH:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gV == 1 {
		goto cw
	}
cx:
	Fn27978(m, b)
	a = m.M
	goto bI
cw:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, gW)
	a = m.M
	goto cx
o:
	am = l0 + 52
	if ah == 0 {
		goto aq
	}
	a5 = Fn27589(m, d, l1, ah, 0, l6)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto b
	}
	if a5 == 0 {
		goto cy
	}
	if l3 != 0 {
		goto cz
	}
	dC = 512
cA:
	hd = Fn27561(m, a5, ah, dC, am, l6)
	a = m.M
	Fn27978(m, a5)
	a = m.M
	if hd == 0 {
		goto cB
	}
	if l3 == 0 {
		goto aq
	}
	hg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(hg)
aq:
	if ai == 0 {
		goto r
	}
	B = Fn27590(m, d, l1, ai, 0, l6)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = B
	if B == 0 {
		goto cC
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if hk&8 == 0 {
		goto r
	}
	a6 = 0
	if B == a6 {
		goto cD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dD == 0 {
		goto cE
	}
	dQ = dD
cF:
	dR = dQ
cG:
	if dR != 5 {
		goto r
	}
	if l6 != 0 {
		goto cH
	}
cI:
	fC = -1
	if l2 != 0 {
		g = fC
		goto a
	}
	if d != 0 {
		goto cJ
	}
cK:
	g = fC
	goto a
bK:
	gZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if gZ == 17 {
		goto cL
	}
cM:
	fx = -1
	if l2 != 0 {
		g = fx
		goto a
	}
	if d != 0 {
		goto cN
	}
cO:
	g = fx
	goto a
cL:
	if l6 != 0 {
		goto cP
	}
cQ:
	goto cM
cP:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto cQ
cN:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g0 == 1 {
		goto cR
	}
cS:
	Fn27978(m, d)
	a = m.M
	goto cO
cR:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, g1)
	a = m.M
	goto cS
bL:
	dB = 1
	goto bO
bM:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if a1 == 0 {
		goto cT
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(w)))
	I = 0
	aj = 1
	h = a0
cU:
	ak = I + g3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 0 <= base.I32_extend8_s(l) {
		goto cV
	}
	J = 1
	a2 = 0
	g4 = base.B2i32(l&224 == 192)
	if l&224 == 192 {
		a3 = a2
		a4 = J
		goto ar
	}
	if l&240 == 224 {
		goto cW
	}
	if l&248 != 240 {
		goto cX
	}
	a3 = a2
	a4 = 3
ar:
	al = a4 + I
	if uint32(a1) <= uint32(al) {
		goto cY
	}
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(ak)+1)))
	if -64 <= g5 {
		goto cZ
	}
	if l&224 == 192 {
		goto c0
	}
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(ak)+2)))
	if -65 < g6 {
		goto c1
	}
	if a3 != 0 {
		goto c2
	}
	dp = 0
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(ak)+3)))
	if -64 <= g7 {
		r = dp
		s = h
		z = J
		goto d
	}
	K = al
	x = dp
	y = h
e:
	dq = K + 1
	if uint32(dq) < uint32(a1) {
		I = dq
		aj = x
		h = y
		goto cU
	}
	dr = x
	ds = y
c3:
	r = dr
	s = ds
	z = 0
d:
	switch int32(2) {
	case 0:
		goto c4
	case 1:
		goto c5
	case 2, 3:
		goto c6
	default:
		A = 4
	case 5:
		goto c7
	}
f:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = A
	dA = A
	goto bN
cT:
	dr = 1
	ds = a0
	goto c3
cV:
	if 31 < uint32(l) {
		K = I
		x = aj
		y = h
		goto e
	}
	if int32(1)<<(uint(l)%32)&9728 != 0 {
		goto c8
	}
	do = 0
c9:
	if do != 0 {
		K = I
		x = aj
		y = h
		goto e
	}
	K = I
	x = aj
	y = 1
	goto e
c8:
	do = base.B2i32(uint32(l) <= 13)
	goto c9
cW:
	a3 = 1
	a4 = 2
	goto ar
cX:
	r = a2
	s = h
	z = J
	goto d
cY:
	r = 0
	s = h
	z = J
	goto d
cZ:
	r = 0
	s = h
	z = J
	goto d
c0:
	K = al
	x = 0
	y = h
	goto e
c1:
	r = 0
	s = h
	z = J
	goto d
c2:
	K = al
	x = 0
	y = h
	goto e
c7:
	A = 5
	goto f
c4:
	dw = 1
	if (r^-1|s)&dw == 0 {
		A = dw
		goto f
	}
	dx = 4
	if r&s != 0 {
		goto da
	}
	dy = 3
db:
	if z != 0 {
		goto dc
	}
	dz = dy
dd:
	A = dz
	goto f
c5:
	if s != 0 {
		goto de
	}
	du = 1
df:
	if r != 0 {
		goto dg
	}
	dv = 5
dh:
	A = dv
	goto f
c6:
	if z != 0 {
		goto di
	}
	dt = 2
dj:
	A = dt
	goto f
di:
	dt = 5
	goto dj
de:
	du = 5
	goto df
dg:
	dv = du
	goto dh
da:
	dy = dx
	goto db
dc:
	dz = dx
	goto dd
bP:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto bQ
bR:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g8 == 1 {
		goto dk
	}
dl:
	Fn27978(m, d)
	a = m.M
	goto bS
dk:
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, g9)
	a = m.M
	goto dl
cy:
	fz = -1
	if l2 != 0 {
		g = fz
		goto a
	}
	if d != 0 {
		goto dm
	}
dn:
	g = fz
	goto a
dm:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hb == 1 {
		goto do
	}
dp:
	Fn27978(m, d)
	a = m.M
	goto dn
do:
	hc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, hc)
	a = m.M
	goto dp
cz:
	dC = 256
	goto cA
cB:
	fA = -1
	if l2 != 0 {
		g = fA
		goto a
	}
	if d != 0 {
		goto dq
	}
dr:
	g = fA
	goto a
dq:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if he == 1 {
		goto ds
	}
dt:
	Fn27978(m, d)
	a = m.M
	goto dr
ds:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, hf)
	a = m.M
	goto dt
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dS = 0
	hs = m.G0
	aq = hs - 16
	m.G0 = aq
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bb = Fn27559(m, ht, aq+14, 28789, 768, dS)
	a = m.M
	if bb == dS {
		goto du
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+14)))
	if uint32(dT) < 5 {
		goto dv
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if hu != 1 {
		goto dw
	}
	P = Fn27516(m, bb, base.I64_extend_i32_u(dT)&65535)
	a = m.M
	if P == 0 {
		goto dx
	}
	hv = Fn27513(m, P)
	a = m.M
	hw = Fn27511(m, P)
	a = m.M
	hx = Fn27668(m, j)
	a = m.M
	if hw != hx {
		goto dy
	}
	fD = Fn27514(m, P)
	a = m.M
	hy = Fn27509(m, P, fD&65535)
	a = m.M
	dU = 0
	o = Fn27673(m, hy, base.I32_wrap_i64(fD)&65535, 2048, dU)
	a = m.M
	if o == dU {
		goto dz
	}
	if l5 == 0 {
		as = o
		at = j
		goto s
	}
	hz = Fn27669(m, j, o)
	a = m.M
	if hz != 0 {
		as = o
		at = j
		goto s
	}
	bc = 1
	hA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hA == bc {
		ar = bc
		goto t
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if dV == 0 {
		ar = bc
		goto t
	}
	hB = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = hB
	be = dV - 1
dA:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	dX = 0
	dY = base.B2i32(dX <= dW)
	if dW < dX {
		ar = dY
		goto t
	}
	dZ = 1
	if be != 0 {
		bd = bd + dZ
		be = be - dZ
		goto dA
	}
	ar = dY
t:
	if ar == 0 {
		as = o
		at = j
		goto s
	}
	as = 0
	at = o
s:
	Fn27670(m, at)
	a = m.M
	bf = as
as:
	Fn27507(m, P)
	a = m.M
	Q = bf
k:
	m.G0 = aq + 16
	if Q != 0 {
		goto at
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if hC == 0 {
		goto at
	}
	if l6 != 0 {
		goto dB
	}
dC:
	fE = -1
	if l2 != 0 {
		g = fE
		goto a
	}
	if d != 0 {
		goto dD
	}
dE:
	g = fE
	goto a
cC:
	fB = -1
	if l2 != 0 {
		g = fB
		goto a
	}
	if d != 0 {
		goto dF
	}
dG:
	g = fB
	goto a
dF:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hi == 1 {
		goto dH
	}
dI:
	Fn27978(m, d)
	a = m.M
	goto dG
dH:
	hj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, hj)
	a = m.M
	goto dI
cD:
	dR = 1
	goto cG
cE:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if a7 == 0 {
		goto dJ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(B)))
	L = 0
	an = 1
	i = a6
dK:
	ao = L + hl
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 0 <= base.I32_extend8_s(n) {
		goto dL
	}
	N = 1
	a8 = 0
	hm = base.B2i32(n&224 == 192)
	if n&224 == 192 {
		a9 = a8
		ba = N
		goto au
	}
	if n&240 == 224 {
		goto dM
	}
	if n&248 != 240 {
		goto dN
	}
	a9 = a8
	ba = 3
au:
	ap = ba + L
	if uint32(a7) <= uint32(ap) {
		goto dO
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(ao)+1)))
	if -64 <= hn {
		goto dP
	}
	if n&224 == 192 {
		goto dQ
	}
	ho = int32(*(*int8)(unsafe.Add(a, uint32(ao)+2)))
	if -65 < ho {
		goto dR
	}
	if a9 != 0 {
		goto dS
	}
	dF = 0
	hp = int32(*(*int8)(unsafe.Add(a, uint32(ao)+3)))
	if -64 <= hp {
		t = dF
		u = i
		E = N
		goto g
	}
	O = ap
	C = dF
	D = i
h:
	dG = O + 1
	if uint32(dG) < uint32(a7) {
		L = dG
		an = C
		i = D
		goto dK
	}
	dH = C
	dI = D
dT:
	t = dH
	u = dI
	E = 0
g:
	switch int32(2) {
	case 0:
		goto dU
	case 1:
		goto dV
	case 2, 3:
		goto dW
	default:
		F = 4
	case 5:
		goto dX
	}
i:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = F
	dQ = F
	goto cF
dJ:
	dH = 1
	dI = a6
	goto dT
dL:
	if 31 < uint32(n) {
		O = L
		C = an
		D = i
		goto h
	}
	if int32(1)<<(uint(n)%32)&9728 != 0 {
		goto dY
	}
	dE = 0
dZ:
	if dE != 0 {
		O = L
		C = an
		D = i
		goto h
	}
	O = L
	C = an
	D = 1
	goto h
dY:
	dE = base.B2i32(uint32(n) <= 13)
	goto dZ
dM:
	a9 = 1
	ba = 2
	goto au
dN:
	t = a8
	u = i
	E = N
	goto g
dO:
	t = 0
	u = i
	E = N
	goto g
dP:
	t = 0
	u = i
	E = N
	goto g
dQ:
	O = ap
	C = 0
	D = i
	goto h
dR:
	t = 0
	u = i
	E = N
	goto g
dS:
	O = ap
	C = 0
	D = i
	goto h
dX:
	F = 5
	goto i
dU:
	dM = 1
	if (t^-1|u)&dM == 0 {
		F = dM
		goto i
	}
	dN = 4
	if t&u != 0 {
		goto d0
	}
	dO = 3
d1:
	if E != 0 {
		goto d2
	}
	dP = dO
d3:
	F = dP
	goto i
dV:
	if u != 0 {
		goto d4
	}
	dK = 1
d5:
	if t != 0 {
		goto d6
	}
	dL = 5
d7:
	F = dL
	goto i
dW:
	if E != 0 {
		goto d8
	}
	dJ = 2
d9:
	F = dJ
	goto i
d8:
	dJ = 5
	goto d9
d4:
	dK = 5
	goto d5
d6:
	dL = dK
	goto d7
d0:
	dO = dN
	goto d1
d2:
	dP = dN
	goto d3
cH:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto cI
cJ:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hq == 1 {
		goto ea
	}
eb:
	Fn27978(m, d)
	a = m.M
	goto cK
ea:
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, hr)
	a = m.M
	goto eb
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Q
	if l3 == 0 {
		goto ec
	}
ed:
	d8 = l0 + 32
	jD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if jD == 4294967295 {
		goto av
	}
	jE = *(*int64)(unsafe.Add(a, uint32(d8)))
	if jE == 4294967295 {
		goto av
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if jF != 4294967295 {
		bt = 0
		goto p
	}
av:
	bl = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(am)))
	ea = af + -50
	if l3 != 0 {
		goto ee
	}
	eb = 512
ef:
	if d9 != 0 {
		goto eg
	}
eh:
	ed = 0
	Fn27552(m, l6, 9, ed)
	a = m.M
	U = ed
aw:
	if U == 0 {
		bt = bl
		goto p
	}
	aE = int64(*(*uint16)(unsafe.Add(a, uint32(aG)+14)))
	bn = 0
	if 4294967295 < uint64(aE) {
		ay = bn
		goto u
	}
	if U == 0 {
		goto ei
	}
	eg = Fn27977(m, 24)
	a = m.M
	if eg == 0 {
		ay = bn
		goto u
	}
	G = eg
	eh = U
ej:
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = eh
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(hV)
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(base.B2i32(U == 0))
	ay = G
u:
	c = ay
ek:
	if c == 0 {
		goto el
	}
	jG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if jG == 4294967295 {
		goto em
	}
	if l3 == 0 {
		goto ax
	}
	ej = 0
	fI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	b1 = fI + 8
	if uint64(b1) < uint64(fI) {
		bp = ej
		goto ay
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(jJ) < uint64(b1) {
		bp = ej
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b1
	bp = 1
ay:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bp)
ax:
	jK = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if jK == 4294967295 {
		goto en
	}
eo:
	if l3 != 0 {
		goto az
	}
	jN = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if jN == 4294967295 {
		goto ep
	}
eq:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h2 != 65535 {
		goto az
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h3 != 1 {
		goto aA
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(b6) {
		goto aA
	}
	fL = b6 + 4
	jQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fL) <= uint64(jQ) {
		goto er
	}
aA:
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(em)
	bq = em
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bq
az:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h5 == 1 {
		goto es
	}
	eo = 0
et:
	if eo != 0 {
		goto aC
	}
	fM = aE - 24
	if 4 < uint64(fM) {
		goto l
	}
	switch base.I32_wrap_i64(fM) - 1 {
	case 0, 1, 2:
		goto l
	case 3:
		goto eu
	default:
		er = 0
	}
ev:
	fP = 0
	jV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(jV) < uint64(fP) {
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fP
	ic = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ic)
ex:
	jW = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if id != 1 {
		goto aD
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(b8) {
		goto aD
	}
	fQ = b8 + 8
	jX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fQ) <= uint64(jX) {
		goto ey
	}
aD:
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ie)
	b9 = 0
aE:
	if jW != b9 {
		goto l
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ig != 1 {
		goto aF
	}
	ca = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(ca) {
		goto aF
	}
	fR = ca + 8
	j0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fR) <= uint64(j0) {
		goto ez
	}
aF:
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ih)
	cb = 0
aG:
	if jZ != cb {
		goto l
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ii != 1 {
		goto aH
	}
	cc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(cc) {
		goto aH
	}
	fS = cc + 8
	j3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fS) <= uint64(j3) {
		goto eA
	}
aH:
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ij)
	cd = 0
aI:
	if (base.B2i32(j2 != cd)|er)&1 == 0 {
		goto aC
	}
l:
	if l6 != 0 {
		goto eB
	}
eC:
	if c != 0 {
		goto eD
	}
eE:
	bs = 0
aJ:
	if bs != 0 {
		bt = bl
		goto p
	}
	if l2 != 0 {
		goto j
	}
	if d != 0 {
		goto eF
	}
eG:
	goto j
du:
	Q = j
	goto k
dv:
	Q = j
	goto k
dw:
	Q = j
	goto k
dx:
	Q = j
	goto k
dy:
	bf = j
	goto as
dz:
	bf = j
	goto as
dB:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 23
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto dC
dD:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hD == 1 {
		goto eH
	}
eI:
	Fn27978(m, d)
	a = m.M
	goto dE
eH:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, hE)
	a = m.M
	goto eI
ec:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d0 = 0
	hF = m.G0
	au = hF - 16
	m.G0 = au
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bg = Fn27559(m, hG, au+14, 25461, 768, d0)
	a = m.M
	if bg == d0 {
		goto eJ
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(au)+14)))
	if uint32(d1) < 5 {
		goto eK
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if hH != 1 {
		goto eL
	}
	R = Fn27516(m, bg, base.I64_extend_i32_u(d1)&65535)
	a = m.M
	if R == 0 {
		goto eM
	}
	hI = Fn27513(m, R)
	a = m.M
	hJ = Fn27511(m, R)
	a = m.M
	hK = Fn27668(m, k)
	a = m.M
	if hJ != hK {
		goto eN
	}
	fF = Fn27514(m, R)
	a = m.M
	hL = Fn27509(m, R, fF&65535)
	a = m.M
	d2 = 0
	p = Fn27673(m, hL, base.I32_wrap_i64(fF)&65535, 2048, d2)
	a = m.M
	if p == d2 {
		goto eO
	}
	if l5 == 0 {
		aw = p
		ax = k
		goto v
	}
	hM = Fn27669(m, k, p)
	a = m.M
	if hM != 0 {
		aw = p
		ax = k
		goto v
	}
	bh = 1
	hN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hN == bh {
		av = bh
		goto w
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if d3 == 0 {
		av = bh
		goto w
	}
	hO = *(*int32)(unsafe.Add(a, uint32(p)))
	bi = hO
	bj = d3 - 1
eP:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	d5 = 0
	d6 = base.B2i32(d5 <= d4)
	if d4 < d5 {
		av = d6
		goto w
	}
	d7 = 1
	if bj != 0 {
		bi = bi + d7
		bj = bj - d7
		goto eP
	}
	av = d6
w:
	if av == 0 {
		aw = p
		ax = k
		goto v
	}
	aw = 0
	ax = p
v:
	Fn27670(m, ax)
	a = m.M
	bk = aw
aK:
	Fn27507(m, R)
	a = m.M
	S = bk
m:
	m.G0 = au + 16
	if S != 0 {
		goto aL
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if hP == 0 {
		goto aL
	}
	if l6 != 0 {
		goto eQ
	}
eR:
	fG = -1
	if l2 != 0 {
		g = fG
		goto a
	}
	if d != 0 {
		goto eS
	}
eT:
	g = fG
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = S
	goto ed
eJ:
	S = k
	goto m
eK:
	S = k
	goto m
eL:
	S = k
	goto m
eM:
	S = k
	goto m
eN:
	bk = k
	goto aK
eO:
	bk = k
	goto aK
eQ:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto eR
eS:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hQ == 1 {
		goto eU
	}
eV:
	Fn27978(m, d)
	a = m.M
	goto eT
eU:
	hR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, hR)
	a = m.M
	goto eV
ee:
	eb = 256
	goto ef
eW:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(T)+10)))
	if ea != 0 {
		goto eX
	}
eY:
	if ee&65535 == 0 {
		goto eZ
	}
	hU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = hU
	goto aw
eg:
	T = d9
	Z = 0
e0:
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(T)+8)))
	if hS != bl {
		bm = Z
		goto aM
	}
	hT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eb&768&hT == 0 {
		bm = Z
		goto aM
	}
	if 0 <= Z {
		goto eW
	}
	bm = Z + 1
aM:
	ec = *(*int32)(unsafe.Add(a, uint32(T)))
	if ec != 0 {
		T = ec
		Z = bm
		goto e0
	}
	goto eh
eX:
	*(*uint16)(unsafe.Add(a, uint32(ea))) = uint16(ee)
	goto eY
eZ:
	U = 24456048
	goto aw
ei:
	bo = Fn27977(m, base.I32_wrap_i64(aE))
	a = m.M
	if bo == 0 {
		ay = bn
		goto u
	}
	ef = Fn27977(m, 24)
	a = m.M
	if ef != 0 {
		G = ef
		eh = bo
		goto ej
	}
	Fn27978(m, bo)
	a = m.M
	c = 0
	goto ek
el:
	if l6 != 0 {
		goto e1
	}
e2:
	bs = 0
	goto aJ
e1:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 14
	goto e2
em:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hW != 1 {
		goto aN
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(bZ) {
		goto aN
	}
	fH = bZ + 8
	jH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fH) <= uint64(jH) {
		goto e3
	}
aN:
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hX)
	b0 = 0
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b0
	goto ax
e3:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ei != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fH
		jI = *(*int64)(unsafe.Add(a, uint32(ei+base.I32_wrap_i64(bZ))))
		b0 = jI
		goto aO
	}
	b0 = 0
	goto aO
en:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hY != 1 {
		goto aP
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(b2) {
		goto aP
	}
	fJ = b2 + 8
	jL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fJ) <= uint64(jL) {
		goto e4
	}
aP:
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hZ)
	b3 = 0
aQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	goto eo
e4:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ek != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fJ
		jM = *(*int64)(unsafe.Add(a, uint32(ek+base.I32_wrap_i64(b2))))
		b3 = jM
		goto aQ
	}
	b3 = 0
	goto aQ
ep:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h0 != 1 {
		goto aR
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551607 < uint64(b4) {
		goto aR
	}
	fK = b4 + 8
	jO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fK) <= uint64(jO) {
		goto e5
	}
aR:
	h1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h1)
	b5 = 0
aS:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b5
	goto eq
e5:
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if el != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fK
		jP = *(*int64)(unsafe.Add(a, uint32(el+base.I32_wrap_i64(b4))))
		b5 = jP
		goto aS
	}
	b5 = 0
	goto aS
er:
	en = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if en != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fL
		h4 = *(*int32)(unsafe.Add(a, uint32(en+base.I32_wrap_i64(b6))))
		bq = h4
		goto aB
	}
	bq = 0
	goto aB
aC:
	if c != 0 {
		goto e6
	}
e7:
	bs = 1
	goto aJ
es:
	jR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	jS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	eo = base.B2i32(jR == jS)
	goto et
eu:
	fN = 24
	jT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(jT) < uint64(fN) {
		goto e8
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fN
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h7)
e9:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h9 != 1 {
		goto aT
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(b7) {
		goto aT
	}
	fO = b7 + 4
	jU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(fO) <= uint64(jU) {
		goto fa
	}
aT:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ep)
	br = ep
aU:
	er = base.B2i32(h8 != br)
	goto ev
e8:
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h6)
	goto e9
fa:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eq != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fO
		ia = *(*int32)(unsafe.Add(a, uint32(eq+base.I32_wrap_i64(b7))))
		br = ia
		goto aU
	}
	br = 0
	goto aU
ew:
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ib)
	goto ex
ey:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if es != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fQ
		jY = *(*int64)(unsafe.Add(a, uint32(es+base.I32_wrap_i64(b8))))
		b9 = jY
		goto aE
	}
	b9 = 0
	goto aE
ez:
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if et != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fR
		j1 = *(*int64)(unsafe.Add(a, uint32(et+base.I32_wrap_i64(ca))))
		cb = j1
		goto aG
	}
	cb = 0
	goto aG
eA:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eu != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fS
		j4 = *(*int64)(unsafe.Add(a, uint32(eu+base.I32_wrap_i64(cc))))
		cd = j4
		goto aI
	}
	cd = 0
	goto aI
eB:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto eC
eD:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ik == 1 {
		goto fb
	}
fc:
	Fn27978(m, c)
	a = m.M
	goto eE
fb:
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn27978(m, il)
	a = m.M
	goto fc
e6:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if im == 1 {
		goto fd
	}
fe:
	Fn27978(m, c)
	a = m.M
	goto e7
fd:
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn27978(m, in)
	a = m.M
	goto fe
eF:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if io == 1 {
		goto ff
	}
fg:
	Fn27978(m, d)
	a = m.M
	goto eG
ff:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, ip)
	a = m.M
	goto fg
bT:
	if l6 != 0 {
		goto fh
	}
fi:
	fT = -1
	if l2 != 0 {
		g = fT
		goto a
	}
	if d != 0 {
		goto fj
	}
fk:
	g = fT
	goto a
fh:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 20
	goto fi
fj:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ir == 1 {
		goto fl
	}
fm:
	Fn27978(m, d)
	a = m.M
	goto fk
fl:
	is = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, is)
	a = m.M
	goto fm
bU:
	if d != 0 {
		goto fn
	}
fo:
	goto bV
fn:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if it == 1 {
		goto fp
	}
fq:
	Fn27978(m, d)
	a = m.M
	goto fo
fp:
	iu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn27978(m, iu)
	a = m.M
	goto fq
q:
	f3 = -1
	ke = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if ke < 0 {
		goto fr
	}
	iR = m.G0
	aa = iR - 16
	m.G0 = aa
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if iS != 99 {
		v = 1
		goto c
	}
	bx = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eK = aa + 14
	if eJ != 0 {
		goto fs
	}
ft:
	eM = 0
	Fn27552(m, bx, 9, eM)
	a = m.M
	W = eM
aV:
	if W != 0 {
		goto fu
	}
fv:
	if l6 != 0 {
		goto fw
	}
fx:
	v = bx
c:
	m.G0 = aa + 16
	if v == 0 {
		g = f3
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(am)))
	e9 = 0
	if bF == e9 {
		goto fy
	}
	q = bF
	ac = bF
	aB = e9
fz:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	if uint32(ad) <= 28788 {
		goto fA
	}
	if ad == 39169 {
		goto n
	}
	if ad == 28789 {
		goto n
	}
	ae = ac
	aD = q
x:
	if aC != 0 {
		q = aC
		ac = ae
		aB = aD
		goto fz
	}
	fa = ae
fB:
	*(*int32)(unsafe.Add(a, uint32(am))) = fa
	g = base.I64_extend_i32_u(ag + dl)
	goto a
bW:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = iA + base.I32_wrap_i64(ce)
	goto bX
bY:
	ex = 0
	fV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	cf = fV + 4
	if uint64(cf) < uint64(fV) {
		bu = ex
		goto aW
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(j6) < uint64(cf) {
		bu = ex
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cf
	bu = 1
aW:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bu)
	goto bZ
b0:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ez != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = fW
		iD = *(*int32)(unsafe.Add(a, uint32(ez+base.I32_wrap_i64(cg))))
		az = iD
		goto aj
	}
	az = 0
	goto aj
b1:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iE != 1 {
		goto aX
	}
	ch = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551607 < uint64(ch) {
		goto aX
	}
	fX = ch + 8
	j8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fX) <= uint64(j8) {
		goto fC
	}
aX:
	iF = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iF)
	ci = 0
aY:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iG != 1 {
		goto aZ
	}
	cj = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551607 < uint64(cj) {
		goto aZ
	}
	fY = cj + 8
	ka = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(fY) <= uint64(ka) {
		goto fD
	}
aZ:
	iH = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iH)
	ck = 0
a0:
	cn = ci
	co = ck
	goto b4
fC:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eA != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = fX
		j9 = *(*int64)(unsafe.Add(a, uint32(eA+base.I32_wrap_i64(ch))))
		ci = j9
		goto aY
	}
	ci = 0
	goto aY
fD:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eB != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = fY
		kb = *(*int64)(unsafe.Add(a, uint32(eB+base.I32_wrap_i64(cj))))
		ck = kb
		goto a0
	}
	ck = 0
	goto a0
b2:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eD != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = fZ
		iJ = *(*int32)(unsafe.Add(a, uint32(eD+base.I32_wrap_i64(cl))))
		bv = iJ
		goto al
	}
	bv = 0
	goto al
b3:
	eF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eF != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = f0
		iL = *(*int32)(unsafe.Add(a, uint32(eF+base.I32_wrap_i64(cm))))
		bw = iL
		goto an
	}
	bw = 0
	goto an
b5:
	if l6 != 0 {
		goto fE
	}
fF:
	if e != 0 {
		goto fG
	}
fH:
	g = aF
	goto a
fE:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 20
	goto fF
fG:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iN == 1 {
		goto fI
	}
fJ:
	Fn27978(m, e)
	a = m.M
	goto fH
fI:
	iO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn27978(m, iO)
	a = m.M
	goto fJ
b6:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iP == 1 {
		goto fK
	}
fL:
	Fn27978(m, e)
	a = m.M
	goto b7
fK:
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn27978(m, iQ)
	a = m.M
	goto fL
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = co
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az
	goto q
b8:
	eH = eG
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(l6))) = eI
	goto cb
fr:
	if l6 != 0 {
		goto fM
	}
fN:
	g = f3
	goto a
fM:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(l6))) = 4
	goto fN
fO:
	cp = base.I64_extend_i32_u(eO) & 65535
	bz = 0
	if 4294967295 < uint64(cp) {
		aA = bz
		goto y
	}
	if W == 0 {
		goto fP
	}
	eQ = Fn27977(m, 24)
	a = m.M
	if eQ == 0 {
		aA = bz
		goto y
	}
	H = eQ
	eR = W
fQ:
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = eR
	iW = 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(iW)
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(base.B2i32(W == 0))
	aA = H
y:
	f = aA
fR:
	if f == 0 {
		goto fS
	}
	eS = 1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if iX != eS {
		goto a1
	}
	cq = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18446744073709551613 < uint64(cq) {
		goto a1
	}
	f4 = cq + 2
	kf = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(f4) <= uint64(kf) {
		goto fT
	}
a1:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(eT)
	bB = eT
a2:
	switch bB&65535 - 1 {
	case 0:
		eX = eS
		goto a3
	case 1:
		goto fU
	default:
	}
	eW = 0
	if l6 != 0 {
		goto fV
	}
fW:
	if f != 0 {
		goto fX
	}
fY:
	v = eW
	goto c
fZ:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(V)+10)))
	if eK != 0 {
		goto f0
	}
f1:
	if eN&65535 == 0 {
		goto f2
	}
	iV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = iV
	goto aV
fs:
	V = eJ
	ab = 0
f3:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(V)+8)))
	if iT != 39169 {
		by = ab
		goto a4
	}
	iU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if 768&iU == 0 {
		by = ab
		goto a4
	}
	if 0 <= ab {
		goto fZ
	}
	by = ab + 1
a4:
	eL = *(*int32)(unsafe.Add(a, uint32(V)))
	if eL != 0 {
		V = eL
		ab = by
		goto f3
	}
	goto ft
f0:
	*(*uint16)(unsafe.Add(a, uint32(eK))) = uint16(eN)
	goto f1
f2:
	W = 24456048
	goto aV
fu:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+14)))
	if 6 < uint32(eO) {
		goto fO
	}
	goto fv
fw:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto fx
fP:
	bA = Fn27977(m, base.I32_wrap_i64(cp))
	a = m.M
	if bA == 0 {
		aA = bz
		goto y
	}
	eP = Fn27977(m, 24)
	a = m.M
	if eP != 0 {
		H = eP
		eR = bA
		goto fQ
	}
	Fn27978(m, bA)
	a = m.M
	f = 0
	goto fR
fS:
	if l6 != 0 {
		goto f4
	}
f5:
	v = bx
	goto c
f4:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 20
	goto f5
a3:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i1 != 1 {
		goto a5
	}
	cr = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cs = cr + 2
	if uint64(cs) < uint64(cr) {
		goto a5
	}
	kg = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(cs) <= uint64(kg) {
		goto f6
	}
a5:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(eY)
	bC = eY
a6:
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if i2 != 17729 {
		goto f7
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i5 != 1 {
		goto a7
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	ct = f5 + 1
	if ct == 0 {
		goto a7
	}
	kh = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(ct) <= uint64(kh) {
		goto f8
	}
a7:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e1)
	bD = e1
a8:
	e4 = bD&255 - 1
	if 3 <= uint32(e4&255) {
		goto f9
	}
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+14)))
	if i9 != 7 {
		goto ga
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(eX)
	jc = e4&255 + 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(jc)
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if jd != 1 {
		goto a9
	}
	cu = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18446744073709551613 < uint64(cu) {
		goto a9
	}
	f6 = cu + 2
	ki = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(f6) <= uint64(ki) {
		goto gb
	}
a9:
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e6)
	bE = e6
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bE & 65535
	if f != 0 {
		goto gc
	}
gd:
	v = 1
	goto c
fU:
	eX = 0
	goto a3
fT:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eV == eU {
		bB = eU
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = f4
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(eV+base.I32_wrap_i64(cq)))))
	bB = iY
	goto a2
fV:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(l6))) = 24
	goto fW
fX:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if iZ == 1 {
		goto ge
	}
gf:
	Fn27978(m, f)
	a = m.M
	goto fY
ge:
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn27978(m, i0)
	a = m.M
	goto gf
f6:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eZ != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = cs
		bC = eZ + base.I32_wrap_i64(cr)
		goto a6
	}
	bC = 0
	goto a6
f7:
	e0 = 0
	if l6 != 0 {
		goto gg
	}
gh:
	if f != 0 {
		goto gi
	}
gj:
	v = e0
	goto c
gg:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(l6))) = 24
	goto gh
gi:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if i3 == 1 {
		goto gk
	}
gl:
	Fn27978(m, f)
	a = m.M
	goto gj
gk:
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn27978(m, i4)
	a = m.M
	goto gl
f8:
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e3 == e2 {
		bD = e2
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ct
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+base.I32_wrap_i64(f5)))))
	bD = i6
	goto a8
f9:
	e5 = 0
	if l6 != 0 {
		goto gm
	}
gn:
	if f != 0 {
		goto gp
	}
gq:
	v = e5
	goto c
gm:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(l6))) = 24
	goto gn
gp:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if i7 == 1 {
		goto gr
	}
gs:
	Fn27978(m, f)
	a = m.M
	goto gq
gr:
	i8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn27978(m, i8)
	a = m.M
	goto gs
ga:
	if l6 != 0 {
		goto gt
	}
gu:
	if f != 0 {
		goto gv
	}
gw:
	v = 0
	goto c
gt:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(l6))) = 21
	goto gu
gv:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ja == 1 {
		goto gx
	}
gy:
	Fn27978(m, f)
	a = m.M
	goto gw
gx:
	jb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn27978(m, jb)
	a = m.M
	goto gy
gb:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e8 == e7 {
		bE = e7
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = f6
	je = int32(*(*uint16)(unsafe.Add(a, uint32(e8+base.I32_wrap_i64(cu)))))
	bE = je
	goto ba
gc:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jf == 1 {
		goto gz
	}
gA:
	Fn27978(m, f)
	a = m.M
	goto gd
gz:
	jg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn27978(m, jg)
	a = m.M
	goto gA
fy:
	fa = 0
	goto fB
n:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	jh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27978(m, jh)
	a = m.M
	Fn27978(m, q)
	a = m.M
	if q == ac {
		goto gB
	}
	bG = ac
gC:
	if aB == 0 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	ae = bG
	aD = aB
	goto x
fA:
	if ad == 1 {
		goto n
	}
	if ad == 25461 {
		goto n
	}
	ae = ac
	aD = q
	goto x
gB:
	bG = aC
	goto gC
gD:
	ae = bG
	aD = 0
	goto x
}
