//go:build !arm64 && !amd64

package p80

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p79"
	"math"
	"unsafe"
)

func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, g, c, t, h, e, u, i, v int32
	var w, x, j, d, y, k, f, z, A int32
	l = m.G0
	b = l - 96
	m.G0 = b
	n = Fn11261(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	p = Fn28022(m, l1)
	a = m.M
	Fn9584(m, l0, l1, p, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn15687(m, l2, 8426841, b+32, 64, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 < r {
		goto b
	}
c:
	w = Fn15687(m, l2, 8991905, b+32, 64, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto d
	}
e:
	m.G0 = b + 96
	return
a:
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn9490(m, g&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto f
	}
g:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e))) = uint8(u)
	i = 8
	Fn9581(m, b+i, 8406815, i, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	base.MemoryCopy(m, h, b+32, e)
	goto g
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn9490(m, j&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f != 0 {
		goto h
	}
i:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(z)
	Fn9581(m, b+8, 8407657, 7, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
h:
	base.MemoryCopy(m, k, b+32, f)
	goto i
}
func Fn2198(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, ap, b, k, w, x, n, l, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, K, aC, aD, aE, L, N, O, c, y, z, o, P int32
	var d, aF, aG, aH, aI, aJ, aK, t, aL, Q, aM, R, aN, S, aO, T int32
	var U, aP, aQ, aR, V, W, X, e, A, B, p, f, aS, aT, aU, aV int32
	var Y, aW, aX, aY, Z, aZ, C, a0, a1, a2, a3, a4, aa, a5, a6, ab int32
	var ac, g, D, E, q, h, a7, a8, a9, ba, bb, bc, s, bd, ad, be int32
	var F, bf, u, bg, ae, af, bh, v, ag, bi, ah, ai, aj, i, G, H int32
	var r, j, bj, bk, bl, bm, bn, bo, ak, bp, bq, br, al, bs, am, bt int32
	var an, bu, bv, bw, I, ao, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ int64
	J = 0
	ap = m.G0
	b = ap - 160
	m.G0 = b
	base.MemoryCopy(m, b, l1, int32(128))
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	k = J
	w = J
	x = b
	for {
		n = b + 128
		l = 2
		aq = *(*int32)(unsafe.Add(a, uint32(x)))
		ar = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))))
		as = *(*int32)(unsafe.Add(a, uint32(n+ar<<(uint(l)%32))))
		at = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
		au = *(*int32)(unsafe.Add(a, uint32(n+at<<(uint(l)%32))))
		av = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[2]))))
		aw = *(*int32)(unsafe.Add(a, uint32(n+av<<(uint(l)%32))))
		ax = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[3]))))
		ay = *(*int32)(unsafe.Add(a, uint32(n+ax<<(uint(l)%32))))
		az = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))))
		aA = *(*int32)(unsafe.Add(a, uint32(n+az<<(uint(l)%32))))
		aB = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))))
		K = *(*int32)(unsafe.Add(a, uint32(n+aB<<(uint(l)%32))))
		aC = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))))
		aD = *(*int32)(unsafe.Add(a, uint32(n+aC<<(uint(l)%32))))
		aE = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[7]))))
		L = *(*int32)(unsafe.Add(a, uint32(n+aE<<(uint(l)%32))))
		*(*int32)(unsafe.Add(a, uint32(n+(w^-1)&7<<(uint(l)%32)))) = aq + base.I32_rotl(as, int32(21)) + base.I32_rotl(au&aw^(ay&aA^K&aD)^L&K^L, int32(25))
		N = k + l
		if N != 64 {
			k = N
			w = w + 1
			x = x + 4
			continue
		}
		break
		break
	}
	O = 0
	c = O
	y = 20765456
	z = O
	for {
		o = b + 128
		P = -1
		d = 2
		aF = *(*int32)(unsafe.Add(a, uint32(y)))
		aG = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
		aH = *(*int32)(unsafe.Add(a, uint32(b+aG<<(uint(d)%32))))
		aI = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))))
		aJ = *(*int32)(unsafe.Add(a, uint32(o+aI<<(uint(d)%32))))
		aK = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))))
		t = *(*int32)(unsafe.Add(a, uint32(o+aK<<(uint(d)%32))))
		aL = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
		Q = *(*int32)(unsafe.Add(a, uint32(o+aL<<(uint(d)%32))))
		aM = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
		R = *(*int32)(unsafe.Add(a, uint32(o+aM<<(uint(d)%32))))
		aN = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
		S = *(*int32)(unsafe.Add(a, uint32(o+aN<<(uint(d)%32))))
		aO = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
		T = *(*int32)(unsafe.Add(a, uint32(o+aO<<(uint(d)%32))))
		U = T & S
		aP = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
		aQ = *(*int32)(unsafe.Add(a, uint32(o+aP<<(uint(d)%32))))
		aR = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
		V = *(*int32)(unsafe.Add(a, uint32(o+aR<<(uint(d)%32))))
		*(*int32)(unsafe.Add(a, uint32(o+(z^P)&7<<(uint(d)%32)))) = aF + (aH + base.I32_rotl(aJ, int32(21))) + base.I32_rotl(t&(Q&(R^P))^S&Q^U&t^T&R^aQ&t^V&t^U^V, int32(25))
		W = c + d
		if W != 64 {
			c = W
			y = y + 4
			z = z + 1
			continue
		}
		break
		break
	}
	X = 0
	e = X
	A = X
	B = 20765648
	for {
		p = b + 128
		f = 2
		aS = *(*int32)(unsafe.Add(a, uint32(B)))
		aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
		aU = *(*int32)(unsafe.Add(a, uint32(b+aT<<(uint(f)%32))))
		aV = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))))
		Y = *(*int32)(unsafe.Add(a, uint32(p+aV<<(uint(f)%32))))
		aW = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
		aX = *(*int32)(unsafe.Add(a, uint32(p+aW<<(uint(f)%32))))
		aY = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))))
		Z = *(*int32)(unsafe.Add(a, uint32(p+aY<<(uint(f)%32))))
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))))
		C = *(*int32)(unsafe.Add(a, uint32(p+aZ<<(uint(f)%32))))
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))))
		a1 = *(*int32)(unsafe.Add(a, uint32(p+a0<<(uint(f)%32))))
		a2 = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
		a3 = *(*int32)(unsafe.Add(a, uint32(p+a2<<(uint(f)%32))))
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
		aa = *(*int32)(unsafe.Add(a, uint32(p+a4<<(uint(f)%32))))
		a5 = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))))
		a6 = *(*int32)(unsafe.Add(a, uint32(p+a5<<(uint(f)%32))))
		*(*int32)(unsafe.Add(a, uint32(p+(A^-1)&7<<(uint(f)%32)))) = aS + (aU + (base.I32_rotl(Y&aX^Z&Y&C^a1&Z^a3&C^aa&C^aa, int32(25)) + base.I32_rotl(a6, int32(21))))
		ab = e + f
		if ab != 64 {
			e = ab
			A = A + 1
			B = B + 4
			continue
		}
		break
		break
	}
	ac = 0
	g = ac
	D = 20765840
	E = ac
	for {
		q = b + 128
		h = 2
		a7 = *(*int32)(unsafe.Add(a, uint32(D)))
		a8 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))))
		a9 = *(*int32)(unsafe.Add(a, uint32(b+a8<<(uint(h)%32))))
		ba = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		bb = *(*int32)(unsafe.Add(a, uint32(q+ba<<(uint(h)%32))))
		bc = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[1]))))
		s = *(*int32)(unsafe.Add(a, uint32(q+bc<<(uint(h)%32))))
		bd = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))))
		ad = *(*int32)(unsafe.Add(a, uint32(q+bd<<(uint(h)%32))))
		be = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[2]))))
		F = *(*int32)(unsafe.Add(a, uint32(q+be<<(uint(h)%32))))
		bf = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))))
		u = *(*int32)(unsafe.Add(a, uint32(q+bf<<(uint(h)%32))))
		bg = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))))
		ae = *(*int32)(unsafe.Add(a, uint32(q+bg<<(uint(h)%32))))
		af = ae & s
		bh = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))))
		v = *(*int32)(unsafe.Add(a, uint32(q+bh<<(uint(h)%32))))
		ag = u & s
		bi = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))))
		ah = *(*int32)(unsafe.Add(a, uint32(q+bi<<(uint(h)%32))))
		*(*int32)(unsafe.Add(a, uint32(q+(E^-1)&7<<(uint(h)%32)))) = a7 + (a9 + base.I32_rotl(bb, int32(21))) + base.I32_rotl(s&ad^F&ad&u^af&F^u&ae^v&ag^v&F^u&v^s&v^ah&s^af^ag^ah, int32(25))
		ai = g + h
		if ai != 64 {
			g = ai
			D = D + 4
			E = E + 1
			continue
		}
		break
		break
	}
	aj = 0
	i = aj
	G = aj
	H = 20766032
	for {
		r = b + 128
		j = 2
		bj = *(*int32)(unsafe.Add(a, uint32(H)))
		bk = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))))
		bl = *(*int32)(unsafe.Add(a, uint32(b+bk<<(uint(j)%32))))
		bm = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))))
		bn = *(*int32)(unsafe.Add(a, uint32(r+bm<<(uint(j)%32))))
		bo = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
		ak = *(*int32)(unsafe.Add(a, uint32(r+bo<<(uint(j)%32))))
		bp = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))))
		bq = *(*int32)(unsafe.Add(a, uint32(r+bp<<(uint(j)%32))))
		br = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))))
		al = *(*int32)(unsafe.Add(a, uint32(r+br<<(uint(j)%32))))
		bs = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))))
		am = *(*int32)(unsafe.Add(a, uint32(r+bs<<(uint(j)%32))))
		bt = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[1]))))
		an = *(*int32)(unsafe.Add(a, uint32(r+bt<<(uint(j)%32))))
		bu = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))))
		bv = *(*int32)(unsafe.Add(a, uint32(r+bu<<(uint(j)%32))))
		bw = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))))
		I = *(*int32)(unsafe.Add(a, uint32(r+bw<<(uint(j)%32))))
		*(*int32)(unsafe.Add(a, uint32(r+(G^-1)&7<<(uint(j)%32)))) = bj + (bl + base.I32_rotl(bn, int32(21))) + base.I32_rotl(ak&bq^(al&am^an&bv)^I&al^an&am&ak&I^I, int32(25))
		ao = i + j
		if ao != 64 {
			i = ao
			G = G + 1
			H = H + 4
			continue
		}
		break
		break
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx + by
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz + bA
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB + bC
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD + bE
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bF + bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bH + bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bJ + bK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bL + bM
	base.MemoryFill(m, b, int32(0), int32(128))
	m.G0 = b + 160
	return
}
func Fn3404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, aR, b, l, T, U, z, A, B, V, q, aS, W, aT, X, r int32
	var aU, Y, Z, aa, aV, ab, ac, aW, ad, C, D, E, ae, s, aX, af int32
	var aY, ag, t, aZ, ah, ai, aj, a0, ak, al, a1, g, am, an, ao, ap int32
	var a2, a3, a4, F, a5, a6, a7, aq, a8, a9, G, ba, bb, ar, u, H int32
	var I, as, v, bc, at, bd, w, au, be, av, aw, ax, bf, h, ay, bg int32
	var az, aA, aB, bh, bi, bj, J, bk, bl, bm, aC, bn, bo, K, bp, bq int32
	var e, n, br, bs, bt, bu, bv, bw, aD, bx, by, bz, aE, bA, bB, d int32
	var bC, bD, bE, bF, aF, L, N, O, aG, x, bG, aH, bH, aI, P, aJ int32
	var aK, aL, aM, Q, o, R, aN, y, bI, aO, bJ, aP, S, f, bK, p int32
	var bL, bM, bN, c, bO int32
	var i, j, k int64
	aQ = m.G0
	m.G0 = aQ - 32
	aR = m.G0
	if aR < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto h
	}
	aK = l1
	aL = l1
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = aK - l1
	if uint32(aM) < uint32(Q+o) {
		goto j
	}
	aP = l1
	S = Q
k:
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = aL
a:
	bO = m.G0
	m.G0 = bO + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bK
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l - 4096
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bN | 1
	c = l - 4095
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
h:
	b = 4096
s:
	l = l1 + b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l-4096))))
	switch T - 9 {
	case 0, 1, 3, 4, 23:
		goto t
	default:
	case 38:
		goto u
	case 53:
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[12])))
	if bF != 255 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = b - 4096
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aF) < uint32(L+N) {
		goto x
	}
	aI = l1
	P = N
y:
	if L != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + P - 4096
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2543
	c = l - 4096
	goto a
B:
	aK = l2
	aL = l2
	goto i
w:
	aJ = b + 1
	if l1+aJ-4096 != l2 {
		b = aJ
		goto s
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = b - 4096
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(u+H) <= uint32(ar) {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = ar - I
	v = Fn3535(m, I, as+b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto o
	}
	at = v + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + as + b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	w = at
	au = bd
E:
	if u != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + w - 4096
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ax = Fn3540(m, be, av+aw+2, w-aw-av+b-4098)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ax == 0 {
		goto H
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ay != bg {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	az = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	if aA == 0 {
		e = h
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bh&16 == 0 {
		goto I
	}
	J = h
J:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if bk&1 != 0 {
		goto K
	}
	aC = J
L:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l0, aC, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	if K != 0 {
		e = K
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bq != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap
	if ao == 0 {
		f = g
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2&16 == 0 {
		goto N
	}
	F = g
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+44)))
	if a5&1 != 0 {
		goto P
	}
	aq = F
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, aq, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if G != 0 {
		f = G
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bb == 0 {
		goto r
	}
	c = l2
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = b - 4096
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ad) < uint32(C+D) {
		goto R
	}
	ag = l1
	t = D
S:
	if C != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + t - 4096
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aj = Fn3540(m, aZ, ah+ai+2, t-ai-ah+b-4098)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aj == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if al != a1 {
		goto c
	}
	g = ak
	am = 2548
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = b - 4096
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(U) < uint32(z+A) {
		goto W
	}
	X = l1
	r = A
X:
	if z != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + r - 4096
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn3540(m, aU, Y+Z+2, r-Z-Y+b-4098)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aa == 0 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != aW {
		goto c
	}
	g = ab
	am = 2547
	goto f
W:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = U - B
	q = Fn3535(m, B, V+b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto q
	}
	W = q + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + V + b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = aT
	r = W
	goto X
b:
	return 0
Y:
	base.MemoryCopy(m, r, X, z)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = ad - E
	s = Fn3535(m, E, ae+b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto p
	}
	af = s + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ae + b
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aY
	t = af
	goto S
T:
	base.MemoryCopy(m, t, ag, C)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
N:
	Fn3370(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = a4
	goto O
P:
	Fn3371(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = a7
	goto Q
D:
	w = H
	au = l1
	goto E
F:
	base.MemoryCopy(m, w, au, u)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1 + u
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bt | 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bv&16 == 0 {
		goto ab
	}
ac:
	Fn3371(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto ae
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bE
	c = l - 4095
	goto a
I:
	Fn3370(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = bj
	goto J
K:
	Fn3371(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = bm
	goto L
M:
	c = l2
	goto a
ab:
	Fn3370(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+44)))
	if bx&1 == 0 {
		aE = aD
		goto ad
	}
	goto ac
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - O
	x = Fn3535(m, O, aG+b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto C
	}
	aH = x + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aG + b
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bH
	P = aH
	goto y
z:
	base.MemoryCopy(m, P, aI, L)
	goto A
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = o + aM - R + 4096
	y = Fn3535(m, R, aN)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aN
	aO = y + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aO
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = bJ
	S = aO
	goto k
l:
	base.MemoryCopy(m, S, aP, o)
	goto m
}
func Fn3409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, aR, b, l, T, U, z, A, B, V, p, aS, W, aT, X, q int32
	var aU, Y, Z, aa, aV, ab, ac, aW, ad, C, D, E, ae, r, aX, af int32
	var aY, ag, s, aZ, ah, ai, aj, a0, ak, al, a1, g, am, an, ao, ap int32
	var a2, a3, a4, F, a5, a6, a7, aq, a8, a9, G, ba, bb, ar, t, H int32
	var I, as, u, bc, at, bd, v, au, be, av, aw, ax, bf, h, ay, bg int32
	var az, aA, aB, bh, bi, bj, J, bk, bl, bm, aC, bn, bo, K, bp, bq int32
	var e, n, br, bs, bt, bu, bv, bw, aD, bx, by, bz, aE, bA, bB, d int32
	var bC, bD, bE, bF, aF, L, N, O, aG, w, bG, aH, bH, aI, P, aJ int32
	var aK, aL, aM, Q, o, R, aN, x, bI, aO, bJ, aP, S, f, bK, y int32
	var bL, bM, c, bN int32
	var i, j, k int64
	aQ = m.G0
	m.G0 = aQ - 32
	aR = m.G0
	if aR < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto h
	}
	aK = l1
	aL = l1
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = aK - l1
	if uint32(aM) < uint32(Q+o) {
		goto j
	}
	aP = l1
	S = Q
k:
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = aL
a:
	bN = m.G0
	m.G0 = bN + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bK
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l - 4096
	bM = *(*int32)(unsafe.Add(a, uint32(y)+44))
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = bM | 1
	c = l - 4095
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
h:
	b = 4096
s:
	l = l1 + b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l-4096))))
	switch T - 9 {
	case 0, 1, 3, 4, 23:
		goto t
	default:
	case 38:
		goto u
	case 53:
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[12])))
	if bF != 255 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = b - 4096
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aF) < uint32(L+N) {
		goto x
	}
	aI = l1
	P = N
y:
	if L != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + P - 4096
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2549
	c = l - 4096
	goto a
B:
	aK = l2
	aL = l2
	goto i
w:
	aJ = b + 1
	if l1+aJ-4096 != l2 {
		b = aJ
		goto s
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = b - 4096
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(t+H) <= uint32(ar) {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = ar - I
	u = Fn3535(m, I, as+b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto o
	}
	at = u + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + as + b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	v = at
	au = bd
E:
	if t != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + v - 4096
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ax = Fn3540(m, be, av+aw+2, v-aw-av+b-4098)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ax == 0 {
		goto H
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ay != bg {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	az = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	if aA == 0 {
		e = h
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bh&16 == 0 {
		goto I
	}
	J = h
J:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if bk&1 != 0 {
		goto K
	}
	aC = J
L:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l0, aC, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	if K != 0 {
		e = K
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bq != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap
	if ao == 0 {
		f = g
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2&16 == 0 {
		goto N
	}
	F = g
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+44)))
	if a5&1 != 0 {
		goto P
	}
	aq = F
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, aq, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if G != 0 {
		f = G
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bb == 0 {
		goto r
	}
	c = l2
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = b - 4096
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ad) < uint32(C+D) {
		goto R
	}
	ag = l1
	s = D
S:
	if C != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + s - 4096
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aj = Fn3540(m, aZ, ah+ai+2, s-ai-ah+b-4098)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aj == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if al != a1 {
		goto c
	}
	g = ak
	am = 2548
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = b - 4096
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(U) < uint32(z+A) {
		goto W
	}
	X = l1
	q = A
X:
	if z != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + q - 4096
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn3540(m, aU, Y+Z+2, q-Z-Y+b-4098)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aa == 0 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != aW {
		goto c
	}
	g = ab
	am = 2547
	goto f
W:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = U - B
	p = Fn3535(m, B, V+b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto q
	}
	W = p + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + V + b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = aT
	q = W
	goto X
b:
	return 0
Y:
	base.MemoryCopy(m, q, X, z)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = ad - E
	r = Fn3535(m, E, ae+b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto p
	}
	af = r + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + ae + b
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aY
	s = af
	goto S
T:
	base.MemoryCopy(m, s, ag, C)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
N:
	Fn3370(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = a4
	goto O
P:
	Fn3371(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = a7
	goto Q
D:
	v = H
	au = l1
	goto E
F:
	base.MemoryCopy(m, v, au, t)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1 + t
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bt | 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bv&16 == 0 {
		goto ab
	}
ac:
	Fn3371(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto ae
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bE
	c = l - 4095
	goto a
I:
	Fn3370(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = bj
	goto J
K:
	Fn3371(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = bm
	goto L
M:
	c = l2
	goto a
ab:
	Fn3370(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+44)))
	if bx&1 == 0 {
		aE = aD
		goto ad
	}
	goto ac
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - O
	w = Fn3535(m, O, aG+b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto C
	}
	aH = w + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + aG + b
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bH
	P = aH
	goto y
z:
	base.MemoryCopy(m, P, aI, L)
	goto A
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = o + aM - R + 4096
	x = Fn3535(m, R, aN)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aN
	aO = x + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aO
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = bJ
	S = aO
	goto k
l:
	base.MemoryCopy(m, S, aP, o)
	goto m
}
func Fn3415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, aR, b, l, T, U, z, A, B, V, q, aS, W, aT, X, r int32
	var aU, Y, Z, aa, aV, ab, ac, aW, ad, C, D, E, ae, s, aX, af int32
	var aY, ag, t, aZ, ah, ai, aj, a0, ak, al, a1, g, am, an, ao, ap int32
	var a2, a3, a4, F, a5, a6, a7, aq, a8, a9, G, ba, bb, ar, u, H int32
	var I, as, v, bc, at, bd, w, au, be, av, aw, ax, bf, h, ay, bg int32
	var az, aA, aB, bh, bi, bj, J, bk, bl, bm, aC, bn, bo, K, bp, bq int32
	var e, n, br, bs, bt, bu, bv, bw, aD, bx, by, bz, aE, bA, bB, d int32
	var bC, bD, bE, bF, aF, L, N, O, aG, x, bG, aH, bH, aI, P, aJ int32
	var aK, aL, aM, Q, o, R, aN, y, bI, aO, bJ, aP, S, f, bK, p int32
	var bL, bM, bN, c, bO int32
	var i, j, k int64
	aQ = m.G0
	m.G0 = aQ - 32
	aR = m.G0
	if aR < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto h
	}
	aK = l1
	aL = l1
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = aK - l1
	if uint32(aM) < uint32(Q+o) {
		goto j
	}
	aP = l1
	S = Q
k:
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = aL
a:
	bO = m.G0
	m.G0 = bO + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bK
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l - 4096
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bN | 1
	c = l - 4095
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
h:
	b = 4096
s:
	l = l1 + b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l-4096))))
	switch T - 9 {
	case 0, 1, 3, 4, 23:
		goto t
	default:
	case 38:
		goto u
	case 53:
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[12])))
	if bF != 255 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = b - 4096
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aF) < uint32(L+N) {
		goto x
	}
	aI = l1
	P = N
y:
	if L != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + P - 4096
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
	c = l - 4096
	goto a
B:
	aK = l2
	aL = l2
	goto i
w:
	aJ = b + 1
	if l1+aJ-4096 != l2 {
		b = aJ
		goto s
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = b - 4096
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(u+H) <= uint32(ar) {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = ar - I
	v = Fn3535(m, I, as+b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto o
	}
	at = v + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + as + b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	w = at
	au = bd
E:
	if u != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + w - 4096
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ax = Fn3540(m, be, av+aw+2, w-aw-av+b-4098)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ax == 0 {
		goto H
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ay != bg {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	az = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	if aA == 0 {
		e = h
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bh&16 == 0 {
		goto I
	}
	J = h
J:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if bk&1 != 0 {
		goto K
	}
	aC = J
L:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l0, aC, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	if K != 0 {
		e = K
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bq != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap
	if ao == 0 {
		f = g
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2&16 == 0 {
		goto N
	}
	F = g
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+44)))
	if a5&1 != 0 {
		goto P
	}
	aq = F
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, aq, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if G != 0 {
		f = G
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bb == 0 {
		goto r
	}
	c = l2
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = b - 4096
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ad) < uint32(C+D) {
		goto R
	}
	ag = l1
	t = D
S:
	if C != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + t - 4096
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aj = Fn3540(m, aZ, ah+ai+2, t-ai-ah+b-4098)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aj == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if al != a1 {
		goto c
	}
	g = ak
	am = 2548
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = b - 4096
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(U) < uint32(z+A) {
		goto W
	}
	X = l1
	r = A
X:
	if z != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + r - 4096
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn3540(m, aU, Y+Z+2, r-Z-Y+b-4098)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aa == 0 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != aW {
		goto c
	}
	g = ab
	am = 2547
	goto f
W:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = U - B
	q = Fn3535(m, B, V+b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto q
	}
	W = q + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + V + b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = aT
	r = W
	goto X
b:
	return 0
Y:
	base.MemoryCopy(m, r, X, z)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = ad - E
	s = Fn3535(m, E, ae+b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto p
	}
	af = s + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ae + b
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aY
	t = af
	goto S
T:
	base.MemoryCopy(m, t, ag, C)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
N:
	Fn3370(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = a4
	goto O
P:
	Fn3371(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = a7
	goto Q
D:
	w = H
	au = l1
	goto E
F:
	base.MemoryCopy(m, w, au, u)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1 + u
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bt | 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bv&16 == 0 {
		goto ab
	}
ac:
	Fn3371(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto ae
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bE
	c = l - 4095
	goto a
I:
	Fn3370(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = bj
	goto J
K:
	Fn3371(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = bm
	goto L
M:
	c = l2
	goto a
ab:
	Fn3370(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+44)))
	if bx&1 == 0 {
		aE = aD
		goto ad
	}
	goto ac
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - O
	x = Fn3535(m, O, aG+b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto C
	}
	aH = x + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aG + b
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bH
	P = aH
	goto y
z:
	base.MemoryCopy(m, P, aI, L)
	goto A
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = o + aM - R + 4096
	y = Fn3535(m, R, aN)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aN
	aO = y + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aO
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = bJ
	S = aO
	goto k
l:
	base.MemoryCopy(m, S, aP, o)
	goto m
}
func Fn3423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, aR, b, l, T, U, z, A, B, V, q, aS, W, aT, X, r int32
	var aU, Y, Z, aa, aV, ab, ac, aW, ad, C, D, E, ae, s, aX, af int32
	var aY, ag, t, aZ, ah, ai, aj, a0, ak, al, a1, g, am, an, ao, ap int32
	var a2, a3, a4, F, a5, a6, a7, aq, a8, a9, G, ba, bb, ar, u, H int32
	var I, as, v, bc, at, bd, w, au, be, av, aw, ax, bf, h, ay, bg int32
	var az, aA, aB, bh, bi, bj, J, bk, bl, bm, aC, bn, bo, K, bp, bq int32
	var e, n, br, bs, bt, bu, bv, bw, aD, bx, by, bz, aE, bA, bB, d int32
	var bC, bD, bE, bF, aF, L, N, O, aG, x, bG, aH, bH, aI, P, aJ int32
	var aK, aL, aM, Q, o, R, aN, y, bI, aO, bJ, aP, S, f, bK, p int32
	var bL, bM, bN, c, bO int32
	var i, j, k int64
	aQ = m.G0
	m.G0 = aQ - 32
	aR = m.G0
	if aR < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto h
	}
	aK = l1
	aL = l1
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = aK - l1
	if uint32(aM) < uint32(Q+o) {
		goto j
	}
	aP = l1
	S = Q
k:
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = aL
a:
	bO = m.G0
	m.G0 = bO + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bK
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l - 4096
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bN | 1
	c = l - 4095
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
h:
	b = 4096
s:
	l = l1 + b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l-4096))))
	switch T - 9 {
	case 0, 1, 3, 4, 23:
		goto t
	default:
	case 38:
		goto u
	case 53:
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[12])))
	if bF != 255 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = b - 4096
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aF) < uint32(L+N) {
		goto x
	}
	aI = l1
	P = N
y:
	if L != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + P - 4096
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	c = l - 4096
	goto a
B:
	aK = l2
	aL = l2
	goto i
w:
	aJ = b + 1
	if l1+aJ-4096 != l2 {
		b = aJ
		goto s
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = b - 4096
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(u+H) <= uint32(ar) {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = ar - I
	v = Fn3535(m, I, as+b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto o
	}
	at = v + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + as + b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	w = at
	au = bd
E:
	if u != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + w - 4096
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ax = Fn3540(m, be, av+aw+2, w-aw-av+b-4098)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ax == 0 {
		goto H
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ay != bg {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	az = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	if aA == 0 {
		e = h
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bh&16 == 0 {
		goto I
	}
	J = h
J:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if bk&1 != 0 {
		goto K
	}
	aC = J
L:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l0, aC, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	if K != 0 {
		e = K
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bq != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap
	if ao == 0 {
		f = g
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2&16 == 0 {
		goto N
	}
	F = g
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+44)))
	if a5&1 != 0 {
		goto P
	}
	aq = F
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, aq, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if G != 0 {
		f = G
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bb == 0 {
		goto r
	}
	c = l2
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = b - 4096
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ad) < uint32(C+D) {
		goto R
	}
	ag = l1
	t = D
S:
	if C != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + t - 4096
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aj = Fn3540(m, aZ, ah+ai+2, t-ai-ah+b-4098)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aj == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if al != a1 {
		goto c
	}
	g = ak
	am = 2548
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = b - 4096
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(U) < uint32(z+A) {
		goto W
	}
	X = l1
	r = A
X:
	if z != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + r - 4096
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn3540(m, aU, Y+Z+2, r-Z-Y+b-4098)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aa == 0 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != aW {
		goto c
	}
	g = ab
	am = 2547
	goto f
W:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = U - B
	q = Fn3535(m, B, V+b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto q
	}
	W = q + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + V + b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = aT
	r = W
	goto X
b:
	return 0
Y:
	base.MemoryCopy(m, r, X, z)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = ad - E
	s = Fn3535(m, E, ae+b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto p
	}
	af = s + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ae + b
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aY
	t = af
	goto S
T:
	base.MemoryCopy(m, t, ag, C)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
N:
	Fn3370(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = a4
	goto O
P:
	Fn3371(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = a7
	goto Q
D:
	w = H
	au = l1
	goto E
F:
	base.MemoryCopy(m, w, au, u)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1 + u
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bt | 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bv&16 == 0 {
		goto ab
	}
ac:
	Fn3371(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto ae
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bE
	c = l - 4095
	goto a
I:
	Fn3370(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = bj
	goto J
K:
	Fn3371(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = bm
	goto L
M:
	c = l2
	goto a
ab:
	Fn3370(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+44)))
	if bx&1 == 0 {
		aE = aD
		goto ad
	}
	goto ac
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - O
	x = Fn3535(m, O, aG+b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto C
	}
	aH = x + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aG + b
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bH
	P = aH
	goto y
z:
	base.MemoryCopy(m, P, aI, L)
	goto A
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = o + aM - R + 4096
	y = Fn3535(m, R, aN)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aN
	aO = y + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aO
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = bJ
	S = aO
	goto k
l:
	base.MemoryCopy(m, S, aP, o)
	goto m
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, B, aA, aB, aC, aD, aE, aF, Q, bY, bZ, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, o, C, e, g, f, c, b, b0, aR, aS int32
	var b1, aT, h, i, aU, b2, b3, H, I, aV, aW, aX, aY, aZ, a0, R int32
	var b4, b5, a1, a2, S, T, a3, U, a4, V, W, X, b6, a5, Y, Z int32
	var a6, aa, a7, ab, ac, ad, b7, a8, ae, af, a9, ag, ba, ah, ai, aj int32
	var b8, D, E, F, p, q, d, bb, b9, bc, ca, bd, cb, be, cc, bf int32
	var cd, bg, ce, bh, cf, bi, cg, r, s, ch, x, t, j, bj, bk, bl int32
	var ak, al, am, an, bm, bn, bo, bp, bq, br, ao, ci, cj, bs, bt, J int32
	var bu, ck, cl, cm, K, L, bv, bw, bx, by, bz, bA, ap, cn, co, bB int32
	var bC, aq, ar, N, bD, as, O, at, bE, bF, bG, bH, bI, bJ, au, cp int32
	var cq, bK, bL, G, bM, bN, bO, cr, cs, ct, av, P, y, aw, bP, bQ int32
	var bR, bS, bT, bU, ax, cu, cv, bV, bW, z, bX, ay, az, cw, cx, cy int32
	var cz, u, k, l, n, v, w int32
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(A-B) < uint32(l1) {
		goto o
	}
	if l1 == 0 {
		v = B
		w = A
		goto d
	}
	aI = B
	aJ = A
p:
	aK = l3 + 42
	aL = l3 + 36
	aM = l3 + 30
	aN = l3 + 24
	aO = l3 + 18
	aP = l3 + 12
	aQ = l3 + 6
	o = l0
	C = l1
	e = aI
	g = aJ
q:
	f = o + 4
	c = C - 1
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(b) <= 1114111 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3937(m, b, l5, l2)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(K-L) {
		u = f
		k = c
		l = L
		n = K
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bw = 1
	bx = K - bv - 16
	by = int32(uint32(bx) >> (uint(bw) % 32))
	if uint32(c) < uint32(by) {
		goto s
	}
	bz = c
t:
	bA = bz + bx
	ap = Fn9507(m, bv, bw, bA, 17)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	if ap == 0 {
		v = L
		w = K
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ap
	bB = 16
	bC = ap + bB
	u = f
	k = c
	l = bC + (L - co) - bB
	n = bC + bA
e:
	if k != 0 {
		o = u
		C = k
		e = l
		g = n
		goto q
	}
	v = l
	w = n
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	return
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aB = 1
	aC = A - aA - 16
	aD = int32(uint32(aC) >> (uint(aB) % 32))
	if uint32(l1) < uint32(aD) {
		goto u
	}
	aE = l1
v:
	aF = aE + aC
	Q = Fn9507(m, aA, aB, aF, 17)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	if Q == 0 {
		v = B
		w = A
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Q
	aG = 16
	aH = Q + aG
	aI = aH + (B - bZ) - aG
	aJ = aH + aF
	goto p
u:
	aE = aD
	goto v
c:
	return
i:
	aw = P + 4
	if uint32(g-e) < uint32(aw) {
		goto w
	}
	z = e
	bX = g
x:
	ay = 63
	az = 128
	cw = y&ay | az
	*(*uint8)(unsafe.Add(a, uint32(z)+3)) = uint8(cw)
	cx = int32(uint32(y)>>6)&ay | az
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(cx)
	cy = int32(uint32(y)>>12)&ay | az
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(cy)
	cz = int32(uint32(y)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cz)
	u = av
	k = P
	l = z + 4
	n = bX
	goto e
k:
	at = as + 3
	if uint32(g-e) < uint32(at) {
		goto y
	}
	G = e
	bM = g
z:
	bN = 63
	bO = 128
	cr = O&bN | bO
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(cr)
	cs = int32(uint32(O)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cs)
	ct = int32(uint32(O)>>6)&bN | bO
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(ct)
	u = bD
	k = as
	l = G + 3
	n = bM
	goto e
l:
	if 65535 < uint32(N) {
		av = aq
		P = ar
		y = N
		goto i
	}
	bD = aq
	as = ar
	O = N
	goto k
r:
	if b != 35 {
		goto A
	}
	aS = 35
	if c == 0 {
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b1 != 8419 {
		ak = f
		al = c
		am = aS
		goto m
	}
	p = o + 8
	q = C - 2
	d = 9660
g:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if bb <= d {
		goto C
	}
D:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if bc <= d {
		goto E
	}
F:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if bd <= d {
		goto G
	}
H:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if be <= d {
		goto I
	}
J:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if bf <= d {
		goto K
	}
L:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if bg <= d {
		goto M
	}
N:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if bh <= d {
		goto O
	}
P:
	if l4 == 7 {
		x = p
		t = q
		j = b
		goto h
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if d < bi {
		x = p
		t = q
		j = b
		goto h
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+44)))
	if uint32(cg) < uint32(d) {
		x = p
		t = q
		j = b
		goto h
	}
	r = bi
	s = aK
f:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	x = p
	t = q
	j = ch + (d - r)
h:
	if 127 < uint32(j) {
		goto Q
	}
	bj = x
	bk = t
	bl = j
R:
	ak = bj
	al = bk
	am = bl
m:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	u = ak
	k = al
	l = e + 1
	n = g
	goto e
Q:
	if 2047 < uint32(j) {
		aq = x
		ar = t
		N = j
		goto l
	}
	an = t + 2
	if uint32(g-e) < uint32(an) {
		goto S
	}
	J = e
	bu = g
T:
	ck = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(ck)
	cl = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cl)
	u = x
	k = t
	l = J + 2
	n = bu
	goto e
n:
	aT = b - 127464
	if uint32(aT) <= 18 {
		goto U
	}
	switch b - 169 {
	case 0:
		p = f
		q = c
		d = 10204
		goto g
	default:
	case 5:
		goto V
	}
	if uint32(b-8194) <= 4759 {
		goto W
	}
	if uint32(b-126980) <= 1724 {
		goto X
	}
	if 1565 < uint32(b-1042477) {
		x = f
		t = c
		j = b
		goto h
	}
	a8 = b - 983040
	ae = 13
	af = 0
Y:
	a9 = ae + af
	ag = int32(uint32(a9) >> 1)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9&-2)+uint32(_consts[13]))))
	if a8 < ba {
		goto Z
	}
	if uint32(a8) <= uint32(ba) {
		aj = ag
		goto aa
	}
	ah = ae
	ai = ag + 1
ab:
	if ai <= ah {
		ae = ah
		af = ai
		goto Y
	}
	aj = -1
aa:
	if aj < 0 {
		av = f
		P = c
		y = b
		goto i
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[14]))))
	D = f
	E = c
	F = b8
j:
	if F != 0 {
		p = D
		q = E
		d = F
		goto g
	}
	aq = D
	ar = E
	N = b
	goto l
A:
	if c == 0 {
		goto n
	}
	if 10 <= uint32(b-48) {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b0 != 8419 {
		bj = f
		bk = c
		bl = b
		goto R
	}
	if b == 48 {
		goto ac
	}
	aR = b + 10101
ad:
	p = o + 8
	q = C - 2
	d = aR
	goto g
ac:
	aR = 10288
	goto ad
B:
	ak = f
	al = 0
	am = aS
	goto m
V:
	p = f
	q = c
	d = 10205
	goto g
U:
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 19 < uint32(h-127463) {
		goto a
	}
	switch aT {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	default:
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	case 15:
		goto am
	case 18:
		goto an
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3937(m, b, l5, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(H-I) {
		u = f
		k = c
		l = I
		n = H
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aW = 1
	aX = H - aV - 16
	aY = int32(uint32(aX) >> (uint(aW) % 32))
	if uint32(c) < uint32(aY) {
		goto ao
	}
	aZ = c
ap:
	a0 = aZ + aX
	R = Fn9507(m, aV, aW, a0, 17)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	if R == 0 {
		v = I
		w = H
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = R
	a1 = 16
	a2 = R + a1
	u = f
	k = c
	l = a2 + (I - b5) - a1
	n = a2 + a0
	goto e
b:
	aU = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(i<<(uint(aU)%32))+uint32(_consts[15])))
	D = o + 8
	E = C - aU
	F = b2
	goto j
an:
	if h != 127480 {
		goto a
	}
	i = 9
	goto b
am:
	if h != 127482 {
		goto a
	}
	i = 8
	goto b
al:
	if h != 127479 {
		goto a
	}
	i = 7
	goto b
ak:
	if h != 127477 {
		goto a
	}
	i = 6
	goto b
aj:
	if h != 127481 {
		goto a
	}
	i = 5
	goto b
ai:
	if h != 127463 {
		goto a
	}
	i = 4
	goto b
ah:
	if h != 127479 {
		goto a
	}
	i = 3
	goto b
ag:
	if h != 127480 {
		goto a
	}
	i = 2
	goto b
af:
	if h != 127466 {
		goto a
	}
	i = 1
	goto b
ae:
	if h != 127475 {
		goto a
	}
	i = 0
	goto b
ao:
	aZ = aY
	goto ap
W:
	S = 111
	T = 0
aq:
	a3 = S + T
	U = int32(uint32(a3) >> 1)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3&-2)+uint32(_consts[16]))))
	if b < a4 {
		goto ar
	}
	if uint32(b) <= uint32(a4) {
		X = U
		goto as
	}
	V = S
	W = U + 1
at:
	if W <= V {
		S = V
		T = W
		goto aq
	}
	X = -1
as:
	if X < 0 {
		bD = f
		as = c
		O = b
		goto k
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[17]))))
	D = f
	E = c
	F = b6
	goto j
ar:
	V = U - 1
	W = T
	goto at
X:
	a5 = b - 65536
	Y = 507
	Z = 0
au:
	a6 = Y + Z
	aa = int32(uint32(a6) >> 1)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6&-2)+uint32(_consts[18]))))
	if a5 < a7 {
		goto av
	}
	if uint32(a5) <= uint32(a7) {
		ad = aa
		goto aw
	}
	ab = Y
	ac = aa + 1
ax:
	if ac <= ab {
		Y = ab
		Z = ac
		goto au
	}
	ad = -1
aw:
	if ad < 0 {
		av = f
		P = c
		y = b
		goto i
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[19]))))
	D = f
	E = c
	F = b7
	goto j
av:
	ab = aa - 1
	ac = Z
	goto ax
Z:
	ah = ag - 1
	ai = af
	goto ab
C:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+2)))
	if uint32(d) <= uint32(b9) {
		r = bb
		s = l3
		goto f
	}
	goto D
E:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	if uint32(d) <= uint32(ca) {
		r = bc
		s = aQ
		goto f
	}
	goto F
G:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+14)))
	if uint32(d) <= uint32(cb) {
		r = bd
		s = aP
		goto f
	}
	goto H
I:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+20)))
	if uint32(d) <= uint32(cc) {
		r = be
		s = aO
		goto f
	}
	goto J
K:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+26)))
	if uint32(d) <= uint32(cd) {
		r = bf
		s = aN
		goto f
	}
	goto L
M:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+32)))
	if uint32(d) <= uint32(ce) {
		r = bg
		s = aM
		goto f
	}
	goto N
O:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+38)))
	if uint32(d) <= uint32(cf) {
		r = bh
		s = aL
		goto f
	}
	goto P
S:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bn = 1
	bo = g - bm - 16
	bp = int32(uint32(bo) >> (uint(bn) % 32))
	if uint32(an) < uint32(bp) {
		goto ay
	}
	bq = an
az:
	br = bq + bo
	ao = Fn9507(m, bm, bn, br, 17)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	if ao == 0 {
		v = e
		w = g
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ao
	bs = 16
	bt = ao + bs
	J = bt + (e - cj) - bs
	bu = bt + br
	goto T
ay:
	bq = bp
	goto az
s:
	bz = by
	goto t
y:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bF = 1
	bG = g - bE - 16
	bH = int32(uint32(bG) >> (uint(bF) % 32))
	if uint32(at) < uint32(bH) {
		goto aA
	}
	bI = at
aB:
	bJ = bI + bG
	au = Fn9507(m, bE, bF, bJ, 17)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	if au == 0 {
		v = e
		w = g
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = au
	bK = 16
	bL = au + bK
	G = bL + (e - cq) - bK
	bM = bL + bJ
	goto z
aA:
	bI = bH
	goto aB
w:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bQ = 1
	bR = g - bP - 16
	bS = int32(uint32(bR) >> (uint(bQ) % 32))
	if uint32(aw) < uint32(bS) {
		goto aC
	}
	bT = aw
aD:
	bU = bT + bR
	ax = Fn9507(m, bP, bQ, bU, 17)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	if ax == 0 {
		v = e
		w = g
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ax
	bV = 16
	bW = ax + bV
	z = bW + (e - cv) - bV
	bX = bW + bU
	goto x
aC:
	bT = bS
	goto aD
}
func Fn4873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, bb, b, ae, bc, bd, be, af, bf, bg, l, v, ag, ah, bh, bi int32
	var ai, bj, bk, w, aj, ak, N, al, am, bl, bm, O, bn, bo, bp, an int32
	var P, d, c, bq, f, br, ao, bs, g, bt, Q, bu, R, bv, bw, bx int32
	var ap, by, aq, bz, ar, bA, as, bB, at, bC, au, bD, av, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, p, q, r, S, aw, T, ax int32
	var D, ay, U, az, E, aA, V, aB, F, aC, j, i, k, x, bQ, G int32
	var H, W, X, aD, Y, aE, aF, Z, y, z, A, s, t, u, I, J int32
	var aG, aH, aa, aI, aJ, aK, B, K, bR, bS, aL, aM, bT, bU, bV, aN int32
	var bW, bX, bY, aO, bZ, b0, aP, ab, aQ, L, b1, b2, b3, b4, h, aR int32
	var n, o, b5, b6, b7, b8, b9, ca, cb, aS, aT, aU, cc, cd, ce, aV int32
	var cf, cg, ch, ci, cj, ck, cl, aW, aX, cm, cn, co, aY, cp, cq, cr int32
	var aZ, cs, C, ct, cu, cv, a0, cw, cx, a1, cy, cz, cA, a2, cB, cC int32
	var cD, cE, cF, cG, cH, cI, a3, cJ, cK, cL, a4, cM, cN, a5, cO, a6 int32
	var cP, cQ, a7, a8, cR, cS, cT, cU, cV, cW, ac, a9, cX, cY, cZ, c0 int32
	var ba, e int32
	_, _, _, _, _, _, _, _, _ = bj, bn, bW, cf, cp, cB, cM, cP, cZ
	ad = 0
	bb = m.G0
	b = bb - 1136
	m.G0 = b
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	if ae&16 != 0 {
		e = ad
		goto a
	}
	if ae&4 != 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn4892(m, be, af+16, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	base.MemoryFill(m, b+624, int32(0), int32(512))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 101 <= uint32(v) {
		goto m
	}
	if v == 0 {
		goto f
	}
	base.MemoryCopy(m, b+624, l+16, v)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 808464432
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 7
	c = 48
	bq = P&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+730)) = uint8(bq)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = f&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+758)) = uint8(br)
	ao = 30
	bs = int32(uint32(f)>>(uint(ao)%32)) | c
	*(*uint8)(unsafe.Add(a, uint32(b)+748)) = uint8(bs)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = g&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+770)) = uint8(bt)
	Q = 3
	bu = int32(uint32(P)>>(uint(Q)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+729)) = uint8(bu)
	R = 6
	bv = int32(uint32(P)>>(uint(R)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+728)) = uint8(bv)
	bw = int32(uint32(f)>>(uint(Q)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+757)) = uint8(bw)
	bx = int32(uint32(f)>>(uint(R)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+756)) = uint8(bx)
	ap = 9
	by = int32(uint32(f)>>(uint(ap)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+755)) = uint8(by)
	aq = 12
	bz = int32(uint32(f)>>(uint(aq)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+754)) = uint8(bz)
	ar = 15
	bA = int32(uint32(f)>>(uint(ar)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+753)) = uint8(bA)
	as = 18
	bB = int32(uint32(f)>>(uint(as)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+752)) = uint8(bB)
	at = 21
	bC = int32(uint32(f)>>(uint(at)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+751)) = uint8(bC)
	au = 24
	bD = int32(uint32(f)>>(uint(au)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+750)) = uint8(bD)
	av = 27
	bE = int32(uint32(f)>>(uint(av)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+749)) = uint8(bE)
	bF = int32(uint32(g)>>(uint(R)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+768)) = uint8(bF)
	bG = int32(uint32(g)>>(uint(Q)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+769)) = uint8(bG)
	bH = int32(uint32(g)>>(uint(ap)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+767)) = uint8(bH)
	bI = int32(uint32(g)>>(uint(aq)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+766)) = uint8(bI)
	bJ = int32(uint32(g)>>(uint(ar)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+765)) = uint8(bJ)
	bK = int32(uint32(g)>>(uint(as)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+764)) = uint8(bK)
	bL = int32(uint32(g)>>(uint(at)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+763)) = uint8(bL)
	bM = int32(uint32(g)>>(uint(au)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+762)) = uint8(bM)
	bN = int32(uint32(g)>>(uint(av)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+761)) = uint8(bN)
	bO = int32(uint32(g)>>(uint(ao)%32)) | c
	*(*uint8)(unsafe.Add(a, uint32(b)+760)) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	*(*uint8)(unsafe.Add(a, uint32(b)+780)) = uint8(bP)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if p == 0 {
		goto i
	}
	q = b + 781
	r = p + 16
	S = 99
	if (q^r)&3 != 0 {
		goto n
	}
	if r&3 == 0 {
		goto o
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aw)
	if aw == 0 {
		goto p
	}
	T = b + 782
	ax = 98
	D = p + 17
	if D&3 == 0 {
		j = T
		i = D
		k = ax
		x = 1
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ay)
	if ay == 0 {
		s = T
		t = D
		u = ax
		goto c
	}
	U = b + 783
	az = 97
	E = p + 18
	if E&3 == 0 {
		j = U
		i = E
		k = az
		x = 1
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aA)
	if aA == 0 {
		s = U
		t = E
		u = az
		goto c
	}
	V = b + 784
	aB = 96
	F = p + 19
	if F&3 == 0 {
		j = V
		i = F
		k = aB
		x = 1
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aC)
	if aC == 0 {
		s = V
		t = F
		u = aB
		goto c
	}
	j = b + 785
	i = p + 20
	k = 95
	x = 1
d:
	if x == 0 {
		B = j
		K = i
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bQ == 0 {
		y = j
		z = i
		A = k
		goto h
	}
	if uint32(k) < 4 {
		y = j
		z = i
		A = k
		goto h
	}
	G = j
	H = i
	W = k
q:
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	aD = -2139062144
	if (16843008-X|X)&aD != aD {
		s = G
		t = H
		u = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X
	Y = 4
	aE = G + Y
	aF = H + Y
	Z = W - Y
	if 3 < uint32(Z) {
		G = aE
		H = aF
		W = Z
		goto q
	}
	y = aE
	z = aF
	A = Z
h:
	if A == 0 {
		B = y
		K = z
		goto g
	}
	s = y
	t = z
	u = A
c:
	I = s
	J = t
	aG = u
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aH)
	if aH == 0 {
		B = I
		K = J
		goto g
	}
	aa = 1
	aI = I + aa
	aJ = J + aa
	aK = aG - aa
	if aK != 0 {
		I = aI
		J = aJ
		aG = aK
		goto r
	}
	B = aI
	K = aJ
g:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bR)
	bS = Fn28022(m, K)
	a = m.M
	if uint32(bS+(B-q)) < 100 {
		goto i
	}
	aL = 2
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aM == 0 {
		e = aL
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aN = 16
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV + aN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU + aN
	bW = Fn11852(m, aM, 4096, 8494574, b+96)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	e = aL
a:
	m.G0 = b + 1136
	return e
l:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bc != 0 {
		e = ad
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = base.B2i32(bd == 0)
	goto a
b:
	return 0
m:
	if 257 <= uint32(v) {
		goto s
	}
	w = v
t:
	aj = w + l
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj-85))))
	if ak == 0 {
		goto u
	}
	if ak != 47 {
		goto v
	}
	N = w - 101
	if N < 156 {
		goto w
	}
u:
	al = 2
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if am == 0 {
		e = al
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm + O
	bn = Fn11852(m, am, 4096, 8494925, b+O)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	e = al
	goto a
s:
	ag = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah == 0 {
		e = ag
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + ai
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + ai
	bj = Fn11852(m, ah, 4096, 8494925, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	e = ag
	goto a
w:
	if N != 0 {
		goto x
	}
y:
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	an = bp - w + 100
	if an == 0 {
		goto f
	}
	base.MemoryCopy(m, b+624, aj-84, an)
	goto f
v:
	w = w + 1
	goto t
x:
	base.MemoryCopy(m, b+969, l+16, N)
	goto y
i:
	bY = 12336
	*(*uint16)(unsafe.Add(a, uint32(b)+887)) = uint16(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+772)) = 2314885530818453536
	aO = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(b)+885)) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+881)) = b0
	aP = b + 772
	ab = aO
	aQ = aO
z:
	L = b + 624 + ab
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	h = aQ + b1 + b2 + b3 + b4
	aR = ab + 4
	if aR != 512 {
		ab = aR
		aQ = h
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	n = 7
	o = 48
	b5 = h&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+778)) = uint8(b5)
	b6 = int32(uint32(h)>>3)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+777)) = uint8(b6)
	b7 = int32(uint32(h)>>6)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+776)) = uint8(b7)
	b8 = int32(uint32(h)>>9)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+775)) = uint8(b8)
	b9 = int32(uint32(h)>>12)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+774)) = uint8(b9)
	ca = int32(uint32(h)>>15)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+773)) = uint8(ca)
	cb = int32(uint32(h)>>18)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+772)) = uint8(cb)
	if 2097152 <= uint32(h) {
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = Fn9245(m, cj, b+624, 512)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	if ck != 512 {
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)+104))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cs != 0 {
		goto C
	}
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a8 == 0 {
		goto E
	}
	switch a7 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
E:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	cW = cV & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(cW)
	if a7 != 2 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+180))
	if ac == cX {
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a9)+184))
	if ac == cY {
		goto e
	}
	if a8 == 0 {
		goto H
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aZ
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ba
	e = ba
	goto a
n:
	y = q
	z = r
	A = S
	goto h
o:
	j = q
	i = r
	k = S
	x = 1
	goto d
p:
	s = q
	t = r
	u = S
	goto c
A:
	aS = 926365495
	*(*int32)(unsafe.Add(a, uint32(aP)+3)) = aS
	*(*int32)(unsafe.Add(a, uint32(aP))) = aS
	aT = 2
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aU == 0 {
		e = aT
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce + aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd + aV
	cf = Fn11852(m, aU, 4096, 8495010, b+80)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	e = aT
	goto a
B:
	aW = 2
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aX == 0 {
		e = aW
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co + aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn + aY
	cp = Fn11852(m, aX, 4096, 8684827, b - -64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	e = aW
	goto a
C:
	C = 2
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cu = Fn4887(m, l0, ct, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	if cu == -1 {
		e = C
		goto a
	}
	a0 = 0
	cw = Fn4878(m, l0, a0, a0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	if cw == -1 {
		goto I
	}
	cD = Fn4876(m, l0, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = Fn9258(m, cD, cF, cG, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if cH != 0 {
		goto J
	}
	a5 = b + 112
	base.MemoryFill(m, a5, int32(0), int32(512))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = Fn9245(m, cO, a5, (a6+511)&-512-a6)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	goto D
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a1 == 0 {
		e = C
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a2 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA + a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz + a2
	cB = Fn11852(m, a1, 4096, 8926506, b+32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	e = C
	goto a
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a3 == 0 {
		e = C
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL + a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK + a4
	cM = Fn11852(m, a3, 4096, 8684908, b+48)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	e = C
	goto a
k:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	cU = cT & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(cU)
	goto e
G:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(cS)
	goto k
F:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(cR)
	goto k
H:
	cZ = Fn9235(m, ac, 3)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn8613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var l, d, b, B, C, ak, al, am, D, an, ao, ap, t, n, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, E, aA, F, o, aB, p, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, q, u, aK, G, aL, aM, aN, aO, aP, aQ int32
	var v, w, aR, H, I, aS, aT, J, aU, K, aV, aW, aX, g, x, aY int32
	var aZ, L, a0, a1, a2, a3, a4, a5, a6, a7, N, a8, O, a9, P, Q int32
	var ba, bb, j, bc, bd, be, bf, R, S, bg, bh, T, bi, bj, bk, bl int32
	var bm, bn, U, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, V, by, bz int32
	var bA, bB, bC, bD, W, bE, bF, bG, X, bH, bI, bJ, Y, bK, bL, bM int32
	var Z, bN, bO, bP, bQ, bR, bS, bT, aa, c, ab, y, ac, e, ad, z int32
	var ae, bU, A, bV, af, bW, h, i, bX, bY, bZ, ag, b0, b1, ah, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, k, ai, r, cc, s, cd, aj int32
	var f int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	_, _, _, _, _, _ = as, aF, aP, bg, bw, b0
	l = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(l)
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+556))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.T0[al].(func(*base.Module, int32))(m, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	an = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	m.T0[ao].(func(*base.Module, int32))(m, D)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l0 + 692
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1073741824
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+144))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, l0, 210, d+-12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	v = l
	w = l
g:
	if t != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 9
	H = 8438768
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	I = H
u:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aS == 0 {
		goto v
	}
w:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aT == 0 {
		goto x
	}
y:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if J != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9357320
	K = l7
B:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+252))
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, d+-12, l0, d+-24, l6, l5, d+-1, d+-2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+228))
	L = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l0, K)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+232))
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, d+-12, l2, l3, l4, L)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 1 {
		goto C
	}
	h = g
	i = base.B2i32(g == 0)
c:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+520))
	if bY == 0 {
		goto D
	}
E:
	if i == 0 {
		goto F
	}
G:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+148))
	m.T0[ca].(func(*base.Module, int32))(m, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	k = 1
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if ai != k {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	if r == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if cc == 51 {
		goto d
	}
	co = *(*int64)(unsafe.Add(a, uint32(r)+416))
	*(*int64)(unsafe.Add(a, uint32(r)+416)) = co + 1
d:
	if ai == 0 {
		f = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if s == 0 {
		f = k
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if cd == 51 {
		f = k
		goto b
	}
	cp = *(*int64)(unsafe.Add(a, uint32(s)+416))
	*(*int64)(unsafe.Add(a, uint32(s)+416)) = cp + 1
	f = k
b:
	m.G0 = b - -64
	return f
a:
	return 0
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = m.T0[az].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if uint32(E) <= 5 {
		goto H
	}
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+148))
	m.T0[aI].(func(*base.Module, int32))(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(B)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if u == 1 {
		goto J
	}
K:
	G = base.B2i32(uint32(E) < 6)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if aL != 1 {
		v = u
		w = G
		goto g
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+5)) = uint8(aM)
	v = u
	w = G
	goto g
H:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if F != 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[23]))
	if o == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB == 58 {
		goto e
	}
	ce = *(*int64)(unsafe.Add(a, uint32(o)+472))
	*(*int64)(unsafe.Add(a, uint32(o)+472)) = ce + 1
e:
	if F == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if p == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if aC == 58 {
		goto f
	}
	cf = *(*int64)(unsafe.Add(a, uint32(p)+472))
	*(*int64)(unsafe.Add(a, uint32(p)+472)) = cf + 1
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+180))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto I
J:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(aK)
	goto K
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR != 0 {
		I = t
		goto u
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9357320
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9357320
	goto y
L:
	K = l7 | 8
	goto B
z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aU != 0 {
		goto L
	}
	goto A
h:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj == 54 {
		goto i
	}
	cq = *(*int64)(unsafe.Add(a, uint32(e)+440))
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = cq + 1
	if aj != 56 {
		goto i
	}
	f = 0
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bN = *(*int32)(unsafe.Add(a, uint32(Z)+556))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.T0[bO].(func(*base.Module, int32))(m, Z)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 6915
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 6916
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 6917
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6918
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+224))
	bS = m.T0[bR].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 1 {
		h = j
		i = 1
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	c = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = 0
	y = aa & base.B2i32(c != ab)
	if y == ab {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac != 50 {
		goto M
	}
N:
	ci = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = ci + 1
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	ad = 0
	z = aa & base.B2i32(e != ad)
	if z == ad {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae != 50 {
		goto O
	}
P:
	ck = *(*int64)(unsafe.Add(a, uint32(e)+448))
	*(*int64)(unsafe.Add(a, uint32(e)+448)) = ck + 1
l:
	if w == 0 {
		goto m
	}
	if y == 0 {
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU == 53 {
		goto m
	}
	cl = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = cl + 1
m:
	A = 0
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if bV == A {
		f = A
		goto b
	}
	if y == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af != 54 {
		goto R
	}
S:
	cn = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = cn + 1
n:
	if z == 0 {
		f = A
		goto b
	}
	goto h
o:
	h = j
	i = 1
	goto c
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.T0[a6].(func(*base.Module, int32, int32))(m, n, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if v != 0 {
		goto T
	}
U:
	O = 1
	a9 = int32(uint32(L)>>5) & O
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(a9)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q != 0 {
		goto V
	}
W:
	j = 0
	if g == j {
		h = j
		i = O
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, _consts[24]))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, g, x, P&1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	Fn9443(m, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l5
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	if S != 0 {
		goto p
	}
	if R&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	bg = Fn11852(m, d+-12, 0, 9066531, d+-32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		goto X
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bo = *(*int32)(unsafe.Add(a, uint32(U)+556))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.T0[bp].(func(*base.Module, int32, int32, int32, int32))(m, U, 2008, 9210829, 8397365)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto o
T:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(a8)
	goto U
V:
	ba = *(*int32)(unsafe.Add(a, _consts[25]))
	m.T0[ba].(func(*base.Module, int32, int32))(m, Q, P&1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto W
p:
	if S != 0 {
		goto Y
	}
	if R&1 != 0 {
		goto Z
	}
	X = 0
	Fn8929(m, X, 2, 9289299, X)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
q:
	bI = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bI != 0 {
		goto aa
	}
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+556))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m.T0[bL].(func(*base.Module, int32, int32, int32, int32))(m, Y, 2008, 9210829, 8397365)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	h = j
	i = 1
	goto c
X:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, T, bi)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bk
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9443(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto j
Y:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	bs = *(*int32)(unsafe.Add(a, _consts[26]))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, 8484669, br)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bt
	goto q
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = Fn11852(m, d+-12, 0, 8817139, d+-48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V != 0 {
		goto ac
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bE = *(*int32)(unsafe.Add(a, uint32(W)+556))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.T0[bF].(func(*base.Module, int32, int32, int32, int32))(m, W, 2008, 9210829, 8397365)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto o
ac:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	bz = *(*int32)(unsafe.Add(a, _consts[26]))
	bA = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, V, by)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bA
	bC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9443(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto q
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bJ != 0 {
		goto j
	}
	goto ab
M:
	ch = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = ch + 1
	if ac == 55 {
		goto k
	}
	goto N
O:
	cj = *(*int64)(unsafe.Add(a, uint32(e)+408))
	*(*int64)(unsafe.Add(a, uint32(e)+408)) = cj + 1
	if ae == 55 {
		goto l
	}
	goto P
Q:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if z&bW != 0 {
		goto h
	}
	f = 0
	goto b
R:
	cm = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = cm + 1
	if af == 56 {
		goto n
	}
	goto S
D:
	if i != 0 {
		goto ad
	}
	ag = h
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	b0 = Fn11852(m, d+-12, 0, 8569154, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+556))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	m.T0[b4].(func(*base.Module, int32, int32, int32, int32))(m, ah, 2002, 9210829, b2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9443(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto E
ad:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = bZ
	goto ae
F:
	Fn9443(m, h)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto G
i:
	cr = *(*int64)(unsafe.Add(a, uint32(e)+456))
	*(*int64)(unsafe.Add(a, uint32(e)+456)) = cr + 1
	f = 0
	goto b
}
func Fn9336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, al, F, q, S, f, am, an, ao, T, k, by, ap, aq, ar int32
	var w, G, b, H, U, g, as, at, au, V, l, bz, av, aw, ax, I int32
	var W, J, X, ay, az, Y, r, bA, aA, s, aB, Z, bB, aC, aD, x int32
	var bC, aE, bD, aF, y, bE, aG, aH, aI, aJ, z, aa, d, ab, e, ac int32
	var bF, ad, bG, aK, aL, K, bH, aM, aN, t, bI, A, aO, L, aP, bJ int32
	var aQ, ae, N, aR, aS, bK, aT, aU, aV, bL, aW, af, aX, aY, ag, B int32
	var bM, aZ, n, a0, bN, a1, a2, O, a3, bO, ah, a4, a5, a6, o, bP int32
	var a7, bQ, a8, a9, ai, C, bR, ba, h, bb, bS, bc, bd, be, D, bT int32
	var bf, bU, bg, P, bh, aj, E, bV, bi, i, bj, bW, bk, bl, u, bX int32
	var bm, bn, bo, bY, bp, bZ, bq, br, bs, ak, b0, bt, bu, b1, p, bv int32
	var bw, Q, b2, R, v, b3, b4, bx, b5 int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	al = int32(uint32(c+31) >> 3)
	F = (al + 4) & 1073741816
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(F) <= uint32(S-f) {
		goto l
	}
	an = F + 16
	ao = S - q
	if uint32(ao) < uint32(an) {
		goto m
	}
	T = ao
n:
	k = Fn9490(m, T)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ap = k + T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ap
	aq = k + 16
	ar = aq + F
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	w = k
	G = ap
	b = aq
	H = ar
o:
	U = c << 2
	g = (U + 4) & -8
	if uint32(g) <= uint32(G-H) {
		goto p
	}
	at = g + 16
	au = G - w
	if uint32(au) < uint32(at) {
		goto q
	}
	V = au
r:
	l = Fn9490(m, V)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	av = V + l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = av
	aw = l + 16
	ax = aw + g
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	I = l
	W = av
	J = ax
	X = aw
s:
	if uint32(g) <= uint32(W-J) {
		goto t
	}
	ay = g + 16
	az = W - I
	if uint32(az) < uint32(ay) {
		goto u
	}
	Y = az
v:
	r = Fn9490(m, Y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + Y
	aA = r + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + g
	s = aA
w:
	if U != 0 {
		goto x
	}
y:
	aB = al & 536870908
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aC = 28
	aD = Z + bB*aC - aC
	if uint32(Z) <= uint32(aD) {
		goto z
	}
A:
	if aB != 0 {
		goto B
	}
C:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = 28
	aH = y + bE*aG
	aI = aH - aG
	if uint32(y) <= uint32(aI) {
		goto D
	}
	bw = 0
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(Q) < uint32(f) {
		goto F
	}
e:
	R = Q
f:
	v = *(*int32)(unsafe.Add(a, uint32(R)+8))
	Fn9443(m, R)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(f) <= uint32(v) {
		R = v
		goto f
	}
	if uint32(b4) < uint32(f) {
		R = v
		goto f
	}
	bx = v
G:
	*(*int32)(unsafe.Add(a, uint32(bx))) = f
	b5 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bw + base.B2i32(b5 != -1)
	return
l:
	am = F + f
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	w = q
	G = S
	b = f
	H = am
	goto o
m:
	T = an
	goto n
c:
	return
p:
	as = g + H
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	I = w
	W = G
	J = as
	X = H
	goto s
q:
	V = at
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(I))) = g + J
	s = J
	goto w
u:
	Y = ay
	goto v
x:
	base.MemoryFill(m, s, int32(255), U)
	goto y
z:
	x = aD
H:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x+27))))
	if bC&6 != 0 {
		goto I
	}
J:
	aF = x - 28
	if uint32(Z) <= uint32(aF) {
		x = aF
		goto H
	}
	goto A
I:
	aE = 12
	bD = *(*int32)(unsafe.Add(a, uint32(x+aE)))
	*(*int32)(unsafe.Add(a, uint32(X+(int32(uint32(bD)>>4)-j)<<2-aE))) = x
	goto J
B:
	base.MemoryFill(m, b, int32(0), aB)
	goto C
D:
	aJ = -3 - j
	aa = aI
	ab = aH
	ac = -1
	z = aa
	d = ab
	e = ac
K:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	if bF&6 == 0 {
		o = e
		goto d
	}
	ad = d - 24
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	aK = 4
	aL = int32(uint32(bG)>>(uint(aK)%32)) + aJ
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d-aK))))
	if K == 56 {
		goto L
	}
	aU = s + aL<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == -1 {
		goto M
	}
	a5 = aV
	a6 = e
N:
	*(*int32)(unsafe.Add(a, uint32(ad))) = (a5+j)<<4 + 48
	o = a6
d:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	if bP&6 != 0 {
		goto O
	}
	D = o
P:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if bT&6 == 0 {
		p = D
		goto b
	}
	bf = d - 16
	bU = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = (int32(uint32(bU)>>4) + aJ) << 2
	P = s + bg
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if bh == -1 {
		goto Q
	}
	bl = bh
	u = D
R:
	*(*int32)(unsafe.Add(a, uint32(bf))) = (bl+j)<<4 + 48
	bX = *(*int32)(unsafe.Add(a, uint32(bg+X)))
	if bX != z {
		p = u
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if bm == 162 {
		p = u
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	bo = b + int32(uint32(bn)>>3)&536870908
	bY = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bY & base.I32_rotl(int32(-2), bn)
	if bm != 54 {
		p = u
		goto b
	}
	bp = 12
	bZ = *(*int32)(unsafe.Add(a, uint32(d-bp)))
	bq = bZ<<2 + bp
	if uint32(bq) < 32 {
		p = u
		goto b
	}
	br = int32(uint32(bq) >> 4)
S:
	bs = 1
	ak = br - bs
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	bt = ak + b0
	bu = b + int32(uint32(bt)>>3)&536870908
	b1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = b1 & base.I32_rotl(int32(-2), bt)
	if uint32(bs) < uint32(ak) {
		br = ak
		goto S
	}
	p = u
b:
	bv = z - 28
	if uint32(y) <= uint32(bv) {
		aa = bv
		ab = z
		ac = p
		z = aa
		d = ab
		e = ac
		goto K
	}
	bw = p + 1
	goto E
L:
	bH = *(*int32)(unsafe.Add(a, uint32(d-12)))
	aM = bH<<2 + 16
	aN = int32(uint32(aM) >> 4)
	if e < 0 {
		A = e
		goto g
	}
	t = e
T:
	bI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>3)&536870908)))
	if int32(uint32(bI)>>(uint(t)%32))&1 != 0 {
		goto U
	}
	if 0 < t {
		t = t - 1
		goto T
	}
	A = -1
g:
	aO = 1
	L = A + aO
	*(*int32)(unsafe.Add(a, uint32(s+aL<<2))) = L
	aP = b + int32(uint32(L)>>3)&536870908
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = int32(int64(bJ) | int64(aO<<(uint(L)%32)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = (L+j)<<4 + 48
	aQ = aN + A
	if aQ < e {
		goto V
	}
	ae = aQ
W:
	if uint32(aM) < 32 {
		o = ae
		goto d
	}
	N = aN
X:
	aR = N + A
	aS = b + int32(uint32(aR)>>3)&536870908
	bK = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = int32(int64(bK) | int64(aT<<(uint(aR)%32)))
	if 2 < N {
		N = N - aT
		goto X
	}
	o = ae
	goto d
U:
	A = t
	goto g
V:
	ae = e
	goto W
M:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if bL&128 == 0 {
		goto a
	}
	switch K - 62 {
	case 0, 8:
		goto h
	case 1, 2, 3, 4, 5, 6, 7:
		goto a
	default:
	}
	switch K - 111 {
	case 0, 16:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto a
	default:
	}
	if K != 161 {
		goto a
	}
h:
	aW = z - 28
	if uint32(aW) < uint32(y) {
		goto a
	}
	af = aW
Y:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(af+24))))
	switch aX - 124 {
	case 0, 3, 35:
		goto Z
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37:
		goto a
	case 38:
		goto aa
	default:
	}
	if aX != 70 {
		goto a
	}
Z:
	aY = af - 28
	if uint32(y) <= uint32(aY) {
		af = aY
		goto Y
	}
a:
	ag = 0
	if c == ag {
		n = ag
		goto i
	}
	B = ag
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>3)&536870908)))
	if int32(uint32(bM)>>(uint(B)%32))&1 == 0 {
		n = B
		goto i
	}
	aZ = B + 1
	if c != aZ {
		B = aZ
		goto ab
	}
	n = c
i:
	a0 = b + int32(uint32(n)>>3)&536870908
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(int64(bN) | int64(int32(1)<<(uint(n)%32)))
	if e < n {
		goto ac
	}
	a1 = e
ad:
	ah = n
	a4 = a1
ae:
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	a5 = ah
	a6 = a4
	goto N
aa:
	a2 = 1
	O = e + a2
	a3 = b + int32(uint32(O)>>3)&536870908
	bO = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = int32(int64(bO) | int64(a2<<(uint(O)%32)))
	ah = O
	a4 = O
	goto ae
ac:
	a1 = n
	goto ad
O:
	a7 = d - 20
	bQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = s + (int32(uint32(bQ)>>4)-j)<<2 - 12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == -1 {
		goto af
	}
	bd = a9
	be = o
ag:
	*(*int32)(unsafe.Add(a, uint32(a7))) = (bd+j)<<4 + 48
	D = be
	goto P
af:
	ai = 0
	if c == ai {
		h = ai
		goto j
	}
	C = ai
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>3)&536870908)))
	if int32(uint32(bR)>>(uint(C)%32))&1 == 0 {
		h = C
		goto j
	}
	ba = C + 1
	if c != ba {
		C = ba
		goto ah
	}
	h = c
j:
	bb = b + int32(uint32(h)>>3)&536870908
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = int32(int64(bS) | int64(int32(1)<<(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = h
	if o < h {
		goto ai
	}
	bc = o
aj:
	bd = h
	be = bc
	goto ag
ai:
	bc = h
	goto aj
Q:
	aj = 0
	if c == aj {
		i = aj
		goto k
	}
	E = aj
ak:
	bV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>3)&536870908)))
	if int32(uint32(bV)>>(uint(E)%32))&1 == 0 {
		i = E
		goto k
	}
	bi = E + 1
	if c != bi {
		E = bi
		goto ak
	}
	i = c
k:
	bj = b + int32(uint32(i)>>3)&536870908
	bW = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = int32(int64(bW) | int64(int32(1)<<(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	if D < i {
		goto al
	}
	bk = D
am:
	bl = i
	u = bk
	goto R
al:
	bk = i
	goto am
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(f) <= uint32(b2) {
		bx = Q
		goto G
	}
	goto e
	goto e
}
func Fn9491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bb, bc, b, bd, be, bf, bg, af, bh, bi, bj, bk, d, bl, ag, f int32
	var s, ah, t, u, ai, g, bm, E, aj, F, ak, al, bn, G, am, an int32
	var ao, ap, v, H, bo, aq, bp, I, ar, as, bq, J, w, at, K, au int32
	var av, br, L, aw, ax, ay, x, N, bs, az, bt, O, aA, aB, bu, e int32
	var aC, y, aD, l, bv, P, aE, bw, n, z, aF, bx, aG, aH, o, Q int32
	var A, aI, aJ, by, aK, aL, aM, bz, R, aN, bA, B, S, k, aO, i int32
	var j, T, bB, aP, U, C, bC, V, aQ, bD, aR, bE, aS, bF, W, aT int32
	var bG, X, bH, aU, aV, aW, aX, p, Y, D, aY, aZ, bI, a0, a1, Z int32
	var aa, ab, a2, bJ, bK, bL, bM, bN, bO, h, a3, bP, bQ, ac, bR, ad int32
	var a4, q, a5, bS, a6, a7, bT, ae, bU, a8, r, a9, bV, ba, bW, c int32
	var bX int32
	bb = m.G0
	m.G0 = bb - 32
	bc = m.G0
	if bc < 0 {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd != 0 {
		goto k
	}
	af = l0 & 2097151
	if af == 0 {
		goto l
	}
	d = l0 & -2097152
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == bl {
		goto m
	}
	Fn9440(m, 8904480)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G0
	m.G0 = bX + 32
	return c
k:
	be = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		c = bf
		goto b
	}
a:
	return 0
l:
	if l0 == 0 {
		goto n
	}
	bj = Fn9457(m, b, l0, l1, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = bj
	goto b
n:
	bh = Fn9451(m, b, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = bh
	goto b
e:
	if f != 0 {
		goto o
	}
p:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU - g
	a8 = ao + u<<2
	r = *(*int32)(unsafe.Add(a, uint32(a8)))
	if r != l0 {
		goto q
	}
	Fn9440(m, 9239617)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if g != 0 {
		goto r
	}
s:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = bR - g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	a4 = ax + u<<2
	q = *(*int32)(unsafe.Add(a, uint32(a4)))
	if q != l0 {
		goto t
	}
	Fn9440(m, 9239617)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(h) < uint32(l1) {
		goto u
	}
	a3 = l1
v:
	bP = Fn9458(m, b, l0, f, a3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c = bP
	goto b
w:
	Fn9440(m, 8904480)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn9440(m, 8904480)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn9440(m, 8904480)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn9440(m, 8904480)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = 8
	if uint32(l1) <= uint32(ag) {
		goto A
	}
	f = l1
B:
	s = int32(uint32(af) >> 12)
	ah = d | s<<2
	t = *(*int32)(unsafe.Add(a, uint32(ah)+432))
	if t < 0 {
		goto C
	}
	if uint32(t) <= 1073741823 {
		goto x
	}
	if l0&4095 != 0 {
		goto w
	}
	e = t << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto c
	}
	aC = f + 4095
	y = aC & 4190208
	if y == e {
		goto d
	}
	aD = ah + 432
	l = int32(uint32(aC) >> 12)
	if uint32(y) < uint32(e) {
		goto D
	}
	S = s + l
	if 512 < uint32(S) {
		h = e
		goto c
	}
	k = d + 368
	aO = int32(uint32(e) >> 12)
	i = aO + s
	j = int32(uint32(i) >> 5)
	T = l - aO
	if T == 1 {
		goto E
	}
	aP = i & 31
	U = S - 1
	C = int32(uint32(U) >> 5)
	if C != j {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	W = -1
	aT = bF & (W << (uint(aP) % 32) & int32(uint32(W)>>(uint(U^W)%32)))
G:
	if aT != 0 {
		h = e
		goto c
	}
H:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = bG + (y - e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bH - T
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(X) < uint32(aU) {
		goto I
	}
	aV = X
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	if T == 1 {
		goto K
	}
	aW = i & 31
	aX = 5
	p = int32(uint32(i) >> (uint(aX) % 32))
	Y = S - 1
	D = int32(uint32(Y) >> (uint(aX) % 32))
	if p != D {
		goto L
	}
	Z = -1
	aa = p
	ab = Z << (uint(aW) % 32) & int32(uint32(Z)>>(uint(Y^Z)%32))
g:
	a2 = k + aa<<2
	bJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bJ | ab
	*(*int32)(unsafe.Add(a, uint32(aD))) = l | 1073741824
d:
	c = l0
	goto b
A:
	f = ag
	goto B
C:
	u = t & 31
	ai = u << 2
	g = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[29])))
	if uint32(f) <= uint32(g) {
		goto M
	}
	if 3072 < uint32(l1) {
		h = g
		goto c
	}
	J = f - 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l1) <= 64 {
		goto N
	}
	at = base.I32_clz(J)
	K = int32(uint32(J)>>(uint(29-at)%32)) - at<<2 + 104
O:
	au = K << 2
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[29])))
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = av + br
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if uint32(L) < uint32(w) {
		goto P
	}
	aw = L
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	ax = b + 20
	ay = ax + au
	x = *(*int32)(unsafe.Add(a, uint32(ay)))
	if x != 0 {
		goto R
	}
	aB = Fn9452(m, b, K)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aB != 0 {
		ac = aB
		goto f
	}
	c = 0
	goto b
M:
	if u == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	if uint32(bm) < uint32(f) {
		goto d
	}
	E = f - 1
	if uint32(l1) <= 64 {
		goto S
	}
	aj = base.I32_clz(E)
	F = int32(uint32(E)>>(uint(29-aj)%32)) - aj<<2 + 104
T:
	ak = F << 2
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[29])))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = al + bn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(G) < uint32(am) {
		goto U
	}
	an = G
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	ao = b + 20
	ap = ao + ak
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	if v != 0 {
		goto W
	}
	as = Fn9452(m, b, F)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if as != 0 {
		ae = as
		goto e
	}
	c = 0
	goto b
S:
	F = int32(uint32(E) >> 3)
	goto T
U:
	an = am
	goto V
W:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	ae = v
	goto e
X:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = v + al - 4
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	I = bo ^ (bp ^ aq)
	ar = 8
	if H != int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(ar)%32))^base.I32_rotr(I, ar) {
		goto z
	}
	goto Y
N:
	K = int32(uint32(J) >> 3)
	goto O
P:
	aw = w
	goto Q
R:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(ay))) = N
	ac = x
	goto f
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = x + av - 4
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	O = bs ^ (bt ^ az)
	aA = 8
	if N != int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(aA)%32))^base.I32_rotr(O, aA) {
		goto y
	}
	goto aa
D:
	*(*int32)(unsafe.Add(a, uint32(aD))) = l | 1073741824
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = e - y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv - P
	aE = int32(uint32(P) >> 12)
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE + bw
	n = s + l
	z = d + 368
	if P == 4096 {
		goto ab
	}
	aG = n & 31
	aH = 5
	o = int32(uint32(n) >> (uint(aH) % 32))
	Q = n + aE - 1
	A = int32(uint32(Q) >> (uint(aH) % 32))
	if o != A {
		goto ac
	}
	aN = z + o<<2
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	B = -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA & (B<<(uint(aG)%32)&int32(uint32(B)>>(uint(Q^B)%32)) ^ B)
	c = l0
	goto b
ab:
	aF = z + int32(uint32(n)>>3)&262140
	bx = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bx & base.I32_rotl(int32(-2), n)
	c = l0
	goto b
ac:
	aI = o << 2
	aJ = z + aI
	by = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = by & int32(int64(aK<<(uint(aG)%32))^int64(aK))
	if o+1 == A {
		goto h
	}
	aL = (A + (o ^ -1)) << 2
	if aL == 0 {
		goto h
	}
	base.MemoryFill(m, d+aI+372, int32(0), aL)
h:
	aM = z + A<<2
	bz = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bz & (int32(uint32(R)>>(uint(Q^R)%32)) ^ R)
	c = l0
	goto b
E:
	bB = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if int32(uint32(bB)>>(uint(i)%32))&1 == 0 {
		goto H
	}
	h = e
	goto c
F:
	bC = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if int32(uint32(bC)>>(uint(aP)%32)) != 0 {
		h = e
		goto c
	}
	if C != j+1 {
		goto ad
	}
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(k+C<<2)))
	aS = -1
	aT = bE & int32(uint32(aS)>>(uint(U^aS)%32))
	goto G
ad:
	V = j<<2 + d + 372
	aQ = j - C + 1
af:
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if bD != 0 {
		h = e
		goto c
	}
	aR = aQ + 1
	if aR != 0 {
		V = V + 4
		aQ = aR
		goto af
	}
	goto ae
I:
	aV = aU
	goto J
K:
	aa = int32(uint32(i) >> 5)
	ab = int32(1) << (uint(i) % 32)
	goto g
L:
	aY = p << 2
	aZ = k + aY
	bI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = int32(int64(bI) | int64(int32(-1)<<(uint(aW)%32)))
	if p+1 == D {
		goto i
	}
	a0 = (D + (p ^ -1)) << 2
	if a0 == 0 {
		goto i
	}
	base.MemoryFill(m, d+aY+372, int32(255), a0)
i:
	a1 = -1
	aa = D
	ab = int32(uint32(a1) >> (uint(Y^a1) % 32))
	goto g
u:
	a3 = h
	goto v
r:
	base.MemoryCopy(m, ac, l0, g)
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	a5 = l0 + g - 4
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = 8
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS ^ (a5 ^ (int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(a6)%32)) ^ base.I32_rotr(q, a6)))
	if uint32(ad) < uint32(w) {
		goto ag
	}
	a7 = ad
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(a4))) = l0
	c = ac
	goto b
ag:
	a7 = w
	goto ah
o:
	base.MemoryCopy(m, ae, l0, f)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	a9 = l0 + g - 4
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = 8
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV ^ (a9 ^ (int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(ba)%32)) ^ base.I32_rotr(r, ba)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = l0
	c = ae
	goto b
}
func Fn9492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bd, be, b, bf, bg, bh, bi, ah, bj, bk, bl, bm, d, bn, ai, f int32
	var s, aj, t, u, ak, g, bo, E, al, F, am, an, bp, G, ao, ap int32
	var aq, ar, v, H, bq, as, br, I, at, au, bs, J, w, av, K, aw int32
	var ax, bt, L, ay, az, aA, x, N, bu, aB, bv, O, aC, aD, bw, e int32
	var aE, y, aF, l, bx, P, aG, by, n, z, aH, bz, aI, aJ, o, Q int32
	var A, aK, aL, bA, aM, aN, aO, bB, R, aP, bC, B, S, k, aQ, i int32
	var j, T, bD, aR, U, C, bE, V, aS, bF, aT, bG, aU, bH, W, aV int32
	var bI, X, bJ, aW, aX, aY, aZ, p, Y, D, a0, a1, bK, a2, a3, Z int32
	var aa, ab, a4, bL, bM, bN, bO, bP, bQ, h, a5, bR, bS, ac, ad, bT int32
	var ae, a6, q, a7, bU, a8, a9, bV, af, ag, bW, ba, r, bb, bX, bc int32
	var bY, c, bZ int32
	bd = m.G0
	m.G0 = bd - 32
	be = m.G0
	if be < 0 {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if bf != 0 {
		goto k
	}
	ah = l0 & 2097151
	if ah == 0 {
		goto l
	}
	d = l0 & -2097152
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == bn {
		goto m
	}
	Fn9440(m, 8904480)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bZ = m.G0
	m.G0 = bZ + 32
	return c
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		c = bh
		goto b
	}
a:
	return 0
l:
	if l0 == 0 {
		goto n
	}
	bl = Fn9457(m, b, l0, l1, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = bl
	goto b
n:
	bj = Fn9451(m, b, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = bj
	goto b
e:
	if uint32(f) < uint32(l2) {
		goto o
	}
	ag = l2
p:
	if ag != 0 {
		goto q
	}
r:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW - g
	ba = aq + u<<2
	r = *(*int32)(unsafe.Add(a, uint32(ba)))
	if r != l0 {
		goto s
	}
	Fn9440(m, 9239617)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if uint32(g) < uint32(l2) {
		goto t
	}
	ad = l2
u:
	if ad != 0 {
		goto v
	}
w:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = bT - g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a6 = az + u<<2
	q = *(*int32)(unsafe.Add(a, uint32(a6)))
	if q != l0 {
		goto x
	}
	Fn9440(m, 9239617)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(h) < uint32(l2) {
		goto y
	}
	a5 = l2
z:
	bR = Fn9458(m, b, l0, f, a5)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c = bR
	goto b
A:
	Fn9440(m, 8904480)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn9440(m, 8904480)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn9440(m, 8904480)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn9440(m, 8904480)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ai = 8
	if uint32(l1) <= uint32(ai) {
		goto E
	}
	f = l1
F:
	s = int32(uint32(ah) >> 12)
	aj = d | s<<2
	t = *(*int32)(unsafe.Add(a, uint32(aj)+432))
	if t < 0 {
		goto G
	}
	if uint32(t) <= 1073741823 {
		goto B
	}
	if l0&4095 != 0 {
		goto A
	}
	e = t << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto c
	}
	aE = f + 4095
	y = aE & 4190208
	if y == e {
		goto d
	}
	aF = aj + 432
	l = int32(uint32(aE) >> 12)
	if uint32(y) < uint32(e) {
		goto H
	}
	S = s + l
	if 512 < uint32(S) {
		h = e
		goto c
	}
	k = d + 368
	aQ = int32(uint32(e) >> 12)
	i = aQ + s
	j = int32(uint32(i) >> 5)
	T = l - aQ
	if T == 1 {
		goto I
	}
	aR = i & 31
	U = S - 1
	C = int32(uint32(U) >> 5)
	if C != j {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	W = -1
	aV = bH & (W << (uint(aR) % 32) & int32(uint32(W)>>(uint(U^W)%32)))
K:
	if aV != 0 {
		h = e
		goto c
	}
L:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = bI + (y - e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ - T
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(X) < uint32(aW) {
		goto M
	}
	aX = X
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	if T == 1 {
		goto O
	}
	aY = i & 31
	aZ = 5
	p = int32(uint32(i) >> (uint(aZ) % 32))
	Y = S - 1
	D = int32(uint32(Y) >> (uint(aZ) % 32))
	if p != D {
		goto P
	}
	Z = -1
	aa = p
	ab = Z << (uint(aY) % 32) & int32(uint32(Z)>>(uint(Y^Z)%32))
g:
	a4 = k + aa<<2
	bL = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bL | ab
	*(*int32)(unsafe.Add(a, uint32(aF))) = l | 1073741824
d:
	c = l0
	goto b
E:
	f = ai
	goto F
G:
	u = t & 31
	ak = u << 2
	g = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[29])))
	if uint32(f) <= uint32(g) {
		goto Q
	}
	if 3072 < uint32(l1) {
		h = g
		goto c
	}
	J = f - 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l1) <= 64 {
		goto R
	}
	av = base.I32_clz(J)
	K = int32(uint32(J)>>(uint(29-av)%32)) - av<<2 + 104
S:
	aw = K << 2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[29])))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = ax + bt
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if uint32(L) < uint32(w) {
		goto T
	}
	ay = L
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	az = b + 20
	aA = az + aw
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	if x != 0 {
		goto V
	}
	aD = Fn9452(m, b, K)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aD != 0 {
		ac = aD
		goto f
	}
	c = 0
	goto b
Q:
	if u == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[30])))
	if uint32(bo) < uint32(f) {
		goto d
	}
	E = f - 1
	if uint32(l1) <= 64 {
		goto W
	}
	al = base.I32_clz(E)
	F = int32(uint32(E)>>(uint(29-al)%32)) - al<<2 + 104
X:
	am = F << 2
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[29])))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = an + bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(G) < uint32(ao) {
		goto Y
	}
	ap = G
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	aq = b + 20
	ar = aq + am
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	if v != 0 {
		goto aa
	}
	au = Fn9452(m, b, F)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if au != 0 {
		af = au
		goto e
	}
	c = 0
	goto b
W:
	F = int32(uint32(E) >> 3)
	goto X
Y:
	ap = ao
	goto Z
aa:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(ar))) = H
	af = v
	goto e
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = v + an - 4
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	I = bq ^ (br ^ as)
	at = 8
	if H != int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(at)%32))^base.I32_rotr(I, at) {
		goto D
	}
	goto ac
R:
	K = int32(uint32(J) >> 3)
	goto S
T:
	ay = w
	goto U
V:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	ac = x
	goto f
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = x + ax - 4
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	O = bu ^ (bv ^ aB)
	aC = 8
	if N != int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(aC)%32))^base.I32_rotr(O, aC) {
		goto C
	}
	goto ae
H:
	*(*int32)(unsafe.Add(a, uint32(aF))) = l | 1073741824
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = e - y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx - P
	aG = int32(uint32(P) >> 12)
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG + by
	n = s + l
	z = d + 368
	if P == 4096 {
		goto af
	}
	aI = n & 31
	aJ = 5
	o = int32(uint32(n) >> (uint(aJ) % 32))
	Q = n + aG - 1
	A = int32(uint32(Q) >> (uint(aJ) % 32))
	if o != A {
		goto ag
	}
	aP = z + o<<2
	bC = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bC & (B<<(uint(aI)%32)&int32(uint32(B)>>(uint(Q^B)%32)) ^ B)
	c = l0
	goto b
af:
	aH = z + int32(uint32(n)>>3)&262140
	bz = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bz & base.I32_rotl(int32(-2), n)
	c = l0
	goto b
ag:
	aK = o << 2
	aL = z + aK
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bA & int32(int64(aM<<(uint(aI)%32))^int64(aM))
	if o+1 == A {
		goto h
	}
	aN = (A + (o ^ -1)) << 2
	if aN == 0 {
		goto h
	}
	base.MemoryFill(m, aK+d+372, int32(0), aN)
h:
	aO = z + A<<2
	bB = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bB & (int32(uint32(R)>>(uint(Q^R)%32)) ^ R)
	c = l0
	goto b
I:
	bD = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if int32(uint32(bD)>>(uint(i)%32))&1 == 0 {
		goto L
	}
	h = e
	goto c
J:
	bE = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if int32(uint32(bE)>>(uint(aR)%32)) != 0 {
		h = e
		goto c
	}
	if C != j+1 {
		goto ah
	}
ai:
	bG = *(*int32)(unsafe.Add(a, uint32(k+C<<2)))
	aU = -1
	aV = bG & int32(uint32(aU)>>(uint(U^aU)%32))
	goto K
ah:
	V = j<<2 + d + 372
	aS = j - C + 1
aj:
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if bF != 0 {
		h = e
		goto c
	}
	aT = aS + 1
	if aT != 0 {
		V = V + 4
		aS = aT
		goto aj
	}
	goto ai
M:
	aX = aW
	goto N
O:
	aa = int32(uint32(i) >> 5)
	ab = int32(1) << (uint(i) % 32)
	goto g
P:
	a0 = p << 2
	a1 = k + a0
	bK = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = int32(int64(bK) | int64(int32(-1)<<(uint(aY)%32)))
	if p+1 == D {
		goto i
	}
	a2 = (D + (p ^ -1)) << 2
	if a2 == 0 {
		goto i
	}
	base.MemoryFill(m, a0+d+372, int32(255), a2)
i:
	a3 = -1
	aa = D
	ab = int32(uint32(a3) >> (uint(Y^a3) % 32))
	goto g
y:
	a5 = h
	goto z
t:
	ad = g
	goto u
v:
	base.MemoryCopy(m, ac, l0, ad)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	a7 = l0 + g - 4
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = 8
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU ^ (a7 ^ (int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(a8)%32)) ^ base.I32_rotr(q, a8)))
	if uint32(ae) < uint32(w) {
		goto ak
	}
	a9 = ae
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(a6))) = l0
	c = ac
	goto b
ak:
	a9 = w
	goto al
o:
	ag = f
	goto p
q:
	base.MemoryCopy(m, af, l0, ag)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	bb = l0 + g - 4
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = 8
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX ^ (bb ^ (int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(bc)%32)) ^ base.I32_rotr(r, bc)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = l0
	c = af
	goto b
}
func Fn9903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, aA, b, aB, aC, d, t, O, c, aD, P, Q, u, R, p, i int32
	var e, S, T, U, aE, aF, aG, q, V, v, w, W, aH, X, aI, Y int32
	var x, Z, j, aJ, aa, y, z, ab, aK, ac, aL, ad, A, ae, B, C int32
	var aM, af, aN, aO, aP, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ int32
	var ag, l, n, a0, ah, a1, D, a2, a3, a4, a5, a6, a7, ai, a8, a9 int32
	var r, ba, bb, bc, g, aj, bd, E, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, s, ak, bp, bq, br, al, am, bs, bt, F, G, bu, bv int32
	var bw, H, bx, an, o, ao, I, ap, aq, J, h, by, K, bz, ar, as int32
	var bA, bB, k, at, bC, au, bD, av, bE, bF, L, bG, bH, aw, bI, ax int32
	var bJ, ay, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf int32
	var az, cg, ch int64
	_ = aY
	N = 0
	aA = m.G0
	b = aA - 176
	m.G0 = b
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aB&128 == N {
		goto m
	}
	Fn11874(m, 64, 8401783, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11874(m, 64, 8391625, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11874(m, 64, 9285278, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	Fn11874(m, 64, 8781852, b+80)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	Fn11874(m, 64, 8971353, b+96)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	Fn11874(m, 64, 8870934, b+112)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	Fn11874(m, 64, 8517161, b+128)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bY
	Fn11874(m, 64, 8442766, b+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	Fn11874(m, 64, 9274436, b+144)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11874(m, 64, 8411905, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11874(m, 64, 8788941, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11874(m, 64, 8411855, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11874(m, 64, 8789033, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11874(m, 64, 8390802, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC == 0 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, _consts[31]))
	t = l3 + 12
	O = N
z:
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[32])) = aD
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u&7 == Q {
		goto A
	}
	R = 1
B:
	p = P | R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if u&16 != 0 {
		goto y
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = P & 32
	T = p & 4
	if T != 0 {
		goto C
	}
	U = 0
D:
	if U != 0 {
		goto x
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aE&1 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p | 64
	if i != 0 {
		goto w
	}
F:
	if T != 0 {
		goto v
	}
	if S == 0 {
		goto d
	}
	Fn11874(m, 64, 8718502, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = bL + 1
	bM = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if bM == 0 {
		goto H
	}
I:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if bO == 0 {
		goto J
	}
e:
	m.G0 = b + 176
	return
A:
	R = Q
	goto B
C:
	U = S
	goto D
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aG != 3 {
		goto b
	}
	q = e + 16
	V = 8486279
	if q == V {
		goto K
	}
	v = q
	w = V
	W = 3
L:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[33]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[33]))))
	if X == Y {
		goto M
	}
	j = X - Y
f:
	if j != 0 {
		goto N
	}
	C = 0
O:
	if i == 0 {
		goto g
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aM != 287 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		goto P
	}
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	aR = Fn9669(m, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn9672(m, 256, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aV != 0 {
		goto Q
	}
	aY = Fn9858(m, f, b+172, b+168, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+168))
	l = Fn28022(m, ag)
	a = m.M
	n = Fn9490(m, l&-8+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ah = n + 16
	if l != 0 {
		goto R
	}
S:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ah))) = uint8(a1)
	D = n
h:
	a2 = Fn9669(m, D)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9673(m, 513, aT, a2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9673(m, 518, a4, af)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ai = a6
T:
	a8 = Fn9681(m, 132, ai)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a8
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j == 0 {
		goto U
	}
	if r != 0 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, _consts[34]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+92))
	bm = Fn9669(m, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bo = m.G0
	s = bo - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + 48
	ak = Fn9678(m, 0, s+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.G0 = s + 16
	bq = Fn9681(m, 136, ak)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bq
	al = ak + 8
W:
	am = Fn9675(m, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am
	bt = 14
	*(*uint16)(unsafe.Add(a, uint32(am)+2)) = uint16(bt)
	F = al
	G = 0
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	bu = Fn11854(m, 0, 9031929, b+16)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn9883(m, 0, c, 1, bw, C)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = l0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if an != 0 {
		goto Y
	}
	o = *(*int32)(unsafe.Add(a, _consts[35]))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 8 <= uint32(ao-I) {
		goto Z
	}
	ap = 24
	aq = ao - o
	if uint32(aq) <= uint32(ap) {
		goto aa
	}
	J = aq
ab:
	h = Fn9490(m, J)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[35])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + J
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 24
	K = h + 16
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = bz
ad:
	as = ar + C<<2
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if bA != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	if j == 0 {
		goto i
	}
	bB = m.G0
	k = bB - 16
	m.G0 = k
	at = *(*int32)(unsafe.Add(a, uint32(H)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bC&33554431 == 0 {
		L = 2
		goto j
	}
	au = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bD&33554431 == au {
		L = au
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(at+4)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ch
	bE = Fn11360(m, av, k+8, av, k)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	L = bE
j:
	m.G0 = k + 16
	switch L + 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
i:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw&64 != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = bI - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto c
	}
	if aw&128 != 0 {
		goto ag
	}
	Fn9443(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
c:
	if G != 0 {
		goto ah
	}
ai:
	if F != 0 {
		goto aj
	}
ak:
	ay = O + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(ay) < uint32(bK) {
		t = t + 4
		O = ay
		goto z
	}
	goto G
k:
	if i == 0 {
		goto u
	}
	goto d
E:
	if u&64 == 0 {
		goto k
	}
	if i != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p | 64
	goto F
a:
	return
K:
	j = 0
	goto f
al:
	j = 0
	goto f
M:
	x = 1
	Z = W - x
	if Z != 0 {
		v = v + x
		w = w + x
		W = Z
		goto L
	}
	goto al
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ != 3 {
		goto b
	}
	aa = 8483396
	if q == aa {
		goto am
	}
	y = q
	z = aa
	ab = 3
an:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[33]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[33]))))
	if ac == ad {
		goto ao
	}
	B = ac - ad
l:
	if B != 0 {
		goto b
	}
	C = 1
	goto O
am:
	B = 0
	goto l
ap:
	B = 0
	goto l
ao:
	A = 1
	ae = ab - A
	if ae != 0 {
		y = y + A
		z = z + A
		ab = ae
		goto an
	}
	goto ap
P:
	aN = Fn9672(m, 278, af)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ai = aN
	goto T
Q:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aW&64 != 0 {
		D = f
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
	D = f
	goto h
R:
	base.MemoryCopy(m, ah, ag, l)
	goto S
U:
	if r != 0 {
		goto t
	}
	ba = Fn9680(m, 136)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba
	F = 0
	G = c + 36
	goto X
V:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bc != 1 {
		goto s
	}
	g = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if aj&8 != 0 {
		goto r
	}
	if aj&16 != 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bd != 0 {
		goto p
	}
	E = 0
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(be == E)^base.B2i32(l2 != E) != 0 {
		al = E
		goto W
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11358(m, bg, bh, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ar = an
	goto ad
Z:
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 8
	K = I
	goto ac
aa:
	J = ap
	goto ab
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+284))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bH + 1
	goto i
af:
	Fn11359(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn28045(m, e)
	a = m.M
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto ak
H:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 3179
	goto I
J:
	Fn11357(m, d, l0, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, dy, F, bG, dz, Q, bH, dA, bI, k, f, v, dB, e, i, dC int32
	var bJ, bK, dD, bL, aw, dE, B, bM, bN, R, S, T, dF, U, dG, bO int32
	var bP, bQ, bR, ax, bS, bT, bU, ay, bV, bW, bX, bY, V, az, bZ, aA int32
	var b0, b1, b2, aB, b3, b4, aC, aD, aE, b5, b6, aF, aG, aH, b7, dH int32
	var dI, dJ, o, dK, dL, dM, dN, dO, dP, dQ, dR, G, W, X, dS, Y int32
	var dT, b8, b9, ca, cb, aI, cc, cd, ce, aJ, cf, cg, ch, ci, Z, aK int32
	var cj, aL, ck, cl, cm, aM, cn, co, aN, aO, aP, cp, cq, aQ, aR, aS int32
	var cr, dU, dV, dW, s, dX, dY, aT, dZ, d0, cs, d1, d2, d3, d, d4 int32
	var ct, d5, d6, d7, cu, d8, d9, ea, g, eb, ec, cv, ed, ee, aU, ef int32
	var eg, eh, cw, ei, ej, ek, aa, el, ab, cx, em, en, c, eo, ep, w int32
	var eq, j, aV, er, b, es, et, aW, eu, cy, p, C, ev, aX, ew, cz int32
	var h, x, y, ex, aY, aZ, a0, cA, ey, cB, H, a1, ez, a2, a3, a4 int32
	var cC, eA, cD, I, ac, eB, a5, ad, eC, eD, cE, eE, eF, a6, eG, a7 int32
	var a8, a9, cF, eH, cG, J, eI, ba, eJ, bb, bc, bd, cH, eK, cI, K int32
	var ae, eL, be, af, eM, eN, cJ, eO, eP, L, cK, l, cL, q, eQ, r int32
	var eR, eS, eT, eU, bf, eV, eW, eX, N, eY, cM, ag, ah, ai, eZ, aj int32
	var e0, cN, cO, cP, cQ, bg, cR, cS, cT, bh, cU, cV, cW, cX, ak, bi int32
	var cY, bj, cZ, c0, c1, bk, c2, c3, bl, bm, bn, c4, c5, bo, bp, bq int32
	var c6, e1, e2, e3, t, al, am, br, bs, c7, e4, c8, O, e5, c9, an int32
	var e6, e7, n, da, ao, ap, aq, e8, ar, e9, db, dc, dd, de, bt, df int32
	var dg, dh, bu, di, dj, dk, dl, as, bv, dm, bw, dn, do, dp, bx, dq int32
	var dr, by, bz, bA, ds, dt, bB, bC, bD, du, fa, fb, fc, u, at, au int32
	var bE, bF, dv, fd, dw, P, fe, dx, av, ff, fg, D, fh, fi, fj, z int32
	var fk int32
	var A int64
	_, _, _, _, _, _, _ = dZ, eC, eE, eM, eO, e6, ff
	E = 0
	dy = m.G0
	F = dy - 16
	m.G0 = F
	if l0 == E {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bG == 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch dz - 1 {
	case 0:
		bI = 44
		goto w
	case 1:
		goto G
	default:
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	bH = 1
	Fn12393(m, l0, bH, bH, 3, l1, Q, Q, Q, 9306155, F)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
c:
	m.G0 = F + 16
	return
w:
	k = l0 + 108
	f = *(*int32)(unsafe.Add(a, uint32(bI+bG)))
	v = 0
	dB = m.G0
	e = dB - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	if f == v {
		c = v
		goto d
	}
	if l1 == 0 {
		c = v
		goto d
	}
	switch l2 - 1 {
	case 0, 1:
		goto H
	case 2, 3:
		goto I
	default:
		c = v
	}
d:
	m.G0 = e + 16
	if c == 0 {
		goto J
	}
K:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if eo == 0 {
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ep == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if eq == 0 {
		goto c
	}
	j = l0 + 108
	aV = 0
	er = m.G0
	b = er - 96
	m.G0 = b
	if w == aV {
		z = aV
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if es == 0 {
		goto L
	}
M:
	if c == 0 {
		goto N
	}
	aW = 1
	eu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eu != 3 {
		q = aW
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cy == 0 {
		q = aW
		goto j
	}
	p = cy
	C = aW
O:
	ev = *(*int32)(unsafe.Add(a, uint32(p)))
	if ev != 4 {
		q = C
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aX == 0 {
		q = C
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ew != 2 {
		l = C
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cz == 0 {
		l = C
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	x = cz
	y = C
P:
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if ex == 2 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if a6 == 0 {
		l = y
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eG != 2 {
		l = y
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if a7 == h {
		goto R
	}
	if a7 == 0 {
		goto S
	}
	if h == 0 {
		goto T
	}
	a8 = a7
	a9 = h
U:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cF != eH {
		goto V
	}
	cG = 1
	if cF != 0 {
		a8 = a8 + cG
		a9 = a9 + cG
		goto U
	}
	J = 1
k:
	if J == 0 {
		L = y
		goto v
	}
	eI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(eI)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eJ)+24))
	if ba == bb {
		goto W
	}
	if ba == 0 {
		goto X
	}
	if bb == 0 {
		goto Y
	}
	bc = ba
	bd = bb
Z:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cH != eK {
		goto aa
	}
	cI = 1
	if cH != 0 {
		bc = bc + cI
		bd = bd + cI
		goto Z
	}
	K = 1
l:
	if K == 0 {
		L = y
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eL)+24))
	if be == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	cJ = 0
	eO = Fn12600(m, j, c, 503, 2, ae, be, h, cJ, 9309949, b+80)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	L = cJ
v:
	cK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cK != 0 {
		x = cK
		y = L
		goto P
	}
	l = L
b:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cL != 0 {
		p = cL
		C = l
		goto O
	}
	q = l
j:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn12467(m, eQ, b+92)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if r == 0 {
		goto ac
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if cM == 0 {
		n = q
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(cM)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = 0
	eZ = m.G0
	aj = eZ - 16
	m.G0 = aj
	if ag == ai {
		t = ai
		goto m
	}
	if r == 0 {
		t = ai
		goto m
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if e0 == 0 {
		t = ai
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	cO = base.I32_rotl(cN, int32(15))
	cP = cN ^ 15104
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cQ != 0 {
		goto ad
	}
	cW = cO
	cX = cP
ae:
	ak = cX * 9
	bi = base.I32_rotl(cW+ak, int32(7)) * 5
	if ah == 0 {
		bl = bi
		bm = ak
		goto x
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cY == 0 {
		bl = bi
		bm = ak
		goto x
	}
	bj = ah + 1
	cZ = cY
	c0 = bi
	c1 = ak
af:
	bk = (c1 + cZ&255) * 9
	c2 = base.I32_rotl(bk+c0, int32(7)) * 5
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c3 != 0 {
		bj = bj + 1
		cZ = c3
		c0 = c2
		c1 = bk
		goto af
	}
	bl = c2
	bm = bk
x:
	bn = 0
	c4 = bm * 9
	c5 = 5
	bo = base.I32_rotl(bl+c4, int32(7)) * c5
	bp = bo ^ c4 + base.I32_rotl(bo, int32(14))
	bq = bp ^ bo + base.I32_rotl(bp, int32(26))
	c6 = bq ^ bp + base.I32_rotl(bq, c5)
	e1 = Fn12292(m, ag, r, ah, bn, c6^bq+base.I32_rotl(c6, int32(24)), aj+12)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if e2 == bn {
		t = bn
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e1)+16))
	t = e3
m:
	m.G0 = aj + 16
	if t == 0 {
		n = q
		goto h
	}
	if c == t {
		n = q
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)+48))
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if al != am {
		goto ag
	}
ah:
	e5 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if e5 == 0 {
		n = q
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	an = 0
	e6 = Fn12600(m, j, c, 509, 2, c9, an, an, an, 9311346, b+16)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	n = an
h:
	da = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if da == 0 {
		D = n
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(da)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aq = 0
	e8 = m.G0
	ar = e8 - 16
	m.G0 = ar
	if ao == aq {
		u = aq
		goto n
	}
	if r == 0 {
		u = aq
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if e9 == 0 {
		u = aq
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	dc = base.I32_rotl(db, int32(15))
	dd = db ^ 15104
	de = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if de != 0 {
		goto ai
	}
	dk = dc
	dl = dd
aj:
	as = dl * 9
	bv = base.I32_rotl(dk+as, int32(7)) * 5
	if ap == 0 {
		by = bv
		bz = as
		goto y
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dm == 0 {
		by = bv
		bz = as
		goto y
	}
	bw = ap + 1
	dn = dm
	do = bv
	dp = as
ak:
	bx = (dp + dn&255) * 9
	dq = base.I32_rotl(bx+do, int32(7)) * 5
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if dr != 0 {
		bw = bw + 1
		dn = dr
		do = dq
		dp = bx
		goto ak
	}
	by = dq
	bz = bx
y:
	bA = 0
	ds = bz * 9
	dt = 5
	bB = base.I32_rotl(by+ds, int32(7)) * dt
	bC = bB ^ ds + base.I32_rotl(bB, int32(14))
	bD = bC ^ bB + base.I32_rotl(bC, int32(26))
	du = bD ^ bC + base.I32_rotl(bD, dt)
	fa = Fn12292(m, ao, r, ap, bA, du^bD+base.I32_rotl(du, int32(24)), ar+12)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if fb == bA {
		u = bA
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	u = fc
n:
	m.G0 = ar + 16
	if u == 0 {
		D = n
		goto i
	}
	if c == u {
		D = n
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+48))
	au = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if at != au {
		goto al
	}
am:
	fe = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if fe == 0 {
		D = n
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	av = 0
	ff = Fn12600(m, j, c, 509, 2, dx, av, av, av, 9311346, b)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	D = av
i:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fi = *(*int32)(unsafe.Add(a, _consts[36]))
	m.T0[fi].(func(*base.Module, int32))(m, fh)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	z = D
e:
	m.G0 = b + 96
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = fk & z
	goto c
G:
	bI = 48
	goto w
a:
	return
z:
	i = Fn12467(m, l1, e+12)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bJ == 0 {
		goto an
	}
	B = bJ
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bM == 0 {
		G = E
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+44))
	if bN == 0 {
		G = E
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = 0
	dF = m.G0
	U = dF - 16
	m.G0 = U
	if R == T {
		o = T
		goto p
	}
	if i == 0 {
		o = T
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if dG == 0 {
		o = T
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bP = base.I32_rotl(bO, int32(15))
	bQ = bO ^ 15104
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bR != 0 {
		goto ap
	}
	bX = bP
	bY = bQ
aq:
	V = bY * 9
	az = base.I32_rotl(bX+V, int32(7)) * 5
	if S == 0 {
		aC = az
		aD = V
		goto A
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bZ == 0 {
		aC = az
		aD = V
		goto A
	}
	aA = S + 1
	b0 = bZ
	b1 = az
	b2 = V
ar:
	aB = (b2 + b0&255) * 9
	b3 = base.I32_rotl(aB+b1, int32(7)) * 5
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if b4 != 0 {
		aA = aA + 1
		b0 = b4
		b1 = b3
		b2 = aB
		goto ar
	}
	aC = b3
	aD = aB
A:
	aE = 0
	b5 = aD * 9
	b6 = 5
	aF = base.I32_rotl(aC+b5, int32(7)) * b6
	aG = aF ^ b5 + base.I32_rotl(aF, int32(14))
	aH = aG ^ aF + base.I32_rotl(aG, int32(26))
	b7 = aH ^ aG + base.I32_rotl(aH, b6)
	dH = Fn12292(m, R, i, S, aE, b7^aH+base.I32_rotl(b7, int32(24)), U+12)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if dI == aE {
		o = aE
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	o = dJ
p:
	m.G0 = U + 16
	if o == 0 {
		G = E
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if dK != 0 {
		G = E
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+44))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn12307(m, dO, i, dP)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn12604(m, o)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	G = dL
o:
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = 0
	dS = m.G0
	Y = dS - 16
	m.G0 = Y
	if B == X {
		s = X
		goto q
	}
	if i == 0 {
		s = X
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dT == 0 {
		s = X
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b9 = base.I32_rotl(b8, int32(15))
	ca = b8 ^ 15104
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cb != 0 {
		goto as
	}
	ch = b9
	ci = ca
at:
	Z = ci * 9
	aK = base.I32_rotl(ch+Z, int32(7)) * 5
	if W == 0 {
		aN = aK
		aO = Z
		goto B
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cj == 0 {
		aN = aK
		aO = Z
		goto B
	}
	aL = W + 1
	ck = cj
	cl = aK
	cm = Z
au:
	aM = (cm + ck&255) * 9
	cn = base.I32_rotl(aM+cl, int32(7)) * 5
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if co != 0 {
		aL = aL + 1
		ck = co
		cl = cn
		cm = aM
		goto au
	}
	aN = cn
	aO = aM
B:
	aP = 0
	cp = aO * 9
	cq = 5
	aQ = base.I32_rotl(aN+cp, int32(7)) * cq
	aR = aQ ^ cp + base.I32_rotl(aQ, int32(14))
	aS = aR ^ aQ + base.I32_rotl(aR, int32(26))
	cr = aS ^ aR + base.I32_rotl(aS, cq)
	dU = Fn12292(m, B, i, W, aP, cr^aS+base.I32_rotl(cr, int32(24)), Y+12)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if dV == aP {
		s = aP
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dU)+16))
	s = dW
q:
	m.G0 = Y + 16
	if s != 0 {
		goto av
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[37]))
	d = m.T0[d3].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 15
	ct = Fn12689(m, i)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ct
	if ct == 0 {
		goto aw
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cu
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	d8 = Fn12293(m, B, i, cu, d)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 <= 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	g = d
C:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l2
	if l3 == 0 {
		goto D
	}
	if k == 0 {
		goto E
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if eb&2 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l3
D:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	ee = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ee
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aU == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	ab = g
F:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cx == 0 {
		c = ab
		goto d
	}
	em = *(*int32)(unsafe.Add(a, _consts[36]))
	m.T0[em].(func(*base.Module, int32))(m, cx)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	c = ab
	goto d
I:
	if l3 == 0 {
		c = v
		goto d
	}
	goto z
H:
	if l3 == 0 {
		goto z
	}
	c = v
	goto d
g:
	ab = 0
	goto F
f:
	if k != 0 {
		goto az
	}
	aa = 0
	Fn12269(m, aa, aa, aa, 23, aa)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto g
an:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bK != 0 {
		goto aA
	}
	bL = 0
aB:
	aw = Fn12286(m, 0, bL)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if aw == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	B = aw
	goto ao
aA:
	dD = *(*int32)(unsafe.Add(a, uint32(bK)+80))
	bL = dD
	goto aB
ap:
	ax = i + 1
	bS = bR
	bT = bP
	bU = bQ
aC:
	ay = (bU + bS&255) * 9
	bV = base.I32_rotl(ay+bT, int32(7)) * 5
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bW != 0 {
		ax = ax + 1
		bS = bW
		bT = bV
		bU = ay
		goto aC
	}
	bX = bV
	bY = ay
	goto aq
as:
	aI = i + 1
	cc = cb
	cd = b9
	ce = ca
aD:
	aJ = (ce + cc&255) * 9
	cf = base.I32_rotl(aJ+cd, int32(7)) * 5
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cg != 0 {
		aI = aI + 1
		cc = cg
		cd = cf
		ce = aJ
		goto aD
	}
	ch = cf
	ci = aJ
	goto at
av:
	dX = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if dX != 0 {
		goto aE
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cs == 0 {
		g = s
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.T0[d1].(func(*base.Module, int32))(m, cs)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	g = s
	goto C
aE:
	if k == 0 {
		goto g
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if dY&4 == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	aT = 0
	dZ = Fn12600(m, k, f, 509, 2, l1, aT, aT, aT, 9311346, e)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto g
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.T0[d6].(func(*base.Module, int32))(m, d)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto f
ax:
	Fn12604(m, d)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto f
E:
	ec = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cv = Fn12603(m, ec, l3)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cv
	if cv == 0 {
		goto f
	}
	goto D
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	ab = g
	goto F
az:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if ef&2 != 0 {
		goto aF
	}
	cw = 0
	ei = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn12269(m, cw, ei, ej, 23, cw)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto g
aF:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn12391(m, eg)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto K
L:
	et = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if et == 0 {
		z = aV
		goto e
	}
	goto M
N:
	z = 1
	goto e
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aY == h {
		goto aG
	}
	if aY == 0 {
		goto aH
	}
	if h == 0 {
		goto aI
	}
	aZ = aY
	a0 = h
aJ:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cA != ey {
		goto aK
	}
	cB = 1
	if cA != 0 {
		aZ = aZ + cB
		a0 = a0 + cB
		goto aJ
	}
	H = 1
r:
	if H == 0 {
		l = y
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ez)+24))
	if a1 == a2 {
		goto aL
	}
	if a1 == 0 {
		goto aM
	}
	if a2 == 0 {
		goto aN
	}
	a3 = a1
	a4 = a2
aO:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cC != eA {
		goto aP
	}
	cD = 1
	if cC != 0 {
		a3 = a3 + cD
		a4 = a4 + cD
		goto aO
	}
	I = 1
s:
	if I == 0 {
		l = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(eB)+24))
	if a5 == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	cE = 0
	eE = Fn12600(m, j, c, 503, 2, ac, a5, h, cE, 9310001, b+48)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	l = cE
	goto b
aG:
	H = 1
	goto r
aH:
	H = 0
	goto r
aI:
	H = 0
	goto r
aK:
	H = 0
	goto r
aL:
	I = 1
	goto s
aM:
	I = 0
	goto s
aN:
	I = 0
	goto s
aP:
	I = 0
	goto s
aQ:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	eC = Fn12600(m, j, c, 503, 2, ac, h, ad, ad, 9312288, b+32)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	l = ad
	goto b
R:
	J = 1
	goto k
S:
	J = 0
	goto k
T:
	J = 0
	goto k
V:
	J = 0
	goto k
W:
	K = 1
	goto l
X:
	K = 0
	goto l
Y:
	K = 0
	goto l
aa:
	K = 0
	goto l
ab:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	eM = Fn12600(m, j, c, 503, 2, ae, h, af, af, 9311688, b - -64)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	L = af
	goto v
ac:
	if j != 0 {
		goto aR
	}
	N = 0
	Fn12269(m, N, N, N, 23, N)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	z = N
	goto e
aR:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if eS&2 != 0 {
		goto aS
	}
	bf = 0
	eV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn12269(m, bf, eV, eW, 23, bf)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	z = bf
	goto e
aS:
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn12391(m, eT)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	z = 0
	goto e
ad:
	bg = r + 1
	cR = cQ
	cS = cO
	cT = cP
aT:
	bh = (cT + cR&255) * 9
	cU = base.I32_rotl(bh+cS, int32(7)) * 5
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if cV != 0 {
		bg = bg + 1
		cR = cV
		cS = cU
		cT = bh
		goto aT
	}
	cW = cU
	cX = bh
	goto ae
ag:
	if al == am {
		goto aU
	}
	if al == 0 {
		goto aV
	}
	if am == 0 {
		goto aW
	}
	br = al
	bs = am
aX:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if c7 != e4 {
		goto aY
	}
	c8 = 1
	if c7 != 0 {
		br = br + c8
		bs = bs + c8
		goto aX
	}
	O = 1
t:
	if O == 0 {
		n = q
		goto h
	}
	goto ah
aU:
	O = 1
	goto t
aV:
	O = 0
	goto t
aW:
	O = 0
	goto t
aY:
	O = 0
	goto t
ai:
	bt = r + 1
	df = de
	dg = dc
	dh = dd
aZ:
	bu = (dh + df&255) * 9
	di = base.I32_rotl(bu+dg, int32(7)) * 5
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if dj != 0 {
		bt = bt + 1
		df = dj
		dg = di
		dh = bu
		goto aZ
	}
	dk = di
	dl = bu
	goto aj
al:
	if at == au {
		goto a0
	}
	if at == 0 {
		goto a1
	}
	if au == 0 {
		goto a2
	}
	bE = at
	bF = au
a3:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dv != fd {
		goto a4
	}
	dw = 1
	if dv != 0 {
		bE = bE + dw
		bF = bF + dw
		goto a3
	}
	P = 1
u:
	if P == 0 {
		D = n
		goto i
	}
	goto am
a0:
	P = 1
	goto u
a1:
	P = 0
	goto u
a2:
	P = 0
	goto u
a4:
	P = 0
	goto u
}
func Fn13852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, a0, f, u, a1, a2, N, O, a3, a4, P, a5, v, Q, a6, a7 int32
	var a8, R, a9, ba, bb, S, o, T, U, h, V, W, bc, p, X, bd int32
	var Y, be, Z, bf, aa, ab, ac, q, ad, bg, ae, bh, bi, c, w, bj int32
	var x, af, y, r, bk, b, i, z, ag, bl, bm, A, ah, ai, s, j int32
	var aj, B, ak, bn, bo, C, g, bp, bq, br, D, bs, bt, al, bu, am int32
	var bv, E, an, ao, ap, F, G, bw, aq, bx, by, ar, bz, bA, bB, bC int32
	var bD, as, bE, bF, at, au, bG, bH, av, bI, bJ, bK, bL, aw, bM, bN int32
	var ax, bO, bP, bQ, bR, ay, bS, bT, bU, bV, bW, az, bX, bY, bZ, b0 int32
	var b1, b2, b3, aA, b4, aB, aC, b5, b6, b7, b8, b9, ca, cb, aD, cc int32
	var aE, cd, ce, cf, cg, ch, aF, aG, ci, cj, ck, aH, cl, H, I, aI int32
	var aJ, aK, k, t, l, cm, aL, cn, co, J, aM, K, n, aN, L, aO int32
	var aP, aQ, aR, cp, aS, aT, aU, cq, aV, cr, cs, aW, ct, cu, aX, cv int32
	var cw, aY, cx, cy, cz, aZ, cA, d int32
	e = 0
	a0 = m.G0
	f = a0 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	u = l2 & 32768
	a1 = Fn15938(m, l1, 2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto t
	}
u:
	if u != 0 {
		d = e
		goto d
	}
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1064, 8526752)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	P = 0
	Fn13998(m, l0, 80, 786691, P, P)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = e
d:
	m.G0 = f + 16
	return d
l:
	v = l2 & 128
	if v == 0 {
		goto g
	}
	Q = Fn14039(m, l0, f+12, f+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if Q != 0 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if ba != 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	S = bb + 68
	o = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if o == 0 {
		goto g
	}
	T = o & 3
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	if 4 <= uint32(o) {
		goto w
	}
	ac = U
x:
	q = ac + 12
	ad = T
y:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bg & -4
	ae = ad - 1
	if ae != 0 {
		q = q + 36
		ad = ae
		goto y
	}
g:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bi = m.G0
	c = bi - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if bj == 0 {
		goto z
	}
	x = l2 & 32768
	af = l2 & 128
	y = e
A:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	bk = *(*int32)(unsafe.Add(a, uint32(w)+68))
	b = bk + y*36
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i&l2 == r {
		g = r
		goto f
	}
	z = l2 & 2048
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+116))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	A = bm & 8
	if z|A == 0 {
		goto B
	}
	ai = int32(uint32(z) >> 11)
	if i&4 == 0 {
		j = ai
		goto m
	}
	s = 0
	if base.B2i32(A == s)&base.B2i32(z != s) == s {
		C = s
		goto i
	}
	j = ai
m:
	if i&16 == 0 {
		goto n
	}
	if j == 0 {
		goto n
	}
	g = 0
f:
	if g == 0 {
		goto e
	}
	if l2&73472 != 0 {
		goto C
	}
D:
	if af != 0 {
		goto E
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bF == 0 {
		goto e
	}
j:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if au != 0 {
		goto F
	}
	ax = at
G:
	bO = Fn15949(m, l1, base.I64_extend_i32_u(ax)&65535, 2)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto k
	}
	bQ = Fn15938(m, l1, 2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ay != 0 {
		goto H
	}
I:
	bV = Fn15939(m, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto J
	}
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if az != 0 {
		goto K
	}
L:
	if x != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn15027(m, 8976519, 294, 8937547)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aA = 0
	Fn13998(m, l0, 80, 786691, aA, aA)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
c:
	H = 0
o:
	m.G0 = c + 16
	if H == 0 {
		d = e
		goto d
	}
	I = l2 & 2048
	aI = int32(uint32(I) >> 11)
	aJ = 1
	aK = e
M:
	k = 0
	t = 23326912
N:
	if int32(base.Ui32(int32(100466173))>>(uint(k)%32))&1 == aK {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2392)) = k
	l = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if l&l2 == 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)+116))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+40))
	J = co & 8
	if I|J == 0 {
		goto O
	}
	if l&4 == 0 {
		n = aI
		goto p
	}
	K = 0
	if base.B2i32(J == K)&base.B2i32(I != K) == K {
		goto b
	}
	n = aI
p:
	if n != 0 {
		goto P
	}
	aN = 0
Q:
	if aN != 0 {
		goto b
	}
	L = l & 32
	aO = 0
	if base.B2i32(L == aO)|base.B2i32(v != aO)|n != 1 {
		goto b
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n|base.B2i32(aQ == aP) != 0 {
		goto R
	}
	aR = L
S:
	if aR != 0 {
		goto b
	}
	if l&64 != 0 {
		goto T
	}
U:
	if v == 0 {
		goto q
	}
	if L == 0 {
		goto q
	}
	if cm < 772 {
		goto b
	}
	if J != 0 {
		goto b
	}
q:
	if aQ != 0 {
		goto V
	}
	aS = 28
W:
	aT = *(*int32)(unsafe.Add(a, uint32(t+aS)))
	if aT == 0 {
		goto b
	}
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	switch aU {
	case 0:
		d = aU
		goto d
	case 1:
		goto X
	default:
	}
b:
	aW = k + 1
	if aW != 31 {
		k = aW
		t = t + 36
		goto N
	}
	if aJ != 0 {
		aJ = 0
		aK = 1
		goto M
	}
	if l2 != 128 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ct != 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if cu == 0 {
		goto h
	}
	aX = 1
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if cv == aX {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if cw != 1 {
		d = aX
		goto d
	}
h:
	aY = Fn15939(m, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aY|u != 0 {
		goto Y
	}
	Fn15026(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1151, 8526752)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aZ = 0
	Fn13998(m, l0, 80, 786691, aZ, aZ)
	a = m.M
	cA = m.ExcPending
	if cA == 0 {
		d = 0
		goto d
	}
a:
	return 0
t:
	if l2&384 == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if N == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 2
	O = 1
aa:
	if O != 0 {
		goto l
	}
	goto u
Z:
	O = 0
	goto aa
v:
	if u != 0 {
		d = e
		goto d
	}
	Fn15026(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1072, 8526752)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	R = 0
	Fn13998(m, l0, 80, Q, R, R)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = e
	goto d
w:
	h = U
	V = o & -4
ab:
	W = h + 12
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	p = -4
	*(*int32)(unsafe.Add(a, uint32(W))) = bc & p
	X = h + 48
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bd & p
	Y = h + 84
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = be & p
	Z = h + 120
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf & p
	aa = h + 144
	ab = V - 4
	if ab != 0 {
		h = aa
		V = ab
		goto ab
	}
	if T == 0 {
		goto g
	}
	ac = aa
	goto x
z:
	H = 1
	goto o
ac:
	Fn15026(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn15027(m, 8976519, 237, 8937547)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aH = 0
	Fn13998(m, l0, 80, 110, aH, aH)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
r:
	goto ac
e:
	aF = 1
	aG = y + aF
	ci = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if uint32(aG) < uint32(ci) {
		y = aG
		goto A
	}
	H = aF
	goto o
i:
	g = C
	goto f
B:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	j = base.B2i32(771 < ah) & base.B2i32(ah != 65536)
	goto m
n:
	aj = 0
	B = i & 32
	ak = l2 & 128
	if base.B2i32(B == aj)|int32(uint32(ak)>>7)|j != 1 {
		g = aj
		goto f
	}
	if B == 0 {
		goto ad
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j|base.B2i32(bn == 0) == 0 {
		g = 0
		goto f
	}
ad:
	if i&64 == 0 {
		goto ae
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if bo != 0 {
		g = 0
		goto f
	}
ae:
	if B == 0 {
		goto s
	}
	if ak == 0 {
		goto s
	}
	if bh < 772 {
		g = 0
		goto f
	}
	if A != 0 {
		C = 0
		goto i
	}
s:
	C = 1
	goto i
C:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bp&1 == 0 {
		goto e
	}
	goto D
E:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if bq != 1 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	switch br {
	case 0:
	case 1:
		goto af
	default:
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	if E == 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)+620))
	if an == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E)+616))
	if ao != 0 {
		goto ag
	}
ah:
	Fn15026(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15027(m, 8976519, 248, 8937547)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = 0
	Fn13998(m, l0, 80, 110, ar, ar)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto c
af:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if !(20 <= uint32(D)) {
		am = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+2388)) = D + am
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
		*(*uint16)(unsafe.Add(a, uint32(l0+2348+D<<(uint(am)%32)))) = uint16(bv)
		goto j
	}
	Fn15026(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15027(m, 8976519, 210, 8937547)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	al = 0
	Fn13998(m, l0, 80, 110, al, al)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
ai:
	bA = Fn13847(m, l0, ap, F, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 1 {
		goto e
	}
	Fn15026(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15027(m, 8976519, 255, 8937547)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	as = 0
	Fn13998(m, l0, 80, 110, as, as)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto c
ag:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	F = 0
	G = an + 20
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if bw == ap {
		goto ai
	}
	aq = F + 1
	if ao != aq {
		F = aq
		G = G + 28
		goto aj
	}
	goto ah
J:
	if af != 0 {
		goto ak
	}
al:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aE == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[aE].(func(*base.Module, int32, int32, int32, int32, int32))(m, cd, ce, l2, cf, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto e
F:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, bG, at, l2, c+8, c+4, l3, l4, c+12, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if av < 0 {
		goto am
	}
	if av == 0 {
		goto e
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ax = bN
	goto G
am:
	if x != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15027(m, 8976519, 279, 8937547)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = 0
	Fn13998(m, l0, bL, 234, aw, aw)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto c
H:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = Fn15951(m, l1, bS, ay)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto k
	}
	goto I
K:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32))(m, bX, bY, l2, bZ, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto L
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB&2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB | 2
		goto al
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC != 0 {
		goto an
	}
ao:
	if x != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15027(m, 8976519, 306, 8937547)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aD = 0
	Fn13998(m, l0, 80, 786691, aD, aD)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto c
an:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32))(m, b5, b6, l2, b7, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ao
O:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	n = base.B2i32(771 < aM) & base.B2i32(aM != 65536)
	goto p
P:
	aN = l & 16
	goto Q
R:
	aR = aP
	goto S
T:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if cp != 0 {
		goto b
	}
	goto U
V:
	aS = 24
	goto W
X:
	if l2&24704 == 0 {
		goto b
	}
	aV = l0 + k + 2052
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cs = cr | 2
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cs)
	goto b
Y:
	d = base.B2i32(aY != 0)
	goto d
}
func Fn13960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ar, b, B, g, as, at, C, d, au, av, h, aw, ax, r, ay, az int32
	var k, l, i, aA, aB, aC, aD, n, aE, D, aF, aG, aH, aI, E, aJ int32
	var F, aK, aL, aM, aN, G, aO, aP, aQ, aR, aS, aT, aU, H, aV, aW int32
	var aX, I, q, J, K, aY, L, aZ, N, a0, a1, O, P, a2, a3, Q int32
	var a4, R, a5, a6, a7, a8, a9, ba, s, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, t, bk, bl, S, u, f, e, T, U, v, w, bm, bn, o int32
	var V, W, X, x, bo, bp, y, bq, Y, br, p, bs, bt, bu, bv, bw int32
	var bx, by, z, bz, j, bA, bB, bC, bD, Z, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, aa, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ab int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, ac, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, ad, cD, ae, cE, cF, cG int32
	var cH, cI, af, cJ, cK, cL, cM, A, cN, cO, ag, cP, c int32
	var cQ, ah, cR, ai, cS, aj, cT, ak, cU, al, cV, am, cW, an, cX, ao int64
	var cY, ap, aq, cZ, c0 int64
	_ = bs
	ar = m.G0
	b = ar - 4416
	m.G0 = b
	B = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if as == 0 {
		c = B
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if at&8 == 0 {
		c = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(C) {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1021, 8843175)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = 0
	Fn13998(m, l0, 50, 159, r, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = r
b:
	m.G0 = b + 4416
	return c
l:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = d + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = l
	if 32 <= uint32(h) {
		goto m
	}
	Fn15026(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1030, 8843175)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ag = 0
	Fn13998(m, l0, 50, 159, ag, ag)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	c = k
	goto b
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h = au<<8 | av
	if h == C-2 {
		goto l
	}
	goto k
a:
	return 0
m:
	i = Fn15082(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+672))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	n = Fn15667(m, aB, aC, aD+452, 32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if n != 0 {
		goto n
	}
	D = 0
o:
	if D == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 32
	F = 0
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+672))
	aM = Fn15542(m, i, F, 9173235, aK, aL, n, F)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM <= 0 {
		goto h
	}
	G = h - 32
	aO = Fn15550(m, i, b+4336, b+28, l, G)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO <= 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aQ == 32 {
		goto q
	}
h:
	Fn15083(m, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15665(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1058, 8843175)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	H = 0
	Fn13998(m, l0, 80, 786691, H, H)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = k
	goto b
n:
	D = i
	goto o
p:
	Fn15083(m, i)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15665(m, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1044, 8843175)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 80, 524294, E, E)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = k
	goto b
q:
	Fn15083(m, i)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15665(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	I = 0
	q = I
	J = I
r:
	K = b + 4336 + q
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = G + l + q
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(K+N))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(L+N))))
	O = J | (aY ^ aZ) | (a0 ^ a1)
	P = q + 2
	if 32 != P {
		q = P
		J = O
		goto r
	}
	if O != 0 {
		goto s
	}
	R = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if a5|a6<<8 != R {
		c = R
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a7|a8<<8 != 772 {
		goto t
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if bc == bd|be<<8 {
		goto u
	}
v:
	Fn15026(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1111, 8843175)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 47, 186, t, t)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = t
	goto b
s:
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1066, 8843175)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Q = 0
	Fn13998(m, l0, 47, 308, Q, Q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = k
	goto b
t:
	Fn15026(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1090, 8843175)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	s = 0
	Fn13998(m, l0, 47, 116, s, s)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = s
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = h - 9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d + 11
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 8 <= uint32(S) {
		goto x
	}
	T = 0
y:
	if T == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if uint32(U) < 2 {
		goto e
	}
	v = U - 2
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	o = bm<<8 | bn
	if uint32(v) < uint32(o) {
		goto e
	}
	if o == v {
		goto e
	}
	V = v + (o ^ -1)
	W = w + 2
	X = W + o
	x = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if uint32(V) < uint32(x) {
		goto e
	}
	if V-x == 32 {
		goto z
	}
e:
	Fn15026(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1120, 8843175)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 50, 159, y, y)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = y
	goto b
u:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	bg = Fn13507(m, l0, d+8, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bf == bg {
		goto w
	}
	goto v
z:
	Y = 1
	br = m.G0
	p = br - 16
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	ao = 1000000000
	bs = Fn27780(m, 0, ao, p+8)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ap = base.I64_div_u_s(cY, ao)
	m.G0 = p + 16
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ap) < uint64(aq) {
		c = Y
		goto b
	}
	if 600 < uint64(ap-aq) {
		c = Y
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+148))
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, bt, X+1, x)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto A
	}
	j = 0
	bA = Fn15941(m, b+4376, b+32, 4300)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto B
	}
	bF = Fn15949(m, b+4376, 2, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto c
	}
	bH = Fn15938(m, b+4376, 3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto c
	}
	bJ = Fn15949(m, b+4376, 771, 2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto c
	}
	bL = Fn15951(m, b+4376, 23328128, 32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	bO = Fn15952(m, b+4376, l0+1916, bN, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+96))
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, bQ, b+4376, b+20)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto c
	}
	bV = Fn15949(m, b+4376, 0, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto c
	}
	bX = Fn15938(m, b+4376, 2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto C
	}
c:
	Fn15955(m, b+4376)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1160, 8843175)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aa = 0
	Fn13998(m, l0, 80, 786691, aa, aa)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	c = j
	goto b
x:
	u = 8
	f = b + u
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	ah = cQ << 56
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ai = cR<<48 | ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aj = cS<<40 | ai
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	ak = cT<<32 | aj
	*(*int64)(unsafe.Add(a, uint32(f))) = ak
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	al = cU<<24 | ak
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	am = cV<<16 | al
	*(*int64)(unsafe.Add(a, uint32(f))) = am
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	an = cW<<8 | am
	*(*int64)(unsafe.Add(a, uint32(f))) = an
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = S - u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e + u
	*(*int64)(unsafe.Add(a, uint32(f))) = an | cX
	T = 1
	goto y
A:
	Fn15026(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1136, 8843175)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	z = 0
	Fn13998(m, l0, 47, 308, z, z)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c = z
	goto b
B:
	Fn15026(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1146, 8843175)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Z = 0
	Fn13998(m, l0, 80, 786691, Z, Z)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = j
	goto b
C:
	b3 = Fn15949(m, b+4376, 43, 2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto f
	}
	b5 = Fn15938(m, b+4376, 2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto f
	}
	cZ = int64(*(*int32)(unsafe.Add(a, uint32(l0)+36)))
	b7 = Fn15949(m, b+4376, cZ, 2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		goto f
	}
	b9 = Fn15939(m, b+4376)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto D
	}
f:
	Fn15955(m, b+4376)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1168, 8843175)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ab = 0
	Fn13998(m, l0, 80, 786691, ab, ab)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	c = j
	goto b
D:
	if bl&255 == 0 {
		goto i
	}
	cf = Fn15949(m, b+4376, 51, 2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto g
	}
	ch = Fn15938(m, b+4376, 2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto g
	}
	c0 = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	cj = Fn15949(m, b+4376, c0, 2)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto g
	}
	cl = Fn15939(m, b+4376)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto i
	}
g:
	Fn15955(m, b+4376)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1177, 8843175)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ac = 0
	Fn13998(m, l0, 80, 786691, ac, ac)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	c = j
	goto b
i:
	cr = Fn15949(m, b+4376, 44, 2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto d
	}
	ct = Fn15938(m, b+4376, 2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto d
	}
	cv = Fn15952(m, b+4376, l, h, 2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto d
	}
	cx = Fn15939(m, b+4376)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto d
	}
	cz = Fn15939(m, b+4376)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto d
	}
	cB = Fn15939(m, b+4376)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto d
	}
	ad = b + 24
	if ad == 0 {
		goto E
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	ae = 1
F:
	if ae == 0 {
		goto d
	}
	cE = Fn15947(m, b+4376)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto G
	}
d:
	Fn15955(m, b+4376)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1190, 8843175)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	af = 0
	Fn13998(m, l0, 80, 786691, af, af)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	c = j
	goto b
G:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cL = Fn14064(m, l0, W, o, b+32, cK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		c = j
		goto b
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = A
	c = A
	goto b
E:
	ae = 0
	goto F
}
func Fn14795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, T, aK, aL, aM, U, aN, aO, aP, aQ, V, aR, i, aS, W, x int32
	var aT, aU, X, aV, aW, aX, Y, aY, aZ, f, e, a0, a1, a2, F, a3 int32
	var d, g, v, a4, a5, a6, a7, a8, Z, aa, a9, ba, bb, ab, bc, bd int32
	var w, be, bf, bg, ac, bh, bi, G, bj, bk, bl, bm, ad, bn, bo, ae int32
	var bp, bq, br, af, bs, bt, l, bu, bv, bw, ag, bx, by, bz, bA, A int32
	var bB, bC, bD, bE, bF, bG, bH, ah, y, B, bI, bJ, ai, bK, bL, aj int32
	var bM, bN, bO, ak, bP, bQ, bR, bS, H, bT, bU, bV, bW, al, bX, bY int32
	var am, bZ, b0, b1, b2, I, b3, b4, b5, an, b6, b7, ao, b8, b9, ca int32
	var ap, cb, cc, cd, ce, aq, cf, cg, ch, ci, cj, ck, cl, J, cm, C int32
	var n, cn, co, K, z, cp, h, cq, ar, cr, cs, ct, cu, o, j, cv int32
	var k, cw, as, cx, at, cy, au, D, av, cz, cA, cB, cC, cD, cE, L int32
	var cF, N, cG, O, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aw int32
	var cS, ax, cT, ay, P, cU, cV, cW, az, cX, cY, aA, aB, aC, cZ, aD int32
	var aE, aF, c0, p, q, r, s, t, c1, c2, aG, c3, Q, R, S, c4 int32
	var c5, c6, c7, b, c, c8, c9, aH, da, aI, db, E, dc, aJ int32
	u = 0
	if l1 == u {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aO {
	case 0:
		goto o
	case 1:
		goto p
	default:
		i = l1
	}
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aS == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	aZ = m.G0
	f = aZ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	e = Fn14198(m, 23371128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	d = 524304
	g = 396
	if l0 == 0 {
		b = g
		c = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v == 0 {
		b = g
		c = d
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn14113(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn14223(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aa = Fn16134(m, Z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa == 0 {
		goto s
	}
	switch Z - 406 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	Fn15026(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15027(m, 8990280, 290, 8893349)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 16, 131, aq, aq)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn14406(m, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	b = g
	c = d
b:
	Fn15026(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn15027(m, 8990280, b, 8516460)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 16, c, aH, aH)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aI = e
v:
	Fn14193(m, aI, 23371128)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	E = 0
h:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	if E != 0 {
		aJ = i
		goto w
	}
i:
	Fn14193(m, i, 23371288)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aJ = 0
w:
	return aJ
n:
	T = Fn14198(m, 23371288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if T != 0 {
		i = T
		goto d
	}
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8990280, 466, 8516399)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 16, 524301, U, U)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		return 0
	}
a:
	return 0
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V == 0 {
		i = l1
		goto d
	}
	Fn14193(m, V, 23371128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	i = l1
	goto d
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn14113(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = l1
	goto d
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto i
	}
	x = Fn16134(m, W)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if x != 0 {
		goto x
	}
y:
	Fn14113(m, x)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15027(m, 8990280, 487, 8516399)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 16, 167, Y, Y)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	return i
x:
	if x == 0 {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = aU
B:
	if X != 0 {
		goto z
	}
	goto y
A:
	X = 0
	goto B
r:
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8990280, 385, 8516460)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 16, 524301, F, F)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aI = F
	goto v
s:
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8990280, 194, 8893349)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 16, 524296, ab, ab)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14406(m, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b = g
	c = d
	goto b
f:
	Fn14406(m, J)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	C = 402
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n == 0 {
		b = C
		c = d
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if cn == 0 {
		b = C
		c = d
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if co == 0 {
		b = C
		c = d
		goto b
	}
	K = 524291
	z = Fn14407(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
	h = Fn14407(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	ar = 0
	cr = Fn14867(m, l0, ar, z, h, ar)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto C
	}
	ct = Fn14868(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	o = base.I32_div_s(ct+7, int32(8))
	j = Fn15905(m, o, 8990280, 328)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if j == 0 {
		goto D
	}
	k = Fn15905(m, o, 8990280, 329)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if k == 0 {
		goto E
	}
	as = 333
	if o < 0 {
		goto F
	}
	cx = Fn14419(m, z, j, o, 0, 1)
	a = m.M
	at = cx
G:
	if at < 0 {
		p = h
		q = as
		r = j
		s = k
		t = K
		goto c
	}
	if o < 0 {
		goto H
	}
	cy = Fn14419(m, h, k, o, 0, 1)
	a = m.M
	au = cy
I:
	if au < 0 {
		p = h
		q = as
		r = j
		s = k
		t = K
		goto c
	}
	D = 524301
	av = 340
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	cA = Fn14148(m, cz, j, o)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		p = h
		q = av
		r = j
		s = k
		t = D
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = Fn14148(m, cC, k, o)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		p = h
		q = av
		r = j
		s = k
		t = D
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cF != 0 {
		goto J
	}
	Fn14151(m, L)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
K:
	Fn15908(m, j, 8990280, 365)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn15908(m, k, 8990280, 366)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn14406(m, z)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn14406(m, h)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aw == 0 {
		goto L
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ax = Fn14893(m, l0, aw, cS, f, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if ax <= 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ay != 0 {
		az = ay
		goto k
	}
	P = Fn14153(m, 4)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	if P != 0 {
		az = P
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn15908(m, cV, 8990280, 420)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	b = 421
	c = 524301
	goto b
l:
	J = 0
	goto f
N:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = cl
	goto l
u:
	l = Fn14198(m, 23371484)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	if l == 0 {
		goto O
	}
	bz = Fn14868(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	A = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC != 407 {
		y = A
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bD == 0 {
		y = A
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bE == 0 {
		y = A
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bF == 0 {
		goto P
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bG == 0 {
		y = A
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bH != 0 {
		goto Q
	}
	ah = 683
R:
	y = ah
e:
	B = y
S:
	if B == 0 {
		goto T
	}
	aj = Fn16134(m, B)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	if aj == 0 {
		goto U
	}
	switch B - 682 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	ao = Fn14198(m, 23330320)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ao
	if ao != 0 {
		J = 0
		goto f
	}
	Fn15026(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15027(m, 8990280, 283, 8893349)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 16, 524301, ap, ap)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14406(m, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	b = g
	c = d
	goto b
t:
	w = Fn14407(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if w == 0 {
		goto X
	}
	G = 0
	bj = Fn14867(m, l0, w, G, G, G)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto Y
	}
	ae = Fn14101(m, w, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ae
	if ae != 0 {
		J = w
		goto f
	}
	Fn15026(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn15027(m, 8990280, 211, 8893349)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 16, 524301, af, af)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14406(m, w)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	b = g
	c = d
	goto b
X:
	Fn15026(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15027(m, 8990280, 200, 8893349)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 16, 524291, ac, ac)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn14406(m, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b = g
	c = d
	goto b
Y:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8990280, 205, 8893349)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 16, 524304, ad, ad)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14406(m, w)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	b = g
	c = d
	goto b
O:
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8990280, 229, 8893349)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 16, 524301, ag, ag)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14406(m, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	b = g
	c = d
	goto b
P:
	B = 682
	goto S
Q:
	ah = 0
	goto R
T:
	Fn15026(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15027(m, 8990280, 238, 8893349)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 16, 524304, ai, ai)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn14406(m, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	b = g
	c = d
	goto b
U:
	Fn15026(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15027(m, 8990280, 243, 8893349)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 16, 524296, ak, ak)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn14406(m, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	b = g
	c = d
	goto b
W:
	b1 = Fn14884(m, l0, f+12, f+8, f+4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto Z
	}
aa:
	Fn14406(m, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b = g
	c = d
	goto b
V:
	bR = Fn14883(m, l0, f+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto ab
	}
ac:
	Fn14406(m, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b = g
	c = d
	goto b
ab:
	H = Fn14153(m, 2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	if H != 0 {
		goto ad
	}
	al = 255
ae:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8990280, al, 8893349)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	am = 0
	Fn15028(m, 16, 524301, am, am)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ac
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bV = Fn14099(m, H, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto l
	}
	al = 259
	goto ae
Z:
	I = Fn14198(m, 23371388)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	if I != 0 {
		goto N
	}
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8990280, 270, 8893349)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	an = 0
	Fn15028(m, 16, 524301, an, an)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aa
g:
	Fn15908(m, R, 8990280, 365)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn15908(m, S, 8990280, 366)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn14406(m, z)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn14406(m, Q)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	b = C
	c = d
	goto b
c:
	Fn15026(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn15027(m, 8990280, q, 8775814)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aG = 0
	Fn15028(m, 16, t, aG, aG)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Q = p
	R = r
	S = s
	goto g
j:
	p = 0
	q = 312
	r = u
	s = u
	t = K
	goto c
C:
	p = h
	q = 318
	r = u
	s = u
	t = 524304
	goto c
D:
	Q = h
	R = 0
	S = u
	goto g
E:
	Q = h
	R = j
	S = 0
	goto g
F:
	at = -1
	goto G
H:
	au = -1
	goto I
J:
	if L != 0 {
		O = L
		goto m
	}
	N = Fn14153(m, 3)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	if N != 0 {
		O = N
		goto m
	}
	p = h
	q = 348
	r = j
	s = k
	t = D
	goto c
m:
	cH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0 | cH&-16 | 8
	cI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cL = Fn14148(m, cI, cJ, cK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto K
	}
	p = h
	q = 354
	r = j
	s = k
	t = D
	goto c
L:
	b = 408
	c = 113
	goto b
M:
	b = 416
	c = d
	goto b
k:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn14152(m, az, cX, ax)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aA == 0 {
		goto af
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = Fn14101(m, aA, aB)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	if aC == 0 {
		goto ag
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aD == 0 {
		E = e
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aF = Fn14101(m, aD, aE)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aF
	if aF != 0 {
		E = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aE
	b = 445
	c = 524301
	goto b
af:
	b = 429
	c = d
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	b = 435
	c = 524301
	goto b
}
func Fn15318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, kZ, e, k0, X, k1, k2, k3, fb, k4, b5, b6, b7, k5, fc, k6 int32
	var b8, aS, fd, fe, ff, b9, fg, fh, ca, cb, fi, fj, cc, cd, fk, ce int32
	var cf, fl, cg, ch, fm, fn, fo, fp, fq, fr, fs, ft, k7, ci, fu, fv int32
	var cj, fw, ck, cl, fx, cm, cn, fy, co, cp, fz, fA, Y, k8, k9, fB int32
	var la, at, cq, cr, cs, lb, fC, lc, ct, aT, fD, fE, fF, cu, fG, fH int32
	var cv, cw, fI, fJ, cx, cy, fK, cz, cA, fL, cB, cC, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, ld, cD, fU, fV, cE, fW, cF, cG, fX, cH, cI, fY int32
	var cJ, cK, fZ, f0, cL, le, lf, f1, lg, d, lh, c, li, g, lj, b int32
	var lk, f2, f3, ll, lm, Q, ln, lo, lp, lq, Z, aa, cM, lr, j, f4 int32
	var f5, aU, aV, ls, lt, ab, ac, w, cN, f6, cO, f7, au, av, f8, f9 int32
	var cP, ga, gb, cQ, gc, gd, ge, gf, gg, aW, lu, gh, cR, gi, cS, gj int32
	var cT, gk, gl, gm, gn, gp, aX, gq, lv, aY, gr, gs, cU, cV, aZ, gt int32
	var gu, lw, a0, gv, gw, lx, a1, gx, gy, gz, gA, aw, gB, ly, a2, gC int32
	var cW, cX, a3, gD, gE, lz, a4, gF, gG, lA, a5, gH, gI, gJ, R, gK int32
	var lB, lC, lD, lE, ad, ae, cY, lF, k, gL, gM, a6, a7, lG, lH, af int32
	var ag, x, cZ, gN, c0, gO, ax, ay, gP, gQ, c1, gR, gS, c2, gT, gU int32
	var gV, gW, gX, a8, lI, gY, c3, gZ, c4, g0, c5, g1, g2, g3, g4, g5 int32
	var a9, g6, lJ, ba, g7, g8, c6, c7, bb, g9, ha, lK, bc, hb, hc, lL int32
	var bd, hd, he, hf, hg, az, hh, lM, be, hi, c8, c9, bf, hj, hk, lN int32
	var bg, hl, hm, lO, bh, hn, ho, hp, S, hq, lP, lQ, lR, lS, hr, hs int32
	var lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, ht, l9, aA, h int32
	var B, C, ma, hu, mb, mc, md, I, me, mf, mg, hv, mh, mi, hw, mj int32
	var da, db, dc, mk, hx, ml, dd, bi, hy, hz, hA, de, hB, hC, df, dg int32
	var hD, hE, dh, di, hF, dj, dk, hG, dl, dm, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, mm, dn, hP, hQ, do, hR, dp, dq, hS, dr, ds, hT, dt, du int32
	var hU, hV, E, dv, dw, dx, mn, hW, mo, dy, bj, hX, hY, hZ, dz, h0 int32
	var h1, dA, dB, h2, h3, dC, dD, h4, dE, dF, h5, dG, dH, h6, h7, h8 int32
	var h9, ia, ib, ic, id, mp, dI, ie, ig, dJ, ih, dK, dL, ii, dM, dN int32
	var ij, dO, dP, ik, il, F, mq, mr, ms, bk, mt, G, mu, ah, mv, T int32
	var mw, bl, mx, my, mz, f, im, in, ai, io, aj, mA, dQ, mB, l, ip int32
	var iq, bm, bn, mC, mD, ak, al, y, dR, ir, dS, is, aB, aC, it, iu int32
	var dT, iv, iw, dU, ix, iy, iz, iA, iB, bo, mE, iC, dV, iD, dW, iE int32
	var dX, iF, iG, iH, iI, iJ, bp, iK, mF, bq, iL, iM, dY, dZ, br, iN int32
	var iO, mG, bs, iP, iQ, mH, bt, iR, iS, iT, iU, aD, iV, mI, bu, iW int32
	var d0, d1, bv, iX, iY, mJ, bw, iZ, i0, mK, bx, i1, i2, i3, U, i4 int32
	var mL, mM, d2, mN, mO, mP, mQ, mR, d3, d4, i5, d5, mS, mT, mU, mV int32
	var mW, d6, mX, n, i6, i7, by, bz, mY, mZ, am, an, z, d7, i8, d8 int32
	var i9, aE, aF, ja, jb, d9, jc, jd, ea, je, jf, jg, jh, ji, bA, m0 int32
	var jj, eb, jk, ec, jl, ed, jm, jn, jo, jp, jq, bB, jr, m1, bC, js int32
	var jt, ee, ef, bD, ju, jv, m2, bE, jw, jx, m3, bF, jy, jz, jA, jB int32
	var aG, jC, m4, bG, jD, eg, eh, bH, jE, jF, m5, bI, jG, jH, m6, bJ int32
	var jI, jJ, jK, V, jL, m7, m8, ei, m9, na, nb, nc, nd, ej, ek, jM int32
	var el, ne, nf, ng, nh, ni, nj, aH, em, en, eo, ep, eq, aI, bK, er int32
	var es, nk, nl, H, et, jN, nm, nn, no, eu, aJ, ev, jO, np, nq, nr int32
	var ew, ex, ey, jP, jQ, jR, jS, aK, jT, ez, jU, ns, nt, nu, eA, jV int32
	var jW, ao, aL, eB, jX, nv, nw, nx, eC, aM, eD, jY, ny, nz, nA, eE int32
	var eF, eG, jZ, j0, j1, j2, aN, j3, eH, j4, nB, nC, nD, eI, j5, j6 int32
	var ap, aO, eJ, nE, nF, nG, eK, bL, j7, nH, nI, nJ, eL, eM, eN, nK int32
	var nL, j8, o, q, eO, eP, nM, j9, ka, nN, kb, eQ, nO, bM, kc, bN int32
	var eR, eS, kd, ke, nP, nQ, eT, eU, eV, kf, nR, nS, eW, nT, nU, kg int32
	var kh, eX, bO, bP, D, eY, bQ, nV, nW, nX, aq, eZ, nY, p, ki, kj int32
	var bR, bS, nZ, n0, ar, as, A, e0, kk, e1, kl, aP, aQ, km, kn, e2 int32
	var ko, kp, e3, kq, kr, ks, kt, ku, bT, n1, kv, e4, kw, e5, kx, e6 int32
	var ky, kz, kA, kB, kC, bU, kD, n2, bV, kE, kF, e7, e8, bW, kG, kH int32
	var n3, bX, kI, kJ, n4, bY, kK, kL, kM, kN, aR, kO, n5, bZ, kP, e9 int32
	var fa, b0, kQ, kR, n6, b1, kS, kT, n7, b2, kU, kV, kW, W, kX, r int32
	var s, t, u, v, n8, n9, kY, oa, J, K, L, N, O, P, ob, oc int32
	var od, oe, b3, b4 int32
	i = 0
	kZ = m.G0
	e = kZ - 16
	m.G0 = e
	k0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k0 == i {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if X == 0 {
		goto q
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if k1 != 0 {
		goto O
	}
q:
	Fn15026(m)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	Fn15027(m, 8982390, 367, 8404534)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	fb = 0
	Fn15028(m, 10, 101, fb, fb)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	b3 = -1
	b4 = e
j:
	m.G0 = b4 + 16
	return b3
O:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b7 = b6 - 1
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if k5&4 != 0 {
		goto P
	}
	if b6 == 0 {
		goto Q
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(X)))
	ci = *(*int32)(unsafe.Add(a, uint32(k7+b7<<2)))
	fu = 0
	fv = 16
	cj = int32(uint32(ci) >> (uint(fv) % 32))
	if cj != 0 {
		goto R
	}
	fw = fu
S:
	if cj != 0 {
		goto T
	}
	ck = ci
U:
	cl = int32(uint32(ck) >> 8)
	if cl != 0 {
		goto V
	}
	fx = 0
W:
	if cl != 0 {
		goto X
	}
	cm = ck
Y:
	cn = int32(uint32(cm) >> 4)
	if cn != 0 {
		goto Z
	}
	fy = 0
aa:
	if cn != 0 {
		goto ab
	}
	co = cm
ac:
	cp = int32(uint32(co) >> 2)
	if cp != 0 {
		goto ad
	}
	fz = 0
ae:
	if cp != 0 {
		goto af
	}
	fA = co
ag:
	Y = b7<<5 | base.B2i32(ci != fu) | fw | fx | fy | fz + base.B2i32(1 < uint32(fA))
r:
	if Y == 160 {
		goto k
	}
	if Y == 224 {
		goto k
	}
	if Y == 256 {
		goto k
	}
	Fn15026(m)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	Fn15027(m, 8982390, 374, 8404534)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	fB = 0
	Fn15028(m, 10, 102, fB, fB)
	a = m.M
	la = m.ExcPending
	if la == 0 {
		b3 = -1
		b4 = e
		goto j
	}
a:
	return 0
k:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cq = 0
	cr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cs = cr - 1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	if lb&4 != 0 {
		goto ah
	}
	if cr == 0 {
		goto ai
	}
	ld = *(*int32)(unsafe.Add(a, uint32(at)))
	cD = *(*int32)(unsafe.Add(a, uint32(ld+cs<<2)))
	fU = 0
	fV = 16
	cE = int32(uint32(cD) >> (uint(fV) % 32))
	if cE != 0 {
		goto aj
	}
	fW = fU
ak:
	if cE != 0 {
		goto al
	}
	cF = cD
am:
	cG = int32(uint32(cF) >> 8)
	if cG != 0 {
		goto an
	}
	fX = 0
ao:
	if cG != 0 {
		goto ap
	}
	cH = cF
aq:
	cI = int32(uint32(cH) >> 4)
	if cI != 0 {
		goto ar
	}
	fY = 0
as:
	if cI != 0 {
		goto at
	}
	cJ = cH
au:
	cK = int32(uint32(cJ) >> 2)
	if cK != 0 {
		goto av
	}
	fZ = 0
aw:
	if cK != 0 {
		goto ax
	}
	f0 = cJ
ay:
	cL = cs<<5 | base.B2i32(cD != fU) | fW | fX | fY | fZ + base.B2i32(1 < uint32(f0))
s:
	if 10001 <= cL {
		goto az
	}
	d = Fn14407(m)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	c = Fn14407(m)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	g = Fn14407(m)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	b = Fn14379(m, 0)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if d == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	if c == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	if g == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	if b == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	f2 = e + 12
	f3 = e + 8
	if f2 != 0 {
		goto aA
	}
aB:
	if f3 != 0 {
		goto aC
	}
aD:
	Q = 0
	ln = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	if lo == Q {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	lp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+12))
	if lq != 0 {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cM = 0
	lr = m.G0
	j = lr - 16
	if aa != 0 {
		goto aE
	}
	f4 = cM
aF:
	if f4 == 0 {
		goto aG
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if ls&4 == 0 {
		goto aH
	}
aI:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab < ac {
		goto aJ
	}
	w = ac
aK:
	if w <= 0 {
		aX = cM
		goto aL
	}
	cN = aV
	f6 = cM
	cO = aU
	f7 = w
aM:
	au = *(*int32)(unsafe.Add(a, uint32(cN)))
	av = *(*int32)(unsafe.Add(a, uint32(cO)))
	f8 = au ^ av
	f9 = 31
	cP = (au - av ^ av | f8 ^ au) >> (uint(f9) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cP
	ga = -1
	gb = cP ^ ga
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gb
	cQ = (av ^ (au ^ (av - au) | f8)) >> (uint(f9) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cQ
	gc = cQ ^ ga
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gc
	gd = 1
	ge = gc&(cP|f6&gb) | cQ&gd
	gf = 4
	gg = f7 - gd
	if gg != 0 {
		cN = cN + gf
		f6 = ge
		cO = cO + gf
		f7 = gg
		goto aM
	}
	aX = ge
aL:
	if ab <= ac {
		aw = aX
		goto t
	}
	gq = ab - w
	if gq&1 != 0 {
		goto aN
	}
	cU = aX
	cV = w
aO:
	if gq == 1 {
		aw = cU
		goto t
	}
	aZ = aV + cV<<2
	gt = ab - cV
	gu = cU
aP:
	lw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if lw != 0 {
		goto aQ
	}
	a0 = -1
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a0
	gv = -1
	gw = a0 ^ gv
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gw
	lx = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if lx != 0 {
		goto aS
	}
	a1 = gv
aT:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a1
	gx = a1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gx
	gy = 1
	gz = gx&gy | a1&(gw&gy|gu&a0)
	gA = gt - 2
	if gA != 0 {
		aZ = aZ + 8
		gt = gA
		gu = gz
		goto aP
	}
	aw = gz
t:
	if ac <= ab {
		R = aw
		goto e
	}
	gB = ac - w
	if gB&1 != 0 {
		goto aU
	}
	cW = aw
	cX = w
aV:
	if gB == 1 {
		R = cW
		goto e
	}
	a3 = aU + cX<<2
	gD = ac - cX
	gE = cW
aW:
	lz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if lz != 0 {
		goto aX
	}
	a4 = -1
aY:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a4
	gF = -1
	gG = a4 ^ gF
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gG
	lA = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if lA != 0 {
		goto aZ
	}
	a5 = gF
a0:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a5
	gH = a5 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gH
	gI = gH | a5&(gG|gE&a4)
	gJ = gD - 2
	if gJ != 0 {
		a3 = a3 + 8
		gD = gJ
		gE = gI
		goto aW
	}
	R = gI
e:
	gK = R
a1:
	if 0 <= gK {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	if lC == 0 {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	lD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+12))
	if lE != 0 {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cY = 0
	lF = m.G0
	k = lF - 16
	if ae != 0 {
		goto a2
	}
	gL = cY
a3:
	if gL == 0 {
		goto a4
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if lG&4 == 0 {
		goto a5
	}
a6:
	af = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af < ag {
		goto a7
	}
	x = ag
a8:
	if x <= 0 {
		a9 = cY
		goto a9
	}
	cZ = a7
	gN = cY
	c0 = a6
	gO = x
ba:
	ax = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ay = *(*int32)(unsafe.Add(a, uint32(c0)))
	gP = ax ^ ay
	gQ = 31
	c1 = (ax - ay ^ ay | gP ^ ax) >> (uint(gQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c1
	gR = -1
	gS = c1 ^ gR
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gS
	c2 = (ay ^ (ax ^ (ay - ax) | gP)) >> (uint(gQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c2
	gT = c2 ^ gR
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gT
	gU = 1
	gV = gT&(c1|gN&gS) | c2&gU
	gW = 4
	gX = gO - gU
	if gX != 0 {
		cZ = cZ + gW
		gN = gV
		c0 = c0 + gW
		gO = gX
		goto ba
	}
	a9 = gV
a9:
	if af <= ag {
		az = a9
		goto u
	}
	g6 = af - x
	if g6&1 != 0 {
		goto bb
	}
	c6 = a9
	c7 = x
bc:
	if g6 == 1 {
		az = c6
		goto u
	}
	bb = a7 + c7<<2
	g9 = af - c7
	ha = c6
bd:
	lK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if lK != 0 {
		goto be
	}
	bc = -1
bf:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bc
	hb = -1
	hc = bc ^ hb
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hc
	lL = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	if lL != 0 {
		goto bg
	}
	bd = hb
bh:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bd
	hd = bd ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hd
	he = 1
	hf = hd&he | bd&(hc&he|ha&bc)
	hg = g9 - 2
	if hg != 0 {
		bb = bb + 8
		g9 = hg
		ha = hf
		goto bd
	}
	az = hf
u:
	if ag <= af {
		S = az
		goto f
	}
	hh = ag - x
	if hh&1 != 0 {
		goto bi
	}
	c8 = az
	c9 = x
bj:
	if hh == 1 {
		S = c8
		goto f
	}
	bf = a6 + c9<<2
	hj = ag - c9
	hk = c8
bk:
	lN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if lN != 0 {
		goto bl
	}
	bg = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bg
	hl = -1
	hm = bg ^ hl
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hm
	lO = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if lO != 0 {
		goto bn
	}
	bh = hl
bo:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	hn = bh ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hn
	ho = hn | bh&(hm|hk&bg)
	hp = hj - 2
	if hp != 0 {
		bf = bf + 8
		hj = hp
		hk = ho
		goto bk
	}
	S = ho
f:
	hq = S
bp:
	if 0 <= hq {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	lP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	lR = Fn14463(m, c, lP, lQ, b)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if lR == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	hr = int32(uint32(Y) >> 3)
	if l1 < hr {
		goto bq
	}
	hs = hr
br:
	lT = Fn14416(m, l0, hs, d)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	lW = Fn14458(m, d, d, c, lV, b)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if lW == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	lY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	l4 = Fn14458(m, c, lY, c, lZ, b)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	if l4 == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+72)))
	if l6&1 != 0 {
		goto bs
	}
	aA = 0
bt:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ma = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	hu = *(*int32)(unsafe.Add(a, uint32(ma)+16))
	if hu != 0 {
		goto bu
	}
	md = m.G0
	I = md - 256
	m.G0 = I
	me = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if me <= 0 {
		goto bv
	}
	mf = *(*int32)(unsafe.Add(a, uint32(h)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	hv = mg & 1
bw:
	if hv == 0 {
		goto bx
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = db - 1
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if mk&4 != 0 {
		goto by
	}
	if db == 0 {
		goto bz
	}
	mm = *(*int32)(unsafe.Add(a, uint32(d)))
	dn = *(*int32)(unsafe.Add(a, uint32(mm+dc<<2)))
	hP = 0
	hQ = 16
	do = int32(uint32(dn) >> (uint(hQ) % 32))
	if do != 0 {
		goto bA
	}
	hR = hP
bB:
	if do != 0 {
		goto bC
	}
	dp = dn
bD:
	dq = int32(uint32(dp) >> 8)
	if dq != 0 {
		goto bE
	}
	hS = 0
bF:
	if dq != 0 {
		goto bG
	}
	dr = dp
bH:
	ds = int32(uint32(dr) >> 4)
	if ds != 0 {
		goto bI
	}
	hT = 0
bJ:
	if ds != 0 {
		goto bK
	}
	dt = dr
bL:
	du = int32(uint32(dt) >> 2)
	if du != 0 {
		goto bM
	}
	hU = 0
bN:
	if du != 0 {
		goto bO
	}
	hV = dt
bP:
	E = dc<<5 | base.B2i32(dn != hP) | hR | hS | hT | hU + base.B2i32(1 < uint32(hV))
v:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = dw - 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if mn&4 != 0 {
		goto bQ
	}
	if dw == 0 {
		goto bR
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)))
	dI = *(*int32)(unsafe.Add(a, uint32(mp+dx<<2)))
	ie = 0
	ig = 16
	dJ = int32(uint32(dI) >> (uint(ig) % 32))
	if dJ != 0 {
		goto bS
	}
	ih = ie
bT:
	if dJ != 0 {
		goto bU
	}
	dK = dI
bV:
	dL = int32(uint32(dK) >> 8)
	if dL != 0 {
		goto bW
	}
	ii = 0
bX:
	if dL != 0 {
		goto bY
	}
	dM = dK
bZ:
	dN = int32(uint32(dM) >> 4)
	if dN != 0 {
		goto b0
	}
	ij = 0
b1:
	if dN != 0 {
		goto b2
	}
	dO = dM
b3:
	dP = int32(uint32(dO) >> 2)
	if dP != 0 {
		goto b4
	}
	ik = 0
b5:
	if dP != 0 {
		goto b6
	}
	il = dO
b7:
	F = dx<<5 | base.B2i32(dI != ie) | ih | ii | ij | ik + base.B2i32(1 < uint32(il))
w:
	if E|F == 0 {
		goto b8
	}
	Fn14384(m, b)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	bk = Fn14386(m, b)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	G = Fn14386(m, b)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	ah = Fn14386(m, b)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+128)) = ah
	T = Fn14386(m, b)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T
	if T == 0 {
		o = i
		q = i
		goto b
	}
	if aA == 0 {
		goto b9
	}
	f = aA
ca:
	im = 6
	if 671 < E {
		ai = im
		goto l
	}
	if 239 < E {
		ai = 5
		goto l
	}
	if 79 < E {
		ai = 4
		goto l
	}
	if 23 < E {
		goto cb
	}
	in = 1
cc:
	ai = in
l:
	if 671 < F {
		aj = im
		goto m
	}
	if 239 < F {
		goto cd
	}
	if 79 < F {
		goto ce
	}
	if 23 < F {
		goto cf
	}
	io = 1
cg:
	aj = io
m:
	mA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if mA == 0 {
		goto ch
	}
ci:
	mL = Fn14396(m, 0, ah, C, h, b)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if mL == 0 {
		o = i
		q = f
		goto b
	}
	d2 = ah
cj:
	mN = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	if mN == 0 {
		goto x
	}
	mO = Fn14441(m, ah, d2, f, b)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if mO == 0 {
		o = i
		q = f
		goto b
	}
	if 2 <= uint32(ai) {
		goto ck
	}
cl:
	mW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if mW == 0 {
		goto cm
	}
cn:
	m7 = Fn14396(m, 0, T, B, h, b)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if m7 == 0 {
		goto n
	}
	ei = T
co:
	m9 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if m9 == 0 {
		goto x
	}
	na = Fn14441(m, T, ei, f, b)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if na == 0 {
		o = i
		q = f
		goto b
	}
	if 2 <= uint32(aj) {
		goto cp
	}
cq:
	ni = Fn14441(m, G, 23346280, f, b)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if ni == 0 {
		o = i
		q = f
		goto b
	}
	if F < E {
		goto cr
	}
	aH = F
cs:
	if 0 < aH {
		goto ct
	}
cu:
	nK = Fn14468(m, g, G, f, b)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	o = base.B2i32(nK != 0)
	q = f
b:
	if aA != 0 {
		j9 = o
		goto cv
	}
	eO = o
	eP = q
y:
	Fn14472(m, eP)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	j9 = eO
cv:
	if b != 0 {
		goto cw
	}
z:
	eX = j9
A:
	m.G0 = I + 256
	if eX == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	bO = b
	bP = e
	D = d
	eY = c
	bQ = g
cx:
	nV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	nW = Fn14396(m, 0, D, bQ, nV, bO)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	if nW == 0 {
		r = bO
		s = bP
		t = D
		u = eY
		v = bQ
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	eZ = 0
	nY = m.G0
	p = nY - 16
	if aq != 0 {
		goto cy
	}
	ki = eZ
cz:
	if ki == 0 {
		goto cA
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if nZ&4 == 0 {
		goto cB
	}
cC:
	ar = *(*int32)(unsafe.Add(a, uint32(D)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar < as {
		goto cD
	}
	A = as
cE:
	if A <= 0 {
		bU = eZ
		goto cF
	}
	e0 = bS
	kk = eZ
	e1 = bR
	kl = A
cG:
	aP = *(*int32)(unsafe.Add(a, uint32(e0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e1)))
	km = aP ^ aQ
	kn = 31
	e2 = (aP - aQ ^ aQ | km ^ aP) >> (uint(kn) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e2
	ko = -1
	kp = e2 ^ ko
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kp
	e3 = (aQ ^ (aP ^ (aQ - aP) | km)) >> (uint(kn) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e3
	kq = e3 ^ ko
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kq
	kr = 1
	ks = kq&(e2|kk&kp) | e3&kr
	kt = 4
	ku = kl - kr
	if ku != 0 {
		e0 = e0 + kt
		kk = ks
		e1 = e1 + kt
		kl = ku
		goto cG
	}
	bU = ks
cF:
	if ar <= as {
		aR = bU
		goto B
	}
	kD = ar - A
	if kD&1 != 0 {
		goto cH
	}
	e7 = bU
	e8 = A
cI:
	if kD == 1 {
		aR = e7
		goto B
	}
	bW = bS + e8<<2
	kG = ar - e8
	kH = e7
cJ:
	n3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if n3 != 0 {
		goto cK
	}
	bX = -1
cL:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bX
	kI = -1
	kJ = bX ^ kI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kJ
	n4 = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if n4 != 0 {
		goto cM
	}
	bY = kI
cN:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bY
	kK = bY ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kK
	kL = 1
	kM = kK&kL | bY&(kJ&kL|kH&bX)
	kN = kG - 2
	if kN != 0 {
		bW = bW + 8
		kG = kN
		kH = kM
		goto cJ
	}
	aR = kM
B:
	if as <= ar {
		W = aR
		goto g
	}
	kO = as - A
	if kO&1 != 0 {
		goto cO
	}
	e9 = aR
	fa = A
cP:
	if kO == 1 {
		W = e9
		goto g
	}
	b0 = bR + fa<<2
	kQ = as - fa
	kR = e9
cQ:
	n6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if n6 != 0 {
		goto cR
	}
	b1 = -1
cS:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b1
	kS = -1
	kT = b1 ^ kS
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kT
	n7 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	if n7 != 0 {
		goto cT
	}
	b2 = kS
cU:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b2
	kU = b2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kU
	kV = kU | b2&(kT|kR&b1)
	kW = kQ - 2
	if kW != 0 {
		b0 = b0 + 8
		kQ = kW
		kR = kV
		goto cQ
	}
	W = kV
g:
	kX = W
cV:
	J = base.B2i32(kX == 0)
	K = bO
	L = bP
	N = D
	O = eY
	P = bQ
d:
	Fn14383(m, K)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	Fn14406(m, N)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	Fn14406(m, O)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	Fn14406(m, P)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	b3 = J
	b4 = L
	goto j
P:
	fc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 0 < fc {
		goto cW
	}
	fs = b5
cX:
	if b6 != 0 {
		goto cY
	}
	ft = 0
cZ:
	Y = ft
	goto r
cW:
	k6 = *(*int32)(unsafe.Add(a, uint32(X)))
	b8 = k6
	aS = b7
	fd = b5
	fe = fc
	ff = b5
c0:
	if aS != 0 {
		goto c1
	}
	b9 = -1
c2:
	fg = 0
	fh = 16
	ca = *(*int32)(unsafe.Add(a, uint32(b8)))
	cb = int32(uint32(ca) >> (uint(fh) % 32))
	if cb != 0 {
		goto c3
	}
	fi = fg
c4:
	fj = 0
	if cb != 0 {
		goto c5
	}
	cc = ca
c6:
	cd = int32(uint32(cc) >> 8)
	if cd != 0 {
		goto c7
	}
	fk = fj
c8:
	if cd != 0 {
		goto c9
	}
	ce = cc
da:
	cf = int32(uint32(ce) >> 4)
	if cf != 0 {
		goto db
	}
	fl = 0
dc:
	if cf != 0 {
		goto dd
	}
	cg = ce
de:
	ch = int32(uint32(cg) >> 2)
	if ch != 0 {
		goto df
	}
	fm = 0
dg:
	if ch != 0 {
		goto dh
	}
	fn = cg
di:
	if aS != 0 {
		goto dj
	}
	fo = fi | base.B2i32(ca != fj) | fk | fl | fm + base.B2i32(1 < uint32(fn))
dk:
	fp = (b9^-1)&32 + fd + fo
	fq = 1
	fr = fe - fq
	if fr != 0 {
		b8 = b8 + 4
		aS = aS - fq
		fd = fp
		fe = fr
		ff = b9
		goto c0
	}
	fs = fp
	goto cX
c1:
	b9 = ff
	goto c2
c3:
	fi = fh
	goto c4
c5:
	cc = cb
	goto c6
c7:
	fk = 8
	goto c8
c9:
	ce = cd
	goto da
db:
	fl = 4
	goto dc
dd:
	cg = cf
	goto de
df:
	fm = 2
	goto dg
dh:
	fn = ch
	goto di
dj:
	fo = fg
	goto dk
cY:
	ft = fs
	goto cZ
Q:
	Y = 0
	goto r
R:
	fw = fv
	goto S
T:
	ck = cj
	goto U
V:
	fx = 8
	goto W
X:
	cm = cl
	goto Y
Z:
	fy = 4
	goto aa
ab:
	co = cn
	goto ac
ad:
	fz = 2
	goto ae
af:
	fA = cp
	goto ag
ah:
	fC = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if 0 < fC {
		goto dl
	}
	fS = cq
dm:
	if cr != 0 {
		goto dn
	}
	fT = 0
do:
	cL = fT
	goto s
dl:
	lc = *(*int32)(unsafe.Add(a, uint32(at)))
	ct = lc
	aT = cs
	fD = cq
	fE = fC
	fF = cq
dp:
	if aT != 0 {
		goto dq
	}
	cu = -1
dr:
	fG = 0
	fH = 16
	cv = *(*int32)(unsafe.Add(a, uint32(ct)))
	cw = int32(uint32(cv) >> (uint(fH) % 32))
	if cw != 0 {
		goto ds
	}
	fI = fG
dt:
	fJ = 0
	if cw != 0 {
		goto du
	}
	cx = cv
dv:
	cy = int32(uint32(cx) >> 8)
	if cy != 0 {
		goto dw
	}
	fK = fJ
dx:
	if cy != 0 {
		goto dy
	}
	cz = cx
dz:
	cA = int32(uint32(cz) >> 4)
	if cA != 0 {
		goto dA
	}
	fL = 0
dB:
	if cA != 0 {
		goto dC
	}
	cB = cz
dD:
	cC = int32(uint32(cB) >> 2)
	if cC != 0 {
		goto dE
	}
	fM = 0
dF:
	if cC != 0 {
		goto dG
	}
	fN = cB
dH:
	if aT != 0 {
		goto dI
	}
	fO = fI | base.B2i32(cv != fJ) | fK | fL | fM + base.B2i32(1 < uint32(fN))
dJ:
	fP = (cu^-1)&32 + fD + fO
	fQ = 1
	fR = fE - fQ
	if fR != 0 {
		ct = ct + 4
		aT = aT - fQ
		fD = fP
		fE = fR
		fF = cu
		goto dp
	}
	fS = fP
	goto dm
dq:
	cu = fF
	goto dr
ds:
	fI = fH
	goto dt
du:
	cx = cw
	goto dv
dw:
	fK = 8
	goto dx
dy:
	cz = cy
	goto dz
dA:
	fL = 4
	goto dB
dC:
	cB = cA
	goto dD
dE:
	fM = 2
	goto dF
dG:
	fN = cC
	goto dH
dI:
	fO = fG
	goto dJ
dn:
	fT = fS
	goto do
ai:
	cL = 0
	goto s
aj:
	fW = fV
	goto ak
al:
	cF = cE
	goto am
an:
	fX = 8
	goto ao
ap:
	cH = cG
	goto aq
ar:
	fY = 4
	goto as
at:
	cJ = cI
	goto au
av:
	fZ = 2
	goto aw
ax:
	f0 = cK
	goto ay
az:
	Fn15026(m)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	Fn15027(m, 8982390, 379, 8404534)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	f1 = 0
	Fn15028(m, 10, 103, f1, f1)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	b3 = -1
	b4 = e
	goto j
c:
	Fn15026(m)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	Fn15027(m, 8982390, 453, 8404534)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	kY = 0
	Fn15028(m, 10, 524291, kY, kY)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	J = -1
	K = r
	L = s
	N = t
	O = u
	P = v
	goto d
aA:
	ll = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = ll
	goto aB
aC:
	lm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(f3))) = lm
	goto aD
aE:
	f4 = Z
	goto aF
aG:
	f5 = 0
	gK = base.B2i32(aa == f5) - base.B2i32(Z == f5)
	goto a1
dK:
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gh = aW - lu
	if gh != 0 {
		R = gh
		goto e
	}
	cR = 0
	if aW <= cR {
		R = cR
		goto e
	}
	gi = aW<<2 - 4
	cS = gi + aU
	gj = aW + 1
	cT = aV + gi
dL:
	gk = *(*int32)(unsafe.Add(a, uint32(cT)))
	gl = *(*int32)(unsafe.Add(a, uint32(cS)))
	if gk == gl {
		goto dM
	}
	if uint32(gl) < uint32(gk) {
		goto dN
	}
	gp = -1
dO:
	R = gp
	goto e
aH:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if lt&4 == 0 {
		goto dK
	}
	goto aI
aJ:
	w = ab
	goto aK
dM:
	gm = 4
	gn = gj - 1
	if 2 <= gn {
		cS = cS - gm
		gj = gn
		cT = cT - gm
		goto dL
	}
	R = cR
	goto e
dN:
	gp = 1
	goto dO
aN:
	lv = *(*int32)(unsafe.Add(a, uint32(aV+w<<2)))
	if lv != 0 {
		goto dP
	}
	aY = -1
dQ:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	gr = aY ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gr
	gs = 1
	cU = gr&gs | aY&aX
	cV = w + gs
	goto aO
dP:
	aY = 0
	goto dQ
aQ:
	a0 = 0
	goto aR
aS:
	a1 = 0
	goto aT
aU:
	ly = *(*int32)(unsafe.Add(a, uint32(aU+w<<2)))
	if ly != 0 {
		goto dR
	}
	a2 = -1
dS:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	gC = a2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gC
	cW = gC | a2&aw
	cX = w + 1
	goto aV
dR:
	a2 = 0
	goto dS
aX:
	a4 = 0
	goto aY
aZ:
	a5 = 0
	goto a0
a2:
	gL = ad
	goto a3
a4:
	gM = 0
	hq = base.B2i32(ae == gM) - base.B2i32(ad == gM)
	goto bp
dT:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gY = a8 - lI
	if gY != 0 {
		S = gY
		goto f
	}
	c3 = 0
	if a8 <= c3 {
		S = c3
		goto f
	}
	gZ = a8<<2 - 4
	c4 = gZ + a6
	g0 = a8 + 1
	c5 = a7 + gZ
dU:
	g1 = *(*int32)(unsafe.Add(a, uint32(c5)))
	g2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if g1 == g2 {
		goto dV
	}
	if uint32(g2) < uint32(g1) {
		goto dW
	}
	g5 = -1
dX:
	S = g5
	goto f
a5:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if lH&4 == 0 {
		goto dT
	}
	goto a6
a7:
	x = af
	goto a8
dV:
	g3 = 4
	g4 = g0 - 1
	if 2 <= g4 {
		c4 = c4 - g3
		g0 = g4
		c5 = c5 - g3
		goto dU
	}
	S = c3
	goto f
dW:
	g5 = 1
	goto dX
bb:
	lJ = *(*int32)(unsafe.Add(a, uint32(a7+x<<2)))
	if lJ != 0 {
		goto dY
	}
	ba = -1
dZ:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ba
	g7 = ba ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g7
	g8 = 1
	c6 = g7&g8 | ba&a9
	c7 = x + g8
	goto bc
dY:
	ba = 0
	goto dZ
be:
	bc = 0
	goto bf
bg:
	bd = 0
	goto bh
bi:
	lM = *(*int32)(unsafe.Add(a, uint32(a6+x<<2)))
	if lM != 0 {
		goto d0
	}
	be = -1
d1:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = be
	hi = be ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hi
	c8 = hi | be&az
	c9 = x + 1
	goto bj
d0:
	be = 0
	goto d1
bl:
	bg = 0
	goto bm
bn:
	bh = 0
	goto bo
bq:
	hs = l1
	goto br
bs:
	l7 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	l8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ht = Fn14475(m, l3+76, l7, l8, b)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if ht == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	aA = ht
	goto bt
bu:
	mb = m.T0[hu].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l3, g, C, d, B, c, h, b, aA)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if mb != 0 {
		bO = b
		bP = e
		D = d
		eY = c
		bQ = g
		goto cx
	}
	r = b
	s = e
	t = d
	u = c
	v = g
	goto c
bv:
	hv = 0
	goto bw
bx:
	Fn15026(m)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	Fn15027(m, 8990030, 35, 8456821)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	hw = 0
	Fn15028(m, 3, 102, hw, hw)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	eX = i
	goto A
by:
	hx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < hx {
		goto d2
	}
	hN = da
d3:
	if db != 0 {
		goto d4
	}
	hO = 0
d5:
	E = hO
	goto v
d2:
	ml = *(*int32)(unsafe.Add(a, uint32(d)))
	dd = ml
	bi = dc
	hy = da
	hz = hx
	hA = da
d6:
	if bi != 0 {
		goto d7
	}
	de = -1
d8:
	hB = 0
	hC = 16
	df = *(*int32)(unsafe.Add(a, uint32(dd)))
	dg = int32(uint32(df) >> (uint(hC) % 32))
	if dg != 0 {
		goto d9
	}
	hD = hB
ea:
	hE = 0
	if dg != 0 {
		goto eb
	}
	dh = df
ec:
	di = int32(uint32(dh) >> 8)
	if di != 0 {
		goto ed
	}
	hF = hE
ee:
	if di != 0 {
		goto ef
	}
	dj = dh
eg:
	dk = int32(uint32(dj) >> 4)
	if dk != 0 {
		goto eh
	}
	hG = 0
ei:
	if dk != 0 {
		goto ej
	}
	dl = dj
ek:
	dm = int32(uint32(dl) >> 2)
	if dm != 0 {
		goto el
	}
	hH = 0
em:
	if dm != 0 {
		goto en
	}
	hI = dl
eo:
	if bi != 0 {
		goto ep
	}
	hJ = hD | base.B2i32(df != hE) | hF | hG | hH + base.B2i32(1 < uint32(hI))
eq:
	hK = (de^-1)&32 + hy + hJ
	hL = 1
	hM = hz - hL
	if hM != 0 {
		dd = dd + 4
		bi = bi - hL
		hy = hK
		hz = hM
		hA = de
		goto d6
	}
	hN = hK
	goto d3
d7:
	de = hA
	goto d8
d9:
	hD = hC
	goto ea
eb:
	dh = dg
	goto ec
ed:
	hF = 8
	goto ee
ef:
	dj = di
	goto eg
eh:
	hG = 4
	goto ei
ej:
	dl = dk
	goto ek
el:
	hH = 2
	goto em
en:
	hI = dm
	goto eo
ep:
	hJ = hB
	goto eq
d4:
	hO = hN
	goto d5
bz:
	E = 0
	goto v
bA:
	hR = hQ
	goto bB
bC:
	dp = do
	goto bD
bE:
	hS = 8
	goto bF
bG:
	dr = dq
	goto bH
bI:
	hT = 4
	goto bJ
bK:
	dt = ds
	goto bL
bM:
	hU = 2
	goto bN
bO:
	hV = du
	goto bP
bQ:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < hW {
		goto er
	}
	ic = dv
es:
	if dw != 0 {
		goto et
	}
	id = 0
eu:
	F = id
	goto w
er:
	mo = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = mo
	bj = dx
	hX = dv
	hY = hW
	hZ = dv
ev:
	if bj != 0 {
		goto ew
	}
	dz = -1
ex:
	h0 = 0
	h1 = 16
	dA = *(*int32)(unsafe.Add(a, uint32(dy)))
	dB = int32(uint32(dA) >> (uint(h1) % 32))
	if dB != 0 {
		goto ey
	}
	h2 = h0
ez:
	h3 = 0
	if dB != 0 {
		goto eA
	}
	dC = dA
eB:
	dD = int32(uint32(dC) >> 8)
	if dD != 0 {
		goto eC
	}
	h4 = h3
eD:
	if dD != 0 {
		goto eE
	}
	dE = dC
eF:
	dF = int32(uint32(dE) >> 4)
	if dF != 0 {
		goto eG
	}
	h5 = 0
eH:
	if dF != 0 {
		goto eI
	}
	dG = dE
eJ:
	dH = int32(uint32(dG) >> 2)
	if dH != 0 {
		goto eK
	}
	h6 = 0
eL:
	if dH != 0 {
		goto eM
	}
	h7 = dG
eN:
	if bj != 0 {
		goto eO
	}
	h8 = h2 | base.B2i32(dA != h3) | h4 | h5 | h6 + base.B2i32(1 < uint32(h7))
eP:
	h9 = (dz^-1)&32 + hX + h8
	ia = 1
	ib = hY - ia
	if ib != 0 {
		dy = dy + 4
		bj = bj - ia
		hX = h9
		hY = ib
		hZ = dz
		goto ev
	}
	ic = h9
	goto es
ew:
	dz = hZ
	goto ex
ey:
	h2 = h1
	goto ez
eA:
	dC = dB
	goto eB
eC:
	h4 = 8
	goto eD
eE:
	dE = dD
	goto eF
eG:
	h5 = 4
	goto eH
eI:
	dG = dF
	goto eJ
eK:
	h6 = 2
	goto eL
eM:
	h7 = dH
	goto eN
eO:
	h8 = h0
	goto eP
et:
	id = ic
	goto eu
bR:
	F = 0
	goto w
bS:
	ih = ig
	goto bT
bU:
	dK = dJ
	goto bV
bW:
	ii = 8
	goto bX
bY:
	dM = dL
	goto bZ
b0:
	ij = 4
	goto b1
b2:
	dO = dN
	goto b3
b4:
	ik = 2
	goto b5
b6:
	il = dP
	goto b7
b8:
	mq = Fn14415(m, g, 1)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	eX = mq
	goto A
b9:
	bl = Fn14471(m)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if bl == 0 {
		goto eQ
	}
	my = Fn14473(m, bl, h, b)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my == 0 {
		eO = i
		eP = bl
		goto y
	}
	f = bl
	goto ca
eQ:
	eO = i
	eP = 0
	goto y
cb:
	in = 3
	goto cc
cd:
	aj = 5
	goto m
ce:
	aj = 4
	goto m
cf:
	io = 3
	goto cg
ch:
	dQ = 0
	mB = m.G0
	l = mB - 16
	if h != 0 {
		goto eR
	}
	ip = dQ
eS:
	if ip == 0 {
		goto eT
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if mC&4 == 0 {
		goto eU
	}
eV:
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ak < al {
		goto eW
	}
	y = al
eX:
	if y <= 0 {
		bp = dQ
		goto eY
	}
	dR = bn
	ir = dQ
	dS = bm
	is = y
eZ:
	aB = *(*int32)(unsafe.Add(a, uint32(dR)))
	aC = *(*int32)(unsafe.Add(a, uint32(dS)))
	it = aB ^ aC
	iu = 31
	dT = (aB - aC ^ aC | it ^ aB) >> (uint(iu) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dT
	iv = -1
	iw = dT ^ iv
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iw
	dU = (aC ^ (aB ^ (aC - aB) | it)) >> (uint(iu) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dU
	ix = dU ^ iv
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ix
	iy = 1
	iz = ix&(dT|ir&iw) | dU&iy
	iA = 4
	iB = is - iy
	if iB != 0 {
		dR = dR + iA
		ir = iz
		dS = dS + iA
		is = iB
		goto eZ
	}
	bp = iz
eY:
	if ak <= al {
		aD = bp
		goto C
	}
	iK = ak - y
	if iK&1 != 0 {
		goto e0
	}
	dY = bp
	dZ = y
e1:
	if iK == 1 {
		aD = dY
		goto C
	}
	br = bn + dZ<<2
	iN = ak - dZ
	iO = dY
e2:
	mG = *(*int32)(unsafe.Add(a, uint32(br)))
	if mG != 0 {
		goto e3
	}
	bs = -1
e4:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bs
	iP = -1
	iQ = bs ^ iP
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iQ
	mH = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if mH != 0 {
		goto e5
	}
	bt = iP
e6:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bt
	iR = bt ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iR
	iS = 1
	iT = iR&iS | bt&(iQ&iS|iO&bs)
	iU = iN - 2
	if iU != 0 {
		br = br + 8
		iN = iU
		iO = iT
		goto e2
	}
	aD = iT
C:
	if al <= ak {
		U = aD
		goto h
	}
	iV = al - y
	if iV&1 != 0 {
		goto e7
	}
	d0 = aD
	d1 = y
e8:
	if iV == 1 {
		U = d0
		goto h
	}
	bv = bm + d1<<2
	iX = al - d1
	iY = d0
e9:
	mJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if mJ != 0 {
		goto fa
	}
	bw = -1
fb:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bw
	iZ = -1
	i0 = bw ^ iZ
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i0
	mK = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	if mK != 0 {
		goto fc
	}
	bx = iZ
fd:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bx
	i1 = bx ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i1
	i2 = i1 | bx&(i0|iY&bw)
	i3 = iX - 2
	if i3 != 0 {
		bv = bv + 8
		iX = i3
		iY = i2
		goto e9
	}
	U = i2
h:
	i4 = U
fe:
	if i4 < 0 {
		d2 = C
		goto cj
	}
	goto ci
eR:
	ip = C
	goto eS
eT:
	iq = 0
	i4 = base.B2i32(h == iq) - base.B2i32(C == iq)
	goto fe
ff:
	bo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iC = bo - mE
	if iC != 0 {
		U = iC
		goto h
	}
	dV = 0
	if bo <= dV {
		U = dV
		goto h
	}
	iD = bo<<2 - 4
	dW = iD + bm
	iE = bo + 1
	dX = bn + iD
fg:
	iF = *(*int32)(unsafe.Add(a, uint32(dX)))
	iG = *(*int32)(unsafe.Add(a, uint32(dW)))
	if iF == iG {
		goto fh
	}
	if uint32(iG) < uint32(iF) {
		goto fi
	}
	iJ = -1
fj:
	U = iJ
	goto h
eU:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if mD&4 == 0 {
		goto ff
	}
	goto eV
eW:
	y = ak
	goto eX
fh:
	iH = 4
	iI = iE - 1
	if 2 <= iI {
		dW = dW - iH
		iE = iI
		dX = dX - iH
		goto fg
	}
	U = dV
	goto h
fi:
	iJ = 1
	goto fj
e0:
	mF = *(*int32)(unsafe.Add(a, uint32(bn+y<<2)))
	if mF != 0 {
		goto fk
	}
	bq = -1
fl:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bq
	iL = bq ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iL
	iM = 1
	dY = iL&iM | bq&bp
	dZ = y + iM
	goto e1
fk:
	bq = 0
	goto fl
e3:
	bs = 0
	goto e4
e5:
	bt = 0
	goto e6
e7:
	mI = *(*int32)(unsafe.Add(a, uint32(bm+y<<2)))
	if mI != 0 {
		goto fm
	}
	bu = -1
fn:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bu
	iW = bu ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iW
	d0 = iW | bu&aD
	d1 = y + 1
	goto e8
fm:
	bu = 0
	goto fn
fa:
	bw = 0
	goto fb
fc:
	bx = 0
	goto fd
x:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j8
	o = 1
	q = f
	goto b
ck:
	mQ = Fn14465(m, bk, ah, ah, f, b)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if mQ == 0 {
		o = i
		q = f
		goto b
	}
	d3 = I + 128
	d4 = 2
fo:
	i5 = d3 + 4
	d5 = Fn14386(m, b)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i5))) = d5
	if d5 == 0 {
		o = i
		q = f
		goto b
	}
	mT = *(*int32)(unsafe.Add(a, uint32(d3)))
	mU = Fn14465(m, d5, mT, bk, f, b)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if mU == 0 {
		o = i
		q = f
		goto b
	}
	if int32(uint32(d4)>>(uint(ai-1)%32)) == 0 {
		d3 = i5
		d4 = d4 + 1
		goto fo
	}
	goto cl
n:
	o = 0
	q = f
	goto b
cm:
	d6 = 0
	mX = m.G0
	n = mX - 16
	if h != 0 {
		goto fp
	}
	i6 = d6
fq:
	if i6 == 0 {
		goto fr
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if mY&4 == 0 {
		goto fs
	}
ft:
	am = *(*int32)(unsafe.Add(a, uint32(B)+4))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if am < an {
		goto fu
	}
	z = an
fv:
	if z <= 0 {
		bB = d6
		goto fw
	}
	d7 = bz
	i8 = d6
	d8 = by
	i9 = z
fx:
	aE = *(*int32)(unsafe.Add(a, uint32(d7)))
	aF = *(*int32)(unsafe.Add(a, uint32(d8)))
	ja = aE ^ aF
	jb = 31
	d9 = (aE - aF ^ aF | ja ^ aE) >> (uint(jb) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d9
	jc = -1
	jd = d9 ^ jc
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jd
	ea = (aF ^ (aE ^ (aF - aE) | ja)) >> (uint(jb) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ea
	je = ea ^ jc
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = je
	jf = 1
	jg = je&(d9|i8&jd) | ea&jf
	jh = 4
	ji = i9 - jf
	if ji != 0 {
		d7 = d7 + jh
		i8 = jg
		d8 = d8 + jh
		i9 = ji
		goto fx
	}
	bB = jg
fw:
	if am <= an {
		aG = bB
		goto D
	}
	jr = am - z
	if jr&1 != 0 {
		goto fy
	}
	ee = bB
	ef = z
fz:
	if jr == 1 {
		aG = ee
		goto D
	}
	bD = bz + ef<<2
	ju = am - ef
	jv = ee
fA:
	m2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if m2 != 0 {
		goto fB
	}
	bE = -1
fC:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bE
	jw = -1
	jx = bE ^ jw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jx
	m3 = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if m3 != 0 {
		goto fD
	}
	bF = jw
fE:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bF
	jy = bF ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jy
	jz = 1
	jA = jy&jz | bF&(jx&jz|jv&bE)
	jB = ju - 2
	if jB != 0 {
		bD = bD + 8
		ju = jB
		jv = jA
		goto fA
	}
	aG = jA
D:
	if an <= am {
		V = aG
		goto i
	}
	jC = an - z
	if jC&1 != 0 {
		goto fF
	}
	eg = aG
	eh = z
fG:
	if jC == 1 {
		V = eg
		goto i
	}
	bH = by + eh<<2
	jE = an - eh
	jF = eg
fH:
	m5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if m5 != 0 {
		goto fI
	}
	bI = -1
fJ:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bI
	jG = -1
	jH = bI ^ jG
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jH
	m6 = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if m6 != 0 {
		goto fK
	}
	bJ = jG
fL:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bJ
	jI = bJ ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jI
	jJ = jI | bJ&(jH|jF&bI)
	jK = jE - 2
	if jK != 0 {
		bH = bH + 8
		jE = jK
		jF = jJ
		goto fH
	}
	V = jJ
i:
	jL = V
fM:
	if jL < 0 {
		ei = B
		goto co
	}
	goto cn
fp:
	i6 = B
	goto fq
fr:
	i7 = 0
	jL = base.B2i32(h == i7) - base.B2i32(B == i7)
	goto fM
fN:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jj = bA - m0
	if jj != 0 {
		V = jj
		goto i
	}
	eb = 0
	if bA <= eb {
		V = eb
		goto i
	}
	jk = bA<<2 - 4
	ec = jk + by
	jl = bA + 1
	ed = bz + jk
fO:
	jm = *(*int32)(unsafe.Add(a, uint32(ed)))
	jn = *(*int32)(unsafe.Add(a, uint32(ec)))
	if jm == jn {
		goto fP
	}
	if uint32(jn) < uint32(jm) {
		goto fQ
	}
	jq = -1
fR:
	V = jq
	goto i
fs:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if mZ&4 == 0 {
		goto fN
	}
	goto ft
fu:
	z = am
	goto fv
fP:
	jo = 4
	jp = jl - 1
	if 2 <= jp {
		ec = ec - jo
		jl = jp
		ed = ed - jo
		goto fO
	}
	V = eb
	goto i
fQ:
	jq = 1
	goto fR
fy:
	m1 = *(*int32)(unsafe.Add(a, uint32(bz+z<<2)))
	if m1 != 0 {
		goto fS
	}
	bC = -1
fT:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bC
	js = bC ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = js
	jt = 1
	ee = js&jt | bC&bB
	ef = z + jt
	goto fz
fS:
	bC = 0
	goto fT
fB:
	bE = 0
	goto fC
fD:
	bF = 0
	goto fE
fF:
	m4 = *(*int32)(unsafe.Add(a, uint32(by+z<<2)))
	if m4 != 0 {
		goto fU
	}
	bG = -1
fV:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bG
	jD = bG ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jD
	eg = jD | bG&aG
	eh = z + 1
	goto fG
fU:
	bG = 0
	goto fV
fI:
	bI = 0
	goto fJ
fK:
	bJ = 0
	goto fL
cp:
	nc = Fn14465(m, bk, T, T, f, b)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if nc == 0 {
		o = i
		q = f
		goto b
	}
	ej = I
	ek = 2
fW:
	jM = ej + 4
	el = Fn14386(m, b)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = el
	if el == 0 {
		o = i
		q = f
		goto b
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ej)))
	ng = Fn14465(m, el, nf, bk, f, b)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if ng == 0 {
		o = i
		q = f
		goto b
	}
	if int32(uint32(ek)>>(uint(aj-1)%32)) == 0 {
		ej = jM
		ek = ek + 1
		goto fW
	}
	goto cq
cr:
	aH = E
	goto cs
ct:
	em = 0
	en = aH - aj
	eo = em
	ep = aH - ai
	eq = i
	aI = aH
	bK = 1
	er = em
	es = em
fX:
	if bK == 0 {
		goto fY
	}
fZ:
	H = aI - 1
	if eq != 0 {
		ao = eq
		aL = er
		goto o
	}
	et = 0
	if H < et {
		eu = et
		goto E
	}
	jN = int32(uint32(H) >> 5)
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nm <= jN {
		eu = et
		goto E
	}
	nn = *(*int32)(unsafe.Add(a, uint32(d)))
	no = *(*int32)(unsafe.Add(a, uint32(nn+jN<<2)))
	eu = int32(uint32(no)>>(uint(H)%32)) & 1
E:
	if eu == 0 {
		goto f0
	}
	aJ = ep
f1:
	ev = 0
	if aJ < ev {
		ew = ev
		goto F
	}
	jO = int32(uint32(aJ) >> 5)
	np = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if np <= jO {
		ew = ev
		goto F
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq+jO<<2)))
	ew = int32(uint32(nr)>>(uint(aJ)%32)) & 1
F:
	ex = aJ + 1
	if ew == 0 {
		aJ = ex
		goto f1
	}
	ey = 1
	jP = ex - ey
	jQ = 2
	jR = aI - jQ
	jS = ex - jQ
	if jR <= jS {
		ao = ey
		aL = jP
		goto o
	}
	aK = jR
	jT = ey
f2:
	ez = 0
	if aK < ez {
		eA = ez
		goto G
	}
	jU = int32(uint32(aK) >> 5)
	ns = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ns <= jU {
		eA = ez
		goto G
	}
	nt = *(*int32)(unsafe.Add(a, uint32(d)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt+jU<<2)))
	eA = int32(uint32(nu)>>(uint(aK)%32)) & 1
G:
	jV = jT<<1 | base.B2i32(eA != 0)
	jW = aK - 1
	if jS < jW {
		aK = jW
		jT = jV
		goto f2
	}
	ao = jV
	aL = jP
o:
	if eo != 0 {
		ap = eo
		aO = es
		goto p
	}
	eB = 0
	if H < eB {
		eC = eB
		goto H
	}
	jX = int32(uint32(H) >> 5)
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if nv <= jX {
		eC = eB
		goto H
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw+jX<<2)))
	eC = int32(uint32(nx)>>(uint(H)%32)) & 1
H:
	if eC == 0 {
		goto f3
	}
	aM = en
f4:
	eD = 0
	if aM < eD {
		eE = eD
		goto I
	}
	jY = int32(uint32(aM) >> 5)
	ny = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ny <= jY {
		eE = eD
		goto I
	}
	nz = *(*int32)(unsafe.Add(a, uint32(c)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+jY<<2)))
	eE = int32(uint32(nA)>>(uint(aM)%32)) & 1
I:
	eF = aM + 1
	if eE == 0 {
		aM = eF
		goto f4
	}
	eG = 1
	jZ = eF - eG
	j0 = 2
	j1 = aI - j0
	j2 = eF - j0
	if j1 <= j2 {
		ap = eG
		aO = jZ
		goto p
	}
	aN = j1
	j3 = eG
f5:
	eH = 0
	if aN < eH {
		eI = eH
		goto J
	}
	j4 = int32(uint32(aN) >> 5)
	nB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if nB <= j4 {
		eI = eH
		goto J
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+j4<<2)))
	eI = int32(uint32(nD)>>(uint(aN)%32)) & 1
J:
	j5 = j3<<1 | base.B2i32(eI != 0)
	j6 = aN - 1
	if j2 < j6 {
		aN = j6
		j3 = j5
		goto f5
	}
	ap = j5
	aO = jZ
p:
	if ao == 0 {
		goto f6
	}
	if H != aL {
		eK = ao
		bL = bK
		goto K
	}
	eJ = 0
	nE = *(*int32)(unsafe.Add(a, uint32(I+128+ao<<1&-4)))
	nF = Fn14465(m, G, G, nE, f, b)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if nF == 0 {
		o = eJ
		q = f
		goto b
	}
	eK = eJ
	bL = eJ
K:
	if ap == 0 {
		goto f7
	}
	if H != aO {
		eL = ap
		eM = bL
		goto L
	}
	j7 = 0
	nH = *(*int32)(unsafe.Add(a, uint32(I+ap<<1&-4)))
	nI = Fn14465(m, G, G, nH, f, b)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if nI == 0 {
		goto n
	}
	eL = j7
	eM = j7
L:
	eN = 1
	if uint32(eN) < uint32(aI) {
		en = en - eN
		eo = eL
		ep = ep - eN
		eq = eK
		aI = H
		bK = eM
		er = aL
		es = aO
		goto fX
	}
	goto cu
fY:
	nk = Fn14465(m, G, G, G, f, b)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if nk == 0 {
		goto n
	}
	goto fZ
f0:
	ao = 0
	aL = er
	goto o
f3:
	ap = 0
	aO = es
	goto p
f6:
	eK = 0
	bL = bK
	goto K
f7:
	eL = 0
	eM = bL
	goto L
cw:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ka != 0 {
		goto f8
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kb = nN - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kb
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(nO+kb<<2)))
	if uint32(eQ) <= uint32(bM) {
		goto M
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = eQ - bM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kc - bN
	eR = 1
	eS = (kc - eR) & 15
	if bN&eR == 0 {
		eT = bN
		eU = eS
		goto N
	}
	kd = 1
	ke = bN - kd
	if eS != 0 {
		eT = ke
		eU = eS - kd
		goto N
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nQ
	eT = ke
	eU = 15
N:
	if eQ == bM+eR {
		goto M
	}
	eV = eU
	kf = eT
f9:
	if eV == 0 {
		goto ga
	}
	eW = eV - 1
gb:
	if eW != 0 {
		goto gc
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nU
	kg = 15
gd:
	kh = kf - 2
	if kh != 0 {
		eV = kg
		kf = kh
		goto f9
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	goto z
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ka - 1
	goto z
ga:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nS
	eW = 15
	goto gb
gc:
	kg = eW - 1
	goto gd
cy:
	ki = D
	goto cz
cA:
	kj = 0
	kX = base.B2i32(aq == kj) - base.B2i32(D == kj)
	goto cV
ge:
	bT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	kv = bT - n1
	if kv != 0 {
		W = kv
		goto g
	}
	e4 = 0
	if bT <= e4 {
		W = e4
		goto g
	}
	kw = bT<<2 - 4
	e5 = kw + bR
	kx = bT + 1
	e6 = bS + kw
gf:
	ky = *(*int32)(unsafe.Add(a, uint32(e6)))
	kz = *(*int32)(unsafe.Add(a, uint32(e5)))
	if ky == kz {
		goto gg
	}
	if uint32(kz) < uint32(ky) {
		goto gh
	}
	kC = -1
gi:
	W = kC
	goto g
cB:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	if n0&4 == 0 {
		goto ge
	}
	goto cC
cD:
	A = ar
	goto cE
gg:
	kA = 4
	kB = kx - 1
	if 2 <= kB {
		e5 = e5 - kA
		kx = kB
		e6 = e6 - kA
		goto gf
	}
	W = e4
	goto g
gh:
	kC = 1
	goto gi
cH:
	n2 = *(*int32)(unsafe.Add(a, uint32(bS+A<<2)))
	if n2 != 0 {
		goto gj
	}
	bV = -1
gk:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bV
	kE = bV ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kE
	kF = 1
	e7 = kE&kF | bV&bU
	e8 = A + kF
	goto cI
gj:
	bV = 0
	goto gk
cK:
	bX = 0
	goto cL
cM:
	bY = 0
	goto cN
cO:
	n5 = *(*int32)(unsafe.Add(a, uint32(bR+A<<2)))
	if n5 != 0 {
		goto gl
	}
	bZ = -1
gm:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bZ
	kP = bZ ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kP
	e9 = kP | bZ&aR
	fa = A + 1
	goto cP
gl:
	bZ = 0
	goto gm
cR:
	b1 = 0
	goto cS
cT:
	b2 = 0
	goto cU
}
func Fn15411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bG, c, n, q, bH, bI, ab, bJ, bK, bL, bM, bN, d, e, bO, o int64
	var p, r, bP, bQ, ac, bR, bS, bT, bU, bV, bW, s, bX, bY, ad, bZ int64
	var b0, b1, b2, b3, g, b4, h, t, b5, b6, ae, b7, b8, b9, ca, cb int64
	var i, k, cc, j, l, u, cd, ce, af, cf, cg, ch, ci, cj, ck, v int64
	var cl, cm, ag, cn, co, cp, cq, cr, aw, cs, w, ct, cu, ah, cv, cw int64
	var cx, cy, cz, ax, cA, x, cB, cC, ai, cD, cE, cF, cG, cH, cI, O int64
	var ay, az, aA, cJ, cK, cL, cM, cN, P, aB, aC, aD, cO, cP, cQ, cR int64
	var cS, Q, aE, aF, aG, cT, cU, cV, cW, aH, cX, y, cY, cZ, aj, c0 int64
	var c1, c2, c3, c4, c5, R, aI, aJ, aK, c6, c7, c8, c9, da, S, aL int64
	var aM, aN, db, dc, dd, de, df, T, aO, aP, aQ, dg, dh, di, dj, aR int64
	var dk, z, dl, dm, ak, dn, do, dp, dq, dr, aS, ds, A, dt, du, al int64
	var dv, dw, dx, dy, dz, aT, dA, B, dB, dC, am, dD, dE, dF, dG, dH int64
	var dI, C, D, dJ, dK, an, dL, dM, dN, dO, dP, dQ, E, F, dR, dS int64
	var ao, dT, dU, dV, dW, dX, dY, G, H, dZ, d0, ap, d1, d2, d3, d4 int64
	var d5, aq, d6, d7, d8, aU, f8, aV, d9, aW, aX, ea, f9, aY, eb, ec int64
	var ga, aZ, ed, ee, gb, U, ef, gc, a0, ar, gd, ge, gf, gg, eg, eh int64
	var ei, a1, a2, ej, gh, gi, ek, el, gj, gk, gl, em, en, a3, eo, ep int64
	var eq, a4, gm, a5, er, es, gn, a6, gp, a7, a8, gq, a9, gr, ba, gs int64
	var gt, et, bb, gu, gv, gw, eu, bc, ev, V, bd, be, bf, ew, ex, ey int64
	var ez, eA, W, bg, bh, bi, eB, eC, eD, eE, eF, X, bj, bk, bl, eG int64
	var eH, eI, eJ, eK, I, eL, eM, as, eN, eO, eP, eQ, eR, eS, J, eT int64
	var eU, at, eV, eW, eX, eY, eZ, e0, K, e1, e2, au, e3, e4, e5, e6 int64
	var e7, e8, Y, bm, bn, bo, e9, fa, fb, fc, fd, Z, bp, bq, br, fe int64
	var ff, fg, fh, fi, aa, bs, bt, bu, fj, fk, fl, fm, bv, fn, fo, fp int64
	var gx, av, bw, gy, bx, gz, by, gA, fq, fr, gB, f, fs, L, bz, N int64
	var ft, bA, gC, bB, fu, gD, bC, gE, gF, fv, bD, gG, gH, gI, gJ, fw int64
	var fx, gK, fy, fz, fA, fB, bE, gL, gM, gN, fC, fD, bF, fE int64
	var gO, b, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	bG = 0
	gO = m.G0
	b = gO - 480
	m.G0 = b
	fF = b + 176
	c = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	q = 32
	bH = int64(uint64(n) >> (uint(q) % 64))
	bI = int64(uint64(c) >> (uint(q) % 64))
	ab = 4294967295
	bJ = n & ab
	bK = c & ab
	bL = bJ * bK
	bM = int64(uint64(bL)>>(uint(q)%64)) + bJ*bI
	bN = bK*bH + bM&ab
	*(*int64)(unsafe.Add(a, uint32(fF)+8)) = c*bG + bG*n + bH*bI + int64(uint64(bM)>>(uint(q)%64)) + int64(uint64(bN)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(fF))) = bL&ab | bN<<(uint(q)%64)
	fG = b + 112
	d = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	e = c + d
	bO = 0
	o = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	p = n + o
	r = 32
	bP = int64(uint64(p) >> (uint(r) % 64))
	bQ = int64(uint64(e) >> (uint(r) % 64))
	ac = 4294967295
	bR = p & ac
	bS = e & ac
	bT = bR * bS
	bU = int64(uint64(bT)>>(uint(r)%64)) + bR*bQ
	bV = bS*bP + bU&ac
	*(*int64)(unsafe.Add(a, uint32(fG)+8)) = e*bO + bO*p + bP*bQ + int64(uint64(bU)>>(uint(r)%64)) + int64(uint64(bV)>>(uint(r)%64))
	*(*int64)(unsafe.Add(a, uint32(fG))) = bT&ac | bV<<(uint(r)%64)
	fH = b + 48
	bW = 0
	s = 32
	bX = int64(uint64(o) >> (uint(s) % 64))
	bY = int64(uint64(d) >> (uint(s) % 64))
	ad = 4294967295
	bZ = o & ad
	b0 = d & ad
	b1 = bZ * b0
	b2 = int64(uint64(b1)>>(uint(s)%64)) + bZ*bY
	b3 = b0*bX + b2&ad
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = d*bW + bW*o + bX*bY + int64(uint64(b2)>>(uint(s)%64)) + int64(uint64(b3)>>(uint(s)%64))
	*(*int64)(unsafe.Add(a, uint32(fH))) = b1&ad | b3<<(uint(s)%64)
	fI = b + 320
	g = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	b4 = 0
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	t = 32
	b5 = int64(uint64(h) >> (uint(t) % 64))
	b6 = int64(uint64(g) >> (uint(t) % 64))
	ae = 4294967295
	b7 = h & ae
	b8 = g & ae
	b9 = b7 * b8
	ca = int64(uint64(b9)>>(uint(t)%64)) + b7*b6
	cb = b8*b5 + ca&ae
	*(*int64)(unsafe.Add(a, uint32(fI)+8)) = g*b4 + b4*h + b5*b6 + int64(uint64(ca)>>(uint(t)%64)) + int64(uint64(cb)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(fI))) = b9&ae | cb<<(uint(t)%64)
	fJ = b + 272
	i = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	k = g + i
	cc = 0
	j = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	l = h + j
	u = 32
	cd = int64(uint64(l) >> (uint(u) % 64))
	ce = int64(uint64(k) >> (uint(u) % 64))
	af = 4294967295
	cf = l & af
	cg = k & af
	ch = cf * cg
	ci = int64(uint64(ch)>>(uint(u)%64)) + cf*ce
	cj = cg*cd + ci&af
	*(*int64)(unsafe.Add(a, uint32(fJ)+8)) = k*cc + cc*l + cd*ce + int64(uint64(ci)>>(uint(u)%64)) + int64(uint64(cj)>>(uint(u)%64))
	*(*int64)(unsafe.Add(a, uint32(fJ))) = ch&af | cj<<(uint(u)%64)
	fK = b + 224
	ck = 0
	v = 32
	cl = int64(uint64(j) >> (uint(v) % 64))
	cm = int64(uint64(i) >> (uint(v) % 64))
	ag = 4294967295
	cn = j & ag
	co = i & ag
	cp = cn * co
	cq = int64(uint64(cp)>>(uint(v)%64)) + cn*cm
	cr = co*cl + cq&ag
	*(*int64)(unsafe.Add(a, uint32(fK)+8)) = i*ck + ck*j + cl*cm + int64(uint64(cq)>>(uint(v)%64)) + int64(uint64(cr)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(fK))) = cp&ag | cr<<(uint(v)%64)
	fL = b + 96
	aw = l << 1
	cs = 0
	w = 32
	ct = int64(uint64(e) >> (uint(w) % 64))
	cu = int64(uint64(aw) >> (uint(w) % 64))
	ah = 4294967295
	cv = e & ah
	cw = aw & ah
	cx = cv * cw
	cy = int64(uint64(cx)>>(uint(w)%64)) + cv*cu
	cz = cw*ct + cy&ah
	*(*int64)(unsafe.Add(a, uint32(fL)+8)) = aw*cs + cs*e + ct*cu + int64(uint64(cy)>>(uint(w)%64)) + int64(uint64(cz)>>(uint(w)%64))
	*(*int64)(unsafe.Add(a, uint32(fL))) = cx&ah | cz<<(uint(w)%64)
	fM = b + 32
	ax = j << 1
	cA = 0
	x = 32
	cB = int64(uint64(d) >> (uint(x) % 64))
	cC = int64(uint64(ax) >> (uint(x) % 64))
	ai = 4294967295
	cD = d & ai
	cE = ax & ai
	cF = cD * cE
	cG = int64(uint64(cF)>>(uint(x)%64)) + cD*cC
	cH = cE*cB + cG&ai
	*(*int64)(unsafe.Add(a, uint32(fM)+8)) = ax*cA + cA*d + cB*cC + int64(uint64(cG)>>(uint(x)%64)) + int64(uint64(cH)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(fM))) = cF&ai | cH<<(uint(x)%64)
	fN = b + 256
	cI = k * 0
	O = 32
	ay = int64(uint64(k) >> (uint(O) % 64))
	az = 4294967295
	aA = k & az
	cJ = aA * aA
	cK = aA * ay
	cL = int64(uint64(cJ)>>(uint(O)%64)) + cK
	cM = cK + cL&az
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = cI + cI + ay*ay + int64(uint64(cL)>>(uint(O)%64)) + int64(uint64(cM)>>(uint(O)%64))
	*(*int64)(unsafe.Add(a, uint32(fN))) = cJ&az | cM<<(uint(O)%64)
	fO = b + 208
	cN = i * 0
	P = 32
	aB = int64(uint64(i) >> (uint(P) % 64))
	aC = 4294967295
	aD = i & aC
	cO = aD * aD
	cP = aD * aB
	cQ = int64(uint64(cO)>>(uint(P)%64)) + cP
	cR = cP + cQ&aC
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = cN + cN + aB*aB + int64(uint64(cQ)>>(uint(P)%64)) + int64(uint64(cR)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(fO))) = cO&aC | cR<<(uint(P)%64)
	fP = b + 464
	cS = n * 0
	Q = 32
	aE = int64(uint64(n) >> (uint(Q) % 64))
	aF = 4294967295
	aG = n & aF
	cT = aG * aG
	cU = aG * aE
	cV = int64(uint64(cT)>>(uint(Q)%64)) + cU
	cW = cU + cV&aF
	*(*int64)(unsafe.Add(a, uint32(fP)+8)) = cS + cS + aE*aE + int64(uint64(cV)>>(uint(Q)%64)) + int64(uint64(cW)>>(uint(Q)%64))
	*(*int64)(unsafe.Add(a, uint32(fP))) = cT&aF | cW<<(uint(Q)%64)
	fQ = b + 160
	aH = h << 1
	cX = 0
	y = 32
	cY = int64(uint64(c) >> (uint(y) % 64))
	cZ = int64(uint64(aH) >> (uint(y) % 64))
	aj = 4294967295
	c0 = c & aj
	c1 = aH & aj
	c2 = c0 * c1
	c3 = int64(uint64(c2)>>(uint(y)%64)) + c0*cZ
	c4 = c1*cY + c3&aj
	*(*int64)(unsafe.Add(a, uint32(fQ)+8)) = aH*cX + cX*c + cY*cZ + int64(uint64(c3)>>(uint(y)%64)) + int64(uint64(c4)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(fQ))) = c2&aj | c4<<(uint(y)%64)
	fR = b + 304
	c5 = g * 0
	R = 32
	aI = int64(uint64(g) >> (uint(R) % 64))
	aJ = 4294967295
	aK = g & aJ
	c6 = aK * aK
	c7 = aK * aI
	c8 = int64(uint64(c6)>>(uint(R)%64)) + c7
	c9 = c7 + c8&aJ
	*(*int64)(unsafe.Add(a, uint32(fR)+8)) = c5 + c5 + aI*aI + int64(uint64(c8)>>(uint(R)%64)) + int64(uint64(c9)>>(uint(R)%64))
	*(*int64)(unsafe.Add(a, uint32(fR))) = c6&aJ | c9<<(uint(R)%64)
	fS = b + 448
	da = p * 0
	S = 32
	aL = int64(uint64(p) >> (uint(S) % 64))
	aM = 4294967295
	aN = p & aM
	db = aN * aN
	dc = aN * aL
	dd = int64(uint64(db)>>(uint(S)%64)) + dc
	de = dc + dd&aM
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = da + da + aL*aL + int64(uint64(dd)>>(uint(S)%64)) + int64(uint64(de)>>(uint(S)%64))
	*(*int64)(unsafe.Add(a, uint32(fS))) = db&aM | de<<(uint(S)%64)
	fT = b + 432
	df = o * 0
	T = 32
	aO = int64(uint64(o) >> (uint(T) % 64))
	aP = 4294967295
	aQ = o & aP
	dg = aQ * aQ
	dh = aQ * aO
	di = int64(uint64(dg)>>(uint(T)%64)) + dh
	dj = dh + di&aP
	*(*int64)(unsafe.Add(a, uint32(fT)+8)) = df + df + aO*aO + int64(uint64(di)>>(uint(T)%64)) + int64(uint64(dj)>>(uint(T)%64))
	*(*int64)(unsafe.Add(a, uint32(fT))) = dg&aP | dj<<(uint(T)%64)
	fU = b + 80
	aR = k << 1
	dk = 0
	z = 32
	dl = int64(uint64(e) >> (uint(z) % 64))
	dm = int64(uint64(aR) >> (uint(z) % 64))
	ak = 4294967295
	dn = e & ak
	do = aR & ak
	dp = dn * do
	dq = int64(uint64(dp)>>(uint(z)%64)) + dn*dm
	dr = do*dl + dq&ak
	*(*int64)(unsafe.Add(a, uint32(fU)+8)) = aR*dk + dk*e + dl*dm + int64(uint64(dq)>>(uint(z)%64)) + int64(uint64(dr)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(fU))) = dp&ak | dr<<(uint(z)%64)
	fV = b + 144
	aS = g << 1
	ds = 0
	A = 32
	dt = int64(uint64(c) >> (uint(A) % 64))
	du = int64(uint64(aS) >> (uint(A) % 64))
	al = 4294967295
	dv = c & al
	dw = aS & al
	dx = dv * dw
	dy = int64(uint64(dx)>>(uint(A)%64)) + dv*du
	dz = dw*dt + dy&al
	*(*int64)(unsafe.Add(a, uint32(fV)+8)) = aS*ds + ds*c + dt*du + int64(uint64(dy)>>(uint(A)%64)) + int64(uint64(dz)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(fV))) = dx&al | dz<<(uint(A)%64)
	fW = b + 16
	aT = i << 1
	dA = 0
	B = 32
	dB = int64(uint64(d) >> (uint(B) % 64))
	dC = int64(uint64(aT) >> (uint(B) % 64))
	am = 4294967295
	dD = d & am
	dE = aT & am
	dF = dD * dE
	dG = int64(uint64(dF)>>(uint(B)%64)) + dD*dC
	dH = dE*dB + dG&am
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = aT*dA + dA*d + dB*dC + int64(uint64(dG)>>(uint(B)%64)) + int64(uint64(dH)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(fW))) = dF&am | dH<<(uint(B)%64)
	fX = b + 416
	dI = 0
	C = n << 1
	D = 32
	dJ = int64(uint64(C) >> (uint(D) % 64))
	dK = int64(uint64(h) >> (uint(D) % 64))
	an = 4294967295
	dL = C & an
	dM = h & an
	dN = dL * dM
	dO = int64(uint64(dN)>>(uint(D)%64)) + dL*dK
	dP = dM*dJ + dO&an
	*(*int64)(unsafe.Add(a, uint32(fX)+8)) = h*dI + dI*C + dJ*dK + int64(uint64(dO)>>(uint(D)%64)) + int64(uint64(dP)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(fX))) = dN&an | dP<<(uint(D)%64)
	fY = b + 384
	dQ = 0
	E = p << 1
	F = 32
	dR = int64(uint64(E) >> (uint(F) % 64))
	dS = int64(uint64(l) >> (uint(F) % 64))
	ao = 4294967295
	dT = E & ao
	dU = l & ao
	dV = dT * dU
	dW = int64(uint64(dV)>>(uint(F)%64)) + dT*dS
	dX = dU*dR + dW&ao
	*(*int64)(unsafe.Add(a, uint32(fY)+8)) = l*dQ + dQ*E + dR*dS + int64(uint64(dW)>>(uint(F)%64)) + int64(uint64(dX)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(fY))) = dV&ao | dX<<(uint(F)%64)
	fZ = b + 352
	dY = 0
	G = o << 1
	H = 32
	dZ = int64(uint64(G) >> (uint(H) % 64))
	d0 = int64(uint64(j) >> (uint(H) % 64))
	ap = 4294967295
	d1 = G & ap
	d2 = j & ap
	d3 = d1 * d2
	d4 = int64(uint64(d3)>>(uint(H)%64)) + d1*d0
	d5 = d2*dZ + d4&ap
	*(*int64)(unsafe.Add(a, uint32(fZ)+8)) = j*dY + dY*G + dZ*d0 + int64(uint64(d4)>>(uint(H)%64)) + int64(uint64(d5)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(fZ))) = d3&ap | d5<<(uint(H)%64)
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	d7 = aq - d6
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aU = d7 + d8
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	aV = aU + f8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	aX = d9 + aW
	ea = *(*int64)(unsafe.Add(a, uint32(b)+160))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	aY = ea + f9
	eb = aX - aY
	ec = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+96))
	aZ = ec + ga
	ed = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ee = *(*int64)(unsafe.Add(a, uint32(b)+320))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	U = ee + gb
	ef = ed - U
	gc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	a0 = ef + gc
	ar = 55
	gd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	ge = *(*int64)(unsafe.Add(a, uint32(b)+120))
	gf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	eg = base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(ee))) + (gf + gg)
	eh = base.I64_extend_i32_u(base.B2i32(uint64(a0) < uint64(ef))) + (gd + (ge - eg - base.I64_extend_i32_u(base.B2i32(uint64(ed) < uint64(U)))))
	ei = 9
	a1 = aZ + (int64(uint64(a0)>>(uint(ar)%64)) | eh<<(uint(ei)%64))
	a2 = eb + a1
	ej = 56
	gh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ek = base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(aZ))) + (base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(ec))) + (gh + gi) + int64(uint64(eh)>>(uint(ar)%64)))
	el = *(*int64)(unsafe.Add(a, uint32(b)+472))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	gk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+312))
	em = base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(eb))) + (ek + (base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(d9))) + (el + gj) - (base.I64_extend_i32_u(base.B2i32(uint64(aY) < uint64(ea))) + (gk + gl)) - base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aY)))))
	en = 8
	a3 = aV + (int64(uint64(a2)>>(uint(ej)%64)) | em<<(uint(en)%64))
	eo = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3 & eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+384))
	eq = ep - aq
	a4 = d8 + eq
	gm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	a5 = a4 + gm
	er = *(*int64)(unsafe.Add(a, uint32(b)+448))
	es = er - aW
	gn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	a6 = es + gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+208))
	a7 = a6 + gp
	a8 = a7 + a1
	gq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a9 = U + gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+224))
	ba = a9 + gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+232))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+56))
	et = base.I64_extend_i32_u(base.B2i32(uint64(ba) < uint64(a9))) + (gs + (base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(U))) + (eg + gt)))
	bb = a8 + (int64(uint64(ba)>>(uint(ar)%64)) | et<<(uint(ei)%64))
	gu = *(*int64)(unsafe.Add(a, uint32(b)+216))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	eu = base.I64_extend_i32_u(base.B2i32(uint64(bb) < uint64(a8))) + (base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a7))) + (base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(a6))) + (gu + (base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(es))) + (gv + (gw - el - base.I64_extend_i32_u(base.B2i32(uint64(er) < uint64(aW))))))) + ek) + int64(uint64(et)>>(uint(ar)%64)))
	bc = a5 + (int64(uint64(bb)>>(uint(ej)%64)) | eu<<(uint(en)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bc & eo
	f0 = b - -64
	ev = e * 0
	V = 32
	bd = int64(uint64(e) >> (uint(V) % 64))
	be = 4294967295
	bf = e & be
	ew = bf * bf
	ex = bf * bd
	ey = int64(uint64(ew)>>(uint(V)%64)) + ex
	ez = ex + ey&be
	*(*int64)(unsafe.Add(a, uint32(f0)+8)) = ev + ev + bd*bd + int64(uint64(ey)>>(uint(V)%64)) + int64(uint64(ez)>>(uint(V)%64))
	*(*int64)(unsafe.Add(a, uint32(f0))) = ew&be | ez<<(uint(V)%64)
	f1 = b + 128
	eA = c * 0
	W = 32
	bg = int64(uint64(c) >> (uint(W) % 64))
	bh = 4294967295
	bi = c & bh
	eB = bi * bi
	eC = bi * bg
	eD = int64(uint64(eB)>>(uint(W)%64)) + eC
	eE = eC + eD&bh
	*(*int64)(unsafe.Add(a, uint32(f1)+8)) = eA + eA + bg*bg + int64(uint64(eD)>>(uint(W)%64)) + int64(uint64(eE)>>(uint(W)%64))
	*(*int64)(unsafe.Add(a, uint32(f1))) = eB&bh | eE<<(uint(W)%64)
	eF = d * 0
	X = 32
	bj = int64(uint64(d) >> (uint(X) % 64))
	bk = 4294967295
	bl = d & bk
	eG = bl * bl
	eH = bl * bj
	eI = int64(uint64(eG)>>(uint(X)%64)) + eH
	eJ = eH + eI&bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eF + eF + bj*bj + int64(uint64(eI)>>(uint(X)%64)) + int64(uint64(eJ)>>(uint(X)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eG&bk | eJ<<(uint(X)%64)
	f2 = b + 288
	eK = 0
	I = 32
	eL = int64(uint64(C) >> (uint(I) % 64))
	eM = int64(uint64(g) >> (uint(I) % 64))
	as = 4294967295
	eN = C & as
	eO = g & as
	eP = eN * eO
	eQ = int64(uint64(eP)>>(uint(I)%64)) + eN*eM
	eR = eO*eL + eQ&as
	*(*int64)(unsafe.Add(a, uint32(f2)+8)) = g*eK + eK*C + eL*eM + int64(uint64(eQ)>>(uint(I)%64)) + int64(uint64(eR)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(f2))) = eP&as | eR<<(uint(I)%64)
	f3 = b + 240
	eS = 0
	J = 32
	eT = int64(uint64(E) >> (uint(J) % 64))
	eU = int64(uint64(k) >> (uint(J) % 64))
	at = 4294967295
	eV = E & at
	eW = k & at
	eX = eV * eW
	eY = int64(uint64(eX)>>(uint(J)%64)) + eV*eU
	eZ = eW*eT + eY&at
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = k*eS + eS*E + eT*eU + int64(uint64(eY)>>(uint(J)%64)) + int64(uint64(eZ)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(f3))) = eX&at | eZ<<(uint(J)%64)
	f4 = b + 192
	e0 = 0
	K = 32
	e1 = int64(uint64(G) >> (uint(K) % 64))
	e2 = int64(uint64(i) >> (uint(K) % 64))
	au = 4294967295
	e3 = G & au
	e4 = i & au
	e5 = e3 * e4
	e6 = int64(uint64(e5)>>(uint(K)%64)) + e3*e2
	e7 = e4*e1 + e6&au
	*(*int64)(unsafe.Add(a, uint32(f4)+8)) = i*e0 + e0*G + e1*e2 + int64(uint64(e6)>>(uint(K)%64)) + int64(uint64(e7)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(f4))) = e5&au | e7<<(uint(K)%64)
	f5 = b + 400
	e8 = h * 0
	Y = 32
	bm = int64(uint64(h) >> (uint(Y) % 64))
	bn = 4294967295
	bo = h & bn
	e9 = bo * bo
	fa = bo * bm
	fb = int64(uint64(e9)>>(uint(Y)%64)) + fa
	fc = fa + fb&bn
	*(*int64)(unsafe.Add(a, uint32(f5)+8)) = e8 + e8 + bm*bm + int64(uint64(fb)>>(uint(Y)%64)) + int64(uint64(fc)>>(uint(Y)%64))
	*(*int64)(unsafe.Add(a, uint32(f5))) = e9&bn | fc<<(uint(Y)%64)
	f6 = b + 368
	fd = l * 0
	Z = 32
	bp = int64(uint64(l) >> (uint(Z) % 64))
	bq = 4294967295
	br = l & bq
	fe = br * br
	ff = br * bp
	fg = int64(uint64(fe)>>(uint(Z)%64)) + ff
	fh = ff + fg&bq
	*(*int64)(unsafe.Add(a, uint32(f6)+8)) = fd + fd + bp*bp + int64(uint64(fg)>>(uint(Z)%64)) + int64(uint64(fh)>>(uint(Z)%64))
	*(*int64)(unsafe.Add(a, uint32(f6))) = fe&bq | fh<<(uint(Z)%64)
	f7 = b + 336
	fi = j * 0
	aa = 32
	bs = int64(uint64(j) >> (uint(aa) % 64))
	bt = 4294967295
	bu = j & bt
	fj = bu * bu
	fk = bu * bs
	fl = int64(uint64(fj)>>(uint(aa)%64)) + fk
	fm = fk + fl&bt
	*(*int64)(unsafe.Add(a, uint32(f7)+8)) = fi + fi + bs*bs + int64(uint64(fl)>>(uint(aa)%64)) + int64(uint64(fm)>>(uint(aa)%64))
	*(*int64)(unsafe.Add(a, uint32(f7))) = fj&bt | fm<<(uint(aa)%64)
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	fo = bv - fn
	fp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gx = *(*int64)(unsafe.Add(a, uint32(b)+400))
	av = fp + gx
	bw = fo + av
	gy = *(*int64)(unsafe.Add(a, uint32(b)+336))
	bx = bw + gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	by = bx + gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	fq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+424))
	gB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	f = 56
	fs = base.I64_extend_i32_u(base.B2i32(uint64(a3) < uint64(aV))) + (base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aU))) + (gA + (base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(d7))) + (fq + (fr - gB - base.I64_extend_i32_u(base.B2i32(uint64(aq) < uint64(d6))))))) + int64(uint64(em)>>(uint(f)%64)))
	L = 8
	bz = by + (fs<<(uint(L)%64) | int64(uint64(a3)>>(uint(f)%64)))
	N = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bz & N
	ft = *(*int64)(unsafe.Add(a, uint32(b)))
	bA = bv + ft
	gC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	bB = bA + gC
	fu = bB - av
	gD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	bC = fu + gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	fv = base.I64_extend_i32_u(base.B2i32(uint64(bc) < uint64(a5))) + (base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(a4))) + (gE + (base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(eq))) + (fq + (gF - fr - base.I64_extend_i32_u(base.B2i32(uint64(ep) < uint64(aq))))))) + int64(uint64(eu)>>(uint(f)%64)))
	bD = bC + (int64(uint64(bc)>>(uint(f)%64)) | fv<<(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bD & N
	gG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	gH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	fw = base.I64_extend_i32_u(base.B2i32(uint64(av) < uint64(fp))) + (gI + gJ)
	fx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	fy = base.I64_extend_i32_u(base.B2i32(uint64(bz) < uint64(by))) + (base.I64_extend_i32_u(base.B2i32(uint64(by) < uint64(bx))) + (gG + (base.I64_extend_i32_u(base.B2i32(uint64(bx) < uint64(bw))) + (gH + (base.I64_extend_i32_u(base.B2i32(uint64(bw) < uint64(fo))) + (fw + (fx - gK - base.I64_extend_i32_u(base.B2i32(uint64(bv) < uint64(fn))))))))) + int64(uint64(fs)>>(uint(f)%64)))
	fz = fy<<(uint(L)%64) | int64(uint64(bz)>>(uint(f)%64))
	fA = 1
	fB = 72057594037927934
	bE = fz + ba<<(uint(fA)%64)&fB
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE & N
	gL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fC = base.I64_extend_i32_u(base.B2i32(uint64(bD) < uint64(bC))) + (base.I64_extend_i32_u(base.B2i32(uint64(bC) < uint64(fu))) + (gL + (base.I64_extend_i32_u(base.B2i32(uint64(bB) < uint64(bA))) + (gM + (base.I64_extend_i32_u(base.B2i32(uint64(bA) < uint64(ft))) + (fx + gN))) - fw - base.I64_extend_i32_u(base.B2i32(uint64(bB) < uint64(av))))) + int64(uint64(fv)>>(uint(f)%64)))
	fD = fC<<(uint(L)%64) | int64(uint64(bD)>>(uint(f)%64))
	bF = fD + a0<<(uint(fA)%64)&fB
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bF & N
	fE = (base.I64_extend_i32_u(base.B2i32(uint64(bF) < uint64(fD)))+int64(uint64(fC)>>(uint(f)%64)))<<(uint(L)%64) | int64(uint64(bF)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fE + (bb&N + ((base.I64_extend_i32_u(base.B2i32(uint64(bE) < uint64(fz)))+int64(uint64(fy)>>(uint(f)%64)))<<(uint(L)%64) | int64(uint64(bE)>>(uint(f)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2&N + fE
	m.G0 = b + 480
	return
}
func Fn17251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, bL, b, e, bM, Q, bN, bO, bP, bQ, ay, c, R, az, S, T int32
	var U, V, W, bR, bS, aA, j, aB, X, aC, aD, Y, aE, aF, aG, aH int32
	var bT, bU, z, k, A, f, aI, aJ, Z, aK, B, aL, bV, l, aM, bW int32
	var bX, aa, aN, aO, ab, C, n, o, ac, D, aP, bY, E, aQ, bZ, b0 int32
	var ad, p, ae, aR, aS, b1, b2, aT, af, aU, aV, g, aW, aX, b3, aY int32
	var b4, aZ, a0, a1, b5, b6, a2, F, a3, G, ag, b7, b8, a4, q, a5 int32
	var a6, b9, ca, ah, cb, cc, cd, ce, a7, d, ai, a8, aj, ak, al, am int32
	var an, a9, cf, cg, r, ba, bb, ao, bc, ap, bd, be, bf, bg, ch, ci int32
	var H, s, I, h, bh, bi, J, bj, aq, bk, cj, ck, cl, t, bl, ar int32
	var bm, bn, as, u, v, K, at, L, cm, cn, bo, co, N, bp, au, w int32
	var av, bq, br, cp, cq, bs, aw, bt, bu, i, bv, bw, bx, by, bz, cr int32
	var cs, bA, bB, ct, cu, O, bC, P, ax, bD, cv, cw, x, bE, bF, cx int32
	var cy, y, cz int32
	var cA, bG, cB, cC, bH, cD, bI, cE, cF, bJ int64
	bK = m.G0
	m.G0 = bK - 32
	bL = m.G0
	if bL < 0 {
		goto h
	}
	b = l0 + 208
	e = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bM&1 != 0 {
		goto i
	}
	if e != 0 {
		goto j
	}
	cx = Fn17248(m, b, l1, l3, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto b
	}
	y = 0
c:
	cz = m.G0
	m.G0 = cz + 32
	return y
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = 1
	goto c
i:
	if e != 0 {
		goto k
	}
	b9 = Fn17247(m, b, l1, l3, l2)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto b
	}
	y = 0
	goto c
k:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bG = cA + base.I64_extend_i32_u(l2)
	if uint64(bG) <= 68719476704 {
		goto l
	}
	a6 = -1
m:
	if a6 == 0 {
		goto b
	}
	y = 0
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bN = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bN == 0 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 0
	cB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = cC
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	c = 16
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = c & 15
	if az != 0 {
		goto q
	}
	if uint32(l2) < 16 {
		z = l1
		k = l2
		A = l3
		f = c
		goto f
	}
	if c == 0 {
		z = l1
		k = l2
		A = l3
		f = c
		goto f
	}
	aE = l1
	aF = l2
	aG = l3
	aH = c
r:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[bT].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, l0+588, aH)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	z = aE
	k = aF
	A = aG
	f = 0
f:
	aI = 8
	aJ = int32(uint32((R^base.I32_rotr(R, int32(16)))&-16711936)>>(uint(aI)%32)) ^ base.I32_rotr(R, aI)
	if 3072 <= uint32(k) {
		goto s
	}
	C = z
	n = k
	o = A
	ac = aJ
t:
	D = n & 4080
	if D != 0 {
		goto u
	}
	ad = C
	p = n
	ae = o
	aR = ac
v:
	if p == 0 {
		q = f
		goto d
	}
	aS = l0 + 224
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.T0[b1].(func(*base.Module, int32, int32, int32))(m, b, aS, Q)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aT = 1
	af = aR + aT
	aU = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((af^base.I32_rotr(af, int32(16)))&-16711936)>>(uint(aU)%32)) ^ base.I32_rotr(af, aU)
	aV = 0
	if p != aT {
		goto w
	}
	G = aV
	ag = f
x:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(G+aS))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+G))))
	a4 = b7 ^ b8
	*(*uint8)(unsafe.Add(a, uint32(ae+G))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(l0+588+ag))) = uint8(a4)
	q = ag + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = q
	a5 = 0
y:
	a6 = a5
	goto m
n:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+364))
	c = bO
	goto p
o:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[bP].(func(*base.Module, int32, int32))(m, b - -64, l0+304)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		ay = 0
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = ay
		a5 = ay
		goto y
	}
a:
	return 0
q:
	if l2 == 0 {
		q = c
		goto d
	}
	S = l2
	T = l1
	U = l3
	V = az
	W = c
z:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(V+(l0+224)))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aA = bR ^ bS
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(W+(l0+588)))) = uint8(aA)
	j = 1
	aB = S - j
	X = W + j
	aC = U + j
	aD = T + j
	Y = (V + j) & 15
	if Y == 0 {
		goto A
	}
	if S != 1 {
		S = aB
		T = aD
		U = aC
		V = Y
		W = X
		goto z
	}
A:
	if Y == 0 {
		aE = aD
		aF = aB
		aG = aC
		aH = X
		goto r
	}
	q = X
	goto d
s:
	Z = z
	aK = k
	B = A
	aL = aJ
B:
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, Z, B, 192, Q, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	l = aL + 192
	aM = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(aM)%32)) ^ base.I32_rotr(l, aM)
	bW = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[bW].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, B, 3072)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aa = 3072
	aN = Z + aa
	aO = B + aa
	ab = aK - aa
	if 3071 < uint32(ab) {
		Z = aN
		aK = ab
		B = aO
		aL = l
		goto B
	}
	C = aN
	n = ab
	o = aO
	ac = l
	goto t
u:
	aP = int32(uint32(n) >> 4)
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, C, o, aP, Q, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	E = ac + aP
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((E^base.I32_rotr(E, int32(16)))&-16711936)>>(uint(aQ)%32)) ^ base.I32_rotr(E, aQ)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[bZ].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, o, D)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ad = D + C
	p = n & 15
	ae = D + o
	aR = E
	goto v
w:
	g = aV
C:
	aW = ae + g
	aX = b + g
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	aY = ad + g
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = b3 ^ b4
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(aZ)
	a0 = g + (b + f)
	*(*uint8)(unsafe.Add(a, uint32(a0+380))) = uint8(aZ)
	a1 = 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+17))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+a1))))
	a2 = b5 ^ b6
	*(*uint8)(unsafe.Add(a, uint32(aW+a1))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(a0+381))) = uint8(a2)
	F = g + 2
	if p&-2 != F {
		g = F
		goto C
	}
	a3 = F + f
	if p&1 == 0 {
		q = a3
		goto d
	}
	G = F
	ag = a3
	goto x
j:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bI = cD + base.I64_extend_i32_u(l2)
	if uint64(bI) <= 68719476704 {
		goto D
	}
	bF = -1
E:
	if bF == 0 {
		goto b
	}
	y = 0
	goto c
D:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	cb = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cb == 0 {
		goto F
	}
	if l2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 0
	cE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = cF
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	d = 16
H:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = d & 15
	if a8 != 0 {
		goto I
	}
	if uint32(l2) < 16 {
		H = l1
		s = l2
		I = l3
		h = d
		goto g
	}
	if d == 0 {
		H = l1
		s = l2
		I = l3
		h = d
		goto g
	}
	bd = l1
	be = l2
	bf = l3
	bg = d
J:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[ch].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, l0+588, bg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	H = bd
	s = be
	I = bf
	h = 0
g:
	bh = 8
	bi = int32(uint32((ai^base.I32_rotr(ai, int32(16)))&-16711936)>>(uint(bh)%32)) ^ base.I32_rotr(ai, bh)
	if 3072 <= uint32(s) {
		goto K
	}
	u = H
	v = s
	K = I
	at = bi
L:
	L = v & 4080
	if L != 0 {
		goto M
	}
	au = u
	w = v
	av = K
	bq = at
N:
	if w == 0 {
		x = h
		goto e
	}
	br = l0 + 224
	cp = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.T0[cp].(func(*base.Module, int32, int32, int32))(m, b, br, ah)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bs = 1
	aw = bq + bs
	bt = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((aw^base.I32_rotr(aw, int32(16)))&-16711936)>>(uint(bt)%32)) ^ base.I32_rotr(aw, bt)
	bu = 0
	if w != bs {
		goto O
	}
	P = bu
	ax = h
P:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(au+P))))
	*(*uint8)(unsafe.Add(a, uint32(l0+588+ax))) = uint8(bD)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(P+br))))
	cw = bD ^ cv
	*(*uint8)(unsafe.Add(a, uint32(av+P))) = uint8(cw)
	x = ax + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = x
	bE = 0
Q:
	bF = bE
	goto E
F:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = cc
	goto H
G:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[cd].(func(*base.Module, int32, int32))(m, b - -64, l0+304)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a7
	bE = a7
	goto Q
I:
	if l2 == 0 {
		x = d
		goto e
	}
	aj = l2
	ak = l1
	al = l3
	am = a8
	an = d
R:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(an+(l0+588)))) = uint8(a9)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(am+(l0+224)))))
	cg = a9 ^ cf
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cg)
	r = 1
	ba = aj - r
	bb = al + r
	ao = an + r
	bc = ak + r
	ap = (am + r) & 15
	if ap == 0 {
		goto S
	}
	if aj != 1 {
		aj = ba
		ak = bc
		al = bb
		am = ap
		an = ao
		goto R
	}
S:
	if ap == 0 {
		bd = bc
		be = ba
		bf = bb
		bg = ao
		goto J
	}
	x = ao
	goto e
K:
	J = H
	bj = s
	aq = I
	bk = bi
T:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[cj].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, J, 3072)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, J, aq, 192, ah, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	t = bk + 192
	bl = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(bl)%32)) ^ base.I32_rotr(t, bl)
	ar = 3072
	bm = J + ar
	bn = aq + ar
	as = bj - ar
	if 3071 < uint32(as) {
		J = bm
		bj = as
		aq = bn
		bk = t
		goto T
	}
	u = bm
	v = as
	K = bn
	at = t
	goto L
M:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[cm].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, u, L)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bo = int32(uint32(v) >> 4)
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, u, K, bo, ah, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	N = at + bo
	bp = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((N^base.I32_rotr(N, int32(16)))&-16711936)>>(uint(bp)%32)) ^ base.I32_rotr(N, bp)
	au = L + u
	w = v & 15
	av = L + K
	bq = N
	goto N
O:
	i = bu
U:
	bv = i + (b + h)
	bw = au + i
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bv+380))) = uint8(bx)
	by = av + i
	bz = b + i
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bz+16))))
	cs = bx ^ cr
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(cs)
	bA = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bw+bA))))
	*(*uint8)(unsafe.Add(a, uint32(bv+381))) = uint8(bB)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bz+17))))
	cu = bB ^ ct
	*(*uint8)(unsafe.Add(a, uint32(by+bA))) = uint8(cu)
	O = i + 2
	if w&-2 != O {
		i = O
		goto U
	}
	bC = O + h
	if w&1 == 0 {
		x = bC
		goto e
	}
	P = O
	ax = bC
	goto P
}
func Fn18835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, at, b, ag, f, d, g, h, i, j, k, l, n, o, p, q int32
	var r, D, E, F, G, H, I, J, K, L, N, O, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, ah, ai, bd, ac, be, bf, bg int32
	var bh, bi, bj, bk, P, Q, R, S, T, U, V, W, X, Y, Z, s int32
	var t, u, v, w, x, y, z, A, B, C, aj, ak, bl, bm, al, bn int32
	var bo, am, bp, bq, an, br, bs, ab, bt, ad, ao, bu, bv, bw, ap, bx int32
	var aq, by, bz, ae, bA, bB, bC, bD, ar, bE, af, bF, bG, bH, bI, as int32
	var bJ, e int32
	var aa int64
	c = 0
	at = m.G0
	b = at - 240
	m.G0 = b
	if l0 == c {
		e = c
		goto b
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	if l1 == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto f
	}
	f = l1
	d = ag
	g = c
	h = c
	i = c
	j = c
	k = c
	l = c
	n = c
	o = c
	p = c
	q = c
	r = c
	D = c
	E = c
	F = c
	G = c
	H = c
	I = c
	J = c
	K = c
	L = c
	N = c
	O = c
i:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch au - 100 {
	case 0:
		goto j
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
	case 3:
		goto k
	case 4:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	}
c:
	aj = f + 20
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		f = aj
		d = ak
		g = P
		h = Q
		i = R
		j = S
		k = T
		l = U
		n = V
		o = W
		p = X
		q = Y
		r = Z
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		K = z
		L = A
		N = B
		O = C
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
f:
	bl = Fn18814(m, l0, b+192)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		e = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if al != 0 {
		goto q
	}
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if am != 0 {
		goto s
	}
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if an != 0 {
		goto u
	}
v:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ab == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bt != 5 {
		e = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, bu, bv, 8977421, 608)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	if ao == 0 {
		goto e
	}
	if ad == 0 {
		goto e
	}
	ap = Fn15922(m, ao, ad, 8977421, 612)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ap
	if ap == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ad
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aq != 0 {
		goto w
	}
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ae != 0 {
		goto y
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if af != 0 {
		goto A
	}
g:
	e = 1
b:
	m.G0 = b + 240
	return e
B:
	if h == 0 {
		P = g
		Q = f
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = f
		goto c
	}
	Fn15026(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15027(m, 8966023, 552, 8614762)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	Fn15028(m, 57, 252, 8909657, b+176)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = c
	goto b
d:
	P = g
	Q = h
	R = i
	S = j
	T = k
	U = l
	V = n
	W = o
	X = p
	Y = q
	Z = r
	s = D
	t = E
	u = F
	v = G
	w = H
	x = I
	y = J
	z = K
	A = L
	B = N
	C = O
	goto c
p:
	bh = Fn28015(m, 8816333, d+1)
	a = m.M
	if bh == 0 {
		goto B
	}
	goto d
o:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch a8 - 97 {
	case 0:
		goto C
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	case 4:
		goto D
	}
n:
	a4 = Fn28015(m, 8507953, d+1)
	a = m.M
	if a4 != 0 {
		goto d
	}
	if i == 0 {
		P = g
		Q = h
		R = f
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = f
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15027(m, 8966023, 517, 8614762)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	Fn15028(m, 57, 252, 8909657, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = c
	goto b
m:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aM - 98 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	case 16:
		goto G
	}
l:
	aI = Fn28015(m, 8418710, d+1)
	a = m.M
	if aI != 0 {
		goto d
	}
	if o == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = f
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = f
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15027(m, 8966023, 452, 8614762)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn15028(m, 57, 252, 8909657, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = c
	goto b
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch az - 105 {
	case 0:
		goto H
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	case 9:
		goto I
	}
j:
	av = Fn28015(m, 8445725, d+1)
	a = m.M
	if av != 0 {
		goto d
	}
	if g == 0 {
		P = f
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = f
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8966023, 414, 8614762)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		e = c
		goto b
	}
a:
	return 0
I:
	aE = Fn28015(m, 8625057, d+2)
	a = m.M
	if aE != 0 {
		goto d
	}
	if p == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = f
		Y = q
		Z = r
		s = D
		t = E
		u = f
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15027(m, 8966023, 440, 8614762)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn15028(m, 57, 252, 8909657, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = c
	goto b
H:
	aA = Fn28015(m, 8419011, d+2)
	a = m.M
	if aA != 0 {
		goto d
	}
	if q == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = f
		Z = r
		s = D
		t = f
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8966023, 429, 8614762)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn15028(m, 57, 252, 8909657, b+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = c
	goto b
G:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	switch aV - 105 {
	case 0:
		goto J
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	case 6:
		goto K
	}
F:
	aR = Fn28015(m, 8599124, d+2)
	a = m.M
	if aR != 0 {
		goto d
	}
	if l == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = f
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = f
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8966023, 478, 8614762)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	Fn15028(m, 57, 252, 8909657, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = c
	goto b
E:
	aN = Fn28015(m, 8508034, d+2)
	a = m.M
	if aN != 0 {
		goto d
	}
	if n == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = f
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = f
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15027(m, 8966023, 467, 8614762)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn15028(m, 57, 252, 8909657, b - -64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = c
	goto b
K:
	a0 = Fn28015(m, 8549723, d+3)
	a = m.M
	if a0 != 0 {
		goto d
	}
	if j == 0 {
		P = g
		Q = h
		R = i
		S = f
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = f
		A = L
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8966023, 504, 8614762)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	Fn15028(m, 57, 252, 8909657, b+112)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = c
	goto b
J:
	aW = Fn28015(m, 8686817, d+3)
	a = m.M
	if aW != 0 {
		goto d
	}
	if k == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = f
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = f
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8966023, 493, 8614762)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	Fn15028(m, 57, 252, 8909657, b+96)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = c
	goto b
D:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ah != 101 {
		goto L
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ai != 100 {
		goto M
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ac = bd
h:
	if ac != 0 {
		goto d
	}
	if r == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = f
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = f
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn15027(m, 8966023, 540, 8614762)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	Fn15028(m, 57, 252, 8909657, b+160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = c
	goto b
C:
	a9 = Fn28015(m, 8587234, d+2)
	a = m.M
	if a9 != 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8966023, 531, 8614762)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	Fn15028(m, 57, 524556, 8899810, b+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = c
	goto b
L:
	ac = 101 - ah
	goto h
M:
	ac = 100 - ai
	goto h
q:
	bn = Fn15974(m, al, l0+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		e = c
		goto b
	}
	goto r
s:
	bp = Fn15974(m, am, l0+44)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		e = c
		goto b
	}
	goto t
u:
	br = Fn15974(m, an, l0+48)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		e = c
		goto b
	}
	goto v
w:
	by = Fn15979(m, aq, l0+20)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		e = c
		goto b
	}
	goto x
y:
	bA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bA != 4 {
		e = c
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn15908(m, bB, 8977421, 699)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ar = Fn15919(m, bD, 8977421, 700)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ar
	if ar == 0 {
		e = c
		goto b
	}
	goto z
A:
	bF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bF != 4 {
		e = c
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn15908(m, bG, 8977421, 708)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	as = Fn15919(m, bI, 8977421, 709)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = as
	if as == 0 {
		e = c
		goto b
	}
	goto g
	goto g
}
func Fn20176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, f, j, W, bm, bn, bo, s, bp, G, bq, br, bs, X, bt, ax int32
	var bu, bv, Y, bw, Z, ay, g, bx, by, H, az, bz, bA, aA, k, aa int32
	var bB, b, c, l, aB, aC, ab, bC, ac, bD, aD, aE, aF, aG, ad, d int32
	var bE, I, J, v, bF, aH, aI, aJ, aK, w, x, y, aL, aM, aN, bG int32
	var aO, aP, bH, aQ, bI, t, n, h, aR, u, K, bJ, bK, bL, bM, bN int32
	var ae, aS, aT, af, aU, L, ag, bO, ah, ai, aj, aV, aW, aX, ak, aY int32
	var al, aZ, am, bP, bQ, bR, bS, q, r, a0, bT, a1, bU, bV, an, bW int32
	var a2, ao, z, A, B, bX, bY, ap, N, O, bZ, b0, a3, b1, b2, P int32
	var Q, R, S, o, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, aq, ar, as, C int32
	var T, a4, a5, a6, a7, at, au, a8, a9, ba, bb, bc, bd, be, bf, U int64
	var bg, ch, ci, V, av, i, e, aw, bh, p, D, bi, bj, E, bk, bl int64
	_, _ = cb, cd
	F = m.G0
	f = F + -64
	m.G0 = f
	j = Fn28022(m, l1)
	a = m.M
	T = base.I64_extend_i32_u(j)
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W&64 == 0 {
		goto x
	}
	if uint32(j) < 5 {
		goto f
	}
y:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if bn^1701603686|(bo^58) != 0 {
		goto f
	}
	a4 = T & 3
	a5 = T + 8
	if uint32(j-1) < 3 {
		goto z
	}
	s = l1
	a6 = a5
	a7 = 0
A:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	G = 38
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	at = base.I64_extend_i32_u(base.B2i32(bp == G)) + (base.I64_extend_i32_u(base.B2i32(bq == G)) + (base.I64_extend_i32_u(base.B2i32(br == G)) + (a6 + base.I64_extend_i32_u(base.B2i32(bs == G)))))
	au = a7 + 4
	if T&4294967292 != au {
		s = s + 4
		a6 = at
		a7 = au
		goto A
	}
	if a4 == 0 {
		be = at
		goto B
	}
	a8 = at
	a9 = au
C:
	X = l1 + base.I32_wrap_i64(a9)
	ba = a8
	bb = a4
D:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bc = ba + base.I64_extend_i32_u(base.B2i32(bt == 38))
	bd = bb - 1
	if bd != 0 {
		X = X + 1
		ba = bc
		bb = bd
		goto D
	}
	be = bc
B:
	ax = 7
	bu = Fn19928(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		C = ax
		goto c
	}
	Y = Fn19930(m, be)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if Y == 0 {
		C = ax
		goto c
	}
	Z = W | 64
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay
	g = Y + 4
	bf = 5
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bx != 47 {
		V = bf
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if by != 47 {
		V = bf
		goto g
	}
	H = 0
	U = 7
E:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H+(l1+7)))))
	if az == 0 {
		goto o
	}
	if az == 47 {
		goto o
	}
	H = H + 1
	U = U + 1
	goto E
c:
	m.G0 = f - -64
	return C
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	C = aq
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = S
	o = Q - 4
F:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	if b3 != 0 {
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if b4 != 0 {
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if b5 != 0 {
		goto j
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b6 == 0 {
		goto G
	}
j:
	o = o - 1
	goto F
k:
	bX = Fn19928(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
J:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	b1 = Fn19948(m, 8571278, F+-48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	P = 1
	Q = A
	R = B
	S = b1
	goto h
f:
	a1 = 7
	bU = Fn19928(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		C = a1
		goto c
	}
	an = Fn19930(m, T+8)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if an == 0 {
		C = a1
		goto c
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = a2
	ao = an + 4
	if j == a2 {
		goto p
	}
	if j == 0 {
		goto p
	}
	base.MemoryCopy(m, ao, l1, j)
p:
	*(*int32)(unsafe.Add(a, uint32(j+ao))) = 0
	z = l0
	A = ao
	B = W & -65
	goto k
x:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if bm == 0 {
		goto f
	}
	if 4 < uint32(j) {
		goto y
	}
	goto f
z:
	a8 = a5
	a9 = 0
	goto C
a:
	return 0
g:
	av = V
	aA = ay
	i = 0
K:
	k = base.I32_wrap_i64(i)
	aa = g + k
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+base.I32_wrap_i64(av)))))
	b = bB
	e = av
	c = aA
b:
	l = b & 255
	if l == 0 {
		goto q
	}
	if l == 35 {
		goto q
	}
	aB = base.I32_wrap_i64(e)
	aC = l1 + aB
	aw = e + 1
	if l != 37 {
		goto l
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+base.I32_wrap_i64(aw)))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[43]))))
	if bC&8 == 0 {
		goto l
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aC+2))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[43]))))
	if bD&8 == 0 {
		goto l
	}
	bh = e + 3
	aD = 1
	aE = 7
	aF = 9
	aG = (int32(uint32(base.I32_extend8_s(ac<<(uint(aD)%32)))>>(uint(aE)%32))&aF+ac)&15 | (int32(uint32(base.I32_extend8_s(ab<<(uint(aD)%32)))>>(uint(aE)%32))&aF+ab)<<4
	if aG&255 != 0 {
		aL = k
		aM = aG
		aN = c
		bk = i
		bl = bh
		goto r
	}
	ad = l1 + 3 + aB
	p = bh
L:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if d == 0 {
		b = d
		e = p
		goto b
	}
	if d == 35 {
		b = d
		e = p
		goto b
	}
	if base.B2i32(c == 0)&base.B2i32(d == 63) != 0 {
		b = d
		e = p
		goto b
	}
	if c == 1 {
		goto M
	}
	if c != 2 {
		goto s
	}
	if d == 38 {
		b = d
		e = p
		goto b
	}
s:
	ad = ad + 1
	p = p + 1
	goto L
N:
	bg = U - 7
	if 9 < uint64(bg) {
		goto m
	}
	switch base.I32_wrap_i64(bg) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto m
	case 8:
		goto O
	default:
		V = U
		goto g
	}
o:
	goto N
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1 + 7
	bz = Fn19948(m, 8558023, f)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	P = 1
	Q = g
	R = Z
	S = bz
	goto h
O:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+7))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	if ch^8317981851476258668|(ci^116) != 0 {
		goto m
	}
	V = 16
	goto g
P:
	if c == 1 {
		goto Q
	}
	aO = k
R:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aO+g))) = aP
	bH = Fn28022(m, g)
	a = m.M
	aQ = bH + g + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bI == aP {
		z = l0
		A = g
		B = Z
		goto k
	}
	t = l0
	n = aQ
	h = Z
S:
	aR = Fn28022(m, n)
	a = m.M
	u = n + aR + 1
	K = Fn28022(m, u)
	a = m.M
	switch aR - 3 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
		q = t
		r = h
	}
d:
	a0 = u + K + 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if bT != 0 {
		t = q
		n = a0
		h = r
		goto S
	}
	z = q
	A = g
	B = r
	goto k
q:
	goto P
r:
	*(*uint8)(unsafe.Add(a, uint32(aL+g))) = uint8(aM)
	av = bl
	aA = aN
	i = bk + 1
	goto K
e:
	aL = w
	aM = x
	aN = y
	bk = E
	bl = aw
	goto r
t:
	w = aJ
	x = aK
	y = 1
	E = bj
	goto e
W:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aI)
	bi = i + 1
	aJ = base.I32_wrap_i64(bi)
	aK = aI
	bj = bi
	goto t
X:
	aH = 0
	if base.B2i32(c == aH)&base.B2i32(l == 63) == aH {
		goto Y
	}
Z:
	w = k
	x = 0
	y = 1
	E = i
	goto e
aa:
	if l == 38 {
		goto W
	}
	w = k
	x = 0
	y = 2
	E = i
	goto e
l:
	if c != 1 {
		goto X
	}
	if base.B2i32(l != 61)&base.B2i32(l != 38) != 0 {
		aJ = k
		aK = b
		bj = i
		goto t
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aa-1))))
	if bE == 0 {
		goto ab
	}
	goto aa
M:
	if d == 38 {
		b = d
		e = p
		goto b
	}
	if d == 61 {
		b = d
		e = p
		goto b
	}
	goto s
ab:
	I = aC
	D = aw
ac:
	J = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(I+J))))
	if v == 0 {
		goto ad
	}
	if v == 35 {
		goto ae
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bF == 38 {
		goto af
	}
	I = I + 1
	D = D + 1
	goto ac
ad:
	b = v
	e = D
	c = J
	goto b
ae:
	b = v
	e = D
	c = J
	goto b
af:
	b = v
	e = D
	c = J
	goto b
Y:
	if c != 2 {
		w = k
		x = b
		y = c
		E = i
		goto e
	}
	if l != 38 {
		w = k
		x = b
		y = c
		E = i
		goto e
	}
	goto Z
Q:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bG)
	aO = base.I32_wrap_i64(i) + 1
	goto R
ag:
	if aS < am&-129 {
		goto ah
	}
	q = t
	r = am | h&aT
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	bP = Fn19948(m, 8575363, F+-32)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	P = 1
	Q = g
	R = h
	S = bP
	goto h
u:
	aU = *(*int32)(unsafe.Add(a, uint32(af)))
	if aU == 0 {
		goto n
	}
	L = af + 4
	ag = aU
ai:
	bO = Fn28022(m, ag)
	a = m.M
	if bO == K {
		goto aj
	}
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aZ != 0 {
		L = L + 8
		ag = aZ
		goto ai
	}
	goto n
U:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if bN != 1701080941 {
		q = t
		r = h
		goto d
	}
	ae = 8512142
	aS = h & 135
	aT = -136
	af = 23787008
	goto u
V:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if bL^1751343459|(bM^101) != 0 {
		q = t
		r = h
		goto d
	}
	ae = 8844183
	aS = 393216
	aT = -393217
	af = 23786976
	goto u
T:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if bJ^26230|(bK^115) != 0 {
		q = t
		r = h
		goto d
	}
	q = u
	r = h
	goto d
al:
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am != 0 {
		goto ag
	}
	goto n
aj:
	ah = 0
	if K == ah {
		al = ah
		goto v
	}
	ai = u
	aj = ag
	aV = K
am:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aW == aX {
		goto an
	}
	al = aW - aX
v:
	if al == 0 {
		goto al
	}
	goto ak
an:
	ak = 1
	aY = aV - ak
	if aY != 0 {
		ai = ai + ak
		aj = aj + ak
		aV = aY
		goto am
	}
	al = ah
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ae
	bR = Fn19948(m, 8575694, F+-16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	P = 3
	Q = g
	R = h
	S = bR
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	if N != 0 {
		aq = ap
		ar = A
		as = B
		goto i
	}
	goto J
H:
	ap = 0
	N = *(*int32)(unsafe.Add(a, _consts[44]))
	if z == ap {
		goto w
	}
	if N == 0 {
		goto w
	}
	O = N
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	b0 = Fn28015(m, z, bZ)
	a = m.M
	if b0 == 0 {
		goto ap
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if a3 != 0 {
		O = a3
		goto ao
	}
	goto I
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	aq = ap
	ar = A
	as = B
	goto i
G:
	b7 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b7 != 0 {
		goto aq
	}
ar:
	cf = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[cf].(func(*base.Module, int32))(m, o)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aq = P
	ar = 0
	as = R
	goto i
aq:
	b8 = *(*int32)(unsafe.Add(a, _consts[47]))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 25704416
	cc = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cc - b9
	cd = 25704452
	ce = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = ce - 1
	goto ar
}
func Fn20450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, e, c, k, o, Y, x, i, Z, aa, ab, ac, aW, ad, ae int32
	var aX, aY, af, ag, aZ, a0, a1, a2, ah, ai, a3, aj, a4, ak, a5, al int32
	var a6, am, a7, a8, a9, ba, s, t, bb, an, ao, f, ap, bc, bd, be int32
	var p, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, C, u int32
	var aq, q, D, ar, d, bs, bt, as, bu, bv, J, at, y, K, bw, L int32
	var N, O, P, au, bx, av, aw, by, bz, ax, bA, bB, ay, z, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var E, bU, bV, bW, bX, F, bY, bZ, b0, az, b1, aA, v, Q, b2, aB int32
	var g, b3, aC, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, w, cm, cn, co, cp, cq, cr, G, cs, ct, cu int32
	var cv, l, aD, A, j, aE, aF, cw, h, aG, cx, cy, R, aH, aI, cz int32
	var cA, cB, H, S, T, cC, cD, cE, cF, B, aJ, U, aK, V, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, aL, cQ, cR, n, aM, cS, cT int32
	var aN, aO, aP, aQ, aR, I, W, aS, r int64
	var aT, aU, X float64
	_, _, _, _, _, _, _, _ = bc, bN, bP, bX, cg, ci, cO, cS
	aV = m.G0
	b = aV - 208
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k = b + 20
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) <= uint32(l1) {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = x + l1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aa = int32(uint32(Z) >> 4)
	if uint32(Z) <= 191 {
		s = aa
		t = 1
		goto f
	}
	switch aa - 12 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	ah = l1 + 8
	if uint32(o) <= uint32(ah) {
		goto x
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if a3 != 0 {
		goto y
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if a4 != 0 {
		goto z
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if a5 != 0 {
		goto A
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if a6 != 0 {
		goto B
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+x))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	s = a7 | (a8<<16 | a9<<24 | ba<<8)
	t = 9
f:
	aN = base.I64_extend_i32_u(t) + (base.I64_extend_i32_u(s) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(o)) < uint64(aN) {
		goto C
	}
D:
	an = s
	ao = t
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	f = ao
c:
	if f == 0 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = be + l1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch bf & 15 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3, 4:
		goto J
	case 5, 6:
		goto K
	case 7, 10:
		goto L
	case 8, 9:
		goto M
	case 11, 12:
		goto N
	default:
		n = e
	}
d:
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aM
	cS = Fn19988(m, n, 9070346, -1, aM, -1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
b:
	m.G0 = b + 208
	return
t:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	f = Y
	goto c
w:
	af = l1 + 4
	if uint32(o) <= uint32(af) {
		goto O
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(af+x))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	s = aZ | (a0<<16 | a1<<24 | a2<<8)
	t = 5
	goto f
v:
	ad = l1 + 2
	if uint32(o) <= uint32(ad) {
		goto P
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ad+x))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	s = aX | aY<<8
	t = 3
	goto f
u:
	ab = l1 + 1
	if !(uint32(o) <= uint32(ab)) {
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab+x))))
		s = aW
		t = 2
		goto f
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	f = ac
	goto c
P:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	f = ae
	goto c
O:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	f = ag
	goto c
x:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	f = ai
	goto c
y:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	f = aj
	goto c
z:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	f = ak
	goto c
A:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	f = al
	goto c
B:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	f = am
	goto c
C:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(o-bb)) < uint64(aN) {
		an = 0
		ao = 0
		goto E
	}
	goto D
F:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ap
	bc = Fn19988(m, e, 9070346, -1, ap, -1)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		goto b
	}
a:
	return
e:
	Fn20064(m, l2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
N:
	switch l3 {
	case 0:
		goto Q
	default:
	case 2:
		goto h
	}
R:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cM + f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	cN = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(cN)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 50
	cO = Fn20468(m, b+152, 0, b+24)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aL = 0
	Fn20469(m, b+24, aL, aL)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
M:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = base.I64_extend_i32_u(G) + 1
	if c != 0 {
		goto S
	}
	cu = Fn19930(m, aS)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	l = cu
T:
	if l == 0 {
		goto e
	}
	aD = 0
	if G != 0 {
		goto U
	}
	V = aD
V:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(V+l))) = uint8(cG)
	Fn20062(m, l2, l, V, 1, 14054)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
L:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn20062(m, l2, f+p, cq, 1, -1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = b2 + l1 + Q
	if aB == 0 {
		goto e
	}
	g = Fn19943(m, c, base.I64_extend_i32_s(v)+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	if v != 0 {
		goto W
	}
X:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(g+v))) = uint8(aC)
	b4 = Fn20188(m, g, b+8)
	a = m.M
	if c == aC {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(b5) <= uint32(g) {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(b6) <= uint32(g) {
		goto Y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(g) < uint32(b8) {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b4 <= 0 {
		n = w
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+8))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if cm&144 != 0 {
		goto Z
	}
	co = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(co)
aa:
	if base.F64_ne(X, X) != 0 {
		goto b
	}
	cp = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(cp)
	*(*float64)(unsafe.Add(a, uint32(w))) = X
	goto b
K:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aA == 0 {
		n = e
		goto d
	}
	v = aA
	Q = f
	goto i
J:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C == 0 {
		n = e
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+p))))
	if u == 45 {
		goto ab
	}
	q = C
	D = f
ac:
	ar = D + p
	if ar == 0 {
		goto e
	}
	d = Fn19943(m, c, base.I64_extend_i32_s(q)+1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if q != 0 {
		goto ad
	}
ae:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(bt)
	as = b + 24
	aO = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu != 48 {
		goto n
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bv|32 != 120 {
		goto n
	}
	J = 1
af:
	at = 1
	y = J + at
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+J+at))))
	if K == 48 {
		J = y
		goto af
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[43]))))
	if bw&8 == 0 {
		goto ag
	}
	L = K
	N = y
	aP = aO
ah:
	O = 1
	aQ = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(L<<(uint(O)%32)))>>7)&9+L)&15) | aP<<4
	P = N + O
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d+N+O))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[43]))))
	if bx&8 != 0 {
		L = au
		N = P
		aP = aQ
		goto ah
	}
	av = P
	aR = aQ
	aw = d + P
ai:
	*(*int64)(unsafe.Add(a, uint32(as))) = aR
	if 16 < av-y {
		ay = 2
		goto o
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	z = base.B2i32(by != 0)
aj:
	if c == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(bC) <= uint32(d) {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(bD) <= uint32(d) {
		goto ak
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(d) < uint32(bF) {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = d
k:
	if z == 0 {
		goto al
	}
	bX = base.B2i32(u != 45)
	if u != 45 {
		goto r
	}
	if z != 3 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if bY&144 != 0 {
		goto am
	}
	b0 = 4
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(b0)
	*(*int64)(unsafe.Add(a, uint32(F))) = int64(-9223372036854775807 - 1)
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bo != 0 {
		n = e
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bp&144 != 0 {
		goto an
	}
	br = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(br)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto b
H:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bk != 0 {
		n = e
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bl&144 != 0 {
		goto ao
	}
	bn = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	goto b
G:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bg != 0 {
		n = e
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bh&144 == 0 {
		bj = 1
		*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bj)
		goto b
	}
	Fn19989(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
ao:
	Fn19987(m, e, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
an:
	Fn19987(m, e, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
ab:
	if C == 1 {
		n = e
		goto d
	}
	aq = 1
	q = C - aq
	D = f + aq
	goto ac
ad:
	base.MemoryCopy(m, d, ar, q)
	goto ae
o:
	z = ay
	goto aj
n:
	bz = Fn28029(m, d, 9160106)
	a = m.M
	ax = bz & 1073741823
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d+ax))))
	bB = Fn20109(m, d, as, ax+base.B2i32(bA != 0), 1)
	a = m.M
	ay = bB
	goto o
ag:
	av = y
	aR = aO
	aw = d + y
	goto ai
p:
	bJ = *(*int32)(unsafe.Add(a, _consts[45]))
	if bJ != 0 {
		goto ap
	}
aq:
	bR = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[bR].(func(*base.Module, int32))(m, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto k
q:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if bH == 0 {
		goto p
	}
	Fn19923(m, c, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto k
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
	goto k
ap:
	bK = *(*int32)(unsafe.Add(a, _consts[47]))
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = 25704416
	bO = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bO - bL
	bP = 25704452
	bQ = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = bQ - 1
	goto aq
al:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if I < 0 {
		goto ar
	}
	if u == 45 {
		goto as
	}
	W = I
at:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if bU&144 != 0 {
		goto au
	}
	bW = 4
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(E))) = W
	goto b
ar:
	aT = base.F64_convert_i64_u(I)
	if u == 45 {
		goto av
	}
	aU = aT
aw:
	Fn20066(m, l2, aU)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
av:
	aU = base.F64_neg(aT)
	goto aw
as:
	W = 0 - I
	goto at
au:
	Fn19987(m, E, W)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
r:
	if u != 45 {
		goto s
	}
	if z == 1 {
		goto s
	}
	az = 1
	v = q + az
	Q = D - az
	goto i
am:
	Fn19987(m, F, int64(-9223372036854775807-1))
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
s:
	if z != 1 {
		v = q
		Q = D
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = b1
	goto d
W:
	base.MemoryCopy(m, g, aB, v)
	goto X
l:
	cc = *(*int32)(unsafe.Add(a, _consts[45]))
	if cc != 0 {
		goto ax
	}
ay:
	ck = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[ck].(func(*base.Module, int32))(m, g)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto j
m:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if ca == 0 {
		goto l
	}
	Fn19923(m, c, g)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto j
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = g
	goto j
ax:
	cd = *(*int32)(unsafe.Add(a, _consts[47]))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 25704416
	ch = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ch - ce
	ci = 25704452
	cj = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = cj - 1
	goto ay
Z:
	Fn19989(m, w)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto aa
S:
	cs = Fn19943(m, c, aS)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	l = cs
	goto T
U:
	A = 0
	j = aD
az:
	aE = A + (f + p)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF == 92 {
		goto aA
	}
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(aF)
	aJ = A
	U = j + 1
aB:
	aK = aJ + 1
	if uint32(aK) < uint32(G) {
		A = aK
		j = U
		goto az
	}
	V = U
	goto V
aA:
	cw = Fn20461(m, aE, G-A, b+24)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(h) <= 127 {
		goto aC
	}
	if uint32(h) <= 2047 {
		goto aD
	}
	if uint32(h) <= 65535 {
		goto aE
	}
	if h == 629145 {
		B = j
		goto g
	}
	H = j + l
	S = 63
	T = 128
	cC = h&S | T
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(cC)
	cD = int32(uint32(h)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cD)
	cE = int32(uint32(h)>>6)&S | T
	*(*uint8)(unsafe.Add(a, uint32(H+2))) = uint8(cE)
	cF = int32(uint32(h)>>12)&S | T
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(cF)
	B = j + 4
g:
	aJ = A + cw - 1
	U = B
	goto aB
aC:
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(h)
	B = j + 1
	goto g
aD:
	aG = j + l
	cx = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aG+1))) = uint8(cx)
	cy = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cy)
	B = j + 2
	goto g
aE:
	R = j + l
	aH = 63
	aI = 128
	cz = h&aH | aI
	*(*uint8)(unsafe.Add(a, uint32(R+2))) = uint8(cz)
	cA = int32(uint32(h)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cA)
	cB = int32(uint32(h)>>6)&aH | aI
	*(*uint8)(unsafe.Add(a, uint32(R+1))) = uint8(cB)
	B = j + 3
	goto g
h:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn20062(m, l2, p, cK+f, 0, -1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+8)))
	if cJ&16 == 0 {
		goto R
	}
	goto h
	goto h
}
func Fn20986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, e, b, ah, d, ai, H, x, I, B, y, C, J, aj, ak, al int32
	var am, n, an, ao, ap, c, aq, ar, as, at, au, av, K, aw, ax, ay int32
	var z, L, az, aA, aB, aC, aD, r, s, aE, aF, N, O, aG, aH, aI int32
	var o, aJ, aK, aL, aM, P, aN, aO, aP, f, g, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, t, a8, a9 int32
	var h, ba, bb, Q, R, bc, bd, be, bf, S, T, bg, bh, bi, bj, p int32
	var u, U, bk, bl, bm, bn, v, V, W, bo, bp, bq, X, br, Y, bs int32
	var bt, bu, Z, bv, bw, bx, aa, by, ab, bz, bA, bB, i, bC, bD, ac int32
	var bE, bF, bG, bH, q, w, ad, bI, bJ, bK, bL, D, bM, bN, bO, bP int32
	var bQ, bR, ae, bS, bT, bU, bV, bW, bX, A, bY, bZ, j, b0, E, af int32
	var b1, b2, ag, b3, b4 int32
	var k, l, b5, b6, b7 int64
	var b8, b9, F float64
	_, _, _, _ = ax, aO, a1, a3
	G = l3
	e = m.G0
	b = e + -64
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Fn20981(m, l0, ah, base.B2i32(l1 != 1))
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if 3 <= uint32(l1) {
		goto y
	}
z:
	Fn20982(m, l0, d)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn20477(m, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
d:
	m.G0 = b - -64
	return
a:
	return
j:
	Fn20477(m, d)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn20454(m, l0, n, ag)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto d
y:
	H = 1
	x = l2 + 8
	I = H
	B = 0
A:
	y = *(*int32)(unsafe.Add(a, uint32(x-4)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(C))%64)&-6148914691236517206 != 0 {
		E = B
		goto i
	}
	J = 514
	if C&J != J {
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	if aj != 1 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)+8))
	n = ak
B:
	if n != 0 {
		goto C
	}
D:
	Fn20064(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn20477(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
i:
	af = I + 2
	if uint32(af) < uint32(l1-H) {
		x = x + 8
		I = af
		B = E
		goto A
	}
	goto z
C:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ap != 36 {
		ag = B
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aq&63)+uint32(_consts[50]))))
	switch at - 1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25704940
I:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bR == 0 {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(G)
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bX
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(A)
	bY = Fn20443(m, d, A, n+1, A)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	j = bY
l:
	Fn20442(m, e+-56)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if j == -2 {
		E = j
		goto i
	}
	if 4294967290 < uint32(j) {
		ag = j
		goto j
	}
	E = j
	goto i
k:
	if C&1 != 0 {
		goto D
	}
	al = Fn19937(m, y, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = al
	goto B
c:
	Fn20442(m, e+-56)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn20477(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
b:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if bN == 0 {
		goto I
	}
	Fn20064(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
E:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if i&2 == 0 {
		goto m
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bC != 1 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = i
	w = bD
e:
	ad = 514
	if q&ad != ad {
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bI != 1 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = bJ
K:
	if D == 0 {
		goto c
	}
	Fn20457(m, e+-56, 3, base.I64_extend_i32_s(w), D)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
F:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if t&8 != 0 {
		goto L
	}
	if t&36 != 0 {
		h = t
		goto o
	}
	if t&18 == 0 {
		h = t
		goto o
	}
	b9 = Fn19936(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	F = b9
M:
	if base.F64_ne(F, F) != 0 {
		goto N
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	h = a9
o:
	if h&2 == 0 {
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ba != 1 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = h
	u = bb
f:
	U = 514
	if p&U != U {
		goto q
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bk != 1 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = bl
O:
	if v == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V != 45 {
		goto P
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if bu != 73 {
		goto r
	}
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint64(b7) < uint64(base.I64_extend_i32_u(Z)+15) {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = 101
	*(*uint8)(unsafe.Add(a, uint32(bw+Z))) = uint8(bx)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 7
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = aa + by
	bz = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(ab+5))) = uint16(bz)
	bA = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(ab+1))) = bA
	goto b
G:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	L = 514
	if z&L != L {
		goto s
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if az != 1 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = z
	s = aA
t:
	if r&2 == 0 {
		goto u
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aE != 1 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aF
g:
	if s == 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aJ&8 == 0 {
		goto v
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aK != 74 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	aL = Fn20453(m, e+-56, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto b
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = Fn19988(m, aN, 9070346, -1, P, -1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(aQ) <= uint32(f) {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+348))
	if uint32(aR) <= uint32(f) {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+352))
	if uint32(f) < uint32(aT) {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = f
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	goto c
H:
	au = Fn20439(m, c, e+-56)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = Fn19988(m, aw, 8539515, -1, K, -1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
s:
	if z&1 != 0 {
		r = z
		s = 0
		goto t
	}
	aB = Fn19937(m, c, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	r = aD
	s = aB
	goto t
u:
	N = r & 65535
	if r&16 != 0 {
		goto S
	}
	if N&1 != 0 {
		o = 0
		goto g
	}
	aH = Fn20054(m, c, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = aH
	goto g
S:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N&1024 == 0 {
		o = O
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	o = aG + O
	goto g
v:
	Fn20457(m, e+-56, 10, base.I64_extend_i32_s(o), s)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
w:
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
	if aX != 0 {
		goto T
	}
U:
	a5 = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[a5].(func(*base.Module, int32))(m, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto h
x:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+528))
	if aV == 0 {
		goto w
	}
	Fn19923(m, g, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto h
R:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = f
	goto h
T:
	aY = *(*int32)(unsafe.Add(a, _consts[47]))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 25704416
	a2 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = a2 - aZ
	a3 = 25704452
	a4 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = a4 - 1
	goto U
p:
	S = h & 65535
	if h&16 != 0 {
		goto V
	}
	if S&1 != 0 {
		p = h
		u = 0
		goto f
	}
	bh = Fn20054(m, c, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	p = bj
	u = bh
	goto f
N:
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint64(b5) < uint64(base.I64_extend_i32_u(Q)+9) {
		goto W
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+Q))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 1
	goto b
L:
	b8 = *(*float64)(unsafe.Add(a, uint32(c)))
	F = b8
	goto M
W:
	R = 0
	Fn20463(m, e+-56, R, 0, R)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
V:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S&1024 == 0 {
		p = h
		u = T
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	p = h
	u = bg + T
	goto f
q:
	if p&1 != 0 {
		goto c
	}
	bm = Fn19937(m, c, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	v = bm
	goto O
r:
	Fn20457(m, e+-56, 5, base.I64_extend_i32_s(u), v)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
P:
	if V != 73 {
		goto r
	}
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(uint64(b6) < uint64(base.I64_extend_i32_u(W)+14)) {
		bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bq = 85
		*(*uint8)(unsafe.Add(a, uint32(bp+W))) = uint8(bq)
		X = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 6
		br = *(*int32)(unsafe.Add(a, uint32(b)+8))
		Y = X + br
		bs = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
		*(*uint8)(unsafe.Add(a, uint32(Y+5))) = uint8(bs)
		bt = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, uint32(Y+1))) = bt
		goto b
	}
	Fn20463(m, e+-56, 5, 5, 9159980)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
Q:
	Fn20463(m, e+-56, 5, 6, 9159979)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
m:
	if i&16 != 0 {
		goto X
	}
	if i&1 != 0 {
		q = i
		w = 0
		goto e
	}
	bF = Fn20054(m, c, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	q = bH
	w = bF
	goto e
X:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&1024 == 0 {
		q = i
		w = ac
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	q = i
	w = bE + ac
	goto e
n:
	if q&1 != 0 {
		goto c
	}
	bK = Fn19937(m, c, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	D = bK
	goto K
J:
	ae = 0
	switch G - 2 {
	case 0, 2:
	default:
		j = ae
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20455(m, d, 0, bS, bT, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	j = ae
	goto l
}
func Fn21169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bx, et, c, eu, ev, i, N, by, aH, ew, e, bz, aI, bA, bB, bC int32
	var k, aJ, bD, bE, bF, aK, bG, O, bH, af, bI, aL, bJ, bK, aM, ag int32
	var bL, bM, bN, bO, bP, ex, bQ, ey, ah, f, bR, aN, ai, bS, bT, bU int32
	var l, aO, bV, bW, bX, aP, bY, P, bZ, aj, b0, aQ, b1, b2, aR, ak int32
	var b3, b4, b5, b6, b7, b8, ez, b9, n, eA, o, p, aS, ca, cb, cc int32
	var aT, cd, Q, ce, al, cf, aU, cg, ch, aV, am, ci, cj, ck, cl, cm int32
	var cn, eB, co, q, H, I, J, eC, r, cp, R, eD, D, K, aW, cq int32
	var cr, S, s, aX, cs, ct, cu, aY, cv, T, cw, an, cx, aZ, cy, cz int32
	var a0, ao, cA, cB, cC, cD, cE, cF, eE, cG, t, a1, ap, eF, eG, g int32
	var cH, a2, cI, cJ, cK, u, a3, cL, cM, cN, a4, cO, U, cP, aq, cQ int32
	var a5, cR, cS, a6, ar, cT, cU, cV, cW, cX, cY, eH, cZ, v, eI, as int32
	var eJ, eK, h, c0, a7, c1, c2, c3, w, a8, c4, c5, c6, a9, c7, V int32
	var c8, at, c9, ba, da, db, bb, au, dc, dd, de, df, dg, dh, eL, di int32
	var x, eM, L, av, W, aw, ax, eN, eO, eP, dj, eQ, eR, dk, dl, ay int32
	var dm, dn, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, az int32
	var e5, y, e6, e7, e8, do, dp, dq, bc, dr, e9, ds, bd, fa, fb, fc int32
	var aA, dt, be, du, dv, dw, fd, fe, bf, bg, bh, dx, dy, ff, X, fg int32
	var bi, fh, b, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, E, Y, G int32
	var fs, ft, dz, dA, fu, fv, fw, Z, F, dB, bj, dC, fx, fy, dD, fz int32
	var dE, fA, fB, dF, aa, dG, dH, bk, dI, dJ, j, fC, dK, dL, bl, fD int32
	var dM, fE, fF, fG, bm, fH, fI, dN, dO, fJ, z, bn, dP, dQ, dR, bo int32
	var dS, ab, dT, aB, dU, bp, dV, dW, bq, aC, dX, dY, dZ, d0, d1, d2 int32
	var fK, d3, A, d4, d5, fL, d, d6, d7, br, d8, d9, ea, B, bs, eb int32
	var ec, ed, bt, ee, ac, ef, aD, eg, bu, eh, ei, bv, aE, ej, ek, el int32
	var em, en, eo, fM, ep, C, fN, aF, bw, eq, fO int32
	var fP, fQ, fR, ad, er, ae, es, aG int64
	_, _, _, _, _ = eX, eZ, fm, fo, fy
	bx = 0
	et = m.G0
	c = et - 32
	m.G0 = c
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = eu + ev
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if i < by {
		goto z
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eC == 0 {
		goto A
	}
	r = l1 + 88
	cp = 0
	R = bx
B:
	if cp != 0 {
		goto C
	}
	Fn21151(m, l0, l1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if D == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	cr = 8
	S = (cq<<(uint(cr)%32) | int32(uint32(cq)>>(uint(cr)%32))) & 65535
	if S == 0 {
		goto s
	}
	if K <= S {
		goto s
	}
	s = S + aW
	aX = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= aX {
		goto D
	}
	cs = 255
	ct = aX & cs
	cu = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	aY = cu & cs
	if 0 <= cu {
		goto E
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	T = (cv&127 | ct<<14) & 2080895
	if 0 <= cv {
		goto F
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	an = (aY<<14 | cw&127) & 2080895
	if 0 <= cw {
		goto G
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	aZ = cx | T<<14
	cy = base.I32_extend8_s(cx)
	if 0 <= cy {
		goto H
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(s)+5)))
	a0 = cz&255 | an<<14
	ao = an | T<<7
	if 0 <= cz {
		goto I
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(s)+6)))
	cB = cA&255 | aZ<<14
	if 0 <= cA {
		goto J
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(s)+7)))
	cE = cD&255 | a0<<14
	cF = cB & 2080895
	if 0 <= cD {
		goto K
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	cG = 15
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(cE<<8&532709120|(eE|cF<<(uint(cG)%32))) | base.I64_extend_i32_u(int32(uint32(cy)>>3)&cG|ao<<4)<<32
	t = 9
c:
	a1 = t + S
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_u(a1)
	ap = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eF <= ap {
		W = a1
		aw = ap
		ax = R
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	g = eG + ap
	cH = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	a2 = cH & 255
	if 0 <= cH {
		goto L
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	cJ = cI & 255
	if 0 <= cI {
		goto M
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= cK {
		goto N
	}
	u = c + 24
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= a3 {
		goto O
	}
	cL = 255
	cM = a3 & cL
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	a4 = cN & cL
	if 0 <= cN {
		goto P
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	U = (cO&127 | cM<<14) & 2080895
	if 0 <= cO {
		goto Q
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	aq = (a4<<14 | cP&127) & 2080895
	if 0 <= cP {
		goto R
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	a5 = cQ | U<<14
	cR = base.I32_extend8_s(cQ)
	if 0 <= cR {
		goto S
	}
	cS = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	a6 = cS&255 | aq<<14
	ar = aq | U<<7
	if 0 <= cS {
		goto T
	}
	cT = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	cU = cT&255 | a5<<14
	if 0 <= cT {
		goto U
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	cX = cW&255 | a6<<14
	cY = cU & 2080895
	if 0 <= cW {
		goto V
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	cZ = 15
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(cX<<8&532709120|(eH|cY<<(uint(cZ)%32))) | base.I64_extend_i32_u(int32(uint32(cR)>>3)&cZ|ar<<4)<<32
	v = 9
d:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = eI & 2147483647
	as = v
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = ap + as
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	W = a1
	aw = eJ
	ax = R
n:
	if W <= aw {
		cp = W
		R = ax
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(c))) = eN
	Fn21098(m, dj, 9282409, c)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
t:
	es = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ae + es
	fL = *(*int32)(unsafe.Add(a, uint32(d5)))
	d = fL + base.I32_wrap_i64(ae)
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if d6 < 0 {
		goto W
	}
	bw = d6
X:
	eq = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(bw) >> (uint(eq) % 32))
	fO = bw & eq
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(fO)
	goto b
A:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if fg&1 == 0 {
		goto Y
	}
Z:
	fi = *(*int32)(unsafe.Add(a, _consts[45]))
	if fi != 0 {
		goto aa
	}
ab:
	fq = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[fq].(func(*base.Module, int32))(m, N)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto b
u:
	if dn == 0 {
		goto ac
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if eS&1 != 0 {
		goto ad
	}
	Fn21170(m, l0, l1, dm)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = m.G0
	az = e4 - 16
	m.G0 = az
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e5 == 0 {
		goto ae
	}
af:
	m.G0 = az + 16
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
z:
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ew <= i {
		goto ag
	}
	o = i + aH
	p = c + 24
	aS = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= aS {
		goto ah
	}
	ca = 255
	cb = aS & ca
	cc = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	aT = cc & ca
	if 0 <= cc {
		goto ai
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	Q = (cd&127 | cb<<14) & 2080895
	if 0 <= cd {
		goto aj
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	al = (aT<<14 | ce&127) & 2080895
	if 0 <= ce {
		goto ak
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aU = cf | Q<<14
	cg = base.I32_extend8_s(cf)
	if 0 <= cg {
		goto al
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	aV = ch&255 | al<<14
	am = al | Q<<7
	if 0 <= ch {
		goto am
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	cj = ci&255 | aU<<14
	if 0 <= ci {
		goto an
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cm = cl&255 | aV<<14
	cn = cj & 2080895
	if 0 <= cl {
		goto ao
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	co = 15
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cm<<8&532709120|(eB|cn<<(uint(co)%32))) | base.I64_extend_i32_u(int32(uint32(cg)>>3)&co|am<<4)<<32
	q = 9
e:
	fP = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	fQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = fP + fQ
	H = i + q
	I = 0
	J = bx
k:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(H)
	ay = N
	dm = I
	dn = J
	goto u
ag:
	e = by + aH
	bz = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aI = bz & 255
	if 0 <= bz {
		ah = aI
		goto p
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	bB = bA & 255
	if 0 <= bA {
		goto ap
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= bC {
		goto aq
	}
	k = c + 24
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= aJ {
		goto ar
	}
	bD = 255
	bE = aJ & bD
	bF = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aK = bF & bD
	if 0 <= bF {
		goto as
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	O = (bG&127 | bE<<14) & 2080895
	if 0 <= bG {
		goto at
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	af = (aK<<14 | bH&127) & 2080895
	if 0 <= bH {
		goto au
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aL = bI | O<<14
	bJ = base.I32_extend8_s(bI)
	if 0 <= bJ {
		goto av
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	aM = bK&255 | af<<14
	ag = af | O<<7
	if 0 <= bK {
		goto aw
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bM = bL&255 | aL<<14
	if 0 <= bL {
		goto ax
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bO = bN&255 | aM<<14
	bP = bM & 2080895
	if 0 <= bN {
		goto ay
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bQ = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bO<<8&532709120|(ex|bP<<(uint(bQ)%32))) | base.I64_extend_i32_u(int32(uint32(bJ)>>3)&bQ|ag<<4)<<32
f:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = ey & 2147483647
p:
	if i == ah {
		goto az
	}
	f = i + aH
	bR = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aN = bR & 255
	ai = 1
	if 0 <= bR {
		goto aA
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	bT = bS & 255
	if 0 <= bS {
		goto aB
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if 0 <= bU {
		goto aC
	}
	l = c + 24
	aO = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= aO {
		goto aD
	}
	bV = 255
	bW = aO & bV
	bX = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aP = bX & bV
	if 0 <= bX {
		goto aE
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	P = (bY&127 | bW<<14) & 2080895
	if 0 <= bY {
		goto aF
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	aj = (aP<<14 | bZ&127) & 2080895
	if 0 <= bZ {
		goto aG
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aQ = b0 | P<<14
	b1 = base.I32_extend8_s(b0)
	if 0 <= b1 {
		goto aH
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	aR = b2&255 | aj<<14
	ak = aj | P<<7
	if 0 <= b2 {
		goto aI
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	b4 = b3&255 | aQ<<14
	if 0 <= b3 {
		goto aJ
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	b7 = b6&255 | aR<<14
	b8 = b4 & 2080895
	if 0 <= b6 {
		goto aK
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	b9 = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b7<<8&532709120|(ez|b8<<(uint(b9)%32))) | base.I64_extend_i32_u(int32(uint32(b1)>>3)&b9|ak<<4)<<32
	n = 9
g:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = i + n
	I = eA & 2147483647
	J = ai
	goto k
ap:
	ah = aI<<7&16256 | bB
	goto p
aq:
	ah = bB<<7&16256 | aI<<14&2080768 | bC
	goto p
ar:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aJ) & 255
	goto f
as:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bE<<7&16256 | aK)
	goto f
at:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(O | aK<<7&16256)
	goto f
au:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(af | O<<7)
	goto f
av:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aL|af<<7) | base.I64_extend_i32_u(int32(uint32(O)>>18))<<32
	goto f
aw:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aM|aL<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ag)>>18))<<32
	goto f
ax:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bM&-266354561|aM<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ag)>>11))<<32
	goto f
ay:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bO&-266354561|bP<<7) | base.I64_extend_i32_u(int32(uint32(ag)>>4))<<32
	goto f
az:
	H = i
	I = 0
	J = 1
	goto k
aA:
	H = i + 1
	I = aN
	J = ai
	goto k
aB:
	H = i + 2
	I = aN<<7&16256 | bT
	J = ai
	goto k
aC:
	H = i + 3
	I = bT<<7&16256 | aN<<14&2080768 | bU
	J = ai
	goto k
aD:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aO) & 255
	n = 1
	goto g
aE:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bW<<7&16256 | aP)
	n = 2
	goto g
aF:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(P | aP<<7&16256)
	n = 3
	goto g
aG:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aj | P<<7)
	n = 4
	goto g
aH:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aQ|aj<<7) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	n = 5
	goto g
aI:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aR|aQ<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ak)>>18))<<32
	n = 6
	goto g
aJ:
	b5 = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b4&-266354561|aR<<(uint(b5)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ak)>>11))<<32
	n = b5
	goto g
aK:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b7&-266354561|b8<<7) | base.I64_extend_i32_u(int32(uint32(ak)>>4))<<32
	n = 8
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aS) & 255
	q = 1
	goto e
ai:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cb<<7&16256 | aT)
	q = 2
	goto e
aj:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(Q | aT<<7&16256)
	q = 3
	goto e
ak:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(al | Q<<7)
	q = 4
	goto e
al:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aU|al<<7) | base.I64_extend_i32_u(int32(uint32(Q)>>18))<<32
	q = 5
	goto e
am:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aV|aU<<7&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	q = 6
	goto e
an:
	ck = 7
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cj&-266354561|aV<<(uint(ck)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>11))<<32
	q = ck
	goto e
ao:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cm&-266354561|cn<<7) | base.I64_extend_i32_u(int32(uint32(am)>>4))<<32
	q = 8
	goto e
C:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dl == dk {
		goto b
	}
	ay = dl
	dm = dk
	dn = R
	goto u
a:
	return
s:
	eK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eK <= K {
		W = S
		aw = K
		ax = R
		goto n
	}
	h = K + aW
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	a7 = c0 & 255
	if 0 <= c0 {
		goto aL
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	c2 = c1 & 255
	if 0 <= c1 {
		goto aM
	}
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if 0 <= c3 {
		goto aN
	}
	w = c + 24
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= a8 {
		goto aO
	}
	c4 = 255
	c5 = a8 & c4
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	a9 = c6 & c4
	if 0 <= c6 {
		goto aP
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	V = (c7&127 | c5<<14) & 2080895
	if 0 <= c7 {
		goto aQ
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	at = (a9<<14 | c8&127) & 2080895
	if 0 <= c8 {
		goto aR
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ba = c9 | V<<14
	da = base.I32_extend8_s(c9)
	if 0 <= da {
		goto aS
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	bb = db&255 | at<<14
	au = at | V<<7
	if 0 <= db {
		goto aT
	}
	dc = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	dd = dc&255 | ba<<14
	if 0 <= dc {
		goto aU
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	dg = df&255 | bb<<14
	dh = dd & 2080895
	if 0 <= df {
		goto aV
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	di = 15
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dg<<8&532709120|(eL|dh<<(uint(di)%32))) | base.I64_extend_i32_u(int32(uint32(da)>>3)&di|au<<4)<<32
	x = 9
h:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = eM & 2147483647
	av = x
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = L
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_u(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = av + K
	W = L
	aw = K
	ax = 1
	goto n
D:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(aX) & 255
	t = 1
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(ct<<7&16256 | aY)
	t = 2
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(T | aY<<7&16256)
	t = 3
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(an | T<<7)
	t = 4
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(aZ|an<<7) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	t = 5
	goto c
I:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(a0|aZ<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ao)>>18))<<32
	t = 6
	goto c
J:
	cC = 7
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(cB&-266354561|a0<<(uint(cC)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ao)>>11))<<32
	t = cC
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(cE&-266354561|cF<<7) | base.I64_extend_i32_u(int32(uint32(ao)>>4))<<32
	t = 8
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = a2
	as = 1
	goto o
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = a2<<7&16256 | cJ
	as = 2
	goto o
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = cJ<<7&16256 | a2<<14&2080768 | cK
	as = 3
	goto o
O:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(a3) & 255
	v = 1
	goto d
P:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(cM<<7&16256 | a4)
	v = 2
	goto d
Q:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(U | a4<<7&16256)
	v = 3
	goto d
R:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(aq | U<<7)
	v = 4
	goto d
S:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(a5|aq<<7) | base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
	v = 5
	goto d
T:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(a6|a5<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ar)>>18))<<32
	v = 6
	goto d
U:
	cV = 7
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(cU&-266354561|a6<<(uint(cV)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ar)>>11))<<32
	v = cV
	goto d
V:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(cX&-266354561|cY<<7) | base.I64_extend_i32_u(int32(uint32(ar)>>4))<<32
	v = 8
	goto d
aL:
	L = a7
	av = 1
	goto q
aM:
	L = a7<<7&16256 | c2
	av = 2
	goto q
aN:
	L = c2<<7&16256 | a7<<14&2080768 | c3
	av = 3
	goto q
aO:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(a8) & 255
	x = 1
	goto h
aP:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(c5<<7&16256 | a9)
	x = 2
	goto h
aQ:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(V | a9<<7&16256)
	x = 3
	goto h
aR:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(at | V<<7)
	x = 4
	goto h
aS:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(ba|at<<7) | base.I64_extend_i32_u(int32(uint32(V)>>18))<<32
	x = 5
	goto h
aT:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bb|ba<<7&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>18))<<32
	x = 6
	goto h
aU:
	de = 7
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dd&-266354561|bb<<(uint(de)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>11))<<32
	x = de
	goto h
aV:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dg&-266354561|dh<<7) | base.I64_extend_i32_u(int32(uint32(au)>>4))<<32
	x = 8
	goto h
ac:
	fR = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	d5 = ay
	ae = fR
	goto t
ad:
	eT = *(*int32)(unsafe.Add(a, _consts[45]))
	if eT != 0 {
		goto aW
	}
aX:
	e1 = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[e1].(func(*base.Module, int32))(m, ay)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto b
aW:
	eU = *(*int32)(unsafe.Add(a, _consts[47]))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = 25704416
	eY = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eY - eV
	eZ = 25704452
	e0 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = e0 - 1
	goto aX
ae:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+68))
	if e7 == 1 {
		goto aY
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aA = fc + y
	dt = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	be = dt & 255
	if 0 <= dt {
		goto aZ
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(aA)+1)))
	dv = du & 255
	if 0 <= du {
		goto a0
	}
	dw = int32(*(*int8)(unsafe.Add(a, uint32(aA)+2)))
	if 0 <= dw {
		goto a1
	}
	fd = Fn21152(m, aA, az+8)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bf = fd
	bg = fe & 2147483647
v:
	bh = bg
	dx = bf + y
a2:
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(bh) >> (uint(dy) % 32))
	ff = bh & dy
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(ff)
	X = dx
l:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(X)
	goto af
aY:
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(e8)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	do = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if do < dq {
		goto a3
	}
	bc = dq
a4:
	if bc <= y {
		goto a5
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dp)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(dr+y))))
	if e9 != 0 {
		goto a6
	}
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(ds)
	bd = y + ds
	if bc <= bd {
		goto w
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bd+dr))))
	if fa != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	X = y + 2
	goto l
a3:
	bc = do
	goto a4
a5:
	X = y
	goto l
a6:
	X = y
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	X = bd
	goto l
aZ:
	bh = be
	dx = y + 1
	goto a2
a0:
	bf = 2
	bg = be<<7&16256 | dv
	goto v
a1:
	bf = 3
	bg = dv<<7&16256 | be<<14&2080768 | dw
	goto v
a7:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y == 0 {
		goto a8
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fs == 1 {
		goto a9
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	Z = G + (Y ^ -1)
	F = fw + Z<<1
	if F <= 127 {
		goto ba
	}
	if 16384 <= uint32(F) {
		goto bb
	}
	if Z != 0 {
		goto bc
	}
bd:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dE = b + fz
	fA = F & 127
	*(*uint8)(unsafe.Add(a, uint32(dE)+1)) = uint8(fA)
	fB = int32(uint32(F)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(fB)
	dF = 2
be:
	aa = G + dF - 1
m:
	dG = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
a8:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = dH
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dI = 40
	dJ = b + dI
	j = E + dJ
	*(*int32)(unsafe.Add(a, uint32(bk))) = j
	fC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dK = fC - E
	dL = dK - dI
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = dK - 39
	if E == dH {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if uint32(E) <= uint32(bl) {
		goto bf
	}
	if bl != 0 {
		goto bg
	}
	dM = 64
bh:
	ad = base.I64_extend_i32_s(dM)
bi:
	if uint64(ad) < uint64(base.I64_extend_i32_u(E)) {
		ad = ad << 1
		goto bi
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	fF = Fn19928(m)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF != 0 {
		goto y
	}
	bm = Fn19932(m, fE, ad)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if bm == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = bm
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(ad)
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	dN = bm
	dO = fI
bj:
	if E != 0 {
		goto bk
	}
bl:
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = fJ + E
x:
	z = l1 + 88
	bn = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= bn {
		goto bm
	}
	dP = 255
	dQ = bn & dP
	dR = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bo = dR & dP
	if 0 <= dR {
		goto bn
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	ab = (dS&127 | dQ<<14) & 2080895
	if 0 <= dS {
		goto bo
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	aB = (bo<<14 | dT&127) & 2080895
	if 0 <= dT {
		goto bp
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bp = dU | ab<<14
	dV = base.I32_extend8_s(dU)
	if 0 <= dV {
		goto bq
	}
	dW = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	bq = dW&255 | aB<<14
	aC = aB | ab<<7
	if 0 <= dW {
		goto br
	}
	dX = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	dY = dX&255 | bp<<14
	if 0 <= dX {
		goto bs
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	d1 = d0&255 | bq<<14
	d2 = dY & 2080895
	if 0 <= d0 {
		goto bt
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	d3 = 15
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(d1<<8&532709120|(fK|d2<<(uint(d3)%32))) | base.I64_extend_i32_u(int32(uint32(dV)>>3)&d3|aC<<4)<<32
	A = 9
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	er = base.I64_extend_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = er
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d4 == 0 {
		goto b
	}
	d5 = d4
	ae = er
	goto t
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	b = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = b
	if b != 0 {
		goto a7
	}
	goto Z
aa:
	fj = *(*int32)(unsafe.Add(a, _consts[47]))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = 25704416
	fn = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = fn - fk
	fo = 25704452
	fp = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = fp - 1
	goto ab
a9:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ft == 0 {
		aa = G
		goto m
	}
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(G+b))) = uint8(dz)
	dA = G + 1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fu != dz {
		fv = 0
		*(*uint8)(unsafe.Add(a, uint32(dA+b))) = uint8(fv)
		aa = G + 2
		goto m
	}
	aa = dA
	goto m
ba:
	*(*uint8)(unsafe.Add(a, uint32(Y+b))) = uint8(F)
	aa = G
	goto m
bb:
	if uint32(F) < 268435456 {
		goto bu
	}
	dB = 5
bv:
	if uint32(F) < 2097152 {
		goto bw
	}
	bj = dB
bx:
	if Z != 0 {
		goto by
	}
bz:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fy = Fn20347(m, b+fx, base.I64_extend_i32_u(F))
	a = m.M
	dF = bj
	goto be
bu:
	dB = 4
	goto bv
bw:
	bj = 3
	goto bx
by:
	dC = Y + b
	base.MemoryCopy(m, dC+bj, dC+1, Z)
	goto bz
bc:
	dD = Y + b
	base.MemoryCopy(m, dD+2, dD+1, Z)
	goto bd
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto x
bf:
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	dN = fD
	dO = 0
	goto bj
bg:
	dM = bl
	goto bh
bk:
	base.MemoryCopy(m, dN+dO, dJ, E)
	goto bl
bm:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bn) & 255
	A = 1
	goto i
bn:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dQ<<7&16256 | bo)
	A = 2
	goto i
bo:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(ab | bo<<7&16256)
	A = 3
	goto i
bp:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(aB | ab<<7)
	A = 4
	goto i
bq:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bp|aB<<7) | base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
	A = 5
	goto i
br:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bq|bp<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aC)>>18))<<32
	A = 6
	goto i
bs:
	dZ = 7
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dY&-266354561|bq<<(uint(dZ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aC)>>11))<<32
	A = dZ
	goto i
bt:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(d1&-266354561|d2<<7) | base.I64_extend_i32_u(int32(uint32(aC)>>4))<<32
	A = 8
	goto i
W:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ae
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	br = d7 & 255
	if 0 <= d7 {
		aF = br
		aG = es
		goto r
	}
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	d9 = d8 & 255
	if 0 <= d8 {
		goto bA
	}
	ea = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= ea {
		goto bB
	}
	B = c + 24
	bs = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= bs {
		goto bC
	}
	eb = 255
	ec = bs & eb
	ed = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	bt = ed & eb
	if 0 <= ed {
		goto bD
	}
	ee = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	ac = (ee&127 | ec<<14) & 2080895
	if 0 <= ee {
		goto bE
	}
	ef = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aD = (bt<<14 | ef&127) & 2080895
	if 0 <= ef {
		goto bF
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bu = eg | ac<<14
	eh = base.I32_extend8_s(eg)
	if 0 <= eh {
		goto bG
	}
	ei = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	bv = ei&255 | aD<<14
	aE = aD | ac<<7
	if 0 <= ei {
		goto bH
	}
	ej = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	ek = ej&255 | bu<<14
	if 0 <= ej {
		goto bI
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	en = em&255 | bv<<14
	eo = ek & 2080895
	if 0 <= em {
		goto bJ
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ep = 15
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(en<<8&532709120|(fM|eo<<(uint(ep)%32))) | base.I64_extend_i32_u(int32(uint32(eh)>>3)&ep|aE<<4)<<32
	C = 9
j:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = fN & 2147483647
	aG = base.I64_extend_i32_u(C)
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ae + aG
	bw = aF
	goto X
bA:
	aF = br<<7&16256 | d9
	aG = 2
	goto r
bB:
	aF = d9<<7&16256 | br<<14&2080768 | ea
	aG = 3
	goto r
bC:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(bs) & 255
	C = 1
	goto j
bD:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ec<<7&16256 | bt)
	C = 2
	goto j
bE:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ac | bt<<7&16256)
	C = 3
	goto j
bF:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(aD | ac<<7)
	C = 4
	goto j
bG:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(bu|aD<<7) | base.I64_extend_i32_u(int32(uint32(ac)>>18))<<32
	C = 5
	goto j
bH:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(bv|bu<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aE)>>18))<<32
	C = 6
	goto j
bI:
	el = 7
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ek&-266354561|bv<<(uint(el)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aE)>>11))<<32
	C = el
	goto j
bJ:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(en&-266354561|eo<<7) | base.I64_extend_i32_u(int32(uint32(aE)>>4))<<32
	C = 8
	goto j
}
func Fn21173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var f, aK, cn, aL, co, aM, aN, s, cp, cq, b, cr, aO, aP, aa, e int32
	var cs, ct, cu, aQ, ab, v, aR, cv, cw, aS, c, J, K, aT, w, q int32
	var cx, cy, aU, aV, cz, cA, cB, x, n, aW, ac, aX, cC, cD, aY, cE int32
	var aZ, cF, cG, a0, y, a1, a2, ad, cH, a3, cI, cJ, cK, cL, cM, a4 int32
	var cN, cO, cP, L, cQ, cR, cS, cT, cU, ae, cV, cW, cX, af, cY, cZ int32
	var a5, c0, c1, a6, a7, ag, ah, a8, N, z, c2, a9, c3, ba, c4, bb int32
	var c5, ai, bc, bd, be, bf, bg, aj, bh, ak, c6, bi, bj, bk, al, O int32
	var c7, c8, bl, d, c9, am, an, ao, bm, bn, bo, ap, bp, aq, bq, da int32
	var br, db, dc, bs, P, A, dd, Q, bt, ar, B, o, r, de, df, bu int32
	var bv, dg, dh, di, C, p, bw, as, bx, dj, dk, by, dl, bz, dm, dn int32
	var bA, t, do, bB, bC, bD, bE, dp, bF, at, bG, au, dq, dr, bH, D int32
	var R, g, E, h, bI, av, ds, bJ, dt, du, dv, aw, dw, dx, bK, bL int32
	var dy, i, j, ax, bM, bN, bO, ay, bP, F, bQ, S, bR, az, bS, bT int32
	var aA, T, bU, bV, bW, bX, bY, bZ, dz, b0, k, dA, dB, dC, dD, U int32
	var dE, l, dF, dG, dH, b1, b2, b3, aB, b4, dI, b5, aC, dJ, dK, dL int32
	var V, b6, aD, b7, b8, b9, dM, dN, aE, aF, aG, ca, cb, dO, G, dP int32
	var aH, dQ, dR, H, cc, W, X, Y, cd, ce, Z, aI, dS, cf, dT, dU int32
	var cg, ch, ci, dV, dW, dX int32
	var u, aJ, cj, ck, cl, cm, I int64
	_, _, _ = cD, cW, dk
	f = l0 + 44
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aK != 0 {
		s = 0
		goto m
	}
	if l6 < 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+l6*12)+36))
	if aM < l7 {
		goto y
	}
	aN = l7
z:
	s = aN
m:
	u = 2
A:
	if u < base.I64_extend_i32_s(s) {
		u = u << 1
		goto A
	}
	if aK != 0 {
		goto n
	}
	aJ = u*104 + u<<2 + 80
	cp = Fn19928(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto B
	}
C:
	if aJ <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
n:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	return
x:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aL = 0
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = cn + base.B2i32(l2&64 == aL)&base.B2i32(co != aL)
	goto m
y:
	aN = aM
	goto z
D:
	aO = base.I32_wrap_i64(aJ)
	if aO != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 14192
	*(*int32)(unsafe.Add(a, uint32(l8))) = b
	aP = base.I32_wrap_i64(u)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = int32(uint32(l2)>>(uint(aa)%32)) & aa
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	e = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e + aP*104
	cs = int32(uint32(l2)>>4) & aa
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cs)
	if l2&32 == 0 {
		goto G
	}
H:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if cu != 0 {
		goto o
	}
	if l6 < 0 {
		goto I
	}
	if s <= 0 {
		goto h
	}
	bF = 56
	at = s*bF - bF
	bG = s
	au = e
J:
	dq = *(*int32)(unsafe.Add(a, uint32(l1+l6*12)+40))
	Fn21184(m, l0, dq+at, au)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bH = bG - 1
	if bH != 0 {
		at = at - 56
		bG = bH
		au = au + 104
		goto J
	}
h:
	dV = *(*int32)(unsafe.Add(a, uint32(f)))
	if dV != 0 {
		goto o
	}
	Fn21181(m, l0, b)
	a = m.M
	dW = m.ExcPending
	if dW == 0 {
		return
	}
a:
	return
B:
	b = Fn19930(m, aJ)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if b != 0 {
		goto D
	}
	goto C
E:
	base.MemoryFill(m, b, int32(0), aO)
	goto F
G:
	Fn21172(m, f, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto H
o:
	Fn21127(m, b)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	return
c:
	if aQ <= 0 {
		goto h
	}
	cc = l1 + 32
	W = cc
	X = H
K:
	Y = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if 0 < Y {
		goto L
	}
	ch = X
M:
	ci = W + 12
	if uint32(ci) < uint32(cc+aQ*12) {
		W = ci
		X = ch
		goto K
	}
	goto h
d:
	if g == 0 {
		goto p
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI
	if h == bI {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(h) <= uint32(av) {
		goto N
	}
	if av != 0 {
		goto O
	}
	bJ = 64
P:
	I = base.I64_extend_i32_s(bJ)
Q:
	if uint64(I) < uint64(base.I64_extend_i32_u(h)) {
		I = I << 1
		goto Q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	du = Fn19928(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto r
	}
	aw = Fn19932(m, dt, I)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if aw == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(I)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bK = aw
	bL = dx
R:
	if h != 0 {
		goto S
	}
T:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dy + h
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	j = b + 168
	ax = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= ax {
		goto U
	}
	bM = 255
	bN = ax & bM
	bO = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	ay = bO & bM
	if 0 <= bO {
		goto V
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	F = (bP&127 | bN<<14) & 2080895
	if 0 <= bP {
		goto W
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	S = (ay<<14 | bQ&127) & 2080895
	if 0 <= bQ {
		goto X
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	az = bR | F<<14
	bS = base.I32_extend8_s(bR)
	if 0 <= bS {
		goto Y
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	aA = bT&255 | S<<14
	T = S | F<<7
	if 0 <= bT {
		goto Z
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	bV = bU&255 | az<<14
	if 0 <= bU {
		goto aa
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	bY = bX&255 | aA<<14
	bZ = bV & 2080895
	if 0 <= bX {
		goto ab
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	b0 = 15
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bY<<8&532709120|(dz|bZ<<(uint(b0)%32))) | base.I64_extend_i32_u(int32(uint32(bS)>>3)&b0|T<<4)<<32
	k = 9
b:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(k)
	dA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dA
	if l2&2 != 0 {
		goto ac
	}
	dD = m.G0
	U = dD - 16
	m.G0 = U
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dE == 0 {
		goto ad
	}
ae:
	m.G0 = U + 16
p:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if dP&2 != 0 {
		goto af
	}
	aH = 1
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+68))
	if dR == aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 14195
	H = aH
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + K
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	R = ad
	g = D
	E = a3
	h = K
	goto d
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ab = 0
	if l2&64 != 0 {
		H = ab
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		H = ab
		goto c
	}
	if l4 != 0 {
		goto ah
	}
	aR = 1
ai:
	if aR != 0 {
		goto aj
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if l5 <= 0 {
		goto ak
	}
	a6 = l5 & 3
	a7 = 13
	if 4 <= uint32(l5) {
		goto al
	}
	bf = l5
	bg = a7
am:
	aj = bf + l4 - 1
	bh = a6
	ak = bg
an:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bi = c6 ^ ak<<3 ^ ak
	bj = 1
	bk = bh - bj
	if bk != 0 {
		aj = aj - bj
		bh = bk
		ak = bi
		goto an
	}
	al = bi
s:
	O = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	c8 = base.I32_rem_u_s(al, c1)
	bl = *(*int32)(unsafe.Add(a, uint32(c7+c8<<2)))
	if bl == O {
		Q = O
		goto j
	}
	d = bl
ao:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c9 == l5 {
		goto ap
	}
aq:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq != 0 {
		d = bq
		goto ao
	}
	Q = O
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	bD = 0
	bE = O
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dp | 1
	R = l4
	g = bD
	E = bE
	h = l5
	goto d
ah:
	aR = l2 & 8
	goto ai
aj:
	cv = Fn21182(m, v, l4, l5)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cv
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if c == 0 {
		goto as
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == aT {
		goto at
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cx == 1 {
		goto au
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	x = q + (w ^ -1)
	n = cB + x<<1
	if n <= 127 {
		goto av
	}
	if 16384 <= uint32(n) {
		goto aw
	}
	if x != 0 {
		goto ax
	}
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = c + cE
	cF = n & 127
	*(*uint8)(unsafe.Add(a, uint32(aZ)+1)) = uint8(cF)
	cG = int32(uint32(n)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cG)
	a0 = 2
az:
	y = q + a0 - 1
e:
	a1 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
at:
	a2 = 40
	ad = c + a2
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = cH - K - a2
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if cI == 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	R = ad
	g = aT
	E = a3
	h = K
	goto d
as:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	R = J
	g = J
	E = J
	h = ab
	goto d
au:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cy == 0 {
		y = q
		goto e
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(q+c))) = uint8(aU)
	aV = q + 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if cz != aU {
		cA = 0
		*(*uint8)(unsafe.Add(a, uint32(aV+c))) = uint8(cA)
		y = q + 2
		goto e
	}
	y = aV
	goto e
av:
	*(*uint8)(unsafe.Add(a, uint32(w+c))) = uint8(n)
	y = q
	goto e
aw:
	if uint32(n) < 268435456 {
		goto aC
	}
	aW = 5
aD:
	if uint32(n) < 2097152 {
		goto aE
	}
	ac = aW
aF:
	if x != 0 {
		goto aG
	}
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cD = Fn20347(m, c+cC, base.I64_extend_i32_u(n))
	a = m.M
	a0 = ac
	goto az
aC:
	aW = 4
	goto aD
aE:
	ac = 3
	goto aF
aG:
	aX = w + c
	base.MemoryCopy(m, aX+ac, aX+1, x)
	goto aH
ax:
	aY = w + c
	base.MemoryCopy(m, aY+2, aY+1, x)
	goto ay
aA:
	cJ = Fn19928(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, _consts[45]))
	if cL != 0 {
		goto aI
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[55]))
	a5 = m.T0[cZ].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if a5 != 0 {
		D = a5
		goto i
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto aB
aI:
	cM = *(*int32)(unsafe.Add(a, _consts[56]))
	a4 = m.T0[cM].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(cO) <= 11 {
		goto aJ
	}
aK:
	cj = *(*int64)(unsafe.Add(a, _consts[58]))
	if cj <= 0 {
		goto l
	}
	ck = base.I64_extend_i32_s(a4)
	cl = int64(*(*uint32)(unsafe.Add(a, _consts[48])))
	if cj-ck <= cl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
l:
	cP = *(*int32)(unsafe.Add(a, _consts[55]))
	L = m.T0[cP].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if L == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, _consts[47]))
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[48]))
	ae = cS + cU
	*(*int32)(unsafe.Add(a, _consts[48])) = ae
	cV = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(cV) < uint32(ae) {
		goto aM
	}
aN:
	cW = 25704452
	cX = *(*int32)(unsafe.Add(a, _consts[49]))
	af = cX + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = af
	cY = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(af) <= uint32(cY) {
		D = L
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = af
	D = L
	goto i
aJ:
	*(*int32)(unsafe.Add(a, _consts[57])) = 12
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[59])) = 1
	cm = *(*int64)(unsafe.Add(a, _consts[62]))
	if cm == 0 {
		goto l
	}
	if cl < cm-ck {
		goto l
	}
	goto k
aM:
	*(*int32)(unsafe.Add(a, _consts[60])) = ae
	goto aN
ak:
	al = 13
	goto s
al:
	ag = l5
	ah = a7
	a8 = l5 & 2147483644
aO:
	N = ag + (l4 - 4)
	z = 3
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(N+z))))
	a9 = c2 ^ ah<<(uint(z)%32) ^ ah
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	ba = a9<<(uint(z)%32) ^ c3 ^ a9
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	bb = ba<<(uint(z)%32) ^ c4 ^ ba
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ai = bb<<(uint(z)%32) ^ c5 ^ bb
	bc = 4
	bd = ag - bc
	be = a8 - bc
	if be != 0 {
		ag = bd
		ah = ai
		a8 = be
		goto aO
	}
	if a6 == 0 {
		al = ai
		goto s
	}
	bf = bd
	bg = ai
	goto am
aP:
	bt = A + 12
	if P != 0 {
		goto aQ
	}
aR:
	ar = A - l5 - 28
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == 0 {
		goto aS
	}
	if ar != 0 {
		goto aT
	}
	o = d
aU:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	if de == 1 {
		goto aV
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	C = r + (B ^ -1)
	p = di + C<<1
	if p <= 127 {
		goto aW
	}
	if 16384 <= uint32(p) {
		goto aX
	}
	if C != 0 {
		goto aY
	}
aZ:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = o + dl
	dm = p & 127
	*(*uint8)(unsafe.Add(a, uint32(bz)+1)) = uint8(dm)
	dn = int32(uint32(p)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dn)
	bA = 2
a0:
	t = r + bA - 1
f:
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ar == 0 {
		goto a1
	}
a2:
	bC = t - do
a3:
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bD = A
	bE = bC + P
	goto ar
a4:
	da = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = 7
	db = Fn19928(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		Q = br
		goto j
	}
	bs = l5 + 40
	P = da - bs
	A = Fn19930(m, base.I64_extend_i32_s(P+22))
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if A != 0 {
		goto aP
	}
	Q = br
	goto j
ap:
	am = 0
	if l5 == am {
		aq = am
		goto t
	}
	an = d + 40
	ao = l4
	bm = l5
a5:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bn == bo {
		goto a6
	}
	aq = bn - bo
t:
	if aq == 0 {
		goto a4
	}
	goto aq
a6:
	ap = 1
	bp = bm - ap
	if bp != 0 {
		an = an + ap
		ao = ao + ap
		bm = bp
		goto a5
	}
	aq = am
	goto t
aQ:
	base.MemoryCopy(m, bt, d+bs, P)
	goto aR
aS:
	bC = 0
	goto a3
aT:
	o = ar
	goto aU
aV:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if df == 0 {
		t = r
		goto f
	}
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(r+o))) = uint8(bu)
	bv = r + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if dg != bu {
		dh = 0
		*(*uint8)(unsafe.Add(a, uint32(bv+o))) = uint8(dh)
		t = r + 2
		goto f
	}
	t = bv
	goto f
aW:
	*(*uint8)(unsafe.Add(a, uint32(B+o))) = uint8(p)
	t = r
	goto f
aX:
	if uint32(p) < 268435456 {
		goto a7
	}
	bw = 5
a8:
	if uint32(p) < 2097152 {
		goto a9
	}
	as = bw
ba:
	if C != 0 {
		goto bb
	}
bc:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dk = Fn20347(m, o+dj, base.I64_extend_i32_u(p))
	a = m.M
	bA = as
	goto a0
a7:
	bw = 4
	goto a8
a9:
	as = 3
	goto ba
bb:
	bx = B + o
	base.MemoryCopy(m, bx+as, bx+1, C)
	goto bc
aY:
	by = B + o
	base.MemoryCopy(m, by+2, by+1, C)
	goto aZ
a1:
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	goto a2
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto q
N:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bK = ds
	bL = 0
	goto R
O:
	bJ = av
	goto P
S:
	base.MemoryCopy(m, bK+bL, R, h)
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(ax) & 255
	k = 1
	goto b
V:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bN<<7&16256 | ay)
	k = 2
	goto b
W:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(F | ay<<7&16256)
	k = 3
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(S | F<<7)
	k = 4
	goto b
Y:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(az|S<<7) | base.I64_extend_i32_u(int32(uint32(F)>>18))<<32
	k = 5
	goto b
Z:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(aA|az<<7&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	k = 6
	goto b
aa:
	bW = 7
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bV&-266354561|aA<<(uint(bW)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>11))<<32
	k = bW
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bY&-266354561|bZ<<7) | base.I64_extend_i32_u(int32(uint32(T)>>4))<<32
	k = 8
	goto b
ac:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB | 2
	Fn21161(m, l0, e)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto p
ad:
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+68))
	if dG == 1 {
		goto bd
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	V = dL + l
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aD = b6 & 255
	if 0 <= b6 {
		goto be
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(V)+1)))
	b8 = b7 & 255
	if 0 <= b7 {
		goto bf
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(V)+2)))
	if 0 <= b9 {
		goto bg
	}
	dM = Fn21152(m, V, U+8)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aE = dM
	aF = dN & 2147483647
u:
	aG = aF
	ca = aE + l
bh:
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = int32(uint32(aG) >> (uint(cb) % 32))
	dO = aG & cb
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(dO)
	G = ca
g:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_s(G)
	goto ae
bd:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if b1 < b3 {
		goto bi
	}
	aB = b3
bj:
	if aB <= l {
		goto bk
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b4+l))))
	if dI != 0 {
		goto bl
	}
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(b5)
	aC = l + b5
	if aB <= aC {
		goto v
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC+b4))))
	if dJ != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 1
	G = l + 2
	goto g
bi:
	aB = b1
	goto bj
bk:
	G = l
	goto g
bl:
	G = l
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 0
	G = aC
	goto g
be:
	aG = aD
	ca = l + 1
	goto bh
bf:
	aE = 2
	aF = aD<<7&16256 | b8
	goto u
bg:
	aE = 3
	aF = b8<<7&16256 | aD<<14&2080768 | b9
	goto u
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 14193
	H = 1
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 14194
	H = aH
	goto c
L:
	cd = 56
	ce = Y
	Z = b + 80 + X*104
	aI = Y*cd - cd
bm:
	dS = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cf = dS + aI
	if l4 == 0 {
		goto bn
	}
	Fn21166(m, l0, l4, l5, l2, cf, Z)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
w:
	cg = ce - 1
	if cg != 0 {
		ce = cg
		Z = Z + 104
		aI = aI - 56
		goto bm
	}
	ch = Y + X
	goto M
bn:
	Fn21184(m, l0, cf, Z)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn21796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, an, c, r, ao, ap, b, aq, K, ar, as, at, L, au, av, aw int32
	var ax, h, ay, az, aA, aB, s, aC, aD, aE, A, N, O, l, o, B int32
	var aF, P, Q, R, S, aG, aH, aI, aJ, T, C, t, aK, aL, aM, aN int32
	var aO, aP, U, aQ, aR, aS, u, aT, aU, aV, aW, aX, aY, aZ, a0, V int32
	var a1, W, X, a2, a3, Y, Z, a4, aa, a5, a6, g, a7, v, a8, w int32
	var a9, ba, ab, bb, bc, bd, be, bf, bg, bh, i, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, ac, br, bs, n, bt, ad, bu, bv, bw, bx, by, bz int32
	var bA, bB, e, bC, bD, bE, D, E, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, ae, bQ, bR, bS, bT, bU, bV, x, bW, bX, j, af, bY int32
	var bZ, b0, b1, b2, b3, d, b4, b5, ag, ah, F, y, ai, b6, aj, b7 int32
	var G, ak, b8, b9, ca, al, p, f, cb, am, cc, cd, ce, cf, cg, ch int32
	var k int32
	var ci, cj, ck, cl, z, H, I, J, cm, cn, co, cp int64
	_ = aI
	q = 0
	an = m.G0
	c = an - 160
	m.G0 = c
	r = Fn21540(m, l0, 8394632)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn22008(m, ap, 8673860)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if r == 0 {
		k = q
		goto d
	}
	if b == 0 {
		k = q
		goto d
	}
	switch l1 {
	case 0, 9, 10, 12, 13, 17, 18, 19, 23, 25, 30, 36, 63, 78:
		goto x
	default:
	}
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	as = ar&235 | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if at&8 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if L != 0 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, _consts[63]))
	if aw <= 0 {
		goto j
	}
A:
	Fn21526(m, l0, 8866827, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto e
	}
	switch int32(1) {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
e:
	s = l1
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2076)))
	if aC&128 != 0 {
		goto F
	}
G:
	if s == 0 {
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	bj = bi & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(bj)
	if i == 0 {
		goto f
	}
	switch int32(1) {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
f:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bp = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[bp].(func(*base.Module, int32))(m, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(br+4)+192))
	if base.B2i32(bs != ac) == 0 {
		d = s
		goto b
	}
	n = s
k:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bt&8 == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ad != 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, _consts[63]))
	if bw <= 0 {
		goto l
	}
M:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	by = *(*int32)(unsafe.Add(a, uint32(bx<<2)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = by
	Fn21526(m, l0, 8655126, c+96)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
l:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn21362(m, l0, bA, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto b
	}
N:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bC != 0 {
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if bD&4 == 0 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if bE&2 == 0 {
		goto c
	}
	D = l0 + 1056
	Fn22200(m, D)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	E = Fn21797(m, l0, c+148, c+156)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if bG != 0 {
		goto t
	}
	if E != 28 {
		goto t
	}
	Fn21514(m, l0, 8949754, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	bJ = bI & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(bJ)
	if e == 0 {
		goto g
	}
	switch int32(1) {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
g:
	d = 28
b:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	b5 = b4 & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(b5)
	if l2 != 0 {
		f = d
		goto m
	}
	if l1 != 0 {
		f = d
		goto m
	}
	if d != 0 {
		f = d
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	if ag == 0 {
		goto R
	}
	ah = b + 16
	F = ag
S:
	y = *(*int32)(unsafe.Add(a, uint32(F)))
	if y == 0 {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	b6 = base.B2i32(ai == 42)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y + b6
	aj = Fn21784(m, l0, b, 8580673, c+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aj != 0 {
		p = aj
		goto q
	}
	G = l0 + 1056
	Fn22200(m, G)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = cp
	ak = Fn21797(m, l0, c+148, c+156)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if ak != 0 {
		p = ak
		goto q
	}
	if ai == 42 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if b9 < 400 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn21514(m, l0, 8575718, c+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	p = 21
q:
	if l0 == 0 {
		k = p
		goto d
	}
	f = p
m:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cb&8 == 0 {
		k = f
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if am != 0 {
		goto T
	}
	ce = *(*int32)(unsafe.Add(a, _consts[63]))
	if ce <= 0 {
		k = f
		goto d
	}
U:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	cg = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	Fn21526(m, l0, 8951536, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	k = f
d:
	m.G0 = c + 160
	return k
a:
	return 0
x:
	K = 0
	if l2 == K {
		s = K
		goto E
	}
	goto y
z:
	au = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if au <= 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, _consts[63]))
	if 0 < av {
		goto A
	}
	goto j
D:
	aA = Fn21384(m, h)
	a = m.M
	if aA != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+440))
	*(*int32)(unsafe.Add(a, uint32(h)+440)) = aB | 4
	goto e
C:
	az = *(*int32)(unsafe.Add(a, uint32(h)+440))
	*(*int32)(unsafe.Add(a, uint32(h)+440)) = az | 4
	goto e
B:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+440))
	*(*int32)(unsafe.Add(a, uint32(h)+440)) = ay & -5
	goto e
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+900))
	if aD == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto u
	}
	A = c + 148
	N = 0
	O = 16385
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(N)
	if l0 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto n
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l)+84)))
	if o == 0 {
		goto V
	}
	B = o << 1
W:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(B+(l+84)))))
	if O == aF {
		goto n
	}
	P = B - 2
	if P != 0 {
		B = P
		goto W
	}
	if 14 < uint32(o) {
		goto n
	}
	Q = o
X:
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(l+Q<<(uint(R)%32))+86)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	S = o + R
	*(*uint16)(unsafe.Add(a, uint32(l)+84)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(S)
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+900))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = c + 148
	C = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if C == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	if t == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if aK != 764702 {
		goto o
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(t)+84)))
	if uint32(aL) < uint32(C) {
		goto o
	}
	aM = C - 1
	*(*uint16)(unsafe.Add(a, uint32(t)+84)) = uint16(aM)
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aO = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[aO].(func(*base.Module, int32))(m, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[aR].(func(*base.Module, int32))(m, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
u:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -1
	goto G
V:
	Q = N
	goto X
H:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto v
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	if aT == 2 {
		goto Y
	}
Z:
	aV = Fn28022(m, u)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aX = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[aX].(func(*base.Module, int32))(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if aZ&16 != 0 {
		goto aa
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	if a0 != 2 {
		goto ab
	}
	X = q
ac:
	a2 = Fn22180(m, u, X)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Y = a2
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
v:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto r
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a4&8 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aa != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = Z
	Fn21517(m, l0, 9275335, c+144)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)+192))
	if base.B2i32(a7 != 0) == 0 {
		goto N
	}
	v = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if a8&2 == v {
		n = v
		goto k
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if ci <= 0 {
		n = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 9058411
	w = Fn21784(m, l0, b, 8580673, c+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if w == 0 {
		n = v
		goto k
	}
	if uint32(w) <= 101 {
		goto ag
	}
	ab = 8590163
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ab
	Fn21514(m, l0, 8575582, c+112)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	bd = bc & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(bd)
	if g == 0 {
		goto h
	}
	switch int32(1) {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
h:
	n = w
	goto k
Y:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU == 47 {
		goto v
	}
	goto Z
aa:
	Y = q
	goto ad
ab:
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V != 0 {
		goto al
	}
	W = 0
am:
	X = aV - W
	goto ac
al:
	a1 = Fn28022(m, V)
	a = m.M
	W = a1
	goto am
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a5 <= 0 {
		goto r
	}
	goto af
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[66])))
	ab = ba
	goto ah
ak:
	bg = Fn21384(m, g)
	a = m.M
	if bg != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = bh | 4
	goto h
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = bf | 4
	goto h
ai:
	be = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = be & -5
	goto h
K:
	bm = Fn21384(m, i)
	a = m.M
	if bm != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+440))
	*(*int32)(unsafe.Add(a, uint32(i)+440)) = bn | 4
	goto f
J:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+440))
	*(*int32)(unsafe.Add(a, uint32(i)+440)) = bl | 4
	goto f
I:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+440))
	*(*int32)(unsafe.Add(a, uint32(i)+440)) = bk & -5
	goto f
L:
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bu <= 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[63]))
	if 0 < bv {
		goto M
	}
	goto l
c:
	j = 0
	if l2 != 0 {
		d = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if af&65536 != 0 {
		goto an
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if I == -1 {
		goto s
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if I == J {
		goto s
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if cm == J {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = J
	Fn21514(m, l0, 8541394, c+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = 18
	goto b
t:
	if E != 0 {
		d = E
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if bO&2 != 0 {
		goto ao
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if x == 226 {
		goto c
	}
	if x == 250 {
		goto c
	}
	if x == 552 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	Fn21514(m, l0, 8955274, c+80)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = 18
	goto b
Q:
	bM = Fn21384(m, e)
	a = m.M
	if bM != 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bN | 4
	goto g
P:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bL | 4
	goto g
O:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bK & -5
	goto g
ao:
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if cl <= 0 {
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bP&8 == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ae != 0 {
		goto aq
	}
ar:
	Fn21517(m, l0, 8654742, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
w:
	if e == 0 {
		goto i
	}
	switch int32(1) {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
	}
i:
	goto c
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bQ <= 0 {
		goto w
	}
	goto ar
au:
	bU = Fn21384(m, e)
	a = m.M
	if bU != 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bV | 4
	goto i
at:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bT | 4
	goto i
as:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bS & -5
	goto i
ap:
	Fn21514(m, l0, 8663856, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = 70
	goto b
an:
	bY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bY != 0 {
		d = j
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	if z == -1 {
		d = j
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if bZ&64|af&8192 == 0 {
		goto av
	}
	if z <= H {
		d = j
		goto b
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = H
	Fn21514(m, l0, 9232459, c - -64)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = 18
	goto b
av:
	if z != H {
		goto aw
	}
	d = j
	goto b
s:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if b2&2 != 0 {
		d = j
		goto b
	}
	if I <= 0 {
		d = j
		goto b
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if cn != 0 {
		d = j
		goto b
	}
	Fn21514(m, l0, 8898634, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = 19
	goto b
R:
	f = 0
	goto m
ax:
	p = 0
	goto q
p:
	al = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if al != 0 {
		F = al
		goto S
	}
	goto ax
T:
	cc = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if cc <= 0 {
		k = f
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, _consts[63]))
	if 0 < cd {
		goto U
	}
	k = f
	goto d
}
func Fn22257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, V, bu, g, z, s, W, X, Y, Z, l, t, A, aa, ab, bv int32
	var ac, ad, bw, ae, bx, n, af, by, B, ag, ah, ai, aj, C, ak, al int32
	var am, an, o, u, D, ao, bz, bA, bB, ap, bC, p, bD, bE, E, aq int32
	var ar, as, at, F, au, av, aw, ax, v, G, h, ay, bF, az, aA, bG int32
	var aB, aC, bH, aD, aE, aF, bI, H, aG, aH, aI, aJ, aK, aL, aM, bJ int32
	var aN, bK, bL, bM, bN, I, bO, bP, f, i, aO, bQ, bR, bS, aP, aQ int32
	var bT, J, bU, bV, aR, aS, w, aT, aU, bW, d, c, aV, bX, bY, bZ int32
	var b0, b1, b2, K, aW, b3, aX, b4, aY, b5, aZ, b6, L, b7, b8, a0 int32
	var b9, ca, cb, a1, N, a2, a3, a4, cc, cd, a5, a6, a7, a8, ce, a9 int32
	var e, O, ba, q, bb, bc, bd, be, bf, r, P, bg, bh, cf, bi, bj int32
	var cg, x, ch, bk, Q, ci, bl, R, bm, bn, bo, cj, bp, ck, bq, j int32
	var k, br, cl, cm, S, T, cn, co, bs, cp, cq, cr, bt, U, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if V == 0 {
		goto k
	}
	if l2 == 0 {
		goto e
	}
	if V != 2 {
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch bL - 8 {
	case 0:
		goto l
	default:
	case 8:
		goto m
	}
d:
	b9 = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(b9)
	ca = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ca)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	a1 = cb << 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(a1)
	N = a1 & 252
	if 8 <= uint32(N) {
		goto n
	}
	y = int32(uint32(N*b+4) >> 3)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
e:
	return
g:
	if l2 == 0 {
		goto e
	}
	switch ba - 8 {
	case 0:
		goto o
	default:
	case 8:
		goto p
	}
b:
	cp = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(cp)
	cq = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	bt = cr << 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(bt)
	U = bt & 254
	if 8 <= uint32(U) {
		goto q
	}
	y = int32(uint32(U*b+6) >> 3)
	goto f
a:
	O = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	ba = O
	q = e
	goto g
h:
	a8 = 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if int32(uint32(ce)>>(uint(a5)%32))&a8 != 0 {
		goto r
	}
	a9 = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(a6-a8))) = uint8(a9)
	e = s
	goto a
i:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cd = int32(uint32(cc)>>(uint(a2)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(a3-1))) = uint8(cd)
	e = C
	goto a
k:
	if l2 != 0 {
		goto t
	}
	g = 0
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if 7 < uint32(z) {
		ba = z
		q = g
		goto g
	}
	switch z - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		e = g
		goto a
	case 3:
		goto x
	}
t:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	g = bu
	goto u
x:
	F = g & 15 * 17
	if b == 0 {
		e = F
		goto a
	}
	au = b << 2 & 4
	av = 1
	aw = b - av
	ax = l1 + int32(uint32(aw)>>(uint(av)%32))
	if aw != 0 {
		goto y
	}
	aK = ax
	aL = au
	aM = l1 + b
z:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aN = int32(uint32(bJ) >> (uint(aL) % 32))
	bK = aN&15 | aN<<4
	*(*uint8)(unsafe.Add(a, uint32(aM-1))) = uint8(bK)
	e = F
	goto a
w:
	C = g & 3 * 85
	if b == 0 {
		e = C
		goto a
	}
	ak = 6
	al = b * ak & ak
	am = b - 1
	an = l1 + int32(uint32(am)>>2)
	if am == 0 {
		goto A
	}
	o = al
	u = l1 + b - 2
	D = an
	ao = b & -2
B:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bA = int32(uint32(bz)>>(uint(o)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(u+1))) = uint8(bA)
	bB = base.B2i32(o == 6)
	ap = D - bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if o == 6 {
		goto C
	}
	p = o + 2
D:
	bD = int32(uint32(bC)>>(uint(p)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bD)
	bE = base.B2i32(p == 6)
	if p == 6 {
		goto E
	}
	E = p + 2
F:
	aq = ap - bE
	ar = 2
	as = u - ar
	at = ao - ar
	if at != 0 {
		o = E
		u = as
		D = aq
		ao = at
		goto B
	}
	if b&1 == 0 {
		e = C
		goto a
	}
	a2 = E
	a3 = as + 2
	a4 = aq
	goto i
v:
	if g&1 != 0 {
		goto G
	}
	s = 0
H:
	if b == 0 {
		e = s
		goto a
	}
	W = 0
	X = (W - b) & 7
	Y = b - 1
	Z = l1 + int32(uint32(Y)>>3)
	if Y == W {
		goto I
	}
	l = X
	t = l1 + b - 2
	A = Z
	aa = b & -2
J:
	ab = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if int32(uint32(bv)>>(uint(l)%32))&ab != 0 {
		goto K
	}
	ac = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(t+ab))) = uint8(ac)
	ad = 0
	bw = base.B2i32(l == 7)
	ae = A - bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if l == 7 {
		goto M
	}
	n = l + 1
N:
	if int32(uint32(bx)>>(uint(n)%32))&1 != 0 {
		goto O
	}
	af = ad
P:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(af)
	by = base.B2i32(n == 7)
	if n == 7 {
		goto Q
	}
	B = n + 1
R:
	ag = ae - by
	ah = 2
	ai = t - ah
	aj = aa - ah
	if aj != 0 {
		l = B
		t = ai
		A = ag
		aa = aj
		goto J
	}
	if b&1 == 0 {
		e = s
		goto a
	}
	a5 = B
	a6 = ai + 2
	a7 = ag
	goto h
G:
	s = 255
	goto H
I:
	a5 = X
	a6 = l1 + b
	a7 = Z
	goto h
K:
	ac = -1
	goto L
M:
	n = ad
	goto N
O:
	af = -1
	goto P
Q:
	B = 0
	goto R
A:
	a2 = al
	a3 = l1 + b
	a4 = an
	goto i
C:
	p = 0
	goto D
E:
	E = 0
	goto F
y:
	v = l1 + b - 2
	G = ax
	h = au
	ay = b & -2
S:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	az = int32(uint32(bF) >> (uint(h) % 32))
	aA = 4
	bG = az&15 | az<<(uint(aA)%32)
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(bG)
	aB = 0
	aC = G - base.B2i32(h != aB)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if h != 0 {
		goto T
	}
	aD = aA
U:
	aE = int32(uint32(bH) >> (uint(aD) % 32))
	aF = 4
	bI = aE&15 | aE<<(uint(aF)%32)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bI)
	if h != 0 {
		goto V
	}
	H = 0
W:
	aG = 2
	aH = v - aG
	aI = aC - base.B2i32(h == 0)
	aJ = ay - aG
	if aJ != 0 {
		v = aH
		G = aI
		h = H
		ay = aJ
		goto S
	}
	if b&1 == 0 {
		e = F
		goto a
	}
	aK = aI
	aL = H
	aM = aH + 2
	goto z
T:
	aD = aB
	goto U
V:
	H = aF
	goto W
m:
	if b == 0 {
		goto d
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	w = 8
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = b<<3 + l1 - w
	c = bW + l1 - 6
	aV = b
X:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if int32(uint32(aU)>>(uint(w)%32)) != bX {
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if bY != aU&255 {
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if int32(uint32(aT)>>(uint(w)%32)) != bZ {
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if b0 != aT&255 {
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if int32(uint32(aS)>>(uint(w)%32)) != b1 {
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if b2 == aS&255 {
		K = 0
		goto Y
	}
c:
	K = 255
Y:
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(K)
	aW = 5
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aW))))
	*(*uint8)(unsafe.Add(a, uint32(d+aW))) = uint8(b3)
	aX = 4
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aX))))
	*(*uint8)(unsafe.Add(a, uint32(d+aX))) = uint8(b4)
	aY = 3
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aY))))
	*(*uint8)(unsafe.Add(a, uint32(d+aY))) = uint8(b5)
	aZ = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(d+aZ))) = uint8(b6)
	L = 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	*(*uint8)(unsafe.Add(a, uint32(d+L))) = uint8(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b8)
	a0 = aV - L
	if a0 != 0 {
		d = d - 8
		c = c - 6
		aV = a0
		goto X
	}
	goto d
l:
	if b == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	I = 255
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	f = bM + l1 - 3
	i = b<<2 + l1 - 4
	aO = b
Z:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bQ != bN&I {
		goto j
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bR != bO&I {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bS == bP&I {
		aP = 0
		goto aa
	}
j:
	aP = 255
aa:
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(aP)
	aQ = 2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(i+aQ))) = uint8(bT)
	J = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	*(*uint8)(unsafe.Add(a, uint32(i+J))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bV)
	aR = aO - J
	if aR != 0 {
		f = f - 3
		i = i - 4
		aO = aR
		goto Z
	}
	goto d
n:
	y = int32(uint32(N)>>3) * b
	goto f
r:
	a9 = -1
	goto s
p:
	if b == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = bq<<1 + l1 - 4
	k = bq + l1 - 2
	br = b
ab:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cl == int32(uint32(q)>>8) {
		goto ac
	}
ad:
	S = 255
ae:
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(S)
	T = 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(k+T))))
	*(*uint8)(unsafe.Add(a, uint32(j+T))) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(co)
	bs = br - T
	if bs != 0 {
		j = j - 4
		k = k - 2
		br = bs
		goto ab
	}
	goto b
o:
	if b == 0 {
		goto b
	}
	bb = l1 + b
	bc = 1
	bd = l1 + b<<(uint(bc)%32)
	if b != bc {
		goto af
	}
	R = bd
	bm = bb
ag:
	bn = 1
	bo = bm - bn
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cj != q&255 {
		goto ah
	}
	bp = 0
ai:
	*(*uint8)(unsafe.Add(a, uint32(R-bn))) = uint8(bp)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(R-2))) = uint8(ck)
	goto b
af:
	be = q & 255
	bf = b & -2
	r = bd
	P = bb
aj:
	bg = 1
	bh = P - bg
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cf != be {
		goto ak
	}
	bi = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(r-bg))) = uint8(bi)
	bj = 2
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(r-bj))) = uint8(cg)
	x = P - bj
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ch != be {
		goto am
	}
	bk = 0
an:
	*(*uint8)(unsafe.Add(a, uint32(r-3))) = uint8(bk)
	Q = r - 4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ci)
	bl = bf - 2
	if bl != 0 {
		bf = bl
		r = Q
		P = x
		goto aj
	}
	if b&1 == 0 {
		goto b
	}
	R = Q
	bm = x
	goto ag
ak:
	bi = -1
	goto al
am:
	bk = -1
	goto an
ah:
	bp = -1
	goto ai
ac:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if cm == q&255 {
		S = 0
		goto ae
	}
	goto ad
q:
	y = int32(uint32(U)>>3) * b
	goto f
}
func Fn22843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aU, aV, g, aW, G, aX, aY, aZ, a0, H, a1, a2, a3, I, u int32
	var o, J, a4, a5, a6, a7, i, v, a8, a9, ba, bb, K, L, bc, bd int32
	var N, be, bf, O, p, bg, k, w, bh, q, P, x, Q, bi, y, bj int32
	var z, bk, bl, R, A, bm, S, bn, bo, d, T, bp, bq, U, br, bs int32
	var V, bt, bu, W, bv, bw, X, bx, by, Y, bz, bA, Z, bB, bC, aa int32
	var bD, bE, ab, bF, bG, ac, bH, bI, ad, bJ, bK, ae, bL, bM, af, bN int32
	var bO, ag, bP, bQ, ah, bR, bS, b, c, ai, bT, aj, ak, bU, B, al int32
	var C, am, bV, bW, an, ao, ap, D, aq, bX, ar, bY, as, at, r, bZ int32
	var au, av, b0, b1, l, n, E, b2, b3, aw, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, ax, e, cc, cd, ay, ce, cf, az, cg, ch, aA, ci, cj, aB int32
	var ck, cl, aC, cm, cn, aD, co, cp, aE, cq, cr, aF, cs, ct, aG, cu int32
	var cv, aH, cw, cx, aI, cy, cz, aJ, cA, cB, aK, cC, cD, h, f, F int32
	var aL, cE, cF, aM, aN, aO, s, cG, aP, aQ, aR, cH, aS, cI, cJ, aT int32
	var cK int32
	var j int64
	t = 0
	aU = m.G0
	m.G0 = aU - 32
	aV = m.G0
	if aV < t {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if aW != 0 {
		goto k
	}
l:
	be = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if be == -1 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if bf <= 0 {
		goto e
	}
	O = g + 32
	p = t
m:
	if l1 != 0 {
		goto n
	}
	k = 0
o:
	w = 2
	bh = *(*int32)(unsafe.Add(a, uint32(l0+360+p<<(uint(w)%32))))
	q = bh << (uint(w) % 32)
	P = *(*int32)(unsafe.Add(a, uint32(l0+332+q)))
	x = *(*int32)(unsafe.Add(a, uint32(P)+20))
	Q = g + 68 + x<<(uint(w)%32)
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = q + (g + 48)
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bi + bj
	bk = Fn22844(m, l0, z)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto p
	}
	R = 0
	A = Fn22844(m, l0, z+1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	S = z + A + 2
	bn = Fn22844(m, l0, S)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		b = R
		c = S
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	T = d + 20
	bp = Fn22844(m, l0, T)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto q
	}
	U = d + 21
	br = Fn22844(m, l0, U)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto r
	}
	V = d + 22
	bt = Fn22844(m, l0, V)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto s
	}
	W = d + 23
	bv = Fn22844(m, l0, W)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto t
	}
	X = d + 24
	bx = Fn22844(m, l0, X)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto u
	}
	Y = d + 25
	bz = Fn22844(m, l0, Y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto v
	}
	Z = d + 26
	bB = Fn22844(m, l0, Z)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto w
	}
	aa = d + 27
	bD = Fn22844(m, l0, aa)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto x
	}
	ab = d + 28
	bF = Fn22844(m, l0, ab)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto y
	}
	ac = d + 29
	bH = Fn22844(m, l0, ac)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto z
	}
	ad = d + 30
	bJ = Fn22844(m, l0, ad)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto A
	}
	ae = d + 31
	bL = Fn22844(m, l0, ae)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto B
	}
	af = d + 32
	bN = Fn22844(m, l0, af)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto C
	}
	ag = d + 33
	bP = Fn22844(m, l0, ag)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto D
	}
	ah = d + 34
	bR = Fn22844(m, l0, ah)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto d
	}
	b = 16384
	c = ah
b:
	ai = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(x+(l0+228)))))
	if b < ai<<(uint(bT)%32)>>(uint(ai)%32) {
		B = R
		goto f
	}
	aj = A << 2
	ak = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(x+(l0+244)))))
	if ak<<(uint(bU)%32)>>(uint(ak)%32) < b {
		goto E
	}
	B = aj + 4
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = B
	al = int32(uint32(b) >> 1)
	if al != 0 {
		goto F
	}
	D = b
G:
	aq = q + O
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if A != 0 {
		goto H
	}
	ar = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(aq))) = (bX + ar) & 65535
J:
	if k != 0 {
		goto K
	}
L:
	as = *(*int32)(unsafe.Add(a, uint32(P)+24))
	at = g + 132 + as<<2
	r = 1
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	au = 3
	av = bZ + r*au
	b0 = Fn22844(m, l0, av-au)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto N
	}
O:
	aR = p + 1
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if aR < cH {
		p = aR
		goto m
	}
e:
	aT = 1
P:
	cK = m.G0
	m.G0 = cK + 32
	return aT
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if G != 0 {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto R
	}
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < a3 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = -16
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	N = bd
V:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = N - 1
	goto l
Q:
	N = G
	goto V
a:
	return 0
R:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 24
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.T0[a1].(func(*base.Module, int32))(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto S
T:
	I = t
	u = l0 + 332
	o = g + 48
W:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if a4 != 0 {
		goto X
	}
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	i = *(*int32)(unsafe.Add(a, uint32(g+68+a7<<2)))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(i))) = j
	v = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o-16))) = v
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if a8 == v {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if a9 == 0 {
		goto h
	}
g:
	ba = *(*int32)(unsafe.Add(a, uint32(J)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(g+132+ba<<2)))
	base.MemoryFill(m, bb, int32(0), int32(256))
h:
	K = 4
	L = I + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if L < bc {
		I = L
		u = u + K
		o = o + K
		goto W
	}
	goto U
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if a5 != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if a6 != 0 {
		goto h
	}
	goto Y
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = 126
	cI = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.T0[cI].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = -1
	aT = 1
	goto P
n:
	bg = *(*int32)(unsafe.Add(a, uint32(l1+p<<2)))
	k = bg
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto J
q:
	b = 1
	c = T
	goto b
r:
	b = 2
	c = U
	goto b
s:
	b = 4
	c = V
	goto b
t:
	b = 8
	c = W
	goto b
u:
	b = 16
	c = X
	goto b
v:
	b = 32
	c = Y
	goto b
w:
	b = 64
	c = Z
	goto b
x:
	b = 128
	c = aa
	goto b
y:
	b = 256
	c = ab
	goto b
z:
	b = 512
	c = ac
	goto b
A:
	b = 1024
	c = ad
	goto b
B:
	b = 2048
	c = ae
	goto b
C:
	b = 4096
	c = af
	goto b
D:
	b = 8192
	c = ag
	goto b
E:
	B = aj + 12
	goto f
F:
	C = al
	am = b
Z:
	bV = Fn22844(m, l0, c+14)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto aa
	}
	an = 0
ab:
	ao = an | am
	ap = int32(uint32(C) >> 1)
	if ap != 0 {
		C = ap
		am = ao
		goto Z
	}
	D = ao
	goto G
aa:
	an = C
	goto ab
H:
	ar = D ^ -1
	goto I
K:
	bY = *(*int32)(unsafe.Add(a, uint32(q+O)))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bY)
	goto L
N:
	l = av - 1
	n = r
	E = r<<2 + 23883680
ac:
	b2 = Fn22844(m, l0, l-1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto ad
	}
	b4 = Fn22844(m, l0, g+196)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn22844(m, l0, l)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto ae
	}
	b8 = Fn22844(m, l0, l)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto af
	}
	ca = *(*int32)(unsafe.Add(a, uint32(at)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+260+as))))
	if cb < n {
		goto ag
	}
	ax = 189
ah:
	e = ca + ax
	cc = Fn22844(m, l0, e)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		h = e
		f = 2
		goto c
	}
	ay = e + 1
	ce = Fn22844(m, l0, ay)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto ai
	}
	az = e + 2
	cg = Fn22844(m, l0, az)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto aj
	}
	aA = e + 3
	ci = Fn22844(m, l0, aA)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto ak
	}
	aB = e + 4
	ck = Fn22844(m, l0, aB)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto al
	}
	aC = e + 5
	cm = Fn22844(m, l0, aC)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto am
	}
	aD = e + 6
	co = Fn22844(m, l0, aD)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto an
	}
	aE = e + 7
	cq = Fn22844(m, l0, aE)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto ao
	}
	aF = e + 8
	cs = Fn22844(m, l0, aF)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto ap
	}
	aG = e + 9
	cu = Fn22844(m, l0, aG)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto aq
	}
	aH = e + 10
	cw = Fn22844(m, l0, aH)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto ar
	}
	aI = e + 11
	cy = Fn22844(m, l0, aI)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto as
	}
	aJ = e + 12
	cA = Fn22844(m, l0, aJ)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto at
	}
	aK = e + 13
	cC = Fn22844(m, l0, aK)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto d
	}
	h = aK
	f = 16384
c:
	F = int32(uint32(f) >> 1)
	aL = f
au:
	cE = Fn22844(m, l0, h+14)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto av
	}
	aM = 0
aw:
	aN = aM | aL
	aO = int32(uint32(F) >> 1)
	if aO != 0 {
		F = aO
		aL = aN
		goto au
	}
	s = aN
i:
	if k != 0 {
		goto ax
	}
ay:
	if n < 63 {
		r = n + 1
		goto M
	}
	goto O
ad:
	aw = n + 1
	if aw != 64 {
		l = l + 3
		n = aw
		E = E + 4
		goto ac
	}
	goto d
ae:
	s = 0
	goto i
af:
	s = 1
	goto i
ag:
	ax = 217
	goto ah
ai:
	h = ay
	f = 4
	goto c
aj:
	h = az
	f = 8
	goto c
ak:
	h = aA
	f = 16
	goto c
al:
	h = aB
	f = 32
	goto c
am:
	h = aC
	f = 64
	goto c
an:
	h = aD
	f = 128
	goto c
ao:
	h = aE
	f = 256
	goto c
ap:
	h = aF
	f = 512
	goto c
aq:
	h = aG
	f = 1024
	goto c
ar:
	h = aH
	f = 2048
	goto c
as:
	h = aI
	f = 4096
	goto c
at:
	h = aJ
	f = 8192
	goto c
av:
	aM = F
	goto aw
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = 1
	if b4 != 0 {
		goto az
	}
	aQ = s + aP
aA:
	*(*uint16)(unsafe.Add(a, uint32(k+cG<<(uint(aP)%32)))) = uint16(aQ)
	goto ay
az:
	aQ = s ^ -1
	goto aA
}
func Fn22905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ds, b, dt, a2, du, dv, dw, dx, a3, a4, a5, dy, a6, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, P, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, a7, dU, a8, a9, dV, dW, Q, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, R, d7, d8, d9, ea, eb, u, ba, bb, bc, ec, ed int32
	var o, ee, c, ef, bd, be, eg, bf, eh, ei, ej, ek, el, bg, bh, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, v, eA, bi int32
	var bj, S, T, bk, U, V, bl, W, bm, eB, bn, bo, bp, bq, X, br int32
	var eC, eD, eE, eF, eG, eH, eI, w, eJ, bs, bt, Y, Z, bu, aa, ab int32
	var bv, ac, bw, eK, bx, by, bz, bA, ad, bB, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, bC, ae, bD, bE, bF, bG, af, x, bH, bI, bJ, ag, y, bK int32
	var bL, ah, bM, bN, z, eT, bO, bP, eU, eV, ai, eW, eX, eY, eZ, bQ int32
	var aj, bR, bS, ak, bT, bU, bV, bW, al, A, bX, bY, bZ, am, B, b0 int32
	var b1, an, b2, b3, C, e0, b4, b5, e1, e2, ao, e3, e4, e5, e6, e7 int32
	var e8, e9, b6, b7, b8, fa, fb, b9, ap, ca, cb, cc, cd, aq, D, ce int32
	var cf, cg, ar, E, ch, ci, as, cj, ck, F, fc, cl, cm, fd, fe, at int32
	var ff, fg, cn, co, fh, fi, cp, d, fj, fk, fl, fm, fn, fo, fp int32
	var fq, cq, cr, cs, au, ct, fr, cu, cv, cw, cx, cy, p, av, h, cz int64
	var cA, cB, cC, aw, cD, cE, cF, ax, ay, az, cG, cH, aA, aB, G, aC int64
	var cI, aD, cJ, q, aE, i, cK, cL, cM, cN, aF, cO, cP, cQ, aG, aH int64
	var aI, cR, cS, aJ, aK, H, aL, cT, aM, cU, r, aN, j, cV, cW, cX int64
	var cY, aO, cZ, c0, c1, aP, aQ, aR, c2, c3, aS, aT, I, aU, c4, aV int64
	var c5 int64
	var fs, J, c6, c7, aW, ft, aX, c8, fu, k, s, c9, da, e, db, K float64
	var dc, dd, aY, de, df, l, L, dg, dh, f, di, N, dj, dk, aZ, dl float64
	var a0, dm, n, t, dn, do, g, dp, O, dq, dr, a1 float64
	ds = m.G0
	b = ds - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	if l2 == 0 {
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dt {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a2&1 == 0 {
		goto z
	}
	a6 = a2
A:
	if a6&2 == 0 {
		goto B
	}
C:
	if 24 <= uint32(l1) {
		goto D
	}
	switch l1 {
	case 0, 5, 9, 12, 13, 14, 21:
		goto E
	case 1, 17:
		goto F
	case 2, 23:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 6:
		goto J
	case 7, 18:
		goto K
	case 8:
		goto L
	case 10, 11:
		goto M
	default:
	case 19:
		goto N
	case 20:
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
b:
	m.G0 = b + 16
	return
z:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+124))
	m.T0[dv].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dx {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a3&20 == 4 {
		goto P
	}
	a4 = -12
Q:
	a5 = a4&a3 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(a5)
	dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dy {
		goto b
	}
	a6 = a5
	goto A
a:
	return
P:
	a4 = -10
	goto Q
B:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	m.T0[dA].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dC {
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	dE = dD | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dF {
		goto b
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
c:
	Fn22892(m, l0, l1, d)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+204))
	m.T0[fl].(func(*base.Module, int32, int32, int32))(m, l0, 2, l3)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+204))
	m.T0[fo].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b
k:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	d = cp
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
O:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	co = l2 + cn
	*(*int32)(unsafe.Add(a, uint32(b+12))) = co
	if base.B2i32(cn < 0)^base.B2i32(co < l2) != 0 {
		goto S
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn22892(m, l0, 20, fh)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto b
L:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+88))
	e8 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l3)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	b6 = 1
	b7 = 7
	b8 = base.I32_div_s(e5-b6, b7)
	a0 = float64(6.048e+08)
	dm = base.F64_sub(dl, base.F64_mul(base.F64_convert_i32_s(b8), a0))
	n = base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), a0), dl), dm)
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fb = base.I32_div_s(e8-fa, b7)
	t = base.F64_mul(base.F64_convert_i32_s(b8+fb+b6), a0)
	r = base.I64_reinterpret_f64(t)
	aN = r << 1
	if aN == 0 {
		goto l
	}
	if base.F64_ne(t, t) != 0 {
		goto l
	}
	j = base.I64_reinterpret_f64(n)
	b9 = 2047
	ap = base.I32_wrap_i64(int64(uint64(j)>>52)) & b9
	if ap != b9 {
		goto T
	}
l:
	dn = base.F64_mul(n, t)
	g = base.F64_div(dn, dn)
d:
	if base.F64_lt(g, float64(0)) != 0 {
		goto U
	}
	dp = g
V:
	O = base.F64_add(dm, dp)
	fc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fc <= 0 {
		goto W
	}
e:
	goto b
K:
	de = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	eY = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	if l1 == 7 {
		goto X
	}
	bQ = 1
Y:
	aj = eY - bQ
	if aj < 0 {
		goto Z
	}
	bR = aj
aa:
	df = base.F64_add(de, base.F64_mul(base.F64_convert_i32_s(bR), float64(-8.64e+07)))
	l = base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), float64(8.64e+07)), de), df)
	L = float64(6.048e+08)
	q = base.I64_reinterpret_f64(L)
	aE = q << 1
	if aE == 0 {
		goto m
	}
	if base.F64_ne(L, L) != 0 {
		goto m
	}
	i = base.I64_reinterpret_f64(l)
	bS = 2047
	ak = base.I32_wrap_i64(int64(uint64(i)>>52)) & bS
	if ak != bS {
		goto ab
	}
m:
	dg = base.F64_mul(l, L)
	f = base.F64_div(dg, dg)
f:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ac
	}
	di = f
ad:
	N = base.F64_add(di, df)
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e0 <= 0 {
		goto ae
	}
g:
	goto b
J:
	ft = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+88))
	eR = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, 6, l3)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	aX = float64(8.64e+07)
	c8 = base.F64_sub(ft, base.F64_mul(base.F64_convert_i32_s(eO-1), aX))
	fu = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	k = base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), aX), fu), c8)
	s = base.F64_mul(base.F64_convert_i32_s(eR), aX)
	p = base.I64_reinterpret_f64(s)
	av = p << 1
	if av == 0 {
		goto n
	}
	if base.F64_ne(s, s) != 0 {
		goto n
	}
	h = base.I64_reinterpret_f64(k)
	bC = 2047
	ae = base.I32_wrap_i64(int64(uint64(h)>>52)) & bC
	if ae != bC {
		goto af
	}
n:
	c9 = base.F64_mul(k, s)
	e = base.F64_div(c9, c9)
h:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ag
	}
	db = e
ah:
	K = base.F64_add(c8, db)
	eT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if eT <= 0 {
		goto ai
	}
i:
	goto b
H:
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+88))
	w = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, l0, 6, l3)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bs = 7
	bt = w + bs
	Y = eE - int32(uint32(eD)>>3)&15
	if Y < 0 {
		goto aj
	}
	Z = Y
ak:
	bu = 7
	aa = base.I32_rem_s(Z-eF+1, bu)
	if aa < 0 {
		goto al
	}
	ab = aa
am:
	if uint32(ab^7) < uint32(eG) {
		goto an
	}
	bv = 1
ao:
	ac = bv - ab
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eK = base.I32_rem_s(w-bw+Z, int32(7))
	bx = ac + eK
	if bt == bx {
		goto ap
	}
	by = 1
	bz = bt - bx
	cy = base.I64_rem_s(base.I64_extend_i32_s(0-ac)+base.I64_extend_i32_s(bw)+base.I64_extend_i32_s(l2)*7, base.I64_extend_i32_s(bz))
	bA = ac + base.I32_wrap_i64(cy) + base.I32_wrap_i64(cy>>63)&bz
	if bA <= by {
		goto aq
	}
	ad = bA
ar:
	if ad < w {
		goto as
	}
	bB = w
at:
	Fn22892(m, l0, 6, bB)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn22898(m, l0, 2)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn22898(m, l0, 23)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto b
I:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+88))
	v = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l3)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bi = 7
	bj = v + bi
	S = ev - int32(uint32(eu)>>3)&15
	if S < 0 {
		goto au
	}
	T = S
av:
	bk = 7
	U = base.I32_rem_s(T-ew+1, bk)
	if U < 0 {
		goto aw
	}
	V = U
ax:
	if uint32(V^7) < uint32(ex) {
		goto ay
	}
	bl = 1
az:
	W = bl - V
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eB = base.I32_rem_s(v-bm+T, int32(7))
	bn = W + eB
	if bj == bn {
		goto aA
	}
	bo = 1
	bp = bj - bn
	cx = base.I64_rem_s(base.I64_extend_i32_s(0-W)+base.I64_extend_i32_s(bm)+base.I64_extend_i32_s(l2)*7, base.I64_extend_i32_s(bp))
	bq = W + base.I32_wrap_i64(cx) + base.I32_wrap_i64(cx>>63)&bp
	if bq <= bo {
		goto aB
	}
	X = bq
aC:
	if X < v {
		goto aD
	}
	br = v
aE:
	Fn22892(m, l0, 5, br)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto b
N:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bh = l2 + bg
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bh
	if base.B2i32(bg < 0)^base.B2i32(bh < l2) != 0 {
		goto aF
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn22892(m, l0, 19, em)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+204))
	m.T0[ep].(func(*base.Module, int32, int32, int32))(m, l0, 2, l3)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+204))
	m.T0[es].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
F:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R != 0 {
		u = l2
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+132))
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		u = l2
		goto o
	}
	cw = base.I64_extend_i32_s(int32(-1)) * base.I64_extend_i32_s(l2)
	*(*uint32)(unsafe.Add(a, uint32(b+12))) = uint32(cw)
	if uint64(cw-2147483648) < 18446744069414584320 {
		goto R
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = eb
o:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4+l1<<2)))
	bb = u + ba
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bb
	if base.B2i32(ba < 0)^base.B2i32(bb < u) != 0 {
		goto aG
	}
	if R <= 0 {
		goto aH
	}
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+88))
	o = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o <= 32767 {
		goto aJ
	}
	if 0 < c {
		d = c
		goto c
	}
	goto k
G:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+88))
	d1 = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, l0, 2, l3)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	fr = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
	cu = base.I64_extend_i32_s(d1 + 1)
	cv = base.I64_rem_s(fr+base.I64_extend_i32_s(l2), cu)
	Fn22892(m, l0, 2, base.I32_wrap_i64(cv>>63&cu+cv))
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+204))
	m.T0[d5].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
M:
	fs = Fn22885(m, l0, l3)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cs = int64(*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+64))
	dS = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	a7 = dS + 1
	au = base.I64_rem_s(cs+base.I64_extend_i32_s(l2), base.I64_extend_i32_s(a7))
	if au < 0 {
		goto aK
	}
	ct = au
aL:
	J = base.F64_add(fs, base.F64_convert_i64_s((ct-cs)*3600000))
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dU <= 0 {
		goto aM
	}
j:
	goto b
E:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	P = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+88))
	dL = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dN {
		goto b
	}
	fq = int64(*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)))
	cq = base.I64_extend_i32_s(dL - P + 1)
	cr = base.I64_rem_s(base.I64_extend_i32_s(l2)+(fq-base.I64_extend_i32_s(P)), cq)
	Fn22892(m, l0, l1, P+base.I32_wrap_i64(cr>>63&cq+cr))
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
aK:
	ct = base.I64_extend_i32_s(a7 + base.I32_wrap_i64(au))
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
aM:
	c6 = float64(1.838821689216e+17)
	if base.F64_gt(J, c6) != 0 {
		goto aO
	}
	c7 = float64(-1.84303902528e+17)
	if base.F64_lt(J, c7) != 0 {
		goto aP
	}
	dV = Fn25785(m, J)
	a = m.M
	if dV != 0 {
		goto aN
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aW = J
	Q = dW
p:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = aW
	dX = Q&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dX)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	dY = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dY)
	goto j
aO:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a8&16 != 0 {
		aW = c6
		Q = a8
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
aP:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a9&16 != 0 {
		aW = c7
		Q = a9
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
aG:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
aQ:
	if R != 0 {
		d = bc
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+132))
	ej = m.T0[ei].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = el
	goto c
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bc <= 0 {
		goto aQ
	}
	goto aI
aJ:
	if c <= 0 {
		goto aR
	}
	if c <= o {
		d = c
		goto c
	}
	be = 1
	eg = base.I32_rem_s(c-be, o)
	bf = eg + be
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	d = bf
	goto c
aR:
	ef = base.I32_rem_s(c, o)
	bd = ef + o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	d = bd
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
au:
	T = S + bi
	goto av
aw:
	V = U + bk
	goto ax
ay:
	bl = 8
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
aB:
	X = bo
	goto aC
aD:
	br = X
	goto aE
aj:
	Z = Y + bs
	goto ak
al:
	ab = aa + bu
	goto am
an:
	bv = 8
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
aq:
	ad = by
	goto ar
as:
	bB = ad
	goto at
af:
	cz = h << 1
	if uint64(cz) <= uint64(av) {
		goto aS
	}
	bD = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if ae == 0 {
		goto aT
	}
	x = ae
	aw = h&4503599627370495 | 4503599627370496
aU:
	if bD == 0 {
		goto aV
	}
	y = bD
	ax = p&4503599627370495 | 4503599627370496
aW:
	if y < x {
		goto aX
	}
	aA = aw
	ah = x
aY:
	aB = aA - ax
	if aB < 0 {
		G = aA
		goto q
	}
	if aB != 0 {
		G = aB
		goto q
	}
	e = base.F64_mul(k, float64(0))
	goto h
aS:
	if av == cz {
		goto aZ
	}
	da = k
a0:
	e = da
	goto h
aZ:
	da = base.F64_mul(k, float64(0))
	goto a0
aT:
	bE = 0
	cA = h << 12
	if 0 <= cA {
		goto a1
	}
	af = bE
a2:
	x = af
	aw = h << (uint(base.I64_extend_i32_u(1-af)) % 64)
	goto aU
a1:
	cB = cA
	bF = bE
a3:
	bG = bF - 1
	cC = cB << 1
	if 0 <= cC {
		cB = cC
		bF = bG
		goto a3
	}
	af = bG
	goto a2
aV:
	bH = 0
	cD = p << 12
	if 0 <= cD {
		goto a4
	}
	ag = bH
a5:
	y = ag
	ax = p << (uint(base.I64_extend_i32_u(1-ag)) % 64)
	goto aW
a4:
	cE = cD
	bI = bH
a6:
	bJ = bI - 1
	cF = cE << 1
	if 0 <= cF {
		cE = cF
		bI = bJ
		goto a6
	}
	ag = bJ
	goto a5
aX:
	ay = aw
	bK = x
a7:
	az = ay - ax
	if az < 0 {
		cG = ay
		goto r
	}
	if az != 0 {
		cG = az
		goto r
	}
	e = base.F64_mul(k, float64(0))
	goto h
a8:
	aA = cH
	ah = y
	goto aY
r:
	cH = cG << 1
	bL = bK - 1
	if y < bL {
		ay = cH
		bK = bL
		goto a7
	}
	goto a8
q:
	if uint64(G) <= 4503599627370495 {
		goto a9
	}
	aD = G
	z = ah
ba:
	if 0 < z {
		goto bb
	}
	cJ = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(1-z)) % 64))
bc:
	e = base.F64_reinterpret_i64(cJ | h&int64(-9223372036854775807-1))
	goto h
a9:
	aC = G
	bM = ah
bd:
	bN = bM - 1
	cI = aC << 1
	if uint64(aC) < 2251799813685248 {
		aC = cI
		bM = bN
		goto bd
	}
	aD = cI
	z = bN
	goto ba
bb:
	cJ = aD - 4503599627370496 | base.I64_extend_i32_u(z)<<52
	goto bc
ag:
	db = base.F64_add(e, s)
	goto ah
be:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
ai:
	dc = float64(1.838821689216e+17)
	if base.F64_gt(K, dc) != 0 {
		goto bf
	}
	dd = float64(-1.84303902528e+17)
	if base.F64_lt(K, dd) != 0 {
		goto bg
	}
	eU = Fn25785(m, K)
	a = m.M
	if eU != 0 {
		goto be
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aY = K
	ai = eV
s:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = aY
	eW = ai&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(eW)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	eX = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(eX)
	goto i
bf:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bO&16 != 0 {
		aY = dc
		ai = bO
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
bg:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bP&16 != 0 {
		aY = dd
		ai = bP
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
X:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	bQ = int32(uint32(eZ)>>3) & 15
	goto Y
Z:
	bR = aj + 7
	goto aa
ab:
	cK = i << 1
	if uint64(cK) <= uint64(aE) {
		goto bh
	}
	bT = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	if ak == 0 {
		goto bi
	}
	A = ak
	aF = i&4503599627370495 | 4503599627370496
bj:
	if bT == 0 {
		goto bk
	}
	B = bT
	aG = q&4503599627370495 | 4503599627370496
bl:
	if B < A {
		goto bm
	}
	aJ = aF
	an = A
bn:
	aK = aJ - aG
	if aK < 0 {
		H = aJ
		goto t
	}
	if aK != 0 {
		H = aK
		goto t
	}
	f = base.F64_mul(l, float64(0))
	goto f
bh:
	if aE == cK {
		goto bo
	}
	dh = l
bp:
	f = dh
	goto f
bo:
	dh = base.F64_mul(l, float64(0))
	goto bp
bi:
	bU = 0
	cL = i << 12
	if 0 <= cL {
		goto bq
	}
	al = bU
br:
	A = al
	aF = i << (uint(base.I64_extend_i32_u(1-al)) % 64)
	goto bj
bq:
	cM = cL
	bV = bU
bs:
	bW = bV - 1
	cN = cM << 1
	if 0 <= cN {
		cM = cN
		bV = bW
		goto bs
	}
	al = bW
	goto br
bk:
	bX = 0
	cO = q << 12
	if 0 <= cO {
		goto bt
	}
	am = bX
bu:
	B = am
	aG = q << (uint(base.I64_extend_i32_u(1-am)) % 64)
	goto bl
bt:
	cP = cO
	bY = bX
bv:
	bZ = bY - 1
	cQ = cP << 1
	if 0 <= cQ {
		cP = cQ
		bY = bZ
		goto bv
	}
	am = bZ
	goto bu
bm:
	aH = aF
	b0 = A
bw:
	aI = aH - aG
	if aI < 0 {
		cR = aH
		goto u
	}
	if aI != 0 {
		cR = aI
		goto u
	}
	f = base.F64_mul(l, float64(0))
	goto f
bx:
	aJ = cS
	an = B
	goto bn
u:
	cS = cR << 1
	b1 = b0 - 1
	if B < b1 {
		aH = cS
		b0 = b1
		goto bw
	}
	goto bx
t:
	if uint64(H) <= 4503599627370495 {
		goto by
	}
	aM = H
	C = an
bz:
	if 0 < C {
		goto bA
	}
	cU = int64(uint64(aM) >> (uint(base.I64_extend_i32_u(1-C)) % 64))
bB:
	f = base.F64_reinterpret_i64(cU | i&int64(-9223372036854775807-1))
	goto f
by:
	aL = H
	b2 = an
bC:
	b3 = b2 - 1
	cT = aL << 1
	if uint64(aL) < 2251799813685248 {
		aL = cT
		b2 = b3
		goto bC
	}
	aM = cT
	C = b3
	goto bz
bA:
	cU = aM - 4503599627370496 | base.I64_extend_i32_u(C)<<52
	goto bB
ac:
	di = base.F64_add(f, float64(6.048e+08))
	goto ad
bD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
ae:
	dj = float64(1.838821689216e+17)
	if base.F64_gt(N, dj) != 0 {
		goto bE
	}
	dk = float64(-1.84303902528e+17)
	if base.F64_lt(N, dk) != 0 {
		goto bF
	}
	e1 = Fn25785(m, N)
	a = m.M
	if e1 != 0 {
		goto bD
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aZ = N
	ao = e2
v:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = aZ
	e3 = ao&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(e3)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	e4 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(e4)
	goto g
bE:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if b4&16 != 0 {
		aZ = dj
		ao = b4
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
bF:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if b5&16 != 0 {
		aZ = dk
		ao = b5
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
T:
	cV = j << 1
	if uint64(cV) <= uint64(aN) {
		goto bG
	}
	ca = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	if ap == 0 {
		goto bH
	}
	D = ap
	aO = j&4503599627370495 | 4503599627370496
bI:
	if ca == 0 {
		goto bJ
	}
	E = ca
	aP = r&4503599627370495 | 4503599627370496
bK:
	if E < D {
		goto bL
	}
	aS = aO
	as = D
bM:
	aT = aS - aP
	if aT < 0 {
		I = aS
		goto w
	}
	if aT != 0 {
		I = aT
		goto w
	}
	g = base.F64_mul(n, float64(0))
	goto d
bG:
	if aN == cV {
		goto bN
	}
	do = n
bO:
	g = do
	goto d
bN:
	do = base.F64_mul(n, float64(0))
	goto bO
bH:
	cb = 0
	cW = j << 12
	if 0 <= cW {
		goto bP
	}
	aq = cb
bQ:
	D = aq
	aO = j << (uint(base.I64_extend_i32_u(1-aq)) % 64)
	goto bI
bP:
	cX = cW
	cc = cb
bR:
	cd = cc - 1
	cY = cX << 1
	if 0 <= cY {
		cX = cY
		cc = cd
		goto bR
	}
	aq = cd
	goto bQ
bJ:
	ce = 0
	cZ = r << 12
	if 0 <= cZ {
		goto bS
	}
	ar = ce
bT:
	E = ar
	aP = r << (uint(base.I64_extend_i32_u(1-ar)) % 64)
	goto bK
bS:
	c0 = cZ
	cf = ce
bU:
	cg = cf - 1
	c1 = c0 << 1
	if 0 <= c1 {
		c0 = c1
		cf = cg
		goto bU
	}
	ar = cg
	goto bT
bL:
	aQ = aO
	ch = D
bV:
	aR = aQ - aP
	if aR < 0 {
		c2 = aQ
		goto x
	}
	if aR != 0 {
		c2 = aR
		goto x
	}
	g = base.F64_mul(n, float64(0))
	goto d
bW:
	aS = c3
	as = E
	goto bM
x:
	c3 = c2 << 1
	ci = ch - 1
	if E < ci {
		aQ = c3
		ch = ci
		goto bV
	}
	goto bW
w:
	if uint64(I) <= 4503599627370495 {
		goto bX
	}
	aV = I
	F = as
bY:
	if 0 < F {
		goto bZ
	}
	c5 = int64(uint64(aV) >> (uint(base.I64_extend_i32_u(1-F)) % 64))
b0:
	g = base.F64_reinterpret_i64(c5 | j&int64(-9223372036854775807-1))
	goto d
bX:
	aU = I
	cj = as
b1:
	ck = cj - 1
	c4 = aU << 1
	if uint64(aU) < 2251799813685248 {
		aU = c4
		cj = ck
		goto b1
	}
	aV = c4
	F = ck
	goto bY
bZ:
	c5 = aV - 4503599627370496 | base.I64_extend_i32_u(F)<<52
	goto b0
U:
	dp = base.F64_add(g, t)
	goto V
b2:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
W:
	dq = float64(1.838821689216e+17)
	if base.F64_gt(O, dq) != 0 {
		goto b3
	}
	dr = float64(-1.84303902528e+17)
	if base.F64_lt(O, dr) != 0 {
		goto b4
	}
	fd = Fn25785(m, O)
	a = m.M
	if fd != 0 {
		goto b2
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	a1 = O
	at = fe
y:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = a1
	ff = at&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ff)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	fg = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(fg)
	goto e
b3:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if cl&16 != 0 {
		a1 = dq
		at = cl
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
b4:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if cm&16 != 0 {
		a1 = dr
		at = cm
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
}
func Fn24435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dy, c, dz, dA, bJ, dB, bK, bL, dC, aB, aC, dD, aD, i, bM, t int32
	var b, P, d, dE, u, dF, bN, dG, dH, dI, dJ, dK, dL, v, dM, bO int32
	var dN, dO, dP, bP, dQ, dR, dS, bQ, dT, dU, w, dV, dW, l, dX, dY int32
	var dZ, d0, d1, d2, bR, aE, d3, d4, n, d5, d6, bS, bT, aF, d7, Q int32
	var d8, d9, ea, eb, ec, ed, bU, ee, bV, ef, bW, aG, eg, aH, bX, eh int32
	var bY, ei, ej, bZ, ek, el, em, en, eo, ep, eq, b0, b1, er, b2, es int32
	var b3, aI, et, aJ, b4, eu, b5, ev, R, b6, b7, ew, b8, b9, ex, ca int32
	var S, aK, cb, cc, aL, j, cd, o, ey, x, ez, ce, aM, cf, eA, f int32
	var eB, y, eC, cg, aN, T, eD, z, ch, ci, aO, U, V, W, X, cj int32
	var ck, Y, Z, aP, aa, cl, aQ, eE, aR, ab, aS, aT, A, ac, aU, aV int32
	var ad, cm, cn, co, aW, aX, aY, aZ, a0, B, cp, cq, cr, cs, eF, ct int32
	var cu, eG, eH, eI, eJ, eK, eL, eM, a1, a2, eN, cv, a3, cw, ae, cx int32
	var cy, cz, eO, cA, cB, eP, cC, af, a4, cD, cE, a5, cF, p, eQ, C int32
	var eR, cG, a6, cH, eS, g, eT, D, eU, cI, a7, ag, eV, E, cJ, cK int32
	var a8, ah, ai, aj, ak, cL, cM, al, am, a9, an, cN, ba, eW, bb, ao int32
	var bc, bd, F, ap, be, bf, aq, cO, cP, cQ, bg, bh, bi, bj, bk, G int32
	var cR, cS, cT, cU, eX, cV, ar, cW, eY, eZ, e0, e1, e2, e3, cX, e4 int32
	var e5, bl, q, e6, e7, e8, e9, cY, fa, fb, fc, cZ, fd, fe, H, as int32
	var c0, ff, fg, fh, fi, c1, at, c2, fj, fk, fl, fm, I, c3, fn, fo int32
	var c4, bm, bn, fp, fq, fr, au, fs, ft, av, fu, fv, fw, fx, fy, fz int32
	var fA, fB, c5, bo, fC, fD, fE, bp, c6, bq, br, fF, fG, fH, aw, c7 int32
	var k, fI, e, fJ, c8, c9, fK, fL, da, fM, db, dc, fN, fO, dd, fP int32
	var de, df, fQ, fR, fS, fT, fU, fV, J, ax, K, fW, dg, r, fX, fY int32
	var fZ, f0, f1, f2, bs, f3, f4, f5, h, bt, dh, bu, f6, ay, f7, bv int32
	var bw, f8, L, di, bx, dj, f9, by, az, bz, dk, dl, dm, s, ga, dn int32
	var bA, gb, N, gc, bB, bC, do, dp, bD, dq, bE, dr, ds, dt, du, dv int32
	var O, bF, aA, gd, ge, bG, gf, gg, gh, bH, dw, gi, gj, gk, gl, gm int32
	var gn, gp, bI, gq, gr, gs, gt, dx, gu, gv, gw, gx int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ec, ep, eK, e2, e4, fv, fA, fQ, fY, gi, gk, gn, gq, gs, gu, gw
	dy = m.G0
	c = dy - 208
	m.G0 = c
	dz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dz {
		goto c
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if uint32(dA) <= 31 {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bJ != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 27
c:
	m.G0 = c + 208
	return
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
U:
	bK = 1
	bL = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aB < bL {
		goto V
	}
	aC = aB >> 5
W:
	if uint32(aC) <= uint32(bL) {
		t = 65535
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aB&2 != 0 {
		goto X
	}
	aD = dD
Y:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aD+0))))
	if i&63488 != 55296 {
		t = i
		goto d
	}
	if i&1024 == 0 {
		goto Z
	}
	t = i
d:
	b = t
aa:
	if uint32(b) < 65536 {
		goto ab
	}
	P = 2
ac:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dE != 0 {
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bO != 0 {
		goto ae
	}
	if 1114112 <= uint32(b) {
		goto af
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	if dX <= b {
		goto ag
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	if b&2096128 == 55296 {
		goto ah
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(b)>>9)&8388604)))
	bR = d2 + int32(uint32(b)>>5)&63
ai:
	aE = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(l+bR<<(uint(aE)%32)+2176)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d1+d3<<(uint(aE)%32)+b&31<<(uint(aE)%32))))
	n = d4
e:
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(d5) <= 31 {
		goto aj
	}
	aF = bK
ak:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if d7 != 0 {
		goto al
	}
am:
	if n == 192 {
		goto an
	}
	I = n
ao:
	c3 = I & 207
	if aF != 0 {
		goto ap
	}
	if c3 == 199 {
		goto aq
	}
ar:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn27044(m, fn, b, l3, l4)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
u:
	gm = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+608)) = uint8(gm)
	goto c
S:
	dB = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	if base.B2i32(dB == 0) == 0 {
		goto U
	}
	goto T
V:
	aC = dC
	goto W
X:
	aD = l2 + 6
	goto Y
Z:
	if 1 == aC {
		t = i
		goto d
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aD+2))))
	if bM&64512 != 56320 {
		t = i
		goto d
	}
	b = i<<10 + bM - 56613888
	goto aa
ab:
	P = bK
	goto ac
ad:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(b) <= 55295 {
		goto as
	}
	if uint32(b) <= 65535 {
		goto at
	}
	if 1114112 <= uint32(b) {
		goto au
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dI <= b {
		goto av
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(u+int32(uint32(b)>>10)&4194302)+uint32(_consts[69]))))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(u+int32(uint32(b)>>4)&126+dK<<1))))
	v = b&31 + dL<<2
f:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(u+v<<1))))
	n = dM
	goto e
as:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(u+int32(uint32(b)>>4)&268435454))))
	v = b&31 + dF<<2
	goto f
at:
	if uint32(b) < 56320 {
		goto aw
	}
	bN = 0
ax:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(u+bN+int32(uint32(b)>>4)&268435454))))
	v = b&31 + dG<<2
	goto f
aw:
	bN = 640
	goto ax
au:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = dH + 128
	goto f
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	v = dJ
	goto f
ae:
	if uint32(b) <= 55295 {
		goto ay
	}
	if uint32(b) <= 65535 {
		goto az
	}
	if 1114111 < uint32(b) {
		w = 128
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dR <= b {
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+int32(uint32(b)>>10)&4194302)+uint32(_consts[69]))))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+int32(uint32(b)>>4)&126+dT<<1))))
	w = b&31 + dU<<2
g:
	dV = *(*int32)(unsafe.Add(a, uint32(bO+w<<2)))
	n = dV
	goto e
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN+int32(uint32(b)>>4)&268435454))))
	w = b&31 + dO<<2
	goto g
az:
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(b) < 56320 {
		goto aB
	}
	bP = 0
aC:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP+bP+int32(uint32(b)>>4)&268435454))))
	w = b&31 + dQ<<2
	goto g
aB:
	bP = 640
	goto aC
aA:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	w = dS
	goto g
af:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	n = dW
	goto e
ag:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY+dZ<<2-16)))
	n = d0
	goto e
ah:
	bR = int32(uint32(b)>>5) + 320
	goto ai
aj:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bS < 0 {
		goto aD
	}
	bT = bS >> 5
aE:
	aF = base.B2i32(P < bT)
	goto ak
aD:
	bT = d6
	goto aE
h:
	gu = Fn26714(m, e)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = Fn26714(m, k)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = dx
	goto h
b:
	gs = Fn26714(m, c+144)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bI
	gq = Fn26714(m, c)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	gn = Fn26714(m, c)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto b
al:
	Q = Fn25690(m, l4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 24309316
	d9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, l2, c+144, l4)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if bU&1 != 0 {
		goto aG
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+148)))
	if bV&1 != 0 {
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bW = base.I32_extend16_s(bU)
	if bW < 0 {
		goto aH
	}
	aG = bW >> 5
aI:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aH = base.I32_extend16_s(bV)
	if aH < 0 {
		goto aJ
	}
	bX = aH >> 5
aK:
	if aG != bX {
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if aH&2 != 0 {
		goto aL
	}
	bY = eh
aM:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if ej&2 != 0 {
		goto aN
	}
	bZ = ei
aO:
	ek = Fn28009(m, bZ, bY, aG<<1)
	a = m.M
	if base.B2i32(ek == 0) == 0 {
		goto b
	}
aP:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if 32 <= uint32(el) {
		goto aQ
	}
aR:
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if a1 < 0 {
		goto aS
	}
	a2 = a1 >> 5
aT:
	if a2 <= P {
		goto x
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if a1&2 != 0 {
		goto aU
	}
	cv = eN
aV:
	a3 = cv
	cw = a2
aW:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if uint32((ae+21504)&65535) < 11172 {
		goto i
	}
	if uint32((ae-4519)&65535) < 28 {
		goto i
	}
	if uint32((ae-4352)&65535) < 19 {
		goto i
	}
	if uint32((ae-4449)&65535) <= 20 {
		goto i
	}
	cx = cw - 1
	if cx != 0 {
		a3 = a3 + 2
		cw = cx
		goto aW
	}
	cy = 0
	cz = 2147483647
	eO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if cA&2 != 0 {
		goto aX
	}
	cB = eO
aY:
	eP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cC = base.I32_extend16_s(cA)
	if cC < 0 {
		goto aZ
	}
	af = cC >> 5
a0:
	if cy < af {
		goto a1
	}
	a4 = af
a2:
	cD = af - a4
	if cz < cD {
		goto a3
	}
	cE = cD
a4:
	a5 = Fn26968(m, cB+a4<<1, cE)
	a = m.M
	cF = 32
	p = 0
	eQ = m.G0
	C = eQ - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	eR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eR <= p {
		goto a5
	}
	cV = p
a6:
	m.G0 = C + 16
	if a5 != cV {
		goto aF
	}
	if a5 < 3 {
		goto x
	}
	ar = c | 4
	cW = a5 - 2
a7:
	eY = *(*int32)(unsafe.Add(a, uint32(ar)))
	eZ = Fn25694(m, eY)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		goto a8
	}
a9:
	cX = cW - 1
	if cX != 0 {
		ar = ar + 4
		cW = cX
		goto a7
	}
x:
	e4 = Fn26714(m, c+144)
	a = m.M
	e5 = m.ExcPending
	if e5 == 0 {
		goto am
	}
a:
	return
aG:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c)+148)))
	if ee&1 != 0 {
		goto aP
	}
	goto b
aH:
	aG = ef
	goto aI
aJ:
	bX = eg
	goto aK
aL:
	bY = c + 150
	goto aM
aN:
	bZ = l2 + 6
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	em = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(em)
	en = *(*int32)(unsafe.Add(a, uint32(Q)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+12))
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, l1, c, l4)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	b0 = 0
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if b1&1 != 0 {
		goto ba
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if b2&1 != 0 {
		R = b0
		goto o
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = base.I32_extend16_s(b1)
	if b3 < 0 {
		goto bb
	}
	aI = b3 >> 5
bc:
	et = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = base.I32_extend16_s(b2)
	if aJ < 0 {
		goto bd
	}
	b4 = aJ >> 5
be:
	if aI != b4 {
		R = b0
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aJ&2 != 0 {
		goto bf
	}
	b5 = eu
bg:
	ev = Fn26726(m, l1, b5, aI)
	a = m.M
	R = base.B2i32(ev != 0)
o:
	if (R^-1)&1 != 0 {
		goto w
	}
	b6 = 0
	b7 = 2147483647
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if b8&2 != 0 {
		goto bh
	}
	b9 = ew
bi:
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = base.I32_extend16_s(b8)
	if ca < 0 {
		goto bj
	}
	S = ca >> 5
bk:
	if b6 < S {
		goto bl
	}
	aK = S
bm:
	cb = S - aK
	if b7 < cb {
		goto bn
	}
	cc = cb
bo:
	aL = Fn26968(m, b9+aK<<1, cc)
	a = m.M
	if 2 < aL {
		goto w
	}
	j = c + 128
	cd = 4
	o = 0
	ey = m.G0
	x = ey - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	ez = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ez <= o {
		goto bp
	}
	ct = o
bq:
	m.G0 = x + 16
	if ct != aL {
		bI = 27
		goto n
	}
	cu = 16
	eG = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eH = Fn25694(m, eG)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 0 {
		bI = cu
		goto n
	}
	if aL == 2 {
		goto br
	}
bs:
	eK = Fn26714(m, c)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto aR
ba:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	R = er
	goto o
bb:
	aI = es
	goto bc
bd:
	b4 = et
	goto be
bf:
	b5 = c + 6
	goto bg
bh:
	b9 = l1 + 6
	goto bi
bj:
	S = ex
	goto bk
bl:
	aK = b6
	goto bm
bn:
	cc = b7
	goto bo
bp:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	aM = base.I32_extend16_s(ce)
	cf = x + 12
	if ce&17 != 0 {
		f = 0
		goto y
	}
	if aM&2 != 0 {
		f = l1 + 6
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = eA
y:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM < 0 {
		goto bt
	}
	y = aM >> 5
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eC <= 0 {
		goto bv
	}
z:
	eF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ct = eF
	goto bq
bt:
	y = eB
	goto bu
bv:
	if y < -1 {
		goto p
	}
	cg = 0
	if base.B2i32(f == cg)&base.B2i32(y != cg) != 0 {
		goto p
	}
	if base.B2i32(j == 0)&1 != 0 {
		goto p
	}
	if j != 0 {
		goto bw
	}
	aN = 0
bx:
	if y < 0 {
		goto by
	}
	if f != 0 {
		goto bz
	}
	ck = 0
bA:
	aR = j
	ab = ck
	aS = f
	aT = o
bB:
	if uint32(ab) <= uint32(aS) {
		aZ = aR
		a0 = aT
		goto A
	}
	A = aR
	ac = aS
	aU = aT
bC:
	aV = ac + 2
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ad&63488 == 55296 {
		goto bD
	}
	cn = ad
bE:
	co = cn
	aW = aV
bF:
	if uint32(A) < uint32(aN) {
		goto bG
	}
	aX = A
	aY = aU + 1
bH:
	if uint32(aW) < uint32(ab) {
		A = aX
		ac = aW
		aU = aY
		goto bC
	}
	aZ = aX
	a0 = aY
A:
	B = (aZ-j)>>2 + a0
	if cf != 0 {
		goto bI
	}
bJ:
	if l4 == 0 {
		goto j
	}
	if B < 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cp {
		goto j
	}
	if B < cd {
		goto bK
	}
	if cd == B {
		goto bL
	}
	cr = 15
bM:
	cs = cr
bN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cs
j:
	goto z
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto z
bw:
	aN = c + 144
	goto bx
q:
	if aP != 0 {
		aZ = Y
		a0 = aa
		goto A
	}
	cl = Z
bO:
	aQ = cl + 2
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if eE != 0 {
		cl = aQ
		goto bO
	}
	aR = Y
	ab = aQ
	aS = Z
	aT = aa
	goto bB
B:
	Y = j
	Z = f
	aP = eD
	aa = o
	goto q
by:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	eD = base.B2i32(T == 0)
	if T == 0 {
		goto B
	}
	if T&63488 == 55296 {
		goto B
	}
	z = j
	ch = T
	ci = f
	aO = o
bP:
	if uint32(z) < uint32(aN) {
		goto bQ
	}
	U = z
	V = aO + 1
bR:
	W = ci + 2
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	cj = base.B2i32(X == 0)
	if X == 0 {
		Y = U
		Z = W
		aP = cj
		aa = V
		goto q
	}
	if X&63488 != 55296 {
		z = U
		ch = X
		ci = W
		aO = V
		goto bP
	}
	Y = U
	Z = W
	aP = cj
	aa = V
	goto q
bQ:
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	U = z + 4
	V = aO
	goto bR
bz:
	ck = f + y<<1
	goto bA
bD:
	if ad&1024 != 0 {
		goto C
	}
	if uint32(ab) <= uint32(aV) {
		goto C
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if cm&64512 == 56320 {
		co = ad<<10 + cm - 56613888
		aW = ac + 4
		goto bF
	}
C:
	cn = 65533
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	aX = A + 4
	aY = aU
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(cf))) = B
	goto bJ
bK:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(j+B<<2))) = cq
	if cp == -124 {
		cs = cq
		goto bN
	}
	goto j
bL:
	cr = -124
	goto bM
br:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if 1 < uint32(eJ-12441) {
		bI = cu
		goto n
	}
	goto bs
aS:
	a2 = eM
	goto aT
aU:
	cv = l2 + 6
	goto aV
bS:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	goto b
i:
	goto bS
aX:
	cB = l2 + 6
	goto aY
aZ:
	af = eP
	goto a0
a1:
	a4 = cy
	goto a2
a3:
	cE = cz
	goto a4
a5:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	a6 = base.I32_extend16_s(cG)
	cH = C + 12
	if cG&17 != 0 {
		g = 0
		goto D
	}
	if a6&2 != 0 {
		g = l2 + 6
		goto D
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = eS
D:
	eT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 < 0 {
		goto bT
	}
	D = a6 >> 5
bU:
	eU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eU <= 0 {
		goto bV
	}
E:
	eX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cV = eX
	goto a6
bT:
	D = eT
	goto bU
bV:
	if D < -1 {
		goto r
	}
	cI = 0
	if base.B2i32(g == cI)&base.B2i32(D != cI) != 0 {
		goto r
	}
	if base.B2i32(c == 0)&1 != 0 {
		goto r
	}
	if c != 0 {
		goto bW
	}
	a7 = 0
bX:
	if D < 0 {
		goto bY
	}
	if g != 0 {
		goto bZ
	}
	cM = 0
b0:
	bb = c
	ao = cM
	bc = g
	bd = p
b1:
	if uint32(ao) <= uint32(bc) {
		bj = bb
		bk = bd
		goto F
	}
	F = bb
	ap = bc
	be = bd
b2:
	bf = ap + 2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aq&63488 == 55296 {
		goto b3
	}
	cP = aq
b4:
	cQ = cP
	bg = bf
b5:
	if uint32(F) < uint32(a7) {
		goto b6
	}
	bh = F
	bi = be + 1
b7:
	if uint32(bg) < uint32(ao) {
		F = bh
		ap = bg
		be = bi
		goto b2
	}
	bj = bh
	bk = bi
F:
	G = (bj-c)>>2 + bk
	if cH != 0 {
		goto b8
	}
b9:
	if l4 == 0 {
		goto k
	}
	if G < 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cR {
		goto k
	}
	if G < cF {
		goto ca
	}
	if cF == G {
		goto cb
	}
	cT = 15
cc:
	cU = cT
cd:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cU
k:
	goto E
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto E
bW:
	a7 = c + 128
	goto bX
s:
	if a9 != 0 {
		bj = al
		bk = an
		goto F
	}
	cN = am
ce:
	ba = cN + 2
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if eW != 0 {
		cN = ba
		goto ce
	}
	bb = al
	ao = ba
	bc = am
	bd = an
	goto b1
G:
	al = c
	am = g
	a9 = eV
	an = p
	goto s
bY:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	eV = base.B2i32(ag == 0)
	if ag == 0 {
		goto G
	}
	if ag&63488 == 55296 {
		goto G
	}
	E = c
	cJ = ag
	cK = g
	a8 = p
cf:
	if uint32(E) < uint32(a7) {
		goto cg
	}
	ah = E
	ai = a8 + 1
ch:
	aj = cK + 2
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	cL = base.B2i32(ak == 0)
	if ak == 0 {
		al = ah
		am = aj
		a9 = cL
		an = ai
		goto s
	}
	if ak&63488 != 55296 {
		E = ah
		cJ = ak
		cK = aj
		a8 = ai
		goto cf
	}
	al = ah
	am = aj
	a9 = cL
	an = ai
	goto s
cg:
	*(*int32)(unsafe.Add(a, uint32(E))) = cJ
	ah = E + 4
	ai = a8
	goto ch
bZ:
	cM = g + D<<1
	goto b0
b3:
	if aq&1024 != 0 {
		goto H
	}
	if uint32(ao) <= uint32(bf) {
		goto H
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if cO&64512 == 56320 {
		cQ = aq<<10 + cO - 56613888
		bg = ap + 4
		goto b5
	}
H:
	cP = 65533
	goto b4
b6:
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	bh = F + 4
	bi = be
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(cH))) = G
	goto b9
ca:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c+G<<2))) = cS
	if cR == -124 {
		cU = cS
		goto cd
	}
	goto k
cb:
	cT = -124
	goto cc
a8:
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	e2 = Fn26600(m, l0+456, e1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto a9
ap:
	if c3 != 199 {
		goto ci
	}
	c6 = l0 + 60
	bq = int32(uint32(I) >> 13)
	br = 0
	if bq < br {
		aw = br
		goto I
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if fF <= bq {
		aw = br
		goto I
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(fG+bq<<2)))
	aw = fH
I:
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = 1
	c7 = aw
cj:
	k = Fn26710(m, c, l2, P)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	e = c + 144
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	c8 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if c8 < 0 {
		goto ck
	}
	c9 = int32(uint32(c8) >> 5)
cl:
	fK = c9 & 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fK)
	fL = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	da = 0
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	db = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if db < da {
		goto cm
	}
	dc = db >> 5
cn:
	fN = Fn26753(m, e, l1, da, dc)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	dd = 0
	fP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	de = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if de < dd {
		goto co
	}
	df = de >> 5
cp:
	fQ = Fn26753(m, fN, k, dd, df)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if fS == 0 {
		goto t
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if uint32(fT) < 32 {
		goto t
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(fU) <= 31 {
		goto t
	}
	dx = 16
	goto v
aq:
	c4 = l0 + 60
	bm = int32(uint32(I) >> 13)
	bn = 0
	if bm < bn {
		au = bn
		goto J
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if fp <= bm {
		au = bn
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+bm<<2)))
	au = fr
J:
	*(*int32)(unsafe.Add(a, uint32(au)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = 1
	goto u
an:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(bl)))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(b) <= 55295 {
		goto cq
	}
	if uint32(b) <= 65535 {
		goto cr
	}
	if 1114111 < uint32(b) {
		H = 128
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if fb <= b {
		goto cs
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+int32(uint32(b)>>10)&4194302)+uint32(_consts[69]))))
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+int32(uint32(b)>>4)&126+fd<<1))))
	H = b&31 + fe<<2
l:
	as = *(*int32)(unsafe.Add(a, uint32(e6+H<<2)))
	c0 = 192
	if as&c0 != c0 {
		goto ct
	}
	switch as&15 - 10 {
	case 0:
		goto cu
	case 1:
		goto cv
	default:
	case 3:
		c1 = -1
		goto cw
	}
ct:
	c1 = as
cw:
	at = c1
K:
	if (aF^-1)&base.B2i32(at&206 != 200) != 0 {
		goto ar
	}
	c2 = Fn24436(m, l0, b, at, 1, l4)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn27044(m, fk, b, c2, l4)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fm {
		goto c
	}
	I = c2
	goto ao
cq:
	e7 = *(*int32)(unsafe.Add(a, uint32(q)))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(e7+int32(uint32(b)>>4)&268435454))))
	H = b&31 + e8<<2
	goto l
cr:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(b) < 56320 {
		goto cx
	}
	cY = 0
cy:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(e9+cY+int32(uint32(b)>>4)&268435454))))
	H = b&31 + fa<<2
	goto l
cx:
	cY = 640
	goto cy
cs:
	fc = *(*int32)(unsafe.Add(a, uint32(q)+36))
	H = fc
	goto l
cv:
	fh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	at = fi
	goto K
cu:
	ff = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+int32(uint32(as)>>11)&2097148)))
	at = fg
	goto K
ci:
	fs = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(fs)
	ft = 34
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ft)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	av = Fn24434(m, l0, c, I, l4)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = Fn26714(m, c)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fx {
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn27044(m, fy, b, av<<13|199, l4)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = Fn26600(m, l0+84, b)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c5 = l0 + 60
	bo = 0
	if av < bo {
		bp = bo
		goto L
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if fC <= av {
		bp = bo
		goto L
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+av<<2)))
	bp = fE
L:
	c7 = bp
	goto cj
ck:
	c9 = fJ
	goto cl
cm:
	dc = fM
	goto cn
co:
	df = fP
	goto cp
t:
	Fn26634(m, l0+304, k)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	J = l0 + 60
	ax = c7
cz:
	K = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if K < 0 {
		goto cA
	}
	bs = 0
	if K < bs {
		h = bs
		goto M
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if f3 <= K {
		h = bs
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+K<<2)))
	h = f5
M:
	bt = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if dh&1 != 0 {
		goto cB
	}
	bu = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bt < bu {
		goto cC
	}
	ay = bt >> 5
cD:
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bv = base.I32_extend16_s(dh)
	if bv&2 != 0 {
		goto cE
	}
	bw = f7
cF:
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bv < 0 {
		goto cG
	}
	L = bv >> 5
cH:
	di = 0
	if di < L {
		goto cI
	}
	bx = di
cJ:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dj&1 != 0 {
		O = 255
		goto m
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = base.I32_extend16_s(dj)
	if by < 0 {
		goto cK
	}
	az = by >> 5
cL:
	if bu < az {
		goto cM
	}
	bz = az
cN:
	dk = az - bz
	if ay < dk {
		goto cO
	}
	dl = dk
cP:
	dm = 0
	if dm <= ay {
		goto cQ
	}
	s = dm
cR:
	if bw == 0 {
		goto cS
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dn = L & (L >> 31) << 1
	bA = bw + dn
	if bx < 0 {
		goto cT
	}
	N = bx
cU:
	gc = base.B2i32(s < N)
	bB = base.B2i32(N < s) - gc
	if s < N {
		goto cV
	}
	bC = N
cW:
	if bC <= 0 {
		O = bB
		goto m
	}
	if by&2 != 0 {
		goto cX
	}
	do = ga
cY:
	dp = bz<<1 + do
	if dp == bA {
		O = bB
		goto m
	}
	bD = dp
	dq = bC + 1
	bE = bA
cZ:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if dr == ds {
		goto c0
	}
	O = int32(uint32(dr-ds)>>15) | 1
m:
	bF = base.I32_extend8_s(O)
c1:
	if 0 <= bF {
		dw = bF
		goto N
	}
	aA = Fn24434(m, l0, e, l3, l4)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ge {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+84)) = aA
	bG = 0
	if aA < bG {
		bH = bG
		goto O
	}
	gf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if gf <= aA {
		bH = bG
		goto O
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+aA<<2)))
	bH = gh
O:
	*(*int32)(unsafe.Add(a, uint32(bH)+84)) = K
P:
	gi = Fn26714(m, e)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = Fn26714(m, k)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto u
c2:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = l3
	goto P
cA:
	fW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fW {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 524287 < dg {
		goto c3
	}
	r = Fn25472(m, 88)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if r != 0 {
		goto c4
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < f0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
Q:
	Fn27072(m, J, r, l4)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < f2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+84)) = dg
	goto P
c3:
	dx = 15
	goto v
c4:
	fY = Fn26707(m, r+4, e)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(r)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = l3
	goto Q
N:
	if dw != 0 {
		ax = h
		goto cz
	}
	goto c2
cB:
	dw = (bt ^ -1) & 1
	goto N
cC:
	ay = f6
	goto cD
cE:
	bw = h + 10
	goto cF
cG:
	L = f8
	goto cH
cI:
	bx = L
	goto cJ
cK:
	az = f9
	goto cL
cM:
	bz = bu
	goto cN
cO:
	dl = ay
	goto cP
cQ:
	s = dl
	goto cR
cS:
	bF = base.I32_extend8_s(base.B2i32(s != 0))
	goto c1
cT:
	gb = Fn26959(m, bA+dn)
	a = m.M
	N = gb
	goto cU
cV:
	bC = s
	goto cW
cX:
	do = c + 150
	goto cY
c0:
	dt = 2
	du = 1
	dv = dq - du
	if du < dv {
		bD = bD + dt
		dq = dv
		bE = bE + dt
		goto cZ
	}
	O = bB
	goto m
}
func Fn25044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bu, c4, k, c5, c6, c7, c8, c9, C, bv, da, bw, D, bx, aD, db int32
	var dc, ae, dd, by, aE, de, df, E, af, bz, aF, bA, dg, bB, dh, di int32
	var bC, bD, ag, c, e, b, dj, bE, dk, dl, dm, F, bF, dn, bG, G int32
	var bH, aG, do, dp, ah, dq, bI, aH, dr, ds, H, ai, bJ, aI, bK, dt int32
	var bL, du, dv, bM, bN, bO, dw, dx, dy, I, bP, dz, bQ, J, bR, aJ int32
	var dA, dB, aj, dC, bS, aK, dD, dE, K, ak, bT, aL, bU, dF, bV, dG int32
	var dH, bW, bX, bY, dI, dJ, dK, dL, dM, f, dN, dO, bZ, dP, L, v int32
	var dQ, w, aM, dR, b0, aN, b1, b2, dS, dT, dU, dV, dW, d, dX, al int32
	var aO, dY, am, aP, dZ, an, aQ, d0, n, d1, d2, aR, d3, d4, d5, d6 int32
	var d7, d8, b3, d9, aS, ea, b4, b5, eb, b6, aT, ec, aU, ed, b7, ee int32
	var ef, b8, eg, eh, ei, aV, aW, b9, ej, ca, aX, cb, cc, ek, cd, el int32
	var em, ce, cf, cg, ch, g, x, en, y, aY, eo, ci, aZ, cj, ck, ep int32
	var eq, er, es, et, p, eu, ev, cl, ew, z, ex, ey, ez, eA, N, cm int32
	var eB, cn, O, co, a0, eC, eD, ao, eE, cp, a1, eF, eG, P, ap, cq int32
	var a2, cr, eH, cs, eI, eJ, ct, cu, o, a3, eK, eL, eM, eN, eO, h int32
	var q, eP, aq, eQ, eR, eS, eT, eU, A, ar, cv, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, cw, e4, e5, i, a4, as, a5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, j, r, fj, at, fk, fl, fm, fn int32
	var fo, B, au, cx, fp, fq, fr, fs, ft, Q, a6, fu, cy, R, cz, a7 int32
	var fv, fw, av, fx, a8, fy, fz, S, aw, cA, a9, cB, fA, cC, fB, fC int32
	var cD, ba, bb, T, bc, fD, cE, bd, cF, cG, fE, cH, fF, fG, cI, be int32
	var U, s, bf, fH, cJ, V, cK, bg, fI, fJ, ax, fK, bh, fL, fM, W int32
	var ay, cL, bi, cM, fN, cN, fO, fP, cO, bj, X, t, bk, fQ, cP, Y int32
	var cQ, bl, fR, fS, az, fT, bm, fU, fV, Z, aA, cR, bn, cS, fW, cT int32
	var fX, fY, cU, bo, aa, u, bp, fZ, cV, ab, cW, bq, f0, f1, aB, f2 int32
	var br, f3, f4, ac, aC, cX, bs, cY, f5, cZ, f6, f7, c0, bt, l int32
	var c1, c2, c3, ad, f8 int64
	var f9 float64
	_, _, _, _, _, _, _ = d3, d5, d7, eX, e9, fq, fs
	bu = 0
	c4 = m.G0
	k = c4 - 288
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+280)) = l1
	c5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bu < c5 {
		l = k
		goto b
	}
	c6 = Fn28015(m, l1, 9000450)
	a = m.M
	if c6 != 0 {
		goto C
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	m.T0[c8].(func(*base.Module, int32, int32, int32))(m, k+256, l2, l4)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	C = k + 256
	bv = 0
	da = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if da <= bv {
		bD = bv
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if bw != 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	by = 0
	aE = *(*int32)(unsafe.Add(a, uint32(dd+by)))
	if by <= aE {
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	E = ae
	af = df + aE&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(k+252))) = af
	bz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bz != 0 {
		goto G
	}
	dh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dh+0)))
	bC = di
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bC
	bD = 1
D:
	if bD == 0 {
		l = k
		goto b
	}
	ag = l0
	c = l2
	e = l4
	b = k
	dj = k + 41
	bE = bu
I:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+44))
	m.T0[dl].(func(*base.Module, int32, int32, int32))(m, b+228, c, e)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	F = b + 228
	bF = 0
	dn = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if dn <= bF {
		bN = bF
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if bG != 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bI = 0
	aH = *(*int32)(unsafe.Add(a, uint32(dq+bI)))
	if bI <= aH {
		goto L
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	H = ah
	ai = ds + aH&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+224))) = ai
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bJ != 0 {
		goto M
	}
	du = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(du+0)))
	bM = dv
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	bN = 1
J:
	if bN != 0 {
		goto O
	}
P:
	aa = b + 256
	u = bE + 1
	bp = 0
	if u < bp {
		bt = bp
		goto n
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if fZ <= u {
		bt = bp
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cV != 0 {
		goto Q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	br = *(*int32)(unsafe.Add(a, uint32(f2+u<<2)))
	if 0 <= br {
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ac = aB
	aC = f4 + br&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+252))) = aC
	cX = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cX != 0 {
		goto S
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+u<<2)))
	c0 = f7
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c0
	bt = 1
n:
	if bt != 0 {
		bE = u
		goto I
	}
	l = b
b:
	m.G0 = l + 288
	return
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	l = k
	goto b
a:
	return
E:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(bw+0))))
	if !(aD < bx) {
		dc = *(*int32)(unsafe.Add(a, uint32(D)+12))
		E = D
		af = dc + aD - bx
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	af = db + aD
	goto d
F:
	de = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	E = ae
	af = de + aE
	goto d
G:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bz+0))))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if bA <= aF {
		goto U
	}
	bB = aF
V:
	bC = bB | 1610612736
	goto H
U:
	dg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	bB = dg + (aF - bA)
	goto V
K:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bG+0))))
	if !(aG < bH) {
		dp = *(*int32)(unsafe.Add(a, uint32(G)+12))
		H = G
		ai = dp + aG - bH
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = G
	ai = do + aG
	goto e
L:
	dr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	H = ah
	ai = dr + aH
	goto e
M:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+0))))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if bK <= aI {
		goto W
	}
	bL = aI
X:
	bM = bL | 1610612736
	goto N
W:
	dt = *(*int32)(unsafe.Add(a, uint32(H)+28))
	bL = dt + (aI - bK)
	goto X
O:
	bO = 0
Y:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
	m.T0[dx].(func(*base.Module, int32, int32, int32))(m, b+200, c, e)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	I = b + 200
	bP = 0
	dz = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if dz <= bP {
		bX = bP
		goto Z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if bQ != 0 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bS = 0
	aK = *(*int32)(unsafe.Add(a, uint32(dC+bS)))
	if bS <= aK {
		goto ab
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	K = aj
	ak = dE + aK&2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b+196))) = ak
	bT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bT != 0 {
		goto ac
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+0)))
	bW = dH
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	bX = 1
Z:
	if bX != 0 {
		goto ae
	}
af:
	X = b + 228
	t = bO + 1
	bk = 0
	if t < bk {
		bo = bk
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if fQ <= t {
		bo = bk
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if cP != 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(fT+t<<2)))
	if 0 <= bm {
		goto ah
	}
	fV = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Z = az
	aA = fV + bm&2147483647
h:
	*(*int32)(unsafe.Add(a, uint32(b+224))) = aA
	cR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if cR != 0 {
		goto ai
	}
	fX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+t<<2)))
	cU = fY
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cU
	bo = 1
o:
	if bo != 0 {
		bO = t
		goto Y
	}
	goto P
aa:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+0))))
	if !(aJ < bR) {
		dB = *(*int32)(unsafe.Add(a, uint32(J)+12))
		K = J
		ak = dB + aJ - bR
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = J
	ak = dA + aJ
	goto g
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	K = aj
	ak = dD + aK
	goto g
ac:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(bT+0))))
	bU = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if bU <= aL {
		goto ak
	}
	bV = aL
al:
	bW = bV | 1610612736
	goto ad
ak:
	dF = *(*int32)(unsafe.Add(a, uint32(K)+28))
	bV = dF + (aL - bU)
	goto al
ae:
	bY = 0
am:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+40))
	m.T0[dJ].(func(*base.Module, int32, int32, int32))(m, b+180, c, e)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < dL {
		l = b
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dM
	f = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dO
	bZ = 0
	dP = m.G0
	L = dP - 32
	m.G0 = L
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == dQ {
		goto an
	}
ao:
	d = Fn25472(m, 180)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if d != 0 {
		goto ap
	}
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d9+b3<<2))) = d
	aS = d
p:
	m.G0 = L + 32
	if aS == 0 {
		goto ar
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ea {
		l = b
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 < 2 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b6 = eb + b5<<2
	aT = *(*int32)(unsafe.Add(a, uint32(b6-8)))
	ec = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b6-4)))
	ed = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	b7 = Fn28015(m, ec, ed)
	a = m.M
	if b7 != 0 {
		aV = b7
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aT)+60))
	ef = *(*int32)(unsafe.Add(a, uint32(aU)+60))
	b8 = Fn28015(m, ee, ef)
	a = m.M
	if b8 != 0 {
		aV = b8
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aT)+116))
	eh = *(*int32)(unsafe.Add(a, uint32(aU)+116))
	ei = Fn28015(m, eg, eh)
	a = m.M
	aV = ei
r:
	if aV < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	l = b
	goto b
an:
	if v == 8 {
		goto as
	}
	w = v << 1
at:
	if w <= 0 {
		aS = bZ
		goto p
	}
	aM = Fn25472(m, w<<2)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if aM == 0 {
		aS = bZ
		goto p
	}
	if v <= 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v < b0 {
		goto au
	}
	aN = b0
av:
	if aN < w {
		goto aw
	}
	b1 = w
ax:
	b2 = b1 << 2
	if b2 == 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, aM, dS, b2)
s:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if dT != 0 {
		goto ay
	}
az:
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM
	goto ao
as:
	w = 32
	goto at
au:
	aN = v
	goto av
aw:
	b1 = aN
	goto ax
ay:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn25474(m, dU)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto az
ap:
	al = L + 24
	aO = *(*int32)(unsafe.Add(a, uint32(b+252)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aO
	if aO == 0 {
		goto aA
	}
	dY = Fn28022(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dY
aB:
	am = L + 16
	aP = *(*int32)(unsafe.Add(a, uint32(b+224)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aP
	if aP == 0 {
		goto aC
	}
	dZ = Fn28022(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = dZ
aD:
	an = L + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(b+196)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ
	if aQ == 0 {
		goto aE
	}
	d0 = Fn28022(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = d0
aF:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d + 69
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = d + 125
	d1 = *(*int32)(unsafe.Add(a, uint32(b+88)))
	d2 = *(*int32)(unsafe.Add(a, uint32(b+176)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = n
	aR = 40
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	c1 = *(*int64)(unsafe.Add(a, uint32(an)))
	c2 = *(*int64)(unsafe.Add(a, uint32(am)))
	c3 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 13
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aR
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aR
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+125)) = uint8(n)
	d3 = Fn25464(m, d+4, base.I32_wrap_i64(c3), base.I32_wrap_i64(int64(uint64(c3)>>32)), e)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = Fn25464(m, d+60, base.I32_wrap_i64(c2), base.I32_wrap_i64(int64(uint64(c2)>>32)), e)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = Fn25464(m, d+116, base.I32_wrap_i64(c1), base.I32_wrap_i64(int64(uint64(c1)>>32)), e)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d2
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = d1
	goto aq
aA:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 0
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 0
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 0
	goto aF
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	l = b
	goto b
q:
	aW = b + 180
	b9 = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if ej <= b9 {
		cf = b9
		goto aG
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ca != 0 {
		goto aH
	}
	el = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el+0)))
	ce = em
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	cf = 1
aG:
	if cf != 0 {
		goto aJ
	}
aK:
	U = b + 200
	s = bY + 1
	bf = 0
	if s < bf {
		bj = bf
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if fH <= s {
		bj = bf
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if cJ != 0 {
		goto aL
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fK+s<<2)))
	if 0 <= bh {
		goto aM
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	W = ax
	ay = fM + bh&2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b+196))) = ay
	cL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cL != 0 {
		goto aN
	}
	fO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+s<<2)))
	cO = fP
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cO
	bj = 1
t:
	if bj != 0 {
		bY = s
		goto am
	}
	goto af
aH:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ca+0))))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+32))
	if cc <= aX {
		goto aP
	}
	cd = aX
aQ:
	ce = cd | 1610612736
	goto aI
aP:
	ek = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	cd = ek + (aX - cc)
	goto aQ
aJ:
	cg = 0
aR:
	ch = 0
	g = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == en {
		goto aS
	}
aT:
	p = Fn25472(m, 80)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if p != 0 {
		goto aU
	}
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cl + 1
	ew = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ew+cl<<2))) = p
	z = p
u:
	if z == 0 {
		goto aW
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+44))
	m.T0[ey].(func(*base.Module, int32, int32, int32))(m, b+152, c, e)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < eA {
		l = b
		goto b
	}
	N = b + 152
	cm = 0
	eB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if eB <= cm {
		cu = cm
		goto aX
	}
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if cn != 0 {
		goto aY
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cp = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(eE+cp)))
	if cp <= a1 {
		goto aZ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = ao
	ap = eG + a1&2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b+280))) = ap
	cq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if cq != 0 {
		goto a0
	}
	eI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+0)))
	ct = eJ
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct
	cu = 1
aX:
	if cu != 0 {
		goto a2
	}
a3:
	bb = b + 180
	T = cg + 1
	bc = 0
	if T < bc {
		be = bc
		goto v
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if fD <= T {
		be = bc
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cE != 0 {
		goto a4
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+T<<2)))
	cI = fG
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cI
	be = 1
v:
	if be != 0 {
		cg = T
		goto aR
	}
	goto aK
aS:
	if x == 8 {
		goto a6
	}
	y = x << 1
a7:
	if y <= 0 {
		z = ch
		goto u
	}
	aY = Fn25472(m, y<<2)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if aY == 0 {
		z = ch
		goto u
	}
	if x <= 0 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x < ci {
		goto a8
	}
	aZ = ci
a9:
	if aZ < y {
		goto ba
	}
	cj = y
bb:
	ck = cj << 2
	if ck == 0 {
		goto w
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	base.MemoryCopy(m, aY, ep, ck)
w:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if eq != 0 {
		goto bc
	}
bd:
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(et)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aY
	goto aT
a6:
	y = 32
	goto a7
a8:
	aZ = x
	goto a9
ba:
	cj = aZ
	goto bb
bc:
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn25474(m, er)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto bd
aU:
	ev = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(ev)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 24309316
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	l = b
	goto b
aY:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(O)+20))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(cn+0))))
	if !(a0 < co) {
		eD = *(*int32)(unsafe.Add(a, uint32(O)+12))
		P = O
		ap = eD + a0 - co
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = O
	ap = eC + a0
	goto j
aZ:
	eF = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	P = ao
	ap = eF + a1
	goto j
a0:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(cq+0))))
	cr = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if cr <= a2 {
		goto be
	}
	cs = a2
bf:
	ct = cs | 1610612736
	goto a1
be:
	eH = *(*int32)(unsafe.Add(a, uint32(P)+28))
	cs = eH + (a2 - cr)
	goto bf
a2:
	o = 1
bg:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eK = Fn28015(m, a3, 8473664)
	a = m.M
	if eK == 0 {
		goto bh
	}
	eZ = Fn28015(m, a3, 8623925)
	a = m.M
	if eZ == 0 {
		goto bi
	}
	fe = Fn28015(m, a3, 8643579)
	a = m.M
	if fe != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	fh = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, c, b+32, e)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fh
	j = b + 88
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fj = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24309316
	at = *(*int32)(unsafe.Add(a, uint32(b+284)))
	if at == 0 {
		goto bj
	}
	if r < -1 {
		goto k
	}
	if 0&base.B2i32(r == -1) != 0 {
		goto k
	}
	if r == -1 {
		goto bk
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(at+r<<1))))
	if fl != 0 {
		goto k
	}
	B = r
	au = 8
x:
	if B <= 1023 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	cx = au | -32
bm:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B + 1
y:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fp
	fq = Fn26722(m, z+16, j)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = Fn26714(m, j)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
c:
	Q = b + 152
	a6 = 0
	if o < a6 {
		ba = a6
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fu <= o {
		ba = a6
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cy != 0 {
		goto bn
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(fx+o<<2)))
	if 0 <= a8 {
		goto bo
	}
	fz = *(*int32)(unsafe.Add(a, uint32(av)+12))
	S = av
	aw = fz + a8&2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(b+280))) = aw
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cA != 0 {
		goto bp
	}
	fB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+o<<2)))
	cD = fC
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cD
	ba = 1
z:
	if ba != 0 {
		o = o + 1
		goto bg
	}
	goto a3
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, b+32, e)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eN
	h = b + 88
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eP = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(eP)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24309316
	aq = *(*int32)(unsafe.Add(a, uint32(b+284)))
	if aq == 0 {
		goto br
	}
	if q < -1 {
		goto m
	}
	if 0&base.B2i32(q == -1) != 0 {
		goto m
	}
	if q == -1 {
		goto bs
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(aq+q<<1))))
	if eR != 0 {
		goto m
	}
	A = q
	ar = 8
A:
	if A <= 1023 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	cv = ar | -32
bu:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A + 1
B:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eV
	Fn25522(m, h, z+4, e)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn26714(m, h)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto c
br:
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(eQ)
	goto B
bs:
	if q != -1 {
		A = q
		ar = 8
		goto A
	}
	eT = Fn26959(m, aq)
	a = m.M
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	A = eT
	ar = eU
	goto A
m:
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(eS)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto B
bt:
	cv = ar&31 | A<<5
	goto bu
bi:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+16))
	e2 = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, c, b+284, e)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dj
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(cw)
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn25471(m, b+32, e2, e4, e)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	i = b + 88
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ad
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(a4)
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ad
	*(*uint16)(unsafe.Add(a, uint32(i)+56)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(i))) = 23910404
	as = b + 24
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(as))) = a5
	if a5 == 0 {
		goto bv
	}
	e6 = Fn28022(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = e6
bw:
	f8 = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f8
	Fn23635(m, i, b+8, e)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	f9 = Fn23620(m, i)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = f9
	e9 = Fn23597(m, i)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if fb == 0 {
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn25474(m, fc)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto c
bv:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 0
	goto bw
bj:
	fk = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(fk)
	goto y
bk:
	if r != -1 {
		B = r
		au = 8
		goto x
	}
	fn = Fn26959(m, at)
	a = m.M
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	B = fn
	au = fo
	goto x
k:
	fm = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(fm)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	goto y
bl:
	cx = au&31 | B<<5
	goto bm
bn:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(R)+20))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(cy+o<<1))))
	if !(a7 < cz) {
		fw = *(*int32)(unsafe.Add(a, uint32(R)+12))
		S = R
		aw = fw + a7 - cz
		goto l
	}
	fv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = R
	aw = fv + a7
	goto l
bo:
	fy = *(*int32)(unsafe.Add(a, uint32(av)+4))
	S = av
	aw = fy + a8
	goto l
bp:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(cA+o<<1))))
	cB = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if cB <= a9 {
		goto bx
	}
	cC = a9
by:
	cD = cC | 1610612736
	goto bq
bx:
	fA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	cC = fA + (a9 - cB)
	goto by
a4:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(cE+T<<1))))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+32))
	if cG <= bd {
		goto bz
	}
	cH = bd
bA:
	cI = cH | 1610612736
	goto a5
bz:
	fE = *(*int32)(unsafe.Add(a, uint32(cF)+28))
	cH = fE + (bd - cG)
	goto bA
aL:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(V)+20))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(cJ+s<<1))))
	if !(bg < cK) {
		fJ = *(*int32)(unsafe.Add(a, uint32(V)+12))
		W = V
		ay = fJ + bg - cK
		goto i
	}
	fI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = V
	ay = fI + bg
	goto i
aM:
	fL = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	W = ax
	ay = fL + bh
	goto i
aN:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(cL+s<<1))))
	cM = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if cM <= bi {
		goto bB
	}
	cN = bi
bC:
	cO = cN | 1610612736
	goto aO
bB:
	fN = *(*int32)(unsafe.Add(a, uint32(W)+28))
	cN = fN + (bi - cM)
	goto bC
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(cP+t<<1))))
	if !(bl < cQ) {
		fS = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		Z = Y
		aA = fS + bl - cQ
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = Y
	aA = fR + bl
	goto h
ah:
	fU = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Z = az
	aA = fU + bm
	goto h
ai:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(cR+t<<1))))
	cS = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if cS <= bn {
		goto bD
	}
	cT = bn
bE:
	cU = cT | 1610612736
	goto aj
bD:
	fW = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	cT = fW + (bn - cS)
	goto bE
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(cV+u<<1))))
	if !(bq < cW) {
		f1 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
		ac = ab
		aC = f1 + bq - cW
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = ab
	aC = f0 + bq
	goto f
R:
	f3 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ac = aB
	aC = f3 + br
	goto f
S:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(cX+u<<1))))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if cY <= bs {
		goto bF
	}
	cZ = bs
bG:
	c0 = cZ | 1610612736
	goto T
bF:
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	cZ = f5 + (bs - cY)
	goto bG
}
func Fn25048(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var B, cz, b, ab, a3, C, cA, cB, a4, a5, cC, cD, cE, cF, cG, cH int32
	var cI, a6, cJ, ac, a7, ad, ae, af, cK, d, a8, a9, cL, cM, ba, bb int32
	var cN, ag, ah, D, bc, ai, aj, cO, cP, bd, be, cQ, c, u, ak, cR int32
	var cS, cT, cU, z, bf, bg, cV, g, al, am, cW, bh, cX, an, ao, E int32
	var bi, ap, aq, cY, cZ, e, bj, bk, c0, c1, bl, bm, c2, ar, as, F int32
	var bn, at, au, c3, bo, bp, c4, bq, av, br, G, c5, h, aw, ax, c6 int32
	var bs, c7, ay, az, H, bt, aA, aB, c8, c9, f, bu, bv, da, db, bw int32
	var bx, dc, aC, aD, I, by, aE, aF, dd, bz, de, bA, bB, bC, bD, bE int32
	var df, dg, dh, aG, di, bF, dj, dk, dl, dm, dn, do, aH, j, dp, bG int32
	var dq, aI, dr, ds, dt, du, dv, dw, dx, bH, bI, aJ, bJ, bK, dy, bL int32
	var dz, dA, aK, bM, dB, dC, dD, aL, dE, dF, dG, dH, bN, dI, dJ, dK int32
	var dL, bO, dM, aM, dN, dO, dP, dQ, dR, dS, dT, bP, bQ, aN, bR, bS int32
	var dU, bT, dV, dW, aO, bU, dX, dY, dZ, aP, d0, d1, d2, d3, bV, d4 int32
	var d5, d6, d7, bW, bX, J, bY, d8, d9, ea, bZ, v, eb, w, aQ, ec int32
	var b0, aR, b1, b2, ed, ee, ef, eg, eh, K, ei, ej, ek, b3, el, aS int32
	var em, en, aT, eo, ep, eq, b4, er, es, et, eu, ev, ew int32
	var b5, L, l, ex, ey, b6, b7, b8, ez, eA, n, N, eB, eC, eD, eE float64
	var eF, eG, eH, eI, aU, O, o, b9, ca, cb, aV, cc, eJ, eK, eL, i float64
	var cd, ce, cf, eM, eN, eO, eP, p, P, eQ, eR, eS, eT, cg, eU, eV float64
	var eW, eX, aW, Q, x, eY, eZ, ch, ci, cj, e0, e1, q, R, e2, e3 float64
	var e4, e5, e6, e7, e8, e9, aX, S, T, fa, k, ck, cl, cm, fb, fc float64
	var fd, fe, r, U, ff, fg, fh, fi, cn, fj, fk, fl, fm, aY, V, y float64
	var fn, fo, co, cp, cq, fp, fq, s, W, fr, fs, ft, fu, fv, fw, fx float64
	var fy, aZ, X, t, Y, Z, cr, aa, cs, ct, cu, fz float64
	var a0, A, a1, fA, cv, cw, a2, cx, fB, fC, cy, fD int64
	_, _, _, _ = df, dK, d6, ej
	B = 0
	cz = m.G0
	b = cz - 256
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 16
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = 1
	if base.F64_lt(l2, float64(0)) == B {
		L = l2
		C = a3
		goto p
	}
	if ab < 2 {
		L = l2
		C = a3
		goto p
	}
	b5 = base.F64_neg(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+248)) = b5
	L = b5
	C = -1
p:
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 208
	if ab < 7 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cB {
		goto f
	}
	a4 = ab - 1
	a5 = Fn25472(m, a4<<3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if a5 == 0 {
		goto f
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if cD != 0 {
		goto E
	}
F:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5
f:
	cH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cH {
		goto q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = cI<<3 - 8
	if a6 != 0 {
		goto G
	}
H:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ac {
		goto I
	}
	cc = L
J:
	*(*float64)(unsafe.Add(a, uint32(b)+248)) = cc
	be = b + 192
	cQ = m.G0
	c = cQ + -64
	m.G0 = c
	u = b + 248
	eJ = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_eq(base.F64_abs(eJ), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto g
	}
	eK = *(*float64)(unsafe.Add(a, uint32(u)))
	if l3 == 0 {
		goto g
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(eK)&9223372036854775807) {
		goto g
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	eL = *(*float64)(unsafe.Add(a, uint32(u)))
	Fn23633(m, c, eL)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn23900(m, l3, c, l4)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cT {
		goto b
	}
	i = Fn23620(m, c)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(u))) = i
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = z - 1
	if bf == 0 {
		goto b
	}
	bg = bf << 2
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(bg+cV)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+144))
	am = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if al|am != 0 {
		goto K
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+184)))
	if cY == 1 {
		goto L
	}
	cg = i
M:
	eU = *(*float64)(unsafe.Add(a, uint32(g)+176))
	eV = *(*float64)(unsafe.Add(a, uint32(g)+160))
	eW = *(*float64)(unsafe.Add(a, uint32(g)+152))
	eX = *(*float64)(unsafe.Add(a, uint32(g)+168))
	aW = base.F64_sub(base.F64_mul(base.F64_add(cg, eU), base.F64_div(eV, eW)), eX)
r:
	Q = aW
h:
	a1 = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(Q, float64(1.0000000000000002))))
	if a1 <= 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(cZ+bg)))
	x = base.F64_convert_i64_u(a1)
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if bk == bj {
		goto N
	}
	c1 = Fn28015(m, bk, 8448819)
	a = m.M
	if c1 != 0 {
		q = x
		goto s
	}
	if base.F64_lt(x, float64(0)) != 0 {
		goto O
	}
	ch = x
P:
	ci = base.F64_add(ch, float64(0.5))
	if base.F64_gt(ci, float64(17)) != 0 {
		goto Q
	}
	cj = ci
R:
	bl = base.I32_trunc_sat_f64_s(cj) << 3
	e0 = *(*float64)(unsafe.Add(a, uint32(bl)+uint32(_consts[71])))
	e1 = *(*float64)(unsafe.Add(a, uint32(bl)+uint32(_consts[72])))
	q = base.F64_mul(base.F64_add(e0, e1), float64(0.5))
s:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if bm != 0 {
		goto S
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(e)+160))
	e5 = *(*float64)(unsafe.Add(a, uint32(e)+152))
	T = base.F64_div(base.F64_mul(q, e4), e5)
i:
	fa = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_sub(fa, T)
	bo = 3
	bp = z << (uint(bo) % 32)
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	bq = bp + c4 - 16
	fA = *(*int64)(unsafe.Add(a, uint32(bq)))
	cv = fA + a1
	*(*int64)(unsafe.Add(a, uint32(bq))) = cv
	if z < bo {
		goto b
	}
	av = bp
	br = z - 1
	G = z<<2 - 8
	cw = cv
T:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c5+G)))
	k = base.F64_convert_i64_s(cw)
	aw = *(*int32)(unsafe.Add(a, uint32(h)+144))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if aw|ax != 0 {
		goto U
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+184)))
	if c8 == 1 {
		goto V
	}
	cn = k
W:
	fj = *(*float64)(unsafe.Add(a, uint32(h)+176))
	fk = *(*float64)(unsafe.Add(a, uint32(h)+160))
	fl = *(*float64)(unsafe.Add(a, uint32(h)+152))
	fm = *(*float64)(unsafe.Add(a, uint32(h)+168))
	aY = base.F64_sub(base.F64_mul(base.F64_add(cn, fj), base.F64_div(fk, fl)), fm)
t:
	V = aY
j:
	a2 = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(V, float64(1.0000000000000002))))
	if a2 <= 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c9+G)))
	y = base.F64_convert_i64_u(a2)
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if bv == bu {
		goto X
	}
	db = Fn28015(m, bv, 8448819)
	a = m.M
	if db != 0 {
		s = y
		goto u
	}
	if base.F64_lt(y, float64(0)) != 0 {
		goto Y
	}
	co = y
Z:
	cp = base.F64_add(co, float64(0.5))
	if base.F64_gt(cp, float64(17)) != 0 {
		goto aa
	}
	cq = cp
ab:
	bw = base.I32_trunc_sat_f64_s(cq) << 3
	fp = *(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[71])))
	fq = *(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[72])))
	s = base.F64_mul(base.F64_add(fp, fq), float64(0.5))
u:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if bx != 0 {
		goto ac
	}
	ft = *(*float64)(unsafe.Add(a, uint32(f)+160))
	fu = *(*float64)(unsafe.Add(a, uint32(f)+152))
	t = base.F64_div(base.F64_mul(s, ft), fu)
k:
	cx = base.I64_reinterpret_f64(t)
	bz = base.I32_wrap_i64(int64(uint64(cx)>>52)) & 2047
	if uint32(bz) <= 1074 {
		goto ad
	}
	ct = t
ae:
	cu = ct
af:
	de = *(*int32)(unsafe.Add(a, uint32(be)))
	bA = de + av
	bB = bA - 16
	fB = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = fB - base.I64_trunc_sat_f64_s(cu)
	bC = bA - 24
	fC = *(*int64)(unsafe.Add(a, uint32(bC)))
	cy = fC + a2
	*(*int64)(unsafe.Add(a, uint32(bC))) = cy
	bD = 1
	bE = br - bD
	if bD < bE {
		av = av - 8
		br = bE
		G = G - 4
		cw = cy
		goto T
	}
b:
	df = Fn23597(m, c)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
g:
	m.G0 = c - -64
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(dh)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 176
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aG < 5 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < di {
		goto l
	}
	bF = Fn25472(m, aG<<2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if bF == 0 {
		goto l
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if dk != 0 {
		goto ag
	}
ah:
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(dn)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bF
l:
	do = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < do {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aH <= 0 {
		goto m
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+248))
	j = 0
ai:
	if j < aH-1 {
		goto aj
	}
	bO = Fn23242(m, b - -64, base.F64_mul(fz, base.F64_convert_i32_s(C)))
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aM = Fn25472(m, 12)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if aM == 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+j<<2)))
	Fn23495(m, b, dP+8, l4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn23673(m, aM, b, l4)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24939(m, dS)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < bP {
		goto ak
	}
al:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dX == 0 {
		goto v
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, dY)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
v:
	aP = Fn25472(m, 112)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if aP != 0 {
		goto am
	}
an:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bV = 2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+j<<(uint(bV)%32))))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d2+d5<<(uint(bV)%32)))) = aP
	d6 = Fn23248(m, bO)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
ao:
	bW = j + 1
	if bW != aH {
		j = bW
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bX <= 0 {
		goto m
	}
	J = 0
	bY = bX
ap:
	d8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < d8 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+J)))
	bZ = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == eb {
		goto aq
	}
ar:
	K = Fn25472(m, 112)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if K != 0 {
		goto as
	}
at:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3 + 1
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(el+b3<<2))) = K
	aS = K
w:
	if aS != 0 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < em {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
n:
	en = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aT = *(*int32)(unsafe.Add(a, uint32(en+J)))
	if aT != 0 {
		goto au
	}
av:
	b4 = bY - 1
	if b4 != 0 {
		J = J + 4
		bY = b4
		goto ap
	}
m:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if er == 0 {
		goto q
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn25474(m, es)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
q:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if eu != 0 {
		goto aw
	}
x:
	m.G0 = b + 256
	return
a:
	return
E:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn25474(m, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto F
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	base.MemoryFill(m, cJ, int32(0), a6)
	goto H
I:
	a7 = 0
	l = L
	ad = a7
	ae = a7
	af = B
ax:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(cK+ad)))
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if a9 == a8 {
		goto ay
	}
	cM = Fn28015(m, a9, 8448819)
	a = m.M
	if cM != 0 {
		n = l
		goto y
	}
	if base.F64_lt(l, float64(0)) != 0 {
		goto az
	}
	b6 = l
aA:
	b7 = base.F64_add(b6, float64(0.5))
	if base.F64_gt(b7, float64(17)) != 0 {
		goto aB
	}
	b8 = b7
aC:
	ba = base.I32_trunc_sat_f64_s(b8) << 3
	ez = *(*float64)(unsafe.Add(a, uint32(ba)+uint32(_consts[71])))
	eA = *(*float64)(unsafe.Add(a, uint32(ba)+uint32(_consts[72])))
	n = base.F64_mul(base.F64_add(ez, eA), float64(0.5))
y:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if bb != 0 {
		goto aD
	}
	eD = *(*float64)(unsafe.Add(a, uint32(d)+160))
	eE = *(*float64)(unsafe.Add(a, uint32(d)+152))
	o = base.F64_div(base.F64_mul(n, eD), eE)
o:
	if ae < ac-1 {
		goto aE
	}
	aV = o
aF:
	bd = ae + 1
	if ac != bd {
		l = aV
		ad = ad + 4
		ae = bd
		af = af + 8
		goto ax
	}
	cc = aV
	goto J
c:
	o = O
	goto o
aG:
	eF = *(*float64)(unsafe.Add(a, uint32(d)+168))
	eG = *(*float64)(unsafe.Add(a, uint32(d)+152))
	eH = *(*float64)(unsafe.Add(a, uint32(d)+160))
	eI = *(*float64)(unsafe.Add(a, uint32(d)+176))
	aU = base.F64_sub(base.F64_mul(base.F64_add(l, eF), base.F64_div(eG, eH)), eI)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+184)))
	if cO != 1 {
		O = aU
		goto c
	}
	if base.F64_eq(aU, float64(0)) != 0 {
		goto aH
	}
	O = base.F64_div(float64(1), aU)
	goto c
ay:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if cL == 0 {
		goto aG
	}
	ex = *(*float64)(unsafe.Add(a, uint32(d)+152))
	ey = *(*float64)(unsafe.Add(a, uint32(d)+160))
	n = base.F64_div(base.F64_mul(l, ex), ey)
	goto y
az:
	b6 = base.F64_neg(l)
	goto aA
aB:
	b8 = float64(17)
	goto aC
aD:
	cN = Fn28015(m, bb, 8448819)
	a = m.M
	if cN != 0 {
		O = n
		goto c
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto aI
	}
	N = n
aJ:
	if base.F64_ge(N, float64(55.8)) != 0 {
		O = float64(17)
		goto c
	}
	ag = 18
	ah = a8
aK:
	D = int32(uint32(ag+ah) >> 1)
	eB = *(*float64)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[71])))
	if base.F64_lt(N, eB) == 0 {
		goto aL
	}
	ai = D
	aj = ah
aM:
	if aj < ai {
		ag = ai
		ah = aj
		goto aK
	}
aN:
	o = base.F64_convert_i32_u(D)
	goto o
aI:
	N = base.F64_neg(n)
	goto aJ
aL:
	bc = D + 1
	eC = *(*float64)(unsafe.Add(a, uint32(bc<<3)+uint32(_consts[71])))
	if base.F64_gt(N, eC) == 0 {
		goto aN
	}
	ai = ag
	aj = bc
	goto aM
aH:
	o = math.Float64frombits(uint64(0x7ff0000000000000))
	goto o
aE:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(o)&9223372036854775807) {
		goto aO
	}
	a0 = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(o, float64(1.0000000000000002))))
aP:
	*(*int64)(unsafe.Add(a, uint32(cP+af))) = a0
	b9 = float64(0)
	ca = base.F64_sub(o, base.F64_convert_i64_s(a0))
	if base.F64_lt(ca, b9) != 0 {
		goto aQ
	}
	cb = ca
aR:
	aV = cb
	goto aF
aO:
	a0 = 0
	goto aP
aQ:
	cb = b9
	goto aR
K:
	if am != 0 {
		goto aS
	}
	eO = *(*float64)(unsafe.Add(a, uint32(g)+152))
	eP = *(*float64)(unsafe.Add(a, uint32(g)+160))
	p = base.F64_div(base.F64_mul(i, eO), eP)
z:
	if al != 0 {
		goto aT
	}
	eS = *(*float64)(unsafe.Add(a, uint32(g)+160))
	eT = *(*float64)(unsafe.Add(a, uint32(g)+152))
	Q = base.F64_div(base.F64_mul(p, eS), eT)
	goto h
aS:
	cW = Fn28015(m, am, 8448819)
	a = m.M
	if cW != 0 {
		p = i
		goto z
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto aU
	}
	cd = i
aV:
	ce = base.F64_add(cd, float64(0.5))
	if base.F64_gt(ce, float64(17)) != 0 {
		goto aW
	}
	cf = ce
aX:
	bh = base.I32_trunc_sat_f64_s(cf) << 3
	eM = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[71])))
	eN = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[72])))
	p = base.F64_mul(base.F64_add(eM, eN), float64(0.5))
	goto z
aU:
	cd = base.F64_neg(i)
	goto aV
aW:
	cf = float64(17)
	goto aX
aT:
	cX = Fn28015(m, al, 8448819)
	a = m.M
	if cX != 0 {
		aW = p
		goto r
	}
	if base.F64_lt(p, float64(0)) != 0 {
		goto aY
	}
	P = p
aZ:
	if base.F64_ge(P, float64(55.8)) != 0 {
		aW = float64(17)
		goto r
	}
	an = 0
	ao = 18
a0:
	E = int32(uint32(an+ao) >> 1)
	eQ = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[71])))
	if base.F64_lt(P, eQ) == 0 {
		goto a1
	}
	ap = E
	aq = an
a2:
	if aq < ap {
		an = aq
		ao = ap
		goto a0
	}
a3:
	Q = base.F64_convert_i32_u(E)
	goto h
aY:
	P = base.F64_neg(p)
	goto aZ
a1:
	bi = E + 1
	eR = *(*float64)(unsafe.Add(a, uint32(bi<<3)+uint32(_consts[71])))
	if base.F64_gt(P, eR) == 0 {
		goto a3
	}
	ap = ao
	aq = bi
	goto a2
L:
	if base.F64_eq(i, float64(0)) == 0 {
		cg = base.F64_div(float64(1), i)
		goto M
	}
	Q = math.Float64frombits(uint64(0x7ff0000000000000))
	goto h
d:
	T = S
	goto i
a4:
	e6 = *(*float64)(unsafe.Add(a, uint32(e)+168))
	e7 = *(*float64)(unsafe.Add(a, uint32(e)+152))
	e8 = *(*float64)(unsafe.Add(a, uint32(e)+160))
	e9 = *(*float64)(unsafe.Add(a, uint32(e)+176))
	aX = base.F64_sub(base.F64_mul(base.F64_add(x, e6), base.F64_div(e7, e8)), e9)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+184)))
	if c3 != 1 {
		S = aX
		goto d
	}
	if base.F64_eq(aX, float64(0)) != 0 {
		goto a5
	}
	S = base.F64_div(float64(1), aX)
	goto d
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if c0 == 0 {
		goto a4
	}
	eY = *(*float64)(unsafe.Add(a, uint32(e)+152))
	eZ = *(*float64)(unsafe.Add(a, uint32(e)+160))
	q = base.F64_div(base.F64_mul(x, eY), eZ)
	goto s
O:
	ch = base.F64_neg(x)
	goto P
Q:
	cj = float64(17)
	goto R
S:
	c2 = Fn28015(m, bm, 8448819)
	a = m.M
	if c2 != 0 {
		S = q
		goto d
	}
	if base.F64_lt(q, float64(0)) != 0 {
		goto a6
	}
	R = q
a7:
	if base.F64_ge(R, float64(55.8)) != 0 {
		S = float64(17)
		goto d
	}
	ar = 18
	as = bj
a8:
	F = int32(uint32(ar+as) >> 1)
	e2 = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[71])))
	if base.F64_lt(R, e2) == 0 {
		goto a9
	}
	at = F
	au = as
ba:
	if au < at {
		ar = at
		as = au
		goto a8
	}
bb:
	T = base.F64_convert_i32_u(F)
	goto i
a6:
	R = base.F64_neg(q)
	goto a7
a9:
	bn = F + 1
	e3 = *(*float64)(unsafe.Add(a, uint32(bn<<3)+uint32(_consts[71])))
	if base.F64_gt(R, e3) == 0 {
		goto bb
	}
	at = ar
	au = bn
	goto ba
a5:
	T = math.Float64frombits(uint64(0x7ff0000000000000))
	goto i
U:
	if ax != 0 {
		goto bc
	}
	fd = *(*float64)(unsafe.Add(a, uint32(h)+152))
	fe = *(*float64)(unsafe.Add(a, uint32(h)+160))
	r = base.F64_div(base.F64_mul(k, fd), fe)
A:
	if aw != 0 {
		goto bd
	}
	fh = *(*float64)(unsafe.Add(a, uint32(h)+160))
	fi = *(*float64)(unsafe.Add(a, uint32(h)+152))
	V = base.F64_div(base.F64_mul(r, fh), fi)
	goto j
bc:
	c6 = Fn28015(m, ax, 8448819)
	a = m.M
	if c6 != 0 {
		r = k
		goto A
	}
	if base.F64_lt(k, float64(0)) != 0 {
		goto be
	}
	ck = k
bf:
	cl = base.F64_add(ck, float64(0.5))
	if base.F64_gt(cl, float64(17)) != 0 {
		goto bg
	}
	cm = cl
bh:
	bs = base.I32_trunc_sat_f64_s(cm) << 3
	fb = *(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[71])))
	fc = *(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[72])))
	r = base.F64_mul(base.F64_add(fb, fc), float64(0.5))
	goto A
be:
	ck = base.F64_neg(k)
	goto bf
bg:
	cm = float64(17)
	goto bh
bd:
	c7 = Fn28015(m, aw, 8448819)
	a = m.M
	if c7 != 0 {
		aY = r
		goto t
	}
	if base.F64_lt(r, float64(0)) != 0 {
		goto bi
	}
	U = r
bj:
	if base.F64_ge(U, float64(55.8)) != 0 {
		aY = float64(17)
		goto t
	}
	ay = 0
	az = 18
bk:
	H = int32(uint32(ay+az) >> 1)
	ff = *(*float64)(unsafe.Add(a, uint32(H<<3)+uint32(_consts[71])))
	if base.F64_lt(U, ff) == 0 {
		goto bl
	}
	aA = H
	aB = ay
bm:
	if aB < aA {
		ay = aB
		az = aA
		goto bk
	}
bn:
	V = base.F64_convert_i32_u(H)
	goto j
bi:
	U = base.F64_neg(r)
	goto bj
bl:
	bt = H + 1
	fg = *(*float64)(unsafe.Add(a, uint32(bt<<3)+uint32(_consts[71])))
	if base.F64_gt(U, fg) == 0 {
		goto bn
	}
	aA = az
	aB = bt
	goto bm
V:
	if base.F64_eq(k, float64(0)) == 0 {
		cn = base.F64_div(float64(1), k)
		goto W
	}
	V = math.Float64frombits(uint64(0x7ff0000000000000))
	goto j
e:
	t = X
	goto k
bo:
	fv = *(*float64)(unsafe.Add(a, uint32(f)+168))
	fw = *(*float64)(unsafe.Add(a, uint32(f)+152))
	fx = *(*float64)(unsafe.Add(a, uint32(f)+160))
	fy = *(*float64)(unsafe.Add(a, uint32(f)+176))
	aZ = base.F64_sub(base.F64_mul(base.F64_add(y, fv), base.F64_div(fw, fx)), fy)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+184)))
	if dd != 1 {
		X = aZ
		goto e
	}
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto bp
	}
	X = base.F64_div(float64(1), aZ)
	goto e
X:
	da = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if da == 0 {
		goto bo
	}
	fn = *(*float64)(unsafe.Add(a, uint32(f)+152))
	fo = *(*float64)(unsafe.Add(a, uint32(f)+160))
	s = base.F64_div(base.F64_mul(y, fn), fo)
	goto u
Y:
	co = base.F64_neg(y)
	goto Z
aa:
	cq = float64(17)
	goto ab
ac:
	dc = Fn28015(m, bx, 8448819)
	a = m.M
	if dc != 0 {
		X = s
		goto e
	}
	if base.F64_lt(s, float64(0)) != 0 {
		goto bq
	}
	W = s
br:
	if base.F64_ge(W, float64(55.8)) != 0 {
		X = float64(17)
		goto e
	}
	aC = 18
	aD = bu
bs:
	I = int32(uint32(aC+aD) >> 1)
	fr = *(*float64)(unsafe.Add(a, uint32(I<<3)+uint32(_consts[71])))
	if base.F64_lt(W, fr) == 0 {
		goto bt
	}
	aE = I
	aF = aD
bu:
	if aF < aE {
		aC = aE
		aD = aF
		goto bs
	}
bv:
	t = base.F64_convert_i32_u(I)
	goto k
bq:
	W = base.F64_neg(s)
	goto br
bt:
	by = I + 1
	fs = *(*float64)(unsafe.Add(a, uint32(by<<3)+uint32(_consts[71])))
	if base.F64_gt(W, fs) == 0 {
		goto bv
	}
	aE = aC
	aF = by
	goto bu
bp:
	t = math.Float64frombits(uint64(0x7ff0000000000000))
	goto k
ad:
	if uint32(bz) <= 1021 {
		goto bw
	}
	Y = base.F64_abs(t)
	Z = base.F64_sub(base.F64_add(base.F64_add(Y, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), Y)
	if base.F64_gt(Z, float64(0.5)) != 0 {
		goto bx
	}
	cr = base.F64_add(Y, Z)
	if base.F64_le(Z, float64(-0.5)) == 0 {
		aa = cr
		goto B
	}
	aa = base.F64_add(cr, float64(1))
B:
	if cx < 0 {
		goto by
	}
	cs = aa
bz:
	ct = cs
	goto ae
bw:
	cu = base.F64_mul(t, float64(0))
	goto af
bx:
	aa = base.F64_add(base.F64_add(Y, Z), float64(-1))
	goto B
by:
	cs = base.F64_neg(aa)
	goto bz
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn25474(m, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ah
aj:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	fD = *(*int64)(unsafe.Add(a, uint32(dp+j<<3)))
	bG = Fn23243(m, b - -64, fD*base.I64_extend_i32_s(C))
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aI = Fn25472(m, 12)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if aI == 0 {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+j<<2)))
	Fn23495(m, b, dt+8, l4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn23673(m, aI, b, l4)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24939(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < bH {
		goto bA
	}
bB:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dB == 0 {
		goto C
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
C:
	aL = Fn25472(m, 112)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if aL != 0 {
		goto bC
	}
bD:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bN = 2
	dI = *(*int32)(unsafe.Add(a, uint32(dH+j<<(uint(bN)%32))))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dG+dJ<<(uint(bN)%32)))) = aL
	dK = Fn23248(m, bG)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto ao
bA:
	bI = 0
	aJ = bI
	bJ = bI
	bK = bH
bE:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(dy+aJ)))
	if bL != 0 {
		goto bF
	}
	aK = bK
bG:
	bM = bJ + 1
	if bM < aK {
		aJ = aJ + 4
		bJ = bM
		bK = aK
		goto bE
	}
	goto bB
bF:
	Fn24939(m, bL)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = dA
	goto bG
bC:
	Fn23509(m, aL, bG, aI, l4)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bD
ak:
	bQ = 0
	aN = bQ
	bR = bQ
	bS = bP
bH:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(dU+aN)))
	if bT != 0 {
		goto bI
	}
	aO = bS
bJ:
	bU = bR + 1
	if bU < aO {
		aN = aN + 4
		bR = bU
		bS = aO
		goto bH
	}
	goto al
bI:
	Fn24939(m, bT)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = dW
	goto bJ
am:
	Fn23509(m, aP, bO, aM, l4)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto an
aq:
	if v == 8 {
		goto bK
	}
	w = v << 1
bL:
	if w <= 0 {
		aS = bZ
		goto w
	}
	aQ = Fn25472(m, w<<2)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if aQ == 0 {
		aS = bZ
		goto w
	}
	if v <= 0 {
		goto D
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v < b0 {
		goto bM
	}
	aR = b0
bN:
	if aR < w {
		goto bO
	}
	b1 = w
bP:
	b2 = b1 << 2
	if b2 == 0 {
		goto D
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aQ, ed, b2)
D:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ee != 0 {
		goto bQ
	}
bR:
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(eh)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aQ
	goto ar
bK:
	w = 32
	goto bL
bM:
	aR = v
	goto bN
bO:
	b1 = aR
	goto bP
bQ:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto bR
as:
	ej = Fn23510(m, K, ea)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto at
au:
	eo = *(*int32)(unsafe.Add(a, uint32(aT)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	m.T0[ep].(func(*base.Module, int32))(m, aT)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto av
aw:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn25474(m, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn25758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Y, aS, j, aT, b, e, o, s, Z, aU, aa, t, aV, ab, aW, aX int32
	var aY, ac, aZ, ad, u, a0, ae, v, a1, I, af, p, a2, a3, ag, J int32
	var a4, a5, w, a6, ah, a7, ai, aj, K, ak, al, a8, L, am, an, a9 int32
	var ao, ba, ap, aq, bb, ar, bc, bd, be, f, bf, bg, q, c, k, as int32
	var g, bh, bi, N, bj, x, y, bk, bl, at, bm, bn, O, bo, bp, au int32
	var av, z, bq, br, bs, bt, aw, bu, bv, A, bw, ax, bx, by, P, bz int32
	var bA, bB, B, bC, h, bD, bE, bF, bG, C, bH, ay, bI, az, aA, Q int32
	var aB, aC, bJ, R, aD, aE, bK, aF, bL, aG, bM, D, bN, aH, bO, i int32
	var l, n, aI, E, bP, bQ, bR, bS, aJ, bT, bU, bV, bW, S, bX, bY int32
	var F, aK, bZ, b0, b1, b2, G, b3, H, b4, aL, b5, b6, T, b7, b8 int32
	var b9, r, U, ca, cb, aM, aN, cc, cd, aO, ce, aP, cf, cg, ch, ci int32
	var aQ, aR, V, W, cj, X, ck, cl, cm, cn, co, cp, cq, d int32
	Y = 0
	aS = m.G0
	j = aS - 16
	m.G0 = j
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	if Y < aT {
		d = Y
		goto a
	}
	if uint32(l2) <= uint32(l1) {
		goto q
	}
	b = l1
f:
	e = b + 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	s = o & 255
	if 0 <= o {
		goto r
	}
	if e == l2 {
		f = e
		goto b
	}
	if 4294967264 <= uint32(o) {
		goto s
	}
	if uint32(o) < 4294967234 {
		f = e
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ar = (bb ^ -128) & 255
	if 63 < uint32(ar) {
		f = e
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd+s&31<<1))))
	q = be + ar
	c = b + 2
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(as+q<<1))))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(bh) <= uint32(g) {
		goto t
	}
	aH = -1
	if l3 == 0 {
		i = g
		l = aH
		goto j
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(g) < uint32(bO) {
		d = b
		goto a
	}
	i = g
	l = aH
j:
	n = i & 65535
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(n) < uint32(aI) {
		goto u
	}
	if n != aI {
		goto v
	}
w:
	if 0 <= l {
		r = l
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch b ^ -1 + c {
	case 0:
		r = H
		goto e
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = j + 16
	return d
q:
	d = l1
	goto a
A:
	d = c
	goto a
r:
	q = s
	c = e
	goto d
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	q = bg - 1
	c = f
	goto d
s:
	if uint32(o) <= 4294967279 {
		goto B
	}
	if 4294967284 < uint32(o) {
		f = e
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ac)>>4))+uint32(_consts[73]))))
	ad = s - 240
	if int32(uint32(aZ)>>(uint(ad)%32))&1 == 0 {
		f = e
		goto b
	}
	u = b + 2
	if u == l2 {
		f = u
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = (a0 ^ -128) & 255
	if 63 < uint32(ae) {
		f = u
		goto b
	}
	v = b + 3
	if v == l2 {
		f = v
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	I = (a1 ^ -128) & 255
	if 63 < uint32(I) {
		f = v
		goto b
	}
	af = ac&63 | ad<<6
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+20)))
	if uint32(a2) <= uint32(af) {
		goto C
	}
	ag = af << 12
	J = ae<<6 | I | ag
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a4 <= J {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+22)))
	if a6 != 0 {
		goto E
	}
	ah = 2040
F:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(w+ag>>14<<1+ah))))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(w+int32(uint32(J)>>8)&62+a7<<1))))
	aj = ai & 65535
	K = int32(uint32(J) >> 4)
	ak = K & 31
	if 0 <= ai {
		goto G
	}
	L = 1
	am = 2
	an = w + aj&32767<<(uint(L)%32) + K&24<<(uint(L)%32) + int32(uint32(ak)>>(uint(am)%32))&6
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ao = K & 7 << (uint(L) % 32)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(an+ao)+2)))
	ap = a9<<(uint(ao+am)%32)&196608 | ba
H:
	aq = ap + I&15
I:
	q = aq
	c = b + 4
	goto d
B:
	Z = s & 15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[74]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if int32(uint32(aU)>>(uint(int32(uint32(aa)>>5))%32))&1 == 0 {
		f = e
		goto b
	}
	t = b + 2
	if t == l2 {
		f = t
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = (aV ^ -128) & 255
	if 63 < uint32(ab) {
		f = t
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+Z<<7+aa&63<<1))))
	q = aY + ab
	c = b + 3
	goto d
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = a3 - 2
	c = b + 4
	goto d
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aq = a5 - 2
	goto I
E:
	ah = 128
	goto F
G:
	al = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(w+ak<<(uint(al)%32)+aj<<(uint(al)%32)))))
	ap = a8
	goto H
g:
	if uint32(c) < uint32(l2) {
		b = c
		goto f
	}
	goto A
l:
	switch l3 - 1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto g
	}
L:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(n) < uint32(aQ) {
		goto M
	}
	aR = ci + (i - aQ)
N:
	V = ch + aR&65534
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if W&128 != 0 {
		goto O
	}
	X = 0
P:
	if base.B2i32(X&255 == 0)&base.B2i32(l3 == 1) != 0 {
		d = b
		goto a
	}
	ck = Fn25741(m, l5, V+2, W&31, 1, X&255, int32(uint32(W)>>8), l6)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	if ck != 0 {
		goto l
	}
	d = 0
	goto a
e:
	U = r - 44032
	ca = base.I32_div_s(U, int32(588))
	cb = ca + 4352
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(cb)
	aM = 28
	aN = base.I32_div_s(U, aM)
	cc = base.I32_rem_s(aN, int32(21))
	cd = cc + 4449
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(cd)
	aO = U - aN*aM
	if aO != 0 {
		goto Q
	}
	aP = j + 14
R:
	cf = Fn25743(m, l5, j+10, aP, l6)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	if cf != 0 {
		goto l
	}
	d = 0
	goto a
x:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = b9&63 | H&31<<6
	goto e
t:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(bi) <= uint32(g) {
		goto S
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(bv) <= uint32(g) {
		i = g
		l = -1
		goto j
	}
	if l3 != 0 {
		d = b
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch b ^ -1 + c {
	case 0:
		B = A
		goto h
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
		goto k
	}
S:
	N = 1
	bj = base.B2i32(l3 != N)
	if 64511 < uint32(g) {
		goto W
	}
	x = 0
X:
	if bj|x&255 == 0 {
		d = b
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch b ^ -1 + c {
	case 0:
		z = y
		goto i
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
		goto k
	}
W:
	x = int32(uint32(g) >> (uint(N) % 32))
	goto X
o:
	if aw == 0 {
		goto ab
	}
	if l3 != N {
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+24)))
	if 2 <= uint32(bu) {
		goto g
	}
	d = c
	goto a
ac:
	bs = Fn25740(m, l5, av, x&255, l6)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	aw = bs
	goto o
i:
	bq = Fn25742(m, l5, z, x&255, l6)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	aw = bq
	goto o
aa:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	O = 63
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	au = bp&O<<12 | y&7<<18
	av = bn&O | bo&O<<6 | au
	if 65535 < uint32(au) {
		goto ac
	}
	z = av
	goto i
Z:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	at = 63
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	z = bl&at | (y<<12&61440 | bm&at<<6)
	goto i
Y:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = bk&63 | y&31<<6
	goto i
c:
	return 0
ab:
	d = 0
	goto a
h:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	h = B + int32(uint32(g)>>3) - bC
	if uint32(h) <= 65535 {
		goto ad
	}
	if uint32(h) <= 1114111 {
		goto ae
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = bM - 1
m:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(as+D<<1))))
	i = bN
	l = h
	goto j
T:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = bB&63 | A&31<<6
	goto h
V:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	P = 63
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	B = by&P | (bz&P<<12 | A&7<<18 | bA&P<<6)
	goto h
U:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ax = 63
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	B = bw&ax | (A<<12&61440 | bx&ax<<6)
	goto h
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD+int32(uint32(h)>>5)&134217726))))
	D = bE + h&63
	goto m
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bF <= h {
		goto af
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if bH != 0 {
		goto ag
	}
	ay = 2040
ah:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(C+h>>14<<1+ay))))
	az = int32(*(*int16)(unsafe.Add(a, uint32(C+int32(uint32(h)>>8)&62+bI<<1))))
	aA = az & 65535
	Q = int32(uint32(h) >> 4)
	aB = Q & 31
	if 0 <= az {
		goto ai
	}
	R = 1
	aD = 2
	aE = C + aA&32767<<(uint(R)%32) + Q&24<<(uint(R)%32) + int32(uint32(aB)>>(uint(aD)%32))&6
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	aF = Q & 7 << (uint(R) % 32)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aF)+2)))
	aG = bK<<(uint(aF+aD)%32)&196608 | bL
aj:
	D = aG + h&15
	goto m
af:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = bG - 2
	goto m
ag:
	ay = 128
	goto ah
ai:
	aC = 1
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(C+aB<<(uint(aC)%32)+aA<<(uint(aC)%32)))))
	aG = bJ
	goto aj
u:
	if l < 0 {
		goto ak
	}
	F = l
al:
	if 65535 < uint32(F) {
		goto am
	}
	aK = F
an:
	bZ = Fn25742(m, l5, aK, 0, l6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	G = bZ
n:
	if G != 0 {
		goto l
	}
	d = 0
	goto a
am:
	b1 = Fn25740(m, l5, F, 0, l6)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	G = b1
	goto n
ak:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch b ^ -1 + c {
	case 0:
		aK = E
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
	default:
		goto k
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	S = 63
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	F = bW&S | (bX&S<<12 | E&7<<18 | bY&S<<6)
	goto al
ap:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aJ = 63
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bU = Fn25742(m, l5, bS&aJ|(E<<12&61440|bT&aJ<<6), 0, l6)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	G = bU
	goto n
ao:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bQ = Fn25742(m, l5, bP&63|E&31<<6, 0, l6)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	G = bQ
	goto n
v:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if n != b3|1 {
		goto L
	}
	goto w
z:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = 63
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	r = b6&T | (b7&T<<12 | H&7<<18 | b8&T<<6)
	goto e
y:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aL = 63
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = b4&aL | (H<<12&61440 | b5&aL<<6)
	goto e
Q:
	ce = aO + 4519
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(ce)
	aP = j + 16
	goto R
M:
	aR = i
	goto N
O:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(V-1))))
	X = cj
	goto P
J:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+24)))
	if uint32(cq) < 2 {
		goto aq
	}
	if uint32(c) < uint32(l2) {
		b = c
		goto f
	}
	d = c
	goto a
K:
	if i&1 == 0 {
		goto g
	}
	if l4 == 0 {
		goto ar
	}
	if n == 1 {
		goto as
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(n) < uint32(cm) {
		goto p
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(cn) <= uint32(n) {
		goto p
	}
	if uint32(i&6) < 3 {
		goto at
	}
	if uint32(c) < uint32(l2) {
		b = c
		goto f
	}
	d = c
	goto a
ar:
	d = c
	goto a
as:
	d = c
	goto a
p:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co+i&65534))))
	if uint32(cp) < 512 {
		goto au
	}
	if uint32(c) < uint32(l2) {
		b = c
		goto f
	}
	d = c
	goto a
at:
	d = c
	goto a
au:
	d = c
	goto a
aq:
	d = c
	goto a
}
func Fn26396(m *base.Module) int32 {
	a := m.M
	var bD, e, bE, bF, bG, bH, f, bI, at, N, bJ, bK, bL, au, bM, bN int32
	var bO, bP, c, n, z, A, B, bQ, d, v, bR, bS, av, aw, ax, C int32
	var bT, b, ay, bU, bV, bW, az, bX, bY, aA, bZ, b0, b1, aB, D, b2 int32
	var aC, b3, aD, O, b4, b5, b6, b7, P, Q, b8, b9, ca, cb, R, aE int32
	var cc, cd, g, ce, aF, cf, aG, cg, aH, S, ch, T, aI, ci, aJ, cj int32
	var ck, aK, cl, cm, aL, cn, aM, co, aN, U, cp, V, aO, cq, aP, cr int32
	var cs, aQ, ct, t, cu, o, cv, aR, cw, aS, cx, aT, W, cy, X, aU int32
	var cz, aV, cA, cB, aW, cC, E, h, cD, i, cE, aX, cF, aY, cG, aZ int32
	var Y, cH, Z, a0, cI, a1, cJ, cK, a2, cL, j, p, r, a3, cM, a4 int32
	var cN, a5, aa, cO, ab, a6, cP, a7, cQ, cR, a8, cS, a9, cT, ba, cU int32
	var bb, ac, cV, ad, bc, cW, bd, cX, cY, be, cZ, ae, c0, q, c1, bf int32
	var c2, bg, c3, bh, af, c4, ag, bi, c5, bj, c6, c7, bk, c8, k, u int32
	var c9, l, da, bl, db, bm, dc, bn, ah, dd, ai, bo, de, bp, df, dg int32
	var bq, dh, s, F, di, dj, dk, br, dl, dm, dn, G, do, dp, dq, bs int32
	var dr, ds, dt, bt, H, du, dv, dw, bu, dx, dy, dz, I, dA, dB, dC int32
	var bv, dD, dE, dF, w, x, dG, aj, dH, dI, dJ, dK, dL, ak, dM, dN int32
	var dO, dP, dQ, y, al, dR, dS, dT, dU, dV, dW, dX, dY, dZ, J, d0 int32
	var bw, d1, bx, am, d2, d3, d4, d5, an, ao, d6, d7, d8, d9, ap, by int32
	var ea, eb, ec, ed, bz, ee, ef, K, aq, eg, bA, ar, bB, eh, ei, L int32
	var ej, as, ek int32
	var bC int64
	_, _, _, _, _, _, _, _, _, _, _, _ = dj, dp, dv, dB, dI, dN, dU, dW, dY, ea, ec, ee
	bD = m.G0
	e = bD - 192
	m.G0 = e
	bE = *(*int32)(unsafe.Add(a, _consts[75]))
	if bE == 2 {
		as = e
		goto s
	}
	bF = Fn26563(m, 25709660)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		as = e
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	Fn26192(m, 13, 18032)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	f = Fn25472(m, 56)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if f == 0 {
		L = e
		goto e
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	N = f + 4
	Fn26436(m, N, 15835, 15836, at, e+12)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bK <= 0 {
		goto D
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au != 0 {
		goto F
	}
G:
	Fn24939(m, f)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	L = e
e:
	Fn26564(m, 25709660)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	as = L
s:
	ek = *(*int32)(unsafe.Add(a, _consts[76]))
	m.G0 = as + 192
	return ek
a:
	return 0
H:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = 18034
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bP <= 0 {
		goto I
	}
	bA = e
	ar = f
J:
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bB != 0 {
		goto K
	}
t:
	Fn24939(m, ar)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	L = bA
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 15819
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bL <= 0 {
		goto H
	}
	goto E
F:
	Fn26438(m, au)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto G
L:
	*(*int32)(unsafe.Add(a, _consts[76])) = aq
	L = K
	goto e
I:
	c = e
	n = f
	z = e + 22
	A = e + 134
	B = 0
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	d = c + 128
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	bR = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	if uint32(v) <= 65535 {
		goto N
	}
	if 1114111 < uint32(v) {
		goto O
	}
	bS = int32(uint32(v)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(bS)
	av = v&1023 | -9216
	aw = 8
	ax = 66
P:
	*(*uint16)(unsafe.Add(a, uint32(d+aw))) = uint16(av)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ax)
O:
	C = Fn26027(m, bQ)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if C == 0 {
		goto u
	}
	b = c + 80
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328680
	if C == ay {
		goto Q
	}
	bU = Fn26614(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU - 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bW = Fn26594(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bW
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	bX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bX < az {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = 0
	bZ = Fn26616(m, bY, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b1 = Fn26615(m, b0, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
v:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D <= b2 {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC < b3 {
		goto S
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 <= Q {
		aE = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = Fn27076(m, ca, Q)
	a = m.M
	R = cb
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aE = 1
T:
	if aE != 0 {
		goto x
	}
U:
	ea = Fn26917(m, b)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = Fn26714(m, d)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bz = B + 8
	if bz != 40 {
		B = bz
		goto M
	}
	K = c
	aq = n
V:
	eg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if eg <= 0 {
		goto L
	}
	bA = K
	ar = aq
	goto J
W:
	ee = Fn26714(m, d)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	K = c
	aq = n
	goto V
u:
	goto W
N:
	av = v
	aw = 6
	ax = 34
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bC = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bC
	goto v
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 1
	R = 0
	goto w
S:
	aD = 1
	O = aC + aD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = Fn26616(m, b4, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b7 = Fn26615(m, b6, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + aD
	R = 0
	goto w
x:
	cc = Fn26920(m, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	g = Fn26707(m, c+16, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if aF&1 != 0 {
		goto X
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if aG&1 != 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = base.I32_extend16_s(aF)
	if aH < 0 {
		goto Y
	}
	S = aH >> 5
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+136))
	T = base.I32_extend16_s(aG)
	if T < 0 {
		goto aa
	}
	aI = T >> 5
ab:
	if S != aI {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if T&2 != 0 {
		goto ac
	}
	aJ = ci
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ck&2 != 0 {
		goto ae
	}
	aK = cj
af:
	cl = Fn28009(m, aK, aJ, S<<1)
	a = m.M
	if cl == 0 {
		goto g
	}
f:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < cm {
		goto y
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if aL&1 != 0 {
		goto ag
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if aM&1 != 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aN = base.I32_extend16_s(aL)
	if aN < 0 {
		goto ah
	}
	U = aN >> 5
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = base.I32_extend16_s(aM)
	if V < 0 {
		goto aj
	}
	aO = V >> 5
ak:
	if U != aO {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if V&2 != 0 {
		goto al
	}
	aP = cq
am:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if cs&2 != 0 {
		goto an
	}
	aQ = cr
ao:
	ct = Fn28009(m, aQ, aP, U<<1)
	a = m.M
	if ct == 0 {
		goto b
	}
h:
	t = 0
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	o = Fn26443(m, cu, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if o == 0 {
		E = d
		h = t
		goto i
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if aR&1 != 0 {
		goto ap
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if aS&1 != 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = base.I32_extend16_s(aR)
	if aT < 0 {
		goto aq
	}
	W = aT >> 5
ar:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+136))
	X = base.I32_extend16_s(aS)
	if X < 0 {
		goto as
	}
	aU = X >> 5
at:
	if W != aU {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if X&2 != 0 {
		goto au
	}
	aV = cz
av:
	cA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if cB&2 != 0 {
		goto aw
	}
	aW = cA
ax:
	cC = Fn28009(m, aW, aV, W<<1)
	a = m.M
	if cC == 0 {
		E = d
		h = t
		goto i
	}
j:
	E = o
	h = o
i:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	i = Fn26443(m, cD, g)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if i == 0 {
		s = t
		goto k
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if aX&1 != 0 {
		goto ay
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if aY&1 != 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = base.I32_extend16_s(aX)
	if aZ < 0 {
		goto az
	}
	Y = aZ >> 5
aA:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = base.I32_extend16_s(aY)
	if Z < 0 {
		goto aB
	}
	a0 = Z >> 5
aC:
	if Y != a0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Z&2 != 0 {
		goto aD
	}
	a1 = cI
aE:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cK&2 != 0 {
		goto aF
	}
	a2 = cJ
aG:
	cL = Fn28009(m, a2, a1, Y<<1)
	a = m.M
	if cL == 0 {
		s = t
		goto k
	}
l:
	if h == 0 {
		bt = i
		goto aH
	}
	j = i
	p = h
	r = E
m:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if a3&1 != 0 {
		goto aI
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if a4&1 != 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a5 = base.I32_extend16_s(a3)
	if a5 < 0 {
		goto aJ
	}
	aa = a5 >> 5
aK:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = base.I32_extend16_s(a4)
	if ab < 0 {
		goto aL
	}
	a6 = ab >> 5
aM:
	if aa != a6 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ab&2 != 0 {
		goto aN
	}
	a7 = cP
aO:
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if cR&2 != 0 {
		goto aP
	}
	a8 = cQ
aQ:
	cS = Fn28009(m, a8, a7, aa<<1)
	a = m.M
	if cS == 0 {
		goto b
	}
n:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if a9&1 != 0 {
		goto aR
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if ba&1 != 0 {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = base.I32_extend16_s(a9)
	if bb < 0 {
		goto aS
	}
	ac = bb >> 5
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ad = base.I32_extend16_s(ba)
	if ad < 0 {
		goto aU
	}
	bc = ad >> 5
aV:
	if ac != bc {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ad&2 != 0 {
		goto aW
	}
	bd = cW
aX:
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if cY&2 != 0 {
		goto aY
	}
	be = cX
aZ:
	cZ = Fn28009(m, be, bd, ac<<1)
	a = m.M
	if cZ == 0 {
		goto b
	}
o:
	ae = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	q = Fn26443(m, c0, r)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if q == 0 {
		k = ae
		u = r
		goto p
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if bf&1 != 0 {
		goto a0
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if bg&1 != 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = base.I32_extend16_s(bf)
	if bh < 0 {
		goto a1
	}
	af = bh >> 5
a2:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ag = base.I32_extend16_s(bg)
	if ag < 0 {
		goto a3
	}
	bi = ag >> 5
a4:
	if af != bi {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ag&2 != 0 {
		goto a5
	}
	bj = c5
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if c7&2 != 0 {
		goto a7
	}
	bk = c6
a8:
	c8 = Fn28009(m, bk, bj, af<<1)
	a = m.M
	if c8 == 0 {
		k = ae
		u = r
		goto p
	}
q:
	k = q
	u = q
p:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	l = Fn26443(m, c9, j)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if bl&1 != 0 {
		goto a9
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if bm&1 != 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bn = base.I32_extend16_s(bl)
	if bn < 0 {
		goto ba
	}
	ah = bn >> 5
bb:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = base.I32_extend16_s(bm)
	if ai < 0 {
		goto bc
	}
	bo = ai >> 5
bd:
	if ah != bo {
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ai&2 != 0 {
		goto be
	}
	bp = de
bf:
	df = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if dg&2 != 0 {
		goto bg
	}
	bq = df
bh:
	dh = Fn28009(m, bq, bp, ah<<1)
	a = m.M
	if k == 0 {
		goto c
	}
	if base.B2i32(dh == 0) == 0 {
		j = l
		p = k
		r = u
		goto m
	}
c:
	s = i
k:
	if s|h == 0 {
		goto bi
	}
	if s == 0 {
		goto bj
	}
	if h != 0 {
		goto bk
	}
	bt = s
aH:
	H = Fn25472(m, 64)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if H != 0 {
		goto bl
	}
bm:
	bu = Fn25472(m, 64)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if bu == 0 {
		y = H
		goto d
	}
	dy = Fn26707(m, bu, d)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	w = H
	x = dy
r:
	if w == 0 {
		goto bn
	}
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = Fn25472(m, 64)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if aj != 0 {
		goto bo
	}
bp:
	Fn26445(m, dG, aj, w, c+12)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = Fn25472(m, 64)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if ak != 0 {
		goto bq
	}
br:
	Fn26445(m, dL, ak, x, c+12)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dQ <= 0 {
		goto g
	}
y:
	dU = Fn26714(m, g)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = Fn26917(m, b)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto u
g:
	dY = Fn26714(m, g)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J <= d0 {
		goto bs
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bw < d1 {
		goto bt
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d6 <= ao {
		by = 0
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
	d9 = Fn27076(m, d8, ao)
	a = m.M
	ap = d9
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	by = 1
bu:
	if by != 0 {
		goto x
	}
	goto U
X:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if cf&1 == 0 {
		goto f
	}
	goto g
Y:
	S = cg
	goto Z
aa:
	aI = ch
	goto ab
ac:
	aJ = A
	goto ad
ae:
	aK = g + 6
	goto af
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	goto y
C:
	dR = *(*int32)(unsafe.Add(a, uint32(al)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	m.T0[dS].(func(*base.Module, int32))(m, al)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto B
d:
	if y == 0 {
		goto B
	}
	al = y
	goto C
ag:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if cn&1 == 0 {
		goto h
	}
	goto b
ah:
	U = co
	goto ai
aj:
	aO = cp
	goto ak
al:
	aP = z
	goto am
an:
	aQ = c + 134
	goto ao
ap:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if cw&1 == 0 {
		goto j
	}
	E = d
	h = t
	goto i
aq:
	W = cx
	goto ar
as:
	aU = cy
	goto at
au:
	aV = A
	goto av
aw:
	aW = o + 6
	goto ax
bk:
	I = Fn25472(m, 64)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if I != 0 {
		goto bv
	}
bw:
	bv = Fn25472(m, 64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bv == 0 {
		y = I
		goto d
	}
	dE = Fn26707(m, bv, h)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	w = I
	x = dE
	goto r
ay:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if cF&1 == 0 {
		goto l
	}
	s = t
	goto k
az:
	Y = cG
	goto aA
aB:
	a0 = cH
	goto aC
aD:
	a1 = z
	goto aE
aF:
	a2 = i + 6
	goto aG
aI:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if cM&1 == 0 {
		goto n
	}
	goto b
aJ:
	aa = cN
	goto aK
aL:
	a6 = cO
	goto aM
aN:
	a7 = z
	goto aO
aP:
	a8 = p + 6
	goto aQ
aR:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if cT&1 == 0 {
		goto o
	}
	goto b
aS:
	ac = cU
	goto aT
aU:
	bc = cV
	goto aV
aW:
	bd = A
	goto aX
aY:
	be = j + 6
	goto aZ
a0:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if c2&1 == 0 {
		goto q
	}
	k = ae
	u = r
	goto p
a1:
	af = c3
	goto a2
a3:
	bi = c4
	goto a4
a5:
	bj = A
	goto a6
a7:
	bk = q + 6
	goto a8
a9:
	if k == 0 {
		goto c
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if db&1 == 0 {
		j = l
		p = k
		r = u
		goto m
	}
	goto c
z:
	if k != 0 {
		j = l
		p = k
		r = u
		goto m
	}
	goto c
ba:
	ah = dc
	goto bb
bc:
	bo = dd
	goto bd
be:
	bp = z
	goto bf
bg:
	bq = l + 6
	goto bh
bi:
	F = Fn25472(m, 64)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if F != 0 {
		goto bx
	}
by:
	br = Fn25472(m, 64)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if br == 0 {
		y = F
		goto d
	}
	dm = Fn26707(m, br, d)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	w = F
	x = dm
	goto r
bx:
	dj = Fn26707(m, F, g)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto by
bj:
	G = Fn25472(m, 64)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if G != 0 {
		goto bz
	}
bA:
	bs = Fn25472(m, 64)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if bs == 0 {
		y = G
		goto d
	}
	ds = Fn26707(m, bs, h)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	w = G
	x = ds
	goto r
bz:
	dp = Fn26707(m, G, g)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bA
bl:
	dv = Fn26707(m, H, bt)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto bm
bv:
	dB = Fn26707(m, I, s)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bw
bn:
	al = x
	goto C
bo:
	dI = Fn26707(m, aj, d)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto bp
bq:
	dN = Fn26707(m, ak, g)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 1
	ap = 0
	goto A
bt:
	bx = 1
	am = bw + bx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = Fn26616(m, d2, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = Fn26615(m, d4, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d5
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + bx
	ap = 0
	goto A
K:
	Fn26438(m, bB)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn26414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, a7, b, a8, aj, ak, Q, g, R, j, al, S, am, an, A, B int32
	var ao, ap, a9, aq, ar, T, h, U, k, as, V, at, au, C, D, av int32
	var aw, ba, W, f, e, E, F, ax, bb, bc, bd, be, bf, bg, G, ay int32
	var az, bh, aA, bi, aB, aC, l, X, bj, bk, bl, bm, bn, n, bo, bp int32
	var bq, br, bs, aD, aE, bt, H, o, Y, bu, bv, bw, bx, by, I, aF int32
	var bz, bA, bB, bC, bD, bE, bF, bG, aG, J, aH, bH, bI, bJ, bK, bL int32
	var p, bM, bN, bO, bP, bQ, K, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, q int32
	var cf, cg, ch, ci, cj, ck, cl, r, cm, cn, co, cp, cq, cr, L, aI int32
	var cs, ct, cu, cv, cw, s, cx, cy, cz, cA, cB, N, aJ, cC, cD, cE int32
	var cF, cG, t, cH, cI, cJ, cK, cL, cM, aK, Z, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aa, cY, d, cZ, i, O, aL, ab, c0, ac int32
	var aM, ad, ae, c1, aN, c2, aO, u, af, c3, aP, v, P, c4, c5, c6 int32
	var c7, c8, c9, da, aQ, db, dc, dd, ag, de, aR, aS, df, aT, dg, w int32
	var aU, dh, aV, di, aW, dj, dk, x, dl, aX, dm, aY, dn, aZ, do, dp int32
	var y, dq, a0, dr, a1, ds, dt, a2, du, a3, dv, ah, dw, ai, dx, a4 int32
	var a5, a6, c, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bm, br, bx, bC, bE, bK, bP, bT, bX, b5, cb, ci, cp, cA, cK
	_ = c7
	z = 0
	a7 = m.G0
	b = a7 - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	if l0 == z {
		goto c
	}
	a8 = Fn28015(m, l0, 9133855)
	a = m.M
	if a8 == 0 {
		goto c
	}
	aj = 9226972
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ak == 0 {
		goto q
	}
	Q = l0 + 1
	g = aj
	R = 8
	j = ak
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != al {
		A = g
		B = j
		goto g
	}
	if al == 0 {
		A = g
		B = j
		goto g
	}
	if R == 0 {
		A = g
		B = j
		goto g
	}
	S = 1
	am = g + S
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if an != 0 {
		Q = Q + S
		g = am
		R = R - S
		j = an
		goto r
	}
	A = am
	B = 0
g:
	ao = A
	ap = B
s:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap-a9 == 0 {
		goto c
	}
	aq = 9227075
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ar == 0 {
		goto t
	}
	T = l0 + 1
	h = aq
	U = 7
	k = ar
u:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if k != as {
		C = h
		D = k
		goto h
	}
	if as == 0 {
		C = h
		D = k
		goto h
	}
	if U == 0 {
		C = h
		D = k
		goto h
	}
	V = 1
	at = h + V
	au = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if au != 0 {
		T = T + V
		h = at
		U = U - V
		k = au
		goto u
	}
	C = at
	D = 0
h:
	av = C
	aw = D
v:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw-ba == 0 {
		goto c
	}
	W = 1
	f = 0
w:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	E = 40
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = E
	*(*uint16)(unsafe.Add(a, uint32(b)+284)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b + 285
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 229
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 173
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 117
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(e)
	if l0 == e {
		goto x
	}
	bg = Fn28022(m, l0)
	a = m.M
	G = Fn28010(m, l0, 47, bg+1)
	a = m.M
	ay = 47
	az = Fn28014(m, l0, ay)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bh == ay {
		goto y
	}
	aA = 0
z:
	if l0 != 0 {
		goto A
	}
	aB = 0
B:
	aC = 0
	if base.B2i32(G == aA)&base.B2i32(aB == aC) == aC {
		goto C
	}
	aD = 45
	aE = Fn28014(m, l0, aD)
	a = m.M
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bt == aD {
		goto D
	}
	H = 0
E:
	if H != 0 {
		goto F
	}
	if W == 0 {
		goto G
	}
	p = b + 52
	*(*int32)(unsafe.Add(a, uint32(p))) = l0
	if l0 == 0 {
		goto H
	}
	bM = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bM
I:
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bP = Fn25464(m, b+164, bN, bO, l5)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
d:
	K = l0
l:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bT = Fn25464(m, b+276, bR, bS, l5)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bX = Fn25464(m, b+220, bV, bW, l5)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b0 != 0 {
		goto J
	}
K:
	cd = Fn25467(m, b+276, 47, l5)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	q = b + 44
	*(*int32)(unsafe.Add(a, uint32(q))) = l2
	if l2 == 0 {
		goto L
	}
	cf = Fn28022(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cf
M:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ci = Fn25464(m, cd, cg, ch, l5)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn25467(m, b+220, 47, l5)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = b + 36
	*(*int32)(unsafe.Add(a, uint32(r))) = l2
	if l2 == 0 {
		goto N
	}
	cm = Fn28022(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cm
O:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	co = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cp = Fn25464(m, ck, cn, co, l5)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if l1 == 0 {
		goto m
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cr == 0 {
		goto m
	}
	L = b + 28
	aI = 9226930
	*(*int32)(unsafe.Add(a, uint32(L))) = aI
	cs = Fn28022(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cv = Fn25464(m, b+276, ct, cu, l5)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	s = b + 20
	*(*int32)(unsafe.Add(a, uint32(s))) = l1
	if l1 == 0 {
		goto P
	}
	cx = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cx
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cA = Fn25464(m, cv, cy, cz, l5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	N = b + 12
	aJ = 9226930
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	cC = Fn28022(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	cE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cF = Fn25464(m, b+220, cD, cE, l5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	t = b + 4
	*(*int32)(unsafe.Add(a, uint32(t))) = l1
	if l1 == 0 {
		goto R
	}
	cH = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cH
S:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cK = Fn25464(m, cF, cI, cJ, l5)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
m:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aK = cM + bZ + 1
	Z = Fn25792(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	cO = Fn28015(m, l1, 8544795)
	a = m.M
	if cO != 0 {
		goto e
	}
	cP = Fn28015(m, l2, 9182195)
	a = m.M
	if cP == 0 {
		goto i
	}
	cQ = Fn28015(m, l2, 8545228)
	a = m.M
	if cQ == 0 {
		goto i
	}
	cR = Fn28015(m, l2, 8545321)
	a = m.M
	if cR == 0 {
		goto i
	}
	cS = Fn28015(m, l2, 8545334)
	a = m.M
	if cS != 0 {
		goto e
	}
i:
	cT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cT {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, _consts[79]))
	if cU == 2 {
		goto n
	}
	cV = Fn26563(m, 25708496)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto n
	}
	cX = m.G0
	aa = cX - 16
	m.G0 = aa
	Fn26192(m, 24, 17633)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	d = Fn25472(m, 56)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if d == 0 {
		goto T
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, _consts[80])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 9
	O = 9058564
	Fn27800(m)
	a = m.M
	aL = Fn28014(m, O, 61)
	a = m.M
	if O == aL {
		goto U
	}
	ab = aL - O
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[81]))))
	if c0 != 0 {
		u = i
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[82]))
	if ac == 0 {
		u = i
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aM == 0 {
		u = i
		goto f
	}
	ad = aM
	ae = ac + 4
V:
	c1 = Fn28025(m, O, ad, ab)
	a = m.M
	if c1 == 0 {
		goto W
	}
X:
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aO != 0 {
		ad = aO
		ae = ae + 4
		goto V
	}
	u = i
f:
	af = u
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < c3 {
		goto o
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aP
	v = aa + 8
	if af != 0 {
		goto Z
	}
	P = 9357320
aa:
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if P == 0 {
		goto ab
	}
	c4 = Fn28022(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c4
ac:
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c7 = Fn25464(m, d, c5, c6, l5)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
o:
	m.G0 = aa + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, _consts[83])) = c9
	Fn26564(m, 25708496)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
ad:
	db = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < db {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, _consts[80]))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ag = dd
ae:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if de == 0 {
		goto e
	}
	aR = 9357320
	aS = Fn26415(m, aR, ag, aK, aR, l1, l2, l3, l4, b+332, l5)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if aS != 0 {
		c = aS
		goto b
	}
	aT = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aT < dg {
		c = aT
		goto b
	}
e:
	if K != 0 {
		goto af
	}
	w = 8719953
ag:
	aU = *(*int32)(unsafe.Add(a, _consts[84]))
	if aU == 2 {
		goto ah
	}
	x = aU
ai:
	if x&-3 != 0 {
		y = x
		goto k
	}
	if Z != 0 {
		goto aj
	}
	if f != 0 {
		y = x
		goto k
	}
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aY = Fn26415(m, dm, Z, aK, w, l1, l2, l3, l4, b+332, l5)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if aY != 0 {
		c = aY
		goto b
	}
	aZ = 0
	do = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aZ < do {
		c = aZ
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, _consts[84]))
	y = dp
k:
	if uint32(y) <= 1 {
		goto al
	}
	a2 = y
am:
	if a2 == 3 {
		goto an
	}
	ai = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ai < dx {
		c = ai
		goto b
	}
	a4 = ai
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if a5 <= 0 {
		goto ap
	}
	a6 = a5
aq:
	*(*int32)(unsafe.Add(a, uint32(l5))) = a6
	c = a4
b:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if dy != 0 {
		goto ar
	}
as:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if dB != 0 {
		goto at
	}
au:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if dE != 0 {
		goto av
	}
aw:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	if dH != 0 {
		goto ax
	}
p:
	m.G0 = b + 336
	return c
c:
	W = z
	f = 1
	goto w
q:
	ao = aj
	ap = 0
	goto s
t:
	av = aq
	aw = 0
	goto v
x:
	F = b + 100
	ax = 8719953
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	bb = Fn28022(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	be = Fn25464(m, b+164, bc, bd, l5)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		K = z
		goto l
	}
a:
	return 0
y:
	aA = az
	goto z
A:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aB = base.B2i32(bi == 47)
	goto B
C:
	if G != 0 {
		goto ay
	}
	n = b + 84
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	if l0 == 0 {
		goto az
	}
	bo = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bo
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = Fn25464(m, b+164, bp, bq, l5)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
ay:
	l = b + 92
	X = G + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X == 0 {
		goto aB
	}
	bj = Fn28022(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bj
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = Fn25464(m, b+164, bk, bl, l5)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
aB:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto aC
az:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto aA
D:
	H = aE
	goto E
F:
	o = b + 76
	Y = H + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y == 0 {
		goto aD
	}
	bu = Fn28022(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bu
aE:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = Fn25464(m, b+108, bv, bw, l5)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if W == 0 {
		goto aF
	}
	bE = Fn25464(m, b+164, l0, H-l0, l5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if G != 0 {
		goto aG
	}
	aG = bG
aH:
	K = aG
	goto l
aD:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	goto aE
aF:
	I = b + 68
	aF = 8719953
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	bz = Fn28022(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bC = Fn25464(m, b+164, bA, bB, l5)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
aG:
	aG = l0
	goto aH
G:
	J = b + 60
	aH = 8719953
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	bH = Fn28022(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bK = Fn25464(m, b+164, bI, bJ, l5)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	goto I
J:
	b1 = Fn25467(m, b+276, 47, l5)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	b5 = Fn25464(m, b1, b3, b4, l5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn25467(m, b+220, 47, l5)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cb = Fn25464(m, b7, b9, ca, l5)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	goto S
j:
	ag = 9357320
	goto ae
n:
	aQ = *(*int32)(unsafe.Add(a, _consts[83]))
	if aQ <= 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aQ
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	goto o
U:
	af = 0
	goto Y
aI:
	u = aN + 1
	goto f
W:
	aN = ad + ab
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if c2 == 61 {
		goto aI
	}
	goto X
Z:
	P = af
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto ac
af:
	w = K
	goto ag
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aV = Fn26416(m, f, dh, w, l1, l2, l3, l4, b+332, l5)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if aV != 0 {
		c = aV
		goto b
	}
	aW = 0
	dj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aW < dj {
		c = aW
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, _consts[84]))
	x = dk
	goto ai
aj:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aX = 0
	if f&base.B2i32(dl == aX) == aX {
		goto ak
	}
	y = x
	goto k
al:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	a0 = Fn26416(m, f, dq, w, l1, l2, l3, l4, b+332, l5)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if a0 != 0 {
		c = a0
		goto b
	}
	a1 = 0
	ds = *(*int32)(unsafe.Add(a, uint32(l5)))
	if a1 < ds {
		c = a1
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, _consts[84]))
	a2 = dt
	goto am
an:
	du = *(*int32)(unsafe.Add(a, uint32(b)+276))
	a3 = Fn26416(m, f, du, w, l1, l2, l3, l4, b+332, l5)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if a3 != 0 {
		c = a3
		goto b
	}
	ah = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if dw <= ah {
		a4 = ah
		goto ao
	}
	c = ah
	goto b
ap:
	a6 = 4
	goto aq
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn25474(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto as
at:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn25474(m, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto au
av:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn25474(m, dF)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aw
ax:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn25474(m, dI)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto p
	goto p
}
