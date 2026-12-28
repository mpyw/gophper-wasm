//go:build !arm64 && !amd64

package p54

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p53"
	"unsafe"
)

func Fn4289(m *base.Module, l0 int32, l1 int32) {
	var a int32
	Fn4293(m)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn4501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, b, E, bo, F, bp, bq, br, bs, bt, bu, bv, G, bw, H, d int32
	var bx, by, bz, bA, I, bB, J, bC, bD, bE, bF, K, L, bG, N, bH int32
	var bI, bJ, bK, bL, bM, bN, O, bO, P, e, bP, bQ, bR, bS, Q, bT int32
	var R, bU, bV, bW, bX, S, T, bY, U, V, bZ, b0, b1, b2, b3, b4 int32
	var b5, W, b6, X, f, b7, b8, b9, ca, Y, cb, Z, cc, cd, ce, cf int32
	var aa, ab, cg, ac, ch, ci, cj, ck, cl, cm, cn, ad, co, ae, g, cp int32
	var cq, cr, cs, af, ct, ag, cu, cv, cw, cx, ah, ai, cy, aj, ak, cz int32
	var cA, cB, cC, cD, cE, cF, al, cG, am, h, cH, cI, cJ, cK, an, cL int32
	var ao, cM, cN, cO, cP, ap, aq, cQ, ar, cR, cS, cT, cU, cV, cW, cX int32
	var as, cY, at, i, cZ, c0, c1, c2, au, c3, av, c4, c5, c6, c7, aw int32
	var ax, c8, ay, c9, da, db, dc, dd, de, df, az, dg, aA, j, dh, di int32
	var dj, dk, aB, dl, aC, dm, dn, do, dp, aD, dq, dr, ds, dt, c, du int32
	var dv, k, dw, dx, dy, dz, dA, aE, aF, dB, l, dC, dD, dE, dF, dG int32
	var aG, dH, n, dI, dJ, dK, dL, dM, aH, aI, dN, o, dO, dP, dQ, dR int32
	var dS, aJ, dT, p, dU, dV, dW, dX, dY, aK, dZ, q, d0, d1, d2, d3 int32
	var d4, aL, d5, r, d6, d7, d8, d9, ea, aM, eb, s, ec, ed, ee, ef int32
	var eg, aN, eh, t, ei, ej, ek, el, em, aO, en, u, eo, ep, eq, er int32
	var es, aP, et, v, eu, ev, ew, ex, ey, aQ, aR, ez, w, eA, eB, eC int32
	var eD, eE, aS, eF, x, eG, eH, eI, eJ, eK, aT, eL, y, eM, eN, eO int32
	var eP, eQ, aU, aV, eR, z, eS, eT, eU, eV, eW, aW, eX, A, eY, eZ int32
	var e0, e1, e2, aX, e3, B, e4, e5, e6, e7, e8, aY, aZ, a0, e9, C int32
	var fa, fb, fc, fd, fe, a1, ff, D, fg, fh, fi, fj, fk, a2, fl, fm int32
	var fn, fo, fp, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dx, dD, dJ, dP, dV, d1, d7, ed, ej, ep, ev, eB, eH, eN, eT, eZ
	_, _, _ = e5, fb, fh
	bn = m.G0
	b = bn - 944
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(bo)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 2048
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, 9126535, 20, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn9643(m, E, bq, b+608, 2049, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+336))
	G = 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	H = 0
	d = Fn9722(m, bs+20, bv, G, base.B2i32(bw != G), H, H)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bA&64 != 0 {
		goto u
	}
	I = 262
v:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = I
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	J = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, 8942474, 37, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bF&64 != 0 {
		goto w
	}
	K = 262
x:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = K
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(bG)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 1000
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, 9045116, 22, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn9643(m, L, bI, b+608, 2049, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+336))
	O = 2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	P = 0
	e = Fn9722(m, bK+20, bN, O, base.B2i32(bO != O), P, P)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+340))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bS&64 != 0 {
		goto y
	}
	Q = 262
z:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	bT = *(*int32)(unsafe.Add(a, _consts[2]))
	R = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, 8942062, 39, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if bX&64 != 0 {
		goto A
	}
	S = 262
B:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = S
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(bY)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = V
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, 9009054, 20, V)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn9643(m, T, b0, b+608, 2049, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+336))
	W = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	X = 0
	f = Fn9722(m, b2+20, b5, W, base.B2i32(b6 != W), X, X)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+340))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ca&64 != 0 {
		goto C
	}
	Y = 262
D:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = Y
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, 8941643, 37, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if cf&64 != 0 {
		goto E
	}
	aa = 262
F:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(cg)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 2
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	ci = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, 9104060, 21, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn9643(m, ab, ci, b+608, 2049, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+336))
	ad = 2
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ae = 0
	g = Fn9722(m, ck+20, cn, ad, base.B2i32(co != ad), ae, ae)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cs&64 != 0 {
		goto G
	}
	af = 262
H:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = af
	ct = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, 8942276, 38, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if cx&64 != 0 {
		goto I
	}
	ah = 262
J:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(cy)+376))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ak
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, 9104944, 18, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn9643(m, ai, cA, b+608, 2049, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+336))
	al = 2
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	am = 0
	h = Fn9722(m, cC+20, cF, al, base.B2i32(cG != al), am, am)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+340))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if cK&64 != 0 {
		goto K
	}
	an = 262
L:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = an
	cL = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, 8942315, 35, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if cP&64 != 0 {
		goto M
	}
	ap = 262
N:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(cQ)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 1001
	cR = *(*int32)(unsafe.Add(a, _consts[2]))
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, 9023395, 30, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn9643(m, aq, cS, b+608, 2049, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+336))
	as = 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	at = 0
	i = Fn9722(m, cU+20, cX, as, base.B2i32(cY != as), at, at)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+340))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if c2&64 != 0 {
		goto O
	}
	au = 262
P:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = au
	c3 = *(*int32)(unsafe.Add(a, _consts[2]))
	av = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, 8941851, 47, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if c7&64 != 0 {
		goto Q
	}
	aw = 262
R:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, uint32(c8)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 1002
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	da = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, 9050237, 33, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn9643(m, ax, da, b+608, 2049, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*int32)(unsafe.Add(a, uint32(de)+336))
	az = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	aA = 0
	j = Fn9722(m, dc+20, df, az, base.B2i32(dg != az), aA, aA)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+340))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dk&64 != 0 {
		goto S
	}
	aB = 262
T:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aB
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, 8942147, 50, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if dp&64 != 0 {
		goto U
	}
	aD = 262
V:
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = aD
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b+608, int32(0), int32(332))
	dr = *(*int32)(unsafe.Add(a, _consts[2]))
	ds = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, 8787207, 10, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = 22761760
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ds
	c = Fn9617(m, b+608, dq, 536879104)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 2048
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	k = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, 9126564, 13, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	a4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	dx = Fn9642(m, c, k, b+592, 1, 0, b+144)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if dz&64 != 0 {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = dA - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto b
	}
	Fn27978(m, k)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 4
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aF
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	l = m.T0[dB].(func(*base.Module, int32, int32, int32) int32)(m, 9009109, 13, aF)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	a5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	dD = Fn9642(m, c, l, b+568, 1, 0, b+136)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if dF&64 != 0 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = dG - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto c
	}
	Fn27978(m, l)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 2
	dH = *(*int32)(unsafe.Add(a, _consts[2]))
	n = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, 9104090, 14, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	a6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	dJ = Fn9642(m, c, n, b+544, 1, 0, b+128)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dL&64 != 0 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = dM - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto d
	}
	Fn27978(m, n)
	a = m.M
d:
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = aI
	dN = *(*int32)(unsafe.Add(a, _consts[2]))
	o = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, 9104996, 11, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	dP = Fn9642(m, c, o, b+520, 1, 0, b+120)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dR&64 != 0 {
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = dS - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto e
	}
	Fn27978(m, o)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 1000
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	p = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, 9045123, 15, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	dV = Fn9642(m, c, p, b+496, 1, 0, b+112)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dX&64 != 0 {
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = dY - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto f
	}
	Fn27978(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 1001
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	q = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, 9023402, 23, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	a9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	d1 = Fn9642(m, c, q, b+472, 1, 0, b+104)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if d3&64 != 0 {
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = d4 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto g
	}
	Fn27978(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 1002
	d5 = *(*int32)(unsafe.Add(a, _consts[2]))
	r = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, 9050244, 26, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ba = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	d7 = Fn9642(m, c, r, b+448, 1, 0, b+96)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if d9&64 != 0 {
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = ea - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto h
	}
	Fn27978(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1003
	eb = *(*int32)(unsafe.Add(a, _consts[2]))
	s = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, 9023375, 19, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	ed = Fn9642(m, c, s, b+424, 1, 0, b+88)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ef&64 != 0 {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = eg - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto i
	}
	Fn27978(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 1004
	eh = *(*int32)(unsafe.Add(a, _consts[2]))
	t = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, 9023426, 22, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	ej = Fn9642(m, c, t, b+400, 1, 0, b+80)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if el&64 != 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(t)))
	aO = em - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto j
	}
	Fn27978(m, t)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 1005
	en = *(*int32)(unsafe.Add(a, _consts[2]))
	u = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, 9115400, 21, 1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	ep = Fn9642(m, c, u, b+376, 1, 0, b+72)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if er&64 != 0 {
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = es - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto k
	}
	Fn27978(m, u)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	v = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, 9122888, 25, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	be = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	ev = Fn9642(m, c, v, b+352, 1, 0, b - -64)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ex&64 != 0 {
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = ey - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto l
	}
	Fn27978(m, v)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 4
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aR
	ez = *(*int32)(unsafe.Add(a, _consts[2]))
	w = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, 9104830, 26, aR)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bf = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	eB = Fn9642(m, c, w, b+328, 1, 0, b+56)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if eD&64 != 0 {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = eE - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto m
	}
	Fn27978(m, w)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	eF = *(*int32)(unsafe.Add(a, _consts[2]))
	x = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, 9102465, 26, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	eH = Fn9642(m, c, x, b+304, 1, 0, b+48)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if eJ&64 != 0 {
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = eK - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto n
	}
	Fn27978(m, x)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	eL = *(*int32)(unsafe.Add(a, _consts[2]))
	y = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, 9123229, 21, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	eN = Fn9642(m, c, y, b+280, 1, 0, b+40)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if eP&64 != 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto o
	}
	Fn27978(m, y)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 4
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aV
	eR = *(*int32)(unsafe.Add(a, _consts[2]))
	z = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, 9073227, 20, aV)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bi = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	eT = Fn9642(m, c, z, b+256, 1, 0, b+32)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if eV&64 != 0 {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = eW - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto p
	}
	Fn27978(m, z)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 2
	eX = *(*int32)(unsafe.Add(a, _consts[2]))
	A = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, 9074750, 31, 1)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	eZ = Fn9642(m, c, A, b+232, 1, 0, b+24)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if e1&64 != 0 {
		goto q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto q
	}
	Fn27978(m, A)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[2]))
	B = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, 9085515, 2, 1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	bk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	e5 = Fn9642(m, c, B, b+208, 1, 0, b+16)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if e7&64 != 0 {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(B)))
	aY = e8 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto r
	}
	Fn27978(m, B)
	a = m.M
r:
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a0
	e9 = *(*int32)(unsafe.Add(a, _consts[2]))
	C = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, 9008409, aZ, a0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	fb = Fn9642(m, c, C, b+184, 1, 0, b+8)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if fd&64 != 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	a1 = fe - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto s
	}
	Fn27978(m, C)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	ff = *(*int32)(unsafe.Add(a, _consts[2]))
	D = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, 9106874, 6, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	fh = Fn9642(m, c, D, b+160, 1, 0, b)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if fj&64 != 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = fk - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto t
	}
	Fn27978(m, D)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3242
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	fl = Fn4321(m, 22762288)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl != -1 {
		goto W
	}
	a3 = -1
X:
	m.G0 = b + 944
	return a3
a:
	return 0
u:
	I = 6
	goto v
w:
	K = 6
	goto x
y:
	Q = 6
	goto z
A:
	S = 6
	goto B
C:
	Y = 6
	goto D
E:
	aa = 6
	goto F
G:
	af = 6
	goto H
I:
	ah = 6
	goto J
K:
	an = 6
	goto L
M:
	ap = 6
	goto N
O:
	au = 6
	goto P
Q:
	aw = 6
	goto R
S:
	aB = 6
	goto T
U:
	aD = 6
	goto V
W:
	fn = *(*int32)(unsafe.Add(a, _consts[3]))
	fo = Fn4323(m, 22762288, fn)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	a3 = fo
	goto X
}
func Fn5442(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, b, p, q, i, r, f, s, t, j, u, v, k, c, g int32
	var l, w, x, y, h, z, A, B, C, D, E, F, G, H, n, I int32
	var J, d int32
	e = 0
	o = m.G0
	b = o - 4112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == e {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q != 0 {
		goto e
	}
	i = 1
f:
	Fn5440(m, b, i, 9089295, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn5441(m, b, j+16, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == k {
		d = k
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 0
	w = Fn5443(m, l0, l, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn9240(m, y, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < h {
		goto i
	}
j:
	if g < 0 {
		goto d
	}
	if g == h {
		goto k
	}
d:
	Fn9438(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = -1
b:
	m.G0 = b + 4112
	return d
e:
	i = 2
	goto f
a:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn5441(m, b, f+16, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
l:
	d = 0
	goto b
k:
	Fn9438(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn5444(m, l0, b, 4095, b+4108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if F^20267|(G^75) == 0 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if H != 45 {
		goto c
	}
	n = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Fn5445(m, l0, b|n, I-n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = A + h
	goto j
}
func Fn5443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, q, X, Y, Z, aa, ab, ac, r, ad, ae, b, j, af, c, ag int32
	var ah, ai, aj, s, ak, al, k, t, u, am, l, n, an, ao, ap, aq int32
	var g, v, w, x, ar, y, z, A, B, as, at, C, au, D, E, F int32
	var o, av, aw, G, ax, H, I, J, K, ay, L, az, N, O, P, Q int32
	var R, d, aA, f, S, T, U, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, V, aL, e, W, aM, aN, p, aO, aP, aQ, h int32
	_, _, _, _ = Z, ah, aM, aP
	i = 0
	if l0 == i {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if X != -1 {
		goto h
	}
e:
	if l2 != 0 {
		h = -1
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = Fn9980(m, Y, 8915393, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return -1
d:
	return h
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	ab = Fn9237(m, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		h = i
		goto d
	}
	r = 8853309
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+120)))
	if ad == 1 {
		e = r
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ae != 0 {
		e = r
		goto b
	}
	b = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = 8438541
	if l1 != 0 {
		e = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if af == 0 {
		e = j
		goto b
	}
	c = i
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		goto j
	}
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aj - 1 {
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto r
	}
	k = s
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(t) < uint32(k) {
		goto t
	}
	u = k
u:
	d = u
c:
	if d != 0 {
		goto v
	}
w:
	aB = Fn5448(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = Fn9237(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto f
	}
	aG = Fn5442(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aI == 0 {
		goto g
	}
	aJ = Fn5449(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto g
	}
	e = 8752405
b:
	W = 1
	aM = Fn5447(m, l0, W, W)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	p = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if l2 != 0 {
		h = p
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = Fn9980(m, aO, e, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		h = p
		goto d
	}
a:
	return 0
y:
	e = j
	goto b
j:
	ah = Fn5447(m, l0, 1, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto k
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(P) < uint32(Q) {
		goto z
	}
	R = Q
A:
	d = R
	goto c
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = Fn4976(m, 0, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(N) < uint32(L) {
		goto B
	}
	O = L
C:
	d = O
	goto c
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = 10
	if uint32(H) <= uint32(c) {
		goto D
	}
	I = c
E:
	J = ax << (uint(I) % 32)
	if uint32(G) < uint32(J) {
		goto F
	}
	K = J
G:
	d = K
	goto c
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = 10
	if uint32(D) <= uint32(c) {
		goto H
	}
	E = c
I:
	F = au << (uint(E) % 32)
	if uint32(C) < uint32(F) {
		goto J
	}
	o = F
K:
	av = Fn4976(m, 0, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = int32(uint32(o)>>1) + int32(uint32(av)>>1)
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 10
	if uint32(y) <= uint32(c) {
		goto L
	}
	z = c
M:
	A = ar << (uint(z) % 32)
	if uint32(x) < uint32(A) {
		goto N
	}
	B = A
O:
	as = Fn4976(m, 0, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	goto c
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = am * 3
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l) < uint32(n) {
		goto P
	}
	ap = Fn4976(m, n, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = ap
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(v) < uint32(g) {
		goto R
	}
	w = g
S:
	d = w
	goto c
r:
	ak = Fn4976(m, 0, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = ak
	goto s
t:
	u = t
	goto u
P:
	an = Fn4976(m, l, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = an
	goto Q
R:
	w = v
	goto S
L:
	z = y
	goto M
N:
	B = x
	goto O
H:
	E = D
	goto I
J:
	o = C
	goto K
D:
	I = H
	goto E
F:
	K = G
	goto G
B:
	O = N
	goto C
z:
	R = P
	goto A
v:
	aA = m.G0
	f = aA - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	S = 1000000
	T = base.I32_div_u_s(d, S)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(T)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = (d - T*S) * 1000
	U = Fn27707(m, f)
	a = m.M
	if U != 0 {
		goto T
	}
U:
	m.G0 = f + 16
	goto w
T:
	*(*int32)(unsafe.Add(a, _consts[6])) = U
	goto U
f:
	V = c + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(V) < uint32(aL) {
		c = V
		goto i
	}
	goto y
x:
	e = 8752438
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	return 0
}
func Fn5444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, p, d, e, q, r, s, t, f, u int32
	var v, w, x, y, z, A, B, g, h, c int32
	_, _, _, _ = q, s, u, x
	i = m.G0
	b = i - 32
	m.G0 = b
	j = Fn5443(m, l0, 1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		c = -1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn9244(m, l, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = z + A
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = B - 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l1))) = uint8(h)
	c = h
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = p + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	s = Fn9111(m, l1, l2, 8952115, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	f = 1
	u = Fn5447(m, l0, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn9980(m, w, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = -1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	q = Fn9111(m, l1, l2, 8565516, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5448(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, ca, b, cb, cc, cd, ce, C, V, cf, az, cg, ch, h, D, ci int32
	var cj, ck, aA, W, aB, aC, cl, aD, aE, aF, cm, aG, aH, aI, cn, co int32
	var aJ, aK, E, cp, cq, cr, c, cs, ct, X, aL, cu, q, Y, aM, cv int32
	var aN, cw, cx, cy, F, cz, cA, cB, G, aO, cC, aP, aQ, cD, cE, cF int32
	var cG, aR, Z, r, aS, cH, aT, aa, H, I, aU, aV, aW, s, J, aX int32
	var aY, aZ, cI, a0, cJ, ab, ac, a1, cK, a2, a3, cL, ad, K, cM, cN int32
	var a4, cO, a5, cP, ae, cQ, cR, a6, cS, cT, af, cU, t, cV, cW, cX int32
	var a7, L, cY, cZ, c0, ag, c1, a8, c2, c3, c4, ah, c5, c6, a9, N int32
	var ba, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, ai, aj, u, dn, f, do, bb, bc, ak, i, al, v, bd, am, be int32
	var bf, O, P, bg, bh, dp, dq, dr, Q, w, an, bi, bj, bk, ds, bl int32
	var bm, bn, bo, bp, ao, bq, br, bs, bt, dt, bu, ap, bv, du, dv, bw int32
	var aq, j, ar, x, bx, as, by, bz, R, S, bA, bB, dw, bC, k, bD int32
	var dx, dy, dz, bE, dA, dB, l, bF, dC, bG, dD, g, dE, dF, at, dG int32
	var y, dH, dI, dJ, dK, bH, bI, dL, dM, dN, dO, n, d, bJ, bK, bL int32
	var bM, bN, bO, dP, bP, dQ, bQ, dR, bR, dS, dT, T, z, au, o, p int32
	var bS, dU, bT, dV, A, dW, bU, dX, B, bV, dY, bW, dZ, d0, bX, d1 int32
	var bY, d2, d3, d4, d5, av, d6, d7, bZ, b0, d8, d9, ea, aw, eb, ec int32
	var ed, e int32
	var b1, b2, b3, b4, ee, ef, eg, eh, ei, ej, ek, el, b5, b6, b7, em int64
	var en, ax, ay int64
	var eo, b8, b9 float64
	_, _, _, _, _, _, _, _ = cc, cg, cV, cX, dx, dH, d9, ec
	U = 0
	ca = m.G0
	b = ca - 1536
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1160)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb != 0 {
		goto u
	}
v:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = ce + 16
	V = Fn27963(m, C, 9214126)
	a = m.M
	if V == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V - C
	cg = Fn9111(m, b+120, 8, 8558088, b+96)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	h = V + 3
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ci == 47 {
		goto y
	}
	if D != 0 {
		W = D
		goto k
	}
	aA = 6379
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	W = aA
k:
	aB = 58
	aC = Fn27947(m, h, aB)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cl == aB {
		goto z
	}
	aD = 0
A:
	if aD != 0 {
		goto B
	}
	aI = 8952032
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 120
	cn = Fn9111(m, b+128, 1024, aI, b+80)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aJ = 1
	aK = cn
D:
	E = 0
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if cp != 1 {
		n = E
		d = E
		goto e
	}
	cq = Fn11410(m, 8928138, 30)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto E
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bH != 0 {
		goto F
	}
	eo = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	dN = Fn11845(m, 0, 8772096, b)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	n = E
	d = dN
e:
	b8 = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	ax = base.I64_trunc_sat_f64_s(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ax
	bJ = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(b8, base.F64_convert_i64_s(ax)), float64(1e+06)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = base.I64_extend_i32_s(bJ)
	bK = 0
	if d != 0 {
		goto G
	}
	bL = bK
H:
	bM = b + 1184
	if bJ != 0 {
		goto I
	}
	bN = 0
J:
	if ax != 0 {
		goto K
	}
	bO = bN
L:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = Fn9276(m, b+128, aK, bK, 2, bL, bO, dP, b+1160, b+116)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP
	if d != 0 {
		goto M
	}
	T = bP
N:
	if T == 0 {
		goto O
	}
	if n != 0 {
		goto P
	}
Q:
	if aJ != 0 {
		goto R
	}
	av = T
S:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(av)+64)))
	d7 = d6 | 16
	*(*uint16)(unsafe.Add(a, uint32(av)+64)) = uint16(d7)
	b9 = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	ay = base.I64_trunc_sat_f64_s(b9)
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ay
	bZ = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(b9, base.F64_convert_i64_s(ay)), float64(1e+06)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = base.I64_extend_i32_s(bZ)
	b0 = 0
	if base.B2i32(bZ == b0)&base.B2i32(ay == 0) == b0 {
		goto T
	}
l:
	aw = 0
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = Fn9238(m, eb, 3, aw, aw)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	e = aw
c:
	m.G0 = b + 1536
	return e
u:
	cc = Fn5447(m, l0, 0, 1)
	a = m.M
	cd = m.ExcPending
	if cd == 0 {
		goto v
	}
a:
	return 0
w:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cf != 0 {
		goto U
	}
	az = 7365492
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	h = C
	goto x
U:
	az = 7107443
	goto V
y:
	if 0 < D {
		W = D
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cj = Fn9111(m, b+128, 1024, 8561940, b - -64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aJ = U
	aK = cj
	goto D
z:
	aD = aC
	goto A
B:
	aE = 91
	aF = Fn27947(m, h, aE)
	a = m.M
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cm == aE {
		goto W
	}
	aG = 0
X:
	if aG != 0 {
		goto Y
	}
	aH = 8952224
Z:
	aI = aH
	goto C
W:
	aG = aF
	goto X
Y:
	aH = 8952032
	goto Z
E:
	c = Fn5450(m, l0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct != 0 {
		goto aa
	}
ab:
	bE = Fn11410(m, 8475477, 31)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bE <= 0 {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dB < bE {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l != 0 {
		goto ac
	}
ad:
	g = Fn9462(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 103079215104
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = g
	ej = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ek
	el = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = el
	e = -1
	goto c
aa:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = X
	if X != 0 {
		goto ae
	}
	aL = 0
af:
	cu = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q != 0 {
		goto ag
	}
ah:
	F = 0
	base.MemoryFill(m, b+1184, F, int32(256))
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = Fn9238(m, cz, 12, F, F)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = Fn11410(m, 8390366, 32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if 0 < aO {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	K = 0
	cM = Fn11410(m, 8511351, 34)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		e = K
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a4 != 0 {
		goto ak
	}
al:
	af = b + 1520
	cU = m.G0
	t = cU - 16
	m.G0 = t
	if af != 0 {
		goto am
	}
an:
	m.G0 = t + 16
	cX = 25548996
	a7 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = a7 + 1
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(ee)
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(ef)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	L = Fn9111(m, b+1440, 64, 8416809, b+48)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn5440(m, b+1168, 1, 9066847, 4)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn5441(m, b+1168, b+1440, L)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+1172))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+1168))
	a8 = 0
	c2 = Fn5443(m, l0, a8, a8)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto ao
	}
ap:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1168))
	if a9 != 0 {
		ba = a9
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1172)) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bD != 0 {
		goto aq
	}
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dz - 1
	goto ab
ae:
	aL = X + 8
	goto af
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Y != 0 {
		goto as
	}
	aM = c
at:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aN != 0 {
		goto au
	}
av:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cx != 0 {
		goto aw
	}
	Fn9438(m, q)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
ax:
	goto ah
as:
	aM = Y
	goto at
au:
	m.T0[aN].(func(*base.Module, int32))(m, q+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto av
aw:
	Fn27978(m, q)
	a = m.M
	goto ax
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(G)+120))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+116))
	if aQ < aP {
		goto ay
	}
az:
	cF = Fn9138(m, G, 536870915, b+1516, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == -1 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+1516))
	if aR == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = 12289
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = aR
	Z = b + 1520
	r = 1
	aS = Fn11410(m, 8437262, 32)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aT = 0
	if aT < aS {
		goto aA
	}
	aa = aT
aB:
	H = Z
	I = 1
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 <= aU {
		goto aD
	}
	if uint32(I) < uint32(r) {
		goto p
	}
aE:
	cL = Fn12024(m, Z, r, aa)
	a = m.M
	ad = cL
q:
	if ad != 0 {
		goto b
	}
	goto aj
ay:
	if aO == 1 {
		goto b
	}
	cD = Fn9248(m, G, aP-aQ, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == -1 {
		goto b
	}
	goto az
aA:
	aa = aS
	goto aB
p:
	H = H + 8
	I = I + 1
	goto aC
r:
	if aV == aW {
		goto aE
	}
	s = Fn27977(m, 8)
	a = m.M
	if s != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 48
	ad = -1
	goto q
aD:
	aV = Fn12031(m, aU)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(r) <= uint32(I) {
		goto r
	}
	if aV != aW {
		goto r
	}
	goto p
aF:
	J = 0
	aX = r
aG:
	aY = J + s
	b1 = *(*int64)(unsafe.Add(a, uint32(Z+J)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = b1
	aZ = base.I32_wrap_i64(b1)
	if 0 <= aZ {
		goto aH
	}
aI:
	a0 = aX - 1
	if a0 != 0 {
		J = J + 8
		aX = a0
		goto aG
	}
	cJ = Fn12024(m, s, r, aa)
	a = m.M
	ab = s + 6
	ac = b + 1526
	a1 = 1
aJ:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(cK)
	a2 = 8
	a3 = a1 - 1
	if a3 != 0 {
		ab = ab + a2
		ac = ac + a2
		a1 = a3
		goto aJ
	}
	Fn27978(m, s)
	a = m.M
	ad = cJ
	goto q
aH:
	cI = Fn12031(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY))) = cI
	goto aI
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cO != 0 {
		goto aK
	}
	a5 = 1
aL:
	Fn5440(m, b+1168, a5, 9089295, 4)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae != 0 {
		goto aM
	}
aN:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn5441(m, b+1168, a6+16, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto al
aK:
	a5 = 2
	goto aL
aM:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn5441(m, b+1168, ae+16, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aN
am:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	cV = Fn27713(m, 0, 1000, t+8)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	b3 = 1000000000
	b4 = base.I64_div_u_s(b2, b3)
	*(*int64)(unsafe.Add(a, uint32(af))) = b4
	cW = base.I32_div_u_s(base.I32_wrap_i64(b2-b4*b3), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(cW)
	goto an
aO:
	if N != 0 {
		goto aP
	}
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+1172)) = 0
	c9 = Fn5444(m, l0, b+1184, 255, b+1164)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 < 0 {
		goto b
	}
	if a4 != 0 {
		goto aR
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+1184))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+1187))
	if dl^1095716397|(dm^1213486401) == 0 {
		e = K
		goto c
	}
aS:
	ai = b + 1184
	aj = b + 1440
	u = 0
	dn = m.G0
	f = dn - 272
	m.G0 = f
	base.MemoryFill(m, f+16, u, int32(256))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if do == 1 {
		goto aT
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dr != 36 {
		k = u
		goto d
	}
	Q = b + 1185
s:
	w = Q + 1
	an = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	bi = an & 255
	if bi == 32 {
		Q = w
		goto s
	}
	if 4294967290 < uint32(an-14) {
		Q = w
		goto s
	}
	bj = 1
	switch bi - 43 {
	case 0:
		bk = bj
		goto t
	default:
	case 2:
		goto aU
	}
	bl = w - 1
	bm = an
	bn = bj
aV:
	bo = 0
	bp = bm - 48
	if uint32(bp) <= 9 {
		goto aW
	}
	ap = bo
aX:
	if bn != 0 {
		goto aY
	}
	bv = ap
aZ:
	if bv != L {
		k = u
		goto d
	}
	du = Fn5444(m, l0, f+16, 255, f+12)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		k = u
		goto d
	}
	if L == 0 {
		goto a0
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if bw == 0 {
		goto a1
	}
	aq = f + 17
	j = aj
	ar = L - 1
	x = bw
a2:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x != bx {
		R = j
		S = x
		goto f
	}
	if bx == 0 {
		R = j
		S = x
		goto f
	}
	if ar == 0 {
		R = j
		S = x
		goto f
	}
	as = 1
	by = j + as
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bz != 0 {
		aq = aq + as
		j = by
		ar = ar - as
		x = bz
		goto a2
	}
	R = by
	S = 0
f:
	bA = R
	bB = S
a3:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	bC = bB - dw
a4:
	k = base.B2i32(bC == 0)
d:
	m.G0 = f + 272
	if k != 0 {
		e = K
		goto c
	}
	goto b
n:
	Fn9438(m, ba)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 0
	goto o
a5:
	N = *(*int32)(unsafe.Add(a, uint32(b)+1168))
	if 0 <= ag {
		goto aO
	}
	if N == 0 {
		goto o
	}
	ba = N
	goto n
ao:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = Fn9240(m, c4, c1, ag)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if 0 < ah {
		goto a6
	}
a7:
	if ah == ag {
		goto a5
	}
	goto ap
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = c6 + ah
	goto a7
aP:
	Fn9438(m, N)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 0
	goto aQ
aR:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1184)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1186)))
	if db^20267|(dc^75) != 0 {
		goto a8
	}
a9:
	dd = Fn5444(m, l0, b+1184, 255, b+1164)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	goto aS
ba:
	df = *(*int32)(unsafe.Add(a, uint32(b)+1184))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+1187))
	if df^1095716397|(dg^1213486401) != 0 {
		goto b
	}
	dh = Fn5444(m, l0, b+1184, 255, b+1164)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh < 0 {
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+1184))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+1187))
	if dj^1095716397|(dk^1213486401) != 0 {
		goto b
	}
	e = K
	goto c
a8:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1197))
	if eg^7596520477566321965|(eh^8389754700977958501)|(ei^5211884406980243045) != 0 {
		goto ba
	}
	goto a9
aT:
	bb = 8884382
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bc == 0 {
		goto bb
	}
	ak = b + 1185
	i = bb
	al = 19
	v = bc
bc:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v != bd {
		O = i
		P = v
		goto g
	}
	if bd == 0 {
		O = i
		P = v
		goto g
	}
	if al == 0 {
		O = i
		P = v
		goto g
	}
	am = 1
	be = i + am
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bf != 0 {
		ak = ak + am
		i = be
		al = al - am
		v = bf
		goto bc
	}
	O = be
	P = 0
g:
	bg = O
	bh = P
bd:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if bh-dp != 0 {
		k = u
		goto d
	}
	dq = Fn27963(m, ai, aj)
	a = m.M
	k = base.B2i32(dq != 0)
	goto d
bb:
	bg = bb
	bh = 0
	goto bd
t:
	ds = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	bl = w
	bm = ds
	bn = bk
	goto aV
aU:
	bk = 0
	goto t
aW:
	ao = bl + 1
	bq = bp
	br = bo
be:
	bs = 10
	bt = br*bs - bq
	dt = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bu = dt - 48
	if uint32(bu) < uint32(bs) {
		ao = ao + 1
		bq = bu
		br = bt
		goto be
	}
	ap = bt
	goto aX
aY:
	bv = 0 - ap
	goto aZ
a0:
	bC = 0
	goto a4
a1:
	bA = aj
	bB = 0
	goto a3
aq:
	dx = Fn9230(m, bD, 19)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto ar
m:
	at = b + 1184
	dG = m.G0
	y = dG - 16
	m.G0 = y
	if at != 0 {
		goto bf
	}
bg:
	m.G0 = y + 16
	em = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(en)
	dJ = Fn11845(m, 0, 8889022, b+32)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	n = c
	d = dJ
	goto e
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bF&64 != 0 {
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = dC - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto h
	}
	if bF&128 != 0 {
		goto bh
	}
	Fn9438(m, l)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto ad
bh:
	Fn27978(m, l)
	a = m.M
	goto h
bf:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	dH = Fn27713(m, 0, 1000, y+8)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	b6 = 1000000000
	b7 = base.I64_div_u_s(b5, b6)
	*(*int64)(unsafe.Add(a, uint32(at))) = b7
	dI = base.I32_div_u_s(base.I32_wrap_i64(b5-b7*b6), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(dI)
	goto bg
F:
	bI = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + bI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	dL = Fn11845(m, 0, 8560846, b+bI)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	n = E
	d = dL
	goto e
G:
	bL = d + 16
	goto H
I:
	bN = bM
	goto J
K:
	bO = bM
	goto L
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bQ&64 != 0 {
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = dR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto i
	}
	if bQ&128 != 0 {
		goto bi
	}
	Fn9438(m, d)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
i:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = dT
	goto N
bi:
	Fn27978(m, d)
	a = m.M
	goto i
O:
	z = -1
	au = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if au == 0 {
		e = z
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(au)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if p != 0 {
		goto bj
	}
bk:
	if 0 < o {
		goto bl
	}
bm:
	B = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bV&64 != 0 {
		e = z
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	bW = dY - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		e = z
		goto c
	}
	if bV&128 != 0 {
		goto bn
	}
	Fn9438(m, B)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	e = z
	goto c
bj:
	bS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bS&64 != 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	bT = dU - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto j
	}
	if bS&128 != 0 {
		goto bo
	}
	Fn9438(m, p)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto bk
bo:
	Fn27978(m, p)
	a = m.M
	goto j
bl:
	A = Fn9485(m, o&2147483640+24)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	bU = A + 16
	if o != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = A
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(o+bU))) = uint8(dX)
	goto bm
bp:
	base.MemoryCopy(m, bU, au+16, o)
	goto bq
bn:
	Fn27978(m, B)
	a = m.M
	e = z
	goto c
P:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = d0 + 1
	goto Q
R:
	bX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = 1
	d2 = Fn12014(m, d1, 6, bY, b+112, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	d4 = Fn12014(m, d3, 2147483647, 9, l0+159, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = d5
	goto S
T:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d9 = Fn9238(m, d8, 4, 0, b+1440)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5449(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, l, e, n, c, f, o, p, y, g, z, A, d, q int32
	var h, r, s, B, i, C, j, D, t, E, F, G, k, H, I, J int32
	var K, L, N, O, P, Q, R, S, u, T, U, v int32
	w = m.G0
	b = w - 4128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Fn5440(m, b, 1, 9029005, 6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = b + 47
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e < 0 {
		goto d
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(A)
	d = e
	q = l
e:
	h = q - 1
	r = 10
	s = base.I32_div_u_s(d, r)
	B = d - s*r | 48
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(B)
	if 9 < uint32(d) {
		d = s
		q = h
		goto e
	}
	i = h
f:
	Fn5441(m, b, i, l-i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	t = 0
	E = Fn5443(m, l0, t, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn9240(m, G, D, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < k {
		goto g
	}
h:
	if j < 0 {
		goto c
	}
	if j == k {
		goto i
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	v = -1
j:
	m.G0 = b + 4128
	return v
a:
	return 0
d:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(n)
	c = n - e
	f = b + 46
k:
	o = 10
	p = base.I32_div_u_s(c, o)
	y = c - p*o | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(y)
	g = f - 1
	if 9 < uint32(c) {
		c = p
		f = g
		goto k
	}
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	i = g
	goto f
l:
	v = 0
	goto j
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn5444(m, l0, b+16, 4095, b+4124)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if Q^20267|(R^75) == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if S != 45 {
		goto b
	}
	u = 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	Fn5445(m, l0, b+16|u, T-u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = I + k
	goto h
}
func Fn8154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, b, aA, aB, aC, i, aD, aE, aF, aG, aH, j, aI, x, aJ, aK int32
	var aL, aM, y, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, z, a9, ba, A, bb, bc, bd int32
	var be, bf, bg, s, bh, bi, B, bj, bk, C, bl, bm, bn, D, E, n int32
	var bo, bp, bq, br, bs, F, o, bt, bu, bv, bw, bx, by, bz, bA, e int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, G, cb, cc, H, cd, ce, cf, cg, ch, ci, t, cj int32
	var ck, I, cl, cm, J, cn, co, cp, K, L, d, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, N, v, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, O, cU, cV, cW, cX int32
	var P, cY, f, cZ, Q, c0, c1, c2, c3, c4, c5, R, S, l, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, u, df, g, dg, T, dh, di, dj, dk int32
	var dl, dm, U, k, dn, V, do, dp, dq, dr, ds, h, dt, W, du, dv int32
	var dw, dx, dy, dz, X, Y, c, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, Z, d5, d6, p, d7, d8, d9, ea, eb, aa int32
	var ab, ac, ec, ed, q, ee, ef, eg, eh, ei, ad, ae, ej, ek, r, el int32
	var em, en, eo, ep, af, ag, w int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, eq, er, es, et, eu, ay int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aJ, aP, aT, aY, a2, a6, bc, bm, bF, bJ, bN, bR, bV, b0, b4
	_, _, _, _, _, _, _ = b8, ce, co, c2, dj, dr, dw
	az = m.G0
	b = az - 688
	m.G0 = b
	base.MemoryFill(m, b+352, int32(0), int32(332))
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, 8615137, 22, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23090976
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aB
	i = Fn9617(m, b+352, 0, 8224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ah = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 1
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	aG = Fn9629(m, i, aF, b+336, 4, 0, b+152)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1
	j = Fn9436(m, 32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 8027224785004360565
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	ai = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aJ = Fn9629(m, i, j, b+320, 4, x, b+144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aL&64 != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	y = aM - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto b
	}
	Fn27978(m, j)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 1
	aj = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	aP = Fn9629(m, i, aO, b+304, 4, 0, b+136)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ak = 77309411328
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 1
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	aT = Fn9629(m, i, aS, b+264, 4, 0, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	al = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 6
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	aY = Fn9629(m, i, aX, b+240, 4, 0, b+120)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	am = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 1
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	a2 = Fn9629(m, i, a1, b+216, 4, 0, b+112)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	an = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	a6 = Fn9629(m, i, a5, b+192, 4, 0, b+104)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn11250(m, i+44, 8635304, 11)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+328))
	A = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bc = Fn9722(m, z+32, ba, A, base.B2i32(bb != 2), 1, A)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = i
	base.MemoryFill(m, b+352, int32(0), int32(332))
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, 8726880, 15, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23091568
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bf
	s = Fn9617(m, b+352, 0, 73760)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn11250(m, s+44, 8635316, 12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+328))
	C = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bm = Fn9722(m, B+32, bk, C, base.B2i32(bl != 2), 1, C)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = s
	*(*int32)(unsafe.Add(a, uint32(s)+252)) = 6366
	D = 25631992
	*(*int32)(unsafe.Add(a, uint32(s)+240)) = D
	base.MemoryCopy(m, D, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[15])) = 6367
	*(*int32)(unsafe.Add(a, _consts[16])) = 6368
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	E = 0
	n = Fn9968(m, 8814838, E, E)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn9969(m, n, 8871206, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn9969(m, n, 8871184, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn9969(m, n, 8871163, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn9969(m, n, 8726892, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = n
	F = 0
	o = Fn9968(m, 8814254, F, F)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn9969(m, o, 9177503, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn9969(m, o, 9166446, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9969(m, o, 8801872, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn9969(m, o, 8827953, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = o
	base.MemoryFill(m, b+352, int32(0), int32(332))
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, 8615115, 21, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23093056
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bz
	e = Fn9617(m, b+352, 0, 32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ao = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 6
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bC
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	bF = Fn9629(m, e, bE, b+336, 4, 0, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ap = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	bJ = Fn9629(m, e, bI, b+320, 4, 0, b+88)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aq = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 1
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	bN = Fn9629(m, e, bM, b+304, 4, 0, b+80)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ar = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bR = Fn9629(m, e, bQ, b+264, 4, 0, b+72)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	as = 77309411328
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	bV = Fn9629(m, e, bU, b+240, 4, 0, b - -64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 6
	bX = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	b0 = Fn9629(m, e, bZ, b+216, 4, 0, b+56)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	au = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	b4 = Fn9629(m, e, b3, b+192, 4, 0, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	av = 283467841536
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	b8 = Fn9629(m, e, b7, b+168, 4, 0, b+40)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn11250(m, e+44, 8876661, 11)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+328))
	H = 0
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ce = Fn9722(m, G+32, cc, H, base.B2i32(cd != 2), 1, H)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = e
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, 8703254, 14, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23093552
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ch
	t = Fn9617(m, b+352, 0, 73760)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn11250(m, t+44, 8876685, 12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+328))
	J = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	co = Fn9722(m, I+32, cm, J, base.B2i32(cn != 2), 1, J)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = t
	*(*int32)(unsafe.Add(a, uint32(t)+252)) = 6369
	K = 25632096
	*(*int32)(unsafe.Add(a, uint32(t)+240)) = K
	base.MemoryCopy(m, K, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[22])) = 6367
	*(*int32)(unsafe.Add(a, _consts[23])) = 6368
	*(*int32)(unsafe.Add(a, _consts[24])) = 8
	L = 0
	d = Fn9968(m, 8866845, L, L)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn9969(m, d, 8822849, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn9969(m, d, 8877313, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn9969(m, d, 8439332, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn9969(m, d, 8738739, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn9969(m, d, 8738578, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn9969(m, d, 8466275, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn9969(m, d, 8399502, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn9969(m, d, 8399473, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn9969(m, d, 8399463, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn9969(m, d, 8466647, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = d
	N = 0
	v = Fn9968(m, 8866646, N, N)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn9969(m, v, 8466640, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn9969(m, v, 8466624, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = v
	cE = *(*int32)(unsafe.Add(a, _consts[27]))
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cF = *(*int32)(unsafe.Add(a, _consts[2]))
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, 8647668, 16, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cG
	cI = Fn9617(m, b+352, cE, 8192)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = cI
	cK = *(*int32)(unsafe.Add(a, _consts[29]))
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cL = *(*int32)(unsafe.Add(a, _consts[2]))
	cM = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, 8592576, 12, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cM
	cO = Fn9617(m, b+352, cK, 8192)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = cO
	cQ = *(*int32)(unsafe.Add(a, _consts[28]))
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cR = *(*int32)(unsafe.Add(a, _consts[2]))
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, 8647644, 23, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cS
	O = Fn9617(m, b+352, cQ, 8192)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = O
	base.MemoryFill(m, b+352, int32(0), int32(332))
	cV = *(*int32)(unsafe.Add(a, _consts[2]))
	cW = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, 8647543, 30, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23094736
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cW
	P = Fn9617(m, b+352, O, 8192)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	f = Fn9436(m, 24)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(Q)
	c0 = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(c0)
	c1 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c1
	aw = 549755813888
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	c2 = Fn9629(m, P, f, b+336, 129, Q, b+32)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c4&64 != 0 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	R = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto c
	}
	Fn27978(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, _consts[34])) = P
	S = 0
	l = Fn9968(m, 8814231, S, S)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn9969(m, l, 9177503, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn9969(m, l, 9166446, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn9969(m, l, 8675253, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9969(m, l, 8779914, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn9969(m, l, 8392127, 0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = l
	base.MemoryFill(m, b+352, int32(0), int32(332))
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, 8592501, 29, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 23094880
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dd
	u = Fn9617(m, b+352, 0, 73760)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	g = Fn9436(m, 24)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(T)
	dh = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(g)+19)) = dh
	di = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = di
	ax = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	dj = Fn9629(m, u, g, b+336, 129, T, b+24)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dl&64 != 0 {
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	U = dm - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto d
	}
	Fn27978(m, g)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	k = Fn9436(m, 56)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+49)) = uint8(V)
	eq = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eq
	er = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = er
	es = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = es
	et = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = et
	do = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 141733920768
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eu
	dr = Fn9629(m, u, dq, b+320, 129, V, b+16)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	h = Fn9436(m, 24)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(W)
	du = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(h)+19)) = du
	dv = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dv
	ay = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	dw = Fn9629(m, u, h, b+304, 129, W, b+8)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dy&64 != 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	X = dz - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto e
	}
	Fn27978(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, _consts[45])) = u
	Y = 0
	c = Fn9968(m, 8814494, Y, Y)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn9969(m, c, 8729468, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn9969(m, c, 8864637, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn9969(m, c, 8457799, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn9969(m, c, 8457778, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn9969(m, c, 8450884, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn9969(m, c, 8501737, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn9969(m, c, 8450991, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn9969(m, c, 8450912, 0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn9969(m, c, 8450972, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn9969(m, c, 8914897, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn9969(m, c, 8667576, 0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn9969(m, c, 8552537, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn9969(m, c, 8667552, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn9969(m, c, 8457828, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn9969(m, c, 8552555, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn9969(m, c, 8552531, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn9969(m, c, 8457822, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn9969(m, c, 8450947, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn9969(m, c, 8501754, 0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn9969(m, c, 8475106, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn9969(m, c, 8499104, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn9969(m, c, 8703197, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn9969(m, c, 8498907, 0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn9969(m, c, 8533022, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn9969(m, c, 8753426, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn9969(m, c, 8846458, 0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	Fn9969(m, c, 8891356, 0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Fn9969(m, c, 8597403, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn9969(m, c, 8439276, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	Fn11252(m, 25631888, 4, 0, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	d5 = Fn27955(m, Z)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, _consts[2]))
	p = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, Z, d5, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 23095040
	d8 = Fn11283(m, 25631888, p, b+352)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ea&64 != 0 {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = eb - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	Fn27978(m, p)
	a = m.M
f:
	ab = -1
	if d8 == 0 {
		w = ab
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	ec = Fn27955(m, ac)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, _consts[2]))
	q = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, ac, ec, 1)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 23095124
	ef = Fn11283(m, 25631888, q, b+352)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if eh&64 != 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = ei - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto h
	}
	Fn27978(m, q)
	a = m.M
h:
	if ef == 0 {
		w = ab
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, _consts[49]))
	ej = Fn27955(m, ae)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, _consts[2]))
	r = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, ae, ej, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 23095208
	em = Fn11283(m, 25631888, r, b+352)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if eo&64 != 0 {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	af = ep - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto i
	}
	Fn27978(m, r)
	a = m.M
i:
	if em != 0 {
		goto j
	}
	ag = -1
k:
	w = ag
g:
	m.G0 = b + 688
	return w
a:
	return 0
j:
	ag = 0
	goto k
}
func Fn8931(m *base.Module) {
	a := m.M
	var s, bU, aG, b, aH, q, d, e, f, h, i, j, k, r, aI, bV int32
	var bW, bX, ae, bY, bZ, b0, b1, b2, b3, b4, b5, aJ, aK, aL, af, ag int32
	var b6, b7, aM, aN, aO, F, P, b8, b9, ca, cb, cc, cd, aP, aQ, aR int32
	var v, Q, R, ce, cf, cg, ch, ci, aS, aT, aU, aV, w, G, H, I int32
	var cj, ck, cl, cm, cn, co, aW, cp, cq, cr, cs, ct, aX, aY, aZ, l int32
	var n, o, p, S, x, cu, cv, cw, cx, cy, cz, ah, cA, cB, a0, cC int32
	var cD, cE, a1, a2, a3, ai, aj, ak, al, am, an, a4, cF, cG, T, J int32
	var cH, cI, a5, cJ, cK, a6, y, cL, cM, a7, cN, cO, cP, cQ, a8, cR int32
	var cS, a9, ao, cT, t, U, ba, cU, ap, cV, V, cW, cX, W, bb, aq int32
	var cY, ar, bc, as, at, cZ, c0, bd, c1, c2, be, c3, c4, c5, bf, bg int32
	var bh, c6, c7, bi, bj, bk, bl, bm, c8, c9, bn, bo, bp, bq, au, da int32
	var db, dc, br, bs, bt, bu, z, K, L, N, O, X, dd, de, bv, df int32
	var dg, bw, dh, bx, di, by, dj, dk, dl, bz, bA, bB, u, A, B, C int32
	var D, E, Y, dm, bC, dn, do, dp, bD, dq, dr, ds, bE, dt, du, dv int32
	var bF, Z, dw, bG, aa, dx, dy, av, dz, dA, bH, bI, ab, bJ, dB, dC int32
	var dD, bK, dE, dF, aw, ax, bL, dG, dH, dI, dJ, dK, bM, bN, g, bO int32
	var ac, ay, az, aA, aB, aC, aD, ad, bP, dL, dM, dN, dO, dP, dQ, dR int32
	var c, dS, bQ, bR, aE, bS, bT, dT, aF, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3 int32
	var d4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bV, b4, cc, cs, cD, cJ, cN, cR, c4, db, dk, dw, dJ, dQ
	s = 0
	bU = m.G0
	aG = bU - 1632
	m.G0 = aG
	b = aG
	aH = -1
	q = s
	d = s
	e = s
	f = s
	h = s
	i = s
	j = s
	k = s
	r = s
l:
	switch aH - 1 {
	case 0:
		g = b
		bO = q
		ac = d
		ay = e
		az = f
		aA = h
		aB = i
		aC = j
		aD = k
		ad = r
		goto m
	case 1:
		bB = q
		u = e
		A = f
		B = h
		C = i
		D = j
		E = k
		Y = r
		goto n
	case 2:
		bu = q
		z = f
		K = h
		L = i
		N = j
		O = k
		X = r
		goto o
	case 3:
		a3 = q
		ai = f
		aj = h
		ak = i
		al = j
		am = k
		an = r
		goto p
	case 4:
		aZ = q
		l = h
		n = i
		o = j
		p = k
		S = r
		goto q
	case 5:
		aV = q
		w = i
		G = j
		H = k
		I = r
		goto r
	case 6:
		aR = q
		v = j
		Q = k
		R = r
		goto s
	case 7:
		aO = q
		F = k
		P = r
		goto t
	case 8:
		aL = q
		af = k
		ag = r
		goto u
	default:
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = aI
	*(*int32)(unsafe.Add(a, _consts[51])) = aI
	bV = 25636801
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bX = bW | 1
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(bX)
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	bY = *(*int32)(unsafe.Add(a, _consts[54]))
	if bY != -1 {
		goto v
	}
w:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if b1 == 1 {
		goto x
	}
y:
	b4 = 25636280
	b5 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 1424
	aJ = b + 1424
	aK = b + 12
	if aK == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aL = 0
	af = b5
	ag = ae
u:
	if aL == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 1248
	aM = b + 1248
	aN = b + 12
	if aN == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = 0
	F = af
	P = ag
t:
	if aO == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[56])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = F
	ca = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ca)
	Fn11516(m, 25633612)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		c = b
		goto a
	}
	cc = 25636280
	cd = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 1072
	aP = b + 1072
	aQ = b + 12
	if aQ == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = 0
	v = cd
	Q = F
	R = P
s:
	if aR == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[56])) = v
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if cf == 1 {
		goto I
	}
	aS = v
J:
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 896
	aT = b + 896
	aU = b + 12
	if aU == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	aV = 0
	w = aS
	G = v
	H = Q
	I = R
r:
	if aV == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[56])) = w
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if cl == 1 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = H
	co = I & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(co)
	aW = *(*int32)(unsafe.Add(a, _consts[57]))
	if aW != 0 {
		goto P
	}
Q:
	cs = 25636280
	ct = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 720
	aX = b + 720
	aY = b + 12
	if aY == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = 0
	l = ct
	n = w
	o = G
	p = H
	S = I
q:
	if aZ == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[56])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	ah = S & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ah)
	Fn11855(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ah)
	Fn8932(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		c = b
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[58]))
	if a0 != 0 {
		goto U
	}
V:
	*(*int64)(unsafe.Add(a, _consts[59])) = -4294967296
	cD = 25636280
	cE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 544
	a1 = b + 544
	a2 = b + 12
	if a2 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = 0
	ai = cE
	aj = l
	ak = n
	al = o
	am = p
	an = S
p:
	if a3 == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 368
	bs = b + 368
	bt = b + 12
	if bt == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = 0
	z = ai
	K = aj
	L = ak
	N = al
	O = am
	X = an
o:
	if bu == 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[56])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = O
	bv = X & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bv)
	df = *(*int32)(unsafe.Add(a, _consts[60]))
	if df != 0 {
		goto ac
	}
ad:
	bw = *(*int32)(unsafe.Add(a, _consts[61]))
	if bw != 0 {
		goto ae
	}
af:
	bx = *(*int32)(unsafe.Add(a, _consts[62]))
	if bx != 0 {
		goto ag
	}
ah:
	by = 0
	*(*uint16)(unsafe.Add(a, _consts[63])) = uint16(by)
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bv)
	Fn11803(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		c = b
		goto a
	}
	dk = 25636280
	dl = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 192
	bz = b + 192
	bA = b + 12
	if bA == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	bB = 0
	u = dl
	A = z
	B = K
	C = L
	D = N
	E = O
	Y = X
n:
	if bB == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[56])) = u
	dF = *(*int32)(unsafe.Add(a, _consts[66]))
	aw = dF
al:
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = E
	ax = Y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ax)
	bL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	Fn9438(m, aw)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		c = b
		goto a
	}
	if bL != 0 {
		aw = bL
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ax)
	Fn11312(m, 25635812)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ax)
	Fn8932(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		c = b
		goto a
	}
	dJ = 25636280
	dK = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = b + 16
	bM = b + 16
	bN = b + 12
	if bN == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	g = b
	bO = 0
	ac = dK
	ay = u
	az = A
	aA = B
	aB = C
	aC = D
	aD = E
	ad = Y
m:
	if bO == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[56])) = ac
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = aD
	dO = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(dO)
	dP = *(*int32)(unsafe.Add(a, _consts[67]))
	dQ = Fn9503(m, dP)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		c = g
		goto a
	}
	d3 = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(d3)
	m.G0 = g + 1632
	return
a:
	dS = int32(m.ExcTag)
	d4 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dS == 0 {
		goto ap
	}
	m.ExcPending = 1
aq:
	return
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = k
	bZ = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(bZ)
	Fn11605(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		c = b
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = k
	b2 = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(b2)
	Fn7313(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		c = b
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = af
	b6 = ag & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(b6)
	Fn11854(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		c = b
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = F
	b8 = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(b8)
	Fn8991(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		c = b
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = Q
	ce = R & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ce)
	Fn10043(m)
	a = m.M
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = Q
	cg = R & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(cg)
	Fn9614(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		c = b
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[56]))
	aS = ci
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = H
	cj = I & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(cj)
	Fn8979(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		c = b
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = H
	cm = I & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(cm)
	Fn7315(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		c = b
		goto a
	}
	goto O
P:
	Fn11312(m, aW)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		c = b
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn9482(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	x = S & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11796(m, 25633640)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11796(m, 25633656)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11796(m, 25633672)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11796(m, 25633688)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11796(m, 25633704)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(x)
	Fn11796(m, 25633720)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(ah)
	Fn9438(m, a0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = am
	a4 = 1
	cF = an & a4
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if cG == a4 {
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, _consts[75]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		goto as
	}
c:
	goto Y
ar:
	T = *(*int32)(unsafe.Add(a, _consts[76]))
	if T == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	if T&1 != 0 {
		goto at
	}
	a6 = J
au:
	if T&536870911 != 1 {
		goto av
	}
aw:
	ao = *(*int32)(unsafe.Add(a, _consts[76]))
	if ao == 0 {
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, _consts[77]))
	t = cT + ao*24
	U = ao
ax:
	ba = t - 24
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(t-16))))
	if cU == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ba)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+76)))
	if cV != 2 {
		goto ay
	}
	V = *(*int32)(unsafe.Add(a, uint32(t-4)))
	Fn9612(m, ap)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		c = b
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	if cX == 0 {
		goto b
	}
	W = 9049738
	Fn27733(m)
	a = m.M
	bb = Fn27947(m, W, 61)
	a = m.M
	if W == bb {
		goto b
	}
	aq = bb - W
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[78]))))
	if cY != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[79]))
	if ar == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bc == 0 {
		goto b
	}
	as = bc
	at = ar + 4
az:
	cZ = Fn27958(m, W, as, aq)
	a = m.M
	if cZ == 0 {
		goto aA
	}
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	if bd != 0 {
		as = bd
		at = at + 4
		goto az
	}
b:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if c1&64 != 0 {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	be = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = be
	if be != 0 {
		goto f
	}
	Fn9438(m, V)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		c = b
		goto a
	}
f:
	c4 = 25635244
	c5 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = c5 - 1
	bf = 24
	bg = U*bf - bf
	bh = *(*int32)(unsafe.Add(a, _consts[77]))
	c6 = *(*int32)(unsafe.Add(a, _consts[81]))
	c7 = *(*int32)(unsafe.Add(a, uint32(t-8)))
	bi = bh + (c6|c7)<<2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bg != bj {
		goto aC
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t-12)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = c9
e:
	bn = U - 1
	if bn != 0 {
		t = ba
		U = bn
		goto ax
	}
d:
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	goto c
at:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if cH == 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+68))
	if a5 == 0 {
		goto g
	}
	cJ = m.T0[a5].(func(*base.Module) int32)(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		c = b
		goto a
	}
g:
	a6 = J + 24
	goto au
av:
	y = a6
aD:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(y+8))))
	if cL == 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cM)+68))
	if a7 == 0 {
		goto h
	}
	cN = m.T0[a7].(func(*base.Module) int32)(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		c = b
		goto a
	}
h:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(y+32))))
	if cP == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y+24)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)+68))
	if a8 == 0 {
		goto i
	}
	cR = m.T0[a8].(func(*base.Module) int32)(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		c = b
		goto a
	}
i:
	a9 = y + 48
	if a9 != J+T*24 {
		y = a9
		goto aD
	}
	goto aw
ay:
	*(*int32)(unsafe.Add(a, _consts[76])) = U
	goto c
aA:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(as+aq))))
	if c0 == 61 {
		goto b
	}
	goto aB
aC:
	bk = bj
aE:
	bl = bk + bh
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bm != bg {
		bk = bm
		goto aE
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t-12)))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = c8
	goto e
as:
	bq = bp
	au = bo + 4
aF:
	da = *(*int32)(unsafe.Add(a, uint32(bq)+68))
	db = m.T0[da].(func(*base.Module) int32)(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		c = b
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	if br != 0 {
		bq = br
		au = au + 4
		goto aF
	}
	goto c
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = O
	dd = X & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(dd)
	Fn9093(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		c = b
		goto a
	}
	goto ab
ac:
	Fn9075(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		c = b
		goto a
	}
	goto ad
ae:
	Fn9438(m, bw)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto af
ag:
	Fn9438(m, bx)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1612)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = E
	dm = Y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1631)) = uint8(dm)
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	bC = *(*int32)(unsafe.Add(a, _consts[83]))
	if bC != 0 {
		goto aG
	}
aH:
	bD = *(*int32)(unsafe.Add(a, _consts[84]))
	if bD != 0 {
		goto aI
	}
aJ:
	bE = *(*int32)(unsafe.Add(a, _consts[85]))
	if bE != 0 {
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, _consts[86])) = 0
	bF = *(*int32)(unsafe.Add(a, _consts[87]))
	if bF != 0 {
		goto aM
	}
aN:
	bI = *(*int32)(unsafe.Add(a, _consts[88]))
	if bI != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	bK = *(*int32)(unsafe.Add(a, _consts[90]))
	if bK != 0 {
		goto aQ
	}
aR:
	goto ak
aG:
	Fn11312(m, bC)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		c = b
		goto a
	}
	do = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn9438(m, do)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	goto aH
aI:
	Fn11312(m, bD)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		c = b
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn9438(m, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	goto aJ
aK:
	Fn11312(m, bE)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		c = b
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn9438(m, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	goto aL
aM:
	Z = bF
aS:
	dw = 25561352
	bG = *(*int32)(unsafe.Add(a, _consts[89]))
	aa = bG - 1
	*(*int32)(unsafe.Add(a, _consts[89])) = aa
	dx = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(aa) <= uint32(dx) {
		av = 0
		goto j
	}
	if uint32(aa) <= 8 {
		av = aa*12 + 25561360
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, _consts[90]))
	av = dy + bG*12 - 120
j:
	*(*int32)(unsafe.Add(a, _consts[87])) = av
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn9206(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	bH = *(*int32)(unsafe.Add(a, _consts[87]))
	if bH != 0 {
		Z = bH
		goto aS
	}
	goto aN
aO:
	ab = bI
aT:
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn9206(m, dB)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		c = b
		goto a
	}
	Fn9438(m, ab)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		c = b
		goto a
	}
	if bJ != 0 {
		ab = bJ
		goto aT
	}
	goto aP
aQ:
	Fn9438(m, bK)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	goto aR
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = aD
	bP = 1
	dL = ad & bP
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	Fn9506(m, (dM|(ad^-1))&bP, 0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		c = g
		goto a
	}
	goto ao
ap:
	bQ = int32(d4)
	m.G0 = c
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = c + 12
	bT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bT == 0 {
		goto k
	}
	if bS == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dT == bS {
		goto aU
	}
	aF = 0
aV:
	if aF != 0 {
		goto aW
	}
	Fn12098(m, aE, bR)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aF = bT
	goto aV
aW:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1631)))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+1624))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+1620))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+1616))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+1612))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+1608))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+1604))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+1600))
	b = c
	aH = aF
	q = bR
	d = d1
	e = d0
	f = dZ
	h = dY
	i = dX
	j = dW
	k = dV
	r = dU
	goto l
}
func Fn12509(m *base.Module, l0 int32) int32 {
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
	d5 = *(*int32)(unsafe.Add(a, _consts[92]))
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
	el = *(*int32)(unsafe.Add(a, _consts[93]))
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
	cx = Fn12510(m, x, b+12)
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
	eD = Fn27917(m, o+aX, cz-o, 8952277, b)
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
	cS = 8833270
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
	do = Fn12510(m, k, b+12)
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
	fp = *(*int32)(unsafe.Add(a, _consts[93]))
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
	fy = *(*int32)(unsafe.Add(a, _consts[93]))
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
	fB = *(*int32)(unsafe.Add(a, _consts[94]))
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
	ea = *(*int32)(unsafe.Add(a, _consts[93]))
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
	d7 = *(*int32)(unsafe.Add(a, _consts[93]))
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
	ed = *(*int32)(unsafe.Add(a, _consts[93]))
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
	cQ = Fn12510(m, d, b+12)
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
	ci = Fn12510(m, ap, b+12)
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
	eo = *(*int32)(unsafe.Add(a, _consts[93]))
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
	ex = *(*int32)(unsafe.Add(a, _consts[93]))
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
	cA = Fn12510(m, d, b+12)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[93]))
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
	cW = Fn12510(m, f, b+12)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[93]))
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
	dc = Fn12510(m, k, b+12)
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
	fb = *(*int32)(unsafe.Add(a, _consts[93]))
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
	fi = *(*int32)(unsafe.Add(a, _consts[93]))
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
	fs = *(*int32)(unsafe.Add(a, _consts[93]))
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
func Fn14331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, c0, t, c1, c2, c3, bc, c4, c5, bd, c6, c7, c8, c9, da, db int32
	var dc, y, dd, z, ab, de, be, ac, bf, ad, ae, af, df, bg, dg, ag int32
	var A, bh, bi, bj, ah, bk, bl, ai, aj, bm, bn, ak, al, bo, am, an int32
	var bp, ao, ap, bq, br, bs, bt, bu, bv, bw, bx, dh, aq, by, bz, ar int32
	var bA, as, at, bB, au, av, bC, aw, ax, bD, bE, h, B, di, dj, dk int32
	var bF, bG, dl, dm, dn, bH, do, d, dp, j, dq, C, dr, ds, dt, b int32
	var du, ay, dv, c, bI, bJ, D, E, dw, dx, n, o, g, az, bK, aA int32
	var bL, u, v, bM, bN, aB, bO, bP, aC, bQ, bR, bS, bT, bU, F, dy int32
	var bV, aD, bW, aE, bX, aF, bY, bZ, b0, b1, b2, G, b3, dz, H, b4 int32
	var b5, aG, aH, I, b6, b7, dA, J, b8, b9, dB, K, ca, cb, cc, cd int32
	var w, ce, dC, L, cf, aI, aJ, N, cg, ch, dD, O, ci, cj, dE, P int32
	var ck, cl, cm, k, cn, dF, dG, co, p, dH, dI, x, dJ, dK, aK, aL int32
	var cp, aM, dL, dM, dN, dO, aN, dP, q, dQ, dR, dS, aO, aP, dT, cq int32
	var cr, cs, ct, Q, aQ, R, aR, S, dU, T, cu, dV, cv, dW, aS, dX int32
	var cw, cx, cy, aT, aU, cz, dY, cA, cB, dZ, d0, aV, cC, cD, cE, l int32
	var aW, aX, cF, d1, d2, d3, aY, U, cG, V, r, W, X, aZ, cH, d4 int32
	var d5, d6, Y, a0, a1, cI, cJ, cK, cL, cM, a2, d7, d8, cN, cO, d9 int32
	var ea, cP, eb, ec, ed, cQ, ee, ef, e, f, a3, a4, eg, cR, cS, eh int32
	var cT, a5, ei, Z, cU, aa, a6, a7, cV, cW, ej, ek, a8, a9, ba, cX int32
	var el, em, bb, en, eo, cY, cZ, s int32
	i = 0
	c0 = m.G0
	t = c0 - 128
	m.G0 = t
	c1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c1 <= i {
		goto u
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bc = c3 & 1
v:
	if bc == 0 {
		goto w
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 2097151 < c7 {
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if c8&4 != 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c9&4 != 0 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if da&4 == 0 {
		goto f
	}
g:
	db = Fn14332(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		s = i
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < y {
		goto x
	}
	bf = y
y:
	if bf == 0 {
		goto z
	}
A:
	s = 1
d:
	m.G0 = t + 128
	return s
u:
	bc = 0
	goto v
w:
	Fn14959(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn14960(m, 8978462, 327, 8456647)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bd = 0
	Fn14961(m, 3, 102, bd, bd)
	a = m.M
	c6 = m.ExcPending
	if c6 == 0 {
		s = i
		goto d
	}
a:
	return 0
f:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = ae - 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if df&4 != 0 {
		goto B
	}
	if ae == 0 {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(dh+af<<2)))
	by = 0
	bz = 16
	ar = int32(uint32(aq) >> (uint(bz) % 32))
	if ar != 0 {
		goto D
	}
	bA = by
E:
	if ar != 0 {
		goto F
	}
	as = aq
G:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto H
	}
	bB = 0
I:
	if at != 0 {
		goto J
	}
	au = as
K:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto L
	}
	bC = 0
M:
	if av != 0 {
		goto N
	}
	aw = au
O:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto P
	}
	bD = 0
Q:
	if ax != 0 {
		goto R
	}
	bE = aw
S:
	h = af<<5 | base.B2i32(aq != by) | bA | bB | bC | bD + base.B2i32(1 < uint32(bE))
h:
	if h == 0 {
		goto T
	}
	Fn14317(m, l4)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bH = Fn14319(m, l4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	d = Fn14319(m, l4)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	j = Fn14319(m, l4)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	if j == 0 {
		e = i
		f = i
		goto b
	}
	if l5 == 0 {
		goto U
	}
	b = l5
V:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if du == 0 {
		goto W
	}
X:
	dF = Fn14384(m, j, l1, l3, l4)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 0 {
		co = j
		goto i
	}
	e = 0
	f = b
b:
	if l5 != 0 {
		cR = e
		goto Y
	}
	a3 = e
	a4 = f
j:
	Fn14405(m, a4)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cR = a3
Y:
	if l4 != 0 {
		goto Z
	}
k:
	s = cR
	goto d
x:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	ab = dd + y<<2 - 4
aa:
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if de != 0 {
		ac = z
		goto ab
	}
	be = 1
	if be < z {
		z = z - be
		ab = ab - 4
		goto aa
	}
	ac = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	bf = ac
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto A
B:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bg {
		goto ac
	}
	bw = ad
ad:
	if ae != 0 {
		goto ae
	}
	bx = 0
af:
	h = bx
	goto h
ac:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = dg
	A = af
	bh = ad
	bi = bg
	bj = ad
ag:
	if A != 0 {
		goto ah
	}
	ah = -1
ai:
	bk = 0
	bl = 16
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = int32(uint32(ai) >> (uint(bl) % 32))
	if aj != 0 {
		goto aj
	}
	bm = bk
ak:
	bn = 0
	if aj != 0 {
		goto al
	}
	ak = ai
am:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto an
	}
	bo = bn
ao:
	if al != 0 {
		goto ap
	}
	am = ak
aq:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto ar
	}
	bp = 0
as:
	if an != 0 {
		goto at
	}
	ao = am
au:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto av
	}
	bq = 0
aw:
	if ap != 0 {
		goto ax
	}
	br = ao
ay:
	if A != 0 {
		goto az
	}
	bs = bm | base.B2i32(ai != bn) | bo | bp | bq + base.B2i32(1 < uint32(br))
aA:
	bt = (ah^-1)&32 + bh + bs
	bu = 1
	bv = bi - bu
	if bv != 0 {
		ag = ag + 4
		A = A - bu
		bh = bt
		bi = bv
		bj = ah
		goto ag
	}
	bw = bt
	goto ad
ah:
	ah = bj
	goto ai
aj:
	bm = bl
	goto ak
al:
	ak = aj
	goto am
an:
	bo = 8
	goto ao
ap:
	am = al
	goto aq
ar:
	bp = 4
	goto as
at:
	ao = an
	goto au
av:
	bq = 2
	goto aw
ax:
	br = ap
	goto ay
az:
	bs = bk
	goto aA
ae:
	bx = bw
	goto af
C:
	h = 0
	goto h
D:
	bA = bz
	goto E
F:
	as = ar
	goto G
H:
	bB = 8
	goto I
J:
	au = at
	goto K
L:
	bC = 4
	goto M
N:
	aw = av
	goto O
P:
	bD = 2
	goto Q
R:
	bE = ax
	goto S
T:
	B = 1
	di = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if di == B {
		goto aB
	}
aC:
	bF = 0
aD:
	if bF != 0 {
		goto aE
	}
	dl = Fn14348(m, l0, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	s = dl
	goto d
aB:
	dj = *(*int32)(unsafe.Add(a, uint32(l3)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk == B {
		bF = B
		goto aD
	}
	goto aC
aE:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG
	s = B
	goto d
U:
	C = Fn14404(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if C == 0 {
		goto aF
	}
	ds = Fn14406(m, C, l3, l4)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == 0 {
		a3 = i
		a4 = C
		goto j
	}
	b = C
	goto V
aF:
	a3 = i
	a4 = 0
	goto j
i:
	p = 0
	dH = Fn14403(m, j, co, b, l4)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		e = p
		f = b
		goto b
	}
	if 671 < h {
		x = 6
		goto e
	}
	if 239 < h {
		x = 5
		goto e
	}
	if 79 < h {
		x = 4
		goto e
	}
	if h < 24 {
		aN = 1
		goto aG
	}
	x = 3
e:
	dJ = Fn14399(m, bH, j, j, b, l4)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 0 {
		e = p
		f = b
		goto b
	}
	aK = t
	aL = 2
aH:
	cp = aK + 4
	aM = Fn14319(m, l4)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = aM
	if aM == 0 {
		e = p
		f = b
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aK)))
	dN = Fn14399(m, aM, dM, bH, b, l4)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		e = p
		f = b
		goto b
	}
	if int32(uint32(aL)>>(uint(x-1)%32)) == 0 {
		aK = cp
		aL = aL + 1
		goto aH
	}
	aN = x
aG:
	dP = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+q<<2-4)))
	if dQ < 0 {
		goto aI
	}
	dZ = Fn14403(m, d, 23344248, b, l4)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		e = p
		f = b
		goto b
	}
aJ:
	aV = h - 1
	cC = 0
aK:
	cD = 1
	cE = cC & cD
	l = aV
	aW = aV - cD
aL:
	aX = 0
	if l < aX {
		aY = aX
		goto l
	}
	cF = int32(uint32(l) >> 5)
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d1 <= cF {
		aY = aX
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+cF<<2)))
	aY = int32(uint32(d3)>>(uint(l)%32)) & 1
l:
	if aY != 0 {
		goto aM
	}
	if cE == 0 {
		goto m
	}
	d7 = Fn14399(m, d, d, d, b, l4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 != 0 {
		goto m
	}
	e = 0
	f = b
	goto b
W:
	ay = 0
	dv = m.G0
	c = dv - 16
	if l3 != 0 {
		goto aN
	}
	bI = ay
aO:
	if bI == 0 {
		goto aP
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if dw&4 == 0 {
		goto aQ
	}
aR:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n < o {
		goto aS
	}
	g = o
aT:
	if g <= 0 {
		G = ay
		goto aU
	}
	az = E
	bK = ay
	aA = D
	bL = g
aV:
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	bM = u ^ v
	bN = 31
	aB = (u - v ^ v | bM ^ u) >> (uint(bN) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	bO = -1
	bP = aB ^ bO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	aC = (v ^ (u ^ (v - u) | bM)) >> (uint(bN) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	bQ = aC ^ bO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	bR = 1
	bS = bQ&(aB|bK&bP) | aC&bR
	bT = 4
	bU = bL - bR
	if bU != 0 {
		az = az + bT
		bK = bS
		aA = aA + bT
		bL = bU
		goto aV
	}
	G = bS
aU:
	if n <= o {
		w = G
		goto n
	}
	b3 = n - g
	if b3&1 != 0 {
		goto aW
	}
	aG = G
	aH = g
aX:
	if b3 == 1 {
		w = aG
		goto n
	}
	I = E + aH<<2
	b6 = n - aH
	b7 = aG
aY:
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if dA != 0 {
		goto aZ
	}
	J = -1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	b8 = -1
	b9 = J ^ b8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b9
	dB = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dB != 0 {
		goto a1
	}
	K = b8
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ca = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	cb = 1
	cc = ca&cb | K&(b9&cb|b7&J)
	cd = b6 - 2
	if cd != 0 {
		I = I + 8
		b6 = cd
		b7 = cc
		goto aY
	}
	w = cc
n:
	if o <= n {
		k = w
		goto c
	}
	ce = o - g
	if ce&1 != 0 {
		goto a3
	}
	aI = w
	aJ = g
a4:
	if ce == 1 {
		k = aI
		goto c
	}
	N = D + aJ<<2
	cg = o - aJ
	ch = aI
a5:
	dD = *(*int32)(unsafe.Add(a, uint32(N)))
	if dD != 0 {
		goto a6
	}
	O = -1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ci = -1
	cj = O ^ ci
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cj
	dE = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dE != 0 {
		goto a8
	}
	P = ci
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	ck = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	cl = ck | P&(cj|ch&O)
	cm = cg - 2
	if cm != 0 {
		N = N + 8
		cg = cm
		ch = cl
		goto a5
	}
	k = cl
c:
	cn = k
ba:
	if cn < 0 {
		co = l1
		goto i
	}
	goto X
aN:
	bI = l1
	goto aO
aP:
	bJ = 0
	cn = base.B2i32(l3 == bJ) - base.B2i32(l1 == bJ)
	goto ba
bb:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bV = F - dy
	if bV != 0 {
		k = bV
		goto c
	}
	aD = 0
	if F <= aD {
		k = aD
		goto c
	}
	bW = F<<2 - 4
	aE = bW + D
	bX = F + 1
	aF = E + bW
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bY == bZ {
		goto bd
	}
	if uint32(bZ) < uint32(bY) {
		goto be
	}
	b2 = -1
bf:
	k = b2
	goto c
aQ:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if dx&4 == 0 {
		goto bb
	}
	goto aR
aS:
	g = n
	goto aT
bd:
	b0 = 4
	b1 = bX - 1
	if 2 <= b1 {
		aE = aE - b0
		bX = b1
		aF = aF - b0
		goto bc
	}
	k = aD
	goto c
be:
	b2 = 1
	goto bf
aW:
	dz = *(*int32)(unsafe.Add(a, uint32(E+g<<2)))
	if dz != 0 {
		goto bg
	}
	H = -1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	b4 = H ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	b5 = 1
	aG = b4&b5 | H&G
	aH = g + b5
	goto aX
bg:
	H = 0
	goto bh
aZ:
	J = 0
	goto a0
a1:
	K = 0
	goto a2
a3:
	dC = *(*int32)(unsafe.Add(a, uint32(D+g<<2)))
	if dC != 0 {
		goto bi
	}
	L = -1
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	cf = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf
	aI = cf | L&w
	aJ = g + 1
	goto a4
bi:
	L = 0
	goto bj
a6:
	O = 0
	goto a7
a8:
	P = 0
	goto a9
aI:
	dR = Fn14345(m, d, q)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		e = p
		f = b
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	dT = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0 - dT
	if q < 2 {
		goto o
	}
	cq = q - 1
	cr = 3
	cs = cq & cr
	if uint32(cr) <= uint32(q-2) {
		goto bk
	}
	cx = 1
bl:
	cy = cx << 2
	aT = aP + cy
	aU = cy + aO
	cz = cs
bm:
	dY = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dY ^ -1
	cA = 4
	cB = cz - 1
	if cB != 0 {
		aT = aT + cA
		aU = aU + cA
		cz = cB
		goto bm
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	goto aJ
bk:
	ct = 0
	Q = ct
	aQ = ct
bn:
	R = Q + aO
	aR = 4
	S = Q + aP
	dU = *(*int32)(unsafe.Add(a, uint32(S+aR)))
	T = -1
	*(*int32)(unsafe.Add(a, uint32(R+aR))) = dU ^ T
	cu = 8
	dV = *(*int32)(unsafe.Add(a, uint32(S+cu)))
	*(*int32)(unsafe.Add(a, uint32(R+cu))) = dV ^ T
	cv = 12
	dW = *(*int32)(unsafe.Add(a, uint32(S+cv)))
	*(*int32)(unsafe.Add(a, uint32(R+cv))) = dW ^ T
	aS = 16
	dX = *(*int32)(unsafe.Add(a, uint32(S+aS)))
	*(*int32)(unsafe.Add(a, uint32(R+aS))) = dX ^ T
	cw = aQ + aR
	if cq&-4 != cw {
		Q = Q + aS
		aQ = cw
		goto bn
	}
	if cs == 0 {
		goto o
	}
	cx = aQ + 5
	goto bl
bo:
	ee = Fn14401(m, l0, d, b, l4)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	e = base.B2i32(ee != 0)
	f = b
	goto b
p:
	goto bo
q:
	eb = *(*int32)(unsafe.Add(a, uint32(t+cM<<2)))
	ec = Fn14399(m, d, d, eb, b, l4)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		goto bp
	}
	cQ = l + (a2 ^ -1)
	if 0 <= cQ {
		aV = cQ
		cC = 1
		goto aK
	}
	goto p
bq:
	cO = a2 + 1
br:
	d9 = Fn14399(m, d, d, d, b, l4)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 != 0 {
		goto bs
	}
	e = 0
	f = b
	goto b
aM:
	U = 0
	if base.B2i32(uint32(aN) < 2) == U {
		goto bt
	}
	cM = U
	a2 = U
bu:
	if cE == 0 {
		goto q
	}
	goto bq
bt:
	cG = 1
	V = cG
	r = aW
	W = U
	X = cG
bv:
	if 0 <= r {
		goto bw
	}
	cK = W
	cL = X
bx:
	cM = cL >> 1
	a2 = cK
	goto bu
bw:
	aZ = 0
	if r < aZ {
		Y = aZ
		goto r
	}
	cH = int32(uint32(r) >> 5)
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d4 <= cH {
		Y = aZ
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+cH<<2)))
	Y = int32(uint32(d6)>>(uint(r)%32)) & 1
r:
	if Y != 0 {
		goto by
	}
	a0 = X
bz:
	if Y != 0 {
		goto bA
	}
	a1 = W
bB:
	cI = 1
	cJ = V + cI
	if aN != cJ {
		V = cJ
		r = r - cI
		W = a1
		X = a0
		goto bv
	}
	cK = a1
	cL = a0
	goto bx
by:
	a0 = int32(int64(X<<(uint(V-W)%32)) | int64(int32(1)))
	goto bz
bA:
	a1 = V
	goto bB
m:
	cN = 1
	if l != 0 {
		l = l - cN
		aW = aW - cN
		goto aL
	}
	goto p
bs:
	cP = cO - 1
	if cP != 0 {
		cO = cP
		goto br
	}
	goto q
bp:
	e = 0
	f = b
	goto b
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if cS != 0 {
		goto bC
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	cT = eh - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = cT
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	ei = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(ei+cT<<2)))
	if uint32(a5) <= uint32(Z) {
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aa = a5 - Z
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = cU - aa
	a6 = 1
	a7 = (cU - a6) & 15
	if aa&a6 == 0 {
		a8 = aa
		a9 = a7
		goto t
	}
	cV = 1
	cW = aa - cV
	if a7 != 0 {
		a8 = cW
		a9 = a7 - cV
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ek
	a8 = cW
	a9 = 15
t:
	if a5 == Z+a6 {
		goto s
	}
	ba = a9
	cX = a8
bD:
	if ba == 0 {
		goto bE
	}
	bb = ba - 1
bF:
	if bb != 0 {
		goto bG
	}
	en = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eo
	cY = 15
bH:
	cZ = cX - 2
	if cZ != 0 {
		ba = cY
		cX = cZ
		goto bD
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = Z
	goto k
bC:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = cS - 1
	goto k
bE:
	el = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = em
	bb = 15
	goto bF
bG:
	cY = bb - 1
	goto bH
}
func Fn14332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, dO, c, dP, dQ, dR, bo, dS, dT, bp, dU, e, dV, dW, v, R int32
	var dX, dY, dZ, bq, br, d0, d1, d2, S, d3, d4, d5, s, d6, ar, d7 int32
	var f, bs, bt, T, U, d8, d9, w, x, p, as, bu, at, bv, H, I int32
	var bw, bx, au, by, bz, av, bA, bB, bC, bD, bE, V, ea, bF, aw, bG int32
	var ax, bH, ay, bI, bJ, bK, bL, bM, W, bN, eb, X, bO, bP, az, aA int32
	var Y, bQ, bR, ec, Z, bS, bT, ed, aa, bU, bV, bW, bX, J, bY, ee int32
	var ab, bZ, aB, aC, ac, b0, b1, ef, ad, b2, b3, eg, ae, b4, b5, b6 int32
	var t, b7, aD, eh, ei, ej, b8, b9, o, ca, cb, b, cc, g, cd, ce int32
	var aE, ek, h, q, r, cf, i, aF, aG, aH, aI, af, el, em, cg, ch int32
	var ci, ag, aJ, ah, ai, cj, en, aj, eo, ep, ck, eq, cl, cm, cn, aK int32
	var aL, co, er, cp, cq, es, et, u, eu, ev, cr, y, cs, ct, cu, aM int32
	var aN, z, A, cv, ew, cw, ex, ey, ez, aO, cx, cy, aP, aQ, aR, cz int32
	var eA, cA, cB, K, cC, cD, aS, B, C, cE, cF, eB, cG, eC, eD, eE int32
	var cH, aT, cI, cJ, aU, aV, aW, cK, eF, cL, cM, eG, eH, cN, L, cO int32
	var cP, cQ, cR, aX, D, E, cS, cT, eI, cU, eJ, eK, eL, cV, aY, cW int32
	var cX, aZ, a0, a1, cY, eM, cZ, c0, c1, c2, a2, c3, ak, a3, c4, eN int32
	var eO, c5, N, c6, c7, c8, F, G, c9, da, eP, db, eQ, eR, eS, dc int32
	var a4, dd, de, df, a5, a6, dg, eT, dh, di, dj, dk, eU, dl, al, dm int32
	var am, dn, do, dp, a7, dq, dr, eV, O, ds, eW, eX, a8, eY, eZ, dt int32
	var a9, e0, e1, du, an, dv, ao, dw, dx, dy, ba, dz, dA, e2, P, e3 int32
	var e4, dB, e5, e6, j, k, l, n, bb, bc, bd, be, bf, e7, dC, bg int32
	var dD, dE, e8, e9, dF, fa, dG, bh, fb, ap, dH, aq, bi, bj, dI, dJ int32
	var fc, fd, bk, bl, bm, dK, fe, ff, bn, fg, fh, dL, dM, Q int32
	var dN int64
	d = 0
	dO = m.G0
	c = dO - 48
	m.G0 = c
	dP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dP <= d {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bo = dR & 1
w:
	if bo == 0 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 2097152 <= e {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v == 0 {
		goto z
	}
	Fn14317(m, l4)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if l5 != 0 {
		s = l5
		goto h
	}
	S = Fn14404(m)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if S == 0 {
		goto A
	}
	d4 = Fn14406(m, S, l3, l4)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 != 0 {
		s = S
		goto h
	}
	bb = S
	bc = d
	bd = d
	be = d
	bf = d
i:
	Fn14405(m, bb)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	dC = bc
	bg = bd
	dD = be
	dE = bf
B:
	if bg != 0 {
		goto C
	}
D:
	if l4 != 0 {
		goto E
	}
j:
	Q = dC
d:
	m.G0 = c + 48
	return Q
v:
	bo = 0
	goto w
x:
	Fn14959(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn14960(m, 8978462, 622, 8626031)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bp = 0
	Fn14961(m, 3, 102, bp, bp)
	a = m.M
	dU = m.ExcPending
	if dU == 0 {
		Q = d
		goto d
	}
a:
	return 0
y:
	dV = Fn14331(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Q = dV
	goto d
z:
	R = 1
	dX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dX == R {
		goto F
	}
G:
	bq = 0
H:
	if bq != 0 {
		goto I
	}
	d0 = Fn14348(m, l0, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Q = d0
	goto d
F:
	dY = *(*int32)(unsafe.Add(a, uint32(l3)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ == R {
		bq = R
		goto H
	}
	goto G
I:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = br
	Q = R
	goto d
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d6 != 0 {
		goto k
	}
	ar = 0
	d7 = m.G0
	f = d7 - 16
	if l3 != 0 {
		goto J
	}
	bs = ar
K:
	if bs == 0 {
		goto L
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if d8&4 == 0 {
		goto M
	}
N:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if w < x {
		goto O
	}
	p = x
P:
	if p <= 0 {
		W = ar
		goto Q
	}
	as = U
	bu = ar
	at = T
	bv = p
R:
	H = *(*int32)(unsafe.Add(a, uint32(as)))
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	bw = H ^ I
	bx = 31
	au = (H - I ^ I | bw ^ H) >> (uint(bx) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	by = -1
	bz = au ^ by
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bz
	av = (I ^ (H ^ (I - H) | bw)) >> (uint(bx) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	bA = av ^ by
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	bB = 1
	bC = bA&(au|bu&bz) | av&bB
	bD = 4
	bE = bv - bB
	if bE != 0 {
		as = as + bD
		bu = bC
		at = at + bD
		bv = bE
		goto R
	}
	W = bC
Q:
	if w <= x {
		J = W
		goto l
	}
	bN = w - p
	if bN&1 != 0 {
		goto S
	}
	az = W
	aA = p
T:
	if bN == 1 {
		J = az
		goto l
	}
	Y = U + aA<<2
	bQ = w - aA
	bR = az
U:
	ec = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ec != 0 {
		goto V
	}
	Z = -1
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	bS = -1
	bT = Z ^ bS
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bT
	ed = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if ed != 0 {
		goto X
	}
	aa = bS
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	bU = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bU
	bV = 1
	bW = bU&bV | aa&(bT&bV|bR&Z)
	bX = bQ - 2
	if bX != 0 {
		Y = Y + 8
		bQ = bX
		bR = bW
		goto U
	}
	J = bW
l:
	if x <= w {
		t = J
		goto c
	}
	bY = x - p
	if bY&1 != 0 {
		goto Z
	}
	aB = J
	aC = p
aa:
	if bY == 1 {
		t = aB
		goto c
	}
	ac = T + aC<<2
	b0 = x - aC
	b1 = aB
ab:
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ef != 0 {
		goto ac
	}
	ad = -1
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	b2 = -1
	b3 = ad ^ b2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b3
	eg = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if eg != 0 {
		goto ae
	}
	ae = b2
af:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	b4 = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b4
	b5 = b4 | ae&(b3|b1&ad)
	b6 = b0 - 2
	if b6 != 0 {
		ac = ac + 8
		b0 = b6
		b1 = b5
		goto ab
	}
	t = b5
c:
	b7 = t
ag:
	if 0 <= b7 {
		goto k
	}
	b8 = l1
ah:
	if 29 < v {
		o = 6
		goto g
	}
	if 9 < v {
		o = 5
		goto g
	}
	if 2 < v {
		o = 4
		goto g
	}
	if v <= 0 {
		goto ai
	}
	b9 = 3
aj:
	o = b9
g:
	ca = 1
	cb = e << (uint(ca) % 32)
	b = ca << (uint(o) % 32)
	if b < cb {
		goto ak
	}
	cc = b
al:
	g = int32(int64(e<<(uint(o)%32))+int64(cc)) << 2
	cd = g - -64
	if g <= 3071 {
		goto am
	}
	aE = Fn15838(m, cd, 8978462, 730)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if aE != 0 {
		h = aE
		q = aE
		goto m
	}
	j = d
	k = d
	l = g
	n = 0
b:
	if l5 != 0 {
		dC = j
		bg = k
		dD = l
		dE = n
		goto B
	}
	bb = s
	bc = j
	bd = k
	be = l
	bf = n
	goto i
A:
	bb = 0
	bc = d
	bd = d
	be = d
	bf = d
	goto i
k:
	aD = Fn14319(m, l4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if aD == 0 {
		j = d
		k = d
		l = d
		n = d
		goto b
	}
	ei = Fn14384(m, aD, l1, l3, l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		j = d
		k = d
		l = d
		n = d
		goto b
	}
	b8 = aD
	goto ah
J:
	bs = l1
	goto K
L:
	bt = 0
	b7 = base.B2i32(l3 == bt) - base.B2i32(l1 == bt)
	goto ag
an:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bF = V - ea
	if bF != 0 {
		t = bF
		goto c
	}
	aw = 0
	if V <= aw {
		t = aw
		goto c
	}
	bG = V<<2 - 4
	ax = bG + T
	bH = V + 1
	ay = U + bG
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(ay)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bI == bJ {
		goto ap
	}
	if uint32(bJ) < uint32(bI) {
		goto aq
	}
	bM = -1
ar:
	t = bM
	goto c
M:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if d9&4 == 0 {
		goto an
	}
	goto N
O:
	p = w
	goto P
ap:
	bK = 4
	bL = bH - 1
	if 2 <= bL {
		ax = ax - bK
		bH = bL
		ay = ay - bK
		goto ao
	}
	t = aw
	goto c
aq:
	bM = 1
	goto ar
S:
	eb = *(*int32)(unsafe.Add(a, uint32(U+p<<2)))
	if eb != 0 {
		goto as
	}
	X = -1
at:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	bO = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bO
	bP = 1
	az = bO&bP | X&W
	aA = p + bP
	goto T
as:
	X = 0
	goto at
V:
	Z = 0
	goto W
X:
	aa = 0
	goto Y
Z:
	ee = *(*int32)(unsafe.Add(a, uint32(T+p<<2)))
	if ee != 0 {
		goto au
	}
	ab = -1
av:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	bZ = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bZ
	aB = bZ | ab&J
	aC = p + 1
	goto aa
au:
	ab = 0
	goto av
ac:
	ad = 0
	goto ad
ae:
	ae = 0
	goto af
ai:
	b9 = 1
	goto aj
ak:
	cc = cb
	goto al
m:
	r = h & 63
	cf = 64 - r
	i = h + cf
	if g != 0 {
		goto aw
	}
ax:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	dN = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = dN
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dN
	aG = e << 2
	aH = aG << (uint(o) % 32)
	aI = int32(int64(i) + int64(aH))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG + aI
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	el = *(*int32)(unsafe.Add(a, uint32(af+aG-4)))
	if el < aF {
		goto ay
	}
	es = Fn14403(m, c+28, 23344248, s, l4)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es != 0 {
		goto n
	}
	j = 0
	k = i
	l = g
	n = q
	goto b
am:
	ce = c - (cd+15)&-16
	m.G0 = ce
	h = ce
	q = d
	goto m
aw:
	base.MemoryFill(m, i, int32(0), g)
	goto ax
n:
	u = 0
	eu = Fn14403(m, c+8, b8, s, l4)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e < cr {
		goto az
	}
	y = cr
aA:
	if y <= 0 {
		goto o
	}
	cs = y & 3
	ct = 0
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 4 <= uint32(y) {
		goto aB
	}
	cx = ct
	cy = d
aC:
	aP = 2
	aQ = cu + cx<<(uint(aP)%32)
	aR = cy<<(uint(aP)%32) - r + h - -64
	cz = cs
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = eA
	cA = cz - 1
	if cA != 0 {
		aQ = aQ + 4
		aR = aR + b<<(uint(aP)%32)
		cz = cA
		goto aD
	}
o:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e < cB {
		goto aE
	}
	K = cB
aF:
	if K <= 0 {
		goto p
	}
	cC = K & 3
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(K) < 4 {
		goto aG
	}
	aS = 68
	B = h - r
	C = cD
	cE = 0
	cF = 1
aH:
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B+68))) = eB
	cG = 4
	eC = *(*int32)(unsafe.Add(a, uint32(C+cG)))
	*(*int32)(unsafe.Add(a, uint32(B+(b<<2+aS)))) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(C+8)))
	*(*int32)(unsafe.Add(a, uint32(B+(b<<3+aS)))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(B+(b*12+aS)))) = eE
	cH = int32(int64(int32(int64(int32(int64(int32(int64(b)+int64(cF)))+int64(b)))+int64(b))) + int64(b))
	aT = cE + cG
	if K&2147483644 != aT {
		B = B + b<<4
		C = C + 16
		cE = aT
		cF = cH
		goto aH
	}
	if cC == 0 {
		goto p
	}
	cI = aT
	cJ = cH
aI:
	aU = 2
	aV = cD + cI<<(uint(aU)%32)
	aW = cJ<<(uint(aU)%32) - r + h - -64
	cK = cC
aJ:
	eF = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = eF
	cL = cK - 1
	if cL != 0 {
		aV = aV + 4
		aW = aW + b<<(uint(aU)%32)
		cK = cL
		goto aJ
	}
p:
	if 2 <= uint32(o) {
		goto aK
	}
aL:
	dj = v << 5
	dk = 1
	eU = base.I32_rem_s(dj-dk, o)
	dl = eU + dk
	al = dj - dl
	dm = 0
	am = base.I32_div_s(al, int32(32))
	if al < -31 {
		O = dm
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dn <= am {
		O = dm
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+am<<2)))
	a7 = al - am<<5
	if a7 == 0 {
		O = dp
		goto e
	}
	dq = int32(uint32(dp) >> (uint(a7) % 32))
	dr = am + 1
	if dn <= dr {
		O = dq
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(do+dr<<2)))
	O = int32(int64(eV<<(uint(32-a7)%32)) | int64(dq))
e:
	ds = -1
	eW = Fn14334(m, c+28, e, i, O&int32(int64(ds<<(uint(dl)%32))^int64(ds)), o)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	a8 = al
aM:
	if a8 <= 0 {
		goto aN
	}
	dt = o
aO:
	a9 = c + 28
	e0 = Fn14399(m, a9, a9, a9, s, l4)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	du = dt - 1
	if du != 0 {
		dt = du
		goto aO
	}
	an = a8 - o
	dv = 0
	ao = base.I32_div_s(an, int32(32))
	if an < -31 {
		P = dv
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dw <= ao {
		P = dv
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+ao<<2)))
	ba = an - ao<<5
	if ba == 0 {
		P = dy
		goto f
	}
	dz = int32(uint32(dy) >> (uint(ba) % 32))
	dA = ao + 1
	if dw <= dA {
		P = dz
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(dx+dA<<2)))
	P = int32(int64(e2<<(uint(32-ba)%32)) | int64(dz))
f:
	e3 = Fn14334(m, c+8, e, i, P&(b-1), o)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	dB = c + 28
	e5 = Fn14399(m, dB, dB, c+8, s, l4)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 != 0 {
		a8 = an
		goto aM
	}
	j = u
	k = i
	l = g
	n = q
	goto b
ay:
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0 - em
	if e < 2 {
		goto q
	}
	cg = e - 1
	ch = 3
	ci = cg & ch
	if uint32(ch) <= uint32(e-2) {
		goto aP
	}
	cm = 1
aQ:
	cn = cm << 2
	aK = af + cn
	aL = int32(int64(cn)+int64(aH)) - r + h - -64
	co = ci
aR:
	er = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = er ^ -1
	cp = 4
	cq = co - 1
	if cq != 0 {
		aK = aK + cp
		aL = aL + cp
		co = cq
		goto aR
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	goto n
aP:
	ag = 0
	aJ = d
aS:
	ah = ag + (h + (aH - r))
	ai = ag + af
	cj = 4
	en = *(*int32)(unsafe.Add(a, uint32(ai+cj)))
	aj = -1
	*(*int32)(unsafe.Add(a, uint32(ah+68))) = en ^ aj
	eo = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	*(*int32)(unsafe.Add(a, uint32(ah+72))) = eo ^ aj
	ep = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(ah+76))) = ep ^ aj
	ck = 16
	eq = *(*int32)(unsafe.Add(a, uint32(ai+ck)))
	*(*int32)(unsafe.Add(a, uint32(ah+80))) = eq ^ aj
	cl = aJ + cj
	if cg&-4 != cl {
		ag = ag + ck
		aJ = cl
		goto aS
	}
	if ci == 0 {
		goto q
	}
	cm = aJ + 5
	goto aQ
az:
	y = e
	goto aA
aB:
	aM = 2
	aN = -64
	z = h - r
	A = cu
	cv = ct
aT:
	ew = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z - -64))) = ew
	cw = 4
	ex = *(*int32)(unsafe.Add(a, uint32(A+cw)))
	*(*int32)(unsafe.Add(a, uint32(z+(b<<(uint(aM)%32)-aN)))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(A+8)))
	*(*int32)(unsafe.Add(a, uint32(z+(b<<3-aN)))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(z+(b*12-aN)))) = ez
	aO = cv + cw
	if y&2147483644 != aO {
		z = z + b<<4
		A = A + 16
		cv = aO
		goto aT
	}
	if cs == 0 {
		goto o
	}
	cx = aO
	cy = b * (int32(uint32(y)>>(uint(aM)%32)) & 536870911) << (uint(aM) % 32)
	goto aC
aE:
	K = e
	goto aF
aG:
	cI = 0
	cJ = 1
	goto aI
aK:
	cM = c + 8
	eG = Fn14399(m, c+28, cM, cM, s, l4)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e < cN {
		goto aU
	}
	L = cN
aV:
	if L <= 0 {
		goto r
	}
	cO = L & 3
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cR = 2
	if 4 <= uint32(L) {
		goto aW
	}
	cW = cP
	cX = cR
aX:
	aZ = 2
	a0 = cQ + cW<<(uint(aZ)%32)
	a1 = cX<<(uint(aZ)%32) - r + h - -64
	cY = cO
aY:
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = eM
	cZ = cY - 1
	if cZ != 0 {
		a0 = a0 + 4
		a1 = a1 + b<<(uint(aZ)%32)
		cY = cZ
		goto aY
	}
r:
	c0 = 4
	if uint32(b) <= uint32(c0) {
		goto aZ
	}
	c1 = b
a0:
	c2 = b << 2
	a2 = 76
	c3 = 3
	ak = c3
	a3 = h - r
a1:
	c4 = c + 28
	eN = Fn14399(m, c4, c+8, c4, s, l4)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		j = u
		k = i
		l = g
		n = q
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e < c5 {
		goto a2
	}
	N = c5
a3:
	if N <= 0 {
		goto s
	}
	c6 = N & 3
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 4 <= uint32(N) {
		goto a4
	}
	dd = c7
	de = ak
a5:
	df = 2
	a5 = h + cf + de<<(uint(df)%32)
	a6 = c8 + dd<<(uint(df)%32)
	dg = c6
a6:
	eT = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT
	dh = dg - 1
	if dh != 0 {
		a5 = a5 + c2
		a6 = a6 + 4
		dg = dh
		goto a6
	}
s:
	di = ak + 1
	if di != c1 {
		ak = di
		a3 = a3 + 4
		goto a1
	}
	goto aL
aU:
	L = e
	goto aV
aW:
	aX = 72
	D = h - r
	E = cQ
	cS = cP
	cT = cR
a7:
	eI = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D+72))) = eI
	cU = 4
	eJ = *(*int32)(unsafe.Add(a, uint32(E+cU)))
	*(*int32)(unsafe.Add(a, uint32(D+(b<<2+aX)))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(E+8)))
	*(*int32)(unsafe.Add(a, uint32(D+(b<<3+aX)))) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(D+(b*12+aX)))) = eL
	cV = int32(int64(int32(int64(int32(int64(int32(int64(b)+int64(cT)))+int64(b)))+int64(b))) + int64(b))
	aY = cS + cU
	if L&2147483644 != aY {
		D = D + b<<4
		E = E + 16
		cS = aY
		cT = cV
		goto a7
	}
	if cO == 0 {
		goto r
	}
	cW = aY
	cX = cV
	goto aX
aZ:
	c1 = c0
	goto a0
a2:
	N = e
	goto a3
a4:
	F = a3
	G = c8
	c9 = c7
	da = ak
a8:
	eP = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F+76))) = eP
	db = 4
	eQ = *(*int32)(unsafe.Add(a, uint32(G+db)))
	*(*int32)(unsafe.Add(a, uint32(F+(c2+a2)))) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(G+8)))
	*(*int32)(unsafe.Add(a, uint32(F+(b<<(uint(c3)%32)+a2)))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(F+(b*12+a2)))) = eS
	dc = int32(int64(int32(int64(int32(int64(int32(int64(b)+int64(da)))+int64(b)))+int64(b))) + int64(b))
	a4 = c9 + db
	if N&2147483644 != a4 {
		F = F + b<<4
		G = G + 16
		c9 = a4
		da = dc
		goto a8
	}
	if c6 == 0 {
		goto s
	}
	dd = a4
	de = dc
	goto a5
aN:
	eY = Fn14402(m, l0, c+28, s, l4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	j = base.B2i32(eY != 0)
	k = i
	l = g
	n = q
	goto b
C:
	Fn15844(m, bg, dD)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	Fn15841(m, dE, 8978462, 1141)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto D
E:
	dF = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if dF != 0 {
		goto a9
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dG = fa - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = dG
	bh = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(fb+dG<<2)))
	if uint32(bh) <= uint32(ap) {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aq = bh - ap
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = dH - aq
	bi = 1
	bj = (dH - bi) & 15
	if aq&bi == 0 {
		bk = aq
		bl = bj
		goto u
	}
	dI = 1
	dJ = aq - dI
	if bj != 0 {
		bk = dJ
		bl = bj - dI
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fd
	bk = dJ
	bl = 15
u:
	if bh == ap+bi {
		goto t
	}
	bm = bl
	dK = bk
ba:
	if bm == 0 {
		goto bb
	}
	bn = bm - 1
bc:
	if bn != 0 {
		goto bd
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fh
	dL = 15
be:
	dM = dK - 2
	if dM != 0 {
		bm = dL
		dK = dM
		goto ba
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = ap
	goto j
a9:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = dF - 1
	goto j
bb:
	fe = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ff
	bn = 15
	goto bc
bd:
	dL = bn - 1
	goto be
}
func Fn20269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, dH, b, o, bP, dI, bQ, aU, S, dJ, bR, dK, aV, dL, dM, bS int32
	var dN, dO, aW, dP, bT, dQ, bU, dR, bV, dS, D, dT, dU, dV, dW, bW int32
	var dX, dY, dZ, d0, d1, d2, E, an, d3, aX, bX, d4, d5, bY, d6, d7 int32
	var d8, bZ, d9, ea, eb, ec, aY, aZ, ed, b0, b1, ee, ef, eg, eh, ei int32
	var ej, ao, ek, b2, el, a0, em, ap, en, a1, b3, eo, ep, b4, eq, er int32
	var es, et, eu, c, ev, ew, b5, ex, a2, ey, a3, f, b6, ez, eA, z int32
	var b7, eB, eC, eD, eE, eF, eG, eH, a4, b8, eI, eJ, b9, F, eK, a5 int32
	var aq, eL, p, i, eM, eN, eO, T, U, a6, ar, eP, a7, a8, eQ, eR int32
	var ca, cb, G, a9, as, cc, eS, cd, ce, eT, eU, eV, cf, at, cg, ch int32
	var ba, bb, ci, eW, bc, cj, bd, u, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var ck, be, au, g, cl, e5, e6, e7, V, W, bf, av, e8, bg, bh, e9 int32
	var fa, cm, cn, H, bi, aw, co, fb, cp, cq, fc, fd, fe, cr, ax, cs int32
	var ct, bj, bk, cu, ff, bl, cv, bm, v, fg, fh, fi, fj, fk, fl, fm int32
	var fn, cw, fo, bn, h, cx, fp, fq, fr, X, Y, bo, ay, fs, bp, bq int32
	var ft, fu, cy, cz, I, br, az, cA, fv, cB, cC, fw, fx, fy, cD, aA int32
	var cE, cF, bs, bt, cG, fz, bu, cH, bv, w, fA, fB, fC, fD, fE, fF int32
	var fG, fH, cI, aB, q, J, x, Z, aC, cJ, cK, fI, bw, cL, bx, r int32
	var fJ, fK, cM, by, cN, bz, aa, ab, s, K, ac, A, cO, l, n, bA int32
	var cP, cQ, cR, aD, fL, cS, L, aE, bB, cT, fM, fN, fO, cU, fP, fQ int32
	var cV, cW, fR, fS, cX, cY, aF, fT, fU, cZ, c0, fV, aG, c1, ad, fW int32
	var aH, fX, fY, fZ, aI, c2, ae, f0, aJ, f1, f2, f3, N, af, f4, aK int32
	var f5, f6, f7, bC, c3, f8, c4, f9, ag, ga, aL, gb, gc, gd, ge, e int32
	var c5, B, c6, gf, c7, gg, O, ah, gh, gi, gj, gk, gl, gm, c8, gn int32
	var gp, gq, gr, gs, gt, aM, gu, gv, gw, c9, gx, gy, P, gz, gA, gB int32
	var gC, gD, gE, gF, gG, da, gH, gI, db, gJ, gK, gL, gM, gN, gO, gP int32
	var dc, gQ, gR, dd, gS, gT, de, gU, df, gV, gW, Q, aN, gX, bD, dg int32
	var gY, R, ai, gZ, g0, g1, g2, g3, g4, dh, g5, g6, g7, g8, g9, ha int32
	var aO, hb, aj, hc, hd, ak, C, he, hf, aP, di, dj, hg, hh, hi, hj int32
	var al, hk, hl, dk, hm, bE, dl, dm, hn, dn, do, dp, ho, hp, hq, dq int32
	var dr, aQ, bF, hr, bG, ds, hs, ht, dt, aR, hu, du, hv, dv, hw, hx int32
	var dw, hy, bH, hz, dx, hA, hB, hC, hD, hE, dy, dz, hF, bI, dA, hG int32
	var y, hH, hI, hJ, bJ, hK, hL, hM, dB, hN, aS, hO, bK, hP, dC, hQ int32
	var aT, hR, d int32
	var hS, hT, hU, hV, hW, hX, dD, hY, t, bL, dE, j, bM, dF, am, k int64
	var bN, dG, hZ, h0 int64
	bO = 0
	dH = m.G0
	b = dH - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bP&32 == bO {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	if bQ != 0 {
		goto F
	}
G:
	dK = bP & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dK)
H:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
I:
	if l3 == 0 {
		goto g
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if 0 <= dM {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 82672
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8645452
	bS = 11
	Fn19851(m, bS, 9005116, b+112)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	d = bS
b:
	m.G0 = b + 192
	return d
g:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 3 <= uint32(dO) {
		goto J
	}
K:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if bT == 0 {
		goto L
	}
	if l3|l2&2 != 0 {
		goto M
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if b0 != 0 {
		goto N
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)))
	hX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ei = Fn20296(m, l0, eh, hX, int32(uint32(l2)>>3)&1, b+176)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ao = ei
O:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ao
	if ao != 0 {
		d = ao
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+176))
	b2 = ek
P:
	if b2 != 0 {
		goto e
	}
	Fn20012(m, l0)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	hY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dD != hY {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	a0 = base.I32_wrap_i64(dD)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = em
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	en = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if uint32(a1+b3) <= uint32(en) {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 82591
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8645452
	b4 = 11
	Fn19851(m, b4, 9005116, b+96)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	d = b4
	goto b
r:
	aV = Fn19968(m, S, aU, l0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aV
	if aV != 0 {
		d = aV
		goto b
	}
	goto I
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	S = bQ
S:
	if l0 != S {
		goto T
	}
U:
	bR = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if bR != 0 {
		S = bR
		goto S
	}
	if l0 == 0 {
		goto H
	}
	goto G
T:
	if aU == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if dJ == aU {
		goto r
	}
	goto U
a:
	return 0
J:
	aW = Fn20272(m, l0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	if aW&-17 != 0 {
		d = aW
		goto b
	}
	goto K
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ev < 0 {
		goto V
	}
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if 128 <= uint32(l2) {
		goto X
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eK != 0 {
		goto Y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bn = base.I32_wrap_i64(am)
	if uint32(bn) <= 127 {
		goto Z
	}
	h = F + f
	k = base.I64_extend32_s(am)
	if uint64(k) <= 127 {
		goto aa
	}
	if uint64(k) <= 16383 {
		goto ab
	}
	if uint64(k) <= 72057594037927935 {
		goto ac
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(k)
	bv = base.I32_wrap_i64(k)
	w = 128
	fA = int32(uint32(bv)>>8) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(fA)
	fB = int32(uint32(bv)>>15) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(fB)
	fC = int32(uint32(bv)>>22) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(fC)
	fD = base.I32_wrap_i64(int64(uint64(k)>>29)) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(fD)
	fE = base.I32_wrap_i64(int64(uint64(k)>>36)) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(fE)
	fF = base.I32_wrap_i64(int64(uint64(k)>>43)) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(fF)
	fG = base.I32_wrap_i64(int64(uint64(k)>>50)) | w
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(fG)
	fH = base.I32_wrap_i64(int64(uint64(k)>>57)) | w
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fH)
	cI = 9
ad:
	aB = cI & 255
h:
	q = bn
	J = aB + F
	x = bn
	Z = fo
i:
	aC = J + f
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if q <= cJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fJ = *(*int32)(unsafe.Add(a, uint32(r)+40))
	fK = base.I32_rem_u_s(q-bx, fJ-4)
	cM = bx + fK
	if cJ < cM {
		goto af
	}
	by = cM
ag:
	cN = by + J
	bz = cN + 4
	aa = q
	ab = by
	s = x
	K = aC
	ac = Z
	A = bO
	cO = f + cN
s:
	if aa < ab {
		goto ah
	}
	l = ab
ai:
	if l <= s {
		goto aj
	}
	if 0 < s {
		goto ak
	}
	if l == 0 {
		n = l
		goto f
	}
	base.MemoryFill(m, K, int32(0), l)
	n = l
f:
	bA = aa - n
	if 0 < bA {
		goto al
	}
	if A == 0 {
		e = bz
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A)+72))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+28)))
	if ga&32 == 0 {
		goto am
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(aL)+144))
	*(*int32)(unsafe.Add(a, uint32(aL)+144)) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(aL)+128))
	*(*int32)(unsafe.Add(a, uint32(aL)+128)) = gc - 1
	e = bz
c:
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(c5)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if c6 == c5 {
		goto an
	}
	if 0 <= c6 {
		Q = B
		goto j
	}
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if gU == 0 {
		Q = B
		goto j
	}
	df = B + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(df)
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	gW = gV & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(gW)
	Q = df & 65535
j:
	aN = e + 2
	gX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gX < aN {
		goto ao
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(R)+20))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+28)))
	if gZ&4 == 0 {
		goto t
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	g1 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if uint32(g0) < uint32(g1) {
		goto t
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	if g2 == 0 {
		goto ap
	}
	g3 = Fn19946(m, R)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	aO = g3
u:
	if aO != 0 {
		y = aO
		goto d
	}
ap:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	ak = hc + hd<<1
	C = hb + aj
	he = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	aP = he<<8 | hf
	if uint32(aP) < uint32(ak) {
		goto aq
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+40))
	if hj < aP {
		bI = 75077
		goto k
	}
	al = aP
ar:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if hk == 0 {
		goto as
	}
	if uint32(al) < uint32(ak+2) {
		goto l
	}
at:
	dk = Fn20302(m, c, e, b+136)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if dk != 0 {
		goto au
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dl != 0 {
		y = dl
		goto d
	}
l:
	if al < aN+ak {
		goto av
	}
	dr = al
aw:
	aQ = dr - e
	bF = 8
	hr = aQ<<(uint(bF)%32) | int32(uint32(aQ&65280)>>(uint(bF)%32))
	*(*uint16)(unsafe.Add(a, uint32(C)+5)) = uint16(hr)
	bG = aQ
	ds = int32(uint32(aQ) >> (uint(bF) % 32))
ax:
	hs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hs - aN&65535
	if e != 0 {
		goto ay
	}
az:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dt = 1
	aR = ht + Q<<(uint(dt)%32)
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	du = (hu - Q) << (uint(dt) % 32)
	if du != 0 {
		goto aA
	}
aB:
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(ds)
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dv = 1
	hw = hv + dv
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(hw)
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	dw = aj + hx
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+4)))
	bH = hy + dv
	*(*uint8)(unsafe.Add(a, uint32(dw)+4)) = uint8(bH)
	if bH != bH&255 {
		goto aC
	}
aD:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+17)))
	if hD == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	Fn20220(m, c, c, f, b+136)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dy != 0 {
		y = dy
		goto d
	}
v:
	y = 0
d:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if hH == 0 {
		d = y
		goto b
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	hJ = hI & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(hJ)
	bJ = Fn20304(m, l0)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	hL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hL)
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(hM)+12)) = uint8(dB)
	if l2&2 == dB {
		d = bJ
		goto b
	}
	if bJ != 0 {
		d = bJ
		goto b
	}
	Fn20213(m, l0)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	aS = 0
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if hO == aS {
		aT = aS
		goto m
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bK = Fn19863(m, hZ)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bK
	if bK == 0 {
		goto aE
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dC == 0 {
		aT = aS
		goto m
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, bK, hQ, dC)
	aT = aS
m:
	hR = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hR)
	h0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = h0
	d = aT
	goto b
L:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+11)))
	if dQ == 0 {
		goto w
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+11)) = uint8(bU)
	dR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if bV == bU {
		goto w
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = bV
aF:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if dT&16 == 0 {
		goto n
	}
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+11)) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(D)+64))
	if dV != dS {
		goto n
	}
	hT = *(*int64)(unsafe.Add(a, uint32(D)+32))
	if hT != hS {
		goto n
	}
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(dW)
n:
	bW = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if bW != 0 {
		D = bW
		goto aF
	}
w:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dX&2 == 0 {
		goto x
	}
	hU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hV = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if hU != hV {
		goto x
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	if dY == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if dZ != d0+d1 {
		goto e
	}
	d2 = m.G0
	E = d2 - 16
	m.G0 = E
	an = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d3 = *(*int32)(unsafe.Add(a, uint32(an)+60))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if uint32(aX+bX) <= uint32(d3) {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 82591
	*(*int32)(unsafe.Add(a, uint32(E))) = 8645452
	bY = 11
	Fn19851(m, bY, 9005116, E)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aY = bY
y:
	m.G0 = E + 16
	d = aY
	goto b
x:
	if l3 != 0 {
		goto e
	}
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aZ = Fn20282(m, l0, hW, int32(uint32(l2)>>3)&1, b+176)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	if aZ != 0 {
		d = aZ
		goto b
	}
	goto e
aI:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bZ = d7 + d8
	if bX == bZ {
		goto aJ
	}
	eb = Fn20298(m, l0, l1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	aY = eb
	goto y
aG:
	d4 = *(*int32)(unsafe.Add(a, uint32(an)+56))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(an)+18)))
	if uint32(d4+d5) <= uint32(aX) {
		goto aI
	}
	goto aH
aJ:
	d9 = Fn20297(m, an, aX, l1, 0, bZ)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	aY = d9
	goto y
M:
	b2 = l3
	goto P
N:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+162)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(b)+158)) = uint8(b1)
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(b0)
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ee
	ef = Fn20266(m, l0, b+136, b+176)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ao = ef
	goto O
aK:
	if a0 == b3 {
		goto aL
	}
	et = Fn20298(m, l0, b+136)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	d = et
	goto b
Q:
	eo = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+18)))
	if uint32(eo+ep) <= uint32(a1) {
		goto aK
	}
	goto R
aL:
	er = Fn20297(m, ap, a1, b+136, 0, a0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	d = er
	goto b
V:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 <= uint32(ew) {
		goto aM
	}
	a2 = Fn20299(m, c)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	if a2 != 0 {
		d = a2
		goto b
	}
	goto W
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 82795
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	b5 = 11
	Fn19851(m, b5, 9005116, b)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	d = b5
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(a3)+88))
	if b6 <= 3 {
		goto aN
	}
	z = b6
	b7 = a3
aO:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+17)))
	if eB == 0 {
		e = z
		goto c
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if uint32(z) <= uint32(eC) {
		e = z
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[eD].(func(*base.Module, int32, int32, int32))(m, c, f, b+136)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if eF == eG {
		e = z
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(z+f-4)))
	b8 = 8
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn20218(m, eH, int32(uint32((a4^base.I32_rotr(a4, int32(16)))&-16711936)>>(uint(b8)%32))^base.I32_rotr(a4, b8), 3, eI, b+180)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b9 == 0 {
		e = z
		goto c
	}
	d = b9
	goto b
aN:
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	z = 4
	b7 = eA
	goto aO
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = aq + eL
	if uint32(p) <= 127 {
		goto aP
	}
	i = F + f
	if uint32(p) <= 16383 {
		goto aQ
	}
	t = base.I64_extend_i32_s(p)
	if uint64(t) <= 72057594037927935 {
		goto aR
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(t)
	bd = base.I32_wrap_i64(t)
	u = 128
	eX = int32(uint32(bd)>>8) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(eX)
	eY = int32(uint32(bd)>>15) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(eY)
	eZ = int32(uint32(bd)>>22) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(eZ)
	e0 = base.I32_wrap_i64(int64(uint64(t)>>29)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(e0)
	e1 = base.I32_wrap_i64(int64(uint64(t)>>36)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(e1)
	e2 = base.I32_wrap_i64(int64(uint64(t)>>43)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(e2)
	e3 = base.I32_wrap_i64(int64(uint64(t)>>50)) | u
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(e3)
	e4 = base.I32_wrap_i64(int64(uint64(t)>>57)) | u
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e4)
	ck = 9
aS:
	be = ck & 255
z:
	au = be + F
	g = f + au
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(j) <= 127 {
		goto aT
	}
	if uint64(j) <= 16383 {
		goto aU
	}
	if uint64(j) <= 72057594037927935 {
		goto aV
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(j)
	bm = base.I32_wrap_i64(j)
	v = 128
	fg = int32(uint32(bm)>>8) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(fg)
	fh = int32(uint32(bm)>>15) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(fh)
	fi = int32(uint32(bm)>>22) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(fi)
	fj = base.I32_wrap_i64(int64(uint64(j)>>29)) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(fj)
	fk = base.I32_wrap_i64(int64(uint64(j)>>36)) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(fk)
	fl = base.I32_wrap_i64(int64(uint64(j)>>43)) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(fl)
	fm = base.I32_wrap_i64(int64(uint64(j)>>50)) | v
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(fm)
	fn = base.I32_wrap_i64(int64(uint64(j)>>57)) | v
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fn)
	cw = 9
aW:
	q = p
	J = cw + au
	x = aq
	Z = a5
	goto i
aP:
	*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(p)
	be = 1
	goto z
aQ:
	eM = p & 127
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(eM)
	eN = int32(uint32(p)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(eN)
	be = 2
	goto z
aR:
	eO = m.G0
	T = eO - 16
	bL = t
	U = 1
	a6 = T + 3
	ar = 0
aX:
	eP = base.I32_wrap_i64(bL) | 128
	*(*uint8)(unsafe.Add(a, uint32(ar+(T+6)))) = uint8(eP)
	a7 = 1
	a8 = ar + a7
	dE = int64(uint64(bL) >> 7)
	if dE != 0 {
		bL = dE
		U = U + a7
		a6 = a6 + a7
		ar = a8
		goto aX
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+6)))
	eR = eQ & 127
	*(*uint8)(unsafe.Add(a, uint32(T)+6)) = uint8(eR)
	ca = U & 3
	cb = 0
	if 4 <= uint32(U) {
		goto aY
	}
	cg = ar
	ch = cb
aZ:
	ba = i + ch
	bb = T + 6 + cg
	ci = ca
a0:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(eW)
	bc = 1
	cj = ci - bc
	if cj != 0 {
		ba = ba + bc
		bb = bb - bc
		ci = cj
		goto a0
	}
a1:
	ck = a8
	goto aS
aY:
	G = a6
	a9 = cb
a2:
	as = i + a9
	cc = 3
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(G+cc))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(eS)
	cd = 1
	ce = 2
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(G+ce))))
	*(*uint8)(unsafe.Add(a, uint32(as+cd))) = uint8(eT)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(G+cd))))
	*(*uint8)(unsafe.Add(a, uint32(as+ce))) = uint8(eU)
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(as+cc))) = uint8(eV)
	cf = 4
	at = a9 + cf
	if U&-4 != at {
		G = G - cf
		a9 = at
		goto a2
	}
	if ca == 0 {
		goto a1
	}
	cg = at ^ -1 + a8
	ch = at
	goto aZ
aT:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	q = p
	J = au + 1
	x = aq
	Z = a5
	goto i
aU:
	cl = base.I32_wrap_i64(j)
	e5 = cl & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(e5)
	e6 = int32(uint32(cl)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e6)
	q = p
	J = au + 2
	x = aq
	Z = a5
	goto i
aV:
	e7 = m.G0
	V = e7 - 16
	bM = j
	W = 1
	bf = V + 3
	av = 0
a3:
	e8 = base.I32_wrap_i64(bM) | 128
	*(*uint8)(unsafe.Add(a, uint32(av+(V+6)))) = uint8(e8)
	bg = 1
	bh = av + bg
	dF = int64(uint64(bM) >> 7)
	if dF != 0 {
		bM = dF
		W = W + bg
		bf = bf + bg
		av = bh
		goto a3
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+6)))
	fa = e9 & 127
	*(*uint8)(unsafe.Add(a, uint32(V)+6)) = uint8(fa)
	cm = W & 3
	cn = 0
	if 4 <= uint32(W) {
		goto a4
	}
	cs = av
	ct = cn
a5:
	bj = g + ct
	bk = V + 6 + cs
	cu = cm
a6:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(ff)
	bl = 1
	cv = cu - bl
	if cv != 0 {
		bj = bj + bl
		bk = bk - bl
		cu = cv
		goto a6
	}
a7:
	cw = bh
	goto aW
a4:
	H = bf
	bi = cn
a8:
	aw = g + bi
	co = 3
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(H+co))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(fb)
	cp = 1
	cq = 2
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(H+cq))))
	*(*uint8)(unsafe.Add(a, uint32(aw+cp))) = uint8(fc)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(H+cp))))
	*(*uint8)(unsafe.Add(a, uint32(aw+cq))) = uint8(fd)
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aw+co))) = uint8(fe)
	cr = 4
	ax = bi + cr
	if W&-4 != ax {
		H = H - cr
		bi = ax
		goto a8
	}
	if cm == 0 {
		goto a7
	}
	cs = ax ^ -1 + bh
	ct = ax
	goto a5
Z:
	*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(am)
	aB = 1
	goto h
aa:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(am)
	aB = 1
	goto h
ab:
	cx = base.I32_wrap_i64(am)
	fp = cx & 127
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(fp)
	fq = int32(uint32(cx)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fq)
	aB = 2
	goto h
ac:
	fr = m.G0
	X = fr - 16
	bN = k
	Y = 1
	bo = X + 3
	ay = 0
a9:
	fs = base.I32_wrap_i64(bN) | 128
	*(*uint8)(unsafe.Add(a, uint32(ay+(X+6)))) = uint8(fs)
	bp = 1
	bq = ay + bp
	dG = int64(uint64(bN) >> 7)
	if dG != 0 {
		bN = dG
		Y = Y + bp
		bo = bo + bp
		ay = bq
		goto a9
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(X)+6)))
	fu = ft & 127
	*(*uint8)(unsafe.Add(a, uint32(X)+6)) = uint8(fu)
	cy = Y & 3
	cz = 0
	if 4 <= uint32(Y) {
		goto ba
	}
	cE = ay
	cF = cz
bb:
	bs = h + cF
	bt = X + 6 + cE
	cG = cy
bc:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(fz)
	bu = 1
	cH = cG - bu
	if cH != 0 {
		bs = bs + bu
		bt = bt - bu
		cG = cH
		goto bc
	}
bd:
	cI = bq
	goto ad
ba:
	I = bo
	br = cz
be:
	az = h + br
	cA = 3
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(I+cA))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(fv)
	cB = 1
	cC = 2
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(I+cC))))
	*(*uint8)(unsafe.Add(a, uint32(az+cB))) = uint8(fw)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(I+cB))))
	*(*uint8)(unsafe.Add(a, uint32(az+cC))) = uint8(fx)
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(az+cA))) = uint8(fy)
	cD = 4
	aA = br + cD
	if Y&-4 != aA {
		I = I - cD
		br = aA
		goto be
	}
	if cy == 0 {
		goto bd
	}
	cE = aA ^ -1 + bq
	cF = aA
	goto bb
ae:
	cK = q + J
	if cK <= 3 {
		goto bf
	}
	bw = cK
bg:
	if x != 0 {
		goto bh
	}
bi:
	cL = q - x
	if cL == 0 {
		e = bw
		goto c
	}
	base.MemoryFill(m, x+aC, int32(0), cL)
	e = bw
	goto c
bf:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aC))) = uint8(fI)
	bw = 4
	goto bg
bh:
	base.MemoryCopy(m, aC, Z, x)
	goto bi
af:
	by = bx
	goto ag
am:
	Fn19910(m, ag)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	e = bz
	goto c
bj:
	Fn19910(m, af)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	d = N
	goto b
ah:
	l = aa
	goto ai
aj:
	if l == 0 {
		n = l
		goto f
	}
	base.MemoryCopy(m, K, ac, l)
	n = l
	goto f
ak:
	if s == 0 {
		n = s
		goto f
	}
	base.MemoryCopy(m, K, ac, s)
	n = s
	goto f
al:
	cP = s - n
	cQ = n + ac
	cR = ab - n
	if cR != 0 {
		aa = bA
		ab = cR
		s = cP
		K = n + K
		ac = cQ
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if fL != 0 {
		goto bk
	}
	cY = aD
bl:
	aF = Fn20209(m, r, b+184, b+188, cY, 0)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if fU == 0 {
		goto A
	}
	if aF != 0 {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aD != 0 {
		goto bm
	}
	c0 = 3
bn:
	Fn20218(m, r, cZ, c0, aD, b+136)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == 0 {
		aI = cZ
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c1 == 0 {
		N = aG
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+28)))
	if fW&32 == 0 {
		goto bo
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(aH)+144))
	*(*int32)(unsafe.Add(a, uint32(aH)+144)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	*(*int32)(unsafe.Add(a, uint32(aH)+128)) = fY - 1
	N = aG
o:
	if A == 0 {
		d = N
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+72))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+28)))
	if f4&32 == 0 {
		goto bj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(af)+20))
	f5 = *(*int32)(unsafe.Add(a, uint32(aK)+144))
	*(*int32)(unsafe.Add(a, uint32(aK)+144)) = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	*(*int32)(unsafe.Add(a, uint32(aK)+128)) = f6 - 1
	d = N
	goto b
bk:
	cS = *(*int32)(unsafe.Add(a, _consts[95]))
	L = aD
C:
	aE = L + 1
	if 2 <= uint32(aE) {
		goto bp
	}
	cW = 0
bq:
	if cW == aE {
		L = aE
		goto C
	}
	fR = *(*int32)(unsafe.Add(a, uint32(r)+36))
	fS = base.I32_div_u_s(cS, fR)
	if L == fS {
		L = aE
		goto C
	}
	cX = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cX
	cY = cX
	goto bl
bp:
	bB = 1
	cT = L - bB
	fM = *(*int32)(unsafe.Add(a, uint32(r)+40))
	fN = base.I32_div_u_s(fM, int32(5))
	fO = base.I32_rem_u_s(cT, fN+bB)
	cU = cT - fO
	fP = *(*int32)(unsafe.Add(a, uint32(r)+36))
	fQ = base.I32_div_u_s(cS, fP)
	if cU+bB == fQ {
		goto br
	}
	cV = 2
bs:
	cW = cV + cU
	goto bq
br:
	cV = 3
	goto bs
p:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	c3 = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	c4 = 4
	f9 = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	aa = bA
	ab = f8 - c4
	s = cP
	K = f9 + c4
	ac = cQ
	A = bC
	cO = c3
	goto s
bt:
	Fn19910(m, ae)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto p
bo:
	Fn19910(m, ad)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	N = aG
	goto o
B:
	c2 = 8
	*(*int32)(unsafe.Add(a, uint32(cO))) = int32(uint32((aI^base.I32_rotr(aI, int32(16)))&-16711936)>>(uint(c2)%32)) ^ base.I32_rotr(aI, c2)
	if A == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)+72))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+28)))
	if f0&32 == 0 {
		goto bt
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(aJ)+144))
	*(*int32)(unsafe.Add(a, uint32(aJ)+144)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	*(*int32)(unsafe.Add(a, uint32(aJ)+128)) = f2 - 1
	goto p
A:
	if aF != 0 {
		N = aF
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aI = fZ
	goto B
bm:
	c0 = 4
	goto bn
an:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(gf) <= uint32(B) {
		goto bu
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(O)+28)))
	if gh&4 == 0 {
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if uint32(gi) < uint32(gj) {
		goto D
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ah)+104))
	if gk == 0 {
		goto bv
	}
	gl = Fn19946(m, O)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	aM = gl
E:
	if aM != 0 {
		d = aM
		goto b
	}
bv:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	c9 = gw + B<<1
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+1)))
	P = gu + gv&(gx<<8|gy)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gz == 0 {
		goto bw
	}
bx:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[gB].(func(*base.Module, int32, int32, int32))(m, c, P, b+136)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if gD != gE {
		goto by
	}
	da = 0
bz:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	gI = gH & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = da
	db = int32(*(*uint16)(unsafe.Add(a, uint32(b)+154)))
	if e != db {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	if gJ != gK {
		goto q
	}
	gL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+17)))
	if gM != 0 {
		goto bA
	}
bB:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if uint32(P) < uint32(gO+gP+10) {
		goto bC
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(gR) < uint32(P+e) {
		goto bD
	}
	if e != 0 {
		goto bE
	}
bF:
	d = 0
	goto b
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 82837
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8645452
	c7 = 11
	Fn19851(m, c7, 9005116, b+80)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	d = c7
	goto b
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	if c8 != 0 {
		d = c8
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ah)+156))
	gp = *(*int32)(unsafe.Add(a, uint32(ah)+168))
	if uint32(gp) < uint32(gn) {
		goto bG
	}
	gs = Fn19948(m, O)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	aM = gs
	goto E
bG:
	gq = Fn19947(m, O)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aM = gq
	goto E
bw:
	gA = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(f))) = gA
	goto bx
by:
	gF = Fn20300(m, c, P, b+136)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	da = gF
	goto bz
q:
	Fn20301(m, c, B, db, b+180)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if de == 0 {
		Q = B
		goto j
	}
	d = de
	goto b
bA:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if uint32(gN) <= uint32(e) {
		goto q
	}
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 82864
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	dc = 11
	Fn19851(m, dc, 9005116, b+16)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	d = dc
	goto b
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 82867
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	dd = 11
	Fn19851(m, dd, 9005116, b+32)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	d = dd
	goto b
bE:
	base.MemoryCopy(m, P, f, e)
	goto bF
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8645452
	dA = 11
	Fn19851(m, dA, 9005116, b - -64)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	y = dA
	goto d
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 75094
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8645452
	dz = 11
	Fn19851(m, dz, 9005116, b+48)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	y = dz
	goto d
ao:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	dg = 1
	gY = bD + dg
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(gY)
	*(*int32)(unsafe.Add(a, uint32(c+bD<<2)+36)) = f
	*(*uint16)(unsafe.Add(a, uint32(c+bD<<(uint(dg)%32))+28)) = uint16(Q)
	goto v
t:
	dh = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if dh != 0 {
		y = dh
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	g6 = *(*int32)(unsafe.Add(a, uint32(ai)+168))
	if uint32(g6) < uint32(g5) {
		goto bI
	}
	g9 = Fn19948(m, R)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	aO = g9
	goto u
bI:
	g7 = Fn19947(m, R)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	aO = g7
	goto u
aq:
	di = 75074
	if aP != 0 {
		bI = di
		goto k
	}
	dj = 65536
	hg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+40))
	if hh == dj {
		al = dj
		goto ar
	}
	bI = di
	goto k
as:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if hl == 0 {
		goto l
	}
	if uint32(ak+2) <= uint32(al) {
		goto at
	}
	goto l
au:
	bE = dk - aj
	if bE <= ak {
		goto bH
	}
	bG = bE
	ds = int32(uint32(bE) >> 8)
	goto ax
av:
	dm = 4
	hn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dn = hn - aN
	if dm <= dn {
		goto bJ
	}
	do = dn
bK:
	dp = Fn20303(m, c, do)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if dp != 0 {
		y = dp
		goto d
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	dq = 1
	dr = (hp|hq<<8-dq)&65535 + dq
	goto aw
bJ:
	do = dm
	goto bK
ay:
	base.MemoryCopy(m, bG+aj, f, e)
	goto az
aA:
	base.MemoryCopy(m, aR+2, aR, du)
	goto aB
aC:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	dx = aj + hz
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+3)))
	hB = hA + 1
	*(*uint8)(unsafe.Add(a, uint32(dx)+3)) = uint8(hB)
	goto aD
aE:
	aT = 7
	goto m
}
func Fn20714(m *base.Module, l0 int32, l1 int32) {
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
	af = Fn19876(m, ft, base.I64_extend_i32_s((V+L*(cV+32))<<1))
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
	gn = Fn20736(m, b, gk, w, 128, eP&65535, gm, l+8)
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
	gI = Fn20736(m, b, y, w, 0, eX, gH, l+8)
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
	Fn19917(m, a3, 8644720, 0)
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
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(u-v)+uint32(_consts[96]))))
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
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(A-X)+uint32(_consts[96]))))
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
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cu)&7<<1)+uint32(_consts[97]))))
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
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(e9)&7<<1)+uint32(_consts[97]))))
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
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(Z-Y)+uint32(_consts[96]))))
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
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(v-u)+uint32(_consts[96]))))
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
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(X-A)+uint32(_consts[96]))))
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
	fN = Fn20736(m, W, fL, G, fM, dA, i, au+8)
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
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cz)&7<<1)+uint32(_consts[97]))))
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
		fW = int32(*(*uint8)(unsafe.Add(a, uint32(Y-Z)+uint32(_consts[96]))))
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
	gx = Fn20736(m, b, r, w, 2048, eS, eT, l+8)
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
	gW = *(*int32)(unsafe.Add(a, _consts[98]))
	if gW != 0 {
		goto bH
	}
bI:
	g4 = *(*int32)(unsafe.Add(a, _consts[99]))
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
	Fn19856(m, D, q)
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
	gX = *(*int32)(unsafe.Add(a, _consts[100]))
	gY = m.T0[gX].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto b
	}
	g0 = 25702016
	g1 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = g1 - gY
	g2 = 25702052
	g3 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = g3 - 1
	goto bI
w:
	he = *(*int32)(unsafe.Add(a, _consts[98]))
	if he != 0 {
		goto bJ
	}
bK:
	hm = *(*int32)(unsafe.Add(a, _consts[99]))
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
	Fn19856(m, E, s)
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
	hf = *(*int32)(unsafe.Add(a, _consts[100]))
	hg = m.T0[hf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
	hi = 25702016
	hj = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = hj - hg
	hk = 25702052
	hl = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = hl - 1
	goto bK
}
func Fn20991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bv = Fn19861(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		w = x
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, _consts[98]))
	if bx != 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, _consts[103]))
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
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[104]))))
	if bQ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	Fn21061(m, c+60, 9273173, c+48)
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
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[105]))))
	aB = i + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[106]))))
	if i != bW {
		goto L
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[107]))))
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
	Fn21061(m, bd, 9273298, c+32)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bd
	Fn21062(m, i, c+88)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[98]))
	if d6 != 0 {
		goto T
	}
U:
	ee = *(*int32)(unsafe.Add(a, _consts[99]))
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
	eB = Fn19861(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB != 0 {
		goto h
	}
	eD = *(*int32)(unsafe.Add(a, _consts[98]))
	if eD != 0 {
		goto X
	}
	eR = *(*int32)(unsafe.Add(a, _consts[103]))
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
	e9 = *(*int32)(unsafe.Add(a, _consts[98]))
	if e9 != 0 {
		goto ac
	}
ad:
	fh = *(*int32)(unsafe.Add(a, _consts[99]))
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
	by = *(*int32)(unsafe.Add(a, _consts[108]))
	am = m.T0[by].(func(*base.Module, int32) int32)(m, 1216)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(bA) <= 1215 {
		goto ae
	}
af:
	bm = *(*int64)(unsafe.Add(a, _consts[110]))
	if bm <= 0 {
		goto i
	}
	bn = base.I64_extend_i32_s(am)
	bo = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	if bm-bn <= bo {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 0
i:
	bB = *(*int32)(unsafe.Add(a, _consts[103]))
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
	bD = *(*int32)(unsafe.Add(a, _consts[100]))
	bE = m.T0[bD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[101]))
	N = bE + bG
	*(*int32)(unsafe.Add(a, _consts[101])) = N
	bH = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(bH) < uint32(N) {
		goto ah
	}
ai:
	bI = 25702052
	bJ = *(*int32)(unsafe.Add(a, _consts[102]))
	O = bJ + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = O
	bK = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(O) <= uint32(bK) {
		d = y
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = O
	d = y
	goto k
ae:
	*(*int32)(unsafe.Add(a, _consts[109])) = 1216
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[111])) = 1
	bp = *(*int64)(unsafe.Add(a, _consts[114]))
	if bp == 0 {
		goto i
	}
	if bo < bp-bn {
		goto i
	}
	w = x
	goto e
ah:
	*(*int32)(unsafe.Add(a, _consts[112])) = N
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
	Fn21061(m, c+60, 8756428, as)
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
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[104]))))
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
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[115]))))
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
	dS = int32(*(*int8)(unsafe.Add(a, uint32(U)+uint32(_consts[116]))))
	a6 = 12
	ac = b + dS*a6
	ad = ac + a6
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(ac+13))) = uint8(a7)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dU = int32(*(*int8)(unsafe.Add(a, uint32(dT)+uint32(_consts[118]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+dU)+uint32(_consts[107]))))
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
	Fn21061(m, T, 8424161, 0)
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
	Fn21062(m, b1, A+4)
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
	dQ = Fn21068(m, e, 0, a5, dP)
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
	dN = Fn21068(m, e, dL, b-8, dM)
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
	dJ = Fn21067(m, e, dH, dI)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dJ
	goto b
aT:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = Fn21067(m, e, 0, dE)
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
	Fn21061(m, e, 9273298, c+16)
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
	dx = Fn21067(m, e, X, Y)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b-8))) = dx
	goto b
aQ:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ds = Fn21067(m, e, 0, dr)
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
	aS = Fn21065(m, e, 9, aR, aR, da)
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
	Fn21066(m, e, aS, W, c+88)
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
	c8 = Fn21065(m, e, 9, aQ, aQ, c7)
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
	c5 = Fn21065(m, e, 2, h, j, 0)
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
	Fn21066(m, e, cx, V, c+88)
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
	cv = Fn21065(m, e, 3, ct, cu, 0)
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
	cr = Fn21065(m, e, 1, cp, cq, 0)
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
	cn = Fn21065(m, e, 2, cl, cm, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cn
	goto b
aH:
	cj = Fn21064(m, e, 0, b+4)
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
	ch = Fn21064(m, e, cg, b+4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ch
	goto b
aF:
	aD = b - 8
	aE = Fn21064(m, e, 0, b+4)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	ce = Fn21063(m, e, aE)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ce
	goto b
aE:
	cb = Fn21064(m, e, 0, b+4)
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
	b8 = Fn21063(m, e, b7)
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
	Fn21061(m, e, 9237335, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	B = V
	goto bn
bo:
	cD = *(*int32)(unsafe.Add(a, _consts[98]))
	if cD != 0 {
		goto bq
	}
br:
	cL = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[cL].(func(*base.Module, int32))(m, B)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto bp
bq:
	cE = *(*int32)(unsafe.Add(a, _consts[100]))
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = 25702016
	cI = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = cI - cF
	cJ = 25702052
	cK = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = cK - 1
	goto br
bh:
	Fn21000(m, h)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn21000(m, j)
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
	Fn21000(m, j)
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
	Fn21000(m, C)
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
	Fn21061(m, e, 9237335, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	D = W
	goto be
bf:
	dh = *(*int32)(unsafe.Add(a, _consts[98]))
	if dh != 0 {
		goto bw
	}
bx:
	dp = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[dp].(func(*base.Module, int32))(m, D)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bg
bw:
	di = *(*int32)(unsafe.Add(a, _consts[100]))
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = 25702016
	dm = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = dm - dj
	dn = 25702052
	do = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = do - 1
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
	Fn21061(m, e, 9273212, c)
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
	Fn21061(m, ba, 8424161, 0)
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
	Fn21062(m, dX, H+4)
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
	Fn21062(m, bh, I+4)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = d5
	goto bG
T:
	d7 = *(*int32)(unsafe.Add(a, _consts[100]))
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = 25702016
	eb = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = eb - d8
	ec = 25702052
	ed = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = ed - 1
	goto U
g:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Fn21000(m, eW)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto p
V:
	ei = Fn19861(m)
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
	Fn21066(m, c+60, el, p, c+88)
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
	eq = *(*int32)(unsafe.Add(a, _consts[98]))
	if eq != 0 {
		goto bN
	}
bO:
	ey = *(*int32)(unsafe.Add(a, _consts[99]))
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
	p = Fn19863(m, 8)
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
	Fn21061(m, c+60, 9237335, 0)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	af = p
	goto bM
bN:
	er = *(*int32)(unsafe.Add(a, _consts[100]))
	es = m.T0[er].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = 25702016
	ev = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = ev - es
	ew = 25702052
	ex = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = ex - 1
	goto bO
o:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 7
	eU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Fn21000(m, eU)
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
	eE = *(*int32)(unsafe.Add(a, _consts[108]))
	bk = m.T0[eE].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(eG) <= 23 {
		goto bP
	}
bQ:
	bq = *(*int64)(unsafe.Add(a, _consts[110]))
	if bq <= 0 {
		goto j
	}
	br = base.I64_extend_i32_s(bk)
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	if bq-br <= bs {
		goto bR
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 0
j:
	eH = *(*int32)(unsafe.Add(a, _consts[103]))
	J = m.T0[eH].(func(*base.Module, int32) int32)(m, bk)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if J == 0 {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[100]))
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, _consts[101]))
	ag = eK + eM
	*(*int32)(unsafe.Add(a, _consts[101])) = ag
	eN = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(eN) < uint32(ag) {
		goto bS
	}
bT:
	eO = 25702052
	eP = *(*int32)(unsafe.Add(a, _consts[102]))
	ah = eP + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = ah
	eQ = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(eQ) < uint32(ah) {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	q = J
	goto Y
bP:
	*(*int32)(unsafe.Add(a, _consts[109])) = 24
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[111])) = 1
	bt = *(*int64)(unsafe.Add(a, _consts[114]))
	if bt == 0 {
		goto j
	}
	if bs < bt-br {
		goto j
	}
	goto h
bS:
	*(*int32)(unsafe.Add(a, _consts[112])) = ag
	goto bT
bU:
	*(*int32)(unsafe.Add(a, _consts[113])) = ah
	goto bV
Z:
	eY = *(*int32)(unsafe.Add(a, _consts[98]))
	if eY != 0 {
		goto bW
	}
bX:
	e6 = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[e6].(func(*base.Module, int32))(m, ak)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto aa
bW:
	eZ = *(*int32)(unsafe.Add(a, _consts[100]))
	e0 = m.T0[eZ].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = 25702016
	e3 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = e3 - e0
	e4 = 25702052
	e5 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = e5 - 1
	goto bX
ab:
	*(*int32)(unsafe.Add(a, uint32(l5))) = K
	goto q
ac:
	fa = *(*int32)(unsafe.Add(a, _consts[100]))
	fb = m.T0[fa].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = 25702016
	fe = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = fe - fb
	ff = 25702052
	fg = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = fg - 1
	goto ad
}
func Fn21217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var hy, b, dA, hz, hA, hB, dB, hC, hD, hE, hF, hG, ay, hH, J, dC int32
	var hI, hJ, bi, g, hK, bj, bk, bl, hL, dD, dE, hM, dF, hN, hO, hP int32
	var dG, hQ, hR, p, hS, h, d, Y, hT, dH, bm, hU, dI, hV, hW, bn int32
	var hX, hY, hZ, dJ, az, dK, h0, dL, h1, h2, h3, h4, h5, dM, h6, dN int32
	var h7, dO, dP, h8, h9, ia, bo, bp, ib, bq, dQ, br, ic, dR, dS, bs int32
	var id, bt, aA, dT, ie, ig, dU, ih, ii, bu, dV, ij, ik, il, dW, dX int32
	var dY, aB, bv, im, in, io, bw, bx, ip, iq, dZ, d0, ir, is, d1, by int32
	var d2, it, bz, bA, iu, iv, bB, iw, ix, aC, aD, Z, d3, d4, d5, iy int32
	var d6, bC, aa, bD, bE, d7, bF, bG, d8, bH, d9, ab, ea, eb, ec, iz int32
	var bI, bJ, ac, iA, bK, iB, iC, iD, ed, bL, ee, c, iE, ef, iF, i int32
	var e, ad, iG, eg, bM, iH, eh, iI, iJ, bN, iK, iL, iM, ei, aE, ej int32
	var iN, ek, iO, iP, iQ, iR, iS, el, iT, em, iU, en, eo, iV, iW, iX int32
	var bO, bP, iY, bQ, ep, bR, iZ, eq, er, bS, i0, bT, aF, es, i1, i2 int32
	var et, i3, i4, bU, eu, i5, i6, i7, ev, ew, ex, aG, bV, i8, i9, ja int32
	var bW, bX, jb, jc, ey, ez, jd, je, eA, bY, eB, jf, bZ, b0, jg, jh int32
	var b1, ji, jj, aH, aI, ae, eC, eD, eE, jk, eF, b2, af, b3, b4, eG int32
	var b5, b6, eH, b7, eI, ag, eJ, eK, eL, jl, b8, b9, ah, jm, ca, jn int32
	var jo, jp, jq, jr, f, ai, js, eM, cb, jt, eN, ju, jv, cc, jw, jx int32
	var jy, eO, aJ, eP, jz, eQ, jA, jB, jC, jD, jE, eR, jF, eS, jG, eT int32
	var eU, jH, jI, jJ, cd, ce, jK, cf, eV, cg, jL, eW, eX, ch, jM, ci int32
	var aK, eY, jN, jO, eZ, jP, jQ, cj, e0, jR, jS, jT, e1, e2, e3, aL int32
	var ck, jU, jV, jW, cl, cm, jX, jY, e4, e5, jZ, j0, e6, cn, e7, j1 int32
	var co, cp, j2, j3, cq, j4, j5, aM, aN, aj, e8, e9, fa, j6, fb, cr int32
	var ak, cs, ct, fc, cu, cv, fd, cw, fe, al, ff, fg, fh, j7, cx, cy int32
	var am, j8, cz, j9, ka, kb, kc, fi, fj, kd, cA, fk, ke, fl, kf, kg int32
	var kh, ki, kj, an, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, fm, ku int32
	var kv, kw, fn, fo, kx, ky, cB, kz, kA, kB, kC, kD, kE, kF, kG, kH int32
	var kI, aO, fp, fq, cC, kJ, kK, fr, ao, kL, fs, ft, kM, cD, kN, kO int32
	var kP, kQ, cE, fu, kR, kS, fv, fw, kT, K, kU, fx, fy, kV, cF, kW int32
	var kX, kY, kZ, fz, k0, k1, k2, k3, k4, L, N, k5, k6, k7, k8, ap int32
	var aq, k9, la, lb, lc, ld, le, lf, lg, lh, li, y, z, o, lj, lk int32
	var ll, cG, lm, fA, ln, lo, lp, lq, lr, cH, fB, ls, fC, lt, lu, lv int32
	var lw, lx, ar, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, cI, fD, lI int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, aP, lU, q, cJ, as int32
	var aQ, fE, cK, lV, lW, cL, lX, lY, cM, fF, cN, lZ, l7, fG, l8, l9 int32
	var ma, fH, fI, mb, mc, aR, fJ, cO, cP, md, me, mf, fK, mg, fL, mh int32
	var fM, mi, fN, fO, fP, fQ, fR, fS, r, mj, mk, ml, mm, mn, mo, mp int32
	var mq, mr, ms, mt, mu, mv, mw, mx, my, mz, fT, mA, cQ, aS, fU, fV int32
	var mB, s, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, aT, aU, mW, fW, fX, mX, cR, mY, mZ, m0 int32
	var m1, m2, cS, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, fY, aV, aW int32
	var nd, ne, fZ, aX, nf, f0, ng, cT, nh, ni, nj, nk, nl, nm, nn, no int32
	var np, nq, nr, O, ns, f1, nt, n, nu, nv, nw, nx, ny, aY, f2, f3 int32
	var nz, nA, nB, nC, nD, f4, nE, nF, f5, nG, f6, nH, nI, nJ, nK, nL int32
	var at, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, f7, nW, nX, nY, nZ int32
	var n0, n1, n2, n3, n4, n5, n6, n7, aZ, t, n8, n9, f8, f9, oa, ob int32
	var u, oc, ga, gb, au int32
	var a0, av, gc, gd, cU, ge, a1, gf, gg, cV, a2, gh, cW, gi, cX, cY int64
	var gj, gk, gl, A, P, cZ, gm, gn, gp, c0, c1, a3, c2, gq, gr, v int64
	var od, oe, of, og, gs, gt, gu, a4, gv, c3, gw, gx, B, gy, gz, a5 int64
	var c4, c5, gA, c6, Q, c7, C, gB, gC, R, j, a6, aw, gD, gE, c8 int64
	var gF, a7, gG, gH, c9, a8, gI, da, gJ, db, dc, gK, gL, gM, D, S int64
	var dd, gN, gO, gP, de, df, a9, dg, gQ, gR, w, oh, oi, oj, ok, gS int64
	var gT, gU, ba, gV, dh, gW, gX, E, gY, gZ, bb, di, dj, g0, dk, T int64
	var dl, F, g1, g2, U, k, bc, ax, g3, g4, dm, g5, bd, g6, g7, dn int64
	var be, g8, do, g9, dp, dq, ha, hb, hc, G, V, dr, hd, he, hf, ds int64
	var dt, bf, du, hg, hh, x, ol, om, on, oo, hi, hj, hk, bg, hl, dv int64
	var hm, hn, H, ho, hp, bh, dw, dx, hq, dy, W, dz, I, hr, hs, X int64
	var l, op, ht, hu, hv, hw, hx int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hC, hE, ko, kq, kD, kF, ld, lf, lC, lE, lN, lP, mu, mw, mN, mP
	_, _, _, _, _, _, _, _ = m7, m9, nm, no, nQ, nS, n2, n4
	hy = m.G0
	b = hy - 400
	m.G0 = b
	if uint32(l2-104) <= 4294967197 {
		goto aM
	}
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dB
	hC = Fn20084(m, l0, dB, b+336)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = Fn20084(m, l0, 2, 0)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ay = Fn27955(m, hG)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = Fn27955(m, hH)
	a = m.M
	dC = 7
	hI = Fn19861(m)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if hI != 0 {
		au = dC
		goto t
	}
	bi = ay + J<<1 + 512
	g = Fn19863(m, base.I64_extend_i32_u(bi))
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if g == 0 {
		au = dC
		goto t
	}
	if bi != 0 {
		goto aN
	}
aO:
	bj = g + 504
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bj
	bk = 1
	bl = bj + ay + bk
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bl
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = J + bl + bk
	*(*int32)(unsafe.Add(a, uint32(g))) = 25518000
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bk
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(base.B2i32(l1 != 0))
	if ay != 0 {
		goto aP
	}
aQ:
	dD = 0
	dE = base.B2i32(J == dD)
	if dE == dD {
		goto aR
	}
aS:
	dF = 0
	if dE == dF {
		goto aT
	}
aU:
	hP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dG = hP + J
	hQ = int32(*(*uint16)(unsafe.Add(a, _consts[119])))
	*(*uint16)(unsafe.Add(a, uint32(dG)+4)) = uint16(hQ)
	hR = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(dG))) = hR
	p = Fn19880(m, l0)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = b + 352
	a0 = 0
	av = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[121]))))
	switch hT {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2, 27:
		B = av
		goto i
	case 3:
		goto L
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
e:
	R = 1
m:
	j = R
b:
	*(*uint32)(unsafe.Add(a, uint32(b)+320)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = h
	Fn19872(m, p, 9022956, b+320)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	ed = l2 - 4
	bL = l3 + 16
bl:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	c = *(*int32)(unsafe.Add(a, uint32(bL)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iE == 43 {
		goto bm
	}
	if ee&65535 != 0 {
		fj = 1
		goto bn
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	jr = jq + 1
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(jr)
	f = b + 352
	bc = 0
	ax = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[121]))))
	switch js {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2, 27:
		H = ax
		goto j
	case 3:
		goto M
	case 4, 5:
		goto bq
	case 6:
		goto br
	case 7:
		goto bs
	case 8:
		goto bt
	case 9:
		goto bu
	case 10:
		goto bv
	case 11:
		goto bw
	case 12:
		goto bx
	case 13:
		goto by
	case 14:
		goto bz
	case 15:
		goto bA
	case 16:
		goto bB
	case 17:
		goto bC
	case 18:
		goto bD
	case 19:
		goto bE
	case 20:
		goto bF
	case 21:
		goto bG
	case 22:
		goto bH
	case 23:
		goto bI
	case 24:
		goto bJ
	case 25:
		goto bK
	case 26:
		goto bL
	default:
	case 29:
		goto bM
	case 30:
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
f:
	X = 1
n:
	l = X
c:
	*(*uint32)(unsafe.Add(a, uint32(b)+304)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	kb = *(*int32)(unsafe.Add(a, uint32(base.B2i32(l1 != dF)<<2)+uint32(_consts[122])))
	Fn19872(m, p, kb, b+304)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
bO:
	fi = ed - 1
	if fi != 0 {
		ed = fi
		bL = bL + 4
		goto bl
	}
	fj = 0
bn:
	Fn19872(m, p, 9156103, 0)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	cA = 7
	if p == 0 {
		u = cA
		goto k
	}
	if p == 25510464 {
		u = cA
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fk == 0 {
		goto z
	}
	ke = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(fk+ke))) = uint8(fl)
	kf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if kf == fl {
		goto z
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+21)))
	if kg&4 != 0 {
		goto z
	}
	kh = Fn19879(m, p)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	an = kh
bP:
	kk = *(*int32)(unsafe.Add(a, _consts[98]))
	if kk != 0 {
		goto bQ
	}
bR:
	ks = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[ks].(func(*base.Module, int32))(m, p)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if an == 0 {
		u = cA
		goto k
	}
	if fj != 0 {
		goto bS
	}
	fm = Fn20080(m, l0, an)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if fm == 0 {
		goto bT
	}
	kv = Fn19928(m, l0)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	fn = fm
	fo = kv
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fo
	kx = Fn19881(m, 8580213, b+272)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = kx
	cB = fn
bV:
	kz = *(*int32)(unsafe.Add(a, _consts[98]))
	if kz != 0 {
		goto bW
	}
bX:
	kH = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[kH].(func(*base.Module, int32))(m, an)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if cB != 0 {
		u = cB
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	fp = int32(uint32(aO) >> 1)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(fp)
	if fp == 0 {
		cC = 2
		goto N
	}
	if 10 < uint32(aO) {
		cC = 3
		goto N
	}
	fq = 1
	if aO&fq == 0 {
		goto bY
	}
	cC = fq
N:
	kJ = *(*int32)(unsafe.Add(a, uint32(cC<<2)+uint32(_consts[123])))
	f8 = kJ
	f9 = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f8
	oa = Fn19881(m, 8580213, b+16)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = oa
	u = f9
k:
	Fn21221(m, g)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	ga = 1
	if uint32(u) <= uint32(ga) {
		goto b0
	}
	gb = u
b1:
	au = gb
t:
	m.G0 = b + 400
	return au
aM:
	if 5 < l2 {
		goto b2
	}
	dA = 8
b3:
	hz = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hz
	hA = Fn19881(m, 8580213, b)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hA
	au = 1
	goto t
b2:
	dA = 12
	goto b3
a:
	return 0
aN:
	base.MemoryFill(m, g, int32(0), bi)
	goto aO
aP:
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bj, hL, ay)
	goto aQ
aR:
	hM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, bl, hM, J)
	goto aS
aT:
	hN = *(*int32)(unsafe.Add(a, uint32(g)+40))
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, hN, hO, J)
	goto aU
o:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(ac&255)+uint32(_consts[124]))))
	if iA&70 == 0 {
		R = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	bK = base.I32_wrap_i64(C) + h + 1
	gB = C
b4:
	gC = gB + 1
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+uint32(_consts[124]))))
	if iC&70 != 0 {
		bK = bK + 1
		gB = gC
		goto b4
	}
	R = gC
	goto m
A:
	aC = 0
	a5 = a0
	aD = dP
	Z = dO
b5:
	if uint32((aD-58)&255) <= 245 {
		goto b6
	}
	d5 = Z
b7:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aC+(h+1)))))
	aC = aC + 1
	a5 = a5 + 1
	aD = iy
	Z = d5
	goto b5
i:
	bB = h + base.I32_wrap_i64(B)
	gy = B - 1
b8:
	gz = gy + 1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+uint32(_consts[124]))))
	if ix&70 != 0 {
		bB = bB + 1
		gy = gz
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = gz
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto e
bj:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = 0
	goto b
bk:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if iu != 187 {
		B = av
		goto i
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if iv != 191 {
		B = av
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	j = 3
	goto b
aV:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if is != 39 {
		B = av
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	d1 = h + 1
	gu = 1
b9:
	a4 = gu + 1
	by = d1 + 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[124]))))
	if it&8 != 0 {
		d1 = by
		gu = a4
		goto b9
	}
	if d2 == 39 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	bz = by
	c3 = a4
cc:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if bA == 0 {
		goto P
	}
	if bA == 39 {
		goto P
	}
	bz = bz + 1
	c3 = c3 + 1
	goto cc
aW:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+uint32(_consts[121]))))
	if 2 < uint32(ii) {
		B = av
		goto i
	}
	bu = h + 2
	gr = 1
cd:
	v = gr + 1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[121]))))
	if uint32(ij) < 3 {
		bu = bu + 1
		gr = v
		goto cd
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[124]))))
	if ik&70 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	il = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(v)-1))))
	od = int64(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[125]))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	oe = int64(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[125]))))
	of = base.I64_rem_s(v^(od*3^oe<<2), int64(127))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(of))+uint32(_consts[126]))))
	if dX != 0 {
		goto cf
	}
Q:
	j = v
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dR == 0 {
		goto cg
	}
	dS = dR
	A = 1
	P = a0
ch:
	bs = dS & 255
	id = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[124]))))
	if id&70 != 0 {
		goto ci
	}
	if bs != 40 {
		goto R
	}
	if P <= 0 {
		goto R
	}
	bt = h + base.I32_wrap_i64(A) + 1
	cZ = A + 1
cj:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if aA == 0 {
		goto ck
	}
	gm = cZ + 1
	if aA != 41 {
		goto cl
	}
cm:
	if aA == 41 {
		R = gm
		goto m
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = cZ
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	br = h + 1
	gk = a0
cn:
	gl = gk + 1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if 246 <= uint32((ic-58)&255) {
		br = br + 1
		gk = gl
		goto cn
	}
	R = gl
	goto m
co:
	bq = h + 1
	cY = 1
cp:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dQ == 0 {
		goto cq
	}
	gj = cY + 1
	if dQ != 93 {
		bq = bq + 1
		cY = gj
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = gj
	goto b
L:
	dO = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dP != 48 {
		goto A
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if h8|32 != 120 {
		goto A
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[124]))))
	if ia&8 == 0 {
		goto A
	}
	bo = h + 3
	cX = 3
cr:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[124]))))
	if ib&8 == 0 {
		goto cs
	}
ct:
	bo = bo + 1
	cX = cX + 1
	goto cr
bi:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 245 < uint32((h7-58)&255) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto e
cu:
	if Y == 39 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = a2
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = gi
	goto b
cw:
	cV = 1
	dM = dH
cx:
	if Y == dM&255 {
		goto cy
	}
	gh = cV
cz:
	cW = gh + 1
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(cW)))))
	if dN != 0 {
		cV = cW
		dM = dN
		goto cx
	}
	gi = cW
	goto S
bh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto e
a2:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if h5 != 124 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	j = 2
	goto b
a7:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if h4 != 61 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	j = 2
	goto b
a5:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch h3 - 61 {
	case 0:
		goto cC
	case 1:
		goto cD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto e
a4:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch h2 - 60 {
	case 0:
		goto cE
	case 1:
		goto cF
	case 2:
		goto cG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto e
a6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if h1 == 61 {
		goto cH
	}
	gg = 1
cI:
	j = gg
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto e
a8:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if hZ != 42 {
		goto O
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if dJ == 0 {
		goto O
	}
	az = h + 3
	a1 = 3
	dK = dJ
cJ:
	if dK&255 == 42 {
		goto cK
	}
cL:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dL == 0 {
		gf = a1
		goto T
	}
	az = az + 1
	a1 = a1 + 1
	dK = dL
	goto cJ
bd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto e
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto e
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto e
ba:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto e
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto e
a3:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch hW - 45 {
	case 0:
		goto cM
	default:
	case 17:
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto e
aZ:
	bm = h + 1
	gc = a0
cO:
	gd = gc + 1
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dI = 1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+uint32(_consts[124]))))
	if hV&dI != 0 {
		bm = bm + dI
		gc = gd
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	j = gd
	goto b
a0:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dH != 0 {
		goto cw
	}
	gi = 1
	goto S
a1:
	if Y != 93 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	j = 1
	goto b
cN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if hY == 62 {
		goto cP
	}
	ge = 2
cQ:
	j = ge
	goto b
cM:
	bn = h + 2
	cU = 2
cR:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	switch hX {
	case 0, 10:
		goto cS
	default:
	}
	bn = bn + 1
	cU = cU + 1
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	j = cU
	goto b
cP:
	ge = 3
	goto cQ
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	j = gf
	goto b
cT:
	gf = a1 + 1
	goto T
cK:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if h0 == 47 {
		goto cT
	}
	goto cL
cH:
	gg = 2
	goto cI
cE:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	j = 2
	goto b
cG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	j = 2
	goto b
cF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	j = 2
	goto b
cD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	j = 2
	goto b
cC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	j = 2
	goto b
cB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto e
cy:
	a2 = cV + 1
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(a2)))))
	if h6 != Y {
		goto cu
	}
	gh = a2
	goto cz
cv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	j = a2
	goto b
cs:
	if bp != 95 {
		C = cX
		ac = bp
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto ct
cq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = cY
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j = gq
	goto b
cg:
	gq = 1
	goto U
cU:
	if c2 != 0 {
		R = a3
		goto m
	}
	gq = a3
	goto U
B:
	goto cU
V:
	c1 = gp + 1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(c1)))))
	if dU != 0 {
		dS = dU
		A = c1
		P = c0
		goto ch
	}
	a3 = c1
	c2 = c0
	goto B
ci:
	gp = A
	c0 = P + 1
	goto V
R:
	if bs != 58 {
		a3 = A
		c2 = P
		goto B
	}
	gn = A + 1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(gn)))))
	if ig != 58 {
		a3 = A
		c2 = P
		goto B
	}
	gp = gn
	c0 = P
	goto V
cl:
	dT = 1
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[124]))))
	if ie&dT == 0 {
		bt = bt + dT
		cZ = gm
		goto cj
	}
	goto cm
ce:
	B = v + 1
	goto i
W:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[127]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = ir
	goto Q
cf:
	dY = dX
cV:
	aB = dY & 255
	og = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[128]))))
	if v != og {
		goto u
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[129]))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[130]))))
	if dW&223 != im {
		goto u
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[131]))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if in != io&223 {
		goto u
	}
	if v < 3 {
		goto W
	}
	gs = v - 2
	bw = h + 2
	bx = bv + 23762786
cW:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if ip != iq&223 {
		goto u
	}
	dZ = 1
	gt = gs - 1
	if gt != 0 {
		gs = gt
		bw = bw + dZ
		bx = bx + dZ
		goto cW
	}
	goto W
u:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[132]))))
	if d0 != 0 {
		dY = d0
		goto cV
	}
	goto Q
X:
	j = gx + gw
	goto b
ca:
	gv = 1
	if a4&gv == 0 {
		gw = a4
		gx = gv
		goto X
	}
	goto cb
cX:
	gw = c3
	gx = base.I64_extend_i32_u(base.B2i32(bA != 0))
	goto X
P:
	goto cX
Y:
	if (ab|32)&255 != 101 {
		C = Q
		ac = ab
		goto o
	}
	eb = h + d9
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb+1))))
	if uint32((ec-58)&255) <= 245 {
		goto cY
	}
cZ:
	if ea == 156 {
		goto c0
	}
c1:
	bI = base.I32_wrap_i64(Q) + h + 2
	c7 = Q + 2
c2:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if uint32((bJ-58)&255) <= 245 {
		goto c3
	}
c4:
	bI = bI + 1
	c7 = c7 + 1
	goto c2
Z:
	aa = d6
	c5 = a5
	bE = 154
	bF = Z
	bC = aa
	c4 = c5
	bD = bE
	d7 = bF
aa:
	if bC == 0 {
		goto c5
	}
	bG = base.I32_wrap_i64(c4)
	gA = c4
c6:
	d8 = bG + 1
	c6 = gA + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+(h+1)))))
	if 245 < uint32((bH-58)&255) {
		bG = d8
		gA = c6
		goto c6
	}
	if bH&255 != 95 {
		d9 = d8
		Q = c6
		ab = bH
		ea = d7
		goto Y
	}
	aa = 0
	c5 = c6
	bE = 183
	bC = aa
	c4 = c5
	bD = bE
	goto aa
c7:
	d6 = 1
	goto Z
b6:
	d3 = aD & 255
	if d3 == 95 {
		d4 = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = d4
		d5 = d4
		goto b7
	}
	if d3 != 46 {
		d9 = aC
		Q = a5
		ab = aD
		ea = Z
		goto Y
	}
	if Z != 156 {
		goto c7
	}
	d6 = 0
	goto Z
c5:
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	aa = 1
	bF = bD
	bC = aa
	d7 = bF
	goto aa
cY:
	switch ec - 43 {
	case 0, 2:
	default:
		C = Q
		ac = ab
		goto o
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(eb+2))))
	if uint32((iz-58)&255) < 246 {
		C = Q
		ac = ab
		goto o
	}
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto c1
c3:
	if bJ&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto c4
	}
	C = c7
	ac = bJ
	goto o
bm:
	ef = 1
	iF = ee + ef
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(iF)
	i = c + ef
	e = b + 352
	a6 = 0
	aw = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[121]))))
	switch iG {
	case 0:
		goto c8
	case 1:
		goto c9
	case 2, 27:
		E = aw
		goto l
	case 3:
		goto ab
	case 4, 5:
		goto da
	case 6:
		goto db
	case 7:
		goto dc
	case 8:
		goto dd
	case 9:
		goto de
	case 10:
		goto df
	case 11:
		goto dg
	case 12:
		goto dh
	case 13:
		goto di
	case 14:
		goto dj
	case 15:
		goto dk
	case 16:
		goto dl
	case 17:
		goto dm
	case 18:
		goto dn
	case 19:
		goto do
	case 20:
		goto dp
	case 21:
		goto dq
	case 22:
		goto dr
	case 23:
		goto ds
	case 24:
		goto dt
	case 25:
		goto du
	case 26:
		goto dv
	default:
	case 29:
		goto dw
	case 30:
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
g:
	U = 1
p:
	k = U
d:
	*(*uint32)(unsafe.Add(a, uint32(b)+288)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	Fn19872(m, p, 8557741, b+288)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto bO
q:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ah&255)+uint32(_consts[124]))))
	if jm&70 == 0 {
		U = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	ca = base.I32_wrap_i64(F) + i + 1
	g1 = F
dy:
	g2 = g1 + 1
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+uint32(_consts[124]))))
	if jo&70 != 0 {
		ca = ca + 1
		g1 = g2
		goto dy
	}
	U = g2
	goto p
C:
	aH = 0
	bb = a6
	aI = eo
	ae = en
dz:
	if uint32((aI-58)&255) <= 245 {
		goto dA
	}
	eE = ae
dB:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(aH+(c+2)))))
	aH = aH + 1
	bb = bb + 1
	aI = jk
	ae = eE
	goto dz
l:
	b1 = i + base.I32_wrap_i64(E)
	gY = E - 1
dC:
	gZ = gY + 1
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+uint32(_consts[124]))))
	if jj&70 != 0 {
		b1 = b1 + 1
		gY = gZ
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	k = gZ
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto g
dw:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = 0
	goto d
dx:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if jg != 187 {
		E = aw
		goto l
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if jh != 191 {
		E = aw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	k = 3
	goto d
c8:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if je != 39 {
		E = aw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	eA = c + 2
	gU = 1
dD:
	ba = gU + 1
	bY = eA + 1
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[124]))))
	if jf&8 != 0 {
		eA = bY
		gU = ba
		goto dD
	}
	if eB == 39 {
		goto dE
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	bZ = bY
	dh = ba
dG:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if b0 == 0 {
		goto ad
	}
	if b0 == 39 {
		goto ad
	}
	bZ = bZ + 1
	dh = dh + 1
	goto dG
c9:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[121]))))
	if 2 < uint32(i4) {
		E = aw
		goto l
	}
	bU = c + 3
	gR = 1
dH:
	w = gR + 1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[121]))))
	if uint32(i5) < 3 {
		bU = bU + 1
		gR = w
		goto dH
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[124]))))
	if i6&70 != 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(w)-1))))
	oh = int64(*(*uint8)(unsafe.Add(a, uint32(i7)+uint32(_consts[125]))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	oi = int64(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[125]))))
	oj = base.I64_rem_s(w^(oh*3^oi<<2), int64(127))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(oj))+uint32(_consts[126]))))
	if ew != 0 {
		goto dJ
	}
ae:
	k = w
	goto d
da:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if eq == 0 {
		goto dK
	}
	er = eq
	D = 1
	S = a6
dL:
	bS = er & 255
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[124]))))
	if i0&70 != 0 {
		goto dM
	}
	if bS != 40 {
		goto af
	}
	if S <= 0 {
		goto af
	}
	bT = i + base.I32_wrap_i64(D) + 1
	dd = D + 1
dN:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if aF == 0 {
		goto dO
	}
	gN = dd + 1
	if aF != 41 {
		goto dP
	}
dQ:
	if aF == 41 {
		U = gN
		goto p
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = dd
	goto d
db:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	bR = c + 2
	gL = a6
dR:
	gM = gL + 1
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if 246 <= uint32((iZ-58)&255) {
		bR = bR + 1
		gL = gM
		goto dR
	}
	U = gM
	goto p
dS:
	bQ = c + 2
	dc = 1
dT:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if ep == 0 {
		goto dU
	}
	gK = dc + 1
	if ep != 93 {
		bQ = bQ + 1
		dc = gK
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	k = gK
	goto d
ab:
	en = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eo != 48 {
		goto C
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iV|32 != 120 {
		goto C
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[124]))))
	if iX&8 == 0 {
		goto C
	}
	bO = c + 4
	db = 3
dV:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[124]))))
	if iY&8 == 0 {
		goto dW
	}
dX:
	bO = bO + 1
	db = db + 1
	goto dV
dv:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 245 < uint32((iU-58)&255) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto g
dY:
	if ad == 39 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	k = a8
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = gJ
	goto d
d0:
	c9 = 1
	el = eg
d1:
	if ad == el&255 {
		goto d2
	}
	gI = c9
d3:
	da = gI + 1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(da)))))
	if em != 0 {
		c9 = da
		el = em
		goto d1
	}
	gJ = da
	goto ag
du:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto g
dt:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto g
ds:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto g
df:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iS != 124 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	k = 2
	goto d
dk:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iR != 61 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	k = 2
	goto d
di:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch iQ - 61 {
	case 0:
		goto d6
	case 1:
		goto d7
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto g
dh:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch iP - 60 {
	case 0:
		goto d8
	case 1:
		goto d9
	case 2:
		goto ea
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto g
dj:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iO == 61 {
		goto eb
	}
	gH = 1
ec:
	k = gH
	goto d
dr:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto g
dl:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if iM != 42 {
		goto ac
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if ei == 0 {
		goto ac
	}
	aE = c + 4
	a7 = 3
	ej = ei
ed:
	if ej&255 == 42 {
		goto ee
	}
ef:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if ek == 0 {
		gG = a7
		goto ah
	}
	aE = aE + 1
	a7 = a7 + 1
	ej = ek
	goto ed
dq:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto g
dp:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto g
do:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto g
dn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto g
dm:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto g
dg:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch iJ - 45 {
	case 0:
		goto eg
	default:
	case 17:
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto g
dc:
	bM = c + 2
	gD = a6
ei:
	gE = gD + 1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	eh = 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[124]))))
	if iI&eh != 0 {
		bM = bM + eh
		gD = gE
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	k = gE
	goto d
dd:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if eg != 0 {
		goto d0
	}
	gJ = 1
	goto ag
de:
	if ad != 93 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	k = 1
	goto d
eh:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if iL == 62 {
		goto ej
	}
	gF = 2
ek:
	k = gF
	goto d
eg:
	bN = c + 3
	c8 = 2
el:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	switch iK {
	case 0, 10:
		goto em
	default:
	}
	bN = bN + 1
	c8 = c8 + 1
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	k = c8
	goto d
ej:
	gF = 3
	goto ek
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	k = gG
	goto d
en:
	gG = a7 + 1
	goto ah
ee:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if iN == 47 {
		goto en
	}
	goto ef
eb:
	gH = 2
	goto ec
d8:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	k = 2
	goto d
ea:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	k = 2
	goto d
d9:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	k = 2
	goto d
d7:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	k = 2
	goto d
d6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	k = 2
	goto d
d5:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto g
d4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto g
d2:
	a8 = c9 + 1
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(a8)))))
	if iT != ad {
		goto dY
	}
	gI = a8
	goto d3
dZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	k = a8
	goto d
dW:
	if bP != 95 {
		F = db
		ah = bP
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto dX
dU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = dc
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	k = gQ
	goto d
dK:
	gQ = 1
	goto ai
eo:
	if dg != 0 {
		U = a9
		goto p
	}
	gQ = a9
	goto ai
D:
	goto eo
aj:
	df = gP + 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(df)))))
	if et != 0 {
		er = et
		D = df
		S = de
		goto dL
	}
	a9 = df
	dg = de
	goto D
dM:
	gP = D
	de = S + 1
	goto aj
af:
	if bS != 58 {
		a9 = D
		dg = S
		goto D
	}
	gO = D + 1
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(gO)))))
	if i2 != 58 {
		a9 = D
		dg = S
		goto D
	}
	gP = gO
	de = S
	goto aj
dP:
	es = 1
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[124]))))
	if i1&es == 0 {
		bT = bT + es
		dd = gN
		goto dN
	}
	goto dQ
dI:
	E = w + 1
	goto l
ak:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[127]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = jd
	goto ae
dJ:
	ex = ew
ep:
	aG = ex & 255
	ok = int64(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[128]))))
	if w != ok {
		goto v
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[129]))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[130]))))
	if ev&223 != i8 {
		goto v
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[131]))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if i9 != ja&223 {
		goto v
	}
	if w < 3 {
		goto ak
	}
	gS = w - 2
	bW = c + 3
	bX = bV + 23762786
eq:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if jb != jc&223 {
		goto v
	}
	ey = 1
	gT = gS - 1
	if gT != 0 {
		gS = gT
		bW = bW + ey
		bX = bX + ey
		goto eq
	}
	goto ak
v:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[132]))))
	if ez != 0 {
		ex = ez
		goto ep
	}
	goto ae
al:
	k = gX + gW
	goto d
dE:
	gV = 1
	if ba&gV == 0 {
		gW = ba
		gX = gV
		goto al
	}
	goto dF
er:
	gW = dh
	gX = base.I64_extend_i32_u(base.B2i32(b0 != 0))
	goto al
ad:
	goto er
am:
	if (ag|32)&255 != 101 {
		F = T
		ah = ag
		goto q
	}
	eK = i + eI
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+1))))
	if uint32((eL-58)&255) <= 245 {
		goto es
	}
et:
	if eJ == 156 {
		goto eu
	}
ev:
	b8 = base.I32_wrap_i64(T) + i + 2
	dl = T + 2
ew:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32((b9-58)&255) <= 245 {
		goto ex
	}
ey:
	b8 = b8 + 1
	dl = dl + 1
	goto ew
an:
	af = eF
	dj = bb
	b4 = 154
	b5 = ae
	b2 = af
	di = dj
	b3 = b4
	eG = b5
ao:
	if b2 == 0 {
		goto ez
	}
	b6 = base.I32_wrap_i64(di)
	g0 = di
eA:
	eH = b6 + 1
	dk = g0 + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+(c+2)))))
	if 245 < uint32((b7-58)&255) {
		b6 = eH
		g0 = dk
		goto eA
	}
	if b7&255 != 95 {
		eI = eH
		T = dk
		ag = b7
		eJ = eG
		goto am
	}
	af = 0
	dj = dk
	b4 = 183
	b2 = af
	di = dj
	b3 = b4
	goto ao
eB:
	eF = 1
	goto an
dA:
	eC = aI & 255
	if eC == 95 {
		eD = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = eD
		eE = eD
		goto dB
	}
	if eC != 46 {
		eI = aH
		T = bb
		ag = aI
		eJ = ae
		goto am
	}
	if ae != 156 {
		goto eB
	}
	eF = 0
	goto an
ez:
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	af = 1
	b5 = b3
	b2 = af
	eG = b5
	goto ao
es:
	switch eL - 43 {
	case 0, 2:
	default:
		F = T
		ah = ag
		goto q
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(eK+2))))
	if uint32((jl-58)&255) < 246 {
		F = T
		ah = ag
		goto q
	}
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto ev
ex:
	if b9&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto ey
	}
	F = dl
	ah = b9
	goto q
r:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(am&255)+uint32(_consts[124]))))
	if j8&70 == 0 {
		X = I
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	cz = base.I32_wrap_i64(I) + c + 1
	hr = I
eC:
	hs = hr + 1
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(j9)+uint32(_consts[124]))))
	if ka&70 != 0 {
		cz = cz + 1
		hr = hs
		goto eC
	}
	X = hs
	goto n
E:
	aM = 0
	bh = bc
	aN = eU
	aj = eT
eD:
	if uint32((aN-58)&255) <= 245 {
		goto eE
	}
	fa = aj
eF:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+(c+1)))))
	aM = aM + 1
	bh = bh + 1
	aN = j6
	aj = fa
	goto eD
j:
	cq = c + base.I32_wrap_i64(H)
	ho = H - 1
eG:
	hp = ho + 1
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4)+uint32(_consts[124]))))
	if j5&70 != 0 {
		cq = cq + 1
		ho = hp
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	l = hp
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto f
bM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = 0
	goto c
bN:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if j2 != 187 {
		H = ax
		goto j
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if j3 != 191 {
		H = ax
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	l = 3
	goto c
bo:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if j0 != 39 {
		H = ax
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	e6 = c + 1
	hk = 1
eH:
	bg = hk + 1
	cn = e6 + 1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[124]))))
	if j1&8 != 0 {
		e6 = cn
		hk = bg
		goto eH
	}
	if e7 == 39 {
		goto eI
	}
eJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	co = cn
	dv = bg
eK:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if cp == 0 {
		goto aq
	}
	if cp == 39 {
		goto aq
	}
	co = co + 1
	dv = dv + 1
	goto eK
bp:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+uint32(_consts[121]))))
	if 2 < uint32(jQ) {
		H = ax
		goto j
	}
	cj = c + 2
	hh = 1
eL:
	x = hh + 1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[121]))))
	if uint32(jR) < 3 {
		cj = cj + 1
		hh = x
		goto eL
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[124]))))
	if jS&70 != 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(x)-1))))
	ol = int64(*(*uint8)(unsafe.Add(a, uint32(jT)+uint32(_consts[125]))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	om = int64(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[125]))))
	on = base.I64_rem_s(x^(ol*3^om<<2), int64(127))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(on))+uint32(_consts[126]))))
	if e2 != 0 {
		goto eN
	}
ar:
	l = x
	goto c
bq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eW == 0 {
		goto eO
	}
	eX = eW
	G = 1
	V = bc
eP:
	ch = eX & 255
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[124]))))
	if jM&70 != 0 {
		goto eQ
	}
	if ch != 40 {
		goto as
	}
	if V <= 0 {
		goto as
	}
	ci = c + base.I32_wrap_i64(G) + 1
	dr = G + 1
eR:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if aK == 0 {
		goto eS
	}
	hd = dr + 1
	if aK != 41 {
		goto eT
	}
eU:
	if aK == 41 {
		X = hd
		goto n
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = dr
	goto c
br:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	cg = c + 1
	hb = bc
eV:
	hc = hb + 1
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if 246 <= uint32((jL-58)&255) {
		cg = cg + 1
		hb = hc
		goto eV
	}
	X = hc
	goto n
eW:
	cf = c + 1
	dq = 1
eX:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if eV == 0 {
		goto eY
	}
	ha = dq + 1
	if eV != 93 {
		cf = cf + 1
		dq = ha
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	l = ha
	goto c
M:
	eT = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = eT
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eU != 48 {
		goto E
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jH|32 != 120 {
		goto E
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[124]))))
	if jJ&8 == 0 {
		goto E
	}
	cd = c + 3
	dp = 3
eZ:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[124]))))
	if jK&8 == 0 {
		goto e0
	}
e1:
	cd = cd + 1
	dp = dp + 1
	goto eZ
bL:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 245 < uint32((jG-58)&255) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto f
e2:
	if ai == 39 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	l = be
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = g9
	goto c
e4:
	dn = 1
	eR = eM
e5:
	if ai == eR&255 {
		goto e6
	}
	g8 = dn
e7:
	do = g8 + 1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(do)))))
	if eS != 0 {
		dn = do
		eR = eS
		goto e5
	}
	g9 = do
	goto at
bK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto f
bI:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto f
bv:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jE != 124 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	l = 2
	goto c
bA:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jD != 61 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	l = 2
	goto c
by:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch jC - 61 {
	case 0:
		goto fa
	case 1:
		goto fb
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto f
bx:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch jB - 60 {
	case 0:
		goto fc
	case 1:
		goto fd
	case 2:
		goto fe
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto f
bz:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jA == 61 {
		goto ff
	}
	g7 = 1
fg:
	l = g7
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto f
bB:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jy != 42 {
		goto ap
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if eO == 0 {
		goto ap
	}
	aJ = c + 3
	bd = 3
	eP = eO
fh:
	if eP&255 == 42 {
		goto fi
	}
fj:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eQ == 0 {
		g6 = bd
		goto au
	}
	aJ = aJ + 1
	bd = bd + 1
	eP = eQ
	goto fh
bG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto f
bF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto f
bE:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto f
bD:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto f
bC:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto f
bw:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch jv - 45 {
	case 0:
		goto fk
	default:
	case 17:
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto f
bs:
	cb = c + 1
	g3 = bc
fm:
	g4 = g3 + 1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	eN = 1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+uint32(_consts[124]))))
	if ju&eN != 0 {
		cb = cb + eN
		g3 = g4
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	l = g4
	goto c
bt:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eM != 0 {
		goto e4
	}
	g9 = 1
	goto at
bu:
	if ai != 93 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	l = 1
	goto c
fl:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if jx == 62 {
		goto fn
	}
	g5 = 2
fo:
	l = g5
	goto c
fk:
	cc = c + 2
	dm = 2
fp:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	switch jw {
	case 0, 10:
		goto fq
	default:
	}
	cc = cc + 1
	dm = dm + 1
	goto fp
fq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	l = dm
	goto c
fn:
	g5 = 3
	goto fo
au:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	l = g6
	goto c
fr:
	g6 = bd + 1
	goto au
fi:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if jz == 47 {
		goto fr
	}
	goto fj
ff:
	g7 = 2
	goto fg
fc:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	l = 2
	goto c
fe:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	l = 2
	goto c
fd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	l = 2
	goto c
fb:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	l = 2
	goto c
fa:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	l = 2
	goto c
e9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto f
e8:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto f
e6:
	be = dn + 1
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(be)))))
	if jF != ai {
		goto e2
	}
	g8 = be
	goto e7
e3:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	l = be
	goto c
e0:
	if ce != 95 {
		I = dp
		am = ce
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto e1
eY:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = dq
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	l = hg
	goto c
eO:
	hg = 1
	goto av
fs:
	if du != 0 {
		X = bf
		goto n
	}
	hg = bf
	goto av
F:
	goto fs
aw:
	dt = hf + 1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(dt)))))
	if eZ != 0 {
		eX = eZ
		G = dt
		V = ds
		goto eP
	}
	bf = dt
	du = ds
	goto F
eQ:
	hf = G
	ds = V + 1
	goto aw
as:
	if ch != 58 {
		bf = G
		du = V
		goto F
	}
	he = G + 1
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(he)))))
	if jO != 58 {
		bf = G
		du = V
		goto F
	}
	hf = he
	ds = V
	goto aw
eT:
	eY = 1
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[124]))))
	if jN&eY == 0 {
		ci = ci + eY
		dr = hd
		goto eR
	}
	goto eU
eM:
	H = x + 1
	goto j
ax:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[127]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = jZ
	goto ar
eN:
	e3 = e2
ft:
	aL = e3 & 255
	oo = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[128]))))
	if x != oo {
		goto w
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[129]))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[130]))))
	if e1&223 != jU {
		goto w
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[131]))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jV != jW&223 {
		goto w
	}
	if x < 3 {
		goto ax
	}
	hi = x - 2
	cl = c + 2
	cm = ck + 23762786
fu:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if jX != jY&223 {
		goto w
	}
	e4 = 1
	hj = hi - 1
	if hj != 0 {
		hi = hj
		cl = cl + e4
		cm = cm + e4
		goto fu
	}
	goto ax
w:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[132]))))
	if e5 != 0 {
		e3 = e5
		goto ft
	}
	goto ar
ay:
	l = hn + hm
	goto c
eI:
	hl = 1
	if bg&hl == 0 {
		hm = bg
		hn = hl
		goto ay
	}
	goto eJ
fv:
	hm = dv
	hn = base.I64_extend_i32_u(base.B2i32(cp != 0))
	goto ay
aq:
	goto fv
az:
	if (al|32)&255 != 101 {
		I = W
		am = al
		goto r
	}
	fg = c + fe
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg+1))))
	if uint32((fh-58)&255) <= 245 {
		goto fw
	}
fx:
	if ff == 156 {
		goto fy
	}
fz:
	cx = base.I32_wrap_i64(W) + c + 2
	dz = W + 2
fA:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if uint32((cy-58)&255) <= 245 {
		goto fB
	}
fC:
	cx = cx + 1
	dz = dz + 1
	goto fA
aA:
	ak = fb
	dx = bh
	ct = 154
	cu = aj
	cr = ak
	dw = dx
	cs = ct
	fc = cu
aB:
	if cr == 0 {
		goto fD
	}
	cv = base.I32_wrap_i64(dw)
	hq = dw
fE:
	fd = cv + 1
	dy = hq + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+(c+1)))))
	if 245 < uint32((cw-58)&255) {
		cv = fd
		hq = dy
		goto fE
	}
	if cw&255 != 95 {
		fe = fd
		W = dy
		al = cw
		ff = fc
		goto az
	}
	ak = 0
	dx = dy
	ct = 183
	cr = ak
	dw = dx
	cs = ct
	goto aB
fF:
	fb = 1
	goto aA
eE:
	e8 = aN & 255
	if e8 == 95 {
		e9 = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = e9
		fa = e9
		goto eF
	}
	if e8 != 46 {
		fe = aM
		W = bh
		al = aN
		ff = aj
		goto az
	}
	if aj != 156 {
		goto fF
	}
	fb = 0
	goto aA
fD:
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	ak = 1
	cu = cs
	cr = ak
	fc = cu
	goto aB
fw:
	switch fh - 43 {
	case 0, 2:
	default:
		I = W
		am = al
		goto r
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(fg+2))))
	if uint32((j7-58)&255) < 246 {
		I = W
		am = al
		goto r
	}
	goto fx
fy:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto fz
fB:
	if cy&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto fC
	}
	I = dz
	am = cy
	goto r
fG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	au = 0
	goto t
z:
	kj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = kj
	goto bP
bQ:
	kl = *(*int32)(unsafe.Add(a, _consts[100]))
	km = m.T0[kl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = 25702016
	kp = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = kp - km
	kq = 25702052
	kr = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = kr - 1
	goto bR
bS:
	fn = 1
	fo = 8446062
	goto bU
bT:
	cB = 0
	goto bV
bW:
	kA = *(*int32)(unsafe.Add(a, _consts[100]))
	kB = m.T0[kA].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	kD = 25702016
	kE = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = kE - kB
	kF = 25702052
	kG = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = kG - 1
	goto bX
bY:
	kK = aO<<2 + 8
	*(*uint8)(unsafe.Add(a, uint32(g)+23)) = uint8(kK)
	fr = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if l6 != 0 {
		goto fH
	}
	kT = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fr
	K = Fn19881(m, 9206110, b+240)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if K == 0 {
		goto aC
	}
	fx = 0
	fy = Fn19904(m, l0, K, -1, 128, fx, b+352, fx)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if fy != 0 {
		L = K
		N = fy
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+352))
	kW = Fn19905(m, cF)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW == 100 {
		goto fI
	}
fJ:
	fz = Fn19911(m, cF)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if fz != 0 {
		L = K
		N = fz
		goto s
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 447 < k1 {
		ap = K
		aq = 0
		goto G
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k2
	k3 = Fn19881(m, 9282398, b+224)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k3
	ap = K
	aq = 267
G:
	k9 = *(*int32)(unsafe.Add(a, _consts[98]))
	if k9 != 0 {
		goto fK
	}
fL:
	lh = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[lh].(func(*base.Module, int32))(m, ap)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if aq != 0 {
		u = aq
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	if l6 != 0 {
		goto fM
	}
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = g + 104
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g + 100
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g + 96
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g + 92
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = g + 88
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = g + 84
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g + 80
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g + 76
	lT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aP = 0
	lU = m.G0
	q = lU - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aP
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if as <= aP {
		goto H
	}
	if as != 1 {
		goto fO
	}
	fF = aP
fP:
	cN = *(*int32)(unsafe.Add(a, uint32(cJ+fF<<4)+4))
	if cN == 0 {
		goto H
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(lZ)+4)) = l7
H:
	fG = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+77)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(l8)
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+78)))
	if ma&1 == 0 {
		goto fQ
	}
	aR = as
fR:
	if 2 <= aR {
		goto fS
	}
fT:
	if l9&1 == 0 {
		goto fU
	}
fV:
	fM = Fn20055(m, l0, 9196085, lT)
	a = m.M
	if fM == 0 {
		goto aD
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+43)))
	if mi == 2 {
		goto aD
	}
	fR = 1
	fS = 0
fW:
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if fR == 0 {
		goto fX
	}
	cQ = r
	aS = fS
fY:
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	fU = 0
	if cQ != 0 {
		goto fZ
	}
	fV = fU
f0:
	Fn19930(m, l0, aS, fV, q)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if s == 0 {
		goto x
	}
	if l0 == 0 {
		goto aE
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(mC) <= uint32(s) {
		goto aF
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(mD) <= uint32(s) {
		goto f1
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(s) < uint32(mF) {
		goto aF
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(s))) = mG
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = s
x:
	if aS == 0 {
		goto f2
	}
f3:
	mU = Fn19916(m, l0, aS)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	aT = mU
f4:
	m.G0 = q + 32
	if aT != 0 {
		goto f5
	}
	op = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = op
	aU = Fn19881(m, 9266737, b+112)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	if aU == 0 {
		goto f6
	}
	ht = 100
	fW = 0
	fX = Fn19904(m, l0, aU, -1, 128, fW, b+396, fW)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if fX == 0 {
		goto f7
	}
	cS = fX
	hx = ht
f8:
	m3 = *(*int32)(unsafe.Add(a, _consts[98]))
	if m3 != 0 {
		goto f9
	}
ga:
	nb = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[nb].(func(*base.Module, int32))(m, aU)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = hx
	if cS != 0 {
		O = cS
		goto I
	}
gb:
	fY = 0
	aV = fY
	aW = fY
gc:
	if aW == 3 {
		goto gd
	}
ge:
	ne = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[133])))
	fZ = ne
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	aX = Fn19881(m, fZ, b+96)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if aX == 0 {
		goto gg
	}
	f0 = 0
	ng = *(*int32)(unsafe.Add(a, uint32(b+352+aV)))
	cT = Fn19904(m, l0, aX, -1, 133, f0, ng, f0)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, _consts[98]))
	if ni != 0 {
		goto gh
	}
gi:
	nq = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[nq].(func(*base.Module, int32))(m, aX)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	if 6 < uint32(aW) {
		O = cT
		goto I
	}
	if cT == 0 {
		aV = aV + 4
		aW = aW + 1
		goto gc
	}
	O = cT
I:
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if ns == 0 {
		aZ = O
		goto aG
	}
	if O == 7 {
		aZ = O
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	f1 = Fn19881(m, 9201997, b+80)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = f1
	if f1 == 0 {
		goto gj
	}
	n = Fn19880(m, l0)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	Fn19872(m, n, 9293725, b - -64)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if nw == 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 8589934592
	Fn19872(m, n, 8949776, b+48)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(ny) < 2 {
		goto aH
	}
	aY = 1
gk:
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f3 = f2 + 1
	nz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(nz) <= uint32(f3) {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f3
	nB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nC = 44
	*(*uint8)(unsafe.Add(a, uint32(nB+f2))) = uint8(nC)
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 2
	Fn19872(m, n, 8949776, b+32)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	f4 = aY + 1
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(f4) < uint32(nE) {
		aY = f4
		goto gk
	}
aH:
	Fn19872(m, n, 9202026, 0)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if n == 0 {
		goto gn
	}
	if n == 25510464 {
		goto gp
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if f5 == 0 {
		goto J
	}
	nG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f5+nG))) = uint8(f6)
	nH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if nH == f6 {
		goto J
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+21)))
	if nI&4 != 0 {
		goto J
	}
	nJ = Fn19879(m, n)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	at = nJ
gq:
	nM = *(*int32)(unsafe.Add(a, _consts[98]))
	if nM != 0 {
		goto gr
	}
gs:
	nU = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[nU].(func(*base.Module, int32))(m, n)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if at == 0 {
		t = 7
		goto h
	}
	f7 = 0
	nW = Fn19904(m, l0, at, -1, 133, f7, g+108, f7)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	nY = *(*int32)(unsafe.Add(a, _consts[98]))
	if nY != 0 {
		goto gt
	}
gu:
	n6 = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[n6].(func(*base.Module, int32))(m, at)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	aZ = nW
aG:
	if aZ == 0 {
		goto fG
	}
	t = aZ
h:
	n8 = Fn19928(m, l0)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	f8 = n8
	f9 = t
	goto bZ
s:
	k5 = Fn19928(m, l0)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = k5
	k7 = Fn19881(m, 8580213, b+208)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k7
	if L == 0 {
		u = N
		goto k
	}
	ap = L
	aq = N
	goto G
aC:
	L = 0
	N = 7
	goto s
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fr
	ao = Fn19881(m, 8772945, b+256)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if ao == 0 {
		goto aC
	}
	fs = 0
	ft = Fn19904(m, l0, ao, -1, 128, fs, b+352, fs)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if ft != 0 {
		L = ao
		N = ft
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+352))
	kN = Fn19905(m, cD)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN == 100 {
		goto gv
	}
	cE = -64
gw:
	fu = Fn19911(m, cD)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if fu != 0 {
		L = ao
		N = fu
		goto s
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	fv = kS*51 + 4
	if fv < cE {
		goto gx
	}
	fw = cE
gy:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fw
	ap = ao
	aq = 0
	goto G
gv:
	kP = Fn19909(m, cD, 0)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	cE = kP + -64
	goto gw
gx:
	fw = fv
	goto gy
fI:
	kY = Fn19909(m, cF, 0)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = kY
	goto fJ
fK:
	la = *(*int32)(unsafe.Add(a, _consts[100]))
	lb = m.T0[la].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = 25702016
	le = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = le - lb
	lf = 25702052
	lg = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = lg - 1
	goto fL
fM:
	o = Fn19880(m, l0)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = z
	Fn19872(m, o, 8633658, b+192)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if ll != 0 {
		goto gz
	}
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = z
	Fn19872(m, o, 9155678, b+160)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	Fn19872(m, o, 9155608, b+144)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	Fn19872(m, o, 9249489, b+128)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	cH = 7
	if o == 0 {
		t = cH
		goto h
	}
	if o == 25510464 {
		t = cH
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fB == 0 {
		goto K
	}
	ls = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(fB+ls))) = uint8(fC)
	lt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if lt == fC {
		goto K
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+21)))
	if lu&4 != 0 {
		goto K
	}
	lv = Fn19879(m, o)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	ar = lv
gB:
	ly = *(*int32)(unsafe.Add(a, _consts[98]))
	if ly != 0 {
		goto gC
	}
gD:
	lG = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[lG].(func(*base.Module, int32))(m, o)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if ar == 0 {
		t = cH
		goto h
	}
	cI = 0
	fD = Fn19908(m, l0, ar, cI, cI, cI)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, _consts[98]))
	if lJ != 0 {
		goto gE
	}
gF:
	lR = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[lR].(func(*base.Module, int32))(m, ar)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if fD != 0 {
		t = fD
		goto h
	}
	goto fN
gz:
	cG = 0
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	Fn19872(m, o, 8949586, b+176)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	fA = cG + 1
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(fA) < uint32(ln) {
		cG = fA
		goto gG
	}
	goto gA
K:
	lx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ar = lx
	goto gB
gC:
	lz = *(*int32)(unsafe.Add(a, _consts[100]))
	lA = m.T0[lz].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = 25702016
	lD = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = lD - lA
	lE = 25702052
	lF = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = lF - 1
	goto gD
gE:
	lK = *(*int32)(unsafe.Add(a, _consts[100]))
	lL = m.T0[lK].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = 25702016
	lO = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = lO - lL
	lP = 25702052
	lQ = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = lQ - 1
	goto gF
fO:
	aQ = cJ + 20
	fE = aP
gH:
	cK = *(*int32)(unsafe.Add(a, uint32(aQ-16)))
	if cK != 0 {
		goto gI
	}
gJ:
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cL != 0 {
		goto gK
	}
gL:
	cM = fE + 2
	if as&2147483646 != cM {
		aQ = aQ + 32
		fE = cM
		goto gH
	}
	if as&1 == 0 {
		goto H
	}
	fF = cM
	goto fP
gI:
	lV = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(lV)+4)) = lW
	goto gJ
gK:
	lX = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(lX)+4)) = lY
	goto gL
aI:
	fR = fQ
	fS = fP
	goto fW
aJ:
	fP = fO
	fQ = 1
	goto aI
fQ:
	fH = 0
	fI = Fn20054(m, l0, fH, q+28, fH)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if fI != 0 {
		fO = fI
		goto aJ
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aR = mc
	goto fR
fS:
	fJ = 4
	cO = aR<<(uint(fJ)%32) - fJ
	cP = aR + 1
gM:
	md = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	me = *(*int32)(unsafe.Add(a, uint32(md+cO)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+78)))
	if mf&1 == 0 {
		goto gN
	}
gO:
	fL = cP - 1
	if 2 < uint32(fL) {
		cO = cO - 16
		cP = fL
		goto gM
	}
	goto fT
gN:
	fK = Fn20054(m, l0, cP-2, q+28, 0)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if fK != 0 {
		fO = fK
		goto aJ
	}
	goto gO
fU:
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = mh & -2
	goto fV
aD:
	fN = 0
	fP = fN
	fQ = fN
	goto aI
fX:
	if r == 0 {
		goto y
	}
	if l0 == 0 {
		goto aK
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(mj) <= uint32(r) {
		goto aL
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(mk) <= uint32(r) {
		goto gP
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(r) < uint32(mm) {
		goto aL
	}
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(r))) = mn
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = r
y:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 9196085
	fT = Fn20047(m, l0, 8562249, q+16)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = fT
	cQ = fT
	aS = 1
	goto fY
aK:
	mq = *(*int32)(unsafe.Add(a, _consts[98]))
	if mq != 0 {
		goto gQ
	}
gR:
	my = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[my].(func(*base.Module, int32))(m, r)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto y
aL:
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if mo == 0 {
		goto aK
	}
	Fn19856(m, l0, r)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto y
gP:
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(r))) = ml
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = r
	goto y
gQ:
	mr = *(*int32)(unsafe.Add(a, _consts[100]))
	ms = m.T0[mr].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = 25702016
	mv = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = mv - ms
	mw = 25702052
	mx = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = mx - 1
	goto gR
fZ:
	fV = 8580213
	goto f0
aE:
	mJ = *(*int32)(unsafe.Add(a, _consts[98]))
	if mJ != 0 {
		goto gS
	}
gT:
	mR = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[mR].(func(*base.Module, int32))(m, s)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto x
aF:
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if mH == 0 {
		goto aE
	}
	Fn19856(m, l0, s)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto x
f1:
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(s))) = mE
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = s
	goto x
gS:
	mK = *(*int32)(unsafe.Add(a, _consts[100]))
	mL = m.T0[mK].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	mN = 25702016
	mO = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = mO - mL
	mP = 25702052
	mQ = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = mQ - 1
	goto gT
f2:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if mT == 0 {
		aT = fU
		goto f4
	}
	goto f3
f5:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 1048576
	if aT == 1 {
		goto gb
	}
	O = aT
	goto I
f6:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 100
	t = 7
	goto h
f7:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+396))
	mY = Fn19905(m, cR)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY == 100 {
		goto gU
	}
	hw = ht
gV:
	m1 = Fn19911(m, cR)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	cS = m1
	hx = hw
	goto f8
gU:
	hu = Fn19906(m, cR, 0)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if hu <= 100 {
		goto gW
	}
	hv = hu
gX:
	hw = hv
	goto gV
gW:
	hv = 100
	goto gX
f9:
	m4 = *(*int32)(unsafe.Add(a, _consts[100]))
	m5 = m.T0[m4].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	m7 = 25702016
	m8 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = m8 - m5
	m9 = 25702052
	na = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = na - 1
	goto ga
gd:
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if nd != 0 {
		fZ = 8633550
		goto gf
	}
	goto ge
gg:
	t = 7
	goto h
gh:
	nj = *(*int32)(unsafe.Add(a, _consts[100]))
	nk = m.T0[nj].(func(*base.Module, int32) int32)(m, aX)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = 25702016
	nn = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = nn - nk
	no = 25702052
	np = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = np - 1
	goto gi
gj:
	t = 7
	goto h
gl:
	Fn19867(m, n, 9225967, 1)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto gm
gn:
	t = 7
	goto h
gp:
	t = 7
	goto h
J:
	nL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = nL
	goto gq
gr:
	nN = *(*int32)(unsafe.Add(a, _consts[100]))
	nO = m.T0[nN].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	nQ = 25702016
	nR = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = nR - nO
	nS = 25702052
	nT = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = nT - 1
	goto gs
gt:
	nZ = *(*int32)(unsafe.Add(a, _consts[100]))
	n0 = m.T0[nZ].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	n2 = 25702016
	n3 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = n3 - n0
	n4 = 25702052
	n5 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = n5 - 1
	goto gu
b0:
	gb = ga
	goto b1
}
func Fn21354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cI, b, cJ, cK, k, cL, cM, cN, cO, cP, ai, aT, N, cQ, O, cR int32
	var cS, cT, aj, cU, aU, aV, ak, P, cV, cW, cX, y, cY, cZ, aW, aX int32
	var c0, aY, c1, c2, c3, c4, c, c5, j, n, aZ, l, a0, al, f, am int32
	var an, ao, ap, c6, a1, aq, c7, ar, c8, c9, da, db, dc, dd, a2, de int32
	var df, dg, F, dh, di, a3, dj, dk, dl, dm, dn, a4, a5, p, do, dp int32
	var dq, dr, ds, dt, du, dv, a6, dw, Q, q, a7, a8, dx, dy, a9, dz int32
	var dA, dB, dC, r, ba, dD, dE, dF, dG, dH, dI, dJ, dK, dL, G, dM int32
	var bb, dN, dO, dP, dQ, bc, z, A, i, dR, bd, dS, dT, dU, dV, as int32
	var be, dW, dX, dY, dZ, bf, d0, d1, u, at, d2, bg, d3, d4, d5, bh int32
	var d6, bi, d7, d8, bj, au, bk, R, av, d9, ea, S, bl, B, h, T int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, U, el, bm, em, en, eo int32
	var ep, v, w, bn, V, W, eq, aw, bo, bp, bq, br, bs, X, er, ax int32
	var bt, bu, es, et, eu, ev, ew, d, ex, bv, ey, bw, ez, bx, eA, by int32
	var eB, eC, eD, eE, eF, bz, eG, ay, az, eH, eI, Y, bA, eJ, eK, eL int32
	var eM, eN, eO, C, Z, eP, bB, eQ, eR, eS, eT, bC, bD, eU, aA, bE int32
	var eV, eW, eX, eY, bF, bG, eZ, e0, e1, e2, bH, bI, e, bJ, bK, H int32
	var e3, e4, e5, bL, e6, bM, e7, e8, e9, fa, fb, fc, fd, aa, fe, aB int32
	var ff, fg, ab, bN, fh, bO, aC, aD, fi, bP, fj, fk, fl, fm, fn, fo int32
	var fp, fq, D, fr, bQ, fs, ft, fu, fv, bR, fw, fx, fy, fz, bS, fA int32
	var fB, fC, fD, bT, ac, bU, fE, bV, fF, fG, fH, fI, fJ, bW, ad, bX int32
	var E, I, fK, fL, fM, fN, bY, bZ, fO, s, fP, b0, b1, b2, b3, b4 int32
	var fQ, g, b5, J, b6, fR, t, ae, fS, fT, fU, af, b7, aE, fV, fW int32
	var fX, ag, b8, b9, fY, fZ, f0, ca, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, cb, cc, gb, gc, gd, ge, cd, gf, gg, gh, gi, gj, gk, gl int32
	var gm, ce, cf, cg, gn, gp, gq, ch, ci, cj, ck, gr, cl, gs, gt, cm int32
	var gu, gv, gw, gx, gy, cn, gz, gA, gB, gC, gD, gE, co, gF, gG, gH int32
	var gI, gJ, gK, gL, cp, gM, gN, gO, gP, gQ, gR, gS, gT, gU, cq, gV int32
	var gW, o int32
	var gX, gY, gZ, aF, aG, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int64
	var hb, hc, aH, aI, hd, aJ, he, hf, aK, cr, aL, cs, ct, cu, cv, cw int64
	var aM, cx, aN, cy, cz, aO, cA, cB, K, L, cC, cD, aP, x, hg, hh int64
	var hi, cE, hj, hk, aQ, aR, hl, aS, cF, cG, ah, hm, hn, ho, cH, hp int64
	_, _ = fZ, gl
	cI = m.G0
	b = cI - 416
	m.G0 = b
	if l1 == 0 {
		goto S
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if cJ&1 != 0 {
		goto T
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+88)))
	if cM&1 != 0 {
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ai = 2
	aT = *(*int32)(unsafe.Add(a, uint32(cN+cO<<(uint(ai)%32)+192)))
	if aT == 0 {
		ak = ai
		goto o
	}
	N = aT
U:
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if cQ != 25519080 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cS = Fn21690(m, cR, cP)
	a = m.M
	if cS == 0 {
		goto p
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(O)+28)))
	if cT&3 == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if cU != 0 {
		ak = aj
		goto o
	}
	if aj != 0 {
		goto V
	}
	aU = 81
W:
	P = aU
X:
	if P == 81 {
		goto H
	}
	if P != 0 {
		o = P
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+88)))
	cW = cV | 1
	*(*uint8)(unsafe.Add(a, uint32(k)+88)) = uint8(cW)
H:
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch cX {
	case 0:
		goto Y
	case 1:
		goto I
	case 2:
		goto Z
	default:
		o = 0
	}
b:
	m.G0 = b + 416
	return o
S:
	o = 2
	goto b
q:
	o = 0
	goto b
T:
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cK)
	goto q
o:
	P = ak
	goto X
aa:
	ak = ai
	goto o
p:
	aV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aV != 0 {
		N = aV
		goto U
	}
	goto aa
V:
	aU = aj
	goto W
d:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if gw != 1 {
		o = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 2
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	gy = gx | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(gy)
	cn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(cn)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(cn)+80)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+36))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+8)))
	if gC&48 != 0 {
		goto ab
	}
ac:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if gE&8 == 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if co != 0 {
		goto ad
	}
ae:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	if gH <= 0 {
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gJ = Fn21316(m, gI, l1, b+255, b+256)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ != 0 {
		goto c
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if gL&8 == 0 {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cp != 0 {
		goto af
	}
ag:
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	if gO <= 0 {
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+36))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gQ
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+348)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 256
	Fn21452(m, l1, l0, 8431344, b+96)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
c:
	Fn21353(m, k, l1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	Fn21658(m, l1, 3)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if cq != 0 {
		goto ah
	}
ai:
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+2076))
	*(*int32)(unsafe.Add(a, uint32(l1)+2076)) = gW & -17
	hp = *(*int64)(unsafe.Add(a, uint32(l1)+2216))
	*(*int64)(unsafe.Add(a, uint32(l1)+2216)) = hp + 1
	goto q
Z:
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(gv)
	goto q
aj:
	Fn21447(m, l1, 8437850, 0)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	o = 28
	goto b
I:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c5 != 0 {
		goto d
	}
	j = c + 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	l = c + 48
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a0 != 0 {
		goto ak
	}
	bc = l1 + 1056
	Fn22133(m, bc)
	a = m.M
	z = aZ
	A = 0
	i = bc
g:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dR&8 == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bd != 0 {
		goto al
	}
am:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if dU <= 0 {
		goto r
	}
	Fn21452(m, l1, l0, 8805954, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
r:
	as = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if be == as {
		u = as
		goto J
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dX = int32(*(*int8)(unsafe.Add(a, uint32(be)+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bf = Fn21984(m, l1, dW, dX, dY, dZ)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if bf == 0 {
		u = as
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d1 + 1
	u = bf
J:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if d2&8 == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bg != 0 {
		goto an
	}
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if d5 <= 0 {
		goto s
	}
	if u != 0 {
		goto ap
	}
	bh = 8817096
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bh
	Fn21452(m, l1, l0, 8570614, b+192)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
s:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if bi != 0 {
		goto ar
	}
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+2076))
	*(*int32)(unsafe.Add(a, uint32(l1)+2076)) = d8 & -17
	if u != 0 {
		goto at
	}
	if A != 0 {
		goto au
	}
	if z&1 == 0 {
		goto f
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fz&8 == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bS != 0 {
		goto av
	}
aw:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if fC <= 0 {
		goto t
	}
	Fn21452(m, l1, l0, 8395387, 0)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
t:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT == 0 {
		goto ax
	}
	ac = bT
	bU = 7
ay:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fE&8 == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bV != 0 {
		goto az
	}
aA:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	if fH <= 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn21452(m, l1, l0, 8949989, b+128)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
u:
	bW = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if bW != 0 {
		goto aB
	}
	ad = bU
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bX != 0 {
		ac = bX
		bU = ad
		goto ay
	}
	if ad != 0 {
		s = ad
		goto h
	}
f:
	E = l1 + 1056
	Fn22133(m, E)
	a = m.M
	aK = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I == 0 {
		goto K
	}
	cr = *(*int64)(unsafe.Add(a, uint32(I)+224))
	if 0 < cr {
		goto L
	}
	fK = *(*int32)(unsafe.Add(a, uint32(I)+232))
	if fK <= 0 {
		goto K
	}
	if cr != 0 {
		goto L
	}
	x = 0
k:
	if 0 <= x {
		goto aD
	}
	bY = l1 + 1056
	Fn22133(m, bY)
	a = m.M
	switch int32(1) {
	case 0:
		bZ = 1320
		goto M
	case 1:
		goto aE
	default:
		cE = 0
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	Fn21447(m, l1, 8531841, b+80)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	s = 28
h:
	fP = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if b0 != 0 {
		g = b0
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if b1 != 0 {
		g = b1
		goto l
	}
	if fP == 1 {
		goto aG
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if b3 != 0 {
		g = b3
		goto l
	}
	b4 = 12
aH:
	fQ = *(*int32)(unsafe.Add(a, uint32(b4+n)))
	g = fQ
l:
	b5 = 2
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if J == 0 {
		o = b5
		goto b
	}
	if g == 0 {
		o = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if b6 == 0 {
		goto aI
	}
	t = b6
aJ:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(ae)
	if g == J {
		goto aK
	}
	if g == 0 {
		af = ae
		goto v
	}
	if J == 0 {
		af = ae
		goto v
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	fT = *(*int32)(unsafe.Add(a, uint32(J)))
	if fS != fT {
		af = ae
		goto v
	}
	fU = Fn21690(m, g, J)
	a = m.M
	af = fU
v:
	b7 = af
aL:
	if b7 != 0 {
		goto w
	}
	aE = 0
	if g == t {
		goto aM
	}
	if g == 0 {
		ag = aE
		goto x
	}
	if t == 0 {
		ag = aE
		goto x
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	fW = *(*int32)(unsafe.Add(a, uint32(t)))
	if fV != fW {
		ag = aE
		goto x
	}
	fX = Fn21690(m, g, t)
	a = m.M
	ag = fX
x:
	b8 = ag
aN:
	if b8 != 0 {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	if fY&1 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	fZ = Fn21616(m, b+256, 160, 8561915, b - -64)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
w:
	ce = 9355702
	if t != 0 {
		goto aP
	}
	cf = ce
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+20)))
	gp = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if t != 0 {
		goto aR
	}
	ch = 9355702
	ci = ce
aS:
	cj = l1 + 1056
	Fn22133(m, cj)
	a = m.M
	switch int32(1) {
	case 0:
		ck = 1320
		goto N
	case 1:
		goto aT
	default:
		cH = 0
	}
aU:
	if uint32(s) <= 101 {
		goto aV
	}
	cl = 8589576
aW:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = cl
	*(*int64)(unsafe.Add(a, uint32(b+24))) = cH
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ci
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 256
	Fn21447(m, l1, 8570711, b)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+1580))
	if gt == 73 {
		goto aX
	}
	cm = s
aY:
	o = cm
	goto b
Y:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cY = Fn21693(m, l1)
	a = m.M
	gX = Fn21381(m, l1, cY)
	a = m.M
	if gX < 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l0
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+36))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = cZ
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+80)))
	if aW == 6 {
		goto aZ
	}
	aX = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = aX
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if c0&8 == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aY != 0 {
		goto a1
	}
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if c3 <= 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	Fn21452(m, l1, l0, 8431311, b+240)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
	goto I
aZ:
	aX = 3
	goto a0
a1:
	c1 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if c1 <= 0 {
		goto y
	}
	goto a2
a:
	return 0
aO:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(g)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	gl = Fn21616(m, b+256, 160, 8431102, b+48)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto w
a3:
	if cb == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cd != 0 {
		goto a4
	}
a5:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	if gh <= 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn21452(m, l1, l0, 8528739, b+112)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
z:
	Fn21655(m, l1, 3, ah, E)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto d
aD:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ca == 0 {
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(ca)+16)))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f5 = Fn21984(m, l1, f1, f2, f3, f4)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 0 {
		goto d
	}
	hj = *(*int64)(unsafe.Add(a, uint32(E)))
	hk = *(*int64)(unsafe.Add(a, uint32(l)))
	aQ = hj - hk
	if 9223372036854774 < aQ {
		goto a6
	}
	if aQ < -9223372036854774 {
		goto a7
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f9 = base.I32_div_s(f7-f8, int32(1000))
	aR = base.I64_extend_i32_s(f9) + aQ*1000
O:
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	cb = ga & 134217728
	hl = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aS = hl - aR
	if x < aS {
		goto a8
	}
	cF = aS
a9:
	cG = 0
	if cG < aS {
		goto ba
	}
	ah = cG
bb:
	if ah <= 0 {
		goto bc
	}
	goto a3
ak:
	al = 0
	f = a0
	am = j
	an = al
	ao = al
	ap = al
bd:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	a1 = c6 & 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a1)
	aq = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if aq != 0 {
		F = aq
		goto A
	}
	if a1 != 0 {
		F = aq
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+80))
	ar = Fn21305(m, c7, l1, l2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = ar
	switch ar {
	case 0:
		goto be
	default:
	case 8:
		goto bf
	}
bg:
	a2 = f + 80
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	if de == 0 {
		F = ar
		goto A
	}
	Fn21294(m, a2, l1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+88))
	F = dg
A:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = F
	if F != 0 {
		goto bh
	}
bi:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dh == 1 {
		goto bj
	}
	Q = ao + 1
	q = ap
bk:
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != 0 {
		f = a8
		am = a7
		an = an + 1
		ao = Q
		ap = q
		goto bd
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if dx == 0 {
		goto m
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dy&8 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if a9 != 0 {
		goto bl
	}
bm:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	if dB <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Q
	Fn21452(m, l1, l0, 8777541, b+224)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
m:
	r = l1 + 1056
	Fn22133(m, r)
	a = m.M
	if Q == 0 {
		goto bn
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ba == 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dE = int32(*(*int8)(unsafe.Add(a, uint32(ba)+16)))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dH = Fn21984(m, l1, dD, dE, dF, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		goto f
	}
	gY = *(*int64)(unsafe.Add(a, uint32(r)))
	gZ = *(*int64)(unsafe.Add(a, uint32(l)))
	aF = gY - gZ
	if 9223372036854774 < aF {
		goto bo
	}
	if aF < -9223372036854774 {
		goto bp
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dL = base.I32_div_s(dJ-dK, int32(1000))
	aG = base.I64_extend_i32_s(dL) + aF*1000
P:
	g0 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if aG < g0 {
		goto f
	}
	G = 0
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dM&8 == G {
		z = G
		A = q
		i = r
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bb != 0 {
		goto bq
	}
br:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if dP <= 0 {
		z = G
		A = q
		i = r
		goto g
	}
	Fn21452(m, l1, l0, 8453070, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	z = G
	A = q
	i = r
	goto g
bh:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	Q = ao
	q = ap + int32(uint32(dw)>>2)&1
	goto bk
bf:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	dd = dc | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+104)) = uint8(dd)
	goto bg
be:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if c9 == 1 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	goto bi
bs:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+104)))
	db = da | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+104)) = uint8(db)
	goto bt
bj:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if di&8 == 0 {
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if a3 != 0 {
		goto bu
	}
bv:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if dl <= 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an
	Fn21452(m, l1, l0, 8702011, b+208)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 == a4 {
		goto d
	}
	p = a5
bw:
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(p)+80))
	if dp != 0 {
		goto bx
	}
by:
	Fn21687(m, p+4)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn21687(m, p+8)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn21687(m, p+12)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[du].(func(*base.Module, int32))(m, p)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 != 0 {
		p = a6
		goto bw
	}
	goto d
bu:
	dj = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if dj <= 0 {
		goto B
	}
	goto bv
bx:
	Fn21294(m, p+80, l1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto by
bl:
	dz = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if dz <= 0 {
		goto m
	}
	goto bm
bn:
	z = aZ
	A = q
	i = r
	goto g
bo:
	aG = 9223372036854775807
	goto P
bp:
	aG = int64(-9223372036854775807 - 1)
	goto P
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if dN <= 0 {
		z = G
		A = q
		i = r
		goto g
	}
	goto br
al:
	dS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if dS <= 0 {
		goto r
	}
	goto am
an:
	d3 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if d3 <= 0 {
		goto s
	}
	goto ao
ap:
	bh = 8882701
	goto aq
ar:
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(d7)
	goto as
at:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bj == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if au == 0 {
		goto n
	}
	bk = bj - 1
	R = au
	av = 0
bz:
	d9 = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if d9 == 0 {
		goto bA
	}
	S = av
bB:
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if bl != 0 {
		R = bl
		av = S
		goto bz
	}
	if uint32(S) <= uint32(bk) {
		goto n
	}
	B = j
	h = au
	T = S
bC:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if eb != 0 {
		goto bD
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+104)))
	if ec&1 != 0 {
		goto bE
	}
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if ee != 0 {
		goto bF
	}
bG:
	Fn21687(m, h+4)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn21687(m, h+8)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Fn21687(m, h+12)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[ej].(func(*base.Module, int32))(m, h)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	U = T - 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if el&8 == 0 {
		v = B
		w = U
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bm != 0 {
		goto bH
	}
bI:
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if eo <= 0 {
		v = B
		w = U
		goto i
	}
	Fn21452(m, l1, l0, 8475608, 0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	v = B
	w = U
i:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn == 0 {
		goto n
	}
	if uint32(bk) < uint32(w) {
		B = v
		h = bn
		T = w
		goto bC
	}
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	W = b + 256
	eq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(W))) = eq
	aw = 6
	if V == aw {
		goto bJ
	}
	bo = 5
bK:
	if V == 3 {
		goto bL
	}
	bp = bo
bM:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bp
	bq = 6
	if V != bq {
		goto bN
	}
	br = 0
bO:
	if V == 3 {
		goto bP
	}
	bs = br
bQ:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bs
	X = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if uint32(X) <= 48 {
		goto bR
	}
	ax = 100
bS:
	if ax != 0 {
		s = ax
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	es = *(*int32)(unsafe.Add(a, uint32(c)+40))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ew = *(*int32)(unsafe.Add(a, _consts[135]))
	d = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, 1, 112)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if d == 0 {
		goto bT
	}
	bv = d + 4
	Fn21688(m, bv, ev)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bw = d + 8
	Fn21688(m, bw, eu)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(et)
	bx = d + 12
	Fn21688(m, bx, es)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+97)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g8
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bt
	by = d + 80
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = m.T0[bt].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, by, l1, eB, eC, eD, eE, d+16, eF, bu&255)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if bz == 0 {
		goto bU
	}
	if ay != 0 {
		goto bV
	}
bW:
	Fn21687(m, bv)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	Fn21687(m, bw)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn21687(m, bx)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[eN].(func(*base.Module, int32))(m, d)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	C = bz
	Z = 0
C:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if eP&8 == 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bB != 0 {
		goto bX
	}
bY:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	if eS <= 0 {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
	if at == 1 {
		goto bZ
	}
	bC = 9174563
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	if eT != 0 {
		goto b1
	}
	bD = 8438425
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD
	Fn21452(m, l1, l0, 8959040, b+176)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
D:
	if C != 0 {
		s = C
		goto h
	}
	aA = j
b3:
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bE != 0 {
		aA = bE
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = Z
	g9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ha
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = at
	goto e
bA:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(R)+104)))
	S = av + (ea^-1)&1
	goto bB
bD:
	v = h
	w = T
	goto i
bE:
	v = h
	w = T
	goto i
bF:
	Fn21294(m, h+80, l1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto bG
bH:
	em = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if em <= 0 {
		v = B
		w = U
		goto i
	}
	goto bI
bJ:
	bo = aw
	goto bK
bL:
	bp = aw
	goto bM
bN:
	br = 17
	goto bO
bP:
	bs = bq
	goto bQ
bR:
	if X != 0 {
		goto b4
	}
b5:
	ax = 0
	goto bS
b4:
	er = *(*int32)(unsafe.Add(a, uint32(u)+24))
	base.MemoryCopy(m, b+272, er, X)
	goto b5
bT:
	C = 27
	Z = 0
	goto C
bU:
	az = 0
	if ay == az {
		goto b6
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = ay
b7:
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = eI
	bA = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if bA != 0 {
		Y = bA
		goto b7
	}
	C = az
	Z = d
	goto C
b6:
	C = az
	Z = d
	goto C
bV:
	Fn21294(m, by, l1)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto bW
bX:
	eQ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if eQ <= 0 {
		goto D
	}
	goto bY
bZ:
	bC = 9183343
	goto b0
b1:
	bD = 8436145
	goto b2
au:
	hb = *(*int64)(unsafe.Add(a, uint32(i)))
	hc = *(*int64)(unsafe.Add(a, uint32(l)))
	aH = hb - hc
	if 9223372036854774 < aH {
		goto b8
	}
	if aH < -9223372036854774 {
		goto b9
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = base.I32_div_s(eV-eW, int32(1000))
	aI = base.I64_extend_i32_s(eX) + aH*1000
Q:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	bF = eY & 134217728
	hd = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aJ = hd - aI
	if aJ <= 0 {
		goto ca
	}
	if bF == 0 {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bR != 0 {
		goto cb
	}
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn21450(m, l1, 8528777, b+160)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
R:
	Fn21655(m, l1, 3, aJ, i)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto f
b8:
	aI = 9223372036854775807
	goto Q
b9:
	aI = int64(-9223372036854775807 - 1)
	goto Q
ca:
	if bF == 0 {
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bG != 0 {
		goto cd
	}
ce:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	if e1 <= 0 {
		goto E
	}
	Fn21452(m, l1, l0, 8817752, 0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
E:
	bH = j
	bI = -1
cf:
	e = *(*int32)(unsafe.Add(a, uint32(bH)))
	if e == 0 {
		goto f
	}
	bJ = bI + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	if bK&4 == 0 {
		bH = e
		bI = bJ
		goto cf
	}
	H = e + 80
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if e3 != 0 {
		goto cg
	}
	bL = bK
ch:
	e6 = bL & 250
	*(*uint8)(unsafe.Add(a, uint32(e)+104)) = uint8(e6)
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = bM
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bM
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+97)))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+84))
	aa = m.T0[fd].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, H, l1, e7, e8, e9, fa, e+16, fb, fc)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if aa == 0 {
		goto ci
	}
cj:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fr&8 == 0 {
		goto F
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bQ != 0 {
		goto ck
	}
cl:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if fu <= 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bJ
	Fn21452(m, l1, l0, 8959664, b+144)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
F:
	if aa != 0 {
		s = aa
		goto h
	}
	he = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l))) = hf
	goto e
cd:
	eZ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if eZ <= 0 {
		goto E
	}
	goto ce
cg:
	Fn21294(m, H, l1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	bL = e5
	goto ch
ci:
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if aB != 0 {
		goto cm
	}
cn:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	bO = fh & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(bO)
	aC = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if aC != 0 {
		D = aC
		goto j
	}
	if bO != 0 {
		D = aC
		goto j
	}
	aD = Fn21305(m, aB, l1, b+256)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aD
	switch aD {
	case 0:
		goto co
	default:
	case 8:
		goto cp
	}
cq:
	fo = *(*int32)(unsafe.Add(a, uint32(H)))
	if fo == 0 {
		D = aD
		goto j
	}
	Fn21294(m, H, l1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(e)+88))
	D = fq
j:
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = D
	goto cj
cm:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = aB
cr:
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(ff)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = fg
	bN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bN != 0 {
		ab = bN
		goto cr
	}
	goto cn
cp:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	fn = fm | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+104)) = uint8(fn)
	goto cq
co:
	bP = 0
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if fj != 1 {
		D = bP
		goto j
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+104)))
	fl = fk | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+104)) = uint8(fl)
	D = bP
	goto j
ck:
	fs = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if fs <= 0 {
		goto F
	}
	goto cl
cb:
	fw = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if fw <= 0 {
		goto R
	}
	goto cc
av:
	fA = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if fA <= 0 {
		goto t
	}
	goto aw
ax:
	s = 7
	goto h
az:
	fF = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if fF <= 0 {
		goto u
	}
	goto aA
aB:
	ad = bW
	goto aC
G:
	x = aP
	goto k
K:
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 7 <= uint32(fM) {
		goto cs
	}
	cv = 0
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+928))
	if cw <= cv {
		goto ct
	}
	aM = cw
cu:
	cx = Fn21709(m, l1, E, 2)
	a = m.M
	if aM == cx {
		goto cv
	}
	aN = aM - cx
cw:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	if cy == 0 {
		K = cv
		L = aN
		goto cx
	}
	cz = aN
	aO = cy
cy:
	cA = Fn21709(m, l1, E, 1)
	a = m.M
	if cA == aO {
		goto cz
	}
	cB = aO - cA
cA:
	K = cB
	L = cz
cx:
	if L == 0 {
		goto cB
	}
	if L < K {
		goto cC
	}
	cC = K
cD:
	if K == 0 {
		goto cE
	}
	cD = cC
cF:
	aP = cD
	goto G
L:
	aL = *(*int64)(unsafe.Add(a, uint32(I)+256))
	if aL <= 0 {
		aP = aK
		goto G
	}
	fL = Fn21693(m, l1)
	a = m.M
	cs = Fn22134(m, fL, I+224)
	a = m.M
	if aL == cs {
		goto cG
	}
	ct = aL - cs
cH:
	x = ct
	goto k
cG:
	ct = -1
	goto cH
cs:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	if cu == 0 {
		goto cI
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1029)))
	if fN&1 == 0 {
		cz = aK
		aO = cu
		goto cy
	}
	aP = aK
	goto G
cI:
	x = 0
	goto k
ct:
	aM = 300000
	goto cu
cv:
	aN = -1
	goto cw
cz:
	cB = -1
	goto cA
cB:
	x = K
	goto k
cC:
	cC = L
	goto cD
cE:
	cD = L
	goto cF
M:
	hg = Fn22135(m, bY, l1+1072)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(l1+bZ)))
	hi = base.I64_div_s(hg-hh, int64(1000))
	cE = hi
	goto aF
aE:
	bZ = 1328
	goto M
aG:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if b2 != 0 {
		g = b2
		goto l
	}
	b4 = 20
	goto aH
aI:
	fR = *(*int32)(unsafe.Add(a, uint32(n)+180))
	t = fR
	goto aJ
aK:
	b7 = 1
	goto aL
aM:
	b8 = 1
	goto aN
a6:
	aR = 9223372036854775807
	goto O
a7:
	aR = int64(-9223372036854775807 - 1)
	goto O
a8:
	cF = x
	goto a9
ba:
	ah = cF
	goto bb
bc:
	if cb == 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cc != 0 {
		goto cJ
	}
cK:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if gd <= 0 {
		goto e
	}
	Fn21452(m, l1, l0, 8788233, 0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto e
cJ:
	gb = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if gb <= 0 {
		goto e
	}
	goto cK
a4:
	gf = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if gf <= 0 {
		goto z
	}
	goto a5
aP:
	cf = 9290129
	goto aQ
aR:
	gq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ch = gq
	ci = 9298503
	goto aS
N:
	hm = Fn22135(m, cj, l1+1072)
	a = m.M
	hn = *(*int64)(unsafe.Add(a, uint32(l1+ck)))
	ho = base.I64_div_s(hm-hn, int64(1000))
	cH = ho
	goto aU
aT:
	ck = 1328
	goto N
aV:
	gr = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[136])))
	cl = gr
	goto aW
aX:
	cm = 28
	goto aY
ab:
	Fn21702(m, l1, 6)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto ac
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if gF <= 0 {
		goto c
	}
	goto ae
af:
	gM = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if gM <= 0 {
		goto c
	}
	goto ag
ah:
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(gV)
	goto ai
}
func Fn21628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, e, i, b7, b8, b, b9, ca, cb, ay, N, cc, az, cd, O, ce int32
	var P, cf, g, d, cg, ch, ci, c, f, cj, aA, C, ck, aB, cl, Q int32
	var R, cm, cn, co, cp, aC, S, r, T, u, aD, U, aE, aF, D, E int32
	var aG, aH, cq, aI, cr, V, aJ, aK, aL, aM, F, aN, aO, cs, ct, cu int32
	var cv, k, aP, cw, W, cx, aQ, aR, j, aS, aT, G, aU, l, X, n int32
	var aV, v, aW, o, Y, p, aX, w, aY, s, Z, x, aa, cy, aZ, cz int32
	var cA, ab, a0, cB, a1, cC, a2, a3, a4, a5, a6, a7, a8, H, a9, ba int32
	var ac, bb, ad, cD, bc, cE, cF, ae, bd, cG, cH, cI, be, cJ, cK, af int32
	var bf, cL, cM, cN, bg, cO, cP, ag, bh, cQ, bi, cR, ah, bj, cS, y int32
	var bk, bl, bm, bn, bo, bp, I, bq, br, ai, bs, cT, cU, aj, cV, bt int32
	var cW, cX, ak, cY, cZ, bu, c0, c1, bv, bw, c2, c3, c4, c5, z, bx int32
	var by, c6, al, bz, c7, c8, c9, da, db, dc, bA, dd, de, df, J, am int32
	var dg, an, dh, di, dj, dk, bB, dl, dm, dn, bC, bD, do, dp, dq, dr int32
	var ds, dt, du, q, A, h, ao, dv, dw, ap, bE, dx, bF, bG, dy, dz int32
	var aq, bH, dA, bI, dB, bJ, dC, dD, ar, bK, dE, B, bL, bM, bN, bO int32
	var bP, bQ, K, bR, bS, as, bT, bU, at, dF, dG, au, dH, dI, dJ, dK int32
	var dL, dM, dN, bV, t, bW, dO, L int32
	var bX, bY, av, bZ, dP, b0, dQ, aw, b1, dR, b2, b3, ax, b4, dS, b5 int64
	b6 = m.G0
	e = b6 - 32
	m.G0 = e
	i = l1 * l2
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+2080))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	b = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b9 != 0 {
		t = i
		goto g
	}
	if i == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if ca != 0 {
		goto n
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32((cb-48)&255) < 10 {
		goto E
	}
	ay = 1
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
G:
	N = 0
H:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N))))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cc)
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if az == 0 {
		goto I
	}
	g = az
J:
	d = g + 96
	cg = Fn22102(m, d, e+15, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto d
	}
	if cg != 0 {
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ci - 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	t = i + 1
g:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bW == 0 {
		L = t
		goto j
	}
	Fn21623(m, bW)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	L = t
j:
	m.G0 = e + 32
	return L
n:
	if i != 0 {
		goto G
	}
	L = 0
	goto j
E:
	ay = 2
	goto F
N:
	L = i
	goto j
I:
	cd = *(*int32)(unsafe.Add(a, _consts[135]))
	O = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, 1, 112)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	if O == 0 {
		goto O
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bX
	P = O + 96
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 10000
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = bX
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = cf
	goto J
d:
	return 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27
	t = i
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 27
	t = i
	goto g
a:
	bV = N + 1
	if bV != i {
		N = bV
		goto H
	}
	goto N
o:
	Fn21629(m, l3, g)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 87
	t = i
	goto g
P:
	if 10 <= uint32((c-48)&255) {
		goto b
	}
	goto a
Q:
	if uint32((c-48)&255) < 10 {
		goto a
	}
	goto b
R:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch dG {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 3
	goto a
M:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	ao = h & 255
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch dv {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto R
	default:
		goto a
	}
L:
	c = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	f = c & 255
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cj {
	case 0:
		goto Y
	case 1:
		goto k
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	case 9:
	default:
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch dg {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	case 4:
		goto ak
	case 5:
		goto al
	case 6:
		goto am
	case 7:
		goto an
	default:
		goto a
	}
af:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch c6 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
		goto a
	}
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cX {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	case 4:
		goto av
	case 5:
		goto aw
	default:
		goto a
	}
ad:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cP {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
		goto a
	}
ac:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cK {
	case 0:
		goto az
	case 1:
		goto aA
	default:
		goto a
	}
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cF {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		goto a
	}
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cA {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
		goto a
	}
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = cw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if uint32(W) <= 9 {
		goto aF
	}
	if W != 10 {
		goto a
	}
	if c != 32 {
		goto b
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+10)) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = aP + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aS != 45 {
		goto aG
	}
	aT = aQ
aH:
	if aS == 114 {
		goto aI
	}
	G = aT
aJ:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aU == 45 {
		l = G
		goto q
	}
	if aU == 119 {
		goto aK
	}
	l = G | 16777216
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	switch X - 115 {
	case 0:
		goto aL
	case 1, 2, 3, 4:
		goto r
	case 5:
		goto aM
	default:
	}
	if X == 45 {
		n = l
		goto h
	}
	if X != 83 {
		goto r
	}
	n = l | 2048
h:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if aV == 45 {
		v = n
		goto s
	}
	if aV == 114 {
		goto aN
	}
	v = n | 16777216
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aW == 45 {
		o = v
		goto t
	}
	if aW == 119 {
		goto aO
	}
	o = v | 16777216
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	switch Y - 115 {
	case 0:
		goto aP
	case 1, 2, 3, 4:
		goto u
	case 5:
		goto aQ
	default:
	}
	if Y == 45 {
		p = o
		goto i
	}
	if Y != 83 {
		goto u
	}
	p = o | 1024
i:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if aX == 45 {
		w = p
		goto v
	}
	if aX == 114 {
		goto aR
	}
	w = p | 16777216
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if aY == 45 {
		s = w
		goto w
	}
	if aY == 119 {
		goto aS
	}
	s = w | 16777216
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch Z - 116 {
	case 0:
		goto aT
	case 1, 2, 3:
		goto b
	case 4:
		goto aU
	default:
	}
	if Z == 45 {
		x = s
		goto l
	}
	if Z != 84 {
		goto b
	}
	x = s | 512
l:
	if 16777215 < uint32(x) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = x
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = cy | 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	goto p
k:
	switch f - 45 {
	case 0:
		k = 0
		goto c
	default:
		goto b
	case 23:
		goto aV
	case 53:
		goto aW
	case 54:
		goto aX
	case 55:
		goto aY
	case 63:
		goto aZ
	case 67:
		goto a0
	case 70:
		goto a1
	}
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch ck {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
e:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cv != 1 {
		goto a
	}
	goto k
a3:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 1
	switch f - 10 {
	case 0:
		goto a4
	default:
		goto e
	case 3:
		goto a5
	}
a2:
	if c != 116 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
		goto k
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl + aB
	goto e
a4:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+C))) = uint8(cp)
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if aC == 0 {
		goto a6
	}
	S = 9292079
	r = C
	T = 5
	u = aC
a7:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if u != aD {
		D = r
		E = u
		goto m
	}
	if aD == 0 {
		D = r
		E = u
		goto m
	}
	if T == 0 {
		D = r
		E = u
		goto m
	}
	U = 1
	aE = r + U
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aF != 0 {
		S = S + U
		r = aE
		T = T - U
		u = aF
		goto a7
	}
	D = aE
	E = 0
m:
	aG = D
	aH = E
a8:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aH-cq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C + 6
	aI = e + 16
	cr = *(*int32)(unsafe.Add(a, uint32(aI)))
	V = cr
a9:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(aJ != 32)&base.B2i32(aJ != 9) == 0 {
		goto ba
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32((aM-48)&255) <= 9 {
		goto bb
	}
	aO = aM
bc:
	if aO&255 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cs != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto e
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	if aA == 0 {
		goto e
	}
	R = aA - 1
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(R) <= uint32(cm) {
		goto bf
	}
bg:
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(cn+R))) = uint8(co)
	goto bg
a6:
	aG = C
	aH = 0
	goto a8
ba:
	aK = V + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK
	V = aK
	goto a9
bb:
	F = aL + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((aN-48)&255) < 10 {
		F = F + 1
		goto bh
	}
	aO = aN
	goto bc
bd:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(cu)
	goto be
c:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	goto a
aV:
	k = 7
	goto c
aW:
	k = 3
	goto c
aX:
	k = 4
	goto c
a1:
	k = 6
	goto c
a0:
	k = 5
	goto c
aZ:
	k = 2
	goto c
aY:
	k = 1
	goto c
aF:
	cx = Fn27941(m, 9030137, c, 9)
	a = m.M
	if cx == 0 {
		goto b
	}
	goto a
aG:
	aT = 16777216
	goto aH
aI:
	G = 256
	goto aJ
aK:
	l = G | 128
	goto q
r:
	n = l | 16777216
	goto h
aL:
	n = l | 2112
	goto h
aM:
	n = l | 64
	goto h
aN:
	v = n | 32
	goto s
aO:
	o = v | 16
	goto t
u:
	p = o | 16777216
	goto i
aP:
	p = o | 1032
	goto i
aQ:
	p = o | 8
	goto i
aR:
	w = p | 4
	goto v
aS:
	s = w | 2
	goto w
aT:
	x = s | 513
	goto l
aU:
	x = s | 1
	goto l
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + 1
	if c != 32 {
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = cz + cB
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a1
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+a0))) = uint8(cC)
	a2 = e + 28
	a3 = e + 16
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = bY
	a4 = 8
	a5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32((a6-58)&255) < 246 {
		ac = a4
		goto x
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[138]))))
	if a7 == 0 {
		ac = a4
		goto x
	}
	a8 = a7
	H = a5 + 1
	av = bY
bi:
	bZ = base.I64_extend_i32_u(a8) & 15
	dP = base.I64_div_s(2147483647-bZ, int64(10))
	if dP < av {
		goto bj
	}
	b0 = av*10 + bZ
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32((a9-58)&255) < 246 {
		goto bk
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[138]))))
	if ba != 0 {
		a8 = ba
		H = H + 1
		av = b0
		goto bi
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(a2))) = H
	*(*int64)(unsafe.Add(a, uint32(a3))) = b0
	ac = 0
x:
	bb = ac
bl:
	if bb == 0 {
		goto bm
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
aD:
	if c == 32 {
		goto a
	}
	if 9 < uint32((c-48)&255) {
		goto b
	}
	if aZ == 0 {
		goto b
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ - ab
	goto a
bj:
	bb = 7
	goto bl
bm:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*uint32)(unsafe.Add(a, uint32(ad)+40)) = uint32(dQ)
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cD | 128
	goto bn
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + 1
	if c != 32 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(cE+cG+bd))) = uint8(cH)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 5
	cI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
aB:
	if c == 32 {
		goto a
	}
	if bc == 0 {
		goto a
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc - ae
	goto a
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + 1
	if c != 32 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ+cL+bf))) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 6
	cN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
az:
	if c == 32 {
		goto a
	}
	if be == 0 {
		goto a
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be - af
	goto a
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh + 1
	if c != 32 {
		goto Q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = cO + cQ
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bi
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+bh))) = uint8(cR)
	ah = e + 28
	bj = e + 16
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	y = cS
bo:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(bk != 32)&base.B2i32(bk != 9) == 0 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	bm = 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((bn-58)&255) < 246 {
		ai = bm
		goto y
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[138]))))
	if bo == 0 {
		ai = bm
		goto y
	}
	bp = bo
	I = y + 1
	aw = 0
bq:
	b1 = base.I64_extend_i32_u(bp) & 15
	dR = base.I64_div_u_s(b1^9223372036854775806, int64(10))
	if dR < aw {
		goto br
	}
	b2 = aw*10 + b1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 246 <= uint32((bq-58)&255) {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(ah))) = I
	*(*int64)(unsafe.Add(a, uint32(bj))) = b2
	ai = 0
y:
	bs = ai
bu:
	if bs != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if cU != 0 {
		goto z
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if b3 == 9223372036854775807 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = b3
	cV = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = cV | 64
z:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
ax:
	if c == 32 {
		goto a
	}
	if 9 < uint32((c-48)&255) {
		goto b
	}
	if bg == 0 {
		goto b
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg - ag
	goto a
bp:
	bl = y + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl
	y = bl
	goto bo
br:
	bs = 7
	goto bu
bs:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[138]))))
	if br != 0 {
		bp = br
		I = I + 1
		aw = b2
		goto bq
	}
	goto bt
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	goto a
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw + 1
	if c == 32 {
		goto bv
	}
	if 245 < uint32((c-58)&255) {
		goto a
	}
	if 229 < uint32((c&-33-91)&255) {
		goto a
	}
	switch f - 46 {
	case 0, 12:
		goto a
	default:
		goto b
	}
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1 + 1
	if c == 32 {
		goto a
	}
	bv = 5
	if uint32((c-48)&255) < 10 {
		z = bv
		goto f
	}
	if uint32((c&-33-65)&255) < 26 {
		z = bv
		goto f
	}
	goto b
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c0 + 1
	if c == 32 {
		goto bw
	}
	if uint32((c-48)&255) < 10 {
		goto a
	}
	if uint32((c-97)&255) < 26 {
		goto a
	}
	if c == 46 {
		goto a
	}
	if uint32((c-91)&255) < 230 {
		goto b
	}
	goto a
at:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ + 1
	if c == 32 {
		goto a
	}
	bu = 3
	if uint32((c-48)&255) < 10 {
		z = bu
		goto f
	}
	if uint32((c&-33-65)&255) < 26 {
		z = bu
		goto f
	}
	goto b
as:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY + 1
	if c == 32 {
		goto bx
	}
	if uint32((c-48)&255) < 10 {
		goto a
	}
	if uint32((c-97)&255) < 26 {
		goto a
	}
	if c == 46 {
		goto a
	}
	if uint32((c-91)&255) < 230 {
		goto b
	}
	goto a
ar:
	if c == 32 {
		goto a
	}
	if uint32((c-48)&255) < 10 {
		goto A
	}
	if uint32((c-97)&255) < 26 {
		goto A
	}
	if 25 < uint32((c-65)&255) {
		goto b
	}
A:
	if bt == 0 {
		goto b
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt - ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	goto a
B:
	z = 0
	goto f
by:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8
	goto B
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(cW+c2+bw))) = uint8(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c5 != 2 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	goto B
aq:
	if c != 10 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bA = 1
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(db+(by+dc)-bA))) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = de
	Fn21629(m, l3, g)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto d
	}
	goto a
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz + 1
	switch f - 10 {
	case 0:
		goto bz
	default:
		goto a
	case 3:
		goto bA
	}
ao:
	if c == 32 {
		goto a
	}
	if bx == 0 {
		goto a
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx - al
	goto a
bz:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(by+c7+bz))) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c9
	Fn21629(m, l3, g)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto d
	}
	goto a
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	goto a
an:
	if c != 10 {
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(dr+(am+ds)-1))) = uint8(dt)
	du = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du
	goto o
am:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD + 1
	switch f - 10 {
	case 0:
		goto bB
	default:
		goto a
	case 3:
		goto bC
	}
al:
	if J == 0 {
		goto b
	}
	switch f - 10 {
	case 0, 3:
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J - bC
	goto a
ak:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = dk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	switch f - 10 {
	case 0, 3:
		goto b
	default:
	case 22:
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
aj:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj + 1
	if f != 62 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	goto a
ai:
	di = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di + 1
	if f != 45 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	goto a
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dh + 1
	switch f - 10 {
	case 0, 3:
		goto b
	default:
		goto a
	case 22:
		goto bG
	}
ag:
	if c == 32 {
		goto a
	}
	if J == 0 {
		goto a
	}
	an = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J - an
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
bF:
	switch f - 10 {
	case 0, 3:
		goto b
	default:
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
bE:
	switch f - 10 {
	case 0, 3:
		goto b
	default:
		goto bI
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	dl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(am+dl+bB-4))) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
bB:
	do = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(am+do+bD))) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dq
	goto o
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	goto a
X:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch dz {
	case 0:
		goto bJ
	case 1:
		goto bK
	default:
		goto a
	}
W:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE + 1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch dx {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
		goto a
	}
V:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = dw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	if uint32(ap) <= 8 {
		goto bN
	}
	if h != 32 {
		goto b
	}
	if ap != 9 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	goto a
bN:
	if 63 < uint32(h) {
		goto b
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(h))%64)&287984085547089921 == 0 {
		goto b
	}
	goto a
bM:
	if h == 32 {
		goto bO
	}
	dy = Fn27941(m, 9158087, h, 15)
	a = m.M
	if dy == 0 {
		goto b
	}
	goto a
bL:
	if ao == 9 {
		goto a
	}
	if ao == 32 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
bO:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF+A+bE))) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 2
	goto a
bK:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + 1
	if h != 32 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(A+dA+bH))) = uint8(bI)
	dB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bJ = A + dB
	dC = Fn27948(m, 9154444, bJ)
	a = m.M
	if dC == bI {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bJ
	ar = e + 16
	bK = g + 32
	dE = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = dE
bQ:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(bL != 32)&base.B2i32(bL != 9) == 0 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(bK))) = 0
	bN = 8
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32((bO-58)&255) < 246 {
		as = bN
		goto C
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[138]))))
	if bP == 0 {
		as = bN
		goto C
	}
	bQ = bP
	K = B + 1
	ax = 0
bS:
	b4 = base.I64_extend_i32_u(bQ) & 15
	dS = base.I64_div_u_s(b4^9223372036854775806, int64(10))
	if dS < ax {
		goto bT
	}
	b5 = ax*10 + b4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 246 <= uint32((bR-58)&255) {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(ar))) = K
	*(*int64)(unsafe.Add(a, uint32(bK))) = b5
	as = 0
C:
	bT = as
bW:
	if bT != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = 0
	at = bU
bX:
	dF = *(*int32)(unsafe.Add(a, uint32(at)+64))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = dF | 64
	goto p
bJ:
	if h == 32 {
		goto a
	}
	if q == 0 {
		goto a
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q - aq
	goto a
bP:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = dD
	goto bX
bR:
	bM = B + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bM
	B = bM
	goto bQ
bT:
	bT = 7
	goto bW
bU:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[138]))))
	if bS != 0 {
		bQ = bS
		K = K + 1
		ax = b5
		goto bS
	}
	goto bV
D:
	Fn21629(m, l3, g)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	goto a
U:
	if h != 10 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dL
	goto D
T:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH + 1
	if q == 0 {
		goto b
	}
	switch ao - 10 {
	case 0:
		goto bY
	default:
		goto a
	case 3:
		goto bZ
	}
S:
	if h == 32 {
		goto a
	}
	if q == 0 {
		goto a
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q - au
	goto a
bY:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dJ
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(q+A-1))) = uint8(dK)
	goto D
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(q+A-1))) = uint8(dI)
	goto a
}
func Fn23470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var eZ, b, e0, e1, bR, e2, e3, O, as, bS, bT, at, k, d, P, x int32
	var y, z, f, bU, e4, l, bV, e5, au, e6, n, e7, bW, av, Q, bX int32
	var bY, aw, bZ, b0, b1, ax, b2, ay, az, e8, e9, b3, fa, R, b4, b5 int32
	var fb, b6, fc, fd, fe, ff, fg, fh, b7, b8, fi, fj, fk, fl, aA, fm int32
	var fn, fo, b9, S, fp, fq, ca, fr, fs, ft, fu, cb, fv, T, cc, cd int32
	var fw, ce, fx, fy, fz, fA, fB, fC, cf, cg, fD, fE, ch, ci, fF, fG int32
	var aB, aC, aD, fH, o, fI, cj, aE, U, ck, cl, aF, cm, cn, co, aG int32
	var cp, aH, aI, fJ, fK, aJ, cq, fL, fM, fN, fO, fP, g, aK, aL, cr int32
	var aM, fQ, V, fR, aN, aO, fS, A, cs, aP, ct, fT, aQ, W, aR, cu int32
	var cv, cw, p, fU, cx, aS, fV, B, fW, aT, aU, cy, cz, aV, cA, aW int32
	var cB, cC, cD, cE, cF, C, cG, cH, cI, fX, fY, cJ, fZ, cK, cL, f0 int32
	var f1, f2, q, f3, cM, aX, f4, aY, cN, f5, cO, f6, f7, f8, f9, ga int32
	var gb, cP, cQ, gc, gd, cR, c, ge, cS, gf, gg, gh, gi, gj, cT, gk int32
	var X, cU, cV, gl, cW, gm, gn, gp, gq, gr, gs, cX, cY, gt, gu, cZ int32
	var i, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, aZ, c0, a0 int32
	var gH, c1, Y, gI, c2, a1, gJ, c3, Z, a2, c4, gK, a3, c5, c6, c7 int32
	var a4, c8, aa, gL, c9, da, ab, db, a5, dc, a6, gM, dd, ac, gN, de int32
	var a7, gO, df, ad, a8, dg, gP, a9, dh, di, dj, ba, dk, ae, gQ, dl int32
	var dm, af, dn, gR, gS, gT, do, gU, gV, gW, dp, gX, ag, dq, dr, gY int32
	var ds, gZ, g0, g1, g2, g3, g4, dt, du, g5, g6, D, dv, g7, g8, dw int32
	var dx, ah, g9, ha, dy, hb, hc, hd, he, dz, hf, ai, dA, dB, hg, dC int32
	var hh, hi, hj, hk, hl, hm, dD, dE, hn, ho, hp, dF, dG, bb, hq, bc int32
	var hr, hs, ht, dH, hu, dI, j, dJ, bd, dK, hv, be, hw, dL, hx, hy int32
	var hz, hA, hB, hC, dM, dN, aj, dO, hD, dP, r, dQ, bf, dR, dS, dT int32
	var hE, ak, bg, bh, hF, hG, hH, hI, bi, dU, hJ, bj, dV, hK, dW, hL int32
	var s, dX, bk, dY, dZ, hM, t, hN, d0, d1, hO, bl, d2, hP, hQ, hR int32
	var hS, bm, d3, hT, hU, hV, hW, hX, hY, d4, hZ, h0, h1, h2, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, d5, ie, d6, E, bn, ig, h int32
	var ih, e, ii, d7, ij, ik, il, u, im, in, d8, al, bo, F, io, d9 int32
	var ip, bp, bq, iq, br, bs, ir, G, ea, bt, eb, is, bu, am, ec, ed int32
	var bv, ee, ef, eg, v, it, eh, bw, iu, H, iv, bx, by, ei, ej, bz int32
	var ek, bA, el, em, en, eo, ep, I, eq, er, J, es, iw, bB, bC, ix int32
	var bD, bE, iy, K, et, bF, eu, iz, bG, an, ev, ew, bH, ex, ey, ez int32
	var w, iA, eA, bI, iB, L, iC, bJ, bK, eB, eC, bL, eD, bM, eE, eF int32
	var eG, eH, eI, N, eJ, eK, eL, bN, eM, eN, eO, eP, bO, iD, iE, eQ int32
	var iF, iG, iH, bP, eR, iI, iJ, iK, iL, ao, ap, aq, iM, iN, iO, iP int32
	var iQ, iR, iS, eS, iT, iU int32
	var iV, eT, iW, eU, bQ, iX, eV, ar, iY, iZ float64
	var eW, eX, eY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fe, fi, fs, fz, fD, fJ, fN, f8, gc, gh, gp, gt, gF, gS, gV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = g1, g5, hc, hj, hn, hz, hW, h0, h2, h8, ia, iD, iK, iT
	eZ = m.G0
	b = eZ - 416
	m.G0 = b
	e0 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < e0 {
		goto h
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	bR = e1 + l1<<4
	e2 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+8)))
	O = l0 + 76
	as = 120
	bS = l2 + as
	bT = 8
	at = l2 + bT
	k = l0 + as
	d = l0 + 112
	P = b + 6
	x = l1
	y = l7
	z = e2 + e3
B:
	f = x + 1
	bU = f << 4
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	l = bU + e4
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = e5 - z
	e6 = m.G0
	n = e6 - 16
	m.G0 = n
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	av = base.I32_extend16_s(bW)
	if av < 0 {
		goto C
	}
	Q = av >> 5
D:
	if z < Q {
		goto E
	}
	bX = Q
F:
	bY = 0
	if bY <= z {
		goto G
	}
	aw = bY
H:
	if bW&17 == 0 {
		goto I
	}
J:
	ay = -2
	az = l0 + 126
k:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az + aw<<1
	e8 = Fn26636(m, b, 0, n+12, ay)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e9
	m.G0 = n + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if R&2 != 0 {
		goto K
	}
	b4 = fa
L:
	if R&17 != 0 {
		goto M
	}
	b5 = b4
N:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R < 0 {
		goto O
	}
	b6 = R >> 5
P:
	fc = *(*int32)(unsafe.Add(a, uint32(b3)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	fe = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, b3, b5, b6)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if b7 < 0 {
		goto Q
	}
	b8 = b7 >> 5
R:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = fg + b8
	fi = Fn26647(m, b)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if bV == 1 {
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	aA = fk + fl
	switch bV - 4 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		ao = f
		ap = y
		aq = aA
	}
i:
	iM = *(*int32)(unsafe.Add(a, uint32(l8)))
	if iM <= 0 {
		x = ao
		y = ap
		z = aq
		goto B
	}
h:
	m.G0 = b + 416
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l8))) = eS
	iT = Fn26647(m, b+352)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto h
m:
	eS = 1
	goto l
U:
	iQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	m.T0[iR].(func(*base.Module, int32))(m, ah)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	iN = *(*int32)(unsafe.Add(a, uint32(S)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	m.T0[iO].(func(*base.Module, int32))(m, S)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Q = e7
	goto D
E:
	bX = z
	goto F
G:
	aw = bX
	goto H
I:
	bZ = Q - aw
	if au < bZ {
		goto W
	}
	b0 = bZ
X:
	b1 = 0
	if b1 <= au {
		goto Y
	}
	ax = b1
Z:
	if av&2 != 0 {
		goto aa
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b2 != 0 {
		ay = ax
		az = b2
		goto k
	}
	goto J
W:
	b0 = au
	goto X
Y:
	ax = b0
	goto Z
aa:
	ay = ax
	az = l0 + 126
	goto k
K:
	b4 = P
	goto L
M:
	b5 = 0
	goto N
O:
	b6 = fb
	goto P
a:
	return
Q:
	b8 = fh
	goto R
T:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+bU)+12))
	fF = int32(*(*int16)(unsafe.Add(a, uint32(l)+10)))
	fG = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = ch + x<<4
	aC = *(*int32)(unsafe.Add(a, uint32(aB+36)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aB+40))))
	fH = m.G0
	o = fH - 16
	m.G0 = o
	fI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	aE = base.I32_extend16_s(cj)
	if aE < 0 {
		goto ab
	}
	U = aE >> 5
ac:
	if aC < U {
		goto ad
	}
	ck = U
ae:
	cl = 0
	if cl <= aC {
		goto af
	}
	aF = cl
ag:
	if cj&17 == 0 {
		goto ah
	}
ai:
	aH = -2
	aI = l0 + 126
n:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI + aF<<1
	fJ = Fn26636(m, b+352, 0, o+12, aH)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fK
	m.G0 = o + 16
	if l4 == 0 {
		goto aj
	}
	if l5 <= 0 {
		goto d
	}
	g = l4
	aK = 0
ak:
	aL = int32(*(*int16)(unsafe.Add(a, uint32(g+4))))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+356)))
	if cr&1 != 0 {
		goto al
	}
	aM = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL < aM {
		goto am
	}
	V = aL >> 5
an:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aN = base.I32_extend16_s(cr)
	if aN&2 != 0 {
		goto ao
	}
	aO = fR
ap:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aN < 0 {
		goto aq
	}
	A = aN >> 5
ar:
	cs = 0
	if cs < A {
		goto as
	}
	aP = cs
at:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ct&1 != 0 {
		C = 255
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = base.I32_extend16_s(ct)
	if aQ < 0 {
		goto au
	}
	W = aQ >> 5
av:
	if aM < W {
		goto aw
	}
	aR = W
ax:
	cu = W - aR
	if V < cu {
		goto ay
	}
	cv = cu
az:
	cw = 0
	if cw <= V {
		goto aA
	}
	p = cw
aB:
	if aO == 0 {
		goto aC
	}
	fU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cx = A & (A >> 31) << 1
	aS = aO + cx
	if aP < 0 {
		goto aD
	}
	B = aP
aE:
	fW = base.B2i32(p < B)
	aT = base.B2i32(B < p) - fW
	if p < B {
		goto aF
	}
	aU = B
aG:
	if aU <= 0 {
		C = aT
		goto e
	}
	if aQ&2 != 0 {
		goto aH
	}
	cy = fU
aI:
	cz = aR<<1 + cy
	if cz == aS {
		C = aT
		goto e
	}
	aV = cz
	cA = aU + 1
	aW = aS
aJ:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if cB == cC {
		goto aK
	}
	C = int32(uint32(cB-cC)>>15) | 1
e:
	cG = base.I32_extend8_s(C)
aL:
	cH = cG
aM:
	if cH != 0 {
		goto aN
	}
	if l3 != 0 {
		cR = aK
		goto o
	}
d:
	fX = 123
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(fX)
	fY = 34
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(fY)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	cJ = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(b)+356)))
	if cK < cJ {
		goto aO
	}
	cL = cK >> 5
aP:
	f0 = Fn26686(m, b, b+352, cJ, cL)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(f2)
	q = Fn26628(m, f0, b+288, 0, 1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	aX = base.I32_extend16_s(cM)
	if cM&17 != 0 {
		aY = 0
		goto p
	}
	if aX&2 != 0 {
		goto aQ
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = f4
p:
	cN = *(*int32)(unsafe.Add(a, uint32(l6)))
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aX < 0 {
		goto aR
	}
	cO = aX >> 5
aS:
	f6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+20))
	f8 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, cN, aY, cO)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cP = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if cP < 0 {
		goto aT
	}
	cQ = cP >> 5
aU:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ga + cQ
	gc = Fn26647(m, b)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
b:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if f < ci {
		goto aV
	}
	bP = f
aW:
	eR = iH + bP<<4
	iI = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(eR)+8)))
	iK = Fn26647(m, b+352)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	ao = bP
	ap = 0
	aq = iI + iJ
	goto i
S:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+184)))
	if fm != 0 {
		goto aX
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if b9 == 0 {
		goto aY
	}
	ca = b9
aZ:
	fr = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	fs = Fn23201(m, ca, at, b, l8)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l8)))
	if fu <= 0 {
		goto a0
	}
a1:
	fD = Fn26647(m, b)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ao = f
	ap = y
	aq = aA
	goto i
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	Fn23472(m, l6, fn, at, bS, l8)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ao = f
	ap = y
	aq = aA
	goto i
aY:
	S = Fn23918(m, O, l8)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = S
	fq = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < fq {
		goto V
	}
	ca = S
	goto aZ
a0:
	cb = *(*int32)(unsafe.Add(a, uint32(l6)))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if T&2 != 0 {
		goto a2
	}
	cc = fv
a3:
	if T&17 != 0 {
		goto a4
	}
	cd = cc
a5:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T < 0 {
		goto a6
	}
	ce = T >> 5
a7:
	fx = *(*int32)(unsafe.Add(a, uint32(cb)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+20))
	fz = m.T0[fy].(func(*base.Module, int32, int32, int32) int32)(m, cb, cd, ce)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cf < 0 {
		goto a8
	}
	cg = cf >> 5
a9:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = fB + cg
	goto a1
a2:
	cc = P
	goto a3
a4:
	cd = 0
	goto a5
a6:
	ce = fw
	goto a7
a8:
	cg = fC
	goto a9
ab:
	U = fI
	goto ac
ad:
	ck = aC
	goto ae
af:
	aF = ck
	goto ag
ah:
	cm = U - aF
	if aD < cm {
		goto ba
	}
	cn = cm
bb:
	co = 0
	if co <= aD {
		goto bc
	}
	aG = co
bd:
	if aE&2 != 0 {
		goto be
	}
	cp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cp != 0 {
		aH = aG
		aI = cp
		goto n
	}
	goto ai
ba:
	cn = aD
	goto bb
bc:
	aG = cn
	goto bd
be:
	aH = aG
	aI = l0 + 126
	goto n
o:
	c = l3 + cR*96
	if l2 == 0 {
		goto q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if ge != f {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	iV = *(*float64)(unsafe.Add(a, uint32(l2)+104))
	if base.F64_eq(iV, float64(0)) != 0 {
		goto bf
	}
	gg = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gg)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	gh = Fn23201(m, cS, c, b, l8)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l8)))
	if gj <= 0 {
		goto bg
	}
bh:
	gt = Fn26647(m, b)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto b
aj:
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(aB+42))))
	if aJ < 0 {
		goto d
	}
	if l5 <= aJ {
		goto d
	}
	if l3 != 0 {
		cR = aJ
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l6)))
	fL = *(*int32)(unsafe.Add(a, uint32(cq)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+20))
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, cq, 23905798, 4)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = fP + 4
	goto b
al:
	cH = (aL ^ -1) & 1
	goto aM
am:
	V = fQ
	goto an
ao:
	aO = b + 358
	goto ap
aq:
	A = fS
	goto ar
as:
	aP = A
	goto at
au:
	W = fT
	goto av
aw:
	aR = aM
	goto ax
ay:
	cv = V
	goto az
aA:
	p = cv
	goto aB
aC:
	cG = base.I32_extend8_s(base.B2i32(p != 0))
	goto aL
aD:
	fV = Fn26892(m, aS+cx)
	a = m.M
	B = fV
	goto aE
aF:
	aU = p
	goto aG
aH:
	cy = g + 6
	goto aI
aK:
	cD = 2
	cE = 1
	cF = cA - cE
	if cE < cF {
		aV = aV + cD
		cA = cF
		aW = aW + cD
		goto aJ
	}
	C = aT
	goto e
aN:
	cI = aK + 1
	if l5 != cI {
		g = g - -64
		aK = cI
		goto ak
	}
	goto d
aO:
	cL = fZ
	goto aP
aQ:
	aY = q + 6
	goto p
aR:
	cO = f5
	goto aS
aT:
	cQ = gb
	goto aU
q:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if cZ == 0 {
		goto j
	}
	i = Fn26376(m, cZ, f)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	gw = Fn12103(m, i, 23895640, 23905748, 0)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw != 0 {
		goto j
	}
	gy = Fn12103(m, i, 23895640, 23905604, 0)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		goto r
	}
	gA = Fn12103(m, i, 23895640, 23927552, 0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA != 0 {
		goto r
	}
	gC = Fn12103(m, i, 23895640, 23935240, 0)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC == 0 {
		goto bi
	}
r:
	gE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(gE)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 24307284
	gF = Fn23201(m, i, c, b+288, l8)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	aZ = b + 288
	c0 = 123
	a0 = 0
	gH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if c1 < a0 {
		goto bj
	}
	Y = c1 >> 5
bk:
	gI = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+4)))
	if c2&2 != 0 {
		goto bl
	}
	a1 = gI
bm:
	gJ = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	c3 = base.I32_extend16_s(c2)
	if c3 < 0 {
		goto bn
	}
	Z = c3 >> 5
bo:
	if a0 < Z {
		goto bp
	}
	a2 = Z
bq:
	c4 = 0
	gK = m.G0
	a3 = gK - 16
	m.G0 = a3
	*(*uint16)(unsafe.Add(a, uint32(a3)+14)) = uint16(c0)
	c5 = Z - a2
	if Y < c5 {
		goto br
	}
	c6 = c5
bs:
	c7 = 0
	if c7 <= Y {
		goto bt
	}
	a4 = c7
bu:
	if a4 <= 0 {
		ab = c4
		goto s
	}
	c8 = a4 << 1
	aa = a1 + a2<<1
bv:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if c0 == gL {
		goto bw
	}
	c9 = 2
	da = c8 - c9
	if da != 0 {
		c8 = da
		aa = aa + c9
		goto bv
	}
	ab = c4
s:
	m.G0 = a3 + 16
	if ab != 0 {
		goto bx
	}
	db = -1
by:
	if db < 0 {
		goto bz
	}
bA:
	gS = Fn23448(m, b, b+288, O, l8)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	do = 0
	Fn23470(m, b, do, do, l3, l4, l5, l6, y, l8)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = Fn23450(m, b)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
bB:
	g5 = Fn26647(m, b+288)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto b
bf:
	Fn23472(m, l6, cS, at, bS, l8)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto b
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(l6)))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if X&2 != 0 {
		goto bC
	}
	cU = gk
bD:
	if X&17 != 0 {
		goto bE
	}
	cV = cU
bF:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X < 0 {
		goto bG
	}
	cW = X >> 5
bH:
	gm = *(*int32)(unsafe.Add(a, uint32(cT)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+20))
	gp = m.T0[gn].(func(*base.Module, int32, int32, int32) int32)(m, cT, cV, cW)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cX = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cX < 0 {
		goto bI
	}
	cY = cX >> 5
bJ:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = gr + cY
	goto bh
bC:
	cU = P
	goto bD
bE:
	cV = 0
	goto bF
bG:
	cW = gl
	goto bH
bI:
	cY = gs
	goto bJ
bi:
	Fn23473(m, l6, i, c, l8)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	goto b
j:
	if uint32(fG-5) < 2 {
		goto bK
	}
	D = 0
bL:
	if D != 0 {
		goto bM
	}
bN:
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if uint64(eW) < 6 {
		goto bO
	}
	dw = 0
bP:
	if dw&1 != 0 {
		goto bQ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hp == 0 {
		goto bR
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hs != 3 {
		goto bS
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dH != 0 {
		goto bT
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l8)))
	if hu <= 0 {
		goto bU
	}
bV:
	dI = c + 28
bW:
	j = dI
bX:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bd = base.I32_extend16_s(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if dJ&17 != 0 {
		be = 0
		goto t
	}
	if bd&2 != 0 {
		be = j + 6
		goto t
	}
	hv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	be = hv
t:
	hw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bd < 0 {
		goto bY
	}
	dL = bd >> 5
bZ:
	hx = *(*int32)(unsafe.Add(a, uint32(dK)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+20))
	hz = m.T0[hy].(func(*base.Module, int32, int32, int32) int32)(m, dK, be, dL)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dM = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if dM < 0 {
		goto b0
	}
	dN = dM >> 5
b1:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = hB + dN
	goto b
u:
	dp = *(*int32)(unsafe.Add(a, uint32(l6)))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if ag&2 != 0 {
		goto b2
	}
	dq = gX
b3:
	if ag&17 != 0 {
		goto b4
	}
	dr = dq
b5:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ag < 0 {
		goto b6
	}
	ds = ag >> 5
b7:
	gZ = *(*int32)(unsafe.Add(a, uint32(dp)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+20))
	g1 = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, dp, dr, ds)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if dt < 0 {
		goto b8
	}
	du = dt >> 5
b9:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = g3 + du
	goto bB
bj:
	Y = gH
	goto bk
bl:
	a1 = b + 294
	goto bm
bn:
	Z = gJ
	goto bo
bp:
	a2 = a0
	goto bq
br:
	c6 = Y
	goto bs
bt:
	a4 = c6
	goto bu
bw:
	ab = aa
	goto s
bx:
	db = (ab - a1) >> 1
	goto by
bz:
	a5 = b + 288
	dc = 39
	a6 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dd = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if dd < a6 {
		goto ca
	}
	ac = dd >> 5
cb:
	gN = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+4)))
	if de&2 != 0 {
		goto cc
	}
	a7 = gN
cd:
	gO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	df = base.I32_extend16_s(de)
	if df < 0 {
		goto ce
	}
	ad = df >> 5
cf:
	if a6 < ad {
		goto cg
	}
	a8 = ad
ch:
	dg = 0
	gP = m.G0
	a9 = gP - 16
	m.G0 = a9
	*(*uint16)(unsafe.Add(a, uint32(a9)+14)) = uint16(dc)
	dh = ad - a8
	if ac < dh {
		goto ci
	}
	di = dh
cj:
	dj = 0
	if dj <= ac {
		goto ck
	}
	ba = dj
cl:
	if ba <= 0 {
		af = dg
		goto v
	}
	dk = ba << 1
	ae = a7 + a8<<1
cm:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if dc == gQ {
		goto cn
	}
	dl = 2
	dm = dk - dl
	if dm != 0 {
		dk = dm
		ae = ae + dl
		goto cm
	}
	af = dg
v:
	m.G0 = a9 + 16
	if af != 0 {
		goto co
	}
	dn = -1
cp:
	if dn < 0 {
		goto u
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if gR == 1 {
		goto u
	}
	goto bA
ca:
	ac = gM
	goto cb
cc:
	a7 = b + 294
	goto cd
ce:
	ad = gO
	goto cf
cg:
	a8 = a6
	goto ch
ci:
	di = ac
	goto cj
ck:
	ba = di
	goto cl
cn:
	af = ae
	goto v
co:
	dn = (af - a7) >> 1
	goto cp
b2:
	dq = b + 294
	goto b3
b4:
	dr = 0
	goto b5
b6:
	ds = gY
	goto b7
b8:
	du = g4
	goto b9
w:
	aj = x + 3
	if D == 2 {
		goto cq
	}
	switch D - 3 {
	case 0, 2:
		goto cr
	case 1:
		goto cs
	default:
		eS = 5
		goto l
	}
bK:
	D = fF
	goto bL
bM:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if dv == 0 {
		goto w
	}
	g7 = Fn26376(m, dv, f)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if g7 == 0 {
		goto w
	}
	goto bN
bO:
	dw = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(eW<<3) % 64)))
	goto bP
bQ:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if dx == 0 {
		goto ct
	}
	dy = dx
cu:
	hb = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hb)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	hc = Fn23201(m, dy, c, b, l8)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(l8)))
	if he <= 0 {
		goto cv
	}
cw:
	hn = Fn26647(m, b)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto b
ct:
	ah = Fn23918(m, O, l8)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = ah
	ha = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < ha {
		goto U
	}
	dy = ah
	goto cu
cv:
	dz = *(*int32)(unsafe.Add(a, uint32(l6)))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ai&2 != 0 {
		goto cx
	}
	dA = hf
cy:
	if ai&17 != 0 {
		goto cz
	}
	dB = dA
cA:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai < 0 {
		goto cB
	}
	dC = ai >> 5
cC:
	hh = *(*int32)(unsafe.Add(a, uint32(dz)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+20))
	hj = m.T0[hi].(func(*base.Module, int32, int32, int32) int32)(m, dz, dB, dC)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dD = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dD < 0 {
		goto cD
	}
	dE = dD >> 5
cE:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = hl + dE
	goto cw
cx:
	dA = P
	goto cy
cz:
	dB = 0
	goto cA
cB:
	dC = hg
	goto cC
cD:
	dE = hm
	goto cE
bR:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if dF != 0 {
		bc = dF
		goto x
	}
	dG = 3
	bb = Fn22996(m, dG, dG, O)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bb
	if bb != 0 {
		bc = bb
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	bc = 0
x:
	Fn23473(m, l6, bc, c, l8)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto b
bS:
	ht = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ht <= 0 {
		goto cF
	}
cG:
	j = c + 28
	goto bX
cF:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	goto cG
bT:
	dI = dH
	goto bW
bU:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto bV
bY:
	dL = hw
	goto bZ
b0:
	dN = hC
	goto b1
cq:
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if uint64(eX) < 6 {
		goto cH
	}
	dO = 0
cI:
	if dO&1 == 0 {
		goto m
	}
	eT = Fn23185(m, c, l8)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+76))
	r = x + 5
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+r<<4)+12))
	if r < dQ {
		goto cJ
	}
	bf = r
cK:
	dR = bf + 1
	dS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if dS <= dR {
		t = r
		goto c
	}
	dT = dP + dR<<4
	hE = *(*int32)(unsafe.Add(a, uint32(dT)))
	if hE == 6 {
		t = r
		goto c
	}
	ak = dT
	bg = bf
	bh = r
cL:
	hF = *(*int32)(unsafe.Add(a, uint32(ak)))
	switch hF - 12 {
	case 0:
		goto cM
	case 1:
		goto cN
	default:
		eU = float64(-1.23456789e+08)
	}
cO:
	bQ = eU
cP:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dU = *(*int32)(unsafe.Add(a, uint32(bi+bg<<4+36)))
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	if bj < 0 {
		goto cQ
	}
	dV = bj >> 5
cR:
	if uint32(dV) <= uint32(dU) {
		goto y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bj&2 != 0 {
		goto cS
	}
	dW = hK
cT:
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1+dW))))
	if hL != 60 {
		goto y
	}
	if base.F64_lt(bQ, eT) != 0 {
		goto z
	}
	t = bh
c:
	Fn23474(m, l0, t, 0, l3, l4, l5, l6, l8)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto b
cH:
	dO = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(eX<<3) % 64)))
	goto cI
cJ:
	bf = dQ
	goto cK
cU:
	t = s
	goto c
cN:
	hH = *(*int32)(unsafe.Add(a, uint32(d)+88))
	hI = int32(*(*int16)(unsafe.Add(a, uint32(ak)+10)))
	iW = *(*float64)(unsafe.Add(a, uint32(hH+hI<<3)))
	eU = iW
	goto cO
cM:
	hG = int32(*(*int16)(unsafe.Add(a, uint32(ak)+10)))
	bQ = base.F64_convert_i32_s(hG)
	goto cP
z:
	s = bg + 3
	dX = *(*int32)(unsafe.Add(a, uint32(bi+s<<4)+12))
	if s < dX {
		goto cV
	}
	bk = s
cW:
	dY = bk + 1
	if dS <= dY {
		t = s
		goto c
	}
	dZ = bi + dY<<4
	hM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if hM != 6 {
		ak = dZ
		bg = bk
		bh = s
		goto cL
	}
	goto cU
y:
	if base.F64_le(bQ, eT) == 0 {
		t = bh
		goto c
	}
	goto z
cQ:
	dV = hJ
	goto cR
cS:
	dW = l0 + 126
	goto cT
cV:
	bk = dX
	goto cW
cs:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ic != 3 {
		goto cX
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d5 != 0 {
		goto cY
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ie <= 0 {
		goto cZ
	}
c0:
	d6 = c + 28
c1:
	E = d6
c2:
	bn = 0
	ig = m.G0
	h = ig - 80
	m.G0 = h
	ih = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ih <= bn {
		goto c3
	}
	eQ = bn
c4:
	m.G0 = h + 80
	Fn23474(m, l0, eQ, 0, l3, l4, l5, l6, l8)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto b
cr:
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if uint64(eY) < 6 {
		goto c5
	}
	d0 = 0
c6:
	if d0&1 == 0 {
		goto m
	}
	if D == 3 {
		goto c7
	}
	d1 = 268
c8:
	hO = *(*int32)(unsafe.Add(a, uint32(d)+76))
	bl = hO + aj<<4
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if d2&-2 == 12 {
		goto c9
	}
	eV = float64(0)
da:
	ar = eV
db:
	hS = m.G0
	bm = hS - 96
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 352
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	d3 = Fn23174(m, b+8)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(hU)
	hV = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(hV)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 24307284
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967295
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = ar
	if base.F64_eq(ar, float64(0)) != 0 {
		goto dc
	}
	iY = Fn23185(m, c, l8)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	d4 = Fn23175(m, bm, base.F64_sub(iY, ar))
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = Fn23178(m, d3, d4)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = Fn23181(m, d4)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
dd:
	m.G0 = bm + 96
	iZ = Fn23185(m, c, l8)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = Fn24229(m, d, aj, l0+d1, b, iZ, l8)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	Fn23474(m, l0, h5, b, l3, l4, l5, l6, l8)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = Fn26647(m, b+as)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = Fn23181(m, b+bT)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto b
c5:
	d0 = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(eY<<3) % 64)))
	goto c6
c7:
	d1 = 252
	goto c8
c9:
	if d2 != 12 {
		hQ = *(*int32)(unsafe.Add(a, uint32(d)+88))
		hR = int32(*(*int16)(unsafe.Add(a, uint32(bl)+10)))
		iX = *(*float64)(unsafe.Add(a, uint32(hQ+hR<<3)))
		eV = iX
		goto da
	}
	hP = int32(*(*int16)(unsafe.Add(a, uint32(bl)+10)))
	ar = base.F64_convert_i32_s(hP)
	goto db
dc:
	hW = Fn23178(m, d3, c)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto dd
cX:
	id = *(*int32)(unsafe.Add(a, uint32(l8)))
	if id <= 0 {
		goto de
	}
df:
	E = c + 28
	goto c2
de:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 3
	goto df
cY:
	d6 = d5
	goto c1
cZ:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto c0
c3:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 23935228
	e = h + 16
	ii = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ii)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	d7 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if d7 == 0 {
		goto dg
	}
	ik = 168
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d7
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ik)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 5
dh:
	il = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = il
	u = l0 + 120
	im = *(*int32)(unsafe.Add(a, uint32(d)+76))
	in = *(*int32)(unsafe.Add(a, uint32(d)+80))
	d8 = im
	al = bn
	bo = aj
di:
	F = d8 + bo<<4
	io = *(*int32)(unsafe.Add(a, uint32(F)))
	if io == 6 {
		bO = al
		goto A
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if d9&1 != 0 {
		goto dj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+8)))
	iq = *(*int32)(unsafe.Add(a, uint32(E)+16))
	br = base.I32_extend16_s(d9)
	if br&2 != 0 {
		goto dk
	}
	bs = iq
dl:
	ir = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if br < 0 {
		goto dm
	}
	G = br >> 5
dn:
	ea = 0
	if ea < G {
		goto do
	}
	bt = ea
dp:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if eb&1 != 0 {
		I = 255
		goto f
	}
	is = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = base.I32_extend16_s(eb)
	if bu < 0 {
		goto dq
	}
	am = bu >> 5
dr:
	if bp < am {
		goto ds
	}
	ec = am
dt:
	ed = 0
	if ed <= bp {
		goto du
	}
	bv = ed
dv:
	ee = am - bv
	if bq < ee {
		goto dw
	}
	ef = ee
dx:
	eg = 0
	if eg <= bq {
		goto dy
	}
	v = eg
dz:
	if bs == 0 {
		goto dA
	}
	it = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eh = G & (G >> 31) << 1
	bw = bs + eh
	if bt < 0 {
		goto dB
	}
	H = bt
dC:
	iv = base.B2i32(v < H)
	bx = base.B2i32(H < v) - iv
	if v < H {
		goto dD
	}
	by = H
dE:
	if by <= 0 {
		I = bx
		goto f
	}
	if bu&2 != 0 {
		goto dF
	}
	ei = it
dG:
	ej = bv<<1 + ei
	if ej == bw {
		I = bx
		goto f
	}
	bz = ej
	ek = by + 1
	bA = bw
dH:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if el == em {
		goto dI
	}
	I = int32(uint32(el-em)>>15) | 1
f:
	eq = base.I32_extend8_s(I)
dJ:
	er = eq
dK:
	J = bo + 1
	if er == 0 {
		goto dL
	}
	if al == 0 {
		goto dM
	}
	bN = al
dN:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+76))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+J<<4)+12))
	if J < eN {
		goto dO
	}
	eO = J
dP:
	eP = eO + 1
	if eP < in {
		d8 = eM
		al = bN
		bo = eP
		goto di
	}
	bO = bN
A:
	iD = Fn26647(m, e)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	eQ = bO
	goto c4
dg:
	ij = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ij)
	goto dh
dj:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	er = (ip ^ -1) & 1
	goto dK
dk:
	bs = E + 6
	goto dl
dm:
	G = ir
	goto dn
do:
	bt = G
	goto dp
dq:
	am = is
	goto dr
ds:
	ec = bp
	goto dt
du:
	bv = ec
	goto dv
dw:
	ef = bq
	goto dx
dy:
	v = ef
	goto dz
dA:
	eq = base.I32_extend8_s(base.B2i32(v != 0))
	goto dJ
dB:
	iu = Fn26892(m, bw+eh)
	a = m.M
	H = iu
	goto dC
dD:
	by = v
	goto dE
dF:
	ei = l0 + 126
	goto dG
dI:
	en = 2
	eo = 1
	ep = ek - eo
	if eo < ep {
		bz = bz + en
		ek = ep
		bA = bA + en
		goto dH
	}
	I = bx
	goto f
dL:
	bO = J
	goto A
dM:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if es&1 != 0 {
		goto dQ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(F)+8)))
	ix = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = base.I32_extend16_s(es)
	if bD&2 != 0 {
		goto dR
	}
	bE = ix
dS:
	iy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD < 0 {
		goto dT
	}
	K = bD >> 5
dU:
	et = 0
	if et < K {
		goto dV
	}
	bF = et
dW:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if eu&1 != 0 {
		N = 255
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bG = base.I32_extend16_s(eu)
	if bG < 0 {
		goto dX
	}
	an = bG >> 5
dY:
	if bB < an {
		goto dZ
	}
	ev = an
d0:
	ew = 0
	if ew <= bB {
		goto d1
	}
	bH = ew
d2:
	ex = an - bH
	if bC < ex {
		goto d3
	}
	ey = ex
d4:
	ez = 0
	if ez <= bC {
		goto d5
	}
	w = ez
d6:
	if bE == 0 {
		goto d7
	}
	iA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eA = K & (K >> 31) << 1
	bI = bE + eA
	if bF < 0 {
		goto d8
	}
	L = bF
d9:
	iC = base.B2i32(w < L)
	bJ = base.B2i32(L < w) - iC
	if w < L {
		goto ea
	}
	bK = L
eb:
	if bK <= 0 {
		N = bJ
		goto g
	}
	if bG&2 != 0 {
		goto ec
	}
	eB = iA
ed:
	eC = bH<<1 + eB
	if eC == bI {
		N = bJ
		goto g
	}
	bL = eC
	eD = bK + 1
	bM = bI
ee:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if eE == eF {
		goto ef
	}
	N = int32(uint32(eE-eF)>>15) | 1
g:
	eJ = base.I32_extend8_s(N)
eg:
	eK = eJ
eh:
	if eK != 0 {
		goto ei
	}
	eL = J
ej:
	bN = eL
	goto dN
dQ:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	eK = (iw ^ -1) & 1
	goto eh
dR:
	bE = h + 22
	goto dS
dT:
	K = iy
	goto dU
dV:
	bF = K
	goto dW
dX:
	an = iz
	goto dY
dZ:
	ev = bB
	goto d0
d1:
	bH = ev
	goto d2
d3:
	ey = bC
	goto d4
d5:
	w = ey
	goto d6
d7:
	eJ = base.I32_extend8_s(base.B2i32(w != 0))
	goto eg
d8:
	iB = Fn26892(m, bI+eA)
	a = m.M
	L = iB
	goto d9
ea:
	bK = w
	goto eb
ec:
	eB = l0 + 126
	goto ed
ef:
	eG = 2
	eH = 1
	eI = eD - eH
	if eH < eI {
		bL = bL + eG
		eD = eI
		bM = bM + eG
		goto ee
	}
	N = bJ
	goto g
ei:
	eL = 0
	goto ej
dO:
	eO = eN
	goto dP
aV:
	bP = ci
	goto aW
}
func Fn23474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var as, b, at, au, av, aw, C, D, ax, ay, E, F, f, p, c, q int32
	var G, d, H, g, h, I, az, aA, aB, J, aC, K, L, aD, aE, N int32
	var i, aF, aG, O, P, r, aH, Q, aI, R, S, aJ, aK, aL, aM, aN int32
	var aO, aP, T, U, s, V, aQ, aR, W, aS, X, Y, aT, aU, aV, j int32
	var t, Z, aW, aa, k, aX, ab, u, aY, ac, l, v, ad, aZ, w, ae int32
	var af, ag, x, ah, n, a0, ai, aj, o, ak, a1, a2, a3, a4, e, y int32
	var al, am, a5, a6, a7, z, a8, a9, ba, bb, bc, an, A, ao, bd, B int32
	var be, ap, bf, bg, bh, bi, bj, bk, aq, ar, bl, bm, bn, bo, bp int32
	_, _, _, _, _, _, _, _, _, _ = az, aD, aJ, aO, aU, a2, a9, bb, bh, bl
	as = m.G0
	b = as - 496
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < at {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if au != 1 {
		goto g
	}
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+364)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 24307284
	C = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	D = C + l1<<4
	ax = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	E = l0 + 76
	F = 120
	f = l0 + F
	p = l1
	c = ax + ay
	q = C
c:
	G = 1
	d = p + G
	H = d << 4
	g = q + H
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	switch I - G {
	case 0:
		goto h
	case 1, 3:
		goto i
	default:
		X = d
		Y = c
	case 4:
		goto j
	}
k:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	p = X
	c = Y
	q = aT
	goto c
l:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.T0[bo].(func(*base.Module, int32))(m, i)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 496
	return
g:
	Fn23470(m, l0, l1, l2, l3, l4, l5, l6, 0, l7)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto b
	}
a:
	return
h:
	aU = Fn26686(m, b+360, f, c, h-c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = 0
	t = b + 360
	Z = 123
	aW = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+364)))
	if aa < j {
		goto m
	}
	k = aa >> 5
n:
	aX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if ab&2 != 0 {
		goto o
	}
	u = aX
p:
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ac = base.I32_extend16_s(ab)
	if ac < 0 {
		goto q
	}
	l = ac >> 5
r:
	if j < l {
		goto s
	}
	v = l
t:
	ad = 0
	aZ = m.G0
	w = aZ - 16
	m.G0 = w
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(Z)
	ae = l - v
	if k < ae {
		goto u
	}
	af = ae
v:
	ag = 0
	if ag <= k {
		goto w
	}
	x = ag
x:
	if x <= 0 {
		o = ad
		goto d
	}
	ah = x << 1
	n = u + v<<1
y:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if Z == a0 {
		goto z
	}
	ai = 2
	aj = ah - ai
	if aj != 0 {
		ah = aj
		n = n + ai
		goto y
	}
	o = ad
d:
	m.G0 = w + 16
	if o != 0 {
		goto A
	}
	ak = -1
B:
	if 0 <= ak {
		goto C
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+364)))
	A = base.I32_extend16_s(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l6)))
	if an&17 != 0 {
		B = j
		goto e
	}
	if A&2 != 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+376))
	B = bd
e:
	be = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if A < 0 {
		goto E
	}
	ap = A >> 5
F:
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, ao, B, ap)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(b)+364)))
	if aq < 0 {
		goto G
	}
	ar = aq >> 5
H:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bj + ar
I:
	bl = Fn26647(m, b+360)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
j:
	aO = Fn26686(m, b+360, f, c, h-c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	U = *(*int32)(unsafe.Add(a, uint32(T+H)+12))
	if d < U {
		goto J
	}
	s = d
K:
	V = T + s<<4
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(V)+8)))
	W = aQ + aR
	Fn25615(m, f, h, W, b+360)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = s
	Y = W
	goto k
i:
	az = Fn26686(m, b+360, f, c, h-c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if I != 4 {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+184)))
	if aB != 0 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if N == 0 {
		goto M
	}
	O = N
N:
	P = b + 360
	r = Fn23201(m, O, l2+8, P, l7)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if R < Q {
		goto O
	}
	S = R >> 5
P:
	aJ = Fn26686(m, P, r, Q, S)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	p = d
	c = aL + aM
	q = aN
	goto c
L:
	J = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l2)+124)))
	if K < J {
		goto Q
	}
	L = K >> 5
R:
	aD = Fn26686(m, b+360, l2+F, J, L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
Q:
	L = aC
	goto R
M:
	i = Fn23918(m, E, l7)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = i
	aG = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < aG {
		goto l
	}
	O = i
	goto N
O:
	S = aI
	goto P
J:
	s = U
	goto K
m:
	k = aW
	goto n
o:
	u = b + 366
	goto p
q:
	l = aY
	goto r
s:
	v = j
	goto t
u:
	af = k
	goto v
w:
	x = af
	goto x
z:
	o = n
	goto d
A:
	ak = (o - u) >> 1
	goto B
C:
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+300)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 24307284
	a2 = Fn23448(m, b+12, b+296, E, l7)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a4 != 1 {
		goto S
	}
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32))(m, b+12, b+360, b+424, l7)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	z = 0
	Fn23470(m, b+12, z, z, l3, l4, l5, l6, z, l7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn23450(m, b+12)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn26647(m, b+296)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto I
S:
	e = b + 124
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+95)) = y
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if al&1 != 0 {
		goto U
	}
	am = al & 30
V:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	goto T
U:
	am = 2
	goto V
D:
	B = b + 366
	goto e
E:
	ap = be
	goto F
G:
	ar = bk
	goto H
}
func Fn24303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, dn, b, do, br, dp, dq, bs, q, t, dr, ds, dt, du, dv, dw int32
	var dx, dy, bt, dz, l, dA, dB, dC, dD, bu, bv, bw, N, c, ar, as int32
	var f, dE, dF, at, dG, g, bx, by, dH, z, au, av, O, aw, P, ax int32
	var ay, Q, dI, bz, bA, az, bB, n, r, A, w, bC, dJ, aA, dK, bD int32
	var R, dL, dM, bE, bF, dN, aB, S, T, dO, dP, U, dQ, o, bG, dR int32
	var aC, dS, dT, aD, bH, bI, dU, bJ, dV, j, dW, bK, bL, bM, aE, dX int32
	var dY, bN, u, dZ, e, bO, bP, d0, V, aF, bQ, bR, bS, d1, W, aG int32
	var aH, bT, bU, bV, d2, bW, d3, aI, d4, bX, aJ, bY, aK, d5, d6, bZ int32
	var b0, b1, d7, X, aL, aM, b2, d8, aN, d9, b3, b4, h, ea, eb, b5 int32
	var ec, Y, ed, b6, Z, aO, ee, ef, B, s, b7, eg, b8, eh, ei, aP int32
	var b9, C, ca, y, aQ, aa, ej, cb, ek, cc, el, em, cd, aR, ce, aS int32
	var aT, cf, en, cg, ab, ch, aU, eo, ep, ci, aV, ac, eq, aW, cj, er int32
	var D, aX, ck, cl, ad, cm, es, cn, co, aY, aZ, cp, et, cq, eu, ev int32
	var a0, ae, a1, cr, cs, af, ag, E, ct, cu, ew, ah, cv, ex, ey, cw int32
	var ez, a2, cx, cy, cz, a3, eA, eB, cA, eC, cB, eD, F, eE, eF, eG int32
	var eH, eI, cC, v, a4, cD, ai, cE, a5, G, eJ, cF, aj, cG, cH, a6 int32
	var eK, ak, al, cI, H, eL, cJ, cK, eM, eN, eO, cL, eP, eQ, eR, eS int32
	var eT, cM, eU, cN, cO, eV, am, a7, cP, cQ, eW, I, k, cR, cS, cT int32
	var eX, an, a8, a9, cU, cV, ba, cW, cX, cY, bb, cZ, eY, eZ, e0, e1 int32
	var bc, e2, c0, e3, c1, c2, e4, x, c3, c4, e5, e6, e7, e8, c5, bd int32
	var be, bf, c6, c7, c8, bg, c9, bh, e9, bi, bj, da, db, dc, bk, dd int32
	var de, i, fa, ao, J, ap, df, fb, fc, dg, dh, di, fd, dj, fe, K int32
	var dk, ff, bl, L, fg, fh, fi, fj, fk, dl, fl, fm, fn, fo, fp, bm int32
	var bn, bo, fq, dm, aq, bp, fr, fs, ft, fu, d int32
	var bq, fv, fw, fx int64
	_, _, _, _ = eH, eK, eN, eQ
	p = 0
	dn = m.G0
	b = dn - 784
	m.G0 = b
	do = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < do {
		d = b
		goto a
	}
	if l0 != 0 {
		goto O
	}
	if l1 == 0 {
		goto n
	}
	bw = l1
	N = l2
P:
	if uint32(N) <= 7 {
		goto n
	}
	c = bw
	ar = N
	as = base.B2i32(0 <= N)
Q:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= f {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
a:
	m.G0 = d + 784
	return
T:
	c = bv
	ar = l2
	as = 0
	goto Q
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = b
	goto a
O:
	if 23 < uint32(l2) {
		goto U
	}
	br = 0
V:
	if br == 0 {
		goto W
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if dp != 218 {
		goto o
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if dq != 39 {
		goto o
	}
	bs = l3 + 124
	q = l1 + 4
	t = 0
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(dr) < 20 {
		l = t
		goto c
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ds != 0 {
		l = t
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if dt != 0 {
		l = t
		goto c
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if du != 85 {
		l = t
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if dv != 67 {
		l = t
		goto c
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if dw != 111 {
		l = t
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	if dx != 108 {
		l = t
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if dy != 5 {
		l = t
		goto c
	}
	bt = 1
	if bs == 0 {
		l = bt
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dz
	l = bt
c:
	if l != 0 {
		goto X
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
U:
	br = l1
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = b
	goto a
X:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+125)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+126)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+125)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+126)))
	if dA<<4|int32(uint32(dB)>>6) != dC<<4|int32(uint32(dD)>>6) {
		goto Y
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	bv = l1 + bu
	if l2 < 0 {
		goto T
	}
	bw = bv
	N = l2 - bu
	goto P
Y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 28
	d = b
	goto a
Z:
	if 20 <= uint32(f) {
		goto aa
	}
	if uint32(f) < 6 {
		at = 0
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+f<<2-4)))
	at = dF
p:
	if base.B2i32(ar < at)&as != 0 {
		goto ab
	}
	if l0 != 0 {
		goto ac
	}
	g = p
ad:
	bx = -1
	if uint32(f) < 6 {
		goto ae
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f == 6 {
		z = by
		au = bx
		av = p
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = by
	au = dH
	av = 1
q:
	O = 0
	aw = au - z
	if aw < 4 {
		n = O
		r = O
		A = p
		w = O
		goto r
	}
	if g == 0 {
		goto af
	}
	P = int32(uint32(aw) >> 2)
	ax = z + c
	ay = z + aw&-4 + c - 4
	Q = O
ag:
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(dI) < 65536 {
		goto ah
	}
	bz = Q + 1
	if P != bz {
		ay = ay - 4
		Q = bz
		goto ag
	}
	az = P
ai:
	bB = P - az
	n = az
	r = bB
	A = ax
	w = ax + bB<<2
r:
	bC = -1
	if av != 0 {
		goto aj
	}
	aA = bC
ak:
	if 8 <= f {
		goto al
	}
	bD = -1
am:
	if 256 <= bD-aA {
		goto an
	}
	R = 0
ao:
	if g == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if dL == dM<<24 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
R:
	if as&base.B2i32(ar < f<<2) == 0 {
		goto Z
	}
	goto S
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	at = dE
	goto p
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = dG
	goto ad
ae:
	z = -1
	au = bx
	av = p
	goto q
af:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
ah:
	if Q != 0 {
		az = Q
		goto ai
	}
	bA = 0
	n = bA
	r = P
	A = ax
	w = bA
	goto r
aj:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = dJ
	goto ak
al:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bD = dK
	goto am
an:
	if r != 0 {
		R = aA + c
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
s:
	bE = -1
	if f < 8 {
		aB = bE
		S = bC
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f == 8 {
		aB = bE
		S = bF
		goto t
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = dN
	S = bF
t:
	T = aB - S
	if 8 <= T {
		goto ap
	}
	if g == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = g
	e = 0
ar:
	bO = -1
	if f < 10 {
		goto as
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if f == 10 {
		V = bP
		aF = bO
		goto u
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = bP
	aF = d0
u:
	bQ = aF - V
	if 8 <= bQ {
		goto at
	}
au:
	bR = -1
	if f < 12 {
		goto av
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f == 12 {
		W = bS
		aG = bR
		aH = p
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = bS
	aG = d1
	aH = 1
v:
	bT = aG - W
	if 4 <= bT {
		goto aw
	}
ax:
	if f < 5 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bU < 0 {
		goto w
	}
	if e != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
ap:
	dO = Fn24295(m, l3, l4)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto b
	}
	if dO == 0 {
		d = b
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = g
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = dQ << 24
	o = c + S
	bG = 0
	dR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dR <= bG {
		goto aB
	}
	bN = bG
aC:
	u = bN
e:
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	*(*int32)(unsafe.Add(a, uint32(l3)+144)) = u
	dZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dZ <= 0 {
		e = U
		goto ar
	}
	d = b
	goto a
b:
	return
aB:
	aC = 0
	if base.B2i32(o&3 == aC)&base.B2i32(aC < T) == aC {
		goto aD
	}
	if uint32(T) <= 15 {
		goto aE
	}
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if dS != 1416784178 {
		goto aF
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if dT&15 != 1 {
		goto aG
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	bI = aD<<1 + bH<<4 + 16
	if uint32(T) < uint32(bI) {
		goto aH
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(o)+14)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+12)))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(o)+10)))
	j = Fn25405(m, 56)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	if j == 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 0
	bK = 2
	bL = bH << (uint(bK) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bL - 4
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = dU << 11
	*(*uint16)(unsafe.Add(a, uint32(j)+22)) = uint16(bJ)
	*(*uint16)(unsafe.Add(a, uint32(j)+20)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bI
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = o
	bM = o + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	aE = bM + aD<<1
	dX = *(*int32)(unsafe.Add(a, uint32(aE+bJ<<(uint(bK)%32))))
	dY = *(*int32)(unsafe.Add(a, uint32(aE)+512))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = dY
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = dX
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	bN = j
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	u = 0
	goto e
aE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	u = 0
	goto e
aF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	u = 0
	goto e
aG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	u = 0
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	u = 0
	goto e
aI:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	u = 0
	goto e
as:
	V = -1
	aF = bO
	goto u
at:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = int32(uint32(bQ) >> 3)
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + V
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
av:
	W = -1
	aG = bR
	aH = p
	goto v
aw:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = int32(uint32(bT) >> 2)
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + W
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
x:
	if aH != 0 {
		goto aJ
	}
	aI = -1
aK:
	if 14 <= f {
		goto aL
	}
	bX = -1
aM:
	aJ = bX - aI
	if aJ < 4 {
		goto y
	}
	if 19 < uint32(aJ) {
		goto aN
	}
	bY = 0
aO:
	if bY == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = int32(uint32(aJ) >> 2)
	aK = c + aI
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = aK
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if d5 != 83887360 {
		goto aQ
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if 1157627903 < uint32(d6) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bW
	goto x
aR:
	bW = bV + bU<<2
	goto z
w:
	if e == 0 {
		goto x
	}
	if g != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
ay:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bV != 0 {
		goto aR
	}
	goto az
aS:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bW = d2
	goto z
aJ:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aI = d3
	goto aK
y:
	bZ = -1
	b0 = 0
	if f < 14 {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if f == 14 {
		X = b1
		aL = bZ
		aM = b0
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	X = b1
	aL = d7
	aM = 1
A:
	b2 = aL - X
	if 2 <= b2 {
		goto aU
	}
aV:
	if aM != 0 {
		goto aW
	}
	aN = -1
aX:
	if 16 <= f {
		goto aY
	}
	b3 = -1
aZ:
	b4 = b3 - aN
	if 2 <= b4 {
		goto a0
	}
	if e == 0 {
		I = p
		k = b
		goto h
	}
	if g == 0 {
		goto aA
	}
	eT = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = eT
a1:
	cM = base.B2i32(g != 0)
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = 0
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if eU<<16 != 131072 {
		I = cM
		k = b
		goto h
	}
	cN = -1
	if f < 16 {
		goto a2
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if f == 16 {
		am = cO
		a7 = cN
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	am = cO
	a7 = eV
B:
	cP = a7 - am
	if 2 <= cP {
		goto a3
	}
	if g == 0 {
		goto a4
	}
	fv = *(*int64)(unsafe.Add(a, uint32(g)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = fv
	I = 1
	k = b
h:
	cR = -1
	cS = 0
	if f < 17 {
		goto a5
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if f == 17 {
		an = cT
		a8 = cR
		a9 = cS
		goto C
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	an = cT
	a8 = eX
	a9 = 1
C:
	cU = a8 - an
	if 2 <= cU {
		goto a6
	}
	if I == 0 {
		goto D
	}
	fw = *(*int64)(unsafe.Add(a, uint32(g)+60))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(g)+68))
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = fx
D:
	if a9 != 0 {
		goto a7
	}
	bc = -1
a8:
	if 19 <= f {
		goto a9
	}
	c0 = -1
ba:
	if 256 <= c0-bc {
		goto bb
	}
	if e == 0 {
		goto E
	}
	if g != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
aL:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bX = d4
	goto aM
aN:
	bY = e
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aT:
	X = -1
	aL = bZ
	aM = b0
	goto A
aU:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+40)) = int32(uint32(b2) >> 1)
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = c + X
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
aW:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aN = d8
	goto aX
aY:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b3 = d9
	goto aZ
a0:
	if e == 0 {
		goto bd
	}
	if g == 0 {
		goto be
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+48))
	b5 = Fn26545(m, eb)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+148)) = b5
	if b5 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	d = b
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
F:
	D = c + aN
	aX = int32(uint32(b4) >> 1)
	ck = 0
	if b == ck {
		aZ = ck
		goto G
	}
	if D == 0 {
		goto i
	}
	if aX == 0 {
		goto i
	}
	cl = int32(*(*int16)(unsafe.Add(a, uint32(D))))
	ad = cl & 65535
	if cl < 0 {
		goto bf
	}
	if uint32(aX) <= uint32(ad) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	cn = ad
	co = D + 2
bg:
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	aZ = 1
G:
	if aZ == 0 {
		goto bh
	}
	if b != 0 {
		goto bi
	}
	a0 = 0
bj:
	if 0 < a0 {
		goto bk
	}
bl:
	v = 65536
	a4 = 55296
bm:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ai = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cE <= v {
		goto bn
	}
	cJ = cE
bo:
	cK = base.B2i32(v+1023 < cJ)
bp:
	if cK == 0 {
		goto bq
	}
br:
	cL = a4 + 1
	if cL != 56320 {
		v = v + 1024
		a4 = cL
		goto bm
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	eQ = Fn26581(m, eP)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = eS
	goto a1
bs:
	Y = 0
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = Y
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 52
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(h))) = 24307000
	ed = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y < ed {
		goto bt
	}
	Z = int32(*(*int16)(unsafe.Add(a, _consts[139])))
	aO = 0
	ee = base.B2i32(aO <= Z)
	if ee == aO {
		goto bu
	}
	B = Z
bv:
	s = B & 65535
	b7 = Z&32767 - s
	eg = base.I32_div_s(b7, int32(2))
	b8 = eg + s
	eh = Fn26531(m, h, b8+1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	if eh != 0 {
		goto bw
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+148)) = h
	er = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < er {
		d = b
		goto a
	}
	goto F
be:
	h = Fn25405(m, 152)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	if h != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l3)+148)) = 0
	d = b
	goto a
bt:
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 1114112
	goto H
bu:
	ef = int32(*(*uint16)(unsafe.Add(a, _consts[140])))
	B = ef
	goto bv
bw:
	if aO <= Z {
		goto bx
	}
	aP = 2
by:
	b9 = aP<<1 + 23928656
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&65535 == 0 {
		goto I
	}
	ca = s & 3
	if 4 <= uint32(B&65535) {
		goto bz
	}
	aR = Y
bA:
	ce = 1
	aS = aP<<(uint(ce)%32) + aR<<(uint(ce)%32) + 23928656
	aT = C + aR<<2
	cf = ca
bB:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	*(*int32)(unsafe.Add(a, uint32(aT))) = en
	cg = cf - 1
	if cg != 0 {
		aS = aS + 2
		aT = aT + 4
		cf = cg
		goto bB
	}
I:
	if 2 <= b7 {
		goto bC
	}
	if B&65535 != 0 {
		ac = s
		goto J
	}
	aW = 0
bD:
	*(*int32)(unsafe.Add(a, uint32(C+aW<<2))) = 1114112
	cj = aW + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cj
	goto H
bx:
	aP = 1
	goto by
bz:
	y = C
	aQ = p
bF:
	aa = b9 + aQ
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	*(*int32)(unsafe.Add(a, uint32(y))) = ej
	cb = 4
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(aa+2))))
	*(*int32)(unsafe.Add(a, uint32(y+cb))) = ek
	cc = 8
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aa+cb))))
	*(*int32)(unsafe.Add(a, uint32(y+cc))) = el
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aa+6))))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = em
	cd = aQ + cc
	if s<<1&131064 != cd {
		y = y + 16
		aQ = cd
		goto bF
	}
	if ca == 0 {
		goto I
	}
	aR = s & 65532
	goto bA
J:
	eq = *(*int32)(unsafe.Add(a, uint32(C+ac<<2-4)))
	if eq == 1114112 {
		cj = ac
		goto bE
	}
	aW = ac
	goto bD
bC:
	ab = b9 + s<<1
	ch = s
	aU = C + s<<2
bG:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(ab+2))))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(aU))) = eo | ep<<16
	ci = 4
	aV = ch + 1
	if aV < b8 {
		ab = ab + ci
		ch = aV
		aU = aU + ci
		goto bG
	}
	ac = aV
	goto J
i:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = aY
	goto G
bf:
	cm = ad & 32767
	if uint32(aX) < uint32(cm+2) {
		goto i
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	cn = cm
	co = D + 4
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
bi:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cq = 2
	eu = base.I32_div_s(et-cp, cq)
	ev = base.I32_div_s(cp+eu+1, cq)
	a0 = ev
	goto bj
bk:
	ae = 0
bH:
	a1 = b + 780
	cr = b + 776
	if b == 0 {
		goto f
	}
	if ae < 0 {
		goto f
	}
	if a1 == 0 {
		goto f
	}
	if cr == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = ae << 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag < E {
		goto bI
	}
	a2 = (ag - E) << 1
	cx = cs - E
	if cx <= a2 {
		goto f
	}
	cy = 1
	cz = af + E<<(uint(cy)%32)
	a3 = cz + a2<<(uint(cy)%32)
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = eA<<16 | eB
	cA = a2 + 2
	if cx <= cA {
		F = 1114111
		goto j
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+6)))
	cB = 1
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(cz+cA<<(uint(cB)%32)))))
	F = eC | eD<<16 - cB
j:
	*(*int32)(unsafe.Add(a, uint32(cr))) = F
f:
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+780))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+776))
	eH = Fn26530(m, eE, eF, eG)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
	cC = ae + 1
	if a0 != cC {
		ae = cC
		goto bH
	}
	goto bl
bI:
	ct = 1
	cu = af + ag<<(uint(ct)%32)
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ew
	ah = ag | ct
	if uint32(ah) < uint32(E) {
		goto bJ
	}
	if cs <= ah {
		F = 1114111
		goto j
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+4)))
	cw = 1
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(af+ah<<(uint(cw)%32)))))
	F = ey | ez<<16 - cw
	goto j
bJ:
	cv = 1
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(af+ah<<(uint(cv)%32)))))
	F = ex - cv
	goto j
bn:
	a5 = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	G = a5 - 1
	if a5 < 2 {
		H = G
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ai+a5<<2-8)))
	if eJ <= v {
		H = G
		goto k
	}
	cF = int32(uint32(G) >> 1)
	if cF == 0 {
		H = G
		goto k
	}
	aj = cF
	cG = 0
	cH = G
bK:
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+aj<<2)))
	eK = base.B2i32(v < a6)
	if v < a6 {
		goto bL
	}
	ak = aj
bM:
	if v < a6 {
		goto bN
	}
	al = cH
bO:
	cI = int32(uint32(ak+al) >> 1)
	if ak != cI {
		aj = cI
		cG = ak
		cH = al
		goto bK
	}
	H = al
k:
	if H&1 != 0 {
		cK = 0
		goto bp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ai+H<<2)))
	cJ = eL
	goto bo
bL:
	ak = cG
	goto bM
bN:
	al = aj
	goto bO
bq:
	eM = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	eN = Fn26533(m, eM, a4)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto b
	}
	goto br
a2:
	am = -1
	a7 = cN
	goto B
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = int32(uint32(cP) >> 1)
	cQ = c + am
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cQ
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+1)))
	if eW<<8 == 512 {
		I = cM
		k = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	goto a
a4:
	I = 0
	k = b
	goto h
a5:
	an = -1
	a8 = cR
	a9 = cS
	goto C
a6:
	if e == 0 {
		goto bP
	}
	cV = c + an
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ba
	cW = int32(uint32(cU)>>1) - ba
	cX = cW - 17
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = cX
	if uint32(cW-274) <= 4294967041 {
		goto bQ
	}
	cY = cV + 2
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cY
	bb = cY + ba<<1
	cZ = bb + 32
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cZ
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+32)))
	if eY != 0 {
		goto K
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+34)))
	if eZ != 768 {
		goto K
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+cX<<1-2))))
	if e0 == 65280 {
		goto D
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
a7:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bc = e1
	goto a8
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	c3 = Fn24299(m, e4, x, k)
	a = m.M
	c4 = c2 & 65535
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if c4 != e5 {
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if e6 == 0 {
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if r != e7 {
		goto g
	}
	if r != 0 {
		goto bR
	}
bS:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if c3 != e9 {
		goto g
	}
	if c3 < 0 {
		d = k
		goto a
	}
	bi = k
	bj = x + 56
	da = 768
bT:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if db == dc {
		goto bU
	}
	de = db - dc
bV:
	if de == 0 {
		d = k
		goto a
	}
g:
	i = Fn24305(m, l3+20)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto b
	}
	if i == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c4
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	J = int32(uint32(c2)>>4)&7 | 4096
	ap = 0
	if J < ap {
		K = ap
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if J < df {
		goto bX
	}
	if J&2147483640 != 4096 {
		K = ap
		goto l
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	dg = 1
	dh = fc + df<<(uint(dg)%32) + J<<(uint(dg)%32) + -8192
bY:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	if di == 0 {
		K = ap
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	dj = 1
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(fd+di<<(uint(dj)%32))+2)))
	K = fe<<16 - dj
l:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	if K == 0 {
		goto bZ
	}
	if r != 0 {
		goto b0
	}
b1:
	ft = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fu = Fn24299(m, ft, i, i+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = fu
	d = k
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = c1
	goto E
b2:
	c1 = c + bc
	goto L
a9:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	c0 = e2
	goto ba
bb:
	if e != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
bc:
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	c1 = e3
	goto L
bR:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+40))
	c5 = r << 2
	bd = 0
	if c5 == bd {
		bh = bd
		goto M
	}
	be = A
	bf = e8
	c6 = c5
b3:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if c7 == c8 {
		goto b4
	}
	bh = c7 - c8
M:
	if bh != 0 {
		goto g
	}
	goto bS
b4:
	bg = 1
	c9 = c6 - bg
	if c9 != 0 {
		be = be + bg
		bf = bf + bg
		c6 = c9
		goto b3
	}
	bh = bd
	goto M
bU:
	bk = 1
	dd = da - bk
	if dd != 0 {
		bi = bi + bk
		bj = bj + bk
		da = dd
		goto bT
	}
	de = 0
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	d = k
	goto a
bX:
	fb = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	dh = fb + J<<1
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = k
	goto a
b0:
	dk = 0
	ff = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ff <= dk {
		goto b5
	}
m:
	goto b1
d:
	Fn24285(m, i, g, A, r, l4)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto b
	}
	goto m
b5:
	if R == 0 {
		goto d
	}
	if n == 0 {
		goto b6
	}
	if n < 2 {
		goto d
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if fl != 0 {
		goto d
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(w+n<<2-4))))
	if fm == 0 {
		goto d
	}
b7:
	fn = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if fn != 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = R
	bm = 0
	if n <= bm {
		aq = bm
		goto N
	}
	bn = w
	bo = bm
ca:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+2)))
	if fq != 0 {
		aq = bo
		goto N
	}
	dm = bo + 1
	if n != dm {
		bn = bn + 4
		bo = dm
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 0
	goto m
b6:
	bl = dk
cc:
	L = bl + R
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if fg == 0 {
		goto d
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	if fh == 0 {
		goto d
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	if fi == 0 {
		goto d
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(L+4))))
	if fj == 0 {
		goto d
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(L+5))))
	if fk == 0 {
		goto d
	}
	dl = bl + 5
	if dl != 255 {
		bl = dl
		goto cc
	}
	goto b7
b8:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+40))
	Fn25407(m, fo)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 0
	goto b9
N:
	if aq == n {
		goto cb
	}
	bp = 2
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w + aq<<(uint(bp)%32)
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(w+n<<(uint(bp)%32)-bp))))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = n - aq
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = fr << 16
	goto m
}
func Fn27399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, pc, A, iV, pd, pe, pf, iW, bd, iX, aw, ax, ay, be, iY, pg int32
	var bf, bg, iZ, i0, ap, i1, ph, J, az, bh, aA, i2, aB, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, aC, aD, jb, jc, aE, jd, je, jf, jg, jh, ji int32
	var jj, bi, jk, B, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, jz, jA, bj, C, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, aF, aG, bk, jS, aH, jT, jU, jV, jW int32
	var jX, jY, jZ, bl, bm, pi, K, aI, bn, aJ, j0, aK, j1, j2, j3, j4 int32
	var j5, j6, j7, j8, aL, aM, j9, ka, aN, kb, kc, kd, ke, kf, kg, kh int32
	var bo, ki, D, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int32
	var kw, kx, ky, bp, E, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, aO, aP, bq, kQ, aQ, kR, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, pj, aq, br, ar, bs, bt, am, k0, aR, k1, bu, k2 int32
	var aS, pk, k3, as, k4, N, at, bv, k5, aT, pl, aU, pm, pn, k6, po int32
	var pp, k7, k8, k9, la, an, pq, aV, aW, lb, lc, aX, pr, L, ld, aY int32
	var bw, aZ, le, a0, lf, lg, lh, li, lj, lk, ll, lm, a1, a2, ln, lo int32
	var a3, lp, lq, lr, ls, lt, lu, lv, bx, lw, F, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, by, G, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, a4, a5 int32
	var bz, l6, a6, l7, l8, l9, ma, mb, mc, md, a7, a8, me, mf, a9, mg int32
	var mh, mi, mj, mk, ml, mm, bA, H, mn, mo, mp, mq, mr, ms, mt, mu int32
	var mv, mw, mx, my, mz, mA, mB, mC, bB, I, mD, mE, mF, mG, mH, mI int32
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, ba, au, bb, mU, mV int32
	var mW, mX, mY, mZ, m0, bC, m1, m2 int32
	var ps, pt, pu, bD, m3, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF int64
	var pG, pH, pI, pJ, pK, bE, m4, b, j, k, bF, pL, O, bG, m5, bH int64
	var P, bI, bJ, Q, bK, bL, m6, bM, pM, bN, m7, bO, bP, bQ, bR, bS int64
	var bT, bU, m8, bV, pN, bW, m9, bX, bY, bZ, b0, b1, b2, na, b3, pO int64
	var b4, nb, b5, b6, b7, b8, b9, ca, cb, nc, cc, nd, cd, ce, cf, cg int64
	var ch, ci, cj, ne, ck, nf, cl, cm, cn, co, cp, cq, ng, cr, nh, cs int64
	var ct, cu, cv, cw, ni, cx, nj, cy, nk, c, l, n, cz, pP, R, cA int64
	var nl, cB, S, cC, cD, T, cE, cF, nm, cG, pQ, cH, nn, cI, cJ, cK int64
	var cL, cM, cN, cO, no, cP, pR, cQ, np, cR, cS, cT, cU, cV, cW, nq int64
	var cX, pS, cY, nr, cZ, c0, c1, c2, c3, c4, c5, ns, c6, nt, c7, c8 int64
	var c9, da, db, dc, dd, nu, de, nv, df, dg, dh, di, dj, dk, nw, dl int64
	var nx, dm, dn, do, dp, dq, ny, dr, nz, pT, pU, pV, pW, pX, pY, pZ int64
	var p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf int64
	var qg, ds, nA, d, o, p, dt, qh, U, du, nB, dv, V, dw, dx, W int64
	var dy, dz, nC, dA, qi, dB, nD, dC, dD, dE, dF, dG, dH, dI, nE, dJ int64
	var qj, dK, nF, dL, dM, dN, dO, dP, dQ, nG, dR, qk, dS, nH, dT, dU int64
	var dV, dW, dX, dY, dZ, nI, d0, nJ, d1, d2, d3, d4, d5, d6, d7, nK int64
	var d8, nL, d9, ea, eb, ec, ed, ee, nM, ef, nN, eg, eh, ei, ej, ek int64
	var nO, el, nP, em, nQ, e, q, r, en, ql, X, eo, nR, ep, Y, eq int64
	var er, Z, es, et, nS, eu, qm, ev, nT, ew, ex, ey, ez, eA, eB, eC int64
	var nU, eD, qn, eE, nV, eF, eG, eH, eI, eJ, eK, nW, eL, qo, eM, nX int64
	var eN, eO, eP, eQ, eR, eS, eT, nY, eU, nZ, eV, eW, eX, eY, eZ, e0 int64
	var e1, n0, e2, n1, e3, e4, e5, e6, e7, e8, n2, e9, n3, fa, fb, fc int64
	var fd, fe, n4, ff, n5, qp, qq, qr, qs, qt, qu, qv, qw, n6, qx, fg int64
	var n7, bc, av, n8, n9, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI int64
	var qJ, qK, qL, qM, qN, qO, fh, oa, f, s, t, fi, qP, aa, fj, ob int64
	var fk, ab, fl, fm, ac, fn, fo, oc, fp, qQ, fq, od, fr, fs, ft, fu int64
	var fv, fw, fx, oe, fy, qR, fz, of, fA, fB, fC, fD, fE, fF, og, fG int64
	var qS, fH, oh, fI, fJ, fK, fL, fM, fN, fO, oi, fP, oj, fQ, fR, fS int64
	var fT, fU, fV, fW, ok, fX, ol, fY, fZ, f0, f1, f2, f3, om, f4, on int64
	var f5, f6, f7, f8, f9, oo, ga, op, gb, oq, g, u, v, gc, qT, ad int64
	var gd, or, ge, ae, gf, gg, af, gh, gi, os, gj, qU, gk, ot, gl, gm int64
	var gn, gp, gq, gr, gs, ou, gt, qV, gu, ov, gv, gw, gx, gy, gz, gA int64
	var ow, gB, qW, gC, ox, gD, gE, gF, gG, gH, gI, gJ, oy, gK, oz, gL int64
	var gM, gN, gO, gP, gQ, gR, oA, gS, oB, gT, gU, gV, gW, gX, gY, oC int64
	var gZ, oD, g0, g1, g2, g3, g4, oE, g5, oF, qX, qY, qZ, q0, q1, q2 int64
	var q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, g6, oG, h, w, x, g7 int64
	var rd, ag, g8, oH, g9, ah, ha, hb, ai, hc, hd, oI, he, re, hf, oJ int64
	var hg, hh, hi, hj, hk, hl, hm, oK, hn, rf, ho, oL, hp, hq, hr, hs int64
	var ht, hu, oM, hv, rg, hw, oN, hx, hy, hz, hA, hB, hC, hD, oO, hE int64
	var oP, hF, hG, hH, hI, hJ, hK, hL, oQ, hM, oR, hN, hO, hP, hQ, hR int64
	var hS, oS, hT, oT, hU, hV, hW, hX, hY, oU, hZ, oV, h0, oW, i, y int64
	var z, h1, rh, aj, h2, oX, h3, ak, h4, h5, al, h6, h7, oY, h8, ri int64
	var h9, oZ, ia, ib, ic, id, ie, ig, ih, o0, ii, rj, ij, o1, ik, il int64
	var im, in, io, ip, o2, iq, rk, ir, o3, is, it, iu, iv, iw, ix, iy int64
	var o4, iz, o5, iA, iB, iC, iD, iE, iF, iG, o6, iH, o7, iI, iJ, iK int64
	var iL, iM, iN, o8, iO, o9, iP, iQ, iR, iS, iT, pa, iU, pb, rl, rm int64
	var rn, ro, rp, rq, rr, rs int64
	ao = 0
	pc = m.G0
	A = pc - 4096
	m.G0 = A
	if l0 == ao {
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if iV != 2 {
		goto f
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	iX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if iX != 0 {
		goto c
	}
	if 2 <= uint32(bd&255) {
		goto c
	}
	aw = bd
	ax = iW
	ay = 0
g:
	be = 0
	base.MemoryFill(m, A+3072, be, int32(1024))
	base.MemoryFill(m, A+2104, be, int32(968))
	*(*int64)(unsafe.Add(a, uint32(A)+2048)) = base.I64_extend_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(A)+2064)) = base.I64_extend_i32_u(aw) & 255
	*(*int64)(unsafe.Add(a, uint32(A)+2088)) = base.I64_extend_i32_u(iV)
	ps = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(A)+2056)) = ps
	pt = int64(*(*uint32)(unsafe.Add(a, uint32(l0+16))))
	*(*int64)(unsafe.Add(a, uint32(A)+2072)) = pt
	pu = int64(*(*uint32)(unsafe.Add(a, uint32(l0+8))))
	*(*int64)(unsafe.Add(a, uint32(A)+2080)) = pu
	iY = l0 + 20
	pg = *(*int32)(unsafe.Add(a, uint32(iY)))
	if pg == be {
		aq = ao
		br = aw
		ar = ay
		bs = ax
		bt = ao
		goto d
	}
	bf = ax
	bD = 0
	bg = ao
h:
	iZ = bg & 127
	if iZ == 0 {
		goto i
	}
	n6 = bD
j:
	qx = *(*int64)(unsafe.Add(a, uint32(A+1024+iZ<<3)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = qx
	kY = bg + 1
	kZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	if uint32(kY) < uint32(kZ) {
		bf = bf + 8
		bD = n6
		bg = kY
		goto h
	}
	aq = kZ
	br = aw
	ar = ay
	bs = ax
	bt = ao
d:
	am = br & 255
	k0 = ar | am
	if k0 != 0 {
		goto k
	}
	aR = 2
l:
	if uint32(aq) <= uint32(aR) {
		goto b
	}
	k1 = l0 + 24
	bu = *(*int32)(unsafe.Add(a, uint32(k1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = aR + bu*k2 + aq*am
	pk = base.I32_rem_u_s(aS, bu)
	if pk != 0 {
		goto m
	}
	k3 = bu - 1
n:
	fg = base.I64_extend_i32_u(k2)
	as = aq
	k4 = k3 + aS
	N = aR
	at = aS
	bv = aS << 10
o:
	k5 = 1
	aT = *(*int32)(unsafe.Add(a, uint32(k1)))
	pl = base.I32_rem_u_s(at, aT)
	if pl == k5 {
		goto p
	}
	aU = k4
q:
	if bt != 0 {
		goto r
	}
	k6 = bs + N<<3
s:
	n7 = *(*int64)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N
	po = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	pp = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(n7)>>32)), po)
	if k0 == 0 {
		goto t
	}
	bc = base.I64_extend_i32_u(pp)
u:
	if ar == 0 {
		goto v
	}
	if bc == fg {
		goto w
	}
	if N != 0 {
		goto x
	}
	k8 = -1
y:
	k9 = k8 - as
z:
	la = k9 + aT
	if am == 3 {
		an = la
		av = 0
		goto a
	}
	an = la
	av = base.I64_extend_i32_u(as * (am + 1))
a:
	pq = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(pq+4)))
	aW = 10
	n8 = n7 & 4294967295
	n9 = 32
	qy = base.I64_rem_u_s(av+base.I64_extend_i32_u(an-1)-int64(uint64(base.I64_extend_i32_u(an)*int64(uint64(n8*n8)>>(uint(n9)%64)))>>(uint(n9)%64)), base.I64_extend_i32_u(aT))
	lb = aV + aT*base.I32_wrap_i64(bc)<<(uint(aW)%32) + base.I32_wrap_i64(qy)<<(uint(aW)%32)
	lc = aV + aU<<(uint(aW)%32)
	aX = aV + at<<(uint(aW)%32)
	if ar != 0 {
		goto A
	}
	base.MemoryCopy(m, A+3072, lb, int32(1024))
	a7 = -1024
B:
	a8 = A + 3072 + a7
	me = 1024
	mf = a8 + me
	q5 = *(*int64)(unsafe.Add(a, uint32(mf)))
	a9 = a7 + lc
	q6 = *(*int64)(unsafe.Add(a, uint32(a9+me)))
	*(*int64)(unsafe.Add(a, uint32(mf))) = q5 ^ q6
	mg = 1032
	mh = a8 + mg
	q7 = *(*int64)(unsafe.Add(a, uint32(mh)))
	q8 = *(*int64)(unsafe.Add(a, uint32(a9+mg)))
	*(*int64)(unsafe.Add(a, uint32(mh))) = q7 ^ q8
	mi = 1040
	mj = a8 + mi
	q9 = *(*int64)(unsafe.Add(a, uint32(mj)))
	ra = *(*int64)(unsafe.Add(a, uint32(a9+mi)))
	*(*int64)(unsafe.Add(a, uint32(mj))) = q9 ^ ra
	mk = 1048
	ml = a8 + mk
	rb = *(*int64)(unsafe.Add(a, uint32(ml)))
	rc = *(*int64)(unsafe.Add(a, uint32(a9+mk)))
	*(*int64)(unsafe.Add(a, uint32(ml))) = rb ^ rc
	mm = a7 + 32
	if mm != 0 {
		a7 = mm
		goto B
	}
	base.MemoryCopy(m, A+2048, A+3072, int32(1024))
	bA = 0
C:
	H = A + 3072 + bA
	mn = H + 56
	g6 = *(*int64)(unsafe.Add(a, uint32(mn)))
	mo = H + 24
	oG = *(*int64)(unsafe.Add(a, uint32(mo)))
	h = 1
	w = 8589934590
	x = 4294967295
	g7 = g6 + oG + oG<<(uint(h)%64)&w*(g6&x)
	mp = H + 120
	rd = *(*int64)(unsafe.Add(a, uint32(mp)))
	ag = 32
	g8 = base.I64_rotl(g7^rd, ag)
	mq = H + 88
	oH = *(*int64)(unsafe.Add(a, uint32(mq)))
	g9 = g8 + oH + g8&x*(oH<<(uint(h)%64)&w)
	ah = 40
	ha = base.I64_rotl(g9^g6, ah)
	hb = ha + g7 + ha&x*(g7<<(uint(h)%64)&w)
	ai = 48
	hc = base.I64_rotl(hb^g8, ai)
	mr = H + 40
	hd = *(*int64)(unsafe.Add(a, uint32(mr)))
	ms = H + 8
	oI = *(*int64)(unsafe.Add(a, uint32(ms)))
	he = hd + oI + oI<<(uint(h)%64)&w*(hd&x)
	mt = H + 104
	re = *(*int64)(unsafe.Add(a, uint32(mt)))
	hf = base.I64_rotl(he^re, ag)
	mu = H + 72
	oJ = *(*int64)(unsafe.Add(a, uint32(mu)))
	hg = hf + oJ + hf&x*(oJ<<(uint(h)%64)&w)
	hh = base.I64_rotl(hg^hd, ah)
	hi = hh + he + hh&x*(he<<(uint(h)%64)&w)
	hj = base.I64_rotl(hi^hf, ai)
	hk = hj + hg + hj&x*(hg<<(uint(h)%64)&w)
	hl = base.I64_rotl(hk^hh, h)
	mv = H + 32
	hm = *(*int64)(unsafe.Add(a, uint32(mv)))
	oK = *(*int64)(unsafe.Add(a, uint32(H)))
	hn = hm + oK + oK<<(uint(h)%64)&w*(hm&x)
	mw = H + 96
	rf = *(*int64)(unsafe.Add(a, uint32(mw)))
	ho = base.I64_rotl(hn^rf, ag)
	mx = H - -64
	oL = *(*int64)(unsafe.Add(a, uint32(mx)))
	hp = ho + oL + ho&x*(oL<<(uint(h)%64)&w)
	hq = base.I64_rotl(hp^hm, ah)
	hr = hq + hn + hq&x*(hn<<(uint(h)%64)&w)
	hs = hl + hr + hl&x*(hr<<(uint(h)%64)&w)
	ht = base.I64_rotl(hc^hs, ag)
	my = H + 48
	hu = *(*int64)(unsafe.Add(a, uint32(my)))
	mz = H + 16
	oM = *(*int64)(unsafe.Add(a, uint32(mz)))
	hv = hu + oM + oM<<(uint(h)%64)&w*(hu&x)
	mA = H + 112
	rg = *(*int64)(unsafe.Add(a, uint32(mA)))
	hw = base.I64_rotl(hv^rg, ag)
	mB = H + 80
	oN = *(*int64)(unsafe.Add(a, uint32(mB)))
	hx = hw + oN + hw&x*(oN<<(uint(h)%64)&w)
	hy = base.I64_rotl(hx^hu, ah)
	hz = hy + hv + hy&x*(hv<<(uint(h)%64)&w)
	hA = base.I64_rotl(hz^hw, ai)
	hB = hA + hx + hA&x*(hx<<(uint(h)%64)&w)
	hC = ht + hB + ht&x*(hB<<(uint(h)%64)&w)
	hD = base.I64_rotl(hC^hl, ah)
	oO = hD + hs + hD&x*(hs<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(H))) = oO
	hE = base.I64_rotl(oO^ht, ai)
	*(*int64)(unsafe.Add(a, uint32(mp))) = hE
	oP = hE + hC + hE&x*(hC<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(mB))) = oP
	*(*int64)(unsafe.Add(a, uint32(mr))) = base.I64_rotl(hD^oP, h)
	hF = base.I64_rotl(hB^hy, h)
	hG = hF + hi + hF&x*(hi<<(uint(h)%64)&w)
	hH = base.I64_rotl(hr^ho, ai)
	hI = base.I64_rotl(hG^hH, ag)
	hJ = hc + g9 + hc&x*(g9<<(uint(h)%64)&w)
	hK = hI + hJ + hI&x*(hJ<<(uint(h)%64)&w)
	hL = base.I64_rotl(hK^hF, ah)
	oQ = hL + hG + hL&x*(hG<<(uint(h)%64)&w)
	hM = base.I64_rotl(oQ^hI, ai)
	*(*int64)(unsafe.Add(a, uint32(mw))) = hM
	*(*int64)(unsafe.Add(a, uint32(ms))) = oQ
	oR = hM + hK + hM&x*(hK<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(mq))) = oR
	*(*int64)(unsafe.Add(a, uint32(my))) = base.I64_rotl(hL^oR, h)
	hN = base.I64_rotl(ha^hJ, h)
	hO = hN + hz + hN&x*(hz<<(uint(h)%64)&w)
	hP = base.I64_rotl(hO^hj, ag)
	hQ = hH + hp + hH&x*(hp<<(uint(h)%64)&w)
	hR = hP + hQ + hP&x*(hQ<<(uint(h)%64)&w)
	hS = base.I64_rotl(hR^hN, ah)
	oS = hS + hO + hS&x*(hO<<(uint(h)%64)&w)
	hT = base.I64_rotl(oS^hP, ai)
	*(*int64)(unsafe.Add(a, uint32(mt))) = hT
	*(*int64)(unsafe.Add(a, uint32(mz))) = oS
	oT = hT + hR + hT&x*(hR<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(mx))) = oT
	*(*int64)(unsafe.Add(a, uint32(mn))) = base.I64_rotl(hS^oT, h)
	hU = base.I64_rotl(hQ^hq, h)
	hV = hb + hU + hb<<(uint(h)%64)&w*(hU&x)
	hW = base.I64_rotl(hV^hA, ag)
	hX = hW + hk + hW&x*(hk<<(uint(h)%64)&w)
	hY = base.I64_rotl(hX^hU, ah)
	oU = hY + hV + hY&x*(hV<<(uint(h)%64)&w)
	hZ = base.I64_rotl(oU^hW, ai)
	*(*int64)(unsafe.Add(a, uint32(mA))) = hZ
	*(*int64)(unsafe.Add(a, uint32(mo))) = oU
	oV = hZ + hX + hZ&x*(hX<<(uint(h)%64)&w)
	*(*int64)(unsafe.Add(a, uint32(mu))) = oV
	*(*int64)(unsafe.Add(a, uint32(mv))) = base.I64_rotl(hY^oV, h)
	mC = bA + 128
	if mC != 1024 {
		bA = mC
		goto C
	}
	bB = 0
D:
	I = A + 3072 + bB
	mD = I + 392
	h0 = *(*int64)(unsafe.Add(a, uint32(mD)))
	mE = I + 136
	oW = *(*int64)(unsafe.Add(a, uint32(mE)))
	i = 1
	y = 8589934590
	z = 4294967295
	h1 = h0 + oW + oW<<(uint(i)%64)&y*(h0&z)
	mF = I + 904
	rh = *(*int64)(unsafe.Add(a, uint32(mF)))
	aj = 32
	h2 = base.I64_rotl(h1^rh, aj)
	mG = I + 648
	oX = *(*int64)(unsafe.Add(a, uint32(mG)))
	h3 = h2 + oX + h2&z*(oX<<(uint(i)%64)&y)
	ak = 40
	h4 = base.I64_rotl(h3^h0, ak)
	h5 = h4 + h1 + h4&z*(h1<<(uint(i)%64)&y)
	al = 48
	h6 = base.I64_rotl(h5^h2, al)
	mH = I + 264
	h7 = *(*int64)(unsafe.Add(a, uint32(mH)))
	mI = I + 8
	oY = *(*int64)(unsafe.Add(a, uint32(mI)))
	h8 = h7 + oY + oY<<(uint(i)%64)&y*(h7&z)
	mJ = I + 776
	ri = *(*int64)(unsafe.Add(a, uint32(mJ)))
	h9 = base.I64_rotl(h8^ri, aj)
	mK = I + 520
	oZ = *(*int64)(unsafe.Add(a, uint32(mK)))
	ia = h9 + oZ + h9&z*(oZ<<(uint(i)%64)&y)
	ib = base.I64_rotl(ia^h7, ak)
	ic = ib + h8 + ib&z*(h8<<(uint(i)%64)&y)
	id = base.I64_rotl(ic^h9, al)
	ie = id + ia + id&z*(ia<<(uint(i)%64)&y)
	ig = base.I64_rotl(ie^ib, i)
	mL = I + 256
	ih = *(*int64)(unsafe.Add(a, uint32(mL)))
	o0 = *(*int64)(unsafe.Add(a, uint32(I)))
	ii = ih + o0 + o0<<(uint(i)%64)&y*(ih&z)
	mM = I + 768
	rj = *(*int64)(unsafe.Add(a, uint32(mM)))
	ij = base.I64_rotl(ii^rj, aj)
	mN = I + 512
	o1 = *(*int64)(unsafe.Add(a, uint32(mN)))
	ik = ij + o1 + ij&z*(o1<<(uint(i)%64)&y)
	il = base.I64_rotl(ik^ih, ak)
	im = il + ii + il&z*(ii<<(uint(i)%64)&y)
	in = ig + im + ig&z*(im<<(uint(i)%64)&y)
	io = base.I64_rotl(h6^in, aj)
	mO = I + 384
	ip = *(*int64)(unsafe.Add(a, uint32(mO)))
	mP = 128
	mQ = I + mP
	o2 = *(*int64)(unsafe.Add(a, uint32(mQ)))
	iq = ip + o2 + o2<<(uint(i)%64)&y*(ip&z)
	mR = I + 896
	rk = *(*int64)(unsafe.Add(a, uint32(mR)))
	ir = base.I64_rotl(iq^rk, aj)
	mS = I + 640
	o3 = *(*int64)(unsafe.Add(a, uint32(mS)))
	is = ir + o3 + ir&z*(o3<<(uint(i)%64)&y)
	it = base.I64_rotl(is^ip, ak)
	iu = it + iq + it&z*(iq<<(uint(i)%64)&y)
	iv = base.I64_rotl(iu^ir, al)
	iw = iv + is + iv&z*(is<<(uint(i)%64)&y)
	ix = io + iw + io&z*(iw<<(uint(i)%64)&y)
	iy = base.I64_rotl(ix^ig, ak)
	o4 = iy + in + iy&z*(in<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(I))) = o4
	iz = base.I64_rotl(o4^io, al)
	*(*int64)(unsafe.Add(a, uint32(mF))) = iz
	o5 = iz + ix + iz&z*(ix<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(mS))) = o5
	*(*int64)(unsafe.Add(a, uint32(mH))) = base.I64_rotl(iy^o5, i)
	iA = base.I64_rotl(iw^it, i)
	iB = iA + ic + iA&z*(ic<<(uint(i)%64)&y)
	iC = base.I64_rotl(im^ij, al)
	iD = base.I64_rotl(iB^iC, aj)
	iE = h6 + h3 + h6&z*(h3<<(uint(i)%64)&y)
	iF = iD + iE + iD&z*(iE<<(uint(i)%64)&y)
	iG = base.I64_rotl(iF^iA, ak)
	o6 = iG + iB + iG&z*(iB<<(uint(i)%64)&y)
	iH = base.I64_rotl(o6^iD, al)
	*(*int64)(unsafe.Add(a, uint32(mM))) = iH
	*(*int64)(unsafe.Add(a, uint32(mI))) = o6
	o7 = iH + iF + iH&z*(iF<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(mG))) = o7
	*(*int64)(unsafe.Add(a, uint32(mO))) = base.I64_rotl(iG^o7, i)
	iI = base.I64_rotl(h4^iE, i)
	iJ = iI + iu + iI&z*(iu<<(uint(i)%64)&y)
	iK = base.I64_rotl(iJ^id, aj)
	iL = iC + ik + iC&z*(ik<<(uint(i)%64)&y)
	iM = iK + iL + iK&z*(iL<<(uint(i)%64)&y)
	iN = base.I64_rotl(iM^iI, ak)
	o8 = iN + iJ + iN&z*(iJ<<(uint(i)%64)&y)
	iO = base.I64_rotl(o8^iK, al)
	*(*int64)(unsafe.Add(a, uint32(mJ))) = iO
	*(*int64)(unsafe.Add(a, uint32(mQ))) = o8
	o9 = iO + iM + iO&z*(iM<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(mN))) = o9
	*(*int64)(unsafe.Add(a, uint32(mD))) = base.I64_rotl(iN^o9, i)
	iP = base.I64_rotl(iL^il, i)
	iQ = h5 + iP + h5<<(uint(i)%64)&y*(iP&z)
	iR = base.I64_rotl(iQ^iv, aj)
	iS = iR + ie + iR&z*(ie<<(uint(i)%64)&y)
	iT = base.I64_rotl(iS^iP, ak)
	pa = iT + iQ + iT&z*(iQ<<(uint(i)%64)&y)
	iU = base.I64_rotl(pa^iR, al)
	*(*int64)(unsafe.Add(a, uint32(mR))) = iU
	*(*int64)(unsafe.Add(a, uint32(mE))) = pa
	pb = iU + iS + iU&z*(iS<<(uint(i)%64)&y)
	*(*int64)(unsafe.Add(a, uint32(mK))) = pb
	*(*int64)(unsafe.Add(a, uint32(mL))) = base.I64_rotl(iT^pb, i)
	mT = bB + 16
	if mT != mP {
		bB = mT
		goto D
	}
	base.MemoryCopy(m, aX, A+2048, int32(1024))
	ba = 0
E:
	au = ba + (bv + aV)
	rl = *(*int64)(unsafe.Add(a, uint32(au)))
	bb = A + 3072 + ba
	rm = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(au))) = rl ^ rm
	mU = 8
	mV = au + mU
	rn = *(*int64)(unsafe.Add(a, uint32(mV)))
	ro = *(*int64)(unsafe.Add(a, uint32(bb+mU)))
	*(*int64)(unsafe.Add(a, uint32(mV))) = rn ^ ro
	mW = 16
	mX = au + mW
	rp = *(*int64)(unsafe.Add(a, uint32(mX)))
	rq = *(*int64)(unsafe.Add(a, uint32(bb+mW)))
	*(*int64)(unsafe.Add(a, uint32(mX))) = rp ^ rq
	mY = 24
	mZ = au + mY
	rr = *(*int64)(unsafe.Add(a, uint32(mZ)))
	rs = *(*int64)(unsafe.Add(a, uint32(bb+mY)))
	*(*int64)(unsafe.Add(a, uint32(mZ))) = rr ^ rs
	m0 = ba + 32
	if m0 != 1024 {
		ba = m0
		goto E
	}
e:
	bC = 1
	m1 = N + bC
	m2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(m1) < uint32(m2) {
		as = m2
		k4 = aU + bC
		N = m1
		at = at + bC
		bv = bv + 1024
		goto o
	}
b:
	m.G0 = A + 4096
	return
c:
	pj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aq = pj
	br = bd
	ar = iX
	bs = iW
	bt = 1
	goto d
f:
	pd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	pf = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = pe
	ax = pd
	ay = pf
	goto g
i:
	m3 = bD + 1
	*(*int64)(unsafe.Add(a, uint32(A)+2096)) = m3
	i0 = 0
	ap = 1024
	base.MemoryFill(m, A, i0, ap)
	base.MemoryFill(m, A+ap, i0, ap)
	i1 = 2048
	ph = m.G0
	J = ph - i1
	m.G0 = J
	base.MemoryCopy(m, J+ap, A+i1, ap)
	az = -1024
F:
	bh = 1024
	aA = J + bh + az
	i2 = aA + bh
	pv = *(*int64)(unsafe.Add(a, uint32(i2)))
	aB = A + 3072 + az
	pw = *(*int64)(unsafe.Add(a, uint32(aB+bh)))
	*(*int64)(unsafe.Add(a, uint32(i2))) = pv ^ pw
	i3 = 1032
	i4 = aA + i3
	px = *(*int64)(unsafe.Add(a, uint32(i4)))
	py = *(*int64)(unsafe.Add(a, uint32(aB+i3)))
	*(*int64)(unsafe.Add(a, uint32(i4))) = px ^ py
	i5 = 1040
	i6 = aA + i5
	pz = *(*int64)(unsafe.Add(a, uint32(i6)))
	pA = *(*int64)(unsafe.Add(a, uint32(aB+i5)))
	*(*int64)(unsafe.Add(a, uint32(i6))) = pz ^ pA
	i7 = 1048
	i8 = aA + i7
	pB = *(*int64)(unsafe.Add(a, uint32(i8)))
	pC = *(*int64)(unsafe.Add(a, uint32(aB+i7)))
	*(*int64)(unsafe.Add(a, uint32(i8))) = pB ^ pC
	i9 = az + 32
	if i9 != 0 {
		az = i9
		goto F
	}
	ja = 1024
	base.MemoryCopy(m, J, J+ja, ja)
	aC = -1024
G:
	aD = aC + J
	jb = 1024
	jc = aD + jb
	pD = *(*int64)(unsafe.Add(a, uint32(jc)))
	aE = aC + A
	pE = *(*int64)(unsafe.Add(a, uint32(aE+jb)))
	*(*int64)(unsafe.Add(a, uint32(jc))) = pD ^ pE
	jd = 1032
	je = aD + jd
	pF = *(*int64)(unsafe.Add(a, uint32(je)))
	pG = *(*int64)(unsafe.Add(a, uint32(aE+jd)))
	*(*int64)(unsafe.Add(a, uint32(je))) = pF ^ pG
	jf = 1040
	jg = aD + jf
	pH = *(*int64)(unsafe.Add(a, uint32(jg)))
	pI = *(*int64)(unsafe.Add(a, uint32(aE+jf)))
	*(*int64)(unsafe.Add(a, uint32(jg))) = pH ^ pI
	jh = 1048
	ji = aD + jh
	pJ = *(*int64)(unsafe.Add(a, uint32(ji)))
	pK = *(*int64)(unsafe.Add(a, uint32(aE+jh)))
	*(*int64)(unsafe.Add(a, uint32(ji))) = pJ ^ pK
	jj = aC + 32
	if jj != 0 {
		aC = jj
		goto G
	}
	bi = 0
H:
	jk = 1024
	B = J + jk + bi
	jl = B + 56
	bE = *(*int64)(unsafe.Add(a, uint32(jl)))
	jm = B + 24
	m4 = *(*int64)(unsafe.Add(a, uint32(jm)))
	b = 1
	j = 8589934590
	k = 4294967295
	bF = bE + m4 + m4<<(uint(b)%64)&j*(bE&k)
	jn = B + 120
	pL = *(*int64)(unsafe.Add(a, uint32(jn)))
	O = 32
	bG = base.I64_rotl(bF^pL, O)
	jo = B + 88
	m5 = *(*int64)(unsafe.Add(a, uint32(jo)))
	bH = bG + m5 + m5<<(uint(b)%64)&j*(bG&k)
	P = 40
	bI = base.I64_rotl(bH^bE, P)
	bJ = bI + bF + bI&k*(bF<<(uint(b)%64)&j)
	Q = 48
	bK = base.I64_rotl(bJ^bG, Q)
	jp = B + 40
	bL = *(*int64)(unsafe.Add(a, uint32(jp)))
	jq = B + 8
	m6 = *(*int64)(unsafe.Add(a, uint32(jq)))
	bM = bL + m6 + m6<<(uint(b)%64)&j*(bL&k)
	jr = B + 104
	pM = *(*int64)(unsafe.Add(a, uint32(jr)))
	bN = base.I64_rotl(bM^pM, O)
	js = B + 72
	m7 = *(*int64)(unsafe.Add(a, uint32(js)))
	bO = bN + m7 + m7<<(uint(b)%64)&j*(bN&k)
	bP = base.I64_rotl(bO^bL, P)
	bQ = bP + bM + bP&k*(bM<<(uint(b)%64)&j)
	bR = base.I64_rotl(bQ^bN, Q)
	bS = bR + bO + bR&k*(bO<<(uint(b)%64)&j)
	bT = base.I64_rotl(bS^bP, b)
	jt = B + 32
	bU = *(*int64)(unsafe.Add(a, uint32(jt)))
	m8 = *(*int64)(unsafe.Add(a, uint32(B)))
	bV = bU + m8 + m8<<(uint(b)%64)&j*(bU&k)
	ju = B + 96
	pN = *(*int64)(unsafe.Add(a, uint32(ju)))
	bW = base.I64_rotl(bV^pN, O)
	jv = B - -64
	m9 = *(*int64)(unsafe.Add(a, uint32(jv)))
	bX = bW + m9 + m9<<(uint(b)%64)&j*(bW&k)
	bY = base.I64_rotl(bX^bU, P)
	bZ = bY + bV + bY&k*(bV<<(uint(b)%64)&j)
	b0 = bT + bZ + bT&k*(bZ<<(uint(b)%64)&j)
	b1 = base.I64_rotl(bK^b0, O)
	jw = B + 48
	b2 = *(*int64)(unsafe.Add(a, uint32(jw)))
	jx = B + 16
	na = *(*int64)(unsafe.Add(a, uint32(jx)))
	b3 = b2 + na + na<<(uint(b)%64)&j*(b2&k)
	jy = B + 112
	pO = *(*int64)(unsafe.Add(a, uint32(jy)))
	b4 = base.I64_rotl(b3^pO, O)
	jz = B + 80
	nb = *(*int64)(unsafe.Add(a, uint32(jz)))
	b5 = b4 + nb + nb<<(uint(b)%64)&j*(b4&k)
	b6 = base.I64_rotl(b5^b2, P)
	b7 = b6 + b3 + b6&k*(b3<<(uint(b)%64)&j)
	b8 = base.I64_rotl(b7^b4, Q)
	b9 = b8 + b5 + b8&k*(b5<<(uint(b)%64)&j)
	ca = b1 + b9 + b1&k*(b9<<(uint(b)%64)&j)
	cb = base.I64_rotl(ca^bT, P)
	nc = cb + b0 + cb&k*(b0<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(B))) = nc
	cc = base.I64_rotl(nc^b1, Q)
	*(*int64)(unsafe.Add(a, uint32(jn))) = cc
	nd = cc + ca + cc&k*(ca<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(jz))) = nd
	*(*int64)(unsafe.Add(a, uint32(jp))) = base.I64_rotl(cb^nd, b)
	cd = bK + bH + bK&k*(bH<<(uint(b)%64)&j)
	ce = base.I64_rotl(b9^b6, b)
	cf = ce + bQ + ce&k*(bQ<<(uint(b)%64)&j)
	cg = base.I64_rotl(bZ^bW, Q)
	ch = base.I64_rotl(cf^cg, O)
	ci = cd + ch + cd<<(uint(b)%64)&j*(ch&k)
	cj = base.I64_rotl(ci^ce, P)
	ne = cj + cf + cj&k*(cf<<(uint(b)%64)&j)
	ck = base.I64_rotl(ne^ch, Q)
	*(*int64)(unsafe.Add(a, uint32(ju))) = ck
	*(*int64)(unsafe.Add(a, uint32(jq))) = ne
	nf = ck + ci + ck&k*(ci<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(jo))) = nf
	*(*int64)(unsafe.Add(a, uint32(jw))) = base.I64_rotl(nf^cj, b)
	cl = base.I64_rotl(cd^bI, b)
	cm = cl + b7 + cl&k*(b7<<(uint(b)%64)&j)
	cn = base.I64_rotl(cm^bR, O)
	co = cg + bX + cg&k*(bX<<(uint(b)%64)&j)
	cp = cn + co + cn&k*(co<<(uint(b)%64)&j)
	cq = base.I64_rotl(cp^cl, P)
	ng = cq + cm + cq&k*(cm<<(uint(b)%64)&j)
	cr = base.I64_rotl(ng^cn, Q)
	*(*int64)(unsafe.Add(a, uint32(jr))) = cr
	*(*int64)(unsafe.Add(a, uint32(jx))) = ng
	nh = cr + cp + cr&k*(cp<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(jv))) = nh
	*(*int64)(unsafe.Add(a, uint32(jl))) = base.I64_rotl(nh^cq, b)
	cs = base.I64_rotl(co^bY, b)
	ct = bJ + cs + bJ<<(uint(b)%64)&j*(cs&k)
	cu = base.I64_rotl(ct^b8, O)
	cv = cu + bS + cu&k*(bS<<(uint(b)%64)&j)
	cw = base.I64_rotl(cv^cs, P)
	ni = cw + ct + cw&k*(ct<<(uint(b)%64)&j)
	cx = base.I64_rotl(ni^cu, Q)
	*(*int64)(unsafe.Add(a, uint32(jy))) = cx
	*(*int64)(unsafe.Add(a, uint32(jm))) = ni
	nj = cv + cx + cx&k*(cv<<(uint(b)%64)&j)
	*(*int64)(unsafe.Add(a, uint32(js))) = nj
	*(*int64)(unsafe.Add(a, uint32(jt))) = base.I64_rotl(cw^nj, b)
	jA = bi + 128
	if jA != jk {
		bi = jA
		goto H
	}
	bj = 0
I:
	C = J + 1024 + bj
	jB = C + 392
	cy = *(*int64)(unsafe.Add(a, uint32(jB)))
	jC = C + 136
	nk = *(*int64)(unsafe.Add(a, uint32(jC)))
	c = 1
	l = 8589934590
	n = 4294967295
	cz = cy + nk + nk<<(uint(c)%64)&l*(cy&n)
	jD = C + 904
	pP = *(*int64)(unsafe.Add(a, uint32(jD)))
	R = 32
	cA = base.I64_rotl(cz^pP, R)
	jE = C + 648
	nl = *(*int64)(unsafe.Add(a, uint32(jE)))
	cB = cA + nl + nl<<(uint(c)%64)&l*(cA&n)
	S = 40
	cC = base.I64_rotl(cB^cy, S)
	cD = cC + cz + cC&n*(cz<<(uint(c)%64)&l)
	T = 48
	cE = base.I64_rotl(cD^cA, T)
	jF = C + 264
	cF = *(*int64)(unsafe.Add(a, uint32(jF)))
	jG = C + 8
	nm = *(*int64)(unsafe.Add(a, uint32(jG)))
	cG = cF + nm + nm<<(uint(c)%64)&l*(cF&n)
	jH = C + 776
	pQ = *(*int64)(unsafe.Add(a, uint32(jH)))
	cH = base.I64_rotl(cG^pQ, R)
	jI = C + 520
	nn = *(*int64)(unsafe.Add(a, uint32(jI)))
	cI = cH + nn + nn<<(uint(c)%64)&l*(cH&n)
	cJ = base.I64_rotl(cI^cF, S)
	cK = cJ + cG + cJ&n*(cG<<(uint(c)%64)&l)
	cL = base.I64_rotl(cK^cH, T)
	cM = cL + cI + cL&n*(cI<<(uint(c)%64)&l)
	cN = base.I64_rotl(cM^cJ, c)
	jJ = C + 256
	cO = *(*int64)(unsafe.Add(a, uint32(jJ)))
	no = *(*int64)(unsafe.Add(a, uint32(C)))
	cP = cO + no + no<<(uint(c)%64)&l*(cO&n)
	jK = C + 768
	pR = *(*int64)(unsafe.Add(a, uint32(jK)))
	cQ = base.I64_rotl(cP^pR, R)
	jL = C + 512
	np = *(*int64)(unsafe.Add(a, uint32(jL)))
	cR = cQ + np + np<<(uint(c)%64)&l*(cQ&n)
	cS = base.I64_rotl(cR^cO, S)
	cT = cS + cP + cS&n*(cP<<(uint(c)%64)&l)
	cU = cN + cT + cN&n*(cT<<(uint(c)%64)&l)
	cV = base.I64_rotl(cE^cU, R)
	jM = C + 384
	cW = *(*int64)(unsafe.Add(a, uint32(jM)))
	jN = 128
	jO = C + jN
	nq = *(*int64)(unsafe.Add(a, uint32(jO)))
	cX = cW + nq + nq<<(uint(c)%64)&l*(cW&n)
	jP = C + 896
	pS = *(*int64)(unsafe.Add(a, uint32(jP)))
	cY = base.I64_rotl(cX^pS, R)
	jQ = C + 640
	nr = *(*int64)(unsafe.Add(a, uint32(jQ)))
	cZ = cY + nr + nr<<(uint(c)%64)&l*(cY&n)
	c0 = base.I64_rotl(cZ^cW, S)
	c1 = c0 + cX + c0&n*(cX<<(uint(c)%64)&l)
	c2 = base.I64_rotl(c1^cY, T)
	c3 = c2 + cZ + c2&n*(cZ<<(uint(c)%64)&l)
	c4 = cV + c3 + cV&n*(c3<<(uint(c)%64)&l)
	c5 = base.I64_rotl(c4^cN, S)
	ns = c5 + cU + c5&n*(cU<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(C))) = ns
	c6 = base.I64_rotl(ns^cV, T)
	*(*int64)(unsafe.Add(a, uint32(jD))) = c6
	nt = c6 + c4 + c6&n*(c4<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(jQ))) = nt
	*(*int64)(unsafe.Add(a, uint32(jF))) = base.I64_rotl(c5^nt, c)
	c7 = cE + cB + cE&n*(cB<<(uint(c)%64)&l)
	c8 = base.I64_rotl(c3^c0, c)
	c9 = c8 + cK + c8&n*(cK<<(uint(c)%64)&l)
	da = base.I64_rotl(cT^cQ, T)
	db = base.I64_rotl(c9^da, R)
	dc = c7 + db + c7<<(uint(c)%64)&l*(db&n)
	dd = base.I64_rotl(dc^c8, S)
	nu = dd + c9 + dd&n*(c9<<(uint(c)%64)&l)
	de = base.I64_rotl(nu^db, T)
	*(*int64)(unsafe.Add(a, uint32(jK))) = de
	*(*int64)(unsafe.Add(a, uint32(jG))) = nu
	nv = de + dc + de&n*(dc<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(jE))) = nv
	*(*int64)(unsafe.Add(a, uint32(jM))) = base.I64_rotl(nv^dd, c)
	df = base.I64_rotl(c7^cC, c)
	dg = df + c1 + df&n*(c1<<(uint(c)%64)&l)
	dh = base.I64_rotl(dg^cL, R)
	di = da + cR + da&n*(cR<<(uint(c)%64)&l)
	dj = dh + di + dh&n*(di<<(uint(c)%64)&l)
	dk = base.I64_rotl(dj^df, S)
	nw = dk + dg + dk&n*(dg<<(uint(c)%64)&l)
	dl = base.I64_rotl(nw^dh, T)
	*(*int64)(unsafe.Add(a, uint32(jH))) = dl
	*(*int64)(unsafe.Add(a, uint32(jO))) = nw
	nx = dl + dj + dl&n*(dj<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(jL))) = nx
	*(*int64)(unsafe.Add(a, uint32(jB))) = base.I64_rotl(nx^dk, c)
	dm = base.I64_rotl(di^cS, c)
	dn = cD + dm + cD<<(uint(c)%64)&l*(dm&n)
	do = base.I64_rotl(dn^c2, R)
	dp = do + cM + do&n*(cM<<(uint(c)%64)&l)
	dq = base.I64_rotl(dp^dm, S)
	ny = dq + dn + dq&n*(dn<<(uint(c)%64)&l)
	dr = base.I64_rotl(ny^do, T)
	*(*int64)(unsafe.Add(a, uint32(jP))) = dr
	*(*int64)(unsafe.Add(a, uint32(jC))) = ny
	nz = dp + dr + dr&n*(dp<<(uint(c)%64)&l)
	*(*int64)(unsafe.Add(a, uint32(jI))) = nz
	*(*int64)(unsafe.Add(a, uint32(jJ))) = base.I64_rotl(dq^nz, c)
	jR = bj + 16
	if jR != jN {
		bj = jR
		goto I
	}
	base.MemoryCopy(m, A, J, int32(1024))
	aF = -1024
J:
	aG = aF + A
	bk = 1024
	jS = aG + bk
	pT = *(*int64)(unsafe.Add(a, uint32(jS)))
	aH = J + bk + aF
	pU = *(*int64)(unsafe.Add(a, uint32(aH+bk)))
	*(*int64)(unsafe.Add(a, uint32(jS))) = pT ^ pU
	jT = 1032
	jU = aG + jT
	pV = *(*int64)(unsafe.Add(a, uint32(jU)))
	pW = *(*int64)(unsafe.Add(a, uint32(aH+jT)))
	*(*int64)(unsafe.Add(a, uint32(jU))) = pV ^ pW
	jV = 1040
	jW = aG + jV
	pX = *(*int64)(unsafe.Add(a, uint32(jW)))
	pY = *(*int64)(unsafe.Add(a, uint32(aH+jV)))
	*(*int64)(unsafe.Add(a, uint32(jW))) = pX ^ pY
	jX = 1048
	jY = aG + jX
	pZ = *(*int64)(unsafe.Add(a, uint32(jY)))
	p0 = *(*int64)(unsafe.Add(a, uint32(aH+jX)))
	*(*int64)(unsafe.Add(a, uint32(jY))) = pZ ^ p0
	jZ = aF + 32
	if jZ != 0 {
		aF = jZ
		goto J
	}
	m.G0 = J + 2048
	bl = 1024
	bm = A + bl
	pi = m.G0
	K = pi - 2048
	m.G0 = K
	base.MemoryCopy(m, K+bl, A, bl)
	aI = -1024
K:
	bn = 1024
	aJ = K + bn + aI
	j0 = aJ + bn
	p1 = *(*int64)(unsafe.Add(a, uint32(j0)))
	aK = A + 3072 + aI
	p2 = *(*int64)(unsafe.Add(a, uint32(aK+bn)))
	*(*int64)(unsafe.Add(a, uint32(j0))) = p1 ^ p2
	j1 = 1032
	j2 = aJ + j1
	p3 = *(*int64)(unsafe.Add(a, uint32(j2)))
	p4 = *(*int64)(unsafe.Add(a, uint32(aK+j1)))
	*(*int64)(unsafe.Add(a, uint32(j2))) = p3 ^ p4
	j3 = 1040
	j4 = aJ + j3
	p5 = *(*int64)(unsafe.Add(a, uint32(j4)))
	p6 = *(*int64)(unsafe.Add(a, uint32(aK+j3)))
	*(*int64)(unsafe.Add(a, uint32(j4))) = p5 ^ p6
	j5 = 1048
	j6 = aJ + j5
	p7 = *(*int64)(unsafe.Add(a, uint32(j6)))
	p8 = *(*int64)(unsafe.Add(a, uint32(aK+j5)))
	*(*int64)(unsafe.Add(a, uint32(j6))) = p7 ^ p8
	j7 = aI + 32
	if j7 != 0 {
		aI = j7
		goto K
	}
	j8 = 1024
	base.MemoryCopy(m, K, K+j8, j8)
	aL = -1024
L:
	aM = aL + K
	j9 = 1024
	ka = aM + j9
	p9 = *(*int64)(unsafe.Add(a, uint32(ka)))
	aN = aL + bm
	qa = *(*int64)(unsafe.Add(a, uint32(aN+j9)))
	*(*int64)(unsafe.Add(a, uint32(ka))) = p9 ^ qa
	kb = 1032
	kc = aM + kb
	qb = *(*int64)(unsafe.Add(a, uint32(kc)))
	qc = *(*int64)(unsafe.Add(a, uint32(aN+kb)))
	*(*int64)(unsafe.Add(a, uint32(kc))) = qb ^ qc
	kd = 1040
	ke = aM + kd
	qd = *(*int64)(unsafe.Add(a, uint32(ke)))
	qe = *(*int64)(unsafe.Add(a, uint32(aN+kd)))
	*(*int64)(unsafe.Add(a, uint32(ke))) = qd ^ qe
	kf = 1048
	kg = aM + kf
	qf = *(*int64)(unsafe.Add(a, uint32(kg)))
	qg = *(*int64)(unsafe.Add(a, uint32(aN+kf)))
	*(*int64)(unsafe.Add(a, uint32(kg))) = qf ^ qg
	kh = aL + 32
	if kh != 0 {
		aL = kh
		goto L
	}
	bo = 0
M:
	ki = 1024
	D = K + ki + bo
	kj = D + 56
	ds = *(*int64)(unsafe.Add(a, uint32(kj)))
	kk = D + 24
	nA = *(*int64)(unsafe.Add(a, uint32(kk)))
	d = 1
	o = 8589934590
	p = 4294967295
	dt = ds + nA + nA<<(uint(d)%64)&o*(ds&p)
	kl = D + 120
	qh = *(*int64)(unsafe.Add(a, uint32(kl)))
	U = 32
	du = base.I64_rotl(dt^qh, U)
	km = D + 88
	nB = *(*int64)(unsafe.Add(a, uint32(km)))
	dv = du + nB + nB<<(uint(d)%64)&o*(du&p)
	V = 40
	dw = base.I64_rotl(dv^ds, V)
	dx = dw + dt + dw&p*(dt<<(uint(d)%64)&o)
	W = 48
	dy = base.I64_rotl(dx^du, W)
	kn = D + 40
	dz = *(*int64)(unsafe.Add(a, uint32(kn)))
	ko = D + 8
	nC = *(*int64)(unsafe.Add(a, uint32(ko)))
	dA = dz + nC + nC<<(uint(d)%64)&o*(dz&p)
	kp = D + 104
	qi = *(*int64)(unsafe.Add(a, uint32(kp)))
	dB = base.I64_rotl(dA^qi, U)
	kq = D + 72
	nD = *(*int64)(unsafe.Add(a, uint32(kq)))
	dC = dB + nD + nD<<(uint(d)%64)&o*(dB&p)
	dD = base.I64_rotl(dC^dz, V)
	dE = dD + dA + dD&p*(dA<<(uint(d)%64)&o)
	dF = base.I64_rotl(dE^dB, W)
	dG = dF + dC + dF&p*(dC<<(uint(d)%64)&o)
	dH = base.I64_rotl(dG^dD, d)
	kr = D + 32
	dI = *(*int64)(unsafe.Add(a, uint32(kr)))
	nE = *(*int64)(unsafe.Add(a, uint32(D)))
	dJ = dI + nE + nE<<(uint(d)%64)&o*(dI&p)
	ks = D + 96
	qj = *(*int64)(unsafe.Add(a, uint32(ks)))
	dK = base.I64_rotl(dJ^qj, U)
	kt = D - -64
	nF = *(*int64)(unsafe.Add(a, uint32(kt)))
	dL = dK + nF + nF<<(uint(d)%64)&o*(dK&p)
	dM = base.I64_rotl(dL^dI, V)
	dN = dM + dJ + dM&p*(dJ<<(uint(d)%64)&o)
	dO = dH + dN + dH&p*(dN<<(uint(d)%64)&o)
	dP = base.I64_rotl(dy^dO, U)
	ku = D + 48
	dQ = *(*int64)(unsafe.Add(a, uint32(ku)))
	kv = D + 16
	nG = *(*int64)(unsafe.Add(a, uint32(kv)))
	dR = dQ + nG + nG<<(uint(d)%64)&o*(dQ&p)
	kw = D + 112
	qk = *(*int64)(unsafe.Add(a, uint32(kw)))
	dS = base.I64_rotl(dR^qk, U)
	kx = D + 80
	nH = *(*int64)(unsafe.Add(a, uint32(kx)))
	dT = dS + nH + nH<<(uint(d)%64)&o*(dS&p)
	dU = base.I64_rotl(dT^dQ, V)
	dV = dU + dR + dU&p*(dR<<(uint(d)%64)&o)
	dW = base.I64_rotl(dV^dS, W)
	dX = dW + dT + dW&p*(dT<<(uint(d)%64)&o)
	dY = dP + dX + dP&p*(dX<<(uint(d)%64)&o)
	dZ = base.I64_rotl(dY^dH, V)
	nI = dZ + dO + dZ&p*(dO<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(D))) = nI
	d0 = base.I64_rotl(nI^dP, W)
	*(*int64)(unsafe.Add(a, uint32(kl))) = d0
	nJ = d0 + dY + d0&p*(dY<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(kx))) = nJ
	*(*int64)(unsafe.Add(a, uint32(kn))) = base.I64_rotl(dZ^nJ, d)
	d1 = dy + dv + dy&p*(dv<<(uint(d)%64)&o)
	d2 = base.I64_rotl(dX^dU, d)
	d3 = d2 + dE + d2&p*(dE<<(uint(d)%64)&o)
	d4 = base.I64_rotl(dN^dK, W)
	d5 = base.I64_rotl(d3^d4, U)
	d6 = d1 + d5 + d1<<(uint(d)%64)&o*(d5&p)
	d7 = base.I64_rotl(d6^d2, V)
	nK = d7 + d3 + d7&p*(d3<<(uint(d)%64)&o)
	d8 = base.I64_rotl(nK^d5, W)
	*(*int64)(unsafe.Add(a, uint32(ks))) = d8
	*(*int64)(unsafe.Add(a, uint32(ko))) = nK
	nL = d8 + d6 + d8&p*(d6<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(km))) = nL
	*(*int64)(unsafe.Add(a, uint32(ku))) = base.I64_rotl(nL^d7, d)
	d9 = base.I64_rotl(d1^dw, d)
	ea = d9 + dV + d9&p*(dV<<(uint(d)%64)&o)
	eb = base.I64_rotl(ea^dF, U)
	ec = d4 + dL + d4&p*(dL<<(uint(d)%64)&o)
	ed = eb + ec + eb&p*(ec<<(uint(d)%64)&o)
	ee = base.I64_rotl(ed^d9, V)
	nM = ee + ea + ee&p*(ea<<(uint(d)%64)&o)
	ef = base.I64_rotl(nM^eb, W)
	*(*int64)(unsafe.Add(a, uint32(kp))) = ef
	*(*int64)(unsafe.Add(a, uint32(kv))) = nM
	nN = ef + ed + ef&p*(ed<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(kt))) = nN
	*(*int64)(unsafe.Add(a, uint32(kj))) = base.I64_rotl(nN^ee, d)
	eg = base.I64_rotl(ec^dM, d)
	eh = dx + eg + dx<<(uint(d)%64)&o*(eg&p)
	ei = base.I64_rotl(eh^dW, U)
	ej = ei + dG + ei&p*(dG<<(uint(d)%64)&o)
	ek = base.I64_rotl(ej^eg, V)
	nO = ek + eh + ek&p*(eh<<(uint(d)%64)&o)
	el = base.I64_rotl(nO^ei, W)
	*(*int64)(unsafe.Add(a, uint32(kw))) = el
	*(*int64)(unsafe.Add(a, uint32(kk))) = nO
	nP = ej + el + el&p*(ej<<(uint(d)%64)&o)
	*(*int64)(unsafe.Add(a, uint32(kq))) = nP
	*(*int64)(unsafe.Add(a, uint32(kr))) = base.I64_rotl(ek^nP, d)
	ky = bo + 128
	if ky != ki {
		bo = ky
		goto M
	}
	bp = 0
N:
	E = K + 1024 + bp
	kz = E + 392
	em = *(*int64)(unsafe.Add(a, uint32(kz)))
	kA = E + 136
	nQ = *(*int64)(unsafe.Add(a, uint32(kA)))
	e = 1
	q = 8589934590
	r = 4294967295
	en = em + nQ + nQ<<(uint(e)%64)&q*(em&r)
	kB = E + 904
	ql = *(*int64)(unsafe.Add(a, uint32(kB)))
	X = 32
	eo = base.I64_rotl(en^ql, X)
	kC = E + 648
	nR = *(*int64)(unsafe.Add(a, uint32(kC)))
	ep = eo + nR + nR<<(uint(e)%64)&q*(eo&r)
	Y = 40
	eq = base.I64_rotl(ep^em, Y)
	er = eq + en + eq&r*(en<<(uint(e)%64)&q)
	Z = 48
	es = base.I64_rotl(er^eo, Z)
	kD = E + 264
	et = *(*int64)(unsafe.Add(a, uint32(kD)))
	kE = E + 8
	nS = *(*int64)(unsafe.Add(a, uint32(kE)))
	eu = et + nS + nS<<(uint(e)%64)&q*(et&r)
	kF = E + 776
	qm = *(*int64)(unsafe.Add(a, uint32(kF)))
	ev = base.I64_rotl(eu^qm, X)
	kG = E + 520
	nT = *(*int64)(unsafe.Add(a, uint32(kG)))
	ew = ev + nT + nT<<(uint(e)%64)&q*(ev&r)
	ex = base.I64_rotl(ew^et, Y)
	ey = ex + eu + ex&r*(eu<<(uint(e)%64)&q)
	ez = base.I64_rotl(ey^ev, Z)
	eA = ez + ew + ez&r*(ew<<(uint(e)%64)&q)
	eB = base.I64_rotl(eA^ex, e)
	kH = E + 256
	eC = *(*int64)(unsafe.Add(a, uint32(kH)))
	nU = *(*int64)(unsafe.Add(a, uint32(E)))
	eD = eC + nU + nU<<(uint(e)%64)&q*(eC&r)
	kI = E + 768
	qn = *(*int64)(unsafe.Add(a, uint32(kI)))
	eE = base.I64_rotl(eD^qn, X)
	kJ = E + 512
	nV = *(*int64)(unsafe.Add(a, uint32(kJ)))
	eF = eE + nV + nV<<(uint(e)%64)&q*(eE&r)
	eG = base.I64_rotl(eF^eC, Y)
	eH = eG + eD + eG&r*(eD<<(uint(e)%64)&q)
	eI = eB + eH + eB&r*(eH<<(uint(e)%64)&q)
	eJ = base.I64_rotl(es^eI, X)
	kK = E + 384
	eK = *(*int64)(unsafe.Add(a, uint32(kK)))
	kL = 128
	kM = E + kL
	nW = *(*int64)(unsafe.Add(a, uint32(kM)))
	eL = eK + nW + nW<<(uint(e)%64)&q*(eK&r)
	kN = E + 896
	qo = *(*int64)(unsafe.Add(a, uint32(kN)))
	eM = base.I64_rotl(eL^qo, X)
	kO = E + 640
	nX = *(*int64)(unsafe.Add(a, uint32(kO)))
	eN = eM + nX + nX<<(uint(e)%64)&q*(eM&r)
	eO = base.I64_rotl(eN^eK, Y)
	eP = eO + eL + eO&r*(eL<<(uint(e)%64)&q)
	eQ = base.I64_rotl(eP^eM, Z)
	eR = eQ + eN + eQ&r*(eN<<(uint(e)%64)&q)
	eS = eJ + eR + eJ&r*(eR<<(uint(e)%64)&q)
	eT = base.I64_rotl(eS^eB, Y)
	nY = eT + eI + eT&r*(eI<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(E))) = nY
	eU = base.I64_rotl(nY^eJ, Z)
	*(*int64)(unsafe.Add(a, uint32(kB))) = eU
	nZ = eU + eS + eU&r*(eS<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(kO))) = nZ
	*(*int64)(unsafe.Add(a, uint32(kD))) = base.I64_rotl(eT^nZ, e)
	eV = es + ep + es&r*(ep<<(uint(e)%64)&q)
	eW = base.I64_rotl(eR^eO, e)
	eX = eW + ey + eW&r*(ey<<(uint(e)%64)&q)
	eY = base.I64_rotl(eH^eE, Z)
	eZ = base.I64_rotl(eX^eY, X)
	e0 = eV + eZ + eV<<(uint(e)%64)&q*(eZ&r)
	e1 = base.I64_rotl(e0^eW, Y)
	n0 = e1 + eX + e1&r*(eX<<(uint(e)%64)&q)
	e2 = base.I64_rotl(n0^eZ, Z)
	*(*int64)(unsafe.Add(a, uint32(kI))) = e2
	*(*int64)(unsafe.Add(a, uint32(kE))) = n0
	n1 = e2 + e0 + e2&r*(e0<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(kC))) = n1
	*(*int64)(unsafe.Add(a, uint32(kK))) = base.I64_rotl(n1^e1, e)
	e3 = base.I64_rotl(eV^eq, e)
	e4 = e3 + eP + e3&r*(eP<<(uint(e)%64)&q)
	e5 = base.I64_rotl(e4^ez, X)
	e6 = eY + eF + eY&r*(eF<<(uint(e)%64)&q)
	e7 = e5 + e6 + e5&r*(e6<<(uint(e)%64)&q)
	e8 = base.I64_rotl(e7^e3, Y)
	n2 = e8 + e4 + e8&r*(e4<<(uint(e)%64)&q)
	e9 = base.I64_rotl(n2^e5, Z)
	*(*int64)(unsafe.Add(a, uint32(kF))) = e9
	*(*int64)(unsafe.Add(a, uint32(kM))) = n2
	n3 = e9 + e7 + e9&r*(e7<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(kJ))) = n3
	*(*int64)(unsafe.Add(a, uint32(kz))) = base.I64_rotl(n3^e8, e)
	fa = base.I64_rotl(e6^eG, e)
	fb = er + fa + er<<(uint(e)%64)&q*(fa&r)
	fc = base.I64_rotl(fb^eQ, X)
	fd = fc + eA + fc&r*(eA<<(uint(e)%64)&q)
	fe = base.I64_rotl(fd^fa, Y)
	n4 = fe + fb + fe&r*(fb<<(uint(e)%64)&q)
	ff = base.I64_rotl(n4^fc, Z)
	*(*int64)(unsafe.Add(a, uint32(kN))) = ff
	*(*int64)(unsafe.Add(a, uint32(kA))) = n4
	n5 = fd + ff + ff&r*(fd<<(uint(e)%64)&q)
	*(*int64)(unsafe.Add(a, uint32(kG))) = n5
	*(*int64)(unsafe.Add(a, uint32(kH))) = base.I64_rotl(fe^n5, e)
	kP = bp + 16
	if kP != kL {
		bp = kP
		goto N
	}
	base.MemoryCopy(m, bm, K, int32(1024))
	aO = -1024
O:
	aP = aO + bm
	bq = 1024
	kQ = aP + bq
	qp = *(*int64)(unsafe.Add(a, uint32(kQ)))
	aQ = K + bq + aO
	qq = *(*int64)(unsafe.Add(a, uint32(aQ+bq)))
	*(*int64)(unsafe.Add(a, uint32(kQ))) = qp ^ qq
	kR = 1032
	kS = aP + kR
	qr = *(*int64)(unsafe.Add(a, uint32(kS)))
	qs = *(*int64)(unsafe.Add(a, uint32(aQ+kR)))
	*(*int64)(unsafe.Add(a, uint32(kS))) = qr ^ qs
	kT = 1040
	kU = aP + kT
	qt = *(*int64)(unsafe.Add(a, uint32(kU)))
	qu = *(*int64)(unsafe.Add(a, uint32(aQ+kT)))
	*(*int64)(unsafe.Add(a, uint32(kU))) = qt ^ qu
	kV = 1048
	kW = aP + kV
	qv = *(*int64)(unsafe.Add(a, uint32(kW)))
	qw = *(*int64)(unsafe.Add(a, uint32(aQ+kV)))
	*(*int64)(unsafe.Add(a, uint32(kW))) = qv ^ qw
	kX = aO + 32
	if kX != 0 {
		aO = kX
		goto O
	}
	m.G0 = K + 2048
	n6 = m3
	goto j
k:
	aR = 0
	goto l
m:
	k3 = -1
	goto n
p:
	aU = at - k5
	goto q
r:
	pm = *(*int32)(unsafe.Add(a, uint32(l0)))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+4)))
	k6 = pn + aU<<10
	goto s
t:
	bc = fg
	goto u
v:
	if am == 0 {
		goto P
	}
	k7 = as * am
	if bc == fg {
		goto Q
	}
	an = k7 - base.B2i32(N == 0)
	av = 0
	goto a
P:
	an = N - 1
	av = 0
	goto a
Q:
	an = k7 + N - 1
	av = 0
	goto a
w:
	k9 = N + (as ^ -1)
	goto z
x:
	k8 = 0
	goto y
A:
	pr = m.G0
	L = pr - 2048
	m.G0 = L
	ld = 1024
	base.MemoryCopy(m, L+ld, lb, ld)
	aY = -1024
R:
	bw = 1024
	aZ = L + bw + aY
	le = aZ + bw
	qz = *(*int64)(unsafe.Add(a, uint32(le)))
	a0 = lc + aY
	qA = *(*int64)(unsafe.Add(a, uint32(a0+bw)))
	*(*int64)(unsafe.Add(a, uint32(le))) = qz ^ qA
	lf = 1032
	lg = aZ + lf
	qB = *(*int64)(unsafe.Add(a, uint32(lg)))
	qC = *(*int64)(unsafe.Add(a, uint32(a0+lf)))
	*(*int64)(unsafe.Add(a, uint32(lg))) = qB ^ qC
	lh = 1040
	li = aZ + lh
	qD = *(*int64)(unsafe.Add(a, uint32(li)))
	qE = *(*int64)(unsafe.Add(a, uint32(a0+lh)))
	*(*int64)(unsafe.Add(a, uint32(li))) = qD ^ qE
	lj = 1048
	lk = aZ + lj
	qF = *(*int64)(unsafe.Add(a, uint32(lk)))
	qG = *(*int64)(unsafe.Add(a, uint32(a0+lj)))
	*(*int64)(unsafe.Add(a, uint32(lk))) = qF ^ qG
	ll = aY + 32
	if ll != 0 {
		aY = ll
		goto R
	}
	lm = 1024
	base.MemoryCopy(m, L, L+lm, lm)
	a1 = -1024
S:
	a2 = a1 + L
	ln = 1024
	lo = a2 + ln
	qH = *(*int64)(unsafe.Add(a, uint32(lo)))
	a3 = a1 + aX
	qI = *(*int64)(unsafe.Add(a, uint32(a3+ln)))
	*(*int64)(unsafe.Add(a, uint32(lo))) = qH ^ qI
	lp = 1032
	lq = a2 + lp
	qJ = *(*int64)(unsafe.Add(a, uint32(lq)))
	qK = *(*int64)(unsafe.Add(a, uint32(a3+lp)))
	*(*int64)(unsafe.Add(a, uint32(lq))) = qJ ^ qK
	lr = 1040
	ls = a2 + lr
	qL = *(*int64)(unsafe.Add(a, uint32(ls)))
	qM = *(*int64)(unsafe.Add(a, uint32(a3+lr)))
	*(*int64)(unsafe.Add(a, uint32(ls))) = qL ^ qM
	lt = 1048
	lu = a2 + lt
	qN = *(*int64)(unsafe.Add(a, uint32(lu)))
	qO = *(*int64)(unsafe.Add(a, uint32(a3+lt)))
	*(*int64)(unsafe.Add(a, uint32(lu))) = qN ^ qO
	lv = a1 + 32
	if lv != 0 {
		a1 = lv
		goto S
	}
	bx = 0
T:
	lw = 1024
	F = L + lw + bx
	lx = F + 56
	fh = *(*int64)(unsafe.Add(a, uint32(lx)))
	ly = F + 24
	oa = *(*int64)(unsafe.Add(a, uint32(ly)))
	f = 1
	s = 8589934590
	t = 4294967295
	fi = fh + oa + oa<<(uint(f)%64)&s*(fh&t)
	lz = F + 120
	qP = *(*int64)(unsafe.Add(a, uint32(lz)))
	aa = 32
	fj = base.I64_rotl(fi^qP, aa)
	lA = F + 88
	ob = *(*int64)(unsafe.Add(a, uint32(lA)))
	fk = fj + ob + ob<<(uint(f)%64)&s*(fj&t)
	ab = 40
	fl = base.I64_rotl(fk^fh, ab)
	fm = fl + fi + fl&t*(fi<<(uint(f)%64)&s)
	ac = 48
	fn = base.I64_rotl(fm^fj, ac)
	lB = F + 40
	fo = *(*int64)(unsafe.Add(a, uint32(lB)))
	lC = F + 8
	oc = *(*int64)(unsafe.Add(a, uint32(lC)))
	fp = fo + oc + oc<<(uint(f)%64)&s*(fo&t)
	lD = F + 104
	qQ = *(*int64)(unsafe.Add(a, uint32(lD)))
	fq = base.I64_rotl(fp^qQ, aa)
	lE = F + 72
	od = *(*int64)(unsafe.Add(a, uint32(lE)))
	fr = fq + od + od<<(uint(f)%64)&s*(fq&t)
	fs = base.I64_rotl(fr^fo, ab)
	ft = fs + fp + fs&t*(fp<<(uint(f)%64)&s)
	fu = base.I64_rotl(ft^fq, ac)
	fv = fu + fr + fu&t*(fr<<(uint(f)%64)&s)
	fw = base.I64_rotl(fv^fs, f)
	lF = F + 32
	fx = *(*int64)(unsafe.Add(a, uint32(lF)))
	oe = *(*int64)(unsafe.Add(a, uint32(F)))
	fy = fx + oe + oe<<(uint(f)%64)&s*(fx&t)
	lG = F + 96
	qR = *(*int64)(unsafe.Add(a, uint32(lG)))
	fz = base.I64_rotl(fy^qR, aa)
	lH = F - -64
	of = *(*int64)(unsafe.Add(a, uint32(lH)))
	fA = fz + of + of<<(uint(f)%64)&s*(fz&t)
	fB = base.I64_rotl(fA^fx, ab)
	fC = fB + fy + fB&t*(fy<<(uint(f)%64)&s)
	fD = fw + fC + fw&t*(fC<<(uint(f)%64)&s)
	fE = base.I64_rotl(fn^fD, aa)
	lI = F + 48
	fF = *(*int64)(unsafe.Add(a, uint32(lI)))
	lJ = F + 16
	og = *(*int64)(unsafe.Add(a, uint32(lJ)))
	fG = fF + og + og<<(uint(f)%64)&s*(fF&t)
	lK = F + 112
	qS = *(*int64)(unsafe.Add(a, uint32(lK)))
	fH = base.I64_rotl(fG^qS, aa)
	lL = F + 80
	oh = *(*int64)(unsafe.Add(a, uint32(lL)))
	fI = fH + oh + oh<<(uint(f)%64)&s*(fH&t)
	fJ = base.I64_rotl(fI^fF, ab)
	fK = fJ + fG + fJ&t*(fG<<(uint(f)%64)&s)
	fL = base.I64_rotl(fK^fH, ac)
	fM = fL + fI + fL&t*(fI<<(uint(f)%64)&s)
	fN = fE + fM + fE&t*(fM<<(uint(f)%64)&s)
	fO = base.I64_rotl(fN^fw, ab)
	oi = fO + fD + fO&t*(fD<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(F))) = oi
	fP = base.I64_rotl(oi^fE, ac)
	*(*int64)(unsafe.Add(a, uint32(lz))) = fP
	oj = fP + fN + fP&t*(fN<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(lL))) = oj
	*(*int64)(unsafe.Add(a, uint32(lB))) = base.I64_rotl(fO^oj, f)
	fQ = fn + fk + fn&t*(fk<<(uint(f)%64)&s)
	fR = base.I64_rotl(fM^fJ, f)
	fS = fR + ft + fR&t*(ft<<(uint(f)%64)&s)
	fT = base.I64_rotl(fC^fz, ac)
	fU = base.I64_rotl(fS^fT, aa)
	fV = fQ + fU + fQ<<(uint(f)%64)&s*(fU&t)
	fW = base.I64_rotl(fV^fR, ab)
	ok = fW + fS + fW&t*(fS<<(uint(f)%64)&s)
	fX = base.I64_rotl(ok^fU, ac)
	*(*int64)(unsafe.Add(a, uint32(lG))) = fX
	*(*int64)(unsafe.Add(a, uint32(lC))) = ok
	ol = fX + fV + fX&t*(fV<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(lA))) = ol
	*(*int64)(unsafe.Add(a, uint32(lI))) = base.I64_rotl(ol^fW, f)
	fY = base.I64_rotl(fQ^fl, f)
	fZ = fY + fK + fY&t*(fK<<(uint(f)%64)&s)
	f0 = base.I64_rotl(fZ^fu, aa)
	f1 = fT + fA + fT&t*(fA<<(uint(f)%64)&s)
	f2 = f0 + f1 + f0&t*(f1<<(uint(f)%64)&s)
	f3 = base.I64_rotl(f2^fY, ab)
	om = f3 + fZ + f3&t*(fZ<<(uint(f)%64)&s)
	f4 = base.I64_rotl(om^f0, ac)
	*(*int64)(unsafe.Add(a, uint32(lD))) = f4
	*(*int64)(unsafe.Add(a, uint32(lJ))) = om
	on = f4 + f2 + f4&t*(f2<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(lH))) = on
	*(*int64)(unsafe.Add(a, uint32(lx))) = base.I64_rotl(on^f3, f)
	f5 = base.I64_rotl(f1^fB, f)
	f6 = fm + f5 + fm<<(uint(f)%64)&s*(f5&t)
	f7 = base.I64_rotl(f6^fL, aa)
	f8 = f7 + fv + f7&t*(fv<<(uint(f)%64)&s)
	f9 = base.I64_rotl(f8^f5, ab)
	oo = f9 + f6 + f9&t*(f6<<(uint(f)%64)&s)
	ga = base.I64_rotl(oo^f7, ac)
	*(*int64)(unsafe.Add(a, uint32(lK))) = ga
	*(*int64)(unsafe.Add(a, uint32(ly))) = oo
	op = f8 + ga + ga&t*(f8<<(uint(f)%64)&s)
	*(*int64)(unsafe.Add(a, uint32(lE))) = op
	*(*int64)(unsafe.Add(a, uint32(lF))) = base.I64_rotl(f9^op, f)
	lM = bx + 128
	if lM != lw {
		bx = lM
		goto T
	}
	by = 0
U:
	G = L + 1024 + by
	lN = G + 392
	gb = *(*int64)(unsafe.Add(a, uint32(lN)))
	lO = G + 136
	oq = *(*int64)(unsafe.Add(a, uint32(lO)))
	g = 1
	u = 8589934590
	v = 4294967295
	gc = gb + oq + oq<<(uint(g)%64)&u*(gb&v)
	lP = G + 904
	qT = *(*int64)(unsafe.Add(a, uint32(lP)))
	ad = 32
	gd = base.I64_rotl(gc^qT, ad)
	lQ = G + 648
	or = *(*int64)(unsafe.Add(a, uint32(lQ)))
	ge = gd + or + or<<(uint(g)%64)&u*(gd&v)
	ae = 40
	gf = base.I64_rotl(ge^gb, ae)
	gg = gf + gc + gf&v*(gc<<(uint(g)%64)&u)
	af = 48
	gh = base.I64_rotl(gg^gd, af)
	lR = G + 264
	gi = *(*int64)(unsafe.Add(a, uint32(lR)))
	lS = G + 8
	os = *(*int64)(unsafe.Add(a, uint32(lS)))
	gj = gi + os + os<<(uint(g)%64)&u*(gi&v)
	lT = G + 776
	qU = *(*int64)(unsafe.Add(a, uint32(lT)))
	gk = base.I64_rotl(gj^qU, ad)
	lU = G + 520
	ot = *(*int64)(unsafe.Add(a, uint32(lU)))
	gl = gk + ot + ot<<(uint(g)%64)&u*(gk&v)
	gm = base.I64_rotl(gl^gi, ae)
	gn = gm + gj + gm&v*(gj<<(uint(g)%64)&u)
	gp = base.I64_rotl(gn^gk, af)
	gq = gp + gl + gp&v*(gl<<(uint(g)%64)&u)
	gr = base.I64_rotl(gq^gm, g)
	lV = G + 256
	gs = *(*int64)(unsafe.Add(a, uint32(lV)))
	ou = *(*int64)(unsafe.Add(a, uint32(G)))
	gt = gs + ou + ou<<(uint(g)%64)&u*(gs&v)
	lW = G + 768
	qV = *(*int64)(unsafe.Add(a, uint32(lW)))
	gu = base.I64_rotl(gt^qV, ad)
	lX = G + 512
	ov = *(*int64)(unsafe.Add(a, uint32(lX)))
	gv = gu + ov + ov<<(uint(g)%64)&u*(gu&v)
	gw = base.I64_rotl(gv^gs, ae)
	gx = gw + gt + gw&v*(gt<<(uint(g)%64)&u)
	gy = gr + gx + gr&v*(gx<<(uint(g)%64)&u)
	gz = base.I64_rotl(gh^gy, ad)
	lY = G + 384
	gA = *(*int64)(unsafe.Add(a, uint32(lY)))
	lZ = 128
	l2 = G + lZ
	ow = *(*int64)(unsafe.Add(a, uint32(l2)))
	gB = gA + ow + ow<<(uint(g)%64)&u*(gA&v)
	l3 = G + 896
	qW = *(*int64)(unsafe.Add(a, uint32(l3)))
	gC = base.I64_rotl(gB^qW, ad)
	l4 = G + 640
	ox = *(*int64)(unsafe.Add(a, uint32(l4)))
	gD = gC + ox + ox<<(uint(g)%64)&u*(gC&v)
	gE = base.I64_rotl(gD^gA, ae)
	gF = gE + gB + gE&v*(gB<<(uint(g)%64)&u)
	gG = base.I64_rotl(gF^gC, af)
	gH = gG + gD + gG&v*(gD<<(uint(g)%64)&u)
	gI = gz + gH + gz&v*(gH<<(uint(g)%64)&u)
	gJ = base.I64_rotl(gI^gr, ae)
	oy = gJ + gy + gJ&v*(gy<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(G))) = oy
	gK = base.I64_rotl(oy^gz, af)
	*(*int64)(unsafe.Add(a, uint32(lP))) = gK
	oz = gK + gI + gK&v*(gI<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(l4))) = oz
	*(*int64)(unsafe.Add(a, uint32(lR))) = base.I64_rotl(gJ^oz, g)
	gL = gh + ge + gh&v*(ge<<(uint(g)%64)&u)
	gM = base.I64_rotl(gH^gE, g)
	gN = gM + gn + gM&v*(gn<<(uint(g)%64)&u)
	gO = base.I64_rotl(gx^gu, af)
	gP = base.I64_rotl(gN^gO, ad)
	gQ = gL + gP + gL<<(uint(g)%64)&u*(gP&v)
	gR = base.I64_rotl(gQ^gM, ae)
	oA = gR + gN + gR&v*(gN<<(uint(g)%64)&u)
	gS = base.I64_rotl(oA^gP, af)
	*(*int64)(unsafe.Add(a, uint32(lW))) = gS
	*(*int64)(unsafe.Add(a, uint32(lS))) = oA
	oB = gS + gQ + gS&v*(gQ<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(lQ))) = oB
	*(*int64)(unsafe.Add(a, uint32(lY))) = base.I64_rotl(oB^gR, g)
	gT = base.I64_rotl(gL^gf, g)
	gU = gT + gF + gT&v*(gF<<(uint(g)%64)&u)
	gV = base.I64_rotl(gU^gp, ad)
	gW = gO + gv + gO&v*(gv<<(uint(g)%64)&u)
	gX = gV + gW + gV&v*(gW<<(uint(g)%64)&u)
	gY = base.I64_rotl(gX^gT, ae)
	oC = gY + gU + gY&v*(gU<<(uint(g)%64)&u)
	gZ = base.I64_rotl(oC^gV, af)
	*(*int64)(unsafe.Add(a, uint32(lT))) = gZ
	*(*int64)(unsafe.Add(a, uint32(l2))) = oC
	oD = gZ + gX + gZ&v*(gX<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(lX))) = oD
	*(*int64)(unsafe.Add(a, uint32(lN))) = base.I64_rotl(oD^gY, g)
	g0 = base.I64_rotl(gW^gw, g)
	g1 = gg + g0 + gg<<(uint(g)%64)&u*(g0&v)
	g2 = base.I64_rotl(g1^gG, ad)
	g3 = g2 + gq + g2&v*(gq<<(uint(g)%64)&u)
	g4 = base.I64_rotl(g3^g0, ae)
	oE = g4 + g1 + g4&v*(g1<<(uint(g)%64)&u)
	g5 = base.I64_rotl(oE^g2, af)
	*(*int64)(unsafe.Add(a, uint32(l3))) = g5
	*(*int64)(unsafe.Add(a, uint32(lO))) = oE
	oF = g3 + g5 + g5&v*(g3<<(uint(g)%64)&u)
	*(*int64)(unsafe.Add(a, uint32(lU))) = oF
	*(*int64)(unsafe.Add(a, uint32(lV))) = base.I64_rotl(g4^oF, g)
	l5 = by + 16
	if l5 != lZ {
		by = l5
		goto U
	}
	base.MemoryCopy(m, aX, L, int32(1024))
	a4 = -1024
V:
	a5 = a4 + aX
	bz = 1024
	l6 = a5 + bz
	qX = *(*int64)(unsafe.Add(a, uint32(l6)))
	a6 = L + bz + a4
	qY = *(*int64)(unsafe.Add(a, uint32(a6+bz)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = qX ^ qY
	l7 = 1032
	l8 = a5 + l7
	qZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	q0 = *(*int64)(unsafe.Add(a, uint32(a6+l7)))
	*(*int64)(unsafe.Add(a, uint32(l8))) = qZ ^ q0
	l9 = 1040
	ma = a5 + l9
	q1 = *(*int64)(unsafe.Add(a, uint32(ma)))
	q2 = *(*int64)(unsafe.Add(a, uint32(a6+l9)))
	*(*int64)(unsafe.Add(a, uint32(ma))) = q1 ^ q2
	mb = 1048
	mc = a5 + mb
	q3 = *(*int64)(unsafe.Add(a, uint32(mc)))
	q4 = *(*int64)(unsafe.Add(a, uint32(a6+mb)))
	*(*int64)(unsafe.Add(a, uint32(mc))) = q3 ^ q4
	md = a4 + 32
	if md != 0 {
		a4 = md
		goto V
	}
	m.G0 = L + 2048
	goto e
	goto e
}
func Fn27432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var cV, cW, f, ao, n, o, cX, cY, p, q, cZ, ae, e, r, s, c0 int64
	var L, c1, ap, t, u, c2, c3, P, v, c4, c5, af, w, x, c6, y int64
	var c7, c8, z, A, c9, da, B, db, dc, C, dd, de, D, E, df, dg int64
	var F, G, aL, c, aM, a, aN, aO, d, dh, di, H, I, dj, dk, J int64
	var K, aP, aQ, aR, aS, aT, Q, g, aU, aV, aW, aX, R, h, S, i int64
	var aY, aZ, a0, a1, T, j, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var U, bc, bd, k, be, V, l, bf, bg, bh, bi, bj, bk, W, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, X, bw, bx, by, bz, bA, bB int64
	var bC, bD, Y, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, Z, aa, bO int64
	var bP, bQ, bR, bS, bT, ab, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var ac, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, aw, ad, aq, dl, ag, cs, dm int64
	var dn, ct, ax, do, ar, ay, dp, cu, cv, dq, ah, cw, dr, ds, cx, cy int64
	var dt, ai, du, cz, dv, cA, dw, as, dx, dy, aj, dz, dA, dB, at, dC int64
	var dD, au, dE, dF, ak, dG, dH, dI, av, dJ, dK, cB, az, dL, dM, dN int64
	var dO int64
	var aA, cC, aB, cD, cE, al, O, aC, cF, am, cG, aD, cH, cI, an, aE int32
	var cJ, N, aF, cK, aG, aH, aI, cL, cM, cN, cO, cP, cQ, cR, aJ, aK int32
	var cS, cT, dP, dQ, cU int32
	cV = int64(*(*uint16)(unsafe.Add(b, uint32(l2))))
	aA = 2
	cC = l2 + aA
	cW = int64(*(*uint8)(unsafe.Add(b, uint32(cC))))
	f = 16
	ao = 2031616
	n = cV | cW<<(uint(f)%64)&ao
	aB = 23
	cD = l1 + aB
	cE = *(*int32)(unsafe.Add(b, uint32(cD)))
	al = 5
	O = 2097151
	o = base.I64_extend_i32_u(int32(uint32(cE)>>(uint(al)%32)) & O)
	aC = 21
	cX = int64(*(*uint16)(unsafe.Add(b, uint32(l1+aC))))
	cY = int64(*(*uint8)(unsafe.Add(b, uint32(cD))))
	p = cX | cY<<(uint(f)%64)&ao
	cF = *(*int32)(unsafe.Add(b, uint32(cC)))
	q = base.I64_extend_i32_u(int32(uint32(cF)>>(uint(al)%32)) & O)
	am = 7
	cG = l2 + am
	cZ = int64(*(*uint32)(unsafe.Add(b, uint32(cG))))
	ae = 7
	e = 2097151
	r = int64(uint64(cZ)>>(uint(ae)%64)) & e
	aD = 15
	cH = l1 + aD
	cI = *(*int32)(unsafe.Add(b, uint32(cH)))
	an = 6
	s = base.I64_extend_i32_u(int32(uint32(cI)>>(uint(an)%32)) & O)
	aE = 10
	cJ = *(*int32)(unsafe.Add(b, uint32(l1+aE)))
	N = 24
	aF = 14
	c0 = int64(*(*uint8)(unsafe.Add(b, uint32(l1+aF))))
	L = 8
	c1 = int64(*(*uint8)(unsafe.Add(b, uint32(cH))))
	ap = 1
	t = int64(uint64(base.I64_extend_i32_u(int32(uint32(cJ)>>(uint(N)%32)))|c0<<(uint(L)%64)|c1<<(uint(f)%64))>>(uint(ap)%64)) & e
	cK = *(*int32)(unsafe.Add(b, uint32(l2+aE)))
	aG = 4
	u = base.I64_extend_i32_u(int32(uint32(cK)>>(uint(aG)%32)) & O)
	c2 = int64(*(*uint8)(unsafe.Add(b, uint32(l2+an))))
	c3 = int64(*(*uint8)(unsafe.Add(b, uint32(cG))))
	P = 2
	v = int64(uint64(base.I64_extend_i32_u(int32(uint32(cF)>>(uint(N)%32)))|c2<<(uint(L)%64)|c3<<(uint(f)%64))>>(uint(P)%64)) & e
	aH = 19
	c4 = int64(*(*uint8)(unsafe.Add(b, uint32(l1+aH))))
	aI = 20
	c5 = int64(*(*uint8)(unsafe.Add(b, uint32(l1+aI))))
	af = 3
	w = int64(uint64(base.I64_extend_i32_u(int32(uint32(cI)>>(uint(N)%32)))|c4<<(uint(L)%64)|c5<<(uint(f)%64)) >> (uint(af) % 64))
	cL = l2 + aD
	cM = *(*int32)(unsafe.Add(b, uint32(cL)))
	x = base.I64_extend_i32_u(int32(uint32(cM)>>(uint(an)%32)) & O)
	cN = l1 + am
	c6 = int64(*(*uint32)(unsafe.Add(b, uint32(cN))))
	y = int64(uint64(c6)>>(uint(ae)%64)) & e
	c7 = int64(*(*uint8)(unsafe.Add(b, uint32(l2+aF))))
	c8 = int64(*(*uint8)(unsafe.Add(b, uint32(cL))))
	z = int64(uint64(base.I64_extend_i32_u(int32(uint32(cK)>>(uint(N)%32)))|c7<<(uint(L)%64)|c8<<(uint(f)%64))>>(uint(ap)%64)) & e
	A = base.I64_extend_i32_u(int32(uint32(cJ)>>(uint(aG)%32)) & O)
	c9 = int64(*(*uint8)(unsafe.Add(b, uint32(l2+aH))))
	da = int64(*(*uint8)(unsafe.Add(b, uint32(l2+aI))))
	B = int64(uint64(base.I64_extend_i32_u(int32(uint32(cM)>>(uint(N)%32)))|c9<<(uint(L)%64)|da<<(uint(f)%64)) >> (uint(af) % 64))
	cO = l1 + aA
	cP = *(*int32)(unsafe.Add(b, uint32(cO)))
	db = int64(*(*uint8)(unsafe.Add(b, uint32(l1+an))))
	dc = int64(*(*uint8)(unsafe.Add(b, uint32(cN))))
	C = int64(uint64(base.I64_extend_i32_u(int32(uint32(cP)>>(uint(N)%32)))|db<<(uint(L)%64)|dc<<(uint(f)%64))>>(uint(P)%64)) & e
	dd = int64(*(*uint16)(unsafe.Add(b, uint32(l2+aC))))
	cQ = l2 + aB
	de = int64(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	D = dd | de<<(uint(f)%64)&ao
	E = base.I64_extend_i32_u(int32(uint32(cP)>>(uint(al)%32)) & O)
	df = int64(*(*uint16)(unsafe.Add(b, uint32(l1))))
	dg = int64(*(*uint8)(unsafe.Add(b, uint32(cO))))
	F = df | dg<<(uint(f)%64)&ao
	cR = *(*int32)(unsafe.Add(b, uint32(cQ)))
	G = base.I64_extend_i32_u(int32(uint32(cR)>>(uint(al)%32)) & O)
	aL = p*n + w*q + r*t + u*A + s*v + x*C + z*y + B*E + D*F
	c = -1048576
	aM = aL - c
	a = 21
	aN = n*o + p*q + r*s + t*u + v*w + x*y + z*A + B*C + D*E + F*G + int64(uint64(aM)>>(uint(a)%64))
	aO = aN - c
	d = -2097152
	aJ = 27
	dh = int64(*(*uint8)(unsafe.Add(b, uint32(l2+aJ))))
	aK = 28
	cS = l2 + aK
	di = int64(*(*uint8)(unsafe.Add(b, uint32(cS))))
	H = int64(uint64(base.I64_extend_i32_u(int32(uint32(cR)>>(uint(N)%32)))|dh<<(uint(L)%64)|di<<(uint(f)%64))>>(uint(P)%64)) & e
	cT = l1 + aK
	dP = *(*int32)(unsafe.Add(b, uint32(cT)))
	I = base.I64_extend_i32_u(int32(uint32(dP) >> (uint(am) % 32)))
	dj = int64(*(*uint8)(unsafe.Add(b, uint32(l1+aJ))))
	dk = int64(*(*uint8)(unsafe.Add(b, uint32(cT))))
	J = int64(uint64(base.I64_extend_i32_u(int32(uint32(cE)>>(uint(N)%32)))|dj<<(uint(L)%64)|dk<<(uint(f)%64))>>(uint(P)%64)) & e
	dQ = *(*int32)(unsafe.Add(b, uint32(cS)))
	K = base.I64_extend_i32_u(int32(uint32(dQ) >> (uint(am) % 32)))
	aP = o*K + G*I + H*J
	aQ = aP - c
	aR = H*I + J*K + int64(uint64(aQ)>>(uint(a)%64))
	aS = aR - c
	aT = 562949951324160
	Q = aR - aS&aT
	g = 666643
	aU = o*G + B*I + D*J + w*K + p*H
	aV = aU - c
	aW = D*I + G*J + p*K + o*H + int64(uint64(aV)>>(uint(a)%64))
	aX = aW - c
	R = aP - aQ&aT + int64(uint64(aX)>>(uint(a)%64))
	h = 470296
	S = aW - aX&d
	i = 654183
	aY = z*I + x*J + o*B + w*G + p*D + t*K + s*H
	aZ = aY - c
	a0 = B*J + x*I + p*G + o*D + s*K + w*H + int64(uint64(aZ)>>(uint(a)%64))
	a1 = a0 - c
	T = aU - aV&d + int64(uint64(a1)>>(uint(a)%64))
	j = -997805
	a2 = n*s + q*t + r*y + u*C + v*A + x*F + z*E
	a3 = a2 - c
	a4 = n*w + s*q + r*A + u*y + t*v + x*E + z*C + B*F + int64(uint64(a3)>>(uint(a)%64))
	a5 = a4 - c
	a6 = aL + int64(uint64(a5)>>(uint(a)%64)) - aM&d + R*g + S*h + T*i
	a7 = a6 - c
	a8 = aN - aO&d + Q*g + R*h + S*i + T*j + a7>>(uint(a)%64)
	a9 = a8 - c
	ba = I * K
	bb = ba - c
	U = ba - bb&2251799811588096 + int64(uint64(aS)>>(uint(a)%64))
	bc = n*J + o*q + r*w + s*u + p*v + x*A + z*t + y*B + G*E + C*D + H*F
	bd = bc - c
	k = 136657
	be = U*g + int64(uint64(aO)>>(uint(a)%64)) + Q*h + bc + R*i + S*j - bd&d + T*k
	V = int64(uint64(bb) >> (uint(a) % 64))
	l = -683901
	bf = u*J + r*I + p*x + o*z + w*B + t*G + s*D + y*K + A*H
	bg = bf - c
	bh = o*x + u*I + z*J + p*B + s*G + w*D + A*K + t*H + int64(uint64(bg)>>(uint(a)%64))
	bi = bh - c
	bj = aY + V*l - aZ&d + int64(uint64(bi)>>(uint(a)%64))
	bk = bj - c
	W = a0 - a1&d + bk>>(uint(a)%64)
	bl = be - c
	bm = a9>>(uint(a)%64) + be + W*l - bl&d
	bn = bm - c
	bo = o*r + q*I + p*u + v*J + s*x + w*z + t*B + y*G + A*D + E*K + C*H
	bp = bo - c
	bq = o*u + r*J + v*I + w*x + p*z + s*B + A*G + t*D + C*K + y*H + int64(uint64(bp)>>(uint(a)%64))
	br = bq - c
	bs = bf + V*j + U*k + Q*l - bg&d + int64(uint64(br)>>(uint(a)%64))
	bt = bs - c
	bu = U*l + V*k + bh - bi&d + bt>>(uint(a)%64)
	bv = bu - c
	X = bj - bk&d + bv>>(uint(a)%64)
	bw = n*A + q*y + r*E + u*F + v*C
	bx = bw - c
	by = n*t + q*A + r*C + u*E + v*y + z*F + int64(uint64(bx)>>(uint(a)%64))
	bz = by - c
	bA = a2 - a3&d + int64(uint64(bz)>>(uint(a)%64)) + T*g
	bB = bA - c
	bC = a4 - a5&d + S*g + T*h + bB>>(uint(a)%64)
	bD = bC - c
	Y = bu - bv&d
	bE = a6 - a7&d + bD>>(uint(a)%64) + W*j + X*k + Y*l
	bF = bE - c
	bG = a8 - a9&d + W*k + X*l + bF>>(uint(a)%64)
	bH = bG - c
	bI = n*I + q*J + p*r + u*w + o*v + x*t + s*z + A*B + C*G + y*D + F*K + H*E + int64(uint64(bd)>>(uint(a)%64))
	bJ = bI - c
	bK = U*i + V*h + Q*j + bo + R*k + S*l - bp&d + int64(uint64(bJ)>>(uint(a)%64))
	bL = bK - c
	bM = U*j + V*i + Q*k + R*l + bq - br&d + bL>>(uint(a)%64)
	bN = bM - c
	Z = bs - bt&d + bN>>(uint(a)%64)
	aa = bM - bN&d
	bO = bA - bB&d + W*h + X*i + Y*j + Z*k + aa*l
	bP = bO - c
	bQ = bC - bD&d + W*i + X*j + Y*k + Z*l + bP>>(uint(a)%64)
	bR = bQ - c
	bS = U*h + V*g + Q*i + R*j + S*k + bI + T*l - bJ&d + bl>>(uint(a)%64)
	bT = bS - c
	ab = bK - bL&d + bT>>(uint(a)%64)
	bU = n*C + q*E + v*F
	bV = bU - c
	bW = n*y + q*C + r*F + v*E + int64(uint64(bV)>>(uint(a)%64))
	bX = bW - c
	bY = bw - bx&d + int64(uint64(bX)>>(uint(a)%64)) + X*g + Y*h + ab*k + Z*i + aa*j
	bZ = bY - c
	b0 = by - bz&d + W*g + X*h + Y*i + ab*l + Z*j + aa*k + bZ>>(uint(a)%64)
	b1 = b0 - c
	b2 = bS - bT&d + bn>>(uint(a)%64)
	b3 = b2 - c
	ac = b3 >> (uint(a) % 64)
	b4 = n * F
	b5 = b4 - c
	b6 = q*F + n*E + int64(uint64(b5)>>(uint(a)%64))
	b7 = b6 - c
	b8 = 35184369991680
	b9 = bU + int64(uint64(b7)>>(uint(a)%64)) - bV&b8 + ab*i + Z*g + aa*h
	ca = b9 - c
	cb = bW - bX&d + Y*g + ab*j + Z*h + aa*i + ca>>(uint(a)%64)
	cc = cb - c
	cd = b4 - b5&8796090925056 + ab*g
	ce = cd - c
	cf = b6 - b7&b8 + ab*h + aa*g + ce>>(uint(a)%64)
	cg = cf - c
	ch = cd - ce&d + ac*g
	ci = cf + ac*h - cg&d + ch>>(uint(a)%64)
	cj = b9 + ac*i - ca&d + cg>>(uint(a)%64) + ci>>(uint(a)%64)
	ck = cb + ac*j - cc&d + cj>>(uint(a)%64)
	cl = bY + ac*k - bZ&d + cc>>(uint(a)%64) + ck>>(uint(a)%64)
	cm = b0 + ac*l - b1&d + cl>>(uint(a)%64)
	cn = bO - bP&d + b1>>(uint(a)%64) + cm>>(uint(a)%64)
	co = bQ - bR&d + cn>>(uint(a)%64)
	cp = bE - bF&d + bR>>(uint(a)%64) + co>>(uint(a)%64)
	cq = bG - bH&d + cp>>(uint(a)%64)
	cr = bm - bn&d + bH>>(uint(a)%64) + cq>>(uint(a)%64)
	aw = cr>>(uint(a)%64) + (b2 - b3&d)
	ad = aw >> (uint(a) % 64)
	aq = ad*g + ch&e
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aq)
	cU = 1
	dl = int64(uint64(aq) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+cU))) = uint8(dl)
	ag = ad*h + ci&e + aq>>(uint(a)%64)
	cs = 11
	dm = int64(uint64(ag) >> (uint(cs) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aG))) = uint8(dm)
	dn = int64(uint64(ag) >> (uint(af) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+3))) = uint8(dn)
	ct = 31
	ax = 5
	do = int64(uint64(aq)>>(uint(f)%64))&ct | ag<<(uint(ax)%64)
	*(*uint8)(unsafe.Add(b, uint32(l0+aA))) = uint8(do)
	ar = ad*i + cj&e + ag>>(uint(a)%64)
	ay = 6
	dp = int64(uint64(ar) >> (uint(ay) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+an))) = uint8(dp)
	cu = 1572864
	cv = 19
	dq = ar<<(uint(P)%64) | int64(uint64(ag&cu)>>(uint(cv)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+al))) = uint8(dq)
	ah = ad*j + ck&e + ar>>(uint(a)%64)
	cw = 9
	dr = int64(uint64(ah) >> (uint(cw) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+9))) = uint8(dr)
	ds = int64(uint64(ah) >> (uint(ap) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+8))) = uint8(ds)
	cx = 2080768
	cy = 14
	dt = ah<<(uint(ae)%64) | int64(uint64(ar&cx)>>(uint(cy)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+am))) = uint8(dt)
	ai = ad*k + cl&e + ah>>(uint(a)%64)
	du = int64(uint64(ai) >> 12)
	*(*uint8)(unsafe.Add(b, uint32(l0+12))) = uint8(du)
	cz = 4
	dv = int64(uint64(ai) >> (uint(cz) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+11))) = uint8(dv)
	cA = 17
	dw = ai<<(uint(cz)%64) | int64(uint64(ah&1966080)>>(uint(cA)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aE))) = uint8(dw)
	as = ad*l + cm&e + ai>>(uint(a)%64)
	dx = int64(uint64(as) >> (uint(ae) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aF))) = uint8(dx)
	dy = as<<(uint(ap)%64) | int64(uint64(ai&1048576)>>20)
	*(*uint8)(unsafe.Add(b, uint32(l0+13))) = uint8(dy)
	aj = cn&e + as>>(uint(a)%64)
	dz = int64(uint64(aj) >> 10)
	*(*uint8)(unsafe.Add(b, uint32(l0+17))) = uint8(dz)
	dA = int64(uint64(aj) >> (uint(P) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+16))) = uint8(dA)
	dB = aj<<(uint(ay)%64) | int64(uint64(as&2064384)>>15)
	*(*uint8)(unsafe.Add(b, uint32(l0+aD))) = uint8(dB)
	at = co&e + aj>>(uint(a)%64)
	dC = int64(uint64(at) >> 13)
	*(*uint8)(unsafe.Add(b, uint32(l0+aI))) = uint8(dC)
	dD = int64(uint64(at) >> (uint(ax) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aH))) = uint8(dD)
	au = cp&e + at>>(uint(a)%64)
	*(*uint8)(unsafe.Add(b, uint32(l0+aC))) = uint8(au)
	dE = at<<(uint(af)%64) | int64(uint64(aj&1835008)>>18)
	*(*uint8)(unsafe.Add(b, uint32(l0+18))) = uint8(dE)
	dF = int64(uint64(au) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+22))) = uint8(dF)
	ak = cq&e + au>>(uint(a)%64)
	dG = int64(uint64(ak) >> (uint(cs) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+25))) = uint8(dG)
	dH = int64(uint64(ak) >> (uint(af) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+N))) = uint8(dH)
	dI = int64(uint64(au)>>(uint(f)%64))&ct | ak<<(uint(ax)%64)
	*(*uint8)(unsafe.Add(b, uint32(l0+aB))) = uint8(dI)
	av = cr&e + ak>>(uint(a)%64)
	dJ = int64(uint64(av) >> (uint(ay) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aJ))) = uint8(dJ)
	dK = av<<(uint(P)%64) | int64(uint64(ak&cu)>>(uint(cv)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+26))) = uint8(dK)
	cB = av >> (uint(a) % 64)
	az = cB + aw&e
	dL = int64(uint64(az) >> (uint(cA) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+31))) = uint8(dL)
	dM = int64(uint64(az) >> (uint(cw) % 64))
	*(*uint8)(unsafe.Add(b, uint32(l0+30))) = uint8(dM)
	dN = az<<(uint(ae)%64) | int64(uint64(av&cx)>>(uint(cy)%64))
	*(*uint8)(unsafe.Add(b, uint32(l0+aK))) = uint8(dN)
	dO = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(cB)+base.I32_wrap_i64(aw)) >> (uint(cU) % 32)))
	*(*uint8)(unsafe.Add(b, uint32(l0+29))) = uint8(dO)
	return
}
