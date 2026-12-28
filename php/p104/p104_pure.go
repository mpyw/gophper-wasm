//go:build !arm64 && !amd64

package p104

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p103"
	"unsafe"
)

func Fn663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, ai, b, p, aj, q, ak, r, u, P, al, Q, R, am, an, S int32
	var l, j, v, ao, ap, T, aq, ar, w, x, as, at, U, au, av, y int32
	var z, A, B, C, D, E, aw, k, ax, ay, F, az, V, aA, W, e int32
	var d, c, X, G, Y, aB, aC, s, Z, aD, aE, n, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aa, aR, aS, ab, aT, ac, aU, aV int32
	var H, I, aW, J, K, L, ad, t, N, O, o, aX, aY, aZ, a0, a1 int32
	var a2, ae, f, g, a3, a4, af, a5, ag, a6, ah, a7 int32
	var h, a8 int64
	i = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-6) <= 4294967291 {
		goto l
	}
	q = 9
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak != 7 {
		goto m
	}
	r = l0 - -64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P != 6 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	S = an
o:
	l = S
	j = 0
p:
	if p == 2 {
		k = i
		goto c
	}
	v = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao == 4 {
		goto q
	}
	T = 3
	aq = Fn9548(m, v, b+92, T)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		y = v
		z = T
		A = q
		goto f
	}
r:
	if uint32(p) < 4 {
		k = i
		goto c
	}
	w = l0 + 96
	if p != 5 {
		k = w
		goto c
	}
	x = l0 + 112
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if as == 4 {
		goto s
	}
	U = 5
	au = Fn9548(m, x, b+88, U)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		k = w
		goto c
	}
	y = x
	z = U
	A = q
f:
	B = y
	C = z
	D = A
	E = 0
g:
	Fn9525(m, D, C, 0, E, B)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
t:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if j != 0 {
		goto u
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ay&64 != 0 {
		goto h
	}
	F = l
v:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
h:
	V = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if V == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	W = 0
	e = aA
	d = j
	c = l
	X = W
	G = W
	Y = V
x:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aB&4 != 0 {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = aC
	Z = e + 24
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aD != 0 {
		goto A
	}
	J = d
	K = c
	L = G
B:
	ad = Y - 1
	if ad != 0 {
		e = Z
		d = J
		c = K
		X = s
		G = L
		Y = ad
		goto x
	}
	t = J
	N = K
	O = L
C:
	if k == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aX != 0 {
		goto D
	}
	Fn11797(m, o+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
i:
	if t != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if a2&64 != 0 {
		goto F
	}
	ae = 262
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto b
l:
	Fn9524(m, 2, 5)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		y = i
		z = i
		A = 1
		goto f
	}
a:
	return
m:
	B = l0 + 48
	C = 1
	D = q
	E = 6
	goto g
n:
	if P == 7 {
		goto H
	}
	Q = 2
	R = Fn9542(m, r, Q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if R != 0 {
		S = R
		goto o
	}
	B = r
	C = Q
	D = q
	E = 26
	goto g
H:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	l = i
	j = al
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	goto r
s:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	k = w
	goto c
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ax&64 == 0 {
		F = j
		goto v
	}
	goto h
d:
	if f != 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto b
	}
	if ag&128 != 0 {
		goto J
	}
	Fn9438(m, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	f = d
	g = c
	goto d
w:
	t = j
	N = l
	O = 0
	goto C
y:
	s = X
	Z = e + 16
	goto z
A:
	if s == 0 {
		goto L
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48
	a8 = *(*int64)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	aG = Fn9626(m, e, n, n, n, b - -64, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto M
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aL = Fn661(m, b, s, 0, b+16, b - -64, c, d, aJ, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9622(m, b - -64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch aO - 2 {
	case 0, 1, 2, 3:
		goto t
	case 4:
		goto N
	case 5:
		goto O
	default:
		goto K
	}
L:
	Fn9532(m, 1, 8496404, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = d
	g = c
	goto d
M:
	Fn9532(m, 1, 8534087, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = d
	g = c
	goto d
j:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if aW != 0 {
		f = H
		g = I
		goto d
	}
	J = H
	K = I
	L = aL + G
	goto B
N:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab&64 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = aT - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto e
	}
	if ab&128 != 0 {
		goto P
	}
	Fn9438(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	H = d
	I = aV
	goto j
O:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aP&64 != 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto k
	}
	Fn11314(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	H = aS
	I = c
	goto j
P:
	Fn27978(m, c)
	a = m.M
	goto e
D:
	Fn9634(m, o, O)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a0&64 == 0 {
		goto b
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a1)
	goto b
F:
	ae = 6
	goto G
I:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a3&64 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto b
	}
	Fn11314(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
J:
	Fn27978(m, g)
	a = m.M
	goto b
}
func Fn1355(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aZ, b, a0, w, Z, x, aa, y, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var z, a9, ab, f, j, ac, ba, bb, bc, ad, bd, ae, be, af, ag, k int32
	var bf, bg, ah, A, l, ai, aj, B, bh, ak, C, bi, bj, D, bk, bl int32
	var bm, bn, bo, al, bp, am, an, d, E, bq, br, g, n, ao, bs, bt int32
	var bu, ap, bv, aq, bw, ar, as, o, bx, by, at, F, p, au, av, G int32
	var bz, aw, H, bA, bB, I, bC, bD, bE, bF, bG, ax, bH, J, ay, az int32
	var c, bI, K, bJ, bK, h, q, aA, bL, bM, bN, aB, bO, aC, bP, aD int32
	var aE, r, bQ, bR, aF, L, s, aG, aH, N, bS, aI, O, bT, bU, P int32
	var bV, bW, bX, bY, bZ, aJ, b0, Q, aK, e, R, b1, b2, i, t, aL int32
	var b3, b4, b5, aM, b6, aN, b7, aO, aP, u, b8, b9, aQ, S, v, aR int32
	var aS, T, ca, aT, U, cb, cc, V, cd, ce, cf, cg, ch, aU, ci, W int32
	var aV, cj, aW, X, aX, Y, aY, ck, cl int32
	_, _, _, _ = bm, bE, bX, cf
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch a0 - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
b:
	m.G0 = b + 80
	return
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a5 != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if a6 != 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a7 == a8 {
		goto b
	}
g:
	z = 0
	Fn11252(m, b+8, z, z, z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ab == 0 {
		goto h
	}
	f = b + 8
	j = base.I32_rotl(ab, int32(29))
	ac = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ba&4 != 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(ae+(be|j)<<2)))
	if af == -1 {
		A = ac
		goto c
	}
	ag = af
C:
	k = ag + ae
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bf != j {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bg != 0 {
		goto i
	}
	l = k
j:
	if l == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if al == bp {
		goto h
	}
	am = al
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = am
h:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if an != 0 {
		goto F
	}
G:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if az == 0 {
		goto k
	}
	c = az
l:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bI != 1 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if K == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bJ == K {
		goto H
	}
	h = b + 8
	q = base.I32_rotl(K, int32(29))
	aA = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bL&4 != 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+(bP|q)<<2)))
	if aD == -1 {
		L = aA
		goto d
	}
	aE = aD
J:
	r = aE + aC
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bQ != q {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bR != 0 {
		goto o
	}
	s = r
p:
	if s == 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aJ == b0 {
		goto n
	}
	Q = aJ
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Q
n:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aK != 0 {
		goto L
	}
M:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cj != 1 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aW != 0 {
		c = aW
		goto l
	}
m:
	X = c
N:
	aX = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if aX != 0 {
		c = aX
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if Y == l1 {
		goto k
	}
	if Y != 0 {
		X = Y
		goto N
	}
	aY = 0
	Fn11869(m, aY, 9223788, aY)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
k:
	Fn11312(m, b+8)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if Z != 0 {
		goto O
	}
	x = 9355702
P:
	aa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aa != 0 {
		goto Q
	}
	y = 9355702
R:
	a1 = Fn27955(m, y)
	a = m.M
	a2 = Fn27955(m, x)
	a = m.M
	a3 = Fn1347(m, l0, y, a1, x, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = a3
	goto b
O:
	x = Z
	goto P
Q:
	y = aa
	goto R
a:
	return
c:
	l = A
	goto j
B:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(j) < uint32(bb) {
		goto S
	}
T:
	l = 0
	goto j
S:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = bc + j<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if bd != 0 {
		A = ad
		goto c
	}
	goto T
U:
	A = ac
	goto c
i:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ah != -1 {
		ag = ah
		goto C
	}
	goto U
D:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj != 0 {
		goto V
	}
	B = 9355702
W:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if ak != 0 {
		goto X
	}
	C = 9355702
Y:
	bi = Fn27955(m, C)
	a = m.M
	bj = Fn27955(m, B)
	a = m.M
	D = Fn1347(m, bh, C, bi, B, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bm = Fn11299(m, b+8, base.I32_rotl(bl, int32(29)), b - -64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	am = D
	goto E
V:
	B = aj
	goto W
X:
	C = ak
	goto Y
F:
	d = an
Z:
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bq == E {
		goto aa
	}
	g = b + 8
	n = base.I32_rotl(E, int32(29))
	ao = 0
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bs&4 != 0 {
		goto ab
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+(bw|n)<<2)))
	if ar == -1 {
		F = ao
		goto e
	}
	as = ar
ac:
	o = as + aq
	bx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bx != n {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if by != 0 {
		goto s
	}
	p = o
t:
	if p == 0 {
		goto ad
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ax == bH {
		goto r
	}
	J = ax
u:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = J
r:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ay != 0 {
		d = ay
		goto Z
	}
	goto G
aa:
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = br
	goto u
e:
	p = F
	goto t
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(n) < uint32(bt) {
		goto ae
	}
af:
	p = 0
	goto t
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = bu + n<<4
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if bv != 0 {
		F = ap
		goto e
	}
	goto af
ag:
	F = ao
	goto e
s:
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if at != -1 {
		as = at
		goto ac
	}
	goto ag
ad:
	au = *(*int32)(unsafe.Add(a, uint32(d)+36))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if av != 0 {
		goto ah
	}
	G = 9355702
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if aw != 0 {
		goto aj
	}
	H = 9355702
ak:
	bA = Fn27955(m, H)
	a = m.M
	bB = Fn27955(m, G)
	a = m.M
	I = Fn1347(m, bz, H, bA, G, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bE = Fn11299(m, b+8, base.I32_rotl(bD, int32(29)), b - -64)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	J = I
	goto u
ah:
	G = av
	goto ai
aj:
	H = aw
	goto ak
H:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = bK
	goto q
d:
	s = L
	goto p
I:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(q) < uint32(bM) {
		goto al
	}
am:
	s = 0
	goto p
al:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = bN + q<<4
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if bO != 0 {
		L = aB
		goto d
	}
	goto am
an:
	L = aA
	goto d
o:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aF != -1 {
		aE = aF
		goto J
	}
	goto an
K:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if aH != 0 {
		goto ao
	}
	N = 9355702
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if aI != 0 {
		goto aq
	}
	O = 9355702
ar:
	bT = Fn27955(m, O)
	a = m.M
	bU = Fn27955(m, N)
	a = m.M
	P = Fn1347(m, bS, O, bT, N, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	bX = Fn11299(m, b+8, base.I32_rotl(bW, int32(29)), b - -64)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	Q = P
	goto q
ao:
	N = aH
	goto ap
aq:
	O = aI
	goto ar
L:
	e = aK
as:
	R = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if R == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b1 == R {
		goto at
	}
	i = b + 8
	t = base.I32_rotl(R, int32(29))
	aL = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if b3&4 != 0 {
		goto au
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+(b7|t)<<2)))
	if aO == -1 {
		S = aL
		goto f
	}
	aP = aO
av:
	u = aP + aN
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b8 != t {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if b9 != 0 {
		goto w
	}
	v = u
x:
	if v == 0 {
		goto aw
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aU == ci {
		goto v
	}
	W = aU
y:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = W
v:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aV != 0 {
		e = aV
		goto as
	}
	goto M
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = b2
	goto y
f:
	v = S
	goto x
au:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(t) < uint32(b4) {
		goto ax
	}
ay:
	v = 0
	goto x
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aM = b5 + t<<4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if b6 != 0 {
		S = aM
		goto f
	}
	goto ay
az:
	S = aL
	goto f
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aQ != -1 {
		aP = aQ
		goto av
	}
	goto az
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS != 0 {
		goto aA
	}
	T = 9355702
aB:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aT != 0 {
		goto aC
	}
	U = 9355702
aD:
	cb = Fn27955(m, U)
	a = m.M
	cc = Fn27955(m, T)
	a = m.M
	V = Fn1347(m, ca, U, cb, T, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cf = Fn11299(m, b+8, base.I32_rotl(ce, int32(29)), b - -64)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	ch = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	W = V
	goto y
aA:
	T = aS
	goto aB
aC:
	U = aT
	goto aD
}
func Fn1654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, ad, ae, C, h, af, e, ag, ah, v, ai, aj, ak, f int32
	var al, am, w, an, ao, D, ap, aq, E, ar, F, as, at, G, H, au int32
	var I, d, x, y, J, t, K, n, L, o, av, z, p, i, aw, ax int32
	var ay, az, N, O, q, aA, aB, aC, P, aD, Q, R, S, u, aE, aF int32
	var aG, aH, T, U, r, aI, aJ, aK, aL, V, aM, j, aN, aO, aP, W int32
	var aQ, aR, A, B, aS, c, g, aT, aU, aV, s, aW, aX, k, aY, X int32
	var Y, Z, aa, aZ, a0, a1, l int32
	_, _, _, _, _, _ = ap, av, ax, aB, aF, aJ
	ab = m.G0
	b = ab - 32
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	ad = Fn9560(m, ac, 8631466, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = Fn27941(m, C, 39, h)
	a = m.M
	if af == 0 {
		goto e
	}
	ak = Fn27941(m, C, 34, h)
	a = m.M
	if ak == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	D = 7
	ap = Fn11736(m, b+16, D, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = E + ar
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F)+19)) = as
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = at
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 7
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = H + au
	d = H
	x = D
	y = G
g:
	if uint32(I) <= uint32(d) {
		goto h
	}
	J = 39
	t = I - d
	K = Fn27941(m, d, J, t)
	a = m.M
	if K != 0 {
		goto i
	}
	n = t
j:
	L = Fn27941(m, d, 34, t)
	a = m.M
	if L != 0 {
		goto k
	}
	o = t
l:
	av = base.B2i32(uint32(o) < uint32(n))
	if uint32(o) < uint32(n) {
		goto m
	}
	z = 34
n:
	if uint32(o) < uint32(n) {
		goto o
	}
	p = o
p:
	i = x + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aw) <= uint32(i) {
		goto q
	}
	N = y
r:
	*(*uint8)(unsafe.Add(a, uint32(i+N+15))) = uint8(z)
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = i
	q = i + p
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aA) <= uint32(q) {
		goto s
	}
	Q = i
	R = O
t:
	if p != 0 {
		goto u
	}
v:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
	u = q + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aE) <= uint32(u) {
		goto w
	}
	T = S
x:
	*(*uint8)(unsafe.Add(a, uint32(u+T+15))) = uint8(z)
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = u
	r = q + 2
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aI) <= uint32(r) {
		goto y
	}
	V = U
z:
	aM = 44
	*(*uint8)(unsafe.Add(a, uint32(r+V+15))) = uint8(aM)
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	if aN == 0 {
		d = d + p
		x = r
		y = j
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aO&64 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	W = aP - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto b
	}
	Fn9438(m, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	e = Fn9499(m, 1, h, 24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	ah = 39
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h + 2
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aj = 39
	*(*uint16)(unsafe.Add(a, uint32(v+e+17))) = uint16(aj)
	goto b
A:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, e+17, ai, v)
	goto B
f:
	f = Fn9499(m, 1, h, 24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	am = 34
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h + 2
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ao = 34
	*(*uint16)(unsafe.Add(a, uint32(w+f+17))) = uint16(ao)
	goto b
C:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, f+17, an, w)
	goto D
h:
	aR = 41
	*(*uint8)(unsafe.Add(a, uint32(x+y+15))) = uint8(aR)
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A != 0 {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	l = a1
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto b
i:
	n = K - d
	goto j
k:
	o = L - d
	goto l
m:
	z = J
	goto n
o:
	p = n
	goto p
q:
	ax = Fn11736(m, b+16, i, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = az
	goto r
s:
	aB = Fn11736(m, b+16, q, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = aD
	R = P
	goto t
u:
	base.MemoryCopy(m, Q+R+16, d, p)
	goto v
w:
	aF = Fn11736(m, b+16, u, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = aH
	goto x
y:
	aJ = Fn11736(m, b+16, r, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = aL
	goto z
E:
	B = 0
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(A+aS)+16)) = uint8(B)
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == B {
		l = B
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aT) <= uint32(g) {
		goto F
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aU&64 != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV != 1 {
		goto d
	}
	s = Fn9490(m, c, 1, g, 24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aX & -513
	l = s
	goto c
F:
	l = c
	goto c
d:
	k = Fn9485(m, g&-8+24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(X) {
		goto G
	}
	Y = X
H:
	Z = Y + 1
	if Z != 0 {
		goto I
	}
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ&64 != 0 {
		l = k
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 - 1
	l = k
	goto c
G:
	Y = g
	goto H
I:
	aa = 16
	base.MemoryCopy(m, k+aa, c+aa, Z)
	goto J
}
func Fn1689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var A, h, ab, e, n, g, f, i, ac, ad, ae, B, o, C, af, ag int32
	var p, D, d, ah, ai, aj, E, q, ak, al, am, an, F, G, r, ao int32
	var ap, s, aq, H, ar, j, I, J, b, t, K, L, as, at, c, N int32
	var O, au, P, av, u, Q, aw, v, R, S, k, w, ax, ay, T, U int32
	var az, V, aA, x, W, aB, y, X, Y, l, z, aC, aD, Z, aE, aF int32
	var aG, aH, aI int32
	var aa int64
	var aJ float32
	var aK float64
	A = l3
	h = l4
	ab = m.G0
	e = ab - 32
	m.G0 = e
	n = l0 + l1*12
	g = n + 180
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = *(*int32)(unsafe.Add(a, uint32(n)+180))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if i != ac {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = 1
	if i != 0 {
		goto h
	}
	o = B
i:
	C = Fn9490(m, ae, o, 24, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	p = ag
	D = C
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = D + p*24
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l5
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	ah = Fn9494(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	switch h - 1 {
	case 0, 5:
		goto k
	case 1:
		goto l
	case 2, 3, 4, 7, 8, 9, 10, 11:
		goto m
	case 6:
		goto n
	default:
	}
	am = 7
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(am)
k:
	if l5 == 0 {
		goto c
	}
n:
	if uint32(l7) < uint32(l5) {
		goto o
	}
	if l6 == 0 {
		goto d
	}
	if A == 37500 {
		goto p
	}
	r = l5
q:
	ao = Fn9495(m, l6, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
c:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = int32(int64(aI) | int64(int32(1)<<(uint(l1)%32)))
r:
	m.G0 = e + 32
	return
g:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = i
	D = ad
	goto j
h:
	o = i << (uint(B) % 32)
	goto i
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	aG = Fn9494(m, 9355702)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	aE = Fn9494(m, 9355702)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	goto c
m:
	if l5 == 0 {
		goto c
	}
	s = d + 16
	aq = base.B2i32(l5 == 1)
	if l5 == 1 {
		goto f
	}
	H = Fn9499(m, l5, 8, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if H != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto r
l:
	if uint32(l7) < uint32(l5) {
		goto s
	}
	if l6 == 0 {
		goto e
	}
	E = Fn27941(m, l6, 0, l5)
	a = m.M
	if E != 0 {
		goto t
	}
	q = l5
u:
	ak = Fn9495(m, l6, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l5
	Fn1686(m, 8780380, l0, 2, 8428347, e+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto e
t:
	q = E - l6
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l7
	*(*int32)(unsafe.Add(a, uint32(e))) = l5
	Fn1686(m, 8780380, l0, 2, 8428347, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto d
p:
	F = Fn27941(m, l6, 0, l5)
	a = m.M
	if F != 0 {
		goto v
	}
	G = l5
w:
	r = G
	goto q
v:
	G = F - l6
	goto w
f:
	j = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[5])))
	I = s
	J = l5
	b = l6
	t = 0
	K = j + l7
x:
	L = K - j
	if L < j {
		goto y
	}
	if aq == 0 {
		goto z
	}
	c = I
A:
	switch h - 3 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	}
a:
	Z = J - 1
	if Z != 0 {
		I = c
		J = Z
		b = b + j
		t = t + 8
		K = L
		goto x
	}
	goto c
y:
	Fn1686(m, 8780380, l0, 2, 8448473, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto c
z:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	c = at + t
	goto A
I:
	aK = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c))) = aK
	goto a
H:
	aJ = *(*float32)(unsafe.Add(a, uint32(b)))
	*(*float32)(unsafe.Add(a, uint32(c))) = aJ
	goto a
G:
	if f != 0 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	goto a
F:
	if f != 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	goto a
E:
	T = b + 1
	if f != 0 {
		goto L
	}
	U = T
M:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if f != 0 {
		goto N
	}
	V = b
O:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_extend16_s(az<<8 | aA)
	goto a
D:
	if f != 0 {
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	goto a
C:
	if f != 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	goto a
B:
	N = b + 1
	if f != 0 {
		goto R
	}
	O = N
S:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if f != 0 {
		goto T
	}
	P = b
U:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(c))) = au<<8 | av
	goto a
R:
	O = b
	goto S
T:
	P = N
	goto U
Q:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((u^base.I32_rotr(u, int32(16)))&-16711936)>>(uint(Q)%32)) ^ base.I32_rotr(u, Q)
	goto a
P:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	R = 16
	S = -16711936
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((v^base.I32_rotr(v, R))&S)>>(uint(k)%32)) ^ base.I32_rotr(v, k)
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((w^base.I32_rotr(w, R))&S)>>(uint(k)%32)) ^ base.I32_rotr(w, k)
	goto a
L:
	U = b
	goto M
N:
	V = T
	goto O
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	W = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((x^base.I32_rotr(x, int32(16)))&-16711936)>>(uint(W)%32)) ^ base.I32_rotr(x, W)
	goto a
J:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	X = 16
	Y = -16711936
	l = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((y^base.I32_rotr(y, X))&Y)>>(uint(l)%32)) ^ base.I32_rotr(y, l)
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((z^base.I32_rotr(z, X))&Y)>>(uint(l)%32)) ^ base.I32_rotr(z, l)
	goto a
}
func Fn1719(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, b, v, i, q, w, Q, f, x, R, S, y, T, U, z, V int32
	var r, W, j, A, X, B, c, h, k, Y, C, l, s, Z, t, n int32
	var D, aa, u, E, F, G, o, H, I, ab, J, ac, ad, ae, af, ag int32
	var e, K, p, ah, ai, aj, ak, d, L, al, am, an, ao, ap, aq, ar int32
	var as, at, g, au, N, O, av, aw, ax, ay int32
	_, _, _, _ = ad, ai, aq, aw
	P = m.G0
	b = P - 80
	m.G0 = b
	v = 20
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	switch i - 1 {
	case 0, 1, 3, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 41, 42, 43, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		goto k
	case 2:
		goto l
	case 4, 12, 60:
		goto m
	case 16:
		goto n
	case 17, 18:
		goto o
	case 19:
		goto p
	case 40, 44, 45, 46:
		e = v
		goto b
	case 47:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = Fn27900(m, ac, 9325147, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn11865(m, 1, 8592183, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = Fn27900(m, av, 9325104, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn11865(m, 1, 8592183, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	switch L {
	case 0:
		g = d
		goto d
	default:
	case 42:
		goto s
	case 43:
		goto t
	case 45:
		goto u
	case 47:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = Fn27900(m, ap, 9302764, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn11865(m, 1, 8592183, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch p - 33 {
	case 0:
		d = K
		goto c
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto w
	case 5:
		goto f
	case 27, 29:
		goto x
	case 28:
		goto y
	default:
	}
	if p == 94 {
		goto f
	}
	if p == 120 {
		d = K
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = Fn27900(m, ah, 9325857, b - -64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn11865(m, 1, 8592183, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	e = ag*10 + 20
	goto b
q:
	e = 30
	goto b
n:
	c = l0 + 32
	h = 0
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch k - 36 {
	case 0, 6, 7, 10, 27, 58:
		E = c
		F = h
		goto z
	case 1, 2, 3, 4, 5, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 57, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		u = c
		goto g
	case 55:
		goto A
	case 56:
		goto B
	case 87:
		goto C
	default:
	}
	if k == 0 {
		goto D
	}
	u = c
g:
	E = u
	F = h + 1
z:
	c = E + 1
	h = F
	goto e
p:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if j == 0 {
		e = v
		goto b
	}
	if uint32(j) <= 5 {
		goto E
	}
	B = j
F:
	e = B&255 + 20
	goto b
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	e = W*5 + 20
	goto b
k:
	z = (i - 1) & 255
	if uint32(z) <= 59 {
		goto G
	}
	r = -1
H:
	if r == -1 {
		goto r
	}
	e = r*10 + 20
	goto b
l:
	q = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if w == q {
		d = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Q = m.G0
	f = Q - 16
	m.G0 = f
	x = b + 32
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	R = Fn27922(m, f+12, 8953937, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	Fn8924(m, 0, 2, 8580213, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27978(m, U)
	a = m.M
h:
	m.G0 = f + 16
	d = q
	goto c
a:
	return 0
G:
	V = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[6])))
	r = V
	goto H
E:
	A = 10
	X = base.I32_rem_u_s(A, j)
	B = A - X
	goto F
D:
	G = 1
	if uint32(h) <= uint32(G) {
		goto I
	}
	o = h
J:
	if uint32(o) <= 5 {
		goto K
	}
	J = o
L:
	e = J + 20
	goto b
C:
	t = c
	n = k
M:
	if n == 0 {
		goto i
	}
	if n == 125 {
		goto i
	}
	D = t + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	t = D
	n = aa
	goto M
A:
	l = c + 1
	s = k
N:
	if s == 0 {
		goto j
	}
	if s == 93 {
		goto j
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	l = l + 1
	s = Z
	goto N
B:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Y != 0 {
		goto O
	}
	C = c
P:
	u = C
	goto g
O:
	C = c + 1
	goto P
Q:
	c = l - 1
	goto e
j:
	goto Q
R:
	c = t - base.B2i32(n == 0) + 1
	goto e
i:
	goto R
I:
	o = G
	goto J
K:
	H = 10
	I = 255
	ab = base.I32_rem_u_s(H, o&I)
	J = (H - ab) & I
	goto L
y:
	d = e + 10
	goto c
f:
	d = e - 10
	goto c
x:
	d = e - 20
	goto c
d:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	m.G0 = b + 80
	N = 1
	if g <= N {
		goto S
	}
	O = g
T:
	return base.B2i32(au == 0) + O
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	g = d + at
	goto d
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	ao = base.I32_div_s(d, an)
	g = ao
	goto d
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	g = d * am
	goto d
u:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	g = d - al
	goto d
S:
	O = N
	goto T
}
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var az, c, w, K, aA, aB, aC, aD, L, aE, aF, f, aG, aH, aI, e int32
	var x, aJ, aK, y, z, N, aL, O, P, Q, A, B, aM, C, R, n int32
	var aN, aO, S, aP, aQ, T, U, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, V, a1, a2, a3, W, a4, i, X, g, Y, a5, Z, D, o, aa int32
	var ab, ac, j, p, ad, k, E, ae, af, ag, ah, ai, aj, F, ak, al int32
	var am, an, ao, G, ap, a6, aq, ar, as, at, l, q, r, au, av, a7 int32
	var a8, H, aw, ax, a9, h, d, ba, ay, bb, bc, bd, be, b, s, t int32
	var u, I, J int32
	var v int64
	_, _ = aH, bc
	az = m.G0
	c = az - 16
	m.G0 = c
	w = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	switch K - w {
	case 0:
		goto h
	case 1, 6, 9, 54, 55, 56, 57, 58, 59:
		goto i
	case 2, 40, 45, 46, 51:
		goto j
	case 3, 7, 10, 22:
		goto k
	case 4, 12, 17, 18, 60:
		goto l
	case 5, 8, 11, 20:
		goto m
	case 13, 14, 15, 21:
		goto n
	case 16:
		goto o
	case 19:
		goto p
	case 23, 24, 25:
		goto q
	case 26, 27, 28:
		goto r
	case 29, 30, 31:
		goto s
	case 32, 33, 34:
		goto t
	case 35, 36, 37:
		goto u
	default:
		s = 0
		t = c
		u = w
	case 47:
		goto v
	case 48, 49, 50:
		goto w
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	I = u
	J = t
f:
	m.G0 = J + 16
	return I
a:
	if uint32(l2) < uint32(b) {
		I = -1
		J = c
		goto f
	}
	s = b
	t = c
	u = w
	goto d
w:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = be + 16
	goto a
v:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i == 0 {
		d = -1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if X != 0 {
		goto x
	}
	g = l2
y:
	if g == 0 {
		d = -1
		goto b
	}
	Y = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Z = 31
	if a5&Z == Z {
		goto z
	}
	j = Y
A:
	if uint32(g) <= uint32(j) {
		d = -1
		goto b
	}
	p = j + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	k = ad & 127
	if uint32(g) <= uint32(p+k) {
		h = -1
		goto c
	}
	E = base.I32_extend8_s(ad)
	if 0 <= E {
		goto B
	}
	if k == 0 {
		goto C
	}
	ae = E & 3
	af = 0
	if 4 <= uint32(k) {
		goto D
	}
	am = af
	an = p
E:
	ao = am
	G = an + i
	ap = af
F:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aq = a6 | ao<<8
	ar = 1
	as = ap + ar
	if as&255 != ae {
		ao = aq
		G = G + ar
		ap = as
		goto F
	}
	at = aq
G:
	l = at
	q = j + (k-1)&255 + 2
H:
	r = -1
	if l == r {
		h = r
		goto c
	}
	if uint32(q^-1) < uint32(l) {
		h = r
		goto c
	}
	if uint32(g) < uint32(l+q) {
		h = r
		goto c
	}
	au = l
	av = q
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = a7 + (a8 + av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aw == 0 {
		h = H
		goto c
	}
	ax = au + H
	if uint32(l2) < uint32(ax) {
		d = -1
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(a9+aw<<4-16))) = ax
	h = H
c:
	d = h
b:
	if base.B2i32(d != -1)&base.B2i32(uint32(d) <= uint32(l2)) != 0 {
		b = d
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ba&1 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	bc = Fn27900(m, bb, 8427333, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto g
	}
	s = 0
	t = c
	u = 0
	goto d
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a4
	goto a
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a2&16 != 0 {
		goto K
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	W = a3
L:
	b = a1 + (W - l3)
	goto a
o:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if aZ&16 != 0 {
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = a0
N:
	b = aY + (V - l3)
	goto a
u:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aX + 8
	goto a
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aW + 4
	goto a
s:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aV + 8
	goto a
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aU + 8
	goto a
n:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aT + 4
	goto a
m:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aS + 4
	goto a
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if base.B2i32(L != 61)&base.B2i32(L != 33) == 0 {
		goto O
	}
	f = l0 + 80
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if aG == 0 {
		goto P
	}
	S = K
Q:
	aP = Fn27955(m, f)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = aP + aQ
	if S&255 != 13 {
		b = T
		goto a
	}
	U = Fn1723(m, l0, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto g
	}
	if U == -1 {
		I = -1
		J = c
		goto f
	}
	b = U + T
	goto a
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aD + 8
	goto a
k:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aC + 4
	goto a
i:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aB + 2
	goto a
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = aA + 1
	goto a
O:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	b = aE + aF
	goto a
P:
	aH = 9350794
	aI = m.G0
	e = aI - 32
	m.G0 = e
	x = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if x != 0 {
		goto R
	}
S:
	aK = Fn27947(m, f, base.I32_extend8_s(x))
	a = m.M
	n = aK
e:
	m.G0 = e + 32
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(n-f+f))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	S = aO
	goto Q
T:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	y = 9350795
	z = x
U:
	N = e + int32(uint32(z)>>3)&28
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(aL) | int64(O<<(uint(z)%32)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if P != 0 {
		y = y + O
		z = P
		goto U
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if Q == 0 {
		n = f
		goto e
	}
	A = f
	B = Q
V:
	aM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(B)>>3)&28)))
	if int32(uint32(aM)>>(uint(B)%32))&1 != 0 {
		n = A
		goto e
	}
	C = A + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if R != 0 {
		A = C
		B = R
		goto V
	}
	n = C
	goto e
R:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aJ != 0 {
		goto T
	}
	goto S
g:
	return 0
M:
	V = 0
	goto N
K:
	W = 0
	goto L
x:
	g = X
	goto y
z:
	if uint32(g) < 2 {
		d = -1
		goto b
	}
	D = 31
	o = Y
W:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(o+i))))
	if 0 <= aa {
		goto X
	}
	ab = o + 1
	if g != ab {
		D = aa&255 + D<<7 - 128
		o = ab
		goto W
	}
	d = -1
	goto b
X:
	ac = -1
	if D == ac {
		h = ac
		goto c
	}
	j = o
	goto A
B:
	au = k
	av = p
	goto I
C:
	l = 0
	q = p
	goto H
D:
	ag = E & 124
	ah = j + (ag-4)&252 + 5
	ai = 0
Y:
	aj = ai + 4
	if aj&255 != ag {
		ai = aj
		goto Y
	}
	F = *(*int32)(unsafe.Add(a, uint32(ah+i-4)))
	ak = 8
	al = int32(uint32((F^base.I32_rotr(F, int32(16)))&-16711936)>>(uint(ak)%32)) ^ base.I32_rotr(F, ak)
	if ae == 0 {
		at = al
		goto G
	}
	am = al
	an = ah
	goto E
J:
	ay = 0
	s = ay
	t = c
	u = ay
	goto d
}
func Fn1805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, ak, b, y, al, z, am, an, J, ao, ap, A, aq, ar, K, L int32
	var as, c, B, at, au, N, av, aw, i, O, P, ax, ay, az, aA, d int32
	var j, aB, aC, Q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, R int32
	var f, aO, aP, S, T, aQ, aR, C, D, aS, U, E, V, k, l, aT int32
	var W, aU, aV, X, F, Y, G, g, n, H, aW, aX, aY, aZ, Z, a0 int32
	var a1, a2, a3, a4, a5, o, a6, a7, a8, a9, h, aa, ba, bb, bc, bd int32
	var ab, ac, p, q, ad, ae, be, af, ag, bf, r, bg, bh, s, I, bi int32
	var ah, bj, t, ai, aj, u, v, w, x, bk int32
	_, _, _, _ = aG, aL, aQ, bc
	e = 0
	ak = m.G0
	b = ak - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 516
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-5) <= 4294967292 {
		goto o
	}
	z = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == 4 {
		goto p
	}
	J = 1
	ao = Fn9548(m, z, b+28, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		ai = z
		aj = J
		goto i
	}
q:
	A = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 6 {
		goto r
	}
	K = 2
	L = Fn9542(m, A, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if L != 0 {
		c = L
		goto j
	}
	u = A
	v = 4
	w = K
	x = 9
f:
	Fn9525(m, x, w, 0, v, u)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
o:
	Fn9524(m, 2, 4)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		u = e
		v = 0
		w = e
		x = 1
		goto f
	}
a:
	return
i:
	u = ai
	v = 0
	w = aj
	x = 9
	goto f
p:
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	goto q
j:
	if y == 2 {
		d = e
		goto d
	}
	B = l0 + 80
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at == 4 {
		goto s
	}
	N = 3
	av = Fn9548(m, B, b+24, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		ai = B
		aj = N
		goto i
	}
t:
	if y != 4 {
		d = e
		goto d
	}
	i = l0 + 96
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if O != 7 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	d = aA
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(j-512) < 12 {
		goto g
	}
	if j == 1024 {
		goto g
	}
	if uint32(j-256) < 22 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn8924(m, 0, 2, 8958707, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	c = ar
	goto j
s:
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	goto t
u:
	P = 4
	if O == P {
		goto v
	}
	ay = Fn9548(m, i, b+20, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		d = e
		goto d
	}
	u = i
	v = 8
	w = P
	x = 9
	goto f
v:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	d = e
	goto d
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aC {
	case 0:
		goto w
	case 1:
		f = 25535872
		goto c
	case 2:
		goto x
	default:
	case 4:
		goto y
	case 5:
		goto z
	}
	Fn9533(m, 1, 8470052, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a4 != 0 {
		goto b
	}
k:
	if d == 0 {
		goto A
	}
	o = Fn11250(m, d, 8537363, 5)
	a = m.M
	if o == 0 {
		goto B
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if a6 == 4 {
		goto C
	}
	a8 = Fn11633(m, o, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	h = a8
l:
	aa = 402653184
	if h&aa == aa {
		goto D
	}
	if h&268435456 != 0 {
		goto E
	}
	ab = 0
	ac = base.B2i32(h&134217728 == ab)
	if d == ab {
		t = ac
		goto e
	}
	p = ac
F:
	q = Fn11250(m, d, 8524245, 7)
	a = m.M
	if q == 0 {
		t = p
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ad == 10 {
		goto G
	}
	af = q
	ag = ad
H:
	if ag&255 != 7 {
		t = p
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	r = Fn11250(m, bf, 8472682, 7)
	a = m.M
	if r == 0 {
		t = p
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bg == 10 {
		goto I
	}
	s = r
J:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	if ah&65280 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bj + 1
	goto b
c:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if aO != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aP != 7 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T == 0 {
		goto K
	}
	C = T
L:
	D = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D+(aS|C)<<2)))
	if U == -1 {
		goto M
	}
	E = U + D
	V = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if V == c {
		G = E
		goto m
	}
	k = E
	l = V
N:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aT != C {
		goto h
	}
	if l == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aU {
		goto h
	}
	aV = Fn27942(m, l+16, c+16, W)
	a = m.M
	if aV == 0 {
		G = k
		goto m
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if X == -1 {
		goto O
	}
	F = X + D
	Y = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if Y != c {
		k = F
		l = Y
		goto N
	}
	G = F
m:
	g = G
n:
	if g == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H&255 == 7 {
		goto P
	}
	if H&65280 != 0 {
		goto Q
	}
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	Z = H
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1806(m, l1, a0, d, a1, 4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
y:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if aI == 1 {
		goto T
	}
U:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if aN != 0 {
		goto V
	}
	R = 25633704
W:
	f = R
	goto c
z:
	Q = 25535920
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if aD != 1 {
		f = Q
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+292))
	aG = Fn9854(m, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = Q
	goto c
x:
	f = 25535888
	goto c
w:
	f = 25535856
	goto c
T:
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+296))
	aL = Fn9854(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto U
V:
	R = 25535904
	goto W
K:
	aQ = Fn11765(m, c)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = aR
	goto L
M:
	g = 0
	goto n
O:
	g = 0
	goto n
P:
	aW = Fn11278(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	Z = 775
	goto S
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aY + 1
	goto R
e:
	if t == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = a5
	goto l
B:
	p = 1
	goto F
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	h = a7
	goto l
D:
	Fn9533(m, 4, 9106476, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 16
	bb = *(*int32)(unsafe.Add(a, _consts[13]))
	bc = Fn10001(m, bb, 0, 8880388, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
G:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	af = ae + 8
	ag = be
	goto H
I:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	s = bh + 8
	goto J
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var t, ax, b, I, Y, Z, i, aa, ab, ac, J, ay, f, j, ad, ae int32
	var af, az, x, aA, y, z, ag, A, d, u, K, aB, ah, aC, ai, aD int32
	var g, aE, aF, h, aj, L, N, O, ak, P, Q, k, R, B, S, aG int32
	var al, aH, am, aI, l, aJ, aK, e, C, an, ao, n, T, ap, aq, c int32
	var o, p, q, r, U, D, E, V, F, W, G, ar, aL, aM, aN, as int32
	var X, v, at, au, av, s, H, aO, aP, w, aw, aQ int32
	var aR, aS, aT int64
	_ = aA
	t = 0
	ax = m.G0
	b = ax - 2912
	m.G0 = b
	I = 360
	Y = base.I32_rem_s(l5, I)
	Z = base.I32_rem_s(l6, I)
	if Y == Z {
		d = t
		u = I
		goto d
	}
	if 360 < l5 {
		goto i
	}
	i = l5
j:
	aa = int32(uint32(i) >> 31)
	ab = 0
	if ab < i {
		goto k
	}
	ac = ab
l:
	J = 360
	ay = base.I32_div_u_s(ac-(i+aa), J)
	f = i + (aa+ay)*J
	if J < l6 {
		goto m
	}
	j = l6
n:
	if f < j {
		goto o
	}
	ad = f
p:
	ae = base.B2i32(j < f)
	af = 360
	az = base.I32_div_u_s(ad-(j+ae), af)
	x = j + (az+ae)*af
	aA = base.B2i32(f == x)
	if f == x {
		goto q
	}
	y = f
r:
	if f == x {
		goto s
	}
	z = x
t:
	if y <= z {
		d = y
		u = z
		goto d
	}
	ag = 1
	A = -1
	c = ag
	o = 0
	p = t
	q = t
	r = t
	U = y
	D = A
	E = A
	V = z
	F = A
	W = l8 & ag
	G = A
e:
	ar = l8 & 2
	if W != 0 {
		goto u
	}
	if ar != 0 {
		goto v
	}
	if 359 < V-U {
		w = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM == F {
		s = c
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN != E {
		s = c
		goto f
	}
	if c < 2 {
		goto g
	}
	if c&1 == 0 {
		goto w
	}
	X = c
x:
	if c == 2 {
		goto g
	}
	v = X<<3 + b | 4
	at = X + 2
y:
	au = v - 12
	aS = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(v-4))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(v-20)))
	*(*int64)(unsafe.Add(a, uint32(au))) = aT
	av = at - 2
	if 3 < av {
		v = v - 16
		at = av
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	s = c + 1
f:
	H = b + s<<3
	aO = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if aO == G {
		w = s
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(H-4)))
	if aP != D {
		w = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	w = s + 1
c:
	aw = b + w<<3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aw))) = l1
	Fn2127(m, l0, b, w+1, l7)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
b:
	m.G0 = b + 2912
	return
d:
	K = 2
	aB = base.I32_rem_u_s(d, int32(360))
	ah = aB << (uint(K) % 32)
	aC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	ai = 2048
	aD = base.I32_div_s(aC*l4, ai)
	g = aD + l2
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	aF = base.I32_div_s(aE*l3, ai)
	h = aF + l1
	aj = -1
	if l8&3 == 0 {
		goto z
	}
	L = aj
	N = aj
A:
	O = l8 & 1
	if d == u {
		goto B
	}
	ak = 2
	P = d<<(uint(ak)%32) + 4
	Q = d + 1
	k = K
	R = g
	B = h
	S = t
C:
	aG = base.I32_div_u_s(Q, int32(360))
	al = P - aG*1440
	aH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14])))
	am = 2048
	aI = base.I32_div_s(aH*l4, am)
	l = aI + l2
	aJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[15])))
	aK = base.I32_div_s(aJ*l3, am)
	e = aK + l1
	if O != 0 {
		n = k
		goto a
	}
	if l8&ak != 0 {
		goto D
	}
	if l == R {
		goto E
	}
	ao = b + k<<3
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ao))) = e
	n = k
a:
	T = 1
	ap = n + T
	aq = S + T
	if d-u+aq != 0 {
		P = P + 4
		Q = Q + T
		k = ap
		R = l
		B = e
		S = aq
		goto C
	}
	c = ap
	o = l
	p = e
	q = h
	r = g
	U = d
	D = l
	E = L
	V = u
	F = N
	W = O
	G = e
	goto e
i:
	i = Y
	goto j
k:
	ac = i
	goto l
m:
	j = Z
	goto n
o:
	ad = j
	goto p
q:
	y = 0
	goto r
s:
	z = 360
	goto t
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	L = g
	N = h
	goto A
B:
	c = K
	o = g
	p = h
	q = h
	r = g
	U = d
	D = g
	E = L
	V = u
	F = N
	W = O
	G = h
	goto e
D:
	Fn2119(m, l0, B, R, e, l, l7)
	a = m.M
	n = k
	goto a
E:
	C = k - 1
	an = d + S
	if base.B2i32(uint32(an-270) <= 4294967114)&base.B2i32(B < e) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+C<<3))) = e
	n = C
	goto a
F:
	if 178 < uint32(an-90) {
		n = C
		goto a
	}
	if B <= e {
		n = C
		goto a
	}
	goto G
u:
	if ar != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn2127(m, l0, b, 3, l7)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	goto b
H:
	if l8&4 != 0 {
		goto I
	}
J:
	Fn2119(m, l0, q, r, p, o, l7)
	a = m.M
	goto b
I:
	Fn2119(m, l0, l1, l2, p, o, l7)
	a = m.M
	Fn2119(m, l0, l1, l2, q, r, l7)
	a = m.M
	goto J
h:
	return
v:
	if l8&4 == 0 {
		goto b
	}
	Fn2119(m, l0, l1, l2, p, o, l7)
	a = m.M
	Fn2119(m, l0, l1, l2, q, r, l7)
	a = m.M
	goto b
w:
	as = b + c<<3
	aR = *(*int64)(unsafe.Add(a, uint32(as-8)))
	*(*int64)(unsafe.Add(a, uint32(as))) = aR
	X = c - 1
	goto x
}
func Fn2845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, au, i, av, R, aw, A, ax, ay, S, az, aA, B, aB, aC, T int32
	var U, aD, C, D, aE, aF, V, W, aG, E, s, aH, j, X, aI, F int32
	var aJ, v, w, Y, Z, aa, ab, h, aK, d, aL, ac, aM, aN, ad, aO int32
	var ae, af, aP, f, aQ, n, aR, ag, q, aS, aT, aU, aV, aW, k, x int32
	var aX, aY, aZ, t, a0, a1, y, a2, a3, ah, a4, ai, a5, aj, G, a6 int32
	var H, ak, a7, al, a8, a9, am, ba, b, bb, c, bc, o, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, p, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, an, I, bF, r, bG, bH int32
	var bI, bJ, J, bK, bL, bM, bN, z, ao, ap, e, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, aq, l, bW, u, bX, bY, bZ, ar, as, at, K, L, N int32
	var O, b0 int32
	var b1, b2, P, Q int64
	_, _, _, _ = bG, bI, bK, bM
	g = 0
	au = m.G0
	i = au - 16
	m.G0 = i
	Fn2371(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R-5) <= 4294967293 {
		goto n
	}
	A = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 4 {
		goto o
	}
	S = 1
	az = Fn9548(m, A, i+12, S)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto g
	}
	K = A
	L = g
	N = S
	O = 9
h:
	Fn9525(m, O, N, 0, L, K)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
f:
	m.G0 = i + 16
	return
a:
	return
n:
	Fn9524(m, 3, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = g
	L = g
	N = g
	O = 1
	goto h
g:
	B = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto p
	}
	T = 2
	U = Fn9542(m, B, T)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if U == 0 {
		as = B
		at = T
		goto i
	}
	C = U
q:
	D = l0 + 80
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aE == 6 {
		goto r
	}
	V = 3
	W = Fn9542(m, D, V)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if W == 0 {
		as = D
		at = V
		goto i
	}
	E = W
s:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, s-16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if j == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 2 <= uint32(F) {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 0 <= v {
		goto v
	}
w:
	Y = 15
	*(*int32)(unsafe.Add(a, uint32(s-12))) = Y
	ap = Y
x:
	*(*int32)(unsafe.Add(a, _consts[16])) = ap
	e = *(*int32)(unsafe.Add(a, uint32(s-12)))
	if uint32(e) <= 31 {
		goto y
	}
	if uint32(e+128) <= 8 {
		goto z
	}
	if uint32(e-65536) <= 34 {
		goto A
	}
	if uint32(e-65792) <= 32 {
		goto B
	}
	if uint32(e-66048) <= 13 {
		goto C
	}
	if uint32(e-66304) <= 21 {
		goto D
	}
	if uint32(e-66560) <= 8 {
		goto E
	}
	if e&-2 == 66816 {
		goto F
	}
	aq = 9005711
G:
	l = aq
b:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	Fn8924(m, 0, 2, 8579862, i)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
o:
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ay
	goto g
i:
	K = as
	L = 4
	N = at
	O = 9
	goto h
p:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aC
	goto q
r:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aF
	goto s
t:
	X = 0
	Fn11869(m, X, 8604678, X)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
u:
	Fn9533(m, 1, 9078193, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto f
H:
	if R == 3 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if bX != 0 {
		goto I
	}
	Fn11797(m, u+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
j:
	if z != 0 {
		goto J
	}
	ar = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	goto f
L:
	Z = 16
	aa = C + Z
	ab = E + Z
	h = s - 12
	aK = m.G0
	d = aK - 160
	m.G0 = d
	if base.B2i32(-2 < w)&base.B2i32(-1 <= v) == 0 {
		goto M
	}
	if v < 0 {
		goto N
	}
	ac = v
O:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aa
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b1
	Fn26649(m, d+96, d+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if w < 0 {
		goto P
	}
	ad = w
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ab
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b2
	Fn26649(m, d+24, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ae = d + 96
	af = d + 24
	aP = m.G0
	f = aP - 192
	m.G0 = f
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ <= 0 {
		goto R
	}
S:
	x = 0
k:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aX {
		J = g
		goto l
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aY&7 == 0 {
		goto T
	}
	aZ = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+132)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 24307284
	t = Fn25030(m, j, F, ae, f+128, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 24307284
	y = Fn25030(m, j, F, af, f - -64, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < a3 {
		r = g
		goto e
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f)+132)))
	if ah&1 != 0 {
		goto U
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if ai&1 != 0 {
		r = g
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aj = base.I32_extend16_s(ah)
	if aj < 0 {
		goto V
	}
	G = aj >> 5
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	H = base.I32_extend16_s(ai)
	if H < 0 {
		goto X
	}
	ak = H >> 5
Y:
	if G != ak {
		r = g
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if H&2 != 0 {
		goto Z
	}
	al = a7
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if a9&2 != 0 {
		goto ab
	}
	am = a8
ac:
	ba = Fn27942(m, am, al, G<<1)
	a = m.M
	if base.B2i32(ba == 0) == 0 {
		r = g
		goto e
	}
ad:
	b = f + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn25039(m, ae, b, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = f + 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	Fn25039(m, af, c, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd&be != 0 {
		p = o
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bf&bg != 0 {
		p = o
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh&bi != 0 {
		p = o
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bj&bk != 0 {
		p = o
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bl&bm != 0 {
		p = o
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bn&bo != 0 {
		p = o
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = base.B2i32(bp&bq != 0)
d:
	if p != 0 {
		I = o
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if br|(bs|(bt|(bu|(bv|(bw|bx))))) == 0 {
		I = 2
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if by|(bz|(bA|(bB|(bC|(bD|bE))))) == 0 {
		goto ae
	}
	an = 6
af:
	I = an
m:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	r = I & bF
e:
	bG = Fn26647(m, y)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn26647(m, t)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	J = r
l:
	m.G0 = f + 192
	bK = Fn26647(m, d+24)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26647(m, d+96)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	z = J
ag:
	m.G0 = d + 160
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao <= 0 {
		goto H
	}
	ap = ao
	goto x
v:
	w = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 0 <= w {
		goto L
	}
	goto w
M:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	z = 0
	goto ag
N:
	aL = Fn27955(m, aa)
	a = m.M
	ac = aL
	goto O
P:
	aN = Fn27955(m, ab)
	a = m.M
	ad = aN
	goto Q
R:
	if j == 0 {
		goto ah
	}
	n = 3
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aR != 944111087 {
		k = n
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ag == 0 {
		x = j
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if q == 0 {
		k = n
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if aS != 944111087 {
		k = n
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aT != 2 {
		k = n
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if aU != 0 {
		k = n
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if aV != 0 {
		k = n
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	if aW == 0 {
		x = j
		goto k
	}
	k = n
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	goto S
ah:
	k = 1
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(h))) = 27
	J = g
	goto l
U:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if a4&1 != 0 {
		goto ad
	}
	r = g
	goto e
V:
	G = a5
	goto W
X:
	ak = a6
	goto Y
Z:
	al = y + 6
	goto aa
ab:
	am = t + 6
	goto ac
ae:
	an = 2
	goto af
y:
	bO = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[17])))
	l = bO
	goto b
z:
	bP = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[18])))
	l = bP
	goto b
A:
	bQ = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[19])))
	l = bQ
	goto b
B:
	bR = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[20])))
	l = bR
	goto b
C:
	bS = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[21])))
	l = bS
	goto b
D:
	bT = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[22])))
	l = bT
	goto b
E:
	bU = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[23])))
	l = bU
	goto b
F:
	bV = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[24])))
	aq = bV
	goto G
I:
	Fn9634(m, u, z)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto j
J:
	ar = 3
	goto K
}
func Fn3550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, j, E, F, o, k, p, h, g, q, G, b, H, I, J, r int32
	var K, L, s, d, t, N, u, O, l, n, P, v, Q, w, R, x int32
	var i, S, c, T, U, V, y, W, X, z, e, Y, Z, A, aa, B int32
	var C, ab, D int32
	var ac, ad int64
	if uint32(l0) < uint32(l1) {
		goto h
	}
i:
	p = l0 + 8
	if uint32(p) < uint32(l2) {
		goto j
	}
k:
	return
h:
	f = l1
l:
	j = f - 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(E) <= uint32(F) {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ad
	*(*int64)(unsafe.Add(a, uint32(j))) = ac
	if uint32(f) < uint32(l1) {
		goto n
	}
	o = j
o:
	k = o
p:
	if uint32(l0) < uint32(k) {
		f = k
		goto l
	}
	goto i
m:
	k = j
	goto p
n:
	o = f + 8
	goto o
j:
	h = p
q:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	if g == 2097151 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if q != 0 {
		goto r
	}
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114110 < uint32(b) {
		d = 21196560
		goto a
	}
	if uint32(b) <= 210041 {
		goto t
	}
	if uint32(b) < 917505 {
		goto c
	}
	if uint32(b) <= 983040 {
		goto u
	}
	if uint32(b) < 1048573 {
		goto c
	}
	s = 21196784
	if uint32(b) < 1048577 {
		d = s
		goto a
	}
	if uint32(b) < 1114109 {
		goto c
	}
	if b != 1114110 {
		d = s
		goto a
	}
c:
	d = 21196560
a:
	t = 0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	u = 3
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(u)%32))+uint32(_consts[27]))))
	l = O << (uint(u) % 32)
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	if uint32(g) < uint32(n) {
		i = t
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[29]))))
	if uint32(n+P) <= uint32(g) {
		i = t
		goto f
	}
	v = 3
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[30]))))
	w = (g-n)<<(uint(v)%32) + Q<<(uint(v)%32)
	R = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	if R != 0 {
		goto v
	}
	x = 0
w:
	i = x
f:
	if i != 0 {
		goto x
	}
	if 20 < uint32(g-4449) {
		goto g
	}
	if 18 < uint32(b-4352) {
		goto g
	}
	B = (g+b*21)*28 - 2639516
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(h))) = 2097151
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(h+4))) = uint8(ab)
e:
	D = h + 8
	if uint32(D) < uint32(l2) {
		h = D
		goto q
	}
	goto k
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if uint32(G) <= uint32(q) {
		goto e
	}
	goto s
t:
	if uint32(b) <= 83526 {
		goto A
	}
	if uint32(b) < 90368 {
		goto c
	}
	if uint32(b) <= 101874 {
		goto B
	}
	if uint32(b) < 110576 {
		goto c
	}
	r = 2
	K = *(*int32)(unsafe.Add(a, uint32(b<<(uint(r)%32))+uint32(_consts[32])))
	d = K<<(uint(r)%32) + 21196560
	goto a
A:
	if uint32(b) <= 57344 {
		goto C
	}
	if uint32(b) < 63743 {
		goto c
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[26]))))
	d = I<<2 + 21196560
	goto a
C:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[25]))))
	d = H<<2 + 21196560
	goto a
B:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[33]))))
	d = J<<2 + 21196560
	goto a
u:
	if uint32(b) <= 917999 {
		goto D
	}
	if b != 983040 {
		goto c
	}
	d = 21196784
	goto a
D:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[34]))))
	d = L<<2 + 21196560
	goto a
v:
	x = w + 21907360
	goto w
x:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if S != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1114110 < uint32(c) {
		e = 21196560
		goto b
	}
	if uint32(c) <= 210041 {
		goto E
	}
	if uint32(c) < 917505 {
		goto d
	}
	if uint32(c) <= 983040 {
		goto F
	}
	if uint32(c) < 1048573 {
		goto d
	}
	z = 21196784
	if uint32(c) < 1048577 {
		e = z
		goto b
	}
	if uint32(c) < 1114109 {
		goto d
	}
	if c != 1114110 {
		e = z
		goto b
	}
d:
	e = 21196560
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y<<3)+uint32(_consts[35]))))
	C = Z
	goto z
E:
	if uint32(c) <= 83526 {
		goto G
	}
	if uint32(c) < 90368 {
		goto d
	}
	if uint32(c) <= 101874 {
		goto H
	}
	if uint32(c) < 110576 {
		goto d
	}
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(c<<(uint(y)%32))+uint32(_consts[32])))
	e = W<<(uint(y)%32) + 21196560
	goto b
G:
	if uint32(c) <= 57344 {
		goto I
	}
	if uint32(c) < 63743 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[26]))))
	e = U<<2 + 21196560
	goto b
I:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[25]))))
	e = T<<2 + 21196560
	goto b
H:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[33]))))
	e = V<<2 + 21196560
	goto b
F:
	if uint32(c) <= 917999 {
		goto J
	}
	if c != 983040 {
		goto d
	}
	e = 21196784
	goto b
J:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[34]))))
	e = X<<2 + 21196560
	goto b
g:
	A = b - 44032
	if 11171 < uint32(A) {
		goto e
	}
	aa = base.I32_rem_u_s(A&65535, int32(28))
	if 26 < uint32(g-4520) {
		goto e
	}
	if aa != 0 {
		goto e
	}
	B = g + b - 4519
	goto y
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, bg, b, an, ao, ap, aq, I, ar, J, K, as, at, au, av, aw int32
	var L, ax, ay, j, bh, p, bi, bj, az, aA, B, aB, N, bk, q, bl int32
	var aC, bm, O, bn, bo, r, c, s, k, aD, aE, aF, bp, l, aG, P int32
	var t, f, Q, R, bq, S, br, T, bs, aH, aI, bt, C, U, aJ, aK int32
	var V, bu, g, bv, aL, W, u, h, X, Y, bw, Z, bx, aa, by, aM int32
	var aN, bz, D, ab, aO, aP, ac, bA, aQ, ad, v, i, ae, af, bB, ag int32
	var bC, ah, bD, aR, aS, bE, E, ai, aT, aU, aj, bF, aV, aW, aX, aY int32
	var F, ak, bG, w, bH, aZ, bI, al, bJ, bK, x, y, bL, a0, am, a1 int32
	var bM, a2, bN, bO, bP, bQ, a3, bR, bS, a4, bT, d, n, z, a5, a6 int32
	var bU, bV, bW, bX, G, bY, bZ, b0, b1, a7, b2, b3, b4, b5, b6, o int32
	var b7, b8, b9, ca, cb, cc, cd, ce, a8, cf, cg, ch, ci, cj, ck, cl int32
	var a9, cm, ba, cn, bb, bc, co, bd, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, be, bf, H, cD, cE, A int32
	_, _ = bZ, b8
	e = 0
	bg = m.G0
	b = bg - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l2 == e {
		A = e
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if an == 0 {
		A = e
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	I = ap
	ar = an
	J = l2
q:
	if aq != 0 {
		goto r
	}
	L = I
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ax != 0 {
		I = L
		ar = ax
		J = J + 1
		goto q
	}
	ay = L << 1
	j = Fn9498(m, ay, 4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if j == 0 {
		A = e
		goto b
	}
	p = Fn9498(m, ay, 4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if p == 0 {
		goto t
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = b + 24
	if l2 != 0 {
		N = l2
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB != 0 {
		N = aB
		goto k
	}
	r = 0
g:
	if r != 0 {
		goto u
	}
	y = az
v:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bL&1 != 0 {
		goto w
	}
	a0 = 25633796
x:
	am = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 0
	if base.B2i32(a1 <= am)&base.B2i32(uint32(y) <= uint32(am<<1)) == a1 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch a2 {
	case 0:
		d = 22736532
		goto h
	case 1:
		goto z
	default:
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	a3 = Fn3636(m, j, p, y, bP, a2, bQ, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if a3 != 0 {
		d = a3
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bS == 1 {
		goto A
	}
B:
	d = 22736532
h:
	if y == 0 {
		H = d
		goto i
	}
	n = j
	z = p
	a5 = 0
C:
	if d == 22736532 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a6 == 22736532 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	bW = *(*int32)(unsafe.Add(a, _consts[38]))
	bX = *(*int32)(unsafe.Add(a, _consts[39]))
	G = Fn3931(m, bU, bV, d, a6, bW, bX, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 25538248
	b0 = *(*int32)(unsafe.Add(a, _consts[40]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[40])) = b0 + b1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	a7 = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(n+a7)))
	b3 = *(*int32)(unsafe.Add(a, uint32(z+a7)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b5 = *(*int32)(unsafe.Add(a, _consts[38]))
	b6 = *(*int32)(unsafe.Add(a, _consts[39]))
	o = Fn3931(m, b2, b3, d, b4, b5, b6, b+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 25538248
	b9 = *(*int32)(unsafe.Add(a, _consts[40]))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[40])) = b9 + ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = Fn9495(m, o+16, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a8 = G + 16
	cf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cg = *(*int32)(unsafe.Add(a, _consts[41]))
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ce, a8, b+28, cf, b+20)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto D
	}
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if a9&64 != 0 {
		goto m
	}
	if a9&128 != 0 {
		goto F
	}
	Fn9438(m, G)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
m:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ba&64 != 0 {
		goto c
	}
	if ba&128 != 0 {
		goto G
	}
	Fn9438(m, o)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
c:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[3]))
	if cC == 0 {
		goto H
	}
	H = 0
i:
	Fn9438(m, j)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn9438(m, p)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	A = H
b:
	m.G0 = b + 32
	return A
r:
	K = ao + ap
	as = I
	at = aq
I:
	au = 255
	av = as + base.B2i32(ar&au == at&au)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aw != 0 {
		K = K + 1
		as = av
		at = aw
		goto I
	}
	L = av
	goto s
a:
	return 0
t:
	Fn9438(m, j)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = e
	goto b
k:
	bk = Fn27962(m, N, aA)
	a = m.M
	q = bk + N
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bl == 0 {
		goto J
	}
	bm = Fn27950(m, q, aA)
	a = m.M
	O = bm + q
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bn != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	r = q
	goto g
J:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	r = aC
	goto g
K:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
	r = q
	goto g
u:
	c = r
	s = p
	k = j
	aD = az
L:
	aE = 61
	aF = Fn27947(m, c, aE)
	a = m.M
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bp == aE {
		goto M
	}
	l = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l != 0 {
		goto O
	}
	aQ = Fn27955(m, c)
	a = m.M
	if aQ != 0 {
		goto P
	}
	aj = c
Q:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 9355702
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = aj - c
	aV = 0
R:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = aV
	aW = 8
	aX = aD + 2
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = b + 24
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if ak != 0 {
		goto S
	}
	x = 0
j:
	if x != 0 {
		c = x
		s = s + aW
		k = k + aW
		aD = aX
		goto L
	}
	y = aX
	goto v
M:
	l = aF
	goto N
O:
	aG = l - c
	if aG != 0 {
		goto T
	}
	V = c
U:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = V - c
	g = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(k+4))) = g
	aL = Fn27955(m, g)
	a = m.M
	if aL != 0 {
		goto V
	}
	ac = g
W:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bA)
	aV = ac - g
	goto R
T:
	P = aG
	t = c
	f = c
X:
	Q = P - 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R == 43 {
		goto Y
	}
	if uint32(Q) < 2 {
		goto d
	}
	if R != 37 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	br = Fn27805(m, S)
	a = m.M
	if br == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bs = Fn27805(m, T)
	a = m.M
	if bs == 0 {
		goto d
	}
	aH = 6
	aI = 9
	bt = int32(uint32(T)>>(uint(aH)%32))*aI + (T&15 | (int32(uint32(S)>>(uint(aH)%32))*aI+S)<<4)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bt)
	C = P - 3
	U = f + 2
n:
	aJ = 1
	aK = t + aJ
	if C != 0 {
		P = C
		t = aK
		f = U + aJ
		goto X
	}
	V = aK
	goto U
Y:
	bq = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bq)
	C = Q
	U = f
	goto n
d:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(R)
	C = Q
	U = f
	goto n
V:
	W = aL
	u = g
	h = g
Z:
	X = W - 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y == 43 {
		goto aa
	}
	if uint32(X) < 2 {
		goto e
	}
	if Y != 37 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	bx = Fn27805(m, Z)
	a = m.M
	if bx == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	by = Fn27805(m, aa)
	a = m.M
	if by == 0 {
		goto e
	}
	aM = 6
	aN = 9
	bz = int32(uint32(aa)>>(uint(aM)%32))*aN + (aa&15 | (int32(uint32(Z)>>(uint(aM)%32))*aN+Z)<<4)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bz)
	D = W - 3
	ab = h + 2
o:
	aO = 1
	aP = u + aO
	if D != 0 {
		W = D
		u = aP
		h = ab + aO
		goto Z
	}
	ac = aP
	goto W
aa:
	bw = 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bw)
	D = X
	ab = h
	goto o
e:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(Y)
	D = X
	ab = h
	goto o
P:
	ad = aQ
	v = c
	i = c
ab:
	ae = ad - 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 43 {
		goto ac
	}
	if uint32(ae) < 2 {
		goto f
	}
	if af != 37 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bC = Fn27805(m, ag)
	a = m.M
	if bC == 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bD = Fn27805(m, ah)
	a = m.M
	if bD == 0 {
		goto f
	}
	aR = 6
	aS = 9
	bE = int32(uint32(ah)>>(uint(aR)%32))*aS + (ah&15 | (int32(uint32(ag)>>(uint(aR)%32))*aS+ag)<<4)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bE)
	E = ad - 3
	ai = i + 2
p:
	aT = 1
	aU = v + aT
	if E != 0 {
		ad = E
		v = aU
		i = ai + aT
		goto ab
	}
	aj = aU
	goto Q
ac:
	bB = 32
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bB)
	E = ae
	ai = i
	goto p
f:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(af)
	E = ae
	ai = i
	goto p
S:
	bG = Fn27962(m, ak, aY)
	a = m.M
	w = bG + ak
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bH == 0 {
		goto ad
	}
	bI = Fn27950(m, w, aY)
	a = m.M
	al = bI + w
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bJ != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	x = w
	goto j
ad:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	x = aZ
	goto j
ae:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	x = w
	goto j
w:
	a0 = 25634696
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	Fn8924(m, 0, 2, 9219090, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	H = e
	goto i
z:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	d = bO
	goto h
A:
	a4 = 0
	Fn8924(m, a4, 2, 8762082, a4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto B
l:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = 4
	co = *(*int32)(unsafe.Add(a, uint32(n+bc)))
	bd = z + bc
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	cq = Fn9495(m, co, cp)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cq
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(bd)))
	cu = *(*int32)(unsafe.Add(a, _consts[41]))
	cv = m.T0[cu].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, cs, bb, b+28, ct, b+20)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9059(m, bb, cx, cy, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
D:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9059(m, a8, cj, ck, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto E
F:
	Fn27978(m, G)
	a = m.M
	goto m
G:
	Fn27978(m, o)
	a = m.M
	goto c
H:
	be = 8
	bf = a5 + 2
	if uint32(y) <= uint32(bf) {
		H = d
		goto i
	}
	n = n + be
	z = z + be
	a5 = bf
	goto C
}
func Fn3718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, w, i, q, b, c, f, n, s, P, Q, t, x, y, z, u int32
	var R, o, p, A, B, C, D, g, E, F, G, H, I, J, K, L int32
	var v, N, O, j, l, d, e, k, h int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = r + w
	if w == 0 {
		goto i
	}
	q = l2 + l3<<2
	b = l2
	c = r
j:
	f = c + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch n - 14 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 13:
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = base.I32_extend8_s(n)
	if p != 92 {
		goto e
	}
	if o != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 165
	l = f
d:
	d = b + 4
	e = l
a:
	if uint32(i) <= uint32(e) {
		k = d
		h = e
		goto b
	}
	if uint32(d) < uint32(q) {
		b = d
		c = e
		goto j
	}
	k = d
	h = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - h
	return (k - l2) >> 2
i:
	k = l2
	h = r
	goto b
f:
	d = b + 8
	e = c + 2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	l = f
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = b
	e = f
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	d = b
	e = f
	goto a
m:
	if i-f <= 1 {
		goto n
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch Q - 36 {
	case 0:
		goto o
	default:
		goto g
	case 4:
		goto p
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	s = b + 4
	if uint32(i) <= uint32(f) {
		d = s
		e = f
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch P - 36 {
	case 0, 4:
	default:
		d = s
		e = f
		goto a
	}
	d = s
	e = c + 2
	goto a
p:
	u = c + 3
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch R - 66 {
	case 0, 6:
		goto q
	default:
	case 7:
		goto r
	case 8:
		goto s
	}
	if q-b < 5 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 176093659135
	goto f
o:
	t = c + 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if x&253 == 64 {
		goto u
	}
	if x == 40 {
		goto v
	}
	if q-b < 5 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 158913789951
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	e = t
	goto a
v:
	if t == i {
		goto x
	}
	y = c + 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if z&253 == 64 {
		goto y
	}
	if z == 68 {
		goto z
	}
	if q-b < 9 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 40
	*(*int64)(unsafe.Add(a, uint32(b))) = 158913789951
	d = b + 12
	e = t
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	k = b + 4
	h = i
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	e = y
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	d = b
	e = y
	goto a
A:
	k = b
	h = c
	goto b
w:
	k = b
	h = c
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	d = b
	e = u
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = b
	e = u
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = b
	e = u
	goto a
t:
	k = b
	h = c
	goto b
e:
	if p != 126 {
		goto B
	}
	if o == 1 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 8254
		l = f
		goto d
	}
B:
	A = (p - 33) & 255
	if 62 < uint32(A) {
		goto C
	}
	if o == 2 {
		*(*int32)(unsafe.Add(a, uint32(b))) = n + 65344
		l = f
		goto d
	}
C:
	if 118 < uint32(A) {
		goto h
	}
	if uint32(o) < 3 {
		goto h
	}
	if f == i {
		goto D
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 93 < uint32((B-33)&255) {
		j = -1
		goto c
	}
	C = n*94 + B
	D = C - 3135
	g = C - 3102
	if o == 3 {
		goto E
	}
	if uint32(g) <= 7243 {
		goto F
	}
G:
	j = -1
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = c + 2
	goto d
h:
	if 0 <= p {
		goto H
	}
	if 62 < uint32((p+95)&255) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 65216
	l = f
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	k = b + 4
	h = i
	goto b
E:
	if uint32(g-1161) <= 93 {
		goto I
	}
	if uint32(g) <= 7840 {
		goto J
	}
	if uint32(g-8305) <= 375 {
		goto K
	}
	if uint32(g-10749) <= 387 {
		goto L
	}
	if uint32(g-8869) < 1880 {
		goto M
	}
	v = 0
N:
	if v != 0 {
		goto O
	}
	N = -1
P:
	j = N
	goto c
I:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[42]))))
	if E != 0 {
		goto Q
	}
	F = -1
R:
	j = F
	goto c
Q:
	F = E
	goto R
J:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[43]))))
	if G != 0 {
		goto S
	}
	H = -1
T:
	j = H
	goto c
S:
	H = G
	goto T
K:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[44]))))
	if I != 0 {
		goto U
	}
	J = -1
V:
	j = J
	goto c
U:
	J = I
	goto V
L:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[45]))))
	if K != 0 {
		goto W
	}
	L = -1
X:
	j = L
	goto c
W:
	L = K
	goto X
M:
	v = g + 48475
	goto N
O:
	N = v
	goto P
F:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[46]))))
	if O != 0 {
		j = O
		goto c
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	l = f
	goto d
}
func Fn3801(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, q, r, s, g, h, t, u, i, j, k, v, w, a, d, x int32
	var l, y, z, A, B, C, D, E, F, n, G, H, I, J, K, L int32
	var N, O, f, P, o, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, e, p, ai int32
	b = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < b {
		goto k
	}
	if uint32(l0) <= 1105 {
		goto l
	}
	if uint32(l0+-8192) <= 1602 {
		goto m
	}
	if uint32(l0-12288) <= 981 {
		goto n
	}
	if uint32(l0-19968) <= 20903 {
		goto o
	}
	if 254 < uint32(l0-65280) {
		goto p
	}
	i = l0 & 255
	if i == 4 {
		goto q
	}
	if i == 94 {
		goto r
	}
	if uint32(l0-65281) <= 92 {
		goto s
	}
	if l0&65534 != 65504 {
		goto t
	}
	v = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[48]))))
	a = v
a:
	if a&32768 != 0 {
		goto u
	}
	d = a
v:
	if 0 < d {
		goto w
	}
	if l0 != 0 {
		goto d
	}
	f = 0
x:
	P = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+29)))
	if P != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(c, uint32(l1)+28)) = 0
	if f == 126 {
		goto A
	}
g:
	ac = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	c = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if 0 <= ae {
		goto e
	}
h:
	e = -1
c:
	p = e
B:
	ai = m.G0
	m.G0 = ai + 32
	return p
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l0&2046 == 714 {
		a = b
		goto a
	}
	if l0 <= 592 {
		goto C
	}
	switch l0 - 593 {
	case 0, 16:
		a = b
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto f
	default:
	}
	if l0 == 729 {
		a = b
		goto a
	}
f:
	s = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[47]))))
	a = s
	goto a
C:
	switch l0 - 324 {
	case 0, 4:
		a = b
		goto a
	case 1, 2, 3:
		goto f
	default:
	}
	if l0 != 183 {
		goto f
	}
	a = b
	goto a
i:
	if uint32(l0-9552) < 36 {
		a = b
		goto a
	}
	if l0 == 8895 {
		a = b
		goto a
	}
	if l0 == 9737 {
		a = b
		goto a
	}
	if uint32(l0-9601) < 15 {
		a = b
		goto a
	}
	if g == 9660 {
		a = b
		goto a
	}
	if uint32(l0-9698) < 4 {
		a = b
		goto a
	}
	if uint32(l0-9619) < 3 {
		a = b
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[49]))))
	a = w
	goto a
j:
	if l0 == 8786 {
		a = b
		goto a
	}
	if l0 == 8853 {
		a = b
		goto a
	}
	goto i
m:
	if l0 == 8213 {
		goto D
	}
	g = l0 & 10238
	if g == 8806 {
		a = b
		goto a
	}
	if l0 == 8481 {
		a = b
		goto a
	}
	if l0 == 8457 {
		a = b
		goto a
	}
	if l0 == 8453 {
		a = b
		goto a
	}
	if l0&10223 == 8229 {
		a = b
		goto a
	}
	if l0 == 8214 {
		a = b
		goto a
	}
	if l0 == 8211 {
		a = b
		goto a
	}
	if l0&10235 == 8208 {
		a = b
		goto a
	}
	if uint32(l0-8560) < 10 {
		a = b
		goto a
	}
	if l0 <= 8724 {
		goto E
	}
	h = l0 - 8725
	if 14 < uint32(h) {
		goto j
	}
	if int32(1)<<(uint(h)%32)&17409 == 0 {
		goto j
	}
	a = b
	goto a
D:
	a = 41386
	goto a
E:
	if 4 <= uint32(l0-8598) {
		goto i
	}
	a = b
	goto a
n:
	if l0 == 12539 {
		goto F
	}
	if 13055 < uint32(l0) {
		a = b
		goto a
	}
	if l0 == 12963 {
		a = b
		goto a
	}
	if l0 == 12849 {
		a = b
		goto a
	}
	if l0 == 12306 {
		a = b
		goto a
	}
	if l0&13310 == 12294 {
		a = b
		goto a
	}
	if uint32(l0-12312) < 41 {
		a = b
		goto a
	}
	if uint32(l0-12443) < 4 {
		a = b
		goto a
	}
	if uint32(l0-12540) < 3 {
		a = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[50]))))
	a = t
	goto a
F:
	a = 41380
	goto a
o:
	u = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[51]))))
	a = u
	goto a
p:
	a = b
	goto a
q:
	a = 41447
	goto a
r:
	a = 41387
	goto a
s:
	a = l0 - 23392
	goto a
t:
	if l0 == 65507 {
		goto G
	}
	j = 0
H:
	if l0 == 65509 {
		goto I
	}
	k = j
J:
	a = k
	goto a
G:
	j = 41982
	goto H
I:
	k = 41892
	goto J
e:
	p = 0
	goto B
d:
	ag = Fn3927(m, l0, l1)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if 0 <= ag {
		goto e
	}
	goto h
u:
	d = a - 32896
	goto v
w:
	if 32896 < uint32(d) {
		goto d
	}
	if uint32(d-128) < 8353 {
		goto d
	}
	if uint32(d) <= 127 {
		f = d
		goto x
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+29)))
	if x<<8 != 512 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(c, uint32(l1)+28)) = 512
	n = -1
	G = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8)&127, G)
	c = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I < 0 {
		e = n
		goto c
	}
	K = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, d&127, K)
	c = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N < 0 {
		e = n
		goto c
	}
	goto e
K:
	l = -1
	y = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 126, y)
	c = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A < 0 {
		e = l
		goto c
	}
	C = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 123, C)
	c = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E < 0 {
		e = l
		goto c
	}
	goto L
b:
	return 0
y:
	o = -1
	Q = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, 126, Q)
	c = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S < 0 {
		e = o
		goto c
	}
	U = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, 125, U)
	c = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W < 0 {
		e = o
		goto c
	}
	goto z
A:
	Y = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, 126, Y)
	c = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa < 0 {
		goto h
	}
	goto g
	goto g
}
func Fn3881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aX, Y, Z, h, p, aa, P, ab, q, Q, ac, aY, aZ, ad, a0, a1 int32
	var ae, af, ag, ah, u, ai, F, v, j, G, aj, ak, al, i, r, am int32
	var R, an, w, S, ao, a2, a3, ap, a4, aq, ar, as, at, x, au, H int32
	var y, k, I, av, J, s, f, T, aw, ax, z, ay, az, aA, U, aB int32
	var A, V, aC, a5, a6, aD, a7, aE, aF, aG, aH, B, aI, K, C, l int32
	var L, aJ, aK, g, n, aL, aM, aN, W, aO, t, X, aP, a8, a9, aQ int32
	var ba, bb, aR, aS, aT, aU, D, aV, N, E, o, O, aW, b, c, d int32
	var e int32
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch aX - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(s) < 4 {
		goto f
	}
	f = J + 4
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = 8
	ax = int32(uint32((T^base.I32_rotr(T, int32(16)))&-16711936)>>(uint(aw)%32)) ^ base.I32_rotr(T, aw)
	if ax != 65279 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	aK = s - 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	g = f
	n = aK
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	aL = 0
	aM = base.B2i32(l3 != aL)
	aN = n & -4
	W = g + aN
	if l3 == aL {
		goto k
	}
	if aN == 0 {
		E = g
		o = l2
		O = aM
		goto b
	}
	aO = l2 + l3<<2
	t = g
	X = l2
l:
	aP = -1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aQ = a8<<16 | a9<<24
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	aR = aQ | (ba | bb<<8)
	if 4294965248 <= uint32(aR-57344) {
		goto m
	}
	aS = aR
n:
	if 1114112 <= uint32(aQ) {
		goto o
	}
	aT = aS
p:
	*(*int32)(unsafe.Add(a, uint32(X))) = aT
	aU = 4
	D = X + aU
	aV = base.B2i32(uint32(D) < uint32(aO))
	N = t + aU
	if uint32(W) <= uint32(N) {
		E = N
		o = D
		O = aV
		goto b
	}
	if uint32(D) < uint32(aO) {
		t = N
		X = D
		goto l
	}
	E = N
	o = D
	O = aV
b:
	if E != W {
		b = E
		c = o
		d = g
		e = n
		goto a
	}
	aW = 0
	if O&base.B2i32(n&3 != aW) == aW {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	b = g + n
	c = o + 4
	d = g
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + e - b
	return (c - l2) >> 2
h:
	ak = 0
	al = base.B2i32(l3 != ak)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = r & -4
	R = i + am
	if l3 == ak {
		goto r
	}
	if am == 0 {
		y = i
		k = l2
		I = al
		goto c
	}
	an = l2 + l3<<2
	w = i
	S = l2
s:
	ao = -1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	ap = a2<<24 | a3<<16
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aq = ap | a4
	if 4294965248 <= uint32(aq-57344) {
		goto t
	}
	ar = aq
u:
	if 1114112 <= uint32(ap) {
		goto v
	}
	as = ar
w:
	*(*int32)(unsafe.Add(a, uint32(S))) = as
	at = 4
	x = S + at
	au = base.B2i32(uint32(x) < uint32(an))
	H = w + at
	if uint32(R) <= uint32(H) {
		y = H
		k = x
		I = au
		goto c
	}
	if uint32(x) < uint32(an) {
		w = H
		S = x
		goto s
	}
	y = H
	k = x
	I = au
c:
	if y != R {
		b = y
		c = k
		d = i
		e = r
		goto a
	}
	av = 0
	if I&base.B2i32(r&3 != av) == av {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	b = i + r
	c = k + 4
	d = i
	e = r
	goto a
g:
	Y = 0
	Z = base.B2i32(l3 != Y)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = p & -4
	P = h + aa
	if l3 == Y {
		goto y
	}
	if aa == 0 {
		v = h
		j = l2
		G = Z
		goto d
	}
	ab = l2 + l3<<2
	q = h
	Q = l2
z:
	ac = -1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ad = aY<<16 | aZ<<24
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	ae = ad | (a0 | a1<<8)
	if 4294965248 <= uint32(ae-57344) {
		goto A
	}
	af = ae
B:
	if 1114112 <= uint32(ad) {
		goto C
	}
	ag = af
D:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag
	ah = 4
	u = Q + ah
	ai = base.B2i32(uint32(u) < uint32(ab))
	F = q + ah
	if uint32(P) <= uint32(F) {
		v = F
		j = u
		G = ai
		goto d
	}
	if uint32(u) < uint32(ab) {
		q = F
		Q = u
		goto z
	}
	v = F
	j = u
	G = ai
d:
	if v != P {
		b = v
		c = j
		d = h
		e = p
		goto a
	}
	aj = 0
	if G&base.B2i32(p&3 != aj) == aj {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	b = h + p
	c = j + 4
	d = h
	e = p
	goto a
y:
	v = h
	j = l2
	G = Z
	goto d
A:
	af = ac
	goto B
C:
	ag = ac
	goto D
E:
	b = P
	c = j
	d = h
	e = p
	goto a
r:
	y = i
	k = l2
	I = al
	goto c
t:
	ar = ao
	goto u
v:
	as = ao
	goto w
x:
	b = R
	c = k
	d = i
	e = r
	goto a
f:
	g = J
	n = s
	goto j
i:
	if ax != -131072 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	z = s - 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	ay = 0
	az = base.B2i32(l3 != ay)
	aA = z & -4
	U = f + aA
	if l3 == ay {
		goto F
	}
	if aA == 0 {
		C = f
		l = l2
		L = az
		goto e
	}
	aB = l2 + l3<<2
	A = f
	V = l2
G:
	aC = -1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	aD = a5<<24 | a6<<16
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aE = aD | a7
	if 4294965248 <= uint32(aE-57344) {
		goto H
	}
	aF = aE
I:
	if 1114112 <= uint32(aD) {
		goto J
	}
	aG = aF
K:
	*(*int32)(unsafe.Add(a, uint32(V))) = aG
	aH = 4
	B = V + aH
	aI = base.B2i32(uint32(B) < uint32(aB))
	K = A + aH
	if uint32(U) <= uint32(K) {
		C = K
		l = B
		L = aI
		goto e
	}
	if uint32(B) < uint32(aB) {
		A = K
		V = B
		goto G
	}
	C = K
	l = B
	L = aI
e:
	if C != U {
		b = C
		c = l
		d = f
		e = z
		goto a
	}
	aJ = 0
	if L&base.B2i32(s&3 != aJ) == aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	b = s + J
	c = l + 4
	d = f
	e = z
	goto a
F:
	C = f
	l = l2
	L = az
	goto e
H:
	aF = aC
	goto I
J:
	aG = aC
	goto K
L:
	b = U
	c = l
	d = f
	e = z
	goto a
k:
	E = g
	o = l2
	O = aM
	goto b
m:
	aS = aP
	goto n
o:
	aT = aP
	goto p
q:
	b = W
	c = o
	d = g
	e = n
	goto a
}
func Fn4268(m *base.Module, l0 int32) {
	a := m.M
	var at, d, au, av, B, aw, q, ax, k, C, ay, b, D, E, F, r int32
	var G, az, g, H, aA, I, aB, aC, aD, aE, J, aF, aG, K, aH, s int32
	var aI, h, L, c, N, O, P, t, Q, aJ, i, aK, R, aL, S, aM int32
	var aN, aO, aP, T, U, u, V, v, l, W, w, e, aQ, x, aR, y int32
	var X, Y, Z, aS, aT, aa, aU, aV, ab, ac, aW, ad, ae, aX, aY, aZ int32
	var af, a0, n, a1, ag, o, a2, p, ah, ai, aj, a3, z, ak, al, j int32
	var A, f, am, a4, a5, an, ao, ap, a6, aq, ar, as int32
	var a7 int64
	_, _ = aS, a4
	at = *(*int32)(unsafe.Add(a, _consts[52]))
	d = *(*int32)(unsafe.Add(a, uint32(at)+92))
	au = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if au == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+176))
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	aw = *(*int32)(unsafe.Add(a, uint32(B)+20))
	q = *(*int32)(unsafe.Add(a, uint32(d)+180))
	Fn11269(m, B, aw+q, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	k = av
	C = q * 24
e:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	b = *(*int32)(unsafe.Add(a, _consts[60]))
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + E
	F = *(*int32)(unsafe.Add(a, uint32(k+20)))
	r = 24
	G = D * r
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = G + az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = (H | aA) << 2
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(I+aB)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aD+I))) = G
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE + E
	J = C - r
	if J != 0 {
		k = k + r
		C = J
		goto e
	}
c:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if aF == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+220))
	K = *(*int32)(unsafe.Add(a, _consts[61]))
	aH = *(*int32)(unsafe.Add(a, uint32(K)+20))
	s = *(*int32)(unsafe.Add(a, uint32(d)+224))
	Fn11269(m, K, aH+s, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	h = aG
	L = s * 24
f:
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N + O
	P = *(*int32)(unsafe.Add(a, uint32(h+20)))
	a7 = *(*int64)(unsafe.Add(a, uint32(h)))
	t = 24
	Q = N * t
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = Q + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(i))) = a7
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	R = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = (R | aL) << 2
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(S+aM)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aO+S))) = Q
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP + O
	T = L - t
	if T != 0 {
		h = h + t
		L = T
		goto f
	}
d:
	U = *(*int32)(unsafe.Add(a, _consts[52]))
	u = *(*int32)(unsafe.Add(a, uint32(U)+44))
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	v = *(*int32)(unsafe.Add(a, uint32(U)+48))
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	if base.B2i32(V == v)&base.B2i32(l == u) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = u
	*(*int32)(unsafe.Add(a, _consts[53])) = v
	W = -4096
	w = u&W + 4096
	*(*int32)(unsafe.Add(a, _consts[62])) = w
	e = (v + 4095) & W
	aQ = *(*int32)(unsafe.Add(a, _consts[58]))
	if e != aQ {
		goto h
	}
	aS = 25635900
	aT = *(*int32)(unsafe.Add(a, _consts[59]))
	aa = Fn9492(m, aT, (e+w)<<2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = aa
	aV = *(*int32)(unsafe.Add(a, _consts[58]))
	ab = aV
	ac = aa
i:
	aW = *(*int32)(unsafe.Add(a, _consts[54]))
	ad = (aW - l) << 2
	if ad != 0 {
		goto j
	}
k:
	aX = *(*int32)(unsafe.Add(a, _consts[59]))
	aY = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[63])) = aX + aY<<2 - 1
	aZ = *(*int32)(unsafe.Add(a, _consts[53]))
	af = aZ
l:
	if af == l0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[55]))
	n = a0 << 2
	a1 = *(*int32)(unsafe.Add(a, _consts[53]))
	ag = n * (a1 - l0)
	*(*int32)(unsafe.Add(a, _consts[56])) = ag
	o = Fn9436(m, ag)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = o
	p = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(p) <= uint32(l0) {
		goto b
	}
	ah = 1
	ai = l0 + ah
	aj = *(*int32)(unsafe.Add(a, _consts[58]))
	if (p-l0)&ah != 0 {
		goto m
	}
	ak = l0
	al = o
n:
	if ai == p {
		goto b
	}
	j = ak
	A = al
o:
	f = 2
	am = aj << (uint(f) % 32)
	a4 = 25635900
	a5 = *(*int32)(unsafe.Add(a, _consts[59]))
	an = -1
	ao = 1073737728
	ap = 4095
	*(*int32)(unsafe.Add(a, uint32(am+a5+(j^an)&ao<<(uint(f)%32)+j&ap<<(uint(f)%32)))) = A
	a6 = *(*int32)(unsafe.Add(a, _consts[59]))
	aq = j + 1
	ar = A + n
	*(*int32)(unsafe.Add(a, uint32(a6+am+(aq^an)&ao<<(uint(f)%32)+aq&ap<<(uint(f)%32)))) = ar
	as = j + f
	if p != as {
		j = as
		A = ar + n
		goto o
	}
b:
	return
a:
	return
g:
	af = V
	goto l
h:
	x = Fn9436(m, (e+w)<<2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[59]))
	if y != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[58])) = e
	*(*int32)(unsafe.Add(a, _consts[59])) = x
	ab = e
	ac = x
	goto i
p:
	X = *(*int32)(unsafe.Add(a, _consts[58]))
	Y = (X + l) << 2
	if Y != 0 {
		goto r
	}
s:
	Fn27978(m, y)
	a = m.M
	goto q
r:
	Z = 2
	base.MemoryCopy(m, x+e<<(uint(Z)%32)-X<<(uint(Z)%32), y, Y)
	goto s
j:
	ae = 2
	base.MemoryFill(m, ac+ab<<(uint(ae)%32)+l<<(uint(ae)%32), int32(0), ad)
	goto k
m:
	a3 = *(*int32)(unsafe.Add(a, _consts[59]))
	z = 2
	*(*int32)(unsafe.Add(a, uint32(a3+aj<<(uint(z)%32)+(l0^-1)&1073737728<<(uint(z)%32)+l0&4095<<(uint(z)%32)))) = o
	ak = ai
	al = o + n
	goto n
}
func Fn5323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, ap, b, aq, ar, B, as, C, D, d, q, E, r, s, at, F int32
	var G, t, au, av, H, I, aw, J, K, L, e, c, u, ax, ay, N int32
	var az, O, P, v, Q, i, R, aA, aB, S, aC, aD, w, j, aE, aF int32
	var T, U, aG, aH, x, g, h, aI, V, W, aJ, y, aK, X, Y, Z int32
	var aa, ab, aL, ac, ad, ae, af, ag, ah, aM, ai, z, aj, ak, al, am int32
	var aN, aO, aP, aQ, aR, aS, aT, an, aU, aV, aW, A, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, ao, bd, be, k int32
	var l, n, o, bf, p int32
	f = 0
	ap = m.G0
	b = ap - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aq = Fn27955(m, l2)
	a = m.M
	switch aq - 6 {
	case 0:
		goto l
	case 1, 2, 4, 6, 9:
		goto m
	case 3:
		D = 34
		goto h
	case 5:
		goto n
	case 7, 10:
		goto o
	case 8:
		goto p
	default:
	}
	d = 2
c:
	q = d & 1
	E = q | 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = q + 3
	if base.B2i32(uint32(s) <= uint32(r))&base.B2i32(uint32(r) <= uint32(E)) == 0 {
		goto q
	}
	if q == 0 {
		goto r
	}
	G = 48
	t = l0 + G
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == 6 {
		goto s
	}
	H = 1
	I = Fn9542(m, t, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if I == 0 {
		O = t
		P = H
		goto t
	}
	J = I
u:
	K = G
	L = J
	e = 2
v:
	c = l0 + K
	u = c + 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ax == 6 {
		goto w
	}
	N = Fn9542(m, u, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if N != 0 {
		v = N
		goto i
	}
	O = u
	P = e
t:
	k = O
	l = P
	n = 4
	o = 9
d:
	Fn9525(m, o, l, 0, n, k)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	p = -1
e:
	m.G0 = b + 48
	return p
h:
	d = D
	goto c
n:
	as = Fn27956(m, l2, 9106707, 11)
	a = m.M
	if as != 0 {
		goto x
	}
	C = 31
y:
	D = C
	goto h
m:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = 16
	goto c
o:
	d = 18
	goto c
l:
	ar = Fn27956(m, l2, 9114367, 6)
	a = m.M
	if ar != 0 {
		goto z
	}
	B = 30
A:
	d = B
	goto c
z:
	B = 66
	goto A
x:
	C = 16
	goto y
q:
	Fn9524(m, s, E)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		F = 0
		k = F
		l = f
		n = F
		o = 1
		goto d
	}
a:
	return 0
i:
	Q = 32
	i = c + Q
	R = d & Q
	if R != 0 {
		goto B
	}
	x = e + 2
	g = i
	h = c + 48
j:
	if uint32(r) <= uint32(x) {
		goto C
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aI != 1 {
		goto D
	}
	V = 0
E:
	W = V
F:
	Fn5322(m, b+4, W, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if y != 1 {
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aK != 6 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if 1 < uint32(Y) {
		goto G
	}
	if Y != 1 {
		goto b
	}
	Z = 45
	aa = 43
H:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if base.B2i32(aa != ab)&base.B2i32(ab != Z) != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aL != 6 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if 1 < uint32(ad) {
		goto I
	}
	if ad != 1 {
		goto b
	}
	ae = 45
	af = 43
J:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if af == ag {
		goto f
	}
	if ag == ae {
		goto f
	}
b:
	ah = 0
	Fn8924(m, ah, 2, 9270328, ah)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = -1
	goto e
r:
	K = 32
	L = f
	e = 1
	goto v
s:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	J = av
	goto u
w:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ay
	goto i
k:
	w = c + 48
	j = e + 2
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aE == 4 {
		goto K
	}
	U = 0
	aG = Fn9548(m, w, b+40, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto L
	}
	x = j
	g = U
	h = 0
	goto j
B:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aA == 4 {
		goto M
	}
	S = e + 1
	aC = Fn9548(m, i, b+44, S)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto k
	}
	k = i
	l = S
	n = 0
	o = 9
	goto d
M:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	goto k
K:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	T = 0
	x = j
	g = T
	h = T
	goto j
L:
	k = w
	l = j
	n = U
	o = 9
	goto d
C:
	W = 0
	goto F
D:
	V = c - -64
	goto E
f:
	ai = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if al != 0 {
		goto N
	}
	am = ai
O:
	aN = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+24, z+(aj+(y+s)+ak)+am, l2, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d&1 == 0 {
		goto P
	}
	Fn5481(m, b+24, L, l1, l5)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn5481(m, b+24, v, l1, b+2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l5 == 0 {
		A = ai
		goto g
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aS == aT {
		A = 1
		goto g
	}
	an = 0
	Fn8924(m, an, 2, 8454404, an)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9438(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	p = -1
	goto e
G:
	Z = 40
	aa = 91
	goto H
I:
	ae = 40
	af = 91
	goto J
N:
	am = 3
	goto O
g:
	if R != 0 {
		goto Q
	}
	Fn5478(m, b+24, g, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn5478(m, b+24, h, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
R:
	if aj != 0 {
		goto S
	}
T:
	if y != 0 {
		goto U
	}
V:
	if ak != 0 {
		goto W
	}
X:
	if al != 0 {
		goto Y
	}
Z:
	if z != 0 {
		goto aa
	}
ab:
	if A != 0 {
		goto ac
	}
ad:
	if z != 0 {
		goto ae
	}
	ao = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l6))) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3))) = be
	p = 0
	goto e
P:
	Fn5481(m, b+24, v, l1, b+2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	A = base.B2i32(l5 != 0)
	goto g
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5476(m, b+24, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5476(m, b+24, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto R
S:
	Fn5441(m, b+24, 9106973, 7)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto T
U:
	Fn5441(m, b+24, 9013317, 5)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto V
W:
	Fn5441(m, b+24, 9017015, 3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto X
Y:
	Fn5441(m, b+24, 9026684, 5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn5476(m, b+24, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5476(m, b+24, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto Z
aa:
	Fn5441(m, b+24, 9049380, 10)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto ab
ac:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bc)
	goto ad
ae:
	ao = -559038242
	goto af
}
func Fn6404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bo, b, bp, bq, br, g, W, X, u, Y, Z, H, bs, bt, v, aa int32
	var ab, I, ac, bu, bv, bw, ad, bx, by, w, x, ae, bz, bA, af, bB int32
	var ag, ah, s, bC, J, ai, aj, bD, ak, K, bE, l, bF, bG, bH, bI int32
	var al, y, bJ, bK, t, bL, am, bM, bN, bO, an, ao, ap, L, aq, bP int32
	var n, bQ, bR, bS, h, bT, bU, j, bV, ar, N, bW, as, z, O, bX int32
	var at, bY, bZ, au, A, av, b0, o, p, aw, b1, P, ax, ay, b2, az int32
	var b3, aA, aB, aC, B, aD, C, aE, aF, aG, aH, aI, aJ, c, d, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, Q, b4, b5, b6, b7, aT, b8, aU int32
	var b9, ca, i, cb, cc, k, cd, aV, R, ce, aW, D, S, cf, aX, cg int32
	var ch, aY, E, aZ, ci, q, r, a0, cj, T, a1, a2, ck, a3, cl, a4 int32
	var a5, a6, F, a7, G, a8, a9, ba, bb, bc, bd, e, f, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, U, cm, cn, co, cp, cq, cr, cs, V, bn int32
	var ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP int64
	_ = cp
	bo = m.G0
	b = bo - 48
	m.G0 = b
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	bq = Fn9560(m, bp, 8580241, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = g - 44
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 3 {
		goto b
	}
	u = g - 72
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if Y != 0 {
		goto k
	}
l:
	H = 0
	Fn11869(m, H, 8893834, H)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	v = bt
	aa = H
m:
	if v != 0 {
		goto n
	}
	w = aa
o:
	if w == 0 {
		goto b
	}
	x = g - 60
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if ae == 0 {
		goto p
	}
	ag = ae
q:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = w
	ah = g - 68
	s = Fn12478(m, w)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if s == 0 {
		goto r
	}
	J = s
	ai = -1
s:
	aj = ai + 1
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if bD != 0 {
		J = J + 4
		ai = aj
		goto s
	}
	ak = aj
t:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = s
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = Fn13251(m, bE, K)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if s != 0 {
		goto u
	}
v:
	if l == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if al != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if t != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
g:
	Fn13165(m, l)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
k:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		v = X
		aa = Z
		goto m
	}
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab != 0 {
		goto z
	}
A:
	ac = 0
	Fn11869(m, ac, 8893834, ac)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
B:
	if uint32(v) <= 3 {
		goto C
	}
	ad = I
D:
	bx = Fn6401(m, u, ad, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	w = bx
	goto o
z:
	I = *(*int32)(unsafe.Add(a, uint32(ab)))
	if I != 0 {
		goto B
	}
	goto A
C:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[64]))))
	bw = *(*int32)(unsafe.Add(a, uint32(I+bv)))
	ad = bw
	goto D
p:
	bz = *(*int32)(unsafe.Add(a, uint32(g-68)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	af = Fn13186(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	ag = af
	goto q
r:
	ak = 0
	goto t
u:
	bG = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[bG].(func(*base.Module, int32))(m, s)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(bI)+56)) = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	switch al - 2 {
	case 0:
		y = 8704188
		goto c
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	y = 8920506
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn8924(m, 0, 2, 8919982, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn13165(m, l)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	y = 8757634
	goto c
E:
	y = 8617866
	goto c
h:
	Fn13165(m, l)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
y:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	am = Fn11256(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	bN = Fn11263(m, am)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if an <= 0 {
		goto g
	}
	ao = g - 8
	ap = an
	L = 0
	aq = 0
G:
	bP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	n = *(*int32)(unsafe.Add(a, uint32(bP+L)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	switch bQ - 1 {
	case 0, 6, 7:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		V = ap
	}
K:
	bn = aq + 1
	if bn < V {
		ap = V
		L = L + 4
		aq = bn
		goto G
	}
	goto g
d:
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = Fn11300(m, co, b+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[3]))
	if cr != 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	V = cs
	goto K
H:
	ca = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = Fn9485(m, (cb-int32(uint32(cc^-1)>>30)&1)<<4+120)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aV = 72
	base.MemoryFill(m, k, int32(0), aV)
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = ca
	R = k + aV
	Fn11593(m, R, i)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = aW
	D = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if D == aW {
		goto e
	}
	S = k + 104
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	if cf&2 == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if aX == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, _consts[63]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aX)))
	aY = ch
L:
	E = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = E + D<<4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ci != 1 {
		goto M
	}
	a6 = D & 3
	if a6 != 0 {
		goto N
	}
	bc = S
	bd = E
O:
	if uint32((D-1)&268435455) < 3 {
		goto e
	}
	e = bc
	f = bd
P:
	cI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cJ
	be = 24
	cK = *(*int64)(unsafe.Add(a, uint32(f+be)))
	*(*int64)(unsafe.Add(a, uint32(e+be))) = cK
	bf = 16
	cL = *(*int64)(unsafe.Add(a, uint32(f+bf)))
	*(*int64)(unsafe.Add(a, uint32(e+bf))) = cL
	bg = 40
	cM = *(*int64)(unsafe.Add(a, uint32(f+bg)))
	*(*int64)(unsafe.Add(a, uint32(e+bg))) = cM
	bh = 32
	cN = *(*int64)(unsafe.Add(a, uint32(f+bh)))
	*(*int64)(unsafe.Add(a, uint32(e+bh))) = cN
	bi = 48
	cO = *(*int64)(unsafe.Add(a, uint32(f+bi)))
	*(*int64)(unsafe.Add(a, uint32(e+bi))) = cO
	bj = 56
	cP = *(*int64)(unsafe.Add(a, uint32(f+bj)))
	*(*int64)(unsafe.Add(a, uint32(e+bj))) = cP
	bk = -64
	bl = f - bk
	if bl != aZ {
		e = e - bk
		f = bl
		goto P
	}
e:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bm
	U = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	cm = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = cm + 1
	Fn392(m, k, n, bm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	goto d
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if aT != 0 {
		goto Q
	}
	aU = 0
R:
	Fn6405(m, u, b6, b+32, 3, b7, aU, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
J:
	bR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = Fn9485(m, (bT-int32(uint32(bU^-1)>>30)&1)<<4+120)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ar = 72
	base.MemoryFill(m, j, int32(0), ar)
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = bS
	N = j + ar
	Fn11593(m, N, h)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = as
	z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if z == as {
		goto f
	}
	O = j + 104
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if bX&2 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if at == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, _consts[63]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+at)))
	au = bZ
S:
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	av = A + z<<4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b0 != 1 {
		goto T
	}
	aC = z & 3
	if aC != 0 {
		goto U
	}
	aI = O
	aJ = A
V:
	if uint32((z-1)&268435455) < 3 {
		goto f
	}
	c = aI
	d = aJ
W:
	cy = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cz
	aK = 24
	cA = *(*int64)(unsafe.Add(a, uint32(d+aK)))
	*(*int64)(unsafe.Add(a, uint32(c+aK))) = cA
	aL = 16
	cB = *(*int64)(unsafe.Add(a, uint32(d+aL)))
	*(*int64)(unsafe.Add(a, uint32(c+aL))) = cB
	aM = 40
	cC = *(*int64)(unsafe.Add(a, uint32(d+aM)))
	*(*int64)(unsafe.Add(a, uint32(c+aM))) = cC
	aN = 32
	cD = *(*int64)(unsafe.Add(a, uint32(d+aN)))
	*(*int64)(unsafe.Add(a, uint32(c+aN))) = cD
	aO = 48
	cE = *(*int64)(unsafe.Add(a, uint32(d+aO)))
	*(*int64)(unsafe.Add(a, uint32(c+aO))) = cE
	aP = 56
	cF = *(*int64)(unsafe.Add(a, uint32(d+aP)))
	*(*int64)(unsafe.Add(a, uint32(c+aP))) = cF
	aQ = -64
	aR = d - aQ
	if aR != av {
		c = c - aQ
		d = aR
		goto W
	}
f:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aS
	Q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = b4 + 1
	Fn392(m, j, bR, aS)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	goto d
j:
	au = h + 32
	goto S
T:
	o = O
	p = A
X:
	aw = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(p+aw)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = 8
	ay = *(*int32)(unsafe.Add(a, uint32(p+ax)))
	*(*int32)(unsafe.Add(a, uint32(o+ax))) = ay
	*(*int32)(unsafe.Add(a, uint32(o+aw))) = b1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if ay&65280 != 0 {
		goto Y
	}
Z:
	az = 12
	b3 = *(*int32)(unsafe.Add(a, uint32(p+az)))
	*(*int32)(unsafe.Add(a, uint32(o+az))) = b3
	aA = 16
	aB = p + aA
	if aB != av {
		o = o + aA
		p = aB
		goto X
	}
	goto f
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = b2 + 1
	goto Z
U:
	B = O
	aD = aC
	C = A
aa:
	cw = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(B))) = cx
	aE = 16
	aF = B + aE
	aG = C + aE
	aH = aD - 1
	if aH != 0 {
		B = aF
		aD = aH
		C = aG
		goto aa
	}
	aI = aF
	aJ = aG
	goto V
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = b8
	goto R
i:
	aY = i + 32
	goto L
M:
	q = S
	r = E
ab:
	a0 = 4
	cj = *(*int32)(unsafe.Add(a, uint32(r+a0)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(r+a1)))
	*(*int32)(unsafe.Add(a, uint32(q+a1))) = a2
	*(*int32)(unsafe.Add(a, uint32(q+a0))) = cj
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if a2&65280 != 0 {
		goto ac
	}
ad:
	a3 = 12
	cl = *(*int32)(unsafe.Add(a, uint32(r+a3)))
	*(*int32)(unsafe.Add(a, uint32(q+a3))) = cl
	a4 = 16
	a5 = r + a4
	if a5 != aZ {
		q = q + a4
		r = a5
		goto ab
	}
	goto e
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ck + 1
	goto ad
N:
	F = S
	a7 = a6
	G = E
ae:
	cG = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cH
	a8 = 16
	a9 = F + a8
	ba = G + a8
	bb = a7 - 1
	if bb != 0 {
		F = a9
		a7 = bb
		G = ba
		goto ae
	}
	bc = a9
	bd = ba
	goto O
}
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var V, g, aG, b, s, W, aH, aI, aJ, aK, h, X, x, Y, Z, aL int32
	var aM, e, y, d, c, aN, aO, aP, aQ, aR, aS, aT, z, aU, A, aV int32
	var B, aW, aX, aY, i, aa, C, j, k, t, ab, l, n, aZ, a0, a1 int32
	var a2, ac, ad, a3, D, E, F, ae, af, ag, ah, f, a4, a5, a6, a7 int32
	var ai, G, aj, ak, al, u, a8, a9, ba, bb, am, H, an, I, bc, J int32
	var bd, be, ao, bf, K, ap, aq, o, ar, p, L, bg, bh, bi, as, bj int32
	var at, au, bk, bl, bm, av, bn, q, aw, v, N, ax, O, bo, P, bp int32
	var bq, ay, br, Q, az, aA, aB, R, bs, S, bt, T, bu, bv, bw, U int32
	var aC, bx, w, aD, by, aE, bz, bA, bB, r, bC, bD, aF, bE int32
	_, _, _, _, _, _, _, _ = aW, a0, a5, a9, bd, bh, bp, bu
	V = l2
	g = l3
	aG = m.G0
	b = aG - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if W != 0 {
		goto i
	}
j:
	if l5 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bs + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(S) < uint32(bt) {
		U = S
		aC = R
		goto m
	}
	T = S
n:
	bu = Fn11736(m, b+8, T, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = T
	aC = bw
m:
	bx = 10
	*(*uint8)(unsafe.Add(a, uint32(U+aC+15))) = uint8(bx)
	w = U
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+w)+16)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = w
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bA = Fn9240(m, l0, aE+16, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bC&64 != 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = bD - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto d
	}
	Fn9438(m, r)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return bA
i:
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aK = base.B2i32(l4 == -1)
	h = aJ
	X = W
	x = 0
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Y != 6 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	y = aM
q:
	d = y + 16
	c = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aN = Fn27941(m, d, V, c)
	a = m.M
	if aN != 0 {
		goto b
	}
	aO = Fn27941(m, d, g, c)
	a = m.M
	if aO != 0 {
		goto b
	}
	if aK == 0 {
		goto r
	}
s:
	aQ = Fn27941(m, d, 10, c)
	a = m.M
	if aQ != 0 {
		goto b
	}
	aR = Fn27941(m, d, 13, c)
	a = m.M
	if aR != 0 {
		goto b
	}
	aS = Fn27941(m, d, 9, c)
	a = m.M
	if aS != 0 {
		goto b
	}
	aT = Fn27941(m, d, 32, c)
	a = m.M
	if aT == 0 {
		goto t
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = aU + 1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(A) < uint32(aV) {
		i = A
		aa = z
		goto v
	}
	B = A
w:
	aW = Fn11736(m, b+8, B, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = B
	aa = aY
v:
	*(*uint8)(unsafe.Add(a, uint32(i+aa+15))) = uint8(g)
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	if c != 0 {
		goto x
	}
	ak = i
	al = C
y:
	u = ak + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a8) <= uint32(u) {
		goto z
	}
	am = al
A:
	*(*uint8)(unsafe.Add(a, uint32(u+am+15))) = uint8(g)
	o = u
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = o
	p = x + 1
	if aI != p {
		goto B
	}
C:
	if e == 0 {
		q = p
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bl&64 != 0 {
		q = p
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	av = bm - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		q = p
		goto c
	}
	Fn9438(m, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	q = p
c:
	aw = X - 1
	if aw != 0 {
		h = h + (aH<<1&8 ^ 24)
		X = aw
		x = q
		goto o
	}
	goto j
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != 0 {
		goto D
	}
	J = c
E:
	bd = Fn11736(m, b+8, J, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = J
	ap = ao
	aq = bf
F:
	if c == 0 {
		o = K
		goto f
	}
	base.MemoryCopy(m, ap+aq+16, d, c)
	o = K
	goto f
p:
	if Y == 0 {
		q = x
		goto c
	}
	Z = Fn11646(m, h)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		e = Z
		y = Z
		goto q
	}
a:
	return 0
r:
	aP = Fn27941(m, d, l4, c)
	a = m.M
	if aP != 0 {
		goto b
	}
	goto s
u:
	B = 1
	goto w
x:
	j = i
	k = C
	t = d
	ab = 0
G:
	l = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if l4 == -1 {
		goto g
	}
	if l4 != l {
		goto g
	}
	ae = j
	af = l
	ag = k
	ah = 1
H:
	f = ae + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a4) <= uint32(f) {
		goto I
	}
	ai = ag
J:
	*(*uint8)(unsafe.Add(a, uint32(f+ai+15))) = uint8(af)
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = f
	aj = t + 1
	if uint32(aj) < uint32(c+d) {
		j = f
		k = G
		t = aj
		ab = ah
		goto G
	}
	ak = f
	al = G
	goto y
g:
	if ab != 0 {
		D = j
		E = l
		F = k
		goto h
	}
	if g != l {
		D = j
		E = l
		F = k
		goto h
	}
	n = j + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aZ) <= uint32(n) {
		goto K
	}
	ac = k
L:
	*(*uint8)(unsafe.Add(a, uint32(n+ac+15))) = uint8(g)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	D = n
	E = a3
	F = ad
h:
	ae = D
	af = E
	ag = F
	ah = 0
	goto H
K:
	a0 = Fn11736(m, b+8, n, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = a2
	goto L
I:
	a5 = Fn11736(m, b+8, f, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = a7
	goto J
z:
	a9 = Fn11736(m, b+8, u, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = bb
	goto A
D:
	an = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = an + c
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(I) < uint32(bc) {
		K = I
		ap = H
		aq = an
		goto F
	}
	J = I
	goto E
B:
	L = o + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bg) <= uint32(L) {
		goto M
	}
	at = ar
	au = o
N:
	*(*uint8)(unsafe.Add(a, uint32(au+at)+16)) = uint8(V)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = L
	goto C
M:
	bh = Fn11736(m, b+8, L, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = as
	au = bj
	goto N
k:
	v = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 0 {
		goto O
	}
	P = v
P:
	bp = Fn11736(m, b+8, P, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	br = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Q = P
	az = br
	aA = ay
Q:
	if v == 0 {
		w = Q
		goto e
	}
	aB = 16
	base.MemoryCopy(m, az+aA+aB, l5+aB, v)
	w = Q
	goto e
O:
	ax = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = ax + v
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(O) < uint32(bo) {
		Q = O
		az = ax
		aA = N
		goto Q
	}
	P = O
	goto P
l:
	T = 1
	goto n
}
func Fn7528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, F, b, c, G, h, i, H, j, I, J, K, L, N, O, P int32
	var Q, R, S, T, d, U, V, W, X, v, k, Y, Z, w, aa, x int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, y, l, an, z int32
	var ao, n, ap, aq, A, ar, as, at, au, av, aw, o, ax, s, g, ay int32
	var az, aA, aB, B, aC, aD, aE, aF, aG, aH, C, aI, aJ, t, aK, u int32
	var aL, p, D, f, aM, q, aN, aO, aP, aQ, aR, aS, aT, aU, E, aV int32
	var r int32
	_, _ = aO, aS
	e = 0
	F = m.G0
	b = F - 640
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = e
	c = Fn7520(m, l0, l1, e, l4, e, b+636, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 66, 8565359, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if E == 0 {
		r = e
		goto e
	}
	Fn8076(m, E)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	r = e
e:
	m.G0 = b + 640
	return r
a:
	return 0
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)+636))
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9215(m, l0, l4, l3, 2, 1, 19, 8566552, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn8076(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9230(m, c, 3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = 0
	goto e
o:
	if l3&1 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = Fn9495(m, i+16, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = Fn27955(m, d)
	a = m.M
	v = Fn27943(m, d, 47, X+1)
	a = m.M
	if v == 0 {
		l = d
		goto j
	}
	k = v
q:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 0 {
		goto r
	}
	w = 9215187
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9247(m, c, 9349742, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(x)
	ab = Fn9244(m, c, b+112, 511, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto k
	}
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((ad-48)&255) {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((ae-48)&255) {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((af-48)&255) {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if ag != 32 {
		goto c
	}
	ah = Fn27940(m, b+112, 0, 10)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if uint32(ah-200) < 100 {
		goto u
	}
k:
	am = Fn27955(m, d)
	a = m.M
	y = Fn27943(m, d, 47, am+1)
	a = m.M
	if y != 0 {
		k = y
		goto q
	}
	l = d
j:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an != 0 {
		goto v
	}
	z = 9215187
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	Fn9247(m, c, 9349751, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(n)
	ap = Fn9244(m, c, b+112, 511, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		f = n
		goto b
	}
	A = d + W
x:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((ar-48)&255) {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((as-48)&255) {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((at-48)&255) {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if au == 32 {
		goto y
	}
f:
	av = Fn9244(m, c, b+112, 511, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto x
	}
	f = n
b:
	Fn9438(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = f
g:
	Fn8076(m, h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9230(m, c, 3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	r = base.B2i32(uint32(q-200) < 100)
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn9247(m, c, 9350376, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(j)
	I = Fn9244(m, c, b+112, 511, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		q = j
		goto g
	}
z:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((K-48)&255) {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((L-48)&255) {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((N-48)&255) {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if O != 32 {
		goto d
	}
	P = Fn27940(m, b+112, 0, 10)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = P
	goto g
A:
	q = j
	goto g
d:
	R = Fn9244(m, c, b+112, 511, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto z
	}
	goto A
r:
	w = d
	goto s
u:
	al = 47
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(al)
	l = k
	goto j
c:
	aj = Fn9244(m, c, b+112, 511, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto t
	}
	goto k
v:
	z = d
	goto w
y:
	o = Fn27940(m, b+112, 0, 10)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if uint32(o-300) < 4294967196 {
		f = o
		goto b
	}
	if l == A {
		f = o
		goto b
	}
	s = o
	g = l
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ay != 0 {
		p = s
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if az == 0 {
		p = s
		goto h
	}
	aA = 47
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn9247(m, c, 9349751, b - -64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(B)
	aC = Fn9244(m, c, b+112, 511, B)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto C
	}
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((aE-48)&255) {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((aF-48)&255) {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((aG-48)&255) {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if aH == 32 {
		goto l
	}
i:
	C = 0
	aI = Fn9244(m, c, b+112, 511, C)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto D
	}
	u = C
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 112
	Fn9215(m, l0, l4, l3, 2, 1, 26, 8580213, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = u
	goto b
E:
	f = p
	goto b
h:
	D = g + 1
	if D != A {
		s = p
		g = D
		goto B
	}
	goto E
C:
	u = 0
	goto m
l:
	t = Fn27940(m, b+112, 0, 10)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 4294967195 < uint32(t-300) {
		p = t
		goto h
	}
	u = t
	goto m
	goto l
}
func Fn8055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, c, aa, ab, ac, aM, ad, ae, af, ag, ah, ai, aj, ak, d, p int32
	var q, r, s, t, u, v, w, al, x, e, f, b, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, i, aN, aO, P int32
	var am, Q, an, j, R, n, S, k, T, ao, U, g, V, o, W, ap int32
	var X, h, Y, l, Z, aP, aQ, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	aL = m.G0
	c = aL - 256
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ab = aa + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = ab
	ac = int32(uint32(l1) >> 2)
	if uint32(ab) < uint32(aa) {
		aM = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aM + 1
	} else {
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac != 0 {
		d = l0
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = ai
		v = aj
		w = ak
		al = ac
		for {
			x = *(*int32)(unsafe.Add(a, uint32(d)))
			e = 16
			f = -16711936
			b = 8
			*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((x^base.I32_rotr(x, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(x, b)
			y = *(*int32)(unsafe.Add(a, uint32(d)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((y^base.I32_rotr(y, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(y, b)
			z = *(*int32)(unsafe.Add(a, uint32(d)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((z^base.I32_rotr(z, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(z, b)
			A = *(*int32)(unsafe.Add(a, uint32(d)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((A^base.I32_rotr(A, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(A, b)
			B = *(*int32)(unsafe.Add(a, uint32(d)+16))
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32((B^base.I32_rotr(B, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(B, b)
			C = *(*int32)(unsafe.Add(a, uint32(d)+20))
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = int32(uint32((C^base.I32_rotr(C, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(C, b)
			D = *(*int32)(unsafe.Add(a, uint32(d)+24))
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = int32(uint32((D^base.I32_rotr(D, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(D, b)
			E = *(*int32)(unsafe.Add(a, uint32(d)+28))
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = int32(uint32((E^base.I32_rotr(E, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(E, b)
			F = *(*int32)(unsafe.Add(a, uint32(d)+32))
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = int32(uint32((F^base.I32_rotr(F, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(F, b)
			G = *(*int32)(unsafe.Add(a, uint32(d)+36))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = int32(uint32((G^base.I32_rotr(G, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(G, b)
			H = *(*int32)(unsafe.Add(a, uint32(d)+40))
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = int32(uint32((H^base.I32_rotr(H, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(H, b)
			I = *(*int32)(unsafe.Add(a, uint32(d)+44))
			*(*int32)(unsafe.Add(a, uint32(c)+44)) = int32(uint32((I^base.I32_rotr(I, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(I, b)
			J = *(*int32)(unsafe.Add(a, uint32(d)+48))
			*(*int32)(unsafe.Add(a, uint32(c)+48)) = int32(uint32((J^base.I32_rotr(J, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(J, b)
			K = *(*int32)(unsafe.Add(a, uint32(d)+52))
			*(*int32)(unsafe.Add(a, uint32(c)+52)) = int32(uint32((K^base.I32_rotr(K, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(K, b)
			L = *(*int32)(unsafe.Add(a, uint32(d)+56))
			*(*int32)(unsafe.Add(a, uint32(c)+56)) = int32(uint32((L^base.I32_rotr(L, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(L, b)
			N = *(*int32)(unsafe.Add(a, uint32(d)+60))
			*(*int32)(unsafe.Add(a, uint32(c)+60)) = int32(uint32((N^base.I32_rotr(N, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(N, b)
			O = 0
			for {
				i = c + O
				aN = *(*int32)(unsafe.Add(a, uint32(i)))
				aO = *(*int32)(unsafe.Add(a, uint32(i+36)))
				P = *(*int32)(unsafe.Add(a, uint32(i+56)))
				am = 4
				Q = *(*int32)(unsafe.Add(a, uint32(i+am)))
				*(*int32)(unsafe.Add(a, uint32(i - -64))) = aN + (aO + (base.I32_rotl(P, int32(15)) ^ base.I32_rotl(P, int32(13)) ^ int32(uint32(P)>>10))) + (base.I32_rotl(Q, int32(25)) ^ base.I32_rotl(Q, int32(14)) ^ int32(uint32(Q)>>3))
				an = O + am
				if an != 192 {
					O = an
					continue
				}
				break
				break
			}
			R = v
			S = r
			T = u
			U = t
			V = s
			W = 0
			X = p
			Y = w
			Z = q
			j = R
			n = S
			k = T
			ao = U
			g = V
			o = W
			ap = X
			h = Y
			l = Z
			for {
				aP = *(*int32)(unsafe.Add(a, uint32(c+o)))
				aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
				aq = aP + (aQ + (ap + (l ^ (l^n)&g) + (base.I32_rotl(g, int32(26)) ^ base.I32_rotl(g, int32(21)) ^ base.I32_rotl(g, int32(7)))))
				ar = aq + (base.I32_rotl(h, int32(30)) ^ base.I32_rotl(h, int32(19)) ^ base.I32_rotl(h, int32(10)) + (h&(j^k) ^ j&k))
				as = aq + ao
				at = o + 4
				if at != 256 {
					R = h
					S = g
					T = j
					U = k
					V = as
					W = at
					X = l
					Y = ar
					Z = n
					j = R
					n = S
					k = T
					ao = U
					g = V
					o = W
					ap = X
					h = Y
					l = Z
					continue
				}
				break
				break
			}
			au = p + l
			av = q + n
			aw = g + r
			ax = as + s
			ay = k + t
			az = j + u
			aA = h + v
			aB = w + ar
			aC = al - 16
			if aC != 0 {
				d = d - -64
				p = au
				q = av
				r = aw
				s = ax
				t = ay
				u = az
				v = aA
				w = aB
				al = aC
				continue
			}
			break
			break
		}
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		aJ = aA
		aK = aB
	} else {
		aD = ad
		aE = ae
		aF = af
		aG = ag
		aH = ah
		aI = ai
		aJ = aj
		aK = ak
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	m.G0 = c + 256
	return
}
func Fn8057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, ac, s, az, aA, t, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, bu, aR, aS, aT, aU, aV, aW, aX, aY, ad int64
	var ae, af, ag, ah, ai, aj, ak, u, b, c, d, e, f, g, h, v int64
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, bv, bw int64
	var al, am, V, an, Z, ao, W, ap, aZ, aq, T, ar, a0, as, U, at int64
	var X, au, bx, by, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, K, k, l, n, o, p, q, r, L int64
	var N, O, P, Q, R, S int64
	var av, aa, bk, bl, bm, bn, bz, i, bo, j, bp, aw, Y, bq, br, ab int32
	var ax, bs, bt int32
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	s = ay + ac
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = s
	az = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if uint64(s) < uint64(ay) {
		aA = az + 1
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aA
		t = aA
	} else {
		t = az
	}
	av = l0 + 88
	if 111 < uint64(ac) {
		aa = 240
	} else {
		aa = 112
	}
	bk = base.I32_wrap_i64(ac)
	bl = aa - bk
	if bl != 0 {
		base.MemoryCopy(m, av+bk, int32(23089440), bl)
	} else {
	}
	bm = av + aa
	aB = 37
	aC = 65280
	aD = 21
	aE = 16711680
	aF = 5
	aG = 4278190080
	aH = 11
	aI = 1095216660480
	aJ = 27
	aK = 280375465082880
	aL = 43
	aM = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(bm+8))) = int64(uint64(s)>>53)&255 | (int64(uint64(s)>>(uint(aB)%64))&aC | (int64(uint64(s)>>(uint(aD)%64))&aE | (int64(uint64(s)>>(uint(aF)%64))&aG | (s<<(uint(aH)%64)&aI | (s<<(uint(aJ)%64)&aK | (s<<(uint(aL)%64)&aM | s<<59))))))
	aN = t << 3
	aO = 56
	*(*int64)(unsafe.Add(a, uint32(bm))) = int64(uint64(t)>>(uint(aB)%64))&aC | (int64(uint64(t)>>(uint(aD)%64))&aE | (int64(uint64(t)>>(uint(aF)%64))&aG | (t<<(uint(aH)%64)&aI | (t<<(uint(aJ)%64)&aK | (t<<(uint(aL)%64)&aM | (aN|int64(uint64(s)>>61))<<(uint(aO)%64)))))) | int64(uint64(aN)>>(uint(aO)%64))
	bn = aa + 16
	bz = m.G0
	i = bz - 640
	m.G0 = i
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	aQ = aP + base.I64_extend_i32_u(bn)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aQ
	bo = int32(uint32(bn) >> 3)
	if uint64(aQ) < uint64(aP) {
		bu = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = bu + 1
	} else {
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	if bo != 0 {
		j = av
		ad = aR
		ae = aS
		af = aT
		ag = aU
		ah = aV
		ai = aW
		aj = aX
		ak = aY
		bp = bo
		for {
			u = *(*int64)(unsafe.Add(a, uint32(j)))
			b = 56
			c = 65280
			d = 40
			e = 16711680
			f = 24
			g = 4278190080
			h = 8
			*(*int64)(unsafe.Add(a, uint32(i))) = u<<(uint(b)%64) | u&c<<(uint(d)%64) | (u&e<<(uint(f)%64) | u&g<<(uint(h)%64)) | (int64(uint64(u)>>(uint(h)%64))&g | int64(uint64(u)>>(uint(f)%64))&e | (int64(uint64(u)>>(uint(d)%64))&c | int64(uint64(u)>>(uint(b)%64))))
			v = *(*int64)(unsafe.Add(a, uint32(j)+8))
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = v<<(uint(b)%64) | v&c<<(uint(d)%64) | (v&e<<(uint(f)%64) | v&g<<(uint(h)%64)) | (int64(uint64(v)>>(uint(h)%64))&g | int64(uint64(v)>>(uint(f)%64))&e | (int64(uint64(v)>>(uint(d)%64))&c | int64(uint64(v)>>(uint(b)%64))))
			w = *(*int64)(unsafe.Add(a, uint32(j)+16))
			*(*int64)(unsafe.Add(a, uint32(i)+16)) = w<<(uint(b)%64) | w&c<<(uint(d)%64) | (w&e<<(uint(f)%64) | w&g<<(uint(h)%64)) | (int64(uint64(w)>>(uint(h)%64))&g | int64(uint64(w)>>(uint(f)%64))&e | (int64(uint64(w)>>(uint(d)%64))&c | int64(uint64(w)>>(uint(b)%64))))
			x = *(*int64)(unsafe.Add(a, uint32(j)+24))
			*(*int64)(unsafe.Add(a, uint32(i)+24)) = x<<(uint(b)%64) | x&c<<(uint(d)%64) | (x&e<<(uint(f)%64) | x&g<<(uint(h)%64)) | (int64(uint64(x)>>(uint(h)%64))&g | int64(uint64(x)>>(uint(f)%64))&e | (int64(uint64(x)>>(uint(d)%64))&c | int64(uint64(x)>>(uint(b)%64))))
			y = *(*int64)(unsafe.Add(a, uint32(j)+32))
			*(*int64)(unsafe.Add(a, uint32(i)+32)) = y<<(uint(b)%64) | y&c<<(uint(d)%64) | (y&e<<(uint(f)%64) | y&g<<(uint(h)%64)) | (int64(uint64(y)>>(uint(h)%64))&g | int64(uint64(y)>>(uint(f)%64))&e | (int64(uint64(y)>>(uint(d)%64))&c | int64(uint64(y)>>(uint(b)%64))))
			z = *(*int64)(unsafe.Add(a, uint32(j)+40))
			*(*int64)(unsafe.Add(a, uint32(i)+40)) = z<<(uint(b)%64) | z&c<<(uint(d)%64) | (z&e<<(uint(f)%64) | z&g<<(uint(h)%64)) | (int64(uint64(z)>>(uint(h)%64))&g | int64(uint64(z)>>(uint(f)%64))&e | (int64(uint64(z)>>(uint(d)%64))&c | int64(uint64(z)>>(uint(b)%64))))
			A = *(*int64)(unsafe.Add(a, uint32(j)+48))
			*(*int64)(unsafe.Add(a, uint32(i)+48)) = A<<(uint(b)%64) | A&c<<(uint(d)%64) | (A&e<<(uint(f)%64) | A&g<<(uint(h)%64)) | (int64(uint64(A)>>(uint(h)%64))&g | int64(uint64(A)>>(uint(f)%64))&e | (int64(uint64(A)>>(uint(d)%64))&c | int64(uint64(A)>>(uint(b)%64))))
			B = *(*int64)(unsafe.Add(a, uint32(j)+56))
			*(*int64)(unsafe.Add(a, uint32(i)+56)) = B<<(uint(b)%64) | B&c<<(uint(d)%64) | (B&e<<(uint(f)%64) | B&g<<(uint(h)%64)) | (int64(uint64(B)>>(uint(h)%64))&g | int64(uint64(B)>>(uint(f)%64))&e | (int64(uint64(B)>>(uint(d)%64))&c | int64(uint64(B)>>(uint(b)%64))))
			C = *(*int64)(unsafe.Add(a, uint32(j)+64))
			*(*int64)(unsafe.Add(a, uint32(i)+64)) = C<<(uint(b)%64) | C&c<<(uint(d)%64) | (C&e<<(uint(f)%64) | C&g<<(uint(h)%64)) | (int64(uint64(C)>>(uint(h)%64))&g | int64(uint64(C)>>(uint(f)%64))&e | (int64(uint64(C)>>(uint(d)%64))&c | int64(uint64(C)>>(uint(b)%64))))
			D = *(*int64)(unsafe.Add(a, uint32(j)+72))
			*(*int64)(unsafe.Add(a, uint32(i)+72)) = D<<(uint(b)%64) | D&c<<(uint(d)%64) | (D&e<<(uint(f)%64) | D&g<<(uint(h)%64)) | (int64(uint64(D)>>(uint(h)%64))&g | int64(uint64(D)>>(uint(f)%64))&e | (int64(uint64(D)>>(uint(d)%64))&c | int64(uint64(D)>>(uint(b)%64))))
			E = *(*int64)(unsafe.Add(a, uint32(j)+80))
			*(*int64)(unsafe.Add(a, uint32(i)+80)) = E<<(uint(b)%64) | E&c<<(uint(d)%64) | (E&e<<(uint(f)%64) | E&g<<(uint(h)%64)) | (int64(uint64(E)>>(uint(h)%64))&g | int64(uint64(E)>>(uint(f)%64))&e | (int64(uint64(E)>>(uint(d)%64))&c | int64(uint64(E)>>(uint(b)%64))))
			F = *(*int64)(unsafe.Add(a, uint32(j)+88))
			*(*int64)(unsafe.Add(a, uint32(i)+88)) = F<<(uint(b)%64) | F&c<<(uint(d)%64) | (F&e<<(uint(f)%64) | F&g<<(uint(h)%64)) | (int64(uint64(F)>>(uint(h)%64))&g | int64(uint64(F)>>(uint(f)%64))&e | (int64(uint64(F)>>(uint(d)%64))&c | int64(uint64(F)>>(uint(b)%64))))
			G = *(*int64)(unsafe.Add(a, uint32(j)+96))
			*(*int64)(unsafe.Add(a, uint32(i)+96)) = G<<(uint(b)%64) | G&c<<(uint(d)%64) | (G&e<<(uint(f)%64) | G&g<<(uint(h)%64)) | (int64(uint64(G)>>(uint(h)%64))&g | int64(uint64(G)>>(uint(f)%64))&e | (int64(uint64(G)>>(uint(d)%64))&c | int64(uint64(G)>>(uint(b)%64))))
			H = *(*int64)(unsafe.Add(a, uint32(j)+104))
			*(*int64)(unsafe.Add(a, uint32(i)+104)) = H<<(uint(b)%64) | H&c<<(uint(d)%64) | (H&e<<(uint(f)%64) | H&g<<(uint(h)%64)) | (int64(uint64(H)>>(uint(h)%64))&g | int64(uint64(H)>>(uint(f)%64))&e | (int64(uint64(H)>>(uint(d)%64))&c | int64(uint64(H)>>(uint(b)%64))))
			I = *(*int64)(unsafe.Add(a, uint32(j)+112))
			*(*int64)(unsafe.Add(a, uint32(i)+112)) = I<<(uint(b)%64) | I&c<<(uint(d)%64) | (I&e<<(uint(f)%64) | I&g<<(uint(h)%64)) | (int64(uint64(I)>>(uint(h)%64))&g | int64(uint64(I)>>(uint(f)%64))&e | (int64(uint64(I)>>(uint(d)%64))&c | int64(uint64(I)>>(uint(b)%64))))
			J = *(*int64)(unsafe.Add(a, uint32(j)+120))
			*(*int64)(unsafe.Add(a, uint32(i)+120)) = J<<(uint(b)%64) | J&c<<(uint(d)%64) | (J&e<<(uint(f)%64) | J&g<<(uint(h)%64)) | (int64(uint64(J)>>(uint(h)%64))&g | int64(uint64(J)>>(uint(f)%64))&e | (int64(uint64(J)>>(uint(d)%64))&c | int64(uint64(J)>>(uint(b)%64))))
			aw = 0
			for {
				Y = i + aw
				bv = *(*int64)(unsafe.Add(a, uint32(Y)))
				bw = *(*int64)(unsafe.Add(a, uint32(Y+72)))
				al = *(*int64)(unsafe.Add(a, uint32(Y+112)))
				bq = 8
				am = *(*int64)(unsafe.Add(a, uint32(Y+bq)))
				*(*int64)(unsafe.Add(a, uint32(Y+128))) = bv + (bw + (base.I64_rotl(al, int64(45)) ^ base.I64_rotl(al, int64(3)) ^ int64(uint64(al)>>6))) + (base.I64_rotl(am, int64(63)) ^ base.I64_rotl(am, int64(56)) ^ int64(uint64(am)>>7))
				br = aw + bq
				if br != 512 {
					aw = br
					continue
				}
				break
				break
			}
			ax = 0
			an = aj
			ao = af
			ap = ai
			aq = ah
			ar = ag
			as = ad
			at = ak
			au = ae
			ab = ax
			V = an
			Z = ao
			W = ap
			aZ = aq
			T = ar
			a0 = as
			U = at
			X = au
			for {
				bx = *(*int64)(unsafe.Add(a, uint32(ab+i)))
				by = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[67])))
				a1 = bx + (by + (a0 + (X ^ (X^Z)&T) + (base.I64_rotl(T, int64(50)) ^ base.I64_rotl(T, int64(46)) ^ base.I64_rotl(T, int64(23)))))
				a2 = a1 + (base.I64_rotl(U, int64(36)) ^ base.I64_rotl(U, int64(30)) ^ base.I64_rotl(U, int64(25)) + (U&(V^W) ^ V&W))
				a3 = a1 + aZ
				bs = ab + 8
				if bs != 640 {
					ax = bs
					an = U
					ao = T
					ap = V
					aq = W
					ar = a3
					as = X
					at = a2
					au = Z
					ab = ax
					V = an
					Z = ao
					W = ap
					aZ = aq
					T = ar
					a0 = as
					U = at
					X = au
					continue
				}
				break
				break
			}
			a4 = ad + X
			a5 = ae + Z
			a6 = T + af
			a7 = a3 + ag
			a8 = W + ah
			a9 = V + ai
			ba = U + aj
			bb = ak + a2
			bt = bp - 16
			if bt != 0 {
				j = j + 128
				ad = a4
				ae = a5
				af = a6
				ag = a7
				ah = a8
				ai = a9
				aj = ba
				ak = bb
				bp = bt
				continue
			}
			break
			break
		}
		bc = a4
		bd = a5
		be = a6
		bf = a7
		bg = a8
		bh = a9
		bi = ba
		bj = bb
	} else {
		bc = aR
		bd = aS
		be = aT
		bf = aU
		bg = aV
		bh = aW
		bi = aX
		bj = aY
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = be
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	m.G0 = i + 640
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	*(*int64)(unsafe.Add(a, uint32(l1))) = K<<(uint(k)%64) | K&l<<(uint(n)%64) | (K&o<<(uint(p)%64) | K&q<<(uint(r)%64)) | (int64(uint64(K)>>(uint(r)%64))&q | int64(uint64(K)>>(uint(p)%64))&o | (int64(uint64(K)>>(uint(n)%64))&l | int64(uint64(K)>>(uint(k)%64))))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = L<<(uint(k)%64) | L&l<<(uint(n)%64) | (L&o<<(uint(p)%64) | L&q<<(uint(r)%64)) | (int64(uint64(L)>>(uint(r)%64))&q | int64(uint64(L)>>(uint(p)%64))&o | (int64(uint64(L)>>(uint(n)%64))&l | int64(uint64(L)>>(uint(k)%64))))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = N<<(uint(k)%64) | N&l<<(uint(n)%64) | (N&o<<(uint(p)%64) | N&q<<(uint(r)%64)) | (int64(uint64(N)>>(uint(r)%64))&q | int64(uint64(N)>>(uint(p)%64))&o | (int64(uint64(N)>>(uint(n)%64))&l | int64(uint64(N)>>(uint(k)%64))))
	O = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = O<<(uint(k)%64) | O&l<<(uint(n)%64) | (O&o<<(uint(p)%64) | O&q<<(uint(r)%64)) | (int64(uint64(O)>>(uint(r)%64))&q | int64(uint64(O)>>(uint(p)%64))&o | (int64(uint64(O)>>(uint(n)%64))&l | int64(uint64(O)>>(uint(k)%64))))
	P = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = P<<(uint(k)%64) | P&l<<(uint(n)%64) | (P&o<<(uint(p)%64) | P&q<<(uint(r)%64)) | (int64(uint64(P)>>(uint(r)%64))&q | int64(uint64(P)>>(uint(p)%64))&o | (int64(uint64(P)>>(uint(n)%64))&l | int64(uint64(P)>>(uint(k)%64))))
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = Q<<(uint(k)%64) | Q&l<<(uint(n)%64) | (Q&o<<(uint(p)%64) | Q&q<<(uint(r)%64)) | (int64(uint64(Q)>>(uint(r)%64))&q | int64(uint64(Q)>>(uint(p)%64))&o | (int64(uint64(Q)>>(uint(n)%64))&l | int64(uint64(Q)>>(uint(k)%64))))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = R<<(uint(k)%64) | R&l<<(uint(n)%64) | (R&o<<(uint(p)%64) | R&q<<(uint(r)%64)) | (int64(uint64(R)>>(uint(r)%64))&q | int64(uint64(R)>>(uint(p)%64))&o | (int64(uint64(R)>>(uint(n)%64))&l | int64(uint64(R)>>(uint(k)%64))))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = S<<(uint(k)%64) | S&l<<(uint(n)%64) | (S&o<<(uint(p)%64) | S&q<<(uint(r)%64)) | (int64(uint64(S)>>(uint(r)%64))&q | int64(uint64(S)>>(uint(p)%64))&o | (int64(uint64(S)>>(uint(n)%64))&l | int64(uint64(S)>>(uint(k)%64))))
	return l1
}
func Fn8849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, aa, h, C, D, E, s, F, t, d, o, G, f, i, u, ab int32
	var ac, H, v, I, ad, J, K, ae, L, N, af, ag, ah, e, O, w int32
	var P, ai, Q, aj, R, ak, b, c, p, g, j, k, al, am, an, x int32
	var S, T, U, l, ao, ap, aq, V, y, W, X, q, r, z, A, Y int32
	var Z, n int32
	var ar, as, at, au int64
	B = 0
	aa = m.G0
	h = aa - 16
	m.G0 = h
	if l1 == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = D + 1
	s = E + int32(uint32(l2+9)>>3)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	if l2 != 0 {
		goto h
	}
i:
	n = 0
b:
	m.G0 = h + 16
	return n
g:
	n = 1
	goto b
h:
	F = 4
	t = E
	d = l1
	o = l3
	G = s
	f = B
	i = s
	u = F
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u&ab != 0 {
		goto k
	}
	H = i - D
	if uint32(C) <= uint32(H) {
		goto l
	}
	L = 12
	N = o + 84
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	ag = *(*int32)(unsafe.Add(a, uint32(af*L)+uint32(_consts[68])))
	m.T0[ag].(func(*base.Module, int32, int32, int32, int32))(m, d, o, C-H, h+L)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == 0 {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if aj != 1 {
		goto n
	}
	R = 1
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	switch ak {
	case 0, 246:
		c = e
		p = R
		g = 116
		j = e
		goto f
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
	case 10, 14:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 15, 253, 254:
		goto B
	case 16:
		goto C
	default:
	case 242, 249, 250, 251, 252:
		goto D
	case 247:
		goto E
	case 248:
		goto F
	case 255:
		goto G
	}
	b = 129
a:
	c = e
	p = R
	g = b
	j = e
f:
	if p&1 == 0 {
		l = j
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[70]))
	if k == 0 {
		l = j
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if al == 6 {
		goto H
	}
	x = c
	S = c - i
I:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T != g {
		goto J
	}
K:
	as = *(*int64)(unsafe.Add(a, uint32(k)+1304))
	*(*int64)(unsafe.Add(a, uint32(k)+1304)) = as + base.I64_extend_i32_u(S)
	l = x
d:
	if (base.B2i32(l5 == 0)|(p^-1))&1 != 0 {
		goto L
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if ao == 6 {
		goto M
	}
	V = c - i
	y = c
N:
	W = *(*int32)(unsafe.Add(a, uint32(l5)))
	if W != g {
		goto O
	}
P:
	au = *(*int64)(unsafe.Add(a, uint32(l5)+1304))
	*(*int64)(unsafe.Add(a, uint32(l5)+1304)) = au + base.I64_extend_i32_u(V)
	q = c
	r = y
e:
	z = 1
	A = u << (uint(z) % 32) & 254
	if uint32(A) <= uint32(z) {
		goto Q
	}
	Y = A
R:
	Z = d + 16
	if uint32(Z) < uint32(l1+l2<<(uint(F)%32)) {
		t = t + base.B2i32(A == 0)
		d = Z
		o = o + 96
		G = q
		f = f + 1
		i = r
		u = Y
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	c = G
	p = ac
	g = 109
	j = i
	goto f
l:
	if f != 0 {
		goto S
	}
T:
	K = 0
	Fn8924(m, K, 2, 8888740, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	n = 1
	goto b
S:
	v = l1
	I = f
U:
	Fn11796(m, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	J = I - 1
	if J != 0 {
		v = v + 16
		I = J
		goto U
	}
	goto T
c:
	return 0
m:
	O = 1
	if f == 0 {
		n = O
		goto b
	}
	w = l1
	P = f
V:
	Fn11796(m, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	Q = P - 1
	if Q != 0 {
		w = w + 16
		P = Q
		goto V
	}
	n = O
	goto b
n:
	q = e
	r = e
	goto e
G:
	b = 128
	goto a
D:
	b = 125
	goto a
F:
	b = 127
	goto a
E:
	b = 126
	goto a
C:
	b = 110
	goto a
B:
	b = 124
	goto a
A:
	b = 120
	goto a
z:
	b = 122
	goto a
y:
	b = 121
	goto a
x:
	b = 119
	goto a
w:
	b = 113
	goto a
v:
	b = 115
	goto a
u:
	b = 123
	goto a
t:
	b = 109
	goto a
s:
	b = 118
	goto a
r:
	b = 117
	goto a
q:
	b = 114
	goto a
p:
	b = 112
	goto a
o:
	b = 111
	goto a
H:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	x = j
	S = an
	goto I
J:
	U = k + g<<3
	ar = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = ar + 1
	if T == 162 {
		l = x
		goto d
	}
	goto K
L:
	q = c
	r = l
	goto e
M:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	V = aq
	y = l
	goto N
O:
	X = l5 + 8 + g<<3
	at = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = at + 1
	if W == 162 {
		q = c
		r = y
		goto e
	}
	goto P
Q:
	Y = z
	goto R
}
func Fn9230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, ag, b, e, z, ah, p, h, A, f, i, j, ai, c, aj int32
	var B, C, ak, al, D, E, am, F, q, an, G, ao, ap, aq, ar, r int32
	var s, H, as, at, l, I, au, av, aw, J, K, ax, ay, L, az, N int32
	var aA, aB, aC, aD, O, aE, k, aF, P, aG, aH, aI, aJ, g, aK, aL int32
	var Q, t, R, aM, aN, S, aO, T, U, u, V, aP, aQ, W, aR, X int32
	var v, Y, Z, aS, aT, aU, aV, aa, aW, ab, aX, aY, ac, w, aZ, a0 int32
	var n, a1, a2, o, x, a3, a4, ad, a5, a6, a7, d, y, a8 int32
	_, _, _ = ao, aG, aS
	ae = m.G0
	m.G0 = ae - 32
	af = m.G0
	if af < 0 {
		goto q
	}
	if l1&40 == 0 {
		goto r
	}
s:
	b = l0
	e = l1
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z != 0 {
		goto u
	}
	p = 0
v:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h&32 == 0 {
		goto w
	}
x:
	f = 1
g:
	i = 1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	switch int32(uint32(j)>>(uint(i)%32)) & 3 {
	case 0:
		c = e
		goto h
	case 1:
		goto y
	default:
		d = i
	}
b:
	y = d
i:
	a8 = m.G0
	m.G0 = a8 + 32
	return y
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if ag&4 != 0 {
		d = 1
		goto b
	}
	goto s
z:
	if f == 0 {
		goto j
	}
	if j&96 != 64 {
		goto j
	}
	al = j | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(al)
	y = 0
	goto i
u:
	ah = *(*int32)(unsafe.Add(a, uint32(z)+16))
	p = ah
	goto v
w:
	A = int32(uint32(e)>>2) & 1
	if e&8 == 0 {
		f = A
		goto g
	}
	if h&512 == 0 {
		f = A
		goto g
	}
	goto x
h:
	aj = (j+2)&6 | j&65529
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(aj)
	if c&40 != 8 {
		goto d
	}
	if c&3 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if ak&4 == C {
		b = B
		e = c&-106 | 65
		goto t
	}
	d = i
	goto b
y:
	if e&32 == 0 {
		d = i
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ai != 0 {
		d = i
		goto b
	}
	c = e | 8
	goto h
d:
	goto z
j:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D <= h {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if E == 0 {
		r = F
		s = h
		goto k
	}
	q = F
B:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an == 0 {
		r = q
		s = h
		goto k
	}
	G = 0
	ao = Fn9231(m, b, G, G, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	r = ar
	s = aq
k:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s & 2147483647
	H = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if H == 0 {
		goto C
	}
	as = m.T0[H].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = as
l:
	if c&8 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto e
	}
	Fn11499(m, I)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if c&64 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11497(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
e:
	J = 1
	if c&J == 0 {
		g = J
		goto c
	}
	if f != 0 {
		goto m
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if K&96 != 64 {
		goto m
	}
	ax = K & 65497
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = Fn27885(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if L != 0 {
		goto D
	}
	N = l
E:
	y = N
	goto i
A:
	if E == 0 {
		l = D
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	q = am
	goto B
a:
	return 0
C:
	l = 0
	goto l
c:
	if c&2 == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aK != 0 {
		goto F
	}
G:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != 0 {
		goto H
	}
I:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U != 0 {
		goto J
	}
K:
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if Y == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z == 0 {
		goto f
	}
	aS = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, v, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aU != 0 {
		goto L
	}
M:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto o
	}
	Fn11516(m, aa)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aX&1 != 0 {
		goto N
	}
	Fn9438(m, ab)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
o:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w != 0 {
		goto O
	}
	n = ac
P:
	if c&16 == 0 {
		o = n
		goto p
	}
	if n&1 == 0 {
		o = n
		goto p
	}
	Fn11318(m, 25636484, 7242, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	o = a2
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x != 0 {
		goto Q
	}
	ad = o
R:
	if ad&1 != 0 {
		goto S
	}
	Fn9438(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
n:
	if p == 0 {
		d = g
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	Fn11497(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = g
	goto b
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA != 0 {
		goto T
	}
U:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	O = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, base.B2i32(f == 0))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if O != 0 {
		goto V
	}
	k = l
W:
	if f != 0 {
		g = k
		goto c
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if aF&96 != 32 {
		g = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if P == 0 {
		g = k
		goto c
	}
	aG = Fn27885(m, P)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	aJ = aI & 65439
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(aJ)
	g = k
	goto c
D:
	N = L
	goto E
T:
	Fn7618(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto U
V:
	k = O
	goto W
F:
	Fn7618(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto G
H:
	t = Q
X:
	R = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if R != 0 {
		goto Y
	}
	S = t
Z:
	Fn9157(m, S)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != 0 {
		t = T
		goto X
	}
	goto I
Y:
	Fn11499(m, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = aN
	goto Z
J:
	u = U
aa:
	V = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if V != 0 {
		goto ab
	}
	W = u
ac:
	Fn9157(m, W)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X != 0 {
		u = X
		goto aa
	}
	goto K
ab:
	Fn11499(m, V)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = aQ
	goto ac
L:
	Fn11796(m, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto M
N:
	Fn27978(m, ab)
	a = m.M
	goto o
O:
	if ac&1 != 0 {
		goto ad
	}
	Fn9438(m, w)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	n = a0
	goto P
ad:
	Fn27978(m, w)
	a = m.M
	goto ae
Q:
	if o&1 != 0 {
		goto af
	}
	Fn9438(m, x)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	ad = a4
	goto R
af:
	Fn27978(m, x)
	a = m.M
	goto ag
S:
	Fn27978(m, b)
	a = m.M
	goto n
}
func Fn9890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, d, c, ag, h, ah, ai, i, aj, j, k, ak, y, l, n int32
	var o, z, A, B, p, C, q, al, D, E, am, r, an, ao, s, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, F, az, G, aA, H, aB, aC int32
	var aD, aE, aF, aG, I, aH, J, aI, K, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, L, aS, N, aT, O, aU, aV, f, aW, aX, P, t, u, v int32
	var Q, g, R, aY, aZ, S, a0, T, U, w, x, V, W, a1, e, X int32
	var Y, Z, aa, a2, a3, a4, a5, ab, a6, a7, a8, a9, ba, bb, bc, ac int32
	var bd, be, bf, bg, bh, bi, bj, bk, ad, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, ae, bA, bB, bC, bD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = at, aB, aE, aJ, aM, aU, a6, a9, bd, bf, br, bx, bB
	af = m.G0
	b = af - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag != 256 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ah != 64 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ai != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if i == j {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != ak {
		goto e
	}
	y = 16
	l = 0
	if k == l {
		q = l
		goto h
	}
	n = i + y
	o = j + y
	z = k
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A == B {
		goto o
	}
	q = A - B
h:
	if q == 0 {
		goto g
	}
e:
	Fn9907(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch D - 512 {
	case 0:
		goto p
	case 1, 2:
		goto q
	case 3:
		goto r
	default:
	}
	if D != 129 {
		goto i
	}
	f = 0
	aW = m.G0
	m.G0 = aW - 32
	aX = m.G0
	if aX < f {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P == 0 {
		goto t
	}
	t = f
	u = c + 12
	v = P
	Q = f
u:
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g != 0 {
		goto v
	}
	w = t
	x = v
w:
	V = Q + 1
	if uint32(V) < uint32(x) {
		t = w
		u = u + 4
		v = x
		Q = V
		goto u
	}
	W = w
x:
	a1 = m.G0
	m.G0 = a1 + 32
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if W != 0 {
		goto y
	}
	if e == 256 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(b) <= uint32(bh) {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9904(m, b, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn9905(m, bi, b, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	if l2 != 0 {
		goto A
	}
	ad = l0
B:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	Fn9916(m, ad, c, b, bl, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bn)
c:
	m.G0 = b + 48
	return
b:
	Fn9876(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bq = *(*int32)(unsafe.Add(a, _consts[74]))
	br = Fn9919(m, b+24, c, 1, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(b) <= uint32(bt) {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9904(m, b, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9905(m, bu, b, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn9910(m, bq)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bz&65534 == 64 {
		goto C
	}
	ae = 4
D:
	bA = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	*(*int32)(unsafe.Add(a, _consts[75])) = bA
	bB = Fn9900(m, l0, 22, b+24, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
j:
	Fn11865(m, 64, 8783092, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11865(m, 64, 8534630, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	p = 1
	C = z - p
	if C != 0 {
		n = n + p
		o = o + p
		z = C
		goto n
	}
	q = l
	goto h
a:
	return
q:
	aL = *(*int32)(unsafe.Add(a, _consts[74]))
	aM = Fn9911(m, l0, c, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(b) <= uint32(aO) {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9904(m, b, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn9905(m, aP, b, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = Fn9910(m, aL)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+27)) = uint8(N)
	aT = 24
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	O = 0
	aU = Fn9860(m, O, 137, b, O)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
d:
	aD = *(*int32)(unsafe.Add(a, _consts[74]))
	aE = Fn9909(m, l0, c, 1, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn9920(m, b, d, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	I = Fn9910(m, aD)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(I)+27)) = uint8(J)
	aI = 23
	*(*uint8)(unsafe.Add(a, uint32(I)+24)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	K = 0
	aJ = Fn9860(m, K, 137, b, K)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
r:
	as = *(*int32)(unsafe.Add(a, _consts[74]))
	at = Fn9919(m, l0, c, 1, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(b) <= uint32(av) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9904(m, b, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn9905(m, aw, b, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = Fn9910(m, as)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+27)) = uint8(G)
	aA = 25
	*(*uint8)(unsafe.Add(a, uint32(F)+24)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	H = 0
	aB = Fn9860(m, H, 137, b, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if am != 256 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(E)+8))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if an != 64 {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ao != 6 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ap != 7 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(s+19)))
	if aq^1112493127|(ar^1397506370) != 0 {
		goto d
	}
	goto i
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	W = f
	goto x
v:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if aY != 129 {
		goto E
	}
	S = Fn9915(m, R)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(S)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = S
	U = a0
F:
	w = base.B2i32((t|T)&65535 != 0)
	x = U
	goto w
E:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	T = aZ
	U = v
	goto F
y:
	switch e - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto k
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto j
	default:
	}
	if 3 <= uint32(e-768) {
		goto G
	}
k:
	X = e
	Y = d
H:
	Z = X & 65535
	switch Z - 512 {
	case 0, 1, 3:
		goto l
	case 2:
		goto m
	default:
	}
	switch Z - 768 {
	case 0, 2:
		goto l
	case 1:
		goto m
	default:
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(b) <= uint32(a4) {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[73]))
	ab = 1
	a6 = Fn9913(m, b, d, ab, ab)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn9905(m, a5, b, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn9860(m, b, 140, b, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
G:
	if e != 256 {
		goto j
	}
	goto k
I:
	Fn11865(m, 64, 8675871, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto I
l:
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	X = a2
	Y = aa
	goto H
z:
	bb = Fn9906(m, b+24, d, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == -1 {
		goto J
	}
	bf = Fn9900(m, b, 31, b+24, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto f
J:
	ac = 0
	bd = Fn9908(m, b, d, ac, ac)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto f
A:
	ad = 0
	goto B
C:
	ae = 20
	goto D
}
func Fn9946(m *base.Module, l0 int32) int32 {
	a := m.M
	var aI, g, t, x, y, aJ, W, o, X, aK, aL, aM, aN, Y, h, u int32
	var aO, aP, Z, v, aQ, aR, aa, aS, ab, aT, aU, ac, b, i, ad, z int32
	var ae, A, B, aV, af, aW, e, aX, aY, C, D, j, aZ, ag, E, F int32
	var G, ah, ai, aj, H, ak, I, a0, al, am, J, K, an, a1, ao, a2 int32
	var ap, L, aq, N, a3, k, a4, ar, as, O, P, at, a5, au, a6, av int32
	var Q, aw, R, a7, S, ax, ay, a8, a9, l, ba, T, c, U, p, bb int32
	var bc, bd, be, bf, bg, bh, bi, q, bj, bk, bl, bm, bn, d, V, bo int32
	var bp, bq, br, bs, bt, f, az, bu, bv, bw, bx, by, r, aA, bz, aB int32
	var bA, n, aC, bB, aD, bC, w, bD, aE, bE, aF, bF, bG, s, aG, bH int32
	var aH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP int64
	aI = m.G0
	g = aI - 32
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = x + 16
	aJ = Fn27955(m, y)
	a = m.M
	W = Fn27943(m, y, 92, aJ+1)
	a = m.M
	if W == 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = o&-8 + 24
	if t&1 != 0 {
		goto s
	}
	aM = Fn9485(m, X)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = 22
	h = aM
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	u = h + 16
	if o != 0 {
		goto u
	}
v:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(o+u))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = W - aP - 16
	if Z != 0 {
		goto w
	}
x:
	aS = *(*int32)(unsafe.Add(a, _consts[76]))
	ab = m.T0[aS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = aU
	b = ab
	i = ab
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	if ac&-256 != 2147483392 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[77]))
	if ad != 0 {
		e = ad
		goto g
	}
	z = 0
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	if ae == z {
		e = z
		goto g
	}
	A = ae
z:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B != 0 {
		goto A
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if af != 0 {
		A = af
		goto z
	}
	e = z
g:
	if e == 0 {
		goto l
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aX&64 == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	C = 9173837
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	if b == D {
		l = C
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if j == aZ {
		goto E
	}
F:
	if uint32(j) < 2 {
		goto h
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(j+b)+14)))
	if a0 == 24412 {
		l = C
		goto c
	}
	if j == 3 {
		goto G
	}
	k = j
H:
	if 4 <= uint32(k) {
		goto I
	}
	if k == 2 {
		goto J
	}
	S = k
K:
	if uint32(S) < 3 {
		goto h
	}
	ax = S
L:
	ay = ax + b
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+13)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+15))))
	if a8^26972|(a9^115) != 0 {
		goto h
	}
M:
	l = 9173789
c:
	Fn11863(m, 8192, l, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 24 {
		goto N
	}
	if T&-2 != 4 {
		goto i
	}
	if t&1 != 0 {
		goto i
	}
	c = b + 16
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T == 4 {
		goto O
	}
	q = 0
	if U|32 != 102 {
		d = q
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bj|32 != 97 {
		d = q
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bk|32 != 108 {
		d = q
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bl|32 != 115 {
		d = q
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bm|32 != 101 {
		d = q
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[80]))
	d = bn
b:
	V = d
m:
	if V != 0 {
		goto d
	}
i:
	bo = *(*int32)(unsafe.Add(a, _consts[81]))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bp&1 != 0 {
		goto P
	}
	bs = Fn9460(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	f = bs
Q:
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bP
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	az = Fn11283(m, bo, b, g+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if az == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	s = bw
e:
	if i == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aG&64 != 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = bH - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto f
	}
	if aG&128 != 0 {
		goto S
	}
	Fn9438(m, i)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
f:
	m.G0 = g + 32
	return s
r:
	ac = t
	b = x
	i = 0
	goto y
s:
	aK = Fn9436(m, X)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		Y = 150
		h = aK
		goto t
	}
a:
	return 0
u:
	base.MemoryCopy(m, u, y, o)
	goto v
w:
	v = u
T:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aR)
	aa = v + 1
	if uint32(aa) < uint32(u+Z) {
		v = aa
		goto T
	}
	goto x
U:
	aW = *(*int32)(unsafe.Add(a, uint32(B)+104))
	e = aW
	goto g
A:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aV != 1 {
		goto U
	}
	goto B
C:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
	goto D
E:
	ag = 16
	E = 0
	if j == E {
		I = E
		goto n
	}
	F = b + ag
	G = D + ag
	ah = j
V:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ai == aj {
		goto W
	}
	I = ai - aj
n:
	if I == 0 {
		l = C
		goto c
	}
	goto F
W:
	H = 1
	ak = ah - H
	if ak != 0 {
		F = F + H
		G = G + H
		ah = ak
		goto V
	}
	I = E
	goto n
G:
	al = b + 16
	am = 8483757
	if al == am {
		goto X
	}
	J = al
	K = am
	an = 3
Y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[82]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[82]))))
	if ao == ap {
		goto Z
	}
	N = ao - ap
o:
	if N == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = a3
	goto H
X:
	N = 0
	goto o
ab:
	N = 0
	goto o
Z:
	L = 1
	aq = an - L
	if aq != 0 {
		J = J + L
		K = K + L
		an = aq
		goto Y
	}
	goto ab
aa:
	l = 9173740
	goto c
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(k+b)+12))
	if a4 != 1952803932 {
		ax = k
		goto L
	}
	l = 9173740
	goto c
J:
	ar = b + 16
	as = 8534897
	if ar == as {
		goto ac
	}
	O = ar
	P = as
	at = 2
ad:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[82]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[82]))))
	if au == av {
		goto ae
	}
	R = au - av
p:
	if R == 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = a7
	goto K
ac:
	R = 0
	goto p
af:
	R = 0
	goto p
ae:
	Q = 1
	aw = at - Q
	if aw != 0 {
		O = O + Q
		P = P + Q
		at = aw
		goto ad
	}
	goto af
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	Fn11863(m, 2, 9160131, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aA&64 != 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = bz - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto j
	}
	if aA&128 != 0 {
		goto ag
	}
	Fn9438(m, r)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto ah
	}
ai:
	w = 0
	if t&1 != 0 {
		s = w
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bD == 0 {
		s = w
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bE - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		s = w
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	s = w
	goto e
N:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bK = *(*int64)(unsafe.Add(a, uint32(b+24)))
	bL = *(*int64)(unsafe.Add(a, uint32(b+32)))
	if bJ^5497013113154920287|(bK^6869199174917640773)|(bL^6872304213117257295) != 0 {
		goto i
	}
	goto d
O:
	p = 0
	switch U - 78 {
	case 0, 32:
		goto aj
	default:
		d = p
		goto b
	case 6, 38:
	}
ak:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bf|32 != 114 {
		d = p
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bg|32 != 117 {
		d = p
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bh|32 != 101 {
		d = p
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[83]))
	V = bi
	goto m
aj:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bb|32 != 117 {
		goto q
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bc|32 != 108 {
		goto q
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bd|32 == 108 {
		be = *(*int32)(unsafe.Add(a, _consts[84]))
		V = be
		goto m
	}
q:
	if U != 84 {
		d = p
		goto b
	}
	goto ak
P:
	bq = Fn9436(m, 32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = bq
	goto Q
al:
	Fn9438(m, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
R:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bv&1 == 0 {
		goto al
	}
	Fn27978(m, f)
	a = m.M
	goto d
ag:
	Fn27978(m, r)
	a = m.M
	goto j
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aC&64 != 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = bB - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto k
	}
	if aC&128 != 0 {
		goto am
	}
	Fn9438(m, n)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto ai
am:
	Fn27978(m, n)
	a = m.M
	goto k
S:
	Fn27978(m, i)
	a = m.M
	goto f
}
func Fn10098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, Z, b, q, w, x, y, z, A, B, i, r, e, n, p, aa int32
	var ab, ac, ad, ae, C, af, D, ag, s, ah, ai, aj, ak, al, E, am int32
	var t, an, ao, ap, aq, ar, as, at, au, h, g, j, av, k, aw, F int32
	var G, ax, H, I, ay, az, aA, J, c, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, K, aO, L, aP, N, aQ, O, aR, aS, aT int32
	var f, l, aU, P, Q, aV, R, S, aW, aX, aY, T, d, aZ, a0, a1 int32
	var a2, a3, a4, a5, U, a6, V, a7, W, a8, u, X, Y, a9, ba, bb int32
	var o int32
	var bc, bd, be, bf, bg int64
	_, _, _ = aE, aK, a2
	v = 0
	Z = m.G0
	b = Z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == v {
		goto p
	}
	w = 1
	if q&w == 0 {
		goto q
	}
	x = q & -2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		o = w
		goto e
	}
	z = x + 8
	A = z
	B = z + y<<2
r:
	i = 0
	r = A
s:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if int32(uint32(n)>>(uint(p)%32))&1 != 0 {
		goto l
	}
	if n&29360128 == 0 {
		goto m
	}
	if p != 8 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bc = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	ad = Fn10066(m, aa, b+8, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto l
	}
	if l2 == 0 {
		goto n
	}
d:
	aT = m.G0
	f = aT - 32
	m.G0 = f
	bf = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bf
	l = Fn9850(m, f+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P == 10 {
		goto t
	}
	R = l1
	S = P
u:
	switch S&255 - 2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8, 9, 13, 15:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 14:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	default:
		T = 8710061
	}
K:
	d = T
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a2 = Fn9852(m, a1, f+28, f+24, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	Fn11871(m, 9034907, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&64 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	V = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto f
	}
	if U&128 != 0 {
		goto L
	}
	Fn9438(m, l)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	W = 32
	m.G0 = f + W
	Fn11796(m, b+W)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
M:
	o = 0
e:
	m.G0 = b + 48
	return o
p:
	o = 1
	goto e
q:
	A = l0 + 24
	B = l0 + 28
	goto r
N:
	Y = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if a9 == 0 {
		o = Y
		goto e
	}
	Fn11796(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bb
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bg
	o = Y
	goto e
g:
	X = r + 4
	if uint32(X) < uint32(B) {
		i = u
		r = X
		goto s
	}
	goto N
h:
	h = m.G0
	g = h + -64
	m.G0 = g
	bd = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bd
	j = Fn9850(m, h+-16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = be
	k = Fn9850(m, h+-24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F == 10 {
		goto O
	}
	H = l1
	I = F
P:
	switch I&255 - 2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8, 9, 13, 15:
		goto Y
	case 10:
		goto Z
	case 11:
		goto aa
	case 12:
		goto ab
	case 14:
		goto ac
	case 16:
		goto ad
	case 17:
		goto ae
	default:
		J = 8710061
	}
af:
	c = J
c:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = Fn9852(m, aD, h+-4, h+-8, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = Fn9852(m, aJ, h+-4, h+-8, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+-48))) = aI
	*(*int32)(unsafe.Add(a, uint32(h+-40))) = k
	aM = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(h+-44))) = aM
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	Fn11871(m, 8668014, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if K&64 != 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	L = aO - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto i
	}
	if K&128 != 0 {
		goto ag
	}
	Fn9438(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N&64 != 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	O = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto j
	}
	if N&128 != 0 {
		goto ah
	}
	Fn9438(m, k)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
j:
	m.G0 = g - -64
	Fn11796(m, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto M
ai:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if E&65280 != 0 {
		goto aj
	}
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ap = Fn10058(m, ao, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto al
	}
	as = Fn11682(m, b+32, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if as != 0 {
		u = i
		goto g
	}
	goto h
o:
	u = e
	goto g
k:
	if i != 0 {
		goto ai
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if D&65280 != 0 {
		goto am
	}
an:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aj = Fn10058(m, ai, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto d
	}
	goto o
ao:
	if n&32 == 0 {
		goto d
	}
	if p != 4 {
		goto d
	}
	goto k
l:
	if i == 0 {
		goto o
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if af == 0 {
		u = i
		goto g
	}
	goto h
n:
	if n&112 != 0 {
		goto k
	}
	C = 12
	if n&C == C {
		goto k
	}
	goto d
m:
	if l2 != 0 {
		goto ao
	}
	if p == 1 {
		goto d
	}
	goto n
a:
	return 0
am:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
	goto an
aj:
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	goto ak
al:
	Fn11796(m, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
ad:
	J = 8704188
	goto af
R:
	c = 8779819
	goto c
Q:
	c = 8799752
	goto c
Y:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	c = 8493834
	goto c
ac:
	c = 8894789
	goto c
ab:
	c = 8890053
	goto c
V:
	c = 8414624
	goto c
aa:
	c = 8837936
	goto c
Z:
	c = 8838188
	goto c
X:
	c = 8868385
	goto c
U:
	c = 8757634
	goto c
T:
	c = 8493975
	goto c
S:
	c = 8459706
	goto c
W:
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c = aA + 16
	goto c
O:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	I = ax
	goto P
ag:
	Fn27978(m, j)
	a = m.M
	goto i
ah:
	Fn27978(m, k)
	a = m.M
	goto j
I:
	T = 8704188
	goto K
w:
	d = 8779819
	goto b
v:
	d = 8799752
	goto b
D:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d = 8493834
	goto b
H:
	d = 8894789
	goto b
G:
	d = 8890053
	goto b
A:
	d = 8414624
	goto b
F:
	d = 8837936
	goto b
E:
	d = 8838188
	goto b
C:
	d = 8868385
	goto b
z:
	d = 8757634
	goto b
y:
	d = 8493975
	goto b
x:
	d = 8459706
	goto b
B:
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	d = aY + 16
	goto b
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aV
	goto u
L:
	Fn27978(m, l)
	a = m.M
	goto f
}
func Fn10288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, e, ae, o, B, C, af, j, l, D, E, F, G, b, p, H int32
	var ag, ah, ai, aj, q, ak, I, al, J, am, an, f, ao, K, L, ap int32
	var N, aq, ar, as, r, at, O, au, P, av, aw, ax, Q, ay, R, az int32
	var aA, aB, aC, s, aD, S, aE, T, aF, aG, aH, aI, g, aJ, aK, aL int32
	var aM, aN, U, aO, aP, c, h, aQ, V, aR, aS, aT, aU, t, aV, d int32
	var aW, aX, u, aY, aZ, v, a0, a1, a2, a3, a4, W, a5, w, a6, k int32
	var a7, n, a8, x, a9, ba, y, X, bb, i, bc, Y, bd, be, bf, bg int32
	var z, bh, Z, bi, aa, bj, bk, bl, bm, bn, A, bo, ab, bp, ac, bq int32
	var br, bs int32
	var bt int64
	ad = m.G0
	e = ad - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ae
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B == 12 {
		goto m
	}
	j = o
	l = B
n:
	D = l & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	b = j
	p = l
q:
	H = p & 255
	if H != 8 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if ap == K {
		goto s
	}
	N = 0
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, f, L+N, l0+aq, l1, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if at == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	P = au - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = ax - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto b
	}
	Fn11591(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bo == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	bp = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bp - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn11795(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bs + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	j = C
	l = af
	goto n
d:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bh == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bi - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn11795(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
h:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+8)) = 1
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aQ) < 2 {
		goto u
	}
	V = Fn11278(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aS&64 != 0 {
		t = V
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aT - 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	t = aU
i:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10287(m, t, aV, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aY == 0 {
		k = d
		goto j
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aZ == 10 {
		goto v
	}
	w = d
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a6
	k = w
j:
	bt = *(*int64)(unsafe.Add(a, uint32(u)))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(k))) = bt
	n = k
x:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + ba
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if X&65280 == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bb + 1
k:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = bc - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y == 0 {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if be&-1008 != 0 {
		goto b
	}
	Fn11207(m, i)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
o:
	c = j
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		c = F
		goto c
	}
	b = F
	p = G
	goto q
z:
	if uint32(p&255) <= 2 {
		goto A
	}
	Fn10286(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
r:
	if H != 6 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10284(m, b, ag, l0+ah, l1, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ak == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	J = al - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, am)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto b
	}
a:
	return 0
s:
	N = 16
	goto t
A:
	if l&255 != 10 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if az == 0 {
		goto e
	}
	aA = Fn10094(m, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aD == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aE - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
l:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH&6 == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 0
	goto b
e:
	g = Fn11253(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aK != 2 {
		c = b
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	U = aN - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		c = b
		goto c
	}
	Fn11314(m, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
u:
	t = h
	goto i
v:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a0 != 0 {
		goto B
	}
	W = v + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a5 == 0 {
		k = W
		goto j
	}
	w = W
	goto w
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a3 = Fn10099(m, d, u, 2, int32(uint32(a2)>>31), e+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = a3
	goto x
y:
	Fn11795(m, i)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, f, ab, q, B, C, ac, k, o, D, E, F, G, b, r, H int32
	var ad, ae, af, g, ag, ah, I, ai, aj, J, K, s, ak, al, am, t int32
	var an, ao, L, ap, N, aq, ar, as, O, at, au, av, aw, h, ax, ay int32
	var az, aA, aB, P, aC, aD, Q, aE, aF, c, i, aG, R, aH, aI, aJ int32
	var aK, u, aL, d, aM, S, T, aN, aO, l, aP, aQ, v, aR, aS, aT int32
	var aU, aV, U, aW, w, aX, e, aY, aZ, p, x, a0, V, a1, n, a2 int32
	var y, a3, a4, z, W, a5, j, a6, X, a7, a8, a9, ba, bb, bc, A int32
	var bd, Y, be, Z, bf, bg, bh int32
	aa = m.G0
	f = aa - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ab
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
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ai == 0 {
		goto r
	}
	J = I
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + K
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch ak {
	case 0:
		goto t
	default:
		t = s
	case 10:
		goto u
	}
f:
	Fn10285(m, g, J, t, l1, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	L = ao - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	Fn11591(m, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bd == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = be - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn11795(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
g:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bh + 56
l:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	o = ac
	goto m
c:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ba == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bb)+8)) = 1
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aG) < 2 {
		goto v
	}
	R = Fn11278(m, i)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aI&64 != 0 {
		u = R
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ - 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aK
h:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10291(m, u, l0+aL, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	T = l0 + S
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aN == 0 {
		goto w
	}
	l = T
x:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aP == 0 {
		e = d
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ == 10 {
		goto y
	}
	w = d
z:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	e = w
i:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aY == 10 {
		goto A
	}
	p = l
B:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if V&65280 == 0 {
		n = e
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
	n = e
j:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + a4
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if W&65280 == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	X = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a8&-1008 != 0 {
		goto b
	}
	Fn11207(m, j)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
n:
	c = k
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		c = F
		goto d
	}
	b = F
	r = G
	goto p
D:
	if uint32(r&255) <= 2 {
		goto E
	}
	Fn10286(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q)+8)))
	if aE != 0 {
		goto c
	}
	Fn10097(m, Q, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
q:
	if H != 6 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10284(m, b, l0+ad, l0+ae, l1, l0)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return 0
r:
	Fn10093(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = 25636024
	goto s
u:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	t = am + 8
	goto f
t:
	Fn10097(m, K, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = 25636024
	goto f
E:
	if o&255 != 10 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aq == 0 {
		goto e
	}
	ar = Fn10094(m, N)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O)+8)))
	if at == 0 {
		goto F
	}
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av&6 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	goto b
e:
	h = Fn11253(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if ay != 2 {
		c = b
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aB - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		c = b
		goto d
	}
	Fn11314(m, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
F:
	Fn10097(m, O, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto G
v:
	u = i
	goto h
w:
	Fn10097(m, S, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	l = 25636024
	goto x
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aR != 0 {
		goto H
	}
	U = v + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aW == 0 {
		e = U
		goto i
	}
	w = U
	goto z
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aU = Fn10099(m, d, l, 8, int32(uint32(aT)>>31), f+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = aU
	goto j
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	p = aZ + 8
	goto B
C:
	Fn11795(m, j)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, f, aw, ax, v, Q, R, ay, n, S, T, U, az, V, b, c int32
	var W, aA, aB, o, aC, p, aD, aE, h, aF, w, aG, aH, d, x, aI int32
	var aJ, aK, aL, i, X, aM, Y, aN, y, z, Z, aO, aa, A, ab, q int32
	var r, aP, ac, aQ, aR, ad, B, ae, C, s, af, aS, aT, aU, aV, aW int32
	var aX, D, aY, aZ, E, ag, a0, F, a1, ah, a2, a3, a4, G, ai, H int32
	var a5, a6, a7, g, a8, a9, I, ba, bb, bc, bd, be, aj, bf, J, bg int32
	var l, bh, t, bi, K, bj, bk, L, ak, bl, j, bm, bn, bo, bp, bq int32
	var br, bs, bt, e, bu, al, am, an, bv, N, ao, bw, u, bx, ap, by int32
	var bz, O, bA, aq, bB, ar, bC, bD, k, bE, as, bF, bG, bH, bI, P int32
	var bJ, at, bK, au, bL, bM, bN int32
	var bO, bP int64
	_, _ = aK, aV
	av = m.G0
	f = av - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + ax
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Q == 12 {
		goto p
	}
	n = v
	S = Q
q:
	T = S & 255
	if T != 8 {
		goto r
	}
	V = n
s:
	b = l0 + aw
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = aA + aB
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if W != aC {
		j = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 16 <= p {
		goto t
	}
	if p < 0 {
		goto u
	}
	if p&4 == 0 {
		j = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if a1&33554431 != 0 {
		goto v
	}
	ah = 0
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah
	ai = a2
x:
	H = c + ai
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a5 == 0 {
		j = c
		goto c
	}
	if G == 0 {
		g = H
		goto g
	}
	a6 = Fn10315(m, G, H, b, f+12, 0, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = a6
e:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bu == 0 {
		goto h
	}
	if e == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al&65280 == 0 {
		u = e
		goto i
	}
	if al&255 == 10 {
		goto y
	}
	N = e
z:
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bw + 1
	u = N
i:
	bP = *(*int64)(unsafe.Add(a, uint32(u)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = l0 + bx
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(ap))) = bP
h:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bA == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bB - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn11795(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	as = bE - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as == 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bG&-1008 != 0 {
		goto d
	}
	Fn11207(m, k)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = l0 + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if bJ == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bK - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11795(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
j:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bN + 56
c:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+24))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bn, b, bo+bp)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = bs
	goto e
g:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a8 == 0 {
		l = g
		goto k
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a9 == 10 {
		goto B
	}
	J = g
C:
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bg
	l = J
k:
	bO = *(*int64)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l))) = bO
	t = l
D:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bi == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + bk
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ak&65280 == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bl + 1
	goto b
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10314(m, n, a3, l1, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = 25636024
	goto e
p:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	n = R
	S = ay
	goto q
r:
	if T != 10 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if az != 8 {
		goto l
	}
	V = U + 8
	goto s
t:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	G = aD
	ai = p
	goto x
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aF) {
		goto E
	}
	d = c
	x = W
F:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aI != 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aJ&128 == 0 {
		goto m
	}
	aK = Fn11534(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto G
	}
H:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(af)+204))
	if aS != 0 {
		j = d
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aT&128 == 0 {
		j = d
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = Fn11284(m, aU, h, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aX == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aZ
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ag&65280 == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
	goto b
E:
	w = Fn11492(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if w == 0 {
		e = 25636024
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aH
	goto F
a:
	return 0
G:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(X) {
		goto I
	}
	y = i
J:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z+(Z|aO)<<2)))
	if aa == -1 {
		goto K
	}
	A = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab == h {
		C = A
		goto n
	}
	q = A
	r = ab
L:
	aP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aP != Z {
		goto f
	}
	if r == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ac != aQ {
		goto f
	}
	aR = Fn27942(m, r+16, h+16, ac)
	a = m.M
	if aR == 0 {
		C = q
		goto n
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ad == -1 {
		goto M
	}
	B = ad + z
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae != h {
		q = B
		r = ae
		goto L
	}
	C = B
n:
	s = C
o:
	if s != 0 {
		g = s
		goto g
	}
	goto H
I:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aM&64 == 0 {
		goto N
	}
O:
	Y = Fn11278(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	y = Y
	goto J
N:
	*(*int32)(unsafe.Add(a, uint32(i))) = X - 1
	goto O
K:
	s = 0
	goto o
M:
	s = 0
	goto o
v:
	ah = F
	goto w
B:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ba != 0 {
		goto P
	}
	aj = I + 8
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if bf == 0 {
		l = aj
		goto k
	}
	J = aj
	goto C
P:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bd = Fn10099(m, g, b, 2, int32(uint32(bc)>>31), f+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = bd
	goto D
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = am + 8
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	if bv == 0 {
		u = an
		goto i
	}
	N = an
	goto z
A:
	Fn11795(m, k)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, p, q, N, O, r, P, b, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, g, ab, ac, ad, ae, h, i, af, ag, j, s, ah int32
	var ai, aj, ak, al, am, t, an, ao, ap, u, aq, v, ar, as, at, w int32
	var k, au, l, av, aw, c, x, ax, ay, az, aA, y, aB, aC, aD, z int32
	var aE, f, aF, A, e, aG, aH, B, C, aI, aJ, aK, aL, aM, d, D int32
	var aN, E, F, aO, aP, aQ, G, aR, aS, aT, aU, aV, aW, aX, aY, n int32
	var aZ, H, I, a0, a1, a2, J, a3, o, a4 int32
	var a5 int64
	_, _, _ = aM, aO, aS
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if N != 0 {
		goto l
	}
	Fn10097(m, p, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 25636024
m:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn10544(m, r, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if R != 0 {
		goto n
	}
	switch b + 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if ab != 62 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if ac != 1 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	if ad != 7408 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + ag
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
f:
	Fn11617(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn11612(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9483(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = a3 + 28
g:
	a4 = m.G0
	m.G0 = a4 + 32
	return o
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	r = q
	goto m
a:
	return 0
h:
	o = J
	goto g
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = a2
	goto h
n:
	if uint32(b-1) <= 4294967293 {
		goto q
	}
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto e
q:
	Fn11612(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9483(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 2
	goto b
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 3
	goto b
c:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al != 0 {
		goto s
	}
	t = 0
t:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = ap + 3
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = aq & 776
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as != 1 {
		goto u
	}
	w = u
v:
	k = w << 4
	au = *(*int32)(unsafe.Add(a, _consts[86]))
	l = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(au-l) < uint32(k) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = l + k
	c = l
	x = v | 1114112
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if ax&16 != 0 {
		goto y
	}
	az = Fn10050(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	y = az
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC != 0 {
		goto A
	}
B:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z != 0 {
		e = z
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = Fn9485(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		e = f
		goto i
	}
	base.MemoryFill(m, f, int32(0), A)
	e = f
i:
	if e&1 != 0 {
		goto C
	}
	B = e
D:
	*(*int32)(unsafe.Add(a, _consts[78])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	C = *(*int32)(unsafe.Add(a, _consts[85]))
	if C == 7408 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ | 131072
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aL&4 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = c
d:
	Fn11617(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn11612(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9483(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if aY == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if aZ != 149 {
		goto G
	}
	I = n
H:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0&6 == 0 {
		J = I
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	goto e
s:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + am
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = at + u
	goto v
w:
	av = Fn10053(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = av
	x = v | 1376256
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = ay
	goto z
A:
	Fn10051(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, _consts[63]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+e)))
	B = aH
	goto D
E:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	o = aI | 1
	goto g
F:
	aM = 25636336
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[88])) = D
	a5 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, _consts[87])) = a5
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = aN - d
	if E == 16384 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	if 31 < uint32(G) {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, _consts[90]))
	if E != aR {
		goto j
	}
	aS = 25637460
	aT = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int32)(unsafe.Add(a, _consts[89])) = G + 1
	*(*int32)(unsafe.Add(a, _consts[91])) = d
	goto d
I:
	F = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(F) <= 31 {
		goto J
	}
	Fn9438(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
J:
	aO = 25637468
	aP = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	*(*int32)(unsafe.Add(a, _consts[92])) = F + 1
	*(*int32)(unsafe.Add(a, _consts[93])) = d
	goto d
j:
	Fn9438(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
G:
	*(*int32)(unsafe.Add(a, _consts[94])) = n
	H = 25636712
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = H
	goto H
}
func Fn11676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, f, c, h, i, e, d, g, o, p, S, q, r, T, s, t int32
	var u, v, U, V, W, X, w, x, Y, Z, aa, ab, y, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, z int32
	var au, j, k, A, B, av, C, aw, D, ax, ay, az, aA, E, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, F, aV, G, H, aW, aX, aY, aZ, b int32
	var I, J, K, L, N, O, l, n, P, Q float64
	_ = au
	R = m.G0
	f = R - 48
	m.G0 = f
	c = l0
	h = l1
	i = 0
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = h
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch e<<4 | g - 17 {
	case 0, 1, 16, 17, 34:
		goto h
	case 2, 7:
		goto i
	default:
	case 5:
		goto j
	case 32, 112:
		goto d
	case 51:
		goto k
	case 52:
		goto l
	case 53:
		goto m
	case 67:
		goto n
	case 68:
		goto o
	case 69:
		goto p
	case 80:
		goto q
	case 83:
		goto r
	case 84:
		goto s
	case 85:
		goto t
	case 102:
		goto u
	}
	if base.B2i32(e != 10) == 0 {
		goto v
	}
	if g == 10 {
		goto w
	}
	z = 8
	if base.B2i32(e != z)&base.B2i32(g != z) == 0 {
		goto x
	}
	if i&1 == 0 {
		goto y
	}
	if e == 7 {
		goto z
	}
	G = -1
A:
	b = G
a:
	m.G0 = f + 48
	return b
e:
	aW = *(*int32)(unsafe.Add(a, uint32(H)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+96))
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	b = aY
	goto a
d:
	b = 1
	goto a
i:
	b = -1
	goto a
h:
	b = 0
	goto a
s:
	n = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(n, n) != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = Fn11680(m, n, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	b = 0 - aq
	goto a
p:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(l, l) != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = Fn11680(m, l, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = an
	goto a
r:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = Fn11679(m, ai, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	b = 0 - ak
	goto a
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = Fn11679(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	b = ag
	goto a
q:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	b = base.B2i32(ad != 0)
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto B
	}
	y = 0
C:
	b = y
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if w == x {
		goto D
	}
	Y = Fn11678(m, w, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	b = Y
	goto a
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = Fn11677(m, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	b = W
	goto a
o:
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	O = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(N, O) != 0 {
		goto E
	}
	u = 1
F:
	if base.F64_ne(N, O) != 0 {
		goto G
	}
	v = 0
H:
	b = v
	goto a
l:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	L = base.F64_convert_i32_s(T)
	if base.F64_gt(K, L) != 0 {
		goto I
	}
	s = 1
J:
	if base.F64_ne(K, L) != 0 {
		goto K
	}
	t = 0
L:
	b = t
	goto a
n:
	I = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	J = base.F64_convert_i32_s(S)
	if base.F64_lt(I, J) != 0 {
		goto M
	}
	q = 1
N:
	if base.F64_ne(I, J) != 0 {
		goto O
	}
	r = 0
P:
	b = r
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	b = base.B2i32(p < o) - base.B2i32(o < p)
	goto a
M:
	q = -1
	goto N
O:
	r = q
	goto P
I:
	s = -1
	goto J
K:
	t = s
	goto L
E:
	u = -1
	goto F
G:
	v = u
	goto H
b:
	return 0
D:
	b = 0
	goto a
B:
	y = -1
	goto C
v:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	c = as + 8
	goto c
w:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	d = at + 8
	goto g
x:
	au = base.B2i32(e == 8)
	if e == 8 {
		goto Q
	}
	j = d
R:
	if e == 8 {
		goto S
	}
	k = c
T:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A != 8 {
		goto U
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if C != aw {
		H = C
		goto e
	}
	b = 0
	goto a
Q:
	j = c
	goto R
V:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, D, f, 18)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == -1 {
		goto W
	}
	if c == j {
		goto X
	}
	aD = Fn11676(m, k, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	b = aD
	goto a
S:
	k = d
	goto T
U:
	B = 2
	if uint32(A-B) < uint32(B) {
		goto V
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	H = av
	goto e
W:
	if c == j {
		goto Y
	}
	E = -1
Z:
	b = E
	goto a
Y:
	E = 1
	goto Z
X:
	aB = Fn11676(m, f, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	b = aB
	goto a
y:
	if e == 5 {
		goto aa
	}
ab:
	if g != 5 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(Q, Q) != 0 {
		goto f
	}
	if uint32(e) < 3 {
		goto ac
	}
	if e != 3 {
		goto ad
	}
	b = 0
	goto a
f:
	if uint32(e) <= 2 {
		goto ae
	}
	if e == 3 {
		goto af
	}
	if uint32(g) <= 2 {
		goto ag
	}
	if g == 3 {
		goto ah
	}
	aR = Fn11681(m, c, f+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = Fn11681(m, d, f+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	F = 1
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if aV == 0 {
		c = aR
		h = aT
		i = F
		goto c
	}
	b = F
	goto a
ad:
	if e == 5 {
		h = d
		i = 0
		goto c
	}
	aH = Fn11681(m, c, f+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	c = aH
	h = d
	i = 1
	goto c
ai:
	if g == 3 {
		goto aj
	}
	if uint32(g) < 3 {
		goto d
	}
	if g == 5 {
		h = d
		i = 0
		goto c
	}
	aF = Fn11681(m, d, f+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	h = aF
	i = 1
	goto c
aa:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(P, P) != 0 {
		goto ai
	}
	goto ab
ac:
	b = -1
	goto a
aj:
	b = 0
	goto a
ae:
	aJ = Fn11659(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	b = 0 - aJ
	goto a
af:
	aL = Fn11659(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	b = aL ^ 1
	goto a
ag:
	aN = Fn11659(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	b = aN
	goto a
ah:
	aP = Fn11659(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	b = aP - 1
	goto a
z:
	G = 1
	goto A
}
func Fn11690(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, f, a, b, e, g int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+272))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+288))
	a = f
	b = d - 1
b:
	e = *(*int32)(unsafe.Add(c, uint32(a)))
	g = base.B2i32(e == l1)
	if e == l1 {
		goto c
	}
	if b != 0 {
		a = a + 4
		b = b - 1
		goto b
	}
c:
	return g
a:
	return 0
}
func Fn14009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, i, S, T, U, V, W, X, Y, Z, aa, ab, l, ac, ad, n int32
	var ae, af, ag, ah, ai, aj, ak, o, j, al, p, d, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, q, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, r, s, aM, t, e, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, u, a0, a1, v, a2, a3, k int32
	var a4, w, f, x, a5, a6, a7, y, z, a8, a9, ba, bb, bc, A, bd int32
	var be, B, bf, bg, C, bh, D, E, g, bi, bj, bk, F, G, H, bl int32
	var bm, I, h, bn, bo, bp, J, K, L, bq, br, N, bs, bt, bu, O int32
	var c, P, bv, bw, b int32
	var bx, Q int64
	_ = bv
	R = m.G0
	i = R - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch S - 21 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 7:
		goto s
	case 8:
		goto t
	case 16:
		goto u
	case 18:
		goto h
	case 19:
		goto v
	case 20:
		goto w
	case 25:
		goto x
	}
a:
	b = 2
c:
	m.G0 = i + 16
	return b
u:
	*(*int32)(unsafe.Add(a, _consts[95])) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+116))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+40)))
	if be&8 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < 772 {
		goto e
	}
	if B == 65536 {
		goto e
	}
	bf = Fn13939(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf == 1 {
		goto e
	}
	C = 4
	if l0 != 0 {
		goto y
	}
	c = 1
d:
	if c != 5 {
		b = C
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	if base.B2i32(P != 64)&base.B2i32(P != 15) != 0 {
		b = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	goto a
x:
	a9 = Fn13939(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 1 {
		goto z
	}
	bb = Fn13685(m, l0, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if bb != 0 {
		goto a
	}
	b = 0
	goto c
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if a3 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+116))
	w = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if f&1 == 0 {
		goto f
	}
	if w&8 != 0 {
		goto g
	}
	if f&8 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x < 772 {
		goto g
	}
	if x == 65536 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if a5 != 3 {
		goto f
	}
g:
	if f&4 != 0 {
		goto A
	}
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	y = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if y&80 != 0 {
		goto f
	}
	if base.B2i32(y&4 == 0)|int32(uint32(f&2)>>1) != 0 {
		goto a
	}
f:
	if w&8 != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z < 772 {
		goto i
	}
	if z == 65536 {
		goto i
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if a8&1 == 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+2260)) = 0
	goto a
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if aX == 3 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+116))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+40)))
	if a1&8 != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 772 {
		goto j
	}
	if v == 65536 {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if a2&1 == 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+2260)) = 0
	goto a
v:
	aK = Fn13939(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 1 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+116))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+40)))
	if aM&8 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t < 772 {
		goto a
	}
	if t == 65536 {
		goto a
	}
	e = 0
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l0+1144, l0+1080, e, i+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO == 0 {
		b = e
		goto c
	}
	aQ = Fn13682(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ == 0 {
		b = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+116))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l0, 290)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV != 0 {
		goto a
	}
	b = e
	goto c
t:
	aI = Fn13939(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 1 {
		goto a
	}
	b = 4
	goto c
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ai == 1 {
		goto E
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(o)+116))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if al&8 != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p < 772 {
		goto k
	}
	if p == 65536 {
		goto k
	}
	d = 0
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		b = d
		goto c
	}
	ap = Fn13681(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		b = d
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+116))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l0, 162)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		b = d
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if aw != 2 {
		goto F
	}
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	q = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	if q == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[q].(func(*base.Module, int32, int32))(m, aD, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+116))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+40)))
	if ad&8 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < 772 {
		goto a
	}
	if n == 65536 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	Q = bx & 1048576
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ae == 1 {
		goto H
	}
	if Q == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ah != 2 {
		goto a
	}
	goto h
q:
	X = Fn13939(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 1 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Z == 256 {
		goto m
	}
	aa = Fn13356(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		goto m
	}
	b = 0
	goto c
p:
	T = Fn13939(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 1 {
		goto J
	}
	V = Fn13356(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto a
	}
	b = 0
	goto c
b:
	return 0
J:
	b = 4
	goto c
I:
	b = 4
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+2032)) = 1
	goto a
H:
	if Q != 0 {
		goto a
	}
	af = Fn13939(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 1 {
		goto a
	}
	b = 4
	goto c
E:
	aj = Fn13939(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto a
	}
	b = 4
	goto c
k:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l0, 34)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto a
	}
	b = 0
	goto c
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+116))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l0, 161)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		b = d
		goto c
	}
	goto G
D:
	b = 4
	goto c
C:
	aY = Fn13939(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == 1 {
		goto a
	}
	b = 4
	goto c
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	if 0 < a6 {
		goto f
	}
	goto B
z:
	b = 4
	goto c
e:
	bv = Fn14966(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto a
y:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh != 0 {
		goto K
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	switch D - 1 {
	case 0:
		O = D
		goto n
	case 1:
		goto l
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if E == 3 {
		goto L
	}
	I = E
M:
	if I == 2 {
		goto N
	}
O:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	N = br - 4
	if uint32(N) < 5 {
		goto P
	}
o:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bs&2 == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if bt != 0 {
		goto l
	}
	c = 6
	goto d
n:
	c = O
	goto d
K:
	c = 1
	goto d
P:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[96]))))
	O = bu
	goto n
l:
	c = 5
	goto d
L:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bi = Fn14235(m, g, 1)
	a = m.M
	if bi != 0 {
		goto Q
	}
	bj = Fn14235(m, g, 2)
	a = m.M
	if bj != 0 {
		goto R
	}
	bk = Fn14235(m, g, 4)
	a = m.M
	if bk != 0 {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl != 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = bm
	goto M
Q:
	c = 2
	goto d
R:
	c = 3
	goto d
S:
	F = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if F == 3 {
		goto T
	}
	G = 5
U:
	if F == 2 {
		goto V
	}
	H = G
W:
	c = H
	goto d
T:
	G = 8
	goto U
V:
	H = 7
	goto W
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bn = Fn14235(m, h, 2)
	a = m.M
	if bn != 0 {
		goto X
	}
	bo = Fn14235(m, h, 1)
	a = m.M
	if bo != 0 {
		goto Y
	}
	bp = Fn14235(m, h, 4)
	a = m.M
	if bp != 0 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq != 0 {
		goto o
	}
	goto O
X:
	c = 3
	goto d
Y:
	c = 2
	goto d
Z:
	J = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if J == 3 {
		goto aa
	}
	K = 5
ab:
	if J == 2 {
		goto ac
	}
	L = K
ad:
	c = L
	goto d
aa:
	K = 8
	goto ab
ac:
	L = 7
	goto ad
}
func Fn14904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aw, e, ax, ay, B, az, aA, aB, aC, C, aD, aE, f, aF, aG int32
	var aH, D, aI, aJ, aK, E, aL, aM, S, aN, F, p, T, G, aO, g int32
	var H, q, aP, aQ, aR, r, U, aS, aT, s, aU, aV, V, W, aW, I int32
	var aX, t, b, h, J, aY, K, aZ, a0, X, L, Y, Z, i, N, u int32
	var a1, a2, a3, j, a4, aa, ab, k, v, a5, a6, a7, d, ac, a8, a9 int32
	var ad, ba, bb, bc, ae, bd, l, be, O, w, bf, bg, bh, x, bi, bj int32
	var bk, af, bl, bm, n, bn, bo, bp, y, o, ag, bq, ah, br, bs, bt int32
	var bu, bv, c, bw, bx, by, bz, bA, bB, bC, ai, bD, bE, bF, bG, aj int32
	var bH, bI, bJ, bK, ak, bL, bM, bN, bO, al, bP, bQ, bR, bS, am, bT int32
	var bU, bV, bW, an, bX, bY, bZ, ao, ap, aq, b0, ar, as, P, Q, at int32
	var b1, au, z, A int32
	var av int64
	R = 0
	aw = m.G0
	e = aw - 80
	m.G0 = e
	if l0 == R {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aA != 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aE != 0 {
		goto o
	}
	au = e
p:
	z = 1
	A = au
c:
	m.G0 = A + 80
	return z
m:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8986853, 611, 9000542)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 60, 786690, B, B)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		z = B
		A = e
		goto c
	}
a:
	return 0
n:
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8986853, 616, 9000542)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 60, 786689, C, C)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = C
	A = e
	goto c
o:
	f = Fn16444(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if f != 0 {
		goto q
	}
r:
	if f == 0 {
		goto s
	}
	Fn14919(m, l1, 9717, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if f == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	E = aK
u:
	if l2 == 0 {
		goto v
	}
w:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	F = aN
y:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = 9718
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if G == T {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if aO < 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = T
	if 0 < F {
		goto z
	}
A:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16464(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aU == G {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if aV < 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = G
B:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W == V {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	I = aW
D:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	aX = l0
	t = I
	b = e
	h = f
	J = e + 52
	aY = E
	K = R
	aZ = e + 8
	a0 = base.B2i32(E <= 0)
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	L = t
	Y = X
F:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z < L {
		goto G
	}
	ar = L
	as = Y
H:
	P = as + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	if uint32(P) < 2 {
		L = ar
		Y = P
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	if Q != at {
		goto I
	}
J:
	if h != 0 {
		goto K
	}
L:
	Fn16460(m, h, 9719)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	au = b
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 9716
	goto r
s:
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8986853, 636, 9000542)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 60, 524303, D, D)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = D
	A = e
	goto c
t:
	E = -1
	goto u
v:
	aL = Fn16224(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto B
	}
	goto w
x:
	F = -1
	goto y
z:
	g = 0
M:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 0
	if H == q {
		r = q
		goto d
	}
	if g < 0 {
		r = q
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if aP <= g {
		r = q
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+g<<2)))
	r = aR
d:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
	U = g + 1
	if F != U {
		g = U
		goto M
	}
	goto A
C:
	I = -1
	goto D
G:
	i = Z
N:
	N = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	u = 0
	if N == u {
		j = u
		goto e
	}
	if i < 0 {
		j = u
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a1 <= i {
		j = u
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+i<<2)))
	j = a3
e:
	if j != 0 {
		goto O
	}
	aa = 0
P:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if a0 == ab {
		goto Q
	}
R:
	ap = i + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap < aq {
		i = ap
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = aq
	as = b0
	goto H
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = a4
	goto P
Q:
	k = 0
S:
	v = 0
	if h == v {
		d = v
		goto f
	}
	if k < 0 {
		d = v
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 <= k {
		d = v
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+k<<2)))
	d = a7
f:
	ac = Fn14915(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ac == 0 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)+108))
	ad = a9
U:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = Fn14918(m, d, ba, aZ)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ae < bd {
		goto V
	}
W:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	n = m.T0[bm].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bo == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if y == 0 {
		goto g
	}
	o = b + 32
	ag = 0
	if y == ag {
		ah = ag
		goto X
	}
	bq = Fn27955(m, y)
	a = m.M
	ah = bq
X:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 8802118
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(J))) = av
	br = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bs = m.T0[br].(func(*base.Module, int32, int32) int32)(m, n, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.T0[bu].(func(*base.Module, int32))(m, n)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	ao = k + 1
	if ao != aY {
		k = ao
		goto S
	}
	goto R
T:
	ad = 0
	goto U
V:
	l = ae
Y:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(be)+12))
	w = 0
	if O == w {
		x = w
		goto h
	}
	if l < 0 {
		x = w
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if bf <= l {
		x = w
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+l<<2)))
	x = bh
h:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if bi == bk {
		goto b
	}
	af = l + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if af < bl {
		l = af
		goto Y
	}
	goto W
g:
	c = Fn14900(m, d, n)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if c == 0 {
		goto Z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch bz {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = Fn14903(m, bQ, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto ac
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY + 1
	goto b
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.T0[bx].(func(*base.Module, int32))(m, n)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Fn15841(m, c, 8986853, 324)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = Fn14918(m, d, bI, c+16)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 0 {
		goto ad
	}
	al = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	Fn14913(m, al)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto i
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = Fn14918(m, d, bA, c+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		goto af
	}
	aj = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	Fn14913(m, aj)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto i
af:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	m.T0[bE].(func(*base.Module, int32))(m, bD)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = bG
	goto ag
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	m.T0[bM].(func(*base.Module, int32))(m, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	al = bO
	goto ae
ac:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am != 0 {
		goto ah
	}
	an = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	Fn14913(m, an)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto i
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(am)+28))
	m.T0[bU].(func(*base.Module, int32))(m, bT)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	an = bW
	goto ai
I:
	if uint32(K) < 10 {
		t = Q
		K = K + 1
		goto E
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 9716
	goto L
}
func Fn15346(m *base.Module, l0 int32) {
	c := m.M
	var K, b, L, N, a, O, g, P, e, Q, d, R, S, h, i, T int64
	var U, V, j, k, W, X, Y, l, n, Z, aa, aw, ab, o, ac, p int64
	var ad, ae, af, q, r, ag, ah, ai, s, t, aj, ak, u, v, w, f int64
	var x, al, y, z, am, A, B, an, C, D, ao, E, F, ap, G, H int64
	var aq, I, J int64
	var ar, as, at, au, av int32
	K = *(*int64)(unsafe.Add(c, uint32(l0)+56))
	b = 56
	L = int64(uint64(K) >> (uint(b) % 64))
	N = *(*int64)(unsafe.Add(c, uint32(l0)))
	a = 72057594037927935
	O = L + N&a
	g = O - a
	P = g & a
	e = 1
	Q = base.I64_extend_i32_u(base.B2i32(uint64(g) < uint64(O))) - e
	d = 8
	R = Q<<(uint(d)%64) | int64(uint64(g)>>(uint(b)%64))
	ar = l0 + 8
	S = *(*int64)(unsafe.Add(c, uint32(ar)))
	h = R + (S&a + int64(uint64(N)>>(uint(b)%64)))
	i = h - a
	T = Q + base.I64_extend_i32_u(base.B2i32(uint64(h) < uint64(R))) + base.I64_extend_i32_u(base.B2i32(uint64(i) < uint64(h))) - e
	U = T<<(uint(d)%64) | int64(uint64(i)>>(uint(b)%64))
	as = l0 + 16
	V = *(*int64)(unsafe.Add(c, uint32(as)))
	j = U + (int64(uint64(S)>>(uint(b)%64)) + V&a)
	k = j - a
	W = T>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(U))) + base.I64_extend_i32_u(base.B2i32(uint64(k) < uint64(j))) - e
	X = W<<(uint(d)%64) | int64(uint64(k)>>(uint(b)%64))
	at = l0 + 24
	Y = *(*int64)(unsafe.Add(c, uint32(at)))
	l = X + (Y&a + int64(uint64(V)>>(uint(b)%64)))
	n = l - a
	Z = W>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(X))) + base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(l))) - e
	aa = Z<<(uint(d)%64) | int64(uint64(n)>>(uint(b)%64))
	aw = *(*int64)(unsafe.Add(c, uint32(l0)+32))
	ab = aw + L
	o = aa + (int64(uint64(Y)>>(uint(b)%64)) + ab&a)
	ac = 72057594037927934
	p = o - ac
	ad = Z>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(aa))) + base.I64_extend_i32_u(base.B2i32(uint64(p) < uint64(o))) - e
	ae = ad<<(uint(d)%64) | int64(uint64(p)>>(uint(b)%64))
	au = l0 + 40
	af = *(*int64)(unsafe.Add(c, uint32(au)))
	q = ae + (int64(uint64(ab)>>(uint(b)%64)) + af&a)
	r = q - a
	ag = ad>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(ae))) + base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(q))) - e
	ah = ag<<(uint(d)%64) | int64(uint64(r)>>(uint(b)%64))
	av = l0 + 48
	ai = *(*int64)(unsafe.Add(c, uint32(av)))
	s = ah + (ai&a + int64(uint64(af)>>(uint(b)%64)))
	t = s - a
	aj = ag>>(uint(b)%64) + base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(ah))) + base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(s))) - e
	ak = aj<<(uint(d)%64) | int64(uint64(t)>>(uint(b)%64))
	u = ak + (K&a + int64(uint64(ai)>>(uint(b)%64)))
	v = u - a
	w = (aj>>(uint(b)%64)+base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(ak)))+base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(u))))<<(uint(d)%64) | int64(uint64(v)>>(uint(b)%64)) - 256
	f = w & a
	x = P + f
	*(*int64)(unsafe.Add(c, uint32(l0))) = x & a
	al = base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(P)))<<(uint(d)%64) | int64(uint64(x)>>(uint(b)%64))
	y = al + i&a
	z = y + f
	*(*int64)(unsafe.Add(c, uint32(ar))) = z & a
	am = (base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(al)))+base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y))))<<(uint(d)%64) | int64(uint64(z)>>(uint(b)%64))
	A = am + k&a
	B = A + f
	*(*int64)(unsafe.Add(c, uint32(as))) = B & a
	an = (base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(am)))+base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(A))))<<(uint(d)%64) | int64(uint64(B)>>(uint(b)%64))
	C = an + n&a
	D = C + f
	*(*int64)(unsafe.Add(c, uint32(at))) = D & a
	ao = (base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(an)))+base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(C))))<<(uint(d)%64) | int64(uint64(D)>>(uint(b)%64))
	E = ao + p&a
	F = E + w&ac
	*(*int64)(unsafe.Add(c, uint32(l0)+32)) = F & a
	ap = (base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(ao)))+base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(E))))<<(uint(d)%64) | int64(uint64(F)>>(uint(b)%64))
	G = ap + r&a
	H = G + f
	*(*int64)(unsafe.Add(c, uint32(au))) = H & a
	aq = (base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(ap)))+base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(G))))<<(uint(d)%64) | int64(uint64(H)>>(uint(b)%64))
	I = aq + t&a
	J = I + f
	*(*int64)(unsafe.Add(c, uint32(av))) = J & a
	*(*int64)(unsafe.Add(c, uint32(l0)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(aq)))+base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(I))))<<(uint(d)%64) | int64(uint64(J)>>(uint(b)%64)) + v + w) & a
	return
}
func Fn15722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, P, b, Q, R, S, t, T, U, V, W, X, Y, u, Z, aa int32
	var l, ab, ac, ad, v, ae, af, h, ag, ah, ai, w, aj, ak, x, y int32
	var k, z, al, am, A, an, ao, ap, aq, ar, as, B, at, au, av, c int32
	var aw, ax, ay, C, az, D, aA, aB, E, F, g, aC, G, aD, H, aE int32
	var I, J, aF, aG, K, aH, aI, i, aJ, aK, aL, aM, aN, aO, n, aP int32
	var L, o, aQ, p, aR, aS, aT, N, q, aU, aV, aW, aX, O, r, aY int32
	var aZ, a0, a1, f, a2, a3, s, a4, j, a5, a6, a7, d int32
	e = 0
	P = m.G0
	b = P - 1040
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if Q != 0 {
		goto g
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	V = Fn15724(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto h
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	l = Fn15726(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l == 0 {
		goto i
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	h = Fn15725(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = 512
	base.MemoryFill(m, b+528, int32(0), x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+528)) = uint8(y)
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = k << 1
	if uint32(x) <= uint32(z) {
		goto k
	}
	switch y - 1 {
	case 0, 2:
		goto l
	default:
	}
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn15730(m, 9100185, ak, au, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aA != 0 {
		goto o
	}
	E = 0
p:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	g = 8
	aC = F<<(uint(g)%32) | int32(uint32(F)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(aC)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	aD = G<<(uint(g)%32) | int32(uint32(G)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aD)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	aE = H<<(uint(g)%32) | int32(uint32(H)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aE)
	I = b + 528 | 1
	J = 0
	aF = Fn15728(m, c, I, k, J, J, 23445724, b+10, 6, 23445729, D, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 1 {
		f = 727
		goto c
	}
	K = 0
	aH = Fn15728(m, c, I+k, k, K, K, 23445724, b+10, 6, 23445741, l1, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 1 {
		f = 736
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 512 < uint32(i) {
		f = 742
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = Fn15728(m, c, b+16, i, aJ, aK, 23445724, b+10, 6, 23445751, aL, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 1 {
		f = 752
		goto c
	}
	n = z | 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if aP == 65535 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L
	o = Fn15838(m, L, 8985173, 758)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	p = 0
	if o == p {
		j = p
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aS = Fn15729(m, c, o, aR, b+16, i, 23445724, b+10, 6, 23445758, b+528, n)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 1 {
		f = 767
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = N
	q = Fn15838(m, N, 8985173, 771)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q
	if q == 0 {
		j = p
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aW = Fn15729(m, c, q, aV, b+16, i, 23445724, b+10, 6, 23445769, b+528, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 1 {
		goto e
	}
	f = 780
c:
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8985173, f, 8834939)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 15, 786691, s, s)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	j = s
d:
	Fn15844(m, b+528, 512)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15844(m, b+16, 512)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15431(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = j
b:
	m.G0 = b + 1040
	return d
g:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8985173, 672, 8834939)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 15, 786689, t, t)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		d = e
		goto b
	}
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8985173, 676, 8834939)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 15, 786691, u, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = e
	goto b
i:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8985173, 681, 8834939)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 15, 786691, v, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = e
	goto b
j:
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8985173, 686, 8834939)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 15, 786691, w, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = e
	goto b
k:
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8985173, 696, 8834939)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 15, 786691, A, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = e
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ao == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ap == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aq != 0 {
		goto m
	}
f:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8985173, 703, 8834939)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 15, 524550, B, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = e
	goto b
n:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8985173, 709, 8834939)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 15, 786691, C, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = e
	goto b
o:
	aB = Fn27955(m, D)
	a = m.M
	E = aB
	goto p
e:
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = O
	r = Fn15838(m, O, 8985173, 785)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r
	if r == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a0 = Fn15729(m, c, r, aZ, b+16, i, 23445724, b+10, 6, 23445773, b+528, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 1 {
		j = 1
		goto d
	}
	f = 794
	goto c
q:
	j = 0
	goto d
}
func Fn16796(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, f, o, a3, l, d, e, n, p, G, H, q, r, I, j, J int32
	var K, a4, L, N, O, a5, P, B, Q, R, a6, S, T, U, a7, a8 int32
	var V, W, s, t, X, g, Y, Z, a9, aa, ab, ac, ba, ad, C, ae int32
	var af, bb, ag, ah, ai, bc, bd, aj, be, bf, ak, al, am, u, v, an int32
	var h, ao, ap, bg, aq, ar, as, bh, at, D, au, av, bi, aw, ax, ay int32
	var bj, bk, bl, bm, bn, az, aA, aB, aC, w, x, y, i, aD, aE, bo int32
	var aF, aG, aH, bp, aI, E, aJ, aK, bq, aL, aM, aN, br, bs, bt, bu int32
	var bv, z, A, k, aO, aP, bw, aQ, aR, aS, bx, aT, F, aU, aV, by int32
	var aW, aX, aY, bz, bA, aZ, bB, bC, bD, bE, b, c, bF, bG, a0, bH int32
	var bI, bJ, bK, a1 int32
	a2 = m.G0
	f = a2 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	o = Fn15852(m, l0, 8980752, 324)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	l = 0
	d = o
	e = o
	n = 1
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if int32(1)<<(uint(p)%32)&9217 != 0 {
		goto j
	}
	G = 0
k:
	if G == 0 {
		goto l
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 2 {
		goto m
	}
	z = 108
	A = 388
	if w&255 == 0 {
		b = z
		c = A
		goto a
	}
	k = d
	aO = w
n:
	aP = base.I32_extend8_s(aO)
	if uint32(aP) <= 127 {
		goto o
	}
	aQ = 0
p:
	if aQ != 0 {
		goto q
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bx == 0 {
		b = z
		c = A
		goto a
	}
	aT = Fn27955(m, k)
	a = m.M
	if aT == 1 {
		goto e
	}
	F = aT
r:
	aU = F + k
	aV = int32(*(*int8)(unsafe.Add(a, uint32(aU-1))))
	if uint32(aV) <= 127 {
		goto s
	}
	aW = 0
t:
	if aW != 0 {
		goto u
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bz)
e:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bA == 0 {
		b = z
		c = A
		goto a
	}
	aZ = 0
	bB = Fn16787(m, k, aZ, aZ, f+12)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB == 0 {
		goto c
	}
v:
	Fn15841(m, o, 8980752, 395)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = bE
w:
	m.G0 = f + 16
	return a1
c:
	Fn15841(m, o, 8980752, 399)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn16460(m, bJ, 9587)
	a = m.M
	bK = m.ExcPending
	if bK == 0 {
		a1 = 0
		goto w
	}
b:
	return 0
a:
	Fn14959(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	Fn14960(m, 8980752, c, 8442144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	a0 = 0
	Fn14961(m, 34, b, a0, a0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	goto c
j:
	G = base.B2i32(uint32(p) <= 13)
	goto k
l:
	if n == 1 {
		goto x
	}
	if p != 44 {
		goto y
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	u = 109
	v = 364
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an == am {
		b = u
		c = v
		goto a
	}
	h = d
	ao = an
z:
	ap = base.I32_extend8_s(ao)
	if uint32(ap) <= 127 {
		goto A
	}
	aq = 0
B:
	if aq != 0 {
		goto C
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bh == 0 {
		b = u
		c = v
		goto a
	}
	at = Fn27955(m, h)
	a = m.M
	if at == 1 {
		goto f
	}
	D = at
D:
	au = h + D
	av = int32(*(*int8)(unsafe.Add(a, uint32(au-1))))
	if uint32(av) <= 127 {
		goto E
	}
	aw = 0
F:
	if aw != 0 {
		goto G
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bj)
f:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bk == 0 {
		b = u
		c = v
		goto a
	}
	bl = Fn27955(m, h)
	a = m.M
	bm = Fn16787(m, l, h, bl, f+12)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm == 0 {
		goto c
	}
	az = 1
	aA = 0
	aB = e + az
	aC = az
H:
	l = aA
	d = aB
	e = e + 1
	n = aC
	goto d
x:
	switch p - 44 {
	case 0:
	default:
		aA = l
		aB = d
		aC = 1
		goto H
	case 14:
		goto I
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(W)
	s = 108
	t = 349
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if X == W {
		b = s
		c = t
		goto a
	}
	g = d
	Y = X
J:
	Z = base.I32_extend8_s(Y)
	if uint32(Z) <= 127 {
		goto K
	}
	aa = 0
L:
	if aa != 0 {
		goto M
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ba == 0 {
		b = s
		c = t
		goto a
	}
	ad = Fn27955(m, g)
	a = m.M
	if ad == 1 {
		goto g
	}
	C = ad
N:
	ae = g + C
	af = int32(*(*int8)(unsafe.Add(a, uint32(ae-1))))
	if uint32(af) <= 127 {
		goto O
	}
	ag = 0
P:
	if ag != 0 {
		goto Q
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bc)
g:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bd == 0 {
		b = s
		c = t
		goto a
	}
	aj = 0
	be = Fn16787(m, g, aj, aj, f+12)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be == 0 {
		goto c
	}
	ak = 1
	al = e + ak
	l = g
	d = al
	e = al
	n = ak
	goto d
I:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
	q = 108
	r = 340
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I == H {
		b = q
		c = r
		goto a
	}
	j = d
	J = I
R:
	K = base.I32_extend8_s(J)
	if uint32(K) <= 127 {
		goto S
	}
	L = 0
T:
	if L != 0 {
		goto U
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a5 == 0 {
		b = q
		c = r
		goto a
	}
	P = Fn27955(m, j)
	a = m.M
	if P == 1 {
		goto h
	}
	B = P
V:
	Q = j + B
	R = int32(*(*int8)(unsafe.Add(a, uint32(Q-1))))
	if uint32(R) <= 127 {
		goto W
	}
	S = 0
X:
	if S != 0 {
		goto Y
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a7)
h:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a8 == 0 {
		b = q
		c = r
		goto a
	}
	V = e + 1
	l = j
	d = V
	e = V
	n = 2
	goto d
S:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[97]))))
	L = base.B2i32(8&a4 != 0)
	goto T
U:
	N = j + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O != 0 {
		j = N
		J = O
		goto R
	}
	b = q
	c = r
	goto a
W:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[97]))))
	S = base.B2i32(8&a6 != 0)
	goto X
Y:
	T = 1
	U = B - T
	if U != T {
		B = U
		goto V
	}
	goto h
K:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[97]))))
	aa = base.B2i32(8&a9 != 0)
	goto L
M:
	ab = g + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac != 0 {
		g = ab
		Y = ac
		goto J
	}
	b = s
	c = t
	goto a
O:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[97]))))
	ag = base.B2i32(8&bb != 0)
	goto P
Q:
	ah = 1
	ai = C - ah
	if ai != ah {
		C = ai
		goto N
	}
	goto g
y:
	e = e + 1
	n = 2
	goto d
A:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[97]))))
	aq = base.B2i32(8&bg != 0)
	goto B
C:
	ar = h + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as != 0 {
		h = ar
		ao = as
		goto z
	}
	b = u
	c = v
	goto a
E:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[97]))))
	aw = base.B2i32(8&bi != 0)
	goto F
G:
	ax = 1
	ay = D - ax
	if ay != ax {
		D = ay
		goto D
	}
	goto f
m:
	x = 109
	y = 379
	if w&255 == 0 {
		b = x
		c = y
		goto a
	}
	i = d
	aD = w
Z:
	aE = base.I32_extend8_s(aD)
	if uint32(aE) <= 127 {
		goto aa
	}
	aF = 0
ab:
	if aF != 0 {
		goto ac
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bp == 0 {
		b = x
		c = y
		goto a
	}
	aI = Fn27955(m, i)
	a = m.M
	if aI == 1 {
		goto i
	}
	E = aI
ad:
	aJ = i + E
	aK = int32(*(*int8)(unsafe.Add(a, uint32(aJ-1))))
	if uint32(aK) <= 127 {
		goto ae
	}
	aL = 0
af:
	if aL != 0 {
		goto ag
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(br)
i:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bs == 0 {
		b = x
		c = y
		goto a
	}
	bt = Fn27955(m, i)
	a = m.M
	bu = Fn16787(m, l, i, bt, f+12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu != 0 {
		goto v
	}
	goto c
aa:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[97]))))
	aF = base.B2i32(8&bo != 0)
	goto ab
ac:
	aG = i + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aH != 0 {
		i = aG
		aD = aH
		goto Z
	}
	b = x
	c = y
	goto a
ae:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[97]))))
	aL = base.B2i32(8&bq != 0)
	goto af
ag:
	aM = 1
	aN = E - aM
	if aN != aM {
		E = aN
		goto ad
	}
	goto i
o:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[97]))))
	aQ = base.B2i32(8&bw != 0)
	goto p
q:
	aR = k + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if aS != 0 {
		k = aR
		aO = aS
		goto n
	}
	b = z
	c = A
	goto a
s:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[97]))))
	aW = base.B2i32(8&by != 0)
	goto t
u:
	aX = 1
	aY = F - aX
	if aY != aX {
		F = aY
		goto r
	}
	goto e
	goto e
}
func Fn16902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, aL, l, W, X, aM, aN, Y, aO, aP, aQ, Z, aR, n, aa, aS int32
	var aT, aU, aV, C, aW, ab, ac, ad, aX, aY, ae, aZ, D, af, a0, c int32
	var a1, a2, a3, ag, a4, q, h, a5, a6, a7, ah, a8, a9, ba, bb, bc int32
	var ai, bd, E, be, bf, bg, bh, bi, bj, bk, r, bl, aj, bm, bn, bo int32
	var ak, bp, bq, br, i, bs, bt, g, b, bu, al, bv, bw, am, bx, by int32
	var s, bz, bA, an, bB, t, bC, bD, bE, F, o, p, u, bF, bG, bH int32
	var v, w, ao, ap, G, bI, aq, bJ, bK, bL, ar, H, as, I, J, K int32
	var bM, at, bN, bO, au, bP, bQ, x, av, L, N, O, bR, aw, bS, bT int32
	var ax, bU, bV, P, Q, ay, az, aA, R, bW, aB, bX, bY, bZ, aC, aD int32
	var y, z, b0, b1, b2, j, b3, aE, S, b4, b5, b6, T, aF, b7, b8 int32
	var b9, ca, cb, cc, cd, U, aG, ce, cf, cg, aH, ch, aI, ci, aJ, V int32
	var A, cj, ck, cl, B, cm, cn, co, cp, aK, cq, d, e, f, cr, cs int32
	_, _ = bh, bj
	k = 0
	aL = m.G0
	l = aL - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	W = l0 + 4
	X = Fn16903(m, l1, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if X == 0 {
		goto q
	}
	n = X
r:
	aa = Fn16834(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aa == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+216))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+220))
	C = Fn14584(m, 23539172, l0+24, aT, l0, 0, aa, aU, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if 0 < C {
		D = C
		goto t
	}
	ab = 92
	ac = C
	ad = 117
u:
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8972567, ab, 8404464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 39, ad, ae, ae)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = ac
t:
	if D <= 0 {
		goto v
	}
	af = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = Fn16443(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	a2 = Fn16831(m, c, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		d = af
		e = k
		f = c
		goto b
	}
	ag = l + 12
	a4 = m.G0
	q = a4 - 16
	m.G0 = q
	h = Fn16924(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if h == 0 {
		goto x
	}
	a9 = Fn16926(m, h, l2, n, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if E == 0 {
		goto z
	}
	be = Fn16846(m, n, 369, -1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 <= be {
		goto A
	}
B:
	bh = Fn16921(m, h, 8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn16922(m, h, 0, 7)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	r = Fn16911(m, h)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if r <= 0 {
		goto C
	}
	if ag == 0 {
		i = r
		goto c
	}
	bq = Fn16920(m, h)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq
	i = r
c:
	Fn16925(m, h)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.G0 = q + 16
	if i <= 0 {
		goto D
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if b == 0 {
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	al = bu
F:
	if al <= 0 {
		goto G
	}
	if g == 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	s = by
I:
	if s <= 0 {
		goto J
	}
	t = 0
	if g == t {
		F = t
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC <= t {
		F = t
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+0)))
	F = bE
g:
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	if s == 1 {
		y = o
		goto h
	}
	p = 1
K:
	u = 0
	if g == u {
		v = u
		goto d
	}
	if p < 0 {
		v = u
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if bF <= p {
		v = u
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+p<<2)))
	v = bH
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = G - bI
	if aq != 0 {
		goto L
	}
	if G == 0 {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bL = Fn27942(m, bJ, bK, G)
	a = m.M
	ar = bL
N:
	H = ar
O:
	if H != 0 {
		Q = H
		goto i
	}
	as = 8
	I = o + as
	J = w + as
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	at = K - bM
	if at != 0 {
		x = at
		goto j
	}
	if K != 0 {
		goto P
	}
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	x = bP - bQ
j:
	if x != 0 {
		Q = x
		goto i
	}
	av = 24
	L = o + av
	N = w + av
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	aw = O - bR
	if aw != 0 {
		P = aw
		goto k
	}
	if O != 0 {
		goto R
	}
S:
	bU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = bU - bV
k:
	Q = P
i:
	if Q == 0 {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = R - bW
	if aB != 0 {
		goto U
	}
	if R == 0 {
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(az)+16))
	bZ = Fn27942(m, bX, bY, R)
	a = m.M
	aC = bZ
W:
	aD = aC
X:
	if aD == 0 {
		goto e
	}
	y = 0
h:
	z = 0
	if b == z {
		j = z
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 <= z {
		j = z
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+0)))
	j = b2
l:
	if b == 0 {
		goto Y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = b3
Z:
	if aE < 2 {
		goto m
	}
	S = 0
	if b == S {
		T = S
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b4 <= 1 {
		T = S
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	T = b6
n:
	aF = Fn16904(m, T, y, g)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aF < 0 {
		goto aa
	}
	if aF == 0 {
		goto m
	}
	b8 = Fn16730(m, j)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8&4 == 0 {
		goto o
	}
	ca = Fn16721(m, j)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		U = 0
		goto p
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+132)))
	if cc&4 == 0 {
		U = -1
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)+140))
	U = cd
p:
	if U&32 == 0 {
		goto o
	}
	d = 1
	e = b
	f = c
b:
	Fn16528(m, e)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn16448(m, f)
	a = m.M
	cs = m.ExcPending
	if cs == 0 {
		m.G0 = l + 16
		return d
	}
a:
	return 0
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = Fn16903(m, aN, W)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Y != 0 {
		n = Y
		goto r
	}
	Fn14959(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14960(m, 8972567, 107, 8404718)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 39, 118, Z, Z)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = k
	e = k
	f = 0
	goto b
s:
	ab = 84
	ac = -1
	ad = 130
	goto u
v:
	d = D
	e = k
	f = 0
	goto b
w:
	d = af
	e = k
	f = 0
	goto b
x:
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8972567, 39, 8603212)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 39, 524299, ah, ah)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	i = -1
	goto c
y:
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8972567, 43, 8603212)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 39, 524299, ai, ai)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	i = -1
	goto c
z:
	i = -1
	goto c
A:
	bg = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bg & -5
	goto B
C:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+100))
	Fn14959(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn14960(m, 8972567, 64, 8603212)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if uint32(aj) <= 103 {
		goto ab
	}
	ak = 8590004
ac:
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	Fn14961(m, 39, 101, 8571263, q)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	i = r
	goto c
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[98])))
	ak = bo
	goto ac
D:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = i
	e = bt
	f = c
	goto b
E:
	al = -1
	goto F
G:
	Fn14959(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn14960(m, 8972567, 229, 8596620)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 39, 105, am, am)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = -1
	e = b
	f = c
	goto b
H:
	s = -1
	goto I
J:
	Fn14959(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn14960(m, 8972567, 273, 8554006)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	an = 0
	Fn14961(m, 39, 111, an, an)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d = -1
	e = b
	f = c
	goto b
e:
	aI = 0
	if b == aI {
		goto ad
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = ci
ae:
	V = aJ - 1
	A = 0
	if b == A {
		B = A
		goto f
	}
	if V < 0 {
		B = A
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	if cj <= V {
		B = A
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+V<<2)))
	B = cl
f:
	cm = Fn16886(m, B, 180, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 1 {
		goto af
	}
	Fn14959(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn14960(m, 8972567, 149, 8404718)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aK = 0
	Fn14961(m, 39, 112, aK, aK)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = aI
	e = b
	f = c
	goto b
L:
	ar = aq
	goto N
M:
	H = 0
	goto O
P:
	bN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	au = Fn27942(m, bN, bO, K)
	a = m.M
	if au != 0 {
		x = au
		goto j
	}
	goto Q
R:
	bS = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ax = Fn27942(m, bS, bT, O)
	a = m.M
	if ax != 0 {
		P = ax
		goto k
	}
	goto S
T:
	ay = p + 1
	if ay != s {
		p = ay
		goto K
	}
	y = o
	goto h
U:
	aC = aB
	goto W
V:
	aD = 0
	goto X
o:
	Fn14959(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn14960(m, 8972567, 368, 8908194)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 39, 103, aH, aH)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto e
m:
	aG = Fn16904(m, j, y, g)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aG == 0 {
		goto e
	}
	d = aG
	e = b
	f = c
	goto b
Y:
	aE = -1
	goto Z
aa:
	d = -1
	e = b
	f = c
	goto b
ad:
	aJ = -1
	goto ae
af:
	d = 1
	e = b
	f = c
	goto b
}
func Fn18057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, ae, b, af, ag, ah, ai, L, aj, ak, al, q, j, r, i, am int32
	var an, ao, ap, aq, N, ar, f, as, at, au, x, av, O, P, aw, ax int32
	var ay, az, y, Q, z, c, aA, R, aB, aC, A, B, d, aD, S, aE int32
	var aF, T, k, U, aG, aH, aI, aJ, aK, V, W, aL, aM, aN, aO, aP int32
	var aQ, aR, X, C, D, E, F, aS, aT, Y, aU, g, h, Z, aa, aV int32
	var e, aW, aX, aY, s, t, u, ab, ac, v, aZ, a0, a1, a2, G, H int32
	var I, a3, a4, J, a5, ad, l, o, n, a6, a7, a8, a9, K, ba, w int32
	var bb int64
	p = 0
	ae = m.G0
	b = ae - 1104
	m.G0 = b
	af = Fn14239(m, l0, b+16, 24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 24 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	ak = Fn18055(m, b+12, l3, b+8, b+4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		w = p
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = q + j
	i = Fn15838(m, r, 8976176, 968)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if i == 0 {
		w = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	an = Fn14239(m, l0, i, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = i
	f = Fn15058(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	if q == 0 {
		goto n
	}
	if l1 != 0 {
		goto o
	}
	ay = Fn16126(m, b+48, 1024, 0, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = ay
p:
	if y < 0 {
		goto q
	}
	z = 0
	c = Fn15838(m, j+8, 8976176, 889)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	aB = Fn18058(m, b+1072, i, q, b+48, y, l5, l6)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = c
		h = z
		goto b
	}
	A = i + q
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = A
	if uint32(j) < 8 {
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	B = A + 8
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = B
	d = Fn15078(m, l5, 9177762, l6)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	aE = Fn15071(m, f, d, b+1072, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		g = c
		h = d
		goto b
	}
	T = 8
	k = c + T
	U = j - T
	aG = Fn15066(m, f, k, b+44, B, U)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		g = c
		h = d
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = Fn15069(m, f, k+aI, b+44)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		g = c
		h = d
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == 843141970 {
		goto c
	}
	if V == 844321604 {
		goto c
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1077)) = 0
	aL = Fn15071(m, f, d, b+1072, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		g = c
		h = d
		goto b
	}
	aN = Fn15066(m, f, k, b+44, B, U)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		g = c
		h = d
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = Fn15069(m, f, k+aP, b+44)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		g = c
		h = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == 843141970 {
		goto c
	}
	if X == 844321604 {
		goto c
	}
	C = c
	D = d
	E = 101
	F = 925
g:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8976176, F, 8406779)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 9, E, Y, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = C
	h = D
b:
	l = g
	o = h
	n = 0
d:
	Fn15059(m, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15057(m, o)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if l == 0 {
		K = n
		goto h
	}
	Fn15844(m, b+1072, 20)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15841(m, l, 8976176, 944)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	K = n
h:
	Fn15843(m, i, r, 8976176, 979)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = K
e:
	m.G0 = b + 1104
	return w
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8976176, 960, 8634557)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 9, 124, L, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = p
	goto e
l:
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8976176, 973, 8634557)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 9, 124, N, N)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = p
	goto h
m:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8976176, 870, 8406779)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 9, 524294, x, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = 0
	l = x
	o = O
	n = O
	goto d
i:
	aV = m.G0
	e = aV - 16
	m.G0 = e
	aW = *(*int32)(unsafe.Add(a, uint32(b+1100)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW
	aX = Fn18048(m, e+12, j, e+4, e+8, l3, l4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX <= 0 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = int32(uint32(s+7) >> 3)
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab != 0 {
		goto v
	}
	if u != 0 {
		v = t + 4
		goto f
	}
	ac = 4
	v = int32(uint32(s+15)>>(uint(ac)%32))*5 + t<<1 + ac
f:
	if uint32(j-16) < uint32(v) {
		goto w
	}
	if ab == 0 {
		goto x
	}
	a1 = Fn18051(m, e+12, s, u)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	G = a1
y:
	if G != 0 {
		ad = G
		goto z
	}
	H = 310
	I = 110
j:
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8976176, H, 8407052)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 9, I, J, J)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ad = J
z:
	m.G0 = e + 16
	l = Z
	o = aa
	n = ad
	goto d
n:
	P = 0
	Z = P
	aa = P
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = c
	Z = c
	aa = d
	goto i
o:
	aw = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+48, 1024, 0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	y = aw
	goto p
q:
	Q = 0
	C = Q
	D = Q
	E = 104
	F = 886
	goto g
r:
	R = 0
	l = R
	o = z
	n = R
	goto d
s:
	C = c
	D = z
	E = 125
	F = 897
	goto g
t:
	S = 0
	l = c
	o = S
	n = S
	goto d
u:
	H = 294
	I = 122
	goto j
v:
	if u != 0 {
		v = t*3 + 44
		goto f
	}
	v = t<<1 - -64
	goto f
w:
	H = 299
	I = 123
	goto j
x:
	aZ = Fn18050(m, e+12, s, u)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	G = aZ
	goto y
}
func Fn18900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ah, b, u, j, N, f, k, e, l, n, o, p, q, ai, aj int32
	var O, P, ak, x, Q, al, R, am, y, an, ao, ap, r, s, t, g int32
	var h, i, S, T, U, aq, ar, V, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, z, aC, W, aD, aE, aF, A, aG, aH, aI, aJ, aK, v, B int32
	var C, D, aL, aM, aN, E, aO, X, aP, aQ, Y, Z, w, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aa, aZ, F, a0, a1, a2, ab, a3, a4, a5, G int32
	var a6, a7, a8, a9, ba, ac, H, I, J, ad, ae, af, K, ag, L, bb int32
	var bc, bd, be, bf, c int32
	d = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	if l1&3 == d {
		c = d
		goto b
	}
	if l0 == 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if l2 == j {
		v = d
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N == 0 {
		v = d
		goto e
	}
	f = l2
	k = d
	e = N
	l = d
	n = d
	o = d
	p = d
	q = d
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ai - 112 {
	case 0:
		goto q
	default:
		r = k
		s = l
		t = n
		g = o
		h = p
		i = q
	case 3:
		goto r
	}
d:
	S = f + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		f = S
		k = r
		e = T
		l = s
		n = t
		o = g
		p = h
		q = i
		goto p
	}
	if h == 0 {
		goto f
	}
	U = 0
	aq = Fn15943(m, h, b+76, b - -64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		c = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if V == as {
		goto f
	}
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8976031, 221, 8994389)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	Fn14961(m, 57, 105, 8735399, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = U
b:
	m.G0 = b + 80
	return c
c:
	c = 0
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL != 0 {
		goto g
	}
	if C == 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8976031, 253, 8994389)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 57, 128, E, E)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = E
	goto b
e:
	B = v
	C = base.B2i32(v == 0)
	goto l
h:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8964544, y, 8614821)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Fn14961(m, 57, 252, 8908320, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
s:
	if n == 0 {
		r = k
		s = l
		t = f
		g = o
		h = p
		i = f
		goto d
	}
	y = 73
	goto h
i:
	r = k
	s = l
	t = n
	g = o
	h = p
	i = q
	goto d
r:
	am = Fn27948(m, 8933189, e+1)
	a = m.M
	if am == 0 {
		goto s
	}
	goto i
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch aj - 114 {
	case 0:
		goto t
	default:
		r = k
		s = l
		t = n
		g = o
		h = p
		i = q
		goto d
	case 3:
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if Q != 98 {
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	R = al
v:
	if R != 0 {
		goto i
	}
	if l == 0 {
		r = k
		s = f
		t = n
		g = o
		h = f
		i = q
		goto d
	}
	y = 61
	goto h
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if O != 105 {
		goto w
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if P != 118 {
		goto x
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	x = ak
m:
	if x != 0 {
		goto i
	}
	if k == 0 {
		r = f
		s = l
		t = n
		g = f
		h = p
		i = q
		goto d
	}
	y = 50
	goto h
w:
	x = 105 - O
	goto m
x:
	x = 118 - P
	goto m
u:
	R = 98 - Q
	goto v
a:
	return 0
f:
	if i == 0 {
		goto j
	}
	if l1&1 == 0 {
		goto j
	}
	ax = Fn15943(m, i, b+68, b+56)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az&-33 == 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8976031, 233, 8994389)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 154, z, z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = z
	goto b
j:
	if l1&1 != 0 {
		goto y
	}
	W = 0
z:
	if W == 0 {
		goto A
	}
	aE = Fn15943(m, g, b+72, b+60)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if A == aG {
		v = A
		goto e
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8976031, 244, 8994389)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn14961(m, 57, 105, 8735283, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
y:
	W = g
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = aD
	goto e
B:
	B = 0
	C = 1
	goto l
g:
	if D == 0 {
		F = B
		goto n
	}
	if C == 0 {
		goto C
	}
	Y = B
	Z = D
D:
	w = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = Fn17672(m, l0, w, w, aR, Z, aS, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		c = w
		goto b
	}
	aV = Fn17678(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8976031, 263, 8994389)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 57, 121, aa, aa)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = w
	goto b
k:
	G = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a6 == 0 {
		c = G
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0-a8 {
		c = G
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	H = 0
	if ac == H {
		L = H
		goto o
	}
	I = a9
	J = ba
	ad = ac
E:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ae == af {
		goto F
	}
	L = ae - af
o:
	if L == 0 {
		c = G
		goto b
	}
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8976031, 279, 8994389)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	Fn14961(m, 57, 158, 8787921, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn17674(m, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto c
n:
	if F != 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a4 = Fn17650(m, l0, a3, ab)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto c
	}
	goto k
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if aP&1 == 0 {
		F = X
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = X
	Z = aQ
	goto D
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = Fn17653(m, l0, a0, F)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto k
	}
	goto c
H:
	c = 1
	goto b
F:
	K = 1
	ag = ad - K
	if ag != 0 {
		I = I + K
		J = J + K
		ad = ag
		goto E
	}
	L = H
	goto o
}
func Fn19921(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var t, U, h, o, u, d, v, w, x, p, y int64
	var V, W, X, Y, Z, b, z, q, aa, k, ab, ac, A, B, C, e int32
	var c, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, D, E, l, F, ay, G, az, H, aA, aB int32
	var aC, aD, aE, I, J, aF, aG, aH, i, aI, aJ, aK, aL, aM, aN, aO int32
	var K, L, j, N, n, O, P, Q, R, S, aP, aQ, aR, r, T, s int32
	var aS, aT, aU, aV, aW, aX, f, g, aY int32
	_, _ = ao, aq
	t = 0
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < 0 {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto n
	}
	h = 1000000000
o:
	if l2 < 0 {
		goto p
	}
	if l3 != 0 {
		goto q
	}
	A = 16
r:
	B = 1
	if uint32(l3) <= uint32(B) {
		goto s
	}
	C = l3
t:
	e = C
	d = l2
	c = A
e:
	if h < d {
		goto u
	}
	if l4 == -1 {
		goto v
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aF&144 == 0 {
		goto w
	}
x:
	Fn19982(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l4 == 14031 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l4
	if l4 != 0 {
		goto A
	}
	L = 8192
B:
	j = c | L
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(j)
	N = base.I32_wrap_i64(d) & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	n = 0
	if uint32(e) < 2 {
		f = n
		goto b
	}
	if uint32(N) < 2 {
		f = n
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if Q != 255 {
		goto h
	}
	if P&255 != 254 {
		goto h
	}
	S = 2
C:
	aP = Fn19993(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = aR - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	if r != 0 {
		goto E
	}
F:
	s = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(aS+aT))) = uint8(s)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(aU+aV+1))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(S)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	aX = aW | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aX)
	f = s
b:
	g = f
c:
	aY = m.G0
	m.G0 = aY + 32
	return g
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if X&144 == 0 {
		Z = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(Z)
		g = 0
		goto c
	}
	Fn19922(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		g = 0
		goto c
	}
a:
	return 0
n:
	U = int64(*(*int32)(unsafe.Add(a, uint32(b)+120)))
	h = U
	goto o
p:
	z = 1
	if l3 != z {
		goto G
	}
	aa = Fn27955(m, l1)
	a = m.M
	e = z
	d = base.I64_extend_i32_u(aa)
	c = 514
	goto e
H:
	k = l1
	o = t
I:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ab|ac == 0 {
		goto J
	}
	u = o + 2
	if u <= h {
		k = k + 2
		o = u
		goto I
	}
	e = l3
	d = h&9223372036854775806 + 2
	c = q
	goto e
G:
	q = 514
	if 0 <= h {
		goto H
	}
	e = l3
	d = t
	c = q
	goto e
J:
	e = l3
	d = o
	c = q
	goto e
q:
	A = 2
	goto r
s:
	C = B
	goto t
u:
	if 4294967293 < uint32(l4-1) {
		goto d
	}
	if l4 == 14031 {
		goto K
	}
	m.T0[l4].(func(*base.Module, int32))(m, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if av&144 != 0 {
		goto L
	}
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ax)
M:
	D = 18
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E == 0 {
		f = D
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(E)+268))
	if l == 0 {
		f = D
		goto b
	}
	F = 18
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	ay = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = ay + 1
	g = F
	goto c
K:
	if b == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ad) <= uint32(l1) {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ae) <= uint32(l1) {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l1) < uint32(ag) {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1
	goto d
i:
	ak = *(*int32)(unsafe.Add(a, _consts[99]))
	if ak != 0 {
		goto O
	}
P:
	as = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[as].(func(*base.Module, int32))(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if ai == 0 {
		goto i
	}
	Fn19856(m, b, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l1
	goto d
O:
	al = *(*int32)(unsafe.Add(a, _consts[101]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25702016
	ap = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = ap - am
	aq = 25702052
	ar = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = ar - 1
	goto P
L:
	Fn19922(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto M
v:
	if e == 1 {
		goto Q
	}
	v = 2
R:
	w = 0
	if l2 < w {
		goto S
	}
	x = w
T:
	p = x + d
	if p <= 32 {
		goto U
	}
	y = p
V:
	G = base.I32_wrap_i64(y)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G <= az {
		goto W
	}
	aC = Fn19918(m, l0, G, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto X
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = aE
Y:
	J = base.I32_wrap_i64(p)
	if J == 0 {
		j = c
		goto f
	}
	base.MemoryCopy(m, I, l1, J)
	j = c
	goto f
Q:
	v = 1
	goto R
S:
	x = v
	goto T
U:
	y = 32
	goto V
W:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	aB = aA & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aB)
	I = H
	goto Y
X:
	g = 7
	goto c
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aG == 0 {
		goto y
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+360))
	if uint32(aI) <= uint32(l1) {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+348))
	if uint32(aJ) <= uint32(l1) {
		K = 128
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+352))
	if uint32(l1) < uint32(aK) {
		goto g
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+310)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL
	j = c
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	j = c
	goto f
g:
	aM = *(*int32)(unsafe.Add(a, _consts[101]))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	K = aN
	goto k
A:
	L = 4096
	goto B
h:
	if Q != 254 {
		f = n
		goto b
	}
	R = 255
	if P&R != R {
		f = n
		goto b
	}
	S = 3
	goto C
D:
	g = 7
	goto c
E:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, T, T+2, r)
	goto F
}
func Fn19946(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, as, n, c, e, q, H, r, h, s, t, I, at, J, au, l int32
	var i, u, K, L, av, aw, N, O, P, Q, R, S, v, T, U, V int32
	var W, X, w, x, y, d, Y, f, Z, aa, b, ax, ay, az, o, z int32
	var ab, ac, ad, ae, af, aA, ag, aB, aC, ah, A, ai, aD, aE, aj, aF int32
	var ak, aG, aH, aI, al, aJ, aK, aL, B, C, aM, am, D, an, E, ao int32
	var aN, ap, aO, aP, aQ, aR, aS, F, G, aq, j int32
	var k, g, aT, aU, ar int64
	p = 0
	as = m.G0
	n = as - 16
	m.G0 = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if e <= p {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h = p
	s = r + 76
	t = e + 7
h:
	I = r + h*48
	at = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(at) < uint32(q) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(au) <= uint32(H) {
		goto b
	}
	l = J
	i = H
i:
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if u != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(av) <= 4000 {
		goto k
	}
	N = l + 12
	O = base.I32_rem_u_s(i, int32(125))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	if P == 0 {
		goto b
	}
	Q = P
	R = O
l:
	if Q == i+1 {
		goto d
	}
	S = R + 1
	if S != 125 {
		goto m
	}
	v = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(N+v<<2)))
	if T != 0 {
		Q = T
		R = v
		goto l
	}
b:
	V = h + 1
	if e <= V {
		goto e
	}
	if (e+(h^-1))&7 != 0 {
		goto o
	}
	y = V
p:
	if uint32(e-h-2) < 7 {
		goto e
	}
	d = r + y*48
	Y = e - y
q:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d+364))) = f
	*(*int32)(unsafe.Add(a, uint32(d+316))) = f
	*(*int32)(unsafe.Add(a, uint32(d+268))) = f
	*(*int32)(unsafe.Add(a, uint32(d+220))) = f
	*(*int32)(unsafe.Add(a, uint32(d+172))) = f
	*(*int32)(unsafe.Add(a, uint32(d+124))) = f
	*(*int32)(unsafe.Add(a, uint32(d+76))) = f
	*(*int32)(unsafe.Add(a, uint32(d+28))) = f
	Z = Y - 8
	if Z != 0 {
		d = d + 384
		Y = Z
		goto q
	}
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aa != 2 {
		goto r
	}
	B = e
	C = q
s:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aM + 1
	if B <= 0 {
		goto t
	}
	am = 0
	D = 16
	an = am
	E = am
	ao = B
u:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ap = aN + D
	aO = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if uint32(C) <= uint32(aO) {
		goto v
	}
	F = E
	G = ao
w:
	aq = an + 1
	if aq < G {
		D = D + 48
		an = aq
		E = F
		ao = G
		goto u
	}
	j = F
a:
	m.G0 = n + 16
	return j
g:
	j = p
	goto a
x:
	j = 0
	goto a
d:
	U = h + 1
	if U != e {
		h = U
		s = s + 48
		t = t + 7
		goto h
	}
	goto x
j:
	K = base.I32_div_u_s(i, u)
	L = *(*int32)(unsafe.Add(a, uint32(l+K<<2)+12))
	if L != 0 {
		l = L
		i = i - K*u
		goto i
	}
	goto b
k:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(i)>>3))+12)))
	if int32(uint32(aw)>>(uint(i&7)%32))&1 == 0 {
		goto b
	}
	goto d
m:
	v = S
	goto n
o:
	W = 0
	X = W
	w = s
y:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = X - 1
	if W-t&7 != x {
		X = x
		w = w + 48
		goto y
	}
	y = h - x + 1
	goto p
r:
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax != 0 {
		goto f
	}
	if aa != 4 {
		goto z
	}
A:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	ac = -1
	ad = az
	ae = 1020
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8222
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = 23765400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
f:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	aU = *(*int64)(unsafe.Add(a, uint32(c)+168))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = 8
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(ai)%32)) ^ base.I32_rotr(A, ai)
	ar = aT * (aU + 4)
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aj = m.T0[aE].(func(*base.Module, int32, int32, int32, int64) int32)(m, ah, n+12, 4, ar)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if aj != 0 {
		j = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+168))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	al = m.T0[aI].(func(*base.Module, int32, int32, int32, int64) int32)(m, ak, aC, aG, ar+4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	if al != 0 {
		j = al
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	B = aL
	C = aK
	goto s
C:
	af = 0
	aA = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ag = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, z, af, b, 8222, af)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if ag != 0 {
		j = ag
		goto a
	}
	goto f
D:
	o = *(*int32)(unsafe.Add(a, _consts[104]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	if o == 0 {
		goto C
	}
	if o <= 0 {
		goto E
	}
	ab = o
F:
	ac = o
	ad = z
	ae = ab
	goto B
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if ay == 0 {
		goto D
	}
	goto A
E:
	ab = 1020
	goto F
c:
	return 0
t:
	j = 0
	goto a
v:
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	aQ = Fn20120(m, aP, C)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	F = aQ | E
	G = aS
	goto w
}
func Fn21162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, L, j, ad, r, aJ, c, aK, aL, N, ae, aM, af, aN, aO int32
	var e, aP, aQ, ag, ah, aR, O, ai, P, Q, aS, aj, aT, aU, ak, R int32
	var aV, aW, al, aX, am, aY, S, an, T, ao, aZ, l, a0, a1, a2, U int32
	var ap, V, aq, ar, a3, as, at, a4, au, a5, av, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, g, s, t, u, v, w, x, y, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, f, W, z, A, B, X, C, aw int32
	var br, d, Y, bs, bt, bu, bv, Z, ax, bw, bx, ay, by, bz, aa, az int32
	var bA, bB, aA, bC, bD, bE, bF, bG, bH, bI, bJ, D, h, k, n, i int32
	var E, o, bK, aB, bL, ab, bM, bN, aC, bO, ac, aD, bP, bQ, bR, bS int32
	var aE, aF, F, G, H, I, aG, J, K int32
	var bT, bU, p, bV, aH, bW, q, bX, bY int64
	_, _, _ = bl, bn, bx
	aI = m.G0
	b = aI - 32
	m.G0 = b
	L = 25
	if l1 < 0 {
		F = l2
		G = l3
		H = L
		I = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if j == 0 {
		F = l2
		G = l3
		H = L
		I = b
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ad <= l1 {
		F = l2
		G = l3
		H = L
		I = b
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aK != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ae&64 == 0 {
		D = l0
		h = l1
		k = l2
		n = l3
		i = r
		E = c
		o = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ae & -65
	D = l0
	h = l1
	k = l2
	n = l3
	i = r
	E = c
	o = b
e:
	if i == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if bK != 0 {
		goto i
	}
	aB = 0
	if h != 0 {
		goto q
	}
	ab = aB
r:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + ab
	bN = *(*int32)(unsafe.Add(a, uint32(i+h<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(n))) = bN - ab
	J = aB
	K = o
f:
	m.G0 = K + 32
	return J
c:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aG
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	J = H
	K = I
	goto f
s:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if aM&64 == 0 {
		D = l0
		h = l1
		k = l2
		n = l3
		i = r
		E = c
		o = b
		goto e
	}
	af = 7
	aN = Fn19861(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		f = l0
		W = l1
		z = l2
		A = l3
		B = af
		X = c
		C = b
		goto j
	}
	e = Fn19863(m, base.I64_extend_i32_u(ad<<4))
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if e == 0 {
		f = l0
		W = l1
		z = l2
		A = l3
		B = af
		X = c
		C = b
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ag = aQ << 4
	if ag != 0 {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 0 < ah {
		goto v
	}
w:
	R = Fn21006(m, l0, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aW <= 0 {
		s = l0
		t = l1
		u = l2
		v = l3
		w = R
		x = c
		y = b
		goto g
	}
	if R != 0 {
		s = l0
		t = l1
		u = l2
		v = l3
		w = R
		x = c
		y = b
		goto g
	}
	p = 0
x:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = Fn21007(m, c, aX, base.I32_wrap_i64(p), b+12, b+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if am != 0 {
		g = am
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p<<32 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ao = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if 0 < ao {
		goto y
	}
z:
	if T == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a4 == 0 {
		goto B
	}
C:
	av = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if av != 0 {
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+80))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, ba, b+16, 4, T, an, bb, bc, 14187)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = bf
d:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	aH = p + 1
	bW = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	if bW <= aH {
		s = l0
		t = l1
		u = l2
		v = l3
		w = g
		x = c
		y = b
		goto g
	}
	if g == 0 {
		p = aH
		goto x
	}
	s = l0
	t = l1
	u = l2
	v = l3
	w = g
	x = c
	y = b
g:
	bh = *(*int32)(unsafe.Add(a, _consts[99]))
	if bh != 0 {
		goto E
	}
F:
	bp = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[bp].(func(*base.Module, int32))(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f = s
	W = t
	z = u
	A = v
	B = w
	X = x
	C = y
j:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if aw != 0 {
		goto G
	}
H:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bI & -65
	if B != 0 {
		F = z
		G = A
		H = B
		I = C
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	D = f
	h = W
	k = z
	n = A
	i = bJ
	E = X
	o = C
	goto e
p:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aL&-3 != 1 {
		goto s
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	J = N
	K = b
	goto f
a:
	return 0
t:
	base.MemoryFill(m, e, int32(0), ag)
	goto u
v:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	O = aR
	ai = ah
	P = e + 12
I:
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	if r != 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aS == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(aT)+24))
	if bT != bU {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aU == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
J:
	ak = ai - 1
	if ak != 0 {
		O = O + 4
		ai = ak
		P = P + 16
		goto I
	}
	goto w
k:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	goto J
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	l = 0
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+l<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	U = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if U == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if ap <= 0 {
		goto n
	}
	V = U + 4
	aq = ap
L:
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	if p == bV {
		goto m
	}
	ar = aq - 1
	if ar != 0 {
		V = V + 4
		aq = ar
		goto L
	}
n:
	as = 0
M:
	*(*int32)(unsafe.Add(a, uint32(e+l<<4)+8)) = as
	at = l + 1
	if at != ao {
		l = at
		goto K
	}
	goto z
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(e+l<<4)+12))
	if a3 != 0 {
		goto n
	}
	as = 1
	goto M
A:
	g = 0
	goto d
B:
	au = Fn21022(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if au != 0 {
		g = au
		goto d
	}
	goto C
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a7 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a6, b+16, 4, T, an, 14187)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = a8
	goto d
E:
	bi = *(*int32)(unsafe.Add(a, _consts[101]))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 25702016
	bm = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = bm - bj
	bn = 25702052
	bo = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = bo - 1
	goto F
G:
	br = *(*int32)(unsafe.Add(a, uint32(f)+52))
	d = *(*int32)(unsafe.Add(a, uint32(br)+8))
	q = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	Y = 0
	bs = m.G0
	m.G0 = bs - 32
	bt = m.G0
	if bt < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bu {
	case 0, 4, 9:
		goto b
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bE = Fn21171(m, bD, q)
	a = m.M
	if bE == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bG = Fn21171(m, bF, q)
	a = m.M
	if bG != 0 {
		goto h
	}
b:
	bH = m.G0
	m.G0 = bH + 32
	goto H
N:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn21172(m, d)
	a = m.M
	goto b
Q:
	aa = d + 40
	az = Y
R:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	bB = Fn21171(m, bA, q)
	a = m.M
	if bB == 0 {
		goto h
	}
	aA = az + 1
	bC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aA < bC {
		aa = aa + 4
		az = aA
		goto R
	}
	goto b
P:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bz <= 0 {
		goto b
	}
	goto Q
O:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bv <= 0 {
		goto b
	}
	Z = d + 40
	ax = Y
S:
	bw = *(*int32)(unsafe.Add(a, uint32(Z)))
	bx = Fn21171(m, bw, q)
	a = m.M
	ay = ax + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay < by {
		Z = Z + 4
		ax = ay
		goto S
	}
	goto b
i:
	aC = *(*int32)(unsafe.Add(a, uint32(D)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(bO+h<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bP != 0 {
		goto o
	}
	bX = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(bQ)+24))
	if bX != bY {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aF = bS
T:
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	J = 0
	K = o
	goto f
q:
	bL = *(*int32)(unsafe.Add(a, uint32(i+h<<2+20)))
	ab = bL
	goto r
o:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	aF = aE
	goto T
}
func Fn21191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, bp, g, k, aB, d, L, n, t, N, aC, aD, u, O, aE, aF int32
	var aG, aH, o, P, Q, aI, aJ, aK, v, b, bq, aL, aM, R, aN, S int32
	var w, x, br, T, U, V, W, bs, aO, aP, bt, i, aQ, X, aR, Y int32
	var y, z, bu, q, Z, aa, bv, aS, bw, aT, aU, A, ab, e, bx, by int32
	var aV, aW, bz, bA, bB, ac, ad, bC, bD, bE, bF, r, aX, aY, l, B int32
	var C, ae, aZ, D, af, a0, a1, a2, a3, a4, ag, p, ah, a5, a6, a7 int32
	var ai, c, bG, a8, a9, aj, ba, ak, E, F, bH, al, am, an, ao, bI int32
	var bb, bc, bJ, j, bd, ap, be, aq, G, H, bK, s, ar, as, bL, bf int32
	var bM, bg, bh, I, at, au, bi, f, bj, bN, bk, av, bO, bP, bl, aw int32
	var bQ, J, bm, h, bR, bS, bn, bo, bT, bU, bV, ax, ay, bW, bX, bY int32
	var bZ, K, az int32
	var b0 int64
	_, _, _, _ = br, bu, bH, bK
	aA = 0
	bp = m.G0
	g = bp - 48
	m.G0 = g
	if l3 != 0 {
		goto m
	}
	k = aA
n:
	aB = l3
	d = g + 16
	L = aA
o:
	n = aB
p:
	*(*int32)(unsafe.Add(a, uint32(g+4+L<<2))) = n - l3
	if uint32(k) <= uint32(n) {
		goto q
	}
	t = n + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(N) < 192 {
		goto r
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[105]))))
	if uint32(k) <= uint32(t) {
		o = aC
		P = t
		goto f
	}
	aD = k - 1 - n
	u = t
	O = aC
s:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aE&192 != 128 {
		o = O
		P = u
		goto f
	}
	aF = aE&63 | O<<6
	aG = 1
	aH = aD - aG
	if aH != 0 {
		aD = aH
		u = u + aG
		O = aF
		goto s
	}
	o = aF
	P = k
f:
	Q = 65533
	if o&-2048 == 55296 {
		goto t
	}
	aI = o
u:
	if uint32(o) < 128 {
		goto v
	}
	aJ = aI
w:
	if o&-2 == 65534 {
		goto x
	}
	aK = aJ
y:
	v = P
	b = aK
z:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq != 0 {
		goto A
	}
	e = b
B:
	if e == 0 {
		n = v
		goto p
	}
	if uint32(e) <= 127 {
		goto C
	}
	if uint32(e) <= 2047 {
		goto D
	}
	if uint32(e) <= 65535 {
		goto E
	}
	ac = 63
	ad = 128
	bC = e&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bC)
	bD = int32(uint32(e)>>6)&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bD)
	bE = int32(uint32(e)>>12)&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bE)
	bF = int32(uint32(e)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bF)
	r = d + 4
a:
	aX = L + 1
	if aX != 3 {
		aB = v
		d = r
		L = aX
		goto o
	}
	aY = 1
	l = v
	B = r
g:
	if uint32(k) <= uint32(l) {
		goto F
	}
	C = l + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 192 <= uint32(ae) {
		goto G
	}
	ai = C
	c = ae
H:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bG != 0 {
		goto I
	}
	au = c
J:
	if au == 0 {
		l = ai
		goto g
	}
	bi = ai
	f = au
K:
	bj = g + 16
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = l - l3
	av = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, 0, bj, B-bj, bN, bk)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto L
	}
	if f == 0 {
		az = av
		goto b
	}
	if av != 0 {
		az = av
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if 192 <= uint32(bP) {
		goto M
	}
	J = g + 16 | aY
N:
	bm = B - J
	if bm != 0 {
		goto O
	}
P:
	h = B + (g + 16 - J)
	if uint32(f) <= 127 {
		goto Q
	}
	if uint32(f) <= 2047 {
		goto R
	}
	if uint32(f) <= 65535 {
		goto S
	}
	ax = 63
	ay = 128
	bW = f&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(bW)
	bX = int32(uint32(f)>>6)&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bX)
	bY = int32(uint32(f)>>12)&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bY)
	bZ = int32(uint32(f)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bZ)
	K = h + 4
c:
	b0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bk
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = b0
	l = bi
	B = K
	goto g
m:
	k = l3 + l4
	goto n
b:
	m.G0 = g + 48
	return az
q:
	az = 0
	goto b
r:
	v = t
	b = N
	goto z
t:
	aI = Q
	goto u
v:
	aJ = Q
	goto w
x:
	aK = Q
	goto y
A:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b <= 127 {
		goto T
	}
	if uint32(b) <= 65535 {
		goto U
	}
	aT = 40
	if uint32(b-66560) < uint32(aT) {
		goto V
	}
	aU = b
W:
	A = aU
d:
	ab = A
h:
	e = ab
	goto B
T:
	if uint32(b-65) < 26 {
		goto X
	}
	aM = b
Y:
	ab = aM
	goto h
X:
	aM = b | 32
	goto Y
U:
	R = 0
	aN = -1
	S = 162
Z:
	w = int32(uint32(R+S) >> 1)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[106]))))
	br = base.B2i32(uint32(b) < uint32(x))
	if uint32(b) < uint32(x) {
		goto aa
	}
	T = w
ab:
	if uint32(b) < uint32(x) {
		goto ac
	}
	U = S
ad:
	if uint32(b) < uint32(x) {
		goto ae
	}
	V = w + 1
af:
	if V <= U {
		R = V
		aN = T
		S = U
		goto Z
	}
	W = T << 2
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[107]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[106]))))
	if uint32(bs+aO) <= uint32(b) {
		i = b
		goto i
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[108]))))
	if aP&(b^aO)&1 != 0 {
		i = b
		goto i
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aP&254)+uint32(_consts[109]))))
	i = (bt + b) & 65535
i:
	if aL == 0 {
		A = i
		goto d
	}
	aQ = 0
	X = 125
	aR = aQ
	Y = aQ
ag:
	y = base.I32_div_s(X+Y, int32(2))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[110]))))
	bu = base.B2i32(uint32(i<<3|7) < uint32(z))
	if uint32(i<<3|7) < uint32(z) {
		goto ah
	}
	q = y
ai:
	if uint32(i<<3|7) < uint32(z) {
		goto aj
	}
	Z = X
ak:
	if uint32(i<<3|7) < uint32(z) {
		goto al
	}
	aa = y + 1
am:
	if aa <= Z {
		X = Z
		aR = q
		Y = aa
		goto ag
	}
	if aL != 2 {
		goto an
	}
ao:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[110]))))
	if uint32(int32(uint32(aS)>>3)+aS&7) < uint32(i) {
		A = i
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[111]))))
	ab = bw & 127
	goto h
aa:
	T = aN
	goto ab
ac:
	U = w - 1
	goto ad
ae:
	V = R
	goto af
ah:
	q = aR
	goto ai
aj:
	Z = y - 1
	goto ak
al:
	aa = Y
	goto am
an:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[111]))))
	if bv < 0 {
		A = i
		goto d
	}
	goto ao
V:
	aU = b + aT
	goto W
C:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	r = d + 1
	goto a
D:
	bx = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bx)
	by = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(by)
	r = d + 2
	goto a
E:
	aV = 63
	aW = 128
	bz = e&aV | aW
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bz)
	bA = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bA)
	bB = int32(uint32(e)>>6)&aV | aW
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bB)
	r = d + 3
	goto a
F:
	bi = l
	f = 0
	goto K
G:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[105]))))
	if uint32(k) <= uint32(C) {
		ag = C
		p = aZ
		goto j
	}
	D = C
	af = aZ
	a0 = k - aY - l
ap:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a1&192 != 128 {
		ag = D
		p = af
		goto j
	}
	a2 = a1&63 | af<<6
	a3 = 1
	a4 = a0 - a3
	if a4 != 0 {
		D = D + a3
		af = a2
		a0 = a4
		goto ap
	}
	ag = k
	p = a2
j:
	ah = 65533
	if p&-2048 == 55296 {
		goto aq
	}
	a5 = p
ar:
	if uint32(p) < 128 {
		goto as
	}
	a6 = a5
at:
	if p&-2 == 65534 {
		goto au
	}
	a7 = a6
av:
	ai = ag
	c = a7
	goto H
aq:
	a5 = ah
	goto ar
as:
	a6 = ah
	goto at
au:
	a7 = ah
	goto av
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= 127 {
		goto aw
	}
	if uint32(c) <= 65535 {
		goto ax
	}
	bg = 40
	if uint32(c-66560) < uint32(bg) {
		goto ay
	}
	bh = c
az:
	I = bh
e:
	at = I
k:
	au = at
	goto J
aw:
	if uint32(c-65) < 26 {
		goto aA
	}
	a9 = c
aB:
	at = a9
	goto k
aA:
	a9 = c | 32
	goto aB
ax:
	aj = 0
	ba = -1
	ak = 162
aC:
	E = int32(uint32(aj+ak) >> 1)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[106]))))
	bH = base.B2i32(uint32(c) < uint32(F))
	if uint32(c) < uint32(F) {
		goto aD
	}
	al = E
aE:
	if uint32(c) < uint32(F) {
		goto aF
	}
	am = ak
aG:
	if uint32(c) < uint32(F) {
		goto aH
	}
	an = E + 1
aI:
	if an <= am {
		aj = an
		ba = al
		ak = am
		goto aC
	}
	ao = al << 2
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[107]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+uint32(_consts[106]))))
	if uint32(bI+bb) <= uint32(c) {
		j = c
		goto l
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[108]))))
	if bc&(c^bb)&1 != 0 {
		j = c
		goto l
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bc&254)+uint32(_consts[109]))))
	j = (bJ + c) & 65535
l:
	if a8 == 0 {
		I = j
		goto e
	}
	bd = 0
	ap = 125
	be = bd
	aq = bd
aJ:
	G = base.I32_div_s(ap+aq, int32(2))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[110]))))
	bK = base.B2i32(uint32(j<<3|7) < uint32(H))
	if uint32(j<<3|7) < uint32(H) {
		goto aK
	}
	s = G
aL:
	if uint32(j<<3|7) < uint32(H) {
		goto aM
	}
	ar = ap
aN:
	if uint32(j<<3|7) < uint32(H) {
		goto aO
	}
	as = G + 1
aP:
	if as <= ar {
		ap = ar
		be = s
		aq = as
		goto aJ
	}
	if a8 != 2 {
		goto aQ
	}
aR:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[110]))))
	if uint32(int32(uint32(bf)>>3)+bf&7) < uint32(j) {
		I = j
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))))
	at = bM & 127
	goto k
aD:
	al = ba
	goto aE
aF:
	am = E - 1
	goto aG
aH:
	an = aj
	goto aI
aK:
	s = be
	goto aL
aM:
	ar = G - 1
	goto aN
aO:
	as = aq
	goto aP
aQ:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))))
	if bL < 0 {
		I = j
		goto e
	}
	goto aR
ay:
	bh = c + bg
	goto az
L:
	return 0
M:
	bl = g + 16
aS:
	aw = bl + 1
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if bQ < -64 {
		bl = aw
		goto aS
	}
	J = aw
	goto N
O:
	base.MemoryCopy(m, g+16, J, bm)
	goto P
Q:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	K = h + 1
	goto c
R:
	bR = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bR)
	bS = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bS)
	K = h + 2
	goto c
S:
	bn = 63
	bo = 128
	bT = f&bn | bo
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bT)
	bU = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bU)
	bV = int32(uint32(f)>>6)&bn | bo
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bV)
	K = h + 3
	goto c
}
func Fn21694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aq, b, ar, as, at, u, J, K, d, i, v, au, L, N, O int32
	var P, av, aw, w, ax, Q, x, q, ay, az, aA, aB, aC, y, R, S int32
	var e, j, z, aD, T, U, V, W, aE, aF, A, aG, X, B, r, aH int32
	var aI, aJ, aK, Y, aL, aM, aN, aO, aP, Z, C, aQ, aR, aS, aa, ab int32
	var ac, aT, aU, aV, k, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, c int32
	var D, a9, ba, bb, bc, bd, be, bf, bg, bh, ad, ae, E, af, ag, l int64
	var F, ah, bi, bj, ai, bk, f, n, aj, o, G, ak, bl, bm, bn, g int64
	var p, s, al, am, bo, bp, an, ao, ap, H, h, bq, br, bs, I, bt int64
	var bu, bv, bw, bx int64
	_ = a7
	t = 0
	D = 0
	aq = m.G0
	b = aq - 160
	m.G0 = b
	ar = Fn21704(m, l0, l1)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if as&1 != 0 {
		c = t
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if at != 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if aC == 0 {
		goto i
	}
	y = b + 112
	R = 0
	S = 16394
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(R)
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if j == 0 {
		goto l
	}
	z = j << 1
m:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(z+(e+84)))))
	if S == aD {
		goto c
	}
	T = z - 2
	if T != 0 {
		z = T
		goto m
	}
	if 14 < uint32(j) {
		goto c
	}
	U = j
n:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(e+U<<(uint(V)%32))+86)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	W = j + V
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(W)
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(W)
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+1192))
	be = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+1088))
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	A = m.T0[aF].(func(*base.Module, int32, float64, float64, float64, float64) int32)(m, aE, base.F64_convert_i64_s(bd), base.F64_convert_i64_s(be), base.F64_convert_i64_s(bf), base.F64_convert_i64_s(bg))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	X = b + 112
	B = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if B == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	if r == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if aH != 764702 {
		goto d
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(r)+84)))
	if uint32(aI) < uint32(B) {
		goto d
	}
	aJ = B - 1
	*(*uint16)(unsafe.Add(a, uint32(r)+84)) = uint16(aJ)
d:
	if A == 0 {
		goto o
	}
	if A == 268435457 {
		goto i
	}
	Fn21447(m, l0, 8902709, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = 42
b:
	m.G0 = b + 160
	return c
i:
	if ar == 0 {
		c = t
		goto b
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+1360))
	ad = base.I64_div_s(bh, int64(1000000))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if Y&8 == 0 {
		goto p
	}
	C = Y
q:
	E = 0
	if C&2 == 0 {
		f = E
		n = E
		goto e
	}
	af = 0
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+1104))
	if ag <= af {
		f = E
		n = af
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+1088))
	F = base.I64_div_s(l, ag)
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	if 10001 <= l {
		goto r
	}
	ai = 0
	if l <= ai {
		f = F
		n = ai
		goto e
	}
	bk = base.I64_div_s(ah*100, l)
	f = F
	n = bk
e:
	if C&4 == 0 {
		goto s
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+1208))
	if aj <= 0 {
		goto t
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+1192))
	G = base.I64_div_s(o, aj)
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	if 10001 <= o {
		goto u
	}
	if o <= 0 {
		g = G
		p = D
		goto f
	}
	bn = base.I64_div_s(ak*100, o)
	g = G
	p = bn
f:
	if g < f {
		goto v
	}
	s = g
w:
	al = 0
	if al < s {
		goto x
	}
	am = al
y:
	Fn21705(m, b+104, am)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn21705(m, b+96, s)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn21705(m, b+88, ad)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	an = bo + bp
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if aa&2 != 0 {
		goto z
	}
	ab = 1096
A:
	ao = *(*int64)(unsafe.Add(a, uint32(l0+ab)))
	if aa&4 != 0 {
		goto B
	}
	ac = 1200
C:
	ap = *(*int64)(unsafe.Add(a, uint32(l0+ac)))
	H = ao + ap
	if base.B2i32(ap < 0)^base.B2i32(H < ao) != 0 {
		goto D
	}
	h = H
E:
	if 10001 <= h {
		goto F
	}
	if h <= 0 {
		I = 0
		goto j
	}
	bs = base.I64_div_s(an*100, h)
	I = bs
j:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	aU = Fn21706(m, h, b+112|14)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	k = Fn21706(m, bt, b+112)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	aX = Fn21706(m, bu, k+7)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+1208))
	aZ = Fn21706(m, bv, k+21)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+1104))
	a1 = Fn21706(m, bw, k+28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+1304))
	a3 = Fn21706(m, bx, k+35)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = a3
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a1
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aX
	*(*int64)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	*(*int64)(unsafe.Add(a, uint32(b+16))) = p
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn21622(m, aT, 8564027, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	a7 = Fn27888(m, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = t
	goto b
k:
	u = b + 112
	J = 0
	K = 16399
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(J)
	if l0 == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto g
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	if i == 0 {
		goto G
	}
	v = i << 1
H:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(v+(d+84)))))
	if K == au {
		goto g
	}
	L = v - 2
	if L != 0 {
		v = L
		goto H
	}
	if 14 < uint32(i) {
		goto g
	}
	N = i
I:
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(d+N<<(uint(O)%32))+86)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	P = i + O
	*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(P)
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+1192))
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+1088))
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	w = m.T0[aw].(func(*base.Module, int32, int64, int64, int64, int64) int32)(m, av, a9, ba, bb, bc)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = b + 112
	x = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if x == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay != 764702 {
		goto h
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(q)+84)))
	if uint32(az) < uint32(x) {
		goto h
	}
	aA = x - 1
	*(*uint16)(unsafe.Add(a, uint32(q)+84)) = uint16(aA)
h:
	if w == 0 {
		goto J
	}
	if w == 268435457 {
		goto i
	}
	Fn21447(m, l0, 8902709, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = 42
	goto b
G:
	N = J
	goto I
a:
	return 0
J:
	c = w
	goto b
l:
	U = R
	goto n
o:
	c = A
	goto b
p:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if ae != 0 {
		goto K
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	Fn21622(m, aN, 9324214, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	Z = aP | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(Z)
	C = Z
	goto q
K:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn21622(m, aL, 9322174, b+80)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto L
r:
	bi = base.I64_div_u_s(l, int64(100))
	bj = base.I64_div_s(ah, bi)
	f = F
	n = bj
	goto e
s:
	g = 0
	p = D
	goto f
t:
	g = 0
	p = D
	goto f
u:
	bl = base.I64_div_u_s(o, int64(100))
	bm = base.I64_div_s(ak, bl)
	g = G
	p = bm
	goto f
v:
	s = f
	goto w
x:
	am = s - ad
	goto y
z:
	ab = 1088
	goto A
B:
	ac = 1192
	goto C
D:
	h = H>>63 ^ int64(-9223372036854775807-1)
	goto E
F:
	bq = base.I64_div_u_s(h, int64(100))
	br = base.I64_div_s(an, bq)
	I = br
	goto j
}
func Fn22343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aF, aG, aH, aI, J, o, aJ, b, u, K, aK, L, aL, aM, aN int32
	var k, aO, aP, aQ, aR, N, O, P, c, f, l, p, i, Q, v, w int32
	var R, aS, aT, aU, aV, aW, S, T, x, U, V, W, q, aX, y, aY int32
	var aZ, a0, z, g, A, d, X, Y, B, Z, C, aa, ab, ac, ad, ae int32
	var D, a1, r, a2, a3, j, E, af, a4, ag, ah, a5, F, ai, a6, aj int32
	var ak, a7, al, am, an, G, ao, a8, ap, s, aq, ar, as, h, at, e int32
	var au, av, H, aw, I, ax, ay, az, aA, aB, aC, a9, n, aD, ba, aE int32
	var bb, bc, bd int32
	t = 0
	aF = m.G0
	m.G0 = aF - 32
	aG = m.G0
	if aG < t {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < aH {
		goto e
	}
	aE = t
f:
	bb = Fn22344(m, l0, aE)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = m.G0
	m.G0 = bd + 32
	return bb
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	J = aI - 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = aJ
	u = t
g:
	K = u << 2
	aK = *(*int32)(unsafe.Add(a, uint32(o+72+K)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	k = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aK, L*aL, L, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(aP) < uint32(J) {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = base.I32_rem_u_s(aR, N)
	if O != 0 {
		goto i
	}
	P = N
j:
	c = P
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = base.I32_rem_u_s(l, f)
	if 0 < p {
		goto l
	}
	i = p
m:
	if c <= 0 {
		D = p
		goto c
	}
	Q = l1 + K
	if i <= 0 {
		goto n
	}
	x = 7
	U = i << (uint(x) % 32)
	V = l << (uint(x) % 32)
	W = i & x
	q = 0
o:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = *(*int32)(unsafe.Add(a, uint32(k+q<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b, aX, y, q<<3, 0, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = V + y
	if U != 0 {
		goto p
	}
q:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(z-128))))
	A = 0
	if base.B2i32(uint32(i) < 8) == A {
		goto r
	}
	Z = A
s:
	C = V + y + Z<<7
	aa = W
t:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(g)
	ab = C + 128
	ac = aa - 1
	if ac != 0 {
		C = ab
		aa = ac
		goto t
	}
	ad = ab
u:
	ae = q + 1
	if ae != c {
		q = ae
		goto o
	}
	D = ad
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a1 != J {
		n = D
		goto b
	}
	r = l + i
	a2 = base.I32_div_u_s(r, f)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a3 <= c {
		n = r
		goto b
	}
	j = r << 7
	if uint32(r) < uint32(f) {
		goto v
	}
	if f <= 0 {
		goto w
	}
	al = 7
	am = f << (uint(al) % 32)
	an = f & al
	G = c
x:
	ao = k + G<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if j != 0 {
		goto y
	}
z:
	s = ap
	aq = 0
	ar = a8
A:
	as = am + ar
	h = int32(*(*uint16)(unsafe.Add(a, uint32(as-128))))
	at = 0
	if 8 <= uint32(f) {
		goto B
	}
	aw = at
C:
	I = s + aw<<7
	ax = an
D:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(h)
	ay = I + 128
	az = ax - 1
	if az != 0 {
		I = ay
		ax = az
		goto D
	}
	aA = ay
E:
	aB = aq + 1
	if uint32(aB) < uint32(a2) {
		s = s + am
		aq = aB
		ar = as
		goto A
	}
	aC = G + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC < a9 {
		G = aC
		goto x
	}
	n = aA
b:
	aD = u + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aD < ba {
		b = b + 84
		u = aD
		goto g
	}
	aE = n
	goto f
a:
	return 0
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = aQ
	goto k
i:
	P = O
	goto j
l:
	i = f - p
	goto m
n:
	v = 0
	w = k
	R = c
F:
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b, aS, aT, v, 0, l)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	S = v + 8
	T = R - 1
	if T != 0 {
		v = S
		w = w + 4
		R = T
		goto F
	}
	D = S
	goto c
p:
	base.MemoryFill(m, z, int32(0), U)
	goto q
r:
	d = z
	X = A
G:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+896))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+768))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+640))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+512))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+384))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+256))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+128))) = uint16(g)
	Y = d + 1024
	B = X + 8
	if i&2147483640 != B {
		d = Y
		X = B
		goto G
	}
	if W == 0 {
		ad = Y
		goto u
	}
	Z = B
	goto s
v:
	E = k + c<<2
	af = c
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if j != 0 {
		goto I
	}
J:
	ag = E + 4
	ah = af + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah < a5 {
		E = ag
		af = ah
		goto H
	}
	n = ag
	goto b
I:
	base.MemoryFill(m, a4, int32(0), j)
	goto J
w:
	F = k + c<<2
	ai = c
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if j != 0 {
		goto L
	}
M:
	aj = F + 4
	ak = ai + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak < a7 {
		F = aj
		ai = ak
		goto K
	}
	n = aj
	goto b
L:
	base.MemoryFill(m, a6, int32(0), j)
	goto M
y:
	base.MemoryFill(m, ap, int32(0), j)
	goto z
B:
	e = s
	au = at
N:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+896))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+768))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+640))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+512))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+384))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+256))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+128))) = uint16(h)
	av = e + 1024
	H = au + 8
	if f&2147483640 != H {
		e = av
		au = H
		goto N
	}
	if an == 0 {
		aA = av
		goto E
	}
	aw = H
	goto C
}
func Fn22347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aF, aG, aH, aI, J, o, aJ, b, u, K, aK, L, aL, aM, aN int32
	var k, aO, aP, aQ, aR, N, O, P, c, f, l, p, i, Q, v, w int32
	var R, aS, aT, aU, aV, aW, S, T, x, U, V, W, q, aX, y, aY int32
	var aZ, a0, z, g, A, d, X, Y, B, Z, C, aa, ab, ac, ad, ae int32
	var D, a1, r, a2, a3, j, E, af, a4, ag, ah, a5, F, ai, a6, aj int32
	var ak, a7, al, am, an, G, ao, a8, ap, s, aq, ar, as, h, at, e int32
	var au, av, H, aw, I, ax, ay, az, aA, aB, aC, a9, n, aD, ba, aE int32
	var bb, bc, bd int32
	t = 0
	aF = m.G0
	m.G0 = aF - 32
	aG = m.G0
	if aG < t {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < aH {
		goto e
	}
	aE = t
f:
	bb = Fn22344(m, l0, aE)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = m.G0
	m.G0 = bd + 32
	return bb
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	J = aI - 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = aJ
	u = t
g:
	K = u << 2
	aK = *(*int32)(unsafe.Add(a, uint32(o+72+K)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	k = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aK, L*aL, L, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(aP) < uint32(J) {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = base.I32_rem_u_s(aR, N)
	if O != 0 {
		goto i
	}
	P = N
j:
	c = P
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = base.I32_rem_u_s(l, f)
	if 0 < p {
		goto l
	}
	i = p
m:
	if c <= 0 {
		D = p
		goto c
	}
	Q = l1 + K
	if i <= 0 {
		goto n
	}
	x = 7
	U = i << (uint(x) % 32)
	V = l << (uint(x) % 32)
	W = i & x
	q = 0
o:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = *(*int32)(unsafe.Add(a, uint32(k+q<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b, aX, y, q<<3, 0, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = V + y
	if U != 0 {
		goto p
	}
q:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(z-128))))
	A = 0
	if base.B2i32(uint32(i) < 8) == A {
		goto r
	}
	Z = A
s:
	C = V + y + Z<<7
	aa = W
t:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(g)
	ab = C + 128
	ac = aa - 1
	if ac != 0 {
		C = ab
		aa = ac
		goto t
	}
	ad = ab
u:
	ae = q + 1
	if ae != c {
		q = ae
		goto o
	}
	D = ad
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a1 != J {
		n = D
		goto b
	}
	r = l + i
	a2 = base.I32_div_u_s(r, f)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a3 <= c {
		n = r
		goto b
	}
	j = r << 7
	if uint32(r) < uint32(f) {
		goto v
	}
	if f <= 0 {
		goto w
	}
	al = 7
	am = f << (uint(al) % 32)
	an = f & al
	G = c
x:
	ao = k + G<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if j != 0 {
		goto y
	}
z:
	s = ap
	aq = 0
	ar = a8
A:
	as = am + ar
	h = int32(*(*uint16)(unsafe.Add(a, uint32(as-128))))
	at = 0
	if 8 <= uint32(f) {
		goto B
	}
	aw = at
C:
	I = s + aw<<7
	ax = an
D:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(h)
	ay = I + 128
	az = ax - 1
	if az != 0 {
		I = ay
		ax = az
		goto D
	}
	aA = ay
E:
	aB = aq + 1
	if uint32(aB) < uint32(a2) {
		s = s + am
		aq = aB
		ar = as
		goto A
	}
	aC = G + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC < a9 {
		G = aC
		goto x
	}
	n = aA
b:
	aD = u + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aD < ba {
		b = b + 84
		u = aD
		goto g
	}
	aE = n
	goto f
a:
	return 0
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = aQ
	goto k
i:
	P = O
	goto j
l:
	i = f - p
	goto m
n:
	v = 0
	w = k
	R = c
F:
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b, aS, aT, v, 0, l)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	S = v + 8
	T = R - 1
	if T != 0 {
		v = S
		w = w + 4
		R = T
		goto F
	}
	D = S
	goto c
p:
	base.MemoryFill(m, z, int32(0), U)
	goto q
r:
	d = z
	X = A
G:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+896))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+768))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+640))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+512))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+384))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+256))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+128))) = uint16(g)
	Y = d + 1024
	B = X + 8
	if i&2147483640 != B {
		d = Y
		X = B
		goto G
	}
	if W == 0 {
		ad = Y
		goto u
	}
	Z = B
	goto s
v:
	E = k + c<<2
	af = c
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if j != 0 {
		goto I
	}
J:
	ag = E + 4
	ah = af + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah < a5 {
		E = ag
		af = ah
		goto H
	}
	n = ag
	goto b
I:
	base.MemoryFill(m, a4, int32(0), j)
	goto J
w:
	F = k + c<<2
	ai = c
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if j != 0 {
		goto L
	}
M:
	aj = F + 4
	ak = ai + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak < a7 {
		F = aj
		ai = ak
		goto K
	}
	n = aj
	goto b
L:
	base.MemoryFill(m, a6, int32(0), j)
	goto M
y:
	base.MemoryFill(m, ap, int32(0), j)
	goto z
B:
	e = s
	au = at
N:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+896))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+768))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+640))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+512))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+384))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+256))) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(e+128))) = uint16(h)
	av = e + 1024
	H = au + 8
	if f&2147483640 != H {
		e = av
		au = H
		goto N
	}
	if an == 0 {
		aA = av
		goto E
	}
	aw = H
	goto C
}
func Fn24394(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var Z, a7, a8, aa, ab, ac, ad, ae, w, a9, af, ba, b, i, c, ag int32
	var d, ah, bb, bc, ai, aj, x, ak, e, j, al, o, y, am, an, z int32
	var A, ao, ap, aq, B, C, ar, as, p, k, bd, q, D, r, at, au int32
	var E, av, aw, ax, ay, az, aA, aB, F, be, aC, aD, aE, G, aF, aG int32
	var bf, aH, bg, aI, aJ, g, H, aK, f, l, aL, s, I, aM, aN, J int32
	var K, aO, aP, aQ, L, N, aR, aS, t, n, bh, u, O, v, aT, aU int32
	var aV, aW, aX, aY, aZ, P, a0, Q, a1, R, S, a2, T, bi, a3, a4 int32
	var U int32
	var a5, V, h, a6, W, X, Y int64
	_, _ = bd, bh
	Z = base.I32_wrap_i64(l1) & 3
	if 2 <= uint32(Z) {
		goto i
	}
	ad = Z
	h = l1
j:
	ae = 256
	if h&8 != 0 {
		U = ae
		goto c
	}
	if ad != 0 {
		goto k
	}
	w = 1280
l:
	if h&3 != 0 {
		goto m
	}
	X = h
n:
	if X&8 != 0 {
		U = ae
		goto c
	}
	Y = X
	b = w
d:
	i = l0 + 24
	c = base.I32_wrap_i64(int64(uint64(Y) >> 32))
	if l2 == 1 {
		goto o
	}
	if l1&3 != 2 {
		goto p
	}
	aE = base.I32_wrap_i64(int64(uint64(l1) >> 48))
q:
	if c == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = 1
	aJ = bg - aI
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aJ <= H+aI {
		v = H
		goto a
	}
	aK = 4
	f = H
	l = aJ
s:
	aL = 2
	s = base.I32_div_s(f+l, aL)
	I = s << (uint(aL) % 32)
	aM = *(*int32)(unsafe.Add(a, uint32(g+I)))
	if aM&128 == 0 {
		t = s
		n = aM
		goto e
	}
	aN = s + 1
	if aN == l {
		goto f
	}
	J = aN
	K = I + (g + aK)
t:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if aO&128 != 0 {
		goto u
	}
	t = J
	n = aO
e:
	bh = base.B2i32(uint32(c) < uint32(n&-256))
	if uint32(c) < uint32(n&-256) {
		goto v
	}
	u = t
w:
	if uint32(c) < uint32(n&-256) {
		goto x
	}
	O = l
y:
	if u+1 < O {
		f = u
		l = O
		goto s
	}
	v = u
a:
	aT = 83887360
	aU = v + 1
	aV = *(*int32)(unsafe.Add(a, uint32(g+aU<<2)))
	aW = aV & -129
	if uint32(aT) <= uint32(aW) {
		goto z
	}
	aX = aW
A:
	if aV&128 != 0 {
		goto B
	}
	aY = 83887360
C:
	aZ = aU
	P = aY
	a0 = g
	Q = 256
D:
	a1 = b<<16 | aE
	if uint32(P) < uint32(a1) {
		goto E
	}
	a4 = Q
F:
	U = a4 & 65535
c:
	return U
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	a5 = l1
G:
	aa = base.I32_wrap_i64(int64(uint64(a5)>>28)) & 1048575
	if a8 <= aa {
		goto H
	}
	ab = 3
	V = *(*int64)(unsafe.Add(a, uint32(a7+aa<<(uint(ab)%32))))
	ac = base.I32_wrap_i64(V) & ab
	if 1 < uint32(ac) {
		a5 = V
		goto G
	}
	ad = ac
	h = V
	goto j
H:
	Y = 0
	b = 1280
	goto d
k:
	w = base.I32_wrap_i64(int64(uint64(h) >> 48))
	goto l
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	a6 = h
I:
	af = base.I32_wrap_i64(int64(uint64(a6)>>28)) & 1048575
	if a9 <= af {
		goto J
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	W = *(*int64)(unsafe.Add(a, uint32(ba+af<<3)))
	if W&3 != 0 {
		a6 = W
		goto I
	}
	X = W
	goto n
J:
	Y = 0
	b = w
	goto d
o:
	ag = 0
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == ag {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = 1
	aj = bc - ai
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj <= x+ai {
		r = x
		goto b
	}
	ak = 4
	e = x
	j = aj
L:
	al = 2
	o = base.I32_div_s(e+j, al)
	y = o << (uint(al) % 32)
	am = *(*int32)(unsafe.Add(a, uint32(d+y)))
	if am&128 == 0 {
		p = o
		k = am
		goto g
	}
	an = o + 1
	if an == j {
		goto h
	}
	z = an
	A = y + (d + ak)
M:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if ao&128 != 0 {
		goto N
	}
	p = z
	k = ao
g:
	bd = base.B2i32(uint32(c) < uint32(k&-256))
	if uint32(c) < uint32(k&-256) {
		goto O
	}
	q = p
P:
	if uint32(c) < uint32(k&-256) {
		goto Q
	}
	D = j
R:
	if q+1 < D {
		e = q
		j = D
		goto L
	}
	r = q
b:
	at = 83887360
	au = r + 1
	E = *(*int32)(unsafe.Add(a, uint32(d+au<<2)))
	if uint32(at) <= uint32(E) {
		goto S
	}
	av = E
T:
	if E&128 != 0 {
		goto U
	}
	aw = 83887360
V:
	ax = au
	ay = 256
	az = aw
W:
	aA = int32(uint32(az) >> 16)
	if uint32(aA) < uint32(b) {
		goto X
	}
	aD = ay
Y:
	return aD
K:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d+ah<<2)))
	ax = ah
	ay = ag
	az = bb
	goto W
h:
	aq = o - 1
	if aq == e {
		r = e
		goto b
	}
	B = aq
	C = y + (d - ak)
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if ar&128 == 0 {
		p = B
		k = ar
		goto g
	}
	as = B - 1
	if as != e {
		B = as
		C = C - 4
		goto Z
	}
	r = e
	goto b
N:
	ap = z + 1
	if ap != j {
		z = ap
		A = A + 4
		goto M
	}
	goto h
O:
	q = e
	goto P
Q:
	D = p
	goto R
S:
	av = at
	goto T
U:
	aw = av
	goto V
X:
	aB = aA
	F = d + ax<<2
aa:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	aC = int32(uint32(be) >> 16)
	if uint32(aC) < uint32(b) {
		aB = aC
		F = F + 4
		goto aa
	}
	aD = aB
	goto Y
p:
	aE = 1280
	goto q
r:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if b != 0 {
		goto ab
	}
	aF = 0
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(G+aF)))
	bf = *(*int32)(unsafe.Add(a, uint32(G+aG<<2)))
	if b != 0 {
		goto ad
	}
	aH = 0
ae:
	aZ = aG
	P = bf & -129
	a0 = G
	Q = aH
	goto D
ab:
	aF = 4
	goto ac
ad:
	aH = 256
	goto ae
f:
	aQ = s - 1
	if aQ == f {
		v = f
		goto a
	}
	L = aQ
	N = I + (g - aK)
af:
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if aR&128 == 0 {
		t = L
		n = aR
		goto e
	}
	aS = L - 1
	if aS != f {
		L = aS
		N = N - 4
		goto af
	}
	v = f
	goto a
u:
	aP = J + 1
	if aP != l {
		J = aP
		K = K + 4
		goto t
	}
	goto f
v:
	u = f
	goto w
x:
	O = t
	goto y
z:
	aX = aT
	goto A
B:
	aY = aX
	goto C
E:
	R = a0 + aZ<<2
	S = P
	a2 = Q
ag:
	if int32(uint32(S)>>16) == b {
		goto ah
	}
	T = a2
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	a3 = bi & -129
	if uint32(a3) < uint32(a1) {
		R = R + 4
		S = a3
		a2 = T
		goto ag
	}
	a4 = T
	goto F
ah:
	T = S
	goto ai
}
func Fn24623(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, Z, g, aa, ab, c, b, ac, h, i, A, ad, ae, j, af, ag int32
	var ah, ai, B, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var e, k, aw, ax, l, ay, az, aA, n, aB, aC, aD, o, aE, aF, aG int32
	var aH, C, p, aI, aJ, aK, aL, D, E, aM, aN, F, aO, aP, G, aQ int32
	var aR, aS, aT, q, aU, aV, aW, aX, aY, H, aZ, a0, a1, I, J, a2 int32
	var r, a3, a4, a5, a6, K, a7, s, a8, a9, t, ba, bb, bc, bd, u int32
	var v, L, N, be, O, bf, bg, w, bh, P, f, bi, d, bj, Q, x int32
	var bk, bl, R, S, T, y, bm, bn, bo, U, bp, z, bq, br, V, W int32
	var bs int32
	var X, bt int64
	var bu float64
	_, _, _, _, _, _, _, _ = ad, ah, al, ap, at, aM, aO, aZ
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < 0 {
		goto d
	}
	g = Fn25405(m, 360)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
f:
	bs = m.G0
	m.G0 = bs + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	ab = m.G0
	c = ab - 16
	m.G0 = c
	b = Fn22985(m, g, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(h)
	i = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = 23937040
	A = 284
	ad = Fn25528(m, b+A, l0+A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = j
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+108))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, j, 1, c+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+108))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, B, B, c+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+108))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 2, 1, c+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 3, 1, c+12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = m.G0
	e = av - 16
	m.G0 = e
	if l0 == b {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if k != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	if l0 != b {
		goto i
	}
j:
	E = 156
	aM = Fn26653(m, b+E, l0+E)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 220
	aO = Fn26653(m, b+F, l0+F)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if G != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if aT != 0 {
		goto m
	}
n:
	bu = *(*float64)(unsafe.Add(a, uint32(l0)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = bu
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(aY)
	H = 92
	aZ = Fn26653(m, b+H, l0+H)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+336)))
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(a1)
	I = 284
	J = b + I
	Fn25530(m, J, l0+I)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if r != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	Fn26494(m, 25704444)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	a7 = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn27779(m, a7)
	a = m.M
	if K != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if t != 0 {
		goto s
	}
t:
	u = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if u != 0 {
		goto u
	}
v:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if bg == 0 {
		goto c
	}
	w = Fn25405(m, 152)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if w == 0 {
		goto w
	}
	P = 0
	base.MemoryFill(m, w, P, int32(152))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = w
	f = P
x:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	d = *(*int32)(unsafe.Add(a, uint32(bi+f)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Q = bj + f
	x = *(*int32)(unsafe.Add(a, uint32(Q)))
	if d == x {
		goto y
	}
	if x != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	if d != 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl + 1
	}
y:
	R = f + 4
	if R != 152 {
		f = R
		goto x
	}
c:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == S {
		goto b
	}
	y = Fn12103(m, T, 23915624, 23892336, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+156))
	U = m.T0[bo].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	z = Fn25405(m, 16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if z == 0 {
		goto B
	}
	Fn24608(m, z, J, U, e+12)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	V = z
C:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = V
b:
	W = 16
	m.G0 = e + W
	m.G0 = c + W
	goto f
g:
	Fn24607(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn24872(m, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		goto D
	}
E:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n != 0 {
		goto F
	}
G:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if o != 0 {
		goto H
	}
	C = 0
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if p != 0 {
		goto J
	}
	D = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bt
	goto j
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.T0[az].(func(*base.Module, int32))(m, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto E
F:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.T0[aC].(func(*base.Module, int32))(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto G
H:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	C = aG
	goto I
J:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	D = aK
	goto K
k:
	aQ = Fn24590(m, G)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn24872(m, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
m:
	q = Fn25405(m, 564)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if q != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	goto n
L:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	Fn24589(m, q, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto M
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.T0[a4].(func(*base.Module, int32))(m, r)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto p
q:
	s = Fn25405(m, 840)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if s != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = s
	goto r
N:
	Fn24733(m, s, K)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto O
s:
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bc
	goto t
u:
	v = 0
P:
	L = v + u
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		goto Q
	}
R:
	O = v + 4
	if O != 152 {
		v = O
		goto P
	}
	Fn25407(m, u)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	goto v
Q:
	Fn25951(m, N)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto R
w:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	goto c
z:
	Fn25951(m, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto A
B:
	V = 0
	goto C
}
func Fn24708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, ag, b, ah, C, D, ai, aj, ak, al, am, an, ao, E, ap, aq int32
	var ar, as, at, au, av, aw, F, ax, ay, az, aA, aB, aC, aD, aE, G int32
	var aF, aG, l, n, u, aH, v, aI, H, aJ, I, aK, aL, w, h, f int32
	var i, J, K, aM, L, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, N int32
	var O, P, Q, x, y, k, o, R, S, T, U, V, W, X, Y, Z int32
	var aa, p, q, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, ab, ac, a7 int32
	var a8, a9, z, ad, r, s, A, ba, bb, ae, bc, t, B, bd, be, j int32
	var bf, bg, c, bh, bi, bj, af, d, bk, bl, bm, g int32
	_, _, _ = aU, a8, ba
	e = 0
	ag = m.G0
	b = ag - 96
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < ah {
		g = e
		goto b
	}
	C = b + 84
	D = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ai <= D {
		goto q
	}
	u = e
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aH {
		g = e
		goto b
	}
	if l1|l2 != 0 {
		goto s
	}
t:
	c = Fn25405(m, 124)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 32
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(c))) = 24328000
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = 23938576
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = u
	g = c
b:
	m.G0 = b + 96
	return g
q:
	switch l0 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = e
	n = 0
c:
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	u = l
	goto r
w:
	az = *(*int32)(unsafe.Add(a, _consts[113]))
	if az == 2 {
		goto h
	}
	aA = Fn26496(m, 25704892)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto h
	}
	Fn24711(m, 2, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[114])) = aD
	Fn26497(m, 25704892)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	aF = *(*int32)(unsafe.Add(a, _consts[115]))
	aG = *(*int32)(unsafe.Add(a, _consts[116]))
	l = aF
	n = aG
	goto c
v:
	ar = *(*int32)(unsafe.Add(a, _consts[117]))
	if ar == 2 {
		goto j
	}
	as = Fn26496(m, 25704884)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto j
	}
	Fn24711(m, 1, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[118])) = av
	Fn26497(m, 25704884)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
k:
	ax = *(*int32)(unsafe.Add(a, _consts[119]))
	ay = *(*int32)(unsafe.Add(a, _consts[120]))
	l = ax
	n = ay
	goto c
u:
	aj = *(*int32)(unsafe.Add(a, _consts[121]))
	if aj == 2 {
		goto l
	}
	ak = Fn26496(m, 25704876)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto l
	}
	Fn24711(m, 0, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[122])) = an
	Fn26497(m, 25704876)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
m:
	ap = *(*int32)(unsafe.Add(a, _consts[123]))
	aq = *(*int32)(unsafe.Add(a, _consts[124]))
	l = ap
	n = aq
	goto c
l:
	E = *(*int32)(unsafe.Add(a, _consts[122]))
	if E <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	goto m
a:
	return 0
j:
	F = *(*int32)(unsafe.Add(a, _consts[118]))
	if F <= 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	goto k
h:
	G = *(*int32)(unsafe.Add(a, _consts[114]))
	if G <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	goto i
x:
	if j != 0 {
		goto y
	}
n:
	g = e
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	g = e
	goto b
z:
	d = Fn25405(m, 124)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 32
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(d))) = 24328000
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 23938576
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = j
	g = d
	goto b
s:
	v = Fn25405(m, 32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if v == 0 {
		goto A
	}
	H = Fn26805(m, 0, 9180643, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	I = Fn26792(m, H, 8546982, H, l3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aL <= 0 {
		t = v
		B = e
		goto o
	}
	w = u
	h = v
	f = e
	i = 8
	J = e
B:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	L = Fn26782(m, I, K, b+92, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aO <= 0 {
		goto C
	}
	Fn26629(m, b+20)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
D:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aT {
		goto d
	}
	if l1 != 0 {
		goto E
	}
F:
	if l2 != 0 {
		goto G
	}
H:
	if f < i {
		goto I
	}
	ab = i + 8
	ac = Fn25406(m, h, ab<<2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ac != 0 {
		z = ac
		ad = ab
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
d:
	a8 = Fn26647(m, b+20)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	t = h
	B = f
o:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bd {
		goto J
	}
	j = t
K:
	Fn26767(m, I)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bg {
		goto x
	}
	if j != 0 {
		goto z
	}
	goto t
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	g = e
	goto b
L:
	t = r
	B = s
	goto o
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn26639(m, b+20, 1, b+88, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	goto D
e:
	ba = Fn26647(m, b+20)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ae = J + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae < bc {
		w = w + 4
		h = r
		f = s
		i = A
		J = ae
		goto B
	}
	goto L
p:
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = K
	r = z
	s = f + 1
	A = ad
	goto e
E:
	aU = Fn24709(m, b+20, b+92, 4, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aW {
		goto d
	}
	N = b + 92
	if N == 0 {
		goto M
	}
	if l1 == 0 {
		goto N
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if Q != 0 {
		goto O
	}
	Y = P
P:
	if Y&255 != 0 {
		goto Q
	}
	Z = 0
R:
	aa = Z
S:
	p = aa
f:
	if p != 0 {
		r = h
		s = f
		A = i
		goto e
	}
	goto F
M:
	if l1 != 0 {
		goto T
	}
	O = 0
U:
	p = O
	goto f
T:
	O = -1
	goto U
N:
	p = 1
	goto f
O:
	x = b + 93
	y = l1 + 1
	k = P
	o = Q
V:
	if k&255 == 0 {
		goto W
	}
	if uint32((o-65)&255) < 26 {
		goto X
	}
	R = o
Y:
	S = 255
	if uint32((k-65)&S) < 26 {
		goto Z
	}
	T = k
aa:
	U = R&S - T&255
	if U != 0 {
		aa = U
		goto S
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	X = 1
	if W != 0 {
		x = x + X
		y = y + X
		k = V
		o = W
		goto V
	}
	Y = V
	goto P
W:
	p = 1
	goto f
X:
	R = o | 32
	goto Y
Z:
	T = k | 32
	goto aa
Q:
	Z = -1
	goto R
G:
	q = Fn24698(m, b+20, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aY {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.T0[a4].(func(*base.Module, int32))(m, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a1 != a6 {
		r = h
		s = f
		A = i
		goto e
	}
	goto H
I:
	z = h
	ad = i
	goto p
J:
	Fn25407(m, t)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = 0
	goto K
y:
	Fn25407(m, j)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn24819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aE, c, q, aF, v, g, w, aG, aH, aI, x, T, y, z, aJ, aK int32
	var aL, e, b, aM, A, aN, r, U, V, aO, W, d, X, h, aP, Y int32
	var aQ, aR, aS, aT, aU, aV, Z, B, aW, C, aX, aa, aY, ab, D, aZ int32
	var E, a0, ac, F, G, ad, ae, s, H, I, t, a1, af, ag, a2, i int32
	var J, ah, K, L, ai, aj, N, O, ak, j, a3, al, am, an, k, a4 int32
	var ao, a5, ap, a6, a7, aq, ar, as, l, at, au, av, a8, aw, ax, P int32
	var Q, ay, f, n, a9, ba, az, bb, o, bc, p, bd, be, aA, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, u, bo, bp, bq, br, bs, bt, bu, aB int32
	var R, bv, S, aC, bw, bx, by, aD int32
	_, _, _ = aU, br, bt
	aE = m.G0
	c = aE - 80
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto l
	}
	aD = c
m:
	m.G0 = aD + 80
	return
l:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 < aF {
		goto n
	}
	S = q
	aC = c
o:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.T0[bx].(func(*base.Module, int32))(m, S)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aD = aC
	goto m
n:
	v = q
	g = 0
p:
	w = 0
	if g < w {
		x = w
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aG <= g {
		x = w
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+g<<2)))
	x = aI
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = g + 1
	z = 0
	if y < z {
		e = z
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aJ <= y {
		e = z
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+y<<2)))
	e = aL
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	b = c + 16
	aM = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	A = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if A == 0 {
		goto q
	}
	r = Fn26892(m, A)
	a = m.M
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if r <= 1023 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	V = U | -32
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 1
t:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	W = m.G0
	d = W + -64
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X == 0 {
		goto u
	}
	Y = X
v:
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aR != 0 {
		goto w
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	D = base.I32_extend16_s(ab)
	if ab&17 != 0 {
		E = 0
		goto f
	}
	if D&2 != 0 {
		E = c + 22
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = aZ
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D < 0 {
		goto x
	}
	ac = D >> 5
y:
	F = ac
	G = Y
	ad = E
z:
	if 0 < F {
		goto A
	}
	f = G
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a9 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az == 0 {
		goto D
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if bb == 0 {
		goto E
	}
	u = az
F:
	bo = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bo != 0 {
		goto G
	}
	Fn27004(m, u, e, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	br = Fn26647(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
H:
	m.G0 = d - -64
	bt = Fn26647(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aB = g + 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aB < bv {
		v = R
		g = aB
		goto p
	}
	S = R
	aC = c
	goto o
q:
	aN = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aN)
	goto t
r:
	V = U&31 | r<<5
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 512
	h = Fn25405(m, 6144)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	if h == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	Y = h
	goto v
a:
	return
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto H
w:
	aS = Fn26654(m, d, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn26701(m, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = base.I32_extend16_s(Z)
	if Z&17 != 0 {
		C = 0
		goto g
	}
	if B&2 != 0 {
		C = W + -58
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = aW
g:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B < 0 {
		goto J
	}
	aa = B >> 5
K:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = aa
	G = aY
	ad = C
	goto z
J:
	aa = aX
	goto K
x:
	ac = a0
	goto y
A:
	ae = F
	s = G
	H = ad
L:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	t = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t < a1 {
		P = t
		goto c
	}
	af = 0
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if ag == af {
		N = t
		O = af
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = ag
	K = t
	i = J
	ah = K
M:
	L = a2 + i&65535*12
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if ai == I {
		P = L
		goto c
	}
	if uint32(I) < uint32(ai) {
		N = ah
		O = i
		goto h
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(L)+8)))
	if aj != 0 {
		J = aj
		K = i
		i = J
		ah = K
		goto M
	}
	N = i
	O = 0
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != a3 {
		goto N
	}
	if j != 65535 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Q = 0
Q:
	ay = ae - 1
	if ay != 0 {
		ae = ay
		s = Q
		H = H + 2
		goto L
	}
	f = Q
	goto B
c:
	Q = P
	goto Q
i:
	l = as + ar*12
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(I)
	au = N & 65535
	if au == at {
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint16)(unsafe.Add(a, uint32(a8+au*12)+8)) = uint16(aw)
	ax = aw
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax + 1
	P = l
	goto c
N:
	aq = s
	ar = j
	as = ak
	goto i
T:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = a5 * 12
	if ap != 0 {
		goto U
	}
V:
	Fn25407(m, ao)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = k + (s - ak)
	ar = a7
	as = k
	goto i
O:
	al = 64535
	if al <= j {
		goto W
	}
	am = j
X:
	an = am + 1000
	k = Fn25405(m, an*12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if k != 0 {
		goto T
	}
	goto P
W:
	am = al
	goto X
U:
	base.MemoryCopy(m, k, ao, ap)
	goto V
R:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint16)(unsafe.Add(a, uint32(aq)+6)) = uint16(av)
	ax = av
	goto S
C:
	if n == 0 {
		goto b
	}
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto b
E:
	o = Fn25405(m, 24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if o != 0 {
		goto Y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bh {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
j:
	if n != 0 {
		goto Z
	}
aa:
	if o == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.T0[bk].(func(*base.Module, int32))(m, o)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
k:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	u = p
	goto F
ab:
	Fn27004(m, p, aA, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto k
Y:
	p = Fn26997(m, o, n, 0, 1, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < be {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bf == 0 {
		goto ab
	}
	Fn27005(m, p, aA, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto k
Z:
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto aa
G:
	Fn27005(m, u, e, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, bx, H, by, i, c, I, bz, bA, bB, h, ak, al, bC, am, an int32
	var bD, ao, ap, aq, j, ar, bE, bF, as, v, J, k, p, w, K, at int32
	var bG, au, av, bH, aw, L, bI, ax, ay, az, aA, aB, aC, x, bJ, aD int32
	var e, aE, bK, N, O, aF, bL, P, aG, bM, bN, aH, bO, aI, y, aJ int32
	var aK, Q, aL, bP, bQ, aM, z, R, l, q, A, S, aN, bR, aO, aP int32
	var bS, aQ, T, bT, aR, aS, aT, aU, aV, aW, B, bU, aX, f, aY, bV int32
	var U, V, b, aZ, bW, a0, W, bX, a1, X, bY, a2, a3, a4, bZ, Y int32
	var b0, a5, b1, a6, d, Z, aa, r, a7, a8, a9, b2, ba, b3, bb, C int32
	var ab, n, s, D, ac, bc, b4, bd, be, b5, bf, ad, b6, bg, bh, bi int32
	var bj, bk, bl, E, b7, bm, g, bn, b8, ae, af, b9, F, ca, cb, cc int32
	var bo, bp, cd, ce, bq, cf, cg, ch, ci, u, G, cj, ag, ah, ck, br int32
	var cl, ai, t, bs, cm, cn, co, cp, bt, cq, bu, bv, bw, aj, cr, cs int32
	o = l0 + 380
i:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	switch bx {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
v:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = bv
	bw = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = bw
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aj
	cr = Fn25082(m, l0, l2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto y
	}
	if cr != 0 {
		goto i
	}
	goto x
s:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = bt
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if bt != cq {
		goto z
	}
	bu = 0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = bu
	goto i
e:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bs)))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn+t>>5<<1))))
	cp = *(*int32)(unsafe.Add(a, uint32(cm+co<<4+t&31<<2)))
	return cp
u:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l0)+408)))
	if ag < 0 {
		goto B
	}
	ah = ag >> 5
C:
	if G == ah {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	if uint32(G) < uint32(ah) {
		goto D
	}
	ai = 65535
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	t = ai
	goto e
f:
	return u
t:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if cg == ch {
		bw = 0
		goto w
	}
	ci = Fn25070(m, l0, l1, l0)
	a = m.M
	u = ci
	goto f
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if H == by {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = H + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i+H))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	I = base.I32_extend8_s(c)
	if 0 <= I {
		goto G
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if I&-16 == -32 {
		goto H
	}
	if 29 < uint32((I+62)&255) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF == h {
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aF+i))))
	P = (bL ^ -128) & 255
	if 63 < uint32(P) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN+c<<(uint(aH)%32))+3776)))
	aI = 2
	y = *(*int32)(unsafe.Add(a, uint32(bM+bO<<(uint(aI)%32)+P<<(uint(aI)%32))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c<<6&1984 | P
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aK = aJ + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aK
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q < 192 {
		u = y
		goto f
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>5))+uint32(_consts[125]))))
	if aL == 0 {
		u = y
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[126])))
	if int32(uint32(bP)>>(uint(Q)%32))&1 == 0 {
		u = y
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aK == bQ {
		u = y
		goto f
	}
	aM = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(z+R))))
	if uint32(l) < 204 {
		U = aM
		goto l
	}
	if l != 234 {
		goto I
	}
J:
	q = 65533
	A = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if A == S {
		f = q
		goto b
	}
	if 224 <= uint32(l) {
		goto K
	}
	aW = A
	B = l & 31
L:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aW+z))))
	aX = bU ^ -128
	if 63 < uint32(aX&255) {
		f = q
		goto b
	}
	if 1023 < uint32(B) {
		goto M
	}
	if uint32(B) < 12 {
		goto N
	}
	f = aX&255 | B<<6
b:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>5))+uint32(_consts[127]))))
	if aY == 0 {
		goto O
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[128])))
	U = int32(uint32(bV)>>(uint(f)%32)) & 1
l:
	V = U
m:
	if V == 0 {
		u = y
		goto f
	}
	aj = aJ - 1
	goto j
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+c<<2)))
	return bB
g:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if 244 < c {
		d = b
		goto a
	}
	if h == b {
		d = b
		goto a
	}
	if 240 <= c {
		goto P
	}
	if 224 <= c {
		goto Q
	}
	if c < 194 {
		d = b
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
	a6 = (b1 ^ -128) & 255
	if 63 < uint32(a6) {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 1
	r = c<<6 + a6 - 12288
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r == 65533 {
		goto S
	}
	a7 = int32(uint32(r) >> 10)
	a8 = (a7 + 55232) & 65535
	if uint32(a8) < 192 {
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8)>>5))+uint32(_consts[125]))))
	if a9 == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[126])))
	if int32(uint32(b2)>>(uint(a7)%32))&1 == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if ba == b3 {
		goto h
	}
	bb = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(C+ab))))
	if uint32(n) < 204 {
		ae = bb
		goto n
	}
	if n != 234 {
		goto T
	}
U:
	s = 65533
	D = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if D == ac {
		g = s
		goto c
	}
	if 224 <= uint32(n) {
		goto V
	}
	bl = D
	E = n & 31
W:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+C))))
	bm = b7 ^ -128
	if 63 < uint32(bm&255) {
		g = s
		goto c
	}
	if 1023 < uint32(E) {
		goto X
	}
	if uint32(E) < 12 {
		goto Y
	}
	g = bm&255 | E<<6
c:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>5))+uint32(_consts[127]))))
	if bn == 0 {
		goto Z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[128])))
	ae = int32(uint32(b8)>>(uint(g)%32)) & 1
n:
	af = ae
o:
	if af == 0 {
		goto h
	}
	aj = ba - 4
	goto j
H:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(h <= ak+1)&base.B2i32(0 <= h) != 0 {
		goto g
	}
	al = c & 15
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[129]))))
	am = ak + i
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if int32(uint32(bC)>>(uint(int32(uint32(an)>>5))%32))&1 == 0 {
		goto g
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
	ao = (bD ^ -128) & 255
	if 63 < uint32(ao) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an<<6&4032 | al<<12 | ao
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = ap + 2
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 192 {
		t = j
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>5))+uint32(_consts[125]))))
	if ar == 0 {
		t = j
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[126])))
	if int32(uint32(bE)>>(uint(j)%32))&1 == 0 {
		t = j
		goto e
	}
	if j&2096897 != 3841 {
		goto aa
	}
ab:
	aj = ap - 1
	goto j
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aq == bF {
		t = j
		goto e
	}
	as = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(v+J))))
	if uint32(k) < 204 {
		N = as
		goto p
	}
	if k != 234 {
		goto ac
	}
ad:
	p = 65533
	w = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if w == K {
		e = p
		goto d
	}
	if 224 <= uint32(k) {
		goto ae
	}
	aC = w
	x = k & 31
af:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC+v))))
	aD = bJ ^ -128
	if 63 < uint32(aD&255) {
		e = p
		goto d
	}
	if 1023 < uint32(x) {
		goto ag
	}
	if uint32(x) < 12 {
		goto ah
	}
	e = aD&255 | x<<6
d:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>5))+uint32(_consts[127]))))
	if aE == 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[128])))
	N = int32(uint32(bK)>>(uint(e)%32)) & 1
p:
	O = N
q:
	if O == 0 {
		t = j
		goto e
	}
	goto ab
ac:
	if uint32((k+28)&255) < 10 {
		N = as
		goto p
	}
	goto ad
ae:
	if uint32(k) <= 239 {
		goto aj
	}
	if 244 < uint32(k) {
		e = p
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(av)>>4))+uint32(_consts[130]))))
	aw = k - 240
	if int32(uint32(bH)>>(uint(aw)%32))&1 == 0 {
		e = p
		goto d
	}
	L = J + 2
	if L == K {
		e = p
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(L+v))))
	ax = bI ^ -128
	if 63 < uint32(ax&255) {
		e = p
		goto d
	}
	ay = ax
	az = L
	aA = av&63 | aw<<6
ak:
	aB = az + 1
	if aB == K {
		e = p
		goto d
	}
	aC = aB
	x = ay&255 | aA<<6
	goto af
aj:
	at = k & 15
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[129]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	if int32(uint32(bG)>>(uint(int32(uint32(au)>>5))%32))&1 == 0 {
		e = p
		goto d
	}
	ay = au & 63
	az = w
	aA = at
	goto ak
ag:
	e = int32(uint32(x)>>4) + 55232
	goto d
ah:
	O = 0
	goto q
ai:
	O = 0
	goto q
I:
	if uint32((l+28)&255) < 10 {
		U = aM
		goto l
	}
	goto J
K:
	if uint32(l) <= 239 {
		goto al
	}
	if 244 < uint32(l) {
		f = q
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aP)>>4))+uint32(_consts[130]))))
	aQ = l - 240
	if int32(uint32(bS)>>(uint(aQ)%32))&1 == 0 {
		f = q
		goto b
	}
	T = R + 2
	if T == S {
		f = q
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(T+z))))
	aR = bT ^ -128
	if 63 < uint32(aR&255) {
		f = q
		goto b
	}
	aS = aR
	aT = T
	aU = aP&63 | aQ<<6
am:
	aV = aT + 1
	if aV == S {
		f = q
		goto b
	}
	aW = aV
	B = aS&255 | aU<<6
	goto L
al:
	aN = l & 15
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[129]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	if int32(uint32(bR)>>(uint(int32(uint32(aO)>>5))%32))&1 == 0 {
		f = q
		goto b
	}
	aS = aO & 63
	aT = A
	aU = aN
	goto am
M:
	f = int32(uint32(B)>>4) + 55232
	goto b
N:
	V = 0
	goto m
O:
	V = 0
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	r = Z
	goto R
an:
	Z = 65533
	aa = d
	goto k
a:
	goto an
P:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>4))+uint32(_consts[131]))))
	a0 = c & 7
	if int32(uint32(bW)>>(uint(a0)%32))&1 == 0 {
		d = b
		goto a
	}
	W = b + 1
	if h == W {
		goto ao
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i+W))))
	a1 = bX ^ 128
	if 63 < uint32(a1) {
		d = W
		goto a
	}
	X = b + 2
	if h == X {
		d = h
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(X+i))))
	a2 = (bY ^ -128) & 255
	if 63 < uint32(a2) {
		d = X
		goto a
	}
	Z = a1<<6 | a2 | (aZ<<12&258048 | a0<<18)
	aa = b + 3
	goto k
ao:
	d = h
	goto a
Q:
	a3 = c & 15
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[129]))))
	if int32(uint32(bZ)>>(uint(int32(uint32(a4)>>5))%32))&1 == 0 {
		d = b
		goto a
	}
	Y = b + 1
	if Y == h {
		d = h
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+i))))
	a5 = (b0 ^ -128) & 255
	if 63 < uint32(a5) {
		d = Y
		goto a
	}
	Z = a4<<6&4032 | a3<<12 | a5
	aa = b + 2
	goto k
S:
	return -195323
h:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if cb <= r {
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	bp = 1
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(bo+r>>11<<(uint(bp)%32))+uint32(_consts[132]))))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(bo+int32(uint32(r)>>4)&126+cd<<(uint(bp)%32)))))
	bq = r&31 + ce<<2
aq:
	cf = *(*int32)(unsafe.Add(a, uint32(ca+bq<<2)))
	return cf
T:
	if uint32((n+28)&255) < 10 {
		ae = bb
		goto n
	}
	goto U
V:
	if uint32(n) <= 239 {
		goto ar
	}
	if 244 < uint32(n) {
		g = s
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D+C))))
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(be)>>4))+uint32(_consts[130]))))
	bf = n - 240
	if int32(uint32(b5)>>(uint(bf)%32))&1 == 0 {
		g = s
		goto c
	}
	ad = ab + 2
	if ad == ac {
		g = s
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+C))))
	bg = b6 ^ -128
	if 63 < uint32(bg&255) {
		g = s
		goto c
	}
	bh = bg
	bi = ad
	bj = be&63 | bf<<6
as:
	bk = bi + 1
	if bk == ac {
		g = s
		goto c
	}
	bl = bk
	E = bh&255 | bj<<6
	goto W
ar:
	bc = n & 15
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[129]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(D+C))))
	if int32(uint32(b4)>>(uint(int32(uint32(bd)>>5))%32))&1 == 0 {
		g = s
		goto c
	}
	bh = bd & 63
	bi = D
	bj = bc
	goto as
X:
	g = int32(uint32(E)>>4) + 55232
	goto c
Y:
	af = 0
	goto o
Z:
	af = 0
	goto o
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+36))
	bq = cc
	goto aq
B:
	ah = cj
	goto C
D:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	if ag&2 != 0 {
		goto at
	}
	br = ck
au:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1+br))))
	ai = cl
	goto E
at:
	br = l0 + 410
	goto au
z:
	bu = 2
	goto A
y:
	return 0
}
func Fn25206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, ab, ac, ad, ae, af, ag, B, ah, ai, aj, ak, al, am, C, g int32
	var an, D, ao, ap, aq, ar, as, h, i, at, j, E, au, c, k, av int32
	var b, aw, ax, l, F, ay, az, G, aA, n, H, aB, aC, aD, aE, I int32
	var o, p, J, aF, aG, aH, aI, K, q, r, L, aJ, aK, aL, aM, aN int32
	var e, N, O, aO, aP, aQ, aR, aS, aT, aU, aV, P, s, aW, aX, Q int32
	var t, aY, aZ, a0, R, a1, a2, f, u, a3, a4, a5, a6, S, a7, a8 int32
	var a9, ba, T, bb, bc, U, bd, be, bf, bg, bh, bi, bj, v, bk, w int32
	var bl, bm, x, V, y, W, z, X, d, Y, bn, bo, bp, bq, br, bs int32
	var Z, bt, A, bu, bv, bw, bx, by, bz int32
	aa = m.G0
	m.G0 = aa - 32
	ab = m.G0
	if ab < 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn26494(m, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[133]))
	ag = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn27779(m, ag)
	a = m.M
	B = base.B2i32(l1 == af)
	if B == 0 {
		goto j
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ak == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if am <= al {
		goto c
	}
	C = ad - ac
	g = 1
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = an + 4
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l1, ao)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = D + ar&255<<2
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if i < at {
		goto m
	}
n:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+40))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l1, bo)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if uint32(br) < 65536 {
		goto o
	}
	Z = 2
p:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Z + bt
	A = 1
d:
	if A == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bv <= bu {
		goto c
	}
	if base.B2i32(uint32(C<<4) < uint32(g))&base.B2i32(uint32(C) < 268435456) == 0 {
		g = g + 1
		goto l
	}
c:
	if B == 0 {
		goto q
	}
e:
	bz = m.G0
	m.G0 = bz + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	Fn26494(m, 25705468)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn26494(m, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = l1
	aj = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn27779(m, aj)
	a = m.M
	goto k
r:
	A = 0
	goto d
s:
	A = 1
	goto d
m:
	j = i << 2
	E = i
t:
	au = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c = *(*int32)(unsafe.Add(a, uint32(au+j)))
	k = 0
	av = m.G0
	b = av - 16
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aw == k {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ax <= 0 {
		goto f
	}
	l = k
	F = k
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+84))
	az = *(*int32)(unsafe.Add(a, uint32(ay+l)))
	*(*int64)(unsafe.Add(a, uint32(az)+84)) = -1
	G = F + 1
	aA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if G < aA {
		l = l + 4
		F = G
		goto u
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = n - 1
	if 0 < n {
		goto v
	}
	o = H
w:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = p - 1
	if 0 < p {
		goto x
	}
	q = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 0 {
		goto z
	}
	e = q
A:
	N = 0
	O = 1
	if e < N {
		s = O
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ <= e {
		s = O
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+40))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if uint32(aU) < 65536 {
		goto B
	}
	P = 2
C:
	s = P
g:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if aW&1 != 0 {
		goto D
	}
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto F
	}
	f = Q
G:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		goto H
	}
I:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if a8&2 == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if a9 != ba {
		d = 0
		goto b
	}
	if l3 == 0 {
		goto h
	}
	d = 1
b:
	m.G0 = b + 16
	switch d - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	Y = E + 1
	bn = *(*int32)(unsafe.Add(a, uint32(h+12)+4))
	if Y < bn {
		j = j + 4
		E = Y
		goto t
	}
	goto n
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l1, H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if uint32(aD) < 65536 {
		goto J
	}
	I = -2
K:
	o = I + n
	goto w
J:
	I = -1
	goto K
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+40))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, l1, J)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if uint32(aH) < 65536 {
		goto L
	}
	K = -2
M:
	q = K + p
	goto y
L:
	K = -1
	goto M
z:
	L = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, l1, b+12, o, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 2 {
		d = L
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = aN
	goto A
B:
	P = 1
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aX != o {
		d = N
		goto b
	}
	goto E
F:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	R = m.T0[a0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, t, l1, b+12, aY, l3)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if R != 2 {
		d = R
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = a2
	goto G
H:
	if l3 == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f == a3 {
		d = 1
		goto b
	}
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	S = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, l1, b+12, a4, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if S != 2 {
		d = S
		goto b
	}
	goto I
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	U = m.T0[bc].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, U, l1, be, f, b+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = bh + (bj - f)
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = v + bk
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = w
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bl + v
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = v + bm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	V = e + s
	if x < w {
		goto O
	}
	y = w
P:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y < W {
		goto Q
	}
	z = W
R:
	if z < V {
		goto S
	}
	X = z
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = X
	d = 2
	goto b
O:
	y = x
	goto P
Q:
	z = y
	goto R
S:
	X = V
	goto T
o:
	Z = 1
	goto p
q:
	Fn26494(m, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 0
	bx = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn27779(m, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn27779(m, by)
	a = m.M
	goto e
	goto e
}
func Fn26173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, c, T, aA, B, d, C, U, V, v, W, b, f, q, X, D int32
	var Y, r, Z, aB, E, w, n, aa, ab, aC, ac, aD, ad, aE, aF, aG int32
	var ae, aH, af, F, ag, aI, G, ah, H, aJ, ai, aj, I, o, aK, J int32
	var ak, s, aL, x, aM, K, al, aN, aO, L, am, aP, aQ, N, an, aR int32
	var O, P, e, h, ao, t, p, ap, aq, ar, as, at, y, z, aS, au int32
	var Q, av, aT, aU, u, R, S, aw, A, aV, ax, aW, ay, aX, aY, g int32
	var i, j, k, l int32
	az = m.G0
	c = az - 32
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = 28
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(U) <= uint32(V) {
		goto h
	}
	v = V
i:
	if v != 0 {
		goto j
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(v)
	W = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if uint32(d) <= uint32(C) {
		j = C
		k = T
		l = W
		goto a
	}
	b = C
	f = T
	q = W
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(X) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	j = b
	k = f
	l = q
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	m.G0 = c + 32
	return
h:
	v = U
	goto i
j:
	base.MemoryCopy(m, c+4, l0, v)
	goto k
n:
	j = g
	k = i
	l = h
	goto a
d:
	if h == 0 {
		goto o
	}
	if uint32(d) <= uint32(e) {
		g = e
		i = f
		goto b
	}
	y = d - e
	if y < 2 {
		Q = y
		goto e
	}
	z = 1
p:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z+e))))
	if aS == 27 {
		goto q
	}
	au = z + 1
	if y != au {
		z = au
		goto p
	}
	Q = y
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(av)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(B+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q + e
	Fn26285(m, c+4, l1)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aT
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw <= 0 {
		g = S
		i = R
		goto b
	}
	if aw != 15 {
		j = S
		k = R
		l = h
		goto a
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(u)+65)))
	if 0 < A {
		goto r
	}
	ay = A
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aX)+65)) = uint8(ay)
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+65)) = uint8(aY)
	j = S
	k = R
	l = h
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = D + 37
	r = int32(*(*int8)(unsafe.Add(a, uint32(D)+36)))
	if 0 < r {
		goto t
	}
	Z = b
u:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aB != 27 {
		e = b
		h = q
		goto d
	}
	E = 24281681
	w = 0
v:
	n = 0
	aa = 27
w:
	ab = aa & 255
	if n < r {
		goto x
	}
	ac = n + (b - r)
	if uint32(d) <= uint32(ac) {
		goto y
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if aD != ab {
		goto c
	}
z:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
	if ad != 0 {
		n = n + 1
		aa = ad
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == 11 {
		goto f
	}
	aF = Fn27955(m, w*5+24281680)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(aG)
	e = b + (aF - r)
	h = w
	goto d
t:
	Z = Y
	goto u
f:
	if uint32(d) <= uint32(b) {
		goto A
	}
	af = (d - b) & 3
	if af == 0 {
		goto B
	}
	F = b
	ag = af
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(G)+36)))
	H = 1
	aJ = ah + H
	*(*uint8)(unsafe.Add(a, uint32(G)+36)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(G+ah+37))) = uint8(aI)
	ai = F + H
	aj = ag - H
	if aj != 0 {
		F = ai
		ag = aj
		goto C
	}
	I = ai
D:
	if 4294967292 < uint32(b-d) {
		P = I
		goto g
	}
	o = I
E:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(J)+36)))
	s = 1
	aL = ak + s
	*(*uint8)(unsafe.Add(a, uint32(J)+36)) = uint8(aL)
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(J+ak+x))) = uint8(aK)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o+s))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = int32(*(*int8)(unsafe.Add(a, uint32(K)+36)))
	aN = al + s
	*(*uint8)(unsafe.Add(a, uint32(K)+36)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(K+al+x))) = uint8(aM)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = int32(*(*int8)(unsafe.Add(a, uint32(L)+36)))
	aP = am + s
	*(*uint8)(unsafe.Add(a, uint32(L)+36)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(L+am+x))) = uint8(aO)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = int32(*(*int8)(unsafe.Add(a, uint32(N)+36)))
	aR = an + s
	*(*uint8)(unsafe.Add(a, uint32(N)+36)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(N+an+x))) = uint8(aQ)
	O = o + 4
	if O != d {
		o = O
		goto E
	}
	P = O
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	j = P
	k = f
	l = q
	goto a
F:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH == 11 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	j = b + base.B2i32(r == 0)
	k = f
	l = q
	goto a
c:
	ae = w + 1
	if ae != 20 {
		E = E + 5
		w = ae
		goto v
	}
	goto F
x:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n+Y))))
	if aC != ab {
		goto c
	}
	goto z
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto c
A:
	P = b
	goto g
B:
	I = b
	goto D
b:
	if uint32(g) < uint32(d) {
		b = g
		f = i
		q = h
		goto l
	}
	goto n
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	g = t
	i = p
	goto b
o:
	if uint32(d) <= uint32(e) {
		g = e
		i = f
		goto b
	}
	ao = d - e
	t = e
	p = f
H:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ap == 27 {
		g = t
		i = p
		goto b
	}
	if uint32(X) <= uint32(p) {
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ap)
	aq = p + 2
	ar = 1
	as = t + ar
	at = ao - ar
	if at != 0 {
		ao = at
		t = as
		p = aq
		goto H
	}
	g = as
	i = aq
	goto b
q:
	Q = z
	goto e
r:
	if A != 0 {
		goto I
	}
J:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+65)))
	ay = aW
	goto s
I:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = 116
	base.MemoryCopy(m, aV+ax, u+ax, A)
	goto J
}
func Fn26534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	var c, d, e int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307000
	d = Fn26535(m, l0, l1, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn26535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, d, X, Y, Z, aa, q, ab, r, ac, ad, ae, af, ag, s, t int32
	var ah, ai, aj, c, ak, e, al, am, an, u, i, v, w, x, j, ao int32
	var y, z, A, g, ap, B, aq, C, k, ar, as, at, au, av, D, l int32
	var aw, ax, E, F, ay, az, aA, n, aB, aC, aD, b, aE, G, H, f int32
	var I, aF, aG, J, aH, K, L, aI, aJ, aK, aL, N, O, P, Q, h int32
	var R, o, aM, p, S, T, aN, U, aO, V, aP, aQ, aR, aS int32
	var aT int64
	W = m.G0
	d = W - 16
	m.G0 = d
	if l0 == l1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if X|Y != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if Z&1 != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = Fn26531(m, l0, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = s << 2
	if t != 0 {
		goto k
	}
l:
	if l2 != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aj == 0 {
		goto d
	}
	c = Fn25405(m, 856)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = 24306948
	*(*int32)(unsafe.Add(a, uint32(c)+852)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+848)) = al
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+260)))
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(an)
	u = 4
	i = 256
	base.MemoryCopy(m, c+u, e+u, i)
	v = 264
	base.MemoryCopy(m, c+v, e+v, i)
	w = 520
	base.MemoryCopy(m, c+w, e+w, i)
	x = 776
	base.MemoryCopy(m, c+x, e+x, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if j == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ao == 0 {
		goto e
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if z == y {
		goto n
	}
	E = j
	F = z
o:
	Fn27002(m, F, E, d+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if az <= 0 {
		goto c
	}
p:
	Fn26538(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return l0
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q != 0 {
		goto q
	}
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto s
	}
t:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ad)
	goto b
q:
	Fn25407(m, q)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto r
	}
a:
	return 0
s:
	Fn27001(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto t
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, ah, ai, t)
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	Fn26538(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	Fn26538(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
c:
	if l2 != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aD == 0 {
		goto f
	}
	b = Fn25405(m, 320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if b == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	I = f + H
	aF = Fn26534(m, b+H, I)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(aH)
	K = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K
	aT = *(*int64)(unsafe.Add(a, uint32(f)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = aT
	L = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if I != L {
		goto v
	}
	N = aF
	O = G
	P = K
w:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	Q = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = Q<<3 + P
	if h <= 128 {
		goto x
	}
	o = Fn25405(m, h)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	if o != 0 {
		p = o
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U != 0 {
		goto y
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if V == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn26539(m, l0, V, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aB == 0 {
		goto c
	}
	Fn27001(m, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
n:
	A = 0
	g = d + 12
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if A < ap {
		l = A
		goto i
	}
	B = Fn25405(m, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if B == 0 {
		goto A
	}
	C = 1
	k = Fn26997(m, B, 15796, 15813, C, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if as <= 0 {
		l = C
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.T0[au].(func(*base.Module, int32))(m, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
B:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = D
	l = D
i:
	if l == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	E = ax
	F = aw
	goto o
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto B
v:
	aI = Fn26544(m, L)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	N = aI
	O = aL
	P = aK
	goto w
g:
	S = Q << 2
	T = p + S
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S + T
	if h == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+164))
	base.MemoryCopy(m, p, aN, h)
	goto h
x:
	R = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	p = R
	goto g
y:
	Fn25407(m, U)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto z
}
func Fn26544(m *base.Module, l0 int32) int32 {
	var a, b, c, d int32
	_ = c
	a = Fn25405(m, 152)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	c = Fn26534(m, a, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27171(m *base.Module, l0 int32) int32 {
	a := m.M
	var bU, i, y, az, aA, z, aB, q, bV, aC, bW, T, A, aD, U, bX int32
	var aE, aF, aG, aH, B, aI, r, bY, aJ, bZ, V, c, b, b0, d, C int32
	var W, aK, j, b1, b2, aL, b3, b4, e, k, l, b5, aM, aN, X, aO int32
	var aP, Y, aQ, aR, aS, Z, aT, g, n, D, aU, aV, aW, aa, aX, aY int32
	var ab, E, aZ, ac, F, G, ad, a0, a1, a2, a3, b6, s, t, b7, a4 int32
	var a5, ae, a6, a7, af, a8, a9, ba, ag, bb, h, o, H, bc, bd, be int32
	var ah, bf, bg, ai, I, bh, aj, J, K, ak, bi, bj, bk, bl, b8, b9 int32
	var ca, u, L, bm, cb, al, N, v, bn, bo, am, bp, cc, cd, an, O int32
	var P, bq, ce, br, bs, cf, Q, cg, ao, ap, p, bt, aq, ch, bu, ci int32
	var cj, ck, R, cl, cm, cn, co, cp, cq, bv, bw, ar, bx, cr, w, cs int32
	var by, ct, cu, cv, bz, as, cw, bA, cx, cy, cz, bB, at, cA, S, x int32
	var au, bC, bD, bE, cB, bF, bG, bH, bI, bJ, av, bK, bL, bM, bN, cC int32
	var bO, aw, bP, f, bQ, cD, cE, cF, ax, ay, bR, bS, bT int32
	_ = cg
	bU = m.G0
	i = bU - 16
	m.G0 = i
	y = -1
	az = l0 + 740
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if aA <= z {
		T = y
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	q = 0
t:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(q+(aB+z)))))
	if bV != 0 {
		goto u
	}
	Fn27189(m, az)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27194(m, az, aB+bW, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = q + z + 1
	T = 0
i:
	if T == 0 {
		goto v
	}
	bS = y
w:
	m.G0 = i + 16
	return bS
u:
	aC = q + 1
	if aA-z != aC {
		q = aC
		goto t
	}
	T = y
	goto i
v:
	A = i + 4
	aD = 256
	U = Fn27977(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	if U == 0 {
		goto x
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bX)
	aE = aD
y:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aE
	aF = i + 4
	aG = -1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if aH <= B {
		V = aG
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	r = 0
z:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(r+(aI+B)))))
	if bY != 0 {
		goto A
	}
	Fn27189(m, aF)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27194(m, aF, aI+bZ, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = r + B + 1
	V = 0
j:
	if V != 0 {
		ax = y
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	b = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b0 = m.G0
	d = b0 - 32
	m.G0 = d
	C = l0 + 580
	W = 0
	aK = C
B:
	j = *(*int32)(unsafe.Add(a, uint32(aK)))
	if j == 0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b2 = Fn27948(m, b1, c)
	a = m.M
	if b2 != 0 {
		W = j
		aK = j
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if W != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
E:
	Fn27978(m, j)
	a = m.M
C:
	b3 = Fn27955(m, c)
	a = m.M
	b4 = Fn27955(m, b)
	a = m.M
	e = Fn27977(m, b3+b4+14)
	a = m.M
	if e == 0 {
		goto F
	}
	k = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	l = 1
	if (c^k)&3 != 0 {
		goto G
	}
	if c&3 == 0 {
		g = c
		n = k
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aM)
	if aM == 0 {
		goto b
	}
	aN = e + 13
	X = c + 1
	if X&3 == 0 {
		goto H
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aO)
	if aO == 0 {
		goto b
	}
	aP = e + 14
	Y = c + 2
	if Y&3 == 0 {
		goto I
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	if aQ == 0 {
		goto b
	}
	aR = 3
	aS = e + 15
	Z = c + aR
	if Z&aR == 0 {
		goto J
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	if aT == 0 {
		goto b
	}
	g = c + 4
	n = e + 16
d:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = -2139062144
	if (16843008-D|D)&aU != aU {
		ac = g
		F = D
		G = n
		goto l
	}
	aV = g
	aW = D
	aa = n
K:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW
	aX = 4
	aY = aa + aX
	ab = aV + aX
	E = *(*int32)(unsafe.Add(a, uint32(ab)))
	aZ = -2139062144
	if (16843008-E|E)&aZ == aZ {
		aV = ab
		aW = E
		aa = aY
		goto K
	}
	ac = ab
	F = E
	G = aY
l:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(F)
	if F&255 == 0 {
		goto b
	}
	ad = ac + 1
	a0 = G
L:
	a1 = 1
	a2 = a0 + a1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	if a3 != 0 {
		ad = ad + a1
		a0 = a2
		goto L
	}
b:
	b6 = Fn27955(m, c)
	a = m.M
	s = k + b6
	t = s + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	if (b^t)&3 != 0 {
		goto M
	}
	if b&3 == 0 {
		h = b
		o = t
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a4)
	if a4 == 0 {
		goto c
	}
	a5 = s + 2
	ae = b + 1
	if ae&3 == 0 {
		goto N
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	if a6 == 0 {
		goto c
	}
	bT = 3
	a7 = s + bT
	af = b + 2
	if af&bT == 0 {
		goto O
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a8)
	if a8 == 0 {
		goto c
	}
	a9 = 3
	ba = s + 4
	ag = b + a9
	if ag&a9 == 0 {
		goto P
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	if bb == 0 {
		goto c
	}
	h = b + 4
	o = s + 5
e:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	bc = -2139062144
	if (16843008-H|H)&bc != bc {
		aj = h
		J = H
		K = o
		goto m
	}
	bd = h
	be = H
	ah = o
Q:
	*(*int32)(unsafe.Add(a, uint32(ah))) = be
	bf = 4
	bg = ah + bf
	ai = bd + bf
	I = *(*int32)(unsafe.Add(a, uint32(ai)))
	bh = -2139062144
	if (16843008-I|I)&bh == bh {
		bd = ai
		be = I
		ah = bg
		goto Q
	}
	aj = ai
	J = I
	K = bg
m:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(J)
	if J&255 == 0 {
		goto c
	}
	ak = aj + 1
	bi = K
R:
	bj = 1
	bk = bi + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bl)
	if bl != 0 {
		ak = ak + bj
		bi = bk
		goto R
	}
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	b9 = Fn27948(m, c, 8761607)
	a = m.M
	if b9 == 0 {
		goto S
	}
	ch = Fn27948(m, c, 8535853)
	a = m.M
	if ch == 0 {
		goto T
	}
	cl = Fn27948(m, c, 8668354)
	a = m.M
	if cl == 0 {
		goto U
	}
	cs = Fn27948(m, c, 8401955)
	a = m.M
	if cs == 0 {
		goto V
	}
	cw = Fn27948(m, c, 8413006)
	a = m.M
	if cw == 0 {
		goto W
	}
	cA = Fn27948(m, c, 8525623)
	a = m.M
	if cA != 0 {
		f = l
		goto a
	}
	S = b
n:
	x = S + 1
	au = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	bC = au & 255
	if bC == 32 {
		S = x
		goto n
	}
	if 4294967290 < uint32(au-14) {
		S = x
		goto n
	}
	bD = 1
	switch bC - 43 {
	case 0:
		bE = bD
		goto o
	default:
	case 2:
		goto X
	}
	bF = x - 1
	bG = au
	bH = bD
Y:
	bI = 0
	bJ = bG - 48
	if uint32(bJ) <= 9 {
		goto Z
	}
	aw = bI
aa:
	if bH != 0 {
		goto ab
	}
	bP = aw
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = bP
	f = l
a:
	m.G0 = d + 32
	if f != 0 {
		goto ad
	}
	bQ = 0
	Fn27161(m, l0, 8397341, bQ)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto f
	}
	Fn27081(m, l0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27042(m, l0, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	ax = bQ
k:
	ay = i + 4
	bR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bR != 24330144 {
		goto ae
	}
af:
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = 24330144
	bS = ax
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(A))) = 24330144
	aE = 0
	goto y
A:
	aJ = r + 1
	if aH-B != aJ {
		r = aJ
		goto z
	}
	V = aG
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	goto E
F:
	f = 0
	goto a
G:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ac = c
	F = b5
	G = k
	goto l
H:
	g = X
	n = aN
	goto d
I:
	g = Y
	n = aP
	goto d
J:
	g = Z
	n = aS
	goto d
M:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aj = b
	J = b7
	K = t
	goto m
N:
	h = ae
	o = a5
	goto e
O:
	h = af
	o = a7
	goto e
P:
	h = ag
	o = ba
	goto e
S:
	ca = m.G0
	u = ca + -64
	m.G0 = u
	L = -1
	if b == 0 {
		p = L
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bm == 0 {
		p = L
		goto g
	}
	cb = Fn27955(m, b)
	a = m.M
	if 63 < uint32(cb) {
		p = L
		goto g
	}
	al = b + 1
	N = u
	v = bm
ag:
	bn = v & 255
	if base.B2i32(uint32(bn-48) < 10)|base.B2i32(uint32(bn|32-97) < 26) != 0 {
		goto ah
	}
	am = N
ai:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bp != 0 {
		al = al + 1
		N = am
		v = bp
		goto ag
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cc)
	cd = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	an = 25522784
	O = 25522144
aj:
	P = O + (an-O)>>4<<3
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	br = cd - ce
	if br != 0 {
		Q = br
		goto p
	}
	bs = Fn27948(m, u, bq)
	a = m.M
	if bs != 0 {
		Q = bs
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = cf
g:
	m.G0 = u - -64
	bt = 0
	if bt < p {
		goto ak
	}
	aq = bt
al:
	*(*int32)(unsafe.Add(a, _consts[136])) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = aq
	f = l
	goto a
ah:
	if uint32((v-65)&255) < 26 {
		goto am
	}
	bo = v
an:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bo)
	am = N + 1
	goto ai
am:
	bo = v | 32
	goto an
ao:
	p = L
	goto g
p:
	cg = base.B2i32(Q < 0)
	if Q < 0 {
		goto ap
	}
	ao = an
aq:
	if Q < 0 {
		goto ar
	}
	ap = P + 8
as:
	if uint32(ap) <= uint32(ao) {
		an = ao
		O = ap
		goto aj
	}
	goto ao
ap:
	ao = P - 8
	goto aq
ar:
	ap = O
	goto as
ak:
	aq = p
	goto al
T:
	bu = 0
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ci != 111 {
		R = bu
		goto q
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cj != 110 {
		R = bu
		goto q
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	R = base.B2i32(ck == 0)
q:
	*(*uint8)(unsafe.Add(a, uint32(l0)+588)) = uint8(R)
	*(*uint8)(unsafe.Add(a, _consts[137])) = uint8(R)
	f = l
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 20
	cm = Fn27919(m, b, 8952313, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto f
	}
	switch cm - 1 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	default:
		w = 0
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = w
	f = 1
	goto a
at:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = cr * 10000
	goto h
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 10 <= ar {
		goto aw
	}
	bx = 100
	w = (bw + ar*bx) * bx
	goto h
av:
	co = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bv = 100
	w = co + (cp+cq*bv)*bv
	goto h
f:
	return 0
aw:
	w = bw + ar*10000
	goto h
V:
	by = 2
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ct != 111 {
		as = by
		goto r
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cu != 110 {
		as = by
		goto r
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cv != 0 {
		goto ax
	}
	bz = 1
ay:
	as = bz
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = as
	f = l
	goto a
ax:
	bz = 2
	goto ay
W:
	bA = 2
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cx != 111 {
		at = bA
		goto s
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cy != 110 {
		at = bA
		goto s
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cz != 0 {
		goto az
	}
	bB = 1
aA:
	at = bB
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = at
	f = l
	goto a
az:
	bB = 2
	goto aA
o:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	bF = x
	bG = cB
	bH = bE
	goto Y
X:
	bE = 0
	goto o
Z:
	av = bF + 1
	bK = bJ
	bL = bI
aB:
	bM = 10
	bN = bL*bM - bK
	cC = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bO = cC - 48
	if uint32(bO) < uint32(bM) {
		av = av + 1
		bK = bO
		bL = bN
		goto aB
	}
	aw = bN
	goto aa
ab:
	bP = 0 - aw
	goto ac
ad:
	ax = 0
	goto k
ae:
	Fn27978(m, bR)
	a = m.M
	goto af
}
func Fn27428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, k, q, l, D, r, aa, E, ab, F, ac, ad, G, H, I int32
	var s, n, ae, J, t, K, u, af, L, ag, v, N, O, ah, P, ai int32
	var Q, R, aj, S, T, e, U, V, ak, al, w, i, c, f, d, o int32
	var x, W, am, y, g, j, z, A, X, p, B, Y, an, C int32
	var h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	Z = m.G0
	b = Z - 480
	m.G0 = b
	k = l1
	q = -64
	for {
		l = b + 288 + q
		D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		r = 4
		aa = int32(uint32(D) >> (uint(r) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l+65))) = uint8(aa)
		E = 15
		ab = D & E
		*(*uint8)(unsafe.Add(a, uint32(l - -64))) = uint8(ab)
		F = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
		ac = int32(uint32(F) >> (uint(r) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l+67))) = uint8(ac)
		ad = F & E
		*(*uint8)(unsafe.Add(a, uint32(l+66))) = uint8(ad)
		G = q + r
		if G != 0 {
			k = k + 2
			q = G
			continue
		}
		break
		break
	}
	H = 0
	I = H
	s = H
	for {
		n = b + 288 + s
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		J = ae + I
		t = 8
		K = J + t
		u = 240
		af = J - K&u
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(af)
		L = n + 1
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		v = 4
		N = ag + base.I32_extend8_s(K)>>(uint(v)%32)
		O = N + t
		ah = N - O&u
		*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ah)
		P = n + 2
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
		Q = ai + base.I32_extend8_s(O)>>(uint(v)%32)
		R = Q + t
		aj = Q - R&u
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aj)
		S = base.I32_extend8_s(R) >> (uint(v) % 32)
		T = s + 3
		if T != 63 {
			I = S
			s = T
			continue
		}
		break
		break
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = h
	e = l0 + 40
	U = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int64)(unsafe.Add(a, uint32(l0+52))) = h
	*(*int64)(unsafe.Add(a, uint32(l0+60))) = h
	*(*int64)(unsafe.Add(a, uint32(l0+68))) = h
	V = 76
	*(*int64)(unsafe.Add(a, uint32(l0+V))) = 4294967296
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+351)))
	al = ak + S
	*(*uint8)(unsafe.Add(a, uint32(b)+351)) = uint8(al)
	base.MemoryFill(m, l0+84, int32(0), V)
	w = l0 + 120
	i = l0 + 80
	c = b + 208
	f = b + 168
	d = b + 248
	o = U
	x = 0
	for {
		W = b + 8
		am = int32(*(*int8)(unsafe.Add(a, uint32(b+288+o))))
		Fn27429(m, W, x, am)
		a = m.M
		y = b + 128
		Fn27425(m, y, l0, W)
		a = m.M
		Fn27416(m, l0, y, d)
		a = m.M
		Fn27416(m, e, f, c)
		a = m.M
		Fn27416(m, i, c, d)
		a = m.M
		Fn27416(m, w, y, f)
		a = m.M
		if uint32(o) < 62 {
			o = o + 2
			x = x + 1
			continue
		}
		break
		break
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	av = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	g = b + 128
	j = b + 360
	Fn27424(m, g, j)
	a = m.M
	Fn27416(m, j, g, d)
	a = m.M
	z = b + 400
	Fn27416(m, z, f, c)
	a = m.M
	A = b + 440
	Fn27416(m, A, c, d)
	a = m.M
	Fn27424(m, g, j)
	a = m.M
	Fn27416(m, j, g, d)
	a = m.M
	Fn27416(m, z, f, c)
	a = m.M
	Fn27416(m, A, c, d)
	a = m.M
	Fn27424(m, g, j)
	a = m.M
	Fn27416(m, j, g, d)
	a = m.M
	Fn27416(m, z, f, c)
	a = m.M
	Fn27416(m, A, c, d)
	a = m.M
	Fn27424(m, g, j)
	a = m.M
	Fn27416(m, l0, g, d)
	a = m.M
	Fn27416(m, e, f, c)
	a = m.M
	Fn27416(m, i, c, d)
	a = m.M
	Fn27416(m, w, g, f)
	a = m.M
	X = 0
	p = X
	B = X
	for {
		Y = b + 8
		an = int32(*(*int8)(unsafe.Add(a, uint32(b+288+p))))
		Fn27429(m, Y, B, an)
		a = m.M
		C = b + 128
		Fn27425(m, C, l0, Y)
		a = m.M
		Fn27416(m, l0, C, d)
		a = m.M
		Fn27416(m, e, f, c)
		a = m.M
		Fn27416(m, i, c, d)
		a = m.M
		Fn27416(m, w, C, f)
		a = m.M
		if uint32(p) < 62 {
			p = p + 2
			B = B + 1
			continue
		}
		break
		break
	}
	m.G0 = b + 480
	return
}
func Fn27479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var df, h, bz, bA, ad, dg, bB, bC, b, bD, ae, dh, aD, bE, aE, af int32
	var bF, di, c, ag, dj, bG, dk, bH, bI, K, bJ, bK, N, bL, g, i int32
	var O, bM, bN, bO, bP, ah, ai, bQ, bR, bS, bT, bU, bV, aF, L, aG int32
	var bW, bX, bY, bZ, b0, b1, aH, aI, b2, b3, b4, b5, b6, b7, aJ, b8 int32
	var b9, ca, U, V, cb, cc, dl, aK, cd, o, dm, ce, aj, cf, aL, aM int32
	var dn, cg, ak, ch, aN, do, ci, aO, cj, aP, dp, al, aQ, aR, aS, ck int32
	var cl, P, dq, W, cm, q, cn, dr, am, aT, co, ds, cp, aU, an, aV int32
	var cq, dt, cr, aW, aX, cs, du, r, j, s, dv, X, ct, t, cu, dw int32
	var ao, aY, cv, dx, cw, aZ, ap, a0, cx, dy, cy, a1, a2, cz, dz, k int32
	var u, v, dA, a3, Y, cA, w, dB, aq, a4, cB, dC, cC, a5, ar, a6 int32
	var cD, dD, cE, a7, a8, cF, dE, x, y, z, cG, d, Q, R, as, a9 int32
	var cH, at, Z, ba, cI, cJ, dF, cK, p, dG, cL, au, cM, bb, bc, dH int32
	var cN, av, cO, bd, dI, cP, be, cQ, bf, dJ, aw, bg, bh, bi, cR, cS int32
	var S, dK, aa, cT, A, cU, dL, ax, bj, cV, dM, cW, bk, ay, bl, cX int32
	var dN, cY, bm, bn, cZ, dO, B, l, C, dP, ab, c0, D, c1, dQ, az int32
	var bo, c2, dR, c3, bp, aA, bq, c4, dS, c5, br, bs, c6, dT, n, E int32
	var F, dU, bt, ac, c7, G, dV, aB, bu, c8, dW, c9, bv, aC, bw, da int32
	var dX, db, bx, by, dc, dY, H, I, J, dd, e, T, dZ, f int32
	var de, d0, d1 int64
	df = m.G0
	h = df - 16
	m.G0 = h
	bz = l1 + l2
	if uint32(bz) <= uint32(l1) {
		b = l1
		goto t
	}
	bA = l2
	ad = l1
z:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dg == 0 {
		b = ad
		goto t
	}
	bB = 1
	bC = bA - bB
	if bC != 0 {
		bA = bC
		ad = ad + bB
		goto z
	}
	b = bz
t:
	bD = b - l1
	ae = Fn27941(m, l1, 37, bD)
	a = m.M
	if ae == 0 {
		goto A
	}
	aD = -1
	bE = ae + 1
	if uint32(b) <= uint32(bE) {
		f = aD
		goto c
	}
	aE = bE
B:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if uint32((af-48)&255) < 10 {
		goto o
	}
	if uint32((af&223-65)&255) < 26 {
		goto o
	}
	if uint32(af-45) < 2 {
		goto o
	}
	if af != 95 {
		f = aD
		goto c
	}
o:
	bF = aE + 1
	if bF != b {
		aE = bF
		goto B
	}
	di = Fn27941(m, l1, 58, ae-l1)
	a = m.M
	if di == 0 {
		f = aD
		goto c
	}
	c = ae
C:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(h))) = de
	ag = -1
	if uint32(c) <= uint32(l1) {
		f = ag
		goto c
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dj != 58 {
		goto D
	}
	bG = l1 + 1
	if uint32(c) <= uint32(bG) {
		f = ag
		goto c
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dk != 58 {
		f = ag
		goto c
	}
	bH = l1 + 2
	bI = h
E:
	K = h + 16
	bJ = bH
	bK = h
	N = bI
	bL = ag
F:
	g = bJ
	i = bK
	O = bL
G:
	if uint32(c) <= uint32(g) {
		goto H
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch bM - 46 {
	case 0:
		goto j
	default:
	case 12:
		goto I
	}
	bN = base.I32_extend8_s(bM)
	bO = bN - 48
	if 10 <= uint32(bO) {
		goto J
	}
	ah = bO
K:
	ai = c - g
	if ai == 1 {
		U = ah
		V = O
		goto m
	}
	bQ = g + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	switch bR - 46 {
	case 0:
		goto j
	default:
	case 12:
		at = g
		Z = ah
		goto n
	}
	bS = base.I32_extend8_s(bR)
	bT = bS - 48
	if 10 <= uint32(bT) {
		goto L
	}
	aF = bT
M:
	L = -1
	if aF < 0 {
		f = L
		goto c
	}
	aG = aF | ah<<4
	if ai == 2 {
		U = aG
		V = L
		goto m
	}
	bW = g + 2
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	switch bX - 46 {
	case 0:
		goto j
	default:
	case 12:
		at = bQ
		Z = aG
		goto n
	}
	bY = base.I32_extend8_s(bX)
	bZ = bY - 48
	if 10 <= uint32(bZ) {
		goto N
	}
	aH = bZ
O:
	if aH < 0 {
		f = L
		goto c
	}
	aI = aH | aG<<4
	if ai == 3 {
		U = aI
		V = L
		goto m
	}
	b2 = g + 3
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	switch b3 - 46 {
	case 0:
		goto j
	default:
	case 12:
		at = bW
		Z = aI
		goto n
	}
	b4 = base.I32_extend8_s(b3)
	b5 = b4 - 48
	if 10 <= uint32(b5) {
		goto P
	}
	aJ = b5
Q:
	if aJ < 0 {
		f = L
		goto c
	}
	b8 = 4
	b9 = aJ | aI<<(uint(b8)%32)
	if ai == b8 {
		U = b9
		V = L
		goto m
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if ca == 58 {
		at = b2
		Z = b9
		goto n
	}
	if ca == 46 {
		goto j
	}
	f = L
c:
	m.G0 = h + 16
	return f
u:
	f = 0
	goto c
R:
	p = 0
	if uint32(b) <= uint32(l1) {
		e = p
		goto a
	}
	if l1 == 0 {
		e = p
		goto a
	}
	if b == 0 {
		e = p
		goto a
	}
	if h == 0 {
		e = p
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cL = dG - 48
	au = cL & 255
	if 9 < uint32(au) {
		e = p
		goto a
	}
	cM = 1
	bb = l1 + cM
	bc = b - l1
	if bc == cM {
		bh = bb
		bi = au
		goto p
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cN = (dH - 48) & 255
	if 9 < uint32(cN) {
		aw = bb
		bg = au
		goto v
	}
	av = au*10 + cN
	if 255 < uint32(av) {
		e = p
		goto a
	}
	cO = 2
	bd = l1 + cO
	if bc == cO {
		bh = bd
		bi = av
		goto p
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cP = (dI - 48) & 255
	if 9 < uint32(cP) {
		aw = bd
		bg = av
		goto v
	}
	be = av*10 + cP
	if 255 < uint32(be) {
		e = p
		goto a
	}
	cQ = 3
	bf = l1 + cQ
	if bc == cQ {
		bh = bf
		bi = be
		goto p
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if uint32((dJ-48)&255) < 10 {
		e = p
		goto a
	}
	aw = bf
	bg = be
v:
	if uint32(cL&255) <= 9 {
		cR = aw
		cS = bg
		S = aw
		goto w
	}
	e = p
a:
	T = e
k:
	if T == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -65536
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = dZ
	goto u
A:
	dh = Fn27941(m, l1, 58, bD)
	a = m.M
	if dh == 0 {
		goto R
	}
	c = b
	goto C
D:
	bH = l1
	bI = 0
	goto E
T:
	f = ba
	goto c
n:
	ba = -1
	cI = i + 2
	if uint32(K) < uint32(cI) {
		f = ba
		goto c
	}
	cJ = 8
	dF = Z<<(uint(cJ)%32) | int32(uint32(Z&65280)>>(uint(cJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dF)
	cK = at + 2
	if uint32(cK) < uint32(c) {
		g = cK
		i = cI
		O = ba
		goto G
	}
	goto T
q:
	if N != 0 {
		goto U
	}
	if R == K {
		goto r
	}
	f = as
	goto c
H:
	R = i
	as = O
	goto q
j:
	aK = -1
	cd = i + 4
	if uint32(K) < uint32(cd) {
		f = aK
		goto c
	}
	o = 0
	if uint32(c) <= uint32(g) {
		d = o
		goto b
	}
	if g == 0 {
		d = o
		goto b
	}
	if c == 0 {
		d = o
		goto b
	}
	if i == 0 {
		d = o
		goto b
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ce = dm - 48
	aj = ce & 255
	if 9 < uint32(aj) {
		d = o
		goto b
	}
	cf = 1
	aL = g + cf
	aM = c - g
	if aM == cf {
		aR = aL
		aS = aj
		goto s
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cg = (dn - 48) & 255
	if 9 < uint32(cg) {
		al = aL
		aQ = aj
		goto x
	}
	ak = aj*10 + cg
	if 255 < uint32(ak) {
		d = o
		goto b
	}
	ch = 2
	aN = g + ch
	if aM == ch {
		aR = aN
		aS = ak
		goto s
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ci = (do - 48) & 255
	if 9 < uint32(ci) {
		al = aN
		aQ = ak
		goto x
	}
	aO = ak*10 + ci
	if 255 < uint32(aO) {
		d = o
		goto b
	}
	cj = 3
	aP = g + cj
	if aM == cj {
		aR = aP
		aS = aO
		goto s
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if uint32((dp-48)&255) < 10 {
		d = o
		goto b
	}
	al = aP
	aQ = aO
x:
	if uint32(ce&255) <= 9 {
		ck = al
		cl = aQ
		P = al
		goto y
	}
	d = o
b:
	Q = d
l:
	if Q == 0 {
		f = aK
		goto c
	}
	R = cd
	as = aK
	goto q
V:
	f = O
	goto c
m:
	cb = i + 2
	if uint32(K) < uint32(cb) {
		goto W
	}
	cc = 8
	dl = U<<(uint(cc)%32) | int32(uint32(U&65280)>>(uint(cc)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dl)
	R = cb
	as = V
	goto q
I:
	if N == 0 {
		bJ = g + 1
		bK = i
		N = i
		bL = O
		goto F
	}
	f = O
	goto c
J:
	bP = bN | 32
	if uint32(bP-103) < 4294967290 {
		goto V
	}
	ah = bP - 87
	goto K
L:
	bU = bS | 32
	if 6 <= uint32(bU-97) {
		goto X
	}
	bV = bU - 87
Y:
	aF = bV
	goto M
X:
	bV = -1
	goto Y
N:
	b0 = bY | 32
	if 6 <= uint32(b0-97) {
		goto Z
	}
	b1 = b0 - 87
aa:
	aH = b1
	goto O
Z:
	b1 = -1
	goto aa
P:
	b6 = b4 | 32
	if 6 <= uint32(b6-97) {
		goto ab
	}
	b7 = b6 - 87
ac:
	aJ = b7
	goto Q
ab:
	b7 = -1
	goto ac
W:
	f = V
	goto c
y:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cl)
	if uint32(c) <= uint32(ck) {
		d = o
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dq != 46 {
		d = o
		goto b
	}
	W = P + 1
	cm = c - W
	if uint32(cm) <= uint32(c) {
		goto ad
	}
	q = 0
ae:
	if uint32(c) <= uint32(W) {
		goto af
	}
	cn = 0
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	am = (dr - 48) & 255
	if 10 <= uint32(am) {
		r = cn
		j = W
		s = cn
		goto d
	}
	aT = P + 2
	co = 1
	if q == co {
		goto ag
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cp = (ds - 48) & 255
	if 9 < uint32(cp) {
		goto ah
	}
	aU = 0
	an = am*10 + cp
	if 255 < uint32(an) {
		d = aU
		goto b
	}
	aV = P + 3
	cq = 2
	if q == cq {
		goto ai
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cr = (dt - 48) & 255
	if 9 < uint32(cr) {
		r = cq
		j = aV
		s = an
		goto d
	}
	aW = an*10 + cr
	if 255 < uint32(aW) {
		d = aU
		goto b
	}
	aX = P + 4
	cs = 3
	if q == cs {
		goto aj
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if uint32((du-48)&255) < 10 {
		d = aU
		goto b
	}
	r = cs
	j = aX
	s = aW
d:
	if r == 0 {
		goto ak
	}
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(s)
	if uint32(c) <= uint32(j) {
		goto al
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dv != 46 {
		d = 0
		goto b
	}
	X = j + 1
	ct = c - X
	if uint32(ct) <= uint32(c) {
		goto am
	}
	t = 0
an:
	if uint32(c) <= uint32(X) {
		goto ao
	}
	cu = 0
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ao = (dw - 48) & 255
	if 10 <= uint32(ao) {
		k = X
		u = cu
		v = cu
		goto e
	}
	aY = j + 2
	cv = 1
	if t == cv {
		goto ap
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cw = (dx - 48) & 255
	if 9 < uint32(cw) {
		goto aq
	}
	aZ = 0
	ap = ao*10 + cw
	if 255 < uint32(ap) {
		d = aZ
		goto b
	}
	a0 = j + 3
	cx = 2
	if t == cx {
		goto ar
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cy = (dy - 48) & 255
	if 9 < uint32(cy) {
		k = a0
		u = cx
		v = ap
		goto e
	}
	a1 = ap*10 + cy
	if 255 < uint32(a1) {
		d = aZ
		goto b
	}
	a2 = j + 4
	cz = 3
	if t == cz {
		goto as
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if uint32((dz-48)&255) < 10 {
		d = aZ
		goto b
	}
	k = a2
	u = cz
	v = a1
e:
	if u == 0 {
		goto at
	}
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(v)
	if uint32(c) <= uint32(k) {
		goto au
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dA != 46 {
		d = 0
		goto b
	}
	a3 = 0
	Y = k + 1
	cA = c - Y
	if uint32(cA) <= uint32(c) {
		goto av
	}
	w = a3
aw:
	if uint32(c) <= uint32(Y) {
		goto ax
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aq = (dB - 48) & 255
	if 10 <= uint32(aq) {
		x = 0
		y = Y
		z = a3
		goto f
	}
	a4 = k + 2
	cB = 1
	if w == cB {
		goto ay
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cC = (dC - 48) & 255
	if 9 < uint32(cC) {
		goto az
	}
	a5 = 0
	ar = aq*10 + cC
	if 255 < uint32(ar) {
		d = a5
		goto b
	}
	a6 = k + 3
	cD = 2
	if w == cD {
		goto aA
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cE = (dD - 48) & 255
	if 9 < uint32(cE) {
		x = cD
		y = a6
		z = ar
		goto f
	}
	a7 = ar*10 + cE
	if 255 < uint32(a7) {
		d = a5
		goto b
	}
	a8 = k + 4
	cF = 3
	if w == cF {
		goto aB
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if uint32((dE-48)&255) < 10 {
		d = a5
		goto b
	}
	x = cF
	y = a8
	z = a7
f:
	cG = 0
	if x == cG {
		d = cG
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(z)
	Q = base.B2i32(c == y)
	goto l
s:
	ck = aR
	cl = aS
	P = c
	goto y
ad:
	q = cm
	goto ae
af:
	r = q
	j = W
	s = 0
	goto d
ag:
	r = q
	j = aT
	s = am
	goto d
ah:
	r = co
	j = aT
	s = am
	goto d
ai:
	r = q
	j = aV
	s = an
	goto d
aj:
	r = q
	j = aX
	s = aW
	goto d
ak:
	Q = 0
	goto l
al:
	Q = 0
	goto l
am:
	t = ct
	goto an
ao:
	k = X
	u = t
	v = 0
	goto e
ap:
	k = aY
	u = t
	v = ao
	goto e
aq:
	k = aY
	u = cv
	v = ao
	goto e
ar:
	k = a0
	u = t
	v = ap
	goto e
as:
	k = a2
	u = t
	v = a1
	goto e
at:
	Q = 0
	goto l
au:
	Q = 0
	goto l
av:
	w = cA
	goto aw
ax:
	x = w
	y = Y
	z = a3
	goto f
ay:
	x = w
	y = a4
	z = aq
	goto f
az:
	x = cB
	y = a4
	z = aq
	goto f
aA:
	x = w
	y = a6
	z = ar
	goto f
aB:
	x = w
	y = a8
	z = a7
	goto f
r:
	d0 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d1
	goto u
U:
	if R == K {
		goto aC
	}
	a9 = R - N
	if a9 != 0 {
		goto aD
	}
aE:
	cH = K - R
	if cH == 0 {
		goto r
	}
	base.MemoryFill(m, N, int32(0), cH)
	goto r
aC:
	f = as
	goto c
aD:
	base.MemoryCopy(m, K-a9, N, a9)
	goto aE
w:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cS)
	if uint32(b) <= uint32(cR) {
		e = p
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dK != 46 {
		e = p
		goto a
	}
	aa = S + 1
	cT = b - aa
	if uint32(cT) <= uint32(b) {
		goto aF
	}
	A = 0
aG:
	if uint32(b) <= uint32(aa) {
		goto aH
	}
	cU = 0
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ax = (dL - 48) & 255
	if 10 <= uint32(ax) {
		B = cU
		l = aa
		C = cU
		goto g
	}
	bj = S + 2
	cV = 1
	if A == cV {
		goto aI
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cW = (dM - 48) & 255
	if 9 < uint32(cW) {
		goto aJ
	}
	bk = 0
	ay = ax*10 + cW
	if 255 < uint32(ay) {
		e = bk
		goto a
	}
	bl = S + 3
	cX = 2
	if A == cX {
		goto aK
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cY = (dN - 48) & 255
	if 9 < uint32(cY) {
		B = cX
		l = bl
		C = ay
		goto g
	}
	bm = ay*10 + cY
	if 255 < uint32(bm) {
		e = bk
		goto a
	}
	bn = S + 4
	cZ = 3
	if A == cZ {
		goto aL
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if uint32((dO-48)&255) < 10 {
		e = bk
		goto a
	}
	B = cZ
	l = bn
	C = bm
g:
	if B == 0 {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(C)
	if uint32(b) <= uint32(l) {
		goto aN
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dP != 46 {
		e = 0
		goto a
	}
	ab = l + 1
	c0 = b - ab
	if uint32(c0) <= uint32(b) {
		goto aO
	}
	D = 0
aP:
	if uint32(b) <= uint32(ab) {
		goto aQ
	}
	c1 = 0
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	az = (dQ - 48) & 255
	if 10 <= uint32(az) {
		n = ab
		E = c1
		F = c1
		goto h
	}
	bo = l + 2
	c2 = 1
	if D == c2 {
		goto aR
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	c3 = (dR - 48) & 255
	if 9 < uint32(c3) {
		goto aS
	}
	bp = 0
	aA = az*10 + c3
	if 255 < uint32(aA) {
		e = bp
		goto a
	}
	bq = l + 3
	c4 = 2
	if D == c4 {
		goto aT
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	c5 = (dS - 48) & 255
	if 9 < uint32(c5) {
		n = bq
		E = c4
		F = aA
		goto h
	}
	br = aA*10 + c5
	if 255 < uint32(br) {
		e = bp
		goto a
	}
	bs = l + 4
	c6 = 3
	if D == c6 {
		goto aU
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if uint32((dT-48)&255) < 10 {
		e = bp
		goto a
	}
	n = bs
	E = c6
	F = br
h:
	if E == 0 {
		goto aV
	}
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(F)
	if uint32(b) <= uint32(n) {
		goto aW
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dU != 46 {
		e = 0
		goto a
	}
	bt = 0
	ac = n + 1
	c7 = b - ac
	if uint32(c7) <= uint32(b) {
		goto aX
	}
	G = bt
aY:
	if uint32(b) <= uint32(ac) {
		goto aZ
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aB = (dV - 48) & 255
	if 10 <= uint32(aB) {
		H = 0
		I = ac
		J = bt
		goto i
	}
	bu = n + 2
	c8 = 1
	if G == c8 {
		goto a0
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	c9 = (dW - 48) & 255
	if 9 < uint32(c9) {
		goto a1
	}
	bv = 0
	aC = aB*10 + c9
	if 255 < uint32(aC) {
		e = bv
		goto a
	}
	bw = n + 3
	da = 2
	if G == da {
		goto a2
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	db = (dX - 48) & 255
	if 9 < uint32(db) {
		H = da
		I = bw
		J = aC
		goto i
	}
	bx = aC*10 + db
	if 255 < uint32(bx) {
		e = bv
		goto a
	}
	by = n + 4
	dc = 3
	if G == dc {
		goto a3
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32((dY-48)&255) < 10 {
		e = bv
		goto a
	}
	H = dc
	I = by
	J = bx
i:
	dd = 0
	if H == dd {
		e = dd
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(J)
	T = base.B2i32(b == I)
	goto k
p:
	cR = bh
	cS = bi
	S = b
	goto w
aF:
	A = cT
	goto aG
aH:
	B = A
	l = aa
	C = 0
	goto g
aI:
	B = A
	l = bj
	C = ax
	goto g
aJ:
	B = cV
	l = bj
	C = ax
	goto g
aK:
	B = A
	l = bl
	C = ay
	goto g
aL:
	B = A
	l = bn
	C = bm
	goto g
aM:
	T = 0
	goto k
aN:
	T = 0
	goto k
aO:
	D = c0
	goto aP
aQ:
	n = ab
	E = D
	F = 0
	goto h
aR:
	n = bo
	E = D
	F = az
	goto h
aS:
	n = bo
	E = c2
	F = az
	goto h
aT:
	n = bq
	E = D
	F = aA
	goto h
aU:
	n = bs
	E = D
	F = br
	goto h
aV:
	T = 0
	goto k
aW:
	T = 0
	goto k
aX:
	G = c7
	goto aY
aZ:
	H = G
	I = ac
	J = bt
	goto i
a0:
	H = G
	I = bu
	J = aB
	goto i
a1:
	H = c8
	I = bu
	J = aB
	goto i
a2:
	H = G
	I = bw
	J = aC
	goto i
a3:
	H = G
	I = by
	J = bx
	goto i
S:
	f = -1
	goto c
}
func Fn27480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, aF, ac, u, ad, D, E, aG, ae, v, af, F, aH, ag, G, ah int32
	var H, aI, w, I, J, K, ai, aj, q, aJ, r, ak, f, al, aK, x int32
	var L, am, aL, an, N, y, O, ao, aM, ap, P, Q, aq, aN, g, c int32
	var h, aO, s, ar, i, as, aP, z, R, at, aQ, au, S, A, T, av int32
	var aR, aw, U, V, ax, aS, d, j, k, aT, W, t, ay, l, aU, B int32
	var X, az, aV, aA, Y, C, Z, aB, aW, aC, aa, ab, aD, aX, n, o int32
	var p, aE, a int32
	e = 0
	if uint32(l1) <= uint32(l0) {
		a = e
		goto a
	}
	if l0 == 0 {
		a = e
		goto a
	}
	if l1 == 0 {
		a = e
		goto a
	}
	if l2 == 0 {
		a = e
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	ac = aF - 48
	u = ac & 255
	if 9 < uint32(u) {
		a = e
		goto a
	}
	ad = 1
	D = l0 + ad
	E = l1 - l0
	if E == ad {
		J = D
		K = u
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ae = (aG - 48) & 255
	if 9 < uint32(ae) {
		w = D
		I = u
		goto f
	}
	v = u*10 + ae
	if 255 < uint32(v) {
		a = e
		goto a
	}
	af = 2
	F = l0 + af
	if E == af {
		J = F
		K = v
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	ag = (aH - 48) & 255
	if 9 < uint32(ag) {
		w = F
		I = v
		goto f
	}
	G = v*10 + ag
	if 255 < uint32(G) {
		a = e
		goto a
	}
	ah = 3
	H = l0 + ah
	if E == ah {
		J = H
		K = G
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if uint32((aI-48)&255) < 10 {
		a = e
		goto a
	}
	w = H
	I = G
f:
	if uint32(ac&255) <= 9 {
		ai = w
		aj = I
		q = w
		goto g
	}
	a = e
a:
	return a
g:
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(aj)
	if uint32(l1) <= uint32(ai) {
		a = e
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aJ != 46 {
		a = e
		goto a
	}
	r = q + 1
	ak = l1 - r
	if uint32(ak) <= uint32(l1) {
		goto h
	}
	f = 0
i:
	if uint32(l1) <= uint32(r) {
		goto j
	}
	al = 0
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	x = (aK - 48) & 255
	if 10 <= uint32(x) {
		g = al
		c = r
		h = al
		goto b
	}
	L = q + 2
	am = 1
	if f == am {
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	an = (aL - 48) & 255
	if 9 < uint32(an) {
		goto l
	}
	N = 0
	y = x*10 + an
	if 255 < uint32(y) {
		a = N
		goto a
	}
	O = q + 3
	ao = 2
	if f == ao {
		goto m
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	ap = (aM - 48) & 255
	if 9 < uint32(ap) {
		g = ao
		c = O
		h = y
		goto b
	}
	P = y*10 + ap
	if 255 < uint32(P) {
		a = N
		goto a
	}
	Q = q + 4
	aq = 3
	if f == aq {
		goto n
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if uint32((aN-48)&255) < 10 {
		a = N
		goto a
	}
	g = aq
	c = Q
	h = P
b:
	if g == 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(b, uint32(l2+1))) = uint8(h)
	if uint32(l1) <= uint32(c) {
		goto p
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aO != 46 {
		a = 0
		goto a
	}
	s = c + 1
	ar = l1 - s
	if uint32(ar) <= uint32(l1) {
		goto q
	}
	i = 0
r:
	if uint32(l1) <= uint32(s) {
		goto s
	}
	as = 0
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	z = (aP - 48) & 255
	if 10 <= uint32(z) {
		d = s
		j = as
		k = as
		goto c
	}
	R = c + 2
	at = 1
	if i == at {
		goto t
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	au = (aQ - 48) & 255
	if 9 < uint32(au) {
		goto u
	}
	S = 0
	A = z*10 + au
	if 255 < uint32(A) {
		a = S
		goto a
	}
	T = c + 3
	av = 2
	if i == av {
		goto v
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	aw = (aR - 48) & 255
	if 9 < uint32(aw) {
		d = T
		j = av
		k = A
		goto c
	}
	U = A*10 + aw
	if 255 < uint32(U) {
		a = S
		goto a
	}
	V = c + 4
	ax = 3
	if i == ax {
		goto w
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if uint32((aS-48)&255) < 10 {
		a = S
		goto a
	}
	d = V
	j = ax
	k = U
c:
	if j == 0 {
		goto x
	}
	*(*uint8)(unsafe.Add(b, uint32(l2+2))) = uint8(k)
	if uint32(l1) <= uint32(d) {
		goto y
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aT != 46 {
		a = 0
		goto a
	}
	W = 0
	t = d + 1
	ay = l1 - t
	if uint32(ay) <= uint32(l1) {
		goto z
	}
	l = W
A:
	if uint32(l1) <= uint32(t) {
		goto B
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	B = (aU - 48) & 255
	if 10 <= uint32(B) {
		n = 0
		o = t
		p = W
		goto d
	}
	X = d + 2
	az = 1
	if l == az {
		goto C
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	aA = (aV - 48) & 255
	if 9 < uint32(aA) {
		goto D
	}
	Y = 0
	C = B*10 + aA
	if 255 < uint32(C) {
		a = Y
		goto a
	}
	Z = d + 3
	aB = 2
	if l == aB {
		goto E
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	aC = (aW - 48) & 255
	if 9 < uint32(aC) {
		n = aB
		o = Z
		p = C
		goto d
	}
	aa = C*10 + aC
	if 255 < uint32(aa) {
		a = Y
		goto a
	}
	ab = d + 4
	aD = 3
	if l == aD {
		goto F
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if uint32((aX-48)&255) < 10 {
		a = Y
		goto a
	}
	n = aD
	o = ab
	p = aa
d:
	aE = 0
	if n == aE {
		a = aE
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l2+3))) = uint8(p)
	return base.B2i32(l1 == o)
e:
	ai = J
	aj = K
	q = l1
	goto g
h:
	f = ak
	goto i
j:
	g = f
	c = r
	h = 0
	goto b
k:
	g = f
	c = L
	h = x
	goto b
l:
	g = am
	c = L
	h = x
	goto b
m:
	g = f
	c = O
	h = y
	goto b
n:
	g = f
	c = Q
	h = P
	goto b
o:
	return 0
p:
	return 0
q:
	i = ar
	goto r
s:
	d = s
	j = i
	k = 0
	goto c
t:
	d = R
	j = i
	k = z
	goto c
u:
	d = R
	j = at
	k = z
	goto c
v:
	d = T
	j = i
	k = A
	goto c
w:
	d = V
	j = i
	k = U
	goto c
x:
	return 0
y:
	return 0
z:
	l = ay
	goto A
B:
	n = l
	o = t
	p = W
	goto d
C:
	n = l
	o = X
	p = B
	goto d
D:
	n = az
	o = X
	p = B
	goto d
E:
	n = l
	o = Z
	p = C
	goto d
F:
	n = l
	o = ab
	p = aa
	goto d
}
func Fn27621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var d, o, g, e, K, k, f, p, h, L, i, N, O, P, q, Q int64
	var R, S, T, r, U, s, V, l, t, W, b int64
	var X, c, u, Y, Z, aa, ab, v, ac, ad, w, ae, af, ag, ah, ai int32
	var aj, ak, j, al, am, an, x, ao, ap, aq, ar, y, as, at, z, au int32
	var av, aw, ax, ay, az, aA, aB, aC, A, aD, aE, B, aF, aG, C, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, D, E, F, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, G, be, bf, bg, bh, bi, bj, H, bk, I, n, J, bl int32
	_, _ = aL, aR
	d = 0
	X = m.G0
	c = X - 96
	m.G0 = c
	switch l4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	case 14:
		goto o
	case 19:
		goto p
	}
	W = Fn27643(m, l0, l2, l3, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	b = W
a:
	m.G0 = c + 96
	return b
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = -4294967276
	bk = m.G0
	I = bk - 16
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = c
	n = c
	l = int64(1) << (uint(base.I64_extend_i32_u(int32(19))) % 64)
q:
	J = n + 4
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	t = int64(*(*int32)(unsafe.Add(a, uint32(n))))
	if 0 <= t {
		n = J
		l = l | int64(1)<<(uint(t)%64)
		goto q
	}
	b = l | 63
	goto a
p:
	if uint64(l3) <= 23 {
		goto r
	}
	bd = 2110
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(bd)
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V | 20
	G = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[138])))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if bf != 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[139])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	H = bi
t:
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(H)
	b = 24
	goto a
n:
	if l1 == 0 {
		b = d
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[139])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[138])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	m.T0[ba].(func(*base.Module, int32))(m, a8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn27978(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	Fn27978(m, l1)
	a = m.M
	b = d
	goto a
m:
	if 8 <= uint64(l3) {
		goto u
	}
	s = -1
v:
	b = s
	goto a
l:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a1 == 1 {
		goto w
	}
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+52)) = uint16(a4)
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = T & 4294967223
	*(*int64)(unsafe.Add(a, uint32(l2))) = r | 64
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if a5 != 1 {
		b = d
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(l2))) = r | 68
	b = d
	goto a
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[139])))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[138])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, aW)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	b = base.I64_extend_i32_u(aZ) - 1
	goto a
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj != 0 {
		b = -1
		goto a
	}
	g = 0
	if l3 == g {
		b = g
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ak != 0 {
		b = g
		goto a
	}
	j = l1 + 40
	e = g
x:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l3 - e
	al = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[139])))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[138])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+36))
	x = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, l2+base.I32_wrap_i64(e), c+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)+32))
	k = K + e
	if x == 2 {
		goto y
	}
	f = k
z:
	switch x - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
d:
	if uint64(k) < uint64(l3) {
		e = f
		goto x
	}
c:
	if f != 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV != 0 {
		goto E
	}
	q = 0
F:
	b = q
	goto a
i:
	o = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = o
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(u)
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	Y = Fn27656(m, l0, c+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if 0 <= Y {
		goto G
	}
H:
	if l0 == 0 {
		goto I
	}
	v = Fn27625(m, l0)
	a = m.M
	if l1 == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = ad
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
f:
	b = o
	goto a
K:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[139])))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[138])))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, c+32, c+8)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		b = base.I64_extend_i32_u(ah) - 1
		goto a
	}
b:
	return 0
G:
	aa = Fn27639(m, l0, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if 0 <= aa {
		goto K
	}
	goto H
I:
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	w = 0
	goto J
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aT != 0 {
		goto c
	}
	if l1 != 0 {
		goto L
	}
M:
	goto c
y:
	f = e
	goto z
C:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if aD != 0 {
		goto c
	}
	i = Fn27651(m, l0, j, 8192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if i < 0 {
		goto N
	}
	if i == 0 {
		goto O
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 0 <= O {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = i
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[139])))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[138])))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int64) int32)(m, aO, j, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto d
A:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if aq != 0 {
		goto e
	}
	p = Fn27651(m, l0, j, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if p < 0 {
		goto R
	}
	if p == 0 {
		goto S
	}
T:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if aA != 1 {
		goto e
	}
	if l1 != 0 {
		goto U
	}
V:
	goto c
e:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if h < 0 {
		goto W
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if aB != 1 {
		goto c
	}
	if uint64(k) < uint64(h) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = h
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(aC)
	A = base.I32_wrap_i64(h)
	if A != 0 {
		goto X
	}
Y:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	b = L
	goto a
R:
	if l0 == 0 {
		goto Z
	}
	y = Fn27625(m, l0)
	a = m.M
	if l1 == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	at = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = at
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
g:
	goto c
Z:
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	z = 0
	goto aa
S:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[139])))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[138])))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto e
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 25
	*(*int32)(unsafe.Add(a, uint32(l1))) = 21
	goto V
W:
	if l1 != 0 {
		goto ab
	}
ac:
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20
	goto ac
X:
	base.MemoryCopy(m, l2, j, A)
	goto Y
N:
	if l0 == 0 {
		goto ad
	}
	B = Fn27625(m, l0)
	a = m.M
	if l1 == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = aG
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
h:
	goto c
ad:
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	C = 0
	goto ae
O:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[139])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[138])))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 0 <= N {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto d
P:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(aN)
	goto Q
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20
	goto M
D:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(aU)
	P = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = P + f
	b = f
	goto a
E:
	q = -1
	goto F
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if a2 != 1 {
		S = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = S & 4294967223
		b = d
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if a3 != 0 {
		goto af
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 4294967293 < uint32(D) {
		goto ag
	}
	E = D
ah:
	F = E
ai:
	*(*uint16)(unsafe.Add(a, uint32(l2)+52)) = uint16(F)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = R | 72
	b = d
	goto a
af:
	F = 0
	goto ai
ag:
	E = 8
	goto ah
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a7
	s = 8
	goto v
r:
	if l1 != 0 {
		goto aj
	}
ak:
	b = -1
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	goto ak
s:
	H = 0
	goto t
}
func Fn27818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, cC, b, cD, cE, cF, cG, cH, cI, bb, v, bc, w, bd, be, x int32
	var bf, p, an, bg, ao, bh, bi, bj, ap, aq, bk, ar, bl, U, bm, h int32
	var y, V, cJ, cK, bn, c, as, bo, z, bp, A, bq, br, B, bs, q int32
	var at, bt, au, bu, bv, bw, av, aw, bx, ax, by, W, bz, i, C, X int32
	var cL, cM, bA, d, ay, bB, D, bC, E, bD, bE, F, bF, r, az, bG int32
	var aA, bH, bI, bJ, aB, aC, bK, aD, bL, Y, bM, j, G, Z, cN, cO int32
	var bN, e, aE, bO, H, bP, I, bQ, bR, J, bS, s, aF, bT, aG, bU int32
	var bV, bW, aH, aI, bX, aJ, bY, aa, bZ, k, K, ab, cP, cQ, b0, f int32
	var aK, b1, L, b2, N, b3, b4, O, b5, t, aL, b6, aM, b7, b8, b9 int32
	var aN, aO, ca, aP, cb, ac, cc, l, P, ad, cR, cS, cd, g, aQ, ce int32
	var Q, cf, R, cg, ch, S, ci, u, aR, cj, aS, ck, cl, cm, aT, aU int32
	var cn, aV, co, ae, cp, n, aW, af, cT, aX, o, ag, ah, ai, aj, ak int32
	var aY, al, cU, cq, aZ, a0, cr, cV, cs, a1, a2, ct, cW, cu, a3, a4 int32
	var cv, cX, cw, a5, a6, cx, cY, cy, am, a7, cZ, cz, cA, a8, c0, a9 int32
	var cB, T int32
	var c1, c2, c3 int64
	ba = 0
	cC = m.G0
	b = cC - 32
	m.G0 = b
	if 6 < uint32(l0) {
		T = ba
		goto n
	}
	if l0 == 6 {
		goto A
	}
	if l1 != 0 {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[140])))
	a9 = c0
C:
	if a9 != 0 {
		goto D
	}
	cB = 9128942
E:
	T = cB
n:
	m.G0 = b + 32
	return T
g:
	T = 0
	goto n
A:
	if l1 == 0 {
		goto F
	}
	c1 = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b))) = c3
	if l1&3 == 0 {
		p = l1
		goto h
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bb == 0 {
		goto G
	}
	if bb != 59 {
		goto H
	}
	y = l1
o:
	V = y - l1
	if V <= 23 {
		goto I
	}
	c = l1
J:
	as = Fn27817(m, 0, b)
	a = m.M
	if as == -1 {
		goto g
	}
	if c&3 == 0 {
		q = c
		goto i
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bo == 0 {
		goto K
	}
	if bo != 59 {
		goto L
	}
	C = c
p:
	X = C - c
	if X <= 23 {
		goto M
	}
	d = c
N:
	ay = Fn27817(m, 1, b)
	a = m.M
	if ay == -1 {
		goto g
	}
	if d&3 == 0 {
		r = d
		goto j
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bB == 0 {
		goto O
	}
	if bB != 59 {
		goto P
	}
	G = d
q:
	Z = G - d
	if Z <= 23 {
		goto Q
	}
	e = d
R:
	aE = Fn27817(m, 2, b)
	a = m.M
	if aE == -1 {
		goto g
	}
	if e&3 == 0 {
		s = e
		goto k
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bO == 0 {
		goto S
	}
	if bO != 59 {
		goto T
	}
	K = e
r:
	ab = K - e
	if ab <= 23 {
		goto U
	}
	f = e
V:
	aK = Fn27817(m, 3, b)
	a = m.M
	if aK == -1 {
		goto g
	}
	if f&3 == 0 {
		t = f
		goto l
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b1 == 0 {
		goto W
	}
	if b1 != 59 {
		goto X
	}
	P = f
s:
	ad = P - f
	if ad <= 23 {
		goto Y
	}
	g = f
Z:
	aQ = Fn27817(m, 4, b)
	a = m.M
	if aQ == -1 {
		goto g
	}
	if g&3 == 0 {
		u = g
		goto m
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ce == 0 {
		goto aa
	}
	if ce != 59 {
		goto ab
	}
	aW = g
t:
	af = aW - g
	if af <= 23 {
		goto ac
	}
ad:
	aX = Fn27817(m, 5, b)
	a = m.M
	if aX == -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = aX
	*(*int32)(unsafe.Add(a, _consts[145])) = aQ
	*(*int32)(unsafe.Add(a, _consts[146])) = aK
	*(*int32)(unsafe.Add(a, _consts[147])) = aE
	*(*int32)(unsafe.Add(a, _consts[148])) = ay
	*(*int32)(unsafe.Add(a, _consts[140])) = as
	o = as
	ag = aX
	ah = ay
	ai = aQ
	aj = aK
	ak = aE
ae:
	if o != 0 {
		goto af
	}
	aY = 9128942
ag:
	al = Fn27955(m, aY)
	a = m.M
	if al != 0 {
		goto ah
	}
ai:
	cU = 59
	*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[149]))) = uint8(cU)
	cq = al + 25709809
	if ah != 0 {
		goto aj
	}
	aZ = 9128942
ak:
	a0 = Fn27955(m, aZ)
	a = m.M
	if a0 != 0 {
		goto al
	}
am:
	cr = cq + a0
	cV = 59
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(cV)
	cs = cr + 1
	if ak != 0 {
		goto an
	}
	a1 = 9128942
ao:
	a2 = Fn27955(m, a1)
	a = m.M
	if a2 != 0 {
		goto ap
	}
aq:
	ct = cs + a2
	cW = 59
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(cW)
	cu = ct + 1
	if aj != 0 {
		goto ar
	}
	a3 = 9128942
as:
	a4 = Fn27955(m, a3)
	a = m.M
	if a4 != 0 {
		goto at
	}
au:
	cv = cu + a4
	cX = 59
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(cX)
	cw = cv + 1
	if ai != 0 {
		goto av
	}
	a5 = 9128942
aw:
	a6 = Fn27955(m, a5)
	a = m.M
	if a6 != 0 {
		goto ax
	}
ay:
	cx = cw + a6
	cY = 59
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(cY)
	cy = cx + 1
	if ag != 0 {
		goto az
	}
	am = 9128942
aA:
	a7 = Fn27955(m, am)
	a = m.M
	if a7 != 0 {
		goto aB
	}
aC:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cy+a7))) = uint8(cZ)
	if o == ah {
		goto aD
	}
	cz = 1
aE:
	if base.B2i32(o == ak)+cz+base.B2i32(o == aj)+base.B2i32(o == ai)+base.B2i32(o == ag) != 6 {
		goto aF
	}
	cA = am
aG:
	T = cA
	goto n
F:
	cD = *(*int32)(unsafe.Add(a, _consts[144]))
	cE = *(*int32)(unsafe.Add(a, _consts[145]))
	cF = *(*int32)(unsafe.Add(a, _consts[146]))
	cG = *(*int32)(unsafe.Add(a, _consts[147]))
	cH = *(*int32)(unsafe.Add(a, _consts[148]))
	cI = *(*int32)(unsafe.Add(a, _consts[140]))
	o = cI
	ag = cD
	ah = cH
	ai = cE
	aj = cF
	ak = cG
	goto ae
a:
	y = h
	goto o
h:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = -2139062144
	if (16843008-an|an)&bg != bg {
		ar = p
		goto u
	}
	ao = p
	bh = an
aH:
	bi = bh ^ 993737531
	bj = -2139062144
	if (16843008-bi|bi)&bj != bj {
		ar = ao
		goto u
	}
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	bk = -2139062144
	if (16843008-aq|aq)&bk == bk {
		ao = ap
		bh = aq
		goto aH
	}
	ar = ap
u:
	bl = ar - 1
aI:
	U = bl + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bm == 0 {
		h = U
		goto a
	}
	if bm != 59 {
		bl = U
		goto aI
	}
	h = U
	goto a
H:
	v = l1 + 1
	if v&3 == 0 {
		goto aJ
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bc == 0 {
		h = v
		goto a
	}
	if bc == 59 {
		h = v
		goto a
	}
	w = l1 + 2
	if w&3 == 0 {
		goto aK
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bd == 0 {
		h = w
		goto a
	}
	if bd == 59 {
		h = w
		goto a
	}
	be = 3
	x = l1 + be
	if x&be == 0 {
		goto aL
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bf == 0 {
		h = x
		goto a
	}
	if bf == 59 {
		h = x
		goto a
	}
	p = l1 + 4
	goto h
G:
	y = l1
	goto o
aJ:
	p = v
	goto h
aK:
	p = w
	goto h
aL:
	p = x
	goto h
I:
	if V != 0 {
		goto aM
	}
aN:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(V+b))) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cK != 0 {
		goto aO
	}
	bn = l1
aP:
	c = bn
	goto J
aM:
	base.MemoryCopy(m, b, l1, V)
	goto aN
aO:
	bn = y + 1
	goto aP
b:
	C = i
	goto p
i:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = -2139062144
	if (16843008-at|at)&bt != bt {
		ax = q
		goto v
	}
	au = q
	bu = at
aQ:
	bv = bu ^ 993737531
	bw = -2139062144
	if (16843008-bv|bv)&bw != bw {
		ax = au
		goto v
	}
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bx = -2139062144
	if (16843008-aw|aw)&bx == bx {
		au = av
		bu = aw
		goto aQ
	}
	ax = av
v:
	by = ax - 1
aR:
	W = by + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bz == 0 {
		i = W
		goto b
	}
	if bz != 59 {
		by = W
		goto aR
	}
	i = W
	goto b
L:
	z = c + 1
	if z&3 == 0 {
		goto aS
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bp == 0 {
		i = z
		goto b
	}
	if bp == 59 {
		i = z
		goto b
	}
	A = c + 2
	if A&3 == 0 {
		goto aT
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bq == 0 {
		i = A
		goto b
	}
	if bq == 59 {
		i = A
		goto b
	}
	br = 3
	B = c + br
	if B&br == 0 {
		goto aU
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bs == 0 {
		i = B
		goto b
	}
	if bs == 59 {
		i = B
		goto b
	}
	q = c + 4
	goto i
K:
	C = c
	goto p
aS:
	q = z
	goto i
aT:
	q = A
	goto i
aU:
	q = B
	goto i
M:
	if X != 0 {
		goto aV
	}
aW:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(b+X))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cM != 0 {
		goto aX
	}
	bA = c
aY:
	d = bA
	goto N
aV:
	base.MemoryCopy(m, b, c, X)
	goto aW
aX:
	bA = C + 1
	goto aY
c:
	G = j
	goto q
j:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	bG = -2139062144
	if (16843008-az|az)&bG != bG {
		aD = r
		goto w
	}
	aA = r
	bH = az
aZ:
	bI = bH ^ 993737531
	bJ = -2139062144
	if (16843008-bI|bI)&bJ != bJ {
		aD = aA
		goto w
	}
	aB = aA + 4
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	bK = -2139062144
	if (16843008-aC|aC)&bK == bK {
		aA = aB
		bH = aC
		goto aZ
	}
	aD = aB
w:
	bL = aD - 1
a0:
	Y = bL + 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bM == 0 {
		j = Y
		goto c
	}
	if bM != 59 {
		bL = Y
		goto a0
	}
	j = Y
	goto c
P:
	D = d + 1
	if D&3 == 0 {
		goto a1
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bC == 0 {
		j = D
		goto c
	}
	if bC == 59 {
		j = D
		goto c
	}
	E = d + 2
	if E&3 == 0 {
		goto a2
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bD == 0 {
		j = E
		goto c
	}
	if bD == 59 {
		j = E
		goto c
	}
	bE = 3
	F = d + bE
	if F&bE == 0 {
		goto a3
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bF == 0 {
		j = F
		goto c
	}
	if bF == 59 {
		j = F
		goto c
	}
	r = d + 4
	goto j
O:
	G = d
	goto q
a1:
	r = D
	goto j
a2:
	r = E
	goto j
a3:
	r = F
	goto j
Q:
	if Z != 0 {
		goto a4
	}
a5:
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cO != 0 {
		goto a6
	}
	bN = d
a7:
	e = bN
	goto R
a4:
	base.MemoryCopy(m, b, d, Z)
	goto a5
a6:
	bN = G + 1
	goto a7
d:
	K = k
	goto r
k:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	bT = -2139062144
	if (16843008-aF|aF)&bT != bT {
		aJ = s
		goto x
	}
	aG = s
	bU = aF
a8:
	bV = bU ^ 993737531
	bW = -2139062144
	if (16843008-bV|bV)&bW != bW {
		aJ = aG
		goto x
	}
	aH = aG + 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bX = -2139062144
	if (16843008-aI|aI)&bX == bX {
		aG = aH
		bU = aI
		goto a8
	}
	aJ = aH
x:
	bY = aJ - 1
a9:
	aa = bY + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bZ == 0 {
		k = aa
		goto d
	}
	if bZ != 59 {
		bY = aa
		goto a9
	}
	k = aa
	goto d
T:
	H = e + 1
	if H&3 == 0 {
		goto ba
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bP == 0 {
		k = H
		goto d
	}
	if bP == 59 {
		k = H
		goto d
	}
	I = e + 2
	if I&3 == 0 {
		goto bb
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bQ == 0 {
		k = I
		goto d
	}
	if bQ == 59 {
		k = I
		goto d
	}
	bR = 3
	J = e + bR
	if J&bR == 0 {
		goto bc
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bS == 0 {
		k = J
		goto d
	}
	if bS == 59 {
		k = J
		goto d
	}
	s = e + 4
	goto k
S:
	K = e
	goto r
ba:
	s = H
	goto k
bb:
	s = I
	goto k
bc:
	s = J
	goto k
U:
	if ab != 0 {
		goto bd
	}
be:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ab))) = uint8(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cQ != 0 {
		goto bf
	}
	b0 = e
bg:
	f = b0
	goto V
bd:
	base.MemoryCopy(m, b, e, ab)
	goto be
bf:
	b0 = K + 1
	goto bg
e:
	P = l
	goto s
l:
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = -2139062144
	if (16843008-aL|aL)&b6 != b6 {
		aP = t
		goto y
	}
	aM = t
	b7 = aL
bh:
	b8 = b7 ^ 993737531
	b9 = -2139062144
	if (16843008-b8|b8)&b9 != b9 {
		aP = aM
		goto y
	}
	aN = aM + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	ca = -2139062144
	if (16843008-aO|aO)&ca == ca {
		aM = aN
		b7 = aO
		goto bh
	}
	aP = aN
y:
	cb = aP - 1
bi:
	ac = cb + 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cc == 0 {
		l = ac
		goto e
	}
	if cc != 59 {
		cb = ac
		goto bi
	}
	l = ac
	goto e
X:
	L = f + 1
	if L&3 == 0 {
		goto bj
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b2 == 0 {
		l = L
		goto e
	}
	if b2 == 59 {
		l = L
		goto e
	}
	N = f + 2
	if N&3 == 0 {
		goto bk
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if b3 == 0 {
		l = N
		goto e
	}
	if b3 == 59 {
		l = N
		goto e
	}
	b4 = 3
	O = f + b4
	if O&b4 == 0 {
		goto bl
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if b5 == 0 {
		l = O
		goto e
	}
	if b5 == 59 {
		l = O
		goto e
	}
	t = f + 4
	goto l
W:
	P = f
	goto s
bj:
	t = L
	goto l
bk:
	t = N
	goto l
bl:
	t = O
	goto l
Y:
	if ad != 0 {
		goto bm
	}
bn:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ad))) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cS != 0 {
		goto bo
	}
	cd = f
bp:
	g = cd
	goto Z
bm:
	base.MemoryCopy(m, b, f, ad)
	goto bn
bo:
	cd = P + 1
	goto bp
f:
	aW = n
	goto t
m:
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = -2139062144
	if (16843008-aR|aR)&cj != cj {
		aV = u
		goto z
	}
	aS = u
	ck = aR
bq:
	cl = ck ^ 993737531
	cm = -2139062144
	if (16843008-cl|cl)&cm != cm {
		aV = aS
		goto z
	}
	aT = aS + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	cn = -2139062144
	if (16843008-aU|aU)&cn == cn {
		aS = aT
		ck = aU
		goto bq
	}
	aV = aT
z:
	co = aV - 1
br:
	ae = co + 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cp == 0 {
		n = ae
		goto f
	}
	if cp != 59 {
		co = ae
		goto br
	}
	n = ae
	goto f
ab:
	Q = g + 1
	if Q&3 == 0 {
		goto bs
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cf == 0 {
		n = Q
		goto f
	}
	if cf == 59 {
		n = Q
		goto f
	}
	R = g + 2
	if R&3 == 0 {
		goto bt
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cg == 0 {
		n = R
		goto f
	}
	if cg == 59 {
		n = R
		goto f
	}
	ch = 3
	S = g + ch
	if S&ch == 0 {
		goto bu
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ci == 0 {
		n = S
		goto f
	}
	if ci == 59 {
		n = S
		goto f
	}
	u = g + 4
	goto m
aa:
	aW = g
	goto t
bs:
	u = Q
	goto m
bt:
	u = R
	goto m
bu:
	u = S
	goto m
ac:
	if af != 0 {
		goto bv
	}
bw:
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(af+b))) = uint8(cT)
	goto ad
bv:
	base.MemoryCopy(m, b, g, af)
	goto bw
af:
	aY = o + 8
	goto ag
ah:
	base.MemoryCopy(m, int32(25709808), aY, al)
	goto ai
aj:
	aZ = ah + 8
	goto ak
al:
	base.MemoryCopy(m, cq, aZ, a0)
	goto am
an:
	a1 = ak + 8
	goto ao
ap:
	base.MemoryCopy(m, cs, a1, a2)
	goto aq
ar:
	a3 = aj + 8
	goto as
at:
	base.MemoryCopy(m, cu, a3, a4)
	goto au
av:
	a5 = ai + 8
	goto aw
ax:
	base.MemoryCopy(m, cw, a5, a6)
	goto ay
az:
	am = ag + 8
	goto aA
aB:
	base.MemoryCopy(m, cy, am, a7)
	goto aC
aD:
	cz = 2
	goto aE
aF:
	cA = 25709808
	goto aG
B:
	a8 = Fn27817(m, l0, l1)
	a = m.M
	if a8 == -1 {
		T = ba
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[140]))) = a8
	a9 = a8
	goto C
D:
	cB = a9 + 8
	goto E
}
