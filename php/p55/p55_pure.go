//go:build !arm64 && !amd64

package p55

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p54"
	"unsafe"
)

func Fn1026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, z, am, n, an, g, e, ao, ap, o, aq, A, ar, r, s int32
	var B, C, D, p, E, q, F, as, t, at, u, G, H, au, av, c int32
	var aw, ax, ay, I, J, az, aA, aB, aC, K, aD, aE, aF, aG, aH, aI int32
	var L, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, N, O, b8, b9, ca, cb, P, Q int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, R, S, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, T, U, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, h, dB, dC, dD, dE int32
	var dF, dG, V, W, dH, dI, dJ, dK, X, Y, dL, dM, dN, dO, Z, aa int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, d, i, f, j, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ab, ek, v, el, ac, em, en, ad, eo, ep, w, k, l int32
	var eq, ae, er, x, es, et, eu, ev, af, ew, ex, ey, ag, ez, eA, eB int32
	var ah, ai, eC, eD, y, eE, eF, aj, eG, eH, eI, eJ, eK, ak int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX float64
	var eY int64
	al = m.G0
	b = al - 896
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 8 {
		goto i
	}
	t = e
j:
	if t != 0 {
		goto k
	}
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 896
	return
h:
	Fn9529(m, 1, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = 0
	Fn9530(m, 1, n, n, n, n)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto b
	}
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	f = i - 504
	if d != 4194338 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 0
	ed = Fn11261(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ed
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = b + 848
	eg = Fn21537(m, ef, 4194338, b+832)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+892))
	d = ea
	goto f
c:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 884
	aL = Fn21537(m, aK, 2097154, b+704)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto o
	}
p:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b + 884
	aQ = Fn21537(m, aP, 2097163, b+688)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto q
	}
r:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = b + 884
	aV = Fn21537(m, aU, 2097164, b+672)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto s
	}
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = b + 884
	a0 = Fn21537(m, aZ, 2097166, b+656)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto u
	}
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = b + 884
	a5 = Fn21537(m, a4, 2097165, b+640)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto w
	}
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = b + 884
	ba = Fn21537(m, a9, 2097172, b+624)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto y
	}
z:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = b + 872
	bf = Fn21537(m, be, 3145731, b+608)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto A
	}
B:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = b + 872
	bj = Fn21537(m, bi, 3145732, b+592)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto C
	}
D:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 872
	bn = Fn21537(m, bm, 3145733, b+576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto E
	}
F:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b + 872
	br = Fn21537(m, bq, 3145734, b+560)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto G
	}
H:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b + 872
	bv = Fn21537(m, bu, 3145735, b+544)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto I
	}
J:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 872
	bz = Fn21537(m, by, 3145736, b+528)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto K
	}
L:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 884
	bD = Fn21537(m, bC, 6291527, b+512)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto M
	}
N:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = b + 872
	bI = Fn21537(m, bH, 3145737, b+496)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto O
	}
P:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = b + 872
	bM = Fn21537(m, bL, 3145738, b+480)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto Q
	}
R:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 872
	bQ = Fn21537(m, bP, 3145743, b+464)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto S
	}
T:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 872
	bU = Fn21537(m, bT, 3145744, b+448)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto U
	}
V:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 872
	bY = Fn21537(m, bX, 3145745, b+432)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto W
	}
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 872
	b2 = Fn21537(m, b1, 3145747, b+416)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto Y
	}
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 888
	b6 = Fn21537(m, b5, 1048607, b+400)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto aa
	}
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 888
	ca = Fn21537(m, b9, 1048608, b+384)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		goto ac
	}
ad:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 868
	ce = Fn21537(m, cd, 4194338, b+368)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto ae
	}
af:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 884
	cm = Fn21537(m, cl, 2097192, b+352)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto ag
	}
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 888
	cr = Fn21537(m, cq, 1048617, b+336)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto ai
	}
aj:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 884
	cv = Fn21537(m, cu, 2097194, b+320)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto ak
	}
al:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b + 884
	cA = Fn21537(m, cz, 2097198, b+304)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto am
	}
an:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 884
	cF = Fn21537(m, cE, 2097200, b+288)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto ao
	}
ap:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 884
	cK = Fn21537(m, cJ, 2097199, b+272)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto aq
	}
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 888
	cP = Fn21537(m, cO, 1048625, b+256)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto as
	}
at:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 840
	cT = Fn21537(m, cS, 6291512, b+240)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto au
	}
av:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 840
	cY = Fn21537(m, cX, 6291521, b+224)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto aw
	}
ax:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 840
	c3 = Fn21537(m, c2, 6291508, b+208)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto ay
	}
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 840
	c8 = Fn21537(m, c7, 6291507, b+192)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto aA
	}
aB:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 840
	dd = Fn21537(m, dc, 6291509, b+176)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		goto aC
	}
aD:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 840
	di = Fn21537(m, dh, 6291511, b+160)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		goto aE
	}
aF:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 840
	dn = Fn21537(m, dm, 6291510, b+144)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		goto aG
	}
aH:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 840
	ds = Fn21537(m, dr, 6291523, b+128)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == 0 {
		goto aI
	}
aJ:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 840
	dx = Fn21537(m, dw, 6291506, b+112)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto aK
	}
aL:
	h = *(*int32)(unsafe.Add(a, uint32(H-316)))
	if h != 0 {
		goto aM
	}
aN:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 888
	dF = Fn21537(m, dE, 1048634, b+96)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		goto aO
	}
aP:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 888
	dJ = Fn21537(m, dI, 1048638, b+80)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 0 {
		goto aQ
	}
aR:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 888
	dN = Fn21537(m, dM, 1048637, b - -64)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		goto aS
	}
aT:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 884
	dR = Fn21537(m, dQ, 2097218, b+48)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		goto aU
	}
aV:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 884
	dW = Fn21537(m, dV, 2097221, b+32)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		goto aW
	}
aX:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 884
	d1 = Fn21537(m, d0, 2097222, b+16)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		goto aY
	}
aZ:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 840
	d6 = Fn21537(m, d5, 6291520, b)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != 0 {
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8893788, 7, d8)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = 1
	Fn9584(m, l1, 8808944, 12, b+848)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
a1:
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = L
	d = L
	goto f
k:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn9530(m, 3, 1, aH+16, 0, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
d:
	if z != 1 {
		goto a2
	}
a3:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 0
	au = Fn11261(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	c = H - 504
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = b + 888
	ax = Fn21537(m, aw, 1048577, b+736)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto a4
	}
a5:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = b + 888
	aB = Fn21537(m, aA, 1048594, b+720)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if K == 0 {
		goto a0
	}
	Fn9582(m, l1, 8808944, 12, K)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
i:
	if e == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if o == e {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aq&1 != 0 {
		goto a6
	}
	D = o
a7:
	p = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(p == e)
	if p == e {
		q = E
		goto e
	}
	if p != 0 {
		D = p
		goto a7
	}
	q = E
e:
	F = q
a8:
	if F != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	t = as
	goto j
a6:
	A = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if A == 0 {
		goto a9
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+288))
	r = ar
	s = A - 1
ba:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	C = base.B2i32(B == e)
	if B == e {
		q = C
		goto e
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto ba
	}
	q = C
	goto e
a9:
	F = 0
	goto a8
bb:
	aE = Fn9553(m, u, b+892, 2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto n
	}
	Fn9530(m, 9, 2, 0, 1, u)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
a2:
	u = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto a1
	}
	if G != 1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = 0
	goto a3
a4:
	I = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if I != 0 {
		goto bc
	}
	J = 9357320
bd:
	Fn9582(m, l1, 8703640, 3, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto a5
bc:
	J = I
	goto bd
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8866706, 9, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto p
q:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8773550, 11, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto r
s:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8773294, 12, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto t
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8820387, 8, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto v
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8471505, 17, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto x
y:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8455854, 14, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto z
A:
	eL = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8820799, 10, eL)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto B
C:
	eM = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8820729, 15, eM)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto D
E:
	eN = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8820649, 12, eN)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto F
G:
	eO = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8820712, 16, eO)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto H
I:
	eP = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8938303, 11, eP)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto J
K:
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8938379, 13, eQ)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto L
M:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8919092, 14, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto N
O:
	eR = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8938393, 14, eR)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto P
Q:
	eS = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8938315, 12, eS)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto R
S:
	eT = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8736025, 23, eT)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto T
U:
	eU = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8736003, 21, eU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto V
W:
	eV = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8820693, 18, eV)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto X
Y:
	eW = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Fn9580(m, l1, 8820635, 13, eW)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto Z
aa:
	N = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if N != 0 {
		goto be
	}
	O = 9357320
bf:
	Fn9582(m, l1, 8703585, 12, O)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto ab
be:
	O = N
	goto bf
ac:
	P = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if P != 0 {
		goto bg
	}
	Q = 9357320
bh:
	Fn9582(m, l1, 8629773, 10, Q)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto ad
bg:
	Q = P
	goto bh
ae:
	cg = Fn11261(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(b)+868))
	Fn1027(m, ci, b+848)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn9584(m, l1, 8635872, 8, b+848)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto af
ag:
	co = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8448074, 12, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ah
ai:
	R = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if R != 0 {
		goto bi
	}
	S = 9357320
bj:
	Fn9582(m, l1, 8629784, 8, S)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aj
bi:
	S = R
	goto bj
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8448117, 10, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto al
am:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8669193, 12, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto an
ao:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8705466, 8, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ap
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8471474, 16, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto ar
as:
	T = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if T != 0 {
		goto bk
	}
	U = 9357320
bl:
	Fn9582(m, l1, 8822900, 6, U)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto at
bk:
	U = T
	goto bl
au:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8499373, 18, cV)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto av
aw:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8499488, 13, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto ax
ay:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8499376, 15, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto az
aA:
	da = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8499455, 18, da)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto aB
aC:
	df = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8499435, 19, df)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aD
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8499356, 16, dk)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto aF
aG:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8499413, 21, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aH
aI:
	du = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8499392, 20, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aJ
aK:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn9577(m, l1, 8499474, 13, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto aL
aM:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dB&64 == 0 {
		goto bm
	}
bn:
	Fn9581(m, l1, 8616305, 14, h)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aN
bm:
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dC + 1
	goto bn
aO:
	V = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if V != 0 {
		goto bo
	}
	W = 9357320
bp:
	Fn9582(m, l1, 8879995, 16, W)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aP
bo:
	W = V
	goto bp
aQ:
	X = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if X != 0 {
		goto bq
	}
	Y = 9357320
br:
	Fn9582(m, l1, 8738684, 6, Y)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aR
bq:
	Y = X
	goto br
aS:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if Z != 0 {
		goto bs
	}
	aa = 9357320
bt:
	Fn9582(m, l1, 8636162, 6, aa)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto aT
bs:
	aa = Z
	goto bt
aU:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8390057, 10, dT)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto aV
aW:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8914568, 13, dY)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aX
aY:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+884))
	Fn9577(m, l1, 8914553, 14, d3)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aZ
bu:
	switch int32(uint32(d)>>20)&15 - 1 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	default:
	case 5:
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
bA:
	ab = i - 16
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ek != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	if d == 1048597 {
		goto bA
	}
	if d != 2 {
		goto bu
	}
	j = *(*int32)(unsafe.Add(a, uint32(i-316)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if eb&64 == 0 {
		ec = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = ec + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
m:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+848))
	Fn1027(m, ei, l1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto b
bB:
	v = *(*int32)(unsafe.Add(a, uint32(i-24)))
	el = *(*int32)(unsafe.Add(a, uint32(i-20)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if ac&65280 == 0 {
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = em + 1
	goto b
bz:
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = b + 848
	eJ = Fn21537(m, eI, d, b+816)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != 0 {
		goto bC
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(eY)
	ak = 4
bD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	goto b
by:
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = b + 848
	eA = Fn21537(m, ez, d, b+800)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = b + 848
	ex = Fn21537(m, ew, d, b+784)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex != 0 {
		goto bF
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(l1))) = eX
	ag = 5
bG:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	goto b
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = b + 848
	et = Fn21537(m, es, d, b+768)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et != 0 {
		goto bH
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+848))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ev
	af = 4
bI:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	goto b
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 848
	ad = 2
	eo = Fn21537(m, en, d, b+752)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		x = ad
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+848))
	if w == 0 {
		x = ad
		goto g
	}
	k = Fn28022(m, w)
	a = m.M
	l = Fn9490(m, k&-8+24)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ae = l + 16
	if k != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ae))) = uint8(er)
	x = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
bJ:
	base.MemoryCopy(m, ae, w, k)
	goto bK
bH:
	af = 2
	goto bI
bF:
	ag = 2
	goto bG
bE:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+848))
	ai = Fn11261(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	Fn11270(m, ai)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if ah != 0 {
		goto bL
	}
bM:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+848))
	Fn21936(m, eG)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto b
bL:
	y = ah
bN:
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn9597(m, l1, eE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aj != 0 {
		y = aj
		goto bN
	}
	goto bM
bC:
	ak = 2
	goto bD
}
func Fn6624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bc, b, bd, be, ai, bf, bg, d, c, bh, bi, aj, bj, bk, bl, bm int32
	var e, bn, bo, ak, bp, bq, br, bs, f, bt, bu, al, bv, bw, bx, by int32
	var g, bz, bA, am, bB, bC, bD, bE, h, bF, bG, an, bH, bI, bJ, bK int32
	var i, bL, bM, ao, bN, bO, bP, bQ, j, bR, bS, ap, bT, bU, bV, bW int32
	var k, bX, bY, aq, bZ, b0, b1, b2, l, b3, b4, ar, b5, b6, b7, b8 int32
	var n, b9, ca, as, cb, cc, cd, ce, o, cf, cg, at, ch, ci, cj, ck int32
	var p, cl, cm, au, cn, co, cp, cq, q, cr, cs, av, ct, cu, cv, cw int32
	var r, cx, cy, aw, cz, cA, cB, cC, s, cD, cE, ax, cF, cG, cH, cI int32
	var t, cJ, cK, ay, cL, cM, cN, cO, u, cP, cQ, az, cR, cS, cT, cU int32
	var v, cV, cW, aA, cX, cY, cZ, c0, w, c1, c2, aB, c3, c4, c5, c6 int32
	var x, c7, c8, aC, c9, da, db, dc, y, dd, de, aD, df, dg, dh, di int32
	var z, dj, dk, aE, dl, dm, dn, do, A, dp, dq, aF, dr, ds, dt, du int32
	var B, dv, dw, aG, dx, dy, dz, dA, C, dB, dC, aH, dD, dE, dF, dG int32
	var D, dH, dI, aI, dJ, dK, dL, dM, E, dN, dO, aJ, dP, dQ, dR, dS int32
	var F, dT, dU, aK, dV, dW, dX, dY, G, dZ, d0, aL, d1, d2, d3, d4 int32
	var H, d5, d6, aM, d7, d8, d9, ea, I, eb, ec, aN, ed, ee, ef, eg int32
	var J, eh, ei, aO, ej, ek, el, em, K, en, eo, aP, ep, eq, er, es int32
	var L, et, eu, aQ, ev, ew, ex, ey, N, ez, eA, aR, eB, eC, eD, eE int32
	var O, eF, eG, aS, eH, eI, eJ, eK, P, eL, eM, aT, eN, eO, eP, eQ int32
	var Q, eR, eS, aU, eT, eU, eV, eW, R, eX, eY, aV, eZ, e0, e1, e2 int32
	var S, e3, e4, aW, e5, e6, e7, e8, T, e9, fa, aX, fb, fc, fd, fe int32
	var U, ff, fg, aY, fh, fi, fj, fk, V, fl, fm, aZ, fn, fo, fp, fq int32
	var W, fr, fs, a0, ft, fu, fv, fw, X, fx, fy, a1, fz, fA, fB, fC int32
	var Y, fD, fE, a2, fF, fG, fH, fI, Z, fJ, fK, a3, fL, fM, fN, fO int32
	var aa, fP, fQ, a4, fR, fS, fT, fU, ab, fV, fW, a5, fX, fY, fZ, f0 int32
	var ac, f1, f2, a6, f3, f4, f5, f6, ad, f7, f8, a7, f9, ga, gb, gc int32
	var ae, gd, ge, a8, gf, gg, gh, gi, af, gj, gk, a9, gl, gm, gn, gp int32
	var ag, gq, gr, ba, gs, gt, gu, gv, ah, gw, gx, bb, gy, gz int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bj, bp, bv, bB, bH, bN, bT, bZ, b5, cb, ch, cn, ct, cz, cF, cL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cR, cX, c3, c9, df, dl, dr, dx, dD, dJ, dP, dV, d1, d7, ed, ej
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ep, ev, eB, eH, eN, eT, eZ, e5, fb, fh, fn, ft, fz, fF, fL, fR
	_, _, _, _, _, _, _ = fX, f3, f9, gf, gl, gs, gy
	bc = m.G0
	b = bc - 16
	m.G0 = b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bd != 0 {
		goto b
	}
	ai = Fn11261(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = 6
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bh&64 != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
	aj = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	bj = Fn11291(m, ai, d, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bn&64 != 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
	ak = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bp = Fn11291(m, bl, e, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bt&64 != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
	al = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bv = Fn11291(m, br, f, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(by)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bz&64 != 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bA + 1
	am = 262
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	bB = Fn11291(m, bx, g, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bF&64 != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bG + 1
	an = 262
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bH = Fn11291(m, bD, h, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bL&64 != 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bM + 1
	ao = 262
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bN = Fn11291(m, bJ, i, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bR&64 != 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bS + 1
	ap = 262
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	bT = Fn11291(m, bP, j, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bX&64 != 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bY + 1
	aq = 262
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	bZ = Fn11291(m, bV, k, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if b3&64 != 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b4 + 1
	ar = 262
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	b5 = Fn11291(m, b1, l, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if b9&64 != 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ca + 1
	as = 262
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	cb = Fn11291(m, b7, n, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if cf&64 != 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cg + 1
	at = 262
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	ch = Fn11291(m, cd, o, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, _consts[12]))
	p = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cl&64 != 0 {
		goto y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cm + 1
	au = 262
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	cn = Fn11291(m, cj, p, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cr&64 != 0 {
		goto A
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cs + 1
	av = 262
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	ct = Fn11291(m, cp, q, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, _consts[14]))
	r = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cx&64 != 0 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cy + 1
	aw = 262
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	cz = Fn11291(m, cv, r, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	s = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cD&64 != 0 {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cE + 1
	ax = 262
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	cF = Fn11291(m, cB, s, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cJ&64 != 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cK + 1
	ay = 262
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	cL = Fn11291(m, cH, t, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cP&64 != 0 {
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ + 1
	az = 262
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	cR = Fn11291(m, cN, u, b)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, _consts[18]))
	v = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cV&64 != 0 {
		goto K
	}
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cW + 1
	aA = 262
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	cX = Fn11291(m, cT, v, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, _consts[19]))
	w = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if c1&64 != 0 {
		goto M
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c2 + 1
	aB = 262
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	c3 = Fn11291(m, cZ, w, b)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, _consts[20]))
	x = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if c7&64 != 0 {
		goto O
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c8 + 1
	aC = 262
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	c9 = Fn11291(m, c5, x, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, _consts[21]))
	y = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if dd&64 != 0 {
		goto Q
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = de + 1
	aD = 262
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	df = Fn11291(m, db, y, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, _consts[22]))
	z = *(*int32)(unsafe.Add(a, uint32(di)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dj&64 != 0 {
		goto S
	}
	dk = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = dk + 1
	aE = 262
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	dl = Fn11291(m, dh, z, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, _consts[23]))
	A = *(*int32)(unsafe.Add(a, uint32(do)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if dp&64 != 0 {
		goto U
	}
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dq + 1
	aF = 262
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	dr = Fn11291(m, dn, A, b)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, _consts[24]))
	B = *(*int32)(unsafe.Add(a, uint32(du)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dv&64 != 0 {
		goto W
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = dw + 1
	aG = 262
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	dx = Fn11291(m, dt, B, b)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, _consts[25]))
	C = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if dB&64 != 0 {
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = dC + 1
	aH = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	dD = Fn11291(m, dz, C, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	dG = *(*int32)(unsafe.Add(a, _consts[26]))
	D = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if dH&64 != 0 {
		goto aa
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dI + 1
	aI = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	dJ = Fn11291(m, dF, D, b)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	dM = *(*int32)(unsafe.Add(a, _consts[27]))
	E = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if dN&64 != 0 {
		goto ac
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dO + 1
	aJ = 262
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	dP = Fn11291(m, dL, E, b)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, _consts[28]))
	F = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if dT&64 != 0 {
		goto ae
	}
	dU = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = dU + 1
	aK = 262
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	dV = Fn11291(m, dR, F, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, _consts[29]))
	G = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if dZ&64 != 0 {
		goto ag
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d0 + 1
	aL = 262
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	d1 = Fn11291(m, dX, G, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d4 = *(*int32)(unsafe.Add(a, _consts[30]))
	H = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if d5&64 != 0 {
		goto ai
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d6 + 1
	aM = 262
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	d7 = Fn11291(m, d3, H, b)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, _consts[31]))
	I = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if eb&64 != 0 {
		goto ak
	}
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ec + 1
	aN = 262
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	ed = Fn11291(m, d9, I, b)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, _consts[32]))
	J = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if eh&64 != 0 {
		goto am
	}
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ei + 1
	aO = 262
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	ej = Fn11291(m, ef, J, b)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = *(*int32)(unsafe.Add(a, _consts[33]))
	K = *(*int32)(unsafe.Add(a, uint32(em)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	en = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if en&64 != 0 {
		goto ao
	}
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = eo + 1
	aP = 262
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	ep = Fn11291(m, el, K, b)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, _consts[34]))
	L = *(*int32)(unsafe.Add(a, uint32(es)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	et = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if et&64 != 0 {
		goto aq
	}
	eu = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = eu + 1
	aQ = 262
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	ev = Fn11291(m, er, L, b)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l1)))
	ey = *(*int32)(unsafe.Add(a, _consts[35]))
	N = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if ez&64 != 0 {
		goto as
	}
	eA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = eA + 1
	aR = 262
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	eB = Fn11291(m, ex, N, b)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, _consts[36]))
	O = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if eF&64 != 0 {
		goto au
	}
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = eG + 1
	aS = 262
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	eH = Fn11291(m, eD, O, b)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eK = *(*int32)(unsafe.Add(a, _consts[37]))
	P = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if eL&64 != 0 {
		goto aw
	}
	eM = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = eM + 1
	aT = 262
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	eN = Fn11291(m, eJ, P, b)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int32)(unsafe.Add(a, _consts[38]))
	Q = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if eR&64 != 0 {
		goto ay
	}
	eS = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = eS + 1
	aU = 262
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	eT = Fn11291(m, eP, Q, b)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	eW = *(*int32)(unsafe.Add(a, _consts[39]))
	R = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if eX&64 != 0 {
		goto aA
	}
	eY = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = eY + 1
	aV = 262
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	eZ = Fn11291(m, eV, R, b)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e2 = *(*int32)(unsafe.Add(a, _consts[40]))
	S = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if e3&64 != 0 {
		goto aC
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e4 + 1
	aW = 262
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	e5 = Fn11291(m, e1, S, b)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e8 = *(*int32)(unsafe.Add(a, _consts[41]))
	T = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if e9&64 != 0 {
		goto aE
	}
	fa = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = fa + 1
	aX = 262
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	fb = Fn11291(m, e7, T, b)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l1)))
	fe = *(*int32)(unsafe.Add(a, _consts[42]))
	U = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if ff&64 != 0 {
		goto aG
	}
	fg = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = fg + 1
	aY = 262
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	fh = Fn11291(m, fd, U, b)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l1)))
	fk = *(*int32)(unsafe.Add(a, _consts[43]))
	V = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if fl&64 != 0 {
		goto aI
	}
	fm = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = fm + 1
	aZ = 262
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	fn = Fn11291(m, fj, V, b)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l1)))
	fq = *(*int32)(unsafe.Add(a, _consts[44]))
	W = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if fr&64 != 0 {
		goto aK
	}
	fs = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = fs + 1
	a0 = 262
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	ft = Fn11291(m, fp, W, b)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)))
	fw = *(*int32)(unsafe.Add(a, _consts[45]))
	X = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if fx&64 != 0 {
		goto aM
	}
	fy = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = fy + 1
	a1 = 262
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	fz = Fn11291(m, fv, X, b)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l1)))
	fC = *(*int32)(unsafe.Add(a, _consts[46]))
	Y = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if fD&64 != 0 {
		goto aO
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = fE + 1
	a2 = 262
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	fF = Fn11291(m, fB, Y, b)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l1)))
	fI = *(*int32)(unsafe.Add(a, _consts[47]))
	Z = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if fJ&64 != 0 {
		goto aQ
	}
	fK = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fK + 1
	a3 = 262
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	fL = Fn11291(m, fH, Z, b)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	fO = *(*int32)(unsafe.Add(a, _consts[48]))
	aa = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if fP&64 != 0 {
		goto aS
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ + 1
	a4 = 262
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	fR = Fn11291(m, fN, aa, b)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l1)))
	fU = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if fV&64 != 0 {
		goto aU
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = fW + 1
	a5 = 262
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	fX = Fn11291(m, fT, ab, b)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	f0 = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if f1&64 != 0 {
		goto aW
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f2 + 1
	a6 = 262
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	f3 = Fn11291(m, fZ, ac, b)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f6 = *(*int32)(unsafe.Add(a, _consts[51]))
	ad = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if f7&64 != 0 {
		goto aY
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8 + 1
	a7 = 262
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	f9 = Fn11291(m, f5, ad, b)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	gc = *(*int32)(unsafe.Add(a, _consts[52]))
	ae = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if gd&64 != 0 {
		goto a0
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge + 1
	a8 = 262
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	gf = Fn11291(m, gb, ae, b)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l1)))
	gi = *(*int32)(unsafe.Add(a, _consts[53]))
	af = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if gj&64 != 0 {
		goto a2
	}
	gk = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = gk + 1
	a9 = 262
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	gl = Fn11291(m, gh, af, b)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1)))
	gp = *(*int32)(unsafe.Add(a, _consts[54]))
	ag = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if gq&64 != 0 {
		goto a4
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = gr + 1
	ba = 262
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	gs = Fn11291(m, gn, ag, b)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l1)))
	gv = *(*int32)(unsafe.Add(a, _consts[55]))
	ah = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if gw&64 != 0 {
		goto a6
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = gx + 1
	bb = 262
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	gy = Fn11291(m, gu, ah, b)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
a8:
	m.G0 = b + 16
	return
b:
	Fn9528(m)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto a8
	}
a:
	return
c:
	aj = c
	goto d
e:
	ak = c
	goto f
g:
	al = 6
	goto h
i:
	am = c
	goto j
k:
	an = 6
	goto l
m:
	ao = c
	goto n
o:
	ap = 6
	goto p
q:
	aq = c
	goto r
s:
	ar = 6
	goto t
u:
	as = c
	goto v
w:
	at = 6
	goto x
y:
	au = c
	goto z
A:
	av = 6
	goto B
C:
	aw = c
	goto D
E:
	ax = 6
	goto F
G:
	ay = c
	goto H
I:
	az = 6
	goto J
K:
	aA = c
	goto L
M:
	aB = 6
	goto N
O:
	aC = c
	goto P
Q:
	aD = 6
	goto R
S:
	aE = c
	goto T
U:
	aF = 6
	goto V
W:
	aG = c
	goto X
Y:
	aH = 6
	goto Z
aa:
	aI = c
	goto ab
ac:
	aJ = 6
	goto ad
ae:
	aK = c
	goto af
ag:
	aL = 6
	goto ah
ai:
	aM = c
	goto aj
ak:
	aN = 6
	goto al
am:
	aO = c
	goto an
ao:
	aP = 6
	goto ap
aq:
	aQ = c
	goto ar
as:
	aR = 6
	goto at
au:
	aS = c
	goto av
aw:
	aT = 6
	goto ax
ay:
	aU = c
	goto az
aA:
	aV = 6
	goto aB
aC:
	aW = c
	goto aD
aE:
	aX = 6
	goto aF
aG:
	aY = c
	goto aH
aI:
	aZ = 6
	goto aJ
aK:
	a0 = c
	goto aL
aM:
	a1 = 6
	goto aN
aO:
	a2 = c
	goto aP
aQ:
	a3 = 6
	goto aR
aS:
	a4 = c
	goto aT
aU:
	a5 = 6
	goto aV
aW:
	a6 = c
	goto aX
aY:
	a7 = 6
	goto aZ
a0:
	a8 = c
	goto a1
a2:
	a9 = 6
	goto a3
a4:
	ba = c
	goto a5
a6:
	bb = 6
	goto a7
}
func Fn7740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, cL, b, at, a7, cM, X, cN, cO, a8, a9, cP, au, s, cQ, ba int32
	var av, aw, ax, ay, cR, t, az, x, i, cS, j, cT, f, cU, Y, I int32
	var n, Z, p, aA, aa, cV, bb, u, v, ab, D, bc, bd, be, ac, J int32
	var aB, bf, bg, bh, cW, bi, bj, bk, bl, bm, aC, bn, bo, bp, bq, cX int32
	var br, aD, bs, ad, bt, cY, q, K, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, aE, dc, dd, de, df, dg, dh, di, dj, bu, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, ae, bv, dw, dx, dy int32
	var dz, af, bw, dA, dB, dC, dD, ag, bx, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, E, B, by, bz, aF, L, dM, ah, bA, l, aG, aH, aI, k, y int32
	var bB, aJ, bC, dN, dO, dP, dQ, bD, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var bE, bF, ef, r, aK, bG, aL, C, eg, o, bH, g, d, ai, N, c int32
	var aM, w, bI, bJ, aN, aO, eh, ei, bK, ej, F, aP, bL, bM, bN, bO int32
	var aQ, aj, ak, ek, el, bP, em, aR, en, eo, bQ, ep, G, al, bR, eq int32
	var er, es, aS, bS, aT, aU, aV, bT, am, bU, H, bV, bW, et, an, eu int32
	var aW, bX, bY, ao, bZ, aX, ev, b0, O, ap, ew, ex, b1, ey, aY, b2 int32
	var P, ez, eA, eB, eC, b3, b4, b5, b6, eD, aZ, a0, b7, Q, eE, eF int32
	var eG, eH, R, b8, b9, ca, cb, a1, cc, S, eI, eJ, eK, eL, cd, ce int32
	var cf, eM, a2, a3, cg, T, eN, eO, eP, eQ, U, ch, ci, cj, ck, aq int32
	var cl, V, eR, eS, cm, cn, co, a4, cp, cq, cr, ar, cs, W, eT, eU int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, e, h, cC, a5, eV, eW, eX int32
	var eY int32
	var eZ, e0, cD, e1, e2, as float64
	var a6 float32
	var z, cE, cF, cG, cH, cI, cJ, cK int64
	A = 0
	cL = m.G0
	b = cL - 336
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at == A {
		goto x
	}
	X = l0 + 48
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cN == 6 {
		goto y
	}
	a8 = 1
	a9 = Fn9547(m, X, a8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if a9 != 0 {
		au = a9
		goto l
	}
	av = 9
	aw = X
	ax = 4
	ay = a8
m:
	Fn9530(m, av, ay, 0, ax, aw)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
c:
	m.G0 = b + 336
	return
z:
	if s != 0 {
		goto A
	}
	t = 0
B:
	az = 0
	x = *(*int32)(unsafe.Add(a, uint32(au)+12))
	i = Fn9493(m, x, 1, az)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	j = Fn9493(m, x, 4, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	f = Fn9493(m, x, 4, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if x != 0 {
		goto C
	}
	aF = A
	L = az
D:
	if aF < s {
		goto E
	}
F:
	ah = 0
	if L != 0 {
		goto G
	}
	aL = ah
H:
	C = Fn9490(m, aL&-8+24)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	if L != 0 {
		goto I
	}
	a5 = ah
J:
	Fn9443(m, i)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(a5+C+16))) = uint8(eY)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a5
	goto c
x:
	a7 = 1
	Fn9529(m, a7, -1)
	a = m.M
	cM = m.ExcPending
	if cM == 0 {
		av = a7
		aw = A
		ax = A
		ay = A
		goto m
	}
a:
	return
l:
	s = at - 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cQ&8 == 0 {
		goto z
	}
	if s != 0 {
		goto K
	}
	ba = 1
L:
	av = 10
	aw = X
	ax = A
	ay = ba
	goto m
y:
	cO = *(*int32)(unsafe.Add(a, uint32(X)))
	au = cO
	goto l
K:
	ba = at
	goto L
A:
	t = l0 - -64
	goto B
C:
	Y = au + 16
	I = 0
	n = A
	Z = az
M:
	p = int32(*(*int8)(unsafe.Add(a, uint32(I+Y))))
	aA = 62
	aa = I + 1
	if uint32(x) <= uint32(aa) {
		goto N
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aa+Y))))
	switch cV - 60 {
	case 0:
		goto O
	default:
		u = aa
		v = 1
		ab = 2
		D = aA
	case 2:
		goto P
	}
g:
	bc = 1
	if uint32(x) <= uint32(u) {
		q = bc
		K = u
		goto h
	}
	bd = u + Y
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be == 42 {
		goto Q
	}
	if 9 < uint32((be-48)&255) {
		q = bc
		K = u
		goto h
	}
	ac = bd
n:
	J = ac + 1
	aB = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bf = aB & 255
	if bf == 32 {
		ac = J
		goto n
	}
	if 4294967290 < uint32(aB-14) {
		ac = J
		goto n
	}
	bg = 1
	switch bf - 43 {
	case 0:
		bh = bg
		goto o
	default:
	case 2:
		goto R
	}
	bi = J - 1
	bj = aB
	bk = bg
S:
	bl = 0
	bm = bj - 48
	if uint32(bm) <= 9 {
		goto T
	}
	aD = bl
U:
	if bk != 0 {
		goto V
	}
	bs = aD
W:
	ad = u
X:
	bt = ad + 1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ad+Y))))
	if 9 < uint32((cY-48)&255) {
		goto Y
	}
	if uint32(ad) < uint32(x) {
		ad = bt
		goto X
	}
Y:
	q = bs
	K = bt - 1
h:
	switch p&255 + -64 {
	case 0, 24, 56:
		goto Z
	case 1, 8, 26, 33, 40:
		goto aa
	default:
	case 3, 9, 35, 41:
		goto ab
	case 5, 7, 37, 39:
		goto ac
	case 10, 16:
		goto ad
	case 12, 19, 44, 51:
		goto p
	case 14, 22, 46, 54:
		goto ae
	case 17, 49:
		goto q
	case 36, 38:
		goto r
	}
	Fn9443(m, i)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
	Fn11882(m, 8866779, b+176)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto c
af:
	aF = B
	L = bz
	goto D
N:
	u = aa
	v = 1
	ab = 2
	D = aA
	goto g
P:
	u = I + 2
	v = 0
	ab = 1
	D = aA
	goto g
O:
	bb = 0
	u = I + 2
	v = bb
	ab = bb
	D = 60
	goto g
Q:
	q = -1
	K = u + 1
	goto h
o:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	bi = J
	bj = cW
	bk = bh
	goto S
R:
	bh = 0
	goto o
T:
	aC = bi + 1
	bn = bm
	bo = bl
ag:
	bp = 10
	bq = bo*bp - bn
	cX = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	br = cX - 48
	if uint32(br) < uint32(bp) {
		aC = aC + 1
		bn = br
		bo = bq
		goto ag
	}
	aD = bq
	goto U
V:
	bs = 0 - aD
	goto W
e:
	*(*uint8)(unsafe.Add(a, uint32(i+Z))) = uint8(p)
	by = Z << 2
	*(*int32)(unsafe.Add(a, uint32(j+by))) = E
	*(*int32)(unsafe.Add(a, uint32(by+f))) = ab
	bz = Z + 1
	if uint32(K) < uint32(x) {
		I = K
		n = B
		Z = bz
		goto M
	}
	goto af
f:
	Fn9443(m, i)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p
	Fn11882(m, 8503356, b+272)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto c
r:
	if q < 0 {
		goto ah
	}
	ag = q
ai:
	if ag^2147483647 < n {
		goto f
	}
	bx = ag + n
	if bx <= s {
		E = ag
		B = bx
		goto e
	}
	goto f
ac:
	if v != 0 {
		goto r
	}
	Fn9443(m, i)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = D
	Fn11882(m, 8511366, b+320)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto c
ab:
	if v == 0 {
		goto aj
	}
	if q < 0 {
		goto ak
	}
	af = q
al:
	if af^2147483647 < n {
		goto f
	}
	bw = af + n
	if s < bw {
		goto f
	}
	E = af
	B = bw
	goto e
p:
	if q < 0 {
		goto am
	}
	ae = q
an:
	if ae^2147483647 < n {
		goto f
	}
	bv = ae + n
	if bv <= s {
		E = ae
		B = bv
		goto e
	}
	goto f
ae:
	if v != 0 {
		goto p
	}
	Fn9443(m, i)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = D
	Fn11882(m, 8511366, b+288)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto c
q:
	Fn9443(m, i)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn11882(m, 9066812, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto c
ad:
	if v != 0 {
		goto q
	}
	Fn9443(m, i)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = D
	Fn11882(m, 8511366, b+256)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto c
aa:
	if v == 0 {
		goto ao
	}
	if s <= n {
		goto ap
	}
	if q < 0 {
		goto aq
	}
	bu = q
ar:
	E = bu
	B = n + 1
	goto e
Z:
	if v == 0 {
		goto as
	}
	if 0 <= q {
		E = q
		B = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p
	Fn8929(m, 0, 2, 8917848, b+192)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	E = 1
	B = n
	goto e
as:
	Fn9443(m, i)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p
	Fn11882(m, 9269107, b+208)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto c
ao:
	Fn9443(m, i)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = p
	Fn11882(m, 9269107, b+240)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
ap:
	Fn9443(m, i)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = p
	Fn11882(m, 8503792, b+224)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
aq:
	aE = t + n<<4
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	if dc == 6 {
		goto s
	}
	dd = Fn11649(m, aE)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 0 {
		goto s
	}
	Fn9443(m, i)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto c
s:
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bu = dj + base.B2i32(p == 90)
	goto ar
am:
	ae = s - n
	goto an
aj:
	Fn9443(m, i)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = p
	Fn11882(m, 9269107, b+304)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
ak:
	af = s - n
	goto al
ah:
	ag = s - n
	goto ai
E:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s - aF
	Fn8929(m, 0, 2, 8914380, b+160)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto F
G:
	bA = 0
	l = bA
	aG = ah
	aH = bA
	aI = j
at:
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aH+i))))
	switch y + -64 {
	case 0:
		goto au
	case 1, 3, 26, 33, 35, 56:
		goto av
	default:
		r = l
	case 5, 36, 37:
		goto aw
	case 7, 38, 39:
		goto ax
	case 8, 40:
		goto ay
	case 9, 41:
		goto az
	case 12, 14, 22, 44:
		goto aA
	case 19, 46, 51, 54:
		goto aB
	case 24:
		goto aC
	}
d:
	if r < aG {
		goto aD
	}
	aK = r
aE:
	bG = aH + 1
	if L != bG {
		l = r
		aG = aK
		aH = bG
		aI = aI + 4
		goto at
	}
	aL = aK
	goto H
au:
	r = k
	goto d
aC:
	bE = l - k
	if 0 <= bE {
		r = bE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 88
	bF = 0
	Fn8929(m, bF, 2, 8757101, b+144)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	r = bF
	goto d
aw:
	if 0 <= k {
		goto aF
	}
aG:
	Fn9443(m, i)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	Fn11882(m, 8756216, b+128)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto c
ax:
	if 0 <= k {
		goto aH
	}
aI:
	Fn9443(m, i)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	Fn11882(m, 8756216, b+112)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto c
aA:
	if 0 <= k {
		goto aJ
	}
aK:
	Fn9443(m, i)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	Fn11882(m, 8756216, b+96)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto c
az:
	if 0 <= k {
		goto aL
	}
aM:
	Fn9443(m, i)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	Fn11882(m, 8756216, b+80)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto c
aB:
	if 0 <= k {
		goto aN
	}
aO:
	Fn9443(m, i)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	Fn11882(m, 8756216, b - -64)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto c
av:
	bD = 0
	if base.B2i32(bD <= k)&base.B2i32(k <= l^2147483647) == bD {
		goto aP
	}
	r = l + k
	goto d
ay:
	bB = base.I32_div_s(k, int32(2))
	aJ = bB + (k - bB<<1)
	bC = 0
	if base.B2i32(bC <= aJ)&base.B2i32(aJ <= l^2147483647) != bC {
		r = l + aJ
		goto d
	}
	Fn9443(m, i)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11882(m, 8756216, b+32)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto c
aP:
	Fn9443(m, i)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	Fn11882(m, 8756216, b+48)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto c
aQ:
	r = k<<1 + l
	goto d
aN:
	if uint32(k) <= uint32(int32(uint32(l^2147483646)>>1)) {
		goto aQ
	}
	goto aO
aR:
	r = k<<2 + l
	goto d
aL:
	if uint32(k) <= uint32(int32(uint32(l^2147483644)>>2)) {
		goto aR
	}
	goto aM
aS:
	r = k<<2 + l
	goto d
aJ:
	if uint32(k) <= uint32(int32(uint32(l^2147483644)>>2)) {
		goto aS
	}
	goto aK
aT:
	r = k<<2 + l
	goto d
aH:
	if uint32(k) <= uint32(int32(uint32(l^2147483644)>>2)) {
		goto aT
	}
	goto aI
aU:
	r = k<<3 + l
	goto d
aF:
	if uint32(k) <= uint32(int32(uint32(l^2147483640)>>3)) {
		goto aU
	}
	goto aG
aD:
	aK = aG
	goto aE
I:
	o = C + 16
	bH = 0
	g = ah
	d = bH
	ai = bH
aV:
	N = ai << 2
	c = *(*int32)(unsafe.Add(a, uint32(j+N)))
	aM = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i+ai))))
	switch w + -64 {
	case 0:
		goto aW
	case 1, 33:
		aN = c
		goto t
	default:
		e = g
		h = d
	case 3, 35:
		goto aX
	case 5, 36, 37:
		goto aY
	case 7, 38, 39:
		goto aZ
	case 8, 40:
		goto a0
	case 9, 41:
		goto a1
	case 12, 44:
		goto a2
	case 14:
		a2 = aM
		goto i
	case 19, 51:
		goto a3
	case 22:
		goto a4
	case 24:
		goto a5
	case 26:
		goto a6
	case 46:
		aZ = aM
		goto j
	case 54:
		goto a7
	case 56:
		goto a8
	}
b:
	cC = ai + 1
	if cC != L {
		g = e
		d = h
		ai = cC
		goto aV
	}
	a5 = e
	goto J
aW:
	if c <= g {
		goto u
	}
	cB = c - g
	if cB == 0 {
		goto u
	}
	base.MemoryFill(m, g+o, int32(0), cB)
u:
	e = c
	h = d
	goto b
a5:
	cy = g - c
	cz = 0
	if cz < cy {
		goto a9
	}
	cA = cz
ba:
	e = cA
	h = d
	goto b
a8:
	if c != 0 {
		goto bb
	}
bc:
	e = g + c
	h = d
	goto b
aY:
	if c <= 0 {
		e = g
		h = d
		goto b
	}
	ar = g
	cs = c
	W = t + d<<4
bd:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if eT == 5 {
		goto be
	}
	e2 = Fn11654(m, W)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	as = e2
bf:
	if base.B2i32(w == 101) == 0 {
		goto bg
	}
bh:
	*(*float64)(unsafe.Add(a, uint32(ar+o))) = as
v:
	cw = ar + 8
	cx = cs - 1
	if cx != 0 {
		ar = cw
		cs = cx
		W = W + 16
		goto bd
	}
	e = cw
	h = c + d
	goto b
aZ:
	if c <= 0 {
		e = g
		h = d
		goto b
	}
	aq = g
	cl = c
	V = t + d<<4
bi:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(V+8))))
	if eR == 5 {
		goto bj
	}
	e0 = Fn11654(m, V)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cD = e0
bk:
	a6 = base.F32_demote_f64(cD)
	if base.B2i32(w == 103) == 0 {
		goto bl
	}
bm:
	*(*float32)(unsafe.Add(a, uint32(aq+o))) = a6
w:
	cq = aq + 4
	cr = cl - 1
	if cr != 0 {
		aq = cq
		cl = cr
		V = V + 16
		goto bi
	}
	e = cq
	h = c + d
	goto b
i:
	if c <= 0 {
		e = g
		h = d
		goto b
	}
	a3 = g
	cg = c
	T = t + d<<4
bn:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	if eN == 4 {
		goto bo
	}
	eP = Fn11642(m, T, 0)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	U = eP
bp:
	ch = 8
	if a2 != 0 {
		goto bq
	}
	ci = int32(uint32((U^base.I32_rotr(U, int32(16)))&-16711936)>>(uint(ch)%32)) ^ base.I32_rotr(U, ch)
br:
	*(*int32)(unsafe.Add(a, uint32(a3+o))) = ci
	cj = a3 + 4
	ck = cg - 1
	if ck != 0 {
		a3 = cj
		cg = ck
		T = T + 16
		goto bn
	}
	e = cj
	h = c + d
	goto b
a2:
	eM = *(*int32)(unsafe.Add(a, uint32(N+f)))
	a2 = base.B2i32(eM&-3 == 0)
	goto i
a4:
	a2 = 1
	goto i
a1:
	if c <= 0 {
		e = g
		h = d
		goto b
	}
	a1 = g
	cc = c
	S = t + d<<4
bs:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(S+8))))
	if eI == 4 {
		goto bt
	}
	eK = Fn11642(m, S, 0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cd = eK
bu:
	*(*int32)(unsafe.Add(a, uint32(a1+o))) = cd
	ce = a1 + 4
	cf = cc - 1
	if cf != 0 {
		a1 = ce
		cc = cf
		S = S + 16
		goto bs
	}
	e = ce
	h = c + d
	goto b
j:
	if c <= 0 {
		e = g
		h = d
		goto b
	}
	a0 = g
	b7 = c
	Q = t + d<<4
bv:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if eE == 4 {
		goto bw
	}
	eG = Fn11642(m, Q, 0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	R = eG
bx:
	if aZ != 0 {
		goto by
	}
	b8 = 16
	b9 = int32(uint32(R^R<<(uint(b8)%32))>>24) ^ int32(uint32(base.I32_rotr(R, int32(8)))>>(uint(b8)%32))
bz:
	*(*uint16)(unsafe.Add(a, uint32(a0+o))) = uint16(b9)
	ca = a0 + 2
	cb = b7 - 1
	if cb != 0 {
		a0 = ca
		b7 = cb
		Q = Q + 16
		goto bv
	}
	e = ca
	h = c + d
	goto b
a3:
	eD = *(*int32)(unsafe.Add(a, uint32(N+f)))
	aZ = base.B2i32(eD&-3 == 0)
	goto j
a7:
	aZ = 1
	goto j
aX:
	if c <= 0 {
		e = g
		h = d
		goto b
	}
	aY = g
	b2 = c
	P = t + d<<4
bA:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	if ez == 4 {
		goto bB
	}
	eB = Fn11642(m, P, 0)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b3 = eB
bC:
	*(*uint8)(unsafe.Add(a, uint32(aY+o))) = uint8(b3)
	b4 = 1
	b5 = aY + b4
	b6 = b2 - b4
	if b6 != 0 {
		aY = b5
		b2 = b6
		P = P + 16
		goto bA
	}
	e = b5
	h = c + d
	goto b
a0:
	aR = t + d<<4
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if en == 6 {
		goto bD
	}
	bQ = Fn11655(m, aR)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	G = bQ
	al = bQ
bE:
	bR = base.I32_extend8_s(w)
	eq = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if uint32(eq) < uint32(c) {
		goto bF
	}
	aS = c
bG:
	if 0 < aS {
		goto bH
	}
	O = g
bI:
	ap = d + 1
	if G == 0 {
		e = O
		h = ap
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if ew&64 != 0 {
		e = O
		h = ap
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(G)))
	b1 = ex - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = b1
	if b1 != 0 {
		e = O
		h = ap
		goto b
	}
	Fn9443(m, G)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	e = O
	h = ap
	goto b
t:
	aO = t + d<<4
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if eh == 6 {
		goto bJ
	}
	bK = Fn11655(m, aO)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	F = bK
	aP = bK
bK:
	bL = g + o
	if c != 0 {
		goto bL
	}
bM:
	bO = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if uint32(bO) < uint32(aN) {
		goto bN
	}
	aQ = aN
bO:
	if aQ != 0 {
		goto bP
	}
bQ:
	aj = d + 1
	ak = g + c
	if F == 0 {
		e = ak
		h = aj
		goto b
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if ek&64 != 0 {
		e = ak
		h = aj
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	bP = el - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		e = ak
		h = aj
		goto b
	}
	Fn9443(m, F)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	e = ak
	h = aj
	goto b
a6:
	bI = 1
	if c <= bI {
		goto bR
	}
	bJ = c
bS:
	aN = bJ - 1
	goto t
bR:
	bJ = bI
	goto bS
bJ:
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aM
	aP = ei
	goto bK
bL:
	if w != 90 {
		goto bT
	}
	bM = 0
bU:
	if w != 97 {
		goto bV
	}
	bN = 0
bW:
	base.MemoryFill(m, bL, bN, c)
	goto bM
bT:
	bM = 32
	goto bU
bV:
	bN = bM
	goto bW
bN:
	aQ = bO
	goto bO
bP:
	base.MemoryCopy(m, bL, aP+16, aQ)
	goto bQ
bD:
	eo = *(*int32)(unsafe.Add(a, uint32(aR)))
	G = 0
	al = eo
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	Fn8929(m, 0, 2, 8756851, b+16)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aS = es
	goto bG
bH:
	if w != 104 {
		goto bX
	}
	bS = 0
bY:
	aT = 1
	aU = al + 16
	aV = bS
	bT = aT
	am = g - aT
	bU = aS + aT
bZ:
	H = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	bV = H - 48
	if uint32(bV&255) < 10 {
		an = bV
		goto k
	}
	if uint32((H-65)&255) <= 5 {
		goto b0
	}
	if uint32((H-97)&255) <= 5 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	bW = 0
	Fn8929(m, bW, 2, 8990621, b)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	an = bW
k:
	if bT == 0 {
		goto b2
	}
	aW = 0
	bX = am + 1
	*(*uint8)(unsafe.Add(a, uint32(o+bX))) = uint8(aW)
	bY = aW
	ao = bX
	bZ = aW
b3:
	aX = 1
	ev = int32(int64(bZ) | int64(an<<(uint(aV)%32)))
	*(*uint8)(unsafe.Add(a, uint32(o+ao))) = uint8(ev)
	b0 = bU - aX
	if uint32(aX) < uint32(b0) {
		aU = aU + aX
		aV = aV ^ 4
		bT = bY
		am = ao
		bU = b0
		goto bZ
	}
	O = ao + 1
	goto bI
bX:
	bS = 4
	goto bY
b0:
	an = H - 55
	goto k
b1:
	an = H - 87
	goto k
b2:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(o+am))))
	bY = 1
	ao = am
	bZ = eu
	goto b3
bB:
	eA = *(*int32)(unsafe.Add(a, uint32(P)))
	b3 = eA
	goto bC
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = eF
	goto bx
by:
	b9 = R
	goto bz
bt:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	cd = eJ
	goto bu
bo:
	eO = *(*int32)(unsafe.Add(a, uint32(T)))
	U = eO
	goto bp
bq:
	ci = U
	goto br
bj:
	eZ = *(*float64)(unsafe.Add(a, uint32(V)))
	cD = eZ
	goto bk
b4:
	cn = aq + o
	co = 0
	if base.B2i32(base.B2i32(w == 71) == co)&base.B2i32(cm != 1) == co {
		goto b5
	}
	*(*float32)(unsafe.Add(a, uint32(cn))) = a6
	goto w
bl:
	cm = *(*int32)(unsafe.Add(a, uint32(N+f)))
	if cm != 0 {
		goto b4
	}
	goto bm
b5:
	a4 = base.I32_reinterpret_f32(a6)
	cp = 8
	*(*int32)(unsafe.Add(a, uint32(cn))) = int32(uint32((a4^base.I32_rotr(a4, int32(16)))&-16711936)>>(uint(cp)%32)) ^ base.I32_rotr(a4, cp)
	goto w
be:
	e1 = *(*float64)(unsafe.Add(a, uint32(W)))
	as = e1
	goto bf
b6:
	cu = ar + o
	cv = 0
	if base.B2i32(base.B2i32(w == 69) == cv)&base.B2i32(ct != 1) == cv {
		goto b7
	}
	*(*float64)(unsafe.Add(a, uint32(cu))) = as
	goto v
bg:
	ct = *(*int32)(unsafe.Add(a, uint32(N+f)))
	if ct != 0 {
		goto b6
	}
	goto bh
b7:
	z = base.I64_reinterpret_f64(as)
	cE = 56
	cF = 65280
	cG = 40
	cH = 16711680
	cI = 24
	cJ = 4278190080
	cK = 8
	*(*int64)(unsafe.Add(a, uint32(cu))) = z<<(uint(cE)%64) | z&cF<<(uint(cG)%64) | (z&cH<<(uint(cI)%64) | z&cJ<<(uint(cK)%64)) | (int64(uint64(z)>>(uint(cK)%64))&cJ | int64(uint64(z)>>(uint(cI)%64))&cH | (int64(uint64(z)>>(uint(cG)%64))&cF | int64(uint64(z)>>(uint(cE)%64))))
	goto v
bb:
	base.MemoryFill(m, g+o, int32(0), c)
	goto bc
a9:
	cA = cy
	goto ba
}
func Fn12576(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, d4, b, d5, ak, d6, aD, bx, by, K, L, bz, p, bA, bB, bC int32
	var bD, aE, d7, bE, d8, d9, bF, n, bG, al, bH, q, bI, bJ, bK, bL int32
	var aF, ea, bM, eb, am, an, ec, d, e, aG, bN, bO, N, O, aH, bP int32
	var r, bQ, bR, bS, bT, aI, ed, bU, ee, ef, s, P, Q, aJ, eg, bV int32
	var bW, eh, bX, ei, aK, bY, bZ, ej, ek, t, b0, b1, b2, b3, aL, el int32
	var b4, em, R, en, aM, aN, b5, b6, S, T, aO, b7, u, b8, b9, ca int32
	var cb, aP, eo, cc, ep, eq, v, U, aQ, aR, er, cd, ce, es, cf, et int32
	var aS, cg, ch, ao, ap, eu, ci, ev, aT, ew, aq, ar, aU, cj, aV, as int32
	var V, ck, w, cl, cm, cn, co, aW, ex, cp, ey, ez, at, cq, cr, cs int32
	var ct, cu, o, x, cv, cw, cx, eA, eB, eC, cy, cz, aX, eD, eE, eF int32
	var eG, cA, eH, au, eI, cB, cC, cD, cE, W, X, aY, cF, y, cG, cH int32
	var cI, cJ, aZ, eJ, cK, eK, eL, z, Y, a0, a1, eM, cL, cM, eN, cN int32
	var eO, a2, cO, cP, eP, eQ, cQ, eR, g, f, i, av, cR, eS, eT, cS int32
	var a3, a4, cT, eU, cU, aw, cV, eV, cW, eW, a5, a6, eX, eY, eZ, cX int32
	var cY, a7, e0, a8, a9, ba, cZ, c0, Z, aa, bb, c1, A, c2, c3, c4 int32
	var c5, bc, e1, c6, e2, e3, B, ab, bd, be, e4, c7, c8, e5, c9, e6 int32
	var bf, da, db, l, k, e7, bg, e8, dc, e9, ax, fa, dd, de, bh, ac int32
	var df, bi, bj, C, dg, dh, di, dj, bk, fb, dk, fc, fd, ay, dl, dm int32
	var dn, fe, ff, do, fg, az, fh, dp, dq, dr, ds, ad, ae, bl, dt, D int32
	var du, dv, dw, dx, bm, fi, dy, fj, fk, E, af, bn, bo, fl, dz, dA int32
	var fm, dB, fn, bp, dC, dD, j, h, fo, F, dE, dF, dG, dH, bq, fp int32
	var dI, fq, aA, fr, dJ, dK, dL, dM, ag, ah, br, dN, G, dO, dP, dQ int32
	var dR, bs, fs, dS, ft, fu, H, ai, bt, bu, fv, dT, dU, fw, dV, fx int32
	var bv, dW, dX, aB, I, aj, dY, dZ, d0, d1, d2, fy, d3, fz, bw, fA int32
	var c, fB, fC, aC int32
	J = 0
	d4 = m.G0
	b = d4 - 16
	m.G0 = b
	if l0 == J {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 80
	d5 = *(*int32)(unsafe.Add(a, _consts[56]))
	ak = m.T0[d5].(func(*base.Module, int32) int32)(m, 81)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	if ak == 0 {
		aC = J
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aD != 0 {
		goto t
	}
	d = ak
	e = 0
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG != 0 {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ej == 0 {
		goto w
	}
x:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e+3 < t {
		goto y
	}
	if t <= 0 {
		goto z
	}
	if 1048575 < uint32(t) {
		c = d
		goto a
	}
	b0 = 1048576
	b1 = 1
	b2 = int32(uint32(t+b1) >> (uint(b1) % 32))
	if uint32(b0-b2) < uint32(t) {
		goto A
	}
	b3 = b2 + t
B:
	aL = b3
C:
	el = *(*int32)(unsafe.Add(a, _consts[57]))
	b4 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, d, aL+1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	if b4 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	R = b4
D:
	en = 12079
	*(*uint16)(unsafe.Add(a, uint32(e+R))) = uint16(en)
	aM = e + 2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN != 0 {
		goto E
	}
	aq = aM
	ar = R
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aU == 0 {
		goto G
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if cj == 0 {
		goto H
	}
	aV = aU
	as = aq
	V = ar
	ck = cj
I:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w <= as {
		goto J
	}
	at = V
	cq = ck
K:
	*(*uint8)(unsafe.Add(a, uint32(as+at))) = uint8(cq)
	cr = 1
	cs = as + cr
	ct = aV + cr
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if cu != 0 {
		aV = ct
		as = cs
		V = at
		ck = cu
		goto I
	}
	o = cs
	x = at
n:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cv <= 0 {
		goto L
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o+10 < cw {
		goto M
	}
	cx = Fn12577(m, x, b+12)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	if cx == 0 {
		c = x
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cy = eB
	cz = eC
	aX = cx
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = cy
	eD = Fn27984(m, o+aX, cz-o, 8953803, b)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	g = eD + o
	f = aX
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av == 0 {
		goto e
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cR != 47 {
		goto P
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 25 < uint32((eS&223-65)&255) {
		goto e
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if eT != 58 {
		goto e
	}
	cS = 8834400
	if av == cS {
		goto Q
	}
	if av == 0 {
		goto R
	}
	a3 = av
	a4 = cS
S:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cT != eU {
		goto T
	}
	cU = 1
	if cT != 0 {
		a3 = a3 + cU
		a4 = a4 + cU
		goto S
	}
	aw = 1
h:
	if aw == 0 {
		goto e
	}
	cV = g + 3
	eV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eV <= cV {
		goto U
	}
	a5 = f
V:
	a6 = g + a5
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(eX)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(a6+1))) = uint8(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*uint8)(unsafe.Add(a, uint32(a6+2))) = uint8(eZ)
	cX = cV
	cY = a5
	a7 = i + 3
W:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	a8 = e0
	a9 = cX
	ba = cY
	cZ = a7
X:
	if a8&255 == 0 {
		goto Y
	}
	c0 = a8
	Z = a9
	aa = ba
	bb = cZ
Z:
	c1 = Z + 3
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A <= c1 {
		goto aa
	}
	B = c0
	ab = aa
ab:
	if uint32((B-48)&255) < 10 {
		goto i
	}
	if uint32((B&-33-65)&255) < 26 {
		goto i
	}
	bd = B & 255
	switch bd - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 26, 28, 31, 62, 93:
		goto i
	default:
	}
	be = Z + ab
	e4 = 37
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(e4)
	c7 = B & 15
	if 9 < uint32(c7) {
		goto ac
	}
	c8 = 48
ad:
	e5 = c8 + c7
	*(*uint8)(unsafe.Add(a, uint32(be+2))) = uint8(e5)
	if 159 < uint32(bd) {
		goto ae
	}
	c9 = 48
af:
	e6 = int32(uint32(bd)>>4) + c9
	*(*uint8)(unsafe.Add(a, uint32(be+1))) = uint8(e6)
	bf = c1
ag:
	da = bb + 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if db != 0 {
		c0 = db
		Z = bf
		aa = ab
		bb = da
		goto Z
	}
	l = bf
	k = ab
o:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e7 != 0 {
		goto ah
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fe == 0 {
		goto ai
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l+3 < ff {
		goto aj
	}
	do = Fn12577(m, k, b+12)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	if do == 0 {
		c = k
		goto a
	}
	az = do
ak:
	fh = 63
	*(*uint8)(unsafe.Add(a, uint32(l+az))) = uint8(fh)
	dp = l + 1
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if dr == 0 {
		goto al
	}
	ds = dr
	ad = dp
	ae = az
	bl = dq
am:
	dt = ad + 3
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D <= dt {
		goto an
	}
	E = ds
	af = ae
ao:
	if uint32((E-48)&255) < 10 {
		goto j
	}
	if uint32((E&-33-65)&255) < 26 {
		goto j
	}
	bn = E & 255
	switch bn - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 30, 31, 58, 60, 62, 93:
		goto j
	default:
	}
	bo = ad + af
	fl = 37
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(fl)
	dz = E & 15
	if 9 < uint32(dz) {
		goto ap
	}
	dA = 48
aq:
	fm = dA + dz
	*(*uint8)(unsafe.Add(a, uint32(bo+2))) = uint8(fm)
	if 159 < uint32(bn) {
		goto ar
	}
	dB = 48
as:
	fn = int32(uint32(bn)>>4) + dB
	*(*uint8)(unsafe.Add(a, uint32(bo+1))) = uint8(fn)
	bp = dt
at:
	dC = bl + 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if dD != 0 {
		ds = dD
		ad = bp
		ae = af
		bl = dC
		goto am
	}
	j = bp
	h = af
d:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fo == 0 {
		aB = j
		I = h
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j+3 < F {
		goto au
	}
	if F <= 0 {
		goto av
	}
	if 1048575 < uint32(F) {
		c = h
		goto a
	}
	dE = 1048576
	dF = 1
	dG = int32(uint32(F+dF) >> (uint(dF) % 32))
	if uint32(dE-dG) < uint32(F) {
		goto aw
	}
	dH = dG + F
ax:
	bq = dH
ay:
	fp = *(*int32)(unsafe.Add(a, _consts[57]))
	dI = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, h, bq+1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto b
	}
	if dI == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	aA = dI
az:
	fr = 35
	*(*uint8)(unsafe.Add(a, uint32(aA+j))) = uint8(fr)
	dJ = j + 1
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if dL == 0 {
		goto aA
	}
	dM = dL
	ag = dJ
	ah = aA
	br = dK
aB:
	dN = ag + 3
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G <= dN {
		goto aC
	}
	H = dM
	ai = ah
aD:
	if uint32((H-48)&255) < 10 {
		goto k
	}
	if uint32((H&-33-65)&255) < 26 {
		goto k
	}
	bt = H & 255
	switch bt - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 30, 31, 58, 60, 62, 93:
		goto k
	default:
	}
	bu = ag + ai
	fv = 37
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(fv)
	dT = H & 15
	if 9 < uint32(dT) {
		goto aE
	}
	dU = 48
aF:
	fw = dU + dT
	*(*uint8)(unsafe.Add(a, uint32(bu+2))) = uint8(fw)
	if 159 < uint32(bt) {
		goto aG
	}
	dV = 48
aH:
	fx = int32(uint32(bt)>>4) + dV
	*(*uint8)(unsafe.Add(a, uint32(bu+1))) = uint8(fx)
	bv = dN
aI:
	dW = br + 1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if dX != 0 {
		dM = dX
		ag = bv
		ah = ai
		br = dW
		goto aB
	}
	aB = bv
	I = ai
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB < aj {
		goto aJ
	}
	if aj <= 0 {
		goto aK
	}
	if 1048575 < uint32(aj) {
		c = I
		goto a
	}
	dY = 1
	dZ = aj + dY
	d0 = int32(uint32(dZ) >> (uint(dY) % 32))
	if uint32(1048576-d0) < uint32(aj) {
		goto aL
	}
	d1 = dZ + d0
aM:
	d2 = d1
aN:
	fy = *(*int32)(unsafe.Add(a, _consts[57]))
	d3 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, I, d2)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto b
	}
	if d3 == 0 {
		c = I
		goto a
	}
	bw = d3
aO:
	fA = 0
	*(*uint8)(unsafe.Add(a, uint32(bw+aB))) = uint8(fA)
	aC = bw
g:
	m.G0 = b + 16
	return aC
s:
	aC = J
	goto g
b:
	return 0
a:
	fB = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[fB].(func(*base.Module, int32))(m, c)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto b
	}
	aC = 0
	goto g
t:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bx == 0 {
		goto aP
	}
	by = bx
	K = J
	L = ak
aQ:
	bz = K + aD
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p <= K {
		goto aR
	}
	bF = by
	n = L
aS:
	*(*uint8)(unsafe.Add(a, uint32(K+n))) = uint8(bF)
	bG = 1
	al = K + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bz+bG))))
	if bH != 0 {
		by = bH
		K = al
		L = n
		goto aQ
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al < q {
		am = al
		an = n
		goto q
	}
	if q <= 0 {
		goto aT
	}
	if 1048575 < uint32(q) {
		c = n
		goto a
	}
	bI = 1048576
	bJ = 1
	bK = int32(uint32(q+bJ) >> (uint(bJ) % 32))
	if uint32(bI-bK) < uint32(q) {
		goto aU
	}
	bL = bK + q
aV:
	aF = bL
aW:
	ea = *(*int32)(unsafe.Add(a, _consts[57]))
	bM = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, n, aF+1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	if bM == 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	am = al
	an = bM
q:
	ec = 58
	*(*uint8)(unsafe.Add(a, uint32(am+an))) = uint8(ec)
	d = an
	e = am + 1
	goto u
aP:
	am = J
	an = ak
	goto q
aR:
	if p <= 0 {
		goto aX
	}
	if 1048575 < uint32(p) {
		c = L
		goto a
	}
	bA = 1048576
	bB = 1
	bC = int32(uint32(p+bB) >> (uint(bB) % 32))
	if uint32(bA-bC) < uint32(p) {
		goto aY
	}
	bD = bC + p
aZ:
	aE = bD
a0:
	d7 = *(*int32)(unsafe.Add(a, _consts[57]))
	bE = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, L, aE+1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	if bE == 0 {
		c = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bF = d9
	n = bE
	goto aS
aX:
	aE = 80
	goto a0
aY:
	bD = bA
	goto aZ
aT:
	aF = 80
	goto aW
aU:
	bL = bI
	goto aV
v:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bN == 0 {
		j = e
		h = d
		goto d
	}
	bO = bN
	N = e
	O = d
	aH = aG
a1:
	bP = N + 3
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r <= bP {
		goto a2
	}
	s = bO
	P = O
a3:
	Q = s & 255
	switch Q - 36 {
	case 0, 2, 7, 8, 11, 22, 23, 25, 27, 28, 55, 57:
		goto f
	default:
	}
	if uint32((s-48)&255) < 10 {
		goto f
	}
	if uint32((s&-33-65)&255) < 26 {
		goto f
	}
	switch Q - 33 {
	case 0, 6, 7, 8, 9, 12, 13, 62:
		goto f
	case 1, 2, 3, 4, 5, 10, 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61:
		goto r
	default:
	}
	if Q != 126 {
		goto r
	}
f:
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(s)
	aK = N + 1
a4:
	bY = aH + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if bZ != 0 {
		bO = bZ
		N = aK
		O = P
		aH = bY
		goto a1
	}
	j = aK
	h = P
	goto d
a2:
	if r <= 0 {
		goto a5
	}
	if 1048575 < uint32(r) {
		c = O
		goto a
	}
	bQ = 1048576
	bR = 1
	bS = int32(uint32(r+bR) >> (uint(bR) % 32))
	if uint32(bQ-bS) < uint32(r) {
		goto a6
	}
	bT = bS + r
a7:
	aI = bT
a8:
	ed = *(*int32)(unsafe.Add(a, _consts[57]))
	bU = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, O, aI+1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto b
	}
	if bU == 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	s = ef
	P = bU
	goto a3
a5:
	aI = 80
	goto a8
a6:
	bT = bQ
	goto a7
r:
	aJ = N + P
	eg = 37
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(eg)
	bV = s & 15
	if 9 < uint32(bV) {
		goto a9
	}
	bW = 48
ba:
	eh = bW + bV
	*(*uint8)(unsafe.Add(a, uint32(aJ+2))) = uint8(eh)
	if 159 < uint32(Q) {
		goto bb
	}
	bX = 48
bc:
	ei = int32(uint32(Q)>>4) + bX
	*(*uint8)(unsafe.Add(a, uint32(aJ+1))) = uint8(ei)
	aK = bP
	goto a4
a9:
	bW = 55
	goto ba
bb:
	bX = 55
	goto bc
bd:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eF != 0 {
		goto be
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eP == 0 {
		goto bf
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e+3 < eQ {
		goto bg
	}
	cQ = Fn12577(m, d, b+12)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	if cQ == 0 {
		c = d
		goto a
	}
	g = e
	f = cQ
	goto c
w:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ek == 0 {
		goto bd
	}
	goto x
y:
	R = d
	goto D
z:
	aL = 80
	goto C
A:
	b3 = b0
	goto B
E:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if b5 == 0 {
		goto bh
	}
	b6 = b5
	S = aM
	T = R
	aO = aN
bi:
	b7 = S + 3
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u <= b7 {
		goto bj
	}
	v = b6
	U = T
bk:
	if uint32((v-48)&255) < 10 {
		goto l
	}
	if uint32((v&-33-65)&255) < 26 {
		goto l
	}
	aQ = v & 255
	switch aQ - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 62, 93:
		goto l
	default:
	}
	aR = S + U
	er = 37
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(er)
	cd = v & 15
	if 9 < uint32(cd) {
		goto bl
	}
	ce = 48
bm:
	es = ce + cd
	*(*uint8)(unsafe.Add(a, uint32(aR+2))) = uint8(es)
	if 159 < uint32(aQ) {
		goto bn
	}
	cf = 48
bo:
	et = int32(uint32(aQ)>>4) + cf
	*(*uint8)(unsafe.Add(a, uint32(aR+1))) = uint8(et)
	aS = b7
bp:
	cg = aO + 1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if ch != 0 {
		b6 = ch
		S = aS
		T = U
		aO = cg
		goto bi
	}
	ao = aS
	ap = U
bq:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao+3 < eu {
		goto br
	}
	ci = Fn12577(m, ap, b+12)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto b
	}
	if ci == 0 {
		c = ap
		goto a
	}
	aT = ci
bs:
	ew = 64
	*(*uint8)(unsafe.Add(a, uint32(ao+aT))) = uint8(ew)
	aq = ao + 1
	ar = aT
	goto F
bh:
	ao = aM
	ap = R
	goto bq
bj:
	if u <= 0 {
		goto bt
	}
	if 1048575 < uint32(u) {
		c = T
		goto a
	}
	b8 = 1048576
	b9 = 1
	ca = int32(uint32(u+b9) >> (uint(b9) % 32))
	if uint32(b8-ca) < uint32(u) {
		goto bu
	}
	cb = ca + u
bv:
	aP = cb
bw:
	eo = *(*int32)(unsafe.Add(a, _consts[57]))
	cc = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, T, aP+1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto b
	}
	if cc == 0 {
		c = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	v = eq
	U = cc
	goto bk
bt:
	aP = 80
	goto bw
bu:
	cb = b8
	goto bv
l:
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(v)
	aS = S + 1
	goto bp
bl:
	ce = 55
	goto bm
bn:
	cf = 55
	goto bo
br:
	aT = ap
	goto bs
G:
	o = aq
	x = ar
	goto n
H:
	o = aq
	x = ar
	goto n
J:
	if w <= 0 {
		goto bx
	}
	if 1048575 < uint32(w) {
		c = V
		goto a
	}
	cl = 1048576
	cm = 1
	cn = int32(uint32(w+cm) >> (uint(cm) % 32))
	if uint32(cl-cn) < uint32(w) {
		goto by
	}
	co = cn + w
bz:
	aW = co
bA:
	ex = *(*int32)(unsafe.Add(a, _consts[57]))
	cp = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, V, aW+1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto b
	}
	if cp == 0 {
		c = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	at = cp
	cq = ez
	goto K
bx:
	aW = 80
	goto bA
by:
	co = cl
	goto bz
L:
	g = o
	f = x
	goto c
M:
	cy = cv
	cz = cw
	aX = x
	goto N
be:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e+3 < eG {
		goto bB
	}
	cA = Fn12577(m, d, b+12)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto b
	}
	if cA == 0 {
		c = d
		goto a
	}
	au = cA
bC:
	eI = 12079
	*(*uint16)(unsafe.Add(a, uint32(e+au))) = uint16(eI)
	cB = e + 2
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if cD == 0 {
		g = cB
		f = au
		goto c
	}
	cE = cD
	W = cB
	X = au
	aY = cC
bD:
	cF = W + 3
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y <= cF {
		goto bE
	}
	z = cE
	Y = X
bF:
	if uint32((z-48)&255) < 10 {
		goto m
	}
	if uint32((z&-33-65)&255) < 26 {
		goto m
	}
	a0 = z & 255
	switch a0 - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 31, 62, 93:
		goto m
	default:
	}
	a1 = W + Y
	eM = 37
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(eM)
	cL = z & 15
	if 9 < uint32(cL) {
		goto bG
	}
	cM = 48
bH:
	eN = cM + cL
	*(*uint8)(unsafe.Add(a, uint32(a1+2))) = uint8(eN)
	if 159 < uint32(a0) {
		goto bI
	}
	cN = 48
bJ:
	eO = int32(uint32(a0)>>4) + cN
	*(*uint8)(unsafe.Add(a, uint32(a1+1))) = uint8(eO)
	a2 = cF
bK:
	cO = aY + 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if cP != 0 {
		cE = cP
		W = a2
		X = Y
		aY = cO
		goto bD
	}
	g = a2
	f = Y
	goto c
bB:
	au = d
	goto bC
bE:
	if y <= 0 {
		goto bL
	}
	if 1048575 < uint32(y) {
		c = X
		goto a
	}
	cG = 1048576
	cH = 1
	cI = int32(uint32(y+cH) >> (uint(cH) % 32))
	if uint32(cG-cI) < uint32(y) {
		goto bM
	}
	cJ = cI + y
bN:
	aZ = cJ
bO:
	eJ = *(*int32)(unsafe.Add(a, _consts[57]))
	cK = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, X, aZ+1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto b
	}
	if cK == 0 {
		c = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	z = eL
	Y = cK
	goto bF
bL:
	aZ = 80
	goto bO
bM:
	cJ = cG
	goto bN
m:
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(z)
	a2 = W + 1
	goto bK
bG:
	cM = 55
	goto bH
bI:
	cN = 55
	goto bJ
bf:
	g = e
	f = d
	goto c
bg:
	g = e
	f = d
	goto c
O:
	l = g
	k = f
	goto o
e:
	cX = g
	cY = f
	a7 = i
	goto W
P:
	a8 = cR
	a9 = g
	ba = f
	cZ = i
	goto X
Q:
	aw = 1
	goto h
R:
	aw = 0
	goto h
T:
	aw = 0
	goto h
U:
	cW = Fn12577(m, f, b+12)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto b
	}
	if cW == 0 {
		c = f
		goto a
	}
	a5 = cW
	goto V
Y:
	l = a9
	k = ba
	goto o
aa:
	if A <= 0 {
		goto bP
	}
	if 1048575 < uint32(A) {
		c = aa
		goto a
	}
	c2 = 1048576
	c3 = 1
	c4 = int32(uint32(A+c3) >> (uint(c3) % 32))
	if uint32(c2-c4) < uint32(A) {
		goto bQ
	}
	c5 = c4 + A
bR:
	bc = c5
bS:
	e1 = *(*int32)(unsafe.Add(a, _consts[57]))
	c6 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, aa, bc+1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	if c6 == 0 {
		c = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	B = e3
	ab = c6
	goto ab
bP:
	bc = 80
	goto bS
bQ:
	c5 = c2
	goto bR
i:
	*(*uint8)(unsafe.Add(a, uint32(Z+ab))) = uint8(B)
	bf = Z + 1
	goto ag
ac:
	c8 = 55
	goto ad
ae:
	c9 = 55
	goto af
ah:
	bg = l + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bg < e8 {
		goto bT
	}
	dc = Fn12577(m, k, b+12)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
	if dc == 0 {
		c = k
		goto a
	}
	ax = dc
bU:
	fa = 63
	*(*uint8)(unsafe.Add(a, uint32(l+ax))) = uint8(fa)
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if de == 0 {
		goto bV
	}
	bh = bg
	ac = ax
	df = de
	bi = dd
bW:
	bj = bh + 1
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C <= bj {
		goto bX
	}
	ay = ac
	dl = df
bY:
	*(*uint8)(unsafe.Add(a, uint32(bh+ay))) = uint8(dl)
	dm = bi + 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if dn != 0 {
		bh = bj
		ac = ay
		df = dn
		bi = dm
		goto bW
	}
	j = bj
	h = ay
	goto d
bT:
	ax = k
	goto bU
bV:
	j = bg
	h = ax
	goto d
bX:
	if C <= 0 {
		goto bZ
	}
	if 1048575 < uint32(C) {
		c = ac
		goto a
	}
	dg = 1048576
	dh = 1
	di = int32(uint32(C+dh) >> (uint(dh) % 32))
	if uint32(dg-di) < uint32(C) {
		goto b0
	}
	dj = di + C
b1:
	bk = dj
b2:
	fb = *(*int32)(unsafe.Add(a, _consts[57]))
	dk = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, ac, bk+1)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto b
	}
	if dk == 0 {
		c = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	ay = dk
	dl = fd
	goto bY
bZ:
	bk = 80
	goto b2
b0:
	dj = dg
	goto b1
ai:
	j = l
	h = k
	goto d
aj:
	az = k
	goto ak
al:
	j = dp
	h = az
	goto d
an:
	if D <= 0 {
		goto b3
	}
	if 1048575 < uint32(D) {
		c = ae
		goto a
	}
	du = 1048576
	dv = 1
	dw = int32(uint32(D+dv) >> (uint(dv) % 32))
	if uint32(du-dw) < uint32(D) {
		goto b4
	}
	dx = dw + D
b5:
	bm = dx
b6:
	fi = *(*int32)(unsafe.Add(a, _consts[57]))
	dy = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, ae, bm+1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	if dy == 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	E = fk
	af = dy
	goto ao
b3:
	bm = 80
	goto b6
b4:
	dx = du
	goto b5
j:
	*(*uint8)(unsafe.Add(a, uint32(ad+af))) = uint8(E)
	bp = ad + 1
	goto at
ap:
	dA = 55
	goto aq
ar:
	dB = 55
	goto as
au:
	aA = h
	goto az
av:
	bq = 80
	goto ay
aw:
	dH = dE
	goto ax
aA:
	aB = dJ
	I = aA
	goto p
aC:
	if G <= 0 {
		goto b7
	}
	if 1048575 < uint32(G) {
		c = ah
		goto a
	}
	dO = 1048576
	dP = 1
	dQ = int32(uint32(G+dP) >> (uint(dP) % 32))
	if uint32(dO-dQ) < uint32(G) {
		goto b8
	}
	dR = dQ + G
b9:
	bs = dR
ca:
	fs = *(*int32)(unsafe.Add(a, _consts[57]))
	dS = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ah, bs+1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto b
	}
	if dS == 0 {
		c = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	H = fu
	ai = dS
	goto aD
b7:
	bs = 80
	goto ca
b8:
	dR = dO
	goto b9
k:
	*(*uint8)(unsafe.Add(a, uint32(ag+ai))) = uint8(H)
	bv = ag + 1
	goto aI
aE:
	dU = 55
	goto aF
aG:
	dV = 55
	goto aH
aJ:
	bw = I
	goto aO
aK:
	d2 = 81
	goto aN
aL:
	d1 = 1048577
	goto aM
}
func Fn19825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bX, bY, an, i, l, h, ar, bZ, as, b0, ao, at, n, c, b, b1 int32
	var d, e, b2, f, b3, g, b4, au, o, b5, b6, b7, b8, av, p, b9 int32
	var ca, cb, cc, aw, ap, ax, cd, aq, ay, ce, az, q, cf, cg, ch, ci int32
	var aA, r, cj, ck, cl, cm, aB, s, cn, co, cp, cq, aC, aD, cr, aE int32
	var cs, aF, t, ct, cu, cv, cw, aG, u, cx, cy, cz, cA, aH, v, cB int32
	var cC, cD, cE, aI, aJ, cF, aK, cG, aL, w, cH, cI, cJ, cK, aM, x int32
	var cL, cM, cN, cO, aN, y, cP, cQ, cR, cS, aO, aP, cT, aQ, cU, aR int32
	var z, cV, cW, cX, cY, aS, A, cZ, c0, c1, c2, aT, B, c3, c4, c5 int32
	var c6, aU, aV, c7, aW, c8, aX, C, c9, da, db, dc, aY, D, dd, de int32
	var df, dg, aZ, E, dh, di, dj, dk, a0, a1, dl, a2, dm, a3, F, dn int32
	var do, dp, dq, a4, G, dr, ds, dt, du, a5, H, dv, dw, dx, dy, a6 int32
	var a7, dz, a8, dA, a9, I, dB, dC, dD, dE, ba, J, dF, dG, dH, dI int32
	var bb, K, dJ, dK, dL, dM, bc, bd, dN, be, dO, bf, L, dP, dQ, dR int32
	var dS, bg, N, dT, dU, dV, dW, bh, O, dX, dY, dZ, d0, bi, bj, d1 int32
	var bk, d2, bl, P, d3, d4, d5, d6, bm, Q, d7, d8, d9, ea, bn, R int32
	var eb, ec, ed, ee, bo, bp, ef, bq, eg, br, S, eh, ei, ej, ek, bs int32
	var T, el, em, en, eo, bt, U, ep, eq, er, es, bu, bv, et, bw, eu int32
	var bx, V, ev, ew, ex, ey, by, W, ez, eA, eB, eC, bz, X, eD, eE int32
	var eF, eG, bA, bB, eH, bC, eI, bD, Y, eJ, eK, eL, eM, bE, Z, eN int32
	var eO, eP, eQ, bF, aa, eR, eS, eT, eU, bG, bH, eV, bI, eW, bJ, ab int32
	var eX, eY, eZ, e0, bK, ac, e1, e2, e3, e4, bL, ad, e5, e6, e7, e8 int32
	var bM, bN, e9, bO, fa, bP, ae, fb, fc, fd, fe, bQ, af, ff, fg, fh int32
	var fi, bR, ag, fj, fk, fl, fm, bS, j, fn, fo, ah, fp, k, fq, fr int32
	var fs, bT, ai, ft, fu, fv, fw, bU, aj, fx, fy, fz, fA, bV, ak, fB int32
	var fC, fD, fE, bW, al, fF, fG, fH, am, fI, fJ, fK int32
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = 16
	l = -16711936
	h = 8
	ar = int32(uint32((an^base.I32_rotr(an, i))&l)>>(uint(h)%32)) ^ base.I32_rotr(an, h)
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = ar ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = int32(uint32((ao^base.I32_rotr(ao, i))&l)>>(uint(h)%32)) ^ base.I32_rotr(ao, h)
	n = as ^ b0 ^ at
	c = 6
	b = 1020
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(c)%32))&b)+uint32(_consts[59])))
	d = 255
	e = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(n&d<<(uint(e)%32))+uint32(_consts[60])))
	f = 14
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[61])))
	g = 22
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[62])))
	au = b1 ^ b2 ^ b3 ^ b4
	o = au + as
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[59])))
	b6 = *(*int32)(unsafe.Add(a, uint32(o&d<<(uint(e)%32))+uint32(_consts[60])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[61])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[62])))
	av = b5 ^ b6 ^ b7 ^ b8
	p = av + au
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ca = *(*int32)(unsafe.Add(a, uint32(p&d<<(uint(e)%32))+uint32(_consts[60])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aw = b9 ^ ca ^ cb ^ cc
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = aw ^ (int32(uint32((ap^base.I32_rotr(ap, i))&l)>>(uint(h)%32)) ^ base.I32_rotr(ap, h))
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = aw + av ^ (int32(uint32((aq^base.I32_rotr(aq, i))&l)>>(uint(h)%32)) ^ base.I32_rotr(aq, h))
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	az = ay ^ ce
	q = ax ^ cd ^ az
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cg = *(*int32)(unsafe.Add(a, uint32(q&d<<(uint(e)%32))+uint32(_consts[60])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aA = cf ^ cg ^ ch ^ ci
	r = aA + az
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ck = *(*int32)(unsafe.Add(a, uint32(r&d<<(uint(e)%32))+uint32(_consts[60])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aB = cj ^ ck ^ cl ^ cm
	s = aB + aA
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[59])))
	co = *(*int32)(unsafe.Add(a, uint32(s&d<<(uint(e)%32))+uint32(_consts[60])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aC = cn ^ co ^ cp ^ cq
	aD = aC ^ at
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aE = aC + aB ^ ar
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aF = aE ^ cs
	t = aD ^ cr ^ aF
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cu = *(*int32)(unsafe.Add(a, uint32(t&d<<(uint(e)%32))+uint32(_consts[60])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aG = ct ^ cu ^ cv ^ cw
	u = aG + aF
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cy = *(*int32)(unsafe.Add(a, uint32(u&d<<(uint(e)%32))+uint32(_consts[60])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aH = cx ^ cy ^ cz ^ cA
	v = aH + aG
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cC = *(*int32)(unsafe.Add(a, uint32(v&d<<(uint(e)%32))+uint32(_consts[60])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aI = cB ^ cC ^ cD ^ cE
	aJ = aI ^ ax
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aK = aI + aH ^ ay
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aL = aK ^ cG
	w = aJ ^ cF ^ aL
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cI = *(*int32)(unsafe.Add(a, uint32(w&d<<(uint(e)%32))+uint32(_consts[60])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aM = cH ^ cI ^ cJ ^ cK
	x = aM + aL
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cM = *(*int32)(unsafe.Add(a, uint32(x&d<<(uint(e)%32))+uint32(_consts[60])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aN = cL ^ cM ^ cN ^ cO
	y = aN + aM
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cQ = *(*int32)(unsafe.Add(a, uint32(y&d<<(uint(e)%32))+uint32(_consts[60])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aO = cP ^ cQ ^ cR ^ cS
	aP = aO ^ aD
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aQ = aO + aN ^ aE
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aR = aQ ^ cU
	z = aP ^ cT ^ aR
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cW = *(*int32)(unsafe.Add(a, uint32(z&d<<(uint(e)%32))+uint32(_consts[60])))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aS = cV ^ cW ^ cX ^ cY
	A = aS + aR
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(c)%32))&b)+uint32(_consts[59])))
	c0 = *(*int32)(unsafe.Add(a, uint32(A&d<<(uint(e)%32))+uint32(_consts[60])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[61])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aT = cZ ^ c0 ^ c1 ^ c2
	B = aT + aS
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(c)%32))&b)+uint32(_consts[59])))
	c4 = *(*int32)(unsafe.Add(a, uint32(B&d<<(uint(e)%32))+uint32(_consts[60])))
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[61])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aU = c3 ^ c4 ^ c5 ^ c6
	aV = aU ^ aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	aW = aU + aT ^ aK
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aX = aW ^ c8
	C = aV ^ c7 ^ aX
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(c)%32))&b)+uint32(_consts[59])))
	da = *(*int32)(unsafe.Add(a, uint32(C&d<<(uint(e)%32))+uint32(_consts[60])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aY = c9 ^ da ^ db ^ dc
	D = aY + aX
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(c)%32))&b)+uint32(_consts[59])))
	de = *(*int32)(unsafe.Add(a, uint32(D&d<<(uint(e)%32))+uint32(_consts[60])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aZ = dd ^ de ^ df ^ dg
	E = aZ + aY
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(c)%32))&b)+uint32(_consts[59])))
	di = *(*int32)(unsafe.Add(a, uint32(E&d<<(uint(e)%32))+uint32(_consts[60])))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&b)+uint32(_consts[62])))
	a0 = dh ^ di ^ dj ^ dk
	a1 = a0 ^ aP
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	a2 = a0 + aZ ^ aQ
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	a3 = a2 ^ dm
	F = a1 ^ dl ^ a3
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(c)%32))&b)+uint32(_consts[59])))
	do = *(*int32)(unsafe.Add(a, uint32(F&d<<(uint(e)%32))+uint32(_consts[60])))
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&b)+uint32(_consts[62])))
	a4 = dn ^ do ^ dp ^ dq
	G = a4 + a3
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ds = *(*int32)(unsafe.Add(a, uint32(G&d<<(uint(e)%32))+uint32(_consts[60])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[61])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(g)%32))&b)+uint32(_consts[62])))
	a5 = dr ^ ds ^ dt ^ du
	H = a5 + a4
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dw = *(*int32)(unsafe.Add(a, uint32(H&d<<(uint(e)%32))+uint32(_consts[60])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&b)+uint32(_consts[62])))
	a6 = dv ^ dw ^ dx ^ dy
	a7 = a6 ^ aV
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	a8 = a6 + a5 ^ aW
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	a9 = a8 ^ dA
	I = a7 ^ dz ^ a9
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dC = *(*int32)(unsafe.Add(a, uint32(I&d<<(uint(e)%32))+uint32(_consts[60])))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&b)+uint32(_consts[62])))
	ba = dB ^ dC ^ dD ^ dE
	J = ba + a9
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dG = *(*int32)(unsafe.Add(a, uint32(J&d<<(uint(e)%32))+uint32(_consts[60])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bb = dF ^ dG ^ dH ^ dI
	K = bb + ba
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dK = *(*int32)(unsafe.Add(a, uint32(K&d<<(uint(e)%32))+uint32(_consts[60])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bc = dJ ^ dK ^ dL ^ dM
	bd = bc ^ a1
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	be = bc + bb ^ a2
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	bf = be ^ dO
	L = bd ^ dN ^ bf
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L&d<<(uint(e)%32))+uint32(_consts[60])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bg = dP ^ dQ ^ dR ^ dS
	N = bg + bf
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dU = *(*int32)(unsafe.Add(a, uint32(N&d<<(uint(e)%32))+uint32(_consts[60])))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bh = dT ^ dU ^ dV ^ dW
	O = bh + bg
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dY = *(*int32)(unsafe.Add(a, uint32(O&d<<(uint(e)%32))+uint32(_consts[60])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[61])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bi = dX ^ dY ^ dZ ^ d0
	bj = bi ^ a7
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bk = bi + bh ^ a8
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	bl = bk ^ d2
	P = bj ^ d1 ^ bl
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(c)%32))&b)+uint32(_consts[59])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P&d<<(uint(e)%32))+uint32(_consts[60])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[61])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bm = d3 ^ d4 ^ d5 ^ d6
	Q = bm + bl
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(c)%32))&b)+uint32(_consts[59])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q&d<<(uint(e)%32))+uint32(_consts[60])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bn = d7 ^ d8 ^ d9 ^ ea
	R = bn + bm
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ec = *(*int32)(unsafe.Add(a, uint32(R&d<<(uint(e)%32))+uint32(_consts[60])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bo = eb ^ ec ^ ed ^ ee
	bp = bo ^ bd
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bq = bo + bn ^ be
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	br = bq ^ eg
	S = bp ^ ef ^ br
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ei = *(*int32)(unsafe.Add(a, uint32(S&d<<(uint(e)%32))+uint32(_consts[60])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bs = eh ^ ei ^ ej ^ ek
	T = bs + br
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(c)%32))&b)+uint32(_consts[59])))
	em = *(*int32)(unsafe.Add(a, uint32(T&d<<(uint(e)%32))+uint32(_consts[60])))
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bt = el ^ em ^ en ^ eo
	U = bt + bs
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eq = *(*int32)(unsafe.Add(a, uint32(U&d<<(uint(e)%32))+uint32(_consts[60])))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&b)+uint32(_consts[61])))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bu = ep ^ eq ^ er ^ es
	bv = bu ^ bj
	et = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	bw = bu + bt ^ bk
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	bx = bw ^ eu
	V = bv ^ et ^ bx
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ew = *(*int32)(unsafe.Add(a, uint32(V&d<<(uint(e)%32))+uint32(_consts[60])))
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&b)+uint32(_consts[62])))
	by = ev ^ ew ^ ex ^ ey
	W = by + bx
	ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eA = *(*int32)(unsafe.Add(a, uint32(W&d<<(uint(e)%32))+uint32(_consts[60])))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bz = ez ^ eA ^ eB ^ eC
	X = bz + by
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eE = *(*int32)(unsafe.Add(a, uint32(X&d<<(uint(e)%32))+uint32(_consts[60])))
	eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bA = eD ^ eE ^ eF ^ eG
	bB = bA ^ bp
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	bC = bA + bz ^ bq
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	bD = bC ^ eI
	Y = bB ^ eH ^ bD
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eK = *(*int32)(unsafe.Add(a, uint32(Y&d<<(uint(e)%32))+uint32(_consts[60])))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bE = eJ ^ eK ^ eL ^ eM
	Z = bE + bD
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eO = *(*int32)(unsafe.Add(a, uint32(Z&d<<(uint(e)%32))+uint32(_consts[60])))
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bF = eN ^ eO ^ eP ^ eQ
	aa = bF + bE
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eS = *(*int32)(unsafe.Add(a, uint32(aa&d<<(uint(e)%32))+uint32(_consts[60])))
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bG = eR ^ eS ^ eT ^ eU
	bH = bG ^ bv
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	bI = bG + bF ^ bw
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bJ = bI ^ eW
	ab = bH ^ eV ^ bJ
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eY = *(*int32)(unsafe.Add(a, uint32(ab&d<<(uint(e)%32))+uint32(_consts[60])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(f)%32))&b)+uint32(_consts[61])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bK = eX ^ eY ^ eZ ^ e0
	ac = bK + bJ
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(c)%32))&b)+uint32(_consts[59])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ac&d<<(uint(e)%32))+uint32(_consts[60])))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(f)%32))&b)+uint32(_consts[61])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bL = e1 ^ e2 ^ e3 ^ e4
	ad = bL + bK
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(c)%32))&b)+uint32(_consts[59])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ad&d<<(uint(e)%32))+uint32(_consts[60])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(f)%32))&b)+uint32(_consts[61])))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bM = e5 ^ e6 ^ e7 ^ e8
	bN = bM ^ bB
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	bO = bM + bL ^ bC
	fa = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	bP = bO ^ fa
	ae = bN ^ e9 ^ bP
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fc = *(*int32)(unsafe.Add(a, uint32(ae&d<<(uint(e)%32))+uint32(_consts[60])))
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bQ = fb ^ fc ^ fd ^ fe
	af = bQ + bP
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fg = *(*int32)(unsafe.Add(a, uint32(af&d<<(uint(e)%32))+uint32(_consts[60])))
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bR = ff ^ fg ^ fh ^ fi
	ag = bR + bQ
	fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fk = *(*int32)(unsafe.Add(a, uint32(ag&d<<(uint(e)%32))+uint32(_consts[60])))
	fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bS = fj ^ fk ^ fl ^ fm
	j = bS ^ bH
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(j)
	fn = int32(uint32(j) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(fn)
	fo = int32(uint32(j) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(fo)
	ah = 24
	fp = int32(uint32(j) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(fp)
	k = bR + bS ^ bI
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(k)
	fq = int32(uint32(k) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(fq)
	fr = int32(uint32(k) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(fr)
	fs = int32(uint32(k) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(fs)
	bT = k ^ bX
	ai = bT ^ (j ^ bY)
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fu = *(*int32)(unsafe.Add(a, uint32(ai&d<<(uint(e)%32))+uint32(_consts[60])))
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bU = ft ^ fu ^ fv ^ fw
	aj = bU + bT
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fy = *(*int32)(unsafe.Add(a, uint32(aj&d<<(uint(e)%32))+uint32(_consts[60])))
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bV = fx ^ fy ^ fz ^ fA
	ak = bV + bU
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fC = *(*int32)(unsafe.Add(a, uint32(ak&d<<(uint(e)%32))+uint32(_consts[60])))
	fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bW = fB ^ fC ^ fD ^ fE
	al = bW ^ bN
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(al)
	fF = int32(uint32(al) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(fF)
	fG = int32(uint32(al) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(fG)
	fH = int32(uint32(al) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(fH)
	am = bV + bW ^ bO
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(am)
	fI = int32(uint32(am) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(fI)
	fJ = int32(uint32(am) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(fJ)
	fK = int32(uint32(am) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(fK)
	return
}
func Fn19826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bX, bY, an, i, l, h, ar, bZ, as, b0, ao, at, n, c, b, b1 int32
	var d, e, b2, f, b3, g, b4, au, o, b5, b6, b7, b8, av, p, b9 int32
	var ca, cb, cc, aw, ap, ax, cd, aq, ay, ce, az, q, cf, cg, ch, ci int32
	var aA, r, cj, ck, cl, cm, aB, s, cn, co, cp, cq, aC, aD, cr, aE int32
	var cs, aF, t, ct, cu, cv, cw, aG, u, cx, cy, cz, cA, aH, v, cB int32
	var cC, cD, cE, aI, aJ, cF, aK, cG, aL, w, cH, cI, cJ, cK, aM, x int32
	var cL, cM, cN, cO, aN, y, cP, cQ, cR, cS, aO, aP, cT, aQ, cU, aR int32
	var z, cV, cW, cX, cY, aS, A, cZ, c0, c1, c2, aT, B, c3, c4, c5 int32
	var c6, aU, aV, c7, aW, c8, aX, C, c9, da, db, dc, aY, D, dd, de int32
	var df, dg, aZ, E, dh, di, dj, dk, a0, a1, dl, a2, dm, a3, F, dn int32
	var do, dp, dq, a4, G, dr, ds, dt, du, a5, H, dv, dw, dx, dy, a6 int32
	var a7, dz, a8, dA, a9, I, dB, dC, dD, dE, ba, J, dF, dG, dH, dI int32
	var bb, K, dJ, dK, dL, dM, bc, bd, dN, be, dO, bf, L, dP, dQ, dR int32
	var dS, bg, N, dT, dU, dV, dW, bh, O, dX, dY, dZ, d0, bi, bj, d1 int32
	var bk, d2, bl, P, d3, d4, d5, d6, bm, Q, d7, d8, d9, ea, bn, R int32
	var eb, ec, ed, ee, bo, bp, ef, bq, eg, br, S, eh, ei, ej, ek, bs int32
	var T, el, em, en, eo, bt, U, ep, eq, er, es, bu, bv, et, bw, eu int32
	var bx, V, ev, ew, ex, ey, by, W, ez, eA, eB, eC, bz, X, eD, eE int32
	var eF, eG, bA, bB, eH, bC, eI, bD, Y, eJ, eK, eL, eM, bE, Z, eN int32
	var eO, eP, eQ, bF, aa, eR, eS, eT, eU, bG, bH, eV, bI, eW, bJ, ab int32
	var eX, eY, eZ, e0, bK, ac, e1, e2, e3, e4, bL, ad, e5, e6, e7, e8 int32
	var bM, bN, e9, bO, fa, bP, ae, fb, fc, fd, fe, bQ, af, ff, fg, fh int32
	var fi, bR, ag, fj, fk, fl, fm, bS, j, fn, fo, ah, fp, k, fq, fr int32
	var fs, bT, ai, ft, fu, fv, fw, bU, aj, fx, fy, fz, fA, bV, ak, fB int32
	var fC, fD, fE, bW, al, fF, fG, fH, am, fI, fJ, fK int32
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = 16
	l = -16711936
	h = 8
	ar = int32(uint32((an^base.I32_rotr(an, i))&l)>>(uint(h)%32)) ^ base.I32_rotr(an, h)
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	as = ar ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = int32(uint32((ao^base.I32_rotr(ao, i))&l)>>(uint(h)%32)) ^ base.I32_rotr(ao, h)
	n = as ^ b0 ^ at
	c = 6
	b = 1020
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(c)%32))&b)+uint32(_consts[59])))
	d = 255
	e = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(n&d<<(uint(e)%32))+uint32(_consts[60])))
	f = 14
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(f)%32))&b)+uint32(_consts[61])))
	g = 22
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(g)%32))&b)+uint32(_consts[62])))
	au = b1 ^ b2 ^ b3 ^ b4
	o = au + as
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[59])))
	b6 = *(*int32)(unsafe.Add(a, uint32(o&d<<(uint(e)%32))+uint32(_consts[60])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32))&b)+uint32(_consts[61])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(g)%32))&b)+uint32(_consts[62])))
	av = b5 ^ b6 ^ b7 ^ b8
	p = av + au
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ca = *(*int32)(unsafe.Add(a, uint32(p&d<<(uint(e)%32))+uint32(_consts[60])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aw = b9 ^ ca ^ cb ^ cc
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = aw ^ (int32(uint32((ap^base.I32_rotr(ap, i))&l)>>(uint(h)%32)) ^ base.I32_rotr(ap, h))
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = aw + av ^ (int32(uint32((aq^base.I32_rotr(aq, i))&l)>>(uint(h)%32)) ^ base.I32_rotr(aq, h))
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	az = ay ^ ce
	q = ax ^ cd ^ az
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cg = *(*int32)(unsafe.Add(a, uint32(q&d<<(uint(e)%32))+uint32(_consts[60])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aA = cf ^ cg ^ ch ^ ci
	r = aA + az
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ck = *(*int32)(unsafe.Add(a, uint32(r&d<<(uint(e)%32))+uint32(_consts[60])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aB = cj ^ ck ^ cl ^ cm
	s = aB + aA
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[59])))
	co = *(*int32)(unsafe.Add(a, uint32(s&d<<(uint(e)%32))+uint32(_consts[60])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aC = cn ^ co ^ cp ^ cq
	aD = aC ^ at
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	aE = aC + aB ^ ar
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	aF = aE ^ cs
	t = aD ^ cr ^ aF
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cu = *(*int32)(unsafe.Add(a, uint32(t&d<<(uint(e)%32))+uint32(_consts[60])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aG = ct ^ cu ^ cv ^ cw
	u = aG + aF
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cy = *(*int32)(unsafe.Add(a, uint32(u&d<<(uint(e)%32))+uint32(_consts[60])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aH = cx ^ cy ^ cz ^ cA
	v = aH + aG
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cC = *(*int32)(unsafe.Add(a, uint32(v&d<<(uint(e)%32))+uint32(_consts[60])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aI = cB ^ cC ^ cD ^ cE
	aJ = aI ^ ax
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aK = aI + aH ^ ay
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	aL = aK ^ cG
	w = aJ ^ cF ^ aL
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cI = *(*int32)(unsafe.Add(a, uint32(w&d<<(uint(e)%32))+uint32(_consts[60])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aM = cH ^ cI ^ cJ ^ cK
	x = aM + aL
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cM = *(*int32)(unsafe.Add(a, uint32(x&d<<(uint(e)%32))+uint32(_consts[60])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aN = cL ^ cM ^ cN ^ cO
	y = aN + aM
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cQ = *(*int32)(unsafe.Add(a, uint32(y&d<<(uint(e)%32))+uint32(_consts[60])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aO = cP ^ cQ ^ cR ^ cS
	aP = aO ^ aD
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	aQ = aO + aN ^ aE
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aR = aQ ^ cU
	z = aP ^ cT ^ aR
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(c)%32))&b)+uint32(_consts[59])))
	cW = *(*int32)(unsafe.Add(a, uint32(z&d<<(uint(e)%32))+uint32(_consts[60])))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[61])))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aS = cV ^ cW ^ cX ^ cY
	A = aS + aR
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(c)%32))&b)+uint32(_consts[59])))
	c0 = *(*int32)(unsafe.Add(a, uint32(A&d<<(uint(e)%32))+uint32(_consts[60])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[61])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aT = cZ ^ c0 ^ c1 ^ c2
	B = aT + aS
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(c)%32))&b)+uint32(_consts[59])))
	c4 = *(*int32)(unsafe.Add(a, uint32(B&d<<(uint(e)%32))+uint32(_consts[60])))
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[61])))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aU = c3 ^ c4 ^ c5 ^ c6
	aV = aU ^ aJ
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aW = aU + aT ^ aK
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	aX = aW ^ c8
	C = aV ^ c7 ^ aX
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(c)%32))&b)+uint32(_consts[59])))
	da = *(*int32)(unsafe.Add(a, uint32(C&d<<(uint(e)%32))+uint32(_consts[60])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aY = c9 ^ da ^ db ^ dc
	D = aY + aX
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(c)%32))&b)+uint32(_consts[59])))
	de = *(*int32)(unsafe.Add(a, uint32(D&d<<(uint(e)%32))+uint32(_consts[60])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(g)%32))&b)+uint32(_consts[62])))
	aZ = dd ^ de ^ df ^ dg
	E = aZ + aY
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(c)%32))&b)+uint32(_consts[59])))
	di = *(*int32)(unsafe.Add(a, uint32(E&d<<(uint(e)%32))+uint32(_consts[60])))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&b)+uint32(_consts[62])))
	a0 = dh ^ di ^ dj ^ dk
	a1 = a0 ^ aP
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	a2 = a0 + aZ ^ aQ
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	a3 = a2 ^ dm
	F = a1 ^ dl ^ a3
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(c)%32))&b)+uint32(_consts[59])))
	do = *(*int32)(unsafe.Add(a, uint32(F&d<<(uint(e)%32))+uint32(_consts[60])))
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&b)+uint32(_consts[62])))
	a4 = dn ^ do ^ dp ^ dq
	G = a4 + a3
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ds = *(*int32)(unsafe.Add(a, uint32(G&d<<(uint(e)%32))+uint32(_consts[60])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[61])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(g)%32))&b)+uint32(_consts[62])))
	a5 = dr ^ ds ^ dt ^ du
	H = a5 + a4
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dw = *(*int32)(unsafe.Add(a, uint32(H&d<<(uint(e)%32))+uint32(_consts[60])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&b)+uint32(_consts[62])))
	a6 = dv ^ dw ^ dx ^ dy
	a7 = a6 ^ aV
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	a8 = a6 + a5 ^ aW
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	a9 = a8 ^ dA
	I = a7 ^ dz ^ a9
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dC = *(*int32)(unsafe.Add(a, uint32(I&d<<(uint(e)%32))+uint32(_consts[60])))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&b)+uint32(_consts[62])))
	ba = dB ^ dC ^ dD ^ dE
	J = ba + a9
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dG = *(*int32)(unsafe.Add(a, uint32(J&d<<(uint(e)%32))+uint32(_consts[60])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bb = dF ^ dG ^ dH ^ dI
	K = bb + ba
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dK = *(*int32)(unsafe.Add(a, uint32(K&d<<(uint(e)%32))+uint32(_consts[60])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bc = dJ ^ dK ^ dL ^ dM
	bd = bc ^ a1
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	be = bc + bb ^ a2
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	bf = be ^ dO
	L = bd ^ dN ^ bf
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L&d<<(uint(e)%32))+uint32(_consts[60])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bg = dP ^ dQ ^ dR ^ dS
	N = bg + bf
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dU = *(*int32)(unsafe.Add(a, uint32(N&d<<(uint(e)%32))+uint32(_consts[60])))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[61])))
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bh = dT ^ dU ^ dV ^ dW
	O = bh + bg
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(c)%32))&b)+uint32(_consts[59])))
	dY = *(*int32)(unsafe.Add(a, uint32(O&d<<(uint(e)%32))+uint32(_consts[60])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[61])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bi = dX ^ dY ^ dZ ^ d0
	bj = bi ^ a7
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	bk = bi + bh ^ a8
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	bl = bk ^ d2
	P = bj ^ d1 ^ bl
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(c)%32))&b)+uint32(_consts[59])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P&d<<(uint(e)%32))+uint32(_consts[60])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[61])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bm = d3 ^ d4 ^ d5 ^ d6
	Q = bm + bl
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(c)%32))&b)+uint32(_consts[59])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q&d<<(uint(e)%32))+uint32(_consts[60])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bn = d7 ^ d8 ^ d9 ^ ea
	R = bn + bm
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ec = *(*int32)(unsafe.Add(a, uint32(R&d<<(uint(e)%32))+uint32(_consts[60])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bo = eb ^ ec ^ ed ^ ee
	bp = bo ^ bd
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	bq = bo + bn ^ be
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	br = bq ^ eg
	S = bp ^ ef ^ br
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ei = *(*int32)(unsafe.Add(a, uint32(S&d<<(uint(e)%32))+uint32(_consts[60])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bs = eh ^ ei ^ ej ^ ek
	T = bs + br
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(c)%32))&b)+uint32(_consts[59])))
	em = *(*int32)(unsafe.Add(a, uint32(T&d<<(uint(e)%32))+uint32(_consts[60])))
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bt = el ^ em ^ en ^ eo
	U = bt + bs
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eq = *(*int32)(unsafe.Add(a, uint32(U&d<<(uint(e)%32))+uint32(_consts[60])))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&b)+uint32(_consts[61])))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bu = ep ^ eq ^ er ^ es
	bv = bu ^ bj
	et = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	bw = bu + bt ^ bk
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bx = bw ^ eu
	V = bv ^ et ^ bx
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(c)%32))&b)+uint32(_consts[59])))
	ew = *(*int32)(unsafe.Add(a, uint32(V&d<<(uint(e)%32))+uint32(_consts[60])))
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&b)+uint32(_consts[61])))
	ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&b)+uint32(_consts[62])))
	by = ev ^ ew ^ ex ^ ey
	W = by + bx
	ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eA = *(*int32)(unsafe.Add(a, uint32(W&d<<(uint(e)%32))+uint32(_consts[60])))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bz = ez ^ eA ^ eB ^ eC
	X = bz + by
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eE = *(*int32)(unsafe.Add(a, uint32(X&d<<(uint(e)%32))+uint32(_consts[60])))
	eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bA = eD ^ eE ^ eF ^ eG
	bB = bA ^ bp
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bC = bA + bz ^ bq
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bD = bC ^ eI
	Y = bB ^ eH ^ bD
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eK = *(*int32)(unsafe.Add(a, uint32(Y&d<<(uint(e)%32))+uint32(_consts[60])))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bE = eJ ^ eK ^ eL ^ eM
	Z = bE + bD
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eO = *(*int32)(unsafe.Add(a, uint32(Z&d<<(uint(e)%32))+uint32(_consts[60])))
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bF = eN ^ eO ^ eP ^ eQ
	aa = bF + bE
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eS = *(*int32)(unsafe.Add(a, uint32(aa&d<<(uint(e)%32))+uint32(_consts[60])))
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(f)%32))&b)+uint32(_consts[61])))
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bG = eR ^ eS ^ eT ^ eU
	bH = bG ^ bv
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bI = bG + bF ^ bw
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bJ = bI ^ eW
	ab = bH ^ eV ^ bJ
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(c)%32))&b)+uint32(_consts[59])))
	eY = *(*int32)(unsafe.Add(a, uint32(ab&d<<(uint(e)%32))+uint32(_consts[60])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(f)%32))&b)+uint32(_consts[61])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bK = eX ^ eY ^ eZ ^ e0
	ac = bK + bJ
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(c)%32))&b)+uint32(_consts[59])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ac&d<<(uint(e)%32))+uint32(_consts[60])))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(f)%32))&b)+uint32(_consts[61])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bL = e1 ^ e2 ^ e3 ^ e4
	ad = bL + bK
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(c)%32))&b)+uint32(_consts[59])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ad&d<<(uint(e)%32))+uint32(_consts[60])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(f)%32))&b)+uint32(_consts[61])))
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bM = e5 ^ e6 ^ e7 ^ e8
	bN = bM ^ bB
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bO = bM + bL ^ bC
	fa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bP = bO ^ fa
	ae = bN ^ e9 ^ bP
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fc = *(*int32)(unsafe.Add(a, uint32(ae&d<<(uint(e)%32))+uint32(_consts[60])))
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bQ = fb ^ fc ^ fd ^ fe
	af = bQ + bP
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fg = *(*int32)(unsafe.Add(a, uint32(af&d<<(uint(e)%32))+uint32(_consts[60])))
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bR = ff ^ fg ^ fh ^ fi
	ag = bR + bQ
	fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fk = *(*int32)(unsafe.Add(a, uint32(ag&d<<(uint(e)%32))+uint32(_consts[60])))
	fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bS = fj ^ fk ^ fl ^ fm
	j = bS ^ bH
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(j)
	fn = int32(uint32(j) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(fn)
	fo = int32(uint32(j) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(fo)
	ah = 24
	fp = int32(uint32(j) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(fp)
	k = bR + bS ^ bI
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(k)
	fq = int32(uint32(k) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(fq)
	fr = int32(uint32(k) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(fr)
	fs = int32(uint32(k) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(fs)
	bT = k ^ bX
	ai = bT ^ (j ^ bY)
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fu = *(*int32)(unsafe.Add(a, uint32(ai&d<<(uint(e)%32))+uint32(_consts[60])))
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bU = ft ^ fu ^ fv ^ fw
	aj = bU + bT
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fy = *(*int32)(unsafe.Add(a, uint32(aj&d<<(uint(e)%32))+uint32(_consts[60])))
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bV = fx ^ fy ^ fz ^ fA
	ak = bV + bU
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(c)%32))&b)+uint32(_consts[59])))
	fC = *(*int32)(unsafe.Add(a, uint32(ak&d<<(uint(e)%32))+uint32(_consts[60])))
	fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(f)%32))&b)+uint32(_consts[61])))
	fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(g)%32))&b)+uint32(_consts[62])))
	bW = fB ^ fC ^ fD ^ fE
	al = bW ^ bN
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(al)
	fF = int32(uint32(al) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(fF)
	fG = int32(uint32(al) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(fG)
	fH = int32(uint32(al) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(fH)
	am = bV + bW ^ bO
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(am)
	fI = int32(uint32(am) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(fI)
	fJ = int32(uint32(am) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(fJ)
	fK = int32(uint32(am) >> (uint(ah) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(fK)
	return
}
func Fn20781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, fa, aG, T, t, fb, cC, fc, fd, fe, ff, cD, fg, ap, U, cE int32
	var fh, aH, fi, cF, ac, aq, ad, fj, cG, fk, fl, fm, ar, cH, cI, fn int32
	var fo, aI, aJ, cJ, cK, cL, cM, a9, cN, cO, cP, cQ, ba, bb, ae, fp int32
	var fq, cR, as, cS, fr, cT, L, cU, fs, V, ft, cV, af, fu, bc, cW int32
	var cX, F, cY, bd, be, bf, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, aK, db, dc, dd, de, bg, aL, bh, aM, bi, aN, df, dg, dh int32
	var di, ag, bj, dj, bk, dk, dl, dm, dn, do, bl, dp, dq, dr, aO, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ds, W, ah, i, G int32
	var fv, fw, at, au, fx, fy, c, av, aP, j, dt, fz, fA, aw, n, fB int32
	var du, k, fC, dv, dw, dx, dy, fD, dz, dA, fE, bO, dB, fF, u, v int32
	var fG, fH, z, X, A, fI, fJ, d, fK, dC, fL, fM, fN, fO, H, dD int32
	var dE, fP, fQ, fR, aQ, dF, dG, dH, bP, dI, dJ, dK, dL, bQ, fS, dM int32
	var dN, aR, dO, dP, dQ, bR, dR, dS, dT, dU, bS, fT, dV, bT, dW, dX int32
	var dY, dZ, d0, d1, d2, aS, aT, fU, d3, bU, d4, d5, d6, fV, d7, d8 int32
	var ax, Y, Z, fW, fX, bV, N, I, bW, o, d9, fY, ea, fZ, eb, bX int32
	var ec, ed, ee, ef, f0, f1, f2, eg, eh, f3, f4, f5, f6, f7, f8, bY int32
	var p, B, f9, ga, gb, ei, ej, ek, O, aU, ay, aV, bZ, b0, gc, el int32
	var em, en, ai, az, aW, eo, b1, b2, ep, eq, gd, er, aj, aA, aX, aY int32
	var es, aZ, et, eu, ge, e, f, g, h, ev, P, aB, ew, ak, J, al int32
	var am, b3, an, a0, b4, b5, b6, b7, b8, b9, ex, ca, cb, ey, cc, ez int32
	var cd, ce, cf, cg, ch, eA, eB, eC, eD, eE, ci, eF, eG, a1, Q, eH int32
	var eI, eJ, eK, eL, eM, gf, gg, cj, ck, cl, eN, eO, gh, b, cm, q int32
	var R, w, l, cn, gi, gj, gk, eP, gl, gm, gn, gp, gq, gr, gs, eQ int32
	var gt, r, a2, x, gu, gv, eR, gw, eS, eT, eU, eV, gx, gy, eW, gz int32
	var gA, gB, gC, gD, C, y, gE, gF, eX, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, D, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, s, ao, a3, g6, E, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, K int32
	var a4, aC, aa, ab, ho, eY, aD, aE, eZ, co, hp, aF, a5, hq, cp, e0 int64
	var hr, cq, cr, e1, a6, cs, e2, ct, e3, cu, cv, cw, e4, a7, cx, e5 int64
	var cy, e6, cz, cA, e7, a8, cB, e8, e9, hs, ht, hu, hv, hw, hx, hy int64
	_, _, _, _, _ = fU, g0, g2, hi, hk
	S = 0
	fa = m.G0
	aG = fa - 16
	m.G0 = aG
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if uint32(t) < 2 {
		L = 1
		goto m
	}
	if t == 2 {
		L = 5
		goto m
	}
	fb = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if fb != 0 {
		L = 1
		goto m
	}
	if uint32(t) < 4 {
		goto h
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if cC&16 != 0 {
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+83)))
	if fd&32 != 0 {
		goto h
	}
	fe = cC | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cD = ff + 8
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ap = fg
	U = S
	a4 = 1
	aC = 0
H:
	cE = cD + U*48
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+12)))
	if fh&34 != 0 {
		goto I
	}
	if ap != 0 {
		ac = ap
		goto r
	}
	as = 0
	aF = aC
i:
	cS = U + 1
	if cS != t {
		ap = as
		U = cS
		a4 = a4 << 1
		aC = aF
		goto H
	}
h:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if fr&32 != 0 {
		goto J
	}
	cT = 12
K:
	L = cT
m:
	if l1 == 0 {
		V = S
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cU == 0 {
		V = S
		goto s
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cU)))
	V = fs
s:
	ft = *(*int32)(unsafe.Add(a, uint32(T)))
	cV = t << 2
	af = Fn19943(m, ft, base.I64_extend_i32_s((V+L*(cV+32))<<1))
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto b
	}
	if af == 0 {
		K = aG
		goto d
	}
	bc = 1
	cW = V << (uint(bc) % 32)
	cX = L << 5
	F = af + cX
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(F))) = a5
	cY = L<<(uint(bc)%32) | bc
	bd = af + 24
	be = cX + F
L:
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = cV + be
	cZ = 1
	c0 = cY - cZ
	if uint32(cZ) < uint32(c0) {
		cY = c0
		bd = bd + 32
		be = bf
		goto L
	}
	if V == 0 {
		goto M
	}
	if cW != 0 {
		goto N
	}
O:
	if t != 0 {
		goto P
	}
	c4 = V
Q:
	*(*uint8)(unsafe.Add(a, uint32(F)+22)) = uint8(c4)
	c5 = 48
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(T)+16)))
	if c5 <= c6 {
		goto R
	}
	c7 = c6
S:
	c8 = bf
	c9 = c7
T:
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(c9)
	if t == 0 {
		goto U
	}
	da = 10
	aK = 1
	db = L - aK
	dc = t - aK
	dd = l0
	de = l1
	bg = af
	aL = af
	bh = t
	aM = aG
	bi = F
	aN = T
	df = L
	dg = V
	dh = S
	di = c8
	ag = S
	bj = dc
	dj = S
	bk = aK
	dk = S
	dl = l1 - da
	dm = db & -2
	dn = db & aK
	do = base.B2i32(da < l1)
	bl = dc
V:
	if bk <= 0 {
		goto W
	}
	dr = 0
	aO = dd
	bm = de
	bn = bi
	bo = aL
	bp = bh
	bq = bg
	br = aM
	bs = bi
	bt = aN
	bu = dr
	bv = df
	bw = dg
	bx = dh
	by = di
	bz = ag
	bA = bj
	bB = ag << 2
	bC = dj
	bD = bk
	bE = base.B2i32(ag == bl)
	bF = dk
	bG = dr
	bH = dl
	bI = dm
	bJ = dn
	bK = do
	bL = bl
	bM = bg + 84
	bN = ag & 65535
X:
	ds = *(*int32)(unsafe.Add(a, uint32(aO)+60))
	if ds != 0 {
		goto Y
	}
	P = aO
	aB = bm
	ew = bn
	ak = bo
	J = bp
	al = bq
	am = br
	b3 = bs
	an = bt
	a0 = bu
	b4 = bv
	b5 = bw
	b6 = bx
	b7 = by
	b8 = bz
	b9 = bA
	ex = bB
	ca = bC
	cb = bD
	ey = bE
	cc = bF
	ez = bG
	cd = bH
	ce = bI
	cf = bJ
	cg = bK
	ch = bL
	eA = bM
	eB = bN
Z:
	eC = ez + 1
	if eC != cb {
		aO = P
		bm = aB
		bn = ew + 32
		bo = ak
		bp = J
		bq = al
		br = am
		bs = b3
		bt = an
		bu = a0
		bv = b4
		bw = b5
		bx = b6
		by = b7
		bz = b8
		bA = b9
		bB = ex
		bC = ca
		bD = cb
		bE = ey
		bF = cc
		bG = eC
		bH = cd
		bI = ce
		bJ = cf
		bK = cg
		bL = ch
		bM = eA
		bN = eB
		goto X
	}
	eD = 1
	eE = b8 + eD
	if eE != J {
		dd = P
		de = aB
		bg = b3
		aL = ak
		bh = J
		aM = am
		bi = al
		aN = an
		df = b4
		dg = b5
		dh = b6
		di = b7
		ag = eE
		bj = b9 - eD
		dj = ca
		bk = a0
		dk = cc
		dl = cd
		dm = ce
		dn = cf
		do = cg
		bl = ch
		goto V
	}
	if a0 == 0 {
		s = ak
		ao = am
		a3 = an
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(al)+24))
	eG = 0
	if J != 1 {
		goto aa
	}
	ck = eG
ab:
	cl = P + 760 + ck*96
	eN = *(*int32)(unsafe.Add(a, uint32(eF+ck<<2)))
	*(*int32)(unsafe.Add(a, uint32(cl)+84)) = eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+16)))
	*(*uint8)(unsafe.Add(a, uint32(cl)+64)) = uint8(eO)
	gh = *(*int32)(unsafe.Add(a, uint32(ci+eO*48)+24))
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = gh
	b = P
	cm = aB
	q = ak
	R = J
	w = al
	l = am
	cn = an
t:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if gi&384 != 256 {
		goto j
	}
	if cm == 0 {
		goto j
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if gj != 0 {
		goto j
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eP = R - 1
	gl = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gm = *(*int32)(unsafe.Add(a, uint32(gl+eP<<2)))
	gn = Fn20803(m, b, gk, w, 128, eP&65535, gm, l+8)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if gn != gr {
		goto j
	}
	gs = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(gs)
j:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	gt = eQ & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gt)
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto f
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(w)+22)))
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(a2)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if x&128 != 0 {
		goto ac
	}
	hw = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hw
	if a2 <= 0 {
		goto ad
	}
	if a2 != 1 {
		C = x
		y = r
		goto c
	}
	if x&3 == 0 {
		C = x
		y = r
		goto c
	}
	if R == 0 {
		C = x
		y = r
		goto c
	}
	gD = eQ | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gD)
	C = x
	y = r
c:
	if C&512 == 0 {
		goto f
	}
	if R == 0 {
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(y)))
	gF = int32(*(*int8)(unsafe.Add(a, uint32(b)+45)))
	if gE != gF {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	eX = R - 1
	gG = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+eX<<2)))
	gI = Fn20803(m, b, y, w, 0, eX, gH, l+8)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if gI != gL {
		goto f
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hy
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	gN = gM | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gN)
f:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(gO)
	D = *(*int32)(unsafe.Add(a, uint32(cn)))
	if D == 0 {
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(D)+356))
	if uint32(gP) <= uint32(q) {
		goto v
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+348))
	if uint32(gQ) <= uint32(q) {
		goto ae
	}
	gS = *(*int32)(unsafe.Add(a, uint32(D)+352))
	if uint32(q) < uint32(gS) {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(D)+336))
	*(*int32)(unsafe.Add(a, uint32(q))) = gT
	*(*int32)(unsafe.Add(a, uint32(D)+336)) = q
	K = l
d:
	m.G0 = K + 16
	return
r:
	aq = ac
	ad = 0
	aa = 0
	ab = aC
af:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	cG = cD + fj*48
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+12)))
	if fk&34 == 0 {
		goto ag
	}
	cI = ad
	eZ = aa
	co = ab
ah:
	if cI < 3 {
		as = ac
		aF = co
		goto i
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	fo = fn | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(fo)
	aI = ac
	aJ = 32768
ai:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if uint32(U) <= uint32(cJ) {
		goto aj
	}
	a9 = aJ
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	if cN != 0 {
		aI = cN
		aJ = a9
		goto ai
	}
	cO = a9
al:
	cP = 32767
	cQ = base.I32_extend16_s(cO) + 1
	if cP <= cQ {
		goto am
	}
	ba = cQ
an:
	if ba <= -32768 {
		goto ao
	}
	bb = ba
ap:
	ae = ac
aq:
	hp = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if hp&eZ == 0 {
		goto o
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+44)))
	if fp != 0 {
		goto o
	}
	fq = int32(*(*int16)(unsafe.Add(a, uint32(ae)+20)))
	if base.I32_extend16_s(bb) <= fq {
		goto o
	}
	*(*uint16)(unsafe.Add(a, uint32(ae)+20)) = uint16(bb)
o:
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if cR != 0 {
		ae = cR
		goto aq
	}
	as = ac
	aF = co
	goto i
I:
	if uint32(t) < uint32(U+3) {
		goto h
	}
	if ap == 0 {
		goto ar
	}
	aH = ap
as:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	if uint32(U&255) < uint32(fi) {
		ac = aH
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	if cF != 0 {
		aH = cF
		goto as
	}
	as = 0
	aF = aC
	goto i
ar:
	as = 0
	aF = aC
	goto i
ag:
	ho = *(*int64)(unsafe.Add(a, uint32(aq)))
	if ho&a4 == 0 {
		ar = ad
		aD = aa
		aE = ab
		goto p
	}
	eY = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if eY&(aa|ab) != 0 {
		ar = ad
		aD = aa
		aE = ab
		goto p
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if fl == fm {
		goto at
	}
	ar = ad + 1
	aD = eY | aa
	aE = ab
p:
	cH = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if cH != 0 {
		aq = cH
		ad = ar
		aa = aD
		ab = aE
		goto af
	}
	cI = ar
	eZ = aD
	co = aE
	goto ah
at:
	ar = ad
	aD = aa
	aE = a4 | ab
	goto p
aj:
	if uint32(U) < uint32(cJ) {
		cO = aJ
		goto al
	}
	cK = int32(*(*int16)(unsafe.Add(a, uint32(aI)+20)))
	cL = base.I32_extend16_s(aJ)
	if cL < cK {
		goto au
	}
	cM = cL
av:
	a9 = cM
	goto ak
au:
	cM = cK
	goto av
am:
	ba = cP
	goto an
ao:
	bb = -32768
	goto ap
J:
	cT = 18
	goto K
b:
	return
M:
	c1 = 48
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(T)+16)))
	if c1 <= c2 {
		goto aw
	}
	c3 = c2
ax:
	c8 = 0
	c9 = c3
	goto T
aw:
	c3 = c1
	goto ax
N:
	base.MemoryFill(m, bf, int32(0), cW)
	goto O
P:
	c4 = -1
	goto Q
R:
	c7 = c5
	goto S
n:
	Fn19984(m, a3, 8645425, 0)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(a3)))
	if E == 0 {
		goto w
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(E)+356))
	if uint32(g7) <= uint32(s) {
		goto x
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(E)+348))
	if uint32(g8) <= uint32(s) {
		goto ay
	}
	ha = *(*int32)(unsafe.Add(a, uint32(E)+352))
	if uint32(s) < uint32(ha) {
		goto x
	}
	hb = *(*int32)(unsafe.Add(a, uint32(E)+336))
	*(*int32)(unsafe.Add(a, uint32(s))) = hb
	*(*int32)(unsafe.Add(a, uint32(E)+336)) = s
	K = ao
	goto d
U:
	b = l0
	cm = l1
	q = af
	R = t
	w = F
	l = aG
	cn = T
	goto t
W:
	if ag+1 == bh {
		s = aL
		ao = aM
		a3 = aN
		goto n
	}
	dp = bj
az:
	dq = dp - 1
	if dq != 0 {
		dp = dq
		goto az
	}
	s = aL
	ao = aM
	a3 = aN
	goto n
Y:
	W = aO
	ah = bm
	i = ds
	G = bn
	fv = bo
	fw = bp
	at = bq
	au = br
	fx = bs
	fy = bt
	c = bu
	av = bv
	aP = bw
	j = bx
	dt = by
	fz = bz
	fA = bA
	aw = bB
	n = bC
	fB = bD
	du = bE
	k = bF
	fC = bG
	dv = bH
	dw = bI
	dx = bJ
	dy = bK
	fD = bL
	dz = bM
	dA = bN
aA:
	hq = *(*int64)(unsafe.Add(a, uint32(i)))
	cp = *(*int64)(unsafe.Add(a, uint32(G)))
	if hq&(cp^-1) != 0 {
		e = c
		f = j
		g = n
		h = k
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if e0&cp != 0 {
		e = c
		f = j
		g = n
		h = k
		goto a
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+41)))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(G)+16)))
	if bO < 3 {
		goto aB
	}
	dB = 0
aC:
	if dB != 0 {
		e = c
		f = j
		g = n
		h = k
		goto a
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+20)))
	u = base.I32_extend16_s(bO + fF)
	v = int32(*(*int16)(unsafe.Add(a, uint32(i)+18)))
	if v == 0 {
		z = u
		goto e
	}
	if u <= v {
		goto aD
	}
	if v+49 < u {
		z = u
		goto e
	}
	if v+31 < u {
		goto aE
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(u-v)+uint32(_consts[63]))))
	z = u + fH
e:
	X = base.I32_extend16_s(z)
	A = int32(*(*int16)(unsafe.Add(a, uint32(G)+20)))
	if A <= X {
		goto aF
	}
	if X+49 < A {
		d = A
		goto g
	}
	if X+31 < A {
		goto aG
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(A-X)+uint32(_consts[63]))))
	d = A + fJ
g:
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+22)))
	dC = int32(*(*int8)(unsafe.Add(a, uint32(G)+22)))
	if dC < 0 {
		goto aH
	}
	hr = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = hr
	H = dC
aI:
	if H < 0 {
		goto y
	}
	if aP <= H {
		goto y
	}
	dD = dt + H<<1
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	if dE != 0 {
		ax = dE
		goto aJ
	}
	fP = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	aQ = base.I32_div_s(fR+59, int32(30))
	cq = base.I64_extend_i32_s(aQ)
	if 8 <= uint32(aQ) {
		goto aK
	}
	if uint32(aQ) < 2 {
		dM = 0
		goto aL
	}
	dK = 40
	ct = cq
aM:
	e3 = ct << 1
	dL = dK - 10
	if uint64(ct) < 4 {
		dK = dL
		ct = e3
		goto aM
	}
	bQ = dL
	cu = e3
z:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cu)&7<<1)+uint32(_consts[64]))))
	dM = bQ + fS - 10
aL:
	dN = dM + ah
	if H != 0 {
		goto aN
	}
	bT = dN
aO:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(W)+40)))
	if dW&16384 != 0 {
		goto aP
	}
	if int32(uint32(dW&256)>>8) != 0 {
		goto aQ
	}
	d0 = ah
aR:
	if dy != 0 {
		goto aS
	}
	d1 = ah
aT:
	d2 = bT
	aS = d1
aU:
	if base.I32_extend16_s(aS) < 11 {
		d7 = 0
		goto aV
	}
	cA = base.I64_extend_i32_u(aS) & 65535
	aT = aS & 65535
	if 255 < uint32(aT) {
		goto aW
	}
	bU = 40
	a8 = cA
aX:
	if 16 <= uint64(a8) {
		goto aY
	}
	d6 = bU
	e9 = a8
aZ:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(e9)&7<<1)+uint32(_consts[64]))))
	d7 = d6 + fV - 43
aV:
	d8 = d7 + d2
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(d8)
	ax = d8
aJ:
	Y = base.I32_extend16_s(d)
	Z = base.I32_extend16_s(ax)
	if Z <= Y {
		goto a0
	}
	if Y+49 < Z {
		bV = ax
		goto A
	}
	if Y+31 < Z {
		goto a1
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(Z-Y)+uint32(_consts[63]))))
	bV = ax + fX
A:
	N = d
	I = bV + 3
k:
	bW = base.I32_extend16_s(bO + fK)
	if 0 < c {
		goto a2
	}
a3:
	fZ = base.B2i32(c < av)
	if c < av {
		bX = c
		goto B
	}
	if base.I32_extend16_s(j) < base.I32_extend16_s(I) {
		e = c
		f = j
		g = n
		h = k
		goto a
	}
	eb = 65535
	if I&eb != j&eb {
		bX = k
		goto B
	}
	if base.I32_extend16_s(n) <= base.I32_extend16_s(N) {
		e = c
		f = j
		g = n
		h = k
		goto a
	}
	bX = k
B:
	p = at + bX<<5
	B = fZ + c
l:
	ht = *(*int64)(unsafe.Add(a, uint32(i)+8))
	hu = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(p))) = ht | hu
	*(*uint8)(unsafe.Add(a, uint32(p)+22)) = uint8(H)
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(p)+18)) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(bW)
	hv = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = hv
	if aw != 0 {
		goto a4
	}
a5:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(gb+aw))) = i
	if B < av {
		e = B
		f = j
		g = n
		h = k
		goto a
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(at)+16)))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(at)+18)))
	if uint32(av) < 2 {
		goto a6
	}
	ek = 0
	O = dz
	aU = ek
	ay = ej
	aV = ei
	bZ = ek
a7:
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(O-34))))
	if base.I32_extend16_s(ay) < b0 {
		goto a8
	}
	el = 65535
	if b0&el != ay&el {
		ai = ay
		az = aV
		aW = bZ
		goto C
	}
	em = int32(*(*int16)(unsafe.Add(a, uint32(O-32))))
	if em <= base.I32_extend16_s(aV) {
		ai = ay
		az = aV
		aW = bZ
		goto C
	}
	en = em
a9:
	ai = b0
	az = en
	aW = aU + 1
C:
	eo = 2
	b1 = aU + eo
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(O-eo))))
	if b2 <= base.I32_extend16_s(ai) {
		goto ba
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	er = gd
bb:
	aj = b2
	aA = er
	aX = b1
D:
	aY = O - -64
	if b1 != dw {
		O = aY
		aU = b1
		ay = aj
		aV = aA
		bZ = aX
		goto a7
	}
	if dx == 0 {
		goto q
	}
	es = aU + 3
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(aY-34))))
	if aZ <= base.I32_extend16_s(aj) {
		goto bc
	}
	ge = int32(*(*int16)(unsafe.Add(a, uint32(aY-32))))
	e = B
	f = aZ
	g = ge
	h = es
a:
	ev = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if ev != 0 {
		i = ev
		c = e
		j = f
		n = g
		k = h
		goto aA
	}
	P = W
	aB = ah
	ew = G
	ak = fv
	J = fw
	al = at
	am = au
	b3 = fx
	an = fy
	a0 = e
	b4 = av
	b5 = aP
	b6 = f
	b7 = dt
	b8 = fz
	b9 = fA
	ex = aw
	ca = g
	cb = fB
	ey = du
	cc = h
	ez = fC
	cd = dv
	ce = dw
	cf = dx
	cg = dy
	ch = fD
	eA = dz
	eB = dA
	goto Z
aB:
	dB = fE & 64
	goto aC
aD:
	if u+49 < v {
		goto bd
	}
	if u+31 < v {
		goto be
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(v-u)+uint32(_consts[63]))))
	z = v + fG
	goto e
bd:
	z = v
	goto e
be:
	z = v + 1
	goto e
aE:
	z = u + 1
	goto e
aF:
	if A+49 < X {
		goto bf
	}
	if A+31 < X {
		goto bg
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(X-A)+uint32(_consts[63]))))
	d = z + fI
	goto g
bf:
	d = z
	goto g
bg:
	d = z + 1
	goto g
aG:
	d = A + 1
	goto g
aH:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(W)+40)))
	fN = Fn20803(m, W, fL, G, fM, dA, i, au+8)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto b
	}
	H = fN
	goto aI
aW:
	fU = base.B2i32(4095 < uint32(aT))
	if 4095 < uint32(aT) {
		goto bh
	}
	e7 = int64(uint64(cA) >> 4)
bi:
	if 4095 < uint32(aT) {
		goto bj
	}
	d3 = 80
bk:
	bU = d3
	a8 = e7
	goto aX
y:
	N = d - 2
	I = d
	goto k
aK:
	dF = 40
	if 256 <= uint32(aQ) {
		goto bl
	}
	bP = dF
	a6 = cq
bm:
	if uint64(a6) < 16 {
		bQ = bP
		cu = a6
		goto z
	}
	dI = bP
	cs = a6
bn:
	e2 = int64(uint64(cs) >> 1)
	dJ = dI + 10
	if 31 < uint64(cs) {
		dI = dJ
		cs = e2
		goto bn
	}
	bQ = dJ
	cu = e2
	goto z
bl:
	dG = dF
	cr = cq
bo:
	e1 = int64(uint64(cr) >> 4)
	dH = dG + 40
	if 4095 < uint64(cr) {
		dG = dH
		cr = e1
		goto bo
	}
	bP = dH
	a6 = e1
	goto bm
aN:
	aR = base.I32_div_s((aP-H)*100, aP)
	cv = base.I64_extend_i32_s(aR)
	if 8 <= uint32(aR) {
		goto bp
	}
	if uint32(aR) < 2 {
		dV = 65470
		goto bq
	}
	dT = 40
	cy = cv
br:
	e6 = cy << 1
	dU = dT - 10
	if uint64(cy) < 4 {
		dT = dU
		cy = e6
		goto br
	}
	bS = dU
	cz = e6
E:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cz)&7<<1)+uint32(_consts[64]))))
	dV = bS + fT - 76
bq:
	bT = dV + dN
	goto aO
bp:
	dO = 40
	if 256 <= uint32(aR) {
		goto bs
	}
	bR = dO
	a7 = cv
bt:
	if uint64(a7) < 16 {
		bS = bR
		cz = a7
		goto E
	}
	dR = bR
	cx = a7
bu:
	e5 = int64(uint64(cx) >> 1)
	dS = dR + 10
	if 31 < uint64(cx) {
		dR = dS
		cx = e5
		goto bu
	}
	bS = dS
	cz = e5
	goto E
bs:
	dP = dO
	cw = cv
bv:
	e4 = int64(uint64(cw) >> 4)
	dQ = dP + 40
	if 4095 < uint64(cw) {
		dP = dQ
		cw = e4
		goto bv
	}
	bR = dQ
	a7 = e4
	goto bt
aP:
	if H != 0 {
		goto bw
	}
	dX = 10
bx:
	dY = int32(*(*int16)(unsafe.Add(a, uint32(W)+42)))
	if dY < ah {
		goto by
	}
	dZ = ah
bz:
	d2 = bT + dX
	aS = dZ
	goto aU
bw:
	dX = 16
	goto bx
by:
	dZ = dY
	goto bz
aQ:
	d0 = dv
	goto aR
aS:
	d1 = d0
	goto aT
bh:
	e7 = int64(uint64(cA) >> 8)
	goto bi
bj:
	d3 = 120
	goto bk
aY:
	d4 = bU
	cB = a8
bA:
	d5 = d4 + 10
	e8 = int64(uint64(cB) >> 1)
	if 31 < uint64(cB) {
		d4 = d5
		cB = e8
		goto bA
	}
	d6 = d5
	e9 = e8
	goto aZ
a0:
	if Z+49 < Y {
		bV = d
		goto A
	}
	if !(Z+31 < Y) {
		fW = int32(*(*uint8)(unsafe.Add(a, uint32(Y-Z)+uint32(_consts[63]))))
		N = d
		I = d + fW + 3
		goto k
	}
	N = d
	I = d + 4
	goto k
a1:
	N = d
	I = ax + 4
	goto k
F:
	ec = int32(*(*int16)(unsafe.Add(a, uint32(o+18))))
	if ec < base.I32_extend16_s(I) {
		e = c
		f = j
		g = n
		h = k
		goto a
	}
	ed = 65535
	if ec&ed != I&ed {
		p = o
		B = c
		goto l
	}
	ee = int32(*(*int16)(unsafe.Add(a, uint32(o+16))))
	if ee < bW {
		e = c
		f = j
		g = n
		h = k
		goto a
	}
	if ee != bW {
		p = o
		B = c
		goto l
	}
	ef = o + 20
	f0 = int32(*(*int16)(unsafe.Add(a, uint32(ef))))
	if f0 < base.I32_extend16_s(N) {
		e = c
		f = j
		g = n
		h = k
		goto a
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(ef))))
	if f1 != N&65535 {
		p = o
		B = c
		goto l
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	eg = *(*int32)(unsafe.Add(a, uint32(f2+aw)))
	eh = 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+41)))
	if f3&2 == 0 {
		bY = eh
		goto G
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+41)))
	if f4&2 == 0 {
		bY = eh
		goto G
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	f6 = int32(*(*int16)(unsafe.Add(a, uint32(f5)+48)))
	f7 = *(*int32)(unsafe.Add(a, uint32(eg)+32))
	f8 = int32(*(*int16)(unsafe.Add(a, uint32(f7)+48)))
	bY = base.B2i32(f8 <= f6)
G:
	if bY != 0 {
		e = c
		f = j
		g = n
		h = k
		goto a
	}
	p = o
	B = c
	goto l
a2:
	o = at
	d9 = c
bB:
	hs = *(*int64)(unsafe.Add(a, uint32(o)))
	if cp|e0 == hs {
		goto bC
	}
bD:
	ea = d9 - 1
	if ea != 0 {
		o = o + 32
		d9 = ea
		goto bB
	}
	goto a3
bC:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(o+22))))
	if 0 <= base.I32_extend8_s(fY^H) {
		goto F
	}
	if du != 0 {
		goto F
	}
	goto bD
a4:
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	ga = *(*int32)(unsafe.Add(a, uint32(G)+24))
	base.MemoryCopy(m, f9, ga, aw)
	goto a5
a6:
	e = B
	f = ej
	g = ei
	h = 0
	goto a
a8:
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(O-32))))
	en = gc
	goto a9
ba:
	ep = 65535
	if b2&ep != ai&ep {
		aj = ai
		aA = az
		aX = aW
		goto D
	}
	eq = int32(*(*int16)(unsafe.Add(a, uint32(O))))
	if eq <= base.I32_extend16_s(az) {
		aj = ai
		aA = az
		aX = aW
		goto D
	}
	er = eq
	goto bb
q:
	e = B
	f = aj
	g = aA
	h = aX
	goto a
bc:
	et = 65535
	if aZ&et != aj&et {
		goto q
	}
	eu = int32(*(*int16)(unsafe.Add(a, uint32(aY-32))))
	if eu <= base.I32_extend16_s(aA) {
		goto q
	}
	e = B
	f = aZ
	g = eu
	h = es
	goto a
aa:
	a1 = eF
	Q = P
	eH = eG
bE:
	eI = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Q+844))) = eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+16)))
	*(*uint8)(unsafe.Add(a, uint32(Q+824))) = uint8(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	*(*int32)(unsafe.Add(a, uint32(Q+940))) = eK
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+16)))
	*(*uint8)(unsafe.Add(a, uint32(Q+920))) = uint8(eL)
	eM = 48
	gf = *(*int32)(unsafe.Add(a, uint32(ci+eJ*eM)+24))
	*(*int32)(unsafe.Add(a, uint32(Q+764))) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(ci+eL*eM)+24))
	*(*int32)(unsafe.Add(a, uint32(Q+860))) = gg
	cj = eH + 2
	if J&254 != cj {
		a1 = a1 + 8
		Q = Q + 192
		eH = cj
		goto bE
	}
	if J&1 == 0 {
		b = P
		cm = aB
		q = ak
		R = J
		w = al
		l = am
		cn = an
		goto t
	}
	ck = cj
	goto ab
ac:
	gu = *(*int32)(unsafe.Add(a, uint32(r)))
	if gu != a2 {
		C = x
		y = r
		goto c
	}
	gv = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(gv)
	C = x
	y = r
	goto c
ad:
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(eR)
	if R == eR {
		C = x
		y = r
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eS = R - 1
	eT = *(*int32)(unsafe.Add(a, uint32(gw+eS<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+40))
	if eU&4096 != 0 {
		C = x
		y = r
		goto c
	}
	eV = 260
	if eU&eV == eV {
		C = x
		y = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	gx = Fn20803(m, b, r, w, 2048, eS, eT, l+8)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(eW)))
	if gx == gz {
		goto bF
	}
bG:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	C = gC
	y = eW
	goto c
bF:
	hx = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	gB = gA | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gB)
	goto bG
u:
	gW = *(*int32)(unsafe.Add(a, _consts[65]))
	if gW != 0 {
		goto bH
	}
bI:
	g4 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[g4].(func(*base.Module, int32))(m, q)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto b
	}
	K = l
	goto d
v:
	gU = *(*int32)(unsafe.Add(a, uint32(D)+528))
	if gU == 0 {
		goto u
	}
	Fn19923(m, D, q)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto b
	}
	K = l
	goto d
ae:
	gR = *(*int32)(unsafe.Add(a, uint32(D)+344))
	*(*int32)(unsafe.Add(a, uint32(q))) = gR
	*(*int32)(unsafe.Add(a, uint32(D)+344)) = q
	K = l
	goto d
bH:
	gX = *(*int32)(unsafe.Add(a, _consts[67]))
	gY = m.T0[gX].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto b
	}
	g0 = 25704416
	g1 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = g1 - gY
	g2 = 25704452
	g3 = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = g3 - 1
	goto bI
w:
	he = *(*int32)(unsafe.Add(a, _consts[65]))
	if he != 0 {
		goto bJ
	}
bK:
	hm = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[hm].(func(*base.Module, int32))(m, s)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto b
	}
	K = ao
	goto d
x:
	hc = *(*int32)(unsafe.Add(a, uint32(E)+528))
	if hc == 0 {
		goto w
	}
	Fn19923(m, E, s)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto b
	}
	K = ao
	goto d
ay:
	g9 = *(*int32)(unsafe.Add(a, uint32(E)+344))
	*(*int32)(unsafe.Add(a, uint32(s))) = g9
	*(*int32)(unsafe.Add(a, uint32(E)+344)) = s
	K = ao
	goto d
bJ:
	hf = *(*int32)(unsafe.Add(a, _consts[67]))
	hg = m.T0[hf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
	hi = 25704416
	hj = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = hj - hg
	hk = 25704452
	hl = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = hl - 1
	goto bK
}
func Fn20826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eP, h, eQ, bh, eR, eS, cC, ag, cD, cE, eT, bI, bJ, eU, cF int32
	var cG, bK, cH, cI, cJ, aP, eV, eW, cK, cL, eX, aY, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, bL, e9, fa, bM, cM, fb, aF, fc, cN int32
	var bN, cO, cP, cQ, fd, aZ, cR, a0, cS, cT, j, i, c, n, b, g int32
	var f, s, e, t, u, A, q, o, p, r, E, v, B, w, x, y int32
	var F, G, H, I, J, K, aE, fe, ff, bO, fg, fh, fi, aQ, fj, cU int32
	var cV, cW, fk, fl, fm, fn, cX, fo, fp, fq, fr, fs, ft, bi, cY, cZ int32
	var bP, a1, fu, bQ, bR, c0, c1, c2, c3, bj, c4, bS, bk, bT, fv, fw int32
	var fx, c5, bl, a2, bU, fy, fz, fA, c6, a3, a4, bV, c7, bW, bm, bX int32
	var fB, fC, fD, c8, bn, bo, bp, c9, a5, da, db, dc, bY, dd, de, df int32
	var dg, bZ, fE, aw, fF, fG, fH, dh, di, dj, b0, dk, dl, dm, fI, dn int32
	var do, fJ, fK, fL, dp, dq, dr, bq, b1, fM, ds, dt, fN, fO, br, du int32
	var a6, dv, fP, dw, fQ, dx, dy, fR, bs, dz, fS, dA, dB, fT, dC, fU int32
	var fV, b2, fW, dD, bt, fX, ah, dE, dF, fY, fZ, aG, b3, f0, f1, dG int32
	var f2, f3, f4, f5, b4, f6, dH, f7, f8, f9, b5, k, ga, bu, gb, dI int32
	var b6, dJ, b7, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, dK, gt, b8, gu, gv, a7, l, gw, bv, gx, dL, b9, dM int32
	var ca, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, dN, gO, cb, gP, gQ, aR, dO, dP, dQ, dR, dS, dT, cc, dU, gR int32
	var gS, gT, cd, dV, gU, gV, dW, bw, gW, a8, gX, dX, gY, ce, dY, gZ int32
	var dZ, g0, g1, g2, cf, cg, ch, d0, d1, g3, g4, d2, ax, ci, d3, bx int32
	var g5, g6, g7, g8, g9, d4, d5, d6, ha, hb, d7, cj, hc, hd, he, L int32
	var N, C, af, aH, d8, hf, d9, hg, ea, eb, hh, hi, hj, hk, hl, ec int32
	var hm, hn, ck, ed, ee, by, bz, bA, aI, ay, aJ, ef, ho, eg, aK, hp int32
	var hq, eh, bB, ei, ej, ek, el, cl, em, cm, cn, co, cp, bC, aL, en int32
	var eo, ep, eq, hr, er, hs, ht, hu, hv, a9, aM, hw, hx, az, aN, aC int32
	var hy, hz, aO, cq, hA, hB, hC, hD, hE, hF, hG, hH, es, et, cr, hI int32
	var hJ, hK, bD, hL, hM, eu, hN, hO, ev, hP, hQ, hR, hS, hT, hU, hV int32
	var O, P, Q, R, S, T, U, D, ai, aj, ak, al, am, V, W, X int32
	var an, Y, Z, aa, ab, ac, ao, ap, aq, ar, as, at, ew, hW, ba, aS int32
	var aD, bb, au, d, av, ad, aT, aU, aV, aW, aX, bc, bd, be, cs, hX int32
	var hY, hZ, h0, h1, h2, ex, h3, h4, bf, h5, h6, h7, ey, h8, h9, ez int32
	var ia, ib, eA, ic, id, eB, ie, ig, ih, aA, aB int32
	var eC, ct, eD, bE, cu, eE, eF, z, eG, ii, ij, eH, ik, cv, cw, eI int64
	var bF, cx, eJ, cy, eK, cz, eL, cA, eM, bG, cB, eN, eO, ae, bg int64
	_, _, _ = fc, hU, ig
	bH = 0
	eP = m.G0
	h = eP - 96
	m.G0 = h
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(bh)+40))
	if eR != 0 {
		goto S
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bh)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(cD)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = eT
	bI = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if bI&32 != 0 {
		goto T
	}
	bJ = 447
U:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+55)))
	if eU&4 != 0 {
		goto V
	}
	cF = bJ
W:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cF
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+22)))
	eC = *(*int64)(unsafe.Add(a, uint32(ag)))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+44)))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+46)))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+28)))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+26)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+24)))
	eV = 257
	*(*uint16)(unsafe.Add(a, uint32(h)+25)) = uint16(eV)
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(eW+aP<<1))))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(cL)+32)))
	if cK == eX {
		bL = 65535
		goto m
	}
	aY = base.I32_extend16_s(cK)
	if 0 <= aY {
		goto X
	}
	if aY != -2 {
		bL = aY
		goto m
	}
	e2 = 65534
	*(*uint16)(unsafe.Add(a, uint32(h)+72)) = uint16(e2)
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+aP<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+aP<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e6
	e7 = Fn20776(m, h)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bM = e7
Y:
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(ag)+18)) = uint16(cM)
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(fb))))
	if 11 <= aF {
		goto Z
	}
	aZ = bH
aa:
	cR = bK + 1
	if bM == 0 {
		ba = l0
		aS = l1
		aD = l2
		bb = l3
		au = cM
		d = ag
		av = aP
		ad = h
		aT = cC
		aU = bK
		aV = cG
		aW = bI
		bg = eC
		aX = cH
		bc = cI
		bd = cJ
		be = cR
		goto i
	}
	a0 = base.I32_extend16_s(aZ)
	cS = 31
	cT = 49
	j = l0
	i = l1
	c = l2
	n = l3
	b = ag
	g = bM
	f = aP
	s = h
	e = bh
	t = bH
	u = bH
	A = aZ
	q = a0
	o = cC
	p = bK
	r = cG
	E = aF
	v = bI
	z = eC
	B = cH
	w = cI
	x = cJ
	y = cR
	F = aZ + 1
	G = aZ & 65535
	H = a0 + cS
	I = a0 + cT
	J = a0 - cS
	K = a0 - cT
ab:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if aE != 256 {
		goto ac
	}
ad:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(ff+f<<1))))
	if 0 <= bO {
		goto ae
	}
	if bO != -1 {
		goto n
	}
	O = j
	P = i
	Q = c
	R = n
	S = 0
	T = b
	U = f
	D = s
	ai = e
	aj = t
	ak = u
	al = A
	am = q
	V = o
	W = p
	X = r
	an = E
	Y = v
	ae = z
	Z = B
	aa = w
	ab = x
	ac = y
	ao = F
	ap = G
	aq = H
	ar = I
	as = J
	at = K
b:
	ew = Fn20775(m, D)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if S != 0 {
		ba = O
		aS = P
		aD = Q
		bb = R
		au = S
		d = T
		av = U
		ad = D
		aT = V
		aU = W
		aV = X
		aW = Y
		bg = ae
		aX = Z
		bc = aa
		bd = ab
		be = ac
		goto i
	}
	if ew != 0 {
		j = O
		i = P
		c = Q
		n = R
		b = T
		g = ew
		f = U
		s = D
		e = ai
		t = aj
		u = ak
		A = al
		q = am
		o = V
		p = W
		r = X
		E = an
		v = Y
		z = ae
		B = Z
		w = aa
		x = ab
		y = ac
		F = ao
		G = ap
		H = aq
		I = ar
		J = as
		K = at
		goto ab
	}
	ba = O
	aS = P
	aD = Q
	bb = R
	au = S
	d = T
	av = U
	ad = D
	aT = V
	aU = W
	aV = X
	aW = Y
	bg = ae
	aX = Z
	bc = aa
	bd = ab
	be = ac
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+46)) = uint16(aX)
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(bc)
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(bd)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aW
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(aU)
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(aV)
	if av != aX {
		aA = au
		aB = ad
		goto c
	}
	cs = av + 1
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+50)))
	if uint32(hX) <= uint32(cs) {
		aA = au
		aB = ad
		goto c
	}
	if av != aU {
		aA = au
		aB = ad
		goto c
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+55)))
	if hY&192 != 128 {
		aA = au
		aB = ad
		goto c
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+81)))
	if hZ&64 != 0 {
		aA = au
		aB = ad
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	h1 = int32(*(*int16)(unsafe.Add(a, uint32(h0+cs<<1))))
	if h1 < 42 {
		aA = au
		aB = ad
		goto c
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+15)))
	if h2&4 != 0 {
		aA = au
		aB = ad
		goto c
	}
	ex = Fn20807(m, aT, d, be)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	if ex != 0 {
		aA = ex
		aB = ad
		goto c
	}
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	bf = 1
	h5 = h4 + bf
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(h5)
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+46)))
	h7 = h6 + bf
	*(*uint16)(unsafe.Add(a, uint32(d)+46)) = uint16(h7)
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	h8 = ey + bf
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(h8)
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h9 | 32768
	ez = 0
	ia = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(ia+ey<<2))) = ez
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	eA = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(eA+av<<(uint(bf)%32)))))
	id = int32(*(*uint16)(unsafe.Add(a, uint32(eA+cs<<(uint(bf)%32)))))
	eB = ic - id
	ie = ib - eB
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(ie)
	ig = Fn20826(m, ba, aS, aD, base.I32_extend16_s(bb+eB+5))
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+46)) = uint16(av)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(av)
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aW
	aA = ez
	aB = ad
c:
	m.G0 = aB + 96
	return aA
S:
	eS = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	aA = eS
	aB = h
	goto c
T:
	bJ = 24
	goto U
V:
	cF = bJ & 387
	goto W
m:
	*(*uint16)(unsafe.Add(a, uint32(h)+72)) = uint16(bL)
	e9 = Fn20775(m, h)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bM = e9
	goto Y
X:
	eY = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+aY*12)+5)))
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+aP<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e1
	bL = aY
	goto m
a:
	return 0
Z:
	ct = base.I64_extend_i32_u(aF) & 65535
	if 255 < uint32(aF) {
		goto af
	}
	bN = 40
	bE = ct
ag:
	if 16 <= uint64(bE) {
		goto ah
	}
	cQ = bN
	eF = bE
ai:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(eF)&7<<1)+uint32(_consts[64]))))
	aZ = cQ + fd - 43
	goto aa
af:
	fc = base.B2i32(4095 < uint32(aF))
	if 4095 < uint32(aF) {
		goto aj
	}
	eD = int64(uint64(ct) >> 4)
ak:
	if 4095 < uint32(aF) {
		goto al
	}
	cN = 80
am:
	bN = cN
	bE = eD
	goto ag
aj:
	eD = int64(uint64(ct) >> 8)
	goto ak
al:
	cN = 120
	goto am
ah:
	cO = bN
	cu = bE
an:
	eE = int64(uint64(cu) >> 1)
	cP = cO + 10
	if 31 < uint64(cu) {
		cO = cP
		cu = eE
		goto an
	}
	cQ = cP
	eF = eE
	goto ai
n:
	aQ = 0
	eG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ii = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if eG&ii != 0 {
		O = j
		P = i
		Q = c
		R = n
		S = aQ
		T = b
		U = f
		D = s
		ai = e
		aj = t
		ak = u
		al = A
		am = q
		V = o
		W = p
		X = r
		an = E
		Y = v
		ae = z
		Z = B
		aa = w
		ab = x
		ac = y
		ao = F
		ap = G
		aq = H
		ar = I
		as = J
		at = K
		goto b
	}
	if aE == 16 {
		goto ao
	}
ap:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if cU&88 == 0 {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if cW&3 == 0 {
		O = j
		P = i
		Q = c
		R = n
		S = aQ
		T = b
		U = f
		D = s
		ai = e
		aj = t
		ak = u
		al = A
		am = q
		V = o
		W = p
		X = r
		an = E
		Y = v
		ae = z
		Z = B
		aa = w
		ab = x
		ac = y
		ao = F
		ap = G
		aq = H
		ar = I
		as = J
		at = K
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cV)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if fk != fl {
		O = j
		P = i
		Q = c
		R = n
		S = aQ
		T = b
		U = f
		D = s
		ai = e
		aj = t
		ak = u
		al = A
		am = q
		V = o
		W = p
		X = r
		an = E
		Y = v
		ae = z
		Z = B
		aa = w
		ab = x
		ac = y
		ao = F
		ap = G
		aq = H
		ar = I
		as = J
		at = K
		goto b
	}
	if cU&24 == 0 {
		goto y
	}
	if cW&2 != 0 {
		O = j
		P = i
		Q = c
		R = n
		S = aQ
		T = b
		U = f
		D = s
		ai = e
		aj = t
		ak = u
		al = A
		am = q
		V = o
		W = p
		X = r
		an = E
		Y = v
		ae = z
		Z = B
		aa = w
		ab = x
		ac = y
		ao = F
		ap = G
		aq = H
		ar = I
		as = J
		at = K
		goto b
	}
y:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if fm != 0 {
		goto aq
	}
ar:
	cX = 1
as:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	fp = cX | fo
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(f)
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if uint32(fq) <= uint32(p) {
		goto at
	}
	eH = eG
	bi = p
au:
	cY = 1
	cZ = bi + cY
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(cZ)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bP+bi<<2))) = g
	ik = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = (ik | z) & (eH ^ -1)
	if aE&cY != 0 {
		goto av
	}
	if aE&130 != 0 {
		goto aw
	}
	if aE&256 != 0 {
		goto ax
	}
	dy = 1
	fR = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if dz == 176 {
		goto ay
	}
	dA = dz
az:
	dB = dA & 255
	if dB != 177 {
		goto aA
	}
	dC = bs
aB:
	fU = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	b2 = fV
aC:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	dD = fW - f
	if b2 < dD {
		goto aD
	}
	bt = dD
aE:
	if bt < 2 {
		ax = dy
		goto d
	}
	fX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ah = dy
aF:
	dE = ah << 4
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	fY = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(dE+fZ)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+5)))
	if f0&16 != 0 {
		goto aG
	}
	dG = b3
aH:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if f2 != 168 {
		ax = ah
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if f3 != fX {
		ax = ah
		goto d
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+32)))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = f + ah
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(f5+b4<<1))))
	if f4 != f6 {
		ax = ah
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(dH+b4))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+dH))))
	if f7 != f8 {
		ax = ah
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(f9+dE)+8))
	k = aG
j:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bu = ga
aI:
	switch bu - 139 {
	case 0:
		goto aJ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto o
	case 29:
		goto aK
	case 31:
		goto aL
	case 33:
		goto aM
	case 38:
		goto z
	case 39:
		goto aN
	default:
	}
	if bu == 36 {
		goto aO
	}
o:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(k)+5)))
	if gr&1056 != 0 {
		goto aP
	}
	if bu == 176 {
		goto aQ
	}
aR:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	b8 = gt
A:
	a7 = base.I32_extend8_s(b8)
B:
	l = b5
k:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bv = gw
aS:
	switch bv - 139 {
	case 0:
		goto aT
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto p
	case 29:
		goto aU
	case 31:
		goto aV
	case 33:
		goto aW
	case 38:
		goto C
	case 39:
		goto aX
	default:
	}
	if bv == 36 {
		goto aY
	}
p:
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(l)+5)))
	if gM&1056 != 0 {
		goto aZ
	}
	if bv == 176 {
		goto a0
	}
a1:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cb = gO
D:
	aR = base.I32_extend8_s(cb)
E:
	if a7 < 65 {
		goto F
	}
	if aR < 65 {
		goto F
	}
	dO = 67
	if 66 < uint32(aR) {
		goto a2
	}
	dP = 65
a3:
	if 66 < uint32(a7) {
		goto a4
	}
	dQ = dP
a5:
	dS = dQ
a6:
	dT = 68
	cc = int32(*(*int16)(unsafe.Add(a, uint32(aG)+32)))
	if cc < 0 {
		cd = dT
		goto G
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gR = int32(*(*int16)(unsafe.Add(a, uint32(dU)+34)))
	if gR <= cc {
		cd = dT
		goto G
	}
	gS = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS+cc*12)+5)))
	cd = gT
G:
	dV = 255
	if dS&dV != cd&dV {
		ax = ah
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+5)))
	dW = gV & 4
	if dW != 0 {
		goto a7
	}
	bw = aG
a8:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+5)))
	if gW&2 != 0 {
		goto a9
	}
	if dW != 0 {
		goto ba
	}
	a8 = b5
bb:
	if a8 != 0 {
		goto bc
	}
bd:
	dX = Fn20153(m, e, bw)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if dX != 0 {
		dZ = dX
		goto be
	}
	ce = a8
H:
	dY = Fn20153(m, e, ce)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if dY == 0 {
		ax = ah
		goto d
	}
	dZ = dY
be:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+b4<<2)))
	g2 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	cf = g1
	cg = g2
bf:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if ch == d0 {
		goto bg
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[70]))))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[70]))))
	if g3 != g4 {
		ax = ah
		goto d
	}
bh:
	d2 = 1
	cf = cf + d2
	cg = cg + d2
	goto bf
ac:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if fe&128 == 0 {
		goto n
	}
	goto ad
ae:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh+bO*12)+4)))
	if fi&15 == 0 {
		goto n
	}
	O = j
	P = i
	Q = c
	R = n
	S = 0
	T = b
	U = f
	D = s
	ai = e
	aj = t
	ak = u
	al = A
	am = q
	V = o
	W = p
	X = r
	an = E
	Y = v
	ae = z
	Z = B
	aa = w
	ab = x
	ac = y
	ao = F
	ap = G
	aq = H
	ar = I
	as = J
	at = K
	goto b
ao:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if fj&256 != 0 {
		O = j
		P = i
		Q = c
		R = n
		S = aQ
		T = b
		U = f
		D = s
		ai = e
		aj = t
		ak = u
		al = A
		am = q
		V = o
		W = p
		X = r
		an = E
		Y = v
		ae = z
		Z = B
		aa = w
		ab = x
		ac = y
		ao = F
		ap = G
		aq = H
		ar = I
		as = J
		at = K
		goto b
	}
	goto ap
aq:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if fn-1 == f {
		cX = 2
		goto as
	}
	goto ar
at:
	fr = Fn20807(m, o, b, y)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr == 0 {
		ft = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
		ij = *(*int64)(unsafe.Add(a, uint32(b)+8))
		eH = ij
		bi = ft
		goto au
	}
	ba = j
	aS = i
	aD = c
	bb = n
	au = aQ
	d = b
	av = f
	ad = s
	aT = o
	aU = p
	aV = r
	aW = v
	bg = z
	aX = B
	bc = w
	bd = x
	be = y
	goto i
I:
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	er = 3
	if hr&er == er {
		goto bi
	}
	hs = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	ht = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hu = int32(*(*int16)(unsafe.Add(a, uint32(ht)+40)))
	hv = base.I32_div_s(hs*15, hu)
	a9 = hv + aL&65535 + 1
bj:
	aM = base.I32_extend16_s(a9)
	if aM <= q {
		goto bk
	}
	if I < aM {
		az = a9
		goto g
	}
	if H < aM {
		goto bl
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(aM-q)+uint32(_consts[63]))))
	az = a9 + hx
g:
	if en&67109184 != 0 {
		aO = az
		goto f
	}
	aN = base.I32_extend16_s(az)
	aC = base.I32_extend16_s(aL + 16)
	if aC <= aN {
		goto bm
	}
	if aN+49 < aC {
		goto bn
	}
	if aN+31 < aC {
		goto bo
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aC-aN)+uint32(_consts[63]))))
	aO = aC + hz
f:
	cq = n + eo
	hA = aL + cq
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hA)
	hB = aO + cq
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(hB)
	hC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn20825(m, hC, b, E)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	if hE&4 != 0 {
		goto bp
	}
bq:
	hG = Fn20823(m, j, b)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if es&2 != 0 {
		goto br
	}
	et = aL
bs:
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(et)
	if es&16 != 0 {
		goto q
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if uint32(hI) <= uint32(cr) {
		goto q
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if uint32(hJ) <= uint32(cr) {
		goto bt
	}
bu:
	if uint32(cr) < 4 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	hL = *(*int32)(unsafe.Add(a, uint32(bD)+296))
	if hL != 0 {
		goto bv
	}
bw:
	eu = *(*int32)(unsafe.Add(a, uint32(bD)+372))
	if eu == 0 {
		goto r
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if hN == 9 {
		goto J
	}
	hO = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ev = hO + 1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = ev
	hP = *(*int32)(unsafe.Add(a, uint32(bD)+380))
	if uint32(ev) < uint32(hP) {
		goto r
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bD)+376))
	hR = m.T0[eu].(func(*base.Module, int32) int32)(m, hQ)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if hR == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 9
	hT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = hT + 1
J:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
r:
	hU = Fn20826(m, j, i, c, base.I32_extend16_s(cq))
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
q:
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(r)
	O = j
	P = i
	Q = c
	R = n
	S = hG
	T = b
	U = f
	D = s
	ai = e
	aj = ep
	ak = eq
	al = A
	am = q
	V = o
	W = p
	X = r
	an = E
	Y = v
	ae = z
	Z = B
	aa = w
	ab = x
	ac = y
	ao = F
	ap = G
	aq = H
	ar = I
	as = J
	at = K
	goto b
s:
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(bC)
	aL = bC
	en = cm
	eo = cn
	ep = co
	eq = cp
	goto I
l:
	if ay == 0 {
		aK = aJ
		goto K
	}
	ef = int32(*(*int16)(unsafe.Add(a, uint32(ay)+8)))
	if ef <= 0 {
		goto bx
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+10)))
	if ho&128 != 0 {
		goto by
	}
	eg = aJ - 20
bz:
	aK = eg
K:
	if aI == 0 {
		bB = aK
		goto t
	}
	if ay == 0 {
		bB = aK
		goto t
	}
	hp = int32(*(*int16)(unsafe.Add(a, uint32(aI)+8)))
	if hp <= 0 {
		bB = aK
		goto t
	}
	hq = int32(*(*int16)(unsafe.Add(a, uint32(ay)+8)))
	if 0 < hq {
		goto bA
	}
	eh = aK
bB:
	bB = eh
t:
	ei = 0
	ej = base.I32_extend16_s(by) - base.B2i32(aI != ei) - base.B2i32(ay != ei)
	ek = 10
	el = base.I32_extend16_s(bB)
	if el <= ek {
		goto bC
	}
	cl = el
bD:
	if ej < cl {
		goto bE
	}
	em = cl
bF:
	cm = bz
	cn = bA
	co = aI
	cp = ay
	bC = em
	goto s
bG:
	ed = 0
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	by = ee
	bz = cj
	bA = ed
	aI = ed
	ay = g
	aJ = ee
	goto l
e:
	if L&2 != 0 {
		goto bH
	}
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	ea = hg + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ea)
	eb = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if 0 < eb {
		goto L
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = int32(*(*int16)(unsafe.Add(a, uint32(hh+f<<1))))
	if hi < 0 {
		goto L
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	cm = L
	cn = N
	co = C
	cp = af
	bC = hj + (eb - N)
	goto s
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+5)))
	if fu&16 != 0 {
		goto bI
	}
	bp = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if c9 == bp {
		aw = bp
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if a5 == 0 {
		aw = bp
		goto h
	}
	cv = base.I64_extend_i32_s(a5)
	if 8 <= uint32(a5) {
		goto bJ
	}
	if a5 == 1 {
		aw = bp
		goto h
	}
	df = 40
	cy = cv
bK:
	eK = cy << 1
	dg = df - 10
	if uint64(cy) < 4 {
		df = dg
		cy = eK
		goto bK
	}
	bZ = dg
	cz = eK
M:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cz)&7<<1)+uint32(_consts[64]))))
	aw = base.I32_extend16_s(bZ + fE - 10)
h:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if fF&128 == 0 {
		goto u
	}
	if q < 10 {
		goto u
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(fG+f<<1))))
	if 11 <= aw {
		goto bL
	}
	dn = 0
bM:
	if (dn+(fH-(aw+G))+10)&32768 == 0 {
		goto u
	}
	do = 0
	if 1 < n {
		O = j
		P = i
		Q = c
		R = n
		S = do
		T = b
		U = f
		D = s
		ai = e
		aj = t
		ak = u
		al = A
		am = q
		V = o
		W = p
		X = r
		an = E
		Y = v
		ae = z
		Z = B
		aa = w
		ab = x
		ac = y
		ao = F
		ap = G
		aq = H
		ar = I
		as = J
		at = K
		goto b
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+82)))
	if fJ&2 != 0 {
		O = j
		P = i
		Q = c
		R = n
		S = do
		T = b
		U = f
		D = s
		ai = e
		aj = t
		ak = u
		al = A
		am = q
		V = o
		W = p
		X = r
		an = E
		Y = v
		ae = z
		Z = B
		aa = w
		ab = x
		ac = y
		ao = F
		ap = G
		aq = H
		ar = I
		as = J
		at = K
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fK | 1048576
u:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dp = fL | 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	L = dp
	N = aw
	C = t
	af = u
	goto e
bI:
	bQ = 46
	bR = cZ & 65535
	if uint32(bR) < 2 {
		aw = bQ
		goto h
	}
	if bR == 2 {
		goto bN
	}
	c1 = 1
	c2 = bR - c1
	c3 = 0
	bj = bP
	c4 = c3
	bS = bQ
	bk = c3
bO:
	bT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bT == 0 {
		bl = bS
		a2 = bk
		goto N
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if fv != a1 {
		bl = bS
		a2 = bk
		goto N
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bT)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if fw == fx {
		goto bP
	}
	c5 = bk
bQ:
	bl = 0
	a2 = c5
N:
	bU = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	if bU == 0 {
		a3 = bl
		a4 = a2
		goto O
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bU)))
	if fy != a1 {
		a3 = bl
		a4 = a2
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if fz == fA {
		goto bR
	}
	c6 = a2
bS:
	a3 = 0
	a4 = c6
O:
	bV = c4 + 2
	if c2&-2 != bV {
		bj = bj + 8
		c4 = bV
		bS = a3
		bk = a4
		goto bO
	}
	if c2&c1 == 0 {
		bn = a3
		bo = a4
		goto v
	}
	c7 = bV
	bW = a3
	bm = a4
bT:
	bX = *(*int32)(unsafe.Add(a, uint32(bP+c7<<2)))
	if bX == 0 {
		bn = bW
		bo = bm
		goto v
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if fB != a1 {
		bn = bW
		bo = bm
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bX)+28))
	fD = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if fC == fD {
		goto bU
	}
	c8 = bm
bV:
	bn = 0
	bo = c8
v:
	if bo == 0 {
		aw = bn
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bi)
	O = j
	P = i
	Q = c
	R = n
	S = 0
	T = b
	U = f
	D = s
	ai = e
	aj = t
	ak = u
	al = A
	am = q
	V = o
	W = p
	X = r
	an = E
	Y = v
	ae = z
	Z = B
	aa = w
	ab = x
	ac = y
	ao = F
	ap = G
	aq = H
	ar = I
	as = J
	at = K
	goto b
bN:
	c0 = 0
	c7 = c0
	bW = bQ
	bm = c0
	goto bT
bP:
	c5 = 1
	goto bQ
bR:
	c6 = 1
	goto bS
bU:
	c8 = 1
	goto bV
bJ:
	da = 40
	if 256 <= uint32(a5) {
		goto bW
	}
	bY = da
	bF = cv
bX:
	if uint64(bF) < 16 {
		bZ = bY
		cz = bF
		goto M
	}
	dd = bY
	cx = bF
bY:
	eJ = int64(uint64(cx) >> 1)
	de = dd + 10
	if 31 < uint64(cx) {
		dd = de
		cx = eJ
		goto bY
	}
	bZ = de
	cz = eJ
	goto M
bW:
	db = da
	cw = cv
bZ:
	eI = int64(uint64(cw) >> 4)
	dc = db + 40
	if 4095 < uint64(cw) {
		db = dc
		cw = eI
		goto bZ
	}
	bY = dc
	bF = eI
	goto bX
bL:
	eL = base.I64_extend_i32_u(aw)
	dh = 40
	if 256 <= uint32(aw) {
		goto b0
	}
	b0 = dh
	bG = eL
b1:
	if 16 <= uint64(bG) {
		goto b2
	}
	dm = b0
	eO = bG
b3:
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(eO)&7<<1)+uint32(_consts[64]))))
	dn = (dm + fI - 43) & 65535
	goto bM
b0:
	di = dh
	cA = eL
b4:
	eM = int64(uint64(cA) >> 4)
	dj = di + 40
	if 4095 < uint64(cA) {
		di = dj
		cA = eM
		goto b4
	}
	b0 = dj
	bG = eM
	goto b1
b2:
	dk = b0
	cB = bG
b5:
	dl = dk + 10
	eN = int64(uint64(cB) >> 1)
	if 31 < uint64(cB) {
		dk = dl
		cB = eN
		goto b5
	}
	dm = dl
	eO = eN
	goto b3
aw:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dr = 1
	bq = dq | dr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	b1 = 4097
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = int32(*(*int16)(unsafe.Add(a, uint32(fM+f<<(uint(dr)%32)))))
	if ds == -1 {
		br = b1
		goto w
	}
	if n != 0 {
		a6 = bq
		goto x
	}
	if ds < 0 {
		a6 = bq
		goto x
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if dt-1 != f {
		a6 = bq
		goto x
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if fN&8 != 0 {
		br = b1
		goto w
	}
	if dt != 1 {
		goto P
	}
	if aE&2 == 0 {
		goto P
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if fO != 0 {
		br = b1
		goto w
	}
P:
	br = 65537
w:
	du = br | dq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	a6 = du
x:
	dv = 0
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+25)))
	if uint32(fP) < 2 {
		L = a6
		N = dv
		C = t
		af = u
		goto e
	}
	dw = a6 | 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	L = dw
	N = dv
	C = t
	af = u
	goto e
ax:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dx = fQ | 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dx
	L = dx
	N = 0
	C = t
	af = u
	goto e
d:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE&36 != 0 {
		goto b6
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ax)
	cj = ci | 18
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	if ci&32 == 0 {
		goto bG
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	he = *(*int32)(unsafe.Add(a, uint32(hc+hd<<2-8)))
	L = cj
	N = 0
	C = he
	af = g
	goto e
ay:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+2)))
	dA = fS
	goto az
aA:
	if dB != 139 {
		b2 = 1
		goto aC
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	dC = fT
	goto aB
aD:
	bt = b2
	goto aE
aG:
	f1 = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	dG = f1
	goto aH
aO:
	gu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gv = Fn20481(m, gu, 0)
	a = m.M
	a7 = base.I32_extend8_s(gv)
	goto B
z:
	gp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+8)))
	k = gq
	goto j
aM:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if gn != 88 {
		goto o
	}
	goto z
aN:
	gi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+20))
	gl = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	gm = *(*int32)(unsafe.Add(a, uint32(gk+gl<<4+8)))
	k = gm
	goto j
aJ:
	gf = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+8)))
	k = gh
	goto j
Q:
	dJ = 68
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	if b7 < 0 {
		b8 = dJ
		goto A
	}
	gc = int32(*(*int16)(unsafe.Add(a, uint32(b6)+34)))
	if gc <= b7 {
		b8 = dJ
		goto A
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+b7*12)+5)))
	a7 = base.I32_extend8_s(ge)
	goto B
aL:
	dI = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if dI == 0 {
		goto o
	}
	b6 = dI
	goto Q
aK:
	gb = *(*int32)(unsafe.Add(a, uint32(k)+44))
	b6 = gb
	goto Q
aP:
	gs = *(*int32)(unsafe.Add(a, uint32(k+12)))
	k = gs
	goto j
aQ:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if dK != 176 {
		bu = dK
		goto aI
	}
	goto aR
aY:
	gP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gQ = Fn20481(m, gP, 0)
	a = m.M
	aR = base.I32_extend8_s(gQ)
	goto E
C:
	gK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+8)))
	l = gL
	goto k
aW:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if gJ != 88 {
		goto p
	}
	goto C
aX:
	gE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+20))
	gH = int32(*(*int16)(unsafe.Add(a, uint32(l)+32)))
	gI = *(*int32)(unsafe.Add(a, uint32(gG+gH<<4+8)))
	l = gI
	goto k
aT:
	gB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+8)))
	l = gD
	goto k
R:
	dM = 68
	ca = int32(*(*int16)(unsafe.Add(a, uint32(l)+32)))
	if ca < 0 {
		cb = dM
		goto D
	}
	gy = int32(*(*int16)(unsafe.Add(a, uint32(b9)+34)))
	if gy <= ca {
		cb = dM
		goto D
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz+ca*12)+5)))
	aR = base.I32_extend8_s(gA)
	goto E
aV:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if dL == 0 {
		goto p
	}
	b9 = dL
	goto R
aU:
	gx = *(*int32)(unsafe.Add(a, uint32(l)+44))
	b9 = gx
	goto R
aZ:
	gN = *(*int32)(unsafe.Add(a, uint32(l+12)))
	l = gN
	goto k
a0:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if dN != 176 {
		bv = dN
		goto aS
	}
	goto a1
F:
	if aR < 65 {
		goto b7
	}
	dR = aR
b8:
	dS = dR | 64
	goto a6
a2:
	dP = dO
	goto a3
a4:
	dQ = dO
	goto a5
b7:
	dR = a7
	goto b8
a7:
	bw = b5
	goto a8
a9:
	ce = bw
	goto H
ba:
	a8 = aG
	goto bb
bc:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+5)))
	if gX&2 != 0 {
		ce = a8
		goto H
	}
	goto bd
bg:
	if ch != 0 {
		goto bh
	}
	d1 = ah + 1
	if d1 != bt {
		ah = d1
		goto aF
	}
	ax = bt
	goto d
b6:
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(ax)
	d3 = ci | 34
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	bx = 0
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if g5&1 == bx {
		L = d3
		N = bx
		C = g
		af = bx
		goto e
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	g7 = Fn20807(m, o, b, g6+1)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if g7 == 0 {
		g9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
		d4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
		d5 = g + 48
		*(*int32)(unsafe.Add(a, uint32(g9+d4<<2))) = d5
		d6 = 1
		ha = d4 + d6
		*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(ha)
		hb = *(*int32)(unsafe.Add(a, uint32(b)+40))
		d7 = hb | 16
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(d6)
		L = d7
		N = bx
		C = g
		af = d5
		goto e
	}
	ba = j
	aS = i
	aD = c
	bb = n
	au = 0
	d = b
	av = f
	ad = s
	aT = o
	aU = p
	aV = r
	aW = v
	bg = z
	aX = B
	bc = w
	bd = x
	be = y
	goto i
bH:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if C == 0 {
		goto b9
	}
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(C)+8)))
	if d8 <= 0 {
		goto ca
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(C)+10)))
	if hf&128 != 0 {
		goto cb
	}
	d9 = aH - 20
cc:
	by = aH
	bz = L
	bA = N
	aI = C
	ay = af
	aJ = d9
	goto l
b9:
	by = aH
	bz = L
	bA = N
	aI = 0
	ay = af
	aJ = aH
	goto l
ca:
	by = aH
	bz = L
	bA = N
	aI = C
	ay = af
	aJ = aH + d8
	goto l
cb:
	d9 = aH
	goto cc
L:
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ec = hl + ea&65535<<1
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(ec))))
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(ec-2))))
	ck = hk + (hm - hn)
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(ck)
	if aE&256 == 0 {
		aL = ck
		en = L
		eo = N
		ep = C
		eq = af
		goto I
	}
	cm = L
	cn = N
	co = C
	cp = af
	bC = ck + 10
	goto s
bx:
	aK = aJ + ef
	goto K
by:
	eg = aJ
	goto bz
bA:
	eh = aK - 20
	goto bB
bC:
	cl = ek
	goto bD
bE:
	em = ej
	goto bF
bi:
	a9 = aL + 16
	goto bj
bk:
	if aM < K {
		az = A
		goto g
	}
	if aM < J {
		az = F
		goto g
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(q-aM)+uint32(_consts[63]))))
	az = A + hw
	goto g
bl:
	az = a9 + 1
	goto g
bm:
	if aC+49 < aN {
		aO = az
		goto f
	}
	if !(aC+31 < aN) {
		hy = int32(*(*uint8)(unsafe.Add(a, uint32(aN-aC)+uint32(_consts[63]))))
		aO = az + hy
		goto f
	}
	aO = az + 1
	goto f
bn:
	aO = aC
	goto f
bo:
	aO = aL + 17
	goto f
bp:
	hF = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(hF)
	goto bq
br:
	et = r
	goto bs
bt:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	if hK&3 == 2 {
		goto q
	}
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 9
	hM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = hM + 1
	goto bw
}
func Fn20840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bl, bm, c4, c5, c6, c7, c8, c9, da, b, bn, d, db, bo, az, dc int32
	var dd, de, df, s, bp, bq, aA, C, i, aB, dg, aC, br, aD, D, j int32
	var bs, bt, dh, E, F, G, di, dj, dk, aE, aF, bu, bv, aG, bw, bx int32
	var dl, by, bz, bA, H, dm, dn, I, bB, aH, do, dp, dq, dr, t, bC int32
	var bD, bE, c, h, bF, ds, bG, bH, dt, e, J, k, aI, du, aJ, bI int32
	var aK, K, l, bJ, bK, dv, L, N, O, dw, dx, dy, aL, aM, bL, bM int32
	var aN, bN, bO, dz, bP, bQ, bR, P, dA, dB, Q, bS, aO, dC, dD, dE int32
	var dF, u, bT, R, dG, bU, dH, dI, dJ, S, bV, dK, aP, dL, dM, dN int32
	var dO, v, bW, dP, dQ, dR, aQ, dS, dT, dU, dV, w, bX, aR, dW, bY int32
	var dX, dY, dZ, T, bZ, U, d0, d1, b0, b1, b2, aS, d2, b3, d3, b4 int32
	var b5, d4, b6, b7, b8, g, b9, aT, d5, d6, d7, d8, x, d9, V, W int32
	var n, aU, ea, aV, ca, aW, X, o, cb, cc, eb, Y, Z, aa, ec, ed int32
	var ee, aX, aY, cd, ce, aZ, cf, cg, ef, ch, ci, cj, ab, eg, eh, ac int32
	var ck, cl, a0, ei, ej, ek, el, y, cm, cn, em, a1, co, cp, cq, ad int32
	var ae, af, p, a2, en, a3, cr, a4, ag, q, cs, ct, eo, ah, ai, aj int32
	var ep, eq, er, a5, a6, cu, cv, a7, cw, cx, es, cy, cz, cA, ak, et int32
	var eu, al, ev, f, a8, ew, a9, am, cB, r, cC, ex, an, ao, ap, ey int32
	var ez, eA, ba, bb, cD, cE, cF, bc, cG, eB, cH, cI, cJ, aq, eC, eD int32
	var ar, cK, eE, bd, eF, eG, eH, eI, z, as, eJ, eK, cL, at, eL, cM int32
	var eM, eN, eO, au, cN, cO, eP, eQ, eR, cP, eS, eT, be, eU, eV, eW int32
	var eX, A, bf, eY, eZ, cQ, cR, e0, e1, e2, cS, cT, e3, e4, e5, e6 int32
	var e7, e8, av, bg, bh, e9, cU, fa, cV, fb, fc, cW, fd, fe, cX, bi int32
	var ff, fg, fh, bj, cY, bk, fi, fj, fk, fl, B, cZ, c0, c1, aw, fm int32
	var fn, fo, fp, fq, c2, ax, fr, c3, fs, ft, fu, ay int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dd, dp, dD, dM, dT, dX, d6, ej, eG, eM, eS, eV, fb, fj, fs
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bm == bl {
		goto u
	}
	b = bm
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = bn - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	db = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 0 <= l7 {
		goto n
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dc <= az {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az + 1
	df = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = df + az*20
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(s))) = 60
n:
	bq = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if 0 < bq {
		goto x
	}
	c = bq
y:
	h = db - 1
	if l8 != 0 {
		goto b
	}
	if l3 == 0 {
		goto z
	}
	if c == 1 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c <= b6 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b8 + c
	g = b8 + 1
c:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d5 <= aT {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = d8 + aT*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x))) = 114
D:
	Fn20644(m, l0, l3)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if 0 < c {
		goto E
	}
F:
	if l7 != 1 {
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2 != em {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < c {
		goto G
	}
	at = a1
H:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eL <= at {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 1
	eO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	au = eO + at*20
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = cN
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(au))) = 9
d:
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if cO != 0 {
		goto J
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = Fn20647(m, eP, l3)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cP = eQ
K:
	eS = Fn20544(m, b, 98, g, c, 0, cP, c)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eU <= be {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 1
	eX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = eX + be*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A))) = 64797
M:
	if c == 1 {
		goto N
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c <= eZ {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
b:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	if cQ != 0 {
		bj = cQ
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+34)))
	if e0&8 != 0 {
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e1 != 0 {
		goto f
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if e2 != 0 {
		goto f
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cT == cS {
		goto O
	}
	av = cT
	bg = cS
P:
	if bg != 0 {
		goto Q
	}
	bh = l0
R:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+27)))
	cU = 2
	fa = e9 | cU
	*(*uint16)(unsafe.Add(a, uint32(bh)+27)) = uint16(fa)
	cV = 0
	fb = Fn20544(m, av, 72, 787, cU, cV, cV, -1)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(av)+108))
	if cW <= 0 {
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(av)+104))
	fe = 4
	*(*uint16)(unsafe.Add(a, uint32(fd+cW*20-18))) = uint16(fe)
g:
	c0 = 0
	c1 = c0 - bn
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+64))
	fn = *(*int32)(unsafe.Add(a, uint32(aw)+68))
	if fm+fn < c0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(fq+c1<<2))) = c2
	ax = c2
T:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fr <= ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax + 1
	fu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ay = fu + ax*20
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ay))) = 124
	return
u:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c4 != 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+80)))
	if c6&8 != 0 {
		goto o
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	c8 = c7 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(c8)
o:
	c9 = Fn20115(m, l0)
	a = m.M
	da = m.ExcPending
	if da == 0 {
		b = c9
		goto v
	}
a:
	return
w:
	dd = Fn20127(m, b, 60, bo, d, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto n
x:
	aA = bl
V:
	C = *(*int32)(unsafe.Add(a, uint32(l5+aA<<2)))
	i = base.I32_extend16_s(C)
	if i < 0 {
		I = i
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	dg = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	if dg&32 == 0 {
		I = i
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if C&65535 == 0 {
		goto W
	}
	br = 3
	aD = C & br
	D = 0
	if uint32(br) <= uint32(i-1) {
		goto X
	}
	bu = D
	bv = D
Y:
	aG = aC + bv*12 + 10
	bw = bu
	bx = aD
Z:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	by = 1
	bz = int32(uint32(dl^-1)>>5)&by + bw
	bA = bx - by
	if bA != 0 {
		aG = aG + 12
		bw = bz
		bx = bA
		goto Z
	}
	H = bz
p:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aC+i*12)+10)))
	if dm&32 == 0 {
		goto aa
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+36)))
	I = dn + (C - H)
h:
	bB = l6 + 1 + base.I32_extend16_s(I)
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	do = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if do <= aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 1
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = dr + aH*20
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(t))) = 51
ac:
	bD = aA + 1
	bE = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if bD < bE {
		aA = bD
		goto V
	}
	c = bE
	goto y
W:
	H = 0
	goto p
X:
	j = aC + 46
	bs = D
	bt = D
ad:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(j-36))))
	E = -1
	F = 5
	G = 1
	di = int32(*(*uint16)(unsafe.Add(a, uint32(j-24))))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(j-12))))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aE = int32(uint32(dh^E)>>(uint(F)%32))&G + bs + int32(uint32(di^E)>>(uint(F)%32))&G + int32(uint32(dj^E)>>(uint(F)%32))&G + int32(uint32(dk^E)>>(uint(F)%32))&G
	aF = bt + 4
	if i-aD != aF {
		j = j + 48
		bs = aE
		bt = aF
		goto ad
	}
	if aD == 0 {
		H = aE
		goto p
	}
	bu = aE
	bv = aF
	goto Y
aa:
	I = H
	goto h
ab:
	dp = Fn20127(m, b, 51, bB, d, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto ac
z:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bF == 0 {
		goto ae
	}
	bH = bF - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bH)
	dt = *(*int32)(unsafe.Add(a, uint32(l0+bH&255<<2)+136))
	e = dt
af:
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = base.I32_extend16_s(J)
	if k < 0 {
		Q = k
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	du = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	if du&32 == 0 {
		Q = k
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if J&65535 == 0 {
		goto ag
	}
	bI = 3
	aK = J & bI
	K = 0
	if uint32(bI) <= uint32(k-1) {
		goto ah
	}
	bL = K
	bM = K
ai:
	aN = bM*12 + aJ + 10
	bN = bL
	bO = aK
aj:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	bP = 1
	bQ = int32(uint32(dz^-1)>>5)&bP + bN
	bR = bO - bP
	if bR != 0 {
		aN = aN + 12
		bN = bQ
		bO = bR
		goto aj
	}
	P = bQ
q:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+k*12)+10)))
	if dA&32 == 0 {
		goto ak
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+36)))
	Q = dB + (J - P)
i:
	bS = l6 + base.I32_extend16_s(Q) + 1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dC <= aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO + 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = dF + aO*20
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(u))) = 83
am:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dG <= R {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = dJ + R*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(S))) = 13
	bV = R
ao:
	if l7 != 1 {
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2 != dK {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dL <= aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP + 1
	dO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = dO + aP*20
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(v))) = 54
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bW <= 0 {
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dQ = 144
	*(*uint16)(unsafe.Add(a, uint32(dP+bW*20-18))) = uint16(dQ)
j:
	Fn20545(m, l0, h, l1, l2, 114)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dS <= aQ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	dV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = dV + aQ*20
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w))) = 31
as:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dW <= aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = dZ + aR*20
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(T))) = 9
au:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+87)))
	if d1 != 0 {
		goto av
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b1 = 20
	*(*int32)(unsafe.Add(a, uint32(b0+U*b1-32))) = U
	b2 = b0 + bV*b1
aw:
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = U
	if e == 0 {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aS) {
		goto b
	}
	d2 = aS + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(l0+aS<<2)+136)) = e
	goto b
ae:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bG = ds + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bG
	e = bG
	goto af
ag:
	P = 0
	goto q
ah:
	l = aJ + 46
	bJ = K
	bK = K
ax:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l-36))))
	L = -1
	N = 5
	O = 1
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l-24))))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l-12))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aL = int32(uint32(dv^L)>>(uint(N)%32))&O + bJ + int32(uint32(dw^L)>>(uint(N)%32))&O + int32(uint32(dx^L)>>(uint(N)%32))&O + int32(uint32(dy^L)>>(uint(N)%32))&O
	aM = bK + 4
	if k-aK != aM {
		l = l + 48
		bJ = aL
		bK = aM
		goto ax
	}
	if aK == 0 {
		P = aL
		goto q
	}
	bL = aL
	bM = aM
	goto ai
ak:
	Q = P
	goto i
al:
	dD = Fn20127(m, b, 83, bS, e, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto am
an:
	bU = 0
	dH = Fn20127(m, b, 13, e, bU, bU)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bV = dH
	goto ao
ap:
	dM = Fn20127(m, b, 54, l6, d, e)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto aq
ar:
	dT = Fn20127(m, b, 31, h, 0, e)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto as
at:
	bY = 0
	dX = Fn20127(m, b, 9, bY, d, bY)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[71])) = U
	b2 = 25704920
	goto aw
A:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if b3 != 0 {
		b5 = b3 - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(b5)
		d4 = *(*int32)(unsafe.Add(a, uint32(l0+b5&255<<2)+136))
		g = d4
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b4 = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b4
	g = b4
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b6 - c
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b7 + c
	g = b7
	goto c
C:
	d6 = Fn20127(m, b, 114, h, b9, l1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto D
E:
	V = 0
ay:
	W = *(*int32)(unsafe.Add(a, uint32(l5+V<<2)))
	n = base.I32_extend16_s(W)
	if n < 0 {
		ac = n
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	ea = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	if ea&32 == 0 {
		ac = n
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if W&65535 == 0 {
		goto az
	}
	ca = 3
	aW = W & ca
	X = 0
	if uint32(ca) <= uint32(n-1) {
		goto aA
	}
	cd = X
	ce = X
aB:
	aZ = aV + ce*12 + 10
	cf = cd
	cg = aW
aC:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	ch = 1
	ci = int32(uint32(ef^-1)>>5)&ch + cf
	cj = cg - ch
	if cj != 0 {
		aZ = aZ + 12
		cf = ci
		cg = cj
		goto aC
	}
	ab = ci
r:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aV+n*12)+10)))
	if eg&32 == 0 {
		goto aD
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+36)))
	ac = eh + (W - ab)
k:
	ck = g + V
	cl = l6 + 1 + base.I32_extend16_s(ac)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ei <= a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0 + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = el + a0*20
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(y))) = 82
aF:
	cn = V + 1
	if cn != c {
		V = cn
		goto ay
	}
	goto F
az:
	ab = 0
	goto r
aA:
	o = aV + 46
	cb = X
	cc = X
aG:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(o-36))))
	Y = -1
	Z = 5
	aa = 1
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(o-24))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(o-12))))
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	aX = int32(uint32(eb^Y)>>(uint(Z)%32))&aa + cb + int32(uint32(ec^Y)>>(uint(Z)%32))&aa + int32(uint32(ed^Y)>>(uint(Z)%32))&aa + int32(uint32(ee^Y)>>(uint(Z)%32))&aa
	aY = cc + 4
	if n-aW != aY {
		o = o + 48
		cb = aX
		cc = aY
		goto aG
	}
	if aW == 0 {
		ab = aX
		goto r
	}
	cd = aX
	ce = aY
	goto aB
aD:
	ac = ab
	goto k
aE:
	ej = Fn20127(m, b, 82, cl, ck, 0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto aF
G:
	co = 1
	cp = c + a1 + co
	cq = l6 + co
	ad = a1
	ae = 0
aH:
	af = *(*int32)(unsafe.Add(a, uint32(l5+ae<<2)))
	p = base.I32_extend16_s(af)
	if p < 0 {
		al = p
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	en = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	if en&32 == 0 {
		al = p
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if af&65535 == 0 {
		goto aI
	}
	cr = 3
	a4 = af & cr
	ag = 0
	if uint32(cr) <= uint32(p-1) {
		goto aJ
	}
	cu = ag
	cv = ag
aK:
	a7 = a3 + cv*12 + 10
	cw = cu
	cx = a4
aL:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	cy = 1
	cz = int32(uint32(es^-1)>>5)&cy + cw
	cA = cx - cy
	if cA != 0 {
		a7 = a7 + 12
		cw = cz
		cx = cA
		goto aL
	}
	ak = cz
s:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a3+p*12)+10)))
	if et&32 == 0 {
		goto aM
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+36)))
	al = eu + (af - ak)
l:
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f = int32(*(*int16)(unsafe.Add(a, uint32(ev+ae<<1))))
	if f < 0 {
		ar = f
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if ew&32 == 0 {
		ar = f
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if f == 0 {
		goto aN
	}
	am = 0
	if 4 <= uint32(f) {
		goto aO
	}
	cD = am
	cE = am
aP:
	cF = cD
	bc = a9 + cE*12 + 10
	cG = f & 3
aQ:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	cH = 1
	cI = int32(uint32(eB^-1)>>5)&cH + cF
	cJ = cG - cH
	if cJ != 0 {
		cF = cI
		bc = bc + 12
		cG = cJ
		goto aQ
	}
	aq = cI
t:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(a9+f*12)+10)))
	if eC&32 == 0 {
		ar = aq
		goto m
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+36)))
	ar = eD + (f - aq)
m:
	cK = base.I32_extend16_s(al) + cq
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+32)))
	if eE == f&65535 {
		goto aR
	}
	bd = cq + base.I32_extend16_s(ar)
aS:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eF <= ad {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	eI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = eI + ad*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(z))) = 53
aU:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < as {
		goto aV
	}
aW:
	cL = ae + 1
	if cL != c {
		ad = as
		ae = cL
		goto aH
	}
	at = as
	goto H
aI:
	ak = 0
	goto s
aJ:
	q = a3 + 46
	cs = ag
	ct = ag
aX:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(q-36))))
	ah = -1
	ai = 5
	aj = 1
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(q-24))))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(q-12))))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	a5 = int32(uint32(eo^ah)>>(uint(ai)%32))&aj + cs + int32(uint32(ep^ah)>>(uint(ai)%32))&aj + int32(uint32(eq^ah)>>(uint(ai)%32))&aj + int32(uint32(er^ah)>>(uint(ai)%32))&aj
	a6 = ct + 4
	if p-a4 != a6 {
		q = q + 48
		cs = a5
		ct = a6
		goto aX
	}
	if a4 == 0 {
		ak = a5
		goto s
	}
	cu = a5
	cv = a6
	goto aK
aM:
	al = ak
	goto l
aN:
	aq = 0
	goto t
aO:
	cB = am
	r = a9 + 46
	cC = am
aY:
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(r-36))))
	an = -1
	ao = 5
	ap = 1
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(r-24))))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(r-12))))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	ba = int32(uint32(ex^an)>>(uint(ao)%32))&ap + cB + int32(uint32(ey^an)>>(uint(ao)%32))&ap + int32(uint32(ez^an)>>(uint(ao)%32))&ap + int32(uint32(eA^an)>>(uint(ao)%32))&ap
	bb = cC + 4
	if f&32764 != bb {
		cB = ba
		r = r + 48
		cC = bb
		goto aY
	}
	if f&3 == 0 {
		aq = ba
		goto t
	}
	cD = ba
	cE = bb
	goto aP
aR:
	bd = l6
	goto aS
aT:
	eG = Fn20127(m, b, 53, cK, cp, bd)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto aU
aV:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eK = 16
	*(*uint16)(unsafe.Add(a, uint32(eJ+as*20-18))) = uint16(eK)
	goto aW
I:
	cM = 0
	eM = Fn20127(m, b, 9, cM, d, cM)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto d
J:
	cP = cO
	goto K
L:
	eV = Fn20116(m, b, 29, h, d, g, c)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto M
N:
	if g == 0 {
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(bf) {
		goto b
	}
	eY = bf + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(eY)
	*(*int32)(unsafe.Add(a, uint32(l0+bf<<2)+136)) = g
	goto b
e:
	cY = bj & 255
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fi <= bk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk + 1
	fl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = fl + bk*20
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cZ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(B))) = 160
	goto g
f:
	if l7 <= 0 {
		goto a0
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cX != 0 {
		goto a1
	}
	bi = l0
a2:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+27)))
	fg = ff | 2
	*(*uint16)(unsafe.Add(a, uint32(bi)+27)) = uint16(fg)
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	bj = fh
	goto e
O:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+80)))
	if e3&8 == 0 {
		goto a3
	}
a4:
	e6 = Fn20115(m, l0)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	av = e6
	bg = e8
	goto P
a3:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	e5 = e4 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(e5)
	goto a4
Q:
	bh = bg
	goto R
a0:
	bj = 0
	goto e
a1:
	bi = cX
	goto a2
aZ:
	fj = Fn20127(m, b, 160, cY, l7, 0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto g
S:
	Fn20684(m, aw, b, c1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ax = fp
	goto T
U:
	c3 = 0
	fs = Fn20127(m, b, 124, h, c3, c3)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	return
}
func Fn21058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, bu, c, x, bv, bw, bx, by, am, bz, bA, bB, y, bC, bD, bE int32
	var bF, bG, N, bH, bI, bJ, O, bK, bL, an, bM, d, bN, ao, k, f int32
	var z, P, ap, l, aq, bO, ar, as, bP, bQ, bR, g, r, at, bS, bT int32
	var au, av, aw, ax, ay, az, n, s, Q, t, i, aA, bU, b, R, S int32
	var bV, aB, bW, bX, bY, u, o, T, bZ, b0, A, b1, b2, aC, b3, b4 int32
	var b5, e, U, b6, b7, b8, b9, ca, cb, cc, aD, aE, cd, ce, cf, aF int32
	var cg, ch, ci, cj, ck, aG, cl, cm, cn, co, aH, cp, cq, cr, cs, aI int32
	var ct, cu, cv, cw, aJ, cx, aK, V, cy, cz, cA, cB, cC, B, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, v, h, j, cP, cQ, cR int32
	var cS, cT, cU, C, cV, cW, cX, cY, cZ, aL, c0, aM, aN, c1, c2, aO int32
	var aP, c3, c4, c5, c6, aQ, c7, c8, c9, aR, da, aS, db, aT, W, dc int32
	var dd, de, df, dg, D, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, X, E, du, dv, dw, Y, dx, dy, aU, aV, aW, dz, dA, aX int32
	var aY, F, aZ, a0, G, Z, dB, a1, dC, aa, a2, ab, dD, dE, dF, dG int32
	var a3, dH, dI, dJ, dK, a4, dL, dM, dN, dO, a5, dP, dQ, dR, dS, a6 int32
	var ac, ad, a7, dT, dU, a8, a9, dV, ba, dW, H, dX, dY, bb, dZ, d0 int32
	var bc, bd, d1, d2, d3, be, bf, I, bg, bh, d4, d5, ae, bi, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, p, ek, el, em int32
	var en, eo, ep, bj, af, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, bk, eF, eG, eH, J, eI, eJ, eK, eL, eM, ag, eN int32
	var eO, eP, ah, eQ, eR, ai, eS, q, eT, aj, eU, eV, eW, eX, ak, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, K, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, w int32
	var bl, bm, bn, bo, bp, al, fk, bq, br, bs, bt, fl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bI, cH, cJ, dl, dn, ea, ec, eu, ew, eO, e2, e4, fd, ff
	L = 0
	bl = 0
	bu = m.G0
	c = bu - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = L
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l1
	x = 7
	bv = Fn19928(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		w = x
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, _consts[65]))
	if bx != 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, _consts[72]))
	an = m.T0[bL].(func(*base.Module, int32) int32)(m, 1216)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if an == 0 {
		w = x
		goto e
	}
	d = an
k:
	bN = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 1204
	ao = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	k = l3
v:
	f = k
	al = 0 - base.I64_extend_i32_u(k)
	z = k
w:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch P {
	case 0:
		goto x
	default:
	case 9, 10, 13, 32:
		goto y
	case 34:
		goto z
	case 40:
		goto A
	case 41:
		goto B
	case 42:
		goto C
	case 43:
		goto D
	case 44:
		goto E
	case 45:
		goto F
	case 58:
		goto G
	case 94:
		goto H
	case 123:
		goto I
	case 125:
		goto J
	}
	if base.I32_extend8_s(P) < 0 {
		goto l
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[73]))))
	if bQ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	Fn21128(m, c+60, 9274791, c+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Q = k
	t = 1
	i = 0
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 60
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	b = aA
	R = bU
K:
	S = R & 255
	if 34 < uint32(S) {
		u = R
		goto n
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[74]))))
	aB = i + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[75]))))
	if i != bW {
		goto L
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[76]))))
	u = bY
n:
	o = u & 255
	if 83 <= uint32(o) {
		goto M
	}
	if uint32(o) <= 79 {
		goto N
	}
	if o == 81 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = base.I64_extend_i32_u(t)<<32 - al
	Fn21128(m, bd, 9274916, c+32)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bd
	Fn21129(m, i, c+88)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
f:
	if i != 0 {
		goto P
	}
Q:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bf) < uint32(be) {
		goto R
	}
S:
	d6 = *(*int32)(unsafe.Add(a, _consts[65]))
	if d6 != 0 {
		goto T
	}
U:
	ee = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[ee].(func(*base.Module, int32))(m, d)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if eg != 0 {
		goto g
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < eh {
		goto V
	}
W:
	eB = Fn19928(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB != 0 {
		goto h
	}
	eD = *(*int32)(unsafe.Add(a, _consts[65]))
	if eD != 0 {
		goto X
	}
	eR = *(*int32)(unsafe.Add(a, _consts[72]))
	ai = m.T0[eR].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ai
	if ai == 0 {
		goto o
	}
	q = ai
Y:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l0
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	fl = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fl
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aj
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ak != 0 {
		goto Z
	}
aa:
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if e8 == 0 {
		goto ab
	}
	if K == 0 {
		goto q
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[65]))
	if e9 != 0 {
		goto ac
	}
ad:
	fh = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[fh].(func(*base.Module, int32))(m, K)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
q:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	w = fj
e:
	m.G0 = c + 96
	return w
a:
	return 0
u:
	by = *(*int32)(unsafe.Add(a, _consts[77]))
	am = m.T0[by].(func(*base.Module, int32) int32)(m, 1216)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(bA) <= 1215 {
		goto ae
	}
af:
	bm = *(*int64)(unsafe.Add(a, _consts[79]))
	if bm <= 0 {
		goto i
	}
	bn = base.I64_extend_i32_s(am)
	bo = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if bm-bn <= bo {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
i:
	bB = *(*int32)(unsafe.Add(a, _consts[72]))
	y = m.T0[bB].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if y == 0 {
		w = x
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, _consts[67]))
	bE = m.T0[bD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[68]))
	N = bE + bG
	*(*int32)(unsafe.Add(a, _consts[68])) = N
	bH = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(bH) < uint32(N) {
		goto ah
	}
ai:
	bI = 25704452
	bJ = *(*int32)(unsafe.Add(a, _consts[69]))
	O = bJ + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = O
	bK = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(O) <= uint32(bK) {
		d = y
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = O
	d = y
	goto k
ae:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1216
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[80])) = 1
	bp = *(*int64)(unsafe.Add(a, _consts[83]))
	if bp == 0 {
		goto i
	}
	if bo < bp-bn {
		goto i
	}
	w = x
	goto e
ah:
	*(*int32)(unsafe.Add(a, _consts[81])) = N
	goto ai
d:
	Q = n + f
	t = n
	i = s
	goto m
l:
	r = 1
aj:
	at = int32(*(*int8)(unsafe.Add(a, uint32(r+f))))
	if 0 <= at {
		goto ak
	}
al:
	r = r + 1
	goto aj
c:
	n = 1
	s = g
	goto d
E:
	g = 13
	goto c
G:
	g = 5
	goto c
J:
	g = 8
	goto c
I:
	g = 7
	goto c
B:
	g = 11
	goto c
A:
	g = 10
	goto c
z:
	l = f
am:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if aq != 34 {
		goto an
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if bO != 34 {
		goto ao
	}
	ar = l + 2
ap:
	if aq != 0 {
		l = ar
		goto am
	}
	as = 0
	Fn21128(m, c+60, 8757349, as)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Q = k
	t = 1
	i = as
	goto m
x:
	g = 0
	goto c
H:
	g = 12
	goto c
F:
	g = 6
	goto c
C:
	g = 15
	goto c
D:
	g = 14
	goto c
y:
	ap = 1
	f = f + ap
	al = al - 1
	z = z + ap
	goto w
ao:
	n = l - z + 2
	s = 9
	goto d
an:
	ar = l + 1
	goto ap
aq:
	switch r - 2 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	n = r
	s = 9
	goto d
ak:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[73]))))
	if bS == 0 {
		goto aq
	}
	goto al
as:
	av = 3
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if aw^20302|(ax^84) != 0 {
		goto at
	}
	ay = av
au:
	if (aw^20033|(ax^68))&65535 != 0 {
		goto av
	}
	az = 2
aw:
	n = av
	s = az
	goto d
ar:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if bT == 21071 {
		goto ax
	}
	au = 9
ay:
	n = 2
	s = au
	goto d
ax:
	au = 1
	goto ay
at:
	ay = 9
	goto au
av:
	az = ay
	goto aw
L:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[84]))))
	u = bX
	goto n
M:
	switch o - 105 {
	case 0, 5:
		goto az
	default:
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = b5
aA:
	U = o - 83
	switch U {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	case 4:
		goto aF
	case 5:
		goto aG
	case 6:
		goto aH
	case 7:
		goto aI
	case 8:
		goto aJ
	case 9:
		goto aK
	case 10:
		goto aL
	case 11:
		goto aM
	default:
	case 14:
		goto aN
	case 15:
		goto aO
	case 16:
		goto aP
	case 17:
		goto aQ
	case 18:
		goto aR
	case 19:
		goto aS
	case 20:
		goto aT
	case 21:
		goto aU
	case 22:
		goto aV
	case 23:
		goto aW
	case 24:
		goto aX
	case 25:
		goto aY
	case 26:
		goto aZ
	case 27:
		goto a0
	}
b:
	dS = int32(*(*int8)(unsafe.Add(a, uint32(U)+uint32(_consts[85]))))
	a6 = 12
	ac = b + dS*a6
	ad = ac + a6
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(ac+13))) = uint8(a7)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dU = int32(*(*int8)(unsafe.Add(a, uint32(dT)+uint32(_consts[87]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+dU)+uint32(_consts[76]))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a8)
	b = ad
	R = a8
	goto K
az:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(b) < uint32(bZ) {
		e = T
		goto aA
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(b0) < uint32(b) {
		goto a1
	}
a2:
	Fn21128(m, T, 8424269, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	goto f
a1:
	A = b
a3:
	*(*int32)(unsafe.Add(a, uint32(d))) = A - 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	Fn21129(m, b1, A+4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(b3) < uint32(aC) {
		A = aC
		goto a3
	}
	goto a2
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto b
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	goto b
aY:
	a5 = b - 8
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dQ = Fn21135(m, e, 0, a5, dP)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dQ
	goto b
aX:
	a4 = b - 32
	dL = *(*int32)(unsafe.Add(a, uint32(a4)))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dN = Fn21135(m, e, dL, b-8, dM)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dN
	goto b
aW:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b-8))) = fk
	goto b
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	goto b
aU:
	a3 = b - 8
	dH = *(*int32)(unsafe.Add(a, uint32(a3)))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dJ = Fn21134(m, e, dH, dI)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dJ
	goto b
aT:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = Fn21134(m, e, 0, dE)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dF
	goto b
aS:
	aU = b - 44
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(b-40)))
	if aW == 4 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	Fn21128(m, e, 9274916, c+16)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
a6:
	aX = b - 20
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if F == 0 {
		goto a7
	}
	if F <= 0 {
		goto a8
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b-8)))
	a0 = 0
	G = a0
	Z = a0
a9:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aZ))))
	a1 = (dB - 48) & 255
	if 10 <= uint32(a1) {
		goto ba
	}
	if G < 214748363 {
		goto bb
	}
	aa = G
bc:
	a2 = Z + 1
	if F != a2 {
		G = aa
		Z = a2
		goto a9
	}
	ab = aa
s:
	*(*int32)(unsafe.Add(a, uint32(aY))) = ab
r:
	dD = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dD
	goto b
aR:
	X = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == X {
		Y = X
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if du == 0 {
		Y = E
		goto t
	}
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+21)) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = dw
t:
	dx = Fn21134(m, e, X, Y)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b-8))) = dx
	goto b
aQ:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ds = Fn21134(m, e, 0, dr)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	goto b
aP:
	aR = 0
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = Fn21132(m, e, 9, aR, aR, da)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aT = b - 20
	W = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = W
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+68))
	if dd == 1 {
		goto bd
	}
	Fn21133(m, e, aS, W, c+88)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	D = dg
be:
	if D != 0 {
		goto bf
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	goto b
aO:
	aQ = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c8 = Fn21132(m, e, 9, aQ, aQ, c7)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	goto b
aN:
	v = b - 8
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cP != 0 {
		goto bh
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if cS == 2 {
		goto bi
	}
	C = h
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if cV == 0 {
		goto bk
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C)))
	if cY == 0 {
		goto bl
	}
	c5 = Fn21132(m, e, 2, h, j, 0)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c5
	goto b
aM:
	cO = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b-20))) = cO
	goto b
aL:
	aJ = b - 8
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = b - 44
	V = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = V
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+68))
	if cz == 1 {
		goto bm
	}
	Fn21133(m, e, cx, V, c+88)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	B = cC
bn:
	if B != 0 {
		goto bo
	}
bp:
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cN
	goto b
aK:
	aI = b - 20
	ct = *(*int32)(unsafe.Add(a, uint32(aI)))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cv = Fn21132(m, e, 3, ct, cu, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cv
	goto b
aJ:
	aH = b - 20
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = Fn21132(m, e, 1, cp, cq, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cr
	goto b
aI:
	aG = b - 20
	cl = *(*int32)(unsafe.Add(a, uint32(aG)))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = Fn21132(m, e, 2, cl, cm, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cn
	goto b
aH:
	cj = Fn21131(m, e, 0, b+4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	goto b
aG:
	aF = b - 8
	cg = *(*int32)(unsafe.Add(a, uint32(aF)))
	ch = Fn21131(m, e, cg, b+4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ch
	goto b
aF:
	aD = b - 8
	aE = Fn21131(m, e, 0, b+4)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	ce = Fn21130(m, e, aE)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ce
	goto b
aE:
	cb = Fn21131(m, e, 0, b+4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	goto b
aD:
	ca = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b-20))) = ca
	goto b
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(b-8)))
	b8 = Fn21130(m, e, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b-32))) = b8
	goto b
aB:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b6
	goto b
bm:
	Fn21128(m, e, 9238887, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	B = V
	goto bn
bo:
	cD = *(*int32)(unsafe.Add(a, _consts[65]))
	if cD != 0 {
		goto bq
	}
br:
	cL = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[cL].(func(*base.Module, int32))(m, B)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto bp
bq:
	cE = *(*int32)(unsafe.Add(a, _consts[67]))
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = 25704416
	cI = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = cI - cF
	cJ = 25704452
	cK = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = cK - 1
	goto br
bh:
	Fn21067(m, h)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn21067(m, j)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto b
bi:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(h+36+cT<<2)))
	C = cU
	goto bj
bk:
	Fn21067(m, j)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cX - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	goto b
bl:
	if h != C {
		goto bs
	}
	aL = j
bt:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	aN = aM << 2
	if aN != 0 {
		goto bu
	}
bv:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c3 - 1
	Fn21067(m, C)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	goto b
bs:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h+36+cZ<<2))) = j
	aL = h
	goto bt
bu:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = 2
	aP = c1 + c2<<(uint(aO)%32) + (aM^-1)<<(uint(aO)%32)
	base.MemoryCopy(m, aP, aP+4, aN)
	goto bv
bd:
	Fn21128(m, e, 9238887, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	D = W
	goto be
bf:
	dh = *(*int32)(unsafe.Add(a, _consts[65]))
	if dh != 0 {
		goto bw
	}
bx:
	dp = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[dp].(func(*base.Module, int32))(m, D)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bg
bw:
	di = *(*int32)(unsafe.Add(a, _consts[67]))
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = 25704416
	dm = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = dm - dj
	dn = 25704452
	do = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = do - 1
	goto bx
a4:
	dz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if dz == 1380009294 {
		goto a6
	}
	goto a5
a7:
	ab = 10
	goto s
a8:
	ab = 0
	goto s
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn21128(m, e, 9274830, c)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto r
bb:
	aa = G*10 + a1
	goto bc
N:
	a9 = b + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dV) < uint32(a9) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	if 34 < uint32(o) {
		goto bz
	}
	bc = u
bA:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bc)
	goto f
by:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(dW) < uint32(b) {
		goto bB
	}
bC:
	Fn21128(m, ba, 8424269, 0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ba
	goto f
bB:
	H = b
bD:
	*(*int32)(unsafe.Add(a, uint32(d))) = H - 12
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	Fn21129(m, dX, H+4)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(dZ) < uint32(bb) {
		H = bb
		goto bD
	}
	goto bC
bz:
	bc = u + 31
	goto bA
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = b - 12
	goto f
P:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d3 == 0 {
		k = Q
		goto v
	}
	goto Q
R:
	I = be
	bg = bf
bE:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	if 16 <= uint32(bh) {
		goto bF
	}
	ae = bg
bG:
	bi = I - 12
	if uint32(ae) < uint32(bi) {
		I = bi
		bg = ae
		goto bE
	}
	goto S
bF:
	Fn21129(m, bh, I+4)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = d5
	goto bG
T:
	d7 = *(*int32)(unsafe.Add(a, _consts[67]))
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = 25704416
	eb = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = eb - d8
	ec = 25704452
	ed = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = ed - 1
	goto U
g:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Fn21067(m, eW)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto p
V:
	ei = Fn19928(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 7
	goto g
bJ:
	*(*int64)(unsafe.Add(a, uint32(p))) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l2
	el = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = p
	em = *(*int32)(unsafe.Add(a, uint32(c)+60))
	en = *(*int32)(unsafe.Add(a, uint32(em)+68))
	if en == 1 {
		goto bK
	}
	Fn21133(m, c+60, el, p, c+88)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bj == 0 {
		goto bL
	}
	af = bj
bM:
	eq = *(*int32)(unsafe.Add(a, _consts[65]))
	if eq != 0 {
		goto bN
	}
bO:
	ey = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[ey].(func(*base.Module, int32))(m, af)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
bL:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if eA != 0 {
		goto g
	}
	goto W
bH:
	p = Fn19930(m, 8)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if p != 0 {
		goto bJ
	}
	goto bI
bK:
	Fn21128(m, c+60, 9238887, 0)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	af = p
	goto bM
bN:
	er = *(*int32)(unsafe.Add(a, _consts[67]))
	es = m.T0[er].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = 25704416
	ev = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ev - es
	ew = 25704452
	ex = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = ex - 1
	goto bO
o:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 7
	eU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Fn21067(m, eU)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto o
X:
	eE = *(*int32)(unsafe.Add(a, _consts[77]))
	bk = m.T0[eE].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(eG) <= 23 {
		goto bP
	}
bQ:
	bq = *(*int64)(unsafe.Add(a, _consts[79]))
	if bq <= 0 {
		goto j
	}
	br = base.I64_extend_i32_s(bk)
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	if bq-br <= bs {
		goto bR
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
j:
	eH = *(*int32)(unsafe.Add(a, _consts[72]))
	J = m.T0[eH].(func(*base.Module, int32) int32)(m, bk)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if J == 0 {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[67]))
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, _consts[68]))
	ag = eK + eM
	*(*int32)(unsafe.Add(a, _consts[68])) = ag
	eN = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(eN) < uint32(ag) {
		goto bS
	}
bT:
	eO = 25704452
	eP = *(*int32)(unsafe.Add(a, _consts[69]))
	ah = eP + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = ah
	eQ = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(eQ) < uint32(ah) {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	q = J
	goto Y
bP:
	*(*int32)(unsafe.Add(a, _consts[78])) = 24
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[80])) = 1
	bt = *(*int64)(unsafe.Add(a, _consts[83]))
	if bt == 0 {
		goto j
	}
	if bs < bt-br {
		goto j
	}
	goto h
bS:
	*(*int32)(unsafe.Add(a, _consts[81])) = ag
	goto bT
bU:
	*(*int32)(unsafe.Add(a, _consts[82])) = ah
	goto bV
Z:
	eY = *(*int32)(unsafe.Add(a, _consts[65]))
	if eY != 0 {
		goto bW
	}
bX:
	e6 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[e6].(func(*base.Module, int32))(m, ak)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto aa
bW:
	eZ = *(*int32)(unsafe.Add(a, _consts[67]))
	e0 = m.T0[eZ].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = 25704416
	e3 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = e3 - e0
	e4 = 25704452
	e5 = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = e5 - 1
	goto bX
ab:
	*(*int32)(unsafe.Add(a, uint32(l5))) = K
	goto q
ac:
	fa = *(*int32)(unsafe.Add(a, _consts[67]))
	fb = m.T0[fa].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = 25704416
	fe = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = fe - fb
	ff = 25704452
	fg = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = fg - 1
	goto ad
}
func Fn23177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dJ, t, a5, dK, l, d, dL, dM, dN, dO, dP, o, I, dQ, h, dR int32
	var a6, a7, x, ar, a8, as, a9, dS, at, au, dT, ba, dU, dV, bb, bc int32
	var dW, bd, be, V, dX, dY, dZ, bf, W, bg, bh, y, p, J, d0, i int32
	var d1, bi, bj, z, av, bk, aw, bl, d2, ax, ay, d3, bm, d4, d5, bn int32
	var bo, d6, bp, bq, X, d7, d8, d9, br, Y, bs, bt, A, q, K, ea int32
	var j, eb, bu, bv, B, az, bw, aA, bx, ec, aB, aC, ed, by, ee, ef int32
	var bz, bA, eg, bB, bC, Z, eh, ei, ej, bD, aa, bE, bF, C, r, L int32
	var ek, k, el, bG, bH, D, aD, bI, aE, bJ, em, aF, aG, en, bK, eo int32
	var ep, bL, bM, eq, bN, bO, ab, er, es, et, bP, ac, bQ, bR, E, aH int32
	var eu, ev, ew, b, c, ex, bS, bT, bU, aI, aJ, bV, bW, bX, aK, N int32
	var bY, bZ, b0, ad, O, ey, b1, b2, b3, aL, ae, b4, b5, af, b6, b7 int32
	var b8, aM, F, b9, ca, P, cb, cc, aN, cd, ce, ag, ez, cf, cg, ah int32
	var eA, s, e, f, u, G, ch, eB, eC, eD, eE, eF, ci, aO, eG, eH int32
	var eI, cj, eJ, ck, cl, eK, eL, eM, eN, eO, cm, eP, ai, eQ, cn, aP int32
	var eR, eS, eT, eU, co, aQ, cp, eV, cq, eW, eX, eY, cr, cs, aR, ct int32
	var g, aS, eZ, e0, cu, cv, aj, cw, e1, aT, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, cx, fa, fb, fc, aU, ak, fd, cy, fe, cz, ff, fg, fh, fi int32
	var fj, fk, fl, fm, v, cA, cB, aV, cC, fn, aW, fo, fp, cD, aX, cE int32
	var cF, cG, aY, al, cH, fq, fr, fs, cI, ft, fu, cJ, Q, cK, cL, cM int32
	var cN, am, cO, an, cP, cQ, ao, cR, cS, aZ, H, fv, a0, a1, a2, cT int32
	var fw, fx, fy, fz, cU, fA, fB, fC, cV, fD, fE, fF, fG, fH, fI, fJ int32
	var cW, fK, fL, fM, fN, fO, fP, fQ, cX, fR, fS, fT, fU, fV, fW, cY int32
	var fX, fY, fZ, cZ, n, f0, c0, c1, c2, c3, c4, f1, f2, f3, c5, f4 int32
	var c6, c7, f5, f6, R, f7, f8, f9, c8, c9, da, ga, db, gb, gc, dc int32
	var gd, dd, de, w, df, ge, gf, gg, gh, gi, gj, a3, gk, gl, dg, dh int32
	var gm, gn, gp, gq, gr, gs, di, gt, gu, dj, dk, gv, gw, gx, gy, gz int32
	var gA, dl, gB, gC, gD, gE, gF, dm, gG, gH, dn, do, gI, gJ, gK, gL int32
	var S, T, gM, a4, ap, dp, dq, dr, gN, gO, gP, gQ, gR, gS, gT, ds int32
	var dt, du, gU, gV, gW, dv, gX, dw, dx, gY, gZ, g0, g1, dy, g2, g3 int32
	var g4, dz, dA, dB, g5, g6, g7, dC, g8, dD, dE, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, dF, U int64
	var hG, aq, dG, dH, dI float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eK, eM, eS, eW, e9, ff, fh, fj, fl, fo, fr, fx, fB, fF, fI, fL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fP, fS, fV, fY, f5, f7, gb, gh, gk, gq, gt, gw, gy, gB, gE, gI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gK, gS, gY, g0, g3, g9, hb, hd, hf, hh, hj, hl, hn, hp, hr, ht
	_ = hv
	dJ = m.G0
	t = dJ - 816
	m.G0 = t
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a5 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t)+812)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+808)) = 23951088
	l = t + 812
	d = Fn23125(m, t+72, a5+8)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dM != 1 {
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dN != 0 {
		goto b
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if dO != 1 {
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	if dP&1 != 0 {
		goto b
	}
	o = d + 520
	I = 0
	dQ = m.G0
	h = dQ - 48
	m.G0 = h
	dR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if a6 < I {
		goto G
	}
	a7 = a6 >> 5
H:
	if a7 == 0 {
		y = I
		goto c
	}
	x = 0
	ar = I
	a8 = I
	as = I
	a9 = I
I:
	if x != 0 {
		goto J
	}
	dW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if bd < 0 {
		goto K
	}
	be = bd >> 5
L:
	if be <= 0 {
		y = ar
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = as
	hy = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hz
	Fn23561(m, h+32, h, o, l)
	a = m.M
	V = 0
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	if V < dX {
		y = V
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h)+40))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+32))
	W = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if 0 <= W {
		goto o
	}
	bg = 5
	if uint32(W+bg) < uint32(bg) {
		goto o
	}
	bh = W + 15
	if 9 < uint32(bh) {
		goto p
	}
	if int32(1)<<(uint(bh)%32)&993 == 0 {
		goto p
	}
	y = 1
c:
	m.G0 = h + 48
	if y != 0 {
		goto b
	}
	p = d + 648
	J = 0
	d0 = m.G0
	i = d0 - 48
	m.G0 = i
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if bi < J {
		goto M
	}
	bj = bi >> 5
N:
	if bj == 0 {
		A = J
		goto d
	}
	z = 0
	av = J
	bk = J
	aw = J
	bl = J
O:
	if z != 0 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bp = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if bp < 0 {
		goto Q
	}
	bq = bp >> 5
R:
	if bq <= 0 {
		A = av
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aw
	hA = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = hB
	Fn23561(m, i+32, i, p, l)
	a = m.M
	X = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if X < d7 {
		A = X
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	br = *(*int32)(unsafe.Add(a, uint32(i)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if 0 <= Y {
		goto q
	}
	bs = 5
	if uint32(Y+bs) < uint32(bs) {
		goto q
	}
	bt = Y + 15
	if 9 < uint32(bt) {
		goto r
	}
	if int32(1)<<(uint(bt)%32)&993 == 0 {
		goto r
	}
	A = 1
d:
	m.G0 = i + 48
	if A != 0 {
		goto b
	}
	q = d + 172
	K = 0
	ea = m.G0
	j = ea - 48
	m.G0 = j
	eb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if bu < K {
		goto S
	}
	bv = bu >> 5
T:
	if bv == 0 {
		C = K
		goto e
	}
	B = 0
	az = K
	bw = K
	aA = K
	bx = K
U:
	if B != 0 {
		goto V
	}
	eg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if bB < 0 {
		goto W
	}
	bC = bB >> 5
X:
	if bC <= 0 {
		C = az
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aA
	hC = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hD
	Fn23561(m, j+32, j, q, l)
	a = m.M
	Z = 0
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z < eh {
		C = Z
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(j)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if 0 <= aa {
		goto s
	}
	bE = 5
	if uint32(aa+bE) < uint32(bE) {
		goto s
	}
	bF = aa + 15
	if 9 < uint32(bF) {
		goto t
	}
	if int32(1)<<(uint(bF)%32)&993 == 0 {
		goto t
	}
	C = 1
e:
	m.G0 = j + 48
	if C != 0 {
		goto b
	}
	r = d + 300
	L = 0
	ek = m.G0
	k = ek - 48
	m.G0 = k
	el = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if bG < L {
		goto Y
	}
	bH = bG >> 5
Z:
	if bH == 0 {
		E = L
		goto f
	}
	D = 0
	aD = L
	bI = L
	aE = L
	bJ = L
aa:
	if D != 0 {
		goto ab
	}
	eq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if bN < 0 {
		goto ac
	}
	bO = bN >> 5
ad:
	if bO <= 0 {
		E = aD
		goto f
	}
j:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bJ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bI
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aE
	hE = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = hF
	Fn23561(m, k+32, k, r, l)
	a = m.M
	ab = 0
	er = *(*int32)(unsafe.Add(a, uint32(l)))
	if ab < er {
		E = ab
		goto f
	}
	es = *(*int32)(unsafe.Add(a, uint32(k)+40))
	et = *(*int32)(unsafe.Add(a, uint32(k)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if 0 <= ac {
		goto u
	}
	bQ = 5
	if uint32(ac+bQ) < uint32(bQ) {
		goto u
	}
	bR = ac + 15
	if 9 < uint32(bR) {
		goto v
	}
	if int32(1)<<(uint(bR)%32)&993 == 0 {
		goto v
	}
	E = 1
f:
	m.G0 = k + 48
	if E == 0 {
		goto ae
	}
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eu = *(*int32)(unsafe.Add(a, uint32(aH)+3476))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(aH)+3460))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ev
	hG = *(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(a, uint32(d)+712)) = hG
ae:
	ew = m.G0
	b = ew - 2896
	m.G0 = b
	c = t + 8
	ex = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ex)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bU = 100
	if bT < bU {
		goto af
	}
	aI = bU
ag:
	if aI < bS {
		goto ah
	}
	aJ = aI
ai:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(d)+728))
	bX = 100
	if bW < bX {
		goto aj
	}
	aK = bX
ak:
	if aK < bV {
		goto al
	}
	N = aK
am:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b0 = 100
	if bZ < b0 {
		goto an
	}
	ad = b0
ao:
	dF = *(*int64)(unsafe.Add(a, uint32(d)+364))
	O = Fn26707(m, b+2832, d+372)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	b3 = 100
	if b2 < b3 {
		goto ap
	}
	aL = b3
aq:
	if aL < b1 {
		goto ar
	}
	ae = aL
as:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	b5 = 100
	if b4 < b5 {
		goto at
	}
	af = b5
au:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	b8 = 100
	if b7 < b8 {
		goto av
	}
	aM = b8
aw:
	if aM < b6 {
		goto ax
	}
	F = aM
ay:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ca = 100
	if b9 < ca {
		goto az
	}
	P = ca
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+96))
	cc = 100
	if cb < cc {
		goto aB
	}
	aN = cc
aC:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ce = 100
	if cd < ce {
		goto aD
	}
	ag = ce
aE:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cg = 100
	if cf < cg {
		goto aF
	}
	ah = cg
aG:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2828)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+2826)) = uint8(s)
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2764)) = uint16(e)
	f = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+2700)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2696)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+2636)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2632)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+2572)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2568)) = f
	u = 23912400
	*(*int32)(unsafe.Add(a, uint32(b)+2564)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+2562)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+2500)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+2436)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2432)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+2372)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+2308)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2300)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+2298)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+2236)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+2172)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+2108)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+2044)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+2040)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2036)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+2034)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+1972)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1968)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1908)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1844)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1840)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1780)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1772)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1770)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+1708)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1704)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1644)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1640)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1580)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1576)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1506)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+1444)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1380)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1316)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1252)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1242)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+1180)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1116)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+1052)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+988)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+978)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+916)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+852)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+788)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+724)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = 23912544
	*(*uint8)(unsafe.Add(a, uint32(b)+710)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+648)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+584)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+520)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+456)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = u
	G = b + 712
	ch = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ch == 0 {
		goto aH
	}
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+710)) = uint8(eD)
	Fn23752(m, G, ch, d, l)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if eF != 0 {
		goto aI
	}
	ci = G
aJ:
	aO = ci
aK:
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+16))
	m.T0[eH].(func(*base.Module, int32, int32, int32))(m, b+384, aO, 256)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cj = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if ck < cj {
		goto aL
	}
	cl = ck >> 5
aM:
	eK = Fn26753(m, c, b+384, cj, cl)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = Fn26714(m, b+384)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(d)+712))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	eP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+388)) = uint16(eP)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 24309316
	if aJ != N {
		goto aN
	}
	ai = 0
aO:
	if -1 != ag {
		goto aP
	}
	if base.F64_eq(aq, float64(0)) != 0 {
		v = 0
		goto k
	}
	if P < 0 {
		goto n
	}
	dG = base.F64_add(aq, aq)
	if base.F64_le(dG, float64(1)) == 0 {
		goto n
	}
	aR = 0
	dH = dG
aQ:
	ct = base.B2i32(P <= aR)
	if ct == 0 {
		goto aR
	}
aS:
	if ct == 0 {
		goto n
	}
	v = 0
k:
	cA = 1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if aV < 0 {
		goto aT
	}
	cC = aV >> 5
aU:
	if cC+v < ae {
		goto w
	}
	cF = aV
	cG = cB
aV:
	if bY&cA != 0 {
		goto aW
	}
	aY = 1
aX:
	al = 0 - v
	if al < F {
		goto aY
	}
	cJ = cF
	Q = v
	cK = cG
aZ:
	cL = base.I32_extend16_s(cJ)
	if cL < 0 {
		goto a0
	}
	cM = cL >> 5
a1:
	cN = cM + Q
	if cN < aY {
		goto a2
	}
	am = cN
a3:
	if af != 100 {
		goto a4
	}
	an = am
a5:
	if P != 100 {
		goto a6
	}
	ao = Q
a7:
	if ao < an {
		goto a8
	}
a9:
	if -1 == ah {
		goto x
	}
	fR = 69
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fR)
	fS = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if eA&1 != 0 {
		goto ba
	}
bb:
	if ah <= 0 {
		goto x
	}
	cY = ah
bc:
	fX = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fX)
	fY = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cZ = cY - 1
	if cZ != 0 {
		cY = cZ
		goto bc
	}
x:
	if cm < 0 {
		goto bd
	}
	n = cm >> 5
be:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if c1 != 0 {
		goto bf
	}
	c2 = G
bg:
	c3 = 0
	if c1 != 0 {
		goto bh
	}
	c4 = 264
bi:
	f1 = *(*int32)(unsafe.Add(a, uint32(b+448+c4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	m.T0[f2].(func(*base.Module, int32, int32, int32))(m, b+320, c2, c3)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	c5 = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+324)))
	if c6 < c5 {
		goto bj
	}
	c7 = c6 >> 5
bk:
	f5 = Fn26753(m, c, b+320, c5, c7)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if c0 < 0 {
		goto bl
	}
	R = c0 >> 5
bm:
	f7 = Fn26714(m, b+320)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if ad <= 0 {
		a4 = R
		ap = n
		goto y
	}
	if base.I32_wrap_i64(dF)&1 != 0 {
		a4 = R
		ap = n
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if c8 < 0 {
		goto bn
	}
	c9 = c8 >> 5
bo:
	if c9 < ad {
		goto bp
	}
	w = R
bq:
	switch base.I32_wrap_i64(int64(uint64(dF) >> 32)) {
	case 0:
		goto br
	case 1:
		goto bs
	case 2:
		goto bt
	case 3:
		goto bu
	default:
		S = w
		T = n
	}
l:
	gM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < gM {
		goto z
	}
	a4 = S
	ap = T
y:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if dp != 0 {
		goto bv
	}
	dq = G
bw:
	if dp != 0 {
		goto bx
	}
	dr = 264
by:
	gN = *(*int32)(unsafe.Add(a, uint32(b+448+dr)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+28))
	gP = m.T0[gO].(func(*base.Module, int32) int32)(m, dq)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if gP == 0 {
		goto z
	}
	gR = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(gR)
	gS = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if ds != 0 {
		goto bz
	}
	dt = G
bA:
	if ds != 0 {
		goto bB
	}
	du = 264
bC:
	gU = *(*int32)(unsafe.Add(a, uint32(b+448+du)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+16))
	m.T0[gV].(func(*base.Module, int32, int32, int32))(m, b+320, dt, 768)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dv = 0
	gX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dw = int32(*(*int16)(unsafe.Add(a, uint32(b)+324)))
	if dw < dv {
		goto bD
	}
	dx = dw >> 5
bE:
	gY = Fn26753(m, c, b+320, dv, dx)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = Fn26714(m, b+320)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dy = Fn26707(m, b+320, c)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = Fn26753(m, c, dy, ap, a4-ap)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2828)))
	if dz != 0 {
		goto bF
	}
	dA = G
bG:
	if dz != 0 {
		goto bH
	}
	dB = 264
bI:
	g5 = *(*int32)(unsafe.Add(a, uint32(b+448+dB)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+16))
	m.T0[g6].(func(*base.Module, int32, int32, int32))(m, b+256, dA, 512)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dC = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dD = int32(*(*int16)(unsafe.Add(a, uint32(b)+260)))
	if dD < dC {
		goto bJ
	}
	dE = dD >> 5
bK:
	g9 = Fn26753(m, c, b+256, dC, dE)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = Fn26714(m, b+256)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = Fn26714(m, dy)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
z:
	hf = Fn26714(m, b+384)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = Fn23117(m, G)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 23912400
	hj = Fn26714(m, b+644)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = Fn26714(m, b+580)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = Fn26714(m, b+516)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = Fn26714(m, b+452)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = Fn26714(m, O)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	m.G0 = b + 2896
	ht = Fn26722(m, l1, t+8)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = Fn26714(m, t+8)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	Fn23116(m, d)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
bL:
	m.G0 = t + 816
	return l1
F:
	Fn26696(m, l1)
	a = m.M
	dK = m.ExcPending
	if dK == 0 {
		goto bL
	}
a:
	return 0
G:
	a7 = dR
	goto H
bM:
	y = V
	goto c
J:
	switch as {
	case 0:
	default:
		goto g
	case 2:
		goto bN
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if bb < 0 {
		goto bO
	}
	bc = bb >> 5
bP:
	if x < bc {
		goto g
	}
	y = ar
	goto c
bN:
	dS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if at < 0 {
		goto bQ
	}
	au = at >> 5
bR:
	if uint32(au) <= uint32(x) {
		goto g
	}
	if x != au-1 {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if at&2 != 0 {
		goto bS
	}
	ba = dT
bT:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1+ba))))
	if dU != 39 {
		goto g
	}
	y = 0
	goto c
bQ:
	au = dS
	goto bR
bS:
	ba = d + 526
	goto bT
bO:
	bc = dV
	goto bP
K:
	be = dW
	goto L
o:
	if 0 <= bf {
		x = bf
		ar = V
		a8 = W
		as = dY
		a9 = dZ
		goto I
	}
	goto bM
p:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bj = d1
	goto N
bU:
	A = X
	goto d
P:
	switch aw {
	case 0:
	default:
		goto h
	case 2:
		goto bV
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if bn < 0 {
		goto bW
	}
	bo = bn >> 5
bX:
	if z < bo {
		goto h
	}
	A = av
	goto d
bV:
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if ax < 0 {
		goto bY
	}
	ay = ax >> 5
bZ:
	if uint32(ay) <= uint32(z) {
		goto h
	}
	if z != ay-1 {
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax&2 != 0 {
		goto b0
	}
	bm = d3
b1:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1+bm))))
	if d4 != 39 {
		goto h
	}
	A = 0
	goto d
bY:
	ay = d2
	goto bZ
b0:
	bm = d + 654
	goto b1
bW:
	bo = d5
	goto bX
Q:
	bq = d6
	goto R
q:
	if 0 <= br {
		z = br
		av = X
		bk = Y
		aw = d8
		bl = d9
		goto O
	}
	goto bU
r:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bv = eb
	goto T
b2:
	C = Z
	goto e
V:
	switch aA {
	case 0:
	default:
		goto i
	case 2:
		goto b3
	}
	ef = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bz = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if bz < 0 {
		goto b4
	}
	bA = bz >> 5
b5:
	if B < bA {
		goto i
	}
	C = az
	goto e
b3:
	ec = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if aB < 0 {
		goto b6
	}
	aC = aB >> 5
b7:
	if uint32(aC) <= uint32(B) {
		goto i
	}
	if B != aC-1 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB&2 != 0 {
		goto b8
	}
	by = ed
b9:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1+by))))
	if ee != 39 {
		goto i
	}
	C = 0
	goto e
b6:
	aC = ec
	goto b7
b8:
	by = d + 178
	goto b9
b4:
	bA = ef
	goto b5
W:
	bC = eg
	goto X
s:
	if 0 <= bD {
		B = bD
		az = Z
		bw = aa
		aA = ei
		bx = ej
		goto U
	}
	goto b2
t:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bH = el
	goto Z
ca:
	E = ab
	goto f
ab:
	switch aE {
	case 0:
	default:
		goto j
	case 2:
		goto cb
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if bL < 0 {
		goto cc
	}
	bM = bL >> 5
cd:
	if D < bM {
		goto j
	}
	E = aD
	goto f
cb:
	em = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if aF < 0 {
		goto ce
	}
	aG = aF >> 5
cf:
	if uint32(aG) <= uint32(D) {
		goto j
	}
	if D != aG-1 {
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aF&2 != 0 {
		goto cg
	}
	bK = en
ch:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1+bK))))
	if eo != 39 {
		goto j
	}
	E = 0
	goto f
ce:
	aG = em
	goto cf
cg:
	bK = d + 306
	goto ch
cc:
	bM = ep
	goto cd
ac:
	bO = eq
	goto ad
u:
	if 0 <= bP {
		D = bP
		aD = ab
		bI = ac
		aE = es
		bJ = et
		goto aa
	}
	goto ca
v:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aI = bT
	goto ag
ah:
	aJ = bS
	goto ai
aj:
	aK = bW
	goto ak
al:
	N = bV
	goto am
an:
	ad = bZ
	goto ao
ap:
	aL = b2
	goto aq
ar:
	ae = b1
	goto as
at:
	af = b4
	goto au
av:
	aM = b7
	goto aw
ax:
	F = b6
	goto ay
az:
	P = b9
	goto aA
aB:
	aN = cb
	goto aC
aD:
	ag = cd
	goto aE
aF:
	ah = cf
	goto aG
aH:
	Fn23751(m, b+448, d, l)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2828)) = uint8(eC)
	aO = b + 448
	goto aK
aI:
	ci = b + 448
	goto aJ
aL:
	cl = eJ
	goto aM
aN:
	ai = aJ
	goto aO
aP:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	cn = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if cn < 0 {
		goto ci
	}
	aP = cn >> 5
cj:
	if aP < aN {
		goto A
	}
	cp = aP
ck:
	if ag <= cp {
		goto cl
	}
cm:
	eV = 35
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(eV)
	cq = 0
	eW = Fn26695(m, b+384, b+320, cq, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+392))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if cr < 0 {
		goto cn
	}
	cs = cr >> 5
co:
	if cs < ag {
		goto cm
	}
	v = cq
	goto k
ci:
	aP = eQ
	goto cj
A:
	eR = 64
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(eR)
	eS = Fn26695(m, b+384, b+320, 0, 1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+392))
	co = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if co < 0 {
		goto cp
	}
	aQ = co >> 5
cq:
	if aQ < aN {
		goto A
	}
	cp = aQ
	goto ck
cp:
	aQ = eU
	goto cq
cl:
	v = 0
	goto k
cn:
	cs = eY
	goto co
n:
	g = b + 320
	U = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = U
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(aS)
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aS)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = U
	*(*uint16)(unsafe.Add(a, uint32(g)+56)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23910404
	Fn23633(m, g, aq)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	Fn23638(m, g)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cu < cv {
		goto cr
	}
	aj = cv
cs:
	cw = 0 - aj
	e1 = m.G0
	aT = e1 - 16
	m.G0 = aT
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e2 == 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e4 = Fn25788(m, e3, cw, b+328)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	e6 = Fn25788(m, e5, cw, b+352)
	a = m.M
	if (e4|e6)&255 != 0 {
		goto B
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e9 = Fn25788(m, e7, e8, aT+12)
	a = m.M
B:
	m.G0 = aT + 16
	cx = ae - aj
	fa = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if fa < cx {
		goto ct
	}
cu:
	Fn23641(m, b+256, g)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+260)))
	if aU < 0 {
		goto cv
	}
	ak = aU >> 5
cw:
	if ak == 0 {
		goto C
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aU&2 != 0 {
		goto cx
	}
	cy = fd
cy:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if fe != 45 {
		goto C
	}
	cz = 1
	ff = Fn26753(m, b+384, b+256, cz, ak-cz)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
cz:
	fj = Fn26714(m, b+256)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = Fn23597(m, g)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	v = aj
	goto k
aR:
	dI = base.F64_mul(dH, float64(10))
	if base.F64_le(dI, float64(1)) != 0 {
		aR = aR + 1
		dH = dI
		goto aQ
	}
	goto aS
cr:
	aj = cu
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cx
	goto cu
C:
	fh = Fn26753(m, b+384, b+256, 0, ak)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto cz
cv:
	ak = fc
	goto cw
cx:
	cy = b + 262
	goto cy
aT:
	cC = cB
	goto aU
w:
	fn = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fn)
	aW = 0
	fo = Fn26711(m, b+384, aW, aW, b+320, aW, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if aX < 0 {
		goto cA
	}
	cE = aX >> 5
cB:
	if cE+v < ae {
		goto w
	}
	cF = aX
	cG = cD
	goto aV
cA:
	cE = cD
	goto cB
aW:
	aY = N + ai + cA
	goto aX
aY:
	cH = al
cC:
	fq = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fq)
	fr = Fn26695(m, b+384, b+320, 0, 1)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cI = cH + 1
	if cI < F {
		cH = cI
		goto cC
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+392))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+388)))
	cJ = fu
	Q = 0 - F
	cK = ft
	goto aZ
a0:
	cM = cK
	goto a1
a2:
	am = aY
	goto a3
a4:
	if am < af {
		goto cD
	}
	cO = am
cE:
	an = cO
	goto a5
cD:
	cO = af
	goto cE
a6:
	cP = 0 - P
	if cP < Q {
		goto cF
	}
	cQ = Q
cG:
	ao = cQ
	goto a7
cF:
	cQ = cP
	goto cG
a8:
	cR = 0
	if F < al {
		goto cH
	}
	cS = al
cI:
	aZ = v + cS - F - an
	H = an - 1
cJ:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+392))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(b)+388)))
	if a0 < 0 {
		goto cK
	}
	a1 = a0 >> 5
cL:
	a2 = a1 + aZ
	cT = 0
	if base.B2i32(cT <= a2)&base.B2i32(a2 < a1) == cT {
		goto cM
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if a0&2 != 0 {
		goto cN
	}
	cU = fz
cO:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1+cU))))
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fA)
	fB = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
cP:
	cV = 0
	if base.B2i32(H == cV)&(base.B2i32(ao < cR)|ez) == cV {
		goto D
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	if fD == 1 {
		goto cQ
	}
	fH = 46
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fH)
	fI = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
D:
	if bY&1 == 0 {
		goto m
	}
	cW = H + (cR - ai)
	if H+1 < 2 {
		goto E
	}
	if cW != 0 {
		goto E
	}
	fK = 44
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fK)
	fL = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
E:
	if H <= ai {
		goto m
	}
	if N <= 0 {
		goto m
	}
	fN = base.I32_rem_u_s(cW, N)
	if fN != 0 {
		goto m
	}
	fO = 44
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fO)
	fP = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
m:
	cX = 1
	if ao < H {
		aZ = aZ + cX
		H = H - cX
		goto cJ
	}
	goto a9
cH:
	cS = F
	goto cI
cK:
	a1 = fv
	goto cL
cM:
	fw = 35
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fw)
	fx = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto cP
cN:
	cU = b + 390
	goto cO
cQ:
	fE = 164
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fE)
	fF = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto D
ba:
	fU = 43
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(fU)
	fV = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto bb
bd:
	n = eO
	goto be
bf:
	c2 = b + 448
	goto bg
bh:
	c4 = c3
	goto bi
bj:
	c7 = f4
	goto bk
bl:
	R = f0
	goto bm
bn:
	c9 = f9
	goto bo
bp:
	da = R
cR:
	ga = 35
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(ga)
	db = 0
	gb = Fn26711(m, c, n, db, b+320, db, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dc = da + 1
	gd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dd = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if dd < 0 {
		goto cS
	}
	de = dd >> 5
cT:
	if de < ad {
		da = dc
		goto cR
	}
	w = dc
	goto bq
cS:
	de = gd
	goto cT
bu:
	gD = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(gD)
	gE = Fn26695(m, c, b+320, 0, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	dm = Fn26707(m, b, O)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if dn < 0 {
		goto cU
	}
	do = dn >> 5
cV:
	gI = Fn23885(m, dm, c, do)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	gK = Fn26714(m, dm)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	S = w
	T = n
	goto l
bt:
	dk = Fn26707(m, b - -64, O)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = Fn23885(m, dk, c, w)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = Fn26714(m, dk)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(gA)
	dl = 0
	gB = Fn26711(m, c, w, dl, b+320, dl, 1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	S = w
	T = n
	goto l
bs:
	dh = Fn26707(m, b+128, O)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = Fn23885(m, dh, c, n)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = Fn26714(m, dh)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(gs)
	di = 0
	gt = Fn26711(m, c, n, di, b+320, di, 1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dj = gn + 1
	S = dj + w
	T = dj + n
	goto l
br:
	df = Fn26707(m, b+192, O)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = Fn23885(m, df, c, 0)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = Fn26714(m, df)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(gj)
	a3 = 0
	gk = Fn26711(m, c, a3, a3, b+320, a3, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dg = gf + 1
	S = dg + w
	T = dg + n
	goto l
cU:
	do = gH
	goto cV
bv:
	dq = b + 448
	goto bw
bx:
	dr = 0
	goto by
bz:
	dt = b + 448
	goto bA
bB:
	du = 0
	goto bC
bD:
	dx = gX
	goto bE
bF:
	dA = b + 448
	goto bG
bH:
	dB = 0
	goto bI
bJ:
	dE = g8
	goto bK
}
func Fn24464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var eA, c, eB, eC, eD, bT, eE, eF, eG, eH, eI, eJ, bU, eK, eL, eM int32
	var eN, eO, eP, aM, aN, eQ, aO, bV, bW, bX, eR, z, eS, bY, eT, bZ int32
	var aP, eU, eV, i, aQ, b0, aR, l, aS, b1, aT, h, A, ak, eW, eX int32
	var b2, b3, aU, H, aV, eY, eZ, aW, b4, T, U, e0, e1, al, e2, e3 int32
	var b5, b6, b7, am, b8, an, V, e4, e, e5, W, b9, ao, ca, cb, cc int32
	var cd, ce, aX, aY, cf, cg, ch, ci, B, cj, aZ, e6, X, ap, ck, e7 int32
	var e8, cl, cm, e9, fa, cn, fb, aq, ar, a0, co, a1, as, at, au, cp int32
	var fc, fd, cq, cr, cs, fe, ff, ct, cu, av, cv, cw, cx, fg, fh, fi int32
	var fj, cy, fk, fl, fm, fn, fo, fp, fq, cz, fr, cA, fs, ft, fu, fv int32
	var fw, fx, aw, cB, cC, fy, cD, fz, cE, a2, fA, a3, cF, fB, cG, fC int32
	var ax, Y, cH, cI, fD, cJ, fE, cK, a4, fF, a5, cL, fG, cM, fH, ay int32
	var a6, fI, cN, fJ, fK, fL, fM, cO, fN, cP, fO, fP, fQ, fR, cQ, fS int32
	var a7, cR, fT, cS, fU, az, fV, fW, fX, n, I, fY, C, d, a8, fZ int32
	var aA, f0, f1, f2, f3, a9, cT, ba, cU, cV, cW, f4, f5, f6, f7, bb int32
	var f8, f9, aB, ga, gb, b, gc, gd, cX, bc, o, aC, ge, bd, be, gf int32
	var bf, cY, p, cZ, c0, c1, D, Z, c2, gg, gh, gi, gj, c3, c4, f int32
	var gk, gl, gm, gn, bg, bh, c5, gp, gq, gr, c6, gs, gt, c7, gu, gv int32
	var gw, c8, aD, gx, c9, gy, da, bi, gz, gA, gB, gC, bj, bk, gD, gE int32
	var gF, gG, bl, db, dc, dd, gH, gI, gJ, gK, g, q, J, u, gL, bm int32
	var gM, de, df, K, dg, gN, aE, v, dh, gO, di, dj, aa, gP, dk, aF int32
	var dl, dm, w, gQ, aG, ab, gR, dn, gS, bn, do, dp, bo, dq, dr, gT int32
	var bp, aH, ds, dt, bq, du, L, gU, dv, br, gV, ac, gW, bs, bt, dw int32
	var dx, bu, dy, bv, dz, dA, dB, dC, dD, ad, dE, dF, gX, gY, dG, gZ int32
	var dH, dI, g0, g1, g2, g3, dJ, g4, dK, dL, g5, g6, g7, g8, r, j int32
	var aI, bw, bx, g9, dM, dN, ha, by, bz, hb, bA, dO, s, dP, dQ, dR int32
	var E, bB, dS, hc, hd, he, hf, N, ae, dT, bC, dU, dV, hg, bD, bE int32
	var hh, bF, dW, t, dX, dY, dZ, F, af, d0, hi, hj, aJ, hk, d1, d2 int32
	var hl, hm, d3, hn, ho, bG, d4, hp, hq, hr, hs, d5, ht, d6, d7, d8 int32
	var d9, ea, hu, hv, x, eb, hw, O, hx, hy, hz, hA, hB, ec, bH, bI int32
	var ed, ee, ef, hC, hD, bJ, hE, hF, hG, hH, aK, hI, eg, hJ, eh, bK int32
	var hK, hL, hM, hN, bL, bM, hO, hP, hQ, hR, bN, ei, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, h1, ej, ek, h2, h3, h4, k, h5, h6, bO, h7 int32
	var h8, el int32
	var y, em, h9, en, ag, P, eo, ia, ep, ah, Q, bP, eq, er, es, R int64
	var et, eu, aL, ev, bQ, ew, ex, ey, G, bR, S, ai, aj, ib, ic, bS int64
	var ez, id, ie int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eG, eM, fc, fe, fm, fs, fu, gJ, g0, g7, hl, hn, hp, hr, hu, hS
	_, _, _, _, _, _, _ = hU, hW, hY, h0, h2, h5, h7
	eA = m.G0
	c = eA - 192
	m.G0 = c
	eB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eB <= 0 {
		goto Q
	}
	el = c
R:
	m.G0 = el + 192
	return
Q:
	eC = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(eC)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 24309316
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if uint32(eD) < 32 {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(bT)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bT, l2, c+128, l6)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eI <= 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8417319
	bO = c
S:
	h7 = Fn26714(m, bO+128)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	el = bO
	goto R
x:
	eJ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(eJ)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 24309316
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bU)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	eM = m.T0[eL].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, l3, c - -64, l6)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < eO {
		goto T
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if aM < 0 {
		goto U
	}
	aN = aM >> 5
V:
	if aN < 2 {
		goto q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aM&2 != 0 {
		goto W
	}
	aO = eQ
X:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if uint32((bV-4371)&65535) <= 65516 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8903061
	*(*int32)(unsafe.Add(a, uint32(l6))) = 16
	k = c
b:
	h5 = Fn26714(m, k - -64)
	a = m.M
	h6 = m.ExcPending
	if h6 == 0 {
		bO = k
		goto S
	}
a:
	return
T:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8756794
	k = c
	goto b
q:
	if l1 != 15 {
		goto aa
	}
ab:
	an = c - -64
	V = 0
	bP = 0
	e4 = m.G0
	e = e4 - 400
	m.G0 = e
	e5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if V < e5 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	if W <= 0 {
		goto i
	}
	if W != 1 {
		goto ac
	}
	cf = V
	cg = V
ad:
	es = *(*int64)(unsafe.Add(a, uint32(l0+200+cf<<3)))
	ch = base.I32_wrap_i64(es)
	if uint32(ch-1174405120) < 3221225472 {
		goto ae
	}
	ci = base.B2i32(ch&768 == 0)
af:
	B = cg + ci
ag:
	if B != 0 {
		goto ah
	}
	cu = W
	ey = bP
ai:
	av = l0 + 200
	cv = cu
	G = ey
aj:
	bR = *(*int64)(unsafe.Add(a, uint32(av)))
	S = bR & -49153
	cw = base.I32_wrap_i64(S)
	if uint32(cw-1174405120) <= 3221225471 {
		goto ak
	}
	switch int32(uint32(cw)>>8) & 3 {
	case 0:
		goto y
	default:
		ai = S
		aj = G
	case 2:
		goto z
	}
j:
	*(*int64)(unsafe.Add(a, uint32(av))) = ai
	cx = cv - 1
	if cx != 0 {
		av = av + 8
		cv = cx
		G = aj
		goto aj
	}
i:
	m.G0 = e + 400
	fg = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < fg {
		k = c
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 32 <= uint32(fi) {
		goto al
	}
am:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if fw != 0 {
		goto an
	}
	aw = c + 128
	cB = 0
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if cC&1 != 0 {
		goto ao
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+4)))
	if cD&1 != 0 {
		ax = cB
		goto r
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cE = base.I32_extend16_s(cC)
	if cE < 0 {
		goto ap
	}
	a2 = cE >> 5
aq:
	fA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	a3 = base.I32_extend16_s(cD)
	if a3 < 0 {
		goto ar
	}
	cF = a3 >> 5
as:
	if a2 != cF {
		ax = cB
		goto r
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if a3&2 != 0 {
		goto at
	}
	cG = fB
au:
	fC = Fn26726(m, l2, cG, a2)
	a = m.M
	ax = base.B2i32(fC != 0)
r:
	if (ax^-1)&1 == 0 {
		goto av
	}
aw:
	a6 = -1
	fI = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < fI {
		n = a6
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+44))
	fL = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, cN, l2, l6)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL == 0 {
		n = a6
		goto k
	}
	cO = 1
	fN = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < fN {
		az = cO
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(cP)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+44))
	fQ = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, cP, l3, l6)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		az = cO
		goto s
	}
	cQ = 0
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if a7 < cQ {
		goto ax
	}
	cR = a7 >> 5
ay:
	if cR == 0 {
		az = cQ
		goto s
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if a7&2 != 0 {
		goto az
	}
	cS = fT
aA:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	az = base.B2i32(uint32((fU+21504)&65535) < 11172)
s:
	if az != 0 {
		n = a6
		goto k
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	fW = Fn24466(m, l0, l2, l3, l0+200, fV, -1, l6)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	n = fW
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if fY != 0 {
		ej = n
		ek = I
		goto A
	}
	C = c + 128
	d = c - -64
	a8 = l0 + 200
	fZ = m.G0
	aA = fZ - 256
	m.G0 = aA
	f0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < f0 {
		aB = n
		goto t
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f2 = Fn24448(m, f1, C, d, aA)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if f2 != I {
		goto B
	}
	if I <= 0 {
		aB = n
		goto t
	}
	a9 = aA
	cT = I
	ba = a8
aB:
	ib = *(*int64)(unsafe.Add(a, uint32(ba)))
	ic = *(*int64)(unsafe.Add(a, uint32(a9)))
	if ib != ic {
		goto B
	}
	cU = 8
	cV = cT - 1
	if cV != 0 {
		a9 = a9 + cU
		cT = cV
		ba = ba + cU
		goto aB
	}
	aB = n
t:
	Fn24467(m, l0, C, d, a8, I, aB, l6)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = m.G0
	b = gb - 896
	m.G0 = b
	gc = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gc {
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cX = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if cX < 0 {
		goto aC
	}
	bc = cX >> 5
aD:
	if bc == 0 {
		goto l
	}
	o = bc
aE:
	aC = o - 1
	ge = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if bd < 0 {
		goto aF
	}
	be = bd >> 5
aG:
	if uint32(be) <= uint32(aC) {
		D = 65535
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bd&2 != 0 {
		goto aH
	}
	bf = gf
aI:
	cY = bf + aC<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	if p&63488 != 55296 {
		D = p
		goto d
	}
	if p&1024 == 0 {
		goto aJ
	}
	if aC <= 0 {
		D = p
		goto d
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(cY-2))))
	if c1&64512 != 55296 {
		D = p
		goto d
	}
	D = p + c1<<10 - 56613888
d:
	Z = D
aK:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(c2)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+40))
	gi = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, c2, Z)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 0 {
		goto aL
	}
	if uint32(Z) < 65536 {
		goto aM
	}
	c3 = -2
aN:
	c4 = c3 + o
	if c4 != 0 {
		o = c4
		goto aE
	}
l:
	m.G0 = b + 896
	m.G0 = aA + 256
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < h4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = fh
	k = c
	goto b
U:
	aN = eP
	goto V
aQ:
	bW = aO + aN<<1
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW-2))))
	if uint32((bX-4371)&65535) <= 65516 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8902997
	*(*int32)(unsafe.Add(a, uint32(l6))) = 16
	k = c
	goto b
W:
	aO = c + 70
	goto X
Y:
	if uint32((bV-4470)&65535) < 65515 {
		goto aQ
	}
	goto Z
aR:
	if uint32((bX-4470)&65535) < 65515 {
		goto q
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(bW-4))))
	if uint32((eR-4371)&65535) < 65517 {
		goto q
	}
	goto aS
aa:
	z = Fn24459(m, l0, l1, l5, l6)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bY = l0 + 200
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	y = *(*int64)(unsafe.Add(a, uint32(bY+eT<<3-8)))
	if l1 == 0 {
		goto aT
	}
	bZ = base.B2i32(y == 0)
	if l1 != 3 {
		aP = bZ
		goto u
	}
	if y != 0 {
		aP = bZ
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8901281
	*(*int32)(unsafe.Add(a, uint32(l6))) = 16
	k = c
	goto b
u:
	eU = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eU <= 0 {
		goto aU
	}
	al = 0
aV:
	e2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < e2 {
		goto aW
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	b5 = base.I32_wrap_i64(y)
	if 3221225472 <= uint32(b5-1174405120) {
		goto aX
	}
	if 72057594037927935 < uint64(y) {
		am = 0
		goto C
	}
	if aP != 0 {
		goto aY
	}
	b6 = 2
aZ:
	if y&4278190080 == 0 {
		goto a0
	}
	b7 = 1
a1:
	am = b7
C:
	if l1 < am {
		goto a2
	}
	b8 = am
a3:
	*(*int64)(unsafe.Add(a, uint32(bY+e3<<3-8))) = base.I64_extend_i32_s(b8<<8) + (base.I64_extend_i32_u(al<<24&1056964608) | (base.I64_extend_i32_u(al&1040384)<<43 | base.I64_extend_i32_u(al&8128)<<42)) + 4629700417037541376
	goto ab
aT:
	if base.B2i32(uint32(base.I32_wrap_i64(y)-1174405120) <= 3221225471)&base.B2i32(uint64(y) < 4294967296) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 8901342
		*(*int32)(unsafe.Add(a, uint32(l6))) = 16
		k = c
		goto b
	}
	aP = base.B2i32(y == 0)
	goto u
aU:
	if l1 <= 0 {
		goto a4
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if z < 0 {
		l = z
		goto v
	}
	if i <= z {
		l = z
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	em = *(*int64)(unsafe.Add(a, uint32(aQ+z<<3)))
	if em&67 != 64 {
		l = z
		goto v
	}
	b0 = int32(uint32(base.I32_wrap_i64(em))>>8) & 1048575
	if b0 < i {
		goto a5
	}
	en = 0
a6:
	ag = en
m:
	aR = int32(uint32(base.I32_wrap_i64(ag))>>8) & 1048575
	if i <= aR {
		ag = 0
		goto m
	}
	P = *(*int64)(unsafe.Add(a, uint32(aQ+aR<<3)))
	if P&8 != 0 {
		ag = P
		goto m
	}
	if uint64(P) < 360287970189639680 {
		ag = P
		goto m
	}
	if P&2 != 0 {
		ag = P
		goto m
	}
	l = aR
v:
	if l1 == 1 {
		h = l
		A = i
		goto h
	}
	if l < 0 {
		h = l
		A = i
		goto h
	}
	if i <= l {
		h = l
		A = i
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	eo = *(*int64)(unsafe.Add(a, uint32(aS+l<<3)))
	if eo&34 != 32 {
		h = l
		A = i
		goto h
	}
	b1 = int32(uint32(base.I32_wrap_i64(eo))>>8) & 1048575
	if b1 < i {
		goto a7
	}
	ep = 0
a8:
	ah = ep
n:
	aT = int32(uint32(base.I32_wrap_i64(ah))>>8) & 1048575
	if i <= aT {
		ah = 0
		goto n
	}
	Q = *(*int64)(unsafe.Add(a, uint32(aS+aT<<3)))
	if Q&8 != 0 {
		ah = Q
		goto n
	}
	if uint64(Q) < 360287970189639680 {
		ah = Q
		goto n
	}
	if Q&3 == 3 {
		ah = Q
		goto n
	}
	h = aT
	A = i
h:
	ak = 0
	if h < ak {
		T = h
		U = ak
		goto o
	}
	if A <= h {
		T = h
		U = ak
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+h<<3)))
	b2 = int32(uint32(eX)>>8) & 1048575
	if b2 == 0 {
		T = h
		U = ak
		goto o
	}
	aU = h
	aV = b2
	b3 = aU
	H = aV
a9:
	if H < A {
		goto ba
	}
	aW = 0
bb:
	if aW&3 <= l1 {
		goto bc
	}
	b4 = int32(uint32(aW)>>8) & 1048575
	if b4 != 0 {
		aU = H
		aV = b4
		b3 = aU
		H = aV
		goto a9
	}
	T = H
	U = 0
o:
	e0 = Fn24462(m, l0, T, U, base.I64_extend_i32_s(l1|8), l6)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	al = e0
	goto aV
a4:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	h = z
	A = eV
	goto h
a5:
	h9 = *(*int64)(unsafe.Add(a, uint32(aQ+b0<<3)))
	en = h9
	goto a6
a7:
	ia = *(*int64)(unsafe.Add(a, uint32(aS+b1<<3)))
	ep = ia
	goto a8
bc:
	T = b3
	U = H
	goto o
ba:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+H<<3)))
	aW = eZ
	goto bb
aW:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8504928
	k = c
	goto b
aX:
	am = int32(uint32(b5)>>8) & 3
	goto C
aY:
	b6 = 15
	goto aZ
a0:
	b7 = b6
	goto a1
a2:
	b8 = l1
	goto a3
ac:
	b9 = V
	ao = l0 + 208
	ca = V
bd:
	eq = *(*int64)(unsafe.Add(a, uint32(ao-8)))
	cb = base.I32_wrap_i64(eq)
	if uint32(cb-1174405120) < 3221225472 {
		goto be
	}
	cc = base.B2i32(cb&768 == 0)
bf:
	er = *(*int64)(unsafe.Add(a, uint32(ao)))
	cd = base.I32_wrap_i64(er)
	if uint32(cd-1174405120) < 3221225472 {
		goto bg
	}
	ce = base.B2i32(cd&768 == 0)
bh:
	aX = ca + cc + ce
	aY = b9 + 2
	if W&2147483646 != aY {
		b9 = aY
		ao = ao + 16
		ca = aX
		goto bd
	}
	if W&1 == 0 {
		B = aX
		goto ag
	}
	cf = aY
	cg = aX
	goto ad
be:
	cc = base.B2i32(72057594037927935 < uint64(eq))
	goto bf
bg:
	ce = base.B2i32(72057594037927935 < uint64(er))
	goto bh
ae:
	ci = base.B2i32(72057594037927935 < uint64(es))
	goto af
ah:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	aZ = base.I32_extend16_s(cj)
	if cj&17 != 0 {
		X = 0
		goto D
	}
	if aZ&2 != 0 {
		X = an + 6
		goto D
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	X = e6
D:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+380)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+368)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+384)) = X
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 23944792
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = e + 48
	e7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if aZ < ap {
		goto bi
	}
	cl = aZ >> 5
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+392)) = X + cl<<1
	cm = Fn24241(m, e+8, l6)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l6)))
	if fa <= 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8757369
	fc = Fn24238(m, e+8)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto i
bi:
	cl = e8
	goto bj
E:
	if cs == 0 {
		goto bl
	}
	ex = bQ
bm:
	fe = Fn24238(m, e+8)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	if ct <= 0 {
		goto i
	}
	cu = ct
	ey = ex
	goto ai
F:
	cs = base.B2i32(cq < B)
	bQ = ev
	ew = base.I64_extend_i32_u(cr)
	goto E
bn:
	cq = as
	cr = 1
	ev = R
	goto F
bk:
	if cm < 2 {
		cs = 1
		bQ = bP
		ew = 0
		goto E
	}
	cn = 0
	fb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aq = cn
	ar = cn
	a0 = fb
	co = cm - 1
	R = bP
bo:
	et = *(*int64)(unsafe.Add(a, uint32(a0)))
	if uint64(et) < 4294967296 {
		at = aq
		au = ar
		aL = R
		goto G
	}
	a1 = int32(uint32(base.I32_wrap_i64(et))>>14) & 3
	as = aq + 1
	if as < B {
		goto bp
	}
	if as == B {
		goto bq
	}
	if ar != a1 {
		goto bn
	}
	eu = R
br:
	at = as
	au = ar
	aL = eu
G:
	cp = co - 1
	if cp != 0 {
		aq = at
		ar = au
		a0 = a0 + 8
		co = cp
		R = aL
		goto bo
	}
	cq = at
	cr = au
	ev = aL
	goto F
bp:
	eu = base.I64_extend_i32_u(a1)<<(uint(base.I64_extend_i32_u(aq<<1))%64) | R
	goto br
bq:
	at = B
	au = a1
	aL = R
	goto G
bl:
	ex = ew<<(uint(base.I64_extend_i32_u(B<<1-2))%64) | bQ
	goto bm
z:
	ai = S | 32768
	aj = G
	goto j
y:
	ai = S | G<<14&49152
	aj = G >> 2
	goto j
ak:
	if 72057594037927935 < uint64(bR) {
		goto y
	}
	if bR&4278190080 != 0 {
		ai = S
		aj = G
		goto j
	}
	if S != 0 {
		goto z
	}
	ai = 0
	aj = G
	goto j
al:
	fj = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(cy)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fm = m.T0[fl].(func(*base.Module, int32, int32, int32, int32) int32)(m, cy, l4, c, l6)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l6)))
	if fo <= 0 {
		goto bs
	}
	cA = 8672344
bt:
	*(*int32)(unsafe.Add(a, uint32(l5))) = cA
	fs = Fn26714(m, c)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	k = c
	goto b
bu:
	fu = Fn26714(m, c)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto am
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	cz = Fn24446(m, fp, c, l0+200, fq)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = cz
	if cz < 32 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	cA = 9237325
	goto bt
A:
	h2 = Fn24466(m, l0, c+128, c - -64, l0+200, ek, ej, l6)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto aO
an:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	ej = -1
	ek = fx
	goto A
ao:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+4)))
	ax = fy
	goto r
ap:
	a2 = fz
	goto aq
ar:
	cF = fA
	goto as
at:
	cG = c + 134
	goto au
av:
	Y = c - -64
	cH = 0
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if cI&1 != 0 {
		goto bv
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if cJ&1 != 0 {
		ay = cH
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cK = base.I32_extend16_s(cI)
	if cK < 0 {
		goto bw
	}
	a4 = cK >> 5
bx:
	fF = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	a5 = base.I32_extend16_s(cJ)
	if a5 < 0 {
		goto by
	}
	cL = a5 >> 5
bz:
	if a4 != cL {
		ay = cH
		goto w
	}
	fG = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if a5&2 != 0 {
		goto bA
	}
	cM = fG
bB:
	fH = Fn26726(m, l3, cM, a4)
	a = m.M
	ay = base.B2i32(fH != 0)
w:
	if (ay^-1)&1 == 0 {
		n = -1
		goto k
	}
	goto aw
bv:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	ay = fD
	goto w
bw:
	a4 = fE
	goto bx
by:
	cL = fF
	goto bz
bA:
	cM = Y + 6
	goto bB
ax:
	cR = fS
	goto ay
az:
	cS = l3 + 6
	goto aA
B:
	if n == -1 {
		goto bC
	}
	bb = n
bD:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn24435(m, f8, C, d, bb, l6)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aB = bb
	goto t
bC:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+16))
	f6 = m.T0[f5].(func(*base.Module, int32, int32, int32, int32) int32)(m, cW, a8, I, l6)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	bb = f6
	goto bD
aC:
	bc = gd
	goto aD
aL:
	if 4294967276 < uint32(Z-4371) {
		goto l
	}
	f = b + 488
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bS
	gk = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(gk)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bS
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bS
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 540
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309032
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gm = Fn25771(m, gl, Z, f)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		goto bE
	}
bF:
	h0 = Fn26607(m, f)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto l
aF:
	be = ge
	goto aG
aH:
	bf = d + 6
	goto aI
aJ:
	cZ = aC + 1
	if cZ == be {
		D = p
		goto d
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(bf+cZ<<1))))
	if c0&64512 != 56320 {
		D = p
		goto d
	}
	Z = p<<10 + c0 - 56613888
	goto aK
aM:
	c3 = -1
	goto aN
bE:
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(bg)
	bh = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bh
	*(*uint16)(unsafe.Add(a, uint32(b)+364)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bh
	*(*uint16)(unsafe.Add(a, uint32(b)+300)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bh
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328680
	if f == c5 {
		goto bG
	}
	gp = Fn26614(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gp - 1
	gq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gr = Fn26594(m, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gr
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	gs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gs < c6 {
		goto H
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = 0
	gu = Fn26616(m, gt, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gw = Fn26615(m, gv, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gw
H:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c8
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD <= gx {
		goto bH
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c9 < gy {
		goto bI
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gD <= bk {
		db = 0
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 1
	gE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+44))
	gG = Fn27076(m, gF, bk)
	a = m.M
	bl = gG
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	db = 1
bJ:
	if db != 0 {
		goto J
	}
bK:
	hS = Fn26917(m, b)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = Fn26714(m, b+296)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = Fn26714(m, b+360)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	hY = Fn26714(m, b+424)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ez = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ez
	goto H
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 1
	bl = 0
	goto I
bI:
	da = 1
	bi = c9 + da
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	gz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gA = Fn26616(m, gz, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gC = Fn26615(m, gB, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gC
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj + da
	bl = 0
	goto I
J:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(dc)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+28))
	gJ = m.T0[gI].(func(*base.Module, int32, int32, int32) int32)(m, dc, dd, b+424)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	g = b + 424
	q = b + 360
	J = b + 296
	u = 0
	gL = *(*int32)(unsafe.Add(a, uint32(l6)))
	if u < gL {
		x = u
		goto c
	}
	bm = 0
	gM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	df = base.I32_extend16_s(de)
	if df < bm {
		goto bL
	}
	K = df >> 5
bM:
	if bm < K {
		goto bN
	}
	dg = K
bO:
	gN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if de&2 != 0 {
		goto bP
	}
	aE = gN
bQ:
	v = dg
	dh = 2
bR:
	if v < K {
		goto bS
	}
	if 0 <= K {
		w = v
		goto K
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(aE+v<<1))))
	if di == 0 {
		w = v
		goto K
	}
	dj = di
bT:
	aa = v + 1
	if dj&64512 != 55296 {
		aF = aa
		goto L
	}
	if aa == K {
		aF = aa
		goto L
	}
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aa<<1))))
	if gP&64512 == 56320 {
		goto bU
	}
	dk = aa
bV:
	aF = dk
L:
	dl = 1
	dm = dh - dl
	if dl < dm {
		v = aF
		dh = dm
		goto bR
	}
	w = aF
K:
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if aG < 0 {
		goto bW
	}
	ab = aG >> 5
bX:
	if w == ab {
		x = u
		goto c
	}
	if aG&1 != 0 {
		goto bY
	}
	dn = 2147483647
	gS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aG&2 != 0 {
		goto bZ
	}
	bn = gS
b0:
	if w < ab {
		goto b1
	}
	do = ab
b2:
	dp = 0
	if dp <= w {
		goto b3
	}
	bo = dp
b4:
	dq = ab - bo
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if dr&1 != 0 {
		ad = 255
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = base.I32_extend16_s(dr)
	if bp < 0 {
		goto b5
	}
	aH = bp >> 5
b6:
	if o < aH {
		goto b7
	}
	ds = aH
b8:
	dt = 0
	if dt <= o {
		goto b9
	}
	bq = dt
ca:
	du = aH - bq
	if dn < du {
		goto cb
	}
	L = du
cc:
	if bn == 0 {
		goto cd
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dv = bo << 1
	br = bn + dv
	if dq < 0 {
		goto ce
	}
	ac = dq
cf:
	gW = base.B2i32(L < ac)
	bs = base.B2i32(ac < L) - gW
	if L < ac {
		goto cg
	}
	bt = ac
ch:
	if bt <= 0 {
		ad = bs
		goto p
	}
	if bp&2 != 0 {
		goto ci
	}
	dw = gU
cj:
	dx = bq<<1 + dw
	if dx == br {
		ad = bs
		goto p
	}
	bu = dx
	dy = bt + 1
	bv = br
ck:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if dz == dA {
		goto cl
	}
	ad = int32(uint32(dz-dA)>>15) | 1
p:
	dE = base.I32_extend8_s(ad)
cm:
	dF = dE
cn:
	if dF == 0 {
		x = u
		goto c
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if gX&1 != 0 {
		goto co
	}
cp:
	dG = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dH = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if dH < dG {
		goto cq
	}
	dI = dH >> 5
cr:
	g0 = Fn26751(m, q, dG, dI, d, 0, o)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if g2&1 != 0 {
		goto cs
	}
ct:
	dJ = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dK = int32(*(*int16)(unsafe.Add(a, uint32(J)+4)))
	if dK < dJ {
		goto cu
	}
	dL = dK >> 5
cv:
	g5 = Fn26751(m, J, dJ, dL, d, 0, o-w)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = Fn26725(m, g5, dd)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	r = o
	j = w
	aI = -1
	bw = 0
	bx = u
M:
	if aI < 0 {
		goto cw
	}
	N = aI
	ae = bx
cx:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	dU = bC >> 5
	if bC < 0 {
		goto cy
	}
	dV = dU
cz:
	if j < dV {
		goto cA
	}
	if N < 0 {
		d6 = bC
		d7 = dT
		d8 = dU
		goto N
	}
	d4 = 255
	if uint32(ae&d4) < uint32(bw&d4) {
		x = u
		goto c
	}
	hp = Fn26753(m, q, d, r, 2147483647)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = Fn26753(m, J, d, r, 2147483647)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	eb = 1
cB:
	if eb == 0 {
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = Fn24448(m, hw, C, b+360, b+48)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if 31 < O {
		goto e
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < hy {
		goto e
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hA = Fn24448(m, hz, C, b+296, b+640)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if hA != O {
		goto O
	}
	if O <= 0 {
		goto e
	}
	ec = O
	bH = b + 48
	bI = b + 640
cC:
	id = *(*int64)(unsafe.Add(a, uint32(bH)))
	ie = *(*int64)(unsafe.Add(a, uint32(bI)))
	if id != ie {
		goto O
	}
	ed = 8
	ee = ec - 1
	if ee != 0 {
		ec = ee
		bH = bH + ed
		bI = bI + ed
		goto cC
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aK <= hI {
		goto cD
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if eg < hJ {
		goto cE
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hO <= bM {
		ei = 0
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bM + 1
	hP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+44))
	hR = Fn27076(m, hQ, bM)
	a = m.M
	bN = hR
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	ei = 1
cF:
	if ei != 0 {
		goto J
	}
	goto bK
c:
	eb = x
	goto cB
bL:
	K = gM
	goto bM
bN:
	dg = bm
	goto bO
bP:
	aE = b + 430
	goto bQ
bS:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(aE+v<<1))))
	dj = gO
	goto bT
bU:
	dk = v + 2
	goto bV
bW:
	ab = gQ
	goto bX
bY:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	dF = (gR ^ -1) & 1
	goto cn
bZ:
	bn = b + 430
	goto b0
b1:
	do = w
	goto b2
b3:
	bo = do
	goto b4
b5:
	aH = gT
	goto b6
b7:
	ds = o
	goto b8
b9:
	bq = ds
	goto ca
cb:
	L = dn
	goto cc
cd:
	dE = base.I32_extend8_s(base.B2i32(L != 0))
	goto cm
ce:
	gV = Fn26959(m, br+dv)
	a = m.M
	ac = gV
	goto cf
cg:
	bt = L
	goto ch
ci:
	dw = d + 6
	goto cj
cl:
	dB = 2
	dC = 1
	dD = dy - dC
	if dC < dD {
		bu = bu + dB
		dy = dD
		bv = bv + dB
		goto ck
	}
	ad = bs
	goto p
co:
	gY = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(gY)
	goto cp
cq:
	dI = gZ
	goto cr
cs:
	g3 = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(g3)
	goto ct
cu:
	dL = g4
	goto cv
N:
	d9 = 1
	if d6 < 0 {
		goto cG
	}
	ea = d8
cH:
	if ea <= j {
		x = d9
		goto c
	}
	hu = Fn26753(m, q, g, j, 2147483647)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	x = d9
	goto c
cI:
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	ht = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d6 = d5
	d7 = ht
	d8 = d5 >> 5
	goto N
cw:
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dM = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if dM < 0 {
		goto cJ
	}
	dN = dM >> 5
cK:
	if dN <= r {
		goto cI
	}
	ha = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if by < 0 {
		goto cL
	}
	bz = by >> 5
cM:
	if uint32(bz) <= uint32(r) {
		E = 65535
		goto f
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if by&2 != 0 {
		goto cN
	}
	bA = hb
cO:
	dO = bA + r<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	if s&63488 != 55296 {
		E = s
		goto f
	}
	if s&1024 == 0 {
		goto cP
	}
	if r <= 0 {
		E = s
		goto f
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(dO-2))))
	if dR&64512 != 55296 {
		E = s
		goto f
	}
	E = s + dR<<10 - 56613888
f:
	bB = E
cQ:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(dS)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+40))
	he = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, dS, bB)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	N = bB
	ae = he
	goto cx
cJ:
	dN = g9
	goto cK
cL:
	bz = ha
	goto cM
cN:
	bA = d + 6
	goto cO
cP:
	dP = r + 1
	if dP == bz {
		E = s
		goto f
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(bA+dP<<1))))
	if dQ&64512 != 56320 {
		E = s
		goto f
	}
	bB = s<<10 + dQ - 56613888
	goto cQ
cy:
	dV = dT
	goto cz
cA:
	hg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if bD < 0 {
		goto cR
	}
	bE = bD >> 5
cS:
	if uint32(bE) <= uint32(j) {
		F = 65535
		goto g
	}
	hh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bD&2 != 0 {
		goto cT
	}
	bF = hh
cU:
	dW = bF + j<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	if t&63488 != 55296 {
		F = t
		goto g
	}
	if t&1024 == 0 {
		goto cV
	}
	if j <= 0 {
		F = t
		goto g
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(dW-2))))
	if dZ&64512 != 55296 {
		F = t
		goto g
	}
	F = t + dZ<<10 - 56613888
g:
	af = F
cW:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(d0)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+40))
	aJ = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, d0, af)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	d1 = 255
	d2 = ae & d1
	if uint32(d2) <= uint32((aJ-1)&d1) {
		x = u
		goto c
	}
	if uint32(aJ) < uint32(d2) {
		goto cX
	}
	if N != af {
		x = u
		goto c
	}
	hn = Fn26725(m, q, N)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if uint32(N) < 65536 {
		goto cY
	}
	bG = 2
cZ:
	r = bG + r
	j = j + bG
	aI = -1
	bw = aJ
	bx = ae
	goto M
cR:
	bE = hg
	goto cS
cT:
	bF = b + 430
	goto cU
cV:
	dX = j + 1
	if dX == bE {
		F = t
		goto g
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(bF+dX<<1))))
	if dY&64512 != 56320 {
		F = t
		goto g
	}
	af = t<<10 + dY - 56613888
	goto cW
cX:
	hl = Fn26725(m, q, af)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if uint32(af) < 65536 {
		goto c0
	}
	d3 = 2
c1:
	j = d3 + j
	aI = N
	bw = aJ
	bx = ae
	goto M
c0:
	d3 = 1
	goto c1
cY:
	bG = 1
	goto cZ
cG:
	ea = d7
	goto cH
O:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hC = *(*int32)(unsafe.Add(a, uint32(ef)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+16))
	bJ = m.T0[hD].(func(*base.Module, int32, int32, int32, int32) int32)(m, ef, b+48, O, l6)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn24435(m, hF, C, b+296, bJ, l6)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if bJ == -1 {
		goto e
	}
	Fn24467(m, l0, C, b+360, b+48, O, bJ, l6)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto e
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 1
	bN = 0
	goto P
cE:
	eh = 1
	bK = eg + eh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bK
	hK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hL = Fn26616(m, hK, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hN = Fn26615(m, hM, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hN
	bL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bL + eh
	bN = 0
	goto P
aP:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8504957
	k = c
	goto b
}
func Fn26313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, C, ax, ay, V, al, bi, am, bj, Q, bk, az, an, r, ac, R int32
	var ad, D, E, F, ao, aA, aB, ap, S, aC, T, W, X, aq, aD, aE int32
	var aF, ar, as, aG, aH, aI, aJ, aK, Y, ae, Z, af, aL, at, aM, aN int32
	var G, ag, b, f, d, c, e, U, s, g, aO, t, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, ah, au, a4, ai, a5 int32
	var bl, a6, av, a7, a8, a9, ba, bm, u, v, H, w, x, y, bb, h int32
	var aa, z, i, A, B, ab, bn, aj, bo, bc, bd, bp, be, bf, bg, bh int32
	var ak, j, k, l, n, o, p, q, I, J, K, L, N, O, P int32
	aw = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C)+36)))
	if ax != 0 {
		goto i
	}
	ay = aw
j:
	V = C + 37
	al = *(*int32)(unsafe.Add(a, uint32(C)+44))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al&16777216 != 0 {
		goto k
	}
	az = 1
l:
	an = az
	r = bk
	ac = ax
	R = bi
	ad = ay
	D = int32(uint32(al) >> 16)
	E = bj
	F = al
	ao = aw
e:
	if an == 0 {
		goto m
	}
	if uint32(Q) <= uint32(r) {
		h = r
		aa = ac
		z = R
		i = D
		A = E
		B = F
		goto f
	}
	G = r
	ag = ac
	b = R
	f = ad
	d = D
	c = E
	e = F
	U = ao
n:
	if uint32(c) < uint32(am) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	h = G
	aa = ag
	z = b
	i = d
	A = c
	B = e
f:
	ab = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab < bn {
		I = ab
		J = h
		K = aa
		L = z
		N = i
		O = A
		P = B
		goto c
	}
	if aa&255 != 0 {
		I = ab
		J = h
		K = aa
		L = z
		N = i
		O = A
		P = B
		goto c
	}
	aj = 0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bo == aj {
		goto p
	}
	if uint32(h) < uint32(Q) {
		goto q
	}
	bc = 11
	bd = 255
	if i&bd != bd {
		goto r
	}
	bp = 38
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bp)
	j = h
	k = 1
	l = z
	n = bc
	o = i
	p = A
	q = B
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	I = 16777216
	J = j
	K = k
	L = l
	N = o
	O = p
	P = q
c:
	*(*uint8)(unsafe.Add(a, uint32(C)+36)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = P&65535 | (I | N&255<<16)
	return
i:
	ay = -1
	goto j
k:
	az = 0
	goto l
s:
	j = G + 1
	k = g
	l = b
	n = 12
	o = ak
	p = c
	q = e
	goto a
m:
	aA = Q - r
	aB = (am - E) >> 1
	if aA < aB {
		goto t
	}
	ap = aB
u:
	if 0 < ap {
		goto v
	}
	aI = r
	aJ = R
	aK = E
w:
	Y = aI
	ae = aJ
	Z = aK
	af = 0
x:
	aL = 16777216
	if uint32(Q) <= uint32(Y) {
		I = aL
		J = Y
		K = af
		L = ae
		N = D
		O = Z
		P = F
		goto c
	}
	if uint32(Z) < uint32(am) {
		I = aL
		J = Y
		K = af
		L = ae
		N = D
		O = Z
		P = F
		goto c
	}
	j = Y
	k = af
	l = ae
	n = 15
	o = D
	p = Z
	q = F
	goto a
y:
	at = 1
	aM = 0
	aN = W + at
	an = at
	r = S + at
	ac = aM
	R = T
	ad = aN
	D = 255
	E = X
	F = aM
	ao = aN
	goto e
t:
	ap = aA
	goto u
v:
	S = r
	aC = ap + 1
	T = R
	W = ad
	X = E
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 95 <= uint32((aq-32)&255) {
		goto A
	}
	aE = aq & 255
	if aE == 38 {
		goto y
	}
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(aE)
	if T != 0 {
		goto B
	}
	aF = W
	ar = 0
C:
	as = 1
	aG = X + 2
	aH = aC - as
	if as < aH {
		S = S + as
		aC = aH
		T = ar
		W = aF
		X = aG
		goto z
	}
	aI = S + 1
	aJ = ar
	aK = aG
	goto w
A:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	aD = 1
	Y = S + aD
	ae = T
	Z = X
	af = aD
	goto x
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = W
	aF = W + 1
	ar = T + 4
	goto C
d:
	goto s
g:
	an = 0
	r = ai
	ac = g
	R = be
	ad = U + a4
	D = bf
	E = bg
	F = bh
	ao = U
	goto e
D:
	h = Q
	aa = u
	z = v
	i = w
	A = x
	B = y
	goto f
b:
	bb = G + 1
	if bb != Q {
		G = bb
		ag = u
		b = v
		f = H
		d = w
		c = x
		e = y
		U = aP
		goto n
	}
	goto D
E:
	u = g
	v = b
	H = f
	w = d + 1
	x = c
	y = t | e&65535<<6
	goto b
o:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(V+ag&255))) = uint8(s)
	g = ag + 1
	if 126 < uint32(s) {
		ak = d
		goto d
	}
	switch s - 44 {
	case 0:
		t = 63
		goto F
	default:
	case 3:
		goto h
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[89]))))
	if aO < 0 {
		goto G
	}
	t = aO
F:
	aP = U + 1
	aQ = d & 255
	switch aQ {
	case 0:
		goto H
	case 1, 3, 4, 6:
		goto E
	case 2:
		goto I
	case 5:
		goto J
	case 7:
		goto K
	default:
	}
	if aQ != 255 {
		u = g
		v = b
		H = f
		w = d
		x = c
		y = e
		goto b
	}
H:
	u = g
	v = b
	H = f
	w = 1
	x = c
	y = t
	goto b
h:
	a8 = G + 1
	a9 = 12
	ba = 255
	if d&ba != ba {
		j = a8
		k = g
		l = b
		n = a9
		o = d
		p = c
		q = e
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(C)+38)) = uint8(s)
	bm = 38
	*(*uint8)(unsafe.Add(a, uint32(C)+37)) = uint8(bm)
	j = a8
	k = 2
	l = b
	n = a9
	o = d
	p = c
	q = e
	goto a
G:
	if s != 45 {
		goto h
	}
	a4 = 1
	ai = G + a4
	a5 = 255
	if d&a5 == a5 {
		goto L
	}
	av = 12
	if e&65535 != 0 {
		j = ai
		k = g
		l = b
		n = av
		o = d
		p = c
		q = e
		goto a
	}
	a7 = d & 255
	if 6 < uint32(a7) {
		j = ai
		k = g
		l = b
		n = av
		o = d
		p = c
		q = e
		goto a
	}
	if int32(1)<<(uint(a7)%32)&73 == 0 {
		j = ai
		k = g
		l = b
		n = av
		o = d
		p = c
		q = e
		goto a
	}
	be = b
	bf = d
	bg = c
	bh = 0
	goto g
K:
	a1 = 65535
	a2 = t | e&a1<<6
	if uint32(a2&a1-32) < 95 {
		goto M
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a2)
	a3 = c + 2
	if b == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	au = 0
	u = au
	v = b + 4
	H = aP
	w = au
	x = a3
	y = au
	goto b
J:
	aX = 65535
	aY = e&aX<<2 | int32(uint32(t)>>4)
	if uint32(aY&aX-32) < 95 {
		goto O
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aY)
	if b != 0 {
		goto P
	}
	aZ = f
	a0 = 0
Q:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(s)
	u = 1
	v = a0
	H = aZ
	w = 6
	x = c + 2
	y = t & 15
	goto b
I:
	aR = 2
	aS = 65535
	aT = e&aS<<4 | int32(uint32(t)>>(uint(aR)%32))
	if uint32(aT&aS-32) < 95 {
		ak = aR
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aT)
	if b != 0 {
		goto R
	}
	aU = f
	aV = 0
S:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(s)
	aW = 3
	u = 1
	v = aV
	H = aU
	w = aW
	x = c + 2
	y = t & aW
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aU = U
	aV = b + 4
	goto S
O:
	ak = 5
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aZ = U
	a0 = b + 4
	goto Q
M:
	ak = 7
	goto d
N:
	ah = 0
	u = ah
	v = ah
	H = f
	w = ah
	x = a3
	y = ah
	goto b
L:
	bl = 38
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bl)
	if b != 0 {
		goto T
	}
	a6 = 0
U:
	be = a6
	bf = 255
	bg = c + 2
	bh = e
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = f - 1
	a6 = b + 4
	goto U
p:
	I = ab
	J = h
	K = aj
	L = z
	N = i
	O = A
	P = B
	goto c
q:
	I = ab
	J = h
	K = aj
	L = z
	N = i
	O = A
	P = B
	goto c
r:
	j = h
	k = aj
	l = z
	n = bc
	o = i
	p = A
	q = B
	goto a
}
func Fn26337(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, P, c, x, bk, ao, i, o, k, j, e, u, g, ap, D, h int32
	var ac, bl, cS, cT, cU, cV, cW, bm, cX, cY, aq, cZ, c0, ar, bn, as int32
	var bo, bp, bq, c1, at, au, Q, av, c2, br, bs, aw, c3, ax, bt, ay int32
	var bu, bv, bw, c4, az, aA, R, aB, aC, bx, aD, by, bz, bA, c5, aE int32
	var aF, bB, d, E, f, bC, c6, bD, aG, bE, aH, bF, bG, bH, c7, aI int32
	var aJ, c8, y, S, aK, c9, T, bI, aL, bJ, bK, bL, da, bM, bN, db int32
	var dc, bO, dd, bP, bQ, de, bR, bS, aM, bT, aN, bU, bV, bW, df, aO int32
	var aP, v, U, dg, aQ, aR, dh, bX, aS, di, bY, aT, bZ, b0, b1, dj int32
	var dk, b2, aU, dl, aV, dm, dn, b3, b4, b5, do, dp, b6, b7, aW, dq int32
	var aX, dr, ds, V, W, dt, l, du, F, dv, b8, dw, aY, b9, aZ, ca int32
	var cb, cc, dx, a0, a1, X, a2, ad, cd, a3, ce, a4, dy, dz, cf, ae int32
	var dA, dB, cg, ch, dC, ci, af, p, K, cj, z, Y, dD, dE, ck, dF int32
	var cl, a5, dG, cm, cn, co, dH, dI, L, ag, ah, cp, a6, cq, cr, cs int32
	var dJ, a7, a8, ct, a9, cu, cv, cw, dK, ba, bb, t, N, Z, cx, dL int32
	var cy, cz, bc, cA, cB, cC, dM, G, dN, q, cD, aa, cE, bd, cF, cG int32
	var cH, dO, H, I, J, ai, aj, be, ak, bf, al, dP, dQ, dR, dS, am int32
	var cI, cJ, dT, cK, bg, dU, r, n, cL, dV, cM, O, s, an, w, dW int32
	var cN, cO, dX, dY, dZ, A, d0, ab, d1, cP, bh, d2, bi, cQ, cR, d3 int32
	var bj, B, C int32
	_ = dD
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ao {
		goto q
	}
	if uint32(P) <= uint32(x) {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 0 - x
	k = b + 116
	j = bk
	e = x
	u = ao
M:
	g = 0
N:
	ap = base.B2i32(uint32(i) <= uint32(j))
	if ap == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	B = j
	C = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	return
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return
g:
	if 0 < an {
		B = s
		C = w
		goto c
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if dW == 0 {
		B = s
		C = w
		goto c
	}
	if w != P {
		B = s
		C = w
		goto c
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	cO = cN - 217
	if 23 < uint32(cO) {
		goto r
	}
	if int32(1)<<(uint(cO)%32)&12582913 == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(O)+37)) = uint8(cN)
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+36)) = uint8(dX)
	dY = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dY)
P:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == 65535 {
		B = s
		C = w
		goto c
	}
	if A < 161 {
		ab = A
		goto k
	}
	if uint32(A-2404) < 2 {
		ab = A
		goto k
	}
	if uint32(A-8204) < 2 {
		ab = A
		goto k
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	ab = A + d0
k:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(s) < uint32(d1) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(bi)+65)))
	cR = 1
	d3 = cQ + cR
	*(*uint8)(unsafe.Add(a, uint32(bi)+65)) = uint8(d3)
	*(*uint16)(unsafe.Add(a, uint32(bi+cQ<<(uint(cR)%32)+116))) = uint16(ab)
	bj = s
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	B = bj
	C = w
	goto c
q:
	O = b
	s = bk
	an = ao
	w = x
	goto g
R:
	O = b
	s = j
	an = u
	w = D + 1
	goto g
t:
	dV = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dV)
	cM = g + 1
	if uint32(e+cM) < uint32(P) {
		g = cM
		goto N
	}
	goto R
b:
	if n <= 0 {
		goto S
	}
T:
	O = b
	s = r
	an = n
	w = D + 1
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	cK = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bg = 1
	dU = cK + bg
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dU)
	*(*uint16)(unsafe.Add(a, uint32(b+cK<<(uint(bg)%32)+116))) = uint16(br)
	B = Q
	C = D + bg
	goto c
O:
	D = g + e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ac != 239 {
		goto V
	}
	if uint32((h-66)&255) <= 9 {
		goto W
	}
	if h != 64 {
		goto X
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = cW
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm
	goto t
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(h)
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cI)+36)) = uint8(cJ)
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = cI
	s = am
	an = dT
	w = D + cJ
	goto g
u:
	switch h - 217 {
	case 0, 22, 23:
		goto Z
	case 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 18, 19, 20, 21:
		goto aa
	case 7:
		goto ab
	case 15:
		goto ac
	case 16:
		goto ad
	case 17:
		goto ae
	default:
	}
	switch h - 10 {
	case 0, 3:
		goto af
	default:
	}
aa:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[90]))))
	if uint32(h) < 161 {
		af = cf
		goto l
	}
	ae = cf
ag:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ae&127)+uint32(_consts[91]))))
	if dA&dB != 0 {
		af = ae
		goto l
	}
	cg = 65535
	if h&255 != 208 {
		goto ah
	}
	ch = ae
ai:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if dC != 768 {
		goto aj
	}
	ci = ch
ak:
	af = ci
l:
	p = af
	K = h
f:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(K)
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cj == 65535 {
		ai = d
		aj = p
		be = f
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	dD = base.B2i32(Y != 256)
	if Y != 256 {
		goto v
	}
	if 79 < uint32(z-2560) {
		goto v
	}
	if cj != 2381 {
		goto i
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[92]))))
	if dE&1 == 0 {
		goto i
	}
	if p+256 != z {
		goto i
	}
	ck = e + o + g - 2
	if uint32(d) < uint32(i) {
		goto al
	}
	cm = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cm
	cn = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	co = 1
	dH = cn + co
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dH)
	dI = 2673
	*(*uint16)(unsafe.Add(a, uint32(k+cn<<(uint(co)%32)))) = uint16(dI)
	L = d
	ag = z
	ah = cm
w:
	if uint32(L) < uint32(i) {
		goto am
	}
	cq = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cq
	cr = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	cs = 1
	dJ = cr + cs
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dJ)
	*(*uint16)(unsafe.Add(a, uint32(k+cr<<(uint(cs)%32)))) = uint16(ag)
	a7 = L
	a8 = cq
x:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	r = a7
	n = a8
	goto b
an:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ax != 0 {
		goto ao
	}
	R = j
	aB = u
ap:
	if h == 232 {
		goto aq
	}
	aC = 8205
ar:
	if uint32(R) < uint32(i) {
		goto as
	}
	by = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = by
	bz = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bA = 1
	c5 = bz + bA
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(c5)
	*(*uint16)(unsafe.Add(a, uint32(b+bz<<(uint(bA)%32)+116))) = uint16(aC)
	aE = R
	aF = by
y:
	bB = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bB)
	d = aE
	E = bB
	f = aF
	goto u
at:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	c3 = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c3)
	am = j
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	am = j
	goto h
au:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 191 {
		goto av
	}
	aq = 2386
aw:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq&114)+uint32(_consts[91]))))
	if cY&cZ == 0 {
		goto z
	}
	c0 = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c0)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ar != 0 {
		goto ax
	}
	Q = j
	av = u
ay:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	br = c2 + aq
	if uint32(i) <= uint32(Q) {
		goto U
	}
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(br)
	bs = Q + 2
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aw == 0 {
		r = bs
		n = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aw + 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = x ^ -1 + e + g
	r = bs
	n = av
	goto b
V:
	if ac == 217 {
		goto an
	}
	if ac != 240 {
		d = j
		E = ac
		f = u
		goto u
	}
	if 77 < uint32((h+95)&255) {
		goto at
	}
	switch h - 184 {
	case 0, 7:
		goto au
	default:
		goto z
	}
X:
	if uint32((h-33)&255) < 31 {
		goto t
	}
	cX = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	am = j
	goto h
W:
	bl = h & 15 << 2
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+uint32(_consts[93]))))
	cT = cS << 7
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cT)
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+uint32(_consts[94]))))
	bm = cU
	goto Y
av:
	aq = 2416
	goto aw
ax:
	if ap == 0 {
		goto az
	}
	bo = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bo
	bp = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bq = 1
	c1 = bp + bq
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(c1)
	*(*uint16)(unsafe.Add(a, uint32(b+bp<<(uint(bq)%32)+116))) = uint16(ar)
	at = j
	au = bo
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	Q = at
	av = au
	goto ay
az:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ar)
	bn = j + 2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if as == 0 {
		at = bn
		au = u
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as + 4
	*(*int32)(unsafe.Add(a, uint32(as))) = e - x + g
	at = bn
	au = u
	goto A
ao:
	if ap == 0 {
		goto aA
	}
	bu = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bu
	bv = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bw = 1
	c4 = bv + bw
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(c4)
	*(*uint16)(unsafe.Add(a, uint32(b+bv<<(uint(bw)%32)+116))) = uint16(ax)
	az = j
	aA = bu
B:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	R = az
	aB = aA
	goto ap
aA:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ax)
	bt = j + 2
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay == 0 {
		az = bt
		aA = u
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ay + 4
	*(*int32)(unsafe.Add(a, uint32(ay))) = e - x + g
	az = bt
	aA = u
	goto B
aq:
	aC = 32
	goto ar
as:
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(aC)
	bx = R + 2
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aD == 0 {
		aE = bx
		aF = aB
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD + 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = x ^ -1 + e + g
	aE = bx
	aF = aB
	goto y
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	am = ai
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if dP == 0 {
		r = ak
		n = al
		goto b
	}
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(dQ)
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(dR)
	dS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dS
	r = ak
	n = al
	goto b
m:
	if aj == 65535 {
		goto aB
	}
	ak = ai
	bf = aj
	al = be
	goto n
ad:
	if E == 232 {
		goto aC
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(E == 192)&base.B2i32(bS == 256) == 0 {
		goto aD
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aM != 0 {
		goto aE
	}
	v = d
	U = f
aF:
	if uint32(v) < uint32(i) {
		goto aG
	}
	b3 = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = b3
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	b5 = 1
	do = b4 + b5
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(do)
	dp = 2652
	*(*uint16)(unsafe.Add(a, uint32(k+b4<<(uint(b5)%32)))) = uint16(dp)
	b6 = v
	b7 = b3
aH:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	dq = aW + 2
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dq)
	aX = 1
	dr = 2637
	*(*uint16)(unsafe.Add(a, uint32(k+aW<<(uint(aX)%32)))) = uint16(dr)
	ds = 2617
	*(*uint16)(unsafe.Add(a, uint32(k+base.I32_extend8_s(aW+aX)<<(uint(aX)%32)))) = uint16(ds)
	V = b6
	W = b7
j:
	dt = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	r = V
	n = W
	goto b
C:
	if bC&135 != 0 {
		goto aI
	}
	bR = 65535
aJ:
	p = bR
	K = 224
	goto f
af:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(bQ)
	de = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(bQ)%32))+uint32(_consts[90]))))
	af = de
	goto l
ac:
	if E == 232 {
		goto aK
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dd != 0 {
		goto aL
	}
	bP = 65535
aM:
	p = bP
	K = 232
	goto f
ae:
	if E == 234 {
		goto aN
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if dc&128 != 0 {
		goto aO
	}
	bO = 65535
aP:
	p = bO
	K = 234
	goto f
Z:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bD == 65535 {
		r = d
		n = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aG != 0 {
		goto aQ
	}
	y = bD
	S = d
	aK = f
aR:
	if y < 161 {
		T = y
		goto o
	}
	if uint32(y-2404) < 2 {
		T = y
		goto o
	}
	if uint32(y-8204) < 2 {
		T = y
		goto o
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	T = y + c9
o:
	if uint32(S) < uint32(i) {
		goto aS
	}
	bJ = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bJ
	bK = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bL = 1
	da = bK + bL
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(da)
	*(*uint16)(unsafe.Add(a, uint32(k+bK<<(uint(bL)%32)))) = uint16(T)
	bM = S
	bN = bJ
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	r = bM
	n = bN
	goto b
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E&255 != 164 {
		goto C
	}
	if bC&128 == 0 {
		goto C
	}
	c6 = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c6)
	ak = d
	bf = 2308
	al = f
	goto n
aQ:
	if uint32(d) < uint32(i) {
		goto aU
	}
	bF = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bF
	bG = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bH = 1
	c7 = bG + bH
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(c7)
	*(*uint16)(unsafe.Add(a, uint32(k+bG<<(uint(bH)%32)))) = uint16(aG)
	aI = d
	aJ = bF
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = c8
	S = aI
	aK = aJ
	goto aR
aU:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aG)
	bE = d + 2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aH == 0 {
		aI = bE
		aJ = f
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aH + 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = e + o + g
	aI = bE
	aJ = f
	goto D
aS:
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	bI = S + 2
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aL == 0 {
		bM = bI
		bN = aK
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = e + o + g - 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	r = bI
	n = aK
	goto b
aN:
	db = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(db)
	ak = d
	bf = 2405
	al = f
	goto n
aO:
	bO = 2404
	goto aP
aK:
	p = 8204
	K = 65534
	goto f
aL:
	bP = 2381
	goto aM
aI:
	bR = 2374
	goto aJ
aC:
	p = 8205
	K = 65534
	goto f
E:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[90]))))
	ae = dz
	goto ag
a:
	du = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(F&255)+uint32(_consts[91]))))
	if du&dv == 0 {
		goto E
	}
	b8 = 65535
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8
	dw = 65534
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dw)
	if bS&b8 != 256 {
		ai = d
		aj = F
		be = f
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aY != 0 {
		goto aV
	}
	X = d
	a2 = f
aW:
	if uint32(F-2404) < 2 {
		ad = F
		goto F
	}
	if uint32(F-8204) < 2 {
		ad = F
		goto F
	}
	ad = F + 256
F:
	if uint32(X) < uint32(i) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ce = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	a4 = 1
	dy = ce + a4
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dy)
	*(*uint16)(unsafe.Add(a, uint32(b+ce<<(uint(a4)%32)+116))) = uint16(ad)
	B = X
	C = D + a4
	goto c
aY:
	l = 24296876
	goto a
aZ:
	l = 24296872
	goto a
a0:
	l = 24296868
	goto a
a1:
	l = 24296864
	goto a
a2:
	l = 24296860
	goto a
a3:
	l = 24296856
	goto a
a4:
	l = 24296852
	goto a
a5:
	l = 24296848
	goto a
a6:
	l = 24296844
	goto a
a7:
	l = 24296840
	goto a
a8:
	l = 24296836
	goto a
a9:
	l = 24296832
	goto a
ba:
	l = 24296828
	goto a
bb:
	l = 24296824
	goto a
aD:
	switch E&255 - 161 {
	case 0:
		goto a9
	default:
		goto E
	case 5:
		l = 24296820
		goto a
	case 6:
		goto a0
	case 9:
		goto a1
	case 18:
		goto a8
	case 19:
		goto a7
	case 20:
		goto a6
	case 25:
		goto a5
	case 30:
		goto a4
	case 31:
		goto a3
	case 40:
		goto a2
	case 58:
		goto aZ
	case 59:
		goto aY
	case 62:
		goto ba
	case 73:
		goto bb
	}
aE:
	if uint32(d) < uint32(i) {
		goto bc
	}
	bU = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bU
	bV = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	bW = 1
	df = bV + bW
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(df)
	*(*uint16)(unsafe.Add(a, uint32(k+bV<<(uint(bW)%32)))) = uint16(aM)
	aO = d
	aP = bU
G:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	v = aO
	U = aP
	goto aF
bc:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aM)
	bT = d + 2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aN == 0 {
		aO = bT
		aP = f
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aN + 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = e + o + g
	aO = bT
	aP = f
	goto G
aG:
	dg = 2652
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(dg)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aQ != 0 {
		goto bd
	}
be:
	aR = v + 2
	if 0 < U {
		goto bf
	}
	if uint32(aR) < uint32(i) {
		goto bg
	}
	b2 = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = b2
	aU = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	dl = aU + 2
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dl)
	aV = 1
	dm = 2637
	*(*uint16)(unsafe.Add(a, uint32(k+aU<<(uint(aV)%32)))) = uint16(dm)
	dn = 2617
	*(*uint16)(unsafe.Add(a, uint32(k+base.I32_extend8_s(aU+aV)<<(uint(aV)%32)))) = uint16(dn)
	V = aR
	W = b2
	goto j
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aQ + 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e + o + g - 1
	goto be
bf:
	b6 = aR
	b7 = U
	goto aH
bg:
	dh = 2637
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(dh)
	bX = v + 4
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aS != 0 {
		goto bh
	}
bi:
	if uint32(bX) < uint32(i) {
		goto bj
	}
	bZ = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = bZ
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	b1 = 1
	dj = b0 + b1
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dj)
	dk = 2617
	*(*uint16)(unsafe.Add(a, uint32(k+b0<<(uint(b1)%32)))) = uint16(dk)
	V = bX
	W = bZ
	goto j
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aS + 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = e + o + g - 1
	goto bi
bj:
	di = 2617
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(di)
	bY = v + 6
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT == 0 {
		V = bY
		W = U
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aT + 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = e + o + g - 1
	V = bY
	W = U
	goto j
aV:
	if uint32(d) < uint32(i) {
		goto bk
	}
	ca = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = ca
	cb = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	cc = 1
	dx = cb + cc
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dx)
	*(*uint16)(unsafe.Add(a, uint32(k+cb<<(uint(cc)%32)))) = uint16(aY)
	a0 = d
	a1 = ca
H:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	X = a0
	a2 = a1
	goto aW
bk:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aY)
	b9 = d + 2
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aZ == 0 {
		a0 = b9
		a1 = f
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ + 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e + o + g
	a0 = b9
	a1 = f
	goto H
aX:
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(ad)
	cd = X + 2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a3 == 0 {
		r = cd
		n = a2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a3 + 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = e + o + g - 1
	r = cd
	n = a2
	goto b
ah:
	ch = cg
	goto ai
aj:
	ci = cg
	goto ak
I:
	if Y != 256 {
		goto J
	}
	if p != 2306 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(Z-2384) < 4294967216 {
		q = Z
		goto d
	}
	cx = Z + 256
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[95]))))
	if uint32(dL) < 2 {
		q = Z
		goto d
	}
	if uint32(t) < uint32(i) {
		goto bl
	}
	cA = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	cB = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	cC = 1
	dM = cB + cC
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dM)
	*(*uint16)(unsafe.Add(a, uint32(k+cB<<(uint(cC)%32)))) = uint16(cx)
	H = t
	I = 2416
	J = cA
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 65535
	ai = H
	aj = I
	be = J
	goto m
i:
	if uint32(d) < uint32(i) {
		goto bm
	}
	cu = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cu
	cv = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	cw = 1
	dK = cv + cw
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dK)
	*(*uint16)(unsafe.Add(a, uint32(k+cv<<(uint(cw)%32)))) = uint16(z)
	ba = d
	bb = cu
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	t = ba
	N = bb
	goto I
v:
	if z == 0 {
		t = d
		N = f
		goto I
	}
	goto i
al:
	dF = 2673
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dF)
	cl = d + 2
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a5 == 0 {
		L = cl
		ag = z
		ah = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a5 + 4
	dG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	L = cl
	ag = dG
	ah = f
	goto w
am:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ag)
	cp = L + 2
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a6 == 0 {
		a7 = cp
		a8 = ah
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a6 + 4
	a7 = cp
	a8 = ah
	goto x
bm:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(z)
	ct = d + 2
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a9 == 0 {
		ba = ct
		bb = f
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a9 + 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = e + o + g
	ba = ct
	bb = f
	goto K
d:
	if q < 161 {
		aa = q
		goto p
	}
	if uint32(q-2404) < 2 {
		aa = q
		goto p
	}
	if uint32(q-8204) < 2 {
		aa = q
		goto p
	}
	cD = q + Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cD
	aa = cD
p:
	if uint32(t) < uint32(i) {
		goto bn
	}
	cF = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = cF
	cG = int32(*(*int8)(unsafe.Add(a, uint32(b)+65)))
	cH = 1
	dO = cG + cH
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(dO)
	*(*uint16)(unsafe.Add(a, uint32(k+cG<<(uint(cH)%32)))) = uint16(aa)
	H = t
	I = p
	J = cF
	goto e
J:
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Y != 256 {
		q = G
		goto d
	}
	if p != 2381 {
		q = G
		goto d
	}
	if uint32(G-2384) < 4294967216 {
		q = G
		goto d
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[95]))))
	if dN&1 == 0 {
		q = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 256
	H = t
	I = 2381
	J = N
	goto e
bl:
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(cx)
	cy = t + 2
	cz = 2416
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bc == 0 {
		H = cy
		I = cz
		J = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bc + 4
	*(*int32)(unsafe.Add(a, uint32(bc))) = e + o + g - 1
	H = cy
	I = cz
	J = N
	goto e
bn:
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aa)
	cE = t + 2
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bd == 0 {
		H = cE
		I = p
		J = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bd + 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = e + o + g - 1
	H = cE
	I = p
	J = N
	goto e
S:
	cL = D + 1
	if uint32(cL) < uint32(P) {
		j = r
		e = cL
		u = n
		goto M
	}
	goto T
r:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+36)) = uint8(dZ)
	goto P
Q:
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ab)
	cP = s + 2
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bh == 0 {
		bj = cP
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bh + 4
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d2 ^ -1 + P
	bj = cP
	goto s
}
func Fn27451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bz, kh, b, ag, bA, cV, ki, cW, kj, kk, cX, kl, bB, km, kn, cY int32
	var as, bC, bD, cZ, ko, c0, kp, kq, kr, bE, ks, kt, c1, at, bF, bG int32
	var c2, ku, kv, kw, kx, bH, ky, kz, c3, bI, bJ, y, c4, z, c5, P int32
	var O, kA, kB, kC, kD, kE, kF, c6, kG, c7, bK, kH, r, bL, kI, kJ int32
	var c8, kK, bM, bN, A, c9, da, db, c, j, kL, dc, kM, dd, kN, de int32
	var df, kO, dg, kP, bO, kQ, dh, kR, kS, di, kT, kU, s, bP, kV, kW int32
	var dj, kX, bQ, bR, B, dk, dl, dm, d, k, kY, dn, kZ, do, k0, dp int32
	var dq, k1, dr, k2, bS, k3, ds, k4, k5, dt, k6, k7, t, bT, k8, k9 int32
	var du, la, bU, bV, C, dv, dw, dx, e, l, lb, dy, lc, dz, ld, dA int32
	var dB, le, dC, lf, bW, lg, dD, lh, li, dE, lj, lk, u, bX, ll, lm int32
	var dF, ln, bY, bZ, D, dG, dH, dI, f, n, lo, dJ, lp, dK, lq, dL int32
	var dM, lr, dN, ls, b0, lt, dO, lu, lv, dP, lw, lx, v, b1, ly, lz int32
	var dQ, lA, b2, b3, E, dR, dS, dT, g, o, lB, dU, lC, dV, lD, dW int32
	var dX, lE, dY, lF, b4, lG, dZ, lH, lI, d0, lJ, lK, w, b5, lL, lM int32
	var d1, lN, b6, b7, F, d2, d3, d4, h, p, lO, d5, lP, d6, lQ, d7 int32
	var d8, lR, d9, lS, b8, lT, ea, lU, lV, eb, lW, lX, x, b9, lY, lZ int32
	var ec, l4, ca, cb, G, ed, ee, ef, i, q, l5, eg, l6, eh, l7, ei int32
	var ej, l8, ek, l9, cc, ma, el, mb, mc, em, Q, en, au, cd, eo, md int32
	var R, ep, eq, me, mf, er, es, et, mg, mh, mi, ce, eu, ev, S, ew int32
	var av, cf, ex, mj, T, ey, ez, mk, ml, eA, eB, eC, mm, mn, mo, cg int32
	var eD, eE, U, eF, aw, ch, eG, mp, V, eH, eI, mq, mr, eJ, eK, eL int32
	var ms, mt, mu, ci, eM, eN, cj, ck, eO, eP, eQ, eR, mv, eS, eT, mw int32
	var eU, cl, eV, eW, eX, eY, eZ, e0, e1, mx, e2, e3, my, e4, cm, e5 int32
	var e6, e7, e8, e9, fa, mz, fb, fc, mA, fd, ax, mB, W, ay, az, fe int32
	var ff, aA, mC, mD, mE, fg, fh, mF, mG, mH, fi, fj, mI, mJ, mK, fk int32
	var fl, mL, mM, mN, fm, aB, aC, fn, fo, aD, mO, mP, mQ, fp, fq, mR int32
	var mS, mT, fr, fs, mU, mV, mW, ft, fu, mX, mY, mZ, fv, cn, co, fw int32
	var fx, fy, fz, m0, fA, fB, m1, fC, aE, m2, X, aF, aG, fD, fE, aH int32
	var m3, m4, m5, fF, fG, m6, m7, m8, fH, fI, m9, na, nb, fJ, fK, nc int32
	var nd, ne, fL, aI, aJ, fM, fN, aK, nf, ng, nh, fO, fP, ni, nj, nk int32
	var fQ, fR, nl, nm, nn, fS, fT, no, np, nq, fU, cp, cq, fV, fW, fX int32
	var fY, nr, fZ, f0, ns, f1, aL, nt, Y, aM, aN, f2, f3, aO, nu, nv int32
	var nw, f4, f5, nx, ny, nz, f6, f7, nA, nB, nC, f8, f9, nD, nE, nF int32
	var ga, aP, aQ, gb, gc, aR, nG, nH, nI, gd, ge, nJ, nK, nL, gf, gg int32
	var nM, nN, nO, gh, gi, nP, nQ, nR, gj, cr, cs, gk, gl, gm, gn, nS int32
	var gp, gq, nT, gr, aS, nU, Z, aT, aU, gs, gt, aV, nV, nW, nX, gu int32
	var gv, nY, nZ, n0, gw, gx, n1, n2, n3, gy, gz, n4, n5, n6, gA, aW int32
	var aX, gB, gC, aY, n7, n8, n9, gD, gE, oa, ob, oc, gF, gG, od, oe int32
	var of, gH, gI, og, oh, oi, gJ, ct, cu, gK, gL, gM, gN, oj, gO, gP int32
	var ok, gQ, aZ, gR, ah, gS, gT, a0, cv, gU, ol, gV, ai, gW, cw, om int32
	var gX, gY, on, oo, gZ, g0, op, cx, g1, g2, cy, cz, g3, g4, a1, g5 int32
	var g6, oq, g7, g8, or, g9, ha, aj, hb, hc, a2, cA, hd, os, he, ak int32
	var hf, cB, ot, hg, hh, ou, ov, hi, hj, ow, cC, hk, hl, cD, cE, hm int32
	var hn, a3, ho, hp, ox, hq, hr, oy, hs, a4, a5, ht, hu, a6, oz, oA int32
	var oB, hv, hw, oC, oD, oE, hx, hy, oF, oG, oH, hz, hA, oI, oJ, oK int32
	var hB, a7, a8, hC, hD, a9, oL, oM, oN, hE, hF, oO, oP, oQ, hG, hH int32
	var oR, oS, oT, hI, hJ, oU, oV, oW, hK, ba, bb, hL, hM, bc, oX, oY int32
	var oZ, hN, hO, o0, o1, o2, hP, hQ, o3, o4, o5, hR, hS, o6, o7, o8 int32
	var hT, bd, be, hU, hV, bf, o9, pa, pb, hW, hX, pc, pd, pe, hY, hZ int32
	var pf, pg, ph, h0, h1, pi, pj, pk, h2, bg, bh, h3, h4, bi, pl, pm int32
	var pn, h5, h6, po, pp, pq, h7, h8, pr, ps, pt, h9, ia, pu, pv, pw int32
	var ib, cF, cG, ic, id, ie, ig, px, ih, ii, py, ij, cH, ik, il, im int32
	var in, io, ip, iq, pz, ir, is, pA, it, cI, iu, iv, iw, ix, iy, iz int32
	var pB, iA, iB, pC, iC, cJ, cK, iD, iE, iF, iG, pD, iH, iI, pE, iJ int32
	var cL, al, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int32
	var iY, iZ, cM, bj, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, je, jf, jg, cN, bk, jh, ji, jj, jk, jl, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, cO, am, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, cP, cQ, cR, aa, an int32
	var bl, jP, jQ, jR, cS, jS, pF, jT, pG, pH, jU, jV, cT, ab, H, bm int32
	var bn, pI, pJ, jW, jX, pK, pL, jY, pM, ao, ac, pN, bo, pO, pP, pQ int32
	var jZ, pR, ap, ad, pS, bp, pT, pU, pV, j0, pW, aq, ae, pX, bq, pY int32
	var pZ, p0, j1, p1, ar, af, p2, br, p3, p4, p5, j2 int32
	var p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql int64
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB int64
	var j3, bs, bt, bu, bv, bw, cU, j4, j5, j6, qC, j7, j8, j9, I, J int64
	var K, L, N, bx, ka, by, kb, kc, kd, ke, kf, kg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kI, kJ, kK, kV, kW, kX, k8, k9, la, ll, lm, ln, ly, lz, lA, lL
	_, _, _, _, _ = lM, lN, lY, lZ, l4
	bz = 0
	kh = m.G0
	b = kh - 12320
	m.G0 = b
	p6 = *(*int64)(unsafe.Add(a, uint32(l2+1176)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l2+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l2+1160)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l2+1152)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p9
	ag = l2
	bA = bz
	for {
		cV = b + 9248 + bA
		ki = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
		cW = ag + 1
		kj = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
		kk = ki | kj<<8&3840
		*(*uint16)(unsafe.Add(a, uint32(cV))) = uint16(kk)
		cX = 2
		kl = int32(*(*uint8)(unsafe.Add(a, uint32(ag+cX))))
		bB = 4
		km = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
		kn = kl<<(uint(bB)%32) | int32(uint32(km)>>(uint(bB)%32))
		*(*uint16)(unsafe.Add(a, uint32(cV+cX))) = uint16(kn)
		cY = bA + bB
		if cY != 512 {
			ag = ag + 3
			bA = cY
			continue
		}
		break
		break
	}
	as = b + 9762
	bC = 0
	for {
		bD = l2 + bC
		cZ = bD + 385
		ko = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
		c0 = 384
		kp = int32(*(*uint8)(unsafe.Add(a, uint32(bD+c0))))
		kq = ko<<8&3840 | kp
		*(*uint16)(unsafe.Add(a, uint32(as-2))) = uint16(kq)
		kr = int32(*(*uint8)(unsafe.Add(a, uint32(bD+386))))
		bE = 4
		ks = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
		kt = kr<<(uint(bE)%32) | int32(uint32(ks)>>(uint(bE)%32))
		*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(kt)
		c1 = bC + 3
		if c1 != c0 {
			as = as + bE
			bC = c1
			continue
		}
		break
		break
	}
	at = b + 10274
	bF = 0
	for {
		bG = l2 + bF
		c2 = bG + 769
		ku = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
		kv = int32(*(*uint8)(unsafe.Add(a, uint32(bG+768))))
		kw = ku<<8&3840 | kv
		*(*uint16)(unsafe.Add(a, uint32(at-2))) = uint16(kw)
		kx = int32(*(*uint8)(unsafe.Add(a, uint32(bG+770))))
		bH = 4
		ky = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
		kz = kx<<(uint(bH)%32) | int32(uint32(ky)>>(uint(bH)%32))
		*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(kz)
		c3 = bF + 3
		if c3 != 384 {
			at = at + bH
			bF = c3
			continue
		}
		break
		break
	}
	bI = l1
	bJ = bz
	for {
		y = b + 544 + bJ
		c4 = 0
		z = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
		if z < c4 {
			c5 = 1665
		} else {
			c5 = c4
		}
		*(*uint16)(unsafe.Add(a, uint32(y+14))) = uint16(c5)
		P = 31
		O = 1665
		kA = z << 25 >> (uint(P) % 32) & O
		*(*uint16)(unsafe.Add(a, uint32(y+12))) = uint16(kA)
		kB = z << 26 >> (uint(P) % 32) & O
		*(*uint16)(unsafe.Add(a, uint32(y+10))) = uint16(kB)
		kC = z << 27 >> (uint(P) % 32) & O
		*(*uint16)(unsafe.Add(a, uint32(y+8))) = uint16(kC)
		kD = z << 28 >> (uint(P) % 32) & O
		*(*uint16)(unsafe.Add(a, uint32(y+6))) = uint16(kD)
		kE = z << 29 >> (uint(P) % 32) & O
		*(*uint16)(unsafe.Add(a, uint32(y+4))) = uint16(kE)
		kF = z << 30 >> (uint(P) % 32) & O
		*(*uint16)(unsafe.Add(a, uint32(y+2))) = uint16(kF)
		c6 = 1
		kG = (0 - z&c6) & O
		*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(kG)
		c7 = bJ + 16
		if c7 != 512 {
			bI = bI + c6
			bJ = c7
			continue
		}
		break
		break
	}
	Fn27445(m, b+3104, b, 1)
	a = m.M
	bK = 0
	kH = m.G0
	r = kH - 432
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(bK)
	qa = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(r))) = qd
	bL = r + 48
	kI = Fn27533(m, bL)
	a = m.M
	kJ = Fn27536(m, bL, r, 33)
	a = m.M
	c8 = r + 304
	kK = Fn27537(m, bL, c8, 128)
	a = m.M
	bM = c8
	bN = bK
	for {
		A = b + 10784 + bN
		c9 = 14
		da = *(*int32)(unsafe.Add(a, uint32(bM)))
		db = 1431655765
		c = int32(uint32(da)>>1)&db + da&db
		j = 3
		kL = int32(uint32(c)>>28)&j - int32(uint32(c)>>30)
		*(*uint16)(unsafe.Add(a, uint32(A+c9))) = uint16(kL)
		dc = 12
		kM = int32(uint32(c)>>24)&j - int32(uint32(c)>>26)&j
		*(*uint16)(unsafe.Add(a, uint32(A+dc))) = uint16(kM)
		dd = 10
		kN = int32(uint32(c)>>20)&j - int32(uint32(c)>>22)&j
		*(*uint16)(unsafe.Add(a, uint32(A+dd))) = uint16(kN)
		de = 8
		df = 16
		kO = int32(uint32(c)>>(uint(df)%32))&j - int32(uint32(c)>>18)&j
		*(*uint16)(unsafe.Add(a, uint32(A+de))) = uint16(kO)
		dg = 6
		kP = int32(uint32(c)>>(uint(dc)%32))&j - int32(uint32(c)>>(uint(c9)%32))&j
		*(*uint16)(unsafe.Add(a, uint32(A+dg))) = uint16(kP)
		bO = 4
		kQ = int32(uint32(c)>>(uint(de)%32))&j - int32(uint32(c)>>(uint(dd)%32))&j
		*(*uint16)(unsafe.Add(a, uint32(A+bO))) = uint16(kQ)
		dh = 2
		kR = int32(uint32(c)>>(uint(bO)%32))&j - int32(uint32(c)>>(uint(dg)%32))&j
		*(*uint16)(unsafe.Add(a, uint32(A+dh))) = uint16(kR)
		kS = c&j - int32(uint32(c)>>(uint(dh)%32))&j
		*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(kS)
		di = bN + df
		if di != 512 {
			bM = bM + bO
			bN = di
			continue
		}
		break
		break
	}
	Fn27550(m, r+48, 256)
	a = m.M
	Fn27550(m, r+304, 128)
	a = m.M
	m.G0 = r + 432
	kT = 1
	kU = m.G0
	s = kU - 432
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+32)) = uint8(kT)
	qe = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(s))) = qh
	bP = s + 48
	kV = Fn27533(m, bP)
	a = m.M
	kW = Fn27536(m, bP, s, 33)
	a = m.M
	dj = s + 304
	kX = Fn27537(m, bP, dj, 128)
	a = m.M
	bQ = dj
	bR = 0
	for {
		B = b + 11296 + bR
		dk = 14
		dl = *(*int32)(unsafe.Add(a, uint32(bQ)))
		dm = 1431655765
		d = int32(uint32(dl)>>1)&dm + dl&dm
		k = 3
		kY = int32(uint32(d)>>28)&k - int32(uint32(d)>>30)
		*(*uint16)(unsafe.Add(a, uint32(B+dk))) = uint16(kY)
		dn = 12
		kZ = int32(uint32(d)>>24)&k - int32(uint32(d)>>26)&k
		*(*uint16)(unsafe.Add(a, uint32(B+dn))) = uint16(kZ)
		do = 10
		k0 = int32(uint32(d)>>20)&k - int32(uint32(d)>>22)&k
		*(*uint16)(unsafe.Add(a, uint32(B+do))) = uint16(k0)
		dp = 8
		dq = 16
		k1 = int32(uint32(d)>>(uint(dq)%32))&k - int32(uint32(d)>>18)&k
		*(*uint16)(unsafe.Add(a, uint32(B+dp))) = uint16(k1)
		dr = 6
		k2 = int32(uint32(d)>>(uint(dn)%32))&k - int32(uint32(d)>>(uint(dk)%32))&k
		*(*uint16)(unsafe.Add(a, uint32(B+dr))) = uint16(k2)
		bS = 4
		k3 = int32(uint32(d)>>(uint(dp)%32))&k - int32(uint32(d)>>(uint(do)%32))&k
		*(*uint16)(unsafe.Add(a, uint32(B+bS))) = uint16(k3)
		ds = 2
		k4 = int32(uint32(d)>>(uint(bS)%32))&k - int32(uint32(d)>>(uint(dr)%32))&k
		*(*uint16)(unsafe.Add(a, uint32(B+ds))) = uint16(k4)
		k5 = d&k - int32(uint32(d)>>(uint(ds)%32))&k
		*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(k5)
		dt = bR + dq
		if dt != 512 {
			bQ = bQ + bS
			bR = dt
			continue
		}
		break
		break
	}
	Fn27550(m, s+48, 256)
	a = m.M
	Fn27550(m, s+304, 128)
	a = m.M
	m.G0 = s + 432
	k6 = 2
	k7 = m.G0
	t = k7 - 432
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+32)) = uint8(k6)
	qi = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(t))) = ql
	bT = t + 48
	k8 = Fn27533(m, bT)
	a = m.M
	k9 = Fn27536(m, bT, t, 33)
	a = m.M
	du = t + 304
	la = Fn27537(m, bT, du, 128)
	a = m.M
	bU = du
	bV = 0
	for {
		C = b + 11808 + bV
		dv = 14
		dw = *(*int32)(unsafe.Add(a, uint32(bU)))
		dx = 1431655765
		e = int32(uint32(dw)>>1)&dx + dw&dx
		l = 3
		lb = int32(uint32(e)>>28)&l - int32(uint32(e)>>30)
		*(*uint16)(unsafe.Add(a, uint32(C+dv))) = uint16(lb)
		dy = 12
		lc = int32(uint32(e)>>24)&l - int32(uint32(e)>>26)&l
		*(*uint16)(unsafe.Add(a, uint32(C+dy))) = uint16(lc)
		dz = 10
		ld = int32(uint32(e)>>20)&l - int32(uint32(e)>>22)&l
		*(*uint16)(unsafe.Add(a, uint32(C+dz))) = uint16(ld)
		dA = 8
		dB = 16
		le = int32(uint32(e)>>(uint(dB)%32))&l - int32(uint32(e)>>18)&l
		*(*uint16)(unsafe.Add(a, uint32(C+dA))) = uint16(le)
		dC = 6
		lf = int32(uint32(e)>>(uint(dy)%32))&l - int32(uint32(e)>>(uint(dv)%32))&l
		*(*uint16)(unsafe.Add(a, uint32(C+dC))) = uint16(lf)
		bW = 4
		lg = int32(uint32(e)>>(uint(dA)%32))&l - int32(uint32(e)>>(uint(dz)%32))&l
		*(*uint16)(unsafe.Add(a, uint32(C+bW))) = uint16(lg)
		dD = 2
		lh = int32(uint32(e)>>(uint(bW)%32))&l - int32(uint32(e)>>(uint(dC)%32))&l
		*(*uint16)(unsafe.Add(a, uint32(C+dD))) = uint16(lh)
		li = e&l - int32(uint32(e)>>(uint(dD)%32))&l
		*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(li)
		dE = bV + dB
		if dE != 512 {
			bU = bU + bW
			bV = dE
			continue
		}
		break
		break
	}
	Fn27550(m, t+48, 256)
	a = m.M
	Fn27550(m, t+304, 128)
	a = m.M
	m.G0 = t + 432
	lj = 3
	lk = m.G0
	u = lk - 432
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(lj)
	qm = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(u))) = qp
	bX = u + 48
	ll = Fn27533(m, bX)
	a = m.M
	lm = Fn27536(m, bX, u, 33)
	a = m.M
	dF = u + 304
	ln = Fn27537(m, bX, dF, 128)
	a = m.M
	bY = dF
	bZ = 0
	for {
		D = b + 7712 + bZ
		dG = 14
		dH = *(*int32)(unsafe.Add(a, uint32(bY)))
		dI = 1431655765
		f = int32(uint32(dH)>>1)&dI + dH&dI
		n = 3
		lo = int32(uint32(f)>>28)&n - int32(uint32(f)>>30)
		*(*uint16)(unsafe.Add(a, uint32(D+dG))) = uint16(lo)
		dJ = 12
		lp = int32(uint32(f)>>24)&n - int32(uint32(f)>>26)&n
		*(*uint16)(unsafe.Add(a, uint32(D+dJ))) = uint16(lp)
		dK = 10
		lq = int32(uint32(f)>>20)&n - int32(uint32(f)>>22)&n
		*(*uint16)(unsafe.Add(a, uint32(D+dK))) = uint16(lq)
		dL = 8
		dM = 16
		lr = int32(uint32(f)>>(uint(dM)%32))&n - int32(uint32(f)>>18)&n
		*(*uint16)(unsafe.Add(a, uint32(D+dL))) = uint16(lr)
		dN = 6
		ls = int32(uint32(f)>>(uint(dJ)%32))&n - int32(uint32(f)>>(uint(dG)%32))&n
		*(*uint16)(unsafe.Add(a, uint32(D+dN))) = uint16(ls)
		b0 = 4
		lt = int32(uint32(f)>>(uint(dL)%32))&n - int32(uint32(f)>>(uint(dK)%32))&n
		*(*uint16)(unsafe.Add(a, uint32(D+b0))) = uint16(lt)
		dO = 2
		lu = int32(uint32(f)>>(uint(b0)%32))&n - int32(uint32(f)>>(uint(dN)%32))&n
		*(*uint16)(unsafe.Add(a, uint32(D+dO))) = uint16(lu)
		lv = f&n - int32(uint32(f)>>(uint(dO)%32))&n
		*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(lv)
		dP = bZ + dM
		if dP != 512 {
			bY = bY + b0
			bZ = dP
			continue
		}
		break
		break
	}
	Fn27550(m, u+48, 256)
	a = m.M
	Fn27550(m, u+304, 128)
	a = m.M
	m.G0 = u + 432
	lw = 4
	lx = m.G0
	v = lx - 432
	m.G0 = v
	*(*uint8)(unsafe.Add(a, uint32(v)+32)) = uint8(lw)
	qq = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(v))) = qt
	b1 = v + 48
	ly = Fn27533(m, b1)
	a = m.M
	lz = Fn27536(m, b1, v, 33)
	a = m.M
	dQ = v + 304
	lA = Fn27537(m, b1, dQ, 128)
	a = m.M
	b2 = dQ
	b3 = 0
	for {
		E = b + 8224 + b3
		dR = 14
		dS = *(*int32)(unsafe.Add(a, uint32(b2)))
		dT = 1431655765
		g = int32(uint32(dS)>>1)&dT + dS&dT
		o = 3
		lB = int32(uint32(g)>>28)&o - int32(uint32(g)>>30)
		*(*uint16)(unsafe.Add(a, uint32(E+dR))) = uint16(lB)
		dU = 12
		lC = int32(uint32(g)>>24)&o - int32(uint32(g)>>26)&o
		*(*uint16)(unsafe.Add(a, uint32(E+dU))) = uint16(lC)
		dV = 10
		lD = int32(uint32(g)>>20)&o - int32(uint32(g)>>22)&o
		*(*uint16)(unsafe.Add(a, uint32(E+dV))) = uint16(lD)
		dW = 8
		dX = 16
		lE = int32(uint32(g)>>(uint(dX)%32))&o - int32(uint32(g)>>18)&o
		*(*uint16)(unsafe.Add(a, uint32(E+dW))) = uint16(lE)
		dY = 6
		lF = int32(uint32(g)>>(uint(dU)%32))&o - int32(uint32(g)>>(uint(dR)%32))&o
		*(*uint16)(unsafe.Add(a, uint32(E+dY))) = uint16(lF)
		b4 = 4
		lG = int32(uint32(g)>>(uint(dW)%32))&o - int32(uint32(g)>>(uint(dV)%32))&o
		*(*uint16)(unsafe.Add(a, uint32(E+b4))) = uint16(lG)
		dZ = 2
		lH = int32(uint32(g)>>(uint(b4)%32))&o - int32(uint32(g)>>(uint(dY)%32))&o
		*(*uint16)(unsafe.Add(a, uint32(E+dZ))) = uint16(lH)
		lI = g&o - int32(uint32(g)>>(uint(dZ)%32))&o
		*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(lI)
		d0 = b3 + dX
		if d0 != 512 {
			b2 = b2 + b4
			b3 = d0
			continue
		}
		break
		break
	}
	Fn27550(m, v+48, 256)
	a = m.M
	Fn27550(m, v+304, 128)
	a = m.M
	m.G0 = v + 432
	lJ = 5
	lK = m.G0
	w = lK - 432
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+32)) = uint8(lJ)
	qu = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(w))) = qx
	b5 = w + 48
	lL = Fn27533(m, b5)
	a = m.M
	lM = Fn27536(m, b5, w, 33)
	a = m.M
	d1 = w + 304
	lN = Fn27537(m, b5, d1, 128)
	a = m.M
	b6 = d1
	b7 = 0
	for {
		F = b + 8736 + b7
		d2 = 14
		d3 = *(*int32)(unsafe.Add(a, uint32(b6)))
		d4 = 1431655765
		h = int32(uint32(d3)>>1)&d4 + d3&d4
		p = 3
		lO = int32(uint32(h)>>28)&p - int32(uint32(h)>>30)
		*(*uint16)(unsafe.Add(a, uint32(F+d2))) = uint16(lO)
		d5 = 12
		lP = int32(uint32(h)>>24)&p - int32(uint32(h)>>26)&p
		*(*uint16)(unsafe.Add(a, uint32(F+d5))) = uint16(lP)
		d6 = 10
		lQ = int32(uint32(h)>>20)&p - int32(uint32(h)>>22)&p
		*(*uint16)(unsafe.Add(a, uint32(F+d6))) = uint16(lQ)
		d7 = 8
		d8 = 16
		lR = int32(uint32(h)>>(uint(d8)%32))&p - int32(uint32(h)>>18)&p
		*(*uint16)(unsafe.Add(a, uint32(F+d7))) = uint16(lR)
		d9 = 6
		lS = int32(uint32(h)>>(uint(d5)%32))&p - int32(uint32(h)>>(uint(d2)%32))&p
		*(*uint16)(unsafe.Add(a, uint32(F+d9))) = uint16(lS)
		b8 = 4
		lT = int32(uint32(h)>>(uint(d7)%32))&p - int32(uint32(h)>>(uint(d6)%32))&p
		*(*uint16)(unsafe.Add(a, uint32(F+b8))) = uint16(lT)
		ea = 2
		lU = int32(uint32(h)>>(uint(b8)%32))&p - int32(uint32(h)>>(uint(d9)%32))&p
		*(*uint16)(unsafe.Add(a, uint32(F+ea))) = uint16(lU)
		lV = h&p - int32(uint32(h)>>(uint(ea)%32))&p
		*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(lV)
		eb = b7 + d8
		if eb != 512 {
			b6 = b6 + b8
			b7 = eb
			continue
		}
		break
		break
	}
	Fn27550(m, w+48, 256)
	a = m.M
	Fn27550(m, w+304, 128)
	a = m.M
	m.G0 = w + 432
	lW = 6
	lX = m.G0
	x = lX - 432
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+32)) = uint8(lW)
	qy = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(x))) = qB
	b9 = x + 48
	lY = Fn27533(m, b9)
	a = m.M
	lZ = Fn27536(m, b9, x, 33)
	a = m.M
	ec = x + 304
	l4 = Fn27537(m, b9, ec, 128)
	a = m.M
	ca = ec
	cb = 0
	for {
		G = b + 32 + cb
		ed = 14
		ee = *(*int32)(unsafe.Add(a, uint32(ca)))
		ef = 1431655765
		i = int32(uint32(ee)>>1)&ef + ee&ef
		q = 3
		l5 = int32(uint32(i)>>28)&q - int32(uint32(i)>>30)
		*(*uint16)(unsafe.Add(a, uint32(G+ed))) = uint16(l5)
		eg = 12
		l6 = int32(uint32(i)>>24)&q - int32(uint32(i)>>26)&q
		*(*uint16)(unsafe.Add(a, uint32(G+eg))) = uint16(l6)
		eh = 10
		l7 = int32(uint32(i)>>20)&q - int32(uint32(i)>>22)&q
		*(*uint16)(unsafe.Add(a, uint32(G+eh))) = uint16(l7)
		ei = 8
		ej = 16
		l8 = int32(uint32(i)>>(uint(ej)%32))&q - int32(uint32(i)>>18)&q
		*(*uint16)(unsafe.Add(a, uint32(G+ei))) = uint16(l8)
		ek = 6
		l9 = int32(uint32(i)>>(uint(eg)%32))&q - int32(uint32(i)>>(uint(ed)%32))&q
		*(*uint16)(unsafe.Add(a, uint32(G+ek))) = uint16(l9)
		cc = 4
		ma = int32(uint32(i)>>(uint(ei)%32))&q - int32(uint32(i)>>(uint(eh)%32))&q
		*(*uint16)(unsafe.Add(a, uint32(G+cc))) = uint16(ma)
		el = 2
		mb = int32(uint32(i)>>(uint(cc)%32))&q - int32(uint32(i)>>(uint(ek)%32))&q
		*(*uint16)(unsafe.Add(a, uint32(G+el))) = uint16(mb)
		mc = i&q - int32(uint32(i)>>(uint(el)%32))&q
		*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(mc)
		em = cb + ej
		if em != 512 {
			ca = ca + cc
			cb = em
			continue
		}
		break
		break
	}
	Fn27550(m, x+48, 256)
	a = m.M
	Fn27550(m, x+304, 128)
	a = m.M
	m.G0 = x + 432
	Q = 128
	en = 1
	for {
		au = 0
		cd = en
		for {
			eo = 1
			md = int32(*(*int16)(unsafe.Add(a, uint32(cd<<(uint(eo)%32))+uint32(_consts[96]))))
			R = b + 10784 + au<<(uint(eo)%32)
			ep = au
			for {
				eq = R + Q<<1
				me = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
				mf = int32(*(*int16)(unsafe.Add(a, uint32(eq))))
				er = mf * md
				es = 16
				et = int32(uint32(er*-218038272>>(uint(es)%32)*-3329+er) >> (uint(es) % 32))
				mg = me - et
				*(*uint16)(unsafe.Add(a, uint32(eq))) = uint16(mg)
				mh = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
				mi = mh + et
				*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(mi)
				ce = ep + 1
				if uint32(ce) < uint32(Q+au) {
					R = R + 2
					ep = ce
					continue
				}
				break
				break
			}
			eu = cd + 1
			ev = Q + ce
			if uint32(ev) < 256 {
				au = ev
				cd = eu
				continue
			}
			break
			break
		}
		if 3 < uint32(Q) {
			Q = int32(uint32(Q) >> 1)
			en = eu
			continue
		}
		break
		break
	}
	S = 128
	ew = 1
	for {
		av = 0
		cf = ew
		for {
			ex = 1
			mj = int32(*(*int16)(unsafe.Add(a, uint32(cf<<(uint(ex)%32))+uint32(_consts[96]))))
			T = b + 11296 + av<<(uint(ex)%32)
			ey = av
			for {
				ez = T + S<<1
				mk = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
				ml = int32(*(*int16)(unsafe.Add(a, uint32(ez))))
				eA = ml * mj
				eB = 16
				eC = int32(uint32(eA*-218038272>>(uint(eB)%32)*-3329+eA) >> (uint(eB) % 32))
				mm = mk - eC
				*(*uint16)(unsafe.Add(a, uint32(ez))) = uint16(mm)
				mn = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
				mo = mn + eC
				*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(mo)
				cg = ey + 1
				if uint32(cg) < uint32(S+av) {
					T = T + 2
					ey = cg
					continue
				}
				break
				break
			}
			eD = cf + 1
			eE = S + cg
			if uint32(eE) < 256 {
				av = eE
				cf = eD
				continue
			}
			break
			break
		}
		if 3 < uint32(S) {
			S = int32(uint32(S) >> 1)
			ew = eD
			continue
		}
		break
		break
	}
	U = 128
	eF = 1
	for {
		aw = 0
		ch = eF
		for {
			eG = 1
			mp = int32(*(*int16)(unsafe.Add(a, uint32(ch<<(uint(eG)%32))+uint32(_consts[96]))))
			V = b + 11808 + aw<<(uint(eG)%32)
			eH = aw
			for {
				eI = V + U<<1
				mq = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
				mr = int32(*(*int16)(unsafe.Add(a, uint32(eI))))
				eJ = mr * mp
				eK = 16
				eL = int32(uint32(eJ*-218038272>>(uint(eK)%32)*-3329+eJ) >> (uint(eK) % 32))
				ms = mq - eL
				*(*uint16)(unsafe.Add(a, uint32(eI))) = uint16(ms)
				mt = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
				mu = mt + eL
				*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(mu)
				ci = eH + 1
				if uint32(ci) < uint32(U+aw) {
					V = V + 2
					eH = ci
					continue
				}
				break
				break
			}
			eM = ch + 1
			eN = U + ci
			if uint32(eN) < 256 {
				aw = eN
				ch = eM
				continue
			}
			break
			break
		}
		if 3 < uint32(U) {
			U = int32(uint32(U) >> 1)
			eF = eM
			continue
		}
		break
		break
	}
	cj = bK
	for {
		ck = b + 10784 + cj
		eO = int32(*(*int16)(unsafe.Add(a, uint32(ck))))
		eP = 20159
		eQ = 26
		eR = -3329
		mv = eO*eP>>(uint(eQ)%32)*eR + eO
		*(*uint16)(unsafe.Add(a, uint32(ck))) = uint16(mv)
		eS = ck + 2
		eT = int32(*(*int16)(unsafe.Add(a, uint32(eS))))
		mw = eT*eP>>(uint(eQ)%32)*eR + eT
		*(*uint16)(unsafe.Add(a, uint32(eS))) = uint16(mw)
		eU = cj + 4
		if eU != 512 {
			cj = eU
			continue
		}
		break
		break
	}
	cl = 0
	for {
		eV = b + 10784 + cl
		eW = 512
		eX = eV + eW
		eY = int32(*(*int16)(unsafe.Add(a, uint32(eX))))
		eZ = 20159
		e0 = 26
		e1 = -3329
		mx = eY*eZ>>(uint(e0)%32)*e1 + eY
		*(*uint16)(unsafe.Add(a, uint32(eX))) = uint16(mx)
		e2 = eV + 514
		e3 = int32(*(*int16)(unsafe.Add(a, uint32(e2))))
		my = e3*eZ>>(uint(e0)%32)*e1 + e3
		*(*uint16)(unsafe.Add(a, uint32(e2))) = uint16(my)
		e4 = cl + 4
		if e4 != eW {
			cl = e4
			continue
		}
		break
		break
	}
	cm = 0
	for {
		e5 = b + 10784 + cm
		e6 = e5 + 1024
		e7 = int32(*(*int16)(unsafe.Add(a, uint32(e6))))
		e8 = 20159
		e9 = 26
		fa = -3329
		mz = e7*e8>>(uint(e9)%32)*fa + e7
		*(*uint16)(unsafe.Add(a, uint32(e6))) = uint16(mz)
		fb = e5 + 1026
		fc = int32(*(*int16)(unsafe.Add(a, uint32(fb))))
		mA = fc*e8>>(uint(e9)%32)*fa + fc
		*(*uint16)(unsafe.Add(a, uint32(fb))) = uint16(mA)
		fd = cm + 4
		if fd != 512 {
			cm = fd
			continue
		}
		break
		break
	}
	ax = b + 1568
	mB = m.G0
	W = mB - 512
	m.G0 = W
	Fn27453(m, ax, b+3104, b+10784)
	a = m.M
	Fn27453(m, W, b+3616, b+11296)
	a = m.M
	ay = -512
	for {
		az = ax + ay
		fe = 512
		ff = az + fe
		aA = ay + W
		mC = int32(*(*uint16)(unsafe.Add(a, uint32(aA+fe))))
		mD = int32(*(*uint16)(unsafe.Add(a, uint32(ff))))
		mE = mC + mD
		*(*uint16)(unsafe.Add(a, uint32(ff))) = uint16(mE)
		fg = 514
		fh = az + fg
		mF = int32(*(*uint16)(unsafe.Add(a, uint32(aA+fg))))
		mG = int32(*(*uint16)(unsafe.Add(a, uint32(fh))))
		mH = mF + mG
		*(*uint16)(unsafe.Add(a, uint32(fh))) = uint16(mH)
		fi = 516
		fj = az + fi
		mI = int32(*(*uint16)(unsafe.Add(a, uint32(aA+fi))))
		mJ = int32(*(*uint16)(unsafe.Add(a, uint32(fj))))
		mK = mI + mJ
		*(*uint16)(unsafe.Add(a, uint32(fj))) = uint16(mK)
		fk = 518
		fl = az + fk
		mL = int32(*(*uint16)(unsafe.Add(a, uint32(aA+fk))))
		mM = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
		mN = mL + mM
		*(*uint16)(unsafe.Add(a, uint32(fl))) = uint16(mN)
		fm = ay + 8
		if fm != 0 {
			ay = fm
			continue
		}
		break
		break
	}
	Fn27453(m, W, b+4128, b+11808)
	a = m.M
	aB = -512
	for {
		aC = ax + aB
		fn = 512
		fo = aC + fn
		aD = aB + W
		mO = int32(*(*uint16)(unsafe.Add(a, uint32(aD+fn))))
		mP = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
		mQ = mO + mP
		*(*uint16)(unsafe.Add(a, uint32(fo))) = uint16(mQ)
		fp = 514
		fq = aC + fp
		mR = int32(*(*uint16)(unsafe.Add(a, uint32(aD+fp))))
		mS = int32(*(*uint16)(unsafe.Add(a, uint32(fq))))
		mT = mR + mS
		*(*uint16)(unsafe.Add(a, uint32(fq))) = uint16(mT)
		fr = 516
		fs = aC + fr
		mU = int32(*(*uint16)(unsafe.Add(a, uint32(aD+fr))))
		mV = int32(*(*uint16)(unsafe.Add(a, uint32(fs))))
		mW = mU + mV
		*(*uint16)(unsafe.Add(a, uint32(fs))) = uint16(mW)
		ft = 518
		fu = aC + ft
		mX = int32(*(*uint16)(unsafe.Add(a, uint32(aD+ft))))
		mY = int32(*(*uint16)(unsafe.Add(a, uint32(fu))))
		mZ = mX + mY
		*(*uint16)(unsafe.Add(a, uint32(fu))) = uint16(mZ)
		fv = aB + 8
		if fv != 0 {
			aB = fv
			continue
		}
		break
		break
	}
	cn = 0
	for {
		co = ax + cn
		fw = int32(*(*int16)(unsafe.Add(a, uint32(co))))
		fx = 20159
		fy = 26
		fz = -3329
		m0 = fw*fx>>(uint(fy)%32)*fz + fw
		*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(m0)
		fA = co + 2
		fB = int32(*(*int16)(unsafe.Add(a, uint32(fA))))
		m1 = fB*fx>>(uint(fy)%32)*fz + fB
		*(*uint16)(unsafe.Add(a, uint32(fA))) = uint16(m1)
		fC = cn + 4
		if fC != 512 {
			cn = fC
			continue
		}
		break
		break
	}
	m.G0 = W + 512
	aE = b + 2080
	m2 = m.G0
	X = m2 - 512
	m.G0 = X
	Fn27453(m, aE, b+4640, b+10784)
	a = m.M
	Fn27453(m, X, b+5152, b+11296)
	a = m.M
	aF = -512
	for {
		aG = aE + aF
		fD = 512
		fE = aG + fD
		aH = aF + X
		m3 = int32(*(*uint16)(unsafe.Add(a, uint32(aH+fD))))
		m4 = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
		m5 = m3 + m4
		*(*uint16)(unsafe.Add(a, uint32(fE))) = uint16(m5)
		fF = 514
		fG = aG + fF
		m6 = int32(*(*uint16)(unsafe.Add(a, uint32(aH+fF))))
		m7 = int32(*(*uint16)(unsafe.Add(a, uint32(fG))))
		m8 = m6 + m7
		*(*uint16)(unsafe.Add(a, uint32(fG))) = uint16(m8)
		fH = 516
		fI = aG + fH
		m9 = int32(*(*uint16)(unsafe.Add(a, uint32(aH+fH))))
		na = int32(*(*uint16)(unsafe.Add(a, uint32(fI))))
		nb = m9 + na
		*(*uint16)(unsafe.Add(a, uint32(fI))) = uint16(nb)
		fJ = 518
		fK = aG + fJ
		nc = int32(*(*uint16)(unsafe.Add(a, uint32(aH+fJ))))
		nd = int32(*(*uint16)(unsafe.Add(a, uint32(fK))))
		ne = nc + nd
		*(*uint16)(unsafe.Add(a, uint32(fK))) = uint16(ne)
		fL = aF + 8
		if fL != 0 {
			aF = fL
			continue
		}
		break
		break
	}
	Fn27453(m, X, b+5664, b+11808)
	a = m.M
	aI = -512
	for {
		aJ = aE + aI
		fM = 512
		fN = aJ + fM
		aK = aI + X
		nf = int32(*(*uint16)(unsafe.Add(a, uint32(aK+fM))))
		ng = int32(*(*uint16)(unsafe.Add(a, uint32(fN))))
		nh = nf + ng
		*(*uint16)(unsafe.Add(a, uint32(fN))) = uint16(nh)
		fO = 514
		fP = aJ + fO
		ni = int32(*(*uint16)(unsafe.Add(a, uint32(aK+fO))))
		nj = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
		nk = ni + nj
		*(*uint16)(unsafe.Add(a, uint32(fP))) = uint16(nk)
		fQ = 516
		fR = aJ + fQ
		nl = int32(*(*uint16)(unsafe.Add(a, uint32(aK+fQ))))
		nm = int32(*(*uint16)(unsafe.Add(a, uint32(fR))))
		nn = nl + nm
		*(*uint16)(unsafe.Add(a, uint32(fR))) = uint16(nn)
		fS = 518
		fT = aJ + fS
		no = int32(*(*uint16)(unsafe.Add(a, uint32(aK+fS))))
		np = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
		nq = no + np
		*(*uint16)(unsafe.Add(a, uint32(fT))) = uint16(nq)
		fU = aI + 8
		if fU != 0 {
			aI = fU
			continue
		}
		break
		break
	}
	cp = 0
	for {
		cq = aE + cp
		fV = int32(*(*int16)(unsafe.Add(a, uint32(cq))))
		fW = 20159
		fX = 26
		fY = -3329
		nr = fV*fW>>(uint(fX)%32)*fY + fV
		*(*uint16)(unsafe.Add(a, uint32(cq))) = uint16(nr)
		fZ = cq + 2
		f0 = int32(*(*int16)(unsafe.Add(a, uint32(fZ))))
		ns = f0*fW>>(uint(fX)%32)*fY + f0
		*(*uint16)(unsafe.Add(a, uint32(fZ))) = uint16(ns)
		f1 = cp + 4
		if f1 != 512 {
			cp = f1
			continue
		}
		break
		break
	}
	m.G0 = X + 512
	aL = b + 2592
	nt = m.G0
	Y = nt - 512
	m.G0 = Y
	Fn27453(m, aL, b+6176, b+10784)
	a = m.M
	Fn27453(m, Y, b+6688, b+11296)
	a = m.M
	aM = -512
	for {
		aN = aL + aM
		f2 = 512
		f3 = aN + f2
		aO = aM + Y
		nu = int32(*(*uint16)(unsafe.Add(a, uint32(aO+f2))))
		nv = int32(*(*uint16)(unsafe.Add(a, uint32(f3))))
		nw = nu + nv
		*(*uint16)(unsafe.Add(a, uint32(f3))) = uint16(nw)
		f4 = 514
		f5 = aN + f4
		nx = int32(*(*uint16)(unsafe.Add(a, uint32(aO+f4))))
		ny = int32(*(*uint16)(unsafe.Add(a, uint32(f5))))
		nz = nx + ny
		*(*uint16)(unsafe.Add(a, uint32(f5))) = uint16(nz)
		f6 = 516
		f7 = aN + f6
		nA = int32(*(*uint16)(unsafe.Add(a, uint32(aO+f6))))
		nB = int32(*(*uint16)(unsafe.Add(a, uint32(f7))))
		nC = nA + nB
		*(*uint16)(unsafe.Add(a, uint32(f7))) = uint16(nC)
		f8 = 518
		f9 = aN + f8
		nD = int32(*(*uint16)(unsafe.Add(a, uint32(aO+f8))))
		nE = int32(*(*uint16)(unsafe.Add(a, uint32(f9))))
		nF = nD + nE
		*(*uint16)(unsafe.Add(a, uint32(f9))) = uint16(nF)
		ga = aM + 8
		if ga != 0 {
			aM = ga
			continue
		}
		break
		break
	}
	Fn27453(m, Y, b+7200, b+11808)
	a = m.M
	aP = -512
	for {
		aQ = aL + aP
		gb = 512
		gc = aQ + gb
		aR = aP + Y
		nG = int32(*(*uint16)(unsafe.Add(a, uint32(aR+gb))))
		nH = int32(*(*uint16)(unsafe.Add(a, uint32(gc))))
		nI = nG + nH
		*(*uint16)(unsafe.Add(a, uint32(gc))) = uint16(nI)
		gd = 514
		ge = aQ + gd
		nJ = int32(*(*uint16)(unsafe.Add(a, uint32(aR+gd))))
		nK = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
		nL = nJ + nK
		*(*uint16)(unsafe.Add(a, uint32(ge))) = uint16(nL)
		gf = 516
		gg = aQ + gf
		nM = int32(*(*uint16)(unsafe.Add(a, uint32(aR+gf))))
		nN = int32(*(*uint16)(unsafe.Add(a, uint32(gg))))
		nO = nM + nN
		*(*uint16)(unsafe.Add(a, uint32(gg))) = uint16(nO)
		gh = 518
		gi = aQ + gh
		nP = int32(*(*uint16)(unsafe.Add(a, uint32(aR+gh))))
		nQ = int32(*(*uint16)(unsafe.Add(a, uint32(gi))))
		nR = nP + nQ
		*(*uint16)(unsafe.Add(a, uint32(gi))) = uint16(nR)
		gj = aP + 8
		if gj != 0 {
			aP = gj
			continue
		}
		break
		break
	}
	cr = 0
	for {
		cs = aL + cr
		gk = int32(*(*int16)(unsafe.Add(a, uint32(cs))))
		gl = 20159
		gm = 26
		gn = -3329
		nS = gk*gl>>(uint(gm)%32)*gn + gk
		*(*uint16)(unsafe.Add(a, uint32(cs))) = uint16(nS)
		gp = cs + 2
		gq = int32(*(*int16)(unsafe.Add(a, uint32(gp))))
		nT = gq*gl>>(uint(gm)%32)*gn + gq
		*(*uint16)(unsafe.Add(a, uint32(gp))) = uint16(nT)
		gr = cr + 4
		if gr != 512 {
			cr = gr
			continue
		}
		break
		break
	}
	m.G0 = Y + 512
	aS = b + 1056
	nU = m.G0
	Z = nU - 512
	m.G0 = Z
	Fn27453(m, aS, b+9248, b+10784)
	a = m.M
	Fn27453(m, Z, b+9760, b+11296)
	a = m.M
	aT = -512
	for {
		aU = aS + aT
		gs = 512
		gt = aU + gs
		aV = aT + Z
		nV = int32(*(*uint16)(unsafe.Add(a, uint32(aV+gs))))
		nW = int32(*(*uint16)(unsafe.Add(a, uint32(gt))))
		nX = nV + nW
		*(*uint16)(unsafe.Add(a, uint32(gt))) = uint16(nX)
		gu = 514
		gv = aU + gu
		nY = int32(*(*uint16)(unsafe.Add(a, uint32(aV+gu))))
		nZ = int32(*(*uint16)(unsafe.Add(a, uint32(gv))))
		n0 = nY + nZ
		*(*uint16)(unsafe.Add(a, uint32(gv))) = uint16(n0)
		gw = 516
		gx = aU + gw
		n1 = int32(*(*uint16)(unsafe.Add(a, uint32(aV+gw))))
		n2 = int32(*(*uint16)(unsafe.Add(a, uint32(gx))))
		n3 = n1 + n2
		*(*uint16)(unsafe.Add(a, uint32(gx))) = uint16(n3)
		gy = 518
		gz = aU + gy
		n4 = int32(*(*uint16)(unsafe.Add(a, uint32(aV+gy))))
		n5 = int32(*(*uint16)(unsafe.Add(a, uint32(gz))))
		n6 = n4 + n5
		*(*uint16)(unsafe.Add(a, uint32(gz))) = uint16(n6)
		gA = aT + 8
		if gA != 0 {
			aT = gA
			continue
		}
		break
		break
	}
	Fn27453(m, Z, b+10272, b+11808)
	a = m.M
	aW = -512
	for {
		aX = aS + aW
		gB = 512
		gC = aX + gB
		aY = aW + Z
		n7 = int32(*(*uint16)(unsafe.Add(a, uint32(aY+gB))))
		n8 = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
		n9 = n7 + n8
		*(*uint16)(unsafe.Add(a, uint32(gC))) = uint16(n9)
		gD = 514
		gE = aX + gD
		oa = int32(*(*uint16)(unsafe.Add(a, uint32(aY+gD))))
		ob = int32(*(*uint16)(unsafe.Add(a, uint32(gE))))
		oc = oa + ob
		*(*uint16)(unsafe.Add(a, uint32(gE))) = uint16(oc)
		gF = 516
		gG = aX + gF
		od = int32(*(*uint16)(unsafe.Add(a, uint32(aY+gF))))
		oe = int32(*(*uint16)(unsafe.Add(a, uint32(gG))))
		of = od + oe
		*(*uint16)(unsafe.Add(a, uint32(gG))) = uint16(of)
		gH = 518
		gI = aX + gH
		og = int32(*(*uint16)(unsafe.Add(a, uint32(aY+gH))))
		oh = int32(*(*uint16)(unsafe.Add(a, uint32(gI))))
		oi = og + oh
		*(*uint16)(unsafe.Add(a, uint32(gI))) = uint16(oi)
		gJ = aW + 8
		if gJ != 0 {
			aW = gJ
			continue
		}
		break
		break
	}
	ct = 0
	for {
		cu = aS + ct
		gK = int32(*(*int16)(unsafe.Add(a, uint32(cu))))
		gL = 20159
		gM = 26
		gN = -3329
		oj = gK*gL>>(uint(gM)%32)*gN + gK
		*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(oj)
		gO = cu + 2
		gP = int32(*(*int16)(unsafe.Add(a, uint32(gO))))
		ok = gP*gL>>(uint(gM)%32)*gN + gP
		*(*uint16)(unsafe.Add(a, uint32(gO))) = uint16(ok)
		gQ = ct + 4
		if gQ != 512 {
			ct = gQ
			continue
		}
		break
		break
	}
	m.G0 = Z + 512
	aZ = b + 1568
	gR = bz
	for {
		ah = 2
		gS = 127
		for {
			gT = ah << 1
			a0 = 0
			cv = gS
			for {
				gU = 1
				ol = int32(*(*int16)(unsafe.Add(a, uint32(cv<<(uint(gU)%32))+uint32(_consts[96]))))
				gV = a0
				ai = aZ + a0<<(uint(gU)%32)
				for {
					gW = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
					cw = ai + gT
					om = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
					gX = gW + om
					gY = -3329
					on = base.I32_extend16_s(gX)*20159>>26*gY + gX
					*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(on)
					oo = int32(*(*int16)(unsafe.Add(a, uint32(cw))))
					gZ = (oo - gW) * ol
					g0 = 16
					op = int32(uint32(gZ*-218038272>>(uint(g0)%32)*gY+gZ) >> (uint(g0) % 32))
					*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(op)
					cx = gV + 1
					if uint32(cx) < uint32(a0+ah) {
						gV = cx
						ai = ai + 2
						continue
					}
					break
					break
				}
				g1 = cv - 1
				g2 = cx + ah
				if uint32(g2) < 256 {
					a0 = g2
					cv = g1
					continue
				}
				break
				break
			}
			if uint32(ah) < 65 {
				ah = gT
				gS = g1
				continue
			}
			break
			break
		}
		cy = 0
		for {
			cz = cy + aZ
			g3 = int32(*(*int16)(unsafe.Add(a, uint32(cz))))
			g4 = -660537344
			a1 = 16
			g5 = -3329
			g6 = 1441
			oq = int32(uint32(g3*g4>>(uint(a1)%32)*g5+g3*g6) >> (uint(a1) % 32))
			*(*uint16)(unsafe.Add(a, uint32(cz))) = uint16(oq)
			g7 = cz + 2
			g8 = int32(*(*int16)(unsafe.Add(a, uint32(g7))))
			or = int32(uint32(g8*g4>>(uint(a1)%32)*g5+g8*g6) >> (uint(a1) % 32))
			*(*uint16)(unsafe.Add(a, uint32(g7))) = uint16(or)
			g9 = cy + 4
			if g9 != 512 {
				cy = g9
				continue
			}
			break
			break
		}
		ha = gR + 1
		if ha != 3 {
			aZ = aZ + 512
			gR = ha
			continue
		}
		break
		break
	}
	aj = 2
	hb = 127
	for {
		hc = aj << 1
		a2 = 0
		cA = hb
		for {
			hd = 1
			os = int32(*(*int16)(unsafe.Add(a, uint32(cA<<(uint(hd)%32))+uint32(_consts[96]))))
			he = a2
			ak = b + 1056 + a2<<(uint(hd)%32)
			for {
				hf = int32(*(*int16)(unsafe.Add(a, uint32(ak))))
				cB = ak + hc
				ot = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
				hg = hf + ot
				hh = -3329
				ou = base.I32_extend16_s(hg)*20159>>26*hh + hg
				*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(ou)
				ov = int32(*(*int16)(unsafe.Add(a, uint32(cB))))
				hi = (ov - hf) * os
				hj = 16
				ow = int32(uint32(hi*-218038272>>(uint(hj)%32)*hh+hi) >> (uint(hj) % 32))
				*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(ow)
				cC = he + 1
				if uint32(cC) < uint32(a2+aj) {
					he = cC
					ak = ak + 2
					continue
				}
				break
				break
			}
			hk = cA - 1
			hl = cC + aj
			if uint32(hl) < 256 {
				a2 = hl
				cA = hk
				continue
			}
			break
			break
		}
		if uint32(aj) < 65 {
			aj = hc
			hb = hk
			continue
		}
		break
		break
	}
	cD = 0
	for {
		cE = b + 1056 + cD
		hm = int32(*(*int16)(unsafe.Add(a, uint32(cE))))
		hn = -660537344
		a3 = 16
		ho = -3329
		hp = 1441
		ox = int32(uint32(hm*hn>>(uint(a3)%32)*ho+hm*hp) >> (uint(a3) % 32))
		*(*uint16)(unsafe.Add(a, uint32(cE))) = uint16(ox)
		hq = cE + 2
		hr = int32(*(*int16)(unsafe.Add(a, uint32(hq))))
		oy = int32(uint32(hr*hn>>(uint(a3)%32)*ho+hr*hp) >> (uint(a3) % 32))
		*(*uint16)(unsafe.Add(a, uint32(hq))) = uint16(oy)
		hs = cD + 4
		if hs != 512 {
			cD = hs
			continue
		}
		break
		break
	}
	a4 = -512
	for {
		a5 = b + 1568 + a4
		ht = 512
		hu = a5 + ht
		a6 = b + 7712 + a4
		oz = int32(*(*uint16)(unsafe.Add(a, uint32(a6+ht))))
		oA = int32(*(*uint16)(unsafe.Add(a, uint32(hu))))
		oB = oz + oA
		*(*uint16)(unsafe.Add(a, uint32(hu))) = uint16(oB)
		hv = 514
		hw = a5 + hv
		oC = int32(*(*uint16)(unsafe.Add(a, uint32(a6+hv))))
		oD = int32(*(*uint16)(unsafe.Add(a, uint32(hw))))
		oE = oC + oD
		*(*uint16)(unsafe.Add(a, uint32(hw))) = uint16(oE)
		hx = 516
		hy = a5 + hx
		oF = int32(*(*uint16)(unsafe.Add(a, uint32(a6+hx))))
		oG = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
		oH = oF + oG
		*(*uint16)(unsafe.Add(a, uint32(hy))) = uint16(oH)
		hz = 518
		hA = a5 + hz
		oI = int32(*(*uint16)(unsafe.Add(a, uint32(a6+hz))))
		oJ = int32(*(*uint16)(unsafe.Add(a, uint32(hA))))
		oK = oI + oJ
		*(*uint16)(unsafe.Add(a, uint32(hA))) = uint16(oK)
		hB = a4 + 8
		if hB != 0 {
			a4 = hB
			continue
		}
		break
		break
	}
	a7 = -512
	for {
		a8 = b + 1568 + a7
		hC = 1024
		hD = a8 + hC
		a9 = b + 7712 + a7
		oL = int32(*(*uint16)(unsafe.Add(a, uint32(a9+hC))))
		oM = int32(*(*uint16)(unsafe.Add(a, uint32(hD))))
		oN = oL + oM
		*(*uint16)(unsafe.Add(a, uint32(hD))) = uint16(oN)
		hE = 1026
		hF = a8 + hE
		oO = int32(*(*uint16)(unsafe.Add(a, uint32(a9+hE))))
		oP = int32(*(*uint16)(unsafe.Add(a, uint32(hF))))
		oQ = oO + oP
		*(*uint16)(unsafe.Add(a, uint32(hF))) = uint16(oQ)
		hG = 1028
		hH = a8 + hG
		oR = int32(*(*uint16)(unsafe.Add(a, uint32(a9+hG))))
		oS = int32(*(*uint16)(unsafe.Add(a, uint32(hH))))
		oT = oR + oS
		*(*uint16)(unsafe.Add(a, uint32(hH))) = uint16(oT)
		hI = 1030
		hJ = a8 + hI
		oU = int32(*(*uint16)(unsafe.Add(a, uint32(a9+hI))))
		oV = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
		oW = oU + oV
		*(*uint16)(unsafe.Add(a, uint32(hJ))) = uint16(oW)
		hK = a7 + 8
		if hK != 0 {
			a7 = hK
			continue
		}
		break
		break
	}
	ba = -512
	for {
		bb = b + 1568 + ba
		hL = 1536
		hM = bb + hL
		bc = b + 7712 + ba
		oX = int32(*(*uint16)(unsafe.Add(a, uint32(bc+hL))))
		oY = int32(*(*uint16)(unsafe.Add(a, uint32(hM))))
		oZ = oX + oY
		*(*uint16)(unsafe.Add(a, uint32(hM))) = uint16(oZ)
		hN = 1538
		hO = bb + hN
		o0 = int32(*(*uint16)(unsafe.Add(a, uint32(bc+hN))))
		o1 = int32(*(*uint16)(unsafe.Add(a, uint32(hO))))
		o2 = o0 + o1
		*(*uint16)(unsafe.Add(a, uint32(hO))) = uint16(o2)
		hP = 1540
		hQ = bb + hP
		o3 = int32(*(*uint16)(unsafe.Add(a, uint32(bc+hP))))
		o4 = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
		o5 = o3 + o4
		*(*uint16)(unsafe.Add(a, uint32(hQ))) = uint16(o5)
		hR = 1542
		hS = bb + hR
		o6 = int32(*(*uint16)(unsafe.Add(a, uint32(bc+hR))))
		o7 = int32(*(*uint16)(unsafe.Add(a, uint32(hS))))
		o8 = o6 + o7
		*(*uint16)(unsafe.Add(a, uint32(hS))) = uint16(o8)
		hT = ba + 8
		if hT != 0 {
			ba = hT
			continue
		}
		break
		break
	}
	bd = -512
	for {
		be = b + 1056 + bd
		hU = 512
		hV = be + hU
		bf = b + 32 + bd
		o9 = int32(*(*uint16)(unsafe.Add(a, uint32(bf+hU))))
		pa = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
		pb = o9 + pa
		*(*uint16)(unsafe.Add(a, uint32(hV))) = uint16(pb)
		hW = 514
		hX = be + hW
		pc = int32(*(*uint16)(unsafe.Add(a, uint32(bf+hW))))
		pd = int32(*(*uint16)(unsafe.Add(a, uint32(hX))))
		pe = pc + pd
		*(*uint16)(unsafe.Add(a, uint32(hX))) = uint16(pe)
		hY = 516
		hZ = be + hY
		pf = int32(*(*uint16)(unsafe.Add(a, uint32(bf+hY))))
		pg = int32(*(*uint16)(unsafe.Add(a, uint32(hZ))))
		ph = pf + pg
		*(*uint16)(unsafe.Add(a, uint32(hZ))) = uint16(ph)
		h0 = 518
		h1 = be + h0
		pi = int32(*(*uint16)(unsafe.Add(a, uint32(bf+h0))))
		pj = int32(*(*uint16)(unsafe.Add(a, uint32(h1))))
		pk = pi + pj
		*(*uint16)(unsafe.Add(a, uint32(h1))) = uint16(pk)
		h2 = bd + 8
		if h2 != 0 {
			bd = h2
			continue
		}
		break
		break
	}
	bg = -512
	for {
		bh = b + 1056 + bg
		h3 = 512
		h4 = bh + h3
		bi = b + 544 + bg
		pl = int32(*(*uint16)(unsafe.Add(a, uint32(bi+h3))))
		pm = int32(*(*uint16)(unsafe.Add(a, uint32(h4))))
		pn = pl + pm
		*(*uint16)(unsafe.Add(a, uint32(h4))) = uint16(pn)
		h5 = 514
		h6 = bh + h5
		po = int32(*(*uint16)(unsafe.Add(a, uint32(bi+h5))))
		pp = int32(*(*uint16)(unsafe.Add(a, uint32(h6))))
		pq = po + pp
		*(*uint16)(unsafe.Add(a, uint32(h6))) = uint16(pq)
		h7 = 516
		h8 = bh + h7
		pr = int32(*(*uint16)(unsafe.Add(a, uint32(bi+h7))))
		ps = int32(*(*uint16)(unsafe.Add(a, uint32(h8))))
		pt = pr + ps
		*(*uint16)(unsafe.Add(a, uint32(h8))) = uint16(pt)
		h9 = 518
		ia = bh + h9
		pu = int32(*(*uint16)(unsafe.Add(a, uint32(bi+h9))))
		pv = int32(*(*uint16)(unsafe.Add(a, uint32(ia))))
		pw = pu + pv
		*(*uint16)(unsafe.Add(a, uint32(ia))) = uint16(pw)
		ib = bg + 8
		if ib != 0 {
			bg = ib
			continue
		}
		break
		break
	}
	cF = 0
	for {
		cG = b + 1568 + cF
		ic = int32(*(*int16)(unsafe.Add(a, uint32(cG))))
		id = 20159
		ie = 26
		ig = -3329
		px = ic*id>>(uint(ie)%32)*ig + ic
		*(*uint16)(unsafe.Add(a, uint32(cG))) = uint16(px)
		ih = cG + 2
		ii = int32(*(*int16)(unsafe.Add(a, uint32(ih))))
		py = ii*id>>(uint(ie)%32)*ig + ii
		*(*uint16)(unsafe.Add(a, uint32(ih))) = uint16(py)
		ij = cF + 4
		if ij != 512 {
			cF = ij
			continue
		}
		break
		break
	}
	cH = 0
	for {
		ik = b + 1568 + cH
		il = 512
		im = ik + il
		in = int32(*(*int16)(unsafe.Add(a, uint32(im))))
		io = 20159
		ip = 26
		iq = -3329
		pz = in*io>>(uint(ip)%32)*iq + in
		*(*uint16)(unsafe.Add(a, uint32(im))) = uint16(pz)
		ir = ik + 514
		is = int32(*(*int16)(unsafe.Add(a, uint32(ir))))
		pA = is*io>>(uint(ip)%32)*iq + is
		*(*uint16)(unsafe.Add(a, uint32(ir))) = uint16(pA)
		it = cH + 4
		if it != il {
			cH = it
			continue
		}
		break
		break
	}
	cI = 0
	for {
		iu = b + 1568 + cI
		iv = iu + 1024
		iw = int32(*(*int16)(unsafe.Add(a, uint32(iv))))
		ix = 20159
		iy = 26
		iz = -3329
		pB = iw*ix>>(uint(iy)%32)*iz + iw
		*(*uint16)(unsafe.Add(a, uint32(iv))) = uint16(pB)
		iA = iu + 1026
		iB = int32(*(*int16)(unsafe.Add(a, uint32(iA))))
		pC = iB*ix>>(uint(iy)%32)*iz + iB
		*(*uint16)(unsafe.Add(a, uint32(iA))) = uint16(pC)
		iC = cI + 4
		if iC != 512 {
			cI = iC
			continue
		}
		break
		break
	}
	cJ = 0
	for {
		cK = b + 1056 + cJ
		iD = int32(*(*int16)(unsafe.Add(a, uint32(cK))))
		iE = 20159
		iF = 26
		iG = -3329
		pD = iD*iE>>(uint(iF)%32)*iG + iD
		*(*uint16)(unsafe.Add(a, uint32(cK))) = uint16(pD)
		iH = cK + 2
		iI = int32(*(*int16)(unsafe.Add(a, uint32(iH))))
		pE = iI*iE>>(uint(iF)%32)*iG + iI
		*(*uint16)(unsafe.Add(a, uint32(iH))) = uint16(pE)
		iJ = cJ + 4
		if iJ != 512 {
			cJ = iJ
			continue
		}
		break
		break
	}
	cL = 0
	for {
		al = b + 1568 + cL
		iK = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
		iL = iK - 3329
		if base.I32_extend16_s(iL) < 0 {
			iM = iK
		} else {
			iM = iL
		}
		*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(iM)
		iN = al + 2
		iO = int32(*(*uint16)(unsafe.Add(a, uint32(iN))))
		iP = iO - 3329
		if base.I32_extend16_s(iP) < 0 {
			iQ = iO
		} else {
			iQ = iP
		}
		*(*uint16)(unsafe.Add(a, uint32(iN))) = uint16(iQ)
		iR = al + 4
		iS = int32(*(*uint16)(unsafe.Add(a, uint32(iR))))
		iT = iS - 3329
		if base.I32_extend16_s(iT) < 0 {
			iU = iS
		} else {
			iU = iT
		}
		*(*uint16)(unsafe.Add(a, uint32(iR))) = uint16(iU)
		iV = al + 6
		iW = int32(*(*uint16)(unsafe.Add(a, uint32(iV))))
		iX = iW - 3329
		if base.I32_extend16_s(iX) < 0 {
			iY = iW
		} else {
			iY = iX
		}
		*(*uint16)(unsafe.Add(a, uint32(iV))) = uint16(iY)
		iZ = cL + 8
		if iZ != 512 {
			cL = iZ
			continue
		}
		break
		break
	}
	cM = 0
	for {
		bj = b + 1568 + cM
		i0 = bj + 512
		i1 = int32(*(*uint16)(unsafe.Add(a, uint32(i0))))
		i2 = i1 - 3329
		if base.I32_extend16_s(i2) < 0 {
			i3 = i1
		} else {
			i3 = i2
		}
		*(*uint16)(unsafe.Add(a, uint32(i0))) = uint16(i3)
		i4 = bj + 514
		i5 = int32(*(*uint16)(unsafe.Add(a, uint32(i4))))
		i6 = i5 - 3329
		if base.I32_extend16_s(i6) < 0 {
			i7 = i5
		} else {
			i7 = i6
		}
		*(*uint16)(unsafe.Add(a, uint32(i4))) = uint16(i7)
		i8 = bj + 516
		i9 = int32(*(*uint16)(unsafe.Add(a, uint32(i8))))
		ja = i9 - 3329
		if base.I32_extend16_s(ja) < 0 {
			jb = i9
		} else {
			jb = ja
		}
		*(*uint16)(unsafe.Add(a, uint32(i8))) = uint16(jb)
		jc = bj + 518
		jd = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
		je = jd - 3329
		if base.I32_extend16_s(je) < 0 {
			jf = jd
		} else {
			jf = je
		}
		*(*uint16)(unsafe.Add(a, uint32(jc))) = uint16(jf)
		jg = cM + 8
		if jg != 512 {
			cM = jg
			continue
		}
		break
		break
	}
	cN = 0
	for {
		bk = b + 1568 + cN
		jh = bk + 1024
		ji = int32(*(*uint16)(unsafe.Add(a, uint32(jh))))
		jj = ji - 3329
		if base.I32_extend16_s(jj) < 0 {
			jk = ji
		} else {
			jk = jj
		}
		*(*uint16)(unsafe.Add(a, uint32(jh))) = uint16(jk)
		jl = bk + 1026
		jm = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
		jn = jm - 3329
		if base.I32_extend16_s(jn) < 0 {
			jo = jm
		} else {
			jo = jn
		}
		*(*uint16)(unsafe.Add(a, uint32(jl))) = uint16(jo)
		jp = bk + 1028
		jq = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
		jr = jq - 3329
		if base.I32_extend16_s(jr) < 0 {
			js = jq
		} else {
			js = jr
		}
		*(*uint16)(unsafe.Add(a, uint32(jp))) = uint16(js)
		jt = bk + 1030
		ju = int32(*(*uint16)(unsafe.Add(a, uint32(jt))))
		jv = ju - 3329
		if base.I32_extend16_s(jv) < 0 {
			jw = ju
		} else {
			jw = jv
		}
		*(*uint16)(unsafe.Add(a, uint32(jt))) = uint16(jw)
		jx = cN + 8
		if jx != 512 {
			cN = jx
			continue
		}
		break
		break
	}
	cO = 0
	for {
		am = b + 1056 + cO
		jy = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
		jz = jy - 3329
		if base.I32_extend16_s(jz) < 0 {
			jA = jy
		} else {
			jA = jz
		}
		*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(jA)
		jB = am + 2
		jC = int32(*(*uint16)(unsafe.Add(a, uint32(jB))))
		jD = jC - 3329
		if base.I32_extend16_s(jD) < 0 {
			jE = jC
		} else {
			jE = jD
		}
		*(*uint16)(unsafe.Add(a, uint32(jB))) = uint16(jE)
		jF = am + 4
		jG = int32(*(*uint16)(unsafe.Add(a, uint32(jF))))
		jH = jG - 3329
		if base.I32_extend16_s(jH) < 0 {
			jI = jG
		} else {
			jI = jH
		}
		*(*uint16)(unsafe.Add(a, uint32(jF))) = uint16(jI)
		jJ = am + 6
		jK = int32(*(*uint16)(unsafe.Add(a, uint32(jJ))))
		jL = jK - 3329
		if base.I32_extend16_s(jL) < 0 {
			jM = jK
		} else {
			jM = jL
		}
		*(*uint16)(unsafe.Add(a, uint32(jJ))) = uint16(jM)
		jN = cO + 8
		if jN != 512 {
			cO = jN
			continue
		}
		break
		break
	}
	jO = 0
	cP = l0
	cQ = b + 1568
	for {
		cR = 0
		aa = cQ
		for {
			an = cR + cP
			j3 = int64(*(*int16)(unsafe.Add(a, uint32(aa))))
			bs = 63
			bt = 3329
			bu = 4294967295
			bv = 165141504
			bw = 268354560
			cU = 29
			j4 = int64(uint64((j3>>(uint(bs)%64)&bt+j3)&bu*bv+bw) >> (uint(cU) % 64))
			*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(j4)
			bl = 4
			jP = 6
			j5 = int64(*(*int16)(unsafe.Add(a, uint32(aa+jP))))
			j6 = (j5>>(uint(bs)%64)&bt+j5)&bu*bv + bw
			qC = int64(uint64(j6) >> 31)
			*(*uint8)(unsafe.Add(a, uint32(an+bl))) = uint8(qC)
			jQ = 8
			jR = 3
			cS = 2
			j7 = int64(*(*int16)(unsafe.Add(a, uint32(aa+cS))))
			jS = base.I32_wrap_i64(int64(uint64((j7>>(uint(bs)%64)&bt+j7)&bu*bv+bw) >> (uint(cU) % 64)))
			pF = int32(uint32(base.I32_wrap_i64(j4))>>(uint(jQ)%32))&jR | jS<<(uint(cS)%32)
			*(*uint8)(unsafe.Add(a, uint32(an+1))) = uint8(pF)
			j8 = int64(*(*int16)(unsafe.Add(a, uint32(aa+bl))))
			jT = base.I32_wrap_i64(int64(uint64((j8>>(uint(bs)%64)&bt+j8)&bu*bv+bw) >> (uint(cU) % 64)))
			pG = int32(uint32(base.I32_wrap_i64(j6))>>23)&192 | int32(uint32(jT&1008)>>(uint(bl)%32))
			*(*uint8)(unsafe.Add(a, uint32(an+jR))) = uint8(pG)
			pH = jT<<(uint(bl)%32) | int32(uint32(jS&960)>>(uint(jP)%32))
			*(*uint8)(unsafe.Add(a, uint32(an+cS))) = uint8(pH)
			jU = cR + 5
			if jU != 320 {
				cR = jU
				aa = aa + jQ
				continue
			}
			break
			break
		}
		jV = jO + 1
		if jV != 3 {
			jO = jV
			cP = cP + 320
			cQ = cQ + 512
			continue
		}
		break
		break
	}
	cT = 0
	ab = l0 + 963
	for {
		H = b + 1056 + cT
		j9 = int64(*(*int16)(unsafe.Add(a, uint32(H+14))))
		I = 63
		J = 3329
		K = 4294967295
		L = 2580336
		N = 268354944
		bx = 25
		bm = 240
		ka = int64(*(*int16)(unsafe.Add(a, uint32(H+12))))
		by = 29
		bn = 15
		pI = base.I32_wrap_i64(int64(uint64((j9>>(uint(I)%64)&J+j9)&K*L+N)>>(uint(bx)%64)))&bm | base.I32_wrap_i64(int64(uint64((ka>>(uint(I)%64)&J+ka)&K*L+N)>>(uint(by)%64)))&bn
		*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(pI)
		kb = int64(*(*int16)(unsafe.Add(a, uint32(H+10))))
		kc = int64(*(*int16)(unsafe.Add(a, uint32(H+8))))
		pJ = base.I32_wrap_i64(int64(uint64((kb>>(uint(I)%64)&J+kb)&K*L+N)>>(uint(bx)%64)))&bm | base.I32_wrap_i64(int64(uint64((kc>>(uint(I)%64)&J+kc)&K*L+N)>>(uint(by)%64)))&bn
		*(*uint8)(unsafe.Add(a, uint32(ab-1))) = uint8(pJ)
		jW = 2
		kd = int64(*(*int16)(unsafe.Add(a, uint32(H+6))))
		jX = 4
		ke = int64(*(*int16)(unsafe.Add(a, uint32(H+jX))))
		pK = base.I32_wrap_i64(int64(uint64((kd>>(uint(I)%64)&J+kd)&K*L+N)>>(uint(bx)%64)))&bm | base.I32_wrap_i64(int64(uint64((ke>>(uint(I)%64)&J+ke)&K*L+N)>>(uint(by)%64)))&bn
		*(*uint8)(unsafe.Add(a, uint32(ab-jW))) = uint8(pK)
		kf = int64(*(*int16)(unsafe.Add(a, uint32(H+jW))))
		kg = int64(*(*int16)(unsafe.Add(a, uint32(H))))
		pL = base.I32_wrap_i64(int64(uint64((kf>>(uint(I)%64)&J+kf)&K*L+N)>>(uint(bx)%64)))&bm | base.I32_wrap_i64(int64(uint64((kg>>(uint(I)%64)&J+kg)&K*L+N)>>(uint(by)%64)))&bn
		*(*uint8)(unsafe.Add(a, uint32(ab-3))) = uint8(pL)
		jY = cT + 16
		if jY != 512 {
			cT = jY
			ab = ab + jX
			continue
		}
		break
		break
	}
	pM = m.G0
	ao = pM - 16
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = b + 10784
	ac = 0
	for {
		pN = *(*int32)(unsafe.Add(a, uint32(ao)+12))
		bo = 0
		*(*uint8)(unsafe.Add(a, uint32(pN+ac))) = uint8(bo)
		pO = *(*int32)(unsafe.Add(a, uint32(ao)+12))
		*(*uint8)(unsafe.Add(a, uint32(pO+ac+1))) = uint8(bo)
		pP = *(*int32)(unsafe.Add(a, uint32(ao)+12))
		*(*uint8)(unsafe.Add(a, uint32(pP+ac+2))) = uint8(bo)
		pQ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
		*(*uint8)(unsafe.Add(a, uint32(pQ+ac+3))) = uint8(bo)
		jZ = ac + 4
		if 1536 != jZ {
			ac = jZ
			continue
		}
		break
		break
	}
	pR = m.G0
	ap = pR - 16
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = b + 7712
	ad = 0
	for {
		pS = *(*int32)(unsafe.Add(a, uint32(ap)+12))
		bp = 0
		*(*uint8)(unsafe.Add(a, uint32(pS+ad))) = uint8(bp)
		pT = *(*int32)(unsafe.Add(a, uint32(ap)+12))
		*(*uint8)(unsafe.Add(a, uint32(pT+ad+1))) = uint8(bp)
		pU = *(*int32)(unsafe.Add(a, uint32(ap)+12))
		*(*uint8)(unsafe.Add(a, uint32(pU+ad+2))) = uint8(bp)
		pV = *(*int32)(unsafe.Add(a, uint32(ap)+12))
		*(*uint8)(unsafe.Add(a, uint32(pV+ad+3))) = uint8(bp)
		j0 = ad + 4
		if 1536 != j0 {
			ad = j0
			continue
		}
		break
		break
	}
	pW = m.G0
	aq = pW - 16
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b + 32
	ae = 0
	for {
		pX = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		bq = 0
		*(*uint8)(unsafe.Add(a, uint32(pX+ae))) = uint8(bq)
		pY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		*(*uint8)(unsafe.Add(a, uint32(pY+ae+1))) = uint8(bq)
		pZ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		*(*uint8)(unsafe.Add(a, uint32(pZ+ae+2))) = uint8(bq)
		p0 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		*(*uint8)(unsafe.Add(a, uint32(p0+ae+3))) = uint8(bq)
		j1 = ae + 4
		if 512 != j1 {
			ae = j1
			continue
		}
		break
		break
	}
	p1 = m.G0
	ar = p1 - 16
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b + 544
	af = 0
	for {
		p2 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		br = 0
		*(*uint8)(unsafe.Add(a, uint32(p2+af))) = uint8(br)
		p3 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		*(*uint8)(unsafe.Add(a, uint32(p3+af+1))) = uint8(br)
		p4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		*(*uint8)(unsafe.Add(a, uint32(p4+af+2))) = uint8(br)
		p5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		*(*uint8)(unsafe.Add(a, uint32(p5+af+3))) = uint8(br)
		j2 = af + 4
		if 512 != j2 {
			af = j2
			continue
		}
		break
		break
	}
	m.G0 = b + 12320
	return
}
func Fn27513(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var bJ, ge, c, au, bK, bL, aG, bd, bM, bN, be, bO, bP, bQ, aH, aI int32
	var bR, bS, bT, bU, bV, F, A, bW, bX, bY, bZ, b0, b1, b2, R, gf int32
	var b3, gg, b4, gh, b5, gi, b6, gj, b7, gk, b8, gl, b9, ca, gm, cb int32
	var av, bf, S, G, gn, bg, cc, bh, gp, bi, gq, gr, cd, ce, cf, gs int32
	var H, B, cg, ch, ci, cj, ck, cl, cm, T, gt, cn, gu, co, gv, cp int32
	var gw, cq, gx, cr, gy, cs, gz, ct, cu, gA, cv, aw, bj, U, I, gB int32
	var E, J, gC, V, aJ, gD, aK, cw, cx, cy, aL, cz, cA, cB, gE, cC int32
	var cD, bk, K, cE, bl, cF, L, cG, bm, cH, bn, cI, cJ, cK, cL, cM int32
	var bo, cN, cO, cP, cQ, cR, cS, cT, cU, bp, bq, cV, cW, W, X, cX int32
	var gF, b, Y, cY, aM, cZ, gG, gH, c0, Z, aN, br, aO, gI, c1, c2 int32
	var bs, aP, c3, c4, c5, c6, c7, c8, gJ, c9, bt, bu, gK, gL, gM, da int32
	var db, dc, aa, dd, aQ, de, gN, gO, df, ab, aR, bv, aS, gP, dg, dh int32
	var bw, aT, di, dj, dk, dl, dm, dn, gQ, do, bx, by, gR, gS, gT, dp int32
	var dq, dr, ds, h, n, e, f, g, x, y, w, dt, du, dv, dw, dx int32
	var dy, dz, aU, ac, dA, gU, dB, gV, gW, gX, dC, dD, ax, ay, aV, dE int32
	var dF, bz, dG, dH, bA, aW, dI, bB, bC, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, z, bD, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, g8, eH, N, bE, eI, eJ, eK, g9, ha, hb, eL, hc, l, aX, hd int32
	var he, eM, hf, hg, eN, hh, hi, hj, eO, hk, hl, hm, eP, hn, ho, eQ int32
	var hp, hq, hr, hs, ht, eR, eS, hu, C, aY, hv, hw, eT, hx, hy, eU int32
	var hz, hA, hB, eV, hC, hD, hE, eW, hF, eX, ad, eY, eZ int32
	var e0, hG, hH, hI, hJ, hK, hL, hM, hN, e1, O, aZ, a0, a1, a2, a3 int64
	var a4, a5, P, Q, e2, e3, e4, e5, e6, e7, e8, ae, o, hO, hP, u int64
	var bF, e9, i, fa, d, af, hQ, ag, j, ah, p, hR, D, hS, ai, aj int64
	var q, hT, hU, ak, r, hV, a6, al, s, hW, hX, az, am, t, fb, fc int64
	var k, hY, hZ, fd, fe, ff, fg, fh, fi, h0, h1, aA, fj, fk, fl, fm int64
	var an, h2, h3, fn, fo, fp, fq, ao, fr, fs, ft, fu, h4, h5, fv, fw int64
	var fx, fy, ap, aq, fz, fA, fB, fC, h6, h7, h8, fD, fE, ar, fF, fG int64
	var fH, fI, fJ, fK, as, h9, ia, ib, fL, fM, fN, fO, ic, id, fP, fQ int64
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bG, at, a7 int64
	var ie, aB, f4, ig, ih, f5, bH, ii, a8, ij, f6, f7, ik, aC, f8, il int64
	var im, f9, ga, in, aD, io, gb, ip, gc, iq, a9, ir, is, aE, it, iu int64
	var iv, ba, iw, ix, bb, iy, iz, aF, iA, iB, iC, bc, iD, iE, gd, bI int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	var iV, iW, iX, v int64
	bJ = 0
	ge = m.G0
	c = ge - 592
	m.G0 = c
	au = -1
	bK = 32
	bL = l0 + bK
	aG = bK
	bd = 1
	bM = bJ
k:
	bN = bL + aG
	be = 2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN-be))))
	bP = aG + 24426208
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP-be))))
	aH = 8
	aI = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bP-aI))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bN-aI))))
	bT = (bR ^ bS - aI) >> (uint(aH) % 32) & bd
	bU = (bO-bQ)>>(uint(aH)%32)&bT | ((bS-bR)>>(uint(aH)%32)&bd | bM)
	bV = aG - be
	if bV != 0 {
		aG = bV
		bd = (bO ^ bQ - aI) >> (uint(aH) % 32) & bT
		bM = bU
		goto k
	}
	if base.B2i32(bU != 0) == 0 {
		ad = au
		goto a
	}
	F = 0
	A = F
	bW = F
	bX = F
	bY = F
	bZ = F
	b0 = F
	b1 = F
	b2 = F
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+A))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[97]))))
	b3 = bW | (R ^ gf)
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[98]))))
	b4 = b2 | (R ^ gg)
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[99]))))
	b5 = b1 | (R ^ gh)
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[100]))))
	b6 = b0 | (R ^ gi)
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[101]))))
	b7 = bZ | (R ^ gj)
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(A+24425984 - -64))))
	b8 = bY | (R ^ gk)
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[102]))))
	b9 = bX | (R ^ gl)
	ca = A + 1
	if ca != 31 {
		A = ca
		bW = b3
		bX = b9
		bY = b8
		bZ = b7
		b0 = b6
		b1 = b5
		b2 = b4
		goto l
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+31))))
	cb = 127
	av = gm & cb
	bf = av ^ cb
	S = 255
	G = 1
	if int32(uint32((b4|bf)&S-G|((bf|b5)&S-G|((bf|b6)&S-G|((b7|(av^122))&S-G|((b8|(av^5))&S-G|((av|b9)&S-G|((av|b3)&S-G)))))))>>8)&G != 0 {
		ad = au
		goto a
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l3+31))))
	bg = bJ
	cc = (gn ^ -1) & 127
m:
	bh = l3 + bg
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bh+30))))
	bi = 255
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bh+29))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bh+28))))
	cd = cc | (gp ^ bi) | (gq ^ bi) | (gr ^ bi)
	ce = bg - 3
	if ce != -30 {
		bg = ce
		cc = cd
		goto m
	}
	cf = 1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if int32(uint32((cd-cf)&(236-gs)^-1)>>8)&cf == 0 {
		ad = au
		goto a
	}
	H = 0
	B = H
	cg = H
	ch = H
	ci = H
	cj = H
	ck = H
	cl = H
	cm = H
n:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3+B))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[97]))))
	cn = cg | (T ^ gt)
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[98]))))
	co = cm | (T ^ gu)
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[99]))))
	cp = cl | (T ^ gv)
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[100]))))
	cq = ck | (T ^ gw)
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[101]))))
	cr = cj | (T ^ gx)
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(B+24425984 - -64))))
	cs = ci | (T ^ gy)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[102]))))
	ct = ch | (T ^ gz)
	cu = B + 1
	if cu != 31 {
		B = cu
		cg = cn
		ch = ct
		ci = cs
		cj = cr
		ck = cq
		cl = cp
		cm = co
		goto n
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l3+31))))
	cv = 127
	aw = gA & cv
	bj = aw ^ cv
	U = 255
	I = 1
	if int32(uint32((co|bj)&U-I|((bj|cp)&U-I|((bj|cq)&U-I|((cr|(aw^122))&U-I|((cs|(aw^5))&U-I|((aw|ct)&U-I|((aw|cn)&U-I)))))))>>8)&I != 0 {
		ad = au
		goto a
	}
	gB = Fn27486(m, c+128, l3)
	a = m.M
	if gB != 0 {
		ad = au
		goto a
	}
	E = c + 384
	e0 = 0
	*(*int64)(unsafe.Add(a, uint32(c+456))) = e0
	*(*int64)(unsafe.Add(a, uint32(E - -64))) = e0
	hG = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(E))) = hG
	hH = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = hH
	hI = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = hI
	hJ = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = hK
	hL = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = hL
	hM = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = hM
	hN = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = hN
	J = c + 384
	e1 = 32
	Fn27422(m, J, l0, e1)
	a = m.M
	Fn27422(m, J, l3, e1)
	a = m.M
	Fn27422(m, J, l1, l2)
	a = m.M
	gC = m.G0
	V = gC - 704
	m.G0 = V
	aJ = c + 464
	gD = *(*int32)(unsafe.Add(a, uint32(c+456)))
	aK = int32(uint32(gD)>>3) & 127
	cw = aJ + aK
	if 112 <= uint32(aK) {
		goto o
	}
	cy = 112 - aK
	if cy == 0 {
		goto g
	}
	base.MemoryCopy(m, cw, int32(24424480), cy)
g:
	O = *(*int64)(unsafe.Add(a, uint32(J - -64)))
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	*(*int64)(unsafe.Add(a, uint32(c+576))) = O<<(uint(aZ)%64) | O&a0<<(uint(a1)%64) | (O&a2<<(uint(a3)%64) | O&a4<<(uint(a5)%64)) | (int64(uint64(O)>>(uint(a5)%64))&a4 | int64(uint64(O)>>(uint(a3)%64))&a2 | (int64(uint64(O)>>(uint(a1)%64))&a0 | int64(uint64(O)>>(uint(aZ)%64))))
	P = *(*int64)(unsafe.Add(a, uint32(c+456)))
	*(*int64)(unsafe.Add(a, uint32(c+584))) = P<<(uint(aZ)%64) | P&a0<<(uint(a1)%64) | (P&a2<<(uint(a3)%64) | P&a4<<(uint(a5)%64)) | (int64(uint64(P)>>(uint(a5)%64))&a4 | int64(uint64(P)>>(uint(a3)%64))&a2 | (int64(uint64(P)>>(uint(a1)%64))&a0 | int64(uint64(P)>>(uint(aZ)%64))))
	Fn27423(m, J, aJ, V, V+640)
	a = m.M
	aL = 0
p:
	Q = *(*int64)(unsafe.Add(a, uint32(J+aL)))
	e2 = 56
	e3 = 65280
	e4 = 40
	e5 = 16711680
	e6 = 24
	e7 = 4278190080
	e8 = 8
	*(*int64)(unsafe.Add(a, uint32(c+320+aL))) = Q<<(uint(e2)%64) | Q&e3<<(uint(e4)%64) | (Q&e5<<(uint(e6)%64) | Q&e7<<(uint(e8)%64)) | (int64(uint64(Q)>>(uint(e8)%64))&e7 | int64(uint64(Q)>>(uint(e6)%64))&e5 | (int64(uint64(Q)>>(uint(e4)%64))&e3 | int64(uint64(Q)>>(uint(e2)%64))))
	cz = aL + 8
	if cz != 64 {
		aL = cz
		goto p
	}
	cA = 704
	Fn27550(m, V, cA)
	a = m.M
	Fn27550(m, J, 208)
	a = m.M
	m.G0 = V + cA
	cB = c + 320
	gE = *(*int32)(unsafe.Add(a, uint32(c+380)))
	ae = base.I64_extend_i32_u(int32(uint32(gE) >> 3))
	o = -683901
	hO = int64(*(*uint16)(unsafe.Add(a, uint32(c+362))))
	cC = c + 364
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(cC))))
	u = 16
	bF = 2031616
	e9 = ae*o + (hO | hP<<(uint(u)%64)&bF)
	i = -1048576
	fa = e9 - i
	d = 21
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	bk = 5
	K = 2097151
	af = fa>>(uint(d)%64) + base.I64_extend_i32_u(int32(uint32(cD)>>(uint(bk)%32))&K)
	cE = c + 369
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(cE))))
	ag = 7
	j = 2097151
	ah = int64(uint64(hQ)>>(uint(ag)%64)) & j
	p = -997805
	bl = c + 343
	cF = *(*int32)(unsafe.Add(a, uint32(bl)))
	L = 24
	cG = c + 347
	hR = int64(*(*uint8)(unsafe.Add(a, uint32(cG))))
	D = 8
	bm = c + 348
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(bm))))
	ai = 2
	cH = *(*int32)(unsafe.Add(a, uint32(c+372)))
	bn = 4
	aj = base.I64_extend_i32_u(int32(uint32(cH)>>(uint(bn)%32)) & K)
	q = 654183
	hT = int64(*(*uint8)(unsafe.Add(a, uint32(c+368))))
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(cE))))
	ak = int64(uint64(base.I64_extend_i32_u(int32(uint32(cD)>>(uint(L)%32)))|hT<<(uint(D)%64)|hU<<(uint(u)%64))>>(uint(ai)%64)) & j
	r = 136657
	cI = c + 377
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(cI))))
	a6 = 6
	al = int64(uint64(hV)>>(uint(a6)%64)) & j
	s = 666643
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(c+376))))
	hX = int64(*(*uint8)(unsafe.Add(a, uint32(cI))))
	az = 1
	am = int64(uint64(base.I64_extend_i32_u(int32(uint32(cH)>>(uint(L)%32)))|hW<<(uint(D)%64)|hX<<(uint(u)%64))>>(uint(az)%64)) & j
	t = 470296
	fb = ah*p + int64(uint64(base.I64_extend_i32_u(int32(uint32(cF)>>(uint(L)%32)))|hR<<(uint(D)%64)|hS<<(uint(u)%64))>>(uint(ai)%64))&j + aj*q + ak*r + al*s + am*t
	fc = fb - i
	k = -2097152
	cJ = c + 341
	hY = int64(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(bl))))
	fd = ah*t + (hY | hZ<<(uint(u)%64)&bF) + aj*s + ak*q
	fe = fd - i
	ff = base.I64_extend_i32_u(int32(uint32(cF)>>(uint(bk)%32))&K) + ah*q + aj*t + ak*p + am*s + int64(uint64(fe)>>(uint(d)%64))
	fg = ff - i
	fh = af*o + fb - fc&k + fg>>(uint(d)%64)
	fi = fh - i
	cK = c + 356
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(c+360))))
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(c+361))))
	aA = 3
	cM = 6
	fj = base.I64_extend_i32_u(int32(uint32(cL)>>(uint(cM)%32))&K) + ae*p + al*r + am*o
	fk = fj - i
	fl = ae*r + int64(uint64(base.I64_extend_i32_u(int32(uint32(cL)>>(uint(L)%32)))|h0<<(uint(D)%64)|h1<<(uint(u)%64))>>(uint(aA)%64)) + al*o + fk>>(uint(d)%64)
	fm = fl - i
	an = e9 - fa&k + fm>>(uint(d)%64)
	bo = c + 335
	cN = *(*int32)(unsafe.Add(a, uint32(bo)))
	cO = c + 339
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(cO))))
	cP = c + 340
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(cP))))
	fn = base.I64_extend_i32_u(int32(uint32(cN)>>(uint(cM)%32))&K) + ak*s
	fo = fn - i
	fp = ah*s + int64(uint64(base.I64_extend_i32_u(int32(uint32(cN)>>(uint(L)%32)))|h2<<(uint(D)%64)|h3<<(uint(u)%64))>>(uint(aA)%64)) + ak*t + int64(uint64(fo)>>(uint(d)%64))
	fq = fp - i
	ao = fl - fm&k
	fr = fd - fe&17592183947264 + int64(uint64(fq)>>(uint(d)%64)) + af*p + an*r + ao*o
	fs = fr - i
	ft = ff + af*r - fg&k + an*o + fs>>(uint(d)%64)
	fu = ft - i
	cQ = c + 351
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	h4 = int64(*(*uint8)(unsafe.Add(a, uint32(c+355))))
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(cK))))
	fv = base.I64_extend_i32_u(int32(uint32(cR)>>(uint(bn)%32))&K) + ah*o + aj*r + ae*t + al*q + am*p
	fw = fv - i
	fx = aj*o + int64(uint64(base.I64_extend_i32_u(int32(uint32(cR)>>(uint(L)%32)))|h4<<(uint(D)%64)|h5<<(uint(u)%64))>>(uint(az)%64))&j + ae*q + al*p + am*r + fw>>(uint(d)%64)
	fy = fx - i
	ap = fj - fk&k + fy>>(uint(d)%64)
	aq = fx - fy&k
	fz = fn - fo&8796090925056 + af*t + an*q + ao*p + ap*r + aq*o
	fA = fz - i
	fB = fp - fq&9223372036852678656 + af*q + an*p + ao*r + ap*o + fA>>(uint(d)%64)
	fC = fB - i
	cS = c + 330
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = c + 334
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(cU))))
	h7 = int64(*(*uint8)(unsafe.Add(a, uint32(bo))))
	h8 = int64(*(*uint32)(unsafe.Add(a, uint32(bm))))
	fD = ah*r + int64(uint64(h8)>>(uint(ag)%64))&j + aj*p + ak*o + ae*s + al*t + am*q + fc>>(uint(d)%64)
	fE = fD - i
	ar = fv - fw&k + fE>>(uint(d)%64)
	fF = base.I64_extend_i32_u(int32(uint32(cT)>>(uint(bn)%32))&K) + an*s + ao*t + ap*q + aq*p + ar*r
	fG = fF - i
	fH = af*s + int64(uint64(base.I64_extend_i32_u(int32(uint32(cT)>>(uint(L)%32)))|h6<<(uint(D)%64)|h7<<(uint(u)%64))>>(uint(az)%64))&j + an*t + ao*q + ap*p + aq*r + ar*o + fG>>(uint(d)%64)
	fI = fH - i
	fJ = fD - fE&k + fi>>(uint(d)%64)
	fK = fJ - i
	as = fK >> (uint(d) % 64)
	bp = c + 327
	h9 = int64(*(*uint32)(unsafe.Add(a, uint32(bp))))
	bq = c + 322
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	cW = c + 326
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(cW))))
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(bp))))
	fL = ap*s + int64(uint64(base.I64_extend_i32_u(int32(uint32(cV)>>(uint(L)%32)))|ia<<(uint(D)%64)|ib<<(uint(u)%64))>>(uint(ai)%64))&j + aq*t + ar*q
	fM = fL - i
	fN = ao*s + int64(uint64(h9)>>(uint(ag)%64))&j + ap*t + aq*q + ar*p + fM>>(uint(d)%64)
	fO = fN - i
	ic = int64(*(*uint16)(unsafe.Add(a, uint32(cB))))
	id = int64(*(*uint8)(unsafe.Add(a, uint32(bq))))
	fP = ar*s + (ic | id<<(uint(u)%64)&bF)
	fQ = fP - i
	fR = base.I64_extend_i32_u(int32(uint32(cV)>>(uint(bk)%32))&K) + aq*s + ar*t + fQ>>(uint(d)%64)
	fS = fR - i
	fT = fP - fQ&k + as*s
	fU = as*t + fR - fS&k + fT>>(uint(d)%64)
	fV = as*q + fL - fM&k + fS>>(uint(d)%64) + fU>>(uint(d)%64)
	fW = fN + as*p - fO&k + fV>>(uint(d)%64)
	fX = as*r + fF - fG&k + fO>>(uint(d)%64) + fW>>(uint(d)%64)
	fY = fH + as*o - fI&k + fX>>(uint(d)%64)
	fZ = fz - fA&k + fI>>(uint(d)%64) + fY>>(uint(d)%64)
	f0 = fB - fC&k + fZ>>(uint(d)%64)
	f1 = fr - fs&k + fC>>(uint(d)%64) + f0>>(uint(d)%64)
	f2 = ft - fu&k + f1>>(uint(d)%64)
	f3 = fh - fi&k + fu>>(uint(d)%64) + f2>>(uint(d)%64)
	bG = f3>>(uint(d)%64) + (fJ - fK&k)
	at = bG >> (uint(d) % 64)
	a7 = at*s + fT&j
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(a7)
	ie = int64(uint64(a7) >> (uint(D) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+321))) = uint8(ie)
	aB = at*t + fU&j + a7>>(uint(d)%64)
	f4 = 11
	ig = int64(uint64(aB) >> (uint(f4) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+324))) = uint8(ig)
	ih = int64(uint64(aB) >> (uint(aA) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+323))) = uint8(ih)
	f5 = 31
	bH = 5
	ii = int64(uint64(a7)>>(uint(u)%64))&f5 | aB<<(uint(bH)%64)
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(ii)
	a8 = at*q + fV&j + aB>>(uint(d)%64)
	ij = int64(uint64(a8) >> (uint(a6) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(ij)
	f6 = 1572864
	f7 = 19
	ik = a8<<(uint(ai)%64) | int64(uint64(aB&f6)>>(uint(f7)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+325))) = uint8(ik)
	aC = at*p + fW&j + a8>>(uint(d)%64)
	f8 = 9
	il = int64(uint64(aC) >> (uint(f8) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+329))) = uint8(il)
	im = int64(uint64(aC) >> (uint(az) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+328))) = uint8(im)
	f9 = 2080768
	ga = 14
	in = aC<<(uint(ag)%64) | int64(uint64(a8&f9)>>(uint(ga)%64))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(in)
	aD = at*r + fX&j + aC>>(uint(d)%64)
	io = int64(uint64(aD) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c+332))) = uint8(io)
	gb = 4
	ip = int64(uint64(aD) >> (uint(gb) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+331))) = uint8(ip)
	gc = 17
	iq = aD<<(uint(gb)%64) | int64(uint64(aC&1966080)>>(uint(gc)%64))
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(iq)
	a9 = at*o + fY&j + aD>>(uint(d)%64)
	ir = int64(uint64(a9) >> (uint(ag) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(ir)
	is = a9<<(uint(az)%64) | int64(uint64(aD&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(c+333))) = uint8(is)
	aE = fZ&j + a9>>(uint(d)%64)
	it = int64(uint64(aE) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(c+337))) = uint8(it)
	iu = int64(uint64(aE) >> (uint(ai) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+336))) = uint8(iu)
	iv = aE<<(uint(a6)%64) | int64(uint64(a9&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(iv)
	ba = f0&j + aE>>(uint(d)%64)
	iw = int64(uint64(ba) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(iw)
	ix = int64(uint64(ba) >> (uint(bH) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(ix)
	bb = f1&j + ba>>(uint(d)%64)
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(bb)
	iy = ba<<(uint(aA)%64) | int64(uint64(aE&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(c+338))) = uint8(iy)
	iz = int64(uint64(bb) >> (uint(D) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+342))) = uint8(iz)
	aF = f2&j + bb>>(uint(d)%64)
	iA = int64(uint64(aF) >> (uint(f4) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+345))) = uint8(iA)
	iB = int64(uint64(aF) >> (uint(aA) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+344))) = uint8(iB)
	iC = int64(uint64(bb)>>(uint(u)%64))&f5 | aF<<(uint(bH)%64)
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(iC)
	bc = f3&j + aF>>(uint(d)%64)
	iD = int64(uint64(bc) >> (uint(a6) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(iD)
	iE = bc<<(uint(ai)%64) | int64(uint64(aF&f6)>>(uint(f7)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+346))) = uint8(iE)
	gd = bc >> (uint(d) % 64)
	bI = gd + bG&j
	iF = int64(uint64(bI) >> (uint(gc) % 64))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(iF)
	iG = int64(uint64(bI) >> (uint(f8) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+350))) = uint8(iG)
	iH = bI<<(uint(ag)%64) | int64(uint64(bc&f9)>>(uint(ga)%64))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(iH)
	iI = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(gd)+base.I32_wrap_i64(bG)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(c+349))) = uint8(iI)
	W = c + 8
	X = c + 128
	cX = 0
	gF = m.G0
	b = gF - 2272
	m.G0 = b
	Y = cX
q:
	cY = b + 2016 + Y
	aM = 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+320+int32(uint32(Y)>>3)))))
	gG = int32(uint32(cZ)>>(uint((Y+aM)&7)%32)) & aM
	*(*uint8)(unsafe.Add(a, uint32(cY+aM))) = uint8(gG)
	gH = int32(uint32(cZ)>>(uint(Y&6)%32)) & aM
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(gH)
	c0 = Y + 2
	if c0 != 256 {
		Y = c0
		goto q
	}
	Z = cX
	aN = 254
r:
	br = Z + 1
	aO = Z + (b + 2016)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if gI == 0 {
		goto b
	}
	if 254 < uint32(Z) {
		goto b
	}
	c1 = 5
	if uint32(c1) <= uint32(aN) {
		goto s
	}
	c2 = aN
t:
	bs = Z
	aP = 1
	c3 = br
u:
	c4 = b + 2016 + c3
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(c4))))
	if c5 == 0 {
		goto c
	}
	c6 = c5 << (uint(aP) % 32)
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	c8 = int32(int64(c6) + int64(c7))
	if c8 <= 15 {
		goto v
	}
	c9 = c7 - c6
	if c9 < -15 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(c9)
	bt = bs
w:
	bu = bt + (b + 2016 | 1)
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if gK == 0 {
		goto x
	}
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(gM)
	da = bt + 1
	if da != 255 {
		bt = da
		goto w
	}
c:
	db = 1
	dc = aP + db
	if aP != c2+1 {
		bs = bs + db
		aP = dc
		c3 = dc + Z
		goto u
	}
b:
	if br != 256 {
		Z = br
		aN = aN - 1
		goto r
	}
	aa = 0
y:
	dd = b + 1760 + aa
	aQ = 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(aa)>>3)))))
	gN = int32(uint32(de)>>(uint((aa+aQ)&7)%32)) & aQ
	*(*uint8)(unsafe.Add(a, uint32(dd+aQ))) = uint8(gN)
	gO = int32(uint32(de)>>(uint(aa&6)%32)) & aQ
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(gO)
	df = aa + 2
	if df != 256 {
		aa = df
		goto y
	}
	ab = 0
	aR = 254
z:
	bv = ab + 1
	aS = ab + (b + 1760)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if gP == 0 {
		goto d
	}
	if 254 < uint32(ab) {
		goto d
	}
	dg = 5
	if uint32(dg) <= uint32(aR) {
		goto A
	}
	dh = aR
B:
	bw = ab
	aT = 1
	di = bv
C:
	dj = b + 1760 + di
	dk = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	if dk == 0 {
		goto e
	}
	dl = dk << (uint(aT) % 32)
	dm = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	dn = int32(int64(dl) + int64(dm))
	if dn <= 15 {
		goto D
	}
	do = dm - dl
	if do < -15 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(do)
	bx = bw
E:
	by = bx + (b + 1760 | 1)
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gR == 0 {
		goto F
	}
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(gT)
	dp = bx + 1
	if dp != 255 {
		bx = dp
		goto E
	}
e:
	dq = 1
	dr = aT + dq
	if aT != dh+1 {
		bw = bw + dq
		aT = dr
		di = dr + ab
		goto C
	}
d:
	if bv != 256 {
		ab = bv
		aR = aR - 1
		goto z
	}
	ds = b + 480
	Fn27488(m, ds, X)
	a = m.M
	iJ = *(*int64)(unsafe.Add(a, uint32(X)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(c+168)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(c+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(c+184)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(X - -64)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iR
	eY = 200
	iS = *(*int64)(unsafe.Add(a, uint32(c+eY)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iS
	eZ = 240
	iT = *(*int64)(unsafe.Add(a, uint32(c+eZ)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(c+232)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(c+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(c+216)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(c+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iX
	h = b + 320
	n = b + 160
	Fn27491(m, h, n)
	a = m.M
	e = b + 440
	Fn27483(m, b, h, e)
	a = m.M
	f = b + 360
	g = b + 400
	Fn27483(m, b+40, f, g)
	a = m.M
	Fn27483(m, b+80, g, e)
	a = m.M
	Fn27483(m, b+120, h, f)
	a = m.M
	Fn27484(m, h, b, ds)
	a = m.M
	Fn27483(m, n, h, e)
	a = m.M
	x = b + eY
	Fn27483(m, x, f, g)
	a = m.M
	y = b + eZ
	Fn27483(m, y, g, e)
	a = m.M
	w = b + 280
	Fn27483(m, w, h, f)
	a = m.M
	dt = b + 640
	Fn27488(m, dt, n)
	a = m.M
	Fn27484(m, h, b, dt)
	a = m.M
	Fn27483(m, n, h, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, h, f)
	a = m.M
	du = b + 800
	Fn27488(m, du, n)
	a = m.M
	Fn27484(m, h, b, du)
	a = m.M
	Fn27483(m, n, h, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, h, f)
	a = m.M
	dv = b + 960
	Fn27488(m, dv, n)
	a = m.M
	Fn27484(m, h, b, dv)
	a = m.M
	Fn27483(m, n, h, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, h, f)
	a = m.M
	dw = b + 1120
	Fn27488(m, dw, n)
	a = m.M
	Fn27484(m, h, b, dw)
	a = m.M
	Fn27483(m, n, h, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, h, f)
	a = m.M
	dx = b + 1280
	Fn27488(m, dx, n)
	a = m.M
	Fn27484(m, h, b, dx)
	a = m.M
	Fn27483(m, n, h, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, h, f)
	a = m.M
	dy = b + 1440
	Fn27488(m, dy, n)
	a = m.M
	Fn27484(m, h, b, dy)
	a = m.M
	Fn27483(m, n, h, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, h, f)
	a = m.M
	Fn27488(m, b+1600, n)
	a = m.M
	v = 0
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(W))) = v
	*(*int64)(unsafe.Add(a, uint32(c+52))) = v
	dz = c + 48
	*(*int32)(unsafe.Add(a, uint32(dz))) = 1
	*(*int64)(unsafe.Add(a, uint32(c+60))) = v
	*(*int64)(unsafe.Add(a, uint32(c+68))) = v
	*(*int64)(unsafe.Add(a, uint32(c+76))) = v
	*(*int64)(unsafe.Add(a, uint32(c+92))) = v
	*(*int64)(unsafe.Add(a, uint32(c+84))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c+100))) = v
	*(*int64)(unsafe.Add(a, uint32(c+108))) = v
	*(*int64)(unsafe.Add(a, uint32(c+116))) = v
	*(*int32)(unsafe.Add(a, uint32(c+124))) = 0
	aU = 255
	ac = 254
G:
	dA = b + 2016 + ac
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(dA+1))))
	if gU == 0 {
		goto H
	}
	ax = ac + 1
f:
	if ax < 0 {
		goto h
	}
	ay = ax
I:
	Fn27491(m, b+320, W)
	a = m.M
	aV = int32(*(*int8)(unsafe.Add(a, uint32(ay+(b+2016)))))
	if 0 < aV {
		goto J
	}
	if 0 <= aV {
		goto i
	}
	dG = 160
	dH = b + dG
	bA = b + 320
	Fn27483(m, dH, bA, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, bA, f)
	a = m.M
	Fn27490(m, bA, dH, b+480+int32(uint32((0-aV)&254)>>1)*dG)
	a = m.M
i:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(b+1760+ay))))
	if 0 < aW {
		goto K
	}
	if 0 <= aW {
		goto j
	}
	bC = b + 320
	Fn27483(m, b+160, bC, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, bC, f)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d1 - d2
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d0 - dZ
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dY - dX
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dW - dV
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dU - dT
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dS - dR
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dQ - dP
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dO - dN
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dM - dL
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dK - dJ
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d1 + d2
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dZ + d0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dX + dY
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dV + dW
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dT + dU
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dR + dS
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dP + dQ
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dN + dO
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dM + dL
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dJ + dK
	z = 1
	bD = int32(uint32((0-aW)&254)>>(uint(z)%32)) * 120
	Fn27483(m, g, bC, bD+24425064)
	a = m.M
	Fn27483(m, f, f, bD+24425024)
	a = m.M
	Fn27483(m, e, bD+24425104, w)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+276))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+412))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+376))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+380))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+420))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+384))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+428))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+432))
	el = *(*int32)(unsafe.Add(a, uint32(b)+396))
	em = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = el + em
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ej + ek
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eh + ei
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ef + eg
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ed + ee
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eb + ec
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d9 + ea
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d7 + d8
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = d5 + d6
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d3 + d4
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = em - el
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ek - ej
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ei - eh
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eg - ef
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ee - ed
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ec - eb
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ea - d9
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d8 - d7
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d6 - d5
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d4 - d3
	en = g7 << (uint(z) % 32)
	eo = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = en - eo
	ep = g6 << (uint(z) % 32)
	eq = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ep - eq
	er = g5 << (uint(z) % 32)
	es = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = er - es
	et = g4 << (uint(z) % 32)
	eu = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = et - eu
	ev = g3 << (uint(z) % 32)
	ew = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ev - ew
	ex = g2 << (uint(z) % 32)
	ey = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ex - ey
	ez = g1 << (uint(z) % 32)
	eA = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ez - eA
	eB = g0 << (uint(z) % 32)
	eC = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eB - eC
	eD = gZ << (uint(z) % 32)
	eE = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eD - eE
	eF = gY << (uint(z) % 32)
	eG = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eF - eG
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = en + eo
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = ep + eq
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = er + es
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = et + eu
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ev + ew
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ex + ey
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ez + eA
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eB + eC
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eD + eE
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = eF + eG
j:
	Fn27483(m, W, b+320, e)
	a = m.M
	Fn27483(m, dz, f, g)
	a = m.M
	Fn27483(m, c+88, g, e)
	a = m.M
	if 0 < ay {
		ay = ay - 1
		goto I
	}
h:
	m.G0 = b + 2272
	g8 = m.G0
	eH = 176
	N = g8 - eH
	m.G0 = N
	bE = N + 96
	Fn27481(m, bE, c+88)
	a = m.M
	eI = 48
	eJ = N + eI
	Fn27483(m, eJ, c+8, bE)
	a = m.M
	Fn27483(m, N, c+eI, bE)
	a = m.M
	Fn27480(m, c+288, N)
	a = m.M
	Fn27480(m, N+144, eJ)
	a = m.M
	eK = c + 319
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(N)+144)))
	hb = g9 ^ ha<<7
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(hb)
	m.G0 = N + eH
	eL = 0
	hc = m.G0
	l = hc - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c + 288
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(eL)
	aX = eL
L:
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	he = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eM = he + aX
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	hg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eN = hg + aX
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	hi = hd | (hf ^ hh)
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(hi)
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	eO = 1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(eM+eO))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(eN+eO))))
	hm = hj | (hk ^ hl)
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(hm)
	eP = aX + 2
	if eP != 32 {
		aX = eP
		goto L
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(hn)
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	eQ = 1
	hp = ho - eQ
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(hp)
	hq = int32(*(*uint16)(unsafe.Add(a, _consts[111])))
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	hs = int32(uint32(hq)>>2) ^ int32(uint32(hr)>>15)
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(hs)
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if c+288 == l0 {
		goto M
	}
	eR = ht - eQ
N:
	eS = 0
	hu = m.G0
	C = hu - 16
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c + 288
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(eS)
	aY = eS
O:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	hw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eT = hw + aY
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	hy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eU = hy + aY
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	hA = hv | (hx ^ hz)
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(hA)
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	eV = 1
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(eT+eV))))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eU+eV))))
	hE = hB | (hC ^ hD)
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(hE)
	eW = aY + 2
	if 32 != eW {
		aY = eW
		goto O
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	eX = 1
	ad = eR | (int32(uint32(hF-eX)>>31) - eX)
a:
	m.G0 = c + 592
	return ad
o:
	cx = 128 - aK
	if cx != 0 {
		goto P
	}
Q:
	Fn27423(m, J, aJ, V, V+640)
	a = m.M
	base.MemoryFill(m, aJ, int32(0), int32(112))
	goto g
P:
	base.MemoryCopy(m, cw, int32(24424480), cx)
	goto Q
s:
	c2 = c1
	goto t
v:
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(c8)
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(gJ)
	goto c
x:
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(gL)
	goto c
A:
	dh = dg
	goto B
D:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(dn)
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(gQ)
	goto e
F:
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(gS)
	goto e
H:
	dB = b + 1760 + ac
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(dB+1))))
	if gV != 0 {
		ax = aU
		goto f
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if gW != 0 {
		goto R
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if gX != 0 {
		goto S
	}
	dC = 2
	dD = ac - dC
	if dD != -2 {
		aU = aU - dC
		ac = dD
		goto G
	}
	goto h
R:
	ax = aU - 1
	goto f
S:
	ax = ac
	goto f
J:
	dE = 160
	dF = b + dE
	bz = b + 320
	Fn27483(m, dF, bz, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, bz, f)
	a = m.M
	Fn27484(m, bz, dF, b+480+int32(uint32(aV&254)>>1)*dE)
	a = m.M
	goto i
K:
	dI = b + 160
	bB = b + 320
	Fn27483(m, dI, bB, e)
	a = m.M
	Fn27483(m, x, f, g)
	a = m.M
	Fn27483(m, y, g, e)
	a = m.M
	Fn27483(m, w, bB, f)
	a = m.M
	Fn27492(m, bB, dI, int32(uint32(aW&254)>>1)*120+24425024)
	a = m.M
	goto j
M:
	eR = -1
	goto N
}
func Fn27593(m *base.Module, l0 int32) int32 {
	a := m.M
	var az, ev, ew, bT, ex, ey, ez, ab, eA, eB, H, aA, bU, eC, bV, bW int32
	var bX, eD, bY, w, bZ, eE, eF, p, eG, aB, b0, eH, eI, eJ, eK, b1 int32
	var eL, eM, I, eN, eO, eP, eQ, J, b2, b3, eR, eS, b4, aC, b5, j int32
	var aD, eT, K, b6, eU, eV, b7, eW, eX, aE, b8, aF, b9, ca, eY, eZ int32
	var cb, aG, cc, e0, e1, cd, e2, ce, ac, cf, cg, ch, e3, ad, f, e4 int32
	var e5, ae, e6, e7, e8, e9, aH, ci, fa, fb, cj, fc, ck, cl, fd, fe int32
	var cm, ff, cn, aI, x, fg, aJ, fh, aK, fi, af, y, fj, aL, fk, aM int32
	var fl, ag, L, co, cp, fm, fn, cq, cr, s, cs, fo, fp, fq, ct, fr int32
	var fs, ft, fu, aN, d, aO, cu, k, cv, fv, fw, fx, cw, fy, fz, fA int32
	var fB, aP, fC, z, g, e, ah, fD, cx, fE, fF, ai, aQ, c, A, fG int32
	var fH, aR, aj, ak, fI, cy, l, fJ, fK, fL, aS, fM, fN, fO, aT, fP int32
	var fQ, fR, fS, fT, h, aU, aV, fU, fV, fW, u, fX, aW, fY, fZ, cz int32
	var cA, f0, f1, cB, cC, aX, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, cD, cE, gf, gg, cF, gh, al, am, aY, gi, gj, gk, gl int32
	var gm, gn, gp, gq, an, gr, cG, aZ, gs, gt, gu, gv, cH, gw, gx, gy int32
	var n, gz, gA, N, cI, cJ, gB, gC, cK, gD, a0, gE, gF, cL, cM, gG int32
	var cN, gH, gI, gJ, gK, O, cO, cP, gL, gM, cQ, a1, cR, a2, cS, cT int32
	var v, cU, gN, a3, b, a4, cV, gO, gP, cW, gQ, gR, cX, gS, gT, gU int32
	var cY, cZ, gV, gW, gX, gY, c0, c1, gZ, g0, g1, c2, g2, g3, c3, g4 int32
	var g5, c4, g6, g7, c5, g8, g9, c6, ha, hb, c7, c8, hc, hd, c9, he int32
	var hf, da, hg, hh, db, dc, hi, hj, dd, de, hk, hl, df, hm, hn, dg int32
	var ao, ho, hp, dh, di, hq, hr, hs, dj, dk, ht, dl, hu, hv, dm, dn int32
	var hw, hx, do, hy, dp, P, hz, dq, hA, a5, dr, hB, hC, ds, dt, hD int32
	var hE, a6, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, du, hR int32
	var hS, hT, hU, hV, hW, hX, hY, a7, o, hZ, a8, h0, a9, dv, ba, h1 int32
	var h2, h3, dw, B, Q, dx, dy, h4, h5, dz, h6, h7, h8, h9, ia, ib int32
	var ic, bb, bc, id, ie, q, ig int32
	var R, dA, dB, dC, ap, aq, dD, ih, i, dE, S, C, ar, dF, dG, dH int64
	var T, ii, bd, be, dI, dJ, bf, ij, as, dK, dL, U, at, bg, bh, dM int64
	var dN, V, bi, bj, dO, dP, au, av, bk, W, bl, bm, bn, dQ, dR, bo int64
	var X, Y, dS, dT, D, ik, dU, il, im, dV, dW, t, bp, bq, in, io int64
	var dX, br, bs, aw, ip, E, dY, dZ, d0, Z, d1, ax, d2, iq, ir, is int64
	var F, d3, d4, G, bt, d5, aa, bu, bv, it, bw, d6, iu, bx, d7, iv int64
	var by, d8, iw, bz, d9, ix, bA, ea, iy, bB, eb, iz, bC, ec, iA, bD int64
	var ed, iB, bE, ee, iC, bF, bG, iD, bH, ef, iE, bI, eg, iF, bJ, eh int64
	var iG, bK, bL, iH, bM, ei, iI, ej, ek, bN, el, iJ, bO, em, iK, bP int64
	var en, iL, bQ, eo, iM, bR, ep, iN, iO, eq, iP, r, iQ, iR int64
	var er, bS, es, iS, ay, et, eu float64
	_, _ = fI, hP
	az = 0
	ev = m.G0
	m.G0 = ev - 32
	ew = m.G0
	if ew < az {
		goto aP
	}
	bT = -1
	if l0 == 0 {
		bb = bT
		goto k
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ex == 0 {
		goto aQ
	}
aR:
	ab = 1
u:
	R = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	eA = base.B2i32(R == 0)
	if eA == 0 {
		goto aS
	}
	bZ = ab
aT:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if eE&16 != 0 {
		i = 0
		goto v
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eF&8|bZ == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	eG = *(*int32)(unsafe.Add(a, uint32(p)))
	if eG != 0 {
		goto aU
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if b0 == 3 {
		I = 0
		goto j
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if eH != 0 {
		goto aV
	}
	b1 = b0
aW:
	if b1 != 0 {
		goto aX
	}
aY:
	ih = Fn27676(m, p, 0, 0, 15)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if ih < 0 {
		I = -1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 3
	I = 0
j:
	if 0 <= I {
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+12)))
	if eO == 22 {
		goto aZ
	}
a0:
	J = l0 + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b2 == 0 {
		goto a1
	}
	b3 = Fn27692(m, b2)
	a = m.M
	if J == 0 {
		goto w
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = eS
a2:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b4
w:
	q = -1
c:
	ig = m.G0
	m.G0 = ig + 32
	return q
aP:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bc = l0 + 8
	if bc != 0 {
		goto a4
	}
a5:
	id = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27719(m, id)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	Fn28045(m, j)
	a = m.M
	q = -1
	goto c
k:
	q = bb
	goto c
aQ:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ey&8 == 0 {
		ab = az
		goto u
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ez&4 != 0 {
		ab = az
		goto u
	}
	goto aR
f:
	Fn27612(m, l0)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	bb = 0
	goto k
v:
	b5 = base.I32_wrap_i64(i)
	j = Fn28044(m, b5<<4)
	a = m.M
	if j == 0 {
		bb = bT
		goto k
	}
	if R == 0 {
		goto a6
	}
	dE = 0
	aD = 12
	S = dE
	C = -1
	ar = dE
	dF = R
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = eT + aD
	b6 = *(*int32)(unsafe.Add(a, uint32(K-12)))
	if b6 == 0 {
		T = C
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(K-4)))
	if eU != 0 {
		goto x
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if eV != 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K-8)))
	if b7 == 0 {
		T = C
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eW == 0 {
		T = C
		goto l
	}
x:
	dG = *(*int64)(unsafe.Add(a, uint32(b6)+72))
	if uint64(C) < uint64(dG) {
		goto a8
	}
	dH = dG
a9:
	T = dH
l:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if eX == 0 {
		goto ba
	}
	bd = S
	be = dF
bb:
	dI = ar + 1
	if uint64(dI) < uint64(be) {
		aD = aD + 16
		S = bd
		C = T
		ar = dI
		dF = be
		goto a7
	}
	dJ = bd
	bf = T
bc:
	if uint64(dJ) < uint64(i) {
		goto bd
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cc&8 != 0 {
		goto be
	}
	cd = cc
bf:
	if cd&8 != 0 {
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ij = *(*int64)(unsafe.Add(a, uint32(e2)+24))
	if ij&131072 == 0 {
		goto g
	}
	if bf != -1 {
		bp = bf
		goto y
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if as == 0 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if as == 1 {
		goto bg
	}
	dL = 0
	ac = ce
	U = dL
	at = dL
	bg = -1
bh:
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cf == 0 {
		goto bi
	}
	bh = *(*int64)(unsafe.Add(a, uint32(cf)+72))
	if uint64(U) < uint64(bh) {
		goto bj
	}
	dM = U
bk:
	if uint64(bh) < uint64(U) {
		goto bl
	}
	dN = at
bm:
	V = dM
	bi = dN
bn:
	cg = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	if cg == 0 {
		goto bo
	}
	bj = *(*int64)(unsafe.Add(a, uint32(cg)+72))
	if uint64(V) < uint64(bj) {
		goto bp
	}
	dO = V
bq:
	if uint64(bj) < uint64(V) {
		goto br
	}
	dP = at + 1
bs:
	au = dO
	av = dP
bt:
	bk = at + 2
	if as&-2 != bk {
		ac = ac + 32
		U = au
		at = bk
		bg = av
		goto bh
	}
	if as&1 == 0 {
		bo = au
		X = av
		goto z
	}
	W = au
	bl = bk
	bm = av
bu:
	ch = *(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(bl)<<4)))
	if ch == 0 {
		bo = W
		X = bm
		goto z
	}
	bn = *(*int64)(unsafe.Add(a, uint32(ch)+72))
	if uint64(bn) < uint64(W) {
		goto bv
	}
	dQ = bl
bw:
	if uint64(W) < uint64(bn) {
		goto bx
	}
	dR = W
by:
	bo = dR
	X = dQ
z:
	if X == -1 {
		bp = bo
		goto y
	}
	Y = 0
	e3 = m.G0
	ad = e3 - 16
	m.G0 = ad
	f = l0 + 8
	dS = Fn27637(m, l0, X, f)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if dS == 0 {
		t = Y
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(e5+base.I32_wrap_i64(X)<<4)))
	dT = *(*int64)(unsafe.Add(a, uint32(ae)+32))
	D = dS + dT
	if base.B2i32(uint64(dT) <= uint64(D))&base.B2i32(0 <= D) == 0 {
		goto bz
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+12)))
	if e6&8 == 0 {
		goto bA
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e8 = Fn27720(m, e7, D, 0)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e8 < 0 {
		goto bB
	}
	ik = Fn27718(m, aH, ad+12, 4)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if ik != 4 {
		goto bC
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ff == 134695760 {
		goto bD
	}
	dU = D
bE:
	cn = 1
	il = *(*int64)(unsafe.Add(a, uint32(ae)+40))
	if 4294967294 < uint64(il) {
		aI = cn
		goto A
	}
	im = *(*int64)(unsafe.Add(a, uint32(ae)+32))
	if 4294967294 < uint64(im) {
		aI = cn
		goto A
	}
	aI = 0
A:
	if aI != 0 {
		goto bF
	}
	dV = 12
bG:
	dW = dU + dV
	if dW < 0 {
		goto bH
	}
	t = dW
e:
	m.G0 = ad + 16
	if t != 0 {
		bq = t
		goto B
	}
	Fn28045(m, j)
	a = m.M
	q = -1
	goto c
bI:
	if w == 0 {
		goto f
	}
	if uint64(aq) <= uint64(R) {
		i = aq
		goto v
	}
	aC = l0 + 8
	if aC != 0 {
		goto bJ
	}
bK:
	q = -1
	goto c
aS:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = eB + 12
	aA = ab
	dA = R
	dB = 0
bL:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	eC = *(*int32)(unsafe.Add(a, uint32(H-4)))
	if eC != 0 {
		goto bM
	}
	bW = 1
	if bU&bW != 0 {
		ap = 0
		w = bW
		goto m
	}
	dC = 1
	bX = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if bX == 0 {
		ap = dC
		w = aA
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if eD != 0 {
		goto bN
	}
	bY = aA
bO:
	ap = dC
	w = bY
m:
	aq = ap + dB
	dD = dA - 1
	if dD != 0 {
		H = H + 16
		aA = w
		dA = dD
		dB = aq
		goto bL
	}
	if aq != 0 {
		goto bI
	}
	bZ = w
	goto aT
bM:
	bV = 1
	ap = base.I64_extend_i32_u(bU^bV) & 255
	w = bV
	goto m
bN:
	bY = 1
	goto bO
aU:
	aB = p + 12
	if aB != 0 {
		goto bP
	}
bQ:
	I = -1
	goto j
bP:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = 28
	goto bQ
aV:
	eI = Fn27677(m, p)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI < 0 {
		I = -1
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)+36))
	b1 = eK
	goto aW
a:
	return 0
aX:
	Fn27719(m, p)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto aY
aZ:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+12)+4))
	if eQ == 44 {
		goto f
	}
	goto a0
a1:
	if J == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 18
	b4 = 0
	goto a2
bJ:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = 20
	goto bK
a6:
	dJ = 0
	bf = -1
	goto bc
a8:
	dH = C
	goto a9
ba:
	if uint64(i) <= uint64(S) {
		goto bR
	}
	b8 = j + base.I32_wrap_i64(S)<<4
	*(*int64)(unsafe.Add(a, uint32(b8))) = ar
	aF = 0
	b9 = l0 + 8
	ca = Fn27608(m, l0, ar, aF, b9)
	a = m.M
	if ca == aF {
		goto bS
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ca)+48))
	eZ = Fn27738(m, eY, 0, aF, b9)
	a = m.M
	cb = eZ
bT:
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = cb
	ii = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bd = S + 1
	be = ii
	goto bb
bR:
	Fn28045(m, j)
	a = m.M
	aE = l0 + 8
	if aE != 0 {
		goto bU
	}
bV:
	q = -1
	goto c
bU:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = 20
	goto bV
bS:
	cb = 0
	goto bT
bd:
	Fn28045(m, j)
	a = m.M
	aG = l0 + 8
	if aG != 0 {
		goto bW
	}
bX:
	q = -1
	goto c
bW:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = 20
	goto bX
C:
	cr = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if s == cr {
		aN = cr
		goto D
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cs != 0 {
		goto bY
	}
bZ:
	ct = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if ct != 0 {
		goto b0
	}
b1:
	aN = 0
D:
	if aN != 0 {
		goto a3
	}
	if i != 0 {
		goto b2
	}
b3:
	cH = -1
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	is = Fn27726(m, gw)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if is < 0 {
		a7 = cH
		goto E
	}
	gy = m.G0
	n = gy - 160
	m.G0 = n
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn27726(m, gz)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if F < 0 {
		goto b4
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gD&8 != 0 {
		goto b5
	}
b6:
	if i == 0 {
		goto F
	}
	a0 = j
	d3 = i
b7:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gF = *(*int32)(unsafe.Add(a, uint32(a0)))
	cL = gE + gF<<4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if cM != 0 {
		goto b8
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = gG
b9:
	gH = Fn27600(m, l0, cN, 512)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if 0 <= gH {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	r = -1
d:
	m.G0 = n + 160
	if r < 0 {
		a7 = cH
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)))
	iQ = Fn27726(m, hX)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	a7 = base.I32_wrap_i64(iQ >> 63)
E:
	Fn28045(m, j)
	a = m.M
	if a7 < 0 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	hZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if hZ != 0 {
		goto cb
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if h0 != 1 {
		goto cc
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if 2 <= uint32(dv) {
		goto cd
	}
	if dv != 1 {
		goto H
	}
	h1 = Fn27677(m, o)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if 0 <= h1 {
		goto H
	}
	B = -1
h:
	if B == 0 {
		goto ce
	}
	Q = l0 + 8
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dx == 0 {
		goto cf
	}
	dy = Fn27692(m, dx)
	a = m.M
	if Q == 0 {
		goto I
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	dz = h5
cg:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dz
I:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn27666(m, h6)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
G:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27719(m, h8)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	q = -1
	goto c
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if fj != 0 {
		goto ch
	}
	fk = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if fk == 1 {
		goto ci
	}
	io = Fn27676(m, y, 0, 0, 8)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if io < 0 {
		ag = -1
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = 1
	ag = 0
n:
	if 0 <= ag {
		dX = 0
		goto C
	}
	L = l0 + 8
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	if co == 0 {
		goto cj
	}
	cp = Fn27692(m, co)
	a = m.M
	if L == 0 {
		goto J
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(L))) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = fn
ck:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cq
J:
	Fn28045(m, j)
	a = m.M
	q = -1
	goto c
be:
	Fn27998(m, j, b5, 16, 18412)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cd = e1
	goto bf
B:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	fg = *(*int32)(unsafe.Add(a, uint32(x)))
	if fg != 0 {
		goto cl
	}
	fh = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if fh == 1 {
		goto cm
	}
	in = Fn27676(m, x, 0, bq, 17)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if in < 0 {
		af = -1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = 1
	af = 0
o:
	if 0 <= af {
		dX = bq
		goto C
	}
	goto g
y:
	if bp == 0 {
		goto g
	}
	bq = bp
	goto B
bg:
	dK = 0
	W = dK
	bl = dK
	bm = -1
	goto bu
bi:
	V = U
	bi = bg
	goto bn
bj:
	dM = bh
	goto bk
bl:
	dN = bg
	goto bm
bo:
	au = V
	av = bi
	goto bt
bp:
	dO = bj
	goto bq
br:
	dP = bi
	goto bs
bv:
	dQ = bm
	goto bw
bx:
	dR = bn
	goto by
bz:
	if f != 0 {
		goto cn
	}
co:
	t = Y
	goto e
cn:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	goto co
bA:
	t = D
	goto e
bB:
	if aH == 0 {
		goto cp
	}
	ci = Fn27692(m, aH)
	a = m.M
	if f == 0 {
		goto K
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(f))) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	cj = fb
cq:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cj
K:
	t = Y
	goto e
cp:
	if f == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 18
	cj = 0
	goto cq
bC:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ck == 0 {
		goto cr
	}
	cl = Fn27692(m, ck)
	a = m.M
	if f == 0 {
		goto L
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = fe
cs:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cm
L:
	t = Y
	goto e
cr:
	if f == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 18
	cm = 0
	goto cs
bD:
	dU = D + 4
	goto bE
bF:
	dV = 20
	goto bG
bH:
	if f != 0 {
		goto ct
	}
cu:
	t = Y
	goto e
ct:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	goto cu
cl:
	aJ = x + 12
	if aJ != 0 {
		goto cv
	}
cw:
	af = -1
	goto o
cv:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 28
	goto cw
cm:
	aK = x + 12
	if aK != 0 {
		goto cx
	}
cy:
	af = -1
	goto o
cx:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = 18
	goto cy
ch:
	aL = y + 12
	if aL != 0 {
		goto cz
	}
cA:
	ag = -1
	goto n
cz:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = 28
	goto cA
ci:
	aM = y + 12
	if aM != 0 {
		goto cB
	}
cC:
	ag = -1
	goto n
cB:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = 18
	goto cC
cj:
	if L == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 18
	cq = 0
	goto ck
bY:
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(s)))
	fp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.T0[cs].(func(*base.Module, int32, float64, int32))(m, fo, float64(0), fp)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto bZ
b0:
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	fs = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ft = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, fr, fs)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft != 0 {
		aN = -1
		goto D
	}
	goto b1
ce:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn27666(m, ia)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto f
b2:
	d = l0 + 8
	er = base.F64_convert_i64_u(i)
	aO = j
	br = 0
cD:
	bS = base.F64_div(base.F64_convert_i64_u(br), er)
	bs = br + 1
	es = base.F64_div(base.F64_convert_i64_u(bs), er)
	cu = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if k == cu {
		aP = cu
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = es
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = bS
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cv == 0 {
		goto p
	}
	iS = *(*float64)(unsafe.Add(a, uint32(k)+32))
	ay = base.F64_add(base.F64_mul(base.F64_sub(es, bS), float64(0)), bS)
	et = *(*float64)(unsafe.Add(a, uint32(k)+40))
	if base.F64_lt(iS, base.F64_sub(ay, et)) == 0 {
		goto cE
	}
cF:
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	fw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.T0[cv].(func(*base.Module, int32, float64, int32))(m, fv, ay, fw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = ay
p:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cw != 0 {
		goto cG
	}
cH:
	aP = 0
M:
	if aP != 0 {
		goto cI
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int64)(unsafe.Add(a, uint32(aO)))
	z = fC + base.I32_wrap_i64(aw)<<4
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g != 0 {
		goto cJ
	}
cK:
	e = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ah != 0 {
		ai = 1
		goto N
	}
	if e != 0 {
		goto cL
	}
cM:
	cx = 0
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if fE&8 == cx {
		ai = cx
		goto N
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ai = base.B2i32(fF&4 == 0)
N:
	aQ = z + 4
	if e != 0 {
		aR = ai
		aj = aQ
		goto O
	}
	c = Fn28044(m, 104)
	a = m.M
	if c != 0 {
		goto cN
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c
	if c != 0 {
		h = c
		aU = aQ
		aV = ai
		goto q
	}
	if d != 0 {
		goto cP
	}
b:
	Fn28045(m, j)
	a = m.M
	goto G
cE:
	if base.F64_ne(ay, float64(1)) != 0 {
		goto p
	}
	if base.F64_lt(et, float64(1)) == 0 {
		goto p
	}
	goto cF
cG:
	fy = *(*int32)(unsafe.Add(a, uint32(k)))
	fz = *(*int32)(unsafe.Add(a, uint32(k)+24))
	fA = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, fy, fz)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA != 0 {
		aP = -1
		goto M
	}
	goto cH
i:
	if bs != i {
		aO = aO + 16
		br = bs
		goto cD
	}
	goto b3
cI:
	if d != 0 {
		goto cQ
	}
cR:
	goto b
cQ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 32
	goto cR
cJ:
	ip = *(*int64)(unsafe.Add(a, uint32(g)+72))
	if uint64(ip) < uint64(dX) {
		goto i
	}
	goto cK
q:
	fU = Fn27632(m, l0, aw)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU < 0 {
		goto b
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if fW&8 != 0 {
		goto cS
	}
cT:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	dY = Fn27726(m, fY)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if dY < 0 {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = dY
	if aV != 0 {
		goto cV
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+84)))
	if f6 != 1 {
		goto cW
	}
cX:
	f9 = Fn27600(m, l0, h, 256)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 < 0 {
		goto b
	}
	dZ = Fn27637(m, l0, aw, d)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if dZ == 0 {
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = Fn27720(m, gc, dZ, 0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd < 0 {
		goto cY
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	gh = m.G0
	al = gh + -8192
	m.G0 = al
	am = l0 + 8
	eu = base.F64_convert_i64_u(d0)
	Z = d0
cZ:
	if Z == 0 {
		goto c0
	}
	aY = -1
	gi = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = 8192
	if uint64(d1) <= uint64(Z) {
		goto c1
	}
	ax = Z
c2:
	gj = Fn27655(m, gi, al, ax, am)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj < 0 {
		an = aY
		goto r
	}
	gl = Fn27658(m, l0, al, ax)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if gl < 0 {
		an = aY
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	d2 = Z - ax
	gp = Fn27667(m, gn, base.F64_div(base.F64_sub(eu, base.F64_convert_i64_u(d2)), eu))
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp == 0 {
		Z = d2
		goto cZ
	}
	if am != 0 {
		goto c3
	}
c4:
	an = aY
r:
	m.G0 = al - -8192
	if an < 0 {
		goto b
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if gr&8 == 0 {
		goto i
	}
	cG = 1
	iq = *(*int64)(unsafe.Add(a, uint32(h)+40))
	if 4294967294 < uint64(iq) {
		aZ = cG
		goto P
	}
	ir = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if 4294967294 < uint64(ir) {
		aZ = cG
		goto P
	}
	aZ = 0
P:
	gs = Fn27596(m, l0, h, aZ)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs < 0 {
		goto b
	}
	goto i
O:
	if g == 0 {
		h = e
		aU = aj
		aV = aR
		goto q
	}
	ak = 0
	fI = base.B2i32(ah != ak)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if cy == ak {
		goto c5
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l&16 == 0 {
		goto c6
	}
c7:
	if l&4 == 0 {
		goto c8
	}
c9:
	if l&1 == 0 {
		goto da
	}
	if l&64 != 0 {
		goto s
	}
	if ah != ak {
		aT = 0
		goto Q
	}
db:
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aT = fO
Q:
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(aT)
s:
	if l&8 == 0 {
		goto dc
	}
dd:
	if l&2 == 0 {
		goto de
	}
df:
	if l&32 == 0 {
		goto dg
	}
dh:
	if l&128 == 0 {
		goto di
	}
R:
	if cy == 0 {
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = fT
	aU = aj
	aV = aR
	goto q
dj:
	aR = 1
	aj = z + 4
	goto O
cL:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fD&65 != 0 {
		goto dj
	}
	goto cM
cN:
	if g != 0 {
		goto dk
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 656191
	fG = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(fG)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -2118778880
dl:
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto cO
dk:
	base.MemoryCopy(m, c, g, int32(104))
	goto dl
cP:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	goto b
c5:
	if d != 0 {
		goto dm
	}
dn:
	goto R
dm:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 20
	goto dn
c6:
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = fJ
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(fK)
	goto c7
c8:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fL
	goto c9
da:
	if ah != ak {
		goto do
	}
	fM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(g)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = fN
	if l&64 == 0 {
		goto db
	}
	goto s
do:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	if l&64 == aS {
		aT = aS
		goto Q
	}
	goto s
dc:
	fP = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fP
	goto dd
de:
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fQ
	goto df
dg:
	fR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fR
	goto dh
di:
	fS = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = fS
	goto R
cS:
	u = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = 65535
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 8
	fX = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(fX)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1310720
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = aW
	*(*uint16)(unsafe.Add(a, uint32(u)+64)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = aW
	goto cT
cU:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cz == 0 {
		goto dp
	}
	cA = Fn27692(m, cz)
	a = m.M
	if d == 0 {
		goto S
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	cB = f1
dq:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cB
S:
	goto b
dp:
	if d == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	cB = 0
	goto dq
dr:
	gu = Fn27595(m, l0, cC, h)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if 0 <= gu {
		goto i
	}
	goto b
cV:
	cC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cC != 0 {
		goto dr
	}
	aX = Fn27729(m, l0, aw, 8, 0, d)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	f3 = Fn27595(m, l0, aX, h)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn27700(m, aX)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if 0 <= f3 {
		goto i
	}
	goto b
cW:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	f8 = f7 & 65527
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(f8)
	goto cX
cY:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cD == 0 {
		goto ds
	}
	cE = Fn27692(m, cD)
	a = m.M
	if d == 0 {
		goto T
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = gg
dt:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cF
T:
	goto b
ds:
	if d == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	cF = 0
	goto dt
c0:
	an = 0
	goto r
c1:
	ax = d1
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = 32
	goto c4
b4:
	N = l0 + 8
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cI == 0 {
		goto du
	}
	cJ = Fn27692(m, cI)
	a = m.M
	if N == 0 {
		goto U
	}
	gB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	cK = gC
dv:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cK
U:
	r = -1
	goto d
du:
	if N == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 18
	cK = 0
	goto dv
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = n + 44
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
	goto b6
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	G = -1
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = Fn27726(m, gJ)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if bt < 0 {
		goto dw
	}
	a1 = n + 48
	d5 = 98
	cR = 0
	if a1 == 0 {
		goto dx
	}
	cT = Fn28044(m, 24)
	a = m.M
	if cT == 0 {
		a3 = cR
		goto V
	}
	v = cT
	cU = a1
dy:
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cU
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(gN)
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(base.B2i32(a1 == 0))
	a3 = v
V:
	b = a3
dz:
	if b == 0 {
		goto dA
	}
	aa = bt - F
	if 65535 < uint64(i) {
		goto W
	}
	if 4294967295 < uint64(F) {
		goto W
	}
	if uint64(aa) < 4294967296 {
		goto t
	}
W:
	cV = 4
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gO != 1 {
		goto X
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bv = bu + base.I64_extend_i32_u(cV)
	if uint64(bv) < uint64(bu) {
		goto X
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bv) <= uint64(it) {
		goto dB
	}
X:
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gP)
Y:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gQ != 1 {
		goto Z
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(bw) {
		goto Z
	}
	d6 = bw + 8
	iu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(d6) <= uint64(iu) {
		goto dC
	}
Z:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gR)
aa:
	gS = 45
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gT != 1 {
		goto ab
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bx) {
		goto ab
	}
	d7 = bx + 2
	iv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(d7) <= uint64(iv) {
		goto dD
	}
ab:
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gU)
ac:
	gW = 45
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gX != 1 {
		goto ad
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(by) {
		goto ad
	}
	d8 = by + 2
	iw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(d8) <= uint64(iw) {
		goto dE
	}
ad:
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gY)
ae:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g0 != 1 {
		goto af
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bz) {
		goto af
	}
	d9 = bz + 4
	ix = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(d9) <= uint64(ix) {
		goto dF
	}
af:
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g1)
ag:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g2 != 1 {
		goto ah
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bA) {
		goto ah
	}
	ea = bA + 4
	iy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ea) <= uint64(iy) {
		goto dG
	}
ah:
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g3)
ai:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g4 != 1 {
		goto aj
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(bB) {
		goto aj
	}
	eb = bB + 8
	iz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(eb) <= uint64(iz) {
		goto dH
	}
aj:
	g5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g5)
ak:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g6 != 1 {
		goto al
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(bC) {
		goto al
	}
	ec = bC + 8
	iA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ec) <= uint64(iA) {
		goto dI
	}
al:
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g7)
am:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g8 != 1 {
		goto an
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(bD) {
		goto an
	}
	ed = bD + 8
	iB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ed) <= uint64(iB) {
		goto dJ
	}
an:
	g9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g9)
ao:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ha != 1 {
		goto ap
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(bE) {
		goto ap
	}
	ee = bE + 8
	iC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ee) <= uint64(iC) {
		goto dK
	}
ap:
	hb = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hb)
aq:
	c8 = 4
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hc != 1 {
		goto ar
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bG = bF + base.I64_extend_i32_u(c8)
	if uint64(bG) < uint64(bF) {
		goto ar
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bG) <= uint64(iD) {
		goto dL
	}
ar:
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hd)
as:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if he != 1 {
		goto at
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bH) {
		goto at
	}
	ef = bH + 4
	iE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ef) <= uint64(iE) {
		goto dM
	}
at:
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hf)
au:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hg != 1 {
		goto av
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(bI) {
		goto av
	}
	eg = bI + 8
	iF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(eg) <= uint64(iF) {
		goto dN
	}
av:
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hh)
aw:
	dc = 1
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hi != dc {
		goto ax
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bJ) {
		goto ax
	}
	eh = bJ + 4
	iG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(eh) <= uint64(iG) {
		goto dO
	}
ax:
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hj)
t:
	de = 4
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hk != 1 {
		goto ay
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = bK + base.I64_extend_i32_u(de)
	if uint64(bL) < uint64(bK) {
		goto ay
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(bL) <= uint64(iH) {
		goto dP
	}
ay:
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hl)
az:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hm != 1 {
		goto aA
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bM) {
		goto aA
	}
	ei = bM + 4
	iI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ei) <= uint64(iI) {
		goto dQ
	}
aA:
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hn)
aB:
	ej = 65535
	if uint64(ej) <= uint64(i) {
		goto dR
	}
	ek = i
dS:
	ao = base.I32_wrap_i64(ek)
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ho != 1 {
		goto aC
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bN) {
		goto aC
	}
	el = bN + 2
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(el) <= uint64(iJ) {
		goto dT
	}
aC:
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hp)
aD:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hr != 1 {
		goto aE
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bO) {
		goto aE
	}
	em = bO + 2
	iK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(em) <= uint64(iK) {
		goto dU
	}
aE:
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hs)
aF:
	if 4294967294 < uint64(aa) {
		goto dV
	}
	dl = base.I32_wrap_i64(aa)
dW:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hu != 1 {
		goto aG
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bP) {
		goto aG
	}
	en = bP + 4
	iL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(en) <= uint64(iL) {
		goto dX
	}
aG:
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hv)
aH:
	if 4294967294 < uint64(F) {
		goto dY
	}
	dn = base.I32_wrap_i64(F)
dZ:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hw != 1 {
		goto aI
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(bQ) {
		goto aI
	}
	eo = bQ + 4
	iM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(eo) <= uint64(iM) {
		goto d0
	}
aI:
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hx)
aJ:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hy != 0 {
		goto d1
	}
	dp = 32
d2:
	P = *(*int32)(unsafe.Add(a, uint32(l0+dp)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hz&8 != 0 {
		a5 = 22
		goto aK
	}
	dq = 0
	if P == dq {
		a5 = dq
		goto aK
	}
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	a5 = hA
aK:
	dr = a5 & 65535
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hB != 1 {
		goto aL
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(bR) {
		goto aL
	}
	ep = bR + 2
	iN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ep) <= uint64(iN) {
		goto d3
	}
aL:
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hC)
aM:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hE == 0 {
		goto d4
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hI == 1 {
		goto d5
	}
	eq = 0
d6:
	hJ = Fn27658(m, l0, hH, eq)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if b != 0 {
		goto d7
	}
d8:
	if hJ < 0 {
		r = G
		goto d
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hN&8 != 0 {
		goto d9
	}
	if P == 0 {
		goto aN
	}
	hU = *(*int32)(unsafe.Add(a, uint32(P)))
	iP = int64(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	hV = Fn27658(m, l0, hU, iP)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV < 0 {
		r = G
		goto d
	}
aN:
	r = aa
	goto d
b8:
	cN = cM
	goto b9
ca:
	d4 = d3 - 1
	if d4 == 0 {
		goto F
	}
	a0 = a0 + 16
	d3 = d4
	goto b7
dw:
	O = l0 + 8
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cO == 0 {
		goto ea
	}
	cP = Fn27692(m, cO)
	a = m.M
	if O == 0 {
		goto aO
	}
	gL = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(O))) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = gM
eb:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cQ
aO:
	r = G
	goto d
ea:
	if O == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 18
	cQ = 0
	goto eb
dx:
	a2 = Fn28044(m, base.I32_wrap_i64(d5))
	a = m.M
	if a2 == 0 {
		a3 = cR
		goto V
	}
	cS = Fn28044(m, 24)
	a = m.M
	if cS != 0 {
		v = cS
		cU = a2
		goto dy
	}
	Fn28045(m, a2)
	a = m.M
	b = 0
	goto dz
dA:
	a4 = l0 + 8
	if a4 != 0 {
		goto ec
	}
ed:
	r = G
	goto d
ec:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a4))) = 14
	goto ed
dB:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cW == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	base.MemoryCopy(m, cW+base.I32_wrap_i64(bu), int32(9357270), cV)
	goto Y
dC:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cX == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d6
	*(*int64)(unsafe.Add(a, uint32(cX+base.I32_wrap_i64(bw)))) = 44
	goto aa
dD:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cY == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d7
	cZ = cY + base.I32_wrap_i64(bx)
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ)+1)) = uint8(gV)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(gS)
	goto ac
dE:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c0 == 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	c1 = c0 + base.I32_wrap_i64(by)
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c1)+1)) = uint8(gZ)
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(gW)
	goto ae
dF:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c2 == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(c2+base.I32_wrap_i64(bz)))) = 0
	goto ag
dG:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c3 == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	*(*int32)(unsafe.Add(a, uint32(c3+base.I32_wrap_i64(bA)))) = 0
	goto ai
dH:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c4 == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eb
	*(*int64)(unsafe.Add(a, uint32(c4+base.I32_wrap_i64(bB)))) = i
	goto ak
dI:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c5 == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ec
	*(*int64)(unsafe.Add(a, uint32(c5+base.I32_wrap_i64(bC)))) = i
	goto am
dJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c6 == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	*(*int64)(unsafe.Add(a, uint32(c6+base.I32_wrap_i64(bD)))) = aa
	goto ao
dK:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c7 == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee
	*(*int64)(unsafe.Add(a, uint32(c7+base.I32_wrap_i64(bE)))) = F
	goto aq
dL:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c9 == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	base.MemoryCopy(m, c9+base.I32_wrap_i64(bF), int32(9357265), c8)
	goto as
dM:
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if da == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(da+base.I32_wrap_i64(bH)))) = 0
	goto au
dN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if db == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	*(*int64)(unsafe.Add(a, uint32(db+base.I32_wrap_i64(bI)))) = bt
	goto aw
dO:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dd == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(dd+base.I32_wrap_i64(bJ)))) = dc
	goto t
dP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if df == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	base.MemoryCopy(m, df+base.I32_wrap_i64(bK), int32(9357275), de)
	goto az
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dg == 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ei
	*(*int32)(unsafe.Add(a, uint32(dg+base.I32_wrap_i64(bM)))) = 0
	goto aB
dR:
	ek = ej
	goto dS
dT:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dh == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	di = dh + base.I32_wrap_i64(bN)
	hq = int32(uint32(ao) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(di)+1)) = uint8(hq)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ao)
	goto aD
dU:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dj == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = em
	dk = dj + base.I32_wrap_i64(bO)
	ht = int32(uint32(ao) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dk)+1)) = uint8(ht)
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(ao)
	goto aF
dV:
	dl = -1
	goto dW
dX:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dm == 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = en
	*(*int32)(unsafe.Add(a, uint32(dm+base.I32_wrap_i64(bP)))) = dl
	goto aH
dY:
	dn = -1
	goto dZ
d0:
	do = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if do == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(do+base.I32_wrap_i64(bQ)))) = dn
	goto aJ
d1:
	dp = 36
	goto d2
d3:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ds == 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ep
	dt = ds + base.I32_wrap_i64(bR)
	hD = int32(uint32(dr) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dt)+1)) = uint8(hD)
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(dr)
	goto aM
d4:
	a6 = l0 + 8
	if a6 != 0 {
		goto ee
	}
ef:
	if b != 0 {
		goto eg
	}
eh:
	r = G
	goto d
ee:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = 20
	goto ef
eg:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if hF == 1 {
		goto ei
	}
ej:
	Fn28045(m, b)
	a = m.M
	goto eh
ei:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, hG)
	a = m.M
	goto ej
d5:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	eq = iO
	goto d6
d7:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if hL == 1 {
		goto ek
	}
el:
	Fn28045(m, b)
	a = m.M
	goto d8
ek:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, hM)
	a = m.M
	goto el
d9:
	hO = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n))) = hO
	hP = Fn27984(m, n+16, 23, 9016068, n)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	du = n + 16
	hR = Fn28022(m, du)
	a = m.M
	hS = Fn27658(m, l0, du, base.I64_extend_i32_u(hR))
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if 0 <= hS {
		goto aN
	}
	r = G
	goto d
cb:
	a8 = o + 12
	if a8 != 0 {
		goto em
	}
en:
	B = -1
	goto h
em:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = 28
	goto en
cc:
	a9 = o + 12
	if a9 != 0 {
		goto eo
	}
ep:
	B = -1
	goto h
eo:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = 18
	goto ep
cd:
	ba = o + 12
	if ba != 0 {
		goto eq
	}
er:
	B = -1
	goto h
eq:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = 29
	goto er
H:
	iR = Fn27676(m, o, 0, 0, 9)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	if !(iR < 0) {
		dw = 0
		*(*int32)(unsafe.Add(a, uint32(o)+36)) = dw
		B = dw
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 2
	B = -1
	goto h
cf:
	if Q == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 18
	dz = 0
	goto cg
a4:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = 32
	goto a5
}
