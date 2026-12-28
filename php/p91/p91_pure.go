//go:build !arm64 && !amd64

package p91

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p90"
	"unsafe"
)

func Fn503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, ad, b, y, z, ae, af, ag, ah, A, ai, aj, B, C, ak, al int32
	var r, l, am, D, e, c, h, an, ao, ap, i, aq, E, ar, k, as int32
	var at, F, au, av, n, G, H, I, t, aw, J, K, L, N, u, ax int32
	var ay, az, aA, f, v, O, aB, aC, aD, w, aE, aF, aG, aH, aI, P int32
	var aJ, d, Q, g, aK, R, aL, aM, aN, p, aO, aP, aQ, S, aR, aS int32
	var aT, T, aU, aV, aW, U, s, aX, aY, aZ, V, a0, a1, a2, W, a3 int32
	var a4, a5, X, x, a6, o, a7, Y, Z, a8, a9, ba, bb, bc, bd, be int32
	var bf, j, bg, aa, ab int32
	var ac int64
	_ = bc
	q = 0
	ad = m.G0
	b = ad - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	y = 16
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	z = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+y))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 100
	af = Fn9560(m, ae, 8719087, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		goto h
	}
i:
	m.G0 = b + 112
	return
a:
	return
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if A < h {
		goto j
	}
	if B < 0 {
		goto k
	}
	if D < 0 {
		goto l
	}
	i = Fn542(m, ai)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if i == 0 {
		goto m
	}
	k = Fn15058(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k == 0 {
		goto n
	}
	if i == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	n = av & 983047
p:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	if base.B2i32(1 < uint32(n-6))&base.B2i32(2 <= uint32(n-65539)) == G {
		goto q
	}
	t = 0
	if i == t {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	J = aw
s:
	if J != 1018 {
		N = t
		u = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 9
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 73014444048
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(K)
	L = K
u:
	N = 16
	u = L
t:
	ax = Fn534(m, i, k, e+-40, e+-4, e+-8, e+-50, e+-12, e+-16, e+-49, 0, l, C, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == -1 {
		goto b
	}
	az = Fn535(m, i, k, e+-40, e+-56, e+-48, ah, A, am, D)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = f + 16
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = Fn15068(m, k, v+O, e+-44)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto v
	}
	Fn441(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a4&64 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	X = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto b
	}
	x = f
e:
	Fn9438(m, x)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	o = 0
c:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if a7 == 1 {
		goto w
	}
x:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if a9 == 1 {
		goto y
	}
z:
	bc = Fn15056(m, k)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15059(m, k)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn544(m, i)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = o
d:
	m.G0 = c - -64
	if j != 0 {
		goto A
	}
	ab = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	goto i
j:
	Fn11873(m, 8750295, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = h
	goto d
k:
	Fn11873(m, 8750221, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = h
	goto d
l:
	Fn11873(m, 8750263, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = h
	goto d
m:
	E = 0
	Fn8924(m, E, 2, 8696057, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = h
	goto d
n:
	Fn544(m, i)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = 0
	Fn8924(m, F, 2, 8434061, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = h
	goto d
o:
	n = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 9
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 73014444048
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(base.B2i32(n == 65539))
	I = base.B2i32(n == 7)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(base.B2i32(n == 65540))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(I)
	L = H
	goto u
r:
	J = 0
	goto s
v:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = aD + O
	if C&1 != 0 {
		goto C
	}
	aF = Fn7280(m, v, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aH&64 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	P = aI - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto f
	}
	Fn9438(m, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	d = aF
D:
	Q = 0
	if base.B2i32(r == Q)|(u^1) == Q {
		goto E
	}
	if r != 0 {
		goto F
	}
	if u == 0 {
		o = d
		goto c
	}
	V = 0
	Fn8924(m, V, 2, 8854182, V)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a1&64 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	W = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W == 0 {
		x = d
		goto e
	}
	goto b
C:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(v+w))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	d = f
	goto D
E:
	g = Fn9485(m, l&-8+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	R = g + 16
	aL = Fn15074(m, k, N, l, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 0 < aL {
		goto G
	}
	S = 0
	Fn8924(m, S, 2, 8925613, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aS&64 != 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	T = aT - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto g
	}
	Fn9438(m, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aV&64 != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aW - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		x = d
		goto e
	}
	goto b
G:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(R+l))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	p = *(*int32)(unsafe.Add(a, uint32(r)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aO != 0 {
		goto H
	}
	Fn11797(m, p+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	o = d
	goto c
H:
	Fn9637(m, p, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = d
	goto c
F:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aX != 0 {
		goto I
	}
	Fn11797(m, s+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	o = d
	goto c
I:
	Fn9632(m, s)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	o = d
	goto c
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Z != 0 {
		goto J
	}
K:
	Fn9438(m, Y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto x
J:
	base.MemoryFill(m, Y, int32(0), Z)
	goto K
y:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn9438(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bg&64 != 0 {
		goto L
	}
	aa = 262
M:
	ab = aa
	goto B
L:
	aa = 6
	goto M
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b5, b, ay, az, b6, g, aA, X, k, A, b7, aB, b8, Y, Z int32
	var aC, aD, aE, B, aF, C, aG, b9, ca, aH, aI, aJ, cb, aK, cc, cd int32
	var ce, cf, aL, aM, cg, aN, aO, ch, ci, cj, aP, c, ck, cl, h, aQ int32
	var aa, aR, aS, cm, aT, cn, co, d, aU, ab, cp, cq, aV, cr, cs, aW int32
	var ct, cu, cv, cw, cx, ac, cy, i, l, cz, n, r, s, aX, ad, D int32
	var o, cA, aY, aZ, a0, cB, cC, cD, a1, cE, ae, af, a2, a3, a4, E int32
	var x, ag, cF, cG, a5, cH, F, a6, cI, a7, ah, G, p, cJ, a8, a9 int32
	var ba, cK, cL, cM, bb, cN, ai, aj, bc, bd, be, H, y, ak, cO, cP int32
	var bf, cQ, I, bg, cR, bh, J, cS, K, q, cT, bi, bj, bk, cU, cV int32
	var cW, bl, cX, al, am, bm, bn, bo, L, z, an, cY, cZ, bp, c0, N int32
	var bq, c1, br, bs, c2, O, c3, c4, c5, bt, c6, c7, P, ao, c8, c9 int32
	var bu, da, Q, bv, db, bw, dc, dd, bx, by, bz, ap, bA, de, df, dg int32
	var bB, dh, di, R, aq, dj, dk, bC, dl, S, bD, dm, dn, do, dp, dq int32
	var dr, ds, dt, j, du, dv, t, dw, ar, dx, bE, T, as, dy, bF, dz int32
	var dA, bG, U, bH, dB, u, v, bI, dC, at, bJ, bK, dD, bL, dE, bM int32
	var bN, bO, V, bP, W, bQ, bR, bS, bT, bU, bV, e, f, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, au, av, aw, ax, dF int32
	var b4, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	_, _ = c6, dh
	w = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ay-3) <= 4294967293 {
		goto w
	}
	g = l0 + 48
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA == 8 {
		goto x
	}
	aH = aA
y:
	aI = aH & 255
	if aI != 6 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
A:
	h = 0
e:
	aQ = 1
	if ay == aQ {
		d = aQ
		goto f
	}
	aa = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR != 4 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	d = 0
f:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	if h != 0 {
		goto C
	}
	if ab == 0 {
		goto D
	}
	aW = ab + 16
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cu = Fn905(m, b+60, aW, aW+ct, 0, b+76, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = cx
F:
	if 0 <= ac {
		i = ac
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn9533(m, 1, 8958312, b+16)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
c:
	if h != 0 {
		goto g
	}
	Fn890(m, b+60)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
g:
	m.G0 = b + 80
	return
h:
	Fn9525(m, ax, av, 0, aw, au)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto g
w:
	az = 1
	Fn9524(m, az, 2)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		au = w
		av = w
		aw = 0
		ax = az
		goto h
	}
a:
	return
x:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == 0 {
		h = X
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if A == k {
		h = X
		goto e
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if b7&1 != 0 {
		goto G
	}
	aE = A
H:
	B = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = base.B2i32(B == k)
	if B == k {
		C = aF
		goto i
	}
	if B != 0 {
		aE = B
		goto H
	}
	C = aF
i:
	aG = C
I:
	if aG != 0 {
		goto J
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	aH = ca
	goto y
G:
	aB = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if aB == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+288))
	Y = b8
	Z = aB - 1
L:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	aD = base.B2i32(aC == k)
	if aC == k {
		C = aD
		goto i
	}
	if Z != 0 {
		Y = Y + 4
		Z = Z - 1
		goto L
	}
	C = aD
	goto i
K:
	aG = 0
	goto I
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	h = b9
	goto e
z:
	if aI == 4 {
		goto M
	}
	aK = 1
	cc = Fn9555(m, g, b+72, b+68, aK)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aL == 10 {
		goto N
	}
	aN = g
	aO = aL
O:
	switch aO&255 - 2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	case 8, 9, 13, 15:
		goto X
	case 10:
		goto Y
	case 11:
		goto Z
	case 12:
		goto aa
	case 14:
		goto ab
	case 16:
		goto ac
	case 17:
		goto ad
	default:
		aP = 8710061
	}
ae:
	c = aP
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	Fn9532(m, 1, 8681259, b+32)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	au = g
	av = 1
	aw = 0
	ax = aK
	goto h
M:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	h = aJ
	goto e
ac:
	aP = 8704188
	goto ae
Q:
	c = 8779819
	goto b
P:
	c = 8799752
	goto b
X:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c = 8493834
	goto b
ab:
	c = 8894789
	goto b
aa:
	c = 8890053
	goto b
U:
	c = 8414624
	goto b
Z:
	c = 8837936
	goto b
Y:
	c = 8838188
	goto b
W:
	c = 8868385
	goto b
T:
	c = 8757634
	goto b
S:
	c = 8493975
	goto b
R:
	c = 8459706
	goto b
V:
	ch = *(*int32)(unsafe.Add(a, uint32(aN)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	c = cj + 16
	goto b
N:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	aN = aM + 8
	aO = cg
	goto O
af:
	aT = 2
	cn = Fn9548(m, aa, b - -64, aT)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		au = aa
		av = aT
		aw = aS
		ax = 9
		goto h
	}
	d = 0
	goto f
B:
	aS = 1
	if aR != aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = 1
	goto f
d:
	if h == 0 {
		goto ag
	}
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	t = Fn9485(m, (du-int32(uint32(dv^-1)>>30)&1)<<4 - -64)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(t))) = b4
	ar = t + 16
	Fn11593(m, ar, j)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = bE
	T = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if T == bE {
		goto j
	}
	as = t + 48
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if dy&2 == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)+176))
	if bF == 0 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+bF)))
	bG = dA
ai:
	U = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = U + T<<4
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dB != 1 {
		goto aj
	}
	bO = T & 3
	if bO != 0 {
		goto ak
	}
	bU = as
	bV = U
al:
	if uint32((T-1)&268435455) < 3 {
		goto j
	}
	e = bU
	f = bV
am:
	dI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dJ
	bW = 24
	dK = *(*int64)(unsafe.Add(a, uint32(f+bW)))
	*(*int64)(unsafe.Add(a, uint32(e+bW))) = dK
	bX = 16
	dL = *(*int64)(unsafe.Add(a, uint32(f+bX)))
	*(*int64)(unsafe.Add(a, uint32(e+bX))) = dL
	bY = 40
	dM = *(*int64)(unsafe.Add(a, uint32(f+bY)))
	*(*int64)(unsafe.Add(a, uint32(e+bY))) = dM
	bZ = 32
	dN = *(*int64)(unsafe.Add(a, uint32(f+bZ)))
	*(*int64)(unsafe.Add(a, uint32(e+bZ))) = dN
	b0 = 48
	dO = *(*int64)(unsafe.Add(a, uint32(f+b0)))
	*(*int64)(unsafe.Add(a, uint32(e+b0))) = dO
	b1 = 56
	dP = *(*int64)(unsafe.Add(a, uint32(f+b1)))
	*(*int64)(unsafe.Add(a, uint32(e+b1))) = dP
	b2 = -64
	b3 = f - b2
	if b3 != bH {
		e = e - b2
		f = b3
		goto am
	}
j:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	goto g
s:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l < 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(n-8)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch l2 - 2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4, 5, 6, 7, 8, 9:
		goto as
	case 10:
		goto at
	default:
	}
	if d != 0 {
		goto au
	}
	D = l
av:
	o = Fn875(m, r, s, D)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(D) < uint32(aY) {
		goto aw
	}
	aZ = aY
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	a0 = 1
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
	if o == cB {
		E = a0
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = cC + cD
	if a1 == 0 {
		E = a0
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = cE
	af = a1 - 1
ay:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	a3 = base.B2i32(a2 == 0)
	if a2 != 0 {
		E = a3
		goto k
	}
	a4 = 1
	if af != 0 {
		ae = ae + a4
		af = af - a4
		goto ay
	}
	E = a3
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E != 0 {
		goto az
	}
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ag == 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = cF + cG
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a5+ag-1))))
	if cH != 0 {
		goto l
	}
	F = ag - 1
aB:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = F
	a6 = F - 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a5))))
	if cI != 0 {
		goto l
	}
	if F != 0 {
		F = a6
		goto aB
	}
l:
	goto d
C:
	cq = *(*int32)(unsafe.Add(a, uint32(h-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	aV = *(*int32)(unsafe.Add(a, uint32(h-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	ac = aV
	goto F
D:
	cr = Fn887(m, cp)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cr
	i = 0
	goto s
E:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 2, 8958312, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
at:
	dn = *(*int32)(unsafe.Add(a, uint32(n-12)))
	do = Fn858(m, r, s, b+56, dn, b+52, d, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do != -1 {
		goto d
	}
	goto c
aC:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aq == 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	bC = dj + dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bC+aq-1))))
	if dl != 0 {
		goto m
	}
	S = aq - 1
aD:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = S
	bD = S - 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bD+bC))))
	if dm != 0 {
		goto m
	}
	if S != 0 {
		S = bD
		goto aD
	}
m:
	goto d
as:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if d != 0 {
		goto aE
	}
	bA = l
aF:
	de = Fn883(m, r, s, b+56, bA)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		goto aC
	}
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	bB = 0
	dh = Fn10001(m, dg, bB, 8632812, bB)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto c
aq:
	if d == 0 {
		O = l
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(n-12)))
	bs = br + 10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	if uint32(br) < 2147483638 {
		O = bs
		goto u
	}
	Fn11873(m, 8843552, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto c
ap:
	if d == 0 {
		K = l
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n-12)))
	J = bh + i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if base.B2i32(0 <= J)&base.B2i32(uint32(bh) <= uint32(J)) != 0 {
		K = J
		goto v
	}
	Fn11873(m, 8843552, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto c
ao:
	if d != 0 {
		goto aG
	}
	G = l
aH:
	p = Fn906(m, r, s, G)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(G) < uint32(a8) {
		goto aI
	}
	a9 = a8
aJ:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	ba = 1
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	if p == cK {
		H = ba
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bb = cL + cM
	if bb == 0 {
		H = ba
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = cN
	aj = bb - 1
aK:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bd = base.B2i32(bc == 0)
	if bc != 0 {
		H = bd
		goto n
	}
	be = 1
	if aj != 0 {
		ai = ai + be
		aj = aj - be
		goto aK
	}
	H = bd
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H != 0 {
		goto aL
	}
aM:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ak == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	bf = cO + cP
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bf+ak-1))))
	if cQ != 0 {
		goto o
	}
	I = ak - 1
aN:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = I
	bg = I - 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bf))))
	if cR != 0 {
		goto o
	}
	if I != 0 {
		I = bg
		goto aN
	}
o:
	goto d
au:
	aX = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if uint32(i) < uint32(aX) {
		goto aO
	}
	ad = i
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	D = ad
	goto av
aO:
	ad = aX
	goto aP
aw:
	aZ = D
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	goto aA
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if uint32(i) < uint32(a7) {
		goto aQ
	}
	ah = i
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	G = ah
	goto aH
aQ:
	ah = a7
	goto aR
aI:
	a9 = G
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	goto aM
v:
	q = Fn899(m, r, s, K)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(K) < uint32(bi) {
		goto aS
	}
	bj = bi
aT:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bk = 1
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	if q == cU {
		L = bk
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bl = cV + cW
	if bl == 0 {
		L = bk
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = cX
	am = bl - 1
aU:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bn = base.B2i32(bm == 0)
	if bm != 0 {
		L = bn
		goto p
	}
	bo = 1
	if am != 0 {
		al = al + bo
		am = am - bo
		goto aU
	}
	L = bn
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L != 0 {
		goto aV
	}
aW:
	an = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if an == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	bp = cY + cZ
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+an-1))))
	if c0 != 0 {
		goto q
	}
	N = an - 1
aX:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	bq = N - 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+bp))))
	if c1 != 0 {
		goto q
	}
	if N != 0 {
		N = bq
		goto aX
	}
q:
	goto d
aS:
	bj = K
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	goto aW
u:
	c3 = Fn881(m, r, s, b+56, O)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto aY
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ao == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)))
	bu = c8 + c9
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bu+ao-1))))
	if da != 0 {
		goto r
	}
	Q = ao - 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
	bv = Q - 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bv+bu))))
	if db != 0 {
		goto r
	}
	if Q != 0 {
		Q = bv
		goto aZ
	}
r:
	if d == 0 {
		goto d
	}
	bw = 10
	dc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	bx = O - dd
	if uint32(bw) <= uint32(bx) {
		goto a0
	}
	by = bx
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O - by
	goto d
aY:
	c5 = *(*int32)(unsafe.Add(a, _consts[3]))
	bt = 0
	c6 = Fn10001(m, c5, bt, 8632827, bt)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
a0:
	by = bw
	goto a1
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if uint32(i) < uint32(bz) {
		goto a2
	}
	ap = i
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	bA = ap
	goto aF
a2:
	ap = bz
	goto a3
ag:
	Fn890(m, b+60)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ah
t:
	bG = j + 32
	goto ai
aj:
	u = as
	v = U
a4:
	bI = 4
	dC = *(*int32)(unsafe.Add(a, uint32(v+bI)))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	bJ = 8
	bK = *(*int32)(unsafe.Add(a, uint32(v+bJ)))
	*(*int32)(unsafe.Add(a, uint32(u+bJ))) = bK
	*(*int32)(unsafe.Add(a, uint32(u+bI))) = dC
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if bK&65280 != 0 {
		goto a5
	}
a6:
	bL = 12
	dE = *(*int32)(unsafe.Add(a, uint32(v+bL)))
	*(*int32)(unsafe.Add(a, uint32(u+bL))) = dE
	bM = 16
	bN = v + bM
	if bN != bH {
		u = u + bM
		v = bN
		goto a4
	}
	goto j
a5:
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = dD + 1
	goto a6
ak:
	V = as
	bP = bO
	W = U
a7:
	dG = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(V))) = dH
	bQ = 16
	bR = V + bQ
	bS = W + bQ
	bT = bP - 1
	if bT != 0 {
		V = bR
		bP = bT
		W = bS
		goto a7
	}
	bU = bR
	bV = bS
	goto al
}
func Fn1989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, a9, b, ba, bb, bc, bd, be, bf, bg, c, bh, bi, bj, ag, ah int32
	var bk, p, ai, aj, ak, C, al, j, am, an, ao, ap, D, E, F, q int32
	var G, aq, ar, H, I, as, at, J, au, av, aw, K, bl, ax, L, N int32
	var bm, ay, bn, bo, bp, az, aA, e, g, aB, r, aC, bq, br, aD, aE int32
	var O, aF, aG, aH, P, aI, aJ, aK, Q, aL, s, aM, R, bs, S, k int32
	var aN, t, aO, aP, u, aQ, l, T, v, w, U, bt, aR, bu, aS, bv int32
	var bw, bx, by, aT, bz, aU, V, aV, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, W, aW, X, h, Y, aX, i, f, Z, aY, bK, bL, bM, aZ int32
	var bN, a0, aa, a1, bO, x, y, ab, bP, bQ, a2, bR, bS, bT, bU, bV int32
	var a3, ac, a4, ad, a5, bW, bX, bY, bZ, a6, a7, b0, ae, af, b1, n int32
	var o, z, a8, b2, A, B int32
	_ = bC
	d = 0
	a9 = m.G0
	b = a9 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l3 <= d {
		A = b
		B = d
		goto d
	}
	if l4 <= 0 {
		A = b
		B = d
		goto d
	}
	ba = Fn1988(m, l0, b+44, b+40, b+28, b+20, b+16, b+36, b+32, b+12)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		n = b
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(bc-3) <= 1 {
		goto l
	}
	bf = Fn2106(m, l3, l4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = bf
m:
	if c == 0 {
		n = b
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = Fn1981(m, l0, c, base.B2i32(bh == 2))
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch bk - 2 {
	case 0, 2:
		goto n
	default:
		az = ah
		aA = ag
		e = d
		g = d
		aB = d
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = base.I32_div_s(l1, r)
	bq = Fn2055(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aD = base.I32_div_s(l2, r)
	aE = 0
	if aE < aD {
		goto p
	}
	O = aE
q:
	aF = l2 + l4
	aG = base.I32_div_s(aF, r)
	aH = az - 1
	if aG < aH {
		goto r
	}
	P = aH
s:
	if O <= P {
		goto t
	}
u:
	if e != 0 {
		goto v
	}
g:
	if g == 0 {
		o = b
		z = c
		goto h
	}
	Fn9438(m, g)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	o = b
	z = c
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a8 == 0 {
		A = o
		B = z
		goto d
	}
	Fn9438(m, a8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	A = o
	B = z
d:
	m.G0 = A + 48
	return B
c:
	o = n
	z = 0
	goto h
a:
	return 0
l:
	bd = Fn2107(m, l3, l4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = bd
	goto m
i:
	if af == 0 {
		n = ae
		goto c
	}
	Fn9438(m, af)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	n = ae
	goto c
j:
	Fn9438(m, a6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ae = b
	af = a7
	goto i
w:
	Fn2108(m, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a6 = N
	a7 = 0
	goto j
e:
	Fn2108(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	n = b
	goto c
n:
	p = ah * ag
	if 0 < p {
		goto x
	}
	aw = 1
y:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if bl != 0 {
		goto z
	}
	ax = K
A:
	L = ax * K
	if L <= 0 {
		goto e
	}
	N = Fn9498(m, L, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	ay = Fn9498(m, aw, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ay == 0 {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = bo
	aA = bp
	e = N
	g = ay
	aB = L
	goto o
x:
	ai = p & 3
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 4 <= uint32(p) {
		goto B
	}
	aq = aj
	ar = d
C:
	H = aq
	I = ar<<3 + ak + 4
	as = ai
D:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if H < at {
		goto E
	}
	J = H
F:
	au = as - 1
	if au != 0 {
		H = J
		I = I + 8
		as = au
		goto D
	}
	av = J
G:
	aw = av + 1
	goto y
B:
	C = aj
	al = d
	j = ak + 28
H:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j-8)))
	ao = *(*int32)(unsafe.Add(a, uint32(j-16)))
	ap = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if C < ap {
		goto I
	}
	D = C
J:
	if D < ao {
		goto K
	}
	E = D
L:
	if E < an {
		goto M
	}
	F = E
N:
	if F < am {
		goto O
	}
	q = F
P:
	G = al + 4
	if p&2147483644 != G {
		C = q
		al = G
		j = j + 32
		goto H
	}
	if ai == 0 {
		av = q
		goto G
	}
	aq = q
	ar = G
	goto C
I:
	D = ap
	goto J
K:
	E = ao
	goto L
M:
	F = an
	goto N
O:
	q = am
	goto P
E:
	J = at
	goto F
z:
	ax = K << 2
	goto A
p:
	O = aD
	goto q
r:
	P = aG
	goto s
t:
	aI = l1 + l3
	aJ = base.I32_div_s(aI, r)
	aK = aA - 1
	if aJ < aK {
		goto Q
	}
	Q = aK
R:
	aL = 0
	if aL < aC {
		goto S
	}
	s = aL
T:
	aM = 2
	R = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = R
	k = O
U:
	if s <= Q {
		goto V
	}
	a5 = S
W:
	if k != P {
		S = a5
		k = k + 1
		goto U
	}
	goto u
Q:
	Q = aJ
	goto R
S:
	s = aC
	goto T
V:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = aN * k
	aO = t + aN
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO < aP {
		goto X
	}
	u = aP
Y:
	aQ = S
	l = s
	T = s << (uint(aM) % 32)
Z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = v * l
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch bt - 2 {
	case 0, 2:
		goto aa
	default:
	}
	aR = v*k*U + w*(u-t)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if bu != 0 {
		goto ab
	}
	aS = aR
ac:
	bv = Fn2054(m, l0, aS+bq)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		W = aQ
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	Fn2104(m, 2, 8960624, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
ad:
	Fn2108(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if e != 0 {
		a6 = e
		a7 = g
		goto j
	}
	ae = b
	af = g
	goto i
X:
	u = aO
	goto Y
ae:
	a5 = ad
	goto W
k:
	if t < u {
		goto af
	}
	ad = W
ag:
	if l != Q {
		aQ = ad
		l = l + 1
		T = T + 4
		goto Z
	}
	goto ae
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aT = 3
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aU = bs + l<<(uint(aT)%32) + bz*k<<(uint(aT)%32)
	V = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	bA = Fn2055(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if aV != bA {
		goto ah
	}
ai:
	bE = Fn2053(m, g, V, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == V {
		goto aj
	}
ak:
	Fn2103(m, 8720879, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ad
ab:
	aS = aR << 2
	goto ac
ah:
	bC = Fn2054(m, l0, aV)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto ai
aj:
	bG = Fn13305(m, e, b+8, g, V)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		W = 0
		goto k
	}
	goto ak
af:
	aW = v + w
	if aW < U {
		goto al
	}
	X = U
am:
	h = t
	Y = W
an:
	if w < X {
		goto ao
	}
	ac = Y
ap:
	a4 = h + 1
	if a4 < u {
		h = a4
		Y = ac
		goto an
	}
	ad = ac
	goto ag
al:
	X = aW
	goto am
ao:
	aX = h - l2
	i = w
	f = Y
	Z = R - l1<<(uint(aM)%32) + v*T
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch bK - 2 {
	case 0, 2:
		goto ar
	default:
	}
	if aY != 0 {
		goto as
	}
	aZ = Fn2046(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aZ != -1 {
		goto at
	}
	a0 = 0
au:
	x = a0
	y = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	ab = y
av:
	if i < l1 {
		goto b
	}
	if aI <= i {
		goto b
	}
	if h < l2 {
		goto b
	}
	if i < 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bP <= i {
		goto b
	}
	if aF <= h {
		goto b
	}
	if h < 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bQ <= h {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if bR != 0 {
		goto aw
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+aX<<2)))
	*(*uint8)(unsafe.Add(a, uint32(bV+(R-l1)+i))) = uint8(a2)
b:
	a3 = i + 1
	if a3 < X {
		i = a3
		f = ab
		Z = Z + 4
		goto aq
	}
	ac = ab
	goto ap
ar:
	if aY != 0 {
		goto ax
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	x = bO
	y = f + 1
	goto f
as:
	bL = Fn2050(m, b+24, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		ab = f
		goto av
	}
	x = 0
	y = f
	goto f
at:
	a0 = aZ
	goto au
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(f+e)))
	a1 = 8
	x = int32(uint32((aa^base.I32_rotr(aa, int32(16)))&-16711936)>>(uint(a1)%32)) ^ base.I32_rotr(aa, a1)
	y = f + 4
	goto f
aw:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+aX<<2)))
	*(*int32)(unsafe.Add(a, uint32(bT+Z))) = a2
	goto b
v:
	Fn9438(m, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cn, b, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, co, cp, j, P int32
	var g, Q, k, R, l, S, n, T, U, V, o, W, X, Y, bf, Z int32
	var bg, aa, p, ab, cq, bh, cr, bi, bj, bk, bl, cs, ct, bm, bn, bo int32
	var bp, bq, br, bs, q, ac, c, ad, r, ae, h, af, s, ag, t, ah int32
	var u, ai, aj, ak, bt, al, bu, am, v, an, cu, ao, cv, bv, cw, bw int32
	var bx, ap, by, cx, cy, cz, bz, bA, bB, bC, bD, bE, bF, w, aq, d int32
	var ar, x, as, y, at, z, au, A, av, aw, ax, ay, az, bG, aA, bH int32
	var aB, B, aC, cA, aD, cB, bI, bJ, cC, bK, bL, bM, bN, cD, cE, cF int32
	var bO, bP, bQ, bR, bS, bT, bU, C, aE, e, aF, D, aG, i, aH, E int32
	var aI, F, aJ, G, aK, aL, aM, bV, aN, bW, aO, H, aP, cG, aQ, cH int32
	var bX, cI, bY, bZ, b0, b1, cJ, cK, cL, b2, b3, b4, b5, b6, b7, b8 int32
	var I, aR, f, aS, J, aT, K, aU, L, aV, aW, aX, aY, aZ, N, a0 int32
	var b9, a1, ca, a2, O, a3, cM, a4, cN, cb, cO, cc, cd, ce, cf, cP int32
	var cQ, cR, cg, ch, ci, cj, ck, cl, cm int32
	var cS, cT, cU, cV, cW, cX, cY int64
	cn = m.G0
	b = cn + -64
	m.G0 = b
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cY
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	P = a6
	Q = -16
	R = a8
	S = bb
	T = bd
	V = bc
	W = a5
	Y = a7
	Z = a9
	aa = be
	ab = ba
	j = P
	g = Q
	k = R
	l = S
	n = T
	U = V
	o = W
	X = Y
	bf = Z
	bg = aa
	p = ab
	for {
		cq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))))
		bh = 2
		cr = *(*int32)(unsafe.Add(a, uint32(b+cq<<(uint(bh)%32))))
		bi = cr + (l ^ (U ^ n) + bg)
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))))
		bk = 32
		bl = int32(int64(bi<<(uint(bj)%32))+int64(p)) + int32(uint32(bi)>>(uint(bk-bj)%32))
		cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))))
		ct = *(*int32)(unsafe.Add(a, uint32(b+cs<<(uint(bh)%32))))
		bm = ct + (bf + (k ^ (X | (j ^ -1)))) + 1352829926
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))))
		bo = int32(int64(bm<<(uint(bn)%32))+int64(o)) + int32(uint32(bm)>>(uint(bk-bn)%32))
		bp = 10
		bq = base.I32_rotl(X, bp)
		br = base.I32_rotl(U, bp)
		bs = g + 1
		if bs != 0 {
			P = bq
			Q = bs
			R = bo
			S = br
			T = bl
			V = n
			W = j
			Y = k
			Z = o
			aa = p
			ab = l
			j = P
			g = Q
			k = R
			l = S
			n = T
			U = V
			o = W
			X = Y
			bf = Z
			bg = aa
			p = ab
			continue
		}
		break
		break
	}
	ac = bq
	ad = 16
	ae = bo
	af = br
	ag = bl
	ah = k
	ai = l
	ak = n
	al = o
	am = p
	an = j
	q = ac
	c = ad
	r = ae
	h = af
	s = ag
	t = ah
	u = ai
	aj = ak
	bt = al
	bu = am
	v = an
	for {
		cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
		ao = 2
		cv = *(*int32)(unsafe.Add(a, uint32(b+cu<<(uint(ao)%32))))
		bv = int32(uint32(c)>>(uint(ao)%32)) & 1073741820
		cw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
		bw = cv + (q&(s^t) ^ t + bt) + cw
		bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
		ap = 32
		by = int32(int64(bw<<(uint(bx)%32))+int64(v)) + int32(uint32(bw)>>(uint(ap-bx)%32))
		cx = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
		cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
		cz = *(*int32)(unsafe.Add(a, uint32(b+cy<<(uint(ao)%32))))
		bz = cx + (cz + (h ^ r&(aj^h) + bu))
		bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
		bB = int32(int64(bz<<(uint(bA)%32))+int64(u)) + int32(uint32(bz)>>(uint(ap-bA)%32))
		bC = 10
		bD = base.I32_rotl(t, bC)
		bE = base.I32_rotl(aj, bC)
		bF = c + 1
		if bF != ap {
			ac = bD
			ad = bF
			ae = bB
			af = bE
			ag = by
			ah = s
			ai = h
			ak = r
			al = v
			am = u
			an = q
			q = ac
			c = ad
			r = ae
			h = af
			s = ag
			t = ah
			u = ai
			aj = ak
			bt = al
			bu = am
			v = an
			continue
		}
		break
		break
	}
	aq = bD
	ar = 32
	as = bB
	at = bE
	au = by
	av = h
	ax = r
	az = s
	aA = v
	aB = u
	aC = q
	w = aq
	d = ar
	x = as
	y = at
	z = au
	A = av
	aw = ax
	ay = az
	bG = aA
	bH = aB
	B = aC
	for {
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
		aD = 2
		cB = *(*int32)(unsafe.Add(a, uint32(b+cA<<(uint(aD)%32))))
		bI = -1
		bJ = int32(uint32(d)>>(uint(aD)%32)) & 1073741820
		cC = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[12])))
		bK = cB + (y ^ (z | (ay ^ bI)) + bG) + cC
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
		bM = 32
		bN = int32(int64(bK<<(uint(bL)%32))+int64(B)) + int32(uint32(bK)>>(uint(bM-bL)%32))
		cD = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14])))
		cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
		cF = *(*int32)(unsafe.Add(a, uint32(b+cE<<(uint(aD)%32))))
		bO = cD + (cF + (w ^ (x | (aw ^ bI)) + bH))
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
		bQ = int32(int64(bO<<(uint(bP)%32))+int64(A)) + int32(uint32(bO)>>(uint(bM-bP)%32))
		bR = 10
		bS = base.I32_rotl(ay, bR)
		bT = base.I32_rotl(aw, bR)
		bU = d + 1
		if bU != 48 {
			aq = bT
			ar = bU
			as = bQ
			at = bS
			au = bN
			av = w
			ax = x
			az = z
			aA = B
			aB = A
			aC = y
			w = aq
			d = ar
			x = as
			y = at
			z = au
			A = av
			aw = ax
			ay = az
			bG = aA
			bH = aB
			B = aC
			continue
		}
		break
		break
	}
	aE = bT
	aF = 48
	aG = bQ
	aH = bS
	aI = bN
	aJ = x
	aK = y
	aM = z
	aN = B
	aO = A
	aP = w
	C = aE
	e = aF
	D = aG
	i = aH
	E = aI
	F = aJ
	G = aK
	aL = aM
	bV = aN
	bW = aO
	H = aP
	for {
		cG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))))
		aQ = 2
		cH = *(*int32)(unsafe.Add(a, uint32(b+cG<<(uint(aQ)%32))))
		bX = int32(uint32(e)>>(uint(aQ)%32)) & 1073741820
		cI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[12])))
		bY = cH + (i ^ E&(aL^i) + bW) + cI
		bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
		b0 = 32
		b1 = int32(int64(bY<<(uint(bZ)%32))+int64(G)) + int32(uint32(bY)>>(uint(b0-bZ)%32))
		cJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[14])))
		cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
		cL = *(*int32)(unsafe.Add(a, uint32(b+cK<<(uint(aQ)%32))))
		b2 = cJ + (cL + (C&(D^F) ^ F + bV))
		b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
		b4 = int32(int64(b2<<(uint(b3)%32))+int64(H)) + int32(uint32(b2)>>(uint(b0-b3)%32))
		b5 = 10
		b6 = base.I32_rotl(aL, b5)
		b7 = base.I32_rotl(F, b5)
		b8 = e + 1
		if b8 != 64 {
			aE = b7
			aF = b8
			aG = b4
			aH = b6
			aI = b1
			aJ = D
			aK = i
			aM = E
			aN = H
			aO = G
			aP = C
			C = aE
			e = aF
			D = aG
			i = aH
			E = aI
			F = aJ
			G = aK
			aL = aM
			bV = aN
			bW = aO
			H = aP
			continue
		}
		break
		break
	}
	aR = b7
	aS = 64
	aT = b4
	aU = b6
	aV = b1
	aX = E
	aZ = D
	a0 = i
	a1 = H
	a2 = G
	a3 = C
	I = aR
	f = aS
	J = aT
	K = aU
	L = aV
	aW = aX
	aY = aZ
	N = a0
	b9 = a1
	ca = a2
	O = a3
	for {
		cM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))))
		a4 = 2
		cN = *(*int32)(unsafe.Add(a, uint32(b+cM<<(uint(a4)%32))))
		cb = int32(uint32(f)>>(uint(a4)%32)) & 1073741820
		cO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[12])))
		cc = cN + (K ^ (aY ^ L) + ca) + cO
		cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))))
		ce = 32
		cf = int32(int64(cc<<(uint(cd)%32))+int64(N)) + int32(uint32(cc)>>(uint(ce-cd)%32))
		cP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[14])))
		cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))))
		cR = *(*int32)(unsafe.Add(a, uint32(b+cQ<<(uint(a4)%32))))
		cg = cP + (cR + (J ^ (aW | (I ^ -1)) + b9))
		ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))))
		ci = int32(int64(cg<<(uint(ch)%32))+int64(O)) + int32(uint32(cg)>>(uint(ce-ch)%32))
		cj = 10
		ck = base.I32_rotl(aY, cj)
		cl = base.I32_rotl(aW, cj)
		cm = f + 1
		if cm != 80 {
			aR = cl
			aS = cm
			aT = ci
			aU = ck
			aV = cf
			aX = J
			aZ = L
			a0 = K
			a1 = O
			a2 = N
			a3 = I
			I = aR
			f = aS
			J = aT
			K = aU
			L = aV
			aW = aX
			aY = aZ
			N = a0
			b9 = a1
			ca = a2
			O = a3
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I + a5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ck + a6
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L + a7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cf + a8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N + a9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K + ba
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cl + bb
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J + bc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ci + bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + be
	base.MemoryFill(m, b, int32(0), int32(64))
	m.G0 = b - -64
	return
}
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	a := m.M
	var at, au, dG, t, av, dH, u, c, aw, ax, v, ay, az, aA, aB, aC int64
	var aD, dI, w, aE, aF, dJ, x, d, aG, aH, y, aI, aJ, aK, aL, aM int64
	var aN, dK, z, aO, aP, dL, A, e, aQ, aR, B, aS, aT, aU, aV, aW int64
	var aX, dM, C, aY, aZ, dN, D, f, a0, a1, E, a2, a3, a4, a5, a6 int64
	var a7, dO, F, a8, a9, dP, G, g, ba, bb, H, bc, bd, be, bf, bg int64
	var bh, dQ, I, bi, bj, dR, J, h, bk, bl, K, bm, bn, bo, bp, bq int64
	var br, dS, L, bs, bt, dT, N, i, bu, bv, O, bw, bx, by, bz, bA int64
	var bB, dU, P, bC, bD, dV, Q, j, bE, bF, R, bG, bH, bI, bJ, bK int64
	var dW, dX, dY, dZ, bL, bM, bN, bO, bP, bQ, d0, d1, d2, bR, d3, bS int64
	var bT, bU, bV, d4, S, bW, bX, d5, T, k, bY, bZ, U, b0, b1, b2 int64
	var b3, b4, b5, d6, V, b6, b7, d7, W, l, b8, b9, X, ca, cb, cc int64
	var cd, ce, d8, cf, d9, cg, ch, ea, Y, ci, cj, eb, Z, n, ck, cl int64
	var aa, cm, cn, co, cp, cq, cr, ec, ab, cs, ct, ed, ac, o, cu, cv int64
	var ad, cw, cx, cy, cz, cA, ee, cB, ef, cC, cD, eg, ae, cE, cF, eh int64
	var af, p, cG, cH, ag, cI, cJ, cK, cL, cM, cN, ei, ah, cO, cP, ej int64
	var ai, q, cQ, cR, aj, cS, cT, cU, cV, cW, ek, el, ak, al, cX, em int64
	var am, cY, cZ, en, an, r, c0, c1, ao, c2, c3, c4, c5, c6, c7, eo int64
	var ap, c8, c9, ep, aq, s, da, db, ar, dc, dd, de, df, dg, eq, dh int64
	var er, di, dj, dk, dl, dm, dn, do, dp int64
	var es, b, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, as int32
	at = 0
	es = m.G0
	b = es - 256
	m.G0 = b
	dq = b + 240
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = au ^ (dG - l4)
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	u = av ^ (dH + l4)
	c = 32
	aw = int64(uint64(u) >> (uint(c) % 64))
	ax = int64(uint64(t) >> (uint(c) % 64))
	v = 4294967295
	ay = u & v
	az = t & v
	aA = ay * az
	aB = int64(uint64(aA)>>(uint(c)%64)) + ay*ax
	aC = az*aw + aB&v
	*(*int64)(unsafe.Add(a, uint32(dq)+8)) = t*at + at*u + aw*ax + int64(uint64(aB)>>(uint(c)%64)) + int64(uint64(aC)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(dq))) = aA&v | aC<<(uint(c)%64)
	dr = b + 224
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	w = aD ^ (dI - l4)
	aE = 0
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	x = aF ^ (dJ + l4)
	d = 32
	aG = int64(uint64(x) >> (uint(d) % 64))
	aH = int64(uint64(w) >> (uint(d) % 64))
	y = 4294967295
	aI = x & y
	aJ = w & y
	aK = aI * aJ
	aL = int64(uint64(aK)>>(uint(d)%64)) + aI*aH
	aM = aJ*aG + aL&y
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = w*aE + aE*x + aG*aH + int64(uint64(aL)>>(uint(d)%64)) + int64(uint64(aM)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(dr))) = aK&y | aM<<(uint(d)%64)
	ds = b + 208
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	z = aN ^ (dK - l4)
	aO = 0
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	A = aP ^ (dL + l4)
	e = 32
	aQ = int64(uint64(A) >> (uint(e) % 64))
	aR = int64(uint64(z) >> (uint(e) % 64))
	B = 4294967295
	aS = A & B
	aT = z & B
	aU = aS * aT
	aV = int64(uint64(aU)>>(uint(e)%64)) + aS*aR
	aW = aT*aQ + aV&B
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = z*aO + aO*A + aQ*aR + int64(uint64(aV)>>(uint(e)%64)) + int64(uint64(aW)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(ds))) = aU&B | aW<<(uint(e)%64)
	dt = b + 192
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+56))
	C = aX ^ (dM - l4)
	aY = 0
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	D = aZ ^ (dN + l4)
	f = 32
	a0 = int64(uint64(D) >> (uint(f) % 64))
	a1 = int64(uint64(C) >> (uint(f) % 64))
	E = 4294967295
	a2 = D & E
	a3 = C & E
	a4 = a2 * a3
	a5 = int64(uint64(a4)>>(uint(f)%64)) + a2*a1
	a6 = a3*a0 + a5&E
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = C*aY + aY*D + a0*a1 + int64(uint64(a5)>>(uint(f)%64)) + int64(uint64(a6)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(dt))) = a4&E | a6<<(uint(f)%64)
	du = b + 176
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+72))
	F = a7 ^ (dO - l4)
	a8 = 0
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+64))
	G = a9 ^ (dP + l4)
	g = 32
	ba = int64(uint64(G) >> (uint(g) % 64))
	bb = int64(uint64(F) >> (uint(g) % 64))
	H = 4294967295
	bc = G & H
	bd = F & H
	be = bc * bd
	bf = int64(uint64(be)>>(uint(g)%64)) + bc*bb
	bg = bd*ba + bf&H
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = F*a8 + a8*G + ba*bb + int64(uint64(bf)>>(uint(g)%64)) + int64(uint64(bg)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(du))) = be&H | bg<<(uint(g)%64)
	dv = b + 160
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+88))
	I = bh ^ (dQ - l4)
	bi = 0
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+80))
	J = bj ^ (dR + l4)
	h = 32
	bk = int64(uint64(J) >> (uint(h) % 64))
	bl = int64(uint64(I) >> (uint(h) % 64))
	K = 4294967295
	bm = J & K
	bn = I & K
	bo = bm * bn
	bp = int64(uint64(bo)>>(uint(h)%64)) + bm*bl
	bq = bn*bk + bp&K
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = I*bi + bi*J + bk*bl + int64(uint64(bp)>>(uint(h)%64)) + int64(uint64(bq)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(dv))) = bo&K | bq<<(uint(h)%64)
	dw = b + 144
	br = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+104))
	L = br ^ (dS - l4)
	bs = 0
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+96))
	N = bt ^ (dT + l4)
	i = 32
	bu = int64(uint64(N) >> (uint(i) % 64))
	bv = int64(uint64(L) >> (uint(i) % 64))
	O = 4294967295
	bw = N & O
	bx = L & O
	by = bw * bx
	bz = int64(uint64(by)>>(uint(i)%64)) + bw*bv
	bA = bx*bu + bz&O
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = L*bs + bs*N + bu*bv + int64(uint64(bz)>>(uint(i)%64)) + int64(uint64(bA)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(dw))) = by&O | bA<<(uint(i)%64)
	dx = b + 128
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+120))
	P = bB ^ (dU - l4)
	bC = 0
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+112))
	Q = bD ^ (dV + l4)
	j = 32
	bE = int64(uint64(Q) >> (uint(j) % 64))
	bF = int64(uint64(P) >> (uint(j) % 64))
	R = 4294967295
	bG = Q & R
	bH = P & R
	bI = bG * bH
	bJ = int64(uint64(bI)>>(uint(j)%64)) + bG*bF
	bK = bH*bE + bJ&R
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = P*bC + bC*Q + bE*bF + int64(uint64(bJ)>>(uint(j)%64)) + int64(uint64(bK)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(dx))) = bI&R | bK<<(uint(j)%64)
	dW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+200))
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	bL = dW ^ P*Q + (dX ^ I*J + (dY ^ C*D + (au + av ^ (dZ ^ w*x)) ^ (aN + aP)) ^ (a7 + a9)) ^ (br + bt)
	bM = 37
	bN = 1609587791953885689
	bO = (int64(uint64(bL)>>(uint(bM)%64)) ^ bL) * bN
	bP = 32
	bQ = int64(uint64(bO)>>(uint(bP)%64)) ^ bO
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bR = base.I64_extend_i32_u(l2)
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	bS = d0 ^ L*N + (d1 ^ F*G + (d2 ^ z*A + (bR*-7046029288634856825 + (d3 ^ t*u) ^ (aD + aF)) ^ (aX + aZ)) ^ (bh + bj)) ^ (bB + bD)
	bT = (int64(uint64(bS)>>(uint(bM)%64)) ^ bS) * bN
	bU = int64(uint64(bT)>>(uint(bP)%64)) ^ bT
	if uint32(l2) < 160 {
		ak = bQ
		al = bU
	} else {
		dy = b + 112
		bV = *(*int64)(unsafe.Add(a, uint32(l1)+136))
		d4 = *(*int64)(unsafe.Add(a, uint32(l3)+11))
		S = bV ^ (d4 - l4)
		bW = 0
		bX = *(*int64)(unsafe.Add(a, uint32(l1)+128))
		d5 = *(*int64)(unsafe.Add(a, uint32(l3)+3))
		T = bX ^ (d5 + l4)
		k = 32
		bY = int64(uint64(T) >> (uint(k) % 64))
		bZ = int64(uint64(S) >> (uint(k) % 64))
		U = 4294967295
		b0 = T & U
		b1 = S & U
		b2 = b0 * b1
		b3 = int64(uint64(b2)>>(uint(k)%64)) + b0*bZ
		b4 = b1*bY + b3&U
		*(*int64)(unsafe.Add(a, uint32(dy)+8)) = S*bW + bW*T + bY*bZ + int64(uint64(b3)>>(uint(k)%64)) + int64(uint64(b4)>>(uint(k)%64))
		*(*int64)(unsafe.Add(a, uint32(dy))) = b2&U | b4<<(uint(k)%64)
		dz = b + 96
		b5 = *(*int64)(unsafe.Add(a, uint32(l1)+152))
		d6 = *(*int64)(unsafe.Add(a, uint32(l3)+27))
		V = b5 ^ (d6 - l4)
		b6 = 0
		b7 = *(*int64)(unsafe.Add(a, uint32(l1)+144))
		d7 = *(*int64)(unsafe.Add(a, uint32(l3)+19))
		W = b7 ^ (d7 + l4)
		l = 32
		b8 = int64(uint64(W) >> (uint(l) % 64))
		b9 = int64(uint64(V) >> (uint(l) % 64))
		X = 4294967295
		ca = W & X
		cb = V & X
		cc = ca * cb
		cd = int64(uint64(cc)>>(uint(l)%64)) + ca*b9
		ce = cb*b8 + cd&X
		*(*int64)(unsafe.Add(a, uint32(dz)+8)) = V*b6 + b6*W + b8*b9 + int64(uint64(cd)>>(uint(l)%64)) + int64(uint64(ce)>>(uint(l)%64))
		*(*int64)(unsafe.Add(a, uint32(dz))) = cc&X | ce<<(uint(l)%64)
		d8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		cf = d8 ^ V*W + bQ ^ (bV + bX)
		d9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
		cg = d9 ^ S*T + bU ^ (b5 + b7)
		if uint32(l2) < 192 {
			ak = cf
			al = cg
		} else {
			dA = b + 80
			ch = *(*int64)(unsafe.Add(a, uint32(l1)+168))
			ea = *(*int64)(unsafe.Add(a, uint32(l3)+43))
			Y = ch ^ (ea - l4)
			ci = 0
			cj = *(*int64)(unsafe.Add(a, uint32(l1)+160))
			eb = *(*int64)(unsafe.Add(a, uint32(l3)+35))
			Z = cj ^ (eb + l4)
			n = 32
			ck = int64(uint64(Z) >> (uint(n) % 64))
			cl = int64(uint64(Y) >> (uint(n) % 64))
			aa = 4294967295
			cm = Z & aa
			cn = Y & aa
			co = cm * cn
			cp = int64(uint64(co)>>(uint(n)%64)) + cm*cl
			cq = cn*ck + cp&aa
			*(*int64)(unsafe.Add(a, uint32(dA)+8)) = Y*ci + ci*Z + ck*cl + int64(uint64(cp)>>(uint(n)%64)) + int64(uint64(cq)>>(uint(n)%64))
			*(*int64)(unsafe.Add(a, uint32(dA))) = co&aa | cq<<(uint(n)%64)
			dB = b - -64
			cr = *(*int64)(unsafe.Add(a, uint32(l1)+184))
			ec = *(*int64)(unsafe.Add(a, uint32(l3)+59))
			ab = cr ^ (ec - l4)
			cs = 0
			ct = *(*int64)(unsafe.Add(a, uint32(l1)+176))
			ed = *(*int64)(unsafe.Add(a, uint32(l3)+51))
			ac = ct ^ (ed + l4)
			o = 32
			cu = int64(uint64(ac) >> (uint(o) % 64))
			cv = int64(uint64(ab) >> (uint(o) % 64))
			ad = 4294967295
			cw = ac & ad
			cx = ab & ad
			cy = cw * cx
			cz = int64(uint64(cy)>>(uint(o)%64)) + cw*cv
			cA = cx*cu + cz&ad
			*(*int64)(unsafe.Add(a, uint32(dB)+8)) = ab*cs + cs*ac + cu*cv + int64(uint64(cz)>>(uint(o)%64)) + int64(uint64(cA)>>(uint(o)%64))
			*(*int64)(unsafe.Add(a, uint32(dB))) = cy&ad | cA<<(uint(o)%64)
			ee = *(*int64)(unsafe.Add(a, uint32(b)+72))
			cB = ee ^ ab*ac + cf ^ (ch + cj)
			ef = *(*int64)(unsafe.Add(a, uint32(b)+88))
			cC = ef ^ Y*Z + cg ^ (cr + ct)
			if uint32(l2) < 224 {
				ak = cB
				al = cC
			} else {
				dC = b + 48
				cD = *(*int64)(unsafe.Add(a, uint32(l1)+200))
				eg = *(*int64)(unsafe.Add(a, uint32(l3)+75))
				ae = cD ^ (eg - l4)
				cE = 0
				cF = *(*int64)(unsafe.Add(a, uint32(l1)+192))
				eh = *(*int64)(unsafe.Add(a, uint32(l3)+67))
				af = cF ^ (eh + l4)
				p = 32
				cG = int64(uint64(af) >> (uint(p) % 64))
				cH = int64(uint64(ae) >> (uint(p) % 64))
				ag = 4294967295
				cI = af & ag
				cJ = ae & ag
				cK = cI * cJ
				cL = int64(uint64(cK)>>(uint(p)%64)) + cI*cH
				cM = cJ*cG + cL&ag
				*(*int64)(unsafe.Add(a, uint32(dC)+8)) = ae*cE + cE*af + cG*cH + int64(uint64(cL)>>(uint(p)%64)) + int64(uint64(cM)>>(uint(p)%64))
				*(*int64)(unsafe.Add(a, uint32(dC))) = cK&ag | cM<<(uint(p)%64)
				dD = b + 32
				cN = *(*int64)(unsafe.Add(a, uint32(l1)+216))
				ei = *(*int64)(unsafe.Add(a, uint32(l3)+91))
				ah = cN ^ (ei - l4)
				cO = 0
				cP = *(*int64)(unsafe.Add(a, uint32(l1)+208))
				ej = *(*int64)(unsafe.Add(a, uint32(l3)+83))
				ai = cP ^ (ej + l4)
				q = 32
				cQ = int64(uint64(ai) >> (uint(q) % 64))
				cR = int64(uint64(ah) >> (uint(q) % 64))
				aj = 4294967295
				cS = ai & aj
				cT = ah & aj
				cU = cS * cT
				cV = int64(uint64(cU)>>(uint(q)%64)) + cS*cR
				cW = cT*cQ + cV&aj
				*(*int64)(unsafe.Add(a, uint32(dD)+8)) = ah*cO + cO*ai + cQ*cR + int64(uint64(cV)>>(uint(q)%64)) + int64(uint64(cW)>>(uint(q)%64))
				*(*int64)(unsafe.Add(a, uint32(dD))) = cU&aj | cW<<(uint(q)%64)
				ek = *(*int64)(unsafe.Add(a, uint32(b)+40))
				el = *(*int64)(unsafe.Add(a, uint32(b)+56))
				ak = ek ^ ah*ai + cB ^ (cD + cF)
				al = el ^ ae*af + cC ^ (cN + cP)
			}
		}
	}
	dE = 16
	dF = b + dE
	as = l1 + l2
	cX = *(*int64)(unsafe.Add(a, uint32(as-8)))
	em = *(*int64)(unsafe.Add(a, uint32(l3)+111))
	am = cX ^ (em + l4)
	cY = 0
	cZ = *(*int64)(unsafe.Add(a, uint32(as-dE)))
	en = *(*int64)(unsafe.Add(a, uint32(l3)+103))
	an = cZ ^ (en - l4)
	r = 32
	c0 = int64(uint64(an) >> (uint(r) % 64))
	c1 = int64(uint64(am) >> (uint(r) % 64))
	ao = 4294967295
	c2 = an & ao
	c3 = am & ao
	c4 = c2 * c3
	c5 = int64(uint64(c4)>>(uint(r)%64)) + c2*c1
	c6 = c3*c0 + c5&ao
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = am*cY + cY*an + c0*c1 + int64(uint64(c5)>>(uint(r)%64)) + int64(uint64(c6)>>(uint(r)%64))
	*(*int64)(unsafe.Add(a, uint32(dF))) = c4&ao | c6<<(uint(r)%64)
	c7 = *(*int64)(unsafe.Add(a, uint32(as-24)))
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+127))
	ap = c7 ^ (eo + l4)
	c8 = 0
	c9 = *(*int64)(unsafe.Add(a, uint32(as-32)))
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+119))
	aq = c9 ^ (ep - l4)
	s = 32
	da = int64(uint64(aq) >> (uint(s) % 64))
	db = int64(uint64(ap) >> (uint(s) % 64))
	ar = 4294967295
	dc = aq & ar
	dd = ap & ar
	de = dc * dd
	df = int64(uint64(de)>>(uint(s)%64)) + dc*db
	dg = dd*da + df&ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap*c8 + c8*aq + da*db + int64(uint64(df)>>(uint(s)%64)) + int64(uint64(dg)>>(uint(s)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = de&ar | dg<<(uint(s)%64)
	eq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dh = eq ^ ap*aq + ak ^ (cX + cZ)
	er = *(*int64)(unsafe.Add(a, uint32(b)+24))
	di = er ^ am*an + al ^ (c7 + c9)
	dj = dh + di
	dk = 37
	dl = 1609587791953885689
	dm = (int64(uint64(dj)>>(uint(dk)%64)) ^ dj) * dl
	dn = 32
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(dm)>>(uint(dn)%64)) ^ dm
	do = di*-7046029288634856825 + (bR-l4)*-4417276706812531889 + dh*-8796714831421723037
	dp = (int64(uint64(do)>>(uint(dk)%64)) ^ do) * dl
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(dp)>>(uint(dn)%64)) ^ dp)
	m.G0 = b + 256
	return
}
func Fn2504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, aY, b, N, ah, aZ, ai, aj, a0, O, a1, a2, P, ak, al, am int32
	var a3, Q, R, S, T, a4, an, ao, a5, a6, o, c, e, U, a7, w int32
	var a8, a9, ap, ba, bb, V, i, W, x, aq, bc, y, ar, bd, as, at int32
	var X, au, Y, av, j, be, bf, bg, bh, bi, bj, z, Z, aw, ax, p int32
	var q, r, s, f, d, k, bk, ay, bl, aa, ab, az, aA, aB, A, aC int32
	var B, aD, l, bm, aE, bn, ac, ad, aF, aG, aH, C, aI, D, aJ, E int32
	var bo, bp, aK, F, bq, br, bs, bt, bu, bv, aL, bw, aM, aN, t, bx int32
	var aO, by, bz, aP, bA, bB, aQ, bC, bD, bE, bF, bG, G, H, I, bH int32
	var ae, bI, J, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, aR, bS, bT, aS int32
	var bU, bV, bW, bX, bY, g, bZ, b0, b1, b2, b3, b4, aT, b5, n, b6 int32
	var af, b7, b8, b9, ca, aU, aV, cb, cc, cd, K, L, u, ce, cf, cg int32
	var aW, ag, ch, ci, cj, v, ck, cl, cm int32
	var cn, co float64
	var aX int64
	_, _, _, _, _, _, _ = bs, bu, bM, bO, bQ, bV, cb
	h = 0
	aY = m.G0
	b = aY - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N-4) <= 4294967292 {
		goto s
	}
	ai = l0 + 48
	aj = 9
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a0 != 8 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(ai)))
	if N == 1 {
		goto u
	}
	if N != 3 {
		goto d
	}
	P = l0 + 80
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ak == 6 {
		goto v
	}
	if ak == 1 {
		goto d
	}
	al = 3
	am = Fn9542(m, P, al)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if am != 0 {
		ao = am
		goto h
	}
	Q = P
	R = 5
	S = aj
	T = al
i:
	Fn9525(m, S, T, 0, R, Q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(O)+16))
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	if d == k {
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bk&1 != 0 {
		goto w
	}
	aB = d
x:
	A = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = base.B2i32(A == k)
	if A == k {
		B = aC
		goto e
	}
	if A != 0 {
		aB = A
		goto x
	}
	B = aC
e:
	aD = B
y:
	if aD != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	if l != d {
		goto z
	}
A:
	E = 0
	bo = Fn2440(m, O, b+136, b+12, E)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != -1 {
		goto B
	}
	aM = E
	aN = E
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	K = aM
	L = E
	u = aN
k:
	if u != 0 {
		goto D
	}
l:
	if L == 0 {
		v = K
		goto m
	}
	aW = K
	ag = L
E:
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	m.T0[ci].(func(*base.Module, int32))(m, ag)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	v = aW
m:
	if v == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	m.T0[cl].(func(*base.Module, int32))(m, v)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
n:
	c = l0 - -64
	e = 2
	U = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch a7 - 1 {
	case 0:
		p = e
		q = c
		r = e
		s = U
		f = o
		goto c
	default:
	case 3:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	}
	bf = Fn11640(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto b
	}
G:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if bi != 0 {
		p = e
		q = c
		r = e
		s = 1
		f = o
		goto c
	}
	Fn2376(m, 1, 8391116)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	a5 = Fn2382(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	o = a5
	goto n
h:
	o = ao + 16
	goto n
v:
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if an == 0 {
		goto d
	}
	ao = an
	goto h
s:
	ah = 1
	Fn9524(m, ah, 3)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		Q = h
		R = h
		S = ah
		T = h
		goto i
	}
a:
	return
t:
	Q = ai
	R = 18
	S = aj
	T = 1
	goto i
u:
	a1 = Fn2382(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	p = 2
	q = 0
	r = 2
	s = h
	f = a1
	goto c
f:
	aw = -1
	if z == aw {
		goto I
	}
	ax = z & -129
J:
	p = Z
	q = c
	r = ax
	s = U
	f = o
	goto c
F:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(j+1) < 5 {
		goto K
	}
	if uint32(j-128) < 4 {
		z = j
		Z = j
		goto f
	}
	Fn2376(m, 1, 8890836)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if a8 != 2 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ap == 0 {
		p = e
		q = c
		r = e
		s = U
		f = o
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	V = 2
	i = h
	W = e
	x = bb
	aq = ap
M:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	switch bc {
	case 0:
		X = V
		au = i
		Y = W
		goto o
	default:
	case 4:
		goto N
	}
O:
	if i != 0 {
		goto P
	}
	ar = 8891536
Q:
	Fn2376(m, 1, ar)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
L:
	Fn2376(m, 1, 8504722)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	z = X
	Z = Y
	goto f
o:
	av = aq - 1
	if av != 0 {
		V = X
		i = au
		W = Y
		x = x + (ba<<1&8 ^ 24)
		aq = av
		goto M
	}
	goto R
p:
	if i != 0 {
		goto S
	}
	as = V
T:
	if i != 0 {
		goto U
	}
	at = y
V:
	X = as
	au = i + 1
	Y = at
	goto o
N:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(y+1) < 5 {
		goto p
	}
	if uint32(y-128) < 4 {
		goto p
	}
	goto O
P:
	ar = 8891606
	goto Q
S:
	as = y
	goto T
U:
	at = W
	goto V
K:
	z = j
	Z = j
	goto f
I:
	ax = aw
	goto J
W:
	Fn2376(m, 0, 8875055)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	if s != 0 {
		goto X
	}
	Fn25538(m, b+56, f)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aS = Fn22996(m, p, r, b+56)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn25523(m, b+56)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aS != 0 {
		g = aS
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2376(m, bX, 8495366)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	K = G
	L = 0
	u = H
	goto k
j:
	t = *(*int32)(unsafe.Add(a, uint32(O-8)))
	if t == 0 {
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+136))
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+48))
	aP = m.T0[bz].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cn = Fn22818(m, t, b+132)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = cn
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < aQ {
		goto Z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	G = aP
	H = bF
	goto q
w:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if ay == 0 {
		goto aa
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+288))
	aa = bl
	ab = ay - 1
ab:
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	aA = base.B2i32(az == k)
	if az == k {
		B = aA
		goto e
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab - 1
		goto ab
	}
	B = aA
	goto e
aa:
	aD = 0
	goto y
z:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bm&1 != 0 {
		goto ac
	}
	aH = d
ad:
	C = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(C == l)
	if C == l {
		D = aI
		goto g
	}
	if C != 0 {
		aH = C
		goto ad
	}
	D = aI
g:
	aJ = D
ae:
	if aJ == 0 {
		goto W
	}
	goto A
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if aE == 0 {
		goto af
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+288))
	ac = bn
	ad = aE - 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	aG = base.B2i32(aF == l)
	if aF == l {
		D = aG
		goto g
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad - 1
		goto ag
	}
	D = aG
	goto g
af:
	aJ = 0
	goto ae
B:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = Fn25405(m, 256)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if F != 0 {
		goto ah
	}
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aL <= 0 {
		G = aK
		H = F
		goto q
	}
	Fn2376(m, aL, 8621845)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aM = aK
	aN = F
	goto C
ah:
	Fn25538(m, b+56, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn23249(m, F, b+56, b+132)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn25523(m, b+56)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto ai
Y:
	Fn2376(m, 1, 8401199)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
Z:
	Fn2376(m, aQ, 8621880)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	v = aP
	goto m
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+68))
	m.T0[b0].(func(*base.Module, int32, int32))(m, g, H)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+92))
	m.T0[b3].(func(*base.Module, int32, int32))(m, g, G)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24307284
	co = *(*float64)(unsafe.Add(a, uint32(b)+136))
	b5 = m.G0
	n = b5 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(n))) = 23895588
	Fn22989(m, g, co, b+56, n)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.G0 = n + 16
	af = Fn2391(m, b+56, b+132)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if af == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if ca&64 != 0 {
		goto ak
	}
	aU = 262
al:
	aV = aU
am:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	cb = Fn26647(m, b+56)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aW = 0
	ag = g
	goto E
X:
	I = b + 120
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = bH + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = ae
	if ae == 0 {
		goto an
	}
	bI = Fn27955(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bI
ao:
	J = Fn25405(m, 360)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if J != 0 {
		goto ap
	}
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aR <= 0 {
		g = J
		goto r
	}
	Fn2376(m, aR, 8495332)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	K = G
	L = J
	u = H
	goto k
an:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	goto ao
ap:
	aX = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Fn26649(m, b+56, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn25538(m, b+12, f)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn24622(m, J, b+56, b+12, b+132)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn25523(m, b+12)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn26647(m, b+56)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto aq
aj:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2376(m, b8, 9163829)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aV = aT
	goto am
ak:
	aU = 6
	goto al
D:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	m.T0[cf].(func(*base.Module, int32))(m, u)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn2527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, aC, b, r, aD, s, aE, aF, E, F, aG, t, u, c, aH, aI int32
	var G, aJ, aK, aL, v, H, I, aM, J, aN, aO, w, n, aP, K, L int32
	var aQ, N, x, O, aR, aS, h, i, j, P, Q, R, S, aT, T, U int32
	var e, y, V, z, W, X, aU, Y, A, o, Z, aa, ab, ac, ad, ae int32
	var p, af, ag, ah, ai, aj, ak, al, aV, k, l, aW, am, aX, B, aY int32
	var an, aZ, ao, a0, d, a1, a2, a3, a4, a5, a6, a7, ap, aq, C, ar int32
	var a8, as, at, a9, ba, bb, bc, g, D, bd, be, au, bf, av, bg, bh int32
	var bi, bj, aw, bk, bl, bm, bn, bo, bp, ax, ay, az, bq, br, aA, bs int32
	var bt, bu, bv, bw, bx, by, bz, q, bA, bB, bC, bD, aB, bE, bF, bG int32
	var bH, bI int32
	_, _ = a6, bn
	f = 0
	aC = m.G0
	b = aC - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-5) <= 4294967292 {
		goto n
	}
	s = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE == 6 {
		goto o
	}
	E = 1
	F = Fn9542(m, s, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if F != 0 {
		t = F
		goto e
	}
	h = s
	i = E
	j = 4
c:
	P = h
	Q = i
	R = j
	S = 9
p:
	Fn9525(m, S, Q, 0, R, P)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
f:
	y = t + 16
	V = 0
	if c == V {
		goto q
	}
	z = V
r:
	W = y + z
	X = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if X < 0 {
		goto g
	}
	if X == 13 {
		goto s
	}
t:
	Y = z + 1
	if c != Y {
		z = Y
		goto r
	}
	A = c
h:
	if 0 <= A {
		goto u
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	Fn2363(m, b+28, b+24, y, c, b+12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < an {
		goto v
	}
	d = Fn2541(m, b+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < a2 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn26020(m, d, a3, a4, b+12)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if e < 0 {
		goto x
	}
	if e == 0 {
		goto y
	}
	ap = 1872
	aq = -1
z:
	C = e
A:
	ar = m.T0[ap].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ar != -1 {
		goto B
	}
	if 0 < C {
		goto C
	}
	Fn26024(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
y:
	g = 0
D:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c <= D {
		goto E
	}
	if D == 0 {
		goto F
	}
	if 0 <= D {
		goto G
	}
	bn = Fn26025(m, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bp == 0 {
		goto H
	}
	ax = 1871
	ay = 1
i:
	az = m.T0[ax].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if az == -1 {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = br + ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	if aA != 0 {
		goto i
	}
	Fn23931(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	q = az
j:
	if q < g {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = Fn2365(m, bD+g<<1, q-g, b+12)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aB == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e = U
	goto f
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == 0 {
		e = T
		goto f
	}
	U = T
	goto k
n:
	Fn9524(m, 2, 4)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		P = f
		Q = f
		R = f
		S = 1
		goto p
	}
a:
	return
e:
	u = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aH == 4 {
		goto L
	}
	G = 2
	aJ = Fn9548(m, u, b+20, G)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto l
	}
	h = u
	i = G
	j = f
	goto c
o:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aF
	goto e
l:
	if r == 2 {
		goto M
	}
	v = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H != 4 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	w = 0
m:
	if r != 4 {
		goto d
	}
	n = l0 + 96
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aP != 6 {
		goto O
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if N == 0 {
		goto d
	}
	x = N
P:
	O = 16
	aR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aS = Fn27955(m, x+O)
	a = m.M
	if aR == aS {
		goto d
	}
	h = n
	i = 4
	j = O
	goto c
L:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	goto l
M:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = aL
	goto k
Q:
	J = 3
	aN = Fn9548(m, v, b+16, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		h = v
		i = J
		j = I
		goto c
	}
	w = 0
	goto m
N:
	I = 1
	if H != I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	w = 1
	goto m
O:
	K = 4
	L = Fn9542(m, n, K)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if L != 0 {
		x = L
		goto P
	}
	h = n
	i = K
	j = 16
	goto c
q:
	A = c
	goto h
g:
	A = -1
	goto h
s:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	if aU == 10 {
		goto g
	}
	goto t
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = b + 24
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa <= c {
		goto R
	}
S:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al == 0 {
		goto T
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = Fn9485(m, k&-8+24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	am = l + 16
	if k != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(k+am))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
R:
	if e < 0 {
		goto W
	}
	if uint32(e) < uint32(c) {
		goto X
	}
	ae = c
Y:
	p = ae
Z:
	if o < 0 {
		goto aa
	}
	ai = c - p
	if o < ai {
		goto ab
	}
	aj = ai
ac:
	ak = aj
ad:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ak
	*(*int32)(unsafe.Add(a, uint32(Z))) = p + y
	goto S
W:
	ab = e + c
	ac = 0
	if ac < ab {
		goto ae
	}
	ad = ac
af:
	p = ad
	goto Z
ae:
	ad = ab
	goto af
X:
	ae = e
	goto Y
aa:
	af = c + o - p
	ag = 0
	if ag < af {
		goto ag
	}
	ah = ag
ah:
	ak = ah
	goto ad
ag:
	ah = af
	goto ah
ab:
	aj = o
	goto ac
T:
	Fn2376(m, 1, 8517069)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
U:
	base.MemoryCopy(m, am, al, k)
	goto V
v:
	*(*int32)(unsafe.Add(a, _consts[19])) = an
	Fn2372(m, 0, 9173030)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ao != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ai:
	Fn9438(m, ao)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto aj
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	a6 = Fn26025(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ap = 1871
	aq = 1
	goto z
B:
	as = C + aq
	if as != 0 {
		C = as
		goto A
	}
	g = ar
	goto D
C:
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if at != 0 {
		goto ak
	}
al:
	Fn23931(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bb = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	goto b
ak:
	Fn9438(m, at)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto al
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = Fn2365(m, bd+g<<1, be-g, b+12)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if av != 0 {
		goto am
	}
an:
	Fn23931(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if au == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	goto b
am:
	Fn9438(m, av)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto an
ao:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[19])) = bi
	Fn2372(m, 0, 9163941)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aw != 0 {
		goto ap
	}
aq:
	Fn23931(m, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bm = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bm
	goto b
ap:
	Fn9438(m, aw)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aq
H:
	Fn23931(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	q = 0
	goto j
G:
	ax = 1872
	ay = -1
	goto i
I:
	Fn23931(m, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if !(bu < 0) {
		by = *(*int32)(unsafe.Add(a, uint32(b)+24))
		q = by
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bx = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bx
	goto b
J:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bC = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	goto b
K:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[19])) = bH
	Fn2372(m, 0, 9163941)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, aL, b, C, ab, D, ac, ad, i, E, ae, q, aM, af, aN, ag int32
	var F, aO, ah, G, ai, aj, j, H, ak, r, aP, al, aQ, I, am, s int32
	var f, t, k, l, J, an, u, aR, ao, aS, K, ap, n, L, aq, v int32
	var aT, ar, aU, N, as, at, w, au, O, aV, av, aw, ax, P, ay, o int32
	var Q, az, x, aW, aA, aX, R, aB, g, aY, d, aZ, a0, aC, a1, a2 int32
	var a3, S, a4, a5, a6, aD, a7, a8, T, a9, ba, e, bb, aE, U, aF int32
	var y, bc, z, bd, be, bf, bg, A, V, bh, W, X, aG, Y, p, Z int32
	var aH, B, bi, aI, bj, aa, aJ, c, bk int32
	var h int64
	_ = aV
	aK = m.G0
	m.G0 = aK - 32
	aL = m.G0
	if aL < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch C {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		A = b
		goto c
	case 13:
		goto i
	default:
	}
	if C != 38 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = b + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = ai - aj
	if uint32(ah) < uint32(G+j) {
		goto k
	}
	I = G
	am = aj
l:
	if j != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2549
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2551
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + I
	c = ai
a:
	bk = m.G0
	m.G0 = bk + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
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
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
f:
	W = l1
	X = l1
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = W - X
	if uint32(aG) < uint32(Y+p) {
		goto w
	}
	aa = Y
	aJ = X
x:
	if p != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + aa
	c = W
	goto a
A:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	W = V
	X = bh
	goto v
c:
	V = A + 1
	if V != l2 {
		b = V
		goto g
	}
	goto A
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	o = b - ay
	if uint32(ax) < uint32(P+o) {
		goto B
	}
	R = P
	aB = ay
C:
	if o != 0 {
		goto D
	}
E:
	g = o + R
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aY == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aE) < uint32(g+3) {
		goto G
	}
	z = g
H:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z + 3
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bf, b, 45)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	A = b
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b + 1
	if uint32(l2) <= uint32(k) {
		goto I
	}
	n = k - t
	if uint32(s) < uint32(f+n) {
		goto J
	}
	N = f
	as = t
K:
	if n != 0 {
		goto L
	}
M:
	at = N + n
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	w = 10
	*(*uint8)(unsafe.Add(a, uint32(at-1))) = uint8(w)
	au = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = au
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aV = base.B2i32(O == w)
	if O == w {
		goto N
	}
	av = k
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = av
	if O == w {
		goto P
	}
	aw = b
Q:
	A = aw
	goto c
j:
	if C != 60 {
		A = b
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = b + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = ac - ad
	if uint32(ab) < uint32(D+i) {
		goto R
	}
	ag = ad
	F = D
S:
	if i != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2550
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = b
	c = ac
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = i + ab - E + 4096
	q = Fn3530(m, E, ae)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + ae
	af = q + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aN
	F = af
	goto S
b:
	return 0
T:
	base.MemoryCopy(m, F, ag, i)
	goto U
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = j + ah - H + 4096
	r = Fn3530(m, H, ak)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ak + r
	al = r + (G - H)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = al
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	I = al
	am = aQ
	goto l
m:
	base.MemoryCopy(m, I, am, j)
	goto n
I:
	l = b - t
	if uint32(s) < uint32(f+l) {
		goto V
	}
	K = f
	ap = t
W:
	if l != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2549
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + K
	c = k
	goto a
V:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = l + s - J + 4096
	u = Fn3530(m, J, an)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + an
	ao = u + (f - J)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ao
	ap = aS
	goto W
X:
	base.MemoryCopy(m, K, ap, l)
	goto Y
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = n + s - L + 4096
	v = Fn3530(m, L, aq)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + aq
	ar = v + (f - L)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	N = ar
	as = aU
	goto K
L:
	base.MemoryCopy(m, N, as, n)
	goto M
N:
	av = au
	goto O
P:
	aw = k
	goto Q
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = o + ax - Q + 4096
	x = Fn3530(m, Q, az)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = az + x
	aA = x + (P - Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aA
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = aA
	aB = aX
	goto C
D:
	base.MemoryCopy(m, R, aB, o)
	goto E
F:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	if g == aC {
		e = d
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a1&16 == 0 {
		goto ab
	}
	S = d
ac:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+44)))
	if a4&1 != 0 {
		goto ad
	}
	aD = S
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, l0, aD, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	if T != 0 {
		e = T
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ba != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	goto aa
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
	c = l2
	goto a
ab:
	Fn3365(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = a3
	goto ac
ad:
	Fn3366(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aD = a6
	goto ae
af:
	c = l2
	goto a
G:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = aE - U + 4099
	y = Fn3530(m, U, aF)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aF + y
	z = y + (g - U)
	goto H
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aH = p + aG - Z + 4096
	B = Fn3530(m, Z, aH)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B
	if B == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aH + B
	aI = B + (Y - Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aI
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aa = aI
	aJ = bj
	goto x
y:
	base.MemoryCopy(m, aa, aJ, p)
	goto z
}
func Fn3449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, aD, b, Y, Z, D, aa, i, E, ab, r, aE, ac, aF, ad, F int32
	var s, ae, aG, aH, aI, aJ, G, aK, aL, aM, af, aN, aO, d, aP, aQ int32
	var aR, t, f, u, j, k, H, ag, v, aS, ah, aT, I, ai, l, J int32
	var aj, w, aU, ak, aV, K, al, am, x, an, L, aW, ao, ap, aq, N int32
	var ar, n, O, as, y, aX, at, aY, P, au, o, aZ, p, a0, a1, a2 int32
	var a3, a4, a5, Q, a6, a7, a8, av, a9, ba, e, bb, bc, bd, aw, R int32
	var ax, z, be, A, bf, bg, bh, bi, B, S, bj, T, U, ay, V, q int32
	var W, az, C, bk, aA, bl, X, aB, c, bm int32
	var g, h int64
	_ = aW
	aC = m.G0
	m.G0 = aC - 32
	aD = m.G0
	if aD < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto e
	}
	b = l1
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch Y {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		B = b
		goto c
	case 13:
		goto h
	default:
	}
	if Y != 62 {
		B = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b - aa
	if uint32(Z) < uint32(D+i) {
		goto i
	}
	ad = aa
	F = D
j:
	if i != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = i + F
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ae
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ae
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aH&16 == 0 {
		goto m
	}
	G = s
n:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+44)))
	if aK&1 != 0 {
		goto o
	}
	af = G
p:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, l0, af, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto q
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aR
	c = b + 1
b:
	bm = m.G0
	m.G0 = bm + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
e:
	T = l1
	U = l1
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = T - U
	if uint32(ay) < uint32(V+q) {
		goto y
	}
	X = V
	aB = U
z:
	if q != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = q + X
	c = T
	goto b
C:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	T = S
	U = bj
	goto x
c:
	S = B + 1
	if S != l2 {
		b = S
		goto f
	}
	goto C
g:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b - ar
	if uint32(aq) < uint32(N+n) {
		goto D
	}
	P = N
	au = ar
E:
	if n != 0 {
		goto F
	}
G:
	o = n + P
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aZ == 1 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aw) < uint32(o+3) {
		goto I
	}
	A = o
J:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(bf)
	bg = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + 3
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bh, b, 45)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	B = b
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = b + 1
	if uint32(l2) <= uint32(j) {
		goto K
	}
	l = j - u
	if uint32(t) < uint32(f+l) {
		goto L
	}
	K = f
	al = u
M:
	if l != 0 {
		goto N
	}
O:
	am = K + l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = am
	x = 10
	*(*uint8)(unsafe.Add(a, uint32(am-1))) = uint8(x)
	an = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = an
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aW = base.B2i32(L == x)
	if L == x {
		goto P
	}
	ao = j
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ao
	if L == x {
		goto R
	}
	ap = b
S:
	B = ap
	goto c
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ab = i + Z - E + 4096
	r = Fn3530(m, E, ab)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + ab
	ac = r + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ac
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ad = aF
	F = ac
	goto j
a:
	return 0
k:
	base.MemoryCopy(m, F, ad, i)
	goto l
m:
	Fn3365(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = aJ
	goto n
o:
	Fn3366(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = aM
	goto p
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aQ == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
K:
	k = b - u
	if uint32(t) < uint32(f+k) {
		goto T
	}
	I = f
	ai = u
U:
	if k != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2600
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k + I
	c = j
	goto b
T:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ag = k + t - H + 4096
	v = Fn3530(m, H, ag)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + ag
	ah = v + (f - H)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	I = ah
	ai = aT
	goto U
V:
	base.MemoryCopy(m, I, ai, k)
	goto W
L:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = l + t - J + 4096
	w = Fn3530(m, J, aj)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + aj
	ak = w + (f - J)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ak
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ak
	al = aV
	goto M
N:
	base.MemoryCopy(m, K, al, l)
	goto O
P:
	ao = an
	goto Q
R:
	ap = j
	goto S
D:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = n + aq - O + 4096
	y = Fn3530(m, O, as)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = as + y
	at = y + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	P = at
	au = aY
	goto E
F:
	base.MemoryCopy(m, P, au, n)
	goto G
H:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a0 != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = o
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a3&16 == 0 {
		goto Z
	}
	Q = p
aa:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if a6&1 != 0 {
		goto ab
	}
	av = Q
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l0, av, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto ad
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bd
	c = l2
	goto b
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a1
	goto Y
Z:
	Fn3365(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = a5
	goto aa
ab:
	Fn3366(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = a8
	goto ac
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bc == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
I:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = aw - R + 4099
	z = Fn3530(m, R, ax)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	if z == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z + ax
	A = z + (o - R)
	goto J
y:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = q + ay - W + 4096
	C = Fn3530(m, W, az)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + az
	aA = C + (V - W)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aA
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = aA
	aB = bl
	goto z
A:
	base.MemoryCopy(m, X, aB, q)
	goto B
}
func Fn3900(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, d, c, T, f, U, t, i, V, u, k, W, v, l, X, w int32
	var H, Y, I, J, Z, aa, C, ab, n, ac, D, x, o, ad, y, p int32
	var ae, z, K, af, L, N, ag, ah, E, ai, q, aj, ak, al, O, A int32
	var F, r, am, an, ao, P, G, ap, Q, aq, ar, as, B, at, au, av int32
	var s, R, S, aw, g, h, j, b int32
	a = 0
	if l1 == a {
		goto q
	}
	d = l0 + l1
	c = l0
	T = a
	f = a
r:
	U = 1
	t = c + U
	i = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	if T&U == 0 {
		goto s
	}
	V = i - 65
	if uint32(V&255) < 26 {
		u = V
		goto c
	}
	if uint32((i-97)&255) <= 25 {
		goto t
	}
	if uint32((i-48)&255) <= 9 {
		goto u
	}
	switch i - 43 {
	case 0:
		u = 62
		goto c
	case 1:
		goto v
	case 2:
		goto w
	default:
		b = a
	}
a:
	return b
q:
	return 1
x:
	b = h ^ 1
	goto a
b:
	if uint32(g) < uint32(d) {
		c = g
		T = h
		f = j
		goto r
	}
	goto x
w:
	aw = 0
	if f&1 != 0 {
		b = a
		goto a
	}
	g = t
	h = aw
	j = aw
	goto b
i:
	if s == d {
		b = a
		goto a
	}
	R = 1
	S = int32(*(*uint8)(unsafe.Add(e, uint32(s))))
	if uint32((S-48)&255) < 10 {
		goto y
	}
	if uint32((S&223-65)&255) < 26 {
		goto z
	}
	switch S - 43 {
	case 0, 1:
		g = s
		h = R
		j = f
		goto b
	case 2:
		goto A
	default:
		b = a
		goto a
	}
B:
	B = t
C:
	at = int32(*(*uint8)(unsafe.Add(e, uint32(B))))
	if at == 38 {
		goto D
	}
	if 95 <= uint32((at-32)&255) {
		b = a
		goto a
	}
	au = B + 1
	if uint32(au) < uint32(d) {
		B = au
		goto C
	}
	return 1
s:
	if i == 38 {
		goto E
	}
	if 94 < uint32((i-32)&255) {
		b = a
		goto a
	}
	if uint32(t) < uint32(d) {
		goto B
	}
	return 1
E:
	av = c
	s = t
	goto i
c:
	if t == d {
		b = a
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(e, uint32(c)+1)))
	W = k - 65
	if uint32(W&255) < 26 {
		v = W
		goto d
	}
	if uint32((k-97)&255) <= 25 {
		goto F
	}
	if uint32((k-48)&255) <= 9 {
		goto G
	}
	switch k - 43 {
	case 0:
		v = 62
		goto d
	case 1:
		goto H
	default:
		b = a
		goto a
	}
t:
	u = i - 71
	goto c
u:
	u = i + 4
	goto c
v:
	u = 63
	goto c
d:
	if c+2 == d {
		b = a
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(e, uint32(c)+2)))
	X = l - 65
	if uint32(X&255) < 26 {
		w = X
		goto e
	}
	if uint32((l-97)&255) <= 25 {
		goto I
	}
	if uint32((l-48)&255) <= 9 {
		goto J
	}
	switch l - 43 {
	case 0:
		w = 62
		goto e
	case 1:
		goto K
	default:
		b = a
		goto a
	}
F:
	v = k - 71
	goto d
G:
	v = k + 4
	goto d
H:
	v = 63
	goto d
e:
	H = 255
	Y = v&H<<4 | u&H<<10
	I = w & H
	J = Y | int32(uint32(I)>>2)
	Z = 64512
	aa = J & Z
	if (f|base.B2i32(Y&Z == 56320))&1 == 0 {
		goto L
	}
	if (f^-1|base.B2i32(aa != 56320))&1 != 0 {
		b = a
		goto a
	}
j:
	if c+3 == d {
		b = a
		goto a
	}
	C = (f ^ 1) & base.B2i32(aa == 55296)
	ab = c + 4
	n = int32(*(*uint8)(unsafe.Add(e, uint32(c)+3)))
	ac = n - 65
	if uint32(ac&255) < 26 {
		x = ac
		goto f
	}
	if uint32((n-97)&255) <= 25 {
		goto M
	}
	if uint32((n-48)&255) <= 9 {
		goto N
	}
	switch n - 43 {
	case 0:
		x = 62
		goto f
	case 1:
		goto O
	case 2:
		goto P
	default:
		b = a
		goto a
	}
I:
	w = l - 71
	goto e
J:
	w = l + 4
	goto e
K:
	w = 63
	goto e
L:
	if J == 38 {
		goto j
	}
	if uint32((J-127)&65535) < 65441 {
		goto j
	}
	b = a
	goto a
f:
	if ab == d {
		b = a
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(e, uint32(c)+4)))
	ad = o - 65
	if uint32(ad&255) < 26 {
		y = ad
		goto g
	}
	if uint32((o-97)&255) <= 25 {
		goto Q
	}
	if uint32((o-48)&255) <= 9 {
		goto R
	}
	switch o - 43 {
	case 0:
		y = 62
		goto g
	case 1:
		goto S
	default:
		b = a
		goto a
	}
M:
	x = n - 71
	goto f
N:
	x = n + 4
	goto f
O:
	x = 63
	goto f
P:
	D = 0
	if C|base.B2i32(I&3 != D) == D {
		g = ab
		h = D
		j = D
		goto b
	}
	b = a
	goto a
g:
	if c+5 == d {
		b = a
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(e, uint32(c)+5)))
	ae = p - 65
	if uint32(ae&255) < 26 {
		z = ae
		goto h
	}
	if uint32((p-97)&255) <= 25 {
		goto T
	}
	if uint32((p-48)&255) <= 9 {
		goto U
	}
	switch p - 43 {
	case 0:
		z = 62
		goto h
	case 1:
		goto V
	default:
		b = a
		goto a
	}
Q:
	y = o - 71
	goto g
R:
	y = o + 4
	goto g
S:
	y = 63
	goto g
h:
	K = 255
	af = x&K<<8 | I<<14
	L = z & K
	N = af | y&K<<2 | int32(uint32(L)>>4)
	ag = 64512
	ah = N & ag
	if C|base.B2i32(af&ag == 56320) == 0 {
		goto W
	}
	if C^1|base.B2i32(ah != 56320) != 0 {
		b = a
		goto a
	}
k:
	if c+6 == d {
		b = a
		goto a
	}
	E = (C ^ 1) & base.B2i32(ah == 55296)
	ai = c + 7
	q = int32(*(*uint8)(unsafe.Add(e, uint32(c)+6)))
	aj = q - 65
	if uint32(aj&255) < 26 {
		O = aj
		goto l
	}
	if uint32((q-97)&255) <= 25 {
		goto X
	}
	ak = 255
	if uint32((q-48)&ak) <= 9 {
		goto Y
	}
	al = q - 43
	if 2 < uint32(al&255) {
		O = ak
		goto l
	}
	O = int32(base.Ui32(int32(16531262)) >> (uint(al<<3&248) % 32))
l:
	A = O & 255
m:
	if 252 <= uint32(A) {
		goto Z
	}
	if ai == d {
		b = a
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(e, uint32(c)+7)))
	am = r - 65
	if uint32(am&255) < 26 {
		P = am
		goto n
	}
	if uint32((r-97)&255) <= 25 {
		goto aa
	}
	an = 255
	if uint32((r-48)&an) <= 9 {
		goto ab
	}
	ao = r - 43
	if 2 < uint32(ao&255) {
		P = an
		goto n
	}
	P = int32(base.Ui32(int32(16531262)) >> (uint(ao<<3&248) % 32))
n:
	G = P & 255
o:
	if 251 < uint32(G) {
		b = a
		goto a
	}
	ap = A<<6 | L<<12
	Q = ap | G
	aq = 64512
	ar = Q & aq
	if E|base.B2i32(ap&aq == 56320) == 0 {
		goto ac
	}
	if E^1|base.B2i32(ar != 56320) != 0 {
		b = a
		goto a
	}
p:
	as = 1
	g = c + 8
	h = as
	j = (E ^ as) & base.B2i32(ar == 55296)
	goto b
T:
	z = p - 71
	goto h
U:
	z = p + 4
	goto h
V:
	z = 63
	goto h
W:
	if N&65535 == 38 {
		goto k
	}
	if uint32((N-127)&65535) < 65441 {
		goto k
	}
	b = a
	goto a
X:
	A = (q - 71) & 255
	goto m
Y:
	A = (q + 4) & 255
	goto m
Z:
	F = 0
	if E|(base.B2i32(L&15 != F)|base.B2i32(253 < uint32(A))) == F {
		g = ai
		h = F
		j = F
		goto b
	}
	b = a
	goto a
aa:
	G = (r - 71) & 255
	goto o
ab:
	G = (r + 4) & 255
	goto o
ac:
	if Q&65535 == 38 {
		goto p
	}
	if uint32((Q-127)&65535) < 65441 {
		goto p
	}
	b = a
	goto a
D:
	av = B
	s = B + 1
	goto i
y:
	g = s
	h = R
	j = f
	goto b
z:
	g = s
	h = R
	j = f
	goto b
A:
	g = av + 2
	h = 0
	j = f
	goto b
}
func Fn4877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aX, b, aY, d, X, aZ, l, n, o, Y, Z, aa, p, ab, q, r int32
	var a0, a1, s, t, u, ac, ad, ae, v, af, w, a2, ag, a3, a4, ah int32
	var ai, a5, a6, aj, a7, a8, a9, ba, bb, bc, x, y, bd, be, z, A int32
	var B, ak, al, am, C, an, D, ao, bf, ap, aq, bg, g, j, bh, E int32
	var F, G, ar, as, at, H, au, I, bi, bj, bk, bl, bm, J, bn, bo int32
	var av, bp, bq, aw, e, K, br, bs, L, N, O, ax, ay, az, P, aA int32
	var Q, aB, bt, aC, bu, bv, aD, aE, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, aF, f, bG, bH, bI, bJ, aG, R, S, T, aH, aI, aJ, U int32
	var aK, V, aL, bK, aM, aN, bL, bM, aO, bN, aP, aQ, k, bO, W, h int32
	var bP, aR, aS, bQ, aT, aU, i, bR, bS, bT, bU, bV, aV, aW, bW, c int32
	var bX, bY, bZ int64
	_, _, _, _, _, _, _, _, _ = a3, a9, bb, bi, bu, bA, bC, bL, bS
	aX = m.G0
	b = aX - 80
	m.G0 = b
	Fn4829(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if l4 != 0 {
		goto s
	}
t:
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	if d == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aZ != l1 {
		goto c
	}
	l = 0
	if l1 == l {
		q = l
		goto e
	}
	n = X + 16
	o = l0
	Y = l1
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z == aa {
		goto v
	}
	q = Z - aa
e:
	if q != 0 {
		goto c
	}
	if l2 == 0 {
		c = d
		goto a
	}
	if l3 == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+228)))
	if a0&1 == 0 {
		goto w
	}
	if r == 0 {
		goto f
	}
	ah = r
x:
	ai = 25545380
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = Fn11250(m, ai, a5, ah)
	a = m.M
	if a6 == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	a9 = Fn11310(m, ai, a7, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bb = Fn11290(m, 25545380, l2, l3, b - -64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = l2
	*(*int32)(unsafe.Add(a, _consts[26])) = l3
	c = d
a:
	m.G0 = b + 80
	return c
b:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto t
c:
	x = 0
	y = base.B2i32(l2 != x) & base.B2i32(l3 != x)
	if y == x {
		goto d
	}
	if d == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, _consts[26]))
	if l3 != bd {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, _consts[25]))
	z = 0
	if l3 == z {
		D = z
		goto h
	}
	A = l2
	B = be
	ak = l3
y:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if al == am {
		goto z
	}
	D = al - am
h:
	if D == 0 {
		g = d
		goto A
	}
g:
	ao = Fn11250(m, 25545380, l2, l3)
	a = m.M
	if ao == 0 {
		goto B
	}
	aq = ao
C:
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = bg
A:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l1 == bh {
		goto D
	}
E:
	if l4 != 0 {
		goto F
	}
G:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if bk != 0 {
		goto H
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+229)))
	if bl&1 != 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 0
	bn = Fn11308(m, 25545332, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn != 0 {
		c = J
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[25])) = 0
	av = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = av
	if l4 == av {
		c = J
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn9438(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = J
	goto a
v:
	p = 1
	ab = Y - p
	if ab != 0 {
		n = n + p
		o = o + p
		Y = ab
		goto u
	}
	q = l
	goto e
w:
	if r == l3 {
		goto J
	}
K:
	if l4 == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2 + 16
	ag = 0
	a3 = Fn11843(m, l4, ag, 9278815, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	c = ag
	goto a
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = 0
	if l3 == s {
		w = s
		goto i
	}
	t = a1
	u = l2
	ac = l3
M:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ad == ae {
		goto N
	}
	w = ad - ae
i:
	if w == 0 {
		ah = l3
		goto x
	}
	goto K
N:
	v = 1
	af = ac - v
	if af != 0 {
		t = t + v
		u = u + v
		ac = af
		goto M
	}
	w = s
	goto i
L:
	c = 0
	goto a
d:
	if l0 == 0 {
		goto O
	}
	if l1 == 0 {
		goto P
	}
	aw = Fn11250(m, 25545332, l0, l1)
	a = m.M
	if aw != 0 {
		goto Q
	}
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bF != 1 {
		goto j
	}
	aF = Fn11250(m, 25545656, l0, l1)
	a = m.M
	if aF == 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l3 == 0 {
		goto k
	}
	if l2 == 0 {
		goto k
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+228)))
	if bG&1 == 0 {
		goto R
	}
k:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = bH
	aW = bI
S:
	*(*int32)(unsafe.Add(a, _consts[23])) = f
	*(*int32)(unsafe.Add(a, _consts[25])) = aW
	*(*int32)(unsafe.Add(a, _consts[26])) = aV
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[24])) = bW
	c = f
	goto a
z:
	C = 1
	an = ak - C
	if an != 0 {
		A = A + C
		B = B + C
		ak = an
		goto y
	}
	D = z
	goto h
B:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bf != 1 {
		goto d
	}
	ap = Fn11250(m, 25545612, l2, l3)
	a = m.M
	if ap == 0 {
		goto d
	}
	aq = ap
	goto C
T:
	*(*int32)(unsafe.Add(a, _consts[25])) = l2
	*(*int32)(unsafe.Add(a, _consts[24])) = j
	*(*int32)(unsafe.Add(a, _consts[23])) = g
	*(*int32)(unsafe.Add(a, _consts[26])) = l3
	c = g
	goto a
D:
	E = 0
	if l1 == E {
		I = E
		goto l
	}
	F = j + 16
	G = l0
	ar = l1
U:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if as == at {
		goto V
	}
	I = as - at
l:
	if I == 0 {
		goto T
	}
	goto E
V:
	H = 1
	au = ar - H
	if au != 0 {
		F = F + H
		G = G + H
		ar = au
		goto U
	}
	I = E
	goto l
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 16
	bi = Fn11843(m, l4, 0, 9278815, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto G
H:
	c = 0
	goto a
I:
	c = 0
	goto a
O:
	c = 0
	goto a
P:
	c = 0
	goto a
Q:
	e = *(*int32)(unsafe.Add(a, uint32(aw)))
	if y != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[23])) = e
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[24])) = bE
	bX = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, _consts[26])) = base.I64_rotl(bX, int64(32))
	c = e
	goto a
W:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	if br&1 == 0 {
		goto Y
	}
	if K == 0 {
		goto m
	}
	aD = K
Z:
	aE = 25545380
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = Fn11250(m, aE, bw, aD)
	a = m.M
	if bx == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = Fn11310(m, aE, by, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bC = Fn11290(m, 25545380, l2, l3, b - -64)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto X
Y:
	if l3 == K {
		goto aa
	}
ab:
	aB = 0
	if l4 == aB {
		c = aB
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 16
	aC = 0
	bu = Fn11843(m, l4, aC, 9278815, b+32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	c = aC
	goto a
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = 0
	if l3 == L {
		Q = L
		goto n
	}
	N = bs
	O = l2
	ax = l3
ac:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ay == az {
		goto ad
	}
	Q = ay - az
n:
	if Q == 0 {
		aD = l3
		goto Z
	}
	goto ab
ad:
	P = 1
	aA = ax - P
	if aA != 0 {
		N = N + P
		O = O + P
		ax = aA
		goto ac
	}
	Q = L
	goto n
j:
	aO = Fn11250(m, 25545380, l0, l1)
	a = m.M
	if aO == 0 {
		goto ae
	}
	aQ = aO
af:
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, _consts[23])) = k
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[24])) = bO
	bY = *(*int64)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, _consts[26])) = base.I64_rotl(bY, int64(32))
	c = k
	goto a
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bJ == l3 {
		goto ag
	}
ah:
	aL = 0
	if l4 == aL {
		c = aL
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aM = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK + aM
	aN = 0
	bL = Fn11843(m, l4, aN, 9278815, b+aM)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	c = aN
	goto a
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = 0
	if l3 == R {
		V = R
		goto o
	}
	S = aG
	T = l2
	aH = l3
ai:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aI == aJ {
		goto aj
	}
	V = aI - aJ
o:
	if V == 0 {
		aV = l3
		aW = aG
		goto S
	}
	goto ah
aj:
	U = 1
	aK = aH - U
	if aK != 0 {
		S = S + U
		T = T + U
		aH = aK
		goto ai
	}
	V = R
	goto o
p:
	W = 0
	h = Fn8905(m, l0, W)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if h == 0 {
		c = W
		goto a
	}
	aR = Fn27955(m, h)
	a = m.M
	aS = Fn11250(m, 25545332, h, aR)
	a = m.M
	if aS == 0 {
		goto ak
	}
	aU = aS
al:
	i = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn9438(m, h)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if y != 0 {
		goto am
	}
q:
	*(*int32)(unsafe.Add(a, _consts[23])) = i
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[24])) = bU
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, _consts[26])) = base.I64_rotl(bZ, int64(32))
	c = i
	goto a
ae:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bN != 1 {
		goto p
	}
	aP = Fn11250(m, 25545612, l0, l1)
	a = m.M
	if aP == 0 {
		goto p
	}
	aQ = aP
	goto af
r:
	Fn9438(m, h)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	c = W
	goto a
ak:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bQ != 1 {
		goto r
	}
	aT = Fn11250(m, 25545656, h, aR)
	a = m.M
	if aT == 0 {
		goto r
	}
	aU = aT
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bS = Fn11290(m, 25545380, l2, l3, b - -64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto q
	goto q
}
func Fn5641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, af, c, ag, ah, ai, x, aj, ak, y, al, z, am, an, ao, ap int32
	var f, k, d, b, l, A, aq, ar, B, as, at, n, o, au, av, aw int32
	var ax, ay, C, D, az, aA, E, aB, aC, p, q, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, F, aM, G, aN, aO, aP, H, aQ, aR, r, s, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, I, a1, J, a2, a3, a4, K, a5 int32
	var a6, t, u, a7, a8, a9, ba, bb, bc, bd, be, bf, L, bg, N, bh int32
	var bi, bj, O, bk, bl, v, w, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var P, bv, Q, bw, bx, by, bz, bA, bB, bC, R, bD, S, bE, bF, g int32
	var T, bG, U, bH, V, bI, W, bJ, bK, bL, bM, bN, bO, h, X, bP int32
	var Y, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, i, Z, b1, aa int32
	var b2, j, ab, b3, ac, b4 int32
	var ad, ae int64
	var b5, b6, b7, b8 float64
	_, _, _ = an, bM, bS
	e = 0
	af = m.G0
	c = af - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ad
	*(*uint8)(unsafe.Add(a, uint32(c)+51)) = uint8(e)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	x = 16
	*(*int32)(unsafe.Add(a, uint32(c+x))) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c+24))) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c + 51
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c+36))) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 52
	aj = Fn9561(m, ah, l0+x, 9289442, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto l
	}
	y = ag - 83312
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(al) <= 1 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bS = Fn5439(m, bR, c+76, c+72)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+64))
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Fn5640(m, y, bV, b7, b8, bW, bX, bY, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if i == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Z&64 != 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto e
	}
	if Z&128 != 0 {
		goto n
	}
	Fn9438(m, i)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ab&64 != 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto b
	}
	if ab&128 != 0 {
		goto o
	}
	Fn9438(m, j)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	return
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if z == 0 {
		goto p
	}
	f = z
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d = m.G0
	b = d + -64
	m.G0 = b
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	A = Fn11253(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	ar = *(*int32)(unsafe.Add(a, _consts[30]))
	B = Fn11250(m, ar, 8554021, 20)
	a = m.M
	if B != 0 {
		goto r
	}
	n = 0
s:
	if n != 0 {
		goto t
	}
	o = 0
u:
	if o != 0 {
		goto v
	}
	C = A
w:
	D = Fn11250(m, C, k, f)
	a = m.M
	if D != 0 {
		goto x
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if bH == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bI - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
j:
	bL = *(*int32)(unsafe.Add(a, _consts[29]))
	bM = Fn9980(m, bL, 8597896, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	goto b
p:
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	an = Fn9980(m, am, 9287172, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	f = ap
	goto q
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if X&64 != 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = bP - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto c
	}
	if X&128 != 0 {
		goto y
	}
	Fn9438(m, h)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
z:
	Fn9438(m, g)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto d
r:
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	n = at
	goto s
t:
	o = n + 16
	goto u
v:
	au = *(*int32)(unsafe.Add(a, _consts[31]))
	av = Fn9494(m, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.T0[au].(func(*base.Module, int32, int32, int32))(m, 3, av, d+-16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = ay
	goto w
x:
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	aA = *(*int32)(unsafe.Add(a, _consts[30]))
	E = Fn11250(m, aA, 8437361, 22)
	a = m.M
	if E != 0 {
		goto A
	}
	p = 0
B:
	if p != 0 {
		goto C
	}
	q = 0
D:
	if q == 0 {
		goto f
	}
	aD = Fn11253(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	aF = *(*int32)(unsafe.Add(a, _consts[31]))
	aG = Fn9494(m, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.T0[aF].(func(*base.Module, int32, int32, int32))(m, 3, aG, d+-32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn5557(m, aJ, k, f, d+-48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if aL == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aM - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = *(*int32)(unsafe.Add(a, _consts[30]))
	H = Fn11250(m, aP, 8437333, 27)
	a = m.M
	if H != 0 {
		goto E
	}
	r = 0
F:
	if r != 0 {
		goto G
	}
	s = 0
H:
	if s == 0 {
		goto g
	}
	aS = Fn11253(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	aU = *(*int32)(unsafe.Add(a, _consts[31]))
	aV = Fn9494(m, s)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.T0[aU].(func(*base.Module, int32, int32, int32))(m, 3, aV, d+-32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn5557(m, aY, k, f, d+-56)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if a0 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	a4 = *(*int32)(unsafe.Add(a, _consts[30]))
	K = Fn11250(m, a4, 8459925, 25)
	a = m.M
	if K != 0 {
		goto I
	}
	t = 0
J:
	if t != 0 {
		goto K
	}
	u = 0
L:
	if u == 0 {
		goto h
	}
	a7 = Fn11253(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	a9 = *(*int32)(unsafe.Add(a, _consts[31]))
	ba = Fn9494(m, u)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.T0[a9].(func(*base.Module, int32, int32, int32))(m, 3, ba, d+-32)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn5558(m, bd, k, f, d+-60)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bf == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bg - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	bj = *(*int32)(unsafe.Add(a, _consts[30]))
	O = Fn11250(m, bj, 8733593, 19)
	a = m.M
	if O != 0 {
		goto M
	}
	v = 0
N:
	if v != 0 {
		goto O
	}
	w = 0
P:
	if w == 0 {
		goto i
	}
	bm = Fn11253(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	bo = *(*int32)(unsafe.Add(a, _consts[31]))
	bp = Fn9494(m, w)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.T0[bo].(func(*base.Module, int32, int32, int32))(m, 3, bp, d+-32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn5563(m, bs, k, f, d+-36, d+-40)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bu == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bv - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
i:
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5640(m, y, az, b5, b6, by, bz, bA, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if bC == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	S = bD - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T&64 != 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	U = bG - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto d
	}
	if T&128 == 0 {
		goto z
	}
	Fn27978(m, g)
	a = m.M
	goto d
A:
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	p = aC
	goto B
C:
	q = p + 16
	goto D
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	r = aR
	goto F
G:
	s = r + 16
	goto H
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	t = a6
	goto J
K:
	u = t + 16
	goto L
M:
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	v = bl
	goto N
O:
	w = v + 16
	goto P
y:
	Fn27978(m, h)
	a = m.M
	goto c
n:
	Fn27978(m, i)
	a = m.M
	goto e
o:
	Fn27978(m, j)
	a = m.M
	goto b
}
func Fn6518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, c, ac, ad, ae, af, ag, F, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, G, ar, as, at, au, av, aw, ax, i, ay, az, H, aA int32
	var b, I, v, J, w, h, aB, x, K, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, r, s, aL, t, aM, aN, aO, aP, y, f, z, j, A, k int32
	var B, L, p, aQ, aR, N, C, aS, l, D, E, aT, aU, aV, aW, q int32
	var aX, e, aY, aZ, O, P, Q, a0, a1, a2, a3, a4 int32
	var a5, R, S, u, T, n, U, V, o, W, X, Y, Z, aa, ab int64
	_, _, _ = aF, aQ, a2
	d = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g + -8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g + -12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g + -16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g + -4
	ad = Fn9560(m, ac, 8710251, g+-32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if F <= 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ak <= 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ao != 0 {
		goto l
	}
	Fn11863(m, 2, 8876846, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	G = aq
m:
	if uint32(G) <= 524287 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(au) <= 16777215 {
		goto o
	}
	i = Fn9468(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 433791696896
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	R = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aA = m.G0
	b = aA - 112
	m.G0 = b
	I = i + 16
	base.MemoryFill(m, I, int32(0), int32(102))
	S = 32768
	if uint64(R) <= uint64(S) {
		goto p
	}
	u = R
q:
	if uint64(base.I64_extend_i32_u(int32(uint32(H)>>5))) <= uint64(u) {
		goto r
	}
	V = int64(uint64(u) >> 6)
	o = 2
s:
	if int64(uint64(V)>>(uint(o-1)%64)) == 0 {
		goto t
	}
	if int64(uint64(V)>>(uint(o)%64)) == 0 {
		ab = o
		goto d
	}
	W = o + 2
	if W != 64 {
		o = W
		goto s
	}
	J = 63
u:
	w = J
	h = 1
v:
	Fn27474(m, b+80, 32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = b + 80
	K = b + 16
	if 63 < uint32(w) {
		e = d
		goto b
	}
	if 1073741823 < uint64(base.I64_extend_i32_u(h)<<3) {
		e = d
		goto b
	}
	aC = 14116
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(aC)
	aD = 36
	*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(b+20))) = uint8(aE)
	aF = 8389322
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(b+24))) = uint8(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(b+23))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(b+22))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(aK)
	r = b + 25
	if r == 0 {
		e = d
		goto b
	}
	s = b + 74
	if s == r {
		e = d
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h&63)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aL)
	t = s - r
	if t == 1 {
		e = d
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&63)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(aM)
	if t == 2 {
		e = d
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>12)&63)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(aN)
	if t == 3 {
		e = d
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>18)&63)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(aO)
	if t == 4 {
		e = d
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>24)&63)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(aP)
	y = b + 30
	if y == 0 {
		e = d
		goto b
	}
	z = y
	A = s - y
	B = d
	f = z
	j = A
	k = B
w:
	if 32 <= uint32(k) {
		goto x
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
	p = k + 1
	aQ = base.B2i32(32 <= uint32(p))
	if 32 <= uint32(p) {
		goto y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p+x))))
	N = aR<<8 | L
	C = k + 2
	if 32 <= uint32(C) {
		goto z
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C+x))))
	l = aS<<16 | N
	D = k + 3
	E = 1
e:
	if j == 0 {
		e = d
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l&63)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aT)
	if j == 1 {
		e = d
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&63)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(aU)
	if 32 <= uint32(p) {
		q = f + 2
		goto f
	}
	if j == 2 {
		e = d
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>12)&63)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(aV)
	if E == 0 {
		q = f + 3
		goto f
	}
	if j == 3 {
		e = d
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>18))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(aW)
	q = f + 4
f:
	if q != 0 {
		z = q
		A = f + j - q
		B = D
		f = z
		j = A
		k = B
		goto w
	}
	e = d
b:
	if e == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	aY = Fn27495(m, b+4, az, base.I32_wrap_i64(a5), b+16, I)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	O = b + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	if aY != 0 {
		Q = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
E:
	Q = -1
D:
	m.G0 = b + 112
	if Q != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+117)) = uint8(a4)
c:
	m.G0 = c - -64
	return
a:
	return
i:
	af = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn6476(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
j:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn6476(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
k:
	Fn9533(m, 3, 9211844, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn6476(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
l:
	G = F
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 524288
	Fn9533(m, 2, 8955406, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn6476(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16777216
	Fn9533(m, 3, 8955406, g+-48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn6476(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
d:
	J = base.I32_wrap_i64(ab)
	goto u
t:
	ab = o - 1
	goto d
g:
	Y = 1073741823
	Z = int64(uint64(int64(uint64(u)>>2)) >> (uint(base.I64_extend_i32_u(v)) % 64))
	if uint64(Y) <= uint64(Z) {
		goto G
	}
	aa = Z
H:
	w = v
	h = int32(uint32(base.I32_wrap_i64(aa)) >> 3)
	goto v
h:
	v = base.I32_wrap_i64(X)
	goto g
I:
	X = n - 1
	goto h
p:
	u = S
	goto q
r:
	T = base.I64_extend_i32_u(int32(uint32(H) >> 11))
	n = 2
J:
	if int64(uint64(T)>>(uint(n-1)%64)) == 0 {
		goto I
	}
	if int64(uint64(T)>>(uint(n)%64)) == 0 {
		X = n
		goto h
	}
	U = n + 2
	if U != 64 {
		n = U
		goto J
	}
	v = 63
	goto g
G:
	aa = Y
	goto H
x:
	if uint32(s) <= uint32(f) {
		e = d
		goto b
	}
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aX)
	e = K
	goto b
y:
	l = L
	D = p
	E = 0
	goto e
z:
	l = N
	D = C
	E = 0
	goto e
A:
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	goto E
B:
	Fn27978(m, P)
	a = m.M
	goto C
F:
	Fn9438(m, i)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[35]))
	a2 = Fn9980(m, a1, 8590594, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, aH, d, V, W, aI, h, X, aJ, I, aK, aL, Y, aM, aN, J int32
	var K, L, N, aO, f, Z, aP, aa, aQ, w, O, aR, aS, aT, P, ab int32
	var aU, x, ac, ad, b, aV, aW, aX, ae, af, y, ag, aY, aZ, a0, a1 int32
	var i, a2, z, a3, a4, a5, ah, a6, n, a7, ai, a8, j, a9, aj, ba int32
	var ak, bb, bc, bd, be, al, bf, am, an, k, bg, bh, ao, bi, bj, bk int32
	var ap, aq, ar, bl, as, bm, bn, bo, bp, bq, c, A, l, br, bs, at int32
	var o, B, Q, au, bt, bu, p, R, av, aw, ax, q, e, ay, bv, C int32
	var r, az, bw, D, E, aA, aB, s, t, bx, F, g, by, bz, bA, u int32
	var v, G, bB, bC, S, T, bD, aC, aD, U, aE, bE, bF, bG, bH, bI int32
	var aF, bJ, bK, bL, bM, aG, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	_, _, _, _, _ = bb, bd, bD, bF, bH
	H = 0
	aH = m.G0
	d = aH - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(V-3) <= 4294967293 {
		goto l
	}
	h = l0 + 48
	X = 9
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ != 7 {
		goto m
	}
	if V == 1 {
		goto f
	}
	I = l0 - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aK == 4 {
		goto n
	}
	Y = 2
	aM = Fn9548(m, I, d+44, Y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto f
	}
	J = X
	K = Y
	L = I
	N = 0
h:
	Fn9525(m, J, K, 0, N, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(Z) <= 1 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if w == 2 {
		goto p
	}
	switch w&-9 - 1 {
	case 0:
		k = 5637
		goto d
	case 1:
		goto q
	default:
	case 4:
		goto r
	case 5:
		goto s
	}
	k = 5643
d:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if bg == 0 {
		goto i
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bh&192 != 0 {
		goto i
	}
	ao = 1
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi == ao {
		ap = f
		aq = ao
		goto t
	}
i:
	bj = Fn11278(m, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = bj
	aq = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	as = bl<<5 + 32
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if bm&128 != 0 {
		goto u
	}
	bp = Fn9485(m, as)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = bp
v:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(A)+20))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if br&4 != 0 {
		goto w
	}
	if l == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ax = 0
	if l != 1 {
		goto y
	}
	s = ax
	t = aw
z:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bx == 0 {
		g = s
		goto c
	}
	F = c + s<<5
	bV = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(F))) = bX
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = s
	g = s + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c+g<<5)+8)) = 0
	Fn11744(m, c, g, 32, k, 5644)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	if bz != 0 {
		goto j
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bA == 0 {
		goto j
	}
	u = c
	v = c + 72
A:
	G = v - 40
	bB = m.T0[k].(func(*base.Module, int32, int32) int32)(m, u, G)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+24))
	T = *(*int32)(unsafe.Add(a, uint32(v-16)))
	bD = base.B2i32(uint32(T) < uint32(S))
	if uint32(T) < uint32(S) {
		goto C
	}
	aC = u
D:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(T) < uint32(S) {
		goto E
	}
	U = G
F:
	aE = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aE == 0 {
		goto G
	}
	bH = Fn11308(m, aD, aE)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
H:
	aF = aC
I:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bJ != 0 {
		u = aF
		v = v + 32
		goto A
	}
j:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+4)))
	if bL&128 != 0 {
		goto J
	}
	Fn9438(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
K:
	if aq == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bN + 1
	goto b
l:
	W = 1
	Fn9524(m, W, 2)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		J = W
		K = H
		L = H
		N = 0
		goto h
	}
a:
	return
m:
	J = X
	K = 1
	L = h
	N = 6
	goto h
n:
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aL
	goto f
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if aa&65280 == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
	goto b
p:
	O = 0
	Fn11252(m, d, Z, O, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn11253(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ab != 0 {
		goto L
	}
M:
	Fn11312(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
L:
	aU = *(*int32)(unsafe.Add(a, uint32(P)+16))
	x = O
	ac = ab
	ad = H
	b = aU
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aV&4 != 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = aX
	af = x
	y = aW
	ag = b + 24
P:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch aY {
	case 0:
		goto g
	default:
	case 6:
		goto Q
	}
	i = Fn11646(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = Fn11297(m, d, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if i == 0 {
		n = z
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a4&64 != 0 {
		n = z
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		n = z
		goto e
	}
	Fn9438(m, i)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	n = z
e:
	if n == 0 {
		goto g
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a7 != 10 {
		j = b
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a8 != 1 {
		j = b
		goto k
	}
	j = ai + 8
k:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if a9 != 0 {
		goto R
	}
S:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != 0 {
		goto T
	}
	bd = Fn11299(m, ak, ae, j)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
g:
	al = ac - 1
	if al != 0 {
		x = af
		ac = al
		ad = y
		b = ag
		goto N
	}
	goto M
O:
	ae = x
	af = x + 1
	y = ad
	ag = b + 16
	goto P
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = Fn11297(m, d, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = a0
	goto e
R:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
	goto S
T:
	bb = Fn11284(m, ak, y, j)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto g
r:
	k = 5642
	goto d
s:
	if w&8 != 0 {
		goto U
	}
	an = 5641
V:
	k = an
	goto d
q:
	if w&8 != 0 {
		goto W
	}
	am = 5639
X:
	k = am
	goto d
W:
	am = 5638
	goto X
U:
	an = 5640
	goto V
u:
	bn = Fn9436(m, as)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = bn
	goto v
w:
	if l == 0 {
		goto Y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)+16))
	at = 0
	o = at
	B = bs
	Q = at
Z:
	au = B + 8
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bt != 0 {
		goto aa
	}
	R = o
ab:
	av = Q + 1
	if uint32(av) < uint32(l) {
		o = R
		B = B + 16
		Q = av
		goto Z
	}
	g = R
	goto c
Y:
	g = 0
	goto c
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	p = c + o<<5
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(p))) = bO
	R = o + 1
	goto ab
x:
	g = 0
	goto c
y:
	q = ax
	e = aw
	ay = l & -2
ac:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bv != 0 {
		goto ad
	}
	r = q
ae:
	az = e + 32
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bw != 0 {
		goto af
	}
	E = r
ag:
	aA = e + 48
	aB = ay - 2
	if aB != 0 {
		q = E
		e = aA
		ay = aB
		goto ac
	}
	if l&1 == 0 {
		g = E
		goto c
	}
	s = E
	t = aA
	goto z
ad:
	C = c + q<<5
	bP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(C))) = bR
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = q
	r = q + 1
	goto ae
af:
	D = c + r<<5
	bS = *(*int64)(unsafe.Add(a, uint32(e+40)))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(D))) = bU
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	E = r + 1
	goto ag
B:
	aF = G
	goto I
C:
	aC = G
	goto D
E:
	U = u
	goto F
G:
	bE = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bF = Fn11311(m, aD, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto H
J:
	Fn27978(m, c)
	a = m.M
	goto K
}
func Fn7274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, W, l, k, y, X, t, Y, z, A, Z, aa, ab, B, f, ac int32
	var ad, n, ae, af, C, ag, g, b, ah, ai, aj, ak, al, am, D, an int32
	var ao, ap, E, aq, ar, as, o, at, au, F, av, h, c, aw, ax, ay int32
	var az, aA, aB, aC, G, aD, aE, aF, H, aG, aH, aI, p, aJ, aK, I int32
	var aL, i, d, aM, aN, aO, aP, aQ, aR, J, aS, aT, aU, K, aV, aW int32
	var L, aX, u, aY, v, q, r, aZ, N, a0, a1, a2, O, a3, w, a4 int32
	var a5, a6, s, a7, a8, P, a9, j, e, ba, bb, bc, bd, be, bf, Q int32
	var bg, bh, bi, R, bj, bk, S, T, U, V, bl int32
	var bm, bn, bo, bp, bq, br, bs int64
	_, _, _, _ = aj, az, aO, bc
	x = 0
	W = m.G0
	l = W - 16
	m.G0 = l
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto q
	}
	t = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 4 {
		goto r
	}
	A = 1
	Z = Fn9548(m, t, l+12, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		S = t
		T = 9
		U = A
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	B = ab
s:
	f = l0 - -64
	switch B - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
	}
	Fn9533(m, 1, 8470080, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	m.G0 = l + 16
	return
h:
	V = 0
	Fn9525(m, T, U, V, V, S)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
q:
	y = 1
	Fn9524(m, y, 2)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		S = x
		T = y
		U = x
		goto h
	}
a:
	return
r:
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	B = z
	goto s
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if k != 2 {
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a6 == 6 {
		goto y
	}
	P = Fn11641(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	j = P
i:
	e = Fn9461(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bb)
	br = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bs
	bc = Fn11408(m, e, j, 1, 64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if be&64 != 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = bf - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto j
	}
	Fn9438(m, j)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
j:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bh&64 != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	R = bi - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto c
	}
	Fn9438(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	goto b
u:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if aW != 0 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, _consts[40]))
	if v != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
d:
	if k != 2 {
		goto b
	}
	Fn11796(m, 25551864)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a2 == 1 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, _consts[39])) = O
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, _consts[41])) = a3
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, _consts[42])) = w
	if O&65280 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a4 + 1
	goto b
w:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if k != 2 {
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aI == 6 {
		goto C
	}
	I = Fn11641(m, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	i = I
k:
	d = Fn9460(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(aN)
	bp = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(d)+22)) = bq
	aO = Fn11408(m, d, i, 1, 64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto l
	}
	Fn9438(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
l:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	K = aU - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto e
	}
	Fn9438(m, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	goto b
v:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if k != 2 {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if as == 6 {
		goto D
	}
	F = Fn11641(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	h = F
m:
	c = Fn9460(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(ax)
	bo = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bo
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = ay
	az = Fn11408(m, c, h, 1, 64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aB&64 != 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	G = aC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto n
	}
	Fn9438(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
n:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aE&64 != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto f
	}
	Fn9438(m, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	goto b
t:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if k != 2 {
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad == 6 {
		goto E
	}
	C = Fn11641(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	g = C
o:
	b = Fn9460(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(ai)
	bm = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = bn
	aj = Fn11408(m, b, g, 1, 64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	D = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto p
	}
	Fn9438(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ao&64 != 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	E = ap - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto g
	}
	Fn9438(m, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto b
E:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ae&64 != 0 {
		g = n
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	g = n
	goto o
D:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if at&64 != 0 {
		h = o
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = au + 1
	h = o
	goto m
C:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aJ&64 != 0 {
		i = p
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
	i = p
	goto k
z:
	L = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	aX = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aX
	u = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	if L&65280 == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
	goto d
A:
	q = Fn27955(m, v)
	a = m.M
	r = Fn9485(m, q&-8+24)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	N = r + 16
	if q != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(q+N))) = uint8(a0)
	goto d
F:
	base.MemoryCopy(m, N, v, q)
	goto G
B:
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	goto b
y:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a7&64 != 0 {
		j = s
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a8 + 1
	j = s
	goto i
}
func Fn7983(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, T, b, x, y, U, s, V, W, z, A, X, t, Y, u, Z int32
	var aa, B, ab, ac, C, D, E, F, G, H, I, ad, c, ae, v, d int32
	var af, ag, e, ah, ai, aj, ak, f, al, am, g, an, ao, h, ap, aq int32
	var i, ar, as, j, at, au, av, J, aw, k, ax, ay, az, K, L, aA int32
	var aB, aC, aD, l, aE, aF, N, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, n, aS, aT, O, aU, aV, aW, aX, aY, o, aZ, a0, P int32
	var a1, a2, a3, a4, a5, p, a6, a7, Q, a8, a9, ba, bb, bc, q, bd int32
	var be, R, bf, bg, bh, bi, bj, r, bk, bl, S, bm, bn, bo, bp, bq int32
	var br int32
	_, _, _, _, _, _, _, _ = aC, aJ, aQ, aX, a4, bb, bi, bp
	w = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto g
	}
	s = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto h
	}
	z = 1
	A = Fn9542(m, s, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if A != 0 {
		t = A
		goto d
	}
	F = 9
	G = s
	H = z
	I = 4
i:
	Fn9525(m, F, H, 0, I, G)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
e:
	m.G0 = b + 32
	return
c:
	c = Fn7981(m, t+16, Y, b+7)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 <= v {
		goto k
	}
	J = Fn11253(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto n
	}
o:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aL == 1 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n != 0 {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		goto t
	}
u:
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 0 {
		goto v
	}
w:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		goto x
	}
y:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bk&64 != 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bl + 1
	S = 262
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, _consts[52]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+164))
	bp = Fn11284(m, bm, bo, b+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
a:
	Fn7980(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto e
f:
	F = C
	G = D
	H = E
	I = 0
	goto i
g:
	y = 1
	Fn9524(m, y, 2)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		C = y
		D = w
		E = w
		goto f
	}
b:
	return
d:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if x == 1 {
		goto c
	}
	u = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 4 {
		goto B
	}
	B = 2
	ab = Fn9548(m, u, b+28, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		goto c
	}
	C = 9
	D = u
	E = B
	goto f
h:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	t = W
	goto d
B:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
k:
	switch v {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn9533(m, 2, 8682190, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
J:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
I:
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ar&64 != 0 {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		goto M
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
G:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if an&64 != 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
F:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if al&64 != 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
E:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aj != 1 {
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto a
D:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
C:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 == 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ax&64 == 0 {
		goto Q
	}
	K = J
	L = 6
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	aA = *(*int32)(unsafe.Add(a, _consts[52]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	aC = Fn11284(m, K, aB, b+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto m
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = az
	L = 262
	goto R
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aE&64 != 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	N = 262
T:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, _consts[52]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+132))
	aJ = Fn11284(m, aG, aI, b+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto o
S:
	N = 6
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, _consts[52]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	aQ = Fn11284(m, aN, aP, b+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aS&64 != 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
	O = 262
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, _consts[52]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+140))
	aX = Fn11284(m, aU, aW, b+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto s
U:
	O = 6
	goto V
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aZ&64 != 0 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a0 + 1
	P = 262
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, _consts[52]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+148))
	a4 = Fn11284(m, a1, a3, b+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto u
W:
	P = 6
	goto X
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a6&64 != 0 {
		goto Y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a7 + 1
	Q = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, _consts[52]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+156))
	bb = Fn11284(m, a8, ba, b+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	goto w
Y:
	Q = 6
	goto Z
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bd&64 != 0 {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = be + 1
	R = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, _consts[52]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+160))
	bi = Fn11284(m, bf, bh, b+8)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto y
aa:
	R = 6
	goto ab
z:
	S = 6
	goto A
}
func Fn9568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, aE, b, U, aF, V, W, c, t, aG, aH, aI, u, e, X, Y int32
	var aJ, aK, aL, aM, aN, p, f, aO, Z, aa, aP, v, aQ, q, h, aR int32
	var ab, aS, aT, aU, aV, aW, ac, aX, w, aY, ad, aZ, ae, af, a0, a1 int32
	var r, x, ag, a2, y, a3, ah, a4, a5, a6, a7, i, a8, a9, ai, ba int32
	var z, bb, aj, bc, ak, al, bd, be, s, A, am, bf, B, bg, an, bh int32
	var bi, bj, bk, j, d, E, bl, bm, bn, bo, bp, bq, br, bs, g, bt int32
	var ao, bu, bv, bw, bx, C, by, ap, bz, bA, aq, bB, bC, bD, bE, F int32
	var bF, ar, bG, bH, bI, bJ, G, bK, as, bL, H, at, bM, bN, bO, bP int32
	var au, bQ, bR, bS, bT, bU, av, bV, bW, bX, bY, aw, bZ, b0, I, k int32
	var b1, b2, l, J, b3, K, b4, ax, b5, L, N, O, ay, b6, b7, b8 int32
	var b9, ca, cb, cc, az, cd, ce, P, n, cf, cg, o, Q, ch, R, ci int32
	var aA, cj, S, T, ck, aB, cl, cm, cn, co, cp, aC, cq, cr, aD int32
	var cs int64
	_, _, _, _ = bo, bN, bS, cq
	D = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if U == D {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = D
	W = U
	c = aF
	t = D
v:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aG&4 != 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = aI
	e = aH
	X = t
	Y = c + 24
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aJ == 0 {
		goto c
	}
	if e != 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if ay&8192 != 0 {
		goto z
	}
	if ay&32768 == 0 {
		goto A
	}
B:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(ca) {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if az != 0 {
		P = az
		goto k
	}
	cd = Fn11534(m, l0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	P = cd
k:
	n = Fn11302(m, P, u, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if cg == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ch != 10 {
		goto D
	}
	if Q != 1 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if aA&65280 == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	S = cj
	T = R
l:
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
c:
	aD = W - 1
	if aD != 0 {
		V = e
		W = aD
		c = Y
		t = X
		goto v
	}
b:
	m.G0 = b + 128
	return
w:
	u = t
	e = V
	X = t + 1
	Y = c + 16
	goto x
f:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cn & -3
	Fn11796(m, g)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cp
	cs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(g))) = cs
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aC == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	cq = Fn11285(m, aC, e, b+104)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto c
m:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ck != 10 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	cl = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if cl == 0 {
		goto f
	}
	Fn10104(m, aB+24, d)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto f
y:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aK == 0 {
		goto F
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = m.G0
	aj = bb - 16
	m.G0 = aj
	bc = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if bc != 0 {
		goto G
	}
H:
	al = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bd != 0 {
		j = al
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if be == 0 {
		j = al
		goto d
	}
	j = -1
d:
	m.G0 = aj + 16
	d = j
n:
	if 4294967293 < uint32(d-1) {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&16 != 0 {
		goto o
	}
	if E&512 != 0 {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	g = l0 + bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bt&33554431 != 0 {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if as&65280 == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bL + 1
	goto f
F:
	aL = Fn9852(m, e, b+80, b+124, b+100)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		d = -1
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = Fn9485(m, p&-8+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	Z = f + 16
	if p != 0 {
		goto K
	}
L:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(p+Z))) = uint8(aa)
	aP = *(*int32)(unsafe.Add(a, _consts[53]))
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == aa {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ == 42 {
		goto g
	}
	q = Fn27955(m, v)
	a = m.M
	h = Fn9485(m, q&-8+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ab = h + 16
	if q != 0 {
		goto M
	}
N:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ab))) = uint8(aS)
	aT = Fn10037(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = aT
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aV&64 != 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = aW - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	Fn9438(m, h)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = m.G0
	ad = aY - 16
	m.G0 = ad
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+112))
	if aZ != 0 {
		goto O
	}
P:
	af = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a0 != 0 {
		i = af
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a1 == 0 {
		i = af
		goto e
	}
	i = -1
e:
	m.G0 = ad + 16
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a8&64 != 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto p
	}
	Fn9438(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[53])) = aP
	d = i
	goto n
a:
	return
K:
	base.MemoryCopy(m, Z, aN, p)
	goto L
M:
	base.MemoryCopy(m, ab, v, q)
	goto N
Q:
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if x&14 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
	if ag == 0 {
		goto R
	}
	y = ag
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if a3 == y {
		goto h
	}
	if x&8 != 0 {
		goto T
	}
U:
	if x&4 != 0 {
		goto V
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	a7 = Fn11543(m, a6, y)
	a = m.M
	if a7 == 0 {
		goto q
	}
h:
	i = r
	goto e
O:
	ae = Fn11323(m, w+88, f)
	a = m.M
	if ae != 0 {
		goto Q
	}
	goto P
q:
	i = -1
	goto e
R:
	a2 = Fn10026(m)
	a = m.M
	y = a2
	goto S
T:
	ah = Fn11542(m, y, w, f)
	a = m.M
	if ah != 0 {
		goto W
	}
	if x&1 != 0 {
		goto h
	}
	goto U
W:
	i = ah
	goto e
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if a4 != w {
		i = 0
		goto e
	}
	goto q
X:
	s = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if A&14 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[53]))
	if am == 0 {
		goto Y
	}
	B = am
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bg == B {
		goto i
	}
	if A&8 != 0 {
		goto aa
	}
ab:
	if A&4 != 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	bk = Fn11543(m, bj, B)
	a = m.M
	if bk == 0 {
		goto r
	}
i:
	j = s
	goto d
G:
	ak = Fn11323(m, z+88, e)
	a = m.M
	if ak != 0 {
		goto X
	}
	goto H
r:
	j = -1
	goto d
Y:
	bf = Fn10026(m)
	a = m.M
	B = bf
	goto Z
aa:
	an = Fn11542(m, B, z, e)
	a = m.M
	if an != 0 {
		goto ad
	}
	if A&1 != 0 {
		goto i
	}
	goto ab
ad:
	j = an
	goto d
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bh != z {
		j = 0
		goto d
	}
	goto r
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if at&8192 != 0 {
		goto ae
	}
	if at&32768 == 0 {
		goto af
	}
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(bW) {
		goto ah
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aw != 0 {
		I = aw
		goto s
	}
	bZ = Fn11534(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	I = bZ
s:
	k = Fn11285(m, I, e, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if b2 == 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if b3 != 10 {
		goto ai
	}
	if J != 1 {
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if ax&65280 == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = b5
	N = K
u:
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
t:
	goto c
I:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = Fn9852(m, bn, b+80, b+124, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm + 16
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	Fn11869(m, 0, 8562796, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
J:
	ao = E & 128
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu == 10 {
		goto ak
	}
	if ao == 0 {
		goto j
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bC == 0 {
		goto j
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if bD&2 != 0 {
		goto j
	}
	Fn10060(m, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
ak:
	if ao != 0 {
		goto al
	}
	bw = Fn10102(m, d, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if ap&65280 != 0 {
		goto am
	}
	aq = C
an:
	Fn10103(m, aq+24, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto m
al:
	Fn10062(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
am:
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = bA
	goto an
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if ar&65280 != 0 {
		goto ao
	}
ap:
	bH = Fn10065(m, d, b+80, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto m
	}
	Fn11796(m, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	goto ap
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if d != -1 {
		goto aq
	}
	au = 9355702
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	Fn11869(m, 0, 8563059, b - -64)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
aq:
	bN = Fn9852(m, e, b+80, b+124, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	au = bP
	goto ar
af:
	bR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if d != -1 {
		goto as
	}
	av = 9355702
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	Fn11863(m, 8192, 8909805, b+48)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ag
as:
	bS = Fn9852(m, e, b+80, b+124, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	av = bU
	goto at
ah:
	bX = Fn11495(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	I = bX
	goto s
ai:
	L = J
	N = l
	goto u
aj:
	L = J
	N = l
	goto u
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6
	Fn11869(m, 0, 8952642, b+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	Fn11863(m, 8192, 8912392, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto B
C:
	cb = Fn11495(m, l0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	P = cb
	goto k
D:
	S = Q
	T = o
	goto l
E:
	S = Q
	T = o
	goto l
}
func Fn11376(m *base.Module, l0 int32) {
	a := m.M
	var w, aU, b, x, J, K, aV, r, L, f, aW, N, O, P, n, Q int32
	var R, s, S, aX, aY, t, e, T, aZ, a0, y, z, a1, g, A, a2 int32
	var j, U, c, B, o, V, d, p, a3, W, a4, X, Y, Z, h, a5 int32
	var aa, a6, ab, ac, ad, u, k, ae, a7, af, a8, ag, ah, ai, aj, ak int32
	var C, al, a9, D, am, an, ao, E, ap, aq, ar, F, ba, as, at, bb int32
	var q, bc, au, bd, av, aw, ax, i, be, ay, bf, az, aA, aB, v, l int32
	var aC, bg, aD, bh, aE, aF, aG, aH, aI, aJ, bi, G, aK, aL, aM, H int32
	var aN, aO, aP, I, bj, aQ, aR, aS, bk int32
	var aT int64
	_, _ = a9, bi
	w = 0
	aU = m.G0
	b = aU - 176
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = x & 64
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if K != 0 {
		goto g
	}
	s = w
h:
	if J != 0 {
		c = s
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if S == 0 {
		c = s
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	t = aY
	e = s
	T = S
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if aZ == 0 {
		j = e
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	y = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	if y == 0 {
		j = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		g = e
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a1&64 == 0 {
		g = e
		goto e
	}
	if e <= 2 {
		goto j
	}
k:
	g = e + 1
e:
	A = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if A == 0 {
		j = g
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if a2&64 == 0 {
		j = g
		goto a
	}
	if g <= 2 {
		goto l
	}
m:
	j = g + 1
a:
	U = T - 1
	if U != 0 {
		t = t + (aX<<1&8 ^ 24)
		e = j
		T = U
		goto i
	}
	c = j
d:
	if c != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x & -17
	m.G0 = b + 176
	return
g:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	r = aV
	L = K * 24
	f = w
o:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if aW == 0 {
		n = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O&64 == 0 {
		n = f
		goto b
	}
	if O&4 != 0 {
		goto p
	}
	P = J
q:
	if P != 0 {
		n = f
		goto b
	}
	if f <= 2 {
		goto r
	}
s:
	n = f + 1
b:
	Q = 24
	R = L - Q
	if R != 0 {
		r = r + Q
		L = R
		f = n
		goto o
	}
	s = n
	goto h
p:
	P = 0
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b+152+f<<2))) = N
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(b+152+e<<2))) = z
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b+152+g<<2))) = A
	goto m
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B&2 != 0 {
		goto t
	}
	if B&1 != 0 {
		goto u
	}
	if B&268435456 != 0 {
		goto v
	}
	o = 8514335
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x&268435524 == 0 {
		goto w
	}
	q = 9355702
	if d != 0 {
		goto x
	}
	aw = q
	ax = q
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i != 0 {
		goto z
	}
	aA = q
	aB = 9355702
A:
	v = 9355702
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if l != 0 {
		goto B
	}
	aE = v
	aF = v
	aG = v
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aw
	if d != 0 {
		goto D
	}
	aH = 9355702
E:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = aH
	*(*int32)(unsafe.Add(a, uint32(b+104))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aA
	if i != 0 {
		goto F
	}
	aI = 9355702
G:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+120))) = aB
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+132))) = aE
	*(*int32)(unsafe.Add(a, uint32(b+136))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	if d != 0 {
		goto H
	}
	aJ = 9355702
I:
	bi = base.B2i32(3 < c)
	if 3 < c {
		goto J
	}
	G = 9355702
K:
	if i != 0 {
		goto L
	}
	aK = G
M:
	if d != 0 {
		goto N
	}
	aL = G
O:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = aL
	if i != 0 {
		goto P
	}
	aM = 9355702
Q:
	if 3 < c {
		goto R
	}
	H = 9355702
S:
	if l != 0 {
		goto T
	}
	aN = H
U:
	if i != 0 {
		goto V
	}
	aO = H
W:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = aO
	if l != 0 {
		goto X
	}
	aP = 9355702
Y:
	if 3 < c {
		goto Z
	}
	I = 9355702
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bj != 0 {
		goto ab
	}
	aQ = I
ac:
	if l != 0 {
		goto ad
	}
	aR = I
ae:
	*(*int32)(unsafe.Add(a, uint32(b+140))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	if 1 < c {
		goto af
	}
	aS = 9355702
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	Fn11865(m, 1, 9231678, b+80)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o = 8477524
	goto c
u:
	o = 8875169
	goto c
v:
	o = 8692568
	goto c
w:
	p = 9355702
	if d != 0 {
		goto ah
	}
	Y = p
	Z = p
ai:
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h != 0 {
		goto aj
	}
	ac = p
	ad = 9355702
ak:
	u = 9355702
	k = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if k != 0 {
		goto al
	}
	ag = u
	ah = u
	ai = u
am:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Y
	if d != 0 {
		goto an
	}
	aj = 9355702
ao:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+36))) = ac
	if h != 0 {
		goto ap
	}
	ak = 9355702
aq:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ak
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+52))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+60))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if 1 < c {
		goto ar
	}
	C = 9355702
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = C
	if d != 0 {
		goto at
	}
	al = 9355702
au:
	a9 = base.B2i32(3 < c)
	if 3 < c {
		goto av
	}
	D = 9355702
aw:
	if h != 0 {
		goto ax
	}
	am = D
ay:
	if d != 0 {
		goto az
	}
	an = D
aA:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = an
	if h != 0 {
		goto aB
	}
	ao = 9355702
aC:
	if 3 < c {
		goto aD
	}
	E = 9355702
aE:
	if k != 0 {
		goto aF
	}
	ap = E
aG:
	if h != 0 {
		goto aH
	}
	aq = E
aI:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	if k != 0 {
		goto aJ
	}
	ar = 9355702
aK:
	if 3 < c {
		goto aL
	}
	F = 9355702
aM:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba != 0 {
		goto aN
	}
	as = F
aO:
	if k != 0 {
		goto aP
	}
	at = F
aQ:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = at
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	Fn11865(m, 1, 9231748, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != 0 {
		goto aR
	}
	X = p
aS:
	Y = X
	Z = a3 + 16
	goto ai
aR:
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = a4 + 16
	goto aS
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aa != 0 {
		goto aT
	}
	ab = p
aU:
	ac = ab
	ad = a5 + 16
	goto ak
aT:
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = a6 + 16
	goto aU
al:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ae != 0 {
		goto aV
	}
	af = u
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = 9158084
	ah = af
	ai = a8 + 16
	goto am
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = a7 + 16
	goto aW
an:
	aj = 9158084
	goto ao
ap:
	ak = 9158084
	goto aq
ar:
	C = 8580241
	goto as
at:
	al = 9224902
	goto au
av:
	D = al
	goto aw
ax:
	am = 9298037
	goto ay
az:
	an = am
	goto aA
aB:
	ao = 9224902
	goto aC
aD:
	E = ao
	goto aE
aF:
	ap = 9298037
	goto aG
aH:
	aq = ap
	goto aI
aJ:
	ar = 9224902
	goto aK
aL:
	F = ar
	goto aM
aN:
	as = 9298037
	goto aO
aP:
	at = as
	goto aQ
f:
	return
x:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != 0 {
		goto aX
	}
	av = q
aY:
	aw = av
	ax = bc + 16
	goto y
aX:
	bd = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = bd + 16
	goto aY
z:
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ay != 0 {
		goto aZ
	}
	az = q
a0:
	aA = az
	aB = be + 16
	goto A
aZ:
	bf = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bf + 16
	goto a0
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aC != 0 {
		goto a1
	}
	aD = v
a2:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = 9158084
	aF = aD
	aG = bh + 16
	goto C
a1:
	bg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = bg + 16
	goto a2
D:
	aH = 9158084
	goto E
F:
	aI = 9158084
	goto G
H:
	aJ = 9224902
	goto I
J:
	G = aJ
	goto K
L:
	aK = 9298037
	goto M
N:
	aL = aK
	goto O
P:
	aM = 9224902
	goto Q
R:
	H = aM
	goto S
T:
	aN = 9298037
	goto U
V:
	aO = aN
	goto W
X:
	aP = 9224902
	goto Y
Z:
	I = aP
	goto aa
ab:
	aQ = 9298037
	goto ac
ad:
	aR = aQ
	goto ae
af:
	aS = 8580241
	goto ag
}
func Fn11744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var P, ap, aq, i, b, p, v, c, Q, q, r, ar, R, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, s, aT, B, S, d, aU, aV int32
	var C, T, k, aW, aX, U, aY, V, g, W, aZ, D, a0, a1, a2, a3 int32
	var a4, a5, E, w, a, F, X, a6, a7, a8, e, l, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, Y, Z, bo, n, G int32
	var o, t, bp, aa, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var ab, H, ac, ad, ae, I, h, J, K, bC, bD, x, af, bE, bF, L int32
	var y, bG, ag, ah, M, ai, N, f, O, bH, bI, u, bJ, bK, aj, bL int32
	var bM, ak, al, bN, bO, am, z, A, bP, an, ao, bQ int32
	P = 0
	ap = m.G0
	m.G0 = ap - 32
	aq = m.G0
	if aq < P {
		goto h
	}
	if 17 <= uint32(l1) {
		goto i
	}
	a = l0
	F = l1
j:
	switch F {
	case 0, 1:
		goto b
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
	ab = l2 + a
	H = l2 * 6
	ac = a + H
	ad = F * l2
	if uint32(l2) < uint32(H) {
		goto o
	}
p:
	if uint32(ad) <= uint32(H) {
		goto b
	}
	M = 0
	ai = l2 << 2
	N = M
	f = ac
	O = a + l2*5
q:
	bH = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, f+(M-l2), f)
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH <= 0 {
		goto e
	}
	u = N
r:
	bJ = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, u+(a+l2*3), f)
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ <= 0 {
		goto s
	}
	if u == l2*-3 {
		z = a
		goto f
	}
	al = u - l2<<1
	if M-ai != al {
		u = al
		goto r
	}
	bN = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, f, a)
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if 0 < bN {
		goto t
	}
	am = a
u:
	z = am
f:
	if uint32(f) <= uint32(z) {
		goto e
	}
	A = 0
v:
	m.T0[l4].(func(*base.Module, int32, int32))(m, A+f, A+O)
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	an = A - l2
	if uint32(z) < uint32(f+an) {
		A = an
		goto v
	}
e:
	ao = l2 + f
	if uint32(ao) < uint32(a+ad) {
		N = N + l2
		f = ao
		O = l2 + O
		goto q
	}
b:
	bQ = m.G0
	m.G0 = bQ + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = 0 - l2
	b = l0
	p = l1
w:
	v = b + p*l2
	c = b + int32(uint32(p)>>1)*l2
	if 1024 <= uint32(p) {
		goto x
	}
	j = i + v
	aE = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b, c)
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto y
	}
	aM = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, j, c)
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM <= 0 {
		goto z
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, b, c)
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, c, j)
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ <= 0 {
		goto c
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, c, j)
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
c:
	s = b + l2
	m.T0[l4].(func(*base.Module, int32, int32))(m, s, c)
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	B = i + v
	S = l2 + s
A:
	d = S
B:
	aU = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, s, d)
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if 0 < aU {
		goto C
	}
	T = B + i
	if d == T {
		g = d
		goto d
	}
	k = T
D:
	aW = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, k, s)
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 < aW {
		goto E
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, d, k)
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	V = l2 + d
	if k != V {
		B = k
		S = V
		goto A
	}
	g = l2 + d
d:
	W = g + i
	m.T0[l4].(func(*base.Module, int32, int32))(m, s, W)
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = v - g
	if W-b < D {
		goto F
	}
	a3 = base.I32_div_u_s(D, l2)
	Fn11744(m, g, a3, l2, l3, l4)
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = base.I32_div_u_s(g-b, l2)
	E = b
	w = a5 - 1
G:
	if 17 <= uint32(w) {
		b = E
		p = w
		goto w
	}
	a = E
	F = w
	goto j
x:
	Q = int32(uint32(p)>>2) * l2
	q = b + Q
	r = Q + c
	Fn11743(m, b, q, c, r, l3, l4)
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	R = i + v
	as = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, r, R)
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as <= 0 {
		goto c
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, r, R)
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, c, r)
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto c
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, c, r)
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, q, c)
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		goto c
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, q, c)
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b, q)
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB <= 0 {
		goto c
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, b, q)
	aD = m.ExcPending
	if aD == 0 {
		goto c
	}
a:
	return
y:
	aG = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, c, j)
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG <= 0 {
		goto c
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, c, j)
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b, c)
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ <= 0 {
		goto c
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, b, c)
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
z:
	m.T0[l4].(func(*base.Module, int32, int32))(m, b, j)
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
C:
	C = l2 + d
	if C != B {
		d = C
		goto B
	}
	g = C
	goto d
E:
	U = k + i
	if U != d {
		k = U
		goto D
	}
	g = d
	goto d
F:
	a0 = base.I32_div_u_s(g-b, l2)
	Fn11744(m, b, a0-1, l2, l3, l4)
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = base.I32_div_u_s(D, l2)
	E = g
	w = a2
	goto G
n:
	n = l2 + a
	G = l2 << 1
	o = a + G
	t = n + G
	Fn11743(m, a, n, o, t, l3, l4)
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aa = o + G
	bq = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, t, aa)
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq <= 0 {
		goto b
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, t, aa)
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, o, t)
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		goto b
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, o, t)
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, n, o)
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw <= 0 {
		goto b
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, n, o)
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, a, n)
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz <= 0 {
		goto b
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, a, n)
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
m:
	Y = l2 + a
	Z = l2 << 1
	Fn11743(m, a, Y, a+Z, Y+Z, l3, l4)
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
l:
	e = l2 + a
	l = e + l2
	a9 = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, a, e)
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 <= 0 {
		goto H
	}
	bh = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l, e)
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh <= 0 {
		goto I
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, a, e)
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, e, l)
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl <= 0 {
		goto b
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, e, l)
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
k:
	X = l2 + a
	a6 = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, a, X)
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 <= 0 {
		goto b
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, a, X)
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
H:
	bb = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, e, l)
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb <= 0 {
		goto b
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, e, l)
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, a, e)
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto b
	}
	m.T0[l4].(func(*base.Module, int32, int32))(m, a, e)
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
I:
	m.T0[l4].(func(*base.Module, int32, int32))(m, a, l)
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
o:
	ae = 0 - l2
	I = a
	h = ab
	J = P
	K = a - l2
J:
	bC = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, h+ae, h)
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC <= 0 {
		goto g
	}
	x = 0
K:
	if x == J {
		L = a
		goto L
	}
	af = x - l2
	bE = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, x+K, h)
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if 0 < bE {
		x = af
		goto K
	}
	L = h + af
L:
	if uint32(h) <= uint32(L) {
		goto g
	}
	y = I
M:
	m.T0[l4].(func(*base.Module, int32, int32))(m, y+l2, y)
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ag = y + ae
	if uint32(L) < uint32(ag+l2) {
		y = ag
		goto M
	}
g:
	ah = l2 + h
	if uint32(ah) < uint32(ac) {
		I = I + l2
		h = ah
		J = J - l2
		K = l2 + K
		goto J
	}
	goto p
s:
	aj = u + (ai + a)
	bL = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, aj, f)
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL <= 0 {
		goto N
	}
	ak = 0
O:
	z = ak + aj
	goto f
N:
	ak = l2
	goto O
t:
	am = ab
	goto u
}
func Fn12299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, c, i, aV, aW, aX, aY, aZ, a0, f, p, a1, a2, a3, V, a4 int32
	var a5, a6, a7, j, C, a8, a9, k, ba, bb, bc, bd, be, bf, g, D int32
	var W, d, E, F, X, Y, Z, aa, G, l, ab, ac, H, ad, ae, af int32
	var bg, I, ag, ah, ai, aj, ak, bh, q, bi, bj, al, am, h, r, bk int32
	var bl, bm, an, J, b, ao, bn, bo, bp, ap, s, t, K, u, aq, bq int32
	var br, bs, bt, bu, bv, e, L, bw, bx, ar, by, bz, bA, bB, as, at int32
	var N, bC, au, av, bD, bE, bF, bG, bH, bI, v, aw, ax, O, ay, az int32
	var P, aA, aB, aC, w, bJ, aD, x, Q, aE, bK, aF, aG, y, aH, R int32
	var aI, n, aJ, aK, o, aL, aM, bL, z, A, bM, aN, B, aO, aP, S int32
	var aQ, aR, bN, bO, aS, T, aT, U, bP int32
	_, _, _, _, _, _, _ = aY, a6, bd, bn, bt, bA, bM
	aU = m.G0
	c = aU - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+52)))
	if aV&64 != 0 {
		f = i
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if 249 < aW-aX {
		f = i
		goto g
	}
	aY = Fn12331(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = a0
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a1 == 60 {
		goto o
	}
p:
	Fn12329(m, l0, 74, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	return
a:
	return
q:
	V = 2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p + V
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a4 + V
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if a5 == 0 {
		goto r
	}
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	if ba&64 != 0 {
		g = k
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if 249 < bb-bc {
		g = k
		goto i
	}
	bd = Fn12331(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = bf
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if W == 0 {
		goto b
	}
	d = D + 1
	E = C
	F = W
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if X == F&255 {
		goto v
	}
	if F&255 != 58 {
		goto b
	}
	if X != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aa != 0 {
		goto w
	}
	ae = d
	af = j
x:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	I = ae
	ag = 0
	ah = bg
y:
	if ah&255 != 0 {
		goto b
	}
	ai = ag & 255
	aj = ai - 9
	if int32(1)<<(uint(aj)%32)&8388627 != 0 {
		goto z
	}
	ak = 0
A:
	if ak != 0 {
		goto j
	}
	if ai == 62 {
		goto j
	}
b:
	Fn12321(m, c+16, l0, c+24)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q != 0 {
		goto B
	}
	h = 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+52)))
	if bk&64 != 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if 249 < bl-bm {
		goto k
	}
	an = 0
C:
	J = an
	b = r
	ao = 0
l:
	if J == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = ap
	t = ao
	K = ap
E:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if u == 32 {
		goto d
	}
	if 2 <= uint32((u-9)&255) {
		goto F
	}
	if u != 10 {
		goto d
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq + aq
G:
	aS = t + 1
	if aS < t {
		goto H
	}
	T = aS
I:
	aT = 1
	U = s + aT
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bP != 0 {
		s = U
		t = T
		K = K + aT
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	J = 0
	ao = T
	goto l
o:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if a2 == 47 {
		goto q
	}
	goto p
r:
	a6 = Fn12331(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto s
t:
	a8 = Fn12292(m, l0, j)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	h = a8
	goto c
B:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C == bj {
		goto J
	}
	al = q
K:
	if q == j {
		goto L
	}
	am = q
M:
	h = am
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	bi = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bi + (I - D)
	h = 1
	goto c
v:
	Y = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 0 {
		d = d + Y
		E = E + Y
		F = Z
		goto u
	}
	goto b
N:
	I = d + l
	ag = G
	ah = ab
	goto y
w:
	G = aa
	l = 0
O:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+j))))
	if ab != G&255 {
		goto N
	}
	ac = 1
	H = l + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+l+ac))))
	if ad != 0 {
		G = ad
		l = H
		goto O
	}
	ae = d + H
	af = H + j
	goto x
z:
	ak = base.B2i32(uint32(aj) <= 23)
	goto A
J:
	al = 1
	goto K
L:
	am = al
	goto M
k:
	an = 1
	goto C
D:
	bn = Fn12331(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = 1
	b = bp
	goto l
d:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO + 1
	goto G
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if t < 5 {
		e = b
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if br&64 != 0 {
		e = b
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 249 < bs-K {
		e = b
		goto e
	}
	bt = Fn12331(m, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = bv
e:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bw != 62 {
		goto Q
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L + ar
	by = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = by + ar
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if bz != 0 {
		goto m
	}
	bA = Fn12331(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
m:
	if h != 1 {
		goto R
	}
S:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+120))
	if av == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bD != 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[av].(func(*base.Module, int32, int32, int32, int32))(m, bE, bF, bG, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if 0 < v {
		goto T
	}
U:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	aB = aA - P
	if 0 < P {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = aB
	goto h
F:
	if u != 13 {
		goto P
	}
	goto d
Q:
	Fn12329(m, l0, 73, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto m
R:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto X
	}
	N = 8837714
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	Fn12326(m, l0, 1, 76, 3, as, N, 0, at, 9311640, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto S
X:
	N = h
	goto Y
T:
	aw = 1
	ax = v - aw
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = ax
	O = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	ay = 2
	*(*int32)(unsafe.Add(a, uint32(O+ax<<(uint(ay)%32)))) = -1
	if v == aw {
		goto Z
	}
	az = O + v<<(uint(ay)%32) - 8
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = az
	goto U
Z:
	az = O
	goto aa
V:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = aA
ab:
	x = aD - 1
	Q = bJ + x*20
	aE = *(*int32)(unsafe.Add(a, uint32(aC+x<<3)))
	if aE == 0 {
		goto ac
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aH = aG & (y - 1)
	R = aF + aH<<3
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if aI == 0 {
		goto ad
	}
	n = R
	aJ = aI
	aK = aH
	o = 0
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aL == 2147483647 {
		goto af
	}
	if aJ != aG {
		z = o
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aC+aL<<3)))
	if bL == aE {
		aR = n
		goto ag
	}
	z = o
n:
	A = aK + 1
	bM = base.B2i32(A == y)
	if A == y {
		goto ah
	}
	aN = A
ai:
	if A == y {
		goto aj
	}
	B = n + 8
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if aO != 0 {
		n = B
		aJ = aO
		aK = aN
		o = z
		goto ae
	}
	aP = B
	S = z
al:
	if S != 0 {
		goto am
	}
	aQ = aP
an:
	aR = aQ
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bN
ao:
	if aB < x {
		aD = x
		goto ab
	}
	goto W
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bK
	goto ao
ad:
	aP = R
	S = 0
	goto al
af:
	if o != 0 {
		goto ap
	}
	aM = n
aq:
	z = aM
	goto n
ap:
	aM = o
	goto aq
ah:
	aN = 0
	goto ai
aj:
	B = aF
	goto ak
am:
	aQ = S
	goto an
H:
	T = 2147483647
	goto I
}
func Fn14095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, c, s, k, l, t, u, v, h, w, b, x, y, z, A, n int32
	var B, C, D, o, p, E, F, G, i, H, I, j, J, K, L, e int32
	var N, O, P, Q, R, S, T, U, q, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, d, af, ag, f, ah, g int32
	_, _, _, _, _, _ = C, K, P, R, W, Z
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if l1 != 0 {
		goto g
	}
h:
	l = Fn15594(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		b = l
		goto d
	}
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8977907, 106, 8412731)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 13, 524294, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = h
c:
	m.G0 = c + 16
	return g
d:
	x = Fn15595(m, b, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	C = Fn14963(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if p != 0 {
		goto j
	}
	i = o
k:
	H = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if H == 0 {
		goto l
	}
m:
	j = Fn14101(m, c+12, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	e = Fn15415(m, j, l4, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14103(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
	P = Fn14966(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = b
b:
	if l1 != 0 {
		goto p
	}
e:
	Fn15598(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
q:
	g = 0
	goto c
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 0 {
		b = k
		goto d
	}
	goto h
a:
	return 0
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah
	if l1 == 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = f
	goto c
i:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8977907, 114, 8412731)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 13, 163, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = b
	goto b
o:
	Fn15598(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn14964(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn15421(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn15609(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ab == ad {
		f = e
		goto f
	}
	d = e
	goto b
r:
	W = Fn14966(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = b
	goto f
j:
	E = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, b, c+12, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = G
	goto k
s:
	R = Fn14966(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8977907, 142, 8412731)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 13, 524301, q, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = b
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if I == 0 {
		goto s
	}
	goto m
n:
	K = Fn14966(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = b
	goto b
p:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af == d {
		goto q
	}
	goto e
	goto e
}
func Fn14540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, aj, b, e, ak, w, al, F, n, u, am, an, ao, G, ap, aq int32
	var ar, as, at, H, au, av, aw, ax, ay, az, aA, aB, r, aC, aD, c int32
	var aE, aF, aG, aH, o, x, I, aI, aJ, aK, aL, J, aM, y, aN, K int32
	var aO, aP, z, aQ, aR, aS, aT, L, aU, aV, v, aW, aX, aY, N, aZ int32
	var O, a0, a1, a2, a3, a4, a5, a6, P, a7, a8, Q, a9, ba, R, bb int32
	var S, bc, bd, be, bf, bg, bh, A, bi, T, p, s, bj, d, bk, bl int32
	var t, bm, U, bn, bo, bp, B, bq, br, V, W, q, C, D, X, bs int32
	var bt, bu, bv, bw, bx, Y, by, bz, bA, bB, bC, i, bD, bE, bF, bG int32
	var bH, bI, Z, bJ, aa, bK, bL, bM, ab, bN, bO, ac, bP, ad, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, ae, bZ, b0, b1, af, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ag, ca, cb, cc, cd, ce, cf, cg, ah, ch, f, g int32
	var j, k, l, ci, cj, ck, cl, ai, cm, cn, co, E int32
	_, _, _, _, _ = aq, as, aF, b6, cn
	h = 0
	aj = m.G0
	b = aj - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == h {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = ak
o:
	if l1 == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = al
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn14229(m, 23371924)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if u == 0 {
		goto r
	}
	aq = Fn14237(m, u, 129, 0, b+44)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn14963(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if n != 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = Fn16077(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn16069(m, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn15502(m, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = aA
g:
	if r != 0 {
		goto t
	}
	b6 = Fn14966(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn14960(m, 8986254, 73, 8634572)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 46, 148, ag, ag)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	f = h
	g = 0
b:
	j = f
	k = 0
	l = g
c:
	Fn15057(m, l)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, cj, ck, 8986254, 206)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai
	Fn15843(m, j, k, 8986254, 209)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn14230(m, u)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	E = ai
h:
	m.G0 = b + 48
	return E
n:
	w = 0
	goto o
p:
	F = 0
	goto q
a:
	return 0
r:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8986254, 48, 8634572)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 46, 524320, G, G)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 0
	goto h
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		r = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	r = H
	goto g
u:
	Fn14959(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn14960(m, 8986254, 119, 8634572)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 46, 194, ah, ah)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	f = h
	g = c
	goto b
i:
	E = u
	goto h
v:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, cb, cc, 8986254, 206)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Fn15843(m, i, d, 8986254, 209)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto i
t:
	aC = Fn15108(m, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = Fn15078(m, w, aC, F)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn14964(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c != 0 {
		goto w
	}
	o = r
x:
	x = 0
	I = base.B2i32(n != x)
	aI = Fn15060(m, aH, o, x, x, I)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI <= 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n != 0 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = Fn15098(m, y, a2, b+20)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 <= 0 {
		goto A
	}
	if o == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Q = a8
C:
	if Q&2097152 != 0 {
		goto D
	}
	if l2 != 0 {
		goto u
	}
	T = 0
	p = T
	s = T
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = Fn15107(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if d <= 0 {
		goto E
	}
	if n == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bl == 0 {
		goto j
	}
	V = 1
	W = l0 + 16
F:
	q = 0
	C = V
	D = W
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X == d {
		i = q
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bt = Fn15072(m, bs, X)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if 0 < bt {
		i = q
		goto e
	}
	if n == 0 {
		goto G
	}
H:
	Fn14959(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn14960(m, 8986254, 155, 8634572)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 46, 118, Y, Y)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	j = q
	k = d
	l = c
	goto c
w:
	o = c
	goto x
y:
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14960(m, 8986254, 79, 8634572)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 46, 101, J, J)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = h
	g = c
	goto b
z:
	if y == 0 {
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	K = aN
J:
	aO = Fn15102(m, K)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = Fn16067(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto K
	}
L:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8986254, 86, 8634572)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 46, 194, L, L)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = h
	g = c
	goto b
I:
	K = 0
	goto J
M:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = Fn15099(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if v < 0 {
		goto N
	}
	if v == 0 {
		goto O
	}
	a0 = Fn16293(m, w, b, v, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		f = h
		g = c
		goto b
	}
	p = v
	s = b
	goto d
K:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aR != 0 {
		goto M
	}
	goto L
N:
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8986254, 92, 8634572)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 46, 524294, N, N)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = h
	g = c
	goto b
O:
	O = 0
	p = O
	s = O
	goto d
A:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8986254, 103, 8634572)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 46, 102, P, P)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = h
	g = c
	goto b
B:
	Q = 0
	goto C
D:
	if l2 == 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S-17) < 4294967283 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	be = Fn15074(m, bc, 17, S, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto l
	}
	p = 0
	s = b + 20
	goto d
P:
	Fn14959(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn14960(m, 8986254, 108, 8634572)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 46, 200, R, R)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = h
	g = c
	goto b
l:
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8986254, 115, 8634572)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 46, 184, A, A)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = A
	g = c
	goto b
E:
	f = 0
	g = c
	goto b
j:
	t = Fn15838(m, d, 8986254, 130)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if t == 0 {
		goto Q
	}
	U = 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = Fn15076(m, bn, t)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		j = t
		k = d
		l = c
		goto c
	}
	B = l0 + 16
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bq != 0 {
		q = t
		C = U
		D = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	if n != 0 {
		goto R
	}
	Fn14946(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	V = U
	W = B
	goto F
Q:
	j = 0
	k = d
	l = c
	goto c
R:
	q = 0
	C = 0
	D = B
	goto k
e:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = Fn15060(m, bD, 0, bE, s, I)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF <= 0 {
		goto S
	}
	if n == 0 {
		goto f
	}
	aa = Fn14131(m, 23328344)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	if aa == 0 {
		goto T
	}
	if o == 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ac = bO
V:
	if ac&2097152 == 0 {
		goto m
	}
	if p != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = Fn15106(m, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if ad != 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn14156(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	j = i
	k = d
	l = c
	goto c
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, bz, bA, 8986254, 159)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	Fn14946(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	i = 0
	goto e
G:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bv == 0 {
		goto Y
	}
	goto H
S:
	Fn14959(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn14960(m, 8986254, 169, 8634572)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 46, 101, Z, Z)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = i
	k = d
	l = c
	goto c
f:
	Fn15057(m, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if C != 0 {
		goto v
	}
	Fn15843(m, i, d, 8986254, 209)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto i
T:
	Fn14959(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn14960(m, 8986254, 175, 8634572)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 46, 524301, ab, ab)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	j = i
	k = d
	l = c
	goto c
m:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = Fn15096(m, bT, bU, b+20)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV <= 0 {
		goto Z
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b2 != -1 {
		goto f
	}
	Fn14156(m, af)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto f
U:
	ac = 0
	goto V
W:
	base.MemoryCopy(m, b+20, s, p)
	goto X
Z:
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8986254, 190, 8634572)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 46, 102, ae, ae)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn14156(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	j = i
	k = d
	l = c
	goto c
}
func Fn14690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, eQ, p, eR, ac, ad, ae, eS, cj, eT, af, y, ck, cl, cm, ag int32
	var cn, co, ah, ai, cp, cq, aj, ak, cr, al, am, cs, an, ao, ct, cu int32
	var cv, cw, cx, cy, cz, cA, eU, ap, cB, cC, aq, cD, ar, as, cE, at int32
	var au, cF, av, aw, cG, cH, z, eV, eW, eX, eY, eZ, e0, A, e1, B int32
	var e2, c, e3, e, e4, e5, f, e6, e7, e8, cI, ax, e9, ay, az, C int32
	var cJ, aA, q, D, E, r, aB, cK, cL, h, fa, F, cM, fb, fc, aC int32
	var fd, fe, ff, cN, fg, fh, fi, aD, aE, aF, fj, cO, fk, aG, G, cP int32
	var cQ, cR, aH, cS, cT, aI, aJ, cU, cV, aK, aL, cW, aM, aN, cX, aO int32
	var aP, cY, cZ, c0, c1, c2, c3, c4, c5, fl, aQ, c6, c7, aR, c8, aS int32
	var aT, c9, aU, aV, da, aW, aX, db, dc, aY, aZ, a0, a1, fm, dd, fn int32
	var a2, H, de, df, dg, a3, dh, di, a4, a5, dj, dk, a6, a7, dl, a8 int32
	var a9, dm, ba, bb, dn, do, dp, dq, dr, ds, dt, du, fo, bc, dv, dw int32
	var bd, dx, be, bf, dy, bg, bh, dz, bi, bj, dA, dB, bk, b, fp, fq int32
	var dC, bl, dD, fr, fs, bm, dE, ft, fu, dF, fv, dG, dH, bn, fw, g int32
	var I, i, j, s, d, J, K, L, N, t, O, dI, dJ, dK, fx, dL int32
	var bo, bp, bq, dM, dN, dO, br, bs, dP, bt, dQ, dR, fy, fz, bu, dS int32
	var dT, dU, dV, dW, bv, dX, fA, dY, dZ, u, fB, fC, k, bw, v, bx int32
	var by, bz, bA, w, x, bB, d0, l, d1, bC, fD, d2, fE, bD, fF, d3 int32
	var fG, P, d4, fH, fI, d5, fJ, fK, bE, d6, Q, d7, fL, fM, d8, fN int32
	var fO, bF, bG, bH, d9, ea, R, eb, ec, bI, ed, bJ, bK, ee, bL, bM int32
	var ef, bN, bO, eg, eh, ei, fP, ej, bP, fQ, S, ek, T, bQ, bR, el int32
	var em, fR, fS, bS, bT, bU, en, fT, fU, bV, fV, fW, eo, ep, eq, fX int32
	var er, bW, fY, U, es, V, bX, bY, et, eu, fZ, f0, bZ, b0, b1, ev int32
	var f1, f2, b2, f3, f4, ew, ex, W, f5, X, b3, f6, ey, b4, ez, f7 int32
	var f8, eA, f9, eB, b5, ga, Y, eC, Z, b6, b7, eD, eE, gb, gc, b8 int32
	var b9, ca, eF, gd, ge, cb, gf, gg, eG, eH, gh, gi, n, eI, gj, eJ int32
	var cc, gk, aa, eK, ab, cd, ce, eL, eM, gl, gm, cf, cg, ch, eN, gn int32
	var gp, ci, gq, gr, eO, eP int32
	_ = fv
	o = 0
	Fn14317(m, l3)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	p = Fn14319(m, l3)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if p == 0 {
		n = o
		goto c
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = ad - 1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eS&4 != 0 {
		goto A
	}
	if ad == 0 {
		goto B
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(eU+ae<<2)))
	cB = 0
	cC = 16
	aq = int32(uint32(ap) >> (uint(cC) % 32))
	if aq != 0 {
		goto C
	}
	cD = cB
D:
	if aq != 0 {
		goto E
	}
	ar = ap
F:
	as = int32(uint32(ar) >> 8)
	if as != 0 {
		goto G
	}
	cE = 0
H:
	if as != 0 {
		goto I
	}
	at = ar
J:
	au = int32(uint32(at) >> 4)
	if au != 0 {
		goto K
	}
	cF = 0
L:
	if au != 0 {
		goto M
	}
	av = at
N:
	aw = int32(uint32(av) >> 2)
	if aw != 0 {
		goto O
	}
	cG = 0
P:
	if aw != 0 {
		goto Q
	}
	cH = av
R:
	z = ae<<5 | base.B2i32(ap != cB) | cD | cE | cF | cG + base.B2i32(1 < uint32(cH))
e:
	if z < 2 {
		n = o
		goto c
	}
S:
	eV = Fn14680(m, p, z-1, -1, 0, l3)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV == 0 {
		n = o
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eX == 0 {
		goto S
	}
	eY = Fn14689(m, l0, l1, p, l2, l3)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		n = o
		goto c
	}
	Fn14317(m, l3)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	A = Fn14319(m, l3)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	B = Fn14319(m, l3)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	c = Fn14319(m, l3)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e = Fn14319(m, l3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	e5 = m.G0
	f = e5 - 32
	m.G0 = f
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e6 <= 0 {
		goto T
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cI = e8 & 1
U:
	if cI == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ax <= 0 {
		goto V
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = 0
	az = ax
	C = ax << 5
W:
	cJ = az - 1
	aA = *(*int32)(unsafe.Add(a, uint32(e9+cJ<<2)))
	if aA != 0 {
		goto X
	}
	h = ay
Y:
	if 1 < az {
		ay = h
		az = cJ
		C = C - 32
		goto W
	}
	if h <= 0 {
		F = h
		goto f
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 661 < fa {
		goto d
	}
	if 5 < uint32(h) {
		goto d
	}
	F = h
f:
	cM = -1
	*(*int32)(unsafe.Add(a, uint32(f+F<<2))) = cM
	if F != cM {
		goto Z
	}
d:
	Fn14959(m)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn14960(m, 8980684, 389, 8878592)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aC = 0
	Fn14961(m, 3, 106, aC, aC)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cN = aC
aa:
	m.G0 = f + 32
	if cN == 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fg == 0 {
		goto b
	}
	fh = Fn14344(m, e, l2)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		goto b
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = aE - 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if fj&4 != 0 {
		goto ab
	}
	if aE == 0 {
		goto ac
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(fl+aF<<2)))
	c6 = 0
	c7 = 16
	aR = int32(uint32(aQ) >> (uint(c7) % 32))
	if aR != 0 {
		goto ad
	}
	c8 = c6
ae:
	if aR != 0 {
		goto af
	}
	aS = aQ
ag:
	aT = int32(uint32(aS) >> 8)
	if aT != 0 {
		goto ah
	}
	c9 = 0
ai:
	if aT != 0 {
		goto aj
	}
	aU = aS
ak:
	aV = int32(uint32(aU) >> 4)
	if aV != 0 {
		goto al
	}
	da = 0
am:
	if aV != 0 {
		goto an
	}
	aW = aU
ao:
	aX = int32(uint32(aW) >> 2)
	if aX != 0 {
		goto ap
	}
	db = 0
aq:
	if aX != 0 {
		goto ar
	}
	dc = aW
as:
	aY = aF<<5 | base.B2i32(aQ != c6) | c8 | c9 | da | db + base.B2i32(1 < uint32(dc))
g:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = a0 - 1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if fm&4 != 0 {
		goto at
	}
	if a0 == 0 {
		goto au
	}
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(fo+a1<<2)))
	dv = 0
	dw = 16
	bd = int32(uint32(bc) >> (uint(dw) % 32))
	if bd != 0 {
		goto av
	}
	dx = dv
aw:
	if bd != 0 {
		goto ax
	}
	be = bc
ay:
	bf = int32(uint32(be) >> 8)
	if bf != 0 {
		goto az
	}
	dy = 0
aA:
	if bf != 0 {
		goto aB
	}
	bg = be
aC:
	bh = int32(uint32(bg) >> 4)
	if bh != 0 {
		goto aD
	}
	dz = 0
aE:
	if bh != 0 {
		goto aF
	}
	bi = bg
aG:
	bj = int32(uint32(bi) >> 2)
	if bj != 0 {
		goto aH
	}
	dA = 0
aI:
	if bj != 0 {
		goto aJ
	}
	dB = bi
aK:
	bk = a1<<5 | base.B2i32(bc != dv) | dx | dy | dz | dA + base.B2i32(1 < uint32(dB))
h:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fp = Fn14345(m, c, b)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if fp == 0 {
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b <= bl {
		goto i
	}
	dD = (b - bl) << 2
	if dD == 0 {
		goto i
	}
	base.MemoryFill(m, dC+bl<<2, int32(0), dD)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	fr = Fn14345(m, A, b)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	if b < 2 {
		goto j
	}
	dE = b<<2 - 4
	if dE == 0 {
		goto j
	}
	base.MemoryFill(m, bm+4, int32(0), dE)
j:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b
	ft = Fn14345(m, B, b)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft == 0 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(B)))
	fv = base.B2i32(b <= 0)
	if b <= 0 {
		goto k
	}
	dG = b << 2
	if dG == 0 {
		goto k
	}
	base.MemoryFill(m, dF, int32(0), dG)
k:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b
	dH = 1
	bn = b - dH
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	g = dC
	I = aY
	i = bm
	j = bk
	s = c
	d = A
	J = B
	K = e
	L = dF
	N = fw
l:
	if I == 0 {
		goto m
	}
	t = I
aL:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O&1 == 0 {
		goto aM
	}
	if 32 < t {
		u = t
		goto aN
	}
	dY = O
	dZ = t
aO:
	switch dY {
	case 0:
		goto b
	case 1:
		goto aP
	default:
		u = dZ
	}
aN:
	if j <= u {
		goto aQ
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)))
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	k = N
	bw = j
	v = L
	bx = K
	by = J
	bz = d
	bA = s
	w = fC
	x = fB
	bB = u
aR:
	if b <= 0 {
		goto n
	}
	if bn == 0 {
		goto aS
	}
	d0 = 0
	l = d0
	d1 = d0
aT:
	bC = l + k
	fD = *(*int32)(unsafe.Add(a, uint32(bC)))
	d2 = l + x
	fE = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = fD ^ fE
	bD = l + v
	fF = *(*int32)(unsafe.Add(a, uint32(bD)))
	d3 = l + w
	fG = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = fF ^ fG
	P = 4
	d4 = bC + P
	fH = *(*int32)(unsafe.Add(a, uint32(d4)))
	fI = *(*int32)(unsafe.Add(a, uint32(d2+P)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = fH ^ fI
	d5 = bD + P
	fJ = *(*int32)(unsafe.Add(a, uint32(d5)))
	fK = *(*int32)(unsafe.Add(a, uint32(d3+P)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = fJ ^ fK
	bE = d1 + 2
	if b&2147483646 != bE {
		l = l + 8
		d1 = bE
		goto aT
	}
	if b&dH == 0 {
		goto n
	}
	d6 = bE
aU:
	Q = d6 << 2
	d7 = k + Q
	fL = *(*int32)(unsafe.Add(a, uint32(d7)))
	fM = *(*int32)(unsafe.Add(a, uint32(Q+x)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = fL ^ fM
	d8 = Q + v
	fN = *(*int32)(unsafe.Add(a, uint32(d8)))
	fO = *(*int32)(unsafe.Add(a, uint32(Q+w)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = fN ^ fO
n:
	if j != u {
		g = k
		I = bw
		i = v
		j = bB
		s = bx
		d = by
		J = bz
		K = bA
		L = w
		N = x
		goto l
	}
	bF = base.I32_div_s(bw-1, int32(32))
	bG = k + bF<<2
	bH = bF
	d9 = (bF ^ -1) << 5
aV:
	ea = d9 + 32
	R = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == 0 {
		goto aW
	}
	if R == 0 {
		bG = bG - 4
		bH = bH - 1
		d9 = ea
		goto aV
	}
aW:
	eb = 0
	ec = 16
	bI = int32(uint32(R) >> (uint(ec) % 32))
	if bI != 0 {
		goto aX
	}
	ed = eb
aY:
	if bI != 0 {
		goto aZ
	}
	bJ = R
a0:
	bK = int32(uint32(bJ) >> 8)
	if bK != 0 {
		goto a1
	}
	ee = 0
a2:
	if bK != 0 {
		goto a3
	}
	bL = bJ
a4:
	bM = int32(uint32(bL) >> 4)
	if bM != 0 {
		goto a5
	}
	ef = 0
a6:
	if bM != 0 {
		goto a7
	}
	bN = bL
a8:
	bO = int32(uint32(bN) >> 2)
	if bO != 0 {
		goto a9
	}
	eg = 0
ba:
	if bO != 0 {
		goto bb
	}
	eh = bN
bc:
	g = k
	I = base.B2i32(R != eb) | ed | ee | ef | eg + base.B2i32(1 < uint32(eh)) - ea
	i = v
	j = bB
	s = bx
	d = by
	J = bz
	K = bA
	L = w
	N = x
	goto l
a:
	return 0
c:
	if l3 != 0 {
		goto bd
	}
o:
	return n
A:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < cj {
		goto be
	}
	cz = ac
bf:
	if ad != 0 {
		goto bg
	}
	cA = 0
bh:
	z = cA
	goto e
be:
	eT = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = eT
	y = ae
	ck = ac
	cl = cj
	cm = ac
bi:
	if y != 0 {
		goto bj
	}
	ag = -1
bk:
	cn = 0
	co = 16
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	ai = int32(uint32(ah) >> (uint(co) % 32))
	if ai != 0 {
		goto bl
	}
	cp = cn
bm:
	cq = 0
	if ai != 0 {
		goto bn
	}
	aj = ah
bo:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto bp
	}
	cr = cq
bq:
	if ak != 0 {
		goto br
	}
	al = aj
bs:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto bt
	}
	cs = 0
bu:
	if am != 0 {
		goto bv
	}
	an = al
bw:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto bx
	}
	ct = 0
by:
	if ao != 0 {
		goto bz
	}
	cu = an
bA:
	if y != 0 {
		goto bB
	}
	cv = cp | base.B2i32(ah != cq) | cr | cs | ct + base.B2i32(1 < uint32(cu))
bC:
	cw = (ag^-1)&32 + ck + cv
	cx = 1
	cy = cl - cx
	if cy != 0 {
		af = af + 4
		y = y - cx
		ck = cw
		cl = cy
		cm = ag
		goto bi
	}
	cz = cw
	goto bf
bj:
	ag = cm
	goto bk
bl:
	cp = co
	goto bm
bn:
	aj = ai
	goto bo
bp:
	cr = 8
	goto bq
br:
	al = ak
	goto bs
bt:
	cs = 4
	goto bu
bv:
	an = am
	goto bw
bx:
	ct = 2
	goto by
bz:
	cu = ao
	goto bA
bB:
	cv = cn
	goto bC
bg:
	cA = cz
	goto bh
B:
	z = 0
	goto e
C:
	cD = cC
	goto D
E:
	ar = aq
	goto F
G:
	cE = 8
	goto H
I:
	at = as
	goto J
K:
	cF = 4
	goto L
M:
	av = au
	goto N
O:
	cG = 2
	goto P
Q:
	cH = aw
	goto R
aP:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < W {
		goto bD
	}
	ez = W
bE:
	if ez == 0 {
		goto bF
	}
bG:
	f7 = Fn14344(m, l0, d)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if l3 != 0 {
		goto bH
	}
p:
	if f7 == 0 {
		n = o
		goto c
	}
	gh = Fn14689(m, l0, l0, p, l2, l3)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	n = base.B2i32(gh != 0)
	goto c
b:
	if l3 != 0 {
		goto bI
	}
q:
	if l3 != 0 {
		goto bJ
	}
r:
	return 0
Z:
	fe = Fn14685(m, c, l0, f)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cN = fe
	goto aa
T:
	cI = 0
	goto U
V:
	F = 0
	goto f
X:
	q = ay
	D = -2147483648
	E = 32
bK:
	if D&aA != 0 {
		goto bL
	}
	r = q
bM:
	if int32(uint32(D)>>1)&aA != 0 {
		goto bN
	}
	aB = r
bO:
	cK = 2
	cL = E - cK
	if cL != 0 {
		q = aB
		D = int32(uint32(D) >> (uint(cK) % 32))
		E = cL
		goto bK
	}
	h = aB
	goto Y
bL:
	if q <= 5 {
		goto bP
	}
bQ:
	r = q + 1
	goto bM
bP:
	*(*int32)(unsafe.Add(a, uint32(f+q<<2))) = C + E - 33
	goto bQ
bN:
	if r <= 5 {
		goto bR
	}
bS:
	aB = r + 1
	goto bO
bR:
	*(*int32)(unsafe.Add(a, uint32(f+r<<2))) = C + E - 34
	goto bS
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cO {
		goto bT
	}
	c4 = aD
bU:
	if aE != 0 {
		goto bV
	}
	c5 = 0
bW:
	aY = c5
	goto g
bT:
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = fk
	G = aF
	cP = aD
	cQ = cO
	cR = aD
bX:
	if G != 0 {
		goto bY
	}
	aH = -1
bZ:
	cS = 0
	cT = 16
	aI = *(*int32)(unsafe.Add(a, uint32(aG)))
	aJ = int32(uint32(aI) >> (uint(cT) % 32))
	if aJ != 0 {
		goto b0
	}
	cU = cS
b1:
	cV = 0
	if aJ != 0 {
		goto b2
	}
	aK = aI
b3:
	aL = int32(uint32(aK) >> 8)
	if aL != 0 {
		goto b4
	}
	cW = cV
b5:
	if aL != 0 {
		goto b6
	}
	aM = aK
b7:
	aN = int32(uint32(aM) >> 4)
	if aN != 0 {
		goto b8
	}
	cX = 0
b9:
	if aN != 0 {
		goto ca
	}
	aO = aM
cb:
	aP = int32(uint32(aO) >> 2)
	if aP != 0 {
		goto cc
	}
	cY = 0
cd:
	if aP != 0 {
		goto ce
	}
	cZ = aO
cf:
	if G != 0 {
		goto cg
	}
	c0 = cU | base.B2i32(aI != cV) | cW | cX | cY + base.B2i32(1 < uint32(cZ))
ch:
	c1 = (aH^-1)&32 + cP + c0
	c2 = 1
	c3 = cQ - c2
	if c3 != 0 {
		aG = aG + 4
		G = G - c2
		cP = c1
		cQ = c3
		cR = aH
		goto bX
	}
	c4 = c1
	goto bU
bY:
	aH = cR
	goto bZ
b0:
	cU = cT
	goto b1
b2:
	aK = aJ
	goto b3
b4:
	cW = 8
	goto b5
b6:
	aM = aL
	goto b7
b8:
	cX = 4
	goto b9
ca:
	aO = aN
	goto cb
cc:
	cY = 2
	goto cd
ce:
	cZ = aP
	goto cf
cg:
	c0 = cS
	goto ch
bV:
	c5 = c4
	goto bW
ac:
	aY = 0
	goto g
ad:
	c8 = c7
	goto ae
af:
	aS = aR
	goto ag
ah:
	c9 = 8
	goto ai
aj:
	aU = aT
	goto ak
al:
	da = 4
	goto am
an:
	aW = aV
	goto ao
ap:
	db = 2
	goto aq
ar:
	dc = aX
	goto as
at:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < dd {
		goto ci
	}
	dt = aZ
cj:
	if a0 != 0 {
		goto ck
	}
	du = 0
cl:
	bk = du
	goto h
ci:
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = fn
	H = a1
	de = aZ
	df = dd
	dg = aZ
cm:
	if H != 0 {
		goto cn
	}
	a3 = -1
co:
	dh = 0
	di = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = int32(uint32(a4) >> (uint(di) % 32))
	if a5 != 0 {
		goto cp
	}
	dj = dh
cq:
	dk = 0
	if a5 != 0 {
		goto cr
	}
	a6 = a4
cs:
	a7 = int32(uint32(a6) >> 8)
	if a7 != 0 {
		goto ct
	}
	dl = dk
cu:
	if a7 != 0 {
		goto cv
	}
	a8 = a6
cw:
	a9 = int32(uint32(a8) >> 4)
	if a9 != 0 {
		goto cx
	}
	dm = 0
cy:
	if a9 != 0 {
		goto cz
	}
	ba = a8
cA:
	bb = int32(uint32(ba) >> 2)
	if bb != 0 {
		goto cB
	}
	dn = 0
cC:
	if bb != 0 {
		goto cD
	}
	do = ba
cE:
	if H != 0 {
		goto cF
	}
	dp = dj | base.B2i32(a4 != dk) | dl | dm | dn + base.B2i32(1 < uint32(do))
cG:
	dq = (a3^-1)&32 + de + dp
	dr = 1
	ds = df - dr
	if ds != 0 {
		a2 = a2 + 4
		H = H - dr
		de = dq
		df = ds
		dg = a3
		goto cm
	}
	dt = dq
	goto cj
cn:
	a3 = dg
	goto co
cp:
	dj = di
	goto cq
cr:
	a6 = a5
	goto cs
ct:
	dl = 8
	goto cu
cv:
	a8 = a7
	goto cw
cx:
	dm = 4
	goto cy
cz:
	ba = a9
	goto cA
cB:
	dn = 2
	goto cC
cD:
	do = bb
	goto cE
cF:
	dp = dh
	goto cG
ck:
	du = dt
	goto cl
au:
	bk = 0
	goto h
av:
	dx = dw
	goto aw
ax:
	be = bd
	goto ay
az:
	dy = 8
	goto aA
aB:
	bg = bf
	goto aC
aD:
	dz = 4
	goto aE
aF:
	bi = bh
	goto aG
aH:
	dA = 2
	goto aI
aJ:
	dB = bj
	goto aK
m:
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	dY = fA
	dZ = 0
	goto aO
aM:
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	dJ = 0 - dI&1
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	fx = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = dJ&fx ^ dI
	if 2 <= b {
		goto cH
	}
	dT = O
	dU = dL
	dV = 0
cI:
	dW = dV << 2
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(g+dW))) = int32(uint32(dT) >> (uint(bv) % 32))
	*(*int32)(unsafe.Add(a, uint32(dW+i))) = int32(uint32(dU) >> (uint(bv) % 32))
	dX = t - bv
	if dX != 0 {
		t = dX
		goto aL
	}
	goto m
cH:
	bo = g
	bp = dK + 4
	bq = i
	dM = O
	dN = dL
	dO = bn
cJ:
	br = 1
	bs = 4
	dP = bo + bs
	bt = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = 31
	*(*int32)(unsafe.Add(a, uint32(bo))) = int32(uint32(dM)>>(uint(br)%32)) | bt<<(uint(dQ)%32)
	dR = bq + bs
	fy = *(*int32)(unsafe.Add(a, uint32(dR)))
	fz = *(*int32)(unsafe.Add(a, uint32(bp)))
	bu = fy ^ fz&dJ
	*(*int32)(unsafe.Add(a, uint32(bq))) = bu<<(uint(dQ)%32) | int32(uint32(dN)>>(uint(br)%32))
	dS = dO - br
	if dS != 0 {
		bo = dP
		bp = bp + bs
		bq = dR
		dM = bt
		dN = bu
		dO = dS
		goto cJ
	}
	dT = bt
	dU = bu
	dV = bn
	goto cI
aQ:
	k = g
	bw = u
	v = i
	bx = s
	by = d
	bz = J
	bA = K
	w = L
	x = N
	bB = j
	goto aR
aS:
	d6 = 0
	goto aU
aX:
	ed = ec
	goto aY
aZ:
	bJ = bI
	goto a0
a1:
	ee = 8
	goto a2
a3:
	bL = bK
	goto a4
a5:
	ef = 4
	goto a6
a7:
	bN = bM
	goto a8
a9:
	eg = 2
	goto ba
bb:
	eh = bO
	goto bc
bI:
	ei = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if ei != 0 {
		goto cK
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ej = fP - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ej
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	S = *(*int32)(unsafe.Add(a, uint32(fQ+ej<<2)))
	if uint32(bP) <= uint32(S) {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	T = bP - S
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = ek - T
	bQ = 1
	bR = (ek - bQ) & 15
	if T&bQ == 0 {
		bS = T
		bT = bR
		goto t
	}
	el = 1
	em = T - el
	if bR != 0 {
		bS = em
		bT = bR - el
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fS
	bS = em
	bT = 15
t:
	if bP == S+bQ {
		goto s
	}
	bU = bT
	en = bS
cL:
	if bU == 0 {
		goto cM
	}
	bV = bU - 1
cN:
	if bV != 0 {
		goto cO
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fW
	eo = 15
cP:
	ep = en - 2
	if ep != 0 {
		bU = eo
		en = ep
		goto cL
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = S
	goto q
cK:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = ei - 1
	goto q
cM:
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fU
	bV = 15
	goto cN
cO:
	eo = bV - 1
	goto cP
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eq != 0 {
		goto cQ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	er = fX - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = er
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	fY = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	U = *(*int32)(unsafe.Add(a, uint32(fY+er<<2)))
	if uint32(bW) <= uint32(U) {
		goto u
	}
	es = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	V = bW - U
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = es - V
	bX = 1
	bY = (es - bX) & 15
	if V&bX == 0 {
		bZ = V
		b0 = bY
		goto v
	}
	et = 1
	eu = V - et
	if bY != 0 {
		bZ = eu
		b0 = bY - et
		goto v
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f0
	bZ = eu
	b0 = 15
v:
	if bW == U+bX {
		goto u
	}
	b1 = b0
	ev = bZ
cR:
	if b1 == 0 {
		goto cS
	}
	b2 = b1 - 1
cT:
	if b2 != 0 {
		goto cU
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f4
	ew = 15
cV:
	ex = ev - 2
	if ex != 0 {
		b1 = ew
		ev = ex
		goto cR
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = U
	goto r
cQ:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eq - 1
	goto r
cS:
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f2
	b2 = 15
	goto cT
cU:
	ew = b2 - 1
	goto cV
bD:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	X = W
	b3 = f5 + W<<2 - 4
cW:
	f6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if f6 != 0 {
		b4 = X
		goto cX
	}
	ey = 1
	if ey < X {
		X = X - ey
		b3 = b3 - 4
		goto cW
	}
	b4 = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b4
	ez = b4
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto bG
bH:
	eA = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eA != 0 {
		goto cY
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eB = f9 - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = eB
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(ga+eB<<2)))
	if uint32(b5) <= uint32(Y) {
		goto w
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Z = b5 - Y
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = eC - Z
	b6 = 1
	b7 = (eC - b6) & 15
	if Z&b6 == 0 {
		b8 = Z
		b9 = b7
		goto x
	}
	eD = 1
	eE = Z - eD
	if b7 != 0 {
		b8 = eE
		b9 = b7 - eD
		goto x
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gc
	b8 = eE
	b9 = 15
x:
	if b5 == Y+b6 {
		goto w
	}
	ca = b9
	eF = b8
cZ:
	if ca == 0 {
		goto c0
	}
	cb = ca - 1
c1:
	if cb != 0 {
		goto c2
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gg
	eG = 15
c3:
	eH = eF - 2
	if eH != 0 {
		ca = eG
		eF = eH
		goto cZ
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = Y
	goto p
cY:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eA - 1
	goto p
c0:
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ge
	cb = 15
	goto c1
c2:
	eG = cb - 1
	goto c3
bd:
	eI = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if eI != 0 {
		goto c4
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	eJ = gj - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = eJ
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(gk+eJ<<2)))
	if uint32(cc) <= uint32(aa) {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ab = cc - aa
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = eK - ab
	cd = 1
	ce = (eK - cd) & 15
	if ab&cd == 0 {
		cf = ab
		cg = ce
		goto z
	}
	eL = 1
	eM = ab - eL
	if ce != 0 {
		cf = eM
		cg = ce - eL
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gm
	cf = eM
	cg = 15
z:
	if cc == aa+cd {
		goto y
	}
	ch = cg
	eN = cf
c5:
	if ch == 0 {
		goto c6
	}
	ci = ch - 1
c7:
	if ci != 0 {
		goto c8
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gr
	eO = 15
c9:
	eP = eN - 2
	if eP != 0 {
		ch = eO
		eN = eP
		goto c5
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = aa
	goto o
c4:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = eI - 1
	goto o
c6:
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gp
	ci = 15
	goto c7
c8:
	eO = ci - 1
	goto c9
}
func Fn14821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var am, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, bN, fI, fJ, fK, fL int32
	var fM, bO, fN, fO, G, bP, i, fP, b, fQ, fR, fS, fT, fU, fV, bQ int32
	var fW, bR, fX, bS, fY, bT, fZ, bU, f0, bV, f1, bW, f2, bX, f3, bY int32
	var f4, r, f5, h, f6, g, f7, f8, f9, ga, gb, an, ao, ap, gc, bZ int32
	var gd, aq, ag, b0, b1, b2, ar, b3, b4, as, at, b5, b6, au, av, b7 int32
	var aw, ax, b8, ay, az, b9, ca, cb, cc, cd, ce, cf, cg, ge, aA, ch int32
	var ci, aB, cj, aC, aD, ck, aE, aF, cl, aG, aH, cm, cn, z, co, aI int32
	var H, gf, gg, gh, gi, gj, gk, gl, aJ, aK, aL, gm, cp, gn, aM, ah int32
	var cq, cr, cs, aN, ct, cu, aO, aP, cv, cw, aQ, aR, cx, aS, aT, cy int32
	var aU, aV, cz, cA, cB, cC, cD, cE, cF, cG, gp, aW, cH, cI, aX, cJ int32
	var aY, aZ, cK, a0, a1, cL, a2, a3, cM, cN, a4, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, a5, cO, gC, gD, gE, a6, a7, gF, cP int32
	var gG, I, j, cQ, gH, cR, gI, cS, gJ, cT, gK, cU, gL, cV, cW, X int32
	var J, cX, gM, cY, cZ, gN, c0, a8, gO, c1, c2, c3, gP, c4, a9, c5 int32
	var c6, ba, gQ, c7, c8, c9, gR, y, gS, gT, c, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, da, hl, db, hm, hn, ho, dc, hp, hq, hr int32
	var hs, ht, hu, bb, dd, de, bc, bd, be, df, hv, hw, hx, Y, ai, A int32
	var s, bf, hy, dg, hz, K, k, dh, hA, di, hB, dj, hC, dk, hD, dl int32
	var hE, dm, dn, Z, L, do, hF, dp, dq, hG, dr, bg, hH, ds, dt, du int32
	var hI, dv, bh, dw, dx, bi, hJ, dy, dz, dA, hK, B, t, bj, hL, dB int32
	var hM, N, l, dC, hN, dD, hO, dE, hP, dF, hQ, dG, hR, dH, dI, aa int32
	var O, dJ, hS, dK, dL, hT, dM, bk, hU, dN, dO, dP, hV, dQ, bl, dR int32
	var dS, bm, hW, dT, dU, dV, hX, C, u, bn, hY, dW, hZ, P, n, dX int32
	var h0, dY, h1, dZ, h2, d0, h3, d1, h4, d2, d3, ab, Q, d4, h5, d5 int32
	var d6, h6, d7, bo, h7, d8, d9, ea, h8, eb, bp, ec, ed, bq, h9, ee int32
	var ef, eg, ia, eh, ib, ei, ic, id, ej, ie, ig, ih, ii, ij, ik, br int32
	var ek, ac, D, v, bs, il, el, im, R, o, em, in, en, io, eo, ip int32
	var ep, iq, eq, ir, er, es, ad, S, et, is, eu, ev, it, ew, bt, iu int32
	var ex, ey, ez, iv, eA, bu, eB, eC, bv, iw, eD, eE, eF, ix, E, w int32
	var bw, iy, eG, iz, T, p, eH, iA, eI, iB, eJ, iC, eK, iD, eL, iE int32
	var eM, eN, ae, U, eO, iF, eP, eQ, iG, eR, bx, iH, eS, eT, eU, iI int32
	var eV, by, eW, eX, bz, iJ, eY, eZ, e0, iK, F, x, bA, iL, e1, iM int32
	var V, q, e2, iN, e3, iO, e4, iP, e5, iQ, e6, iR, e7, e8, af, W int32
	var e9, iS, fa, fb, iT, fc, bB, iU, fd, fe, ff, iV, fg, bC, fh, fi int32
	var bD, iW, fj, fk, fl, iX, fm, iY, fn, iZ, i0, fo, i1, i2, d, e int32
	var f, i3, i4, fp, i5, bE, bF, i6, i7, fq, i8, fr, bG, i9, aj, fs int32
	var ak, bH, bI, ft, fu, ja, jb, bJ, bK, bL, fv, jc, jd, bM, je, jf int32
	var fw, fx, al, jg int32
	am = 0
	fy = m.G0
	m.G0 = fy - 32
	fz = m.G0
	if fz < am {
		goto x
	}
	if l3 == 0 {
		goto d
	}
	fA = Fn14808(m, l0, l3)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		goto d
	}
	fC = Fn14804(m, l0, l1)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	al = fC
c:
	jg = m.G0
	m.G0 = jg + 32
	return al
x:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	if fF == 0 {
		goto y
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if fK == 0 {
		goto z
	}
	Fn14317(m, l4)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	G = 524304
	bP = 169
	i = Fn14790(m, l0)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if i == 0 {
		d = G
		e = am
		f = bP
		goto b
	}
	b = Fn14790(m, l0)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if b == 0 {
		goto A
	}
	if l3 == 0 {
		goto B
	}
	fU = Fn14791(m, i, l3)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU != 0 {
		goto e
	}
	d = G
	e = b
	f = 180
b:
	Fn14959(m)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	Fn14960(m, 8976224, f, 8615388)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	fp = 0
	Fn14961(m, 16, d, fp, fp)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bE = e
	bF = am
f:
	Fn14787(m, i)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	Fn14788(m, bE)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if l4 != 0 {
		goto C
	}
g:
	al = bF
	goto c
a:
	return 0
y:
	Fn14959(m)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	Fn14960(m, 8976224, 157, 8615388)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	bN = 0
	Fn14961(m, 16, 114, bN, bN)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	al = 0
	goto c
z:
	Fn14959(m)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	Fn14960(m, 8976224, 161, 8615388)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	bO = 0
	Fn14961(m, 16, 164, bO, bO)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	al = 0
	goto c
A:
	d = G
	e = 0
	f = bP
	goto b
e:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = fW | 4
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = fX | 4
	bS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = fY | 4
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = fZ | 4
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = f0 | 4
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = f1 | 4
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = f2 | 4
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = f3 | 4
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = f4 | 4
	r = Fn14319(m, l4)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	h = Fn14319(m, l4)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	g = Fn14319(m, l4)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if g == 0 {
		goto D
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ga = Fn14413(m, r, f8, f9, l4)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga == 0 {
		goto E
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ap = ao - 1
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if gc&4 != 0 {
		goto F
	}
	if ao == 0 {
		goto G
	}
	ge = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(ge+ap<<2)))
	ch = 0
	ci = 16
	aB = int32(uint32(aA) >> (uint(ci) % 32))
	if aB != 0 {
		goto H
	}
	cj = ch
I:
	if aB != 0 {
		goto J
	}
	aC = aA
K:
	aD = int32(uint32(aC) >> 8)
	if aD != 0 {
		goto L
	}
	ck = 0
M:
	if aD != 0 {
		goto N
	}
	aE = aC
O:
	aF = int32(uint32(aE) >> 4)
	if aF != 0 {
		goto P
	}
	cl = 0
Q:
	if aF != 0 {
		goto R
	}
	aG = aE
S:
	aH = int32(uint32(aG) >> 2)
	if aH != 0 {
		goto T
	}
	cm = 0
U:
	if aH != 0 {
		goto V
	}
	cn = aG
W:
	z = ap<<5 | base.B2i32(aA != ch) | cj | ck | cl | cm + base.B2i32(1 < uint32(cn))
h:
	co = 212
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = aI + 2
	gf = Fn14345(m, g, H)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf == 0 {
		goto X
	}
	gh = Fn14345(m, h, H)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh == 0 {
		goto Y
	}
	gj = Fn14344(m, g, l2)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj == 0 {
		goto Z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gl | 4
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = aK - 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if gm&4 != 0 {
		goto aa
	}
	if aK == 0 {
		goto ab
	}
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(gp+aL<<2)))
	cH = 0
	cI = 16
	aX = int32(uint32(aW) >> (uint(cI) % 32))
	if aX != 0 {
		goto ac
	}
	cJ = cH
ad:
	if aX != 0 {
		goto ae
	}
	aY = aW
af:
	aZ = int32(uint32(aY) >> 8)
	if aZ != 0 {
		goto ag
	}
	cK = 0
ah:
	if aZ != 0 {
		goto ai
	}
	a0 = aY
aj:
	a1 = int32(uint32(a0) >> 4)
	if a1 != 0 {
		goto ak
	}
	cL = 0
al:
	if a1 != 0 {
		goto am
	}
	a2 = a0
an:
	a3 = int32(uint32(a2) >> 2)
	if a3 != 0 {
		goto ao
	}
	cM = 0
ap:
	if a3 != 0 {
		goto aq
	}
	cN = a2
ar:
	a4 = aL<<5 | base.B2i32(aW != cH) | cJ | cK | cL | cM + base.B2i32(1 < uint32(cN))
i:
	if a4 <= z {
		goto as
	}
at:
	gr = Fn14384(m, g, g, r, l4)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if gr != 0 {
		goto j
	}
	d = 524291
	e = b
	f = 240
	goto b
B:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = Fn14791(m, i, fR)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS != 0 {
		goto e
	}
	d = G
	e = b
	f = 175
	goto b
D:
	d = 524291
	e = b
	f = 193
	goto b
E:
	d = 524291
	e = b
	f = 198
	goto b
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < bZ {
		goto au
	}
	cf = an
av:
	if ao != 0 {
		goto aw
	}
	cg = 0
ax:
	z = cg
	goto h
au:
	gd = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = gd
	ag = ap
	b0 = an
	b1 = bZ
	b2 = an
ay:
	if ag != 0 {
		goto az
	}
	ar = -1
aA:
	b3 = 0
	b4 = 16
	as = *(*int32)(unsafe.Add(a, uint32(aq)))
	at = int32(uint32(as) >> (uint(b4) % 32))
	if at != 0 {
		goto aB
	}
	b5 = b3
aC:
	b6 = 0
	if at != 0 {
		goto aD
	}
	au = as
aE:
	av = int32(uint32(au) >> 8)
	if av != 0 {
		goto aF
	}
	b7 = b6
aG:
	if av != 0 {
		goto aH
	}
	aw = au
aI:
	ax = int32(uint32(aw) >> 4)
	if ax != 0 {
		goto aJ
	}
	b8 = 0
aK:
	if ax != 0 {
		goto aL
	}
	ay = aw
aM:
	az = int32(uint32(ay) >> 2)
	if az != 0 {
		goto aN
	}
	b9 = 0
aO:
	if az != 0 {
		goto aP
	}
	ca = ay
aQ:
	if ag != 0 {
		goto aR
	}
	cb = b5 | base.B2i32(as != b6) | b7 | b8 | b9 + base.B2i32(1 < uint32(ca))
aS:
	cc = (ar^-1)&32 + b0 + cb
	cd = 1
	ce = b1 - cd
	if ce != 0 {
		aq = aq + 4
		ag = ag - cd
		b0 = cc
		b1 = ce
		b2 = ar
		goto ay
	}
	cf = cc
	goto av
az:
	ar = b2
	goto aA
aB:
	b5 = b4
	goto aC
aD:
	au = at
	goto aE
aF:
	b7 = 8
	goto aG
aH:
	aw = av
	goto aI
aJ:
	b8 = 4
	goto aK
aL:
	ay = ax
	goto aM
aN:
	b9 = 2
	goto aO
aP:
	ca = az
	goto aQ
aR:
	cb = b3
	goto aS
aw:
	cg = cf
	goto ax
G:
	z = 0
	goto h
H:
	cj = ci
	goto I
J:
	aC = aB
	goto K
L:
	ck = 8
	goto M
N:
	aE = aD
	goto O
P:
	cl = 4
	goto Q
R:
	aG = aF
	goto S
T:
	cm = 2
	goto U
V:
	cn = aH
	goto W
X:
	d = 524291
	e = b
	f = co
	goto b
Y:
	d = 524291
	e = b
	f = co
	goto b
Z:
	d = 524291
	e = b
	f = 228
	goto b
j:
	gt = Fn14677(m, g, aI)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt == 0 {
		goto aT
	}
	gv = Fn14380(m, h, g, r)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv == 0 {
		goto aU
	}
	gx = Fn14677(m, h, aI+1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx == 0 {
		goto aV
	}
	gz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gz | 4
	gA = Fn14380(m, g, h, r)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		goto aW
	}
	a5 = 0
	if z < a5 {
		a6 = a5
		goto k
	}
	cO = int32(uint32(z) >> 5)
	gC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gC <= cO {
		a6 = a5
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+cO<<2)))
	a6 = int32(uint32(gE)>>(uint(z)%32)) & 1
k:
	a7 = 0
	gF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gG = m.G0
	I = gG - 16
	if a6 != 0 {
		goto aX
	}
	j = a7
aY:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	cQ = j & (cP ^ gF)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cP ^ cQ
	gH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gH ^ cQ
	cR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	cS = j & (cR ^ gI)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cR ^ cS
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gJ ^ cS
	cT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	cU = j & (cT ^ gK) & 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cT ^ cU
	gL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gL ^ cU
	if H <= 0 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if H != 1 {
		goto aZ
	}
	c5 = a7
a0:
	c6 = c5 << 2
	ba = cV + c6
	gQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	c7 = c6 + cW
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	c9 = j & (c8 ^ gQ)
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8 ^ c9
	gR = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = gR ^ c9
l:
	y = 297
	gS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = Fn14345(m, gS, c)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU == 0 {
		goto a1
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gX = Fn14345(m, gW, c)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX == 0 {
		goto a2
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g0 = Fn14345(m, gZ, c)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if g0 == 0 {
		goto a3
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g3 = Fn14345(m, g2, c)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if g3 == 0 {
		goto a4
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g6 = Fn14345(m, g5, c)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 == 0 {
		goto a5
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g9 = Fn14345(m, g8, c)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 == 0 {
		goto a6
	}
	hb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hc = Fn14345(m, hb, c)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if hc == 0 {
		goto a7
	}
	he = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hf = Fn14345(m, he, c)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf == 0 {
		goto a8
	}
	hh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hi = Fn14345(m, hh, c)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi == 0 {
		goto a9
	}
	hk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if hk == 0 {
		goto ba
	}
bb:
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	dc = *(*int32)(unsafe.Add(a, uint32(ho)+212))
	if dc != 0 {
		goto bc
	}
	hr = Fn14791(m, b, i)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if hr == 0 {
		bb = 0
		goto m
	}
	ht = Fn14810(m, l0, l1, b, l4)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	bb = base.B2i32(ht != 0)
m:
	if bb == 0 {
		goto bd
	}
	if z <= 0 {
		ac = 1
		goto be
	}
	dd = 1
	de = dd
	bc = z + dd
bf:
	bd = bc - 2
	be = 0
	if bd < be {
		Y = be
		goto n
	}
	df = int32(uint32(bd) >> 5)
	hv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hv <= df {
		Y = be
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(g)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+df<<2)))
	Y = int32(uint32(hx)>>(uint(bd)%32)) & 1
n:
	ai = Y ^ de
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = 0
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hz = m.G0
	K = hz - 16
	if ai != 0 {
		goto bg
	}
	k = bf
bh:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dh = k & (dg ^ hy)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dg ^ dh
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = hA ^ dh
	di = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dj = k & (di ^ hB)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = di ^ dj
	hC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = hC ^ dj
	dk = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dl = k & (dk ^ hD) & 4
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dk ^ dl
	hE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = hE ^ dl
	if c <= 0 {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if c != 1 {
		goto bi
	}
	dw = bf
bj:
	dx = dw << 2
	bi = dm + dx
	hJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	dy = dx + dn
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dA = k & (dz ^ hJ)
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz ^ dA
	hK = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = hK ^ dA
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = 0
	hL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hM = m.G0
	N = hM - 16
	if ai != 0 {
		goto bk
	}
	l = bj
bl:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dC = l & (dB ^ hL)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = dB ^ dC
	hN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = hN ^ dC
	dD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dE = l & (dD ^ hO)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dD ^ dE
	hP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = hP ^ dE
	dF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	hQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dG = l & (dF ^ hQ) & 4
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dF ^ dG
	hR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = hR ^ dG
	if c <= 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if c != 1 {
		goto bm
	}
	dR = bj
bn:
	dS = dR << 2
	bm = dH + dS
	hW = *(*int32)(unsafe.Add(a, uint32(bm)))
	dT = dS + dI
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dV = l & (dU ^ hW)
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU ^ dV
	hX = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = hX ^ dV
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = 0
	hY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hZ = m.G0
	P = hZ - 16
	if ai != 0 {
		goto bo
	}
	n = bn
bp:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	dX = n & (dW ^ hY)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = dW ^ dX
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h0 ^ dX
	dY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	dZ = n & (dY ^ h1)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = dY ^ dZ
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h2 ^ dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	d1 = n & (d0 ^ h3) & 4
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d0 ^ d1
	h4 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h4 ^ d1
	if c <= 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c != 1 {
		goto bq
	}
	ec = bn
br:
	ed = ec << 2
	bq = d2 + ed
	h9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	ee = ed + d3
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	eg = n & (ef ^ h9)
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef ^ eg
	ia = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ia ^ eg
q:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ei = (eh ^ ib) & ai
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ei ^ eh
	ic = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ic ^ ei
	id = *(*int32)(unsafe.Add(a, uint32(l0)))
	ej = *(*int32)(unsafe.Add(a, uint32(id)+216))
	if ej != 0 {
		goto bs
	}
	ih = Fn14809(m, l0, b, l1, b, l4)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ih == 0 {
		br = 0
		goto r
	}
	ij = Fn14810(m, l0, l1, l1, l4)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	br = base.B2i32(ij != 0)
r:
	if br == 0 {
		goto bt
	}
	ek = bc - 1
	if 2 <= ek {
		de = Y
		bc = ek
		goto bf
	}
	ac = Y
be:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = 0
	il = *(*int32)(unsafe.Add(a, uint32(v)+4))
	el = *(*int32)(unsafe.Add(a, uint32(D)+4))
	im = m.G0
	R = im - 16
	if ac != 0 {
		goto bu
	}
	o = bs
bv:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	em = o & (el ^ il)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = el ^ em
	in = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = in ^ em
	en = *(*int32)(unsafe.Add(a, uint32(D)+12))
	io = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	eo = o & (en ^ io)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = en ^ eo
	ip = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ip ^ eo
	ep = *(*int32)(unsafe.Add(a, uint32(D)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	eq = o & (ep ^ iq) & 4
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ep ^ eq
	ir = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ir ^ eq
	if c <= 0 {
		goto s
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	if c != 1 {
		goto bw
	}
	eB = bs
bx:
	eC = eB << 2
	bv = er + eC
	iw = *(*int32)(unsafe.Add(a, uint32(bv)))
	eD = eC + es
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	eF = o & (eE ^ iw)
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE ^ eF
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ix ^ eF
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = 0
	iy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iz = m.G0
	T = iz - 16
	if ac != 0 {
		goto by
	}
	p = bw
bz:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eH = p & (eG ^ iy)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = eG ^ eH
	iA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = iA ^ eH
	eI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eJ = p & (eI ^ iB)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eI ^ eJ
	iC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = iC ^ eJ
	eK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eL = p & (eK ^ iD) & 4
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = eK ^ eL
	iE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = iE ^ eL
	if c <= 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	eN = *(*int32)(unsafe.Add(a, uint32(E)))
	if c != 1 {
		goto bA
	}
	eW = bw
bB:
	eX = eW << 2
	bz = eM + eX
	iJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	eY = eX + eN
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	e0 = p & (eZ ^ iJ)
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ ^ e0
	iK = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = iK ^ e0
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = 0
	iL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iM = m.G0
	V = iM - 16
	if ac != 0 {
		goto bC
	}
	q = bA
bD:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	e2 = q & (e1 ^ iL)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e1 ^ e2
	iN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = iN ^ e2
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	e4 = q & (e3 ^ iO)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e3 ^ e4
	iP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = iP ^ e4
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	e6 = q & (e5 ^ iQ) & 4
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = e5 ^ e6
	iR = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = iR ^ e6
	if c <= 0 {
		goto u
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(x)))
	e8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if c != 1 {
		goto bE
	}
	fh = bA
bF:
	fi = fh << 2
	bD = e7 + fi
	iW = *(*int32)(unsafe.Add(a, uint32(bD)))
	fj = fi + e8
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	fl = q & (fk ^ iW)
	*(*int32)(unsafe.Add(a, uint32(fj))) = fk ^ fl
	iX = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = iX ^ fl
u:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fn = (fm ^ iY) & ac
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fn ^ fm
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iZ ^ fn
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fo = *(*int32)(unsafe.Add(a, uint32(i0)+220))
	if fo == 0 {
		goto bG
	}
	i1 = m.T0[fo].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, i, l4)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 != 0 {
		goto bH
	}
	d = 136
	e = b
	f = 405
	goto b
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cp {
		goto bI
	}
	cF = aJ
bJ:
	if aK != 0 {
		goto bK
	}
	cG = 0
bL:
	a4 = cG
	goto i
bI:
	gn = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = gn
	ah = aL
	cq = aJ
	cr = cp
	cs = aJ
bM:
	if ah != 0 {
		goto bN
	}
	aN = -1
bO:
	ct = 0
	cu = 16
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	aP = int32(uint32(aO) >> (uint(cu) % 32))
	if aP != 0 {
		goto bP
	}
	cv = ct
bQ:
	cw = 0
	if aP != 0 {
		goto bR
	}
	aQ = aO
bS:
	aR = int32(uint32(aQ) >> 8)
	if aR != 0 {
		goto bT
	}
	cx = cw
bU:
	if aR != 0 {
		goto bV
	}
	aS = aQ
bW:
	aT = int32(uint32(aS) >> 4)
	if aT != 0 {
		goto bX
	}
	cy = 0
bY:
	if aT != 0 {
		goto bZ
	}
	aU = aS
b0:
	aV = int32(uint32(aU) >> 2)
	if aV != 0 {
		goto b1
	}
	cz = 0
b2:
	if aV != 0 {
		goto b3
	}
	cA = aU
b4:
	if ah != 0 {
		goto b5
	}
	cB = cv | base.B2i32(aO != cw) | cx | cy | cz + base.B2i32(1 < uint32(cA))
b6:
	cC = (aN^-1)&32 + cq + cB
	cD = 1
	cE = cr - cD
	if cE != 0 {
		aM = aM + 4
		ah = ah - cD
		cq = cC
		cr = cE
		cs = aN
		goto bM
	}
	cF = cC
	goto bJ
bN:
	aN = cs
	goto bO
bP:
	cv = cu
	goto bQ
bR:
	aQ = aP
	goto bS
bT:
	cx = 8
	goto bU
bV:
	aS = aR
	goto bW
bX:
	cy = 4
	goto bY
bZ:
	aU = aT
	goto b0
b1:
	cz = 2
	goto b2
b3:
	cA = aV
	goto b4
b5:
	cB = ct
	goto b6
bK:
	cG = cF
	goto bL
ab:
	a4 = 0
	goto i
ac:
	cJ = cI
	goto ad
ae:
	aY = aX
	goto af
ag:
	cK = 8
	goto ah
ai:
	a0 = aZ
	goto aj
ak:
	cL = 4
	goto al
am:
	a2 = a1
	goto an
ao:
	cM = 2
	goto ap
aq:
	cN = a3
	goto ar
as:
	gq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.B2i32(gq != 0) == 0 {
		goto j
	}
	goto at
aT:
	d = 524291
	e = b
	f = 256
	goto b
aU:
	d = 524291
	e = b
	f = 261
	goto b
aV:
	d = 524291
	e = b
	f = 272
	goto b
aW:
	d = 524291
	e = b
	f = 277
	goto b
aX:
	j = -1
	goto aY
aZ:
	X = cW
	J = cV
	cX = a7
b7:
	gM = *(*int32)(unsafe.Add(a, uint32(J)))
	cY = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	cZ = j & (cY ^ gM)
	*(*int32)(unsafe.Add(a, uint32(X))) = cY ^ cZ
	gN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = gN ^ cZ
	c0 = 4
	a8 = J + c0
	gO = *(*int32)(unsafe.Add(a, uint32(a8)))
	c1 = X + c0
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	c3 = j & (c2 ^ gO)
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2 ^ c3
	gP = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = gP ^ c3
	c4 = 8
	a9 = cX + 2
	if H&2147483646 != a9 {
		X = X + c4
		J = J + c4
		cX = a9
		goto b7
	}
	if H&1 == 0 {
		goto l
	}
	c5 = a9
	goto a0
a1:
	d = 524291
	e = b
	f = y
	goto b
a2:
	d = 524291
	e = b
	f = y
	goto b
a3:
	d = 524291
	e = b
	f = y
	goto b
a4:
	d = 524291
	e = b
	f = y
	goto b
a5:
	d = 524291
	e = b
	f = y
	goto b
a6:
	d = 524291
	e = b
	f = y
	goto b
a7:
	d = 524291
	e = b
	f = y
	goto b
a8:
	d = 524291
	e = b
	f = y
	goto b
a9:
	d = 524291
	e = b
	f = y
	goto b
ba:
	da = 303
	hl = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(hl)+108))
	if db == 0 {
		d = G
		e = b
		f = da
		goto b
	}
	hm = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, l4)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	if hm == 0 {
		d = G
		e = b
		f = da
		goto b
	}
	goto bb
bc:
	hp = m.T0[dc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, i, l4)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	bb = hp
	goto m
bd:
	d = 153
	e = b
	f = 309
	goto b
bt:
	d = 162
	e = b
	f = 390
	goto b
bg:
	k = -1
	goto bh
bi:
	Z = dn
	L = dm
	do = bf
b8:
	hF = *(*int32)(unsafe.Add(a, uint32(L)))
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	dq = k & (dp ^ hF)
	*(*int32)(unsafe.Add(a, uint32(Z))) = dp ^ dq
	hG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = hG ^ dq
	dr = 4
	bg = L + dr
	hH = *(*int32)(unsafe.Add(a, uint32(bg)))
	ds = Z + dr
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	du = k & (dt ^ hH)
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt ^ du
	hI = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = hI ^ du
	dv = 8
	bh = do + 2
	if c&2147483646 != bh {
		Z = Z + dv
		L = L + dv
		do = bh
		goto b8
	}
	if c&1 == 0 {
		goto o
	}
	dw = bh
	goto bj
bk:
	l = -1
	goto bl
bm:
	aa = dI
	O = dH
	dJ = bj
b9:
	hS = *(*int32)(unsafe.Add(a, uint32(O)))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dL = l & (dK ^ hS)
	*(*int32)(unsafe.Add(a, uint32(aa))) = dK ^ dL
	hT = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = hT ^ dL
	dM = 4
	bk = O + dM
	hU = *(*int32)(unsafe.Add(a, uint32(bk)))
	dN = aa + dM
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	dP = l & (dO ^ hU)
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO ^ dP
	hV = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hV ^ dP
	dQ = 8
	bl = dJ + 2
	if c&2147483646 != bl {
		aa = aa + dQ
		O = O + dQ
		dJ = bl
		goto b9
	}
	if c&1 == 0 {
		goto p
	}
	dR = bl
	goto bn
bo:
	n = -1
	goto bp
bq:
	ab = d3
	Q = d2
	d4 = bn
ca:
	h5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	d6 = n & (d5 ^ h5)
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5 ^ d6
	h6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h6 ^ d6
	d7 = 4
	bo = Q + d7
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	d8 = ab + d7
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	ea = n & (d9 ^ h7)
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9 ^ ea
	h8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8 ^ ea
	eb = 8
	bp = d4 + 2
	if c&2147483646 != bp {
		ab = ab + eb
		Q = Q + eb
		d4 = bp
		goto ca
	}
	if c&1 == 0 {
		goto q
	}
	ec = bp
	goto br
bs:
	ie = m.T0[ej].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, i, l4)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	br = ie
	goto r
bu:
	o = -1
	goto bv
bw:
	ad = es
	S = er
	et = bs
cb:
	is = *(*int32)(unsafe.Add(a, uint32(S)))
	eu = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	ev = o & (eu ^ is)
	*(*int32)(unsafe.Add(a, uint32(ad))) = eu ^ ev
	it = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = it ^ ev
	ew = 4
	bt = S + ew
	iu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ex = ad + ew
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	ez = o & (ey ^ iu)
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey ^ ez
	iv = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = iv ^ ez
	eA = 8
	bu = et + 2
	if c&2147483646 != bu {
		ad = ad + eA
		S = S + eA
		et = bu
		goto cb
	}
	if c&1 == 0 {
		goto s
	}
	eB = bu
	goto bx
by:
	p = -1
	goto bz
bA:
	ae = eN
	U = eM
	eO = bw
cc:
	iF = *(*int32)(unsafe.Add(a, uint32(U)))
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eQ = p & (eP ^ iF)
	*(*int32)(unsafe.Add(a, uint32(ae))) = eP ^ eQ
	iG = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = iG ^ eQ
	eR = 4
	bx = U + eR
	iH = *(*int32)(unsafe.Add(a, uint32(bx)))
	eS = ae + eR
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	eU = p & (eT ^ iH)
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT ^ eU
	iI = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = iI ^ eU
	eV = 8
	by = eO + 2
	if c&2147483646 != by {
		ae = ae + eV
		U = U + eV
		eO = by
		goto cc
	}
	if c&1 == 0 {
		goto t
	}
	eW = by
	goto bB
bC:
	q = -1
	goto bD
bE:
	af = e8
	W = e7
	e9 = bA
cd:
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	fa = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	fb = q & (fa ^ iS)
	*(*int32)(unsafe.Add(a, uint32(af))) = fa ^ fb
	iT = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = iT ^ fb
	fc = 4
	bB = W + fc
	iU = *(*int32)(unsafe.Add(a, uint32(bB)))
	fd = af + fc
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	ff = q & (fe ^ iU)
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe ^ ff
	iV = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = iV ^ ff
	fg = 8
	bC = e9 + 2
	if c&2147483646 != bC {
		af = af + fg
		W = W + fg
		e9 = bC
		goto cd
	}
	if c&1 == 0 {
		goto u
	}
	fh = bC
	goto bF
bG:
	bE = b
	bF = 1
	goto f
bH:
	bE = b
	bF = 1
	goto f
C:
	fq = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if fq != 0 {
		goto ce
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	fr = i8 - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = fr
	bG = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(i9+fr<<2)))
	if uint32(bG) <= uint32(aj) {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ak = bG - aj
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = fs - ak
	bH = 1
	bI = (fs - bH) & 15
	if ak&bH == 0 {
		bJ = ak
		bK = bI
		goto w
	}
	ft = 1
	fu = ak - ft
	if bI != 0 {
		bJ = fu
		bK = bI - ft
		goto w
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jb
	bJ = fu
	bK = 15
w:
	if bG == aj+bH {
		goto v
	}
	bL = bK
	fv = bJ
cf:
	if bL == 0 {
		goto cg
	}
	bM = bL - 1
ch:
	if bM != 0 {
		goto ci
	}
	je = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jf
	fw = 15
cj:
	fx = fv - 2
	if fx != 0 {
		bL = fw
		fv = fx
		goto cf
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = aj
	goto g
ce:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = fq - 1
	goto g
cg:
	jc = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = jd
	bM = 15
	goto ch
ci:
	fw = bM - 1
	goto cj
}
func Fn15019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, d, C, b, D, E, F, n, G, H, I, J, K, L, p, N int32
	var q, O, P, e, c, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, r, aC, aD, aE, f int32
	var g, h, aF, i, aG, j, aH, o, aI, s, aJ, t, aK, aL, u, aM int32
	var aN, aO, k, v, w, aP, aQ, aR, aS, aT, aU, x, aV, aW, y, z int32
	var aX, aY, aZ, a0, a1, l int32
	var a2, a3, a4, a5, a6, a7, A, a8, a9 int64
	B = m.G0
	d = B - 160
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15839(m, 112, 8975110, 758)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = Fn15088(m, l2, l0, 9790, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8975110, 848, 8695714)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 6, 786691, p, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aW != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y - z
	if z < y {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15841(m, aX, 8975110, 1011)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15975(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15841(m, b, 8975110, 1014)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
	l = 0
e:
	m.G0 = d + 160
	return l
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8975110, 840, 8695714)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 524294, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = n
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	q = Fn15767(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if q == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	e = 0
	c = C
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Q {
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
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	default:
	}
b:
	c = c + 8
	goto c
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != -1 {
		goto m
	}
	goto l
n:
	switch e {
	case 0:
		goto F
	default:
	case 5, 6:
		goto i
	}
G:
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8975110, 952, 8695714)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 6, 193, r, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
E:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	c = c + 8
	goto c
C:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	c = c + 8
	goto c
A:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	c = c + 8
	goto c
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	c = c + 8
	goto c
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	c = c + 8
	goto c
x:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	c = c + 8
	goto c
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	c = c + 8
	goto c
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	c = c + 8
	goto c
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	c = c + 8
	goto c
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	e = e + 1
	c = c + 8
	goto c
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	c = c + 8
	goto c
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	e = e + 1
	c = c + 8
	goto c
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	e = e + 1
	c = c + 8
	goto c
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	e = e + 1
	c = c + 8
	goto c
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	e = e + 1
	c = c + 8
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	e = e + 1
	c = c + 8
	goto c
i:
	if l2 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = f
	g = d + 32
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d + 148
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = 8772155
	h = d + 12
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + 144
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = 8773817
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aF
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = a3
	i = d + 12
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + 156
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = 8768597
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aG
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = a5
	j = d + 12
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d + 152
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 8461199
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aH
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = a7
	o = d + 12
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(o))) = A
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = aI
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = a9
	s = 0
	if b == s {
		k = s
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aJ == 0 {
		k = -1
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto J
	}
	aN = m.T0[t].(func(*base.Module, int32) int32)(m, d+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = aN
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if v < 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if w < 0 {
		goto g
	}
	if k <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	aP = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if aP != 0 {
		goto K
	}
L:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if aR == 0 {
		l = b
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS | 8
	l = b
	goto e
F:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az != 0 {
		goto i
	}
	goto G
H:
	aD = Fn15978(m, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto d
	}
	goto I
J:
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14960(m, 8977335, 65, 8581689)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, 197, u, u)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = 0
	goto f
g:
	Fn14959(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn14960(m, 8975110, 961, 8695714)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 6, 225, x, x)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ | 2
	goto L
}
func Fn15147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, ac, b, ad, ae, A, af, ag, ah, ai, aj, ak, c, al, am, an int32
	var p, ao, B, ap, C, aq, ar, D, as, at, au, av, E, aw, q, F int32
	var ax, ay, G, az, aA, aB, aC, H, aD, r, aE, aF, I, aG, aH, aI int32
	var aJ, J, aK, aL, aM, K, aN, g, L, s, aO, h, aP, d, aQ, i int32
	var aR, aS, aT, N, aU, aV, aW, aX, aY, j, aZ, a0, O, a1, a2, a3 int32
	var k, t, a4, e, u, v, l, a5, a6, a7, n, a8, a9, P, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, w, Q, bk, x, bl, bm, R, bn int32
	var bo, bp, bq, S, br, y, bs, bt, bu, bv, T, bw, bx, by, bz, U int32
	var bA, z, bB, bC, V, bD, bE, bF, bG, bH, W, X, bI, bJ, Y, bK int32
	var Z, aa, bL, bM, bN, bO, bP, bQ, bR, bS, bT, f int32
	var bU, ab int64
	_, _, _, _ = aX, bE, bM, bQ
	o = 0
	ac = m.G0
	b = ac - 48
	m.G0 = b
	if l0 == o {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ah != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8972700, 357, 8405833)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14961(m, 59, 524550, 8410578, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = o
d:
	m.G0 = b + 48
	return f
n:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8972700, 352, 8405833)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 59, 786690, A, A)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		f = o
		goto d
	}
a:
	return 0
h:
	c = Fn15839(m, 56, 8982381, 613)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if B != 0 {
		goto p
	}
q:
	if l2 != 0 {
		goto r
	}
	C = 0
s:
	if C == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if at != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	q = 1
i:
	if q == 0 {
		goto c
	}
	if l3 != 0 {
		goto v
	}
w:
	if c == 0 {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aH != 0 {
		goto y
	}
	if l1 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	g = 1
f:
	if g == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if L == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if s == 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+40))
	h = aO
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aP == 0 {
		goto e
	}
	d = Fn15839(m, 20, 8972700, 252)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	i = Fn16444(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if i != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto E
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aX = Fn15465(m, aW, 9834, b+40)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if aZ&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	bU = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(bU, int64(32))
	a1 = Fn15787(m, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if j == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	k = a3
H:
	if 0 < k {
		goto I
	}
J:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ba)
	Fn15137(m, h, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	bd = bc | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bd)
	Fn15137(m, h, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, bf, 8972700, 313)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn16448(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bj == 0 {
		goto K
	}
	Fn14959(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn14960(m, 8972700, 316, 8405893)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 59, 524303, V, V)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
b:
	bQ = Fn15131(m, c, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn15841(m, d, 8972700, 337)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
c:
	Fn15139(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = 0
	goto d
o:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8972700, 363, 8405833)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 59, 524347, p, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = p
	goto d
p:
	ap = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ap != 0 {
	}
	goto q
r:
	C = c
	goto s
t:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8986818, 196, 8807658)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 59, 786690, D, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = 0
	goto i
u:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8986818, 201, 8807658)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 59, 786689, E, E)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = 0
	goto i
v:
	if l3 != 0 {
		goto L
	}
	F = 0
M:
	if F == 0 {
		goto N
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aA != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	r = 1
j:
	if r == 0 {
		goto c
	}
	goto w
L:
	F = c
	goto M
N:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8986818, 213, 8802043)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 59, 786690, G, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = 0
	goto j
O:
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8986818, 218, 8802043)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 59, 786689, H, H)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = 0
	goto j
x:
	Fn14959(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn14960(m, 8986818, 174, 8654552)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 59, 786690, I, I)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = 0
	goto f
y:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8986818, 179, 8654552)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 59, 786689, J, J)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = 0
	goto f
z:
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8986818, 184, 8654552)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 59, 524550, K, K)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	g = 0
	goto f
P:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn16448(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
e:
	if c == 0 {
		goto Q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bH == 0 {
		goto R
	}
	W = 369
	X = 786689
S:
	Fn14959(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn14960(m, 8986818, W, 9000515)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 59, X, Y, Y)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Z = 0
T:
	if Z == 0 {
		goto c
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = 8516510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ab
	bM = Fn15138(m, c, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = c
	goto d
A:
	h = 0
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 9833
	goto D
E:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8972700, 261, 8405893)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 59, 524303, N, N)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
F:
	Fn16448(m, j)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
G:
	k = -1
	goto H
I:
	t = Fn15743(m, k, 4, 8972700, 288)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if t == 0 {
		goto P
	}
	e = 0
	u = t
U:
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = 0
	if v == l {
		n = l
		goto g
	}
	if e < 0 {
		n = l
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a5 <= e {
		n = l
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+e<<2)))
	n = a7
g:
	a8 = Fn15786(m, a1, n)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	P = e + 1
	if k != P {
		e = P
		u = u + 4
		goto U
	}
	goto J
V:
	bE = Fn15131(m, c, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn15841(m, d, 8972700, 337)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
K:
	w = 0
	if c == w {
		x = w
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		x = w
		goto k
	}
	bk = Fn16461(m, Q)
	a = m.M
	x = bk
k:
	if x == 0 {
		goto V
	}
	if c == 0 {
		goto W
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bo != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9836
	y = 1
l:
	if y == 0 {
		goto b
	}
	bs = Fn15131(m, c, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto b
	}
	if c == 0 {
		goto Y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bx != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9837
	z = 1
m:
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	goto e
W:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8986818, 387, 8487766)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 59, 786690, R, R)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	y = 0
	goto l
X:
	Fn14959(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14960(m, 8986818, 392, 8487766)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 59, 786689, S, S)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	y = 0
	goto l
Y:
	Fn14959(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn14960(m, 8986818, 421, 8624503)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 59, 786690, T, T)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	z = 0
	goto m
Z:
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8986818, 426, 8624503)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 59, 786689, U, U)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	z = 0
	goto m
R:
	Z = 1
	goto T
Q:
	W = 364
	X = 786690
	goto S
}
func Fn15476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var h, ax, b, ay, az, G, H, aA, aB, c, aC, aD, aE, I, aF, J int32
	var K, L, aG, e, i, aH, v, aI, aJ, aK, aL, aM, N, aN, aO, O int32
	var aP, P, aQ, aR, aS, aT, Q, aU, p, aV, q, aW, aX, w, aY, aZ int32
	var a0, a1, r, a2, a3, x, a4, a5, a6, a7, a8, y, a9, ba, bb, bc int32
	var R, bd, be, S, bf, T, z, A, bg, bh, bi, U, bj, V, bk, W int32
	var bl, bm, bn, bo, B, bp, bq, br, bs, X, bt, bu, Y, bv, C, j int32
	var Z, aa, bw, bx, by, bz, bA, ab, bB, bC, bD, ac, bE, ad, bF, ae int32
	var af, bG, bH, bI, ag, bJ, bK, bL, bM, bN, bO, bP, ah, ai, bQ, l int32
	var aj, bR, ak, D, bS, E, al, bT, bU, bV, bW, bX, am, bY, f, d int32
	var k, s, bZ, b0, n, b1, b2, b3, b4, b5, F, b6, b7, t, b8, g int32
	var an, u, ao, b9, ca, cb, cc, ap, cd, ce, cf, cg, aq, ch, ar, ci int32
	var as, cj, ck, at, cl, cm, cn, co, au, cp, cq, cr, cs, av, ct, cu int32
	var aw, cv, cw, o int32
	_, _, _, _, _, _, _ = aC, aJ, aQ, bx, bC, bK, bU
	h = 0
	ax = m.G0
	b = ax - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	base.MemoryFill(m, b - -64, h, int32(80))
	ay = Fn15017(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		o = h
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto k
	}
l:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB & -2049
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = Fn14963(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aE == 0 {
		goto g
	}
	if l6 != 0 {
		e = h
		i = 0
		goto e
	}
	I = 0
	if G == I {
		e = h
		i = I
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if l7 != 0 {
		goto m
	}
	J = 128
n:
	if aF != J {
		e = h
		i = 0
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if K == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = K
	i = base.B2i32(aG != 0)
e:
	if l5 == 0 {
		goto p
	}
	v = l5
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aI == 0 {
		goto r
	}
	if i == 0 {
		goto s
	}
	p = 0
	if l2|l3 != 0 {
		f = l3
		d = e
		k = p
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn15109(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if q == 0 {
		f = q
		d = e
		k = p
		goto f
	}
	aX = Fn27948(m, q, 9100117)
	a = m.M
	if aX != 0 {
		f = q
		d = e
		k = p
		goto f
	}
	f = 0
	d = e
	k = p
f:
	if l1 != 0 {
		goto t
	}
u:
	if l2 != 0 {
		goto v
	}
	n = 0
	if i|base.B2i32(f != n) == n {
		goto w
	}
	if f == 0 {
		g = n
		goto b
	}
	F = f
x:
	Fn15011(m, l0, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = Fn15034(m, b7, F, v)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	if t != 0 {
		goto y
	}
z:
	g = F
b:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an != 0 {
		goto A
	}
	u = 9355702
B:
	if l7 != 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ap != 0 {
		aq = ap
		goto h
	}
	Fn14959(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn14960(m, 8978150, 251, 8473973)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	Fn14961(m, 6, 237, 8560620, b+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
c:
	Fn15647(m, c)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	cv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15461(m, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	o = aw
d:
	m.G0 = b + 160
	return o
a:
	return 0
k:
	H = Fn15646(m, l4, l6, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	if H == 0 {
		o = h
		goto d
	}
	goto l
D:
	bU = Fn14966(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn14960(m, 8978150, 104, 8473973)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 6, 134, am, am)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
g:
	bK = Fn14964(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15461(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn14960(m, 8978150, 286, 8473973)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ai = 0
	bQ = m.G0
	l = bQ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if aj != 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ak == 0 {
		E = ai
		goto i
	}
	D = 0
	Fn15414(m, D, D, D, l+12, ak)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = bS
i:
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if l7 != 0 {
		goto F
	}
	al = 8474120
G:
	Fn14961(m, 6, 150, al, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	o = h
	goto d
m:
	J = 256
	goto n
o:
	L = 0
	e = L
	i = L
	goto e
p:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aH
	goto q
r:
	aJ = Fn14966(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8978150, 79, 8473973)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 6, 154, N, N)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
j:
	w = Fn15457(m, O, 12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if w == 0 {
		goto D
	}
	Fn15666(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15461(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = Fn15667(m, a2, w, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if x != 0 {
		goto H
	}
	z = r
	A = r
I:
	if A != 0 {
		goto J
	}
	Fn15666(m, z)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15461(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = Fn15082(m, V, 12, w, bk, 10055, 10056, 10057)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if W == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = Fn15458(m, V, bn, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	if B != 0 {
		goto K
	}
	Y = U
L:
	Fn15461(m, B)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	C = Y
M:
	j = W
	Z = C
	aa = base.B2i32(C == 0)
N:
	if aa != 0 {
		goto O
	}
	bC = Fn14964(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	if l7 != 0 {
		goto P
	}
	ac = 128
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	bE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad == 0 {
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ad)+108))
	ae = bF
S:
	af = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, ae, v)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	if af != 0 {
		f = l3
		d = j
		k = Z
		goto f
	}
	Fn14959(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn14960(m, 8978150, 193, 8473973)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 6, 134, ag, ag)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
s:
	Fn15647(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	if P == 0 {
		goto j
	}
	if O == P {
		goto j
	}
	aQ = Fn14966(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8978150, 97, 8473973)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 6, 786691, Q, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = Fn15458(m, a5, a7, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	if y != 0 {
		goto T
	}
	S = r
U:
	Fn15461(m, y)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	T = S
V:
	z = x
	A = T
	goto I
T:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = Fn15592(m, ba, bb, b+156, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if be != 0 {
		T = R
		goto V
	}
	S = R
	goto U
J:
	j = z
	Z = A
	aa = 0
	goto N
K:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = Fn15592(m, bq, br, b+156, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bu != 0 {
		C = X
		goto M
	}
	Y = X
	goto L
O:
	Fn15666(m, j)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn14966(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn14960(m, 8978150, 179, 8473973)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 6, 134, ab, ab)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
P:
	ac = 256
	goto Q
R:
	ae = 0
	goto S
E:
	bR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = bR
	goto i
F:
	al = 8473733
	goto G
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	if f != 0 {
		g = f
		goto b
	}
	s = Fn15109(m, l2)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if s == 0 {
		g = s
		goto b
	}
	b0 = Fn27948(m, s, 9100117)
	a = m.M
	if b0 != 0 {
		g = s
		goto b
	}
	g = 0
	goto b
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b2 = Fn15456(m, b1, k, b - -64, 80)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 <= 0 {
		g = n
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	if b4^1162104405|(b5^70) != 0 {
		F = b - -64
		goto x
	}
	g = n
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto z
A:
	u = an
	goto B
h:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, ch, g, k, l8)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	as = 0
	if base.B2i32(g == 0)&base.B2i32(ar <= as) == as {
		goto W
	}
	if l2 == 0 {
		goto X
	}
Y:
	Fn14959(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn14960(m, 8978150, 272, 8473973)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cs
	if l7 != 0 {
		goto Z
	}
	av = 8560620
aa:
	Fn14961(m, 6, 234, av, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto c
C:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ao != 0 {
		aq = ao
		goto h
	}
	Fn14959(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn14960(m, 8978150, 243, 8473973)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	Fn14961(m, 6, 237, 8560505, b+48)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto c
W:
	if ar <= 0 {
		goto ab
	}
	cj = Fn15663(m, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	at = base.B2i32(0 < cj)
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15461(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	o = at
	goto d
ab:
	at = 0
	goto ac
X:
	Fn14959(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn14960(m, 8978150, 271, 8473973)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	au = 0
	Fn14961(m, 6, 158, au, au)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto Y
Z:
	av = 8560505
	goto aa
}
func Fn16411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, f4, f5, B, aA, aB, aC, f6, cx, f7, aD, Q, cy, cz, cA, aE int32
	var cB, cC, aF, aG, cD, cE, aH, aI, cF, aJ, aK, cG, aL, aM, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, f8, aN, cP, cQ, aO, cR, aP, aQ, cS, aR int32
	var aS, cT, aT, aU, cU, cV, aV, f9, ga, cW, gb, r, s, aW, gc, c int32
	var cX, cY, R, S, gd, ge, t, u, g, aX, cZ, aY, c0, C, D, c1 int32
	var c2, aZ, c3, c4, a0, c5, c6, c7, c8, c9, T, gf, da, a1, db, a2 int32
	var dc, a3, dd, de, df, dg, dh, U, di, gg, V, dj, dk, a4, a5, W int32
	var dl, dm, gh, X, dn, do, gi, Y, dp, dq, dr, ds, E, dt, gj, Z int32
	var du, a6, a7, aa, dv, dw, gk, ab, dx, dy, gl, ac, dz, dA, dB, n int32
	var dC, gm, gn, dD, gp, F, a8, a9, ba, gq, dE, gr, bb, ad, dF, dG int32
	var dH, bc, dI, dJ, bd, be, dK, dL, bf, bg, dM, bh, bi, dN, bj, bk int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, gs, bl, dW, dX, bm, dY, bn, bo int32
	var dZ, bp, bq, d0, br, bs, d1, d2, bt, G, bu, bv, bw, gt, d3, gu int32
	var bx, ae, d4, d5, d6, by, d7, d8, bz, bA, d9, ea, bB, bC, eb, bD int32
	var bE, ec, bF, bG, ed, ee, ef, eg, eh, ei, ej, ek, gv, bH, el, em int32
	var bI, en, bJ, bK, eo, bL, bM, ep, bN, bO, eq, er, bP, gw, gx, es int32
	var gy, h, gz, b, gA, gB, l, gC, v, gD, gE, gF, et, gG, H, bQ int32
	var bR, bS, gH, eu, gI, bT, af, ev, ew, ex, bU, ey, ez, bV, bW, eA int32
	var eB, bX, bY, eC, bZ, b0, eD, b1, b2, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, gJ, b3, eM, eN, b4, eO, b5, b6, eP, b7, b8, eQ, b9, ca, eR int32
	var eS, cb, d, i, gK, gL, gM, eT, gN, gO, gP, w, cc, gQ, e, eU int32
	var eV, ag, ah, gR, gS, x, y, j, cd, eW, ce, eX, I, J, eY, eZ int32
	var cf, e0, e1, cg, e2, e3, e4, e5, e6, ai, gT, e7, ch, e8, ci, e9 int32
	var cj, fa, fb, fc, fd, fe, aj, ff, gU, ak, fg, fh, ck, cl, al, fi int32
	var fj, gV, am, fk, fl, gW, an, fm, fn, fo, fp, K, fq, gX, ao, fr int32
	var cm, cn, ap, fs, ft, gY, aq, fu, fv, gZ, ar, fw, fx, fy, o, fz int32
	var g0, g1, fA, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, k, fB, hl, hm, fC, hn, fD, L, fE, fF int32
	var ho, hp, fG, hq, fH, hr, hs, fI, ht, as, z, hu, hv, hw, fJ, hx int32
	var N, hy, hz, fK, hA, hB, hC, hD, fL, hE, fM, co, O, hF, hG, hH int32
	var fN, hI, A, fO, fP, hJ, hK, fQ, hL, fR, hM, hN, fS, hO, hP, hQ int32
	var fT, hR, P, hS, hT, fU, hU, cp, p, at, hV, hW, fV, hX, f, au int32
	var av, aw, fW, hY, fX, cq, hZ, ax, fY, ay, cr, cs, fZ, f0, h0, h1 int32
	var ct, cu, cv, f1, h2, h3, cw, h4, h5, f2, f3, h6, h7, az, h8 int32
	q = 0
	f4 = m.G0
	m.G0 = f4 - 32
	f5 = m.G0
	if f5 < q {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aC = aB - 1
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if f6&4 != 0 {
		goto y
	}
	if aB == 0 {
		goto z
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(B)))
	aN = *(*int32)(unsafe.Add(a, uint32(f8+aC<<2)))
	cP = 0
	cQ = 16
	aO = int32(uint32(aN) >> (uint(cQ) % 32))
	if aO != 0 {
		goto A
	}
	cR = cP
B:
	if aO != 0 {
		goto C
	}
	aP = aN
D:
	aQ = int32(uint32(aP) >> 8)
	if aQ != 0 {
		goto E
	}
	cS = 0
F:
	if aQ != 0 {
		goto G
	}
	aR = aP
H:
	aS = int32(uint32(aR) >> 4)
	if aS != 0 {
		goto I
	}
	cT = 0
J:
	if aS != 0 {
		goto K
	}
	aT = aR
L:
	aU = int32(uint32(aT) >> 2)
	if aU != 0 {
		goto M
	}
	cU = 0
N:
	if aU != 0 {
		goto O
	}
	cV = aT
P:
	aV = aC<<5 | base.B2i32(aN != cP) | cR | cS | cT | cU + base.B2i32(1 < uint32(cV))
j:
	if 16385 <= aV {
		goto Q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aW = 0
	gc = m.G0
	c = gc - 16
	if s != 0 {
		goto R
	}
	cX = aW
S:
	if cX == 0 {
		goto T
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if gd&4 == 0 {
		goto U
	}
V:
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t < u {
		goto W
	}
	g = u
X:
	if g <= 0 {
		U = aW
		goto Y
	}
	aX = S
	cZ = aW
	aY = R
	c0 = g
Z:
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	D = *(*int32)(unsafe.Add(a, uint32(aY)))
	c1 = C ^ D
	c2 = 31
	aZ = (C - D ^ D | c1 ^ C) >> (uint(c2) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	c3 = -1
	c4 = aZ ^ c3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c4
	a0 = (D ^ (C ^ (D - C) | c1)) >> (uint(c2) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	c5 = a0 ^ c3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c5
	c6 = 1
	c7 = c5&(aZ|cZ&c4) | a0&c6
	c8 = 4
	c9 = c0 - c6
	if c9 != 0 {
		aX = aX + c8
		cZ = c7
		aY = aY + c8
		c0 = c9
		goto Z
	}
	U = c7
Y:
	if t <= u {
		E = U
		goto k
	}
	di = t - g
	if di&1 != 0 {
		goto aa
	}
	a4 = U
	a5 = g
ab:
	if di == 1 {
		E = a4
		goto k
	}
	W = S + a5<<2
	dl = t - a5
	dm = a4
ac:
	gh = *(*int32)(unsafe.Add(a, uint32(W)))
	if gh != 0 {
		goto ad
	}
	X = -1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	dn = -1
	do = X ^ dn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = do
	gi = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if gi != 0 {
		goto af
	}
	Y = dn
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	dp = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dp
	dq = 1
	dr = dp&dq | Y&(do&dq|dm&X)
	ds = dl - 2
	if ds != 0 {
		W = W + 8
		dl = ds
		dm = dr
		goto ac
	}
	E = dr
k:
	if u <= t {
		n = E
		goto c
	}
	dt = u - g
	if dt&1 != 0 {
		goto ah
	}
	a6 = E
	a7 = g
ai:
	if dt == 1 {
		n = a6
		goto c
	}
	aa = R + a7<<2
	dv = u - a7
	dw = a6
aj:
	gk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gk != 0 {
		goto ak
	}
	ab = -1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	dx = -1
	dy = ab ^ dx
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dy
	gl = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if gl != 0 {
		goto am
	}
	ac = dx
an:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	dz = ac ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dz
	dA = dz | ac&(dy|dw&ab)
	dB = dv - 2
	if dB != 0 {
		aa = aa + 8
		dv = dB
		dw = dA
		goto aj
	}
	n = dA
c:
	dC = n
ao:
	if dC <= 0 {
		goto ap
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ba = a9 - 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if gq&4 != 0 {
		goto aq
	}
	if a9 == 0 {
		goto ar
	}
	gs = *(*int32)(unsafe.Add(a, uint32(F)))
	bl = *(*int32)(unsafe.Add(a, uint32(gs+ba<<2)))
	dW = 0
	dX = 16
	bm = int32(uint32(bl) >> (uint(dX) % 32))
	if bm != 0 {
		goto as
	}
	dY = dW
at:
	if bm != 0 {
		goto au
	}
	bn = bl
av:
	bo = int32(uint32(bn) >> 8)
	if bo != 0 {
		goto aw
	}
	dZ = 0
ax:
	if bo != 0 {
		goto ay
	}
	bp = bn
az:
	bq = int32(uint32(bp) >> 4)
	if bq != 0 {
		goto aA
	}
	d0 = 0
aB:
	if bq != 0 {
		goto aC
	}
	br = bp
aD:
	bs = int32(uint32(br) >> 2)
	if bs != 0 {
		goto aE
	}
	d1 = 0
aF:
	if bs != 0 {
		goto aG
	}
	d2 = br
aH:
	bt = ba<<5 | base.B2i32(bl != dW) | dY | dZ | d0 | d1 + base.B2i32(1 < uint32(d2))
l:
	if bt < 3073 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bw = bv - 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if gt&4 != 0 {
		goto aI
	}
	if bv == 0 {
		goto aJ
	}
	gv = *(*int32)(unsafe.Add(a, uint32(G)))
	bH = *(*int32)(unsafe.Add(a, uint32(gv+bw<<2)))
	el = 0
	em = 16
	bI = int32(uint32(bH) >> (uint(em) % 32))
	if bI != 0 {
		goto aK
	}
	en = el
aL:
	if bI != 0 {
		goto aM
	}
	bJ = bH
aN:
	bK = int32(uint32(bJ) >> 8)
	if bK != 0 {
		goto aO
	}
	eo = 0
aP:
	if bK != 0 {
		goto aQ
	}
	bL = bJ
aR:
	bM = int32(uint32(bL) >> 4)
	if bM != 0 {
		goto aS
	}
	ep = 0
aT:
	if bM != 0 {
		goto aU
	}
	bN = bL
aV:
	bO = int32(uint32(bN) >> 2)
	if bO != 0 {
		goto aW
	}
	eq = 0
aX:
	if bO != 0 {
		goto aY
	}
	er = bN
aZ:
	bP = bw<<5 | base.B2i32(bH != el) | en | eo | ep | eq + base.B2i32(1 < uint32(er))
n:
	if bP < 65 {
		goto m
	}
	Fn14959(m)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn14960(m, 8980819, 724, 8452378)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	es = 0
	Fn14961(m, 4, 101, es, es)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	az = -1
g:
	h8 = m.G0
	m.G0 = h8 + 32
	return az
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 0 < cx {
		goto a0
	}
	cN = aA
a1:
	if aB != 0 {
		goto a2
	}
	cO = 0
a3:
	aV = cO
	goto j
a0:
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = f7
	Q = aC
	cy = aA
	cz = cx
	cA = aA
a4:
	if Q != 0 {
		goto a5
	}
	aE = -1
a6:
	cB = 0
	cC = 16
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	aG = int32(uint32(aF) >> (uint(cC) % 32))
	if aG != 0 {
		goto a7
	}
	cD = cB
a8:
	cE = 0
	if aG != 0 {
		goto a9
	}
	aH = aF
ba:
	aI = int32(uint32(aH) >> 8)
	if aI != 0 {
		goto bb
	}
	cF = cE
bc:
	if aI != 0 {
		goto bd
	}
	aJ = aH
be:
	aK = int32(uint32(aJ) >> 4)
	if aK != 0 {
		goto bf
	}
	cG = 0
bg:
	if aK != 0 {
		goto bh
	}
	aL = aJ
bi:
	aM = int32(uint32(aL) >> 2)
	if aM != 0 {
		goto bj
	}
	cH = 0
bk:
	if aM != 0 {
		goto bl
	}
	cI = aL
bm:
	if Q != 0 {
		goto bn
	}
	cJ = cD | base.B2i32(aF != cE) | cF | cG | cH + base.B2i32(1 < uint32(cI))
bo:
	cK = (aE^-1)&32 + cy + cJ
	cL = 1
	cM = cz - cL
	if cM != 0 {
		aD = aD + 4
		Q = Q - cL
		cy = cK
		cz = cM
		cA = aE
		goto a4
	}
	cN = cK
	goto a1
a5:
	aE = cA
	goto a6
a7:
	cD = cC
	goto a8
a9:
	aH = aG
	goto ba
bb:
	cF = 8
	goto bc
bd:
	aJ = aI
	goto be
bf:
	cG = 4
	goto bg
bh:
	aL = aK
	goto bi
bj:
	cH = 2
	goto bk
bl:
	cI = aM
	goto bm
bn:
	cJ = cB
	goto bo
a2:
	cO = cN
	goto a3
z:
	aV = 0
	goto j
A:
	cR = cQ
	goto B
C:
	aP = aO
	goto D
E:
	cS = 8
	goto F
G:
	aR = aQ
	goto H
I:
	cT = 4
	goto J
K:
	aT = aS
	goto L
M:
	cU = 2
	goto N
O:
	cV = aU
	goto P
Q:
	Fn14959(m)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	Fn14960(m, 8980819, 712, 8452378)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cW = 0
	Fn14961(m, 4, 105, cW, cW)
	a = m.M
	gb = m.ExcPending
	if gb == 0 {
		az = -1
		goto g
	}
a:
	return 0
R:
	cX = r
	goto S
T:
	cY = 0
	dC = base.B2i32(s == cY) - base.B2i32(r == cY)
	goto ao
bp:
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	da = T - gf
	if da != 0 {
		n = da
		goto c
	}
	a1 = 0
	if T <= a1 {
		n = a1
		goto c
	}
	db = T<<2 - 4
	a2 = db + R
	dc = T + 1
	a3 = S + db
bq:
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dd == de {
		goto br
	}
	if uint32(de) < uint32(dd) {
		goto bs
	}
	dh = -1
bt:
	n = dh
	goto c
U:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if ge&4 == 0 {
		goto bp
	}
	goto V
W:
	g = t
	goto X
br:
	df = 4
	dg = dc - 1
	if 2 <= dg {
		a2 = a2 - df
		dc = dg
		a3 = a3 - df
		goto bq
	}
	n = a1
	goto c
bs:
	dh = 1
	goto bt
aa:
	gg = *(*int32)(unsafe.Add(a, uint32(S+g<<2)))
	if gg != 0 {
		goto bu
	}
	V = -1
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	dj = V ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dj
	dk = 1
	a4 = dj&dk | V&U
	a5 = g + dk
	goto ab
bu:
	V = 0
	goto bv
ad:
	X = 0
	goto ae
af:
	Y = 0
	goto ag
ah:
	gj = *(*int32)(unsafe.Add(a, uint32(R+g<<2)))
	if gj != 0 {
		goto bw
	}
	Z = -1
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	du = Z ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = du
	a6 = du | Z&E
	a7 = g + 1
	goto ai
bw:
	Z = 0
	goto bx
ak:
	ab = 0
	goto al
am:
	ac = 0
	goto an
ap:
	Fn14959(m)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	Fn14960(m, 8980819, 717, 8452378)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dD = 0
	Fn14961(m, 4, 101, dD, dD)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	az = -1
	goto g
m:
	h = -1
	gz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b = Fn14312(m, gz)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if b == 0 {
		au = h
		av = q
		aw = q
		goto h
	}
	Fn14317(m, b)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	l = Fn14319(m, b)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	v = Fn14319(m, b)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if v == 0 {
		goto by
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bS = bR - 1
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if gH&4 != 0 {
		goto bz
	}
	if bR == 0 {
		goto bA
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(H)))
	b3 = *(*int32)(unsafe.Add(a, uint32(gJ+bS<<2)))
	eM = 0
	eN = 16
	b4 = int32(uint32(b3) >> (uint(eN) % 32))
	if b4 != 0 {
		goto bB
	}
	eO = eM
bC:
	if b4 != 0 {
		goto bD
	}
	b5 = b3
bE:
	b6 = int32(uint32(b5) >> 8)
	if b6 != 0 {
		goto bF
	}
	eP = 0
bG:
	if b6 != 0 {
		goto bH
	}
	b7 = b5
bI:
	b8 = int32(uint32(b7) >> 4)
	if b8 != 0 {
		goto bJ
	}
	eQ = 0
bK:
	if b8 != 0 {
		goto bL
	}
	b9 = b7
bM:
	ca = int32(uint32(b9) >> 2)
	if ca != 0 {
		goto bN
	}
	eR = 0
bO:
	if ca != 0 {
		goto bP
	}
	eS = b9
bQ:
	cb = bS<<5 | base.B2i32(b3 != eM) | eO | eP | eQ | eR + base.B2i32(1 < uint32(eS))
o:
	d = base.I32_div_s(cb+7, int32(8))
	i = Fn15838(m, d, 8980819, 739)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if i == 0 {
		au = h
		av = d
		aw = q
		goto h
	}
	if d < l0 {
		goto bR
	}
	gO = Fn14349(m, l1, l0, l)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		f = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	cc = 0
	gQ = m.G0
	e = gQ - 16
	if w != 0 {
		goto bS
	}
	eU = cc
bT:
	if eU == 0 {
		goto bU
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if gR&4 == 0 {
		goto bV
	}
bW:
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x < y {
		goto bX
	}
	j = y
bY:
	if j <= 0 {
		aj = cc
		goto bZ
	}
	cd = ah
	eW = cc
	ce = ag
	eX = j
b0:
	I = *(*int32)(unsafe.Add(a, uint32(cd)))
	J = *(*int32)(unsafe.Add(a, uint32(ce)))
	eY = I ^ J
	eZ = 31
	cf = (I - J ^ J | eY ^ I) >> (uint(eZ) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cf
	e0 = -1
	e1 = cf ^ e0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e1
	cg = (J ^ (I ^ (J - I) | eY)) >> (uint(eZ) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cg
	e2 = cg ^ e0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e2
	e3 = 1
	e4 = e2&(cf|eW&e1) | cg&e3
	e5 = 4
	e6 = eX - e3
	if e6 != 0 {
		cd = cd + e5
		eW = e4
		ce = ce + e5
		eX = e6
		goto b0
	}
	aj = e4
bZ:
	if x <= y {
		K = aj
		goto p
	}
	ff = x - j
	if ff&1 != 0 {
		goto b1
	}
	ck = aj
	cl = j
b2:
	if ff == 1 {
		K = ck
		goto p
	}
	al = ah + cl<<2
	fi = x - cl
	fj = ck
b3:
	gV = *(*int32)(unsafe.Add(a, uint32(al)))
	if gV != 0 {
		goto b4
	}
	am = -1
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	fk = -1
	fl = am ^ fk
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fl
	gW = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if gW != 0 {
		goto b6
	}
	an = fk
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	fm = an ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fm
	fn = 1
	fo = fm&fn | an&(fl&fn|fj&am)
	fp = fi - 2
	if fp != 0 {
		al = al + 8
		fi = fp
		fj = fo
		goto b3
	}
	K = fo
p:
	if y <= x {
		o = K
		goto d
	}
	fq = y - j
	if fq&1 != 0 {
		goto b8
	}
	cm = K
	cn = j
b9:
	if fq == 1 {
		o = cm
		goto d
	}
	ap = ag + cn<<2
	fs = y - cn
	ft = cm
ca:
	gY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if gY != 0 {
		goto cb
	}
	aq = -1
cc:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	fu = -1
	fv = aq ^ fu
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fv
	gZ = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if gZ != 0 {
		goto cd
	}
	ar = fu
ce:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	fw = ar ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fw
	fx = fw | ar&(fv|ft&aq)
	fy = fs - 2
	if fy != 0 {
		ap = ap + 8
		fs = fy
		ft = fx
		goto ca
	}
	o = fx
d:
	fz = o
cf:
	if 0 <= fz {
		goto cg
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+88)))
	if g3&2 != 0 {
		goto ch
	}
ci:
	g8 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	hb = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+24))
	hd = m.T0[hc].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v, l, g8, g9, b, ha)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if hd == 0 {
		f = h
		goto b
	}
	if l4 != 5 {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(v)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if hg&15 == 12 {
		goto q
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	hi = Fn14383(m, v, hh, v)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi == 0 {
		f = h
		goto b
	}
q:
	if d < 0 {
		goto cj
	}
	hk = Fn14352(m, v, i, d, 0, 1)
	a = m.M
	k = hk
ck:
	if k < 0 {
		f = h
		goto b
	}
	switch l4 - 1 {
	case 0:
		goto cl
	default:
	case 2:
		goto cm
	case 4:
		goto cn
	}
	Fn14959(m)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	Fn14960(m, 8980819, 789, 8452378)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	fK = 0
	Fn14961(m, 4, 118, fK, fK)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	f = h
b:
	au = f
	av = d
	aw = i
h:
	if b != 0 {
		goto co
	}
r:
	Fn14316(m, b)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	Fn15843(m, aw, av, 8980819, 798)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	az = au
	goto g
aq:
	dE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < dE {
		goto cp
	}
	dU = a8
cq:
	if a9 != 0 {
		goto cr
	}
	dV = 0
cs:
	bt = dV
	goto l
cp:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = gr
	ad = ba
	dF = a8
	dG = dE
	dH = a8
ct:
	if ad != 0 {
		goto cu
	}
	bc = -1
cv:
	dI = 0
	dJ = 16
	bd = *(*int32)(unsafe.Add(a, uint32(bb)))
	be = int32(uint32(bd) >> (uint(dJ) % 32))
	if be != 0 {
		goto cw
	}
	dK = dI
cx:
	dL = 0
	if be != 0 {
		goto cy
	}
	bf = bd
cz:
	bg = int32(uint32(bf) >> 8)
	if bg != 0 {
		goto cA
	}
	dM = dL
cB:
	if bg != 0 {
		goto cC
	}
	bh = bf
cD:
	bi = int32(uint32(bh) >> 4)
	if bi != 0 {
		goto cE
	}
	dN = 0
cF:
	if bi != 0 {
		goto cG
	}
	bj = bh
cH:
	bk = int32(uint32(bj) >> 2)
	if bk != 0 {
		goto cI
	}
	dO = 0
cJ:
	if bk != 0 {
		goto cK
	}
	dP = bj
cL:
	if ad != 0 {
		goto cM
	}
	dQ = dK | base.B2i32(bd != dL) | dM | dN | dO + base.B2i32(1 < uint32(dP))
cN:
	dR = (bc^-1)&32 + dF + dQ
	dS = 1
	dT = dG - dS
	if dT != 0 {
		bb = bb + 4
		ad = ad - dS
		dF = dR
		dG = dT
		dH = bc
		goto ct
	}
	dU = dR
	goto cq
cu:
	bc = dH
	goto cv
cw:
	dK = dJ
	goto cx
cy:
	bf = be
	goto cz
cA:
	dM = 8
	goto cB
cC:
	bh = bg
	goto cD
cE:
	dN = 4
	goto cF
cG:
	bj = bi
	goto cH
cI:
	dO = 2
	goto cJ
cK:
	dP = bk
	goto cL
cM:
	dQ = dI
	goto cN
cr:
	dV = dU
	goto cs
ar:
	bt = 0
	goto l
as:
	dY = dX
	goto at
au:
	bn = bm
	goto av
aw:
	dZ = 8
	goto ax
ay:
	bp = bo
	goto az
aA:
	d0 = 4
	goto aB
aC:
	br = bq
	goto aD
aE:
	d1 = 2
	goto aF
aG:
	d2 = bs
	goto aH
aI:
	d3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 0 < d3 {
		goto cO
	}
	ej = bu
cP:
	if bv != 0 {
		goto cQ
	}
	ek = 0
cR:
	bP = ek
	goto n
cO:
	gu = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = gu
	ae = bw
	d4 = bu
	d5 = d3
	d6 = bu
cS:
	if ae != 0 {
		goto cT
	}
	by = -1
cU:
	d7 = 0
	d8 = 16
	bz = *(*int32)(unsafe.Add(a, uint32(bx)))
	bA = int32(uint32(bz) >> (uint(d8) % 32))
	if bA != 0 {
		goto cV
	}
	d9 = d7
cW:
	ea = 0
	if bA != 0 {
		goto cX
	}
	bB = bz
cY:
	bC = int32(uint32(bB) >> 8)
	if bC != 0 {
		goto cZ
	}
	eb = ea
c0:
	if bC != 0 {
		goto c1
	}
	bD = bB
c2:
	bE = int32(uint32(bD) >> 4)
	if bE != 0 {
		goto c3
	}
	ec = 0
c4:
	if bE != 0 {
		goto c5
	}
	bF = bD
c6:
	bG = int32(uint32(bF) >> 2)
	if bG != 0 {
		goto c7
	}
	ed = 0
c8:
	if bG != 0 {
		goto c9
	}
	ee = bF
da:
	if ae != 0 {
		goto db
	}
	ef = d9 | base.B2i32(bz != ea) | eb | ec | ed + base.B2i32(1 < uint32(ee))
dc:
	eg = (by^-1)&32 + d4 + ef
	eh = 1
	ei = d5 - eh
	if ei != 0 {
		bx = bx + 4
		ae = ae - eh
		d4 = eg
		d5 = ei
		d6 = by
		goto cS
	}
	ej = eg
	goto cP
cT:
	by = d6
	goto cU
cV:
	d9 = d8
	goto cW
cX:
	bB = bA
	goto cY
cZ:
	eb = 8
	goto c0
c1:
	bD = bC
	goto c2
c3:
	ec = 4
	goto c4
c5:
	bF = bE
	goto c6
c7:
	ed = 2
	goto c8
c9:
	ee = bG
	goto da
db:
	ef = d7
	goto dc
cQ:
	ek = ej
	goto cR
aJ:
	bP = 0
	goto n
aK:
	en = em
	goto aL
aM:
	bJ = bI
	goto aN
aO:
	eo = 8
	goto aP
aQ:
	bL = bK
	goto aR
aS:
	ep = 4
	goto aT
aU:
	bN = bM
	goto aV
aW:
	eq = 2
	goto aX
aY:
	er = bO
	goto aZ
by:
	Fn14959(m)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	Fn14960(m, 8980819, 735, 8452378)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	et = 0
	Fn14961(m, 4, 524291, et, et)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	au = h
	av = q
	aw = q
	goto h
bz:
	eu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 0 < eu {
		goto dd
	}
	eK = bQ
de:
	if bR != 0 {
		goto df
	}
	eL = 0
dg:
	cb = eL
	goto o
dd:
	gI = *(*int32)(unsafe.Add(a, uint32(H)))
	bT = gI
	af = bS
	ev = bQ
	ew = eu
	ex = bQ
dh:
	if af != 0 {
		goto di
	}
	bU = -1
dj:
	ey = 0
	ez = 16
	bV = *(*int32)(unsafe.Add(a, uint32(bT)))
	bW = int32(uint32(bV) >> (uint(ez) % 32))
	if bW != 0 {
		goto dk
	}
	eA = ey
dl:
	eB = 0
	if bW != 0 {
		goto dm
	}
	bX = bV
dn:
	bY = int32(uint32(bX) >> 8)
	if bY != 0 {
		goto do
	}
	eC = eB
dp:
	if bY != 0 {
		goto dq
	}
	bZ = bX
dr:
	b0 = int32(uint32(bZ) >> 4)
	if b0 != 0 {
		goto ds
	}
	eD = 0
dt:
	if b0 != 0 {
		goto du
	}
	b1 = bZ
dv:
	b2 = int32(uint32(b1) >> 2)
	if b2 != 0 {
		goto dw
	}
	eE = 0
dx:
	if b2 != 0 {
		goto dy
	}
	eF = b1
dz:
	if af != 0 {
		goto dA
	}
	eG = eA | base.B2i32(bV != eB) | eC | eD | eE + base.B2i32(1 < uint32(eF))
dB:
	eH = (bU^-1)&32 + ev + eG
	eI = 1
	eJ = ew - eI
	if eJ != 0 {
		bT = bT + 4
		af = af - eI
		ev = eH
		ew = eJ
		ex = bU
		goto dh
	}
	eK = eH
	goto de
di:
	bU = ex
	goto dj
dk:
	eA = ez
	goto dl
dm:
	bX = bW
	goto dn
do:
	eC = 8
	goto dp
dq:
	bZ = bY
	goto dr
ds:
	eD = 4
	goto dt
du:
	b1 = b0
	goto dv
dw:
	eE = 2
	goto dx
dy:
	eF = b2
	goto dz
dA:
	eG = ey
	goto dB
df:
	eL = eK
	goto dg
bA:
	cb = 0
	goto o
bB:
	eO = eN
	goto bC
bD:
	b5 = b4
	goto bE
bF:
	eP = 8
	goto bG
bH:
	b7 = b6
	goto bI
bJ:
	eQ = 4
	goto bK
bL:
	b9 = b8
	goto bM
bN:
	eR = 2
	goto bO
bP:
	eS = ca
	goto bQ
bR:
	Fn14959(m)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	Fn14960(m, 8980819, 748, 8452378)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	eT = 0
	Fn14961(m, 4, 108, eT, eT)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	f = h
	goto b
bS:
	eU = l
	goto bT
bU:
	eV = 0
	fz = base.B2i32(w == eV) - base.B2i32(l == eV)
	goto cf
dC:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e7 = ai - gT
	if e7 != 0 {
		o = e7
		goto d
	}
	ch = 0
	if ai <= ch {
		o = ch
		goto d
	}
	e8 = ai<<2 - 4
	ci = e8 + ag
	e9 = ai + 1
	cj = ah + e8
dD:
	fa = *(*int32)(unsafe.Add(a, uint32(cj)))
	fb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if fa == fb {
		goto dE
	}
	if uint32(fb) < uint32(fa) {
		goto dF
	}
	fe = -1
dG:
	o = fe
	goto d
bV:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if gS&4 == 0 {
		goto dC
	}
	goto bW
bX:
	j = x
	goto bY
dE:
	fc = 4
	fd = e9 - 1
	if 2 <= fd {
		ci = ci - fc
		e9 = fd
		cj = cj - fc
		goto dD
	}
	o = ch
	goto d
dF:
	fe = 1
	goto dG
b1:
	gU = *(*int32)(unsafe.Add(a, uint32(ah+j<<2)))
	if gU != 0 {
		goto dH
	}
	ak = -1
dI:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	fg = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fg
	fh = 1
	ck = fg&fh | ak&aj
	cl = j + fh
	goto b2
dH:
	ak = 0
	goto dI
b4:
	am = 0
	goto b5
b6:
	an = 0
	goto b7
b8:
	gX = *(*int32)(unsafe.Add(a, uint32(ag+j<<2)))
	if gX != 0 {
		goto dJ
	}
	ao = -1
dK:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	fr = ao ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fr
	cm = fr | ao&K
	cn = j + 1
	goto b9
dJ:
	ao = 0
	goto dK
cb:
	aq = 0
	goto cc
cd:
	ar = 0
	goto ce
cg:
	Fn14959(m)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	Fn14960(m, 8980819, 756, 8452378)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	fA = 0
	Fn14961(m, 4, 132, fA, fA)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	f = h
	goto b
ch:
	g4 = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	g5 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	g6 = Fn14408(m, l3+92, g4, g5, b)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 == 0 {
		f = h
		goto b
	}
	goto ci
cj:
	k = -1
	goto ck
s:
	if 0 <= at {
		f = at
		goto b
	}
	Fn14959(m)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	Fn14960(m, 8980819, 793, 8452378)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	fV = 0
	Fn14961(m, 4, 114, fV, fV)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	f = at
	goto b
cl:
	if d < 11 {
		cp = -1
		goto i
	}
	if d == k {
		goto dL
	}
	co = i
	O = k
dM:
	if O+1 == d {
		goto dN
	}
dO:
	Fn14959(m)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	Fn14960(m, 8988772, 85, 9200990)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	fN = 0
	Fn14961(m, 4, 106, fN, fN)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	p = -1
e:
	at = p
	goto s
cm:
	if k == 0 {
		goto dP
	}
	base.MemoryCopy(m, l2, i, k)
	f = k
	goto b
cn:
	if d == k {
		goto dQ
	}
dR:
	Fn14959(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	Fn14960(m, 8988859, 87, 9202941)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	fC = 0
	Fn14961(m, 4, 137, fC, fC)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	N = -1
f:
	at = N
	goto s
dS:
	if fB == 107 {
		goto dT
	}
	as = i + 1
	z = d - 2
t:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(z+as))))
	if hu != 204 {
		goto dU
	}
	if z != 0 {
		goto dV
	}
dW:
	N = z
	goto f
dQ:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fB&254 == 106 {
		goto dS
	}
	goto dR
dT:
	if d < 4 {
		goto u
	}
	fD = d - 3
	L = 0
dX:
	fE = L + i
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE+1))))
	if fF != 187 {
		goto dY
	}
	fH = L + 1
	if fD != fH {
		L = fH
		goto dX
	}
	as = d + i - 2
	z = 0
	goto t
u:
	Fn14959(m)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	Fn14960(m, 8988859, 106, 9202941)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	fI = 0
	Fn14961(m, 4, 138, fI, fI)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	N = -1
	goto f
dZ:
	if L == 0 {
		goto u
	}
	as = fE + 2
	z = fD - L
	goto t
dY:
	if fF == 186 {
		goto dZ
	}
	Fn14959(m)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	Fn14960(m, 8988859, 98, 9202941)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	fG = 0
	Fn14961(m, 4, 138, fG, fG)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	N = -1
	goto f
dU:
	Fn14959(m)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	Fn14960(m, 8988859, 115, 9202941)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	fJ = 0
	Fn14961(m, 4, 139, fJ, fJ)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	N = -1
	goto f
dV:
	base.MemoryCopy(m, l2, as, z)
	goto dW
dP:
	f = k
	goto b
i:
	p = cp
	goto e
dL:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if hB == 0 {
		fM = 1
		co = i + fM
		O = d - fM
		goto dM
	}
	Fn14959(m)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	Fn14960(m, 8988772, 78, 9200990)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	fL = 0
	Fn14961(m, 4, 138, fL, fL)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	p = -1
	goto e
d0:
	A = 0
d1:
	fO = A + co
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+1))))
	if fP != 255 {
		goto d2
	}
	fR = A + 1
	if O-1 != fR {
		A = fR
		goto d1
	}
d3:
	Fn14959(m)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	Fn14960(m, 8988772, 105, 9200990)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	fS = 0
	Fn14961(m, 4, 113, fS, fS)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	p = -1
	goto e
dN:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if hF == 1 {
		goto d0
	}
	goto dO
d4:
	if uint32(A) <= 7 {
		goto d5
	}
	P = O - A - 2
	if d < P {
		goto d6
	}
	if P == 0 {
		cp = P
		goto i
	}
	base.MemoryCopy(m, l2, fO+2, P)
	cp = P
	goto i
d7:
	if O-1 != A {
		goto d4
	}
	goto d3
d2:
	if fP == 0 {
		goto d7
	}
	Fn14959(m)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	Fn14960(m, 8988772, 97, 9200990)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	fQ = 0
	Fn14961(m, 4, 102, fQ, fQ)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	p = -1
	goto e
d5:
	Fn14959(m)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	Fn14960(m, 8988772, 110, 9200990)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	fT = 0
	Fn14961(m, 4, 103, fT, fT)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	p = -1
	goto e
d6:
	Fn14959(m)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	Fn14960(m, 8988772, 116, 9200990)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	fU = 0
	Fn14961(m, 4, 109, fU, fU)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	p = -1
	goto e
co:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fW != 0 {
		goto d8
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fX = hY - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fX
	cq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(hZ+fX<<2)))
	if uint32(cq) <= uint32(ax) {
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = cq - ax
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fY - ay
	cr = 1
	cs = (fY - cr) & 15
	if ay&cr == 0 {
		ct = ay
		cu = cs
		goto w
	}
	fZ = 1
	f0 = ay - fZ
	if cs != 0 {
		ct = f0
		cu = cs - fZ
		goto w
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h1
	ct = f0
	cu = 15
w:
	if cq == ax+cr {
		goto v
	}
	cv = cu
	f1 = ct
d9:
	if cv == 0 {
		goto ea
	}
	cw = cv - 1
eb:
	if cw != 0 {
		goto ec
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h5
	f2 = 15
ed:
	f3 = f1 - 2
	if f3 != 0 {
		cv = f2
		f1 = f3
		goto d9
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	goto r
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fW - 1
	goto r
ea:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h3
	cw = 15
	goto eb
ec:
	f2 = cw - 1
	goto ed
}
func Fn19154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, aN, l, b, aO, P, aP, c, Q, aQ, R, aR, S, aS, T, aT int32
	var U, aU, V, aV, W, aW, X, aX, Y, aY, Z, aZ, aa, a0, ab, a1 int32
	var ac, a2, ad, a3, a4, n, a5, a6, ae, af, ag, o, p, a7, w, a8 int32
	var d, x, a9, y, ba, z, bb, A, bc, B, bd, C, be, D, bf, E int32
	var bg, F, bh, G, bi, H, bj, I, bk, J, bl, K, bm, ah, e, ai int32
	var f, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, bn int32
	var q, bo, bp, r, s, i, bq, br, bs, L, ax, N, ay, t, O, bt int32
	var az, bu, g, aA, bv, aB, bw, aC, bx, aD, by, aE, bz, aF, bA, aG int32
	var bB, aH, bC, aI, bD, aJ, bE, bF, aK, j, u, aL, bG, bH, bI, bJ int32
	var aM, v, bK, bL, h int32
	k = 0
	aN = m.G0
	l = aN - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if l3 == k {
		o = l3
		p = k
		goto c
	}
	if l4 == 0 {
		o = l3
		p = k
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	P = aO + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(P)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	c = 8
	Q = aP + int32(uint32(P)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(Q)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	R = aQ + int32(uint32(Q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(R)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	S = aR + int32(uint32(R)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(S)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	T = aS + int32(uint32(S)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(T)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	U = aT + int32(uint32(T)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(U)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	V = aU + int32(uint32(U)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(V)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	W = aV + int32(uint32(V)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(W)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	X = aW + int32(uint32(W)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(X)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	Y = aX + int32(uint32(X)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(Y)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	Z = aY + int32(uint32(Y)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(Z)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	aa = aZ + int32(uint32(Z)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aa)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	ab = a0 + int32(uint32(aa)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ab)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ac = a1 + int32(uint32(ab)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(ac)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	ad = a2 + int32(uint32(ac)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(ad)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	a4 = a3 + int32(uint32(ad)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(a4)
	n = 0
	a5 = Fn19166(m, l0, l3, l4, n, n, n, n)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		h = k
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae != 0 {
		goto d
	}
	af = l4
e:
	if ae != 0 {
		goto f
	}
	ag = l3
g:
	o = ag
	p = af
c:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	w = a7 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(w)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	d = 8
	x = a8 + int32(uint32(w)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(x)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	y = a9 + int32(uint32(x)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(y)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	z = ba + int32(uint32(y)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(z)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	A = bb + int32(uint32(z)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(A)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	B = bc + int32(uint32(A)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(B)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	C = bd + int32(uint32(B)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(C)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	D = be + int32(uint32(C)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(D)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	E = bf + int32(uint32(D)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(E)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	F = bg + int32(uint32(E)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(F)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	G = bh + int32(uint32(F)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(G)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	H = bi + int32(uint32(G)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(H)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	I = bj + int32(uint32(H)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(I)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	J = bk + int32(uint32(I)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(J)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	K = bl + int32(uint32(J)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(K)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	ah = bm + int32(uint32(K)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ah)
	if l2 == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	r = l1
	s = l2
k:
	i = 0
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = Fn15060(m, bq, i, i, b+60, -1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		h = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = 8
	N = int32(uint32((L^base.I32_rotr(L, int32(16)))&-16711936)>>(uint(ax)%32)) ^ base.I32_rotr(L, ax)
	ay = 1073741824
	if uint32(ay) <= uint32(s) {
		goto l
	}
	t = s
m:
	O = N + int32(uint32(t+15)>>4)
	if uint32(N) <= uint32(O) {
		goto n
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	az = bt + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(az)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	g = 8
	aA = bu + int32(uint32(az)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(aA)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	aB = bv + int32(uint32(aA)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(aB)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aC = bw + int32(uint32(aB)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aC)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	aD = bx + int32(uint32(aC)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(aD)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	aE = by + int32(uint32(aD)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(aE)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	aF = bz + int32(uint32(aE)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(aF)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	aG = bA + int32(uint32(aF)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aG)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	aH = bB + int32(uint32(aG)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(aH)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	aI = bC + int32(uint32(aH)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(aI)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	aJ = bD + int32(uint32(aI)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(aJ)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	bF = bE + int32(uint32(aJ)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bF)
	if O != 0 {
		goto o
	}
	aK = t
p:
	j = aK
	u = 0
q:
	aL = 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = int32(uint32((base.I32_rotr(u, int32(16))^u)&-16711936)>>(uint(aL)%32)) ^ base.I32_rotr(u, aL)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = Fn15064(m, bG, r, l+12, r, j)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		h = i
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bJ != j {
		h = i
		goto b
	}
	aM = s - j
	if aM != 0 {
		r = r + j
		s = aM
		goto k
	}
	v = 0
	bK = Fn19166(m, l0, o, p, v, v, v, v)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	h = bK
b:
	m.G0 = l + 16
	return h
a:
	return 0
d:
	af = 1
	goto e
f:
	ag = 0
	goto g
h:
	e = 255
	ai = w&e + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(ai)
	f = 8
	aj = x&e + int32(uint32(ai)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(aj)
	ak = y&e + int32(uint32(aj)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(ak)
	al = z&e + int32(uint32(ak)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(al)
	am = A&e + int32(uint32(al)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(am)
	an = B&e + int32(uint32(am)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(an)
	ao = C&e + int32(uint32(an)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(ao)
	ap = D&e + int32(uint32(ao)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ap)
	aq = E&e + int32(uint32(ap)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(aq)
	ar = F&e + int32(uint32(aq)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(ar)
	as = G&e + int32(uint32(ar)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(as)
	at = H&e + int32(uint32(as)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(at)
	au = I&e + int32(uint32(at)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(au)
	av = J&e + int32(uint32(au)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(av)
	aw = K&e + int32(uint32(av)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(aw)
	bn = ah + int32(uint32(aw)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bn)
	q = 0
	bo = Fn19166(m, l0, o, p, q, q, q, q)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	h = bo
	goto b
i:
	base.MemoryFill(m, l1, int32(0), l2)
	goto j
l:
	t = ay
	goto m
n:
	j = t
	u = O
	goto q
o:
	aK = 0 - N<<4
	goto p
}
func Fn19772(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, aL, aM, aN, b, aC, h, ai, i, z, aj, ak, al, am, an, e int32
	var A, Q, B, f, C, R, D, E, ao, ap, aq, ar, F, G, H, I int32
	var as, at, au, av, J, K, L, N, aw, ax, ay, O, j, k, c, l int32
	var S, n, g, o, T, p, q, r, s, t, u, v, w, x, y, P int32
	var az, aA, aD, d, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, aE, aB, aF, aG, aH, aI, aJ int32
	if l2 != 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(l0)))
		aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		b = l1
		aC = l2
		h = aL
		ai = aK
		i = aM
		z = aN
		for {
			aj = *(*int32)(unsafe.Add(a, uint32(b+12)))
			ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
			al = *(*int32)(unsafe.Add(a, uint32(b+8)))
			am = *(*int32)(unsafe.Add(a, uint32(b)))
			an = *(*int32)(unsafe.Add(a, uint32(b+16)))
			e = 3
			A = base.I32_rotl(am+((i^z)&h^z+ai), e)
			Q = 7
			B = base.I32_rotl(z+ak+(A&(h^i)^i), Q)
			f = 11
			C = base.I32_rotl(i+al+(B&(A^h)^h), f)
			R = 19
			D = base.I32_rotl(h+aj+(C&(A^B)^A), R)
			E = base.I32_rotl(an+A+(D&(C^B)^B), e)
			ao = *(*int32)(unsafe.Add(a, uint32(b+32)))
			ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
			aq = *(*int32)(unsafe.Add(a, uint32(b+24)))
			ar = *(*int32)(unsafe.Add(a, uint32(b+20)))
			F = base.I32_rotl(B+ar+(E&(D^C)^C), Q)
			G = base.I32_rotl(C+aq+(F&(D^E)^D), f)
			H = base.I32_rotl(D+ap+(G&(F^E)^E), R)
			I = base.I32_rotl(E+ao+(H&(G^F)^F), e)
			as = *(*int32)(unsafe.Add(a, uint32(b+48)))
			at = *(*int32)(unsafe.Add(a, uint32(b+44)))
			au = *(*int32)(unsafe.Add(a, uint32(b+40)))
			av = *(*int32)(unsafe.Add(a, uint32(b+36)))
			J = base.I32_rotl(F+av+(I&(G^H)^G), Q)
			K = base.I32_rotl(G+au+(J&(H^I)^H), f)
			L = base.I32_rotl(H+at+(K&(J^I)^I), R)
			N = base.I32_rotl(I+as+(L&(J^K)^J), e)
			aw = *(*int32)(unsafe.Add(a, uint32(b+60)))
			ax = *(*int32)(unsafe.Add(a, uint32(b+56)))
			ay = *(*int32)(unsafe.Add(a, uint32(b+52)))
			O = base.I32_rotl(J+ay+(N&(L^K)^K), Q)
			j = base.I32_rotl(K+ax+(O&(L^N)^L), f)
			k = base.I32_rotl(L+aw+(j&(N^O)^N), R)
			c = 1518500249
			l = base.I32_rotl(am+N+(k&(j|O)|j&O)+c, e)
			S = 5
			n = base.I32_rotl(O+an+(l&(j|k)|j&k)+c, S)
			g = 9
			o = base.I32_rotl(j+ao+(n&(l|k)|l&k)+c, g)
			T = 13
			p = base.I32_rotl(k+as+(o&(n|l)|n&l)+c, T)
			q = base.I32_rotl(ak+l+(p&(n|o)|n&o)+c, e)
			r = base.I32_rotl(n+ar+(q&(p|o)|p&o)+c, S)
			s = base.I32_rotl(o+av+(r&(p|q)|p&q)+c, g)
			t = base.I32_rotl(p+ay+(s&(r|q)|r&q)+c, T)
			u = base.I32_rotl(al+q+(t&(r|s)|r&s)+c, e)
			v = base.I32_rotl(r+aq+(u&(t|s)|t&s)+c, S)
			w = base.I32_rotl(s+au+(v&(t|u)|t&u)+c, g)
			x = base.I32_rotl(t+ax+(w&(v|u)|v&u)+c, T)
			y = base.I32_rotl(aj+u+(x&(v|w)|v&w)+c, e)
			P = base.I32_rotl(v+ap+(y&(x|w)|x&w)+c, S)
			az = base.I32_rotl(w+at+(P&(x|y)|x&y)+c, g)
			aA = base.I32_rotl(x+aw+(az&(P|y)|P&y)+c, T)
			aD = aA ^ az
			d = 1859775393
			U = base.I32_rotl(am+y+(aD^P)+d, e)
			V = base.I32_rotl(P+ao+(U^aD)+d, g)
			W = base.I32_rotl(az+an+(V^(U^aA))+d, f)
			X = 15
			Y = base.I32_rotl(aA+as+(V^U^W)+d, X)
			Z = base.I32_rotl(al+U+(W^V^Y)+d, e)
			aa = base.I32_rotl(V+au+(W^Y^Z)+d, g)
			ab = base.I32_rotl(W+aq+(aa^(Y^Z))+d, f)
			ac = base.I32_rotl(Y+ax+(aa^Z^ab)+d, X)
			ad = base.I32_rotl(ak+Z+(ab^aa^ac)+d, e)
			ae = base.I32_rotl(aa+av+(ab^ac^ad)+d, g)
			af = base.I32_rotl(ab+ar+(ae^(ac^ad))+d, f)
			ag = base.I32_rotl(ac+ay+(ae^ad^af)+d, X)
			ah = base.I32_rotl(aj+ad+(af^ae^ag)+d, e)
			aE = ai + ah
			*(*int32)(unsafe.Add(a, uint32(l0))) = aE
			aB = base.I32_rotl(ae+at+(af^ag^ah)+d, g)
			aF = aB + z
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF
			aG = base.I32_rotl(af+ap+(ag^ah^aB)+d, f)
			aH = aG + i
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
			aI = base.I32_rotl(ag+aw+(aB^ah^aG)+d, X) + h
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
			aJ = aC - 1
			if aJ != 0 {
				b = b - -64
				aC = aJ
				h = aI
				ai = aE
				i = aH
				z = aF
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn19883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bn, bo, bp, bq, L, N, br, bs, bt, bu, l, O, P, bv, bw, bx int32
	var by, n, o, p, q, r, i, s, Q, R, j, t, bz, bA, u, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, v, w int32
	var x, y, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var b, av, aw, c, ax, ay, az, aA, aB, aC, aD, d, aE, aF, e, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, z, A, B, aY, aZ, a0, a1, a2, a3, a4, a5, C, D, E, a6 int32
	var a7, a8, a9, ba, bb, bc, F, G, H, bd, be, bf, bg, bh, bi, I int32
	var J, K, bj, bk, k, f, bl, bm, bB, bC, bD, bE int32
	var bF, bG, bH, bI, g, h int64
	_, _, _ = bw, bz, bB
	bn = m.G0
	m.G0 = bn - 32
	bo = m.G0
	if bo < 0 {
		goto d
	}
	bp = Fn19861(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto e
	}
b:
	bE = m.G0
	m.G0 = bE + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	br = *(*int32)(unsafe.Add(a, _consts[54]))
	if br != 0 {
		goto g
	}
	bt = Fn19861(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto h
	}
	bH = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[54])) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, _consts[64])) = bI
	l = *(*int32)(unsafe.Add(a, _consts[89]))
	if l != 0 {
		goto i
	}
j:
	g = 0
	*(*int64)(unsafe.Add(a, _consts[56])) = g
	*(*int64)(unsafe.Add(a, _consts[66])) = g
	*(*int64)(unsafe.Add(a, _consts[58])) = g
	*(*int64)(unsafe.Add(a, _consts[63])) = g
	*(*int64)(unsafe.Add(a, _consts[57])) = g
	O = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = O
	n = O
c:
	*(*int32)(unsafe.Add(a, _consts[69])) = n
	o = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(o)
	*(*int32)(unsafe.Add(a, _consts[56])) = o
	p = o
k:
	q = p & 255
	if uint32(q) < uint32(l0) {
		goto l
	}
	f = l0
	bl = l1
	bm = q
m:
	if f != 0 {
		goto n
	}
o:
	bB = 25702228
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	bD = bC - f
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(bD)
	goto b
a:
	return
e:
	L = 0
	if l1 != 0 {
		goto p
	}
	N = L
q:
	if N != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	goto b
p:
	N = base.B2i32(L < l0)
	goto q
g:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	p = bs
	goto k
i:
	P = *(*int32)(unsafe.Add(a, _consts[90]))
	if P != 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, l, 44, 25702116)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[56]))
	n = by
	goto c
h:
	bF = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, _consts[64])) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[54])) = bG
	goto j
r:
	h = 0
	*(*int64)(unsafe.Add(a, _consts[61])) = h
	*(*int64)(unsafe.Add(a, _consts[70])) = h
	*(*int64)(unsafe.Add(a, _consts[62])) = h
	*(*int64)(unsafe.Add(a, _consts[67])) = h
	*(*int64)(unsafe.Add(a, _consts[59])) = h
	*(*int32)(unsafe.Add(a, _consts[57])) = P
	n = 0
	goto c
l:
	r = l0
	i = l1
	s = q
	Q = base.B2i32(p&255 == 0)
s:
	if Q&1 == 0 {
		goto t
	}
	j = r
	t = i
u:
	bz = 25702148
	bA = *(*int32)(unsafe.Add(a, _consts[56]))
	u = bA + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = u
	S = *(*int32)(unsafe.Add(a, _consts[57]))
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	U = *(*int32)(unsafe.Add(a, _consts[58]))
	V = *(*int32)(unsafe.Add(a, _consts[59]))
	W = *(*int32)(unsafe.Add(a, _consts[60]))
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	Y = *(*int32)(unsafe.Add(a, _consts[62]))
	Z = *(*int32)(unsafe.Add(a, _consts[63]))
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	ab = *(*int32)(unsafe.Add(a, _consts[65]))
	ac = *(*int32)(unsafe.Add(a, _consts[66]))
	ad = *(*int32)(unsafe.Add(a, _consts[67]))
	ae = *(*int32)(unsafe.Add(a, _consts[68]))
	af = *(*int32)(unsafe.Add(a, _consts[69]))
	ag = *(*int32)(unsafe.Add(a, _consts[70]))
	v = S
	w = Z
	x = V
	y = ad
	ah = T
	ai = u
	aj = U
	ak = W
	al = X
	am = aa
	an = ac
	ao = af
	ap = ag
	aq = Y
	ar = ab
	as = ae
	at = 10
v:
	au = y + as
	b = 16
	av = base.I32_rotl(ao^au, b)
	aw = av + ap
	c = 12
	ax = base.I32_rotl(aw^y, c)
	ay = ax + au
	az = v + ah
	aA = base.I32_rotl(ai^az, b)
	aB = aA + aj
	aC = base.I32_rotl(aB^v, c)
	aD = aC + az
	d = 8
	aE = base.I32_rotl(aD^aA, d)
	aF = aE + aB
	e = 7
	aG = base.I32_rotl(aF^aC, e)
	aH = ay + aG
	aI = w + am
	aJ = base.I32_rotl(ar^aI, b)
	aK = aJ + an
	aL = base.I32_rotl(aK^w, c)
	aM = aL + aI
	aN = base.I32_rotl(aM^aJ, d)
	aO = base.I32_rotl(aH^aN, b)
	aP = x + ak
	aQ = base.I32_rotl(al^aP, b)
	aR = aQ + aq
	aS = base.I32_rotl(aR^x, c)
	aT = aS + aP
	aU = base.I32_rotl(aT^aQ, d)
	aV = aU + aR
	aW = aO + aV
	aX = base.I32_rotl(aW^aG, c)
	z = aX + aH
	A = base.I32_rotl(z^aO, d)
	B = A + aW
	aY = base.I32_rotl(B^aX, e)
	aZ = base.I32_rotl(av^ay, d)
	a0 = aZ + aw
	a1 = base.I32_rotl(a0^ax, e)
	a2 = a1 + aM
	a3 = base.I32_rotl(a2^aU, b)
	a4 = a3 + aF
	a5 = base.I32_rotl(a4^a1, c)
	C = a5 + a2
	D = base.I32_rotl(C^a3, d)
	E = D + a4
	a6 = base.I32_rotl(E^a5, e)
	a7 = aK + aN
	a8 = base.I32_rotl(a7^aL, e)
	a9 = a8 + aT
	ba = base.I32_rotl(a9^aE, b)
	bb = ba + a0
	bc = base.I32_rotl(bb^a8, c)
	F = bc + a9
	G = base.I32_rotl(F^ba, d)
	H = G + bb
	bd = base.I32_rotl(H^bc, e)
	be = base.I32_rotl(aS^aV, e)
	bf = be + aD
	bg = base.I32_rotl(aZ^bf, b)
	bh = bg + a7
	bi = base.I32_rotl(bh^be, c)
	I = bi + bf
	J = base.I32_rotl(I^bg, d)
	K = J + bh
	bj = base.I32_rotl(K^bi, e)
	bk = at - 1
	if bk != 0 {
		v = aY
		w = bd
		x = bj
		y = a6
		ah = I
		ai = G
		aj = E
		ak = F
		al = D
		am = C
		an = K
		ao = J
		ap = H
		aq = B
		ar = A
		as = z
		at = bk
		goto v
	}
	k = 64
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(k)
	*(*int32)(unsafe.Add(a, _consts[71])) = J + af
	*(*int32)(unsafe.Add(a, _consts[72])) = A + ab
	*(*int32)(unsafe.Add(a, _consts[73])) = D + X
	*(*int32)(unsafe.Add(a, _consts[74])) = G + u
	*(*int32)(unsafe.Add(a, _consts[75])) = H + ag
	*(*int32)(unsafe.Add(a, _consts[76])) = K + ac
	*(*int32)(unsafe.Add(a, _consts[77])) = B + Y
	*(*int32)(unsafe.Add(a, _consts[78])) = E + U
	*(*int32)(unsafe.Add(a, _consts[79])) = a6 + ad
	*(*int32)(unsafe.Add(a, _consts[80])) = bd + Z
	*(*int32)(unsafe.Add(a, _consts[81])) = bj + V
	*(*int32)(unsafe.Add(a, _consts[82])) = aY + S
	*(*int32)(unsafe.Add(a, _consts[83])) = z + ae
	*(*int32)(unsafe.Add(a, _consts[84])) = C + aa
	*(*int32)(unsafe.Add(a, _consts[85])) = F + W
	*(*int32)(unsafe.Add(a, _consts[86])) = I + T
	if k < j {
		r = j
		i = t
		s = k
		Q = 0
		goto s
	}
	f = j
	bl = t
	bm = k
	goto m
t:
	if s != 0 {
		goto w
	}
x:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	j = r - R
	t = i + R
	goto u
w:
	base.MemoryCopy(m, i, int32(25702164), s)
	goto x
n:
	base.MemoryCopy(m, bl, bm-f+25702164, f)
	goto o
}
func Fn19949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bb, cO, w, bc, bd, cP, cQ, cR, cS, cT, cU, E, T, cV, cW, U int32
	var be, bf, bg, bh, V, bi, cX, cY, cZ, b, W, X, Y, F, bj, bk int32
	var Z, aa, ab, bl, p, ac, bm, ad, bn, ae, c0, af, ag, h, ah, c1 int32
	var bo, bp, bq, br, bs, bt, c2, q, ai, bu, aj, bv, ak, c3, al, am int32
	var i, an, c4, bw, bx, by, bz, c5, c6, bA, bB, G, ao, ap, r, aq int32
	var bC, ar, bD, as, c7, at, au, j, av, c8, bE, bF, bG, bH, c9, B int32
	var bI, da, db, dc, bJ, bK, dd, aw, de, x, df, H, dg, dh, di, dj int32
	var dk, dl, C, dm, dn, do, bL, dp, f, D, dq, dr, ds, dt, du, dv int32
	var bM, dw, dx, dy, dz, dA, dB, I, ax, y, dC, dD, ay, bN, bO, J int32
	var az, bP, dE, dF, bQ, dG, K, L, aA, z, dH, N, dI, dJ, dK, A int32
	var k, dL, e, dM, bR, bS, dN, bT, aB, bU, bV, bW, bX, bY, s, O int32
	var dO, aC, aD, dP, bZ, dQ, b0, dR, dS, b1, dT, b2, aE, dU, dV, b3 int32
	var dW, b4, aF, dX, dY, b5, dZ, b6, d0, d1, b7, d2, b8, d3, d4, b9 int32
	var d5, ca, d6, d7, d8, d9, d, cb, ea, eb, ec, c, aG, aH, aI, P int32
	var cc, cd, aJ, aK, aL, ce, t, aM, cf, aN, cg, aO, ed, aP, aQ, l int32
	var aR, ee, ch, ci, cj, ck, cl, cm, ef, u, aS, cn, aT, co, aU, eg int32
	var aV, aW, n, aX, eh, cp, cq, cr, cs, ei, ej, ct, cu, Q, aY, aZ int32
	var v, a0, cv, a1, cw, a2, ek, a3, a4, o, a5, el, cx, cy, cz, cA int32
	var em, R, cB, cC, en, eo, ep, a6, eq, er, cD, es, et, eu, S, ev int32
	var ew, g int32
	var cE, cF, cG, cH, cI, cJ, ex, a7, cK, cL, ey, a8, a9, cM, ba, ez int64
	var cN, eA int64
	_ = db
	bb = 0
	cO = m.G0
	w = cO - 16
	m.G0 = w
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bc != 0 {
		g = bc
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, _consts[91]))
	if bd != 0 {
		goto r
	}
s:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if uint32(cR) < 3 {
		goto f
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if cS == 0 {
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	T = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if T < 0 {
		goto t
	}
	U = T
u:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if be == 0 {
		goto v
	}
	bf = be
	cH = 0
w:
	cI = cH + 100
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+40))
	if bg != 0 {
		bf = bg
		cH = cI
		goto w
	}
	cJ = cI
x:
	if U == 0 {
		goto h
	}
	ex = base.I64_div_s(cJ, base.I64_extend_i32_s(U))
	if 24 < base.I32_wrap_i64(ex) {
		goto g
	}
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bh == 0 {
		goto e
	}
	V = bh
y:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 1
	bi = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if bi != 0 {
		V = bi
		goto y
	}
e:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if ev != 0 {
		goto f
	}
	ew = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ew)
f:
	g = 0
c:
	m.G0 = w + 16
	return g
r:
	cP = m.T0[bd].(func(*base.Module, int32) int32)(m, 400)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		g = 10
		goto c
	}
	goto s
a:
	return 0
g:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if cX != 0 {
		goto z
	}
	dl = m.G0
	C = dl - 16
	m.G0 = C
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if dm != 0 {
		A = bb
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dn == 0 {
		A = bb
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	bL = m.T0[do].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1, C+12, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bL != 0 {
		K = bL
		L = f
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if dq&4 == 0 {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(dr) < uint32(ds) {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(D)+104))
	if dt == 0 {
		y = f
		goto k
	}
	du = Fn19946(m, f)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	I = du
l:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if I != 0 {
		K = I
		L = ax
		goto i
	}
	if ax != 0 {
		y = ax
		goto k
	}
	bQ = 0
A:
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dG)
	K = 0
	L = bQ
i:
	if L == 0 {
		A = K
		goto d
	}
	aA = K
	z = L
B:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if dH&32 != 0 {
		goto C
	}
	Fn19910(m, z)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	A = aA
d:
	m.G0 = C + 16
	if A != 0 {
		g = A
		goto c
	}
	k = 0
	dL = m.G0
	e = dL - 16
	m.G0 = e
	if l1 == k {
		d = k
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dM == 4 {
		d = k
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 0 {
		d = k
		goto b
	}
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(dN)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bT != 0 {
		goto D
	}
	s = k
	O = k
E:
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dO != 0 {
		goto F
	}
	a9 = a7
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((aC^base.I32_rotr(aC, int32(16)))&-16711936)>>(uint(aD)%32)) ^ base.I32_rotr(aC, aD)
	dP = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bZ = m.T0[dP].(func(*base.Module, int32, int32, int32, int64) int32)(m, bR, e+aD, 4, a9)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bZ != 0 {
		d = bZ
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cM = a9 + 4
	dR = *(*int32)(unsafe.Add(a, uint32(b0)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	b1 = m.T0[dS].(func(*base.Module, int32, int32, int32, int64) int32)(m, b0, l1, s, cM)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if b1 != 0 {
		d = b1
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aE = 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((s^base.I32_rotr(s, int32(16)))&-16711936)>>(uint(aE)%32)) ^ base.I32_rotr(s, aE)
	ba = cM + base.I64_extend_i32_u(s)
	dU = *(*int32)(unsafe.Add(a, uint32(b2)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	b3 = m.T0[dV].(func(*base.Module, int32, int32, int32, int64) int32)(m, b2, e+aE, 4, ba)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if b3 != 0 {
		d = b3
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aF = 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(aF)%32)) ^ base.I32_rotr(O, aF)
	dX = *(*int32)(unsafe.Add(a, uint32(b4)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	b5 = m.T0[dY].(func(*base.Module, int32, int32, int32, int64) int32)(m, b4, e+aF, 4, ba+4)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if b5 != 0 {
		d = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	b7 = m.T0[d1].(func(*base.Module, int32, int32, int32, int64) int32)(m, b6, 23765392, 8, ba+8)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if b7 != 0 {
		d = b7
		goto b
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = ez + base.I64_extend_i32_u(s+20)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+24))
	b9 = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, b8, e+8)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if b9 != 0 {
		d = b9
		goto b
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	eA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if eA <= cN {
		d = 0
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+16))
	d8 = m.T0[d7].(func(*base.Module, int32, int64) int32)(m, ca, cN)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	d = d8
b:
	m.G0 = e + 16
	if d != 0 {
		g = d
		goto c
	}
	cb = Fn19960(m, l0, 0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if cb != 0 {
		g = cb
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ec = m.G0
	c = ec - 176
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(eb)))
	if aG != 0 {
		goto H
	}
	ct = 0
	base.MemoryFill(m, c, ct, int32(128))
	cu = ct
I:
	Q = cu
	aY = 1
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+aY<<2)))
	if aZ == 0 {
		R = Q
		goto m
	}
	if Q == 0 {
		goto K
	}
	a0 = Q
	a1 = c + 128
	a2 = aZ
	v = a0
	cv = a1
	cw = a2
L:
	ek = *(*int32)(unsafe.Add(a, uint32(v)+24))
	a4 = cv
	a5 = cw
	a3 = a4
	o = a5
M:
	el = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(ek) < uint32(el) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = o
	cy = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cy != 0 {
		a4 = o
		a5 = cy
		a3 = a4
		o = a5
		goto M
	}
	cz = v
	cA = o
O:
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = cz
	em = *(*int32)(unsafe.Add(a, uint32(c)+144))
	R = em
m:
	cB = aY + 1
	if cB != 32 {
		Q = R
		aY = cB
		goto J
	}
	m.G0 = c + 176
	cC = Fn19961(m, l0, R)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if cC != 0 {
		g = cC
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn19959(m, eo)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(eq) < uint32(a6) {
		goto P
	}
n:
	if l2 != 0 {
		goto e
	}
	et = Fn19950(m, l0, l1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	S = et
o:
	if S != 0 {
		g = S
		goto c
	}
	goto e
t:
	cE = 1000000000
	cV = *(*int32)(unsafe.Add(a, uint32(E)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cF = base.I64_div_s(0-base.I64_extend_i32_s(T)<<10, base.I64_extend_i32_s(cV+cW))
	if cE <= cF {
		goto Q
	}
	cG = cF
R:
	U = base.I32_wrap_i64(cG)
	goto u
Q:
	cG = cE
	goto R
v:
	cJ = 0
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	cZ = m.G0
	b = cZ - 176
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	if W != 0 {
		goto S
	}
	bA = 0
	base.MemoryFill(m, b, bA, int32(128))
	bB = bA
T:
	G = bB
	ao = 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(b+ao<<2)))
	if ap == 0 {
		B = G
		goto p
	}
	if G == 0 {
		goto V
	}
	aq = G
	ar = b + 128
	as = ap
	r = aq
	bC = ar
	bD = as
W:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	au = bC
	av = bD
	at = au
	j = av
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(c7) < uint32(c8) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = j
	bF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bF != 0 {
		au = j
		av = bF
		at = au
		j = av
		goto X
	}
	bG = r
	bH = j
Z:
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = bG
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	B = c9
p:
	bI = ao + 1
	if bI != 32 {
		G = B
		ao = bI
		goto U
	}
	m.G0 = b + 176
	if B == 0 {
		goto aa
	}
	bK = B
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aw = Fn19958(m, l0, bK, dd, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x == 0 {
		goto q
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	if df&32 != 0 {
		goto ac
	}
	Fn19910(m, x)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
q:
	if aw != 0 {
		S = aw
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn19959(m, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	S = aw
	goto o
S:
	X = W
ad:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = Y
	if Y != 0 {
		X = Y
		goto ad
	}
	base.MemoryFill(m, b, int32(0), int32(128))
	F = W
ae:
	bj = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bk
	Z = F
	aa = bk
af:
	ab = b + aa<<2
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bl == 0 {
		goto ag
	}
	ac = bl
	ad = b + 128
	ae = Z
	p = ac
	bm = ad
	bn = ae
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	ag = bm
	ah = bn
	af = ag
	h = ah
ai:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(c0) < uint32(c1) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = h
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bp != 0 {
		ag = h
		ah = bp
		af = ag
		h = ah
		goto ai
	}
	bq = p
	br = h
ak:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = bq
	bs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	bt = aa + 1
	if bt != 31 {
		Z = bs
		aa = bt
		goto af
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ai = c2
	aj = b + 128
	ak = bs
	q = ai
	bu = aj
	bv = ak
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	am = bu
	an = bv
	al = am
	i = an
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(c3) < uint32(c4) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = i
	bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bx != 0 {
		am = i
		an = bx
		al = am
		i = an
		goto am
	}
	by = q
	bz = i
ao:
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = by
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
ap:
	if bj != 0 {
		F = bj
		goto ae
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = c6
	goto T
ag:
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = p
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bo != 0 {
		ac = bo
		ad = p
		ae = h
		p = ac
		bm = ad
		bn = ae
		goto ah
	}
	bq = h
	br = p
	goto ak
an:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = q
	bw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bw != 0 {
		ai = bw
		aj = q
		ak = i
		q = ai
		bu = aj
		bv = ak
		goto al
	}
	by = i
	bz = q
	goto ao
V:
	B = ap
	goto p
Y:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = r
	bE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bE != 0 {
		aq = bE
		ar = r
		as = j
		r = aq
		bC = ar
		bD = as
		goto W
	}
	bG = j
	bH = r
	goto Z
aa:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	db = m.T0[da].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1, w+12, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = 0
	bK = bJ
	goto ab
ac:
	H = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(H)+144))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(H)+128))
	*(*int32)(unsafe.Add(a, uint32(H)+128)) = dh - 1
	goto q
k:
	dC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(dD)+112))
	bN = 16
	bO = -16711936
	J = 8
	az = int32(uint32((ay^base.I32_rotr(ay, bN))&bO)>>(uint(J)%32)) ^ base.I32_rotr(ay, J) + 1
	bP = int32(uint32((az^base.I32_rotr(az, bN))&bO)>>(uint(J)%32)) ^ base.I32_rotr(az, J)
	*(*int32)(unsafe.Add(a, uint32(dC)+24)) = bP
	dE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(dE)+92)) = bP
	dF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(dF)+96)) = -862638592
	bQ = y
	goto A
j:
	bM = *(*int32)(unsafe.Add(a, uint32(D)+44))
	if bM != 0 {
		aA = bM
		z = f
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(D)+156))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+168))
	if uint32(dx) < uint32(dw) {
		goto aq
	}
	dA = Fn19948(m, f)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	I = dA
	goto l
aq:
	dy = Fn19947(m, f)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	I = dy
	goto l
C:
	N = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+128))
	*(*int32)(unsafe.Add(a, uint32(N)+128)) = dJ - 1
	A = aA
	goto d
D:
	aB = k
	bU = bT
	bV = k
ar:
	bW = aB + 1
	bX = bV + base.I32_extend8_s(bU)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+(l1+1)))))
	if bY != 0 {
		aB = bW
		bU = bY
		bV = bX
		goto ar
	}
	s = bW
	O = bX
	goto E
F:
	if a7 == 0 {
		goto as
	}
	cK = 1
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	ey = base.I64_div_s(a7-cK, cL)
	a8 = (ey + cK) * cL
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = a8
	a9 = a8
	goto G
as:
	a8 = 0
	goto at
H:
	aH = aG
au:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = aI
	if aI != 0 {
		aH = aI
		goto au
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	P = aG
av:
	cc = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cd
	aJ = P
	aK = cd
aw:
	aL = c + aK<<2
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce == 0 {
		goto ax
	}
	aM = ce
	aN = c + 128
	aO = aJ
	t = aM
	cf = aN
	cg = aO
ay:
	ed = *(*int32)(unsafe.Add(a, uint32(t)+24))
	aQ = cf
	aR = cg
	aP = aQ
	l = aR
az:
	ee = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(ed) < uint32(ee) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = l
	ci = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ci != 0 {
		aQ = l
		aR = ci
		aP = aQ
		l = aR
		goto az
	}
	cj = t
	ck = l
aB:
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = cj
	cl = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	cm = aK + 1
	if cm != 31 {
		aJ = cl
		aK = cm
		goto aw
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aS = ef
	aT = c + 128
	aU = cl
	u = aS
	cn = aT
	co = aU
aC:
	eg = *(*int32)(unsafe.Add(a, uint32(u)+24))
	aW = cn
	aX = co
	aV = aW
	n = aX
aD:
	eh = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(eg) < uint32(eh) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = n
	cq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cq != 0 {
		aW = n
		aX = cq
		aV = aW
		n = aX
		goto aD
	}
	cr = u
	cs = n
aF:
	*(*int32)(unsafe.Add(a, uint32(cs)+16)) = cr
	ei = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ei
aG:
	if cc != 0 {
		P = cc
		goto av
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = ej
	goto I
ax:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aJ
	goto aG
aA:
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = t
	ch = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ch != 0 {
		aM = ch
		aN = t
		aO = l
		t = aM
		cf = aN
		cg = aO
		goto ay
	}
	cj = l
	ck = t
	goto aB
aE:
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = u
	cp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cp != 0 {
		aS = cp
		aT = u
		aU = n
		u = aS
		cn = aT
		co = aU
		goto aC
	}
	cr = n
	cs = u
	goto aF
K:
	R = aZ
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = v
	cx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if cx != 0 {
		a0 = cx
		a1 = v
		a2 = o
		v = a0
		cv = a1
		cw = a2
		goto L
	}
	cz = o
	cA = v
	goto O
P:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cD = Fn19962(m, l0, a6-base.B2i32(a6 == er))
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if cD != 0 {
		g = cD
		goto c
	}
	goto n
	goto n
}
func Fn20064(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, e, d, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, f, a0, c, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = t, v, K, N, ac, ae, av, ax, aN, aP, bc, be, bt, bv
	switch l1 + 18 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3, 4, 5, 11:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	default:
	case 9:
		goto u
	case 10:
		goto v
	}
b:
	return
o:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c != 0 {
		goto w
	}
x:
	if l0 == 0 {
		goto f
	}
d:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bi) <= uint32(l2) {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bj) <= uint32(l2) {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l2) < uint32(bl) {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
	return
p:
	if l2 == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f
	if f != 0 {
		goto b
	}
	Fn19853(m, l0, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return
s:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aW != 0 {
		goto b
	}
	Fn19954(m, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aT == 0 {
		goto z
	}
	Fn20223(m, l0, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return
v:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aB&16 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aC) <= uint32(l2) {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aD) <= uint32(l2) {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l2) < uint32(aF) {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
	return
u:
	if l2 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = aj - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	if e != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(ak) <= uint32(l2) {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(al) <= uint32(l2) {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(l2) < uint32(an) {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = l2
	return
r:
	if l2 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(R) <= uint32(l2) {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(S) <= uint32(l2) {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l2) < uint32(U) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
	return
q:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g&16 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(b) {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(b) {
		goto D
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(k) {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(z) <= uint32(l2) {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(A) <= uint32(l2) {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l2) < uint32(C) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
e:
	return
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n != 0 {
		goto F
	}
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if p != 0 {
		goto G
	}
H:
	x = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
D:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
F:
	Fn19856(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
G:
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = w - 1
	goto H
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if E != 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	if G != 0 {
		goto J
	}
K:
	P = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[P].(func(*base.Module, int32))(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
E:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l2
	goto e
I:
	Fn19856(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
J:
	H = *(*int32)(unsafe.Add(a, _consts[93]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25702016
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = L - I
	N = 25702052
	O = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = O - 1
	goto K
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if W != 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, _consts[92]))
	if Y != 0 {
		goto M
	}
N:
	ag = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[ag].(func(*base.Module, int32))(m, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
C:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l2
	return
L:
	Fn19856(m, l0, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
M:
	Z = *(*int32)(unsafe.Add(a, _consts[93]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 25702016
	ad = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = ad - aa
	ae = 25702052
	af = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = af - 1
	goto N
i:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if ap != 0 {
		goto O
	}
	ar = *(*int32)(unsafe.Add(a, _consts[92]))
	if ar != 0 {
		goto P
	}
Q:
	az = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[az].(func(*base.Module, int32))(m, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return
B:
	am = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = l2
	return
O:
	Fn19856(m, d, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return
P:
	as = *(*int32)(unsafe.Add(a, _consts[93]))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 25702016
	aw = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = aw - at
	ax = 25702052
	ay = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = ay - 1
	goto Q
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aH != 0 {
		goto R
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[92]))
	if aJ != 0 {
		goto S
	}
T:
	aR = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[aR].(func(*base.Module, int32))(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l2
	return
R:
	Fn19856(m, l0, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return
S:
	aK = *(*int32)(unsafe.Add(a, _consts[93]))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 25702016
	aO = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = aO - aL
	aP = 25702052
	aQ = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = aQ - 1
	goto T
z:
	Fn19980(m, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	return
f:
	bp = *(*int32)(unsafe.Add(a, _consts[92]))
	if bp != 0 {
		goto U
	}
V:
	bx = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[bx].(func(*base.Module, int32))(m, l2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
w:
	if l0 == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(a1) <= uint32(c) {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(a2) <= uint32(c) {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(a4) {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto d
m:
	a8 = *(*int32)(unsafe.Add(a, _consts[92]))
	if a8 != 0 {
		goto X
	}
Y:
	bg = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[bg].(func(*base.Module, int32))(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto x
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if a6 == 0 {
		goto m
	}
	Fn19856(m, l0, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto d
X:
	a9 = *(*int32)(unsafe.Add(a, _consts[93]))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 25702016
	bd = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bd - ba
	be = 25702052
	bf = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bf - 1
	goto Y
g:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bn == 0 {
		goto f
	}
	Fn19856(m, l0, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	return
y:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l2
	return
U:
	bq = *(*int32)(unsafe.Add(a, _consts[93]))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 25702016
	bu = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = bu - br
	bv = 25702052
	bw = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bw - 1
	goto V
}
func Fn22631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, bi, b, B, k, c, ax, bj, bk, R, bl, bm, bn, bo, bp, bq int32
	var S, ay, az, br, T, bs, C, bt, q, bu, g, U, V, W, X, aA int32
	var D, h, Y, d, bv, bw, aB, Z, E, F, aa, aC, ab, aD, aE, aF int32
	var aG, bx, by, bz, ac, i, f, j, aH, bA, bB, bC, bD, bE, bF, aI int32
	var ad, aJ, aK, aL, bG, bH, bI, bJ, aM, ae, aN, aO, aP, aQ, aR, af int32
	var aS, aT, ag, l, ah, r, n, bK, ai, bL, bM, bN, bO, bP, aU, s int32
	var aV, G, aj, aW, bQ, t, u, H, aX, ak, al, I, aY, aZ, a0, a1 int32
	var a2, J, v, K, am, an, ao, w, a3, L, bR, ap, bS, bT, bU, bV int32
	var bW, a4, x, a5, N, aq, a6, bX, y, z, a7, a8, a9, ar, as, at int32
	var bY, bZ, ba, bb, b0, e, O, bc, au, bd, b1, be, b2, bf, av, o int32
	var bg, b3, P, Q, b4, aw, b5, b6, bh, p int32
	var b7, b8 int64
	A = 0
	bi = m.G0
	b = bi - 288
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if ax == A {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bj != 0 {
		C = ax
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	bl = *(*int32)(unsafe.Add(a, uint32(R)+24))
	bm = base.I32_div_s(bk, int32(8))
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = bl + bm
	bn = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bo = m.T0[bn].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		p = A
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < bq {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if bs != 0 {
		C = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	C = T
d:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bt == 0 {
		goto n
	}
	ba = C
o:
	bb = 1
	if ba == 0 {
		p = bb
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b0 - 1
	p = bb
c:
	m.G0 = b + 288
	return p
k:
	C = 0
	goto d
a:
	return 0
l:
	S = c + 32
	ay = 0
p:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	az = ay + 1
	br = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if az < br {
		S = S + 4
		ay = az
		goto p
	}
	goto m
b:
	O = 0
	if e <= O {
		p = O
		goto c
	}
	bc = e & 3
	if bc != 0 {
		goto q
	}
	av = e
r:
	if uint32(e) < 4 {
		p = O
		goto c
	}
	o = av<<2 + b - 16
	bg = av + 4
s:
	b3 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	P = 1
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(g+b3<<(uint(P)%32)))) = uint16(Q)
	b4 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*uint16)(unsafe.Add(a, uint32(g+b4<<(uint(P)%32)))) = uint16(Q)
	aw = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(o+aw)))
	*(*uint16)(unsafe.Add(a, uint32(g+b5<<(uint(P)%32)))) = uint16(Q)
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint16)(unsafe.Add(a, uint32(g+b6<<(uint(P)%32)))) = uint16(Q)
	bh = bg - aw
	if aw < bh {
		o = o - 16
		bg = bh
		goto s
	}
	p = O
	goto c
n:
	q = int32(1) << (uint(B) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b7 = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = b7
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if X != 0 {
		goto h
	}
	if k < W {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = U
	h = W
	Y = V
	d = A
t:
	if D <= 7 {
		goto u
	}
	E = D
	F = Y
v:
	aa = 8
	aC = *(*int32)(unsafe.Add(a, uint32(aA+148+int32(uint32(F)>>(uint(E-aa)%32))&255<<2)))
	ab = aC >> (uint(aa) % 32)
	if aa < ab {
		aD = E
		aE = F
		aF = ab
		goto i
	}
	ac = aC & 255
	i = F
	f = E - ab
w:
	j = int32(uint32(ac) >> 4)
	switch ac & 15 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = 118
	bA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.T0[bA].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
y:
	if f <= 0 {
		goto z
	}
	aI = f
	ad = i
A:
	aJ = 1
	aK = aI - aJ
	if int32(uint32(ad)>>(uint(aK)%32))&aJ != 0 {
		goto B
	}
	aL = int32(-1) << (uint(B) % 32)
C:
	aQ = aK
	aR = ad
	af = aL
D:
	if k < h {
		goto E
	}
	aS = k
F:
	aT = aS + 1
	ag = h<<2 + 23881648
	l = aQ
	ah = h
	r = aR
	n = j
G:
	bK = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = g + bK<<1
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bL != 0 {
		goto H
	}
	if n <= 0 {
		goto I
	}
	t = l
	u = r
	H = n - 1
e:
	aX = ah + 1
	if aT != aX {
		ag = ag + 4
		l = t
		ah = aX
		r = u
		n = H
		goto G
	}
	ak = t
	al = u
	I = aT
J:
	if af != 0 {
		goto K
	}
	a1 = d
L:
	if I < k {
		D = ak
		h = I + 1
		Y = al
		d = a1
		goto t
	}
	ar = ak
	as = al
	at = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(bY))) = b8
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	ba = bZ
	goto o
f:
	if v <= k {
		goto M
	}
	a8 = J
	a9 = K
N:
	ar = a8
	as = a9
	at = an - 1
	goto j
h:
	a2 = 0
	if X == a2 {
		ar = U
		as = V
		at = a2
		goto j
	}
	J = U
	v = W
	K = V
	am = A
	an = X
	goto f
i:
	aG = Fn22554(m, b+268, aE, aD, aA, aF)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aG < 0 {
		e = d
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ac = aG
	i = by
	f = bz
	goto w
u:
	bv = Fn22553(m, b+268, Y, D, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		e = d
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if Z < 8 {
		aD = Z
		aE = aB
		aF = 1
		goto i
	}
	E = Z
	F = aB
	goto v
x:
	if j == 15 {
		aQ = f
		aR = i
		af = 0
		goto D
	}
	if j == 0 {
		J = f
		v = h
		K = i
		am = d
		an = 1
		goto f
	}
	if f < j {
		goto O
	}
	aM = f
	ae = i
P:
	aN = 1
	aO = aN << (uint(j) % 32)
	aP = aM - j
	J = aP
	v = h
	K = ae
	am = d
	an = int32(int64((aO-aN)&int32(uint32(ae)>>(uint(aP)%32))) + int64(aO))
	goto f
z:
	bC = Fn22553(m, b+268, i, f, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		e = d
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aI = bF
	ad = bE
	goto A
B:
	aL = q
	goto C
O:
	bG = Fn22553(m, b+268, i, f, j)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		e = d
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aM = bJ
	ae = bI
	goto P
E:
	aS = h
	goto F
H:
	if l <= 0 {
		goto Q
	}
	aU = l
	s = r
R:
	aV = 1
	G = aU - aV
	if int32(uint32(s)>>(uint(G)%32))&aV == 0 {
		t = G
		u = s
		H = n
		goto e
	}
	aj = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
	if q&aj != 0 {
		t = G
		u = s
		H = n
		goto e
	}
	if aj < 0 {
		goto S
	}
	aW = q
T:
	bQ = aj + aW
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(bQ)
	t = G
	u = s
	H = n
	goto e
Q:
	bM = Fn22553(m, b+268, r, l, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		e = d
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aU = bP
	s = bO
	goto R
S:
	aW = int32(65535) << (uint(B) % 32)
	goto T
I:
	ak = l
	al = r
	I = ah
	goto J
K:
	aY = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(I<<(uint(aY)%32))+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b+d<<(uint(aY)%32)))) = aZ
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(g+aZ<<(uint(a0)%32)))) = uint16(af)
	a1 = d + a0
	goto L
M:
	ao = v<<2 + 23881648
	w = J
	a3 = k - v + 1
	L = K
U:
	bR = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = g + bR<<1
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if bS == 0 {
		y = w
		z = L
		goto g
	}
	if w <= 0 {
		goto V
	}
	a4 = w
	x = L
W:
	a5 = 1
	N = a4 - a5
	if int32(uint32(x)>>(uint(N)%32))&a5 == 0 {
		y = N
		z = x
		goto g
	}
	aq = int32(*(*int16)(unsafe.Add(a, uint32(ap))))
	if q&aq != 0 {
		y = N
		z = x
		goto g
	}
	if aq < 0 {
		goto X
	}
	a6 = q
Y:
	bX = aq + a6
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(bX)
	y = N
	z = x
g:
	a7 = a3 - 1
	if a7 != 0 {
		ao = ao + 4
		w = y
		a3 = a7
		L = z
		goto U
	}
	a8 = y
	a9 = z
	goto N
V:
	bT = Fn22553(m, b+268, L, w, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		e = am
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+280))
	a4 = bW
	x = bV
	goto W
X:
	a6 = int32(65535) << (uint(B) % 32)
	goto Y
q:
	au = e<<2 + b - 4
	bd = bc
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	be = 1
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(g+b1<<(uint(be)%32)))) = uint16(b2)
	bf = bd - be
	if bf != 0 {
		au = au - 4
		bd = bf
		goto Z
	}
	av = e & -4
	goto r
}
func Fn22699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, u, aM, aN, aO, aP, K, j, c, aQ, h, v, d, k, L, aR int32
	var D, aS, w, E, aT, x, aU, y, N, O, aV, aW, l, P, aX, aY int32
	var Q, F, R, S, aZ, a0, n, a1, a2, z, T, U, V, a3, a4, o int32
	var W, X, a5, a6, p, G, Y, Z, e, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, i, H, a7, f, q, an, A, ao, ap, r int32
	var aq, s, I, ar, as, a8, at, B, C, au, b, t, av, J, aw, ax int32
	var g, a9, ba, ay, az, aA, aB, aC, bb, bc, aD, aE, aF, bd, be, aG int32
	var aH, bf, bg, aI, aJ, bh, bi, bj, aK int32
	aL = m.G0
	u = aL - 352
	m.G0 = u
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+124))
	if aO == 8 {
		aP = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if aP == 12 {
			K = 16
		} else {
			K = 1
		}
		j = K
	} else {
		j = 1
	}
	c = aM + 4096
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	v = 0
	for {
		d = v + u
		k = v + aQ
		L = 192
		aR = *(*int32)(unsafe.Add(a, uint32(k+L)))
		D = 96
		aS = int32(*(*int16)(unsafe.Add(a, uint32(h+D))))
		w = aR * (j * aS)
		E = -64
		aT = *(*int32)(unsafe.Add(a, uint32(k-E)))
		x = 32
		aU = int32(*(*int16)(unsafe.Add(a, uint32(h+x))))
		y = aT * (j * aU)
		N = w + y
		O = 128
		aV = *(*int32)(unsafe.Add(a, uint32(k+O)))
		aW = int32(*(*int16)(unsafe.Add(a, uint32(h-E))))
		l = aV * (j * aW)
		P = N - l
		aX = *(*int32)(unsafe.Add(a, uint32(k)))
		aY = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		Q = aX*(j<<13*aY) | 2048
		F = P*11116 + Q
		R = (l - w) * 20862
		S = F + R + w*17333
		aZ = *(*int32)(unsafe.Add(a, uint32(k+D)))
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		n = aZ * (j * a0)
		a1 = *(*int32)(unsafe.Add(a, uint32(k+x)))
		a2 = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		z = a1 * (j * a2)
		T = n + z
		U = T * 7274
		V = 160
		a3 = *(*int32)(unsafe.Add(a, uint32(k+V)))
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		o = a3 * (j * a4)
		W = (o + z) * 5492
		X = 224
		a5 = *(*int32)(unsafe.Add(a, uint32(k+X)))
		a6 = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		p = a5 * (j * a6)
		G = (p + (o + T)) * 3264
		Y = G + (p+z)*3000
		Z = U + z*-7562 + W + Y
		e = 12
		*(*int32)(unsafe.Add(a, uint32(d+320))) = (S - Z) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (S + Z) >> (uint(e) % 32)
		aa = F + (l-y)*3529
		ab = aa + l*-14924 + R
		ac = G + (n+o)*-9527
		ad = (p + n) * -14731
		ae = ac + (U + n*16984 + ad)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (ab - ae) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+x))) = (ab + ae) >> (uint(e) % 32)
		af = W + o*-9766 + ac
		ag = F + N*-9467
		ah = ag + w*-6461
		*(*int32)(unsafe.Add(a, uint32(d-E))) = (af + ah) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (ah - af) >> (uint(e) % 32)
		ai = ad + p*17223 + Y
		aj = aa + y*-12399
		*(*int32)(unsafe.Add(a, uint32(d+D))) = (ai + aj) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+X))) = (aj - ai) >> (uint(e) % 32)
		ak = o*8203 + n*-12019 + p*-13802 + G
		al = l*15929 + y*-11395 + ag
		*(*int32)(unsafe.Add(a, uint32(d+O))) = (ak + al) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+L))) = (al - ak) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+V))) = (P*-11585 + Q) >> (uint(e) % 32)
		am = v + 4
		if am != x {
			h = h + 2
			v = am
			continue
		}
		break
		break
	}
	i = u
	H = 0
	for {
		a7 = *(*int32)(unsafe.Add(a, uint32(l3+H)))
		f = a7 + l4<<1
		q = *(*int32)(unsafe.Add(a, uint32(i+12)))
		an = 4
		A = *(*int32)(unsafe.Add(a, uint32(i+an)))
		ao = q + A
		ap = ao * 7274
		r = *(*int32)(unsafe.Add(a, uint32(i+20)))
		aq = (r + A) * 5492
		s = *(*int32)(unsafe.Add(a, uint32(i+28)))
		I = (r + ao + s) * 3264
		ar = I + (s+A)*3000
		as = ap + A*-7562 + aq + ar
		a8 = *(*int32)(unsafe.Add(a, uint32(i)))
		at = a8<<13 + 65536
		B = *(*int32)(unsafe.Add(a, uint32(i+24)))
		C = *(*int32)(unsafe.Add(a, uint32(i+8)))
		au = B + C
		b = 16
		t = *(*int32)(unsafe.Add(a, uint32(i+b)))
		av = au - t
		J = at + av*11116
		aw = (t - B) * 20862
		ax = J + aw + B*17333
		g = 32766
		a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(as+ax)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a9)
		ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(ax-as)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(ba)
		ay = I + (q+r)*-9527
		az = (q + s) * -14731
		aA = ay + (ap + q*16984 + az)
		aB = J + (t-C)*3529
		aC = aB + t*-14924 + aw
		bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aA+aC)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bb)
		bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aC-aA)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(bc)
		aD = aq + r*-9766 + ay
		aE = J + au*-9467
		aF = aE + B*-6461
		bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aD+aF)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bd)
		be = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aF-aD)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(be)
		aG = az + s*17223 + ar
		aH = aB + C*-12399
		bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aG+aH)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bf)
		bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aH-aG)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(bg)
		aI = r*8203 + q*-12019 + s*-13802 + I
		aJ = t*15929 + C*-11395 + aE
		bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aI+aJ)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bh)
		bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aJ-aI)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bi)
		bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(av*2147472063+at)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(bj)
		aK = H + an
		if aK != 44 {
			i = i + 32
			H = aK
			continue
		}
		break
		break
	}
	m.G0 = u + 352
	return
}
func Fn22747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, g, j, aG, k, t, F, l, aH, v, G, W, aI, X, c int32
	var n, aJ, w, H, Y, aK, Z, e, o, x, aL, I, aa, aM, ab, f int32
	var p, y, aN, J, ac, aO, ad, i, q, z, aP, K, ae, aQ, af, h int32
	var r, A, aR, L, ag, aS, ah, B, aT, u, N, aU, aV, ai, aW, aX int32
	var aj, ak, al, aY, aZ, am, O, an, ao, ap, P, C, a0, Q, D, aq int32
	var R, ar, as, at, au, av, aw, a1, ax, ay, az, aA, S, s, aB, aC int32
	var a2, E, a3, aD, a4, a5, aE, aF, T, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	k = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= F {
		goto a
	}
	if g < j {
		goto a
	}
	if d < b {
		goto a
	}
	l = F
h:
	aH = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	v = j
i:
	G = aH + b<<1 + v<<6
	W = d - b + 1
j:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if aI != 0 {
		goto k
	}
	X = W - 1
	if X != 0 {
		G = G + 2
		W = X
		goto j
	}
	if v != g {
		v = v + 1
		goto i
	}
	if l != t {
		l = l + 1
		goto h
	}
a:
	c = F
l:
	if t <= c {
		goto b
	}
	if g < j {
		goto b
	}
	if d < b {
		goto b
	}
	n = t
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	w = j
n:
	H = aJ + b<<1 + w<<6
	Y = d - b + 1
o:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aK != 0 {
		goto p
	}
	Z = Y - 1
	if Z != 0 {
		H = H + 2
		Y = Z
		goto o
	}
	if w != g {
		w = w + 1
		goto n
	}
	if c < n {
		n = n - 1
		goto m
	}
b:
	e = t
q:
	if g <= j {
		goto c
	}
	if e < c {
		goto c
	}
	if d < b {
		goto c
	}
	o = j
r:
	x = c
s:
	aL = *(*int32)(unsafe.Add(a, uint32(k+x<<2)))
	I = aL + o<<6 + b<<1
	aa = d - b + 1
t:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if aM != 0 {
		goto u
	}
	ab = aa - 1
	if ab != 0 {
		I = I + 2
		aa = ab
		goto t
	}
	if e != x {
		x = x + 1
		goto s
	}
	if g != o {
		o = o + 1
		goto r
	}
c:
	f = j
v:
	if g <= f {
		goto d
	}
	if e < c {
		goto d
	}
	if d < b {
		goto d
	}
	p = g
w:
	y = c
x:
	aN = *(*int32)(unsafe.Add(a, uint32(k+y<<2)))
	J = aN + p<<6 + b<<1
	ac = d - b + 1
y:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if aO != 0 {
		goto z
	}
	ad = ac - 1
	if ad != 0 {
		J = J + 2
		ac = ad
		goto y
	}
	if y != e {
		y = y + 1
		goto x
	}
	if f < p {
		p = p - 1
		goto w
	}
d:
	i = g
A:
	if d <= b {
		goto e
	}
	if e < c {
		goto e
	}
	if i < f {
		goto e
	}
	q = b
B:
	z = c
C:
	aP = *(*int32)(unsafe.Add(a, uint32(k+z<<2)))
	K = aP + f<<6 + q<<1
	ae = i - f + 1
D:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aQ != 0 {
		goto E
	}
	af = ae - 1
	if af != 0 {
		K = K - -64
		ae = af
		goto D
	}
	if z != e {
		z = z + 1
		goto C
	}
	if q != d {
		q = q + 1
		goto B
	}
e:
	h = b
F:
	if d <= h {
		goto f
	}
	if e < c {
		goto f
	}
	if i < f {
		goto f
	}
	r = d
G:
	A = c
H:
	aR = *(*int32)(unsafe.Add(a, uint32(k+A<<2)))
	L = aR + f<<6 + r<<1
	ag = i - f + 1
I:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aS != 0 {
		goto J
	}
	ah = ag - 1
	if ah != 0 {
		L = L - -64
		ag = ah
		goto I
	}
	if A != e {
		A = A + 1
		goto H
	}
	if h < r {
		r = r - 1
		goto G
	}
f:
	B = d
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = 2
	N = aT << (uint(u) % 32)
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(u)%32))+uint32(_consts[99])))
	ai = aV * (i - f) << (uint(u) % 32)
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
	aX = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(u)%32))+uint32(_consts[99])))
	aj = 3
	ak = aX * (e - c) << (uint(aj) % 32)
	al = B - h
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[101])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(u)%32))+uint32(_consts[99])))
	am = al * aZ << (uint(aj) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ai*ai + ak*ak + am*am
	O = 0
	if e < c {
		V = O
		goto g
	}
	if i < f {
		V = O
		goto g
	}
	an = B + 1
	ao = 3
	ap = (an - h) & ao
	P = O
	C = c
L:
	if h <= B {
		goto M
	}
	U = P
N:
	if C != e {
		P = U
		C = C + 1
		goto L
	}
	V = U
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = V
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	c = l
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	e = n
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	f = o
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	i = p
	goto A
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q
	h = q
	goto F
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	B = r
	goto K
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(k+C<<2)))
	Q = P
	D = f
O:
	aq = a0 + h<<1 + D<<6
	if ap == 0 {
		goto P
	}
	R = aq
	ar = h
	as = Q
	at = ap
Q:
	au = R + 2
	av = 1
	aw = ar + av
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	ax = as + base.B2i32(a1 != 0)
	ay = at - av
	if ay != 0 {
		R = au
		ar = aw
		as = ax
		at = ay
		goto Q
	}
	az = au
	aA = aw
	S = ax
R:
	if base.B2i32(uint32(al) < uint32(ao)) == 0 {
		goto S
	}
	T = S
T:
	if D != i {
		Q = T
		D = D + 1
		goto O
	}
	U = T
	goto N
P:
	az = aq
	aA = h
	S = Q
	goto R
S:
	s = az
	aB = an - aA
	aC = S
U:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	E = 0
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	aD = 4
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+aD))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	aE = aC + base.B2i32(a2 != E) + base.B2i32(a3 != E) + base.B2i32(a4 != E) + base.B2i32(a5 != E)
	aF = aB - aD
	if aF != 0 {
		s = s + 8
		aB = aF
		aC = aE
		goto U
	}
	T = aE
	goto T
}
func Fn22754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, g, j, aG, k, t, F, l, aH, u, G, W, aI, X, c int32
	var n, aJ, v, H, Y, aK, Z, e, o, w, aL, I, aa, aM, ab, f int32
	var p, x, aN, J, ac, aO, ad, i, q, y, aP, K, ae, aQ, af, h int32
	var r, z, aR, L, ag, aS, ah, A, aT, B, N, aU, aV, ai, aW, aX int32
	var aj, ak, al, aY, aZ, am, O, an, ao, ap, P, C, a0, Q, D, aq int32
	var R, ar, as, at, au, av, aw, a1, ax, ay, az, aA, S, s, aB, aC int32
	var a2, E, a3, aD, a4, a5, aE, aF, T, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	k = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= F {
		goto a
	}
	if g < j {
		goto a
	}
	if d < b {
		goto a
	}
	l = F
h:
	aH = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	u = j
i:
	G = aH + b<<1 + u<<6
	W = d - b + 1
j:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if aI != 0 {
		goto k
	}
	X = W - 1
	if X != 0 {
		G = G + 2
		W = X
		goto j
	}
	if u != g {
		u = u + 1
		goto i
	}
	if l != t {
		l = l + 1
		goto h
	}
a:
	c = F
l:
	if t <= c {
		goto b
	}
	if g < j {
		goto b
	}
	if d < b {
		goto b
	}
	n = t
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	v = j
n:
	H = aJ + b<<1 + v<<6
	Y = d - b + 1
o:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aK != 0 {
		goto p
	}
	Z = Y - 1
	if Z != 0 {
		H = H + 2
		Y = Z
		goto o
	}
	if v != g {
		v = v + 1
		goto n
	}
	if c < n {
		n = n - 1
		goto m
	}
b:
	e = t
q:
	if g <= j {
		goto c
	}
	if e < c {
		goto c
	}
	if d < b {
		goto c
	}
	o = j
r:
	w = c
s:
	aL = *(*int32)(unsafe.Add(a, uint32(k+w<<2)))
	I = aL + o<<6 + b<<1
	aa = d - b + 1
t:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if aM != 0 {
		goto u
	}
	ab = aa - 1
	if ab != 0 {
		I = I + 2
		aa = ab
		goto t
	}
	if e != w {
		w = w + 1
		goto s
	}
	if g != o {
		o = o + 1
		goto r
	}
c:
	f = j
v:
	if g <= f {
		goto d
	}
	if e < c {
		goto d
	}
	if d < b {
		goto d
	}
	p = g
w:
	x = c
x:
	aN = *(*int32)(unsafe.Add(a, uint32(k+x<<2)))
	J = aN + p<<6 + b<<1
	ac = d - b + 1
y:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if aO != 0 {
		goto z
	}
	ad = ac - 1
	if ad != 0 {
		J = J + 2
		ac = ad
		goto y
	}
	if x != e {
		x = x + 1
		goto x
	}
	if f < p {
		p = p - 1
		goto w
	}
d:
	i = g
A:
	if d <= b {
		goto e
	}
	if e < c {
		goto e
	}
	if i < f {
		goto e
	}
	q = b
B:
	y = c
C:
	aP = *(*int32)(unsafe.Add(a, uint32(k+y<<2)))
	K = aP + f<<6 + q<<1
	ae = i - f + 1
D:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aQ != 0 {
		goto E
	}
	af = ae - 1
	if af != 0 {
		K = K - -64
		ae = af
		goto D
	}
	if y != e {
		y = y + 1
		goto C
	}
	if q != d {
		q = q + 1
		goto B
	}
e:
	h = b
F:
	if d <= h {
		goto f
	}
	if e < c {
		goto f
	}
	if i < f {
		goto f
	}
	r = d
G:
	z = c
H:
	aR = *(*int32)(unsafe.Add(a, uint32(k+z<<2)))
	L = aR + f<<6 + r<<1
	ag = i - f + 1
I:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aS != 0 {
		goto J
	}
	ah = ag - 1
	if ah != 0 {
		L = L - -64
		ag = ah
		goto I
	}
	if z != e {
		z = z + 1
		goto H
	}
	if h < r {
		r = r - 1
		goto G
	}
f:
	A = d
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	B = 2
	N = aT << (uint(B) % 32)
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[102])))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(B)%32))+uint32(_consts[103])))
	ai = aV * (i - f) << 6
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[104])))
	aX = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(B)%32))+uint32(_consts[103])))
	aj = 7
	ak = aX * (e - c) << (uint(aj) % 32)
	al = A - h
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[105])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(B)%32))+uint32(_consts[103])))
	am = al * aZ << (uint(aj) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ai*ai + ak*ak + am*am
	O = 0
	if e < c {
		V = O
		goto g
	}
	if i < f {
		V = O
		goto g
	}
	an = A + 1
	ao = 3
	ap = (an - h) & ao
	P = O
	C = c
L:
	if h <= A {
		goto M
	}
	U = P
N:
	if C != e {
		P = U
		C = C + 1
		goto L
	}
	V = U
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = V
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	c = l
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	e = n
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	f = o
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	i = p
	goto A
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q
	h = q
	goto F
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	A = r
	goto K
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(k+C<<2)))
	Q = P
	D = f
O:
	aq = a0 + h<<1 + D<<6
	if ap == 0 {
		goto P
	}
	R = aq
	ar = h
	as = Q
	at = ap
Q:
	au = R + 2
	av = 1
	aw = ar + av
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	ax = as + base.B2i32(a1 != 0)
	ay = at - av
	if ay != 0 {
		R = au
		ar = aw
		as = ax
		at = ay
		goto Q
	}
	az = au
	aA = aw
	S = ax
R:
	if base.B2i32(uint32(al) < uint32(ao)) == 0 {
		goto S
	}
	T = S
T:
	if D != i {
		Q = T
		D = D + 1
		goto O
	}
	U = T
	goto N
P:
	az = aq
	aA = h
	S = Q
	goto R
S:
	s = az
	aB = an - aA
	aC = S
U:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	E = 0
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	aD = 4
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+aD))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	aE = aC + base.B2i32(a2 != E) + base.B2i32(a3 != E) + base.B2i32(a4 != E) + base.B2i32(a5 != E)
	aF = aB - aD
	if aF != 0 {
		s = s + 8
		aB = aF
		aC = aE
		goto U
	}
	T = aE
	goto T
}
func Fn22808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, bs, d, bt, ap, b, c, bu, j, bv, aq, bw, bx, ar, by, u int32
	var bz, as, o, at, bA, bB, au, av, bC, bD, bE, bF, R, aw, ax, bG int32
	var E, S, ay, bH, bI, bJ, bK, az, bL, bM, v, bN, bO, F, bP, aA int32
	var bQ, T, bR, bS, bT, bU, bV, bW, k, bX, h, U, G, aB, aC, bY int32
	var bZ, b0, aD, aE, aF, aG, V, aH, W, X, aI, w, aJ, Y, b1, b2 int32
	var b3, b4, aK, b5, H, b6, b7, x, e, b8, b9, i, ca, cb, aL, p int32
	var aM, cc, cd, aN, aO, ce, cf, q, aP, cg, I, aQ, Z, ch, ci, aR int32
	var cj, aS, ck, cl, cm, cn, co, cp, y, cq, cr, J, cs, ct, aa, cu int32
	var cv, cw, cx, cy, cz, f, ab, cA, cB, g, ac, aT, l, aU, aV, aW int32
	var ad, aX, K, aY, r, L, ae, af, aZ, cC, a0, N, ag, z, a1, a2 int32
	var A, ah, O, a3, B, a4, a5, a6, a7, a8, C, a9, cD, ba, s, bb int32
	var cE, cF, cG, ai, bc, bd, cH, P, be, cI, aj, Q, bf, bg, cJ, cK int32
	var cL, bh, bi, bj, bk, ak, bl, al, am, bm, D, bn, an, cM, bo, cN int32
	var n, cO, ao, cP, cQ, cR, cS, bp, bq, br int32
	t = 0
	bs = m.G0
	d = bs - 16
	m.G0 = d
	bt = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t < bt {
		goto j
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	b = d + 8
	c = d + 12
	bu = m.G0
	j = bu - 16
	m.G0 = j
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(bv)
	aq = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	Fn26490(m, aq)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = Fn26389(m, bx, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if ar != 0 {
		goto y
	}
z:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bM {
		k = t
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	F = m.T0[bO].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if F == 0 {
		goto A
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aA
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bQ == aA {
		goto B
	}
C:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26378(m, bT, F, v, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bV {
		k = t
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bW + 1
	k = t
b:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if bX == 1 {
		goto D
	}
E:
	m.G0 = j + 16
	if k != 0 {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < b2 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	aK = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if H != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = H
		b6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
		*(*int32)(unsafe.Add(a, uint32(H)+8)) = b6 + 1
	}
G:
	b7 = m.G0
	x = b7 - 16
	m.G0 = x
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn26490(m, e)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn26389(m, b9, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if i != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	J = m.T0[cr].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cp
	ct = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ct == 0 {
		goto I
	}
J:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26378(m, cw, J, y, x+12)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 0 < cy {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cz + 1
d:
	Fn26520(m, l0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
e:
	aj = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = Q & 128
	bg = Q & 15
	if bg == aj {
		al = aj
		am = aj
		goto f
	}
	cJ = 25709512
	cK = *(*int32)(unsafe.Add(a, _consts[107]))
	if cK != cJ {
		goto K
	}
L:
	cL = *(*int32)(unsafe.Add(a, _consts[108]))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cL != bh&1073741823 {
		goto k
	}
	if Q&3 != 1 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bi == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bi - 1
M:
	m.G0 = x + 16
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if an != cM {
		goto c
	}
	bo = an
N:
	Fn25951(m, bo)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < cO {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n == ao {
		goto m
	}
	if ao != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	if n == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cQ + 1
Q:
	Fn25951(m, n)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
n:
	cS = *(*int32)(unsafe.Add(a, uint32(l4)))
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bq <= bp {
		goto R
	}
	br = bp
S:
	if br != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bq
j:
	m.G0 = d + 16
	return
a:
	return
y:
	u = ar
T:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	as = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	o = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if o != 0 {
		goto U
	}
	if as != 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bD == 0 {
		goto p
	}
o:
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw - ax
	if aw != ax {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bG - 1
q:
	E = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		goto V
	}
	S = 1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay + S
	if ay != 0 {
		k = S
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bH + 1
	k = S
	goto b
p:
	bI = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn26489(m, bI, j+8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = Fn26389(m, bK, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if az != 0 {
		u = az
		goto T
	}
	goto z
U:
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = at + 1
	if at == 0 {
		goto W
	}
X:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = au - av
	if au == av {
		goto Y
	}
Z:
	if base.B2i32(as == 0)&base.B2i32(o == bB) == 0 {
		goto o
	}
	goto p
W:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bA + 1
	goto X
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bC - 1
	goto Z
V:
	k = 1
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	k = t
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l0
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(T)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bR + T
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bS + T
	goto C
D:
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = G & 128
	aC = G & 15
	if aC == U {
		W = U
		X = U
		goto g
	}
	bY = 25709512
	bZ = *(*int32)(unsafe.Add(a, _consts[107]))
	if bZ != bY {
		goto aa
	}
ab:
	b0 = *(*int32)(unsafe.Add(a, _consts[108]))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b0 != aD&1073741823 {
		goto r
	}
	if G&3 != 1 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aE == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aE - 1
ac:
	goto E
r:
	goto ac
g:
	aI = h + 4
ad:
	w = *(*int32)(unsafe.Add(a, uint32(aI)))
	if w == w {
		goto ae
	}
	aJ = w
af:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if w != w {
		goto ad
	}
	if aC == 0 {
		goto t
	}
	if aB == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = 0
t:
	goto r
aa:
	Fn27768(m)
	a = m.M
	goto ab
s:
	if aB != 0 {
		goto ag
	}
ah:
	aF = aD << 1 & (G << 29) >> 31 & 2147483647
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(aG))) = V
	aH = 25709512
	if V == 25709584 {
		W = aF
		X = aH
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(V-4))) = aG
	W = aF
	X = aH
	goto g
ag:
	*(*int32)(unsafe.Add(a, _consts[110])) = h + 16
	goto ah
ae:
	aJ = W
	goto af
F:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Y == b1 {
		bo = Y
		goto N
	}
	goto c
h:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai == 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bc - bd
	if bc != bd {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cH - 1
u:
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = be + 1
	if be != 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cI + 1
	goto e
i:
	f = *(*int32)(unsafe.Add(a, _consts[109]))
	ab = 0
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if cA == ab {
		goto ai
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cD == 0 {
		goto v
	}
	ba = f + 8
aj:
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	if s == s {
		goto ak
	}
	bb = s
al:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if s != s {
		goto aj
	}
v:
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	goto i
H:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p != 0 {
		goto an
	}
	if aL != 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cf != 0 {
		goto h
	}
ao:
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cg
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aQ == 0 {
		goto ap
	}
aq:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aQ + aR
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = cj - aR
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aS
	if aS != 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ck - 1
	cl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cl != 0 {
		goto am
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.T0[cn].(func(*base.Module, int32))(m, q)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto i
an:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aM + 1
	if aM == 0 {
		goto ar
	}
as:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aN - aO
	if aN == aO {
		goto at
	}
au:
	if base.B2i32(aL == 0)&base.B2i32(p == cd) != 0 {
		goto ao
	}
	goto h
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cc + 1
	goto as
at:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ce - 1
	goto au
ap:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l0
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+8)) = uint8(Z)
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ch + Z
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ci + Z
	goto aq
I:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l0
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(aa)
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cu + aa
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cv + aa
	goto J
ai:
	cB = m.G0
	g = cB - 16
	m.G0 = g
	ac = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ac != 0 {
		goto av
	}
	aT = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	l = f + 32
	if ac != 0 {
		goto ax
	}
ay:
	K = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = 0
	if K == aY {
		A = K
		ah = base.B2i32(K != aY)
		O = ab
		goto w
	}
	r = K
	L = ab
	ae = -1
az:
	af = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if af != 0 {
		goto aA
	}
	aZ = 1
aB:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aZ
	if af != 0 {
		goto aC
	}
	if L != 0 {
		goto aD
	}
	a0 = r
aE:
	N = a0
	ag = ae - 1
aF:
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = 0
	a2 = base.B2i32(z != a1)
	if ag == a1 {
		A = z
		ah = a2
		O = N
		goto w
	}
	if z != 0 {
		r = z
		L = N
		ae = ag
		goto az
	}
	A = z
	ah = a2
	O = N
w:
	if ah != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
aI:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B != B {
		goto aJ
	}
	a4 = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if B != B {
		goto aI
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a5 != 0 {
		goto aL
	}
aM:
	if O == 0 {
		goto aN
	}
	a8 = O + 12
aO:
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	if C != C {
		goto aP
	}
	a9 = 0
aQ:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if C != C {
		goto aO
	}
aN:
	m.G0 = g + 16
	goto v
av:
	aT = ac
	goto aw
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if aU == 1 {
		goto aR
	}
	aV = aU
aS:
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
aT:
	aW = 2
	Fn27772(m, l, aW)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad != 0 {
		goto aU
	}
	aX = aW
aV:
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if ad != 0 {
		goto aT
	}
	goto ay
aR:
	aV = 2
	goto aS
aU:
	aX = ad
	goto aV
aA:
	aZ = af
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g + 12
	cC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cC + 1
	N = L
	ag = ae
	goto aF
aD:
	a0 = L
	goto aE
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if a3 != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	goto aH
aW:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	goto aX
aJ:
	a4 = B
	goto aK
aL:
	a6 = a5
aY:
	Fn27772(m, g+12, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a7 != 0 {
		a6 = a7
		goto aY
	}
	goto aM
aP:
	a9 = C
	goto aQ
ak:
	bb = s + 1
	goto al
k:
	goto M
f:
	bm = e + 4
aZ:
	D = *(*int32)(unsafe.Add(a, uint32(bm)))
	if D == D {
		goto a0
	}
	bn = D
a1:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if D != D {
		goto aZ
	}
	if bg == 0 {
		goto x
	}
	if bf == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(am)+80)) = 0
x:
	goto k
K:
	Fn27768(m)
	a = m.M
	goto L
l:
	if bf != 0 {
		goto a2
	}
a3:
	bj = bh << 1 & (Q << 29) >> 31 & 2147483647
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ak
	bl = 25709512
	if ak == 25709584 {
		al = bj
		am = bl
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ak-4))) = bk
	al = bj
	am = bl
	goto f
a2:
	*(*int32)(unsafe.Add(a, _consts[110])) = e + 16
	goto a3
a0:
	bn = al
	goto a1
m:
	if n == 0 {
		goto n
	}
	goto Q
O:
	Fn25951(m, ao)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto P
R:
	br = cS
	goto S
}
func Fn22827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bw, l, bx, by, bz, bA, ak, bB, al, g, b, t, am, u, v, w int32
	var x, an, y, ao, z, ap, aq, ar, as, n, at, au, av, aw, bC, ax int32
	var A, bD, ay, o, az, bE, aA, h, c, B, aB, C, D, E, F, aC int32
	var G, aD, H, aE, aF, aG, aH, p, aI, aJ, aK, aL, bF, aM, bG, I int32
	var J, aN, bH, aO, i, d, K, aP, L, N, O, P, aQ, Q, aR, R int32
	var aS, aT, aU, aV, q, aW, aX, aY, aZ, bI, a0, bJ, a1, S, a2, a3 int32
	var bK, a4, j, e, T, a5, U, V, W, X, a6, Y, a7, Z, a8, a9 int32
	var ba, bb, r, bc, bd, be, bf, bL, bg, bM, aa, ab, bh, bN, bi, k int32
	var f, ac, bj, ad, ae, af, ag, bk, ah, bl, ai, bm, bn, bo, bp, s int32
	var bq, br, bs, bt, bO, bu, bP, bv, aj, bQ, bR int32
	bw = m.G0
	l = bw - 16
	m.G0 = l
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bx&8 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if ak == 127 {
		goto c
	}
	A = ak
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+101)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ay = bD & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ay)
	o = l0 + 100
	az = A + 1
	if az&255 == 127 {
		goto e
	}
	I = ay
	J = az
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	aN = J + 1
	if aN&255 == 127 {
		goto g
	}
	a1 = I
	S = aN
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l4
	a2 = a1 & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(a2)
	a3 = S + 1
	if a3&255 == 127 {
		goto i
	}
	aa = a2
	ab = a3
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(l0)+111)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l5
	bh = ab + 1
	if bh&255 == 127 {
		goto k
	}
	bv = aa
	aj = bh
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(aj)
	bQ = bv & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bQ)
	bR = aj + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bR)
	m.G0 = l + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+128))
	m.T0[bz].(func(*base.Module, int32, int32))(m, l0, l+12)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto b
	}
	return
c:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bB)
	al = 0
m:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	b = 0
	t = 127
	am = -1
n:
	u = l0 + b
	v = int32(*(*int8)(unsafe.Add(a, uint32(u+102))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(u+101))))
	x = int32(*(*int8)(unsafe.Add(a, uint32(u+100))))
	an = base.B2i32(g < x) & base.B2i32(x < t)
	if an != 0 {
		goto o
	}
	y = t
p:
	ao = base.B2i32(g < w) & base.B2i32(w < y)
	if ao != 0 {
		goto q
	}
	z = y
r:
	ap = base.B2i32(g < v) & base.B2i32(v < z)
	if ap != 0 {
		goto s
	}
	aq = z
t:
	if an != 0 {
		goto u
	}
	ar = am
v:
	if ao != 0 {
		goto w
	}
	as = ar
x:
	if ap != 0 {
		goto y
	}
	n = as
z:
	at = b + 3
	if at != 24 {
		b = at
		t = aq
		am = n
		goto n
	}
	if n < 0 {
		ax = g
		goto A
	}
	au = 1
	av = g + au
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(n+(l0+100)))) = uint8(av)
	aw = al + au
	if aw != 24 {
		al = aw
		goto m
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ax = bC
A:
	A = ax + 1
	goto d
o:
	y = x
	goto p
q:
	z = w
	goto r
s:
	aq = v
	goto t
u:
	ar = b
	goto v
w:
	as = b + 1
	goto x
y:
	n = b + 2
	goto z
e:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bE)
	aA = 0
B:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	B = 127
	aB = -1
C:
	C = l0 + c
	D = int32(*(*int8)(unsafe.Add(a, uint32(C+102))))
	E = int32(*(*int8)(unsafe.Add(a, uint32(C+101))))
	F = int32(*(*int8)(unsafe.Add(a, uint32(C+100))))
	aC = base.B2i32(h < F) & base.B2i32(F < B)
	if aC != 0 {
		goto D
	}
	G = B
E:
	aD = base.B2i32(h < E) & base.B2i32(E < G)
	if aD != 0 {
		goto F
	}
	H = G
G:
	aE = base.B2i32(h < D) & base.B2i32(D < H)
	if aE != 0 {
		goto H
	}
	aF = H
I:
	if aC != 0 {
		goto J
	}
	aG = aB
K:
	if aD != 0 {
		goto L
	}
	aH = aG
M:
	if aE != 0 {
		goto N
	}
	p = aH
O:
	aI = c + 3
	if aI != 24 {
		c = aI
		B = aF
		aB = p
		goto C
	}
	if p < 0 {
		aM = h
		goto P
	}
	aJ = 1
	aK = h + aJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(p+o))) = uint8(aK)
	aL = aA + aJ
	if aL != 24 {
		aA = aL
		goto B
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	aM = bF
P:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	I = bG & -12
	J = aM + 1
	goto f
D:
	G = F
	goto E
F:
	H = E
	goto G
H:
	aF = D
	goto I
J:
	aG = c
	goto K
L:
	aH = c + 1
	goto M
N:
	p = c + 2
	goto O
g:
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bH)
	aO = 0
Q:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	K = 127
	aP = -1
R:
	L = l0 + d
	N = int32(*(*int8)(unsafe.Add(a, uint32(L+102))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(L+101))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(L+100))))
	aQ = base.B2i32(i < P) & base.B2i32(P < K)
	if aQ != 0 {
		goto S
	}
	Q = K
T:
	aR = base.B2i32(i < O) & base.B2i32(O < Q)
	if aR != 0 {
		goto U
	}
	R = Q
V:
	aS = base.B2i32(i < N) & base.B2i32(N < R)
	if aS != 0 {
		goto W
	}
	aT = R
X:
	if aQ != 0 {
		goto Y
	}
	aU = aP
Z:
	if aR != 0 {
		goto aa
	}
	aV = aU
ab:
	if aS != 0 {
		goto ac
	}
	q = aV
ad:
	aW = d + 3
	if aW != 24 {
		d = aW
		K = aT
		aP = q
		goto R
	}
	if q < 0 {
		a0 = i
		goto ae
	}
	aX = 1
	aY = i + aX
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(q+o))) = uint8(aY)
	aZ = aO + aX
	if aZ != 24 {
		aO = aZ
		goto Q
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	a0 = bI
ae:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	a1 = bJ
	S = a0 + 1
	goto h
S:
	Q = P
	goto T
U:
	R = O
	goto V
W:
	aT = N
	goto X
Y:
	aU = d
	goto Z
aa:
	aV = d + 1
	goto ab
ac:
	q = d + 2
	goto ad
i:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bK)
	a4 = 0
af:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	e = 0
	T = 127
	a5 = -1
ag:
	U = l0 + e
	V = int32(*(*int8)(unsafe.Add(a, uint32(U+102))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(U+101))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(U+100))))
	a6 = base.B2i32(j < X) & base.B2i32(X < T)
	if a6 != 0 {
		goto ah
	}
	Y = T
ai:
	a7 = base.B2i32(j < W) & base.B2i32(W < Y)
	if a7 != 0 {
		goto aj
	}
	Z = Y
ak:
	a8 = base.B2i32(j < V) & base.B2i32(V < Z)
	if a8 != 0 {
		goto al
	}
	a9 = Z
am:
	if a6 != 0 {
		goto an
	}
	ba = a5
ao:
	if a7 != 0 {
		goto ap
	}
	bb = ba
aq:
	if a8 != 0 {
		goto ar
	}
	r = bb
as:
	bc = e + 3
	if bc != 24 {
		e = bc
		T = a9
		a5 = r
		goto ag
	}
	if r < 0 {
		bg = j
		goto at
	}
	bd = 1
	be = j + bd
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(r+o))) = uint8(be)
	bf = a4 + bd
	if bf != 24 {
		a4 = bf
		goto af
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bg = bL
at:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aa = bM & -12
	ab = bg + 1
	goto j
ah:
	Y = X
	goto ai
aj:
	Z = W
	goto ak
al:
	a9 = V
	goto am
an:
	ba = e
	goto ao
ap:
	bb = e + 1
	goto aq
ar:
	r = e + 2
	goto as
k:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bN)
	bi = 0
au:
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	f = 0
	ac = 127
	bj = -1
av:
	ad = l0 + f
	ae = int32(*(*int8)(unsafe.Add(a, uint32(ad+102))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(ad+101))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(ad+100))))
	bk = base.B2i32(k < ag) & base.B2i32(ag < ac)
	if bk != 0 {
		goto aw
	}
	ah = ac
ax:
	bl = base.B2i32(k < af) & base.B2i32(af < ah)
	if bl != 0 {
		goto ay
	}
	ai = ah
az:
	bm = base.B2i32(k < ae) & base.B2i32(ae < ai)
	if bm != 0 {
		goto aA
	}
	bn = ai
aB:
	if bk != 0 {
		goto aC
	}
	bo = bj
aD:
	if bl != 0 {
		goto aE
	}
	bp = bo
aF:
	if bm != 0 {
		goto aG
	}
	s = bp
aH:
	bq = f + 3
	if bq != 24 {
		f = bq
		ac = bn
		bj = s
		goto av
	}
	if s < 0 {
		bu = k
		goto aI
	}
	br = 1
	bs = k + br
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(s+o))) = uint8(bs)
	bt = bi + br
	if bt != 24 {
		bi = bt
		goto au
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bu = bO
aI:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bv = bP
	aj = bu + 1
	goto l
aw:
	ah = ag
	goto ax
ay:
	ai = af
	goto az
aA:
	bn = ae
	goto aB
aC:
	bo = f
	goto aD
aE:
	bp = f + 1
	goto aF
aG:
	s = f + 2
	goto aH
}
func Fn23045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, B, x, C, d, D, E, F, G, H, s, q, I, r, J, y int32
	var l, K, L, N, O, i, e, f, j, c, P, z, b, Q, g, h int32
	var R, S, T, U, V, W, n, o, t, X, Y, Z, aa, ab, ac, u int32
	var ad, ae, af, ag, v, ah, ai, aj, ak, al, am, an, A, ao, ap, aq int32
	var p, w int64
	_, _, _ = N, T, V
	k = Fn23892(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(k))) = 23892036
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C <= x {
		goto f
	}
g:
	if l1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, l1)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return k
	}
a:
	return 0
b:
	return k
h:
	Fn23575(m, d+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+756)) = 2
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = s
	q = d + 768
	I = 17
	*(*uint8)(unsafe.Add(a, uint32(q)+10)) = uint8(I)
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q))) = 23903124
	r = d + 780
	J = 17
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(J)
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(r))) = 23903124
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+860)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+840)) = -2
	K = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+828)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(d)+824)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+816)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+792)) = l
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+920)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+916)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(d)+908)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+884)) = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+880)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+872)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(d)+864)) = p
	L = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+852)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(d)+888)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+896)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+904)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(d)+928)) = 12884901888
	N = Fn25525(m, d+936)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+992)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+984)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+976)) = w
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1266)) = uint8(i)
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+1204)) = uint16(e)
	f = 24307284
	*(*int32)(unsafe.Add(a, uint32(d)+1200)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+1140)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d)+1136)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+1076)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d)+1072)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+1012)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d)+1008)) = f
	j = 23910368
	*(*int32)(unsafe.Add(a, uint32(d)+1004)) = j
	c = d + 1268
	*(*uint8)(unsafe.Add(a, uint32(c)+2116)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+2114)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+2052)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1988)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1924)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1860)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1850)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1788)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1724)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1660)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1596)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1586)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1524)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1460)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1396)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1322)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+1260)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1196)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1132)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+1068)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+1058)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+996)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+932)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+868)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+804)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+794)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+732)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+668)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+604)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+540)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+530)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+404)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+266)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+2048)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1984)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1920)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1856)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1852)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1784)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1720)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1656)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1588)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1520)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1456)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1328)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1324)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1192)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+1060)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+992)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+864)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910512
	*(*int32)(unsafe.Add(a, uint32(d)+3388)) = 0
	Fn23575(m, d+3392)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[111]))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = d
	if l1 == z {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag <= 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.T0[al].(func(*base.Module, int32))(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an <= 0 {
		goto b
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if A != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = 0
	goto b
f:
	d = Fn25405(m, 4144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = 0
	goto g
i:
	b = Fn25405(m, 2436)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		goto d
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if u != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = b
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto d
l:
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1864)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1800)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1736)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1672)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1608)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1544)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1480)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1416)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1352)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1288)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1224)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1160)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1096)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+1032)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+968)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+904)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+840)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+776)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+712)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+648)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+584)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+520)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+456)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+328)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(g)
	h = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1796)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1732)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1668)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1476)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1284)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 23891328
	R = Fn25525(m, b+1928)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn25525(m, b+1964)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn25525(m, b+2000)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2426)) = 0
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2364)) = uint16(n)
	o = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+2360)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2300)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2296)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2236)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2172)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2168)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2108)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2104)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+2044)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2040)) = o
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2036)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+2434)) = uint8(t)
	Fn23024(m, b, R, l2, 1, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y <= 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.T0[aa].(func(*base.Module, int32))(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
n:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.T0[ae].(func(*base.Module, int32))(m, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto o
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+744))
	if v != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = l1
	goto c
p:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.T0[ai].(func(*base.Module, int32))(m, v)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto q
k:
	ao = Fn23047(m, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn24872(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, p, h, ae, af, a9, ba, ag, ah, ai, y, aj, ak, bb, z, K int32
	var bc, bd, al, e, am, q, an, r, ao, A, be, bf, o, bg, ap, L int32
	var N, aq, bh, B, ar, dd, de, C, as, df, dg, dh, bi, bj, bk, bl int32
	var di, bm, at, O, dj, dk, s, P, bn, au, bo, bp, bq, br, bs, D int32
	var av, bt, bu, dl, bv, bw, bx, aw, by, bz, bA, bB, ax, E, bC, bD int32
	var ay, az, bE, bF, bG, bH, bI, aA, aB, bJ, aC, bK, bL, bM, aD, bN int32
	var aE, aF, aG, aH, aI, aJ, bO, t, Q, j, R, bP, dm, S, T, dn int32
	var aK, bQ, F, b, do, dp, bR, aL, dq, U, d, bS, bT, aM, V, aN int32
	var bU, dr, bV, bW, bX, bY, c, k, W, u, aO, bZ, aP, aQ, b0, ds int32
	var aR, b1, b2, b3, b4, b5, b6, f, g, b7, dt, b8, du, b9, dv, ca int32
	var dw, cb, dx, cc, dy, cd, dz, ce, dA, X, cf, dB, dC, dD, dE, cg int32
	var Y, Z, ch, ci, cj, aS, ck, dF, aT, cl, dG, dH, v, cm, cn, dI int32
	var co, cp, dJ, cq, cr, dK, cs, ct, dL, cu, aa, cv, cw, cx, cy, cz int32
	var cA, aU, cB, dM, cC, aV, cD, cE, cF, cG, G, aW, cH, H, I, aX int32
	var cI, cJ, cK, w, cL, cM, cN, aY, cO, aZ, a0, dN, cP, cQ, cR, cS int32
	var cT, cU, ab, l, n, cV, dO, cW, dP, cX, dQ, cY, dR, cZ, dS, c0 int32
	var dT, c1, dU, ac, dV, c2, c3, dW, a1, dX, c4, a2, dY, ad, c5, c6 int32
	var c7, dZ, c8, d0, d1, a3, a4, a5, c9, da, a6, d2, a7, db, dc, d3 int32
	var d4, d5, d6, d7, d8, d9, x, J, ea, a8, eb int32
	i = 0
	p = m.G0
	h = p + -64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((ae-48)&255) < 10 {
		ag = l1
		ah = 1
		ai = i
		y = i
		aj = l1
		goto g
	}
	af = 0
	switch ae - 43 {
	case 0:
		goto w
	default:
		o = l1
		bg = ae
		ap = af
		L = i
		N = i
	case 2:
		goto x
	case 3:
		goto y
	}
z:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	if bg == 0 {
		J = aq
		goto b
	}
	if L != 0 {
		J = aq
		goto b
	}
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	B = bh
A:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[112]))))
	if ar == dd {
		goto m
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[113]))))
	if ar == de {
		goto m
	}
	C = 0
B:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o+C))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[114]))))
	if as != df {
		goto C
	}
D:
	if as == 0 {
		goto n
	}
	C = C + 1
	goto B
d:
	m.G0 = h - -64
	return
h:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = eb | a8
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	ea = 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ea)
	a8 = J
	goto h
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x == 0 {
		goto d
	}
	if x&221 == 0 {
		a8 = x
		goto h
	}
	if x&1073741824 == 0 {
		J = x
		goto b
	}
	a8 = x & -1073741825
	goto h
o:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dm != 48 {
		F = t
		b = Q
		goto i
	}
	if uint32(j) <= uint32(t) {
		F = t
		b = Q
		goto i
	}
	S = t
	T = Q
E:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch dn - 46 {
	case 0:
		aK = T
		goto p
	default:
		F = S
		b = T
	case 2:
		goto F
	}
i:
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b <= do {
		goto G
	}
	if b <= 49 {
		goto H
	}
	bR = b
I:
	aL = Fn25405(m, bR)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto j
	}
	if aL != 0 {
		U = aL
		d = aL
		goto k
	}
	J = 16
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	bO = aE
	t = aF
	Q = aG
	j = aH
	R = aI
	bP = aJ
	goto o
J:
	if A == 0 {
		goto K
	}
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bv
	if A|32 != 101 {
		J = bv
		goto b
	}
	bw = 1
	bx = e + bw
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = base.B2i32(aw == 45) | base.B2i32(aw == 43)
	if by != 0 {
		goto L
	}
	bz = bw
M:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e+bz))))
	if bA == 0 {
		goto a
	}
	if by != 0 {
		goto N
	}
	bB = bx
O:
	ax = bA
	E = bB + 1
P:
	if ax&255 != 48 {
		goto Q
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bC != 0 {
		ax = bC
		E = E + 1
		goto P
	}
Q:
	bD = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if uint32((ay-58)&255) < 246 {
		goto R
	}
	az = bD
	bE = ay
	bF = 0
S:
	bG = 255
	bH = bF*10 + bE&bG - 48
	bI = az + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(E+az))))
	if 245 < uint32((aA-58)&bG) {
		az = bI
		bE = aA
		bF = bH
		goto S
	}
	aB = bI
	bJ = aA
	aC = bH
T:
	if bJ&255 != 0 {
		goto a
	}
	bK = 1999999998
	if aB != 10 {
		goto U
	}
	bL = aC
V:
	if 50 <= base.I32_extend8_s(ax) {
		goto W
	}
	bM = bL
X:
	if uint32(aB) < 10 {
		goto Y
	}
	aD = bM
Z:
	if aw == 45 {
		goto aa
	}
	bN = aD
ab:
	aE = bN
	aF = q
	aG = z
	aH = K
	aI = r
	aJ = y
	goto l
g:
	ak = l1
	bb = ag
	z = ah
	K = aj
	bc = ai
ac:
	al = ak
	am = ak + 1
	an = bb
	ao = bc
	bd = al
	e = am
	q = an
	r = ao
ad:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((A-48)&255) <= 9 {
		goto ae
	}
	if A != 46 {
		goto q
	}
	if r != 0 {
		goto q
	}
	be = 1
	bf = bd + be
	al = bf
	am = e + be
	an = q + base.B2i32(e == q)
	ao = bf
	bd = al
	e = am
	q = an
	r = ao
	goto ad
r:
	ag = ba
	ah = af
	ai = a9
	y = i
	aj = 0
	goto g
y:
	a9 = l1
	ba = l1 + 1
	goto r
x:
	ag = l1 + 1
	ah = af
	ai = i
	y = 128
	aj = 0
	goto g
w:
	a9 = i
	ba = l1 + 1
	goto r
af:
	if K != 0 {
		goto J
	}
	o = e
	bg = A
	ap = z
	L = r
	N = y
	goto z
ae:
	ak = e
	bb = q
	z = z + 1
	K = e
	bc = r
	goto ac
q:
	goto af
ag:
	bi = 32
	bj = N | bi
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bk|bi != 115 {
		goto ah
	}
	bl = N | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bl)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bm = di
	at = bl
	O = o + 1
ai:
	if (bm|32)&255 != 110 {
		goto a
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if dj|32 != 97 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if dk|32 != 110 {
		goto a
	}
	s = O + 3
aj:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if P != 48 {
		goto ak
	}
	s = s + 1
	goto aj
al:
	dh = N | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dh)
	goto d
n:
	goto al
m:
	if ar == 0 {
		goto n
	}
	B = B + 1
	goto A
C:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[115]))))
	if as != dg {
		goto ag
	}
	goto D
ah:
	bm = bk
	at = bj
	O = o
	goto ai
ak:
	if P == 0 {
		goto d
	}
	if 246 <= uint32((P-58)&255) {
		goto am
	}
	bs = P
	D = ap
	av = 0
an:
	if bs&255 != 0 {
		goto a
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < bu {
		aE = bt
		aF = s
		aG = D
		aH = av
		aI = L
		aJ = at
		goto l
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if dl != 0 {
		goto a
	}
	if D <= bu {
		aE = bt
		aF = s
		aG = D
		aH = av
		aI = L
		aJ = at
		goto l
	}
	goto a
am:
	bn = ap
	au = s - 1
ao:
	bo = 1
	bp = au + bo
	bq = bn + bo
	br = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	if 245 < uint32((br-58)&255) {
		bn = bq
		au = bp
		goto ao
	}
	bs = br
	D = bq
	av = bp
	goto an
K:
	bO = 0
	t = q
	Q = z
	j = K
	R = r
	bP = y
	goto o
L:
	bz = 2
	goto M
N:
	bB = e + 2
	goto O
R:
	aB = bD
	bJ = ay
	aC = 0
	goto T
U:
	bL = bK
	goto V
W:
	bM = bK
	goto X
Y:
	aD = aC
	goto Z
aa:
	bN = 0 - aD
	goto ab
ap:
	F = j
	b = aK
	goto i
p:
	bQ = S + 1
	if bQ != j {
		S = bQ
		T = aK
		goto E
	}
	goto ap
F:
	aK = T - 1
	goto p
k:
	if uint32(R) < uint32(j) {
		goto aq
	}
	bS = 0
ar:
	if R != 0 {
		goto as
	}
	bT = 0
at:
	aM = bT + bO
	if uint32(F) <= uint32(j) {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bX < b {
		goto aw
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d6-b < aM {
		goto ax
	}
s:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
ay:
	Fn23877(m, l0, l2, p+-52, p+-56)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto j
	}
az:
	if U == 0 {
		goto a
	}
	Fn25407(m, U)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto j
	}
	goto a
G:
	U = 0
	d = l0 + 9
	goto k
H:
	if b < 46 {
		U = 0
		d = p + -48
		goto k
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))))
	bR = dp
	goto I
j:
	return
aq:
	bS = R - j
	goto ar
as:
	bT = bS
	goto at
au:
	V = d
	aN = j
aA:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bU != 46 {
		goto aB
	}
	bV = V
aC:
	bW = aN - 1
	if uint32(F) <= uint32(bW) {
		V = bV
		aN = bW
		goto aA
	}
	goto av
aB:
	dr = bU - 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(dr)
	bV = V + 1
	goto aC
aw:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bY
	c = p + -52
	k = p + -56
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = b - W
	if u <= bY {
		goto aD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dD + u
	dE = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dE | 2048
	cg = 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y <= cg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	if W < 0 {
		goto e
	}
	Z = cg
aF:
	if u == 1 {
		G = d
		aW = Z
		cH = 0
		goto aG
	}
	ch = b + (W ^ -1)
	ci = 3
	cj = ch & ci
	if uint32(ci) <= uint32(u-2) {
		goto aH
	}
	cy = d
	cz = Z
aI:
	cA = cj
	aU = cy
	cB = cz
aJ:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dM != 0 {
		goto aK
	}
	aV = cB
aL:
	cD = 1
	cE = cA - cD
	if cE != 0 {
		cA = cE
		aU = aU + cD
		cB = aV
		goto aJ
	}
	cF = aV
aM:
	cG = u - 1
	G = d + cG
	aW = cF
	cH = cG
aG:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = u - cH
	aX = I - 1
	if aX == 0 {
		goto aN
	}
	c3 = aX << 2
	dW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[117])))
	a1 = int32(uint32(dW*int32(uint32(H)>>(uint(aX)%32))) >> 17)
	dX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[118])))
	if a1*dX != H {
		goto aO
	}
	c4 = aW
aP:
	a2 = int32(uint32(a1*6554) >> 16)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(a2*-10+a1)+uint32(_consts[119]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + dY
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad <= 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	c5 = 1 - I
	if ad-c5 <= 0 {
		goto c
	}
	c6 = 1
	c7 = 2
	dZ = *(*int32)(unsafe.Add(a, uint32(c5<<(uint(c7)%32))+uint32(_consts[118])))
	c8 = I << (uint(c7) % 32)
	d0 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[118])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[117])))
	a3 = G + c6
	a4 = l0 + 9
	a5 = ad - c6
	c9 = a2
aQ:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a6 = int32(uint32(int32(uint32(da)>>(uint(I)%32))*d1) >> 17)
	d2 = (da-a6*d0)*dZ + c9
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(d2)
	if a5 <= 0 {
		goto c
	}
	a7 = 1
	db = a4 + a7
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(a6)
	dc = a5 - a7
	if 0 < I+dc {
		a3 = a3 + a7
		a4 = db
		a5 = dc
		c9 = a6
		goto aQ
	}
c:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d4 == 0 {
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d5 | 32
f:
	goto ay
aD:
	aO = l0 + 9
	if d != aO {
		goto aR
	}
aS:
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if dB == 0 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dC | 2080
	goto f
aR:
	if b <= 0 {
		goto u
	}
	bZ = b & 7
	if bZ == 0 {
		goto aT
	}
	aP = d
	aQ = aO
	b0 = bZ
aU:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ds)
	aR = 1
	b1 = aP + aR
	b2 = aQ + aR
	b3 = b0 - aR
	if b3 != 0 {
		aP = b1
		aQ = b2
		b0 = b3
		goto aU
	}
	b4 = b1
	b5 = b2
	b6 = b & -8
aV:
	if uint32(b) < 8 {
		goto u
	}
	f = b4
	g = b5
	b7 = b6 + 8
aW:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dt)
	b8 = 1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f+b8))))
	*(*uint8)(unsafe.Add(a, uint32(g+b8))) = uint8(du)
	b9 = 2
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(f+b9))))
	*(*uint8)(unsafe.Add(a, uint32(g+b9))) = uint8(dv)
	ca = 3
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f+ca))))
	*(*uint8)(unsafe.Add(a, uint32(g+ca))) = uint8(dw)
	cb = 4
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f+cb))))
	*(*uint8)(unsafe.Add(a, uint32(g+cb))) = uint8(dx)
	cc = 5
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f+cc))))
	*(*uint8)(unsafe.Add(a, uint32(g+cc))) = uint8(dy)
	cd = 6
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(f+cd))))
	*(*uint8)(unsafe.Add(a, uint32(g+cd))) = uint8(dz)
	ce = 7
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f+ce))))
	*(*uint8)(unsafe.Add(a, uint32(g+ce))) = uint8(dA)
	X = 8
	cf = b7 - X
	if X < cf {
		f = f + X
		g = g + X
		b7 = cf
		goto aW
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto aS
aT:
	b4 = d
	b5 = aO
	b6 = b
	goto aV
aH:
	v = d
	cm = Z
	cn = ch & -4
aX:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if dI != 0 {
		goto aY
	}
	cp = cm
aZ:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if dJ != 0 {
		goto a0
	}
	cr = cp
a1:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if dK != 0 {
		goto a2
	}
	ct = cr
a3:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if dL != 0 {
		goto a4
	}
	aa = ct
a5:
	cv = 4
	cw = v + cv
	cx = cn - cv
	if cx != 0 {
		v = cw
		cm = aa
		cn = cx
		goto aX
	}
	if cj == 0 {
		cF = aa
		goto aM
	}
	cy = cw
	cz = aa
	goto aI
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dH)
	goto f
e:
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dG | 32
	goto v
a6:
	if Y == 1 {
		goto e
	}
	if 0 < b {
		goto a7
	}
a8:
	if Y == 0 {
		goto v
	}
	goto e
aE:
	if W < 0 {
		goto a6
	}
	Z = Y
	goto aF
a7:
	aS = d
	ck = b + 1
a9:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dF != 0 {
		goto ba
	}
	aT = 1
	cl = ck - aT
	if aT < cl {
		aS = aS + aT
		ck = cl
		goto a9
	}
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto e
aY:
	co = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	cp = co
	goto aZ
a0:
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	cr = cq
	goto a1
a2:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	ct = cs
	goto a3
a4:
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	aa = cu
	goto a5
aK:
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	aV = cC
	goto aL
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(d3)
	goto c
aN:
	if 5 <= uint32(H) {
		goto bb
	}
	if H == 0 {
		goto bc
	}
	cK = 3
bd:
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
bc:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	cL = l0 + 9
	cM = w & 7
	if cM == 0 {
		goto be
	}
	cN = G
	aY = cL
	cO = cM
bf:
	aZ = 1
	a0 = cN + aZ
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(dN)
	cP = aY + aZ
	cQ = cO - aZ
	if cQ != 0 {
		cN = a0
		aY = cP
		cO = cQ
		goto bf
	}
	cR = a0
	cS = cP
	cT = w & -8
bg:
	if uint32(w) < 8 {
		goto c
	}
	cU = cT + 8
	ab = 0
bh:
	l = cS + ab
	n = cR + ab
	cV = 1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(n+cV))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dO)
	cW = 2
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(n+cW))))
	*(*uint8)(unsafe.Add(a, uint32(l+cV))) = uint8(dP)
	cX = 3
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+cX))))
	*(*uint8)(unsafe.Add(a, uint32(l+cW))) = uint8(dQ)
	cY = 4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(n+cY))))
	*(*uint8)(unsafe.Add(a, uint32(l+cX))) = uint8(dR)
	cZ = 5
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(n+cZ))))
	*(*uint8)(unsafe.Add(a, uint32(l+cY))) = uint8(dS)
	c0 = 6
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(n+c0))))
	*(*uint8)(unsafe.Add(a, uint32(l+cZ))) = uint8(dT)
	c1 = 7
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(n+c1))))
	*(*uint8)(unsafe.Add(a, uint32(l+c0))) = uint8(dU)
	ac = 8
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(n+ac))))
	*(*uint8)(unsafe.Add(a, uint32(l+c1))) = uint8(dV)
	c2 = cU - ac
	if ac < c2 {
		cU = c2
		ab = ab + ac
		goto bh
	}
	goto c
bb:
	cI = 5
	if H != cI {
		goto bi
	}
	cJ = aW + cI
bj:
	cK = cJ
	goto bd
bi:
	cJ = 7
	goto bj
be:
	cR = G
	cS = cL
	cT = w
	goto bg
aO:
	c4 = 1
	goto aP
ax:
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aM-1 <= d7-bX {
		goto az
	}
	goto s
	goto s
}
func Fn24365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, R, S, d, T, c, U, b, V, j, W, X, Y, Z, q, B int32
	var C, r, e, f, D, s, g, E, t, h, i, F, u, v, G, w int32
	var l, H, x, n, I, J, y, aa, ab, K, ac, ad, L, N, ae, z int32
	var af, ag, O, ah, ai, aj, ak int32
	var k, P, A, o, p int64
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R != 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if S != 0 {
		goto g
	}
	d = -195323
h:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T <= 0 {
		goto i
	}
	L = 0
j:
	N = L
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if ae != 0 {
		goto c
	}
	z = 192
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26977(m, af, z, 192, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = z + 1
	if O != 256 {
		z = O
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26978(m, ah, 44032, 55203, 204, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	Fn26560(m, l0+304, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 27
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
g:
	d = 192
	goto h
i:
	c = Fn25405(m, 56)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = Fn25405(m, 283580)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = Fn25405(m, 65536)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	if j != 0 {
		goto m
	}
d:
	Fn25407(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn25407(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn25407(m, j)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 7
		N = 0
		goto k
	}
a:
	return
m:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 16384
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = j
	B = 1114112
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
	C = 192
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	r = -512
n:
	e = r + j
	f = 192
	*(*int32)(unsafe.Add(a, uint32(e+540))) = f
	*(*int32)(unsafe.Add(a, uint32(e+536))) = f
	*(*int32)(unsafe.Add(a, uint32(e+532))) = f
	*(*int32)(unsafe.Add(a, uint32(e+528))) = f
	*(*int32)(unsafe.Add(a, uint32(e+524))) = f
	*(*int32)(unsafe.Add(a, uint32(e+520))) = f
	*(*int32)(unsafe.Add(a, uint32(e+516))) = f
	*(*int32)(unsafe.Add(a, uint32(e+512))) = f
	D = r + 32
	if D != 0 {
		r = D
		goto n
	}
	s = -256
o:
	g = s + j
	*(*int32)(unsafe.Add(a, uint32(g+796))) = d
	*(*int32)(unsafe.Add(a, uint32(g+792))) = d
	*(*int32)(unsafe.Add(a, uint32(g+788))) = d
	*(*int32)(unsafe.Add(a, uint32(g+784))) = d
	*(*int32)(unsafe.Add(a, uint32(g+780))) = d
	*(*int32)(unsafe.Add(a, uint32(g+776))) = d
	*(*int32)(unsafe.Add(a, uint32(g+772))) = d
	*(*int32)(unsafe.Add(a, uint32(g+768))) = d
	E = s + 32
	if E != 0 {
		s = E
		goto o
	}
	t = -256
p:
	h = t + j
	i = 192
	*(*int32)(unsafe.Add(a, uint32(h+1052))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1048))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1044))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1040))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1036))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1032))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1028))) = i
	*(*int32)(unsafe.Add(a, uint32(h+1024))) = i
	F = t + 32
	if F != 0 {
		t = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = 256
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 192
	P = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = 34845
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 412316860480
	u = 0
q:
	v = b + u
	A = 824633721024
	*(*int64)(unsafe.Add(a, uint32(v+2208))) = A
	*(*int64)(unsafe.Add(a, uint32(v+2200))) = A
	*(*int64)(unsafe.Add(a, uint32(v+2192))) = A
	G = u + 24
	if G != 8304 {
		u = G
		goto q
	}
	base.MemoryFill(m, b+10496, int32(255), int32(2304))
	w = 0
r:
	l = b + w
	o = 824633721024
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[133]))) = o
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[134]))) = o
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[135]))) = o
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[136]))) = o
	H = w + 32
	if H != 256 {
		w = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 2720
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = 2656
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 8521215117184
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 7971459303168
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 7421703489152
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 6871947675136
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 6322191861120
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 5772436047104
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 5222680233088
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4672924419072
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4123168605056
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 3573412791040
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 3023656977024
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 2473901163008
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1924145348992
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1374389534976
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 824633720960
	*(*int64)(unsafe.Add(a, uint32(b))) = 274877906944
	x = 0
s:
	n = b + x
	p = 11407433140832
	*(*int64)(unsafe.Add(a, uint32(n+152))) = p
	*(*int64)(unsafe.Add(a, uint32(n+144))) = p
	*(*int64)(unsafe.Add(a, uint32(n+136))) = p
	*(*int64)(unsafe.Add(a, uint32(n+128))) = p
	I = x + 32
	if I != 2048 {
		x = I
		goto s
	}
	J = 96
t:
	y = J + 32
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aa {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))))
	if ab != 0 {
		goto u
	}
	K = Fn26976(m, b, y, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if K < 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(ad+K<<2))) = 192
b:
	if uint32(y) < 2016 {
		J = y
		goto t
	}
	L = c
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 30
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
}
func Fn25814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bq, i, z, t, p, br, d, bs, bt, bu, j, aj, ak, bv, bw, bx int32
	var by, A, al, bz, am, an, H, ao, ap, bA, I, aq, ar, bB, as, bC int32
	var at, bD, q, J, bE, bF, bG, bH, au, K, bI, bJ, bK, bL, L, u int32
	var B, av, bM, bN, bO, bP, N, bQ, bR, bS, e, bT, bU, bV, k, aw int32
	var ax, bW, bX, bY, bZ, C, ay, b0, az, aA, O, aB, aC, b1, P, aD int32
	var aE, b2, aF, b3, aG, b4, r, Q, b5, b6, b7, b8, aH, R, b, b9 int32
	var aI, ca, cb, aJ, aK, aL, aM, S, aN, cc, c, aO, aP, cd, v, ce int32
	var cf, cg, ch, ci, aQ, aR, T, aS, U, V, cj, ck, cl, w, cm, cn int32
	var co, cp, aT, aU, g, cq, cr, cs, ct, aV, cu, cv, cw, cx, l, cy int32
	var cz, aW, cA, W, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aX, cK, cL int32
	var aY, X, aZ, Y, Z, cM, cN, cO, D, cP, cQ, x, cR, a0, aa, cS int32
	var cT, cU, a1, y, cV, ab, cW, cX, cY, E, cZ, c0, c1, c2, a2, ac int32
	var c3, c4, c5, c6, h, c7, c8, c9, da, db, dc, ad, f, dd, de, df int32
	var n, a3, a4, dg, dh, di, dj, F, a5, dk, a6, a7, ae, a8, a9, dl int32
	var af, ba, bb, dm, bc, dn, bd, do, s, ag, dp, dq, dr, ds, be, ah int32
	var dt, bf, bg, du, dv, bh, dw, dx, o, dy, dz, bi, dA, dB, dC, bj int32
	var bk, dD, dE, bl, G, ai, bm, dF, dG, bn int32
	var bo, dH, dI, bp int64
	_ = bR
	bq = m.G0
	i = bq - 16
	m.G0 = i
	if l2-l1 < 2 {
		goto g
	}
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bo
	z = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = t + 112
	Fn26919(m, p, base.I64_extend_i32_s(l1))
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = Fn26921(m, p)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+224))
	j = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	if uint32(d) < 128 {
		q = d
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	if aj != 0 {
		goto w
	}
	ak = 65535
x:
	if uint32(d) <= uint32(ak) {
		goto y
	}
	if uint32(d) <= 1114111 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = bD - 1
d:
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+23)))
	switch bE {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		au = -1
	}
D:
	K = au
j:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+224))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	L = K
	u = d
	B = 0
k:
	av = *(*int32)(unsafe.Add(a, uint32(t)+152))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+140))
	if av <= bM {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)+164))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	dI = m.T0[bO].(func(*base.Module, int32) int64)(m, p)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bp = dI
F:
	N = base.I32_wrap_i64(bp)
	bQ = base.B2i32(l2 <= N)
	if l2 <= N {
		goto l
	}
	if uint32(bL) <= uint32(L&65535) {
		goto l
	}
	bR = Fn26915(m, p)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = Fn26921(m, p)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+224))
	k = *(*int32)(unsafe.Add(a, uint32(bV)+24))
	if uint32(e) < 128 {
		r = e
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if aw != 0 {
		goto G
	}
	ax = 65535
H:
	if uint32(e) <= uint32(ax) {
		goto I
	}
	if uint32(e) <= 1114111 {
		goto J
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = b4 - 1
e:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+23)))
	switch b5 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		aH = -1
	}
N:
	R = aH
m:
	L = R
	u = e
	goto k
g:
	m.G0 = i + 16
	return
a:
	return
w:
	ak = 4095
	goto x
y:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv+int32(uint32(d)>>5)&134217726))))
	q = bw + d&63
	goto d
z:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bx <= d {
		goto O
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj != 0 {
		goto P
	}
	al = 2040
Q:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(A+int32(uint32(d)>>13)&524286+al))))
	am = int32(*(*int16)(unsafe.Add(a, uint32(A+int32(uint32(d)>>8)&62+bz<<1))))
	an = am & 65535
	H = int32(uint32(d) >> 4)
	ao = H & 31
	if 0 <= am {
		goto R
	}
	I = 1
	aq = 2
	ar = A + an&32767<<(uint(I)%32) + H&24<<(uint(I)%32) + int32(uint32(ao)>>(uint(aq)%32))&6
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	as = H & 7 << (uint(I) % 32)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(ar+as)+2)))
	at = bB<<(uint(as+aq)%32)&196608 | bC
S:
	q = at + d&15
	goto d
O:
	by = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = by - 2
	goto d
P:
	al = 128
	goto Q
R:
	ap = 1
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(A+ao<<(uint(ap)%32)+an<<(uint(ap)%32)))))
	at = bA
	goto S
C:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(q+J))))
	au = bH
	goto D
B:
	bG = *(*int32)(unsafe.Add(a, uint32(J+q<<2)))
	K = bG
	goto j
A:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(J+q<<1))))
	K = bF
	goto j
T:
	if bf <= 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg <= 0 {
		goto U
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bh = dv
V:
	if l1 < bh {
		goto W
	}
	o = bg
X:
	if o <= 0 {
		goto Y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+o<<2-4)))
	bi = dz
Z:
	if l2 <= bi {
		G = o
		goto n
	}
	if -1 <= o {
		goto aa
	}
ab:
	dB = Fn27028(m, z, o+1, i+12)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dB == 0 {
		G = bj
		goto n
	}
	bk = bj
ac:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(dD+bk<<2))) = l2
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = dE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	G = bl
n:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai
	if G <= ai {
		goto ad
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bm+G<<2-4)))
	bn = dG
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bn
	goto g
l:
	if bQ == 0 {
		goto af
	}
	bf = B
ag:
	goto T
E:
	dH = *(*int64)(unsafe.Add(a, uint32(t)+144))
	bp = dH + base.I64_extend_i32_u(av)
	goto F
G:
	ax = 4095
	goto H
I:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW+int32(uint32(e)>>5)&134217726))))
	r = bX + e&63
	goto e
J:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bY <= e {
		goto ah
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw != 0 {
		goto ai
	}
	ay = 2040
aj:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(C+int32(uint32(e)>>13)&524286+ay))))
	az = int32(*(*int16)(unsafe.Add(a, uint32(C+int32(uint32(e)>>8)&62+b0<<1))))
	aA = az & 65535
	O = int32(uint32(e) >> 4)
	aB = O & 31
	if 0 <= az {
		goto ak
	}
	P = 1
	aD = 2
	aE = C + aA&32767<<(uint(P)%32) + O&24<<(uint(P)%32) + int32(uint32(aB)>>(uint(aD)%32))&6
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	aF = O & 7 << (uint(P) % 32)
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aF)+2)))
	aG = b2<<(uint(aF+aD)%32)&196608 | b3
al:
	r = aG + e&15
	goto e
ah:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = bZ - 2
	goto e
ai:
	ay = 128
	goto aj
ak:
	aC = 1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(C+aB<<(uint(aC)%32)+aA<<(uint(aC)%32)))))
	aG = b1
	goto al
M:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+Q))))
	aH = b8
	goto N
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q+r<<2)))
	R = b7
	goto m
K:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+r<<1))))
	R = b6
	goto m
af:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if b9 <= 0 {
		goto am
	}
	S = 0
an:
	aN = 0
	cc = m.G0
	c = cc - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aO != 0 {
		aQ = aO
		goto o
	}
	aP = Fn25405(m, 24)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aP != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	h = aN
b:
	m.G0 = c + 16
	if h != 0 {
		goto aq
	}
	ad = B
ar:
	f = Fn26921(m, p)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+224))
	n = *(*int32)(unsafe.Add(a, uint32(df)+24))
	if uint32(f) < 128 {
		s = f
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+22)))
	if a3 != 0 {
		goto as
	}
	a4 = 65535
at:
	if uint32(f) <= uint32(a4) {
		goto au
	}
	if uint32(f) <= 1114111 {
		goto av
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = do - 1
f:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+23)))
	switch dp {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
		be = -1
	}
az:
	ah = be
p:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dt <= 0 {
		L = ah
		u = f
		B = ad
		goto k
	}
	bf = ad
	goto ag
am:
	aI = b + 76
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	switch ca {
	case 0:
		aL = 9355702
		goto q
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = aM
	goto an
q:
	aM = aL
	goto r
aA:
	aL = b + 95
	goto q
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if aJ != 0 {
		goto aC
	}
	aK = 9355702
aD:
	aM = aK
	goto r
aC:
	aK = aJ
	goto aD
o:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if 0 < aR {
		goto aE
	}
aF:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	g = c + 12
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU < cq {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, _consts[139]))
	if cr == 2 {
		goto s
	}
	cs = Fn26496(m, 25706360)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto s
	}
	aV = Fn25405(m, 24)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aV == 0 {
		goto aG
	}
	cv = Fn26855(m, aV, 17678, g)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = cv
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < cx {
		goto c
	}
	l = Fn25405(m, 8)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if l == 0 {
		goto aH
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l))) = 24038636
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if cA <= aW {
		goto aI
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	m.T0[cF].(func(*base.Module, int32))(m, l)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
c:
	Fn26125(m, 3, 17679)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[141])) = cI
	Fn26497(m, 25706360)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
h:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < cK {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, _consts[140]))
	aY = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if aY <= 0 {
		goto i
	}
	X = aY + 1
aJ:
	aZ = *(*int32)(unsafe.Add(a, _consts[140]))
	Y = X - 2
	Z = 0
	if Y < Z {
		D = Z
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cM <= Y {
		D = Z
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+Y<<2)))
	D = cO
t:
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	x = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, D, u, S)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if x == 0 {
		goto aK
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if cS != 0 {
		goto aL
	}
	Fn27004(m, aa, x, c+8)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	h = x
	goto b
ao:
	v = Fn26996(m, aP, c+8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 24326712
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = v
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cf <= 0 {
		aQ = v
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	m.T0[ch].(func(*base.Module, int32))(m, v)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ap
aE:
	T = aR + 1
aM:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	U = T - 2
	V = 0
	if U < V {
		w = V
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cj <= U {
		w = V
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+U<<2)))
	w = cl
u:
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, w, u, S)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		h = w
		goto b
	}
	aT = T - 1
	if 2 <= aT {
		T = aT
		goto aM
	}
	goto aF
s:
	aX = *(*int32)(unsafe.Add(a, _consts[141]))
	if aX <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	goto h
aG:
	*(*int32)(unsafe.Add(a, _consts[140])) = 0
	goto c
aH:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < cz {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto c
aI:
	*(*int32)(unsafe.Add(a, _consts[142])) = l
	W = *(*int32)(unsafe.Add(a, _consts[140]))
	cB = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cB != 0 {
		goto aN
	}
	Fn27004(m, W, l, g)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto c
aN:
	Fn27005(m, W, l, g)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a1 != 0 {
		ac = a1
		goto v
	}
	y = Fn25405(m, 8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if y != 0 {
		goto aO
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ab
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW <= ab {
		h = ab
		goto b
	}
aP:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn27008(m, cX, y, 0, c+8)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cZ <= 0 {
		ac = E
		goto v
	}
	if E != 0 {
		goto aQ
	}
aR:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a2
	h = a2
	goto b
aK:
	a0 = X - 1
	if 2 <= a0 {
		X = a0
		goto aJ
	}
	goto i
aL:
	Fn27005(m, aa, x, c+8)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	h = x
	goto b
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	m.T0[c4].(func(*base.Module, int32, int32))(m, ac, u)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	h = c6
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = 24038604
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
	goto aP
aQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	m.T0[c1].(func(*base.Module, int32))(m, E)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto aR
aq:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c7)+296)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	db = m.T0[da].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, h, p, N, l2, z, c8, i+12)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ad = db + B
	goto ar
as:
	a4 = 4095
	goto at
au:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(dg+int32(uint32(f)>>5)&134217726))))
	s = dh + f&63
	goto f
av:
	di = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if di <= f {
		goto aS
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if a3 != 0 {
		goto aT
	}
	a5 = 2040
aU:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(F+int32(uint32(f)>>13)&524286+a5))))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(F+int32(uint32(f)>>8)&62+dk<<1))))
	a7 = a6 & 65535
	ae = int32(uint32(f) >> 4)
	a8 = ae & 31
	if 0 <= a6 {
		goto aV
	}
	af = 1
	ba = 2
	bb = F + a7&32767<<(uint(af)%32) + ae&24<<(uint(af)%32) + int32(uint32(a8)>>(uint(ba)%32))&6
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	bc = ae & 7 << (uint(af) % 32)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bb+bc)+2)))
	bd = dm<<(uint(bc+ba)%32)&196608 | dn
aW:
	s = bd + f&15
	goto f
aS:
	dj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = dj - 2
	goto f
aT:
	a5 = 128
	goto aU
aV:
	a9 = 1
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(F+a8<<(uint(a9)%32)+a7<<(uint(a9)%32)))))
	bd = dl
	goto aW
ay:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(s+ag))))
	be = ds
	goto az
ax:
	dr = *(*int32)(unsafe.Add(a, uint32(ag+s<<2)))
	ah = dr
	goto p
aw:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(ag+s<<1))))
	ah = dq
	goto p
U:
	bh = 0
	goto V
W:
	Fn27026(m, z, l1, 0, i+12)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = dx
	goto X
Y:
	bi = 0
	goto Z
aa:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o < dA {
		bk = o
		goto ac
	}
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
	bn = ai
	goto ae
}
func Fn26725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, c, G, p, H, I, J, d, q, K, L, r, N, O, P, e int32
	var Q, R, s, S, T, U, f, j, V, t, W, u, X, Y, Z, g int32
	var k, aa, v, ab, w, ac, ad, ae, h, af, ag, x, ah, ai, aj, i int32
	var y, ak, z, al, am, A, B, an, ao, l, ap, aq, n, C, ar, as int32
	var D, E, at, au, o, av, aw, b int32
	F = m.G0
	c = F - 16
	m.G0 = c
	switch l2 - 22 {
	case 0:
		goto i
	default:
		b = 0
	case 5:
		goto j
	case 8:
		goto k
	case 12:
		goto l
	case 27:
		goto m
	case 28:
		goto n
	case 29:
		goto o
	case 30:
		goto p
	case 31:
		goto q
	case 33:
		goto r
	}
a:
	m.G0 = c + 16
	return base.I32_extend8_s(b)
r:
	n = 1
	C = 0
	ar = Fn26034(m, l1, C, C, c+12, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if 0 <= ar {
		b = n
		goto a
	}
	D = 0
	E = 1
	at = Fn26037(m, l1, D, D, c+12, E, E)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if 0 <= at {
		b = n
		goto a
	}
	o = 0
	av = Fn26037(m, l1, o, o, c+12, 1, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	b = int32(uint32(av^-1) >> 31)
	goto a
q:
	l = 0
	ap = Fn26037(m, l1, l, l, c+12, 1, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	b = int32(uint32(ap^-1) >> 31)
	goto a
p:
	A = 0
	B = 1
	an = Fn26037(m, l1, A, A, c+12, B, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = int32(uint32(an^-1) >> 31)
	goto a
o:
	z = 0
	al = Fn26034(m, l1, z, z, c+12, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	b = int32(uint32(al^-1) >> 31)
	goto a
n:
	if uint32(l1) <= 55295 {
		goto s
	}
	if uint32(l1) <= 65535 {
		goto t
	}
	if 1114111 < uint32(l1) {
		i = 3596
		goto c
	}
	if 919551 < uint32(l1) {
		i = 13540
		goto c
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[144]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+ai<<1)+uint32(_consts[143]))))
	i = l1&31 + aj<<2
c:
	y = 1
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(i<<(uint(y)%32))+uint32(_consts[143]))))
	b = int32(uint32(ak)>>2) & y
	goto a
m:
	if uint32(l1) <= 55295 {
		goto u
	}
	if uint32(l1) <= 65535 {
		goto v
	}
	if 1114111 < uint32(l1) {
		h = 3596
		goto d
	}
	if 919551 < uint32(l1) {
		h = 13540
		goto d
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[144]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+ad<<1)+uint32(_consts[143]))))
	h = l1&31 + ae<<2
d:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[143]))))
	b = base.B2i32(af&3 != 0)
	goto a
l:
	if uint32(l1) <= 55295 {
		goto w
	}
	if uint32(l1) <= 65535 {
		goto x
	}
	if 1114111 < uint32(l1) {
		g = 3596
		goto e
	}
	if 919551 < uint32(l1) {
		g = 13540
		goto e
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[144]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+Y<<1)+uint32(_consts[143]))))
	g = l1&31 + Z<<2
e:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[143]))))
	if k&8 == 0 {
		goto y
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8190)+uint32(_consts[145]))))
	v = int32(uint32(aa) >> 11)
z:
	b = v & 1
	goto a
j:
	if uint32(l1) <= 55295 {
		goto A
	}
	if uint32(l1) <= 65535 {
		goto B
	}
	if 1114111 < uint32(l1) {
		f = 3596
		goto f
	}
	if 919551 < uint32(l1) {
		f = 13540
		goto f
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[144]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+T<<1)+uint32(_consts[143]))))
	f = l1&31 + U<<2
f:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[143]))))
	if j&8 == 0 {
		goto C
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8190)+uint32(_consts[145]))))
	t = int32(uint32(V)>>7) & 96
D:
	b = base.B2i32(t == 32)
	goto a
k:
	if uint32(l1) <= 55295 {
		goto E
	}
	if uint32(l1) <= 65535 {
		goto F
	}
	if 1114111 < uint32(l1) {
		e = 3596
		goto g
	}
	if 919551 < uint32(l1) {
		e = 13540
		goto g
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[144]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+O<<1)+uint32(_consts[143]))))
	e = l1&31 + P<<2
g:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[143]))))
	b = base.B2i32(Q&3 == 2)
	goto a
i:
	if uint32(l1) <= 55295 {
		goto G
	}
	if uint32(l1) <= 65535 {
		goto H
	}
	if 1114111 < uint32(l1) {
		d = 3596
		goto h
	}
	if 919551 < uint32(l1) {
		d = 13540
		goto h
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[144]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+I<<1)+uint32(_consts[143]))))
	d = l1&31 + J<<2
h:
	q = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d<<(uint(q)%32))+uint32(_consts[143]))))
	b = base.B2i32(K&3 == q)
	goto a
G:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[143]))))
	d = l1&31 + G<<2
	goto h
H:
	if uint32(l1) < 56320 {
		goto I
	}
	p = 0
J:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+p)+uint32(_consts[143]))))
	d = l1&31 + H<<2
	goto h
I:
	p = 640
	goto J
E:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[143]))))
	e = l1&31 + L<<2
	goto g
F:
	if uint32(l1) < 56320 {
		goto K
	}
	r = 0
L:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+r)+uint32(_consts[143]))))
	e = l1&31 + N<<2
	goto g
K:
	r = 640
	goto L
A:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[143]))))
	f = l1&31 + R<<2
	goto f
B:
	if uint32(l1) < 56320 {
		goto M
	}
	s = 0
N:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+s)+uint32(_consts[143]))))
	f = l1&31 + S<<2
	goto f
M:
	s = 640
	goto N
C:
	t = j & 96
	goto D
w:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[143]))))
	g = l1&31 + W<<2
	goto e
x:
	if uint32(l1) < 56320 {
		goto O
	}
	u = 0
P:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+u)+uint32(_consts[143]))))
	g = l1&31 + X<<2
	goto e
O:
	u = 640
	goto P
y:
	v = int32(uint32(k&240) >> 4)
	goto z
u:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[143]))))
	h = l1&31 + ab<<2
	goto d
v:
	if uint32(l1) < 56320 {
		goto Q
	}
	w = 0
R:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+w)+uint32(_consts[143]))))
	h = l1&31 + ac<<2
	goto d
Q:
	w = 640
	goto R
s:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[143]))))
	i = l1&31 + ag<<2
	goto c
t:
	if uint32(l1) < 56320 {
		goto S
	}
	x = 0
T:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+x)+uint32(_consts[143]))))
	i = l1&31 + ah<<2
	goto c
S:
	x = 640
	goto T
b:
	return 0
}
func Fn27322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bG, b, bh, n, bH, o, bI, bl, bm, bi, bJ, bK, bn, bo, bj, p int32
	var bL, q, bM, bp, bq, bk, bN, bO, r, br, bs, s, bP, t, bQ, u int32
	var bt, bu, bv, bR, bS, bw, v, bx, by, w, bT, x, bU, y, bz, bA int32
	var bB, bV, bC, bW, bD, z, A, B, bX, C, D, c, bY, E, F, bZ int32
	var G, H, b0, I, J, K, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, L, N, O, ch, P, Q, d, ci, R, S int32
	var cj, T, U, ck, V, W, X, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, k, l, Y, Z, aa, cB, ab, ac, e int32
	var cC, ad, ae, cD, af, ag, cE, ah, ai, aj, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, ak, al, am, cV, an, ao int32
	var f, cW, ap, aq, cX, ar, as, cY, at, au, av, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, aw, ax, ay, df, az int32
	var aA, g, dg, aB, aC, dh, aD, aE, di, aF, aG, aH, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, aI, aJ, aK, dz int32
	var aL, aM, h, dA, aN, aO, dB, aP, aQ, dC, aR, aS, aT, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, aU, aV, aW int32
	var dT, aX, aY, i, dU, aZ, a0, dV, a1, a2, dW, a3, a4, a5, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, a6, a7 int32
	var ed, a8, a9, j, ee, ba, bb, ef, bc, bd, eg, be, bf, bg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, bE, eC, eD, bF, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs int64
	bG = m.G0
	b = bG - 288
	m.G0 = b
	bh = 16
	n = l2 + bh
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	o = l2 + 48
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(l1+bl)))
	bi = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(l2+bi)))
	bK = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	bn = 8
	bo = *(*int32)(unsafe.Add(a, uint32(l1+bn)))
	bj = 24
	p = l2 + bj
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	q = l2 + 56
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	bp = 12
	bq = *(*int32)(unsafe.Add(a, uint32(l1+bp)))
	bk = 28
	bN = *(*int32)(unsafe.Add(a, uint32(l2+bk)))
	bO = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	r = l2 + 32
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1+bh)))
	s = l2 + 80
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	t = l2 + 112
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	u = l2 + 96
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1+bi)))
	bR = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	bS = *(*int32)(unsafe.Add(a, uint32(l2+116)))
	bw = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	v = l2 + 40
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	by = *(*int32)(unsafe.Add(a, uint32(l1+bj)))
	w = l2 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	x = l2 + 120
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	y = l2 + 104
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1+bk)))
	bV = *(*int32)(unsafe.Add(a, uint32(l2+92)))
	bC = *(*int32)(unsafe.Add(a, uint32(l2+108)))
	bW = *(*int32)(unsafe.Add(a, uint32(l2+124)))
	bD = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	*(*int32)(unsafe.Add(a, uint32(l0+bk))) = bB ^ (bV ^ bC&bW) ^ bD
	*(*int32)(unsafe.Add(a, uint32(l0+bj))) = bx ^ (by ^ (bT ^ bz&bU))
	*(*int32)(unsafe.Add(a, uint32(l0+bi))) = bu ^ (bv ^ (bR ^ bw&bS))
	*(*int32)(unsafe.Add(a, uint32(l0+bh))) = br ^ (bs ^ (bP ^ bt&bQ))
	*(*int32)(unsafe.Add(a, uint32(l0+bp))) = bC ^ (bq ^ (bN ^ bD&bO))
	*(*int32)(unsafe.Add(a, uint32(l0+bn))) = bz ^ (bo ^ (bL ^ bx&bM))
	*(*int32)(unsafe.Add(a, uint32(l0+bl))) = bw ^ (bm ^ (bJ ^ bu&bK))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bt ^ (bA ^ (bH ^ br&bI))
	eF = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eK
	z = b + 256
	A = b + 240
	B = b + 224
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(A)+12))
	D = 22
	c = 1020
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(D)%32))&c)+uint32(_consts[146])))
	E = *(*int32)(unsafe.Add(a, uint32(A)+8))
	F = 14
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[147])))
	G = *(*int32)(unsafe.Add(a, uint32(A)+4))
	H = 6
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[148])))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	J = 255
	K = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(I&J<<(uint(K)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(z))) = bX ^ (bY ^ (bZ ^ (b0 ^ b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(D)%32))&c)+uint32(_consts[146])))
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(F)%32))&c)+uint32(_consts[147])))
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[148])))
	b6 = *(*int32)(unsafe.Add(a, uint32(G&J<<(uint(K)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b2 ^ (b3 ^ (b4 ^ (b5 ^ b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(D)%32))&c)+uint32(_consts[146])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[147])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(H)%32))&c)+uint32(_consts[148])))
	cb = *(*int32)(unsafe.Add(a, uint32(E&J<<(uint(K)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b7 ^ (b8 ^ (b9 ^ (ca ^ cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(D)%32))&c)+uint32(_consts[146])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[147])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[148])))
	cg = *(*int32)(unsafe.Add(a, uint32(C&J<<(uint(K)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cc ^ (cd ^ (ce ^ (cf ^ cg)))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(x))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(t))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eQ
	L = b + 256
	N = b + 208
	O = b + 192
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Q = 22
	d = 1020
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&d)+uint32(_consts[146])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = 14
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[147])))
	T = *(*int32)(unsafe.Add(a, uint32(N)+4))
	U = 6
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[148])))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	W = 255
	X = 2
	cl = *(*int32)(unsafe.Add(a, uint32(V&W<<(uint(X)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(L))) = ch ^ (ci ^ (cj ^ (ck ^ cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&d)+uint32(_consts[146])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&d)+uint32(_consts[147])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[148])))
	cq = *(*int32)(unsafe.Add(a, uint32(T&W<<(uint(X)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cm ^ (cn ^ (co ^ (cp ^ cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(Q)%32))&d)+uint32(_consts[146])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[147])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&d)+uint32(_consts[148])))
	cv = *(*int32)(unsafe.Add(a, uint32(R&W<<(uint(X)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cr ^ (cs ^ (ct ^ (cu ^ cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&d)+uint32(_consts[146])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[147])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[148])))
	cA = *(*int32)(unsafe.Add(a, uint32(P&W<<(uint(X)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cw ^ (cx ^ (cy ^ (cz ^ cA)))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(y))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(u))) = eS
	k = l2 - -64
	eT = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eT
	l = l2 + 72
	eU = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eW
	Y = b + 256
	Z = b + 176
	aa = b + 160
	cB = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ac = 22
	e = 1020
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&e)+uint32(_consts[146])))
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ae = 14
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[147])))
	af = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ag = 6
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[148])))
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	ai = 255
	aj = 2
	cF = *(*int32)(unsafe.Add(a, uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB ^ (cC ^ (cD ^ (cE ^ cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ac)%32))&e)+uint32(_consts[146])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ae)%32))&e)+uint32(_consts[147])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[148])))
	cK = *(*int32)(unsafe.Add(a, uint32(af&ai<<(uint(aj)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cG ^ (cH ^ (cI ^ (cJ ^ cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ac)%32))&e)+uint32(_consts[146])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[147])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ag)%32))&e)+uint32(_consts[148])))
	cP = *(*int32)(unsafe.Add(a, uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cL ^ (cM ^ (cN ^ (cO ^ cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&e)+uint32(_consts[146])))
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[147])))
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[148])))
	cU = *(*int32)(unsafe.Add(a, uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cQ ^ (cR ^ (cS ^ (cT ^ cU)))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(w))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(s))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e2
	ak = b + 256
	al = b + 144
	am = b + 128
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ao = 22
	f = 1020
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&f)+uint32(_consts[146])))
	ap = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aq = 14
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[147])))
	ar = *(*int32)(unsafe.Add(a, uint32(al)+4))
	as = 6
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[148])))
	at = *(*int32)(unsafe.Add(a, uint32(al)))
	au = 255
	av = 2
	cZ = *(*int32)(unsafe.Add(a, uint32(at&au<<(uint(av)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cV ^ (cW ^ (cX ^ (cY ^ cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ao)%32))&f)+uint32(_consts[146])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(aq)%32))&f)+uint32(_consts[147])))
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[148])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar&au<<(uint(av)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c0 ^ (c1 ^ (c2 ^ (c3 ^ c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(ao)%32))&f)+uint32(_consts[146])))
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[147])))
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(as)%32))&f)+uint32(_consts[148])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap&au<<(uint(av)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = c5 ^ (c6 ^ (c7 ^ (c8 ^ c9)))
	da = *(*int32)(unsafe.Add(a, uint32(am)+12))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&f)+uint32(_consts[146])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[147])))
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[148])))
	de = *(*int32)(unsafe.Add(a, uint32(an&au<<(uint(av)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = da ^ (db ^ (dc ^ (dd ^ de)))
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(k))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	aw = b + 256
	ax = b + 112
	ay = b + 96
	df = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aA = 22
	g = 1020
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&g)+uint32(_consts[146])))
	aB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aC = 14
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[147])))
	aD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aE = 6
	di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[148])))
	aF = *(*int32)(unsafe.Add(a, uint32(ax)))
	aG = 255
	aH = 2
	dj = *(*int32)(unsafe.Add(a, uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aw))) = df ^ (dg ^ (dh ^ (di ^ dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aA)%32))&g)+uint32(_consts[146])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aC)%32))&g)+uint32(_consts[147])))
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[148])))
	do = *(*int32)(unsafe.Add(a, uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dk ^ (dl ^ (dm ^ (dn ^ do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aA)%32))&g)+uint32(_consts[146])))
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[147])))
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aE)%32))&g)+uint32(_consts[148])))
	dt = *(*int32)(unsafe.Add(a, uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dp ^ (dq ^ (dr ^ (ds ^ dt)))
	du = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&g)+uint32(_consts[146])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[147])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[148])))
	dy = *(*int32)(unsafe.Add(a, uint32(az&aG<<(uint(aH)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = du ^ (dv ^ (dw ^ (dx ^ dy)))
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(q))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(o))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fe
	aI = b + 256
	aJ = b + 80
	aK = b - -64
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aM = 22
	h = 1020
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&h)+uint32(_consts[146])))
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aO = 14
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[147])))
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aQ = 6
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[148])))
	aR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aS = 255
	aT = 2
	dD = *(*int32)(unsafe.Add(a, uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dz ^ (dA ^ (dB ^ (dC ^ dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&h)+uint32(_consts[146])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aO)%32))&h)+uint32(_consts[147])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[148])))
	dI = *(*int32)(unsafe.Add(a, uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dE ^ (dF ^ (dG ^ (dH ^ dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&h)+uint32(_consts[146])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[147])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aQ)%32))&h)+uint32(_consts[148])))
	dN = *(*int32)(unsafe.Add(a, uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dJ ^ (dK ^ (dL ^ (dM ^ dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&h)+uint32(_consts[146])))
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[147])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[148])))
	dS = *(*int32)(unsafe.Add(a, uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dO ^ (dP ^ (dQ ^ (dR ^ dS)))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(v))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(r))) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fk
	aU = b + 256
	aV = b + 48
	aW = b + 32
	dT = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aY = 22
	i = 1020
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aY)%32))&i)+uint32(_consts[146])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	a0 = 14
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[147])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	a2 = 6
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[148])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a4 = 255
	a5 = 2
	dX = *(*int32)(unsafe.Add(a, uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dT ^ (dU ^ (dV ^ (dW ^ dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aY)%32))&i)+uint32(_consts[146])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a0)%32))&i)+uint32(_consts[147])))
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[148])))
	d2 = *(*int32)(unsafe.Add(a, uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dY ^ (dZ ^ (d0 ^ (d1 ^ d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aY)%32))&i)+uint32(_consts[146])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[147])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a2)%32))&i)+uint32(_consts[148])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = d3 ^ (d4 ^ (d5 ^ (d6 ^ d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aY)%32))&i)+uint32(_consts[146])))
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[147])))
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[148])))
	ec = *(*int32)(unsafe.Add(a, uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = d8 ^ (d9 ^ (ea ^ (eb ^ ec)))
	fl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(p))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(n))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	a6 = b + 256
	a7 = b + 16
	ed = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = 22
	j = 1020
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a9)%32))&j)+uint32(_consts[146])))
	ba = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bb = 14
	ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bb)%32))&j)+uint32(_consts[147])))
	bc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	bd = 6
	eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bd)%32))&j)+uint32(_consts[148])))
	be = *(*int32)(unsafe.Add(a, uint32(a7)))
	bf = 255
	bg = 2
	eh = *(*int32)(unsafe.Add(a, uint32(be&bf<<(uint(bg)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ed ^ (ee ^ (ef ^ (eg ^ eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(a9)%32))&j)+uint32(_consts[146])))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(bb)%32))&j)+uint32(_consts[147])))
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bd)%32))&j)+uint32(_consts[148])))
	em = *(*int32)(unsafe.Add(a, uint32(bc&bf<<(uint(bg)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ei ^ (ej ^ (ek ^ (el ^ em)))
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(a9)%32))&j)+uint32(_consts[146])))
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bb)%32))&j)+uint32(_consts[147])))
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(bd)%32))&j)+uint32(_consts[148])))
	er = *(*int32)(unsafe.Add(a, uint32(ba&bf<<(uint(bg)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = en ^ (eo ^ (ep ^ (eq ^ er)))
	es = *(*int32)(unsafe.Add(a, uint32(b)+12))
	et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a9)%32))&j)+uint32(_consts[146])))
	eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bb)%32))&j)+uint32(_consts[147])))
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bd)%32))&j)+uint32(_consts[148])))
	ew = *(*int32)(unsafe.Add(a, uint32(a8&bf<<(uint(bg)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = es ^ (et ^ (eu ^ (ev ^ ew)))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fs
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bq ^ ex
	ey = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bo ^ ey
	ez = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bm ^ ez
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA ^ eA
	eB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bs ^ eB
	bE = l2 + 68
	eC = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bv ^ eC
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = by ^ eD
	bF = l2 + 76
	eE = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bB ^ eE
	m.G0 = b + 288
	return
}
func Fn27325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bG, b, bh, n, bH, o, bI, bi, bJ, bl, bK, bL, bj, p, bM, bm int32
	var bN, q, bO, bk, bP, bn, bQ, bR, r, bo, s, bS, bT, t, bU, u int32
	var bp, bq, bV, bW, bX, br, v, bs, w, bY, bZ, x, b0, y, bt, b1 int32
	var bu, b2, b3, bv, b4, bw, bx, by, bz, bA, bB, bC, bD, z, A, B int32
	var b5, C, D, c, b6, E, F, b7, G, H, b8, I, J, K, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, L, N int32
	var O, cp, P, Q, d, cq, R, S, cr, T, U, cs, V, W, X, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, k int32
	var l, Y, Z, aa, cJ, ab, ac, e, cK, ad, ae, cL, af, ag, cM, ah int32
	var ai, aj, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, ak, al, am, c3, an, ao, f, c4, ap, aq, c5, ar, as, c6 int32
	var at, au, av, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, aw, ax, ay, dn, az, aA, g, do, aB, aC, dp, aD, aE int32
	var dq, aF, aG, aH, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, aI, aJ, aK, dH, aL, aM, h, dI, aN, aO, dJ, aP int32
	var aQ, dK, aR, aS, aT, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, aU, aV, aW, d1, aX, aY, i, d2, aZ, a0, d3 int32
	var a1, a2, d4, a3, a4, a5, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, a6, a7, el, a8, a9, j, em, ba, bb, en int32
	var bc, bd, eo, be, bf, bg, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, bE, eK, eL, bF, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA int64
	bG = m.G0
	b = bG - 288
	m.G0 = b
	bh = 16
	n = l2 + bh
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	o = l2 + 48
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(l2+bi)))
	bl = 4
	bK = *(*int32)(unsafe.Add(a, uint32(l1+bl)))
	bL = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	bj = 24
	p = l2 + bj
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = 8
	bN = *(*int32)(unsafe.Add(a, uint32(l1+bm)))
	q = l2 + 56
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = 28
	bP = *(*int32)(unsafe.Add(a, uint32(l2+bk)))
	bn = 12
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+bn)))
	bR = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	r = l2 + 32
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	s = l2 + 80
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1+bh)))
	t = l2 + 112
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	u = l2 + 96
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	bV = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	bW = *(*int32)(unsafe.Add(a, uint32(l1+bi)))
	bX = *(*int32)(unsafe.Add(a, uint32(l2+116)))
	br = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	v = l2 + 40
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	w = l2 + 88
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1+bj)))
	x = l2 + 120
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	y = l2 + 104
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2+92)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+bk)))
	bv = *(*int32)(unsafe.Add(a, uint32(l2+108)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l2+124)))
	bw = bu ^ (b2 ^ b3 ^ bv&b4)
	*(*int32)(unsafe.Add(a, uint32(l0+bk))) = bw
	bx = bs ^ (bt&b0 ^ (bY ^ bZ))
	*(*int32)(unsafe.Add(a, uint32(l0+bj))) = bx
	by = bq ^ (br&bX ^ (bV ^ bW))
	*(*int32)(unsafe.Add(a, uint32(l0+bi))) = by
	bz = bo ^ (bp&bU ^ (bS ^ bT))
	*(*int32)(unsafe.Add(a, uint32(l0+bh))) = bz
	bA = bv ^ (bR&bu ^ (bP ^ bQ))
	*(*int32)(unsafe.Add(a, uint32(l0+bn))) = bA
	bB = bt ^ (bs&bO ^ (bM ^ bN))
	*(*int32)(unsafe.Add(a, uint32(l0+bm))) = bB
	bC = br ^ (bq&bL ^ (bJ ^ bK))
	*(*int32)(unsafe.Add(a, uint32(l0+bl))) = bC
	bD = bp ^ (bo&bI ^ (bH ^ b1))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD
	eN = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eS
	z = b + 256
	A = b + 240
	B = b + 224
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(A)+12))
	D = 22
	c = 1020
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(D)%32))&c)+uint32(_consts[146])))
	E = *(*int32)(unsafe.Add(a, uint32(A)+8))
	F = 14
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(F)%32))&c)+uint32(_consts[147])))
	G = *(*int32)(unsafe.Add(a, uint32(A)+4))
	H = 6
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(H)%32))&c)+uint32(_consts[148])))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	J = 255
	K = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(I&J<<(uint(K)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(z))) = b5 ^ (b6 ^ (b7 ^ (b8 ^ b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(D)%32))&c)+uint32(_consts[146])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(F)%32))&c)+uint32(_consts[147])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(H)%32))&c)+uint32(_consts[148])))
	ce = *(*int32)(unsafe.Add(a, uint32(G&J<<(uint(K)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ca ^ (cb ^ (cc ^ (cd ^ ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(D)%32))&c)+uint32(_consts[146])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&c)+uint32(_consts[147])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(H)%32))&c)+uint32(_consts[148])))
	cj = *(*int32)(unsafe.Add(a, uint32(E&J<<(uint(K)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cf ^ (cg ^ (ch ^ (ci ^ cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(D)%32))&c)+uint32(_consts[146])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(F)%32))&c)+uint32(_consts[147])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(H)%32))&c)+uint32(_consts[148])))
	co = *(*int32)(unsafe.Add(a, uint32(C&J<<(uint(K)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ck ^ (cl ^ (cm ^ (cn ^ co)))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(x))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(t))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eY
	L = b + 256
	N = b + 208
	O = b + 192
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Q = 22
	d = 1020
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&d)+uint32(_consts[146])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = 14
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&d)+uint32(_consts[147])))
	T = *(*int32)(unsafe.Add(a, uint32(N)+4))
	U = 6
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&d)+uint32(_consts[148])))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	W = 255
	X = 2
	ct = *(*int32)(unsafe.Add(a, uint32(V&W<<(uint(X)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(L))) = cp ^ (cq ^ (cr ^ (cs ^ ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&d)+uint32(_consts[146])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&d)+uint32(_consts[147])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&d)+uint32(_consts[148])))
	cy = *(*int32)(unsafe.Add(a, uint32(T&W<<(uint(X)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cu ^ (cv ^ (cw ^ (cx ^ cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(Q)%32))&d)+uint32(_consts[146])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&d)+uint32(_consts[147])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&d)+uint32(_consts[148])))
	cD = *(*int32)(unsafe.Add(a, uint32(R&W<<(uint(X)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cz ^ (cA ^ (cB ^ (cC ^ cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&d)+uint32(_consts[146])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&d)+uint32(_consts[147])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&d)+uint32(_consts[148])))
	cI = *(*int32)(unsafe.Add(a, uint32(P&W<<(uint(X)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cE ^ (cF ^ (cG ^ (cH ^ cI)))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(y))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(u))) = e0
	k = l2 - -64
	e1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e1
	l = l2 + 72
	e2 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	Y = b + 256
	Z = b + 176
	aa = b + 160
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ac = 22
	e = 1020
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&e)+uint32(_consts[146])))
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ae = 14
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&e)+uint32(_consts[147])))
	af = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ag = 6
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&e)+uint32(_consts[148])))
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	ai = 255
	aj = 2
	cN = *(*int32)(unsafe.Add(a, uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cJ ^ (cK ^ (cL ^ (cM ^ cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ac)%32))&e)+uint32(_consts[146])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ae)%32))&e)+uint32(_consts[147])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&e)+uint32(_consts[148])))
	cS = *(*int32)(unsafe.Add(a, uint32(af&ai<<(uint(aj)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cO ^ (cP ^ (cQ ^ (cR ^ cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ac)%32))&e)+uint32(_consts[146])))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&e)+uint32(_consts[147])))
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ag)%32))&e)+uint32(_consts[148])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cT ^ (cU ^ (cV ^ (cW ^ cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&e)+uint32(_consts[146])))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&e)+uint32(_consts[147])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&e)+uint32(_consts[148])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cY ^ (cZ ^ (c0 ^ (c1 ^ c2)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(w))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(s))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fa
	ak = b + 256
	al = b + 144
	am = b + 128
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ao = 22
	f = 1020
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&f)+uint32(_consts[146])))
	ap = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aq = 14
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&f)+uint32(_consts[147])))
	ar = *(*int32)(unsafe.Add(a, uint32(al)+4))
	as = 6
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&f)+uint32(_consts[148])))
	at = *(*int32)(unsafe.Add(a, uint32(al)))
	au = 255
	av = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(at&au<<(uint(av)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3 ^ (c4 ^ (c5 ^ (c6 ^ c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ao)%32))&f)+uint32(_consts[146])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(aq)%32))&f)+uint32(_consts[147])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&f)+uint32(_consts[148])))
	dc = *(*int32)(unsafe.Add(a, uint32(ar&au<<(uint(av)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c8 ^ (c9 ^ (da ^ (db ^ dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(am)+8))
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(ao)%32))&f)+uint32(_consts[146])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&f)+uint32(_consts[147])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(as)%32))&f)+uint32(_consts[148])))
	dh = *(*int32)(unsafe.Add(a, uint32(ap&au<<(uint(av)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dd ^ (de ^ (df ^ (dg ^ dh)))
	di = *(*int32)(unsafe.Add(a, uint32(am)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&f)+uint32(_consts[146])))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&f)+uint32(_consts[147])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&f)+uint32(_consts[148])))
	dm = *(*int32)(unsafe.Add(a, uint32(an&au<<(uint(av)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = di ^ (dj ^ (dk ^ (dl ^ dm)))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(k))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fg
	aw = b + 256
	ax = b + 112
	ay = b + 96
	dn = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aA = 22
	g = 1020
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&g)+uint32(_consts[146])))
	aB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aC = 14
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&g)+uint32(_consts[147])))
	aD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aE = 6
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&g)+uint32(_consts[148])))
	aF = *(*int32)(unsafe.Add(a, uint32(ax)))
	aG = 255
	aH = 2
	dr = *(*int32)(unsafe.Add(a, uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn ^ (do ^ (dp ^ (dq ^ dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aA)%32))&g)+uint32(_consts[146])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aC)%32))&g)+uint32(_consts[147])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&g)+uint32(_consts[148])))
	dw = *(*int32)(unsafe.Add(a, uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ds ^ (dt ^ (du ^ (dv ^ dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aA)%32))&g)+uint32(_consts[146])))
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&g)+uint32(_consts[147])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aE)%32))&g)+uint32(_consts[148])))
	dB = *(*int32)(unsafe.Add(a, uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dx ^ (dy ^ (dz ^ (dA ^ dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&g)+uint32(_consts[146])))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&g)+uint32(_consts[147])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&g)+uint32(_consts[148])))
	dG = *(*int32)(unsafe.Add(a, uint32(az&aG<<(uint(aH)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dC ^ (dD ^ (dE ^ (dF ^ dG)))
	fh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(q))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(o))) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fm
	aI = b + 256
	aJ = b + 80
	aK = b - -64
	dH = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aM = 22
	h = 1020
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&h)+uint32(_consts[146])))
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aO = 14
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&h)+uint32(_consts[147])))
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aQ = 6
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&h)+uint32(_consts[148])))
	aR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aS = 255
	aT = 2
	dL = *(*int32)(unsafe.Add(a, uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aI))) = dH ^ (dI ^ (dJ ^ (dK ^ dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&h)+uint32(_consts[146])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aO)%32))&h)+uint32(_consts[147])))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&h)+uint32(_consts[148])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dM ^ (dN ^ (dO ^ (dP ^ dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&h)+uint32(_consts[146])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&h)+uint32(_consts[147])))
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aQ)%32))&h)+uint32(_consts[148])))
	dV = *(*int32)(unsafe.Add(a, uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dR ^ (dS ^ (dT ^ (dU ^ dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&h)+uint32(_consts[146])))
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&h)+uint32(_consts[147])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&h)+uint32(_consts[148])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dW ^ (dX ^ (dY ^ (dZ ^ d0)))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(v))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(r))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fs
	aU = b + 256
	aV = b + 48
	aW = b + 32
	d1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aY = 22
	i = 1020
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aY)%32))&i)+uint32(_consts[146])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	a0 = 14
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&i)+uint32(_consts[147])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	a2 = 6
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&i)+uint32(_consts[148])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a4 = 255
	a5 = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aU))) = d1 ^ (d2 ^ (d3 ^ (d4 ^ d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aY)%32))&i)+uint32(_consts[146])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a0)%32))&i)+uint32(_consts[147])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a2)%32))&i)+uint32(_consts[148])))
	ea = *(*int32)(unsafe.Add(a, uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = d6 ^ (d7 ^ (d8 ^ (d9 ^ ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aY)%32))&i)+uint32(_consts[146])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a0)%32))&i)+uint32(_consts[147])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a2)%32))&i)+uint32(_consts[148])))
	ef = *(*int32)(unsafe.Add(a, uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = eb ^ (ec ^ (ed ^ (ee ^ ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aY)%32))&i)+uint32(_consts[146])))
	ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a0)%32))&i)+uint32(_consts[147])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&i)+uint32(_consts[148])))
	ek = *(*int32)(unsafe.Add(a, uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = eg ^ (eh ^ (ei ^ (ej ^ ek)))
	ft = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(p))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(n))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fy
	a6 = b + 256
	a7 = b + 16
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = 22
	j = 1020
	em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a9)%32))&j)+uint32(_consts[146])))
	ba = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bb = 14
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bb)%32))&j)+uint32(_consts[147])))
	bc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	bd = 6
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bd)%32))&j)+uint32(_consts[148])))
	be = *(*int32)(unsafe.Add(a, uint32(a7)))
	bf = 255
	bg = 2
	ep = *(*int32)(unsafe.Add(a, uint32(be&bf<<(uint(bg)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(a6))) = el ^ (em ^ (en ^ (eo ^ ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(a9)%32))&j)+uint32(_consts[146])))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(bb)%32))&j)+uint32(_consts[147])))
	et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bd)%32))&j)+uint32(_consts[148])))
	eu = *(*int32)(unsafe.Add(a, uint32(bc&bf<<(uint(bg)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eq ^ (er ^ (es ^ (et ^ eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(a9)%32))&j)+uint32(_consts[146])))
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bb)%32))&j)+uint32(_consts[147])))
	ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(bd)%32))&j)+uint32(_consts[148])))
	ez = *(*int32)(unsafe.Add(a, uint32(ba&bf<<(uint(bg)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ev ^ (ew ^ (ex ^ (ey ^ ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a9)%32))&j)+uint32(_consts[146])))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bb)%32))&j)+uint32(_consts[147])))
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bd)%32))&j)+uint32(_consts[148])))
	eE = *(*int32)(unsafe.Add(a, uint32(a8&bf<<(uint(bg)%32))+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = eA ^ (eB ^ (eC ^ (eD ^ eE)))
	fz = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fA
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = eF ^ bA
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = eG ^ bB
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eH ^ bC
	eI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = eI ^ bD
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = eJ ^ bz
	bE = l2 + 68
	eK = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = eK ^ by
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = eL ^ bx
	bF = l2 + 76
	eM = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = eM ^ bw
	m.G0 = b + 288
	return
}
