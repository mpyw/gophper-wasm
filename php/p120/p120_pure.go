//go:build !arm64 && !amd64

package p120

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p119"
	"unsafe"
)

func Fn143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Y, b, x, Z, k, y, z, aa, ab, l, n, A, B, ac, ad, C int32
	var h, D, E, ae, c, af, ag, ah, ai, o, F, aj, ak, G, al, am int32
	var an, H, p, ao, ap, aq, I, f, J, ar, q, as, at, K, L, au int32
	var av, aw, ax, ay, N, d, az, r, aA, s, O, aB, t, u, P, aC int32
	var v, e, i, w, aD, g, aE, aF, aG, aH, aI, aJ, aK, aL, Q, R int32
	var aM, aN, aO, aP, aQ, aR, j int32
	var S, aS, T, U, V, W, X, aT, aU int64
	_, _ = am, aE
	Y = m.G0
	b = Y - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto k
	}
l:
	if l3 != 0 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	l = 8424113
o:
	if l2 != 0 {
		goto p
	}
	n = 3
q:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if A != 0 {
		goto r
	}
	B = 9749860
s:
	ac = Fn293(m, l, n, b+28, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = n
	h = l
	D = ac
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
		goto u
	}
v:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag != 0 {
		goto g
	}
	Fn334(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
c:
	if l4 != 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(at)+64))
	if K != 0 {
		s = K
		goto d
	}
	L = Fn122(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L != 0 {
		s = L
		goto d
	}
	j = 0
e:
	m.G0 = b + 48
	return j
k:
	Fn325(m, x)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto l
	}
a:
	return 0
m:
	if l2 != 0 {
		goto x
	}
	k = 9357320
y:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if y != 0 {
		goto z
	}
	z = 9749860
A:
	aa = Fn308(m, l3, k, b+28, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = l2
	h = k
	D = aa
	goto t
x:
	k = l1
	goto y
z:
	z = y
	goto A
n:
	l = l1
	goto o
p:
	n = l2
	goto q
r:
	B = A
	goto s
u:
	Fn334(m, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	goto v
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	if l5&1 == 0 {
		p = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai == 0 {
		p = c
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	if F != 0 {
		goto B
	}
	G = 32
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_extend8_s(G)
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = Fn10008(m, al, 0, 8578247, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H == 0 {
		goto c
	}
	p = H
h:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ao == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn325(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	j = I
	goto e
B:
	G = F
	goto C
b:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	w = b + 32
	aD = m.G0
	g = aD - 16
	m.G0 = g
	if w != 0 {
		goto D
	}
E:
	m.G0 = g + 16
	aT = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Fn347(m, e, aU)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aT
	if l3 != 0 {
		goto f
	}
	if C != 3 {
		goto f
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if aH^28526|(aI^119) != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn325(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
F:
	j = 1
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = av
	*(*uint32)(unsafe.Add(a, uint32(d)+56)) = uint32(S)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ax
	e = d
	i = r
	goto b
i:
	*(*uint32)(unsafe.Add(a, uint32(v)+56)) = uint32(T)
	e = v
	i = 0
	goto b
H:
	aS = *(*int64)(unsafe.Add(a, uint32(f-16)))
	P = Fn324(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+216)) = 1
	v = P
	T = aS
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = u
	e = t
	i = u
	goto b
d:
	O = Fn324(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+216)) = 3
	t = O
	u = s
	goto j
I:
	aA = *(*int32)(unsafe.Add(a, uint32(f-16)))
	s = aA
	goto d
J:
	av = *(*int32)(unsafe.Add(a, uint32(f-4)))
	S = *(*int64)(unsafe.Add(a, uint32(f-16)))
	aw = *(*int32)(unsafe.Add(a, uint32(f-8)))
	ax = Fn9499(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(J)))
	d = Fn324(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = N
	r = 0
	switch N - 1 {
	case 0:
		v = d
		T = S
		goto i
	case 1:
		goto G
	case 2:
		t = d
		u = r
		goto j
	default:
		e = d
		i = r
		goto b
	}
w:
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	J = f - 20
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	switch ar - 1 {
	case 0:
		goto H
	case 1:
		goto J
	case 2:
		goto I
	default:
	}
	q = 0
	Fn11878(m, q, 8583678, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = q
	goto e
D:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aE = Fn27780(m, 0, 1000, g+8)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(g)+8))
	W = 1000000000
	X = base.I64_div_u_s(V, W)
	*(*int64)(unsafe.Add(a, uint32(w))) = X
	aF = base.I32_div_u_s(base.I32_wrap_i64(V-X*W), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(aF)
	goto E
f:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 2
	if l5&Q != 0 {
		goto K
	}
	R = Q
L:
	Fn311(m, aL, e, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn343(m, aN, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn346(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+196)) = 0
	Fn325(m, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto F
K:
	R = 3
	goto L
}
func Fn228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, x, b, y, z, A, B, C, D, j, E, F, G, H, I, J int32
	var K, e, c, k, L, l, N, n, o, O, p, q, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, f, aa, ab, ac, r, ad, ae, af, ag int32
	var ah, i, ai, aj, ak, g, al, am, s, t, an, ao, ap, u, v, aq int32
	var ar, as, at, au, av, w, aw, ax, ay, az, aA, aB, aC int32
	var h int64
	d = 0
	x = m.G0
	b = x - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 96
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 108
	B = Fn9561(m, y, 8702571, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 100
	F = Fn9561(m, D, 8702596, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	I = Fn9561(m, H, 8702515, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto c
	}
	Fn11880(m, 8503432, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = e - 32
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if l != 0 {
		goto h
	}
i:
	n = e - 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		goto j
	}
k:
	p = e - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto l
	}
m:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = Z - 8
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	if ae != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn151(m, af)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	return
f:
	Fn325(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	Fn325(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	Fn325(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
l:
	Fn329(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn227(m, c, aA, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
n:
	Fn11872(m, 8192, 8947476, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = Fn226(m, c, T, U, V, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	goto b
o:
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn151(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i-8))))
	if ai == 0 {
		goto p
	}
	g = Fn324(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, g, am, int32(224))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if t != 0 {
		goto q
	}
	u = s
r:
	v = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if v != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	*(*int32)(unsafe.Add(a, uint32(e-28))) = as
	at = *(*int32)(unsafe.Add(a, uint32(i-16)))
	au = Fn330(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw-8)))
	ay = Fn327(m, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	goto d
p:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn151(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
q:
	an = Fn9499(m, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = an
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ap
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = v
	goto t
}
func Fn234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, cc, d, ae, cd, G, af, ce, cf, a1, cg, ch, ag, a2, a3, a4 int32
	var ci, a5, ah, cj, E, g, ck, cl, a6, F, cm, cn, a7, co, cp, cq int32
	var e, a8, c, cr, cs, ct, a9, cu, cv, cw, cx, cy, b, ba, bb, ai int32
	var h, aj, i, ak, cz, cA, al, bc, bd, be, H, I, cB, cC, cD, bf int32
	var bg, am, j, an, k, ao, cE, cF, ap, bh, bi, bj, J, K, cG, cH int32
	var cI, bk, bl, aq, l, ar, n, as, cJ, cK, at, bm, bn, bo, L, N int32
	var cL, cM, cN, bp, bq, au, o, av, p, aw, cO, cP, ax, br, bs, bt int32
	var O, P, cQ, cR, cS, bu, bv, ay, q, az, r, aA, cT, cU, aB, bw int32
	var bx, by, Q, R, cV, cW, cX, bz, bA, aC, s, aD, t, aE, cY, cZ int32
	var aF, bB, bC, bD, S, T, c0, c1, c2, bE, bF, aG, u, aH, v, aI int32
	var c3, c4, aJ, bG, bH, bI, U, V, c5, c6, c7, bJ, bK, aK, w, aL int32
	var x, aM, c8, c9, aN, bL, bM, bN, W, X, da, db, dc, bO, bP, aO int32
	var y, aP, z, aQ, dd, de, aR, bQ, bR, bS, Y, Z, df, dg, dh, bT int32
	var bU, aS, A, aT, B, aU, di, dj, aV, bV, bW, bX, aa, ab, dk, dl int32
	var dm, bY, bZ, aW, C, aX, D, aY, dn, do, aZ, b0, b1, b2, ac, ad int32
	var dp, dq, dr, ds, b3, dt, du, a0, dv, b4, dw, b5, b6, b7, b8, b9 int32
	var ca, cb, dx int32
	f = 0
	cc = m.G0
	d = cc - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2047
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(ae) {
		goto u
	}
	G = 1
	if ae == 0 {
		E = G
		g = f
		goto c
	}
	af = l0 + 48
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ce == 4 {
		goto v
	}
	a1 = 1
	cg = Fn9553(m, af, d+8, a1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cg != 0 {
		goto q
	}
	b5 = 9
	b6 = af
	b7 = a1
w:
	b8 = b5
	b9 = b6
	ca = b7
	cb = 0
x:
	Fn9530(m, b8, ca, 0, cb, b9)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
e:
	m.G0 = d + 16
	return
u:
	Fn9529(m, 0, 2)
	a = m.M
	cd = m.ExcPending
	if cd == 0 {
		b5 = 1
		b6 = f
		b7 = f
		goto w
	}
b:
	return
c:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ck != 4096 {
		goto r
	}
	if E == 0 {
		goto r
	}
	Fn9538(m, 2, 9008921, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto e
q:
	if ae != 2 {
		E = G
		g = f
		goto c
	}
	ag = l0 - -64
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a2 != 6 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a5 == 0 {
		E = G
		g = f
		goto c
	}
	ah = a5
z:
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	E = base.B2i32(cj != 2)
	g = ah + 16
	goto c
v:
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cf
	goto q
y:
	if a2 == 1 {
		E = G
		g = f
		goto c
	}
	a3 = 2
	a4 = Fn9547(m, ag, a3)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if a4 != 0 {
		ah = a4
		goto z
	}
	b8 = 9
	b9 = ag
	ca = a3
	cb = 5
	goto x
r:
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a6 == 0 {
		goto A
	}
	F = a6
B:
	cm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a7 = Fn11261(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	Fn11270(m, a7)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cq <= 0 {
		goto e
	}
	e = cn
	a8 = 0
C:
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch c - 4095 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if c&1 != 0 {
		goto F
	}
G:
	if c&2 != 0 {
		goto H
	}
I:
	if c&4 != 0 {
		goto J
	}
K:
	if c&8 != 0 {
		goto L
	}
M:
	if c&16 != 0 {
		goto N
	}
O:
	if c&32 != 0 {
		goto P
	}
Q:
	if c&64 != 0 {
		goto R
	}
S:
	if c&128 != 0 {
		goto T
	}
U:
	if c&256 != 0 {
		goto V
	}
W:
	if c&512 != 0 {
		goto X
	}
Y:
	if c&1024 == 0 {
		goto d
	}
	bY = 9127308
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bZ != 0 {
		goto Z
	}
	b2 = bY
aa:
	ac = b2
	ad = 0
f:
	dp = Fn27873(m, ad)
	a = m.M
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dr = Fn27873(m, dq)
	a = m.M
	if dp-dr != 0 {
		goto d
	}
a:
	ds = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b3 = 4
	dt = *(*int32)(unsafe.Add(a, uint32(e+b3)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ds+dt+b3))))
	if du != 1 {
		goto d
	}
	a0 = b
s:
	Fn9597(m, l1, a0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
d:
	b4 = a8 + 1
	dw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b4 < dw {
		e = e + 8
		a8 = b4
		goto C
	}
	goto e
A:
	F = 9749860
	goto B
E:
	cs = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a9 = cs + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a9+5))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if cu != cv {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a9+6))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if cw != cx {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = cy
	goto s
D:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = cr
	goto s
F:
	ba = 9214170
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bb != 0 {
		goto ab
	}
	be = ba
ac:
	H = be
	I = 0
g:
	cB = Fn27873(m, I)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	cD = Fn27873(m, cC)
	a = m.M
	if cB-cD == 0 {
		goto a
	}
	goto G
ab:
	ai = b + 1
	h = ba
	aj = 6
	i = bb
ad:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 0 {
		H = h
		I = i
		goto g
	}
	if aj == 0 {
		H = h
		I = i
		goto g
	}
	if i != ak {
		goto ae
	}
af:
	al = 1
	bc = h + al
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bd != 0 {
		ai = ai + al
		h = bc
		aj = aj - al
		i = bd
		goto ad
	}
	be = bc
	goto ac
ae:
	cz = Fn27873(m, i)
	a = m.M
	cA = Fn27873(m, ak)
	a = m.M
	if cz != cA {
		H = h
		I = i
		goto g
	}
	goto af
H:
	bf = 9214178
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bg != 0 {
		goto ag
	}
	bj = bf
ah:
	J = bj
	K = 0
h:
	cG = Fn27873(m, K)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cI = Fn27873(m, cH)
	a = m.M
	if cG-cI == 0 {
		goto a
	}
	goto I
ag:
	am = b + 1
	j = bf
	an = 7
	k = bg
ai:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ao == 0 {
		J = j
		K = k
		goto h
	}
	if an == 0 {
		J = j
		K = k
		goto h
	}
	if k != ao {
		goto aj
	}
ak:
	ap = 1
	bh = j + ap
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bi != 0 {
		am = am + ap
		j = bh
		an = an - ap
		k = bi
		goto ai
	}
	bj = bh
	goto ah
aj:
	cE = Fn27873(m, k)
	a = m.M
	cF = Fn27873(m, ao)
	a = m.M
	if cE != cF {
		J = j
		K = k
		goto h
	}
	goto ak
J:
	bk = 9214158
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bl != 0 {
		goto al
	}
	bo = bk
am:
	L = bo
	N = 0
i:
	cL = Fn27873(m, N)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cN = Fn27873(m, cM)
	a = m.M
	if cL-cN == 0 {
		goto a
	}
	goto K
al:
	aq = b + 1
	l = bk
	ar = 10
	n = bl
an:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if as == 0 {
		L = l
		N = n
		goto i
	}
	if ar == 0 {
		L = l
		N = n
		goto i
	}
	if n != as {
		goto ao
	}
ap:
	at = 1
	bm = l + at
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bn != 0 {
		aq = aq + at
		l = bm
		ar = ar - at
		n = bn
		goto an
	}
	bo = bm
	goto am
ao:
	cJ = Fn27873(m, n)
	a = m.M
	cK = Fn27873(m, as)
	a = m.M
	if cJ != cK {
		L = l
		N = n
		goto i
	}
	goto ap
L:
	bp = 9214124
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bq != 0 {
		goto aq
	}
	bt = bp
ar:
	O = bt
	P = 0
j:
	cQ = Fn27873(m, P)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cS = Fn27873(m, cR)
	a = m.M
	if cQ-cS == 0 {
		goto a
	}
	goto M
aq:
	au = b + 1
	o = bp
	av = 6
	p = bq
as:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw == 0 {
		O = o
		P = p
		goto j
	}
	if av == 0 {
		O = o
		P = p
		goto j
	}
	if p != aw {
		goto at
	}
au:
	ax = 1
	br = o + ax
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bs != 0 {
		au = au + ax
		o = br
		av = av - ax
		p = bs
		goto as
	}
	bt = br
	goto ar
at:
	cO = Fn27873(m, p)
	a = m.M
	cP = Fn27873(m, aw)
	a = m.M
	if cO != cP {
		O = o
		P = p
		goto j
	}
	goto au
N:
	bu = 9214141
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bv != 0 {
		goto av
	}
	by = bu
aw:
	Q = by
	R = 0
k:
	cV = Fn27873(m, R)
	a = m.M
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cX = Fn27873(m, cW)
	a = m.M
	if cV-cX == 0 {
		goto a
	}
	goto O
av:
	ay = b + 1
	q = bu
	az = 4
	r = bv
ax:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aA == 0 {
		Q = q
		R = r
		goto k
	}
	if az == 0 {
		Q = q
		R = r
		goto k
	}
	if r != aA {
		goto ay
	}
az:
	aB = 1
	bw = q + aB
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bx != 0 {
		ay = ay + aB
		q = bw
		az = az - aB
		r = bx
		goto ax
	}
	by = bw
	goto aw
ay:
	cT = Fn27873(m, r)
	a = m.M
	cU = Fn27873(m, aA)
	a = m.M
	if cT != cU {
		Q = q
		R = r
		goto k
	}
	goto az
P:
	bz = 9214114
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bA != 0 {
		goto aA
	}
	bD = bz
aB:
	S = bD
	T = 0
l:
	c0 = Fn27873(m, T)
	a = m.M
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	c2 = Fn27873(m, c1)
	a = m.M
	if c0-c2 == 0 {
		goto a
	}
	goto Q
aA:
	aC = b + 1
	s = bz
	aD = 8
	t = bA
aC:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aE == 0 {
		S = s
		T = t
		goto l
	}
	if aD == 0 {
		S = s
		T = t
		goto l
	}
	if t != aE {
		goto aD
	}
aE:
	aF = 1
	bB = s + aF
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bC != 0 {
		aC = aC + aF
		s = bB
		aD = aD - aF
		t = bC
		goto aC
	}
	bD = bB
	goto aB
aD:
	cY = Fn27873(m, t)
	a = m.M
	cZ = Fn27873(m, aE)
	a = m.M
	if cY != cZ {
		S = s
		T = t
		goto l
	}
	goto aE
R:
	bE = 9214147
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bF != 0 {
		goto aF
	}
	bI = bE
aG:
	U = bI
	V = 0
m:
	c5 = Fn27873(m, V)
	a = m.M
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	c7 = Fn27873(m, c6)
	a = m.M
	if c5-c7 == 0 {
		goto a
	}
	goto S
aF:
	aG = b + 1
	u = bE
	aH = 9
	v = bF
aH:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aI == 0 {
		U = u
		V = v
		goto m
	}
	if aH == 0 {
		U = u
		V = v
		goto m
	}
	if v != aI {
		goto aI
	}
aJ:
	aJ = 1
	bG = u + aJ
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bH != 0 {
		aG = aG + aJ
		u = bG
		aH = aH - aJ
		v = bH
		goto aH
	}
	bI = bG
	goto aG
aI:
	c3 = Fn27873(m, v)
	a = m.M
	c4 = Fn27873(m, aI)
	a = m.M
	if c3 != c4 {
		U = u
		V = v
		goto m
	}
	goto aJ
T:
	bJ = 9214081
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bK != 0 {
		goto aK
	}
	bN = bJ
aL:
	W = bN
	X = 0
n:
	da = Fn27873(m, X)
	a = m.M
	db = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	dc = Fn27873(m, db)
	a = m.M
	if da-dc == 0 {
		goto a
	}
	goto U
aK:
	aK = b + 1
	w = bJ
	aL = 6
	x = bK
aM:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aM == 0 {
		W = w
		X = x
		goto n
	}
	if aL == 0 {
		W = w
		X = x
		goto n
	}
	if x != aM {
		goto aN
	}
aO:
	aN = 1
	bL = w + aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bM != 0 {
		aK = aK + aN
		w = bL
		aL = aL - aN
		x = bM
		goto aM
	}
	bN = bL
	goto aL
aN:
	c8 = Fn27873(m, x)
	a = m.M
	c9 = Fn27873(m, aM)
	a = m.M
	if c8 != c9 {
		W = w
		X = x
		goto n
	}
	goto aO
V:
	bO = 9214044
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bP != 0 {
		goto aP
	}
	bS = bO
aQ:
	Y = bS
	Z = 0
o:
	df = Fn27873(m, Z)
	a = m.M
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dh = Fn27873(m, dg)
	a = m.M
	if df-dh == 0 {
		goto a
	}
	goto W
aP:
	aO = b + 1
	y = bO
	aP = 6
	z = bP
aR:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aQ == 0 {
		Y = y
		Z = z
		goto o
	}
	if aP == 0 {
		Y = y
		Z = z
		goto o
	}
	if z != aQ {
		goto aS
	}
aT:
	aR = 1
	bQ = y + aR
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bR != 0 {
		aO = aO + aR
		y = bQ
		aP = aP - aR
		z = bR
		goto aR
	}
	bS = bQ
	goto aQ
aS:
	dd = Fn27873(m, z)
	a = m.M
	de = Fn27873(m, aQ)
	a = m.M
	if dd != de {
		Y = y
		Z = z
		goto o
	}
	goto aT
X:
	bT = 9214132
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bU != 0 {
		goto aU
	}
	bX = bT
aV:
	aa = bX
	ab = 0
p:
	dk = Fn27873(m, ab)
	a = m.M
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	dm = Fn27873(m, dl)
	a = m.M
	if dk-dm == 0 {
		goto a
	}
	goto Y
aU:
	aS = b + 1
	A = bT
	aT = 7
	B = bU
aW:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aU == 0 {
		aa = A
		ab = B
		goto p
	}
	if aT == 0 {
		aa = A
		ab = B
		goto p
	}
	if B != aU {
		goto aX
	}
aY:
	aV = 1
	bV = A + aV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bW != 0 {
		aS = aS + aV
		A = bV
		aT = aT - aV
		B = bW
		goto aW
	}
	bX = bV
	goto aV
aX:
	di = Fn27873(m, B)
	a = m.M
	dj = Fn27873(m, aU)
	a = m.M
	if di != dj {
		aa = A
		ab = B
		goto p
	}
	goto aY
Z:
	aW = b + 1
	C = bY
	aX = 2
	D = bZ
aZ:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aY == 0 {
		ac = C
		ad = D
		goto f
	}
	if aX == 0 {
		ac = C
		ad = D
		goto f
	}
	if D != aY {
		goto a0
	}
t:
	aZ = 1
	b0 = C + aZ
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if b1 != 0 {
		aW = aW + aZ
		C = b0
		aX = aX - aZ
		D = b1
		goto aZ
	}
	b2 = b0
	goto aa
a0:
	dn = Fn27873(m, D)
	a = m.M
	do = Fn27873(m, aY)
	a = m.M
	if dn != do {
		ac = C
		ad = D
		goto f
	}
	goto t
	goto t
}
func Fn274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, N, af, k, ag, l, e, ah, ai, y, n, aj, O, ak, z, A int32
	var P, Q, R, o, S, p, T, al, am, B, C, an, ao, b, D, c int32
	var f, g, h, E, ap, aq, q, ar, r, U, V, as, at, s, t, F int32
	var u, v, W, X, Y, Z, w, x, aa, ab, d, au, av, G, aw, ax int32
	var ay, az, aA, aB, H, aC, I, aD, aE, aF, aG, ac int32
	var i, j, J, K, L, ad int64
	_, _ = an, aA
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 1 {
		goto g
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto h
	}
	G = e
i:
	if G == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn9530(m, 3, 1, ax+16, 0, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	return
g:
	N = 1
	Fn9529(m, N, N)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	k = 0
	Fn9530(m, 1, k, k, k, k)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return
	}
b:
	return
k:
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2147483648 <= uint64(ad) {
		goto l
	}
	H = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC & I
	aD = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE & I
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF & I
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b-H))))
	if aG != 0 {
		goto m
	}
	ac = 2
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	return
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if n == e {
		B = e
		C = y
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aj&1 != 0 {
		goto p
	}
	R = n
q:
	o = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(o == e)
	if o == e {
		p = S
		goto c
	}
	if o != 0 {
		R = o
		goto q
	}
	p = S
c:
	T = p
r:
	if T == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	B = al
	C = am
d:
	an = Fn9574(m, l1, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 16
	c = b - D
	f = C - D
	i = *(*int64)(unsafe.Add(a, uint32(f)))
	g = ai - D
	j = *(*int64)(unsafe.Add(a, uint32(g)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if h == E {
		goto t
	}
	if uint64(j) < uint64(i) {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint64(i) < uint64(j) {
		goto e
	}
	if uint32(t) < uint32(s) {
		Y = s
		Z = t
		goto f
	}
	if uint32(s) < uint32(t) {
		goto e
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(F)
	d = F
a:
	if d == 0 {
		goto k
	}
	Fn263(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	return
s:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	G = av
	goto i
o:
	B = 0
	C = y
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if O == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+288))
	z = ak
	A = O - 1
w:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = base.B2i32(P == e)
	if P == e {
		p = Q
		goto c
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto w
	}
	p = Q
	goto c
v:
	T = 0
	goto r
t:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = ap + aq
	ar = base.B2i32(999999999 < uint32(q))
	J = base.I64_extend_i32_u(ar) + (i + j)
	if 9223372035 < uint64(J) {
		d = 10
		goto a
	}
	if 999999999 < uint32(q) {
		goto x
	}
	r = q
y:
	if 999999999 < uint32(r) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto z
	}
	U = 0
A:
	if r != 0 {
		goto B
	}
	V = U
C:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(V)
	d = 0
	goto a
x:
	r = q - 1000000000
	goto y
z:
	U = h
	goto A
B:
	V = h
	goto C
f:
	w = Y - Z
	L = base.I64_extend_i32_s(w>>31) + (i - j)
	if 9223372035 < uint64(L) {
		d = 10
		goto a
	}
	if w < 0 {
		goto D
	}
	x = w
E:
	if 999999999 < uint32(x) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto F
	}
	aa = 0
G:
	if x != 0 {
		goto H
	}
	ab = aa
I:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ab)
	d = 0
	goto a
u:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = at
	Z = as
	goto f
e:
	u = t - s
	K = base.I64_extend_i32_s(u>>31) + (j - i)
	if 9223372035 < uint64(K) {
		d = 10
		goto a
	}
	if u < 0 {
		goto J
	}
	v = u
K:
	if 999999999 < uint32(v) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto L
	}
	W = 0
M:
	if v != 0 {
		goto N
	}
	X = W
O:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(X)
	d = 0
	goto a
J:
	v = u + 1000000000
	goto K
L:
	W = h
	goto M
N:
	X = h
	goto O
D:
	x = w + 1000000000
	goto E
F:
	aa = E
	goto G
H:
	ab = E
	goto I
j:
	Fn9530(m, 9, 1, 0, 18, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	return
l:
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = Fn9987(m, az, 9231871, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	return
m:
	ac = 3
	goto n
}
func Fn275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, L, ad, k, ae, l, e, af, ag, y, n, ah, N, ai, z, A int32
	var O, P, Q, o, R, p, S, aj, ak, B, C, al, am, b, D, c int32
	var g, h, f, an, ao, ap, q, aq, r, T, U, ar, as, s, t, E int32
	var u, v, V, W, X, Y, w, x, Z, at, d, au, av, F, aw, ax int32
	var ay, az, aA, aB, G, aC, H, aD, aE, aF, aG, aa int32
	var i, j, I, J, K, ab int64
	_, _ = al, aA
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 1 {
		goto g
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 8 {
		goto h
	}
	F = e
i:
	if F == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn9530(m, 3, 1, ax+16, 0, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	return
g:
	L = 1
	Fn9529(m, L, L)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	k = 0
	Fn9530(m, 1, k, k, k, k)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return
	}
b:
	return
k:
	ab = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2147483648 <= uint64(ab) {
		goto l
	}
	G = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC & H
	aD = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE & H
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF & H
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b-G))))
	if aG != 0 {
		goto m
	}
	aa = 2
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	return
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if n == e {
		B = e
		C = y
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ah&1 != 0 {
		goto p
	}
	Q = n
q:
	o = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(o == e)
	if o == e {
		p = R
		goto c
	}
	if o != 0 {
		Q = o
		goto q
	}
	p = R
c:
	S = p
r:
	if S == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	B = aj
	C = ak
d:
	al = Fn9574(m, l1, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 16
	c = b - D
	g = C - D
	i = *(*int64)(unsafe.Add(a, uint32(g)))
	h = ag - D
	j = *(*int64)(unsafe.Add(a, uint32(h)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if f != an {
		goto t
	}
	if uint64(j) < uint64(i) {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint64(i) < uint64(j) {
		goto e
	}
	if uint32(t) < uint32(s) {
		X = s
		Y = t
		goto f
	}
	if uint32(s) < uint32(t) {
		goto e
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(E)
	d = E
a:
	if d == 0 {
		goto k
	}
	Fn263(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	return
s:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	F = av
	goto i
o:
	B = 0
	C = y
	goto d
p:
	N = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if N == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+288))
	z = ai
	A = N - 1
w:
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	P = base.B2i32(O == e)
	if O == e {
		p = P
		goto c
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto w
	}
	p = P
	goto c
v:
	S = 0
	goto r
t:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = ao + ap
	aq = base.B2i32(999999999 < uint32(q))
	I = base.I64_extend_i32_u(aq) + (i + j)
	if 9223372035 < uint64(I) {
		d = 10
		goto a
	}
	if 999999999 < uint32(q) {
		goto x
	}
	r = q
y:
	if 999999999 < uint32(r) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto z
	}
	T = 0
A:
	if r != 0 {
		goto B
	}
	U = T
C:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(U)
	d = 0
	goto a
x:
	r = q - 1000000000
	goto y
z:
	T = f
	goto A
B:
	U = f
	goto C
f:
	w = X - Y
	K = base.I64_extend_i32_s(w>>31) + (i - j)
	if 9223372035 < uint64(K) {
		d = 10
		goto a
	}
	if w < 0 {
		goto D
	}
	x = w
E:
	if 999999999 < uint32(x) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	Z = 0
	at = (base.B2i32(x != Z) | base.B2i32(K != 0)) & (f ^ 1)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(at)
	d = Z
	goto a
u:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = as
	Y = ar
	goto f
e:
	u = t - s
	J = base.I64_extend_i32_s(u>>31) + (j - i)
	if 9223372035 < uint64(J) {
		d = 10
		goto a
	}
	if u < 0 {
		goto F
	}
	v = u
G:
	if 999999999 < uint32(v) {
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto H
	}
	V = 0
I:
	if v != 0 {
		goto J
	}
	W = V
K:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(W)
	d = 0
	goto a
F:
	v = u + 1000000000
	goto G
H:
	V = f
	goto I
J:
	W = f
	goto K
D:
	x = w + 1000000000
	goto E
j:
	Fn9530(m, 9, 1, 0, 18, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	return
l:
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = Fn9987(m, az, 9231871, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	return
m:
	aa = 3
	goto n
}
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var n, D, b, E, F, G, f, H, I, J, K, L, N, O, c, P int32
	var Q, p, R, S, q, T, U, o, V, r, W, s, d, k, t, X int32
	var Y, Z, u, l, v, w, x, aa, ab, y, ac, g, i, ad, ae, h int32
	var af, ag, ah, ai, aj, ak, al, e, am, an, z, ao, ap, aq, ar, as int32
	var at, A, au, av, aw, B, ax, C, j, ay, az, aA, aB, aC int32
	_, _ = ao, aq
	n = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if l1 != 0 {
		goto g
	}
	if l3 == 0 {
		goto g
	}
	Fn9537(m, 1, 8682314, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
g:
	if l6 != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	o = Fn11264(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	r = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if r == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	s = r
	d = W
	k = n
	t = n
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if X&4 != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = k
	l = Y
	v = Z
	w = d + 24
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == 6 {
		goto m
	}
	y = Fn11655(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = y
	i = y
n:
	if l2 != 0 {
		goto o
	}
	ak = Fn664(m, l1, l4, l3, i, l7, b+28)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = ak
p:
	if e == 0 {
		goto b
	}
	if l9 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an&64 != 0 {
		goto s
	}
	z = 262
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if l != 0 {
		goto u
	}
	aq = Fn11307(m, o, v, b+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	if g == 0 {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&64 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	B = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto e
	}
	Fn9443(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	C = s - 1
	if C != 0 {
		s = C
		d = w
		k = u
		t = l
		goto j
	}
d:
	if l8 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l8)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ay != 0 {
		goto v
	}
	Fn11806(m, j+8)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4
		aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
		goto c
	}
a:
	return
i:
	if l2 != 0 {
		goto w
	}
	N = Fn664(m, l1, l4, l3, l6, l7, b+28)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
x:
	if c == 0 {
		goto f
	}
	if l9 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q&64 != 0 {
		goto A
	}
	p = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
w:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if F != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	f = Fn645(m, l2, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I + 1
	J = Fn659(m, f, l6, l6+16, G, l4, l7, b+28)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L - 1
	c = J
	goto x
C:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	q = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto h
	}
	Fn9443(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
y:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P == 0 {
		goto C
	}
	goto z
A:
	p = 6
	goto B
k:
	u = k + 1
	l = t
	v = k
	w = d + 16
	goto l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 0
	i = ab
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h = Fn645(m, l2, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ag + 1
	ah = Fn659(m, h, i, i+16, ae, l4, l7, b+28)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aj - 1
	e = ah
	goto p
D:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if as&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	A = at - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	Fn9443(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(am) <= uint32(aa) {
		goto D
	}
	goto r
s:
	z = 6
	goto t
u:
	ao = Fn11292(m, o, l, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
v:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9640(m, j, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, n, I, J, o, K, L, N, O, g, P, d, Q, R int32
	var S, T, U, V, W, X, Y, c, e, Z, h, aa, ab, w, ac, ad int32
	var x, p, ae, i, q, y, af, ag, ah, ai, aj, ak, al, r, s, z int32
	var j, am, an, A, ao, k, ap, f, B, C, D, l, aq, ar, E, as int32
	var t, at int32
	var au, F, u, av, aw, v, ax, ay int64
	_, _, _, _, _ = N, S, X, af, ai
	G = m.G0
	b = G - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 6
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	I = Fn9565(m, H, 8532120, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	o = n - 72
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K == 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch P {
	case 0:
		c = g
		goto c
	default:
	case 8:
		goto i
	}
j:
	d = Fn8910(m, g, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	U = Fn8912(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = Fn10008(m, W, 0, 8567438, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = d
f:
	Fn9443(m, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
h:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = Fn9987(m, L, 8492634, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
c:
	e = n - 68
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = Fn20171(m, c, e, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if h != 0 {
		goto l
	}
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(al)
	r = n - 56
	F = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = F
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(s)+368)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+364)) = 363
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if z != 0 {
		goto m
	}
n:
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	if ao != 0 {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c == as {
		goto b
	}
	t = c
	goto f
i:
	au = *(*int64)(unsafe.Add(a, uint32(g)))
	if au == 4213524749284109626 {
		c = g
		goto c
	}
	goto j
k:
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = Fn9987(m, R, 8738630, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != 0 {
		goto q
	}
	switch h - 100 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if h == 516 {
		i = 9088135
		goto d
	}
	x = 8590136
	p = h & 255
	if 28 < uint32(p) {
		i = x
		goto d
	}
	if int32(1)<<(uint(p)%32)&21037060 != 0 {
		i = x
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[11])))
	i = ae
d:
	q = i
g:
	y = q
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	af = Fn10008(m, ab, 0, 8574182, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = Fn20156(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c != ak {
		t = c
		goto f
	}
	goto b
q:
	ac = Fn19995(m, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = ac
	goto t
s:
	q = 8839872
	goto g
r:
	q = 8839561
	goto g
m:
	j = z
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j)+152)))
	an = am&65532 | 2
	*(*uint16)(unsafe.Add(a, uint32(j)+152)) = uint16(an)
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if A != 0 {
		j = A
		goto u
	}
	goto n
o:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	ap = m.G0
	f = ap - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 4
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 8
	u = *(*int64)(unsafe.Add(a, uint32(k)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < B {
		goto v
	}
	if B != 0 {
		goto e
	}
	aw = *(*int64)(unsafe.Add(a, _consts[12]))
	v = u & (aw ^ -1)
w:
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = v
	if u == v {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if D == 0 {
		goto e
	}
	l = D
x:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l)+152)))
	ar = aq&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(l)+152)) = uint16(ar)
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if E != 0 {
		l = E
		goto x
	}
e:
	if C != 0 {
		goto y
	}
z:
	m.G0 = f + 16
	goto p
v:
	av = *(*int64)(unsafe.Add(a, _consts[12]))
	v = av | u
	goto w
y:
	ax = *(*int64)(unsafe.Add(a, _consts[12]))
	ay = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(C))) = base.B2i32(ax&ay != 0)
	goto z
}
func Fn850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, T, b, p, U, d, V, W, q, r, X, e, f, Y, Z, s int32
	var t, aa, g, h, ab, ac, u, v, ad, i, w, j, x, y, z, ae int32
	var af, A, ag, B, ah, k, C, l, ai, D, aj, E, ak, al, am, F int32
	var an, G, ao, ap, aq, H, ar, I, as, at, au, av, aw, ax, J, ay int32
	var az, aA, aB, aC, aD, K, aE, aF, aG, aH, aI, aJ, aK, aL, aM, n int32
	var o, L, N, O, P, Q, R, S, aN int32
	_ = aE
	c = 0
	T = m.G0
	b = T - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-5) <= 4294967293 {
		goto h
	}
	d = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto i
	}
	q = 1
	r = Fn9547(m, d, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if r == 0 {
		n = d
		o = q
		goto c
	}
	e = r
j:
	f = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 6 {
		goto k
	}
	s = 2
	t = Fn9547(m, f, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t == 0 {
		n = f
		o = s
		goto c
	}
	g = t
l:
	h = l0 + 80
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ab == 6 {
		goto m
	}
	u = 3
	v = Fn9547(m, h, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if v == 0 {
		n = h
		o = u
		goto c
	}
	i = v
n:
	w = 25533812
	if p == 3 {
		k = w
		goto d
	}
	j = l0 + 96
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if x != 4 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = A
	B = A
p:
	if 0 <= B {
		k = b + 300
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 4, 8959838, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = b + 304
	return
f:
	Fn9530(m, S, Q, 0, R, P)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
h:
	Fn9529(m, 3, 4)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		P = c
		Q = c
		R = 0
		S = 1
		goto f
	}
a:
	return
g:
	P = L
	Q = N
	R = O
	S = 9
	goto f
c:
	L = n
	N = o
	O = 4
	goto g
i:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	e = W
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ac
	goto n
d:
	*(*int32)(unsafe.Add(a, _consts[13])) = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b+284))) = l
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ai + 1
	D = e + 16
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = 0
	ak = Fn910(m, b+296, D, D+aj, E, E, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto q
	}
	F = g + 16
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = 0
	ao = Fn910(m, b+292, F, F+an, G, G, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto r
	}
	H = i + 16
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = 0
	as = Fn910(m, b+288, H, H+ar, I, I, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+288))
	J = Fn903(m, av, aw, ax, b+284, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if J != 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aH = Fn901(m, aG, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
b:
	Fn895(m, b+296)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn895(m, b+292)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn895(m, b+288)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn895(m, b+284)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[13])) = 0
	goto e
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+300))
	B = ag
	goto p
o:
	y = 1
	if x == y {
		goto v
	}
	z = 4
	ae = Fn9553(m, j, b+300, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto u
	}
	L = j
	N = z
	O = y
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	k = w
	goto d
q:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	Fn9538(m, 2, 8923640, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
s:
	Fn9538(m, 3, 8923640, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
t:
	switch J - 2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
	Fn9538(m, 1, 8450734, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
z:
	aD = *(*int32)(unsafe.Add(a, _consts[15]))
	K = 0
	aE = Fn10008(m, aD, K, 8633448, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
y:
	Fn9538(m, 3, 8450734, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
x:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
w:
	Fn9538(m, 2, 8450734, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, b, Y, Z, aa, o, ab, ac, ad, ae, af, w, ag, x, y int32
	var ah, ai, aj, z, ak, A, B, C, al, c, am, an, ao, ap, D, aq int32
	var ar, as, E, F, at, au, h, i, p, j, G, av, aw, H, I, q int32
	var f, r, g, J, s, K, L, k, l, N, O, ax, t, ay, az, P int32
	var aA, Q, aB, aC, aD, aE, R, aF, S, aG, aH, u, aI, T, U, e int32
	var aJ, aK, aL, V, v, W, X, aM int32
	_ = aq
	n = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -8
	Z = Fn9565(m, Y, 9289110, d+-48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto k
	}
	if o < 0 {
		goto l
	}
	if l2 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ae = Fn28030(m, ad, 9211289)
	a = m.M
	if ae == 0 {
		goto f
	}
	Fn9538(m, 1, 8541939, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
k:
	Fn9543(m, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Fn9538(m, 1, 8751287, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w&-13199872 != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x != 0 {
		goto n
	}
	A = o
	B = w
	C = n
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = Fn1160(m, 0, l2, al, A, B, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 4294967294 <= uint32(c-1) {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if as == 0 {
		goto q
	}
r:
	if l2 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if h == 0 {
		goto c
	}
	i = 0
s:
	p = i + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((j-48)&255) < 10 {
		goto g
	}
	if uint32((j&223-65)&255) < 26 {
		goto g
	}
	G = j - 43
	if 3 < uint32(G) {
		goto h
	}
	if G == 1 {
		goto h
	}
g:
	i = i + 1
	goto s
m:
	Fn9538(m, 2, 9246511, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	y = Fn12247(m, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if y != 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
		z = aj | 2097152
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
		ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
		A = ak
		B = z
		C = y
		goto o
	}
	Fn9538(m, 3, 8762934, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
t:
	Fn1206(m, 11, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
p:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	if an != 0 {
		goto b
	}
	if c == -1 {
		goto u
	}
	if l2 == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	D = 0
	aq = Fn10008(m, D, D, 9265817, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
u:
	Fn1205(m, 12, 8923457, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E != 0 {
		goto v
	}
	F = 9165880
w:
	at = Fn12689(m, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = at
	goto r
v:
	F = E
	goto w
c:
	aE = *(*int32)(unsafe.Add(a, _consts[16]))
	R = Fn1545(m, l1, aE, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aG = 2
	*(*uint8)(unsafe.Add(a, uint32(S)+24)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 9928960
	aH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = Fn1571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if u != 0 {
		goto x
	}
	T = 0
y:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = u
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 0 {
		goto b
	}
	e = U
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aJ != 1 {
		goto j
	}
	Fn1355(m, T, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aL != 1 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if V != 0 {
		e = V
		goto i
	}
j:
	v = e
z:
	W = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if W != 0 {
		e = W
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if X != 0 {
		v = X
		goto z
	}
	goto b
A:
	if i == 0 {
		goto d
	}
	if j != 58 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if av != 47 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if aw == 47 {
		goto c
	}
d:
	H = 9214212
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I == 0 {
		goto B
	}
	q = h + 1
	f = H
	r = 5
	g = I
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g != J {
		k = f
		l = g
		goto e
	}
	if J == 0 {
		k = f
		l = g
		goto e
	}
	if r == 0 {
		k = f
		l = g
		goto e
	}
	s = 1
	K = f + s
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if L != 0 {
		q = q + s
		f = K
		r = r - s
		g = L
		goto C
	}
	k = K
	l = 0
e:
	N = k
	O = l
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O-ax == 0 {
		goto c
	}
	t = Fn12689(m, 9215624)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+72))
	P = Fn12703(m, t, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[17]))
	if P != 0 {
		goto E
	}
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
h:
	goto A
B:
	N = H
	O = 0
	goto D
E:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.T0[Q].(func(*base.Module, int32))(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = P
	goto c
x:
	T = u + 8
	goto y
}
func Fn1669(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, C, n, D, N, at, au, O, av, o, P, i, Q, aw, p, E int32
	var F, R, ax, ay, S, az, f, T, U, aA, V, aB, aC, aD, aE, aF int32
	var aG, w, d, aH, aI, aJ, aK, aL, aM, aN, aO, aP, W, X, aQ, Y int32
	var aR, j, k, aS, aT, aU, aV, aW, aX, aY, aZ, x, Z, a0, aa, a1 int32
	var a2, a3, a4, a5, a6, c, a7, G, y, q, H, ab, a8, a9, ac, ba int32
	var r, ad, bb, bc, l, ae, bd, s, I, J, af, be, bf, ag, bg, g int32
	var ah, ai, z, e, bh, bi, bj, bk, bl, bm, bn, bo, bp, aj, ak, bq int32
	var al, br, bs, h, bt, K, A, t, L, am, bu, bv, an, bw, u, ao int32
	var bx, by, B, ap, aq, ar, as, b int32
	v = 0
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == v {
		o = v
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if C == D {
		goto m
	}
	if D&1 != 0 {
		goto n
	}
	N = D
o:
	if N != 0 {
		o = v
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = Fn12692(m, at, C)
	a = m.M
	if au == 0 {
		o = v
		goto g
	}
	O = 1
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != 0 {
		o = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	o = O
g:
	P = o
p:
	if P == 0 {
		goto q
	}
	i = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q == i {
		f = i
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aw != 13 {
		f = i
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		f = i
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = *(*int32)(unsafe.Add(a, _consts[18]))
	if E == F {
		goto r
	}
	if E&1 != 0 {
		goto s
	}
	R = E
t:
	if R != 0 {
		f = i
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ay = Fn12692(m, ax, F)
	a = m.M
	if ay == 0 {
		f = i
		goto e
	}
	S = 1
	az = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if az != 0 {
		f = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = F
	f = S
e:
	T = f
u:
	if T != 0 {
		goto v
	}
	X = Fn12549(m, l0, 8929587)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto l
	}
	if X == 0 {
		goto h
	}
	Y = X
w:
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	if aR != 0 {
		goto h
	}
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = Fn28015(m, k, 8643352)
	a = m.M
	if aS == 0 {
		b = j
		goto a
	}
	aT = Fn28015(m, k, 8437056)
	a = m.M
	if aT == 0 {
		b = j
		goto a
	}
	aU = Fn28015(m, k, 8489703)
	a = m.M
	if aU == 0 {
		b = j
		goto a
	}
	aV = Fn28015(m, k, 9005173)
	a = m.M
	if aV == 0 {
		b = j
		goto a
	}
	aW = Fn28015(m, k, 8624582)
	a = m.M
	if aW == 0 {
		b = j
		goto a
	}
	aX = Fn28015(m, k, 8481264)
	a = m.M
	if aX == 0 {
		b = j
		goto a
	}
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = Fn28015(m, aY, 8481264)
	a = m.M
	if aZ != 0 {
		goto x
	}
	x = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Z == x {
		b = x
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	c = Z
y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a7 != 1 {
		b = x
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[18]))
	y = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q == y {
		r = y
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if G == H {
		goto z
	}
	if H&1 != 0 {
		goto A
	}
	ab = H
B:
	if ab != 0 {
		r = y
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a9 = Fn12692(m, a8, G)
	a = m.M
	if a9 == 0 {
		r = y
		goto i
	}
	ac = 1
	ba = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ba != 0 {
		r = ac
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	r = ac
i:
	ad = r
C:
	if ad == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = Fn28015(m, bb, 8481264)
	a = m.M
	if bc != 0 {
		goto d
	}
	l = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ae == l {
		g = l
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bd != 13 {
		g = l
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s == 0 {
		g = l
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+16))
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	if I == J {
		goto D
	}
	if I&1 != 0 {
		goto E
	}
	af = I
F:
	if af != 0 {
		g = l
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bf = Fn12692(m, be, J)
	a = m.M
	if bf == 0 {
		g = l
		goto f
	}
	ag = 1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bg != 0 {
		g = ag
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = J
	g = ag
f:
	ah = g
G:
	if ah != 0 {
		goto H
	}
	ak = Fn12549(m, c, 8929587)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto l
	}
	if ak == 0 {
		goto d
	}
	al = ak
I:
	br = *(*int32)(unsafe.Add(a, uint32(al)+36))
	if br != 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = bs
J:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt != 1 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, _consts[18]))
	A = 0
	t = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if t == A {
		u = A
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if K == L {
		goto K
	}
	if L&1 != 0 {
		goto L
	}
	am = L
M:
	if am != 0 {
		u = A
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bv = Fn12692(m, bu, K)
	a = m.M
	if bv == 0 {
		u = A
		goto j
	}
	an = 1
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bw != 0 {
		u = an
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = K
	u = an
j:
	ao = u
N:
	if ao == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	by = Fn28015(m, bx, 8884905)
	a = m.M
	if by != 0 {
		goto k
	}
	B = l0
O:
	ap = base.B2i32(B != h)
	if B == h {
		b = ap
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aq != 0 {
		B = aq
		goto O
	}
	b = ap
a:
	return b
m:
	P = 1
	goto p
n:
	N = 0
	goto o
q:
	return 0
r:
	T = 1
	goto u
s:
	R = 0
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if U == 0 {
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	w = U
P:
	d = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if aH != V {
		goto b
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if aI != aG {
		goto b
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if aJ != aF {
		goto b
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if aK != aE {
		goto b
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	if aL != aD {
		goto b
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	if aM != aC {
		goto b
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	if aN != aB {
		goto b
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	if aO != V {
		goto b
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	if aP == aA {
		Y = w
		goto w
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if W != 0 {
		w = W
		goto P
	}
	goto h
l:
	return 0
x:
	return 0
Q:
	b = x
	goto a
d:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as != 0 {
		c = as
		goto y
	}
	goto Q
z:
	ad = 1
	goto C
A:
	ab = 0
	goto B
D:
	ah = 1
	goto G
E:
	af = 0
	goto F
H:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ai == 0 {
		goto d
	}
	z = ai
R:
	e = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if bh != aa {
		goto c
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if bi != a6 {
		goto c
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if bj != a5 {
		goto c
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if bk != a4 {
		goto c
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	if bl != a3 {
		goto c
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	if bm != a2 {
		goto c
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	if bn != a1 {
		goto c
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	if bo != aa {
		goto c
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	if bp == a0 {
		al = z
		goto I
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if aj != 0 {
		z = aj
		goto R
	}
	goto d
k:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ar != 0 {
		h = ar
		goto J
	}
	goto d
K:
	ao = 1
	goto N
L:
	am = 0
	goto M
}
func Fn2190(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, o, p, d, q, e, r, s, t, D, u, E, F, G, f int32
	var v, H, I, g, J, K, w, x, j, y, h, z, k, L, i, l int32
	var N, O, n, A, B, P, Q, b, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD int64
	C = m.G0
	c = C - 16
	m.G0 = c
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	o = 118
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = int32(uint32(p)>>3) & 127
	if uint32(d) < uint32(o) {
		goto b
	}
	q = 246
c:
	e = q - d
	r = 3
	s = e << (uint(r) % 32)
	t = s + p
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = t
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = D + int32(uint32(e)>>29) + base.B2i32(uint32(t) < uint32(s))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	E = int32(uint32(u) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	G = F<<(uint(r)%32)&56 | u<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(G)
	f = 128 - d
	if uint32(f) <= uint32(e) {
		goto d
	}
	j = 0
	y = d
e:
	h = l1 + 40
	z = e - j
	if z != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = k + 80
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = L + base.B2i32(4294967215 < uint32(k))
	i = int32(uint32(k)>>3) & 127
	if 118 <= uint32(i) {
		goto h
	}
	n = 0
	A = i
i:
	B = 10 - n
	if B != 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 8
	R = int32(uint32(Q) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = int32(uint32(V) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = int32(uint32(aa) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = int32(uint32(af) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = int32(uint32(ak) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(al)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = int32(uint32(ap) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = int32(uint32(au) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aA = int32(uint32(az) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(aC)
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	return
b:
	q = o
	goto c
d:
	v = l1 + 40
	if f != 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[H].(func(*base.Module, int32, int32))(m, l1, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if uint32(d^255) < uint32(e) {
		goto n
	}
	x = f
o:
	j = x
	y = 0
	goto e
l:
	base.MemoryCopy(m, v+d, int32(20766160), f)
	goto m
a:
	return
n:
	g = f
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[J].(func(*base.Module, int32, int32))(m, l1, g+20766160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = g + 128
	if uint32(g+255) < uint32(e) {
		g = w
		goto p
	}
	x = w
	goto o
f:
	base.MemoryCopy(m, y+h, j+20766160, z)
	goto g
h:
	l = 128 - i
	if l != 0 {
		goto q
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[N].(func(*base.Module, int32, int32))(m, l1, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = l
	A = 0
	goto i
q:
	base.MemoryCopy(m, i+h, c+6, l)
	goto r
j:
	base.MemoryCopy(m, A+h, c+6+n, B)
	goto k
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var U, bK, bL, n, bM, bN, o, c, V, W, p, X, Y, Z, aa, ab int64
	var bO, bP, q, ac, bQ, bR, r, d, ad, ae, s, af, ag, ah, ai, aj int64
	var bS, bT, t, ak, bU, bV, u, e, al, am, v, an, ao, ap, aq, ar int64
	var bW, bX, w, as, bY, bZ, x, f, at, au, y, av, aw, ax, ay, az int64
	var b0, b1, z, aA, b2, b3, A, g, aB, aC, B, aD, aE, aF, aG, aH int64
	var b4, b5, C, aI, b6, b7, D, h, aJ, aK, E, aL, aM, aN, aO, aP int64
	var b8, b9, F, aQ, ca, cb, G, i, aR, aS, H, aT, aU, aV, aW, aX int64
	var cc, cd, I, aY, ce, cf, J, j, aZ, a0, K, a1, a2, a3, a4, a5 int64
	var cg, ch, L, a6, ci, cj, N, k, a7, a8, O, a9, ba, bb, bc, bd int64
	var ck, cl, cm, cn, co, cp, cq, cr, be, bf, cs, bg, bh, ct, cu, P int64
	var bi, cv, cw, Q, l, bj, bk, R, bl, bm, bn, bo, bp, cx, bq, br int64
	var bs, bt int64
	var cy, b, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, S, bG int32
	var T, bH, bI, bJ int32
	U = 0
	cy = m.G0
	b = cy - 160
	m.G0 = b
	bu = b + 144
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = bK ^ (bL - l3)
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	o = bM ^ (bN + l3)
	c = 32
	V = int64(uint64(o) >> (uint(c) % 64))
	W = int64(uint64(n) >> (uint(c) % 64))
	p = 4294967295
	X = o & p
	Y = n & p
	Z = X * Y
	aa = int64(uint64(Z)>>(uint(c)%64)) + X*W
	ab = Y*V + aa&p
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = n*U + U*o + V*W + int64(uint64(aa)>>(uint(c)%64)) + int64(uint64(ab)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(bu))) = Z&p | ab<<(uint(c)%64)
	bv = b + 128
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	q = bO ^ (bP - l3)
	ac = 0
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	r = bQ ^ (bR + l3)
	d = 32
	ad = int64(uint64(r) >> (uint(d) % 64))
	ae = int64(uint64(q) >> (uint(d) % 64))
	s = 4294967295
	af = r & s
	ag = q & s
	ah = af * ag
	ai = int64(uint64(ah)>>(uint(d)%64)) + af*ae
	aj = ag*ad + ai&s
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = q*ac + ac*r + ad*ae + int64(uint64(ai)>>(uint(d)%64)) + int64(uint64(aj)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(bv))) = ah&s | aj<<(uint(d)%64)
	bw = b + 112
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	t = bS ^ (bT - l3)
	ak = 0
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	u = bU ^ (bV + l3)
	e = 32
	al = int64(uint64(u) >> (uint(e) % 64))
	am = int64(uint64(t) >> (uint(e) % 64))
	v = 4294967295
	an = u & v
	ao = t & v
	ap = an * ao
	aq = int64(uint64(ap)>>(uint(e)%64)) + an*am
	ar = ao*al + aq&v
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = t*ak + ak*u + al*am + int64(uint64(aq)>>(uint(e)%64)) + int64(uint64(ar)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(bw))) = ap&v | ar<<(uint(e)%64)
	bx = b + 96
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	w = bW ^ (bX - l3)
	as = 0
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	x = bY ^ (bZ + l3)
	f = 32
	at = int64(uint64(x) >> (uint(f) % 64))
	au = int64(uint64(w) >> (uint(f) % 64))
	y = 4294967295
	av = x & y
	aw = w & y
	ax = av * aw
	ay = int64(uint64(ax)>>(uint(f)%64)) + av*au
	az = aw*at + ay&y
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = w*as + as*x + at*au + int64(uint64(ay)>>(uint(f)%64)) + int64(uint64(az)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = ax&y | az<<(uint(f)%64)
	by = b + 80
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	z = b0 ^ (b1 - l3)
	aA = 0
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	A = b2 ^ (b3 + l3)
	g = 32
	aB = int64(uint64(A) >> (uint(g) % 64))
	aC = int64(uint64(z) >> (uint(g) % 64))
	B = 4294967295
	aD = A & B
	aE = z & B
	aF = aD * aE
	aG = int64(uint64(aF)>>(uint(g)%64)) + aD*aC
	aH = aE*aB + aG&B
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = z*aA + aA*A + aB*aC + int64(uint64(aG)>>(uint(g)%64)) + int64(uint64(aH)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = aF&B | aH<<(uint(g)%64)
	bz = b - -64
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+88))
	C = b4 ^ (b5 - l3)
	aI = 0
	b6 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	D = b6 ^ (b7 + l3)
	h = 32
	aJ = int64(uint64(D) >> (uint(h) % 64))
	aK = int64(uint64(C) >> (uint(h) % 64))
	E = 4294967295
	aL = D & E
	aM = C & E
	aN = aL * aM
	aO = int64(uint64(aN)>>(uint(h)%64)) + aL*aK
	aP = aM*aJ + aO&E
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = C*aI + aI*D + aJ*aK + int64(uint64(aO)>>(uint(h)%64)) + int64(uint64(aP)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(bz))) = aN&E | aP<<(uint(h)%64)
	bA = b + 48
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+104))
	F = b8 ^ (b9 - l3)
	aQ = 0
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+96))
	G = ca ^ (cb + l3)
	i = 32
	aR = int64(uint64(G) >> (uint(i) % 64))
	aS = int64(uint64(F) >> (uint(i) % 64))
	H = 4294967295
	aT = G & H
	aU = F & H
	aV = aT * aU
	aW = int64(uint64(aV)>>(uint(i)%64)) + aT*aS
	aX = aU*aR + aW&H
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = F*aQ + aQ*G + aR*aS + int64(uint64(aW)>>(uint(i)%64)) + int64(uint64(aX)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = aV&H | aX<<(uint(i)%64)
	bB = b + 32
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+120))
	I = cc ^ (cd - l3)
	aY = 0
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+112))
	J = ce ^ (cf + l3)
	j = 32
	aZ = int64(uint64(J) >> (uint(j) % 64))
	a0 = int64(uint64(I) >> (uint(j) % 64))
	K = 4294967295
	a1 = J & K
	a2 = I & K
	a3 = a1 * a2
	a4 = int64(uint64(a3)>>(uint(j)%64)) + a1*a0
	a5 = a2*aZ + a4&K
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = I*aY + aY*J + aZ*a0 + int64(uint64(a4)>>(uint(j)%64)) + int64(uint64(a5)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = a3&K | a5<<(uint(j)%64)
	bC = 16
	bD = b + bC
	bE = l0 + l1
	cg = *(*int64)(unsafe.Add(a, uint32(bE-8)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+127))
	L = cg ^ (ch - l3)
	a6 = 0
	ci = *(*int64)(unsafe.Add(a, uint32(bE-bC)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+119))
	N = ci ^ (cj + l3)
	k = 32
	a7 = int64(uint64(N) >> (uint(k) % 64))
	a8 = int64(uint64(L) >> (uint(k) % 64))
	O = 4294967295
	a9 = N & O
	ba = L & O
	bb = a9 * ba
	bc = int64(uint64(bb)>>(uint(k)%64)) + a9*a8
	bd = ba*a7 + bc&O
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = L*a6 + a6*N + a7*a8 + int64(uint64(bc)>>(uint(k)%64)) + int64(uint64(bd)>>(uint(k)%64))
	*(*int64)(unsafe.Add(a, uint32(bD))) = bb&O | bd<<(uint(k)%64)
	ck = *(*int64)(unsafe.Add(a, uint32(b)+152))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	co = *(*int64)(unsafe.Add(a, uint32(b)+88))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+72))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	be = base.I64_extend_i32_u(l1)*-7046029288634856825 + (ck ^ n*o) + (cl ^ q*r) + (cm ^ t*u) + (cn ^ w*x) + (co ^ z*A) + (cp ^ C*D) + (cq ^ F*G) + (cr ^ I*J)
	bf = (int64(uint64(be)>>37) ^ be) * 1609587791953885689
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bg = cs ^ L*N
	bF = int32(uint32(l1) >> 4)
	if bF != 8 {
		S = l0 + 128
		bG = bF - 8
		T = l2 + 11
		bh = bg
		for {
			bH = 8
			ct = *(*int64)(unsafe.Add(a, uint32(S+bH)))
			cu = *(*int64)(unsafe.Add(a, uint32(T)))
			P = ct ^ (cu - l3)
			bi = 0
			cv = *(*int64)(unsafe.Add(a, uint32(S)))
			cw = *(*int64)(unsafe.Add(a, uint32(T-bH)))
			Q = cv ^ (cw + l3)
			l = 32
			bj = int64(uint64(Q) >> (uint(l) % 64))
			bk = int64(uint64(P) >> (uint(l) % 64))
			R = 4294967295
			bl = Q & R
			bm = P & R
			bn = bl * bm
			bo = int64(uint64(bn)>>(uint(l)%64)) + bl*bk
			bp = bm*bj + bo&R
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = P*bi + bi*Q + bj*bk + int64(uint64(bo)>>(uint(l)%64)) + int64(uint64(bp)>>(uint(l)%64))
			*(*int64)(unsafe.Add(a, uint32(b))) = bn&R | bp<<(uint(l)%64)
			cx = *(*int64)(unsafe.Add(a, uint32(b)+8))
			bq = cx ^ P*Q + bh
			bI = 16
			bJ = bG - 1
			if bJ != 0 {
				S = S + bI
				bG = bJ
				T = T + bI
				bh = bq
				continue
			}
			break
			break
		}
		br = bq
	} else {
		br = bg
	}
	m.G0 = b + 160
	bs = int64(uint64(bf)>>32) ^ bf + br
	bt = (int64(uint64(bs)>>37) ^ bs) * 1609587791953885689
	return int64(uint64(bt)>>32) ^ bt
}
func Fn2528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, aY, k, C, aZ, D, a0, a1, af, ag, a2, E, F, c, a3, a4 int32
	var ah, ai, a5, p, b, aj, G, a6, a7, ak, a8, a9, x, ba, al, am int32
	var bb, an, y, ao, bc, bd, ap, H, e, aq, q, h, ar, I, as, at int32
	var be, au, J, i, bf, bg, bh, av, K, L, aw, ax, bi, ay, bj, N int32
	var r, bk, O, P, Q, az, aA, aB, R, aC, S, aD, T, bl, d, aE int32
	var f, U, g, aF, aG, aH, l, V, z, bm, n, aI, bn, bo, aJ, bp int32
	var aK, W, X, Y, Z, aL, bq, aa, aM, ab, j, s, br, bs, aN, aO int32
	var bt, bu, aP, o, A, aQ, aR, ac, aS, aT, bv, aU, ad, ae, aV, bw int32
	var aW, aX, t, u, v, w, bx int32
	B = 0
	aY = m.G0
	k = aY - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-5) <= 4294967292 {
		goto s
	}
	D = l0 + 48
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a0 == 6 {
		goto t
	}
	af = 1
	ag = Fn9547(m, D, af)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ag == 0 {
		aW = D
		aX = af
		goto i
	}
	E = ag
u:
	F = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(E)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a3 == 6 {
		goto v
	}
	ah = 2
	ai = Fn9547(m, F, ah)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai == 0 {
		aW = F
		aX = ah
		goto i
	}
	p = ai
w:
	b = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aj = 9357320
	if C == 2 {
		H = aj
		goto f
	}
	G = l0 + 80
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a6 == 4 {
		goto x
	}
	ak = 3
	a8 = Fn9553(m, G, k+12, ak)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto j
	}
	t = G
	u = 0
	v = ak
	w = 9
e:
	Fn9530(m, w, v, 0, u, t)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
b:
	m.G0 = k + 16
	return
s:
	Fn9529(m, 2, 4)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		t = B
		u = 0
		v = B
		w = 1
		goto e
	}
a:
	return
i:
	t = aW
	u = 4
	v = aX
	w = 9
	goto e
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	E = a1
	goto u
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	p = a4
	goto w
f:
	e = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if e == -2147483648 {
		goto k
	}
	aq = 16
	q = E + aq
	h = p + aq
	if 0 <= e {
		goto y
	}
	if 0-e <= c {
		goto g
	}
k:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
j:
	if C != 4 {
		H = aj
		goto f
	}
	x = l0 + 96
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ba != 6 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an != 0 {
		y = an
		goto l
	}
	ap = 0
A:
	H = ap + 16
	goto f
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a7
	goto j
l:
	ao = 16
	bc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bd = Fn28022(m, y+ao)
	a = m.M
	if bc == bd {
		ap = y
		goto A
	}
	t = x
	u = ao
	v = 4
	w = 9
	goto e
z:
	al = 4
	am = Fn9547(m, x, al)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if am != 0 {
		y = am
		goto l
	}
	t = x
	u = 16
	v = al
	w = 9
	goto e
g:
	ae = 0
	aV = Fn2543(m, q, c, h, b, e, ae, ae, ae, H)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if 0 <= aV {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	aR = 0
	if b == aR {
		goto C
	}
	ac = aR
D:
	aS = h + ac
	aT = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	if aT < 0 {
		goto m
	}
	if aT == 13 {
		goto E
	}
F:
	aU = ac + 1
	if b != aU {
		ac = aU
		goto D
	}
	ad = b
n:
	if ad < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ - q
	goto b
h:
	if A == 0 {
		goto c
	}
	aQ = A
	goto o
G:
	av = c - e
	if uint32(av) < uint32(b) {
		goto c
	}
	K = q + c
	if base.B2i32(1023 < uint32(av))&base.B2i32(9 <= uint32(b)) == 0 {
		goto H
	}
	T = 0
	bl = m.G0
	d = bl - 1024
	m.G0 = d
	aE = b - 1
	if uint32(K-i) <= uint32(aE) {
		goto I
	}
	f = b + 1
	U = -1024
J:
	g = d + U
	*(*int32)(unsafe.Add(a, uint32(g+1052))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1048))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1044))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1040))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1036))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1032))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1028))) = f
	*(*int32)(unsafe.Add(a, uint32(g+1024))) = f
	aF = U + 32
	if aF != 0 {
		U = aF
		goto J
	}
	aG = 3
	aH = b & aG
	if uint32(aG) <= uint32(aE) {
		goto K
	}
	X = T
L:
	Y = b - X
	Z = h + X
	aL = aH
M:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*int32)(unsafe.Add(a, uint32(d+bq<<2))) = Y
	aa = 1
	aM = aL - aa
	if aM != 0 {
		Y = Y - aa
		Z = Z + aa
		aL = aM
		goto M
	}
N:
	ab = K - b
	if uint32(ab) < uint32(i) {
		goto O
	}
	j = i
P:
	s = 0
Q:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j+s))))
	if br != bs {
		goto R
	}
	aN = s + 1
	if b != aN {
		s = aN
		goto Q
	}
	o = j
d:
	m.G0 = d + 1024
	A = o
	goto h
S:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bh = Fn28008(m, i, bg, c-e)
	a = m.M
	A = bh
	goto h
y:
	if c < e {
		goto k
	}
	ar = 0
	if c == ar {
		goto T
	}
	I = ar
U:
	as = q + I
	at = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if at < 0 {
		goto p
	}
	if at == 13 {
		goto V
	}
W:
	au = I + 1
	if c != au {
		I = au
		goto U
	}
	J = c
q:
	if J < 0 {
		goto g
	}
	i = e + q
	switch b {
	case 0:
		A = i
		goto h
	case 1:
		goto S
	default:
		goto G
	}
T:
	J = c
	goto q
p:
	J = -1
	goto q
V:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(as+1))))
	if be == 10 {
		goto p
	}
	goto W
H:
	L = K - b
	if uint32(L) < uint32(i) {
		goto c
	}
	aw = b - 2
	ax = 1
	bi = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	ay = b - ax
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h+ay))))
	N = i
X:
	r = Fn28008(m, N, bi, L+ax-N)
	a = m.M
	if r == 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r+ay))))
	if bk == bj {
		goto Y
	}
Z:
	aD = r + 1
	if uint32(aD) <= uint32(L) {
		N = aD
		goto X
	}
	goto c
Y:
	O = 0
	if aw == O {
		S = O
		goto r
	}
	P = p + 17
	Q = r + 1
	az = aw
aa:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aA == aB {
		goto ab
	}
	S = aA - aB
r:
	if S == 0 {
		aQ = r
		goto o
	}
	goto Z
ab:
	R = 1
	aC = az - R
	if aC != 0 {
		P = P + R
		Q = Q + R
		az = aC
		goto aa
	}
	S = O
	goto r
I:
	o = T
	goto d
K:
	l = b
	V = T
ac:
	z = h + V
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	n = 2
	*(*int32)(unsafe.Add(a, uint32(d+bm<<(uint(n)%32)))) = l
	aI = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z+aI))))
	*(*int32)(unsafe.Add(a, uint32(d+bn<<(uint(n)%32)))) = l - aI
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z+n))))
	*(*int32)(unsafe.Add(a, uint32(d+bo<<(uint(n)%32)))) = l - n
	aJ = 3
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z+aJ))))
	*(*int32)(unsafe.Add(a, uint32(d+bp<<(uint(n)%32)))) = l - aJ
	aK = 4
	W = V + aK
	if b&-4 != W {
		l = l - aK
		V = W
		goto ac
	}
	if aH == 0 {
		goto N
	}
	X = W
	goto L
O:
	o = 0
	goto d
ad:
	o = aO
	goto d
R:
	if b == s {
		goto ae
	}
	aO = 0
	if j == ab {
		o = aO
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(j+b))))
	bu = *(*int32)(unsafe.Add(a, uint32(d+bt<<2)))
	aP = j + bu
	if uint32(aP) <= uint32(ab) {
		j = aP
		goto P
	}
	goto ad
ae:
	o = j
	goto d
C:
	ad = b
	goto n
m:
	ad = -1
	goto n
E:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aS+1))))
	if bv == 10 {
		goto m
	}
	goto F
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV
	goto b
}
func Fn2701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, ai, b, aj, D, E, ak, w, al, am, F, G, an, j, f, p int32
	var x, ao, H, I, ap, aq, J, K, L, N, O, P, Q, ar, as, y int32
	var R, at, S, k, q, g, T, au, U, V, av, W, z, aw, X, Y int32
	var Z, A, r, aa, ax, ab, c, e, ay, az, s, B, aA, h, n, aB int32
	var d, ac, aC, aD, aE, aF, aG, aH, ad, ae, aI, t, i, aJ, l, aK int32
	var C, aL, u, aM, af, ag, aN, ah, aO, aP, v, aQ, aR int32
	_ = aO
	o = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	Fn2376(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(D-3) <= 4294967293 {
		goto h
	}
	w = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 6 {
		goto i
	}
	F = 1
	G = Fn9547(m, w, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if G != 0 {
		j = G
		goto f
	}
	J = w
	K = F
	L = 4
j:
	N = 9
	O = J
	P = K
	Q = L
k:
	Fn9530(m, N, P, 0, Q, O)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
a:
	return
d:
	R = Fn2699(m, y, b+92)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = j + 16
	k = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	q = k & 255
	g = -1
	if 0 <= k {
		goto l
	}
	if p == 1 {
		c = g
		e = f
		goto b
	}
	if 4294967264 <= uint32(k) {
		goto m
	}
	if uint32(k) < 4294967234 {
		c = g
		e = f
		goto b
	}
	r = f
	aa = q & 31
n:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r+S))))
	ab = (ax ^ -128) & 255
	if 63 < uint32(ab) {
		c = g
		e = r
		goto b
	}
	c = aa<<6 | ab
	e = r + 1
b:
	if e != p {
		goto o
	}
	if uint32(c) < 1114112 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	Fn2377(m, 0, 8845878)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = as
	goto d
h:
	E = 1
	Fn9529(m, E, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	N = E
	O = o
	P = o
	Q = o
	goto k
f:
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D == f {
		y = 16
		goto d
	}
	x = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 4 {
		goto s
	}
	I = 2
	ap = Fn9553(m, x, b+12, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto r
	}
	J = x
	K = I
	L = 0
	goto j
i:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	j = am
	goto f
s:
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	y = H
	goto d
p:
	s = b + 16
	B = 0
	aA = m.G0
	h = aA - 80
	m.G0 = h
	n = b + 92
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if B < aB {
		v = B
		goto g
	}
	if s == 0 {
		goto t
	}
	d = h + 16
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	if s == ac {
		goto u
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
v:
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, R, c, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	ad = h + 12
	ae = 32
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if t < 0 {
		goto x
	}
	i = t >> 5
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aJ <= 0 {
		goto z
	}
	af = i
A:
	ag = af
B:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	ah = ag
C:
	aO = Fn26714(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	v = ah
g:
	m.G0 = h + 80
	if v == -1 {
		goto D
	}
	aQ = Fn2370(m, b+16, v, b+92)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	goto c
l:
	c = q
	e = f
	goto b
m:
	if uint32(k) <= 4294967279 {
		goto E
	}
	if 4294967284 < uint32(k) {
		c = g
		e = f
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	av = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(V)>>4))+uint32(_consts[28]))))
	W = q - 240
	if int32(uint32(av)>>(uint(W)%32))&1 == 0 {
		c = g
		e = f
		goto b
	}
	z = 2
	if p == z {
		c = g
		e = z
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	X = aw ^ -128
	if 63 < uint32(X&255) {
		c = g
		e = z
		goto b
	}
	Y = X
	Z = V&63 | W<<6
	A = 3
F:
	if p == A {
		goto q
	}
	r = A
	aa = Y&255 | Z<<6
	goto n
E:
	T = q & 15
	au = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[29]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if int32(uint32(au)>>(uint(int32(uint32(U)>>5))%32))&1 == 0 {
		c = g
		e = f
		goto b
	}
	Y = U & 63
	Z = T
	A = 2
	goto F
o:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	Fn2377(m, 0, 9221267)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	v = B
	goto g
u:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aC)
	goto v
w:
	ah = -1
	goto C
x:
	i = aI
	goto y
z:
	if t&1 != 0 {
		goto G
	}
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	if l != 0 {
		goto H
	}
G:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ag = i
	goto B
H:
	if i <= 0 {
		u = l
		goto e
	}
	if ae < i {
		u = l
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t&2 != 0 {
		goto I
	}
	C = aK
J:
	if C == l {
		u = l
		goto e
	}
	Fn26969(m, l, C, i)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	u = aL
e:
	aM = Fn26973(m, u, ae, i, n)
	a = m.M
	af = aM
	goto A
I:
	C = h + 22
	goto J
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
}
func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, cl, cm, a4, cn, a5, f, g, a6, eo, ep, co, cp, cq, af, ag int32
	var eq, er, es, cr, a7, cs, a8, h, i, a9, et, eu, ct, cu, cv, ah int32
	var ai, ev, ew, ex, cw, ba, cx, bb, j, k, bc, ey, ez, cy, cz, cA int32
	var aj, ak, eA, eB, eC, cB, bd, cC, be, l, n, bf, eD, eE, cD, cE int32
	var cF, al, am, eF, eG, eH, cG, bg, cH, bh, o, p, bi, eI, eJ, cI int32
	var cJ, cK, an, ao, eK, eL, eM, cL, bj, cM, bk, q, r, bl, eN, eO int32
	var cN, cO, cP, ap, aq, eP, eQ, eR, cQ, bm, cR, bn, s, t, bo, eS int32
	var eT, cS, cT, cU, ar, as, eU, eV, eW, cV, bp, cW, bq, u, v, br int32
	var eX, eY, cX, cY, cZ, at, au, eZ, e0, e1, c0, bs, c1, bt, w, x int32
	var bu, e2, e3, c2, c3, c4, av, aw, e4, e5, e6, c5, bv, c6, bw, y int32
	var z, bx, e7, e8, c7, c8, c9, ax, ay, e9, fa, fb, da, by, db, bz int32
	var A, B, bA, fc, fd, dc, dd, de, az, aA, fe, ff, fg, df, bB, dg int32
	var bC, C, D, bD, fh, fi, dh, di, dj, aB, aC, fj, fk, fl, dk, bE int32
	var dl, bF, E, F, bG, fm, fn, dm, dn, do, aD, aE, fo, fp, fq, dp int32
	var bH, dq, bI, G, H, bJ, fr, fs, dr, ds, dt, aF, aG, ft, fu, fv int32
	var du, bK, dv, bL, I, J, bM, fw, fx, dw, dx, dy, aH, aI, fy, fz int32
	var fA, dz, bN, dA, bO, K, L, bP, fB, fC, dB, dC, dD, aJ, aK, fD int32
	var fE, fF, dE, bQ, dF, bR, N, O, bS, fG, fH, dG, dH, dI, aL, aM int32
	var fI, fJ, fK, dJ, bT, dK, bU, P, Q, bV, fL, fM, dL, dM, dN, aN int32
	var aO, fN, fO, fP, dO, bW, dP, bX, R, S, bY, fQ, fR, dQ, dR, dS int32
	var aP, aQ, fS, fT, fU, dT, bZ, dU, b0, T, U, b1, fV, fW, dV, dW int32
	var dX, aR, aS, fX, fY, fZ, dY, b2, dZ, b3, V, W, b4, f0, f1, d0 int32
	var d1, d2, aT, aU, f2, f3, f4, d3, b5, d4, b6, X, Y, b7, f5, f6 int32
	var d5, d6, d7, aV, aW, f7, f8, f9, d8, b8, d9, b9, Z, aa, ca, ga int32
	var gb, ea, eb, ec, aX, aY, gc, gd, ge, ed, cb, ee, cc, ab, ac, cd int32
	var gf, gg, ef, eg, eh, aZ, a0, gh, gi, gj, a1, ce, cf, ei, cg, ch int32
	var ci, ej, cj, ad, ae, ck, gk, gl, ek, el, em, a2, a3, gm, gn, gp int32
	var en, gq, c, d, gr, e, gs int32
	var gt int64
	b = l1 + 16
	if b != 0 {
		goto ac
	}
ad:
	c = 0
a:
	d = c
b:
	if d != 0 {
		goto ae
	}
	e = -1
af:
	if e == -1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 2
	*(*int32)(unsafe.Add(a, _consts[31])) = 21955232
	*(*int32)(unsafe.Add(a, _consts[32])) = e
	if 23 < uint32(e) {
		goto B
	}
	if int32(base.Ui32(int32(16527361))>>(uint(e)%32))&1 == 0 {
		goto B
	}
	gs = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[33])))
	gt = *(*int64)(unsafe.Add(a, uint32(gs)+4))
	*(*int64)(unsafe.Add(a, _consts[31])) = gt
B:
	return 0
ac:
	cl = 22738924
	cm = *(*int32)(unsafe.Add(a, _consts[34]))
	a4 = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if cn == a4 {
		af = b
		ag = a4
		goto c
	}
	a5 = cm + 1
	f = b
	g = cn
ah:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a6 == 0 {
		goto ai
	}
	if g == a6 {
		goto C
	}
	eo = Fn27873(m, g)
	a = m.M
	ep = Fn27873(m, a6)
	a = m.M
	if eo == ep {
		goto C
	}
	af = f
	ag = g
c:
	eq = Fn27873(m, ag)
	a = m.M
	er = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	es = Fn27873(m, er)
	a = m.M
	if eq-es == 0 {
		c = cl
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[35]))
	a7 = 0
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if cs == a7 {
		ah = b
		ai = a7
		goto d
	}
	a8 = cr + 1
	h = b
	i = cs
aj:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a9 == 0 {
		goto ak
	}
	if i == a9 {
		goto D
	}
	et = Fn27873(m, i)
	a = m.M
	eu = Fn27873(m, a9)
	a = m.M
	if et == eu {
		goto D
	}
	ah = h
	ai = i
d:
	ev = Fn27873(m, ai)
	a = m.M
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ex = Fn27873(m, ew)
	a = m.M
	if ev-ex == 0 {
		d = 22738812
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, _consts[36]))
	ba = 0
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cx == ba {
		aj = b
		ak = ba
		goto e
	}
	bb = cw + 1
	j = b
	k = cx
al:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bc == 0 {
		goto am
	}
	if k == bc {
		goto E
	}
	ey = Fn27873(m, k)
	a = m.M
	ez = Fn27873(m, bc)
	a = m.M
	if ey == ez {
		goto E
	}
	aj = j
	ak = k
e:
	eA = Fn27873(m, ak)
	a = m.M
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	eC = Fn27873(m, eB)
	a = m.M
	if eA-eC == 0 {
		d = 22738840
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, _consts[37]))
	bd = 0
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if cC == bd {
		al = b
		am = bd
		goto f
	}
	be = cB + 1
	l = b
	n = cC
an:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bf == 0 {
		goto ao
	}
	if n == bf {
		goto F
	}
	eD = Fn27873(m, n)
	a = m.M
	eE = Fn27873(m, bf)
	a = m.M
	if eD == eE {
		goto F
	}
	al = l
	am = n
f:
	eF = Fn27873(m, am)
	a = m.M
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	eH = Fn27873(m, eG)
	a = m.M
	if eF-eH == 0 {
		d = 22738952
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, _consts[38]))
	bg = 0
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if cH == bg {
		an = b
		ao = bg
		goto g
	}
	bh = cG + 1
	o = b
	p = cH
ap:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bi == 0 {
		goto aq
	}
	if p == bi {
		goto G
	}
	eI = Fn27873(m, p)
	a = m.M
	eJ = Fn27873(m, bi)
	a = m.M
	if eI == eJ {
		goto G
	}
	an = o
	ao = p
g:
	eK = Fn27873(m, ao)
	a = m.M
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	eM = Fn27873(m, eL)
	a = m.M
	if eK-eM == 0 {
		d = 22738980
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, _consts[39]))
	bj = 0
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if cM == bj {
		ap = b
		aq = bj
		goto h
	}
	bk = cL + 1
	q = b
	r = cM
ar:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bl == 0 {
		goto as
	}
	if r == bl {
		goto H
	}
	eN = Fn27873(m, r)
	a = m.M
	eO = Fn27873(m, bl)
	a = m.M
	if eN == eO {
		goto H
	}
	ap = q
	aq = r
h:
	eP = Fn27873(m, aq)
	a = m.M
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	eR = Fn27873(m, eQ)
	a = m.M
	if eP-eR == 0 {
		d = 22738784
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[40]))
	bm = 0
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if cR == bm {
		ar = b
		as = bm
		goto i
	}
	bn = cQ + 1
	s = b
	t = cR
at:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bo == 0 {
		goto au
	}
	if t == bo {
		goto I
	}
	eS = Fn27873(m, t)
	a = m.M
	eT = Fn27873(m, bo)
	a = m.M
	if eS == eT {
		goto I
	}
	ar = s
	as = t
i:
	eU = Fn27873(m, as)
	a = m.M
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	eW = Fn27873(m, eV)
	a = m.M
	if eU-eW == 0 {
		d = 22738756
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, _consts[41]))
	bp = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if cW == bp {
		at = b
		au = bp
		goto j
	}
	bq = cV + 1
	u = b
	v = cW
av:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if br == 0 {
		goto aw
	}
	if v == br {
		goto J
	}
	eX = Fn27873(m, v)
	a = m.M
	eY = Fn27873(m, br)
	a = m.M
	if eX == eY {
		goto J
	}
	at = u
	au = v
j:
	eZ = Fn27873(m, au)
	a = m.M
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	e1 = Fn27873(m, e0)
	a = m.M
	if eZ-e1 == 0 {
		d = 22738896
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[42]))
	bs = 0
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if c1 == bs {
		av = b
		aw = bs
		goto k
	}
	bt = c0 + 1
	w = b
	x = c1
ax:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bu == 0 {
		goto ay
	}
	if x == bu {
		goto K
	}
	e2 = Fn27873(m, x)
	a = m.M
	e3 = Fn27873(m, bu)
	a = m.M
	if e2 == e3 {
		goto K
	}
	av = w
	aw = x
k:
	e4 = Fn27873(m, aw)
	a = m.M
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	e6 = Fn27873(m, e5)
	a = m.M
	if e4-e6 == 0 {
		d = 22739064
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[43]))
	bv = 0
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if c6 == bv {
		ax = b
		ay = bv
		goto l
	}
	bw = c5 + 1
	y = b
	z = c6
az:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bx == 0 {
		goto aA
	}
	if z == bx {
		goto L
	}
	e7 = Fn27873(m, z)
	a = m.M
	e8 = Fn27873(m, bx)
	a = m.M
	if e7 == e8 {
		goto L
	}
	ax = y
	ay = z
l:
	e9 = Fn27873(m, ay)
	a = m.M
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	fb = Fn27873(m, fa)
	a = m.M
	if e9-fb == 0 {
		d = 22739008
		goto b
	}
	da = *(*int32)(unsafe.Add(a, _consts[44]))
	by = 0
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if db == by {
		az = b
		aA = by
		goto m
	}
	bz = da + 1
	A = b
	B = db
aB:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bA == 0 {
		goto aC
	}
	if B == bA {
		goto M
	}
	fc = Fn27873(m, B)
	a = m.M
	fd = Fn27873(m, bA)
	a = m.M
	if fc == fd {
		goto M
	}
	az = A
	aA = B
m:
	fe = Fn27873(m, aA)
	a = m.M
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	fg = Fn27873(m, ff)
	a = m.M
	if fe-fg == 0 {
		d = 22739036
		goto b
	}
	df = *(*int32)(unsafe.Add(a, _consts[45]))
	bB = 0
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if dg == bB {
		aB = b
		aC = bB
		goto n
	}
	bC = df + 1
	C = b
	D = dg
aD:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bD == 0 {
		goto aE
	}
	if D == bD {
		goto N
	}
	fh = Fn27873(m, D)
	a = m.M
	fi = Fn27873(m, bD)
	a = m.M
	if fh == fi {
		goto N
	}
	aB = C
	aC = D
n:
	fj = Fn27873(m, aC)
	a = m.M
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	fl = Fn27873(m, fk)
	a = m.M
	if fj-fl == 0 {
		d = 22738868
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, _consts[46]))
	bE = 0
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if dl == bE {
		aD = b
		aE = bE
		goto o
	}
	bF = dk + 1
	E = b
	F = dl
aF:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bG == 0 {
		goto aG
	}
	if F == bG {
		goto O
	}
	fm = Fn27873(m, F)
	a = m.M
	fn = Fn27873(m, bG)
	a = m.M
	if fm == fn {
		goto O
	}
	aD = E
	aE = F
o:
	fo = Fn27873(m, aE)
	a = m.M
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	fq = Fn27873(m, fp)
	a = m.M
	if fo-fq == 0 {
		c = cl
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, _consts[47]))
	bH = 0
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if dq == bH {
		aF = b
		aG = bH
		goto p
	}
	bI = dp + 1
	G = b
	H = dq
aH:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bJ == 0 {
		goto aI
	}
	if H == bJ {
		goto P
	}
	fr = Fn27873(m, H)
	a = m.M
	fs = Fn27873(m, bJ)
	a = m.M
	if fr == fs {
		goto P
	}
	aF = G
	aG = H
p:
	ft = Fn27873(m, aG)
	a = m.M
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	fv = Fn27873(m, fu)
	a = m.M
	if ft-fv == 0 {
		c = 22738812
		goto a
	}
	du = *(*int32)(unsafe.Add(a, _consts[48]))
	bK = 0
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if dv == bK {
		aH = b
		aI = bK
		goto q
	}
	bL = du + 1
	I = b
	J = dv
aJ:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bM == 0 {
		goto aK
	}
	if J == bM {
		goto Q
	}
	fw = Fn27873(m, J)
	a = m.M
	fx = Fn27873(m, bM)
	a = m.M
	if fw == fx {
		goto Q
	}
	aH = I
	aI = J
q:
	fy = Fn27873(m, aI)
	a = m.M
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	fA = Fn27873(m, fz)
	a = m.M
	if fy-fA == 0 {
		c = 22738840
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, _consts[49]))
	bN = 0
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if dA == bN {
		aJ = b
		aK = bN
		goto r
	}
	bO = dz + 1
	K = b
	L = dA
aL:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bP == 0 {
		goto aM
	}
	if L == bP {
		goto R
	}
	fB = Fn27873(m, L)
	a = m.M
	fC = Fn27873(m, bP)
	a = m.M
	if fB == fC {
		goto R
	}
	aJ = K
	aK = L
r:
	fD = Fn27873(m, aK)
	a = m.M
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	fF = Fn27873(m, fE)
	a = m.M
	if fD-fF == 0 {
		c = 22738952
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[50]))
	bQ = 0
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if dF == bQ {
		aL = b
		aM = bQ
		goto s
	}
	bR = dE + 1
	N = b
	O = dF
aN:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bS == 0 {
		goto aO
	}
	if O == bS {
		goto S
	}
	fG = Fn27873(m, O)
	a = m.M
	fH = Fn27873(m, bS)
	a = m.M
	if fG == fH {
		goto S
	}
	aL = N
	aM = O
s:
	fI = Fn27873(m, aM)
	a = m.M
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	fK = Fn27873(m, fJ)
	a = m.M
	if fI-fK == 0 {
		c = 22738980
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[51]))
	bT = 0
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if dK == bT {
		aN = b
		aO = bT
		goto t
	}
	bU = dJ + 1
	P = b
	Q = dK
aP:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bV == 0 {
		goto aQ
	}
	if Q == bV {
		goto T
	}
	fL = Fn27873(m, Q)
	a = m.M
	fM = Fn27873(m, bV)
	a = m.M
	if fL == fM {
		goto T
	}
	aN = P
	aO = Q
t:
	fN = Fn27873(m, aO)
	a = m.M
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	fP = Fn27873(m, fO)
	a = m.M
	if fN-fP == 0 {
		c = 22738784
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, _consts[52]))
	bW = 0
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if dP == bW {
		aP = b
		aQ = bW
		goto u
	}
	bX = dO + 1
	R = b
	S = dP
aR:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bY == 0 {
		goto aS
	}
	if S == bY {
		goto U
	}
	fQ = Fn27873(m, S)
	a = m.M
	fR = Fn27873(m, bY)
	a = m.M
	if fQ == fR {
		goto U
	}
	aP = R
	aQ = S
u:
	fS = Fn27873(m, aQ)
	a = m.M
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	fU = Fn27873(m, fT)
	a = m.M
	if fS-fU == 0 {
		c = 22738756
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, _consts[53]))
	bZ = 0
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if dU == bZ {
		aR = b
		aS = bZ
		goto v
	}
	b0 = dT + 1
	T = b
	U = dU
aT:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b1 == 0 {
		goto aU
	}
	if U == b1 {
		goto V
	}
	fV = Fn27873(m, U)
	a = m.M
	fW = Fn27873(m, b1)
	a = m.M
	if fV == fW {
		goto V
	}
	aR = T
	aS = U
v:
	fX = Fn27873(m, aS)
	a = m.M
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	fZ = Fn27873(m, fY)
	a = m.M
	if fX-fZ == 0 {
		c = 22738896
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, _consts[54]))
	b2 = 0
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if dZ == b2 {
		aT = b
		aU = b2
		goto w
	}
	b3 = dY + 1
	V = b
	W = dZ
aV:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b4 == 0 {
		goto aW
	}
	if W == b4 {
		goto W
	}
	f0 = Fn27873(m, W)
	a = m.M
	f1 = Fn27873(m, b4)
	a = m.M
	if f0 == f1 {
		goto W
	}
	aT = V
	aU = W
w:
	f2 = Fn27873(m, aU)
	a = m.M
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	f4 = Fn27873(m, f3)
	a = m.M
	if f2-f4 == 0 {
		c = 22739064
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[55]))
	b5 = 0
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if d4 == b5 {
		aV = b
		aW = b5
		goto x
	}
	b6 = d3 + 1
	X = b
	Y = d4
aX:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if b7 == 0 {
		goto aY
	}
	if Y == b7 {
		goto X
	}
	f5 = Fn27873(m, Y)
	a = m.M
	f6 = Fn27873(m, b7)
	a = m.M
	if f5 == f6 {
		goto X
	}
	aV = X
	aW = Y
x:
	f7 = Fn27873(m, aW)
	a = m.M
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	f9 = Fn27873(m, f8)
	a = m.M
	if f7-f9 == 0 {
		c = 22739008
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[56]))
	b8 = 0
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if d9 == b8 {
		aX = b
		aY = b8
		goto y
	}
	b9 = d8 + 1
	Z = b
	aa = d9
aZ:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ca == 0 {
		goto a0
	}
	if aa == ca {
		goto Y
	}
	ga = Fn27873(m, aa)
	a = m.M
	gb = Fn27873(m, ca)
	a = m.M
	if ga == gb {
		goto Y
	}
	aX = Z
	aY = aa
y:
	gc = Fn27873(m, aY)
	a = m.M
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ge = Fn27873(m, gd)
	a = m.M
	if gc-ge == 0 {
		c = 22739036
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[57]))
	cb = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if ee == cb {
		aZ = b
		a0 = cb
		goto z
	}
	cc = ed + 1
	ab = b
	ac = ee
a1:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cd == 0 {
		goto a2
	}
	if ac == cd {
		goto Z
	}
	gf = Fn27873(m, ac)
	a = m.M
	gg = Fn27873(m, cd)
	a = m.M
	if gf == gg {
		goto Z
	}
	aZ = ab
	a0 = ac
z:
	gh = Fn27873(m, a0)
	a = m.M
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	gj = Fn27873(m, gi)
	a = m.M
	if gh-gj == 0 {
		c = 22738868
		goto a
	}
	a1 = 1
	ce = 22738924
a3:
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if cf == 0 {
		goto aa
	}
	ei = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ei == 0 {
		goto aa
	}
	cg = ei
	ch = cf + 4
a4:
	ci = 0
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if ej == ci {
		a2 = b
		a3 = ci
		goto A
	}
	cj = cg + 1
	ad = b
	ae = ej
a5:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ck == 0 {
		goto a6
	}
	if ae == ck {
		goto ab
	}
	gk = Fn27873(m, ae)
	a = m.M
	gl = Fn27873(m, ck)
	a = m.M
	if gk == gl {
		goto ab
	}
	a2 = ad
	a3 = ae
A:
	gm = Fn27873(m, a3)
	a = m.M
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	gp = Fn27873(m, gn)
	a = m.M
	if gm-gp == 0 {
		c = ce
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(ch)))
	if en != 0 {
		cg = en
		ch = ch + 4
		goto a4
	}
aa:
	gq = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[58])))
	if a1 != 12 {
		a1 = a1 + 1
		ce = gq
		goto a3
	}
	goto ad
a7:
	af = cp
	ag = a4
	goto c
ai:
	af = f
	ag = g
	goto c
C:
	co = 1
	cp = f + co
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cq != 0 {
		a5 = a5 + co
		f = cp
		g = cq
		goto ah
	}
	goto a7
a8:
	ah = cu
	ai = a7
	goto d
ak:
	ah = h
	ai = i
	goto d
D:
	ct = 1
	cu = h + ct
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cv != 0 {
		a8 = a8 + ct
		h = cu
		i = cv
		goto aj
	}
	goto a8
a9:
	aj = cz
	ak = ba
	goto e
am:
	aj = j
	ak = k
	goto e
E:
	cy = 1
	cz = j + cy
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cA != 0 {
		bb = bb + cy
		j = cz
		k = cA
		goto al
	}
	goto a9
ba:
	al = cE
	am = bd
	goto f
ao:
	al = l
	am = n
	goto f
F:
	cD = 1
	cE = l + cD
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if cF != 0 {
		be = be + cD
		l = cE
		n = cF
		goto an
	}
	goto ba
bb:
	an = cJ
	ao = bg
	goto g
aq:
	an = o
	ao = p
	goto g
G:
	cI = 1
	cJ = o + cI
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cK != 0 {
		bh = bh + cI
		o = cJ
		p = cK
		goto ap
	}
	goto bb
bc:
	ap = cO
	aq = bj
	goto h
as:
	ap = q
	aq = r
	goto h
H:
	cN = 1
	cO = q + cN
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if cP != 0 {
		bk = bk + cN
		q = cO
		r = cP
		goto ar
	}
	goto bc
bd:
	ar = cT
	as = bm
	goto i
au:
	ar = s
	as = t
	goto i
I:
	cS = 1
	cT = s + cS
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cU != 0 {
		bn = bn + cS
		s = cT
		t = cU
		goto at
	}
	goto bd
be:
	at = cY
	au = bp
	goto j
aw:
	at = u
	au = v
	goto j
J:
	cX = 1
	cY = u + cX
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if cZ != 0 {
		bq = bq + cX
		u = cY
		v = cZ
		goto av
	}
	goto be
bf:
	av = c3
	aw = bs
	goto k
ay:
	av = w
	aw = x
	goto k
K:
	c2 = 1
	c3 = w + c2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if c4 != 0 {
		bt = bt + c2
		w = c3
		x = c4
		goto ax
	}
	goto bf
bg:
	ax = c8
	ay = bv
	goto l
aA:
	ax = y
	ay = z
	goto l
L:
	c7 = 1
	c8 = y + c7
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if c9 != 0 {
		bw = bw + c7
		y = c8
		z = c9
		goto az
	}
	goto bg
bh:
	az = dd
	aA = by
	goto m
aC:
	az = A
	aA = B
	goto m
M:
	dc = 1
	dd = A + dc
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if de != 0 {
		bz = bz + dc
		A = dd
		B = de
		goto aB
	}
	goto bh
bi:
	aB = di
	aC = bB
	goto n
aE:
	aB = C
	aC = D
	goto n
N:
	dh = 1
	di = C + dh
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dj != 0 {
		bC = bC + dh
		C = di
		D = dj
		goto aD
	}
	goto bi
bj:
	aD = dn
	aE = bE
	goto o
aG:
	aD = E
	aE = F
	goto o
O:
	dm = 1
	dn = E + dm
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if do != 0 {
		bF = bF + dm
		E = dn
		F = do
		goto aF
	}
	goto bj
bk:
	aF = ds
	aG = bH
	goto p
aI:
	aF = G
	aG = H
	goto p
P:
	dr = 1
	ds = G + dr
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if dt != 0 {
		bI = bI + dr
		G = ds
		H = dt
		goto aH
	}
	goto bk
bl:
	aH = dx
	aI = bK
	goto q
aK:
	aH = I
	aI = J
	goto q
Q:
	dw = 1
	dx = I + dw
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dy != 0 {
		bL = bL + dw
		I = dx
		J = dy
		goto aJ
	}
	goto bl
bm:
	aJ = dC
	aK = bN
	goto r
aM:
	aJ = K
	aK = L
	goto r
R:
	dB = 1
	dC = K + dB
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if dD != 0 {
		bO = bO + dB
		K = dC
		L = dD
		goto aL
	}
	goto bm
bn:
	aL = dH
	aM = bQ
	goto s
aO:
	aL = N
	aM = O
	goto s
S:
	dG = 1
	dH = N + dG
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if dI != 0 {
		bR = bR + dG
		N = dH
		O = dI
		goto aN
	}
	goto bn
bo:
	aN = dM
	aO = bT
	goto t
aQ:
	aN = P
	aO = Q
	goto t
T:
	dL = 1
	dM = P + dL
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if dN != 0 {
		bU = bU + dL
		P = dM
		Q = dN
		goto aP
	}
	goto bo
bp:
	aP = dR
	aQ = bW
	goto u
aS:
	aP = R
	aQ = S
	goto u
U:
	dQ = 1
	dR = R + dQ
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if dS != 0 {
		bX = bX + dQ
		R = dR
		S = dS
		goto aR
	}
	goto bp
bq:
	aR = dW
	aS = bZ
	goto v
aU:
	aR = T
	aS = U
	goto v
V:
	dV = 1
	dW = T + dV
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if dX != 0 {
		b0 = b0 + dV
		T = dW
		U = dX
		goto aT
	}
	goto bq
br:
	aT = d1
	aU = b2
	goto w
aW:
	aT = V
	aU = W
	goto w
W:
	d0 = 1
	d1 = V + d0
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if d2 != 0 {
		b3 = b3 + d0
		V = d1
		W = d2
		goto aV
	}
	goto br
bs:
	aV = d6
	aW = b5
	goto x
aY:
	aV = X
	aW = Y
	goto x
X:
	d5 = 1
	d6 = X + d5
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if d7 != 0 {
		b6 = b6 + d5
		X = d6
		Y = d7
		goto aX
	}
	goto bs
bt:
	aX = eb
	aY = b8
	goto y
a0:
	aX = Z
	aY = aa
	goto y
Y:
	ea = 1
	eb = Z + ea
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ec != 0 {
		b9 = b9 + ea
		Z = eb
		aa = ec
		goto aZ
	}
	goto bt
bu:
	aZ = eg
	a0 = cb
	goto z
a2:
	aZ = ab
	a0 = ac
	goto z
Z:
	ef = 1
	eg = ab + ef
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if eh != 0 {
		cc = cc + ef
		ab = eg
		ac = eh
		goto a1
	}
	goto bu
bv:
	a2 = el
	a3 = ci
	goto A
a6:
	a2 = ad
	a3 = ae
	goto A
ab:
	ek = 1
	el = ad + ek
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if em != 0 {
		cj = cj + ek
		ad = el
		ae = em
		goto a5
	}
	goto bv
ae:
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	e = gr
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	return -1
}
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, L, r, s, N, O, P, i, Q, t, u, R, S, T, j int32
	var k, U, v, V, W, X, l, w, x, Y, e, y, Z, aa, f, z int32
	var ab, c, ac, A, ad, ae, af, n, ag, ah, ai, B, aj, ak, al, o int32
	var am, an, C, g, D, ao, ap, h, E, aq, d, ar, F, as, at, au int32
	var p, av, aw, ax, G, ay, az, aA, q, aB, aC, H, I, aD, aE, aF int32
	var aG, aH, aI, J int32
	var aJ, aK, aL, aM int64
	K = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	b = 25639280
	L = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[60])) = L
	r = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if r != 0 {
		goto i
	}
j:
	switch K&15 - 8 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0-72)))
	if e == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = aa
	z = y
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ab == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ac != 0 {
		goto n
	}
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if ai == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	aj = *(*int32)(unsafe.Add(a, _consts[61]))
	if B == aj {
		goto p
	}
	o = B
q:
	aK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(o))) = aK
	an = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = an + 16
d:
	C = z - 1
	if C != 0 {
		f = f + (Z<<1&8 ^ 24)
		z = C
		goto m
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+-64)))
	if g == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if D == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = ap
	E = D
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aq == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ar != 0 {
		goto s
	}
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ax == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[60]))
	ay = *(*int32)(unsafe.Add(a, _consts[61]))
	if G == ay {
		goto u
	}
	q = G
v:
	aM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(q))) = aM
	aC = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = aC + 16
f:
	H = E - 1
	if H != 0 {
		h = h + (ao<<1&8 ^ 24)
		E = H
		goto r
	}
e:
	I = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	aD = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aD - I) >> 4
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aE == 0 {
		goto w
	}
g:
	aH = Fn11544(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	J = aH
x:
	return J
i:
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	N = *(*int32)(unsafe.Add(a, _consts[61]))
	if s == N {
		goto y
	}
	i = s
z:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = Q + 16
	goto j
y:
	Fn11225(m, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[60]))
		i = P
		goto z
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = Y + 16
	goto b
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	if k == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if U&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	V = *(*int32)(unsafe.Add(a, _consts[61]))
	if v == V {
		goto A
	}
	l = v
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	w = l
	x = 775
	goto h
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	R = *(*int32)(unsafe.Add(a, _consts[61]))
	if u == R {
		goto C
	}
	j = u
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	w = j
	x = 776
	goto h
C:
	Fn11225(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	j = T
	goto D
A:
	Fn11225(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[60]))
	l = X
	goto B
n:
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	ad = *(*int32)(unsafe.Add(a, _consts[61]))
	if A == ad {
		goto E
	}
	n = A
F:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(n))) = aJ
	ah = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = ah + 16
	goto o
E:
	Fn11225(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	n = af
	goto F
p:
	Fn11225(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[60]))
	o = al
	goto q
s:
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	as = *(*int32)(unsafe.Add(a, _consts[61]))
	if F == as {
		goto G
	}
	p = F
H:
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(p))) = aL
	aw = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = aw + 16
	goto t
G:
	Fn11225(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	p = au
	goto H
u:
	Fn11225(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[60]))
	q = aA
	goto v
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if aG < 2 {
		J = 0
		goto x
	}
	goto g
	goto g
}
func Fn4621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, ae, b, f, af, g, ag, h, ah, A, B, ai, C, i, D, aj int32
	var ak, E, o, al, am, F, G, an, H, p, j, I, d, ao, k, ap int32
	var J, aq, q, r, K, L, N, l, O, n, P, ar, Q, R, as, at int32
	var au, s, t, av, aw, ax, ay, S, az, aA, T, U, aB, u, V, W int32
	var aC, aD, c, X, Y, e, aE, Z, aF, aa, aG, aH, aI, aJ, aK, aL int32
	var ab, ac, aM, aN, ad, v, aO, aP, w, x, y, aQ int32
	_, _ = aI, aM
	z = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967291 {
		goto n
	}
	h = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 6 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != 0 {
		i = C
		goto g
	}
	E = 0
p:
	if f == 1 {
		goto q
	}
	o = l0 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 6 {
		goto r
	}
	F = 2
	G = Fn9547(m, o, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if G != 0 {
		H = G
		goto h
	}
	w = o
	x = 4
	y = F
i:
	Fn9530(m, 9, y, 0, x, w)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
n:
	Fn9529(m, 1, 4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	return
g:
	D = 16
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = Fn28022(m, i+D)
	a = m.M
	if aj == ak {
		E = i
		goto p
	}
	w = h
	x = D
	y = 1
	goto i
o:
	A = 1
	B = Fn9547(m, h, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if B != 0 {
		i = B
		goto g
	}
	w = h
	x = 16
	y = A
	goto i
s:
	aa = 8
	aG = Fn9143(m, e, 0, b+aa, aa)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto t
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	aL = aK | 16
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(aL)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if ac != 0 {
		goto u
	}
v:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ad
	if ab == ad {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = ab
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < v {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	Z = 0
	Fn11878(m, Z, 8479709, Z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
k:
	Y = 0
	e = Fn9269(m, E+16, X, 8, Y, Y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	V = *(*int32)(unsafe.Add(a, _consts[62]))
	W = 0
	Fn8929(m, W, 8192, 8911708, W)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if V == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V-16)))
	c = aD
	X = u
	goto k
q:
	u = 8425811
	goto c
h:
	p = H + 16
	if uint32(f) < 3 {
		u = p
		goto c
	}
	j = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 8 {
		goto z
	}
	Q = I
A:
	if Q&255 == 1 {
		s = 0
		goto l
	}
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	if R == 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Fn9530(m, 4, 3, at+16, 0, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	H = am
	goto h
l:
	if f != 4 {
		goto d
	}
	t = l0 + 96
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if av == 4 {
		goto C
	}
	ax = Fn9553(m, t, b+12, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto d
	}
	S = 0
	Fn9530(m, 9, 4, S, S, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
e:
	s = j
	goto l
z:
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	if d == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if k == d {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ap&1 != 0 {
		goto D
	}
	N = k
E:
	l = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(l == d)
	if l == d {
		n = O
		goto f
	}
	if l != 0 {
		N = l
		goto E
	}
	n = O
f:
	P = n
F:
	if P != 0 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	Q = ar
	goto A
D:
	J = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if J == 0 {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+288))
	q = aq
	r = J - 1
H:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = base.B2i32(K == d)
	if K == d {
		n = L
		goto f
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto H
	}
	n = L
	goto f
G:
	P = 0
	goto F
B:
	Fn9530(m, 9, 3, 0, 19, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	if s == 0 {
		u = p
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(aA-16)))
	if T != 0 {
		c = T
		X = p
		goto k
	}
	U = 0
	Fn11878(m, U, 8916859, U)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
C:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	goto d
t:
	aI = Fn9235(m, e, 3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aM = Fn27955(m, ac)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	goto v
w:
	if v&3 == 0 {
		goto I
	}
	if c == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if aP == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = v
m:
	goto x
I:
	Fn9538(m, 4, 9116832, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, g, ae, B, af, h, ag, i, e, ah, ai, j, aj, C, ak, p int32
	var q, D, E, F, k, G, l, H, al, r, am, an, ao, s, ap, aq int32
	var ar, as, I, at, J, K, n, L, au, t, av, aw, u, N, d, v int32
	var ax, b, O, ay, az, aA, P, aB, w, aC, aD, Q, aE, aF, R, x int32
	var aG, c, y, aH, aI, aJ, S, aK, aL, z, aM, aN, T, aO, aP, U int32
	var o, V int32
	var f, A, W, X, Y, Z, aa, ab, ac int64
	ad = m.G0
	g = ad - 16
	m.G0 = g
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 2 {
		goto i
	}
	i = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto j
	}
	r = e
k:
	if r == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9530(m, 3, 1, an+16, 0, i)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	return
i:
	B = 2
	Fn9529(m, B, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = 0
	Fn9530(m, 1, h, h, h, h)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	return
c:
	s = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 4 {
		goto m
	}
	ar = Fn9553(m, s, g+12, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	I = 0
	Fn9530(m, 9, 2, I, I, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
j:
	if e == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if j == e {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aj&1 != 0 {
		goto n
	}
	F = j
o:
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(k == e)
	if k == e {
		l = G
		goto d
	}
	if k != 0 {
		F = k
		goto o
	}
	l = G
d:
	H = l
p:
	if H != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[64]))
	r = al
	goto k
n:
	C = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if C == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+288))
	p = ak
	q = C - 1
r:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(D == e)
	if D == e {
		l = E
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto r
	}
	l = E
	goto d
q:
	H = 0
	goto p
l:
	Fn9530(m, 9, 1, 0, 18, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = J - 8
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	if n == 0 {
		goto s
	}
	t = 0
	if n == t {
		u = t
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+256))
	if av == 1 {
		u = t
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+468))
	u = aw
g:
	N = *(*int32)(unsafe.Add(a, uint32(J-4)))
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 90300 <= u {
		goto t
	}
	aG = m.G0
	c = aG - 48
	m.G0 = c
	y = -1
	aH = Fn27203(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 0 {
		o = y
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+608))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	if S == 0 {
		goto u
	}
	if v < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ac = 4294967300
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ac
	z = Fn27176(m, d, S, c+12, c+8, c+16, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if z == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)+28))
	T = aN
x:
	Fn27143(m, z)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 1 {
		goto y
	}
	U = aP
z:
	o = U
e:
	m.G0 = c + 48
	V = o
A:
	if V == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
	goto f
s:
	L = 0
	Fn11878(m, L, 8916811, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
t:
	f = base.I64_extend_i32_s(v)
	ax = m.G0
	b = ax - 48
	m.G0 = b
	O = -1
	ay = Fn27203(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 0 {
		x = O
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+608))
	P = *(*int32)(unsafe.Add(a, uint32(aA)+40))
	if P == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967300
	A = 8
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = A
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f<<(uint(W)%64) | f&X<<(uint(Y)%64) | (f&Z<<(uint(aa)%64) | f&ab<<(uint(A)%64)) | (int64(uint64(f)>>(uint(A)%64))&ab | int64(uint64(f)>>(uint(aa)%64))&Z | (int64(uint64(f)>>(uint(Y)%64))&X | int64(uint64(f)>>(uint(W)%64))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	w = Fn27176(m, d, P, b+12, b+8, b+16, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if w == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	Q = aD
E:
	Fn27143(m, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != 1 {
		goto F
	}
	R = aF
G:
	x = R
h:
	m.G0 = b + 48
	V = x
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9182242
	Fn27228(m, d, 8566178, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = O
	goto h
D:
	Q = 7
	goto E
F:
	R = -1
	goto G
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8794088
	Fn27228(m, d, 8566178, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	o = y
	goto e
v:
	Fn27228(m, d, 8845553, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	o = y
	goto e
w:
	T = 7
	goto x
y:
	U = -1
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn4640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, f, v, ae, g, af, h, w, p, d, i, ag, x, ah, q, r int32
	var y, z, A, j, B, k, C, ai, s, D, E, aj, ak, F, G, al int32
	var am, an, H, I, ao, ap, b, aq, l, ar, J, as, n, at, K, L int32
	var au, av, aw, N, ax, ay, O, az, aA, P, Q, aB, aC, aD, R, aE int32
	var aF, aG, aH, S, T, t, aI, aJ, o, aK, aL, aM, U, V, W, X int32
	var aN, aO, Y, aP, aQ, aR, aS, c, Z, aT, aU, u, e, aV, aW, aa int32
	var aX, ab, aY, ac, aZ int32
	ad = m.G0
	f = ad - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(v) {
		goto n
	}
	if v == 0 {
		goto f
	}
	h = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 8 {
		goto o
	}
	F = w
p:
	if F&255 == 1 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[63]))
	if G == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn9530(m, 4, 1, am+16, 0, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
n:
	Fn9529(m, 0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return
r:
	ac = 0
	Fn11878(m, ac, 8479709, ac)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
g:
	if b != 0 {
		goto s
	}
	Z = 0
t:
	if Z != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	H = *(*int32)(unsafe.Add(a, _consts[62]))
	I = 0
	Fn8929(m, I, 8192, 8911708, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if H == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H-16)))
	b = ap
	goto g
o:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	if d == 0 {
		s = p
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if i == d {
		s = p
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ag&1 != 0 {
		goto v
	}
	A = i
w:
	j = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(j == d)
	if j == d {
		k = B
		goto d
	}
	if j != 0 {
		A = j
		goto w
	}
	k = B
d:
	C = k
x:
	if C == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	s = ai
h:
	D = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if D != 0 {
		b = D
		goto g
	}
	E = 0
	Fn11878(m, E, 8916859, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	F = ak
	goto p
v:
	x = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if x == 0 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+288))
	q = ah
	r = x - 1
A:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = base.B2i32(y == d)
	if y == d {
		k = z
		goto d
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto A
	}
	k = z
	goto d
z:
	C = 0
	goto x
q:
	Fn9530(m, 9, 1, 0, 19, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
s:
	aq = m.G0
	l = aq - 16
	m.G0 = l
	ar = *(*int32)(unsafe.Add(a, uint32(b)+260))
	J = ar - 4
	if 3 <= uint32(J) {
		goto B
	}
	switch J {
	case 0, 2:
		goto C
	default:
	}
e:
	aG = Fn27229(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	if aG != 0 {
		goto D
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = t
	if S&t == 0 {
		goto i
	}
	aI = Fn27162(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		c = t
		goto c
	}
i:
	o = Fn27163(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if aL != 1 {
		goto j
	}
	Fn27143(m, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = 0
c:
	m.G0 = l + 16
	Z = c
	goto t
k:
	c = 1
	goto c
B:
	Fn27228(m, b, 8510731, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto k
C:
	n = 1
	at = 99
	K = *(*int32)(unsafe.Add(a, uint32(b)+660))
	L = K + 5
	au = Fn27214(m, L, b)
	a = m.M
	if au != 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+652))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*uint8)(unsafe.Add(a, uint32(av+aw))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = K + 1
	N = 0
F:
	if N < 0 {
		c = n
		goto c
	}
	ax = Fn27224(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 0 {
		c = n
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if O == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az == 0 {
		goto e
	}
	aA = 83
	P = *(*int32)(unsafe.Add(a, uint32(b)+660))
	Q = P + 5
	aB = Fn27214(m, Q, b)
	a = m.M
	if aB != 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+652))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*uint8)(unsafe.Add(a, uint32(aC+aD))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = P + 1
	R = 0
H:
	if R < 0 {
		c = n
		goto c
	}
	aE = Fn27224(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE < 0 {
		c = n
		goto c
	}
	goto e
E:
	N = -1
	goto F
G:
	R = -1
	goto H
D:
	T = 1
	if S&T != 0 {
		c = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 1
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if U != 0 {
		goto I
	}
J:
	Fn27143(m, o)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto k
I:
	V = *(*int32)(unsafe.Add(a, uint32(b)+724))
	W = V + U - 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if X == 10 {
		goto K
	}
	Y = V
L:
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	Fn27145(m, b+228, 8580673, l)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR-1))) = uint8(X)
	goto J
K:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+724))
	Y = aO
	goto L
u:
	if b == 0 {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if aT == 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+724))
	u = aU
l:
	e = Fn4572(m, u)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 16
	Fn8929(m, 0, 2, 8576053, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aX - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto m
	}
	if aa&128 != 0 {
		goto O
	}
	Fn9443(m, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
M:
	u = 9328803
	goto l
N:
	u = 9303208
	goto l
O:
	Fn28045(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, X, b, D, E, q, g, r, h, s, Y, Z, t, F, G, H int32
	var k, l, aa, ab, ac, I, ad, u, ae, J, K, c, af, L, ag, ah int32
	var ai, e, aj, i, ak, al, am, an, ao, v, ap, aq, ar, N, as, at int32
	var w, x, au, O, y, P, n, o, av, Q, aw, ax, R, z, S, A int32
	var p, ay, j, az, aA, aB, aC, T, aD, aE, B, aF, aG, U, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, V, aV, aW, C int32
	var aX, aY, W, aZ, a0, d int32
	_, _, _ = ar, as, aO
	f = 0
	X = m.G0
	b = X - 112
	m.G0 = b
	D = 9215587
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if E != 0 {
		goto m
	}
	H = D
n:
	k = H
	l = 0
d:
	aa = Fn27873(m, l)
	a = m.M
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ac = Fn27873(m, ab)
	a = m.M
	if aa-ac != 0 {
		d = f
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if I == 97 {
		goto o
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	ae = Fn28022(m, l2)
	a = m.M
	J = 2
	if I == 119 {
		goto p
	}
	K = u
q:
	c = Fn4840(m, l2, ae, b+104, J, K, b+100)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	e = Fn9498(m, 1, 32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = Fn9464(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1918986352
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch an - 114 {
	case 0:
		goto s
	default:
	case 5:
		goto g
	}
t:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = 0
	aV = Fn4815(m, c+16, aU, V, l4, V, b+108)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != -1 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto c
	}
	if l4&2 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn9222(m, l0, l1, l4, 16, 8580673, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = aY
w:
	Fn9443(m, W)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
c:
	Fn7985(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 112
	return d
m:
	q = l2 + 1
	g = D
	r = 6
	h = E
x:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s == 0 {
		k = g
		l = h
		goto d
	}
	if r == 0 {
		k = g
		l = h
		goto d
	}
	if h != s {
		goto y
	}
z:
	t = 1
	F = g + t
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G != 0 {
		q = q + t
		g = F
		r = r - t
		h = G
		goto x
	}
	H = F
	goto n
y:
	Y = Fn27873(m, h)
	a = m.M
	Z = Fn27873(m, s)
	a = m.M
	if Y != Z {
		k = g
		l = h
		goto d
	}
	goto z
o:
	if l4&2 != 0 {
		d = f
		goto b
	}
	Fn9222(m, l0, l1, l4, 36, 8902782, 0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		d = f
		goto b
	}
a:
	return 0
p:
	K = J
	goto q
r:
	if l4&2 != 0 {
		d = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn9222(m, l0, l1, l4, 19, 9235997, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = f
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn9222(m, l0, l1, l4, 61, 9276708, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = f
	goto b
g:
	v = 0
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if ap != 1 {
		j = v
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if aq&8 != 0 {
		j = v
		goto e
	}
	ar = 25547364
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto A
	}
	w = N
B:
	x = *(*int32)(unsafe.Add(a, _consts[67]))
	au = *(*int32)(unsafe.Add(a, _consts[68]))
	O = *(*int32)(unsafe.Add(a, uint32(x+(au|w)<<2)))
	if O == -1 {
		goto C
	}
	y = O + x
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P == c {
		A = y
		goto i
	}
	n = y
	o = P
D:
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != w {
		goto f
	}
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != aw {
		goto f
	}
	ax = Fn28009(m, o+16, c+16, Q)
	a = m.M
	if ax == 0 {
		A = n
		goto i
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == -1 {
		goto E
	}
	z = R + x
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S != c {
		n = z
		o = S
		goto D
	}
	A = z
i:
	p = A
j:
	if p == 0 {
		j = v
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	j = ay
e:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if az != 1 {
		goto k
	}
	if j != 0 {
		goto F
	}
G:
	if l4&2 != 0 {
		goto c
	}
	Fn9222(m, l0, l1, l4, 37, 8401539, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if ao != 43 {
		goto t
	}
	goto g
A:
	as = Fn11774(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = at
	goto B
C:
	p = 0
	goto j
E:
	p = 0
	goto j
k:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = 0
	aD = Fn4830(m, aC, T, T, l4, b+96, b+108)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+229)))
	if aJ&1 == 0 {
		goto l
	}
	aK = Fn4885(m, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != -1 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN + 16
	aO = Fn11852(m, b+108, 0, 8927203, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if l4&2 == 0 {
		goto I
	}
J:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9443(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
F:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+228)))
	if aA&128 != 0 {
		goto k
	}
	goto G
H:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto c
	}
	if l4&2 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9222(m, l0, 0, l4, 21, 8580673, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = aG
L:
	Fn9443(m, U)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
K:
	U = B
	goto L
l:
	d = e
	goto b
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	Fn9222(m, l0, l1, l4, 21, 8580673, b - -64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto J
u:
	d = e
	goto b
v:
	W = C
	goto w
}
func Fn4881(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, az, e, aA, aB, R, t, S, u, v, aC, T, aD, g, w, U int32
	var V, W, x, k, y, l, z, aE, aF, A, X, Y, Z, p, q, aG int32
	var aH, aI, aa, aJ, ab, h, ac, B, C, D, ad, ae, af, E, ag, F int32
	var o, aK, ah, aL, aM, n, f, aN, aO, aP, G, ai, aQ, aR, aS, aj int32
	var aT, d, ak, H, aU, b, aV, aW, aX, aY, al, aZ, a0, I, a1, a2 int32
	var a3, am, a4, a5, a6, an, a7, ao, a8, a9, J, K, ba, ap, L, aq int32
	var r, s, bb, ar, bc, bd, as, N, at, O, P, Q, be, bf, bg, au int32
	var bh, bi, bj, av, bk, bl, bm, aw, bn, i, ax, bo, bp, bq, br, bs int32
	var bt, ay, bu, bv, bw, bx, by, bz, bA, c int32
	_, _ = a8, bq
	j = 0
	az = m.G0
	e = az - 32
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	if base.B2i32(aA != j) == 0 {
		c = j
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[71]))
	if aB == 0 {
		c = j
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[72]))
	if R != 0 {
		g = R
		goto d
	}
	t = 0
	S = *(*int32)(unsafe.Add(a, _consts[70]))
	if S == t {
		g = t
		goto d
	}
	u = S
p:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto q
	}
r:
	T = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if T != 0 {
		u = T
		goto p
	}
	g = t
d:
	if g == 0 {
		c = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(w) < 7 {
		c = j
		goto b
	}
	U = g + 16
	V = 9215587
	W = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if W != 0 {
		goto s
	}
	Z = V
t:
	p = Z
	q = 0
e:
	aG = Fn27873(m, q)
	a = m.M
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aI = Fn27873(m, aH)
	a = m.M
	aa = aG - aI
	aJ = *(*int32)(unsafe.Add(a, _consts[73]))
	if aJ == 0 {
		goto h
	}
	if aa != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[74]))
	h = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if uint32(w-7) < uint32(h) {
		goto f
	}
	ac = ab + 16
	B = 0
	if h == B {
		F = B
		goto i
	}
	C = g + 23
	D = ac
	ad = h
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ae == af {
		goto v
	}
	F = ae - af
i:
	if F != 0 {
		goto f
	}
	o = Fn9490(m, h&-8+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ah = o + 16
	if h != 0 {
		goto w
	}
x:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+h))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[73]))
	d = o
	ak = aM
y:
	H = ak + 36
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn4839(m, l0+16, aU, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aW == 47 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == 0 {
		goto A
	}
	J = ao
B:
	K = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(K+(ba|J)<<2)))
	if ap == -1 {
		goto C
	}
	L = ap + K
	aq = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aq == b {
		O = L
		goto j
	}
	r = L
	s = aq
D:
	bb = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bb != J {
		goto g
	}
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ar != bc {
		goto g
	}
	bd = Fn28009(m, s+16, b+16, ar)
	a = m.M
	if bd == 0 {
		O = r
		goto j
	}
g:
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if as == -1 {
		goto E
	}
	N = as + K
	at = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if at != b {
		r = N
		s = at
		goto D
	}
	O = N
j:
	P = O
k:
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	Q = Fn11854(m, 0, 9032305, e+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bf&64 != 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	au = bg - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto m
	}
	Fn9443(m, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
m:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bi&64 != 0 {
		c = Q
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	av = bj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		c = Q
		goto b
	}
	Fn9443(m, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = Q
b:
	m.G0 = e + 32
	return c
F:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+104))
	g = aD
	goto d
q:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aC != 1 {
		goto F
	}
	goto r
s:
	x = g + 17
	k = V
	y = 6
	l = W
G:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if z == 0 {
		p = k
		q = l
		goto e
	}
	if y == 0 {
		p = k
		q = l
		goto e
	}
	if l != z {
		goto H
	}
I:
	A = 1
	X = k + A
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Y != 0 {
		x = x + A
		k = X
		y = y - A
		l = Y
		goto G
	}
	Z = X
	goto t
H:
	aE = Fn27873(m, l)
	a = m.M
	aF = Fn27873(m, z)
	a = m.M
	if aE != aF {
		p = k
		q = l
		goto e
	}
	goto I
c:
	ax = *(*int32)(unsafe.Add(a, _consts[75]))
	bo = Fn28022(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 58
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	bp = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	bq = Fn11852(m, e+28, bo+4097, 8559859, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bs&64 != 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = bt - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto n
	}
	Fn9443(m, i)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
n:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bx = Fn8913(m, l0+16, bv, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn9443(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = bx
	goto b
f:
	n = 0
	f = Fn4841(m, U, w, n, 1, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if f == 0 {
		c = n
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aO != 46 {
		i = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = 0
	ai = Fn4882(m, f+16, aP, G, G, G)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ai != 0 {
		d = f
		ak = ai
		goto y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aR&64 != 0 {
		c = n
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = aS - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		c = n
		goto b
	}
	Fn9443(m, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = n
	goto b
h:
	if aa != 0 {
		c = j
		goto b
	}
	goto f
v:
	E = 1
	ag = ad - E
	if ag != 0 {
		C = C + E
		D = D + E
		ad = ag
		goto u
	}
	F = B
	goto i
a:
	return 0
w:
	base.MemoryCopy(m, ah, ac, h)
	goto x
l:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bl&64 != 0 {
		i = d
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = bm - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		i = d
		goto c
	}
	Fn9443(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	i = d
	goto c
z:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = Fn11258(m, H, b+17, aX-1)
	a = m.M
	if aY == 0 {
		goto l
	}
	al = 16
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Fn11788(m, 9215587, 7, d+al, aZ, b+al, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a2&64 != 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	am = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto o
	}
	Fn9443(m, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
o:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a5&64 != 0 {
		c = I
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	an = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		c = I
		goto b
	}
	Fn9443(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c = I
	goto b
A:
	a8 = Fn11774(m, b)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = a9
	goto B
C:
	P = 0
	goto k
E:
	P = 0
	goto k
}
func Fn5386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, a3, c, v, a4, w, a5, a6, ae, af, a7, ag, a8, A, B, C int32
	var D, a9, ah, x, ba, ai, E, aj, bb, bc, o, ak, j, k, l, n int32
	var bd, e, al, d, am, F, G, an, be, ao, bf, ap, H, aq, I, ar int32
	var as, J, K, at, bg, au, bh, av, L, aw, N, bi, ax, ay, O, P int32
	var az, bj, aA, bk, aB, Q, aC, R, aD, aE, S, T, aF, bl, aG, bm int32
	var aH, U, aI, V, bn, aJ, aK, W, X, aL, bo, aM, bp, aN, Y, aO int32
	var Z, bq, p, aP, aQ, aa, ab, aR, br, aS, bs, aT, ac, aU, ad, f int32
	var g, h, i, aV, q, s, t, u, y, aW, bt, bu, bv, bw, bx, by int32
	var z, aX, bz, bA, aY, aZ, bB, bC, a0, bD, bE, a1, a2, r int32
	b = 0
	a3 = m.G0
	c = a3 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v) <= 2 {
		goto n
	}
	w = l0 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a5 == 6 {
		goto o
	}
	ae = 1
	af = Fn9547(m, w, ae)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if af != 0 {
		ag = af
		goto e
	}
	A = w
	B = ae
	C = 9
	D = 4
f:
	Fn9530(m, C, B, 0, D, A)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	r = -1
d:
	m.G0 = c + 16
	return r
p:
	ah = 1
	x = v - ah
	if x&ah == 0 {
		goto q
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ba != 7 {
		goto r
	}
	ai = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if aj == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+16))
	o = bc
	ak = aj
	j = b
	k = b
	l = b
	n = b
t:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if bd != 6 {
		f = j
		g = k
		h = l
		i = n
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if al != 2 {
		p = al
		goto c
	}
	d = e + 16
	am = 9014332
	if d == am {
		goto u
	}
	F = d
	G = am
	an = 2
v:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[19]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[19]))))
	if ao == ap {
		goto w
	}
	I = ao - ap
g:
	if I != 0 {
		goto x
	}
y:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	f = bi
	g = k
	h = l
	i = n
b:
	aV = ak - 1
	if aV != 0 {
		o = o + (bb<<1&8 ^ 24)
		ak = aV
		j = f
		k = g
		l = h
		n = i
		goto t
	}
	q = ai
	s = f
	t = g
	u = h
	y = i
h:
	aW = 0
	Fn5445(m, c, v-q+u+y+base.B2i32(t != aW)+base.B2i32(s != aW), 9126246, 4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn5486(m, c, ag, l1, l4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if s != 0 {
		goto z
	}
A:
	if t != 0 {
		goto B
	}
C:
	if y != 0 {
		goto D
	}
E:
	if u != 0 {
		goto F
	}
G:
	if q < x {
		goto H
	}
I:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bE
	a1 = 0
	if u != 0 {
		goto J
	}
	a2 = a1
K:
	*(*int32)(unsafe.Add(a, uint32(l5))) = a2
	r = a1
	goto d
n:
	Fn9529(m, 3, -1)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		A = b
		B = b
		C = 1
		D = 0
		goto f
	}
a:
	return 0
e:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if a8&8 == 0 {
		goto p
	}
	A = w
	B = v
	C = 10
	D = 0
	goto f
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = a6
	goto e
q:
	q = 0
	s = b
	t = b
	u = b
	y = b
	goto h
r:
	r = -1
	goto d
s:
	q = ai
	s = b
	t = b
	u = b
	y = b
	goto h
c:
	if p != 4 {
		f = j
		g = k
		h = l
		i = n
		goto b
	}
	aP = e + 16
	aQ = 9063339
	if aP == aQ {
		goto L
	}
	aa = aP
	ab = aQ
	aR = 4
M:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[19]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[19]))))
	if aS == aT {
		goto N
	}
	ad = aS - aT
i:
	if ad != 0 {
		f = j
		g = k
		h = l
		i = n
		goto b
	}
	if x != 3 {
		goto O
	}
	f = j
	g = k
	h = 1
	i = n
	goto b
P:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ax != 2 {
		p = ax
		goto c
	}
	ay = 9027409
	if d == ay {
		goto Q
	}
	O = d
	P = ay
	az = 2
R:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[19]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[19]))))
	if aA == aB {
		goto S
	}
	R = aA - aB
j:
	if R != 0 {
		goto T
	}
U:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	f = j
	g = bn
	h = l
	i = n
	goto b
u:
	I = 0
	goto g
V:
	I = 0
	goto g
w:
	H = 1
	aq = an - H
	if aq != 0 {
		F = F + H
		G = G + H
		an = aq
		goto v
	}
	goto V
x:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != 2 {
		p = ar
		goto c
	}
	as = 9014112
	if d == as {
		goto W
	}
	J = d
	K = as
	at = 2
X:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[19]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[19]))))
	if au == av {
		goto Y
	}
	N = au - av
k:
	if N != 0 {
		goto P
	}
	goto y
W:
	N = 0
	goto k
Z:
	N = 0
	goto k
Y:
	L = 1
	aw = at - L
	if aw != 0 {
		J = J + L
		K = K + L
		at = aw
		goto X
	}
	goto Z
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ != 2 {
		p = aJ
		goto c
	}
	aK = 9094582
	if d == aK {
		goto ab
	}
	W = d
	X = aK
	aL = 2
ac:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[19]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[19]))))
	if aM == aN {
		goto ad
	}
	Z = aM - aN
l:
	if Z == 0 {
		goto ae
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = bq
	goto c
Q:
	R = 0
	goto j
af:
	R = 0
	goto j
S:
	Q = 1
	aC = az - Q
	if aC != 0 {
		O = O + Q
		P = P + Q
		az = aC
		goto R
	}
	goto af
T:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aD != 2 {
		p = aD
		goto c
	}
	aE = 9028636
	if d == aE {
		goto ag
	}
	S = d
	T = aE
	aF = 2
ah:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[19]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[19]))))
	if aG == aH {
		goto ai
	}
	V = aG - aH
m:
	if V != 0 {
		goto aa
	}
	goto U
ag:
	V = 0
	goto m
aj:
	V = 0
	goto m
ai:
	U = 1
	aI = aF - U
	if aI != 0 {
		S = S + U
		T = T + U
		aF = aI
		goto ah
	}
	goto aj
ab:
	Z = 0
	goto l
ak:
	Z = 0
	goto l
ad:
	Y = 1
	aO = aL - Y
	if aO != 0 {
		W = W + Y
		X = X + Y
		aL = aO
		goto ac
	}
	goto ak
ae:
	f = j
	g = k
	h = l
	i = 1
	goto b
L:
	ad = 0
	goto i
al:
	ad = 0
	goto i
N:
	ac = 1
	aU = aR - ac
	if aU != 0 {
		aa = aa + ac
		ab = ab + ac
		aR = aU
		goto M
	}
	goto al
O:
	r = -1
	goto d
z:
	Fn5484(m, c, s)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto A
B:
	Fn5484(m, c, t)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto C
D:
	Fn5446(m, c, 9094582, 2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto E
F:
	Fn5446(m, c, 9063339, 4)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto G
H:
	z = q<<4 + l0 + 80
	aX = q
am:
	bz = Fn5336(m, c, z-16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == -1 {
		goto an
	}
	Fn5483(m, c, z, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	a0 = aX + 2
	if a0 < x {
		z = z + 32
		aX = a0
		goto am
	}
	goto I
an:
	aY = -1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ == 0 {
		r = aY
		goto d
	}
	Fn9443(m, aZ)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	r = aY
	goto d
J:
	a2 = -559038242
	goto K
}
func Fn5406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, ac, b, g, ad, j, ae, af, A, B, ag, k, l, ah, ai, C int32
	var D, aj, n, o, E, F, G, ak, al, i, p, H, I, J, am, an int32
	var e, q, r, ao, ap, K, aq, ar, s, L, N, O, as, at, h, t int32
	var au, av, P, aw, ax, Q, R, d, f, ay, S, az, aA, T, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, U, aM, aN, V, aO, aP, aQ int32
	var u, v, W, X, w, x, y, Y, Z, aa, ab, aR, z int32
	c = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-8) <= 4294967289 {
		goto n
	}
	j = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 6 {
		goto o
	}
	A = 1
	B = Fn9547(m, j, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if B == 0 {
		W = j
		X = A
		goto d
	}
	k = B
p:
	l = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 6 {
		goto q
	}
	C = 2
	D = Fn9547(m, l, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if D == 0 {
		W = l
		X = C
		goto d
	}
	n = D
r:
	if g == 2 {
		goto e
	}
	o = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E != 6 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	i = al
f:
	if uint32(g) < 4 {
		goto t
	}
	p = l0 + 96
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if H != 6 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	e = an
g:
	q = 0
	if g == 4 {
		d = q
		f = e
		goto b
	}
	r = l0 + 112
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ao == 4 {
		goto v
	}
	K = 5
	aq = Fn9553(m, r, b+28, K)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		Q = r
		R = K
		goto w
	}
x:
	if uint32(g) < 6 {
		d = q
		f = e
		goto b
	}
	s = l0 + 128
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if L != 6 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	h = at
h:
	if g != 7 {
		d = h
		f = e
		goto b
	}
	t = l0 + 144
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if au == 4 {
		goto z
	}
	P = 7
	aw = Fn9553(m, t, b+24, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		d = h
		f = e
		goto b
	}
	Q = t
	R = P
w:
	w = Q
	x = R
	y = 0
i:
	Y = w
	Z = y
	aa = x
	ab = 9
A:
	Fn9530(m, ab, aa, 0, Z, Y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	z = -1
j:
	m.G0 = b + 32
	return z
n:
	Fn9529(m, 2, 7)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		Y = c
		Z = c
		aa = c
		ab = 1
		goto A
	}
a:
	return 0
d:
	w = W
	x = X
	y = 4
	goto i
o:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	k = af
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	n = ai
	goto r
c:
	w = u
	x = v
	y = 5
	goto i
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ
	z = 0
	goto j
l:
	Fn5484(m, b+8, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto k
e:
	U = 8
	Fn5445(m, b+U, 2, 9098773, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn5486(m, b+8, k, l1, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = n
	goto l
s:
	if E == 1 {
		i = c
		goto f
	}
	F = 3
	G = Fn9547(m, o, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if G != 0 {
		i = G
		goto f
	}
	u = o
	v = F
	goto c
b:
	if i == 0 {
		goto e
	}
	if f != 0 {
		goto B
	}
C:
	S = 0
	Fn8929(m, S, 2, 8504208, S)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = -1
	goto j
t:
	d = 0
	f = c
	goto b
u:
	if H == 1 {
		e = c
		goto g
	}
	I = 4
	J = Fn9547(m, p, I)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if J == 0 {
		u = p
		v = I
		goto c
	}
	e = J
	goto g
v:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	goto x
y:
	if L == 1 {
		h = q
		goto h
	}
	N = 6
	O = Fn9547(m, s, N)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if O == 0 {
		u = s
		v = N
		goto c
	}
	h = O
	goto h
z:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	d = h
	f = e
	goto b
D:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != 0 {
		goto E
	}
	T = 5
F:
	Fn5445(m, b+8, base.B2i32(aA != 0)+T, 9098773, 8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn5486(m, b+8, k, l1, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn5484(m, b+8, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE != 0 {
		goto G
	}
m:
	Fn5484(m, b+8, i)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn5484(m, b+8, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5481(m, b+8, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if d != 0 {
		V = d
		goto l
	}
	goto k
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 <= ay {
		goto D
	}
	goto C
E:
	T = 6
	goto F
G:
	Fn5446(m, b+8, 9114013, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5481(m, b+8, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn6357(m *base.Module, l0 int32) {
	a := m.M
	var T, b, j, c, y, k, f, z, l, U, n, V, W, A, X, o int32
	var B, C, D, g, Y, Z, aa, ab, E, ac, F, p, G, q, r, h int32
	var s, H, t, ad, u, ae, af, I, ag, v, J, K, L, i, ah, ai int32
	var aj, ak, N, al, am, O, an, ao, w, ap, aq, ar, as, d, at, au int32
	var P, av, aw, x, ax, ay, az, Q, aA, e, aB, aC, R, aD, aE, aF int32
	var aG int32
	var S int64
	_, _, _, _ = V, Z, ae, ai
	T = m.G0
	b = T - 96
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	j = -128
	c = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	if y == 0 {
		p = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == 0 {
		p = c
		goto b
	}
	f = Fn28022(m, k)
	a = m.M
	if c != 0 {
		goto f
	}
	n = f
g:
	V = Fn11745(m, b+88, n, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = n
	B = A
	C = X
h:
	if f != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	g = o + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(Y) <= uint32(g) {
		goto k
	}
	E = D
l:
	ac = 32
	*(*uint8)(unsafe.Add(a, uint32(E+g+15))) = uint8(ac)
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	p = F
b:
	G = j + 4
	if G != 0 {
		j = G
		c = p
		goto e
	}
	q = -384
m:
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[77])))
	if r != 0 {
		goto n
	}
o:
	O = q + 12
	if O != 0 {
		q = O
		goto m
	}
	Fn7601(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8447428
	Fn7603(m, 2, b - -64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8818017
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8519111
	Fn7603(m, 2, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8818017
	*(*int32)(unsafe.Add(a, uint32(b))) = 8519080
	Fn7603(m, 2, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
s:
	Fn7604(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.G0 = b + 96
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = z + f
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(l) < uint32(U) {
		o = l
		B = c
		C = z
		goto h
	}
	n = l
	goto g
a:
	return
i:
	base.MemoryCopy(m, B+C+16, k, f)
	goto j
k:
	Z = Fn11745(m, b+88, g, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	E = ab
	goto l
n:
	h = Fn28022(m, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s != 0 {
		goto t
	}
	u = h
u:
	ae = Fn11745(m, b+80, u, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = u
	J = I
	K = ag
v:
	if h != 0 {
		goto w
	}
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = v
	i = v + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ah) <= uint32(i) {
		goto y
	}
	N = L
z:
	al = 32
	*(*uint8)(unsafe.Add(a, uint32(N+i+15))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = i
	goto o
t:
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = H + h
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(t) < uint32(ad) {
		v = t
		J = s
		K = H
		goto v
	}
	u = t
	goto u
w:
	base.MemoryCopy(m, J+K+16, r, h)
	goto x
y:
	ai = Fn11745(m, b+80, i, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = ak
	goto z
p:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(w+ap)+16)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8519111
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 16
	Fn7603(m, 2, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	P = au - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto B
r:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(x+ax)+16)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8519080
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az + Q
	Fn7603(m, 2, b+Q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto s
C:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aB&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	R = aC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto d
	}
	Fn9443(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto D
}
func Fn7400(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, g, f, w, K, L, b, N, n, x, h, c, d, s, y, i int32
	var o, z, A, O, P, j, p, t, k, u, B, C, Q, D, R, S int32
	var T, E, U, V, F, e, G, W, X, q, Y, Z, l, aa, H, ab int32
	var ac, r, v int32
	var I int64
	J = m.G0
	g = J - 32
	m.G0 = g
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(w-3) < uint32(f) {
		goto i
	}
	b = Fn9493(m, 2, f, 24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f << 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	n = b + 16
	if f != 0 {
		goto j
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	e = F
	G = n
k:
	I = 1
	if uint64(base.I64_extend_i32_u(f)<<(uint(I)%64)|I-base.I64_extend_i32_u(e)) < 4097 {
		goto l
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if W&64 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != 1 {
		goto e
	}
	q = Fn9495(m, b, 1, e, 24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Z & -513
	r = q
c:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	v = r
f:
	m.G0 = g + 32
	return v
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	Fn11882(m, 8540062, g)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[79]))
		v = L
		goto f
	}
a:
	return 0
j:
	x = 0
	h = x
	c = x
	d = 0
m:
	s = h + (l0 + 16)
	y = f - h
	i = Fn27928(m, 0, s, y)
	a = m.M
	if i < 0 {
		t = h
		k = c
		u = d
		goto g
	}
	if 2 <= uint32(i) {
		goto n
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch o - 10 {
	case 0, 25, 26, 28, 30, 31, 32, 49, 50, 52, 53, 81, 82, 83, 84, 86, 113, 114, 115, 116:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 27, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 51, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 85, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112:
		j = c
		p = d
		goto b
	case 24, 29:
		goto o
	default:
	}
	if o != 255 {
		j = c
		p = d
		goto b
	}
d:
	P = 92
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(P)
	j = c + 1
	p = d
b:
	*(*uint8)(unsafe.Add(a, uint32(j+n))) = uint8(o)
	t = h
	k = j + 1
	u = p
g:
	B = t + 1
	if uint32(B) < uint32(f) {
		h = B
		c = k
		d = u
		goto m
	}
	C = b + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(Q)
	D = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(k) <= uint32(D+1) {
		e = k
		G = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	Fn11882(m, 8540006, g+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if S&64 != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	E = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	V = *(*int32)(unsafe.Add(a, _consts[79]))
	v = V
	goto f
n:
	if i != 0 {
		goto p
	}
q:
	t = h + i - 1
	k = c + i
	u = d
	goto g
p:
	base.MemoryCopy(m, c+n, s, i)
	goto q
o:
	if d == 0 {
		goto r
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != o {
		goto d
	}
	j = c
	p = 0
	goto b
r:
	z = 1
	A = Fn28008(m, s+z, o, y-z)
	a = m.M
	if A == 0 {
		goto d
	}
	j = c
	p = A
	goto b
l:
	r = b
	goto c
e:
	l = Fn9490(m, e&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	H = e + 1
	if H != 0 {
		goto s
	}
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab&64 != 0 {
		r = l
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac - 1
	r = l
	goto c
s:
	base.MemoryCopy(m, l+16, G, H)
	goto t
}
func Fn7613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, X, i, b, Y, w, Z, aa, ab, ac, x, ad, ae, o, p, af int32
	var y, q, z, j, k, ag, A, ah, ai, B, r, C, s, d, D, E int32
	var aj, F, G, t, H, ak, I, J, c, l, al, am, an, K, g, L int32
	var N, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, u, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, O, P, aP int32
	var h, Q, aQ, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ, R, a0, a1 int32
	var a2, S, a3, f, n, a4, T, a5, a6, a7, U, a8, a9, ba, bb, bc int32
	var V, bd, be, bf, bg, bh, bi, W, bj int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aa, ac, ad, aq, as, au, ax, az, aF, aI, aL, aN, aS, aW, a5, a9
	_, _ = bf, bh
	v = 0
	X = m.G0
	i = X - 16
	m.G0 = i
	b = Fn9490(m, l1&8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	w = b + 16
	if l1 != 0 {
		goto j
	}
k:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+w))) = uint8(Z)
	aa = Fn9860(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 25638224
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		goto l
	}
	o = x
m:
	p = *(*int32)(unsafe.Add(a, _consts[80]))
	af = *(*int32)(unsafe.Add(a, _consts[81]))
	y = *(*int32)(unsafe.Add(a, uint32(p+(af|o)<<2)))
	if y == -1 {
		goto n
	}
	q = y + p
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z == b {
		s = q
		goto f
	}
	j = q
	k = z
o:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ag != o {
		goto c
	}
	if k == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A != ah {
		goto c
	}
	ai = Fn28009(m, k+16, b+16, A)
	a = m.M
	if ai == 0 {
		s = j
		goto f
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if B == -1 {
		goto p
	}
	r = B + p
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C != b {
		j = r
		k = C
		goto o
	}
	s = r
f:
	d = s
g:
	if d == 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto q
	}
	F = d
	G = D
r:
	if G&255 != 7 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if H == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = v
	J = H
	c = ak
	l = v
s:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if al&4 != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = an
	g = am
	L = l
	N = c + 24
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ao == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, _consts[82]))
	if ap == 0 {
		goto v
	}
w:
	au = Fn8990(m, 9274008, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn28022(m, l0)
	a = m.M
	ax = Fn8990(m, l0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn8990(m, 9269321, 2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if g != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	Fn7600(m, 8433263, i)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	aI = Fn8990(m, 9007694, 2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[82]))
	if aK == 0 {
		goto y
	}
	aN = Fn8990(m, 9296730, 4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O == 10 {
		goto A
	}
	h = c
	Q = O
B:
	switch Q&255 - 6 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	S = Fn11655(m, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = S
	n = S
E:
	a4 = *(*int32)(unsafe.Add(a, _consts[82]))
	if a4 == 0 {
		goto F
	}
	U = n + 16
	a8 = Fn28022(m, U)
	a = m.M
	a9 = Fn8990(m, U, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	if f == 0 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bb&64 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	V = bc - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto b
	}
	Fn9443(m, f)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	be = *(*int32)(unsafe.Add(a, _consts[82]))
	if be == 0 {
		goto G
	}
	bh = Fn8990(m, 9356698, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
e:
	W = J - 1
	if W != 0 {
		I = g
		J = W
		c = N
		l = L
		goto s
	}
d:
	Fn9443(m, b)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		m.G0 = i + 16
		return
	}
a:
	return
j:
	base.MemoryCopy(m, w, l0, l1)
	goto k
l:
	ad = Fn11774(m, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = ae
	goto m
n:
	d = 0
	goto g
p:
	d = 0
	goto g
q:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	G = aj
	goto r
t:
	K = l
	g = I
	L = l + 1
	N = c + 16
	goto u
v:
	aq = Fn8990(m, 9139992, 4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn8990(m, 9156388, 14)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto w
x:
	u = g + 16
	aB = *(*int32)(unsafe.Add(a, _consts[82]))
	if aB == 0 {
		goto H
	}
	aE = Fn28022(m, u)
	a = m.M
	aF = Fn8990(m, u, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
H:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn7614(m, u, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
y:
	aL = Fn8990(m, 9156238, 19)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto z
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	f = 0
	n = a2
	goto E
D:
	aQ = *(*int32)(unsafe.Add(a, _consts[82]))
	if aQ == 0 {
		goto I
	}
	Fn11858(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
A:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	h = P + 8
	Q = aP
	goto B
I:
	e = Fn11855(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn8990(m, 9141191, 5)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn7614(m, e+16, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn8990(m, 9141204, 6)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aY&64 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	R = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto b
	}
	Fn9443(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
F:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T == 0 {
		goto J
	}
	Fn7614(m, n+16, T)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto i
J:
	a5 = Fn8990(m, 9140896, 15)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto i
G:
	bf = Fn8990(m, 9330308, 11)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cR, dU, c, c8, c9, dV, cS, dW, da, db, dX, dc, cj, dd, dY, dZ int32
	var de, df, dg, dh, di, dj, dk, d0, cT, cU, cV, cW, d1, ck, dl, aw int32
	var d2, dm, d3, cX, k, d4, cY, dn, cZ, do, ax, d, d5, d6, d7, d8 int32
	var f, dp, l, o, ay, c0, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, cl, p, q, cm, r, cn int32
	var s, t, u, v, w, x, y, z, A, B, aT, C, D, co, E, cp int32
	var F, cq, G, H, I, J, K, L, N, O, P, Q, R, aU, cr, dq int32
	var aV, aW, cs, aX, aY, ct, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, h, cu, bc, cv, bd, cw, be, cx, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, cy, c1, dr, ds, dt, du, dv, dw, bp, c2, e int32
	var d9, ea, eb, ec, g, dx, n, S, bq, c3, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, cz, T int32
	var U, cA, V, cB, W, X, Y, Z, aa, ab, ac, ad, ae, af, bL, ag int32
	var ah, cC, ai, cD, aj, cE, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, bM, cF, dy, bN, bO, cG, bP, bQ, cH, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, i, cI, b4, cJ, b5, cK, b6, cL, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, cM, c4, dz, dA, dB, dC, dD int32
	var dE, dF, dG, c5, dH, ed, ee, ef, eg, eh, j, b, ch, dI, dJ, c6 int32
	var ei, dK, cN, dL, ej, ek, dM, dN, dO, dP, dQ, el, em, en, eo, cO int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, av, eH, eI, ci, eJ, dR, cP, cQ, dS, eK, eL, c7, eM, eN int32
	var dT, eO int32
	var eP, eQ int64
	_, _, _ = eg, ej, em
	cR = 0
	dU = m.G0
	c = dU - 1200
	m.G0 = c
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c8-3) <= 4294967293 {
		goto h
	}
	cS = l0 + 48
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dW != 6 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(cS)))
	if dc != 0 {
		cj = dc
		goto e
	}
	dg = 0
j:
	if c8 == 1 {
		ck = 0
		goto b
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dh == 3 {
		ck = 1
		goto b
	}
	di = 2
	if dh == di {
		goto k
	}
	dj = l0 - -64
	dk = Fn9550(m, dj, 2)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dk != 2 {
		goto l
	}
	cT = 9
	cU = dj
	cV = 2
	cW = di
f:
	Fn9530(m, cT, cV, 0, cW, cU)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
c:
	m.G0 = c + 1200
	return
b:
	dl = 0
	aw = Fn9269(m, dg+16, 8992232, 8, dl, dl)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if aw == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	dm = Fn9240(m, aw, c+176, 1024)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if 0 < dm {
		goto n
	}
o:
	ee = Fn9242(m, aw)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn9235(m, aw, 3)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	j = c + 160
	b = c + 8
	ch = c + 32
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	dJ = 63
	c6 = dI & dJ
	ei = 128
	*(*uint8)(unsafe.Add(a, uint32(ch+c6))) = uint8(ei)
	dK = c6 + 1
	cN = c6 ^ dJ
	if 7 < uint32(cN) {
		goto p
	}
	if cN != 0 {
		goto q
	}
r:
	dL = 64
	ej = Fn7730(m, b, ch, dL)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)))
	dM = dL
	dN = ek
	dO = 0
s:
	dP = dM - 8
	if dP != 0 {
		goto t
	}
u:
	dQ = dN << 3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	el = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	em = Fn7730(m, b, ch, 64)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(en)
	eo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = 8
	ep = int32(uint32(eo) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ep)
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(eq)
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(er)
	es = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(es)
	et = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eu = int32(uint32(et) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(eu)
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ez = int32(uint32(ey) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+9)) = uint8(ez)
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eE = int32(uint32(eD) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(eE)
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(eG)
	Fn22827(m, b, 152)
	a = m.M
	if ee == 0 {
		goto v
	}
	if ck != 0 {
		goto w
	}
	ci = Fn9468(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(ci))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ci
	dR = 16
	cP = ci + dR
	cQ = c + 160
	dS = dR
x:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eK)>>4))+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(eL)
	c7 = 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM&15)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(cP+c7))) = uint8(eN)
	dT = dS - c7
	if dT != 0 {
		cP = cP + 2
		cQ = cQ + c7
		dS = dT
		goto x
	}
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(ci)+48)) = uint8(eO)
	goto c
l:
	ck = base.B2i32(dk != 0)
	goto b
k:
	ck = 0
	goto b
h:
	c9 = 1
	Fn9529(m, c9, 2)
	a = m.M
	dV = m.ExcPending
	if dV == 0 {
		cT = c9
		cU = cR
		cV = cR
		cW = cR
		goto f
	}
a:
	return
g:
	cT = 9
	cU = cS
	cV = de
	cW = df
	goto f
e:
	dd = 16
	dY = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	dZ = Fn28022(m, cj+dd)
	a = m.M
	if dY == dZ {
		dg = cj
		goto j
	}
	de = 1
	df = dd
	goto g
i:
	da = 1
	db = Fn9547(m, cS, da)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if db != 0 {
		cj = db
		goto e
	}
	de = da
	df = 16
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	cX = c + 32
	k = dm
y:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = (cY + k) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d4 + int32(uint32(k)>>29) + base.B2i32(uint32(dn) < uint32(cY))
	cZ = cY & 63
	if cZ != 0 {
		goto z
	}
	bp = k
	c2 = c + 176
A:
	if uint32(bp) < 64 {
		goto B
	}
	e = c + 8
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = c2
	dx = bp & 2147483584
	n = eb
	S = ea
	bq = d9
	c3 = ec
C:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = br
	bs = 4
	bt = *(*int32)(unsafe.Add(a, uint32(g+bs)))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = bu
	bv = 12
	bw = *(*int32)(unsafe.Add(a, uint32(g+bv)))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = bw
	bx = 16
	by = *(*int32)(unsafe.Add(a, uint32(g+bx)))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = by
	bz = 20
	bA = *(*int32)(unsafe.Add(a, uint32(g+bz)))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g+32)))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g+36)))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g+40)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g+44)))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g+48)))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g+52)))
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g+56)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g+60)))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = bK
	cz = 7
	T = base.I32_rotl(br+(c3+(n&(S^bq)^bq))-680876936, cz) + n
	U = base.I32_rotl(bq+bt+(T&(n^S)^S)-389564586, bv) + T
	cA = 17
	V = base.I32_rotl(S+bu+(U&(T^n)^n)+606105819, cA) + U
	cB = 22
	W = base.I32_rotl(n+bw+(V&(T^U)^T)-1044525330, cB) + V
	X = base.I32_rotl(T+by+(W&(U^V)^U)-176418897, cz) + W
	Y = base.I32_rotl(U+bA+(X&(W^V)^V)+1200080426, bv) + X
	Z = base.I32_rotl(bB+V+(Y&(W^X)^W)-1473231341, cA) + Y
	aa = base.I32_rotl(W+bC+(Z&(X^Y)^X)-45705983, cB) + Z
	ab = base.I32_rotl(X+bD+(aa&(Y^Z)^Y)+1770035416, cz) + aa
	ac = base.I32_rotl(Y+bE+(ab&(aa^Z)^Z)-1958414417, bv) + ab
	ad = base.I32_rotl(bF+Z+(ac&(aa^ab)^aa)-42063, cA) + ac
	ae = base.I32_rotl(aa+bG+(ad&(ab^ac)^ab)-1990404162, cB) + ad
	af = base.I32_rotl(ab+bH+(ae&(ac^ad)^ac)+1804603682, cz) + ae
	bL = base.I32_rotl(ac+bI+(af&(ae^ad)^ad)-40341101, bv) + af
	ag = base.I32_rotl(bJ+ad+(bL&(ae^af)^ae)-1502002290, cA) + bL
	ah = base.I32_rotl(ae+bK+(ag&(af^bL)^af)+1236535329, cB) + ag
	cC = 5
	ai = base.I32_rotl(af+bt+((ah^ag)&bL^ag)-165796510, cC) + ah
	cD = 9
	aj = base.I32_rotl(bL+bB+((ai^ah)&ag^ah)-1069501632, cD) + ai
	cE = 14
	ak = base.I32_rotl(bG+ag+((aj^ai)&ah^ai)+643717713, cE) + aj
	al = base.I32_rotl(ah+br+((aj^ak)&ai^aj)-373897302, bz) + ak
	am = base.I32_rotl(ai+bA+((al^ak)&aj^ak)-701558691, cC) + al
	an = base.I32_rotl(aj+bF+((am^al)&ak^al)+38016083, cD) + am
	ao = base.I32_rotl(bK+ak+((an^am)&al^am)-660478335, cE) + an
	ap = base.I32_rotl(al+by+((an^ao)&am^an)-405537848, bz) + ao
	aq = base.I32_rotl(am+bE+((ap^ao)&an^ao)+568446438, cC) + ap
	ar = base.I32_rotl(an+bJ+((aq^ap)&ao^ap)-1019803690, cD) + aq
	as = base.I32_rotl(bw+ao+((ar^aq)&ap^aq)-187363961, cE) + ar
	at = base.I32_rotl(ap+bD+((ar^as)&aq^ar)+1163531501, bz) + as
	au = base.I32_rotl(aq+bI+((at^as)&ar^as)-1444681467, cC) + at
	bM = base.I32_rotl(ar+bu+((au^at)&as^at)-51403784, cD) + au
	cF = base.I32_rotl(bC+as+((bM^au)&at^au)+1735328473, cE) + bM
	dy = bM ^ cF
	bN = base.I32_rotl(at+bH+(au&dy^bM)-1926607734, bz) + cF
	bO = base.I32_rotl(au+bA+(dy^bN)-378558, bs) + bN
	cG = 11
	bP = base.I32_rotl(bM+bD+(bN^cF^bO)-2022574463, cG) + bO
	bQ = base.I32_rotl(bG+cF+(bO^bN^bP)+1839030562, bx) + bP
	cH = 23
	bR = base.I32_rotl(bN+bJ+(bO^bP^bQ)-35309556, cH) + bQ
	bS = base.I32_rotl(bO+bt+(bR^(bP^bQ))-1530992060, bs) + bR
	bT = base.I32_rotl(bP+by+(bR^bQ^bS)+1272893353, cG) + bS
	bU = base.I32_rotl(bC+bQ+(bS^bR^bT)-155497632, bx) + bT
	bV = base.I32_rotl(bR+bF+(bS^bT^bU)-1094730640, cH) + bU
	bW = base.I32_rotl(bS+bI+(bV^(bT^bU))+681279174, bs) + bV
	bX = base.I32_rotl(bT+br+(bV^bU^bW)-358537222, cG) + bW
	bY = base.I32_rotl(bw+bU+(bW^bV^bX)-722521979, bx) + bX
	bZ = base.I32_rotl(bV+bB+(bW^bX^bY)+76029189, cH) + bY
	b0 = base.I32_rotl(bW+bE+(bZ^(bX^bY))-640364487, bs) + bZ
	b1 = base.I32_rotl(bX+bH+(bZ^bY^b0)-421815835, cG) + b0
	b2 = base.I32_rotl(bK+bY+(b0^bZ^b1)+530742520, bx) + b1
	b3 = base.I32_rotl(bZ+bu+(b0^b1^b2)-995338651, cH) + b2
	i = -1
	cI = 6
	b4 = base.I32_rotl(b0+br+(b3|(b1^i)^b2)-198630844, cI) + b3
	cJ = 10
	b5 = base.I32_rotl(b1+bC+(b4|(b2^i)^b3)+1126891415, cJ) + b4
	cK = 15
	b6 = base.I32_rotl(bJ+b2+(b5|(b3^i)^b4)-1416354905, cK) + b5
	cL = 21
	b7 = base.I32_rotl(b3+bA+(b6|(b4^i)^b5)-57434055, cL) + b6
	b8 = base.I32_rotl(b4+bH+(b7|(b5^i)^b6)+1700485571, cI) + b7
	b9 = base.I32_rotl(b5+bw+(b8|(b6^i)^b7)-1894986606, cJ) + b8
	ca = base.I32_rotl(bF+b6+(b9|(b7^i)^b8)-1051523, cK) + b9
	cb = base.I32_rotl(b7+bt+(ca|(b8^i)^b9)-2054922799, cL) + ca
	cc = base.I32_rotl(b8+bD+(cb|(b9^i)^ca)+1873313359, cI) + cb
	cd = base.I32_rotl(b9+bK+(cc|(ca^i)^cb)-30611744, cJ) + cc
	ce = base.I32_rotl(bB+ca+(cd|(cb^i)^cc)-1560198380, cK) + cd
	cf = base.I32_rotl(cb+bI+(ce|(cc^i)^cd)+1309151649, cL) + ce
	cg = base.I32_rotl(cc+by+(cf|(cd^i)^ce)-145523070, cI) + cf
	cM = base.I32_rotl(cd+bG+(cg|(ce^i)^cf)-1120210379, cJ) + cg
	c4 = base.I32_rotl(bu+ce+(cM|(cf^i)^cg)+718787259, cK) + cM
	dz = n + c4 + base.I32_rotl(cf+bE+(c4|(cg^i)^cM)-343485551, cL)
	dA = c4 + S
	dB = cM + bq
	dC = cg + c3
	dD = -64
	dE = g - dD
	dF = dx + dD
	if dF != 0 {
		g = dE
		dx = dF
		n = dz
		S = dA
		bq = dB
		c3 = dC
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dC
	dG = dE
	c5 = bp & 63
D:
	if c5 == 0 {
		goto d
	}
	base.MemoryCopy(m, cX, dG, c5)
d:
	dH = Fn9240(m, aw, c+176, 1024)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if 0 < dH {
		k = dH
		goto y
	}
	goto o
z:
	do = cZ + cX
	ax = 64 - cZ
	if uint32(k) < uint32(ax) {
		goto E
	}
	if ax != 0 {
		goto F
	}
G:
	d = c + 8
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = cX
	dp = 64
	l = d7
	o = d6
	ay = d5
	c0 = d8
H:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = az
	aA = 4
	aB = *(*int32)(unsafe.Add(a, uint32(f+aA)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aC
	aD = 12
	aE = *(*int32)(unsafe.Add(a, uint32(f+aD)))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aE
	aF = 16
	aG = *(*int32)(unsafe.Add(a, uint32(f+aF)))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aG
	aH = 20
	aI = *(*int32)(unsafe.Add(a, uint32(f+aH)))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f+40)))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f+44)))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f+48)))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f+52)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f+56)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f+60)))
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = aS
	cl = 7
	p = base.I32_rotl(az+(c0+(l&(o^ay)^ay))-680876936, cl) + l
	q = base.I32_rotl(ay+aB+(p&(l^o)^o)-389564586, aD) + p
	cm = 17
	r = base.I32_rotl(o+aC+(q&(p^l)^l)+606105819, cm) + q
	cn = 22
	s = base.I32_rotl(l+aE+(r&(p^q)^p)-1044525330, cn) + r
	t = base.I32_rotl(p+aG+(s&(q^r)^q)-176418897, cl) + s
	u = base.I32_rotl(q+aI+(t&(s^r)^r)+1200080426, aD) + t
	v = base.I32_rotl(aJ+r+(u&(s^t)^s)-1473231341, cm) + u
	w = base.I32_rotl(s+aK+(v&(t^u)^t)-45705983, cn) + v
	x = base.I32_rotl(t+aL+(w&(u^v)^u)+1770035416, cl) + w
	y = base.I32_rotl(u+aM+(x&(w^v)^v)-1958414417, aD) + x
	z = base.I32_rotl(aN+v+(y&(w^x)^w)-42063, cm) + y
	A = base.I32_rotl(w+aO+(z&(x^y)^x)-1990404162, cn) + z
	B = base.I32_rotl(x+aP+(A&(y^z)^y)+1804603682, cl) + A
	aT = base.I32_rotl(y+aQ+(B&(A^z)^z)-40341101, aD) + B
	C = base.I32_rotl(aR+z+(aT&(A^B)^A)-1502002290, cm) + aT
	D = base.I32_rotl(A+aS+(C&(B^aT)^B)+1236535329, cn) + C
	co = 5
	E = base.I32_rotl(B+aB+((D^C)&aT^C)-165796510, co) + D
	cp = 9
	F = base.I32_rotl(aT+aJ+((E^D)&C^D)-1069501632, cp) + E
	cq = 14
	G = base.I32_rotl(aO+C+((F^E)&D^E)+643717713, cq) + F
	H = base.I32_rotl(D+az+((F^G)&E^F)-373897302, aH) + G
	I = base.I32_rotl(E+aI+((H^G)&F^G)-701558691, co) + H
	J = base.I32_rotl(F+aN+((I^H)&G^H)+38016083, cp) + I
	K = base.I32_rotl(aS+G+((J^I)&H^I)-660478335, cq) + J
	L = base.I32_rotl(H+aG+((J^K)&I^J)-405537848, aH) + K
	N = base.I32_rotl(I+aM+((L^K)&J^K)+568446438, co) + L
	O = base.I32_rotl(J+aR+((N^L)&K^L)-1019803690, cp) + N
	P = base.I32_rotl(aE+K+((O^N)&L^N)-187363961, cq) + O
	Q = base.I32_rotl(L+aL+((O^P)&N^O)+1163531501, aH) + P
	R = base.I32_rotl(N+aQ+((Q^P)&O^P)-1444681467, co) + Q
	aU = base.I32_rotl(O+aC+((R^Q)&P^Q)-51403784, cp) + R
	cr = base.I32_rotl(aK+P+((aU^R)&Q^R)+1735328473, cq) + aU
	dq = aU ^ cr
	aV = base.I32_rotl(Q+aP+(R&dq^aU)-1926607734, aH) + cr
	aW = base.I32_rotl(R+aI+(dq^aV)-378558, aA) + aV
	cs = 11
	aX = base.I32_rotl(aU+aL+(aV^cr^aW)-2022574463, cs) + aW
	aY = base.I32_rotl(aO+cr+(aW^aV^aX)+1839030562, aF) + aX
	ct = 23
	aZ = base.I32_rotl(aV+aR+(aW^aX^aY)-35309556, ct) + aY
	a0 = base.I32_rotl(aW+aB+(aZ^(aX^aY))-1530992060, aA) + aZ
	a1 = base.I32_rotl(aX+aG+(aZ^aY^a0)+1272893353, cs) + a0
	a2 = base.I32_rotl(aK+aY+(a0^aZ^a1)-155497632, aF) + a1
	a3 = base.I32_rotl(aZ+aN+(a0^a1^a2)-1094730640, ct) + a2
	a4 = base.I32_rotl(a0+aQ+(a3^(a1^a2))+681279174, aA) + a3
	a5 = base.I32_rotl(a1+az+(a3^a2^a4)-358537222, cs) + a4
	a6 = base.I32_rotl(aE+a2+(a4^a3^a5)-722521979, aF) + a5
	a7 = base.I32_rotl(a3+aJ+(a4^a5^a6)+76029189, ct) + a6
	a8 = base.I32_rotl(a4+aM+(a7^(a5^a6))-640364487, aA) + a7
	a9 = base.I32_rotl(a5+aP+(a7^a6^a8)-421815835, cs) + a8
	ba = base.I32_rotl(aS+a6+(a8^a7^a9)+530742520, aF) + a9
	bb = base.I32_rotl(a7+aC+(a8^a9^ba)-995338651, ct) + ba
	h = -1
	cu = 6
	bc = base.I32_rotl(a8+az+(bb|(a9^h)^ba)-198630844, cu) + bb
	cv = 10
	bd = base.I32_rotl(a9+aK+(bc|(ba^h)^bb)+1126891415, cv) + bc
	cw = 15
	be = base.I32_rotl(aR+ba+(bd|(bb^h)^bc)-1416354905, cw) + bd
	cx = 21
	bf = base.I32_rotl(bb+aI+(be|(bc^h)^bd)-57434055, cx) + be
	bg = base.I32_rotl(bc+aP+(bf|(bd^h)^be)+1700485571, cu) + bf
	bh = base.I32_rotl(bd+aE+(bg|(be^h)^bf)-1894986606, cv) + bg
	bi = base.I32_rotl(aN+be+(bh|(bf^h)^bg)-1051523, cw) + bh
	bj = base.I32_rotl(bf+aB+(bi|(bg^h)^bh)-2054922799, cx) + bi
	bk = base.I32_rotl(bg+aL+(bj|(bh^h)^bi)+1873313359, cu) + bj
	bl = base.I32_rotl(bh+aS+(bk|(bi^h)^bj)-30611744, cv) + bk
	bm = base.I32_rotl(aJ+bi+(bl|(bj^h)^bk)-1560198380, cw) + bl
	bn = base.I32_rotl(bj+aQ+(bm|(bk^h)^bl)+1309151649, cx) + bm
	bo = base.I32_rotl(bk+aG+(bn|(bl^h)^bm)-145523070, cu) + bn
	cy = base.I32_rotl(bl+aO+(bo|(bm^h)^bn)-1120210379, cv) + bo
	c1 = base.I32_rotl(aC+bm+(cy|(bn^h)^bo)+718787259, cw) + cy
	dr = l + c1 + base.I32_rotl(bn+aM+(c1|(bo^h)^cy)-343485551, cx)
	ds = c1 + o
	dt = cy + ay
	du = bo + c0
	dv = -64
	dw = dp + dv
	if dw != 0 {
		f = f - dv
		dp = dw
		l = dr
		o = ds
		ay = dt
		c0 = du
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ds
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = du
	bp = k - ax
	c2 = c + 176 + ax
	goto A
E:
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, do, c+176, k)
	goto d
F:
	base.MemoryCopy(m, do, c+176, ax)
	goto G
B:
	dG = c2
	c5 = bp
	goto D
p:
	dM = cN
	dN = dI
	dO = dK
	goto s
q:
	base.MemoryFill(m, ch+dK, int32(0), cN)
	goto r
t:
	base.MemoryFill(m, ch+dO, int32(0), dP)
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
w:
	av = Fn9466(m)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(av))) = 94489280513
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+32)) = uint8(eI)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	eP = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = eQ
	goto c
}
func Fn7909(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, Q, i, F, v, c, w, x, G, R, S, H, b, T, p, g int32
	var q, I, j, U, V, r, y, W, J, X, K, z, L, d, k, l int32
	var Y, Z, aa, s, A, e, N, n, ab, ac, t, B, ad, C, O, u int32
	var ae, af, f, ag, ah, o, ai, aj, h, ak, P, al, am, D int32
	E = 0
	if l0 == E {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto k
	}
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&64 != 0 {
		D = l0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + 1
	return l0
j:
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	return Q
a:
	return D
b:
	H = i - c
	b = Fn9493(m, 2, H, c&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i<<1 - c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	p = b + 16
	if c != 0 {
		goto m
	}
n:
	g = c + p
	q = w + 16
	if uint32(v) <= uint32(q) {
		u = g
		goto e
	}
	I = 1
	if H&I != 0 {
		goto o
	}
	z = g
	L = q
p:
	if c == i-I {
		u = z
		goto e
	}
	d = z
	k = L
q:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch l - 34 {
	case 0, 5:
		goto f
	case 1, 2, 3, 4:
		s = d
		A = l
		goto d
	default:
	}
	if l == 92 {
		goto f
	}
	if l != 0 {
		s = d
		A = l
		goto d
	}
	Y = 12380
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Y)
	e = d + 2
r:
	N = k + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	switch n - 34 {
	case 0, 5:
		goto s
	case 1, 2, 3, 4:
		t = e
		B = n
		goto g
	default:
	}
	if n == 0 {
		goto t
	}
	if n != 92 {
		t = e
		B = n
		goto g
	}
s:
	ab = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	t = e + 1
	B = ac
g:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(B)
	C = t + 1
u:
	O = k + 2
	if O != v {
		d = C
		k = O
		goto q
	}
	u = C
e:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = u - p
	if 17 <= uint32(af-f) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	D = b
	goto a
k:
	F = l0 + 16
	v = F + i
	c = E
w:
	w = l0 + c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	switch x - 34 {
	case 0, 5:
		goto b
	case 1, 2, 3, 4:
		goto x
	default:
	}
	if x == 0 {
		goto b
	}
	if x == 92 {
		goto b
	}
x:
	G = c + 1
	if uint32(l0+G+16) < uint32(v) {
		c = G
		goto w
	}
	goto l
c:
	return 0
m:
	base.MemoryCopy(m, p, F, c)
	goto n
o:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch j - 34 {
	case 0, 5:
		goto y
	case 1, 2, 3, 4:
		r = g
		y = j
		goto h
	default:
	}
	if j == 0 {
		goto z
	}
	if j != 92 {
		r = g
		y = j
		goto h
	}
y:
	U = 92
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = c + b + 17
	y = V
h:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(y)
	K = r + 1
A:
	z = K
	L = w + 17
	goto p
z:
	W = 92
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	J = c + b
	X = 48
	*(*uint8)(unsafe.Add(a, uint32(J+17))) = uint8(X)
	K = J + 18
	goto A
d:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(A)
	e = s + 1
	goto r
f:
	Z = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = d + 1
	A = aa
	goto d
t:
	ad = 12380
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ad)
	C = e + 2
	goto u
v:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag&64 != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah != 1 {
		goto i
	}
	o = Fn9495(m, b, 1, f, 24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aj & -513
	return o
i:
	h = Fn9490(m, f&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	P = f + 1
	if P != 0 {
		goto B
	}
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		D = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am - 1
	return h
B:
	base.MemoryCopy(m, h+16, p, P)
	goto C
}
func Fn7928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ac, b, u, v, ad, o, ae, af, w, x, ag, p, q, ah, y int32
	var z, ai, aj, A, B, C, D, E, F, G, ak, al, r, am, H, I int32
	var l, J, K, g, L, n, an, h, N, ao, i, ap, O, aq, ar, P int32
	var as, at, Q, au, R, S, T, U, s, V, av, W, aw, t, X, ax int32
	var ay, Y, e, f, d, az, aA, aB, Z, aC, aD, aE, aF, aG, c, aa int32
	var aH, j, aI, ab, aJ int32
	k = 0
	ac = m.G0
	b = ac - 1296
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto i
	}
	o = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 6 {
		goto j
	}
	w = 1
	x = Fn9547(m, o, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if x != 0 {
		p = x
		goto d
	}
	A = o
	B = w
	C = 4
k:
	D = 9
	E = A
	F = C
	G = B
l:
	Fn9530(m, D, G, 0, F, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.G0 = b + 1296
	return
e:
	I = 0
	base.MemoryFill(m, b+272, I, int32(1024))
	l = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if l == I {
		goto f
	}
	J = l & 3
	K = p + 16
	if 4 <= uint32(l) {
		goto m
	}
	U = K
n:
	s = U
	V = J
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = b + 272 + av<<2
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + t
	X = V - t
	if X != 0 {
		s = s + t
		V = X
		goto o
	}
f:
	if uint32(H) <= 2 {
		goto p
	}
q:
	Y = 0
	e = b + 272
	f = Y
	d = Y
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)+268))
	switch az {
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
	default:
		c = d
	}
b:
	aa = f + 1
	if aa != 256 {
		e = e + 4
		f = aa
		d = c
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if 1 < uint32(aH-3) {
		goto c
	}
	j = Fn9490(m, c&-8+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ab = j + 16
	if c != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+c))) = uint8(aJ)
	goto c
g:
	if uint32(r) < 5 {
		H = r
		goto e
	}
	Fn9538(m, 2, 9238379, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
z:
	al = *(*int32)(unsafe.Add(a, uint32(b)+268))
	r = al
	goto g
i:
	v = 1
	Fn9529(m, v, 2)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		D = v
		E = k
		F = k
		G = k
		goto l
	}
a:
	return
d:
	if u == 1 {
		H = 0
		goto e
	}
	q = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 4 {
		goto A
	}
	z = 2
	ai = Fn9553(m, q, b+268, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto z
	}
	A = q
	B = z
	C = 0
	goto k
j:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	p = af
	goto d
A:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = y
	r = y
	goto g
m:
	g = K
	L = l & -4
B:
	n = b + 272
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = 2
	N = n + an<<(uint(h)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + i
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
	O = n + ap<<(uint(h)%32)
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + i
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g+h))))
	P = n + ar<<(uint(h)%32)
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = as + i
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	Q = n + at<<(uint(h)%32)
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + i
	R = 4
	S = g + R
	T = L - R
	if T != 0 {
		g = S
		L = T
		goto B
	}
	if J == 0 {
		goto f
	}
	U = S
	goto n
p:
	ax = Fn11261(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	goto q
h:
	c = d + 1
	goto b
w:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG != 0 {
		c = d
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(f)
	goto h
v:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF == 0 {
		c = d
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(f)
	goto h
u:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD != 0 {
		c = d
		goto b
	}
	Fn9585(m, l1, f, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = d
	goto b
t:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z == 0 {
		c = d
		goto b
	}
	Fn9585(m, l1, f, Z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = d
	goto b
s:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9585(m, l1, f, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = d
	goto b
x:
	base.MemoryCopy(m, ab, b, c)
	goto y
}
func Fn7938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, Z, b, p, C, aa, q, ab, ac, D, E, ad, g, r, ae, af int32
	var F, ag, ah, s, G, H, I, ai, J, t, aj, d, o, ak, K, al int32
	var am, an, L, N, ao, ap, O, k, u, aq, ar, as, l, v, at, au int32
	var P, Q, h, c, i, R, av, w, S, x, aw, T, f, ax, ay, n int32
	var j, U, V, az, W, X, Y, y, z, A, B, aA int32
	e = 0
	Z = m.G0
	b = Z - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-4) <= 4294967292 {
		goto o
	}
	q = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 6 {
		goto p
	}
	D = 1
	E = Fn9547(m, q, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if E != 0 {
		g = E
		goto h
	}
	y = 9
	z = q
	A = D
	B = 4
i:
	Fn9530(m, y, A, 0, B, z)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = b + 272
	return
j:
	y = W
	z = X
	A = Y
	B = 0
	goto i
o:
	C = 1
	Fn9529(m, C, 3)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		W = C
		X = e
		Y = e
		goto j
	}
a:
	return
h:
	if p == 1 {
		goto k
	}
	r = l0 - -64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae == 4 {
		goto q
	}
	F = 2
	ag = Fn9553(m, r, b+12, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto l
	}
	W = 9
	X = r
	Y = F
	goto j
p:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	g = ac
	goto h
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch ak {
	case 0:
		goto r
	case 1, 2:
		goto s
	default:
	}
	Fn9538(m, 2, 8782021, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
k:
	d = e
	o = 0
	goto c
l:
	if p != 3 {
		goto k
	}
	s = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G != 6 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J != 0 {
		t = J
		goto m
	}
	d = e
	o = 0
	goto c
q:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	goto l
m:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d = t + 16
	o = aj
	goto c
t:
	if G == 1 {
		d = e
		o = 0
		goto c
	}
	H = 3
	I = Fn9547(m, s, H)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if I != 0 {
		t = I
		goto m
	}
	y = 9
	z = s
	A = H
	B = 5
	goto i
n:
	if d != 0 {
		goto u
	}
	O = N
v:
	k = g + 16
	u = O + k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	switch aq - 39 {
	case 0:
		goto w
	default:
		l = k
	case 6:
		goto x
	}
f:
	v = u - 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if at == 45 {
		goto y
	}
	h = u
z:
	if uint32(l) < uint32(h) {
		goto A
	}
	V = e
B:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto b
s:
	am = Fn11261(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L == 0 {
		goto b
	}
	N = L
	goto n
r:
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K != 0 {
		N = K
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
u:
	Fn7836(m, d, o, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = ap
	goto v
d:
	l = g + 17
	goto f
x:
	if d == 0 {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if as != 0 {
		l = k
		goto f
	}
	goto d
w:
	if d == 0 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if ar == 0 {
		goto d
	}
	l = k
	goto f
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if au != 0 {
		goto C
	}
	P = v
D:
	if d != 0 {
		goto E
	}
	Q = v
F:
	h = Q
	goto z
C:
	P = u
	goto D
E:
	Q = P
	goto F
A:
	c = l
	i = e
G:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != 0 {
		goto H
	}
I:
	if uint32(h) <= uint32(c) {
		goto J
	}
	w = 0
K:
	S = w + c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32(x|32-97) < 26 {
		goto g
	}
	if d != 0 {
		goto L
	}
M:
	switch x - 39 {
	case 0, 6:
		goto g
	default:
		f = S
	}
N:
	if uint32(f) <= uint32(c) {
		n = f
		j = i
		goto e
	}
	switch R - 1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	n = f
	j = i + 1
e:
	U = n + 1
	if uint32(U) < uint32(h) {
		c = U
		i = j
		goto G
	}
	V = j
	goto B
H:
	av = *(*int32)(unsafe.Add(a, _consts[84]))
	if av != 0 {
		goto b
	}
	goto I
J:
	n = c
	j = i
	goto e
Q:
	f = h
	goto N
g:
	T = w + 1
	if h-c != T {
		w = T
		goto K
	}
	goto Q
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+x))))
	if aw != 0 {
		goto g
	}
	goto M
P:
	Fn9590(m, l1, c-k, c, f-c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = f
	j = i
	goto e
O:
	Fn9598(m, l1, c, f-c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = f
	j = i
	goto e
}
func Fn8392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, E, b, F, G, H, q, k, i, r, s, I, t, J, u, v int32
	var K, l, L, N, w, x, O, P, Q, f, R, S, T, n, U, V int32
	var W, X, Y, Z, aa, y, ab, ac, ad, c, ae, af, o, ag, ah, z int32
	var ai, aj, A, j, ak, h, al, am, an, ao, ap, e, B, aq, ar, as int32
	var g, C, at, D, au, p, av, aw, ax, ay, az int32
	_, _, _, _, _ = S, U, W, Y, aa
	d = 0
	E = m.G0
	b = E - 4160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 4148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 4140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 4156
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4144
	G = Fn9565(m, F, 8720041, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if q != 8 {
		l = d
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = k - 16
	r = k - 12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t != 0 {
		goto h
	}
i:
	u = k - 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		l = i
		goto d
	}
	Fn12893(m, v)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	l = i
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	if L == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	if w != 0 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	f = Fn1159(m, Q, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
n:
	if l3 != 0 {
		goto o
	}
	D = 0
	Fn8929(m, D, 2, 8999046, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 4160
	return
a:
	return
f:
	Fn12661(m, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto g
h:
	Fn12818(m, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto i
j:
	Fn9543(m, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
p:
	Fn9538(m, 2, 8763125, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
k:
	x = Fn12247(m, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x == 0 {
		goto p
	}
	Fn12251(m, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
q:
	if q != 8 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	S = 25697564
	T = *(*int32)(unsafe.Add(a, _consts[90]))
	n = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = n
	U = 25697552
	V = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = n
	W = 25697568
	X = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = n
	Y = 25697572
	Z = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	aa = 25697560
	y = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	ad = m.G0
	c = ad - 32
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, _consts[95]))
	if ae != 0 {
		goto s
	}
	z = Fn12665(m, f, 0, 8, c+28)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if z != 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = aj
u:
	j = Fn12810(m, A, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if j == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ao | 1
	e = j
c:
	m.G0 = c + 32
	B = 0
	if e == B {
		g = B
		goto e
	}
	aq = Fn12839(m, e, 0, ab, ac)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 <= aq {
		g = e
		goto e
	}
	Fn12818(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = 0
e:
	*(*int32)(unsafe.Add(a, _consts[90])) = T
	*(*int32)(unsafe.Add(a, _consts[91])) = V
	*(*int32)(unsafe.Add(a, _consts[92])) = X
	*(*int32)(unsafe.Add(a, _consts[93])) = Z
	*(*int32)(unsafe.Add(a, _consts[94])) = y
	if y == 0 {
		goto w
	}
x:
	if g != 0 {
		goto q
	}
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn12817(m, z, 8566961, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = d
	goto c
s:
	af = *(*int32)(unsafe.Add(a, _consts[95]))
	o = m.T0[af].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	if o != 0 {
		A = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	Fn12817(m, 1524, 8566979, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = d
	goto c
v:
	h = 0
	Fn12269(m, h, h, h, 1, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn12661(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = h
	goto c
w:
	*(*int32)(unsafe.Add(a, _consts[96])) = 1
	goto x
o:
	C = 0
	Fn11878(m, C, 8999046, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
r:
	p = 0
	av = Fn9575(m, l1, l2, p, p, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(ay-16))) = g
		goto b
	}
	Fn12818(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, w, Y, Z, c, aa, n, o, g, ab, ac, ad, x, ae, y int32
	var z, af, A, B, p, q, ag, r, h, ah, ai, aj, C, ak, D, E int32
	var al, F, G, s, t, am, u, an, ao, H, ap, i, I, J, K, aq int32
	var v, ar, as, L, at, j, N, O, P, au, k, av, aw, l, ax, Q int32
	var R, S, ay, az, d, aA, aB, T, aC, aD, aE, U, V, aF, aG, aH int32
	var aI, aJ, e, aK, aL, aM, aN, aO, aP, aQ, W, aR, aS, aT, f int32
	var aU, aV, aW, aX, aY int64
	_, _, _, _, _ = Y, ac, ai, an, ar
	X = m.G0
	b = X - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	if l1&1 != 0 {
		goto j
	}
	if l1&2 != 0 {
		v = 10
		goto d
	}
	if l1&4 != 0 {
		u = 9
		goto e
	}
k:
	l = Fn8661(m, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l != 0 {
		goto l
	}
	Q = 9357320
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 0 {
		goto n
	}
	S = 9357320
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	ay = Fn11852(m, b+20, 0, 8564261, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l != 0 {
		goto r
	}
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	e = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, U, ay)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9443(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l1&6 == 0 {
		f = e
		goto b
	}
	if e == 0 {
		f = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 1064 {
		f = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aR = *(*int32)(unsafe.Add(a, uint32(W)+556))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32, int32, int32, int32))(m, W, 2054, 9210829, 8918122)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = e
b:
	m.G0 = b + 32
	return f
c:
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(k+av)+16)) = uint8(aw)
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	P = j + O
	au = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(P)+24)) = uint16(au)
	aY = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = aY
	k = j
	goto c
d:
	ar = Fn11745(m, b+24, v, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = L
	N = v
	O = at
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	K = i + I
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	*(*uint8)(unsafe.Add(a, uint32(K)+24)) = uint8(aq)
	aX = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = aX
	k = i
	goto c
e:
	an = Fn11745(m, b+24, u, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = H
	I = ap
	J = u
	goto g
h:
	t = s + 9
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(t) < uint32(am) {
		i = G
		I = s
		J = t
		goto g
	}
	u = t
	goto e
u:
	h = r + 2
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ah) <= uint32(h) {
		goto v
	}
	D = c
	E = r
w:
	al = 8236
	*(*uint16)(unsafe.Add(a, uint32(E+D)+16)) = uint16(al)
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	G = F
	s = h
	goto h
j:
	w = 24
	Y = Fn11745(m, b+w, w, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24
	n = c + aa
	aU = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = aW
	if l1&2 != 0 {
		goto x
	}
	if l1&4 == 0 {
		k = c
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto u
	}
	G = c
	s = 0
	goto h
a:
	return 0
x:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto y
	}
	B = c
	p = 0
z:
	q = p + 10
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(q) < uint32(ag) {
		j = B
		N = q
		O = p
		goto f
	}
	v = q
	goto d
y:
	g = o + 2
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ab) <= uint32(g) {
		goto A
	}
	y = c
	z = o
B:
	af = 8236
	*(*uint16)(unsafe.Add(a, uint32(y+z)+16)) = uint16(af)
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	B = A
	p = g
	goto z
A:
	ac = Fn11745(m, b+24, g, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = x
	z = ae
	goto B
v:
	ai = Fn11745(m, b+24, h, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = C
	E = ak
	goto w
l:
	Q = l
	goto m
n:
	S = R + 16
	goto o
p:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aA&64 != 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto i
	}
	Fn9443(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto q
r:
	aD = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[aD].(func(*base.Module, int32))(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aF = *(*int32)(unsafe.Add(a, uint32(V)+556))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.T0[aG].(func(*base.Module, int32, int32, int32, int32))(m, V, 2008, 9210829, 8397365)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = 1
	goto b
}
func Fn8663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, i, d, au, av, aw, B, ax, C, D, ay, E, F, j, k int32
	var az, l, aA, aB, G, aC, H, I, J, K, aD, e, n, f, aE, aF int32
	var aG, L, aH, N, O, aI, P, Q, o, p, aJ, q, aK, aL, R, aM int32
	var S, T, U, V, aN, W, aO, b, r, g, aP, aQ, aR, X, aS, Y int32
	var Z, aT, aa, ab, s, t, aU, u, aV, aW, ac, aX, ad, ae, af, ag int32
	var aY, aZ, v, h, a0, a1, a2, ah, a3, ai, aj, a4, ak, al, w, x int32
	var a5, y, a6, a7, am, a8, an, ao, ap, aq, a9, ba, z, ar, as, at int32
	var bb int32
	var bc, bd, be int64
	_, _, _, _, _, _, _, _ = av, aA, aF, aK, aQ, aV, a1, a6
	A = 0
	switch l2&3 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l2&12 - 4 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
	if b == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = b
	at = ba
j:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(as+at)+16)) = uint8(bb)
i:
	return
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = W
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		goto l
	}
	f = n + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aE) <= uint32(f) {
		goto m
	}
	N = n
	O = e
n:
	aI = 32
	*(*uint8)(unsafe.Add(a, uint32(N+O)+16)) = uint8(aI)
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = f
	Q = P
	o = f
o:
	p = o + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(p) < uint32(aJ) {
		S = p
		T = Q
		U = o
		goto p
	}
	q = p
q:
	aK = Fn11745(m, l1, q, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = q
	T = R
	U = aM
p:
	V = T + U
	aN = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = aN
	bd = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = bd
	W = S
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto s
	}
	d = i + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(au) <= uint32(d) {
		goto t
	}
	C = i
	D = c
u:
	ay = 32
	*(*uint8)(unsafe.Add(a, uint32(C+D)+16)) = uint8(ay)
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d
	F = E
	j = d
v:
	k = j + 9
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < uint32(az) {
		H = k
		I = F
		J = j
		goto w
	}
	l = k
x:
	aA = Fn11745(m, l1, l, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = l
	I = G
	J = aC
w:
	K = I + J
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	*(*uint8)(unsafe.Add(a, uint32(K)+24)) = uint8(aD)
	bc = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = bc
	W = H
	goto b
r:
	l = 9
	goto x
s:
	F = c
	j = A
	goto v
t:
	av = Fn11745(m, l1, d, 0)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l1)))
		ax = *(*int32)(unsafe.Add(a, uint32(B)+12))
		C = ax
		D = B
		goto u
	}
a:
	return
k:
	q = 12
	goto q
l:
	Q = e
	o = A
	goto o
m:
	aF = Fn11745(m, l1, f, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = aH
	O = L
	goto n
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = z
	as = ar
	at = z
	goto j
h:
	if b == 0 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto z
	}
	h = v + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a0) <= uint32(h) {
		goto A
	}
	ai = b
	aj = v
B:
	a4 = 32
	*(*uint8)(unsafe.Add(a, uint32(aj+ai)+16)) = uint8(a4)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	al = ak
	w = h
C:
	x = w + 10
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(x) < uint32(a5) {
		an = al
		ao = x
		ap = w
		goto D
	}
	y = x
E:
	a6 = Fn11745(m, l1, y, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = am
	ao = y
	ap = a8
D:
	aq = an + ap
	a9 = int32(*(*uint16)(unsafe.Add(a, _consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(aq)+24)) = uint16(a9)
	be = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = be
	z = ao
	goto c
g:
	if b == 0 {
		goto F
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto G
	}
	g = r + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aP) <= uint32(g) {
		goto H
	}
	Y = b
	Z = r
I:
	aT = 32
	*(*uint8)(unsafe.Add(a, uint32(Z+Y)+16)) = uint8(aT)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = g
	ab = aa
	s = g
J:
	t = s + 7
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(t) < uint32(aU) {
		ad = ab
		ae = t
		af = s
		goto K
	}
	u = t
L:
	aV = Fn11745(m, l1, u, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ac
	ae = u
	af = aX
K:
	ag = ad + af
	aY = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(ag)+19)) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aZ
	z = ae
	goto c
F:
	u = 7
	goto L
G:
	ab = b
	s = 0
	goto J
H:
	aQ = Fn11745(m, l1, g, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = aS
	goto I
y:
	y = 10
	goto E
z:
	al = b
	w = 0
	goto C
A:
	a1 = Fn11745(m, l1, h, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = ah
	aj = a3
	goto B
}
func Fn8749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, c, g, w, e, d, N, O, x, P, Q, R, S, b, y, T int32
	var U, V, z, W, X, Y, j, A, Z, aa, ab, ac, ad, k, B, l int32
	var C, ae, af, ag, ah, n, D, ai, aj, E, ak, al, am, an, ao, F int32
	var ap, aq, ar, G, H, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, I, h, aH, i, aI, aJ, J, aK, aL, aM, aN, o int32
	var p, q, aO, r, aP, aQ, s, K, t, u, v, aR, aS, aT, f int32
	var aU, aV, aW, aX, aY int64
	L = m.G0
	c = L - 32
	m.G0 = c
	g = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(w)+60))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		f = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		f = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(O) <= 4 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if b == 0 {
		f = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+80))
	T = *(*int32)(unsafe.Add(a, uint32(y)+556))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.T0[U].(func(*base.Module, int32))(m, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+128))
	W = *(*int32)(unsafe.Add(a, uint32(z)+556))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.T0[X].(func(*base.Module, int32))(m, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	aa = *(*int32)(unsafe.Add(a, uint32(j)+852))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	aU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, j, c+A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 1 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aj
	E = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+24))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.T0[al].(func(*base.Module, int32))(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	F = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aq != 0 {
		goto e
	}
	if l1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, d, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if I != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[114]))
	if h == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if aH == 42 {
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(h)+344))
	*(*int64)(unsafe.Add(a, uint32(h)+344)) = aW + 1
c:
	if I == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+780))
	if i == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI == 42 {
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(i)+344))
	*(*int64)(unsafe.Add(a, uint32(i)+344)) = aX + 1
d:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aJ)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aY = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = aY + 1
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	s = aK
	K = aF
	t = aM
	u = aN
	v = aL
j:
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8580(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = D
	f = K
b:
	m.G0 = c + 32
	return f
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+128))
	P = *(*int32)(unsafe.Add(a, _consts[115]))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+556))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32, int32, int32, int32))(m, x, 2014, 9210829, P)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		f = g
		goto b
	}
a:
	return 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+80))
	B = *(*int32)(unsafe.Add(a, uint32(k)+556))
	l = *(*int32)(unsafe.Add(a, uint32(j)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l)+520))
	if C != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	m.T0[ag].(func(*base.Module, int32))(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 1
	goto b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[ae].(func(*base.Module, int32, int32, int32, int32))(m, k, C, l+513, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 1
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)+40))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aO)
	r = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(aP)+56)) = uint8(aQ)
	s = q
	K = F
	t = r
	u = o
	v = p
	goto j
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au = *(*int32)(unsafe.Add(a, uint32(d)+716))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+52)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+780))
	ax = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, H+32, G, as, at, av, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8580(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = D
	f = 1
	goto b
}
func Fn9048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, g, f, ab, ac, c, ad, r, s, ae, af, ag, b, ah, t int32
	var u, v, w, x, ai, y, aj, h, z, A, B, C, D, E, i, F int32
	var ak, j, al, G, d, am, an, k, l, H, I, J, K, L, N, O int32
	var P, Q, R, ao, n, S, o, T, e, U, V, ap, W, aq, ar, as int32
	var X, at, Y, au int32
	var Z, aa int64
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = p + q
	if 2147483646 < uint32(p) {
		goto a
	}
	if 2147483646 < uint32(q) {
		goto a
	}
	f = g + 2
	if 1073741823 <= uint32(f) {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = base.I64_extend_i32_u(f) << 2
	if int64(uint64(Z)>>32) != 0 {
		goto j
	}
	ac = Fn28047(m, ab, base.I32_wrap_i64(Z))
	a = m.M
	c = ac
k:
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ad != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto b
	}
	s = r << 2
	if s == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), s)
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ae&64 != 0 {
		goto l
	}
m:
	i = 0
n:
	F = i + 2
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0+i))))
	if ak != 0 {
		i = F
		goto n
	}
	j = F >> 1
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = j + al
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	d = Fn28044(m, j)
	a = m.M
	if d != 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = an
	P = am
p:
	Q = 2
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c+O<<(uint(Q)%32)+P<<(uint(Q)%32)))) = R
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ao&32 == R {
		n = d
		goto c
	}
	if uint32(G+f<<2) < 65537 {
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	return -1
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(o) < uint32(g) {
		goto q
	}
f:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn28045(m, at)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Y
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn28045(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Y
	return -1
j:
	*(*int32)(unsafe.Add(a, _consts[116])) = 48
	c = 0
	goto k
c:
	if n != 0 {
		goto r
	}
	S = -1
s:
	return S
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aa = base.I64_extend_i32_u(f) << 2
	if int64(uint64(aa)>>32) != 0 {
		goto t
	}
	ag = Fn28047(m, af, base.I32_wrap_i64(aa))
	a = m.M
	b = ag
u:
	if b == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ah != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto d
	}
	u = t << 2
	if u == 0 {
		goto d
	}
	base.MemoryFill(m, b, int32(0), u)
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b
	if l3 == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = ai + 144
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if aj&32 == 0 {
		goto g
	}
	if uint32(y) < 65536 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	return -1
t:
	*(*int32)(unsafe.Add(a, _consts[116])) = 48
	b = 0
	goto u
h:
	E = 2
	*(*int32)(unsafe.Add(a, uint32(b+C<<(uint(E)%32)+D<<(uint(E)%32)+4))) = 0
	goto m
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = 2
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b+v<<(uint(w)%32)+x<<(uint(w)%32)))) = 0
	C = v
	D = x
	goto h
g:
	h = Fn28044(m, 144)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = 2
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b+z<<(uint(A)%32)+B<<(uint(A)%32)))) = h
	if h != 0 {
		base.MemoryCopy(m, h, l3, int32(144))
		C = z
		D = B
		goto h
	}
	n = 0
	goto c
w:
	Fn28045(m, d)
	a = m.M
	return -1
o:
	k = l0
	l = 0
x:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(H)
	if H == 0 {
		goto y
	}
	I = l + 1
	if I != j {
		k = k + 2
		l = I
		goto x
	}
	goto w
y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = 2
	*(*int32)(unsafe.Add(a, uint32(c+L<<(uint(N)%32)+J<<(uint(N)%32)))) = d
	O = L
	P = K
	goto p
r:
	S = 0
	goto s
q:
	T = g - o
	e = o << 2
z:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if U == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+U)))
	if V == 0 {
		goto i
	}
	Fn28045(m, V)
	a = m.M
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ap&64 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+W)))
	if aq == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar+e)))
	Fn28045(m, as)
	a = m.M
e:
	X = T - 1
	if X != 0 {
		T = X
		e = e + 4
		goto z
	}
	goto f
	goto f
}
func Fn9103(m *base.Module, l0 int32) {
	a := m.M
	var o, c, p, d, q, r, s, e, b, t, i, j, k, u, v, w int32
	var x, y, z, f, g, A, B, l, h, n, C int32
	var D, E int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto d
	}
	c = l0
e:
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if q == 1 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn9441(m, e&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
	i = b + 16
	if e != 0 {
		goto h
	}
i:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	k = Fn11291(m, 25636648, b, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		goto j
	}
	g = -1
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		h = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		h = g
		goto b
	}
	Fn28045(m, b)
	a = m.M
	h = g
b:
	m.G0 = d + 16
	if h != -1 {
		goto l
	}
c:
	return
d:
	return
f:
	r = *(*int32)(unsafe.Add(a, _consts[70]))
	if r != 0 {
		h = -1
		goto b
	}
	goto g
a:
	return
h:
	base.MemoryCopy(m, i, s, e)
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if v&128 != 0 {
		goto m
	}
	y = Fn9463(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	D = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	g = 0
	goto k
m:
	w = Fn9441(m, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto n
l:
	n = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		c = n
		goto e
	}
	goto c
	goto c
}
func Fn9126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, i, c, Q, b, o, aG, R, aH, aI, S, T, aJ, aK, aL, aM int32
	var p, aN, q, U, C, D, V, aO, r, f, s, aP, aQ, W, X, Y int32
	var aR, Z, aS, aT, aa, aU, ab, E, ac, aV, j, ad, ae, aW, k, F int32
	var t, u, af, ag, ah, g, v, ai, aj, ak, aX, al, am, aY, w, an int32
	var x, ao, y, aZ, ap, a0, aq, a1, ar, a2, G, as, at, H, I, au int32
	var a3, av, aw, a4, z, ax, a5, ay, l, J, K, h, a6, L, a7, a8 int32
	var N, a9, az, ba, A, O, bb, bc, bd, be, B, bf, bg, bh, d, n int32
	var aA, bi, bj, aB, bk, P, bl, bm, bn, bo, bp, bq, aC, e int32
	var br, aD, aE int64
	_, _ = bd, bp
	aF = m.G0
	i = aF - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if b == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b <= aH {
		goto o
	}
	S = b << 3
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aJ&2 != 0 {
		goto p
	}
	aL = Fn9491(m, T, S)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	p = aL
q:
	if p == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	q = aN
	U = p
s:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	D = i + 8
	V = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if V == C {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = C
	f = aO
	s = V - 1
t:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aP&4 != 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = r
	X = aQ
	Y = f + 24
v:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aR == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	if aS != 1 {
		goto g
	}
	aT = 0
	aa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aa + 1
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = 3
	E = aU + aa<<(uint(ab)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(aT)
	ac = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aV = ac<<10&12288 | ac&ab
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(aV)
	if s != 0 {
		goto h
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l3 == 0 {
		k = -1
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 2147481 < aD {
		k = 2147483647
		goto c
	}
	ad = base.I32_wrap_i64(aD) * 1000
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae <= 0 {
		k = ad
		goto c
	}
	aW = base.I32_div_u_s(ae+999999, int32(1000000))
	k = aW + ad
c:
	F = 0
	if b == F {
		goto i
	}
	t = j
	u = 1
w:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 <= af {
		goto x
	}
	if uint32(u) < uint32(b) {
		goto j
	}
i:
	a4 = Fn12033(m, j, b, k)
	a = m.M
	z = a4
k:
	if z < 0 {
		goto y
	}
	l = 0
	if z == l {
		e = l
		goto a
	}
	if b <= 0 {
		e = l
		goto a
	}
	if l2 <= 0 {
		e = l
		goto a
	}
	J = 1
	K = 6
	h = l
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = a6 + K
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if a7 == 0 {
		d = h
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L - 6
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	az = Fn11333(m, a8, a9)
	a = m.M
	if az == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	A = ba
B:
	if A == 0 {
		d = h
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if O&16384 != 0 {
		goto C
	}
	B = l1 + h<<4
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = int32(uint32(O)>>10)&12 | O&3
	d = h + 1
d:
	if J < b {
		goto D
	}
E:
	if d <= 0 {
		e = d
		goto a
	}
	n = l1
	aA = d
F:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = Fn11333(m, bi, bj)
	a = m.M
	if aB == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aB)))
	P = bk
H:
	if P == 0 {
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if bl&32 == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bm == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = Fn9138(m, bn, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
e:
	aC = aA - 1
	if aC != 0 {
		n = n + 16
		aA = aC
		goto F
	}
	e = d
a:
	m.G0 = i + 16
	return e
n:
	o = 0
	if l3 == o {
		e = o
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	if br <= 0 {
		goto I
	}
J:
	R = Fn27774(m, l3)
	a = m.M
	if R != 0 {
		goto K
	}
L:
	e = o
	goto a
I:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG <= 0 {
		e = o
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[116])) = R
	goto L
l:
	e = -1
	goto a
o:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = Q
	U = aI
	goto s
p:
	aK = Fn28047(m, T, S)
	a = m.M
	p = aK
	goto q
b:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto l
u:
	W = r + 1
	X = r
	Y = f + 16
	goto v
h:
	r = W
	f = Y
	s = s - 1
	goto t
g:
	if s == 0 {
		goto f
	}
	goto h
j:
	t = t + 8
	u = u + 1
	goto w
m:
	if ag == ah {
		goto i
	}
	g = Fn28044(m, b<<3)
	a = m.M
	if g != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 48
	z = -1
	goto k
x:
	ag = Fn12040(m, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(b) <= uint32(u) {
		goto m
	}
	if ag != ah {
		goto m
	}
	goto j
M:
	v = 0
	ai = b
N:
	aj = v + g
	aE = *(*int64)(unsafe.Add(a, uint32(j+v)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = aE
	ak = base.I32_wrap_i64(aE)
	if 0 <= ak {
		goto O
	}
P:
	al = ai - 1
	if al != 0 {
		v = v + 8
		ai = al
		goto N
	}
	am = b & 3
	aY = Fn12033(m, g, b, k)
	a = m.M
	if 4 <= uint32(b) {
		goto Q
	}
	as = F
R:
	at = as<<3 | 6
	H = g + at
	I = j + at
	au = am
S:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(a3)
	av = 8
	aw = au - 1
	if aw != 0 {
		H = H + av
		I = I + av
		au = aw
		goto S
	}
T:
	Fn28045(m, g)
	a = m.M
	z = aY
	goto k
O:
	aX = Fn12040(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	goto P
Q:
	w = 0
	an = F
U:
	x = j + w
	ao = 6
	y = w + g
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(y+ao))))
	*(*uint16)(unsafe.Add(a, uint32(x+ao))) = uint16(aZ)
	ap = 14
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(y+ap))))
	*(*uint16)(unsafe.Add(a, uint32(x+ap))) = uint16(a0)
	aq = 22
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(y+aq))))
	*(*uint16)(unsafe.Add(a, uint32(x+aq))) = uint16(a1)
	ar = 30
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(y+ar))))
	*(*uint16)(unsafe.Add(a, uint32(x+ar))) = uint16(a2)
	G = an + 4
	if b&-4 != G {
		w = w + 32
		an = G
		goto U
	}
	if am == 0 {
		goto T
	}
	as = G
	goto R
y:
	ax = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(ax) <= 73 {
		goto V
	}
	ay = 1
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	goto l
V:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[119]))))
	ay = a5
	goto W
A:
	A = 0
	goto B
C:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	bd = Fn9138(m, bb, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	d = h
	goto d
D:
	if d < l2 {
		J = J + 1
		K = K + 8
		h = d
		goto z
	}
	goto E
G:
	P = 0
	goto H
}
func Fn9949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, U, V, x, b, c, k, y, z, A, l, W, B, X, Y, Z int32
	var C, D, aa, ab, h, ac, ad, ae, n, o, E, d, e, p, F, G int32
	var H, q, af, I, ag, ah, ai, J, K, aj, ak, i, al, am, an, r int32
	var s, L, f, g, t, N, O, P, u, ao, Q, ap, aq, ar, R, S int32
	var as, at, j, au, av, aw, v, w int32
	var ax, ay, az int64
	if l2 == 0 {
		goto i
	}
	V = 55
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(V)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(x)
	if x == 1 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(E)
	if E == 1 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(L)
	if L == 1 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	return l0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(T)
	U = 54
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(U)
	goto b
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aa != 6 {
		n = D
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[122]))
	h = m.T0[ab].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ad&64 == 0 {
		n = h
		goto d
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(ae)
	n = h
d:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	o = C + c<<4
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto b
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	C = Z
	goto c
j:
	b = *(*int32)(unsafe.Add(a, _consts[120]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 1
	k = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(c) < uint32(k) {
		goto n
	}
	y = k
	z = k << 4
o:
	A = z + 256
	l = y + 16
	if uint32(l) <= uint32(c) {
		y = l
		z = A
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = l
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	B = Fn9491(m, W, A)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
		C = B
		goto c
	}
a:
	return 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aj != 6 {
		r = K
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[122]))
	i = m.T0[ak].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if am&64 == 0 {
		r = i
		goto f
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+17)) = uint8(an)
	r = i
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	s = J + e<<4
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	goto l
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+124))
	J = ai
	goto e
k:
	d = *(*int32)(unsafe.Add(a, _consts[120]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = e + 1
	p = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(e) < uint32(p) {
		goto p
	}
	F = p
	G = p << 4
q:
	H = G + 256
	q = F + 16
	if uint32(q) <= uint32(e) {
		F = q
		G = H
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = q
	af = *(*int32)(unsafe.Add(a, uint32(d)+124))
	I = Fn9491(m, af, H)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = I
	J = I
	goto e
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as != 6 {
		v = S
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[122]))
	j = m.T0[at].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if av&64 == 0 {
		v = j
		goto h
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(aw)
	v = j
h:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	w = R + g<<4
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	return l0
r:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+124))
	R = ar
	goto g
m:
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = g + 1
	t = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(g) < uint32(t) {
		goto r
	}
	N = t
	O = t << 4
s:
	P = O + 256
	u = N + 16
	if uint32(u) <= uint32(g) {
		N = u
		O = P
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = u
	ao = *(*int32)(unsafe.Add(a, uint32(f)+124))
	Q = Fn9491(m, ao, P)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = Q
	R = Q
	goto g
}
func Fn9972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, ad, b, ae, k, af, q, ag, r, ah, l, ai, aj, s, ak, al int32
	var t, u, v, w, am, an, x, y, ao, z, ap, A, aq, B, n, ar int32
	var C, D, o, as, E, F, G, H, at, I, au, J, av, K, j, L int32
	var N, O, aw, ax, P, Q, R, S, ay, az, T, p, aA, U, V, aB int32
	var aC, aD, aE, e, f, W, aF, X, aG, g, Y, aH, Z, aI, h, aa int32
	var aJ, ab, aK, i, aL, aM, aN, ac, c, aO int32
	d = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	af = *(*int32)(unsafe.Add(a, uint32(k)+308))
	if af == 4 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, _consts[70]))
	x = *(*int32)(unsafe.Add(a, uint32(an)+32))
	if x == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 <= ao {
		goto f
	}
	z = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != z {
		goto j
	}
	n = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar == 6 {
		goto k
	}
	D = 1
	o = Fn9547(m, n, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if o != 0 {
		i = o
		goto c
	}
	E = n
	F = 9
	G = D
	H = 4
l:
	Fn9530(m, F, G, 0, H, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = Fn9967(m, b+4, k, aL, i, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == 0 {
		goto d
	}
	c = ac
	goto e
i:
	q = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != q {
		goto m
	}
	l = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 4 {
		goto n
	}
	s = 1
	ak = Fn9553(m, l, b+8, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		i = 0
		goto c
	}
	t = l
	u = 9
	v = s
o:
	w = 0
	Fn9530(m, u, v, w, w, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
m:
	r = 1
	Fn9529(m, r, r)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		t = d
		u = q
		v = d
		goto o
	}
a:
	return
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	i = 0
	goto c
f:
	I = 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != I {
		goto p
	}
	j = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto q
	}
	if L == 4 {
		goto r
	}
	O = 1
	aw = Fn9560(m, j, b+12, b+8, O)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto s
	}
	P = j
	Q = 9
	R = O
	S = 28
t:
	Fn9530(m, Q, R, 0, S, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	A = 1
	Fn9529(m, A, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	E = B
	F = z
	G = d
	H = B
	goto l
k:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	i = C
	goto c
g:
	V = Fn11648(m, U)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = Fn9967(m, b+4, k, aC, V, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto u
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Y&64 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = aH - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto b
	}
	if Y&128 != 0 {
		goto v
	}
	Fn9443(m, g)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
h:
	if p != 0 {
		i = p
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = aA
	goto g
q:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	p = T
	goto h
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = az
	goto h
p:
	J = 1
	Fn9529(m, J, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = 0
	P = K
	Q = I
	R = d
	S = K
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	U = N
	goto g
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&64 != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto d
	}
	if aa&128 != 0 {
		goto x
	}
	Fn9443(m, h)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto w
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W&64 != 0 {
		c = e
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	X = aF - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		c = e
		goto e
	}
	if W&128 != 0 {
		goto y
	}
	Fn9443(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = e
	goto e
y:
	Fn28045(m, f)
	a = m.M
	c = e
	goto e
v:
	Fn28045(m, g)
	a = m.M
	goto b
x:
	Fn28045(m, h)
	a = m.M
	goto d
}
func Fn10173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, j, P, k, Q, R, b, c, g, S, p, T, q, U, V, r int32
	var h, W, s, X, t, Y, Z, u, v, aa, w, ab, x, e, ac, ad int32
	var y, ae, z, A, af, B, ag, ah, C, D, f, ai, E, l, aj, F int32
	var ak, G, al, am, H, an, ao, ap, I, i, aq, ar, as, at, au, n int32
	var av, J, aw, K, ax, ay, az, o, aA, L, aB, N, aC, aD, aE, d int32
	var aF int32
	_ = as
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Q != 6 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if R != 6 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = v & aa & 512
	if v&64 != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 1 {
		goto e
	}
	if uint32(-25-h) < uint32(g) {
		goto k
	}
	x = g + h
	e = Fn9495(m, c, 1, x, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = ad & -513
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = ae + 1
	if z != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y | w
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + af
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag&64 != 0 {
		d = l1
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C == 0 {
		i = b
		goto c
	}
	d = l1
a:
	return d + 28
k:
	Fn11874(m, 1, 8663818, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = Fn11677(m, l0+ar, k, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if av == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aw - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
f:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aA == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aB - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aE
	goto a
c:
	Fn9443(m, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	d = l1
	goto a
i:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + S
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T&64 != 0 {
		goto n
	}
	q = 262
o:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		d = l1
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	r = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r == 0 {
		i = c
		goto c
	}
	d = l1
	goto a
n:
	q = 6
	goto o
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + W
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X&64 != 0 {
		goto p
	}
	t = 262
q:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y&64 != 0 {
		d = l1
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	u = Z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u == 0 {
		i = b
		goto c
	}
	d = l1
	goto a
p:
	t = 6
	goto q
e:
	D = g + h
	f = Fn9490(m, D&-8+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	E = f + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto r
	}
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = aj + 1
	if F != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w | 22
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 262
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto h
	}
	Fn9443(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
h:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ao&64 != 0 {
		d = l1
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = l1
		goto a
	}
	i = b
	goto c
b:
	return 0
l:
	A = 16
	base.MemoryCopy(m, e+g+A, b+A, z)
	goto m
r:
	base.MemoryCopy(m, E, c+16, l)
	goto s
t:
	base.MemoryCopy(m, E+l, b+16, F)
	goto u
}
func Fn10371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, N, h, n, u, v, w, f, d, O, x, P, Q, R, S int32
	var c, o, T, U, V, W, X, b, Y, Z, aa, ab, ac, y, ad, z int32
	var A, ae, af, B, ag, g, ah, i, ai, j, C, D, aj, ak, e, al int32
	var p, E, am, an, k, ao, ap, aq, ar, l, as, q, at, au, r, F int32
	var av, aw, ax, s, ay, G, az, H, aA, aB, aC, aD, t, aE, I, aF int32
	var J, aG, aH, aI, aJ, aK, aL int32
	_ = aq
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + N
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 7 {
		goto k
	}
	f = h
l:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(O) < 2 {
		goto m
	}
	x = Fn11286(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		g = x
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R - 1
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = S
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10365(m, g, l0+ah, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if C&6 != 0 {
		goto n
	}
	switch C - 1 {
	case 0:
		goto o
	default:
		e = 0
	case 7:
		goto p
	}
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if al != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	E = p + 8
	am = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if am == 0 {
		k = E
		goto g
	}
	Fn10354(m, p, e, l1, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = E
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + au
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if F&65280 == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
h:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aw&6 == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ay == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	H = az - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = m.G0
	m.G0 = aL + 32
	return aK + 56
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aC&6 == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aE == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aF - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 1
	goto b
i:
	if o == 8 {
		goto r
	}
	if uint32(o) <= 2 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + z
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ae != 0 {
		goto t
	}
	Fn10105(m, z, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 25638056
u:
	Fn10362(m, c, B, l1, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
k:
	if n != 10 {
		c = h
		o = n
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = u + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if w != 7 {
		c = v
		o = w
		goto i
	}
	f = v
	goto l
m:
	g = d
	goto c
a:
	return 0
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10361(m, T, l0+U, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
s:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto v
	}
w:
	b = Fn11261(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if Z != 2 {
		g = b
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		g = b
		goto c
	}
	Fn11322(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
v:
	Fn10099(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto w
t:
	B = A
	goto u
n:
	e = l0 + j
	goto d
p:
	D = l0 + j
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aj != 0 {
		e = D
		goto d
	}
	Fn10105(m, j, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = 25638056
	goto d
o:
	e = j
	goto d
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[123])))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = k
	goto q
}
func Fn10375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, L, c, N, k, O, P, f, Q, h, x, y, R, S, b, i int32
	var z, A, T, B, l, U, V, n, W, X, Y, Z, o, d, aa, ab int32
	var j, ac, ad, ae, af, p, C, ag, ah, e, q, ai, aj, ak, al, am int32
	var an, g, ao, r, ap, aq, s, D, ar, as, at, au, E, av, aw, ax int32
	var t, ay, F, az, G, aA, aB, aC, u, aD, H, aE, I, aF, aG, aH int32
	var v, aI, J, aJ, K, aK, aL, aM int32
	_ = am
	w = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if O == 12 {
		goto l
	}
	f = k
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if x&6 != 0 {
		goto n
	}
	switch x - 1 {
	case 0:
		goto o
	default:
		b = w
	case 7:
		goto p
	}
d:
	i = l0 + Q
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z != 8 {
		goto q
	}
	B = f
r:
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if U == 6 {
		goto s
	}
	n = Fn11650(m, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n != 0 {
		o = n
		d = n
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
b:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aw&6 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ay == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	G = az - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aD == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aE - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aI == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11804(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aM + 56
l:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	f = P
	goto m
n:
	b = l0 + h
	goto d
p:
	y = l0 + h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if R != 0 {
		b = y
		goto d
	}
	Fn10105(m, h, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = 25638056
	goto d
o:
	b = h
	goto d
a:
	return 0
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	j = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if j != 0 {
		goto t
	}
	Fn10374(m, l, o, c, b, l1, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
i:
	Fn10322(m, f, i, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
q:
	if z != 10 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if T != 8 {
		goto i
	}
	B = A + 8
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	o = V
	d = 0
	goto f
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ad - 10 {
	case 0:
		goto u
	default:
		e = j
	case 5:
		goto v
	}
w:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ai&33554431 == 0 {
		goto j
	}
	Fn10373(m, q, e, b, l1, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = e
k:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + aq
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if D&65280 == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ar + 1
	goto c
u:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	C = p + 8
	ag = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ag == 0 {
		e = C
		goto w
	}
	Fn10354(m, p, b, l1, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = C
	goto k
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 1
	goto c
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[123])))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = e
	goto k
}
func Fn10576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, g, J, d, p, h, K, L, N, O, P, Q, R, S, T, f int32
	var e, q, U, r, V, W, X, Y, Z, i, aa, j, ab, ac, ad, ae int32
	var af, ag, s, t, ah, ai, aj, ak, al, am, an, k, ao, u, ap, v int32
	var aq, ar, as, at, au, av, w, x, aw, y, z, ax, A, B, ay, az int32
	var aA, C, b, aB, aC, D, aD, aE, l, aF, E, aG, F, aH, aI, aJ int32
	var aK, aL, aM, G, H, aN, n, aO, aP, aQ, aR, o, c int32
	var aS, aT int64
	_, _, _ = af, au, aL
	I = m.G0
	g = I - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + J
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p != 7 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + aR
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	c = l1 + 28
b:
	m.G0 = g + 16
	return c
i:
	if p == 8 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y == 10 {
		goto k
	}
	A = d
	B = y
l:
	switch B&255 - 2 {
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
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8, 9, 13, 15:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 14:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	default:
		C = 8710982
	}
B:
	b = C
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	Fn11872(m, 2, 8679651, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aC)+8)) = D
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+12)) = -1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aF == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aG - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
d:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if aJ != 0 {
		goto C
	}
	aL = 25493620
	aM = *(*int32)(unsafe.Add(a, _consts[124]))
	G = aM - 1
	*(*int32)(unsafe.Add(a, _consts[124])) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto D
	}
E:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if aN != 1 {
		c = H
		goto b
	}
	n = H
e:
	aO = Fn10127(m, l0, n)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	c = aO
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if L == 0 {
		goto F
	}
	al = Fn10577(m, d, 0, l1, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ao == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ap - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
f:
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	if as != 0 {
		goto G
	}
	if al != 0 {
		goto H
	}
	c = l1 + 28
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto g
	}
	O = Fn11500(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	if Q == 0 {
		f = O
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 != 0 {
		goto I
	}
J:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = T
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+56))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	i = Y
h:
	aS = *(*int64)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(j))) = aS
	ac = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ac == 0 {
		goto L
	}
	ai = Fn11282(m, i, 0)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = ai
		ak = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = ak + 28
		goto b
	}
c:
	return 0
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto J
K:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(q) < 2 {
		i = e
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 == 0 {
		goto M
	}
N:
	r = Fn11286(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	i = r
	goto h
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = q - 1
	goto N
L:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	if ad != 0 {
		goto O
	}
	af = 25493620
	ag = *(*int32)(unsafe.Add(a, _consts[124]))
	s = ag - 1
	*(*int32)(unsafe.Add(a, _consts[124])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto P
	}
Q:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if ah == 1 {
		n = t
		goto e
	}
	c = t
	goto b
O:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ae
	goto b
P:
	*(*int32)(unsafe.Add(a, _consts[124])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
G:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = at
	goto b
H:
	au = 25493620
	av = *(*int32)(unsafe.Add(a, _consts[124]))
	w = av - 1
	*(*int32)(unsafe.Add(a, _consts[124])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto R
	}
S:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if aw == 1 {
		n = x
		goto e
	}
	c = x
	goto b
R:
	*(*int32)(unsafe.Add(a, _consts[124])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto S
z:
	C = 8705109
	goto B
n:
	b = 8780740
	goto a
m:
	b = 8800673
	goto a
u:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b = 8493992
	goto a
y:
	b = 8896023
	goto a
x:
	b = 8891287
	goto a
r:
	b = 8414685
	goto a
w:
	b = 8839066
	goto a
v:
	b = 8839331
	goto a
t:
	b = 8869551
	goto a
q:
	b = 8758555
	goto a
p:
	b = 8494133
	goto a
o:
	b = 8459864
	goto a
s:
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b = aA + 16
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	B = ax
	goto l
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aK
	goto b
D:
	*(*int32)(unsafe.Add(a, _consts[124])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto E
}
func Fn10578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, g, o, k, H, I, J, b, p, h, K, L, N, O, P, Q int32
	var R, S, T, U, l, q, r, V, f, e, s, W, t, X, Y, Z int32
	var aa, ab, i, ac, j, ad, u, ae, af, ag, ah, ai, aj, v, w, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, x, y, au, z, A, av, B int32
	var C, aw, ax, ay, D, c, az, aA, aB, aC, aD, aE, aF, E, F, aG int32
	var n, aH, aI, d int32
	var aJ, aK int64
	_, _, _ = ai, as, aE
	G = m.G0
	g = G - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + o
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch H {
	case 0:
		goto h
	default:
		b = k
	case 10:
		goto i
	}
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 7 {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + U
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l))) = aJ
	if q&65280 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	d = l1 + 28
b:
	m.G0 = g + 16
	return d
i:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	b = J + 8
	goto e
h:
	Fn10105(m, o, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		b = 25638056
		goto e
	}
c:
	return 0
d:
	aH = Fn10127(m, l0, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	d = aH
	goto b
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z == 10 {
		goto n
	}
	B = b
	C = z
o:
	switch C&255 - 2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8, 9, 13, 15:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 14:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	default:
		D = 8710982
	}
E:
	c = D
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	Fn11872(m, 2, 8679651, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+12)) = -1
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	if aC != 0 {
		goto F
	}
	aE = 25493620
	aF = *(*int32)(unsafe.Add(a, _consts[124]))
	E = aF - 1
	*(*int32)(unsafe.Add(a, _consts[124])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto G
	}
H:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if aG != 1 {
		d = F
		goto b
	}
	n = F
	goto d
I:
	ao = Fn10577(m, b, 0, l1, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	if aq != 0 {
		goto J
	}
	if ao != 0 {
		goto K
	}
	d = l1 + 28
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	i = aa
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(j))) = aK
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ae + 1
	af = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if af == 0 {
		goto M
	}
	al = Fn11282(m, i, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = al
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = an + 28
	goto b
j:
	if p != 8 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if L != 0 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto f
	}
	O = Fn11500(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	if Q == 0 {
		f = O
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 != 0 {
		goto N
	}
O:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = T
	goto b
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto O
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	goto l
L:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(s) < 2 {
		i = e
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 == 0 {
		goto P
	}
Q:
	t = Fn11286(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	i = t
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = s - 1
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	if ag != 0 {
		goto R
	}
	ai = 25493620
	aj = *(*int32)(unsafe.Add(a, _consts[124]))
	v = aj - 1
	*(*int32)(unsafe.Add(a, _consts[124])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto S
	}
T:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if ak == 1 {
		n = w
		goto d
	}
	d = w
	goto b
R:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ah
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[124])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto T
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ar
	goto b
K:
	as = 25493620
	at = *(*int32)(unsafe.Add(a, _consts[124]))
	x = at - 1
	*(*int32)(unsafe.Add(a, _consts[124])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto U
	}
V:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if au == 1 {
		n = y
		goto d
	}
	d = y
	goto b
U:
	*(*int32)(unsafe.Add(a, _consts[124])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto V
C:
	D = 8705109
	goto E
q:
	c = 8780740
	goto a
p:
	c = 8800673
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c = 8493992
	goto a
B:
	c = 8896023
	goto a
A:
	c = 8891287
	goto a
u:
	c = 8414685
	goto a
z:
	c = 8839066
	goto a
y:
	c = 8839331
	goto a
w:
	c = 8869551
	goto a
t:
	c = 8758555
	goto a
s:
	c = 8494133
	goto a
r:
	c = 8459864
	goto a
v:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c = ay + 16
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	C = av
	goto o
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aD
	goto b
G:
	*(*int32)(unsafe.Add(a, _consts[124])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto H
}
func Fn10779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, d, Y, f, Z, v, aa, ab, j, ac, w, ad, x, ae, af, ag int32
	var ah, g, k, y, z, A, B, C, D, ai, aj, ak, l, al, E, am int32
	var F, an, ao, ap, G, aq, ar, n, as, H, at, I, au, av, aw, J int32
	var h, K, ax, ay, az, b, aA, aB, aC, aD, aE, aF, o, aG, L, aH int32
	var N, aI, aJ, aK, aL, p, aM, aN, O, aO, aP, q, aQ, P, aR, Q int32
	var aS, aT, aU, r, aV, R, s, i, aW, S, aX, aY, T, U, V, t int32
	var aZ, u, a0, a1, c, W, a2, e int32
	X = m.G0
	d = X - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Z != 6 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + ah
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 8 {
		J = g
		goto c
	}
	if k == 10 {
		goto l
	}
	C = k
	D = g
m:
	if C != 0 {
		G = D
		goto d
	}
	Fn10099(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	if aj == 0 {
		G = 25638056
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if al == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ap
b:
	m.G0 = d + 16
	return e
k:
	v = 0
	Fn11878(m, v, 8758102, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ac == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ad - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ag
	goto b
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	b = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d+12, ax, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aL != 2 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p&1 != 0 {
		goto o
	}
	O = p
p:
	if O != 0 {
		goto g
	}
	Fn10117(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aQ == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aR - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
h:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aU&16 != 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
	R = r
	s = 2097928
r:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = i + aW + 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aX != 1 {
		goto s
	}
	V = S
t:
	t = V << 4
	aZ = *(*int32)(unsafe.Add(a, _consts[126]))
	u = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(aZ-u) < uint32(t) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = u + t
	c = u
	W = s
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	e = l1 + 28
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 8
	A = y + z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if B == z {
		J = A
		goto c
	}
	C = B
	D = A
	goto m
d:
	Fn10769(m, G, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
i:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aw
	goto b
n:
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	if aB == 0 {
		goto w
	}
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aG == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aH - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aK
	goto b
w:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn10091(m, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto x
o:
	aM = *(*int32)(unsafe.Add(a, _consts[128]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+p)))
	O = aN
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	R = K
	s = 0
	goto r
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(T) < uint32(i) {
		goto y
	}
	U = i
z:
	V = aY + S - U
	goto t
y:
	U = T
	goto z
u:
	a0 = Fn10060(m, t)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = a0
	W = s | 262144
	goto v
}
func Fn10820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, R, b, S, T, U, u, c, v, w, V, l, x, y, i, W int32
	var e, n, X, o, Y, z, Z, A, aa, ab, ac, j, ad, B, ae, af int32
	var ag, ah, ai, g, aj, C, ak, al, am, an, ao, D, p, ap, aq, E int32
	var F, ar, as, at, au, av, aw, ax, ay, q, az, G, aA, H, aB, aC int32
	var aD, aE, aF, I, r, aG, J, K, k, aH, L, N, O, P, s, aI int32
	var t, aJ, aK, d, Q, aL, f int32
	h = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = Fn9632(m, l0+S, h, h, h, b+12, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	Fn11880(m, 8579592, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if az == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aD
b:
	m.G0 = b + 32
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aL
	f = l1 + 28
	goto b
f:
	s = P << 4
	aI = *(*int32)(unsafe.Add(a, _consts[126]))
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(aI-t) < uint32(s) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = t + s
	d = t
	Q = e
	goto e
g:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(k) {
		goto m
	}
	N = k
n:
	O = k
	P = aH + K - N
	goto f
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	J = r + aG + 3
	if I&255 == 1 {
		O = r
		P = J
		goto f
	}
	K = J
	k = r
	goto g
o:
	Fn10117(m, c)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		I = aF
		goto h
	}
a:
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&4194304 != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	e = 35652360
	n = i
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if Y == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	if ac != 0 {
		goto r
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if D != 2 {
		I = D
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 != 0 {
		goto s
	}
	E = p
t:
	if E == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = F + ar + 3
	k = F
	goto g
p:
	w = c - 48
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		goto u
	}
	x = 37748736
v:
	if l != 0 {
		goto w
	}
	y = u
x:
	e = v&8388608 | x
	n = y
	goto i
u:
	x = 37749512
	goto v
w:
	y = l
	goto x
q:
	e = 33554432
	n = u
	goto i
r:
	if e&4194304 != 0 {
		goto y
	}
	if e&2097152 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am&-1008 != 0 {
		goto c
	}
	Fn11215(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ao
	goto b
y:
	j = c - 48
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	B = ad - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c-44)))
	if ag&-1008 != 0 {
		goto c
	}
	Fn11215(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ai
	goto b
A:
	Fn11600(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = af
	goto b
z:
	Fn11600(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = al
	goto b
s:
	ap = *(*int32)(unsafe.Add(a, _consts[128]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+p)))
	E = aq
	goto t
m:
	N = L
	goto n
l:
	aJ = Fn10060(m, s)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = aJ
	Q = e | 262144
	goto e
}
func Fn10845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, ao, e, ap, k, aq, ar, as, G, at, H, au, I, J, o, av int32
	var aw, K, r, g, s, t, ax, ay, az, L, aA, N, aB, O, P, p int32
	var aC, aD, Q, u, h, R, S, aE, T, U, aF, v, w, V, x, aG int32
	var W, X, aH, l, Y, y, aI, i, aJ, j, aK, Z, aa, aL, aM, aN int32
	var aO, d, aP, aQ, aR, aS, aT, aU, q, aV, aW, ab, aX, aY, ac, aZ int32
	var a0, a1, z, a2, a3, a4, a5, a6, a7, A, a8, a9, ad, ae, ba, c int32
	var B, C, af, D, bb, bc, ag, bd, be, bf, ah, bg, ai, aj, bh, ak int32
	var al, am, E, bi, f, n, bj, an, bk, b int32
	F = 0
	ao = m.G0
	e = ao - 16
	m.G0 = e
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ap == 2 {
		goto k
	}
	an = 0
	Fn11878(m, an, 8504834, an)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	b = F
b:
	m.G0 = e + 16
	return b
k:
	k = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq&4 != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+(au|k)<<2)))
	if I == -1 {
		r = k
		goto c
	}
	J = I
m:
	o = J + H
	av = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if av != k {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aw != 0 {
		goto e
	}
	g = o
f:
	s = 0
	t = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ax&4 != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(aB|t)<<2)))
	if O == -1 {
		u = s
		goto d
	}
	P = O
o:
	p = P + N
	aC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aC != t {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aD != 0 {
		goto g
	}
	h = p
h:
	if h != 0 {
		goto p
	}
	R = s
q:
	if R == 0 {
		goto r
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if T == 10 {
		goto s
	}
	v = T
	w = g
t:
	V = v & 255
	if V == 6 {
		goto i
	}
	if V == 8 {
		goto i
	}
	x = 0
	Fn11878(m, x, 8490500, x)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b = x
	goto b
c:
	g = r
	goto f
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) < uint32(ar) {
		goto u
	}
v:
	g = 0
	goto f
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = as + 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if at != 0 {
		r = G
		goto c
	}
	goto v
w:
	r = k
	goto c
e:
	K = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if K != -1 {
		J = K
		goto m
	}
	goto w
d:
	h = u
	goto h
n:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(t) < uint32(ay) {
		goto x
	}
y:
	h = 0
	goto h
x:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = az + 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if aA != 0 {
		u = L
		goto d
	}
	goto y
z:
	u = s
	goto d
g:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Q != -1 {
		P = Q
		goto o
	}
	goto z
p:
	R = g
	goto q
r:
	S = 0
	Fn11878(m, S, 9207435, S)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		b = F
		goto b
	}
a:
	return 0
s:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	v = aF
	w = U + 8
	goto t
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W == 10 {
		goto A
	}
	l = h
	Y = W
B:
	if Y&255 != 6 {
		goto C
	}
	if v&255 == 6 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+60))
	z = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, e+12, aZ, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if z == 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a8&16 != 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	ad = 35652360
	ae = e + 12
G:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	c = z
	B = ba
	C = ad
H:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if af == 2 {
		goto I
	}
	ah = af
J:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ai = l1 + bg + 3
	if ah&255 == 1 {
		am = ai
		goto K
	}
	aj = ai
L:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ak) < uint32(l1) {
		goto M
	}
	al = l1
N:
	am = bh + aj - al
K:
	E = am << 4
	bi = *(*int32)(unsafe.Add(a, _consts[126]))
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(bi-f) < uint32(E) {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = f + E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	b = f
	goto b
A:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	l = X + 8
	Y = aH
	goto B
C:
	y = 0
	Fn11878(m, y, 8880413, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = y
	goto b
D:
	i = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	j = Fn10055(m, aJ, i, 512)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if j == 0 {
		b = i
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+260))
	if aa != 0 {
		goto P
	}
	aN = Fn11584(m, j, Z, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = aN
Q:
	if d == 0 {
		goto R
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&16 != 0 {
		c = d
		B = j
		C = 33554432
		goto H
	}
	Fn10092(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aU&4 == 0 {
		b = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aV&64 != 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = aW - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto j
	}
	Fn9443(m, q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
j:
	Fn11577(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b = i
	goto b
P:
	aL = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, j, Z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = aL
	goto Q
R:
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	if aP != 0 {
		b = i
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn10091(m, j, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = i
	goto b
E:
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a3 == 0 {
		goto S
	}
T:
	b = 0
	goto b
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn10091(m, a5, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto T
F:
	ad = 33554432
	ae = A + 16
	goto G
I:
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if D&1 != 0 {
		goto U
	}
	ag = D
V:
	if ag != 0 {
		goto W
	}
	Fn10117(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = bf
	goto J
U:
	bb = *(*int32)(unsafe.Add(a, _consts[128]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+D)))
	ag = bc
	goto V
W:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aj = l1 + bd + 3
	goto L
M:
	al = ak
	goto N
O:
	n = Fn10060(m, E)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = C | 262144
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	b = n
	goto b
}
func Fn12110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, r, P, i, Q, R, s, t, j, u, v, g, k, l, S int32
	var T, U, V, W, w, X, Y, Z, n, aa, ab, h, ac, ad, ae, af int32
	var o, ag, d, ah, ai, aj, ak, x, y, al, z, am, A, an, B, ao int32
	var C, D, ap, aq, e, ar, as, at, au, av, p, E, F, aw, G, H int32
	var ax, ay, az, I, c, aA, J, aB, K, aC, aD, aE, q, L, aF, N int32
	var f, aG int64
	_ = R
	O = m.G0
	b = O - 144
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto e
	}
	i = 9357320
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	R = 25638376
	s = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = b + 96
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if t != 0 {
		goto g
	}
	N = s
h:
	*(*int32)(unsafe.Add(a, _consts[70])) = N
	m.G0 = b + 144
	return
e:
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = P + 16
	goto f
g:
	if Q != 0 {
		goto i
	}
	j = 9357320
j:
	u = 0
	v = t
	g = u
	k = u
	l = 8
k:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = *(*int32)(unsafe.Add(a, uint32(S+g+12)))
	if T&18 == 16 {
		goto l
	}
	q = v
m:
	L = k + 1
	if uint32(L) < uint32(q) {
		v = q
		g = g + 16
		k = L
		l = l + 20
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	N = aF
	goto h
i:
	j = 9159636
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = Fn12112(m, b+80, l0, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == -1 {
		goto n
	}
	B = U + l
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if ao&33554431 == 0 {
		goto c
	}
	C = B - 4
	D = 1
	ap = Fn10075(m, C, b+80, D, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	e = Fn9856(m, b+56)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	at = *(*int32)(unsafe.Add(a, uint32(as+g)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = b + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if E == 10 {
		goto o
	}
	G = p
	H = E
p:
	switch H&255 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	default:
		I = 8710982
	}
F:
	c = I
a:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = e + 16
	*(*int32)(unsafe.Add(a, uint32(b+48))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn12100(m, au, 8564162, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J&64 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	K = aB - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto c
	}
	if J&128 != 0 {
		goto G
	}
	Fn9443(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	Fn11805(m, b+80)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		q = aE
		goto m
	}
b:
	return
n:
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	if w == 0 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, _consts[129]))
	Y = *(*int32)(unsafe.Add(a, _consts[130]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	n = Fn9659(m, X, w, Z, 1, b - -64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ab == 6 {
		goto I
	}
	ae = Fn11655(m, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	o = ae
d:
	Fn9985(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	d = o
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+g)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = 16
	if d != 0 {
		goto K
	}
	y = 8666975
L:
	*(*int32)(unsafe.Add(a, uint32(b+x))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn12100(m, aj, 8571458, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto c
	}
	if z&128 != 0 {
		goto M
	}
	Fn9443(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto c
H:
	d = 0
	goto J
I:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ac&64 != 0 {
		o = h
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	o = h
	goto d
K:
	y = d + x
	goto L
M:
	Fn28045(m, d)
	a = m.M
	goto c
D:
	I = 8705109
	goto F
r:
	c = 8780740
	goto a
q:
	c = 8800673
	goto a
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c = 8493992
	goto a
C:
	c = 8896023
	goto a
B:
	c = 8891287
	goto a
v:
	c = 8414685
	goto a
A:
	c = 8839066
	goto a
z:
	c = 8839331
	goto a
x:
	c = 8869551
	goto a
u:
	c = 8758555
	goto a
t:
	c = 8494133
	goto a
s:
	c = 8459864
	goto a
w:
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	c = az + 16
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	G = F + 8
	H = aw
	goto p
G:
	Fn28045(m, e)
	a = m.M
	goto c
}
func Fn12310(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, N, O, P, Q, r, C, s, f, l, t, g, n, u, D, v int32
	var E, b, c, F, G, R, w, H, h, o, I, i, x, S, y, J int32
	var p, z, d, T, U, V, q, j, A, K, L, k, e int32
	if l0 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch B - 73 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto c
	case 15:
		goto i
	default:
	}
	switch B - 105 {
	case 0:
		goto j
	default:
	case 15:
		goto k
	}
c:
	s = 0
l:
	f = s + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	if uint32((l&223-65)&255) < 26 {
		s = f
		goto l
	}
	t = f - 1
	if 4 <= t {
		goto m
	}
	if t < 2 {
		goto a
	}
	g = 1
	if l == 0 {
		e = g
		goto b
	}
	if l != 45 {
		goto a
	}
	n = l0 + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((u-48)&255) < 10 {
		goto n
	}
	if uint32((u&223-65)&255) <= 25 {
		goto o
	}
	b = n
	c = u
p:
	F = b - l0
	G = F - f
	switch G - 2 {
	case 0:
		q = b
		j = c
		goto e
	default:
	case 2:
		i = b
		x = c
		goto q
	}
	if uint32(G-5) < 4 {
		k = c
		goto f
	}
	if F-3 != f {
		goto a
	}
	if c == 0 {
		e = g
		goto b
	}
	if c != 45 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((R-48)&255) < 10 {
		goto r
	}
	w = 0
s:
	H = 1
	h = w + H
	o = int32(*(*uint8)(unsafe.Add(a, uint32(w+b+H))))
	if uint32((o&223-65)&255) < 26 {
		w = h
		goto s
	}
	I = b + h
	if h == 3 {
		q = I
		j = o
		goto e
	}
	if uint32(h-6) < 4 {
		k = o
		goto f
	}
	if h != 5 {
		goto a
	}
	i = I
	x = o
q:
	if x == 0 {
		e = g
		goto b
	}
	if x != 45 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((S-48)&255) < 10 {
		goto t
	}
	y = 0
u:
	J = 1
	p = y + J
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+i+J))))
	if uint32((z&223-65)&255) < 26 {
		y = p
		goto u
	}
	if uint32(p-6) < 4 {
		k = z
		goto f
	}
	if p != 3 {
		goto a
	}
	q = i + p
	j = z
e:
	if j == 0 {
		e = g
		goto b
	}
	if j != 45 {
		goto a
	}
	A = g
v:
	K = A + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q+A))))
	if uint32((L&223-65)&255) < 26 {
		A = K
		goto v
	}
	if uint32(K-11) < 4294967292 {
		e = 0
		goto b
	}
	k = L
f:
	return base.B2i32(k == 0) | base.B2i32(k == 45)
b:
	return e
a:
	e = 0
	goto b
d:
	r = l0 + 2
w:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((C&223-65)&255) < 26 {
		r = r + 1
		goto w
	}
	return base.B2i32(C == 0)
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if Q != 45 {
		goto c
	}
	goto d
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if P == 45 {
		goto d
	}
	goto c
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if O != 45 {
		goto c
	}
	goto d
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if N != 45 {
		goto c
	}
	goto d
m:
	return base.B2i32(l == 0) & base.B2i32(uint32(t) < 9)
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((T-48)&255) {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((U-48)&255) {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	q = d + 3
	j = V
	goto e
n:
	d = n
	goto g
o:
	D = n
x:
	v = D + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32((E&223-65)&255) < 26 {
		D = v
		goto x
	}
	b = v
	c = E
	goto p
r:
	d = b + 1
	goto g
t:
	d = i + 1
	goto g
}
func Fn12710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var E, c, p, i, F, G, q, H, I, b, J, j, K, L, g, N int32
	var h, O, d, r, P, s, Q, R, S, t, T, u, U, V, W, X int32
	var Y, Z, aa, v, ab, w, ac, ad, ae, x, af, ag, y, ah, ai, e int32
	var z, aj, A, ak, al, am, B, an, C, ao, ap, aq, ar, as, at, au int32
	var k, av, f int32
	var D, l, n, o int64
	E = m.G0
	c = E - 80
	m.G0 = c
	if l6 != 0 {
		goto d
	}
	p = 0
e:
	if p == 0 {
		goto f
	}
	if uint32(l3) <= 2 {
		goto g
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	Fn12711(m, k, k, 115, k, 9305571, c - -64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = c + 80
	return f
d:
	p = l0
	goto e
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn12711(m, i, i, 115, i, 9305571, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = -1
		goto b
	}
a:
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	if G != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[131]))
	b = m.T0[I].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	L = *(*int32)(unsafe.Add(a, _consts[131]))
	g = m.T0[L].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn12269(m, h, h, h, 21, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d != 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[Z].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9304627
	v = 0
	Fn12711(m, v, l0, 1950, v, 8580673, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 9304821
	q = 0
	Fn12711(m, q, l0, 1951, q, 8580673, c+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = -1
	goto b
j:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l3 == 1 {
		goto n
	}
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto c
	}
	ac = Fn12712(m, b, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 <= ac {
		goto c
	}
	Fn12713(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = -1
	goto b
i:
	j = 0
	Fn12269(m, j, j, j, 21, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t != 0 {
		goto r
	}
s:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[X].(func(*base.Module, int32))(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
p:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = P << 2
	if s != 0 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[R].(func(*base.Module, int32))(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto q
t:
	base.MemoryFill(m, r, int32(0), s)
	goto u
r:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = T << 2
	if u != 0 {
		goto v
	}
w:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
v:
	base.MemoryFill(m, t, int32(0), u)
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
	goto o
c:
	x = Fn12664(m, l6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if x < 0 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e != 0 {
		goto y
	}
z:
	at = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[at].(func(*base.Module, int32))(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = x
	goto b
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l6)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8609783
	y = 0
	Fn12711(m, b, y, ag, y, 8580673, c+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn12713(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = -1
	goto b
y:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if z != 0 {
		goto A
	}
B:
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if B != 0 {
		goto C
	}
D:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	ar = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[ar].(func(*base.Module, int32))(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = aj << 2
	if A != 0 {
		goto E
	}
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto B
E:
	base.MemoryFill(m, z, int32(0), A)
	goto F
C:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = an << 2
	if C != 0 {
		goto G
	}
H:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[ap].(func(*base.Module, int32))(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto D
G:
	base.MemoryFill(m, B, int32(0), C)
	goto H
}
func Fn12932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, Q, c, R, S, b, T, U, f, V, W, s, X, Y, Z, t int32
	var aa, ab, h, ac, i, ad, ae, af, u, v, ag, ah, j, ai, aj, w int32
	var x, ak, al, y, am, z, A, an, ao, ap, aq, d, B, C, ar, k int32
	var g, D, E, as, F, l, at, G, H, I, au, n, av, o, p, J int32
	var K, q, L, aw, ax, ay, N, r, az, O, P, aA, aB, aC, aD int32
	e = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	if l3 == e {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = 1
	if l2 == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z != 4 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ac != 1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if u == 0 {
		goto j
	}
	v = Fn12841(m, u, 8899, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	Fn12933(m, l3, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = Fn12937(m, l3, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if j == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if w != 0 {
		goto m
	}
	A = j
n:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	an = Fn12939(m, l3, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	Fn12940(m, l3, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	if aB != -1 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if aC&1 != 0 {
		goto d
	}
	Fn12934(m, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = aj
b:
	m.G0 = c + 16
	return
f:
	R = *(*int32)(unsafe.Add(a, _consts[132]))
	S = *(*int32)(unsafe.Add(a, _consts[133]))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	T = Fn12280(m, b, R, S, b, b, 19, 1, 2, b, l1, b, b, b, 9304595, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto b
	}
	f = 0
	Fn12269(m, f, f, f, 19, f)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if W == 35 {
		goto b
	}
	s = 0
	Fn12936(m, l3, s, 1, 9321896, l1, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if Y == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto r
h:
	t = 0
	Fn12936(m, l3, t, 1, 9305723, l1, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if ab == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto t
i:
	i = 0
	Fn12931(m, l3, 23, i, i, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if ae&1 == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
u:
	Fn12934(m, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+108)) = l2
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto b
w:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < C {
		goto x
	}
y:
	I = base.B2i32(x == 0)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = B | 1
	Fn12941(m, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if av <= 0 {
		O = n
		P = I
		goto z
	}
	o = n
	p = I
e:
	J = 0
	K = J
	q = J
	L = o
A:
	aw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+q)))
	Fn12940(m, l3, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = K + 1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if N < az {
		K = N
		q = q + 4
		L = r
		goto A
	}
	O = r
	P = p
z:
	Fn12942(m, l3, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = 0
	if P != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = B
	goto c
m:
	x = Fn12938(m, l3, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if x != 0 {
		goto D
	}
E:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	if z == 0 {
		goto w
	}
	A = z
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = 0
	Fn12931(m, l3, 24, al, y, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto p
x:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = e
F:
	g = *(*int32)(unsafe.Add(a, uint32(ar+k<<2)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = g
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E <= D {
		o = d
		p = e
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+28))
	F = E
	l = as
G:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at == 0 {
		goto H
	}
	H = k + 1
	if H != C {
		k = H
		goto F
	}
	goto y
H:
	G = F - 1
	if G != 0 {
		F = G
		l = l + 4
		goto G
	}
	o = d
	p = e
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+100)) = -1
	goto C
}
func Fn13237(m *base.Module, l0 int32) float64 {
	a := m.M
	var i, N, O, q, P, r, s, av, t, aw, Q, ax, ay, az float64
	var b, u, R, S, T, e, v, U, w, V, W, X, Y, x, y, c int32
	var Z, f, z, A, aa, g, j, k, ab, ac, ad, ae, af, ag, l, n int32
	var ah, B, C, ai, D, aj, E, d, ak, o, aA, h, F, G, al, am int32
	var p, H, I, J, an, ao, ap, aq, ar, K, as, L, at, aB, au int32
	i = float64(0)
	if l0 == 0 {
		goto f
	}
	b = l0
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	R = u - 9
	if 23 < uint32(R) {
		goto a
	}
	if int32(1)<<(uint(R)%32)&8388627 == 0 {
		goto a
	}
	b = b + 1
	goto g
f:
	return float64(0)
h:
	S = base.B2i32(u == 45)
	T = b + S
	e = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if e != 46 {
		goto i
	}
j:
	v = e - 48
	if uint32(v&255) <= 9 {
		goto k
	}
	y = e
	c = T
	q = i
l:
	if y&255 == 46 {
		goto m
	}
	E = y
	d = c
	t = q
n:
	if (E|32)&255 != 101 {
		goto o
	}
	o = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aA - 43 {
	case 0:
		goto p
	default:
		h = d + 1
		F = o
	case 2:
		goto q
	}
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((G-48)&255) <= 9 {
		goto r
	}
	an = h
	ao = G
	ap = o
s:
	aq = ao
	ar = an
	K = ap
	as = F
t:
	L = ar + 1
	at = aq
u:
	switch at & 255 {
	case 0:
		goto v
	default:
	case 9, 10, 13, 32:
		goto w
	}
	aw = *(*float64)(unsafe.Add(a, _consts[134]))
	return aw
a:
	goto h
c:
	az = *(*float64)(unsafe.Add(a, _consts[134]))
	return az
x:
	ay = *(*float64)(unsafe.Add(a, _consts[134]))
	return ay
i:
	if uint32((e-58)&255) < 246 {
		goto x
	}
	goto j
k:
	U = e
	w = S
	N = i
y:
	V = 255
	W = 48
	O = base.F64_add(base.F64_mul(N, float64(10)), base.F64_convert_i32_u(U&V-W))
	X = 1
	Y = w + X
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+w+X))))
	if uint32((x-W)&V) < 10 {
		U = x
		w = Y
		N = O
		goto y
	}
	y = x
	c = b + Y
	q = O
	goto l
m:
	Z = c + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 48 <= uint32(f) {
		goto z
	}
	if 10 <= uint32(v&255) {
		goto c
	}
	g = 0
	j = f
	k = Z
d:
	if 9 < uint32((j-48)&255) {
		B = g
		C = k
		s = i
		goto e
	}
	ab = g
	ac = j
	ad = k
	P = i
A:
	ae = 255
	af = 48
	r = base.F64_add(base.F64_mul(P, float64(10)), base.F64_convert_i32_u(ac&ae-af))
	ag = 1
	l = ab + ag
	n = ad + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 9 < uint32((ah-af)&ae) {
		B = l
		C = n
		s = r
		goto e
	}
	if uint32(l) < uint32(g+20) {
		ab = l
		ac = ah
		ad = n
		P = r
		goto A
	}
	B = l
	C = n
	s = r
e:
	ai = C - 1
B:
	D = ai + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if uint32((aj-48)&255) < 10 {
		ai = D
		goto B
	}
	av = Fn27915(m, float64(10), base.F64_convert_i32_u(B))
	a = m.M
	E = aj
	d = D
	t = base.F64_add(q, base.F64_div(s, av))
	goto n
C:
	z = 0
D:
	A = z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z+c+2))))
	if aa == 48 {
		z = A
		goto D
	}
	g = A
	j = aa
	k = A + c + 1
	goto d
z:
	if base.B2i32(10 <= uint32(v&255))&base.B2i32(58 <= uint32(f)) != 0 {
		goto c
	}
	if f == 48 {
		goto C
	}
	g = 0
	j = f
	k = Z
	goto d
o:
	ak = 0
	aq = E
	ar = d
	K = ak
	as = ak
	goto t
p:
	h = d + 2
	F = o
	goto b
q:
	h = d + 2
	F = 1
	goto b
r:
	al = h
	am = G
	p = o
E:
	if p < 1000000 {
		goto F
	}
	H = p
G:
	I = al + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if uint32((J-48)&255) < 10 {
		al = I
		am = J
		p = H
		goto E
	}
	an = I
	ao = J
	ap = H
	goto s
F:
	H = p*10 + am&255 - 48
	goto G
v:
	if u == 45 {
		goto H
	}
	Q = t
I:
	if as != 0 {
		goto J
	}
	au = K
K:
	ax = Fn27915(m, float64(10), base.F64_convert_i32_s(au))
	a = m.M
	return base.F64_mul(Q, ax)
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	L = L + 1
	at = aB
	goto u
H:
	Q = base.F64_neg(t)
	goto I
J:
	au = 0 - K
	goto K
}
func Fn13896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, ae, b, af, ag, ah, C, ai, aj, ak, D, al, am, an, E, ao int32
	var ap, aq, F, ar, s, G, as, at, au, H, av, j, k, aw, ax, I int32
	var J, ay, az, aA, aB, aC, aD, aE, aF, aG, K, L, N, aH, t, u int32
	var O, e, f, o, aI, v, aJ, P, p, Q, R, S, aK, q, T, aL int32
	var U, l, w, aM, aN, aO, V, x, r, aP, y, W, aQ, X, g, aR int32
	var aS, aT, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, h, i, Y int32
	var a4, Z, aa, ab, a5, a6, a7, a8, a9, ba, ac, bb, bc, z, bd, be int32
	var bf, bg, ad, bh, bi, bj, A, bk, bl, bm, B, bn, c int32
	n = 0
	ae = m.G0
	b = ae - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+116))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	C = Fn14039(m, l0, b+20, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = Fn13895(m, l0, 1, am, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = Fn13895(m, l0, 0, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if E|F != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah&8 != 0 {
		goto k
	}
	if s < 772 {
		c = 2
		goto b
	}
h:
	if l2 != 128 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if as != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if at == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if au != 0 {
		goto d
	}
	H = Fn13848(m, l0, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if uint32(H) < 2 {
		c = H
		goto b
	}
d:
	j = b + 28
	k = b + 24
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+18)))
	switch ax&3 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if I == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
e:
	aB = Fn15949(m, l1, 10, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto f
	}
	aD = Fn15938(m, l1, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto f
	}
	aF = Fn15938(m, l1, 2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto f
	}
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if L == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = K
	N = 1
q:
	if N == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aH != 0 {
		goto r
	}
	aa = K
	ab = 1
s:
	a5 = Fn15939(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto t
	}
u:
	Fn15026(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if aa != 0 {
		goto v
	}
	Fn15027(m, 8976935, 365, 8521977)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	z = 0
	Fn13998(m, l0, 80, 786691, z, z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c = z
b:
	m.G0 = b + 32
	return c
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8976935, 308, 8521977)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 80, C, D, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = n
	goto b
k:
	G = 2
	if s == 256 {
		c = G
		goto b
	}
	if s <= 65276 {
		goto h
	}
	c = G
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23323626
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(J)+400))
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(J)+396))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	goto e
w:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8976935, 353, 8521977)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 80, 786691, B, B)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = B
	goto b
f:
	Fn15026(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15027(m, 8976935, 335, 8521977)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = 0
	Fn13998(m, l0, 80, 786691, A, A)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = A
	goto b
p:
	N = 0
	goto q
r:
	t = 0
	u = t
	O = t
	e = t
	f = n
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aI+u))))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = b + 8
	Q = b + 12
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+980))
	if S == o {
		l = o
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)+976))
	q = aK
	T = S
y:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(q+16))))
	if v != aL {
		goto z
	}
	l = q
i:
	if p != 0 {
		goto A
	}
B:
	if l == 0 {
		goto C
	}
	w = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+116))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	V = l + aO&8
	x = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if x < w {
		d = w
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if r < 0 {
		d = w
		goto c
	}
	if r != 0 {
		goto D
	}
	y = 1
E:
	if x != 0 {
		goto F
	}
	g = y
G:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+116))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+40)))
	if aT&8 != 0 {
		d = g
		goto c
	}
	if p == 0 {
		d = g
		goto c
	}
	if P != 772 {
		d = g
		goto c
	}
	if g == 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = base.B2i32(uint32(r-772) < 4294966525)
	d = 1
c:
	if Q != 0 {
		goto H
	}
I:
	if d == 0 {
		h = e
		i = f
		goto g
	}
	if E == 0 {
		goto J
	}
K:
	if F == 0 {
		goto L
	}
M:
	aY = Fn13695(m, l0, v, 131076)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		h = e
		i = f
		goto g
	}
	a0 = Fn15949(m, l1, base.I64_extend_i32_u(v), 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = e + base.B2i32(a2 == 772)&base.B2i32(a3 != 0)
	i = f + 1
g:
	Y = O + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(Y) < uint32(a4) {
		u = u + 2
		O = Y
		e = h
		f = i
		goto x
	}
	Z = 0
	aa = base.B2i32(i == Z)
	ab = base.B2i32(h == Z)
	goto s
z:
	U = T - 1
	if U != 0 {
		q = q + 40
		T = U
		goto y
	}
	l = o
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto B
C:
	d = 0
	goto c
D:
	aP = Fn14040(m, l0, aJ, r)
	a = m.M
	y = base.B2i32(aP <= 0)
	goto E
F:
	W = 0
	aQ = Fn14040(m, l0, P, x)
	a = m.M
	if W <= aQ {
		goto N
	}
	X = W
O:
	g = X
	goto G
N:
	X = y
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	goto I
J:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+16)))
	if uint32(aV) < 256 {
		h = e
		i = f
		goto g
	}
	goto K
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+17)))
	if aX<<8 == 256 {
		h = e
		i = f
		goto g
	}
	goto M
P:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab&base.B2i32(be == 772) == 0 {
		c = 1
		goto b
	}
	Fn15026(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15027(m, 8976935, 370, 8521977)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ad = 0
	Fn13998(m, l0, 80, 295, 8670689, ad)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = ad
	goto b
t:
	a7 = Fn15939(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto P
	}
	goto u
v:
	Fn15027(m, 8976935, 362, 8521977)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ac = 0
	Fn13998(m, l0, 80, 295, 8670689, ac)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = ac
	goto b
}
func Fn13923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, ad, ae, v, w, af, f, c, ag, ah, x, g, b, y, z, A int32
	var ai, aj, B, ak, h, al, C, i, D, e, E, j, k, l, F, G int32
	var H, n, I, o, am, an, d, ao, ap, aq, J, ar, K, as, at, L int32
	var au, N, O, P, av, p, q, r, Q, R, S, s, T, t, U, aw int32
	var ax, ay, az, V, aA, W, aB, X, aC, u, aD, aE, Y, aF, aG, Z int32
	var aH, aI, aa, aJ, aK, aL, ab, aM int32
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	if ac == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < 2 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = 2
	g = f - x
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + x
	if g == 0 {
		goto b
	}
	if g != ah<<8|ag {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	y = 3
	z = f - y
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	A = c + y
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	if b == z {
		goto h
	}
b:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1973, 8643292)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 50, 110, B, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 0
g:
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1961, 8643292)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = 110
	w = 0
	Fn13998(m, l0, v, v, w, w)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		return 0
	}
a:
	return 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2212))
	if 0 <= h {
		goto i
	}
	Fn15026(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1979, 8643292)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ab = 0
	Fn13998(m, l0, 80, 786691, ab, ab)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return 0
i:
	if h == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2208))
	C = h
	i = al
j:
	D = C - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(D) < uint32(e) {
		goto c
	}
	E = i + 1
	if e != b {
		goto d
	}
	j = 0
	if b == j {
		o = j
		goto e
	}
	k = A
	l = E
	F = b
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if G == H {
		goto l
	}
	o = G - H
e:
	if o != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	Fn15908(m, am, 8976935, 1998)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = Fn15905(m, b, 8976935, 1999)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+908)) = d
	if d == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(K) < uint32(b) {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K - b
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + N
	*(*int32)(unsafe.Add(a, uint32(l0)+912)) = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	P = *(*int32)(unsafe.Add(a, uint32(O)+760))
	if P != 0 {
		goto q
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = W
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aB == W {
		goto r
	}
s:
	return 1
c:
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1994, 8643292)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aa = 0
	Fn13998(m, l0, 50, 110, aa, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return 0
d:
	Z = D - e
	if Z != 0 {
		C = Z
		i = e + E
		goto j
	}
	goto c
l:
	n = 1
	I = F - n
	if I != 0 {
		k = k + n
		l = l + n
		F = I
		goto k
	}
	o = j
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+912)) = 0
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2002, 8643292)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = 0
	Fn13998(m, l0, 80, 786691, J, J)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return 0
n:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2006, 8643292)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = 0
	Fn13998(m, l0, 50, 110, L, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return 0
o:
	base.MemoryCopy(m, d, N, b)
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(O)+764))
	if b == av {
		goto t
	}
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = U
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aw != U {
		return 1
	}
v:
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2024, 8643292)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	V = 0
	Fn13998(m, l0, 80, 786691, V, V)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return 0
w:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if ax == 0 {
		goto v
	}
	return 1
t:
	p = 0
	if b == p {
		t = p
		goto f
	}
	q = P
	r = d
	Q = b
x:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if R == S {
		goto y
	}
	t = R - S
f:
	if t == 0 {
		goto w
	}
	goto u
y:
	s = 1
	T = Q - s
	if T != 0 {
		q = q + s
		r = r + s
		Q = T
		goto x
	}
	t = p
	goto f
r:
	X = Fn15922(m, d, b, 8976935, 2027)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(u)+760)) = X
	if X != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+912))
		*(*int32)(unsafe.Add(a, uint32(u)+764)) = aG
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+764)) = 0
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2030, 8643292)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = 0
	Fn13998(m, l0, 80, 786691, Y, Y)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return 0
}
func Fn14417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, n, ak, b, e, G, al, am, H, I, u, J, d, v, K, h int32
	var L, f, o, an, N, ao, O, p, P, Q, w, ap, aq, ar, x, R int32
	var S, as, at, au, av, aw, T, c, y, U, q, z, ax, V, A, W int32
	var B, ay, X, Y, Z, C, aa, az, ab, ac, ad, D, ae, aA, af, ag int32
	var i, j, k, l, ah, r, s, E, aB, ai, F, aj, t int32
	g = 0
	if l1 < g {
		t = g
		goto c
	}
	if l2 == 0 {
		goto i
	}
	b = l2
	e = g
j:
	if l1 == 0 {
		goto k
	}
	I = l0 + l1 - 1
	if l3 != 0 {
		goto l
	}
	u = l0
m:
	if l4 == 0 {
		goto n
	}
	d = g
	v = g
o:
	if l3 != 0 {
		goto p
	}
	K = 1
q:
	if l3 != 0 {
		goto r
	}
	h = -1
s:
	if l3 != 0 {
		goto t
	}
	L = I
u:
	f = l1
	o = u
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if d != an {
		goto w
	}
	N = 1
	if N < f {
		f = f - N
		o = K + o
		goto v
	}
	if d == 255 {
		O = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
d:
	t = b
c:
	return t
i:
	n = Fn15906(m, 20, 8988612, 246)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if n == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	b = n
	e = n
	goto j
a:
	return 0
x:
	return 0
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 0 {
		goto y
	}
z:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto d
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15911(m, G, al<<2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto z
l:
	u = I
	goto m
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	d = J << 24 >> 31 & 255
	v = int32(uint32(J) >> 7)
	goto o
p:
	K = -1
	goto q
r:
	h = 1
	goto s
t:
	L = l0
	goto u
e:
	P = 1
	Q = int32(uint32(p-P) >> 2)
	w = Q + P
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q < ap {
		goto g
	}
	aq = Fn14409(m, b, w)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto g
	}
	x = 0
	if e == x {
		t = x
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R&2 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if R&8 != 0 {
		goto A
	}
	Fn15908(m, S, 8988612, 209)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if av&1 == 0 {
		t = x
		goto c
	}
	Fn15908(m, e, 8988612, 231)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return 0
f:
	p = O + 1
	goto e
w:
	if d != 255 {
		p = f
		goto e
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if ao < 0 {
		p = f
		goto e
	}
	O = f
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	c = p
	y = T
	U = w
	q = L
	z = v
B:
	if c <= 0 {
		goto C
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = d ^ ax
	A = (V + z) & 255
	W = base.B2i32(uint32(A) < uint32(V))
	B = q + h
	if c == 1 {
		goto D
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	X = d ^ ay
	Y = (X + W) & 255
	Z = base.B2i32(uint32(Y) < uint32(X))
	C = B + h
	aa = Y<<8 | A
	if c < 3 {
		goto E
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ab = d ^ az
	ac = (ab + Z) & 255
	ad = base.B2i32(uint32(ac) < uint32(ab))
	D = C + h
	ae = ac<<16 | aa
	if c == 3 {
		goto F
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	af = d ^ aA
	ag = af + ad
	i = c - 4
	j = ag<<24 | ae
	k = D + h
	l = base.B2i32(uint32(ag&255) < uint32(af))
b:
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	ah = U - 1
	if ah != 0 {
		c = i
		y = y + 4
		U = ah
		q = k
		z = l
		goto B
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < r {
		goto G
	}
	aj = r
H:
	if aj != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto d
A:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15915(m, S, as<<2, 8988612, 205)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
C:
	i = c
	j = 0
	k = q
	l = z
	goto b
D:
	i = c - 1
	j = A
	k = B
	l = W
	goto b
E:
	i = c - 2
	j = aa
	k = C
	l = Z
	goto b
F:
	i = c - 3
	j = ae
	k = D
	l = ad
	goto b
G:
	s = r
	E = r<<2 + T - 4
I:
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if aB != 0 {
		F = s
		goto J
	}
	ai = 1
	if ai < s {
		s = s - ai
		E = E - 4
		goto I
	}
	F = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	aj = F
	goto H
}
func Fn14733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, am, B, x, an, ao, K, L, z, v, A, ap, N, H, O, I int32
	var y, i, f, aq, P, Q, R, c, ar, d, as, at, S, au, T, av int32
	var b, g, aw, U, h, ax, u, ay, az, aA, V, w, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, C, aK, aL, W, aM, D, E, F, G, X, Y int32
	var Z, aa, ab, ac, j, k, l, n, o, p, q, r, s, t, aN, aO int32
	var ad, aP, aQ, ae, J, af, ag, ah, ai, aj, ak, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, al int32
	e = 0
	am = m.G0
	B = am - 16
	m.G0 = B
	if l1 <= e {
		goto d
	}
	x = e
g:
	an = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135])))
	if l1 != an {
		goto h
	}
	L = x + 23352544
i:
	z = *(*int32)(unsafe.Add(a, uint32(L)+4))
	v = 524291
	A = Fn14379(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	N = 0
	H = 2907
	O = z + 16
	I = *(*int32)(unsafe.Add(a, uint32(z)+4))
	y = O + I
	i = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f = Fn14416(m, y, i, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	P = N
	Q = H
l:
	R = 0
	X = P
	Y = Q
	Z = v
	aa = R
	ab = e
	ac = R
m:
	j = X
	k = 0
	l = Y
	n = Z
	o = e
	p = aa
	q = ab
	r = e
	s = ac
	t = e
b:
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8985967, l, 8997038)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 16, n, ad, ad)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14853(m, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ae = j
	J = 0
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	ak = t
n:
	Fn14854(m, ai)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14383(m, A)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14406(m, ag)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn14406(m, ae)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14406(m, ah)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14406(m, aj)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14406(m, af)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14406(m, ak)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if J != 0 {
		al = J
		goto o
	}
d:
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8985967, 3027, 8420319)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn16136(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	Fn15028(m, 16, 129, 8560547, B)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	al = 0
o:
	m.G0 = B + 16
	return al
p:
	L = x + 23352560
	goto i
h:
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	if ao == l1 {
		goto p
	}
	K = x + 32
	if K != 1312 {
		x = K
		goto g
	}
	goto d
k:
	c = Fn14416(m, i+y, i, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	d = Fn14416(m, y+i<<1, i, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if at == 406 {
		goto s
	}
	T = Fn14790(m, f, c, d, A)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if T != 0 {
		b = T
		goto e
	}
	D = c
	E = 2927
	F = 524304
	G = d
c:
	X = D
	Y = E
	Z = F
	aa = f
	ab = G
	ac = 0
	goto m
a:
	return 0
j:
	P = 0
	Q = 2876
	goto l
q:
	D = 0
	E = H
	F = v
	G = e
	goto c
r:
	D = c
	E = H
	F = v
	G = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = base.B2i32(l1 != 0)
	g = Fn14857(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if g == 0 {
		goto t
	}
	U = 2942
	h = Fn14416(m, y+i*3, i, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if h == 0 {
		goto u
	}
	u = Fn14416(m, y+i<<2, i, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if u == 0 {
		goto v
	}
	az = Fn14872(m, b, g, h, u, A)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto w
	}
	V = 2951
	w = Fn14416(m, y+i*5, i, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if w == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aD = Fn14415(m, h, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		j = c
		k = b
		l = V
		n = v
		o = h
		p = f
		q = d
		r = g
		s = w
		t = u
		goto b
	}
	aF = Fn14860(m, b, g, w, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto y
	}
	if I == 0 {
		goto f
	}
	aH = Fn14865(m, b, O, I)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto f
	}
	j = c
	k = b
	l = 2960
	n = 524304
	o = h
	p = f
	q = d
	r = g
	s = w
	t = u
	goto b
s:
	S = Fn14789(m, f, c, d, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if S != 0 {
		b = S
		goto e
	}
	D = c
	E = 2918
	F = 524304
	G = d
	goto c
t:
	j = c
	k = b
	l = 2936
	n = 524304
	o = e
	p = f
	q = d
	r = 0
	s = e
	t = e
	goto b
u:
	j = c
	k = b
	l = U
	n = v
	o = 0
	p = f
	q = d
	r = g
	s = e
	t = e
	goto b
v:
	j = c
	k = b
	l = U
	n = v
	o = h
	p = f
	q = d
	r = g
	s = e
	t = 0
	goto b
w:
	j = c
	k = b
	l = 2946
	n = 524304
	o = h
	p = f
	q = d
	r = g
	s = e
	t = u
	goto b
x:
	j = c
	k = b
	l = V
	n = v
	o = h
	p = f
	q = d
	r = g
	s = 0
	t = u
	goto b
y:
	j = c
	k = b
	l = 2955
	n = 524304
	o = h
	p = f
	q = d
	r = g
	s = w
	t = u
	goto b
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aJ == 1 {
		goto z
	}
A:
	ae = c
	J = b
	af = h
	ag = f
	ah = d
	ai = g
	aj = w
	ak = u
	goto n
z:
	C = Fn16134(m, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if C == 0 {
		goto B
	}
	if C == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	W = aL
D:
	if W == 0 {
		goto E
	}
F:
	Fn14113(m, C)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto A
B:
	j = c
	k = b
	l = 2982
	n = 524296
	o = h
	p = f
	q = d
	r = g
	s = w
	t = u
	goto b
C:
	W = 0
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto F
}
func Fn15424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, w, x, y, h, n, o, z, f, q, A, r, ag, B, s int32
	var ah, C, t, ai, i, j, D, u, E, p, F, e, v, G, H, I int32
	var aj, J, K, ak, L, al, k, l, N, c, O, am, P, Q, an, ao int32
	var R, ap int32
	var g, aq, ar, S, as, at, d, T, au, av, U, aw, ax, V, ay, az int64
	var W, aA, aB, X, aC, aD, Y, aE, aF, Z, aG, aH, aa, aI, aJ, ab int64
	var aK, aL, ac, aM, aN, ad, aO, aP, ae, aQ, aR, aS, aT, aU, aV, aW int64
	af = m.G0
	b = af - 128
	m.G0 = b
	if l2 == 0 {
		goto e
	}
	w = 56
	x = base.I32_rem_u_s(l2, w)
	y = l2 - x
	if x != 0 {
		goto f
	}
	h = y - w
g:
	n = l2 - h
	o = l1 + h
	z = 0
	f = z
	q = z
h:
	if uint32(n) <= uint32(f) {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	r = f + 1
	if uint32(n) <= uint32(r) {
		goto j
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r+o))))
	B = ag<<8 | A
	s = f + 2
	if uint32(n) <= uint32(s) {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s+o))))
	C = ah<<16 | B
	t = f + 3
	if uint32(n) <= uint32(t) {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t+o))))
	i = f + 4
	j = ai<<24 | C
a:
	*(*int32)(unsafe.Add(a, uint32(b - -64 + q))) = j
	D = q + 4
	if D != 56 {
		f = i
		q = D
		goto h
	}
	if l2 != 56 {
		goto m
	}
	R = b - -64
	Fn15420(m, l0, R, 23417232)
	a = m.M
	Fn15420(m, l0, l0, 23417360)
	a = m.M
	Fn15911(m, R, 56)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
d:
	m.G0 = b + 128
	return
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
f:
	h = y
	goto g
i:
	i = f
	j = 0
	goto a
j:
	i = r
	j = A
	goto a
k:
	i = s
	j = B
	goto a
l:
	i = t
	j = C
	goto a
m:
	if h != 0 {
		goto n
	}
o:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	Fn15911(m, b - -64, 56)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	Fn15911(m, b, 56)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto d
n:
	u = h
p:
	E = b - -64
	Fn15420(m, E, E, 23417360)
	a = m.M
	p = l1 - 56 + u
	F = 0
	e = F
	v = F
q:
	if 55 < uint32(e) {
		goto r
	}
	G = e + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+p))))
	if e == 55 {
		goto s
	}
	I = e + 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G+p))))
	J = aj<<8 | H
	if e == 54 {
		goto t
	}
	K = e + 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I+p))))
	L = ak<<16 | J
	if e == 53 {
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K+p))))
	k = e + 4
	l = al<<24 | L
b:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = l
	N = v + 4
	if N != 56 {
		e = k
		v = N
		goto q
	}
	Fn15420(m, b, b, 23417232)
	a = m.M
	Fn15420(m, b, b, 23417360)
	a = m.M
	c = b - -64
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	P = O + am
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	S = aq + (ar + base.I64_extend_i32_u(base.B2i32(uint32(P) < uint32(O))))
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(S)
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	d = 32
	T = as + (at + int64(uint64(S)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(T)
	au = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	av = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	U = au + (av + int64(uint64(T)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(U)
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	V = aw + (ax + int64(uint64(U)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(V)
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	W = ay + (az + int64(uint64(V)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(W)
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	X = aA + (aB + int64(uint64(W)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(X)
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	Y = aC + (aD + int64(uint64(X)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(Y)
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	Z = aE + (aF + int64(uint64(Y)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(Z)
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+36)))
	aa = aG + (aH + int64(uint64(Z)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(aa)
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	ab = aI + (aJ + int64(uint64(aa)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(ab)
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+44)))
	ac = aK + (aL + int64(uint64(ab)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(ac)
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	ad = aM + (aN + int64(uint64(ac)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(ad)
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	ae = aO + (aP + int64(uint64(ad)>>(uint(d)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(ae)
	Fn15421(m, c, c, 23417424, base.I32_wrap_i64(int64(uint64(ae)>>(uint(d)%64))))
	a = m.M
	Q = u - 56
	if Q != 0 {
		u = Q
		goto p
	}
	goto o
r:
	k = e
	l = 0
	goto b
s:
	k = G
	l = H
	goto b
t:
	k = I
	l = J
	goto b
u:
	k = K
	l = L
	goto b
c:
	return
}
func Fn15654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, f, r, R, S, T, U, s, t, g, V, u, v, j, W, X int32
	var Y, Z, h, w, aa, ab, ac, ad, k, ae, i, d, af, ag, ah, x int32
	var y, ai, aj, ak, al, l, am, b, an, ao, ap, z, A, B, aq, ar int32
	var C, D, as, at, au, av, aw, E, F, ax, ay, G, H, az, aA, n int32
	var aB, o, aC, aD, aE, aF, p, I, aG, aH, aI, J, aJ, aK, K, aL int32
	var q, L, N, aM, aN, c, e, O, P, aO, aP, aQ, aR, aS, aT, aU int32
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto m
	}
	g = l1
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if V != 0 {
		i = g
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+48))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		goto g
	}
	if u != 0 {
		goto g
	}
	j = 0
	W = Fn15656(m, l0, v, j, -1, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = j
		goto b
	}
	d = g
e:
	af = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if af != 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		b = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if y == 0 {
		b = d
		goto c
	}
	ai = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		b = d
		goto c
	}
p:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8988551, 186, 8516517)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 103, l, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = l
b:
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O - P
	if P < O {
		goto h
	}
	Fn15660(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15879(m, 17, e, e+40)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn16110(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn16527(m, aS, 10073)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15908(m, e, 8988551, 1769)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	m.G0 = f + 16
	return c
c:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if an != 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+68))
	if B == 0 {
		goto i
	}
	aq = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aq != 0 {
		o = C
		goto j
	}
	D = C
r:
	if D != 0 {
		goto s
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if as == 0 {
		goto t
	}
s:
	at = Fn15658(m, l0, b, 4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = at
u:
	H = 1
	if G == H {
		c = H
		goto b
	}
f:
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8988551, 194, 8516517)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 153, n, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = n
	goto b
d:
	if i != 0 {
		d = i
		goto e
	}
	b = 0
	goto c
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aa != 0 {
		i = h
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if w == ab {
		d = h
		goto e
	}
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8988551, 179, 8516517)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 101, k, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = k
	goto b
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if R != 0 {
		i = l1
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if S == 0 {
		h = l1
		w = r
		goto k
	}
	T = Fn15655(m, f+12, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		h = s
		w = t
		goto k
	}
	g = s
	goto n
a:
	return 0
v:
	c = 0
	goto b
g:
	Y = Fn15657(m, l0, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = g
		goto e
	}
	c = 0
	goto b
o:
	ag = Fn15521(m, d, 4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto p
	}
	b = d
	goto c
j:
	if o == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC != 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aF != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	p = 0
	I = Fn15659(m, b, p, f+8, p)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if I == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	K = Fn15541(m, aK, I, 4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = K
	c = base.B2i32(K != 0)
	goto b
t:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != aw {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if F == 0 {
		goto f
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = ax
	goto u
q:
	ao = Fn15521(m, l0, 4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ao != 0 {
		D = z
		goto r
	}
	o = z
	goto j
l:
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == q {
		c = q
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if N == 0 {
		c = q
		goto b
	}
	aM = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = aM
	goto b
w:
	aD = Fn15522(m, l0, b, 4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
	goto b
x:
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8988551, 222, 8516517)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 6, 101, J, J)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = p
	goto b
}
func Fn16359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var an, b, e, ao, D, E, ap, v, aq, ar, as, w, at, f, au, av int32
	var aw, ax, x, ay, F, az, G, aA, H, aB, aC, aD, aE, aF, c, I int32
	var y, J, aG, K, L, N, l, O, r, P, aH, Q, g, aI, R, z int32
	var S, aJ, T, U, V, n, A, W, aK, X, aL, h, s, o, Y, aM int32
	var Z, aN, j, aa, B, ab, aO, ac, ad, ae, p, af, aP, aQ, k, ag int32
	var C, ah, aR, ai, aj, ak, t, aS, d, u, aT, i, aU, aV, aW, aX int32
	var aY, aZ, al, a0, a1, q int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, am, be, bf int64
	an = m.G0
	b = an - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l2
	e = Fn15829(m, l0, 5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	if e == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if D != 0 {
		goto i
	}
	E = 9099645
j:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+32))
	v = Fn16337(m, l0, E, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	f = Fn16341(m, v, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn16340(m, v)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if az != 0 {
		goto m
	}
	c = 0
n:
	if c == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I == 0 {
		goto c
	}
	y = c
	J = I
o:
	aG = Fn28015(m, 8608060, J)
	a = m.M
	if aG == 0 {
		goto p
	}
	K = y + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		y = K
		J = L
		goto o
	}
c:
	N = 0
q:
	if N != 0 {
		goto r
	}
	g = b + 32
s:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aI == 0 {
		h = g
		goto d
	}
	if c == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R == 0 {
		goto e
	}
	z = c
	S = R
t:
	aJ = Fn28015(m, 8445663, S)
	a = m.M
	if aJ == 0 {
		goto u
	}
	T = z + 20
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		z = T
		S = U
		goto t
	}
e:
	V = 0
v:
	if V == 0 {
		h = g
		goto d
	}
	n = b + 8
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	W = 0
	if A == W {
		X = W
		goto w
	}
	aK = Fn28022(m, A)
	a = m.M
	X = aK
w:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = 8445663
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aL
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = a3
	h = g + 20
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if s != 0 {
		goto x
	}
	j = h
y:
	if c == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == 0 {
		goto f
	}
	B = c
	ab = aa
z:
	aO = Fn28015(m, 8973824, ab)
	a = m.M
	if aO == 0 {
		goto A
	}
	ac = B + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		B = ac
		ab = ad
		goto z
	}
f:
	ae = 0
B:
	if ae != 0 {
		goto C
	}
	k = j
D:
	if c == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag == 0 {
		goto g
	}
	C = c
	ah = ag
E:
	aR = Fn28015(m, 8652135, ah)
	a = m.M
	if aR == 0 {
		goto F
	}
	ai = C + 20
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		C = ai
		ah = aj
		goto E
	}
g:
	ak = 0
G:
	if ak != 0 {
		goto H
	}
	d = k
I:
	u = b + 8
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 236
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(u))) = 8501319
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	ba = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bb
	i = b + 8
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 224
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = 8716070
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aU
	bc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	am = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aV
	be = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bf
	aW = Fn16343(m, f, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto J
	}
	Fn15026(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15027(m, 8988845, 675, 8767272)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	al = 0
	Fn15028(m, 36, 108, al, al)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn16342(m, f)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = 0
b:
	m.G0 = b + 240
	return q
a:
	return 0
h:
	q = 0
	goto b
i:
	E = D
	goto j
k:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8988845, 642, 8767272)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 36, 144, w, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = w
	goto b
l:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8988845, 648, 8767272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 36, 143, x, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = x
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)+108))
	H = aA
L:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, aB, H)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = aE
	goto n
K:
	H = 0
	goto L
p:
	N = y
	goto q
r:
	l = b + 32
	O = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if O != 0 {
		goto M
	}
	r = 9054113
N:
	P = 0
	if r == P {
		Q = P
		goto O
	}
	aH = Fn28022(m, r)
	a = m.M
	Q = aH
O:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = 8608060
	g = b + 52
	goto s
M:
	r = O
	goto N
u:
	V = z
	goto v
x:
	o = b + 8
	Y = 0
	if s == Y {
		Z = Y
		goto P
	}
	aM = Fn28022(m, s)
	a = m.M
	Z = aM
P:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 8549627
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aN
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = a5
	j = h + 20
	goto y
A:
	ae = B
	goto B
C:
	p = b + 8
	af = 9130039
	aP = Fn28022(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = 8973824
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aQ
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = a7
	k = j + 20
	goto D
F:
	ak = C
	goto G
H:
	t = b + 8
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = 8652135
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aS
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = a9
	d = k + 20
	goto I
J:
	q = f
	goto b
}
func Fn16786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, R, e, o, S, z, d, T, A, U, V, W, X, Y, Z, aa int32
	var f, B, p, ab, ac, ad, C, q, b, ae, af, r, ag, c, ah, D int32
	var ai, aj, ak, E, al, am, an, F, ao, G, ap, aq, i, ar, as, at int32
	var j, s, t, au, av, aw, ax, ay, az, aA, H, g, aB, aC, aD, aE int32
	var aF, aG, k, aH, aI, aJ, h, u, v, aK, aL, aM, aN, aO, aP, I int32
	var aQ, J, K, aR, aS, L, N, O, P, w, x, l, aT, aU, Q, aV int32
	var aW, aX, aY, aZ, n int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ac, ai, al, ap, au, aw, ay, aB, aD, aF, aK, aM, aO
	y = 0
	R = m.G0
	e = R - 48
	m.G0 = e
	if l1 != 0 {
		goto k
	}
	o = y
l:
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = S
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	d = Fn16753(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, 0, e+44, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
o:
	if f == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B != 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if C != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if K == 0 {
		goto e
	}
	aR = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, f, l0, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	L = 0
	N = base.B2i32(aR != 0)
s:
	w = y
	x = L
	l = N
f:
	Fn16527(m, w, 9610)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15908(m, x, 8980610, 130)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.T0[aY].(func(*base.Module, int32))(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = l
c:
	m.G0 = e + 48
	return n
k:
	o = l1 + 8
	goto l
a:
	return 0
m:
	n = 0
	goto c
n:
	U = m.T0[A].(func(*base.Module) int32)(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn14179(m, 0, e+44, z, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = W
	goto o
p:
	n = 0
	goto c
g:
	P = 0
	w = P
	x = O
	l = P
	goto f
e:
	O = 0
	goto g
q:
	p = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l2
	ac = Fn14335(m, l0, 8558456, e+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	L = p
	N = 1
	goto s
r:
	q = 0
	b = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, d, f, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if b == 0 {
		O = q
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = af & 4
	ag = m.G0
	c = ag - 80
	m.G0 = c
	if b == 0 {
		goto b
	}
	if r != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	ai = Fn14335(m, l0, 8558373, c - -64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	E = ak
x:
	if E == 0 {
		goto y
	}
z:
	if b == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	F = an
B:
	if F <= 0 {
		goto b
	}
	if r == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	ap = Fn14335(m, l0, 8558373, c+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
C:
	i = 0
	if b == i {
		j = i
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if ar <= i {
		j = i
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as+0)))
	j = at
h:
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if t != 0 {
		goto E
	}
	ay = Fn14312(m, l0, s)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	if b == 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	H = aA
G:
	if H < 2 {
		goto b
	}
	g = 1
H:
	if r != 0 {
		goto I
	}
	aF = Fn14335(m, l0, 9299655, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
J:
	k = 0
	if b == k {
		h = k
		goto d
	}
	if g < 0 {
		h = k
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if aH <= g {
		h = k
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+g<<2)))
	h = aJ
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v == 0 {
		goto K
	}
	if u == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	aO = Fn14335(m, l0, 8561137, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
j:
	I = g + 1
	if b == 0 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	J = aQ
N:
	if I < J {
		g = I
		goto H
	}
b:
	m.G0 = c + 80
	w = b
	x = q
	l = 1
	goto f
O:
	if b == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	G = ao
Q:
	if G <= 0 {
		goto b
	}
	goto D
u:
	if b == 0 {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	D = ah
S:
	if D != 0 {
		goto O
	}
	goto v
R:
	D = -1
	goto S
w:
	E = -1
	goto x
y:
	al = Fn14312(m, l0, 9337492)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto z
A:
	F = -1
	goto B
P:
	G = -1
	goto Q
E:
	if s != 0 {
		goto T
	}
	aw = Fn14312(m, l0, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	au = Fn14335(m, l0, 8561137, c+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
F:
	H = -1
	goto G
I:
	aB = Fn14335(m, l0, 9356698, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	aD = Fn14335(m, l0, 8558373, c+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto J
K:
	aK = Fn14312(m, l0, u)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto j
L:
	aM = Fn14312(m, l0, v)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto j
M:
	J = -1
	goto N
t:
	aV = m.T0[Q].(func(*base.Module) int32)(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14193(m, f, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	n = l
	goto c
}
func Fn17300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, P, d, D, E, e, j, f, n, k, l, o, p, Q, R, S int32
	var F, G, T, t, u, U, V, W, q, c, r, s, h, i, H, I int32
	var X, Y, Z, v, aa, J, K, ab, ac, w, ad, ae, af, ag, x, ah int32
	var y, ai, aj, ak, z, al, am, an, ao, ap, A, aq, B, ar, L, as int32
	var at, au, av, N, O, aw, ax, C, ay, b int32
	g = 0
	P = m.G0
	d = P - 16
	m.G0 = d
	if l0 == g {
		b = g
		goto b
	}
	D = 1
	if l1 == 0 {
		b = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		b = D
		goto b
	}
	e = l1
	j = 0
	f = E
	n = g
	k = g
	l = g
	o = g
	p = g
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch Q - 105 {
	case 0:
		goto j
	default:
		q = j
		c = n
		r = k
		s = l
		h = o
		i = p
	case 2:
		goto k
	case 11:
		goto l
	}
c:
	H = e + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		e = H
		j = q
		f = I
		n = c
		k = r
		l = s
		o = h
		p = i
		goto i
	}
	if c == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X != 5 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if ae&2 != 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if y != ai {
		goto p
	}
	if y == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+796, J, y)
d:
	if h == 0 {
		goto g
	}
	am = Fn15979(m, h, d+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(B-16) < 4294967281 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ar == B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B
g:
	L = 1
	if i == 0 {
		b = L
		goto b
	}
	as = Fn15979(m, i, d+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if au == av {
		b = L
		goto b
	}
	N = 412
	O = 105
t:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8989056, N, 8530043)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, O, C, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = C
b:
	m.G0 = d + 16
	return b
e:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8968707, u, 8612818)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = 0
	goto b
u:
	if l == 0 {
		q = j
		c = e
		r = k
		s = e
		h = o
		i = p
		goto c
	}
	u = 68
	goto e
f:
	q = j
	c = n
	r = k
	s = l
	h = o
	i = p
	goto c
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if F != 97 {
		goto v
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if G != 103 {
		goto w
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	t = 0 - T
h:
	if t == 0 {
		goto u
	}
	goto f
k:
	S = Fn28015(m, 8686215, f+1)
	a = m.M
	if S != 0 {
		goto f
	}
	if k == 0 {
		q = j
		c = n
		r = e
		s = l
		h = o
		i = e
		goto c
	}
	u = 57
	goto e
j:
	R = Fn28015(m, 8686229, f+1)
	a = m.M
	if R != 0 {
		goto f
	}
	if j == 0 {
		q = e
		c = n
		r = k
		s = l
		h = e
		i = p
		goto c
	}
	u = 46
	goto e
v:
	t = 97 - F
	goto h
w:
	t = 103 - G
	goto h
a:
	return 0
m:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8989056, 367, 8530043)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 103, v, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = v
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(17 <= uint32(K)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+784)) = K
		goto d
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8989056, 373, 8530043)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 118, w, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = w
	goto b
o:
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8989056, 379, 8530043)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 524550, x, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = x
	goto b
p:
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8989056, 383, 8530043)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 118, z, z)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = z
	goto b
q:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8989056, 392, 8530043)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 103, A, A)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	b = A
	goto b
r:
	b = 0
	goto b
s:
	N = 408
	O = 103
	goto t
}
func Fn17719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, Z, aa, j, c, d, C, k, D, e, f, l, g, E, n int32
	var F, o, G, p, H, q, I, r, J, s, K, t, L, u, N, v int32
	var O, w, P, x, Q, y, R, z, S, A, T, h, i, B, U, V int32
	var ab, ac, W, X int32
	Y = m.G0
	b = Y - 16
	m.G0 = b
	Z = Fn15934(m, l1, 96, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		return 0
	}
	if Z != 0 {
		j = -32
		for {
			c = 2
			d = l0 + j
			C = 32
			k = *(*int32)(unsafe.Add(a, uint32(d+C)))
			D = c - k
			e = 8380420
			f = 31
			l = D & (k - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
			g = -1
			E = l ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
			n = *(*int32)(unsafe.Add(a, uint32(d+36)))
			F = c - n
			o = F & (n - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
			G = o ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
			p = *(*int32)(unsafe.Add(a, uint32(d+40)))
			H = c - p
			q = H & (p - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
			I = q ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
			r = *(*int32)(unsafe.Add(a, uint32(d+44)))
			J = c - r
			s = J & (r - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
			K = s ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
			t = *(*int32)(unsafe.Add(a, uint32(d+48)))
			L = c - t
			u = L & (t - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
			N = u ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
			v = *(*int32)(unsafe.Add(a, uint32(d+52)))
			O = c - v
			w = O & (v - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
			P = w ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
			x = *(*int32)(unsafe.Add(a, uint32(d+56)))
			Q = c - x
			y = Q & (x - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
			R = y ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
			z = *(*int32)(unsafe.Add(a, uint32(d+60)))
			S = c - z
			A = S & (z - e) >> (uint(f) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
			T = A ^ g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
			h = *(*int32)(unsafe.Add(a, uint32(b)+8))
			i = 8380419
			B = 3
			U = D&E | l&(i-k) | (F&G|o&(i-n))<<(uint(B)%32) | (H&I|q&(i-p))<<6
			V = U | ((J&K|s&(i-r))<<9 | (L&N|u&(1040387-t))<<12 | (O&P|w&(122883-v))<<15)
			ab = int32(uint32(V) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ab)
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(U)
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + B
			ac = int32(uint32((Q&R|y&(8195-x))<<18|(S&T|A&(B-z))<<21|V) >> 16)
			*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(ac)
			W = j + C
			if uint32(W) < 992 {
				j = W
				continue
			}
			break
			break
		}
		X = 1
	} else {
		X = 0
	}
	m.G0 = b + 16
	return X
}
func Fn19318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, K, b, L, v, n, N, O, e, P, h, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, w, x, ab, ac, y, ad, ae, af, z, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, A, aq, ar, o, c, d, as int32
	var at, au, av, aw, ax, i, ay, az, aA, p, aB, f, q, B, C, D int32
	var r, aC, aD, aE, aF, s, t, aG, u, E, j, F, G, H, k, I int32
	var J, aH, aI, aJ, l int32
	_ = aI
	g = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	if l2 == g {
		goto j
	}
	v = l2
k:
	n = 1
	if l1 == 0 {
		l = n
		goto e
	}
	N = Fn28022(m, l1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn15101(m, O, l1, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = Fn19297(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	if h == 0 {
		goto m
	}
	if 50 <= uint32(N) {
		goto n
	}
	if e == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = 1
	x = int32(uint32(aa)>>(uint(w)%32)) & w
p:
	if x != 0 {
		goto q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ae&2 == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	Fn15083(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15079(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = 0
	A = l0 + 24
	aq = Fn15942(m, b+68, A, 256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto g
	}
	o = b + 68
	switch h - 672 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
	switch h - 1096 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
	if h != 64 {
		i = g
		goto f
	}
	c = 9
	d = 23761624
b:
	as = Fn18739(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		i = g
		goto f
	}
	au = Fn18734(m, o, -1, d, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		i = g
		goto f
	}
	aw = Fn18740(m, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = base.B2i32(aw != 0)
f:
	if i == 0 {
		goto g
	}
	ay = Fn15947(m, b+68)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto A
	}
g:
	Fn15955(m, b+68)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 0
	E = l0 + 284
	j = 0
B:
	F = E + j
	G = l1 + j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H == 0 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(H)
	k = j + 1
	if 49 != k {
		j = k
		goto B
	}
	I = E + k
	J = l1 + k
D:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aH)
	aI = Fn28022(m, J)
	a = m.M
	l = n
e:
	m.G0 = b + 96
	return l
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = L
	goto k
a:
	return 0
c:
	Fn15079(m, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	l = 0
	goto e
l:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8985062, 175, 8886247)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn15028(m, 57, 122, 8933269, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
m:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8985062, 180, 8886247)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn15028(m, 57, 174, 8560051, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
n:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8985062, 185, 8886247)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn15028(m, 57, 122, 8736913, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
o:
	x = 0
	goto p
q:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8985062, 191, 8886247)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 57, 183, y, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
r:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+284)))
	if af == 0 {
		goto h
	}
	z = l0 + 284
	ag = Fn15168(m, e, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8985062, 213, 8886247)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn15028(m, 57, 174, 8569731, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
h:
	Fn15079(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = n
	goto e
A:
	p = l0 + 280
	if p == 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+68)+12))
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
E:
	f = b + 68
	q = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B == q {
		goto F
	}
	r = B
G:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aC&1 != 0 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = r + aF
i:
	t = s
I:
	Fn15955(m, b+68)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto d
	}
	if u == 0 {
		goto d
	}
	base.MemoryCopy(m, A, t, u)
	goto d
z:
	c = 11
	d = 23761710
	goto b
y:
	c = 11
	d = 23761699
	goto b
x:
	c = 11
	d = 23761688
	goto b
w:
	c = 11
	d = 23761677
	goto b
u:
	c = 11
	d = 23761666
	goto b
t:
	c = 11
	d = 23761655
	goto b
s:
	c = 11
	d = 23761644
	goto b
v:
	c = 11
	d = 23761633
	goto b
F:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C == 0 {
		s = q
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		s = q
		goto i
	}
	r = D
	goto G
H:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = r + aD - aE
	goto I
C:
	I = F
	J = G
	goto D
}
func Fn20153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, w, ag, x, h, ah, ai, aj, ak, al, y, am, an, z int32
	var A, k, B, C, D, ao, i, E, l, F, G, H, I, n, ap, J int32
	var aq, ar, K, L, N, O, P, Q, R, j, as, at, o, p, q, S int32
	var au, av, T, U, r, V, aw, W, ax, ay, X, Y, s, az, e, t int32
	var aA, Z, u, aa, ab, aB, ac, v, ad, g, ae, aC, aD, aE, aF, aG int32
	var aH, af, d int32
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l1
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w == 176 {
		goto k
	}
	x = w
l:
	h = x & 255
	if uint32(h) <= 167 {
		goto m
	}
	switch h - 168 {
	case 0:
		goto c
	default:
	case 2:
		goto n
	case 4:
		goto o
	case 5:
		goto g
	case 9:
		goto h
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y&512 == 0 {
		d = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 0 {
		goto p
	}
q:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Y&4096 != 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		goto s
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA != 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if Z <= 0 {
		goto u
	}
	u = t + 8
	aa = Z
v:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if aB&2 != 0 {
		v = ab
		goto i
	}
	ac = aa - 1
	if ac != 0 {
		u = u + 16
		aa = ac
		goto v
	}
	if e != 0 {
		b = e
		goto b
	}
	d = c
a:
	return d
e:
	ae = 0
	if g == ae {
		d = ae
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aC != 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+84)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = Fn20480(m, l0, aE, g, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto x
	}
	if aG != 0 {
		goto y
	}
	af = 0
z:
	d = af
	goto a
A:
	ad = 20
	g = V + ap*ad - ad
	goto e
h:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if X != 0 {
		b = X
		goto b
	}
	d = c
	goto a
o:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ax != 88 {
		goto d
	}
	goto h
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W != 0 {
		b = W
		goto b
	}
	d = c
	goto a
c:
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if y < 0 {
		d = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	z = an + y*12
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+10)))
	if A&512 != 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = aw
	goto e
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	x = ag
	goto l
m:
	if h == 36 {
		goto g
	}
	if h == 78 {
		goto c
	}
	if h != 114 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = Fn20480(m, l0, ah, 0, ai)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		g = aj
		goto e
	}
x:
	return 0
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al == 0 {
		goto d
	}
	goto c
B:
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	B = Fn28022(m, k)
	a = m.M
	C = B + k
	if A&4 != 0 {
		goto C
	}
	i = C
D:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if E == 0 {
		goto E
	}
	l = i + 2
	F = E
	G = c
F:
	H = (G + F&223) * -1640531535
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if I != 0 {
		l = l + 1
		F = I
		G = H
		goto F
	}
	n = H
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if J != 0 {
		goto H
	}
	L = f + 436
	N = f + 440
I:
	O = 25704900
	P = *(*int32)(unsafe.Add(a, uint32(L)))
	if P == 0 {
		r = O
		goto f
	}
	Q = N
	R = P
J:
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if n != as {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = i + 1
	p = at
K:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q == S {
		goto L
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[137]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[137]))))
	if au != av {
		goto j
	}
M:
	T = 1
	o = o + T
	p = p + T
	goto K
C:
	D = 1
	ao = Fn28022(m, C+D)
	a = m.M
	i = ao + k + B + D
	goto D
E:
	n = c
	goto G
H:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+432))
	ar = base.I32_rem_u_s(n, aq)
	K = J + ar<<3
	L = K
	N = K + 4
	goto I
f:
	V = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if V != 0 {
		goto A
	}
	return 0
N:
	r = O
	goto f
j:
	U = R - 1
	if U != 0 {
		Q = j
		R = U
		goto J
	}
	goto N
L:
	if q != 0 {
		goto M
	}
	r = j
	goto f
i:
	if v != 0 {
		b = v
		goto b
	}
	d = c
	goto a
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if az&2 != 0 {
		v = s
		goto i
	}
	goto q
r:
	if e != 0 {
		b = e
		goto b
	}
	d = c
	goto a
s:
	if e != 0 {
		b = e
		goto b
	}
	d = c
	goto a
t:
	if e != 0 {
		b = e
		goto b
	}
	d = c
	goto a
u:
	if e != 0 {
		b = e
		goto b
	}
	d = c
	goto a
w:
	return g
y:
	af = g
	goto z
}
func Fn20168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ab, H, ac, h, I, ad, J, ae, K, d, j, L, k, l, n int32
	var N, af, ag, O, i, o, P, ah, ai, aj, f, p, Q, q, r, s int32
	var R, t, u, ak, v, w, x, al, c, S, T, am, y, an, ao, U int32
	var V, z, ap, aq, ar, as, at, au, b, av, W, X, aw, Y, A, e int32
	var B, Z, C, ax, D, ay, E, az, g, aA, F, aB, aC, aD, aa, aE int32
	_, _, _ = an, av, aB
	if l3 < l0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[138]))
	if G != 0 {
		goto o
	}
p:
	H = 0
	ac = m.G0
	h = ac - 32
	m.G0 = h
	I = 12
	if l2 == H {
		f = I
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ad == 0 {
		f = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if J <= 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = J - 1
	d = K
	j = ae + K<<4
q:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L == 0 {
		goto g
	}
	k = L
	l = l2
r:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == N {
		goto s
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[137]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[137]))))
	if af != ag {
		goto g
	}
t:
	O = 1
	k = k + O
	l = l + O
	goto r
d:
	return 0
o:
	m.T0[G].(func(*base.Module))(m)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto p
	}
a:
	return 0
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if aD == 0 {
		goto u
	}
v:
	m.G0 = h + 32
	aa = *(*int32)(unsafe.Add(a, _consts[139]))
	if aa == 0 {
		goto d
	}
	m.T0[aa].(func(*base.Module))(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
f:
	aB = Fn19983(m, l1, F)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto h
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+456)) = p
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Q <= p {
		goto w
	}
	q = H
	r = p
	s = 0
	R = Q
	t = 4
x:
	if f == 12 {
		goto i
	}
	if s == f {
		goto i
	}
	Y = q
	A = r
	e = 0
	B = R
y:
	Z = s + 1
	if Z < B {
		goto z
	}
A:
	if e != 0 {
		goto j
	}
	if A == 0 {
		goto j
	}
	C = 5
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = C
	Fn19992(m, l1, C)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = C
k:
	if g != 0 {
		F = g
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aA == 0 {
		goto h
	}
	F = g
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l2
	Fn19997(m, l1, 1, 8574133, h+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = 1
	goto f
g:
	if d != 0 {
		goto l
	}
	i = 0
B:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[140]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
	if o == P {
		goto C
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[137]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[137]))))
	if ah != ai {
		goto l
	}
D:
	i = i + 1
	goto B
s:
	if n != 0 {
		goto t
	}
	if d < 0 {
		goto e
	}
	f = d
	goto b
l:
	if 0 < d {
		d = d - 1
		j = j - 16
		goto q
	}
	goto e
C:
	if o != 0 {
		goto D
	}
	f = 0
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = -1
	g = D
	goto k
m:
	Fn19992(m, l1, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = E
	goto k
n:
	D = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	if ay == D {
		goto E
	}
	E = D
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto n
i:
	u = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(ak+t)))
	if v == u {
		b = u
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	if al != 0 {
		b = 6
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if S == 0 {
		goto F
	}
	V = S
G:
	z = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+168))
	as = *(*int32)(unsafe.Add(a, uint32(c)+224))
	at = Fn20169(m, V, x, z, z, ap, aq, ar, as, q, z)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = at
c:
	av = base.B2i32(b == 5)
	if b == 5 {
		goto H
	}
	W = r
I:
	if b == 5 {
		goto J
	}
	X = b
K:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = u
	A = W
	e = X
	B = aw
	goto y
F:
	T = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if am != 5 {
		b = T
		goto c
	}
	y = 0
	an = Fn19975(m, x, 8442358, y, y, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if U == 0 {
		b = T
		goto c
	}
	V = U
	goto G
H:
	W = 1
	goto I
J:
	X = 0
	goto K
z:
	if e == 0 {
		q = Y
		r = A
		s = Z
		R = B
		t = t + 16
		goto x
	}
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = e
	if e != 0 {
		E = e
		goto m
	}
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+296)) = 0
	goto v
}
func Fn20314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, ah, d, g, l, x, y, z, A, B, C, n, D, E, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, F, h, i, G, H, I int32
	var au, av, aw, o, J, ax, K, L, ay, az, p, N, aA, O, P, aB int32
	var aC, aD, q, r, s, t, Q, R, S, u, T, k, U, V, j, c int32
	var b, aE int32
	var W, X, v, Y, Z, aa, w, ab int64
	var ac, ad, e, ae, f, af float64
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < 0 {
		goto g
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	l = d | g
	if l&1 != 0 {
		goto h
	}
	if l&44 != 0 {
		goto i
	}
	if l&2 == 0 {
		goto d
	}
	if g&2 == 0 {
		goto j
	}
	if d&2 == 0 {
		goto k
	}
	if l2 == 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ai == aj {
		goto l
	}
	as = Fn20373(m, l0, l1, l2, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto m
	}
	F = as
n:
	b = F
a:
	aE = m.G0
	m.G0 = aE + 32
	return b
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = 1
	b = d&x - g&x
	goto a
b:
	b = c
	goto a
i:
	y = d & g
	if y&36 != 0 {
		goto o
	}
	if y&8 != 0 {
		goto p
	}
	if g&36 != 0 {
		goto q
	}
	n = 1
	if g&8 == 0 {
		c = n
		goto b
	}
	if d&36 == 0 {
		goto r
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(f, f) != 0 {
		goto s
	}
	if base.F64_lt(f, float64(-9.223372036854776e+18)) != 0 {
		goto t
	}
	if base.F64_ge(f, float64(9.223372036854776e+18)) != 0 {
		c = n
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	ab = base.I64_trunc_sat_f64_s(f)
	if w < ab {
		c = n
		goto b
	}
	if ab < w {
		c = -1
		goto b
	}
	af = base.F64_convert_i64_s(w)
	if base.F64_lt(f, af) != 0 {
		goto u
	}
	D = 0
v:
	if base.F64_gt(f, af) != 0 {
		goto w
	}
	E = D
x:
	b = E
	goto a
o:
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	if !(W < X) {
		b = base.B2i32(X < W)
		goto a
	}
	b = -1
	goto a
p:
	ac = *(*float64)(unsafe.Add(a, uint32(l0)))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(ac, ad) == 0 {
		b = base.F64_gt(ac, ad)
		goto a
	}
	b = -1
	goto a
q:
	if d&8 != 0 {
		goto y
	}
	C = -1
	if d&36 == 0 {
		c = C
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	if Z < aa {
		c = C
		goto b
	}
	b = base.B2i32(aa < Z)
	goto a
y:
	z = 1
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(e, e) != 0 {
		c = z
		goto b
	}
	if base.F64_lt(e, float64(-9.223372036854776e+18)) != 0 {
		c = z
		goto b
	}
	A = -1
	if base.F64_ge(e, float64(9.223372036854776e+18)) != 0 {
		c = A
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	Y = base.I64_trunc_sat_f64_s(e)
	if v < Y {
		c = A
		goto b
	}
	if Y < v {
		c = 1
		goto b
	}
	ae = base.F64_convert_i64_s(v)
	if base.F64_gt(e, ae) != 0 {
		goto z
	}
	B = base.F64_lt(e, ae)
A:
	b = B
	goto a
z:
	B = -1
	goto A
r:
	b = -1
	goto a
s:
	b = -1
	goto a
t:
	b = -1
	goto a
u:
	D = -1
	goto v
w:
	E = 1
	goto x
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if (G|H)&1024 != 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < h {
		goto C
	}
	q = h
D:
	r = 0
	if q == r {
		k = r
		goto e
	}
	s = aC
	t = aD
	Q = q
E:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if R == S {
		goto F
	}
	k = R - S
e:
	if k != 0 {
		goto G
	}
	U = i - h
H:
	V = U
I:
	j = V
c:
	c = j
	goto b
j:
	b = 1
	goto a
k:
	b = -1
	goto a
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ak, al, am, an, ao)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		F = aq
		goto n
	}
m:
	return 0
B:
	I = H & 1024
	if I&G != 0 {
		goto J
	}
	if I != 0 {
		goto K
	}
	if i <= 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = az
	N = i
L:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		goto M
	}
	j = 1
	goto c
J:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = au - av
	goto c
K:
	if 0 < h {
		goto N
	}
O:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = ay - h
	goto c
N:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = aw
	J = h
P:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ax != 0 {
		V = -1
		goto I
	}
	K = 1
	L = J - K
	if L != 0 {
		o = o + K
		J = L
		goto P
	}
	goto O
f:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i - aB
	goto c
M:
	O = 1
	P = N - O
	if P != 0 {
		p = p + O
		N = P
		goto L
	}
	goto f
C:
	q = i
	goto D
F:
	u = 1
	T = Q - u
	if T != 0 {
		s = s + u
		t = t + u
		Q = T
		goto E
	}
	k = r
	goto e
G:
	U = k
	goto H
}
func Fn20327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, V, e, t, j, u, k, v, W, w, x, l, y, X, Y, z int32
	var Z, A, n, B, aa, b, ab, g, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, c, C, o, d, au, D int32
	var E, h, i, F, G, H, p, av, I, q, J, r, K, aw, L, N int32
	var O, ax, ay, P, az, aA, aB, aC, Q, aD, R, aE, S, T, f, aF int32
	var U int32
	_, _ = ao, aq
	s = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(t+l1<<4)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if u != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if x != 0 {
		goto h
	}
	A = t
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(A+l1<<4)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	B = Fn20122(m, l0, 9197637, n)
	a = m.M
	if B == 0 {
		c = s
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B)+43)))
	if aa != 0 {
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	b = Fn20114(m, l0, 9197609, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if b == 0 {
		goto j
	}
	g = Fn19975(m, l0, b, 14099, e+8, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ad) <= uint32(b) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(ae) <= uint32(b) {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(ag) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	c = g
a:
	C = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if C != 0 {
		goto l
	}
m:
	if c != 7 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if az != 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aA != 0 {
		goto c
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < aC {
		goto n
	}
o:
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(Q)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = aD + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if R == Q {
		goto c
	}
	Fn19984(m, R, 8397351, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 7
	T = *(*int32)(unsafe.Add(a, uint32(S)+168))
	if T == 0 {
		goto c
	}
	f = T
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 7
	aF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aF + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if U != 0 {
		f = U
		goto p
	}
c:
	m.G0 = e + 16
	return c
f:
	k = u
q:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	W = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = W & -17
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		k = w
		goto q
	}
	goto g
h:
	l = x
r:
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(y)+55)))
	Y = X & 65407
	*(*uint16)(unsafe.Add(a, uint32(y)+55)) = uint16(Y)
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		l = z
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = Z
	goto i
b:
	return 0
j:
	c = 7
	goto a
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ai != 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, _consts[141]))
	if ak != 0 {
		goto t
	}
u:
	as = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[as].(func(*base.Module, int32))(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	c = g
	goto a
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	c = g
	goto a
s:
	Fn19923(m, l0, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	c = g
	goto a
t:
	al = *(*int32)(unsafe.Add(a, _consts[143]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = 25704416
	ap = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = ap - am
	aq = 25704452
	ar = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = ar - 1
	goto u
l:
	o = C
v:
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if au&128 != 0 {
		goto e
	}
	D = 5
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if uint32(D) <= uint32(E) {
		goto w
	}
	h = E
x:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = int32(*(*int16)(unsafe.Add(a, uint32(F)+38)))
	if G <= 98 {
		goto y
	}
	p = G
z:
	av = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if av != 0 {
		goto A
	}
	I = p
B:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(I)
	q = h << 1
	if q != 0 {
		goto C
	}
D:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if uint32(h) < uint32(J) {
		goto E
	}
	O = J
F:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	if ax == 0 {
		goto e
	}
	ay = 0
	*(*uint16)(unsafe.Add(a, uint32(i+O<<1))) = uint16(ay)
e:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 0 {
		o = P
		goto v
	}
	goto m
w:
	h = D
	goto x
y:
	H = 99
	*(*uint16)(unsafe.Add(a, uint32(F)+38)) = uint16(H)
	p = H
	goto z
A:
	I = p - 10
	goto B
C:
	base.MemoryCopy(m, i+2, int32(23768672), q)
	goto D
E:
	r = q + i + 2
	K = h
G:
	aw = 23
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aw)
	L = K + 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if uint32(L) < uint32(N) {
		r = r + 2
		K = L
		goto G
	}
	O = N
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto o
}
func Fn20508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, ah, b, k, l, n, ai, z, aj, d, o, A, B, C, ak, D int32
	var e, E, al, am, F, G, H, p, q, r, s, an, I, ao, f, t int32
	var J, K, L, ap, N, g, O, aq, ar, P, Q, as, R, S, u, v int32
	var w, at, T, au, h, x, U, V, W, av, X, i, Y, aw, ax, Z int32
	var aa, ay, ab, ac, y, c, ad, ae, af, az, ag int32
	j = 0
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l1 == j {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = j
j:
	n = l * 3
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[146]))))
	if k != ai {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto e
	}
	if k == 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[147]))))
	d = aj + 23786544
	o = z
	A = k + 1
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != 0 {
		goto l
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[137]))))
	F = 0
	G = am
m:
	if F == G {
		goto b
	}
e:
	H = l + 1
	if H != 7 {
		l = H
		goto j
	}
	y = 0
f:
	c = y | 128
a:
	if c&56 == 32 {
		goto g
	}
	ad = 33
	if c&ad == ad {
		goto g
	}
	if c&128 == 0 {
		ag = c
		goto n
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l3 != 0 {
		goto o
	}
	ae = 9300122
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	if l2 != 0 {
		goto q
	}
	af = 9300122
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	Fn19984(m, l0, 9031360, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto s
	}
	ag = 1
n:
	m.G0 = b + 32
	return ag
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[148]))))
	if l2 == 0 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = 0
t:
	s = r * 3
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[146]))))
	if q != an {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		goto c
	}
	if q == 0 {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[147]))))
	f = ao + 23786544
	t = I
	J = q + 1
u:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K != 0 {
		goto v
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[137]))))
	P = 0
	Q = ar
w:
	if P != Q {
		goto c
	}
h:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[148]))))
	R = p | as
	S = R & 255
	if l3 == 0 {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v = 0
x:
	w = v * 3
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[146]))))
	if u != at {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T == 0 {
		goto d
	}
	if u == 0 {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[147]))))
	h = au + 23786544
	x = T
	U = u + 1
y:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V != 0 {
		goto z
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[137]))))
	Z = 0
	aa = ax
A:
	if Z != aa {
		goto d
	}
i:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[148]))))
	c = ay | R&255
	goto a
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[137]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[137]))))
	if C != D {
		F = C
		G = D
		goto m
	}
	e = 1
	E = A - e
	if uint32(e) < uint32(E) {
		d = d + e
		o = o + e
		A = E
		goto k
	}
	goto b
B:
	y = p
	goto f
c:
	ac = r + 1
	if ac != 7 {
		r = ac
		goto t
	}
	goto B
v:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[137]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[137]))))
	if L != N {
		P = L
		Q = N
		goto w
	}
	g = 1
	O = J - g
	if uint32(g) < uint32(O) {
		f = f + g
		t = t + g
		J = O
		goto u
	}
	goto h
C:
	y = S
	goto f
d:
	ab = v + 1
	if ab != 7 {
		v = ab
		goto x
	}
	goto C
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[137]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[137]))))
	if W != X {
		Z = W
		aa = X
		goto A
	}
	i = 1
	Y = U - i
	if uint32(i) < uint32(Y) {
		h = h + i
		x = x + i
		U = Y
		goto y
	}
	goto i
o:
	ae = 9300121
	goto p
q:
	af = 9300121
	goto r
s:
	return 0
}
func Fn20536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, f, e, b, n, w, p, g, c, x, q, o, y, h, i, j int32
	var r, s, z, t, u, v, A, B, C, k, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	_, _, _, _ = Q, S, ap, ar
	l = 0
	f = m.G0
	e = f + -64
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = l
	n = Fn20699(m, l0, l1, f+-4, f+-8, base.B2i32(l2 != l))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	if l2 != 0 {
		goto k
	}
	W = Fn20700(m, l0, n, l3, f+-12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	Z = Fn20114(m, b, 8963206, f+-16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
b:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	Fn20562(m, l0, 8801262, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if b == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ae) <= uint32(d) {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(af) <= uint32(d) {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(ah) {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
c:
	av = *(*int32)(unsafe.Add(a, uint32(e)+60))
	Fn20696(m, l0, av, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	m.G0 = e - -64
	return
a:
	return
k:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = Fn19943(m, b, base.I64_extend_i32_u(g)+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	if g != 0 {
		goto m
	}
n:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(q)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[149]))))
	if q <= y {
		goto h
	}
	if o == 91 {
		goto o
	}
	h = o
p:
	i = c
	j = 1
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j+c))))
	if h == r {
		goto r
	}
	t = j
	u = r
s:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(u)
	v = 1
	i = i + v
	j = t + v
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	k = Fn20114(m, b, 9064519, f+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(E) <= uint32(c) {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(F) <= uint32(c) {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(H) {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
	d = k
	goto b
u:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(C)
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	A = Fn20114(m, b, 9064519, f+-48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto b
m:
	base.MemoryCopy(m, c, p, g)
	goto n
o:
	h = 93
	goto p
r:
	s = j + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	if z != h {
		goto u
	}
	t = s
	u = h
	goto s
i:
	L = *(*int32)(unsafe.Add(a, _consts[141]))
	if L != 0 {
		goto v
	}
w:
	U = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = k
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if J == 0 {
		goto i
	}
	Fn19923(m, b, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = k
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	d = k
	goto b
v:
	N = *(*int32)(unsafe.Add(a, _consts[143]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25704416
	R = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = R - O
	S = 25704452
	T = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = T - 1
	goto w
e:
	al = *(*int32)(unsafe.Add(a, _consts[141]))
	if al != 0 {
		goto x
	}
y:
	at = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[at].(func(*base.Module, int32))(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aj == 0 {
		goto e
	}
	Fn19923(m, b, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto c
x:
	am = *(*int32)(unsafe.Add(a, _consts[143]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 25704416
	aq = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = aq - an
	ar = 25704452
	as = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = as - 1
	goto y
}
func Fn20941(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, md, u, ao, gj, gk, me, mf, mg, mh, v, ap, gl, gm, mi, mj int32
	var mk, ml, ce, cf, a0, h, b, aq, mm, gn, cg, mn, gp, mo, mp, ch int32
	var mq, mr, ms, gq, a1, gr, mt, gs, mu, mv, mw, mx, my, gt, mz, gu int32
	var mA, gv, gw, mB, mC, mD, ci, cj, mE, ck, gx, cl, mF, gy, gz, cm int32
	var mG, cn, a2, gA, mH, mI, gB, mJ, mK, co, gC, mL, mM, mN, gD, gE int32
	var gF, a3, cp, mO, mP, mQ, cq, cr, mR, mS, gG, gH, mT, mU, gI, cs int32
	var gJ, mV, ct, cu, mW, mX, cv, mY, mZ, a4, a5, ar, gK, gL, gM, m0 int32
	var gN, cw, as, cx, cy, gO, cz, cA, gP, cB, gQ, at, gR, gS, gT, m1 int32
	var cC, cD, au, m2, cE, m3, m4, m5, a6, gU, gV, cF, i, c, av, m6 int32
	var gW, cG, m7, gX, m8, m9, cH, na, nb, nc, gY, a7, gZ, nd, g0, ne int32
	var nf, ng, nh, ni, g1, nj, g2, nk, g3, g4, nl, nm, nn, cI, cJ, no int32
	var cK, g5, cL, np, g6, g7, cM, nq, cN, a8, g8, nr, ns, g9, nt, nu int32
	var cO, ha, nv, nw, nx, hb, hc, hd, a9, cP, ny, nz, nA, cQ, cR, nB int32
	var nC, he, hf, nD, nE, hg, cS, hh, nF, cT, cU, nG, nH, cV, nI, nJ int32
	var ba, bb, aw, hi, hj, hk, nK, hl, cW, ax, cX, cY, hm, cZ, c0, hn int32
	var c1, ho, ay, hp, hq, hr, nL, c2, c3, az, nM, c4, nN, nO, c5, c6 int32
	var c7, bc, j, d, aA, nP, hs, c8, nQ, ht, nR, nS, c9, nT, nU, nV int32
	var hu, bd, hv, nW, hw, nX, nY, nZ, n0, n1, hx, n2, hy, n3, hz, hA int32
	var n4, n5, n6, da, db, n7, dc, hB, dd, n8, hC, hD, de, n9, df, be int32
	var hE, oa, ob, hF, oc, od, dg, hG, oe, of, og, hH, hI, hJ, bf, dh int32
	var oh, oi, oj, di, dj, ok, ol, hK, hL, om, on, hM, dk, hN, oo, dl int32
	var dm, op, oq, dn, or, os, bg, bh, aB, hO, hP, hQ, ot, hR, do, aC int32
	var dp, dq, hS, dr, ds, hT, dt, hU, aD, hV, hW, hX, ou, du, dv, aE int32
	var ov, dw, ow, ox, dx, hY, dy, bi, hZ, dz, h0, dA, h1, bj, k, e int32
	var aF, oy, h2, dB, oz, h3, oA, oB, dC, oC, oD, oE, h4, bk, h5, oF int32
	var h6, oG, oH, oI, oJ, oK, h7, oL, h8, oM, h9, ia, oN, oO, oP, dD int32
	var dE, oQ, dF, ib, dG, oR, ic, id, dH, oS, dI, bl, ie, oT, oU, ig int32
	var oV, oW, dJ, ih, oX, oY, oZ, ii, ij, ik, bm, dK, o0, o1, o2, dL int32
	var dM, o3, o4, il, im, o5, o6, in, dN, io, o7, dO, dP, o8, o9, dQ int32
	var pa, pb, bn, bo, aG, ip, iq, ir, pc, is, dR, aH, dS, dT, it, dU int32
	var dV, iu, dW, iv, aI, iw, ix, iy, pd, dX, dY, aJ, pe, dZ, pf, pg int32
	var ph, iz, iA, d0, d1, l, f, aK, pi, iB, d2, pj, iC, pk, pl, d3 int32
	var pm, pn, po, iD, bp, iE, pp, iF, pq, pr, ps, pt, pu, iG, pv, iH int32
	var pw, iI, iJ, px, py, pz, d4, d5, pA, d6, iK, d7, pB, iL, iM, d8 int32
	var pC, d9, bq, iN, pD, pE, iO, pF, pG, ea, iP, pH, pI, pJ, iQ, iR int32
	var iS, br, eb, pK, pL, pM, ec, ed, pN, pO, iT, iU, pP, pQ, iV, ee int32
	var iW, pR, ef, eg, pS, pT, eh, pU, pV, bs, bt, aL, iX, iY, iZ, pW int32
	var i0, ei, aM, ej, ek, i1, el, em, i2, en, i3, aN, i4, i5, i6, pX int32
	var eo, ep, aO, pY, eq, pZ, p0, er, es, et, bu, n, g, aP, p1, i7 int32
	var eu, p2, i8, p3, p4, ev, p5, p6, p7, i9, bv, ja, p8, jb, p9, qa int32
	var qb, qc, qd, jc, qe, jd, qf, je, jf, qg, qh, qi, ew, ex, qj, ey int32
	var jg, ez, qk, jh, ji, eA, ql, eB, bw, jj, qm, qn, jk, qo, qp, eC int32
	var jl, qq, qr, qs, jm, jn, jo, bx, eD, qt, qu, qv, eE, eF, qw, qx int32
	var jp, jq, qy, qz, jr, eG, js, qA, eH, eI, qB, qC, eJ, qD, qE, by int32
	var bz, aQ, jt, ju, jv, qF, jw, eK, aR, eL, eM, jx, eN, eO, jy, eP int32
	var jz, aS, jA, jB, jC, qG, eQ, eR, aT, qH, eS, qI, qJ, eT, bA, jD int32
	var eU, bB, eV, eW, qK, qL, qM, bC, qN, qO, bD, qP, qQ, qR, qS int32
	var bE, aU, jE, jF, eX, jG, bF, jH, jI, eY, bG, jJ, eZ, jK, e0, e1 int64
	var jL, jM, jN, C, V, e2, jO, jP, jQ, e3, e4, bH, e5, jR, jS, w int64
	var qT, qU, qV, qW, jT, jU, jV, bI, jW, e6, jX, jY, D, jZ, j0, bJ int64
	var e7, e8, j1, e9, W, fa, E, j2, j3, X, o, bK, aV, j4, j5, fb int64
	var j6, bL, j7, j8, fc, bM, j9, fd, ka, fe, ff, kb, kc, kd, F, Y int64
	var fg, ke, kf, kg, fh, fi, bN, fj, kh, ki, x, qX, qY, qZ, q0, kj int64
	var kk, kl, bO, km, fk, kn, ko, G, kp, kq, bP, fl, fm, kr, fn, Z int64
	var fo, H, ks, kt, aa, p, bQ, aW, ku, kv, fp, kw, bR, kx, ky, fq int64
	var bS, kz, fr, kA, fs, ft, kB, kC, kD, I, ab, fu, kE, kF, kG, fv int64
	var fw, bT, fx, kH, kI, y, q1, q2, q3, q4, kJ, kK, kL, bU, kM, fy int64
	var kN, kO, J, kP, kQ, bV, fz, fA, kR, fB, ac, fC, K, kS, kT, ad int64
	var q, bW, aX, kU, kV, fD, kW, bX, kX, kY, fE, bY, kZ, fF, k0, fG int64
	var fH, k1, k2, k3, L, ae, fI, k4, k5, k6, fJ, fK, bZ, fL, k7, k8 int64
	var z, q5, q6, q7, q8, k9, la, lb, b0, lc, fM, ld, le, N, lf, lg int64
	var b1, fN, fO, lh, fP, af, fQ, O, li, lj, ag, r, b2, aY, lk, ll int64
	var fR, lm, b3, ln, lo, fS, b4, lp, fT, lq, fU, fV, lr, ls, lt, P int64
	var ah, fW, lu, lv, lw, fX, fY, b5, fZ, lx, ly, A, q9, ra, rb, rc int64
	var lz, lA, lB, b6, lC, f0, lD, lE, Q, lF, lG, b7, f1, f2, lH, f3 int64
	var ai, f4, R, lI, lJ, aj, s, b8, aZ, lK, lL, f5, lM, b9, lN, lO int64
	var f6, ca, lP, f7, lQ, f8, f9, lR, lS, lT, S, ak, ga, lU, lV, lW int64
	var gb, gc, cb, gd, lX, lY, B, rd, re, rf, rg, lZ, l3, l4, cc, l5 int64
	var ge, l6, l7, T, l8, l9, cd, gf, gg, ma, gh, al, gi, U, mb, mc int64
	var am, t int64
	an = 0
	md = m.G0
	u = md - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao == an {
		v = an
		goto M
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+16)))
	gk = 514
	if gj&gk != gk {
		goto aa
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+18)))
	if me != 1 {
		goto aa
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	v = mf
M:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ap == 0 {
		goto m
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	gm = 514
	if gl&gm != gm {
		goto ab
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+18)))
	if mi != 1 {
		goto ab
	}
	mj = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ce = mj
bD:
	if v == 0 {
		goto m
	}
	if ce == 0 {
		goto m
	}
	cf = 0
	a0 = an
bE:
	if cf == 186 {
		goto ac
	}
	if cf == 22 {
		goto ac
	}
	h = a0 + v
	b = u + 8
	bE = 0
	aU = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[150]))))
	switch mm {
	case 0:
		goto bF
	case 1:
		goto bG
	case 2, 27:
		D = aU
		goto n
	case 3:
		goto ad
	case 4, 5:
		goto bH
	case 6:
		goto bI
	case 7:
		goto bJ
	case 8:
		goto bK
	case 9:
		goto bL
	case 10:
		goto bM
	case 11:
		goto bN
	case 12:
		goto bO
	case 13:
		goto bP
	case 14:
		goto bQ
	case 15:
		goto bR
	case 16:
		goto bS
	case 17:
		goto bT
	case 18:
		goto bU
	case 19:
		goto bV
	case 20:
		goto bW
	case 21:
		goto bX
	case 22:
		goto bY
	case 23:
		goto bZ
	case 24:
		goto b0
	case 25:
		goto b1
	case 26:
		goto b2
	default:
	case 29:
		goto b3
	case 30:
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
g:
	X = 1
t:
	o = X
a:
	m5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cf = m5
	a0 = a0 + base.I32_wrap_i64(o)
	goto bE
aa:
	if gj&1 != 0 {
		v = an
		goto M
	}
	mg = Fn19937(m, ao, 1)
	a = m.M
	mh = m.ExcPending
	if mh == 0 {
		v = mg
		goto M
	}
F:
	return
m:
	m.G0 = u + 16
	return
ab:
	if gl&1 != 0 {
		goto m
	}
	mk = Fn19937(m, ap, 1)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto F
	}
	ce = mk
	goto bD
b5:
	a6 = a0
ae:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = gU
	gV = a6 + v
	cF = gU
b6:
	i = cF + gV
	c = u + 12
	bK = 0
	aV = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[150]))))
	switch m6 {
	case 0:
		goto b7
	case 1:
		goto b8
	case 2, 27:
		G = aV
		goto o
	case 3:
		goto af
	case 4, 5:
		goto b9
	case 6:
		goto ca
	case 7:
		goto cb
	case 8:
		goto cc
	case 9:
		goto cd
	case 10:
		goto ce
	case 11:
		goto cf
	case 12:
		goto cg
	case 13:
		goto ch
	case 14:
		goto ci
	case 15:
		goto cj
	case 16:
		goto ck
	case 17:
		goto cl
	case 18:
		goto cm
	case 19:
		goto cn
	case 20:
		goto co
	case 21:
		goto cp
	case 22:
		goto cq
	case 23:
		goto cr
	case 24:
		goto cs
	case 25:
		goto ct
	case 26:
		goto cu
	default:
	case 29:
		goto cv
	case 30:
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
h:
	aa = 1
u:
	p = aa
b:
	c5 = cF + base.I32_wrap_i64(p)
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if c6&-2 == 184 {
		cF = c5
		goto b6
	}
	if c6 == 22 {
		goto cx
	}
	dz = c6
	h0 = c5
cy:
	dA = h0 + a6
	if dz != 120 {
		goto cz
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h1
	bj = h1
cA:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	k = dA + v + bj
	e = u + 12
	bW = 0
	aX = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[150]))))
	switch oy {
	case 0:
		goto cB
	case 1:
		goto cC
	case 2, 27:
		N = aX
		goto p
	case 3:
		goto ag
	case 4, 5:
		goto cD
	case 6:
		goto cE
	case 7:
		goto cF
	case 8:
		goto cG
	case 9:
		goto cH
	case 10:
		goto cI
	case 11:
		goto cJ
	case 12:
		goto cK
	case 13:
		goto cL
	case 14:
		goto cM
	case 15:
		goto cN
	case 16:
		goto cO
	case 17:
		goto cP
	case 18:
		goto cQ
	case 19:
		goto cR
	case 20:
		goto cS
	case 21:
		goto cT
	case 22:
		goto cU
	case 23:
		goto cV
	case 24:
		goto cW
	case 25:
		goto cX
	case 26:
		goto cY
	default:
	case 29:
		goto cZ
	case 30:
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
i:
	ag = 1
v:
	r = ag
c:
	ph = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 4294967293 < uint32(ph-186) {
		bj = bj + base.I32_wrap_i64(r)
		goto cA
	}
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = iz
	iA = bj + dA
	d0 = v + iA
	d1 = iz
c1:
	l = d1 + d0
	f = u + 12
	b2 = 0
	aY = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[150]))))
	switch pi {
	case 0:
		goto c2
	case 1:
		goto c3
	case 2, 27:
		Q = aY
		goto q
	case 3:
		goto ah
	case 4, 5:
		goto c4
	case 6:
		goto c5
	case 7:
		goto c6
	case 8:
		goto c7
	case 9:
		goto c8
	case 10:
		goto c9
	case 11:
		goto da
	case 12:
		goto db
	case 13:
		goto dc
	case 14:
		goto dd
	case 15:
		goto de
	case 16:
		goto df
	case 17:
		goto dg
	case 18:
		goto dh
	case 19:
		goto di
	case 20:
		goto dj
	case 21:
		goto dk
	case 22:
		goto dl
	case 23:
		goto dm
	case 24:
		goto dn
	case 25:
		goto do
	case 26:
		goto dp
	default:
	case 29:
		goto dq
	case 30:
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
j:
	aj = 1
w:
	s = aj
d:
	er = d1 + base.I32_wrap_i64(s)
	es = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if es&-2 == 184 {
		d1 = er
		goto c1
	}
	if es != 22 {
		eV = es
		eW = er
		goto ai
	}
	et = er
	bu = 1
ds:
	n = et + d0
	g = u + 12
	b8 = 0
	aZ = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[150]))))
	switch p1 {
	case 0:
		goto dt
	case 1:
		goto du
	case 2, 27:
		T = aZ
		goto r
	case 3:
		goto aj
	case 4, 5:
		goto dv
	case 6:
		goto dw
	case 7:
		goto dx
	case 8:
		goto dy
	case 9:
		goto dz
	case 10:
		goto dA
	case 11:
		goto dB
	case 12:
		goto dC
	case 13:
		goto dD
	case 14:
		goto dE
	case 15:
		goto dF
	case 16:
		goto dG
	case 17:
		goto dH
	case 18:
		goto dI
	case 19:
		goto dJ
	case 20:
		goto dK
	case 21:
		goto dL
	case 22:
		goto dM
	case 23:
		goto dN
	case 24:
		goto dO
	case 25:
		goto dP
	case 26:
		goto dQ
	default:
	case 29:
		goto dR
	case 30:
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
k:
	am = 1
x:
	t = am
e:
	eT = et + base.I32_wrap_i64(t)
	bA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	switch bA - 22 {
	case 0:
		goto dT
	case 1:
		goto dU
	default:
	}
	if bA != 186 {
		eU = bA
		bB = bu
		goto N
	}
	eV = bA
	eW = eT
ai:
	qK = Fn20936(m, l0, eV, d0, eW, ce, u+4)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto F
	}
	if qK != 0 {
		goto m
	}
	qM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if qM != 0 {
		a6 = iA
		goto ae
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+17)))
	if qN&144 == 0 {
		goto dV
	}
	Fn19987(m, bC, 1)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto F
	}
	goto m
ac:
	goto b5
y:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(au&255)+uint32(_consts[149]))))
	if m2&70 == 0 {
		X = E
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	cE = base.I32_wrap_i64(E) + h + 1
	j2 = E
dW:
	j3 = j2 + 1
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3)+uint32(_consts[149]))))
	if m4&70 != 0 {
		cE = cE + 1
		j2 = j3
		goto dW
	}
	X = j3
	goto t
O:
	a4 = 0
	bJ = bE
	a5 = gw
	ar = gv
dX:
	if uint32((a5-58)&255) <= 245 {
		goto dY
	}
	gM = ar
dZ:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+(h+1)))))
	a4 = a4 + 1
	bJ = bJ + 1
	a5 = m0
	ar = gM
	goto dX
n:
	cv = h + base.I32_wrap_i64(D)
	jZ = D - 1
d0:
	j0 = jZ + 1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY)+uint32(_consts[149]))))
	if mZ&70 != 0 {
		cv = cv + 1
		jZ = j0
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	o = j0
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = 110
	goto g
b3:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = 0
	goto a
b4:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mW != 187 {
		D = aU
		goto n
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if mX != 191 {
		D = aU
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	o = 3
	goto a
bF:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mU != 39 {
		D = aU
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 155
	gI = h + 1
	jV = 1
d1:
	bI = jV + 1
	cs = gI + 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+uint32(_consts[149]))))
	if mV&8 != 0 {
		gI = cs
		jV = bI
		goto d1
	}
	if gJ == 39 {
		goto d2
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	ct = cs
	e6 = bI
d4:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if cu == 0 {
		goto al
	}
	if cu == 39 {
		goto al
	}
	ct = ct + 1
	e6 = e6 + 1
	goto d4
bG:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+uint32(_consts[150]))))
	if 2 < uint32(mK) {
		D = aU
		goto n
	}
	co = h + 2
	jS = 1
d5:
	w = jS + 1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[150]))))
	if uint32(mL) < 3 {
		co = co + 1
		jS = w
		goto d5
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[149]))))
	if mM&70 != 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(w)-1))))
	qT = int64(*(*uint8)(unsafe.Add(a, uint32(mN)+uint32(_consts[137]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	qU = int64(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[137]))))
	qV = base.I64_rem_s(w^(qT*3^qU<<2), int64(127))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(qV))+uint32(_consts[151]))))
	if gE != 0 {
		goto d7
	}
am:
	o = w
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gy == 0 {
		goto d8
	}
	gz = gy
	C = 1
	V = bE
d9:
	cm = gz & 255
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[149]))))
	if mG&70 != 0 {
		goto ea
	}
	if cm != 40 {
		goto an
	}
	if V <= 0 {
		goto an
	}
	cn = h + base.I32_wrap_i64(C) + 1
	e2 = C + 1
eb:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if a2 == 0 {
		goto ec
	}
	jO = e2 + 1
	if a2 != 41 {
		goto ed
	}
ee:
	if a2 == 41 {
		X = jO
		goto t
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = e2
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	cl = h + 1
	jM = bE
ef:
	jN = jM + 1
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if 246 <= uint32((mF-58)&255) {
		cl = cl + 1
		jM = jN
		goto ef
	}
	X = jN
	goto t
eg:
	ck = h + 1
	e1 = 1
eh:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if gx == 0 {
		goto ei
	}
	jL = e1 + 1
	if gx != 93 {
		ck = ck + 1
		e1 = jL
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	o = jL
	goto a
ad:
	gv = 156
	*(*int32)(unsafe.Add(a, uint32(b))) = gv
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gw != 48 {
		goto O
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mB|32 != 120 {
		goto O
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+uint32(_consts[149]))))
	if mD&8 == 0 {
		goto O
	}
	ci = h + 3
	e0 = 3
ej:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[149]))))
	if mE&8 == 0 {
		goto ek
	}
el:
	ci = ci + 1
	e0 = e0 + 1
	goto ej
b2:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 245 < uint32((mA-58)&255) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 142
	goto g
em:
	if aq == 39 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	o = bG
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = jK
	goto a
eo:
	eY = 1
	gt = gn
ep:
	if aq == gt&255 {
		goto eq
	}
	jJ = eY
er:
	eZ = jJ + 1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(eZ)))))
	if gu != 0 {
		eY = eZ
		gt = gu
		goto ep
	}
	jK = eZ
	goto ao
b1:
	*(*int32)(unsafe.Add(a, uint32(b))) = 115
	goto g
b0:
	*(*int32)(unsafe.Add(a, uint32(b))) = 103
	goto g
bZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	goto g
bM:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if my != 124 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 112
	o = 2
	goto a
bR:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mx != 61 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	o = 2
	goto a
bP:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mw - 61 {
	case 0:
		goto eu
	case 1:
		goto ev
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55
	goto g
bO:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mv - 60 {
	case 0:
		goto ew
	case 1:
		goto ex
	case 2:
		goto ey
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57
	goto g
bQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 54
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mu == 61 {
		goto ez
	}
	jI = 1
eA:
	o = jI
	goto a
bY:
	*(*int32)(unsafe.Add(a, uint32(b))) = 111
	goto g
bS:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ms != 42 {
		goto ak
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if gq == 0 {
		goto ak
	}
	a1 = h + 3
	bF = 3
	gr = gq
eB:
	if gr&255 == 42 {
		goto eC
	}
eD:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gs == 0 {
		jH = bF
		goto ap
	}
	a1 = a1 + 1
	bF = bF + 1
	gr = gs
	goto eB
bX:
	*(*int32)(unsafe.Add(a, uint32(b))) = 109
	goto g
bW:
	*(*int32)(unsafe.Add(a, uint32(b))) = 107
	goto g
bV:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto g
bU:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	goto g
bT:
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	goto g
bN:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mp - 45 {
	case 0:
		goto eE
	default:
	case 17:
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 108
	goto g
bJ:
	cg = h + 1
	jE = bE
eG:
	jF = jE + 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	gp = 1
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(mn)+uint32(_consts[149]))))
	if mo&gp != 0 {
		cg = cg + gp
		jE = jF
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	o = jF
	goto a
bK:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gn != 0 {
		goto eo
	}
	jK = 1
	goto ao
bL:
	if aq != 93 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	o = 1
	goto a
eF:
	*(*int32)(unsafe.Add(a, uint32(b))) = 113
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if mr == 62 {
		goto eH
	}
	jG = 2
eI:
	o = jG
	goto a
eE:
	ch = h + 2
	eX = 2
eJ:
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	switch mq {
	case 0, 10:
		goto eK
	default:
	}
	ch = ch + 1
	eX = eX + 1
	goto eJ
eK:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	o = eX
	goto a
eH:
	jG = 3
	goto eI
ap:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	o = jH
	goto a
eL:
	jH = bF + 1
	goto ap
eC:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if mt == 47 {
		goto eL
	}
	goto eD
ez:
	jI = 2
	goto eA
ew:
	*(*int32)(unsafe.Add(a, uint32(b))) = 105
	o = 2
	goto a
ey:
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	o = 2
	goto a
ex:
	*(*int32)(unsafe.Add(a, uint32(b))) = 56
	o = 2
	goto a
ev:
	*(*int32)(unsafe.Add(a, uint32(b))) = 106
	o = 2
	goto a
eu:
	*(*int32)(unsafe.Add(a, uint32(b))) = 58
	o = 2
	goto a
et:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	goto g
es:
	*(*int32)(unsafe.Add(a, uint32(b))) = 104
	goto g
eq:
	bG = eY + 1
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(bG)))))
	if mz != aq {
		goto em
	}
	jJ = bG
	goto er
en:
	*(*int32)(unsafe.Add(a, uint32(b))) = 118
	o = bG
	goto a
ek:
	if cj != 95 {
		E = e0
		au = cj
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 183
	goto el
ei:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = e1
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	o = jR
	goto a
d8:
	jR = 1
	goto aq
eM:
	if e5 != 0 {
		X = bH
		goto t
	}
	jR = bH
	goto aq
P:
	goto eM
ar:
	e4 = jQ + 1
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(e4)))))
	if gB != 0 {
		gz = gB
		C = e4
		V = e3
		goto d9
	}
	bH = e4
	e5 = e3
	goto P
ea:
	jQ = C
	e3 = V + 1
	goto ar
an:
	if cm != 58 {
		bH = C
		e5 = V
		goto P
	}
	jP = C + 1
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(jP)))))
	if mI != 58 {
		bH = C
		e5 = V
		goto P
	}
	jQ = jP
	e3 = V
	goto ar
ed:
	gA = 1
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[149]))))
	if mH&gA == 0 {
		cn = cn + gA
		e2 = jO
		goto eb
	}
	goto ee
d6:
	D = w + 1
	goto n
as:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[152]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = mT
	goto am
d7:
	gF = gE
eN:
	a3 = gF & 255
	qW = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[153]))))
	if w != qW {
		goto G
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[154]))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[155]))))
	if gD&223 != mO {
		goto G
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[156]))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mP != mQ&223 {
		goto G
	}
	if w < 3 {
		goto as
	}
	jT = w - 2
	cq = h + 2
	cr = cp + 23764818
eO:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if mR != mS&223 {
		goto G
	}
	gG = 1
	jU = jT - 1
	if jU != 0 {
		jT = jU
		cq = cq + gG
		cr = cr + gG
		goto eO
	}
	goto as
G:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[157]))))
	if gH != 0 {
		gF = gH
		goto eN
	}
	goto am
at:
	o = jY + jX
	goto a
d2:
	jW = 1
	if bI&jW == 0 {
		jX = bI
		jY = jW
		goto at
	}
	goto d3
eP:
	jX = e6
	jY = base.I64_extend_i32_u(base.B2i32(cu != 0))
	goto at
al:
	goto eP
au:
	if (at|32)&255 != 101 {
		E = W
		au = at
		goto y
	}
	gS = h + gQ
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS+1))))
	if uint32((gT-58)&255) <= 245 {
		goto eQ
	}
eR:
	if gR == 156 {
		goto eS
	}
eT:
	cC = base.I32_wrap_i64(W) + h + 2
	fa = W + 2
eU:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if uint32((cD-58)&255) <= 245 {
		goto eV
	}
eW:
	cC = cC + 1
	fa = fa + 1
	goto eU
av:
	as = gN
	e8 = bJ
	cy = 154
	cz = ar
	cw = as
	e7 = e8
	cx = cy
	gO = cz
aw:
	if cw == 0 {
		goto eX
	}
	cA = base.I32_wrap_i64(e7)
	j1 = e7
eY:
	gP = cA + 1
	e9 = j1 + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+(h+1)))))
	if 245 < uint32((cB-58)&255) {
		cA = gP
		j1 = e9
		goto eY
	}
	if cB&255 != 95 {
		gQ = gP
		W = e9
		at = cB
		gR = gO
		goto au
	}
	as = 0
	e8 = e9
	cy = 183
	cw = as
	e7 = e8
	cx = cy
	goto aw
eZ:
	gN = 1
	goto av
dY:
	gK = a5 & 255
	if gK == 95 {
		gL = 183
		*(*int32)(unsafe.Add(a, uint32(b))) = gL
		gM = gL
		goto dZ
	}
	if gK != 46 {
		gQ = a4
		W = bJ
		at = a5
		gR = ar
		goto au
	}
	if ar != 156 {
		goto eZ
	}
	gN = 0
	goto av
eX:
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	as = 1
	cz = cx
	cw = as
	gO = cz
	goto aw
eQ:
	switch gT - 43 {
	case 0, 2:
	default:
		E = W
		au = at
		goto y
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gS+2))))
	if uint32((m1-58)&255) < 246 {
		E = W
		au = at
		goto y
	}
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(b))) = 154
	goto eT
eV:
	if cD&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 183
		goto eW
	}
	E = fa
	au = cD
	goto y
dV:
	qS = 4
	*(*uint16)(unsafe.Add(a, uint32(bC)+16)) = uint16(qS)
	*(*int64)(unsafe.Add(a, uint32(bC))) = 1
	goto m
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+17)))
	if qP&144 != 0 {
		goto e0
	}
	qR = 4
	*(*uint16)(unsafe.Add(a, uint32(bD)+16)) = uint16(qR)
	*(*int64)(unsafe.Add(a, uint32(bD))) = 0
	goto m
z:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(az&255)+uint32(_consts[149]))))
	if nM&70 == 0 {
		aa = H
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	c4 = base.I32_wrap_i64(H) + i + 1
	ks = H
e1:
	kt = ks + 1
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[149]))))
	if nO&70 != 0 {
		c4 = c4 + 1
		ks = kt
		goto e1
	}
	aa = kt
	goto u
Q:
	ba = 0
	bP = bK
	bb = g4
	aw = g3
e2:
	if uint32((bb-58)&255) <= 245 {
		goto e3
	}
	hk = aw
e4:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ba+(i+1)))))
	ba = ba + 1
	bP = bP + 1
	bb = nK
	aw = hk
	goto e2
o:
	cV = i + base.I32_wrap_i64(G)
	kp = G - 1
e5:
	kq = kp + 1
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI)+uint32(_consts[149]))))
	if nJ&70 != 0 {
		cV = cV + 1
		kp = kq
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	p = kq
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto h
cv:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = 0
	goto b
cw:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nG != 187 {
		G = aV
		goto o
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nH != 191 {
		G = aV
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	p = 3
	goto b
b7:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nE != 39 {
		G = aV
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	hg = i + 1
	kl = 1
e6:
	bO = kl + 1
	cS = hg + 1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[149]))))
	if nF&8 != 0 {
		hg = cS
		kl = bO
		goto e6
	}
	if hh == 39 {
		goto e7
	}
e8:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	cT = cS
	fk = bO
e9:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if cU == 0 {
		goto az
	}
	if cU == 39 {
		goto az
	}
	cT = cT + 1
	fk = fk + 1
	goto e9
b8:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(nt)+uint32(_consts[150]))))
	if 2 < uint32(nu) {
		G = aV
		goto o
	}
	cO = i + 2
	ki = 1
fa:
	x = ki + 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[150]))))
	if uint32(nv) < 3 {
		cO = cO + 1
		ki = x
		goto fa
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[149]))))
	if nw&70 != 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(x)-1))))
	qX = int64(*(*uint8)(unsafe.Add(a, uint32(nx)+uint32(_consts[137]))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	qY = int64(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[137]))))
	qZ = base.I64_rem_s(x^(qX*3^qY<<2), int64(127))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(qZ))+uint32(_consts[151]))))
	if hc != 0 {
		goto fc
	}
aA:
	p = x
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if g6 == 0 {
		goto fd
	}
	g7 = g6
	F = 1
	Y = bK
fe:
	cM = g7 & 255
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[149]))))
	if nq&70 != 0 {
		goto ff
	}
	if cM != 40 {
		goto aB
	}
	if Y <= 0 {
		goto aB
	}
	cN = i + base.I32_wrap_i64(F) + 1
	fg = F + 1
fg:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if a8 == 0 {
		goto fh
	}
	ke = fg + 1
	if a8 != 41 {
		goto fi
	}
fj:
	if a8 == 41 {
		aa = ke
		goto u
	}
fh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = fg
	goto b
ca:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cL = i + 1
	kc = bK
fk:
	kd = kc + 1
	np = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if 246 <= uint32((np-58)&255) {
		cL = cL + 1
		kc = kd
		goto fk
	}
	aa = kd
	goto u
fl:
	cK = i + 1
	ff = 1
fm:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if g5 == 0 {
		goto fn
	}
	kb = ff + 1
	if g5 != 93 {
		cK = cK + 1
		ff = kb
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	p = kb
	goto b
af:
	g3 = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = g3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g4 != 48 {
		goto Q
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nl|32 != 120 {
		goto Q
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(nm)+uint32(_consts[149]))))
	if nn&8 == 0 {
		goto Q
	}
	cI = i + 3
	fe = 3
fo:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[149]))))
	if no&8 == 0 {
		goto fp
	}
fq:
	cI = cI + 1
	fe = fe + 1
	goto fo
cu:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 245 < uint32((nk-58)&255) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto h
fr:
	if av == 39 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	p = bM
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = ka
	goto b
ft:
	fc = 1
	g1 = gW
fu:
	if av == g1&255 {
		goto fv
	}
	j9 = fc
fw:
	fd = j9 + 1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fd)))))
	if g2 != 0 {
		fc = fd
		g1 = g2
		goto fu
	}
	ka = fd
	goto aC
ct:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto h
cs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto h
cr:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto h
ce:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ni != 124 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	p = 2
	goto b
cj:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nh != 61 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	p = 2
	goto b
ch:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch ng - 61 {
	case 0:
		goto fz
	case 1:
		goto fA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto h
cg:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch nf - 60 {
	case 0:
		goto fB
	case 1:
		goto fC
	case 2:
		goto fD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto h
ci:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ne == 61 {
		goto fE
	}
	j8 = 1
fF:
	p = j8
	goto b
cq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto h
ck:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nc != 42 {
		goto ay
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if gY == 0 {
		goto ay
	}
	a7 = i + 3
	bL = 3
	gZ = gY
fG:
	if gZ&255 == 42 {
		goto fH
	}
fI:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if g0 == 0 {
		j7 = bL
		goto aD
	}
	a7 = a7 + 1
	bL = bL + 1
	gZ = g0
	goto fG
cp:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto h
co:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto h
cn:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto h
cm:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto h
cl:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto h
cf:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch m9 - 45 {
	case 0:
		goto fJ
	default:
	case 17:
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto h
cb:
	cG = i + 1
	j4 = bK
fL:
	j5 = j4 + 1
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	gX = 1
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(m7)+uint32(_consts[149]))))
	if m8&gX != 0 {
		cG = cG + gX
		j4 = j5
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	p = j5
	goto b
cc:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if gW != 0 {
		goto ft
	}
	ka = 1
	goto aC
cd:
	if av != 93 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	p = 1
	goto b
fK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nb == 62 {
		goto fM
	}
	j6 = 2
fN:
	p = j6
	goto b
fJ:
	cH = i + 2
	fb = 2
fO:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	switch na {
	case 0, 10:
		goto fP
	default:
	}
	cH = cH + 1
	fb = fb + 1
	goto fO
fP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	p = fb
	goto b
fM:
	j6 = 3
	goto fN
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	p = j7
	goto b
fQ:
	j7 = bL + 1
	goto aD
fH:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if nd == 47 {
		goto fQ
	}
	goto fI
fE:
	j8 = 2
	goto fF
fB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	p = 2
	goto b
fD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	p = 2
	goto b
fC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	p = 2
	goto b
fA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	p = 2
	goto b
fz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	p = 2
	goto b
fy:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto h
fx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto h
fv:
	bM = fc + 1
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(bM)))))
	if nj != av {
		goto fr
	}
	j9 = bM
	goto fw
fs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	p = bM
	goto b
fp:
	if cJ != 95 {
		H = fe
		az = cJ
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto fq
fn:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = ff
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	p = kh
	goto b
fd:
	kh = 1
	goto aE
fR:
	if fj != 0 {
		aa = bN
		goto u
	}
	kh = bN
	goto aE
R:
	goto fR
aF:
	fi = kg + 1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fi)))))
	if g9 != 0 {
		g7 = g9
		F = fi
		Y = fh
		goto fe
	}
	bN = fi
	fj = fh
	goto R
ff:
	kg = F
	fh = Y + 1
	goto aF
aB:
	if cM != 58 {
		bN = F
		fj = Y
		goto R
	}
	kf = F + 1
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(kf)))))
	if ns != 58 {
		bN = F
		fj = Y
		goto R
	}
	kg = kf
	fh = Y
	goto aF
fi:
	g8 = 1
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[149]))))
	if nr&g8 == 0 {
		cN = cN + g8
		fg = ke
		goto fg
	}
	goto fj
fb:
	G = x + 1
	goto o
aG:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[152]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = nD
	goto aA
fc:
	hd = hc
fS:
	a9 = hd & 255
	q0 = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[153]))))
	if x != q0 {
		goto H
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[154]))))
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[155]))))
	if hb&223 != ny {
		goto H
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[156]))))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nz != nA&223 {
		goto H
	}
	if x < 3 {
		goto aG
	}
	kj = x - 2
	cQ = i + 2
	cR = cP + 23764818
fT:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if nB != nC&223 {
		goto H
	}
	he = 1
	kk = kj - 1
	if kk != 0 {
		kj = kk
		cQ = cQ + he
		cR = cR + he
		goto fT
	}
	goto aG
H:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[157]))))
	if hf != 0 {
		hd = hf
		goto fS
	}
	goto aA
aH:
	p = ko + kn
	goto b
e7:
	km = 1
	if bO&km == 0 {
		kn = bO
		ko = km
		goto aH
	}
	goto e8
fU:
	kn = fk
	ko = base.I64_extend_i32_u(base.B2i32(cU != 0))
	goto aH
az:
	goto fU
aI:
	if (ay|32)&255 != 101 {
		H = Z
		az = ay
		goto z
	}
	hq = i + ho
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq+1))))
	if uint32((hr-58)&255) <= 245 {
		goto fV
	}
fW:
	if hp == 156 {
		goto fX
	}
fY:
	c2 = base.I32_wrap_i64(Z) + i + 2
	fo = Z + 2
fZ:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if uint32((c3-58)&255) <= 245 {
		goto f0
	}
f1:
	c2 = c2 + 1
	fo = fo + 1
	goto fZ
aJ:
	ax = hl
	fm = bP
	cY = 154
	cZ = aw
	cW = ax
	fl = fm
	cX = cY
	hm = cZ
aK:
	if cW == 0 {
		goto f2
	}
	c0 = base.I32_wrap_i64(fl)
	kr = fl
f3:
	hn = c0 + 1
	fn = kr + 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+(i+1)))))
	if 245 < uint32((c1-58)&255) {
		c0 = hn
		kr = fn
		goto f3
	}
	if c1&255 != 95 {
		ho = hn
		Z = fn
		ay = c1
		hp = hm
		goto aI
	}
	ax = 0
	fm = fn
	cY = 183
	cW = ax
	fl = fm
	cX = cY
	goto aK
f4:
	hl = 1
	goto aJ
e3:
	hi = bb & 255
	if hi == 95 {
		hj = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = hj
		hk = hj
		goto e4
	}
	if hi != 46 {
		ho = ba
		Z = bP
		ay = bb
		hp = aw
		goto aI
	}
	if aw != 156 {
		goto f4
	}
	hl = 0
	goto aJ
f2:
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	ax = 1
	cZ = cX
	cW = ax
	hm = cZ
	goto aK
fV:
	switch hr - 43 {
	case 0, 2:
	default:
		H = Z
		az = ay
		goto z
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(hq+2))))
	if uint32((nL-58)&255) < 246 {
		H = Z
		az = ay
		goto z
	}
	goto fW
fX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto fY
f0:
	if c3&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto f1
	}
	H = fo
	az = c3
	goto z
cx:
	c7 = c5
	bc = 1
f5:
	j = c7 + gV
	d = u + 12
	bQ = 0
	aW = 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[150]))))
	switch nP {
	case 0:
		goto f6
	case 1:
		goto f7
	case 2, 27:
		J = aW
		goto s
	case 3:
		goto aL
	case 4, 5:
		goto f8
	case 6:
		goto f9
	case 7:
		goto ga
	case 8:
		goto gb
	case 9:
		goto gc
	case 10:
		goto gd
	case 11:
		goto ge
	case 12:
		goto gf
	case 13:
		goto gg
	case 14:
		goto gh
	case 15:
		goto gi
	case 16:
		goto gj
	case 17:
		goto gk
	case 18:
		goto gl
	case 19:
		goto gm
	case 20:
		goto gn
	case 21:
		goto gp
	case 22:
		goto gq
	case 23:
		goto gr
	case 24:
		goto gs
	case 25:
		goto gt
	case 26:
		goto gu
	default:
	case 29:
		goto gv
	case 30:
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
l:
	ad = 1
A:
	q = ad
f:
	dx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	switch dx - 22 {
	case 0:
		goto gx
	case 1:
		goto gy
	default:
	}
	if dx == 186 {
		goto ax
	}
	dy = dx
	bi = bc
aM:
	hZ = c7 + base.I32_wrap_i64(q)
	if 0 < bi {
		c7 = hZ
		bc = bi
		goto f5
	}
	dz = dy
	h0 = hZ
	goto cy
B:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aE&255)+uint32(_consts[149]))))
	if ov&70 == 0 {
		ad = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	dw = base.I32_wrap_i64(K) + j + 1
	kS = K
gz:
	kT = kS + 1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(ow)+uint32(_consts[149]))))
	if ox&70 != 0 {
		dw = dw + 1
		kS = kT
		goto gz
	}
	ad = kT
	goto A
S:
	bg = 0
	bV = bQ
	bh = hA
	aB = hz
gA:
	if uint32((bh-58)&255) <= 245 {
		goto gB
	}
	hQ = aB
gC:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(bg+(j+1)))))
	bg = bg + 1
	bV = bV + 1
	bh = ot
	aB = hQ
	goto gA
s:
	dn = j + base.I32_wrap_i64(J)
	kP = J - 1
gD:
	kQ = kP + 1
	or = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or)+uint32(_consts[149]))))
	if os&70 != 0 {
		dn = dn + 1
		kP = kQ
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	q = kQ
	goto f
aN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto l
gv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = 0
	goto f
gw:
	op = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if op != 187 {
		J = aW
		goto s
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if oq != 191 {
		J = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	q = 3
	goto f
f6:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if on != 39 {
		J = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	hM = j + 1
	kL = 1
gE:
	bU = kL + 1
	dk = hM + 1
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(hN)+uint32(_consts[149]))))
	if oo&8 != 0 {
		hM = dk
		kL = bU
		goto gE
	}
	if hN == 39 {
		goto gF
	}
gG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	dl = dk
	fy = bU
gH:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if dm == 0 {
		goto aO
	}
	if dm == 39 {
		goto aO
	}
	dl = dl + 1
	fy = fy + 1
	goto gH
f7:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc)+uint32(_consts[150]))))
	if 2 < uint32(od) {
		J = aW
		goto s
	}
	dg = j + 2
	kI = 1
gI:
	y = kI + 1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[150]))))
	if uint32(oe) < 3 {
		dg = dg + 1
		kI = y
		goto gI
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[149]))))
	if of&70 != 0 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	og = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(y)-1))))
	q1 = int64(*(*uint8)(unsafe.Add(a, uint32(og)+uint32(_consts[137]))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	q2 = int64(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[137]))))
	q3 = base.I64_rem_s(y^(q1*3^q2<<2), int64(127))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(q3))+uint32(_consts[151]))))
	if hI != 0 {
		goto gK
	}
aP:
	q = y
	goto f
f8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hC == 0 {
		goto gL
	}
	hD = hC
	I = 1
	ab = bQ
gM:
	de = hD & 255
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[149]))))
	if n9&70 != 0 {
		goto gN
	}
	if de != 40 {
		goto aQ
	}
	if ab <= 0 {
		goto aQ
	}
	df = j + base.I32_wrap_i64(I) + 1
	fu = I + 1
gO:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if be == 0 {
		goto gP
	}
	kE = fu + 1
	if be != 41 {
		goto gQ
	}
gR:
	if be == 41 {
		ad = kE
		goto A
	}
gP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = fu
	goto f
f9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dd = j + 1
	kC = bQ
gS:
	kD = kC + 1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if 246 <= uint32((n8-58)&255) {
		dd = dd + 1
		kC = kD
		goto gS
	}
	ad = kD
	goto A
gT:
	dc = j + 1
	ft = 1
gU:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if hB == 0 {
		goto gV
	}
	kB = ft + 1
	if hB != 93 {
		dc = dc + 1
		ft = kB
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	q = kB
	goto f
aL:
	hz = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hA != 48 {
		goto S
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if n4|32 != 120 {
		goto S
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5)+uint32(_consts[149]))))
	if n6&8 == 0 {
		goto S
	}
	da = j + 3
	fs = 3
gW:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[149]))))
	if n7&8 == 0 {
		goto gX
	}
gY:
	da = da + 1
	fs = fs + 1
	goto gW
gu:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 245 < uint32((n3-58)&255) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto l
gZ:
	if aA == 39 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	q = bS
	goto f
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = kA
	goto f
g1:
	fq = 1
	hx = hs
g2:
	if aA == hx&255 {
		goto g3
	}
	kz = fq
g4:
	fr = kz + 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fr)))))
	if hy != 0 {
		fq = fr
		hx = hy
		goto g2
	}
	kA = fr
	goto aR
gt:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto l
gs:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto l
gr:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto l
gd:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if n1 != 124 {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	q = 2
	goto f
gi:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if n0 != 61 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	q = 2
	goto f
gg:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nZ - 61 {
	case 0:
		goto g7
	case 1:
		goto g8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto l
gf:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nY - 60 {
	case 0:
		goto g9
	case 1:
		goto ha
	case 2:
		goto hb
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto l
gh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nX == 61 {
		goto hc
	}
	ky = 1
hd:
	q = ky
	goto f
gq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto l
gj:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if nV != 42 {
		goto aN
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if hu == 0 {
		goto aN
	}
	bd = j + 3
	bR = 3
	hv = hu
he:
	if hv&255 == 42 {
		goto hf
	}
hg:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if hw == 0 {
		kx = bR
		goto aS
	}
	bd = bd + 1
	bR = bR + 1
	hv = hw
	goto he
gp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto l
gn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto l
gm:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto l
gl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto l
gk:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto l
ge:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch nS - 45 {
	case 0:
		goto hh
	default:
	case 17:
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto l
ga:
	c8 = j + 1
	ku = bQ
hj:
	kv = ku + 1
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	ht = 1
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(nQ)+uint32(_consts[149]))))
	if nR&ht != 0 {
		c8 = c8 + ht
		ku = kv
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	q = kv
	goto f
gb:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hs != 0 {
		goto g1
	}
	kA = 1
	goto aR
gc:
	if aA != 93 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	q = 1
	goto f
hi:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if nU == 62 {
		goto hk
	}
	kw = 2
hl:
	q = kw
	goto f
hh:
	c9 = j + 2
	fp = 2
hm:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	switch nT {
	case 0, 10:
		goto hn
	default:
	}
	c9 = c9 + 1
	fp = fp + 1
	goto hm
hn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	q = fp
	goto f
hk:
	kw = 3
	goto hl
aS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	q = kx
	goto f
ho:
	kx = bR + 1
	goto aS
hf:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if nW == 47 {
		goto ho
	}
	goto hg
hc:
	ky = 2
	goto hd
g9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	q = 2
	goto f
hb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	q = 2
	goto f
ha:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	q = 2
	goto f
g8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	q = 2
	goto f
g7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	q = 2
	goto f
g6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto l
g5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto l
g3:
	bS = fq + 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(bS)))))
	if n2 != aA {
		goto gZ
	}
	kz = bS
	goto g4
g0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	q = bS
	goto f
gX:
	if db != 95 {
		K = fs
		aE = db
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto gY
gV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = ft
	goto f
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	q = kH
	goto f
gL:
	kH = 1
	goto aT
hp:
	if fx != 0 {
		ad = bT
		goto A
	}
	kH = bT
	goto aT
T:
	goto hp
aU:
	fw = kG + 1
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fw)))))
	if hF != 0 {
		hD = hF
		I = fw
		ab = fv
		goto gM
	}
	bT = fw
	fx = fv
	goto T
gN:
	kG = I
	fv = ab + 1
	goto aU
aQ:
	if de != 58 {
		bT = I
		fx = ab
		goto T
	}
	kF = I + 1
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(kF)))))
	if ob != 58 {
		bT = I
		fx = ab
		goto T
	}
	kG = kF
	fv = ab
	goto aU
gQ:
	hE = 1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[149]))))
	if oa&hE == 0 {
		df = df + hE
		fu = kE
		goto gO
	}
	goto gR
gJ:
	J = y + 1
	goto s
aV:
	om = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[152]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = om
	goto aP
gK:
	hJ = hI
hq:
	bf = hJ & 255
	q4 = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[153]))))
	if y != q4 {
		goto I
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[154]))))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[155]))))
	if hH&223 != oh {
		goto I
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[156]))))
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oi != oj&223 {
		goto I
	}
	if y < 3 {
		goto aV
	}
	kJ = y - 2
	di = j + 2
	dj = dh + 23764818
hr:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if ok != ol&223 {
		goto I
	}
	hK = 1
	kK = kJ - 1
	if kK != 0 {
		kJ = kK
		di = di + hK
		dj = dj + hK
		goto hr
	}
	goto aV
I:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[157]))))
	if hL != 0 {
		hJ = hL
		goto hq
	}
	goto aP
aW:
	q = kO + kN
	goto f
gF:
	kM = 1
	if bU&kM == 0 {
		kN = bU
		kO = kM
		goto aW
	}
	goto gG
hs:
	kN = fy
	kO = base.I64_extend_i32_u(base.B2i32(dm != 0))
	goto aW
aO:
	goto hs
aX:
	if (aD|32)&255 != 101 {
		K = ac
		aE = aD
		goto B
	}
	hW = j + hU
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+1))))
	if uint32((hX-58)&255) <= 245 {
		goto ht
	}
hu:
	if hV == 156 {
		goto hv
	}
hw:
	du = base.I32_wrap_i64(ac) + j + 2
	fC = ac + 2
hx:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if uint32((dv-58)&255) <= 245 {
		goto hy
	}
hz:
	du = du + 1
	fC = fC + 1
	goto hx
aY:
	aC = hR
	fA = bV
	dq = 154
	dr = aB
	do = aC
	fz = fA
	dp = dq
	hS = dr
aZ:
	if do == 0 {
		goto hA
	}
	ds = base.I32_wrap_i64(fz)
	kR = fz
hB:
	hT = ds + 1
	fB = kR + 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds+(j+1)))))
	if 245 < uint32((dt-58)&255) {
		ds = hT
		kR = fB
		goto hB
	}
	if dt&255 != 95 {
		hU = hT
		ac = fB
		aD = dt
		hV = hS
		goto aX
	}
	aC = 0
	fA = fB
	dq = 183
	do = aC
	fz = fA
	dp = dq
	goto aZ
hC:
	hR = 1
	goto aY
gB:
	hO = bh & 255
	if hO == 95 {
		hP = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = hP
		hQ = hP
		goto gC
	}
	if hO != 46 {
		hU = bg
		ac = bV
		aD = bh
		hV = aB
		goto aX
	}
	if aB != 156 {
		goto hC
	}
	hR = 0
	goto aY
hA:
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	aC = 1
	dr = dp
	do = aC
	hS = dr
	goto aZ
ht:
	switch hX - 43 {
	case 0, 2:
	default:
		K = ac
		aE = aD
		goto B
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(hW+2))))
	if uint32((ou-58)&255) < 246 {
		K = ac
		aE = aD
		goto B
	}
	goto hu
hv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto hw
hy:
	if dv&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto hz
	}
	K = fC
	aE = dv
	goto B
gy:
	hY = 22
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = hY
	dy = hY
	bi = bc - 1
	goto aM
gx:
	dy = 22
	bi = bc + 1
	goto aM
cz:
	if dz != 186 {
		a6 = dA
		goto ae
	}
	goto ax
C:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&255)+uint32(_consts[149]))))
	if pe&70 == 0 {
		ag = O
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	dZ = base.I32_wrap_i64(O) + k + 1
	li = O
hD:
	lj = li + 1
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf)+uint32(_consts[149]))))
	if pg&70 != 0 {
		dZ = dZ + 1
		li = lj
		goto hD
	}
	ag = lj
	goto v
U:
	bn = 0
	b1 = bW
	bo = ia
	aG = h9
hE:
	if uint32((bo-58)&255) <= 245 {
		goto hF
	}
	ir = aG
hG:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(bn+(k+1)))))
	bn = bn + 1
	b1 = b1 + 1
	bo = pc
	aG = ir
	goto hE
p:
	dQ = k + base.I32_wrap_i64(N)
	lf = N - 1
hH:
	lg = lf + 1
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa)+uint32(_consts[149]))))
	if pb&70 != 0 {
		dQ = dQ + 1
		lf = lg
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	r = lg
	goto c
a0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto i
cZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = 0
	goto c
c0:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o8 != 187 {
		N = aX
		goto p
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if o9 != 191 {
		N = aX
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	r = 3
	goto c
cB:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o6 != 39 {
		N = aX
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	in = k + 1
	lb = 1
hI:
	b0 = lb + 1
	dN = in + 1
	io = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(io)+uint32(_consts[149]))))
	if o7&8 != 0 {
		in = dN
		lb = b0
		goto hI
	}
	if io == 39 {
		goto hJ
	}
hK:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	dO = dN
	fM = b0
hL:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if dP == 0 {
		goto a1
	}
	if dP == 39 {
		goto a1
	}
	dO = dO + 1
	fM = fM + 1
	goto hL
cC:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(oV)+uint32(_consts[150]))))
	if 2 < uint32(oW) {
		N = aX
		goto p
	}
	dJ = k + 2
	k8 = 1
hM:
	z = k8 + 1
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+uint32(_consts[150]))))
	if uint32(oX) < 3 {
		dJ = dJ + 1
		k8 = z
		goto hM
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+uint32(_consts[149]))))
	if oY&70 != 0 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(z)-1))))
	q5 = int64(*(*uint8)(unsafe.Add(a, uint32(oZ)+uint32(_consts[137]))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	q6 = int64(*(*uint8)(unsafe.Add(a, uint32(ii)+uint32(_consts[137]))))
	q7 = base.I64_rem_s(z^(q5*3^q6<<2), int64(127))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(q7))+uint32(_consts[151]))))
	if ij != 0 {
		goto hO
	}
a2:
	r = z
	goto c
cD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ic == 0 {
		goto hP
	}
	id = ic
	L = 1
	ae = bW
hQ:
	dH = id & 255
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[149]))))
	if oS&70 != 0 {
		goto hR
	}
	if dH != 40 {
		goto a3
	}
	if ae <= 0 {
		goto a3
	}
	dI = k + base.I32_wrap_i64(L) + 1
	fI = L + 1
hS:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if bl == 0 {
		goto hT
	}
	k4 = fI + 1
	if bl != 41 {
		goto hU
	}
hV:
	if bl == 41 {
		ag = k4
		goto v
	}
hT:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = fI
	goto c
cE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	dG = k + 1
	k2 = bW
hW:
	k3 = k2 + 1
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if 246 <= uint32((oR-58)&255) {
		dG = dG + 1
		k2 = k3
		goto hW
	}
	ag = k3
	goto v
hX:
	dF = k + 1
	fH = 1
hY:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if ib == 0 {
		goto hZ
	}
	k1 = fH + 1
	if ib != 93 {
		dF = dF + 1
		fH = k1
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	r = k1
	goto c
ag:
	h9 = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = h9
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ia != 48 {
		goto U
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oN|32 != 120 {
		goto U
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+uint32(_consts[149]))))
	if oP&8 == 0 {
		goto U
	}
	dD = k + 3
	fG = 3
h0:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[149]))))
	if oQ&8 == 0 {
		goto h1
	}
h2:
	dD = dD + 1
	fG = fG + 1
	goto h0
cY:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 245 < uint32((oM-58)&255) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto i
h3:
	if aF == 39 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	r = bY
	goto c
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = k0
	goto c
h5:
	fE = 1
	h7 = h2
h6:
	if aF == h7&255 {
		goto h7
	}
	kZ = fE
h8:
	fF = kZ + 1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fF)))))
	if h8 != 0 {
		fE = fF
		h7 = h8
		goto h6
	}
	k0 = fF
	goto a4
cX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto i
cW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto i
cV:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto i
cI:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oK != 124 {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	r = 2
	goto c
cN:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oJ != 61 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	r = 2
	goto c
cL:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oI - 61 {
	case 0:
		goto ib
	case 1:
		goto ic
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto i
cK:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oH - 60 {
	case 0:
		goto id
	case 1:
		goto ie
	case 2:
		goto ig
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto i
cM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oG == 61 {
		goto ih
	}
	kY = 1
ii:
	r = kY
	goto c
cU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto i
cO:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oE != 42 {
		goto a0
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if h4 == 0 {
		goto a0
	}
	bk = k + 3
	bX = 3
	h5 = h4
ij:
	if h5&255 == 42 {
		goto ik
	}
il:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if h6 == 0 {
		kX = bX
		goto a5
	}
	bk = bk + 1
	bX = bX + 1
	h5 = h6
	goto ij
cT:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto i
cS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto i
cR:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto i
cQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto i
cP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto i
cJ:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oB - 45 {
	case 0:
		goto im
	default:
	case 17:
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto i
cF:
	dB = k + 1
	kU = bW
io:
	kV = kU + 1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	h3 = 1
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+uint32(_consts[149]))))
	if oA&h3 != 0 {
		dB = dB + h3
		kU = kV
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	r = kV
	goto c
cG:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if h2 != 0 {
		goto h5
	}
	k0 = 1
	goto a4
cH:
	if aF != 93 {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	r = 1
	goto c
in:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if oD == 62 {
		goto ip
	}
	kW = 2
iq:
	r = kW
	goto c
im:
	dC = k + 2
	fD = 2
ir:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	switch oC {
	case 0, 10:
		goto is
	default:
	}
	dC = dC + 1
	fD = fD + 1
	goto ir
is:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	r = fD
	goto c
ip:
	kW = 3
	goto iq
a5:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	r = kX
	goto c
it:
	kX = bX + 1
	goto a5
ik:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if oF == 47 {
		goto it
	}
	goto il
ih:
	kY = 2
	goto ii
id:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	r = 2
	goto c
ig:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	r = 2
	goto c
ie:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	r = 2
	goto c
ic:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	r = 2
	goto c
ib:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	r = 2
	goto c
ia:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto i
h9:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto i
h7:
	bY = fE + 1
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(bY)))))
	if oL != aF {
		goto h3
	}
	kZ = bY
	goto h8
h4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	r = bY
	goto c
h1:
	if dE != 95 {
		O = fG
		aJ = dE
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto h2
hZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = fH
	goto c
a6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	r = k7
	goto c
hP:
	k7 = 1
	goto a6
iu:
	if fL != 0 {
		ag = bZ
		goto v
	}
	k7 = bZ
	goto a6
V:
	goto iu
a7:
	fK = k6 + 1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fK)))))
	if ig != 0 {
		id = ig
		L = fK
		ae = fJ
		goto hQ
	}
	bZ = fK
	fL = fJ
	goto V
hR:
	k6 = L
	fJ = ae + 1
	goto a7
a3:
	if dH != 58 {
		bZ = L
		fL = ae
		goto V
	}
	k5 = L + 1
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(k5)))))
	if oU != 58 {
		bZ = L
		fL = ae
		goto V
	}
	k6 = k5
	fJ = ae
	goto a7
hU:
	ie = 1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[149]))))
	if oT&ie == 0 {
		dI = dI + ie
		fI = k4
		goto hS
	}
	goto hV
hN:
	N = z + 1
	goto p
a8:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[152]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = o5
	goto a2
hO:
	ik = ij
iv:
	bm = ik & 255
	q8 = int64(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[153]))))
	if z != q8 {
		goto J
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[154]))))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[155]))))
	if ii&223 != o0 {
		goto J
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[156]))))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o1 != o2&223 {
		goto J
	}
	if z < 3 {
		goto a8
	}
	k9 = z - 2
	dL = k + 2
	dM = dK + 23764818
iw:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if o3 != o4&223 {
		goto J
	}
	il = 1
	la = k9 - 1
	if la != 0 {
		k9 = la
		dL = dL + il
		dM = dM + il
		goto iw
	}
	goto a8
J:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[157]))))
	if im != 0 {
		ik = im
		goto iv
	}
	goto a2
a9:
	r = le + ld
	goto c
hJ:
	lc = 1
	if b0&lc == 0 {
		ld = b0
		le = lc
		goto a9
	}
	goto hK
ix:
	ld = fM
	le = base.I64_extend_i32_u(base.B2i32(dP != 0))
	goto a9
a1:
	goto ix
ba:
	if (aI|32)&255 != 101 {
		O = af
		aJ = aI
		goto C
	}
	ix = k + iv
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix+1))))
	if uint32((iy-58)&255) <= 245 {
		goto iy
	}
iz:
	if iw == 156 {
		goto iA
	}
iB:
	dX = base.I32_wrap_i64(af) + k + 2
	fQ = af + 2
iC:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if uint32((dY-58)&255) <= 245 {
		goto iD
	}
iE:
	dX = dX + 1
	fQ = fQ + 1
	goto iC
bb:
	aH = is
	fO = b1
	dT = 154
	dU = aG
	dR = aH
	fN = fO
	dS = dT
	it = dU
bc:
	if dR == 0 {
		goto iF
	}
	dV = base.I32_wrap_i64(fN)
	lh = fN
iG:
	iu = dV + 1
	fP = lh + 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV+(k+1)))))
	if 245 < uint32((dW-58)&255) {
		dV = iu
		lh = fP
		goto iG
	}
	if dW&255 != 95 {
		iv = iu
		af = fP
		aI = dW
		iw = it
		goto ba
	}
	aH = 0
	fO = fP
	dT = 183
	dR = aH
	fN = fO
	dS = dT
	goto bc
iH:
	is = 1
	goto bb
hF:
	ip = bo & 255
	if ip == 95 {
		iq = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = iq
		ir = iq
		goto hG
	}
	if ip != 46 {
		iv = bn
		af = b1
		aI = bo
		iw = aG
		goto ba
	}
	if aG != 156 {
		goto iH
	}
	is = 0
	goto bb
iF:
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	aH = 1
	dU = dS
	dR = aH
	it = dU
	goto bc
iy:
	switch iy - 43 {
	case 0, 2:
	default:
		O = af
		aJ = aI
		goto C
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ix+2))))
	if uint32((pd-58)&255) < 246 {
		O = af
		aJ = aI
		goto C
	}
	goto iz
iA:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto iB
iD:
	if dY&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto iE
	}
	O = fQ
	aJ = dY
	goto C
D:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(aO&255)+uint32(_consts[149]))))
	if pY&70 == 0 {
		aj = R
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	eq = base.I32_wrap_i64(R) + l + 1
	lI = R
iI:
	lJ = lI + 1
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(pZ)+uint32(_consts[149]))))
	if p0&70 != 0 {
		eq = eq + 1
		lI = lJ
		goto iI
	}
	aj = lJ
	goto w
W:
	bs = 0
	b7 = b2
	bt = iJ
	aL = iI
iJ:
	if uint32((bt-58)&255) <= 245 {
		goto iK
	}
	iZ = aL
iL:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(l+1)))))
	bs = bs + 1
	b7 = b7 + 1
	bt = pW
	aL = iZ
	goto iJ
q:
	eh = l + base.I32_wrap_i64(Q)
	lF = Q - 1
iM:
	lG = lF + 1
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(pU)+uint32(_consts[149]))))
	if pV&70 != 0 {
		eh = eh + 1
		lF = lG
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	s = lG
	goto d
bd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto j
dq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = 0
	goto d
dr:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pS != 187 {
		Q = aY
		goto q
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pT != 191 {
		Q = aY
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	s = 3
	goto d
c2:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pQ != 39 {
		Q = aY
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	iV = l + 1
	lB = 1
iN:
	b6 = lB + 1
	ee = iV + 1
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[149]))))
	if pR&8 != 0 {
		iV = ee
		lB = b6
		goto iN
	}
	if iW == 39 {
		goto iO
	}
iP:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	ef = ee
	f0 = b6
iQ:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if eg == 0 {
		goto be
	}
	if eg == 39 {
		goto be
	}
	ef = ef + 1
	f0 = f0 + 1
	goto iQ
c3:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(pF)+uint32(_consts[150]))))
	if 2 < uint32(pG) {
		Q = aY
		goto q
	}
	ea = l + 2
	ly = 1
iR:
	A = ly + 1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[150]))))
	if uint32(pH) < 3 {
		ea = ea + 1
		ly = A
		goto iR
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[149]))))
	if pI&70 != 0 {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(A)-1))))
	q9 = int64(*(*uint8)(unsafe.Add(a, uint32(pJ)+uint32(_consts[137]))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ra = int64(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[137]))))
	rb = base.I64_rem_s(A^(q9*3^ra<<2), int64(127))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rb))+uint32(_consts[151]))))
	if iR != 0 {
		goto iT
	}
bf:
	s = A
	goto d
c4:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iL == 0 {
		goto iU
	}
	iM = iL
	P = 1
	ah = b2
iV:
	d8 = iM & 255
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[149]))))
	if pC&70 != 0 {
		goto iW
	}
	if d8 != 40 {
		goto bg
	}
	if ah <= 0 {
		goto bg
	}
	d9 = l + base.I32_wrap_i64(P) + 1
	fW = P + 1
iX:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if bq == 0 {
		goto iY
	}
	lu = fW + 1
	if bq != 41 {
		goto iZ
	}
i0:
	if bq == 41 {
		aj = lu
		goto w
	}
iY:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = fW
	goto d
c5:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	d7 = l + 1
	ls = b2
i1:
	lt = ls + 1
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if 246 <= uint32((pB-58)&255) {
		d7 = d7 + 1
		ls = lt
		goto i1
	}
	aj = lt
	goto w
i2:
	d6 = l + 1
	fV = 1
i3:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if iK == 0 {
		goto i4
	}
	lr = fV + 1
	if iK != 93 {
		d6 = d6 + 1
		fV = lr
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	s = lr
	goto d
ah:
	iI = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = iI
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iJ != 48 {
		goto W
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if px|32 != 120 {
		goto W
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+uint32(_consts[149]))))
	if pz&8 == 0 {
		goto W
	}
	d4 = l + 3
	fU = 3
i5:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[149]))))
	if pA&8 == 0 {
		goto i6
	}
i7:
	d4 = d4 + 1
	fU = fU + 1
	goto i5
dp:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 245 < uint32((pw-58)&255) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto j
i8:
	if aK == 39 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	s = b4
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = lq
	goto d
ja:
	fS = 1
	iG = iB
jb:
	if aK == iG&255 {
		goto jc
	}
	lp = fS
jd:
	fT = lp + 1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fT)))))
	if iH != 0 {
		fS = fT
		iG = iH
		goto jb
	}
	lq = fT
	goto bh
do:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto j
dn:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto j
dm:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto j
c9:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pu != 124 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	s = 2
	goto d
de:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pt != 61 {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	s = 2
	goto d
dc:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch ps - 61 {
	case 0:
		goto jg
	case 1:
		goto jh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto j
db:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pr - 60 {
	case 0:
		goto ji
	case 1:
		goto jj
	case 2:
		goto jk
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto j
dd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pq == 61 {
		goto jl
	}
	lo = 1
jm:
	s = lo
	goto d
dl:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto j
df:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if po != 42 {
		goto bd
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if iD == 0 {
		goto bd
	}
	bp = l + 3
	b3 = 3
	iE = iD
jn:
	if iE&255 == 42 {
		goto jo
	}
jp:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if iF == 0 {
		ln = b3
		goto bi
	}
	bp = bp + 1
	b3 = b3 + 1
	iE = iF
	goto jn
dk:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto j
dj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto j
di:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto j
dh:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto j
dg:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto j
da:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pl - 45 {
	case 0:
		goto jq
	default:
	case 17:
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto j
c6:
	d2 = l + 1
	lk = b2
js:
	ll = lk + 1
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	iC = 1
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(pj)+uint32(_consts[149]))))
	if pk&iC != 0 {
		d2 = d2 + iC
		lk = ll
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	s = ll
	goto d
c7:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iB != 0 {
		goto ja
	}
	lq = 1
	goto bh
c8:
	if aK != 93 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	s = 1
	goto d
jr:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pn == 62 {
		goto jt
	}
	lm = 2
ju:
	s = lm
	goto d
jq:
	d3 = l + 2
	fR = 2
jv:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	switch pm {
	case 0, 10:
		goto jw
	default:
	}
	d3 = d3 + 1
	fR = fR + 1
	goto jv
jw:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	s = fR
	goto d
jt:
	lm = 3
	goto ju
bi:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	s = ln
	goto d
jx:
	ln = b3 + 1
	goto bi
jo:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if pp == 47 {
		goto jx
	}
	goto jp
jl:
	lo = 2
	goto jm
ji:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	s = 2
	goto d
jk:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	s = 2
	goto d
jj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	s = 2
	goto d
jh:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	s = 2
	goto d
jg:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	s = 2
	goto d
jf:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto j
je:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto j
jc:
	b4 = fS + 1
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(b4)))))
	if pv != aK {
		goto i8
	}
	lp = b4
	goto jd
i9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	s = b4
	goto d
i6:
	if d5 != 95 {
		R = fU
		aO = d5
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto i7
i4:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = fV
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	s = lx
	goto d
iU:
	lx = 1
	goto bj
jy:
	if fZ != 0 {
		aj = b5
		goto w
	}
	lx = b5
	goto bj
X:
	goto jy
bk:
	fY = lw + 1
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fY)))))
	if iO != 0 {
		iM = iO
		P = fY
		ah = fX
		goto iV
	}
	b5 = fY
	fZ = fX
	goto X
iW:
	lw = P
	fX = ah + 1
	goto bk
bg:
	if d8 != 58 {
		b5 = P
		fZ = ah
		goto X
	}
	lv = P + 1
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(lv)))))
	if pE != 58 {
		b5 = P
		fZ = ah
		goto X
	}
	lw = lv
	fX = ah
	goto bk
iZ:
	iN = 1
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[149]))))
	if pD&iN == 0 {
		d9 = d9 + iN
		fW = lu
		goto iX
	}
	goto i0
iS:
	Q = A + 1
	goto q
bl:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[152]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = pP
	goto bf
iT:
	iS = iR
jz:
	br = iS & 255
	rc = int64(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[153]))))
	if A != rc {
		goto K
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[154]))))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[155]))))
	if iQ&223 != pK {
		goto K
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[156]))))
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pL != pM&223 {
		goto K
	}
	if A < 3 {
		goto bl
	}
	lz = A - 2
	ec = l + 2
	ed = eb + 23764818
jA:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if pN != pO&223 {
		goto K
	}
	iT = 1
	lA = lz - 1
	if lA != 0 {
		lz = lA
		ec = ec + iT
		ed = ed + iT
		goto jA
	}
	goto bl
K:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[157]))))
	if iU != 0 {
		iS = iU
		goto jz
	}
	goto bf
bm:
	s = lE + lD
	goto d
iO:
	lC = 1
	if b6&lC == 0 {
		lD = b6
		lE = lC
		goto bm
	}
	goto iP
jB:
	lD = f0
	lE = base.I64_extend_i32_u(base.B2i32(eg != 0))
	goto bm
be:
	goto jB
bn:
	if (aN|32)&255 != 101 {
		R = ai
		aO = aN
		goto D
	}
	i5 = l + i3
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(i5+1))))
	if uint32((i6-58)&255) <= 245 {
		goto jC
	}
jD:
	if i4 == 156 {
		goto jE
	}
jF:
	eo = base.I32_wrap_i64(ai) + l + 2
	f4 = ai + 2
jG:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if uint32((ep-58)&255) <= 245 {
		goto jH
	}
jI:
	eo = eo + 1
	f4 = f4 + 1
	goto jG
bo:
	aM = i0
	f2 = b7
	ek = 154
	el = aL
	ei = aM
	f1 = f2
	ej = ek
	i1 = el
bp:
	if ei == 0 {
		goto jJ
	}
	em = base.I32_wrap_i64(f1)
	lH = f1
jK:
	i2 = em + 1
	f3 = lH + 1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+(l+1)))))
	if 245 < uint32((en-58)&255) {
		em = i2
		lH = f3
		goto jK
	}
	if en&255 != 95 {
		i3 = i2
		ai = f3
		aN = en
		i4 = i1
		goto bn
	}
	aM = 0
	f2 = f3
	ek = 183
	ei = aM
	f1 = f2
	ej = ek
	goto bp
jL:
	i0 = 1
	goto bo
iK:
	iX = bt & 255
	if iX == 95 {
		iY = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = iY
		iZ = iY
		goto iL
	}
	if iX != 46 {
		i3 = bs
		ai = b7
		aN = bt
		i4 = aL
		goto bn
	}
	if aL != 156 {
		goto jL
	}
	i0 = 0
	goto bo
jJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = ej
	aM = 1
	el = ej
	ei = aM
	i1 = el
	goto bp
jC:
	switch i6 - 43 {
	case 0, 2:
	default:
		R = ai
		aO = aN
		goto D
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(i5+2))))
	if uint32((pX-58)&255) < 246 {
		R = ai
		aO = aN
		goto D
	}
	goto jD
jE:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto jF
jH:
	if ep&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto jI
	}
	R = f4
	aO = ep
	goto D
jM:
	eV = eU
	eW = eT
	goto ai
E:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(aT&255)+uint32(_consts[149]))))
	if qH&70 == 0 {
		am = U
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eS = base.I32_wrap_i64(U) + n + 1
	mb = U
jN:
	mc = mb + 1
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[149]))))
	if qJ&70 != 0 {
		eS = eS + 1
		mb = mc
		goto jN
	}
	am = mc
	goto x
Y:
	by = 0
	cd = b8
	bz = jf
	aQ = je
jO:
	if uint32((bz-58)&255) <= 245 {
		goto jP
	}
	jv = aQ
jQ:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(by+(n+1)))))
	by = by + 1
	cd = cd + 1
	bz = qF
	aQ = jv
	goto jO
r:
	eJ = n + base.I32_wrap_i64(T)
	l8 = T - 1
jR:
	l9 = l8 + 1
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(qD)+uint32(_consts[149]))))
	if qE&70 != 0 {
		eJ = eJ + 1
		l8 = l9
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	t = l9
	goto e
bq:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto k
dR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = 0
	goto e
dS:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qB != 187 {
		T = aZ
		goto r
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if qC != 191 {
		T = aZ
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	t = 3
	goto e
dt:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qz != 39 {
		T = aZ
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	jr = n + 1
	l4 = 1
jS:
	cc = l4 + 1
	eG = jr + 1
	js = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(js)+uint32(_consts[149]))))
	if qA&8 != 0 {
		jr = eG
		l4 = cc
		goto jS
	}
	if js == 39 {
		goto jT
	}
jU:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eH = eG
	ge = cc
jV:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if eI == 0 {
		goto br
	}
	if eI == 39 {
		goto br
	}
	eH = eH + 1
	ge = ge + 1
	goto jV
du:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(qo)+uint32(_consts[150]))))
	if 2 < uint32(qp) {
		T = aZ
		goto r
	}
	eC = n + 2
	lY = 1
jW:
	B = lY + 1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[150]))))
	if uint32(qq) < 3 {
		eC = eC + 1
		lY = B
		goto jW
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+uint32(_consts[149]))))
	if qr&70 != 0 {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(B)-1))))
	rd = int64(*(*uint8)(unsafe.Add(a, uint32(qs)+uint32(_consts[137]))))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	re = int64(*(*uint8)(unsafe.Add(a, uint32(jm)+uint32(_consts[137]))))
	rf = base.I64_rem_s(B^(rd*3^re<<2), int64(127))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rf))+uint32(_consts[151]))))
	if jn != 0 {
		goto jY
	}
bs:
	t = B
	goto e
dv:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if jh == 0 {
		goto jZ
	}
	ji = jh
	S = 1
	ak = b8
j0:
	eA = ji & 255
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[149]))))
	if ql&70 != 0 {
		goto j1
	}
	if eA != 40 {
		goto bt
	}
	if ak <= 0 {
		goto bt
	}
	eB = n + base.I32_wrap_i64(S) + 1
	ga = S + 1
j2:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if bw == 0 {
		goto j3
	}
	lU = ga + 1
	if bw != 41 {
		goto j4
	}
j5:
	if bw == 41 {
		am = lU
		goto x
	}
j3:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = ga
	goto e
dw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	ez = n + 1
	lS = b8
j6:
	lT = lS + 1
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if 246 <= uint32((qk-58)&255) {
		ez = ez + 1
		lS = lT
		goto j6
	}
	am = lT
	goto x
j7:
	ey = n + 1
	f9 = 1
j8:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if jg == 0 {
		goto j9
	}
	lR = f9 + 1
	if jg != 93 {
		ey = ey + 1
		f9 = lR
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	t = lR
	goto e
aj:
	je = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = je
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if jf != 48 {
		goto Y
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qg|32 != 120 {
		goto Y
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+uint32(_consts[149]))))
	if qi&8 == 0 {
		goto Y
	}
	ew = n + 3
	f8 = 3
ka:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[149]))))
	if qj&8 == 0 {
		goto kb
	}
kc:
	ew = ew + 1
	f8 = f8 + 1
	goto ka
dQ:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if 245 < uint32((qf-58)&255) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto k
kd:
	if aP == 39 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	t = ca
	goto e
bu:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = lQ
	goto e
kf:
	f6 = 1
	jc = i7
kg:
	if aP == jc&255 {
		goto kh
	}
	lP = f6
ki:
	f7 = lP + 1
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(f7)))))
	if jd != 0 {
		f6 = f7
		jc = jd
		goto kg
	}
	lQ = f7
	goto bu
dP:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto k
dO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto k
dN:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto k
dA:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qd != 124 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	t = 2
	goto e
dF:
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qc != 61 {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	t = 2
	goto e
dD:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qb - 61 {
	case 0:
		goto kl
	case 1:
		goto km
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto k
dC:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qa - 60 {
	case 0:
		goto kn
	case 1:
		goto ko
	case 2:
		goto kp
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto k
dE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p9 == 61 {
		goto kq
	}
	lO = 1
kr:
	t = lO
	goto e
dM:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto k
dG:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if p7 != 42 {
		goto bq
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if i9 == 0 {
		goto bq
	}
	bv = n + 3
	b9 = 3
	ja = i9
ks:
	if ja&255 == 42 {
		goto kt
	}
ku:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if jb == 0 {
		lN = b9
		goto bv
	}
	bv = bv + 1
	b9 = b9 + 1
	ja = jb
	goto ks
dL:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto k
dK:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto k
dJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto k
dI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto k
dH:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto k
dB:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch p4 - 45 {
	case 0:
		goto kv
	default:
	case 17:
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto k
dx:
	eu = n + 1
	lK = b8
kx:
	lL = lK + 1
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	i8 = 1
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(p2)+uint32(_consts[149]))))
	if p3&i8 != 0 {
		eu = eu + i8
		lK = lL
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	t = lL
	goto e
dy:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if i7 != 0 {
		goto kf
	}
	lQ = 1
	goto bu
dz:
	if aP != 93 {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	t = 1
	goto e
kw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if p6 == 62 {
		goto ky
	}
	lM = 2
kz:
	t = lM
	goto e
kv:
	ev = n + 2
	f5 = 2
kA:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	switch p5 {
	case 0, 10:
		goto kB
	default:
	}
	ev = ev + 1
	f5 = f5 + 1
	goto kA
kB:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	t = f5
	goto e
ky:
	lM = 3
	goto kz
bv:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	t = lN
	goto e
kC:
	lN = b9 + 1
	goto bv
kt:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if p8 == 47 {
		goto kC
	}
	goto ku
kq:
	lO = 2
	goto kr
kn:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	t = 2
	goto e
kp:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	t = 2
	goto e
ko:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	t = 2
	goto e
km:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	t = 2
	goto e
kl:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	t = 2
	goto e
kk:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto k
kj:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto k
kh:
	ca = f6 + 1
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(ca)))))
	if qe != aP {
		goto kd
	}
	lP = ca
	goto ki
ke:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	t = ca
	goto e
kb:
	if ex != 95 {
		U = f8
		aT = ex
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto kc
j9:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = f9
	goto e
bw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	t = lX
	goto e
jZ:
	lX = 1
	goto bw
kD:
	if gd != 0 {
		am = cb
		goto x
	}
	lX = cb
	goto bw
Z:
	goto kD
bx:
	gc = lW + 1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(gc)))))
	if jk != 0 {
		ji = jk
		S = gc
		ak = gb
		goto j0
	}
	cb = gc
	gd = gb
	goto Z
j1:
	lW = S
	gb = ak + 1
	goto bx
bt:
	if eA != 58 {
		cb = S
		gd = ak
		goto Z
	}
	lV = S + 1
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(lV)))))
	if qn != 58 {
		cb = S
		gd = ak
		goto Z
	}
	lW = lV
	gb = ak
	goto bx
j4:
	jj = 1
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[149]))))
	if qm&jj == 0 {
		eB = eB + jj
		ga = lU
		goto j2
	}
	goto j5
jX:
	T = B + 1
	goto r
by:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[152]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = qy
	goto bs
jY:
	jo = jn
kE:
	bx = jo & 255
	rg = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[153]))))
	if B != rg {
		goto L
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[154]))))
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[155]))))
	if jm&223 != qt {
		goto L
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[156]))))
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qu != qv&223 {
		goto L
	}
	if B < 3 {
		goto by
	}
	lZ = B - 2
	eE = n + 2
	eF = eD + 23764818
kF:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if qw != qx&223 {
		goto L
	}
	jp = 1
	l3 = lZ - 1
	if l3 != 0 {
		lZ = l3
		eE = eE + jp
		eF = eF + jp
		goto kF
	}
	goto by
L:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[157]))))
	if jq != 0 {
		jo = jq
		goto kE
	}
	goto bs
bz:
	t = l7 + l6
	goto e
jT:
	l5 = 1
	if cc&l5 == 0 {
		l6 = cc
		l7 = l5
		goto bz
	}
	goto jU
kG:
	l6 = ge
	l7 = base.I64_extend_i32_u(base.B2i32(eI != 0))
	goto bz
br:
	goto kG
bA:
	if (aS|32)&255 != 101 {
		U = al
		aT = aS
		goto E
	}
	jB = n + jz
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+1))))
	if uint32((jC-58)&255) <= 245 {
		goto kH
	}
kI:
	if jA == 156 {
		goto kJ
	}
kK:
	eQ = base.I32_wrap_i64(al) + n + 2
	gi = al + 2
kL:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if uint32((eR-58)&255) <= 245 {
		goto kM
	}
kN:
	eQ = eQ + 1
	gi = gi + 1
	goto kL
bB:
	aR = jw
	gg = cd
	eM = 154
	eN = aQ
	eK = aR
	gf = gg
	eL = eM
	jx = eN
bC:
	if eK == 0 {
		goto kO
	}
	eO = base.I32_wrap_i64(gf)
	ma = gf
kP:
	jy = eO + 1
	gh = ma + 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO+(n+1)))))
	if 245 < uint32((eP-58)&255) {
		eO = jy
		ma = gh
		goto kP
	}
	if eP&255 != 95 {
		jz = jy
		al = gh
		aS = eP
		jA = jx
		goto bA
	}
	aR = 0
	gg = gh
	eM = 183
	eK = aR
	gf = gg
	eL = eM
	goto bC
kQ:
	jw = 1
	goto bB
jP:
	jt = bz & 255
	if jt == 95 {
		ju = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = ju
		jv = ju
		goto jQ
	}
	if jt != 46 {
		jz = by
		al = cd
		aS = bz
		jA = aQ
		goto bA
	}
	if aQ != 156 {
		goto kQ
	}
	jw = 0
	goto bB
kO:
	*(*int32)(unsafe.Add(a, uint32(g))) = eL
	aR = 1
	eN = eL
	eK = aR
	jx = eN
	goto bC
kH:
	switch jC - 43 {
	case 0, 2:
	default:
		U = al
		aT = aS
		goto E
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(jB+2))))
	if uint32((qG-58)&255) < 246 {
		U = al
		aT = aS
		goto E
	}
	goto kI
kJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto kK
kM:
	if eR&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto kN
	}
	U = gi
	aT = eR
	goto E
N:
	if 0 < bB {
		et = eT
		bu = bB
		goto ds
	}
	goto jM
dU:
	jD = 22
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = jD
	eU = jD
	bB = bu - 1
	goto N
dT:
	eU = 22
	bB = bu + 1
	goto N
e0:
	Fn19987(m, bD, 0)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto F
	}
	goto m
	goto m
}
func Fn21175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, c0, f, c1, c2, a8, c3, c4, a9, c5, S, ba, c6, c7, h, i int32
	var an, bb, bc, bd, ao, be, E, bf, T, bg, ap, bh, bi, aq, U, bj int32
	var bk, bl, bm, bn, bo, c8, bp, j, V, c9, bq, k, l, ar, br, bs int32
	var bt, as, bu, F, bv, W, bw, at, bx, by, au, X, bz, bA, bB, bC int32
	var bD, bE, da, bF, n, bG, bH, o, Y, B, G, b, bI, db, dc, dd int32
	var H, I, av, Z, de, aw, ax, df, dg, bJ, bK, C, ay, aa, bL, dh int32
	var bM, bN, di, dj, dk, bO, ab, bP, bQ, az, aA, bR, dl, aB, bS, aC int32
	var z, dm, dn, do, dp, dq, dr, ds, dt, bT, aD, du, dv, p, q, aE int32
	var bU, bV, bW, aF, bX, J, bY, ac, bZ, aG, b0, b1, aH, ad, b2, b3 int32
	var b4, b5, b6, b7, dw, b8, r, c, b9, dx, dy, dz, K, L, aI, ae int32
	var dA, aJ, aK, dB, dC, ca, cb, D, aL, af, cc, dD, cd, ce, dE, dF int32
	var dG, cf, ag, cg, ch, aM, aN, ci, dH, aO, cj, aP, A, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, ck, aQ, dQ, dR, s, t, aR, cl, cm, cn, aS int32
	var co, N, cp, ah, cq, aT, cr, cs, aU, ai, ct, cu, cv, cw, cx, cy int32
	var dS, cz, u, aV, dT, dU, v, w, aW, cA, cB, cC, aX, cD, O, cE int32
	var aj, cF, aY, cG, cH, aZ, ak, cI, cJ, cK, cL, cM, cN, dV, cO, x int32
	var cP, cQ, P, al, cR, a0, cS, cT, a1, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5 int32
	var Q, d6, cU, d7, cV, y, g, am, d, a2, cW, d8, e, a3, cX, d9 int64
	var a4, ea, cY, cZ, a5, a6, a7 int64
	_, _ = d0, d2
	R = 0
	c0 = m.G0
	f = c0 - 16
	m.G0 = f
	c1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = c1 + c2
	if a8 == R {
		goto n
	}
	Q = 64
o:
	if uint64(Q) < uint64(base.I64_extend_i32_u(a8)) {
		Q = Q << 1
		goto o
	}
	c3 = Fn19928(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto f
	}
	if c3 != 0 {
		goto h
	}
	a9 = Fn19932(m, 0, Q)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto f
	}
	if a9 == 0 {
		goto h
	}
	S = a9
	ba = base.I32_wrap_i64(Q)
p:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c6 != 0 {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c7 <= 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = f + 8
	an = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= an {
		goto r
	}
	bb = 255
	bc = an & bb
	bd = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	ao = bd & bb
	if 0 <= bd {
		goto s
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	E = (be&127 | bc<<14) & 2080895
	if 0 <= be {
		goto t
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	T = (ao<<14 | bf&127) & 2080895
	if 0 <= bf {
		goto u
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ap = bg | E<<14
	bh = base.I32_extend8_s(bg)
	if 0 <= bh {
		goto v
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	aq = bi&255 | T<<14
	U = T | E<<7
	if 0 <= bi {
		goto w
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	bk = bj&255 | ap<<14
	if 0 <= bj {
		goto x
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	bn = bm&255 | aq<<14
	bo = bk & 2080895
	if 0 <= bm {
		goto y
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bp = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bn<<8&532709120|(c8|bo<<(uint(bp)%32))) | base.I64_extend_i32_u(int32(uint32(bh)>>3)&bp|U<<4)<<32
	j = 9
a:
	d6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = j
	cU = d6
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 < c9 {
		goto A
	}
	if V < 0 {
		cT = R
		goto B
	}
	bG = 1
	bH = -1
	cV = 0
C:
	o = V
	Y = bG
	y = cU
	B = bH
	G = R
	g = cV
	am = 0
i:
	if Y&1 == 0 {
		goto j
	}
	if base.B2i32(0 <= B)&base.B2i32(g <= y) != 0 {
		goto j
	}
	b = G + S
	d = y - am
	if uint64(d) <= 127 {
		goto D
	}
	if uint64(d) <= 16383 {
		goto E
	}
	if uint64(d) <= 72057594037927935 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	aC = base.I32_wrap_i64(d)
	z = 128
	dm = int32(uint32(aC)>>8) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(dm)
	dn = int32(uint32(aC)>>15) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(dn)
	do = int32(uint32(aC)>>22) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(do)
	dp = base.I32_wrap_i64(int64(uint64(d)>>29)) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dp)
	dq = base.I32_wrap_i64(int64(uint64(d)>>36)) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dq)
	dr = base.I32_wrap_i64(int64(uint64(d)>>43)) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dr)
	ds = base.I32_wrap_i64(int64(uint64(d)>>50)) | z
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ds)
	dt = base.I32_wrap_i64(int64(uint64(d)>>57)) | z
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dt)
	bT = 9
G:
	aD = bT
k:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if du <= o {
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = dv + o
	q = f + 8
	aE = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= aE {
		goto I
	}
	bU = 255
	bV = aE & bU
	bW = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	aF = bW & bU
	if 0 <= bW {
		goto J
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	J = (bX&127 | bV<<14) & 2080895
	if 0 <= bX {
		goto K
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	ac = (aF<<14 | bY&127) & 2080895
	if 0 <= bY {
		goto L
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aG = bZ | J<<14
	b0 = base.I32_extend8_s(bZ)
	if 0 <= b0 {
		goto M
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(p)+5)))
	aH = b1&255 | ac<<14
	ad = ac | J<<7
	if 0 <= b1 {
		goto N
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(p)+6)))
	b3 = b2&255 | aG<<14
	if 0 <= b2 {
		goto O
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(p)+7)))
	b6 = b5&255 | aH<<14
	b7 = b3 & 2080895
	if 0 <= b5 {
		goto P
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	b8 = 15
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(b6<<8&532709120|(dw|b7<<(uint(b8)%32))) | base.I64_extend_i32_u(int32(uint32(b0)>>3)&b8|ad<<4)<<32
	r = 9
b:
	d8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cQ = r + o
	cZ = d8 + y
Q:
	P = cQ
	a5 = cZ
	al = B
	cR = aD
	a6 = g
	a7 = y
R:
	a0 = cR + G
	cS = base.B2i32(0 <= P)
	if 0 <= P {
		o = P
		Y = cS
		y = a5
		B = al
		G = a0
		g = a6
		am = a7
		goto i
	}
	if 0 <= al {
		o = P
		Y = cS
		y = a5
		B = al
		G = a0
		g = a6
		am = a7
		goto i
	}
	cT = a0
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cT
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	if a1 == 0 {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, _consts[141]))
	if dW != 0 {
		goto S
	}
T:
	d4 = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[d4].(func(*base.Module, int32))(m, a1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto f
	}
g:
	m.G0 = f + 16
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto g
n:
	S = R
	ba = 0
	goto p
f:
	return
q:
	V = -1
	cU = 0
	goto z
r:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(an) & 255
	j = 1
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bc<<7&16256 | ao)
	j = 2
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(E | ao<<7&16256)
	j = 3
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(T | E<<7)
	j = 4
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(ap|T<<7) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	j = 5
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aq|ap<<7&266354560) | base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
	j = 6
	goto a
x:
	bl = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bk&-266354561|aq<<(uint(bl)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(U)>>11))<<32
	j = bl
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(bn&-266354561|bo<<7) | base.I64_extend_i32_u(int32(uint32(U)>>4))<<32
	j = 8
	goto a
A:
	bq = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = f + 8
	ar = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if bq <= ar {
		goto U
	}
	br = 255
	bs = ar & br
	bt = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	as = bt & br
	if 0 <= bt {
		goto V
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	F = (bu&127 | bs<<14) & 2080895
	if 0 <= bu {
		goto W
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	W = (as<<14 | bv&127) & 2080895
	if 0 <= bv {
		goto X
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	at = bw | F<<14
	bx = base.I32_extend8_s(bw)
	if 0 <= bx {
		goto Y
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	au = by&255 | W<<14
	X = W | F<<7
	if 0 <= by {
		goto Z
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	bA = bz&255 | at<<14
	if 0 <= bz {
		goto aa
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	bD = bC&255 | au<<14
	bE = bA & 2080895
	if 0 <= bC {
		goto ab
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	bF = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bD<<8&532709120|(da|bE<<(uint(bF)%32))) | base.I64_extend_i32_u(int32(uint32(bx)>>3)&bF|X<<4)<<32
	n = 9
c:
	d7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bG = base.B2i32(bq <= V)
	bH = n
	cV = d7
	goto C
U:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ar) & 255
	n = 1
	goto c
V:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bs<<7&16256 | as)
	n = 2
	goto c
W:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(F | as<<7&16256)
	n = 3
	goto c
X:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(W | F<<7)
	n = 4
	goto c
Y:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(at|W<<7) | base.I64_extend_i32_u(int32(uint32(F)>>18))<<32
	n = 5
	goto c
Z:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(au|at<<7&266354560) | base.I64_extend_i32_u(int32(uint32(X)>>18))<<32
	n = 6
	goto c
aa:
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bA&-266354561|au<<(uint(bB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(X)>>11))<<32
	n = bB
	goto c
ab:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bD&-266354561|bE<<7) | base.I64_extend_i32_u(int32(uint32(X)>>4))<<32
	n = 8
	goto c
j:
	c = G + S
	e = g - am
	if uint64(e) <= 127 {
		goto ac
	}
	if uint64(e) <= 16383 {
		goto ad
	}
	if uint64(e) <= 72057594037927935 {
		goto ae
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	aP = base.I32_wrap_i64(e)
	A = 128
	dI = int32(uint32(aP)>>8) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(dI)
	dJ = int32(uint32(aP)>>15) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(dJ)
	dK = int32(uint32(aP)>>22) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(dK)
	dL = base.I32_wrap_i64(int64(uint64(e)>>29)) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(dL)
	dM = base.I32_wrap_i64(int64(uint64(e)>>36)) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(dM)
	dN = base.I32_wrap_i64(int64(uint64(e)>>43)) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(dN)
	dO = base.I32_wrap_i64(int64(uint64(e)>>50)) | A
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(dO)
	dP = base.I32_wrap_i64(int64(uint64(e)>>57)) | A
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dP)
	ck = 9
af:
	aQ = ck
l:
	if base.B2i32(g == y)&Y == 0 {
		goto ag
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dQ <= o {
		aV = -1
		a4 = g
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = dR + o
	t = f + 8
	aR = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= aR {
		goto ah
	}
	cl = 255
	cm = aR & cl
	cn = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	aS = cn & cl
	if 0 <= cn {
		goto ai
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	N = (co&127 | cm<<14) & 2080895
	if 0 <= co {
		goto aj
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	ah = (aS<<14 | cp&127) & 2080895
	if 0 <= cp {
		goto ak
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	aT = cq | N<<14
	cr = base.I32_extend8_s(cq)
	if 0 <= cr {
		goto al
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(s)+5)))
	aU = cs&255 | ah<<14
	ai = ah | N<<7
	if 0 <= cs {
		goto am
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(s)+6)))
	cu = ct&255 | aT<<14
	if 0 <= ct {
		goto an
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(s)+7)))
	cx = cw&255 | aU<<14
	cy = cu & 2080895
	if 0 <= cw {
		goto ao
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	cz = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cx<<8&532709120|(dS|cy<<(uint(cz)%32))) | base.I64_extend_i32_u(int32(uint32(cr)>>3)&cz|ai<<4)<<32
	u = 9
d:
	d9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aV = u + o
	a4 = d9 + g
m:
	dT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dT <= B {
		goto ap
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = dU + B
	w = f + 8
	aW = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if 0 <= aW {
		goto aq
	}
	cA = 255
	cB = aW & cA
	cC = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	aX = cC & cA
	if 0 <= cC {
		goto ar
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	O = (cD&127 | cB<<14) & 2080895
	if 0 <= cD {
		goto as
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	aj = (aX<<14 | cE&127) & 2080895
	if 0 <= cE {
		goto at
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	aY = cF | O<<14
	cG = base.I32_extend8_s(cF)
	if 0 <= cG {
		goto au
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(v)+5)))
	aZ = cH&255 | aj<<14
	ak = aj | O<<7
	if 0 <= cH {
		goto av
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(v)+6)))
	cJ = cI&255 | aY<<14
	if 0 <= cI {
		goto aw
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(v)+7)))
	cM = cL&255 | aZ<<14
	cN = cJ & 2080895
	if 0 <= cL {
		goto ax
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	cO = 15
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cM<<8&532709120|(dV|cN<<(uint(cO)%32))) | base.I64_extend_i32_u(int32(uint32(cG)>>3)&cO|ak<<4)<<32
	x = 9
e:
	ea = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cP = x + B
	cY = ea + g
ay:
	P = aV
	a5 = a4
	al = cP
	cR = aQ
	a6 = cY
	a7 = g
	goto R
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	aD = 1
	goto k
E:
	bI = base.I32_wrap_i64(d)
	db = bI & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(db)
	dc = int32(uint32(bI)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dc)
	aD = 2
	goto k
F:
	dd = m.G0
	H = dd - 16
	a2 = d
	I = 1
	av = H + 3
	Z = 0
az:
	de = base.I32_wrap_i64(a2) | 128
	*(*uint8)(unsafe.Add(a, uint32(Z+(H+6)))) = uint8(de)
	aw = 1
	ax = Z + aw
	cW = int64(uint64(a2) >> 7)
	if cW != 0 {
		a2 = cW
		I = I + aw
		av = av + aw
		Z = ax
		goto az
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	dg = df & 127
	*(*uint8)(unsafe.Add(a, uint32(H)+6)) = uint8(dg)
	bJ = I & 3
	bK = 0
	if 4 <= uint32(I) {
		goto aA
	}
	bP = Z
	bQ = bK
aB:
	az = b + bQ
	aA = H + 6 + bP
	bR = bJ
aC:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(dl)
	aB = 1
	bS = bR - aB
	if bS != 0 {
		az = az + aB
		aA = aA - aB
		bR = bS
		goto aC
	}
aD:
	bT = ax
	goto G
aA:
	C = av
	ay = bK
aE:
	aa = b + ay
	bL = 3
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(C+bL))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(dh)
	bM = 1
	bN = 2
	di = int32(*(*uint8)(unsafe.Add(a, uint32(C+bN))))
	*(*uint8)(unsafe.Add(a, uint32(aa+bM))) = uint8(di)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(C+bM))))
	*(*uint8)(unsafe.Add(a, uint32(aa+bN))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(aa+bL))) = uint8(dk)
	bO = 4
	ab = ay + bO
	if I&-4 != ab {
		C = C - bO
		ay = ab
		goto aE
	}
	if bJ == 0 {
		goto aD
	}
	bP = ab ^ -1 + ax
	bQ = ab
	goto aB
H:
	cQ = -1
	cZ = y
	goto Q
I:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(aE) & 255
	r = 1
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(bV<<7&16256 | aF)
	r = 2
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(J | aF<<7&16256)
	r = 3
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(ac | J<<7)
	r = 4
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(aG|ac<<7) | base.I64_extend_i32_u(int32(uint32(J)>>18))<<32
	r = 5
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(aH|aG<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>18))<<32
	r = 6
	goto b
O:
	b4 = 7
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(b3&-266354561|aH<<(uint(b4)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>11))<<32
	r = b4
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(b6&-266354561|b7<<7) | base.I64_extend_i32_u(int32(uint32(ad)>>4))<<32
	r = 8
	goto b
ac:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	aQ = 1
	goto l
ad:
	b9 = base.I32_wrap_i64(e)
	dx = b9 & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(dx)
	dy = int32(uint32(b9)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dy)
	aQ = 2
	goto l
ae:
	dz = m.G0
	K = dz - 16
	a3 = e
	L = 1
	aI = K + 3
	ae = 0
aF:
	dA = base.I32_wrap_i64(a3) | 128
	*(*uint8)(unsafe.Add(a, uint32(ae+(K+6)))) = uint8(dA)
	aJ = 1
	aK = ae + aJ
	cX = int64(uint64(a3) >> 7)
	if cX != 0 {
		a3 = cX
		L = L + aJ
		aI = aI + aJ
		ae = aK
		goto aF
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+6)))
	dC = dB & 127
	*(*uint8)(unsafe.Add(a, uint32(K)+6)) = uint8(dC)
	ca = L & 3
	cb = 0
	if 4 <= uint32(L) {
		goto aG
	}
	cg = ae
	ch = cb
aH:
	aM = c + ch
	aN = K + 6 + cg
	ci = ca
aI:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(dH)
	aO = 1
	cj = ci - aO
	if cj != 0 {
		aM = aM + aO
		aN = aN - aO
		ci = cj
		goto aI
	}
aJ:
	ck = aK
	goto af
aG:
	D = aI
	aL = cb
aK:
	af = c + aL
	cc = 3
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(D+cc))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dD)
	cd = 1
	ce = 2
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(D+ce))))
	*(*uint8)(unsafe.Add(a, uint32(af+cd))) = uint8(dE)
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(D+cd))))
	*(*uint8)(unsafe.Add(a, uint32(af+ce))) = uint8(dF)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(af+cc))) = uint8(dG)
	cf = 4
	ag = aL + cf
	if L&-4 != ag {
		D = D - cf
		aL = ag
		goto aK
	}
	if ca == 0 {
		goto aJ
	}
	cg = ag ^ -1 + aK
	ch = ag
	goto aH
ag:
	aV = o
	a4 = y
	goto m
ah:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aR) & 255
	u = 1
	goto d
ai:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cm<<7&16256 | aS)
	u = 2
	goto d
aj:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(N | aS<<7&16256)
	u = 3
	goto d
ak:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ah | N<<7)
	u = 4
	goto d
al:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aT|ah<<7) | base.I64_extend_i32_u(int32(uint32(N)>>18))<<32
	u = 5
	goto d
am:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aU|aT<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
	u = 6
	goto d
an:
	cv = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cu&-266354561|aU<<(uint(cv)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ai)>>11))<<32
	u = cv
	goto d
ao:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(cx&-266354561|cy<<7) | base.I64_extend_i32_u(int32(uint32(ai)>>4))<<32
	u = 8
	goto d
ap:
	cP = -1
	cY = g
	goto ay
aq:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aW) & 255
	x = 1
	goto e
ar:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cB<<7&16256 | aX)
	x = 2
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(O | aX<<7&16256)
	x = 3
	goto e
at:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aj | O<<7)
	x = 4
	goto e
au:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aY|aj<<7) | base.I64_extend_i32_u(int32(uint32(O)>>18))<<32
	x = 5
	goto e
av:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aZ|aY<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ak)>>18))<<32
	x = 6
	goto e
aw:
	cK = 7
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cJ&-266354561|aZ<<(uint(cK)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ak)>>11))<<32
	x = cK
	goto e
ax:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(cM&-266354561|cN<<7) | base.I64_extend_i32_u(int32(uint32(ak)>>4))<<32
	x = 8
	goto e
S:
	dX = *(*int32)(unsafe.Add(a, _consts[143]))
	dY = m.T0[dX].(func(*base.Module, int32) int32)(m, a1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto f
	}
	d0 = 25704416
	d1 = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = d1 - dY
	d2 = 25704452
	d3 = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = d3 - 1
	goto T
}
func Fn21302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, u, W, X, f, b, v, p, w, Y, x, y, Z, aa, q, z int32
	var i, j, ab, ac, ad, c, k, ae, af, ag, A, ah, r, s, B, ai int32
	var aj, l, ak, al, am, an, n, C, ao, ap, D, E, aq, ar, as, F int32
	var G, at, au, d, av, aw, t, ax, ay, az, H, I, e, J, K, aA int32
	var L, N, aB, g, O, aC, P, Q, R, aD, aE, aF, S, aG, h, aH int32
	var aI, aJ, T int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, U, V, aT, aU, aV, aW, aX int64
	var aY, aZ, a0 int64
	_ = aI
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if o != 0 {
		f = l0 + 40
		goto d
	}
	u = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W == u {
		f = u
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = X
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 0
	p = l0 + (v-o)<<2 + 68
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w == v {
		goto g
	}
	q = w
h:
	z = 0
	if f == z {
		h = z
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	j = *(*int32)(unsafe.Add(a, uint32(q)+24))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if uint32(ab<<8|ac) <= uint32(i) {
		h = 4
		goto c
	}
	if l2 == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if l2 <= A {
		goto j
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if an == 0 {
		goto k
	}
	H = A
l:
	I = 23768744
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
		g = I
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if J == 0 {
		goto f
	}
	K = l2 - H + 1
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	if uint32(aA) <= uint32(K) {
		goto f
	}
	g = J + K*40
e:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if O&8192 != 0 {
		goto m
	}
n:
	if e != 0 {
		goto o
	}
p:
	Fn20073(m, l1, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	h = 0
c:
	return h
q:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = Fn19974(m, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if t != 101 {
		goto r
	}
	T = 0
s:
	return T
g:
	if o != 1 {
		goto t
	}
	x = l0 + 48
u:
	aK = *(*int64)(unsafe.Add(a, uint32(x)))
	y = Fn21296(m, b, aK, 0, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y != 0 {
		h = y
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aa
	goto h
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = Y + 8
	goto u
a:
	return 0
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	c = j + ad*i
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	U = aL<<48 | aM<<56 | aN<<40 | aO<<32 | aP<<24 | aQ<<16 | aR<<8 + aS
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if ae&144 == 0 {
		ag = 4
		*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ag)
		*(*int64)(unsafe.Add(a, uint32(k))) = U
		goto b
	}
	Fn19987(m, k, U)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(j+ah*i+l2<<2+r)))
	B = int32(uint32((s^base.I32_rotr(s, int32(16)))&-16711936)>>(uint(r)%32)) ^ base.I32_rotr(s, r)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if ai == 0 {
		goto v
	}
	V = base.I64_extend_i32_s(B)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if ak&144 != 0 {
		goto w
	}
	am = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(l))) = V
	goto b
v:
	Fn20066(m, l1, base.F64_promote_f32(base.F32_reinterpret_i32(B)))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
w:
	Fn19987(m, l, V)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
k:
	n = l0 + 36
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C != 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = 0
	E = Fn19971(m, ao, ap, -1, 128, D, n, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if E != 0 {
		h = E
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	F = ar
	G = as
y:
	at = *(*int32)(unsafe.Add(a, uint32(q)+24))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	d = at + F*au
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	Fn20095(m, G, 1, aT<<48|aU<<56|aV<<40|aW<<32|aX<<24|aY<<16|aZ<<8+a0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	t = Fn19972(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if t != 100 {
		goto q
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	H = az
	goto l
x:
	F = i
	G = C
	goto y
f:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = 25
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = N
	Fn19992(m, L, N)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = I
	goto e
m:
	aC = O&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aC)
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if Q == 0 {
		goto z
	}
A:
	aE = Fn19983(m, P, Q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = aE
B:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = S
	goto p
z:
	R = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if aD == R {
		S = R
		goto B
	}
	goto A
r:
	T = t
	goto s
}
func Fn21822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, I, g, J, c, K, r, b, L, l, N, e, O, P, s, Q int32
	var R, S, o, T, t, U, V, u, W, v, X, Y, w, Z, x, y int32
	var i, d, aa, ab, ac, z, ad, ae, af, ag, ah, ai, A, aj, ak, n int32
	var f, al, am, B, an, ao, ap, aq, ar, C, as, D, at, au, av, j int32
	var p, aw, ax, E, ay, az, k, F, aA, G, aB, aC, aD, aE, aF, h int32
	var aG, H int32
	q = 0
	I = m.G0
	g = I - 16
	m.G0 = g
	J = m.G0
	c = J - 928
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	r = g + 12
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	b = l2 + 48
g:
	*(*int32)(unsafe.Add(a, uint32(c)+924)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if L != 0 {
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if S == 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = Fn28008(m, w, 10, Z)
	a = m.M
	if x != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+924))
	if at == 900 {
		goto g
	}
n:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+80)))
	av = au & 253
	*(*uint8)(unsafe.Add(a, uint32(l2)+80)) = uint8(av)
o:
	j = 0
c:
	m.G0 = c + 928
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	if aw&64 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	if p == 421 {
		goto r
	}
	H = j
s:
	m.G0 = g + 16
	return H
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	e = l - N
	if uint32(l) < uint32(e) {
		goto d
	}
	if e == l {
		goto d
	}
	if e == 0 {
		goto t
	}
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+e))) = uint8(R)
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 0
	goto i
t:
	if l != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto d
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	goto x
u:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, s, s+(l-e), e)
	goto v
j:
	o = Fn21396(m, l0, 0, c+16, 900, c+924)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+924))
	if t == 0 {
		goto z
	}
	u = Fn22169(m, b, c+16, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if u != 0 {
		j = u
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+924))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = v + X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v + Y
	goto k
a:
	return 0
y:
	if o == 81 {
		goto o
	}
	j = o
	goto c
z:
	U = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	Fn21514(m, l0, 9244491, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = 56
	goto c
l:
	y = x
	i = w
A:
	d = y - i + 1
	aa = Fn28008(m, i, 0, d)
	a = m.M
	if aa != 0 {
		goto B
	}
	Fn21513(m, l0, 1, i, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = Fn21886(m, l0, 2, i, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if z != 0 {
		j = z
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, K, i, d, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(d) < uint32(ak) {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
G:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = Fn28008(m, C, 10, as)
	a = m.M
	if D != 0 {
		y = D
		i = C
		goto A
	}
	goto m
B:
	Fn21514(m, l0, 8819215, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 8
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(d) < uint32(ah) {
		goto H
	}
	A = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aj
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto n
H:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = ai - d
	goto I
D:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = n - d
	if uint32(n) < uint32(f) {
		goto e
	}
	if f == n {
		goto e
	}
	if f == 0 {
		goto J
	}
	if f != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(an+f))) = uint8(ao)
e:
	goto G
J:
	if n != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto e
M:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	goto N
K:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, B, B+(n-f), f)
	goto L
E:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	goto F
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = p
	goto q
r:
	if l0 == 0 {
		goto O
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ax&8 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if E != 0 {
		goto P
	}
Q:
	Fn21517(m, l0, 8437753, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	k = l1 + 152
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if F == 0 {
		h = k
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aA&8 == 0 {
		h = k
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if G != 0 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, _consts[158]))
	if aD <= 0 {
		h = k
		goto b
	}
S:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 9065370
	aE = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	Fn21526(m, l0, 9006936, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	h = k
b:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aG)
	H = 28
	goto s
O:
	h = l1 + 152
	goto b
P:
	ay = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ay <= 0 {
		goto f
	}
	goto Q
R:
	aB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aB <= 0 {
		h = k
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[158]))
	if 0 < aC {
		goto S
	}
	h = k
	goto b
}
func Fn22086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, b, L, N, t, u, O, P, Q, v, w, R, S, d, T, U int32
	var V, W, X, x, Y, g, Z, aa, ab, ac, y, z, h, ad, i, ae int32
	var af, f, c, ag, ah, A, e, ai, aj, ak, al, am, j, k, an, ao int32
	var l, ap, aq, ar, as, B, at, au, av, aw, C, ax, D, E, ay, az int32
	var aA, aB, F, aC, n, o, aD, aE, p, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, q, r, aN, aO, s, aP, aQ, aR, aS, G, H, I, aT, aU, J int32
	var aV, aW, aX int32
	_, _ = aq, aQ
	K = m.G0
	b = K - 336
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	t = 10
	if N&t == t {
		goto l
	}
	u = 520
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	v = 10
	if Q&v == v {
		goto n
	}
	w = 272
o:
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	d = Fn13460(m, 0, b+332, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d != 0 {
		goto p
	}
	if l2 == 0 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if aU&8 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if J != 0 {
		goto q
	}
e:
	Fn21517(m, l2, 8437108, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.G0 = b + 336
	return int32(uint32(aX&4) >> 2)
l:
	u = 616
	goto m
n:
	w = 352
	goto o
a:
	return 0
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = Fn13665(m, U, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto r
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O+w)+78)))
	if am&1 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 0
	if j == k {
		l = k
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if an != 0 {
		l = k
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+1992))
	l = ao
g:
	if l == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = Fn13665(m, ap, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if as&8 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if B != 0 {
		goto s
	}
t:
	Fn21517(m, l2, 8753687, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn13655(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
b:
	Fn13655(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
r:
	if l2 == 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if X&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if x != 0 {
		goto u
	}
v:
	g = Fn15016(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aa)
	ab = Fn15869(m, 6)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9079843
	y = 256
	z = b - -64
	h = Fn21683(m, z, y, 8562068, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if uint32(h) <= 253 {
		goto w
	}
	f = y
	c = z
x:
	Fn15022(m, g, c, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn21517(m, l2, 8570117, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn13655(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
u:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Y <= 0 {
		goto b
	}
	goto v
w:
	i = b - -64 + h
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(ae)
	af = 8250
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(af)
	f = 254 - h
	c = i + 2
	goto x
y:
	if g != 0 {
		goto A
	}
	A = 8590050
B:
	if g != 0 {
		goto C
	}
	e = 8
D:
	if uint32(e) < uint32(f) {
		goto E
	}
	if f != 0 {
		goto F
	}
h:
	goto z
A:
	A = 8590163
	goto B
C:
	e = 13
	goto D
E:
	if e != 0 {
		goto G
	}
H:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(ai)
	goto h
G:
	base.MemoryCopy(m, c, A, e)
	goto H
F:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aj)
	goto h
f:
	if l2 != 0 {
		goto I
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aH = aG | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aH)
d:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+u)+92)))
	if aI&2 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+756))
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+440)))
	if aM&1 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 0
	if q == r {
		s = r
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if aN != 0 {
		s = r
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+36))
	s = aO
i:
	if s != 772 {
		goto b
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aP)
	aQ = Fn22097(m, l1, l2, l3, l4, b - -64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aS != 1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	H = Fn28022(m, G)
	a = m.M
	if uint32(H) <= 9 {
		goto J
	}
K:
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if at <= 0 {
		goto b
	}
	goto t
I:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if aw&8 == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if C != 0 {
		goto L
	}
M:
	D = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if D != 0 {
		goto N
	}
	E = 9227324
O:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	Fn21517(m, l2, 9266142, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aA = az | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1032)))
	if aB&8 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+2024))
	if F != 0 {
		goto P
	}
Q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 0
	if n == o {
		p = o
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if aD != 0 {
		p = o
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+1992))
	p = aE
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	Fn21517(m, l2, 8416946, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
L:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ax <= 0 {
		goto j
	}
	goto M
N:
	E = D
	goto O
P:
	aC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aC <= 0 {
		goto d
	}
	goto Q
J:
	I = H + 1
	if I != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 1
	goto K
R:
	base.MemoryCopy(m, l3, G, I)
	goto S
q:
	aV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aV <= 0 {
		goto c
	}
	goto e
	goto e
}
func Fn22631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, Y, Z, aa, x, b, y, ab, ac, f, z, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, k, ap, aq, ar, A, as, at, au, B int32
	var av, C, aw, D, E, F, ax, G, l, n, c, H, ay, I, g, J int32
	var az, K, d, o, p, q, L, r, aA, aB, N, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, O, P, Q, aO, aP, h, s, R, t int32
	var S, u, aQ, v, T, aR, U, V, e, W, aS, aT, i, X, aU, aV int32
	var aW, j, aX int32
	w = 0
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < w {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(y) < uint32(ab) {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < D {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	v = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = v
	T = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(T) <= uint32(v) {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	U = v
	V = T
	e = aR
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(U) < uint32(V-1) {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aT
	i = e
d:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = X
	j = 3
b:
	aX = m.G0
	m.G0 = aX + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	f = y
	z = ac
l:
	if z == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ad != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.T0[ak].(func(*base.Module, int32))(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	ao = base.I32_div_u_s(am, an)
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = ao
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	A = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+56, f, k, ap-k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if A != at-k {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if B != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	C = f + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(C) < uint32(aw) {
		f = C
		z = B
		goto l
	}
	goto h
a:
	return 0
m:
	j = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au + A
	j = 0
	goto b
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av - 1
	goto p
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	m.T0[aV].(func(*base.Module, int32))(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	j = 4
	goto b
i:
	E = aa - 1
	F = 96
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	G = D
	l = ax
	n = w
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0+332+n<<2)))
	if l == E {
		goto r
	}
	H = 12
s:
	ay = *(*int32)(unsafe.Add(a, uint32(c+H)))
	if 0 < ay {
		goto t
	}
	h = G
	s = l
u:
	R = n + 1
	if R < h {
		G = h
		l = s
		n = R
		goto q
	}
	t = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = t
	S = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(S) <= uint32(t) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if h < 2 {
		U = t
		V = S
		e = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = 1
	i = u
	goto d
r:
	H = 72
	goto s
t:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = I << 2
	J = g + (b + F)
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = 0
	o = K
	q = K
	r = az - 1
	d = o
	p = q
	L = r
v:
	aA = *(*int32)(unsafe.Add(a, uint32(g+(b+56))))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+d)))
	N = *(*int32)(unsafe.Add(a, uint32(J)))
	aC = *(*int32)(unsafe.Add(a, uint32(N+L<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+N)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(g+(x+F))))
	m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, I, aB, aC, aD, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+d)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+136))
	m.T0[aM].(func(*base.Module, int32, int32, int32, int32))(m, l0, aI, aK, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if P == E {
		goto w
	}
	Q = 12
x:
	aO = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	if O < aO {
		o = d + 4
		q = O
		r = p
		d = o
		p = q
		L = r
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	h = aP
	s = P
	goto u
w:
	Q = 72
	goto x
k:
	aS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aS
	i = e
	goto d
}
func Fn24295(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var R, b, S, T, w, U, V, W, X, e, Y, o, c, p, j, Z int32
	var x, aa, ab, ac, k, y, ad, ae, z, A, B, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, C, ap, aq, ar, as, at, D, au, av, E, F int32
	var aw, ax, g, q, d, r, G, f, H, l, h, ay, az, aA, aB, aC int32
	var aD, I, aE, J, K, aF, aG, aH, aI, aJ, aK, aL, L, N, s, O int32
	var aM, aN, P, aO, t, u, aP, aQ, aR, n, aS, aT, aU, aV, v int32
	var aW, Q, aX, aY float64
	var i int64
	_, _, _, _, _, _, _, _, _, _, _, _ = Y, aj, al, an, aq, as, aA, aC, aF, aK, aS, aU
	R = m.G0
	b = R - 528
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < S {
		v = l3
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if T == 0 {
		goto i
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l0)+216))
	e = b + 160
	*(*int32)(unsafe.Add(a, uint32(e))) = 23897712
	Y = Fn23272(m, b+164)
	a = m.M
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = o
	*(*uint8)(unsafe.Add(a, uint32(e)+148)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = b + 312
	*(*uint8)(unsafe.Add(a, uint32(e)+136)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23913396
	c = b + 448
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	j = b + 512
	Z = 17
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(Z)
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = 9357320
	Q = base.F64_sub(l2, aW)
	aX = *(*float64)(unsafe.Add(a, uint32(l0)+216))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto j
	}
	Fn23633(m, c, Q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 24309316
	k = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if k == 0 {
		goto d
	}
	y = Fn12170(m, k, 23917656, 23894368, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ae <= 0 {
		goto l
	}
	B = 0
m:
	af = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < af {
		n = l3
		goto b
	}
	Fn23654(m, B, e, l5)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ah {
		n = l3
		goto b
	}
	Fn23286(m, b, b+164)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26722(m, b+96, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26714(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	D = Fn24296(m, l0+112, 0, l0+224, c, l2, l5)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < av {
		n = l3
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	F = E + D<<4
	aw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(F)+8)))
	g = l0 + 120
	q = D
	d = aw + ax
	r = E
f:
	G = 1
	f = q + G
	H = f << 4
	l = r + H
	h = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	switch ay - G {
	case 0:
		goto n
	case 1:
		goto o
	default:
		t = f
		u = d
	case 3:
		goto p
	case 4:
		goto q
	}
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	q = t
	d = u
	r = aP
	goto f
c:
	m.G0 = b + 528
	return v
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, l1, l3, l4, l5)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		v = W
		goto c
	}
a:
	return 0
j:
	Fn23261(m, l1, c, l5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto k
b:
	aS = Fn26714(m, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn23827(m, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	v = n
	goto c
d:
	aY = *(*float64)(unsafe.Add(a, uint32(l0)+216))
	if base.F64_eq(aY, float64(0)) != 0 {
		goto r
	}
	C = Fn23242(m, b, Q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn23268(m, k, C, b+96, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn23248(m, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(y)+112))
	if z == 0 {
		goto s
	}
	A = z + 752
t:
	B = A
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	A = 0
	goto t
r:
	an = Fn23268(m, k, l1, b+96, l5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
n:
	aQ = Fn26753(m, l3, g, d, h-d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	n = aQ
	goto b
q:
	aK = Fn26753(m, l3, g, d, h-d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	N = *(*int32)(unsafe.Add(a, uint32(L+H)+12))
	if f < N {
		goto u
	}
	s = f
v:
	O = L + s<<4
	aM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(O)+8)))
	P = aM + aN
	Fn25682(m, g, h, P, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	t = s
	u = P
	goto g
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	q = f
	d = aH + aI
	r = aJ
	goto f
p:
	aC = Fn26753(m, l3, g, d, h-d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	I = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
	if J < I {
		goto w
	}
	K = J >> 5
x:
	aF = Fn26753(m, l3, b+96, I, K)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
o:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if az != 1 {
		t = f
		u = d
		goto g
	}
	aA = Fn26753(m, l3, g, d, h-d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
w:
	K = aE
	goto x
u:
	s = N
	goto v
}
func Fn24941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, c, au, av, aw, ax, i, P, ay, Q, j, R, w, az, aA, p int32
	var aB, S, x, aC, aD, k, q, T, y, U, aE, V, aF, aG, W, X int32
	var e, aH, aI, aJ, aK, d, Y, aL, r, aM, aN, Z, aO, aa, aP, aQ int32
	var ab, z, aR, aS, aT, aU, aV, aW, aX, f, aY, ac, aZ, a0, b, a1 int32
	var ad, A, ae, B, C, D, af, a2, ag, a3, a4, a5, a6, E, F, ah int32
	var ai, aj, a7, a8, a9, ba, bb, bc, g, bd, ak, be, bf, h, al, G int32
	var s, bg, am, bh, bi, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs int32
	var bt, bu, bv, l, H, bw, an, n, ao, I, bx, by, u, bz, J, bA int32
	var bB, o, v, ap, K, aq, bC, ar, bD, bE, as, L int32
	var N, O int64
	_, _, _, _ = aZ, be, br, bt
	at = m.G0
	c = at - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	m.T0[av].(func(*base.Module, int32, int32, int32))(m, c+4, l2, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ax {
		goto c
	}
	i = c + 4
	P = 0
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ay <= P {
		X = P
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = 0
	x = *(*int32)(unsafe.Add(a, uint32(aB+S)))
	if S <= x {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	k = p
	q = aD + x&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = q
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T != 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+0)))
	W = aG
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = W
	X = 1
h:
	if X == 0 {
		goto c
	}
	e = 1
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 2 {
		goto n
	}
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bv {
		goto c
	}
	l = c + 4
	H = 0
	if e < H {
		L = H
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bw <= e {
		L = H
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if an != 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = *(*int32)(unsafe.Add(a, uint32(bz+e<<2)))
	if 0 <= J {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	o = u
	v = bB + J&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = v
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ap != 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+e<<2)))
	as = bE
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = as
	L = 1
f:
	if L != 0 {
		e = e + 1
		goto m
	}
c:
	m.G0 = c + 32
	return
a:
	return
i:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(j)+20))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(Q+0))))
	if !(w < R) {
		aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
		k = j
		q = aA + w - R
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = j
	q = az + w
	goto d
j:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = p
	q = aC + x
	goto d
k:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(T+0))))
	U = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if U <= y {
		goto t
	}
	V = y
u:
	W = V | 1610612736
	goto l
t:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+28))
	V = aE + (y - U)
	goto u
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Y = 0
	aL = m.G0
	r = aL + -64
	m.G0 = r
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y < aM {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = Fn26443(m, aN, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Z == 0 {
		goto v
	}
	t = Z
w:
	if t == 23942700 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32))(m, t, d, l2, l3, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	m.G0 = r - -64
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	bt = Fn26714(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	br = Fn26714(m, z)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
v:
	aa = Fn28022(m, d)
	a = m.M
	if uint32(aa) < 5 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if aP^1635018093|(aQ^58) != 0 {
		goto g
	}
	ab = 5
	z = Fn26705(m, r, d+ab, aa-ab)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	aU = Fn26747(m, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn26443(m, aT, aU)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto z
	}
	ac = 23942700
A:
	aZ = Fn26714(m, z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = ac
B:
	al = Fn28022(m, d)
	a = m.M
	G = al + 1
	s = Fn25472(m, G)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if s == 0 {
		goto C
	}
	if G != 0 {
		goto D
	}
E:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(s+al))) = uint8(am)
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bh <= am {
		goto F
	}
G:
	if h == 23942700 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	m.T0[bj].(func(*base.Module, int32))(m, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
g:
	b = Fn26705(m, r, d, -1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if A < 0 {
		goto H
	}
	ae = A >> 5
I:
	if 0 < ae {
		goto J
	}
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+44))
	a9 = Fn26747(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn26443(m, a8, a9)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto L
	}
	ak = 23942700
M:
	be = Fn26714(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	h = ak
	goto B
z:
	f = Fn25472(m, 32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if f == 0 {
		goto y
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f))) = 23942320
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	ac = f
	goto A
H:
	ae = ad
	goto I
J:
	B = 0
	C = A
	D = Y
	af = ad
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C&2 != 0 {
		goto O
	}
	ag = a2
P:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(ag+B))))
	if a3 == 58 {
		goto Q
	}
	E = C
	F = af
R:
	ah = D + 1
	ai = base.I32_extend16_s(E)
	if ai < 0 {
		goto S
	}
	aj = ai >> 5
T:
	if ah < aj {
		B = B + 2
		C = E
		D = ah
		af = F
		goto N
	}
	goto K
O:
	ag = b + 6
	goto P
Q:
	Fn26749(m, b, D, 47)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	E = a6
	F = a5
	goto R
S:
	aj = F
	goto T
L:
	g = Fn25472(m, 32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g))) = 23942320
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	ak = g
	goto M
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn26445(m, bl, s, h, l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bn {
		goto b
	}
	t = h
	goto w
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto G
D:
	base.MemoryCopy(m, s, d, G)
	goto E
p:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+20))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(an+e<<1))))
	if !(I < ao) {
		by = *(*int32)(unsafe.Add(a, uint32(n)+12))
		o = n
		v = by + I - ao
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	v = bx + I
	goto e
q:
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = u
	v = bA + J
	goto e
r:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(ap+e<<1))))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aq <= K {
		goto U
	}
	ar = K
V:
	as = ar | 1610612736
	goto s
U:
	bC = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ar = bC + (K - aq)
	goto V
}
func Fn25051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, an, b, ao, w, x, g, h, i, d, ap, y, z, aq, ar, j int32
	var as, A, B, at, au, av, k, C, D, E, F, aw, G, l, ax, e int32
	var H, f, ay, az, aA, I, J, aB, K, aC, aD, aE, L, N, n, O int32
	var P, aF, Q, aG, aH, o, R, aI, aJ, aK, S, p, T, aL, q, aM int32
	var aN, aO, aP, U, V, W, X, Y, Z, r, aa, ab, aQ, ac, aR, aS int32
	var s, ad, ae, t, aT, aU, aV, af, aW, aX, ag, ah, u, ai, aj, aY int32
	var ak, aZ, a0, v, al, a1, a2, a3 int32
	var am, a4, a5 int64
	_ = aO
	c = 0
	an = m.G0
	b = an - 144
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < ao {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w <= 0 {
		goto b
	}
	x = b + 104
	g = b + 44
	h = c
	i = c
d:
	d = b + 136
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = 2
	z = *(*int32)(unsafe.Add(a, uint32(ap+i<<(uint(y)%32))))
	aq = *(*int32)(unsafe.Add(a, _consts[160]))
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	j = *(*int32)(unsafe.Add(a, uint32(aq+ar<<(uint(y)%32))))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto e
	}
	as = Fn28022(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	A = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	l = 0
i:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ax {
		goto b
	}
	if l == 0 {
		goto j
	}
	e = b + 16
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if H != 0 {
		goto k
	}
	f = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto m
	}
	ay = Fn28022(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn23675(m, b+24, b, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(aB)
	if I == g {
		goto o
	}
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn24939(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < L {
		goto p
	}
q:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aI != 0 {
		goto r
	}
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S <= 0 {
		goto t
	}
	p = 0
	T = S
u:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = *(*int32)(unsafe.Add(a, uint32(aL+p)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aM * aN
	aO = Fn23667(m, l0, q, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < U {
		W = 1
		goto v
	}
	V = T - 1
	if V != 0 {
		p = p + 4
		T = V
		goto u
	}
	W = h
v:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X < Y {
		goto w
	}
x:
	ae = base.B2i32(X < U)
	t = W
y:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if aT != 0 {
		goto z
	}
A:
	if ae == 0 {
		goto B
	}
	if t&1 != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn24939(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < ag {
		goto C
	}
D:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a1 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto f
g:
	at = *(*int32)(unsafe.Add(a, uint32(A)+4))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = av
	C = B
E:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E != 0 {
		goto F
	}
	F = 9357320
G:
	aw = Fn28025(m, F, au, at)
	a = m.M
	if aw == 0 {
		l = D
		goto i
	}
	G = C - 1
	if G != 0 {
		k = k + 4
		C = G
		goto E
	}
	goto h
F:
	F = E
	goto G
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
k:
	f = H
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto n
a:
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	K = J << 2
	if K == 0 {
		goto c
	}
	base.MemoryCopy(m, x, g, K)
	goto c
p:
	N = 0
	n = N
	O = N
	P = L
H:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(aF+n)))
	if Q != 0 {
		goto I
	}
	o = P
J:
	R = O + 1
	if R < o {
		n = n + 4
		O = R
		P = o
		goto H
	}
	goto q
I:
	Fn24939(m, Q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = aH
	goto J
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn25474(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto s
t:
	ae = 0
	t = h
	goto y
w:
	Z = 0
	r = Z
	aa = Z
	ab = Y
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ+r)))
	if ac != 0 {
		goto L
	}
	s = ab
M:
	ad = aa + 1
	if ad < s {
		r = r + 4
		aa = ad
		ab = s
		goto K
	}
	goto x
L:
	Fn24939(m, ac)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = aS
	goto M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn25474(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto A
B:
	af = i + 1
	if af == w {
		goto b
	}
	h = t
	i = af
	goto d
C:
	ah = 0
	u = ah
	ai = ah
	aj = ag
N:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(aY+u)))
	if ak != 0 {
		goto O
	}
	v = aj
P:
	al = ai + 1
	if al < v {
		u = u + 4
		ai = al
		aj = v
		goto N
	}
	goto D
O:
	Fn24939(m, ak)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = a0
	goto P
}
func Fn25667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, k, Q, v, R, S, T, U, V, l, b, W, w, e, X, x int32
	var y, c, i, z, Y, Z, aa, ab, A, n, ac, ad, ae, af, ag, o int32
	var B, ah, C, ai, aj, ak, al, D, E, f, am, F, G, H, an, g int32
	var d, p, ao, ap, aq, I, q, ar, as, at, au, av, r, J, aw, ax int32
	var s, K, ay, az, aA, h, j, t, L, N int32
	var u, O int64
	_ = R
	P = m.G0
	k = P - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23953792
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	v = 8
	R = Fn26707(m, l0+v, l1+v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = u
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+97)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+98)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+98)) = uint8(V)
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	b = k + 12
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if l < W {
		h = l
		goto b
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = O
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if w == 0 {
		goto e
	}
	c = w
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if 0 < i {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if D <= 0 {
		h = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if E == 0 {
		goto i
	}
	g = D
	d = E
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if g <= 0 {
		s = p
		goto d
	}
	if 0 < p {
		s = p
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g <= ap {
		goto k
	}
	I = g << 3
	q = Fn25472(m, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if q == 0 {
		goto l
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if as != 0 {
		goto m
	}
n:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	r = I
	J = q
o:
	if r != 0 {
		goto p
	}
q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ax
d:
	K = 0
	if K < s {
		h = K
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aA
	h = 1
b:
	j = h
c:
	if j == 0 {
		goto r
	}
s:
	m.G0 = k + 16
	return l0
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	j = 0
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	j = 0
	goto c
e:
	e = Fn25472(m, 524)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e != 0 {
		base.MemoryFill(m, e+8, int32(0), int32(516))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 32
		y = e + 12
		*(*int32)(unsafe.Add(a, uint32(e))) = y
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = y
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x
	j = x
	goto c
g:
	z = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if z < Y {
		h = z
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i <= aa {
		goto u
	}
	A = i << 4
	n = Fn25472(m, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if n == 0 {
		goto t
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad != 0 {
		goto v
	}
w:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = A
	B = n
x:
	if o != 0 {
		goto y
	}
z:
	C = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if C < ai {
		h = C
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = al
	goto h
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	o = i << 4
	B = ab
	goto x
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25474(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto w
y:
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	base.MemoryCopy(m, B, ah, o)
	goto z
i:
	f = Fn25472(m, 80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f != 0 {
		G = 8
		base.MemoryFill(m, f+G, int32(0), int32(72))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
		H = f + 16
		*(*int32)(unsafe.Add(a, uint32(f))) = H
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
		an = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		g = an
		d = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = F
	j = F
	goto c
k:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	r = g << 3
	J = aq
	goto o
m:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn25474(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto n
p:
	aw = *(*int32)(unsafe.Add(a, uint32(ao)))
	base.MemoryCopy(m, J, aw, r)
	goto q
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+95)) = t
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if L&1 != 0 {
		goto A
	}
	N = L & 30
B:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(N)
	goto s
A:
	N = 2
	goto B
}
func Fn26549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, I, J, K, g, f, s, t, j, k, L, u, N, v, O, w int32
	var P, x, h, l, i, n, Q, b, c, y, z, A, B, o, R, C int32
	var D, p, q, S, E, T, F, U, V, G, d, H, W, e, X, Y int32
	r = l0 + l1 + 52
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if I == 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 <= 4095 {
		goto f
	}
	C = f + 16
	if g < C {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	if f < 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = 2
	d = V + f<<(uint(G)%32)
	H = l1 << (uint(G) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(H+W)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y+H))) = f
b:
	return f
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J+l1<<2)))
	return K
f:
	s = f - -64
	if g < s {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	if f < 0 {
		goto b
	}
	w = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = P
	h = l1&-4 + 52
	l = f
	i = l1 << (uint(w) % 32) & -16
	n = f << (uint(w) % 32)
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Q + n
	c = *(*int32)(unsafe.Add(a, uint32(x+i)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b+60))) = c
	*(*int32)(unsafe.Add(a, uint32(b+56))) = c
	y = 52
	*(*int32)(unsafe.Add(a, uint32(b+y))) = c
	*(*int32)(unsafe.Add(a, uint32(b+48))) = c
	*(*int32)(unsafe.Add(a, uint32(b+44))) = c
	*(*int32)(unsafe.Add(a, uint32(b+40))) = c
	*(*int32)(unsafe.Add(a, uint32(b+36))) = c
	*(*int32)(unsafe.Add(a, uint32(b+32))) = c
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	z = 16
	*(*int32)(unsafe.Add(a, uint32(b+z))) = c
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	A = 4
	*(*int32)(unsafe.Add(a, uint32(b+A))) = c
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(B)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o+i))) = l
	if h-y < l1|3 {
		x = o
		h = h + B
		l = l + z
		i = i + A
		n = n - -64
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(o+l1<<2)))
	return R
i:
	t = 131072
	if g < t {
		j = t
		goto c
	}
	if uint32(g) <= 1114111 {
		j = 1114112
		goto c
	}
	return -1
c:
	k = Fn25472(m, j<<2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = N << 2
	if v != 0 {
		goto m
	}
n:
	Fn25474(m, u)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
		goto j
	}
a:
	return 0
l:
	return -1
m:
	base.MemoryCopy(m, k, u, v)
	goto n
g:
	D = 131072
	if g < D {
		p = D
		goto d
	}
	if uint32(g) <= 1114111 {
		p = 1114112
		goto d
	}
	return -1
d:
	q = Fn25472(m, p<<2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = T << 2
	if F != 0 {
		goto p
	}
q:
	Fn25474(m, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	goto h
o:
	return -1
p:
	base.MemoryCopy(m, q, E, F)
	goto q
}
func Fn26774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, f, d, I, p, J, K, L, N, O, P, Q, R, S int32
	var q, T, U, r, V, s, W, X, Y, t, Z, e, aa, ab, ac, c int32
	var u, ad, v, h, i, ae, af, w, ag, j, x, g, ah, y, ai, z int32
	var aj, A, ak, k, l, n, al, am, B, C, D, E, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, F, ax, o, ay int32
	var az int64
	G = m.G0
	b = G - 32
	m.G0 = b
	if l2 < -1 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	if l2 == -1 {
		goto f
	}
	f = l2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn26227(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p != 117 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if L != 116 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if N != 102 {
		goto b
	}
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	switch O - 45 {
	case 0:
		goto j
	default:
	case 11:
		goto k
	}
b:
	q = b + 28
	T = *(*int32)(unsafe.Add(a, _consts[161]))
	if T != 0 {
		goto l
	}
m:
	s = Fn26193(m, 0, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 < X {
		goto n
	}
	t = s
o:
	e = t
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < aa {
		goto q
	}
	ac = m.G0
	c = ac - 16
	m.G0 = c
	u = b + 28
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < ad {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	v = 29
	if f <= v {
		goto r
	}
	h = int32(uint32(f)>>2) + f
s:
	i = 0
	ae = Fn26702(m, l0, h, h, i, i, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto t
	}
u:
	Fn26696(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < aq {
		goto v
	}
w:
	as = *(*int32)(unsafe.Add(a, _consts[161]))
	if as == 0 {
		goto x
	}
	o = e
y:
	if o != 0 {
		goto z
	}
c:
	m.G0 = b + 32
	return
f:
	H = Fn28022(m, l1)
	a = m.M
	f = H
	goto g
a:
	return
h:
	if p != 85 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if J != 84 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if K == 70 {
		goto i
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	az = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn26717(m, l0, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R != 0 {
		goto b
	}
	goto e
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P != 56 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if Q != 0 {
		goto b
	}
	goto e
A:
	*(*int32)(unsafe.Add(a, _consts[161])) = 0
	Z = *(*int32)(unsafe.Add(a, _consts[162]))
	Fn27846(m, Z)
	a = m.M
	e = r
	goto p
l:
	Fn26561(m, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[161]))
	if r != 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, _consts[162]))
	Fn27846(m, V)
	a = m.M
	goto m
n:
	Fn26195(m, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	goto o
q:
	Fn26696(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
r:
	h = v
	goto s
t:
	w = l1 + f
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	x = j & 2
	if x != 0 {
		goto C
	}
	g = ag
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < 0 {
		goto E
	}
	y = j >> 5
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + y<<1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != 0 {
		goto G
	}
	z = ai
H:
	Fn26202(m, e, c+8, g+z<<1, c+12, w, c+4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = (ak - g) >> 1
	if k <= 1023 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	l = A | -32
J:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n != 15 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = base.I32_extend16_s(l)
	if B < 0 {
		goto L
	}
	C = B >> 5
M:
	D = (w-al)<<1 + C
	E = 0
	an = Fn26702(m, l0, D, D, 1, E, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto B
	}
	goto u
C:
	g = l0 + 6
	goto D
E:
	y = ah
	goto F
G:
	z = 29
	goto H
I:
	l = A&31 | k<<5
	goto J
K:
	if n <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	goto d
L:
	C = am
	goto M
v:
	Fn26696(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto w
x:
	if e != 0 {
		goto N
	}
O:
	Fn26192(m, 21, 17905)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn26561(m, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[161]))
	if aw == 0 {
		goto P
	}
	F = e
Q:
	ax = *(*int32)(unsafe.Add(a, _consts[162]))
	Fn27846(m, ax)
	a = m.M
	o = F
	goto y
N:
	Fn26200(m, e, 0, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[161])) = e
	F = 0
	goto Q
z:
	Fn26195(m, o)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn27225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, D, aj, ak, al, am, E, F, p, w, q, an, s, ao, e, ap int32
	var aq, d, ar, c, as, G, H, t, at, au, av, I, J, K, aw, ax int32
	var L, u, ay, az, aA, N, O, P, aB, aC, Q, aD, aE, aF, x, b int32
	var aG, aH, i, R, v, aI, aJ, aK, aL, S, aM, aN, j, aO, aP, aQ int32
	var aR, aS, y, aT, aU, T, U, aV, aW, V, f, g, aX, aY, r, W int32
	var X, aZ, a0, a1, a2, Y, Z, aa, ab, ac, k, l, z, a3, a4, a5 int32
	var ad, ae, a6, a7, n, h, o, a8, A, af, ag, a9, B, C, ah int32
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+478)))
	if ai == 1 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if am == -1 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if l1 <= 0 {
		n = 0
		h = F
		o = E
		goto d
	}
	p = l1
	w = F
	q = E
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+707)))
	if an == 1 {
		goto p
	}
	aX = Fn27246(m, l0, q, p)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	r = aX
q:
	if r < 0 {
		goto r
	}
	Y = w - r
	Z = r + q
	aa = 0
	ab = p - r
	if ab <= aa {
		n = aa
		h = Y
		o = Z
		goto d
	}
	ac = ab
	k = Y
	l = Z
s:
	z = -1
	a3 = Fn27226(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 < 0 {
		n = z
		h = k
		o = l
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+275)))
	if a5 != 0 {
		goto t
	}
	ad = 1
	ae = Fn27227(m, l0, ad, ad, -1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ae < 0 {
		n = z
		h = k
		o = l
		goto d
	}
	if ae != 0 {
		p = ac
		w = k
		q = l
		goto g
	}
	Fn27228(m, l0, 8918852, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = z
	h = k
	o = l
d:
	if h <= 0 {
		goto h
	}
	if h == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	base.MemoryCopy(m, a8, o, h)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = h
	A = n
i:
	return A
o:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(af)
	ag = 9317912
	a9 = Fn28022(m, ag)
	a = m.M
	B = a9 + af
	C = Fn28044(m, B)
	a = m.M
	if C == 0 {
		goto j
	}
	if B == 0 {
		goto j
	}
	base.MemoryCopy(m, C, ag, B)
j:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = C
	return ah
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = 0
	D = -1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if aj != D {
		goto u
	}
v:
	return 0
u:
	ak = Fn27226(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		A = D
		goto i
	}
	goto v
a:
	return 0
p:
	s = 0
	ao = m.G0
	e = ao - 304
	m.G0 = e
	*(*int32)(unsafe.Add(a, _consts[116])) = s
	Fn15013(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	d = Fn13562(m, aq, q, p)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if c != 0 {
		goto w
	}
	b = base.B2i32(d <= 0)
b:
	if d < 0 {
		goto k
	}
	if b != 0 {
		goto k
	}
	f = d
	g = s
c:
	*(*int32)(unsafe.Add(a, _consts[116])) = g
	m.G0 = e + 304
	r = f
	goto q
w:
	if 0 < d {
		x = 0
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as != 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+124))
	switch G - 1 {
	case 0:
		x = G
		goto e
	case 1:
		goto f
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if H == 3 {
		goto y
	}
	L = H
z:
	if L == 2 {
		goto A
	}
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Q = aC - 4
	if uint32(Q) < 5 {
		goto C
	}
l:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aD&2 == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if aE != 0 {
		goto f
	}
	b = 6
	goto b
e:
	b = x
	goto b
x:
	b = 1
	goto b
C:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[163]))))
	x = aF
	goto e
f:
	b = 5
	goto b
y:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	at = Fn14302(m, t, 1)
	a = m.M
	if at != 0 {
		goto D
	}
	au = Fn14302(m, t, 2)
	a = m.M
	if au != 0 {
		goto E
	}
	av = Fn14302(m, t, 4)
	a = m.M
	if av != 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+52))
	L = ax
	goto z
D:
	b = 2
	goto b
E:
	b = 3
	goto b
F:
	I = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if I == 3 {
		goto G
	}
	J = 5
H:
	if I == 2 {
		goto I
	}
	K = J
J:
	b = K
	goto b
G:
	J = 8
	goto H
I:
	K = 7
	goto J
A:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ay = Fn14302(m, u, 2)
	a = m.M
	if ay != 0 {
		goto K
	}
	az = Fn14302(m, u, 1)
	a = m.M
	if az != 0 {
		goto L
	}
	aA = Fn14302(m, u, 4)
	a = m.M
	if aA != 0 {
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB != 0 {
		goto l
	}
	goto B
K:
	b = 3
	goto b
L:
	b = 2
	goto b
M:
	N = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if N == 3 {
		goto N
	}
	O = 5
O:
	if N == 2 {
		goto P
	}
	P = O
Q:
	b = P
	goto b
N:
	O = 8
	goto O
P:
	P = 7
	goto Q
k:
	aG = Fn15016(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch b {
	case 0:
		goto R
	case 1:
		goto S
	case 2, 3:
		f = 0
		g = s
		goto c
	default:
	case 5:
		goto T
	case 6:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn27228(m, l0, 8962675, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
V:
	V = -1
W:
	f = V
	g = 15
	goto c
U:
	Fn27228(m, l0, 8403684, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto V
S:
	y = Fn27265(m, aG)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	Fn27228(m, l0, 8571942, e+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	T = -1
	U = 15
	if y == 25523776 {
		f = T
		g = U
		goto c
	}
	Fn28045(m, y)
	a = m.M
	f = T
	g = U
	goto c
T:
	if 0 <= d {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, _consts[116]))
	if j == 0 {
		goto m
	}
	if base.B2i32(j != 64)&base.B2i32(j != 15) == 0 {
		goto X
	}
	aP = Fn27384(m, j, e+48, 256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aP
	Fn27228(m, l0, 8571956, e+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = d
	g = j
	goto c
R:
	if 0 <= d {
		goto Y
	}
	i = l0 + 724
	R = 9317139
	v = Fn28022(m, R)
	a = m.M
	aI = Fn27257(m, i, v)
	a = m.M
	if aI != 0 {
		goto Z
	}
aa:
	f = d
	g = 15
	goto c
Y:
	f = d
	g = s
	goto c
Z:
	if v != 0 {
		goto ab
	}
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = aL + v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = S
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+S))) = uint8(aN)
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryCopy(m, aJ+aK, R, v)
	goto ac
m:
	Fn27228(m, l0, 8907344, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	V = -1
	goto W
X:
	Fn27228(m, l0, 9217363, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = d
	g = j
	goto c
r:
	W = *(*int32)(unsafe.Add(a, _consts[116]))
	if W == 27 {
		goto g
	}
	if W == 6 {
		ac = p
		k = w
		l = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = 0
	X = -1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if aZ != X {
		goto ad
	}
ae:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+478)))
	return 0 - (a2 ^ 1)
ad:
	a0 = Fn27226(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		A = X
		goto i
	}
	goto ae
t:
	n = 1
	h = k
	o = l
	goto d
}
func Fn27564(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var aU, cY, cZ, aV, c0, aW, c1, c2, c3, cp, c4, c5, c6, eD, eE, eF int64
	var eG, cq, c7, eH, eI, eJ, eK, cr, aX, c8, c9, da, cs, db, dc, dd int64
	var de, df, ct, dg, dh, di int64
	var eL, b, dj, bz, bA, bB, eM, eN, eO, eP, dk, cu, cv, eQ, dl, g int32
	var bC, cw, dm, dn, aY, aZ, a0, a1, a2, a3, a4, e, eR, eS, c, do int32
	var eT, aH, h, i, j, bD, cx, dp, eU, af, ag, k, l, n, cy, a5 int32
	var G, eV, dq, eW, dr, ah, H, eX, ds, eY, dt, ai, I, eZ, du, e0 int32
	var dv, aj, J, e1, dw, e2, dx, K, ak, e3, dy, e4, dz, L, al, e5 int32
	var dA, e6, dB, N, am, e7, dC, e8, dD, O, an, e9, dE, fa, dF, P int32
	var ao, fb, cz, fc, dG, Q, ap, fd, cA, fe, dH, R, aq, ff, cB, fg int32
	var dI, S, ar, fh, cC, fi, dJ, as, aI, fj, cD, fk, dK, aN, aR, fl int32
	var cE, fm, dL, a6, a7, fn, cF, fo, dM, dN, fp, dO, bE, o, p, q int32
	var bF, r, s, t, aJ, bG, aO, bH, a8, bI, bJ, a9, bK, bL, ba, bM int32
	var bN, bb, bO, bP, bc, bQ, bR, bd, be, bS, cG, bf, fq, bT, fr, bU int32
	var fs, bV, ft, bW, fu, fv, dP, fw, fx, dQ, fy, fz, dR, fA, fB, dS int32
	var fC, fD, dT, fE, fF, dU, fG, fH, dV, fI, fJ, dW, cH, bX, cI, dX int32
	var dY, bg, bh, bi, bj, bk, bl, bm, f, fK, fL, d, dZ, fM, aK, u int32
	var v, w, bY, cJ, d0, fN, at, au, x, y, z, cK, bn, T, fO, d1 int32
	var fP, d2, av, U, fQ, d3, fR, d4, aw, V, fS, d5, fT, d6, ax, W int32
	var fU, d7, fV, d8, X, ay, fW, d9, fX, ea, Y, az, fY, eb, fZ, ec int32
	var Z, aA, f0, ed, f1, ee, aa, aB, f2, ef, f3, eg, ab, aC, f4, cL int32
	var f5, eh, ac, aD, f6, cM, f7, ei, ad, aE, f8, cN, f9, ej, ae, aF int32
	var ga, cO, gb, ek, aG, aL, gc, cP, gd, el, aP, aS, ge, cQ, gf, em int32
	var bo, bp, gg, cR, gh, en, eo, gi, ep, bZ, A, B, C, b0, D, E int32
	var F, aM, b1, aQ, b2, bq, b3, b4, br, b5, b6, bs, b7, b8, bt, b9 int32
	var ca, bu, cb, cc, bv, bw, cd, cS, bx, gj, ce, gk, cf, gl, cg, gm int32
	var ch, gn, gp, eq, gq, gr, er, gs, gt, es, gu, gv, et, gw, gx, eu int32
	var gy, gz, ev, gA, gB, ew, gC, gD, ex, cT, ci, cj, ck, gE, gF, gG int32
	var gH, ey, cU, cV, gI, ez, gJ, by, aT, gK, cl, gL, gM, gN, eA, cm int32
	var cn, co, gO, gP, gQ, gR, eB, cW, cX, gS, eC int32
	aU = 0
	eL = m.G0
	b = eL - 288
	m.G0 = b
	if l2 == aU {
		goto a
	}
	dj = l0 + 32
	cY = *(*int64)(unsafe.Add(a, uint32(dj)))
	cZ = 3
	*(*int64)(unsafe.Add(a, uint32(dj))) = cY + l2<<(uint(cZ)%64)
	aV = int64(uint64(cY) >> (uint(cZ) % 64))
	c0 = aV & 63
	aW = 64 - c0
	if uint64(aW) <= uint64(l2) {
		goto c
	}
	de = l2 & 3
	if 4 <= uint64(l2) {
		goto d
	}
	dg = aU
e:
	eB = base.I32_wrap_i64(dg)
	cW = base.I32_wrap_i64(aV)&63 + eB + l0 + 40
	cX = l1 + eB
	dh = de
f:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(gS)
	eC = 1
	di = dh - 1
	if di != 0 {
		cW = cW + eC
		cX = cX + eC
		dh = di
		goto f
	}
a:
	m.G0 = b + 288
	return
c:
	c1 = 3
	c2 = aW & c1
	if uint64(c1) <= uint64(c0^63) {
		goto g
	}
	c4 = aU
h:
	dk = base.I32_wrap_i64(c4)
	cu = base.I32_wrap_i64(aV)&63 + dk + l0 + 40
	cv = l1 + dk
	c5 = c2
i:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(eQ)
	dl = 1
	c6 = c5 - 1
	if c6 != 0 {
		cu = cu + dl
		cv = cv + dl
		c5 = c6
		goto i
	}
j:
	g = b + 256
	bC = 0
k:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+40+bC)))
	dm = 8
	*(*int32)(unsafe.Add(a, uint32(b+bC))) = int32(uint32((cw^base.I32_rotr(cw, int32(16)))&-16711936)>>(uint(dm)%32)) ^ base.I32_rotr(cw, dm)
	dn = bC + 4
	if dn != 64 {
		bC = dn
		goto k
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eG
	aY = b + 276
	aZ = b + 280
	a0 = b + 272
	a1 = b + 284
	a2 = b + 268
	a3 = b + 260
	a4 = b + 264
	e = -192
l:
	eR = *(*int32)(unsafe.Add(a, uint32(a1)))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	c = b + e
	do = c + 192
	eT = *(*int32)(unsafe.Add(a, uint32(do)))
	aH = *(*int32)(unsafe.Add(a, uint32(a0)))
	h = 26
	i = 21
	j = 7
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dp = eR + (eS + (eT + (base.I32_rotl(aH, h) ^ base.I32_rotl(aH, i) ^ base.I32_rotl(aH, j))) + (aH&(bD^cx) ^ cx))
	eU = *(*int32)(unsafe.Add(a, uint32(a2)))
	af = dp + eU
	*(*int32)(unsafe.Add(a, uint32(a2))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	k = 30
	l = 19
	n = 10
	cy = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	G = base.I32_rotl(ag, k) ^ base.I32_rotl(ag, l) ^ base.I32_rotl(ag, n) + dp + ((cy|a5)&ag | cy&a5)
	*(*int32)(unsafe.Add(a, uint32(a1))) = G
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	dq = c + 196
	eW = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = eV + (eW + (cx + (bD ^ af&(bD^aH)) + (base.I32_rotl(af, h) ^ base.I32_rotl(af, i) ^ base.I32_rotl(af, j))))
	ah = cy + dr
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah
	H = G&(ag|a5) | ag&a5 + dr + (base.I32_rotl(G, k) ^ base.I32_rotl(G, l) ^ base.I32_rotl(G, n))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = H
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	ds = c + 200
	eY = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = eX + (bD + eY) + (aH ^ ah&(aH^af)) + (base.I32_rotl(ah, h) ^ base.I32_rotl(ah, i) ^ base.I32_rotl(ah, j))
	ai = a5 + dt
	*(*int32)(unsafe.Add(a, uint32(a3))) = ai
	I = H&(G|ag) | G&ag + (base.I32_rotl(H, k) ^ base.I32_rotl(H, l) ^ base.I32_rotl(H, n)) + dt
	*(*int32)(unsafe.Add(a, uint32(aY))) = I
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	du = c + 204
	e0 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = eZ + (aH + e0) + (ai&(ah^af) ^ af) + (base.I32_rotl(ai, h) ^ base.I32_rotl(ai, i) ^ base.I32_rotl(ai, j))
	aj = ag + dv
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	J = I&(G|H) | G&H + (base.I32_rotl(I, k) ^ base.I32_rotl(I, l) ^ base.I32_rotl(I, n)) + dv
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	dw = c + 208
	e2 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = e1 + (e2 + af) + (aj&(ah^ai) ^ ah) + (base.I32_rotl(aj, h) ^ base.I32_rotl(aj, i) ^ base.I32_rotl(aj, j))
	K = dx + (J&(I|H) | I&H + (base.I32_rotl(J, k) ^ base.I32_rotl(J, l) ^ base.I32_rotl(J, n)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = K
	ak = G + dx
	*(*int32)(unsafe.Add(a, uint32(a1))) = ak
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	dy = c + 212
	e4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = e3 + (e4 + ah) + (ak&(aj^ai) ^ ai) + (base.I32_rotl(ak, h) ^ base.I32_rotl(ak, i) ^ base.I32_rotl(ak, j))
	L = dz + (K&(I|J) | I&J + (base.I32_rotl(K, k) ^ base.I32_rotl(K, l) ^ base.I32_rotl(K, n)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	al = dz + H
	*(*int32)(unsafe.Add(a, uint32(aZ))) = al
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	dA = c + 216
	e6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = e5 + (e6 + ai) + (al&(aj^ak) ^ aj) + (base.I32_rotl(al, h) ^ base.I32_rotl(al, i) ^ base.I32_rotl(al, j))
	N = dB + (L&(J|K) | J&K + (base.I32_rotl(L, k) ^ base.I32_rotl(L, l) ^ base.I32_rotl(L, n)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = N
	am = I + dB
	*(*int32)(unsafe.Add(a, uint32(aY))) = am
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	dC = c + 220
	e8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = e7 + (e8 + aj) + (am&(al^ak) ^ ak) + (base.I32_rotl(am, h) ^ base.I32_rotl(am, i) ^ base.I32_rotl(am, j))
	O = dD + (N&(L|K) | L&K + (base.I32_rotl(N, k) ^ base.I32_rotl(N, l) ^ base.I32_rotl(N, n)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	an = J + dD
	*(*int32)(unsafe.Add(a, uint32(a0))) = an
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	dE = c + 224
	fa = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = e9 + (fa + ak) + (an&(al^am) ^ al) + (base.I32_rotl(an, h) ^ base.I32_rotl(an, i) ^ base.I32_rotl(an, j))
	P = dF + (O&(L|N) | L&N + (base.I32_rotl(O, k) ^ base.I32_rotl(O, l) ^ base.I32_rotl(O, n)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	ao = K + dF
	*(*int32)(unsafe.Add(a, uint32(a2))) = ao
	fb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	cz = c + 228
	fc = *(*int32)(unsafe.Add(a, uint32(cz)))
	dG = fb + (fc + al) + (ao&(an^am) ^ am) + (base.I32_rotl(ao, h) ^ base.I32_rotl(ao, i) ^ base.I32_rotl(ao, j))
	Q = dG + (P&(O|N) | O&N + (base.I32_rotl(P, k) ^ base.I32_rotl(P, l) ^ base.I32_rotl(P, n)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Q
	ap = L + dG
	*(*int32)(unsafe.Add(a, uint32(a4))) = ap
	fd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	cA = c + 232
	fe = *(*int32)(unsafe.Add(a, uint32(cA)))
	dH = fd + (am + fe) + (ap&(an^ao) ^ an) + (base.I32_rotl(ap, h) ^ base.I32_rotl(ap, i) ^ base.I32_rotl(ap, j))
	R = dH + (Q&(O|P) | O&P + (base.I32_rotl(Q, k) ^ base.I32_rotl(Q, l) ^ base.I32_rotl(Q, n)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = R
	aq = N + dH
	*(*int32)(unsafe.Add(a, uint32(a3))) = aq
	ff = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	cB = c + 236
	fg = *(*int32)(unsafe.Add(a, uint32(cB)))
	dI = ff + fg + an + (aq&(ap^ao) ^ ao) + (base.I32_rotl(aq, h) ^ base.I32_rotl(aq, i) ^ base.I32_rotl(aq, j))
	S = dI + (R&(P|Q) | P&Q + (base.I32_rotl(R, k) ^ base.I32_rotl(R, l) ^ base.I32_rotl(R, n)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = S
	ar = O + dI
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	fh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	cC = c + 240
	fi = *(*int32)(unsafe.Add(a, uint32(cC)))
	dJ = fh + fi + ao + (ar&(ap^aq) ^ ap) + (base.I32_rotl(ar, h) ^ base.I32_rotl(ar, i) ^ base.I32_rotl(ar, j))
	as = dJ + (S&(R|Q) | R&Q + (base.I32_rotl(S, k) ^ base.I32_rotl(S, l) ^ base.I32_rotl(S, n)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = as
	aI = P + dJ
	*(*int32)(unsafe.Add(a, uint32(a1))) = aI
	fj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	cD = c + 244
	fk = *(*int32)(unsafe.Add(a, uint32(cD)))
	dK = fj + fk + ap + (aI&(ar^aq) ^ aq) + (base.I32_rotl(aI, h) ^ base.I32_rotl(aI, i) ^ base.I32_rotl(aI, j))
	aN = dK + (as&(R|S) | R&S + (base.I32_rotl(as, k) ^ base.I32_rotl(as, l) ^ base.I32_rotl(as, n)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aN
	aR = Q + dK
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aR
	fl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	cE = c + 248
	fm = *(*int32)(unsafe.Add(a, uint32(cE)))
	dL = fl + fm + aq + (aR&(ar^aI) ^ ar) + (base.I32_rotl(aR, h) ^ base.I32_rotl(aR, i) ^ base.I32_rotl(aR, j))
	a6 = dL + (aN&(as|S) | as&S + (base.I32_rotl(aN, k) ^ base.I32_rotl(aN, l) ^ base.I32_rotl(aN, n)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a6
	a7 = R + dL
	*(*int32)(unsafe.Add(a, uint32(aY))) = a7
	fn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	cF = c + 252
	fo = *(*int32)(unsafe.Add(a, uint32(cF)))
	dM = fn + fo + ar + (a7&(aI^aR) ^ aI) + (base.I32_rotl(a7, h) ^ base.I32_rotl(a7, i) ^ base.I32_rotl(a7, j))
	dN = dM + (a6&(aN|as) | aN&as + (base.I32_rotl(a6, k) ^ base.I32_rotl(a6, l) ^ base.I32_rotl(a6, n)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	*(*int32)(unsafe.Add(a, uint32(a0))) = S + dM
	if e != 0 {
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = fv + dN
	dP = l0 + 4
	fw = *(*int32)(unsafe.Add(a, uint32(dP)))
	fx = *(*int32)(unsafe.Add(a, uint32(b+260)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = fw + fx
	dQ = l0 + 8
	fy = *(*int32)(unsafe.Add(a, uint32(dQ)))
	fz = *(*int32)(unsafe.Add(a, uint32(b+264)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = fy + fz
	dR = l0 + 12
	fA = *(*int32)(unsafe.Add(a, uint32(dR)))
	fB = *(*int32)(unsafe.Add(a, uint32(b+268)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = fA + fB
	dS = l0 + 16
	fC = *(*int32)(unsafe.Add(a, uint32(dS)))
	fD = *(*int32)(unsafe.Add(a, uint32(b+272)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = fC + fD
	dT = l0 + 20
	fE = *(*int32)(unsafe.Add(a, uint32(dT)))
	fF = *(*int32)(unsafe.Add(a, uint32(b+276)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = fE + fF
	dU = l0 + 24
	fG = *(*int32)(unsafe.Add(a, uint32(dU)))
	fH = *(*int32)(unsafe.Add(a, uint32(b+280)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = fG + fH
	dV = l0 + 28
	fI = *(*int32)(unsafe.Add(a, uint32(dV)))
	fJ = *(*int32)(unsafe.Add(a, uint32(b+284)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = fI + fJ
	dW = l1 + base.I32_wrap_i64(aW)
	cq = l2 - aW
	if 64 <= uint64(cq) {
		goto n
	}
	cT = dW
	aX = cq
o:
	if aX == 0 {
		goto b
	}
	c8 = aX & 3
	c9 = 0
	if 4 <= uint64(aX) {
		goto p
	}
	db = c9
q:
	ey = base.I32_wrap_i64(db)
	cU = l0 + ey + 40
	cV = cT + ey
	dc = c8
r:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(gI)
	ez = 1
	dd = dc - 1
	if dd != 0 {
		cU = cU + ez
		cV = cV + ez
		dc = dd
		goto r
	}
b:
	gJ = m.G0
	by = gJ - 16
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = b
	aT = 0
s:
	gK = *(*int32)(unsafe.Add(a, uint32(by)+12))
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(gK+aT))) = uint8(cl)
	gL = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*uint8)(unsafe.Add(a, uint32(gL+aT+1))) = uint8(cl)
	gM = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*uint8)(unsafe.Add(a, uint32(gM+aT+2))) = uint8(cl)
	gN = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*uint8)(unsafe.Add(a, uint32(gN+aT+3))) = uint8(cl)
	eA = aT + 4
	if 288 != eA {
		aT = eA
		goto s
	}
	goto a
g:
	bz = 0
	c3 = aU
t:
	bA = bz + (l0 + base.I32_wrap_i64(aV)&63)
	bB = l1 + bz
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(bA+40))) = uint8(eM)
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bB+1))))
	*(*uint8)(unsafe.Add(a, uint32(bA+41))) = uint8(eN)
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bB+2))))
	*(*uint8)(unsafe.Add(a, uint32(bA+42))) = uint8(eO)
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bB+3))))
	*(*uint8)(unsafe.Add(a, uint32(bA+43))) = uint8(eP)
	cp = c3 + 4
	if aW&124 != cp {
		bz = bz + 4
		c3 = cp
		goto t
	}
	if c2 == 0 {
		goto j
	}
	c4 = cp
	goto h
m:
	fp = *(*int32)(unsafe.Add(a, uint32(do)))
	dO = *(*int32)(unsafe.Add(a, uint32(cz)))
	bE = *(*int32)(unsafe.Add(a, uint32(cE)))
	o = 15
	p = 13
	q = 10
	bF = *(*int32)(unsafe.Add(a, uint32(dq)))
	r = 25
	s = 14
	t = 3
	aJ = fp + (dO + (base.I32_rotl(bE, o) ^ base.I32_rotl(bE, p) ^ int32(uint32(bE)>>(uint(q)%32)))) + (base.I32_rotl(bF, r) ^ base.I32_rotl(bF, s) ^ int32(uint32(bF)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+256))) = aJ
	bG = *(*int32)(unsafe.Add(a, uint32(cA)))
	aO = *(*int32)(unsafe.Add(a, uint32(cF)))
	bH = *(*int32)(unsafe.Add(a, uint32(ds)))
	a8 = bF + bG + (base.I32_rotl(aO, o) ^ base.I32_rotl(aO, p) ^ int32(uint32(aO)>>(uint(q)%32))) + (base.I32_rotl(bH, r) ^ base.I32_rotl(bH, s) ^ int32(uint32(bH)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+260))) = a8
	bI = *(*int32)(unsafe.Add(a, uint32(cB)))
	bJ = *(*int32)(unsafe.Add(a, uint32(du)))
	a9 = bH + (bI + (base.I32_rotl(aJ, o) ^ base.I32_rotl(aJ, p) ^ int32(uint32(aJ)>>(uint(q)%32)))) + (base.I32_rotl(bJ, r) ^ base.I32_rotl(bJ, s) ^ int32(uint32(bJ)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+264))) = a9
	bK = *(*int32)(unsafe.Add(a, uint32(cC)))
	bL = *(*int32)(unsafe.Add(a, uint32(dw)))
	ba = bJ + (bK + (base.I32_rotl(a8, o) ^ base.I32_rotl(a8, p) ^ int32(uint32(a8)>>(uint(q)%32)))) + (base.I32_rotl(bL, r) ^ base.I32_rotl(bL, s) ^ int32(uint32(bL)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+268))) = ba
	bM = *(*int32)(unsafe.Add(a, uint32(cD)))
	bN = *(*int32)(unsafe.Add(a, uint32(dy)))
	bb = bL + (bM + (base.I32_rotl(a9, o) ^ base.I32_rotl(a9, p) ^ int32(uint32(a9)>>(uint(q)%32)))) + (base.I32_rotl(bN, r) ^ base.I32_rotl(bN, s) ^ int32(uint32(bN)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+272))) = bb
	bO = *(*int32)(unsafe.Add(a, uint32(cE)))
	bP = *(*int32)(unsafe.Add(a, uint32(dA)))
	bc = bN + (bO + (base.I32_rotl(ba, o) ^ base.I32_rotl(ba, p) ^ int32(uint32(ba)>>(uint(q)%32)))) + (base.I32_rotl(bP, r) ^ base.I32_rotl(bP, s) ^ int32(uint32(bP)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+276))) = bc
	bQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	bR = *(*int32)(unsafe.Add(a, uint32(dE)))
	bd = bQ + aJ + (base.I32_rotl(bc, o) ^ base.I32_rotl(bc, p) ^ int32(uint32(bc)>>(uint(q)%32))) + (base.I32_rotl(bR, r) ^ base.I32_rotl(bR, s) ^ int32(uint32(bR)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+284))) = bd
	be = bP + (aO + (base.I32_rotl(bb, o) ^ base.I32_rotl(bb, p) ^ int32(uint32(bb)>>(uint(q)%32)))) + (base.I32_rotl(bQ, r) ^ base.I32_rotl(bQ, s) ^ int32(uint32(bQ)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+280))) = be
	bS = dO + (base.I32_rotl(bG, r) ^ base.I32_rotl(bG, s) ^ int32(uint32(bG)>>(uint(t)%32))) + a9 + (base.I32_rotl(bd, o) ^ base.I32_rotl(bd, p) ^ int32(uint32(bd)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+292))) = bS
	cG = *(*int32)(unsafe.Add(a, uint32(cz)))
	bf = a8 + bR + (base.I32_rotl(be, o) ^ base.I32_rotl(be, p) ^ int32(uint32(be)>>(uint(q)%32))) + (base.I32_rotl(cG, r) ^ base.I32_rotl(cG, s) ^ int32(uint32(cG)>>(uint(t)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+288))) = bf
	fq = *(*int32)(unsafe.Add(a, uint32(cB)))
	bT = fq + (bb + (base.I32_rotl(bK, r) ^ base.I32_rotl(bK, s) ^ int32(uint32(bK)>>(uint(t)%32)))) + (base.I32_rotl(bS, o) ^ base.I32_rotl(bS, p) ^ int32(uint32(bS)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+300))) = bT
	fr = *(*int32)(unsafe.Add(a, uint32(cA)))
	bU = fr + (ba + (base.I32_rotl(bI, r) ^ base.I32_rotl(bI, s) ^ int32(uint32(bI)>>(uint(t)%32)))) + (base.I32_rotl(bf, o) ^ base.I32_rotl(bf, p) ^ int32(uint32(bf)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+296))) = bU
	fs = *(*int32)(unsafe.Add(a, uint32(cC)))
	bV = fs + (bc + (base.I32_rotl(bM, r) ^ base.I32_rotl(bM, s) ^ int32(uint32(bM)>>(uint(t)%32)))) + (base.I32_rotl(bU, o) ^ base.I32_rotl(bU, p) ^ int32(uint32(bU)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+304))) = bV
	ft = *(*int32)(unsafe.Add(a, uint32(cD)))
	bW = ft + (be + (base.I32_rotl(bO, r) ^ base.I32_rotl(bO, s) ^ int32(uint32(bO)>>(uint(t)%32)))) + (base.I32_rotl(bT, o) ^ base.I32_rotl(bT, p) ^ int32(uint32(bT)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(c+308))) = bW
	*(*int32)(unsafe.Add(a, uint32(c+312))) = bE + (base.I32_rotl(aO, r) ^ base.I32_rotl(aO, s) ^ int32(uint32(aO)>>(uint(t)%32))) + bd + (base.I32_rotl(bV, o) ^ base.I32_rotl(bV, p) ^ int32(uint32(bV)>>(uint(q)%32)))
	fu = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(c+316))) = fu + (bf + (base.I32_rotl(aJ, r) ^ base.I32_rotl(aJ, s) ^ int32(uint32(aJ)>>(uint(t)%32)))) + (base.I32_rotl(bW, o) ^ base.I32_rotl(bW, p) ^ int32(uint32(bW)>>(uint(q)%32)))
	e = e - -64
	goto l
n:
	cH = dW
	c7 = cq
u:
	bX = 0
v:
	cI = *(*int32)(unsafe.Add(a, uint32(cH+bX)))
	dX = 8
	*(*int32)(unsafe.Add(a, uint32(b+bX))) = int32(uint32((cI^base.I32_rotr(cI, int32(16)))&-16711936)>>(uint(dX)%32)) ^ base.I32_rotr(cI, dX)
	dY = bX + 4
	if dY != 64 {
		bX = dY
		goto v
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eK
	bg = b + 276
	bh = b + 280
	bi = b + 272
	bj = b + 284
	bk = b + 268
	bl = b + 260
	bm = b + 264
	f = -192
w:
	fK = *(*int32)(unsafe.Add(a, uint32(bj)))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	d = b + f
	dZ = d + 192
	fM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aK = *(*int32)(unsafe.Add(a, uint32(bi)))
	u = 26
	v = 21
	w = 7
	bY = *(*int32)(unsafe.Add(a, uint32(bg)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	d0 = fK + (fL + (fM + (base.I32_rotl(aK, u) ^ base.I32_rotl(aK, v) ^ base.I32_rotl(aK, w))) + (aK&(bY^cJ) ^ cJ))
	fN = *(*int32)(unsafe.Add(a, uint32(bk)))
	at = d0 + fN
	*(*int32)(unsafe.Add(a, uint32(bk))) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	x = 30
	y = 19
	z = 10
	cK = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(bl)))
	T = base.I32_rotl(au, x) ^ base.I32_rotl(au, y) ^ base.I32_rotl(au, z) + d0 + ((cK|bn)&au | cK&bn)
	*(*int32)(unsafe.Add(a, uint32(bj))) = T
	fO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	d1 = d + 196
	fP = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = fO + (fP + (cJ + (bY ^ at&(bY^aK)) + (base.I32_rotl(at, u) ^ base.I32_rotl(at, v) ^ base.I32_rotl(at, w))))
	av = cK + d2
	*(*int32)(unsafe.Add(a, uint32(bm))) = av
	U = T&(au|bn) | au&bn + d2 + (base.I32_rotl(T, x) ^ base.I32_rotl(T, y) ^ base.I32_rotl(T, z))
	*(*int32)(unsafe.Add(a, uint32(bh))) = U
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	d3 = d + 200
	fR = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = fQ + (bY + fR) + (aK ^ av&(aK^at)) + (base.I32_rotl(av, u) ^ base.I32_rotl(av, v) ^ base.I32_rotl(av, w))
	aw = bn + d4
	*(*int32)(unsafe.Add(a, uint32(bl))) = aw
	V = U&(T|au) | T&au + (base.I32_rotl(U, x) ^ base.I32_rotl(U, y) ^ base.I32_rotl(U, z)) + d4
	*(*int32)(unsafe.Add(a, uint32(bg))) = V
	fS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	d5 = d + 204
	fT = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = fS + (aK + fT) + (aw&(av^at) ^ at) + (base.I32_rotl(aw, u) ^ base.I32_rotl(aw, v) ^ base.I32_rotl(aw, w))
	ax = au + d6
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	W = V&(T|U) | T&U + (base.I32_rotl(V, x) ^ base.I32_rotl(V, y) ^ base.I32_rotl(V, z)) + d6
	*(*int32)(unsafe.Add(a, uint32(bi))) = W
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	d7 = d + 208
	fV = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = fU + (fV + at) + (ax&(av^aw) ^ av) + (base.I32_rotl(ax, u) ^ base.I32_rotl(ax, v) ^ base.I32_rotl(ax, w))
	X = d8 + (W&(V|U) | V&U + (base.I32_rotl(W, x) ^ base.I32_rotl(W, y) ^ base.I32_rotl(W, z)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = X
	ay = T + d8
	*(*int32)(unsafe.Add(a, uint32(bj))) = ay
	fW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	d9 = d + 212
	fX = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = fW + (fX + av) + (ay&(ax^aw) ^ aw) + (base.I32_rotl(ay, u) ^ base.I32_rotl(ay, v) ^ base.I32_rotl(ay, w))
	Y = ea + (X&(V|W) | V&W + (base.I32_rotl(X, x) ^ base.I32_rotl(X, y) ^ base.I32_rotl(X, z)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y
	az = ea + U
	*(*int32)(unsafe.Add(a, uint32(bh))) = az
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	eb = d + 216
	fZ = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = fY + (fZ + aw) + (az&(ax^ay) ^ ax) + (base.I32_rotl(az, u) ^ base.I32_rotl(az, v) ^ base.I32_rotl(az, w))
	Z = ec + (Y&(W|X) | W&X + (base.I32_rotl(Y, x) ^ base.I32_rotl(Y, y) ^ base.I32_rotl(Y, z)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	aA = V + ec
	*(*int32)(unsafe.Add(a, uint32(bg))) = aA
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	ed = d + 220
	f1 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = f0 + (f1 + ax) + (aA&(az^ay) ^ ay) + (base.I32_rotl(aA, u) ^ base.I32_rotl(aA, v) ^ base.I32_rotl(aA, w))
	aa = ee + (Z&(Y|X) | Y&X + (base.I32_rotl(Z, x) ^ base.I32_rotl(Z, y) ^ base.I32_rotl(Z, z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	aB = W + ee
	*(*int32)(unsafe.Add(a, uint32(bi))) = aB
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	ef = d + 224
	f3 = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = f2 + (f3 + ay) + (aB&(az^aA) ^ az) + (base.I32_rotl(aB, u) ^ base.I32_rotl(aB, v) ^ base.I32_rotl(aB, w))
	ab = eg + (aa&(Y|Z) | Y&Z + (base.I32_rotl(aa, x) ^ base.I32_rotl(aa, y) ^ base.I32_rotl(aa, z)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ab
	aC = X + eg
	*(*int32)(unsafe.Add(a, uint32(bk))) = aC
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	cL = d + 228
	f5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	eh = f4 + (f5 + az) + (aC&(aB^aA) ^ aA) + (base.I32_rotl(aC, u) ^ base.I32_rotl(aC, v) ^ base.I32_rotl(aC, w))
	ac = eh + (ab&(aa|Z) | aa&Z + (base.I32_rotl(ab, x) ^ base.I32_rotl(ab, y) ^ base.I32_rotl(ab, z)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac
	aD = Y + eh
	*(*int32)(unsafe.Add(a, uint32(bm))) = aD
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	cM = d + 232
	f7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	ei = f6 + (aA + f7) + (aD&(aB^aC) ^ aB) + (base.I32_rotl(aD, u) ^ base.I32_rotl(aD, v) ^ base.I32_rotl(aD, w))
	ad = ei + (ac&(aa|ab) | aa&ab + (base.I32_rotl(ac, x) ^ base.I32_rotl(ac, y) ^ base.I32_rotl(ac, z)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad
	aE = Z + ei
	*(*int32)(unsafe.Add(a, uint32(bl))) = aE
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	cN = d + 236
	f9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	ej = f8 + f9 + aB + (aE&(aD^aC) ^ aC) + (base.I32_rotl(aE, u) ^ base.I32_rotl(aE, v) ^ base.I32_rotl(aE, w))
	ae = ej + (ad&(ab|ac) | ab&ac + (base.I32_rotl(ad, x) ^ base.I32_rotl(ad, y) ^ base.I32_rotl(ad, z)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	aF = aa + ej
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	ga = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	cO = d + 240
	gb = *(*int32)(unsafe.Add(a, uint32(cO)))
	ek = ga + gb + aC + (aF&(aD^aE) ^ aD) + (base.I32_rotl(aF, u) ^ base.I32_rotl(aF, v) ^ base.I32_rotl(aF, w))
	aG = ek + (ae&(ad|ac) | ad&ac + (base.I32_rotl(ae, x) ^ base.I32_rotl(ae, y) ^ base.I32_rotl(ae, z)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aG
	aL = ab + ek
	*(*int32)(unsafe.Add(a, uint32(bj))) = aL
	gc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	cP = d + 244
	gd = *(*int32)(unsafe.Add(a, uint32(cP)))
	el = gc + gd + aD + (aL&(aF^aE) ^ aE) + (base.I32_rotl(aL, u) ^ base.I32_rotl(aL, v) ^ base.I32_rotl(aL, w))
	aP = el + (aG&(ad|ae) | ad&ae + (base.I32_rotl(aG, x) ^ base.I32_rotl(aG, y) ^ base.I32_rotl(aG, z)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aP
	aS = ac + el
	*(*int32)(unsafe.Add(a, uint32(bh))) = aS
	ge = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	cQ = d + 248
	gf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	em = ge + gf + aE + (aS&(aF^aL) ^ aF) + (base.I32_rotl(aS, u) ^ base.I32_rotl(aS, v) ^ base.I32_rotl(aS, w))
	bo = em + (aP&(aG|ae) | aG&ae + (base.I32_rotl(aP, x) ^ base.I32_rotl(aP, y) ^ base.I32_rotl(aP, z)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bo
	bp = ad + em
	*(*int32)(unsafe.Add(a, uint32(bg))) = bp
	gg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	cR = d + 252
	gh = *(*int32)(unsafe.Add(a, uint32(cR)))
	en = gg + gh + aF + (bp&(aL^aS) ^ aL) + (base.I32_rotl(bp, u) ^ base.I32_rotl(bp, v) ^ base.I32_rotl(bp, w))
	eo = en + (bo&(aP|aG) | aP&aG + (base.I32_rotl(bo, x) ^ base.I32_rotl(bo, y) ^ base.I32_rotl(bo, z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae + en
	if f != 0 {
		goto x
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = gp + eo
	eq = l0 + 4
	gq = *(*int32)(unsafe.Add(a, uint32(eq)))
	gr = *(*int32)(unsafe.Add(a, uint32(b+260)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = gq + gr
	er = l0 + 8
	gs = *(*int32)(unsafe.Add(a, uint32(er)))
	gt = *(*int32)(unsafe.Add(a, uint32(b+264)))
	*(*int32)(unsafe.Add(a, uint32(er))) = gs + gt
	es = l0 + 12
	gu = *(*int32)(unsafe.Add(a, uint32(es)))
	gv = *(*int32)(unsafe.Add(a, uint32(b+268)))
	*(*int32)(unsafe.Add(a, uint32(es))) = gu + gv
	et = l0 + 16
	gw = *(*int32)(unsafe.Add(a, uint32(et)))
	gx = *(*int32)(unsafe.Add(a, uint32(b+272)))
	*(*int32)(unsafe.Add(a, uint32(et))) = gw + gx
	eu = l0 + 20
	gy = *(*int32)(unsafe.Add(a, uint32(eu)))
	gz = *(*int32)(unsafe.Add(a, uint32(b+276)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = gy + gz
	ev = l0 + 24
	gA = *(*int32)(unsafe.Add(a, uint32(ev)))
	gB = *(*int32)(unsafe.Add(a, uint32(b+280)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = gA + gB
	ew = l0 + 28
	gC = *(*int32)(unsafe.Add(a, uint32(ew)))
	gD = *(*int32)(unsafe.Add(a, uint32(b+284)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = gC + gD
	ex = cH - -64
	cr = c7 + -64
	if 63 < uint64(cr) {
		cH = ex
		c7 = cr
		goto u
	}
	cT = ex
	aX = cr
	goto o
x:
	gi = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ep = *(*int32)(unsafe.Add(a, uint32(cL)))
	bZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	A = 15
	B = 13
	C = 10
	b0 = *(*int32)(unsafe.Add(a, uint32(d1)))
	D = 25
	E = 14
	F = 3
	aM = gi + (ep + (base.I32_rotl(bZ, A) ^ base.I32_rotl(bZ, B) ^ int32(uint32(bZ)>>(uint(C)%32)))) + (base.I32_rotl(b0, D) ^ base.I32_rotl(b0, E) ^ int32(uint32(b0)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+256))) = aM
	b1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bq = b0 + b1 + (base.I32_rotl(aQ, A) ^ base.I32_rotl(aQ, B) ^ int32(uint32(aQ)>>(uint(C)%32))) + (base.I32_rotl(b2, D) ^ base.I32_rotl(b2, E) ^ int32(uint32(b2)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+260))) = bq
	b3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d5)))
	br = b2 + (b3 + (base.I32_rotl(aM, A) ^ base.I32_rotl(aM, B) ^ int32(uint32(aM)>>(uint(C)%32)))) + (base.I32_rotl(b4, D) ^ base.I32_rotl(b4, E) ^ int32(uint32(b4)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+264))) = br
	b5 = *(*int32)(unsafe.Add(a, uint32(cO)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bs = b4 + (b5 + (base.I32_rotl(bq, A) ^ base.I32_rotl(bq, B) ^ int32(uint32(bq)>>(uint(C)%32)))) + (base.I32_rotl(b6, D) ^ base.I32_rotl(b6, E) ^ int32(uint32(b6)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+268))) = bs
	b7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d9)))
	bt = b6 + (b7 + (base.I32_rotl(br, A) ^ base.I32_rotl(br, B) ^ int32(uint32(br)>>(uint(C)%32)))) + (base.I32_rotl(b8, D) ^ base.I32_rotl(b8, E) ^ int32(uint32(b8)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+272))) = bt
	b9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ca = *(*int32)(unsafe.Add(a, uint32(eb)))
	bu = b8 + (b9 + (base.I32_rotl(bs, A) ^ base.I32_rotl(bs, B) ^ int32(uint32(bs)>>(uint(C)%32)))) + (base.I32_rotl(ca, D) ^ base.I32_rotl(ca, E) ^ int32(uint32(ca)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+276))) = bu
	cb = *(*int32)(unsafe.Add(a, uint32(ed)))
	cc = *(*int32)(unsafe.Add(a, uint32(ef)))
	bv = cb + aM + (base.I32_rotl(bu, A) ^ base.I32_rotl(bu, B) ^ int32(uint32(bu)>>(uint(C)%32))) + (base.I32_rotl(cc, D) ^ base.I32_rotl(cc, E) ^ int32(uint32(cc)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+284))) = bv
	bw = ca + (aQ + (base.I32_rotl(bt, A) ^ base.I32_rotl(bt, B) ^ int32(uint32(bt)>>(uint(C)%32)))) + (base.I32_rotl(cb, D) ^ base.I32_rotl(cb, E) ^ int32(uint32(cb)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+280))) = bw
	cd = ep + (base.I32_rotl(b1, D) ^ base.I32_rotl(b1, E) ^ int32(uint32(b1)>>(uint(F)%32))) + br + (base.I32_rotl(bv, A) ^ base.I32_rotl(bv, B) ^ int32(uint32(bv)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+292))) = cd
	cS = *(*int32)(unsafe.Add(a, uint32(cL)))
	bx = bq + cc + (base.I32_rotl(bw, A) ^ base.I32_rotl(bw, B) ^ int32(uint32(bw)>>(uint(C)%32))) + (base.I32_rotl(cS, D) ^ base.I32_rotl(cS, E) ^ int32(uint32(cS)>>(uint(F)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+288))) = bx
	gj = *(*int32)(unsafe.Add(a, uint32(cN)))
	ce = gj + (bt + (base.I32_rotl(b5, D) ^ base.I32_rotl(b5, E) ^ int32(uint32(b5)>>(uint(F)%32)))) + (base.I32_rotl(cd, A) ^ base.I32_rotl(cd, B) ^ int32(uint32(cd)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+300))) = ce
	gk = *(*int32)(unsafe.Add(a, uint32(cM)))
	cf = gk + (bs + (base.I32_rotl(b3, D) ^ base.I32_rotl(b3, E) ^ int32(uint32(b3)>>(uint(F)%32)))) + (base.I32_rotl(bx, A) ^ base.I32_rotl(bx, B) ^ int32(uint32(bx)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+296))) = cf
	gl = *(*int32)(unsafe.Add(a, uint32(cO)))
	cg = gl + (bu + (base.I32_rotl(b7, D) ^ base.I32_rotl(b7, E) ^ int32(uint32(b7)>>(uint(F)%32)))) + (base.I32_rotl(cf, A) ^ base.I32_rotl(cf, B) ^ int32(uint32(cf)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+304))) = cg
	gm = *(*int32)(unsafe.Add(a, uint32(cP)))
	ch = gm + (bw + (base.I32_rotl(b9, D) ^ base.I32_rotl(b9, E) ^ int32(uint32(b9)>>(uint(F)%32)))) + (base.I32_rotl(ce, A) ^ base.I32_rotl(ce, B) ^ int32(uint32(ce)>>(uint(C)%32)))
	*(*int32)(unsafe.Add(a, uint32(d+308))) = ch
	*(*int32)(unsafe.Add(a, uint32(d+312))) = bZ + (base.I32_rotl(aQ, D) ^ base.I32_rotl(aQ, E) ^ int32(uint32(aQ)>>(uint(F)%32))) + bv + (base.I32_rotl(cg, A) ^ base.I32_rotl(cg, B) ^ int32(uint32(cg)>>(uint(C)%32)))
	gn = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(d+316))) = gn + (bx + (base.I32_rotl(aM, D) ^ base.I32_rotl(aM, E) ^ int32(uint32(aM)>>(uint(F)%32)))) + (base.I32_rotl(ch, A) ^ base.I32_rotl(ch, B) ^ int32(uint32(ch)>>(uint(C)%32)))
	f = f - -64
	goto w
p:
	ci = 0
	da = c9
y:
	cj = l0 + ci
	ck = ci + cT
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	*(*uint8)(unsafe.Add(a, uint32(cj+40))) = uint8(gE)
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ck+1))))
	*(*uint8)(unsafe.Add(a, uint32(cj+41))) = uint8(gF)
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(ck+2))))
	*(*uint8)(unsafe.Add(a, uint32(cj+42))) = uint8(gG)
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ck+3))))
	*(*uint8)(unsafe.Add(a, uint32(cj+43))) = uint8(gH)
	cs = da + 4
	if aX&60 != cs {
		ci = ci + 4
		da = cs
		goto y
	}
	if c8 == 0 {
		goto b
	}
	db = cs
	goto q
d:
	cm = 0
	df = aU
z:
	cn = cm + (l0 + base.I32_wrap_i64(aV)&63)
	co = l1 + cm
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	*(*uint8)(unsafe.Add(a, uint32(cn+40))) = uint8(gO)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(co+1))))
	*(*uint8)(unsafe.Add(a, uint32(cn+41))) = uint8(gP)
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(co+2))))
	*(*uint8)(unsafe.Add(a, uint32(cn+42))) = uint8(gQ)
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(co+3))))
	*(*uint8)(unsafe.Add(a, uint32(cn+43))) = uint8(gR)
	ct = df + 4
	if l2&-4 != ct {
		cm = cm + 4
		df = ct
		goto z
	}
	if de == 0 {
		goto a
	}
	dg = ct
	goto e
}
