//go:build !arm64 && !amd64

package p82

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p81"
	"unsafe"
)

func Fn354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, R, S, T, k, U, V, W, X, Y, Z, aa, ab, ac int32
	var l, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, n, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var o, aX, aY, aZ, a0, a1, a2, a3, a4, p, a5, a6, q, a7, r, g int32
	var a8, s, t, a9, u, ba, c, bb, v, bc, bd, be, bf, bg, bh, i int32
	var f, bi, d, bj, w, bk, bl, bm, bn, bo, bp, x, y, bq, br, bs int32
	var bt, e, bu, z, bv, bw, bx, by, bz, bA, A, B, bB, bC, bD, bE int32
	var C, bF, bG, bH, bI, D, bJ, bK, bL, bM, j, bN, bO, bP, bQ, bR int32
	var h, bS, bT, bU, E, bV, bW, bX, bY, bZ, F, b0, b1, G, b2, H int32
	var b3, b4, b5, b6, b7, b8, I, J, K, L, N, O int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = S, W, Y, ab, ad, af, ah, aj, al, an, ap, ar, at, av, ax, az
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aD, aF, aH, aJ, aL, aN, aP, aR, aT, aV, aX, aZ, a1, bm, bs
	_, _, _, _, _, _, _ = bx, bD, bH, bL, bT, bY, b2
	P = m.G0
	b = P - 528
	m.G0 = b
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if Q == 0 {
		goto f
	}
g:
	W = Fn9949(m, 9071803, 14, 21504, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9952(m, 9071897, 21, 9182600, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = Fn9952(m, 9071919, 21, aa, 1, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 1
	ad = Fn9949(m, 9057968, 14, l, l, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9949(m, 9023184, 12, 2, 1, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn9949(m, 9101364, 13, 8388608, 1, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn9949(m, 9124967, 14, 4, 1, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9949(m, 9052333, 14, 8, 1, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9949(m, 9120842, 15, 16, 1, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9949(m, 9056691, 14, 32, 1, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9949(m, 9096571, 16, 64, 1, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn9949(m, 9044170, 15, 256, 1, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9949(m, 9114876, 15, 1024, 1, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9949(m, 9075302, 14, 8192, 1, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn9949(m, 9132551, 14, 16384, 1, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9949(m, 9027890, 12, 2048, 1, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9949(m, 9126605, 15, 128, 1, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn9949(m, 9029235, 14, 65536, 1, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn9949(m, 9082673, 16, 2, 1, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn9949(m, 9113750, 16, 524288, 1, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9949(m, 9049570, 15, 4194304, 1, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn9949(m, 9098276, 17, 4, 1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = 1
	aP = Fn9949(m, 9105008, 20, n, n, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn9949(m, 9123908, 21, 8192, 1, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn9949(m, 9118194, 20, 4, 1, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn9949(m, 9108372, 15, 0, 1, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = 1
	aX = Fn9949(m, 9096338, 18, o, o, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn9949(m, 9055007, 16, 2, 1, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn9949(m, 9083237, 16, 3, 1, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	a4 = Fn11250(m, a3, 8615507, 28)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+336))
	q = 2
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = 0
	g = Fn9722(m, p+32, a6, q, base.B2i32(a7 != q), r, r)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+356))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = t
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a9&64 != 0 {
		goto h
	}
	u = 262
i:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = u
	ba = *(*int32)(unsafe.Add(a, uint32(s)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ba
	c = Fn9436(m, 72)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 210453397504
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(v)
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(bc)
	b3 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b3
	b4 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = c
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = be
	base.MemoryFill(m, b+196, v, int32(332))
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, 8592726, 11, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bg
	f = Fn9617(m, b+196, i, i)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	d = Fn9436(m, 24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(w)
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bl
	I = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	bm = Fn9629(m, f, d, b+176, 1, w, b+40)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bo&64 != 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	x = bp - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto b
	}
	Fn27978(m, d)
	a = m.M
b:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	J = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	bs = Fn9629(m, f, br, b+152, 1, y, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	e = Fn9436(m, 24)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(z)
	bv = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(bv)
	bw = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bw
	K = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	bx = Fn9629(m, f, e, b+128, 1, z, b+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bz&64 != 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	A = bA - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	Fn27978(m, e)
	a = m.M
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	L = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	bD = Fn9629(m, f, bC, b+104, 1, B, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	N = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	bH = Fn9629(m, f, bG, b+80, 1, C, b+8)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	O = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	bL = Fn9629(m, f, bK, b+56, 1, D, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = f
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	if j == 0 {
		goto d
	}
	bN = Fn27948(m, j, 8729589)
	a = m.M
	if bN != 0 {
		goto j
	}
e:
	bP = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(bP)
k:
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = 172
	*(*int32)(unsafe.Add(a, _consts[23])) = 173
	*(*int32)(unsafe.Add(a, _consts[24])) = 174
l:
	bR = m.G0
	h = bR - 16
	m.G0 = h
	bS = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(h))) = 9749280
	bT = Fn11296(m, 25561480, bS, h)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	bV = Fn27955(m, E)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	bX = *(*int32)(unsafe.Add(a, _consts[27]))
	bY = Fn9949(m, E, bV, bW, 1, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	F = Fn9954(m, 9022361, 15)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1 + G
	b2 = 25489112
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = H + G
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, _consts[28])) = H
	m.G0 = b + 528
	return 0
f:
	Fn12395(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25496404
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = T
	*(*int32)(unsafe.Add(a, _consts[1])) = 171
	k = 0
	Fn11252(m, 25526288, k, k, 1)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = 1
		*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(V)
		goto g
	}
a:
	return 0
h:
	u = 6
	goto i
d:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if bQ == 0 {
		goto l
	}
	goto k
j:
	bO = Fn27948(m, j, 8933151)
	a = m.M
	if bO != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, az, aA, aB, aC, I, aD, J, K, w, L, aE, N, aF, aG, O int32
	var x, P, aH, Q, aI, aJ, aK, F, aL, aM, R, aN, aO, aP, S, y int32
	var T, aQ, U, aR, aS, V, aT, aU, W, aV, X, aW, aX, G, aY, aZ int32
	var H, a0, a1, c, a2, Y, a3, z, f, a4, Z, a5, a6, a7, a8, g int32
	var a9, aa, ba, bb, bc, bd, h, be, A, i, bf, ab, bg, bh, bi, bj int32
	var j, bk, ac, bl, bm, bn, bo, u, bp, B, k, bq, ad, br, bs, bt int32
	var bu, l, bv, ae, bw, bx, by, af, bz, bA, d, bB, ag, bC, C, n int32
	var bD, ah, bE, bF, bG, bH, o, bI, ai, bJ, bK, bL, bM, v, bN, D int32
	var p, bO, aj, bP, bQ, bR, bS, q, bT, ak, bU, bV, bW, al, bX, bY int32
	var am, bZ, e, b0, an, b1, E, r, b2, ao, b3, b4, b5, b6, s, b7 int32
	var ap, b8, b9, ca, aq, cb, cc, t, ar, cd, as, ce, cf, cg int32
	var at, au, av, aw, ax, ay int64
	_, _ = aB, aN
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az != 0 {
		goto w
	}
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if I != 0 {
		goto y
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if J != 0 {
		goto A
	}
B:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto s
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if aL&1 != 0 {
		goto C
	}
	Fn9438(m, F)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == -1 {
		goto r
	}
	aN = Fn12021(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
r:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO != 0 {
		goto D
	}
E:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G == 0 {
		goto t
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if aY&1 != 0 {
		goto F
	}
	Fn9438(m, G)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if a0&1 != 0 {
		goto G
	}
	Fn9438(m, H)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
u:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a3 != 0 {
		goto H
	}
	h = c
I:
	be = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if be != 0 {
		goto J
	}
	u = h
K:
	bp = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if bp != 0 {
		goto L
	}
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bz&1 != 0 {
		goto N
	}
	Fn9438(m, af)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bC != 0 {
		goto O
	}
	v = d
P:
	bN = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if bN != 0 {
		goto Q
	}
R:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bX&1 != 0 {
		goto S
	}
	Fn9438(m, al)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		goto T
	}
U:
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	an = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b1 != 0 {
		goto V
	}
W:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if cb&1 != 0 {
		goto X
	}
	Fn9438(m, aq)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ar&64 != 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	as = cd - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto b
	}
	if ar&128 != 0 {
		goto Y
	}
	Fn9438(m, t)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
b:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if cf&1 != 0 {
		goto Z
	}
	Fn9438(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	return 0
w:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aB = Fn13497(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
		goto x
	}
a:
	return 0
y:
	Fn13466(m, I)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto z
A:
	K = *(*int32)(unsafe.Add(a, _consts[29]))
	if K < 0 {
		goto aa
	}
	N = K
ab:
	aF = Fn15808(m, J+152, N)
	a = m.M
	if aF == l0 {
		goto ac
	}
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn13463(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto B
aa:
	w = 0
	L = Fn15806(m, 1, w, w, w, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = L
	N = L
	goto ab
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	if O < 0 {
		goto ae
	}
	Q = O
af:
	Fn13527(m, aG, Q, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto ad
ae:
	x = 0
	P = Fn15806(m, 1, x, x, x, x)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = P
	Q = P
	goto af
C:
	Fn27978(m, F)
	a = m.M
	goto s
D:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP != 0 {
		goto ag
	}
ah:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if aW&1 != 0 {
		goto ai
	}
	Fn9438(m, X)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto E
ag:
	S = 0
	y = S
	T = S
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = *(*int32)(unsafe.Add(a, uint32(aQ+y+4)))
	if U == 0 {
		goto v
	}
	Fn13463(m, U)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	V = *(*int32)(unsafe.Add(a, uint32(aS+y)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if aT&1 != 0 {
		goto al
	}
	Fn9438(m, V)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
v:
	W = T + 1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(W) < uint32(aV) {
		y = y + 8
		T = W
		goto ak
	}
	goto ah
al:
	Fn27978(m, V)
	a = m.M
	goto v
ai:
	Fn27978(m, X)
	a = m.M
	goto aj
F:
	Fn27978(m, G)
	a = m.M
	goto t
G:
	Fn27978(m, H)
	a = m.M
	goto u
H:
	z = c + 4
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z == 0 {
		goto am
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a6&-1008 != 0 {
		goto f
	}
	Fn11207(m, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	Fn9622(m, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa == 0 {
		goto an
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bb&-1008 != 0 {
		goto g
	}
	Fn11207(m, g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	at = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(z))) = at
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = bd
	goto I
am:
	Fn11591(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
an:
	Fn11591(m, g)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto g
J:
	A = h + 24
	i = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if i == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = bf - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab == 0 {
		goto ao
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bh&-1008 != 0 {
		goto h
	}
	Fn11207(m, i)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	Fn9622(m, A)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if j == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = bk - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac == 0 {
		goto ap
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm&-1008 != 0 {
		goto i
	}
	Fn11207(m, j)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	au = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(A))) = au
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u = bo
	goto K
ao:
	Fn11591(m, i)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto h
ap:
	Fn11591(m, j)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto i
L:
	B = u + 44
	k = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if k == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = bq - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bs&-1008 != 0 {
		goto j
	}
	Fn11207(m, k)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
j:
	Fn9622(m, B)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if l == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = bv - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae == 0 {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bx&-1008 != 0 {
		goto k
	}
	Fn11207(m, l)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(B))) = av
	goto M
aq:
	Fn11591(m, k)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto j
ar:
	Fn11591(m, l)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto k
N:
	Fn27978(m, af)
	a = m.M
	goto c
O:
	C = d + 4
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = bD - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah == 0 {
		goto as
	}
	bF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bF&-1008 != 0 {
		goto l
	}
	Fn11207(m, n)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
l:
	Fn9622(m, C)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = bI - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai == 0 {
		goto at
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bK&-1008 != 0 {
		goto m
	}
	Fn11207(m, o)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(C))) = aw
	bM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	v = bM
	goto P
as:
	Fn11591(m, n)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto l
at:
	Fn11591(m, o)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto m
Q:
	D = v + 24
	p = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if p == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = bO - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj == 0 {
		goto au
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bQ&-1008 != 0 {
		goto n
	}
	Fn11207(m, p)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
n:
	Fn9622(m, D)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if q == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = bT - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak == 0 {
		goto av
	}
	bV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bV&-1008 != 0 {
		goto o
	}
	Fn11207(m, q)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(D))) = ax
	goto R
au:
	Fn11591(m, p)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto n
av:
	Fn11591(m, q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto o
S:
	Fn27978(m, al)
	a = m.M
	goto d
T:
	Fn9438(m, am)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto U
V:
	E = e + 4
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if r == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao == 0 {
		goto aw
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if b4&-1008 != 0 {
		goto p
	}
	Fn11207(m, r)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
p:
	Fn9622(m, E)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap == 0 {
		goto ax
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if b9&-1008 != 0 {
		goto q
	}
	Fn11207(m, s)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(E))) = ay
	goto W
aw:
	Fn11591(m, r)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto p
ax:
	Fn11591(m, s)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto q
X:
	Fn27978(m, aq)
	a = m.M
	goto e
Y:
	Fn27978(m, t)
	a = m.M
	goto b
Z:
	Fn27978(m, b)
	a = m.M
	return 0
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, as, b, g, L, N, h, c, x, O, at, B, au, P, Q, C int32
	var k, D, n, R, E, S, T, y, z, U, V, av, aw, ax, ay, j int32
	var W, o, p, az, X, aA, Y, q, r, aB, Z, aC, aa, ab, s, t int32
	var aD, ac, aE, ad, u, v, aF, ae, aG, af, aH, aI, aJ, ag, ah, d int32
	var F, f, e, ai, aK, A, aL, aM, G, aN, aO, aj, H, aP, aQ, ak int32
	var aR, i, aS, aT, al, aU, am, aV, I, aW, an, aX, aY, aZ, a0, a1 int32
	var a2, a3, ao, ap, J, aq, ar, a4, K, a5, a6, a7, a8, a9, w int32
	var ba, bb, bc int64
	_ = aI
	l = 0
	as = m.G0
	b = as - 304
	m.G0 = b
	g = l
	L = -1
	N = l
	h = l
	c = l
	x = l
g:
	if L != 1 {
		goto h
	}
	d = g
	F = N
	f = h
	e = x
i:
	if F == 0 {
		goto j
	}
	i = c
k:
	*(*int32)(unsafe.Add(a, _consts[30])) = f
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aS - 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	switch aT {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	am = 0
	Fn692(m, l0, am, 8459641, am)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	an = 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11796(m, b+272)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11796(m, b+208)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11796(m, b+224)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11796(m, b+240)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11796(m, b+256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if F == 0 {
		w = an
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11853(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 304
	return w
a:
	a3 = int32(m.ExcTag)
	bc = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a3 == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return 0
h:
	O = *(*int32)(unsafe.Add(a, _consts[31]))
	if O == 0 {
		goto c
	}
	if l1 != 24 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if at == 0 {
		goto c
	}
	B = 1
	if l2 == 0 {
		w = B
		goto b
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(l2+8))))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ba|(bb^4213524749284109626) == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if au == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = x
	P = 9157775
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Q == 0 {
		goto q
	}
	C = l2 + 1
	k = P
	D = 4
	n = Q
r:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n != R {
		y = k
		z = n
		goto d
	}
	if R == 0 {
		y = k
		z = n
		goto d
	}
	if D == 0 {
		y = k
		z = n
		goto d
	}
	E = 1
	S = k + E
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if T != 0 {
		C = C + E
		k = S
		D = D - E
		n = T
		goto r
	}
	y = S
	z = 0
d:
	U = y
	V = z
s:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V-av == 0 {
		w = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = x
	aw = Fn8907(m, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		w = B
		goto b
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == 0 {
		goto t
	}
	j = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	W = 1
	if l2 != 0 {
		goto u
	}
	Y = W
v:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = Y
	if l3 != 0 {
		goto w
	}
	aa = W
x:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = 1
	if l4 != 0 {
		goto y
	}
	ad = ab
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ad
	if l5 != 0 {
		goto A
	}
	af = ab
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = af
	aI = 25636280
	aJ = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = b + 16
	ag = b + 16
	ah = b + 12
	if ah == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	d = l0 + 36
	F = 0
	f = aJ
	e = j
	goto i
q:
	U = P
	V = 0
	goto s
t:
	w = 0
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	o = Fn27955(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	p = Fn9485(m, o&-8+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	X = p + 16
	if o != 0 {
		goto D
	}
E:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(o+X))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p
	Y = 262
	goto v
D:
	base.MemoryCopy(m, X, l2, o)
	goto E
w:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	q = Fn27955(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	r = Fn9485(m, q&-8+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	Z = r + 16
	if q != 0 {
		goto F
	}
G:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(q+Z))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r
	aa = 262
	goto x
F:
	base.MemoryCopy(m, Z, l3, q)
	goto G
y:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	s = Fn27955(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	t = Fn9485(m, s&-8+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	ac = t + 16
	if s != 0 {
		goto H
	}
I:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(s+ac))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = t
	ad = 262
	goto z
H:
	base.MemoryCopy(m, ac, l4, s)
	goto I
A:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	u = Fn27955(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	v = Fn9485(m, u&-8+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	ae = v + 16
	if u != 0 {
		goto J
	}
K:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(u+ae))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = v
	af = 262
	goto B
J:
	base.MemoryCopy(m, ae, l5, u)
	goto K
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+6)))
	if aK&4 != 0 {
		goto L
	}
	aj = ai
	H = c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = 0
	Fn10032(m, aj, aP, aQ, b+272, 5, b+192, ak, ak)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	i = H
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	A = Fn9469(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, A, aM, int32(156))
	G = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aN&64 == 0 {
		goto N
	}
O:
	aj = A
	H = A
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
	goto O
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if uint32(I) < 3 {
		an = I
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn692(m, l0, 0, 8960789, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	al = 0
	Fn692(m, l0, al, 8724589, al)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto e
o:
	ao = int32(bc)
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	J = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = b + 12
	ar = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ar == 0 {
		goto f
	}
	if aq == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a4 == aq {
		goto P
	}
	K = 0
Q:
	if K != 0 {
		goto R
	}
	Fn12098(m, J, ap)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	K = ar
	goto Q
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	g = a6
	L = K
	N = ap
	h = a7
	c = a8
	x = a5
	goto g
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fh, A, fi, aa, fj, ab, b2, fk, fl, fm, b3, fn, ac, ad, b4, b5 int32
	var b6, B, b7, ae, b8, b9, fo, fp, fq, ca, fr, af, ag, cb, cc, cd int32
	var C, fs, ah, ft, ce, f, ai, cf, aj, ak, i, al, q, cg, fu, am int32
	var s, D, ch, E, an, ao, ci, cj, fv, ck, cl, cm, cn, co, cp, cq int32
	var cr, ap, aq, ar, cs, ct, as, F, cu, cv, at, au, av, cw, aw, ax int32
	var ay, cx, cy, cz, cA, cB, az, fw, cC, aA, aB, cD, cE, fx, cF, fy int32
	var aC, cG, cH, cI, fz, G, cJ, aD, aE, r, fA, cK, H, t, I, aF int32
	var cL, J, aG, aH, cM, cN, fB, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var e, aI, o, aJ, aK, aL, g, aM, cX, u, cY, cZ, aN, c0, c1, c2 int32
	var K, aO, aP, aQ, aR, fC, aS, aT, c3, c4, c5, aU, fD, c6, c7, aV int32
	var c8, aW, c9, v, L, da, fE, fF, fG, db, dc, fH, fI, fJ, dd, aX int32
	var de, df, dg, fK, fL, fM, dh, di, fN, aY, aZ, dj, dk, dl, a0, fO int32
	var dm, dn, a1, do, a2, fP, dp, dq, k, N, a3, dr, ds, O, dt, P int32
	var Q, fQ, a4, fR, du, fS, dv, fT, a5, dw, dx, dy, a6, a7, dz, fU int32
	var dA, dB, dC, d, a8, a9, ba, h, bb, l, bc, c, bd, w, be, dD int32
	var bf, dE, x, dF, dG, bg, dH, dI, dJ, R, bh, bi, bj, bk, fV, bl int32
	var bm, dK, dL, dM, bn, fW, dN, dO, bo, dP, bp, dQ, y, S, dR, fX int32
	var fY, fZ, dS, dT, f0, f1, f2, dU, bq, dV, dW, dX, f3, f4, f5, dY int32
	var dZ, f6, br, bs, d0, d1, d2, bt, f7, d3, d4, d5, d6, d7, bu, d8 int32
	var bv, bw, d9, ea, n, f8, T, eb, f9, ga, bx, ec, ed, ee, U, by int32
	var bz, bA, bB, gb, bC, bD, ef, eg, eh, bE, gc, ei, ej, bF, ek, bG int32
	var el, z, V, em, gd, ge, gf, en, eo, gg, gh, gi, ep, bH, eq, er int32
	var es, gj, gk, gl, et, eu, gm, bI, bJ, ev, ew, ex, bK, gn, ey, ez int32
	var bL, eA, eB, gp, bM, bN, eC, eD, bO, bP, p, gq, eE, eF, gr, bQ int32
	var eG, W, eH, eI, eJ, eK, bR, bS, bT, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, bU, gs, bV, bW, eW, eX, gt, eY, gu, b, eZ, gv int32
	var e0, X, e1, bX, gw, e2, gx, gy, gz, e3, gA, bY, bZ, e4, e5, e6 int32
	var Y, e7, gB, gC, gD, gE, e8, e9, gF, fa, fb, fc, gG, gH, gI, fd int32
	var gJ, b0, b1, fe, ff, fg, Z, gK, j int32
	_ = gq
	fh = m.G0
	A = fh - 16
	m.G0 = A
	if l1 == 0 {
		goto A
	}
	if 0 <= l1 {
		goto B
	}
	b9 = 1
	fo = *(*int32)(unsafe.Add(a, _consts[32]))
	if l0 == fo {
		C = b9
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ca = fp + fq
	if ca == 0 {
		C = b9
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = fr
	ag = ca - 1
C:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cc = base.B2i32(cb == 0)
	if cb != 0 {
		C = cc
		goto c
	}
	cd = 1
	if ag != 0 {
		af = af + cd
		ag = ag - cd
		goto C
	}
	C = cc
c:
	if C == 0 {
		goto D
	}
	j = 4
a:
	m.G0 = A + 16
	return j
A:
	Fn890(m, l2)
	a = m.M
	fi = m.ExcPending
	if fi == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[33]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = aa
		fj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		*(*int32)(unsafe.Add(a, uint32(aa)+12)) = fj + 1
		j = 0
		goto a
	}
b:
	return 0
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = base.I32_div_u_s(int32(-1), f)
	if uint32(cf) < uint32(ai) {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cf) < uint32(aj) {
		goto F
	}
	ak = ai * f
	i = aj * f
	if uint32(i^-1) < uint32(ak) {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = ai + aj
	cg = al + q - 1
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 4 < uint32(q) {
		goto l
	}
	am = ak + i
	if 8 < uint32(am) {
		goto l
	}
	if q == 0 {
		goto H
	}
	s = q
	D = cg
I:
	ch = 4
	if uint32(ch) <= uint32(s) {
		goto J
	}
	E = s
K:
	if uint32(s) <= 3 {
		goto L
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D-3)))
	co = 983055
	cp = int32(uint32(cn)>>8)&co + cn&co*10
	cq = cp&255*100 + int32(uint32(cp)>>16)
M:
	cr = s - E
	if cr != 0 {
		s = cr
		D = D - E
		goto I
	}
	ap = cq
N:
	if f&1 != 0 {
		goto O
	}
	aq = f
	ar = ap
P:
	cs = int32(uint32(aq) >> 1)
	ct = ar * ar
	if aq&2 == 0 {
		aq = cs
		ar = ct
		goto P
	}
	as = cs
	F = ct
Q:
	cu = int32(uint32(as) >> 1)
	if cu != 0 {
		goto R
	}
	cB = F
S:
	az = Fn889(m, ak, i)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto b
	}
	if am == 0 {
		b = az
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = cC + am - 1
	aB = cB
T:
	cD = 10
	cE = base.I32_div_u_s(aB, cD)
	fx = aB - cE*cD
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(fx)
	cF = aA - 1
	if uint32(cC) <= uint32(cF) {
		aA = cF
		aB = cE
		goto T
	}
	b = az
m:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if gv != 0 {
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(e0) < 2 {
		goto d
	}
	X = eZ + 1
	e1 = e0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	bX = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if gw != 0 {
		goto d
	}
	if 2 <= uint32(bX) {
		X = X + 1
		e1 = bX
		goto U
	}
d:
	e2 = 1
	gx = *(*int32)(unsafe.Add(a, _consts[32]))
	if b == gx {
		Y = e2
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e3 = gy + gz
	if e3 == 0 {
		Y = e2
		goto e
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = gA
	bZ = e3 - 1
V:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	e5 = base.B2i32(e4 == 0)
	if e4 != 0 {
		Y = e5
		goto e
	}
	e6 = 1
	if bZ != 0 {
		bY = bY + e6
		bZ = bZ - e6
		goto V
	}
	Y = e5
e:
	if Y != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.B2i32(fu == 1) & f
X:
	if l1 < 0 {
		goto Y
	}
	e9 = 0
	Fn890(m, l2)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l3) < uint32(fa) {
		goto Z
	}
	fb = fa
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fb
	fc = 1
	gG = *(*int32)(unsafe.Add(a, _consts[32]))
	if b == gG {
		Z = fc
		goto f
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = gH + gI
	if fd == 0 {
		Z = fc
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b0 = gJ
	b1 = fd - 1
ab:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	ff = base.B2i32(fe == 0)
	if fe != 0 {
		Z = ff
		goto f
	}
	fg = 1
	if b1 != 0 {
		b0 = b0 + fg
		b1 = b1 - fg
		goto ab
	}
	Z = ff
f:
	if Z == 0 {
		j = e9
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(gK)+16)) = 0
	j = e9
	goto a
D:
	ce = l3
	f = 0 - l1
	goto k
ac:
	Fn890(m, l2)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ft + 1
	j = 0
	goto a
B:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = 1
	fk = *(*int32)(unsafe.Add(a, _consts[32]))
	if l0 == fk {
		B = b2
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = fl + fm
	if b3 == 0 {
		B = b2
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = fn
	ad = b3 - 1
ad:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	b5 = base.B2i32(b4 == 0)
	if b4 != 0 {
		B = b5
		goto g
	}
	b6 = 1
	if ad != 0 {
		ac = ac + b6
		ad = ad - b6
		goto ad
	}
	B = b5
g:
	if B != 0 {
		goto ac
	}
	b7 = l1 * ab
	if uint32(ab) < uint32(l3) {
		goto ae
	}
	ae = ab
af:
	if uint32(b7) < uint32(ae) {
		goto ag
	}
	b8 = ae
ah:
	ce = b8
	f = l1
	goto k
ae:
	ae = l3
	goto af
ag:
	b8 = b7
	goto ah
E:
	j = 1
	goto a
F:
	j = 2
	goto a
G:
	j = 3
	goto a
l:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if fy == 0 {
		goto ai
	}
	G = q
aj:
	cJ = 0
	aD = int32(uint32(G+3) >> 2)
	aE = aD * f
	r = Fn9488(m, aE, 12, cJ)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto b
	}
	cK = aE << 2
	H = r + cK
	if G != 0 {
		goto ak
	}
al:
	cW = H + cK
	if f&1 != 0 {
		goto am
	}
	aI = cW
	aJ = r
	aL = f
	aM = aD
	e = aI
	o = aJ
	aK = aL
	g = aM
an:
	cX = 1
	u = g << (uint(cX) % 32)
	cY = 0
	if g != cX {
		goto n
	}
	if g != 1 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = cZ * cZ
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if u != 2 {
		goto h
	}
	c0 = 10000
	c1 = base.I32_div_u_s(aN, c0)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN - c1*c0
ao:
	a1 = e + g<<3 - 4
	do = u | 1
ap:
	a2 = do - 1
	fP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fP == 0 {
		a1 = a1 - 4
		do = a2
		goto ap
	}
	dp = int32(uint32(aK) >> 1)
	if aK&2 == 0 {
		aI = o
		aJ = e
		aL = dp
		aM = a2
		e = aI
		o = aJ
		aK = aL
		g = aM
		goto an
	}
	dq = o
	k = a2
	N = e
	a3 = dp
aq:
	if k == 0 {
		goto o
	}
	dr = k & 3
	ds = 0
	if 4 <= uint32(k) {
		goto ar
	}
	dw = ds
as:
	dx = 2
	dy = dw << (uint(dx) % 32)
	a6 = r + (dy + aE<<(uint(dx)%32))
	a7 = dy + N
	dz = dr
at:
	fU = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = fU
	dA = 4
	dB = dz - 1
	if dB != 0 {
		a6 = a6 + dA
		a7 = a7 + dA
		dz = dB
		goto at
	}
o:
	dC = int32(uint32(a3) >> 1)
	if dC != 0 {
		goto au
	}
	bO = k
	bP = H
av:
	p = bO << 2
	gq = base.B2i32(uint32(i) < uint32(p))
	if uint32(i) < uint32(p) {
		goto aw
	}
	eE = 1
ax:
	eF = Fn889(m, eE, i)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	eG = i + 1
	if uint32(i) < uint32(p) {
		goto ay
	}
	W = eG - p
az:
	if W != 0 {
		goto aA
	}
aB:
	eH = bQ + W
	if uint32(i) < uint32(p) {
		goto aC
	}
	eI = eG
aD:
	eJ = 1
	eK = bQ + eI - eJ
	bR = bO - eJ
	if bR != 0 {
		goto aE
	}
	bU = eK
aF:
	if uint32(eH) <= uint32(bU) {
		goto aG
	}
aH:
	Fn9438(m, r)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	b = eF
	goto m
H:
	ap = 0
	goto N
J:
	E = ch
	goto K
L:
	an = 1
	ao = D
	ci = 0
	cj = E
aI:
	fv = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	ck = an*fv + ci
	cl = 1
	cm = cj - cl
	if cm != 0 {
		an = an * 10
		ao = ao - cl
		ci = ck
		cj = cm
		goto aI
	}
	cq = ck
	goto M
O:
	as = f
	F = ap
	goto Q
R:
	at = as
	av = F
	aw = F
	ay = cu
	cv = at
	au = av
	cw = aw
	ax = ay
aJ:
	cx = au * au
	if cv&2 != 0 {
		goto aK
	}
	cy = 1
aL:
	cz = cy * cw
	cA = int32(uint32(ax) >> 1)
	if cA != 0 {
		at = ax
		av = cx
		aw = cz
		ay = cA
		cv = at
		au = av
		cw = aw
		ax = ay
		goto aJ
	}
	cB = cz
	goto S
aK:
	cy = cx
	goto aL
ai:
	aC = al + 1
	cG = q
aM:
	cH = 1
	cI = cG - cH
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if fz == 0 {
		aC = aC + cH
		cG = cI
		goto aM
	}
	G = cI
	goto aj
ak:
	t = G
	I = cg
	aF = cJ
aN:
	cL = 4
	if uint32(cL) <= uint32(t) {
		goto aO
	}
	J = t
aP:
	if uint32(t) <= 3 {
		goto aQ
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I-3)))
	cS = 983055
	cT = int32(uint32(cR)>>8)&cS + cR&cS*10
	cU = cT&255*100 + int32(uint32(cT)>>16)
aR:
	*(*int32)(unsafe.Add(a, uint32(r+aF<<2))) = cU
	cV = t - J
	if cV != 0 {
		t = cV
		I = I - J
		aF = aF + 1
		goto aN
	}
	goto al
aO:
	J = cL
	goto aP
aQ:
	aG = 1
	aH = I
	cM = 0
	cN = J
aS:
	fB = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	cO = aG*fB + cM
	cP = 1
	cQ = cN - cP
	if cQ != 0 {
		aG = aG * 10
		aH = aH - cP
		cM = cO
		cN = cQ
		goto aS
	}
	cU = cO
	goto aR
am:
	dq = cW
	k = aD
	N = r
	a3 = f
	goto aq
h:
	goto ao
n:
	if u == 0 {
		goto p
	}
	c2 = u << 2
	if c2 == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), c2)
p:
	K = u - 1
	if g != 0 {
		goto aT
	}
aU:
	if K == 0 {
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = e
	aZ = fN
	dj = K
aV:
	dk = 10000
	dl = base.I32_div_u_s(aZ, dk)
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ - dl*dk
	a0 = aY + 4
	fO = *(*int32)(unsafe.Add(a, uint32(a0)))
	dm = fO + dl
	*(*int32)(unsafe.Add(a, uint32(a0))) = dm
	dn = dj - 1
	if dn != 0 {
		aY = a0
		aZ = dm
		dj = dn
		goto aV
	}
	goto h
aT:
	aO = cY
	aP = cY
	aQ = e
aW:
	if uint32(aO) < 42 {
		aV = aO
		goto q
	}
	aR = 0
	if K == aR {
		aV = aR
		goto q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = e
	aT = fC
	c3 = K
aX:
	c4 = 10000
	c5 = base.I32_div_u_s(aT, c4)
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT - c5*c4
	aU = aS + 4
	fD = *(*int32)(unsafe.Add(a, uint32(aU)))
	c6 = fD + c5
	*(*int32)(unsafe.Add(a, uint32(aU))) = c6
	c7 = c3 - 1
	if c7 != 0 {
		aS = aU
		aT = c6
		c3 = c7
		goto aX
	}
	aV = aR
q:
	if g == 0 {
		goto r
	}
	c8 = aP << 2
	aW = o + c8
	c9 = 0
	if g != 1 {
		goto aY
	}
	de = c9
aZ:
	df = de << 2
	dg = df + (e + c8)
	fK = *(*int32)(unsafe.Add(a, uint32(dg)))
	fL = *(*int32)(unsafe.Add(a, uint32(o+df)))
	fM = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = fK + fL*fM
r:
	dh = 1
	di = aP + dh
	if di != g {
		aO = aV + dh
		aP = di
		aQ = aQ + 4
		goto aW
	}
	goto aU
aY:
	v = aQ
	L = o
	da = c9
a0:
	fE = *(*int32)(unsafe.Add(a, uint32(v)))
	fF = *(*int32)(unsafe.Add(a, uint32(L)))
	fG = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(v))) = fE + fF*fG
	db = 4
	dc = v + db
	fH = *(*int32)(unsafe.Add(a, uint32(dc)))
	fI = *(*int32)(unsafe.Add(a, uint32(L+db)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = fH + fI*fJ
	dd = 8
	aX = da + 2
	if g&-2 != aX {
		v = v + dd
		L = L + dd
		da = aX
		goto a0
	}
	if g&1 == 0 {
		goto r
	}
	de = aX
	goto aZ
ar:
	O = 0
	dt = ds
a1:
	P = O + H
	Q = O + N
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = fQ
	a4 = 4
	fR = *(*int32)(unsafe.Add(a, uint32(Q+a4)))
	*(*int32)(unsafe.Add(a, uint32(P+a4))) = fR
	du = 8
	fS = *(*int32)(unsafe.Add(a, uint32(Q+du)))
	*(*int32)(unsafe.Add(a, uint32(P+du))) = fS
	dv = 12
	fT = *(*int32)(unsafe.Add(a, uint32(Q+dv)))
	*(*int32)(unsafe.Add(a, uint32(P+dv))) = fT
	a5 = dt + a4
	if k&-4 != a5 {
		O = O + 16
		dt = a5
		goto a1
	}
	if dr == 0 {
		goto o
	}
	dw = a5
	goto as
au:
	a8 = dq
	ba = dC
	bb = k
	bc = k
	bd = N
	be = H
	bf = a3
	d = a8
	a9 = ba
	h = bb
	l = bc
	c = bd
	w = be
	dD = bf
a2:
	dE = 1
	x = h << (uint(dE) % 32)
	dF = 0
	if h != dE {
		goto s
	}
	if h != 1 {
		goto s
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = dG * dG
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if x != 2 {
		goto i
	}
	dH = 10000
	dI = base.I32_div_u_s(bg, dH)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(d))) = bg - dI*dH
a3:
	d5 = h << 3
	d6 = 4
	d7 = x | 1
	bu = d5 + d - d6
	d8 = d7
	bv = d7 + l
	bw = c + (d5 + l<<2) - d6
a4:
	d9 = 4
	ea = 1
	n = d8 - ea
	f8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if f8 == 0 {
		bu = bu - d9
		d8 = n
		bv = bv - ea
		bw = bw - d9
		goto a4
	}
	if dD&2 == 0 {
		goto a5
	}
	T = n + l
	eb = 0
	if l != 1 {
		goto t
	}
	if n != 1 {
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ga = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = f9 * ga
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if T != 2 {
		goto j
	}
	ec = 10000
	ed = base.I32_div_u_s(bx, ec)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(c))) = bx - ed*ec
a6:
	bL = bw
	eA = bv
a7:
	eB = eA - 1
	gp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if gp == 0 {
		bL = bL - 4
		eA = eB
		goto a7
	}
	bM = eB
	bN = c
	eC = w
a8:
	eD = int32(uint32(a9) >> 1)
	if eD != 0 {
		a8 = eC
		ba = eD
		bb = n
		bc = bM
		bd = d
		be = bN
		bf = a9
		d = a8
		a9 = ba
		h = bb
		l = bc
		c = bd
		w = be
		dD = bf
		goto a2
	}
	bO = bM
	bP = bN
	goto av
i:
	goto a3
s:
	if x == 0 {
		goto u
	}
	dJ = x << 2
	if dJ == 0 {
		goto u
	}
	base.MemoryFill(m, d, int32(0), dJ)
u:
	R = x - 1
	if h != 0 {
		goto a9
	}
ba:
	if R == 0 {
		goto i
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	br = d
	bs = f6
	d0 = R
bb:
	d1 = 10000
	d2 = base.I32_div_u_s(bs, d1)
	*(*int32)(unsafe.Add(a, uint32(br))) = bs - d2*d1
	bt = br + 4
	f7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	d3 = f7 + d2
	*(*int32)(unsafe.Add(a, uint32(bt))) = d3
	d4 = d0 - 1
	if d4 != 0 {
		br = bt
		bs = d3
		d0 = d4
		goto bb
	}
	goto i
a9:
	bh = dF
	bi = dF
	bj = d
bc:
	if uint32(bh) < 42 {
		bo = bh
		goto v
	}
	bk = 0
	if R == bk {
		bo = bk
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = d
	bm = fV
	dK = R
bd:
	dL = 10000
	dM = base.I32_div_u_s(bm, dL)
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm - dM*dL
	bn = bl + 4
	fW = *(*int32)(unsafe.Add(a, uint32(bn)))
	dN = fW + dM
	*(*int32)(unsafe.Add(a, uint32(bn))) = dN
	dO = dK - 1
	if dO != 0 {
		bl = bn
		bm = dN
		dK = dO
		goto bd
	}
	bo = bk
v:
	if h == 0 {
		goto w
	}
	dP = bi << 2
	bp = c + dP
	dQ = 0
	if h != 1 {
		goto be
	}
	dV = dQ
bf:
	dW = dV << 2
	dX = dW + (d + dP)
	f3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	f4 = *(*int32)(unsafe.Add(a, uint32(c+dW)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = f3 + f4*f5
w:
	dY = 1
	dZ = bi + dY
	if dZ != h {
		bh = bo + dY
		bi = dZ
		bj = bj + 4
		goto bc
	}
	goto ba
be:
	y = bj
	S = c
	dR = dQ
bg:
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	fY = *(*int32)(unsafe.Add(a, uint32(S)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(y))) = fX + fY*fZ
	dS = 4
	dT = y + dS
	f0 = *(*int32)(unsafe.Add(a, uint32(dT)))
	f1 = *(*int32)(unsafe.Add(a, uint32(S+dS)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = f0 + f1*f2
	dU = 8
	bq = dR + 2
	if h&-2 != bq {
		y = y + dU
		S = S + dU
		dR = bq
		goto bg
	}
	if h&1 == 0 {
		goto w
	}
	dV = bq
	goto bf
a5:
	bM = l
	bN = w
	eC = c
	goto a8
j:
	goto a6
t:
	if T == 0 {
		goto x
	}
	ee = T << 2
	if ee == 0 {
		goto x
	}
	base.MemoryFill(m, c, int32(0), ee)
x:
	U = T - 1
	if l != 0 {
		goto bh
	}
bi:
	if U == 0 {
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = c
	bJ = gm
	ev = U
bj:
	ew = 10000
	ex = base.I32_div_u_s(bJ, ew)
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ - ex*ew
	bK = bI + 4
	gn = *(*int32)(unsafe.Add(a, uint32(bK)))
	ey = gn + ex
	*(*int32)(unsafe.Add(a, uint32(bK))) = ey
	ez = ev - 1
	if ez != 0 {
		bI = bK
		bJ = ey
		ev = ez
		goto bj
	}
	goto j
bh:
	by = eb
	bz = eb
	bA = c
bk:
	if uint32(by) < 42 {
		bF = by
		goto y
	}
	bB = 0
	if U == bB {
		bF = bB
		goto y
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = c
	bD = gb
	ef = U
bl:
	eg = 10000
	eh = base.I32_div_u_s(bD, eg)
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD - eh*eg
	bE = bC + 4
	gc = *(*int32)(unsafe.Add(a, uint32(bE)))
	ei = gc + eh
	*(*int32)(unsafe.Add(a, uint32(bE))) = ei
	ej = ef - 1
	if ej != 0 {
		bC = bE
		bD = ei
		ef = ej
		goto bl
	}
	bF = bB
y:
	if n == 0 {
		goto z
	}
	ek = bz << 2
	bG = w + ek
	el = 0
	if n != 1 {
		goto bm
	}
	eq = el
bn:
	er = eq << 2
	es = er + (c + ek)
	gj = *(*int32)(unsafe.Add(a, uint32(es)))
	gk = *(*int32)(unsafe.Add(a, uint32(d+er)))
	gl = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(es))) = gj + gk*gl
z:
	et = 1
	eu = bz + et
	if eu != l {
		by = bF + et
		bz = eu
		bA = bA + 4
		goto bk
	}
	goto bi
bm:
	z = bA
	V = d
	em = el
bo:
	gd = *(*int32)(unsafe.Add(a, uint32(z)))
	ge = *(*int32)(unsafe.Add(a, uint32(V)))
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = gd + ge*gf
	en = 4
	eo = z + en
	gg = *(*int32)(unsafe.Add(a, uint32(eo)))
	gh = *(*int32)(unsafe.Add(a, uint32(V+en)))
	gi = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = gg + gh*gi
	ep = 8
	bH = em + 2
	if n&-2 != bH {
		z = z + ep
		V = V + ep
		em = bH
		goto bo
	}
	if n&1 == 0 {
		goto z
	}
	eq = bH
	goto bn
aw:
	eE = p - i
	goto ax
ay:
	W = 0
	goto az
aA:
	base.MemoryFill(m, bQ, int32(0), W)
	goto aB
aC:
	eI = p
	goto aD
aE:
	bS = eK
	bT = bP
	eL = bR
bp:
	eM = *(*int32)(unsafe.Add(a, uint32(bT)))
	eN = 100
	eO = base.I32_div_u_s(eM, eN)
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eM-eO*eN)+uint32(_consts[34]))))
	eQ = 4
	eR = 3855
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[34]))))
	*(*int32)(unsafe.Add(a, uint32(bS-3))) = (eP<<(uint(eQ)%32)|eP)&eR<<16 | (eS<<(uint(eQ)%32)|eS)&eR
	eT = 4
	eU = bS - eT
	eV = eL - 1
	if eV != 0 {
		bS = eU
		bT = bT + eT
		eL = eV
		goto bp
	}
	bU = eU
	goto aF
aG:
	gs = *(*int32)(unsafe.Add(a, uint32(bP+bR<<2)))
	bV = bU
	bW = gs
bq:
	eW = 10
	eX = base.I32_div_u_s(bW, eW)
	gt = bW - eX*eW
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(gt)
	eY = bV - 1
	if uint32(eH) <= uint32(eY) {
		bV = eY
		bW = eX
		goto bq
	}
	goto aH
W:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e7
	goto X
Y:
	gB = *(*int32)(unsafe.Add(a, _consts[33]))
	gC = Fn881(m, gB, b, l2, ce)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	Fn890(m, A+12)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto b
	}
	if gC != 0 {
		goto br
	}
	e8 = 4
bs:
	j = e8
	goto a
br:
	e8 = 0
	goto bs
Z:
	fb = l3
	goto aa
}
func Fn1027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, B, aX, ag, aY, C, aZ, D, d, a0, K, E, a1, ah, a2, L int32
	var N, ai, aj, ak, F, al, G, am, a3, c, a4, O, P, Q, an, ao int32
	var a5, a6, a7, ap, a8, R, aq, ar, as, at, a9, S, au, ba, bb, T int32
	var bc, bd, be, av, b, bf, H, bg, bh, bi, aw, bj, bk, bl, t, bm int32
	var bn, bo, bp, U, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ax, V int32
	var I, bA, bB, bC, W, X, bD, bE, bF, bG, Y, ay, Z, aa, bH, bI int32
	var bJ, bK, ab, ac, ad, bL, bM, bN, bO, ae, az, bP, bQ, u, bR, e int32
	var bS, aA, bT, bU, bV, bW, f, bX, aB, bY, bZ, b0, v, b1, g, b2 int32
	var aC, b3, b4, b5, b6, h, b7, aD, b8, b9, ca, w, cb, i, cc, aE int32
	var cd, ce, cf, cg, j, ch, aF, ci, cj, ck, x, cl, k, cm, aG, cn int32
	var co, cp, cq, l, cr, aH, cs, ct, cu, y, cv, n, cw, aI, cx, cy int32
	var cz, cA, o, cB, aJ, cC, cD, cE, z, cF, p, cG, aK, cH, cI, cJ int32
	var cK, q, cL, aL, cM, cN, cO, A, cP, r, cQ, aM, cR, cS, cT, cU int32
	var s, cV, aN, cW, cX, cY, cZ int32
	var af, aO, J, aP, aQ, aR, aS, aT, aU, aV int64
	aW = m.G0
	B = aW - 16
	m.G0 = B
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aX != 1 {
		goto w
	}
	D = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a0 == 8 {
		goto x
	}
	T = d
y:
	if T == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Fn9525(m, 3, 1, bd+16, 0, D)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	m.G0 = B + 16
	return
w:
	ag = 1
	Fn9524(m, ag, ag)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	C = 0
	Fn9525(m, 1, C, C, C, C)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		goto b
	}
a:
	return
A:
	av = c - 504
	b = *(*int32)(unsafe.Add(a, uint32(av)))
	bf = m.G0
	H = bf - 16
	m.G0 = H
	bg = Fn21332(m, H+8, b, 9, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	if bg == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = -1
	Fn21783(m, b+120, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aw = b + 96
	Fn21486(m, aw)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn21486(m, aw)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn21929(m, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	t = 0
	base.MemoryFill(m, b+280, t, int32(760))
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bm
	bn = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bn
	bo = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bo
	Fn21912(m, b+780)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 14623
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 14757
	af = -1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1024)) = uint8(t)
	bp = 30
	*(*uint16)(unsafe.Add(a, uint32(b)+1004)) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1018)) = uint8(U)
	aO = 60000
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 86400
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = U
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	*(*int32)(unsafe.Add(a, uint32(b)+1029)) = bq&-245769 | 180224
	Fn22079(m, b+520)
	a = m.M
	Fn22079(m, b+616)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = 83886080
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 15
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+876)) = 420
	br = *(*int32)(unsafe.Add(a, uint32(b)+1033))
	*(*int32)(unsafe.Add(a, uint32(b)+1033)) = br | 196608
	Fn21859(m, b, 32)
	a = m.M
	Fn21859(m, b, 250)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 0
	bs = 1000
	*(*uint16)(unsafe.Add(a, uint32(b)+1006)) = uint16(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+988)) = 257698037820
	bt = 16
	*(*uint8)(unsafe.Add(a, uint32(b)+1027)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 281474976727040
	*(*int64)(unsafe.Add(a, uint32(b)+996)) = 21474836489
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 200
	*(*uint8)(unsafe.Add(a, uint32(b)+1025)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 86400000
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 118000
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1033))
	*(*int32)(unsafe.Add(a, uint32(b)+1033)) = bu&-3670241 | 128
	bv = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	*(*int32)(unsafe.Add(a, uint32(b)+1029)) = bv&2147221359 | -2147483632
	base.MemoryFill(m, b+1056, int32(0), int32(472))
	Fn21479(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = J
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1524)))
	by = bx | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1524)) = uint8(by)
	Fn21562(m, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
s:
	ax = H + 8
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+4)))
	if V == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if I == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if bA != -1059136595 {
		goto c
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(I)+24)))
	if uint32(bB) < uint32(V) {
		goto c
	}
	bC = V - 1
	*(*uint16)(unsafe.Add(a, uint32(I)+24)) = uint16(bC)
c:
	m.G0 = H + 16
	W = c - 496
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+48)))
	if bD != 0 {
		goto B
	}
	Y = X
C:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = ay
	Z = c - 492
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+48)))
	if bH != 0 {
		goto D
	}
	ab = aa
E:
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = 7
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = 0
	ac = c - 488
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+40)))
	if bL != 0 {
		goto F
	}
	ae = ad
G:
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(ae)+20)) = 0
	az = c - 472
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bP != 0 {
		goto H
	}
I:
	u = c - 464
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if bR != 0 {
		goto J
	}
K:
	v = c - 444
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b1 != 0 {
		goto L
	}
M:
	w = c - 424
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if cb != 0 {
		goto N
	}
O:
	x = c - 404
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if cl != 0 {
		goto P
	}
Q:
	y = c - 384
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if cv != 0 {
		goto R
	}
S:
	z = c - 364
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if cF != 0 {
		goto T
	}
U:
	A = c - 344
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if cP != 0 {
		goto V
	}
W:
	Fn1001(m, av)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
x:
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if d == 0 {
		c = K
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if E == d {
		c = K
		goto t
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a1&1 != 0 {
		goto X
	}
	ak = E
Y:
	F = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(F == d)
	if F == d {
		G = al
		goto e
	}
	if F != 0 {
		ak = F
		goto Y
	}
	G = al
e:
	am = G
Z:
	if am == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	c = a3
t:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c-48))))
	if a4 != 1 {
		goto A
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[39]))
	if P == O {
		S = O
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if an == 1 {
		at = Q
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+24)))
	if a5&252 == 204 {
		goto ab
	}
	R = Q
	aq = an
ac:
	switch aq - 1 {
	case 0:
		at = R
		goto v
	case 1:
		goto ad
	default:
		S = O
	}
u:
	au = S
ae:
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	Fn11869(m, 0, 8725111, B)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[35]))
	T = bb
	goto y
X:
	ah = *(*int32)(unsafe.Add(a, uint32(E)+272))
	if ah == 0 {
		goto af
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+288))
	L = a2
	N = ah - 1
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	aj = base.B2i32(ai == d)
	if ai == d {
		G = aj
		goto e
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto ag
	}
	G = aj
	goto e
af:
	am = 0
	goto Z
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	S = a9 + 16
	goto u
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if ar != 0 {
		goto ah
	}
	as = 8675452
ai:
	au = as
	goto ae
ab:
	a6 = *(*int32)(unsafe.Add(a, _consts[40]))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(a6+a7<<2)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	R = ap
	aq = a8
	goto ac
ah:
	as = ar + 16
	goto ai
z:
	Fn9525(m, 9, 1, 0, 18, D)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
B:
	Fn11796(m, X+40)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(bF)+48)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = bG
	goto C
D:
	Fn11796(m, aa+40)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+48)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = bK
	goto E
F:
	Fn11796(m, ad+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(bN)+40)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = bO
	goto G
H:
	Fn11796(m, c-480)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	goto I
J:
	e = *(*int32)(unsafe.Add(a, uint32(c-452)))
	if e == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = bS - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA == 0 {
		goto aj
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bU&-1008 != 0 {
		goto f
	}
	Fn11207(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
f:
	Fn9622(m, u)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c-448)))
	if f == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = bX - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB == 0 {
		goto ak
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bZ&-1008 != 0 {
		goto g
	}
	Fn11207(m, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(u))) = aP
	goto K
aj:
	Fn11591(m, e)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto f
ak:
	Fn11591(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto g
L:
	g = *(*int32)(unsafe.Add(a, uint32(c-432)))
	if g == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC == 0 {
		goto al
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b4&-1008 != 0 {
		goto h
	}
	Fn11207(m, g)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
h:
	Fn9622(m, v)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c-428)))
	if h == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD == 0 {
		goto am
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b9&-1008 != 0 {
		goto i
	}
	Fn11207(m, h)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(v))) = aQ
	goto M
al:
	Fn11591(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto h
am:
	Fn11591(m, h)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto i
N:
	i = *(*int32)(unsafe.Add(a, uint32(c-412)))
	if i == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = cc - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE == 0 {
		goto an
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ce&-1008 != 0 {
		goto j
	}
	Fn11207(m, i)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
j:
	Fn9622(m, w)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-408)))
	if j == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = ch - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF == 0 {
		goto ao
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cj&-1008 != 0 {
		goto k
	}
	Fn11207(m, j)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(w))) = aR
	goto O
an:
	Fn11591(m, i)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto j
ao:
	Fn11591(m, j)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto k
P:
	k = *(*int32)(unsafe.Add(a, uint32(c-392)))
	if k == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = cm - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG == 0 {
		goto ap
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if co&-1008 != 0 {
		goto l
	}
	Fn11207(m, k)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
l:
	Fn9622(m, x)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c-388)))
	if l == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = cr - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH == 0 {
		goto aq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ct&-1008 != 0 {
		goto m
	}
	Fn11207(m, l)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(x))) = aS
	goto Q
ap:
	Fn11591(m, k)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto l
aq:
	Fn11591(m, l)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto m
R:
	n = *(*int32)(unsafe.Add(a, uint32(c-372)))
	if n == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = cw - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI == 0 {
		goto ar
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cy&-1008 != 0 {
		goto n
	}
	Fn11207(m, n)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
n:
	Fn9622(m, y)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c-368)))
	if o == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = cB - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ == 0 {
		goto as
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cD&-1008 != 0 {
		goto o
	}
	Fn11207(m, o)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(y))) = aT
	goto S
ar:
	Fn11591(m, n)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto n
as:
	Fn11591(m, o)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto o
T:
	p = *(*int32)(unsafe.Add(a, uint32(c-352)))
	if p == 0 {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = cG - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK == 0 {
		goto at
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cI&-1008 != 0 {
		goto p
	}
	Fn11207(m, p)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
p:
	Fn9622(m, z)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c-348)))
	if q == 0 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = cL - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL == 0 {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cN&-1008 != 0 {
		goto q
	}
	Fn11207(m, q)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(z))) = aU
	goto U
at:
	Fn11591(m, p)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto p
au:
	Fn11591(m, q)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto q
V:
	r = *(*int32)(unsafe.Add(a, uint32(c-332)))
	if r == 0 {
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM == 0 {
		goto av
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cS&-1008 != 0 {
		goto r
	}
	Fn11207(m, r)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
r:
	Fn9622(m, A)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-328)))
	if s == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = cV - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN == 0 {
		goto aw
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cX&-1008 != 0 {
		goto d
	}
	Fn11207(m, s)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(A))) = aV
	goto W
av:
	Fn11591(m, r)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto r
aw:
	Fn11591(m, s)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, bn, b, ab, bo, bp, bq, br, ac, ad, bs, bt, bu, h, i, ae int32
	var bv, af, bw, L, ag, bx, N, by, ah, ai, B, bz, aj, O, bA, bB int32
	var ak, bC, P, al, bD, Q, bE, g, am, bF, bG, R, S, bH, an, T int32
	var ao, C, D, bI, ap, bJ, bK, aq, U, ar, V, j, as, at, bL, t int32
	var au, av, aw, bM, ax, ay, bN, bO, bP, az, e, bQ, bR, k, bS, E int32
	var aA, aB, bT, aC, aD, W, bU, aE, bV, l, aF, X, aG, bW, aH, aI int32
	var aJ, aK, bX, bY, bZ, aL, aM, u, b0, b1, b2, b3, aN, b4, b5, F int32
	var G, Y, Z, aO, b6, b7, b8, v, b9, H, ca, aa, I, aP, cb, aQ int32
	var aR, aS, n, w, aT, aU, aV, cc, aW, aX, cd, o, aY, aZ, a0, a1 int32
	var ce, a2, a3, cf, x, a4, a5, J, y, a6, a7, cg, a8, a9, ch, z int32
	var ba, ci, p, cj, bb, ck, cl, cm, cn, c, bc, bd, co, cp, cq, cr int32
	var K, cs, ct, cu, q, be, cv, bf, cw, cx, bg, cy, f, r, bh, cz int32
	var bi, cA, cB, bj, cC, s, A, cD, bk, cE, cF, bl, bm, cG, cH, cI int32
	var cJ, cK, cL, cM int32
	_, _, _ = bF, bY, cG
	d = 0
	bn = m.G0
	b = bn - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == d {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 134
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 135
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	bq = Fn9560(m, ab, 9289543, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto c
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac-16)))
	if ad == 0 {
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(ad)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if af == 0 {
		goto i
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af)+24)))
	if bw != 2 {
		goto i
	}
	L = h
z:
	ag = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ag != 0 {
		L = ag
		goto z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bx&-5 == 9 {
		goto A
	}
	Fn1200(m, 3, 9216077, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
c:
	m.G0 = b + 144
	return
w:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 134
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 135
	bo = Fn9560(m, ab, 9289544, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != -1 {
		goto x
	}
	goto c
a:
	return
y:
	bs = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	Fn11869(m, 0, 9034556, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(al)))
	bE = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(bE)+160))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if am == 0 {
		goto C
	}
	R = am
D:
	S = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	an = *(*int32)(unsafe.Add(a, uint32(S+(bH|R)<<2)))
	if an == -1 {
		goto E
	}
	T = an + S
	ao = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if ao == g {
		V = T
		goto n
	}
	C = T
	D = ao
F:
	bI = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bI != R {
		goto k
	}
	if D == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ap != bJ {
		goto k
	}
	bK = Fn27942(m, D+16, g+16, ap)
	a = m.M
	if bK == 0 {
		V = C
		goto n
	}
k:
	aq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aq == -1 {
		goto G
	}
	U = aq + S
	ar = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if ar != g {
		C = U
		D = ar
		goto F
	}
	V = U
n:
	j = V
o:
	if j == 0 {
		goto H
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if as == 10 {
		goto I
	}
	t = j
	au = as
J:
	if au&255 != 6 {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	k = Fn13186(m, i)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	E = Fn11250(m, Q, 8552595, 10)
	a = m.M
	if E == 0 {
		goto g
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if aA == 10 {
		goto L
	}
	aC = E
	aD = aA
M:
	if aD&255 != 7 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(aC)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if bU&4 != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aE == 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)+16))
	l = bV
	aF = aE * 24
N:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if X == 0 {
		goto l
	}
	if X == 10 {
		goto O
	}
	aH = l
	aI = X
P:
	if aI&255 != 6 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if aJ == 0 {
		goto l
	}
	aK = 16
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	bY = Fn13183(m, k, aJ+aK, bX+aK)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
l:
	aL = 24
	aM = aF - aL
	if aM != 0 {
		l = l + aL
		aF = aM
		goto N
	}
g:
	u = Fn13251(m, bR+16, k)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	if u != 0 {
		goto Q
	}
R:
	Fn13187(m, k)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aN = 0
	Fn11869(m, aN, 8481069, aN)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
d:
	if P == 0 {
		goto c
	}
	Fn1360(m, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn11312(m, b+80)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto c
i:
	if i != 0 {
		P = d
		goto j
	}
	ak = 0
	Fn11869(m, ak, 8464966, ak)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
A:
	N = 0
	Fn11252(m, b+80, N, N, N)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ah = 1
	if i == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ai == 0 {
		goto p
	}
	B = ai
S:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bz == 1 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if aj != 0 {
		B = aj
		goto S
	}
p:
	O = 0
U:
	if O == 0 {
		P = ah
		goto j
	}
	Fn1358(m, b+80, O)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	P = ah
	goto j
T:
	O = B
	goto U
H:
	Fn9533(m, l2+3, 8410654, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		p = d
		goto q
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+135)))
	if b6 == 1 {
		goto V
	}
	ba = 0
	Fn8924(m, ba, 8, 9222222, ba)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	p = d
q:
	if l2 != 0 {
		goto W
	}
	cm = Fn12595(m, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	c = cm
X:
	if c == 0 {
		K = -1
		goto r
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+134)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+135)))
	if Y != 0 {
		goto Y
	}
	cq = Fn12643(m, i, 8849, Z, bd, p, bc, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	K = cq
r:
	if p != 0 {
		goto Z
	}
aa:
	if G != 0 {
		goto ab
	}
ac:
	if F != 0 {
		goto ad
	}
ae:
	if c == 0 {
		goto s
	}
	if K < 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	q = 0
	if c == q {
		f = q
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if be == 0 {
		f = q
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cv != 0 {
		goto af
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cx != 0 {
		f = q
		goto e
	}
	bg = be
ag:
	cy = Fn12142(m, bg)
	a = m.M
	f = cy
e:
	if f != 0 {
		goto ah
	}
	cF = *(*int32)(unsafe.Add(a, _consts[41]))
	bl = cF
	bm = 6
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l1))) = bl
	cG = Fn12596(m, c)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
B:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch bD - 9 {
	case 0, 4:
		F = d
		G = d
		Y = d
		Z = d
		goto m
	default:
	}
	F = d
	G = d
	Y = 1
	Z = d
	goto m
C:
	bF = Fn11765(m, g)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = bG
	goto D
E:
	j = 0
	goto o
G:
	j = 0
	goto o
I:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	t = at + 8
	au = bL
	goto J
K:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if av == 10 {
		goto aj
	}
	ax = t
	ay = av
ak:
	switch ay&255 - 2 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	case 7:
		goto as
	case 8, 9, 13, 15:
		goto at
	case 10:
		goto au
	case 11:
		goto av
	case 12:
		goto aw
	case 14:
		goto ax
	case 16:
		goto ay
	case 17:
		goto az
	default:
		az = 8710061
	}
aA:
	e = az
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9532(m, l2+3, 8680852, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
ay:
	az = 8704188
	goto aA
am:
	e = 8779819
	goto b
al:
	e = 8799752
	goto b
at:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	e = 8493834
	goto b
ax:
	e = 8894789
	goto b
aw:
	e = 8890053
	goto b
aq:
	e = 8414624
	goto b
av:
	e = 8837936
	goto b
au:
	e = 8838188
	goto b
as:
	e = 8868385
	goto b
ap:
	e = 8757634
	goto b
ao:
	e = 8493975
	goto b
an:
	e = 8459706
	goto b
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	e = bP + 16
	goto b
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	ax = aw + 8
	ay = bM
	goto ak
L:
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	aC = aB + 8
	aD = bT
	goto M
O:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	aH = aG + 8
	aI = bW
	goto P
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	F = k
	G = u
	Y = d
	Z = b5
	goto m
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b1 == 1 {
		goto aB
	}
	Fn13165(m, u)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto R
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	v = Fn9488(m, b8+1, 4, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	H = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aa = *(*int32)(unsafe.Add(a, uint32(ca)))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if I == H {
		z = H
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if I != 1 {
		goto aC
	}
	J = aP
	y = H
aD:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	switch a6 {
	case 0:
		z = y
		goto h
	default:
		a8 = J
		a9 = a6
	case 10:
		goto aE
	}
aF:
	if a9&255 != 6 {
		z = y
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(v+y<<2))) = ch + 16
	z = y + 1
h:
	*(*int32)(unsafe.Add(a, uint32(v+z<<2))) = 0
	p = v
	goto q
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aQ = 1
	aR = cb << (uint(aQ) % 32) & 8
	aS = aR ^ 24
	n = aP
	w = H
	aT = I & -2
aG:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	switch aU {
	case 0:
		o = w
		goto u
	default:
		aW = aU
		aX = n
	case 10:
		goto aH
	}
aI:
	if aW&255 != 6 {
		o = w
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(v+w<<2))) = cd + 16
	o = w + 1
u:
	aY = n + (0 - aR)
	aZ = aY + 24
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+32))))
	switch a0 {
	case 0:
		x = o
		goto v
	default:
		a2 = a0
		a3 = aZ
	case 10:
		goto aJ
	}
aK:
	if a2&255 != 6 {
		x = o
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(v+o<<2))) = cf + 16
	x = o + 1
v:
	a4 = n + aS + aS
	a5 = aT - 2
	if a5 != 0 {
		n = a4
		w = x
		aT = a5
		goto aG
	}
	if I&aQ == 0 {
		z = x
		goto h
	}
	J = a4
	y = x
	goto aD
aH:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	aW = cc
	aX = aV + 8
	goto aI
aJ:
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	a2 = ce
	a3 = a1 + 8
	goto aK
aE:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	a8 = a7 + 8
	a9 = cg
	goto aF
W:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bb = 0
	ck = Fn12604(m, cj, bb, bb)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	c = ck
	goto X
Y:
	co = Fn12643(m, i, 727, h, bd, p, bc, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	K = co
	goto r
Z:
	Fn9438(m, p)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aa
ab:
	Fn13165(m, G)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto ac
ad:
	Fn13187(m, F)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ae
t:
	cI = Fn12596(m, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	if K < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = cI
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	if c == 0 {
		goto d
	}
	goto t
af:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bf == 0 {
		f = q
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cw != 0 {
		f = q
		goto e
	}
	bg = bf
	goto ag
ah:
	r = 0
	if c == r {
		s = r
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bh == 0 {
		s = r
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cz != 0 {
		goto aL
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cB != 0 {
		s = r
		goto f
	}
	bj = bh
aM:
	cC = Fn12139(m, bj)
	a = m.M
	s = cC
f:
	A = Fn9485(m, f&-8+24)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	bk = A + 16
	if f != 0 {
		goto aN
	}
aO:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(f+bk))) = uint8(cE)
	bl = A
	bm = 262
	goto ai
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bi == 0 {
		s = r
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cA != 0 {
		s = r
		goto f
	}
	bj = bi
	goto aM
aN:
	base.MemoryCopy(m, bk, s, f)
	goto aO
}
func Fn3452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, aF, aG, V, aH, aI, aJ, c, A, b, aK, B, C, g, p, q int32
	var aL, W, aM, D, X, Y, Z, aN, h, aO, aa, aP, E, aQ, ab, aR int32
	var aS, aT, aU, F, ac, G, i, r, s, aV, ad, aW, H, ae, af, I int32
	var J, j, t, u, aX, ag, aY, K, ah, ai, aj, aZ, k, a0, ak, a1 int32
	var L, a2, al, a3, a4, a5, am, a6, a7, an, a8, a9, ba, ao, bb, bc int32
	var e, bd, be, bf, bg, ap, bh, aq, bi, bj, bk, N, O, f, v, w int32
	var bl, ar, bm, n, as, at, au, av, P, aw, x, bn, y, bo, bp, bq int32
	var br, bs, bt, bu, bv, ax, ay, az, bw, Q, R, aA, S, o, T, aB int32
	var z, bx, aC, by, aD, U, d, bz int32
	var l int64
	aE = m.G0
	m.G0 = aE - 32
	aF = m.G0
	if aF < 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aH != 0 {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	c = 0
	A = l1
g:
	b = l1 + c
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aK {
	case 0:
		goto h
	default:
	case 9, 10, 12, 13, 32:
		goto i
	case 34, 39, 60, 61, 96:
		goto j
	case 38:
		goto k
	case 62:
		goto l
	}
d:
	ax = 1
	ay = c + ax
	az = l1 + ay
	if az != l2 {
		c = ay
		A = A + ax
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = bw
	R = az
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = R - Q
	if uint32(aA) < uint32(S+o) {
		goto n
	}
	aD = Q
	U = S
o:
	if o != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + U
	d = R
a:
	bz = m.G0
	m.G0 = bz + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
f:
	Q = l1
	R = l1
	goto m
j:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	Fn3114(m, bs, bu, 43)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	goto d
h:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bg == 1 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(O-f)) <= uint32(N) {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = Fn3530(m, v, b+(N-f-v)+4096)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto t
	}
	ar = w + (O - v)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + (N - v - f) + l1 + c + 4096
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = ar
	as = bm
z:
	at = b - f
	if at != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	au = b + (n - f)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(au+3) <= uint32(av) {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = av - P + 4099
	x = Fn3530(m, P, aw)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aw
	y = x + (n - P - f) + l1 + c
D:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 3
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bq, b, 45)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(J-j)) <= uint32(I) {
		goto E
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = Fn3530(m, t, l1+(I-j-t)+c+4096)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto u
	}
	ag = u + (J - t)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + (I - t - j) + l1 + c + 4096
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ag
	ah = aY
F:
	ai = b - j
	if ai != 0 {
		goto G
	}
H:
	aj = K - j
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj + l1 + c
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = l1 + (aj - a0) + c
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ak
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = Fn2981(m, a1, ak+1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = L
	if L == 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if al != 0 {
		goto J
	}
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+a5))) = uint8(am)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a6&16 == am {
		goto L
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+44)))
	if a8&1 != 0 {
		goto N
	}
	ao = an
O:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, l0, ao, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto P
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bf
	d = b + 1
	goto a
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ac = b + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(ac+(G-i)) <= uint32(F) {
		goto Q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = Fn3530(m, r, l1+(F-i-r)+c+4097)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto v
	}
	ad = s + (G - r)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + (F - r - i) + l1 + c + 4097
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = ad
	ae = aW
R:
	af = b - i + 1
	if af != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2587
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2602
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H - i + l1 + c + 1
	d = ac
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(b+(C-g)) <= uint32(B) {
		goto U
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = Fn3530(m, p, l1+(B-g-p)+c+4096)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto w
	}
	W = q + (C - p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + (B - p - g) + l1 + c + 4096
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = W
	X = aM
V:
	Y = b - g
	if Y != 0 {
		goto W
	}
X:
	Z = D - g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Z + l1 + c
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aa = l1 + (Z - aO) + c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aa
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = Fn2981(m, aP, aa+1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	if E == 0 {
		goto Y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ab != 0 {
		goto Z
	}
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aT))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	d = b + 1
	goto a
U:
	D = C
	X = g
	goto V
b:
	return 0
W:
	base.MemoryCopy(m, D, X, Y)
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, E, aR, ab)
	goto aa
Q:
	H = G
	ae = i
	goto R
S:
	base.MemoryCopy(m, H, ae, af)
	goto T
E:
	K = J
	ah = j
	goto F
G:
	base.MemoryCopy(m, K, ah, ai)
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	d = l2
	goto a
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, L, a3, al)
	goto K
L:
	Fn3365(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto M
N:
	Fn3366(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ao = ba
	goto O
P:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if be == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto a
	}
	d = l2
	goto a
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bi != 0 {
		goto ab
	}
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bj, ap, 16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	d = l2
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ap
	goto ac
y:
	n = O
	as = f
	goto z
A:
	base.MemoryCopy(m, n, as, at)
	goto B
C:
	y = n + (A - f)
	goto D
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = o + aA - T + 4096
	z = Fn3530(m, T, aB)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	if z == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z + aB
	aC = z + (S - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aC
	by = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aD = by
	U = aC
	goto o
p:
	base.MemoryCopy(m, U, aD, o)
	goto q
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, aJ, R, S, u, T, aK, U, n, aL, aM, aN, aO, V, W, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, X int32
	var a5, a6, a7, Y, a8, a9, ba, j, bb, o, v, k, w, bc, bd, Z int32
	var be, bf, bg, aa, ab, ac, x, y, z, bh, p, A, bi, B, C, bj int32
	var D, ad, bk, bl, bm, bn, ae, af, q, bo, bp, bq, ag, ah, ai, aj int32
	var br, bs, bt, bu, ak, al, am, E, F, G, bv, r, H, bw, I, J int32
	var bx, K, an, by, bz, bA, bB, bC, c, bD, bE, s, bF, bG, l, ao int32
	var e, L, bH, bI, d, ap, aq, bJ, bK, N, O, t, g, ar, bL, bM int32
	var h, as, bN, bO, at, au, bP, av, aw, ax, bQ, bR, bS, bT, P, ay int32
	var bU, bV, bW, az, bX, aA, aB, bY, i, aC, bZ, b0, b1, b2, b3, b4 int32
	var aD, aE, aF, b5, b6, b7, b8, Q, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, b, f, aG, aH, ci int32
	_ = bH
	aI = m.G0
	m.G0 = aI - 32
	aJ = m.G0
	if aJ < 0 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if u == 1 {
		goto r
	}
	T = 0
s:
	if T == 0 {
		goto t
	}
	n = R
u:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	switch aL - 2 {
	case 0:
		goto e
	case 1:
		goto v
	default:
	}
d:
	a1 = Fn3468(m, n)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto w
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if a4&1 != 0 {
		goto x
	}
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = a6
c:
	if f == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if aG != 0 {
		goto z
	}
	aH = l1
A:
	ci = m.G0
	m.G0 = ci + 32
	return aH
p:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(V-128) <= 4 {
		goto B
	}
	if V != 16 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aW&1 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aX != 177 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = aZ
	goto c
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = aN
	goto c
r:
	T = R
	goto s
t:
	if u == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(aK+u<<2-4)))
	if U == 0 {
		goto e
	}
	n = U
	goto u
a:
	return 0
B:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aP&1 == 0 {
		goto C
	}
	if W != 2 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = aU
	goto c
C:
	switch W - 118 {
	case 0, 9:
		goto d
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	f = aR
	goto c
h:
	if Y == 1 {
		goto D
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if bb&1 != 0 {
		goto E
	}
	switch j - 2 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	case 3:
		goto H
	case 20, 26, 28, 29, 30, 34, 37, 42, 49, 50, 51, 52, 53, 82, 89, 90, 91, 92, 93, 94, 95, 98, 100, 103, 111, 114, 121, 122, 134, 139, 143, 148, 156, 157, 165, 168, 169, 170, 172, 176, 189, 190, 191, 192:
		goto I
	}
	ce = Fn3503(m, l2, l1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	b = ce
b:
	f = b
	goto c
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Y = a3
	goto h
x:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if X != 2 {
		Y = X
		goto h
	}
	goto y
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = a9
	goto c
i:
	cg = Fn3502(m, l2, l1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	b = cg
	goto b
E:
	switch j - 145 {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto J
	case 16:
		goto K
	default:
	}
	if j == 32 {
		goto i
	}
J:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	q = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if q == 0 {
		goto L
	}
	ag = q - 1
	if ag == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	ai = ah + ag<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	br = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if j != br {
		goto M
	}
	ak = j
	al = aj
N:
	am = 2
	E = q - am
	F = al
	G = q<<(uint(am)%32) + ah - 8
O:
	bv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ak == bv {
		goto P
	}
	if E == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	by = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if by != 2 {
		E = E - 1
		F = an
		G = G - 4
		goto O
	}
j:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	bA = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b = bA
	goto b
K:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int32)(unsafe.Add(a, uint32(o)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v+k<<2-4)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bc == 161 {
		goto Q
	}
	Z = k - 1
	if Z == 0 {
		goto f
	}
	Fn3467(m, l2, l1, 22)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v+Z<<2)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aa = bf
	ab = bg
R:
	ac = 2
	x = k<<(uint(ac)%32) + v - 8
	y = aa
	z = k - ac
S:
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ab == bh {
		goto T
	}
	if z == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bk != 2 {
		x = x - 4
		y = ad
		z = z - 1
		goto S
	}
f:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	bm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	b = bm
	goto b
U:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ae == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ae - 1
V:
	b = 1
	goto b
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bd == 4 {
		goto U
	}
	if k != 1 {
		aa = w
		ab = 161
		goto R
	}
	goto f
T:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	A = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if A != 0 {
		goto W
	}
k:
	b = 1
	goto b
W:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	B = bi + A<<2 - 4
	C = A
X:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if y != bj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C - 1
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	goto k
Y:
	D = C - 1
	if D != 0 {
		B = B - 4
		C = D
		goto X
	}
	goto Z
L:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b = bp
	goto b
M:
	Fn3467(m, l2, l1, 22)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = bt
	al = bu
	goto N
P:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H != 0 {
		goto aa
	}
l:
	b = 1
	goto b
aa:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	I = bw + H<<2 - 4
	J = H
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if F != bx {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = J - 1
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	goto l
ac:
	K = J - 1
	if K != 0 {
		I = I - 4
		J = K
		goto ab
	}
	goto ad
I:
	cc = Fn3502(m, l2, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	b = cc
	goto b
H:
	Fn3467(m, l2, l1, 35)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	b = 1
	goto b
G:
	b9 = Fn3501(m, l2, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	b = b9
	goto b
F:
	bC = m.G0
	c = bC - 16
	m.G0 = c
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bD != 0 {
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+88))
	bS = Fn3354(m, l1, c+8, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	P = bS
af:
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = P
	if P == 0 {
		goto ag
	}
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if b6 == 0 {
		goto ai
	}
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b8)+144)) = 3
	Q = 1
m:
	m.G0 = c + 16
	b = Q
	goto b
ae:
	Fn3467(m, l2, l1, 2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = c + 8
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = l - (ao + e) + ao*3
	bH = Fn2990(m, s, bG, L)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
		ax = 2
		goto ak
	}
	if uint32(e) < uint32(l) {
		goto al
	}
	av = d
am:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(av+L))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L
	ax = aw
ak:
	P = ax
	goto af
al:
	if (l-e)&1 == 0 {
		goto an
	}
	ap = e + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aq != 0 {
		goto ao
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bJ)
	bK = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bK)
	N = ap
	O = d + 3
n:
	if e != l-1 {
		goto ap
	}
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	av = bP
	goto am
an:
	N = e
	O = d
	goto n
ao:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aq)
	N = ap
	O = d + 1
	goto n
ap:
	t = N
	g = O
ar:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ar == 0 {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ar)
	h = g + 1
at:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if as != 0 {
		goto au
	}
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bN)
	bO = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bO)
	at = h + 3
av:
	au = t + 2
	if au != l {
		t = au
		g = at
		goto ar
	}
	goto aq
as:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bL)
	bM = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bM)
	h = g + 3
	goto at
au:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(as)
	at = h + 1
	goto av
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay == 0 {
		goto aw
	}
	az = 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+41)))
	if bX != az {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = aA + ay
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	i = aA
ax:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bY == aC {
		goto ay
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[44]))))
	if b3 != 2 {
		goto g
	}
	aD = 1
az:
	aE = i + aD
	if aE != aB {
		i = aE
		goto ax
	}
o:
	aF = Fn3475(m, l2, c+8)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = aF
	if aF == 0 {
		Q = az
		goto m
	}
	goto ah
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+88))
	Fn2992(m, c+8, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Q = 1
	goto m
g:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+41)) = uint8(b4)
	goto o
ay:
	if uint32(aB-i) < 3 {
		goto g
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	b0 = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if bZ^b0|(b1^b2) != 0 {
		goto g
	}
	aD = 3
	goto az
ai:
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = 16
	goto aj
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aG
	aH = 0
	goto A
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, E, ap, aq, ar, as, at, au, L, bs, bt, av, aw, ax, ay, az int32
	var aA, g, h, N, b, c, d, aB, bu, p, k, bv, bw, bx, by, w int32
	var aC, aD, O, bz, aE, aF, P, Q, aG, aH, i, e, aI, R, x, y int32
	var bA, aJ, bB, z, S, T, U, aK, A, bC, bD, V, W, aL, bE, bF int32
	var q, aM, X, Y, aN, Z, aO, aa, ab, bG, r, ac, ad, aP, ae, aQ int32
	var af, ag, bH, B, l, j, f, bI, F, G, aR, aS, aT, aU, aV, aW int32
	var ah, bJ, bK, aX, aY, ai, aZ, a0, a1, a2, a3, a4, aj, bL, bM, a5 int32
	var a6, H, a7, bN, ak, I, J, al, a8, a9, ba, bb, bc, bd, am, bO int32
	var bP, be, bf, K, bg, bh, bQ, bR, bS, an, bi, bj, bk, bl, bm, bn int32
	var ao, bT, bU, bo, bp, C, bq, bV, br, bW, bX, s, t, u, v, n int32
	var o int32
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(D-E) < uint32(l1) {
		goto p
	}
	ax = E
	ay = D
q:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az != 0 {
		goto r
	}
	aA = 0
s:
	g = l0
	h = l1
	N = aA
	b = az
	c = ax
	d = ay
k:
	if N == 0 {
		goto t
	}
	if uint32(b-12363) < 9 {
		goto e
	}
	if b == 230 {
		goto e
	}
	if uint32(b-596) < 150 {
		goto e
	}
	if b == 12791 {
		goto e
	}
	if 29 < uint32(b-12459) {
		i = g
		e = h
		goto l
	}
e:
	p = 22409136
	k = 3
u:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bv == b {
		goto v
	}
	if k == 27 {
		i = g
		e = h
		goto l
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if b == bw {
		goto w
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(p+8))))
	if bx != b {
		goto x
	}
	w = k - 1
g:
	if h == 0 {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = 2
	O = w + (base.B2i32(b == 596)|base.B2i32(b == 652)|base.B2i32(uint32(b-601) < uint32(aD)))&base.B2i32(aC == 769)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(aD)%32))+uint32(_consts[45]))))
	if aC == bz {
		goto z
	}
	aE = O
A:
	P = g
	Q = h
	aG = aE<<1 + 22433088
B:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if aH != 0 {
		l = P
		j = Q
		f = aH
		goto h
	}
	i = P
	e = Q
l:
	aI = 0
	if uint32(b) <= 1119 {
		x = aI
		y = aI
		goto f
	}
	R = 0
	if uint32(b) < 12288 {
		z = R
		goto m
	}
	if uint32(b) < 12544 {
		x = 1
		y = -12288
		goto f
	}
	if uint32(b) < 19968 {
		z = R
		goto m
	}
	if uint32(b) < 40960 {
		x = 2
		y = -19968
		goto f
	}
	if 65280 <= uint32(b) {
		goto C
	}
	if uint32(b-64107) < 4294967204 {
		goto n
	}
	x = 4
	y = -64015
f:
	bA = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[46])))
	aJ = 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+y<<(uint(aJ)%32)+b<<(uint(aJ)%32)))))
	z = bB
m:
	if 12287 < uint32(b-7680) {
		r = z
		goto c
	}
	if z != 0 {
		r = z
		goto c
	}
	S = 408
	T = 0
D:
	U = S + T
	aK = 1
	A = U >> (uint(aK) % 32)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(U&2147483646<<(uint(aK)%32))+uint32(_consts[47]))))
	if uint32(b) < uint32(bC) {
		goto E
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1|2)+uint32(_consts[47]))))
	if uint32(b&65535) <= uint32(bD) {
		goto F
	}
	V = S
	W = A + 1
G:
	if W <= V {
		S = V
		T = W
		goto D
	}
	q = 0
i:
	if 42663 < uint32(b-131083) {
		r = q
		goto c
	}
	if q != 0 {
		r = q
		goto c
	}
	aM = b - 131072
	X = 302
	Y = 0
H:
	aN = X + Y
	Z = int32(uint32(aN) >> 1)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN&-2)+uint32(_consts[48]))))
	if aM < aO {
		goto I
	}
	if uint32(aM) <= uint32(aO) {
		goto J
	}
	aa = X
	ab = Z + 1
K:
	if ab <= aa {
		X = aa
		Y = ab
		goto H
	}
n:
	switch b - 65093 {
	case 0:
		ak = i
		I = e
		J = 9022
		goto j
	case 1:
		goto L
	default:
	}
	if 191 < uint32(b-63773) {
		B = 0
		goto o
	}
	ac = 6
	ad = 0
M:
	aP = ac + ad
	ae = int32(uint32(aP) >> 1)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP&-2)+uint32(_consts[49]))))
	if b < aQ {
		goto N
	}
	if uint32(b) <= uint32(aQ) {
		goto O
	}
	af = ac
	ag = ae + 1
P:
	if ag <= af {
		ac = af
		ad = ag
		goto M
	}
	B = 0
o:
	if b == 0 {
		l = i
		j = e
		f = B
		goto h
	}
	if B == 0 {
		goto Q
	}
	l = i
	j = e
	f = B
h:
	if 127 < uint32(f) {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	s = l
	t = j
	u = c + 1
	v = d
d:
	g = s
	h = t
	N = 0
	c = u
	d = v
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	return
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aq = 1
	ar = D - ap - 16
	as = int32(uint32(ar) >> (uint(aq) % 32))
	if uint32(l1) < uint32(as) {
		goto S
	}
	at = l1
T:
	au = at + ar
	L = Fn9502(m, ap, aq, au, 17)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if L == 0 {
		n = E
		o = D
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	av = 16
	aw = L + av
	ax = aw + (E - bt) - av
	ay = au + aw
	goto q
S:
	at = as
	goto T
b:
	return
U:
	aA = 1
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto U
t:
	if h == 0 {
		n = c
		o = d
		goto a
	}
	aB = 1
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	g = g + 4
	h = h - aB
	N = aB
	b = bu
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	n = c
	o = d
	goto a
W:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>7)&510)+uint32(_consts[50]))))
	an = j + 3
	if uint32(d-c) < uint32(an) {
		goto X
	}
	C = c
	bq = d
Y:
	bV = 143
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bV)
	br = 128
	bW = f | br
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(bW)
	bX = bS + 33 | br
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(bX)
	s = l
	t = j
	u = C + 3
	v = bq
	goto d
j:
	al = I + 2
	if uint32(d-c) < uint32(al) {
		goto Z
	}
	K = c
	bg = d
aa:
	bh = 128
	bQ = J ^ bh
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(bQ)
	bR = int32(uint32(J)>>8) | bh
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bR)
	s = ak
	t = I
	u = K + 2
	v = bg
	goto d
R:
	if uint32(f) <= 255 {
		goto ab
	}
	if 32511 < uint32(f) {
		goto W
	}
	ak = l
	I = j
	J = f
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2756, l2)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) <= uint32(F-G) {
		s = i
		t = e
		u = G
		v = F
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = 1
	aT = F - aR - 16
	aU = int32(uint32(aT) >> (uint(aS) % 32))
	if uint32(e) < uint32(aU) {
		goto ac
	}
	aV = e
ad:
	aW = aV + aT
	ah = Fn9502(m, aR, aS, aW, 17)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if ah == 0 {
		n = G
		o = F
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ah
	aX = 16
	aY = ah + aX
	s = i
	t = e
	u = aY + (G - bK) - aX
	v = aY + aW
	goto d
w:
	w = k - 2
	goto g
v:
	w = k - 3
	goto g
x:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(p+12))))
	if b == by {
		w = k
		goto g
	}
	p = p + 16
	k = k + 4
	goto u
z:
	aF = 1
	P = g + 4
	Q = h - aF
	aG = O<<(uint(aF)%32) + 22409072
	goto B
y:
	if l3 == 0 {
		goto V
	}
	aE = w
	goto A
c:
	if r != 0 {
		l = i
		j = e
		f = r
		goto h
	}
	goto n
C:
	if uint32(b) <= 65509 {
		x = 3
		y = -65280
		goto f
	}
	q = R
	goto i
F:
	aL = 0
	if A < aL {
		q = aL
		goto i
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[51]))))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[47]))))
	q = b + bE - bF
	goto i
E:
	V = A - 1
	W = T
	goto G
J:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[52]))))
	r = bG
	goto c
I:
	aa = Z - 1
	ab = Y
	goto K
L:
	ak = i
	I = e
	J = 9021
	goto j
O:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[53]))))
	B = bH
	goto o
N:
	af = ae - 1
	ag = ad
	goto P
ac:
	aV = aU
	goto ad
ab:
	ai = j + 2
	if uint32(d-c) < uint32(ai) {
		goto ae
	}
	H = c
	a7 = d
af:
	*(*uint8)(unsafe.Add(a, uint32(H)+1)) = uint8(f)
	bN = 142
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bN)
	s = l
	t = j
	u = H + 2
	v = a7
	goto d
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a0 = 1
	a1 = d - aZ - 16
	a2 = int32(uint32(a1) >> (uint(a0) % 32))
	if uint32(ai) < uint32(a2) {
		goto ag
	}
	a3 = ai
ah:
	a4 = a3 + a1
	aj = Fn9502(m, aZ, a0, a4, 17)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if aj == 0 {
		n = c
		o = d
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aj
	a5 = 16
	a6 = aj + a5
	H = a6 + (c - bM) - a5
	a7 = a6 + a4
	goto af
ag:
	a3 = a2
	goto ah
Z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = 1
	ba = d - a8 - 16
	bb = int32(uint32(ba) >> (uint(a9) % 32))
	if uint32(al) < uint32(bb) {
		goto ai
	}
	bc = al
aj:
	bd = bc + ba
	am = Fn9502(m, a8, a9, bd, 17)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if am == 0 {
		n = c
		o = d
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = am
	be = 16
	bf = am + be
	K = bf + (c - bP) - be
	bg = bf + bd
	goto aa
ai:
	bc = bb
	goto aj
X:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bj = 1
	bk = d - bi - 16
	bl = int32(uint32(bk) >> (uint(bj) % 32))
	if uint32(an) < uint32(bl) {
		goto ak
	}
	bm = an
al:
	bn = bm + bk
	ao = Fn9502(m, bi, bj, bn, 17)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if ao == 0 {
		n = c
		o = d
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ao
	bo = 16
	bp = ao + bo
	C = bp + (c - bU) - bo
	bq = bp + bn
	goto Y
ak:
	bm = bl
	goto al
}
func Fn3773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, r, Q, R, S, T, U, V, z, bc, bd, W, X, Y, Z, A int32
	var e, f, g, a, s, be, d, aa, ab, j, bf, bg, ac, ad, ae, bh int32
	var bi, c, o, w, bj, B, x, y, af, ag, ah, ai, aj, ak, C, bk int32
	var bl, al, am, an, D, ao, ap, aq, ar, as, at, E, bm, bn, au, av int32
	var F, aw, bo, k, p, ax, ay, az, aA, aB, aC, G, bp, bq, aD, aE int32
	var H, aF, br, aG, I, aH, aI, aJ, aK, aL, aM, J, bs, bt, aN, aO int32
	var K, aP, bu, aQ, aR, aS, aT, aU, aV, L, bv, bw, aW, aX, t, N int32
	var bx, by, aY, aZ, u, v, a0, a1, l, n, bz, a2, a3, a4, a5, a6 int32
	var a7, a8, O, bA, bB, a9, ba, P, bb, bC, h, i int32
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(q-r) < uint32(l1) {
		goto i
	}
	if l1 == 0 {
		l = r
		n = q
		goto j
	}
	Y = r
	Z = q
k:
	A = l0
	e = Y
	f = Z
	g = l1 + 1
l:
	a = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(a) <= 1105 {
		goto m
	}
	if uint32(a+-8192) <= 1602 {
		goto n
	}
	if uint32(a-12288) <= 981 {
		goto o
	}
	if uint32(a-19968) <= 20903 {
		goto p
	}
	if 254 < uint32(a-65280) {
		goto q
	}
	ac = a & 255
	if ac == 4 {
		goto r
	}
	if ac == 94 {
		goto s
	}
	if uint32(a-65281) <= 92 {
		goto t
	}
	if a&65534 != 65504 {
		goto u
	}
	bh = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[54]))))
	c = bh
a:
	o = c & -32897
	w = 0
	if base.B2i32(base.B2i32(o == w)&base.B2i32(a != w) == w)&base.B2i32(8352 < uint32(o-128)) == w {
		goto v
	}
	an = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if uint32(o) <= 127 {
		goto w
	}
	aG = f - e
	if an != 1 {
		goto x
	}
	if uint32(g) <= uint32(aG) {
		t = e
		N = f
		goto f
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	aR = 1
	aS = f - aQ - 16
	aT = int32(uint32(aS) >> (uint(aR) % 32))
	if uint32(g) < uint32(aT) {
		goto y
	}
	aU = g
z:
	aV = aU + aS
	L = Fn9502(m, aQ, aR, aV, 17)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	if L == 0 {
		h = e
		i = f
		goto b
	}
	bw = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = L
	aW = 16
	aX = L + aW
	t = aX + (e - bw) - aW
	N = aX + aV
f:
	bx = c & 127
	*(*uint8)(unsafe.Add(b, uint32(t)+1)) = uint8(bx)
	by = int32(uint32(o) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(by)
	aY = t
	aZ = N
A:
	u = aY + 2
	v = aZ
d:
	a0 = 1
	a1 = g - a0
	if a1 != a0 {
		A = A + 4
		e = u
		f = v
		g = a1
		goto l
	}
	l = u
	n = v
j:
	if l3 == 0 {
		h = l
		i = n
		goto b
	}
	bz = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bz == 0 {
		h = l
		i = n
		goto b
	}
	if uint32(n-l) <= 1 {
		goto B
	}
	P = l
	bb = n
C:
	bC = 32126
	*(*uint16)(unsafe.Add(b, uint32(P))) = uint16(bC)
	h = P + 2
	i = bb
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	return
i:
	Q = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	R = 1
	S = q - Q - 16
	T = int32(uint32(S) >> (uint(R) % 32))
	if uint32(l1) < uint32(T) {
		goto D
	}
	U = l1
E:
	V = U + S
	z = Fn9502(m, Q, R, V, 17)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if z == 0 {
		h = r
		i = q
		goto b
	}
	bd = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = z
	W = 16
	X = z + W
	Y = X + (r - bd) - W
	Z = X + V
	goto k
D:
	U = T
	goto E
c:
	return
m:
	s = 0
	if a&2046 == 714 {
		c = s
		goto a
	}
	if a <= 592 {
		goto F
	}
	switch a - 593 {
	case 0, 16:
		c = s
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if a == 729 {
		c = s
		goto a
	}
e:
	be = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[55]))))
	c = be
	goto a
F:
	switch a - 324 {
	case 0, 4:
		c = s
		goto a
	case 1, 2, 3:
		goto e
	default:
	}
	if a != 183 {
		goto e
	}
	c = s
	goto a
g:
	if uint32(a-9552) < 36 {
		c = d
		goto a
	}
	if a == 8895 {
		c = d
		goto a
	}
	if a == 9737 {
		c = d
		goto a
	}
	if uint32(a-9601) < 15 {
		c = d
		goto a
	}
	if aa == 9660 {
		c = d
		goto a
	}
	if uint32(a-9698) < 4 {
		c = d
		goto a
	}
	if uint32(a-9619) < 3 {
		c = d
		goto a
	}
	bi = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[56]))))
	c = bi
	goto a
h:
	if a == 8786 {
		c = d
		goto a
	}
	if a == 8853 {
		c = d
		goto a
	}
	goto g
n:
	if a == 8213 {
		goto G
	}
	d = 0
	if a == 8481 {
		c = d
		goto a
	}
	if a == 8457 {
		c = d
		goto a
	}
	if a == 8453 {
		c = d
		goto a
	}
	if a&10223 == 8229 {
		c = d
		goto a
	}
	if a == 8214 {
		c = d
		goto a
	}
	if a == 8211 {
		c = d
		goto a
	}
	if a&10235 == 8208 {
		c = d
		goto a
	}
	if uint32(a-8560) < 10 {
		c = d
		goto a
	}
	aa = a & 10238
	if aa == 8806 {
		c = d
		goto a
	}
	if a <= 8724 {
		goto H
	}
	ab = a - 8725
	if 14 < uint32(ab) {
		goto h
	}
	if int32(1)<<(uint(ab)%32)&17409 == 0 {
		goto h
	}
	c = d
	goto a
G:
	c = 41386
	goto a
H:
	if 4 <= uint32(a-8598) {
		goto g
	}
	c = d
	goto a
o:
	if a == 12539 {
		goto I
	}
	j = 0
	if 13055 < uint32(a) {
		c = j
		goto a
	}
	if a == 12963 {
		c = j
		goto a
	}
	if a == 12849 {
		c = j
		goto a
	}
	if a == 12306 {
		c = j
		goto a
	}
	if a&13310 == 12294 {
		c = j
		goto a
	}
	if uint32(a-12312) < 41 {
		c = j
		goto a
	}
	if uint32(a-12443) < 4 {
		c = j
		goto a
	}
	if uint32(a-12540) < 3 {
		c = j
		goto a
	}
	bf = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[57]))))
	c = bf
	goto a
I:
	c = 41380
	goto a
p:
	bg = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[58]))))
	c = bg
	goto a
q:
	c = 0
	goto a
r:
	c = 41447
	goto a
s:
	c = 41387
	goto a
t:
	c = a - 23392
	goto a
u:
	if a == 65507 {
		goto J
	}
	ad = 0
K:
	if a == 65509 {
		goto L
	}
	ae = ad
M:
	c = ae
	goto a
J:
	ad = 41982
	goto K
L:
	ae = 41892
	goto M
v:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	Fn3932(m, a, 2766, l2)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	B = g - 2
	x = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(B) <= uint32(x-y) {
		u = y
		v = x
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	ag = 1
	ah = x - af - 16
	ai = int32(uint32(ah) >> (uint(ag) % 32))
	if uint32(B) < uint32(ai) {
		goto N
	}
	aj = B
O:
	ak = aj + ah
	C = Fn9502(m, af, ag, ak, 17)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	if C == 0 {
		h = y
		i = x
		goto b
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = C
	al = 16
	am = C + al
	u = am + (y - bl) - al
	v = am + ak
	goto d
N:
	aj = ai
	goto O
w:
	if an != 0 {
		goto P
	}
	k = e
	p = f
Q:
	if o == 126 {
		goto R
	}
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(o)
	u = k + 1
	v = p
	goto d
P:
	D = g + 1
	if uint32(f-e) < uint32(D) {
		goto S
	}
	F = e
	aw = f
T:
	bo = 32126
	*(*uint16)(unsafe.Add(b, uint32(F))) = uint16(bo)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 0
	k = F + 2
	p = aw
	goto Q
S:
	ao = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	ap = 1
	aq = f - ao - 16
	ar = int32(uint32(aq) >> (uint(ap) % 32))
	if uint32(D) < uint32(ar) {
		goto U
	}
	as = D
V:
	at = as + aq
	E = Fn9502(m, ao, ap, at, 17)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	if E == 0 {
		h = e
		i = f
		goto b
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = E
	au = 16
	av = E + au
	F = av + (e - bn) - au
	aw = av + at
	goto T
U:
	as = ar
	goto V
R:
	if uint32(p-k) < uint32(g) {
		goto W
	}
	H = k
	aF = p
X:
	br = 32382
	*(*uint16)(unsafe.Add(b, uint32(H))) = uint16(br)
	aY = H
	aZ = aF
	goto A
W:
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	ay = 1
	az = p - ax - 16
	aA = int32(uint32(az) >> (uint(ay) % 32))
	if uint32(g) < uint32(aA) {
		goto Y
	}
	aB = g
Z:
	aC = aB + az
	G = Fn9502(m, ax, ay, aC, 17)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if G == 0 {
		h = k
		i = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = G
	aD = 16
	aE = G + aD
	H = aE + (k - bq) - aD
	aF = aE + aC
	goto X
Y:
	aB = aA
	goto Z
x:
	I = g + 2
	if uint32(aG) < uint32(I) {
		goto aa
	}
	K = e
	aP = f
ab:
	bu = 31614
	*(*uint16)(unsafe.Add(b, uint32(K))) = uint16(bu)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 1
	t = K + 2
	N = aP
	goto f
aa:
	aH = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	aI = 1
	aJ = f - aH - 16
	aK = int32(uint32(aJ) >> (uint(aI) % 32))
	if uint32(I) < uint32(aK) {
		goto ac
	}
	aL = I
ad:
	aM = aL + aJ
	J = Fn9502(m, aH, aI, aM, 17)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	if J == 0 {
		h = e
		i = f
		goto b
	}
	bt = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = J
	aN = 16
	aO = J + aN
	K = aO + (e - bt) - aN
	aP = aO + aM
	goto ab
ac:
	aL = aK
	goto ad
y:
	aU = aT
	goto z
B:
	a2 = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	a3 = 1
	a4 = 2
	a5 = n - a2 - 16
	a6 = int32(uint32(a5) >> (uint(a3) % 32))
	if uint32(a6) <= uint32(a4) {
		goto ae
	}
	a7 = a6
af:
	a8 = a7 + a5
	O = Fn9502(m, a2, a3, a8, 17)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	if O == 0 {
		h = l
		i = n
		goto b
	}
	bB = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = O
	a9 = 16
	ba = O + a9
	P = ba + (l - bB) - a9
	bb = ba + a8
	goto C
ae:
	a7 = a4
	goto af
}
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, bw, b, bx, s, by, bz, aj, bA, bB, l, t, u, bC, ak, bD int32
	var bE, bF, al, am, bG, bH, an, bI, ao, v, w, n, x, ap, y, e int32
	var z, aq, bJ, ar, d, as, bK, bL, f, at, bM, bN, o, bO, au, av int32
	var A, B, aw, bP, ax, bQ, ay, C, az, D, bR, bS, bT, c, aA, aB int32
	var aC, E, F, aD, bU, aE, bV, aF, G, aG, H, bW, I, p, aH, J int32
	var K, aI, bX, aJ, bY, aK, L, aL, N, aM, aN, O, P, aO, bZ, aP int32
	var b0, aQ, Q, aR, R, b1, q, aS, aT, S, T, aU, b2, aV, b3, aW int32
	var U, aX, V, b4, aY, aZ, a0, W, X, a1, b5, a2, b6, a3, Y, a4 int32
	var Z, a5, b7, b8, a6, b9, ca, cb, cc, aa, ab, ac, ad, ae, cd, ce int32
	var cf, cg, ch, ci, cj, ck, af, a7, cl, cm, g, a8, a9, ba, cn, bb int32
	var ag, co, cp, bc, bd, cq, be, cr, bf, cs, ct, cu, cv, cw, bg, cx int32
	var cy, bh, cz, bi, cA, cB, r, bj, cC, cD, h, bk, bl, bm, cE, bn int32
	var ah, cF, cG, bo, cH, ai, cI, cJ, cK, cL, cM, cN, bp, cO, bq, cP int32
	var br, cQ, cR, cS, cT, bs, cU, cV, cW, cX, cY, cZ, i int32
	var j int64
	var c0, c1, bt, c2, c3, bu, c4, c5, bv float64
	k = 0
	bw = m.G0
	b = bw - 112
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 108
	s = -1
	by = Fn9560(m, bx, 8993363, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == -1 {
		i = s
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	switch bA - 4 {
	case 0, 1:
		t = 2
		goto i
	default:
	case 3:
		goto v
	}
j:
	ak = 0
	Fn8924(m, ak, 2, 8527144, ak)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	i = s
c:
	m.G0 = b + 112
	return i
a:
	return 0
d:
	x = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ap == x {
		goto w
	}
	e = 0
	z = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aq == e {
		aa = x
		ab = e
		ac = e
		ad = k
		ae = e
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ar = e
	d = bJ
	as = aq
x:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bK&4 != 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = bL
	at = d + 24
z:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch bM {
	case 0:
		goto b
	default:
		o = d
	case 10:
		goto A
	}
B:
	if f == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bO != 5 {
		goto f
	}
	au = f + 16
	av = 9022587
	if au == av {
		goto C
	}
	A = au
	B = av
	aw = 5
D:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[59]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[59]))))
	if ax == ay {
		goto E
	}
	D = ax - ay
k:
	if D != 0 {
		goto f
	}
	bR = Fn5388(m, o, b - -64)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != -1 {
		goto b
	}
	i = -1
	goto c
F:
	ao = 1
	v = ao
	w = l + 2
	n = ao
	goto d
g:
	an = 0
	Fn8924(m, an, 2, 8648642, an)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = s
	goto c
G:
	am = 2
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	if bH != am {
		goto g
	}
	v = am
	w = t + 3
	n = 0
	goto d
H:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if bF == 0 {
		goto g
	}
	al = 2
	v = al
	w = t + al
	n = 0
	goto d
I:
	if uint32(l) < 6 {
		goto j
	}
	if l&1 == 0 {
		goto F
	}
	goto j
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch bC - 6 {
	case 0:
		goto H
	case 1:
		goto G
	default:
		goto g
	}
v:
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	l = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	if l != 2 {
		goto I
	}
	t = 3
	goto i
e:
	Fn5440(m, b+48, v+w+ad+ab+ae+ac+aa, 9092882, 9)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5480(m, b+48, ce, cf, l1, l4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if n == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(be)+8)))
	if cr != 7 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	Fn5441(m, b+48, 9072469, 9)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	Fn5476(m, b+48, int32(uint32(ct)>>1))
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	r = bf
K:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bj == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	h = cD
	bk = bj
L:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	switch bl {
	case 0:
		goto M
	default:
		bn = bl
		ah = h
	case 10:
		goto N
	}
O:
	if bn&255 == 5 {
		goto P
	}
	c3 = Fn11645(m, ah)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bu = c3
Q:
	Fn5475(m, b+48, bu)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
M:
	bo = bk - 1
	if bo != 0 {
		h = h + (cC<<1&8 ^ 24)
		bk = bo
		goto L
	}
l:
	if n == 0 {
		goto R
	}
S:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		goto T
	}
U:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bq != 0 {
		goto V
	}
W:
	br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if br != 0 {
		goto X
	}
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch cR - 1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bs == 0 {
		goto n
	}
	Fn5441(m, b+48, 9022587, 5)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn5476(m, b+48, bs)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if cW&1 == 0 {
		goto n
	}
	Fn5441(m, b+48, 9008545, 3)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
n:
	if 0 < bp+bq+br {
		goto ab
	}
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cZ
	i = 0
	goto c
w:
	y = 0
	aa = x
	ab = y
	ac = y
	ad = k
	ae = y
	goto e
ad:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b8 != 0 {
		goto ae
	}
	a6 = 0
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = a6
	ab = ca
	ac = base.B2i32(b9 != 0)
	ad = cb
	ae = cc
	goto e
y:
	f = ar
	at = d + 16
	goto z
b:
	a5 = as - 1
	if a5 != 0 {
		ar = f
		d = at
		as = a5
		goto x
	}
	goto ad
A:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	o = bN + 8
	goto B
f:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bT != 6 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aA == 9 {
		goto ag
	}
	I = aA
ah:
	if I != 8 {
		q = I
		goto o
	}
	p = c + 16
	aH = 9019557
	if p == aH {
		goto ai
	}
	J = p
	K = aH
	aI = 8
aj:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[59]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[59]))))
	if aJ == aK {
		goto ak
	}
	N = aJ - aK
p:
	if N == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 8 {
		q = aM
		goto o
	}
	aN = 9091117
	if p == aN {
		goto am
	}
	O = p
	P = aN
	aO = 8
an:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[59]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[59]))))
	if aP == aQ {
		goto ao
	}
	R = aP - aQ
q:
	if R == 0 {
		goto ap
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = b1
o:
	if q == 3 {
		goto aq
	}
	aY = q
ar:
	if aY != 4 {
		goto b
	}
	aZ = c + 16
	a0 = 9125883
	if aZ == a0 {
		goto as
	}
	W = aZ
	X = a0
	a1 = 4
at:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[59]))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[59]))))
	if a2 == a3 {
		goto au
	}
	Z = a2 - a3
r:
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 2
	goto b
C:
	D = 0
	goto k
av:
	D = 0
	goto k
E:
	C = 1
	az = aw - C
	if az != 0 {
		A = A + C
		B = B + C
		aw = az
		goto D
	}
	goto av
ag:
	aB = c + 16
	aC = 9118444
	if aB == aC {
		goto aw
	}
	E = aB
	F = aC
	aD = 9
ax:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[59]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[59]))))
	if aE == aF {
		goto ay
	}
	H = aE - aF
s:
	if H == 0 {
		goto az
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = bW
	goto ah
aw:
	H = 0
	goto s
aA:
	H = 0
	goto s
ay:
	G = 1
	aG = aD - G
	if aG != 0 {
		E = E + G
		F = F + G
		aD = aG
		goto ax
	}
	goto aA
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	goto b
ai:
	N = 0
	goto p
aB:
	N = 0
	goto p
ak:
	L = 1
	aL = aI - L
	if aL != 0 {
		J = J + L
		K = K + L
		aI = aL
		goto aj
	}
	goto aB
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	goto b
am:
	R = 0
	goto q
aC:
	R = 0
	goto q
ao:
	Q = 1
	aR = aO - Q
	if aR != 0 {
		O = O + Q
		P = P + Q
		aO = aR
		goto an
	}
	goto aC
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	goto b
aq:
	aS = c + 16
	aT = 9125961
	if aS == aT {
		goto aE
	}
	S = aS
	T = aT
	aU = 3
aF:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[59]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[59]))))
	if aV == aW {
		goto aG
	}
	V = aV - aW
t:
	if V == 0 {
		goto aD
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = b4
	goto ar
aE:
	V = 0
	goto t
aH:
	V = 0
	goto t
aG:
	U = 1
	aX = aU - U
	if aX != 0 {
		S = S + U
		T = T + U
		aU = aX
		goto aF
	}
	goto aH
as:
	Z = 0
	goto r
aI:
	Z = 0
	goto r
au:
	Y = 1
	a4 = a1 - Y
	if a4 != 0 {
		W = W + Y
		X = X + Y
		a1 = a4
		goto at
	}
	goto aI
ae:
	a6 = b7 | 2
	goto af
h:
	Fn5441(m, b+48, 9037134, 8)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if cI == 5 {
		goto aJ
	}
	c5 = Fn11645(m, ai)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bv = c5
aK:
	Fn5475(m, b+48, bv)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto l
u:
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	Fn5441(m, b+48, 9012711, 5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	r = cA
	goto K
aL:
	Fn5441(m, b+48, 9061217, 10)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn5441(m, b+48, bg+16, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if cz != 7 {
		goto h
	}
	bi = bh
	goto u
J:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+8)))
	if ci != 7 {
		goto aL
	}
	Fn5441(m, b+48, 9029624, 10)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = *(*int32)(unsafe.Add(a, uint32(ck)))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if a7 != 0 {
		goto aM
	}
aN:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+8)))
	if cq == 7 {
		bi = bd
		goto u
	}
	goto h
aM:
	cl = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+16))
	g = cm
	a8 = a7
aO:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	switch a9 {
	case 0:
		goto aP
	default:
		bb = a9
		ag = g
	case 10:
		goto aQ
	}
aR:
	if bb&255 == 5 {
		goto aS
	}
	c1 = Fn11645(m, ag)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bt = c1
aT:
	Fn5475(m, b+48, bt)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
aP:
	bc = a8 - 1
	if bc != 0 {
		g = g + (cl<<1&8 ^ 24)
		a8 = bc
		goto aO
	}
	goto aN
aQ:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	bb = cn
	ag = ba + 8
	goto aR
aS:
	c0 = *(*float64)(unsafe.Add(a, uint32(ag)))
	bt = c0
	goto aT
N:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	bn = cE
	ah = bm + 8
	goto O
P:
	c2 = *(*float64)(unsafe.Add(a, uint32(ah)))
	bu = c2
	goto Q
aJ:
	c4 = *(*float64)(unsafe.Add(a, uint32(ai)))
	bv = c4
	goto aK
R:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn5441(m, b+48, cL, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto S
T:
	Fn5441(m, b+48, 9118444, 9)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto U
V:
	Fn5441(m, b+48, 9019557, 8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto W
X:
	Fn5441(m, b+48, 9091117, 8)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto Y
aa:
	Fn5441(m, b+48, 9125883, 4)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto m
Z:
	Fn5441(m, b+48, 9125961, 3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto m
ab:
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto ac
}
func Fn5613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, bn, b, bo, Z, bp, c, d, bq, br, bs, bt, l, bu, bv, aa int32
	var G, bw, y, n, bx, by, ab, ac, ad, bz, H, bA, bB, bC, ae, bD int32
	var bE, bF, af, bG, g, bH, ag, bI, z, ah, ai, A, B, aj, ak, bJ int32
	var al, am, an, ao, ap, aq, ar, e, f, as, at, bK, au, av, bL, aw int32
	var ax, bM, ay, az, bN, aA, aB, C, bO, bP, bQ, bR, aC, bS, I, o int32
	var aD, p, aE, bT, aF, bU, aG, aH, bV, J, bW, bX, bY, aI, j, aJ int32
	var aK, aL, bZ, h, q, aM, aN, K, b0, L, b1, b2, N, b3, aO, b4 int32
	var b5, r, s, aP, b6, aQ, b7, aR, aS, b8, aT, b9, ca, aU, cb, aV int32
	var cc, aW, aX, aY, t, cd, aZ, a0, a1, a2, u, k, ce, cf, cg, O int32
	var P, Q, a3, ch, D, v, ci, cj, a4, a5, a6, ck, R, cl, cm, cn int32
	var co, S, a7, a8, cp, a9, cq, ba, E, cr, bb, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, bc, cF, bd, cG, cH, T, cI, be int32
	var cJ, bf, bg, bh, cK, cL, w, cM, U, F, bi, cN, V, bj, cO, bk int32
	var cP, cQ, W, X, Y, cR, cS, cT, cU, bl, cV, cW, cX, bm, cY, cZ int32
	var i int32
	var c0, c1, c2, c3, c4 int64
	_, _, _, _, _ = bB, bX, cn, cv, cB
	x = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bo == 8 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = b
b:
	m.G0 = i + 80
	return
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq != 0 {
		goto r
	}
	g = Fn9493(m, d, 16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	bI = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if uint32(bI) < uint32(d) {
		C = -1
		goto d
	}
	z = 0
	if d == z {
		C = z
		goto d
	}
	ah = ag + 48
	ai = d & 3
	if ai == 0 {
		goto s
	}
	A = g
	B = ah
	aj = ai
t:
	c0 = *(*int64)(unsafe.Add(a, uint32(B)))
	ak = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(B+ak)))
	*(*int32)(unsafe.Add(a, uint32(A+ak))) = bJ
	*(*int64)(unsafe.Add(a, uint32(A))) = c0
	al = 16
	am = B + al
	an = A + al
	ao = aj - 1
	if ao != 0 {
		A = an
		B = am
		aj = ao
		goto t
	}
	ap = an
	aq = am
	ar = d & -4
u:
	if uint32(d) < 4 {
		C = z
		goto d
	}
	e = ap
	f = aq
	as = ar
v:
	c1 = *(*int64)(unsafe.Add(a, uint32(f)))
	at = 8
	bK = *(*int32)(unsafe.Add(a, uint32(f+at)))
	*(*int32)(unsafe.Add(a, uint32(e+at))) = bK
	*(*int64)(unsafe.Add(a, uint32(e))) = c1
	au = 16
	c2 = *(*int64)(unsafe.Add(a, uint32(f+au)))
	av = 24
	bL = *(*int32)(unsafe.Add(a, uint32(f+av)))
	*(*int32)(unsafe.Add(a, uint32(e+av))) = bL
	*(*int64)(unsafe.Add(a, uint32(e+au))) = c2
	aw = 32
	c3 = *(*int64)(unsafe.Add(a, uint32(f+aw)))
	ax = 40
	bM = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	*(*int32)(unsafe.Add(a, uint32(e+ax))) = bM
	*(*int64)(unsafe.Add(a, uint32(e+aw))) = c3
	ay = 48
	c4 = *(*int64)(unsafe.Add(a, uint32(f+ay)))
	az = 56
	bN = *(*int32)(unsafe.Add(a, uint32(f+az)))
	*(*int32)(unsafe.Add(a, uint32(e+az))) = bN
	*(*int64)(unsafe.Add(a, uint32(e+ay))) = c4
	aA = -64
	aB = as - 4
	if aB != 0 {
		e = e - aA
		f = f - aA
		as = aB
		goto v
	}
	C = z
d:
	if C == -1 {
		goto w
	}
	if d == 1 {
		goto x
	}
	aC = Fn11253(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if d <= 0 {
		j = aC
		goto y
	}
	I = aC
z:
	o = g
	aD = d
A:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = o + 8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bT != 10 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	bV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	if aH&65280 == 0 {
		goto f
	}
	J = aG
C:
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bW + 1
f:
	bX = Fn11300(m, I, b+48)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aI = aD - 1
	if aI != 0 {
		o = o + 16
		aD = aI
		goto A
	}
	j = I
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aJ == 0 {
		goto D
	}
	h = j
	q = aJ
	aM = x
	aN = 3
E:
	K = Fn9493(m, q, 4)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	L = Fn9493(m, q, 4)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	N = Fn9493(m, b2, 4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aO != 0 {
		goto F
	}
G:
	t = Fn9459(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aZ = t + 16
	if l3 != 0 {
		goto H
	}
I:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+aZ))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 < a1 {
		goto J
	}
	V = x
K:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = cO - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bk != 0 {
		W = V
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn11795(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	W = V
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	X = b
	Y = 4
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	Fn9438(m, K)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn9438(m, L)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn9438(m, N)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if aM|base.B2i32(aN&255 == 0) != 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = cU - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	Fn11795(m, h)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
i:
	Fn9438(m, g)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	i = X
	goto b
o:
	Z = l0 + 16
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	c = *(*int32)(unsafe.Add(a, uint32(bp-8)))
	if c != 0 {
		goto q
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	br = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	bs = Fn9561(m, d, Z, 9226148, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == -1 {
		goto L
	}
	l = Fn11253(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < bv {
		goto M
	}
N:
	Fn5590(m, l0, l1, c, l2, l3, b - -64, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	af = bF - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		i = b
		goto b
	}
	Fn11795(m, l)
	a = m.M
	bG = m.ExcPending
	if bG == 0 {
		i = b
		goto b
	}
a:
	return
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = b
	goto b
M:
	aa = x
	G = 8
O:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = bw + G
	n = *(*int32)(unsafe.Add(a, uint32(y-8)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bx != 10 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	if ad&65280 == 0 {
		goto j
	}
	H = ac
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bA + 1
j:
	bB = Fn11300(m, l, b+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ae = aa + 1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ae < bD {
		aa = ae
		G = G + 16
		goto O
	}
	goto N
P:
	by = *(*int32)(unsafe.Add(a, uint32(y-4)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	if ab&65280 != 0 {
		H = n
		goto Q
	}
	goto j
s:
	ap = g
	aq = ah
	ar = d
	goto u
w:
	Fn9438(m, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = b
	goto b
e:
	Fn9438(m, g)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = b
	goto b
D:
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = cX - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto e
	}
	Fn11795(m, j)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
R:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL == 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = aK
	q = aL
	aM = 1
	aN = int32(uint32(bZ) >> 8)
	goto E
x:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bP == 7 {
		goto R
	}
	bQ = Fn11253(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	I = bQ
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	bU = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	if aF&65280 != 0 {
		J = p
		goto C
	}
	goto f
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = b5
	s = 0
	aP = aO
S:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	switch b6 {
	case 0:
		aX = s
		goto k
	default:
	case 6:
		goto T
	}
	aQ = 0
	Fn8924(m, aQ, 1, 9219863, aQ)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	X = b
	Y = 2
	goto h
k:
	aY = aP - 1
	if aY != 0 {
		r = r + (b4<<1&8 ^ 24)
		s = aX
		aP = aY
		goto S
	}
	goto G
T:
	aR = 2
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = L + s<<(uint(aR)%32)
	b9 = Fn5626(m, c, aS+16, b8, aT)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		X = b
		Y = aR
		goto h
	}
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(K+s<<(uint(aU)%32)))) = r
	cb = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = N + cb<<(uint(aU)%32)
	cc = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cc + aW
	aX = s + aW
	goto k
H:
	base.MemoryCopy(m, aZ, l2, l3)
	goto I
J:
	a2 = a1
	u = 0
	k = x
U:
	ce = *(*int32)(unsafe.Add(a, uint32(N+u<<2)))
	if ce != 0 {
		goto V
	}
	U = a2
	F = k
W:
	bi = u + 1
	if bi < U {
		a2 = U
		u = bi
		k = F
		goto U
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if cN == 0 {
		W = F
		goto g
	}
	V = F
	goto K
V:
	cf = Fn11253(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	if 0 < q {
		goto X
	}
Y:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if cp == 0 {
		w = k
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cq - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		w = k
		goto c
	}
	bg = k
	bh = b + 24
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(bh)))
	Fn11795(m, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	w = bg
c:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cM
	F = w
	goto W
aa:
	E = u << 4
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = E + cr
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cs == 1 {
		goto ab
	}
	cB = Fn10029(m, bb, b - -64, b+48, 1, b+24)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
l:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if cE == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cF - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11795(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
m:
	T = cD + k
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if cI == 0 {
		w = T
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cJ = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		w = T
		goto c
	}
	bg = T
	bh = b + 48
	goto Z
X:
	O = 0
	P = L
	Q = K
	a3 = q
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if u == ch {
		goto ad
	}
	S = O
ae:
	a7 = 4
	a8 = a3 - 1
	if a8 != 0 {
		O = S
		P = P + a7
		Q = Q + a7
		a3 = a8
		goto ac
	}
	if S != 0 {
		goto aa
	}
	goto Y
ad:
	D = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = *(*int32)(unsafe.Add(a, uint32(D)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ci != 10 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	ck = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	if a6&65280 == 0 {
		goto n
	}
	R = a5
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cl + 1
n:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cn = Fn11300(m, cm, b+48)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	S = O + 1
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	cj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	if a4&65280 != 0 {
		R = v
		goto ag
	}
	goto n
ab:
	Fn5628(m, bb, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cv = Fn10029(m, cu+E, b - -64, b+48, 1, b+24)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn5629(m, 9076829, b+24, cx+E)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn5631(m, cz+E, b+48, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn6145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a6, b, a7, a8, a9, I, f, ag, ba, bb, ah, bc, ai, j, aj, bd int32
	var be, J, K, bf, ak, L, al, t, u, bg, am, bh, bi, an, N, ao int32
	var O, v, w, bj, bk, h, bl, bm, bn, P, p, bo, bp, bq, Q, ap int32
	var br, bs, aq, ar, bt, x, bu, bv, as, bw, at, bx, by, au, bz, k int32
	var av, bA, bB, R, S, bC, aw, T, ax, y, z, bD, ay, bE, bF, az int32
	var U, aA, V, W, i, bG, bH, bI, X, q, bJ, aB, bK, bL, Y, aC int32
	var bM, bN, aD, aE, A, bO, bP, aF, Z, aG, B, aH, C, r, bQ, o int32
	var e, bR, aI, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, aJ, b2 int32
	var b3, b4, aK, b5, aL, D, c, b6, aM, b7, aa, ab, aN, aO, aP, E int32
	var aQ, F, aR, aS, ac, b8, b9, aT, l, aU, ca, cb, cc, cd, ce, cf int32
	var cg, aV, G, ch, ci, d, cj, aW, ck, cl, cm, cn, ad, s, co, cp int32
	var cq, ae, aX, cr, cs, aY, aZ, ct, H, cu, cv, a0, cw, cx, a1, cy int32
	var a2, af, cz, cA, a3, n, a4, a5, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ int32
	_, _, _, _, _, _, _, _, _ = bd, bm, bA, bH, bY, ce, cm, cD, cI
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 76
	a8 = Fn9560(m, a7, 9051863, b - -64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == -1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if f == 0 {
		goto p
	}
	ai = f + 88
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aj == 0 {
		goto q
	}
	J = aj
r:
	K = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K+(bf|J)<<2)))
	if ak == -1 {
		goto s
	}
	L = ak + K
	al = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if al == j {
		O = L
		goto g
	}
	t = L
	u = al
t:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bg != J {
		goto c
	}
	if u == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if am != bh {
		goto c
	}
	bi = Fn27942(m, u+16, j+16, am)
	a = m.M
	if bi == 0 {
		O = t
		goto g
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if an == -1 {
		goto u
	}
	N = an + K
	ao = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ao != j {
		t = N
		u = ao
		goto t
	}
	O = N
g:
	v = O
h:
	if v == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bj&4 != 0 {
		goto v
	}
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bl = *(*int32)(unsafe.Add(a, _consts[61]))
	bm = Fn9569(m, l1, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn9459(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bp&64 == 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	Q = 6
	*(*int32)(unsafe.Add(a, uint32(P-8))) = Q
	*(*int32)(unsafe.Add(a, uint32(P-12))) = f
	*(*int32)(unsafe.Add(a, uint32(P-16))) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = h
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if br&64 != 0 {
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
	aq = 262
A:
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+20))
	x = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+48)) = x
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bu&64 != 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bv + 1
	as = 262
C:
	*(*int32)(unsafe.Add(a, uint32(ar)+56)) = as
b:
	m.G0 = b + 80
	return
a:
	return
p:
	ag = *(*int32)(unsafe.Add(a, _consts[62]))
	if ag != 0 {
		goto D
	}
E:
	ah = 0
	Fn11869(m, ah, 8491073, ah)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
D:
	ba = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bb = *(*int32)(unsafe.Add(a, _consts[63]))
	if ba == bb {
		goto b
	}
	goto E
i:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(I-24))))
	if bw == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(I-32)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)+20))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	au = m.T0[by].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if av == 0 {
		goto F
	}
	R = av
G:
	S = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(S+(bC|R)<<2)))
	if aw == -1 {
		goto H
	}
	T = aw + S
	ax = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if ax == k {
		V = T
		goto k
	}
	y = T
	z = ax
I:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bD != R {
		goto d
	}
	if z == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ay != bE {
		goto d
	}
	bF = Fn27942(m, z+16, k+16, ay)
	a = m.M
	if bF == 0 {
		V = y
		goto k
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if az == -1 {
		goto J
	}
	U = az + S
	aA = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aA != k {
		y = U
		z = aA
		goto I
	}
	V = U
k:
	W = V
l:
	if W == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = *(*int32)(unsafe.Add(a, _consts[61]))
	bH = Fn9569(m, l1, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = Fn9459(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bK&64 == aB {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	Y = 6
	*(*int32)(unsafe.Add(a, uint32(X-8))) = Y
	*(*int32)(unsafe.Add(a, uint32(X-12))) = f
	*(*int32)(unsafe.Add(a, uint32(X-16))) = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = i
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bM&64 != 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bN + 1
	aD = 262
N:
	*(*int32)(unsafe.Add(a, uint32(aC)+40)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+48)) = A
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if bO&64 != 0 {
		goto O
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bP + 1
	aF = 262
P:
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = aF
	goto b
q:
	bd = Fn11765(m, j)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = be
	goto r
s:
	v = 0
	goto h
u:
	v = 0
	goto h
v:
	bk = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bk != f {
		goto i
	}
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + 1
	goto y
z:
	aq = Q
	goto A
B:
	as = Q
	goto C
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if uint32(aG) < 2 {
		goto e
	}
	B = Z + 16
	aH = B + aG
	C = B
Q:
	if uint32(aH-2) < uint32(C) {
		goto e
	}
	r = Fn27941(m, C, 58, aH-1-C)
	a = m.M
	if r == 0 {
		goto e
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bQ != 58 {
		C = r + 1
		goto Q
	}
	o = r - B
	e = Fn9485(m, o&-8+24)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aI = e + 16
	if o != 0 {
		goto R
	}
S:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aI))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	g = Fn10037(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if g == 0 {
		goto T
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b3&64 != 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto m
	}
	Fn9438(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
m:
	aL = 2
	D = r + aL
	c = bU - o - aL
	if g == f {
		goto n
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if b6&1 != 0 {
		goto U
	}
	aP = f
V:
	E = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = base.B2i32(E == g)
	if E == g {
		F = aQ
		goto f
	}
	if E != 0 {
		aP = E
		goto V
	}
	F = aQ
f:
	aR = F
W:
	if aR != 0 {
		goto n
	}
	aS = c & -8
	ac = aS + 24
	if 32769 <= uint32(ac) {
		goto X
	}
	aT = b - (aS+39)&-16
	m.G0 = aT
	l = aT
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aU = l + 16
	if c != 0 {
		goto Z
	}
aa:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aU))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	cd = *(*int32)(unsafe.Add(a, _consts[63]))
	ce = Fn10001(m, cd, -1, 9034646, b+48)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if uint32(ac) < 32769 {
		goto b
	}
	Fn9438(m, l)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
F:
	bA = Fn11765(m, k)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	R = bB
	goto G
H:
	W = 0
	goto l
J:
	W = 0
	goto l
K:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bL + 1
	goto L
M:
	aD = Y
	goto N
O:
	aF = Y
	goto P
e:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	cH = *(*int32)(unsafe.Add(a, _consts[63]))
	cI = Fn10001(m, cH, 0, 8440368, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
R:
	base.MemoryCopy(m, aI, B, o)
	goto S
T:
	bW = *(*int32)(unsafe.Add(a, _consts[62]))
	if bW == 0 {
		goto ab
	}
ac:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b0&64 != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	bX = *(*int32)(unsafe.Add(a, _consts[63]))
	bY = Fn10001(m, bX, -1, 8440587, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ac
n:
	aV = Fn11250(m, g+88, D, c)
	a = m.M
	if aV == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if ch&4 != 0 {
		goto ad
	}
ae:
	d = Fn9485(m, c&-8+24)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aW = d + 16
	if c != 0 {
		goto af
	}
ag:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aW))) = uint8(ck)
	cl = *(*int32)(unsafe.Add(a, _consts[61]))
	cm = Fn9569(m, l1, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Fn9459(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cp&64 == 0 {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	ae = 6
	*(*int32)(unsafe.Add(a, uint32(ad-8))) = ae
	*(*int32)(unsafe.Add(a, uint32(ad-12))) = g
	*(*int32)(unsafe.Add(a, uint32(ad-16))) = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aX)+32)) = d
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cr&64 != 0 {
		goto aj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cs + 1
	aY = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(aX)+40)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+20))
	H = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+48)) = H
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if cu&64 != 0 {
		goto al
	}
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cv + 1
	a0 = 262
am:
	*(*int32)(unsafe.Add(a, uint32(aZ)+56)) = a0
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cw&64 != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = cx - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
U:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if aM == 0 {
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aa = b7
	ab = aM - 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	aO = base.B2i32(aN == g)
	if aN == g {
		F = aO
		goto f
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab - 1
		goto ao
	}
	F = aO
	goto f
an:
	aR = 0
	goto W
X:
	b8 = Fn9485(m, ac)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	l = b8
	goto Y
Z:
	base.MemoryCopy(m, aU, D, c)
	goto aa
o:
	a2 = c & -8
	af = a2 + 24
	if 32769 <= uint32(af) {
		goto ap
	}
	a3 = b - (a2+39)&-16
	m.G0 = a3
	n = a3
aq:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	a4 = n + 16
	if c != 0 {
		goto ar
	}
as:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+a4))) = uint8(a5)
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	cC = *(*int32)(unsafe.Add(a, _consts[63]))
	cD = Fn10001(m, cC, a5, 8440368, b+32)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if uint32(af) < 32769 {
		goto b
	}
	Fn9438(m, n)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ci != g {
		goto o
	}
	goto ae
af:
	base.MemoryCopy(m, aW, D, c)
	goto ag
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
	goto ai
aj:
	aY = ae
	goto ak
al:
	a0 = ae
	goto am
ap:
	cz = Fn9485(m, af)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	n = cz
	goto aq
ar:
	base.MemoryCopy(m, a4, D, c)
	goto as
}
func Fn7387(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, a9, b, s, ac, ba, E, bb, ad, ae, bc, af, F, ag, bd, be int32
	var ah, O, bf, bg, ai, bh, bi, bj, P, G, aj, ak, al, am, an, bk int32
	var t, u, v, w, bl, x, i, ao, ap, bm, bn, H, bo, y, bp, bq int32
	var br, Q, aq, bs, bt, I, bu, z, bv, bw, bx, J, ar, R, S, T int32
	var as, by, bz, k, l, o, bA, bB, at, bC, au, av, aw, ax, A, K int32
	var bD, bE, ay, bF, az, bG, aA, bH, aB, bI, aC, bJ, bK, U, bL, aD int32
	var bM, aE, bN, aF, bO, aG, bP, bQ, B, C, e, c, aH, bR, V, bS int32
	var bT, bU, aI, aJ, aK, aL, aM, aN, aO, aP, f, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, p, aY, n, L, aZ, a0, N, a1, a2, a3, a4, bV, bW int32
	var bX, D, a5, W, q, bY, bZ, b0, b1, b2, g, a6, X, r, b3, b4 int32
	var b5, b6, b7, j, a7, Y, Z, b8, b9, ca, cb, cc, d, aa, ab, a8 int32
	_, _, _ = b1, b6, cb
	h = 0
	a9 = m.G0
	b = a9 - 65568
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 268435456
	base.MemoryFill(m, b+28, h, int32(65536))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-6) <= 4294967290 {
		goto v
	}
	E = l0 + 48
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bb != 6 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af != 0 {
		F = af
		goto l
	}
	ah = 0
x:
	if s == 1 {
		goto y
	}
	O = l0 - -64
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bf == 4 {
		goto z
	}
	ai = 2
	bh = Fn9548(m, O, b+65564, ai)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto m
	}
	t = 9
	u = O
	v = 0
	w = ai
g:
	Fn9525(m, t, w, 0, v, u)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
d:
	m.G0 = b + 65568
	return
h:
	bA = Fn11253(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	if k != 0 {
		goto A
	}
	at = 13
B:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if bC == 268435456 {
		goto C
	}
	au = 0
D:
	if l != 0 {
		goto E
	}
	av = au
F:
	aw = 0
	ax = b + 40
	A = 1
	K = av
G:
	switch K + 1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	case 8:
		goto P
	case 9:
		goto Q
	case 10:
		goto R
	case 11:
		goto S
	case 12:
		goto T
	case 13:
		goto U
	case 14:
		aa = 0
		ab = K
		goto k
	default:
		e = 255
		c = K
	}
c:
	aH = Fn12071(m, ah+16, e, b+28)
	a = m.M
	if aH < 0 {
		goto V
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = 65535
	aK = aI & aJ
	aL = 8
	aM = (aK<<(uint(aL)%32) | int32(uint32(aK)>>(uint(aL)%32))) & aJ
	aN = int32(uint32(aI) >> 16)
	aO = 8
	aP = (aN<<(uint(aO)%32) | int32(uint32(aN)>>(uint(aO)%32))) & 65535
	f = b + 28 + aH
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = 65535
	aS = aQ & aR
	aT = 8
	aU = (aS<<(uint(aT)%32) | int32(uint32(aS)>>(uint(aT)%32))) & aR
	aV = int32(uint32(aQ) >> 16)
	aW = 8
	aX = (aV<<(uint(aW)%32) | int32(uint32(aV)>>(uint(aW)%32))) & 65535
	if aM == 0 {
		D = ax
		goto n
	}
	p = ax
	aY = aM + 1
W:
	if uint32(f) <= uint32(p) {
		goto o
	}
	n = p
X:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if L == 0 {
		goto Y
	}
	if 192 <= uint32(L) {
		goto Z
	}
	if f-n <= L {
		goto o
	}
	a0 = n + L + 1
	if uint32(a0) < uint32(f) {
		n = a0
		goto X
	}
o:
	N = -1
p:
	if 0 <= N {
		goto aa
	}
	a4 = 0
	Fn8924(m, a4, 2, 8897447, a4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
ab:
	if 4294901760 < uint32(ar-65536) {
		k = J
		l = 1
		o = Q
		goto h
	}
	Fn9533(m, 2, 8779764, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
q:
	as = 0
	if R == 268435456 {
		k = S
		l = as
		o = T
		goto h
	}
	if R&-251721780 == 0 {
		k = S
		l = as
		o = T
		goto h
	}
	Fn9533(m, 2, 8470109, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
e:
	ao = l0 + 80
	ap = Fn11253(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bn == 10 {
		goto ac
	}
	y = ao
ad:
	Fn11797(m, y)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	Q = y
ae:
	if i == 0 {
		goto af
	}
	aq = Fn11253(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bt == 10 {
		goto ag
	}
	z = i
ah:
	Fn11797(m, z)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	J = z
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if x != 0 {
		goto ab
	}
	R = ar
	S = J
	T = Q
	goto q
ai:
	x = base.B2i32(an != 0)
	i = G
	goto e
v:
	ac = 1
	Fn9524(m, ac, 5)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		t = ac
		u = h
		v = h
		w = h
		goto g
	}
a:
	return
l:
	ag = 16
	bd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	be = Fn27955(m, F+ag)
	a = m.M
	if bd == be {
		ah = F
		goto x
	}
	t = 9
	u = E
	v = ag
	w = 1
	goto g
w:
	ad = 1
	ae = Fn9542(m, E, ad)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ae != 0 {
		F = ae
		goto l
	}
	t = 9
	u = E
	v = 16
	w = ad
	goto g
y:
	k = h
	l = 0
	o = h
	goto h
m:
	if uint32(s) <= 2 {
		goto aj
	}
	P = 0
	if s == 3 {
		x = P
		i = h
		goto e
	}
	G = l0 + 96
	if s != 5 {
		x = P
		i = G
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aj == 3 {
		goto ak
	}
	ak = 2
	if aj == ak {
		x = P
		i = G
		goto e
	}
	al = 5
	am = l0 + 112
	an = Fn9545(m, am, al)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if an != 2 {
		goto ai
	}
	t = 9
	u = am
	v = ak
	w = al
	goto g
z:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bg
	goto m
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	R = bj
	S = h
	T = h
	goto q
ak:
	x = 1
	i = G
	goto e
al:
	bq = Fn9640(m, H, ap)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto d
	}
	Q = H + 8
	goto ae
ac:
	H = *(*int32)(unsafe.Add(a, uint32(ao)))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if bo != 0 {
		goto al
	}
	y = H + 8
	goto ad
af:
	J = 0
	goto r
am:
	bw = Fn9640(m, I, aq)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == -1 {
		goto d
	}
	J = I + 8
	goto r
ag:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if bu != 0 {
		goto am
	}
	z = I + 8
	goto ah
A:
	at = 15
	goto B
C:
	au = 14
	goto D
E:
	av = -1
	goto F
k:
	a8 = ab + 1
	if a8 < at {
		A = aa
		K = a8
		goto G
	}
	goto d
b:
	aa = A
	ab = d
	goto k
i:
	if B == 0 {
		d = C
		goto b
	}
	e = B
	c = C
	goto c
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	B = bQ
	C = 12
	goto i
U:
	aG = 12
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))))
	if bP&32 == 0 {
		d = aG
		goto b
	}
	e = 257
	c = aG
	goto c
T:
	aF = 11
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))))
	if bO&1 == 0 {
		d = aF
		goto b
	}
	e = 38
	c = aF
	goto c
S:
	aE = 10
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))))
	if bN&4 == 0 {
		d = aE
		goto b
	}
	e = 35
	c = aE
	goto c
R:
	aD = 9
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))))
	if bM&2 == 0 {
		d = aD
		goto b
	}
	e = 33
	c = aD
	goto c
Q:
	U = 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))))
	if bL&U == 0 {
		d = U
		goto b
	}
	e = 28
	c = U
	goto c
P:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	B = int32(uint32(bK)>>11) & 16
	C = 7
	goto i
O:
	aC = 6
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))))
	if bJ&64 == 0 {
		d = aC
		goto b
	}
	e = 15
	c = aC
	goto c
N:
	aB = 5
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))))
	if bI&16 == 0 {
		d = aB
		goto b
	}
	e = 13
	c = aB
	goto c
M:
	aA = 4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))))
	if bH&8 == 0 {
		d = aA
		goto b
	}
	e = 12
	c = aA
	goto c
L:
	az = 3
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))))
	if bG&32 == 0 {
		d = az
		goto b
	}
	e = 6
	c = az
	goto c
K:
	ay = 2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))))
	if bF&16 == 0 {
		d = ay
		goto b
	}
	e = 5
	c = ay
	goto c
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	B = bE & 2
	C = 1
	goto i
I:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	B = bD & 1
	C = 0
	goto i
V:
	bR = *(*int32)(unsafe.Add(a, _consts[67]))
	switch bR - 1 {
	case 0, 3:
		aa = A
		ab = c
		goto k
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	V = 8922592
s:
	Fn8924(m, 0, 2, V, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
an:
	V = 9222811
	goto s
ao:
	V = 9222846
	goto s
n:
	if aP == 0 {
		g = D
		goto j
	}
	if uint32(f) <= uint32(D) {
		g = D
		goto j
	}
	a5 = D
	W = aP - 1
ap:
	q = Fn7388(m, a5, f, b+28, e, A, l, b+8)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bZ == 0 {
		goto t
	}
	if A == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = Fn11300(m, b0, b+8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
t:
	if W == 0 {
		g = q
		goto j
	}
	if q == 0 {
		g = q
		goto j
	}
	if uint32(q) < uint32(f) {
		a5 = q
		W = W - 1
		goto ap
	}
	g = q
j:
	if base.B2i32(k|o != aw) == 0 {
		d = c
		goto b
	}
	if aU == 0 {
		j = g
		goto f
	}
	if g == 0 {
		j = g
		goto f
	}
	if uint32(f) <= uint32(g) {
		j = g
		goto f
	}
	a6 = g
	X = aU
aq:
	r = Fn7388(m, a6, f, b+28, 255, base.B2i32(o != aw), l, b+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if b4 != 0 {
		goto ar
	}
as:
	if uint32(X) < 2 {
		j = r
		goto f
	}
	if r == 0 {
		j = r
		goto f
	}
	if uint32(r) < uint32(f) {
		a6 = r
		X = X - 1
		goto aq
	}
	j = r
f:
	if k == 0 {
		d = c
		goto b
	}
	if aX == 0 {
		d = c
		goto b
	}
	if j == 0 {
		d = c
		goto b
	}
	if uint32(f) <= uint32(j) {
		d = c
		goto b
	}
	a7 = j
	Y = aX
at:
	Z = Fn7388(m, a7, f, b+28, 255, 1, l, b+8)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if b9 != 0 {
		goto au
	}
u:
	if uint32(Y) < 2 {
		d = c
		goto b
	}
	if Z == 0 {
		d = c
		goto b
	}
	if uint32(Z) < uint32(f) {
		a7 = Z
		Y = Y - 1
		goto at
	}
	d = c
	goto b
Y:
	N = n - p + 1
	goto p
Z:
	if uint32(f) <= uint32(n+1) {
		goto av
	}
	aZ = n - p + 2
aw:
	N = aZ
	goto p
av:
	aZ = -1
	goto aw
aa:
	a1 = p + N + 4
	a2 = 1
	a3 = aY - a2
	if a2 < a3 {
		p = a1
		aY = a3
		goto W
	}
	D = a1
	goto n
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	b6 = Fn11300(m, b5, b+8)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto as
au:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = Fn11300(m, ca, b+8)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn7490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, bv, x, bw, bx, aK, aL, by, p, bz, bA, V, bB, bC, bD int32
	var bE, h, aM, as, aN, at, F, G, au, bF, bG, aO, aP, aQ, W, X int32
	var bH, bI, bJ, aR, av, aS, aw, H, I, ax, bK, bL, aT, aU, aV, Y int32
	var Z, bM, bN, bO, aW, ay, aX, az, J, K, aA, bP, bQ, aY, aZ, a0 int32
	var aa, ab, bR, bS, bT, ac, a1, a2, aB, L, N, aC, bU, bV, a3, a4 int32
	var a5, ad, ae, bW, bX, bY, a6, af, bZ, g, b0, b1, b2, b3, ag, aD int32
	var ah, b4, b5, a7, b6, y, ai, b7, O, b8, P, a8, b9, ca, a9, cb int32
	var q, k, aj, cc, cd, ce, cf, ak, ba, al, aE, aF, cg, ch, ci, l int32
	var z, r, cj, ck, cl, cm, e, cn, co, cp, cq, bb, cr, cs, ct, cu int32
	var cv, s, aG, am, cw, cx, bc, cy, A, an, cz, Q, cA, R, bd, cB int32
	var cC, be, cD, n, t, ao, cE, cF, cG, cH, aH, bf, bg, B, bh, cI int32
	var cJ, aI, bi, cK, cL, bj, S, cM, cN, cO, i, u, C, v, cP, cQ int32
	var cR, cS, b, cT, cU, cV, cW, bk, cX, bl, ap, cY, cZ, bm, c0, D int32
	var aq, c1, T, c2, U, bn, c3, c4, bo, c5, o, j, c6, c7, c8, c9 int32
	var d, da, db, dc, dd, bp, de, df, dg, dh, ar, di, dj, bq, w, dk int32
	var dl, dm, E int32
	var br, bs, bt, aJ, bu int64
	c = l2
	f = 0
	bv = m.G0
	x = bv - 16
	m.G0 = x
	if l1 == f {
		goto n
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bw == 7 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = l0
	Fn8924(m, 0, 2, 8600638, x)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	E = f
c:
	m.G0 = x + 16
	return E
n:
	aK = 46
	aL = Fn27947(m, l0, aK)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if by == aK {
		goto u
	}
	p = 0
v:
	if p == 0 {
		E = f
		goto c
	}
	bz = Fn9151(m, l1, x+12)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == -1 {
		E = f
		goto c
	}
	V = p + 1
	if c != 0 {
		goto w
	}
	bD = Fn9469(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	h = bD
x:
	aM = 8864573
	as = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aN == as {
		W = aM
		X = as
		goto i
	}
	at = p + 2
	F = aM
	G = aN
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if au == 0 {
		goto z
	}
	if G == au {
		goto o
	}
	bF = Fn27806(m, G)
	a = m.M
	bG = Fn27806(m, au)
	a = m.M
	if bF == bG {
		goto o
	}
	W = F
	X = G
i:
	bH = Fn27806(m, X)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bJ = Fn27806(m, bI)
	a = m.M
	if bH-bJ == 0 {
		af = 1
		goto j
	}
	aR = 8865205
	av = 0
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aS == av {
		Y = aR
		Z = av
		goto k
	}
	aw = p + 2
	H = aR
	I = aS
A:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ax == 0 {
		goto B
	}
	if I == ax {
		goto p
	}
	bK = Fn27806(m, I)
	a = m.M
	bL = Fn27806(m, ax)
	a = m.M
	if bK == bL {
		goto p
	}
	Y = H
	Z = I
k:
	bM = Fn27806(m, Z)
	a = m.M
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bO = Fn27806(m, bN)
	a = m.M
	if bM-bO == 0 {
		af = 2
		goto j
	}
	aW = 8864549
	ay = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aX == ay {
		aa = aW
		ab = ay
		goto l
	}
	az = p + 2
	J = aW
	K = aX
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aA == 0 {
		goto D
	}
	if K == aA {
		goto q
	}
	bP = Fn27806(m, K)
	a = m.M
	bQ = Fn27806(m, aA)
	a = m.M
	if bP == bQ {
		goto q
	}
	aa = J
	ab = K
l:
	bR = Fn27806(m, ab)
	a = m.M
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bT = Fn27806(m, bS)
	a = m.M
	if bR-bT == 0 {
		af = 3
		goto j
	}
	ac = 0
	a1 = 8865181
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a2 == ac {
		ad = a1
		ae = ac
		goto m
	}
	aB = p + 2
	L = a1
	N = a2
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aC == 0 {
		goto F
	}
	if N == aC {
		goto r
	}
	bU = Fn27806(m, N)
	a = m.M
	bV = Fn27806(m, aC)
	a = m.M
	if bU == bV {
		goto r
	}
	ad = L
	ae = N
m:
	bW = Fn27806(m, ae)
	a = m.M
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bY = Fn27806(m, bX)
	a = m.M
	if bW-bY != 0 {
		goto G
	}
	a6 = 4
H:
	af = a6
j:
	if l1 != 0 {
		goto I
	}
	g = 0
J:
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(c)
	if c != 0 {
		goto K
	}
	b2 = Fn9494(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ag = b2
L:
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ag
	switch af - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	default:
		ar = ag
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if ar != 0 {
		goto R
	}
	if c == 0 {
		goto s
	}
S:
	Fn27978(m, h)
	a = m.M
	E = 0
	goto c
a:
	return 0
u:
	p = aL
	goto v
w:
	bB = Fn9436(m, 144)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	h = bB
	goto x
T:
	W = aP
	X = as
	goto i
z:
	W = F
	X = G
	goto i
o:
	aO = 1
	aP = F + aO
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if aQ != 0 {
		at = at + aO
		F = aP
		G = aQ
		goto y
	}
	goto T
U:
	Y = aU
	Z = av
	goto k
B:
	Y = H
	Z = I
	goto k
p:
	aT = 1
	aU = H + aT
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if aV != 0 {
		aw = aw + aT
		H = aU
		I = aV
		goto A
	}
	goto U
V:
	aa = aZ
	ab = ay
	goto l
D:
	aa = J
	ab = K
	goto l
q:
	aY = 1
	aZ = J + aY
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if a0 != 0 {
		az = az + aY
		J = aZ
		K = a0
		goto C
	}
	goto V
W:
	ad = a4
	ae = ac
	goto m
F:
	ad = L
	ae = N
	goto m
r:
	a3 = 1
	a4 = L + a3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if a5 != 0 {
		aB = aB + a3
		L = a4
		N = a5
		goto E
	}
	goto W
G:
	a6 = ac
	goto H
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = bZ
	goto J
K:
	b0 = Fn9515(m, l0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ag = b0
	goto L
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	dk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dl = Fn9150(m, 22920116, h, c, 1, dk)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	E = dl
	goto c
X:
	bq = e + 20
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(bq))) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = bu
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(c)
	w = e
	goto b
Y:
	Fn9438(m, i)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if b == 0 {
		goto t
	}
	if c != 0 {
		goto Z
	}
	Fn9438(m, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
t:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = dh
	goto Q
P:
	if g == 0 {
		o = ag
		j = f
		goto d
	}
	ap = Fn11250(m, g, 8521577, 16)
	a = m.M
	if ap == 0 {
		goto aa
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if cY == 6 {
		goto ab
	}
	bm = Fn11646(m, ap)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	D = bm
	aq = bm
ac:
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	T = Fn9485(m, c1+1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bn = U + 1
	if bn != 0 {
		goto ad
	}
ae:
	if D == 0 {
		o = U
		j = T
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if c3&64 != 0 {
		o = U
		j = T
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(D)))
	bo = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		o = U
		j = T
		goto d
	}
	Fn9438(m, D)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	o = U
	j = T
d:
	if c != 0 {
		goto af
	}
	c8 = Fn9462(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = c8
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6241
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 6242
	*(*int32)(unsafe.Add(a, uint32(d))) = 6243
	if j != 0 {
		goto ah
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(c)
	w = d
	goto b
O:
	aG = 0
	if g == aG {
		goto ai
	}
	am = Fn11250(m, g, 8521577, 16)
	a = m.M
	if am == 0 {
		goto aj
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if cw == 6 {
		goto ak
	}
	bc = Fn11646(m, am)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	A = bc
	an = bc
al:
	cz = *(*int32)(unsafe.Add(a, uint32(an)+12))
	Q = Fn9485(m, cz+1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bd = R + 1
	if bd != 0 {
		goto am
	}
an:
	if A == 0 {
		n = Q
		t = R
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cB&64 != 0 {
		n = Q
		t = R
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	be = cC - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		n = Q
		t = R
		goto e
	}
	Fn9438(m, A)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	n = Q
	t = R
e:
	ao = Fn11250(m, g, 8735271, 11)
	a = m.M
	if ao != 0 {
		goto ao
	}
	B = aG
ap:
	bh = Fn11250(m, g, 8400109, 6)
	a = m.M
	if bh != 0 {
		goto aq
	}
	aI = 0
ar:
	bi = Fn11250(m, g, 8438257, 18)
	a = m.M
	if bi != 0 {
		goto as
	}
	S = aI
at:
	if uint32(B) <= 3 {
		goto au
	}
	if n != 0 {
		i = n
		u = B
		C = S
		v = t
		goto f
	}
	cN = Fn9494(m, 9350794)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	i = cN
	u = B
	C = S
	v = 2
f:
	if c != 0 {
		goto av
	}
	cR = Fn9462(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	b = cR
aw:
	if i != 0 {
		goto ax
	}
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6239
	*(*int32)(unsafe.Add(a, uint32(b))) = 6240
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(c)
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	w = b
	goto b
N:
	if c != 0 {
		goto ay
	}
	cu = Fn9460(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	s = cu
az:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 6235
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 6236
	*(*int32)(unsafe.Add(a, uint32(s))) = 6237
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = br
	w = s
	goto b
M:
	aD = 0
	if g == aD {
		goto aA
	}
	ah = Fn11250(m, g, 8521577, 16)
	a = m.M
	if ah == 0 {
		q = f
		k = f
		goto g
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if b4 == 6 {
		goto aB
	}
	a7 = Fn11646(m, ah)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	y = a7
	ai = a7
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	O = Fn9485(m, b7+1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	a8 = P + 1
	if a8 != 0 {
		goto aD
	}
aE:
	if y == 0 {
		q = P
		k = O
		goto g
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if b9&64 != 0 {
		q = P
		k = O
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	a9 = ca - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		q = P
		k = O
		goto g
	}
	Fn9438(m, y)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	q = P
	k = O
g:
	aj = Fn11250(m, g, 8735271, 11)
	a = m.M
	if aj != 0 {
		goto aF
	}
	aE = aD
aG:
	aF = 0
	if k == aF {
		l = aF
		z = aE
		r = q
		goto h
	}
	Fn9438(m, k)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	l = aF
	z = aE
	r = q
h:
	if c != 0 {
		goto aH
	}
	cl = Fn9461(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	e = cl
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 6232
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 6233
	*(*int32)(unsafe.Add(a, uint32(e))) = 6234
	if l == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	if c != 0 {
		goto aJ
	}
	cp = Fn9495(m, l, r)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bb = cp
aK:
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bb
	Fn9438(m, l)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	w = e
	goto b
aA:
	l = 0
	z = aD
	r = f
	goto h
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	y = f
	ai = b5
	goto aC
aD:
	base.MemoryCopy(m, O, ai+16, a8)
	goto aE
aL:
	if k != 0 {
		goto aM
	}
	ch = Fn9494(m, 9350794)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	l = ch
	z = al
	r = 2
	goto h
aF:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if cc == 4 {
		goto aN
	}
	ce = Fn11633(m, aj, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ak = ce
aO:
	ba = 0
	if ba < ak {
		goto aP
	}
	al = ba
aQ:
	if 3 < ak {
		goto aL
	}
	aE = al
	goto aG
aN:
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = cd
	goto aO
aP:
	al = ak
	goto aQ
aM:
	l = k
	z = al
	r = q
	goto h
aH:
	cj = Fn9436(m, 40)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	e = cj
	goto aI
aJ:
	cn = Fn9496(m, l, r)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bb = cn
	goto aK
ay:
	cs = Fn9436(m, 28)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	s = cs
	goto az
ai:
	i = 0
	u = aG
	C = f
	v = f
	goto f
aj:
	n = 0
	t = f
	goto e
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	A = f
	an = cx
	goto al
am:
	base.MemoryCopy(m, Q, an+16, bd)
	goto an
ao:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if cE == 4 {
		goto aR
	}
	cG = Fn11633(m, ao, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aH = cG
aS:
	bf = 0
	if bf < aH {
		goto aT
	}
	bg = bf
aU:
	B = bg
	goto ap
aR:
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	aH = cF
	goto aS
aT:
	bg = aH
	goto aU
aq:
	cI = Fn11659(m, bh)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aI = cI
	goto ar
as:
	cK = Fn11659(m, bi)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto aV
	}
	bj = 0
aW:
	S = bj | aI
	goto at
aV:
	bj = 2
	goto aW
au:
	if n == 0 {
		goto aX
	}
	Fn9438(m, n)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	i = 0
	u = B
	C = S
	v = t
	goto f
aX:
	i = 0
	u = B
	C = S
	v = t
	goto f
av:
	cP = Fn9436(m, 48)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	b = cP
	goto aw
ax:
	if uint32(u) < 4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6239
	*(*int32)(unsafe.Add(a, uint32(b))) = 6240
	if c != 0 {
		goto aY
	}
	cV = Fn9495(m, i, v)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bk = cV
aZ:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	Fn9438(m, i)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	w = b
	goto b
aY:
	cT = Fn9496(m, i, v)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bk = cT
	goto aZ
aa:
	o = 0
	j = f
	goto d
ab:
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	D = 0
	aq = cZ
	goto ac
ad:
	base.MemoryCopy(m, T, aq+16, bn)
	goto ae
af:
	c6 = Fn9436(m, 44)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	d = c6
	goto ag
ah:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bt
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = bt
	if c != 0 {
		goto a0
	}
	dc = Fn9495(m, j, o)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bp = dc
a1:
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	Fn9438(m, j)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	w = d
	goto b
a0:
	da = Fn9496(m, j, o)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bp = da
	goto a1
Z:
	Fn27978(m, b)
	a = m.M
	goto t
s:
	Fn9438(m, h)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	E = 0
	goto c
a2:
	Fn9438(m, ar)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto s
R:
	if c == 0 {
		goto a2
	}
	Fn27978(m, ar)
	a = m.M
	goto S
}
func Fn11668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aR, aS, K, U, L, V, aT, W, k, aU, aV, X, aW, aX, aY int32
	var aZ, a0, Y, a1, a2, z, a3, N, a4, u, A, f, Z, aa, ab, a5 int32
	var O, a6, v, a7, a8, a9, ba, bb, ac, bc, bd, ad, be, ae, bf, bg int32
	var af, bh, P, c, b, G, e, d, w, bi, bj, o, bk, ag, bl, ah int32
	var bm, ai, bn, aj, ak, bo, bp, al, am, bq, B, br, bs, p, bt, an int32
	var bu, ao, bv, ap, bw, aq, ar, bx, by, as, at, bz, Q, R, au, bA int32
	var av, bB, bC, bD, aw, bE, ax, bF, q, bG, bH, r, bI, ay, bJ, az int32
	var bK, aA, bL, aB, aC, bM, bN, aD, bO, C, bP, bQ, x, bR, bS, aE int32
	var aF, bT, bU, D, aG, bV, bW, aH, bX, h, bY, aI, bZ, s, b0, aJ int32
	var b1, aK, b2, aL, b3, aM, aN, b4, g, i, l, n, b5, aO, b6, S int32
	var E, F, b7, b8, aP, b9, H, I, y, T, ca, cb, aQ, cc, t, j int32
	var cd int32
	J = 0
	aR = m.G0
	m.G0 = aR - 32
	aS = m.G0
	if aS < J {
		goto B
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K != 6 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = l1
	A = J
	f = a4
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Z != 6 {
		goto D
	}
	O = l2
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = O
	c = f
	b = a6
	G = u
	e = A
	d = 0
q:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto F
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(-25-B) < uint32(w) {
		goto H
	}
	q = w + B
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l0 == G {
		goto I
	}
	h = Fn9485(m, q&-8+24)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	if w != 0 {
		goto J
	}
K:
	if l0 != l1 {
		g = h
		i = b
		l = d
		n = e
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bZ == 0 {
		g = h
		i = b
		l = d
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aK == 26 {
		goto M
	}
	aM = s
	aN = aK
N:
	if aN&-1008 != 0 {
		g = h
		i = b
		l = d
		n = e
		goto c
	}
	Fn11207(m, aM)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	g = h
	i = b
	l = d
	n = e
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b5 | R&bG&512
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	aO = g + 16
	if B != 0 {
		goto O
	}
P:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+q))) = uint8(b6)
	if n != 0 {
		E = i
		F = l
		goto j
	}
	H = i
	I = l
k:
	if I != 0 {
		y = H
		goto l
	}
	j = 0
b:
	cd = m.G0
	m.G0 = cd + 32
	return j
B:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = t
	goto b
Q:
	P = l2
	c = z
	b = z
	G = l2
	e = N
	d = 0
	goto q
C:
	if K != 10 {
		W = K
		k = l1
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = U + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if V != 6 {
		W = V
		k = L
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	u = L
	A = J
	f = aT
	goto i
r:
	if W != 8 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	X = *(*int32)(unsafe.Add(a, uint32(aV)+92))
	if X == 0 {
		goto s
	}
	aW = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		j = 0
		goto b
	}
m:
	z = Fn11641(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if z == 0 {
		goto R
	}
	N = 1
	if l0 != k {
		u = k
		A = N
		f = z
		goto i
	}
	if l2 == k {
		goto Q
	}
	u = k
	A = N
	f = z
	goto i
s:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aY != 8 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	if Y == 0 {
		goto m
	}
	a1 = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto m
	}
	j = 0
	goto b
a:
	return 0
R:
	if l0 == l1 {
		t = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = -1
	goto b
t:
	if A != 0 {
		goto u
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a7&64 != 0 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
u:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a9 != 8 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	if ac == 0 {
		goto n
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, u, v)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto n
	}
	j = 0
	goto b
D:
	if Z != 10 {
		v = l2
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = aa + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if a5 != 6 {
		v = ab
		goto t
	}
	O = ab
	goto E
n:
	ad = Fn11641(m, v)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ad != 0 {
		goto S
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bf&64 != 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	af = bg - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto v
	}
	Fn9438(m, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
v:
	if l0 == l1 {
		t = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = -1
	goto b
S:
	ae = 1
	P = v
	c = f
	b = ad
	G = u
	e = ae
	d = ae
	goto q
l:
	T = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ca&64 != 0 {
		t = T
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	aQ = cb - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		t = T
		goto d
	}
	Fn9438(m, y)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	t = T
	goto d
j:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if b7&64 != 0 {
		H = E
		I = F
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		H = E
		I = F
		goto k
	}
	Fn9438(m, c)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if F != 0 {
		y = E
		goto l
	}
	j = 0
	goto b
o:
	S = 0
	if e == S {
		t = S
		goto d
	}
	E = b
	F = S
	goto j
g:
	g = D
	i = D
	l = 0
	n = aG
	goto c
w:
	if e == 0 {
		H = b
		I = d
		goto k
	}
	E = b
	F = d
	goto j
F:
	if l0 == P {
		goto T
	}
U:
	if l0 != l1 {
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bj == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = bk - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag == 0 {
		goto V
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ah == 26 {
		goto W
	}
	aj = o
	ak = ah
X:
	if ak&-1008 != 0 {
		goto e
	}
	Fn11207(m, aj)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = bp & 64
	if d != 0 {
		goto Y
	}
	if al != 0 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto o
T:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bi == 6 {
		goto w
	}
	goto U
V:
	Fn11795(m, o)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto e
W:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if bm&2 == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = ai
	ak = bn
	goto X
Y:
	if al != 0 {
		goto aa
	}
	am = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	goto o
aa:
	am = 6
	goto ab
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto o
G:
	if l0 == G {
		goto ac
	}
ad:
	if l0 != l1 {
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bs == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	an = bt - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an == 0 {
		goto ae
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ao == 26 {
		goto af
	}
	aq = p
	ar = ao
ag:
	if ar&-1008 != 0 {
		goto f
	}
	Fn11207(m, aq)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = by & 64
	if as != 0 {
		goto ah
	}
	at = 262
ai:
	if e != 0 {
		Q = at
		goto x
	}
	if as != 0 {
		Q = 6
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
	Q = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	if d != 0 {
		y = b
		goto l
	}
	j = 0
	goto b
ac:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if br == 6 {
		goto w
	}
	goto ad
ae:
	Fn11795(m, p)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto f
af:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if bv&2 == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = ap
	ar = bw
	goto ag
ah:
	at = 6
	goto ai
H:
	au = 0
	if e&base.B2i32(R&64 == au) == au {
		goto y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bA - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto y
	}
	Fn9438(m, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
y:
	if d == 0 {
		goto p
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bC&64 != 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = bD - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		goto p
	}
	Fn9438(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
p:
	ax = 0
	Fn11869(m, ax, 8424226, ax)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l0 == l1 {
		t = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = -1
	goto b
I:
	if e != 0 {
		goto aj
	}
	aD = R
ak:
	if aD&64 != 0 {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO != 1 {
		goto z
	}
	C = Fn9490(m, c, 1, q, 24)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bQ & -513
	D = C
A:
	aG = 0
	if c != b {
		g = D
		i = b
		l = d
		n = aG
		goto c
	}
	if d == 0 {
		goto g
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bV&64 != 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = bW - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto g
	}
	Fn9438(m, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto g
z:
	x = Fn9485(m, q&-8+24)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = bS + 1
	if aE != 0 {
		goto al
	}
am:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bT&64 != 0 {
		D = x
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bU - 1
	D = x
	goto A
aj:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bH == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = bI - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay == 0 {
		goto an
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if az == 26 {
		goto ao
	}
	aB = r
	aC = az
ap:
	if aC&-1008 != 0 {
		goto h
	}
	Fn11207(m, aB)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = bN
	goto ak
an:
	Fn11795(m, r)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto h
ao:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if bK&2 == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = aA
	aC = bL
	goto ap
al:
	aF = 16
	base.MemoryCopy(m, x+aF, c+aF, aE)
	goto am
J:
	aI = 16
	base.MemoryCopy(m, h+aI, c+aI, w)
	goto K
L:
	Fn11795(m, s)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	g = h
	i = b
	l = d
	n = e
	goto c
M:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if b2&2 == 0 {
		g = h
		i = b
		l = d
		n = e
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = aL
	aN = b3
	goto N
O:
	base.MemoryCopy(m, aO+w, i+16, B)
	goto P
}
func Fn12382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, c, aN, aO, f, aP, aQ, aR, aS, aT, aU, aV, X, aW, aX int32
	var g, aY, aZ, a0, a1, w, Y, a2, a3, Z, a4, a5, aa, a6, a7, ab int32
	var a8, a9, ba, bb, x, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, ac, bq, br, bs, bt, bu, h, bv, q, bw, bx, by, bz int32
	var bA, bB, y, ad, bC, bD, ae, bE, bF, af, bG, bH, ag, bI, bJ, bK int32
	var bL, bM, bN, bO, z, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, ah, ai, b1, b2, aj, k, b3, A, B, C, ak, b4, al, l, D int32
	var am, E, F, G, H, an, b5, ao, n, b6, ap, b7, I, b8, aq, b9 int32
	var ca, d, cb, cc, cd, ce, cf, cg, ch, ci, r, cj, ck, cl, cm, J int32
	var cn, co, K, s, cp, ar, as, cq, cr, cs, at, ct, cu, cv, L, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, t, cO, cP, i, au, N, O, av, cQ, aw, u, o, cR, ax, P int32
	var Q, R, ay, az, S, aA, T, cS, cT, cU, cV, cW, cX, aB, cY, cZ int32
	var c0, c1, c2, aC, U, j, aD, p, V, c3, c4, aE, c5, W, aF, c6 int32
	var c7, aG, v, aH, aI, c8, c9, aJ, aK, da, e, db, dc, dd, aL, de int32
	var df int32
	_, _, _ = cU, c1, dc
	aM = m.G0
	b = aM - 128
	m.G0 = b
	c = Fn12400(m, l1, b+124)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if c == 0 {
		goto y
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if f == 0 {
		goto z
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bj != 120 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bk != 109 {
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bl != 108 {
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if bm != 110 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bn != 115 {
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bo != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bp != 0 {
		h = l2
		goto r
	}
	ac = Fn12255(m, l0, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ac != 0 {
		h = ac
		goto r
	}
	Fn12324(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bt = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[bt].(func(*base.Module, int32))(m, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
c:
	m.G0 = b + 128
	return
a:
	return
y:
	Fn12324(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aL == 0 {
		goto c
	}
	de = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[de].(func(*base.Module, int32))(m, aL)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto c
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = Fn12425(m, b9, ca, c, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if d == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cd == 0 {
		goto B
	}
	if l2 == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn12419(m, ci, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	if r == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
j:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cl == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cm == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if cn == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if co == 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	if cE != 0 {
		goto E
	}
F:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cH = Fn12568(m, l0+108, J, cG, d, l2)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cH & cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cK & -9
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto i
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aP != 120 {
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aQ != 109 {
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aR != 108 {
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aS != 110 {
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aT != 115 {
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aU != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV != 0 {
		g = l2
		goto s
	}
	X = Fn12255(m, l0, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if X != 0 {
		g = X
		goto s
	}
	Fn12324(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
s:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aY == 0 {
		goto t
	}
	aZ = Fn12494(m, g, b+120)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ < 0 {
		goto G
	}
H:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a3 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Z = 0
	Fn12326(m, l0, 3, 100, 1, c, l2, Z, Z, 9318820, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aa = a5
K:
	Fn12496(m, aa)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = Fn12404(m, a7, g, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ab == 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ba == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bb == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if bc == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	be = Fn12570(m, l0+108, x, bd, l3, ab, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = be & bg
g:
	if l2 == g {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[bh].(func(*base.Module, int32))(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
G:
	Fn12324(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Y = 0
	Fn12326(m, l0, 3, 99, 1, c, l2, Y, Y, 9327507, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto t
J:
	aa = w
	goto K
L:
	Fn12324(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto g
e:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bX = Fn12453(m, bW, f, b+120)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX < 0 {
		goto M
	}
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 == 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(b2)+44))
	if aj == 0 {
		goto i
	}
	k = aj
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if b3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c == A {
		goto Q
	}
	if c == 0 {
		goto R
	}
	if A == 0 {
		goto S
	}
	B = c
	C = A
T:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ak != b4 {
		goto U
	}
	al = 1
	if ak != 0 {
		B = B + al
		C = C + al
		goto T
	}
	l = 1
l:
	if l == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	am = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if D != am {
		goto V
	}
	ap = D
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	I = 0
	Fn12326(m, l0, 1, 42, 3, c, I, I, I, 9323639, b+112)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
r:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bv == 0 {
		goto X
	}
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if bx == 0 {
		goto o
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if by == 0 {
		goto o
	}
	bz = Fn12494(m, h, b+120)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz < 0 {
		goto Z
	}
aa:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y == 0 {
		goto ab
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if bD != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = 0
	Fn12326(m, l0, 3, 100, 1, c, l2, ae, ae, 9318820, b - -64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	af = bF
ad:
	Fn12496(m, af)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
o:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ag = Fn12404(m, bH, h, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[bK].(func(*base.Module, int32))(m, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if ag == 0 {
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bN == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bO == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if bP == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bR = Fn12570(m, l0+108, z, bQ, l3, ag, l2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bR & bT
h:
	if l2 == h {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[bU].(func(*base.Module, int32))(m, h)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
X:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn12326(m, l0, 3, 204, 2, c, q, q, q, 9308965, b+80)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto Y
Z:
	Fn12324(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ad = 0
	Fn12326(m, l0, 3, 99, 1, c, l2, ad, ad, 9327507, b+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto o
ac:
	af = y
	goto ad
ae:
	Fn12324(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto h
M:
	Fn12324(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto N
O:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	ai = 0
	Fn12326(m, l0, 3, 201, 2, ah, c, ai, ai, 9323988, b+96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto i
n:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aq != 0 {
		k = aq
		goto P
	}
	goto i
Q:
	l = 1
	goto l
R:
	l = 0
	goto l
S:
	l = 0
	goto l
U:
	l = 0
	goto l
V:
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	F = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if E == F {
		goto af
	}
	if E == 0 {
		goto ag
	}
	if F == 0 {
		goto ah
	}
	G = E
	H = F
ai:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if an != b5 {
		goto aj
	}
	ao = 1
	if an != 0 {
		G = G + ao
		H = H + ao
		goto ai
	}
	n = 1
m:
	if n == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = b6
	goto W
af:
	n = 1
	goto m
ag:
	n = 0
	goto m
ah:
	n = 0
	goto m
aj:
	n = 0
	goto m
A:
	Fn12324(m, l0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
B:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cf = Fn12418(m, ce, d, l2, -1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if 0 <= cf {
		goto j
	}
	Fn12324(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto j
C:
	Fn12324(m, l0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto j
k:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cL&8 != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if cN != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cO != 3 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if cP != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)+40))
	au = 8892968
	if l1 == au {
		goto ak
	}
	if l1 == 0 {
		goto al
	}
	N = l1
	O = au
am:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if av != cQ {
		goto an
	}
	aw = 1
	if av != 0 {
		N = N + aw
		O = O + aw
		goto am
	}
	u = 1
p:
	if u != 0 {
		goto ao
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = Fn12554(m, cW, cX, d)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if aB < 0 {
		goto ap
	}
	if aB != 0 {
		goto aq
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = 0
	if d == j {
		e = j
		goto d
	}
	if aC == 0 {
		goto ar
	}
	p = aC
as:
	V = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if V == 0 {
		goto at
	}
au:
	if U == 0 {
		e = j
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if c4 == 13 {
		e = j
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aE != 0 {
		goto av
	}
	W = 0
aw:
	if V == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if aF == 0 {
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aG = Fn12231(m, aF, c6, W, c7)
	a = m.M
	if aG != 0 {
		aK = aG
		goto ax
	}
u:
	v = 0
	aH = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if aH == v {
		e = v
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
	if aI == 0 {
		e = v
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aJ = Fn12231(m, aI, c8, W, c9)
	a = m.M
	if aJ == 0 {
		e = v
		goto d
	}
	aK = aJ
ax:
	da = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	e = base.B2i32(uint32(da-3) < 2)
d:
	if e == 0 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = Fn12558(m, l0+108, db, i, d)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
D:
	K = l0 + 108
	s = Fn12255(m, l0, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto ay
	}
	at = Fn12566(m, K, as, ar, l1, s)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if at == 0 {
		goto az
	}
	cu = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[cu].(func(*base.Module, int32))(m, s)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	L = at
aA:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cy = Fn12568(m, K, cw, cx, d, L)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cy & cA
	cB = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[cB].(func(*base.Module, int32))(m, L)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
ay:
	cq = Fn12568(m, K, as, ar, d, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cq & cs
	goto b
az:
	L = s
	goto aA
E:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cF | 8
	goto F
ak:
	u = 1
	goto p
al:
	u = 0
	goto p
an:
	u = 0
	goto p
ao:
	if i == 0 {
		goto aB
	}
	o = i
aC:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ax = cR - 9
	if 23 < uint32(ax) {
		goto v
	}
	if int32(1)<<(uint(ax)%32)&8388627 == 0 {
		goto v
	}
	o = o + 1
	goto aC
w:
	if aA != 0 {
		goto aD
	}
aE:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cU = Fn12552(m, l0+108, cT, i, d)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
aB:
	aA = -1
	goto w
v:
	P = 1
	Q = Fn12257(m, o, -1, P)
	a = m.M
	if Q == 0 {
		S = P
		goto q
	}
	if o == Q {
		S = P
		goto q
	}
	R = Q
aF:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	az = ay - 9
	if 23 < uint32(az) {
		goto x
	}
	if int32(1)<<(uint(az)%32)&8388627 == 0 {
		goto x
	}
	R = R + 1
	goto aF
q:
	aA = S
	goto w
x:
	S = base.B2i32(ay&255 != 0)
	goto q
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	T = 0
	Fn12326(m, l0, 1, 539, 2, i, T, T, T, 9320773, b+32)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aE
ap:
	Fn12324(m, l0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = Fn12552(m, l0+108, c0, i, d)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
ar:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aD == 0 {
		e = j
		goto d
	}
	p = aD
	goto as
at:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if c3 == 0 {
		e = j
		goto d
	}
	goto au
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	W = c5
	goto aw
}
func Fn12595(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, d, j, k, l, e, n, o, p, q, r, s, t, f int32
	var g int32
	var c int64
	_ = s
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	g = 0
c:
	return g
a:
	return 0
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = Fn12132(m, 4000)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if l0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = b
	goto c
d:
	k = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	e = Fn12132(m, 4000)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto g
	}
	s = Fn12183(m, b, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn12135(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn13455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, ai, b, aj, ak, al, am, an, ao, ap, aq, ar, as, F, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, h, s, aM, aN, aO, n, aP, aQ, f, aR, aS, G, i, g, H int32
	var I, J, aT, d, aU, j, aV, K, aW, aX, L, aY, t, aZ, u, a0 int32
	var a1, v, a2, w, o, a3, a4, a5, c, a6, a7, x, a8, p, N, O int32
	var a9, ba, bb, e, bc, bd, be, P, bf, Q, bg, bh, R, bi, S, bj int32
	var bk, bl, y, z, bm, A, bn, bo, bp, bq, br, T, bs, bt, bu, U int32
	var V, W, bv, bw, bx, B, by, bz, bA, bB, X, bC, bD, C, bE, Y int32
	var Z, bF, bG, q, bH, D, bI, bJ, bK, bL, bM, aa, bN, E, bO, bP int32
	var bQ, bR, ab, bS, bT, bU, bV, bW, bX, k, ac, bY, bZ, ad, b0, b1 int32
	var b2, b3, b4, b5, b6, ae, b7, b8, af, b9, ca, cb, cc, l, cd, ce int32
	var cf, cg, ch, ci, ag, cj, ck, cl int32
	var ah, cm, cn, co, cp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, ao, ar, at, av, ay, aB, aE, aH, aK, aM, aP, aR, aV, bg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bj, bq, bs, bv, bA, bF, bO, bW, b0, b3, ca, cd, ch, ck
	r = 0
	ai = m.G0
	b = ai - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = r
	aj = Fn14268(m, l0, 9303510, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l1
	al = Fn14268(m, l0, 9314771, b+224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+2400))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an
	ao = Fn14268(m, l0, 9324772, b+208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2408)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = Fn14268(m, l0, 9302373, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+2412))
	if F == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	av = Fn14268(m, l0, 9302399, b+176)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+2404))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = Fn14268(m, l0, 9324743, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+2436))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = Fn14268(m, l0, 9324603, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+1856))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = Fn14268(m, l0, 9324790, b+128)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+2416))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = Fn14268(m, l0, 9324756, b+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+2424))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = Fn14268(m, l0, 9324536, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+2284))
	if h != 0 {
		goto m
	}
n:
	aM = Fn14268(m, l0, 9327717, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
f:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+2452))
	if b9 != 0 {
		goto o
	}
p:
	m.G0 = b + 256
	return
a:
	return
k:
	at = Fn14268(m, l0, 9304484, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
q:
	if s == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	n = aO
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aP = Fn14268(m, l0, 9324448, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	f = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aR = Fn14268(m, l0, 9297465, b - -64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = b + 240
	i = b + 236
	g = b + 232
	H = b + 252
	I = b + 248
	J = 0
	aT = m.G0
	d = aT - 80
	m.G0 = d
	aU = m.G0
	j = aU - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	ah = 1000000000
	aV = Fn27713(m, J, ah, j+8)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(j)+8))
	cn = base.I64_div_u_s(cm, ah)
	m.G0 = j + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	if h == K {
		goto b
	}
	if G == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if H == 0 {
		goto b
	}
	if I != 0 {
		goto u
	}
b:
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8984677, 957, 8635988)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 20, 786690, L, L)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	k = J
c:
	m.G0 = d + 80
	ac = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if k != 1 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bZ != 0 {
		goto w
	}
	ad = 9355702
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	cp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	b0 = Fn14268(m, l0, 9308221, b+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = Fn14268(m, l0, 9313813, b+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn15841(m, b5, 8981437, 810)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ae = 811
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn15841(m, b7, 8981437, ae)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	af = f + 1
	if n != af {
		f = af
		goto t
	}
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 0 {
		goto q
	}
	goto n
r:
	n = -1
	goto s
u:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto d
	}
	if t == 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aZ
A:
	if u <= f {
		goto d
	}
	if f < 0 {
		goto d
	}
	if u != 0 {
		goto B
	}
d:
	Fn14959(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14960(m, 8984677, 962, 8635988)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 20, 524550, v, v)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = v
	goto c
B:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	o = 0
	if w == o {
		c = o
		goto e
	}
	if f < 0 {
		c = o
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a3 <= f {
		c = o
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+f<<2)))
	c = a5
e:
	if c == 0 {
		goto C
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	co = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(G))) = cn - co
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N != 0 {
		goto D
	}
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(H))) = base.B2i32(ba != 0)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	e = Fn14229(m, 23329356)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if e == 0 {
		goto F
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Q != 65037 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 65037
	if R != 0 {
		goto H
	}
	S = 9081039
I:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = S
	bj = Fn14268(m, e, 9006262, d+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bl != 0 {
		goto J
	}
K:
	W = 0
	bv = Fn14268(m, e, 9225872, W)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx != 0 {
		goto L
	}
M:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C != 0 {
		goto N
	}
	Z = 0
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	bF = Fn14268(m, e, 9005104, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
P:
	q = Fn14237(m, e, 3, 0, d+76)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if q < 0 {
		goto g
	}
	D = Fn15838(m, q+1, 8984677, 1011)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D == 0 {
		goto g
	}
	bJ = Fn14239(m, e, D, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if 0 < bJ {
		goto Q
	}
	Fn14959(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn14960(m, 8984677, 1015, 8635988)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 20, 786691, aa, aa)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
g:
	E = e
h:
	bO = Fn14230(m, E)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn15841(m, bQ, 8984677, 1023)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn15841(m, bS, 8984677, 1025)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	k = ab
	goto c
z:
	u = -1
	goto A
C:
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8984677, 967, 8635988)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 20, 524550, x, x)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	k = x
	goto c
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(bU+q))) = uint8(bV)
	bW = Fn14230(m, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	k = 1
	goto c
D:
	O = Fn15852(m, N, 8984677, 974)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		E = p
		goto h
	}
	goto E
F:
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8984677, 983, 8635988)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 20, 786691, P, P)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	E = p
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = Q
	bg = Fn14268(m, e, 9006113, d - -64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto P
H:
	S = R
	goto I
J:
	y = 4
	z = 0
R:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = bm + y
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(A-4))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn
	bq = Fn14268(m, e, 8421511, d+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(z) < uint32(T-1) {
		goto S
	}
	U = T
T:
	V = z + 1
	if V != U {
		y = y + 6
		z = V
		goto R
	}
	goto K
S:
	bs = Fn14268(m, e, 9225967, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = bu
	goto T
L:
	B = W
U:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+B))))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bz
	bA = Fn14268(m, e, 8421885, d+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	X = B + 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X != bC {
		B = X
		goto U
	}
	goto M
N:
	if C == 0 {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = bE
W:
	Z = Y
	goto O
V:
	Y = -1
	goto W
v:
	Fn15841(m, ac, 8981437, 803)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ae = 804
	goto y
w:
	ad = 9227227
	goto x
o:
	ca = Fn14268(m, l0, 9154959, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+2456))
	if cc != 0 {
		goto X
	}
i:
	ck = Fn14268(m, l0, 9355080, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto p
X:
	l = 0
Y:
	if l == 0 {
		goto j
	}
	if l&15 != 0 {
		goto j
	}
	cd = Fn14268(m, l0, 9298437, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
j:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+2452))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+l))))
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	ch = Fn14268(m, l0, 9156760, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ag = l + 1
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+2456))
	if ag != cj {
		l = ag
		goto Y
	}
	goto i
	goto i
}
func Fn13643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, aC, g, i, L, aD, aE, N, aF, aG, O, aH, P, n, Q, R int32
	var aI, S, b, aJ, T, aK, aL, aM, aN, aO, u, aP, U, aQ, V, aR int32
	var aS, aT, W, aU, X, Y, aV, aW, Z, aX, j, aa, aY, aZ, ab, ac int32
	var ad, ae, a0, a1, v, a2, a3, d, af, ag, ah, a4, w, x, a5, ai int32
	var f, aj, ak, a6, a7, a8, a9, y, ba, z, bb, al, am, bc, bd, be int32
	var bf, an, ao, ap, bg, bh, aq, ar, as, q, bi, r, bj, bk, k, bl int32
	var e, bm, bn, bo, bp, bq, at, o, br, s, bs, bt, bu, bv, A, bw int32
	var bx, by, bz, bA, B, bB, bC, bD, bE, bF, C, bG, l, p, bH, bI int32
	var au, bJ, av, bK, aw, bL, bM, h, bN, D, E, bO, ax, bP, bQ, bR int32
	var bS, bT, F, bU, bV, bW, bX, ay, bY, G, bZ, b0, H, b1, b2, b3 int32
	var I, b4, J, az, b5, b6, aA, b7, b8, aB, b9, ca, cb, cc, K, cd int32
	var c int32
	t = 0
	aC = m.G0
	g = aC - 16
	m.G0 = g
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(L)+116))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+40)))
	if aE&8 != 0 {
		n = i
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N < 772 {
		n = i
		goto g
	}
	if N == 65536 {
		n = i
		goto g
	}
	if i == 116 {
		goto u
	}
	if i == 6 {
		goto v
	}
	P = i
w:
	n = P
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+960))
	if R == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+968))
	S = R
	b = aI
x:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	if l1 != aJ {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aK == 0 {
		goto h
	}
	aL = Fn13644(m, l0, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto z
	}
h:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2856, 8764710)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 47, 370, u, u)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = u
b:
	m.G0 = g + 16
	return c
u:
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2845, 8764710)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	O = 0
	Fn13931(m, l0, 47, 370, O, O)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		c = t
		goto b
	}
a:
	return 0
v:
	P = 912
	goto w
z:
	if n != -1 {
		j = n
		goto m
	}
	U = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = Fn13424(m, l2, U, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if V == 0 {
		goto A
	}
	X = -1
	Y = *(*int32)(unsafe.Add(a, uint32(V)))
	if Y != X {
		j = Y
		goto m
	}
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2873, 8764710)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = 0
	Fn13931(m, l0, 47, 370, Z, Z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = X
	goto b
y:
	T = S - 1
	if T != 0 {
		S = T
		b = b + 60
		goto x
	}
	goto h
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+116))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+40)))
	if aZ&8 != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab < 772 {
		goto i
	}
	if ab == 65536 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ac == 64 {
		goto j
	}
	if ac == 675 {
		goto j
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if j == ad {
		goto B
	}
	ae = 6
	if j != ae {
		goto j
	}
	if ad == 912 {
		d = ae
		goto k
	}
j:
	Fn14959(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2885, 8764710)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	v = 0
	Fn13931(m, l0, 47, 370, v, v)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = v
	goto b
A:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2865, 8764710)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = 0
	Fn13931(m, l0, 47, 370, W, W)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = U
	goto b
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= 911 {
		goto C
	}
	switch d - 979 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	switch d - 1087 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if d == 912 {
		goto H
	}
n:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(af)+992))
	if ah == ag {
		ak = ag
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+220))
	w = a4
	x = t
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if d == a5 {
		f = x + 9
		goto c
	}
	ai = x + 1
	if ah != ai {
		w = w + 8
		x = ai
		goto J
	}
	aj = t
K:
	ak = aj
I:
	if ak != 0 {
		goto L
	}
M:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2893, 8764710)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 47, 370, y, y)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = y
	goto b
B:
	if j != 912 {
		d = j
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = a3
	goto k
N:
	if j == 408 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+18)))
	if bD&3 == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2925, 8764710)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	C = 0
	Fn13931(m, l0, 40, 370, C, C)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c = C
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = f
	aj = 1
	goto K
H:
	f = 1
	goto c
G:
	f = 8
	goto c
F:
	f = 7
	goto c
E:
	f = 6
	goto c
D:
	f = 5
	goto c
P:
	f = 3
	goto c
C:
	if d <= 407 {
		goto Q
	}
	if d == 408 {
		goto P
	}
	if d != 811 {
		goto n
	}
	f = 4
	goto c
Q:
	if d == 6 {
		f = 0
		goto c
	}
	if d != 116 {
		goto n
	}
	f = 2
	goto c
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a6 == a7 {
		goto N
	}
	goto M
o:
	az = 8
	b5 = l1<<(uint(az)%32) | int32(uint32(l1)>>(uint(az)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = Fn13646(m, b6, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aA != 0 {
		goto R
	}
S:
	Fn14959(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2952, 8764710)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	K = 0
	Fn13931(m, l0, 40, 370, K, K)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c = K
	goto b
T:
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2904, 8764710)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	I = 0
	Fn13931(m, l0, 47, 378, I, I)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	c = I
	goto b
e:
	l = g + 12
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(p)+18)))
	switch bH&3 - 1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bI != 1 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if au == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+48))
	h = bJ
d:
	if h == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = h
	E = bN
X:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if bO != l1 {
		goto Y
	}
	if D != 0 {
		goto Z
	}
q:
	bP = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bP == 64 {
		goto aa
	}
ab:
	Fn14959(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2937, 8764710)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	F = 0
	Fn13931(m, l0, 40, 370, F, F)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c = F
	goto b
O:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+116))
	al = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	if al&8 != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if am < 772 {
		goto r
	}
	if am != 65536 {
		goto ac
	}
r:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+18)))
	if bd&3 == 0 {
		aq = z
		ar = al
		goto ad
	}
ac:
	be = Fn13645(m, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if be != an {
		goto ae
	}
	ao = 0
af:
	if ao != 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ap)+116))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	aq = ap
	ar = bh
ad:
	if ar&8 != 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	if as < 772 {
		goto s
	}
	if as != 65536 {
		goto e
	}
s:
	q = 0
	bi = m.G0
	r = bi + -64
	m.G0 = r
	bj = Fn15616(m, l2, r, 50, q)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj <= 0 {
		s = q
		goto l
	}
	k = Fn16078(m, r)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if k == 0 {
		s = q
		goto l
	}
	e = -360
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	if k != bm {
		goto ah
	}
	o = e + 23322040
f:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	s = br
l:
	m.G0 = r - -64
	bs = Fn13636(m, l0, s, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto ai
	}
	if l1&65279 == 1027 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if by&196608 == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2919, 8764710)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 40, 370, B, B)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = B
	goto b
ae:
	ao = an
	goto af
aj:
	o = e + 23322048
	goto f
ak:
	o = e + 23322056
	goto f
al:
	o = e + 23322064
	goto f
am:
	o = e + 23322072
	goto f
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	if bn == k {
		goto aj
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	if bo == k {
		goto ak
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	if bp == k {
		goto al
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	if bq == k {
		goto am
	}
	at = e + 40
	if at != 0 {
		e = at
		goto ag
	}
	s = q
	goto l
ai:
	Fn14959(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2911, 8764710)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	A = 0
	Fn13931(m, l0, 47, 378, A, A)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = A
	goto b
t:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ay = bX & 255
	if uint32(ay) <= 14 {
		goto an
	}
	G = 0
ao:
	if G != 0 {
		J = G
		goto o
	}
	Fn14959(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn14960(m, 8987455, 2941, 8764710)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	H = 0
	Fn13931(m, l0, 40, 368, H, H)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	c = H
	goto b
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bV != 0 {
		goto t
	}
	J = 0
	goto o
V:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23321670
	h = 1
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23321668
	h = 1
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23321668
	h = 2
	goto d
p:
	av = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if av == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		bL = *(*int32)(unsafe.Add(a, uint32(aw)+972))
		*(*int32)(unsafe.Add(a, uint32(l))) = bL
		bM = *(*int32)(unsafe.Add(a, uint32(aw)+964))
		h = bM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	bK = *(*int32)(unsafe.Add(a, uint32(p)+40))
	h = bK
	goto d
Y:
	ax = D - 1
	if ax != 0 {
		D = ax
		E = E + 2
		goto X
	}
	goto q
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if bR&196609 == 0 {
		goto t
	}
	goto ab
an:
	bY = *(*int32)(unsafe.Add(a, uint32(bW+ay<<2)+840))
	G = bY
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+740)) = b
	c = 1
	goto b
R:
	if J != 0 {
		goto aq
	}
	aB = 0
ar:
	b9 = Fn13422(m, l0, 327693, aA, aB, g+10)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto ap
	}
	goto S
aq:
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = b8
	goto ar
}
func Fn13944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, ds, dt, O, du, dv, dw, dx, dy, dz, dA, dB, bu, bv, dC, bw int32
	var dD, dE, dF, dG, dH, bx, dI, by, bz, dJ, bA, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, bB, dU, dV, bC, P, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, Q, R, ee, bD int32
	var x, ef, eg, eh, ei, ej, ek, el, em, en, u, eo, bE, S, ep, eq int32
	var bF, er, es, et, y, eu, ev, ew, bG, ex, g, T, ey, ez, eA, z int32
	var i, eB, U, V, W, eC, bH, eD, X, G, bI, bJ, bK, Y, bL, bM int32
	var Z, aa, bN, bO, ab, ac, bP, ad, ae, bQ, af, ag, bR, bS, bT, bU int32
	var bV, bW, bX, bY, eE, ah, bZ, b0, ai, b1, aj, ak, b2, al, am, b3 int32
	var an, ao, b4, b5, ap, eF, B, eG, H, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, b6, aq, C, b7, b8, b9, eW, ca int32
	var ar, D, as, cb, cc, eX, eY, cd, ce, cf, cg, ch, I, at, au, av int32
	var eZ, ci, e0, aw, J, cj, ck, cl, ax, cm, cn, ay, az, co, cp, aA int32
	var aB, cq, aC, aD, cr, aE, aF, cs, ct, cu, cv, cw, cx, cy, cz, e1 int32
	var aG, cA, cB, aH, cC, aI, aJ, cD, aK, aL, cE, aM, aN, cF, cG, aO int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, j, aP, aQ, fb, fc, fd, k int32
	var v, cH, aR, cI, fe, c, cJ, w, ff, s, fg, e, fh, h, fi, f int32
	var fj, fk, fl, fm, fn, fo, r, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var K, fy, fz, fA, fB, aS, aT, cK, l, n, o, p, q, fC, fD, fE int32
	var fF, fG, fH, d, fI, fJ, aU, fK, aV, aW, aX, fL, cL, fM, aY, L int32
	var cM, cN, cO, aZ, cP, cQ, a0, a1, cR, cS, a2, a3, cT, a4, a5, cU int32
	var a6, a7, cV, cW, cX, cY, cZ, c0, c1, c2, fN, a8, c3, c4, a9, c5 int32
	var ba, bb, c6, bc, bd, c7, be, bf, c8, c9, bg, da, N, fO, fP, fQ int32
	var bh, fR, db, bi, bj, dc, dd, de, fS, df, bk, E, bl, dg, dh, fT int32
	var fU, di, dj, dk, dl, dm, fV, fW, dn, do, dp, bm, bn, bo, bp, F int32
	var fX, fY, fZ, f0, f1, f2, f3, bq, f4, dq, f5, f6, dr, br, bs, f7 int32
	var bt, f8, f9, ga, t, A, gb int32
	var gc, gd int64
	b = 0
	ds = m.G0
	m.G0 = ds - 32
	dt = m.G0
	if dt < b {
		goto z
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = O
	du = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch du - 13 {
	case 0:
		goto A
	default:
	case 3:
		goto B
	case 5:
		goto C
	case 7:
		goto D
	case 34:
		goto E
	}
b:
	t = 2
e:
	A = t
g:
	gb = m.G0
	m.G0 = gb + 32
	return A
z:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+116))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+40)))
	if ga&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2032)) = 1
	goto b
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	bD = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	if bD&32 != 0 {
		goto F
	}
	if R != 0 {
		goto m
	}
	if bD&8 != 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4076, 8719846)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	bq = 0
	Fn13931(m, l0, 80, 524550, bq, bq)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	br = bq
	bs = Q
n:
	Fn15843(m, br, bs, 8975438, 4123)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+700)) = 0
	bt = 0
o:
	if bt == 0 {
		t = O
		goto e
	}
	goto b
E:
	ea = Fn13939(m, l0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 1 {
		goto G
	}
	ec = Fn13685(m, l0, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec != 0 {
		goto b
	}
	A = 0
	goto g
D:
	dS = Fn13939(m, l0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 1 {
		goto H
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bB)+116))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+40)))
	if dV&8 != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC < 772 {
		goto b
	}
	if bC == 65536 {
		goto b
	}
	P = 0
	dW = Fn13983(m, l0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		t = P
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if dY == 4 {
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+116))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	d2 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, l0, 274)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		t = P
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if d4&32 == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+116))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	d8 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, l0, 273)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 0 {
		goto b
	}
	t = P
	goto e
C:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+116))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+40)))
	if dC&8 != 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bw < 772 {
		goto p
	}
	if bw != 65536 {
		goto b
	}
p:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if dD == 1 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if dE != 2 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[75])))
	if dF == 0 {
		goto q
	}
	dG = Fn13683(m, l0, 82)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto b
	}
	A = 0
	goto g
A:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if dv != 2 {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[75])))
	if dw == 0 {
		goto r
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if dx&16 != 0 {
		goto j
	}
	dy = Fn13683(m, l0, 82)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		t = O
		goto e
	}
	goto j
r:
	dA = Fn13939(m, l0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto j
	}
	A = 4
	goto g
a:
	return 0
q:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	*(*int32)(unsafe.Add(a, uint32(bx)+716)) = dI
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	if bz != 0 {
		goto I
	}
	bA = 0
J:
	*(*int32)(unsafe.Add(a, uint32(bx)+712)) = bA
	dK = *(*int32)(unsafe.Add(a, uint32(bv)))
	dL = m.T0[dK].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		t = by
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+116))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	dQ = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, l0, 18)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		goto b
	}
	t = by
	goto e
I:
	dJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dJ
	goto J
H:
	A = 5
	goto g
G:
	A = 4
	goto g
F:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	eh = Fn16440(m, ef, eg)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		S = b
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	en = *(*int32)(unsafe.Add(a, uint32(x)+672))
	u = Fn16439(m, ej, ek, el, em, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if u == 0 {
		S = b
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+2652))
	if bE != 0 {
		goto K
	}
	S = u
s:
	Fn14959(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn14960(m, 8978638, 353, 8483280)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bF = 0
	Fn13931(m, l0, 80, 786691, bF, bF)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	do = S
L:
	dp = 0
	bm = do
	bn = dp
	bo = b
	bp = b
	F = dp
t:
	Fn14337(m, bp)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	Fn14337(m, bo)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if F != 0 {
		goto M
	}
N:
	Fn14337(m, bm)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if bn == 0 {
		br = R
		bs = Q
		goto n
	}
	bt = 1
	goto o
K:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	et = *(*int32)(unsafe.Add(a, uint32(l0)+2640))
	y = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, es, et)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if y == 0 {
		goto O
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	ez = *(*int32)(unsafe.Add(a, uint32(x)+672))
	eA = m.G0
	z = eA - 32
	m.G0 = z
	if g == 0 {
		k = b
		goto h
	}
	if T == 0 {
		k = b
		goto h
	}
	if y == 0 {
		k = b
		goto h
	}
	i = Fn15015(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if i == 0 {
		k = b
		goto h
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = V - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if eC&4 != 0 {
		goto P
	}
	if V == 0 {
		goto Q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(eE+W<<2)))
	bZ = 0
	b0 = 16
	ai = int32(uint32(ah) >> (uint(b0) % 32))
	if ai != 0 {
		goto R
	}
	b1 = bZ
S:
	if ai != 0 {
		goto T
	}
	aj = ah
U:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto V
	}
	b2 = 0
W:
	if ak != 0 {
		goto X
	}
	al = aj
Y:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto Z
	}
	b3 = 0
aa:
	if am != 0 {
		goto ab
	}
	an = al
ac:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto ad
	}
	b4 = 0
ae:
	if ao != 0 {
		goto af
	}
	b5 = an
ag:
	ap = W<<5 | base.B2i32(ah != bZ) | b1 | b2 | b3 | b4 + base.B2i32(1 < uint32(b5))
u:
	eF = base.I32_div_s(ap+7, int32(8))
	B = Fn15838(m, eF, 8986955, 157)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if B == 0 {
		aP = b
		aQ = b
		goto v
	}
	H = Fn15034(m, ey, 9201853, ez)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if H == 0 {
		aP = b
		aQ = b
		goto v
	}
	eI = Fn15022(m, i, H)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == 0 {
		j = b
		goto c
	}
	eK = Fn27955(m, T)
	a = m.M
	eL = Fn15023(m, i, T, eK)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		j = b
		goto c
	}
	eN = Fn15023(m, i, 9158226, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		j = b
		goto c
	}
	eP = Fn27955(m, y)
	a = m.M
	eQ = Fn15023(m, i, y, eP)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		j = b
		goto c
	}
	eS = Fn15025(m, i, z, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS == 0 {
		j = b
		goto c
	}
	eU = Fn15022(m, i, H)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		j = b
		goto c
	}
	b6 = 0
	aq = Fn14336(m, g)
	a = m.M
	C = base.I32_div_s(aq+7, int32(8))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b7 == b6 {
		goto ah
	}
	if uint32(aq+14) < 15 {
		goto ai
	}
	b8 = 1
	b9 = 0
	eW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = 2
	ar = b9 - eW<<(uint(ca)%32)
	D = b9
	as = C
	cb = b6
aj:
	cc = 31
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+D&-4)))
	cd = 255
	ce = ar >> (uint(cc) % 32) & int32(uint32(eY)>>(uint(D<<3)%32)) & cd
	cf = ce + cb
	*(*uint8)(unsafe.Add(a, uint32(as+(B-b8)))) = uint8(cf)
	cg = 1
	ch = as - cg
	if ch != 0 {
		ar = ar + cg
		D = int32(uint32(D+(b8-b7<<(uint(ca)%32)))>>(uint(cc)%32)) + D
		as = ch
		cb = base.B2i32(uint32(cf&cd) < uint32(ce))
		goto aj
	}
ak:
	I = C
k:
	if I < 0 {
		j = b
		goto c
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = au - 1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if eZ&4 != 0 {
		goto al
	}
	if au == 0 {
		goto am
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(e1+av<<2)))
	cA = 0
	cB = 16
	aH = int32(uint32(aG) >> (uint(cB) % 32))
	if aH != 0 {
		goto an
	}
	cC = cA
ao:
	if aH != 0 {
		goto ap
	}
	aI = aG
aq:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto ar
	}
	cD = 0
as:
	if aJ != 0 {
		goto at
	}
	aK = aI
au:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto av
	}
	cE = 0
aw:
	if aL != 0 {
		goto ax
	}
	aM = aK
ay:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto az
	}
	cF = 0
aA:
	if aN != 0 {
		goto aB
	}
	cG = aM
aC:
	aO = av<<5 | base.B2i32(aG != cA) | cC | cD | cE | cF + base.B2i32(1 < uint32(cG))
w:
	e2 = base.I32_div_s(aO+7, int32(8))
	e3 = Fn15023(m, i, B, e2)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		j = b
		goto c
	}
	e5 = Fn15023(m, i, z, 20)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 0 {
		j = b
		goto c
	}
	e7 = Fn15025(m, i, z, 0)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		j = b
		goto c
	}
	e9 = Fn14349(m, z, 20, 0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	j = e9
c:
	aP = H
	aQ = j
v:
	Fn15012(m, aP)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn15841(m, B, 8986955, 184)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	Fn15016(m, i)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	k = aQ
h:
	m.G0 = z + 32
	if k != 0 {
		goto aD
	}
aE:
	Fn14959(m)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	Fn14960(m, 8978638, 371, 8483280)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	aU = 0
	Fn13931(m, l0, 80, 786691, aU, aU)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bm = u
	bn = 0
	bo = k
	bp = aU
	F = y
	goto t
O:
	Fn14959(m)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	Fn14960(m, 8978638, 359, 8483280)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bG = 0
	Fn13931(m, l0, 80, 234, bG, bG)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	do = u
	goto L
P:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < bH {
		goto aF
	}
	bX = U
aG:
	if V != 0 {
		goto aH
	}
	bY = 0
aI:
	ap = bY
	goto u
aF:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	X = eD
	G = W
	bI = U
	bJ = bH
	bK = U
aJ:
	if G != 0 {
		goto aK
	}
	Y = -1
aL:
	bL = 0
	bM = 16
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = int32(uint32(Z) >> (uint(bM) % 32))
	if aa != 0 {
		goto aM
	}
	bN = bL
aN:
	bO = 0
	if aa != 0 {
		goto aO
	}
	ab = Z
aP:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto aQ
	}
	bP = bO
aR:
	if ac != 0 {
		goto aS
	}
	ad = ab
aT:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto aU
	}
	bQ = 0
aV:
	if ae != 0 {
		goto aW
	}
	af = ad
aX:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto aY
	}
	bR = 0
aZ:
	if ag != 0 {
		goto a0
	}
	bS = af
a1:
	if G != 0 {
		goto a2
	}
	bT = bN | base.B2i32(Z != bO) | bP | bQ | bR + base.B2i32(1 < uint32(bS))
a3:
	bU = (Y^-1)&32 + bI + bT
	bV = 1
	bW = bJ - bV
	if bW != 0 {
		X = X + 4
		G = G - bV
		bI = bU
		bJ = bW
		bK = Y
		goto aJ
	}
	bX = bU
	goto aG
aK:
	Y = bK
	goto aL
aM:
	bN = bM
	goto aN
aO:
	ab = aa
	goto aP
aQ:
	bP = 8
	goto aR
aS:
	ad = ac
	goto aT
aU:
	bQ = 4
	goto aV
aW:
	af = ae
	goto aX
aY:
	bR = 2
	goto aZ
a0:
	bS = ag
	goto a1
a2:
	bT = bL
	goto a3
aH:
	bY = bX
	goto aI
Q:
	ap = 0
	goto u
R:
	b1 = b0
	goto S
T:
	aj = ai
	goto U
V:
	b2 = 8
	goto W
X:
	al = ak
	goto Y
Z:
	b3 = 4
	goto aa
ab:
	an = am
	goto ac
ad:
	b4 = 2
	goto ae
af:
	b5 = ao
	goto ag
ah:
	if uint32(aq+14) < 15 {
		goto a4
	}
	if C == 0 {
		goto ak
	}
	base.MemoryFill(m, B, int32(0), C)
	I = C
	goto k
a4:
	I = 0
	goto k
ai:
	I = 0
	goto k
al:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < ci {
		goto a5
	}
	cy = at
a6:
	if au != 0 {
		goto a7
	}
	cz = 0
a8:
	aO = cz
	goto w
a5:
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = e0
	J = av
	cj = at
	ck = ci
	cl = at
a9:
	if J != 0 {
		goto ba
	}
	ax = -1
bb:
	cm = 0
	cn = 16
	ay = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = int32(uint32(ay) >> (uint(cn) % 32))
	if az != 0 {
		goto bc
	}
	co = cm
bd:
	cp = 0
	if az != 0 {
		goto be
	}
	aA = ay
bf:
	aB = int32(uint32(aA) >> 8)
	if aB != 0 {
		goto bg
	}
	cq = cp
bh:
	if aB != 0 {
		goto bi
	}
	aC = aA
bj:
	aD = int32(uint32(aC) >> 4)
	if aD != 0 {
		goto bk
	}
	cr = 0
bl:
	if aD != 0 {
		goto bm
	}
	aE = aC
bn:
	aF = int32(uint32(aE) >> 2)
	if aF != 0 {
		goto bo
	}
	cs = 0
bp:
	if aF != 0 {
		goto bq
	}
	ct = aE
br:
	if J != 0 {
		goto bs
	}
	cu = co | base.B2i32(ay != cp) | cq | cr | cs + base.B2i32(1 < uint32(ct))
bt:
	cv = (ax^-1)&32 + cj + cu
	cw = 1
	cx = ck - cw
	if cx != 0 {
		aw = aw + 4
		J = J - cw
		cj = cv
		ck = cx
		cl = ax
		goto a9
	}
	cy = cv
	goto a6
ba:
	ax = cl
	goto bb
bc:
	co = cn
	goto bd
be:
	aA = az
	goto bf
bg:
	cq = 8
	goto bh
bi:
	aC = aB
	goto bj
bk:
	cr = 4
	goto bl
bm:
	aE = aD
	goto bn
bo:
	cs = 2
	goto bp
bq:
	ct = aF
	goto br
bs:
	cu = cm
	goto bt
a7:
	cz = cy
	goto a8
am:
	aO = 0
	goto w
an:
	cC = cB
	goto ao
ap:
	aI = aH
	goto aq
ar:
	cD = 8
	goto as
at:
	aK = aJ
	goto au
av:
	cE = 4
	goto aw
ax:
	aM = aL
	goto ay
az:
	cF = 2
	goto aA
aB:
	cG = aN
	goto aC
bu:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = aW - 1
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if fL&4 != 0 {
		goto bv
	}
	if aW == 0 {
		goto bw
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(fN+aX<<2)))
	c3 = 0
	c4 = 16
	a9 = int32(uint32(a8) >> (uint(c4) % 32))
	if a9 != 0 {
		goto bx
	}
	c5 = c3
by:
	if a9 != 0 {
		goto bz
	}
	ba = a8
bA:
	bb = int32(uint32(ba) >> 8)
	if bb != 0 {
		goto bB
	}
	c6 = 0
bC:
	if bb != 0 {
		goto bD
	}
	bc = ba
bE:
	bd = int32(uint32(bc) >> 4)
	if bd != 0 {
		goto bF
	}
	c7 = 0
bG:
	if bd != 0 {
		goto bH
	}
	be = bc
bI:
	bf = int32(uint32(be) >> 2)
	if bf != 0 {
		goto bJ
	}
	c8 = 0
bK:
	if bf != 0 {
		goto bL
	}
	c9 = be
bM:
	bg = aX<<5 | base.B2i32(a8 != c3) | c5 | c6 | c7 | c8 + base.B2i32(1 < uint32(c9))
x:
	da = base.I32_div_s(bg+7, int32(8))
	N = Fn15838(m, da, 8978638, 376)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if N == 0 {
		goto bN
	}
	db = 0
	bi = Fn14336(m, d)
	a = m.M
	bj = base.I32_div_s(bi+7, int32(8))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc == db {
		goto bO
	}
	if uint32(bi+14) < 15 {
		goto i
	}
	dd = 1
	de = 0
	fS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = 2
	bk = de - fS<<(uint(df)%32)
	E = de
	bl = bj
	dg = db
bP:
	dh = 31
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+E&-4)))
	di = 255
	dj = bk >> (uint(dh) % 32) & int32(uint32(fU)>>(uint(E<<3)%32)) & di
	dk = dj + dg
	*(*uint8)(unsafe.Add(a, uint32(bl+(N-dd)))) = uint8(dk)
	dl = 1
	dm = bl - dl
	if dm != 0 {
		bk = bk + dl
		E = int32(uint32(E+(dd-dc<<(uint(df)%32)))>>(uint(dh)%32)) + E
		bl = dm
		dg = base.B2i32(uint32(dk&di) < uint32(dj))
		goto bP
	}
i:
	fV = Fn13384(m, l0, N, da, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dn = fV
bQ:
	bm = u
	bn = dn
	bo = k
	bp = d
	F = y
	goto t
aD:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+2664))
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	fe = *(*int32)(unsafe.Add(a, uint32(x)+672))
	c = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+2680))
	if cJ == c {
		d = c
		goto f
	}
	if k == 0 {
		d = c
		goto f
	}
	if aR == 0 {
		d = c
		goto f
	}
	if v == 0 {
		d = c
		goto f
	}
	if cH == 0 {
		d = c
		goto f
	}
	if u == 0 {
		d = c
		goto f
	}
	w = Fn14312(m, cI)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if w == 0 {
		d = c
		goto f
	}
	s = Fn14340(m)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if s == 0 {
		goto y
	}
	e = Fn14340(m)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if e == 0 {
		goto y
	}
	h = Fn14340(m)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if h == 0 {
		goto bR
	}
	f = Fn14340(m)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if f == 0 {
		aS = e
		aT = h
		goto l
	}
	gc = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gd
	fk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fk&-4 | (fl&1 | 4) | 2
	fm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = fm | 4
	fn = Fn14330(m, s, aR, f, v, w)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn == 0 {
		goto bS
	}
	r = Fn16439(m, v, aR, v, cI, fe)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if r == 0 {
		goto bT
	}
	fq = Fn14391(m, e, s, r, v, w)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	fs = Fn14388(m, s, cH, e, v, w)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if fs == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	fu = Fn14413(m, h, u, f, w)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	fw = Fn14380(m, e, cJ, h)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	K = Fn14340(m)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if K == 0 {
		l = r
		n = c
		o = e
		p = f
		q = h
		goto d
	}
	fz = Fn14330(m, K, s, e, v, w)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fz != 0 {
		goto bU
	}
	Fn14339(m, K)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	l = r
	n = c
	o = e
	p = f
	q = h
d:
	Fn14316(m, w)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	Fn14339(m, p)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	Fn14337(m, s)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Fn14337(m, o)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Fn14337(m, q)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	Fn14339(m, l)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	d = n
f:
	if d != 0 {
		goto bu
	}
	goto aE
l:
	cK = 0
	l = cK
	n = c
	o = aS
	p = cK
	q = aT
	goto d
y:
	aS = 0
	aT = c
	goto l
bR:
	aS = e
	aT = 0
	goto l
bS:
	l = 0
	n = c
	o = e
	p = f
	q = h
	goto d
bT:
	l = 0
	n = c
	o = e
	p = f
	q = h
	goto d
bU:
	l = r
	n = K
	o = e
	p = f
	q = h
	goto d
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cL {
		goto bV
	}
	c1 = aV
bW:
	if aW != 0 {
		goto bX
	}
	c2 = 0
bY:
	bg = c2
	goto x
bV:
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = fM
	L = aX
	cM = aV
	cN = cL
	cO = aV
bZ:
	if L != 0 {
		goto b0
	}
	aZ = -1
b1:
	cP = 0
	cQ = 16
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	a1 = int32(uint32(a0) >> (uint(cQ) % 32))
	if a1 != 0 {
		goto b2
	}
	cR = cP
b3:
	cS = 0
	if a1 != 0 {
		goto b4
	}
	a2 = a0
b5:
	a3 = int32(uint32(a2) >> 8)
	if a3 != 0 {
		goto b6
	}
	cT = cS
b7:
	if a3 != 0 {
		goto b8
	}
	a4 = a2
b9:
	a5 = int32(uint32(a4) >> 4)
	if a5 != 0 {
		goto ca
	}
	cU = 0
cb:
	if a5 != 0 {
		goto cc
	}
	a6 = a4
cd:
	a7 = int32(uint32(a6) >> 2)
	if a7 != 0 {
		goto ce
	}
	cV = 0
cf:
	if a7 != 0 {
		goto cg
	}
	cW = a6
ch:
	if L != 0 {
		goto ci
	}
	cX = cR | base.B2i32(a0 != cS) | cT | cU | cV + base.B2i32(1 < uint32(cW))
cj:
	cY = (aZ^-1)&32 + cM + cX
	cZ = 1
	c0 = cN - cZ
	if c0 != 0 {
		aY = aY + 4
		L = L - cZ
		cM = cY
		cN = c0
		cO = aZ
		goto bZ
	}
	c1 = cY
	goto bW
b0:
	aZ = cO
	goto b1
b2:
	cR = cQ
	goto b3
b4:
	a2 = a1
	goto b5
b6:
	cT = 8
	goto b7
b8:
	a4 = a3
	goto b9
ca:
	cU = 4
	goto cb
cc:
	a6 = a5
	goto cd
ce:
	cV = 2
	goto cf
cg:
	cW = a7
	goto ch
ci:
	cX = cP
	goto cj
bX:
	c2 = c1
	goto bY
bw:
	bg = 0
	goto x
bx:
	c5 = c4
	goto by
bz:
	ba = a9
	goto bA
bB:
	c6 = 8
	goto bC
bD:
	bc = bb
	goto bE
bF:
	c7 = 4
	goto bG
bH:
	be = bd
	goto bI
bJ:
	c8 = 2
	goto bK
bL:
	c9 = bf
	goto bM
bN:
	Fn14959(m)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	Fn14960(m, 8978638, 377, 8483280)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	bh = 0
	Fn13931(m, l0, 80, 524303, bh, bh)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dn = bh
	goto bQ
bO:
	if uint32(bi+14) < 15 {
		goto i
	}
	if bj == 0 {
		goto i
	}
	base.MemoryFill(m, N, int32(0), bj)
	goto i
M:
	fZ = Fn27955(m, F)
	a = m.M
	Fn15843(m, F, fZ, 8978638, 387)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto N
m:
	dq = 1
	f5 = Fn13384(m, l0, R, Q, dq)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 != 0 {
		bt = dq
		goto o
	}
	dr = 0
	br = dr
	bs = dr
	goto n
}
func Fn14330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, db, dc, dd, bl, de, df, dg, dh, di, dj, bm, dk, dl, dm, dn int32
	var bn, do, dp, dq, dr, bo, ds, dt, bp, du, dv, dw, dx, dy, k, X int32
	var Y, Z, dz, bq, dA, aa, H, br, bs, bt, ab, bu, bv, ac, ad, bw int32
	var bx, ae, af, by, ag, ah, bz, ai, aj, bA, bB, bC, bD, bE, bF, bG int32
	var bH, dB, ak, bI, bJ, al, bK, am, an, bL, ao, ap, bM, aq, ar, bN int32
	var bO, v, as, dC, dD, dE, bP, bQ, dF, dG, bR, dH, bS, dI, bT, dJ int32
	var b, dK, dL, dM, bU, i, w, I, at, bV, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, bW, bX, x, bY, bZ, dV, dW, j, y, z, b0, b1, A, au int32
	var b2, dX, dY, dZ, av, b3, d0, d1, d2, d3, d4, d5, b4, d6, d7, o int32
	var B, r, C, d8, d9, ea, eb, D, b5, ec, ed, ee, ef, aw, eg, eh int32
	var ei, ej, d, e, ek, b6, el, b7, ax, em, J, b8, K, ay, az, b9 int32
	var ca, en, eo, aA, aB, aC, cb, ep, eq, aD, er, es, cc, cd, s, et int32
	var eu, p, ev, g, ew, ex, ey, ez, eA, ce, eB, aE, aF, aG, eC, cf int32
	var eD, aH, L, cg, ch, ci, aI, cj, ck, aJ, aK, cl, cm, aL, aM, cn int32
	var aN, aO, co, aP, aQ, cp, cq, cr, cs, ct, cu, cv, cw, eE, aR, cx int32
	var cy, aS, cz, aT, aU, cA, aV, aW, cB, aX, aY, cC, cD, l, N, eF int32
	var eG, eH, cE, cF, eI, eJ, h, cG, aZ, eK, E, eL, t, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, cH, F, eX, eY, a0, a1, cI, a2 int32
	var eZ, e0, e1, e2, a3, a4, e3, e4, e5, G, cJ, e6, e7, a5, cK, cL int32
	var cM, a6, q, a7, cN, e8, e9, fa, a8, O, cO, u, P, Q, R, a9 int32
	var cP, fb, fc, fd, S, ba, bb, cQ, cR, cS, cT, bc, cU, fe, ff, bd int32
	var cV, fg, fh, cW, fi, fj, fk, cX, cY, f, cZ, fl, c0, be, fm, T int32
	var c1, U, bf, bg, c2, c3, fn, fo, bh, bi, bj, c4, fp, fq, bk, fr int32
	var fs, c5, c6, V, ft, fu, fv, fw, W int32
	var c7, c8, c9, n, da int64
	c = 0
	db = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if db <= c {
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l3)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bl = dd & 1
D:
	if bl != 0 {
		goto E
	}
	p = 0
	ev = m.G0
	g = ev - 192
	m.G0 = g
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ew&4 != 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ex&4 != 0 {
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ey&4 == 0 {
		goto F
	}
h:
	Fn14959(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	Fn14960(m, 8978462, 183, 8629962)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ce = 0
	Fn14961(m, 3, 786689, ce, ce)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	W = p
f:
	m.G0 = g + 192
	return W
C:
	bl = 0
	goto D
E:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if de != 1 {
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if df != 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dg&4 != 0 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dh&4 != 0 {
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if di&4 != 0 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dk&4 == 0 {
		goto G
	}
H:
	Fn14959(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn14960(m, 8978462, 1188, 8877389)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bn = 0
	Fn14961(m, 3, 786689, bn, bn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	s = 0
e:
	return s
d:
	et = Fn14331(m, l0, l1, l2, l3, l4, 0)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	return et
I:
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dp <= 0 {
		goto J
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bo = dr & 1
K:
	if bo == 0 {
		goto L
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dv == 1 {
		goto M
	}
	k = bm
N:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Z = Y - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if dz&4 != 0 {
		goto O
	}
	if Y == 0 {
		goto P
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(dB+Z<<2)))
	bI = 0
	bJ = 16
	al = int32(uint32(ak) >> (uint(bJ) % 32))
	if al != 0 {
		goto Q
	}
	bK = bI
R:
	if al != 0 {
		goto S
	}
	am = ak
T:
	an = int32(uint32(am) >> 8)
	if an != 0 {
		goto U
	}
	bL = 0
V:
	if an != 0 {
		goto W
	}
	ao = am
X:
	ap = int32(uint32(ao) >> 4)
	if ap != 0 {
		goto Y
	}
	bM = 0
Z:
	if ap != 0 {
		goto aa
	}
	aq = ao
ab:
	ar = int32(uint32(aq) >> 2)
	if ar != 0 {
		goto ac
	}
	bN = 0
ad:
	if ar != 0 {
		goto ae
	}
	bO = aq
af:
	v = Z<<5 | base.B2i32(ak != bI) | bK | bL | bM | bN + base.B2i32(1 < uint32(bO))
i:
	if v == 0 {
		goto ag
	}
	if k == 0 {
		goto ah
	}
	Fn14317(m, l4)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bS = Fn14319(m, l4)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bT = Fn14319(m, l4)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if bT == 0 {
		d = c
		e = c
		goto b
	}
	b = Fn14404(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if b == 0 {
		goto ai
	}
	dL = Fn14406(m, b, l3, l4)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		d = b
		e = c
		goto b
	}
	if 2 <= v {
		goto aj
	}
	if k == 1 {
		goto j
	}
	D = bS
	b5 = k
ak:
	ec = Fn14348(m, D, b5)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		d = b
		e = c
		goto b
	}
	ee = Fn14374(m, D, D, b, l4)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		d = b
		e = c
		goto b
	}
	aw = D
k:
	eg = Fn14401(m, l0, aw, b, l4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg != 0 {
		goto l
	}
	d = b
	e = c
b:
	Fn14405(m, d)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if l4 != 0 {
		goto al
	}
m:
	s = e
	goto e
G:
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if dl&4 == 0 {
		goto I
	}
	goto H
a:
	return 0
J:
	bo = 0
	goto K
L:
	Fn14959(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn14960(m, 8978462, 1196, 8877389)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bp = 0
	Fn14961(m, 3, 102, bp, bp)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	s = 0
	goto e
M:
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = base.I32_rem_u_s(bm, dx)
	k = dy
	goto N
O:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bq {
		goto am
	}
	bG = X
an:
	if Y != 0 {
		goto ao
	}
	bH = 0
ap:
	v = bH
	goto i
am:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = dA
	H = Z
	br = X
	bs = bq
	bt = X
aq:
	if H != 0 {
		goto ar
	}
	ab = -1
as:
	bu = 0
	bv = 16
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = int32(uint32(ac) >> (uint(bv) % 32))
	if ad != 0 {
		goto at
	}
	bw = bu
au:
	bx = 0
	if ad != 0 {
		goto av
	}
	ae = ac
aw:
	af = int32(uint32(ae) >> 8)
	if af != 0 {
		goto ax
	}
	by = bx
ay:
	if af != 0 {
		goto az
	}
	ag = ae
aA:
	ah = int32(uint32(ag) >> 4)
	if ah != 0 {
		goto aB
	}
	bz = 0
aC:
	if ah != 0 {
		goto aD
	}
	ai = ag
aE:
	aj = int32(uint32(ai) >> 2)
	if aj != 0 {
		goto aF
	}
	bA = 0
aG:
	if aj != 0 {
		goto aH
	}
	bB = ai
aI:
	if H != 0 {
		goto aJ
	}
	bC = bw | base.B2i32(ac != bx) | by | bz | bA + base.B2i32(1 < uint32(bB))
aK:
	bD = (ab^-1)&32 + br + bC
	bE = 1
	bF = bs - bE
	if bF != 0 {
		aa = aa + 4
		H = H - bE
		br = bD
		bs = bF
		bt = ab
		goto aq
	}
	bG = bD
	goto an
ar:
	ab = bt
	goto as
at:
	bw = bv
	goto au
av:
	ae = ad
	goto aw
ax:
	by = 8
	goto ay
az:
	ag = af
	goto aA
aB:
	bz = 4
	goto aC
aD:
	ai = ah
	goto aE
aF:
	bA = 2
	goto aG
aH:
	bB = aj
	goto aI
aJ:
	bC = bu
	goto aK
ao:
	bH = bG
	goto ap
P:
	v = 0
	goto i
Q:
	bK = bJ
	goto R
S:
	am = al
	goto T
U:
	bL = 8
	goto V
W:
	ao = an
	goto X
Y:
	bM = 4
	goto Z
aa:
	aq = ap
	goto ab
ac:
	bN = 2
	goto ad
ae:
	bO = ar
	goto af
ag:
	as = 1
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dC == as {
		goto aL
	}
aM:
	bP = 0
aN:
	if bP != 0 {
		goto aO
	}
	dF = Fn14348(m, l0, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	s = dF
	goto e
aL:
	dD = *(*int32)(unsafe.Add(a, uint32(l3)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE == as {
		bP = as
		goto aN
	}
	goto aM
aO:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bQ
	s = 1
	goto e
ah:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bR
	s = 1
	goto e
ai:
	d = 0
	e = c
	goto b
l:
	d = b
	e = 1
	goto b
j:
	ei = Fn14348(m, l0, 1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		d = b
		e = c
		goto b
	}
	goto l
aj:
	bU = 1
	i = bS
	w = bT
	I = k
	at = bU
	bV = v - bU
aP:
	c7 = base.I64_extend_i32_u(I)
	c8 = c7 * c7
	if int64(uint64(c8)>>32) != 0 {
		goto aQ
	}
	bW = base.I32_wrap_i64(c8)
	if at == 0 {
		bX = bW
		goto n
	}
	j = i
	y = w
	z = bW
	b0 = 1
	b1 = 0
aR:
	A = bV - 1
	au = 0
	if A < au {
		av = au
		goto o
	}
	b2 = int32(uint32(A) >> 5)
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dX <= b2 {
		av = au
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+b2<<2)))
	av = int32(uint32(dZ)>>(uint(A)%32)) & 1
o:
	if av != 0 {
		goto aS
	}
	b3 = z
aT:
	o = j
	B = y
	r = b3
	C = b0
p:
	if 0 < A {
		i = o
		w = B
		I = r
		at = C
		bV = A
		goto aP
	}
	if r != 1 {
		goto aU
	}
	if C == 0 {
		aw = o
		goto k
	}
	goto j
q:
	dV = Fn14398(m, x, x, x, b, l4)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		d = b
		e = c
		goto b
	}
	j = x
	y = bY
	z = bZ
	b0 = 0
	b1 = 1
	goto aR
n:
	x = i
	bY = w
	bZ = bX
	goto q
aV:
	bX = 1
	goto n
aQ:
	if at != 0 {
		goto aW
	}
	dR = Fn14431(m, i, I)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		d = b
		e = c
		goto b
	}
	dT = Fn14329(m, 0, w, i, l3, l4)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		d = b
		e = c
		goto b
	}
	x = w
	bY = i
	bZ = 1
	goto q
aW:
	dN = Fn14348(m, i, I)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		d = b
		e = c
		goto b
	}
	dP = Fn14374(m, i, i, b, l4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto aV
	}
	d = b
	e = c
	goto b
aX:
	if b1 == 0 {
		goto aY
	}
	d4 = Fn14431(m, j, z)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 == 0 {
		d = b
		e = c
		goto b
	}
	b4 = 0
	d6 = Fn14329(m, b4, y, j, l3, l4)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != 0 {
		o = y
		B = j
		r = k
		C = b4
		goto p
	}
	d = b
	e = c
	goto b
aS:
	c9 = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(z)
	if base.I32_wrap_i64(int64(uint64(c9)>>32)) != 0 {
		goto aX
	}
	b3 = base.I32_wrap_i64(c9)
	goto aT
aY:
	d0 = Fn14348(m, j, z)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		d = b
		e = c
		goto b
	}
	d2 = Fn14374(m, j, j, b, l4)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		o = j
		B = y
		r = k
		C = 0
		goto p
	}
	d = b
	e = c
	goto b
aU:
	if C != 0 {
		goto aZ
	}
	d8 = Fn14431(m, o, r)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		d = b
		e = c
		goto b
	}
	ea = Fn14329(m, 0, B, o, l3, l4)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		aw = B
		goto k
	}
	d = b
	e = c
	goto b
aZ:
	D = o
	b5 = r
	goto ak
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if b6 != 0 {
		goto a0
	}
	el = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	b7 = el - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = b7
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	em = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	J = *(*int32)(unsafe.Add(a, uint32(em+b7<<2)))
	if uint32(ax) <= uint32(J) {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	K = ax - J
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = b8 - K
	ay = 1
	az = (b8 - ay) & 15
	if K&ay == 0 {
		aA = K
		aB = az
		goto s
	}
	b9 = 1
	ca = K - b9
	if az != 0 {
		aA = ca
		aB = az - b9
		goto s
	}
	en = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eo
	aA = ca
	aB = 15
s:
	if ax == J+ay {
		goto r
	}
	aC = aB
	cb = aA
a1:
	if aC == 0 {
		goto a2
	}
	aD = aC - 1
a3:
	if aD != 0 {
		goto a4
	}
	er = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = es
	cc = 15
a5:
	cd = cb - 2
	if cd != 0 {
		aC = cc
		cb = cd
		goto a1
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = J
	goto m
a0:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = b6 - 1
	goto m
a2:
	ep = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eq
	aD = 15
	goto a3
a4:
	cc = aD - 1
	goto a5
F:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = aF - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eC&4 != 0 {
		goto a6
	}
	if aF == 0 {
		goto a7
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(eE+aG<<2)))
	cx = 0
	cy = 16
	aS = int32(uint32(aR) >> (uint(cy) % 32))
	if aS != 0 {
		goto a8
	}
	cz = cx
a9:
	if aS != 0 {
		goto ba
	}
	aT = aR
bb:
	aU = int32(uint32(aT) >> 8)
	if aU != 0 {
		goto bc
	}
	cA = 0
bd:
	if aU != 0 {
		goto be
	}
	aV = aT
bf:
	aW = int32(uint32(aV) >> 4)
	if aW != 0 {
		goto bg
	}
	cB = 0
bh:
	if aW != 0 {
		goto bi
	}
	aX = aV
bj:
	aY = int32(uint32(aX) >> 2)
	if aY != 0 {
		goto bk
	}
	cC = 0
bl:
	if aY != 0 {
		goto bm
	}
	cD = aX
bn:
	l = aG<<5 | base.B2i32(aR != cx) | cz | cA | cB | cC + base.B2i32(1 < uint32(cD))
t:
	if l == 0 {
		goto bo
	}
	h = g + 12
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cG
	n = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cG
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(h))) = n
	aZ = g + 32
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 0
	da = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(aZ))) = da
	Fn14317(m, l4)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	E = Fn14319(m, l4)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	t = Fn14319(m, l4)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = t
	if t == 0 {
		f = p
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if eN != 0 {
		goto bp
	}
	eQ = Fn14415(m, g+12, l3)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if 0 < eQ {
		goto u
	}
	f = p
c:
	if l4 != 0 {
		goto bq
	}
v:
	V = g + 12
	if V == 0 {
		goto w
	}
	Fn14339(m, V)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	Fn14339(m, g+32)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(V)+48)))
	if fv&1 == 0 {
		goto w
	}
	Fn15841(m, V, 8978789, 40)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
w:
	W = f
	goto f
a6:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < cf {
		goto br
	}
	cv = aE
bs:
	if aF != 0 {
		goto bt
	}
	cw = 0
bu:
	l = cw
	goto t
br:
	eD = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = eD
	L = aG
	cg = aE
	ch = cf
	ci = aE
bv:
	if L != 0 {
		goto bw
	}
	aI = -1
bx:
	cj = 0
	ck = 16
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	aK = int32(uint32(aJ) >> (uint(ck) % 32))
	if aK != 0 {
		goto by
	}
	cl = cj
bz:
	cm = 0
	if aK != 0 {
		goto bA
	}
	aL = aJ
bB:
	aM = int32(uint32(aL) >> 8)
	if aM != 0 {
		goto bC
	}
	cn = cm
bD:
	if aM != 0 {
		goto bE
	}
	aN = aL
bF:
	aO = int32(uint32(aN) >> 4)
	if aO != 0 {
		goto bG
	}
	co = 0
bH:
	if aO != 0 {
		goto bI
	}
	aP = aN
bJ:
	aQ = int32(uint32(aP) >> 2)
	if aQ != 0 {
		goto bK
	}
	cp = 0
bL:
	if aQ != 0 {
		goto bM
	}
	cq = aP
bN:
	if L != 0 {
		goto bO
	}
	cr = cl | base.B2i32(aJ != cm) | cn | co | cp + base.B2i32(1 < uint32(cq))
bP:
	cs = (aI^-1)&32 + cg + cr
	ct = 1
	cu = ch - ct
	if cu != 0 {
		aH = aH + 4
		L = L - ct
		cg = cs
		ch = cu
		ci = aI
		goto bv
	}
	cv = cs
	goto bs
bw:
	aI = ci
	goto bx
by:
	cl = ck
	goto bz
bA:
	aL = aK
	goto bB
bC:
	cn = 8
	goto bD
bE:
	aN = aM
	goto bF
bG:
	co = 4
	goto bH
bI:
	aP = aO
	goto bJ
bK:
	cp = 2
	goto bL
bM:
	cq = aQ
	goto bN
bO:
	cr = cj
	goto bP
bt:
	cw = cv
	goto bu
a7:
	l = 0
	goto t
a8:
	cz = cy
	goto a9
ba:
	aT = aS
	goto bb
bc:
	cA = 8
	goto bd
be:
	aV = aU
	goto bf
bg:
	cB = 4
	goto bh
bi:
	aX = aW
	goto bj
bk:
	cC = 2
	goto bl
bm:
	cD = aY
	goto bn
bo:
	N = 1
	eF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eF == N {
		goto bQ
	}
bR:
	cE = 0
bS:
	if cE != 0 {
		goto bT
	}
	eI = Fn14348(m, l0, 1)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	W = eI
	goto f
bQ:
	eG = *(*int32)(unsafe.Add(a, uint32(l3)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if eH == N {
		cE = N
		goto bS
	}
	goto bR
bT:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cF
	W = N
	goto f
u:
	eU = Fn14384(m, t, l1, l3, l4)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		f = p
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eW == 0 {
		goto bU
	}
	if 671 < l {
		F = 6
		goto g
	}
	if 239 < l {
		F = 5
		goto g
	}
	if 79 < l {
		F = 4
		goto g
	}
	if l < 24 {
		a3 = 1
		goto bV
	}
	F = 3
g:
	eX = Fn14416(m, E, t, t, g+12, l4)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		f = p
		goto c
	}
	a0 = 2
	a1 = g - -64
bW:
	cI = a1 + 4
	a2 = Fn14319(m, l4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = a2
	if a2 == 0 {
		goto bX
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	e1 = Fn14416(m, a2, e0, E, g+12, l4)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 == 0 {
		goto bY
	}
	if int32(uint32(a0)>>(uint(F-1)%32)) == 0 {
		a0 = a0 + 1
		a1 = cI
		goto bW
	}
	a3 = F
bV:
	if l2 == l0 {
		goto bZ
	}
	G = l2
b0:
	cJ = 0
	e6 = Fn14348(m, l0, 1)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		f = cJ
		goto c
	}
	a5 = l - 1
	cK = cJ
b1:
	cL = 1
	cM = cK & cL
	a6 = a5 - cL
	q = a5
b2:
	a7 = 0
	if q < a7 {
		a8 = a7
		goto x
	}
	cN = int32(uint32(q) >> 5)
	e8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if e8 <= cN {
		a8 = a7
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(G)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+cN<<2)))
	a8 = int32(uint32(fa)>>(uint(q)%32)) & 1
x:
	if a8 != 0 {
		goto b3
	}
	if cM != 0 {
		goto b4
	}
b5:
	bd = 1
	if q == 0 {
		f = bd
		goto c
	}
	a6 = a6 - bd
	q = q - bd
	goto b2
b6:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	eS = Fn14415(m, g+12, E)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS <= 0 {
		f = p
		goto c
	}
	goto u
bp:
	eO = Fn14344(m, E, l3)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO != 0 {
		goto b6
	}
	f = p
	goto c
bU:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cH
	f = 1
	goto c
bZ:
	a4 = Fn14319(m, l4)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if a4 == 0 {
		goto b7
	}
	e4 = Fn14344(m, a4, l2)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 != 0 {
		G = a4
		goto b0
	}
	f = 0
	goto c
bY:
	f = 0
	goto c
bX:
	f = 0
	goto c
b7:
	f = 0
	goto c
b8:
	f = cX
	goto c
y:
	fi = *(*int32)(unsafe.Add(a, uint32(g - -64 + cU<<2)))
	fj = Fn14416(m, l0, l0, fi, g+12, l4)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto b9
	}
	cX = 1
	cY = q + (bc ^ -1)
	if 0 <= cY {
		a5 = cY
		cK = cX
		goto b1
	}
	goto b8
ca:
	cV = bc + 1
cb:
	fg = Fn14416(m, l0, l0, l0, g+12, l4)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg != 0 {
		goto cc
	}
	f = 0
	goto c
cd:
	f = 0
	goto c
b3:
	O = 0
	if base.B2i32(uint32(a3) < 2) == O {
		goto ce
	}
	bc = O
	cU = O
cf:
	if cM == 0 {
		goto y
	}
	goto ca
ce:
	cO = 1
	u = a6
	P = O
	Q = cO
	R = cO
cg:
	if 0 <= u {
		goto ch
	}
	cS = P
	cT = R
ci:
	bc = cS
	cU = cT >> 1
	goto cf
ch:
	a9 = 0
	if u < a9 {
		S = a9
		goto z
	}
	cP = int32(uint32(u) >> 5)
	fb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if fb <= cP {
		S = a9
		goto z
	}
	fc = *(*int32)(unsafe.Add(a, uint32(G)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+cP<<2)))
	S = int32(uint32(fd)>>(uint(u)%32)) & 1
z:
	if S != 0 {
		goto cj
	}
	ba = R
ck:
	if S != 0 {
		goto cl
	}
	bb = P
cm:
	cQ = 1
	cR = Q + cQ
	if a3 != cR {
		u = u - cQ
		P = bb
		Q = cR
		R = ba
		goto cg
	}
	cS = bb
	cT = ba
	goto ci
cj:
	ba = int32(int64(R<<(uint(Q-P)%32)) | int64(int32(1)))
	goto ck
cl:
	bb = Q
	goto cm
b4:
	fe = Fn14416(m, l0, l0, l0, g+12, l4)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		goto cd
	}
	goto b5
cc:
	cW = cV - 1
	if cW != 0 {
		cV = cW
		goto cb
	}
	goto y
b9:
	f = 0
	goto c
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if cZ != 0 {
		goto cn
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	c0 = fl - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = c0
	be = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	T = *(*int32)(unsafe.Add(a, uint32(fm+c0<<2)))
	if uint32(be) <= uint32(T) {
		goto A
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	U = be - T
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = c1 - U
	bf = 1
	bg = (c1 - bf) & 15
	if U&bf == 0 {
		bh = U
		bi = bg
		goto B
	}
	c2 = 1
	c3 = U - c2
	if bg != 0 {
		bh = c3
		bi = bg - c2
		goto B
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fo
	bh = c3
	bi = 15
B:
	if be == T+bf {
		goto A
	}
	bj = bi
	c4 = bh
co:
	if bj == 0 {
		goto cp
	}
	bk = bj - 1
cq:
	if bk != 0 {
		goto cr
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fs
	c5 = 15
cs:
	c6 = c4 - 2
	if c6 != 0 {
		bj = c5
		c4 = c6
		goto co
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = T
	goto v
cn:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = cZ - 1
	goto v
cp:
	fp = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fq
	bk = 15
	goto cq
cr:
	c5 = bk - 1
	goto cs
}
func Fn14549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aD, d, aE, s, aF, aG, aH, N, aI, F, aJ, W, aK, X, Y int32
	var aL, aM, Z, aN, aa, aO, ab, aP, f, O, ac, aQ, aR, aS, ad, aT int32
	var aU, ae, G, aV, aW, aX, af, i, t, aY, aZ, a0, a1, a2, H, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, n, o, p, bb, bc, bd, q, be, bf int32
	var bg, ag, bh, I, j, P, bi, bj, bk, bl, Q, bm, ah, bn, bo, bp int32
	var bq, ai, u, J, br, bs, bt, v, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, aj, ak, bG, al, bH, bI, am, bJ, g, an, w, bK int32
	var ao, bL, ap, aq, bM, bN, ar, bO, as, x, K, bP, bQ, bR, at, bS int32
	var bT, R, bU, au, bV, av, k, bW, bX, bY, S, bZ, aw, b0, l, b1 int32
	var ax, h, b2, b3, b4, T, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, ay, cj, ck, cl, U, cm, cn, co, az, cp, y, z int32
	var A, cq, cr, cs, ct, cu, cv, c, cw, cx, cy, aA, cz, cA, B, V int32
	var cB, cC, cD, cE, cF, cG, cH, aB, cI, cJ, cK, r, cL, cM, L, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, C int32
	var D, c3, c4, c5, E, c6, c7, aC, c8, c9, da, db, dc, e int32
	b = 0
	aD = m.G0
	d = aD - 16
	m.G0 = d
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aE {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	case 5:
		goto r
	}
	Fn14959(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn14960(m, 8974657, 1070, 8451179)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aC = 0
	Fn14961(m, 46, 154, aC, aC)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	e = b
b:
	m.G0 = d + 16
	return e
s:
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn14085(m, c9, l, U)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn15057(m, k)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn15059(m, h)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	e = 1
	goto b
r:
	cv = m.G0
	c = cv - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cw != 5 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	V = Fn14543(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cD = Fn14551(m, l1, cC)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		E = b
		goto e
	}
	cF = Fn14542(m, l1, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		E = b
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)+36))
	aB = 0
	cI = Fn15443(m, cH, aB, c+12, aB, c+8)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI <= 0 {
		E = b
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = Fn15838(m, cK, 8981880, 344)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = Fn15838(m, cM, 8981880, 345)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if r == 0 {
		C = r
		D = b
		goto f
	}
	if L == 0 {
		C = r
		D = b
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)+36))
	cP = Fn15443(m, cO, r, c+12, L, c+8)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP <= 0 {
		C = r
		D = b
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn14085(m, cR, r, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(V)+20))
	cX = Fn14534(m, c+4, c, L, cU, cV, cW, B, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto u
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+32))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14085(m, cZ, c0, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	C = 0
	D = 1
f:
	Fn15841(m, C, 8981880, 362)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15843(m, L, c4, 8981880, 363)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	E = D
e:
	m.G0 = c + 16
	e = E
	goto b
q:
	ct = Fn14575(m, l0, l1, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e = ct
	goto b
p:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	if l0 != 0 {
		goto v
	}
	w = an
w:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = Fn16077(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if ao == 1059 {
		goto x
	}
	ap = 0
y:
	if ao == 23 {
		goto z
	}
	aq = ap
A:
	switch aq - 1 {
	case 0, 1:
		goto B
	default:
	}
	Fn14959(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn14960(m, 8974657, 57, 8808534)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 46, 107, ar, ar)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	e = b
	goto b
o:
	bd = m.G0
	q = bd - 16
	m.G0 = q
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if be != 1 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(I)+16))
	P = Fn14543(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bk = Fn14551(m, l1, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		g = b
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bm == -1 {
		goto D
	}
	Fn14959(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn14960(m, 8981903, 454, 8451375)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 46, 196, am, am)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	g = b
c:
	m.G0 = q + 16
	e = g
	goto b
n:
	if l0 != 0 {
		goto E
	}
	s = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF != 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = Fn16077(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if W == 1059 {
		goto H
	}
	X = 0
I:
	if W == 23 {
		goto J
	}
	Y = X
K:
	switch Y - 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8974657, 57, 8808534)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 46, 107, Z, Z)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = b
g:
	O = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if O != 0 {
		goto N
	}
	if s == 0 {
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = aS
P:
	aT = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if s == 0 {
		goto Q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ae = aU
R:
	G = Fn15646(m, ad, aT, ae)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if G == 0 {
		goto S
	}
	aW = Fn14979(m, G)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 < aW {
		i = G
		goto k
	}
	af = 0
	n = G
	o = af
	p = af
d:
	Fn15645(m, n)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 0
	Fn15841(m, p, 8974657, 583)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = o
	goto b
E:
	s = l0 + 8
	goto F
G:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8974657, 543, 8451275)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 46, 124, N, N)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		e = N
		goto b
	}
a:
	return 0
M:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ab == 0 {
		f = b
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	f = aP
	goto g
L:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == 0 {
		f = b
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	f = aO
	goto g
H:
	X = 2
	goto I
J:
	Y = 1
	goto K
k:
	t = 0
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = Fn14984(m, i, t, d+4, aY, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		n = i
		o = t
		p = t
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = Fn15838(m, a2, 8974657, 568)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if H == 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a6 = Fn14984(m, i, H, d+4, a4, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 <= 0 {
		n = i
		o = t
		p = H
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn14085(m, a8, H, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	n = i
	o = 1
	p = 0
	goto d
N:
	ac = 0
	aQ = Fn14542(m, l1, ac)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		i = O
		goto k
	}
	n = O
	o = 0
	p = ac
	goto d
O:
	ad = 0
	goto P
Q:
	ae = 0
	goto R
S:
	e = 0
	goto b
T:
	n = i
	o = t
	p = 0
	goto d
C:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8981903, 430, 8451375)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 46, 181, ag, ag)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	g = b
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2
	ah = Fn14131(m, 23345444)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ah
	if ah == 0 {
		g = b
		goto c
	}
	bo = Fn14542(m, l1, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		g = b
		goto c
	}
	if j == 0 {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = bq
V:
	if ai <= 0 {
		g = 1
		goto c
	}
	u = 0
W:
	J = 0
	if j == J {
		v = J
		goto i
	}
	if u < 0 {
		v = J
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if br <= u {
		v = J
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+u<<2)))
	v = bt
i:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bw = Fn15428(m, bu, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw <= 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+20))
	bA = Fn14539(m, q+12, q+8, by, bz, I, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Fn14085(m, bC, bD, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aj = 1
	ak = u + aj
	if j == 0 {
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	al = bG
Y:
	if ak < al {
		u = ak
		goto W
	}
	g = aj
	goto c
U:
	ai = -1
	goto V
Z:
	g = 0
	goto c
l:
	goto Z
X:
	al = -1
	goto Y
v:
	w = l0 + 8
	goto w
B:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as == 0 {
		e = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if x == 0 {
		e = b
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bP == 0 {
		goto aa
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)+20))
	switch bT - 16 {
	case 0:
		R = 9065930
		goto j
	default:
	case 8:
		goto ab
	case 16:
		goto ac
	}
ad:
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8974657, 907, 8451343)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 46, 118, S, S)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aw = 0
	y = aw
	z = aw
	A = S
h:
	Fn15057(m, y)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn15841(m, A, 8974657, 942)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15059(m, z)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e = 0
	goto b
x:
	ap = 2
	goto y
z:
	aq = 1
	goto A
aa:
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8974657, 901, 8451343)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	at = 0
	Fn14961(m, 46, 130, at, at)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = b
	goto b
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	l = Fn15838(m, b0+8, 8974657, 912)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if l == 0 {
		goto af
	}
	h = Fn15058(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if h == 0 {
		goto ag
	}
	Fn15117(m, h)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	b8 = Fn15070(m, h, k, b7, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cc = Fn15065(m, h, l, d+12, ca, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cf = Fn15068(m, h, l+ce, d+8)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto ah
	}
m:
	Fn14959(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn14960(m, 8974657, 926, 8451343)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ay = 0
	Fn14961(m, 46, 159, ay, ay)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	y = k
	z = h
	A = l
	goto h
j:
	if w == 0 {
		goto ai
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	au = bU
aj:
	if w == 0 {
		goto ak
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	av = bV
al:
	k = Fn15078(m, au, R, av)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if k != 0 {
		goto ae
	}
	goto ad
ac:
	R = 9065943
	goto j
ab:
	R = 9065966
	goto j
ai:
	au = 0
	goto aj
ak:
	av = 0
	goto al
af:
	ax = 0
	y = k
	z = ax
	A = ax
	goto h
ag:
	Fn14959(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14960(m, 8974657, 918, 8451343)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 46, 524294, T, T)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	y = k
	z = T
	A = l
	goto h
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = ck + cl
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	cm = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if U == cm+8 {
		goto s
	}
	Fn14959(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn14960(m, 8974657, 931, 8451343)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	az = 0
	Fn14961(m, 46, 159, az, az)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	y = k
	z = h
	A = l
	goto h
t:
	Fn14959(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn14960(m, 8981880, 327, 8451306)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aA = 0
	Fn14961(m, 46, 197, aA, aA)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	E = b
	goto e
u:
	C = 0
	D = b
	goto f
}
func Fn14642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, ba, bb, s, bc, bd, be, bf, k, G, H, ar, Q, bg, R, as int32
	var S, T, bh, at, bi, au, t, U, bj, bk, bl, av, V, bm, bn, bo int32
	var l, bp, n, b, bq, br, bs, aw, bt, ax, o, c, bu, bv, bw, bx int32
	var by, bz, W, bA, u, bB, bC, bD, bE, bF, bG, ay, bH, az, f, bI int32
	var aA, aB, X, Y, bJ, bK, bL, aC, p, bM, bN, aD, bO, aE, bP, bQ int32
	var bR, Z, g, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, aF, aG int32
	var v, I, b3, b4, b5, w, b6, b7, aa, d, b8, b9, ca, cb, aH, cc int32
	var ab, cd, ce, cf, h, cg, aI, x, J, ch, ci, cj, y, aJ, aK, aL int32
	var ac, q, ad, z, aM, ae, aN, aO, K, L, aP, aQ, ck, aR, aS, cl int32
	var aT, aU, cm, af, A, cn, aV, co, cp, cq, aW, cr, ag, cs, ct, cu int32
	var cv, cw, cx, cy, r, e, cz, aX, cA, aY, cB, ah, aZ, a0, cC, cD int32
	var N, cE, cF, cG, ai, aj, cH, cI, cJ, B, cK, cL, cM, a1, cN, cO int32
	var a2, cP, O, a3, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, a4, c8, a5, i, c9, da, C, D, P, E int32
	var F, ak, al, am, an, ao, db, a6, ap, a7, a8, dc, a9, aq, dd, de int32
	var df, dg, dh int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bd, bn, bu, by, bM, bQ, bT, bY, b0, b6, cZ, c6, dd, df
	j = 0
	ba = m.G0
	m.G0 = ba - 32
	bb = m.G0
	if bb < j {
		goto v
	}
	s = Fn15765(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn14963(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if l1 != 0 {
		n = l1
		goto m
	}
	bf = m.G0
	k = bf - 16
	m.G0 = k
	G = 9099247
	H = 0
	Fn27733(m)
	a = m.M
	ar = Fn27947(m, G, 61)
	a = m.M
	if G == ar {
		goto w
	}
	Q = ar - G
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[76]))))
	if bg != 0 {
		t = H
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[77]))
	if R == 0 {
		t = H
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if as == 0 {
		t = H
		goto d
	}
	S = as
	T = R + 4
x:
	bh = Fn27958(m, G, S, Q)
	a = m.M
	if bh == 0 {
		goto y
	}
z:
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if au != 0 {
		S = au
		T = T + 4
		goto x
	}
	t = H
d:
	U = t
A:
	if U != 0 {
		goto B
	}
	bl = Fn27955(m, 8702326)
	a = m.M
	av = bl + 13
	V = Fn15838(m, av, 8985552, 671)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if V == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 8769108
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 9215187
	*(*int32)(unsafe.Add(a, uint32(k))) = 8702326
	bn = Fn14270(m, V, av, 8558870, k)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	l = V
n:
	m.G0 = k + 16
	if l == 0 {
		goto D
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bp != 0 {
		n = l
		goto m
	}
	ak = l3
	al = 1
	am = l
	an = j
	ao = s
o:
	Fn15841(m, am, 8985552, 193)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a6 = ak
	ap = al
	a7 = an
	a8 = ao
E:
	Fn14628(m, a7)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if a8 != 0 {
		goto F
	}
	a9 = 1
G:
	if a6&2 != 0 {
		goto H
	}
	aq = ap
I:
	if 0 < aq {
		goto J
	}
	df = Fn14966(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
p:
	dh = m.G0
	m.G0 = dh + 32
	return aq
v:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
m:
	b = Fn14627(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if b == 0 {
		C = l3
		D = j
		P = n
		E = b
		F = s
		goto g
	}
	br = Fn14629(m, b, n)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br <= 0 {
		goto K
	}
	o = m.G0
	c = o + -64
	m.G0 = c
	if b == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	bu = Fn14963(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn14625(m, b, 0, 8554285, o+-4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn14964(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < bw {
		goto M
	}
	bK = Fn15765(m, W)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aC = base.B2i32(bK == 0)
N:
	if aC != 0 {
		goto O
	}
	p = l3 & -24
P:
	bM = Fn14963(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if l2 != 0 {
		goto Q
	}
R:
	aE = Fn14624(m, b, 0, 8769012)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if aE != 0 {
		Z = aE
		goto q
	}
S:
	bQ = Fn14964(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	i = 1
b:
	m.G0 = c - -64
	c9 = Fn15765(m, l0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	C = l3
	D = i
	P = n
	E = b
	F = c9
g:
	if l1 != 0 {
		a6 = C
		ap = D
		a7 = E
		a8 = F
		goto E
	}
	ak = C
	al = D
	am = P
	an = E
	ao = F
	goto o
w:
	U = 0
	goto A
T:
	t = at + 1
	goto d
y:
	at = S + Q
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bi == 61 {
		goto T
	}
	goto z
B:
	bj = Fn15852(m, U, 8985552, 652)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	l = bj
	goto n
C:
	l = 0
	goto n
D:
	ak = l3
	al = j
	am = 0
	an = j
	ao = s
	goto o
K:
	if l3&16 == 0 {
		C = l3
		D = j
		P = n
		E = b
		F = s
		goto g
	}
	aw = Fn14952(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aw < 0 {
		goto U
	}
	ax = 8388607
V:
	C = l3
	D = base.B2i32(ax&aw == 114)
	P = n
	E = b
	F = s
	goto g
U:
	ax = 2147483647
	goto V
L:
	i = 1
	goto b
M:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = 0
	if W != 0 {
		Y = W
		goto r
	}
	bB = Fn16044(m, 25696244, 10066)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		f = u
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, _consts[78]))
	if bD == 0 {
		f = u
		goto e
	}
	bE = Fn16044(m, 25696252, 10067)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		f = u
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, _consts[79]))
	if bG == 0 {
		f = u
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(ay) <= 255 {
		goto W
	}
	az = 0
X:
	f = az
e:
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	aA = bI & 1
	if aA != 0 {
		goto Y
	}
	aB = f
Z:
	if f != 0 {
		goto aa
	}
	X = aB
ab:
	if f != 0 {
		Y = X
		goto r
	}
	if aA == 0 {
		goto ac
	}
	Y = X
r:
	*(*int32)(unsafe.Add(a, uint32(Y)+160)) = base.B2i32(u < bA)
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aC = base.B2i32(bJ <= 0)
	goto N
W:
	bH = *(*int32)(unsafe.Add(a, uint32(ay<<3)+uint32(_consts[82])))
	az = bH
	goto X
Y:
	aB = 25696076
	goto Z
aa:
	X = f
	goto ab
O:
	p = l3
	goto P
q:
	g = Fn14623(m, b, Z)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if g == 0 {
		goto ad
	}
	b0 = Fn14964(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if g == 0 {
		goto ae
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = b2
af:
	if aF <= 0 {
		i = 1
		goto b
	}
	aG = p & 4
	v = 0
ag:
	I = 0
	if g == I {
		w = I
		goto h
	}
	if v < 0 {
		w = I
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b3 <= v {
		w = I
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+v<<2)))
	w = b5
h:
	b6 = Fn14963(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = Fn16044(m, 25696032, 9588)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if ca&1 == 0 {
		goto c
	}
	cb = Fn27955(m, d)
	a = m.M
	aH = Fn27943(m, d, 46, cb+1)
	a = m.M
	if aH != 0 {
		goto ah
	}
	cc = Fn27955(m, d)
	a = m.M
	ab = cc
ai:
	cd = Fn16044(m, 25696040, 9589)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, _consts[84]))
	if cf == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, _consts[85]))
	if h == 0 {
		goto aj
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = cg
ak:
	if aI <= 0 {
		goto s
	}
	x = 0
al:
	J = 0
	if h == J {
		y = J
		goto j
	}
	if x < 0 {
		y = J
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if ch <= x {
		y = J
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+x<<2)))
	y = cj
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ab == 0 {
		goto am
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aK == 0 {
		goto an
	}
	aL = 1
	ac = aJ + aL
	q = d
	ad = ab - aL
	z = aK
ao:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if z != aM {
		K = q
		L = z
		goto k
	}
	if aM == 0 {
		K = q
		L = z
		goto k
	}
	if ad == 0 {
		K = q
		L = z
		goto k
	}
	ae = 1
	aN = q + ae
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aO != 0 {
		ac = ac + ae
		q = aN
		ad = ad - ae
		z = aO
		goto ao
	}
	K = aN
	L = 0
k:
	aP = K
	aQ = L
ap:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aR = aQ - ck
aq:
	if aR != 0 {
		goto ar
	}
	r = y
as:
	e = Fn15838(m, 24, 8985552, 400)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if e != 0 {
		goto at
	}
au:
	if aG != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn14960(m, 8985552, 246, 8641204)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	Fn14961(m, 14, 109, 8948779, o+-16)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
c:
	if p&1 != 0 {
		goto t
	}
	cZ = Fn14966(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	i = -1
	goto b
Q:
	aD = Fn14624(m, b, 0, l2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aD != 0 {
		Z = aD
		goto q
	}
	if p&32 == 0 {
		goto S
	}
	goto R
ad:
	if p&4 == 0 {
		goto av
	}
	bY = Fn14964(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	i = 0
	goto b
av:
	bT = Fn14966(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn14960(m, 8985552, 127, 8936975)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	Fn14961(m, 14, 124, 8560144, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	i = 0
	goto b
ae:
	aF = -1
	goto af
aw:
	i = 1
	goto b
t:
	c6 = Fn14964(m)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a4 = v + 1
	if g == 0 {
		goto ax
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = c8
ay:
	if a4 < a5 {
		v = a4
		goto ag
	}
	goto aw
az:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c1 + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	*(*int32)(unsafe.Add(a, _consts[86])) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn16037(m, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn16448(m, ai)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto t
ah:
	ab = aH - d
	goto ai
i:
	if p&8 == 0 {
		goto aA
	}
aB:
	if aG != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn14960(m, 8985552, 236, 8641204)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	Fn14961(m, 14, 113, 8560359, o+-48)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto c
s:
	goto i
aj:
	aI = -1
	goto ak
am:
	aR = 0
	goto aq
an:
	aP = d
	aQ = 0
	goto ap
ar:
	aS = x + 1
	if h == 0 {
		goto aC
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = cl
aD:
	if aS < aT {
		x = aS
		goto al
	}
	goto s
aC:
	aT = -1
	goto aD
aA:
	aU = Fn14601(m, b, aa, 8738387)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aU != 0 {
		goto aE
	}
	af = d
aF:
	A = Fn14662(m, 0, af)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if A == 0 {
		ag = 110
		goto u
	}
	aV = Fn14663(m, A, 8474805)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aV == 0 {
		ag = 112
		goto u
	}
	cp = Fn14663(m, A, 8739249)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aW = Fn14641(m, A, d, aV, cp)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aW != 0 {
		r = aW
		goto as
	}
	ag = 0
u:
	Fn14661(m, A)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn14960(m, 8985552, 291, 8632577)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	Fn14961(m, 14, ag, 8560118, o+-32)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aB
aE:
	af = aU
	goto aF
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	aX = Fn15852(m, d, 8985552, 405)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX
	aY = Fn15852(m, aa, 8985552, 406)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	if aX == ah {
		goto f
	}
	if aY == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aZ == 0 {
		goto aG
	}
	a0 = 1
	cC = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC <= 0 {
		O = a0
		goto l
	}
	N = a0
aH:
	cE = Fn16044(m, 25696040, 9589)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		O = N
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, _consts[84]))
	if cG == 0 {
		O = N
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, _consts[86]))
	if ai == 0 {
		goto aI
	}
	cI = Fn16443(m, ai)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	B = cI
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	if B == 0 {
		goto aK
	}
	cK = Fn16457(m, B, e)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto az
	}
	Fn16448(m, B)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a1 = 443
aL:
	Fn14959(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn14960(m, 8985552, a1, 8474617)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a2 = 0
	Fn14961(m, 14, 524303, a2, a2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	O = N
l:
	if O == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a3 == 0 {
		goto f
	}
	m.T0[a3].(func(*base.Module, int32))(m, e)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
f:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15841(m, cR, 8985552, 463)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15841(m, cT, 8985552, 464)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn15841(m, e, 8985552, 465)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto au
aG:
	N = 0
	goto aH
aI:
	aj = Fn16444(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if aj != 0 {
		goto aM
	}
aN:
	B = aj
	goto aJ
aM:
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = 9590
	goto aN
aK:
	a1 = 436
	goto aL
ax:
	a5 = -1
	goto ay
F:
	a9 = ap
	goto G
H:
	aq = a9
	goto I
J:
	dd = Fn14964(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn15360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ca, b, cb, ah, cc, ai, s, d, aj, cd, ce, F, A, G, cf, ak int32
	var cg, al, am, o, ch, p, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, t, e, r, H, y, B, az, C, D, ci, aA, cj, aB, aC int32
	var ck, aD, aE, cl, aF, I, cm, J, aG, aH, K, L, aI, z, aJ, E int32
	var aK, cn, N, co, cp, aL, cq, aM, cr, cs, O, aN, aO, n, ct, aP int32
	var u, v, aQ, cu, cv int32
	var cw, cx, aR, cy, cz, q, aS, cA, cB, aT, cC, cD, aU, cE, cF, aV int64
	var cG, cH, aW, cI, cJ, aX, cK, cL, aY, cM, cN, aZ, cO, cP, a0, cQ int64
	var cR, a1, cS, cT, a2, cU, cV, a3, a4, cW, a5, cX, a6, a7, a8, a9 int64
	var ba, c, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, cY, cZ, w, P, c0, c1, Q, c2 int64
	var c3, R, c4, c5, S, c6, c7, bx, c8, c9, T, da, db, U, dc, dd int64
	var f, g, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, de, df int64
	var h, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, V, dw, dx, W, dy, dz, X, dA, dB, Y, dC, dD, bK, dE, dF int64
	var Z, dG, dH, aa, dI, dJ, i, j, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, dK, dL, x, ab, dM, dN, ac, dO, dP, ad, dQ, dR int64
	var ae, dS, dT, bX, dU, dV, af, dW, dX, ag, dY, dZ, k, l, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, d0, d1, d2, d3, d4, d5 int64
	var d6, d7 int64
	_, _ = cb, ct
	ca = m.G0
	b = ca - 336
	m.G0 = b
	cb = 23437280
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = *(*int32)(unsafe.Add(a, _consts[88]))
	ai = ah + cc
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	cw = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	aR = cw + (cx + base.I64_extend_i32_u(base.B2i32(uint32(ai) < uint32(ah))))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aR)
	cy = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	q = 32
	aS = cy + (cz + int64(uint64(aR)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aS)
	cA = int64(*(*uint32)(unsafe.Add(a, _consts[91])))
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	aT = cA + (cB + int64(uint64(aS)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aT)
	cC = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	aU = cC + (cD + int64(uint64(aT)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aU)
	cE = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	aV = cE + (cF + int64(uint64(aU)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aV)
	cG = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	aW = cG + (cH + int64(uint64(aV)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aW)
	cI = int64(*(*uint32)(unsafe.Add(a, _consts[95])))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	aX = cI + (cJ + int64(uint64(aW)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aX)
	cK = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+32)))
	aY = cK + (cL + int64(uint64(aX)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aY)
	cM = int64(*(*uint32)(unsafe.Add(a, _consts[97])))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
	aZ = cM + (cN + int64(uint64(aY)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aZ)
	cO = int64(*(*uint32)(unsafe.Add(a, _consts[98])))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+40)))
	a0 = cO + (cP + int64(uint64(aZ)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(a0)
	cQ = int64(*(*uint32)(unsafe.Add(a, _consts[99])))
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+44)))
	a1 = cQ + (cR + int64(uint64(a0)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(a1)
	cS = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+48)))
	a2 = cS + (cT + int64(uint64(a1)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(a2)
	cU = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+52)))
	a3 = cU + (cV + int64(uint64(a2)>>(uint(q)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(a3)
	Fn15354(m, b, b, 23415392, base.I32_wrap_i64(int64(uint64(a3)>>(uint(q)%64))))
	a = m.M
	s = l0 + 128
	d = l0 - -64
	aj = 0
	cd = m.G0
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	F = aj - ce&1
	*(*int32)(unsafe.Add(a, uint32(cd-16)+12)) = F
	A = aj
	a4 = 0
b:
	G = b + A
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	a5 = base.I64_extend_i32_u(cf&F) + (a4 + cW)
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(a5)
	ak = G + 4
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	a6 = 32
	a7 = base.I64_extend_i32_u(cg&F) + (cX + int64(uint64(a5)>>(uint(a6)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ak))) = uint32(a7)
	a8 = int64(uint64(a7) >> (uint(a6) % 64))
	al = A + 8
	if al != 56 {
		A = al
		a4 = a8
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 31
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = am<<(uint(o)%32) | int32(uint32(ch)>>(uint(p)%32))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an<<(uint(o)%32) | int32(uint32(ao)>>(uint(p)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao<<(uint(o)%32) | int32(uint32(am)>>(uint(p)%32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap<<(uint(o)%32) | int32(uint32(an)>>(uint(p)%32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq<<(uint(o)%32) | int32(uint32(ap)>>(uint(p)%32))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar<<(uint(o)%32) | int32(uint32(aq)>>(uint(p)%32))
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as<<(uint(o)%32) | int32(uint32(ar)>>(uint(p)%32))
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at<<(uint(o)%32) | int32(uint32(as)>>(uint(p)%32))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au<<(uint(o)%32) | int32(uint32(at)>>(uint(p)%32))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av<<(uint(o)%32) | int32(uint32(au)>>(uint(p)%32))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw<<(uint(o)%32) | int32(uint32(av)>>(uint(p)%32))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax<<(uint(o)%32) | int32(uint32(aw)>>(uint(p)%32))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_wrap_i64(a8)<<(uint(o)%32) | int32(uint32(ay)>>(uint(p)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay<<(uint(o)%32) | int32(uint32(ax)>>(uint(p)%32))
	t = b + 192
	e = b + 128
	r = 18
c:
	if r != 18 {
		goto d
	}
e:
	H = r - 1
	y = 0
f:
	B = y * 90
	az = B + (r + 53)
	C = 3
	D = 536870908
	ci = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(az)>>(uint(C)%32))&D)))
	aA = B + (r + 35)
	cj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aA)>>(uint(C)%32))&D)))
	aB = 2
	aC = B + (r + 17)
	ck = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aC)>>(uint(C)%32))&D)))
	aD = 1
	aE = B + H
	cl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aE)>>(uint(C)%32))&D)))
	aF = int32(uint32(ci)>>(uint(az)%32))<<(uint(C)%32)&8 | (int32(uint32(cj)>>(uint(aA)%32))<<(uint(aB)%32)&4 | (int32(uint32(ck)>>(uint(aC)%32))<<(uint(aD)%32)&aB | int32(uint32(cl)>>(uint(aE)%32))&aD))
	I = B + (r + 71)
	if uint32(I) <= 445 {
		goto g
	}
	J = aF
h:
	aG = 0
	base.MemoryFill(m, b - -64, aG, int32(192))
	aH = int32(uint32(J)>>4) - 1
	K = l1 + y*3072
	L = (aH ^ J) & 15
	aI = aG
i:
	if L != 0 {
		goto j
	}
	z = 255
k:
	aJ = z ^ -1
	E = 0
l:
	aK = E + K
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
	N = b - -64 + E
	co = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cp = co | z&cn
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aJ
	aL = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL))))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aJ
	aM = N + aL
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cs = cr | cq&z
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cs)
	O = E + 2
	if O != 192 {
		E = O
		goto l
	}
	aN = 1
	aO = aI + aN
	if aO != 16 {
		K = O + K
		L = L - aN
		aI = aO
		goto i
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+64))
	c = base.I64_extend_i32_s(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bb = c & (ba ^ a9)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9 ^ bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba ^ bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	be = c & (bd ^ bc)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc ^ be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd ^ be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bh = c & (bg ^ bf)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg ^ bh
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf ^ bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+152))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bk = c & (bj ^ bi)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi ^ bk
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj ^ bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bn = c & (bm ^ bl)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl ^ bn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm ^ bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bq = c & (bp ^ bo)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo ^ bq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp ^ bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bt = c & (bs ^ br)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br ^ bt
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs ^ bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	bw = c & (bv ^ bu)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu ^ bw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv ^ bw
	n = b + 256
	ct = 23437216
	cY = *(*int64)(unsafe.Add(a, _consts[104]))
	cZ = *(*int64)(unsafe.Add(a, uint32(t)))
	w = 144115188075855870
	P = cY - cZ + w
	*(*int64)(unsafe.Add(a, uint32(n))) = P
	c0 = *(*int64)(unsafe.Add(a, _consts[105]))
	c1 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	Q = c0 - c1 + w
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = Q
	c2 = *(*int64)(unsafe.Add(a, _consts[106]))
	c3 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	R = c2 - c3 + w
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = R
	c4 = *(*int64)(unsafe.Add(a, _consts[107]))
	c5 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	S = c4 - c5 + w
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = S
	c6 = *(*int64)(unsafe.Add(a, _consts[108]))
	c7 = *(*int64)(unsafe.Add(a, uint32(t)+32))
	bx = c6 - c7 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = bx
	c8 = *(*int64)(unsafe.Add(a, _consts[109]))
	c9 = *(*int64)(unsafe.Add(a, uint32(t)+40))
	T = c8 - c9 + w
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = T
	da = *(*int64)(unsafe.Add(a, _consts[110]))
	db = *(*int64)(unsafe.Add(a, uint32(t)+48))
	U = da - db + w
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = U
	dc = *(*int64)(unsafe.Add(a, uint32(t)+56))
	dd = *(*int64)(unsafe.Add(a, _consts[111]))
	f = 72057594037927935
	g = 56
	by = R&f + int64(uint64(Q)>>(uint(g)%64))
	bz = S&f + int64(uint64(R)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = int64(uint64(by)>>(uint(g)%64)) + bz&f
	bA = Q&f + int64(uint64(P)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = by&f + int64(uint64(bA)>>(uint(g)%64))
	bB = U&f + int64(uint64(T)>>(uint(g)%64))
	bC = dd - dc + w
	bD = int64(uint64(U)>>(uint(g)%64)) + bC&f
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = int64(uint64(bB)>>(uint(g)%64)) + bD&f
	bE = int64(uint64(bC) >> (uint(g) % 64))
	bF = P&f + bE
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bA&f + int64(uint64(bF)>>(uint(g)%64))
	bG = int64(uint64(bD) >> (uint(g) % 64))
	*(*int64)(unsafe.Add(a, uint32(n))) = bG + bF&f
	bH = bE + bx
	bI = T&f + int64(uint64(bH)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = bB&f + int64(uint64(bI)>>(uint(g)%64))
	bJ = bH&f + int64(uint64(S)>>(uint(g)%64)) + bG
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = bI&f + int64(uint64(bJ)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = bJ&f + int64(uint64(bz)>>(uint(g)%64))
	de = *(*int64)(unsafe.Add(a, uint32(b)+192))
	df = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	h = c ^ -1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = de&h | df&c
	dg = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dg&h | dh&c
	di = *(*int64)(unsafe.Add(a, uint32(b)+208))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = di&h | dj&c
	dk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dk&h | dl&c
	dm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dm&h | dn&c
	do = *(*int64)(unsafe.Add(a, uint32(b)+232))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = do&h | dp&c
	dq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dq&h | dr&c
	ds = *(*int64)(unsafe.Add(a, uint32(b)+248))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ds&h | dt&c
	aP = 0
	if base.B2i32(y == aP)&base.B2i32(r == 18) == aP {
		goto m
	}
	u = b - -64
	du = *(*int64)(unsafe.Add(a, uint32(u)))
	dv = *(*int64)(unsafe.Add(a, uint32(e)))
	V = du + dv
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	dw = *(*int64)(unsafe.Add(a, uint32(u)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = dw + dx
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
	dy = *(*int64)(unsafe.Add(a, uint32(u)+16))
	dz = *(*int64)(unsafe.Add(a, uint32(e)+16))
	X = dy + dz
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	dA = *(*int64)(unsafe.Add(a, uint32(u)+24))
	dB = *(*int64)(unsafe.Add(a, uint32(e)+24))
	Y = dA + dB
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	dC = *(*int64)(unsafe.Add(a, uint32(u)+32))
	dD = *(*int64)(unsafe.Add(a, uint32(e)+32))
	bK = dC + dD
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bK
	dE = *(*int64)(unsafe.Add(a, uint32(u)+40))
	dF = *(*int64)(unsafe.Add(a, uint32(e)+40))
	Z = dE + dF
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	dG = *(*int64)(unsafe.Add(a, uint32(u)+48))
	dH = *(*int64)(unsafe.Add(a, uint32(e)+48))
	aa = dG + dH
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aa
	dI = *(*int64)(unsafe.Add(a, uint32(u)+56))
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+56))
	i = 72057594037927935
	j = 56
	bL = X&i + int64(uint64(W)>>(uint(j)%64))
	bM = Y&i + int64(uint64(X)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(bL)>>(uint(j)%64)) + bM&i
	bN = W&i + int64(uint64(V)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bL&i + int64(uint64(bN)>>(uint(j)%64))
	bO = aa&i + int64(uint64(Z)>>(uint(j)%64))
	bP = dI + dJ
	bQ = int64(uint64(aa)>>(uint(j)%64)) + bP&i
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = int64(uint64(bO)>>(uint(j)%64)) + bQ&i
	bR = int64(uint64(bP) >> (uint(j) % 64))
	bS = V&i + bR
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bN&i + int64(uint64(bS)>>(uint(j)%64))
	bT = int64(uint64(bQ) >> (uint(j) % 64))
	*(*int64)(unsafe.Add(a, uint32(d))) = bT + bS&i
	bU = bR + bK
	bV = Z&i + int64(uint64(bU)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bO&i + int64(uint64(bV)>>(uint(j)%64))
	bW = bU&i + int64(uint64(Y)>>(uint(j)%64)) + bT
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bV&i + int64(uint64(bW)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bW&i + int64(uint64(bM)>>(uint(j)%64))
	v = b - -64
	dK = *(*int64)(unsafe.Add(a, uint32(e)))
	dL = *(*int64)(unsafe.Add(a, uint32(v)))
	x = 144115188075855870
	ab = dK - dL + x
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	dM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(v)+8))
	ac = dM - dN + x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	dO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	dP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	ad = dO - dP + x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dR = *(*int64)(unsafe.Add(a, uint32(v)+24))
	ae = dQ - dR + x
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	dS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	dT = *(*int64)(unsafe.Add(a, uint32(v)+32))
	bX = dS - dT + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bX
	dU = *(*int64)(unsafe.Add(a, uint32(e)+40))
	dV = *(*int64)(unsafe.Add(a, uint32(v)+40))
	af = dU - dV + x
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = af
	dW = *(*int64)(unsafe.Add(a, uint32(e)+48))
	dX = *(*int64)(unsafe.Add(a, uint32(v)+48))
	ag = dW - dX + x
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ag
	dY = *(*int64)(unsafe.Add(a, uint32(v)+56))
	dZ = *(*int64)(unsafe.Add(a, uint32(e)+56))
	k = 72057594037927935
	l = 56
	bY = ad&k + int64(uint64(ac)>>(uint(l)%64))
	bZ = ae&k + int64(uint64(ad)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = int64(uint64(bY)>>(uint(l)%64)) + bZ&k
	b0 = ac&k + int64(uint64(ab)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY&k + int64(uint64(b0)>>(uint(l)%64))
	b1 = ag&k + int64(uint64(af)>>(uint(l)%64))
	b2 = dZ - dY + x
	b3 = int64(uint64(ag)>>(uint(l)%64)) + b2&k
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = int64(uint64(b1)>>(uint(l)%64)) + b3&k
	b4 = int64(uint64(b2) >> (uint(l) % 64))
	b5 = ab&k + b4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0&k + int64(uint64(b5)>>(uint(l)%64))
	b6 = int64(uint64(b3) >> (uint(l) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6 + b5&k
	b7 = b4 + bX
	b8 = af&k + int64(uint64(b7)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b1&k + int64(uint64(b8)>>(uint(l)%64))
	b9 = b7&k + int64(uint64(ae)>>(uint(l)%64)) + b6
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b8&k + int64(uint64(b9)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b9&k + int64(uint64(bZ)>>(uint(l)%64))
	Fn15342(m, l0+192, d, l0)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = d0
	d1 = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = d2
	d3 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = d3
	d4 = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(s))) = d7
n:
	aQ = y + 1
	if aQ != 5 {
		y = aQ
		goto f
	}
	if H != 0 {
		r = H
		goto c
	}
	Fn15844(m, b - -64, 192)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn15844(m, b, 56)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.G0 = b + 336
	return
d:
	Fn15359(m, l0, l0, 0)
	a = m.M
	goto e
g:
	cm = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(I)>>3)&536870908)))
	J = int32(uint32(cm)>>(uint(I)%32))<<4&16 | aF
	goto h
j:
	z = 0
	goto k
m:
	Fn15361(m, l0, b - -64, base.B2i32(y == 4)&base.B2i32(r != 1))
	a = m.M
	goto n
a:
	return
}
func Fn16129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, d9, d, bP, ea, eb, bQ, ec, f, a1, j, ed, g, ee, bR, ef int32
	var eg, bS, eh, ei, ej, ek, el, b, Y, em, F, en, eo, au, ep, G int32
	var Z, eq, bT, aa, bU, er, es, et, bV, av, bW, bX, eu, ev, bY, H int32
	var ew, a2, bZ, b0, a3, I, a4, ab, b1, a5, b2, b3, aw, ax, b4, b5 int32
	var ex, a6, b6, b7, a7, J, a8, ac, b8, a9, b9, ca, ay, az, cb, cc int32
	var ey, cd, ez, ad, ae, eA, ce, af, cf, eB, eC, eD, cg, aA, ch, ci int32
	var eE, eF, cj, K, eG, ba, ck, cl, bb, L, bc, ag, cm, bd, cn, co int32
	var aB, aC, cp, cq, eH, be, cr, cs, bf, N, bg, ah, ct, bh, cu, cv int32
	var aD, aE, cw, cx, eI, cy, eJ, eK, eL, cz, eM, cA, cB, eN, O, bi int32
	var eO, eP, cC, eQ, bj, eR, eS, eT, eU, eV, eW, eX, l, c, aF, aG int32
	var aH, aI, cD, P, cE, eY, cF, cG, cH, aJ, cI, B, bk, bl, cJ, eZ int32
	var bm, e0, w, cK, cL, cM, bn, Q, bo, ai, cN, bp, cO, cP, aK, aL int32
	var cQ, cR, e1, bq, aj, e2, cS, ak, cT, e3, e4, e5, cU, aM, cV, cW int32
	var e6, e7, cX, R, e8, cY, e9, cZ, fa, fb, c0, fc, c1, c2, c3, fd int32
	var c4, c5, br, S, bs, al, c6, bt, c7, c8, aN, aO, c9, da, fe, db int32
	var bu, dc, bv, T, bw, am, dd, bx, de, df, aP, aQ, dg, dh, ff, di int32
	var dj, dk, dl, by, U, bz, an, dm, bA, dn, do, aR, aS, dp, dq, fg int32
	var fh, fi, dr, fj, ds, dt, fk, fl, du, fm, fn, fo, dv, dw, fp, fq int32
	var fr, dx, fs, h, i, C, ft, fu, bB, fv, fw, fx, V, fy, fz, dy int32
	var fA, e, fB, fC, fD, bC, fE, D, fF, bD, aT, W, dz, fG, dA, dB int32
	var fH, dC, ao, fI, dD, E, ap, bE, dE, q, aU, r, aV, aq, bF, X int32
	var dF, dG, bG, aW, aX, dH, bH, bI, bJ, dI, dJ, bK, x, ar, y, aY int32
	var dK, bL, aZ, bM, dL, n, o, p, fJ, fK, fL, dM, dN, dO, dP, dQ int32
	var bN, fM, fN, dR, fO, fP, fQ, fR, dS, bO, as, fS, fT, fU, fV, dT int32
	var fW, at, fX, fY, dU, dV, fZ, f0, f1, dW, f2, f3, f4, a0, f5, f6 int32
	var f7, z, s, t, u, A, v, f8, dX, dY, dZ, d0, f9, ga, d1, gb int32
	var d2, d3, d4, d5, gc, d6, d7, d8, gd, ge, gf, gg int32
	_, _, _ = fv, gd, gf
	k = 0
	d9 = m.G0
	d = d9 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	bP = 6
	if l5&bP == bP {
		goto G
	}
	f = l5 & 1
	if f != 0 {
		goto H
	}
	a1 = 23329356
I:
	j = Fn14229(m, a1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	g = Fn14229(m, a1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if g != 0 {
		goto J
	}
	bR = 0
K:
	if bR == 0 {
		goto L
	}
	if f != 0 {
		goto M
	}
	ek = Fn15838(m, 256, 8987103, 782)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	b = ek
N:
	if b == 0 {
		aF = k
		aG = g
		aH = f
		aI = j
		goto e
	}
	Y = Fn14246(m, l0, b, 255)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if Y <= 0 {
		goto s
	}
	F = l5 & -5
	if uint32(Y) < 4 {
		G = Y
		goto t
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if en^48111|(eo^191) != 0 {
		G = Y
		goto t
	}
	au = Y - 3
	if au != 0 {
		goto O
	}
P:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(b+au))) = uint8(ep)
	G = au
t:
	if F&2 != 0 {
		goto Q
	}
	if F&4 != 0 {
		goto R
	}
	av = 0
S:
	bW = b + av
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	switch bX - 10 {
	case 0, 3:
		H = av
		goto f
	default:
	}
	eu = Fn15798(m, base.I32_extend8_s(bX), 64)
	a = m.M
	if eu != 0 {
		goto T
	}
U:
	bY = av + 1
	if G != bY {
		av = bY
		goto S
	}
V:
	H = G
f:
	ew = 10
	*(*uint16)(unsafe.Add(a, uint32(b+H))) = uint16(ew)
	a2 = H + 1
	bZ = 9293999
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b0 == 0 {
		goto W
	}
	a3 = b + 1
	I = bZ
	a4 = 10
	ab = b0
X:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ab != b1 {
		aw = I
		ax = ab
		goto i
	}
	if b1 == 0 {
		aw = I
		ax = ab
		goto i
	}
	if a4 == 0 {
		aw = I
		ax = ab
		goto i
	}
	a5 = 1
	b2 = I + a5
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if b3 != 0 {
		a3 = a3 + a5
		I = b2
		a4 = a4 - a5
		ab = b3
		goto X
	}
	aw = b2
	ax = 0
i:
	b4 = aw
	b5 = ax
Y:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if b5-ex != 0 {
		goto u
	}
	if a2 < 6 {
		goto u
	}
	a6 = b + a2 - 6
	b6 = 9343155
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if b7 == 0 {
		goto Z
	}
	a7 = a6 + 1
	J = b6
	a8 = 5
	ac = b7
aa:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ac != b8 {
		ay = J
		az = ac
		goto j
	}
	if b8 == 0 {
		ay = J
		az = ac
		goto j
	}
	if a8 == 0 {
		ay = J
		az = ac
		goto j
	}
	a9 = 1
	b9 = J + a9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if ca != 0 {
		a7 = a7 + a9
		J = b9
		a8 = a8 - a9
		ac = ca
		goto aa
	}
	ay = b9
	az = 0
j:
	cb = ay
	cc = az
ab:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc-ey == 0 {
		cA = a6
		cB = a2
		goto v
	}
u:
	cd = Fn14246(m, l0, b, 255)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if cd <= 0 {
		goto s
	}
	ad = cd
ac:
	if F&2 != 0 {
		goto ad
	}
	if F&4 != 0 {
		goto ae
	}
	aA = 0
af:
	ch = b + aA
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	switch ci - 10 {
	case 0, 3:
		K = aA
		goto g
	default:
	}
	eE = Fn15798(m, base.I32_extend8_s(ci), 64)
	a = m.M
	if eE != 0 {
		goto ag
	}
ah:
	cj = aA + 1
	if ad != cj {
		aA = cj
		goto af
	}
ai:
	K = ad
g:
	eG = 10
	*(*uint16)(unsafe.Add(a, uint32(b+K))) = uint16(eG)
	ba = K + 1
	ck = 9293999
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cl == 0 {
		goto aj
	}
	bb = b + 1
	L = ck
	bc = 10
	ag = cl
ak:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ag != cm {
		aB = L
		aC = ag
		goto k
	}
	if cm == 0 {
		aB = L
		aC = ag
		goto k
	}
	if bc == 0 {
		aB = L
		aC = ag
		goto k
	}
	bd = 1
	cn = L + bd
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if co != 0 {
		bb = bb + bd
		L = cn
		bc = bc - bd
		ag = co
		goto ak
	}
	aB = cn
	aC = 0
k:
	cp = aB
	cq = aC
al:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if cq-eH != 0 {
		goto w
	}
	if ba < 6 {
		goto w
	}
	be = b + ba - 6
	cr = 9343155
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if cs == 0 {
		goto am
	}
	bf = be + 1
	N = cr
	bg = 5
	ah = cs
an:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ah != ct {
		aD = N
		aE = ah
		goto l
	}
	if ct == 0 {
		aD = N
		aE = ah
		goto l
	}
	if bg == 0 {
		aD = N
		aE = ah
		goto l
	}
	bh = 1
	cu = N + bh
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cv != 0 {
		bf = bf + bh
		N = cu
		bg = bg - bh
		ah = cv
		goto an
	}
	aD = cu
	aE = 0
l:
	cw = aD
	cx = aE
ao:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cx-eI == 0 {
		cA = be
		cB = ba
		goto v
	}
w:
	cy = Fn14246(m, l0, b, 255)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if 0 < cy {
		ad = cy
		goto ac
	}
s:
	Fn14959(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	Fn14960(m, 8987103, 790, 8823850)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cz = 0
	Fn14961(m, 9, 108, cz, cz)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if f == 0 {
		goto x
	}
ap:
	Fn15848(m, b, 256, 8987103, 811)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	d1 = 0
	Fn15048(m, d1)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	d2 = d1
	d3 = 0
	d4 = g
	d5 = j
aq:
	Fn15848(m, d3, 0, 8987103, 1025)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	d6 = d2
	d7 = d4
	d8 = d5
ar:
	gd = Fn14230(m, d8)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = Fn14230(m, d7)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	m.G0 = d + 16
	return d6
y:
	Fn15841(m, dY, 8987103, 1025)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	d6 = dX
	d7 = dZ
	d8 = d0
	goto ar
c:
	Fn15048(m, z)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if A != 0 {
		d2 = s
		d3 = t
		d4 = u
		d5 = v
		goto aq
	}
	dX = s
	dY = t
	dZ = u
	d0 = v
	goto y
as:
	P = 1
	cE = Fn14246(m, l0, c, 255)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if cE <= 0 {
		goto z
	}
	cF = cE
	cG = k
	cH = k
	aJ = j
	cI = k
at:
	B = cF
	bk = cG
	bl = cI
	cJ = cH
au:
	if B == 254 {
		goto av
	}
	bm = 0
aw:
	if bk == 0 {
		goto ax
	}
	w = bk
ay:
	if w == 1 {
		goto az
	}
	cK = l5
aA:
	cL = 9294925
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cM == 0 {
		goto aB
	}
	bn = c + 1
	Q = cL
	bo = 8
	ai = cM
aC:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ai != cN {
		aK = Q
		aL = ai
		goto m
	}
	if cN == 0 {
		aK = Q
		aL = ai
		goto m
	}
	if bo == 0 {
		aK = Q
		aL = ai
		goto m
	}
	bp = 1
	cO = Q + bp
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cP != 0 {
		bn = bn + bp
		Q = cO
		bo = bo - bp
		ai = cP
		goto aC
	}
	aK = cO
	aL = 0
m:
	cQ = aK
	cR = aL
aD:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if cR-e1 != 0 {
		goto aE
	}
	bq = F
aF:
	if bq&2 != 0 {
		goto aG
	}
	if bq&4 != 0 {
		goto aH
	}
	aM = 0
aI:
	cV = c + aM
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	switch cW - 10 {
	case 0, 3:
		R = aM
		goto h
	default:
	}
	e6 = Fn15798(m, base.I32_extend8_s(cW), 64)
	a = m.M
	if e6 != 0 {
		goto aJ
	}
aK:
	cX = aM + 1
	if B != cX {
		aM = cX
		goto aI
	}
aL:
	R = B
h:
	e8 = 10
	*(*uint16)(unsafe.Add(a, uint32(c+R))) = uint16(e8)
	cY = R + 1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e9 == 10 {
		goto aM
	}
	c4 = 9294925
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c5 == 0 {
		goto aN
	}
	br = c + 1
	S = c4
	bs = 8
	al = c5
aO:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if al != c6 {
		aN = S
		aO = al
		goto n
	}
	if c6 == 0 {
		aN = S
		aO = al
		goto n
	}
	if bs == 0 {
		aN = S
		aO = al
		goto n
	}
	bt = 1
	c7 = S + bt
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if c8 != 0 {
		br = br + bt
		S = c7
		bs = bs - bt
		al = c8
		goto aO
	}
	aN = c7
	aO = 0
n:
	c9 = aN
	da = aO
aP:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if da-fe == 0 {
		goto aQ
	}
	if bl != 0 {
		goto aR
	}
	fn = Fn14245(m, aJ, c)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn < 0 {
		h = g
		i = j
		C = P
		goto d
	}
	if w == 2 {
		goto aS
	}
	dv = 0
aT:
	dw = Fn14246(m, l0, c, 255)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if 0 < dw {
		B = dw
		bk = w
		bl = dv
		cJ = bm
		goto au
	}
z:
	Fn14959(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	Fn14960(m, 8987103, 854, 8995599)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	dx = 0
	Fn14961(m, 9, 102, dx, dx)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	h = g
	i = j
	C = P
d:
	if f != 0 {
		goto aU
	}
	Fn15841(m, c, 8987103, 930)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
aV:
	bB = 0
	if C != 0 {
		goto aW
	}
	fv = Fn14237(m, h, 115, 0, d+4)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(fx)))
	if V < 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	if V == 0 {
		goto aY
	}
	e = Fn15047(m)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if e == 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	D = 0
	fF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	aT = e + 4
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W <= D {
		ao = D
		goto o
	}
	dz = W + aT
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(dz-1))))
	if fG != 61 {
		ao = 0
		goto o
	}
	dA = 1
	if W == dA {
		ao = dA
		goto o
	}
	dB = 2
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(dz-dB))))
	if fH == 61 {
		goto a0
	}
	dC = 1
a1:
	ao = dC
o:
	if V == 0 {
		goto a2
	}
	if V <= 0 {
		goto a3
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+88)))
	if fI&2 != 0 {
		goto a4
	}
	dD = 23375472
a5:
	E = -1
	ap = bD
	bE = bD
	dE = V
	q = W
	aU = ao
	r = D
a6:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	if aV < 0 {
		n = q
		o = r
		p = E
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aV+dD))))
	if aq == 255 {
		n = q
		o = r
		p = E
		goto b
	}
	if aV == 61 {
		goto a7
	}
	if aU <= 0 {
		goto a8
	}
	if aq&236 != 224 {
		n = q
		o = r
		p = E
		goto b
	}
	bF = aU
a9:
	if 2 < bF {
		n = q
		o = r
		p = E
		goto b
	}
	X = bF
ba:
	dF = 242
	dG = base.B2i32(aq != dF)
	if aq == dF {
		bK = ap
		x = q
		ar = X
		y = r
		aY = dG
		goto A
	}
	if aq&236 != 224 {
		goto bb
	}
	bG = q
bc:
	if bG == 64 {
		goto bd
	}
	bH = ap
	bI = bG
	bJ = r
be:
	dI = 1
	dJ = dE - dI
	if dJ != 0 {
		ap = bH
		bE = bE + dI
		dE = dJ
		q = bI
		aU = X
		r = bJ
		goto a6
	}
	bK = bH
	x = bI
	ar = X
	y = bJ
	aY = dG
A:
	if x <= 0 {
		aZ = x
		bM = y
		goto B
	}
	if x&3 == 0 {
		goto bf
	}
	if aY == 0 {
		n = x
		o = y
		p = -1
		goto b
	}
	aZ = x
	bM = y
B:
	dL = 0
	n = aZ
	o = bM
	p = aY & (base.B2i32(ar == dL) | base.B2i32(aZ != dL))
b:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if 0 <= p {
		goto bg
	}
bh:
	Fn14959(m)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	Fn14960(m, 8987103, 996, 8419687)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dR = 0
	Fn14961(m, 9, 100, dR, dR)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	z = e
	s = D
	t = l
	u = h
	A = f
	v = i
	goto c
e:
	cD = 0
	z = cD
	s = cD
	t = aF
	u = aG
	A = aH
	v = aI
	goto c
G:
	Fn14959(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn14960(m, 8987103, 955, 8419687)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bQ = 0
	Fn14961(m, 9, 524550, bQ, bQ)
	a = m.M
	ec = m.ExcPending
	if ec == 0 {
		aF = k
		aG = k
		aH = l5 & 1
		aI = k
		goto e
	}
a:
	return 0
H:
	a1 = 23329412
	goto I
J:
	bR = j
	goto K
L:
	Fn14959(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn14960(m, 8987103, 963, 8419687)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bS = 0
	Fn14961(m, 9, 524320, bS, bS)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aF = k
	aG = g
	aH = f
	aI = j
	goto e
M:
	ei = Fn15838(m, 256, 8987103, 782)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b = ei
	goto N
C:
	if c != 0 {
		goto as
	}
	aF = l
	aG = g
	aH = f
	aI = j
	goto e
bi:
	if O != 0 {
		goto bj
	}
bk:
	Fn15841(m, b, 8987103, 811)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = Fn15838(m, 256, 8987103, 846)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	l = bi
	c = eW
	goto C
bl:
	bj = Fn15838(m, O, 8987103, 804)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if bj == 0 {
		goto ap
	}
	if O != 0 {
		goto bm
	}
bn:
	Fn15848(m, b, 256, 8987103, 811)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = Fn15838(m, 256, 8987103, 846)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	l = bj
	c = eT
	goto C
x:
	Fn15841(m, b, 8987103, 811)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cC = 0
	Fn15048(m, cC)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	dX = cC
	dY = 0
	dZ = g
	d0 = j
	goto y
v:
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(eN)
	O = cB - 16
	if f != 0 {
		goto bl
	}
	bi = Fn15838(m, O, 8987103, 804)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if bi != 0 {
		goto bi
	}
	goto x
O:
	base.MemoryCopy(m, b, b+3, au)
	goto P
Q:
	Z = G
bo:
	eq = int32(*(*int8)(unsafe.Add(a, uint32(b+Z))))
	if 32 < eq {
		goto bp
	}
	if 0 < Z {
		Z = Z - 1
		goto bo
	}
	bT = -1
bq:
	H = bT + 1
	goto f
bp:
	bT = Z
	goto bq
R:
	aa = 0
br:
	bU = b + aa
	er = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	es = Fn15798(m, er, 1024)
	a = m.M
	if es == 0 {
		H = aa
		goto f
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	switch et - 10 {
	case 0, 3:
		H = aa
		goto f
	default:
	}
	bV = aa + 1
	if G != bV {
		aa = bV
		goto br
	}
	goto V
T:
	ev = 32
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(ev)
	goto U
W:
	b4 = bZ
	b5 = 0
	goto Y
Z:
	cb = b6
	cc = 0
	goto ab
ad:
	ae = ad
bs:
	eA = int32(*(*int8)(unsafe.Add(a, uint32(b+ae))))
	if 32 < eA {
		goto bt
	}
	if 0 < ae {
		ae = ae - 1
		goto bs
	}
	ce = -1
bu:
	K = ce + 1
	goto g
bt:
	ce = ae
	goto bu
ae:
	af = 0
bv:
	cf = b + af
	eB = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	eC = Fn15798(m, eB, 1024)
	a = m.M
	if eC == 0 {
		K = af
		goto g
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	switch eD - 10 {
	case 0, 3:
		K = af
		goto g
	default:
	}
	cg = af + 1
	if ad != cg {
		af = cg
		goto bv
	}
	goto ai
ag:
	eF = 32
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(eF)
	goto ah
aj:
	cp = ck
	cq = 0
	goto al
am:
	cw = cr
	cx = 0
	goto ao
bm:
	base.MemoryCopy(m, bj, b+11, O)
	goto bn
bj:
	base.MemoryCopy(m, bi, b+11, O)
	goto bk
av:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+253)))
	bm = base.B2i32(eZ != 10)
	goto aw
ax:
	e0 = Fn27941(m, c, 58, B)
	a = m.M
	w = base.B2i32(e0 != 0)
	goto ay
az:
	cK = F
	goto aA
aB:
	cQ = cL
	cR = 0
	goto aD
aE:
	bq = cK
	goto aF
aG:
	aj = B
bw:
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(c+aj))))
	if 32 < e2 {
		goto bx
	}
	if 0 < aj {
		aj = aj - 1
		goto bw
	}
	cS = -1
by:
	R = cS + 1
	goto h
bx:
	cS = aj
	goto by
aH:
	ak = 0
bz:
	cT = c + ak
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	e4 = Fn15798(m, e3, 1024)
	a = m.M
	if e4 == 0 {
		R = ak
		goto h
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	switch e5 - 10 {
	case 0, 3:
		R = ak
		goto h
	default:
	}
	cU = ak + 1
	if B != cU {
		ak = cU
		goto bz
	}
	goto aL
aJ:
	e7 = 32
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(e7)
	goto aK
aM:
	if cJ&1 != 0 {
		c1 = w
		c2 = aJ
		goto D
	}
	cZ = 2
	if w != cZ {
		c1 = cZ
		c2 = g
		goto D
	}
	Fn14959(m)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	Fn14960(m, 8987103, 883, 8995599)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	c0 = 0
	Fn14961(m, 9, 102, c0, c0)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	h = g
	i = j
	C = P
	goto d
D:
	c3 = Fn14246(m, l0, c, 255)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if 0 < c3 {
		cF = c3
		cG = c1
		cH = bm
		aJ = c2
		cI = bl
		goto at
	}
	goto z
aN:
	c9 = c4
	da = 0
	goto aP
aQ:
	db = c + 9
	bu = Fn27955(m, l)
	a = m.M
	if bu == 0 {
		goto bA
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if dc == 0 {
		goto bB
	}
	bv = c + 10
	T = l
	bw = bu - 1
	am = dc
bC:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if am != dd {
		aP = T
		aQ = am
		goto p
	}
	if dd == 0 {
		aP = T
		aQ = am
		goto p
	}
	if bw == 0 {
		aP = T
		aQ = am
		goto p
	}
	bx = 1
	de = T + bx
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if df != 0 {
		bv = bv + bx
		T = de
		bw = bw - bx
		am = df
		goto bC
	}
	aP = de
	aQ = 0
p:
	dg = aP
	dh = aQ
bD:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	di = dh - ff
bE:
	if di == 0 {
		goto bF
	}
bG:
	Fn14959(m)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Fn14960(m, 8987103, 897, 8995599)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	dr = 0
	Fn14961(m, 9, 102, dr, dr)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	h = g
	i = j
	C = P
	goto d
bH:
	if w != 0 {
		goto bI
	}
	ds = g
bJ:
	if w != 0 {
		goto bK
	}
	dt = aJ
bL:
	h = dt
	i = ds
	C = 0
	goto d
bA:
	di = 0
	goto bE
bB:
	dg = l
	dh = 0
	goto bD
bF:
	dj = db + bu
	dk = 9343155
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if dl == 0 {
		goto bM
	}
	by = dj + 1
	U = dk
	bz = 5
	an = dl
bN:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if an != dm {
		aR = U
		aS = an
		goto q
	}
	if dm == 0 {
		aR = U
		aS = an
		goto q
	}
	if bz == 0 {
		aR = U
		aS = an
		goto q
	}
	bA = 1
	dn = U + bA
	do = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if do != 0 {
		by = by + bA
		U = dn
		bz = bz - bA
		an = do
		goto bN
	}
	aR = dn
	aS = 0
q:
	dp = aR
	dq = aS
bO:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if dq-fg == 0 {
		goto bH
	}
	goto bG
bM:
	dp = dk
	dq = 0
	goto bO
bI:
	ds = j
	goto bJ
bK:
	dt = g
	goto bL
aR:
	Fn14959(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Fn14960(m, 8987103, 907, 8995599)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	du = 0
	Fn14961(m, 9, 102, du, du)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	h = g
	i = j
	C = P
	goto d
aS:
	if 65 < cY {
		h = g
		i = j
		C = P
		goto d
	}
	dv = base.B2i32(cY != 65)
	goto aT
aU:
	Fn15848(m, c, 256, 8987103, 930)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto aV
aW:
	z = bB
	s = 0
	t = l
	u = h
	A = f
	v = i
	goto c
aX:
	Fn14959(m)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Fn14960(m, 8987103, 974, 8419687)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	dy = 0
	Fn14961(m, 9, 100, dy, dy)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	z = bB
	s = 0
	t = l
	u = h
	A = f
	v = i
	goto c
aY:
	z = bB
	s = 0
	t = l
	u = h
	A = f
	v = i
	goto c
aZ:
	Fn14959(m)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	Fn14960(m, 8987103, 985, 8419687)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	bC = 0
	Fn14961(m, 9, 524294, bC, bC)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	z = bC
	s = 0
	t = l
	u = h
	A = f
	v = i
	goto c
bP:
	fP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dS = fQ + fR
	*(*int32)(unsafe.Add(a, uint32(fP))) = dS
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dS
	bO = 0
	as = Fn14237(m, i, 3, bO, bO)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = Fn16137(m, as+1, l5, 1003)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fT
	fV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dT = Fn16137(m, fV, l5, 1004)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dT
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at == 0 {
		a0 = at
		goto r
	}
	if dT == 0 {
		a0 = at
		goto r
	}
	if as != 0 {
		goto bQ
	}
	dV = at
bR:
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(as+dV))) = uint8(fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dW = Fn14239(m, h, f0, f1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dW == f3 {
		goto bS
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = f4
r:
	Fn16138(m, a0, l5, 1019)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn16138(m, f6, l5, 1021)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	z = e
	s = bO
	t = l
	u = h
	A = f
	v = i
	goto c
a0:
	dC = dB
	goto a1
a2:
	n = W
	o = D
	p = D
	goto b
a3:
	bK = bD
	x = W
	ar = ao
	y = D
	aY = 1
	goto A
a4:
	dD = 23375344
	goto a5
a7:
	bF = aU + 1
	goto a9
a8:
	X = 0
	goto ba
bb:
	if 63 < q {
		n = q
		o = r
		p = E
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(q+aT))) = uint8(aV)
	bG = q + 1
	goto bc
bd:
	aW = 0
	aX = Fn15053(m, e, ap, aT, 64, X)
	a = m.M
	if aX < aW {
		n = aW
		o = r
		p = E
		goto b
	}
	dH = 0
	if base.B2i32(aX == dH)&base.B2i32(dH < X) != 0 {
		n = aW
		o = r
		p = E
		goto b
	}
	bH = ap + aX
	bI = aW
	bJ = aX + r
	goto be
bf:
	dK = -1
	bL = Fn15053(m, e, bK, aT, x, ar)
	a = m.M
	if bL < 0 {
		goto bT
	}
	if ar <= 0 {
		goto E
	}
	if bL != 0 {
		goto E
	}
	n = 0
	o = y
	p = dK
	goto b
bT:
	n = 0
	o = y
	p = dK
	goto b
E:
	aZ = 0
	bM = bL + y
	goto B
bg:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dM = d + 8
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	if dO == dN {
		bN = 1
		goto F
	}
	dP = -1
	dQ = Fn15053(m, e, fK+fL, e+4, dO, dP)
	a = m.M
	if dQ < 0 {
		bN = dP
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dQ
	bN = 1
F:
	if 0 <= bN {
		goto bP
	}
	goto bh
bS:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = dW
	z = e
	s = 1
	t = 0
	u = h
	A = f
	v = i
	goto c
bQ:
	fX = Fn14239(m, i, at, as)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as != fX {
		a0 = dU
		goto r
	}
	dV = dU
	goto bR
}
func Fn16165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, aN, b, Z, aO, aP, aa, aQ, aR, aS, aT, aU, ab, x, ac, y int32
	var aV, aW, z, A, B, ad, C, ae, D, aX, aY, E, aZ, af, ag, a0 int32
	var a1, a2, F, a3, ah, l, r, a4, a5, a6, k, ai, aj, G, ak, H int32
	var a7, a8, I, al, J, am, K, a9, ba, L, bb, bc, bd, be, an, bf int32
	var ao, N, bg, bh, bi, O, n, ap, P, bj, bk, bl, bm, bn, o, bo int32
	var bp, bq, aq, Q, br, bs, s, bt, bu, bv, bw, bx, by, ar, bz, bA int32
	var bB, f, bC, as, bD, bE, p, bF, bG, bH, bI, bJ, t, bK, g, at int32
	var bL, bM, bN, bO, bP, au, bQ, bR, bS, bT, bU, bV, bW, av, bX, bY int32
	var R, aw, bZ, b0, S, b1, ax, i, b2, b3, b4, ay, b5, b6, b7, b8 int32
	var b9, ca, az, aA, aB, cb, aC, cc, cd, ce, cf, aD, cg, ch, aE, c int32
	var ci, cj, ck, cl, cm, u, cn, h, co, cp, v, cq, cr, aF, cs, T int32
	var ct, cu, cv, cw, U, cx, cy, cz, cA, cB, V, cC, W, cD, cE, aG int32
	var X, aH, cF, cG, cH, cI, cJ, cK, aI, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, aJ, cT, j, cU, cV, aK, cW, cX, cY, cZ, c0, aL, c1, c2, c3 int32
	var aM, c4, c5, c6, c7, c8, c9, da, Y, db, w, e, dc, dd, de, df int32
	var dg, q int32
	_, _, _ = a1, bk, bp
	d = 0
	aN = m.G0
	b = aN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Z = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 != 0 {
		goto e
	}
	if l3 != 0 {
		goto e
	}
	if l4 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn14960(m, 8975165, 63, 9188283)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 35, 104, aa, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = d
d:
	m.G0 = b + 96
	return q
e:
	if l2 == 0 {
		goto j
	}
	if l3 == 0 {
		goto j
	}
	aR = Fn16836(m, l3, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		q = d
		goto d
	}
	aT = Fn16961(m, l3, 23438188, b+16, b+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto k
	}
	q = d
	goto d
a:
	return 0
l:
	if l4 == 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = a3
u:
	if 0 < ah {
		goto v
	}
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto m
	}
	bg = Fn16167(m, b+84, N, 427, 2048, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto m
	}
	e = d
b:
	Fn16154(m, e)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn16460(m, dd, 10258)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn16460(m, df, 10259)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	q = 0
	goto d
k:
	if l1 == 0 {
		goto x
	}
	A = l1
y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto z
	}
	ad = b + 4
	C = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	if ae == C {
		E = C
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if D == 0 {
		E = C
		goto n
	}
	if ad != 0 {
		goto A
	}
B:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = aY
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = aZ
	ag = E
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = Fn16166(m, b+80, l3, A, a0, ag, af)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	F = A
	goto l
j:
	if l3 == 0 {
		F = l1
		goto l
	}
	goto k
x:
	ab = b + 8
	x = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	if ac == x {
		z = x
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if y == 0 {
		z = x
		goto o
	}
	if ab != 0 {
		goto D
	}
E:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = aW
o:
	A = z
	goto y
D:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV
	goto E
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	af = B
	ag = b + 16
	goto C
A:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX
	goto B
t:
	ah = -1
	goto u
v:
	l = 0
F:
	r = 0
	if l4 == r {
		k = r
		goto f
	}
	if l < 0 {
		k = r
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a4 <= l {
		k = r
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+l<<2)))
	k = a6
f:
	ai = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = b + 92
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(k)+200))
	if ak == G {
		I = G
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if H == 0 {
		I = G
		goto p
	}
	if aj != 0 {
		goto G
	}
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = a8
p:
	al = b + 88
	J = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)+200))
	if am == J {
		L = J
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if K == 0 {
		L = J
		goto q
	}
	if al != 0 {
		goto I
	}
J:
	ba = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = ba
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bd = Fn16166(m, b+80, k, I, bb, L, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		e = d
		goto b
	}
	an = l + 1
	if l4 == 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4)))
	ao = bf
L:
	if an < ao {
		l = an
		goto F
	}
	goto w
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a7
	goto H
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a9
	goto J
K:
	ao = -1
	goto L
m:
	Fn16460(m, N, 10259)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	if l2 == O {
		S = O
		goto r
	}
	n = b + 80
	ap = 0
	P = Fn15417(m, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if P == 0 {
		t = ap
		goto g
	}
	bk = Fn14963(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn16069(m, 427)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	o = Fn15078(m, 0, bm, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn14964(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if o != 0 {
		goto M
	}
	aq = 427
N:
	Q = Fn16177(m, aq, o, l0, -1, 2048, P, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if Q == 0 {
		goto O
	}
	s = Fn14131(m, 23540536)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if s != 0 {
		goto P
	}
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14960(m, 8983641, 237, 9160534)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 35, 524301, ar, ar)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn16143(m, Q)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15057(m, o)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = 0
s:
	Fn14103(m, P)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if f == 0 {
		t = ap
		goto g
	}
	if n == 0 {
		g = f
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if as != 0 {
		goto Q
	}
	p = Fn16444(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if p != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	if p != 0 {
		goto T
	}
U:
	t = f
g:
	Fn16158(m, t)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = 0
h:
	if g == 0 {
		e = d
		goto b
	}
	at = Fn15418(m, l2, 417, -1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if 0 <= at {
		goto V
	}
W:
	au = Fn15418(m, l2, 856, -1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if 0 <= au {
		goto X
	}
Y:
	if F != 0 {
		goto Z
	}
aa:
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av != 0 {
		goto ab
	}
ac:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto ad
	}
	aw = 0
	bZ = Fn16167(m, b+84, R, -1, aw, aw)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		e = d
		goto b
	}
	S = R
r:
	Fn16460(m, S, 10259)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = Fn14131(m, 23540264)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if i == 0 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	b7 = Fn14032(m, b6, 3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto af
	}
ag:
	Fn16154(m, i)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aE = 0
ah:
	c = aE
ai:
	if c == 0 {
		goto aj
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = Fn14092(m, ax, 23540684, ci+20)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto ak
	}
	Fn16460(m, ax, 10258)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	cn = m.G0
	h = cn - 80
	m.G0 = h
	co = *(*int32)(unsafe.Add(a, _consts[120]))
	cp = m.G0
	v = cp - 16
	m.G0 = v
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn14126(m, cq, 23540364)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aF = Fn14131(m, 23540364)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF
	if aF == 0 {
		j = u
		goto c
	}
	T = Fn14086(m, 2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = T
	if T == 0 {
		goto al
	}
	cy = Fn14032(m, T, 2048)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto am
	}
	W = Fn15838(m, 16, 8980704, 428)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = W
	X = 0
	if W == X {
		j = X
		goto c
	}
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+24))
	cH = Fn16293(m, cG, W, aH, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH <= 0 {
		j = X
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aI = v + 12
	if aI != 0 {
		goto an
	}
ao:
	cM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cN = Fn16067(m, co)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn14173(m, cM, cN, 5, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		j = 1
		goto c
	}
	Fn14959(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn14960(m, 8980704, 441, 8971982)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aJ = 0
	Fn14961(m, 35, 524301, aJ, aJ)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	j = 0
c:
	m.G0 = v + 16
	if j == 0 {
		goto ap
	}
	cX = Fn16175(m, c, l0, -1, h+16, h+12, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto aq
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aM = h + 8
	if aM != 0 {
		goto ar
	}
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c7 = Fn14081(m, c5, h+16, c6)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		w = 1
		goto i
	}
	Fn14959(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn14960(m, 8980704, 387, 8971967)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 35, 111, Y, Y)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	w = Y
i:
	m.G0 = h + 80
	if w != 0 {
		q = c
		goto d
	}
	e = c
	goto b
M:
	aq = -1
	goto N
O:
	Fn15057(m, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	f = 0
	goto s
P:
	bu = Fn16067(m, 151)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	Fn15057(m, o)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	f = s
	goto s
Q:
	bD = Fn16457(m, as, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		t = f
		goto g
	}
	g = f
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 10260
	goto S
T:
	bG = Fn16457(m, p, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		g = f
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn16448(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto U
V:
	bM = Fn15419(m, l2, at)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn16816(m, g+8, bM)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		e = d
		goto b
	}
	goto W
X:
	bR = Fn15419(m, l2, au)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn16816(m, g+8, bR)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		e = d
		goto b
	}
	goto Y
Z:
	bV = Fn16164(m, g, F, -1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		e = d
		goto b
	}
	goto aa
ab:
	bX = Fn16163(m, g, b+16, av)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		e = d
		goto b
	}
	goto ac
ad:
	S = 0
	goto r
ae:
	Fn14959(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14960(m, 8976268, 23, 8419428)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ay = 0
	Fn14961(m, 35, 524301, ay, ay)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = 0
	goto ai
af:
	b9 = Fn16067(m, 21)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if aB != 0 {
		goto at
	}
au:
	aC = Fn14086(m, 4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+20)) = aC
	if aC != 0 {
		aE = i
		goto ah
	}
	Fn14959(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn14960(m, 8976268, 39, 8419428)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aD = 0
	Fn14961(m, 35, 524301, aD, aD)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ag
at:
	Fn15841(m, aB, 8987398, 497)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = 0
	goto au
aj:
	e = 0
	goto b
ak:
	Fn16154(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e = 0
	goto b
al:
	Fn14959(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn14960(m, 8980704, 416, 8971982)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 35, 524301, U, U)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	j = U
	goto c
am:
	Fn14959(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn14960(m, 8980704, 420, 8971982)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 35, 524301, V, V)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	j = V
	goto c
an:
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = cL
	goto ao
ap:
	Fn14959(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn14960(m, 8980704, 375, 8971967)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aK = 0
	Fn14961(m, 35, 110, aK, aK)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	w = u
	goto i
aq:
	Fn14959(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn14960(m, 8980704, 382, 8971967)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 35, 109, aL, aL)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	w = u
	goto i
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	*(*int32)(unsafe.Add(a, uint32(aM))) = c4
	goto as
}
func Fn16466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, a6, b, a7, a8, ad, a9, ae, z, af, ag, ah, A, ai, aj, ba int32
	var bb, ak, al, bc, s, bd, B, G, be, H, bf, am, an, bg, ao, bh int32
	var ap, bi, aq, ar, as, I, bj, bk, J, at, K, au, av, i, bl, bm int32
	var L, bn, g, bo, bp, bq, br, bs, aw, bt, bu, bv, ax, j, bw, bx int32
	var by, N, bz, ay, az, bA, bB, bC, bD, O, h, bE, bF, aA, P, bG int32
	var bH, Q, bI, bJ, bK, bL, bM, bN, p, aB, t, c, e, bO, R, bP int32
	var bQ, l, bR, aC, aD, bS, bT, aE, bU, C, n, bV, bW, bX, bY, bZ int32
	var b0, b1, S, b2, b3, b4, b5, T, aF, b6, b7, aG, b8, u, aH, U int32
	var aI, aJ, aK, D, b9, ca, cb, aL, cc, aM, cd, ce, E, V, cf, cg int32
	var ch, ci, cj, aN, aO, ck, cl, d, aP, cm, W, aQ, cn, co, X, aR int32
	var aS, v, cp, aT, cq, aU, Y, cr, cs, ct, cu, cv, cw, cx, aV, cy int32
	var cz, aW, F, w, cA, x, k, o, y, aX, aY, cB, cC, cD, Z, aa int32
	var f, cE, aZ, cF, cG, a0, cH, cI, a1, cJ, a2, cK, cL, a3, cM, ab int32
	var ac, a4, cN, cO, cP, a5, cQ, cR, cS, cT, cU, q int64
	_, _, _, _, _, _, _, _, _, _ = bb, bj, bl, bE, bL, ce, cw, cC, cF, cH
	r = 0
	a6 = m.G0
	b = a6 - 384
	m.G0 = b
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	if l0 == r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8833270
	ae = b + 80
	z = 0
o:
	af = ae + z
	ag = l0 + z
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ah)
	A = z + 1
	if 255 != A {
		z = A
		goto o
	}
	ai = ae + A
	aj = l0 + A
q:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ba)
	bb = Fn27955(m, aj)
	a = m.M
	ak = 58
	al = Fn27947(m, b+80, ak)
	a = m.M
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bc == ak {
		goto r
	}
	s = 0
s:
	if s == 0 {
		I = r
		goto g
	}
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bd)
	B = b + 80
	G = 8833270
t:
	be = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	H = Fn15801(m, be)
	a = m.M
	bf = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	am = Fn15801(m, bf)
	a = m.M
	if H != am {
		ao = am
		goto u
	}
	an = 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bg != 0 {
		B = B + an
		G = G + an
		goto t
	}
	ao = H
u:
	if H-ao == 0 {
		I = r
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if bh != 47 {
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bi = base.B2i32(ap != 47)
	if ap != 47 {
		goto w
	}
	aq = 0
x:
	ar = bi
	as = aq
y:
	*(*int32)(unsafe.Add(a, uint32(as+(b+72)))) = b + 80
	I = ar
g:
	bj = Fn14963(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	J = b + 20
	at = b + 72
	K = r
	au = I
	av = 1
z:
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	bl = Fn14963(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	L = 0
	bn = m.G0
	g = bn - 112
	m.G0 = g
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = a4
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	bo = Fn16044(m, 25699416, 10393)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto A
	}
B:
	Fn14959(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn14960(m, 8978172, 223, 8458908)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aw = 0
	Fn14961(m, 44, 524303, aw, aw)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	h = L
h:
	m.G0 = g + 112
	if h != 0 {
		goto C
	}
	bL = Fn14964(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = m.G0
	p = bN - 32
	m.G0 = p
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l1
	t = m.G0
	c = t + -64
	m.G0 = c
	e = p + 8
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	R = Fn15762(m, bO, 15)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	l = Fn15787(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aC
	if l != 0 {
		goto D
	}
	aD = aC
E:
	if aD == 0 {
		goto F
	}
	if l2 != 0 {
		goto G
	}
	C = 9355702
H:
	n = Fn15786(m, l, i)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if n != 0 {
		goto I
	}
J:
	bY = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bY
	cN = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cP
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	b0 = bZ & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	S = Fn15768(m, b1, 22, t+-36, t+-32, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	if S != 0 {
		goto K
	}
	aG = n
L:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	u = aG
	aH = b8
M:
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if i|u == 0 {
		d = U
		goto b
	}
	if U != 0 {
		d = U
		goto b
	}
	aI = aH & 1
	if aI != 0 {
		goto N
	}
	aJ = 9296075
O:
	if aI != 0 {
		goto P
	}
	aK = 524556
Q:
	if i == 0 {
		goto R
	}
	V = i
S:
	Fn14959(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn14960(m, 8982497, 362, 8741260)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = Fn15764(m, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if l2 != 0 {
		goto T
	}
	aN = 9139326
U:
	*(*int32)(unsafe.Add(a, uint32(t+-48))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if V != 0 {
		goto V
	}
	aO = 9139326
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	Fn14961(m, 44, aK, 9232509, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d = cl
b:
	m.G0 = c - -64
	aP = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aP != 0 {
		goto X
	}
Y:
	m.G0 = p + 32
	if d == 0 {
		goto Z
	}
	aQ = Fn16481(m, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aQ == 0 {
		goto aa
	}
	co = *(*int32)(unsafe.Add(a, uint32(aQ)+108))
	X = co
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if aR == 0 {
		goto ac
	}
	aV = m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, X, l0, 0, 9714, b+336)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if aV != 0 {
		F = aV
		w = d
		goto c
	}
d:
	Fn16479(m, d)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aW = 0
	F = aW
	w = aW
c:
	Fn15950(m, b+336)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	x = w
	k = F
	o = w
	y = 0
e:
	aX = 0
	if base.B2i32(k == aX)&au != 0 {
		at = b + 76
		K = o
		au = aX
		av = y
		goto z
	}
	if k == 0 {
		goto i
	}
	if y != 0 {
		goto i
	}
	if l2 == 0 {
		goto ad
	}
	aY = Fn15852(m, l2, 8987268, 189)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if aY != 0 {
		aa = aY
		goto j
	}
	a0 = 0
ae:
	cH = Fn14966(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a1 = a0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn16467(m, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a2 = a1
ag:
	Fn16479(m, o)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn15841(m, a2, 8987268, 235)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a3 = 0
	Fn15841(m, a3, 8987268, 236)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ab = a3
k:
	m.G0 = b + 384
	return ab
n:
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn14960(m, 8987268, 82, 8419819)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 44, 786690, ad, ad)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		ab = r
		goto k
	}
a:
	return 0
p:
	ai = af
	aj = ag
	goto q
r:
	s = al
	goto s
v:
	ar = 1
	as = 4
	goto y
w:
	aq = 4
	goto x
ah:
	bu = *(*int32)(unsafe.Add(a, _consts[125]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if base.B2i32(bv == 1) == 0 {
		h = L
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, _consts[126]))
	if ax != 0 {
		ay = ax
		goto l
	}
	j = Fn15732(m, 10394, 10395)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if j != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[126])) = j
	if j != 0 {
		ay = j
		goto l
	}
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14960(m, 8978172, 230, 8458908)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 44, 786691, N, N)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	O = N
m:
	h = O
	goto h
A:
	bq = *(*int32)(unsafe.Add(a, _consts[127]))
	if bq != 0 {
		goto ah
	}
	goto B
l:
	az = Fn15738(m, ay, g+8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if az != 0 {
		O = az
		goto m
	}
	Fn14959(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn14960(m, 8978172, 234, 8458908)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	Fn14961(m, 44, 105, 8560320, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	O = 0
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 10399
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 10398
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 10396
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 10397
	goto aj
C:
	bE = Fn14966(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aA != 0 {
		goto ak
	}
	Q = 0
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l0, Q, Q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	x = h
	k = bJ
	o = K
	y = Q
	goto e
ak:
	P = 0
	bG = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, l0, l1, l2, P, P)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	x = h
	k = bG
	o = K
	y = P
	goto e
D:
	aD = R
	goto E
F:
	Fn14959(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14960(m, 8982497, 300, 8741260)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aE = 0
	Fn14961(m, 44, 524550, aE, aE)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d = aB
	goto b
G:
	C = l2
	goto H
I:
	bW = Fn16243(m, R, 0, n, C, t+-4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		u = n
		aH = 1
		goto M
	}
	goto J
K:
	if n == 0 {
		goto al
	}
	T = n
	aF = S
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn16244(m, R, b6, T, C, aF, 10384, 10385)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aG = T
	goto L
al:
	b3 = Fn15786(m, l, i)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	T = b3
	aF = b5
	goto am
N:
	aJ = 9355702
	goto O
P:
	aK = 524557
	goto Q
R:
	D = 0
	if l == D {
		E = D
		goto f
	}
	if u <= 0 {
		E = D
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ca = Fn16042(m, b9)
	a = m.M
	if ca == 0 {
		E = D
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = Fn16462(m, cb, u-1)
	a = m.M
	if aL != 0 {
		goto an
	}
	aM = 0
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ce = Fn16042(m, cd)
	a = m.M
	E = aM
f:
	V = E
	goto S
an:
	cc = Fn16462(m, aL, 0)
	a = m.M
	aM = cc
	goto ao
T:
	aN = l2
	goto U
V:
	aO = V
	goto W
X:
	Fn16227(m, aP)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto Y
Z:
	W = 0
	x = W
	k = W
	o = W
	y = av
	goto e
aa:
	X = 0
	goto ab
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if aS == 0 {
		goto d
	}
	v = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, X, l0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	if l2 == 0 {
		F = v
		w = d
		goto c
	}
	aT = 0
	if l2 == aT {
		aU = aT
		goto ap
	}
	cq = Fn27955(m, l2)
	a = m.M
	aU = cq
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 8549431
	Y = b + 364
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(Y))) = a5
	cr = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cr
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+372))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(J))) = cR
	cs = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ct = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, v, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		F = v
		w = d
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto d
j:
	f = Fn15839(m, 64, 8987268, 190)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if f == 0 {
		a0 = aa
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	cS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = cU
	cF = Fn14964(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ab = f
	goto k
i:
	cC = Fn14966(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Z = 0
	if k == Z {
		a2 = Z
		goto ag
	}
	a1 = Z
	goto af
ad:
	aa = 0
	goto j
}
func Fn17421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var mG, e, b, c, dO, d, l, L, mH, g, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, mI, aE, aF, aa, aG, b4, b5, d0, b6, b7, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, o, ee, ef, p int32
	var eg, eh, ei, ej, ek, el, em, q, en, eo, r, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, b8, b9, ca int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, cb, cc, cd, eP, eQ, eR, eS, eT int32
	var eU, eV, ce, cf, cg, eW, eX, eY, eZ, e0, e1, ch, ci, cj, e2, e3 int32
	var e4, e5, N, e6, ab, e7, e8, mJ, e9, mK, mL, ck, mM, mN, mO, cl int32
	var aH, mP, mQ, mR, fa, fb, mS, mT, mU, mV, mW, mX, cm, mY, mZ, cn int32
	var m0, fc, ac, fd, fe, ff, m1, fg, m2, fh, fi, fj, m3, m4, fk, co int32
	var aI, fl, m5, m6, fm, fn, ad, fo, fp, fq, fr, fs, m7, m8, ft, m9 int32
	var fu, fv, na, cp, aJ, fw, nb, fx, nc, cq, fy, nd, h, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, ne, aK, aL, ae, aM, cr, cs, fK int32
	var ct, cu, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, s int32
	var fY, fZ, t, f0, f1, f2, f3, f4, f5, f6, u, f7, f8, v, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var cv, cw, cx, gs, gt, gu, gv, gw, gx, gy, gz, cy, cz, cA, gA, gB int32
	var gC, gD, gE, gF, gG, cB, cC, cD, gH, gI, gJ, gK, gL, gM, cE, cF int32
	var cG, gN, gO, gP, gQ, O, gR, af, gS, gT, nf, gU, ng, nh, cH, ni int32
	var nj, nk, cI, aN, nl, nm, nn, gV, gW, no, np, nq, nr, ns, nt, cJ int32
	var nu, nv, aO, ag, aP, gX, gY, ah, aQ, aR, aS, gZ, g0, nw, nx, i int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, ny, aT, aU, ai, aV int32
	var cK, cL, hc, cM, cN, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, w, hq, hr, x, hs, ht, hu, hv, hw, hx, hy, y, hz, hA int32
	var z, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, cO, cP, cQ, hT, hU, hV, hW, hX, hY, hZ, h0, cR, cS int32
	var cT, h1, h2, h3, h4, h5, h6, h7, cU, cV, cW, h8, h9, ia, ib, ic int32
	var id, cX, cY, cZ, ie, ig, ih, ii, P, ij, aj, ik, il, nz, im, nA int32
	var nB, c0, nC, nD, nE, c1, aW, nF, nG, nH, in, aX, io, ip, ak, aY int32
	var aZ, a0, iq, ir, a1, is, it, al, a2, a3, a4, iu, iv, nI, j, iw int32
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, nJ, a5, a6, am, a7, c2 int32
	var c3, iH, c4, c5, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, A, iV, iW, B, iX, iY, iZ, i0, i1, i2, i3, C, i4, i5, D int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var jm, jn, c6, c7, c8, jo, jp, jq, jr, js, jt, ju, jv, c9, da, db int32
	var jw, jx, jy, jz, jA, jB, jC, dc, dd, de, jD, jE, jF, jG, jH, jI int32
	var df, dg, dh, jJ, jK, jL, jM, Q, jN, an, jO, jP, nK, jQ, nL, nM int32
	var di, nN, nO, nP, dj, a8, nQ, nR, nS, jR, a9, R, ba, jS, jT, ao int32
	var bb, bc, bd, jU, jV, J, dk, K, jW, be, jX, jY, ap, bf, bg, bh int32
	var jZ, j0, nT, dl, nU, j1, nV, dm, nW, j2, bi, j3, j4, nX, j5, nY int32
	var j6, nZ, n0, j7, j8, dn, j9, ka, n, E, bj, n1, k, kb, kc, kd int32
	var ke, kf, kg, kh, ki, kj, kk, kl, n2, bk, bl, aq, bm, do, dp, km int32
	var dq, dr, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, F int32
	var kA, kB, G, kC, kD, kE, kF, kG, kH, kI, H, kJ, kK, I, kL, kM int32
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	var ds, dt, du, k3, k4, k5, k6, k7, k8, k9, la, dv, dw, dx, lb, lc int32
	var ld, le, lf, lg, lh, dy, dz, dA, li, lj, lk, ll, lm, ln, dB, dC int32
	var dD, lo, lp, lq, lr, S, ls, ar, lt, lu, n3, lv, n4, n5, dE, n6 int32
	var n7, n8, dF, bn, n9, oa, ob, lw, lx, oc, od, oe, of, og, oh, dG int32
	var oi, oj, ok, ly, bo, as, bp, lz, lA, at, bq, br, bs, lB, lC, ol int32
	var lD, au, bt, lE, lF, av, bu, bv, bw, lG, lH, lI, om, on, oo, lJ int32
	var bx, T, by, lK, lL, aw, bz, bA, bB, lM, lN, op, lO, oq, lP, f int32
	var or, os, ot, ou, ov, bC, lQ, lR, ax, bD, bE, bF, lS, lT, bG, lU int32
	var lV, ay, bH, bI, bJ, lW, lX, ow, ox, oy, oz, oA, bK, dH, bL, lY int32
	var dI, oB, lZ, bM, U, bN, l5, l6, az, bO, bP, bQ, l7, l8, oC, l9 int32
	var oD, bR, oE, ma, bS, V, bT, mb, mc, aA, bU, bV, bW, md, me, aB int32
	var bX, mf, mg, aC, bY, bZ, b0, mh, mi, aD, oF, mj, oG, oH, oI, oJ int32
	var mk, ml, mm, mn, b1, mo, mp, oK, mq, oL, mr, oM, oN, ms, mt, W int32
	var b2, b3, mu, mv, oO, mw, oP, mx, oQ, oR, dJ, dK, dL, my, oS, oT int32
	var mz, dM, mA, dN, mB, X, Y, Z int32
	var mC, oU, oV, mD, oW, oX, oY, oZ, mE, mF, o0, o1, o2, o3, o4 int64
	_, _ = ou, oy
	mG = m.G0
	e = mG - 160
	m.G0 = e
	b = l0 + 376
	c = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	if dO&2 != 0 {
		au = dO
		goto e
	}
	if l1 == 0 {
		goto g
	}
	if c == -1 {
		goto g
	}
	if l4 != c+16 {
		Z = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 0
	d = l0 + 256
	l = l0 + 288
	L = e - -64
	if uint32(c) <= 64 {
		goto w
	}
	nd = m.G0
	h = nd + -64
	fz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	ne = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = e
	aL = 23626224
	ae = 64
	aM = ne
x:
	cr = fJ
	cs = fI
	fK = aM
	ct = fH
	cu = fG
	fL = 1634760805
	fM = fF
	fN = 857760878
	fO = fB
	fP = 2036477234
	fQ = fD
	fR = fz
	fS = fC
	fT = fE
	fU = fA
	fV = 1797285236
	fW = 22
y:
	fX = cu + fV
	s = 16
	fY = base.I32_rotl(fR^fX, s)
	fZ = fY + fS
	t = 12
	f0 = base.I32_rotl(fZ^cu, t)
	f1 = f0 + fX
	f2 = cr + fL
	f3 = base.I32_rotl(fK^f2, s)
	f4 = f3 + fM
	f5 = base.I32_rotl(f4^cr, t)
	f6 = f5 + f2
	u = 8
	f7 = base.I32_rotl(f6^f3, u)
	f8 = f7 + f4
	v = 7
	f9 = base.I32_rotl(f8^f5, v)
	ga = f1 + f9
	gb = ct + fP
	gc = base.I32_rotl(fU^gb, s)
	gd = gc + fQ
	ge = base.I32_rotl(gd^ct, t)
	gf = ge + gb
	gg = base.I32_rotl(gf^gc, u)
	gh = base.I32_rotl(ga^gg, s)
	gi = cs + fN
	gj = base.I32_rotl(fO^gi, s)
	gk = gj + fT
	gl = base.I32_rotl(gk^cs, t)
	gm = gl + gi
	gn = base.I32_rotl(gm^gj, u)
	gp = gn + gk
	gq = gh + gp
	gr = base.I32_rotl(gq^f9, t)
	cv = gr + ga
	cw = base.I32_rotl(cv^gh, u)
	cx = cw + gq
	gs = base.I32_rotl(cx^gr, v)
	gt = base.I32_rotl(fY^f1, u)
	gu = gt + fZ
	gv = base.I32_rotl(gu^f0, v)
	gw = gv + gf
	gx = base.I32_rotl(gw^gn, s)
	gy = gx + f8
	gz = base.I32_rotl(gy^gv, t)
	cy = gz + gw
	cz = base.I32_rotl(cy^gx, u)
	cA = cz + gy
	gA = base.I32_rotl(cA^gz, v)
	gB = gd + gg
	gC = base.I32_rotl(gB^ge, v)
	gD = gC + gm
	gE = base.I32_rotl(gD^f7, s)
	gF = gE + gu
	gG = base.I32_rotl(gF^gC, t)
	cB = gG + gD
	cC = base.I32_rotl(cB^gE, u)
	cD = cC + gF
	gH = base.I32_rotl(cD^gG, v)
	gI = base.I32_rotl(gl^gp, v)
	gJ = gI + f6
	gK = base.I32_rotl(gt^gJ, s)
	gL = gK + gB
	gM = base.I32_rotl(gL^gI, t)
	cE = gM + gJ
	cF = base.I32_rotl(cE^gK, u)
	cG = cF + gL
	gN = base.I32_rotl(cG^gM, v)
	gO = 2
	gP = fW - gO
	if uint32(gO) < uint32(gP) {
		cr = gs
		cs = gN
		fK = cC
		ct = gH
		cu = gA
		fL = cE
		fM = cA
		fN = cB
		fO = cz
		fP = cy
		fQ = cG
		fR = cF
		fS = cD
		fT = cx
		fU = cw
		fV = cv
		fW = gP
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = cF + fz
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = cw + fA
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = cz + fB
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cC + aM
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cD + fC
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = cG + fD
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cx + fE
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cA + fF
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = gA + fG
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = gH + fH
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = gN + fI
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gs + fJ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cv + 1797285236
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cy + 2036477234
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cB + 857760878
	*(*int32)(unsafe.Add(a, uint32(h))) = cE + 1634760805
	gQ = 64
	if uint32(gQ) <= uint32(ae) {
		goto z
	}
	O = ae
A:
	gR = 0
	if ae != 1 {
		goto B
	}
	aN = gR
C:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(aN+h))))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aN))))
	nn = nl ^ nm
	*(*uint8)(unsafe.Add(a, uint32(aK+aN))) = uint8(nn)
D:
	gV = ae - O
	if gV != 0 {
		aK = aK + O
		aL = aL + O
		ae = gV
		aM = aM + 1
		goto x
	}
	gW = 0
	no = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = no
	np = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	mD = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = mD
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gW
	ns = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ns & 268435455
	nt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = 268435452
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nt & cJ
	nu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nu & cJ
	nv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nv & cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	aO = l0 + 644
	ag = 16
	aP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aP != 0 {
		goto E
	}
	aQ = aO
	aR = ag
F:
	aS = aR & 15
	if 16 <= uint32(aR) {
		goto G
	}
	g0 = aQ
H:
	if aS != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = 13
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if nw&2 != 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if a1 != 0 {
		goto K
	}
	a2 = l3
	a3 = c
L:
	a4 = a3 & 15
	if 16 <= uint32(a3) {
		goto M
	}
	iv = a2
N:
	if a4 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
i:
	if c != 0 {
		goto P
	}
j:
	a9 = 23626224
	R = (0 - c) & 15
	ba = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ba != 0 {
		goto Q
	}
	bb = a9
	bc = R
R:
	bd = bc & 15
	if 16 <= uint32(bc) {
		goto S
	}
	jV = bb
T:
	if bd != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
k:
	J = 16
	dk = L
	K = L
	jW = 64
V:
	oW = *(*int64)(unsafe.Add(a, uint32(l0)+672))
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l0)+664))
	*(*int64)(unsafe.Add(a, uint32(dk))) = oX
	be = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if be != 0 {
		goto W
	}
	bf = K
	bg = J
X:
	bh = bg & 15
	if 16 <= uint32(bg) {
		goto Y
	}
	j0 = bf
Z:
	if bh != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
l:
	Fn15844(m, e, jW)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto b
	}
	dl = l0 + 628
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if nU&2 != 0 {
		goto ab
	}
	j1 = K
ac:
	Fn17419(m, b, j1)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = -1
	dm = l1 + c
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if nW&2 != 0 {
		goto ad
	}
	j2 = 0
	bi = j2
	j3 = j2
ae:
	j4 = K + bi
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = l3 + c + bi
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	j6 = 1
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(j4+j6))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j5+j6))))
	j7 = j3 | (nX ^ nY) | (nZ ^ n0)
	j8 = bi + 2
	if 16 != j8 {
		bi = j8
		j3 = j7
		goto ae
	}
	if j7 != 0 {
		goto af
	}
	ka = l4 - 16
ag:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ka
	Z = 1
a:
	m.G0 = e + 160
	return Z
e:
	if l3 == 0 {
		goto ah
	}
	if l1 == 0 {
		goto ai
	}
	if au&1 != 0 {
		goto aj
	}
ak:
	lP = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = lP
	if c != lP {
		goto al
	}
	f = l4
am:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if or&2 != 0 {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bG != 0 {
		goto ao
	}
	bH = l3
	bI = f
ap:
	bJ = bI & 15
	if 16 <= uint32(bI) {
		goto aq
	}
	lX = bH
ar:
	if bJ != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
m:
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+4))
	oy = m.T0[ox].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0+128, l1, l3, f)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto b
	}
at:
	o2 = *(*int64)(unsafe.Add(a, uint32(l0)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = o2 + base.I64_extend_i32_u(f)
	if l4 == f {
		dN = l4
		goto f
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	bK = l1 + f
	dH = oA
	bL = f
	lY = 0
	dI = f + l3
au:
	if dH&1 != 0 {
		goto av
	}
aw:
	bR = l0 + 664
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	ma = oE & 15
	if ma != 0 {
		goto ax
	}
ay:
	aB = 16
	bX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bX != 0 {
		goto az
	}
	bY = bR
	bZ = aB
aA:
	b0 = bZ & 15
	if 16 <= uint32(bZ) {
		goto aB
	}
	mi = bY
aC:
	if b0 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
n:
	aD = l0 + 628
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if oF&2 != 0 {
		goto aE
	}
	mj = e
aF:
	Fn17419(m, b, mj)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto b
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	oI = oH & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(oI)
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	mk = oJ & 2
	ml = 1
	mm = 0
	if (base.B2i32(dI == mm)|lY)&ml == mm {
		goto aG
	}
	if mk != 0 {
		X = l4
		Y = ml
		goto c
	}
	W = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	if b2 == W {
		goto aH
	}
	if b2 != 1 {
		goto aI
	}
	dL = W
	my = W
aJ:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(e+dL))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(aD+dL))))
	mz = my | (oS ^ oT)
aK:
	dM = mz
aL:
	if dM != 0 {
		goto aM
	}
	mA = l4
aN:
	X = mA
	Y = base.B2i32(dM == 0)
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	Z = Y
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 0
	n = l0 + 304
	E = l0 + 256
	bj = l0 + 288
	n1 = m.G0
	k = n1 + -64
	kb = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(E)+28))
	kf = *(*int32)(unsafe.Add(a, uint32(E)+24))
	kg = *(*int32)(unsafe.Add(a, uint32(E)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ki = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(E)))
	n2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = n
	bl = 23626224
	aq = 64
	bm = n2
aO:
	do = kl
	dp = kk
	km = bm
	dq = kj
	dr = ki
	kn = 1634760805
	ko = kh
	kp = 857760878
	kq = kd
	kr = 2036477234
	ks = kf
	kt = kb
	ku = ke
	kv = kg
	kw = kc
	kx = 1797285236
	ky = 22
aP:
	kz = dr + kx
	F = 16
	kA = base.I32_rotl(kt^kz, F)
	kB = kA + ku
	G = 12
	kC = base.I32_rotl(kB^dr, G)
	kD = kC + kz
	kE = do + kn
	kF = base.I32_rotl(km^kE, F)
	kG = kF + ko
	kH = base.I32_rotl(kG^do, G)
	kI = kH + kE
	H = 8
	kJ = base.I32_rotl(kI^kF, H)
	kK = kJ + kG
	I = 7
	kL = base.I32_rotl(kK^kH, I)
	kM = kD + kL
	kN = dq + kr
	kO = base.I32_rotl(kw^kN, F)
	kP = kO + ks
	kQ = base.I32_rotl(kP^dq, G)
	kR = kQ + kN
	kS = base.I32_rotl(kR^kO, H)
	kT = base.I32_rotl(kM^kS, F)
	kU = dp + kp
	kV = base.I32_rotl(kq^kU, F)
	kW = kV + kv
	kX = base.I32_rotl(kW^dp, G)
	kY = kX + kU
	kZ = base.I32_rotl(kY^kV, H)
	k0 = kZ + kW
	k1 = kT + k0
	k2 = base.I32_rotl(k1^kL, G)
	ds = k2 + kM
	dt = base.I32_rotl(ds^kT, H)
	du = dt + k1
	k3 = base.I32_rotl(du^k2, I)
	k4 = base.I32_rotl(kA^kD, H)
	k5 = k4 + kB
	k6 = base.I32_rotl(k5^kC, I)
	k7 = k6 + kR
	k8 = base.I32_rotl(k7^kZ, F)
	k9 = k8 + kK
	la = base.I32_rotl(k9^k6, G)
	dv = la + k7
	dw = base.I32_rotl(dv^k8, H)
	dx = dw + k9
	lb = base.I32_rotl(dx^la, I)
	lc = kP + kS
	ld = base.I32_rotl(lc^kQ, I)
	le = ld + kY
	lf = base.I32_rotl(le^kJ, F)
	lg = lf + k5
	lh = base.I32_rotl(lg^ld, G)
	dy = lh + le
	dz = base.I32_rotl(dy^lf, H)
	dA = dz + lg
	li = base.I32_rotl(dA^lh, I)
	lj = base.I32_rotl(kX^k0, I)
	lk = lj + kI
	ll = base.I32_rotl(k4^lk, F)
	lm = ll + lc
	ln = base.I32_rotl(lm^lj, G)
	dB = ln + lk
	dC = base.I32_rotl(dB^ll, H)
	dD = dC + lm
	lo = base.I32_rotl(dD^ln, I)
	lp = 2
	lq = ky - lp
	if uint32(lp) < uint32(lq) {
		do = k3
		dp = lo
		km = dz
		dq = li
		dr = lb
		kn = dB
		ko = dx
		kp = dy
		kq = dw
		kr = dv
		ks = dD
		kt = dC
		ku = dA
		kv = du
		kw = dt
		kx = ds
		ky = lq
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = dC + kb
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = dt + kc
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = dw + kd
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = dz + bm
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = dA + ke
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = dD + kf
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = du + kg
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = dx + kh
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = lb + ki
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = li + kj
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = lo + kk
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = k3 + kl
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ds + 1797285236
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dv + 2036477234
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dy + 857760878
	*(*int32)(unsafe.Add(a, uint32(k))) = dB + 1634760805
	lr = 64
	if uint32(lr) <= uint32(aq) {
		goto aQ
	}
	S = aq
aR:
	ls = 0
	if aq != 1 {
		goto aS
	}
	bn = ls
aT:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(bn+k))))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bn))))
	ob = n9 ^ oa
	*(*uint8)(unsafe.Add(a, uint32(bk+bn))) = uint8(ob)
aU:
	lw = aq - S
	if lw != 0 {
		bk = bk + S
		bl = bl + S
		aq = lw
		bm = bm + 1
		goto aO
	}
	lx = 0
	oc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(n)+28))
	mE = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = of
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lx
	og = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = og & 268435455
	oh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dG = 268435452
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oh & dG
	oi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oi & dG
	oj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oj & dG
	mF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = mF
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = mF
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	ly = ok | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(ly)
	if c == -1 {
		au = ly
		goto e
	}
	bo = l0 + 644
	as = 13
	bp = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bp != 0 {
		goto aV
	}
	bq = bo
	br = as
aW:
	bs = br & 15
	if 16 <= uint32(br) {
		goto aX
	}
	lC = bq
aY:
	if bs != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = 13
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	lD = ol | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(lD)
	au = lD
	goto e
w:
	mH = m.G0
	g = mH + -64
	dP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	mI = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = e
	aF = 23626224
	aa = 128
	aG = mI
a0:
	b4 = dZ
	b5 = dY
	d0 = aG
	b6 = dX
	b7 = dW
	d1 = 1634760805
	d2 = dV
	d3 = 857760878
	d4 = dR
	d5 = 2036477234
	d6 = dT
	d7 = dP
	d8 = dS
	d9 = dU
	ea = dQ
	eb = 1797285236
	ec = 22
a1:
	ed = b7 + eb
	o = 16
	ee = base.I32_rotl(d7^ed, o)
	ef = ee + d8
	p = 12
	eg = base.I32_rotl(ef^b7, p)
	eh = eg + ed
	ei = b4 + d1
	ej = base.I32_rotl(d0^ei, o)
	ek = ej + d2
	el = base.I32_rotl(ek^b4, p)
	em = el + ei
	q = 8
	en = base.I32_rotl(em^ej, q)
	eo = en + ek
	r = 7
	ep = base.I32_rotl(eo^el, r)
	eq = eh + ep
	er = b6 + d5
	es = base.I32_rotl(ea^er, o)
	et = es + d6
	eu = base.I32_rotl(et^b6, p)
	ev = eu + er
	ew = base.I32_rotl(ev^es, q)
	ex = base.I32_rotl(eq^ew, o)
	ey = b5 + d3
	ez = base.I32_rotl(d4^ey, o)
	eA = ez + d9
	eB = base.I32_rotl(eA^b5, p)
	eC = eB + ey
	eD = base.I32_rotl(eC^ez, q)
	eE = eD + eA
	eF = ex + eE
	eG = base.I32_rotl(eF^ep, p)
	b8 = eG + eq
	b9 = base.I32_rotl(b8^ex, q)
	ca = b9 + eF
	eH = base.I32_rotl(ca^eG, r)
	eI = base.I32_rotl(ee^eh, q)
	eJ = eI + ef
	eK = base.I32_rotl(eJ^eg, r)
	eL = eK + ev
	eM = base.I32_rotl(eL^eD, o)
	eN = eM + eo
	eO = base.I32_rotl(eN^eK, p)
	cb = eO + eL
	cc = base.I32_rotl(cb^eM, q)
	cd = cc + eN
	eP = base.I32_rotl(cd^eO, r)
	eQ = et + ew
	eR = base.I32_rotl(eQ^eu, r)
	eS = eR + eC
	eT = base.I32_rotl(eS^en, o)
	eU = eT + eJ
	eV = base.I32_rotl(eU^eR, p)
	ce = eV + eS
	cf = base.I32_rotl(ce^eT, q)
	cg = cf + eU
	eW = base.I32_rotl(cg^eV, r)
	eX = base.I32_rotl(eB^eE, r)
	eY = eX + em
	eZ = base.I32_rotl(eI^eY, o)
	e0 = eZ + eQ
	e1 = base.I32_rotl(e0^eX, p)
	ch = e1 + eY
	ci = base.I32_rotl(ch^eZ, q)
	cj = ci + e0
	e2 = base.I32_rotl(cj^e1, r)
	e3 = 2
	e4 = ec - e3
	if uint32(e3) < uint32(e4) {
		b4 = eH
		b5 = e2
		d0 = cf
		b6 = eW
		b7 = eP
		d1 = ch
		d2 = cd
		d3 = ce
		d4 = cc
		d5 = cb
		d6 = cj
		d7 = ci
		d8 = cg
		d9 = ca
		ea = b9
		eb = b8
		ec = e4
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = ci + dP
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = b9 + dQ
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = cc + dR
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cf + aG
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cg + dS
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cj + dT
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ca + dU
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cd + dV
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = eP + dW
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = eW + dX
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e2 + dY
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eH + dZ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b8 + 1797285236
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cb + 2036477234
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ce + 857760878
	*(*int32)(unsafe.Add(a, uint32(g))) = ch + 1634760805
	e5 = 64
	if uint32(e5) <= uint32(aa) {
		goto a2
	}
	N = aa
a3:
	e6 = 0
	if aa != 1 {
		goto a4
	}
	aH = e6
a5:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(aH+g))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF+aH))))
	mR = mP ^ mQ
	*(*uint8)(unsafe.Add(a, uint32(aE+aH))) = uint8(mR)
a6:
	fa = aa - N
	if fa != 0 {
		aE = aE + N
		aF = aF + N
		aa = fa
		aG = aG + 1
		goto a0
	}
	fb = 0
	mS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	mC = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fb
	mW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mW & 268435455
	mX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cm = 268435452
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mX & cm
	mY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mY & cm
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mZ & cm
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = 13
	cn = e + 48
	oU = *(*int64)(unsafe.Add(a, uint32(l0)+644))
	*(*int64)(unsafe.Add(a, uint32(cn))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l0)+652))
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = oV
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if m0&2 != 0 {
		goto a7
	}
	if c == 0 {
		goto d
	}
	fn = 0
	if c != 1 {
		goto a8
	}
	aJ = fn
a9:
	fw = aJ + L
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(fx)
	nc = nb ^ fx
	*(*uint8)(unsafe.Add(a, uint32(l1+aJ))) = uint8(nc)
d:
	cq = (0 - c) & 15
	if cq != 0 {
		goto ba
	}
bb:
	fy = cq + c
	J = fy + 32
	dk = fy + L
	K = cn
	jW = 128
	goto V
a2:
	N = e5
	goto a3
a4:
	ab = e6
bc:
	e7 = aE + ab
	e8 = ab + g
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	e9 = aF + ab
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	mL = mJ ^ mK
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(mL)
	ck = 1
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(e8+ck))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(e9+ck))))
	mO = mM ^ mN
	*(*uint8)(unsafe.Add(a, uint32(e7+ck))) = uint8(mO)
	cl = ab + 2
	if N&126 != cl {
		ab = cl
		goto bc
	}
	if N&1 == 0 {
		goto a6
	}
	aH = cl
	goto a5
a7:
	if c == 0 {
		goto d
	}
	fc = 0
	if c != 1 {
		goto bd
	}
	aI = fc
be:
	fl = aI + L
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aI))))
	fm = m5 ^ m6
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(fm)
	*(*uint8)(unsafe.Add(a, uint32(l1+aI))) = uint8(fm)
	goto d
bd:
	ac = fc
bf:
	fd = l1 + ac
	fe = ac + e
	ff = fe - -64
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	fg = l3 + ac
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	fh = m1 ^ m2
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(fh)
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(fh)
	fi = 1
	fj = fe + 65
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(fg+fi))))
	fk = m3 ^ m4
	*(*uint8)(unsafe.Add(a, uint32(fd+fi))) = uint8(fk)
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(fk)
	co = ac + 2
	if c&126 != co {
		ac = co
		goto bf
	}
	if c&1 == 0 {
		goto d
	}
	aI = co
	goto be
a8:
	ad = fn
bg:
	fo = l1 + ad
	fp = l3 + ad
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	fr = ad + e
	fs = fr - -64
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	m8 = fq ^ m7
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(m8)
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(fq)
	ft = fr + 65
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	fu = 1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fp+fu))))
	*(*uint8)(unsafe.Add(a, uint32(ft))) = uint8(fv)
	na = m9 ^ fv
	*(*uint8)(unsafe.Add(a, uint32(fo+fu))) = uint8(na)
	cp = ad + 2
	if c&126 != cp {
		ad = cp
		goto bg
	}
	if c&1 == 0 {
		goto d
	}
	aJ = cp
	goto a9
ba:
	base.MemoryFill(m, c+L, int32(0), cq)
	goto bb
z:
	O = gQ
	goto A
B:
	af = gR
bh:
	gS = aK + af
	gT = af + h
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gU = aL + af
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	nh = nf ^ ng
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(nh)
	cH = 1
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(gT+cH))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(gU+cH))))
	nk = ni ^ nj
	*(*uint8)(unsafe.Add(a, uint32(gS+cH))) = uint8(nk)
	cI = af + 2
	if O&126 != cI {
		af = cI
		goto bh
	}
	if O&1 == 0 {
		goto D
	}
	aN = cI
	goto C
I:
	if aS != 0 {
		goto bi
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aS
	goto h
bk:
	base.MemoryCopy(m, gY, aO, ag)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ag + aP
	goto h
E:
	gX = l0 + 584
	gY = gX + aP
	ah = 16 - aP
	if uint32(ag) < uint32(ah) {
		goto bk
	}
	if ah != 0 {
		goto bl
	}
bm:
	Fn17418(m, b, gX, 16, 1)
	a = m.M
	aQ = aO + ah
	aR = ag - ah
	goto F
bl:
	base.MemoryCopy(m, gY, aO, ah)
	goto bm
G:
	gZ = aR & -16
	Fn17418(m, b, aQ, gZ, 1)
	a = m.M
	g0 = aQ + gZ
	goto H
bi:
	base.MemoryCopy(m, l0+584, g0, aS)
	goto bj
J:
	if c != 0 {
		goto bn
	}
bo:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aX != 0 {
		goto bp
	}
	aY = l1
	aZ = c
bq:
	a0 = aZ & 15
	if 16 <= uint32(aZ) {
		goto br
	}
	ir = aY
bs:
	if a0 != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
p:
	goto j
bn:
	nx = m.G0
	i = nx + -64
	g1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	ny = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = l1
	aU = l3
	ai = c
	aV = ny
bu:
	cK = hb
	cL = ha
	hc = aV
	cM = g9
	cN = g8
	hd = 1634760805
	he = g7
	hf = 857760878
	hg = g3
	hh = 2036477234
	hi = g5
	hj = g1
	hk = g4
	hl = g6
	hm = g2
	hn = 1797285236
	ho = 22
bv:
	hp = cN + hn
	w = 16
	hq = base.I32_rotl(hj^hp, w)
	hr = hq + hk
	x = 12
	hs = base.I32_rotl(hr^cN, x)
	ht = hs + hp
	hu = cK + hd
	hv = base.I32_rotl(hc^hu, w)
	hw = hv + he
	hx = base.I32_rotl(hw^cK, x)
	hy = hx + hu
	y = 8
	hz = base.I32_rotl(hy^hv, y)
	hA = hz + hw
	z = 7
	hB = base.I32_rotl(hA^hx, z)
	hC = ht + hB
	hD = cM + hh
	hE = base.I32_rotl(hm^hD, w)
	hF = hE + hi
	hG = base.I32_rotl(hF^cM, x)
	hH = hG + hD
	hI = base.I32_rotl(hH^hE, y)
	hJ = base.I32_rotl(hC^hI, w)
	hK = cL + hf
	hL = base.I32_rotl(hg^hK, w)
	hM = hL + hl
	hN = base.I32_rotl(hM^cL, x)
	hO = hN + hK
	hP = base.I32_rotl(hO^hL, y)
	hQ = hP + hM
	hR = hJ + hQ
	hS = base.I32_rotl(hR^hB, x)
	cO = hS + hC
	cP = base.I32_rotl(cO^hJ, y)
	cQ = cP + hR
	hT = base.I32_rotl(cQ^hS, z)
	hU = base.I32_rotl(hq^ht, y)
	hV = hU + hr
	hW = base.I32_rotl(hV^hs, z)
	hX = hW + hH
	hY = base.I32_rotl(hX^hP, w)
	hZ = hY + hA
	h0 = base.I32_rotl(hZ^hW, x)
	cR = h0 + hX
	cS = base.I32_rotl(cR^hY, y)
	cT = cS + hZ
	h1 = base.I32_rotl(cT^h0, z)
	h2 = hF + hI
	h3 = base.I32_rotl(h2^hG, z)
	h4 = h3 + hO
	h5 = base.I32_rotl(h4^hz, w)
	h6 = h5 + hV
	h7 = base.I32_rotl(h6^h3, x)
	cU = h7 + h4
	cV = base.I32_rotl(cU^h5, y)
	cW = cV + h6
	h8 = base.I32_rotl(cW^h7, z)
	h9 = base.I32_rotl(hN^hQ, z)
	ia = h9 + hy
	ib = base.I32_rotl(hU^ia, w)
	ic = ib + h2
	id = base.I32_rotl(ic^h9, x)
	cX = id + ia
	cY = base.I32_rotl(cX^ib, y)
	cZ = cY + ic
	ie = base.I32_rotl(cZ^id, z)
	ig = 2
	ih = ho - ig
	if uint32(ig) < uint32(ih) {
		cK = hT
		cL = ie
		hc = cV
		cM = h8
		cN = h1
		hd = cX
		he = cT
		hf = cU
		hg = cS
		hh = cR
		hi = cZ
		hj = cY
		hk = cW
		hl = cQ
		hm = cP
		hn = cO
		ho = ih
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = cY + g1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = cP + g2
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cS + g3
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = cV + aV
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = cW + g4
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cZ + g5
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cQ + g6
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cT + g7
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h1 + g8
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h8 + g9
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ie + ha
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hT + hb
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cO + 1797285236
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cR + 2036477234
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cU + 857760878
	*(*int32)(unsafe.Add(a, uint32(i))) = cX + 1634760805
	ii = 64
	if uint32(ii) <= uint32(ai) {
		goto bw
	}
	P = ai
bx:
	ij = 0
	if ai != 1 {
		goto by
	}
	aW = ij
bz:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(aW+i))))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(aU+aW))))
	nH = nF ^ nG
	*(*uint8)(unsafe.Add(a, uint32(aT+aW))) = uint8(nH)
bA:
	in = ai - P
	if in != 0 {
		aT = aT + P
		aU = aU + P
		ai = in
		aV = aV + 1
		goto bu
	}
	goto bo
bw:
	P = ii
	goto bx
by:
	aj = ij
bB:
	ik = aT + aj
	il = aj + i
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	im = aU + aj
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	nB = nz ^ nA
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(nB)
	c0 = 1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(il+c0))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(im+c0))))
	nE = nC ^ nD
	*(*uint8)(unsafe.Add(a, uint32(ik+c0))) = uint8(nE)
	c1 = aj + 2
	if P&126 != c1 {
		aj = c1
		goto bB
	}
	if P&1 == 0 {
		goto bA
	}
	aW = c1
	goto bz
bt:
	if a0 != 0 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a0
	goto p
bE:
	if c != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c + aX
	goto p
bp:
	io = l0 + 584
	ip = io + aX
	ak = 16 - aX
	if uint32(c) < uint32(ak) {
		goto bE
	}
	if ak != 0 {
		goto bH
	}
bI:
	Fn17418(m, b, io, 16, 1)
	a = m.M
	aY = l1 + ak
	aZ = c - ak
	goto bq
bH:
	base.MemoryCopy(m, ip, l1, ak)
	goto bI
br:
	iq = aZ & -16
	Fn17418(m, b, aY, iq, 1)
	a = m.M
	ir = aY + iq
	goto bs
bF:
	base.MemoryCopy(m, ip, l1, c)
	goto bG
bC:
	base.MemoryCopy(m, l0+584, ir, a0)
	goto bD
O:
	if a4 != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a4
	goto i
bL:
	if c != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c + a1
	goto i
K:
	is = l0 + 584
	it = is + a1
	al = 16 - a1
	if uint32(c) < uint32(al) {
		goto bL
	}
	if al != 0 {
		goto bO
	}
bP:
	Fn17418(m, b, is, 16, 1)
	a = m.M
	a2 = l3 + al
	a3 = c - al
	goto L
bO:
	base.MemoryCopy(m, it, l3, al)
	goto bP
M:
	iu = a3 & -16
	Fn17418(m, b, a2, iu, 1)
	a = m.M
	iv = a2 + iu
	goto N
bM:
	base.MemoryCopy(m, it, l3, c)
	goto bN
bJ:
	base.MemoryCopy(m, l0+584, iv, a4)
	goto bK
P:
	nI = m.G0
	j = nI + -64
	iw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(l)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	iB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	nJ = *(*int32)(unsafe.Add(a, uint32(l)))
	a5 = l1
	a6 = l3
	am = c
	a7 = nJ
bQ:
	c2 = iG
	c3 = iF
	iH = a7
	c4 = iE
	c5 = iD
	iI = 1634760805
	iJ = iC
	iK = 857760878
	iL = iy
	iM = 2036477234
	iN = iA
	iO = iw
	iP = iz
	iQ = iB
	iR = ix
	iS = 1797285236
	iT = 22
bR:
	iU = c5 + iS
	A = 16
	iV = base.I32_rotl(iO^iU, A)
	iW = iV + iP
	B = 12
	iX = base.I32_rotl(iW^c5, B)
	iY = iX + iU
	iZ = c2 + iI
	i0 = base.I32_rotl(iH^iZ, A)
	i1 = i0 + iJ
	i2 = base.I32_rotl(i1^c2, B)
	i3 = i2 + iZ
	C = 8
	i4 = base.I32_rotl(i3^i0, C)
	i5 = i4 + i1
	D = 7
	i6 = base.I32_rotl(i5^i2, D)
	i7 = iY + i6
	i8 = c4 + iM
	i9 = base.I32_rotl(iR^i8, A)
	ja = i9 + iN
	jb = base.I32_rotl(ja^c4, B)
	jc = jb + i8
	jd = base.I32_rotl(jc^i9, C)
	je = base.I32_rotl(i7^jd, A)
	jf = c3 + iK
	jg = base.I32_rotl(iL^jf, A)
	jh = jg + iQ
	ji = base.I32_rotl(jh^c3, B)
	jj = ji + jf
	jk = base.I32_rotl(jj^jg, C)
	jl = jk + jh
	jm = je + jl
	jn = base.I32_rotl(jm^i6, B)
	c6 = jn + i7
	c7 = base.I32_rotl(c6^je, C)
	c8 = c7 + jm
	jo = base.I32_rotl(c8^jn, D)
	jp = base.I32_rotl(iV^iY, C)
	jq = jp + iW
	jr = base.I32_rotl(jq^iX, D)
	js = jr + jc
	jt = base.I32_rotl(js^jk, A)
	ju = jt + i5
	jv = base.I32_rotl(ju^jr, B)
	c9 = jv + js
	da = base.I32_rotl(c9^jt, C)
	db = da + ju
	jw = base.I32_rotl(db^jv, D)
	jx = ja + jd
	jy = base.I32_rotl(jx^jb, D)
	jz = jy + jj
	jA = base.I32_rotl(jz^i4, A)
	jB = jA + jq
	jC = base.I32_rotl(jB^jy, B)
	dc = jC + jz
	dd = base.I32_rotl(dc^jA, C)
	de = dd + jB
	jD = base.I32_rotl(de^jC, D)
	jE = base.I32_rotl(ji^jl, D)
	jF = jE + i3
	jG = base.I32_rotl(jp^jF, A)
	jH = jG + jx
	jI = base.I32_rotl(jH^jE, B)
	df = jI + jF
	dg = base.I32_rotl(df^jG, C)
	dh = dg + jH
	jJ = base.I32_rotl(dh^jI, D)
	jK = 2
	jL = iT - jK
	if uint32(jK) < uint32(jL) {
		c2 = jo
		c3 = jJ
		iH = dd
		c4 = jD
		c5 = jw
		iI = df
		iJ = db
		iK = dc
		iL = da
		iM = c9
		iN = dh
		iO = dg
		iP = de
		iQ = c8
		iR = c7
		iS = c6
		iT = jL
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = dg + iw
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = c7 + ix
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = da + iy
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = dd + a7
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = de + iz
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dh + iA
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = c8 + iB
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = db + iC
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = jw + iD
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = jD + iE
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = jJ + iF
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = jo + iG
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c6 + 1797285236
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c9 + 2036477234
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dc + 857760878
	*(*int32)(unsafe.Add(a, uint32(j))) = df + 1634760805
	jM = 64
	if uint32(jM) <= uint32(am) {
		goto bS
	}
	Q = am
bT:
	jN = 0
	if am != 1 {
		goto bU
	}
	a8 = jN
bV:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(a8+j))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a8))))
	nS = nQ ^ nR
	*(*uint8)(unsafe.Add(a, uint32(a5+a8))) = uint8(nS)
bW:
	jR = am - Q
	if jR != 0 {
		a5 = a5 + Q
		a6 = a6 + Q
		am = jR
		a7 = a7 + 1
		goto bQ
	}
	goto j
bS:
	Q = jM
	goto bT
bU:
	an = jN
bX:
	jO = a5 + an
	jP = an + j
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = a6 + an
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	nM = nK ^ nL
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(nM)
	di = 1
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(jP+di))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(jQ+di))))
	nP = nN ^ nO
	*(*uint8)(unsafe.Add(a, uint32(jO+di))) = uint8(nP)
	dj = an + 2
	if Q&126 != dj {
		an = dj
		goto bX
	}
	if Q&1 == 0 {
		goto bW
	}
	a8 = dj
	goto bV
U:
	if bd != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bd
	goto k
b0:
	if R != 0 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = R + ba
	goto k
Q:
	jS = l0 + 584
	jT = jS + ba
	ao = 16 - ba
	if uint32(R) < uint32(ao) {
		goto b0
	}
	if ao != 0 {
		goto b3
	}
b4:
	Fn17418(m, b, jS, 16, 1)
	a = m.M
	bb = a9 + ao
	bc = R - ao
	goto R
b3:
	base.MemoryCopy(m, jT, a9, ao)
	goto b4
S:
	jU = bc & -16
	Fn17418(m, b, bb, jU, 1)
	a = m.M
	jV = bb + jU
	goto T
b1:
	base.MemoryCopy(m, jT, a9, R)
	goto b2
bY:
	base.MemoryCopy(m, l0+584, jV, bd)
	goto bZ
aa:
	if bh != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bh
	goto l
b7:
	if J != 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = J + be
	goto l
W:
	jX = l0 + 584
	jY = jX + be
	ap = 16 - be
	if uint32(J) < uint32(ap) {
		goto b7
	}
	if ap != 0 {
		goto ca
	}
cb:
	Fn17418(m, b, jX, 16, 1)
	a = m.M
	bf = K + ap
	bg = J - ap
	goto X
ca:
	base.MemoryCopy(m, jY, K, ap)
	goto cb
Y:
	jZ = bg & -16
	Fn17418(m, b, bf, jZ, 1)
	a = m.M
	j0 = bf + jZ
	goto Z
b8:
	base.MemoryCopy(m, jY, K, J)
	goto b9
b5:
	base.MemoryCopy(m, l0+584, j0, bh)
	goto b6
b:
	return 0
ab:
	j1 = dl
	goto ac
ad:
	oY = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = oZ
	ka = l4
	goto ag
af:
	dn = 0
	if uint32(l4) < 17 {
		Z = dn
		goto a
	}
	j9 = l4 - 16
	if j9 == 0 {
		Z = dn
		goto a
	}
	base.MemoryFill(m, dm-l4+16, int32(0), j9)
	Z = dn
	goto a
aQ:
	S = lr
	goto aR
aS:
	ar = ls
cc:
	lt = bk + ar
	lu = ar + k
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	lv = bl + ar
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	n5 = n3 ^ n4
	*(*uint8)(unsafe.Add(a, uint32(lt))) = uint8(n5)
	dE = 1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(lu+dE))))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(lv+dE))))
	n8 = n6 ^ n7
	*(*uint8)(unsafe.Add(a, uint32(lt+dE))) = uint8(n8)
	dF = ar + 2
	if S&126 != dF {
		ar = dF
		goto cc
	}
	if S&1 == 0 {
		goto aU
	}
	bn = dF
	goto aT
aZ:
	if bs != 0 {
		goto cd
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bs
	goto o
cf:
	base.MemoryCopy(m, lA, bo, as)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = as + bp
	goto o
aV:
	lz = l0 + 584
	lA = lz + bp
	at = 16 - bp
	if uint32(as) < uint32(at) {
		goto cf
	}
	if at != 0 {
		goto cg
	}
ch:
	Fn17418(m, b, lz, 16, 1)
	a = m.M
	bq = bo + at
	br = as - at
	goto aW
cg:
	base.MemoryCopy(m, lA, bo, at)
	goto ch
aX:
	lB = br & -16
	Fn17418(m, b, bq, lB, 1)
	a = m.M
	lC = bq + lB
	goto aY
cd:
	base.MemoryCopy(m, l0+584, lC, bs)
	goto ce
q:
	mB = 0
	X = mB
	Y = mB
	goto c
f:
	X = dN
	Y = 1
	goto c
ah:
	bK = l1
	dH = au
	bL = c
	lY = base.B2i32(l4 == c)
	dI = 0
	goto au
ai:
	o0 = *(*int64)(unsafe.Add(a, uint32(l0)+672))
	if o0 != 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bt != 0 {
		goto ci
	}
	bu = l3
	bv = l4
cj:
	bw = bv & 15
	if 16 <= uint32(bv) {
		goto ck
	}
	lH = bu
cl:
	if bw != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
r:
	o1 = *(*int64)(unsafe.Add(a, uint32(l0)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = o1 + base.I64_extend_i32_u(l4)
	lI = 1
	om = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	on = om | lI
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(on)
	X = l4
	Y = lI
	goto c
cm:
	if bw != 0 {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bw
	goto r
cp:
	if l4 != 0 {
		goto cq
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l4 + bt
	goto r
ci:
	lE = l0 + 584
	lF = lE + bt
	av = 16 - bt
	if uint32(l4) < uint32(av) {
		goto cp
	}
	if av != 0 {
		goto cs
	}
ct:
	Fn17418(m, b, lE, 16, 1)
	a = m.M
	bu = l3 + av
	bv = l4 - av
	goto cj
cs:
	base.MemoryCopy(m, lF, l3, av)
	goto ct
ck:
	lG = bv & -16
	Fn17418(m, b, bu, lG, 1)
	a = m.M
	lH = bu + lG
	goto cl
cq:
	base.MemoryCopy(m, lF, l3, l4)
	goto cr
cn:
	base.MemoryCopy(m, l0+584, lH, bw)
	goto co
aj:
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	lJ = oo & 15
	if lJ != 0 {
		goto cu
	}
	lO = au
cv:
	oq = lO & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(oq)
	goto ak
cu:
	bx = 23626224
	T = 16 - lJ
	by = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if by != 0 {
		goto cw
	}
	bz = bx
	bA = T
cx:
	bB = bA & 15
	if 16 <= uint32(bA) {
		goto cy
	}
	lN = bz
cz:
	if bB != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
s:
	op = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	lO = op
	goto cv
cA:
	if bB != 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bB
	goto s
cD:
	if T != 0 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = T + by
	goto s
cw:
	lK = l0 + 584
	lL = lK + by
	aw = 16 - by
	if uint32(T) < uint32(aw) {
		goto cD
	}
	if aw != 0 {
		goto cG
	}
cH:
	Fn17418(m, b, lK, 16, 1)
	a = m.M
	bz = bx + aw
	bA = T - aw
	goto cx
cG:
	base.MemoryCopy(m, lL, bx, aw)
	goto cH
cy:
	lM = bA & -16
	Fn17418(m, b, bz, lM, 1)
	a = m.M
	lN = bz + lM
	goto cz
cE:
	base.MemoryCopy(m, lL, bx, T)
	goto cF
cB:
	base.MemoryCopy(m, l0+584, lN, bB)
	goto cC
al:
	if l4 != c+16 {
		goto q
	}
	f = c
	goto am
an:
	os = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	ot = *(*int32)(unsafe.Add(a, uint32(os)+4))
	ou = m.T0[ot].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0+128, l1, l3, f)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bC != 0 {
		goto cI
	}
	bD = l1
	bE = f
cJ:
	bF = bE & 15
	if 16 <= uint32(bE) {
		goto cK
	}
	lT = bD
cL:
	if bF != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
t:
	goto at
cM:
	if bF != 0 {
		goto cN
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bF
	goto t
cP:
	if f != 0 {
		goto cQ
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = f + bC
	goto t
cI:
	lQ = l0 + 584
	lR = lQ + bC
	ax = 16 - bC
	if uint32(f) < uint32(ax) {
		goto cP
	}
	if ax != 0 {
		goto cS
	}
cT:
	Fn17418(m, b, lQ, 16, 1)
	a = m.M
	bD = l1 + ax
	bE = f - ax
	goto cJ
cS:
	base.MemoryCopy(m, lR, l1, ax)
	goto cT
cK:
	lS = bE & -16
	Fn17418(m, b, bD, lS, 1)
	a = m.M
	lT = bD + lS
	goto cL
cQ:
	base.MemoryCopy(m, lR, l1, f)
	goto cR
cN:
	base.MemoryCopy(m, l0+584, lT, bF)
	goto cO
as:
	if bJ != 0 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ
	goto m
cW:
	if f != 0 {
		goto cX
	}
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = f + bG
	goto m
ao:
	lU = l0 + 584
	lV = lU + bG
	ay = 16 - bG
	if uint32(f) < uint32(ay) {
		goto cW
	}
	if ay != 0 {
		goto cZ
	}
c0:
	Fn17418(m, b, lU, 16, 1)
	a = m.M
	bH = l3 + ay
	bI = f - ay
	goto ap
cZ:
	base.MemoryCopy(m, lV, l3, ay)
	goto c0
aq:
	lW = bI & -16
	Fn17418(m, b, bH, lW, 1)
	a = m.M
	lX = bH + lW
	goto ar
cX:
	base.MemoryCopy(m, lV, l3, f)
	goto cY
cU:
	base.MemoryCopy(m, l0+584, lX, bJ)
	goto cV
av:
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	lZ = oB & 15
	if lZ != 0 {
		goto c1
	}
	l9 = dH
c2:
	oD = l9 & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(oD)
	goto aw
c1:
	bM = 23626224
	U = 16 - lZ
	bN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bN != 0 {
		goto c3
	}
	bO = bM
	bP = U
c4:
	bQ = bP & 15
	if 16 <= uint32(bP) {
		goto c5
	}
	l8 = bO
c6:
	if bQ != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
u:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	l9 = oC
	goto c2
c7:
	if bQ != 0 {
		goto c8
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bQ
	goto u
da:
	if U != 0 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = U + bN
	goto u
c3:
	l5 = l0 + 584
	l6 = l5 + bN
	az = 16 - bN
	if uint32(U) < uint32(az) {
		goto da
	}
	if az != 0 {
		goto dd
	}
de:
	Fn17418(m, b, l5, 16, 1)
	a = m.M
	bO = bM + az
	bP = U - az
	goto c4
dd:
	base.MemoryCopy(m, l6, bM, az)
	goto de
c5:
	l7 = bP & -16
	Fn17418(m, b, bO, l7, 1)
	a = m.M
	l8 = bO + l7
	goto c6
db:
	base.MemoryCopy(m, l6, bM, U)
	goto dc
c8:
	base.MemoryCopy(m, l0+584, l8, bQ)
	goto c9
ax:
	bS = 23626224
	V = 16 - ma
	bT = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bT != 0 {
		goto df
	}
	bU = bS
	bV = V
dg:
	bW = bV & 15
	if 16 <= uint32(bV) {
		goto dh
	}
	me = bU
di:
	if bW != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
v:
	goto ay
dj:
	if bW != 0 {
		goto dk
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bW
	goto v
dm:
	if V != 0 {
		goto dn
	}
do:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = V + bT
	goto v
df:
	mb = l0 + 584
	mc = mb + bT
	aA = 16 - bT
	if uint32(V) < uint32(aA) {
		goto dm
	}
	if aA != 0 {
		goto dp
	}
dq:
	Fn17418(m, b, mb, 16, 1)
	a = m.M
	bU = bS + aA
	bV = V - aA
	goto dg
dp:
	base.MemoryCopy(m, mc, bS, aA)
	goto dq
dh:
	md = bV & -16
	Fn17418(m, b, bU, md, 1)
	a = m.M
	me = bU + md
	goto di
dn:
	base.MemoryCopy(m, mc, bS, V)
	goto do
dk:
	base.MemoryCopy(m, l0+584, me, bW)
	goto dl
aD:
	if b0 != 0 {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b0
	goto n
dt:
	base.MemoryCopy(m, mg, bR, aB)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aB + bX
	goto n
az:
	mf = l0 + 584
	mg = mf + bX
	aC = 16 - bX
	if uint32(aB) < uint32(aC) {
		goto dt
	}
	if aC != 0 {
		goto du
	}
dv:
	Fn17418(m, b, mf, 16, 1)
	a = m.M
	bY = bR + aC
	bZ = aB - aC
	goto aA
du:
	base.MemoryCopy(m, mg, bR, aC)
	goto dv
aB:
	mh = bZ & -16
	Fn17418(m, b, bY, mh, 1)
	a = m.M
	mi = bY + mh
	goto aC
dr:
	base.MemoryCopy(m, l0+584, mi, b0)
	goto ds
aE:
	mj = aD
	goto aF
dw:
	dN = l4 - 16
	goto f
aG:
	if mk != 0 {
		goto dx
	}
	mn = 0
	b1 = mn
	mo = mn
dy:
	mp = e + b1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(mp))))
	mq = dI + b1
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(mq))))
	mr = 1
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(mp+mr))))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(mq+mr))))
	ms = mo | (oK ^ oL) | (oM ^ oN)
	mt = b1 + 2
	if 16 != mt {
		b1 = mt
		mo = ms
		goto dy
	}
	if ms == 0 {
		goto dw
	}
	if bL != 0 {
		goto dz
	}
dA:
	X = 0
	Y = 0
	goto c
dx:
	o3 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = o4
	dN = l4
	goto f
dz:
	base.MemoryFill(m, bK-bL, int32(0), bL)
	goto dA
aH:
	dM = 0
	goto aL
aI:
	b3 = W
	mu = W
dB:
	mv = e + b3
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(mv))))
	mw = aD + b3
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	mx = 1
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(mv+mx))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(mw+mx))))
	dJ = mu | (oO ^ oP) | (oQ ^ oR)
	dK = b3 + 2
	if b2&-2 != dK {
		b3 = dK
		mu = dJ
		goto dB
	}
	if b2&1 == 0 {
		mz = dJ
		goto aK
	}
	dL = dK
	my = dJ
	goto aJ
aM:
	mA = W
	goto aN
}
func Fn19669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bH, b, F, d, c, w, x, n, K, g, L, N, O, P, Q, R int32
	var S, T, U, G, y, i, e, V, bI, W, X, Y, bJ, Z, aa, ab int32
	var bK, ac, ad, ae, bL, af, ag, ah, bM, ai, aj, ak, al, bN, am, an int32
	var ao, ap, bO, aq, ar, as, at, bP, au, av, aw, j, bQ, q, bR, p int32
	var ax, bS, ay, az, bT, aA, aB, bU, aC, aD, aE, aF, bV, aG, aH, bW int32
	var aI, aJ, bX, aK, aL, aM, bY, aN, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, r, s, aO, o, aP, h, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var z, H, k, f, aZ, co, a0, a1, a2, cp, a3, a4, a5, cq, a6, a7 int32
	var a8, cr, a9, ba, bb, cs, bc, bd, be, bf, ct, bg, bh, bi, bj, cu int32
	var bk, bl, bm, bn, cv, bo, A, t, cw, bp, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, u, v, l, cW, B, cX, C, bq, cY, br, bs, cZ, bt int32
	var bu, c0, bv, bw, bx, by, c1, bz, bA, c2, bB, bC, c3, bD, bE, bF int32
	var bG, D, E int32
	var I, J int64
	bH = m.G0
	b = bH - 32
	m.G0 = b
	F = base.I32_div_s(l2, int32(8))
	if 4294967232 <= uint32(l2-65) {
		goto F
	}
G:
	m.G0 = b + 32
	return
F:
	d = base.I32_div_s(l2+7, int32(8))
	c = l2 - F<<3
	w = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l6 != 0 {
		goto H
	}
	if uint32(l3) < uint32(d) {
		D = x
		E = w
		goto a
	}
	o = 8 - c
	aP = d - 1
	h = b + F
	aQ = h + 2
	aR = h + 3
	aS = h + 4
	aT = h + 5
	aU = h + 6
	aV = h + 7
	aW = l0
	aX = l1
	aY = l3
	z = w
	H = x
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	Fn17501(m, b+24, l4, 1)
	a = m.M
	k = aW + d
	f = 0
	switch aP {
	case 0:
		bk = k
		bl = f
		bm = f
		goto d
	case 1:
		bg = k
		bh = f
		bi = f
		goto e
	case 2:
		bc = k
		bd = f
		be = f
		goto f
	case 3:
		a9 = k
		ba = f
		goto g
	case 4:
		a6 = k
		a7 = f
		goto h
	case 5:
		a3 = k
		a4 = f
		goto i
	case 6:
		a0 = k
		a1 = f
		goto j
	case 7:
		goto J
	default:
		bo = k
		A = f
		t = f
	}
K:
	if l2 == 32 {
		goto L
	}
	if base.B2i32(l2 != 64) == 0 {
		u = t
		v = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if c != 0 {
		goto M
	}
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	u = base.I32_wrap_i64(J)
	v = base.I32_wrap_i64(int64(uint64(J) >> 32))
b:
	l = aX + d
	cW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = cW ^ A
	cX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = cX ^ t
	switch aP {
	case 0:
		bD = l
		goto k
	case 1:
		bB = l
		goto l
	case 2:
		bz = l
		goto m
	case 3:
		bx = l
		goto n
	case 4:
		bv = l
		goto o
	case 5:
		bt = l
		goto p
	case 6:
		br = l
		goto q
	case 7:
		goto N
	default:
		bF = l
	}
O:
	bG = aY - d
	if uint32(d) <= uint32(bG) {
		aW = bo + d
		aX = bF + d
		aY = bG
		z = v
		H = u
		goto I
	}
	D = u
	E = v
a:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
	goto G
H:
	if uint32(l3) < uint32(d) {
		D = x
		E = w
		goto a
	}
	n = 8 - c
	K = d - 1
	g = b + F
	L = g + 2
	N = g + 3
	O = g + 4
	P = g + 5
	Q = g + 6
	R = g + 7
	S = l0
	T = l1
	U = l3
	G = x
	y = w
P:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	Fn17501(m, b+24, l4, 1)
	a = m.M
	i = S + d
	e = 0
	switch K {
	case 0:
		aq = i
		ar = e
		as = e
		goto r
	case 1:
		am = i
		an = e
		ao = e
		goto s
	case 2:
		ai = i
		aj = e
		ak = e
		goto t
	case 3:
		af = i
		ag = e
		goto u
	case 4:
		ac = i
		ad = e
		goto v
	case 5:
		Z = i
		aa = e
		goto w
	case 6:
		W = i
		X = e
		goto x
	case 7:
		goto Q
	default:
		au = i
		av = e
		aw = e
	}
R:
	j = T + d
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = bQ ^ av
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = bR ^ aw
	switch K {
	case 0:
		aK = j
		goto y
	case 1:
		aI = j
		goto z
	case 2:
		aG = j
		goto A
	case 3:
		aE = j
		goto B
	case 4:
		aC = j
		goto C
	case 5:
		aA = j
		goto D
	case 6:
		ay = j
		goto E
	case 7:
		goto S
	default:
		aM = j
	}
T:
	if l2 == 32 {
		goto U
	}
	if base.B2i32(l2 != 64) == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if c != 0 {
		goto W
	}
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	r = base.I32_wrap_i64(I)
	s = base.I32_wrap_i64(int64(uint64(I) >> 32))
c:
	aO = U - d
	if uint32(d) <= uint32(aO) {
		S = au + d
		T = aM + d
		U = aO
		G = r
		y = s
		goto P
	}
	D = r
	E = s
	goto a
r:
	at = aq - 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = at
	av = ar
	aw = as | bP
	goto R
s:
	ap = am - 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = ap
	ar = an
	as = bO<<8 | ao
	goto r
t:
	al = ai - 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	am = al
	an = aj
	ao = bN<<16 | ak
	goto s
u:
	ah = af - 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = ah
	aj = ag
	ak = bM << 24
	goto t
v:
	ae = ac - 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = ae
	ag = ad | bL
	goto u
w:
	ab = Z - 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = ab
	ad = bK<<8 | aa
	goto v
x:
	Y = W - 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = Y
	aa = bJ<<16 | X
	goto w
Q:
	V = i - 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = V
	X = bI << 24
	goto x
y:
	aL = aK - 1
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(p)
	aM = aL
	goto T
z:
	aJ = aI - 1
	bX = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bX)
	aK = aJ
	goto y
A:
	aH = aG - 1
	bW = int32(uint32(p) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bW)
	aI = aH
	goto z
B:
	aF = aE - 1
	bV = int32(uint32(p) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bV)
	aG = aF
	goto A
C:
	aD = aC - 1
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(q)
	aE = aD
	goto B
D:
	aB = aA - 1
	bU = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bU)
	aC = aB
	goto C
E:
	az = ay - 1
	bT = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bT)
	aA = az
	goto D
S:
	ax = j - 1
	bS = int32(uint32(q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bS)
	ay = ax
	goto E
U:
	r = y
	s = p
	goto c
V:
	r = p
	s = q
	goto c
W:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aN = g + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	b0 = int32(int64(bY<<(uint(c)%32)) | int64(int32(uint32(bZ)>>(uint(n)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	b3 = int32(int64(b1<<(uint(c)%32)) | int64(int32(uint32(b2)>>(uint(n)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(b3)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	b6 = int32(int64(b4<<(uint(c)%32)) | int64(int32(uint32(b5)>>(uint(n)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	b9 = int32(int64(b7<<(uint(c)%32)) | int64(int32(uint32(b8)>>(uint(n)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cc = int32(int64(ca<<(uint(c)%32)) | int64(int32(uint32(cb)>>(uint(n)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cc)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cf = int32(int64(cd<<(uint(c)%32)) | int64(int32(uint32(ce)>>(uint(n)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ci = int32(int64(cg<<(uint(c)%32)) | int64(int32(uint32(ch)>>(uint(n)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(ci)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	cl = int32(int64(cj<<(uint(c)%32)) | int64(int32(uint32(ck)>>(uint(n)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = cm
	s = cn
	goto c
d:
	bn = bk - 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	bo = bn
	A = bl
	t = bm | cv
	goto K
e:
	bj = bg - 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = bj
	bl = bh
	bm = cu<<8 | bi
	goto d
f:
	bf = bc - 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = bf
	bh = bd
	bi = ct<<16 | be
	goto e
g:
	bb = a9 - 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bc = bb
	bd = ba
	be = cs << 24
	goto f
h:
	a8 = a6 - 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = a8
	ba = a7 | cr
	goto g
i:
	a5 = a3 - 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = a5
	a7 = cq<<8 | a4
	goto h
j:
	a2 = a0 - 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = a2
	a4 = cp<<16 | a1
	goto i
J:
	aZ = k - 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = aZ
	a1 = co << 24
	goto j
L:
	u = z
	v = t
	goto b
M:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bp = h + 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	cy = int32(int64(cw<<(uint(c)%32)) | int64(int32(uint32(cx)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cB = int32(int64(cz<<(uint(c)%32)) | int64(int32(uint32(cA)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cE = int32(int64(cC<<(uint(c)%32)) | int64(int32(uint32(cD)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cH = int32(int64(cF<<(uint(c)%32)) | int64(int32(uint32(cG)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cK = int32(int64(cI<<(uint(c)%32)) | int64(int32(uint32(cJ)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cN = int32(int64(cL<<(uint(c)%32)) | int64(int32(uint32(cM)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cQ = int32(int64(cO<<(uint(c)%32)) | int64(int32(uint32(cP)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	cT = int32(int64(cR<<(uint(c)%32)) | int64(int32(uint32(cS)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = cU
	v = cV
	goto b
k:
	bE = bD - 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(C)
	bF = bE
	goto O
l:
	bC = bB - 1
	c3 = int32(uint32(C) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(c3)
	bD = bC
	goto k
m:
	bA = bz - 1
	c2 = int32(uint32(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(c2)
	bB = bA
	goto l
n:
	by = bx - 1
	c1 = int32(uint32(C) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(c1)
	bz = by
	goto m
o:
	bw = bv - 1
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(B)
	bx = bw
	goto n
p:
	bu = bt - 1
	c0 = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(c0)
	bv = bu
	goto o
q:
	bs = br - 1
	cZ = int32(uint32(B) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(cZ)
	bt = bs
	goto p
N:
	bq = l - 1
	cY = int32(uint32(B) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(cY)
	br = bq
	goto q
}
func Fn19937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, a7, b, E, V, a8, F, G, a9, ba, bb, ak, bc, bd, W, w int32
	var al, am, be, an, bf, e, bg, g, ao, bh, bi, bj, ap, bk, bl, bm int32
	var aq, bn, ar, bo, bp, bq, br, as, bs, bt, X, at, bu, au, Y, bv int32
	var bw, bx, by, Z, av, aw, x, bz, bA, i, bB, bC, ax, aa, bD, bE int32
	var ay, H, I, n, h, c, f, y, bF, bG, o, bH, j, z, J, bI int32
	var bJ, bK, bL, bM, bN, az, bO, bP, bQ, ab, bR, p, bS, K, bT, bU int32
	var bV, L, bW, N, aA, aB, ac, aC, q, aD, aE, bX, bY, bZ, aF, b0 int32
	var aG, ad, b1, aH, ae, b2, A, b3, aI, b4, aJ, b5, aK, b6, b7, aL int32
	var b8, r, aM, aN, aO, b9, ca, cb, cc, cd, aP, aQ, O, ce, cf, cg int32
	var ch, ci, cj, aR, ck, s, B, cl, cm, cn, co, cp, cq, aS, cr, cs int32
	var ct, cu, cv, cw, k, t, cx, P, cy, cz, cA, l, aT, cB, cC, C int32
	var aU, aV, aW, cD, aX, cE, cF, cG, cH, cI, cJ, cK, D, u, cL, Q int32
	var cM, cN, cO, aY, R, S, cP, cQ, aZ, cR, cS, cT, a0, cU, cV, cW int32
	var cX, a1, cY, cZ, af, c0, a2, c1, a3, d, c2, c3, c4, c5, c6, c7 int32
	var ag, ah int32
	var ai, T, a4, aj, a5, U, c8, a6, c9 int64
	_, _ = c3, c6
	v = 0
	a7 = m.G0
	b = a7 - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a8
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 6 < uint32(F) {
		ah = F
		goto j
	}
	if int32(1)<<(uint(F)%32)&97 == 0 {
		ah = F
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 == 0 {
		goto k
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(V)+20)))
	if ba != 2 {
		goto k
	}
	W = 1
	w = 5
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al != 0 {
		e = al
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = Fn19931(m, am, am, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if an != 0 {
		e = an
		goto m
	}
	H = 1
	I = v
f:
	n = H
	h = v
	c = I
	f = v
	y = v
c:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	o = *(*int32)(unsafe.Add(a, uint32(bG)+48))
	if l1 == 0 {
		q = n
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = bH
	z = n
	J = 1
n:
	if uint32(o) < uint32(j) {
		q = z
		goto g
	}
	if z != 0 {
		q = z
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, _consts[128]))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+36))
	bM = base.I32_div_u_s(bI, bL)
	if bM+1 != j {
		goto u
	}
	N = 0
	aA = j
v:
	aB = 1
	ac = aA + aB
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac
	aC = J + aB
	if l1 < 0 {
		j = ac
		z = N
		J = aC
		goto n
	}
	if J < l1 {
		j = ac
		z = N
		J = aC
		goto n
	}
	q = N
g:
	if q == 101 {
		goto o
	}
	if q != 0 {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o - aD + 1
	if uint32(o) < uint32(aD) {
		goto o
	}
	aE = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bX != 0 {
		d = aE
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(aF)+96)) = l0
	d = aE
b:
	if W == 0 {
		goto w
	}
x:
	if d == 3082 {
		goto y
	}
	ag = d
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = ag
j:
	m.G0 = b + 16
	return ah
k:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bb != 0 {
		goto A
	}
	ak = 0
	bc = Fn19938(m, E, ak, ak)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	W = v
	w = bc
	goto l
A:
	W = 1
	w = 0
	goto l
a:
	return 0
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao|w == 0 {
		goto B
	}
	if w != 0 {
		H = w
		I = g
		goto f
	}
	aq = ao
C:
	if aq != 0 {
		goto D
	}
	ar = l0 + 12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bo == 0 {
		goto E
	}
F:
	bq = Fn19938(m, e, 2, ar)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Z = bq
G:
	if Z != 0 {
		H = Z
		I = g
		goto f
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	av = e
H:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bA)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+5)))
	ax = base.B2i32(bC == 5)
	if ax == 0 {
		goto I
	}
	if x != i {
		goto q
	}
	n = 0
	h = i
	c = g
	f = i
	y = 1
	goto c
B:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+36))
	ap = 0
	bk = Fn19939(m, e, bj, ap, ap)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 7 {
		H = 7
		I = g
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = bm
	goto C
D:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = bn
	goto H
J:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	X = *(*int32)(unsafe.Add(a, uint32(bt)+40))
	at = 8
	*(*int32)(unsafe.Add(a, uint32(ar))) = int32(uint32((X^base.I32_rotr(X, int32(16)))&-16711936)>>(uint(at)%32)) ^ base.I32_rotr(X, at)
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+504))
	Y = *(*int32)(unsafe.Add(a, uint32(as)))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	if au <= bv {
		goto p
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+6)))
	if bw == 0 {
		goto p
	}
	bx = Fn19940(m, Y, au)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Z = bx
	goto G
E:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 1 < uint32(bp) {
		goto J
	}
	goto F
q:
	n = 8
	h = x
	c = g
	f = i
	y = ax
	goto c
I:
	aa = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if bD != 0 {
		goto K
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ay = base.B2i32(bE == 0)
L:
	if ay != 0 {
		goto M
	}
	if x != i {
		goto q
	}
	n = aa
	h = x
	c = g
	f = i
	y = 0
	goto c
K:
	ay = aa
	goto L
M:
	n = aa
	h = x
	c = g
	f = i
	y = 0
	goto c
u:
	bN = *(*int32)(unsafe.Add(a, uint32(G)+220))
	az = m.T0[bN].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, j, b+8, 2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if az != 0 {
		L = az
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ab = Fn19941(m, l0, j, bQ, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		L = ab
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if bS&32 != 0 {
		goto N
	}
	Fn19910(m, p)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	L = ab
h:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = L
	aA = bW
	goto v
N:
	K = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+144))
	*(*int32)(unsafe.Add(a, uint32(K)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(K)+128))
	*(*int32)(unsafe.Add(a, uint32(K)+128)) = bU - 1
	L = ab
	goto h
o:
	if o != 0 {
		A = o
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+48)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b1
	aH = 1
	ae = Fn19942(m, ad)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if ae == 101 {
		A = aH
		goto r
	}
	if ae != 0 {
		d = ae
		goto b
	}
	A = aH
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = Fn19943(m, b3, aI, b4+aI)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aJ != 0 {
		d = aJ
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK != 0 {
		goto O
	}
P:
	if y != 0 {
		goto Q
	}
R:
	if f < h {
		goto S
	}
	cX = base.I32_div_s(f, h)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cX * A
	a1 = 0
	cY = Fn19949(m, c, a1, a1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	af = cY
T:
	if af != 0 {
		d = af
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = Fn19951(m, c0, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if a2 != 0 {
		goto U
	}
	a3 = 101
V:
	d = a3
	goto b
O:
	Fn19944(m, aK)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto P
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = Fn19945(m, b7, 2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aL != 0 {
		d = aL
		goto b
	}
	goto R
S:
	ai = base.I64_extend_i32_s(f)
	r = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aM = base.I32_div_s(h, f)
	aN = 1
	aO = base.I32_div_s(A+aM-aN, aM)
	b9 = *(*int32)(unsafe.Add(a, _consts[128]))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+36))
	cd = base.I32_div_u_s(b9, cc)
	aP = aO - base.B2i32(aO == cd+aN)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aP) <= uint32(aQ) {
		goto W
	}
X:
	cB = Fn19949(m, c, 0, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	C = cB
Y:
	T = base.I64_extend_i32_s(A) * ai
	aU = base.B2i32(C == 0)
	if C != 0 {
		R = aU
		S = C
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, _consts[128]))
	a4 = base.I64_extend_i32_s(aV + h)
	if T < a4 {
		goto Z
	}
	aj = a4
aa:
	a5 = base.I64_extend_i32_s(aV + f)
	if aj <= a5 {
		R = aU
		S = C
		goto i
	}
	U = a5
ab:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	c8 = base.I64_div_s(U, ai)
	cD = *(*int32)(unsafe.Add(a, uint32(G)+220))
	aX = m.T0[cD].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, base.I32_wrap_i64(c8)+1, b+8, aW)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aX == 0 {
		goto ac
	}
	D = aX
ad:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto s
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if cL&32 != 0 {
		goto ae
	}
	Fn19910(m, u)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
s:
	aY = base.B2i32(D == 0)
	if D != 0 {
		R = aY
		S = D
		goto i
	}
	a6 = U + ai
	if a6 < aj {
		U = a6
		goto ab
	}
	R = aY
	S = D
i:
	if R == 0 {
		d = S
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+24))
	aZ = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, r, b+8)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if aZ != 0 {
		d = aZ
		goto b
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if T < c9 {
		goto af
	}
ag:
	cV = Fn19950(m, c, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	af = cV
	goto T
W:
	O = aP
ah:
	ce = *(*int32)(unsafe.Add(a, _consts[128]))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+36))
	ci = base.I32_div_u_s(ce, ch)
	if O == ci+1 {
		l = 0
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aR = m.T0[cj].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, O, b+8, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aR != 0 {
		l = aR
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	if cl&4 == 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(cm) < uint32(cn) {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if co == 0 {
		goto ai
	}
	cp = Fn19946(m, s)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	k = cp
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		l = k
		goto d
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if cx&32 != 0 {
		goto aj
	}
	Fn19910(m, t)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	l = k
d:
	if l == 0 {
		goto ak
	}
al:
	if l != 0 {
		C = l
		goto Y
	}
	goto X
t:
	aS = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if aS != 0 {
		k = aS
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(B)+156))
	cs = *(*int32)(unsafe.Add(a, uint32(B)+168))
	if uint32(cs) < uint32(cr) {
		goto am
	}
	cv = Fn19948(m, s)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	k = cv
	goto e
ai:
	k = 0
	goto e
am:
	ct = Fn19947(m, s)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	k = ct
	goto e
aj:
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(P)+144))
	*(*int32)(unsafe.Add(a, uint32(P)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(P)+128))
	*(*int32)(unsafe.Add(a, uint32(P)+128)) = cz - 1
	l = k
	goto d
ak:
	aT = O + 1
	if uint32(aT) <= uint32(aQ) {
		O = aT
		goto ah
	}
	goto al
Z:
	aj = T
	goto aa
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cJ = m.T0[cI].(func(*base.Module, int32, int32, int32, int64) int32)(m, r, cG, f, U)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	D = cJ
	goto ad
ae:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(Q)+144))
	*(*int32)(unsafe.Add(a, uint32(Q)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	*(*int32)(unsafe.Add(a, uint32(Q)+128)) = cN - 1
	goto s
af:
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	a0 = m.T0[cT].(func(*base.Module, int32, int64) int32)(m, r, T)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if a0 != 0 {
		d = a0
		goto b
	}
	goto ag
U:
	a3 = a2
	goto V
w:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c3 = Fn19952(m, c2, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c6 = Fn19951(m, c5, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto x
y:
	ag = 7
	goto z
}
func Fn20189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, cb, f, aQ, n, aR, aS, o, aT, X, cc, cd, ce, aU, cf, cg int32
	var Y, ch, aV, aW, ci, cj, aX, ck, b, cl, cm, cn, aY, Z, z, aZ int32
	var co, A, cp, cq, cr, a0, cs, ct, u, aa, J, ab, B, a1, a2, cu int32
	var cv, a3, cw, cx, a4, a5, cy, cz, C, a6, a7, v, cA, cB, a8, a9 int32
	var cC, cD, ba, cE, bb, bc, ac, bd, be, D, ad, h, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, bf, bg, bh, K, cN, cO, c, ae, af, ag, L, bi int32
	var bj, ah, ai, aj, bk, p, ak, bl, al, bm, am, cP, an, ao, i, ap int32
	var cQ, bn, bo, bp, bq, br, bs, cR, q, aq, bt, ar, bu, as, cS, at int32
	var au, j, av, cT, bv, bw, bx, by, cU, cV, bz, bA, N, aw, ax, r int32
	var ay, bB, az, bC, aA, cW, aB, aC, k, aD, cX, bD, bE, bF, bG, cY int32
	var E, bH, aE, bI, cZ, aF, c0, c1, c2, w, c3, bJ, bK, c4, aG, bL int32
	var bM, bN, x, bO, O, bP, bQ, P, c5, bR, aH, aI, bS, aJ, c6, s int32
	var aK, Q, aL, F, g, d, c7, c8, bT, c9, da, y, db, dc, dd, bU int32
	var G, de, df, bV, dg, dh, aM, bW, bX, aN, bY, H, aO, l, di, dj int32
	var dk, dl, dm, dn, do, dp, bZ, b0, b1, b2, dq, R, dr, ds, b3, b4 int32
	var dt, b5, du, S, I, T, dv, e int32
	var dw, dx, dy, dz, dA, b6, dB, dC, dD, U, dE, b7, b8, dF, b9, t int64
	var dG, dH, dI, ca, dJ, dK, dL, dM, V, dN, dO, W int64
	aP = 0
	cb = m.G0
	f = cb - 32
	m.G0 = f
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aQ != 0 {
		e = aQ
		goto a
	}
	n = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aR <= l2 {
		e = n
		goto a
	}
	aS = base.B2i32(l1 != 1)
	o = l2 + aS
	if o < aR {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	if aS == 0 {
		goto q
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if b == 0 {
		goto r
	}
s:
	if o == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aY = 48
	Z = cn + o*aY
	z = Z - aY
	if z == 0 {
		goto i
	}
	aZ = Z - 28
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	A = Fn20119(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if A != 0 {
		goto t
	}
	e = 7
a:
	m.G0 = f + 32
	return e
o:
	aT = o
	X = o*48 + 16
u:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+X)))
	Fn19966(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	aU = aT + 1
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aU < cf {
		aT = aU
		X = X + 48
		goto u
	}
	goto p
b:
	return 0
q:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Y = cg + o*48
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if ch == 0 {
		e = n
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		e = n
		goto a
	}
	if aW == 23765400 {
		goto v
	}
	aX = n
w:
	ck = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ck
	e = aX
	goto a
v:
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(Y)+24)))
	dx = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	ci = Fn20184(m, aV, dw*(dx+4))
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	aX = ci
	goto w
r:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm == 0 {
		e = n
		goto a
	}
	goto s
e:
	Fn19966(m, T)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	if I != 0 {
		e = I
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = W
	e = 0
	goto a
j:
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(g)+24)))
	dO = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dN * (dO + 4)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if d != 0 {
		goto x
	}
	if aL != 0 {
		S = Q
		I = aL
		T = F
		W = V
		goto e
	}
f:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b3 = ds - 1
y:
	b4 = b3 + 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(dt) <= uint32(b4) {
		goto z
	}
	b5 = Fn20177(m, l0, f+8, F, 0, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	if b5 == 0 {
		b3 = b4
		goto y
	}
	S = Q
	I = b5
	T = F
	W = V
	goto e
g:
	dG = *(*int64)(unsafe.Add(a, uint32(x)))
	if t <= dG {
		goto A
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bQ
	P = Fn20176(m, l0, bQ, t, f+20, f+8)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bR == 0 {
		goto B
	}
	aH = bR
C:
	if P != 0 {
		s = P
		goto c
	}
	if aH == 0 {
		s = P
		goto c
	}
	aI = 1
D:
	dM = *(*int64)(unsafe.Add(a, uint32(x)))
	if t <= dM {
		goto E
	}
	bS = 1
	aJ = Fn20177(m, l0, x, O, bS, bS)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	if aJ != 0 {
		s = aJ
		goto c
	}
	if uint32(aI) < uint32(aH) {
		aI = aI + 1
		goto D
	}
	s = aJ
c:
	if s == 0 {
		goto g
	}
	aK = s
F:
	if bO != 0 {
		S = x
		I = aK
		T = O
		W = t
		goto e
	}
	Q = x
	aL = aK
	F = O
	g = bP
	V = t
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(aG))) = 0
	x = aG
	bO = bL
	O = bM
	bP = bN
	t = b9
	goto g
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(c2)
	w = l0 + 80
	U = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if c3 != 0 {
		aG = w
		bL = aP
		bM = A
		bN = z
		b9 = U
		goto k
	}
	dE = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(w))) = dE
	b7 = *(*int64)(unsafe.Add(a, uint32(Z-40)))
	if b7 == 0 {
		goto G
	}
	b8 = b7
l:
	dF = *(*int64)(unsafe.Add(a, uint32(w)))
	if b8 <= dF {
		goto H
	}
	bJ = 1
	bK = Fn20177(m, l0, w, A, bJ, bJ)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	if bK == 0 {
		goto l
	}
	Q = w
	aL = bK
	F = A
	g = z
	V = U
	goto j
i:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cr)
	if b == 0 {
		goto I
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cs == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	dz = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = dA
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b6 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = b6
	dB = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dD
	J = base.I32_wrap_i64(b6)
	if uint32(J+1) <= uint32(aa) {
		goto K
	}
	C = J
	a6 = n
L:
	if C == aa {
		goto d
	}
	if C == 0 {
		goto d
	}
	a7 = C + 33
	v = int32(uint32(a7) >> 12)
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cA <= v {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(cB+v<<2)))
	if a8 == 0 {
		goto m
	}
	if v != 0 {
		goto M
	}
	a9 = 136
N:
	bc = C
	ac = a8
	bd = a9
O:
	if v != 0 {
		goto P
	}
	be = 0
Q:
	D = bc - be
	ad = 0
R:
	h = ad + ac
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))))
	if D < cF {
		goto S
	}
T:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))))
	if D < cH {
		goto U
	}
V:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))))
	if D < cJ {
		goto W
	}
X:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[132]))))
	if D < cL {
		goto Y
	}
Z:
	bf = ad + 8
	if bf != 16384 {
		ad = bf
		goto R
	}
	bg = D<<2 + bd
	bh = 16384 - bg
	if bh == 0 {
		goto d
	}
	base.MemoryFill(m, bg+ac, int32(0), bh)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	K = a6
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	cO = m.G0
	c = cO - 176
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ae != 0 {
		goto ab
	}
	bz = 0
	base.MemoryFill(m, c, bz, int32(128))
	bA = bz
ac:
	N = bA
	aw = 1
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(c+aw<<2)))
	if ax == 0 {
		E = N
		goto n
	}
	if N == 0 {
		goto ae
	}
	ay = N
	az = c + 128
	aA = ax
	r = ay
	bB = az
	bC = aA
af:
	cW = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aC = bB
	aD = bC
	aB = aC
	k = aD
ag:
	cX = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(cW) < uint32(cX) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = k
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bE != 0 {
		aC = k
		aD = bE
		aB = aC
		k = aD
		goto ag
	}
	bF = r
	bG = k
ai:
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = bF
	cY = *(*int32)(unsafe.Add(a, uint32(c)+144))
	E = cY
n:
	bH = aw + 1
	if bH != 32 {
		N = E
		aw = bH
		goto ad
	}
	m.G0 = c + 176
	if K != 0 {
		e = K
		goto a
	}
	if E == 0 {
		e = K
		goto a
	}
	aE = E
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	aF = Fn20190(m, l0, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	if bI == 0 {
		e = aF
		goto a
	}
	if aF == 0 {
		aE = bI
		goto aj
	}
	e = aF
	goto a
I:
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	a0 = 0
	aG = l0 + 80
	bL = 1
	bM = a0
	bN = a0
	b9 = dy
	goto k
J:
	K = n
	goto aa
K:
	ab = J<<2 + 136
	B = J + 34
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a2 = int32(uint32(B) >> 12)
	if a2 == 0 {
		goto al
	}
	a3 = 2
	cw = *(*int32)(unsafe.Add(a, uint32(a1+a2<<(uint(a3)%32))))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+B&4095<<(uint(a3)%32))))
	a4 = cx
am:
	a5 = Fn20190(m, l0, a4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if a5 == 0 {
		goto an
	}
ao:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = cz
	a6 = a5
	goto L
al:
	cu = *(*int32)(unsafe.Add(a, uint32(a1)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+ab)))
	a4 = cv
	goto am
an:
	if uint32(B-32) <= uint32(aa) {
		ab = ab + 4
		B = B + 1
		goto ak
	}
	goto ao
m:
	cC = Fn20188(m, b, v, f+24)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ba == 0 {
		goto d
	}
	if cC != 0 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v != 0 {
		goto ap
	}
	bb = 136
aq:
	bc = cE
	ac = ba
	bd = bb
	goto O
M:
	a9 = 0
	goto N
ap:
	bb = 0
	goto aq
P:
	be = a7&-4096 - 34
	goto Q
S:
	cG = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))) = uint16(cG)
	goto T
U:
	cI = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))) = uint16(cI)
	goto V
W:
	cK = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))) = uint16(cK)
	goto X
Y:
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[132]))) = uint16(cM)
	goto Z
ab:
	af = ae
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(af)+40))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ag
	if ag != 0 {
		af = ag
		goto ar
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	L = ae
as:
	bi = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bj
	ah = L
	ai = bj
at:
	aj = c + ai<<2
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bk == 0 {
		goto au
	}
	ak = bk
	al = c + 128
	am = ah
	p = ak
	bl = al
	bm = am
av:
	cP = *(*int32)(unsafe.Add(a, uint32(p)+24))
	ao = bl
	ap = bm
	an = ao
	i = ap
aw:
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(cP) < uint32(cQ) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = i
	bo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bo != 0 {
		ao = i
		ap = bo
		an = ao
		i = ap
		goto aw
	}
	bp = p
	bq = i
ay:
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = bp
	br = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	bs = ai + 1
	if bs != 31 {
		ah = br
		ai = bs
		goto at
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aq = cR
	ar = c + 128
	as = br
	q = aq
	bt = ar
	bu = as
az:
	cS = *(*int32)(unsafe.Add(a, uint32(q)+24))
	au = bt
	av = bu
	at = au
	j = av
aA:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(cS) < uint32(cT) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = j
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bw != 0 {
		au = j
		av = bw
		at = au
		j = av
		goto aA
	}
	bx = q
	by = j
aC:
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = bx
	cU = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cU
aD:
	if bi != 0 {
		L = bi
		goto as
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = cV
	goto ac
au:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ah
	goto aD
ax:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = p
	bn = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bn != 0 {
		ak = bn
		al = p
		am = i
		p = ak
		bl = al
		bm = am
		goto av
	}
	bp = i
	bq = p
	goto ay
aB:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = q
	bv = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bv != 0 {
		aq = bv
		ar = q
		as = j
		q = aq
		bt = ar
		bu = as
		goto az
	}
	bx = j
	by = q
	goto aC
ae:
	E = ax
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = r
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bD != 0 {
		ay = bD
		az = r
		aA = k
		r = ay
		bB = az
		bC = aA
		goto af
	}
	bF = k
	bG = r
	goto ai
G:
	b8 = U
	goto l
H:
	x = w
	bO = aP
	O = A
	bP = z
	t = U
	goto g
A:
	aK = 0
	goto F
B:
	dH = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	ca = dH + dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if ca != dJ {
		s = P
		goto c
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	dL = base.I64_div_s(t-ca, dK+8)
	aH = base.I32_wrap_i64(dL)
	goto C
E:
	s = 0
	goto c
x:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if c7 != c8 {
		goto aE
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+32))
	y = da
aF:
	db = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(db) <= uint32(y) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = y
	dc = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dd
	if y == 0 {
		goto aG
	}
	bU = y + 33
	G = int32(uint32(bU) >> 12)
	de = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if G < de {
		goto aH
	}
aI:
	dg = Fn20188(m, d, G, f+24)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bW == 0 {
		R = aM
		goto h
	}
	if dg != 0 {
		R = aM
		goto h
	}
	bX = aM
	aN = bW
aJ:
	if G != 0 {
		goto aK
	}
	bY = 0
aL:
	H = bX - bY
	aO = 0
aM:
	l = aO + aN
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))))
	if H < di {
		goto aN
	}
aO:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))))
	if H < dk {
		goto aP
	}
aQ:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))))
	if H < dm {
		goto aR
	}
aS:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[132]))))
	if H < do {
		goto aT
	}
aU:
	bZ = aO + 8
	if bZ != 16384 {
		aO = bZ
		goto aM
	}
	if G != 0 {
		goto aV
	}
	b0 = 136
aW:
	b1 = H<<2 + b0
	b2 = 16384 - b1
	if b2 != 0 {
		goto aX
	}
aY:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+68))
	R = dq
h:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if uint32(dr) <= uint32(R) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	goto f
aE:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bT
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = c9
	y = bT
	goto aF
aG:
	R = 0
	goto h
aH:
	df = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(df+G<<2)))
	if bV != 0 {
		bX = y
		aN = bV
		goto aJ
	}
	goto aI
aK:
	bY = bU&-4096 - 34
	goto aL
aN:
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))) = uint16(dj)
	goto aO
aP:
	dl = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))) = uint16(dl)
	goto aQ
aR:
	dn = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = uint16(dn)
	goto aS
aT:
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[132]))) = uint16(dp)
	goto aU
aV:
	b0 = 0
	goto aW
aX:
	base.MemoryFill(m, b1+aN, int32(0), b2)
	goto aY
z:
	S = Q
	I = 0
	T = F
	W = V
	goto e
}
func Fn20726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, t, u, af, v, ag, ah, ai, i, d, aj, ak, w, j, x int32
	var c, e, y, al, k, am, an, z, A, ao, B, ap, aq, ar, C, l int32
	var D, E, as, at, au, F, av, aw, ax, ay, G, h, g, az, H, I int32
	var aA, aB, aC, aD, aE, J, aF, aG, aH, n, K, aI, o, p, aJ, L int32
	var aK, aL, aM, q, N, O, aN, aO, aP, P, aQ, aR, Q, aS, R, S int32
	var aT, aU, aV, T, U, aW, aX, V, W, aY, aZ, a0, a1, a2, a3, X int32
	var r, a4, Y, Z, a5, a6, a7, s, a8, a9, ba, aa, bb, bc, bd, f int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, ab, bw, ac, bx, by, bz, bA, bB, ad int32
	var bC, bD, bE int64
	_, _ = bp, br
	ae = m.G0
	b = ae - 256
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if t != 0 {
		goto o
	}
	u = l0
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+219)))
	if af != 2 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if ah == 0 {
		goto q
	}
	i = 25702520
r:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aj != 0 {
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+64)))
	w = 48
	j = l2 + ak*w + 8
	x = 1
	c = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	y = e & w
	if y != 0 {
		k = x
		goto g
	}
	if e&1024 == 0 {
		goto s
	}
t:
	k = base.B2i32(l4&3 != 0)
g:
	am = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if k != 0 {
		goto u
	}
	z = 9075382
v:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	if an&4 != 0 {
		goto w
	}
	A = 9355702
x:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 128
	Fn19872(m, b+232, 8559809, b+112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if e&1280 == 0 {
		goto y
	}
	if e&256 == 0 {
		goto h
	}
	if e&15 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8889594
	Fn19872(m, b+232, 8562725, b+96)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if e&5 != 0 {
		r = 61
		goto i
	}
	if y == 48 {
		goto z
	}
	if e&32 != 0 {
		goto A
	}
	X = 60
B:
	r = X
i:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	Fn19872(m, b+232, 9246668, b - -64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if bc&8 != 0 {
		goto C
	}
D:
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == 0 {
		goto c
	}
	if d == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(be) <= uint32(f) {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(bf) <= uint32(f) {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(f) < uint32(bh) {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = f
c:
	bv = 249
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bv)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if ab == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+bw))) = uint8(ac)
	bx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bx == ac {
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+253)))
	if by&4 != 0 {
		goto d
	}
	bz = Fn19879(m, b+232)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ad = bz
F:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
f:
	m.G0 = b + 256
	return
o:
	u = t
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+104))
	i = ai + l1*20
	goto r
s:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if al != 0 {
		k = x
		goto g
	}
	goto t
u:
	z = 9092894
	goto v
w:
	A = 9037431
	goto x
a:
	return
y:
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+28)))
	if aq&128 != 0 {
		goto G
	}
H:
	if e&131072 != 0 {
		l = 9013486
		goto e
	}
	if e&16384 != 0 {
		l = 9013519
		goto e
	}
	if e&67108928 != 0 {
		goto I
	}
	C = 8568973
J:
	l = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+248))
	E = D + 7
	as = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(as) <= uint32(E) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = E
	au = *(*int32)(unsafe.Add(a, uint32(b)+236))
	F = au + D
	av = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(F)+3)) = av
	aw = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
L:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn19872(m, b+232, l, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if g == 0 {
		goto M
	}
N:
	H = *(*int32)(unsafe.Add(a, uint32(b)+248))
	I = H + 2
	aA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(aA) <= uint32(I) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = I
	aC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aD = 10272
	*(*uint16)(unsafe.Add(a, uint32(aC+H))) = uint16(aD)
P:
	if g == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	switch J - 65534 {
	case 0:
		n = 9138445
		goto m
	case 1:
		goto Q
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+base.I32_extend16_s(J)*12)))
	n = aH
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if G != 0 {
		goto R
	}
	K = 9137635
S:
	Fn19872(m, b+232, K, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if g == 1 {
		goto l
	}
	o = 2
	p = 1
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+o))))
	switch L - 65534 {
	case 0:
		q = 9138445
		goto n
	case 1:
		goto U
	default:
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+base.I32_extend16_s(L)*12)))
	q = aM
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+248))
	O = N + 5
	aN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(aN) <= uint32(O) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = O
	aP = *(*int32)(unsafe.Add(a, uint32(b)+236))
	P = aP + N
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	*(*uint8)(unsafe.Add(a, uint32(P)+4)) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if uint32(p) < uint32(G) {
		goto X
	}
	Q = 9137635
Y:
	Fn19872(m, b+232, Q, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	R = p + 1
	if g != R {
		o = o + 2
		p = R
		goto T
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if S&32 != 0 {
		goto Z
	}
	T = g
	U = S
aa:
	if U&16 != 0 {
		goto ab
	}
ac:
	V = *(*int32)(unsafe.Add(a, uint32(b)+248))
	W = V + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(aY) <= uint32(W) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = W
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	a1 = 41
	*(*uint8)(unsafe.Add(a, uint32(a0+V))) = uint8(a1)
	goto b
ae:
	if k == 0 {
		goto b
	}
	l = 9010145
	goto e
G:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(B)+55)))
	if ar&3 == 2 {
		goto ae
	}
	goto H
I:
	C = 8568964
	goto J
K:
	Fn19867(m, b+232, 9294506, 7)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto L
M:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if az&48 == 0 {
		goto b
	}
	goto N
O:
	Fn19867(m, b+232, 9258761, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto P
Q:
	n = 8889594
	goto m
R:
	K = 9232105
	goto S
U:
	q = 8889594
	goto n
V:
	Fn19867(m, b+232, 9294935, 5)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto W
X:
	Q = 9232105
	goto Y
Z:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	Fn20765(m, b+232, h, aT, g, g, 9154849)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = 1
	U = aV
	goto aa
ab:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	Fn20765(m, b+232, h, aW, g, T, 9155420)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto ac
ad:
	Fn19867(m, b+232, 9258561, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
h:
	if e&1024 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Z = Y + 21
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(a5) <= uint32(Z) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	s = a7 + Y
	bC = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(s)+13)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(s))) = bE
ag:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	if a8&4 != 0 {
		goto ah
	}
	aa = 8561770
ai:
	Fn19872(m, b+232, aa, b+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8889594
	Fn19872(m, b+232, 8569306, b+80)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	r = 60
	goto i
A:
	X = 62
	goto B
af:
	Fn19867(m, b+232, 9293649, 21)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto ag
ah:
	aa = 8560453
	goto ai
C:
	Fn19872(m, b+232, 9072902, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto D
j:
	bl = *(*int32)(unsafe.Add(a, _consts[140]))
	if bl != 0 {
		goto aj
	}
ak:
	bt = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[bt].(func(*base.Module, int32))(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
k:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if bj == 0 {
		goto j
	}
	Fn19856(m, d, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
E:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = f
	goto c
aj:
	bm = *(*int32)(unsafe.Add(a, _consts[142]))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 25702016
	bq = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = bq - bn
	br = 25702052
	bs = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = bs - 1
	goto ak
d:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ad = bB
	goto F
}
func Fn20771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, aL, b, aM, h, u, j, al, aN, aO, aP, aQ, aR, aS, aT, am int32
	var aU, F, aV, o, g, G, H, v, an, aW, aX, aY, aZ, ao, i, ap int32
	var w, a0, aq, a1, I, a2, p, d, a3, ar, a4, a5, J, a6, a7, a8 int32
	var a9, K, ba, bb, bc, bd, L, q, be, bf, N, O, bg, P, bh, Q int32
	var R, bi, S, bj, bk, x, as, bl, at, T, bm, bn, bo, bp, U, bq int32
	var br, bs, bt, V, k, bu, W, bv, X, bw, Y, Z, bx, by, bz, bA int32
	var l, au, bB, f, bC, av, bD, bE, aw, bF, bG, bH, bI, y, bJ, bK int32
	var e, ax, z, aa, ay, bL, bM, bN, az, A, ab, aA, bO, bP, B, bQ int32
	var aB, s, ac, aC, bR, c, bS, C, bT, aD, ad, aE, ae, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, aF, ca, af int32
	var cb, cc, ag, ah, cd, aG, ce, cf, cg, D, aH, aI, ai, aj, ch, ci int32
	var cj, aJ, ck, cl, cm, cn, co, cp, aK int32
	var n, r, E, ak int64
	_, _, _, _ = ce, ch, ck, cn
	t = 0
	aL = m.G0
	b = aL - 176
	m.G0 = b
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aM&8 == t {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if l1 != h+8 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = 0
	base.MemoryFill(m, b+108, al, int32(68))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = Fn20513(m, u, aN, al)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 48
	Fn20516(m, l0, b+108, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aS == 0 {
		goto v
	}
w:
	am = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if am != 0 {
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < aV {
		goto z
	}
	f = t
A:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bC != 0 {
		goto d
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	bD = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if bD == av {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	bG = Fn20488(m, b+8, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if bI != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bK = m.G0
	e = bK - 32
	m.G0 = e
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 14142
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 14112
	if f == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax <= 0 {
		goto b
	}
	z = ax
	aa = f + 8
D:
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ay != 0 {
		goto E
	}
	if z < 2 {
		goto g
	}
F:
	z = z - 1
	aa = aa + 16
	goto D
f:
	m.G0 = b + 176
	return
a:
	return
v:
	Fn20518(m, l0, b+108)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto w
x:
	Fn20066(m, u, am)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto y
z:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = t
	G = t
G:
	H = F + 8 + G<<4
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	if v == 0 {
		l = g
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if an != 180 {
		goto H
	}
I:
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if aZ <= 0 {
		l = g
		goto c
	}
	ao = 0
	i = g
	ap = ao
	w = ao
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = a0 + w
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+10))))
	if a1&2 != 0 {
		x = i
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(aq)))
	if I != 0 {
		goto K
	}
	p = 0
L:
	d = Fn19876(m, o, base.I64_extend_i32_u(p+53))
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if d != 0 {
		goto M
	}
N:
	if i == 0 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ba <= K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	L = i + K<<4
	*(*int32)(unsafe.Add(a, uint32(L+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(L+8))) = d
	q = i
j:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if be != 0 {
		x = q
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	N = q + bf<<4 - 8
	O = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bg+w)))
	if P == O {
		S = O
		goto k
	}
	bh = Fn27955(m, P)
	a = m.M
	Q = bh + 1
	R = Fn19876(m, o, base.I64_extend_i32_u(Q))
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if R == 0 {
		S = O
		goto k
	}
	if Q != 0 {
		goto Q
	}
R:
	S = R
k:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = S
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(N)+9)))
	bk = bj & 65532
	*(*uint16)(unsafe.Add(a, uint32(N)+9)) = uint16(bk)
	x = q
i:
	as = ap + 1
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if as < bl {
		i = x
		ap = as
		w = w + 12
		goto J
	}
	l = x
c:
	au = G + 1
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if au < bB {
		g = l
		G = au
		goto G
	}
	f = l
	goto A
l:
	at = 0
	T = Fn20498(m, o, v, at, at)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if g == 0 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bq <= U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	V = g + U<<4
	*(*int32)(unsafe.Add(a, uint32(V+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(V+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(V+8))) = T
	k = g
m:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if bu != 0 {
		l = k
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if W == 0 {
		l = k
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	X = k + bv<<4 - 8
	bw = Fn27955(m, W)
	a = m.M
	Y = bw + 1
	Z = Fn19876(m, o, base.I64_extend_i32_u(Y))
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if Z == 0 {
		goto n
	}
	if Y == 0 {
		goto n
	}
	base.MemoryCopy(m, Z, W, Y)
n:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Z
	by = int32(*(*uint16)(unsafe.Add(a, uint32(X)+9)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(H)+9)))
	bA = by&65532 | bz&3
	*(*uint16)(unsafe.Add(a, uint32(X)+9)) = uint16(bA)
	l = k
	goto c
H:
	if an != 142 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if aX != 180 {
		goto l
	}
	Fn19917(m, l0, 8553123, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto I
K:
	a2 = Fn27955(m, I)
	a = m.M
	p = a2 & 1073741823
	goto L
M:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	a4 = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(a4)
	a5 = 60
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a5)
	J = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if p == ar {
		goto o
	}
	if p == 0 {
		goto o
	}
	base.MemoryCopy(m, J, I, p)
o:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+J))) = uint8(a6)
	goto N
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = Fn20442(m, a7, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	q = a8
	goto j
P:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = Fn20508(m, bb, i, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	q = bc
	goto j
Q:
	base.MemoryCopy(m, R, P, Q)
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = Fn20442(m, bn, T)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	k = bo
	goto m
T:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = Fn20508(m, br, g, T)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	k = bs
	goto m
d:
	if f != 0 {
		goto U
	}
p:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aK
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aK)
	goto f
B:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = bE
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aw + 1
	goto C
b:
	m.G0 = e + 32
	B = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = B
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y + bQ + 2
	if y <= 0 {
		goto V
	}
	aB = y
	s = B
	ac = f + 8
W:
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn20599(m, l0, aC, s)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c = aC
e:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = bS
X:
	switch C - 139 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto h
	case 29:
		goto Z
	case 31:
		goto aa
	case 33:
		goto ab
	case 38:
		goto q
	case 39:
		goto ac
	default:
	}
	if C == 36 {
		goto ad
	}
h:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if b8&1056 != 0 {
		goto ae
	}
	if C == 176 {
		goto af
	}
ag:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	af = ca
r:
	ag = base.I32_extend8_s(af)
s:
	if ag != 69 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+108))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if cd <= ah {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = ah + 1
	cg = *(*int32)(unsafe.Add(a, uint32(j)+104))
	D = cg + ah*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D))) = 89
t:
	aH = 1
	aI = aB - aH
	if aI != 0 {
		aB = aI
		s = s + aH
		ac = ac + 16
		goto W
	}
	ai = y
ai:
	aj = ai + B
	ch = Fn20354(m, j, 99, B, ai, aj)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aJ = aj + 1
	ck = Fn20353(m, j, 129, cj, aJ)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+88))
	cn = Fn20354(m, j, 130, cm, aj, aJ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto d
aj:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	if bN == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 14090
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 14143
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az <= 0 {
		goto b
	}
	A = az
	ab = f + 8
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aA != 0 {
		goto al
	}
	if A < 2 {
		goto b
	}
am:
	A = A - 1
	ab = ab + 16
	goto ak
g:
	goto aj
E:
	bL = Fn20461(m, e, ay)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto g
	}
	if 1 < z {
		goto F
	}
	goto g
al:
	bO = Fn20461(m, e, aA)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto b
	}
	if 1 < A {
		goto am
	}
	goto b
V:
	ai = 0
	goto ai
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = Fn20414(m, cb, 0)
	a = m.M
	ag = base.I32_extend8_s(cc)
	goto s
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	c = b7
	goto e
ab:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b5 != 88 {
		goto h
	}
	goto q
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b2+b3<<4+8)))
	c = b4
	goto e
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	c = bZ
	goto e
u:
	aE = 68
	ae = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if ae < 0 {
		af = aE
		goto r
	}
	bU = int32(*(*int16)(unsafe.Add(a, uint32(ad)+34)))
	if bU <= ae {
		af = aE
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+ae*12)+5)))
	ag = base.I32_extend8_s(bW)
	goto s
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aD == 0 {
		goto h
	}
	ad = aD
	goto u
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ad = bT
	goto u
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = b9
	goto e
af:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aF != 176 {
		C = aF
		goto X
	}
	goto ag
ah:
	aG = 0
	ce = Fn20060(m, j, 89, s, aG, aG)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto t
U:
	Fn20066(m, u, f)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn21032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, aO, c, l, y, ah, aP, aQ, n, z, ai, aR, aS, o, A, aj int32
	var aT, aU, p, B, ak, aV, aW, q, C, al, aX, aY, r, D, am, aZ int32
	var a0, s, E, an, a1, a2, t, F, ao, a3, a4, u, G, ap, a5, a6 int32
	var H, a7, d, a8, a9, aq, ba, bb, I, bc, e, ar, J, as, at, bd int32
	var be, bf, bg, v, au, bh, bi, bj, bk, bl, bm, bn, bo, bp, K, bq int32
	var b, av, br, bs, L, bt, bu, aw, f, bv, bw, bx, by, w, ax, ay int32
	var bz, bA, N, bB, bC, az, g, bD, bE, bF, bG, aA, bH, bI, O, P int32
	var bJ, bK, aB, h, bL, bM, bN, bO, Q, aC, x, bP, bQ, R, bR, bS int32
	var aD, i, bT, bU, bV, bW, aE, aF, bX, bY, S, bZ, b0, aG, j, b1 int32
	var b2, b3, b4, aH, k int32
	var aI, b5, b6, T, aJ, b7, b8, U, aK, b9, ca, V, cb, cc, W, cd int64
	var ce, X, cf, cg, Y, ch, ci, Z, cj, ck, aa int64
	var ab, ac, ad, ae, aL, af, aM, aN float64
	_, _, _, _, _ = by, bG, bO, bW, b4
	ag = 0
	aO = m.G0
	c = aO - 16
	m.G0 = c
	if l1 == ag {
		goto m
	}
	l = ag
G:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[145]))))
	if y == ah {
		goto H
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[146]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[146]))))
	if aP == aQ {
		goto n
	}
	n = 0
I:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[147]))))
	if z == ai {
		goto J
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[146]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[146]))))
	if aR == aS {
		goto o
	}
	o = 0
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))))
	if A == aj {
		goto L
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[146]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[146]))))
	if aT == aU {
		goto p
	}
	p = 0
M:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[149]))))
	if B == ak {
		goto N
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[146]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[146]))))
	if aV == aW {
		goto q
	}
	q = 0
O:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[150]))))
	if C == al {
		goto P
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[146]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[146]))))
	if aX == aY {
		goto r
	}
	r = 0
Q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[151]))))
	if D == am {
		goto R
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[146]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[146]))))
	if aZ == a0 {
		goto s
	}
	s = 0
S:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+s))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[152]))))
	if E == an {
		goto T
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[146]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[146]))))
	if a1 == a2 {
		goto t
	}
	t = 0
U:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[153]))))
	if F == ao {
		goto V
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[146]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[146]))))
	if a3 == a4 {
		goto u
	}
	u = 0
W:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[154]))))
	if G == ap {
		goto X
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[146]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[146]))))
	if a8 != a9 {
		goto m
	}
Y:
	u = u + 1
	goto W
c:
	m.G0 = c + 16
	return k
a:
	k = 0
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
n:
	l = l + 1
	goto G
Z:
	bX = Fn20040(m, l2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX != 1 {
		goto d
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if S&36 != 0 {
		goto aa
	}
	if S&8 != 0 {
		goto ab
	}
	if S&18 == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 0 {
		goto d
	}
	b0 = m.G0
	aG = 16
	j = b0 - aG
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	b4 = Fn20042(m, b1, j+8, b2, b3)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + aG
	aa = ck
v:
	aH = base.I32_wrap_i64(aa)
	if 4294901790 < uint32(aH-65537) {
		goto ac
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
H:
	if y == 0 {
		goto Z
	}
	goto n
o:
	n = n + 1
	goto I
ad:
	bP = Fn20040(m, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 1 {
		goto e
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if R&36 != 0 {
		goto ae
	}
	if R&8 != 0 {
		goto af
	}
	if R&18 == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bR == 0 {
		goto e
	}
	bS = m.G0
	aD = 16
	i = bS - aD
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	bW = Fn20042(m, bT, i+8, bU, bV)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + aD
	Z = ci
w:
	aE = 0
	aF = base.I32_wrap_i64(Z)
	if aE < aF {
		goto ag
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
J:
	if z == 0 {
		goto ad
	}
	goto o
p:
	o = o + 1
	goto K
ah:
	bH = Fn20040(m, l2)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH != 1 {
		goto x
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if O&36 != 0 {
		goto ai
	}
	if O&8 != 0 {
		goto aj
	}
	P = 0
	if O&18 == P {
		x = P
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 0 {
		x = P
		goto f
	}
	bK = m.G0
	aB = 16
	h = bK - aB
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	bO = Fn20042(m, bL, h+8, bM, bN)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + aB
	Y = cg
y:
	Q = base.I32_wrap_i64(Y)
	if uint32(Q) < 65 {
		goto ak
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
L:
	if A == 0 {
		goto ah
	}
	goto p
q:
	p = p + 1
	goto M
al:
	bz = Fn20040(m, l2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz != 1 {
		goto g
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if N&36 != 0 {
		goto am
	}
	if N&8 != 0 {
		goto an
	}
	if N&18 == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bB == 0 {
		goto g
	}
	bC = m.G0
	az = 16
	g = bC - az
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	bG = Fn20042(m, bD, g+8, bE, bF)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + az
	X = ce
z:
	aA = base.I32_wrap_i64(X)
	if 4294967280 < uint32(aA-17) {
		goto ao
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
N:
	if B == 0 {
		goto al
	}
	goto q
r:
	q = q + 1
	goto O
ap:
	br = Fn20040(m, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if br != 1 {
		goto A
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if L&36 != 0 {
		goto aq
	}
	if L&8 != 0 {
		goto ar
	}
	if L&18 == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto h
	}
	bu = m.G0
	aw = 16
	f = bu - aw
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	by = Fn20042(m, bv, f+8, bw, bx)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + aw
	W = cc
B:
	w = base.I32_wrap_i64(W)
	if 0 <= w {
		goto as
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
P:
	if C == 0 {
		goto ap
	}
	goto r
s:
	r = r + 1
	goto Q
at:
	bo = Fn20040(m, l2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 1 {
		goto au
	}
	aK = 0
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if K&36 != 0 {
		goto av
	}
	if K&8 != 0 {
		goto aw
	}
	if K&18 == 0 {
		V = aK
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bq == 0 {
		V = aK
		goto C
	}
	ca = Fn19868(m, l2)
	a = m.M
	V = ca
C:
	b = base.I32_wrap_i64(V)
i:
	if b < 0 {
		goto ax
	}
	if uint32(b) <= 100 {
		goto ay
	}
	av = 0
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = av
	goto a
R:
	if D == 0 {
		goto at
	}
	goto s
t:
	s = s + 1
	goto S
aA:
	J = 0
	if l2 == J {
		v = J
		goto l
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	at = 514
	if as&at != at {
		goto D
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if bd != 1 {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = be
l:
	au = Fn20996(m, v, c+12, c+8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	switch au {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		k = au
		goto c
	}
T:
	if E == 0 {
		goto aA
	}
	goto t
u:
	t = t + 1
	goto U
aD:
	ba = Fn20040(m, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 1 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
V:
	if F == 0 {
		goto aD
	}
	goto u
aG:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = base.B2i32(d != aq)
	k = aq
	goto c
X:
	if G != 0 {
		goto Y
	}
	a5 = Fn20040(m, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 1 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
b:
	return 0
aH:
	aI = 0
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if H&36 != 0 {
		goto aJ
	}
	if H&8 != 0 {
		goto aK
	}
	if H&18 == 0 {
		T = aI
		goto E
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		T = aI
		goto E
	}
	b6 = Fn19868(m, l2)
	a = m.M
	T = b6
E:
	d = base.I32_wrap_i64(T)
j:
	if 0 <= d {
		goto aG
	}
	goto aI
aJ:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d = base.I32_wrap_i64(b5)
	goto j
aK:
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(ab, float64(-9.223372036854775e+18)) != 0 {
		goto aL
	}
	if base.F64_gt(ab, float64(9.223372036854775e+18)) != 0 {
		goto aM
	}
	d = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
	goto j
aL:
	d = 0
	goto j
aM:
	d = -1
	goto j
aN:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = base.B2i32(e != ar)
	k = ar
	goto c
aE:
	aJ = 0
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	if I&36 != 0 {
		goto aO
	}
	if I&8 != 0 {
		goto aP
	}
	if I&18 == 0 {
		U = aJ
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc == 0 {
		U = aJ
		goto F
	}
	b8 = Fn19868(m, l2)
	a = m.M
	U = b8
F:
	e = base.I32_wrap_i64(U)
k:
	if 0 <= e {
		goto aN
	}
	goto aF
aO:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e = base.I32_wrap_i64(b7)
	goto k
aP:
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(ac, float64(-9.223372036854775e+18)) != 0 {
		goto aQ
	}
	if base.F64_gt(ac, float64(9.223372036854775e+18)) != 0 {
		goto aR
	}
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
	goto k
aQ:
	e = 0
	goto k
aR:
	e = -1
	goto k
D:
	if as&1 != 0 {
		v = J
		goto l
	}
	bf = Fn19870(m, l2, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	v = bf
	goto l
aC:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
aB:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn19864(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn19864(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bn
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 10
	goto a
av:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b = base.I32_wrap_i64(b9)
	goto i
aw:
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(ad, float64(-9.223372036854775e+18)) != 0 {
		goto aS
	}
	if base.F64_gt(ad, float64(9.223372036854775e+18)) != 0 {
		goto aT
	}
	b = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
	goto i
aS:
	b = 0
	goto i
aT:
	b = -1
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 10
	goto a
ay:
	av = b
	goto az
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 16
	goto a
as:
	if uint32(w) <= 1 {
		goto h
	}
	ax = 1999
	if uint32(ax) <= uint32(w) {
		goto aU
	}
	ay = w
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ay
	goto a
aq:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = cb
	goto B
ar:
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(ae, float64(-9.223372036854775e+18)) != 0 {
		goto h
	}
	if base.F64_gt(ae, float64(9.223372036854775e+18)) != 0 {
		goto A
	}
	W = base.I64_trunc_sat_f64_s(ae)
	goto B
aU:
	ay = ax
	goto aV
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aA
	goto a
am:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	X = cd
	goto z
an:
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(base.F64_abs(aL), float64(9.223372036854775e+18)) != 0 {
		goto g
	}
	X = base.I64_trunc_sat_f64_s(aL)
	goto z
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = x
	goto a
ak:
	if Q == 1 {
		goto aW
	}
	aC = Q
aX:
	x = aC
	goto f
ai:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	Y = cf
	goto y
aj:
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(af, float64(-9.223372036854775e+18)) != 0 {
		x = 0
		goto f
	}
	if base.F64_gt(af, float64(9.223372036854775e+18)) != 0 {
		goto x
	}
	Y = base.I64_trunc_sat_f64_s(af)
	goto y
aW:
	aC = 4
	goto aX
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aF
	k = aE
	goto c
ae:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	Z = ch
	goto w
af:
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(base.F64_abs(aM), float64(9.223372036854775e+18)) != 0 {
		goto e
	}
	Z = base.I64_trunc_sat_f64_s(aM)
	goto w
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aH
	goto a
aa:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	aa = cj
	goto v
ab:
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(base.F64_abs(aN), float64(9.223372036854775e+18)) != 0 {
		goto d
	}
	aa = base.I64_trunc_sat_f64_s(aN)
	goto v
}
func Fn22691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bp, t, bq, br, h, u, b, j, y, bs, v, bt, z, F, bu, A int32
	var bv, B, G, H, I, J, bw, bx, K, L, by, bz, w, N, O, bA int32
	var bB, k, bC, bD, l, P, Q, bE, bF, n, R, S, T, bG, bH, o int32
	var U, V, c, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, d, i, C, bI, e, p, aE, q, aF, r, aG int32
	var aH, s, aI, aJ, D, E, aK, aL, aM, bJ, x, aN, aO, aP, aQ, f int32
	var g, bK, bL, aR, aS, aT, aU, aV, aW, aX, aY, aZ, bM, bN, a0, a1 int32
	var a2, a3, a4, bO, bP, a5, a6, a7, a8, bQ, bR, a9, ba, bb, bc, bd int32
	var be, bS, bT, bf, bg, bh, bi, bU, bV, bj, bk, bl, bW, bX, bm, bn int32
	var bY, bZ, bo int32
	bp = m.G0
	t = bp - 512
	m.G0 = t
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	u = 0
	for {
		b = u + t
		j = u + br
		y = -64
		bs = *(*int32)(unsafe.Add(a, uint32(j-y)))
		v = 32
		bt = int32(*(*int16)(unsafe.Add(a, uint32(h+v))))
		z = bs * bt
		F = 192
		bu = *(*int32)(unsafe.Add(a, uint32(j+F)))
		A = 96
		bv = int32(*(*int16)(unsafe.Add(a, uint32(h+A))))
		B = bu * bv
		G = z - B
		H = G * 11363
		I = H + B*20995
		J = 128
		bw = *(*int32)(unsafe.Add(a, uint32(j+J)))
		bx = int32(*(*int16)(unsafe.Add(a, uint32(h-y))))
		K = bw * bx
		L = K * 10703
		by = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		bz = *(*int32)(unsafe.Add(a, uint32(j)))
		w = by*bz<<13 | 1024
		N = L + w
		O = I + N
		bA = *(*int32)(unsafe.Add(a, uint32(j+A)))
		bB = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		k = bA * bB
		bC = *(*int32)(unsafe.Add(a, uint32(j+v)))
		bD = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		l = bC * bD
		P = (k + l) * 11086
		Q = 160
		bE = *(*int32)(unsafe.Add(a, uint32(j+Q)))
		bF = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		n = bE * bF
		R = n + l
		S = R * 10217
		T = 224
		bG = *(*int32)(unsafe.Add(a, uint32(j+T)))
		bH = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		o = bG * bH
		U = (o + l) * 8956
		V = P + l*-18730 + S + U
		c = 11
		*(*int32)(unsafe.Add(a, uint32(b+480))) = (O - V) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (O + V) >> (uint(c) % 32)
		W = G * 2260
		X = W + z*7373
		Y = K * 4433
		Z = Y + w
		aa = X + Z
		ab = o + k
		ac = ab * -5461
		ad = (k + n) * 1136
		ae = ac + (P + k*589 + ad)
		*(*int32)(unsafe.Add(a, uint32(b+448))) = (aa - ae) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+v))) = (aa + ae) >> (uint(c) % 32)
		af = (o + n) * -11086
		ag = ad + n*-9222 + S + af
		ah = H + z*-4926
		ai = w - Y
		aj = ah + ai
		*(*int32)(unsafe.Add(a, uint32(b-y))) = (ag + aj) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+416))) = (aj - ag) >> (uint(c) % 32)
		ak = ac + o*8728 + U + af
		al = W + B*-4176
		am = w - L
		an = al + am
		*(*int32)(unsafe.Add(a, uint32(b+A))) = (ak + an) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+384))) = (an - ak) >> (uint(c) % 32)
		ao = (l - o) * 7350
		ap = ab * -10217
		aq = 3363
		ar = (o - n) * aq
		as = ao + (ap + o*25733) + ar
		at = am - al
		*(*int32)(unsafe.Add(a, uint32(b+J))) = (as + at) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+352))) = (at - as) >> (uint(c) % 32)
		au = (n - k) * 11529
		av = R * 5461
		aw = au + n*-6278 + av + ar
		ax = ai - ah
		*(*int32)(unsafe.Add(a, uint32(b+Q))) = (aw + ax) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+320))) = (ax - aw) >> (uint(c) % 32)
		ay = (l - k) * aq
		az = ay + k*16154 + au + ap
		aA = Z - X
		*(*int32)(unsafe.Add(a, uint32(b+F))) = (az + aA) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+288))) = (aA - az) >> (uint(c) % 32)
		aB = ay + l*-15038 + av + ao
		aC = N - I
		*(*int32)(unsafe.Add(a, uint32(b+T))) = (aB + aC) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+256))) = (aC - aB) >> (uint(c) % 32)
		aD = u + 4
		if aD != v {
			h = h + 2
			u = aD
			continue
		}
		break
		break
	}
	d = bq + 128
	i = t
	C = 0
	for {
		bI = *(*int32)(unsafe.Add(a, uint32(l3+C)))
		e = bI + l4
		p = *(*int32)(unsafe.Add(a, uint32(i+12)))
		aE = 4
		q = *(*int32)(unsafe.Add(a, uint32(i+aE)))
		aF = (p + q) * 11086
		r = *(*int32)(unsafe.Add(a, uint32(i+20)))
		aG = r + q
		aH = aG * 10217
		s = *(*int32)(unsafe.Add(a, uint32(i+28)))
		aI = (s + q) * 8956
		aJ = aF + q*-18730 + aH + aI
		D = *(*int32)(unsafe.Add(a, uint32(i+8)))
		E = *(*int32)(unsafe.Add(a, uint32(i+24)))
		aK = D - E
		aL = aK * 11363
		aM = aL + E*20995
		bJ = *(*int32)(unsafe.Add(a, uint32(i)))
		x = bJ<<13 + 131072
		aN = *(*int32)(unsafe.Add(a, uint32(i+16)))
		aO = aN * 10703
		aP = x + aO
		aQ = aM + aP
		f = 18
		g = 1023
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aJ+aQ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bK)
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aQ-aJ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(bL)
		aR = p + s
		aS = aR * -5461
		aT = (p + r) * 1136
		aU = aS + (aF + p*589 + aT)
		aV = aK * 2260
		aW = aV + D*7373
		aX = aN * 4433
		aY = x + aX
		aZ = aW + aY
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aU+aZ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bM)
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aZ-aU)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(bN)
		a0 = (s + r) * -11086
		a1 = aT + r*-9222 + aH + a0
		a2 = aL + D*-4926
		a3 = x - aX
		a4 = a2 + a3
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a1+a4)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bO)
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a4-a1)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(bP)
		a5 = aS + s*8728 + aI + a0
		a6 = aV + E*-4176
		a7 = x - aO
		a8 = a6 + a7
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a5+a8)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bQ)
		bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a8-a5)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bR)
		a9 = (q - s) * 7350
		ba = aR * -10217
		bb = 3363
		bc = (s - r) * bb
		bd = a9 + (ba + s*25733) + bc
		be = a7 - a6
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bd+be)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bS)
		bT = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(be-bd)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bT)
		bf = (r - p) * 11529
		bg = aG * 5461
		bh = bf + r*-6278 + bg + bc
		bi = a3 - a2
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bh+bi)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bU)
		bV = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bi-bh)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bV)
		bj = (q - p) * bb
		bk = bj + p*16154 + bf + ba
		bl = aY - aW
		bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bk+bl)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bW)
		bX = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bl-bk)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bX)
		bm = bj + q*-15038 + bg + a9
		bn = aP - aM
		bY = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bm+bn)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bY)
		bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bn-bm)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bZ)
		bo = C + aE
		if bo != 64 {
			i = i + 32
			C = bo
			continue
		}
		break
		break
	}
	m.G0 = t + 512
	return
}
func Fn24212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, f, n, as, d9, at, au, ea, bw, H, eb, bx, av, ec, by int32
	var I, aw, bz, bA, ed, J, bB, bC, bD, K, ee, bE, L, ef, bF, bG int32
	var o, p, bH, bI, d, bJ, eg, bK, N, O, ax, P, eh, ay, ei, Q int32
	var bL, bM, az, bN, bO, bP, bQ, bR, bS, bT, ej, aA, q, ek, bU, el int32
	var bV, R, bW, bX, r, aB, em, bY, aC, en, bZ, S, b0, b1, aD, b2 int32
	var b3, eo, T, b4, b5, b6, U, ep, b7, V, eq, b8, b9, s, h, er int32
	var aE, aF, aG, es, ca, et, cb, l, cc, eu, ev, ew, cd, ex, ce, cf int32
	var cg, ey, ez, eA, e, eB, aH, eC, eD, aI, ch, eE, ci, eF, cj, eG int32
	var ck, eH, eI, cl, eJ, eK, eL, i, eM, cm, cn, W, aJ, co, eN, aK int32
	var X, cp, cq, aL, cr, Y, eO, cs, ct, cu, cv, eP, aM, aN, cw, eQ int32
	var cx, cy, eR, eS, eT, eU, t, eV, eW, eX, eY, cz, eZ, cA, cB, Z int32
	var aO, cC, e0, aP, aa, cD, cE, aQ, cF, ab, e1, cG, cH, cI, cJ, e2 int32
	var aR, aS, cK, e3, ac, e4, e5, e6, cL, e7, cM, e8, cN, e9, fa, j int32
	var k, fb, fc, fd, aT, fe, cO, ad, ae, cP, ff, aU, af, aV, cQ, cR int32
	var cS, u, fg, cT, fh, aW, aX, cU, cV, aY, cW, aZ, cX, cY, cZ, c0 int32
	var c1, v, a0, fi, c2, ag, ah, c3, fj, a1, ai, a2, c4, c5, c6, w int32
	var fk, c7, fl, a3, a4, c8, c9, a5, da, a6, db, dc, dd, de, df, x int32
	var fm, dg, fn, fo, a7, fp, dh, aj, ak, di, fq, a8, al, a9, dj, dk int32
	var dl, y, fr, dm, fs, ba, bb, dn, do, bc, dp, bd, dq, dr, ds, dt int32
	var du, z, ft, fu, dv, fv, fw, be, A, fx, fy, fz, dw, fA, bf, fB int32
	var dx, am, an, dy, fC, bg, ao, bh, dz, dA, dB, B, fD, dC, fE, bi int32
	var bj, dD, dE, bk, dF, bl, dG, dH, dI, dJ, dK, C, dL, fF, bm, fG int32
	var bn, fH, dM, ap, aq, dN, fI, bo, ar, bp, dO, dP, dQ, D, fJ, dR int32
	var fK, bq, br, dS, dT, bs, dU, bt, dV, dW, dX, dY, dZ, E, c, bu int32
	var fL, fM, fN, fO, bv int32
	var fP, d0, fQ, d1, d2, d3, d4, fR, d5, d6 int64
	var F, d7, G, d8 float64
	_, _, _, _, _, _ = ey, eR, eT, eW, fL, fN
	g = m.G0
	b = g + -64
	m.G0 = b
	f = l0 + 16
	n = -1
	as = -44
u:
	d9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	au = 0
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if bw < au {
		goto v
	}
	H = bw >> 5
w:
	eb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bx&2 != 0 {
		goto x
	}
	av = eb
y:
	ec = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = base.I32_extend16_s(bx)
	if by < 0 {
		goto z
	}
	I = by >> 5
A:
	if au < I {
		goto B
	}
	aw = I
C:
	bz = av + aw<<1
	bA = 0
	ed = m.G0
	J = ed - 16
	m.G0 = J
	*(*uint16)(unsafe.Add(a, uint32(J)+14)) = uint16(at)
	bB = I - aw
	if H < bB {
		goto D
	}
	bC = bB
E:
	bD = 0
	if bD <= H {
		goto F
	}
	K = bD
G:
	if K <= 0 {
		o = bA
		goto j
	}
	if at&63488 == 55296 {
		goto H
	}
	bE = K << 1
	L = bz
I:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if at == ef {
		goto J
	}
	bF = 2
	bG = bE - bF
	if bG != 0 {
		bE = bG
		L = L + bF
		goto I
	}
	o = bA
j:
	m.G0 = J + 16
	if o != 0 {
		goto K
	}
	p = -1
L:
	if p < n {
		goto M
	}
	bH = n
N:
	if n == -1 {
		goto O
	}
	bI = bH
P:
	if p == -1 {
		goto Q
	}
	d = bI
R:
	bJ = as + 4
	if bJ != 0 {
		n = d
		as = bJ
		goto u
	}
	if d == -1 {
		goto S
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if bK < 0 {
		goto T
	}
	N = bK >> 5
U:
	O = N & (N >> 31)
	ax = N - O
	P = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if P&1 != 0 {
		bT = -1
		goto V
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if P&2 != 0 {
		goto W
	}
	ay = eh
X:
	ei = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P < 0 {
		goto Y
	}
	Q = P >> 5
Z:
	if O < Q {
		goto aa
	}
	bL = Q
ab:
	bM = 0
	if bM <= O {
		goto ac
	}
	az = bM
ad:
	bN = Q - az
	if ax < bN {
		goto ae
	}
	bO = bN
af:
	bP = 0
	if bP <= ax {
		goto ag
	}
	bQ = bP
ah:
	bR = Fn26890(m, ay+az<<1, bQ, 23927240, 3)
	a = m.M
	if bR != 0 {
		goto ai
	}
	bS = -1
aj:
	bT = bS
V:
	if bT == d {
		goto ak
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aA < 0 {
		goto al
	}
	q = aA >> 5
am:
	if uint32(d) < uint32(q) {
		goto an
	}
	bV = 65535
ao:
	R = bV & 65535
	bW = d + 1
	if bW < q {
		goto ap
	}
	bX = q
aq:
	if -1 <= d {
		goto ar
	}
	r = 0
as:
	aB = q - r
	em = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bY&2 != 0 {
		goto at
	}
	aC = em
au:
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bZ = base.I32_extend16_s(bY)
	if bZ < 0 {
		goto av
	}
	S = bZ >> 5
aw:
	if r < S {
		goto ax
	}
	b0 = S
ay:
	b1 = 0
	if b1 <= r {
		goto az
	}
	aD = b1
aA:
	b2 = aC + aD<<1
	b3 = 0
	eo = m.G0
	T = eo - 16
	m.G0 = T
	*(*uint16)(unsafe.Add(a, uint32(T)+14)) = uint16(R)
	b4 = S - aD
	if aB < b4 {
		goto aB
	}
	b5 = b4
aC:
	b6 = 0
	if b6 <= aB {
		goto aD
	}
	U = b6
aE:
	if U <= 0 {
		s = b3
		goto k
	}
	if R&63488 == 55296 {
		goto aF
	}
	b7 = U << 1
	V = b2
aG:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if R == eq {
		goto aH
	}
	b8 = 2
	b9 = b7 - b8
	if b9 != 0 {
		b7 = b9
		V = V + b8
		goto aG
	}
	s = b3
k:
	m.G0 = T + 16
	if s != 0 {
		goto aI
	}
	h = -1
aJ:
	if R != 60 {
		l = h
		goto c
	}
	if h == -1 {
		l = h
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aE < 0 {
		goto aK
	}
	aF = aE >> 5
aL:
	if aF-1 <= h {
		cc = h
		goto l
	}
	aG = h + 1
	if uint32(aF) <= uint32(aG) {
		l = h
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aE&2 != 0 {
		goto aM
	}
	ca = es
aN:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1+ca))))
	if et == 60 {
		goto aO
	}
	cb = h
aP:
	l = cb
c:
	if l != -1 {
		cc = l
		goto l
	}
	bv = 0
m:
	m.G0 = b - -64
	return bv
v:
	H = ea
	goto w
x:
	av = l0 + 22
	goto y
z:
	I = ec
	goto A
B:
	aw = au
	goto C
D:
	bC = H
	goto E
F:
	K = bC
	goto G
H:
	ee = Fn26890(m, bz, K, J+14, 1)
	a = m.M
	o = ee
	goto j
J:
	o = L
	goto j
K:
	p = (o - av) >> 1
	goto L
M:
	bH = p
	goto N
O:
	bI = p
	goto P
Q:
	d = n
	goto R
S:
	bv = 0
	goto m
l:
	eu = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eu)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ev&1 != 0 {
		goto aQ
	}
aR:
	cd = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ce < cd {
		goto aS
	}
	cf = ce >> 5
aT:
	cg = cc - d + 1
	ey = Fn26684(m, b, cd, cf, f, d, cg)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = 0
	eB = m.G0
	aH = eB - 16
	m.G0 = aH
	eC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < eC {
		c = e
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aI < 0 {
		goto aU
	}
	ch = aI >> 5
aV:
	if ch == 0 {
		c = e
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aI&2 != 0 {
		goto aW
	}
	ci = eE
aX:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	switch eF - 60 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	c = e
b:
	m.G0 = aH + 16
	bu = 0
	fL = Fn26644(m, f, d, cg, bu, bu, bu)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = Fn26647(m, b)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bv = c
	goto m
T:
	N = eg
	goto U
W:
	ay = l0 + 22
	goto X
Y:
	Q = ei
	goto Z
aa:
	bL = O
	goto ab
ac:
	az = bL
	goto ad
ae:
	bO = ax
	goto af
ag:
	bQ = bO
	goto ah
ai:
	bS = (bR - ay) >> 1
	goto aj
ak:
	l = d + 2
	goto c
al:
	q = ej
	goto am
an:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aA&2 != 0 {
		goto a1
	}
	bU = ek
a2:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+bU))))
	bV = el
	goto ao
a1:
	bU = l0 + 22
	goto a2
ap:
	bX = bW
	goto aq
ar:
	r = bX
	goto as
at:
	aC = l0 + 22
	goto au
av:
	S = en
	goto aw
ax:
	b0 = r
	goto ay
az:
	aD = b0
	goto aA
aB:
	b5 = aB
	goto aC
aD:
	U = b5
	goto aE
aF:
	ep = Fn26890(m, b2, U, T+14, 1)
	a = m.M
	s = ep
	goto k
aH:
	s = V
	goto k
aI:
	h = (s - aC) >> 1
	goto aJ
aK:
	aF = er
	goto aL
aM:
	ca = l0 + 22
	goto aN
aO:
	cb = aG
	goto aP
aQ:
	ew = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ew)
	goto aR
aS:
	cf = ex
	goto aT
a:
	return 0
aU:
	ch = eD
	goto aV
aZ:
	dL = Fn25405(m, 16)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if dL == 0 {
		c = e
		goto b
	}
	bm = Fn24114(m, dL, d, l1, b, l3)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = 23921088
	bn = 0
	fH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dM = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dM < bn {
		goto a3
	}
	ap = dM >> 5
a4:
	aq = 2
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if dN&1 != 0 {
		E = 255
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = base.I32_extend16_s(dN)
	if bo < 0 {
		goto a5
	}
	ar = bo >> 5
a6:
	if bn < ar {
		goto a7
	}
	bp = ar
a8:
	dO = ar - bp
	if ap < dO {
		goto a9
	}
	dP = dO
ba:
	dQ = 0
	if dQ <= ap {
		goto bb
	}
	D = dQ
bc:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dR = 23921148
	fK = base.B2i32(D < aq)
	bq = base.B2i32(aq < D) - fK
	if D < aq {
		goto bd
	}
	br = aq
be:
	if br <= 0 {
		E = bq
		goto d
	}
	if bo&2 != 0 {
		goto bf
	}
	dS = fJ
bg:
	dT = bp<<1 + dS
	if dT == dR {
		E = bq
		goto d
	}
	bs = dT
	dU = br + 1
	bt = dR
bh:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if dV == dW {
		goto bi
	}
	E = int32(uint32(dV-dW)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 23921148
	if base.I32_extend8_s(E) != 0 {
		c = bm
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	c = bm
	goto b
a0:
	fR = *(*int64)(unsafe.Add(a, uint32(l0)))
	d5 = fR + 4
	if uint64(d5) <= 3 {
		goto bj
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if fu != 0 {
		goto bk
	}
	dv = Fn25405(m, 32)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if dv == 0 {
		c = e
		goto b
	}
	fw = m.G0
	be = fw - 16
	m.G0 = be
	A = Fn24114(m, dv, d, l1, b, l3)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 23921164
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	d6 = Fn24110(m, fy, fz)
	a = m.M
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = dw
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = d6
	fA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dw < fA {
		goto n
	}
	if d6 == 0 {
		goto bl
	}
bm:
	bf = 0
	fB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dx = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dx < bf {
		goto bn
	}
	am = dx >> 5
bo:
	an = 3
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if dy&1 != 0 {
		C = 255
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = base.I32_extend16_s(dy)
	if bg < 0 {
		goto bp
	}
	ao = bg >> 5
bq:
	if bf < ao {
		goto br
	}
	bh = ao
bs:
	dz = ao - bh
	if am < dz {
		goto bt
	}
	dA = dz
bu:
	dB = 0
	if dB <= am {
		goto bv
	}
	B = dB
bw:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dC = 23921224
	fE = base.B2i32(B < an)
	bi = base.B2i32(an < B) - fE
	if B < an {
		goto bx
	}
	bj = an
by:
	if bj <= 0 {
		C = bi
		goto e
	}
	if bg&2 != 0 {
		goto bz
	}
	dD = fD
bA:
	dE = bh<<1 + dD
	if dE == dC {
		C = bi
		goto e
	}
	bk = dE
	dF = bj + 1
	bl = dC
bB:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if dG == dH {
		goto bC
	}
	C = int32(uint32(dG-dH)>>15) | 1
e:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 23921224
	if base.I32_extend8_s(C) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = l2
n:
	m.G0 = be + 16
	c = A
	goto b
aY:
	fP = *(*int64)(unsafe.Add(a, uint32(l0)))
	d0 = fP + 4
	if uint64(d0) <= 3 {
		goto bD
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if eI != 0 {
		goto bE
	}
	cK = Fn25405(m, 32)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if cK == 0 {
		c = e
		goto b
	}
	ac = Fn24114(m, cK, d, l1, b, l3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 23921408
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	d4 = Fn24110(m, e5, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = d4
	if d4 == 0 {
		goto bF
	}
bG:
	c = ac
	goto b
aW:
	ci = g + -58
	goto aX
bD:
	if base.I32_wrap_i64(d0) == 3 {
		goto bH
	}
	cj = Fn25405(m, 16)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if cj == 0 {
		c = e
		goto b
	}
	ck = Fn24114(m, cj, d, l1, b, l3)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = 23921568
	c = ck
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	c = e
	goto b
bE:
	cl = Fn25405(m, 40)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if cl == 0 {
		c = e
		goto b
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = base.F64_convert_i64_s(fQ)
	eK = *(*int32)(unsafe.Add(a, uint32(eA)+124))
	eL = m.G0
	i = eL - 80
	m.G0 = i
	eM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cm < 0 {
		goto bI
	}
	cn = cm >> 5
bJ:
	W = 2
	aJ = cn - W
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if co&1 != 0 {
		goto bK
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = base.I32_extend16_s(co)
	if aK < 0 {
		goto bL
	}
	X = aK >> 5
bM:
	if aJ < X {
		goto bN
	}
	cp = X
bO:
	cq = 0
	if cq <= aJ {
		goto bP
	}
	aL = cq
bQ:
	cr = X - aL
	if W < cr {
		goto bR
	}
	Y = cr
bS:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cs = 23921306
	if W != Y {
		goto bT
	}
	ct = 1
	if Y == 0 {
		aM = ct
		goto o
	}
	if aK&2 != 0 {
		goto bU
	}
	cu = eO
bV:
	cv = aL<<1 + cu
	if cv == cs {
		aM = ct
		goto o
	}
	eP = Fn26903(m, cv, cs, Y)
	a = m.M
	aM = base.B2i32(eP == 0)
o:
	aN = aM
p:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 23921306
	if aN != 0 {
		goto bW
	}
	eT = Fn26640(m, i+16, b)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
bX:
	t = Fn24114(m, cl, d, eK, i+16, l3)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = Fn26647(m, i+16)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(t))) = 23921856
	eY = Fn25718(m, F)
	a = m.M
	if eY != 0 {
		goto bY
	}
	d7 = float64(-1.8014398509481984e+16)
	if base.F64_lt(F, d7) != 0 {
		G = d7
		goto q
	}
	if base.F64_gt(F, float64(1.8014398509481984e+16)) == 0 {
		G = F
		goto q
	}
	G = float64(1.8014398509481984e+16)
q:
	cz = base.F64_lt(G, float64(0))
	if cz != 0 {
		goto bZ
	}
	d8 = G
b0:
	d1 = base.I64_trunc_sat_f64_s(base.F64_floor(d8))
	if cz != 0 {
		goto b1
	}
	d2 = d1
b2:
	d3 = d2
b3:
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = d3
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cA < 0 {
		goto b4
	}
	cB = cA >> 5
b5:
	Z = 2
	aO = cB - Z
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if cC&1 != 0 {
		goto b6
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = base.I32_extend16_s(cC)
	if aP < 0 {
		goto b7
	}
	aa = aP >> 5
b8:
	if aO < aa {
		goto b9
	}
	cD = aa
ca:
	cE = 0
	if cE <= aO {
		goto cb
	}
	aQ = cE
cc:
	cF = aa - aQ
	if Z < cF {
		goto cd
	}
	ab = cF
ce:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cG = 23921306
	if Z != ab {
		goto cf
	}
	cH = 1
	if ab == 0 {
		aR = cH
		goto r
	}
	if aP&2 != 0 {
		goto cg
	}
	cI = e1
ch:
	cJ = aQ<<1 + cI
	if cJ == cG {
		aR = cH
		goto r
	}
	e2 = Fn26903(m, cJ, cG, ab)
	a = m.M
	aR = base.B2i32(e2 == 0)
r:
	aS = aR
s:
	*(*uint8)(unsafe.Add(a, uint32(t)+32)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 23921306
	m.G0 = i + 80
	c = t
	goto b
bI:
	cn = eM
	goto bJ
bK:
	aN = 0
	goto p
bL:
	X = eN
	goto bM
bN:
	cp = aJ
	goto bO
bP:
	aL = cp
	goto bQ
bR:
	Y = W
	goto bS
bT:
	aN = 0
	goto p
bU:
	cu = g + -58
	goto bV
bW:
	cw = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cx = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cx < cw {
		goto ci
	}
	cy = cx >> 5
cj:
	eR = Fn26645(m, i+16, b, cw, cy-1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto bX
ci:
	cy = eQ
	goto cj
bY:
	d3 = 0
	goto b3
bZ:
	d8 = base.F64_neg(G)
	goto b0
b1:
	d2 = 0 - d1
	goto b2
b4:
	cB = eZ
	goto b5
b6:
	aS = 0
	goto s
b7:
	aa = e0
	goto b8
b9:
	cD = aO
	goto ca
cb:
	aQ = cD
	goto cc
cd:
	ab = Z
	goto ce
cf:
	aS = 0
	goto s
cg:
	cI = g + -58
	goto ch
bF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto bG
bj:
	if base.I32_wrap_i64(d5) == 3 {
		goto ck
	}
	cN = Fn25405(m, 20)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if cN == 0 {
		c = e
		goto b
	}
	fa = m.G0
	j = fa - 32
	m.G0 = j
	k = Fn24114(m, cN, d, l1, b, l3)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = 256
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23921240
	fd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fd {
		goto f
	}
	aT = 0
	fe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cO < aT {
		goto cl
	}
	ad = cO >> 5
cm:
	ae = 2
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if cP&1 != 0 {
		v = 255
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = base.I32_extend16_s(cP)
	if aU < 0 {
		goto cn
	}
	af = aU >> 5
co:
	if aT < af {
		goto cp
	}
	aV = af
cq:
	cQ = af - aV
	if ad < cQ {
		goto cr
	}
	cR = cQ
cs:
	cS = 0
	if cS <= ad {
		goto ct
	}
	u = cS
cu:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = 23921300
	fh = base.B2i32(u < ae)
	aW = base.B2i32(ae < u) - fh
	if u < ae {
		goto cv
	}
	aX = ae
cw:
	if aX <= 0 {
		v = aW
		goto g
	}
	if aU&2 != 0 {
		goto cx
	}
	cU = fg
cy:
	cV = aV<<1 + cU
	if cV == cT {
		v = aW
		goto g
	}
	aY = cV
	cW = aX + 1
	aZ = cT
cz:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if cX == cY {
		goto cA
	}
	v = int32(uint32(cX-cY)>>15) | 1
g:
	if base.I32_extend8_s(v) == 0 {
		goto cB
	}
	a0 = 0
	fi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if c2 < a0 {
		goto cC
	}
	ag = c2 >> 5
cD:
	ah = 3
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if c3&1 != 0 {
		x = 255
		goto h
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = base.I32_extend16_s(c3)
	if a1 < 0 {
		goto cE
	}
	ai = a1 >> 5
cF:
	if a0 < ai {
		goto cG
	}
	a2 = ai
cH:
	c4 = ai - a2
	if ag < c4 {
		goto cI
	}
	c5 = c4
cJ:
	c6 = 0
	if c6 <= ag {
		goto cK
	}
	w = c6
cL:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = 23921224
	fl = base.B2i32(w < ah)
	a3 = base.B2i32(ah < w) - fl
	if w < ah {
		goto cM
	}
	a4 = ah
cN:
	if a4 <= 0 {
		x = a3
		goto h
	}
	if a1&2 != 0 {
		goto cO
	}
	c8 = fk
cP:
	c9 = a2<<1 + c8
	if c9 == c7 {
		x = a3
		goto h
	}
	a5 = c9
	da = a4 + 1
	a6 = c7
cQ:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if db == dc {
		goto cR
	}
	x = int32(uint32(db-dc)>>15) | 1
h:
	if base.I32_extend8_s(x) != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 23921224
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 23921300
t:
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(fo)
	a7 = 0
	fp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dh < a7 {
		goto cT
	}
	aj = dh >> 5
cU:
	ak = 3
	di = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if di&1 != 0 {
		z = 255
		goto i
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = base.I32_extend16_s(di)
	if a8 < 0 {
		goto cV
	}
	al = a8 >> 5
cW:
	if a7 < al {
		goto cX
	}
	a9 = al
cY:
	dj = al - a9
	if aj < dj {
		goto cZ
	}
	dk = dj
c0:
	dl = 0
	if dl <= aj {
		goto c1
	}
	y = dl
c2:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dm = 23921224
	fs = base.B2i32(y < ak)
	ba = base.B2i32(ak < y) - fs
	if y < ak {
		goto c3
	}
	bb = ak
c4:
	if bb <= 0 {
		z = ba
		goto i
	}
	if a8&2 != 0 {
		goto c5
	}
	dn = fr
c6:
	do = a9<<1 + dn
	if do == dm {
		z = ba
		goto i
	}
	bc = do
	dp = bb + 1
	bd = dm
c7:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if dq == dr {
		goto c8
	}
	z = int32(uint32(dq-dr)>>15) | 1
i:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 23921224
	if base.I32_extend8_s(z) != 0 {
		goto f
	}
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(ft)
f:
	m.G0 = j + 32
	c = k
	goto b
ck:
	cL = Fn25405(m, 16)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if cL == 0 {
		c = e
		goto b
	}
	cM = Fn24114(m, cL, d, l1, b, l3)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = 23921736
	c = cM
	goto b
c9:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto f
cl:
	ad = fe
	goto cm
cn:
	af = ff
	goto co
cp:
	aV = aT
	goto cq
cr:
	cR = ad
	goto cs
ct:
	u = cR
	goto cu
cv:
	aX = u
	goto cw
cx:
	cU = g + -58
	goto cy
cA:
	cZ = 2
	c0 = 1
	c1 = cW - c0
	if c0 < c1 {
		aY = aY + cZ
		cW = c1
		aZ = aZ + cZ
		goto cz
	}
	v = aW
	goto g
cB:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 23921300
	goto t
cC:
	ag = fi
	goto cD
cE:
	ai = fj
	goto cF
cG:
	a2 = a0
	goto cH
cI:
	c5 = ag
	goto cJ
cK:
	w = c5
	goto cL
cM:
	a4 = w
	goto cN
cO:
	c8 = g + -58
	goto cP
cR:
	dd = 2
	de = 1
	df = da - de
	if de < df {
		a5 = a5 + dd
		da = df
		a6 = a6 + dd
		goto cQ
	}
	x = a3
	goto h
cS:
	fm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 23921224
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 23921300
	if l1 == fm {
		goto t
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dg == 0 {
		goto c9
	}
	fn = 1
	*(*uint8)(unsafe.Add(a, uint32(dg)+120)) = uint8(fn)
	goto f
cT:
	aj = fp
	goto cU
cV:
	al = fq
	goto cW
cX:
	a9 = a7
	goto cY
cZ:
	dk = aj
	goto c0
c1:
	y = dk
	goto c2
c3:
	bb = y
	goto c4
c5:
	dn = g + -58
	goto c6
c8:
	ds = 2
	dt = 1
	du = dp - dt
	if dt < du {
		bc = bc + ds
		dp = du
		bd = bd + ds
		goto c7
	}
	z = ba
	goto i
bk:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	c = e
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto bm
bn:
	am = fB
	goto bo
bp:
	ao = fC
	goto bq
br:
	bh = bf
	goto bs
bt:
	dA = am
	goto bu
bv:
	B = dA
	goto bw
bx:
	bj = B
	goto by
bz:
	dD = g + -58
	goto bA
bC:
	dI = 2
	dJ = 1
	dK = dF - dJ
	if dJ < dK {
		bk = bk + dI
		dF = dK
		bl = bl + dI
		goto bB
	}
	C = bi
	goto e
a3:
	ap = fH
	goto a4
a5:
	ar = fI
	goto a6
a7:
	bp = bn
	goto a8
a9:
	dP = ap
	goto ba
bb:
	D = dP
	goto bc
bd:
	br = D
	goto be
bf:
	dS = g + -58
	goto bg
bi:
	dX = 2
	dY = 1
	dZ = dU - dY
	if dY < dZ {
		bs = bs + dX
		dU = dZ
		bt = bt + dX
		goto bh
	}
	E = bq
	goto d
}
func Fn26017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, bi, b, bj, d, ar, bk, z, as, W, at, au, X, bl, A, bm int32
	var bn, bo, bp, B, e, bq, av, aw, ax, Y, br, c, ay, q, C, Z int32
	var bs, bt, bu, az, aA, bv, bw, D, aB, aC, aD, E, k, f, aa, ab int32
	var bx, by, bz, aE, aF, p, ac, aG, aH, bA, i, aI, aJ, ad, F, bB int32
	var r, aK, bC, bD, bE, aL, s, G, H, aM, aN, bF, bG, aO, l, aP int32
	var aQ, ae, I, bH, af, aR, J, bI, bJ, bK, aS, K, L, aT, aU, aV int32
	var ag, ah, ai, N, aW, t, O, aj, bL, bM, bN, aX, aY, bO, bP, P int32
	var aZ, a0, a1, a2, Q, g, n, ak, bQ, bR, al, a3, a4, bS, bT, a5 int32
	var R, am, an, a6, S, T, bU, bV, bW, bX, bY, a7, U, ao, bZ, u int32
	var a8, v, w, a9, b0, b1, b2, ba, bb, ap, aq, V, x, bc, bd, j int32
	var y, be, bf, bg, bh, o int32
	h = 0
	bi = m.G0
	b = bi - 16
	m.G0 = b
	if l4 == h {
		o = h
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bj {
		o = h
		goto b
	}
	if l0 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ar|l2 < 0 {
		goto f
	}
	if l1 != 0 {
		goto j
	}
	if l2 <= 0 {
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	o = h
b:
	m.G0 = b + 16
	return o
j:
	if l1 == 0 {
		goto g
	}
	if base.B2i32(uint32(d) < uint32(l1+l2<<1))&base.B2i32(uint32(l1) <= uint32(d)) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	o = h
	goto b
g:
	if ar == 0 {
		goto s
	}
	X = -1
	if l4 == 0 {
		B = X
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bl {
		B = X
		goto d
	}
	if l0 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == l0 {
		goto l
	}
	if A == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if bm == A {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 27
	e = -1
t:
	bq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bq {
		o = h
		goto b
	}
	av = l3 & 65523
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aw&1 != 0 {
		goto u
	}
	ax = l3
v:
	if aw&2 != 0 {
		goto w
	}
	Y = ax
x:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(br-3) < 4 {
		goto y
	}
	c = Y & 65531
z:
	ay = c & 4
	if c&16 == 0 {
		goto A
	}
	if ay == 0 {
		goto B
	}
	if e <= 0 {
		j = l2
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = l1
	n = l2
	ak = e + 1
C:
	bQ = Fn26015(m, l0, ak-2, b+12, b+8)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = d + al<<1
	if bQ == 0 {
		goto D
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Q+al))))
	if int32(1)<<(uint(bX)%32)&8194 == 0 {
		goto E
	}
	U = g
	ao = n
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = Fn26018(m, a3, bZ, U, ao, c, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	a8 = U + u<<1
	if U != 0 {
		goto G
	}
	v = 0
H:
	w = ao - u
	if u <= 0 {
		V = v
		x = w
		goto h
	}
	a9 = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+b0+u-a9))))
	if a9<<(uint(b1)%32)&8194 != 0 {
		V = v
		x = w
		goto h
	}
	if w <= 0 {
		ap = v
		aq = w
		goto m
	}
	b2 = 8207
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(b2)
	ba = v
	bb = w
I:
	ap = ba + 2
	aq = bb
m:
	V = ap
	x = aq - 1
h:
	bc = 1
	bd = ak - bc
	if uint32(bc) < uint32(bd) {
		g = V
		n = x
		ak = bd
		goto C
	}
	j = x
a:
	y = l2 - j
	if l4 == 0 {
		goto e
	}
	if y < 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < be {
		goto e
	}
	if y < l2 {
		goto J
	}
	if l2 == y {
		goto K
	}
	bg = 15
L:
	bh = bg
M:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bh
e:
	o = y
	goto b
q:
	if uint32(l1) < uint32(d) {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d+bk<<1) <= uint32(l1) {
		goto g
	}
	goto r
s:
	z = 0
	if l4 == z {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < as {
		goto i
	}
	if z < l2 {
		goto N
	}
	if l2 == z {
		goto O
	}
	at = 15
P:
	au = at
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = au
i:
	o = z
	goto b
N:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+W))) = uint16(W)
	if as == -124 {
		au = W
		goto Q
	}
	goto i
O:
	at = -124
	goto P
d:
	e = B
	goto t
l:
	Fn26014(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bo {
		B = X
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	B = bp
	goto d
c:
	return 0
u:
	ax = av | 4
	goto v
w:
	Y = av | 8
	goto x
y:
	c = Y
	goto z
A:
	if ay == 0 {
		goto R
	}
	if e <= 0 {
		j = l2
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = l2
	f = l1
	aa = 8
	ab = h
S:
	bx = Fn26015(m, l0, ab, b+12, b+8)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aE = *(*int32)(unsafe.Add(a, uint32(bz+aa)))
	aF = 0
	if aF < aE {
		goto T
	}
	p = aF
U:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = d + ac<<1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bx == 0 {
		goto V
	}
	if aH&255 != 0 {
		goto W
	}
	l = p
X:
	if l&5 != 0 {
		goto Y
	}
	ae = k
	I = f
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = Fn26016(m, aG, bH, I, ae, c, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	aR = I + af<<1
	if I != 0 {
		goto aa
	}
	J = 0
ab:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bI != 0 {
		goto ac
	}
	K = l
ad:
	L = ae - af
	if K&10 == 0 {
		ai = J
		N = L
		goto n
	}
	if L <= 0 {
		ag = L
		ah = J
		goto o
	}
	if K&2 != 0 {
		goto ae
	}
	aT = K << 28 >> 31 & 8207
af:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(aT)
	aU = L
	aV = J
ag:
	ag = aU
	ah = aV + 2
o:
	ai = ah
	N = ag - 1
n:
	aW = ab + 1
	if e != aW {
		k = N
		f = ai
		aa = aa + 12
		ab = aW
		goto S
	}
	j = N
	goto a
R:
	if e <= 0 {
		j = l2
		goto a
	}
	q = l1
	C = l2
	Z = h
ah:
	bs = Fn26015(m, l0, Z, b+12, b+8)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = d + bu<<1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bs == 0 {
		goto ai
	}
	bw = Fn26016(m, az, aA, q, C, c, l4)
	a = m.M
	D = bw
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	if q != 0 {
		goto ak
	}
	aB = 0
al:
	aC = C - D
	aD = Z + 1
	if e != aD {
		q = aB
		C = aC
		Z = aD
		goto ah
	}
	j = aC
	goto a
ai:
	bv = Fn26018(m, az, aA, q, C, c&65513, l4)
	a = m.M
	D = bv
	goto aj
ak:
	aB = q + D<<1
	goto al
T:
	p = aE
	goto U
V:
	if aH&255 != 0 {
		goto am
	}
	i = p
an:
	if i&5 != 0 {
		goto ao
	}
	ad = k
	F = f
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = Fn26018(m, aG, bB, F, ad, c&65517, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	aK = F + r<<1
	if r <= 0 {
		s = i
		goto p
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bC == 0 {
		s = i
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(E+bD+r-1))))
	if bE != 0 {
		goto aq
	}
	aL = i
ar:
	s = aL
p:
	if F != 0 {
		goto as
	}
	G = 0
at:
	H = ad - r
	if s&10 == 0 {
		ai = G
		N = H
		goto n
	}
	if H <= 0 {
		ag = H
		ah = G
		goto o
	}
	if s&2 != 0 {
		goto au
	}
	aM = s << 28 >> 31 & 8207
av:
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aM)
	aU = H
	aV = G
	goto ag
am:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(E+ac))))
	i = p | base.B2i32(bA != 0)
	goto an
ao:
	if 0 < k {
		goto aw
	}
	aJ = f
ax:
	ad = k - 1
	F = aJ
	goto ap
aw:
	if i&1 != 0 {
		goto ay
	}
	aI = i << 29 >> 31 & 8207
az:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aI)
	aJ = f + 2
	goto ax
ay:
	aI = 8206
	goto az
aq:
	aL = i | 2
	goto ar
as:
	G = aK
	goto at
au:
	aM = 8206
	goto av
W:
	aN = 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+(E+ac)-aN))))
	if aN<<(uint(bG)%32)&8194 != 0 {
		goto aA
	}
	aO = p | 4
aB:
	l = aO
	goto X
aA:
	aO = p
	goto aB
Y:
	if 0 < k {
		goto aC
	}
	aQ = f
aD:
	ae = k - 1
	I = aQ
	goto Z
aC:
	if l&1 != 0 {
		goto aE
	}
	aP = l << 29 >> 31 & 8207
aF:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aP)
	aQ = f + 2
	goto aD
aE:
	aP = 8206
	goto aF
aa:
	J = aR
	goto ab
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(E+bJ))))
	if int32(1)<<(uint(bK)%32)&8194 != 0 {
		goto aG
	}
	aS = l | 8
aH:
	K = aS
	goto ad
aG:
	aS = l
	goto aH
ae:
	aT = 8206
	goto af
B:
	if e <= 0 {
		j = l2
		goto a
	}
	t = l1
	O = l2
	aj = e + 1
aI:
	bL = Fn26015(m, l0, aj-2, b+12, b+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = d + bN<<1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bL == 0 {
		goto aJ
	}
	bP = Fn26018(m, aX, aY, t, O, c, l4)
	a = m.M
	P = bP
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	if t != 0 {
		goto aL
	}
	aZ = 0
aM:
	a0 = O - P
	a1 = 1
	a2 = aj - a1
	if uint32(a1) < uint32(a2) {
		t = aZ
		O = a0
		aj = a2
		goto aI
	}
	j = a0
	goto a
aJ:
	bO = Fn26016(m, aX, aY, t, O, c&65529, l4)
	a = m.M
	P = bO
	goto aK
aL:
	aZ = t + P<<1
	goto aM
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Q+al+a4-1))))
	if bS != 0 {
		goto aN
	}
	R = g
	am = n
aO:
	an = Fn26016(m, a3, a4, R, am, c&65533, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	a6 = R + an<<1
	if R != 0 {
		goto aP
	}
	S = 0
aQ:
	T = am - an
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bU))))
	if bV == 0 {
		V = S
		x = T
		goto h
	}
	if T <= 0 {
		ap = S
		aq = T
		goto m
	}
	bW = 8206
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(bW)
	ba = S
	bb = T
	goto I
aN:
	if 0 < n {
		goto aR
	}
	a5 = g
aS:
	R = a5
	am = n - 1
	goto aO
aR:
	bT = 8206
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bT)
	a5 = g + 2
	goto aS
aP:
	S = a6
	goto aQ
E:
	if 0 < n {
		goto aT
	}
	a7 = g
aU:
	U = a7
	ao = n - 1
	goto F
aT:
	bY = 8207
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bY)
	a7 = g + 2
	goto aU
G:
	v = a8
	goto H
J:
	bf = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+y<<1))) = uint16(bf)
	if be == -124 {
		bh = bf
		goto M
	}
	goto e
K:
	bg = -124
	goto L
}
