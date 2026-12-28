//go:build !arm64 && !amd64

package p87

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p86"
	"math"
	"unsafe"
)

func Fn460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, aq, b, ar, as, at, au, av, A, aw, ax, ay, az, aA, G, aB int32
	var H, I, aC, c, J, aD, s, aE, aF, K, aG, aH, aI, aJ, aK, aL int32
	var aM, B, L, aN, aO, t, aP, i, aQ, aR, aS, N, aT, u, aU, aV int32
	var aW, aX, aY, aZ, O, a0, j, k, a1, P, a2, a3, a4, Q, a5, R int32
	var S, a6, d, T, a7, v, a8, a9, U, ba, bb, bc, bd, w, be, bf int32
	var C, bg, bh, bi, bj, V, bk, l, n, bl, W, bm, bn, bo, X, bp int32
	var Y, Z, bq, e, aa, br, x, bs, bt, ab, bu, bv, bw, ac, bx, y int32
	var by, ad, bz, o, bA, D, f, E, F, ae, bB, bC, bD, p, bE, bF int32
	var bG, bH, af, bI, q, r, bJ, ag, bK, bL, bM, ah, bN, bO, bP, ai int32
	var bQ, bR, bS, bT, bU, bV, aj, bW, ak, al, bX, g, am, bY, z, bZ int32
	var b0, an, b1, b2, b3, b4, b5, b6, b7, ao, b8, ap, b9 int32
	_, _, _, _, _, _ = bb, bv, bL, bN, bQ, b4
	h = 0
	aq = m.G0
	b = aq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b))) = b - -64
	as = Fn9560(m, ar, 8495978, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au < 0 {
		goto n
	}
	A = Fn14229(m, 23329356)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = Fn14242(m, A, ax, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az <= 0 {
		goto o
	}
	aH = Fn16181(m, A, b+52)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aL = Fn16172(m, aJ, aK, b+48, b+44, b+40)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	L = Fn11253(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aO == 10 {
		goto p
	}
	i = B
q:
	Fn11797(m, i)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	N = i
r:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aT != 0 {
		goto s
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != 0 {
		goto u
	}
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ac == 0 {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	y = bx
x:
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if by == 0 {
		goto f
	}
	if y == 0 {
		goto f
	}
	ad = Fn11253(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	o = Fn14229(m, 23329356)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	if y <= 0 {
		goto g
	}
	D = 0
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = 0
	if f == E {
		p = E
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == 0 {
		p = E
		goto h
	}
	ae = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.B2i32(bB != 0) | base.B2i32(F < 3)
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+ae<<2)))
	p = bD
h:
	if p == 0 {
		goto g
	}
	bE = Fn16152(m, o, p)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto i
	}
	bG = Fn14237(m, o, 115, 0, b+20)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG <= 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	r = Fn9485(m, q&-8+24)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	ag = r + 16
	if q != 0 {
		goto z
	}
A:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ag))) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	bL = Fn11302(m, ad, D, b+24)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
i:
	ah = 0
	bN = Fn14237(m, o, 1, ah, ah)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn17028(m, p)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ai = D + 1
	if y != ai {
		D = ai
		goto y
	}
g:
	bQ = Fn14230(m, o)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn16448(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9579(m, bU, 8501414, 10, b+104)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	b4 = Fn14230(m, A)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn15598(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ao != 0 {
		goto B
	}
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		goto c
	}
	Fn16154(m, ap)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
c:
	m.G0 = b + 128
	return
a:
	return
n:
	Fn9533(m, 1, 8750312, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
o:
	G = Fn14949(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if H == 0 {
		goto C
	}
	c = H
D:
	J = G
E:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	s = base.I32_rem_s(aD+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s
	aE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aE == s {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c+s<<2))) = J
	K = Fn14949(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if K != 0 {
		J = K
		goto E
	}
	goto b
C:
	I = Fn9514(m, 1, 72)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	c = I
	goto D
F:
	aF = base.I32_rem_s(base.I32_extend8_s(s+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aF
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn16460(m, b2, 219)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
e:
	aj = Fn14949(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if ak == 0 {
		goto I
	}
	g = ak
J:
	am = aj
K:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+64))
	z = base.I32_rem_s(bY+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = z
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if bZ == z {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g+z<<2))) = am
	an = Fn14949(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if an != 0 {
		am = an
		goto K
	}
	goto b
N:
	aR = Fn9640(m, t, L)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == -1 {
		goto H
	}
	N = t + 8
	goto r
p:
	t = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aP != 0 {
		goto N
	}
	i = t + 8
	goto q
s:
	u = Fn14229(m, 23329356)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = Fn16152(m, u, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto d
	}
	aY = Fn14237(m, u, 115, 0, b+104)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY <= 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	k = Fn9485(m, j&-8+24)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	P = k + 16
	if j != 0 {
		goto O
	}
P:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+P))) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9579(m, a3, 8449862, 4, b+88)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
k:
	bb = Fn14230(m, u)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto t
d:
	Q = Fn14949(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if Q == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if R == 0 {
		goto Q
	}
	d = R
R:
	T = Q
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	v = base.I32_rem_s(a7+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = v
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if a8 == v {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d+v<<2))) = T
	U = Fn14949(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if U != 0 {
		T = U
		goto S
	}
	goto k
O:
	base.MemoryCopy(m, P, a0, j)
	goto P
Q:
	S = Fn9514(m, 1, 72)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	d = S
	goto R
T:
	a9 = base.I32_rem_s(base.I32_extend8_s(v+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a9
	goto U
u:
	w = Fn14229(m, 23329356)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = 0
	bg = Fn16150(m, w, bf, C, C, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto l
	}
	bi = Fn14237(m, w, 115, 0, b+104)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi <= 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	n = Fn9485(m, l&-8+24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	W = n + 16
	if l != 0 {
		goto V
	}
W:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(l+W))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9579(m, bn, 8406100, 4, b+72)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
m:
	bv = Fn14230(m, w)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto v
l:
	X = Fn14949(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if X == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if Y == 0 {
		goto X
	}
	e = Y
Y:
	aa = X
Z:
	br = *(*int32)(unsafe.Add(a, uint32(e)+64))
	x = base.I32_rem_s(br+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = x
	bs = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if bs == x {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(e+x<<2))) = aa
	ab = Fn14949(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if ab != 0 {
		aa = ab
		goto Z
	}
	goto m
V:
	base.MemoryCopy(m, W, bk, l)
	goto W
X:
	Z = Fn9514(m, 1, 72)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = Z
	e = Z
	goto Y
aa:
	bt = base.I32_rem_s(base.I32_extend8_s(x+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bt
	goto ab
w:
	y = -1
	goto x
z:
	base.MemoryCopy(m, ag, bI, q)
	goto A
I:
	al = Fn9514(m, 1, 72)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = al
	g = al
	goto J
L:
	b0 = base.I32_rem_s(base.I32_extend8_s(z+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = b0
	goto M
B:
	Fn17028(m, ao)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ak, b, d, C, l, t, D, al, am, an, ao, ap, E, u, F, G int32
	var aq, ar, as, H, g, v, I, n, at, J, K, e, h, au, L, av int32
	var aw, ax, ay, o, az, N, w, x, aA, aB, aC, aD, aE, aF, aG, O int32
	var aH, aI, aJ, aK, P, y, Q, R, aL, aM, aN, aO, aP, S, p, T int32
	var aQ, aR, aS, aT, U, V, aU, aV, aW, aX, z, aY, W, aZ, X, a0 int32
	var Y, A, a1, a2, a3, a4, Z, q, aa, r, a5, ab, ac, f, i, a6 int32
	var ad, a7, a8, a9, ba, s, bb, ae, B, bc, bd, be, af, ag, bf, bg int32
	var bh, ah, j, k, bi, ai, bj, bk, bl, bm, aj, c int32
	_, _, _, _, _, _, _, _ = aB, aI, aL, aN, a2, bc, bf, bk
	ak = m.G0
	b = ak - 48
	m.G0 = b
	d = l7 & 512
	C = l7 & 256
	if l3 != 0 {
		goto n
	}
	if C != 0 {
		goto o
	}
	if l5 <= 0 {
		goto e
	}
	q = l2
	aa = l5
p:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto q
	}
	ab = l1 + r
	ac = *(*int32)(unsafe.Add(a, uint32(q+4)))
	f = ac - r
	if 2 <= uint32(f) {
		goto r
	}
	if r == ac {
		goto s
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[1])))
	s = ba
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bb&64 != 0 {
		goto t
	}
	ae = 262
u:
	B = ae
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	bc = Fn11301(m, l0, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	if be == 0 {
		goto v
	}
	c = -1
c:
	m.G0 = b + 48
	return c
b:
	if l6 != 0 {
		goto w
	}
x:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	if bm != 0 {
		goto y
	}
	aj = 0
z:
	c = aj
	goto c
n:
	if C != 0 {
		goto A
	}
	if l5 <= 0 {
		goto h
	}
	g = l2
	v = l3
	I = l5
B:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == -1 {
		goto C
	}
	J = l1 + n
	K = *(*int32)(unsafe.Add(a, uint32(g+4)))
	e = K - n
	if 2 <= uint32(e) {
		goto D
	}
	if n == K {
		goto E
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ay = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[1])))
	o = ay
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if az&64 != 0 {
		goto F
	}
	N = 262
G:
	w = N
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if x == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA != -1 {
		goto H
	}
	aE = Fn11283(m, l0, x, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if aG == 0 {
		goto d
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
d:
	aI = Fn11301(m, l0, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	if aK == 0 {
		goto J
	}
	c = -1
	goto c
h:
	if d == 0 {
		goto b
	}
	if uint32(l4) <= uint32(l5) {
		goto b
	}
	y = l3 + l5<<2
	Q = l4 - l5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if R != 0 {
		goto L
	}
M:
	aN = Fn11301(m, l0, b+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	if aP == 0 {
		goto N
	}
	c = -1
	goto c
k:
	if d == 0 {
		goto b
	}
	if uint32(l4) <= uint32(l5) {
		goto b
	}
	u = l3 + l5<<2
	F = l4 - l5
O:
	G = -1
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn648(m, l0, 0, G, G, aq, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	if as != 0 {
		c = -1
		goto c
	}
	H = F - 1
	if H != 0 {
		u = u + 4
		F = H
		goto O
	}
	goto b
P:
	l = l2
	t = l3
	D = l5
Q:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(l+4)))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn648(m, l0, l1, al, am, an, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if ap != 0 {
		c = -1
		goto c
	}
	E = D - 1
	if E != 0 {
		l = l + 8
		t = t + 4
		D = E
		goto Q
	}
	goto k
A:
	if l5 <= 0 {
		goto k
	}
	goto P
a:
	return 0
C:
	if d != 0 {
		w = 1
		goto j
	}
	at = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	w = 6
	goto j
D:
	h = Fn9488(m, e, 1, 24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	L = h + 16
	if e != 0 {
		goto R
	}
S:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(e+L))) = uint8(av)
	o = h
	goto i
R:
	base.MemoryCopy(m, L, J, e)
	goto S
E:
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	o = aw
	goto i
F:
	N = 6
	goto G
H:
	aB = Fn11285(m, l0, x, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if aD != 0 {
		goto I
	}
	goto d
J:
	P = I - 1
	if P == 0 {
		goto h
	}
	g = g + 8
	v = v + 4
	I = P
	goto B
L:
	aL = Fn11283(m, l0, R, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto M
N:
	S = Q - 1
	if S == 0 {
		goto b
	}
	y = y + 4
	Q = S
	goto K
e:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	if uint32(l4) <= uint32(l5) {
		goto b
	}
	ag = l4 - l5
T:
	bf = Fn11301(m, l0, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	if bh != 0 {
		c = -1
		goto c
	}
	ah = ag - 1
	if ah != 0 {
		ag = ah
		goto T
	}
	goto b
l:
	if d == 0 {
		goto b
	}
	if uint32(l4) <= uint32(l5) {
		goto b
	}
	V = l4 - l5
U:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if aU == 0 {
		goto V
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if X&65280 == 0 {
		goto m
	}
	A = Y
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
m:
	a2 = Fn11301(m, l0, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a4 == 0 {
		goto X
	}
	c = -1
	goto c
Y:
	p = l2
	T = l5
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = *(*int32)(unsafe.Add(a, uint32(p+4)))
	Fn648(m, l0, l1, aQ, aR, 0, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	if aT != 0 {
		c = -1
		goto c
	}
	U = T - 1
	if U != 0 {
		p = p + 8
		T = U
		goto Z
	}
	goto l
o:
	if l5 <= 0 {
		goto l
	}
	goto Y
V:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if aV&1 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	z = Fn11258(m, b+32, b+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = 775
	*(*int32)(unsafe.Add(a, _consts[4])) = W
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	A = z
	goto W
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	aW = Fn11258(m, b+32, b+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	goto m
X:
	Z = V - 1
	if Z == 0 {
		goto b
	}
	V = Z
	goto U
q:
	if d != 0 {
		B = 1
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	B = 6
	goto g
r:
	i = Fn9488(m, f, 1, 24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ad = i + 16
	if f != 0 {
		goto ab
	}
ac:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ad))) = uint8(a7)
	s = i
	goto f
ab:
	base.MemoryCopy(m, ad, ab, f)
	goto ac
s:
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	s = a8
	goto f
t:
	ae = 6
	goto u
v:
	af = aa - 1
	if af == 0 {
		goto e
	}
	q = q + 8
	aa = af
	goto p
w:
	j = Fn27955(m, l6)
	a = m.M
	k = Fn9485(m, j&-8+24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ai = k + 16
	if j != 0 {
		goto ad
	}
ae:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ai))) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	bk = Fn11292(m, l0, 9085182, 4, b+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto x
ad:
	base.MemoryCopy(m, ai, l6, j)
	goto ae
y:
	aj = -1
	goto z
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, av, e, h, aw, F, ax, G, c, ay, H, az, I, aA, J, aB int32
	var K, aC, n, aD, L, aE, N, aF, o, v, aG, j, aH, O, aI, k int32
	var aJ, P, aK, aL, Q, aM, aN, aO, R, S, p, T, aP, aQ, aR, U int32
	var aS, aT, aU, V, aV, W, X, w, aW, f, i, aX, Y, aY, Z, b int32
	var aZ, a0, aa, a1, ab, a2, a3, ac, a4, ad, a5, a6, ae, a7, af, a8 int32
	var x, ag, a9, ba, ah, bb, bc, ai, bd, be, q, aj, bf, bg, ak, bh int32
	var bi, bj, bk, d, bl, bm, al, bn, bo, r, bp, l, bq, br, bs, s int32
	var bt, bu, bv, g, t, bw, bx, by, am, bz, an, bA, bB, bC, bD, ao int32
	var bE, bF, bG, ap, bH, bI, bJ, bK, bL, aq, bM, bN, y, z, bO, bP int32
	var bQ, ar, bR, bS, as, u, at, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var A, B, C, D, au, b2 int64
	_, _ = bi, bV
	E = 0
	av = m.G0
	e = av - 16
	m.G0 = e
	base.MemoryFill(m, l0, E, int32(168))
	if l0 == E {
		goto b
	}
	h = Fn3529(m, 12288)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h + 12288
	F = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+162)) = uint8(F)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+8)) = uint8(G)
	c = Fn3531(m, G, 60)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		v = 3
		goto f
	}
	H = Fn2942(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = Fn2960(m, H, 128, 72)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if I != 0 {
		o = I
		goto c
	}
	J = Fn2949(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	K = Fn2978(m, J, 4096)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if K != 0 {
		o = K
		goto c
	}
	n = Fn3529(m, 1024)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	if n == 0 {
		v = 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n + 1024
	L = Fn2942(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	N = Fn2943(m, L, 16, 8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if N != 0 {
		o = N
		goto c
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+50)) = A
	o = 0
c:
	v = o
f:
	if v != 0 {
		goto b
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+162)) = uint8(aG)
	j = Fn3529(m, 6656)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 17592186044416
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j + 6656
	O = Fn3529(m, 4096)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = O
	if O == 0 {
		goto b
	}
	k = Fn3531(m, 1, 24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = k
	if k != 0 {
		goto n
	}
	S = 3
o:
	if S != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 28
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
	T = Fn2942(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = T
	aQ = Fn2960(m, T, 128, 36)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto g
	}
	U = Fn2942(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	aT = Fn2960(m, U, 64, 40)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if V != 0 {
		goto p
	}
	X = 4
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = X
	w = l2 + 16
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto r
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = D
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+25)) = uint16(aY)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto h
	}
	b = Fn2942(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
		q = 5
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a0 == 0 {
		goto t
	}
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 == 0 {
		goto v
	}
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a6 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	q = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = q
	if q == 0 {
		goto h
	}
	if f == 0 {
		goto z
	}
A:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = Fn3006(m, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	u = 0
j:
	if u != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bT = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bT != 0 {
		goto B
	}
	Fn1200(m, 12, 8584380, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	return u
a:
	return 0
n:
	P = Fn2943(m, k, 64, 12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if P != 0 {
		goto C
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(aL)
	Q = Fn2949(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	aN = Fn2978(m, Q, 4096)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	R = aN
D:
	S = R
	goto o
C:
	R = P
	goto D
p:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(V)+24)))
	if uint32(aV) < 256 {
		goto E
	}
	W = 12
F:
	X = W
	goto q
E:
	W = 4
	goto F
r:
	i = Fn3531(m, 1, 28)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 3
		u = 0
		goto j
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = C
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = C
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+25)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = Y
	goto s
h:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch bk {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn2979(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 0 {
		goto I
	}
J:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn2961(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bp
	l = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if l == r {
		goto k
	}
	if l != 0 {
		goto K
	}
L:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if bq != 1 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn2979(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
k:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = s
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = s
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bv
G:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(t)+56)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = w + aW
	bw = Fn3070(m, l0, 20858564, g, g, g)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		y = g
		goto l
	}
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(by)
M:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = Fn3109(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if an == 0 {
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, l0, an, am)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if ao != 0 {
		goto m
	}
O:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+161)))
	if bF != 1 {
		goto P
	}
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(bG)
Q:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if bL != 0 {
		goto M
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aq
	if aq != 0 {
		y = g
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	y = bN
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 3
	z = y
R:
	if z|Z == 0 {
		goto S
	}
T:
	if f == 0 {
		goto U
	}
V:
	u = z
	goto j
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag != 0 {
		goto W
	}
X:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah != 0 {
		goto Y
	}
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai != 0 {
		goto aa
	}
ab:
	q = x
	goto i
t:
	aa = Fn2942(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = Fn2960(m, aa, 256, 52)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ab != 0 {
		x = ab
		goto e
	}
	goto u
v:
	ac = Fn2949(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = Fn2978(m, ac, 24576)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ad != 0 {
		x = ad
		goto e
	}
	goto w
x:
	ae = Fn2949(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = Fn2978(m, ae, 4096)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if af != 0 {
		x = af
		goto e
	}
	goto y
W:
	a9 = Fn2962(m, ag)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	goto X
Y:
	bb = Fn2980(m, ah, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	goto Z
aa:
	bd = Fn2980(m, ai, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	goto ab
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aj != 0 {
		goto ac
	}
	ak = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	goto A
ac:
	bf = Fn3532(m, aj)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ak = bf
	goto ad
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 9
	z = 0
	goto R
I:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	goto L
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, ao, bH)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto m
	}
	goto Q
N:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bC
	goto O
S:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = Fn3006(m, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	goto T
U:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar != 0 {
		goto ae
	}
	as = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as
	goto V
ae:
	bR = Fn3532(m, ar)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	as = bR
	goto af
B:
	bU = *(*int32)(unsafe.Add(a, uint32(at)))
	b2 = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_rotl(b2, int64(32))
	bV = Fn11843(m, e+12, 0, 9231582, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1200(m, 12, bX, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9438(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aZ, b, e, a0, a1, Y, a2, a3, a4, f, c, Z, a5, r, aa, a6 int32
	var ab, a7, ac, ad, ae, a8, a9, ba, af, ag, s, bb, ah, y, bc, ai int32
	var bd, be, i, bf, aj, bg, ak, al, am, an, bh, bi, bj, bk, bl, t int32
	var bm, z, bn, A, ao, ap, bo, bp, B, C, D, E, u, bq, br, d int32
	var bs, bt, bu, bv, bw, aq, bx, ar, F, as, j, at, v, by, bz, bA int32
	var bB, G, H, I, bC, k, bD, bE, bF, J, au, bG, K, av, bH, g int32
	var aw, bI, ax, bJ, bK, bL, ay, az, bM, L, aA, bN, bO, w, aB, bP int32
	var aC, aD, N, O, bQ, aE, aF, l, bR, P, Q, aG, bS, R, aH, bT int32
	var h, aI, bU, aJ, bV, bW, bX, aK, aL, bY, S, aM, bZ, b0, x, aN int32
	var b1, aO, aP, T, U, b2, aQ, aR, aS, b3, b4, b5, V, b6, b7, b8 int32
	var aT, aU, b9, ca, cb, cc, cd, aV, aW, n, o, ce, aX, cf, W, p int32
	var q, aY, cg, ch, ci, cj, X, ck int32
	var cl, cm, cn int64
	var co float64
	_, _ = b6, ch
	aZ = m.G0
	b = aZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	*(*uint8)(unsafe.Add(a, uint32(b)+115)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 115
	if l3&1 != 0 {
		goto r
	}
	Y = 25533608
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 116
	a3 = Fn9560(m, a1, 8993341, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto b
	}
	f = e - 16
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ac != 0 {
		goto v
	}
w:
	if r == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ag == 0 {
		goto j
	}
	s = ag
x:
	bb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bb == 1 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ah != 0 {
		s = ah
		goto x
	}
j:
	y = 0
z:
	if y != 0 {
		i = y
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	bd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	be = *(*int32)(unsafe.Add(a, uint32(c)+56))
	B = bd
	C = bc
	D = be
	E = ai
l:
	u = e - 28
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bq + 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = Fn13251(m, br, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bt - 1
	if E == 0 {
		goto m
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if bu&1 == 0 {
		goto m
	}
	Fn1357(m, b+96)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
m:
	if d == 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if l2 != 0 {
		goto B
	}
	if ar == 1 {
		goto n
	}
	p = 23159960
	q = 0
c:
	if l3&1 != 0 {
		goto C
	}
	aY = 25534000
D:
	cg = *(*int32)(unsafe.Add(a, uint32(aY)))
	ch = Fn9569(m, l1, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(cj-16)))
	*(*uint8)(unsafe.Add(a, uint32(X)+42)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = 9906512
d:
	Fn13165(m, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
r:
	Y = 25533656
	goto s
a:
	return
t:
	Z = 0
	Fn11869(m, Z, 8435372, Z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
u:
	if l3&1 != 0 {
		goto E
	}
	ab = 0
	Fn8924(m, ab, 2, 8599087, ab)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	aa = 0
	Fn11869(m, aa, 8599087, aa)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
k:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if bf != r {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	an = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if bh != an {
		B = al
		C = ak
		D = am
		E = an
		goto l
	}
	if l3&1 != 0 {
		goto G
	}
	t = b + 80
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(bm)
	z = Fn12478(m, i)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	if z != 0 {
		goto H
	}
I:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	cm = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
J:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cn
	B = al
	C = ak
	D = am
	E = 1
	goto l
v:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad-16)))
	if ae == 0 {
		goto K
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		i = af
		goto k
	}
	goto w
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	Fn11869(m, 0, 9034556, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
y:
	y = s
	goto z
F:
	aj = 0
	Fn11869(m, aj, 8464593, aj)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
G:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn1356(m, b+80, bj+8, i, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	cl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	goto J
H:
	A = z
	ao = -1
L:
	ap = ao + 1
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if bo != 0 {
		A = A + 4
		ao = ap
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ap
	goto I
A:
	if l3&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	if bw != 0 {
		goto b
	}
	aq = 0
	Fn11869(m, aq, 8666429, aq)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
h:
	p = W
	q = 1
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
N:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	n = Fn27955(m, aW)
	a = m.M
	o = Fn9485(m, n&-8+24)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	aX = o + 16
	if n != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(n+aX))) = uint8(cf)
	goto d
Q:
	co = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = co
	goto d
R:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd != 0 {
		goto S
	}
	aV = 2
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	goto d
n:
	F = 0
	as = 23159960
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j == F {
		p = as
		q = F
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if at == 0 {
		p = as
		q = F
		goto c
	}
	v = Fn11256(m, at)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	bz = Fn11263(m, v)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if bB <= 0 {
		W = v
		goto h
	}
	G = e - 40
	H = v
	I = 0
U:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = *(*int32)(unsafe.Add(a, uint32(bC+I<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bD == 18 {
		goto V
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+32))
	au = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if au != 0 {
		goto W
	}
X:
	K = *(*int32)(unsafe.Add(a, uint32(e-32)))
	if K == 0 {
		l = f
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if av == 0 {
		l = f
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)+16))
	g = bH
	aw = av << 4
Y:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if bI != 0 {
		goto Z
	}
aa:
	aE = 16
	aF = aw - aE
	if aF != 0 {
		g = g + aE
		aw = aF
		goto Y
	}
	l = f
e:
	Fn1506(m, k, b - -64, l)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
ab:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b6 = Fn11300(m, V, b - -64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b8 != 0 {
		goto o
	}
	aT = 1
	aU = I + aT
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU < b9 {
		H = V
		I = aU
		goto U
	}
	p = V
	q = aT
	goto c
B:
	switch ar - 1 {
	case 0:
		goto n
	case 1:
		goto R
	case 2:
		goto Q
	case 3:
		goto N
	default:
		goto M
	}
o:
	Fn11796(m, b+80)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn13165(m, d)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
ac:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if aG != 0 {
		goto ad
	}
ae:
	R = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if R == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aH == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)+16))
	h = bT
	aI = aH << 4
af:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if bU != 0 {
		goto ag
	}
ah:
	aQ = 16
	aR = aI - aQ
	if aR != 0 {
		h = h + aQ
		aI = aR
		goto af
	}
i:
	aS = G + 24
ai:
	Fn1506(m, P, b+48, aS)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1554(m, P, k, b - -64, b4-16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ab
V:
	if l3&1 == 0 {
		goto ac
	}
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	if bE != 0 {
		W = H
		goto h
	}
	Fn1200(m, 9, 9223554, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	W = H
	goto h
W:
	bG = *(*int32)(unsafe.Add(a, uint32(au)))
	if bG == J {
		l = f
		goto e
	}
	goto X
Z:
	ax = 0
	bJ = m.G0
	m.G0 = bJ - 32
	bK = m.G0
	if bK < ax {
		goto aj
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch bL - 7 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		N = ax
	}
p:
	O = N
am:
	bQ = m.G0
	m.G0 = bQ + 32
	if O != 0 {
		l = O
		goto e
	}
	goto aa
aj:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 0
	goto p
ak:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aA == 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+16))
	w = bO
	aB = aA
an:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if bP != 0 {
		goto ao
	}
ap:
	aD = aB - 1
	if aD != 0 {
		w = w + (bN<<1&8 ^ 24)
		aB = aD
		goto an
	}
	goto f
al:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(ay-12)))
	if az == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if bM != J {
		goto f
	}
	O = ay - 16
	goto am
ao:
	aC = Fn1646(m, w, J)
	a = m.M
	if aC != 0 {
		N = aC
		goto p
	}
	goto ap
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bS == Q {
		goto i
	}
	goto ae
ag:
	aJ = 0
	bV = m.G0
	m.G0 = bV - 32
	bW = m.G0
	if bW < aJ {
		goto aq
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch bX - 7 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		T = aJ
	}
q:
	U = T
at:
	b2 = m.G0
	m.G0 = b2 + 32
	if U != 0 {
		aS = U
		goto ai
	}
	goto ah
aq:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = 0
	goto q
ar:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aM == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	x = b0
	aN = aM
au:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if b1 != 0 {
		goto av
	}
aw:
	aP = aN - 1
	if aP != 0 {
		x = x + (bZ<<1&8 ^ 24)
		aN = aP
		goto au
	}
	goto g
as:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK-12)))
	if aL == 0 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bY != Q {
		goto g
	}
	U = aK - 16
	goto at
av:
	aO = Fn1646(m, x, Q)
	a = m.M
	if aO != 0 {
		T = aO
		goto q
	}
	goto aw
S:
	aV = 3
	goto T
O:
	base.MemoryCopy(m, aX, aW, n)
	goto P
C:
	aY = 25534048
	goto D
}
func Fn1898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, bh, l, R, bi, w, bj, x, h, bk, bl, y, bm, ah, bn, S int32
	var T, ai, aj, ak, z, al, A, am, bo, U, bp, V, an, bq, B, W int32
	var ao, ap, br, bs, bt, bu, aq, ar, C, D, bv, b, c, bw, bx, by int32
	var bz, X, bA, q, r, bB, bC, bD, as, s, at, E, F, n, bE, bF int32
	var bG, au, bH, bI, G, bJ, H, av, aw, e, ax, i, ay, Y, az, Z int32
	var aA, aB, aC, aD, bK, d, aE, bL, aF, aa, I, o, ab, p, J, bM int32
	var bN, bO, bP, bQ, bR, aG, bS, bT, bU, bV, bW, t, aH, bX, ac, aI int32
	var bY, ad, aJ, aK, aL, K, bZ, b0, u, aM, aN, aO, aP, L, aQ, N int32
	var aR, b1, aS, b2, v, aT, aU, aV, aW, O, aX, P, aY, b3, aZ, b4 int32
	var b5, a0, ae, a1, g, f, af, b6, j, b7, ag, b8, a2, a3, b9, a4 int32
	var a5, a6, ca, a7, a8, cb, a9, ba, cc, bb, bc, cd, bd, be, ce, cf int32
	var bf, k, cg, bg, ch, ci, cj, ck, cl int32
	Q = 0
	bh = m.G0
	l = bh - 16
	m.G0 = l
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R-4) <= 4294967292 {
		goto o
	}
	x = l0 + 48
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bk == 8 {
		goto p
	}
	U = h
q:
	if U != 0 {
		goto r
	}
	Fn9525(m, 9, 1, 0, 18, x)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	m.G0 = l + 16
	return
o:
	Fn9524(m, 1, 3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	w = 0
	Fn9525(m, 1, w, w, w, w)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		goto c
	}
a:
	return
s:
	if C == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X <= 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	q = 0
	r = b + 2064
v:
	if bA != 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r-2048)))
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r-1024)))
	if bC != 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if bD == 0 {
		s = q
		goto f
	}
e:
	as = q + 1
	if X != as {
		q = as
		r = r + 4
		goto v
	}
	s = X
f:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	at = s
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = Fn9497(m, 16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if n != 0 {
		goto y
	}
	aD = 0
z:
	d = aD
A:
	if d != 0 {
		goto B
	}
	Fn2103(m, 9326804, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
C:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.T0[ck].(func(*base.Module, int32))(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
r:
	bx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Fn9525(m, 3, 1, bx+16, 0, x)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto c
g:
	V = 1
	if R == V {
		C = V
		D = Q
		goto h
	}
	an = 0
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bq != 1 {
		goto D
	}
	B = an
E:
	if R != 3 {
		C = V
		D = B
		goto h
	}
	W = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao != 4 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = bu
	ar = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aq
	C = ar
	D = B
h:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	b = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	c = Fn1893(m, D)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	if h == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if y == h {
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bm&1 != 0 {
		goto H
	}
	ak = y
I:
	z = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(z == h)
	if z == h {
		A = al
		goto i
	}
	if z != 0 {
		ak = z
		goto I
	}
	A = al
i:
	am = A
J:
	if am != 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, _consts[9]))
	U = bo
	goto q
H:
	ah = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if ah == 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)+288))
	S = bn
	T = ah - 1
L:
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	aj = base.B2i32(ai == h)
	if ai == h {
		A = aj
		goto i
	}
	if T != 0 {
		S = S + 4
		T = T - 1
		goto L
	}
	A = aj
	goto i
K:
	am = 0
	goto J
D:
	B = l0 - -64
	goto E
F:
	ap = 1
	if ao == ap {
		aq = an
		ar = ap
		goto G
	}
	br = Fn9548(m, W, l+12, 3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		C = 0
		D = B
		goto h
	}
	Fn9525(m, 9, 3, 0, 1, W)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
t:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	at = bz
	goto x
u:
	s = 0
	goto f
w:
	if q&16777215 != 0 {
		goto e
	}
	s = q
	goto f
j:
	Fn9438(m, n)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = 0
	goto A
y:
	bF = Fn2084(m, 4, E)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto j
	}
	au = E << 2
	bH = Fn2084(m, au, F)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto j
	}
	G = Fn9497(m, F*au)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	if G == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	H = E * F
	if H <= 0 {
		goto k
	}
	av = H & 7
	aw = 0
	if 8 <= uint32(H) {
		goto M
	}
	az = aw
N:
	Z = G + az<<2
	aA = av
O:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	aC = aA - aB
	if aC != 0 {
		Z = Z + 4
		aA = aC
		goto O
	}
k:
	aD = n
	goto z
M:
	e = G
	ax = aw
P:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e+28))) = i
	*(*int32)(unsafe.Add(a, uint32(e+24))) = i
	*(*int32)(unsafe.Add(a, uint32(e+20))) = i
	*(*int32)(unsafe.Add(a, uint32(e+16))) = i
	*(*int32)(unsafe.Add(a, uint32(e+12))) = i
	ay = 8
	*(*int32)(unsafe.Add(a, uint32(e+ay))) = i
	*(*int32)(unsafe.Add(a, uint32(e+4))) = i
	Y = ax + ay
	if H&2147483640 != Y {
		e = e + 32
		ax = Y
		goto P
	}
	if av == 0 {
		goto k
	}
	az = Y
	goto N
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aE {
		goto Q
	}
R:
	K = 0
	Fn2097(m, K, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn2097(m, 0, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u == 0 {
		goto l
	}
	aM = -7
	aN = 1
	aO = K
S:
	aP = aN + 1
	L = aM + 7
	aQ = int32(127)<<(uint(L)%32)&u + aO
	if aQ != u {
		aM = L
		aN = aP
		aO = aQ
		goto S
	}
	if L == 0 {
		goto l
	}
	N = L
	aR = aP
T:
	Fn2097(m, int32(127)<<(uint(N)%32)&u>>(uint(N)%32)|128, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aS = aR - 1
	if 2 < uint32(aS) {
		N = N - 7
		aR = aS
		goto T
	}
l:
	Fn2097(m, u&127, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto m
	}
	aT = -7
	aU = 1
	aV = 0
U:
	aW = aU + 1
	O = aT + 7
	aX = int32(127)<<(uint(O)%32)&v + aV
	if aX != v {
		aT = O
		aU = aW
		aV = aX
		goto U
	}
	if O == 0 {
		goto m
	}
	P = O
	aY = aW
V:
	Fn2097(m, int32(127)<<(uint(P)%32)&v>>(uint(P)%32)|128, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aZ = aY - 1
	if 2 < uint32(aZ) {
		P = P - 7
		aY = aZ
		goto V
	}
m:
	Fn2097(m, v&127, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < b5 {
		goto W
	}
X:
	Fn2141(m, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto C
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = aE
	aa = bL
	I = Q
	o = Q
Y:
	if 0 < aa {
		goto Z
	}
	ad = aF
	aJ = aa
	aK = I
aa:
	aL = o + 1
	if aL < ad {
		aF = ad
		aa = aJ
		I = aK
		o = aL
		goto Y
	}
	goto R
Z:
	ab = I << 2
	p = 0
ab:
	J = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if o < bM {
		t = J
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if bN < o {
		t = J
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if p < bO {
		t = J
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if bP < p {
		t = J
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if bQ != 0 {
		goto ac
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+o<<2)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+p))))
	t = bW
d:
	aH = t
ad:
	if aH == at {
		goto ae
	}
af:
	ac = p + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac < aI {
		ab = ab + 4
		p = ac
		goto ab
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = bY
	aJ = aI
	aK = ac + I
	goto aa
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	aG = 2
	bS = *(*int32)(unsafe.Add(a, uint32(bR+o<<(uint(aG)%32))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+p<<(uint(aG)%32))))
	aH = bT
	goto ad
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bX+ab))) = 0
	goto af
W:
	a0 = K
	ae = K
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 <= 0 {
		goto n
	}
	g = a1
	f = 7
	af = 28
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = b6 + g*ae + af
	b7 = *(*int32)(unsafe.Add(a, uint32(j-28)))
	if b7 == 1 {
		goto ai
	}
	ag = 0
aj:
	if g <= f-6 {
		k = ag
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if b8 == 1 {
		goto ak
	}
	a2 = 0
al:
	a3 = a2 | ag
	if g <= f-5 {
		k = a3
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j-20)))
	if b9 == 1 {
		goto am
	}
	a4 = 0
an:
	a5 = a4 | a3
	if g <= f-4 {
		k = a5
		goto b
	}
	a6 = 16
	ca = *(*int32)(unsafe.Add(a, uint32(j-a6)))
	if ca == 1 {
		goto ao
	}
	a7 = 0
ap:
	a8 = a7 | a5
	if g <= f-3 {
		k = a8
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if cb == 1 {
		goto aq
	}
	a9 = 0
ar:
	ba = a9 | a8
	if g <= f-2 {
		k = ba
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if cc == 1 {
		goto as
	}
	bb = 0
at:
	bc = bb | ba
	if g <= f-1 {
		k = bc
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if cd == 1 {
		goto au
	}
	bd = 0
av:
	be = bd | bc
	if g <= f {
		k = be
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn2097(m, be|base.B2i32(ce == 1), c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f+1 < bf {
		g = bf
		f = f + 8
		af = af + 32
		goto ah
	}
n:
	bg = a0 + 1
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg < ch {
		a0 = bg
		ae = ae + 4
		goto ag
	}
	goto X
aw:
	Fn2097(m, k, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto n
b:
	goto aw
ai:
	ag = 128
	goto aj
ak:
	a2 = 64
	goto al
am:
	a4 = 32
	goto an
ao:
	a7 = a6
	goto ap
aq:
	a9 = 8
	goto ar
as:
	bb = 4
	goto at
au:
	bd = 2
	goto av
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, bu, au, S, bv, bw, av, bx, aw, r, by, bz, bA, bB, ax, bC int32
	var ay, d, s, az, aA, aB, T, e, U, V, t, u, v, w, W, X int32
	var Y, x, Z, aa, ab, y, aC, aD, aE, aF, ac, ad, ae, aG, z, af int32
	var ag, aH, j, ah, A, B, C, k, ai, f, g, bD, l, bE, D, aI int32
	var E, aJ, F, aK, G, aL, n, h, bF, aM, aN, aO, aP, aQ, aj, o int32
	var aR, aS, ak, aT, al, aU, aV, aW, b, H, I, J, K, aX, aY, aZ int32
	var a0, a1, a2, bG, L, p, am, i, a3, a4, a5, a6, N, O, P, a7 int32
	var Q, a8, a9, ba, bb, bH, c, bc, bd, an, ao, ap, aq, be, R, ar int32
	var bf, bg, bh, bi, bj, bk, bl, as, bm, bI, bn, bJ, bK, bo, bL, bM int32
	var bp, bN, bO, bP, bq, q, br, bQ, bR, bS, bs, bT, bU, bt int32
	_, _, _ = bD, bE, bF
	at = 0
	if l2 <= at {
		goto a
	}
	if l3 == -7 {
		goto i
	}
	au = l3
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if S == 0 {
		goto k
	}
	if l2 <= S {
		goto e
	}
	aw = S
l:
	r = aw << 1
	if r < l2 {
		aw = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))) = r
	by = Fn2084(m, 4, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	ax = Fn2140(m, bA, bB<<2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = ax
	if ax == 0 {
		goto a
	}
e:
	ay = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == ay {
		goto m
	}
	s = l2 - 1
	az = 3
	aA = s & az
	aB = l2 - 2
	if uint32(aB) < uint32(az) {
		goto n
	}
	T = d
	e = l1 + 36
	U = d
	V = at
o:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e-8)))
	v = *(*int32)(unsafe.Add(a, uint32(e-16)))
	w = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if U < w {
		goto p
	}
	W = U
q:
	if W < v {
		goto r
	}
	X = W
s:
	if X < u {
		goto t
	}
	Y = X
u:
	if Y < t {
		goto v
	}
	x = Y
w:
	if w < T {
		goto x
	}
	Z = T
y:
	if v < Z {
		goto z
	}
	aa = Z
A:
	if u < aa {
		goto B
	}
	ab = aa
C:
	if t < ab {
		goto D
	}
	y = ab
E:
	aC = V + 4
	if s&-4 != aC {
		T = y
		e = e + 32
		U = x
		V = aC
		goto o
	}
	if aA == 0 {
		j = y
		ah = x
		goto F
	}
	aD = y
	aE = V + 5
	aF = x
G:
	ac = aD
	ad = aE<<3 + l1 + 4
	ae = aF
	aG = aA
H:
	z = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae < z {
		goto I
	}
	af = ae
J:
	if z < ac {
		goto K
	}
	ag = ac
L:
	aH = aG - 1
	if aH != 0 {
		ac = ag
		ad = ad + 8
		ae = af
		aG = aH
		goto H
	}
	j = ag
	ah = af
F:
	if j != ah {
		aj = j
		o = ah
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB == 0 {
		goto M
	}
	B = A
	C = l1 + 16
	k = A
	ai = 0
N:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	g = *(*int32)(unsafe.Add(a, uint32(C-8)))
	bD = base.B2i32(g < k)
	if g < k {
		goto O
	}
	l = k
P:
	bE = base.B2i32(f < l)
	if f < l {
		goto Q
	}
	D = l
R:
	if B < g {
		goto S
	}
	aI = B
T:
	if g < k {
		goto U
	}
	E = aI
V:
	if E < f {
		goto W
	}
	aJ = E
X:
	if f < l {
		goto Y
	}
	F = aJ
Z:
	aK = ai + 2
	if s&-2 != aK {
		B = F
		C = C + 16
		k = D
		ai = aK
		goto N
	}
	if s&1 == 0 {
		aP = F
		aQ = D
		goto aa
	}
	G = F
	aL = ai + 3
	n = D
ab:
	h = *(*int32)(unsafe.Add(a, uint32(l1+aL<<3)))
	bF = base.B2i32(h < n)
	if h < n {
		goto ac
	}
	aM = n
ad:
	if G < h {
		goto ae
	}
	aN = G
af:
	if h < n {
		goto ag
	}
	aO = aN
ah:
	aP = aO
	aQ = aM
aa:
	Fn2119(m, l0, aQ, j, aP, j, l3)
	a = m.M
	return
a:
	return
i:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	au = bu
	goto j
k:
	bv = Fn2084(m, 4, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if bv != 0 {
		goto a
	}
	av = Fn9497(m, l2<<2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = av
	if av == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))) = l2
	goto e
b:
	return
f:
	aR = l1 + 4
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if aS < aj {
		goto ai
	}
	ak = aS
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if o < aT {
		goto ak
	}
	al = aT
al:
	if ak <= al {
		goto am
	}
an:
	if l3 != -7 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = l1 + l2<<3
	bN = *(*int32)(unsafe.Add(a, uint32(bp-8)))
	bO = *(*int32)(unsafe.Add(a, uint32(bp-4)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	Fn2120(m, l0, bL, bM, bN, bO, bP)
	a = m.M
	if l2 == 1 {
		goto a
	}
	bq = l2 - 1
	q = aR
ao:
	br = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(q-br)))
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	bS = *(*int32)(unsafe.Add(a, uint32(q+br)))
	bs = q + 8
	bT = *(*int32)(unsafe.Add(a, uint32(bs)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	Fn2120(m, l0, bQ, bR, bS, bT, bU)
	a = m.M
	bt = bq - 1
	if bt != 0 {
		bq = bt
		q = bs
		goto ao
	}
	goto a
m:
	aj = d
	o = d
	goto f
n:
	aD = d
	aE = ay
	aF = d
	goto G
p:
	W = w
	goto q
r:
	X = v
	goto s
t:
	Y = u
	goto u
v:
	x = t
	goto w
x:
	Z = w
	goto y
z:
	aa = v
	goto A
B:
	ab = u
	goto C
D:
	y = t
	goto E
I:
	af = z
	goto J
K:
	ag = z
	goto L
M:
	G = A
	aL = 1
	n = A
	goto ab
O:
	l = g
	goto P
Q:
	D = f
	goto R
S:
	aI = g
	goto T
U:
	E = B
	goto V
W:
	aJ = f
	goto X
Y:
	F = E
	goto Z
ac:
	aM = h
	goto ad
ae:
	aN = h
	goto af
ag:
	aO = G
	goto ah
ai:
	ak = aj
	goto aj
ak:
	al = o
	goto al
am:
	aU = 1
	aV = l1 + l2<<3
	aW = aV - 8
	b = ak
ap:
	H = *(*int32)(unsafe.Add(a, uint32(aV-4)))
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	if H < I {
		goto aq
	}
	if H <= I {
		L = 0
		goto c
	}
	J = H
	K = I
	aX = aW
	aY = l1
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if base.B2i32(K <= b)&base.B2i32(b < J) == 0 {
		goto as
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	a2 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_s((aZ-a1)*(b-K)), base.F32_convert_i32_s(J-K))), float64(0.5)), base.F64_convert_i32_s(a1)))
at:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(bG))) = a2
	L = 1
c:
	if l2 == aU {
		goto g
	}
	p = l1 + 12
	am = 1
	i = L
	a3 = l2 - aU
au:
	a4 = p - 4
	a5 = 8
	a6 = l1 + am<<3 - a5
	N = *(*int32)(unsafe.Add(a, uint32(p-a5)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if N < O {
		goto av
	}
	if N <= O {
		c = i
		goto d
	}
	P = N
	a7 = a6
	Q = O
	a8 = a4
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if b < Q {
		goto h
	}
	if P <= b {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a8)))
	bb = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_s((a9-ba)*(b-Q)), base.F32_convert_i32_s(P-Q))), float64(0.5)), base.F64_convert_i32_s(ba)))
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(bH+i<<2))) = bb
	c = i + 1
d:
	bc = 1
	bd = a3 - bc
	if bd != 0 {
		p = p + 8
		am = am + bc
		i = c
		a3 = bd
		goto au
	}
	if c < 2 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	ao = 1
	ap = 2
	aq = an
ay:
	be = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	R = aq
	ar = ap
az:
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	if bf <= be {
		goto aA
	}
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(R+bg))) = bf
	bh = 1
	bi = ar - bh
	if bh < bi {
		R = R - bg
		ar = bi
		goto az
	}
	bj = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(an+bj<<2))) = be
	bk = 1
	bl = ao + bk
	if bl != c {
		ao = bl
		ap = ap + bk
		aq = aq + 4
		goto ay
	}
	as = 4
	bm = 0
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	bn = bI + as
	bJ = *(*int32)(unsafe.Add(a, uint32(bn-4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bn)))
	Fn2119(m, l0, bJ, b, bK, b, au)
	a = m.M
	bo = bm + 2
	if bo < c-1 {
		as = as + 8
		bm = bo
		goto aC
	}
g:
	if b != al {
		b = b + 1
		goto ap
	}
	goto an
aq:
	J = I
	K = H
	aX = l1
	aY = aW
	goto ar
as:
	a0 = 0
	if b != o {
		L = a0
		goto c
	}
	if J == b {
		a2 = aZ
		goto at
	}
	L = a0
	goto c
av:
	P = O
	a7 = a4
	Q = N
	a8 = a6
	goto aw
h:
	if b != o {
		c = i
		goto d
	}
	if P != b {
		c = i
		goto d
	}
	bb = a9
	goto ax
aA:
	bj = ar - 1
	goto aB
}
func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aJ, bE, b, bF, bG, bH, bI, n, o, aK, aL, aM, aN, bJ, bK, w int32
	var P, Q, aj, aO, aP, x, R, S, ak, T, bL, f, y, U, bM, g int32
	var z, p, bN, A, bO, aQ, aR, V, W, aS, aT, bP, aU, bQ, al, X int32
	var bR, bS, aV, aW, aX, Y, Z, aY, aZ, bT, a0, bU, am, aa, bV, bW int32
	var a1, a2, a3, a4, an, d, a5, ao, a6, i, c, a7, B, bX, a8, bY int32
	var a9, ap, bZ, b0, b1, b2, b3, b4, C, b5, b6, b7, b8, b9, j, D int32
	var ba, ca, bb, aq, cb, cc, cd, ab, ce, cf, cg, ch, bc, ci, cj, q int32
	var ck, ac, cl, cm, cn, co, cp, cq, bd, cr, cs, ct, cu, cv, h, cw int32
	var cx, ar, as, at, au, av, be, cy, E, bf, k, r, ad, ae, F, cz int32
	var cA, cB, bg, cC, bh, cD, bi, cE, bj, aw, s, G, af, bk, ax, H int32
	var bl, ay, I, bm, bn, az, aA, aB, aC, bo, cF, J, bp, l, t, ag int32
	var ah, K, cG, cH, cI, bq, cJ, br, cK, bs, cL, bt, aD, u, L, ai int32
	var bu, aE, N, bv, aF, aG, O, aH, aI, cM, v, bw, bx, by, bz, bA int32
	var bB, cN, bC, bD, cO, e int32
	aJ = 0
	bE = m.G0
	b = bE - 1024
	m.G0 = b
	bF = Fn2084(m, 4, l8)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if bF != 0 {
		e = b
		goto a
	}
	bH = Fn2084(m, 4, l9)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH != 0 {
		e = b
		goto a
	}
	if l6 <= 0 {
		e = b
		goto a
	}
	if l7 <= 0 {
		e = b
		goto a
	}
	if l8 <= 0 {
		e = b
		goto a
	}
	if l9 <= 0 {
		e = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n <= l2 {
		e = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o <= l3 {
		e = b
		goto a
	}
	aK = l2 + l6
	if aK <= 0 {
		e = b
		goto a
	}
	aL = l3 + l7
	if aL <= 0 {
		e = b
		goto a
	}
	if 0 <= l2 {
		goto p
	}
	aM = 0
	aN = aM - l2*l8
	bJ = base.I32_div_s(aN, l6)
	bK = base.I32_div_u_s(aN, l6)
	w = aM
	P = bK + l4
	Q = l8 - bJ
	aj = aK
q:
	if 0 <= l3 {
		goto r
	}
	aO = 0
	aP = base.I32_div_s(aO-l3*l9, l7)
	x = aO
	R = l5 + aP
	S = l9 - aP
	ak = aL
s:
	T = w + aj
	if n < T {
		goto t
	}
	f = Q
	y = aj
u:
	U = x + ak
	if o < U {
		goto v
	}
	g = S
	z = ak
w:
	if y <= 0 {
		e = b
		goto a
	}
	if z <= 0 {
		e = b
		goto a
	}
	p = Fn9497(m, f<<2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	if p == 0 {
		e = b
		goto a
	}
	A = Fn9497(m, g<<2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if A == 0 {
		goto x
	}
	if f <= 0 {
		goto j
	}
	if f != 1 {
		goto y
	}
	X = aJ
z:
	bR = base.I32_div_u_s((X+1)*y, f)
	bS = base.I32_div_u_s(y*X, f)
	*(*int32)(unsafe.Add(a, uint32(p+X<<2))) = bR - bS
j:
	if 0 < g {
		goto A
	}
B:
	Fn9438(m, p)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	bC = A
	bD = b
C:
	Fn9438(m, bC)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	e = bD
a:
	m.G0 = e + 1024
	return
b:
	return
p:
	w = l2
	P = l4
	Q = l8
	aj = l6
	goto q
r:
	x = l3
	R = l5
	S = l9
	ak = l7
	goto s
t:
	bL = base.I32_div_s((T-n)*Q, l6)
	f = Q - bL
	y = n - w
	goto u
v:
	bM = base.I32_div_s((U-o)*S, l7)
	g = S - bM
	z = o - x
	goto w
x:
	bC = p
	bD = b
	goto C
y:
	if n < T {
		goto D
	}
	aQ = T
E:
	aR = 1
	V = 0
	W = p
	aS = aJ
F:
	aT = V + (aQ<<(uint(aR)%32) - w<<(uint(aR)%32))
	bP = base.I32_div_u_s(aT, f)
	aU = base.I32_div_u_s(V+y, f)
	*(*int32)(unsafe.Add(a, uint32(W+4))) = bP - aU
	bQ = base.I32_div_u_s(V, f)
	*(*int32)(unsafe.Add(a, uint32(W))) = aU - bQ
	al = aS + 2
	if f&2147483646 != al {
		V = aT
		W = W + 8
		aS = al
		goto F
	}
	if f&1 == 0 {
		goto j
	}
	X = al
	goto z
D:
	aQ = n
	goto E
A:
	aV = 0
	if g != 1 {
		goto G
	}
	aa = aV
H:
	bV = base.I32_div_u_s((aa+1)*z, g)
	bW = base.I32_div_u_s(aa*z, g)
	*(*int32)(unsafe.Add(a, uint32(A+aa<<2))) = bV - bW
I:
	base.MemoryFill(m, b, int32(255), int32(1024))
	a1 = l1 + 2064
	a2 = l1 + 1040
	a3 = l1 + 16
	a4 = l1 + 6200
	an = x
	d = R
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(A+(d-R)<<2)))
	if 0 < a5 {
		goto K
	}
	bA = an
L:
	bB = d + 1
	if bB < R+g {
		an = bA
		d = bB
		goto J
	}
	goto B
G:
	if o < U {
		goto M
	}
	aW = U
N:
	aX = 1
	Y = 0
	Z = A
	aY = aV
O:
	aZ = Y + (aW<<(uint(aX)%32) - x<<(uint(aX)%32))
	bT = base.I32_div_u_s(aZ, g)
	a0 = base.I32_div_u_s(Y+z, g)
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = bT - a0
	bU = base.I32_div_u_s(Y, g)
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0 - bU
	am = aY + 2
	if g&2147483646 != am {
		Y = aZ
		Z = Z + 8
		aY = am
		goto O
	}
	if g&1 == 0 {
		goto I
	}
	aa = am
	goto H
M:
	aW = o
	goto N
K:
	ao = an
	a6 = 0
P:
	if 0 < f {
		goto Q
	}
R:
	bx = 1
	by = ao + bx
	bz = a6 + bx
	if bz < a5 {
		ao = by
		a6 = bz
		goto P
	}
	bA = by
	goto L
Q:
	i = w
	c = P
S:
	a7 = p + (c-P)<<2
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	if B == 0 {
		v = i
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if bX != 0 {
		goto T
	}
	ac = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[11])))
	if d < cl {
		h = ac
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[12])))
	if cm < d {
		h = ac
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[13])))
	if c < cn {
		h = ac
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14])))
	if co < c {
		h = ac
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10])))
	if cp != 0 {
		goto U
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+d<<2)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+c))))
	h = cv
d:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[19])))
	if h == cw {
		goto V
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10])))
	if cx != 0 {
		goto W
	}
	I = h << 2
	bm = b + I
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn != -1 {
		O = bn
		goto e
	}
	if l0 != l1 {
		goto X
	}
	aG = h
Y:
	*(*int32)(unsafe.Add(a, uint32(bm))) = aG
	O = aG
e:
	if B <= 0 {
		v = i
		goto c
	}
	aH = 0
Z:
	Fn2115(m, l0, i+aH, ao, O)
	a = m.M
	aI = aH + 1
	cM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if aI < cM {
		aH = aI
		goto Z
	}
	v = i + aI
c:
	bw = c + 1
	if bw < P+f {
		i = v
		c = bw
		goto S
	}
	goto R
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[11])))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10])))
	if bY == 0 {
		goto aa
	}
	ab = 0
	if d < a8 {
		q = ab
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[12])))
	if ce < d {
		q = ab
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[13])))
	if c < cf {
		q = ab
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14])))
	if cg < c {
		q = ab
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15])))
	bc = 2
	ci = *(*int32)(unsafe.Add(a, uint32(ch+d<<(uint(bc)%32))))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+c<<(uint(bc)%32))))
	q = cj
f:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[19])))
	if ck != q {
		O = q
		goto e
	}
	v = i + B
	goto c
aa:
	a9 = 0
	if d < a8 {
		goto ab
	}
	ap = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[12])))
	if bZ < d {
		j = ap
		D = a9
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[13])))
	if c < b0 {
		C = 0
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14])))
	if b1 < c {
		C = 0
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+d<<2)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+c))))
	C = b4
k:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[13])))
	if c < b5 {
		j = ap
		D = C
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14])))
	if b6 < c {
		j = ap
		D = C
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+d<<2)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+c))))
	j = b9
	D = C
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[19])))
	if j != ba {
		goto ac
	}
	bb = 2130706432
ad:
	if D != ba {
		goto ae
	}
	v = i + B
	goto c
ab:
	j = 0
	D = a9
	goto g
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(a4+j<<2)))
	bb = ca << 24
	goto ad
ae:
	aq = j << 2
	cb = *(*int32)(unsafe.Add(a, uint32(a3+aq)))
	cc = *(*int32)(unsafe.Add(a, uint32(aq+a2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aq+a1)))
	O = cb<<16 + bb + cc<<8 + cd
	goto e
U:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15])))
	bd = 2
	cr = *(*int32)(unsafe.Add(a, uint32(cq+d<<(uint(bd)%32))))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+c<<(uint(bd)%32))))
	h = cs
	goto d
V:
	v = i + B
	goto c
W:
	ar = 255
	as = int32(uint32(h)>>16) & ar
	at = int32(uint32(h)>>8) & ar
	au = h & ar
	av = int32(uint32(h)>>24) & 127
	be = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if cy == be {
		goto af
	}
	ay = at<<8 + as<<16 + au + av<<24
l:
	O = ay
	goto e
af:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < E {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 1
	ax = E
ai:
	H = l0 + ax<<2
	*(*int32)(unsafe.Add(a, uint32(H+1040))) = at
	*(*int32)(unsafe.Add(a, uint32(H+16))) = as
	*(*int32)(unsafe.Add(a, uint32(H+2064))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20]))) = av
	*(*int32)(unsafe.Add(a, uint32(H+3088))) = 0
	ay = ax
	goto l
m:
	ay = bl
	goto l
ag:
	bf = -1
	k = l0 + 6200
	r = be
	ad = bf
	ae = bf
	F = 260100
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(k-3112)))
	if cz != 0 {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if r == cA {
		s = ad
		G = ae
		af = F
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k-5160)))
	bg = cB - at
	cC = *(*int32)(unsafe.Add(a, uint32(k-6184)))
	bh = cC - as
	cD = *(*int32)(unsafe.Add(a, uint32(k-4136)))
	bi = cD - au
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = cE - av
	aw = bg*bg + bh*bh + bi*bi + bj*bj
	if F <= aw {
		s = ad
		G = ae
		af = F
		goto h
	}
	if aw != 0 {
		s = ad
		G = r
		af = aw
		goto h
	}
	bl = r
	goto m
al:
	if s != -1 {
		ax = s
		goto ai
	}
	if E == 256 {
		bl = G
		goto m
	}
	goto ah
h:
	bk = r + 1
	if E != bk {
		k = k + 4
		r = bk
		ad = s
		ae = G
		F = af
		goto aj
	}
	goto al
ak:
	s = r
	G = ae
	af = F
	goto h
X:
	az = *(*int32)(unsafe.Add(a, uint32(I+a3)))
	aA = *(*int32)(unsafe.Add(a, uint32(I+a2)))
	aB = *(*int32)(unsafe.Add(a, uint32(I+a1)))
	aC = *(*int32)(unsafe.Add(a, uint32(I+a4)))
	bo = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if cF == bo {
		goto am
	}
	aF = aA<<8 + az<<16 + aB + aC<<24
n:
	aG = aF
	goto Y
am:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < J {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J + 1
	aE = J
ap:
	N = l0 + aE<<2
	*(*int32)(unsafe.Add(a, uint32(N+1040))) = aA
	*(*int32)(unsafe.Add(a, uint32(N+16))) = az
	*(*int32)(unsafe.Add(a, uint32(N+2064))) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20]))) = aC
	*(*int32)(unsafe.Add(a, uint32(N+3088))) = 0
	aF = aE
	goto n
o:
	aF = bv
	goto n
an:
	bp = -1
	l = l0 + 6200
	t = bo
	ag = bp
	ah = bp
	K = 260100
aq:
	cG = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if cG != 0 {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if t == cH {
		u = ag
		L = ah
		ai = K
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	bq = cI - aA
	cJ = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	br = cJ - az
	cK = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	bs = cK - aB
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	bt = cL - aC
	aD = bq*bq + br*br + bs*bs + bt*bt
	if K <= aD {
		u = ag
		L = ah
		ai = K
		goto i
	}
	if aD != 0 {
		u = ag
		L = t
		ai = aD
		goto i
	}
	bv = t
	goto o
as:
	if u != -1 {
		aE = u
		goto ap
	}
	if J == 256 {
		bv = L
		goto o
	}
	goto ao
i:
	bu = t + 1
	if J != bu {
		l = l + 4
		t = bu
		ag = u
		ah = L
		K = ai
		goto aq
	}
	goto as
ar:
	u = t
	L = ah
	ai = K
	goto i
}
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a3, f, e, a4, F, P, Q, ah, R, x, y, S, a5, a6, ai int32
	var aj, ak, G, H, a7, a8, a9, al, ba, z, bb, am, bc, bd, an, ao int32
	var A, be, ap, bf, s, aq, ar, as, at, au, B, av, aw, ax, ay, C int32
	var I, az, bg, bh, bi, d, g, b, bj, bk, D, bl, bm, t, bn, aA int32
	var aB, aC, aD, bo, bp, J, bq, c, br, aE, i, T, bs, j, bt, bu int32
	var U, bv, k, V, aF, bw, K, bx, by, u, bz, bA, aG, bB, aH, aI int32
	var W, aJ, aK, bC, aL, l, X, bD, n, bE, bF, Y, bG, o, Z, aM int32
	var bH, L, bI, bJ, v, bK, bL, aN, bM, aO, aP, aa, aQ, aR, bN, bO int32
	var bP, aS, bQ, aT, p, ab, bR, q, bS, bT, ac, bU, r, ad, aU, bV int32
	var N, bW, bX, w, bY, bZ, aV, b0, aW, aX, ae, aY, aZ, b1, b2, b3 int32
	var af, a0, E, b4, b5, a1, b6, ag, b7, b8, b9, a2, ca, cb, cc, h int32
	var cd, ce, cf int64
	O = 0
	a3 = m.G0
	f = a3 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	e = Fn27955(m, l0)
	a = m.M
	if 156 < uint32(e) {
		h = O
		goto b
	}
	a4 = Fn27948(m, l1, 8774145)
	a = m.M
	if a4 == 0 {
		goto d
	}
	F = O
	P = 8689042
z:
	Q = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah == Q {
		G = P
		H = Q
		goto j
	}
	R = l0 + 1
	x = P
	y = ah
A:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if S == 0 {
		goto B
	}
	if y == S {
		goto m
	}
	a5 = Fn27806(m, y)
	a = m.M
	a6 = Fn27806(m, S)
	a = m.M
	if a5 == a6 {
		goto m
	}
	G = x
	H = y
j:
	a7 = Fn27806(m, H)
	a = m.M
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a9 = Fn27806(m, a8)
	a = m.M
	if a7-a9 != 0 {
		goto C
	}
	if F&131072 != 0 {
		goto n
	}
	ba = Fn27948(m, l1, 8846710)
	a = m.M
	if ba != 0 {
		goto D
	}
	z = Fn9485(m, e&248+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	am = z + 16
	if e != 0 {
		goto E
	}
F:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(am+e))) = uint8(bc)
	h = z
b:
	m.G0 = f + 16
	return h
o:
	g = 0
	b = 512
G:
	if g != 0 {
		goto H
	}
	J = Fn9485(m, b&-8+24)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	c = J
k:
	br = Fn27948(m, l1, 8453634)
	a = m.M
	if br == 0 {
		goto I
	}
	aK = b
J:
	bC = Fn27948(m, l1, 8846710)
	a = m.M
	if bC == 0 {
		goto K
	}
	aR = aK
L:
	bN = Fn27948(m, l1, 8672761)
	a = m.M
	if bN == 0 {
		goto M
	}
	aS = aR
N:
	bQ = Fn27948(m, l1, 8470609)
	a = m.M
	if bQ == 0 {
		goto O
	}
	aZ = aS
P:
	b1 = Fn27948(m, l1, 8774145)
	a = m.M
	if b1 == 0 {
		goto Q
	}
	af = aZ
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < a0 {
		goto S
	}
	E = af
T:
	if b < E {
		g = c
		b = E
		goto G
	}
	if E != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if b4&64 != 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto p
	}
	Fn9438(m, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
p:
	ag = 0
	if d == ag {
		h = ag
		goto b
	}
	Fn9438(m, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	h = ag
	goto b
d:
	bh = Fn9494(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = bh
	goto o
n:
	if l3 == 0 {
		goto d
	}
	bd = Fn27948(m, l1, 8846710)
	a = m.M
	if uint32(e) < 2 {
		goto e
	}
	if bd != 0 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch an - 73 {
	case 0, 15:
		goto q
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	default:
	}
	switch an - 105 {
	case 0, 15:
		goto q
	default:
	}
e:
	if l0 == 0 {
		goto c
	}
	s = Fn27955(m, l0)
	a = m.M
	if s == 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(aq != 95)&base.B2i32(aq != 45) != 0 {
		goto r
	}
	if uint32(s) < 3 {
		goto r
	}
	ar = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if as == 45 {
		C = ar
		goto f
	}
	if as != 95 {
		goto s
	}
	C = ar
f:
	I = C
V:
	if I == 0 {
		goto W
	}
	if I <= 0 {
		goto d
	}
	az = Fn9495(m, l0, I-1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if az != 0 {
		d = az
		goto o
	}
	goto d
X:
	G = aj
	H = Q
	goto j
B:
	G = x
	H = y
	goto j
m:
	ai = 1
	aj = x + ai
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ak != 0 {
		R = R + ai
		x = aj
		y = ak
		goto A
	}
	goto X
C:
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	if al != 0 {
		F = F + 4
		P = al
		goto z
	}
	goto n
D:
	h = 0
	goto b
a:
	return 0
E:
	base.MemoryCopy(m, am, l0, e)
	goto F
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if base.B2i32(ao != 95)&base.B2i32(ao != 45) != 0 {
		goto e
	}
	A = Fn9485(m, e&248+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	ap = A + 16
	if e != 0 {
		goto Y
	}
Z:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+e))) = uint8(bf)
	h = A
	goto b
Y:
	base.MemoryCopy(m, ap, l0, e)
	goto Z
c:
	C = -1
	goto f
s:
	at = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if au == 45 {
		C = at
		goto f
	}
	if au == 95 {
		C = at
		goto f
	}
	if s == 2 {
		goto c
	}
	B = 2
aa:
	av = l0 + B
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if base.B2i32(aw != 95)&base.B2i32(aw != 45) != 0 {
		goto l
	}
	if uint32(s) <= uint32(B+2) {
		goto l
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av+2))))
	if base.B2i32(ax != 95)&base.B2i32(ax != 45) != 0 {
		goto l
	}
	I = B + 1
	goto V
r:
	if s == 1 {
		goto c
	}
	goto s
l:
	ay = B + 1
	if s != ay {
		B = ay
		goto aa
	}
	goto c
W:
	h = 0
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	if d != 0 {
		goto ab
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	h = c
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if b8&64 != 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto u
	}
	Fn9438(m, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
u:
	if d == 0 {
		goto ad
	}
	Fn9438(m, d)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	h = 0
	goto b
H:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bj&64 != 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if bk != 1 {
		goto v
	}
	D = Fn9490(m, g, 1, b, 24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bm & -513
	c = D
	goto k
v:
	t = Fn9485(m, b&-8+24)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(b) < uint32(aA) {
		goto ae
	}
	aB = aA
af:
	aC = aB + 1
	if aC != 0 {
		goto ag
	}
ah:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bo&64 != 0 {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bp - 1
	c = t
	goto k
ae:
	aB = b
	goto af
ag:
	aD = 16
	base.MemoryCopy(m, t+aD, g+aD, aC)
	goto ah
ai:
	c = t
	goto k
I:
	aE = c + 16
	i = f + 12
	T = 0
	bs = m.G0
	j = bs - 48
	m.G0 = j
	if d == T {
		goto aj
	}
	U = d
ak:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if bv <= 0 {
		goto al
	}
	aJ = T
am:
	m.G0 = j + 48
	aK = aJ
	goto J
aj:
	bt = Fn25518(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	U = bt
	goto ak
al:
	k = j + 16
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aE
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23948636
	if V < b {
		goto an
	}
	aF = V
ao:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = U
	bw = Fn27955(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bw
	cd = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cd
	K = 0
	Fn26430(m, j+8, K, k, K, K, K, i)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < by {
		W = T
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if bz != 0 {
		goto ap
	}
	if i == 0 {
		goto g
	}
	if u < 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < bA {
		goto g
	}
	if u < b {
		goto aq
	}
	if b == u {
		goto ar
	}
	aH = 15
as:
	aI = aH
at:
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
g:
	W = u
w:
	aJ = W
	goto am
an:
	aF = b
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(i))) = 15
	W = u
	goto w
aq:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+u))) = uint8(aG)
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if bB == -124 {
		aI = aG
		goto at
	}
	goto g
ar:
	aH = -124
	goto as
K:
	aL = c + 16
	l = f + 12
	X = 0
	bD = m.G0
	n = bD - 48
	m.G0 = n
	if d == X {
		goto au
	}
	Y = d
av:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if bG <= 0 {
		goto aw
	}
	aQ = X
ax:
	m.G0 = n + 48
	aR = aQ
	goto L
au:
	bE = Fn25518(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Y = bE
	goto av
aw:
	o = n + 16
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aL
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(o))) = 23948636
	if Z < b {
		goto ay
	}
	aM = Z
az:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = Y
	bH = Fn27955(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bH
	ce = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ce
	L = 0
	Fn26430(m, n+8, o, L, L, L, L, l)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < bJ {
		aa = X
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if bK != 0 {
		goto aA
	}
	if l == 0 {
		goto h
	}
	if v < 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < bL {
		goto h
	}
	if v < b {
		goto aB
	}
	if b == v {
		goto aC
	}
	aO = 15
aD:
	aP = aO
aE:
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
h:
	aa = v
x:
	aQ = aa
	goto ax
ay:
	aM = b
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l))) = 15
	aa = v
	goto x
aB:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+v))) = uint8(aN)
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if bM == -124 {
		aP = aN
		goto aE
	}
	goto h
aC:
	aO = -124
	goto aD
M:
	bO = Fn26439(m, d, c+16, b, f+12)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aS = bO
	goto N
O:
	aT = c + 16
	p = f + 12
	ab = 0
	bR = m.G0
	q = bR - 48
	m.G0 = q
	if d == ab {
		goto aF
	}
	ac = d
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if bU <= 0 {
		goto aH
	}
	aY = ab
aI:
	m.G0 = q + 48
	aZ = aY
	goto P
aF:
	bS = Fn25518(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ac = bS
	goto aG
aH:
	r = q + 16
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aT
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(r))) = 23948636
	if ad < b {
		goto aJ
	}
	aU = ad
aK:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = ac
	bV = Fn27955(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = bV
	cf = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cf
	N = 0
	Fn26430(m, q+8, N, N, N, r, N, p)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < bX {
		ae = ab
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if bY != 0 {
		goto aL
	}
	if p == 0 {
		goto i
	}
	if w < 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < bZ {
		goto i
	}
	if w < b {
		goto aM
	}
	if b == w {
		goto aN
	}
	aW = 15
aO:
	aX = aW
aP:
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
i:
	ae = w
y:
	aY = ae
	goto aI
aJ:
	aU = b
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(p))) = 15
	ae = w
	goto y
aM:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+w))) = uint8(aV)
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b0 == -124 {
		aX = aV
		goto aP
	}
	goto i
aN:
	aW = -124
	goto aO
Q:
	b2 = Fn26444(m, d, c+16, b, f+12)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	af = b2
	goto R
S:
	if a0 != 15 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	E = af + 1
	goto T
ad:
	h = 0
	goto b
ab:
	Fn9438(m, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, ai, I, b, J, K, L, o, aj, N, f, p, O, ak, c, g int32
	var j, k, P, al, Q, am, an, R, q, S, ao, r, ap, aq, ar, s int32
	var as, T, at, au, h, av, aw, ax, ay, U, az, aA, V, aB, t, aC int32
	var aD, aE, aF, aG, aH, u, aI, W, aJ, aK, X, aL, v, Y, Z, e int32
	var w, l, n, aa, x, y, ab, aM, ac, ad, ae, aN, af, aO, aP, i int32
	var d, aQ, z, ag, aR, A, aS, aT, aU, B, C, aV, D, aW, ah, aX int32
	var E, F, aY, aZ, G int32
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(H) < uint32(l2) {
		goto o
	}
p:
	return 0
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = H
q:
	b = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch J {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(N) < uint32(f+2) {
		i = f
		goto c
	}
	if b == 8722 {
		goto u
	}
	p = b
v:
	O = p - 65377
	if uint32(O) <= 62 {
		goto w
	}
	c = p
x:
	g = 0
	if 65510 < uint32(c) {
		d = g
		goto a
	}
	if 13262 <= uint32(c) {
		goto y
	}
	if uint32(c-167) < 939 {
		goto z
	}
	if uint32(c) < 8208 {
		d = g
		goto a
	}
	j = 25422064
	k = -16416
e:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(k+(j+c<<1)))))
	if P == 65535 {
		d = g
		goto a
	}
	if J == 2 {
		x = f
		y = P
		goto h
	}
	if uint32(N) < uint32(f+3) {
		i = f
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = al + f
	am = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(am)
	an = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = R + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	S = -3
	if c == 8254 {
		B = c
		C = S
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(R+5) <= uint32(ao) {
		goto A
	}
	E = S
	F = q
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + F
	return 15
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = aZ + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if uint32(G) < uint32(l2) {
		I = G
		goto q
	}
	goto p
B:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 2118789147
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY + 4
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aV) < uint32(D+4) {
		E = C
		F = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = aW + D
	if B != 165 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1548363803
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX + 4
	goto b
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = d + aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag == 0 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aR) < uint32(A+z) {
		goto D
	}
	if A != 0 {
		goto E
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT + aU
	goto b
c:
	E = 0
	F = i
	goto i
h:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + ab
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 94
	ad = base.I32_div_u_s(y&65535, ac)
	ae = 33
	aN = ad + ae
	*(*uint8)(unsafe.Add(a, uint32(aM+x))) = uint8(aN)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + ab
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = y - ad*ac + ae
	*(*uint8)(unsafe.Add(a, uint32(af+aO))) = uint8(aP)
	goto b
A:
	if c == 8722 {
		goto G
	}
	v = c
H:
	Y = v - 65377
	if 62 < uint32(Y) {
		e = v
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[24])))
	if uint32(Z) <= 65510 {
		e = Z
		goto j
	}
	d = -3
	goto a
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aH) < uint32(u+4) {
		i = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = aI + u
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(aJ)
	aK = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(aK)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X + 4
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(X+aL+3))) = uint8(b)
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = 126
	*(*uint8)(unsafe.Add(a, uint32(aF+o))) = uint8(aG)
	goto b
K:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = 92
	*(*uint8)(unsafe.Add(a, uint32(aD+t))) = uint8(aE)
	goto b
M:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 92 {
		goto k
	}
	if b == 126 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == h {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aw+h))) = uint8(b)
	goto b
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ar) < uint32(s+4) {
		i = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = as + s
	if b == 165 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 2118789147
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au + 4
	goto b
P:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aq+r))) = uint8(b)
	goto b
m:
	if uint32(b) < 128 {
		goto P
	}
	if b == 165 {
		goto l
	}
	if b == 8254 {
		goto l
	}
	goto d
n:
	d = 0
	goto a
r:
	if 27 < uint32(b) {
		goto m
	}
	if int32(1)<<(uint(b)%32)&134266880 == 0 {
		goto m
	}
	goto n
s:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto R
	}
	L = 0
S:
	if L != 0 {
		goto n
	}
	if uint32(b) < 128 {
		goto M
	}
	if b == 165 {
		goto K
	}
	if b != 8254 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != aj {
		goto J
	}
	return 15
t:
	if uint32(b) < 128 {
		goto I
	}
	K = 0
	if b == 165 {
		B = b
		C = K
		goto f
	}
	if b != 8254 {
		goto d
	}
	B = b
	C = K
	goto f
R:
	L = base.B2i32(uint32(b) <= 27)
	goto S
u:
	p = 65293
	goto v
w:
	ak = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[24])))
	c = ak
	goto x
y:
	if uint32(c) < 19968 {
		d = g
		goto a
	}
	if uint32(c) < 40865 {
		goto T
	}
	if uint32(c) < 63785 {
		d = g
		goto a
	}
	if c == 65510 {
		d = g
		goto a
	}
	j = 25473984
	k = -127570
	goto e
T:
	j = 25432176
	k = -39936
	goto e
z:
	j = 25420176
	k = -334
	goto e
Q:
	return 15
O:
	*(*int32)(unsafe.Add(a, uint32(T))) = 1548363803
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at + 4
	goto b
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ax) < uint32(h+4) {
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = ay + h
	az = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aA)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + 4
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(V+aB+3))) = uint8(b)
	goto b
N:
	return 15
L:
	return 15
j:
	if uint32(e) <= 13261 {
		goto U
	}
	w = -3
	if uint32(e) < 19968 {
		d = w
		goto a
	}
	if uint32(e) < 40865 {
		goto V
	}
	if uint32(e) < 63785 {
		d = w
		goto a
	}
	if e == 65510 {
		d = w
		goto a
	}
	l = 25473984
	n = -127570
g:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(n+(l+e<<1)))))
	if aa != 65535 {
		x = q
		y = aa
		goto h
	}
	d = -3
	goto a
G:
	v = 65293
	goto H
U:
	if uint32(e-167) < 939 {
		goto W
	}
	if uint32(e) <= 8207 {
		goto X
	}
	l = 25422064
	n = -16416
	goto g
W:
	l = 25420176
	n = -334
	goto g
X:
	d = -3
	goto a
V:
	l = 25432176
	n = -39936
	goto g
C:
	return 1
D:
	return 15
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aS+z, ag, A)
	goto F
}
func Fn3549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, aj, ak, C, al, am, D, c, E, f, l, F, an, G, H, ao int32
	var ap, aq, s, g, ar, t, I, n, as, J, K, h, at, L, au, N int32
	var av, aw, o, p, u, O, b, ax, ay, az, P, aA, aB, Q, d, R int32
	var aC, aD, S, T, aE, v, w, U, V, W, x, y, X, q, aF, Y int32
	var Z, i, aG, aa, aH, ab, aI, aJ, e, z, aK, ac, aL, aM, aN, A int32
	var ad, r, aO, ae, af, j, aP, ag, aQ, ah, aR, aS, k, aT, B int32
	if 1114110 < uint32(l1) {
		c = 21196560
		goto a
	}
	if uint32(l1) <= 210041 {
		goto i
	}
	if uint32(l1) < 917505 {
		goto c
	}
	if uint32(l1) <= 983040 {
		goto j
	}
	if uint32(l1) < 1048573 {
		goto c
	}
	D = 21196784
	if uint32(l1) < 1048577 {
		c = D
		goto a
	}
	if uint32(l1) < 1114109 {
		goto c
	}
	if l1 != 1114110 {
		c = D
		goto a
	}
c:
	c = 21196560
a:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	f = E << 3
	if E == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))))
	if l == 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
	if uint32(l4) < uint32(F&127) {
		goto e
	}
	if l4 == 0 {
		goto k
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	s = aq<<2 + 21838240
	g = l
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(ar) <= uint32(t+g<<3) {
		goto l
	}
	o = t
m:
	if o == 0 {
		goto n
	}
	if g == 0 {
		B = o
		goto h
	}
	p = o
	u = s
	O = g
o:
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1114110 < uint32(b) {
		d = 21196560
		goto b
	}
	if uint32(b) <= 210041 {
		goto p
	}
	if uint32(b) < 917505 {
		goto d
	}
	if uint32(b) <= 983040 {
		goto q
	}
	if uint32(b) < 1048573 {
		goto d
	}
	Q = 21196784
	if uint32(b) < 1048577 {
		d = Q
		goto b
	}
	if uint32(b) < 1114109 {
		goto d
	}
	if b != 1114110 {
		d = Q
		goto b
	}
d:
	d = 21196560
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	R = 4
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC<<3)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(p+R))) = uint8(aD)
	S = p + 8
	T = O - 1
	if T != 0 {
		p = S
		u = u + R
		O = T
		goto o
	}
	B = S
h:
	return B
i:
	if uint32(l1) <= 83526 {
		goto r
	}
	if uint32(l1) < 90368 {
		goto c
	}
	if uint32(l1) <= 101874 {
		goto s
	}
	if uint32(l1) < 110576 {
		goto c
	}
	C = 2
	al = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(C)%32))+uint32(_consts[33])))
	c = al<<(uint(C)%32) + 21196560
	goto a
r:
	if uint32(l1) <= 57344 {
		goto t
	}
	if uint32(l1) < 63743 {
		goto c
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[28]))))
	c = aj<<2 + 21196560
	goto a
t:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[27]))))
	c = ai<<2 + 21196560
	goto a
s:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[34]))))
	c = ak<<2 + 21196560
	goto a
j:
	if uint32(l1) <= 917999 {
		goto u
	}
	if l1 != 983040 {
		goto c
	}
	c = 21196784
	goto a
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[35]))))
	c = am<<2 + 21196560
	goto a
e:
	if uint32(l1-44032) <= 11171 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aN) <= uint32(A+8) {
		goto w
	}
	k = A
x:
	if k == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(aT)
	B = k + 8
	goto h
k:
	if !(base.I32_extend8_s(F) < 0) {
		ap = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
		s = ap<<2 + 21838240
		g = l
		goto g
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	G = 2
	H = an<<(uint(G)%32) + l<<(uint(G)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	s = H + 21838244
	g = ao
	goto g
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = 3
	K = g + (as-n)>>(uint(J)%32) + 1024
	h = Fn3530(m, n, K<<(uint(J)%32))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	if h == 0 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h + K<<3
	*(*int32)(unsafe.Add(a, uint32(l2))) = t - n + h
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = aw
	goto m
f:
	return 0
z:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	return L
A:
	if I != 0 {
		goto C
	}
	N = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + N<<3
	goto B
C:
	N = (I - n) >> 3
	goto D
n:
	return 0
p:
	if uint32(b) <= 83526 {
		goto E
	}
	if uint32(b) < 90368 {
		goto d
	}
	if uint32(b) <= 101874 {
		goto F
	}
	if uint32(b) < 110576 {
		goto d
	}
	P = 2
	aA = *(*int32)(unsafe.Add(a, uint32(b<<(uint(P)%32))+uint32(_consts[33])))
	d = aA<<(uint(P)%32) + 21196560
	goto b
E:
	if uint32(b) <= 57344 {
		goto G
	}
	if uint32(b) < 63743 {
		goto d
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[28]))))
	d = ay<<2 + 21196560
	goto b
G:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[27]))))
	d = ax<<2 + 21196560
	goto b
F:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[34]))))
	d = az<<2 + 21196560
	goto b
q:
	if uint32(b) <= 917999 {
		goto H
	}
	if b != 983040 {
		goto d
	}
	d = 21196784
	goto b
H:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[35]))))
	d = aB<<2 + 21196560
	goto b
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = l1 + 21504
	U = 65535
	V = 28
	W = base.I32_div_u_s(w&U, V)
	x = w - W*V
	if x&U != 0 {
		goto I
	}
	y = 2
J:
	if uint32(aE) <= uint32(v+y<<3) {
		goto K
	}
	e = v
L:
	if e == 0 {
		goto M
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(z)
	aK = base.I32_rem_u_s(W, int32(21))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK + 4449
	ac = 65535
	aL = base.I32_div_u_s(w&ac, int32(588))
	*(*int32)(unsafe.Add(a, uint32(e))) = aL | 4352
	if x&ac == z {
		goto N
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = (x + 4519) & 65535
	return e + 24
I:
	y = 3
	goto J
K:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = 3
	Z = (aF-q)>>(uint(Y)%32) + y + 1024
	i = Fn3530(m, q, Z<<(uint(Y)%32))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto f
	}
	if i == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aH != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i + Z<<3
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + (v - q)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = aJ
	goto L
O:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	return aa
P:
	if X != 0 {
		goto R
	}
	ab = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + ab<<3
	goto Q
R:
	ab = (X - q) >> 3
	goto S
M:
	return 0
N:
	return e + 16
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = 3
	af = (aO-r)>>(uint(ae)%32) + 1025
	j = Fn3530(m, r, af<<(uint(ae)%32))
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	if j == 0 {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j + af<<3
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + (A - r)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = aS
	goto x
T:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	return ag
U:
	if ad != 0 {
		goto W
	}
	ah = 0
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + ah<<3
	goto V
W:
	ah = (ad - r) >> 3
	goto X
y:
	return 0
}
func Fn3572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, bc, L, bd, ae, N, af, ag, O, P, Q, ah, R, B, d int32
	var n, o, be, bf, C, ai, S, aj, p, bg, ak, T, al, q, bh, am int32
	var U, an, r, bi, ao, V, ap, s, t, D, E, h, k, u, aq, ar int32
	var as, W, at, X, bj, F, l, v, bk, Y, au, w, i, Z, av, aw int32
	var ax, bl, ay, bm, aa, ab, az, x, bn, bo, aA, aB, aC, G, y, z int32
	var aD, aE, bp, aF, bq, aG, aH, H, br, aI, A, bs, ac, aJ, aK, ad int32
	var aL, aM, aN, I, J, aO, aP, e, f, j, aQ, aR, aS, bt, bu, aT int32
	var aU, bv, bw, aV, aW, bx, by, aX, aY, bz, bA, aZ, a0, bB, bC, a1 int32
	var a2, bD, bE, a3, a4, bF, bG, g, bH, a5, a6, bI, a7, bJ, a8, a9 int32
	var K, bK, c int32
	var ba int64
	bb = m.G0
	b = bb - 16
	m.G0 = b
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l3))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if uint32(l1) < uint32(l2) {
		goto n
	}
	aO = l3
o:
	if aO-l3 != 16 {
		goto p
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5 != 0 {
		a9 = a5
		goto j
	}
	a6 = Fn3531(m, 1, 16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = Fn2985(m, a6)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	if a7 != 0 {
		c = a7
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a8 != 0 {
		a9 = a8
		goto j
	}
	c = 2
	goto a
p:
	g = 14
	goto b
k:
	f = 0
	j = int32(uint32(aP-e) >> 1)
	aQ = j & 65535
	if aQ == f {
		c = f
		goto a
	}
	aR = 1
	aS = e + aQ<<(uint(aR)%32) - 2
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+14)))
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(bu)
	*(*uint16)(unsafe.Add(a, uint32(l3)+14)) = uint16(bt)
	aT = (j - aR) & 65535
	if aT == 0 {
		c = f
		goto a
	}
	aU = e + aT<<1 - 2
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+12)))
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(bw)
	*(*uint16)(unsafe.Add(a, uint32(l3)+12)) = uint16(bv)
	aV = (j + 65534) & 65535
	if aV == 0 {
		c = f
		goto a
	}
	aW = e + aV<<1 - 2
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+10)))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(by)
	*(*uint16)(unsafe.Add(a, uint32(l3)+10)) = uint16(bx)
	aX = (j + 65533) & 65535
	if aX == 0 {
		c = f
		goto a
	}
	aY = e + aX<<1 - 2
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(bA)
	*(*uint16)(unsafe.Add(a, uint32(l3)+8)) = uint16(bz)
	aZ = (j + 65532) & 65535
	if aZ == 0 {
		c = f
		goto a
	}
	a0 = e + aZ<<1 - 2
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+6)))
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(bC)
	*(*uint16)(unsafe.Add(a, uint32(l3)+6)) = uint16(bB)
	a1 = (j + 65531) & 65535
	if a1 == 0 {
		c = f
		goto a
	}
	a2 = e + a1<<1 - 2
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(bE)
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(bD)
	a3 = (j + 65530) & 65535
	if a3 == 0 {
		c = f
		goto a
	}
	a4 = e + a3<<1 - 2
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+2)))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(bG)
	*(*uint16)(unsafe.Add(a, uint32(l3)+2)) = uint16(bF)
	c = f
	goto a
n:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc != 58 {
		goto q
	}
	L = l1 + 1
	if uint32(l2) <= uint32(L) {
		goto r
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bd == 58 {
		goto s
	}
	ae = L
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	g = 10
	goto b
q:
	O = l1
	P = 0
	Q = 0
u:
	if uint32(l2) <= uint32(O) {
		goto v
	}
	ah = O
	R = Q
	B = P
w:
	if R == 16 {
		goto x
	}
	d = ah
	n = R
y:
	o = l3 + n
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if be == 58 {
		goto z
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[37]))))
	if C == 255 {
		goto A
	}
	S = 0
	aj = 1
	p = d + aj
	if uint32(l2) <= uint32(p) {
		s = p
		t = C
		D = S
		E = aj
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[37]))))
	if ak == 255 {
		goto B
	}
	T = C<<4 | ak
	al = 2
	q = d + al
	if uint32(l2) <= uint32(q) {
		s = q
		t = T
		D = S
		E = al
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[37]))))
	if am == 255 {
		goto C
	}
	U = T<<4 | am
	an = 3
	r = d + an
	if uint32(l2) <= uint32(r) {
		s = r
		t = U
		D = S
		E = an
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[37]))))
	if ao == 255 {
		goto D
	}
	V = 4
	ap = d + V
	s = ap
	t = U<<(uint(V)%32) | ao
	D = base.B2i32(uint32(ap) < uint32(l2))
	E = V
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if D == 0 {
		goto E
	}
	h = s
	k = E
	u = t
e:
	aq = 13
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ar != 58 {
		goto F
	}
	ac = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	if uint32(l2) <= uint32(ac) {
		g = aq
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(u)
	aJ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + aJ
	aK = n + aJ
	if aK != 16 {
		d = ac
		n = aK
		goto y
	}
	g = 11
	goto b
s:
	N = 2
	af = l3 + N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	ag = l1 + N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	O = ag
	P = af
	Q = N
	goto u
r:
	ae = l1
	goto t
h:
	if J != 0 {
		aP = I
		e = J
		goto k
	}
	aO = I
	goto o
v:
	I = l3 + Q
	J = P
	goto h
G:
	aN = o + 2
	aP = aN
	e = aN
	goto k
x:
	g = 11
	goto b
H:
	ad = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	aL = n + 2
	aM = aL + l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	if uint32(ad) < uint32(l2) {
		ah = ad
		R = aL
		B = aM
		goto w
	}
	goto G
E:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(t)
	I = o + 2
	J = B
	goto h
z:
	if B == 0 {
		goto H
	}
	g = 12
	goto b
A:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = d
	k = ai
	u = ai
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	h = p
	k = 1
	u = C
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = q
	k = 2
	u = T
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	h = r
	k = 3
	u = U
	goto e
F:
	if ar != 46 {
		g = aq
		goto b
	}
	if k == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h - k
	if 12 < uint32(n) {
		goto J
	}
	as = b + 12
	W = 18
	at = b + 8
	X = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(l2) <= uint32(X) {
		y = X
		z = W
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	F = bj
	l = X
	v = 0
K:
	if v != 0 {
		goto L
	}
	au = l
M:
	w = 65535
	i = au
N:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((Z-58)&255) <= 245 {
		goto O
	}
	aw = 65535
	ax = w & aw
	if ax != aw {
		goto P
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[38]))))
	aa = bm
Q:
	ab = i + 1
	if uint32(ab) < uint32(l2) {
		w = aa
		i = ab
		goto N
	}
	az = aa
	x = ab
R:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	bo = bn<<8 + az
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bo)
	if v&-3 == 1 {
		goto S
	}
	aA = 0
T:
	aB = F + aA
	aC = v + 1
	if uint32(x) < uint32(l2) {
		F = aB
		l = x
		v = aC
		goto K
	}
	if aC != 4 {
		y = x
		z = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = x
	*(*int32)(unsafe.Add(a, uint32(as))) = aB
	A = 0
i:
	if A != 0 {
		c = A
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = bs
	J = B
	goto h
I:
	g = 16
	goto b
J:
	g = 15
	goto b
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD != 0 {
		aH = aD
		goto l
	}
	aE = Fn3531(m, 1, 16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = Fn2985(m, aE)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if aF != 0 {
		aI = aF
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aG != 0 {
		aH = aG
		goto l
	}
	A = 2
	goto i
f:
	y = G
	z = 16
	goto d
L:
	if 3 < uint32(v) {
		G = l
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bk != 46 {
		G = l
		goto f
	}
	Y = l + 1
	if uint32(l2) <= uint32(Y) {
		y = Y
		z = W
		goto d
	}
	au = Y
	goto M
O:
	av = 65535
	if w&av != av {
		az = w
		x = i
		goto R
	}
	G = i
	goto f
P:
	if ax == 0 {
		G = i
		goto f
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[38]))))
	ay = base.I32_extend16_s(bl + w*10)
	if ay <= 255 {
		aa = ay
		goto Q
	}
	y = i
	z = 17
	goto d
S:
	aA = 2
	goto T
m:
	A = aI
	goto i
l:
	H = Fn2946(m, aH)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if H == 0 {
		A = 2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = y
	aI = 12
	goto m
c:
	return 0
j:
	K = Fn2946(m, a9)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	if K != 0 {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
		*(*int32)(unsafe.Add(a, uint32(K))) = bH
		c = 12
		goto a
	}
	c = 2
	goto a
}
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, q, V, W, X, Y, Z, aa, C, bq, br, ab, ac, D, E int32
	var F, ad, b, c, e, d, ae, bs, r, h, bt, G, s, t, af, ag int32
	var ah, ai, aj, ak, H, bu, bv, al, am, bw, I, u, v, an, ao, ap int32
	var aq, ar, as, J, bx, by, at, au, av, bz, aw, ax, ay, az, aA, aB int32
	var K, bA, bB, aC, aD, w, aE, bC, bD, L, aF, i, bE, N, aG, aH int32
	var aI, aJ, aK, aL, O, bF, bG, aM, aN, x, aO, bH, bI, aP, y, aQ int32
	var aR, bJ, bK, bL, P, aS, aT, aU, aV, aW, aX, Q, bM, bN, aY, aZ int32
	var R, a0, a1, z, a2, bO, bP, bQ, a3, a4, a5, a6, a7, a8, S, bR int32
	var bS, a9, ba, A, bb, bT, bU, T, bc, bV, bd, be, j, k, bf, l int32
	var n, bW, bg, bh, bi, bj, bk, bl, bm, U, bX, bY, bn, bo, B, bp int32
	var bZ, b0, f, g int32
	o = l1 << 1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(o) {
		goto i
	}
	D = q
	E = p
j:
	if l1 != 0 {
		goto k
	}
	l = D
	n = E
l:
	if l3 == 0 {
		f = l
		g = n
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW == 0 {
		f = l
		g = n
		goto a
	}
	if uint32(n-l) <= 2 {
		goto m
	}
	B = l
	bp = n
n:
	bZ = 66
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(bZ)
	b0 = 10267
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(b0)
	f = B + 3
	g = bp
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return
i:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	W = 1
	X = p - V - 16
	Y = int32(uint32(X) >> (uint(W) % 32))
	if uint32(o) < uint32(Y) {
		goto o
	}
	Z = o
p:
	aa = Z + X
	C = Fn9502(m, V, W, aa, 17)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if C == 0 {
		f = q
		g = p
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = C
	ab = 16
	ac = C + ab
	D = ac + (q - br) - ab
	E = ac + aa
	goto j
o:
	Z = Y
	goto p
b:
	return
k:
	F = l0
	ad = l1
	b = D
	c = E
	e = o + 2
q:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(d) <= 1119 {
		goto r
	}
	if uint32(d+-8192) <= 4351 {
		r = d<<1 + 22071008
		goto e
	}
	if uint32(d-19968) <= 20991 {
		r = d<<1 + 22056160
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(d) < uint32(ae) {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(bs) <= uint32(d) {
		goto f
	}
	r = (d-ae)<<1 + 22138080
e:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if h != 0 {
		goto s
	}
f:
	if d <= 65292 {
		goto t
	}
	switch d - 65504 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	if d == 65293 {
		goto x
	}
	if d == 65340 {
		i = 8512
		goto c
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3932(m, d, 2741, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	G = e - 4
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(G) <= uint32(s-t) {
		j = t
		k = s
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ag = 1
	ah = s - af - 16
	ai = int32(uint32(ah) >> (uint(ag) % 32))
	if uint32(G) < uint32(ai) {
		goto z
	}
	aj = G
A:
	ak = aj + ah
	H = Fn9502(m, af, ag, ak, 17)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if H == 0 {
		f = t
		g = s
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = H
	al = 16
	am = H + al
	j = am + (t - bv) - al
	k = am + ak
d:
	bf = ad - 1
	if bf != 0 {
		F = F + 4
		ad = bf
		b = j
		c = k
		e = e - 2
		goto q
	}
	l = j
	n = k
	goto l
g:
	j = bd + 1
	k = be
	goto d
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bQ != 1 {
		goto C
	}
	T = b
	bc = c
D:
	bV = 92
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bV)
	bd = T
	be = bc
	goto g
E:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bL != 4 {
		goto F
	}
	z = b
	a2 = c
G:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bO)
	bP = h & 127
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(bP)
	j = z + 2
	k = a2
	goto d
c:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE != 3 {
		goto H
	}
	y = b
	aQ = c
I:
	aR = 127
	bJ = i & aR
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(bJ)
	bK = int32(uint32(i)>>8) & aR
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bK)
	j = y + 2
	k = aQ
	goto d
J:
	if 32895 < uint32(h) {
		goto E
	}
	i = h
	goto c
h:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz != 0 {
		goto K
	}
	L = b
	aF = c
L:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(av)
	bd = L
	be = aF
	goto g
s:
	if uint32(h) <= 32896 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3932(m, d, 2741, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	I = e - 4
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(I) <= uint32(u-v) {
		j = v
		k = u
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ao = 1
	ap = u - an - 16
	aq = int32(uint32(ap) >> (uint(ao) % 32))
	if uint32(I) < uint32(aq) {
		goto O
	}
	ar = I
P:
	as = ar + ap
	J = Fn9502(m, an, ao, as, 17)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if J == 0 {
		f = v
		g = u
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	at = 16
	au = J + at
	j = au + (v - by) - at
	k = au + as
	goto d
r:
	r = d<<1 + 22085152
	goto e
w:
	i = 8780
	goto c
v:
	i = 8562
	goto c
u:
	i = 8561
	goto c
x:
	i = 8541
	goto c
t:
	if d == 0 {
		goto Q
	}
	if d == 165 {
		goto B
	}
	if d != 8741 {
		goto y
	}
	i = 8514
	goto c
Q:
	av = 0
	goto h
z:
	aj = ai
	goto A
R:
	if 127 < uint32(h) {
		goto J
	}
	av = h
	goto h
M:
	if 8352 < uint32((h-128)&65535) {
		goto R
	}
	goto N
O:
	ar = aq
	goto P
K:
	if uint32(c-b) < uint32(e) {
		goto S
	}
	w = b
	aE = c
T:
	bC = 66
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(bC)
	bD = 10267
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	L = w + 3
	aF = aE
	goto L
S:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ax = 1
	ay = c - aw - 16
	az = int32(uint32(ay) >> (uint(ax) % 32))
	if uint32(e) < uint32(az) {
		goto U
	}
	aA = e
V:
	aB = aA + ay
	K = Fn9502(m, aw, ax, aB, 17)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if K == 0 {
		f = b
		g = c
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = K
	aC = 16
	aD = K + aC
	w = aD + (b - bB) - aC
	aE = aD + aB
	goto T
U:
	aA = az
	goto V
H:
	N = e + 1
	if uint32(c-b) < uint32(N) {
		goto W
	}
	x = b
	aO = c
X:
	bH = 66
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(bH)
	bI = 9243
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bI)
	aP = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aP
	y = x + aP
	aQ = aO
	goto I
W:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aH = 1
	aI = c - aG - 16
	aJ = int32(uint32(aI) >> (uint(aH) % 32))
	if uint32(N) < uint32(aJ) {
		goto Y
	}
	aK = N
Z:
	aL = aK + aI
	O = Fn9502(m, aG, aH, aL, 17)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if O == 0 {
		f = b
		g = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = O
	aM = 16
	aN = O + aM
	x = aN + (b - bG) - aM
	aO = aN + aL
	goto X
Y:
	aK = aJ
	goto Z
F:
	P = e + 2
	if uint32(c-b) < uint32(P) {
		goto aa
	}
	R = b
	a0 = c
ab:
	*(*int32)(unsafe.Add(a, uint32(R))) = 1143481371
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a1
	z = R + a1
	a2 = a0
	goto G
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aT = 1
	aU = c - aS - 16
	aV = int32(uint32(aU) >> (uint(aT) % 32))
	if uint32(P) < uint32(aV) {
		goto ac
	}
	aW = P
ad:
	aX = aW + aU
	Q = Fn9502(m, aS, aT, aX, 17)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if Q == 0 {
		f = b
		g = c
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Q
	aY = 16
	aZ = Q + aY
	R = aZ + (b - bN) - aY
	a0 = aZ + aX
	goto ab
ac:
	aW = aV
	goto ad
C:
	if uint32(c-b) < uint32(e) {
		goto ae
	}
	A = b
	bb = c
af:
	bT = 74
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(bT)
	bU = 10267
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	T = A + 3
	bc = bb
	goto D
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a4 = 1
	a5 = c - a3 - 16
	a6 = int32(uint32(a5) >> (uint(a4) % 32))
	if uint32(e) < uint32(a6) {
		goto ag
	}
	a7 = e
ah:
	a8 = a7 + a5
	S = Fn9502(m, a3, a4, a8, 17)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if S == 0 {
		f = b
		g = c
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	a9 = 16
	ba = S + a9
	A = ba + (b - bS) - a9
	bb = ba + a8
	goto af
ag:
	a7 = a6
	goto ah
m:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bh = 1
	bi = 3
	bj = n - bg - 16
	bk = int32(uint32(bj) >> (uint(bh) % 32))
	if uint32(bk) <= uint32(bi) {
		goto ai
	}
	bl = bk
aj:
	bm = bl + bj
	U = Fn9502(m, bg, bh, bm, 17)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if U == 0 {
		f = l
		g = n
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = U
	bn = 16
	bo = U + bn
	B = bo + (l - bY) - bn
	bp = bo + bm
	goto n
ai:
	bl = bi
	goto aj
}
func Fn3781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, P, ag, j, Q, R, c, k, l, q, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, f, r, s, S, t int32
	var T, u, v, ax, U, w, x, V, y, W, z, A, ay, X, B, C int32
	var Y, D, Z, E, F, G, H, az, aA, d, e, aa, g, I, i, J int32
	var n, o, aB, aC, ab, ac, K, L, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, h, N, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, O, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, ad, bn, bo, bp, bq, br, bs int32
	var bt, bu, b, p, bv int32
	ae = m.G0
	m.G0 = ae - 32
	af = m.G0
	if af < 0 {
		goto o
	}
	if uint32(l0) <= 1119 {
		j = l0<<1 + 22085152
		goto g
	}
	if uint32(l0+-8192) <= 4351 {
		j = l0<<1 + 22071008
		goto g
	}
	if uint32(l0-19968) <= 20991 {
		j = l0<<1 + 22056160
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[39]))
	if l0 < P {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[40]))
	if ag <= l0 {
		goto j
	}
	j = (l0-P)<<1 + 22138080
g:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if Q != 0 {
		c = Q
		goto c
	}
j:
	R = 0
	if l0 <= 65339 {
		goto p
	}
	switch l0 - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if l0 != 65340 {
		c = R
		goto c
	}
	c = 8512
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k&15 != 1 {
		goto t
	}
	l = k & -256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	if l0 == 8419 {
		goto u
	}
	if k&65280 != 0 {
		goto v
	}
w:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, q, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	f = 0
x:
	if base.B2i32(l0 != 35)&base.B2i32(9 < uint32(l0-48)) == 0 {
		goto y
	}
	switch l0 - 169 {
	case 0:
		d = 10204
		e = f
		goto e
	default:
	case 5:
		goto z
	}
	if uint32(l0-8194) <= 4759 {
		goto A
	}
	if uint32(l0-126980) <= 1724 {
		goto B
	}
	if 1565 < uint32(l0-1042477) {
		goto d
	}
	X = l0 - 983040
	B = 13
	C = 0
C:
	Y = B + C
	D = int32(uint32(Y) >> 1)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y&-2)+uint32(_consts[41]))))
	if X < Z {
		goto D
	}
	if uint32(X) <= uint32(Z) {
		goto E
	}
	E = B
	F = D + 1
F:
	if F <= E {
		B = E
		C = F
		goto C
	}
d:
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if H&255 != G {
		g = c
		I = G
		i = H
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if az == 0 {
		g = c
		I = G
		i = H
		goto h
	}
f:
	b = 0
b:
	p = b
i:
	bv = m.G0
	m.G0 = bv + 32
	return p
o:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c = 8780
	goto c
r:
	c = 8562
	goto c
q:
	c = 8561
	goto c
G:
	c = 8514
	goto c
H:
	c = 8559
	goto c
p:
	if l0 == 165 {
		goto H
	}
	if l0 == 8741 {
		goto G
	}
	if l0 != 65293 {
		c = R
		goto c
	}
	c = 8541
	goto c
h:
	J = 0
	if base.B2i32(I&base.B2i32(41376 < g) == J)&base.B2i32(J < g) == J {
		goto I
	}
	if 127 < uint32(g) {
		h = g
		goto k
	}
	K = g
l:
	if i&65280 != 0 {
		goto J
	}
K:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, K, aP)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto L
	}
	p = -1
	goto i
e:
	aa = base.I32_div_s(d, int32(94))
	g = aa<<8 + 8448 | (d + aa*-94 + 33) - 5632
	I = 0
	i = e
	goto h
E:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[42]))))
	d = aA
	e = f
	goto e
t:
	f = k
	goto x
u:
	switch q - 35 {
	case 0:
		d = 9660
		e = l
		goto e
	default:
	case 13:
		goto M
	}
	d = q + 10101
	e = l
	goto e
M:
	d = 10288
	e = l
	goto e
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, 27, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 40, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, 66, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto d
	}
	goto w
a:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = f | 1
	goto d
z:
	d = 10205
	e = f
	goto e
A:
	r = 111
	s = 0
N:
	S = r + s
	t = int32(uint32(S) >> 1)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S&-2)+uint32(_consts[43]))))
	if l0 < T {
		goto O
	}
	if uint32(l0) <= uint32(T) {
		goto P
	}
	u = r
	v = t + 1
Q:
	if v <= u {
		r = u
		s = v
		goto N
	}
	goto d
P:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[44]))))
	d = ax
	e = f
	goto e
O:
	u = t - 1
	v = s
	goto Q
B:
	U = l0 - 65536
	w = 507
	x = 0
R:
	V = w + x
	y = int32(uint32(V) >> 1)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V&-2)+uint32(_consts[45]))))
	if U < W {
		goto S
	}
	if uint32(U) <= uint32(W) {
		goto T
	}
	z = w
	A = y + 1
U:
	if A <= z {
		w = z
		x = A
		goto R
	}
	goto d
T:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[46]))))
	d = ay
	e = f
	goto e
S:
	z = y - 1
	A = x
	goto U
D:
	E = D - 1
	F = C
	goto F
k:
	if uint32(h-161) <= 62 {
		goto V
	}
	if 32382 < uint32(h) {
		goto f
	}
	if i&65280 != 512 {
		goto W
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	ad = -1
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, int32(uint32(h)>>8), bn)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp < 0 {
		b = ad
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, h&127, br)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt < 0 {
		b = ad
		goto b
	}
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto f
X:
	aT = Fn3927(m, l0, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 <= aT {
		goto f
	}
	p = -1
	goto i
I:
	n = 1
	o = 22138544
Y:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if l0 == aB {
		goto Z
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if l0 == aC {
		ac = n
		goto n
	}
	ab = n + 2
	if ab != 95 {
		n = ab
		o = o + 4
		goto Y
	}
	if l0 != 0 {
		goto X
	}
	K = 0
	goto l
n:
	if l0 != 0 {
		goto aa
	}
	K = 0
	goto l
Z:
	ac = n - 1
	goto n
aa:
	h = ac + 11553
	goto k
J:
	L = -1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, 27, aD)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		b = L
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, 40, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		b = L
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, 66, aL)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		b = L
		goto b
	}
	goto K
V:
	if i&65280 != 256 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 256
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, h&127, a7)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if 0 <= a9 {
		goto f
	}
	p = -1
	goto i
ab:
	N = -1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, 27, aV)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX < 0 {
		b = N
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, 40, aZ)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 0 {
		b = N
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, 73, a3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 < 0 {
		b = N
		goto b
	}
	goto ac
W:
	O = -1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, 27, bb)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd < 0 {
		b = O
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, 36, bf)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh < 0 {
		b = O
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, 66, bj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl < 0 {
		b = O
		goto b
	}
	goto m
	goto m
}
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, a7, d, ad, a8, a9, ba, bb, ae, af, ag, ah, ai, y, r, bc int32
	var bd, z, s, A, aj, be, bf, ak, bg, al, am, an, bh, bi, ao, t int32
	var ap, bj, aq, bk, bl, ar, bm, bn, as, h, bo, B, at, bp, bq, br int32
	var bs, au, u, C, bt, bu, bv, bw, bx, av, by, bz, bA, aw, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, D, bK, E, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, b, bW, bX, w, ax, bY, bZ, F, ay, b0, G int32
	var H, az, b1, b2, i, b3, j, aA, b4, aB, b5, b6, I, aC, b7, aD int32
	var J, e, b8, K, aE, b9, ca, cb, cc, aF, L, cd, k, ce, cf, aG int32
	var g, cg, aH, ch, x, ci, cj, N, ck, aI, O, P, Q, aJ, aK, aL int32
	var R, aM, S, T, aN, cl, U, aO, aP, aQ, cm, aR, aS, cn, V, co int32
	var cp, cq, l, cr, cs, aT, aU, aV, f, ct, n, cu, aW, W, cv, p int32
	var aX, cw, aY, cx, cy, X, aZ, cz, a0, Y, c, cA, Z, a1, cB, cC int32
	var cD, cE, a2, cF, a3, aa, a4, cG, o, a5, v, cH, cI, cJ, a6, cK int32
	var cL, cM, cN, cO, cP, cQ, q, cR, ab int32
	var cS, cT int64
	var cU, cV float64
	ac = 0
	a7 = m.G0
	d = a7 - 48
	m.G0 = d
	ad = *(*int32)(unsafe.Add(a, _consts[47]))
	a8 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a8 != 0 {
		goto u
	}
v:
	a9 = *(*int32)(unsafe.Add(a, _consts[49]))
	ba = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn9415(m, l0, a9, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if ae == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if af == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	ah = ag + ae<<4
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = ag
	r = ai
w:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if bc == 145 {
		goto x
	}
	am = y
y:
	an = r + 28
	if uint32(an) < uint32(ai+af*28) {
		y = am
		r = an
		goto w
	}
d:
	*(*int32)(unsafe.Add(a, _consts[47])) = ad
	Fn4229(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	ao = bi + 24
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ap == 0 {
		goto z
	}
	aq = ap
A:
	bk = *(*int32)(unsafe.Add(a, uint32(ao)))
	bl = *(*int32)(unsafe.Add(a, _consts[52]))
	ar = bl ^ aq
	bm = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	bn = base.I32_rem_u_s(ar, bm)
	as = *(*int32)(unsafe.Add(a, uint32(bk+bn<<2)))
	if as != 0 {
		goto B
	}
C:
	u = 0
k:
	if u == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(C)+264)))
	if bt != 0 {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if bu == 1 {
		goto D
	}
E:
	Fn4248(m, l1, u)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
m:
	Fn4228(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn4168(m, l0, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	q = C
c:
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cR)
	ab = q
n:
	m.G0 = d + 48
	return ab
u:
	*(*int32)(unsafe.Add(a, _consts[47])) = ad | 4096
	goto v
a:
	return 0
x:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	s = y
F:
	A = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if A == z {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	be = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aj == be {
		goto G
	}
H:
	ak = s + 16
	if uint32(ak) < uint32(ah) {
		s = ak
		goto F
	}
	goto d
I:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(s+12))) = bg
	al = s + 16
	if uint32(ah) <= uint32(al) {
		goto d
	}
	am = al
	goto y
o:
	goto I
G:
	bf = Fn27942(m, A+16, z+16, aj)
	a = m.M
	if bf == 0 {
		goto o
	}
	goto H
l:
	av = *(*int32)(unsafe.Add(a, _consts[51]))
	by = *(*int32)(unsafe.Add(a, uint32(av)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(av)+36))
	if by == bz {
		goto J
	}
	Fn4230(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	D = Fn4206(m, l0, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	E = Fn4222(m, D)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = E
	if E == 0 {
		goto K
	}
	if D != 0 {
		goto L
	}
M:
	Fn11315(m, 25543944)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b = Fn4221(m, l0, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn11312(m, 25543944)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 0 {
		F = ac
		goto p
	}
	ax = w + 16
	bY = Fn27963(m, ax, 8620502)
	a = m.M
	if bY == 0 {
		F = ac
		goto p
	}
	bZ = Fn27963(m, ax, 9214126)
	a = m.M
	F = base.B2i32(bZ == 0)
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(F)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+284))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	G = ay + b0
	H = *(*int32)(unsafe.Add(a, _consts[54]))
	if G != H {
		goto N
	}
	i = w
O:
	b3 = *(*int32)(unsafe.Add(a, _consts[51]))
	j = b3 + 24
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aA == 0 {
		goto P
	}
	aB = aA
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	b6 = *(*int32)(unsafe.Add(a, _consts[52]))
	I = b6 ^ aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b7 = base.I32_rem_u_s(I, aC)
	aD = b5 + b7<<2
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	if J != 0 {
		goto R
	}
S:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aC != L {
		goto T
	}
	aG = 0
U:
	g = aG
q:
	if g == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cg + aH
	Fn4139(m, 3, 9261262, d+aH)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 7 <= uint32(x) {
		goto V
	}
W:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == l1 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if x == ck {
		goto X
	}
Y:
	T = *(*int32)(unsafe.Add(a, _consts[55]))
	if T == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aN <= 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(T)))
	U = cl
	aO = aN
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if uint32(l1) < uint32(aQ) {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if uint32(aQ+cm) <= uint32(l1) {
		goto r
	}
	aS = 1
aa:
	if aS != 0 {
		f = l1
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cn + 1
	V = Fn4238(m, l1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if l1 == V {
		goto ab
	}
	if V == 0 {
		goto s
	}
	f = V
g:
	ct = *(*int32)(unsafe.Add(a, _consts[51]))
	n = ct + 24
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cu != 1 {
		p = g
		goto ac
	}
	aW = g
ad:
	W = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if cv != 0 {
		aW = W
		goto ad
	}
	p = W
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX == 0 {
		goto ae
	}
	aY = aX
af:
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	cy = *(*int32)(unsafe.Add(a, _consts[52]))
	X = cy ^ aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cz = base.I32_rem_u_s(X, aZ)
	a0 = cx + cz<<2
	Y = *(*int32)(unsafe.Add(a, uint32(a0)))
	if Y != 0 {
		goto ag
	}
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aZ != aa {
		goto ai
	}
	a5 = 0
aj:
	v = a5
e:
	if v != 0 {
		goto ak
	}
	Fn4139(m, 4, 9288128, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[55]))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ)+16)) = uint8(a6)
	Fn4236(m, a6)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
b:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = (cM + 7) & -8
	Fn4228(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[48]))
	if cO == 0 {
		q = b
		goto c
	}
	Fn4174(m, b, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if cQ != 1 {
		q = b
		goto c
	}
	q = b
	goto c
z:
	bj = Fn11765(m, t)
	a = m.M
	aq = bj
	goto A
B:
	h = as
al:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo != ar {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t != B {
		goto am
	}
an:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if br != 1 {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = bs
	goto k
h:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if au != 0 {
		h = au
		goto al
	}
	goto C
am:
	at = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if at != bp {
		goto h
	}
	bq = Fn27942(m, B+16, t+16, at)
	a = m.M
	if bq != 0 {
		goto h
	}
	goto an
ao:
	u = h
	goto k
D:
	cS = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	cT = *(*int64)(unsafe.Add(a, uint32(C)+256))
	if cS != cT {
		goto m
	}
	goto E
J:
	Fn4139(m, 4, 9288128, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[55]))
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+16)) = uint8(bB)
	cU = *(*float64)(unsafe.Add(a, _consts[57]))
	bC = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bD = *(*int32)(unsafe.Add(a, _consts[58]))
	if base.F64_le(cU, base.F64_div(base.F64_convert_i32_u(bC), base.F64_convert_i32_s(bD))) != 0 {
		goto ap
	}
aq:
	Fn4228(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[48]))
	if bG == 0 {
		goto ar
	}
	bH = Fn4249(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	q = bH
	goto c
ap:
	Fn4237(m, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto aq
ar:
	ab = l0
	goto n
K:
	Fn11312(m, 25543944)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, _consts[57]))
	bN = *(*int32)(unsafe.Add(a, _consts[55]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bP = *(*int32)(unsafe.Add(a, _consts[58]))
	if base.F64_le(cV, base.F64_div(base.F64_convert_i32_u(bO), base.F64_convert_i32_s(bP))) != 0 {
		goto as
	}
at:
	Fn4228(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[48]))
	if bS == 0 {
		goto au
	}
	bT = Fn4249(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	q = bT
	goto c
as:
	Fn4237(m, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto at
au:
	ab = l0
	goto n
L:
	base.MemoryFill(m, E, int32(0), D)
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = H
	if uint32(G) < uint32(H) {
		goto av
	}
	az = 2
aw:
	Fn4139(m, az, 9302020, d+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	i = b2
	goto O
av:
	az = 1
	goto aw
P:
	b4 = Fn11765(m, i)
	a = m.M
	aB = b4
	goto Q
R:
	e = J
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b8 != I {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != K {
		goto ay
	}
az:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if cb == 1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	g = e
	goto q
i:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != 0 {
		e = aF
		goto ax
	}
	goto S
ay:
	aE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aE != b9 {
		goto i
	}
	ca = Fn27942(m, K+16, i+16, aE)
	a = m.M
	if ca != 0 {
		goto i
	}
	goto az
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = b
	g = e
	goto q
T:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L + 1
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = cd + L*20
	ce = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ce + 1
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(aD))) = k
	aG = k
	goto U
V:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if ci^1918986352|(cj^791624306) == 0 {
		goto b
	}
	goto W
X:
	aI = 16
	O = 0
	if x == O {
		S = O
		goto t
	}
	P = N + aI
	Q = l1 + aI
	aJ = x
aB:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aK == aL {
		goto aC
	}
	S = aK - aL
t:
	if S == 0 {
		goto b
	}
	goto Y
aC:
	R = 1
	aM = aJ - R
	if aM != 0 {
		P = P + R
		Q = Q + R
		aJ = aM
		goto aB
	}
	S = O
	goto t
s:
	Fn4236(m, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
f:
	aS = 0
	goto aa
r:
	aR = aO - 1
	if aR != 0 {
		U = U + 4
		aO = aR
		goto Z
	}
	goto f
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cp - 1
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = Fn4222(m, cq&-8+24)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if l == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 369367187458
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cs
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aT
	aU = aT + 1
	if aU == 0 {
		f = l
		goto g
	}
	aV = 16
	base.MemoryCopy(m, l+aV, l1+aV, aU)
	f = l
	goto g
ae:
	cw = Fn11765(m, f)
	a = m.M
	aY = cw
	goto af
ag:
	c = Y
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA != X {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != Z {
		goto aE
	}
aF:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cD == 1 {
		goto aG
	}
	if p != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	v = c
	goto e
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 0 {
		c = a3
		goto aD
	}
	goto ah
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a1 != cB {
		goto j
	}
	cC = Fn27942(m, Z+16, f+16, a1)
	a = m.M
	if cC != 0 {
		goto j
	}
	goto aF
aG:
	if p == 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(cE)+12)) = g
		v = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	v = c
	goto e
aH:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	cF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cF - a2
	v = c
	goto e
ai:
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aa + a4
	cG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = cG + aa*20
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	*(*int32)(unsafe.Add(a, uint32(a0))) = o
	a5 = o
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + 16
	Fn4139(m, 3, 9261189, d)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aF, b, S, T, n, aG, aH, f, aI, aJ, i, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, c, U, V, y, z, A, B, aT, C, D, E int32
	var W, X, Y, F, Z, G, aa, aU, aV, ab, ac, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, ad, j, a5, a6, ae, a7, af, o, k, a8, ag, ah int32
	var l, g, a9, r, ai, ba, bb, bc, aj, bd, ak, be, al, am, s, bf int32
	var bg, an, H, t, u, bh, bi, bj, bk, ao, bl, bm, v, w, ap, bn int32
	var I, J, bo, K, L, N, aq, ar, as, O, at, P, au, av, bp, bq int32
	var br, bs, bt, p, bu, bv, aw, bw, bx, ax, by, bz, bA, bB, bC, q int32
	var bD, bE, ay, bF, az, bG, bH, aA, bI, bJ, bK, bL, bM, d, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, e, bW, bX, bY, x, aB, bZ, aC, b0 int32
	var b1, b2, b3, b4, aD, b5, b6, b7, b8, b9, Q, aE, h int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	_, _, _, _ = aW, bG, b5, b8
	R = 0
	aF = m.G0
	b = aF - 32
	m.G0 = b
	if l2 != 0 {
		goto s
	}
	S = 24
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	if T != 0 {
		f = T
		goto h
	}
	n = Fn9462(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn11252(m, n, 13, 3262, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if l2 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = n
	f = n
h:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aI == 10 {
		goto v
	}
	i = l0
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	switch aK - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	case 4:
		goto z
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l2 == 0 {
		goto A
	}
	if c == 0 {
		goto B
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a3 == 58 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = a4 + 1
	j = Fn9485(m, ad&-8+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 58
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = a7 + 1
	if af != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	l = j
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if a9 != 0 {
		goto d
	}
	if l == 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ao != 0 {
		goto F
	}
G:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	Fn4326(m, bp, l1, 9186218, 8920922)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto H
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bu&64 != 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = bv - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto e
	}
	Fn9438(m, p)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
e:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aE
	h = aE
c:
	m.G0 = b + 32
	return h
s:
	S = 16
	goto t
a:
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = n
	f = n
	goto h
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aJ + 8
	goto w
z:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aR != 4 {
		goto b
	}
	Fn11637(m, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
x:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aP&254 != 2 {
		goto b
	}
	Fn11632(m, i)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
y:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < aL {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch aM - 1 {
	case 0, 5:
		goto b
	default:
	}
	aN = Fn11640(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto b
	}
	h = 0
	goto c
d:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	if ax == 0 {
		goto k
	}
	by = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, 6)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto k
	}
	bA = Fn27948(m, l1+8, 9209722)
	a = m.M
	if bA != 0 {
		goto I
	}
J:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q == 0 {
		goto K
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bD&64 != 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = bE - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto e
	}
	Fn9438(m, q)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = Fn9485(m, o&-8+24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if o != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+o))) = uint8(ah)
	if l2 == ah {
		goto d
	}
	l = k
	goto i
A:
	if c == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if U == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 0 < V {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aV != -1 {
		goto f
	}
O:
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = c + ab
	ac = 0
	aW = Fn11843(m, b+ab, ac, 8882707, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4326(m, aY, l1, 9209277, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = ac
	goto c
N:
	y = U
	z = R
P:
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if c != A {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
S:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aU == -1 {
		goto O
	}
	goto f
l:
	aa = z + 1
	if V != aa {
		y = y + 12
		z = aa
		goto P
	}
	goto S
Q:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != aT {
		goto l
	}
	C = 0
	if B == C {
		G = C
		goto m
	}
	D = A + 16
	E = c + 16
	W = B
T:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if X == Y {
		goto U
	}
	G = X - Y
m:
	if G != 0 {
		goto l
	}
	goto R
U:
	F = 1
	Z = W - F
	if Z != 0 {
		D = D + F
		E = E + F
		W = Z
		goto T
	}
	G = C
	goto m
B:
	l = R
	goto i
C:
	base.MemoryCopy(m, j+17, ae+16, af)
	goto D
L:
	base.MemoryCopy(m, ag, c+16, o)
	goto M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	goto d
E:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ba&4 != 0 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak+(be|r)<<2)))
	if al == -1 {
		H = ai
		goto g
	}
	am = al
X:
	s = am + ak
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bf != r {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bg != 0 {
		goto n
	}
	t = s
o:
	if t != 0 {
		goto Y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	Fn4326(m, bj, l1, 9186218, 8920922)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto j
g:
	t = H
	goto o
W:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(r) < uint32(bb) {
		goto Z
	}
aa:
	t = 0
	goto o
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = bc + r<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if bd != 0 {
		H = aj
		goto g
	}
	goto aa
ab:
	H = ai
	goto g
n:
	an = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if an != -1 {
		am = an
		goto X
	}
	goto ab
Y:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bh&64 == 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	goto d
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bi + 1
	goto ad
p:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if br < 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	Fn4326(m, bs, l1, 9204058, 8939655)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto j
F:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = bm
	w = 0
	ap = ao
ae:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if bn != 0 {
		goto af
	}
	au = w
ag:
	av = ap - 1
	if av != 0 {
		v = v + (bl<<1&8 ^ 24)
		w = au
		ap = av
		goto ae
	}
	goto G
af:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if I == l {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J == bo {
		goto ah
	}
ai:
	au = w + 1
	goto ag
ah:
	K = 0
	if J == K {
		P = K
		goto q
	}
	L = I + 16
	N = l + 16
	aq = J
aj:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ar == as {
		goto ak
	}
	P = ar - as
q:
	if P == 0 {
		goto p
	}
	goto ai
ak:
	O = 1
	at = aq - O
	if at != 0 {
		L = L + O
		N = N + O
		aq = at
		goto aj
	}
	P = K
	goto q
H:
	h = 0
	goto c
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 <= az {
		goto al
	}
am:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aA != 0 {
		goto an
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bR&128 != 0 {
		goto ao
	}
	bU = Fn9464(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = bU
ap:
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	bW = Fn11302(m, f, bQ, b+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bW)))
	x = bY
aq:
	aB = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if aC == 0 {
		h = aB
		goto c
	}
	b0 = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, l1, x, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		h = aB
		goto c
	}
	b2 = Fn27948(m, l1+8, 9209722)
	a = m.M
	if b2 != 0 {
		goto ar
	}
as:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if aD != 0 {
		goto at
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	b8 = Fn11311(m, f, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
r:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Q
	h = Q
	goto c
I:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	Fn4327(m, bB, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto J
K:
	h = 0
	goto c
al:
	bG = Fn11311(m, f, az)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto am
an:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bI&128 != 0 {
		goto au
	}
	bL = Fn9464(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d = bL
av:
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	bN = Fn11285(m, f, aA, b+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bN)))
	x = bP
	goto aq
au:
	bJ = Fn9436(m, 64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = bJ
	goto av
ao:
	bS = Fn9436(m, 64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = bS
	goto ap
ar:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	Fn4327(m, b3, l1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto as
at:
	b5 = Fn11308(m, f, aD)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn4770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, bg, b, bh, bi, bj, ag, bk, bl, f, q, bm, ah, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, e, ai, bw, aj, ak, I, bx, by, al, bz int32
	var bA, bB, bC, bD, t, am, bE, an, ao, J, bF, bG, ap, bH, bI, bJ int32
	var bK, aq, ar, bL, bM, K, L, bN, as, N, at, u, v, bO, au, bP int32
	var bQ, av, O, aw, P, w, ax, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var ay, j, az, b0, b1, Q, R, b2, aA, S, aB, x, y, b3, aC, b4 int32
	var b5, aD, T, aE, U, z, b6, b7, b8, b9, ca, cb, cc, cd, ce, aF int32
	var cf, V, W, h, g, X, cg, ch, ci, c, d, cj, aG, aH, aI, ck int32
	var aJ, aK, cl, cm, aL, aM, aN, A, B, cn, aO, aP, r, Y, co, cp int32
	var cq, cr, cs, aQ, aR, C, aS, aT, aU, k, l, ct, aV, aW, cu, i int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, aX, n, aY, cN, cO, Z, aa, cP, aZ, ab, a0, D, E, cQ int32
	var a1, cR, cS, a2, ac, a3, ad, ae, cT, s, cU, F, cV, cW, a4, G int32
	var cX, cY, a5, cZ, c0, c1, c2, c3, c4, o, a6, c5, a7, c6, p, a8 int32
	var c7, a9, c8, ba, c9, da, db, dc, dd, de, df, dg, dh, di, bb, bc int32
	var bd, dj, dk, dl, dm, dn, do, af, be, dp, dq, dr, ds, dt, bf, du int32
	var dv, dw, dx, dy int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bn, bu, bC, bJ, bL, bX, b0, cd, cn, cB, cK, cN, db, df, ds, dv
	H = 0
	bg = m.G0
	b = bg - 304
	m.G0 = b
	base.MemoryFill(m, b+168, H, int32(112))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 164
	bi = Fn9560(m, bh, 9063732, b+144)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == -1 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = ag - bl
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto G
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bp != 1 {
		goto r
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+228)))
	if bq&128 != 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, _consts[60]))
	bu = Fn10001(m, bt, 0, 8402457, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
c:
	m.G0 = b + 304
	return
a:
	return
G:
	bm = *(*int32)(unsafe.Add(a, _consts[61]))
	ah = 0
	bn = Fn10001(m, bm, ah, 8490495, ah)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
r:
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai == 0 {
		goto g
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aj = base.B2i32(bw == 47)
	ak = ai - aj
	if uint32(ak) < 5 {
		goto g
	}
	I = e + 16 + aj
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(I+4))))
	if bx^1634234414|(by^114) != 0 {
		goto g
	}
	if ak == 5 {
		goto s
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if al == 92 {
		goto s
	}
	if al != 47 {
		goto g
	}
s:
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	bA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	bB = *(*int32)(unsafe.Add(a, _consts[60]))
	bC = Fn10001(m, bB, 0, 9033957, b+128)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+164))
	am = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if am == 0 {
		goto h
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	an = base.B2i32(bE == 47)
	ao = am - an
	if uint32(ao) < 5 {
		goto h
	}
	J = t + 16 + an
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(J+4))))
	if bF^1634234414|(bG^114) != 0 {
		goto h
	}
	if ao == 5 {
		goto t
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if ap == 92 {
		goto t
	}
	if ap != 47 {
		goto h
	}
t:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int32)(unsafe.Add(a, _consts[60]))
	bJ = Fn10001(m, bI, 0, 9034034, b+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
h:
	aq = q + 36
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar == 0 {
		goto H
	}
	K = ar
I:
	L = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = *(*int32)(unsafe.Add(a, uint32(L+(bN|K)<<2)))
	if as == -1 {
		goto J
	}
	N = as + L
	at = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if at == e {
		P = N
		goto u
	}
	u = N
	v = at
K:
	bO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bO != K {
		goto j
	}
	if v == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if au != bP {
		goto j
	}
	bQ = Fn27942(m, v+16, e+16, au)
	a = m.M
	if bQ == 0 {
		P = u
		goto u
	}
j:
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if av == -1 {
		goto L
	}
	O = av + L
	aw = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aw != e {
		u = O
		v = aw
		goto K
	}
	P = O
u:
	w = P
v:
	if w != 0 {
		goto M
	}
N:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	bW = *(*int32)(unsafe.Add(a, _consts[60]))
	bX = Fn10001(m, bW, 0, 9033887, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = bZ + 36
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if az == 0 {
		goto P
	}
	Q = az
Q:
	R = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(R+(b2|Q)<<2)))
	if aA == -1 {
		goto R
	}
	S = aA + R
	aB = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aB == j {
		U = S
		goto w
	}
	x = S
	y = aB
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if b3 != Q {
		goto k
	}
	if y == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aC != b4 {
		goto k
	}
	b5 = Fn27942(m, y+16, j+16, aC)
	a = m.M
	if b5 == 0 {
		U = x
		goto w
	}
k:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aD == -1 {
		goto T
	}
	T = aD + R
	aE = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aE != j {
		x = T
		y = aE
		goto S
	}
	U = T
w:
	z = U
x:
	if z == 0 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+106)))
	if b7&4 != 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	cc = *(*int32)(unsafe.Add(a, _consts[60]))
	cd = Fn10001(m, cc, 0, 9033536, b+96)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
H:
	bL = Fn11765(m, e)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = bM
	goto I
J:
	w = 0
	goto v
L:
	w = 0
	goto v
M:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+106)))
	if bR&4 == 0 {
		goto O
	}
	goto N
y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cf = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF + 16
	V = b + 152
	W = b + 156
	h = b + 280
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	switch X - 1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
l:
	c = g
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) <= 91 {
		goto W
	}
	if 236 < uint32(d) {
		goto X
	}
	if 193 < uint32(d) {
		goto Y
	}
	if d == 92 {
		goto Z
	}
	if base.I32_extend8_s(d) < 0 {
		goto b
	}
m:
	c = c + 1
	goto d
P:
	b0 = Fn11765(m, j)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = b1
	goto Q
R:
	z = 0
	goto x
T:
	z = 0
	goto x
e:
	if 2 <= uint32(i) {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+229)))
	if cE&1 != 0 {
		goto ab
	}
	s = ax
ac:
	base.MemoryCopy(m, b+168, s, int32(112))
	Fn4823(m, b+192)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cV&64 == 0 {
		goto ad
	}
ae:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if G == a4 {
		goto z
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cX&64 != 0 {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cY + 1
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a5 != 0 {
		goto af
	}
ag:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if c1 == 0 {
		goto ah
	}
	c3 = Fn4888(m, s, b+168, b+284)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c3 != -1 {
		bb = o
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6&64 != 0 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto n
	}
	if a6&128 != 0 {
		goto ai
	}
	Fn9438(m, o)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if p == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a8&64 != 0 {
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	a9 = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto i
	}
	if a8&128 != 0 {
		goto aj
	}
	Fn9438(m, p)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
i:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ba != 0 {
		goto ak
	}
al:
	da = *(*int32)(unsafe.Add(a, uint32(b)+232))
	db = Fn9230(m, da, 3)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int32)(unsafe.Add(a, _consts[62]))
	df = Fn10001(m, de, 0, 8580213, b - -64)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn9438(m, dh)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto c
V:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ch != 46 {
		goto l
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ci != 46 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8870195
	i = 3
	goto e
U:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cg != 46 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8870167
	i = 4
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8601491
	i = 7
	goto e
b:
	goto am
B:
	aW = aV + c
	cu = int32(*(*int8)(unsafe.Add(a, uint32(aW)+1)))
	if -64 <= cu {
		goto b
	}
	c = aW + 2
	goto d
o:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -64 <= ct {
		goto b
	}
	aV = 2
	goto B
p:
	aV = 1
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	i = k
	goto e
an:
	aQ = 4
	aR = 8870167
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if C == 0 {
		k = aQ
		l = aR
		goto f
	}
	if uint32(C) < 46 {
		c = r
		goto d
	}
	if C != 46 {
		goto ao
	}
	aS = 3
	aT = 8870195
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aU == 47 {
		k = aS
		l = aT
		goto f
	}
	if aU != 0 {
		c = r
		goto d
	}
	k = aS
	l = aT
	goto f
ap:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= cs {
		goto b
	}
	goto o
aq:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 48 <= uint32((cr+112)&255) {
		goto b
	}
	goto o
ar:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -96 <= cq {
		goto b
	}
	goto p
C:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= cp {
		goto b
	}
	goto p
as:
	co = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= co {
		goto b
	}
	c = c + 2
	goto d
at:
	r = c + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(Y) < 46 {
		c = r
		goto d
	}
	if Y == 46 {
		goto an
	}
	if 48 <= uint32(Y) {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8739445
	i = 2
	goto e
au:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cm == 47 {
		goto av
	}
	A = g
	B = X
aw:
	cn = base.B2i32(A^-1+(c+1) == B)
	if A^-1+(c+1) == B {
		goto ax
	}
	aO = 8601491
ay:
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if A^-1+(c+1) == B {
		goto az
	}
	aP = 7
aA:
	i = aP
	goto e
X:
	if uint32(d) <= 240 {
		goto aB
	}
	if uint32(d) < 244 {
		goto ap
	}
	aJ = 7
	aK = 8601491
	if d != 244 {
		k = aJ
		l = aK
		goto f
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -112 <= cl {
		k = aJ
		l = aK
		goto f
	}
	goto o
Y:
	if uint32(d) < 224 {
		goto as
	}
	if d != 224 {
		goto C
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ck&224 != 160 {
		goto b
	}
	goto p
W:
	if uint32(d) <= 41 {
		goto aC
	}
	if uint32(d) <= 47 {
		goto aD
	}
	if d != 63 {
		goto m
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cj == 47 {
		goto aE
	}
	aH = g
aF:
	*(*int32)(unsafe.Add(a, uint32(W))) = aH ^ -1 + (c + 1)
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	i = aI
	goto e
aC:
	if uint32(d) <= 12 {
		goto aG
	}
	if uint32(d) < 26 {
		goto b
	}
	goto m
aG:
	if d == 0 {
		goto au
	}
	goto b
aD:
	switch d - 42 {
	case 0:
		k = 6
		l = 8619935
		goto f
	default:
		goto m
	case 5:
		goto at
	}
aE:
	aG = g + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = aG
	aH = aG
	goto aF
Z:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8739434
	i = 5
	goto e
aB:
	switch d - 237 {
	case 0:
		goto ar
	default:
		goto C
	case 3:
		goto aq
	}
av:
	aL = 1
	aM = X - aL
	*(*int32)(unsafe.Add(a, uint32(W))) = aM
	aN = g + aL
	*(*int32)(unsafe.Add(a, uint32(V))) = aN
	A = aN
	B = aM
	goto aw
ax:
	aO = 0
	goto ay
az:
	aP = 1
	goto aA
ao:
	if 48 <= uint32(C) {
		c = r
		goto d
	}
	k = aQ
	l = aR
	goto f
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cw
	cA = *(*int32)(unsafe.Add(a, _consts[60]))
	cB = Fn10001(m, cA, 0, 9033619, b+32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
ab:
	cF = Fn4880(m, f)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == -1 {
		goto aH
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = cM + 36
	n = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aY == 0 {
		goto aI
	}
	Z = aY
aJ:
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa+(cP|Z)<<2)))
	if aZ == -1 {
		goto aK
	}
	ab = aZ + aa
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if a0 == n {
		ad = ab
		goto D
	}
	D = ab
	E = a0
aL:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cQ != Z {
		goto q
	}
	if E == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if a1 != cR {
		goto q
	}
	cS = Fn27942(m, E+16, n+16, a1)
	a = m.M
	if cS == 0 {
		ad = D
		goto D
	}
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a2 == -1 {
		goto aM
	}
	ac = a2 + aa
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if a3 != n {
		D = ac
		E = a3
		goto aL
	}
	ad = ac
D:
	ae = ad
E:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = cT
	goto ac
aH:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int32)(unsafe.Add(a, _consts[62]))
	cK = Fn10001(m, cJ, 0, 8787063, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto c
aI:
	cN = Fn11765(m, n)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Z = cO
	goto aJ
aK:
	ae = 0
	goto E
aM:
	ae = 0
	goto E
ad:
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cW + 1
	goto ae
af:
	cZ = Fn9494(m, a5)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cZ
	goto ag
A:
	bc = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	bd = Fn11283(m, bc+36, bb, b+288)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if bd != 0 {
		goto aN
	}
aO:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(be)+228)))
	dq = dp | 2
	*(*uint16)(unsafe.Add(a, uint32(be)+228)) = uint16(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	ds = Fn4818(m, dr, b+284)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bf != 0 {
		goto aP
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
ah:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bb = c2
	goto A
ai:
	Fn27978(m, o)
	a = m.M
	goto n
aj:
	Fn27978(m, p)
	a = m.M
	goto i
ak:
	Fn9438(m, ba)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto al
aN:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+40)))
	if dk&128 != 0 {
		goto aQ
	}
	dn = Fn9467(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	af = dn
aR:
	*(*int32)(unsafe.Add(a, uint32(bd))) = af
	base.MemoryCopy(m, af, b+168, int32(112))
	goto aO
aQ:
	dl = Fn9436(m, 112)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	af = dl
	goto aR
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	du = *(*int32)(unsafe.Add(a, _consts[62]))
	dv = Fn10001(m, du, 0, 8580213, b+48)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn9438(m, dx)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto F
	goto F
}
func Fn7493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, a4, h, ay, i, e, f, a5, az, ao, aA, a6, p, z, J, a7 int32
	var a8, a9, ba, K, bb, aB, L, bc, bd, j, A, N, be, aC, bf, bg int32
	var B, bh, bi, bj, bk, bl, r, s, t, bm, g, q, b, c, d, bn int32
	var aD, O, bo, bp, k, C, P, bq, ap, br, bs, aE, bt, aF, bu, bv int32
	var bw, bx, by, bz, aG, Q, bA, bB, l, D, R, bC, aH, bD, bE, aI int32
	var bF, aJ, bG, bH, bI, bJ, bK, bL, aK, aL, aM, aN, aO, aq, ar, as int32
	var S, at, au, u, n, T, v, E, aP, U, bM, bN, o, F, V, bO int32
	var W, bP, bQ, G, aQ, bR, aR, bS, bT, aS, bU, bV, bW, bX, aT, aU int32
	var aV, aW, aX, av, X, w, x, Y, Z, aw, aY, H, bY, aa, I, ab int32
	var bZ, ac, aZ, ad, b0, a0, b1, a1, b2, a2, ax, a3, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, b3 int32
	y = 0
	a4 = m.G0
	h = a4 - 16
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	if l2 != 0 {
		goto k
	}
	ay = y
l:
	if ay == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch bn - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		ar = d
		as = b
		S = q
		at = c
		au = g
	}
p:
	if uint32(S) < 3 {
		X = ar
		w = as
		x = S
		Y = at
		Z = au
		goto d
	}
	u = ar
	n = as
	T = S
	v = at
	E = au
q:
	if 3 < uint32(E) {
		o = u
		F = v
		V = E
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aP == 0 {
		o = u
		F = v
		V = E
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(v) < uint32(U) {
		ae = u
		af = n
		ag = T
		ah = v
		ai = E
		goto b
	}
	if U != 0 {
		goto r
	}
s:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = U + u
	F = v - bM
	V = bN
e:
	if uint32(F) < 4 {
		ae = o
		af = n
		ag = T
		ah = F
		ai = V
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	W = 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(W)%32)))+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = 4
	aQ = n + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = 255
	bS = int32(*(*uint8)(unsafe.Add(a, uint32((bQ<<(uint(G)%32)|int32(uint32(bR)>>(uint(G)%32)))&aR)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aS = n + W
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32((bT<<(uint(W)%32)|int32(uint32(bU)>>6))&aR)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(bX)
	aT = V - G
	aU = F - G
	aV = 3
	aW = n + aV
	aX = o + G
	av = T - aV
	if uint32(W) < uint32(av) {
		u = aX
		n = aW
		T = av
		v = aU
		E = aT
		goto q
	}
	X = aX
	w = aW
	x = av
	Y = aU
	Z = aT
d:
	if x == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aY = l0 + aw
	H = 0
u:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(H+w))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + (aw + 1)
	*(*uint8)(unsafe.Add(a, uint32(H+(aY+37)))) = uint8(bY)
	aa = H + 1
	if x != aa {
		H = aa
		goto u
	}
	if 4 <= uint32(x) {
		goto v
	}
	a3 = aa
w:
	aj = X
	ak = a3 + w
	al = Y
	am = Z
	an = y
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(l4))) = al
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	return b3
k:
	ay = l1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch a5 {
	case 0:
		r = f
		s = e
		t = i
		goto a
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1
	r = f
	s = e
	t = i
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	return bm
y:
	if 3 < uint32(i) {
		j = f
		A = e
		N = i
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aB == 0 {
		j = f
		A = e
		N = i
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < uint32(L) {
		goto z
	}
	if L != 0 {
		goto A
	}
B:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = f + L
	A = e - bc
	N = bd
f:
	if uint32(A) <= 3 {
		goto C
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aC = 2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(aC)%32)))+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	B = 4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32((bg<<(uint(B)%32)|int32(uint32(bh)>>(uint(B)%32)))&255)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	bk = 61
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bj<<(uint(aC)%32)&252)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	r = j + B
	s = A - B
	t = N - B
	goto a
x:
	if 3 < uint32(i) {
		p = f
		z = e
		J = i
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if az == 0 {
		p = f
		z = e
		J = i
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < uint32(ao) {
		goto D
	}
	if ao != 0 {
		goto E
	}
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = f + aA
	z = e - aA
	J = a6
g:
	if uint32(z) <= 3 {
		goto G
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>2))+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	ba = 15677
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(ba)
	K = 4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(a9<<(uint(K)%32)&240)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	r = p + K
	s = z - K
	t = J - K
	goto a
D:
	return 2
E:
	base.MemoryCopy(m, f, az, ao)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	r = p
	s = z
	t = J
	goto a
z:
	return 2
A:
	base.MemoryCopy(m, f, aB, L)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	r = j
	s = A
	t = N
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 2
	aj = ae
	ak = af
	al = ah
	am = ai
	an = ag
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aq = 4
	ar = aK + aq
	as = aO + b
	S = q + aM
	at = aL - aq
	au = aN - aq
	goto p
o:
	if q == 0 {
		goto H
	}
	if 3 < uint32(g) {
		l = d
		D = c
		R = g
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aG == 0 {
		l = d
		D = c
		R = g
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) < uint32(Q) {
		goto I
	}
	if Q != 0 {
		goto J
	}
K:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = Q + d
	D = c - bA
	R = bB
i:
	if uint32(D) < 4 {
		ae = l
		af = b
		ag = q
		ah = D
		ai = R
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aH = 2
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(aH)%32)))+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aI = 4
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	aJ = 255
	bG = int32(*(*uint8)(unsafe.Add(a, uint32((bE<<(uint(aI)%32)|int32(uint32(bF)>>(uint(aI)%32)))&aJ)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32((bH<<(uint(aH)%32)|int32(uint32(bI)>>6))&aJ)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(bL)
	aK = l
	aL = D
	aM = -1
	aN = R
	aO = 1
	goto h
n:
	if uint32(q) < 2 {
		X = d
		w = b
		x = q
		Y = c
		Z = g
		goto d
	}
	if 3 < uint32(g) {
		k = d
		C = c
		P = g
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aD == 0 {
		k = d
		C = c
		P = g
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) < uint32(O) {
		goto L
	}
	if O != 0 {
		goto M
	}
N:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = O + d
	C = c - bo
	P = bp
j:
	if uint32(C) < 4 {
		ae = k
		af = b
		ag = q
		ah = C
		ai = P
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	ap = 2
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(ap)%32)))+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aE = 4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aF = 255
	bu = int32(*(*uint8)(unsafe.Add(a, uint32((bs<<(uint(aE)%32)|int32(uint32(bt)>>(uint(aE)%32)))&aF)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32((bv<<(uint(ap)%32)|int32(uint32(bw)>>6))&aF)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(bz)
	aK = k
	aL = C
	aM = -2
	aN = P
	aO = ap
	goto h
L:
	return 2
M:
	base.MemoryCopy(m, d, aD, O)
	goto N
H:
	aj = d
	ak = b
	al = c
	am = g
	an = y
	goto c
I:
	return 2
J:
	base.MemoryCopy(m, d, aG, Q)
	goto K
r:
	base.MemoryCopy(m, u, aP, U)
	goto s
t:
	aj = X
	ak = w
	al = Y
	am = Z
	an = y
	goto c
v:
	I = aa
O:
	ab = I + w
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = I + aw
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac + aZ
	ad = I + aY
	*(*uint8)(unsafe.Add(a, uint32(ad+37))) = uint8(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+aZ))))
	a0 = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac + a0
	*(*uint8)(unsafe.Add(a, uint32(ad+38))) = uint8(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+a0))))
	a1 = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac + a1
	*(*uint8)(unsafe.Add(a, uint32(ad+39))) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+a1))))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac + a2
	*(*uint8)(unsafe.Add(a, uint32(ad+40))) = uint8(b2)
	ax = I + a2
	if x != ax {
		I = ax
		goto O
	}
	a3 = ax
	goto w
}
func Fn7939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ah, ai, o, cJ, z, cK, N, cL, h, O, c, cM, cN, bi, aj, bj int32
	var bk, cO, bl, cP, ak, P, cQ, al, am, an, bm, bn, bo, ao, bp, ap int32
	var bq, aq, cR, j, br, p, ar, q, bs, bt, bu, A, as, Z, cS, B int32
	var bv, cT, cU, bw, cV, bx, at, au, av, aw, by, cW, ax, bz, ay, v int32
	var Q, cX, cY, bA, bB, cZ, c0, bC, C, aa, az, R, S, c1, bD, c2 int32
	var aA, c3, bE, T, e, c4, bF, g, c5, i, D, b, c6, c7, bG, aB int32
	var bH, bI, c8, bJ, c9, aC, U, da, aD, aE, aF, bK, bL, bM, aG, bN int32
	var aH, bO, aI, db, k, bP, r, aJ, s, bQ, bR, bS, E, aK, ab, dc int32
	var F, bT, dd, de, bU, df, bV, aL, aM, aN, aO, bW, dg, aP, bX, aQ int32
	var w, V, dh, di, bY, bZ, dj, dk, b0, G, ac, dl, b1, aR, l, dm int32
	var dn, b2, b3, aS, aT, aU, b4, b5, b6, aV, b7, aW, do, b8, dp, b9 int32
	var dq, W, dr, ca, ds, dt, du, dv, cb, cc, dw, cd, aX, ce, ad, dx int32
	var dy, cf, aY, dz, cg, H, ch, ci, dA, x, dB, f, d, I, dC, dD int32
	var cj, aZ, ck, cl, dE, cm, dF, a0, X, dG, a1, a2, a3, cn, co, cp int32
	var a4, cq, a5, cr, a6, dH, n, cs, t, a7, u, ct, cu, cv, J, a8 int32
	var ae, dI, K, cw, dJ, dK, cx, dL, cy, a9, ba, bb, bc, cz, dM, bd int32
	var cA, be, y, Y, dN, dO, cB, cC, dP, dQ, cD, L, af, bf, bg, cE int32
	var dR, cF, bh, cG, dS, dT, dU, cH, dV, dW, dX, cI, dY, dZ, d0, ag int32
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ah) < uint32(ai) {
		goto t
	}
	if uint32(ai) < uint32(ah) {
		goto b
	}
	l = Fn11703(m, l2, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b2 = dn & 64
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = 0
	if b3 == aS {
		aW = aS
		goto j
	}
	aT = l1
	aU = l + 16
	b4 = b3
u:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if b5 == b6 {
		goto v
	}
	aW = b5 - b6
j:
	if aW != 0 {
		goto w
	}
	if b2 != 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	b9 = dp - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto k
	}
	Fn9438(m, l)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
k:
	W = Fn9485(m, l4&-8+24)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	ca = W + 16
	if l4 != 0 {
		goto x
	}
y:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(ca+l4))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dt + 1
	ag = W
i:
	return ag
b:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dZ&64 != 0 {
		goto z
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d0 + 1
	return l0
c:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dW&64 != 0 {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	cI = dX - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto l
	}
	Fn9438(m, o)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
l:
	if O != 0 {
		ag = O
		goto i
	}
	goto b
A:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = l4 - cd
	if uint32(cd) < uint32(l4) {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cf = dy + aX*D
	aY = Fn9485(m, cf&-8+24)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aY))) = 94489280513
	cg = cf
	H = aY
C:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cg
	ch = 16
	ci = l0 + ch
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = l1 + dA
	dB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = l1
	d = dB
	I = H + ch
D:
	switch d {
	case 0:
		af = f
		goto m
	case 1:
		goto E
	default:
	}
	cj = x - f
	if uint32(cj) < uint32(d) {
		goto d
	}
	if base.B2i32(1023 < uint32(cj))&base.B2i32(9 <= uint32(d)) == 0 {
		goto F
	}
	a6 = 0
	dH = m.G0
	n = dH - 1024
	m.G0 = n
	cs = d - 1
	if uint32(x-f) <= uint32(cs) {
		goto G
	}
	t = d + 1
	a7 = -1024
H:
	u = n + a7
	*(*int32)(unsafe.Add(a, uint32(u+1052))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1048))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1044))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1040))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1036))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1032))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1028))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1024))) = t
	ct = a7 + 32
	if ct != 0 {
		a7 = ct
		goto H
	}
	cu = 3
	cv = d & cu
	if uint32(cu) <= uint32(cs) {
		goto I
	}
	ba = a6
J:
	bb = d - ba
	bc = g + ba
	cz = cv
K:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*int32)(unsafe.Add(a, uint32(n+dM<<2))) = bb
	bd = 1
	cA = cz - bd
	if cA != 0 {
		bb = bb - bd
		bc = bc + bd
		cz = cA
		goto K
	}
L:
	be = x - d
	if uint32(be) < uint32(f) {
		goto M
	}
	y = f
N:
	Y = 0
O:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g+Y))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(y+Y))))
	if dN != dO {
		goto P
	}
	cB = Y + 1
	if d != cB {
		Y = cB
		goto O
	}
	L = y
e:
	m.G0 = n + 1024
	af = L
m:
	if af == 0 {
		goto d
	}
	bf = af
Q:
	bg = bf - f
	if bg != 0 {
		goto R
	}
S:
	cE = bg + I
	if l4 != 0 {
		goto T
	}
U:
	dR = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dR + 1
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = bf + cF
	d = cF
	I = cE + l4
	goto D
n:
	Fn9438(m, cc)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
f:
	if D != 0 {
		goto A
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if du&64 != 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = dv - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto b
	}
	cc = e
	goto n
t:
	if l4 == ah {
		goto V
	}
	T = l1 + ai
	e = Fn11703(m, l2, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bF = e + 17
	g = e + 16
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = l1
	D = 0
	b = c5
W:
	switch b {
	case 0:
		ac = i
		goto o
	case 1:
		goto X
	default:
	}
	bG = T - i
	if uint32(bG) < uint32(b) {
		goto f
	}
	if base.B2i32(1023 < uint32(bG))&base.B2i32(9 <= uint32(b)) == 0 {
		goto Y
	}
	aI = 0
	db = m.G0
	k = db - 1024
	m.G0 = k
	bP = b - 1
	if uint32(T-i) <= uint32(bP) {
		goto Z
	}
	r = b + 1
	aJ = -1024
aa:
	s = k + aJ
	*(*int32)(unsafe.Add(a, uint32(s+1052))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1048))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1044))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1040))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1036))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1032))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1028))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1024))) = r
	bQ = aJ + 32
	if bQ != 0 {
		aJ = bQ
		goto aa
	}
	bR = 3
	bS = b & bR
	if uint32(bR) <= uint32(bP) {
		goto ab
	}
	aM = aI
ac:
	aN = b - aM
	aO = g + aM
	bW = bS
ad:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	*(*int32)(unsafe.Add(a, uint32(k+dg<<2))) = aN
	aP = 1
	bX = bW - aP
	if bX != 0 {
		aN = aN - aP
		aO = aO + aP
		bW = bX
		goto ad
	}
ae:
	aQ = T - b
	if uint32(aQ) < uint32(i) {
		goto af
	}
	w = i
ag:
	V = 0
ah:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g+V))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(w+V))))
	if dh != di {
		goto ai
	}
	bY = V + 1
	if b != bY {
		V = bY
		goto ah
	}
	G = w
g:
	m.G0 = k + 1024
	ac = G
o:
	if ac == 0 {
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = ac
	aR = dl
aj:
	i = b1 + aR
	D = D + 1
	b = aR
	goto W
V:
	o = Fn11703(m, l2, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	z = o + 16
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = l1 + cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = l1
	O = 0
	c = cL
ak:
	switch c {
	case 0:
		aa = h
		goto p
	case 1:
		goto al
	default:
	}
	bi = N - h
	if uint32(bi) < uint32(c) {
		goto c
	}
	if base.B2i32(8 < uint32(c))&base.B2i32(1024 <= uint32(bi)) == 0 {
		goto am
	}
	aq = 0
	cR = m.G0
	j = cR - 1024
	m.G0 = j
	br = c - 1
	if uint32(N-h) <= uint32(br) {
		goto an
	}
	p = c + 1
	ar = -1024
ao:
	q = j + ar
	*(*int32)(unsafe.Add(a, uint32(q+1052))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1048))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1044))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1040))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1036))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1032))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1028))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1024))) = p
	bs = ar + 32
	if bs != 0 {
		ar = bs
		goto ao
	}
	bt = 3
	bu = c & bt
	if uint32(bt) <= uint32(br) {
		goto ap
	}
	au = aq
aq:
	av = c - au
	aw = z + au
	by = bu
ar:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*int32)(unsafe.Add(a, uint32(j+cW<<2))) = av
	ax = 1
	bz = by - ax
	if bz != 0 {
		av = av - ax
		aw = aw + ax
		by = bz
		goto ar
	}
as:
	ay = N - c
	if uint32(ay) < uint32(h) {
		goto at
	}
	v = h
au:
	Q = 0
av:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(z+Q))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(v+Q))))
	if cX != cY {
		goto aw
	}
	bA = Q + 1
	if c != bA {
		Q = bA
		goto av
	}
	C = v
h:
	m.G0 = j + 1024
	aa = C
p:
	if aa == 0 {
		goto c
	}
	az = aa
ax:
	if O == 0 {
		goto ay
	}
	aA = O
az:
	if l4 != 0 {
		goto aA
	}
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = c3 + 1
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = az + bE
	O = aA
	c = bE
	goto ak
a:
	return 0
al:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	cN = Fn27941(m, h, cM, N-h)
	a = m.M
	aa = cN
	goto p
am:
	aj = N - c
	if uint32(aj) < uint32(h) {
		goto c
	}
	bj = c - 2
	bk = 1
	cO = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	bl = c - bk
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(z+bl))))
	ak = h
aC:
	P = Fn27941(m, ak, cO, aj+bk-ak)
	a = m.M
	if P == 0 {
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(P+bl))))
	if cQ == cP {
		goto aD
	}
aE:
	bq = P + 1
	if uint32(bq) <= uint32(aj) {
		ak = bq
		goto aC
	}
	goto c
aD:
	al = 0
	if bj == al {
		ap = al
		goto q
	}
	am = o + 17
	an = P + 1
	bm = bj
aF:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bn == bo {
		goto aG
	}
	ap = bn - bo
q:
	if ap == 0 {
		az = P
		goto ax
	}
	goto aE
aG:
	ao = 1
	bp = bm - ao
	if bp != 0 {
		am = am + ao
		an = an + ao
		bm = bp
		goto aF
	}
	ap = al
	goto q
an:
	C = aq
	goto h
ap:
	A = c
	as = aq
aH:
	Z = z + as
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	B = 2
	*(*int32)(unsafe.Add(a, uint32(j+cS<<(uint(B)%32)))) = A
	bv = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(Z+bv))))
	*(*int32)(unsafe.Add(a, uint32(j+cT<<(uint(B)%32)))) = A - bv
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Z+B))))
	*(*int32)(unsafe.Add(a, uint32(j+cU<<(uint(B)%32)))) = A - B
	bw = 3
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(Z+bw))))
	*(*int32)(unsafe.Add(a, uint32(j+cV<<(uint(B)%32)))) = A - bw
	bx = 4
	at = as + bx
	if c&-4 != at {
		A = A - bx
		as = at
		goto aH
	}
	if bu == 0 {
		goto as
	}
	au = at
	goto aq
at:
	C = 0
	goto h
aI:
	C = bB
	goto h
aw:
	if c == Q {
		goto aJ
	}
	bB = 0
	if v == ay {
		C = bB
		goto h
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+c))))
	c0 = *(*int32)(unsafe.Add(a, uint32(j+cZ<<2)))
	bC = v + c0
	if uint32(bC) <= uint32(ay) {
		v = bC
		goto au
	}
	goto aI
aJ:
	C = v
	goto h
ay:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = Fn9485(m, R&-8+24)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = 94489280513
	bD = S + 16
	if R != 0 {
		goto aK
	}
aL:
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(R+bD))) = uint8(c2)
	aA = S
	goto az
aK:
	base.MemoryCopy(m, bD, l0+16, R)
	goto aL
aA:
	base.MemoryCopy(m, aA+(az-l1)+16, l3, l4)
	goto aB
X:
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	c7 = Fn27941(m, i, c6, T-i)
	a = m.M
	ac = c7
	goto o
Y:
	aB = T - b
	if uint32(aB) < uint32(i) {
		goto f
	}
	bH = b - 2
	bI = 1
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bJ = b - bI
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bJ))))
	aC = i
aM:
	U = Fn27941(m, aC, c8, aB+bI-aC)
	a = m.M
	if U == 0 {
		goto f
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(U+bJ))))
	if da == c9 {
		goto aN
	}
aO:
	bO = U + 1
	if uint32(bO) <= uint32(aB) {
		aC = bO
		goto aM
	}
	goto f
aN:
	aD = 0
	if bH == aD {
		aH = aD
		goto r
	}
	aE = bF
	aF = U + 1
	bK = bH
aP:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bL == bM {
		goto aQ
	}
	aH = bL - bM
r:
	if aH == 0 {
		b1 = U
		aR = b
		goto aj
	}
	goto aO
aQ:
	aG = 1
	bN = bK - aG
	if bN != 0 {
		aE = aE + aG
		aF = aF + aG
		bK = bN
		goto aP
	}
	aH = aD
	goto r
Z:
	G = aI
	goto g
ab:
	E = b
	aK = aI
aR:
	ab = g + aK
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	F = 2
	*(*int32)(unsafe.Add(a, uint32(k+dc<<(uint(F)%32)))) = E
	bT = 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ab+bT))))
	*(*int32)(unsafe.Add(a, uint32(k+dd<<(uint(F)%32)))) = E - bT
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ab+F))))
	*(*int32)(unsafe.Add(a, uint32(k+de<<(uint(F)%32)))) = E - F
	bU = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ab+bU))))
	*(*int32)(unsafe.Add(a, uint32(k+df<<(uint(F)%32)))) = E - bU
	bV = 4
	aL = aK + bV
	if b&-4 != aL {
		E = E - bV
		aK = aL
		goto aR
	}
	if bS == 0 {
		goto ae
	}
	aM = aL
	goto ac
af:
	G = 0
	goto g
aS:
	G = bZ
	goto g
ai:
	if b == V {
		goto aT
	}
	bZ = 0
	if w == aQ {
		G = bZ
		goto g
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(w+b))))
	dk = *(*int32)(unsafe.Add(a, uint32(k+dj<<2)))
	b0 = w + dk
	if uint32(b0) <= uint32(aQ) {
		w = b0
		goto ag
	}
	goto aS
aT:
	G = w
	goto g
v:
	aV = 1
	b7 = b4 - aV
	if b7 != 0 {
		aT = aT + aV
		aU = aU + aV
		b4 = b7
		goto u
	}
	aW = aS
	goto j
w:
	if b2 != 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = do - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 == 0 {
		cc = l
		goto n
	}
	goto b
x:
	base.MemoryCopy(m, ca, l3, l4)
	goto y
B:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = Fn9499(m, D, aX, ce&-8+24)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if ad != 0 {
		*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(ad))) = 94489280513
		cg = ce + aX*D
		H = ad
		goto C
	}
	return 0
aU:
	if uint32(f) < uint32(x) {
		goto aV
	}
	cG = I
aW:
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(dS)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dT&64 != 0 {
		ag = H
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = dU - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		ag = H
		goto i
	}
	Fn9438(m, e)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	return H
d:
	goto aU
E:
	dC = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	dD = Fn27941(m, f, dC, x-f)
	a = m.M
	af = dD
	goto m
F:
	aZ = x - d
	if uint32(aZ) < uint32(f) {
		goto d
	}
	ck = d - 2
	cl = 1
	dE = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	cm = d - cl
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(g+cm))))
	a0 = f
aX:
	X = Fn27941(m, a0, dE, aZ+cl-a0)
	a = m.M
	if X == 0 {
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(X+cm))))
	if dG == dF {
		goto aY
	}
aZ:
	cr = X + 1
	if uint32(cr) <= uint32(aZ) {
		a0 = cr
		goto aX
	}
	goto d
aY:
	a1 = 0
	if ck == a1 {
		a5 = a1
		goto s
	}
	a2 = bF
	a3 = X + 1
	cn = ck
a0:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if co == cp {
		goto a1
	}
	a5 = co - cp
s:
	if a5 == 0 {
		bf = X
		goto Q
	}
	goto aZ
a1:
	a4 = 1
	cq = cn - a4
	if cq != 0 {
		a2 = a2 + a4
		a3 = a3 + a4
		cn = cq
		goto a0
	}
	a5 = a1
	goto s
G:
	L = a6
	goto e
I:
	J = d
	a8 = a6
a2:
	ae = g + a8
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	K = 2
	*(*int32)(unsafe.Add(a, uint32(n+dI<<(uint(K)%32)))) = J
	cw = 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cw))))
	*(*int32)(unsafe.Add(a, uint32(n+dJ<<(uint(K)%32)))) = J - cw
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ae+K))))
	*(*int32)(unsafe.Add(a, uint32(n+dK<<(uint(K)%32)))) = J - K
	cx = 3
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cx))))
	*(*int32)(unsafe.Add(a, uint32(n+dL<<(uint(K)%32)))) = J - cx
	cy = 4
	a9 = a8 + cy
	if d&-4 != a9 {
		J = J - cy
		a8 = a9
		goto a2
	}
	if cv == 0 {
		goto L
	}
	ba = a9
	goto J
M:
	L = 0
	goto e
a3:
	L = cC
	goto e
P:
	if d == Y {
		goto a4
	}
	cC = 0
	if y == be {
		L = cC
		goto e
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(y+d))))
	dQ = *(*int32)(unsafe.Add(a, uint32(n+dP<<2)))
	cD = y + dQ
	if uint32(cD) <= uint32(be) {
		y = cD
		goto N
	}
	goto a3
a4:
	L = y
	goto e
R:
	base.MemoryCopy(m, I, ci+(f-l1), bg)
	goto S
T:
	base.MemoryCopy(m, cE, l3, l4)
	goto U
aV:
	bh = x - f
	if bh != 0 {
		goto a5
	}
a6:
	cG = bh + I
	goto aW
a5:
	base.MemoryCopy(m, I, ci+(f-l1), bh)
	goto a6
z:
	return l0
}
func Fn8874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, aH, b, aI, aJ, U, I, J, K, aK, V, aL, L, W, X, Y int32
	var t, u, p, Z, j, aM, aN, aO, aP, aa, ab, ac, v, ad, k, q int32
	var N, aQ, ae, w, aR, af, ag, ah, r, ai, aS, l, O, aj, ak, x int32
	var al, aT, c, y, aU, am, aV, s, z, an, aW, ao, aX, A, ap, B int32
	var aq, P, ar, Q, d, as, at, au, av, aY, aZ, a0, a1, a2, a3, R int32
	var aw, C, ax, ay, az, a4, e, n, aA, a5, D, a6, f, h, a7, a8 int32
	var a9, ba, bb, bc, E, aB, S, g, bd, be, bf, bg, bh, bi, F, aC int32
	var bj, G, aD, aE, i, bk, bl, bm, bn, bo, bp, aF, bq, br, aG, bs int32
	var bt, bu, bv, o int32
	var T, bw, bx int64
	H = 0
	aH = m.G0
	b = aH - 5440
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	J = b + 32 | 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	if K == H {
		goto n
	}
	L = J
o:
	W = 252
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = Fn27955(m, X)
	a = m.M
	if uint32(W) <= uint32(Y) {
		goto p
	}
	t = Y
q:
	if t != 0 {
		goto r
	}
s:
	u = 0
	p = L + t
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(u)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Z != 0 {
		goto t
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aa
	ab = b + 32
	ac = p + 2
	if uint32(ac-ab) <= 5397 {
		k = ac
		q = ab
		goto d
	}
	o = u
b:
	m.G0 = b + 5440
	return o
a:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	if bk == 1 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	aG = m.T0[br].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, U, aJ, b+32, i-b-36, aI, I)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	if aG != 0 {
		o = aG
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	m.T0[bu].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	o = 0
	goto b
n:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+45)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+53)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = T
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bw
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aK)
	V = b + 68
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if aL != 1 {
		i = V
		goto a
	}
	L = V
	goto o
p:
	t = W
	goto q
r:
	base.MemoryCopy(m, L, X, t)
	goto s
d:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if N == 0 {
		goto v
	}
	ae = 1024
	if uint32(ae) <= uint32(N) {
		goto w
	}
	w = N
x:
	if w != 0 {
		goto y
	}
z:
	af = k + w
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	ah = af + 1
	if K == ag {
		l = ah
		goto e
	}
	r = ah
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if ai == 0 {
		l = r
		goto e
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ai)
	l = r + 2
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if O != 0 {
		goto B
	}
	c = l
C:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y == 0 {
		i = c
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aU == 0 {
		i = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if am == 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+16))
	s = aV
	z = H
	an = am * 24
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aW == 0 {
		d = z
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if ao == 0 {
		d = z
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	A = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ap = 1
	B = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if uint32(B) < 251 {
		P = ap
		goto j
	}
	if uint32(B) < 65536 {
		P = 3
		goto j
	}
	if uint32(B) < 16777216 {
		goto F
	}
	aq = 9
G:
	P = aq
j:
	if uint32(A) < 251 {
		Q = ap
		goto k
	}
	if uint32(A) < 65536 {
		Q = 3
		goto k
	}
	if uint32(A) < 16777216 {
		goto H
	}
	ar = 9
I:
	Q = ar
k:
	d = A + z + B + P + Q
i:
	as = 24
	at = an - as
	if at != 0 {
		s = s + as
		z = d
		an = at
		goto E
	}
	if uint32(d) < 251 {
		R = d
		goto l
	}
	if uint32(d) < 16777216 {
		goto J
	}
	au = 9
K:
	if uint32(d) < 65536 {
		goto L
	}
	av = au
M:
	if 5398 <= uint32(c-q+d+av) {
		i = c
		goto a
	}
	if uint32(d) <= 65535 {
		goto N
	}
	if uint32(d) <= 16777215 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1)) = base.I64_extend_i32_u(d)
	a3 = 254
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a3)
	C = 9
f:
	ax = c + C
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if az == 0 {
		i = ax
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	e = ax
	n = a4
	aA = az * 24
P:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if a5 == 0 {
		G = e
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if D == 0 {
		G = e
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(h) <= 250 {
		goto Q
	}
	if uint32(h) <= 65535 {
		goto R
	}
	if uint32(h) <= 16777215 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1)) = base.I64_extend_i32_u(h)
	bc = 254
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bc)
	E = 9
g:
	aB = E + e
	S = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if S != 0 {
		goto T
	}
U:
	g = aB + S
	if uint32(f) <= 250 {
		goto V
	}
	if uint32(f) <= 65535 {
		goto W
	}
	if uint32(f) <= 16777215 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(g)+1)) = base.I64_extend_i32_u(f)
	bi = 254
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bi)
	F = 9
h:
	aC = g + F
	if f != 0 {
		goto Y
	}
Z:
	G = aC + f
m:
	aD = 24
	aE = aA - aD
	if aE != 0 {
		e = G
		n = n + aD
		aA = aE
		goto P
	}
	i = G
	goto a
aa:
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(j)
	v = p + 2
	if 5397 < uint32(v-(b+32)+j) {
		o = u
		goto b
	}
	ad = b + 32
	if j == 0 {
		k = v
		q = ad
		goto d
	}
	if j != 0 {
		goto ab
	}
ac:
	k = v + j
	q = ad
	goto d
t:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(j) < 256 {
		goto aa
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)+556))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.T0[aN].(func(*base.Module, int32, int32, int32, int32))(m, I, 2000, 9209277, 8712928)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8712928
	Fn8924(m, 0, 2, 8580213, b+16)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		o = u
		goto b
	}
c:
	return 0
ab:
	base.MemoryCopy(m, v, Z, j)
	goto ac
v:
	if K == 0 {
		l = k
		goto e
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aQ)
	r = k + 1
	goto A
w:
	w = ae
	goto x
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	base.MemoryCopy(m, k, aR, w)
	goto z
B:
	aj = Fn27955(m, O)
	a = m.M
	ak = q - l + 5396
	if uint32(aj) < uint32(ak) {
		goto ad
	}
	x = ak
ae:
	if x != 0 {
		goto af
	}
ag:
	al = l + x
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aT)
	c = al + 1
	goto C
ad:
	x = aj
	goto ae
af:
	base.MemoryCopy(m, l, O, x)
	goto ag
l:
	aw = 1
	if 5397 < uint32(c-q+R+aw) {
		i = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	C = aw
	goto f
D:
	R = H
	goto l
F:
	aq = 4
	goto G
H:
	ar = 4
	goto I
J:
	au = 4
	goto K
L:
	av = 3
	goto M
N:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(d)
	aY = 252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aY)
	aZ = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aZ)
	C = 3
	goto f
O:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(d)
	a0 = 253
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a0)
	a1 = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(a1)
	a2 = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a2)
	C = 4
	goto f
Q:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	E = 1
	goto g
R:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(h)
	a7 = 252
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a7)
	a8 = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a8)
	E = 3
	goto g
S:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(h)
	a9 = 253
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a9)
	ba = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ba)
	bb = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bb)
	E = 4
	goto g
T:
	base.MemoryCopy(m, aB, D+16, S)
	goto U
V:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
	F = 1
	goto h
W:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(f)
	bd = 252
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bd)
	be = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(be)
	F = 3
	goto h
X:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(f)
	bf = 253
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bf)
	bg = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(bg)
	bh = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bh)
	F = 4
	goto h
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, aC, bj+16, f)
	goto Z
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i - J
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+36))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+8, bl)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if bo != 0 {
		goto ah
	}
	aF = i - b - 36
ai:
	o = aF
	goto b
ah:
	aF = 0
	goto ai
}
func Fn12495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, bu, b, s, bv, bw, t, i, B, ad, ae, bx, by, af, bz, bA int32
	var ag, e, ah, bB, ai, bC, bD, bE, aj, bF, bG, ak, bH, bI, al, u int32
	var j, C, am, an, bJ, bK, c, D, ao, ap, aq, v, E, bL, F, ar int32
	var as, at, au, av, aw, n, G, bM, H, ax, ay, az, k, bN, aA, aB int32
	var w, I, bO, J, aC, aD, aE, aF, aG, aH, o, K, bP, L, aI, aJ int32
	var aK, aL, bQ, bR, aM, aN, bS, bT, bU, bV, bW, N, aO, bX, bY, f int32
	var aP, bZ, b0, aQ, b1, aR, O, b2, b3, b4, b5, aS, b6, p, b7, aT int32
	var b8, aU, b9, aV, ca, aW, cb, aX, x, l, P, aY, aZ, cc, cd, d int32
	var Q, a0, a1, a2, y, R, ce, S, a3, a4, a5, a6, a7, a8, q, T int32
	var cf, U, a9, ba, bb, z, cg, bc, bd, A, V, ch, W, be, bf, bg int32
	var bh, bi, bj, r, X, ci, Y, bk, bl, bm, bn, cj, ck, bo, cl, cm int32
	var cn, co, cp, Z, bp, cq, cr, aa, bq, cs, ct, br, cu, bs, ab, cv int32
	var cw, cx, cy, bt, cz, g, cA, h int32
	ac = 0
	bu = m.G0
	b = bu - 16
	m.G0 = b
	s = -1
	if l1 == ac {
		h = s
		goto d
	}
	Fn12498(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 25 < uint32((bw&223-65)&255) {
		goto h
	}
	t = ac
R:
	i = l1 + t
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if uint32((B-48)&255) < 10 {
		goto D
	}
	if uint32((B&223-65)&255) < 26 {
		goto D
	}
	ad = B - 43
	if 3 < uint32(ad) {
		goto E
	}
	if ad == 1 {
		goto E
	}
D:
	t = t + 1
	goto R
d:
	m.G0 = b + 16
	return h
a:
	return 0
h:
	Fn12498(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT == 47 {
		goto S
	}
	aX = 0
	if l0 == aX {
		goto T
	}
	x = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((l-48)&255) < 10 {
		d = x
		goto b
	}
	if uint32((l&223-65)&255) < 26 {
		d = x
		goto b
	}
	if uint32(l-45) < 2 {
		d = x
		goto b
	}
	if l == 95 {
		d = x
		goto b
	}
	if l == 126 {
		d = x
		goto b
	}
	P = base.I32_extend8_s(l)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aY&1 != 0 {
		goto U
	}
	if aY&4 == 0 {
		goto V
	}
	if P < 33 {
		d = 1
		goto b
	}
	if P == 33 {
		d = 0
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[64]))))
	d = cd
b:
	if d&255 != 0 {
		goto i
	}
	Q = aT - 33
	if 31 < uint32(Q) {
		goto B
	}
	if int32(1)<<(uint(Q)%32)&-1778380823 != 0 {
		goto i
	}
	if Q != 4 {
		goto B
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((a0-48)&255) < 10 {
		goto F
	}
	switch a0&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto F
	default:
	}
B:
	if l0 == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bp != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bq == 63 {
		goto Y
	}
	bs = aa
	ab = bq
Z:
	if ab&255 == 35 {
		goto aa
	}
	bt = ab
ab:
	if bt&255 == 0 {
		goto ac
	}
	Fn12498(m, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
ad:
	g = 1
e:
	Fn12498(m, l0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	h = g
	goto d
ae:
	if l0 != 0 {
		goto af
	}
	ag = B
ag:
	if ag&255 != 58 {
		goto h
	}
	e = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ah == 47 {
		goto ah
	}
	al = 0
	if l0 == al {
		goto ai
	}
	u = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((j-48)&255) < 10 {
		c = u
		goto c
	}
	if uint32((j&223-65)&255) < 26 {
		c = u
		goto c
	}
	if uint32(j-45) < 2 {
		c = u
		goto c
	}
	if j == 95 {
		c = u
		goto c
	}
	if j == 126 {
		c = u
		goto c
	}
	C = base.I32_extend8_s(j)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if am&1 != 0 {
		goto aj
	}
	if am&4 == 0 {
		goto ak
	}
	if C < 33 {
		c = 1
		goto c
	}
	if C == 33 {
		c = 0
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[64]))))
	c = bK
c:
	if c&255 != 0 {
		goto k
	}
	D = ah - 33
	if 31 < uint32(D) {
		goto C
	}
	if int32(1)<<(uint(D)%32)&-1778380823 != 0 {
		goto k
	}
	if D != 4 {
		goto C
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if uint32((ao-48)&255) < 10 {
		goto G
	}
	switch ao&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto G
	default:
	}
C:
	if l0 != 0 {
		goto al
	}
am:
	f = e
g:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aP == 63 {
		goto an
	}
	aR = f
	O = aP
ao:
	if O&255 == 35 {
		goto ap
	}
	aS = O
aq:
	if aS&255 != 0 {
		goto ar
	}
	h = 0
	goto d
E:
	goto ae
af:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		goto as
	}
at:
	af = Fn12621(m, l1, t+1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	if af == 0 {
		h = s
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	ag = bA
	goto ag
as:
	bx = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[bx].(func(*base.Module, int32))(m, ae)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto at
f:
	if p < 0 {
		h = s
		goto d
	}
	goto h
ah:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if bB == 47 {
		goto au
	}
	ak = Fn12501(m, l0, b+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if ak != 0 {
		p = ak
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = bI
	goto g
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 4
	ai = Fn12499(m, l0, b+8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ai != 0 {
		p = ai
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bD != 0 {
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bE != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
H:
	aj = Fn12500(m, l0, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aj != 0 {
		p = aj
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = bG
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	aq = b + 12
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bL = Fn12502(m, l0, v)
	a = m.M
	if bL != 0 {
		goto l
	}
	F = E - 33
	if 31 < uint32(F) {
		goto m
	}
	if int32(1)<<(uint(F)%32)&-1778380823 != 0 {
		goto l
	}
	if F != 4 {
		goto m
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if uint32((ar-48)&255) < 10 {
		goto I
	}
	switch ar&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto I
	default:
	}
m:
	az = 1
av:
	if az != 0 {
		goto aw
	}
ax:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bN == 47 {
		goto ay
	}
	if l0 == 0 {
		f = k
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aL != 0 {
		goto az
	}
aA:
	if k != e {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = k
	goto g
ai:
	c = al
	goto c
aj:
	an = (C - 91) & 255
	if 35 <= uint32(an) {
		c = 0
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[66]))))
	c = bJ
	goto c
ak:
	c = 0
	goto c
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if uint32((ap-48)&255) < 10 {
		goto k
	}
	switch ap&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		goto C
	}
l:
	at = 0
	if E == at {
		goto m
	}
	au = v
	av = E
aC:
	if av == 37 {
		goto aD
	}
	aw = 1
aE:
	n = au + aw
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bM = Fn12502(m, l0, n)
	a = m.M
	if bM != 0 {
		goto n
	}
	H = G - 33
	if 31 < uint32(H) {
		goto o
	}
	if int32(1)<<(uint(H)%32)&-1778380823 != 0 {
		goto n
	}
	if H != 4 {
		goto o
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if uint32((ax-48)&255) < 10 {
		goto J
	}
	switch ax&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto J
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	az = 0
	goto av
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if uint32((as-48)&255) < 10 {
		goto l
	}
	switch as&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
		goto m
	}
aD:
	aw = 3
	goto aE
n:
	if at != G {
		au = n
		av = G
		goto aC
	}
	goto o
J:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if uint32((ay-48)&255) < 10 {
		goto n
	}
	switch ay&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto n
	default:
		goto o
	}
aw:
	p = 1
	goto f
ay:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + aA
	aB = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bO = Fn12502(m, l0, w)
	a = m.M
	if bO != 0 {
		goto p
	}
	J = I - 33
	if 31 < uint32(J) {
		goto q
	}
	if int32(1)<<(uint(J)%32)&-1778380823 != 0 {
		goto p
	}
	if J != 4 {
		goto q
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if uint32((aC-48)&255) < 10 {
		goto K
	}
	switch aC&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto K
	default:
	}
q:
	aK = 0
aF:
	if aK == 0 {
		goto ax
	}
	p = aA
	goto f
p:
	aE = 0
	if I == aE {
		goto q
	}
	aF = w
	aG = I
aG:
	if aG == 37 {
		goto aH
	}
	aH = 1
aI:
	o = aF + aH
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bP = Fn12502(m, l0, o)
	a = m.M
	if bP != 0 {
		goto r
	}
	L = K - 33
	if 31 < uint32(L) {
		goto s
	}
	if int32(1)<<(uint(L)%32)&-1778380823 != 0 {
		goto r
	}
	if L != 4 {
		goto s
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if uint32((aI-48)&255) < 10 {
		goto L
	}
	switch aI&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto L
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(aB))) = o
	aK = 0
	goto aF
K:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if uint32((aD-48)&255) < 10 {
		goto p
	}
	switch aD&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto p
	default:
		goto q
	}
aH:
	aH = 3
	goto aI
r:
	if aE != K {
		aF = o
		aG = K
		goto aG
	}
	goto s
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if uint32((aJ-48)&255) < 10 {
		goto r
	}
	switch aJ&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto r
	default:
		goto s
	}
az:
	bQ = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[bQ].(func(*base.Module, int32))(m, aL)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto aA
aB:
	aM = 2
	aN = k - l1 - t - aM
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if bS&aM != 0 {
		goto aJ
	}
	bV = Fn12504(m, e, aN)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	N = bV
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	if N != 0 {
		f = k
		goto g
	}
	p = -1
	goto f
aJ:
	bT = Fn12621(m, e, aN)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	N = bT
	goto aK
al:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aO != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto am
aL:
	bX = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[bX].(func(*base.Module, int32))(m, aO)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto aM
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 1
	bZ = Fn12505(m, l0, b+4)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		h = s
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = aQ
	O = b1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR + 1
	b2 = Fn12506(m, l0, b+4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		h = s
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	aS = b5
	goto aq
ar:
	Fn12498(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto h
S:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if b8 == 47 {
		goto aN
	}
	aW = Fn12501(m, l0, b+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aW == 0 {
		goto j
	}
	g = aW
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + 2
	aU = Fn12499(m, l0, b+8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aU != 0 {
		g = aU
		goto e
	}
	aV = Fn12500(m, l0, b+8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aV == 0 {
		goto j
	}
	g = aV
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	a2 = b + 12
	y = *(*int32)(unsafe.Add(a, uint32(a2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ce = Fn12502(m, l0, y)
	a = m.M
	if ce != 0 {
		goto t
	}
	S = R - 33
	if 31 < uint32(S) {
		goto u
	}
	if int32(1)<<(uint(S)%32)&-1778380823 != 0 {
		goto t
	}
	if S != 4 {
		goto u
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if uint32((a3-48)&255) < 10 {
		goto M
	}
	switch a3&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto M
	default:
	}
u:
	bb = 1
aO:
	if bb != 0 {
		goto ad
	}
aP:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cg == 47 {
		goto aQ
	}
	if l0 == 0 {
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bn != 0 {
		goto aR
	}
aS:
	if l1 != z {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	goto j
T:
	d = aX
	goto b
U:
	aZ = (P - 91) & 255
	if 35 <= uint32(aZ) {
		d = 0
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66]))))
	d = cc
	goto b
V:
	d = 0
	goto b
F:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((a1-48)&255) < 10 {
		goto i
	}
	switch a1&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto i
	default:
		goto B
	}
t:
	a5 = 58
	if R == a5 {
		goto u
	}
	a6 = y
	a7 = R
aU:
	if a7 == 37 {
		goto aV
	}
	a8 = 1
aW:
	q = a6 + a8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cf = Fn12502(m, l0, q)
	a = m.M
	if cf != 0 {
		goto v
	}
	U = T - 33
	if 31 < uint32(U) {
		goto w
	}
	if int32(1)<<(uint(U)%32)&-1778380823 != 0 {
		goto v
	}
	if U != 4 {
		goto w
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if uint32((a9-48)&255) < 10 {
		goto O
	}
	switch a9&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto O
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(a2))) = q
	bb = 0
	goto aO
M:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if uint32((a4-48)&255) < 10 {
		goto t
	}
	switch a4&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto t
	default:
		goto u
	}
aV:
	a8 = 3
	goto aW
v:
	if a5 != T {
		a6 = q
		a7 = T
		goto aU
	}
	goto w
O:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if uint32((ba-48)&255) < 10 {
		goto v
	}
	switch ba&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto v
	default:
		goto w
	}
aQ:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + bc
	bd = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(bd)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ch = Fn12502(m, l0, A)
	a = m.M
	if ch != 0 {
		goto x
	}
	W = V - 33
	if 31 < uint32(W) {
		goto y
	}
	if int32(1)<<(uint(W)%32)&-1778380823 != 0 {
		goto x
	}
	if W != 4 {
		goto y
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if uint32((be-48)&255) < 10 {
		goto P
	}
	switch be&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto P
	default:
	}
y:
	bm = 0
aX:
	if bm == 0 {
		goto aP
	}
	g = bc
	goto e
x:
	bg = 0
	if V == bg {
		goto y
	}
	bh = A
	bi = V
aY:
	if bi == 37 {
		goto aZ
	}
	bj = 1
a0:
	r = bh + bj
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ci = Fn12502(m, l0, r)
	a = m.M
	if ci != 0 {
		goto z
	}
	Y = X - 33
	if 31 < uint32(Y) {
		goto A
	}
	if int32(1)<<(uint(Y)%32)&-1778380823 != 0 {
		goto z
	}
	if Y != 4 {
		goto A
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if uint32((bk-48)&255) < 10 {
		goto Q
	}
	switch bk&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto Q
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(bd))) = r
	bm = 0
	goto aX
P:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if uint32((bf-48)&255) < 10 {
		goto x
	}
	switch bf&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto x
	default:
		goto y
	}
aZ:
	bj = 3
	goto a0
z:
	if bg != X {
		bh = r
		bi = X
		goto aY
	}
	goto A
Q:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if uint32((bl-48)&255) < 10 {
		goto z
	}
	switch bl&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto z
	default:
		goto A
	}
aR:
	cj = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[cj].(func(*base.Module, int32))(m, bn)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto aS
aT:
	bo = z - l1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if cl&2 != 0 {
		goto a1
	}
	co = Fn12504(m, l1, bo)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Z = co
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	if Z != 0 {
		goto N
	}
	g = -1
	goto e
a1:
	cm = Fn12621(m, l1, bo)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Z = cm
	goto a2
W:
	cq = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[cq].(func(*base.Module, int32))(m, bp)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa + 1
	cs = Fn12505(m, l0, b+8)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		br = *(*int32)(unsafe.Add(a, uint32(b)+8))
		cu = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
		bs = br
		ab = cu
		goto Z
	}
	g = -1
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs + 1
	cv = Fn12506(m, l0, b+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		cx = *(*int32)(unsafe.Add(a, uint32(b)+8))
		cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
		bt = cy
		goto ab
	}
	g = -1
	goto e
ac:
	h = 0
	goto d
}
func Fn12822(m *base.Module, l0 int32) {
	a := m.M
	var e, F, j, b, G, H, I, J, K, L, N, O, u, P, v, w int32
	var x, h, Q, R, n, S, o, r, k, s, y, z, A, T, l, U int32
	var B, C, D, i, V, W, p, X, d, c, t, Y, f, Z, q, aa int32
	var ab, ac, ad, ae, E, af, ag, ah, ai int32
	var g int64
	e = 0
	F = m.G0
	j = F - 32
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G - 67 {
	case 0:
		goto g
	default:
	case 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 11:
		goto k
	case 13:
		goto l
	case 16:
		goto m
	case 23:
		goto n
	}
	B = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 8390707
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	i = 0
	V = Fn12213(m, i, i, i, i, i, 14, B, 3, i, D, C, i, b-C, 9312576, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if 0 <= V {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	p = 0
	Fn12202(m, p, p, p, 14, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
c:
	m.G0 = j + 32
	return
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ad != 3 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 0
	af = Fn12821(m, l0, t, ae, d, E, E, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[ah].(func(*base.Module, int32))(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 101
	c = e
	goto a
h:
	u = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if P != 115 {
		goto q
	}
	o = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((r&223-65)&255) < 26 {
		goto d
	}
	if r == 45 {
		goto d
	}
	if 9 < uint32((r-48)&255) {
		y = o
		goto e
	}
d:
	k = b + 3
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((s&223-65)&255) < 26 {
		goto f
	}
	if s == 45 {
		goto f
	}
	if 9 < uint32((s-48)&255) {
		y = k
		goto e
	}
f:
	k = k + 1
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch O - 99 {
	case 0:
		goto s
	default:
		d = 131
		c = e
		goto a
	case 3:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch N - 99 {
	case 0:
		goto w
	default:
		d = 126
		c = e
		goto a
	case 8:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch L - 108 {
	case 0:
		goto A
	default:
		d = 122
		c = e
		goto a
	case 4:
		goto B
	case 7:
		goto C
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch K - 99 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
		d = 114
		c = e
		goto a
	case 6:
		goto H
	case 12:
		goto I
	case 16:
		goto J
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch J - 100 {
	case 0:
		goto K
	default:
		d = 110
		c = e
		goto a
	case 8:
		goto L
	case 11:
		goto M
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch I - 99 {
	case 0:
		goto N
	default:
		d = 106
		c = e
		goto a
	case 2:
		goto O
	case 11:
		goto P
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch H - 108 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		d = 100
		c = e
		goto a
	case 3:
	case 8:
		goto S
	case 9:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 105
	c = e
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 104
	c = e
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 103
	c = e
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 102
	c = e
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 109
	c = e
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 108
	c = e
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 107
	c = e
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 113
	c = e
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 112
	c = e
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 111
	c = e
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 121
	c = e
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 120
	c = e
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 119
	c = e
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 118
	c = e
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 117
	c = e
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 116
	c = e
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 115
	c = e
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 125
	c = e
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 124
	c = e
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 123
	c = e
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 130
	c = e
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 129
	c = e
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 128
	c = e
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 127
	c = e
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 135
	c = e
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 134
	c = e
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 133
	c = e
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 132
	c = e
	goto a
q:
	v = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 8906876
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	h = 0
	Q = Fn12213(m, h, h, h, h, h, 14, v, 3, h, x, w, h, u-w, 9312576, j+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if 0 <= Q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	Fn12202(m, n, n, n, 14, n)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto c
	}
b:
	return
e:
	z = 136
	A = Fn12621(m, o, y-o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if A != 0 {
		d = z
		c = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	l = 0
	Fn12202(m, l, l, l, 14, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	d = z
	c = l
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, _consts[67]))
	f = m.T0[Y].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if f != 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(f))) = g
		*(*int64)(unsafe.Add(a, uint32(f)+56)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+48)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	q = 0
	Fn12202(m, q, q, q, 14, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[ab].(func(*base.Module, int32))(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var at, b, au, Q, av, R, aw, j, ax, ay, S, az, T, aA, d, aB int32
	var U, aC, e, aD, f, c, g, V, aE, h, aF, W, aG, aH, w, aI int32
	var x, X, aJ, aK, aL, y, Y, aM, aN, aO, aP, aQ, aR, z, aS, Z int32
	var aT, A, aU, B, aV, aa, q, C, r, aW, D, ab, n, ac, i, ad int32
	var k, s, ae, aX, aY, aZ, a0, a1, a2, a3, t, a4, a5, a6, a7, a8 int32
	var af, ag, E, a9, ba, ah, bb, bc, bd, l, u, ai, aj, F, G, be int32
	var o, H, bf, bg, bh, ak, bi, I, bj, bk, al, bl, J, bm, bn, am int32
	var bo, K, bp, bq, an, br, L, bs, bt, ao, bu, N, bv, bw, ap, bx int32
	var O, by, bz, aq, bA, P, bB, bC, ar, bD, v, bE, as, bF, p, bG int32
	var bH, bI, bJ int32
	_, _ = aM, aO
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if l2 != 0 {
		goto i
	}
	Q = -1
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av != 2 {
		j = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if R == 0 {
		j = Q
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aw
e:
	Fn12939(m, b+92, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l1 == 1840 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l6)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = Fn12636(m, aB, 9006304)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	e = Fn12636(m, U, 9271252)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	switch d - 1000 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		f = 8642125
		c = d
		g = e
		goto c
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	default:
	}
	f = 8592920
	c = d
	g = e
c:
	V = Fn12636(m, g, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	h = Fn12636(m, V, 9293430)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if uint32(c-1009) <= 2 {
		goto v
	}
	switch c - 1000 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	default:
	}
	if j == 2 {
		goto E
	}
	as = Fn12636(m, h, 9341601)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	p = 0
	Fn12930(m, l0, 2, l1, l2, p, as, p, p, p, p)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bI = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[bI].(func(*base.Module, int32))(m, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.G0 = b + 96
	return
i:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = au
	goto e
a:
	return
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	S = Fn12636(m, ay, 9006304)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	T = Fn12636(m, S, 9271252)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	f = 8660321
	c = 1007
	g = T
	goto c
p:
	f = 8507406
	c = d
	g = e
	goto c
o:
	f = 8507421
	c = d
	g = e
	goto c
u:
	f = 8737206
	c = d
	g = e
	goto c
t:
	f = 8737115
	c = d
	g = e
	goto c
s:
	f = 8737098
	c = d
	g = e
	goto c
q:
	f = 8660321
	c = d
	g = e
	goto c
r:
	f = 8874597
	c = d
	g = e
	goto c
k:
	f = 8777608
	c = d
	g = e
	goto c
l:
	f = 8777528
	c = d
	g = e
	goto c
m:
	f = 8777595
	c = d
	g = e
	goto c
n:
	f = 8777515
	c = d
	g = e
	goto c
v:
	if j == 2 {
		goto F
	}
	W = 9295240
G:
	aG = Fn12636(m, h, W)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG
	w = 0
	aI = m.G0
	x = aI - 16
	m.G0 = x
	if l6 == w {
		y = w
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	if X == 0 {
		y = w
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aK = Fn27939(m, aJ+1, x+12, 10)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	y = aK
f:
	Y = 16
	m.G0 = x + Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	aM = Fn27917(m, b - -64, 24, 8429676, b+Y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	aO = Fn27917(m, b+32, 24, 8429676, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[68])))
	z = Fn12636(m, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if j == 2 {
		goto H
	}
	A = 0
	Fn12930(m, l0, 2, l1, l2, A, z, b+32, b - -64, A, A)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
F:
	W = 9295273
	goto G
H:
	Z = 0
	Fn12930(m, l0, 2, l1, l2, Z, z, l3, b+32, b - -64, Z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
B:
	aq = Fn12636(m, h, 9342653)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	P = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12930(m, l0, 2, l1, l2, P, aq, l3, bB, P, P)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
A:
	ap = Fn12636(m, h, 9342721)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	O = 0
	by = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12930(m, l0, 2, l1, l2, O, ap, l3, by, O, O)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
z:
	ao = Fn12636(m, h, 9342836)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	N = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12930(m, l0, 2, l1, l2, N, ao, l3, bv, N, N)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
x:
	an = Fn12636(m, h, 9342876)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	L = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12930(m, l0, 2, l1, l2, L, an, l3, bs, L, L)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
y:
	am = Fn12636(m, h, 9342524)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	K = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12930(m, l0, 2, l1, l2, K, am, l3, bp, K, K)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
w:
	al = Fn12636(m, h, 9342590)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	J = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12930(m, l0, 2, l1, l2, J, al, l3, bm, J, J)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
C:
	ak = Fn12636(m, h, 9342783)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	I = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12930(m, l0, 2, l1, l2, I, ak, l3, bj, I, I)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
D:
	B = Fn12636(m, h, 9338057)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	q = l5
	C = aa
I:
	r = *(*int32)(unsafe.Add(a, uint32(q)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if aW == 1 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if n&64 != 0 {
		goto K
	}
	if n&128 != 0 {
		goto L
	}
	if n&256 == 0 {
		goto M
	}
	if n&16777216 != 0 {
		goto N
	}
	if n&33554432 != 0 {
		goto O
	}
	ac = 3
P:
	i = ac
d:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if ad == 0 {
		goto Q
	}
	k = C
	s = ad
	ae = 0
R:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if aX != 1007 {
		l = k
		u = ae
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aZ = Fn13072(m, aY, i, b - -64, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto S
	}
	if k == 0 {
		goto T
	}
	a7 = Fn12636(m, k, 9272109)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	af = a7
U:
	ag = 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = Fn12636(m, af, E)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ah = Fn12636(m, a9, 9272111)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if E == 0 {
		l = ah
		u = ag
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[bc].(func(*base.Module, int32))(m, E)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	l = ah
	u = ag
g:
	ai = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ai != 0 {
		k = l
		s = ai
		ae = u
		goto R
	}
	if u != 0 {
		o = l
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if aj == 0 {
		o = l
		goto h
	}
	F = aj
	G = l
V:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if be != 1 {
		q = F
		C = G
		goto I
	}
	o = G
h:
	H = 0
	Fn12930(m, l0, 2, l1, l2, H, B, l3, o, H, H)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[bg].(func(*base.Module, int32))(m, o)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
J:
	D = 1
	ab = *(*int32)(unsafe.Add(a, uint32(r)+88))
	switch ab - D {
	case 0:
		i = D
		goto d
	case 1:
		goto W
	default:
	}
	if ab == 46 {
		i = D
		goto d
	}
	i = 3
	goto d
W:
	i = 2
	goto d
K:
	i = 3
	goto d
L:
	i = 0
	goto d
M:
	i = -1
	goto d
N:
	i = 1
	goto d
O:
	ac = 2
	goto P
Q:
	F = r
	G = C
	goto V
S:
	Fn12927(m, l0, 8486576, 8657086)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if k != 0 {
		goto X
	}
Y:
	t = 0
	Fn12930(m, l0, 2, l1, l2, t, B, l3, t, t, t)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
X:
	a2 = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[a2].(func(*base.Module, int32))(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto Y
T:
	a5 = Fn12622(m, 9272111)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	af = a5
	goto U
E:
	ar = Fn12636(m, h, 9341632)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	v = 0
	Fn12930(m, l0, 2, l1, l2, v, ar, l3, v, v, v)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13110(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var o, w, aN, aO, e, aP, aQ, d, aR, aS, aT, c, aU, aV, aW, b int32
	var aX, I, J, aY, aZ, a0, x, K, L, a1, N, i, a2, O, a3, y int32
	var a4, z, j, a5, a6, P, a7, a8, a9, Q, R, ba, S, T, U, bb int32
	var k, bc, V, bd, W, X, Y, Z, aa, p, be, h, f, l, g, ab int32
	var ac, q, bf, ad, ae, bg, af, ag, ah, A, ai, bh, bi, aj, bj, ak int32
	var al, am, B, C, an, D, bk, ao, r, E, ap, aq, ar, as, at, au int32
	var F, av, aw, ax, bl, ay, bm, G int32
	var s, bn, bo, bp, bq, t, u, v, br, bs, bt, bu int64
	var bv, az, aA, aB, bw, bx, n, aC, H, aD, aE, aF, aG, aH, aI, aJ float64
	var aK, aL, aM float64
	o = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 11 < uint32(w) {
		goto i
	}
	if int32(1)<<(uint(w)%32)&3088 == 0 {
		goto i
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if aN&8190 != 0 {
		goto k
	}
i:
	aO = *(*int32)(unsafe.Add(a, _consts[67]))
	e = m.T0[aO].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if e == 0 {
		G = o
		goto d
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	bn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	return e
d:
	return G
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[67]))
	d = m.T0[aQ].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if d == 0 {
		G = o
		goto d
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_sub(float64(0), l1)
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, _consts[67]))
	c = m.T0[aT].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	ay = o
m:
	Fn13094(m, d)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		G = ay
		goto d
	}
a:
	return 0
l:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, _consts[67]))
	b = m.T0[aW].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	br = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J&15 == I {
		goto o
	}
p:
	bv = *(*float64)(unsafe.Add(a, uint32(d)+16))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_sub(bv, base.F64_convert_i32_s(base.I32_extend16_s(aY<<3)>>4*60))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	a0 = aZ & 57345
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(a0)
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x&496 == 0 {
		goto q
	}
	L = x
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = 15
	az = base.F64_convert_i32_s(a1 + L&N - 1)
	aA = float64(12)
	aB = base.F64_floor(base.F64_div(az, aA))
	i = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_sub(az, base.F64_mul(aB, aA)), float64(1))) & N
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = i | a2&-16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = a3 + base.I32_trunc_sat_f64_s(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if y == 0 {
		goto s
	}
	j = y
t:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	P = a5&-8191 | a6&8190
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(P)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	a8 = P&65534 | a7&1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(a8)
	bw = *(*float64)(unsafe.Add(a, uint32(b)+16))
	bx = *(*float64)(unsafe.Add(a, uint32(d)+16))
	n = base.F64_add(bw, bx)
	if base.F64_ne(n, float64(0)) != 0 {
		goto u
	}
	H = n
v:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = H
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = 14
	aD = base.F64_convert_i32_s(int32(uint32(a9)>>(uint(Q)%32))&63 + base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(n)), float64(60)))))
	aE = float64(60)
	aF = base.F64_floor(base.F64_div(aD, aE))
	R = base.I32_trunc_sat_f64_u(base.F64_sub(aD, base.F64_mul(aF, aE)))<<(uint(Q)%32)&1032192 | O&-1032193
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = 9
	T = 31
	aG = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(aF) + int32(uint32(ba)>>(uint(S)%32))&T)
	aH = float64(24)
	aI = base.F64_floor(base.F64_div(aG, aH))
	U = base.I32_trunc_sat_f64_u(base.F64_sub(aG, base.F64_mul(aI, aH)))<<(uint(S)%32)&15872 | R&-15873
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = int32(uint32(bb)>>4) & T
	if 11 < uint32(i-1) {
		goto b
	}
	bc = base.I32_rem_s(j, int32(100))
	if bc != 0 {
		goto w
	}
	V = 1
x:
	if V != 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[69])))
	if uint32(k) <= uint32(X) {
		goto b
	}
	p = X
e:
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = j
	f = be + (p + base.I32_trunc_sat_f64_s(aI))
	l = U
z:
	g = l & 15
	if f <= 0 {
		goto A
	}
	if 11 < uint32(g-1) {
		goto f
	}
	bi = base.I32_rem_s(h, int32(100))
	if bi != 0 {
		goto B
	}
	aj = 1
C:
	if aj != 0 {
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[69])))
	if am < f {
		E = am
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f<<4&496 | l&-497
	B = 11
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == B {
		goto c
	}
	if base.F64_ne(H, float64(0)) != 0 {
		r = B
		goto h
	}
	if l&1048064 != 0 {
		r = B
		goto h
	}
	an = 10
	if C == an {
		goto c
	}
	D = 1
	bk = base.B2i32(g == D)
	if base.B2i32(bk == 0)&base.B2i32(f&31 != D) != 0 {
		r = an
		goto h
	}
	if g == D {
		goto c
	}
	ao = 9
	if C == ao {
		goto c
	}
	r = ao
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
c:
	aw = c
	ax = b
E:
	Fn13094(m, ax)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ay = aw
	goto m
n:
	aw = o
	ax = c
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J | 1
	goto p
q:
	K = x | 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = K
	goto r
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a4 <= 0 {
		goto F
	}
	z = -1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	j = z
	goto t
F:
	z = 1
	goto G
u:
	aC = float64(60)
	H = base.F64_sub(n, base.F64_mul(base.F64_floor(base.F64_div(n, aC)), aC))
	goto v
b:
	Z = 1
	if uint32(k) <= uint32(Z) {
		goto H
	}
	aa = k
I:
	p = aa
	goto e
J:
	Y = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[70])))
	if uint32(Y) < uint32(k) {
		p = Y
		goto e
	}
	goto b
w:
	V = j & 3
	goto x
y:
	bd = base.I32_rem_s(j, int32(400))
	if bd != 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[69])))
	if uint32(k) <= uint32(W) {
		goto b
	}
	p = W
	goto e
H:
	aa = Z
	goto I
j:
	ar = g + aq
	as = 1
	aL = base.F64_convert_i32_s(ar - as)
	aM = base.F64_floor(base.F64_div(aL, float64(12)))
	at = h + base.I32_trunc_sat_f64_s(aM)
	if ar <= 0 {
		goto K
	}
	au = as
L:
	if at != 0 {
		goto M
	}
	F = au
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	av = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_sub(aL, base.F64_mul(aM, float64(12))), float64(1)))&15 | l&-16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	h = F
	f = ap
	l = av
	goto z
A:
	ab = 23298640
	aJ = base.F64_convert_i32_s(g - 2)
	aK = base.F64_floor(base.F64_div(aJ, float64(12)))
	ac = h + base.I32_trunc_sat_f64_s(aK)
	if ac != 0 {
		goto O
	}
	q = -1
P:
	bf = base.I32_rem_s(q, int32(100))
	if bf != 0 {
		goto Q
	}
	ad = ab
R:
	if q&3 != 0 {
		goto S
	}
	ae = ad
T:
	bg = base.I32_rem_s(q, int32(400))
	if bg != 0 {
		goto U
	}
	af = 23298592
V:
	ag = 1
	ah = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_sub(aJ, base.F64_mul(aK, float64(12))), float64(1)))
	if ah <= ag {
		goto W
	}
	A = ah
X:
	if 12 <= A {
		goto Y
	}
	ai = A
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(af+ai<<2-4)))
	ap = bh + f
	aq = -1
	goto j
O:
	q = ac
	goto P
Q:
	ad = 23298592
	goto R
S:
	ae = ab
	goto T
U:
	af = ae
	goto V
W:
	A = ag
	goto X
Y:
	ai = 12
	goto Z
g:
	ap = f - E
	aq = 1
	goto j
B:
	aj = h & 3
	goto C
D:
	bj = base.I32_rem_s(h, int32(400))
	if bj == 0 {
		goto aa
	}
	al = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[70])))
	if f <= al {
		goto f
	}
	E = al
	goto g
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[69])))
	if ak < f {
		E = ak
		goto g
	}
	goto f
K:
	au = -1
	goto L
M:
	F = at
	goto N
}
func Fn13861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aO, f, aP, aQ, aR, aS, x, aT, Z, aU, aV, y, aW, z, aX, aY int32
	var aa, ab, c, ac, A, ad, B, aZ, h, C, a0, ae, a1, a2, D, a3 int32
	var a4, E, a5, a6, a7, af, a8, a9, ba, ag, F, ah, bb, n, ai, bc int32
	var aj, o, bd, be, G, bf, ak, H, bg, bh, g, p, bi, bj, I, bk int32
	var bl, d, bm, bn, bo, bp, bq, J, br, bs, bt, bu, bv, bw, K, bx int32
	var by, bz, bA, bB, q, bC, e, bD, bE, al, bF, am, bG, bH, r, bI int32
	var bJ, bK, bL, bM, bN, bO, an, bP, bQ, i, bR, bS, bT, L, bU, bV int32
	var bW, bX, bY, ao, bZ, b0, b1, b2, s, t, b3, b4, b5, ap, aq, N int32
	var ar, b6, b7, as, b8, at, O, b9, au, ca, cb, P, cc, j, k, cd int32
	var ce, av, aw, cf, cg, ch, ax, ci, ay, Q, cj, az, ck, cl, aA, R int32
	var aB, aC, cm, u, aD, cn, aE, v, S, co, cp, cq, aF, T, U, cr int32
	var V, aG, cs, aH, W, ct, cu, cv, l, cw, cx, X, cy, aI, aJ, w int32
	var aK, aL, cz, cA, Y, aM, aN, b int32
	aO = m.G0
	f = aO - 16
	m.G0 = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if aP != 0 {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2167, 8807080)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	x = 0
	Fn13931(m, l0, 80, 786691, x, x)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b = x
b:
	m.G0 = f + 16
	return b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(Z) <= 1 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aa = 2
	ab = Z - aa
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + aa
	c = aX | aY<<8
	if l2&2048 == 0 {
		goto q
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	if ab == N {
		goto r
	}
	Fn14959(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2182, 8807080)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	as = 0
	Fn13931(m, l0, 50, 159, as, as)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b = N
	goto b
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	if aQ == 0 {
		goto o
	}
	goto n
a:
	return 0
p:
	Fn14959(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2173, 8807080)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 50, 159, y, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b = y
	goto b
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if ac == 0 {
		goto h
	}
	A = l0 + 632
	ad = ac
	B = l0 + 616
s:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aZ == c {
		goto t
	}
	ae = ad - 1
	if ae != 0 {
		A = A + 2
		ad = ae
		B = B + 4
		goto s
	}
h:
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2245, 8807080)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 47, 108, D, D)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b = D
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = 0
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+980))
	if ah == F {
		o = F
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+976))
	n = bb
	ai = ah
u:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(n+16))))
	if c != bc {
		goto v
	}
	o = n
i:
	if o == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ak) < 2 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	g = bg<<8 | bh
	if ak-2 != g {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	p = H + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + g
	if g != 0 {
		goto x
	}
j:
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2280, 8807080)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	I = 0
	Fn13931(m, l0, 50, 159, I, I)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	b = I
	goto b
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+724))
	if c == a4 {
		goto e
	}
	E = Fn13589(m, C)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if E == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13588(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+724)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = E
	goto e
t:
	*(*uint16)(unsafe.Add(a, uint32(l0)+930)) = uint16(c)
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = h
	if c == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if a0 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+724)) = c
	goto e
z:
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2263, 8807080)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = 0
	Fn13931(m, l0, 80, 524308, af, af)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b = 0
	goto b
v:
	aj = ai - 1
	if aj != 0 {
		n = n + 40
		ai = aj
		goto u
	}
	o = F
	goto i
w:
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2274, 8807080)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	G = 0
	Fn13931(m, l0, 47, 108, G, G)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b = G
	goto b
x:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+36)))
	if bl == 0 {
		goto A
	}
	q = 0
	bC = m.G0
	e = bC - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	if h == q {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	bH = *(*int32)(unsafe.Add(a, uint32(am)+672))
	r = Fn15646(m, bG, h, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn15444(m, r, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if 0 < bJ {
		goto C
	}
D:
	Fn14959(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5565, 8789705)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	an = 0
	Fn13931(m, l0, 80, 786691, an, an)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	s = 0
	t = q
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15843(m, t, b3, 8987442, 5592)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15645(m, r)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ap = s
E:
	m.G0 = e + 16
	if ap == 0 {
		b = 0
		goto b
	}
F:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+929)) = uint8(aq)
	b = aq
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = d
	goto F
A:
	d = Fn15594(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if d != 0 {
		goto H
	}
I:
	Fn14959(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2288, 8807080)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	J = 0
	Fn13931(m, l0, 80, 296, J, J)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15598(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b = J
	goto b
J:
	bt = Fn13673(m, d, p, g)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		goto K
	}
	bz = Fn13389(m, l0, h, d, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto G
	}
	Fn15598(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b = 0
	goto b
H:
	bn = Fn15587(m, d, h)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if 0 < bn {
		goto J
	}
	goto I
K:
	Fn14959(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2296, 8807080)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	K = 0
	Fn13931(m, l0, 47, 108, K, K)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15598(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	b = K
	goto b
B:
	Fn14959(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5557, 8789705)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	al = 0
	Fn13931(m, l0, 80, 786691, al, al)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ap = q
	goto E
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = Fn15838(m, bQ, 8987442, 5569)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if i == 0 {
		goto M
	}
	bV = Fn15445(m, r, i, e+12, p, g)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV <= 0 {
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = Fn13388(m, l0, i, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	s = b1
	t = i
	goto f
C:
	bL = Fn15445(m, r, 0, e+12, p, g)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if 0 < bL {
		goto L
	}
	goto D
M:
	Fn14959(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5571, 8789705)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	L = 0
	Fn13931(m, l0, 80, 524303, L, L)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	s = 0
	t = L
	goto f
N:
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5576, 8789705)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ao = 0
	Fn13931(m, l0, 80, 786691, ao, ao)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	s = 0
	t = i
	goto f
k:
	j = f + 12
	k = f + 8
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+18)))
	switch ce&3 - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if av == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
c:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ax == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = ax
	Q = ci
S:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if cj != c {
		goto T
	}
	ck = Fn13628(m, l0, c, 131076)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto g
	}
	aA = 772
	R = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+980))
	if aC == R {
		v = R
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aB)+976))
	u = cm
	aD = aC
U:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(u+16))))
	if c != cn {
		goto V
	}
	v = u
l:
	if v == 0 {
		goto W
	}
	S = 0
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+116))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	aF = v + cq&8
	T = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if T < S {
		l = S
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if U < 0 {
		l = S
		goto d
	}
	if U != 0 {
		goto X
	}
	V = 1
Y:
	if T != 0 {
		goto Z
	}
	W = V
aa:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+116))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+40)))
	if cv&8 != 0 {
		l = W
		goto d
	}
	l = W
d:
	if l != 0 {
		goto ab
	}
g:
	Fn14959(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2207, 8807080)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	X = 0
	Fn13931(m, l0, 47, 108, X, X)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	b = X
	goto b
ac:
	at = ar
	O = l0 + 632
ad:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if b9 != c {
		goto ae
	}
	Fn14959(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2192, 8807080)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	P = 0
	Fn13931(m, l0, 47, 108, P, P)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	b = P
	goto b
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if ar == 0 {
		goto k
	}
	goto ac
ae:
	au = at - 1
	if au != 0 {
		at = au
		O = O + 2
		goto ad
	}
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23321594
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	goto c
R:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+400))
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+396))
	*(*int32)(unsafe.Add(a, uint32(k))) = cg
	goto c
ab:
	*(*uint16)(unsafe.Add(a, uint32(l0)+930)) = uint16(c)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if aI != 0 {
		goto af
	}
ag:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = aN
	b = 1
	goto b
T:
	az = ay - 1
	if az != 0 {
		ay = az
		Q = Q + 2
		goto S
	}
	goto g
V:
	aE = aD - 1
	if aE != 0 {
		u = u + 40
		aD = aE
		goto U
	}
	v = R
	goto l
W:
	l = 0
	goto d
X:
	cr = Fn13973(m, l0, aA, U)
	a = m.M
	V = base.B2i32(cr <= 0)
	goto Y
Z:
	aG = 0
	cs = Fn13973(m, l0, aA, T)
	a = m.M
	if aG <= cs {
		goto ah
	}
	aH = aG
ai:
	W = aH
	goto aa
ah:
	aH = V
	goto ai
af:
	aJ = 0
	w = l0 + 616
	aK = aI
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if aL != 0 {
		goto ak
	}
	Y = aK
al:
	aM = aJ + 1
	if uint32(aM) < uint32(Y) {
		aJ = aM
		w = w + 4
		aK = Y
		goto aj
	}
	goto ag
ak:
	Fn15598(m, aL)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	Y = cA
	goto al
}
func Fn15757(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, af, G, ag, H, ah, I, J, ai, o, aj, K, ak, al, v, n int32
	var am, an, ao, w, ap, L, aq, ar, as, at, p, N, au, k, av, O int32
	var aw, g, ax, ay, az, P, aA, x, Q, aB, R, aC, b, aD, l, aE int32
	var S, aF, q, aG, T, aH, aI, aJ, aK, y, d, aL, U, aM, h, aN int32
	var i, aO, r, aP, s, aQ, aR, z, A, aS, e, aT, c, aU, B, aV int32
	var V, aW, t, aX, aY, C, aZ, a0, a1, a2, a3, f, a4, a5, j, a6 int32
	var W, a7, X, a8, u, a9, Y, ba, bb, D, Z, bc, aa, bd, ab, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, ac, br, bs, bt int32
	var bu, ad, E, bv, bw, bx, by, bz, bA, ae int32
	var bB, bC, bD int64
	_ = an
	F = Fn16041(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	if F == 0 {
		goto h
	}
	G = Fn15763(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	I = 0
l:
	if I == 0 {
		goto h
	}
	J = Fn16225(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
	if J == 0 {
		goto b
	}
	o = Fn15839(m, 8, 8983752, 32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
n:
	v = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = v
	if v == 0 {
		goto b
	}
	n = Fn15839(m, 44, 8987293, 448)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if n == 0 {
		p = 0
		goto i
	}
	an = Fn15816(m, 262144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = Fn15852(m, 23543608, 8987293, 461)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	if w != 0 {
		goto p
	}
q:
	Fn15841(m, w, 8987293, 476)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15841(m, n, 8987293, 478)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p
	if p == 0 {
		goto b
	}
	N = Fn16225(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = N
	if N == 0 {
		goto b
	}
	k = Fn15838(m, 8, 8972736, 775)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if k != 0 {
		goto r
	}
s:
	x = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = x
	if x == 0 {
		goto b
	}
	Q = Fn16225(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = Q
	if Q == 0 {
		goto b
	}
	R = Fn16225(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = R
	if R == 0 {
		goto b
	}
	b = Fn15839(m, 40, 8984816, 311)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	l = Fn16447(m, 10127)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if l != 0 {
		goto u
	}
v:
	if l != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l == 0 {
		goto e
	}
	S = Fn16041(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	if S == 0 {
		goto e
	}
	q = Fn16444(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if q != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if q == 0 {
		goto e
	}
	T = Fn16041(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	if T != 0 {
		goto A
	}
e:
	Fn15970(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	y = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = y
	if y == 0 {
		goto b
	}
	d = Fn15839(m, 28, 8983182, 98)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if d != 0 {
		goto C
	}
D:
	z = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = z
	if z == 0 {
		goto b
	}
	A = 0
	aS = m.G0
	e = aS - 32
	m.G0 = e
	bB = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(e))) = bB
	aT = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT
	bC = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	c = Fn15839(m, 20, 8978862, 554)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if c == 0 {
		f = A
		goto f
	}
	B = Fn16041(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if B == 0 {
		goto g
	}
	V = Fn15775(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	if V == 0 {
		goto g
	}
	t = Fn16444(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if t != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t == 0 {
		goto g
	}
	f = c
f:
	m.G0 = e + 32
	if f != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = f
	if f == 0 {
		goto b
	}
	j = Fn15732(m, 10280, 10281)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if j != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = j
	if j == 0 {
		goto b
	}
	W = Fn15839(m, 8, 8972464, 143)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = W
	if W == 0 {
		goto b
	}
	X = Fn15839(m, 28, 8984770, 32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = X
	if X == 0 {
		goto b
	}
	u = Fn15839(m, 8, 8983602, 273)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if u != 0 {
		goto L
	}
M:
	D = 0
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = D
	if D == 0 {
		goto b
	}
	Z = Fn15839(m, 8, 8984746, 38)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = Z
	if Z == 0 {
		goto b
	}
	aa = Fn15839(m, 4, 8984792, 24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aa
	if aa == 0 {
		goto b
	}
	ab = Fn15839(m, 44, 8985801, 39)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ab
	if ab == 0 {
		goto b
	}
	bf = Fn16264(m, l0, 8615271, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto c
	}
	bh = Fn16264(m, l0, 8670099, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto c
	}
	bj = Fn16264(m, l0, 8522786, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto c
	}
	bl = Fn16264(m, l0, 8436624, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto c
	}
	bn = Fn16264(m, l0, 8436948, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto c
	}
	bp = Fn16264(m, l0, 8802267, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto c
	}
	ac = 1
	br = Fn16268(m, l0, 8537793, ac)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 1 {
		goto c
	}
	bt = Fn16268(m, l0, 8633733, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 2 {
		ad = ac
		goto O
	}
c:
	ad = 0
O:
	if ad == 0 {
		goto b
	}
	E = Fn16447(m, 10063)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if E != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = E
	return 1
a:
	return 0
j:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16043(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ae = 0
	base.MemoryFill(m, l0, ae, int32(164))
	return ae
h:
	Fn15756(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto j
k:
	H = Fn16041(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = base.B2i32(H != 0)
	goto l
b:
	Fn15756(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn15804(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto j
m:
	K = Fn16041(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		v = o
		goto o
	}
	Fn15841(m, o, 8983752, 39)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto n
p:
	L = Fn16041(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		p = n
		goto i
	}
	Fn16043(m, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto q
r:
	O = Fn16041(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto R
	}
	P = 782
S:
	Fn15841(m, k, 8972736, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto s
R:
	g = Fn15732(m, 9734, 9735)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	if g != 0 {
		x = k
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn16043(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = 789
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9739
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 9738
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9736
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9737
	goto U
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	aK = aJ | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aK)
	y = b
	goto B
u:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 10128
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10123
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 10125
	goto z
C:
	U = Fn16041(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	h = Fn15732(m, 10311, 10312)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if h != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	i = Fn15732(m, 10311, 10312)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if i != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	r = Fn16444(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if r != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	s = Fn16444(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if s != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	if U == 0 {
		goto d
	}
	if r == 0 {
		goto d
	}
	if s == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	z = d
	goto E
V:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 10316
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 10315
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 10313
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 10314
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 10316
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 10315
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 10313
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 10314
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 10317
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 10317
	goto ac
d:
	Fn16262(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto D
g:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY&1 != 0 {
		f = A
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto ad
	}
ae:
	Fn16460(m, C, 10080)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15778(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn16043(m, B)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15841(m, c, 8978862, 583)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = A
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 10079
	goto G
ad:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 10079
	goto ae
H:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a5 = a4 | 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a5)
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 10285
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 10284
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 10282
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 10283
	goto K
L:
	Y = Fn16041(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		D = u
		goto N
	}
	Fn15841(m, u, 8983602, 280)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 10064
	goto Q
}
func Fn16365(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c4, c5, c6, c7, c8, c9, da, bg, db, dc, bh, dd, G, l, ai int32
	var aj, ak, de, bi, df, al, H, bj, bk, bl, am, bm, bn, an, ao, bo int32
	var bp, ap, aq, bq, ar, as, br, at, au, bs, bt, bu, bv, bw, bx, by int32
	var bz, dg, av, bA, bB, aw, bC, ax, ay, bD, az, aA, bE, aB, aC, bF int32
	var bG, n, bH, aD, dh, di, bI, dj, f, b, dk, c, dl, o, dm, i int32
	var dn, g, do, dp, e, dq, dr, ds, bJ, dt, aE, bK, du, dv, dw, dx int32
	var aF, dy, dz, bL, dA, bM, bN, dB, dC, dD, bO, dE, dF, aG, dG, bP int32
	var dH, dI, dJ, dK, dL, aH, dM, bQ, dN, dO, dP, dQ, dR, aI, dS, aJ int32
	var bR, p, aK, I, dT, dU, dV, J, dW, dX, dY, dZ, d0, aL, d1, aM int32
	var bS, bT, d2, d3, d4, d5, q, aN, K, d6, d7, d8, L, d9, ea, eb int32
	var bU, r, bV, bW, aO, N, ec, s, bX, bY, bZ, ed, ee, aP, aQ, b0 int32
	var b1, b2, b3, b4, O, P, ef, b5, eg, b6, b7, eh, b8, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, t, aR, Q, eu, ev, ew, R int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, b9, eG, eH, eI, eJ, ca, eK int32
	var eL, eM, eN, aS, eO, eP, aT, eQ, u, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, v, cb, cc, aU, S, e0, w, cd, ce, cf, e1, e2, aV, aW int32
	var cg, ch, ci, cj, ck, T, U, e3, e4, aX, e5, cl, e6, e7, e8, e9 int32
	var fa, fb, x, cm, cn, aY, V, fc, y, co, cp, cq, fd, fe, aZ, a0 int32
	var cr, cs, ct, cu, cv, W, X, ff, fg, a1, fh, cw, fi, fj, fk, fl int32
	var z, cx, cy, a2, Y, fm, A, cz, cA, cB, fn, fo, a3, a4, cC, cD int32
	var cE, cF, cG, Z, aa, fp, fq, a5, fr, j, cH, B, a6, ab, fs, ft int32
	var fu, h, fv, fw, fx, fy, fz, fA, C, cI, cJ, a7, ac, fB, D, cK int32
	var cL, cM, fC, fD, a8, a9, cN, cO, cP, cQ, cR, ad, ae, fE, fF, ba int32
	var fG, cS, fH, fI, fJ, fK, E, cT, cU, bb, af, fL, F, cV, cW, cX int32
	var fM, fN, bc, bd, cY, cZ, c0, c1, c2, ag, ah, fO, fP, be, fQ, bf int32
	var c3, d, fR, fS, fT, fU, fV, fW int32
	k = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c4 == k {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c5 == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c6 == 0 {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c7 == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c8 != 0 {
		goto I
	}
d:
	Fn14959(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn14960(m, 8981480, 31, 8820539)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bg = 0
	Fn14961(m, 4, 147, bg, bg)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	return 0
I:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dc != 1 {
		f = k
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bh == 0 {
		goto J
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bh)))
	G = dd
K:
	if 0 < G {
		goto L
	}
M:
	Fn14959(m)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn14960(m, 8981480, 40, 8820539)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bI = 0
	Fn14961(m, 4, 167, bI, bI)
	a = m.M
	dj = m.ExcPending
	if dj == 0 {
		return 0
	}
a:
	return 0
v:
	b = Fn14340(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	c = Fn14340(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	o = Fn14340(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	i = Fn14340(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	g = Fn14340(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Fn14312(m, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	if o == 0 {
		goto c
	}
	if i == 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	if e != 0 {
		goto N
	}
c:
	Fn14959(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn14960(m, 8981480, 54, 8820539)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bJ = 0
	Fn14961(m, 4, 524291, bJ, bJ)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	d = -1
b:
	Fn14339(m, b)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	Fn14339(m, c)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	Fn14339(m, o)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	Fn14339(m, i)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	Fn14339(m, g)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	Fn14316(m, e)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	return d
J:
	G = -1
	goto K
L:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = aj - 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if de&4 != 0 {
		goto O
	}
	if aj == 0 {
		goto P
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(dg+ak<<2)))
	bA = 0
	bB = 16
	aw = int32(uint32(av) >> (uint(bB) % 32))
	if aw != 0 {
		goto Q
	}
	bC = bA
R:
	if aw != 0 {
		goto S
	}
	ax = av
T:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto U
	}
	bD = 0
V:
	if ay != 0 {
		goto W
	}
	az = ax
X:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto Y
	}
	bE = 0
Z:
	if aA != 0 {
		goto aa
	}
	aB = az
ab:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto ac
	}
	bF = 0
ad:
	if aC != 0 {
		goto ae
	}
	bG = aB
af:
	n = ak<<5 | base.B2i32(av != bA) | bC | bD | bE | bF + base.B2i32(1 < uint32(bG))
w:
	if n < 1024 {
		goto ag
	}
	if uint32(n) < 4096 {
		goto ah
	}
	if uint32(n) < 8192 {
		goto ai
	}
	bH = 5
aj:
	aD = bH
x:
	if G+2 <= aD {
		f = G
		goto v
	}
	goto M
O:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < bi {
		goto ak
	}
	by = ai
al:
	if aj != 0 {
		goto am
	}
	bz = 0
an:
	n = bz
	goto w
ak:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	al = df
	H = ak
	bj = ai
	bk = bi
	bl = ai
ao:
	if H != 0 {
		goto ap
	}
	am = -1
aq:
	bm = 0
	bn = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(bn) % 32))
	if ao != 0 {
		goto ar
	}
	bo = bm
as:
	bp = 0
	if ao != 0 {
		goto at
	}
	ap = an
au:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto av
	}
	bq = bp
aw:
	if aq != 0 {
		goto ax
	}
	ar = ap
ay:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto az
	}
	br = 0
aA:
	if as != 0 {
		goto aB
	}
	at = ar
aC:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto aD
	}
	bs = 0
aE:
	if au != 0 {
		goto aF
	}
	bt = at
aG:
	if H != 0 {
		goto aH
	}
	bu = bo | base.B2i32(an != bp) | bq | br | bs + base.B2i32(1 < uint32(bt))
aI:
	bv = (am^-1)&32 + bj + bu
	bw = 1
	bx = bk - bw
	if bx != 0 {
		al = al + 4
		H = H - bw
		bj = bv
		bk = bx
		bl = am
		goto ao
	}
	by = bv
	goto al
ap:
	am = bl
	goto aq
ar:
	bo = bn
	goto as
at:
	ap = ao
	goto au
av:
	bq = 8
	goto aw
ax:
	ar = aq
	goto ay
az:
	br = 4
	goto aA
aB:
	at = as
	goto aC
aD:
	bs = 2
	goto aE
aF:
	bt = au
	goto aG
aH:
	bu = bm
	goto aI
am:
	bz = by
	goto an
P:
	n = 0
	goto w
Q:
	bC = bB
	goto R
S:
	ax = aw
	goto T
U:
	bD = 8
	goto V
W:
	az = ay
	goto X
Y:
	bE = 4
	goto Z
aa:
	aB = aA
	goto ab
ac:
	bF = 2
	goto ad
ae:
	bG = aC
	goto af
ag:
	aD = 2
	goto x
ah:
	aD = 3
	goto x
ai:
	bH = 4
	goto aj
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bK = 0
	du = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if du != 1 {
		aF = bK
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dw != 1 {
		aF = bK
		goto y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = base.B2i32(dx == 0)
y:
	if aF == 0 {
		goto aJ
	}
	Fn14959(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	Fn14960(m, 8981480, 60, 8820539)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bL = 0
	Fn14961(m, 4, 101, bL, bL)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bM = k
aK:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if dB <= 0 {
		goto aL
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bN)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bO = dD & 1
aM:
	if bO == 0 {
		goto aN
	}
	bP = bM
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dI = Fn15161(m, dH, e, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 1 {
		goto aP
	}
	bQ = bP
aQ:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dO = Fn15161(m, dN, e, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO != 1 {
		goto aR
	}
	aJ = bQ
aS:
	if f != 0 {
		goto aT
	}
	bT = aJ
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d4 = Fn14413(m, b, d2, d3, e)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 == 0 {
		goto aV
	}
	if f == 0 {
		goto z
	}
	q = 0
aW:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	K = 0
	if aN == K {
		L = K
		goto l
	}
	if q < 0 {
		L = K
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d6 <= q {
		L = K
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+q<<2)))
	L = d8
l:
	d9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ea = Fn14413(m, b, b, d9, e)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		goto aX
	}
	d = -1
	goto b
aJ:
	bM = 1
	goto aK
aL:
	bO = 0
	goto aM
aN:
	Fn14959(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn14960(m, 8981480, 64, 8820539)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aG = 0
	Fn14961(m, 4, 101, aG, aG)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bP = aG
	goto aO
aP:
	Fn14959(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn14960(m, 8981480, 70, 8820539)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 4, 128, aH, aH)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bQ = aH
	goto aQ
aR:
	Fn14959(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn14960(m, 8981480, 76, 8820539)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	aI = 0
	Fn14961(m, 4, 129, aI, aI)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aJ = aI
	goto aS
aT:
	bR = aJ
	p = k
aY:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = 0
	if aK == I {
		J = I
		goto m
	}
	if p < 0 {
		J = I
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dT <= p {
		J = I
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+p<<2)))
	J = dV
m:
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	dX = Fn15161(m, dW, e, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != 1 {
		goto aZ
	}
	aM = bR
a0:
	bS = p + 1
	if f != bS {
		bR = aM
		p = bS
		goto aY
	}
	bT = aM
	goto aU
aZ:
	Fn14959(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn14960(m, 8981480, 84, 8820539)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 4, 170, aL, aL)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aM = aL
	goto a0
aV:
	d = -1
	goto b
z:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto a1
	}
	bV = 0
a2:
	if bV == 0 {
		goto a3
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO != 0 {
		goto a4
	}
	N = 1
a5:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aO != ec {
		O = N
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bX < s {
		O = N
		goto e
	}
	if aO != 0 {
		goto a6
	}
	bY = -1
a7:
	if s < bX {
		goto A
	}
	if s <= 0 {
		goto a8
	}
	bZ = s<<2 - 4
	ed = *(*int32)(unsafe.Add(a, uint32(b)))
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = bZ + ed
	aQ = ee + bZ
	b0 = s + 1
a9:
	b1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(b2) < uint32(b1) {
		O = N
		goto e
	}
	if uint32(b1) < uint32(b2) {
		goto A
	}
	b3 = 4
	b4 = b0 - 1
	if 2 <= b4 {
		aP = aP - b3
		aQ = aQ - b3
		b0 = b4
		goto a9
	}
	P = 0
n:
	if P != 0 {
		goto ba
	}
	b8 = bT
bb:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ej = Fn14383(m, b, ei, 23344248)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto bc
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	em = Fn14383(m, c, el, 23344248)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto bd
	}
	eo = Fn14413(m, i, b, c, e)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto be
	}
	eq = Fn14397(m, g, b, c, e)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto bf
	}
	es = Fn14329(m, g, 0, i, g, e)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		goto bg
	}
	if f == 0 {
		goto B
	}
	t = 0
bh:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = 0
	if aR == Q {
		R = Q
		goto o
	}
	if t < 0 {
		R = Q
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eu <= t {
		R = Q
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+t<<2)))
	R = ew
o:
	ex = *(*int32)(unsafe.Add(a, uint32(R)))
	ey = Fn14383(m, o, ex, 23344248)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto bi
	}
	eA = Fn14413(m, i, g, o, e)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		goto bj
	}
	eC = Fn14397(m, g, g, o, e)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		goto bk
	}
	eE = Fn14329(m, g, 0, i, g, e)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE != 0 {
		goto bl
	}
	d = -1
	goto b
aX:
	bU = q + 1
	if bU != f {
		q = bU
		goto aW
	}
	goto z
a1:
	bV = b
	goto a2
a3:
	if b != 0 {
		goto bm
	}
	bW = base.B2i32(r != 0)
bn:
	P = bW
	goto n
bm:
	bW = -1
	goto bn
a4:
	N = -1
	goto a5
e:
	P = O
	goto n
a6:
	bY = 1
	goto a7
A:
	O = bY
	goto e
a8:
	P = 0
	goto n
ba:
	Fn14959(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if f != 0 {
		goto bo
	}
	b5 = 105
bp:
	Fn14960(m, 8981480, b5, 8820539)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if f != 0 {
		goto bq
	}
	b6 = 127
br:
	b7 = 0
	Fn14961(m, 4, b6, b7, b7)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b8 = 0
	goto bb
bo:
	b5 = 103
	goto bp
bq:
	b6 = 172
	goto br
bc:
	d = -1
	goto b
bd:
	d = -1
	goto b
be:
	d = -1
	goto b
bf:
	d = -1
	goto b
bg:
	d = -1
	goto b
B:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eI = Fn14391(m, b, eG, eH, g, e)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == 0 {
		goto bs
	}
	ca = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eK != 1 {
		aS = ca
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eM != 1 {
		aS = ca
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = base.B2i32(eN == 0)
C:
	if aS == 0 {
		goto bt
	}
	u = b8
bu:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if eR == 0 {
		j = u
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eS == 0 {
		j = u
		goto f
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if eT == 0 {
		j = u
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eV = Fn14383(m, b, eU, 23344248)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV == 0 {
		goto bv
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eY = Fn14329(m, 0, c, eX, b, e)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto bw
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if v != 0 {
		goto bx
	}
	cb = 0
by:
	if cb == 0 {
		goto bz
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aU != 0 {
		goto bA
	}
	S = 1
bB:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aU != e0 {
		T = S
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cd < w {
		T = S
		goto g
	}
	if aU != 0 {
		goto bC
	}
	ce = -1
bD:
	if w < cd {
		goto D
	}
	if w <= 0 {
		goto bE
	}
	cf = w<<2 - 4
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = cf + e1
	aW = e2 + cf
	cg = w + 1
bF:
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	ci = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(ci) < uint32(ch) {
		T = S
		goto g
	}
	if uint32(ch) < uint32(ci) {
		goto D
	}
	cj = 4
	ck = cg - 1
	if 2 <= ck {
		aV = aV - cj
		aW = aW - cj
		cg = ck
		goto bF
	}
	U = 0
p:
	if U != 0 {
		goto bG
	}
	cl = u
bH:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e7 = Fn14383(m, b, e6, 23344248)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		goto bI
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fa = Fn14329(m, 0, c, e9, b, e)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		goto bJ
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto bK
	}
	cm = 0
bL:
	if cm == 0 {
		goto bM
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY != 0 {
		goto bN
	}
	V = 1
bO:
	fc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aY != fc {
		W = V
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if co < y {
		W = V
		goto h
	}
	if aY != 0 {
		goto bP
	}
	cp = -1
bQ:
	if y < co {
		goto E
	}
	if y <= 0 {
		goto bR
	}
	cq = y<<2 - 4
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	fe = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = cq + fd
	a0 = fe + cq
	cr = y + 1
bS:
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ct = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(ct) < uint32(cs) {
		W = V
		goto h
	}
	if uint32(cs) < uint32(ct) {
		goto E
	}
	cu = 4
	cv = cr - 1
	if 2 <= cv {
		aZ = aZ - cu
		a0 = a0 - cu
		cr = cv
		goto bS
	}
	X = 0
q:
	if X != 0 {
		goto bT
	}
	cw = cl
bU:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fk = Fn14396(m, b, fi, fj, e)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk == 0 {
		goto bV
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if z != 0 {
		goto bW
	}
	cx = 0
bX:
	if cx == 0 {
		goto bY
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a2 != 0 {
		goto bZ
	}
	Y = 1
b0:
	fm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a2 != fm {
		Z = Y
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cz < A {
		Z = Y
		goto i
	}
	if a2 != 0 {
		goto b1
	}
	cA = -1
b2:
	if A < cz {
		goto F
	}
	if A <= 0 {
		goto b3
	}
	cB = A<<2 - 4
	fn = *(*int32)(unsafe.Add(a, uint32(b)))
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	a3 = cB + fn
	a4 = fo + cB
	cC = A + 1
b4:
	cD = *(*int32)(unsafe.Add(a, uint32(a3)))
	cE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(cE) < uint32(cD) {
		Z = Y
		goto i
	}
	if uint32(cD) < uint32(cE) {
		goto F
	}
	cF = 4
	cG = cC - 1
	if 2 <= cG {
		a3 = a3 - cF
		a4 = a4 - cF
		cC = cG
		goto b4
	}
	aa = 0
r:
	if aa == 0 {
		j = cw
		goto f
	}
	Fn14959(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn14960(m, 8981480, 196, 8820539)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	a5 = 0
	Fn14961(m, 4, 126, a5, a5)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	j = a5
f:
	if f == 0 {
		d = j
		goto b
	}
	cH = j
	B = k
b5:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ab = 0
	if a6 == ab {
		h = ab
		goto s
	}
	if B < 0 {
		h = ab
		goto s
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fs <= B {
		h = ab
		goto s
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+B<<2)))
	h = fu
s:
	fv = *(*int32)(unsafe.Add(a, uint32(h)))
	fw = Fn14383(m, b, fv, 23344248)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw == 0 {
		goto b6
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fz = Fn14329(m, 0, c, fy, b, e)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fz == 0 {
		goto b7
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if C != 0 {
		goto b8
	}
	cI = 0
b9:
	if cI == 0 {
		goto ca
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 != 0 {
		goto cb
	}
	ac = 1
cc:
	fB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a7 != fB {
		ad = ac
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cK < D {
		ad = ac
		goto j
	}
	if a7 != 0 {
		goto cd
	}
	cL = -1
ce:
	if D < cK {
		goto G
	}
	if D <= 0 {
		goto cf
	}
	cM = D<<2 - 4
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	fD = *(*int32)(unsafe.Add(a, uint32(C)))
	a8 = cM + fC
	a9 = fD + cM
	cN = D + 1
cg:
	cO = *(*int32)(unsafe.Add(a, uint32(a8)))
	cP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(cP) < uint32(cO) {
		ad = ac
		goto j
	}
	if uint32(cO) < uint32(cP) {
		goto G
	}
	cQ = 4
	cR = cN - 1
	if 2 <= cR {
		a8 = a8 - cQ
		a9 = a9 - cQ
		cN = cR
		goto cg
	}
	ae = 0
t:
	if ae != 0 {
		goto ch
	}
	cS = cH
ci:
	fH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	fJ = Fn14396(m, b, fH, fI, e)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ == 0 {
		goto cj
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E != 0 {
		goto ck
	}
	cT = 0
cl:
	if cT == 0 {
		goto cm
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bb != 0 {
		goto cn
	}
	af = 1
co:
	fL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bb != fL {
		ag = af
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cV < F {
		ag = af
		goto k
	}
	if bb != 0 {
		goto cp
	}
	cW = -1
cq:
	if F < cV {
		goto H
	}
	if F <= 0 {
		goto cr
	}
	cX = F<<2 - 4
	fM = *(*int32)(unsafe.Add(a, uint32(b)))
	fN = *(*int32)(unsafe.Add(a, uint32(E)))
	bc = cX + fM
	bd = fN + cX
	cY = F + 1
cs:
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(c0) < uint32(cZ) {
		ag = af
		goto k
	}
	if uint32(cZ) < uint32(c0) {
		goto H
	}
	c1 = 4
	c2 = cY - 1
	if 2 <= c2 {
		bc = bc - c1
		bd = bd - c1
		cY = c2
		goto cs
	}
	ah = 0
u:
	if ah != 0 {
		goto ct
	}
	bf = cS
cu:
	c3 = B + 1
	if f != c3 {
		cH = bf
		B = c3
		goto b5
	}
	d = bf
	goto b
bi:
	d = -1
	goto b
bj:
	d = -1
	goto b
bk:
	d = -1
	goto b
bl:
	b9 = t + 1
	if f == b9 {
		goto B
	}
	t = b9
	goto bh
bs:
	d = -1
	goto b
bt:
	Fn14959(m)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	Fn14960(m, 8981480, 157, 8820539)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aT = 0
	Fn14961(m, 4, 123, aT, aT)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	u = aT
	goto bu
bv:
	d = -1
	goto b
bw:
	d = -1
	goto b
bx:
	cb = c
	goto by
bz:
	if c != 0 {
		goto cv
	}
	cc = base.B2i32(v != 0)
cw:
	U = cc
	goto p
cv:
	cc = -1
	goto cw
bA:
	S = -1
	goto bB
g:
	U = T
	goto p
bC:
	ce = 1
	goto bD
D:
	T = ce
	goto g
bE:
	U = 0
	goto p
bG:
	Fn14959(m)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	Fn14960(m, 8981480, 172, 8820539)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aX = 0
	Fn14961(m, 4, 124, aX, aX)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cl = aX
	goto bH
bI:
	d = -1
	goto b
bJ:
	d = -1
	goto b
bK:
	cm = c
	goto bL
bM:
	if c != 0 {
		goto cx
	}
	cn = base.B2i32(x != 0)
cy:
	X = cn
	goto q
cx:
	cn = -1
	goto cy
bN:
	V = -1
	goto bO
h:
	X = W
	goto q
bP:
	cp = 1
	goto bQ
E:
	W = cp
	goto h
bR:
	X = 0
	goto q
bT:
	Fn14959(m)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	Fn14960(m, 8981480, 186, 8820539)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	a1 = 0
	Fn14961(m, 4, 125, a1, a1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cw = a1
	goto bU
bV:
	d = -1
	goto b
bW:
	cx = b
	goto bX
bY:
	if b != 0 {
		goto cz
	}
	cy = base.B2i32(z != 0)
cA:
	aa = cy
	goto r
cz:
	cy = -1
	goto cA
bZ:
	Y = -1
	goto b0
i:
	aa = Z
	goto r
b1:
	cA = 1
	goto b2
F:
	Z = cA
	goto i
b3:
	aa = 0
	goto r
b6:
	d = -1
	goto b
b7:
	d = -1
	goto b
b8:
	cI = c
	goto b9
ca:
	if c != 0 {
		goto cB
	}
	cJ = base.B2i32(C != 0)
cC:
	ae = cJ
	goto t
cB:
	cJ = -1
	goto cC
cb:
	ac = -1
	goto cc
j:
	ae = ad
	goto t
cd:
	cL = 1
	goto ce
G:
	ad = cL
	goto j
cf:
	ae = 0
	goto t
ch:
	Fn14959(m)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Fn14960(m, 8981480, 213, 8820539)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ba = 0
	Fn14961(m, 4, 169, ba, ba)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cS = ba
	goto ci
cj:
	d = -1
	goto b
ck:
	cT = b
	goto cl
cm:
	if b != 0 {
		goto cD
	}
	cU = base.B2i32(E != 0)
cE:
	ah = cU
	goto u
cD:
	cU = -1
	goto cE
cn:
	af = -1
	goto co
k:
	ah = ag
	goto u
cp:
	cW = 1
	goto cq
H:
	ag = cW
	goto k
cr:
	ah = 0
	goto u
ct:
	Fn14959(m)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn14960(m, 8981480, 222, 8820539)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	be = 0
	Fn14961(m, 4, 168, be, be)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	bf = be
	goto cu
}
func Fn17567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, aw, g, U, h, l, b, n, o, r, s, t, p, q, u, v int32
	var ax, ay, az, V, aA, W, aB, aC, X, Y, aD, G, aE, aF, aG, Z int32
	var aa, aH, H, C, aI, aJ, aK, w, x, y, c, d, e, z, A, i int32
	var j, ab, ac, aL, aM, aN, aO, I, aP, ad, aQ, aR, aS, J, aT, aU int32
	var aV, aW, aX, K, aY, L, aZ, a0, N, a1, a2, a3, a4, a5, a6, O int32
	var a7, ae, a8, a9, ba, af, D, bb, P, ag, ah, bc, bd, be, bf, Q int32
	var bg, ai, aj, B, ak, bh, bi, bj, al, am, an, ao, bk, bl, bm, bn int32
	var ap, bo, aq, E, bp, bq, R, br, F, ar, bs, S, as, bt, at, bu int32
	var bv, bw, bx, by, bz, T, au, bA, bB, av, bC, f int32
	var bD, bE int64
	k = 0
	aw = m.G0
	g = aw - 16
	m.G0 = g
	if l0 == k {
		goto n
	}
	if l1 == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == 0 {
		goto f
	}
	h = l1
	l = k
	b = U
	n = k
	o = k
	r = k
	s = k
	t = k
	p = k
	q = k
	u = k
	v = k
o:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ax - 105 {
	case 0:
		goto p
	default:
		w = l
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = v
	case 11:
		goto q
	}
c:
	ab = h + 20
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		h = ab
		l = w
		b = ac
		n = x
		o = y
		r = c
		s = d
		t = e
		p = z
		q = A
		u = i
		v = j
		goto o
	}
	if j != 0 {
		goto r
	}
s:
	if i == 0 {
		goto i
	}
	aU = Fn15912(m, i, g+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(L-129) <= 4294967167 {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a2 == L {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a3 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
i:
	if c != 0 {
		goto x
	}
y:
	if d == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bd != 5 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == -1 {
		goto A
	}
	if uint32(B) < 4 {
		E = aj
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = bj - B
	if uint32(al) < 8 {
		E = aj
		goto g
	}
	am = l0 + 53
	if B != 0 {
		goto B
	}
C:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if an&1 != 0 {
		goto D
	}
	ap = an
E:
	bo = ap | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bo)
F:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aq
	E = aq
g:
	if E != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14960(m, 8980292, 334, 8529477)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 57, 103, R, R)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = R
b:
	m.G0 = g + 16
	return f
n:
	f = 0
	goto b
h:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	Fn14959(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn14960(m, 8980292, 322, 8529477)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	av = 0
	Fn14961(m, 57, 108, av, av)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = au
	goto b
f:
	f = 1
	goto b
d:
	w = l
	x = n
	y = o
	c = r
	d = s
	e = t
	z = p
	A = q
	i = u
	j = v
	goto c
e:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8965456, C, 8611301)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	Fn14961(m, 57, 252, 8908320, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = 0
	goto b
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch az - 97 {
	case 0:
		goto G
	default:
		w = l
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = v
		goto c
	case 11:
		goto H
	}
p:
	ay = Fn27948(m, 8685448, b+1)
	a = m.M
	if ay != 0 {
		goto d
	}
	if l == 0 {
		w = h
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = h
		j = v
		goto c
	}
	C = 244
	goto e
H:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aB != 115 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	switch aC - 97 {
	case 0:
		goto I
	default:
		w = l
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = v
		goto c
	case 8:
		goto J
	}
G:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if V != 103 {
		goto K
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	W = aA
L:
	if W != 0 {
		goto d
	}
	if o == 0 {
		w = l
		x = n
		y = h
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = h
		goto c
	}
	C = 259
	goto e
K:
	W = 103 - V
	goto L
J:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aE != 118 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	switch aF - 102 {
	case 0:
		goto M
	default:
		w = l
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = v
		goto c
	case 3:
		goto N
	}
I:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X != 97 {
		goto O
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Y != 100 {
		goto P
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	G = aD
k:
	if G != 0 {
		goto d
	}
	if q == 0 {
		w = l
		x = n
		y = o
		c = h
		d = s
		e = t
		z = p
		A = h
		i = u
		j = v
		goto c
	}
	C = 278
	goto e
O:
	G = 97 - X
	goto k
P:
	G = 100 - Y
	goto k
N:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Z != 110 {
		goto Q
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aa != 118 {
		goto R
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	H = aH
l:
	if H != 0 {
		goto d
	}
	if p == 0 {
		w = l
		x = n
		y = o
		c = r
		d = s
		e = h
		z = h
		A = q
		i = u
		j = v
		goto c
	}
	C = 308
	goto e
M:
	aG = Fn27948(m, 8894818, b+6)
	a = m.M
	if aG != 0 {
		goto d
	}
	if n == 0 {
		w = l
		x = h
		y = o
		c = r
		d = h
		e = t
		z = p
		A = q
		i = u
		j = v
		goto c
	}
	C = 297
	goto e
Q:
	H = 110 - Z
	goto l
R:
	H = 118 - aa
	goto l
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 181
	aL = Fn15926(m, j, g+8, 16, g+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad != 0 {
		goto T
	}
U:
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8980292, 292, 8529477)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 57, 110, J, J)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = J
	goto b
S:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8980292, 288, 8529477)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 57, 103, I, I)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = I
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	goto s
T:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aQ&1 == 0 {
		goto V
	}
	goto U
t:
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8980292, 300, 8529477)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 57, 103, K, K)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	f = K
	goto b
u:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8980292, 304, 8529477)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 57, 109, N, N)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = N
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3
	goto w
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a4 != 5 {
		goto W
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a8 != 13 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(ae)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+186)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0)+181)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 13
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+193)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	af = 8
	D = a9 | ba<<(uint(af)%32)
	if uint32(D) < uint32(af) {
		goto h
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bb&1 != 0 {
		goto X
	}
	if uint32(D) < 24 {
		goto h
	}
	P = D - 24
Y:
	ag = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = 8
	bc = P<<(uint(ah)%32) | int32(uint32(P&65280)>>(uint(ah)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+192)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	goto y
W:
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8980292, 317, 8529477)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 57, 103, O, O)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = O
	goto b
X:
	P = D - 8
	goto Y
j:
	if e == 0 {
		goto f
	}
	F = 0
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar == F {
		f = F
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bs != 5 {
		f = F
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bt&21 != 20 {
		T = as
		goto m
	}
	at = l0 + 53
	if S != 0 {
		goto Z
	}
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	by = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, l0, at, bv)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		T = as
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	T = 1
m:
	if T == 0 {
		f = F
		goto b
	}
	goto f
z:
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8980292, 330, 8529477)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 57, 103, Q, Q)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = Q
	goto b
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak != 0 {
		goto ab
	}
ac:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	bi = bh&231 | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bi)
	goto F
ab:
	base.MemoryCopy(m, l0+53, ai, ak)
	goto ac
B:
	base.MemoryCopy(m, am, ai, B)
	goto C
D:
	ao = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	bl = Fn16293(m, bk, B+am, al, ao)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl <= 0 {
		E = ao
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	ap = bn | 8
	goto E
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, at+bu-S, ar, S)
	goto aa
}
func Fn18610(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var W, a3, a4, a5, a6, a7, a8, a9, ba, X, s, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, bb, bc, bd, be, bf, bg, bh, bi, ah int64
	var bj, b, d, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, c, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, F, t, G, H int32
	var ay, az, aA, aB, u, I, v, w, aC, aD, aE, aF, aG, e, x, f int32
	var J, g, aH, y, K, aI, h, L, z, j, A, N, k, B, O, P int32
	var aJ, Q, l, n, C, R, aK, S, o, p, D, T, U, q, r, E int32
	var V, aL, aM, bY, aN, bZ, aO, b0, aP, b1, aQ, b2, aR, b3, aS, b4 int32
	var aT, b5, aU, b6, aV, b7, aW, b8, aX, b9, aY, ca, aZ, cb, a0, cc int32
	var a1, cd, a2, ce, i, cf int32
	W = 0
	bj = m.G0
	b = bj - 128
	m.G0 = b
	d = l1 + base.I32_wrap_i64(l2)<<7 + -64
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	X = l2 << 1
	if X != W {
		goto b
	}
c:
	Fn15844(m, b, 64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.G0 = b + 128
	return
b:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	c = l1
	ai = bm
	aj = bn
	ak = bo
	al = bs
	am = bq
	an = br
	ao = bt
	ap = bk
	aq = bl
	ar = bp
	as = by
	at = bu
	au = bv
	av = bw
	aw = bx
	ax = bz
	s = W
d:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax ^ bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as ^ bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw ^ bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av ^ bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au ^ bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at ^ bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao ^ bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap ^ bP
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	F = base.I32_wrap_i64(Y)
	t = base.I32_wrap_i64(ae)
	G = bR
	H = bW
	ay = bQ
	az = bV
	aA = base.I32_wrap_i64(af)
	aB = base.I32_wrap_i64(ad)
	u = base.I32_wrap_i64(Z)
	I = base.I32_wrap_i64(ab)
	v = bX
	w = bS
	aC = 10
	aD = base.I32_wrap_i64(ac)
	aE = bT
	aF = base.I32_wrap_i64(aa)
	aG = bU
e:
	e = 7
	x = base.I32_rotl(t+I, e) ^ aA
	f = 9
	J = base.I32_rotl(x+t, f) ^ aD
	g = 13
	aH = base.I32_rotl(J+x, g) ^ I
	y = base.I32_rotl(G+w, e) ^ az
	K = base.I32_rotl(y+w, f) ^ ay
	aI = base.I32_rotl(K+y, g) ^ G
	h = 18
	L = base.I32_rotl(aI+K, h) ^ w
	z = base.I32_rotl(F+u, e) ^ aF
	j = aH ^ base.I32_rotl(L+z, e)
	A = base.I32_rotl(H+v, e) ^ aG
	N = base.I32_rotl(A+v, f) ^ aE
	k = base.I32_rotl(j+L, f) ^ N
	B = base.I32_rotl(k+j, g) ^ z
	O = base.I32_rotl(B+k, h) ^ L
	P = base.I32_rotl(z+u, f) ^ aB
	aJ = base.I32_rotl(z+P, g) ^ F
	Q = base.I32_rotl(aJ+P, h) ^ u
	l = aI ^ base.I32_rotl(Q+A, e)
	n = base.I32_rotl(l+Q, f) ^ J
	C = base.I32_rotl(n+l, g) ^ A
	R = base.I32_rotl(C+n, h) ^ Q
	aK = base.I32_rotl(A+N, g) ^ H
	S = base.I32_rotl(N+aK, h) ^ v
	o = aJ ^ base.I32_rotl(S+x, e)
	p = base.I32_rotl(o+S, f) ^ K
	D = base.I32_rotl(p+o, g) ^ x
	T = base.I32_rotl(D+p, h) ^ S
	U = base.I32_rotl(J+aH, h) ^ t
	q = base.I32_rotl(y+U, e) ^ aK
	r = base.I32_rotl(q+U, f) ^ P
	E = base.I32_rotl(r+q, g) ^ y
	V = base.I32_rotl(E+r, h) ^ U
	aL = 2
	aM = aC - aL
	if uint32(aL) < uint32(aM) {
		F = o
		t = V
		G = l
		H = q
		ay = p
		az = E
		aA = D
		aB = r
		u = R
		I = j
		v = T
		w = O
		aC = aM
		aD = n
		aE = k
		aF = B
		aG = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = bY + V
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aO = bZ + q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = b0 + r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = b1 + E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = b2 + D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = b3 + T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = b4 + o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = b5 + p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aV = b6 + n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aW = b7 + C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX = b8 + R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aY = b9 + l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aZ = ca + j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0 = cb + k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1 = cc + B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a2 = cd + O
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	Fn15844(m, b - -64, 64)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if base.I32_wrap_i64(s)&1 != 0 {
		goto f
	}
	ag = 0
g:
	i = l0 + base.I32_wrap_i64(int64(uint64(s)>>1)+ag)<<6
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bi
	ah = s + 1
	if ah != X {
		c = c - -64
		ai = a0
		aj = aZ
		ak = aY
		al = aU
		am = aW
		an = aV
		ao = aT
		ap = a2
		aq = a1
		ar = aX
		as = aO
		at = aS
		au = aR
		av = aQ
		aw = aP
		ax = aN
		s = ah
		goto d
	}
	goto c
a:
	return
f:
	ag = l2
	goto g
}
func Fn19948(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, V, W, a2, a3, B, a4, X, a5, e, a6, a7, Y, a8, p, a9 int32
	var q, ba, bb, Z, aa, bc, v, bd, be, ab, ac, k, C, ad, d, r int32
	var bf, bg, bh, D, ae, af, ag, bi, ah, bj, bk, ai, aj, s, E, w int32
	var h, F, bl, bm, bn, f, G, ak, al, bo, l, i, H, am, an, bp int32
	var ao, ap, aq, ar, as, at, I, au, bq, br, bs, n, J, c, K, av int32
	var L, aw, bt, ax, N, ay, az, aA, bu, aB, aC, aD, O, x, aE, y int32
	var aF, bv, bw, bx, by, aG, aH, t, bz, z, bA, aI, P, bB, bC, aJ int32
	var bD, aK, bE, bF, bG, aL, bH, aM, aN, bI, bJ, aO, bK, bL, bM, bN int32
	var aP, bO, aQ, aR, aS, aT, aU, Q, R, bP, aV, bQ, bR, bS, bT, bU int32
	var S, T, aW, o, bV, aX, u, bW, bX, bY, bZ, U, aY, b0, A int32
	var j, g, aZ, a0, a1, b1, b2, b3 int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if V == 2 {
		goto l
	}
	aj = V
m:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if s&17 == 0 {
		goto n
	}
	E = s & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(E)
	if s&1 == 0 {
		f = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	w = E ^ 3
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(w)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	if F != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if bl == 0 {
		goto j
	}
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+41)) = uint8(bm)
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	if s&8 != 0 {
		f = w
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bn != 0 {
		f = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	f = w
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		u = f
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = ak - 1
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bo) <= uint32(al) {
		goto d
	}
	l = G
	i = al
p:
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if H != 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 4001 <= uint32(bp) {
		goto r
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(i)>>3))+12)))
	if int32(uint32(bq)>>(uint(i&7)%32))&1 != 0 {
		u = f
		goto c
	}
d:
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(ak) <= uint32(br) {
		goto s
	}
	if aj == 4 {
		goto t
	}
	aX = f | 8
u:
	u = aX
c:
	bW = u | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bX <= 0 {
		goto v
	}
	bY = Fn19946(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	U = bY
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aY) <= uint32(b0) {
		A = U
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	A = U
g:
	return A
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 0 {
		A = W
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if a2 != 0 {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if a3 == 2 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = Fn20119(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if X == 0 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a6 != 0 {
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if a7 == 4 {
		goto y
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	a8 = *(*int32)(unsafe.Add(a, _consts[75]))
	p = 0
	a9 = m.G0
	q = a9 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ba != 0 {
		k = p
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bb == 0 {
		k = p
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		k = p
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	v = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, Z, 20, q+12)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if v == 12 {
		k = p
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if be != 0 {
		goto z
	}
	ab = v
A:
	if v != 0 {
		goto B
	}
	ac = ab
C:
	k = ac
e:
	m.G0 = q + 16
	if k == 0 {
		goto D
	}
	D = k
E:
	if D != 0 {
		ah = D
		goto F
	}
i:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	ag = Fn20204(m, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ag == 0 {
		goto h
	}
	ah = ag
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn19966(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	return ah
h:
	ai = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(ai)
	aj = ai
	goto m
a:
	return 0
x:
	return 7
y:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1020
	*(*int32)(unsafe.Add(a, uint32(e))) = 23765400
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	goto i
z:
	ab = 1032
	goto A
B:
	ac = v
	goto C
G:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 23765400
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	if r <= 0 {
		goto H
	}
	ae = r
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	goto i
D:
	if Y != 0 {
		goto J
	}
	C = 2054
K:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+188))
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	if Y != 0 {
		goto L
	}
	r = 0
M:
	if r != 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)+24))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, B, ad, d, C, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	D = bg
	goto E
J:
	C = 4126
	goto K
L:
	r = a8
	goto M
H:
	ae = 1020
	goto I
n:
	f = s
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = l0
	goto j
q:
	am = base.I32_div_u_s(i, H)
	an = *(*int32)(unsafe.Add(a, uint32(l+am<<2)+12))
	if an != 0 {
		l = an
		i = i - am*H
		goto p
	}
	goto d
r:
	ao = l + 12
	ap = base.I32_rem_u_s(i, int32(125))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<2)))
	if aq == 0 {
		goto d
	}
	ar = aq
	as = ap
N:
	if ar == i+1 {
		u = f
		goto c
	}
	at = as + 1
	if at != 125 {
		goto O
	}
	I = 0
P:
	au = *(*int32)(unsafe.Add(a, uint32(ao+I<<2)))
	if au != 0 {
		ar = au
		as = I
		goto N
	}
	goto d
O:
	I = at
	goto P
s:
	bs = m.G0
	n = bs - 16
	m.G0 = n
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	av = *(*int32)(unsafe.Add(a, uint32(c)+168))
	L = av - 200
	if L <= 0 {
		t = K
		goto k
	}
	aw = av - 201
	bt = base.I32_div_u_s(aw, int32(200))
	ax = (bt + 1) & 3
	if ax != 0 {
		goto Q
	}
	aD = L
	O = K
R:
	if uint32(aw) < 600 {
		t = O
		goto k
	}
	x = aD - 600
	aE = O
S:
	y = x + J
	aF = 600
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y+aF))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(y+400))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y+200))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aG = aE + bv + bw + bx + by
	aH = 800
	if aH < x+aF {
		x = x - aH
		aE = aG
		goto S
	}
	t = aG
k:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	z = 8
	bA = bz | z
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(bA)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = int32(uint32((P^base.I32_rotr(P, int32(16)))&-16711936)>>(uint(z)%32)) ^ base.I32_rotr(P, z)
	bB = *(*int32)(unsafe.Add(a, uint32(aI)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aJ = m.T0[bC].(func(*base.Module, int32, int32, int32, int64) int32)(m, aI, n+z, 4, a0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aJ != 0 {
		o = aJ
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+168))
	a1 = a0 + 4
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aL = m.T0[bG].(func(*base.Module, int32, int32, int32, int64) int32)(m, aK, J, bE, a1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aL != 0 {
		o = aL
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	aN = 8
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(aN)%32)) ^ base.I32_rotr(t, aN)
	bI = *(*int32)(unsafe.Add(a, uint32(aM)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aO = m.T0[bJ].(func(*base.Module, int32, int32, int32, int64) int32)(m, aM, n+12, 4, a1+b1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aO != 0 {
		o = aO
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bL + 1
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = b2 + b3 + 8
	bM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aP = Fn20120(m, bM, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aQ <= 0 {
		o = aP
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aS = 0
	aT = aQ
	aU = aS
	Q = 16
	R = aS
T:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aV = bP + Q
	bQ = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if uint32(aR) <= uint32(bQ) {
		goto U
	}
	S = aT
	T = R
V:
	aW = aU + 1
	if aW < S {
		aT = S
		aU = aW
		Q = Q + 48
		R = T
		goto T
	}
	o = aP | T
f:
	m.G0 = n + 16
	if o != 0 {
		A = o
		goto g
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	u = bV
	goto c
Q:
	N = L
	ay = ax
	az = K
W:
	aA = N - 200
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N+J))))
	aB = az + bu
	aC = ay - 1
	if aC != 0 {
		N = aA
		ay = aC
		az = aB
		goto W
	}
	aD = aA
	O = aB
	goto R
U:
	bR = *(*int32)(unsafe.Add(a, uint32(aV)))
	bS = Fn20120(m, bR, aR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	S = bU
	T = bS | R
	goto V
t:
	aX = f
	goto u
v:
	U = 0
	goto w
}
func Fn20554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, as, c, b, j, p, q, at, au, r, av, s, aw, t, I, J int32
	var K, L, u, v, ax, ay, N, az, aA, aB, aC, O, P, Q, R, aD int32
	var aE, aF, w, aG, aH, aI, aJ, aK, S, x, T, U, e, aL, aM, V int32
	var y, W, z, aN, A, X, aO, aP, Y, aQ, aR, Z, f, aa, g, ab int32
	var aS, ac, ad, aT, ae, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, k, af, ag, a6, a7, a8, a9, ba, bb, bc, ah, bd, be, bf, bg int32
	var ai, bh, B, bi, bj, bk, bl, bm, bn, aj, h, bo, bp, bq, br, C int32
	var bs, bt, bu, bv, d, l, bw, bx, by, D, bz, bA, ak, al, E, bB int32
	var am, bC, bD, bE, n, an, ao, ap, bF, F, bG, bH, bI, bJ, i, aq int32
	var G, bK, ar, H, bL int32
	_, _, _ = bt, bC, bH
	o = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	if l1 == o {
		goto c
	}
	if b == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = 1
	q = j + p ^ p - p
	switch j - 19 {
	case 0:
		goto k
	default:
		ak = l3
	case 24, 25:
		goto l
	case 26, 27:
		goto m
	case 30:
		goto n
	case 31:
		goto o
	case 32, 33:
		goto p
	case 34, 35, 36, 37, 38, 39:
		f = l3
		aa = q
		goto f
	case 156:
		goto q
	}
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al&536870913 == 536870912 {
		goto s
	}
	if al&268435457 == 268435456 {
		goto b
	}
	ao = base.B2i32(ak != 0)
	ap = Fn20643(m, l0, l1, c+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bG <= F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = bJ + F*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
b:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(G) {
		goto g
	}
	bK = G + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l0+G<<2)+136)) = aq
g:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(H) {
		goto c
	}
	bL = H + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(l0+H<<2)+136)) = ar
c:
	m.G0 = c + 16
	return
o:
	if l3 != 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = by - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = D
	Fn20648(m, l0, l1, l2, D)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn20541(m, b, D)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
n:
	Fn20649(m, l0, l1, l2, 14122, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
p:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = Fn20643(m, l0, bh, c+12)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bj == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl == 0 {
		goto v
	}
	h = 25702520
w:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bo != B {
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bp != 96 {
		goto d
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	br = bq | 128
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(br)
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bs <= C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = bv + C*20
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(l)
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ab == 176 {
		goto y
	}
	ac = ab
z:
	ad = ac & 255
	if ad != 177 {
		goto A
	}
	ae = g
B:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1 < aV {
		ak = f
		goto r
	}
C:
	if f == 128 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aW&4194304 == 0 {
		goto h
	}
	aX = Fn20645(m, l0, l1, c+4, c, c+12, c+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aX
	af = aZ
	ag = a0
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn20644(m, l0, a6, a7, aa, af, ag, l2, f, int32(uint32(a8)>>10)&1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if f != 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+87)))
	if bf != 0 {
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = bg + k*20
G:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bd
	goto b
m:
	if j == 45 {
		goto H
	}
	Z = 54
I:
	f = 128
	aa = Z
	goto f
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if T&532480 == 0 {
		z = x
		goto i
	}
	U = T
	e = x
J:
	if U&524288 != 0 {
		goto K
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aM != 114 {
		z = e
		goto i
	}
	V = e + 12
L:
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if W&532480 != 0 {
		U = W
		e = y
		goto J
	}
	z = y
i:
	aN = base.B2i32(S&255 == 46)
	if S&255 == 46 {
		goto M
	}
	A = 16
N:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	Y = 0
	if aN^base.B2i32(aP != Y) == Y {
		goto O
	}
	Fn20618(m, l0, X, l2, A)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn20618(m, l0, aJ, l2, l3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
l:
	at = m.G0
	m.G0 = at - 32
	au = m.G0
	if au < 0 {
		goto P
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((r-43)&255) {
		u = l1
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn20653(m, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = Fn20653(m, aw)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if I&268435457 != 268435456 {
		goto Q
	}
R:
	if r == 44 {
		goto S
	}
	K = t
T:
	v = K
U:
	ax = m.G0
	m.G0 = ax + 32
	if l1 != v {
		goto V
	}
	N = l1 + 12
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+6)))
	if aA&64 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+6)))
	if aC&64 != 0 {
		goto j
	}
	O = l1 + 16
	P = N
W:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(O)))
	if j == 44 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = aF - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	Fn20618(m, l0, R, w, l3^16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn20554(m, l0, Q, l2, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn20541(m, b, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
P:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = u
	goto U
Y:
	if base.B2i32(I&536870913 != 536870912)&base.B2i32(J&268435457 != 268435456) != 0 {
		u = l1
		goto e
	}
	if r == 44 {
		goto Z
	}
	L = s
aa:
	u = L
	goto e
Q:
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if J&536870913 != 536870912 {
		goto Y
	}
	goto R
S:
	K = s
	goto T
Z:
	L = t
	goto aa
V:
	Fn20554(m, l0, v, l2, l3)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto b
	}
a:
	return
j:
	O = N
	P = l1 + 16
	goto W
X:
	Fn20554(m, l0, R, l2, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn20554(m, l0, Q, l2, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
K:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	V = aL + 8
	goto L
M:
	A = 0
	goto N
O:
	Fn20554(m, l0, X, l2, A)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
H:
	Z = 53
	goto I
y:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ac = aS
	goto z
A:
	if ad != 139 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ae = aT
	goto B
h:
	a1 = Fn20643(m, l0, g, c+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = Fn20643(m, l0, a3, c+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	k = 0
	af = a1
	ag = a4
	goto D
E:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+87)))
	if bb != 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = bc + k*20
ac:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = l2
	goto b
ab:
	ah = 25702520
	goto ac
F:
	ai = 25702520
	goto G
v:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aj = 20
	h = bm + bn*aj - aj
	goto w
x:
	bt = Fn20060(m, b, q, B, l2, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
u:
	Fn20648(m, l0, l1, l2, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bB <= E) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
		bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
		n = bE + E*20
		an = 0
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = an
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = an
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(n))) = 9
		goto b
	}
	am = 0
	bC = Fn20060(m, b, 9, am, l2, am)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
t:
	bH = Fn20060(m, b, 17, ap, l2, ao)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var j, aq, h, u, P, ar, as, at, au, av, aw, e, Q, y, ax, R int32
	var ay, az, aA, z, k, aB, B, C, S, T, aC, aD, U, aE, aF, aG int32
	var aH, V, aI, D, aJ, l, f, aK, W, aL, aM, E, aN, aO, aP, X int32
	var aQ, Y, aR, A, aS, aT, aU, aV, c, aW, Z, aX, aY, aZ, b, a0 int32
	var aa, a1, a2, a3, F, ab, G, ac, a4, ad, a5, a6, a7, H, a8, n int32
	var g, a9, ae, ba, bb, I, bc, bd, be, af, bf, ag, bg, i, bh, d int32
	var bi, ah, bj, bk, J, bl, ai, aj, K, bm, ak, bn, L, bo, bp, v int32
	var bq, br, o, bs, bt, bu, w, al, bv, am, N, bw, bx, by, bz, x int32
	var an, bA, bB, ao, bC, bD, bE, ap int32
	var p, q, r, s, t, O int64
	_, _ = bs, bx
	j = 0
	aq = m.G0
	h = aq - 48
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P == j {
		goto l
	}
	e = P
m:
	if 0 <= l7 {
		k = j
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if ax <= y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = y + 1
	aA = *(*int32)(unsafe.Add(a, uint32(e)+104))
	z = aA + y*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z))) = 60
	k = y
c:
	aB = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if 0 < aB {
		goto o
	}
	A = j
p:
	if l7 <= 0 {
		o = A
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l2 != aS {
		o = A
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if aT&128 != 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19876(m, aV, 53)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = Fn19876(m, u, 53)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if b != 0 {
		goto t
	}
u:
	a2 = Fn20420(m, l0, 53, c, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	v = a2
b:
	bq = Fn20455(m, l0, A, v)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	o = bq
d:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	bs = Fn20489(m, h+12, o)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bu != 0 {
		goto e
	}
	w = 0
	al = Fn20539(m, l0, l1, o, w, w, w, w, w)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if bw <= N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = N + 1
	bz = *(*int32)(unsafe.Add(a, uint32(e)+104))
	x = bz + N*20
	an = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(x))) = 160
w:
	if al == 0 {
		goto e
	}
	Fn20550(m, al)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
e:
	if o != 0 {
		goto x
	}
y:
	if k == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if ao-1 == k {
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+87)))
	if bD != 0 {
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ap = bE + k*20
B:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
f:
	m.G0 = h + 48
	return
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ar != 0 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(u)+80)))
	if as&8 != 0 {
		goto g
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	au = at | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(au)
g:
	av = Fn20048(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		e = av
		goto m
	}
a:
	return
n:
	R = 0
	ay = Fn20060(m, e, 60, Q, R, R)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = ay
	goto c
o:
	B = j
	C = l5
	S = j
	T = j
C:
	if l3 != 0 {
		goto D
	}
	U = 65535
E:
	aE = Fn20778(m, l0, l2, l6, base.I32_extend16_s(U))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if l5 != 0 {
		goto F
	}
	V = l4 + 36
G:
	aI = int32(*(*int16)(unsafe.Add(a, uint32(V))))
	D = *(*int32)(unsafe.Add(a, uint32(aH+aI*12)))
	if D != 0 {
		goto H
	}
	l = 0
I:
	f = Fn19876(m, u, base.I64_extend_i32_u(l+53))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if f != 0 {
		goto J
	}
K:
	aO = Fn20420(m, l0, 54, aE, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	X = Fn20455(m, l0, S, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Y = T + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if Y < aR {
		B = B + 2
		C = C + 4
		S = X
		T = Y
		goto C
	}
	A = X
	goto p
D:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+B))))
	U = aD
	goto E
F:
	V = C
	goto G
H:
	aJ = Fn27955(m, D)
	a = m.M
	l = aJ & 1073741823
	goto I
J:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(f))) = p
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = p
	W = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p
	aL = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+34)) = uint16(aL)
	aM = 60
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aM)
	E = f + 52
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	if l == W {
		goto h
	}
	if l == 0 {
		goto h
	}
	base.MemoryCopy(m, E, D, l)
h:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l+E))) = uint8(aN)
	goto K
i:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn19876(m, bh, 52)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if d != 0 {
		goto L
	}
	L = 0
	if i == L {
		v = L
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, bo, i)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	v = L
	goto b
M:
	F = 0
	ab = F
	G = F
	ac = F
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(a4+G))))
	a5 = Fn20778(m, l0, l2, l6, ad)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = *(*int32)(unsafe.Add(a, uint32(a7+ad*12)))
	if H != 0 {
		goto O
	}
	n = 0
P:
	g = Fn19876(m, u, base.I64_extend_i32_u(n+53))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if g != 0 {
		goto Q
	}
R:
	bd = Fn20420(m, l0, 45, a5, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	af = Fn20455(m, l0, ab, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ag = ac + 1
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+50)))
	if uint32(ag) < uint32(bg) {
		ab = af
		G = G + 2
		ac = ag
		goto N
	}
	i = af
	goto i
q:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+50)))
	if aU != 0 {
		goto M
	}
	i = 0
	goto i
r:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(Z)
	aX = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	aY = 17584
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aY)
	goto s
t:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aa)
	a1 = 168
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	goto u
O:
	a8 = Fn27955(m, H)
	a = m.M
	n = a8 & 1073741823
	goto P
Q:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(g))) = s
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = s
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = s
	ba = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+34)) = uint16(ba)
	bb = 60
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bb)
	I = g + 52
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	if n == ae {
		goto j
	}
	if n == 0 {
		goto j
	}
	base.MemoryCopy(m, I, H, n)
j:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(n+I))) = uint8(bc)
	goto R
L:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	bj = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(bj)
	bk = 19
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bk)
	J = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	if i == ah {
		K = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bl & 4194824
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ai <= 0 {
		K = J
		goto k
	}
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	K = aj
k:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+132))
	if K <= ak {
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	Fn19917(m, l0, 9242617, h)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	v = d
	goto b
v:
	bx = Fn20060(m, e, 160, am, l7, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto w
x:
	Fn19857(m, u, o)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = k
	goto f
A:
	ap = 25702520
	goto B
}
func Fn21525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, bF, b, ai, bG, aj, bH, ak, al, am, bI, an, bJ, o, ao, bK int32
	var h, bL, ap, bM, bN, bO, aq, bP, bQ, ar, bR, bS, as, bT, bU, at int32
	var bV, bW, p, bX, au, bY, q, i, bZ, b0, r, b1, j, av, s, aw int32
	var l, ax, b2, t, B, b3, ay, u, C, G, H, az, I, J, K, L int32
	var N, b4, aA, aB, aC, O, aD, aE, aF, v, b5, b6, aG, b7, aH, aI int32
	var b8, aJ, b9, aK, ca, c, cb, cc, aL, cd, ce, aM, aN, cf, aO, cg int32
	var aP, aQ, ch, aR, f, d, w, ci, x, aS, P, Q, aT, cj, ck, cl int32
	var aU, aV, aW, aX, cm, R, y, D, aY, S, T, aZ, cn, co, cp, a0 int32
	var a1, a2, a3, cq, U, cr, cs, ct, V, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, a4, z, a5, A, a6, W, X, a7, cD, cE, cF, a8, a9, ba int32
	var bb, cG, Y, cH, e, cI, cJ, cK, cL, cM, cN, cO, cP, bc, cQ, cR int32
	var bd, cS, cT, cU, cV, cW, E, be, bf, bg, cX, bh, bi, bj, cY, cZ int32
	var Z, bk, bl, c0, aa, ab, bm, c1, bn, ac, bo, c2, c3, bp, c4, c5 int32
	var bq, c6, c7, c8, c9, da, db, dc, n, F, br, bs, bt, dd, bu, bv int32
	var bw, de, df, ad, bx, by, dg, ae, af, bz, dh, bA, ag, ah, di, dj int32
	var dk, dl, bB, dm, dn, do, bC, dp, dq, dr, bD, ds, dt, du, dv, dw int32
	var g int32
	var bE int64
	k = 0
	bF = m.G0
	b = bF - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	ai = 1
	if l2 == ai {
		q = ai
		i = k
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+1584))
	*(*int32)(unsafe.Add(a, uint32(l0)+1584)) = bG + 1
	switch l2 - 2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		q = l2
		i = k
	}
g:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	switch bZ - 401 {
	case 0, 6:
		C = k
		goto G
	default:
	}
	r = 0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 25 < uint32((b1&223-65)&255) {
		u = r
		goto h
	}
	j = 2
H:
	av = l1 + j
	s = int32(*(*uint8)(unsafe.Add(a, uint32(av-1))))
	if s == 0 {
		u = r
		goto h
	}
	if uint32((s-48)&255) < 10 {
		goto n
	}
	if uint32((s&-33-65)&255) < 26 {
		goto n
	}
	aw = s - 43
	if 3 < uint32(aw) {
		goto o
	}
	if aw == 1 {
		goto o
	}
n:
	if j != 40 {
		goto I
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	t = 40
	B = b2
k:
	if B != 58 {
		u = r
		goto h
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t)+1)))
	if r&base.B2i32(b3 != 47) != 0 {
		goto J
	}
	ay = t
K:
	u = ay
h:
	C = base.B2i32(u != 0)
G:
	G = l0 + 1904
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	az = 1
	switch q - az {
	case 0:
		aA = 8
		aB = 0
		aC = H
		O = G
		aD = i
		aE = az
		aF = C
		goto L
	default:
		I = H
		J = G
		K = i
		L = 2048
		N = C
	case 2:
		goto M
	}
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	aA = int32(uint32(b4)>>4)&16 | L
	aB = 1
	aC = I
	O = J
	aD = K
	aE = 0
	aF = N
L:
	v = Fn21952(m, aC, 0, l1, aA)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if v != 0 {
		goto N
	}
	c = Fn21947(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if c == 0 {
		goto O
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	aL = Fn21952(m, c, 0, cc, 2176)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aL == 0 {
		goto P
	}
	aO = aL
Q:
	Fn21948(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aP = 3
	aQ = aO - 5
	if uint32(aQ) <= uint32(aP) {
		goto R
	}
	aR = aP
S:
	g = aR
c:
	m.G0 = b + 48
	return g
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	I = b0
	J = l0 + 1904
	K = k
	L = 2048
	N = k
	goto p
l:
	g = 27
	goto c
F:
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1004)))
	if aj == -1 {
		goto T
	}
	ak = 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2072)))
	if aj <= al {
		q = ak
		i = ak
		goto g
	}
	am = al
U:
	bI = am + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2072)) = uint16(bI)
	an = 3
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bJ&2 == 0 {
		goto V
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	ao = l0 + 1932
	Fn21462(m, ao)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	h = Fn21947(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	ap = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	bN = Fn21952(m, h, ap, bM, ap)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		p = o
		goto i
	}
	aq = 0
	bP = Fn21952(m, h, 9, aq, aq)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		p = o
		goto i
	}
	ar = 0
	bR = Fn21952(m, h, 2, ar, ar)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		p = o
		goto i
	}
	as = 0
	bT = Fn21952(m, h, 3, as, as)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		p = o
		goto i
	}
	at = 0
	bV = Fn21950(m, h, at, b+40, at)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	p = base.B2i32(bV == 0)
i:
	Fn21948(m, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if p == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au == 0 {
		goto l
	}
	Fn21463(m, ao, au, 14618)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	q = an
	i = 0
	goto g
T:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2072)))
	am = bH
	goto U
V:
	q = an
	i = 0
	goto g
a:
	return 0
o:
	t = j - 1
	B = s
	goto k
I:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if l == 0 {
		u = r
		goto h
	}
	if uint32((l-48)&255) < 10 {
		goto q
	}
	if uint32((l&-33-65)&255) < 26 {
		goto q
	}
	ax = l - 43
	if 3 < uint32(ax) {
		t = j
		B = l
		goto k
	}
	if ax == 1 {
		t = j
		B = l
		goto k
	}
q:
	j = j + 2
	goto H
J:
	ay = 0
	goto K
M:
	I = H
	J = G
	K = i
	L = 2176
	N = C
	goto p
m:
	if aE != 0 {
		goto W
	}
	if aF != 0 {
		goto X
	}
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn21463(m, l0+1920, cO, 14618)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bc = Fn21778(m, l0+120, l0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cR&8 == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bd != 0 {
		goto Z
	}
aa:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	Fn21450(m, l0, 9264945, b+16)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
r:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1028)))
	if cV != 3 {
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if cW&4 != 0 {
		goto e
	}
	E = l0 + 780
	be = 28
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+62)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[76]))))
	bi = bh & be
	bj = *(*int32)(unsafe.Add(a, uint32(bg+bi<<2)))
	if bj == bf {
		goto ab
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Z = bi
	bk = bj
	bl = bf
ac:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cY))))
	if c0 == be {
		ac = bk
		goto s
	}
	aa = 0
	ab = (Z + 1) & bh
	bm = *(*int32)(unsafe.Add(a, uint32(bg+ab<<2)))
	if bm == aa {
		ac = aa
		goto s
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+cZ))))
	bn = bl + 1
	if uint32(bn&255) <= uint32(c1) {
		Z = ab
		bk = bm
		bl = bn
		goto ac
	}
	ac = aa
s:
	bo = ac
ad:
	if bo == 0 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = c2 | 262144
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if c3&8 == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bp != 0 {
		goto ae
	}
af:
	Fn21450(m, l0, 8444047, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
e:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	switch bq - 301 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
f:
	if bc != 0 {
		g = bc
		goto c
	}
aj:
	Fn21702(m, l0, 10)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = bE
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = bE
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	dw = dv & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(dw)
ak:
	g = 0
	goto c
N:
	if (aB^-1)&base.B2i32(v != 7) == 0 {
		goto al
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[77]))
	aK = m.T0[b9].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	if aK != 0 {
		goto m
	}
	g = 27
	goto c
al:
	if uint32(v) <= 32 {
		goto am
	}
	aG = 8640563
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn21447(m, l0, 8575440, b+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aH = 3
	aI = v - 5
	if uint32(aI) <= uint32(aH) {
		goto ao
	}
	aJ = aH
ap:
	g = aJ
	goto c
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[78])))
	aG = b6
	goto an
ao:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[79]))))
	aJ = b8
	goto ap
O:
	g = 27
	goto c
aq:
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == d {
		e = d
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ci == 0 {
		e = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != 0 {
		goto ar
	}
as:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if y != 0 {
		goto at
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	if cH&1 != 0 {
		e = d
		goto b
	}
au:
	e = 1
b:
	Fn21948(m, c)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	Fn21971(m, l0+1592)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto m
P:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	aM = 0
	aN = Fn21950(m, ce, aM, b+44, aM)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aN == 0 {
		goto aq
	}
	aO = aN
	goto Q
R:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[79]))))
	aR = ch
	goto S
ar:
	if w == 0 {
		goto t
	}
	if x == 0 {
		goto t
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aS != 0 {
		goto av
	}
	aX = x
aw:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	R = base.B2i32(cm == 0)
u:
	if R == 0 {
		e = d
		goto b
	}
	goto as
t:
	R = base.B2i32(w|x == 0)
	goto u
av:
	P = w + 1
	Q = x
	aT = aS
ax:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[80]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[80]))))
	if cj != cl {
		goto ay
	}
	aU = 1
	aV = Q + aU
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aW != 0 {
		P = P + aU
		Q = aV
		aT = aW
		goto ax
	}
	aX = aV
	goto aw
ay:
	R = 0
	goto u
at:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D == 0 {
		goto v
	}
	if y == 0 {
		goto v
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aY != 0 {
		goto az
	}
	a3 = y
aA:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	U = base.B2i32(cq == 0)
w:
	if U == 0 {
		e = d
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if (cr^cs)&1 != 0 {
		goto aB
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+36)))
	if cB != cC {
		e = d
		goto b
	}
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a4 != 0 {
		goto aC
	}
	z = 9355702
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a5 != 0 {
		goto aE
	}
	A = 9355702
aF:
	if z == 0 {
		goto y
	}
	if A == 0 {
		goto y
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a6 != 0 {
		goto aG
	}
	bb = A
aH:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	Y = base.B2i32(cG == 0)
z:
	if Y != 0 {
		goto au
	}
	e = d
	goto b
v:
	U = base.B2i32(D|y == 0)
	goto w
az:
	S = D + 1
	T = y
	aZ = aY
aI:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[80]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[80]))))
	if cn != cp {
		goto aJ
	}
	a0 = 1
	a1 = T + a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a2 != 0 {
		S = S + a0
		T = a1
		aZ = a2
		goto aI
	}
	a3 = a1
	goto aA
aJ:
	U = 0
	goto w
aB:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	V = Fn21766(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if V == 0 {
		e = d
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if cv&1 != 0 {
		goto aK
	}
aL:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	if cy&1 == 0 {
		goto x
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+36)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(V)+28)))
	if cz == cA {
		goto x
	}
	e = d
	goto b
aK:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(V)+28)))
	if cw != cx {
		e = d
		goto b
	}
	goto aL
aC:
	z = a4
	goto aD
aE:
	A = a5
	goto aF
y:
	Y = base.B2i32(z|A == 0)
	goto z
aG:
	W = z + 1
	X = A
	a7 = a6
aM:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[80]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[80]))))
	if cD != cF {
		goto aN
	}
	a8 = 1
	a9 = X + a8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ba != 0 {
		W = W + a8
		X = a9
		a7 = ba
		goto aM
	}
	bb = a9
	goto aH
aN:
	Y = 0
	goto z
W:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+2228)) = cK
	if aD == 0 {
		goto ak
	}
	cL = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1004)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	Fn21447(m, l0, 8895106, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	g = 47
	goto c
X:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = cN & -33
	goto Y
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if cS <= 0 {
		goto r
	}
	goto aa
ab:
	bo = 0
	goto ad
ae:
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if c4 <= 0 {
		goto e
	}
	goto af
j:
	dc = m.G0
	n = dc - 32
	m.G0 = n
	F = l0 + 780
	br = 28
	bs = 0
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(F)+62)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[76]))))
	bv = bu & br
	bw = *(*int32)(unsafe.Add(a, uint32(bt+bv<<2)))
	if bw == bs {
		goto aO
	}
	de = *(*int32)(unsafe.Add(a, uint32(F)+4))
	df = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ad = bv
	bx = bw
	by = bs
aP:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ad+de))))
	if dg == br {
		ag = bx
		goto A
	}
	ae = 0
	af = (ad + 1) & bu
	bz = *(*int32)(unsafe.Add(a, uint32(bt+af<<2)))
	if bz == ae {
		ag = ae
		goto A
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(af+df))))
	bA = by + 1
	if uint32(bA&255) <= uint32(dh) {
		ad = af
		bx = bz
		by = bA
		goto aP
	}
	ag = ae
A:
	ah = ag
aQ:
	if ah == 0 {
		goto aR
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1028)))
	switch dk - 2 {
	case 0:
		goto B
	case 1:
		goto d
	default:
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dl&8 == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bB != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ah
	Fn21450(m, l0, 9028215, n+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
d:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2075)) = uint8(bD)
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	dt = ds&65407 | bD
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(dt)
	m.G0 = n + 32
	goto aj
ai:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if 2 < uint32((da-1)&255) {
		goto j
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1036)))
	if db&1 == 0 {
		goto j
	}
	goto f
ah:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if 2 < uint32((c8-1)&255) {
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1035)))
	if c9&128 != 0 {
		goto f
	}
	goto j
ag:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if 2 < uint32((c6-1)&255) {
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1035)))
	if c7&64 == 0 {
		goto j
	}
	goto f
B:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if do&8 == 0 {
		goto C
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bC != 0 {
		goto aU
	}
D:
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	Fn21450(m, l0, 8798915, n)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
C:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = dr | 262144
	goto d
aO:
	ah = 0
	goto aQ
aR:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if di == 0 {
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1028)))
	if dj != 2 {
		goto d
	}
	goto B
aS:
	dm = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dm <= 0 {
		goto d
	}
	goto aT
aU:
	dp = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dp <= 0 {
		goto C
	}
	goto D
	goto D
}
func Fn22108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, ag, be, bf, bg, bh, bi, bj, ah, t, bk, bl, W, O, ai int32
	var aj, bm, bn, bo, ak, c, al, bp, am, an, ao, ap, aq, P, k, I int32
	var ar, u, bq, X, as, at, au, av, br, aw, ax, l, v, w, e, bs int32
	var ay, az, aA, aB, aC, bt, aD, aE, n, x, y, f, bu, aF, aG, aH int32
	var aI, aJ, bv, aK, aL, o, z, A, g, bw, aM, aN, aO, aP, aQ, bx int32
	var aR, aS, p, B, C, h, by, aT, aU, aV, aW, aX, bz, aY, aZ, J int32
	var q, r, i, bA, a0, a1, a2, a3, bB, Y, a4, a5, a6, a7, K, D int32
	var a8, d, Z, a9, bC, Q, bD, R, bE, aa, bF, bG, ab, E, j, ac int32
	var bH, bI, s, bJ, bK, bL, bM, bN, ba, bO, bP, F, ad, bQ, bR, bS int32
	var G, bb, bT, S, bU, T, bV, ae, bW, U, bc, L, bX, af, N, bY int32
	var bZ, H int32
	var V int64
	_, _, _, _, _, _, _, _ = bi, br, bt, bv, bx, bz, bB, bO
	bd = m.G0
	b = bd - 128
	m.G0 = b
	ag = 1
	switch l0 - ag {
	case 0:
		goto t
	case 1:
		goto u
	default:
		H = ag
	}
a:
	m.G0 = b + 128
	return H
d:
	H = 0
	goto a
u:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = 0
	O = l1
v:
	ai = 32
	aj = b + ai + W
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm | (bn | bo<<8)
	ak = W + 4
	if ak != ai {
		W = ak
		O = O + 2
		goto v
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = base.B2i32(c != 0)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bp != 0 {
		goto w
	}
	ap = 1
	if c != 0 {
		goto x
	}
	aq = 2
y:
	P = -1
	k = al
	I = 0
	ar = ap
	u = aq
z:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq != 0 {
		goto A
	}
	av = 1
	br = base.B2i32(k == -1)
	if k == -1 {
		goto B
	}
	aw = u + av
C:
	if k == -1 {
		goto D
	}
	ax = k
E:
	l = aw
	v = P
	w = I
	e = ax
e:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bs != 0 {
		goto F
	}
	aC = 1
	bt = base.B2i32(e == -1)
	if e == -1 {
		goto G
	}
	aD = l + aC
H:
	if e == -1 {
		goto I
	}
	aE = e
J:
	n = aD
	x = v
	y = w
	f = aE
f:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bu != 0 {
		goto K
	}
	aJ = 1
	bv = base.B2i32(f == -1)
	if f == -1 {
		goto L
	}
	aK = n + aJ
M:
	if f == -1 {
		goto N
	}
	aL = f
O:
	o = aK
	z = x
	A = y
	g = aL
g:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bw != 0 {
		goto P
	}
	aQ = 1
	bx = base.B2i32(g == -1)
	if g == -1 {
		goto Q
	}
	aR = o + aQ
R:
	if g == -1 {
		goto S
	}
	aS = g
T:
	p = aR
	B = z
	C = A
	h = aS
h:
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if by != 0 {
		goto U
	}
	aX = 1
	bz = base.B2i32(h == -1)
	if h == -1 {
		goto V
	}
	aY = p + aX
W:
	if h == -1 {
		goto X
	}
	aZ = h
Y:
	J = aY
	q = B
	r = C
	i = aZ
i:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bA != 0 {
		goto Z
	}
	a3 = 1
	bB = base.B2i32(i == -1)
	if i == -1 {
		goto aa
	}
	Y = J + a3
ab:
	a4 = base.B2i32(q == -1) | base.B2i32(uint32(r) < uint32(Y))
	if a4 != 0 {
		goto ac
	}
	a5 = r
ad:
	if i == -1 {
		goto ae
	}
	a6 = i
af:
	if a4 != 0 {
		goto ag
	}
	a7 = q
ah:
	K = a7
	D = a5
j:
	if uint32(D) < 2 {
		goto ai
	}
	a8 = K
aj:
	if K != -1 {
		goto ak
	}
	d = K
al:
	Z = d + D
	if d == -1 {
		goto k
	}
	if 0 < d {
		goto k
	}
	if 0 < Z {
		goto am
	}
k:
	a9 = c & 61440
	if a9 != 0 {
		goto an
	}
	Q = b - -64
ao:
	if c&65280 != 0 {
		goto ap
	}
	R = Q
aq:
	if c&65520 != 0 {
		goto ar
	}
	aa = R
as:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bF)
	ab = aa + 1
l:
	E = 1
	j = ab
	ac = b + 32 | 4
at:
	if d == -1 {
		goto c
	}
	if E < d {
		goto c
	}
	if Z <= E {
		goto c
	}
	if E != d {
		U = j
		goto m
	}
	bH = 58
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bH)
	U = j + 1
m:
	bc = E + 1
	if bc != 8 {
		E = bc
		j = U
		ac = ac + 4
		goto at
	}
	L = U
au:
	if d == -1 {
		af = L
		goto n
	}
	if Z != 8 {
		af = L
		goto n
	}
	bX = 58
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bX)
	af = L + 1
n:
	N = af - (b - -64)
	if uint32(l3) <= uint32(N) {
		H = 100
		goto a
	}
	if uint32(N) < uint32(l3) {
		goto av
	}
	if l3 != 0 {
		goto aw
	}
o:
	goto d
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bi = Fn21616(m, b - -64, 16, 8952310, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto p
	}
	ah = 100
	t = Fn27955(m, b - -64)
	a = m.M
	if t == 0 {
		H = ah
		goto a
	}
	if uint32(l3) <= uint32(t) {
		H = ah
		goto a
	}
	if uint32(t) < uint32(l3) {
		goto ax
	}
	if l3 != 0 {
		goto ay
	}
q:
	goto d
p:
	return 0
ax:
	if t != 0 {
		goto az
	}
aA:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+t))) = uint8(bk)
	goto q
az:
	base.MemoryCopy(m, l2, b - -64, t)
	goto aA
ay:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bl)
	goto q
w:
	am = -1
	if c != 0 {
		goto aB
	}
	an = 0
aC:
	ao = base.B2i32(c == 0)
	P = an
	k = am
	I = ao
	ar = al
	u = ao
	goto z
aB:
	an = am
	goto aC
x:
	aq = ap
	goto y
A:
	X = -1
	if k == X {
		l = u
		v = P
		w = I
		e = X
		goto e
	}
	as = ar | base.B2i32(uint32(I) < uint32(u))
	if as != 0 {
		goto aD
	}
	at = P
aE:
	if as != 0 {
		goto aF
	}
	au = I
aG:
	l = u
	v = at
	w = au
	e = X
	goto e
aD:
	at = k
	goto aE
aF:
	au = u
	goto aG
B:
	aw = av
	goto C
D:
	ax = 2
	goto E
F:
	ay = -1
	if e == ay {
		n = l
		x = v
		y = w
		f = ay
		goto f
	}
	az = base.B2i32(v == -1) | base.B2i32(uint32(w) < uint32(l))
	if az != 0 {
		goto aH
	}
	aA = v
aI:
	if az != 0 {
		goto aJ
	}
	aB = w
aK:
	n = l
	x = aA
	y = aB
	f = -1
	goto f
aH:
	aA = e
	goto aI
aJ:
	aB = l
	goto aK
G:
	aD = aC
	goto H
I:
	aE = 3
	goto J
K:
	aF = -1
	if f == aF {
		o = n
		z = x
		A = y
		g = aF
		goto g
	}
	aG = base.B2i32(x == -1) | base.B2i32(uint32(y) < uint32(n))
	if aG != 0 {
		goto aL
	}
	aH = x
aM:
	if aG != 0 {
		goto aN
	}
	aI = y
aO:
	o = n
	z = aH
	A = aI
	g = -1
	goto g
aL:
	aH = f
	goto aM
aN:
	aI = n
	goto aO
L:
	aK = aJ
	goto M
N:
	aL = 4
	goto O
P:
	aM = -1
	if g == aM {
		p = o
		B = z
		C = A
		h = aM
		goto h
	}
	aN = base.B2i32(z == -1) | base.B2i32(uint32(A) < uint32(o))
	if aN != 0 {
		goto aP
	}
	aO = z
aQ:
	if aN != 0 {
		goto aR
	}
	aP = A
aS:
	p = o
	B = aO
	C = aP
	h = -1
	goto h
aP:
	aO = g
	goto aQ
aR:
	aP = o
	goto aS
Q:
	aR = aQ
	goto R
S:
	aS = 5
	goto T
U:
	aT = -1
	if h == aT {
		J = p
		q = B
		r = C
		i = aT
		goto i
	}
	aU = base.B2i32(B == -1) | base.B2i32(uint32(C) < uint32(p))
	if aU != 0 {
		goto aT
	}
	aV = B
aU:
	if aU != 0 {
		goto aV
	}
	aW = C
aW:
	J = p
	q = aV
	r = aW
	i = -1
	goto i
aT:
	aV = h
	goto aU
aV:
	aW = p
	goto aW
V:
	aY = aX
	goto W
X:
	aZ = 6
	goto Y
Z:
	if i == -1 {
		K = q
		D = r
		goto j
	}
	a0 = base.B2i32(q == -1) | base.B2i32(uint32(r) < uint32(J))
	if a0 != 0 {
		goto aX
	}
	a1 = q
aY:
	if a0 != 0 {
		goto aZ
	}
	a2 = r
a0:
	K = a1
	D = a2
	goto j
aX:
	a1 = i
	goto aY
aZ:
	a2 = J
	goto a0
aa:
	Y = a3
	goto ab
ac:
	a5 = Y
	goto ad
ae:
	a6 = 7
	goto af
ag:
	a7 = a6
	goto ah
ai:
	a8 = -1
	goto aj
ak:
	d = a8
	goto al
am:
	if d != 0 {
		ab = b - -64
		goto l
	}
	bG = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(bG)
	ab = b - -64 | 1
	goto l
an:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a9)>>12))+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(bC)
	Q = b - -64 | 1
	goto ao
ap:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>8)&15)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bD)
	R = Q + 1
	goto aq
ar:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&15)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bE)
	aa = R + 1
	goto as
c:
	bI = 58
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bI)
	s = j + 1
	if d != 0 {
		goto b
	}
	if E != 6 {
		goto b
	}
	if D != 6 {
		goto a1
	}
a2:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bK
	ba = 16
	bO = Fn21616(m, b+112, ba, 8952310, b+ba)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto p
	}
	F = Fn27955(m, b+112)
	a = m.M
	if F == 0 {
		goto r
	}
	ad = b - s + 110
	if uint32(ad) <= uint32(F) {
		goto r
	}
	if uint32(F) < uint32(ad) {
		goto a3
	}
	if ad != 0 {
		goto a4
	}
s:
	bS = Fn27955(m, s)
	a = m.M
	L = bS + s
	goto au
b:
	G = *(*int32)(unsafe.Add(a, uint32(ac)))
	bb = G & 61440
	if bb != 0 {
		goto a5
	}
	S = s
a6:
	if G&65280 != 0 {
		goto a7
	}
	T = S
a8:
	if G&65520 != 0 {
		goto a9
	}
	ae = T
ba:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bW)
	U = ae + 1
	goto m
a1:
	if D != 5 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bJ != 65535 {
		goto b
	}
	goto a2
r:
	H = 100
	goto a
a3:
	if F != 0 {
		goto bb
	}
bc:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(s+F))) = uint8(bQ)
	goto s
bb:
	base.MemoryCopy(m, s, b+112, F)
	goto bc
a4:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bR)
	goto s
a5:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>12))+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bT)
	S = j + 2
	goto a6
a7:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>8)&15)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bU)
	T = S + 1
	goto a8
a9:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>4)&15)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bV)
	ae = T + 1
	goto ba
av:
	if N != 0 {
		goto bd
	}
be:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+N))) = uint8(bY)
	goto o
bd:
	base.MemoryCopy(m, l2, b - -64, N)
	goto be
aw:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bZ)
	goto o
}
func Fn22690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a7, r, a8, a9, h, s, b, j, u, ba, t, bb, v, O, bc, bd int32
	var P, n, Q, w, R, be, bf, x, S, bg, y, bh, z, A, T, U int32
	var bi, bj, o, bk, bl, B, V, bm, bn, k, W, X, bo, bp, Y, Z int32
	var C, aa, ab, c, D, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, d, i, E, bq int32
	var e, p, F, az, aA, aB, G, aC, l, aD, aE, aF, br, H, I, J int32
	var K, aG, q, aH, L, aI, aJ, f, g, bs, bt, aK, aL, aM, N, aN int32
	var aO, aP, bu, bv, aQ, aR, aS, bw, bx, aT, aU, aV, aW, aX, by, bz int32
	var aY, aZ, bA, bB, a0, a1, a2, a3, bC, bD, a4, a5, bE, bF, bG, a6 int32
	a7 = m.G0
	r = a7 - 480
	m.G0 = r
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	s = 0
	for {
		b = s + r
		j = s + a9
		u = -64
		ba = *(*int32)(unsafe.Add(a, uint32(j-u)))
		t = 32
		bb = int32(*(*int16)(unsafe.Add(a, uint32(h+t))))
		v = ba * bb
		O = 128
		bc = *(*int32)(unsafe.Add(a, uint32(j+O)))
		bd = int32(*(*int16)(unsafe.Add(a, uint32(h-u))))
		P = bc * bd
		n = v - P
		Q = n * 374
		w = P + v
		R = w * 10958
		be = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		bf = *(*int32)(unsafe.Add(a, uint32(j)))
		x = be*bf<<13 | 1024
		S = 192
		bg = *(*int32)(unsafe.Add(a, uint32(j+S)))
		y = 96
		bh = int32(*(*int16)(unsafe.Add(a, uint32(h+y))))
		z = bg * bh
		A = x + z*9373
		T = Q + R + A
		U = 224
		bi = *(*int32)(unsafe.Add(a, uint32(j+U)))
		bj = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		o = bi * bj
		bk = *(*int32)(unsafe.Add(a, uint32(j+y)))
		bl = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		B = bk * bl
		V = B * -11018
		bm = *(*int32)(unsafe.Add(a, uint32(j+t)))
		bn = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		k = bm * bn
		W = k - o
		X = 160
		bo = *(*int32)(unsafe.Add(a, uint32(j+X)))
		bp = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		Y = bo * bp
		Z = 10033
		C = Y * Z
		aa = W*11522 + C
		ab = o*20131 - V + aa
		c = 11
		*(*int32)(unsafe.Add(a, uint32(b+448))) = (T - ab) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (T + ab) >> (uint(c) % 32)
		D = z*-3580 + x
		ac = n * 2896
		ad = w * 6476
		ae = D + (ac + ad)
		af = B - o
		ag = (af + k) * 6810
		ah = ag + k*4209
		*(*int32)(unsafe.Add(a, uint32(b+416))) = (ae - ah) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+t))) = (ae + ah) >> (uint(c) % 32)
		ai = (W - Y) * Z
		aj = z*-11586 + x
		ak = aj + n*5792
		*(*int32)(unsafe.Add(a, uint32(b-u))) = (ai + ak) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+384))) = (ak - ai) >> (uint(c) % 32)
		al = B * -6810
		am = (k + o) * 4712
		an = al + k*3897 - C + am
		ao = v * 11795
		ap = ao - R + Q + D
		*(*int32)(unsafe.Add(a, uint32(b+y))) = (an + ap) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+352))) = (ap - an) >> (uint(c) % 32)
		aq = ag + af*-17828
		ar = A - ad + ac
		*(*int32)(unsafe.Add(a, uint32(b+O))) = (aq + ar) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+320))) = (ar - aq) >> (uint(c) % 32)
		as = C + V + o*-7121 + am
		at = n * -3271
		au = w * 4482
		av = at - au + A
		*(*int32)(unsafe.Add(a, uint32(b+X))) = (as + av) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+288))) = (av - as) >> (uint(c) % 32)
		aw = al + k*-9113 + aa
		ax = au - ao + at + D
		*(*int32)(unsafe.Add(a, uint32(b+S))) = (aw + ax) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+256))) = (ax - aw) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+U))) = (aj + n*-11584) >> (uint(c) % 32)
		ay = s + 4
		if ay != t {
			h = h + 2
			s = ay
			continue
		}
		break
		break
	}
	d = a8 + 128
	i = r
	E = 0
	for {
		bq = *(*int32)(unsafe.Add(a, uint32(l3+E)))
		e = bq + l4
		p = *(*int32)(unsafe.Add(a, uint32(i+28)))
		F = *(*int32)(unsafe.Add(a, uint32(i+12)))
		az = F * -11018
		aA = *(*int32)(unsafe.Add(a, uint32(i+20)))
		aB = 10033
		G = aA * aB
		aC = 4
		l = *(*int32)(unsafe.Add(a, uint32(i+aC)))
		aD = l - p
		aE = G + aD*11522
		aF = p*20131 - az + aE
		br = *(*int32)(unsafe.Add(a, uint32(i)))
		H = br<<13 + 131072
		I = *(*int32)(unsafe.Add(a, uint32(i+24)))
		J = H + I*9373
		K = *(*int32)(unsafe.Add(a, uint32(i+8)))
		aG = *(*int32)(unsafe.Add(a, uint32(i+16)))
		q = K - aG
		aH = q * 374
		L = aG + K
		aI = L * 10958
		aJ = J + (aH + aI)
		f = 18
		g = 1023
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aF+aJ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bs)
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aJ-aF)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(bt)
		aK = F - p
		aL = (l + aK) * 6810
		aM = aL + l*4209
		N = I*-3580 + H
		aN = q * 2896
		aO = L * 6476
		aP = N + (aN + aO)
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aM+aP)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bu)
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aP-aM)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(bv)
		aQ = (aD - aA) * aB
		aR = I*-11586 + H
		aS = aR + q*5792
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aQ+aS)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bw)
		bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aS-aQ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bx)
		aT = (l + p) * 4712
		aU = F * -6810
		aV = aT + (aU + l*3897 - G)
		aW = K * 11795
		aX = aW - aI + aH + N
		by = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aV+aX)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(by)
		bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aX-aV)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bz)
		aY = aL + aK*-17828
		aZ = J - aO + aN
		bA = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aY+aZ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bA)
		bB = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aZ-aY)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bB)
		a0 = G + az + p*-7121 + aT
		a1 = q * -3271
		a2 = L * 4482
		a3 = a1 - a2 + J
		bC = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a0+a3)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bC)
		bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a3-a0)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bD)
		a4 = aU + l*-9113 + aE
		a5 = a2 - aW + a1 + N
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a4+a5)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bE)
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a5-a4)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bF)
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aR+q*268423872)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bG)
		a6 = E + aC
		if a6 != 60 {
			i = i + 32
			E = a6
			continue
		}
		break
		break
	}
	m.G0 = r + 480
	return
}
func Fn23510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, ag, F, s, d, h, t, i, ah, ai, aj, G, ak, al, am, an int32
	var H, ao, e, j, u, ap, v, w, aq, I, x, f, k, y, l, ar int32
	var as, at, J, au, av, aw, ax, K, ay, g, n, z, az, L, b, aA int32
	var A, o, aB, aC, aD, N, aE, aF, O, aG, aH, P, aI, p, c, aJ int32
	var bn, bo, B, aK, C, Q, aL, D, q, aM, aN, aO, aP, aQ, aR, R int32
	var S, aS, aT, aU, aV, T, bp int32
	var U, aW, aX, aY, aZ, a0, a1, E, a2, a3, V, W, a4, a5, a6, X int64
	var Y, a7, a8, bq, a9, ba, br, bb, bc, Z, bd, bs, be, aa, ab, bf int64
	var ac, bg, bt, bh, bu, bi, bj, ad, bk, bv, bl, ae, af, bm int64
	if l1 == 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if r == 0 {
		goto a
	}
	if l1 < 27 {
		goto h
	}
	ag = l0 + 4
	F = l1
	s = r
	d = r
i:
	h = d & 65535
	if h == 0 {
		goto j
	}
	t = base.I32_extend16_s(d)
	if t <= 0 {
		j = s
		u = d
		goto b
	}
	if h == 1 {
		goto k
	}
	i = l0 + 8
	U = 0
	ah = 0
l:
	ai = i - 4
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	aX = 4195354525
	aY = 268435455
	aZ = aW*aX + U&aY
	aj = 268435455
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.I32_wrap_i64(aZ) & aj
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	a1 = 27755575600
	E = 28
	a2 = aW*a1 + int64(uint64(U)>>(uint(E)%64)) + int64(uint64(aZ)>>(uint(E)%64))
	a3 = a0*aX + a2&aY
	*(*int32)(unsafe.Add(a, uint32(i))) = base.I32_wrap_i64(a3) & aj
	V = a0*a1 + int64(uint64(a2)>>(uint(E)%64)) + int64(uint64(a3)>>(uint(E)%64))
	G = ah + 2
	if t&32766 != G {
		i = i + 8
		U = V
		ah = G
		goto l
	}
	if d&1 == 0 {
		X = V
		goto m
	}
	W = V
	ak = G
n:
	al = ag + ak<<2
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	a5 = a4*4195354525 + W&268435455
	*(*int32)(unsafe.Add(a, uint32(al))) = base.I32_wrap_i64(a5) & 268435455
	a6 = 28
	X = a4*27755575600 + int64(uint64(W)>>(uint(a6)%64)) + int64(uint64(a5)>>(uint(a6)%64))
m:
	if X == 0 {
		j = s
		u = d
		goto b
	}
	if 127 < uint32(h) {
		goto c
	}
	am = 128
	if uint32(h) <= uint32(am) {
		goto o
	}
	an = h
p:
	H = ag + t<<2
	Y = X
	ao = t
q:
	*(*int32)(unsafe.Add(a, uint32(H))) = base.I32_wrap_i64(Y) & 268435455
	e = ao + 1
	a7 = int64(uint64(Y) >> 28)
	if a7 == 0 {
		goto r
	}
	if e != an {
		H = H + 4
		Y = a7
		ao = e
		goto q
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(e)
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	if 13 <= v {
		goto s
	}
	L = v
	b = w
t:
	if L <= 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[82])))
	switch aA {
	case 0:
		goto u
	case 1:
		goto g
	default:
	}
	if b&65535 == 0 {
		goto a
	}
	A = base.I32_extend16_s(b)
	if A <= 0 {
		c = b
		goto d
	}
	ac = base.I64_extend_i32_u(aA)
	if b&65535 == 1 {
		goto v
	}
	o = l0 + 8
	bg = 0
	aB = 0
w:
	aC = o - 4
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	bh = bt*ac + bg
	aD = 268435455
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.I32_wrap_i64(bh) & aD
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	bi = 28
	bj = bu*ac + int64(uint64(bh)>>(uint(bi)%64))
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_wrap_i64(bj) & aD
	ad = int64(uint64(bj) >> (uint(bi) % 64))
	N = aB + 2
	if A&32766 != N {
		o = o + 8
		bg = ad
		aB = N
		goto w
	}
	if b&1 == 0 {
		ae = ad
		goto x
	}
	bk = ad
	aE = N
y:
	aF = l0 + 4 + aE<<2
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	bl = bv*ac + bk
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.I32_wrap_i64(bl) & 268435455
	ae = int64(uint64(bl) >> 28)
x:
	if ae == 0 {
		c = b
		goto d
	}
	O = b & 65535
	if 127 < uint32(O) {
		goto c
	}
	aG = 128
	if uint32(O) <= uint32(aG) {
		goto z
	}
	aH = O
A:
	P = A<<2 + l0 + 4
	af = ae
	aI = A
B:
	*(*int32)(unsafe.Add(a, uint32(P))) = base.I32_wrap_i64(af) & 268435455
	p = aI + 1
	bm = int64(uint64(af) >> 28)
	if bm == 0 {
		goto C
	}
	if p != aH {
		P = P + 4
		af = bm
		aI = p
		goto B
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = l1
	w = r
	goto f
D:
	v = ap
	w = j
	goto f
b:
	ap = F - 27
	if 53 < F {
		F = ap
		s = j
		d = u
		goto i
	}
	goto D
j:
	j = s
	u = 0
	goto b
k:
	W = 0
	ak = 0
	goto n
o:
	an = am
	goto p
r:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(e)
	j = e
	u = e
	goto b
s:
	aq = l0 + 4
	I = v
	x = w
	f = w
E:
	k = f & 65535
	if k == 0 {
		goto F
	}
	y = base.I32_extend16_s(f)
	if y <= 0 {
		n = x
		z = f
		goto e
	}
	if k == 1 {
		goto G
	}
	l = l0 + 8
	a8 = 0
	ar = 0
H:
	as = l - 4
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	a9 = 1220703125
	ba = bq*a9 + a8
	at = 268435455
	*(*int32)(unsafe.Add(a, uint32(as))) = base.I32_wrap_i64(ba) & at
	br = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	bb = 28
	bc = br*a9 + int64(uint64(ba)>>(uint(bb)%64))
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_wrap_i64(bc) & at
	Z = int64(uint64(bc) >> (uint(bb) % 64))
	J = ar + 2
	if y&32766 != J {
		l = l + 8
		a8 = Z
		ar = J
		goto H
	}
	if f&1 == 0 {
		aa = Z
		goto I
	}
	bd = Z
	au = J
J:
	av = aq + au<<2
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	be = bs*1220703125 + bd
	*(*int32)(unsafe.Add(a, uint32(av))) = base.I32_wrap_i64(be) & 268435455
	aa = int64(uint64(be) >> 28)
I:
	if aa == 0 {
		n = x
		z = f
		goto e
	}
	if 127 < uint32(k) {
		goto c
	}
	aw = 128
	if uint32(k) <= uint32(aw) {
		goto K
	}
	ax = k
L:
	K = aq + y<<2
	ab = aa
	ay = y
M:
	*(*int32)(unsafe.Add(a, uint32(K))) = base.I32_wrap_i64(ab) & 268435455
	g = ay + 1
	bf = int64(uint64(ab) >> 28)
	if bf == 0 {
		goto N
	}
	if g != ax {
		K = K + 4
		ab = bf
		ay = g
		goto M
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(g)
	base.Wasm_trap_unreachable()
	for {
	}
O:
	L = az
	b = n
	goto t
e:
	az = I - 13
	if 25 < I {
		I = az
		x = n
		f = z
		goto E
	}
	goto O
F:
	n = x
	z = 0
	goto e
G:
	bd = 0
	au = 0
	goto J
K:
	ax = aw
	goto L
N:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(g)
	n = g
	z = g
	goto e
d:
	aJ = base.I32_div_s(l1, int32(28))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	bo = aJ + bn
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(bo)
	B = base.I32_extend16_s(c)
	if 128 <= B {
		goto c
	}
	if B <= 0 {
		goto a
	}
	aK = 28
	C = l1 - aJ*aK
	Q = aK - C
	aL = l0 + 4
	D = 0
	if c&65535 != 1 {
		goto P
	}
	aS = D
	aT = D
Q:
	aU = aL + aT<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = int32(int64(aV<<(uint(C)%32))+int64(aS)) & 268435455
	T = int32(uint32(aV) >> (uint(Q) % 32))
R:
	if T == 0 {
		goto a
	}
	bp = c + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(aL+B<<2))) = T
	goto a
g:
	if b&65535 == 0 {
		goto a
	}
	c = b
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
v:
	bk = 0
	aE = 0
	goto y
z:
	aH = aG
	goto A
C:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	c = p
	goto d
P:
	q = l0 + 8
	aM = D
	aN = D
S:
	aO = q - 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = 268435455
	*(*int32)(unsafe.Add(a, uint32(aO))) = int32(int64(aP<<(uint(C)%32))+int64(aM)) & aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(int64(aR<<(uint(C)%32))+int64(int32(uint32(aP)>>(uint(Q)%32)))) & aQ
	R = int32(uint32(aR) >> (uint(Q) % 32))
	S = aN + 2
	if B&32766 != S {
		q = q + 8
		aM = R
		aN = S
		goto S
	}
	if c&1 == 0 {
		T = R
		goto R
	}
	aS = R
	aT = S
	goto Q
}
func Fn23521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bo, c, ai, aj, h, b, A, B, ak, C, al, D, am, an, E, ao int32
	var ap, F, k, i, bp, j, aq, ar, as, G, at, au, l, av, aw, bq int32
	var H, br, bs, ax, n, bt, ay, bu, I, az, aA, J, aB, aC, d, aD int32
	var aE, o, aF, aG, p, aH, aI, aJ, aK, f, K, L, aL, q, N, aM int32
	var aN, aO, bv, O, aP, bw, P, aQ, bx, Q, aR, by, r, s, t, aS int64
	var R, aT, u, aU, S, v, T, bz, aV, aW, U, aX, aY, V, W, aZ int64
	var a0, w, a1, g, a2, a3, a4, a5, a6, X, Y, a7, x, a8, Z, aa int64
	var a9, ba, ab, ac, bb, bc, bd, be, ad, ae, bf, y, bg, af, ag, bh int64
	var ah, bi, bj, bk int64
	var bl, bA, bm, bB, bn, bC, bD, z, e float64
	bo = m.G0
	c = bo - 32
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ai == 0 {
		e = float64(0)
		goto a
	}
	aj = l1 + ai
	if 309 < aj {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if aj < -323 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = base.I32_wrap_i64(aN)
	b = base.I32_wrap_i64(int64(uint64(aN) >> 32))
	if 15 < b {
		goto c
	}
	if 4294967274 <= uint32(l1) {
		goto i
	}
	if uint32(l1) <= 22 {
		goto j
	}
	D = 0
	if l1 < D {
		goto d
	}
	am = 15 - b
	an = l1 - am
	if 22 < an {
		goto d
	}
	if b <= 0 {
		goto k
	}
	E = D
	aQ = 0
l:
	bx = int64(*(*int8)(unsafe.Add(a, uint32(E+h))))
	Q = bx + aQ*10 - 48
	ao = E + 1
	if b <= ao {
		goto m
	}
	if uint64(Q) < 1844674407370955161 {
		E = ao
		aQ = Q
		goto l
	}
m:
	bn = base.F64_convert_i64_u(Q)
n:
	ap = 3
	bC = *(*float64)(unsafe.Add(a, uint32(am<<(uint(ap)%32))+uint32(_consts[83])))
	bD = *(*float64)(unsafe.Add(a, uint32(an<<(uint(ap)%32))+uint32(_consts[83])))
	e = base.F64_mul(base.F64_mul(bn, bC), bD)
a:
	*(*float64)(unsafe.Add(a, uint32(l2))) = e
	aM = 1
o:
	m.G0 = c + 32
	return aM
h:
	e = float64(0)
	goto a
b:
	if i != b {
		goto p
	}
	j = l1
	t = s
	aS = 0
q:
	aq = 0
	if uint64(t) <= 18014398509481983 {
		goto r
	}
	G = aq
	u = t
s:
	if 0 <= u {
		goto t
	}
	l = G
	v = u
u:
	if j < -348 {
		e = float64(0)
		goto a
	}
	av = 0
	T = aS << (uint(base.I64_extend_i32_u(av-l)) % 64)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aw = c + 16
	bq = base.I32_div_s(j+348, int32(8))
	H = bq << 4
	br = int32(*(*int16)(unsafe.Add(a, uint32(H)+uint32(_consts[84]))))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = br
	bz = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(aw))) = bz
	bs = int32(*(*int16)(unsafe.Add(a, uint32(H)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bs
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax != j {
		goto v
	}
	ay = l
	V = v
	W = T
w:
	if W == 0 {
		goto x
	}
	aZ = 9
y:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = ay + bu - -64
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	w = 4294967295
	a1 = a0 & w
	g = 32
	a2 = int64(uint64(V) >> (uint(g) % 64))
	a3 = a1 * a2
	a4 = int64(uint64(a0) >> (uint(g) % 64))
	a5 = V & w
	a6 = a4 * a5
	X = int64(uint64(a3)>>(uint(g)%64)) + a4*a2 + int64(uint64(a6)>>(uint(g)%64)) + int64(uint64(a3&w+int64(uint64(a5*a1)>>(uint(g)%64))+a6&w+2147483648)>>(uint(g)%64))
	if 18014398509481983 < uint64(X) {
		goto z
	}
	az = I
	Y = X
A:
	aA = az - 10
	a7 = Y << 10
	if uint64(Y) < 17592186044416 {
		az = aA
		Y = a7
		goto A
	}
	J = aA
	x = a7
B:
	if 0 <= x {
		goto C
	}
	d = J
	aa = x
D:
	a9 = (W + aZ) << (uint(base.I64_extend_i32_u(I-d)) % 64)
	aD = d + 1138
	if uint32(aD) <= uint32(d - -64) {
		goto E
	}
	aE = 0
F:
	if -1086 < d {
		goto G
	}
	o = aE
H:
	if 3 < uint32(o) {
		goto I
	}
	aF = 4 - o
	ba = base.I64_extend_i32_u(aF)
	aG = aF + d
	ab = int64(uint64(aa) >> (uint(ba) % 64))
	ac = int64(uint64(a9)>>(uint(ba)%64)) + 9
	p = 60
J:
	aH = aG + p
	bb = base.I64_extend_i32_u(p)
	bc = -1
	bd = ab & (bc<<(uint(bb)%64) ^ bc) << 3
	be = int64(8) << (uint(base.I64_extend_i32_u(p-1)) % 64)
	aI = base.B2i32(uint64(be+ac) <= uint64(bd))
	ad = int64(uint64(ab)>>(uint(bb)%64)) + base.I64_extend_i32_u(aI)
	if 9007199254740992 <= uint64(ad) {
		goto K
	}
	f = aH
	y = ad
L:
	if 971 < f {
		z = math.Float64frombits(uint64(0x7ff0000000000000))
		goto e
	}
	if f < -1074 {
		z = float64(0)
		goto e
	}
	bg = y & 4503599627370496
	if f == -1074 {
		goto f
	}
	if bg != 0 {
		goto f
	}
	K = f
	af = y
M:
	L = K - 1
	ag = af << 1
	bh = af & 2251799813685248
	aL = base.B2i32(bh == 0)
	if K < -1072 {
		q = L
		ah = ag
		N = aL
		goto g
	}
	if bh == 0 {
		K = L
		af = ag
		goto M
	}
	q = L
	ah = ag
	N = aL
g:
	bi = base.I64_extend_i32_u(q+1075) << 52
	if N&1 != 0 {
		goto N
	}
	bj = bi
O:
	if q == -1074 {
		goto P
	}
	bk = bi
Q:
	z = base.F64_reinterpret_i64(ah&4503599627370495 | bk)
e:
	*(*float64)(unsafe.Add(a, uint32(l2))) = z
	aM = base.B2i32(uint64(bd) <= uint64(be-ac)) | aI | base.F64_eq(z, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto o
c:
	F = 0
	aR = 0
R:
	by = int64(*(*int8)(unsafe.Add(a, uint32(F+h))))
	r = by + aR*10 - 48
	k = F + 1
	if b <= k {
		i = k
		s = r
		goto b
	}
	if uint64(r) < 1844674407370955161 {
		F = k
		aR = r
		goto R
	}
	i = k
	s = r
	goto b
i:
	A = 0
	if b <= A {
		goto S
	}
	B = A
	aO = 0
T:
	bv = int64(*(*int8)(unsafe.Add(a, uint32(B+h))))
	O = bv + aO*10 - 48
	ak = B + 1
	if b <= ak {
		goto U
	}
	if uint64(O) < 1844674407370955161 {
		B = ak
		aO = O
		goto T
	}
U:
	bl = base.F64_convert_i64_u(O)
V:
	bA = *(*float64)(unsafe.Add(a, uint32((A-l1)<<3)+uint32(_consts[83])))
	e = base.F64_div(bl, bA)
	goto a
S:
	bl = float64(0)
	goto V
j:
	if b <= 0 {
		goto W
	}
	C = 0
	aP = 0
X:
	bw = int64(*(*int8)(unsafe.Add(a, uint32(C+h))))
	P = bw + aP*10 - 48
	al = C + 1
	if b <= al {
		goto Y
	}
	if uint64(P) < 1844674407370955161 {
		C = al
		aP = P
		goto X
	}
Y:
	bm = base.F64_convert_i64_u(P)
Z:
	bB = *(*float64)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[83])))
	e = base.F64_mul(bm, bB)
	goto a
W:
	bm = float64(0)
	goto Z
d:
	if 0 < b {
		goto c
	}
	i = D
	s = 0
	goto b
k:
	bn = float64(0)
	goto n
p:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(i+h))))
	j = l1 + b - i
	t = s + base.I64_extend_i32_u(base.B2i32(52 < bp))
	aS = 4
	goto q
r:
	ar = aq
	R = t
aa:
	as = ar - 10
	aT = R << 10
	if uint64(R) < 17592186044416 {
		ar = as
		R = aT
		goto aa
	}
	G = as
	u = aT
	goto s
t:
	at = G
	aU = u
ab:
	au = at - 1
	S = aU << 1
	if 0 <= S {
		at = au
		aU = S
		goto ab
	}
	l = au
	v = S
	goto u
ac:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	n = j - ax
	if 8 <= uint32(n) {
		goto ac
	}
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[87]))))
	aW = aV * (v & 4294967295)
	U = 32
	aX = 2147483648
	if 19-b < n {
		goto ad
	}
	aY = T
ae:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[88]))))
	ay = l + bt
	V = int64(uint64(aW)>>(uint(U)%64)) + int64(uint64(v)>>(uint(U)%64))*aV + int64(uint64(aW&aX+aX)>>(uint(U)%64))
	W = aY
	goto w
ad:
	aY = T + 4
	goto ae
x:
	aZ = 8
	goto y
z:
	J = I
	x = X
	goto B
C:
	aB = J
	a8 = x
af:
	aC = aB - 1
	Z = a8 << 1
	if 0 <= Z {
		aB = aC
		a8 = Z
		goto af
	}
	d = aC
	aa = Z
	goto D
E:
	aE = aD
	goto F
G:
	o = 53
	goto H
I:
	aG = d
	ab = aa
	ac = a9
	p = 64 - o
	goto J
K:
	aJ = aH
	ae = ad
ag:
	aK = aJ + 1
	bf = int64(uint64(ae) >> 1)
	if 18014398509481983 < uint64(ae) {
		aJ = aK
		ae = bf
		goto ag
	}
	f = aK
	y = bf
	goto L
f:
	q = f
	ah = y
	N = base.B2i32(bg == 0)
	goto g
N:
	bj = 0
	goto O
P:
	bk = bj
	goto Q
}
func Fn25028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, c7, d, c8, c9, ba, r, bb, bc, an, da, db, ao, dc, bd, dd int32
	var de, df, be, bf, bg, dg, ap, aq, dh, bh, ar, bi, di, bj, k, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, l, ds, dt, as, bk, du, dv, bl int32
	var bm, dw, dx, bn, bo, dy, dz, bp, dA, dB, dC, dD, dE, dF, dG, bq int32
	var dH, dI, br, bs, dJ, dK, bt, bu, dL, dM, bv, J, at, S, dN, bw int32
	var dO, au, Y, e, dP, dQ, dR, dS, bx, by, K, dT, av, aw, dU, ax int32
	var bz, s, bA, bB, bC, B, b, dV, bD, dW, dX, dY, Z, dZ, d0, bE int32
	var d1, d2, d3, aa, t, i, c, u, bF, d4, bG, bH, d5, d6, bI, bJ int32
	var d7, bK, bL, L, bM, bN, ay, bO, bP, bQ, o, bR, bS, d8, d9, ea int32
	var bT, eb, ec, ed, ee, ef, az, aA, bU, bV, ab, bW, bX, eg, eh, bY int32
	var bZ, aB, b0, ei, b1, ej, ek, el, b2, em, aC, ac, aD, en, b3, b4 int32
	var C, aE, eo, aF, aG, ep, aH, b5, v, b6, b7, b8, D, p, b9, eq int32
	var ca, aI, j, ad, cb, er, es, et, eu, ev, ew, cc, ae, ex, cd, ce int32
	var aJ, aK, cf, aL, ey, aM, aN, T, cg, af, ez, eA, ch, N, O, eB int32
	var aO, aP, eC, aQ, ci, w, cj, ck, cl, E, P, ag, cm, eD, eE, U int32
	var eF, eG, V, cn, co, cp, eH, cq, cr, cs, ct, eI, ah, cu, cv, eJ int32
	var cw, cx, F, eK, aR, aS, eL, aT, cy, x, cz, cA, cB, G, aU, cC int32
	var eM, eN, eO, A, cD, eP, cE, eQ, eR, eS, eT, cF, eU, f, eV, W int32
	var Q, aV, aW, eW, aX, aY, eX, aZ, cG, y, cH, cI, cJ, H, g, cK int32
	var ai, eY, cL, eZ, e0, e1, aj, e2, e3, e4, e5, e6, e7, e8, R, a0 int32
	var e9, a1, a2, fa, a3, cM, z, cN, cO, cP, I, h, cQ, a4, fb, cR int32
	var fc, fd, fe, ak, ff, fg, fh, fi, fj, fk, fl, cS, a5, cT, X, fm int32
	var fn, fo, fp, fq, cU, cV, cW, fr, fs, cX int32
	var a6, a7, a8, a9 int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, n, al, q float64
	_, _, _, _, _, _, _, _, _, _, _, _ = c8, dQ, d5, ek, eF, eS, e3, e7, fg, fk, fm, fo
	am = 0
	c7 = m.G0
	d = c7 - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = am
	c8 = Fn26564(m, l2+12)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = -1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ba&16 != 0 {
		goto F
	}
	au = ba
	Y = am
G:
	if au&128 != 0 {
		goto H
	}
	aC = au
	ac = Y
I:
	if aC&256 != 0 {
		goto J
	}
	ah = ac
	cu = aC
K:
	if cu&64 == 0 {
		A = ah
		goto u
	}
	cv = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cw < cv {
		goto L
	}
	cx = cw >> 5
M:
	F = cv
N:
	if cx <= F {
		A = ah
		goto u
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aR < 0 {
		goto O
	}
	aS = aR >> 5
P:
	if uint32(aS) <= uint32(F) {
		G = 65535
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aR&2 != 0 {
		goto Q
	}
	aT = eL
R:
	cy = aT + F<<1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if x&63488 != 55296 {
		G = x
		goto d
	}
	if x&1024 == 0 {
		goto S
	}
	if F <= 0 {
		G = x
		goto d
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cy-2))))
	if cB&64512 != 55296 {
		G = x
		goto d
	}
	G = x + cB<<10 - 56613888
d:
	aU = G
T:
	if uint32(aU) < 65536 {
		goto U
	}
	cC = 2
V:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eN = Fn26551(m, eM, aU)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		F = cC + F
		goto N
	}
	A = ah | 64
u:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cD&32 != 0 {
		goto W
	}
	cU = cD
	cV = A
X:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cV
	if cU&1073741824 == 0 {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	if cW == -1 {
		goto v
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cX = fr | cW
Y:
	m.G0 = d + 224
	return cX
a:
	return 0
F:
	r = m.G0
	bb = r + -64
	m.G0 = bb
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	an = base.I32_extend16_s(bc)
	da = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bc&17 != 0 {
		ao = 0
		goto w
	}
	if an&2 != 0 {
		ao = l1 + 6
		goto w
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = db
w:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an < 0 {
		goto Z
	}
	bd = an >> 5
aa:
	dd = Fn26553(m, da, ao, bd, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if be < 0 {
		goto ab
	}
	bf = be >> 5
ac:
	if dd != bf {
		goto ad
	}
	bg = 268435456
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ap < 0 {
		goto ae
	}
	aq = ap >> 5
af:
	if aq <= 0 {
		S = bg
		goto o
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ap&2 != 0 {
		goto ag
	}
	bh = dh
ah:
	ar = bh
	bi = aq
ai:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if uint32(di) < 128 {
		goto aj
	}
	k = r + -28
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(k))) = a6
	Fn25040(m, l1, 213, k, l3)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dk {
		goto ak
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	do = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(dl|(dm|(dn|(do|(dp|(dq|dr))))) == 0) == 0 {
		goto al
	}
	l = r + -56
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a7
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l))) = a7
	Fn25040(m, l1, 25, l, l3)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dt {
		goto am
	}
	as = 805306368
	bk = 0
	du = *(*int32)(unsafe.Add(a, uint32(l3)))
	if du <= bk {
		goto an
	}
	bl = bk
ao:
	if bl != 0 {
		J = as
		goto j
	}
	bm = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dw <= bm {
		goto ap
	}
	bn = bm
aq:
	if bn != 0 {
		J = as
		goto j
	}
	bo = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dy <= bo {
		goto ar
	}
	bp = bo
as:
	if bp != 0 {
		J = as
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dA|(dB|(dC|(dD|(dE|(dF|dG))))) == 0 {
		goto k
	}
	bq = 0
	dH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dH <= bq {
		goto at
	}
	br = bq
au:
	if br != 0 {
		goto k
	}
	bs = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dJ <= bs {
		goto av
	}
	bt = bs
aw:
	if bt != 0 {
		goto k
	}
	bu = 0
	dL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dL <= bu {
		goto ax
	}
	bv = bu
ay:
	if bv != 0 {
		goto k
	}
	J = 1073741824
j:
	at = J
x:
	S = at
o:
	m.G0 = bb - -64
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = S
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dN < S {
		goto az
	}
	bw = 0
aA:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = dO
	Y = bw
	goto G
Z:
	bd = dc
	goto aa
ab:
	bf = df
	goto ac
ad:
	S = 1610612736
	goto o
ae:
	aq = dg
	goto af
ag:
	bh = l1 + 6
	goto ah
aj:
	bj = bi - 1
	if bj != 0 {
		ar = ar + 2
		bi = bj
		goto ai
	}
	S = bg
	goto o
ak:
	at = 1610612736
	goto x
al:
	at = 536870912
	goto x
am:
	J = 1610612736
	goto j
an:
	dv = *(*int32)(unsafe.Add(a, uint32(r+-36)))
	bl = int32(uint32(dv)>>12) & 1
	goto ao
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(r+-44)))
	bn = int32(uint32(dx)>>9) & 1
	goto aq
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(r+-44)))
	bp = int32(uint32(dz)>>23) & 1
	goto as
k:
	J = 1342177280
	goto j
at:
	dI = *(*int32)(unsafe.Add(a, uint32(r+-56)))
	br = int32(uint32(dI)>>8) & 1
	goto au
av:
	dK = *(*int32)(unsafe.Add(a, uint32(r+-56)))
	bt = int32(uint32(dK)>>14) & 1
	goto aw
ax:
	dM = *(*int32)(unsafe.Add(a, uint32(r+-56)))
	bv = int32(uint32(dM)>>6) & 1
	goto ay
az:
	bw = 16
	goto aA
H:
	e = d + 72
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a8
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + 124
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307000
	dQ = Fn26564(m, e)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bx < 0 {
		goto aB
	}
	by = bx >> 5
aC:
	if 0 < by {
		goto aD
	}
aE:
	L = 0
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = 2
	ay = base.I32_div_s(bM, bN)
	if bM < bN {
		aB = L
		goto y
	}
	bO = 3
	bP = ay & bO
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bO) <= uint32(ay-1) {
		goto aF
	}
	bU = L
	bV = L
aG:
	ab = bQ + bV<<3
	bW = bU
	bX = bP
aH:
	eg = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	bY = eg + bW - eh
	bZ = bX - 1
	if bZ != 0 {
		ab = ab + 8
		bW = bY
		bX = bZ
		goto aH
	}
	aB = bY
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if b0 != 0 {
		goto aI
	}
	b1 = L
aJ:
	Fn26536(m, l2+12, e)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = Fn26540(m, e)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if 1 < b1+aB {
		goto aK
	}
	b2 = Y
aL:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = em
	ac = b2
	goto I
aB:
	by = dS
	goto aC
aD:
	K = 0
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if av < 0 {
		goto aN
	}
	aw = av >> 5
aO:
	if uint32(aw) <= uint32(K) {
		B = 65535
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if av&2 != 0 {
		goto aP
	}
	ax = dU
aQ:
	bz = ax + K<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if s&63488 != 55296 {
		B = s
		goto e
	}
	if s&1024 == 0 {
		goto aR
	}
	if K <= 0 {
		B = s
		goto e
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bz-2))))
	if bC&64512 != 55296 {
		B = s
		goto e
	}
	B = s + bC<<10 - 56613888
e:
	b = B
aS:
	if uint32(b) <= 55295 {
		goto aT
	}
	if uint32(b) <= 65535 {
		goto aU
	}
	if 1114111 < uint32(b) {
		Z = 4756
		goto p
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[89]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+dX<<1)+uint32(_consts[90]))))
	Z = b&31 + dY<<2
p:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[90]))))
	if dZ&31 == 9 {
		goto aV
	}
aW:
	if uint32(b) < 65536 {
		goto aX
	}
	bI = 2
aY:
	bJ = bI + K
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bK < 0 {
		goto aZ
	}
	bL = bK >> 5
a0:
	if bJ < bL {
		K = bJ
		goto aM
	}
	goto aE
aN:
	aw = dT
	goto aO
aP:
	ax = l1 + 6
	goto aQ
aR:
	bA = K + 1
	if bA == aw {
		B = s
		goto e
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ax+bA<<1))))
	if bB&64512 != 56320 {
		B = s
		goto e
	}
	b = s<<10 + bB - 56613888
	goto aS
aT:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[90]))))
	Z = b&31 + dV<<2
	goto p
aU:
	if uint32(b) < 56320 {
		goto a1
	}
	bD = 0
a2:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+bD)+uint32(_consts[90]))))
	Z = b&31 + dW<<2
	goto p
a1:
	bD = 640
	goto a2
aV:
	cY = float64(-1.23456789e+08)
	if uint32(b) <= 55295 {
		goto a3
	}
	if uint32(b) <= 65535 {
		goto a4
	}
	if 1114111 < uint32(b) {
		aa = 4756
		goto q
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[89]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+d2<<1)+uint32(_consts[90]))))
	aa = b&31 + d3<<2
q:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[90]))))
	i = int32(uint32(t) >> 6)
	if i == 0 {
		al = cY
		goto r
	}
	if uint32(t) <= 703 {
		goto a5
	}
	if uint32(t) <= 1343 {
		goto a6
	}
	if uint32(t) <= 11263 {
		goto a7
	}
	if uint32(t) <= 30719 {
		goto a8
	}
	if uint32(t) <= 49151 {
		goto a9
	}
	if uint32(t) <= 51455 {
		goto ba
	}
	if uint32(t) <= 52991 {
		goto bb
	}
	if 54015 < uint32(t) {
		al = cY
		goto r
	}
	bH = 1
	al = base.F64_div(base.F64_convert_i32_u(i<<(uint(bH)%32)&6|bH), base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(i-828)>>2))%32)))
r:
	q = al
b:
	d5 = Fn26533(m, e, b-base.I32_trunc_sat_f64_s(q))
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aW
a3:
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[90]))))
	aa = b&31 + d0<<2
	goto q
a4:
	if uint32(b) < 56320 {
		goto bc
	}
	bE = 0
bd:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+bE)+uint32(_consts[90]))))
	aa = b&31 + d1<<2
	goto q
bc:
	bE = 640
	goto bd
a5:
	q = base.F64_convert_i32_u(i - 1)
	goto b
a6:
	q = base.F64_convert_i32_u(i - 11)
	goto b
a7:
	q = base.F64_convert_i32_u(i - 21)
	goto b
a8:
	q = base.F64_div(base.F64_convert_i32_s(int32(uint32(i)>>4)-12), base.F64_convert_i32_u(i&15+1))
	goto b
a9:
	cZ = base.F64_convert_i32_u(int32(uint32(i)>>5) - 14)
	c = i & 31
	if uint32(c) < 2 {
		goto be
	}
	c0 = base.F64_mul(cZ, float64(10000))
	if uint32(c) < 6 {
		n = c0
		u = c - 2
		goto c
	}
	c1 = base.F64_mul(c0, float64(10000))
	if uint32(c) < 10 {
		n = c1
		u = c - 6
		goto c
	}
	c2 = base.F64_mul(c1, float64(10000))
	if uint32(c) < 14 {
		n = c2
		u = c - 10
		goto c
	}
	c3 = base.F64_mul(c2, float64(10000))
	if uint32(c) < 18 {
		n = c3
		u = c - 14
		goto c
	}
	c4 = base.F64_mul(c3, float64(10000))
	if uint32(c) < 22 {
		n = c4
		u = c - 18
		goto c
	}
	c5 = base.F64_mul(c4, float64(10000))
	if uint32(c) < 26 {
		n = c5
		u = c - 22
		goto c
	}
	c6 = base.F64_mul(c5, float64(10000))
	if uint32(c) < 30 {
		n = c6
		u = c - 26
		goto c
	}
	n = base.F64_mul(c6, float64(10000))
	u = c - 30
c:
	switch u - 1 {
	case 0:
	case 1:
		goto bf
	case 2:
		goto bg
	default:
		al = n
		goto r
	}
	q = base.F64_mul(n, float64(10))
	goto b
bf:
	q = base.F64_mul(n, float64(100))
	goto b
bg:
	q = base.F64_mul(n, float64(1000))
	goto b
be:
	n = cZ
	u = c + 2
	goto c
ba:
	bF = 2
	d4 = *(*int32)(unsafe.Add(a, uint32(i&3<<(uint(bF)%32))+uint32(_consts[91])))
	q = base.F64_convert_i32_u(d4 * (int32(uint32(i)>>(uint(bF)%32)) - 191))
	goto b
bb:
	bG = 1
	q = base.F64_div(base.F64_convert_i32_u(i<<(uint(bG)%32)&6|bG), base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(i-804)>>2))%32)))
	goto b
aX:
	bI = 1
	goto aY
aZ:
	bL = d7
	goto a0
aF:
	o = bQ
	bR = L
	bS = L
bh:
	d8 = *(*int32)(unsafe.Add(a, uint32(o+28)))
	d9 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ea = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bT = 4
	eb = *(*int32)(unsafe.Add(a, uint32(o+bT)))
	ec = *(*int32)(unsafe.Add(a, uint32(o+24)))
	ed = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	ef = *(*int32)(unsafe.Add(a, uint32(o+8)))
	az = d8 + (d9 + (ea + (eb + bR))) - (ec + (ed + (ee + ef)))
	aA = bS + bT
	if ay&1073741820 != aA {
		o = o + 32
		bR = az
		bS = aA
		goto bh
	}
	if bP == 0 {
		aB = az
		goto y
	}
	bU = az
	bV = aA
	goto aG
aI:
	ei = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b1 = ei
	goto aJ
aK:
	b2 = Y | 128
	goto aL
J:
	aD = 0
	en = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if b3 < aD {
		goto bi
	}
	b4 = b3 >> 5
bj:
	if 0 < b4 {
		goto bk
	}
bl:
	cs = -1
bm:
	if cs == -1 {
		goto bn
	}
	ct = ac | 256
bo:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = ct
	cu = eI
	goto K
bi:
	b4 = en
	goto bj
bk:
	C = aD
	aE = aD
bp:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aF < 0 {
		goto bq
	}
	aG = aF >> 5
br:
	if uint32(aG) <= uint32(C) {
		D = 65535
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aF&2 != 0 {
		goto bs
	}
	aH = ep
bt:
	b5 = aH + C<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if v&63488 != 55296 {
		D = v
		goto f
	}
	if v&1024 == 0 {
		goto bu
	}
	if C <= 0 {
		D = v
		goto f
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b5-2))))
	if b8&64512 != 55296 {
		D = v
		goto f
	}
	D = v + b8<<10 - 56613888
f:
	p = D
bv:
	if aE&1 == 0 {
		goto z
	}
	if p != 775 {
		goto z
	}
	cs = C
	goto bm
bq:
	aG = eo
	goto br
bs:
	aH = l1 + 6
	goto bt
bu:
	b6 = C + 1
	if b6 == aG {
		D = v
		goto f
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aH+b6<<1))))
	if b7&64512 != 56320 {
		D = v
		goto f
	}
	p = v<<10 + b7 - 56613888
	goto bv
z:
	b9 = Fn25627(m, p)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if b9 != 0 {
		goto bw
	}
	ca = 0
bx:
	if ca == 0 {
		goto by
	}
	cn = aE
bz:
	if uint32(p) < 65536 {
		goto bA
	}
	co = 2
bB:
	cp = co + C
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cq < 0 {
		goto bC
	}
	cr = cq >> 5
bD:
	if cp < cr {
		C = cp
		aE = cn
		goto bp
	}
	goto bl
bw:
	ca = base.B2i32(b9 != 230)
	goto bx
by:
	aI = m.G0
	j = aI + -64
	m.G0 = j
	ad = 1
	cb = p - 105
	if base.B2i32(uint32(cb) <= 3)&base.B2i32(cb != 2) != 0 {
		V = ad
		goto l
	}
	if p == 305 {
		V = ad
		goto l
	}
	if p == 567 {
		V = ad
		goto l
	}
	er = Fn26709(m, p, 27)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er != 0 {
		V = ad
		goto l
	}
	et = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(et)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24307284
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25041(m, eu, p, j)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if cc < 0 {
		goto bE
	}
	ae = cc >> 5
bF:
	ex = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ce = base.I32_extend16_s(cd)
	if ce < 0 {
		goto bG
	}
	aJ = ce >> 5
bH:
	if ae < aJ {
		goto bI
	}
	aK = aJ
bJ:
	cf = 0
	if cf <= ae {
		goto bK
	}
	aL = cf
bL:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cd&2 != 0 {
		goto bM
	}
	aM = ey
bN:
	if aL <= 0 {
		O = aL
		goto A
	}
	aN = 1
	T = aK
bO:
	cg = 1
	af = T - cg
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(aM+af<<(uint(cg)%32)))))
	if ez&64512 != 56320 {
		goto bP
	}
	if uint32(T) < 2 {
		N = af
		goto B
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aM+T<<1-4))))
	if eA&64512 == 55296 {
		goto bQ
	}
	ch = af
bR:
	N = ch
B:
	if aN < 2 {
		O = N
		goto A
	}
	if 0 < N {
		aN = aN - 1
		T = N
		goto bO
	}
	O = N
A:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aO < 0 {
		goto bS
	}
	aP = aO >> 5
bT:
	if uint32(aP) <= uint32(O) {
		E = 65535
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aO&2 != 0 {
		goto bU
	}
	aQ = eC
bV:
	ci = aQ + O<<1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if w&63488 != 55296 {
		E = w
		goto g
	}
	if w&1024 == 0 {
		goto bW
	}
	if O <= 0 {
		E = w
		goto g
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ci-2))))
	if cl&64512 != 55296 {
		E = w
		goto g
	}
	E = w + cl<<10 - 56613888
g:
	P = E
bX:
	if p != P {
		goto bY
	}
bZ:
	U = 0
m:
	eF = Fn26647(m, j)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	V = U
l:
	m.G0 = j - -64
	cn = V
	goto bz
bE:
	ae = ew
	goto bF
bG:
	aJ = ex
	goto bH
bI:
	aK = ae
	goto bJ
bK:
	aL = aK
	goto bL
bM:
	aM = aI + -58
	goto bN
bP:
	N = af
	goto B
bQ:
	ch = T - 2
	goto bR
bS:
	aP = eB
	goto bT
bU:
	aQ = aI + -58
	goto bV
bW:
	cj = O + 1
	if cj == aP {
		E = w
		goto g
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+cj<<1))))
	if ck&64512 != 56320 {
		E = w
		goto g
	}
	P = w<<10 + ck - 56613888
	goto bX
bY:
	ag = 1
	cm = P - 105
	if base.B2i32(uint32(cm) <= 3)&base.B2i32(cm != 2) != 0 {
		U = ag
		goto m
	}
	if P == 305 {
		U = ag
		goto m
	}
	if P == 567 {
		U = ag
		goto m
	}
	eD = Fn26709(m, P, 27)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 0 {
		U = ag
		goto m
	}
	goto bZ
bA:
	co = 1
	goto bB
bC:
	cr = eH
	goto bD
bn:
	ct = ac
	goto bo
L:
	cx = eJ
	goto M
O:
	aS = eK
	goto P
Q:
	aT = l1 + 6
	goto R
S:
	cz = F + 1
	if cz == aS {
		G = x
		goto d
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aT+cz<<1))))
	if cA&64512 != 56320 {
		G = x
		goto d
	}
	aU = x<<10 + cA - 56613888
	goto T
U:
	cC = 1
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 24307284
	eP = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(eP)
	cE = *(*int32)(unsafe.Add(a, _consts[92]))
	eQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	eS = m.T0[eR].(func(*base.Module, int32, int32, int32, int32) int32)(m, cE, l1, d+8, l3)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = d + 72
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a9
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(eV)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 124
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307000
	if cF < 0 {
		goto b0
	}
	W = cF >> 5
b1:
	if W <= 0 {
		X = A
		goto n
	}
	Q = 0
	aV = am
b2:
	aW = d + 8
	eW = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(aW)+4)))
	if aX < 0 {
		goto b3
	}
	aY = aX >> 5
b4:
	if uint32(aY) <= uint32(Q) {
		H = 65535
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if aX&2 != 0 {
		goto b5
	}
	aZ = eX
b6:
	cG = aZ + Q<<1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if y&63488 != 55296 {
		H = y
		goto h
	}
	if y&1024 == 0 {
		goto b7
	}
	if Q <= 0 {
		H = y
		goto h
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cG-2))))
	if cJ&64512 != 55296 {
		H = y
		goto h
	}
	H = y + cJ<<10 - 56613888
h:
	g = H
b8:
	if uint32(g) < 65536 {
		goto b9
	}
	cK = 2
ca:
	ai = cK + Q
	if uint32(g) <= 55295 {
		goto cb
	}
	if uint32(g) <= 65535 {
		goto cc
	}
	if 1114111 < uint32(g) {
		aj = 4756
		goto s
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[89]))))
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+e0<<1)+uint32(_consts[90]))))
	aj = g&31 + e1<<2
s:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[90]))))
	if e2&31 != 6 {
		cS = ai
		goto C
	}
	if aV == 0 {
		a5 = ai
		cT = g
		goto D
	}
	e3 = Fn26533(m, f, aV)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = Fn26551(m, f, g)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 != 0 {
		goto E
	}
	e7 = Fn26533(m, f, g)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if W <= ai {
		X = A
		goto n
	}
	R = ai
cd:
	a0 = d + 8
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(a0)+4)))
	if a1 < 0 {
		goto ce
	}
	a2 = a1 >> 5
cf:
	if uint32(a2) <= uint32(R) {
		I = 65535
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if a1&2 != 0 {
		goto cg
	}
	a3 = fa
ch:
	cM = a3 + R<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	if z&63488 != 55296 {
		I = z
		goto i
	}
	if z&1024 == 0 {
		goto ci
	}
	if R <= 0 {
		I = z
		goto i
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cM-2))))
	if cP&64512 != 55296 {
		I = z
		goto i
	}
	I = z + cP<<10 - 56613888
i:
	h = I
cj:
	if uint32(h) < 65536 {
		goto ck
	}
	cQ = 2
cl:
	a4 = cQ + R
	if uint32(h) <= 55295 {
		goto cm
	}
	if uint32(h) <= 65535 {
		goto cn
	}
	if 1114111 < uint32(h) {
		ak = 4756
		goto t
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[89]))))
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+fd<<1)+uint32(_consts[90]))))
	ak = h&31 + fe<<2
t:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[90]))))
	if ff&31 != 6 {
		goto co
	}
	fi = Fn26551(m, f, h)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi != 0 {
		goto E
	}
	fk = Fn26533(m, f, h)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if a4 < W {
		R = a4
		goto cd
	}
	X = A
n:
	fm = Fn26540(m, f)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = Fn26647(m, d+8)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cU = fq
	cV = X
	goto X
b0:
	W = eU
	goto b1
cp:
	X = A
	goto n
b3:
	aY = eW
	goto b4
b5:
	aZ = d + 14
	goto b6
b7:
	cH = Q + 1
	if cH == aY {
		H = y
		goto h
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+cH<<1))))
	if cI&64512 != 56320 {
		H = y
		goto h
	}
	g = y<<10 + cI - 56613888
	goto b8
b9:
	cK = 1
	goto ca
D:
	if a5 < W {
		Q = a5
		aV = cT
		goto b2
	}
	goto cp
C:
	a5 = cS
	cT = 0
	goto D
cb:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[90]))))
	aj = g&31 + eY<<2
	goto s
cc:
	if uint32(g) < 56320 {
		goto cq
	}
	cL = 0
cr:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+cL)+uint32(_consts[90]))))
	aj = g&31 + eZ<<2
	goto s
cq:
	cL = 640
	goto cr
E:
	X = A | 32
	goto n
ce:
	a2 = e9
	goto cf
cg:
	a3 = d + 14
	goto ch
ci:
	cN = R + 1
	if cN == a2 {
		I = z
		goto i
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(a3+cN<<1))))
	if cO&64512 != 56320 {
		I = z
		goto i
	}
	h = z<<10 + cO - 56613888
	goto cj
ck:
	cQ = 1
	goto cl
cm:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[90]))))
	ak = h&31 + fb<<2
	goto t
cn:
	if uint32(h) < 56320 {
		goto cs
	}
	cR = 0
ct:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+cR)+uint32(_consts[90]))))
	ak = h&31 + fc<<2
	goto t
cs:
	cR = 640
	goto ct
co:
	fg = Fn26564(m, f)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cS = a4
	goto C
v:
	fs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cX = fs
	goto Y
}
func Fn26000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, a3, b, a4, a5, J, a6, a7, x, K, L, a8, ah, y, ai, aj int32
	var a9, ak, ba, N, f, al, bb, am, bc, an, bd, be, ao, ap, j, aq int32
	var O, n, ar, c, z, as, bf, at, bg, bh, au, bi, bj, bk, A, bl int32
	var P, av, g, aw, Q, bm, B, bn, bo, bp, bq, br, ax, R, S, C int32
	var ay, h, e, T, k, i, o, U, az, aA, bs, aB, V, aC, aD, aE int32
	var D, W, aF, aG, aH, aI, X, aJ, p, q, r, bt, aK, aL, aM, aN int32
	var aO, Y, aP, Z, aa, bu, bv, bw, bx, E, s, aQ, ab, ac, by, ad int32
	var aR, l, aS, t, u, aT, d, v, aU, bz, aV, bA, bB, aW, bC, bD int32
	var bE, F, bF, ae, af, aX, bG, G, H, ag, aY, aZ, a0, bH, a1, bI int32
	var bJ, a2, bK, I, bL, bM, bN int32
	w = 0
	a3 = m.G0
	b = a3 - 32
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if a4 <= l1 {
		N = w
		goto k
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if a5 != 0 {
		goto s
	}
t:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	ak = a7
u:
	if ak&1 == 0 {
		N = w
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = base.B2i32(uint32(ba-5) < 2)
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	al = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bb+l1))))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(am)
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = bc + am&1<<2
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	if l1 != 0 {
		g = l3
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ao <= 0 {
		g = l3
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	j = ao
v:
	if j <= 0 {
		g = l3
		goto b
	}
	aq = 1
	O = j - aq
	n = int32(*(*uint16)(unsafe.Add(a, uint32(ap+O<<(uint(aq)%32)))))
	if n&64512 != 56320 {
		goto w
	}
	if j == 1 {
		c = n
		z = 0
		goto e
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ap+j<<1-4))))
	if ar&64512 != 55296 {
		c = n
		z = O
		goto e
	}
	c = n + ar<<10 - 56613888
	z = j - 2
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if as != 0 {
		goto x
	}
y:
	if uint32(c) <= 55295 {
		goto z
	}
	if uint32(c) <= 65535 {
		goto A
	}
	if 1114111 < uint32(c) {
		A = 3796
		goto f
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[93]))))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bj<<1)+uint32(_consts[94]))))
	A = c&31 + bk<<2
f:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[94]))))
	P = bl & 31
B:
	if 22 < P {
		goto C
	}
	av = P
D:
	switch av & 255 {
	case 0:
		goto E
	case 1, 13:
		goto F
	default:
		j = z
		goto v
	case 7:
		g = l3
		goto b
	}
G:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if x <= 0 {
		y = w
		goto l
	}
	K = J
	L = w
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if l1 < a8 {
		y = L
		goto l
	}
	ah = L + 1
	if x != ah {
		K = K + 8
		L = ah
		goto H
	}
	y = x
l:
	ai = x - 1
	if y < ai {
		goto I
	}
	aj = ai
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(J+aj<<3)+4))
	ak = a9
	goto u
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 <= l1 {
		goto G
	}
	goto t
I:
	aj = y
	goto J
b:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	if aw != 22 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if Q < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = Q - 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	B = bm + Q<<4
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(B)+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	R = bp
	S = bq
K:
	if l2 < l1 {
		ab = R
		ac = S
		goto g
	}
	C = l2 - 1
	if l1 < C {
		goto L
	}
	ay = C
M:
	h = l1
	e = l1
	T = R
	k = -1
	i = S
	o = 1
N:
	if l2 <= e {
		goto O
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	if V == 7 {
		goto P
	}
Q:
	if N == 0 {
		goto R
	}
	switch V - 2 {
	case 0:
		goto S
	default:
	case 11:
		p = 1
		q = k
		r = o
		goto c
	}
R:
	p = V
	q = k
	r = o
c:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[95]))))
	aK = q
	aL = r
	aM = bt
T:
	aN = T & 65535 << 4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+24043888+aM&255))))
	Y = int32(uint32(aO) >> 5)
	if Y != 0 {
		goto U
	}
	aP = 1
V:
	if l2 == e {
		goto W
	}
	Z = Y
X:
	if Z == 0 {
		goto Y
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[96]))))
	switch Z - 1 {
	case 0:
		goto Z
	case 1:
		E = e
		s = i
		goto d
	case 2:
		goto aa
	case 3:
		goto ab
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	g = 0
	goto b
F:
	g = 1
	goto b
w:
	c = n
	z = O
	goto e
x:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, bf, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if at != 23 {
		P = at
		goto B
	}
	goto y
a:
	return
z:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[94]))))
	A = c&31 + bh<<2
	goto f
A:
	if uint32(c) < 56320 {
		goto ac
	}
	au = 0
ad:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+au)+uint32(_consts[94]))))
	A = c&31 + bi<<2
	goto f
ac:
	au = 640
	goto ad
C:
	av = 10
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn26004(m, l0, b, g, l1, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if aw == 17 {
		goto ae
	}
	ax = 0
af:
	R = ax & 255
	S = l1
	goto K
ae:
	ax = g + 1
	goto af
g:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 != by {
		G = l4
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ad <= 0 {
		G = l4
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	l = 0
n:
	if ad <= l {
		G = l4
		goto h
	}
	aS = 1
	t = l + aS
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aR+l<<(uint(aS)%32)))))
	if u&64512 != 55296 {
		d = u
		v = t
		goto i
	}
	if ad == t {
		d = u
		v = t
		goto i
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aR+t<<1))))
	if aT&64512 != 56320 {
		d = u
		v = t
		goto i
	}
	d = u<<10 + aT - 56613888
	v = l + 2
i:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if aU != 0 {
		goto ag
	}
ah:
	if uint32(d) <= 55295 {
		goto ai
	}
	if uint32(d) <= 65535 {
		goto aj
	}
	if 1114111 < uint32(d) {
		F = 3796
		goto j
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[93]))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+bD<<1)+uint32(_consts[94]))))
	F = d&31 + bE<<2
j:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[94]))))
	ae = bF & 31
ak:
	if 22 < ae {
		goto al
	}
	af = ae
am:
	aX = af & 255
	if 13 < uint32(aX) {
		l = v
		goto n
	}
	if int32(base.Ui32(int32(8231))>>(uint(aX)%32))&1 == 0 {
		l = v
		goto n
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(af&255)+uint32(_consts[97]))))
	G = bG
h:
	H = l2 - 1
	if l1 < H {
		goto an
	}
ao:
	if l1 < H {
		goto ap
	}
	a0 = H
aq:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	a1 = bH
ar:
	if a1&254 != 20 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bI <= l2 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	a2 = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = a2
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	I = bK + a2<<4
	*(*uint16)(unsafe.Add(a, uint32(I)+12)) = uint16(ab)
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ac
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
p:
	m.G0 = b + 32
	return
L:
	ay = l1
	goto M
as:
	ab = aQ
	ac = s
	goto g
O:
	if l1 < C {
		goto at
	}
au:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+ay))))
	aB = bs
av:
	if aB&254 != 20 {
		aK = k
		aL = o
		aM = l4
		goto T
	}
	ab = T
	ac = i
	goto g
at:
	U = C
aw:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U+f))))
	if int32(1)<<(uint(az)%32)&382976 == 0 {
		aB = az
		goto av
	}
	aA = U - 1
	if l1 < aA {
		U = aA
		goto aw
	}
	goto au
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = -1
	goto Q
S:
	if e < k {
		aI = k
		X = o
		goto q
	}
	aC = 1
	aD = 2
	aE = e + aC
	if l2 <= aE {
		goto ax
	}
	D = aE
ay:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+D))))
	if int32(1)<<(uint(W)%32)&8195 != 0 {
		goto az
	}
	aF = 0
aA:
	if aF != 0 {
		aI = D
		X = W
		goto q
	}
	aG = 1
	aH = D + aG
	if aH < l2 {
		D = aH
		goto ay
	}
	p = aD
	q = l2
	r = aG
	goto c
q:
	if X == 13 {
		goto aB
	}
	aJ = 2
aC:
	p = aJ
	q = aI
	r = X
	goto c
ax:
	p = aD
	q = l2
	r = aC
	goto c
az:
	aF = base.B2i32(uint32(W) <= 13)
	goto aA
aB:
	aJ = 5
	goto aC
d:
	aQ = aO & 31
	if l2 != e {
		h = E
		e = e + 1
		T = aQ
		k = aK
		i = s
		o = aL
		goto N
	}
	goto as
U:
	aP = Y
	goto V
W:
	Z = aP
	goto X
Y:
	E = h
	s = i
	goto d
r:
	E = h
	s = e
	goto d
ab:
	Fn26004(m, l0, b, aa&255, i, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	E = e
	s = h
	goto d
aa:
	Fn26004(m, l0, b, aa&255, i, h)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn26004(m, l0, b, 4, h, e)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto r
Z:
	Fn26004(m, l0, b, aa&255, i, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto r
ag:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, bz, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aV != 23 {
		ae = aV
		goto ak
	}
	goto ah
ai:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[94]))))
	F = d&31 + bB<<2
	goto j
aj:
	if uint32(d) < 56320 {
		goto aD
	}
	aW = 0
aE:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+aW)+uint32(_consts[94]))))
	F = d&31 + bC<<2
	goto j
aD:
	aW = 640
	goto aE
al:
	af = 10
	goto am
an:
	ag = H
aF:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ag+f))))
	if int32(1)<<(uint(aY)%32)&382976 == 0 {
		a1 = aY
		goto ar
	}
	aZ = ag - 1
	if l1 < aZ {
		ag = aZ
		goto aF
	}
	goto ao
ap:
	a0 = l1
	goto aq
o:
	Fn26004(m, l0, b, G&255, l2, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn26132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, N, aW, b, aX, ae, p, q, O, af, aY, u, aZ, P, Q, R int32
	var S, j, k, T, v, a0, U, a1, V, W, X, ag, a2, ah, a3, Y int32
	var a4, a5, Z, a6, c, a7, ai, aj, ak, a8, aa, al, a9, am, an, ao int32
	var ba, bb, ap, aq, ar, as, at, au, av, aw, ax, ay, bc, w, x, y int32
	var z, A, B, C, D, E, bd, be, bf, bg, bh, bi, r, az, aA, e int32
	var d, ab, aB, aC, aD, aE, aF, aG, bj, aH, s, F, aI, aJ, aK, G int32
	var aL, aM, aN, bk, aO, t, H, ac, bl, bm, bn, aP, aQ, aR, aS, l int32
	var I, f, g, h, J, i, n, bo, bp, aT, bq, br, K, aU, bs, bt int32
	var o, aV, bu, bv, L, bw, bx, by, bz, bA int32
	ad = l5
	N = 0
	aW = m.G0
	b = aW - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if l6 == N {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aX {
		goto a
	}
	if l0 == 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if l3 != 0 {
		goto k
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
a:
	m.G0 = b + 32
	return
k:
	if 2147483649 <= uint32(l4) {
		goto l
	}
	ae = l4 + 2147483647
m:
	p = l4 - base.B2i32(ae == l4)
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(p) < uint32(q) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(O) {
		goto b
	}
	af = p - q
	if base.B2i32(uint32(q) < uint32(p))&base.B2i32(2147483646 < uint32(af)) != 0 {
		goto b
	}
	if af&1 != 0 {
		goto b
	}
	if base.B2i32(uint32(l2) <= uint32(O))|base.B2i32(0 <= l2-O) != 0 {
		goto n
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
n:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(l0)+63)))
	if 0 < aY {
		goto o
	}
p:
	if ad != 0 {
		goto i
	}
	if q != p {
		goto i
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+253)))
	if 0 <= a3 {
		goto a
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	a4 = 28
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	Z = 0
	a6 = m.G0
	c = a6 - 48
	m.G0 = c
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if Y != 0 {
		goto q
	}
	ak = 0
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	aa = ak
	al = a8
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = int32(*(*int8)(unsafe.Add(a, uint32(l0)+253)))
	if 0 <= an {
		goto t
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = an << 1
	aq = 0 - ap
	if aq != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - ap
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	as = aa
	at = -1
	au = ba
	av = bb
	aw = am
w:
	ax = l0 + 112
	ay = l0 + 184
	bc = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = as
	x = at
	y = bc
	z = Y
	A = aw
	B = am
	C = au
	D = av
	E = a9
e:
	if 0 < y {
		r = 1
		goto c
	}
	m.T0[al].(func(*base.Module, int32, int32))(m, b, l6)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < be {
		r = 1
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bf == 0 {
		r = 1
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bg != bh {
		r = 1
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = base.B2i32(bi != 0)
c:
	az = 0
	aA = w
	e = x
	d = z
	ab = A
	aB = B
	aC = C
	aD = az
	aE = D
	aF = E
	aG = az
x:
	if d == 0 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = bj - aF
	if aH <= 0 {
		goto z
	}
	s = d + aH<<2
	if e < 0 {
		goto A
	}
	F = e - aD
B:
	if F == 0 {
		goto g
	}
	if F <= 0 {
		goto C
	}
	G = d
D:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 <= aL {
		goto E
	}
F:
	aM = G + 4
	if uint32(aM) < uint32(s) {
		G = aM
		goto D
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	aN = s
G:
	if e < 0 {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aO = (bk-aB)>>1 + e
I:
	t = aN
	H = aO
J:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l0)+253)))
	if ac < 0 {
		goto K
	}
L:
	l = aA
	I = H
	f = ab
	g = aC
	h = aE
M:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l6)))
	if n <= 0 {
		goto N
	}
	if aG|base.B2i32(uint32(n-13) < 4294967293) != 0 {
		goto O
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = bt
	aV = base.B2i32(n != 10)
P:
	if uint32(o) <= 65535 {
		goto Q
	}
	bu = o&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l0)+114)) = uint16(bu)
	bv = int32(uint32(o)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(bv)
	L = 2
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(L)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[bx].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, bw, b, ax, L, o, aV, l6)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto f
	}
	aA = l
	e = I
	d = t
	ab = f
	aB = i
	aC = g
	aD = L
	aE = h
	aF = J
	aG = 1
	goto x
l:
	ae = -1
	goto m
o:
	u = b + 28
	if u != 0 {
		goto S
	}
	P = 0
T:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(l0)+63)))
	if 0 < R {
		goto U
	}
	X = P
	ag = Q
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(a2)
	if X != 0 {
		goto W
	}
X:
	ah = 0
Y:
	if ah != 0 {
		goto a
	}
	goto p
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	P = aZ
	goto T
U:
	S = l0 + 76
	j = P
	k = N
Z:
	T = Q + k
	if l2 == T {
		goto aa
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+S))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a1)
	if j != 0 {
		goto ab
	}
	V = 0
ac:
	W = k + 1
	if R != W {
		j = V
		k = W
		goto Z
	}
	X = V
	ag = Q + W
	goto V
aa:
	v = 0
ad:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+(k+S)))))
	*(*uint8)(unsafe.Add(a, uint32(v+S))) = uint8(a0)
	U = v + 1
	if U+k < R {
		v = U
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(U)
	if j != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 15
	ah = 1
	goto Y
ae:
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	goto af
ab:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	V = j + 4
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	goto X
q:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	if aj != 0 {
		aa = Z
		al = aj
		goto s
	}
	ak = -1
	goto r
t:
	ao = 0
	as = ao
	at = aa
	au = Z
	av = Z
	aw = ao
	goto w
u:
	base.MemoryCopy(m, c, l0+184, aq)
	goto v
ag:
	m.G0 = c + 48
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	goto a
f:
	return
y:
	t = 0
	H = e
	goto J
z:
	aN = d
	goto G
A:
	F = -1
	goto B
C:
	aI = d + 4
	if uint32(aI) < uint32(s) {
		goto ah
	}
	aJ = aI
ai:
	aK = (d^-1+aJ)&-4 + 4
	if aK == 0 {
		goto g
	}
	base.MemoryFill(m, d, int32(255), aK)
	goto g
ah:
	aJ = s
	goto ai
E:
	*(*int32)(unsafe.Add(a, uint32(G))) = F + aL
	goto F
H:
	aO = e
	goto I
K:
	if ab != 0 {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 5
		goto L
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = ac << 1
	aQ = 0 - aP
	if aQ != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - aP
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	aS = H + ac
	l = H
	I = aS | aS>>31
	f = bn
	g = bl
	h = bm
	goto M
aj:
	base.MemoryCopy(m, c, ay, aQ)
	goto ak
d:
	goto ag
N:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(bo) {
		goto al
	}
	if f != 0 {
		goto am
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bp == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aT != 0 {
		goto an
	}
	if r != 0 {
		w = l
		x = I
		y = n
		z = t
		A = 0
		B = i
		C = g
		D = h
		E = J
		goto e
	}
	Fn26133(m, l0, 2, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto f
	}
	goto d
al:
	w = l
	x = I
	y = n
	z = t
	A = f
	B = i
	C = g
	D = h
	E = J
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(g)
	w = l
	x = l
	y = n
	z = t
	A = 0
	B = i
	C = g
	D = h
	E = J
	goto e
an:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 11
	o = aT
	aV = 1
	goto P
O:
	if f == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = (br - i) >> 1
	if 0 < K {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(g)
	goto d
ao:
	if K <= 0 {
		goto j
	}
	aU = K << 1
	if aU == 0 {
		goto j
	}
	base.MemoryCopy(m, ay, i, aU)
j:
	bs = 0 - K
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(bs)
	goto ap
Q:
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(o)
	L = 1
	goto R
}
func Fn26507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, bx, b, ah, H, by, I, bz, bA, bB, i, ai, l, aj, bC, ak int32
	var al, am, an, ao, bD, j, bE, q, u, ap, aq, bF, ar, v, w, x int32
	var J, as, K, at, L, au, c, av, aw, ax, bG, ay, bH, bI, bJ, y int32
	var bK, az, aA, N, aB, bL, z, bM, bN, aC, r, bO, aD, aE, bP, bQ int32
	var d, h, bR, aF, bS, A, O, aG, bT, aH, aI, aJ, P, aK, Q, aL int32
	var aM, aN, aO, aP, B, aQ, bU, bV, bW, C, s, D, p, aR, aS, bX int32
	var aT, aU, aV, aW, bY, bZ, aX, aY, aZ, a0, R, a1, S, E, b0, b1 int32
	var a2, a3, a4, a5, b2, a6, b3, T, a7, a8, U, a9, V, b4, ba, b5 int32
	var bb, bc, bd, be, bf, b6, bg, bh, W, X, bi, bj, bk, Y, bl, F int32
	var Z, b7, aa, bm, bn, ab, bo, ac, bp, ad, bq, br, b8, t, b9, bs int32
	var ae, af, k, ag, bt, ca, cb, bu, bv, bw, e, f, g, n, o int32
	_, _, _ = bY, b7, ca
	G = 0
	bx = m.G0
	b = bx - 400
	m.G0 = b
	ah = 120
	base.MemoryFill(m, b+128, G, ah)
	base.MemoryFill(m, b, G, ah)
	H = 65535
	if l2 == G {
		n = b
		o = H
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < by {
		n = b
		o = H
		goto c
	}
	I = 1
	if 3 < l0 {
		e = l2
		f = b
		g = I
		goto a
	}
	if l1 == 0 {
		e = l2
		f = b
		g = I
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bz == 0 {
		e = l2
		f = b
		g = I
		goto a
	}
	bA = Fn26499(m, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto f
	}
	if bA == 0 {
		n = b
		o = H
		goto c
	}
	i = -3
j:
	ai = b + 128 + i
	l = int32(*(*int8)(unsafe.Add(a, uint32(l1+i+3))))
	if l == 0 {
		goto k
	}
	if uint32((l-97)&255) < 26 {
		goto l
	}
	aj = l
m:
	bC = base.I32_extend8_s(aj)
	*(*uint8)(unsafe.Add(a, uint32(ai+3))) = uint8(bC)
	if uint32((l-65)&255) < 26 {
		goto n
	}
	ak = l
o:
	*(*uint8)(unsafe.Add(a, uint32(i+b+3))) = uint8(ak)
	al = i + 1
	if al != 117 {
		i = al
		goto j
	}
	bv = l2
	bw = b
p:
	e = bv
	f = bw
	g = 12
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	n = f
	o = 65535
c:
	m.G0 = n + 400
	return o
f:
	return 0
k:
	am = i + b
	an = 3
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(am+an))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(ai+an))) = uint8(ao)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bD == 60 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aD = r + bO
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		ae = l0
		af = l2
		k = b
		ag = r
		goto g
	}
	if l0&-3 != 0 {
		ae = l0
		af = l2
		k = b
		ag = r
		goto g
	}
	bP = l0
	bQ = l2
	d = b
	h = aD + 4
	bR = r
	aF = aE
r:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch bS {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	bs = aF - 1
	if bs != 0 {
		h = h + b9
		aF = bs
		goto r
	}
	ae = bP
	af = bQ
	k = d
	ag = bR
g:
	*(*int32)(unsafe.Add(a, uint32(k)+336)) = k + 128
	*(*int32)(unsafe.Add(a, uint32(k)+340)) = 65535
	bt = 0
	ca = Fn26508(m, ag, bt, 1114112, bt, k+336, ae)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)+340))
	if bu != 65535 {
		n = k
		o = bu
		goto c
	}
	bv = af
	bw = k
	goto p
l:
	aj = l - 32
	goto m
n:
	ak = l | 32
	goto o
q:
	j = 12
	if l0 != 2 {
		e = l2
		f = b
		g = j
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
	if bE != 62 {
		e = l2
		f = b
		g = j
		goto a
	}
	q = i + 2
	if 3 <= uint32(q) {
		goto u
	}
	if i != 0 {
		e = l2
		f = b
		g = j
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ar = bF
	v = 2
v:
	if ar&255 != 45 {
		e = l2
		f = b
		g = j
		goto a
	}
	if 7 < uint32(i-v) {
		e = l2
		f = b
		g = j
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(v+b))) = uint8(w)
	x = v + 1
	if uint32(x) < uint32(q) {
		goto w
	}
	c = w
x:
	if c < 64976 {
		goto h
	}
	av = 30
	if uint32(c) < 65008 {
		N = av
		goto i
	}
	if 1114111 < uint32(c) {
		goto h
	}
	aw = 65534
	if c&aw == aw {
		N = av
		goto i
	}
h:
	if c&-1024 == 55296 {
		goto y
	}
	ax = 32
z:
	if uint32(c) <= 55295 {
		goto A
	}
	if uint32(c) <= 65535 {
		goto B
	}
	if 1114111 < uint32(c) {
		y = 4756
		goto e
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[89]))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bI<<1)+uint32(_consts[90]))))
	y = c&31 + bJ<<2
e:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[90]))))
	az = bK & 31
	if az == 18 {
		goto C
	}
	aA = az
D:
	N = aA
i:
	if uint32(x) < uint32(q) {
		goto E
	}
	aB = x
F:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aB))) = uint8(bL)
	z = w
G:
	bM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	bN = Fn27948(m, b|1, bM)
	a = m.M
	if bN == 0 {
		goto H
	}
	aC = z + 4
	if aC != 132 {
		z = aC
		goto G
	}
	e = l2
	f = b
	g = j
	goto a
u:
	u = i + 1
I:
	ap = u - 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u+b))))
	if aq == 45 {
		goto J
	}
	if 2 < uint32(u) {
		u = ap
		goto I
	}
J:
	ar = aq
	v = ap + 1
	goto v
w:
	J = x
	as = w
K:
	K = int32(*(*int8)(unsafe.Add(a, uint32(J+b))))
	if 10 <= uint32((K-48)&255) {
		goto L
	}
	at = -48
M:
	L = as<<4 + at + K
	if 1114111 < L {
		e = l2
		f = b
		g = j
		goto a
	}
	au = J + 1
	if uint32(au) < uint32(q) {
		J = au
		as = L
		goto K
	}
	c = L
	goto x
L:
	if 5 < uint32((K-97)&255) {
		e = l2
		f = b
		g = j
		goto a
	}
	at = -87
	goto M
y:
	ax = 31
	goto z
A:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[90]))))
	y = c&31 + bG<<2
	goto e
B:
	if uint32(c) < 56320 {
		goto N
	}
	ay = 0
O:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ay)+uint32(_consts[90]))))
	y = c&31 + bH<<2
	goto e
N:
	ay = 640
	goto O
C:
	aA = ax
	goto D
E:
	aB = q
	goto F
H:
	if N&255<<2 != z {
		e = l2
		f = b
		g = j
		goto a
	}
	n = b
	o = c
	goto c
d:
	if t != 65535 {
		n = d
		o = t
		goto c
	}
	goto b
t:
	C = h + 12
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	D = C + s<<1
	p = d + 128
P:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aR == 0 {
		goto Q
	}
	aS = 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bX == aR {
		D = D + aS
		p = p + aS
		goto P
	}
	t = 65535
	goto d
s:
	A = 0
R:
	O = d + 128 + A
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A+h+12))))
	if aG == 0 {
		goto S
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aG == bT {
		A = A + 1
		goto R
	}
	goto b
S:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aH == 0 {
		goto T
	}
	aI = 1
	aJ = 0
	P = O
	aK = (aH-aI)&65535 + aI
U:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 10 <= uint32((Q-48)&255) {
		goto V
	}
	aL = -48
W:
	aM = 1
	aN = P + aM
	aO = Q + aL | aJ<<4
	aP = aK - aM
	if aP != 0 {
		aJ = aO
		P = aN
		aK = aP
		goto U
	}
	B = aO
	aQ = aN
X:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bU != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(B) < uint32(bV) {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bW) < uint32(B) {
		goto b
	}
	t = B
	goto d
T:
	B = 0
	aQ = O
	goto X
V:
	if 5 < uint32((Q-65)&255) {
		goto b
	}
	aL = -55
	goto W
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = 0
	aW = d + 336
	bY = Fn26505(m, C, s, D+1, aV, d+320, d+288, d+256, aW, 64)
	a = m.M
	bZ = Fn27948(m, p, aW)
	a = m.M
	if bZ == aV {
		t = aU
		goto d
	}
	aX = 1
	aY = aU + aX
	if aT+aX <= aY {
		goto b
	}
	aZ = 1
	a0 = s - aZ
	R = a0 & 65535
	a1 = R << (uint(aZ) % 32)
	S = d + 320 + a1
	E = aY
Y:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(C+a1))))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	a2 = b1 + 1
	if uint32(b0) <= uint32(a2&65535) {
		goto Z
	}
	bb = R
	bc = S
	bd = a2
aa:
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(bd)
	be = d + 256 + bb<<2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	b6 = Fn27955(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be))) = b6 + bf + 1
	if s != 0 {
		goto ab
	}
	br = p
ac:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if b8 == 0 {
		t = E
		goto d
	}
ad:
	if base.B2i32(E == aT) == 0 {
		E = E + 1
		goto Y
	}
	goto b
Z:
	a3 = a0
	a4 = R
	a5 = S
ae:
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(b2)
	a6 = a4 << 2
	b3 = *(*int32)(unsafe.Add(a, uint32(d+288+a6)))
	*(*int32)(unsafe.Add(a, uint32(a6+(d+256)))) = b3
	T = 1
	a7 = a3 - T
	a8 = 65535
	U = a7 & a8
	a9 = U << (uint(T) % 32)
	V = a9 + (d + 320)
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	ba = b4 + T
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(a9+C))))
	if uint32(b5) <= uint32(ba&a8) {
		a3 = a7
		a4 = U
		a5 = V
		goto ae
	}
	bb = U
	bc = V
	bd = ba
	goto aa
ab:
	bg = 0
	bh = bg
	W = p
	X = bg
af:
	bi = *(*int32)(unsafe.Add(a, uint32(d+256+bh<<2)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj != 0 {
		goto ag
	}
	ac = W
	bp = X
ah:
	ad = bp + 1
	bq = ad & 65535
	if uint32(bq) < uint32(s) {
		bh = bq
		W = ac
		X = ad
		goto af
	}
	if 98 < uint32(ad&65535) {
		goto ad
	}
	br = ac
	goto ac
ag:
	bk = bi
	Y = W
	bl = X
	F = bj
ai:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	b7 = base.B2i32(Z == F&255)
	if Z == F&255 {
		goto aj
	}
	aa = 99
ak:
	bm = 1
	bn = Y + bm
	if Z == F&255 {
		goto al
	}
	ab = 9355702
am:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bo != 0 {
		bk = ab
		Y = bn
		bl = aa
		F = bo
		goto ai
	}
	ac = bn
	bp = aa
	goto ah
aj:
	aa = bl
	goto ak
al:
	ab = bk + bm
	goto am
}
func Fn27875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aX, cD, b, cE, cF, al, x, S, c, t, aY, E, F, aZ, T, a0 int32
	var a1, z, a2, i, am, an, a3, a4, a5, cG, a6, ao, a7, a8, a9, ap int32
	var cH, ba, bb, bc, cI, bd, G, u, cJ, v, U, be, cK, V, cL, bf int32
	var aq, H, bg, bh, cM, ar, as, cN, bi, I, W, bj, X, A, bk, bl int32
	var cO, at, bm, Y, au, cP, bn, Z, cQ, aa, bo, cR, av, B, aw, bp int32
	var ab, e, J, bq, cS, K, j, C, cT, k, ax, ay, az, br, bs, bt int32
	var cU, bu, aA, bv, bw, bx, aB, cV, by, bz, bA, cW, bB, L, f, cX int32
	var bC, cY, bD, cZ, bE, w, bF, c0, ac, c1, c2, bG, c3, bH, bI, aC int32
	var aD, D, bJ, bK, c4, bL, bM, d, bN, ad, g, N, bO, c5, l, aE int32
	var aF, aG, bP, bQ, bR, c6, bS, aH, bT, bU, bV, aI, c7, bW, bX, bY int32
	var c8, bZ, O, n, c9, b0, da, b1, db, b2, aJ, ae, y, b3, dc, af int32
	var dd, de, df, ag, b4, b5, dg, b6, aK, dh, ah, ai, b7, di, o, aL int32
	var aM, b8, b9, ca, dj, cb, aN, cc, cd, ce, aO, dk, cf, cg, ch, dl int32
	var ci, P, p, dm, cj, dn, ck, do, aP, aQ, q, Q, dp, r, aR, aS int32
	var cl, cm, cn, dq, co, aT, cp, cq, cr, aU, dr, cs, ct, cu, ds, cv int32
	var R, s, dt, cw, du, cx, dv, cy, cz, aV, cA, dw, aj, cB, dx, cC int32
	var aW, ak, h int32
	_, _, _ = cX, dm, dt
	aX = 0
	cD = m.G0
	b = cD - 16
	m.G0 = b
	if l4&4 == aX {
		goto w
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cE != 46 {
		goto w
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cF != 46 {
		goto l
	}
w:
	al = l4 & 16
	x = l0
	S = l1
	c = l2
	t = l3
	aY = aX
H:
	E = 1
	F = Fn27874(m, x, S, b+8, l4)
	a = m.M
	switch F + 5 {
	case 0:
		goto I
	default:
	case 3:
		h = E
		goto a
	}
	if t == 0 {
		goto x
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if a2 < 0 {
		goto J
	}
	v = a2
	U = 1
K:
	if 0 < v {
		goto L
	}
x:
	h = base.B2i32(F != 0)
a:
	m.G0 = b + 16
	return h
M:
	aD = c
	D = T
N:
	bJ = J - D
	bK = Fn27874(m, D, bJ, b+8, l4)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bL = D + c4
	if bK == -5 {
		aW = aD
		ak = bL
		goto r
	}
	bM = bK
	d = aD
	bN = bL
O:
	ad = bM
	g = d
	N = bN
P:
	bO = 1
	if g == e {
		h = bO
		goto a
	}
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if c5 < 0 {
		goto Q
	}
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	db = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	b2 = b1
	aJ = db
R:
	if aJ == 0 {
		h = bO
		goto a
	}
	ae = b2
	y = aJ
S:
	if al == 0 {
		af = y
		goto y
	}
	b3 = Fn27866(m, y, 1)
	a = m.M
	if b3 != y {
		af = b3
		goto y
	}
	dc = Fn27866(m, y, 0)
	a = m.M
	af = dc
y:
	switch ad + 4 {
	case 0:
		ag = ae
		goto s
	case 1:
		goto T
	default:
	}
	if ad == y {
		ag = ae
		goto s
	}
	if ad != af {
		goto z
	}
	ag = ae
s:
	b4 = ag + g
	b5 = Fn27874(m, N, J-N, b+8, l4)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b6 = N + dg
	if b5 == -5 {
		aW = b4
		ak = b6
		goto r
	}
	ad = b5
	g = b4
	N = b6
	goto P
l:
	h = 1
	goto a
A:
	bj = Fn27941(m, c, 0, t)
	a = m.M
	if bj != 0 {
		goto U
	}
	X = t
V:
	if uint32(X) < uint32(I) {
		h = E
		goto a
	}
	A = c + X
	bk = 0
	bl = base.B2i32(I != bk)
	if X == bk {
		goto W
	}
	if I == 0 {
		ab = bl
		e = A
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, _consts[100]))
	at = A
	bm = I
	Y = cO
X:
	au = at - 1
	cP = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if 0 <= cP {
		goto Y
	}
	if Y == 0 {
		goto Z
	}
	Z = Y
aa:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cQ == 0 {
		av = Z
		B = au
		goto B
	}
	aa = at - 1
ab:
	bo = aa - 1
	cR = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if -65 < cR {
		goto ac
	}
	if uint32(c) < uint32(aa) {
		aa = bo
		goto ab
	}
ac:
	av = Z
	B = bo + 1
B:
	aw = bm - 1
	bp = base.B2i32(aw != 0)
	if uint32(B) <= uint32(c) {
		ab = bp
		e = B
		goto t
	}
	if aw != 0 {
		at = B
		bm = aw
		Y = av
		goto X
	}
	ab = bp
	e = B
t:
	if ab != 0 {
		h = E
		goto a
	}
	J = x + W
	bq = Fn27874(m, J, z-W+1, b+8, l4)
	a = m.M
	if e != A {
		goto ad
	}
	bI = bq
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aC = bI
C:
	if aC != 0 {
		goto l
	}
	if W < 2 {
		goto af
	}
	goto M
ag:
	aq = 1
	H = aq
	bg = 0
	bh = aq
ah:
	cM = Fn27874(m, x+H, z+aq-H, b+8, l4)
	a = m.M
	switch cM + 5 {
	case 0:
		goto ai
	default:
	case 3:
		goto l
	}
	ar = bh
	as = bg + 1
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = H + cN
	if uint32(bi) <= uint32(z) {
		H = bi
		bg = as
		bh = ar
		goto ah
	}
	I = as
	W = ar
	goto A
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = 1
	T = x + aZ
	a0 = S - aZ
	a1 = Fn27941(m, T, 0, a0)
	a = m.M
	if a1 != 0 {
		goto ak
	}
	z = a0
al:
	if z != 0 {
		goto ag
	}
	I = 0
	W = 1
	goto A
ak:
	z = a1 - T
	goto al
L:
	if al == 0 {
		V = v
		goto D
	}
	be = Fn27866(m, v, 1)
	a = m.M
	if be != v {
		V = be
		goto D
	}
	cK = Fn27866(m, v, 0)
	a = m.M
	V = cK
D:
	switch F + 4 {
	case 0:
		goto u
	case 1:
		goto am
	default:
	}
	if v == F {
		goto u
	}
	if F != V {
		h = E
		goto a
	}
u:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = x + bf
	S = S - bf
	c = c + U
	t = t - U
	aY = U
	goto H
J:
	i = b + 12
	if c == 0 {
		goto an
	}
	if t == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	an = base.I32_extend8_s(am)
	if 0 <= an {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[100]))
	if a3 != 0 {
		goto ap
	}
	a4 = 25709480
	*(*int32)(unsafe.Add(a, _consts[100])) = a4
	a5 = a4
aq:
	cG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cG == 0 {
		goto ar
	}
	a6 = am - 194
	if 50 < uint32(a6) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[101])))
	if uint32(t) <= 3 {
		goto as
	}
at:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a9 = int32(uint32(a8) >> 3)
	if 7 < uint32(a9-16|(a9+ao>>26)) {
		goto b
	}
	ap = a8 - 128 | ao<<6
	if 0 <= ap {
		goto au
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ba = cH - 128
	if 63 < uint32(ba) {
		goto b
	}
	bb = ap << 6
	bc = ba | bb
	if 0 <= bb {
		goto av
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bd = cI - 128
	if 63 < uint32(bd) {
		goto b
	}
	if i == 0 {
		G = 4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd | bc<<6
	u = 4
c:
	if u < 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = cJ
	U = u
	goto K
an:
	u = 0
	goto c
m:
	u = G
	goto c
b:
	*(*int32)(unsafe.Add(a, _consts[102])) = 25
	G = -1
	goto m
ao:
	if i != 0 {
		goto aw
	}
ax:
	u = base.B2i32(an != 0)
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	goto ax
ap:
	a5 = a3
	goto aq
ar:
	if i == 0 {
		G = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an & 57343
	u = 1
	goto c
as:
	a7 = 6
	if ao<<(uint(t*a7-a7)%32) < 0 {
		goto b
	}
	goto at
au:
	if i == 0 {
		G = 2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	u = 2
	goto c
av:
	if i == 0 {
		G = 3
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	u = 3
	goto c
am:
	cL = Fn27876(m, x, v, V)
	a = m.M
	if cL != 0 {
		goto u
	}
	h = E
	goto a
ai:
	ar = H + 1
	as = 0
	goto aj
U:
	X = bj - c
	goto V
W:
	ab = bl
	e = A
	goto t
Y:
	av = Y
	B = au
	goto B
Z:
	bn = 25709480
	*(*int32)(unsafe.Add(a, _consts[100])) = bn
	Z = bn
	goto aa
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = J + cS
	j = e
	C = bq
ay:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if cT < 0 {
		goto az
	}
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	bE = bD
	w = cZ
aA:
	if w <= 0 {
		aC = C
		goto C
	}
	if al == 0 {
		ac = w
		goto E
	}
	bF = Fn27866(m, w, 1)
	a = m.M
	if bF != w {
		ac = bF
		goto E
	}
	c0 = Fn27866(m, w, 0)
	a = m.M
	ac = c0
E:
	switch C + 4 {
	case 0:
		goto v
	case 1:
		goto aB
	default:
	}
	if w == C {
		goto v
	}
	if C != ac {
		goto l
	}
v:
	bG = Fn27874(m, K, z+T-K, b+8, l4)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bH = j + bE
	if A != bH {
		K = K + c3
		j = bH
		C = bG
		goto ay
	}
	bI = bG
	goto ae
az:
	k = b + 12
	ax = A - j
	if j == 0 {
		goto aC
	}
	if ax == 0 {
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	az = base.I32_extend8_s(ay)
	if 0 <= az {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, _consts[100]))
	if br != 0 {
		goto aE
	}
	bs = 25709480
	*(*int32)(unsafe.Add(a, _consts[100])) = bs
	bt = bs
aF:
	cU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cU == 0 {
		goto aG
	}
	bu = ay - 194
	if 50 < uint32(bu) {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bu<<2)+uint32(_consts[101])))
	if uint32(ax) <= 3 {
		goto aH
	}
aI:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bx = int32(uint32(bw) >> 3)
	if 7 < uint32(bx-16|(bx+aA>>26)) {
		goto d
	}
	aB = bw - 128 | aA<<6
	if 0 <= aB {
		goto aJ
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	by = cV - 128
	if 63 < uint32(by) {
		goto d
	}
	bz = aB << 6
	bA = by | bz
	if 0 <= bz {
		goto aK
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	bB = cW - 128
	if 63 < uint32(bB) {
		goto d
	}
	if k == 0 {
		L = 4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB | bA<<6
	f = 4
e:
	cX = base.B2i32(f < 0)
	if f < 0 {
		goto aL
	}
	bC = f
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	if f < 0 {
		aC = C
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bE = f
	w = cY
	goto aA
aC:
	f = 0
	goto e
n:
	f = L
	goto e
d:
	*(*int32)(unsafe.Add(a, _consts[102])) = 25
	L = -1
	goto n
aD:
	if k != 0 {
		goto aN
	}
aO:
	f = base.B2i32(az != 0)
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	goto aO
aE:
	bt = br
	goto aF
aG:
	if k == 0 {
		L = 1
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az & 57343
	f = 1
	goto e
aH:
	bv = 6
	if aA<<(uint(ax*bv-bv)%32) < 0 {
		goto d
	}
	goto aI
aJ:
	if k == 0 {
		L = 2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	f = 2
	goto e
aK:
	if k == 0 {
		L = 3
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	f = 3
	goto e
aL:
	bC = 1
	goto aM
aB:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c2 = Fn27876(m, K-c1, w, ac)
	a = m.M
	if c2 != 0 {
		goto v
	}
	goto l
af:
	h = 0
	goto a
aP:
	h = 0
	goto a
r:
	if uint32(ak) < uint32(J) {
		aD = aW
		D = ak
		goto N
	}
	goto aP
aQ:
	aW = aj
	ak = cC
	goto r
aR:
	aK = b + 4
	dh = m.G0
	ah = dh - 16
	m.G0 = ah
	ai = e - d
	if ai == 0 {
		goto aS
	}
	di = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if di < 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 1
	do = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aP = do
F:
	m.G0 = ah + 16
	if aP <= 0 {
		goto aU
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = d + dw
G:
	cB = Fn27874(m, D, bJ, b+8, l4)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cC = D + dx
	if cB != -5 {
		bM = cB
		d = aj
		bN = cC
		goto O
	}
	goto aQ
Q:
	l = b + 12
	aE = e - g
	if g == 0 {
		goto aV
	}
	if aE == 0 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aG = base.I32_extend8_s(aF)
	if 0 <= aG {
		goto aW
	}
	bP = *(*int32)(unsafe.Add(a, _consts[100]))
	if bP != 0 {
		goto aX
	}
	bQ = 25709480
	*(*int32)(unsafe.Add(a, _consts[100])) = bQ
	bR = bQ
aY:
	c6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if c6 == 0 {
		goto aZ
	}
	bS = aF - 194
	if 50 < uint32(bS) {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[101])))
	if uint32(aE) <= 3 {
		goto a0
	}
a1:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bV = int32(uint32(bU) >> 3)
	if 7 < uint32(bV-16|(bV+aH>>26)) {
		goto f
	}
	aI = bU - 128 | aH<<6
	if 0 <= aI {
		goto a2
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bW = c7 - 128
	if 63 < uint32(bW) {
		goto f
	}
	bX = aI << 6
	bY = bW | bX
	if 0 <= bX {
		goto a3
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bZ = c8 - 128
	if 63 < uint32(bZ) {
		goto f
	}
	if l == 0 {
		O = 4
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ | bY<<6
	n = 4
g:
	c9 = base.B2i32(n < 0)
	if n < 0 {
		goto a4
	}
	b0 = n
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	if c9 == 0 {
		goto a6
	}
	ae = 1
	y = -1
	goto S
aV:
	n = 0
	goto g
o:
	n = O
	goto g
f:
	*(*int32)(unsafe.Add(a, _consts[102])) = 25
	O = -1
	goto o
aW:
	if l != 0 {
		goto a7
	}
a8:
	n = base.B2i32(aG != 0)
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	goto a8
aX:
	bR = bP
	goto aY
aZ:
	if l == 0 {
		O = 1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG & 57343
	n = 1
	goto g
a0:
	bT = 6
	if aH<<(uint(aE*bT-bT)%32) < 0 {
		goto f
	}
	goto a1
a2:
	if l == 0 {
		O = 2
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	n = 2
	goto g
a3:
	if l == 0 {
		O = 3
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	n = 3
	goto g
a4:
	b0 = 1
	goto a5
a6:
	da = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b2 = n
	aJ = da
	goto R
z:
	goto aR
T:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	de = Fn27876(m, N-dd, y, af)
	a = m.M
	if de == 0 {
		goto z
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = df
	goto s
aS:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = b7
	aP = b7
	goto F
aT:
	o = ah + 12
	if d == 0 {
		goto a9
	}
	if ai == 0 {
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aM = base.I32_extend8_s(aL)
	if 0 <= aM {
		goto ba
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[100]))
	if b8 != 0 {
		goto bb
	}
	b9 = 25709480
	*(*int32)(unsafe.Add(a, _consts[100])) = b9
	ca = b9
bc:
	dj = *(*int32)(unsafe.Add(a, uint32(ca)))
	if dj == 0 {
		goto bd
	}
	cb = aL - 194
	if 50 < uint32(cb) {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[101])))
	if uint32(ai) <= 3 {
		goto be
	}
bf:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ce = int32(uint32(cd) >> 3)
	if 7 < uint32(ce-16|(ce+aN>>26)) {
		goto h
	}
	aO = cd - 128 | aN<<6
	if 0 <= aO {
		goto bg
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cf = dk - 128
	if 63 < uint32(cf) {
		goto h
	}
	cg = aO << 6
	ch = cf | cg
	if 0 <= cg {
		goto bh
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ci = dl - 128
	if 63 < uint32(ci) {
		goto h
	}
	if o == 0 {
		P = 4
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ci | ch<<6
	p = 4
i:
	dm = base.B2i32(p < 0)
	if p < 0 {
		goto bi
	}
	cj = p
bj:
	*(*int32)(unsafe.Add(a, uint32(aK))) = cj
	dn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if p < 0 {
		goto bk
	}
	ck = dn
bl:
	aP = ck
	goto F
a9:
	p = 0
	goto i
p:
	p = P
	goto i
h:
	*(*int32)(unsafe.Add(a, _consts[102])) = 25
	P = -1
	goto p
ba:
	if o != 0 {
		goto bm
	}
bn:
	p = base.B2i32(aM != 0)
	goto i
bm:
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	goto bn
bb:
	ca = b8
	goto bc
bd:
	if o == 0 {
		P = 1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM & 57343
	p = 1
	goto i
be:
	cc = 6
	if aN<<(uint(ai*cc-cc)%32) < 0 {
		goto h
	}
	goto bf
bg:
	if o == 0 {
		P = 2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	p = 2
	goto i
bh:
	if o == 0 {
		P = 3
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	p = 3
	goto i
bi:
	cj = 1
	goto bj
bk:
	ck = -1
	goto bl
aU:
	aQ = d + 1
	if aQ != e {
		goto bo
	}
	cA = aQ
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aj = cA
	goto G
bo:
	q = aQ
	Q = e - 1 - d
bq:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if dp < 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	dv = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	cy = dv
bs:
	if 0 <= cy {
		aj = q
		goto G
	}
	cz = 1
	aV = q + cz
	if aV != e {
		q = aV
		Q = Q - cz
		goto bq
	}
	cA = aV
	goto bp
br:
	r = b + 12
	if q == 0 {
		goto bt
	}
	if Q == 0 {
		goto j
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aS = base.I32_extend8_s(aR)
	if 0 <= aS {
		goto bu
	}
	cl = *(*int32)(unsafe.Add(a, _consts[100]))
	if cl != 0 {
		goto bv
	}
	cm = 25709480
	*(*int32)(unsafe.Add(a, _consts[100])) = cm
	cn = cm
bw:
	dq = *(*int32)(unsafe.Add(a, uint32(cn)))
	if dq == 0 {
		goto bx
	}
	co = aR - 194
	if 50 < uint32(co) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(co<<2)+uint32(_consts[101])))
	if uint32(Q) <= 3 {
		goto by
	}
bz:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	cr = int32(uint32(cq) >> 3)
	if 7 < uint32(cr-16|(cr+aT>>26)) {
		goto j
	}
	aU = cq - 128 | aT<<6
	if 0 <= aU {
		goto bA
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	cs = dr - 128
	if 63 < uint32(cs) {
		goto j
	}
	ct = aU << 6
	cu = cs | ct
	if 0 <= ct {
		goto bB
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	cv = ds - 128
	if 63 < uint32(cv) {
		goto j
	}
	if r == 0 {
		R = 4
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cv | cu<<6
	s = 4
k:
	dt = base.B2i32(s < 0)
	if s < 0 {
		goto bC
	}
	cw = s
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	du = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s < 0 {
		goto bE
	}
	cx = du
bF:
	cy = cx
	goto bs
bt:
	s = 0
	goto k
q:
	s = R
	goto k
j:
	*(*int32)(unsafe.Add(a, _consts[102])) = 25
	R = -1
	goto q
bu:
	if r != 0 {
		goto bG
	}
bH:
	s = base.B2i32(aS != 0)
	goto k
bG:
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	goto bH
bv:
	cn = cl
	goto bw
bx:
	if r == 0 {
		R = 1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS & 57343
	s = 1
	goto k
by:
	cp = 6
	if aT<<(uint(Q*cp-cp)%32) < 0 {
		goto j
	}
	goto bz
bA:
	if r == 0 {
		R = 2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	s = 2
	goto k
bB:
	if r == 0 {
		R = 3
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	s = 3
	goto k
bC:
	cw = 1
	goto bD
bE:
	cx = -1
	goto bF
}
func Fn27978(m *base.Module, l0 int32) {
	a := m.M
	var y, B, C, d, z, c, aI, h, aJ, j, D, aK, aL, r, Q, R int32
	var S, T, U, k, s, E, t, V, W, X, Y, f, Z, aa, aM, aN int32
	var aO, aP, F, G, e, b, p, aQ, aR, aS, ab, aT, ac, ad, aU, aV int32
	var A, u, l, H, aW, aX, v, ae, af, ag, ah, ai, n, w, I, x int32
	var aj, ak, g, al, am, aY, aZ, a0, a1, J, K, i, L, an, ao, ap int32
	var a2, N, aq, ar, q, O, as, at, au, a3, P, o, a4, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, a5, a6, aG, aH int32
	_, _, _, _, _, _, _ = aK, aN, aR, aU, aW, aZ, a5
	if l0 == 0 {
		goto b
	}
	y = l0 - 8
	B = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	C = B & -8
	d = y + C
	if B&1 != 0 {
		e = C
		b = y
		goto a
	}
	if B&2 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = y - z
	aI = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(c) < uint32(aI) {
		goto b
	}
	h = C + z
	aJ = *(*int32)(unsafe.Add(a, _consts[104]))
	if aJ != c {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = 3
	if X&Y != Y {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X & -2
	*(*int32)(unsafe.Add(a, _consts[105])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
b:
	return
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&1 == 0 {
		goto b
	}
	if p&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -2
	*(*int32)(unsafe.Add(a, uint32(e+b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
j:
	if uint32(i) <= 255 {
		goto k
	}
	if uint32(i) <= 16777215 {
		goto l
	}
	q = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	O = q << 2
	as = *(*int32)(unsafe.Add(a, _consts[106]))
	at = int32(1) << (uint(q) % 32)
	if as&at == 0 {
		goto n
	}
	if q != 31 {
		goto o
	}
	au = 0
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[107])))
	P = i << (uint(au) % 32)
	o = a3
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a4&-8 == i {
		goto r
	}
	av = o + int32(uint32(P)>>29)&4
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if aw != 0 {
		P = P << 1
		o = aw
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(av+16))) = b
	ax = 24
	ay = o
	az = 8
s:
	aB = az
	aC = ax
	aD = b
	aE = ay
	aF = b
t:
	*(*int32)(unsafe.Add(a, uint32(aC+b))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aB+b))) = aF
	a5 = 25712092
	a6 = *(*int32)(unsafe.Add(a, _consts[108]))
	aG = a6 - 1
	if aG != 0 {
		goto u
	}
	aH = -1
v:
	*(*int32)(unsafe.Add(a, _consts[108])) = aH
	goto b
d:
	if r == 0 {
		e = h
		b = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = Z << 2
	aM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[107])))
	if aM == c {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if c == aP {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
y:
	if f == 0 {
		e = h
		b = c
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F != 0 {
		goto A
	}
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = f
	e = h
	b = c
	goto a
C:
	f = 0
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	e = h
	b = c
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) <= 255 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R != 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S == 0 {
		goto C
	}
	T = S
	U = c + 16
H:
	s = T
	t = U
	k = s
	E = t
f:
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if V != 0 {
		s = V
		t = k + 20
		k = s
		E = t
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if W != 0 {
		s = W
		t = k + 16
		k = s
		E = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	f = k
	goto d
E:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != D {
		goto D
	}
	aK = 25712060
	aL = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = aL & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	e = h
	b = c
	goto a
F:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	f = j
	goto d
G:
	T = R
	U = c + 20
	goto H
w:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[107]))) = f
	if f != 0 {
		goto z
	}
	aN = 25712064
	aO = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = aO & base.I32_rotl(int32(-2), Z)
	e = h
	b = c
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(u+b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ad {
		i = u
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = u
	return
e:
	if v == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = al << 2
	aY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[107])))
	if aY == d {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if d == a1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
K:
	if g == 0 {
		goto c
	}
L:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J != 0 {
		goto M
	}
N:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = g
	goto c
O:
	g = 0
	goto e
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[110]))
	if aQ == d {
		goto P
	}
	ad = *(*int32)(unsafe.Add(a, _consts[104]))
	if ad == d {
		goto Q
	}
	u = p&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(p) <= 255 {
		goto R
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != d {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if af != 0 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ag == 0 {
		goto O
	}
	ah = ag
	ai = d + 16
U:
	w = ah
	x = ai
	n = w
	I = x
g:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aj != 0 {
		w = aj
		x = n + 20
		n = w
		I = x
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ak != 0 {
		w = ak
		x = n + 16
		n = w
		I = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	g = n
	goto e
P:
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	aR = 25712072
	aS = *(*int32)(unsafe.Add(a, _consts[111]))
	ab = aS + e
	*(*int32)(unsafe.Add(a, _consts[111])) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab | 1
	aT = *(*int32)(unsafe.Add(a, _consts[104]))
	if b != aT {
		goto b
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = ac
	*(*int32)(unsafe.Add(a, _consts[104])) = ac
	return
Q:
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	aU = 25712068
	aV = *(*int32)(unsafe.Add(a, _consts[105]))
	A = aV + e
	*(*int32)(unsafe.Add(a, _consts[105])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
	*(*int32)(unsafe.Add(a, uint32(A+b))) = A
	return
R:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != l {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
		*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
		goto c
	}
	aW = 25712060
	aX = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = aX & base.I32_rotl(int32(-2), int32(uint32(p)>>3))
	goto c
S:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	g = l
	goto e
T:
	ah = af
	ai = d + 20
	goto U
I:
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[107]))) = g
	if g != 0 {
		goto L
	}
	aZ = 25712064
	a0 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = a0 & base.I32_rotl(int32(-2), al)
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
	goto N
k:
	L = i & 248
	an = L + 25712100
	ao = *(*int32)(unsafe.Add(a, _consts[109]))
	ap = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if ao&ap == 0 {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[112])))
	N = a2
W:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[112]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	return
V:
	*(*int32)(unsafe.Add(a, _consts[109])) = int32(int64(ap) | int64(ao))
	N = an
	goto W
l:
	aq = base.I32_clz(int32(uint32(i) >> 8))
	ar = 1
	q = int32(uint32(i)>>(uint(38-aq)%32))&ar | aq<<(uint(ar)%32) ^ 62
	goto m
r:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aB = 24
	aC = 8
	aD = o
	aE = aA
	aF = 0
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[107]))) = b
	*(*int32)(unsafe.Add(a, _consts[106])) = int32(int64(as) | int64(at))
	ax = 24
	ay = O + 25712364
	az = 8
	goto s
o:
	au = 25 - int32(uint32(q)>>1)
	goto p
u:
	aH = aG
	goto v
}
