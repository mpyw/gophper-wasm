//go:build !arm64 && !amd64

package p88

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p87"
	"math"
	"unsafe"
)

func Fn465(m *base.Module, l0 int32, l1 int32) {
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
	as = Fn9565(m, ar, 8496136, b)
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
	A = Fn14296(m, 23331388)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = Fn14309(m, A, ax, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az <= 0 {
		goto o
	}
	aH = Fn16248(m, A, b+52)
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
	aL = Fn16239(m, aJ, aK, b+48, b+44, b+40)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	L = Fn11261(m)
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
	Fn11806(m, i)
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
	ad = Fn11261(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	o = Fn14296(m, 23331388)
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
	bE = Fn16219(m, o, p)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto i
	}
	bG = Fn14304(m, o, 115, 0, b+20)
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
	r = Fn9490(m, q&-8+24)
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
	bL = Fn11310(m, ad, D, b+24)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
i:
	ah = 0
	bN = Fn14304(m, o, 1, ah, ah)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn17095(m, p)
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
	bQ = Fn14297(m, o)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn16515(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9584(m, bU, 8501572, 10, b+104)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	b4 = Fn14297(m, A)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn15665(m, b6)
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
	Fn16221(m, ap)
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
	Fn9538(m, 1, 8751233, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
o:
	G = Fn15016(m)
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
	K = Fn15016(m)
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
	I = Fn9519(m, 1, 72)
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
	Fn16527(m, b2, 219)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
e:
	aj = Fn15016(m)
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
	an = Fn15016(m)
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
	aR = Fn9646(m, t, L)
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
	u = Fn14296(m, 23331388)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = Fn16219(m, u, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto d
	}
	aY = Fn14304(m, u, 115, 0, b+104)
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
	k = Fn9490(m, j&-8+24)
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
	Fn9584(m, a3, 8450020, 4, b+88)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
k:
	bb = Fn14297(m, u)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto t
d:
	Q = Fn15016(m)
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
	U = Fn15016(m)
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
	S = Fn9519(m, 1, 72)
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
	w = Fn14296(m, 23331388)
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
	bg = Fn16217(m, w, bf, C, C, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto l
	}
	bi = Fn14304(m, w, 115, 0, b+104)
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
	n = Fn9490(m, l&-8+24)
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
	Fn9584(m, bn, 8406110, 4, b+72)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
m:
	bv = Fn14297(m, w)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto v
l:
	X = Fn15016(m)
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
	ab = Fn15016(m)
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
	Z = Fn9519(m, 1, 72)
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
	al = Fn9519(m, 1, 72)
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
	Fn17095(m, ao)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	bc = Fn11309(m, l0, b+32)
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
	aE = Fn11291(m, l0, x, b+32)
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
	aI = Fn11309(m, l0, b+32)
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
	aN = Fn11309(m, l0, b+32)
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
	Fn653(m, l0, 0, G, G, aq, 1)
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
	Fn653(m, l0, l1, al, am, an, d)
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
	h = Fn9493(m, e, 1, 24)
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
	aB = Fn11293(m, l0, x, b+32)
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
	aL = Fn11291(m, l0, R, b+32)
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
	bf = Fn11309(m, l0, b+32)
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
	a2 = Fn11309(m, l0, b)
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
	Fn653(m, l0, l1, aQ, aR, 0, d)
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
	z = Fn11266(m, b+32, b+16)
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
	aW = Fn11266(m, b+32, b+16)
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
	i = Fn9493(m, f, 1, 24)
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
	j = Fn28022(m, l6)
	a = m.M
	k = Fn9490(m, j&-8+24)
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
	bk = Fn11300(m, l0, 9086734, 4, b+32)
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
func Fn1395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a1, e, a2, af, ag, a3, a4, p, j, ah, a5, a6, a7, a8, ai, aj int32
	var a9, ba, bb, d, b, q, ak, bc, al, am, bd, be, bf, bg, an, r int32
	var bh, ao, bi, bj, bk, ap, B, aq, ar, as, at, bl, bm, au, av, bn int32
	var bo, bp, C, bq, br, bs, f, bt, aw, bu, bv, c, D, bw, bx, E int32
	var by, ax, s, F, bz, bA, ay, G, H, bB, bC, az, aA, I, aB, k int32
	var J, bD, bE, K, bF, aC, t, L, bG, bH, aD, N, O, bI, bJ, aE int32
	var aF, P, aG, u, bK, aH, Q, aI, R, aJ, bL, l, S, bM, bN, T int32
	var bO, aK, v, U, bP, bQ, aL, V, W, bR, bS, aM, aN, X, aO, Y int32
	var bT, aP, aQ, bU, bV, Z, bW, bX, w, aR, bY, bZ, b0, aS, b1, aT int32
	var n, b2, b3, b4, b5, aU, b6, x, h, aa, y, aV, b7, b8, ab, b9 int32
	var ca, cb, cc, cd, z, ce, cf, cg, aW, ch, aX, o, ci, cj, ck, cl int32
	var aY, cm, ac, i, ad, A, aZ, cn, co, ae, cp, cq, cr, g, cs, ct int32
	var cu, a0, cv int32
	_, _ = bi, bu
	a1 = m.G0
	e = a1 - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2&1 != 0 {
		goto w
	}
	af = 25535640
x:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = e + 92
	a3 = Fn9565(m, a2, 9291219, e - -64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = p - 16
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if ah == 0 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai-16)))
	if aj == 0 {
		goto z
	}
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	b = *(*int32)(unsafe.Add(a, uint32(aj)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if l2&1 != 0 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(14 < uint32(ap))|int32(base.Ui32(int32(10855))>>(uint(ap)%32)))&1 == 0 {
		goto B
	}
	B = p - 12
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if aq != 0 {
		goto C
	}
D:
	as = 9909848
E:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	bl = Fn1396(m, d, b, at, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto F
	}
	if q == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(au-16)))
	if av == 0 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(av)))
	bq = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if d != bq {
		goto I
	}
	if C != b {
		f = C
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = bs
g:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bt != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aw == 0 {
		goto d
	}
	bu = Fn12505(m, b, aw)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	if c == 0 {
		goto f
	}
	D = Fn1505(m, b)
	a = m.M
	if D != 0 {
		goto J
	}
K:
	E = 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if by != E {
		I = E
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax == 0 {
		I = E
		goto h
	}
	s = ax
L:
	F = Fn1505(m, s)
	a = m.M
	if F == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bz != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bA + 1
i:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ay != 0 {
		goto M
	}
N:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aA != 0 {
		s = aA
		goto L
	}
	I = 1
h:
	aB = I
O:
	if aB == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto d
	}
	J = Fn1505(m, k)
	a = m.M
	if J != 0 {
		goto P
	}
Q:
	K = 1
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bF != K {
		P = K
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if aC == 0 {
		P = K
		goto j
	}
	t = aC
R:
	L = Fn1505(m, t)
	a = m.M
	if L == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bG != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH + 1
k:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aD != 0 {
		goto S
	}
T:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aF != 0 {
		t = aF
		goto R
	}
	P = 1
j:
	aG = P
U:
	if aG == 0 {
		goto d
	}
	u = k
V:
	bK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bK == 1 {
		goto W
	}
X:
	Q = u
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aI != 0 {
		l = aI
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if R == b {
		goto d
	}
	if R != 0 {
		Q = R
		goto Y
	}
	aJ = 0
	Fn11878(m, aJ, 9225340, aJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aP = bT + 1
	if aP == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aP
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != 0 {
		goto Z
	}
	if aQ != 0 {
		goto aa
	}
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cd - 2 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	case 9:
		goto ae
	}
m:
	ae = Fn12514(m, d, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1551(m, cq, ae)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	g = ae
c:
	Fn1511(m, g, l1, j)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
b:
	m.G0 = e + 96
	return
w:
	af = 25535688
	goto x
a:
	return
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	Fn11878(m, 0, 9036108, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ba
	Fn11878(m, 0, 9036108, e+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
A:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(13 < uint32(ak))|int32(base.Ui32(int32(5629))>>(uint(ak)%32)))&1 != 0 {
		goto af
	}
	if q != 0 {
		goto ag
	}
	an = 0
ah:
	r = *(*int32)(unsafe.Add(a, uint32(p-12)))
	if r == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = bh + 1
	if ao == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ao
n:
	bi = Fn1493(m, r, b, d, an)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn1511(m, b, l1, j)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
af:
	Fn1206(m, 3, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
ag:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(al-16)))
	if am != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(am)))
		an = bg
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(al)+16))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = be
	Fn11878(m, 0, 9036108, e+32)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar != 0 {
		as = ar
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	f = 0
	goto g
H:
	bn = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bo
	Fn11878(m, 0, 9036108, e+48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
I:
	Fn1206(m, 8, at)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bw == 0 {
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
		bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx + 1
		goto K
	}
	aB = 0
	goto O
M:
	G = ay
ai:
	H = Fn1505(m, G)
	a = m.M
	if H == 0 {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bB != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC + 1
o:
	az = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if az != 0 {
		G = az
		goto ai
	}
	goto N
P:
	bD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
		bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bE + 1
		goto Q
	}
	aG = 0
	goto U
S:
	N = aD
aj:
	O = Fn1505(m, N)
	a = m.M
	if O == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bI != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bJ + 1
p:
	aE = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aE != 0 {
		N = aE
		goto aj
	}
	goto T
l:
	S = Fn1505(m, l)
	a = m.M
	if S != 0 {
		goto ak
	}
al:
	T = 1
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bO != T {
		X = T
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if aK == 0 {
		X = T
		goto q
	}
	v = aK
am:
	U = Fn1505(m, v)
	a = m.M
	if U == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bP != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bQ + 1
r:
	aL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aL != 0 {
		goto an
	}
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aN != 0 {
		v = aN
		goto am
	}
	X = 1
q:
	aO = X
ap:
	if aO != 0 {
		u = l
		goto V
	}
	goto d
W:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aH != 0 {
		l = aH
		goto l
	}
	goto X
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bM == 0 {
		*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
		bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bN + 1
		goto al
	}
	aO = 0
	goto ap
an:
	V = aL
aq:
	W = Fn1505(m, V)
	a = m.M
	if W == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bR != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bS + 1
s:
	aM = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aM != 0 {
		V = aM
		goto aq
	}
	goto ao
e:
	a0 = 0
	Fn11878(m, a0, 8851894, a0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
ar:
	Fn1511(m, b, l1, j)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
as:
	Fn1511(m, b, l1, j)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
Z:
	if aQ != 0 {
		goto at
	}
au:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bV - 2 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	case 9:
		goto ax
	}
t:
	ab = Fn12512(m, f, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if ab == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1551(m, ca, ab)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = ab
	goto c
at:
	Fn12516(m, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto au
ax:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		goto ay
	}
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1552(m, b7, h, x)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	g = h
	goto c
av:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aS != 0 {
		goto aA
	}
	aT = 0
aB:
	n = Fn12550(m, bZ, b0, aT)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if n == 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b3 == 16 {
		goto u
	}
	if n == b {
		goto as
	}
	Fn12516(m, n)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn401(m, n)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
u:
	aU = Fn12512(m, f, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aU != 0 {
		g = aU
		goto c
	}
	goto e
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bW != 3 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aR != 0 {
		goto aE
	}
aF:
	if w == 0 {
		goto aG
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if f != bY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	g = b
	goto c
aC:
	if Z == 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bX != 3 {
		goto t
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = b
	goto aF
aG:
	g = b
	goto c
aH:
	g = b
	goto c
aA:
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = b1
	goto aB
ay:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aa == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = h
aJ:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	y = h
aK:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d
	if y == x {
		goto aL
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aV != 0 {
		y = aV
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto az
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	goto aJ
aa:
	Fn12516(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto ab
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto aM
	}
aN:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1552(m, cn, i, ac)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	g = i
	goto c
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aW != 0 {
		goto aO
	}
	aX = 0
aP:
	o = Fn12550(m, d, cg, aX)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if o == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cj == 16 {
		goto v
	}
	if o == b {
		goto ar
	}
	Fn12516(m, o)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn401(m, o)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
v:
	aY = Fn12514(m, d, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aY == 0 {
		goto e
	}
	g = aY
	goto c
ad:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ce != 3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cf != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
		*(*int32)(unsafe.Add(a, uint32(z)+24)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	g = b
	goto c
aO:
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = ch
	goto aP
aM:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = i
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ad
	A = i
aS:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = d
	if A == ac {
		goto aT
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if aZ != 0 {
		A = aZ
		goto aS
	}
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	goto aR
}
func Fn1650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Y = 25535640
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 116
	a3 = Fn9565(m, a1, 8994893, b+16)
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
	d = Fn13318(m, br, c)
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
	Fn1362(m, b+96)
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
	p = 23161624
	q = 0
c:
	if l3&1 != 0 {
		goto C
	}
	aY = 25536032
D:
	cg = *(*int32)(unsafe.Add(a, uint32(aY)))
	ch = Fn9574(m, l1, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(cj-16)))
	*(*uint8)(unsafe.Add(a, uint32(X)+42)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = 9908128
d:
	Fn13232(m, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
r:
	Y = 25535688
	goto s
a:
	return
t:
	Z = 0
	Fn11878(m, Z, 8435480, Z)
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
	Fn8929(m, ab, 2, 8599674, ab)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	aa = 0
	Fn11878(m, aa, 8599674, aa)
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
	z = Fn12545(m, i)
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
	Fn11878(m, 0, 9036108, b)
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
	Fn11878(m, aj, 8464751, aj)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
G:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn1361(m, b+80, bj+8, i, 0)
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
	Fn11878(m, aq, 8667210, aq)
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
	n = Fn28022(m, aW)
	a = m.M
	o = Fn9490(m, n&-8+24)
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
	as = 23161624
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
	v = Fn11264(m, at)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	bz = Fn11271(m, v)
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
	Fn1511(m, k, b - -64, l)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
ab:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b6 = Fn11308(m, V, b - -64)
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
	Fn11805(m, b+80)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn13232(m, d)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn11805(m, l1)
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
	Fn1511(m, P, b+48, aS)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1559(m, P, k, b - -64, b4-16)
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
	Fn1205(m, 9, 9225106, 1)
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
	aC = Fn1651(m, w, J)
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
	aO = Fn1651(m, x, Q)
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
	aY = 25536080
	goto D
}
func Fn2192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, ad, b, i, t, u, k, j, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, E, aq, ar, as, F, G, H, c, v, w, l, I int32
	var d, at, au, av, aw, ax, ay, q, az, J, aA, K, aB, L, aC, N int32
	var O, aD, aE, aF, P, Q, R, e, x, y, n, f, aG, aH, aI, aJ int32
	var S, aK, aL, aM, T, aN, z, aO, aP, aQ, aR, aS, U, aT, aU, V int32
	var W, g, A, B, o, h, aV, aW, aX, aY, aZ, a0, p, a1, X, a2 int32
	var C, a3, r, a4, Y, Z, a5, s, aa, a6, ab, ac, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq int64
	D = 0
	ad = m.G0
	b = ad - 160
	m.G0 = b
	base.MemoryCopy(m, b, l1, int32(128))
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	i = D
	t = D
	u = b
	for {
		k = b + 128
		j = 2
		ae = *(*int32)(unsafe.Add(a, uint32(u)))
		af = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))))
		ag = *(*int32)(unsafe.Add(a, uint32(k+af<<(uint(j)%32))))
		ah = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))))
		ai = *(*int32)(unsafe.Add(a, uint32(k+ah<<(uint(j)%32))))
		aj = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))))
		ak = *(*int32)(unsafe.Add(a, uint32(k+aj<<(uint(j)%32))))
		al = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))))
		am = *(*int32)(unsafe.Add(a, uint32(k+al<<(uint(j)%32))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))))
		ao = *(*int32)(unsafe.Add(a, uint32(k+an<<(uint(j)%32))))
		ap = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))))
		E = *(*int32)(unsafe.Add(a, uint32(k+ap<<(uint(j)%32))))
		aq = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))))
		ar = *(*int32)(unsafe.Add(a, uint32(k+aq<<(uint(j)%32))))
		as = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))))
		F = *(*int32)(unsafe.Add(a, uint32(k+as<<(uint(j)%32))))
		*(*int32)(unsafe.Add(a, uint32(k+(t^-1)&7<<(uint(j)%32)))) = ae + base.I32_rotl(ag, int32(21)) + base.I32_rotl(ai&ak^(am&ao^E&ar)^F&E^F, int32(25))
		G = i + j
		if G != 64 {
			i = G
			t = t + 1
			u = u + 4
			continue
		}
		break
		break
	}
	H = 0
	c = H
	v = 20765456
	w = H
	for {
		l = b + 128
		I = -1
		d = 2
		at = *(*int32)(unsafe.Add(a, uint32(v)))
		au = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
		av = *(*int32)(unsafe.Add(a, uint32(b+au<<(uint(d)%32))))
		aw = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
		ax = *(*int32)(unsafe.Add(a, uint32(l+aw<<(uint(d)%32))))
		ay = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
		q = *(*int32)(unsafe.Add(a, uint32(l+ay<<(uint(d)%32))))
		az = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
		J = *(*int32)(unsafe.Add(a, uint32(l+az<<(uint(d)%32))))
		aA = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
		K = *(*int32)(unsafe.Add(a, uint32(l+aA<<(uint(d)%32))))
		aB = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
		L = *(*int32)(unsafe.Add(a, uint32(l+aB<<(uint(d)%32))))
		aC = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
		N = *(*int32)(unsafe.Add(a, uint32(l+aC<<(uint(d)%32))))
		O = N & L
		aD = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
		aE = *(*int32)(unsafe.Add(a, uint32(l+aD<<(uint(d)%32))))
		aF = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
		P = *(*int32)(unsafe.Add(a, uint32(l+aF<<(uint(d)%32))))
		*(*int32)(unsafe.Add(a, uint32(l+(w^I)&7<<(uint(d)%32)))) = at + (av + base.I32_rotl(ax, int32(21))) + base.I32_rotl(q&(J&(K^I))^L&J^O&q^N&K^aE&q^P&q^O^P, int32(25))
		Q = c + d
		if Q != 64 {
			c = Q
			v = v + 4
			w = w + 1
			continue
		}
		break
		break
	}
	R = 0
	e = R
	x = R
	y = 20765648
	for {
		n = b + 128
		f = 2
		aG = *(*int32)(unsafe.Add(a, uint32(y)))
		aH = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
		aI = *(*int32)(unsafe.Add(a, uint32(b+aH<<(uint(f)%32))))
		aJ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
		S = *(*int32)(unsafe.Add(a, uint32(n+aJ<<(uint(f)%32))))
		aK = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
		aL = *(*int32)(unsafe.Add(a, uint32(n+aK<<(uint(f)%32))))
		aM = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
		T = *(*int32)(unsafe.Add(a, uint32(n+aM<<(uint(f)%32))))
		aN = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
		z = *(*int32)(unsafe.Add(a, uint32(n+aN<<(uint(f)%32))))
		aO = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))))
		aP = *(*int32)(unsafe.Add(a, uint32(n+aO<<(uint(f)%32))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
		aR = *(*int32)(unsafe.Add(a, uint32(n+aQ<<(uint(f)%32))))
		aS = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
		U = *(*int32)(unsafe.Add(a, uint32(n+aS<<(uint(f)%32))))
		aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
		aU = *(*int32)(unsafe.Add(a, uint32(n+aT<<(uint(f)%32))))
		*(*int32)(unsafe.Add(a, uint32(n+(x^-1)&7<<(uint(f)%32)))) = aG + (aI + (base.I32_rotl(S&aL^T&S&z^aP&T^aR&z^U&z^U, int32(25)) + base.I32_rotl(aU, int32(21))))
		V = e + f
		if V != 64 {
			e = V
			x = x + 1
			y = y + 4
			continue
		}
		break
		break
	}
	W = 0
	g = W
	A = 20765840
	B = W
	for {
		o = b + 128
		h = 2
		aV = *(*int32)(unsafe.Add(a, uint32(A)))
		aW = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))))
		aX = *(*int32)(unsafe.Add(a, uint32(b+aW<<(uint(h)%32))))
		aY = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))))
		aZ = *(*int32)(unsafe.Add(a, uint32(o+aY<<(uint(h)%32))))
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
		p = *(*int32)(unsafe.Add(a, uint32(o+a0<<(uint(h)%32))))
		a1 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))))
		X = *(*int32)(unsafe.Add(a, uint32(o+a1<<(uint(h)%32))))
		a2 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))))
		C = *(*int32)(unsafe.Add(a, uint32(o+a2<<(uint(h)%32))))
		a3 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))))
		r = *(*int32)(unsafe.Add(a, uint32(o+a3<<(uint(h)%32))))
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
		Y = *(*int32)(unsafe.Add(a, uint32(o+a4<<(uint(h)%32))))
		Z = Y & p
		a5 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))))
		s = *(*int32)(unsafe.Add(a, uint32(o+a5<<(uint(h)%32))))
		aa = r & p
		a6 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
		ab = *(*int32)(unsafe.Add(a, uint32(o+a6<<(uint(h)%32))))
		*(*int32)(unsafe.Add(a, uint32(o+(B^-1)&7<<(uint(h)%32)))) = aV + (aX + base.I32_rotl(aZ, int32(21))) + base.I32_rotl(p&X^C&X&r^Z&C^r&Y^s&aa^s&C^r&s^p&s^ab&p^Z^aa^ab, int32(25))
		ac = g + h
		if ac != 64 {
			g = ac
			A = A + 4
			B = B + 1
			continue
		}
		break
		break
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7 + a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9 + ba
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb + bc
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd + be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bf + bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bh + bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bj + bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bl + bm
	base.MemoryFill(m, b, int32(0), int32(128))
	m.G0 = b + 160
	return
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn28022(m, l0)
	a = m.M
	if 156 < uint32(e) {
		h = O
		goto b
	}
	a4 = Fn28015(m, l1, 8775066)
	a = m.M
	if a4 == 0 {
		goto d
	}
	F = O
	P = 8689900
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
	a5 = Fn27873(m, y)
	a = m.M
	a6 = Fn27873(m, S)
	a = m.M
	if a5 == a6 {
		goto m
	}
	G = x
	H = y
j:
	a7 = Fn27873(m, H)
	a = m.M
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a9 = Fn27873(m, a8)
	a = m.M
	if a7-a9 != 0 {
		goto C
	}
	if F&131072 != 0 {
		goto n
	}
	ba = Fn28015(m, l1, 8847876)
	a = m.M
	if ba != 0 {
		goto D
	}
	z = Fn9490(m, e&248+24)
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
	J = Fn9490(m, b&-8+24)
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
	br = Fn28015(m, l1, 8453792)
	a = m.M
	if br == 0 {
		goto I
	}
	aK = b
J:
	bC = Fn28015(m, l1, 8847876)
	a = m.M
	if bC == 0 {
		goto K
	}
	aR = aK
L:
	bN = Fn28015(m, l1, 8673542)
	a = m.M
	if bN == 0 {
		goto M
	}
	aS = aR
N:
	bQ = Fn28015(m, l1, 8470767)
	a = m.M
	if bQ == 0 {
		goto O
	}
	aZ = aS
P:
	b1 = Fn28015(m, l1, 8775066)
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
	Fn9443(m, c)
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
	Fn9443(m, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	h = ag
	goto b
d:
	bh = Fn9499(m, l0)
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
	bd = Fn28015(m, l1, 8847876)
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
	s = Fn28022(m, l0)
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
	az = Fn9500(m, l0, I-1)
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
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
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
	A = Fn9490(m, e&248+24)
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
	Fn9443(m, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
u:
	if d == 0 {
		goto ad
	}
	Fn9443(m, d)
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
	D = Fn9495(m, g, 1, b, 24)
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
	t = Fn9490(m, b&-8+24)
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
	bt = Fn25585(m)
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
	*(*int32)(unsafe.Add(a, uint32(k))) = 23950668
	if V < b {
		goto an
	}
	aF = V
ao:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = U
	bw = Fn28022(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bw
	cd = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cd
	K = 0
	Fn26497(m, j+8, K, k, K, K, K, i)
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
	bE = Fn25585(m)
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
	*(*int32)(unsafe.Add(a, uint32(o))) = 23950668
	if Z < b {
		goto ay
	}
	aM = Z
az:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = Y
	bH = Fn28022(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bH
	ce = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ce
	L = 0
	Fn26497(m, n+8, o, L, L, L, L, l)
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
	bO = Fn26506(m, d, c+16, b, f+12)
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
	bS = Fn25585(m)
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 23950668
	if ad < b {
		goto aJ
	}
	aU = ad
aK:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = ac
	bV = Fn28022(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = bV
	cf = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cf
	N = 0
	Fn26497(m, q+8, N, N, N, r, N, p)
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
	b2 = Fn26511(m, d, c+16, b, f+12)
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
	Fn9443(m, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, ab, aQ, aR, aS, n, C, e, o, ac, ad, p, b, aT, ae, D int32
	var af, f, E, ag, q, aU, ah, aV, ai, F, aj, aW, c, aX, ak, aY int32
	var G, aZ, al, a0, a1, a2, a3, am, H, an, ao, g, I, ap, r, a4 int32
	var aq, a5, ar, J, s, d, t, h, i, K, as, u, a6, at, a7, L int32
	var au, j, N, av, v, a8, aw, a9, O, ax, ay, w, az, P, ba, aA int32
	var aB, bb, aC, bc, aD, bd, be, bf, aE, Q, aF, k, R, aG, x, bg int32
	var aH, bh, aI, S, y, aJ, T, aK, z, bi, A, bj, bk, bl, bm, U int32
	var V, bn, W, X, aL, Y, l, Z, aM, B, bo, aN, bp, aO, aa int32
	_ = ba
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aQ != 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = l1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	n = l1
d:
	C = n + 4
	if uint32(l2) < uint32(C) {
		p = n
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 16843009
	ac = (e ^ 572662306 - o | (e ^ 640034342 - o | (e ^ 218959117 - o | (e - o)))) & (e ^ -1) & -2139062144
	if ac == 0 {
		n = C
		goto d
	}
	ad = 16843009
	p = C + int32(uint32((ac-1)&ad*ad)>>24) - 5
e:
	if l2 != p {
		goto f
	}
	W = l1
	X = p
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = X - W
	if uint32(aL) < uint32(Y+l) {
		goto h
	}
	aO = W
	aa = Y
i:
	if l != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + aa
	return X
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
f:
	b = p
s:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aT {
	case 0:
		goto t
	default:
		U = b
	case 13:
		goto u
	case 34:
		goto v
	case 38:
		goto w
	}
c:
	V = U + 1
	if V != l2 {
		b = V
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	W = bn
	X = V
	goto g
t:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bb == 1 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - aF
	if uint32(aE) < uint32(Q+k) {
		goto y
	}
	aI = aF
	S = Q
z:
	if k != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	y = k + S
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aJ) < uint32(y+3) {
		goto C
	}
	A = y
D:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(bj)
	bk = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A + 3
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bl, b, 45)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	U = b
	goto c
u:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = b + 1
	if uint32(l2) <= uint32(h) {
		goto E
	}
	j = h - t
	if uint32(s) < uint32(d+j) {
		goto F
	}
	O = d
	ax = t
G:
	if j != 0 {
		goto H
	}
I:
	ay = j + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ay
	w = 10
	*(*uint8)(unsafe.Add(a, uint32(ay-1))) = uint8(w)
	az = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = az
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ba = base.B2i32(P == w)
	if P == w {
		goto J
	}
	aA = h
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aA
	if P == w {
		goto L
	}
	aB = b
M:
	U = aB
	goto c
w:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = b + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = an - ao
	if uint32(am) < uint32(H+g) {
		goto N
	}
	ar = ao
	J = H
O:
	if g != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2585
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2602
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g + J
	return an
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = b - af
	if uint32(ae) < uint32(D+f) {
		goto R
	}
	ai = af
	F = D
S:
	if f != 0 {
		goto T
	}
U:
	aj = f + F
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = aj - aX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = Fn2986(m, aY, ak+1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	if G == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if al != 0 {
		goto W
	}
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+a2))) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2601
	return b + 1
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ag = f + ae - E + 4096
	q = Fn3535(m, E, ag)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + ag
	ah = q + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ai = aV
	F = ah
	goto S
a:
	return 0
T:
	base.MemoryCopy(m, F, ai, f)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, G, a0, al)
	goto X
N:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ap = g + am - I + 4096
	r = Fn3535(m, I, ap)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + ap
	aq = r + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ar = a5
	J = aq
	goto O
P:
	base.MemoryCopy(m, J, ar, g)
	goto Q
E:
	i = b - t
	if uint32(s) < uint32(d+i) {
		goto Y
	}
	L = d
	au = t
Z:
	if i != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2585
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L + i
	return h
Y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = i + s - K + 4096
	u = Fn3535(m, K, as)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + as
	at = u + (d - K)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	L = at
	au = a7
	goto Z
aa:
	base.MemoryCopy(m, L, au, i)
	goto ab
F:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	av = j + s - N + 4096
	v = Fn3535(m, N, av)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + av
	aw = v + (d - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aw
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = aw
	ax = a9
	goto G
H:
	base.MemoryCopy(m, O, ax, j)
	goto I
J:
	aA = az
	goto K
L:
	aB = h
	goto M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(bc)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if bd != 0 {
		goto ac
	}
ad:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, be, aC, 16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return l2
ac:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aC
	goto ad
y:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = k + aE - R + 4096
	x = Fn3535(m, R, aG)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aG
	aH = x + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bh
	S = aH
	goto z
A:
	base.MemoryCopy(m, S, aI, k)
	goto B
C:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aK = aJ - T + 4099
	z = Fn3535(m, T, aK)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z + aK
	A = z + (y - T)
	goto D
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aM = l + aL - Z + 4096
	B = Fn3535(m, Z, aM)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = B + aM
	aN = B + (Y - Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aN
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aO = bp
	aa = aN
	goto i
j:
	base.MemoryCopy(m, aa, aO, l)
	goto k
}
func Fn3620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, az, b, N, w, aA, x, aB, aC, O, P, aD, j, y, z, aE int32
	var aF, Q, aG, aH, R, S, T, A, U, V, W, aI, B, C, D, E int32
	var aJ, aK, k, F, aL, aM, X, c, aN, q, aO, Y, e, Z, G, r int32
	var aP, aQ, s, aR, aa, aS, aT, aU, aV, t, ab, ac, aW, aX, ad, aY int32
	var ae, af, aZ, d, a0, ag, a1, a2, a3, l, ah, H, I, a4, a5, n int32
	var u, ai, a6, a7, aj, a8, a9, ba, ak, al, bb, o, bc, bd, i, be int32
	var am, bf, an, bg, bh, bi, f, bj, ao, bk, bl, bm, bn, J, v, bo int32
	var ap, aq, bp, ar, as, at, K, au, bq, g, br, av, bs, aw, bt, bu int32
	var bv, bw, bx, p, by, h, ax, ay, bz, bA, bB int32
	var bC int64
	_ = bb
	L = 0
	az = m.G0
	b = az - 576
	m.G0 = b
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = N
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-4) <= 4294967292 {
		goto m
	}
	x = l0 + 48
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB == 6 {
		goto n
	}
	O = 1
	P = Fn9547(m, x, O)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if P != 0 {
		j = P
		goto e
	}
	B = x
	C = 9
	D = O
	E = 4
f:
	Fn9530(m, C, D, 0, E, B)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	m.G0 = b + 576
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if F <= 0 {
		goto o
	}
	if 1073741824 <= uint32(F) {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(X) < uint32(F) {
		goto q
	}
r:
	c = Fn3621(m, k, 3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if q == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = Y
	e = q + Y
	Z = aO & 7
	if Z != 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(b)+572))
	aZ = base.I32_div_u_s(q+af-1, af)
	d = Fn11265(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ae != 0 {
		goto u
	}
	if d == 0 {
		goto v
	}
	aj = 1
	a8 = Fn11269(m, d, aj, aj)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	if ak == al {
		goto b
	}
	bb = base.B2i32(c != 22731904)
	o = 0
x:
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	if bc != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = m.T0[bd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+568, b+44, b+48, 128, b+40)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if o != 0 {
		goto y
	}
	J = 0
z:
	if uint32(i) <= uint32(J) {
		goto A
	}
	v = J
B:
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	if bo != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	bC = *(*int64)(unsafe.Add(a, _consts[23]))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+572))
	aq = Fn9490(m, ap+17)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_rotl(bC, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	ar = aq + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + ap
	as = b + 48 + v<<2
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	K = i - v
	au = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if uint32(K) < uint32(au) {
		goto C
	}
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, as, au, b+12, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 22
	br = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av - g - 16
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bs)
	aw = v + br
	if c != 22731904 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bt == 4 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bu | 512
g:
	Fn9596(m, l1, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if uint32(aw) < uint32(i) {
		v = aw
		goto B
	}
	p = 0
d:
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if by != 0 {
		o = p
		goto x
	}
	if p == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ay - h - 16
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(ax)
	if c != 22731904 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bz == 4 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bA | 512
h:
	Fn9596(m, l1, h)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
D:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	k = aK
	goto c
i:
	if w != 3 {
		k = y
		goto c
	}
	A = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U == 6 {
		goto D
	}
	if U == 1 {
		k = y
		goto c
	}
	V = 3
	W = Fn9547(m, A, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if W != 0 {
		k = W
		goto c
	}
	B = A
	C = 9
	D = V
	E = 5
	goto f
j:
	B = R
	C = S
	D = T
	E = 0
	goto f
m:
	Fn9529(m, 1, 3)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		R = L
		S = N
		T = L
		goto j
	}
a:
	return
e:
	y = 0
	if w == 1 {
		k = y
		goto c
	}
	z = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE == 4 {
		goto E
	}
	Q = 2
	aG = Fn9553(m, z, b+572, Q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto i
	}
	R = z
	S = 9
	T = Q
	goto j
n:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	j = aC
	goto e
E:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aF
	goto i
o:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
p:
	Fn9538(m, 2, 8844813, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = X
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+572))
	r = Z * G
	aP = base.I32_div_u_s(q, r)
	aQ = base.I32_div_u_s(G+aP-1, G)
	s = Fn11265(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s == 0 {
		goto F
	}
	aa = 1
	aS = Fn11269(m, s, aa, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	aV = *(*int32)(unsafe.Add(a, uint32(b)+568))
	t = aV
H:
	if uint32(e) <= uint32(t) {
		goto b
	}
	ab = e - t
	if uint32(r) < uint32(ab) {
		goto I
	}
	ac = ab
J:
	Fn9598(m, l1, t, ac)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+568))
	ad = aX + r
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ad
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	if aY == 0 {
		t = ad
		goto H
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
G:
	Fn9443(m, s)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
I:
	ac = r
	goto J
u:
	if d == 0 {
		goto K
	}
	ag = 1
	a1 = Fn11269(m, d, ag, ag)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
M:
	l = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if uint32(e) <= uint32(l) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if ah <= 0 {
		u = l
		goto k
	}
	H = l
	I = 1
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+a4))))
	n = H + a5
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = n
	if ah <= I {
		u = n
		goto k
	}
	if uint32(n) < uint32(e) {
		H = n
		I = I + 1
		goto N
	}
	u = n
k:
	if uint32(e) < uint32(u) {
		goto O
	}
	ai = u
P:
	Fn9598(m, l1, l, ai-l)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a7 == 0 {
		goto M
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
L:
	Fn9443(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = e
	ai = e
	goto P
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
w:
	Fn9443(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
y:
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+572))
	an = bf - o
	if uint32(i) < uint32(an) {
		goto Q
	}
	m.T0[am].(func(*base.Module, int32, int32, int32, int32))(m, b+48, an, b+12, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 22
	bj = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao - f - 16
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bk)
	if c != 22731904 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bl == 4 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bm | 512
l:
	Fn9596(m, l1, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	J = bj - o
	goto z
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.T0[am].(func(*base.Module, int32, int32, int32, int32))(m, b+48, i, b+12, base.B2i32(bg == 0))
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	p = i + o
	goto d
A:
	p = 0
	goto d
C:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, as, K, b+12, base.B2i32(bw == 0))
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	p = K
	goto d
}
func Fn4334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, bm, Q, R, bn, bo, bp, bq, S, T, br, U, V, bs, bt int32
	var bu, W, d, bv, bw, w, X, bx, by, Y, Z, bz, bA, bB, bC, aa int32
	var ab, bD, ac, ad, bE, bF, bG, ae, e, bH, bI, x, af, bJ, bK, ag int32
	var ah, bL, bM, bN, bO, ai, aj, bP, ak, al, bQ, bR, bS, am, f, bT int32
	var bU, y, an, bV, bW, p, q, bX, bY, bZ, ao, b0, ap, b1, aq, ar int32
	var z, b2, b3, as, F, r, b4, b5, at, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, au, av, cf, aw, ax, cg, ch, ci, ay, g, cj, ck, cl, A int32
	var G, az, cm, cn, co, cp, aA, aB, aC, cq, aD, aE, cr, cs, ct, aF int32
	var h, cu, H, cv, cw, aG, cx, aH, cy, cz, cA, aI, cB, cC, aJ, aK int32
	var cD, aL, aM, cE, cF, cG, aN, i, cH, n, s, cI, cJ, cK, aO, cL int32
	var aP, cM, aQ, aR, B, cN, cO, aS, I, t, cP, cQ, cR, l, cS, aT int32
	var cT, o, cU, aU, cV, J, K, aV, aW, aX, C, aY, D, aZ, a0, cW int32
	var a1, cX, a2, cY, u, L, a3, cZ, c0, c1, a4, c2, a5, c3, a6, a7 int32
	var E, c4, c5, a8, N, k, c6, a9, ba, c7, bb, bc, c8, c9, da, bd int32
	var j, db, dc, dd, O, P, de, be, df, bf, dg, dh, di, dj, bg, v int32
	var dk, bh, dl, dm, dn, do, bi, dp, dq, dr, ds, dt, bj, du, dv, bk int32
	var dw, c int32
	_ = cy
	bl = m.G0
	b = bl - 112
	m.G0 = b
	switch l1 - 3 {
	case 0:
		goto F
	default:
	case 5:
		goto G
	case 8:
		goto H
	case 10:
		goto I
	case 14:
		goto J
	case 16:
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	if dg != 0 {
		goto L
	}
M:
	bj = 0
	Fn4331(m, l0, bj, 9205610, 8542443)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	c = bj
b:
	m.G0 = b + 112
	return c
I:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if cA&1 != 0 {
		goto N
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cC != 7 {
		goto O
	}
	n = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if cI&4 != 0 {
		goto P
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+(cM|n)<<2)))
	if aQ == -1 {
		I = n
		goto j
	}
	aR = aQ
Q:
	B = aR + aP
	cN = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if cN != n {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if cO != 0 {
		goto t
	}
	t = B
u:
	if t == 0 {
		goto R
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if cQ == 6 {
		goto S
	}
T:
	aT = 0
	Fn9537(m, l3, 8513844, aT)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	c = aT
	goto b
J:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch cn - 2 {
	case 0:
		goto U
	case 1:
		H = 32
		goto k
	case 2:
		goto V
	default:
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aB == 10 {
		goto W
	}
	aD = l2
	aE = aB
X:
	switch aE&255 - 2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	case 7:
		goto af
	case 8, 9, 13, 15:
		goto ag
	case 10:
		goto ah
	case 11:
		goto ai
	case 12:
		goto aj
	case 14:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	default:
		aF = 8710982
	}
an:
	h = aF
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	Fn11880(m, 8681744, b - -64)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	c = 0
	goto b
K:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch bW - 2 {
	case 0, 1:
		goto ao
	case 2:
		goto v
	default:
	case 4:
		goto ap
	case 5:
		goto aq
	}
ar:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if au == 10 {
		goto as
	}
	aw = l2
	ax = au
at:
	switch ax&255 - 2 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	case 6:
		goto aA
	case 7:
		goto aB
	case 8, 9, 13, 15:
		goto aC
	case 10:
		goto aD
	case 11:
		goto aE
	case 12:
		goto aF
	case 14:
		goto aG
	case 16:
		goto aH
	case 17:
		goto aI
	default:
		ay = 8710982
	}
aJ:
	g = ay
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn11880(m, 8681675, b+48)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	c = 0
	goto b
H:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch bK - 2 {
	case 0, 1:
		goto aK
	case 2:
		goto aL
	default:
	case 4:
		goto aM
	}
aN:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ai == 10 {
		goto aO
	}
	ak = l2
	al = ai
aP:
	switch al&255 - 2 {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	case 4:
		goto aU
	case 5:
		goto aV
	case 6:
		goto aW
	case 7:
		goto aX
	case 8, 9, 13, 15:
		goto aY
	case 10:
		goto aZ
	case 11:
		goto a0
	case 12:
		goto a1
	case 14:
		goto a2
	case 16:
		goto a3
	case 17:
		goto a4
	default:
		am = 8710982
	}
a5:
	f = am
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn11880(m, 8681675, b+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c = 0
	goto b
G:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch by - 2 {
	case 0, 1:
		goto a6
	case 2:
		goto a7
	default:
	case 4:
		goto a8
	}
a9:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aa == 10 {
		goto ba
	}
	ac = l2
	ad = aa
bb:
	switch ad&255 - 2 {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 6:
		goto bi
	case 7:
		goto bj
	case 8, 9, 13, 15:
		goto bk
	case 10:
		goto bl
	case 11:
		goto bm
	case 12:
		goto bn
	case 14:
		goto bo
	case 16:
		goto bp
	case 17:
		goto bq
	default:
		ae = 8710982
	}
br:
	e = ae
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn11880(m, 8681675, b+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c = 0
	goto b
F:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch bm - 2 {
	case 0, 1:
		goto bs
	case 2:
		goto bt
	default:
	case 4:
		goto bu
	}
bv:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S == 10 {
		goto bw
	}
	U = l2
	V = S
bx:
	switch V&255 - 2 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	case 4:
		goto bC
	case 5:
		goto bD
	case 6:
		goto bE
	case 7:
		goto bF
	case 8, 9, 13, 15:
		goto bG
	case 10:
		goto bH
	case 11:
		goto bI
	case 12:
		goto bJ
	case 14:
		goto bK
	case 16:
		goto bL
	case 17:
		goto bM
	default:
		W = 8710982
	}
bN:
	d = W
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11880(m, 8681675, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = 0
	goto b
l:
	if uint32(w) <= 2 {
		goto bO
	}
	X = 0
	Fn9538(m, l3, 8506593, X)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c = X
	goto b
bP:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = bw
	goto l
bu:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = Fn11703(m, bo, b+108, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 4 {
		goto bP
	}
	goto bv
bs:
	R = Fn11642(m, l2, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	w = R
	goto l
bt:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	w = Q
	goto l
a:
	return 0
bL:
	W = 8705109
	goto bN
bz:
	d = 8780740
	goto g
by:
	d = 8800673
	goto g
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	d = 8493992
	goto g
bK:
	d = 8896023
	goto g
bJ:
	d = 8891287
	goto g
bD:
	d = 8414685
	goto g
bI:
	d = 8839066
	goto g
bH:
	d = 8839331
	goto g
bF:
	d = 8869551
	goto g
bC:
	d = 8758555
	goto g
bB:
	d = 8494133
	goto g
bA:
	d = 8459864
	goto g
bE:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	d = bu + 16
	goto g
bw:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = T + 8
	V = br
	goto bx
bO:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(w)
	c = 1
	goto b
m:
	if uint32(x) <= 2 {
		goto bQ
	}
	af = 0
	Fn9538(m, l3, 8506408, af)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c = af
	goto b
bR:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	x = bI
	goto m
a8:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	bB = Fn11703(m, bA, b+108, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 4 {
		goto bR
	}
	goto a9
a6:
	Z = Fn11642(m, l2, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	x = Z
	goto m
a7:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	x = Y
	goto m
bp:
	ae = 8705109
	goto br
bd:
	e = 8780740
	goto f
bc:
	e = 8800673
	goto f
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	e = 8493992
	goto f
bo:
	e = 8896023
	goto f
bn:
	e = 8891287
	goto f
bh:
	e = 8414685
	goto f
bm:
	e = 8839066
	goto f
bl:
	e = 8839331
	goto f
bj:
	e = 8869551
	goto f
bg:
	e = 8758555
	goto f
bf:
	e = 8494133
	goto f
be:
	e = 8459864
	goto f
bi:
	bE = *(*int32)(unsafe.Add(a, uint32(ac)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	e = bG + 16
	goto f
ba:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	ac = ab + 8
	ad = bD
	goto bb
bQ:
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(x)
	c = 1
	goto b
n:
	if uint32(y) <= 2 {
		goto bS
	}
	an = 0
	Fn9538(m, l3, 8506208, an)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c = an
	goto b
bT:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = bU
	goto n
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	bN = Fn11703(m, bM, b+108, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 4 {
		goto bT
	}
	goto aN
aK:
	ah = Fn11642(m, l2, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	y = ah
	goto n
aL:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	y = ag
	goto n
a3:
	am = 8705109
	goto a5
aR:
	f = 8780740
	goto e
aQ:
	f = 8800673
	goto e
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	f = 8493992
	goto e
a2:
	f = 8896023
	goto e
a1:
	f = 8891287
	goto e
aV:
	f = 8414685
	goto e
a0:
	f = 8839066
	goto e
aZ:
	f = 8839331
	goto e
aX:
	f = 8869551
	goto e
aU:
	f = 8758555
	goto e
aT:
	f = 8494133
	goto e
aS:
	f = 8459864
	goto e
aW:
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	f = bS + 16
	goto e
aO:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	ak = aj + 8
	al = bP
	goto aP
bS:
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(y)
	c = 1
	goto b
w:
	if G == 0 {
		goto bU
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+38)) = uint16(G)
	c = 1
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	G = A
	goto w
bV:
	ck = Fn11642(m, l2, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	A = ck
	goto o
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = Fn11703(m, cb, b+108, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 4 {
		goto ar
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = ce
	goto w
ao:
	b9 = Fn11642(m, l2, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	A = b9
	goto o
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = b8
	goto o
aq:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bX&4 != 0 {
		goto bW
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(b1|q)<<2)))
	if aq == -1 {
		F = q
		goto p
	}
	ar = aq
bX:
	z = ar + ap
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if b2 != q {
		goto x
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if b3 != 0 {
		goto x
	}
	r = z
y:
	if r == 0 {
		goto q
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if b4 != 4 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b5&-2 != 8 {
		goto q
	}
	at = 0
	Fn9538(m, l3, 8854272, at)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	c = at
	goto b
q:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if b7 != 4 {
		goto bV
	}
	goto v
p:
	r = F
	goto y
bW:
	bY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(q) < uint32(bY) {
		goto bY
	}
bZ:
	r = 0
	goto y
bY:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ao = bZ + 0
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if b0 != 0 {
		F = ao
		goto p
	}
	goto bZ
b0:
	F = q
	goto p
x:
	as = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if as != -1 {
		ar = as
		goto bX
	}
	goto b0
aH:
	ay = 8705109
	goto aJ
av:
	g = 8780740
	goto d
au:
	g = 8800673
	goto d
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	g = 8493992
	goto d
aG:
	g = 8896023
	goto d
aF:
	g = 8891287
	goto d
az:
	g = 8414685
	goto d
aE:
	g = 8839066
	goto d
aD:
	g = 8839331
	goto d
aB:
	g = 8869551
	goto d
ay:
	g = 8758555
	goto d
ax:
	g = 8494133
	goto d
aw:
	g = 8459864
	goto d
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(aw)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	g = ci + 16
	goto d
as:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	aw = av + 8
	ax = cf
	goto at
bU:
	az = 0
	Fn9538(m, l3, 8506272, az)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	c = az
	goto b
k:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	cw = cv&223 | H
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(cw)
	aG = 1
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	if aH == 0 {
		c = aG
		goto b
	}
	cy = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, l0, 17, l2)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	c = aG
	goto b
U:
	H = 0
	goto k
V:
	co = Fn11668(m, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto b1
	}
	aA = 0
b2:
	H = aA
	goto k
b1:
	aA = 32
	goto b2
al:
	aF = 8705109
	goto an
Z:
	h = 8780740
	goto c
Y:
	h = 8800673
	goto c
ag:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	h = 8493992
	goto c
ak:
	h = 8896023
	goto c
aj:
	h = 8891287
	goto c
ad:
	h = 8414685
	goto c
ai:
	h = 8839066
	goto c
ah:
	h = 8839331
	goto c
af:
	h = 8869551
	goto c
ac:
	h = 8758555
	goto c
ab:
	h = 8494133
	goto c
aa:
	h = 8459864
	goto c
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	h = ct + 16
	goto c
W:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	aE = cq
	goto X
N:
	aI = 0
	Fn4331(m, l0, aI, 9210829, 8552491)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	c = aI
	goto b
O:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aJ == 10 {
		goto b3
	}
	aL = l2
	aM = aJ
b4:
	switch aM&255 - 2 {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
		goto b8
	case 4:
		goto b9
	case 5:
		goto ca
	case 6:
		goto cb
	case 7:
		goto cc
	case 8, 9, 13, 15:
		goto cd
	case 10:
		goto ce
	case 11:
		goto cf
	case 12:
		goto cg
	case 14:
		goto ch
	case 16:
		goto ci
	case 17:
		goto cj
	default:
		aN = 8710982
	}
ck:
	i = aN
h:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	Fn9537(m, l3, 8678369, b+96)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	c = 0
	goto b
ci:
	aN = 8705109
	goto ck
b6:
	i = 8780740
	goto h
b5:
	i = 8800673
	goto h
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	i = 8493992
	goto h
ch:
	i = 8896023
	goto h
cg:
	i = 8891287
	goto h
ca:
	i = 8414685
	goto h
cf:
	i = 8839066
	goto h
ce:
	i = 8839331
	goto h
cc:
	i = 8869551
	goto h
b9:
	i = 8758555
	goto h
b8:
	i = 8494133
	goto h
b7:
	i = 8459864
	goto h
cb:
	cE = *(*int32)(unsafe.Add(a, uint32(aL)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	i = cG + 16
	goto h
b3:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	aL = aK + 8
	aM = cD
	goto b4
j:
	t = I
	goto u
P:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(n) < uint32(cJ) {
		goto cl
	}
cm:
	t = 0
	goto u
cl:
	cK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aO = cK + 0
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if cL != 0 {
		I = aO
		goto j
	}
	goto cm
cn:
	I = n
	goto j
t:
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aS != -1 {
		aR = aS
		goto Q
	}
	goto cn
R:
	Fn9538(m, l3, 9232039, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	c = n
	goto b
co:
	o = *(*int32)(unsafe.Add(a, _consts[24]))
	if l == o {
		goto z
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if cU&1 != 0 {
		goto cp
	}
	aX = l
cq:
	C = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = base.B2i32(C == o)
	if C == o {
		D = aY
		goto r
	}
	if C != 0 {
		aX = C
		goto cq
	}
	D = aY
r:
	aZ = D
cr:
	if aZ != 0 {
		goto z
	}
	a0 = 0
	Fn9537(m, l3, 8468019, a0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	c = a0
	goto b
S:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	l = Fn10044(m, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if l != 0 {
		goto co
	}
	goto T
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if a1 == 0 {
		goto A
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if cX&6 != 0 {
		goto A
	}
	a2 = 0
	Fn9537(m, l3, 8584337, a2)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	c = a2
	goto b
cp:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if aU == 0 {
		goto cs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)+288))
	J = cV
	K = aU - 1
ct:
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	aW = base.B2i32(aV == o)
	if aV == o {
		D = aW
		goto r
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto ct
	}
	D = aW
	goto r
cs:
	aZ = 0
	goto cr
A:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = 1
	a3 = 0
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if cZ&4 != 0 {
		goto cu
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+(c3|L)<<2)))
	if a6 == -1 {
		N = a3
		goto s
	}
	a7 = a6
cv:
	E = a7 + a5
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if c4 != L {
		goto B
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if c5 != 0 {
		goto B
	}
	k = E
C:
	if k == 0 {
		goto D
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if c6 == 7 {
		goto D
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a9 == 10 {
		goto cw
	}
	bb = k
	bc = a9
cx:
	switch bc&255 - 2 {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	case 3:
		goto cB
	case 4:
		goto cC
	case 5:
		goto cD
	case 6:
		goto cE
	case 7:
		goto cF
	case 8, 9, 13, 15:
		goto cG
	case 10:
		goto cH
	case 11:
		goto cI
	case 12:
		goto cJ
	case 14:
		goto cK
	case 16:
		goto cL
	case 17:
		goto cM
	default:
		bd = 8710982
	}
cN:
	j = bd
i:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	Fn9537(m, l3, 8678235, b+80)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	c = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if dc != 0 {
		goto cO
	}
cP:
	O = 1
	if k == 0 {
		c = O
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = de
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = P
	if be&65280 == 0 {
		c = O
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = df + 1
	c = O
	goto b
s:
	k = N
	goto C
cu:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(L) < uint32(c0) {
		goto cQ
	}
cR:
	k = 0
	goto C
cQ:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a4 = c1 + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if c2 != 0 {
		N = a4
		goto s
	}
	goto cR
cS:
	N = a3
	goto s
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a8 != -1 {
		a7 = a8
		goto cv
	}
	goto cS
cL:
	bd = 8705109
	goto cN
cz:
	j = 8780740
	goto i
cy:
	j = 8800673
	goto i
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	j = 8493992
	goto i
cK:
	j = 8896023
	goto i
cJ:
	j = 8891287
	goto i
cD:
	j = 8414685
	goto i
cI:
	j = 8839066
	goto i
cH:
	j = 8839331
	goto i
cF:
	j = 8869551
	goto i
cC:
	j = 8758555
	goto i
cB:
	j = 8494133
	goto i
cA:
	j = 8459864
	goto i
cE:
	c8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	j = da + 16
	goto i
cw:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	bb = ba + 8
	bc = c7
	goto cx
cO:
	Fn11805(m, l0+72)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto cP
cT:
	dv = Fn28015(m, l0+32, 9211274)
	a = m.M
	if dv == 0 {
		goto cU
	}
	bk = 0
	Fn4332(m, l0, bk)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	c = bk
	goto b
L:
	dh = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(dh)
	di = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if dj != 0 {
		goto cV
	}
	bi = bf
cW:
	dp = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	dq = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		goto cX
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	if dt != 0 {
		goto cT
	}
	goto M
cV:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bg
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = dk - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh == bg {
		goto cY
	}
	dm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dm&-1008 != 0 {
		goto E
	}
	Fn11215(m, v)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = do
	goto cW
cY:
	Fn11600(m, v)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto E
cX:
	c = 1
	goto b
cU:
	c = 0
	goto b
}
func Fn4365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn9467(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn11260(m, n, 13, 3262, 0)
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
	j = Fn9490(m, ad&-8+24)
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
	Fn4331(m, bp, l1, 9187770, 8922321)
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
	Fn9443(m, p)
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
	Fn11646(m, i)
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
	Fn11641(m, i)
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
	aN = Fn11649(m, i)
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
	bA = Fn28015(m, l1+8, 9211274)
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
	Fn9443(m, q)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = Fn9490(m, o&-8+24)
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
	aW = Fn11852(m, b+ab, ac, 8883894, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4331(m, aY, l1, 9210829, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, a1)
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
	Fn4331(m, bj, l1, 9187770, 8922321)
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
	Fn4331(m, bs, l1, 9205610, 8941140)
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
	bU = Fn9469(m)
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
	bW = Fn11310(m, f, bQ, b+16)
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
	b2 = Fn28015(m, l1+8, 9211274)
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
	b8 = Fn11319(m, f, b7)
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
	Fn4332(m, bB, l1)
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
	bG = Fn11319(m, f, az)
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
	bL = Fn9469(m)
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
	bN = Fn11293(m, f, aA, b+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bN)))
	x = bP
	goto aq
au:
	bJ = Fn9441(m, 64)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = bJ
	goto av
ao:
	bS = Fn9441(m, 64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = bS
	goto ap
ar:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	Fn4332(m, b3, l1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto as
at:
	b5 = Fn11316(m, f, aD)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn4491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, ad, b, e, ae, K, af, L, ag, ah, ai, l, n, aj, N, ak int32
	var O, w, P, q, al, am, an, r, o, p, ao, Q, ap, R, aq, S int32
	var g, ar, as, at, i, au, av, h, aw, ax, c, ay, az, j, aA, aB int32
	var aC, d, aD, aE, aF, f, aG, aH, aI, k, aJ, aK, x, y, aL, aM int32
	var z, T, A, U, s, aN, aO, aP, B, V, C, W, t, aQ, aR, aS int32
	var D, X, E, Y, u, aT, aU, aV, F, Z, G, aa, v, aW, aX, aY int32
	var H, ab, aZ, a0, ac, I int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB int64
	_ = ah
	J = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		I = J
		goto c
	case 16:
		goto n
	default:
	}
	switch l1 - 1000 {
	case 0:
		goto o
	default:
		I = J
	case 2:
		goto p
	}
c:
	m.G0 = b + 80
	return I
a:
	I = 1
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = 0
	if x == y {
		z = y
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+256))
	if aL != 0 {
		z = y
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)+568))
	z = aM
d:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 0
	if T == A {
		B = A
		goto e
	}
	U = T + 580
q:
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if s == 0 {
		B = A
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = Fn28015(m, aN, 8762528)
	a = m.M
	if aO != 0 {
		U = s
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	B = aP
e:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	C = 0
	if V == C {
		D = C
		goto f
	}
	W = V + 580
r:
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	if t == 0 {
		D = C
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aR = Fn28015(m, aQ, 8602543)
	a = m.M
	if aR != 0 {
		W = t
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	D = aS
f:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	E = 0
	if X == E {
		F = E
		goto g
	}
	Y = X + 580
s:
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	if u == 0 {
		F = E
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aU = Fn28015(m, aT, 8656381)
	a = m.M
	if aU != 0 {
		Y = u
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	F = aV
g:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	G = 0
	if Z == G {
		H = G
		goto h
	}
	aa = Z + 580
t:
	v = *(*int32)(unsafe.Add(a, uint32(aa)))
	if v == 0 {
		H = G
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aX = Fn28015(m, aW, 8829776)
	a = m.M
	if aX != 0 {
		aa = v
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	H = aY
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	ab = Fn11854(m, 0, 8574624, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if a0&64 != 0 {
		goto u
	}
	ac = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ac
	goto a
m:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R)+256))
	S = aq
x:
	switch S {
	case 0, 3:
		goto y
	default:
	case 2:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 10:
		goto E
	}
	k = Fn9465(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+31)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	bA = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(k)+23)) = bB
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	w = 0
	if O == w {
		r = w
		goto i
	}
	P = O + 580
F:
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	if q == 0 {
		r = w
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = Fn28015(m, al, 8669135)
	a = m.M
	if am != 0 {
		P = q
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = an
i:
	o = Fn28022(m, r)
	a = m.M
	p = Fn9490(m, o&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	Q = p + 16
	if o != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+o))) = uint8(ap)
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6
	ah = Fn9116(m, b - -64, 16, 8953993, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	l = Fn28022(m, b - -64)
	a = m.M
	n = Fn9490(m, l&-8+24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	N = n + 16
	if l != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(N+l))) = uint8(ak)
	goto a
p:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	goto a
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	if af != 0 {
		goto K
	}
	L = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = L
	goto a
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if ae != 0 {
		goto M
	}
	K = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K
	goto a
M:
	K = 3
	goto N
K:
	L = 3
	goto L
b:
	return 0
I:
	base.MemoryCopy(m, N, b - -64, l)
	goto J
G:
	base.MemoryCopy(m, Q, r, o)
	goto H
E:
	f = Fn9469(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+57)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	bv = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bz
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(aI)
	goto a
C:
	d = Fn9470(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 214748364800
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+66)) = uint8(aE)
	bp = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bu
	aF = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto a
D:
	j = Fn9467(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 115964116992
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+43)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	bm = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bo
	aC = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(j)+39)) = aC
	goto a
B:
	c = Fn9471(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	be = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	goto a
A:
	h = Fn9468(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+55)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	a9 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(h)+47)) = bd
	goto a
y:
	i = Fn9467(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 133143986176
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	a5 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(i)+39)) = a8
	goto a
z:
	g = Fn9468(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 146028888064
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+50)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	a1 = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a4
	at = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(g)+48)) = uint16(at)
	goto a
w:
	S = 1
	goto x
u:
	ac = 6
	goto v
}
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bc, c, Z, aa, ab, bd, b, ac, ad, be, bf, e, ae, bg, bh, af int32
	var h, l, bi, bj, n, t, ag, u, bk, v, bl, bm, ah, bn, ai, aj int32
	var ak, bo, w, al, x, bp, y, bq, br, am, bs, an, ao, ap, bt, bu int32
	var aq, bv, bw, z, ar, A, bx, B, by, bz, as, bA, at, au, av, C int32
	var bB, D, bC, E, bD, bE, bF, F, aw, bG, f, i, bH, bI, bJ, o int32
	var bK, ax, bL, G, bM, bN, H, bO, I, bP, J, bQ, bR, bS, j, ay int32
	var bT, az, p, bU, bV, bW, aA, bX, aB, aC, aD, q, bY, bZ, b0, b1 int32
	var aE, b2, b3, b4, b5, b6, aF, K, L, b7, b8, b9, aG, ca, aH, aI int32
	var aJ, aK, N, aL, r, O, aM, aN, cb, P, cc, cd, s, aO, Q, aP int32
	var aQ, ce, R, aR, S, T, cf, cg, ch, aS, ci, aT, aU, aV, U, cj int32
	var ck, cl, aW, cm, aX, aY, aZ, a0, a1, cn, a2, a3, co, cp, cq, a4 int32
	var d, cr, cs, a5, k, a6, V, ct, W, cu, cv, a7, cw, a8, a9, ba int32
	var cx, bb, X, Y, cy, g int32
	var cz float64
	_, _, _, _, _, _, _, _, _, _, _ = bl, bq, by, bD, bQ, bV, bZ, b8, cg, ck, cu
	bc = m.G0
	c = bc - 80
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if Z != 0 {
		goto j
	}
k:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y == X {
		g = X
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cy - l5
	g = X
c:
	m.G0 = c + 80
	return g
j:
	aa = l6 & 4096
	ab = c + 79
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b = bd
	ac = 0
	ad = Z
l:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if be&4 != 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = bf
	ae = b + 24
n:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bg != 0 {
		goto o
	}
p:
	bb = ad - 1
	if bb != 0 {
		b = ae
		ac = e
		ad = bb
		goto l
	}
	goto k
m:
	e = ac
	ae = b + 16
	goto n
o:
	if e == 0 {
		goto q
	}
	af = e + 16
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto s
	}
	y = h
t:
	bq = Fn11745(m, l1, y, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = y
	ao = am
	ap = bs
u:
	if h != 0 {
		goto v
	}
w:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = an
x:
	if l3 == 0 {
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch bu - 2 {
	case 0, 1:
		goto f
	default:
	case 4:
		goto y
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bB + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(D) < uint32(bC) {
		F = D
		aw = C
		goto A
	}
	E = D
B:
	bD = Fn11745(m, l1, E, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = E
	aw = bF
A:
	bG = 61
	*(*uint8)(unsafe.Add(a, uint32(F+aw+15))) = uint8(bG)
	f = F
C:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch bH - 1 {
	case 0:
		goto D
	default:
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a0 == 10 {
		goto H
	}
	a2 = b
	a3 = a0
I:
	switch a3&255 - 2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8, 9, 13, 15:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 14:
		goto V
	case 16:
		goto W
	case 17:
		goto X
	default:
		a4 = 8710982
	}
Y:
	d = a4
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn11880(m, 8680952, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	g = -1
	goto c
q:
	Fn11882(m, 8496680, 0)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		g = -1
		goto c
	}
a:
	return 0
r:
	l = Fn27198(m, l0, af, h)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if l == 0 {
		goto Z
	}
	n = Fn28022(m, l)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 0 {
		goto aa
	}
	v = n
ab:
	bl = Fn11745(m, l1, v, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = v
	aj = ah
	ak = bn
ac:
	if n != 0 {
		goto ad
	}
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ai
	Fn28045(m, l)
	a = m.M
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	Fn8929(m, 0, 8, 9270013, c+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	g = -1
	goto c
aa:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = ag + n
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(u) < uint32(bk) {
		ai = u
		aj = t
		ak = ag
		goto ac
	}
	v = u
	goto ab
ad:
	base.MemoryCopy(m, aj+ak+16, l, n)
	goto ae
s:
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = al + h
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(x) < uint32(bp) {
		an = x
		ao = w
		ap = al
		goto u
	}
	y = x
	goto t
v:
	base.MemoryCopy(m, ao+ap+16, af, h)
	goto w
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = ar + 4
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(A) < uint32(bx) {
		at = A
		au = z
		av = ar
		goto ag
	}
	B = A
ah:
	by = Fn11745(m, l1, B, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = B
	au = as
	av = bA
ag:
	*(*int32)(unsafe.Add(a, uint32(au+av)+16)) = 542329120
	f = at
	goto C
y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bv != 4 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if bw != 1280070990 {
		goto e
	}
	goto f
af:
	B = 4
	goto ah
z:
	E = 1
	goto B
g:
	if l5 != 0 {
		goto ai
	}
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = a9
	goto p
h:
	cu = Fn11745(m, l1, W, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = a7
	a9 = W
	ba = cw
	goto g
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = a6 + l5
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(V) < uint32(ct) {
		a8 = k
		a9 = V
		ba = a6
		goto g
	}
	W = V
	goto h
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a5 == 0 {
		W = l5
		goto h
	}
	k = a5
	goto d
F:
	cz = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn11748(m, l1, cz, 6, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto i
D:
	U = f + 4
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cj) <= uint32(U) {
		goto ak
	}
	aX = i
	aY = f
al:
	*(*int32)(unsafe.Add(a, uint32(aY+aX)+16)) = 1280070990
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = U
	k = aZ
	goto d
E:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N < 0 {
		goto am
	}
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cd)
	s = N
	aO = ab
an:
	Q = aO - 1
	aP = 10
	aQ = base.I32_div_u_s(s, aP)
	ce = s - aQ*aP | 48
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ce)
	if 9 < uint32(s) {
		s = aQ
		aO = Q
		goto an
	}
	R = Q
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = ab - R
	T = aR + S
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cf) <= uint32(T) {
		goto ap
	}
	aT = aR
	aU = i
aq:
	if S != 0 {
		goto ar
	}
as:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = T
	k = aV
	goto d
G:
	if aa != 0 {
		goto at
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = f + K
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(b7) <= uint32(L) {
		goto au
	}
	aH = f
	aI = i
av:
	if K != 0 {
		goto aw
	}
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = L
	k = aK
	goto d
at:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	o = Fn9493(m, bJ, 2, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = Fn27194(m, l0, o, ax+16, bL, c+48)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bN == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	Fn8929(m, 0, 8, 8784507, c+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn9443(m, o)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	g = -1
	goto c
ay:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto az
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bO + 1
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(I) < uint32(bP) {
		j = I
		ay = H
		goto aA
	}
	J = I
aB:
	bQ = Fn11745(m, l1, J, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = J
	ay = bS
aA:
	bT = 39
	*(*uint8)(unsafe.Add(a, uint32(j+ay+15))) = uint8(bT)
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = j
	p = j + G
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bU) <= uint32(p) {
		goto aC
	}
	aB = j
	aC = az
aD:
	if G != 0 {
		goto aE
	}
aF:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = p
	q = p + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bY) <= uint32(q) {
		goto aG
	}
	aE = aD
aH:
	b2 = 39
	*(*uint8)(unsafe.Add(a, uint32(q+aE+15))) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = q
	Fn9443(m, o)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto i
az:
	J = 1
	goto aB
aC:
	bV = Fn11745(m, l1, p, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = bX
	aC = aA
	goto aD
aE:
	base.MemoryCopy(m, aB+aC+16, o, G)
	goto aF
aG:
	bZ = Fn11745(m, l1, q, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = b1
	goto aH
au:
	b8 = Fn11745(m, l1, L, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = ca
	aI = aG
	goto av
aw:
	aJ = 16
	base.MemoryCopy(m, aH+aI+aJ, aF+aJ, K)
	goto ax
am:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(aL)
	r = aL - N
	O = c + 78
aI:
	aM = 10
	aN = base.I32_div_u_s(r, aM)
	cb = r - aN*aM | 48
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cb)
	P = O - 1
	if 9 < uint32(r) {
		r = aN
		O = P
		goto aI
	}
	cc = 45
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cc)
	R = P
	goto ao
ap:
	cg = Fn11745(m, l1, T, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = ci
	aU = aS
	goto aq
ar:
	base.MemoryCopy(m, aT+aU+16, R, S)
	goto as
ak:
	ck = Fn11745(m, l1, U, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = aW
	aY = cm
	goto al
W:
	a4 = 8705109
	goto Y
K:
	d = 8780740
	goto b
J:
	d = 8800673
	goto b
R:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	d = 8493992
	goto b
V:
	d = 8896023
	goto b
U:
	d = 8891287
	goto b
O:
	d = 8414685
	goto b
T:
	d = 8839066
	goto b
S:
	d = 8839331
	goto b
Q:
	d = 8869551
	goto b
N:
	d = 8758555
	goto b
M:
	d = 8494133
	goto b
L:
	d = 8459864
	goto b
P:
	co = *(*int32)(unsafe.Add(a, uint32(a2)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	d = cq + 16
	goto b
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	a2 = a1 + 8
	a3 = cn
	goto I
ai:
	base.MemoryCopy(m, a8+ba+16, l4, l5)
	goto aj
}
func Fn4775(m *base.Module, l0 int32, l1 int32) {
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
	bi = Fn9565(m, bh, 9065284, b+144)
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
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	bt = *(*int32)(unsafe.Add(a, _consts[69]))
	bu = Fn10008(m, bt, 0, 8402467, b)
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
	bm = *(*int32)(unsafe.Add(a, _consts[70]))
	ah = 0
	bn = Fn10008(m, bm, ah, 8490653, ah)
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
	bB = *(*int32)(unsafe.Add(a, _consts[69]))
	bC = Fn10008(m, bB, 0, 9035509, b+128)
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
	bI = *(*int32)(unsafe.Add(a, _consts[69]))
	bJ = Fn10008(m, bI, 0, 9035586, b+112)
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
	bQ = Fn28009(m, v+16, e+16, au)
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
	bW = *(*int32)(unsafe.Add(a, _consts[69]))
	bX = Fn10008(m, bW, 0, 9035439, b+16)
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
	b5 = Fn28009(m, y+16, j+16, aC)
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
	cc = *(*int32)(unsafe.Add(a, _consts[69]))
	cd = Fn10008(m, cc, 0, 9035088, b+96)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
H:
	bL = Fn11774(m, e)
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
	b0 = Fn11774(m, j)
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
	Fn4828(m, b+192)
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
	c3 = Fn4893(m, s, b+168, b+284)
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
	Fn9443(m, o)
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
	Fn9443(m, p)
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
	db = Fn9235(m, da, 3)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int32)(unsafe.Add(a, _consts[71]))
	df = Fn10008(m, de, 0, 8580673, b - -64)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn9443(m, dh)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8871361
	i = 3
	goto e
U:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cg != 46 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8871333
	i = 4
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8602078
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
	aR = 8871333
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
	aT = 8871361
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8740366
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
	aO = 8602078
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
	aK = 8602078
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
		l = 8620522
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8740355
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
	cA = *(*int32)(unsafe.Add(a, _consts[69]))
	cB = Fn10008(m, cA, 0, 9035171, b+32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
ab:
	cF = Fn4885(m, f)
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
	cS = Fn28009(m, E+16, n+16, a1)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[71]))
	cK = Fn10008(m, cJ, 0, 8787984, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto c
aI:
	cN = Fn11774(m, n)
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
	cZ = Fn9499(m, a5)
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
	bd = Fn11291(m, bc+36, bb, b+288)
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
	ds = Fn4823(m, dr, b+284)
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
	Fn28045(m, o)
	a = m.M
	goto n
aj:
	Fn28045(m, p)
	a = m.M
	goto i
ak:
	Fn9443(m, ba)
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
	dn = Fn9472(m)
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
	dl = Fn9441(m, 112)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	af = dl
	goto aR
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	du = *(*int32)(unsafe.Add(a, _consts[71]))
	dv = Fn10008(m, du, 0, 8580673, b+48)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn9443(m, dx)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto F
	goto F
}
func Fn4883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var al, d, f, am, p, q, h, an, w, ao, x, ap, aq, ar, as, at int32
	var B, e, C, au, D, E, av, F, aw, ax, G, H, ay, I, J, az int32
	var K, aA, aB, b, aC, aD, aE, aF, aG, L, aH, aI, aJ, aK, r, N int32
	var O, P, s, aL, Q, aM, aN, R, S, aO, aP, aQ, aR, aS, aT, i int32
	var T, aU, U, aV, aW, aX, aY, aZ, V, a0, l, a1, a2, a3, y, a4 int32
	var a5, a6, a7, a8, a9, W, X, z, t, ba, bb, n, bc, bd, Y, be int32
	var g, A, bf, bg, bh, bi, bj, bk, bl, bm, Z, bn, bo, j, bp, aa int32
	var bq, ab, br, ac, bs, ad, ae, af, bt, o, bu, bv, ag, u, bw, bx int32
	var by, bz, bA, ah, bB, bC, bD, k, bE, bF, bG, bH, bI, bJ, bK, v int32
	var bL, bM, bN, bO, ai, bP, bQ, bR, aj, ak, bS, bT, bU, bV, bW, c int32
	_, _, _, _, _, _, _, _ = ar, aF, aH, aS, a7, bn, bT, bV
	al = m.G0
	d = al - 80
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if f == 114 {
		goto o
	}
	p = 1
p:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	h = l1 + 16
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = Fn4882(m, h, an, q, q, l6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = w
	x = -1
	if w == 0 {
		c = x
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if p&ap != 1 {
		goto i
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+228)))
	if aq&128 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	ar = Fn11852(m, l6, 4096, 8752369, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = x
b:
	m.G0 = d + 80
	return c
o:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	p = base.B2i32(am == 43)
	goto p
a:
	return 0
i:
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	bT = Fn11852(m, l6, 4096, 8391891, d+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	c = x
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	bV = Fn11852(m, l6, 4096, 8685977, d+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = -1
	goto b
j:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	B = base.B2i32(f == 114) | at
	e = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if l5 != 0 {
		goto r
	}
	G = 0
	if B&1 == G {
		goto s
	}
t:
	I = l6
u:
	J = Fn4884(m, e, l2, l3, G, I, l7)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if J != 0 {
		b = J
		goto k
	}
	if f == 114 {
		goto f
	}
	K = 0
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if aA != 1 {
		c = K
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if aB&128 != 0 {
		c = K
		goto b
	}
f:
	c = -1
	goto b
l:
	if r&4 != 0 {
		goto v
	}
	P = r
w:
	if P&8 != 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 2 {
		goto y
	}
	if p != 0 {
		goto z
	}
	bu = Fn4887(m, b, l6, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == -1 {
		c = -1
		goto b
	}
c:
	ag = 0
	u = Fn9464(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	bx = Fn4876(m, b, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bx
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bA == 0 {
		k = b
		goto m
	}
	ah = Fn4874(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if ah != 0 {
		k = ah
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9443(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c = -1
	goto b
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ != 0 {
		goto q
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	r = aK
	N = b + 106
	goto l
B:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	if L&2 == 0 {
		r = L
		N = b + 106
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l2
	aH = Fn11852(m, l6, 4096, 8685880, d - -64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = -1
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l2
	aF = Fn11852(m, l6, 4096, 8841426, d+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = -1
	goto b
k:
	if p == 0 {
		goto B
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if aC&1 == 0 {
		goto A
	}
	aD = Fn4885(m, d+76)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto j
	}
	goto C
r:
	if B&1 == 0 {
		goto D
	}
E:
	D = l6
F:
	E = Fn4884(m, e, l2, l3, l5, D, l7)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if E != 0 {
		b = E
		goto k
	}
	if f == 114 {
		goto f
	}
	F = 0
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if aw != 1 {
		c = F
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if ax&128 == 0 {
		goto f
	}
	c = F
	goto b
D:
	C = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if au&128 == C {
		D = C
		goto F
	}
	goto E
s:
	H = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if ay&128 == H {
		I = H
		goto u
	}
	goto t
v:
	if f == 114 {
		c = -1
		goto b
	}
	O = r & 65531
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(O)
	P = O
	goto w
x:
	s = Fn9464(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	Q = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if aM&1 != 0 {
		c = Q
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN + R
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(S)+176))
	*(*int32)(unsafe.Add(a, uint32(S)+176)) = aO + R
	c = Q
	goto b
y:
	if f == 119 {
		goto G
	}
	if f != 97 {
		goto c
	}
	aS = Fn4878(m, b, 2, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
G:
	aQ = Fn4886(m, e, b, l6)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != -1 {
		goto c
	}
	c = -1
	goto b
z:
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i != 0 {
		goto H
	}
I:
	if f == 119 {
		goto J
	}
	V = -1
	a0 = m.G0
	l = a0 - 16
	m.G0 = l
	a1 = Fn4887(m, b, l6, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		o = V
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == 2 {
		o = 0
		goto e
	}
	y = Fn9188(m, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if y == 0 {
		goto K
	}
	a7 = Fn4878(m, b, 0, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a9 == 0 {
		g = b
		goto d
	}
	W = b
	X = b
L:
	z = 0
	t = Fn4875(m, W)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if t == 0 {
		g = z
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+92))
	if bb == 0 {
		goto M
	}
	n = Fn4875(m, t)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if n == 0 {
		g = z
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if bd == 0 {
		goto N
	}
	Y = Fn4875(m, X)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if Y != n {
		W = n
		X = Y
		goto L
	}
	g = z
d:
	if g != 0 {
		goto O
	}
	A = b
P:
	bf = Fn4876(m, A, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	bi = Fn9258(m, bf, y, bh, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto Q
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if j == 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aa&64 != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = bq - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto g
	}
	if aa&128 != 0 {
		goto S
	}
	Fn9443(m, j)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	bs = ac << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bs)
	ad = ac
T:
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	bt = ad | ae
	*(*uint16)(unsafe.Add(a, uint32(b)+106)) = uint16(bt)
	o = af
e:
	m.G0 = l + 16
	if o != -1 {
		goto c
	}
	c = V
	goto b
H:
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T&64 != 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	U = aU - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto h
	}
	if T&128 != 0 {
		goto U
	}
	Fn9443(m, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	aX = aW << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(aX)
	goto I
U:
	Fn28045(m, i)
	a = m.M
	goto h
J:
	aY = Fn4886(m, e, b, l6)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != -1 {
		goto c
	}
	c = -1
	goto b
K:
	a5 = Fn9499(m, 8832312)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = a5
	o = -1
	goto e
M:
	g = t
	goto d
N:
	g = n
	goto d
O:
	A = g
	goto P
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(l))) = bm + Z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bl + Z
	bn = Fn11852(m, l6, 4096, 8512058, l)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	o = -1
	goto e
R:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	ad = bp
	goto T
S:
	Fn28045(m, j)
	a = m.M
	goto g
m:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+107)))
	if bE&1 == 0 {
		goto V
	}
	bG = *(*int32)(unsafe.Add(a, _consts[72]))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+224))
	bJ = *(*int32)(unsafe.Add(a, uint32(bG+bI*12)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+100))
	v = bJ + bK<<3
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if bL != 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bM != 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bN
n:
	bO = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ai = bO
W:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = ai
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if bQ&1 != 0 {
		c = ag
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR + aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bS = *(*int32)(unsafe.Add(a, uint32(ak)+176))
	*(*int32)(unsafe.Add(a, uint32(ak)+176)) = bS + aj
	c = ag
	goto b
V:
	bF = *(*int32)(unsafe.Add(a, uint32(k+56)))
	ai = bF
	goto W
}
func Fn5107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, al, b, E, am, an, ao, F, G, ap, aq, ar, H, as, at, c int32
	var au, av, aw, ax, ay, az, aA, I, aB, u, aC, aD, J, K, aE, L int32
	var p, v, N, aF, aG, aH, O, w, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, j, aZ, x, P, a0, a1, k int32
	var Q, R, a2, a3, l, a4, a5, d, a6, a7, a8, S, a9, T, ba, U int32
	var n, bb, bc, bd, be, e, bf, bg, bh, V, bi, W, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, g, q, bs, X, bt, Y, bu, bv, bw, y, Z int32
	var bx, by, bz, bA, aa, ab, bB, bC, r, bD, ac, ad, z, h, A, o int32
	var ae, B, af, ag, s, t, ah, ai, bE, bF, C, bG, bH, i, bI, bJ int32
	var aj, bK, D, bL, ak, bM int32
	_ = av
	f = 0
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	E = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ao = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 80
	F = 16
	*(*int32)(unsafe.Add(a, uint32(b+F))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 104
	if an == 8 {
		goto o
	}
	G = f
p:
	ap = Fn9566(m, am, G, 8532578, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if as == 8 {
		goto r
	}
s:
	au = *(*int32)(unsafe.Add(a, _consts[74]))
	av = Fn9987(m, au, 8413250, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
o:
	G = l0 + F
	goto p
a:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA != 0 {
		goto u
	}
	I = 1
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aB != 0 {
		goto w
	}
	u = 1
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 <= aC|aD {
		goto y
	}
	J = u
z:
	K = J + l3
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE != 0 {
		goto A
	}
	L = K
B:
	p = L + l2
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		w = p
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aF == 7 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aH != 0 {
		goto D
	}
	O = p
E:
	w = O
g:
	Fn5445(m, b+56, w, 9021750, 4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn5485(m, b+56, aJ, aK, c, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aM == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto h
	}
	Fn5446(m, b+56, 9013410, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5446(m, b+56, aP, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS < 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aT < 0 {
		goto i
	}
	Fn5446(m, b+56, 9028236, 5)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5481(m, b+56, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5481(m, b+56, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch aZ - 6 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	bd = Fn11655(m, j)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = bd
j:
	Fn5446(m, b+56, 9029883, 3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn5446(m, b+56, e+16, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V&64 != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	W = bi - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto c
	}
	if V&128 != 0 {
		goto H
	}
	Fn9443(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
c:
	if l2 != 0 {
		goto I
	}
J:
	if l3 != 0 {
		goto K
	}
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bm == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bn == 0 {
		goto k
	}
	Fn5446(m, b+56, 9108265, 5)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5485(m, b+56, bp, bq, c, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bs&2 != 0 {
		goto M
	}
	bx = Fn5451(m, c, q, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if 0 <= bx {
		goto l
	}
	Fn9443(m, q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
N:
	ax = Fn5550(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 <= ax {
		goto t
	}
	Fn5017(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
r:
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	c = *(*int32)(unsafe.Add(a, uint32(at-8)))
	if c != 0 {
		goto N
	}
	goto s
u:
	I = 3
	goto v
w:
	u = I
	goto x
y:
	J = u + 3
	goto z
A:
	L = K + 2
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(N)+24))
	w = aG + p
	goto g
D:
	O = p + 2
	goto E
F:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bb&64 != 0 {
		e = n
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
	e = n
	goto j
G:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if P == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	k = a1
	Q = P
O:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if R != 6 {
		goto P
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if a4&64 != 0 {
		d = l
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
	d = l
m:
	Fn5446(m, b+56, 9029883, 3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5446(m, b+56, d+16, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S&64 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	T = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto d
	}
	if S&128 != 0 {
		goto Q
	}
	Fn9443(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
d:
	U = Q - 1
	if U != 0 {
		k = k + (a0<<1&8 ^ 24)
		Q = U
		goto O
	}
	goto c
P:
	if R == 0 {
		goto d
	}
	a2 = Fn11655(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d = a2
	goto m
Q:
	Fn28045(m, d)
	a = m.M
	goto d
H:
	Fn28045(m, e)
	a = m.M
	goto c
I:
	Fn5446(m, b+56, 9127435, 4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto J
K:
	Fn5446(m, b+56, 9137193, 5)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto L
l:
	Fn9443(m, q)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if aa == 0 {
		goto R
	}
	if aa&2 != 0 {
		goto n
	}
	r = Fn5463(m, c, b+108)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if r != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
M:
	X = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if X != 0 {
		goto U
	}
V:
	Fn11750(m, c+136, g)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+140))
	y = bw
	Z = bv
W:
	if g != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g + y
	goto l
U:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(g) < uint32(bt-Y) {
		y = Y
		Z = X
		goto W
	}
	goto V
X:
	base.MemoryCopy(m, y+Z, q, g)
	goto Y
R:
	ab = 0
	bB = Fn5470(m, l0, l1, c, ab, ab)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if 0 <= bB {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	C = Fn5554(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = 3825
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(bH)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bI != 10 {
		goto Z
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if ak&65280 == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bM + 1
	goto b
S:
	ac = 9123169
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ad == 0 {
		goto aa
	}
	z = r + 1
	h = ac
	A = 6
	o = ad
ab:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o != ae {
		s = h
		t = o
		goto e
	}
	if ae == 0 {
		s = h
		t = o
		goto e
	}
	if A == 0 {
		s = h
		t = o
		goto e
	}
	B = 1
	af = h + B
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ag != 0 {
		z = z + B
		h = af
		A = A - B
		o = ag
		goto ab
	}
	s = af
	t = 0
e:
	ah = s
	ai = t
ac:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	Fn9443(m, r)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if ai-bE == 0 {
		goto n
	}
	goto T
aa:
	ah = ac
	ai = 0
	goto ac
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if aj&65280 == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
	goto b
}
func Fn6321(m *base.Module) {
	a := m.M
	var cw, f, cx, cy, cz, aU, cA, aV, cB, aW, ad, k, cC, ae, af, aX int32
	var ag, aY, ah, l, n, ai, cD, cE, aZ, a0, a1, D, E, cF, cG, cH int32
	var a2, a3, cI, cJ, a4, cK, a5, cL, a6, aj, o, cM, a7, ak, al, am int32
	var a8, an, p, q, ao, cN, cO, a9, ba, bb, F, G, cP, cQ, cR, bc int32
	var bd, be, cS, bf, cT, bg, cU, bh, H, bi, bj, cV, bk, bl, bm, c int32
	var bn, cW, cX, ap, aq, cY, bo, ar, bp, I, J, cZ, bq, c0, c1, br int32
	var as, bs, at, g, bt, bu, c2, bv, bw, r, c3, c4, au, bx, c5, c6 int32
	var K, by, bz, c7, bA, bB, bC, d, bD, c8, c9, av, aw, da, bE, ax int32
	var bF, L, N, db, bG, dc, dd, bH, ay, bI, az, h, bJ, bK, de, bL int32
	var bM, bN, s, df, dg, O, aA, dh, bO, P, bP, bQ, di, bR, bS, bT int32
	var e, bU, dj, dk, aB, aC, dl, bV, aD, bW, Q, R, dm, bX, dn, do int32
	var bY, aE, bZ, aF, i, b0, b1, dp, b2, b3, b4, t, dq, dr, S, aG int32
	var ds, b5, dt, du, dv, dw, aH, dx, b6, dy, dz, dA, T, dB, dC, b7 int32
	var b8, j, b9, dD, ca, dE, cb, dF, dG, cc, cd, dH, dI, dJ, ce, dK int32
	var dL, dM, b, aI, cf, aJ, u, v, aK, dN, dO, cg, ch, ci, U, V int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, w, dZ, d0, cj, d1, aL int32
	var ck, aM, x, y, aN, d2, d3, cl, cm, cn, W, X, d4, d5, d6, aO int32
	var co, aP, z, A, aQ, d7, d8, cp, cq, cr, Y, Z, d9, ea, eb, aR int32
	var cs, aS, B, C, aT, ec, ed, ct, cu, cv, aa, ab, ee, ef, eg, ac int32
	var eh, ei int32
	_, _, _, _ = cW, c8, dj, dW
	cw = m.G0
	f = cw - 32
	m.G0 = f
	cx = *(*int32)(unsafe.Add(a, _consts[75]))
	switch cx {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
N:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	cT = bf ^ 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(cT)
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	cU = bf | bg
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(cU)
	bh = *(*int32)(unsafe.Add(a, _consts[80]))
	if bh == 0 {
		goto O
	}
	j = bh
P:
	b9 = j + 16
	dD = Fn28017(m, b9, 9007739)
	a = m.M
	ca = dD + b9
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if dE != 0 {
		goto Q
	}
	cb = 0
R:
	if cb == 0 {
		goto t
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if dF&64 != 0 {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	cc = dG - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto d
	}
	cd = j
S:
	Fn9443(m, cd)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
t:
	dI = Fn6323(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != -1 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	w = *(*int32)(unsafe.Add(a, _consts[80]))
	if w != 0 {
		goto V
	}
b:
	m.G0 = f + 32
	return
L:
	cz = *(*int32)(unsafe.Add(a, _consts[81]))
	aU = Fn11258(m, cz, 8604750, 20)
	a = m.M
	if aU != 0 {
		goto W
	}
	ad = 0
X:
	if ad != 0 {
		goto Y
	}
	k = 0
Z:
	cC = *(*int32)(unsafe.Add(a, _consts[82]))
	if cC != 0 {
		goto h
	}
	if k == 0 {
		goto h
	}
	ae = -128
aa:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[83])))
	if af != 0 {
		goto ab
	}
ac:
	a2 = ae + 4
	if a2 != 0 {
		ae = a2
		goto aa
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = a3
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	Fn8929(m, a3, 2, 8925208, f)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
M:
	Fn6322(m, 8, 8904197)
	a = m.M
	cy = m.ExcPending
	if cy == 0 {
		goto b
	}
a:
	return
W:
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(cA+20)))
	cB = *(*int32)(unsafe.Add(a, _consts[3]))
	if aV != 0 {
		goto ad
	}
	aW = cB
ae:
	ad = aW
	goto X
ad:
	aW = aV
	goto ae
Y:
	k = ad + 16
	goto Z
h:
	cJ = *(*int32)(unsafe.Add(a, _consts[81]))
	a4 = Fn11258(m, cJ, 8604699, 25)
	a = m.M
	if a4 != 0 {
		goto af
	}
	aj = 0
ag:
	if aj != 0 {
		goto ah
	}
	o = 0
ai:
	cM = *(*int32)(unsafe.Add(a, _consts[84]))
	if cM != 0 {
		goto i
	}
	if o == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a7 != 0 {
		goto aj
	}
ak:
	be = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = be
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	Fn8929(m, be, 2, 8925136, f+16)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
al:
	*(*int32)(unsafe.Add(a, _consts[82])) = af
	goto h
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aY == ag {
		D = aX
		E = ag
		goto j
	}
	ah = k + 1
	l = aX
	n = aY
am:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai == 0 {
		goto an
	}
	if n == ai {
		goto u
	}
	cD = Fn27873(m, n)
	a = m.M
	cE = Fn27873(m, ai)
	a = m.M
	if cD == cE {
		goto u
	}
	D = l
	E = n
j:
	cF = Fn27873(m, E)
	a = m.M
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cH = Fn27873(m, cG)
	a = m.M
	if cF-cH == 0 {
		goto al
	}
	goto ac
ao:
	D = a0
	E = ag
	goto j
an:
	D = l
	E = n
	goto j
u:
	aZ = 1
	a0 = l + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a1 != 0 {
		ah = ah + aZ
		l = a0
		n = a1
		goto am
	}
	goto ao
af:
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cK+20)))
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	if a5 != 0 {
		goto ap
	}
	a6 = cL
aq:
	aj = a6
	goto ag
ap:
	a6 = a5
	goto aq
ah:
	o = aj + 16
	goto ai
i:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	goto N
ar:
	*(*int32)(unsafe.Add(a, _consts[84])) = al
	goto i
aj:
	ak = a7
	al = 25490240
as:
	am = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a8 == am {
		F = ak
		G = am
		goto k
	}
	an = o + 1
	p = ak
	q = a8
at:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ao == 0 {
		goto au
	}
	if q == ao {
		goto v
	}
	cN = Fn27873(m, q)
	a = m.M
	cO = Fn27873(m, ao)
	a = m.M
	if cN == cO {
		goto v
	}
	F = p
	G = q
k:
	cP = Fn27873(m, G)
	a = m.M
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cR = Fn27873(m, cQ)
	a = m.M
	if cP-cR == 0 {
		goto ar
	}
	bc = al + 12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd != 0 {
		ak = bd
		al = bc
		goto as
	}
	goto ak
av:
	F = ba
	G = am
	goto k
au:
	F = p
	G = q
	goto k
v:
	a9 = 1
	ba = p + a9
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bb != 0 {
		an = an + a9
		p = ba
		q = bb
		goto at
	}
	goto av
O:
	if bg&1 == 0 {
		goto e
	}
	H = Fn11258(m, 25638224, 9115067, 7)
	a = m.M
	if H == 0 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if bi == 10 {
		goto aw
	}
	bk = H
	bl = bi
ax:
	if bl&255 != 7 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bk)))
	c = *(*int32)(unsafe.Add(a, _consts[86]))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn == 0 {
		goto ay
	}
	ap = bn
az:
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aq+(cY|ap)<<2)))
	if bo == -1 {
		goto aA
	}
	ar = bo + aq
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bp == c {
		at = ar
		goto w
	}
	I = ar
	J = bp
aB:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cZ != ap {
		goto l
	}
	if J == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq != c0 {
		goto l
	}
	c1 = Fn28009(m, J+16, c+16, bq)
	a = m.M
	if c1 == 0 {
		at = I
		goto w
	}
l:
	br = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if br == -1 {
		goto aC
	}
	as = br + aq
	bs = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if bs != c {
		I = as
		J = bs
		goto aB
	}
	at = as
w:
	g = at
x:
	if g == 0 {
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bt == 10 {
		goto aD
	}
	bv = g
	bw = bt
aE:
	if bw&255 != 6 {
		au = 0
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(bv)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c3&64 != 0 {
		au = r
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c4 + 1
	au = r
y:
	bx = 0
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(bx)
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(bx)
	*(*int32)(unsafe.Add(a, _consts[80])) = au
e:
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if c5 != 0 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[80]))
	if c6 == 0 {
		goto aF
	}
aG:
	dt = *(*int32)(unsafe.Add(a, _consts[87]))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if du == 0 {
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dv == 0 {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, _consts[89]))
	aH = Fn11258(m, dw, 9060568, 12)
	a = m.M
	if aH == 0 {
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if dx != 6 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	dy = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if dy == 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, _consts[87]))
	dA = Fn28030(m, b6+16, dz)
	a = m.M
	if dA != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[80]))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if dB&64 != 0 {
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(T)))
	b7 = dC - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 == 0 {
		cd = T
		goto S
	}
	goto d
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+16)))
	bk = bj + 8
	bl = cV
	goto ax
ay:
	cW = Fn11774(m, c)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = cX
	goto az
aA:
	g = 0
	goto x
aC:
	g = 0
	goto x
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+16)))
	bv = bu + 8
	bw = c2
	goto aE
c:
	b8 = *(*int32)(unsafe.Add(a, _consts[80]))
	if b8 == 0 {
		goto t
	}
	j = b8
	goto P
aF:
	K = Fn11258(m, 25638224, 9029700, 4)
	a = m.M
	if K == 0 {
		goto m
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if by == 10 {
		goto aH
	}
	bA = K
	bB = by
aI:
	if bB&255 != 7 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bA)))
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD == 0 {
		goto aJ
	}
	av = bD
aK:
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	da = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aw+(da|av)<<2)))
	if bE == -1 {
		goto aL
	}
	ax = bE + aw
	bF = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bF == d {
		az = ax
		goto z
	}
	L = ax
	N = bF
aM:
	db = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if db != av {
		goto n
	}
	if N == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bG != dc {
		goto n
	}
	dd = Fn28009(m, N+16, d+16, bG)
	a = m.M
	if dd == 0 {
		az = L
		goto z
	}
n:
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bH == -1 {
		goto aN
	}
	ay = bH + aw
	bI = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if bI != d {
		L = ay
		N = bI
		goto aM
	}
	az = ay
z:
	h = az
A:
	if h == 0 {
		goto m
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bJ == 10 {
		goto aO
	}
	bL = h
	bM = bJ
aP:
	if bM&255 != 6 {
		goto aQ
	}
	bN = 0
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if df&64 != 0 {
		O = s
		aA = bN
		goto B
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dg + 1
	O = s
	aA = bN
B:
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(aA)
	*(*int32)(unsafe.Add(a, _consts[80])) = O
	bO = O
aR:
	if bO != 0 {
		goto f
	}
	P = Fn11258(m, 25638224, 9020502, 5)
	a = m.M
	if P == 0 {
		goto f
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if bP == 10 {
		goto aS
	}
	bR = P
	bS = bP
aT:
	if bS&255 != 7 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = *(*int32)(unsafe.Add(a, _consts[86]))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bU == 0 {
		goto aU
	}
	aB = bU
aV:
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aC+(dl|aB)<<2)))
	if bV == -1 {
		goto aW
	}
	aD = bV + aC
	bW = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if bW == e {
		aF = aD
		goto C
	}
	Q = aD
	R = bW
aX:
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if dm != aB {
		goto o
	}
	if R == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bX != dn {
		goto o
	}
	do = Fn28009(m, R+16, e+16, bX)
	a = m.M
	if do == 0 {
		aF = Q
		goto C
	}
o:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bY == -1 {
		goto aY
	}
	aE = bY + aC
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if bZ != e {
		Q = aE
		R = bZ
		goto aX
	}
	aF = aE
C:
	i = aF
D:
	if i == 0 {
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if b0 == 10 {
		goto aZ
	}
	b2 = i
	b3 = b0
a0:
	if b3&255 != 6 {
		goto a1
	}
	b4 = 0
	t = *(*int32)(unsafe.Add(a, uint32(b2)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dq&64 != 0 {
		S = t
		aG = b4
		goto E
	}
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dr + 1
	S = t
	aG = b4
E:
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(aG)
	*(*int32)(unsafe.Add(a, _consts[80])) = S
	b5 = S
a2:
	if b5 == 0 {
		goto c
	}
	goto aG
m:
	dh = *(*int32)(unsafe.Add(a, _consts[80]))
	bO = dh
	goto aR
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	bA = bz + 8
	bB = c7
	goto aI
aJ:
	c8 = Fn11774(m, d)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = c9
	goto aK
aL:
	h = 0
	goto A
aN:
	h = 0
	goto A
aO:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	bL = bK + 8
	bM = de
	goto aP
aQ:
	O = 0
	aA = 1
	goto B
f:
	ds = *(*int32)(unsafe.Add(a, _consts[80]))
	b5 = ds
	goto a2
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+16)))
	bR = bQ + 8
	bS = di
	goto aT
aU:
	dj = Fn11774(m, e)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = dk
	goto aV
aW:
	i = 0
	goto D
aY:
	i = 0
	goto D
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+16)))
	b2 = b1 + 8
	b3 = dp
	goto a0
a1:
	S = 0
	aG = 1
	goto E
Q:
	cb = ca
	goto R
g:
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.T0[eh].(func(*base.Module))(m)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
a3:
	aL = 0
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if ck == aL {
		W = b
		X = aL
		goto p
	}
	aM = 8789123
	x = b
	y = ck
a4:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aN == 0 {
		goto a5
	}
	if y == aN {
		goto F
	}
	d2 = Fn27873(m, y)
	a = m.M
	d3 = Fn27873(m, aN)
	a = m.M
	if d2 == d3 {
		goto F
	}
	W = x
	X = y
p:
	d4 = Fn27873(m, X)
	a = m.M
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	d6 = Fn27873(m, d5)
	a = m.M
	if d4-d6 == 0 {
		ac = 22850840
		goto g
	}
	aO = 0
	co = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if co == aO {
		Y = b
		Z = aO
		goto q
	}
	aP = 8807228
	z = b
	A = co
a6:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aQ == 0 {
		goto a7
	}
	if A == aQ {
		goto G
	}
	d7 = Fn27873(m, A)
	a = m.M
	d8 = Fn27873(m, aQ)
	a = m.M
	if d7 == d8 {
		goto G
	}
	Y = z
	Z = A
q:
	d9 = Fn27873(m, Z)
	a = m.M
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	eb = Fn27873(m, ea)
	a = m.M
	if d9-eb == 0 {
		ac = 22850848
		goto g
	}
	aR = 0
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if cs == aR {
		aa = b
		ab = aR
		goto r
	}
	aS = 8843703
	B = b
	C = cs
a8:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aT == 0 {
		goto a9
	}
	if C == aT {
		goto H
	}
	ec = Fn27873(m, C)
	a = m.M
	ed = Fn27873(m, aT)
	a = m.M
	if ec == ed {
		goto H
	}
	aa = B
	ab = C
r:
	ee = Fn27873(m, ab)
	a = m.M
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	eg = Fn27873(m, ef)
	a = m.M
	if ee-eg != 0 {
		goto b
	}
	ac = 22850856
	goto g
T:
	ce = *(*int32)(unsafe.Add(a, _consts[93]))
	dK = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if dK == 0 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, _consts[75]))
	if dL != 2 {
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if dM == 0 {
		goto ba
	}
	dS = *(*int32)(unsafe.Add(a, _consts[95]))
	if dS == 0 {
		goto bb
	}
bc:
	dU = *(*int32)(unsafe.Add(a, _consts[82]))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
bd:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	Fn6320(m, 8461816)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto U
ba:
	b = ce + 16
	aI = 0
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if cf == aI {
		U = b
		V = aI
		goto s
	}
	aJ = 8970459
	u = b
	v = cf
be:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aK == 0 {
		goto bf
	}
	if v == aK {
		goto I
	}
	dN = Fn27873(m, v)
	a = m.M
	dO = Fn27873(m, aK)
	a = m.M
	if dN == dO {
		goto I
	}
	U = u
	V = v
s:
	dP = Fn27873(m, V)
	a = m.M
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	dR = Fn27873(m, dQ)
	a = m.M
	if dP-dR != 0 {
		goto a3
	}
	ac = 22850832
	goto g
bg:
	U = ch
	V = aI
	goto s
bf:
	U = u
	V = v
	goto s
I:
	cg = 1
	ch = u + cg
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if ci != 0 {
		aJ = aJ + cg
		u = ch
		v = ci
		goto be
	}
	goto bg
bb:
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if dT&1 == 0 {
		goto bd
	}
	goto bc
V:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if dZ&64 != 0 {
		goto J
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cj
	if cj != 0 {
		goto J
	}
	Fn9443(m, w)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	goto b
bh:
	W = cm
	X = aL
	goto p
a5:
	W = x
	X = y
	goto p
F:
	cl = 1
	cm = x + cl
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cn != 0 {
		aM = aM + cl
		x = cm
		y = cn
		goto a4
	}
	goto bh
bi:
	Y = cq
	Z = aO
	goto q
a7:
	Y = z
	Z = A
	goto q
G:
	cp = 1
	cq = z + cp
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cr != 0 {
		aP = aP + cp
		z = cq
		A = cr
		goto a6
	}
	goto bi
K:
	aa = cu
	ab = aR
	goto r
a9:
	aa = B
	ab = C
	goto r
H:
	ct = 1
	cu = B + ct
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cv != 0 {
		aS = aS + ct
		B = cu
		C = cv
		goto a8
	}
	goto K
	goto K
}
func Fn7209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, aX, d, F, aa, aY, w, ab, aZ, ac, ad, ae, af, ag, a0, x int32
	var n, a1, i, a2, a3, y, a4, ah, g, z, ai, a5, a6, a7, aj, ak int32
	var j, al, am, an, a8, ao, ap, aq, a9, ba, bb, bc, bd, G, be, bf int32
	var bg, ar, bh, as, c, at, A, bi, bj, bk, k, au, av, aw, o, ax int32
	var bl, bm, bn, t, u, bo, bp, H, bq, ay, I, J, K, az, aA, aB int32
	var L, aC, N, br, bs, bt, bu, bv, bw, bx, O, by, bz, bA, aD, B int32
	var p, aE, bB, bC, h, bD, C, aF, P, bE, bF, bG, aG, aH, b, e int32
	var f, aI, aJ, Q, aK, aL, aM, D, R, aN, aO, S, aP, bH, aQ, q int32
	var r, T, E, aR, bI, bJ, bK, l, aS, aT, aU, bL, bM, bN, U, aV int32
	var V, aW, v, bO, bP, W, X, Y, Z, bQ int32
	var bR, bS, bT, bU float64
	_, _ = bf, bz
	s = 0
	aX = m.G0
	d = aX - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-4) <= 4294967292 {
		goto o
	}
	w = l0 + 48
	ab = 9
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aZ != 7 {
		goto p
	}
	if F != 1 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	p = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if p != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
d:
	m.G0 = d + 16
	return
f:
	Fn9530(m, Z, X, 0, Y, W)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
o:
	aa = 1
	Fn9529(m, aa, 3)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		W = 0
		X = s
		Y = s
		Z = aa
		goto f
	}
a:
	return
p:
	W = w
	X = 1
	Y = 6
	Z = ab
	goto f
r:
	aE = Fn11264(m, p)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE
	Fn11270(m, aE)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = 4
	P = bD + C<<(uint(aF)%32)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if bE&aF == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if bF != bG {
		goto i
	}
	aG = p & 7
	aH = 0
	if 8 <= uint32(p) {
		goto t
	}
	aK = P
	aL = aH
u:
	aM = aG
	D = aK
	R = aL
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	*(*int32)(unsafe.Add(a, uint32(D+8))) = 4
	aN = 1
	aO = aM - aN
	if aO != 0 {
		aM = aO
		D = D + 16
		R = R + aN
		goto v
	}
w:
	v = p + C
j:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	bP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bP + (v - bO)
	goto d
q:
	if F != 3 {
		x = 0
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 3 {
		x = 1
		goto g
	}
	ad = 2
	if ac != ad {
		goto x
	}
	x = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if a1 == 0 {
		goto s
	}
	i = l0 - -64
	a2 = Fn11261(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a2
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != 0 {
		goto y
	}
	if y == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	as = y
	c = bh
	at = 0
	A = s
z:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bi&4 != 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = bj
	au = bk
	av = A
	aw = c + 24
B:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax != 4 {
		goto C
	}
	if o != 4 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl == bm {
		goto c
	}
b:
	aD = as - 1
	if aD != 0 {
		as = aD
		c = aw
		at = k
		A = av
		goto z
	}
	goto d
x:
	ae = 3
	af = l0 + 80
	ag = Fn9550(m, af, ae)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ag == 2 {
		W = af
		X = ae
		Y = ad
		Z = ab
		goto f
	}
	x = base.B2i32(ag != 0)
	goto g
y:
	if y == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ah = y
	g = a4
	z = 0
	ai = s
E:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if a5&4 != 0 {
		goto F
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = a7
	ak = z
	j = a6
	al = g + 24
G:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch am {
	case 0:
		goto h
	default:
		ao = g
		ap = am
	case 10:
		goto H
	}
I:
	aq = ap & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq != a9 {
		goto h
	}
	if 4 <= uint32(aq) {
		goto J
	}
K:
	if j != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	G = 4
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = Fn11309(m, be, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
h:
	ar = ah - 1
	if ar != 0 {
		ah = ar
		g = al
		z = ak
		ai = j
		goto E
	}
	goto d
F:
	aj = z
	ak = z + 1
	j = ai
	al = g + 16
	goto G
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	ao = an + 8
	ap = a8
	goto I
J:
	ba = Fn11691(m, i, ao)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto h
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bc&64 != 0 {
		G = 6
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bd + 1
	G = 262
	goto k
A:
	k = at
	au = A
	av = A + 1
	aw = c + 16
	goto B
c:
	if k != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	O = 4
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = Fn11309(m, by, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
e:
	bu = Fn11685(m, i, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto b
	}
	goto c
N:
	bT = *(*float64)(unsafe.Add(a, uint32(i)))
	bU = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(bT, bU) != 0 {
		goto c
	}
	goto b
O:
	bS = *(*float64)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_ne(bS, base.F64_convert_i32_s(bt)) != 0 {
		goto b
	}
	goto c
P:
	if o != 6 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == u {
		goto c
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if bo <= 57 {
		goto Q
	}
R:
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if H != bq {
		goto b
	}
	ay = 16
	I = 0
	if H == I {
		N = I
		goto m
	}
	J = t + ay
	K = u + ay
	az = H
S:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aA == aB {
		goto T
	}
	N = aA - aB
m:
	if N == 0 {
		goto c
	}
	goto b
U:
	if o == 5 {
		goto N
	}
	if o != 4 {
		goto e
	}
	bR = *(*float64)(unsafe.Add(a, uint32(i)))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(bR, base.F64_convert_i32_s(bn)) != 0 {
		goto c
	}
	goto b
C:
	switch ax - 5 {
	case 0:
		goto U
	case 1:
		goto P
	default:
		goto e
	}
D:
	if o == 5 {
		goto O
	}
	goto e
V:
	br = Fn11716(m, t, u)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto c
	}
	goto b
Q:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(u)+16)))
	if bp < 58 {
		goto V
	}
	goto R
T:
	L = 1
	aC = az - L
	if aC != 0 {
		J = J + L
		K = K + L
		az = aC
		goto S
	}
	N = I
	goto m
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bw&64 != 0 {
		O = 6
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bx + 1
	O = 262
	goto l
i:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aP == 0 {
		v = C
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aQ = 0
	q = P
	r = bH
	T = C
	E = s
	aR = aP
W:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if bI&4 != 0 {
		goto X
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	l = bJ
	aS = E
	aT = bK
	aU = r + 24
Y:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bL != 0 {
		goto Z
	}
	aV = q
	V = T
aa:
	aW = aR - 1
	if aW != 0 {
		aQ = l
		q = aV
		r = aU
		T = V
		E = aS
		aR = aW
		goto W
	}
	v = V
	goto j
t:
	b = P
	e = aH
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b+120))) = f
	*(*int32)(unsafe.Add(a, uint32(b+112))) = e + 7
	*(*int32)(unsafe.Add(a, uint32(b+104))) = f
	*(*int32)(unsafe.Add(a, uint32(b+96))) = e + 6
	*(*int32)(unsafe.Add(a, uint32(b+88))) = f
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e + 5
	*(*int32)(unsafe.Add(a, uint32(b+72))) = f
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = e + f
	*(*int32)(unsafe.Add(a, uint32(b+56))) = f
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e + 3
	*(*int32)(unsafe.Add(a, uint32(b+40))) = f
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e + 1
	aI = 8
	*(*int32)(unsafe.Add(a, uint32(b+aI))) = f
	aJ = b + 128
	Q = e + aI
	if Q != p&-8 {
		b = aJ
		e = Q
		goto ab
	}
	if aG == 0 {
		goto w
	}
	aK = aJ
	aL = Q
	goto u
X:
	l = aQ
	aS = E + 1
	aT = E
	aU = r + 16
	goto Y
Z:
	if l != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	U = 4
n:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	aV = q + 16
	V = T + 1
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bM&64 != 0 {
		U = 6
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bN + 1
	U = 262
	goto n
}
func Fn7498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(W)%32)))+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = 4
	aQ = n + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = 255
	bS = int32(*(*uint8)(unsafe.Add(a, uint32((bQ<<(uint(G)%32)|int32(uint32(bR)>>(uint(G)%32)))&aR)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aS = n + W
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32((bT<<(uint(W)%32)|int32(uint32(bU)>>6))&aR)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[98]))))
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
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(aC)%32)))+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	B = 4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32((bg<<(uint(B)%32)|int32(uint32(bh)>>(uint(B)%32)))&255)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	bk = 61
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bj<<(uint(aC)%32)&252)+uint32(_consts[98]))))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>2))+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	ba = 15677
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(ba)
	K = 4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(a9<<(uint(K)%32)&240)+uint32(_consts[98]))))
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
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(aH)%32)))+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aI = 4
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	aJ = 255
	bG = int32(*(*uint8)(unsafe.Add(a, uint32((bE<<(uint(aI)%32)|int32(uint32(bF)>>(uint(aI)%32)))&aJ)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32((bH<<(uint(aH)%32)|int32(uint32(bI)>>6))&aJ)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[98]))))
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
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(ap)%32)))+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	aE = 4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aF = 255
	bu = int32(*(*uint8)(unsafe.Add(a, uint32((bs<<(uint(aE)%32)|int32(uint32(bt)>>(uint(aE)%32)))&aF)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32((bv<<(uint(ap)%32)|int32(uint32(bw)>>6))&aF)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[98]))))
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
func Fn10125(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, ag, b, d, ah, I, w, x, y, f, k, ai, aj, l, ak, g int32
	var z, n, J, al, am, K, an, L, A, N, ao, ap, O, aq, h, ar int32
	var as, at, au, B, av, P, aw, ax, ay, az, aA, aB, aC, o, aD, aE int32
	var aF, Q, aG, aH, R, aI, S, aJ, aK, T, C, U, aL, D, aM, V int32
	var aN, aO, aP, aQ, aR, p, q, aS, aT, aU, W, aV, aW, X, E, j int32
	var F, G, r, aX, aY, Y, aZ, a0, a1, a2, a3, s, t, a4, a5, a6 int32
	var Z, a7, a8, aa, a9, ba, ab, bb, bc, bd, be, bf, u, bg, bh, bi int32
	var ac, bj, bk, bl, bm, bn, bo, bp, bq, v, br, bs, bt, ad, bu, H int32
	var bv, bw, ae, bx, by, i, bz, bA, bB, bC, af, c int32
	_, _, _, _, _ = ay, aO, a0, bc, bm
	e = 0
	ag = m.G0
	b = ag - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah == 2 {
		goto k
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aW&4 != 0 {
		c = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X == 0 {
		c = e
		goto a
	}
	E = e
	j = e
	F = 8
l:
	G = l0 + E
	r = G + 56
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aX != 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(j) < uint32(aY) {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aa = a8 + F
	a9 = Fn9666(m, b, aa-8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 == -1 {
		goto n
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bk == 11 {
		goto o
	}
h:
	H = G + 48
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	ae = G + 52
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	if by&2 == 0 {
		goto g
	}
	i = Fn9465(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 778
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bA
g:
	af = j + 1
	if X != af {
		E = E + 16
		j = af
		F = F + 20
		goto l
	}
i:
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	c = -1
	goto a
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I == 0 {
		goto i
	}
	w = e
	x = e
	y = e
p:
	f = l0 + w
	k = f + 56
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ai != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+68))
	l = aj + x
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+24))))
	if ak != 64 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l+8)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z&255 == 11 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = D
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(f+52))) = aL
	if z&65280 == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
d:
	V = y + 1
	if I != V {
		w = w + 16
		x = x + 28
		y = V
		goto p
	}
	goto i
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aO = 25638376
	aP = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, _consts[99])) = l0
	aQ = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn9541(m, aQ, y+1, 8915398, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[99])) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
	q = -1
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	if aS == 0 {
		c = q
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if aU == 1 {
		c = q
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if aV == 149 {
		c = q
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = W
	*(*int32)(unsafe.Add(a, uint32(p))) = 25638744
	c = q
	goto a
r:
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	J = n & 1
	if J != 0 {
		goto s
	}
	K = n
t:
	if K != 0 {
		goto u
	}
	Fn10117(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+36))
	A = L
	N = L & 1
v:
	if N != 0 {
		goto w
	}
	O = A
x:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = O + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ar != 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if P&65280 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = 25638376
	az = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = az
	*(*int32)(unsafe.Add(a, _consts[99])) = l0
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = Fn10035(m, b, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[99])) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	if aD == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF == 1 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	if aG == 149 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = Q
	*(*int32)(unsafe.Add(a, uint32(o))) = 25638744
e:
	if aB == -1 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = T
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = U
	if C&65280 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	goto d
s:
	al = *(*int32)(unsafe.Add(a, _consts[102]))
	am = *(*int32)(unsafe.Add(a, uint32(al+n)))
	K = am
	goto t
u:
	A = n
	N = J
	goto v
b:
	return 0
w:
	ao = *(*int32)(unsafe.Add(a, _consts[102]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+A)))
	O = ap
	goto x
y:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = au
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	*(*int32)(unsafe.Add(a, uint32(f+52))) = as
	goto d
z:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aw + 1
	goto A
B:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aH == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aI - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
j:
	c = -1
	goto a
m:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a0 = 25638376
	a1 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1
	*(*int32)(unsafe.Add(a, _consts[99])) = l0
	a2 = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn9541(m, a2, j+1, 8915398, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[99])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aZ
	t = -1
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a4 == 0 {
		c = t
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a6 == 1 {
		c = t
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+24)))
	if a7 == 149 {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = Z
	*(*int32)(unsafe.Add(a, uint32(s))) = 25638744
	c = t
	goto a
n:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bc = 25638376
	bd = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	*(*int32)(unsafe.Add(a, _consts[99])) = l0
	be = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn9541(m, be, j+1, 8641346, ab)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[99])) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bb
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	if bg == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi == 1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	if bj == 149 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = 25638744
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bm = 25638376
	bn = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bn
	*(*int32)(unsafe.Add(a, _consts[99])) = l0
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = Fn10035(m, b, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[99])) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bl
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	if br == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bt == 1 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+24)))
	if bu == 149 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = ad
	*(*int32)(unsafe.Add(a, uint32(v))) = 25638744
f:
	if bp == -1 {
		goto c
	}
	goto h
	goto h
}
func Fn10587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, a9, b, H, ah, ai, aj, ak, h, r, al, ba, i, I, w int32
	var bb, J, K, s, am, L, an, N, ao, O, ap, aq, ar, P, bc, as int32
	var Q, at, au, x, bd, n, be, bf, bg, bh, bi, y, R, d, g, av int32
	var bj, S, bk, bl, aw, bm, bn, bo, bp, bq, br, bs, bt, bu, T, bv int32
	var ax, bw, bx, U, by, bz, bA, bB, ay, bC, bD, bE, bF, bG, bH, bI int32
	var t, j, az, aA, aB, bJ, aC, bK, aD, bL, o, bM, bN, bO, z, bP int32
	var aE, aF, bQ, bR, p, bS, aG, aH, aI, bT, V, aJ, bU, A, bV, bW int32
	var v, aK, bX, bY, W, X, bZ, aL, b0, b1, aM, b2, b3, B, b4, b5 int32
	var aN, aO, b6, aP, aQ, b7, b8, b9, aR, e, ca, cb, f, aS, cc, cd int32
	var Y, Z, ce, aT, aa, aU, C, D, cf, aV, cg, ch, aW, ab, aX, ac int32
	var E, ci, u, cj, ck, cl, aY, cm, aZ, cn, a0, a1, F, co, cp, a2 int32
	var ad, cq, ae, cr, k, a3, a4, a5, cs, af, a6, ct, G, cu int32
	var q, a7, ag, a8 float64
	var cv, cw, cx int64
	_ = cc
	l = m.G0
	c = l + -64
	m.G0 = c
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b = l4 + a9
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if H != 7 {
		goto w
	}
	ak = l0
x:
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = l1
y:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if al != 4 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ba
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cj&4 != 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+(cn|u)<<2)))
	if a0 != -1 {
		goto B
	}
C:
	ad = 0
D:
	if ad != 0 {
		k = ad
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ae = cq
l:
	Fn10088(m, ae)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	k = 25638056
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a3&65280 == 0 {
		G = k
		goto m
	}
	if a3&255 == 10 {
		goto E
	}
	af = k
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	ct = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ct + 1
	G = af
m:
	cx = *(*int64)(unsafe.Add(a, uint32(G)))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
c:
	m.G0 = c - -64
	return
n:
	k = 25638056
	goto h
e:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aS == 0 {
		goto G
	}
	Y = aS
H:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z+(ce|Y)<<2)))
	if aT == -1 {
		goto I
	}
	aa = aT + Z
	aU = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if aU == f {
		ac = aa
		goto o
	}
	C = aa
	D = aU
J:
	cf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cf != Y {
		goto i
	}
	if D == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aV != cg {
		goto i
	}
	ch = Fn28009(m, D+16, f+16, aV)
	a = m.M
	if ch == 0 {
		ac = C
		goto o
	}
i:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aW == -1 {
		goto K
	}
	ab = aW + Z
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if aX != f {
		C = ab
		D = aX
		goto J
	}
	ac = ab
o:
	E = ac
p:
	if E != 0 {
		k = E
		goto h
	}
	Fn10090(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto n
q:
	if R != 6 {
		goto L
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	g = l1
M:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av == 4 {
		goto N
	}
	switch av {
	case 0:
		goto O
	case 1, 2, 3, 5:
		goto P
	default:
	case 6:
		goto Q
	case 10:
		goto R
	}
	Fn10100(m, g, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
w:
	if H != 10 {
		y = l0
		R = H
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = ah + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if aj != 7 {
		y = ai
		R = aj
		goto q
	}
	ak = ai
	goto x
S:
	bf = Fn10097(m, h, r, l+-16, l4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	switch bf - 4 {
	case 0:
		goto T
	default:
		goto n
	case 2:
		goto U
	}
V:
	goto S
W:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	r = be + 8
	goto y
X:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < I {
		f = i
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I <= 47 {
		goto Y
	}
Z:
	J = i + 16
	K = l + -4
	s = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	L = base.B2i32(am == 45)
	an = J + L
	N = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if base.B2i32(N == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		n = s
		goto d
	}
	ao = w - L
	if 10 < ao {
		n = s
		goto d
	}
	if base.B2i32(ao == 10)&base.B2i32(51 <= N) != 0 {
		n = s
		goto d
	}
	O = N - 48
	*(*int32)(unsafe.Add(a, uint32(K))) = O
	if am == 45 {
		goto aa
	}
	ap = 1
ab:
	if w != ap {
		goto ac
	}
	x = O
ad:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bd == 45 {
		goto ae
	}
	if x < 0 {
		n = s
		goto d
	}
af:
	n = 1
d:
	if n != 0 {
		goto k
	}
	f = i
	goto e
z:
	switch al - 6 {
	case 0:
		goto X
	default:
		goto V
	case 4:
		goto W
	}
Y:
	if I != 45 {
		f = i
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((bb-58)&255) < 246 {
		f = i
		goto e
	}
	goto Z
aa:
	ap = 2
	goto ab
ac:
	aq = L ^ -1 + w
	ar = O
	P = an + 1
ag:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	as = (bc - 48) & 255
	if 9 < uint32(as) {
		n = s
		goto d
	}
	Q = ar*10 + as
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	at = 1
	au = aq - at
	if au != 0 {
		aq = au
		ar = Q
		P = P + at
		goto ag
	}
	x = Q
	goto ad
ae:
	if x-1 < 0 {
		n = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0 - x
	goto af
T:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bi
	goto k
U:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f = bh
	goto e
a:
	return
r:
	Fn10100(m, g, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
s:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if b4 == 0 {
		goto ah
	}
ai:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aN == 10 {
		goto aj
	}
	aP = B
	aQ = aN
ak:
	switch aQ&255 - 2 {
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
		aR = 8710982
	}
aA:
	e = aR
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn11872(m, 2, 8566410, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
aB:
	Fn10099(m, l4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	B = 25638056
	goto s
aC:
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bM + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bN == 0 {
		goto aD
	}
	z = l1
aE:
	if l2 == 1 {
		goto aF
	}
	aF = z
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	p = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, aF, 0, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if p != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto c
	}
	Fn11600(m, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
L:
	switch R {
	case 0:
		goto aB
	default:
		B = y
		goto s
	case 8:
		goto aC
	}
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = 0
	if j < aA {
		goto aI
	}
	aB = j + 1
aJ:
	if uint32(az) < uint32(aB) {
		goto aK
	}
	if j < 0 {
		goto aL
	}
	aC = j
aM:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+aC+16))))
	aD = bK<<2 + 25643280
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	j = t
	goto t
N:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	t = bI
	goto g
aO:
	bG = Fn11642(m, g, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	t = bG
	goto g
R:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	g = bE + 8
	goto M
j:
	if U&64 == 0 {
		goto aP
	}
aQ:
	Fn11872(m, 2, 8917271, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&64 != 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	Fn9443(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
P:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = bx
	goto j
O:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bs&64 == 0 {
		goto aR
	}
aS:
	Fn10101(m, l4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&64 != 0 {
		U = T
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = bv - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		U = T
		goto j
	}
	Fn9443(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
Q:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bj)
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = int32(*(*int8)(unsafe.Add(a, uint32(S)+16)))
	if 57 < bk {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aw = 0
	bm = Fn11638(m, S+16, bl, l+-16, aw, 1, aw, l+-4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 4 {
		goto r
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if bo == 1 {
		goto aT
	}
aU:
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = br
	goto t
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bp
	Fn11872(m, 2, 9284728, l+-32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto aU
aR:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bt + 1
	goto aS
aP:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
	goto aQ
u:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bD != 5 {
		goto aO
	}
	q = *(*float64)(unsafe.Add(a, uint32(g)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		t = 0
		goto g
	}
	if base.F64_lt(q, float64(-2.147483648e+09))|base.F64_gt(q, float64(2.147483647e+09)) == 0 {
		t = base.I32_trunc_sat_f64_s(q)
		goto g
	}
	a7 = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), a7)), q)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto aV
	}
	a8 = ag
aW:
	t = base.I32_trunc_sat_f64_u(a8)
	goto g
aV:
	a8 = base.F64_add(base.F64_ceil(ag), a7)
	goto aW
aI:
	aB = aA - j
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	Fn11872(m, 2, 8955556, l+-48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aD = 25643204
	goto aN
aL:
	aC = j + az
	goto aM
aD:
	Fn10101(m, l4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	z = 25638056
	goto aE
aF:
	bP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bP == 1 {
		goto aX
	}
	aE = 0
aY:
	aF = z + aE
	goto aG
aX:
	aE = 16
	goto aY
aH:
	if p != b {
		goto aZ
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bW != 10 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if aK == 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK - 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if aL&65280 == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = b0 + 1
	goto f
aZ:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aG&65280 == 0 {
		A = p
		goto v
	}
	if aG&255 == 10 {
		goto a1
	}
	V = p
a2:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bU + 1
	A = V
v:
	cv = *(*int64)(unsafe.Add(a, uint32(A)))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	goto f
a1:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = aH + 8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+17)))
	if bT == 0 {
		A = aI
		goto v
	}
	V = aI
	goto a2
a0:
	cw = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	Fn9486(m, v)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto f
ah:
	Fn10101(m, l4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ai
ay:
	aR = 8705109
	goto aA
am:
	e = 8780740
	goto b
al:
	e = 8800673
	goto b
at:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	e = 8493992
	goto b
ax:
	e = 8896023
	goto b
aw:
	e = 8891287
	goto b
aq:
	e = 8414685
	goto b
av:
	e = 8839066
	goto b
au:
	e = 8839331
	goto b
as:
	e = 8869551
	goto b
ap:
	e = 8758555
	goto b
ao:
	e = 8494133
	goto b
an:
	e = 8459864
	goto b
ar:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e = b9 + 16
	goto b
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	aP = aO + 8
	aQ = b6
	goto ak
G:
	cc = Fn11774(m, f)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = cd
	goto H
I:
	E = 0
	goto p
K:
	E = 0
	goto p
A:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ck) <= uint32(u) {
		ae = u
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aY = cl + u<<4
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if cm == 0 {
		ae = u
		goto l
	}
	k = aY
	goto h
B:
	a1 = a0
a3:
	F = a1 + aZ
	co = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if co != u {
		goto a4
	}
	cp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cp == 0 {
		ad = F
		goto D
	}
a4:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a2 != -1 {
		a1 = a2
		goto a3
	}
	goto C
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = a4 + 8
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+17)))
	if cs == 0 {
		G = a5
		goto m
	}
	af = a5
	goto F
}
func Fn10992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aR, e, aS, d, h, O, r, aT, aU, s, aV, aW, aX, g, P, aY int32
	var aZ, Q, a0, a1, t, a2, R, a3, S, a4, a5, a6, c, a7, T, U int32
	var u, v, V, a8, W, a9, X, w, Y, x, ba, Z, i, bb, bc, aa int32
	var bd, be, y, bf, ab, bg, ac, bh, bi, bj, ad, bk, ae, af, bl, bm int32
	var j, ag, bn, bo, z, A, bp, ah, B, ai, k, l, bq, aj, br, bs int32
	var ak, C, al, D, n, b, bt, am, an, ao, bu, bv, bw, ap, aq, ar int32
	var as, at, bx, by, bz, au, bA, bB, E, bC, av, bD, aw, bE, bF, bG int32
	var F, bH, bI, bJ, ax, bK, bL, G, bM, ay, bN, az, bO, bP, bQ, H int32
	var bR, bS, bT, bU, bV, bW, bX, bY, o, bZ, b0, b1, b2, b3, aA, b4 int32
	var b5, I, b6, aB, b7, aC, b8, b9, ca, cb, aD, cc, cd, J, ce, aE int32
	var cf, aF, cg, ch, ci, cj, ck, cl, cm, cn, aG, co, cp, K, cq, aH int32
	var cr, aI, cs, ct, cu, cv, cw, cx, aJ, cy, cz, L, cA, aK, cB, aL int32
	var cC, cD, cE, p, cF, cG, q, aM, aN, aO, cH, cI, cJ, cK, N, cL int32
	var aP, cM, aQ, cN, cO, f int32
	_ = bn
	aR = m.G0
	e = aR - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if O&6 != 0 {
		goto x
	}
	s = l0 + h
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch aV {
	case 0:
		goto y
	default:
		g = s
	case 10:
		goto z
	}
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if P != 6 {
		goto A
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 != 5 {
		goto o
	}
	T = c + 16
	U = 8514011
	if T == U {
		goto B
	}
	u = T
	v = U
	V = 5
C:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[103]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[103]))))
	if W == X {
		goto D
	}
	x = W - X
p:
	if x != 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + ba
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bb&64 != 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
	aa = 262
F:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bd&6 == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bf == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bg - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11804(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
e:
	f = l1 + 28
b:
	m.G0 = e + 48
	return f
x:
	if O == 2 {
		goto G
	}
	r = l0 + h
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aT != 10 {
		g = r
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	g = aU + 8
	goto c
G:
	g = l0 + h
	goto c
z:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	g = aX + 8
	goto c
y:
	Fn10105(m, h, l0)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		g = 25638056
		goto c
	}
a:
	return 0
A:
	Fn10070(m, P)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = Q
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 == Q {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if a2 == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a6
	goto b
o:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bj&1 == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if ad == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, _consts[102]))
	ae = *(*int32)(unsafe.Add(a, uint32(bk+ad)))
	if ae != 0 {
		goto H
	}
I:
	bl = Fn9568(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	j = bl
r:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		goto J
	}
	z = ag
K:
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(A+(bp|z)<<2)))
	if ah == -1 {
		goto L
	}
	B = ah + A
	ai = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ai == c {
		D = B
		goto s
	}
	k = B
	l = ai
M:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bq != z {
		goto g
	}
	if l == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj != br {
		goto g
	}
	bs = Fn28009(m, l+16, c+16, aj)
	a = m.M
	if bs == 0 {
		D = k
		goto s
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ak == -1 {
		goto N
	}
	C = ak + A
	al = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if al != c {
		k = C
		l = al
		goto M
	}
	D = C
s:
	n = D
t:
	if n != 0 {
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	Fn11878(m, 0, 9032113, e)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cx)+8)) = aJ
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cy&6 == aJ {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cz
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cA == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	cB = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cB - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn11804(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
h:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cE
	goto b
B:
	x = 0
	goto p
P:
	x = 0
	goto p
D:
	w = 1
	Y = V - w
	if Y != 0 {
		u = u + w
		v = v + w
		V = Y
		goto C
	}
	goto P
E:
	aa = 6
	goto F
q:
	j = d + 132
	goto r
H:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af != 0 {
		j = af
		goto r
	}
	goto I
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + cG
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if aM&65280 == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aN&15 != 8 {
		goto Q
	}
	aO = 0
R:
	if aO == 0 {
		goto S
	}
	Fn11809(m, q)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
v:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cJ&6 == 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cL == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	cM = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cM - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11804(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
i:
	f = l1 + 28
	goto b
J:
	bn = Fn11774(m, c)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = bo
	goto K
L:
	n = 0
	goto t
N:
	n = 0
	goto t
O:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao&an != 0 {
		goto T
	}
	if ao&4 != 0 {
		goto U
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bw = Fn11575(m, bv, am)
	a = m.M
	ap = bw
V:
	aq = ap
W:
	if aq == 0 {
		goto X
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&2 != 0 {
		goto Y
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H&2048 == 0 {
		o = F
		goto w
	}
	if H&16 != 0 {
		o = F
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bS == 2 {
		goto Z
	}
aa:
	Fn10085(m, b, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if bV == 2 {
		goto ab
	}
ac:
	bX = *(*int32)(unsafe.Add(a, _consts[8]))
	if bX != 0 {
		goto ad
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = bY
w:
	if o&268435456 == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if bZ == 0 {
		goto d
	}
	if o&4096 != 0 {
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b0 != 2 {
		goto d
	}
	b1 = Fn9570(m, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != -1 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b3)+8)) = aA
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b4&6 == aA {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if b6 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn11804(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
j:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ca
	goto b
T:
	ap = an
	goto V
U:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = base.B2i32(bu == am)
	goto W
X:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ar&4 != 0 {
		goto ae
	}
	as = 8907126
af:
	if ar&1 != 0 {
		goto ag
	}
	at = as
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bx
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	Fn11878(m, 0, 9031979, e+32)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bz)+8)) = au
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bA&6 == au {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = l0 + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if bC == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bD - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn11804(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
k:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bG
	goto b
ae:
	as = 8789122
	goto af
ag:
	at = 8970458
	goto ah
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bH
	Fn11878(m, 0, 8401122, e+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bJ)+8)) = ax
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bK&6 == ax {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bM == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bN - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn11804(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bQ
	goto b
d:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cj != 11 {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = Fn9569(m, b, c, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cn)+8)) = aG
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if co&6 == aG {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cq == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	cr = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cr - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11804(m, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
m:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cu
	goto b
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cb)+8)) = aD
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cc&6 == aD {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if ce == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cf - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11804(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
n:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ci
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H | 16
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW & -17
	goto ac
Q:
	aO = aN & 128
	goto R
S:
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cH + 1
	goto v
}
func Fn13177(m *base.Module, l0 int32, l1 float64) int32 {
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
	aO = *(*int32)(unsafe.Add(a, _consts[104]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[104]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[104]))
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
	Fn13161(m, d)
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
	aW = *(*int32)(unsafe.Add(a, _consts[104]))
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
	X = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[105])))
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
	am = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[105])))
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
	Fn13161(m, ax)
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
	Y = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[106])))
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
	W = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[105])))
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
	ab = 23300672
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
	af = 23300624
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
	ad = 23300624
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
	al = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[106])))
	if f <= al {
		goto f
	}
	E = al
	goto g
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[105])))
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
func Fn13928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2167, 8808001)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	x = 0
	Fn13998(m, l0, 80, 786691, x, x)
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
	Fn15026(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2182, 8808001)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	as = 0
	Fn13998(m, l0, 50, 159, as, as)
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
	Fn15026(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2173, 8808001)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 50, 159, y, y)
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
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2245, 8808001)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 47, 108, D, D)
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
	Fn15026(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2280, 8808001)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	I = 0
	Fn13998(m, l0, 50, 159, I, I)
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
	E = Fn13656(m, C)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if E == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13655(m, a9)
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
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2263, 8808001)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = 0
	Fn13998(m, l0, 80, 524308, af, af)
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
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2274, 8808001)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	G = 0
	Fn13998(m, l0, 47, 108, G, G)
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
	r = Fn15713(m, bG, h, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn15511(m, r, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if 0 < bJ {
		goto C
	}
D:
	Fn15026(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5565, 8790626)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	an = 0
	Fn13998(m, l0, 80, 786691, an, an)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	s = 0
	t = q
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15910(m, t, b3, 8988994, 5592)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15712(m, r)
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
	d = Fn15661(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if d != 0 {
		goto H
	}
I:
	Fn15026(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2288, 8808001)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	J = 0
	Fn13998(m, l0, 80, 296, J, J)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15665(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b = J
	goto b
J:
	bt = Fn13740(m, d, p, g)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		goto K
	}
	bz = Fn13456(m, l0, h, d, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto G
	}
	Fn15665(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	b = 0
	goto b
H:
	bn = Fn15654(m, d, h)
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
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2296, 8808001)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	K = 0
	Fn13998(m, l0, 47, 108, K, K)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15665(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	b = K
	goto b
B:
	Fn15026(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5557, 8790626)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	al = 0
	Fn13998(m, l0, 80, 786691, al, al)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ap = q
	goto E
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = Fn15905(m, bQ, 8988994, 5569)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if i == 0 {
		goto M
	}
	bV = Fn15512(m, r, i, e+12, p, g)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV <= 0 {
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = Fn13455(m, l0, i, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	s = b1
	t = i
	goto f
C:
	bL = Fn15512(m, r, 0, e+12, p, g)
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
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5571, 8790626)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	L = 0
	Fn13998(m, l0, 80, 524303, L, L)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	s = 0
	t = L
	goto f
N:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5576, 8790626)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ao = 0
	Fn13998(m, l0, 80, 786691, ao, ao)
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
	ck = Fn13695(m, l0, c, 131076)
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
	Fn15026(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2207, 8808001)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	X = 0
	Fn13998(m, l0, 47, 108, X, X)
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
	Fn15026(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2192, 8808001)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	P = 0
	Fn13998(m, l0, 47, 108, P, P)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 23323626
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23323624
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
	cr = Fn14040(m, l0, aA, U)
	a = m.M
	V = base.B2i32(cr <= 0)
	goto Y
Z:
	aG = 0
	cs = Fn14040(m, l0, aA, T)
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
	Fn15665(m, aL)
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
func Fn16122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, b, t, u, v, w, x, y, f, z, A, B, C, h, D int32
	var E, F, G, i, H, I, J, K, j, L, N, O, P, k, Q, R int32
	var S, T, l, U, V, W, X, n, Y, Z, aa, ab, o, ac, ad, ae int32
	var af, p, ag, ah, ai, aj, q, ak, al, am, an, r, ao, ap, e, aq int32
	var d, g int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	if l0 == c {
		g = c
		goto d
	}
	t = Fn16111(m, 25701632, 10215)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		g = c
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	if v == 0 {
		g = c
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[108]))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		g = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 & -32769
	y = *(*int32)(unsafe.Add(a, _consts[109]))
	f = Fn15805(m, y, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	if l1&32768 != 0 {
		e = f
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A == 0 {
		e = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, _consts[109]))
	h = Fn15805(m, C, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E == 0 {
		e = h
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int32)(unsafe.Add(a, _consts[109]))
	i = Fn15805(m, G, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		d = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if I == 0 {
		e = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	j = Fn15805(m, K, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N == 0 {
		e = j
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int32)(unsafe.Add(a, _consts[109]))
	k = Fn15805(m, P, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if k == 0 {
		d = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if R == 0 {
		e = k
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int32)(unsafe.Add(a, _consts[109]))
	l = Fn15805(m, T, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l == 0 {
		d = c
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if V == 0 {
		e = l
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, _consts[109]))
	n = Fn15805(m, X, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if n == 0 {
		d = c
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if Z == 0 {
		e = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[109]))
	o = Fn15805(m, ab, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if o == 0 {
		d = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ad == 0 {
		e = o
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[109]))
	p = Fn15805(m, af, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if p == 0 {
		d = c
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ah == 0 {
		e = p
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[109]))
	q = Fn15805(m, aj, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if q == 0 {
		d = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if al == 0 {
		e = q
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int32)(unsafe.Add(a, _consts[109]))
	r = Fn15805(m, an, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ap != 0 {
		d = c
		goto b
	}
	e = r
c:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = aq
b:
	g = d
d:
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn17797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, au, q, z, R, r, S, A, B, av, h, T, U, V, aw, c int32
	var C, ax, b, W, X, Y, i, D, e, ay, E, Z, F, s, aa, ab int32
	var G, t, ac, ad, ae, af, j, H, f, az, I, ag, J, u, ah, ai int32
	var K, v, aj, aA, aB, ak, al, am, an, ao, ap, k, L, w, aC, aD int32
	var N, aq, O, x, ar, as, P, at, y, aE, Q, aF, aG, aH, g int32
	var aI, aJ, aK, aL, aM, aN, l, n, aO, aP, aQ, aR, aS, aT, d, o int64
	var aU, aV int64
	_ = aA
	p = 0
	au = m.G0
	q = au - 16
	m.G0 = q
	if l0 == p {
		g = p
		goto a
	}
	z = 1
	if l1 == 0 {
		g = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		g = z
		goto a
	}
	r = l1
	S = p
	A = p
	B = R
g:
	av = Fn28015(m, 8532029, B)
	a = m.M
	if av != 0 {
		goto h
	}
	if A != 0 {
		goto i
	}
	h = r
	T = r
j:
	U = r + 20
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		r = U
		S = h
		A = T
		B = V
		goto g
	}
	if h == 0 {
		g = z
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	if l0 == C {
		Q = C
		goto f
	}
	if aw != 48 {
		Q = C
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + 384
	if 4294966912 <= uint32(X) {
		goto k
	}
	Y = W
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if i == 0 {
		goto m
	}
	D = l0 + 28
	e = D + i
	if uint32(i+48) <= 63 {
		goto n
	}
	E = 64 - i
	if E != 0 {
		goto o
	}
p:
	Fn17587(m, l0, D, 1)
	a = m.M
	Z = 0
	base.MemoryFill(m, D, Z, int32(68))
	F = c + E
	s = i - 16
	aa = int32(uint32(s) >> 6)
	if aa == Z {
		goto q
	}
	Fn17587(m, l0, F, aa)
	a = m.M
	ab = F + s&-64
	G = s & 63
r:
	if G == 0 {
		goto c
	}
	t = G
	ac = ab
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = t
	if t == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+28, ac, t)
c:
	l = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae + 320
	if 4294966976 <= uint32(ae) {
		goto t
	}
	af = ad
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af
	j = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if j == 0 {
		goto v
	}
	H = l0 + 28
	f = H + j
	if uint32(j+40) <= 63 {
		goto w
	}
	I = 64 - j
	if I != 0 {
		goto x
	}
y:
	Fn17587(m, l0, H, 1)
	a = m.M
	ag = 0
	base.MemoryFill(m, H, ag, int32(68))
	J = b + 32 + I
	u = j - 24
	ah = int32(uint32(u) >> 6)
	if ah == ag {
		goto z
	}
	Fn17587(m, l0, J, ah)
	a = m.M
	ai = J + u&-64
	K = u & 63
A:
	if K == 0 {
		goto d
	}
	v = K
	aj = ai
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = v
	if v == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+28, aj, v)
d:
	aA = Fn17589(m, b, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	ak = 24
	al = 0
	base.MemoryFill(m, l0+ak, al, int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 48
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1652552819184
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	aO = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 704
	d = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	am = 1
	Fn17587(m, l0, l0+28, am)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = d
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao + 160
	if 4294967136 <= uint32(ao) {
		goto C
	}
	ap = an
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ap
	k = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if k == 0 {
		goto E
	}
	L = l0 + 28
	w = L + k
	if uint32(k+20) <= 63 {
		goto F
	}
	N = 64 - k
	if N != 0 {
		goto G
	}
H:
	Fn17587(m, l0, L, 1)
	a = m.M
	aq = 0
	base.MemoryFill(m, L, aq, int32(68))
	O = N + b
	x = k - 44
	ar = int32(uint32(x) >> 6)
	if ar == aq {
		goto I
	}
	Fn17587(m, l0, O, ar)
	a = m.M
	as = O + x&-64
	P = x & 63
J:
	if P == 0 {
		goto e
	}
	at = as
	y = P
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = y
	if y == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+28, at, y)
e:
	Fn15911(m, b, 20)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	Q = 1
f:
	m.G0 = b + 80
	g = Q
a:
	m.G0 = q + 16
	return g
i:
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	Fn15027(m, 8965621, 38, 8613251)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	Fn15028(m, 57, 252, 8909657, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	g = 0
	goto a
h:
	h = S
	T = A
	goto j
k:
	Y = W + 1
	goto l
m:
	t = 48
	ac = c
	goto s
n:
	aI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aN
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ay + 48
	goto c
o:
	base.MemoryCopy(m, e, c, E)
	goto p
q:
	ab = F
	G = s
	goto r
t:
	af = ad + 1
	goto u
v:
	v = 40
	aj = b + 32
	goto B
w:
	n = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	az = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = az + 40
	goto d
x:
	base.MemoryFill(m, f, int32(54), I)
	goto y
z:
	ai = J
	K = u
	goto A
b:
	return 0
C:
	ap = an + am
	goto D
E:
	at = b
	y = 20
	goto K
F:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aC
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aV
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aD + 20
	goto e
G:
	base.MemoryCopy(m, w, b, N)
	goto H
I:
	as = O
	P = x
	goto J
}
func Fn20322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, bU, b, N, au, av, bV, O, P, bW, bX, bY, aw, bZ, Q, ax int32
	var b0, b1, b2, ay, b3, b4, b5, b6, az, aA, b7, R, S, aB, b8, b9 int32
	var ca, T, aC, aD, U, V, aE, p, aF, aG, cb, cc, cd, s, aH, ce int32
	var W, e, cf, aI, aJ, cg, C, aK, aL, aM, k, X, aN, Y, aO, aP int32
	var t, aQ, D, aR, Z, aS, aT, aa, E, aU, aV, aW, aX, aY, aZ, ch int32
	var a0, l, a1, ab, ac, F, ci, a2, q, u, ad, ae, a3, cj, g, G int32
	var a4, a5, a6, n, af, a7, ag, a8, a9, v, ba, H, bb, ah, bc, bd int32
	var ai, I, be, bf, bg, bh, bi, bj, ck, bk, i, aj, w, bl, bm, ak int32
	var bn, bo, al, cl, bp, o, bq, am, cm, br, cn, c, d, bs, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, an, cy, bt, cz, cA, cB, bu, bv int32
	var bw, bx, cC, ao, cD, cE, ap, aq, cF, cG, by, cH, cI, bz, cJ, x int32
	var cK, bA, bB, j, f, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, bC int32
	var cV, bD, y, z, bE, bF, r, bG, cW, cX, h, cY int32
	var bH, ar, J, A, bI, B, bJ, bK, K, bL, cZ, c0, c1, c2, c3, c4 int64
	var c5, bM, c6, bN, c7, c8, bO, c9, da, bP, db, bQ, bR, as, at, bS int64
	var bT int64
	_, _ = cP, cR
	L = 0
	bH = 0
	bU = m.G0
	b = bU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if N == L {
		goto o
	}
	au = 64
	if uint32(au) <= uint32(N) {
		goto p
	}
	av = N
q:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = bV
	ar = bH
	J = bH
r:
	P = int32(*(*int16)(unsafe.Add(a, uint32(O))))
	if P != -2 {
		goto s
	}
t:
	A = int64(1)<<(uint(ar)%64) | J
k:
	bI = ar + 1
	if base.I64_extend_i32_u(av) != bI {
		O = O + 2
		ar = bI
		J = A
		goto r
	}
	aw = 0
	if A == 0 {
		h = aw
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bZ != 0 {
		h = aw
		goto b
	}
	Q = 0
	ax = L
u:
	b0 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b2 = b1 & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b2)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if ay != 0 {
		goto v
	}
w:
	b5 = Fn20337(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = b5
	S = az
	aB = base.B2i32(az == 0)
x:
	if aB != 0 {
		goto y
	}
z:
	if R == 101 {
		goto A
	}
	T = R
	aC = 20
	aD = S
B:
	if aD&255 != 0 {
		h = T
		goto b
	}
	U = T
	V = aC
C:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if U != 0 {
		y = U
		z = aE
		goto g
	}
	p = aE
	aF = 0
D:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	Fn20079(m, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s < 0 {
		goto E
	}
	W = s + 5
	e = Fn19930(m, base.I64_extend_i32_u(W))
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if e != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	h = 7
b:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cY
	m.G0 = b + 96
	return h
o:
	h = L
	goto b
p:
	av = au
	goto q
s:
	if P < 0 {
		A = J
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+P*12)+10)))
	if bY&32 == 0 {
		A = J
		goto k
	}
	goto t
G:
	aA = 1
	b7 = ay - aA
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(b7)
	R = 0
	S = ax
	aB = aA
	goto x
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+8)))
	if b4 != 0 {
		goto G
	}
	goto w
a:
	return 0
y:
	if uint32(Q) < 9 {
		Q = Q + 1
		ax = S
		goto u
	}
	goto z
A:
	b8 = Fn20078(m, l0, b+44)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	T = b8
	aC = -1
	aD = ca
	goto B
H:
	h = bG
	goto b
l:
	if l4 != 0 {
		h = r
		goto b
	}
	if V < 0 {
		h = r
		goto b
	}
	if r != 0 {
		h = r
		goto b
	}
	if bF == 0 {
		h = r
		goto b
	}
	bG = Fn20078(m, l0, b+44)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cX == 0 {
		U = bG
		V = -1
		goto C
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	bF = f
	r = 0
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if y != 101 {
		goto J
	}
	bE = 0
K:
	bF = z
	r = bE
	goto l
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 93335
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	aH = 11
	Fn19918(m, aH, 9006668, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	h = aH
	goto b
d:
	cL = *(*int32)(unsafe.Add(a, _consts[110]))
	if cL != 0 {
		goto L
	}
M:
	cT = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[cT].(func(*base.Module, int32))(m, e)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if j != 0 {
		y = j
		z = f
		goto g
	}
	if f == 0 {
		y = j
		z = f
		goto g
	}
	bC = Fn20077(m, l0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if bC != 0 {
		y = bC
		z = f
		goto g
	}
	bD = aF + 1
	if V != bD {
		p = f
		aF = bD
		goto D
	}
	goto I
i:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = int64(*(*uint16)(unsafe.Add(a, uint32(ci)+8)))
	if bK == 0 {
		goto N
	}
	q = ac
	K = 0
	u = F
	ad = 20
	ae = 0
O:
	if uint32(F) <= uint32(q) {
		goto P
	}
	g = q + e
	G = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= G {
		goto Q
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	a5 = a4 & 255
	if 0 <= a4 {
		goto R
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= a6 {
		goto S
	}
	n = b + 88
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a7 = base.I32_extend8_s(af)
	if 0 <= a7 {
		goto T
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if 0 <= ag {
		goto U
	}
	a8 = ag & 255
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	v = (a9&127 | af<<14) & 2080895
	if 0 <= a9 {
		goto V
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	H = (ba&127 | a8<<14) & 2080895
	if 0 <= ba {
		goto W
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ah = bb | v<<14
	bc = base.I32_extend8_s(bb)
	if 0 <= bc {
		goto X
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	ai = bd&255 | H<<14
	I = H | v<<7
	if 0 <= bd {
		goto Y
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	bf = be&255 | ah<<14
	if 0 <= be {
		goto Z
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	bi = bh&255 | ai<<14
	bj = bf & 2080895
	if 0 <= bh {
		goto aa
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bk = 15
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bi<<8&532709120|(ck|bj<<(uint(bk)%32))) | base.I64_extend_i32_u(int32(uint32(bc)>>3)&bk|I<<4)<<32
	i = 9
e:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 4294967296 <= uint64(bL) {
		goto ab
	}
	aj = i
	w = base.I32_wrap_i64(bL)
m:
	bl = q + aj
	if uint32(w) < 128 {
		bo = bl
		al = w
		goto n
	}
	bm = bl
	ak = w
ac:
	bn = 1
	bp = bm
	o = ak
	bq = bn
	am = int32(uint32(ak-12) >> (uint(bn) % 32))
ad:
	cm = base.B2i32(uint32(am+u) <= uint32(s))
	if cm == 0 {
		goto ae
	}
	c = e + u
	d = b + 48
	switch o {
	case 0, 11:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6, 7:
		goto al
	case 8, 9:
		goto am
	case 10:
		goto an
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = int32(uint32(o-12) >> (uint(ao) % 32))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(o&ao<<(uint(ao)%32))+uint32(_consts[112]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cD)
c:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = cE + ae
	if 63 < uint64(K) {
		goto h
	}
	if int64(uint64(A)>>(uint(K)%64))&1 == 0 {
		goto h
	}
	aq = 0
	if l4 == aq {
		x = aq
		goto j
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	if cF&8 == 0 {
		goto h
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if cG&8 == 0 {
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(ap)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint64(at) < uint64(as) {
		goto ao
	}
	bS = at - as
ap:
	if uint64(bS) < 3 {
		x = aq
		goto j
	}
h:
	by = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+ad)))
	bz = Fn20314(m, b+48, ap, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if bz != 0 {
		j = by
		f = bz
		goto d
	}
	x = by
j:
	if bq != 0 {
		goto aq
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[113]))))
	bA = cK
ar:
	bB = 0
	bT = K + 1
	if uint64(bK) <= uint64(bT) {
		j = x
		f = bB
		goto d
	}
	if uint32(am+u) <= uint32(s) {
		q = bp
		K = bT
		u = bA + u
		ad = ad + 4
		ae = ae + 40
		goto O
	}
	j = x
	f = bB
	goto d
F:
	if W != 0 {
		goto as
	}
at:
	aI = 0
	aJ = Fn20137(m, l0, aI, s, e, aI)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aJ != 0 {
		j = aJ
		f = p
		goto d
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= C {
		goto au
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aL = aK & 255
	if 0 <= aK {
		goto av
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= aM {
		goto aw
	}
	k = b + 88
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aN = base.I32_extend8_s(X)
	if 0 <= aN {
		goto ax
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 0 <= Y {
		goto ay
	}
	aO = Y & 255
	aP = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	t = (aP&127 | X<<14) & 2080895
	if 0 <= aP {
		goto az
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	D = (aQ&127 | aO<<14) & 2080895
	if 0 <= aQ {
		goto aA
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	Z = aR | t<<14
	aS = base.I32_extend8_s(aR)
	if 0 <= aS {
		goto aB
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	aa = aT&255 | D<<14
	E = D | t<<7
	if 0 <= aT {
		goto aC
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	aV = aU&255 | Z<<14
	if 0 <= aU {
		goto aD
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	aY = aX&255 | aa<<14
	aZ = aV & 2080895
	if 0 <= aX {
		goto aE
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	a0 = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aY<<8&532709120|(ch|aZ<<(uint(a0)%32))) | base.I64_extend_i32_u(int32(uint32(aS)>>3)&a0|E<<4)<<32
	l = 9
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 4294967296 <= uint64(bJ) {
		goto aF
	}
	a1 = l
	ab = base.I32_wrap_i64(bJ)
aG:
	if uint32(ab) <= 98307 {
		ac = a1
		F = ab
		goto i
	}
	j = 11
	f = p
	goto d
as:
	base.MemoryFill(m, e, int32(0), W)
	goto at
au:
	ac = 1
	F = C
	goto i
av:
	ac = 2
	F = C&127<<7 | aL
	goto i
aF:
	j = 11
	f = p
	goto d
aw:
	a1 = 3
	ab = aL<<7&16256 | C&127<<14 | aM
	goto aG
ax:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(X)
	l = 1
	goto f
ay:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(Y)&255 | base.I64_extend_i32_u(aN)&127<<7
	l = 2
	goto f
az:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(t | aO<<7&16256)
	l = 3
	goto f
aA:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(D | t<<7)
	l = 4
	goto f
aB:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(Z|D<<7) | base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
	l = 5
	goto f
aC:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aa|Z<<7&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	l = 6
	goto f
aD:
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aV&-266354561|aa<<(uint(aW)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(E)>>11))<<32
	l = aW
	goto f
aE:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aY&-266354561|aZ<<7) | base.I64_extend_i32_u(int32(uint32(E)>>4))<<32
	l = 8
	goto f
N:
	a2 = 0
	j = a2
	f = a2
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 93366
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	a3 = 11
	Fn19918(m, a3, 9006668, b+32)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	j = a3
	f = 0
	goto d
n:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[113]))))
	bp = bo
	o = al
	bq = 0
	am = cl
	goto ad
Q:
	bo = q + 1
	al = G
	goto n
ab:
	bm = q + i
	ak = -1
	goto ac
R:
	aj = 2
	w = G&127<<7 | a5
	goto m
S:
	aj = 3
	w = a5<<7&16256 | G&127<<14 | a6
	goto m
T:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(af)
	i = 1
	goto e
U:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(ag)&255 | base.I64_extend_i32_u(a7)&127<<7
	i = 2
	goto e
V:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(v | a8<<7&16256)
	i = 3
	goto e
W:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(H | v<<7)
	i = 4
	goto e
X:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(ah|H<<7) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
	i = 5
	goto e
Y:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(ai|ah<<7&266354560) | base.I64_extend_i32_u(int32(uint32(I)>>18))<<32
	i = 6
	goto e
Z:
	bg = 7
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bf&-266354561|ai<<(uint(bg)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(I)>>11))<<32
	i = bg
	goto e
aa:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bi&-266354561|bj<<7) | base.I64_extend_i32_u(int32(uint32(I)>>4))<<32
	i = 8
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93372
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	br = 11
	Fn19918(m, br, 9006668, b+16)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	x = br
	goto j
am:
	cC = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(o - 8)
	goto c
al:
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bM = 16
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bN = 24
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	bO = c7<<(uint(bM)%64) | c8<<(uint(bN)%64)
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	da = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bP = 8
	db = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bQ = c4 | (c5<<(uint(bM)%64) | c6<<(uint(bN)%64) | (bO|(c9|da<<(uint(bP)%64)))<<32) | db<<(uint(bP)%64)
	if o != 6 {
		goto aH
	}
	bx = 4
aI:
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(d))) = bQ
	goto c
ak:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cB = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cB)
	*(*int64)(unsafe.Add(a, uint32(d))) = c0 | (c2<<16 | c3<<24 | c1<<8) | base.I64_extend_i32_u(cz|cA<<8)<<32
	goto c
aj:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cy)
	bt = 8
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(int32(uint32((an^base.I32_rotr(an, int32(16)))&-16711936)>>(uint(bt)%32)) ^ base.I32_rotr(an, bt))
	goto c
ai:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	cx = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cx)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(cu | (cv<<8 | cw<<16))
	goto c
ah:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cs = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ct = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ct)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(cr | cs<<8)
	goto c
ag:
	cZ = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	cq = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cq)
	*(*int64)(unsafe.Add(a, uint32(d))) = cZ
	goto c
af:
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cp)
	goto c
an:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bs
	co = 1025
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	goto c
aH:
	bu = 8
	if bQ&4503599627370495 != 0 {
		goto aJ
	}
	bv = bu
aK:
	bR = 2146435072
	if bO&bR != bR {
		goto aL
	}
	bw = bv
aM:
	bx = bw
	goto aI
aJ:
	bv = 1
	goto aK
aL:
	bw = bu
	goto aM
ao:
	bS = as - at
	goto ap
aq:
	bA = int32(uint32(o-12) >> 1)
	goto ar
L:
	cM = *(*int32)(unsafe.Add(a, _consts[114]))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = 25704416
	cQ = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = cQ - cN
	cR = 25704452
	cS = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = cS - 1
	goto M
J:
	bE = y
	goto K
}
func Fn20493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, L, aD, d, b, e, aE, N, O, aF, aG, P, aH, aI, B, aJ int32
	var aK, C, aL, j, Q, aM, R, D, S, T, aN, U, g, E, F, aO int32
	var aP, aQ, aR, c, V, aS, k, f, aT, aU, W, aV, aW, X, G, aX int32
	var l, n, o, Y, Z, aY, aa, ab, ac, aZ, a0, ad, p, H, a1, q int32
	var a2, r, I, ae, af, a3, ag, s, a4, ah, ai, a5, a6, aj, a7, a8 int32
	var ak, a9, al, t, u, ba, v, w, bb, am, x, bc, an, ao, bd, ap int32
	var be, bf, bg, bh, y, bi, bj, bk, bl, bm, aq, bn, ar, bo, as, at int32
	var h, bp, au, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, z, J, A, av, aw, ax, bI, ay int32
	var az, aA, aB, aC, i int64
	_, _ = bB, bD
	K = l4
	L = 0
	aD = m.G0
	d = aD - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if e == L {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if aE == 1 {
		goto b
	}
	if l1 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 == 0 {
		C = B
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aJ == B {
		j = B
		goto h
	}
	Fn19984(m, l0, 8838371, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
o:
	Fn20133(m, b, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	z = l3
	J = b
	A = d
i:
	if z == 0 {
		ay = A
		goto p
	}
	av = z
	aw = J
	ax = A
q:
	Fn20133(m, aw, av)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ay = ax
p:
	m.G0 = ay + 32
	return
b:
	if l1 == 0 {
		z = l3
		J = b
		A = d
		goto i
	}
	goto o
d:
	if b != 0 {
		goto r
	}
	aQ = Fn19930(m, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = aQ
s:
	if c == 0 {
		goto b
	}
	V = base.I32_wrap_i64(i)
	if V != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aS = *(*int32)(unsafe.Add(a, uint32(e)+48))
	k = c + 36
	f = k + g<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(aT) {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if W != 0 {
		goto x
	}
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aW))) = uint8(X)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(G)+uint32(_consts[117]))))
	if aX < X {
		goto z
	}
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	if l1 != 0 {
		goto B
	}
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 - 1
j:
	if base.B2i32(0 < g)&F != 0 {
		goto C
	}
D:
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(K)
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(be)
	bf = int32(uint32(K) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = Fn20167(m, bg+56, bh, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if c == y {
		goto E
	}
	if y != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	goto b
h:
	Q = l2 + 4
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = base.I64_extend_i32_u(aM + j<<3 + 37)
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if R <= 0 {
		g = j
		E = Q
		i = az
		F = 1
		goto d
	}
	D = l3 + 12
	S = R
	aA = az
H:
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T != 0 {
		goto I
	}
	aB = 1
J:
	aC = aA + aB
	U = S - 1
	if U != 0 {
		D = D + 16
		S = U
		aA = aC
		goto H
	}
	g = j
	E = Q
	i = aC
	F = 1
	goto d
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = C
	E = l2 + 4
	i = base.I64_extend_i32_u(aL + C<<3 + 37)
	F = 0
	goto d
n:
	N = 1
	O = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if O <= 0 {
		z = l3
		J = b
		A = d
		goto i
	}
	if l3 == 0 {
		C = N
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF == 1 {
		j = N
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = 12
	aH = *(*int32)(unsafe.Add(a, uint32(aG+O*P-P)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	Fn19984(m, l0, 9031448, d+16)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		av = l3
		aw = b
		ax = d
		goto q
	}
a:
	return
I:
	aN = Fn28022(m, T)
	a = m.M
	aB = base.I64_extend_i32_u(aN&1073741823 + 1)
	goto J
r:
	aO = Fn19943(m, b, i)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = aO
	goto s
t:
	base.MemoryFill(m, c, int32(0), V)
	goto u
v:
	Fn20506(m, l0, f, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto w
x:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, f, aV, W)
	goto y
z:
	if G == 91 {
		goto K
	}
	l = G
L:
	n = 1
	o = f
M:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n+f))))
	if l == Y {
		goto N
	}
	aa = n
	ab = Y
O:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ab)
	ac = 1
	n = aa + ac
	o = o + ac
	goto M
K:
	l = 93
	goto L
P:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aZ)
	goto A
N:
	Z = n + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f+Z))))
	if aY != l {
		goto P
	}
	aa = Z
	ab = l
	goto O
k:
	bx = *(*int32)(unsafe.Add(a, _consts[110]))
	if bx != 0 {
		goto Q
	}
R:
	bF = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[bF].(func(*base.Module, int32))(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
c:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(bq) <= uint32(c) {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(br) <= uint32(c) {
		goto S
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(bt) {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	Fn19984(m, l0, 8649885, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	goto c
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = a8
	goto m
B:
	if g <= 0 {
		goto j
	}
	ad = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	p = L
U:
	if ad <= 0 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+p<<4)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = 0
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+q*12)))
	r = 0
W:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r+a2))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H+r))))
	if I == ae {
		goto X
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[118]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[118]))))
	if a5 != a6 {
		goto Y
	}
Z:
	r = r + 1
	goto W
aa:
	ak = H
	goto m
Y:
	aj = q + 1
	if aj != ad {
		q = aj
		goto V
	}
	goto aa
X:
	if I != 0 {
		goto Z
	}
	af = k + p<<3
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(a3) < 2 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if ag == 0 {
		goto e
	}
	s = ag
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if H == a4 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ah != 0 {
		s = ah
		goto ab
	}
e:
	ai = p + 1
	if ai != g {
		p = ai
		goto U
	}
	goto j
ac:
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	goto e
C:
	al = f + a0
	t = 0
ad:
	u = *(*int32)(unsafe.Add(a, uint32(l3+t<<4)+12))
	if u != 0 {
		goto ae
	}
	v = 0
af:
	w = al + 1
	*(*int32)(unsafe.Add(a, uint32(k+t<<3)+4)) = w
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(bb) < 2 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if am == 0 {
		goto f
	}
	x = am
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if u == bc {
		goto ah
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if an != 0 {
		x = an
		goto ag
	}
f:
	if v != 0 {
		goto ai
	}
aj:
	ao = v + w
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bd)
	ap = t + 1
	if ap != g {
		al = ao
		t = ap
		goto ad
	}
	goto D
ae:
	ba = Fn28022(m, u)
	a = m.M
	v = ba & 1073741823
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	goto f
ai:
	base.MemoryCopy(m, w, u, v)
	goto aj
E:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if bj != 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if bk != 0 {
		goto c
	}
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < bm {
		goto ak
	}
al:
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(aq)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bn + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ar == aq {
		goto c
	}
	Fn19984(m, ar, 8397351, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 7
	at = *(*int32)(unsafe.Add(a, uint32(as)+168))
	if at == 0 {
		goto c
	}
	h = at
am:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	bp = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = bp + 1
	au = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if au != 0 {
		h = au
		goto am
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto al
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c
	goto G
l:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if bv == 0 {
		goto k
	}
	Fn19923(m, b, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
S:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto b
Q:
	by = *(*int32)(unsafe.Add(a, _consts[114]))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 25704416
	bC = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bC - bz
	bD = 25704452
	bE = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = bE - 1
	goto R
}
func Fn20528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, b, N, q, O, P, r, Q, R, s, e, h, S, c, T int32
	var t, U, u, V, W, i, v, j, d, w, X, Y, Z, aa, ab, x int32
	var k, y, l, z, ac, ad, ae, A, B, C, n, D, af, E, F, o int32
	var G, ag, ah, ai, H, I, aj, p, ak, al, am, J, g, f, an int32
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto j
	}
	b = l1
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q != 0 {
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if P&129 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto f
	}
	Q = Fn20528(m, l0, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto f
	}
	f = 2
c:
	an = m.G0
	m.G0 = an + 32
	return f
j:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = g
	goto c
b:
	g = 0
	goto d
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&4096 != 0 {
		goto n
	}
	if e == 0 {
		p = h
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F <= 0 {
		p = h
		goto g
	}
	o = e + 8
	G = F + 1
o:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = Fn20726(m, l0, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto p
	}
	H = 1
	I = G - H
	if H < I {
		o = o + 16
		G = I
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = aj
g:
	if p&16777216 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = Fn20728(m, l0, ak, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	f = 2
	goto c
a:
	return 0
l:
	f = q & 2
	goto c
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 0 {
		b = s
		goto k
	}
	goto m
q:
	J = 2
	if t&J != 0 {
		g = J
		goto d
	}
	goto b
n:
	if e == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 0 {
		goto b
	}
	c = e
r:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t != 0 {
		goto q
	}
	u = 2
	V = Fn20727(m, l0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		g = u
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v <= 0 {
		goto h
	}
	j = v
	d = i + 8
s:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	if w&4 != 0 {
		goto t
	}
	x = w
u:
	if x&8 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y <= 0 {
		goto e
	}
	l = k + 8
	z = y + 1
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = Fn20726(m, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		n = 2
		goto i
	}
	A = 1
	B = z - A
	if A < B {
		l = l + 16
		z = B
		goto v
	}
e:
	C = 1
	if C < j {
		j = j - C
		d = d + 48
		goto s
	}
h:
	n = 0
i:
	if n != 0 {
		g = u
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D != 0 {
		goto w
	}
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if E != 0 {
		c = E
		goto r
	}
	goto b
t:
	X = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = Fn20571(m, l0, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		n = 2
		goto i
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	x = ab
	goto u
w:
	m.T0[D].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto x
p:
	f = 2
	goto c
}
func Fn20571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, b, t, f, u, v, w, e, g, c, h, i, j, x int32
	var y, z, A, B, k, C, D, E, l, n, o, F, p, d, G int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	if l1 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto c
	}
	b = l1
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	v = Fn20727(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g <= 0 {
		goto d
	}
	c = e + 52
	h = g + 1
k:
	i = c - 31
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if j&4 != 0 {
		goto l
	}
	k = j
m:
	if k&8 == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c-12)))
	D = Fn20588(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	d = 2
b:
	G = m.G0
	m.G0 = G + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 0
	goto b
a:
	return 0
i:
	d = f & 2
	goto b
j:
	d = 2
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto n
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p != 0 {
		b = p
		goto h
	}
	goto c
e:
	l = 1
	n = h - l
	if l < n {
		c = c + 48
		h = n
		goto k
	}
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = Fn20571(m, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		B = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
		k = B
		goto m
	}
	d = 2
	goto b
n:
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, h, i, f, g int32
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c <= 0 {
		goto a
	}
	a = l1 + 8
	d = c + 1
c:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if e == 0 {
		goto b
	}
	h = Fn20528(m, l0, e)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	if h == 0 {
		goto b
	}
	return 2
a:
	return 0
b:
	f = 1
	g = d - f
	if f < g {
		a = a + 16
		d = g
		goto c
	}
	goto a
d:
	return 0
}
func Fn20726(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	if l1 == 0 {
		return 0
	}
	a = Fn20528(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn20727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, e, j, x, y, z, k, l, n, A, B, f, o, g, p int32
	var C, D, E, q, r, s, F, G, t, H, I, J, u, K, L, c int32
	var v, h, w, N, O, P, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i <= 0 {
		goto d
	}
	e = d + 8
	j = i + 1
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Fn20726(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto i
	}
	k = 1
	l = j - k
	if k < l {
		e = e + 16
		j = l
		goto h
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if n == 0 {
		goto e
	}
	A = Fn20528(m, l0, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	return 2
a:
	return 0
i:
	return 2
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o <= 0 {
		goto f
	}
	g = f + 8
	p = o + 1
j:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = Fn20726(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto k
	}
	q = 1
	r = p - q
	if q < r {
		g = g + 16
		p = r
		goto j
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto g
	}
	F = Fn20528(m, l0, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	return 2
k:
	return 2
g:
	t = 2
	H = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	I = Fn20588(m, l0, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		b = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if u != 0 {
		goto l
	}
m:
	c = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if v == c {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 14109 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto n
	}
	if h != 14137 {
		b = c
		goto b
	}
c:
	O = Fn20728(m, l0, v, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = O
b:
	return b
l:
	K = Fn20528(m, l0, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		b = t
		goto b
	}
	goto m
n:
	if h == 14137 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+220)))
	if 1 < uint32(N) {
		goto c
	}
	b = c
	goto b
}
func Fn20728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, g, d, h, v, w, x, i, j, e, k, f, l, y, z int32
	var A, n, o, p, B, C, q, D, E, r, s, F, t, u int32
	if l1 == 0 {
		goto b
	}
	b = l1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g <= 0 {
		goto c
	}
	d = c + 8
	h = g + 1
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Fn20726(m, l0, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	i = 1
	j = h - i
	if i < j {
		d = d + 16
		h = j
		goto g
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k <= 0 {
		goto d
	}
	f = e + 8
	l = k + 1
i:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = Fn20726(m, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	n = 1
	o = l - n
	if n < o {
		f = f + 16
		l = o
		goto i
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p == 0 {
		goto e
	}
	B = Fn20528(m, l0, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	return 2
b:
	return 0
a:
	return 0
h:
	return 2
j:
	return 2
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 0 {
		goto k
	}
	D = Fn20528(m, l0, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		return 2
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != 0 {
		goto l
	}
	if l2 != 0 {
		goto b
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u != 0 {
		b = u
		goto f
	}
	goto b
l:
	s = Fn20528(m, l0, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s|l2 == 0 {
		goto m
	}
	if s != 0 {
		goto n
	}
	t = 0
o:
	return t
n:
	t = 2
	goto o
}
func Fn20841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	c = Fn19943(m, aV, 53)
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
	b = Fn19943(m, u, 53)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if b != 0 {
		goto t
	}
u:
	a2 = Fn20487(m, l0, 53, c, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	v = a2
b:
	bq = Fn20522(m, l0, A, v)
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
	bs = Fn20556(m, h+12, o)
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
	al = Fn20606(m, l0, l1, o, w, w, w, w, w)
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
	Fn20617(m, al)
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
	av = Fn20115(m, l0)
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
	ay = Fn20127(m, e, 60, Q, R, R)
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
	aE = Fn20845(m, l0, l2, l6, base.I32_extend16_s(U))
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
	f = Fn19943(m, u, base.I64_extend_i32_u(l+53))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if f != 0 {
		goto J
	}
K:
	aO = Fn20487(m, l0, 54, aE, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	X = Fn20522(m, l0, S, aO)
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
	aJ = Fn28022(m, D)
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
	d = Fn19943(m, bh, 52)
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
	Fn19924(m, bo, i)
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
	a5 = Fn20845(m, l0, l2, l6, ad)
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
	g = Fn19943(m, u, base.I64_extend_i32_u(n+53))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if g != 0 {
		goto Q
	}
R:
	bd = Fn20487(m, l0, 45, a5, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	af = Fn20522(m, l0, ab, bd)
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
	a8 = Fn28022(m, H)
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
	Fn19984(m, l0, 9244169, h)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	v = d
	goto b
v:
	bx = Fn20127(m, e, 160, am, l7, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto w
x:
	Fn19924(m, u, o)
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
	ap = 25704920
	goto B
}
func Fn21019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, aA, aB, aC, aD, aE, K, b, aF, L, w, N, O, aG, P, o int32
	var Q, x, aH, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ, S, c, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, T, e, a0, a1, a2, a3, y, U int32
	var V, a4, W, X, a5, Y, a6, a7, a8, a9, Z, ba, aa, bb, ab, bc int32
	var bd, p, g, be, ac, bf, bg, bh, bi, ad, z, q, r, h, ae, af int32
	var A, ag, s, ah, ai, i, aj, ak, al, B, f, am, an, j, bj, ao int32
	var bk, k, bl, t, bm, bn, ap, bo, bp, bq, br, C, bs, D, bt, bu int32
	var bv, bw, bx, by, bz, E, bA, l, aq, bB, ar, bC, n, as, at, au int32
	var bD, bE, bF, d, bG, bH, av, bI, bJ, aw, bK, bL, bM, bN, u, F int32
	var ax, G, bO int32
	var ay, bP, H, I, bQ, az, J int64
	_, _, _ = bn, bq, by
	v = 0
	aA = m.G0
	m.G0 = aA - 32
	aB = m.G0
	if aB < v {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aE = base.I32_rem_u_s(l1, aD)
	K = *(*int32)(unsafe.Add(a, uint32(aC+aE<<2)))
	if K != 0 {
		goto r
	}
s:
	if l2 != 0 {
		goto t
	}
	G = 0
h:
	bO = m.G0
	m.G0 = bO + 32
	return G
q:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	G = ax
	goto h
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 1 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = P - Q
	aH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(aH) <= uint32(x) {
		u = v
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aI) <= uint32(x) {
		u = v
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[119]))
	if aJ == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, _consts[120]))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK < aL+aM {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[121]))
	R = aN
u:
	if R == 0 {
		goto d
	}
	if uint32(x) <= uint32(Q) {
		goto d
	}
	F = 0
k:
	ax = F
	goto i
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == 0 {
		ax = b
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+44))
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = aG - 1
	G = b
	goto h
r:
	b = K
w:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF == l1 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L != 0 {
		b = L
		goto w
	}
	goto s
b:
	F = u
	goto k
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(aP) <= uint32(P) {
		goto x
	}
y:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+48))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if aR != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aT+1) < uint32(aS) {
		goto z
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	a3 = base.I32_rem_u_s(a1, a2)
	y = a0 + a3<<2
B:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	V = U + 16
	if U != c {
		y = V
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = X
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a5 - Y
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a6 - Y
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a7 == a8 {
		goto C
	}
	Fn21021(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Z != 0 {
		j = Z
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ba != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[122]))
	if aa == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bb) < 3 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[123]))
	if ab != 0 {
		goto D
	}
	p = aa
E:
	if 0 < p {
		goto F
	}
	bP = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	H = bP
	I = 0 - base.I64_extend_i32_s(p)<<10
G:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	az = H * bQ
	if I < az {
		goto H
	}
	J = az
I:
	if J < H {
		goto l
	}
	g = Fn19930(m, J)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	ac = *(*int32)(unsafe.Add(a, _consts[124]))
	if ac != 0 {
		goto J
	}
K:
	if g == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, _consts[114]))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = base.I32_div_s(bh, q)
	if r&1 == 0 {
		goto L
	}
	h = g + z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 32
	af = g + q
	A = h
	ag = r - ae
M:
	if r == 1 {
		j = A
		goto f
	}
	s = af
	ah = A
	ai = ag
N:
	i = s + z
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	aj = 32
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + aj
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(i+28))) = ak
	al = 1
	*(*int32)(unsafe.Add(a, uint32(i+12))) = al
	*(*int32)(unsafe.Add(a, uint32(i+16))) = ah
	B = s + q
	f = B + z
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + aj
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	am = ai - 2
	if am != 0 {
		s = B + q
		ah = f
		ai = am
		goto N
	}
	j = f
f:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	at = j
O:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bD + 1
	d = at
P:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bH = base.I32_rem_u_s(l1, bG)
	av = bH << 2
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(av+bI)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bL + 1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(bM+av))) = d
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l1) <= uint32(bN) {
		u = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	u = d
	goto b
j:
	aO = *(*int32)(unsafe.Add(a, _consts[125]))
	R = aO
	goto u
x:
	Fn21015(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		goto y
	}
a:
	return 0
C:
	bE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bE + (S - bF)
	d = c
	goto P
z:
	aU = *(*int32)(unsafe.Add(a, _consts[119]))
	if aU == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, _consts[120]))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aV < aW+aX {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, _consts[121]))
	T = aY
Q:
	if T == 0 {
		goto e
	}
	goto A
m:
	aZ = *(*int32)(unsafe.Add(a, _consts[125]))
	T = aZ
	goto Q
c:
	if l2 != 1 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, _consts[123]))
	if ao == 0 {
		goto n
	}
	m.T0[ao].(func(*base.Module))(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, _consts[120]))
	if bl < k {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	if t == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[126])) = bm
	bn = 25704876
	ap = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = ap - 1
	bo = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[121])) = base.B2i32(ap <= bo)
	bp = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(bp) < uint32(k) {
		goto R
	}
S:
	bq = 25704420
	br = *(*int32)(unsafe.Add(a, _consts[130]))
	C = br + 1
	*(*int32)(unsafe.Add(a, _consts[130])) = C
	bs = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(C) <= uint32(bs) {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = C
	l = t
g:
	if l2 != 1 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, _consts[124]))
	if aq == 0 {
		goto p
	}
	m.T0[aq].(func(*base.Module))(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
p:
	ar = 0
	if l == ar {
		F = ar
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l + bC
	as = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 32
	at = n
	goto O
D:
	m.T0[ab].(func(*base.Module))(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[122]))
	p = bd
	goto E
F:
	ay = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	H = ay
	I = ay * base.I64_extend_i32_u(p)
	goto G
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if an == 0 {
		goto c
	}
	j = an
	goto f
H:
	J = I
	goto I
J:
	m.T0[ac].(func(*base.Module))(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto K
L:
	af = g
	A = ad
	ag = r
	goto M
o:
	D = Fn19930(m, base.I64_extend_i32_s(k))
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if D == 0 {
		l = 0
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, _consts[114]))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(bx) < uint32(k) {
		goto U
	}
V:
	by = 25704424
	bz = *(*int32)(unsafe.Add(a, _consts[132]))
	E = bz + bv
	*(*int32)(unsafe.Add(a, _consts[132])) = E
	bA = *(*int32)(unsafe.Add(a, _consts[133]))
	if uint32(bA) < uint32(E) {
		goto W
	}
X:
	l = D
	goto g
R:
	*(*int32)(unsafe.Add(a, _consts[129])) = k
	goto S
T:
	l = t
	goto g
U:
	*(*int32)(unsafe.Add(a, _consts[129])) = k
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[133])) = E
	goto X
}
func Fn21745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aN, b, L, aO, aP, aQ, e, aR, aS, aT, aU, N, aV, aW, aX, O int32
	var q, P, aY, aZ, a0, a1, a2, x, Q, a3, a4, R, a5, y, S, T int32
	var U, a6, V, a7, W, a8, X, a9, z, ba, bb, bc, f, bd, Y, be int32
	var bf, bg, bh, bi, bj, bk, bl, Z, bm, bn, bo, bp, bq, br, aa, bs int32
	var ab, k, bt, ac, ad, bu, bv, bw, bx, by, bz, ae, bA, af, bB, r int32
	var n, bC, o, s, ag, A, B, ah, ai, aj, C, ak, D, E, al, bD int32
	var bE, bF, am, an, bG, bH, F, G, ao, ap, aq, ar, t, bI, bJ, as int32
	var l, bK, bL, bM, bN, bO, bP, at, bQ, bR, H, d, au, bS, bT, u int32
	var v, av, I, J, aw, bU, bV, bW, ax, ay, az, aA, bX, K, bY, bZ int32
	var b0, aB, b1, b2, b3, aC, b4, b5, b6, b7, b8, b9, ca, cb, aD, cc int32
	var aE, cd, aF, ce, cf, cg, ch, ci, cj, ck, cl, aG, cm, aH, cn, co int32
	var g, cp, aI, w, aJ, aK, c, cq, p, aL, cr, h, cs, ct, cu, cv int32
	var cw, cx, aM, cy, cz, i int32
	var j int64
	_, _ = a1, bb
	aN = m.G0
	b = aN - 176
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if L&1 != 0 {
		goto u
	}
v:
	aQ = L & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aQ)
	e = Fn27962(m, l4, 8623239)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aS != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	N = 3
	if e == 0 {
		f = N
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aV < 0 {
		goto y
	}
	aX = Fn27949(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if aX == 0 {
		q = O
		goto i
	}
	Fn27950(m, e)
	a = m.M
	q = O
i:
	if q < 0 {
		goto z
	}
	P = q
A:
	aY = Fn12044(m, P, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0&61440 != 16384 {
		goto j
	}
	a1 = Fn27952(m, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	f = N
h:
	if l0 == 0 {
		i = f
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bd&8 == 0 {
		i = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if Y != 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, _consts[134]))
	if bg <= 0 {
		i = f
		goto c
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	Fn21522(m, l0, 9266114, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = f
c:
	m.G0 = b + 176
	return i
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn21625(m, l5)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = b + 44
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	if l3 != 0 {
		goto D
	}
	ad = 0
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[bv].(func(*base.Module, int32))(m, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	by = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[by].(func(*base.Module, int32))(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if bA != 0 {
		goto l
	}
F:
	af = Fn21746(m, b+32, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if af != 0 {
		h = af
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 7 < uint32(r) {
		H = r
		goto m
	}
	if int32(1)<<(uint(r)%32)&141 == 0 {
		H = r
		goto m
	}
	n = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if bC&1 == n {
		l = n
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o != 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto H
	}
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(bH)
	F = am
	G = 0
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		goto I
	}
	ap = G
J:
	aq = ap
	ar = F
K:
	t = 0
	bI = Fn21624(m, aq, ar, t, t, t, 3, b+84)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto L
	}
	as = t
M:
	l = as
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bL = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[bL].(func(*base.Module, int32))(m, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bO = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[bO].(func(*base.Module, int32))(m, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	if l != 0 {
		p = l
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if bQ&1 != 0 {
		p = l
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = bR
m:
	d = 0
	switch H {
	case 0:
		goto l
	default:
		c = d
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	}
b:
	if c != 0 {
		p = c
		goto f
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if cq&1 == 0 {
		goto F
	}
	p = c
f:
	if p != 0 {
		h = p
		goto d
	}
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aL == 0 {
		goto T
	}
	Fn21627(m, l5, aL)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	h = 0
d:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ct = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[ct].(func(*base.Module, int32))(m, cs)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cw = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[cw].(func(*base.Module, int32))(m, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn21625(m, b+84)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn21972(m, k)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	i = h
	goto c
u:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = Fn28015(m, l4, aO)
	a = m.M
	if aP == 0 {
		goto k
	}
	goto v
a:
	return 0
w:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aU)
	goto x
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bj = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[bj].(func(*base.Module, int32))(m, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[136]))
	Z = m.T0[bl].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Z
	if Z == 0 {
		goto V
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	br = bq | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(br)
	goto k
j:
	x = b + 12
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 16384
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
W:
	Q = Fn21481(m, b+12, e, b+31)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if Q == 0 {
		goto X
	}
	W = Q
Y:
	Fn21972(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if W == 27 {
		goto Z
	}
	X = 2
aa:
	z = X
ab:
	Fn21972(m, b+12)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn27952(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if z == 0 {
		goto U
	}
	f = z
	goto h
y:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+56))
	q = aW
	goto i
z:
	*(*int32)(unsafe.Add(a, _consts[137])) = 8
	P = -1
	goto A
ac:
	z = 0
	goto ab
o:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if a9 != 1 {
		goto W
	}
	goto ac
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	R = b + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(R)))
	y = a5
ad:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(S != 32)&base.B2i32(S != 9) == 0 {
		goto ae
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a6 == 35 {
		goto o
	}
	V = Fn22170(m, l1, U)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if V == 0 {
		goto o
	}
	W = V
	goto Y
ae:
	T = y + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	y = T
	goto ad
Z:
	X = 4
	goto aa
B:
	be = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if be <= 0 {
		i = f
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[134]))
	if 0 < bf {
		goto C
	}
	i = f
	goto c
V:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bn != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	i = 4
	goto c
af:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(bp)
	goto ag
D:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bt != 0 {
		goto ah
	}
	ac = 0
ai:
	ad = ac
	goto E
ah:
	ac = l3
	goto ai
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		bE = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(bE)
		bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
		aq = o
		ar = bF
		goto K
	}
	ag = 0
	if s == ag {
		goto p
	}
	if o == 0 {
		goto p
	}
	A = s
	B = o
	ah = ag
aj:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = ah | base.I32_extend8_s(ai^aj)
	if aj == 0 {
		D = C
		goto q
	}
	ak = 1
	if ai != 0 {
		A = A + ak
		B = B + ak
		ah = C
		goto aj
	}
	D = C
q:
	if D != 0 {
		l = n
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(base.B2i32(E != al))
	if E == al {
		l = n
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = E
	G = bD
	goto n
p:
	D = base.B2i32(s|o != 0)
	goto q
H:
	an = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if bG != 0 {
		F = an
		G = an
		goto n
	}
	l = n
	goto e
I:
	ap = ao
	goto J
L:
	as = 4
	goto M
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = co
g:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch cp {
	case 0:
		aK = g
		goto r
	default:
	case 10:
		goto ak
	case 13:
		goto al
	}
	g = g + 1
	goto g
R:
	aF = Fn21746(m, b+32, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aF != 0 {
		h = aF
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cf == 1 {
		goto am
	}
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(cn)
	c = d
	goto b
Q:
	aC = Fn21746(m, b+32, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if aC != 0 {
		h = aC
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b5 == 1 {
		goto an
	}
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(cd)
	c = d
	goto b
P:
	aB = Fn21746(m, b+32, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if aB != 0 {
		h = aB
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 == 1 {
		c = d
		goto b
	}
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(b3)
	c = d
	goto b
O:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(b0)
	c = d
	goto b
N:
	au = Fn21746(m, b+32, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if au != 0 {
		h = au
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bT != 1 {
		bY = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(bY)
		bZ = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(bZ)
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == 0 {
		goto s
	}
	if v == 0 {
		goto s
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av != 0 {
		goto ao
	}
	aA = v
ap:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	K = base.B2i32(bX == 0)
t:
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(base.B2i32(K != 0))
	c = d
	goto b
s:
	K = base.B2i32(u|v == 0)
	goto t
ao:
	I = u + 1
	J = v
	aw = av
aq:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[138]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[138]))))
	if bU != bW {
		goto ar
	}
	ax = 1
	ay = J + ax
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if az != 0 {
		I = I + ax
		J = ay
		aw = az
		goto aq
	}
	aA = ay
	goto ap
ar:
	K = 0
	goto t
an:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if b6&1 == 0 {
		c = d
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b8 = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[b8].(func(*base.Module, int32))(m, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = *(*int32)(unsafe.Add(a, _consts[136]))
	aD = m.T0[cb].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	if aD != 0 {
		goto as
	}
	aE = 4
at:
	c = aE
	goto b
as:
	aE = 0
	goto at
am:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cg&1 == 0 {
		c = d
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ci = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[ci].(func(*base.Module, int32))(m, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	cl = *(*int32)(unsafe.Add(a, _consts[136]))
	aG = m.T0[cl].(func(*base.Module, int32) int32)(m, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	if aG != 0 {
		goto au
	}
	aH = 4
av:
	c = aH
	goto b
au:
	aH = 0
	goto av
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	c = d
	goto b
ak:
	aI = g
aw:
	w = aI + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aJ == 13 {
		aI = w
		goto aw
	}
	if aJ != 10 {
		g = w
		goto g
	}
	aK = w
	goto r
al:
	g = g + 1
	goto g
T:
	h = 1
	goto d
}
func Fn22030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a7, c, ad, a8, ae, a9, ba, bb, bc, bd, D, be, bf, bg, bh, bi int32
	var i, bj, bk, n, bl, bm, af, bn, bo, E, bp, bq, ag, br, f, F int32
	var bs, bt, ah, bu, bv, u, bw, bx, ai, by, o, G, aj, H, ak, I int32
	var bz, bA, al, J, bB, bC, am, an, ao, v, ap, bD, bE, aq, ar, as int32
	var bF, w, K, at, L, N, au, av, p, bG, b, j, aw, ax, x, ay int32
	var bH, bI, az, aA, aB, bJ, O, bK, P, Q, bL, bM, aC, bN, bO, bP int32
	var aD, R, bQ, k, S, T, aE, bR, aF, U, bS, q, bT, aG, bU, bV int32
	var bW, bX, bY, bZ, r, b0, aH, aI, aJ, aK, aL, aM, aN, y, aO, b1 int32
	var l, b2, aP, b3, z, V, aQ, W, X, aR, aS, s, b4, b5, b6, h int32
	var aT, Y, Z, b7, b8, b9, ca, cb, cc, cd, ce, aa, aU, cf, aV, aW int32
	var A, cg, ch, B, ci, cj, ck, g, aX, t, cl, aY, cm, cn, co, aZ int32
	var a0, C, a1, cp, cq, a2, a3, a4, cr, cs, ct, a5, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, d, a6, e int32
	var ab, ac, cD int64
	a7 = m.G0
	c = a7 - 80
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l0 == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a8&8 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ae != 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, _consts[139]))
	if bb <= 0 {
		goto d
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	Fn21524(m, l0, 9241608, c+48)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
d:
	if l2&1 != 0 {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == 0 {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, D, l2, l3, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = bg
b:
	m.G0 = c + 80
	return e
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if a9 <= 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[139]))
	if 0 < ba {
		goto s
	}
	goto d
a:
	return 0
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Fn22008(m, bi, 8673841)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if i == 0 {
		goto x
	}
	if l4 == 0 {
		goto n
	}
	n = Fn21344(m, ad+16, l3, l4, c - -64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bm&8 == 0 {
		e = n
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if af != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	Fn21517(m, l0, 8956510, c+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = n
	goto b
t:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1035)))
	if bd&16 == 0 {
		goto w
	}
	goto u
v:
	e = 23
	goto b
x:
	Fn21514(m, l0, 8609256, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = 2
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	ag = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, E)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ag != 0 {
		e = ag
		goto b
	}
	f = ad + 16
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ah = base.B2i32(uint32(bt) <= uint32(bs))
C:
	if ah != 0 {
		goto o
	}
D:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if bu&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	u = Fn22023(m, i+8, l0, f, c - -64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if u != 0 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I == 0 {
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	al = base.B2i32(uint32(bA) <= uint32(bz))
G:
	if al == 0 {
		goto D
	}
o:
	if l2&128 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == 0 {
		goto H
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	am = base.B2i32(uint32(bC) <= uint32(bB))
I:
	if am != 0 {
		goto k
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao == an {
		goto J
	}
	v = ao
	ap = an
K:
	bD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aq = bD + ap - bE
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if ar != 0 {
		v = ar
		ap = aq
		goto K
	}
	as = aq
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	Fn21514(m, l0, 8760198, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = 56
	goto b
y:
	bn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bn <= 0 {
		e = n
		goto b
	}
	goto z
A:
	e = 23
	goto b
k:
	w = 0
	if l0 == w {
		p = w
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		p = w
		goto f
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(K)+84)))
	if at == 0 {
		p = w
		goto f
	}
	L = K + 86
	N = at - 1
M:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	av = base.B2i32(16383 < uint32(au))
	if 16383 < uint32(au) {
		p = av
		goto f
	}
	if N != 0 {
		L = L + 2
		N = N - 1
		goto M
	}
	p = av
f:
	bG = m.G0
	b = bG - 48
	m.G0 = b
	j = i + 128
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax == aw {
		goto N
	}
	x = ax
	ay = aw
O:
	bH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	az = bH + ay - bI
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if aA != 0 {
		x = aA
		ay = az
		goto O
	}
	aB = az
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+152))
	if uint32(bJ) <= uint32(aB) {
		goto p
	}
	O = Fn22025(m, l0, i)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if O == 81 {
		goto p
	}
	if O != 0 {
		d = O
		goto c
	}
p:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q == P {
		goto Q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aC = base.B2i32(uint32(bM) <= uint32(bL))
R:
	if aC != 0 {
		d = P
		goto c
	}
	bN = Fn21348(m, j, b+44, b+40)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto q
	}
S:
	d = P
c:
	m.G0 = b + 48
	if d != 81 {
		goto T
	}
	a6 = 0
U:
	e = a6
	goto b
B:
	ah = 1
	goto C
E:
	if u == 81 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	Fn21514(m, l0, 8956279, c+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	e = u
	goto b
V:
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = ai
	H = by
	o = G
	aj = H
X:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if ak != 0 {
		G = ak
		H = o
		o = G
		aj = H
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto W
F:
	al = 1
	goto G
H:
	am = 1
	goto I
J:
	as = 0
	goto L
N:
	aB = 0
	goto P
Q:
	aC = 1
	goto R
q:
	if p != 0 {
		goto Y
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if b3&1 == 0 {
		goto Z
	}
aa:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b6 = m.G0
	h = b6 - 16
	m.G0 = h
	aT = b + 36
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	if l0 == Y {
		goto ab
	}
	Z = 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if b7&Z == 0 {
		goto ac
	}
	b9 = Fn21452(m, l0, h+12)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == -1 {
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cc == 0 {
		goto ae
	}
af:
	aa = 0
	aU = Fn21397(m, l0, aa, b4, b5, aa, aT)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aU != 0 {
		goto ag
	}
	aV = aa
ah:
	if aU == 81 {
		goto ai
	}
	aW = aV
aj:
	A = aW
l:
	m.G0 = h + 16
	g = A
g:
	if g == 0 {
		goto ak
	}
	aX = 81
	if g != aX {
		goto al
	}
	if l0 == 0 {
		d = aX
		goto c
	}
am:
	t = 81
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cl&8 == 0 {
		d = t
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aY != 0 {
		goto an
	}
	co = *(*int32)(unsafe.Add(a, _consts[140]))
	if co <= 0 {
		d = t
		goto c
	}
ao:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a0 == aZ {
		goto ap
	}
	C = a0
	a1 = aZ
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a2 = cp + a1 - cq
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a3 != 0 {
		C = a3
		a1 = a2
		goto aq
	}
	a4 = a2
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	Fn21528(m, l0, 8610059, b+16)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d = t
	goto c
ak:
	if l0 == 0 {
		goto e
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ct&8 == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if a5 != 0 {
		goto as
	}
	cw = *(*int32)(unsafe.Add(a, _consts[140]))
	if cw <= 0 {
		goto e
	}
at:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	Fn21528(m, l0, 8540180, b+32)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
e:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn21349(m, j, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn21348(m, j, b+44, b+40)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto q
	}
	goto S
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn21514(m, l0, 8956160, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d = g
	goto c
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R = 0
	bQ = m.G0
	k = bQ - 16
	m.G0 = k
	if l0 == R {
		l = R
		goto h
	}
	if aD == 0 {
		l = R
		goto h
	}
	S = aD
	T = bP
au:
	aE = Fn21965(m, l0, T, S, 0, k+12)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if aE != 0 {
		l = aE
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	U = S - aF
	if U == 0 {
		goto av
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(bS)+216))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bT&8 == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aG != 0 {
		goto aw
	}
	bW = *(*int32)(unsafe.Add(a, _consts[140]))
	if bW <= 0 {
		goto i
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	Fn21528(m, l0, 8884474, k)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
i:
	bY = Fn21760(m, l0)
	a = m.M
	ab = Fn21448(m, l0, bY)
	a = m.M
	if ab < 0 {
		aO = 8837433
		goto ay
	}
	if q == -1 {
		goto az
	}
	if ab == 0 {
		goto aA
	}
	ac = ab
aB:
	bZ = m.G0
	r = bZ - 32
	m.G0 = r
	if -1&q == -1 {
		goto aC
	}
	if q != -1 {
		goto aD
	}
	aI = 0
aE:
	aJ = Fn21856(m, r, aI, ac)
	a = m.M
	if aJ <= 0 {
		y = aJ
		goto m
	}
	aK = 0
	if q == -1 {
		y = aK
		goto m
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(r+0)+6)))
	aM = aK | aL&2
	if aL&29184 != 0 {
		goto aF
	}
	aN = aM
aG:
	y = aN
m:
	m.G0 = r + 32
	if 0 <= y {
		S = U
		T = T + aF
		goto au
	}
	aO = 8837483
ay:
	Fn21514(m, l0, aO, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
az:
	l = 55
h:
	m.G0 = k + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != 0 {
		goto aH
	}
	aP = b2
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	g = l
	goto g
av:
	l = 0
	goto h
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bU <= 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, _consts[140]))
	if 0 < bV {
		goto ax
	}
	goto i
aA:
	ac = 500
	goto aB
aC:
	b0 = Fn22204(m, ac)
	a = m.M
	y = b0
	goto m
aD:
	aH = r + 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 514
	*(*int32)(unsafe.Add(a, uint32(aH))) = q
	aI = 1
	goto aE
aF:
	aN = aM | 4
	goto aG
aH:
	aP = 0
	goto aI
aJ:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = Fn21965(m, l0, cg, ch, 0, b+36)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if B != 0 {
		g = B
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cj != 0 {
		g = B
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ck != 0 {
		goto am
	}
	g = B
	goto g
Z:
	z = 0
	if l0 == z {
		s = z
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if V == 0 {
		s = z
		goto j
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(V)+84)))
	if aQ == 0 {
		s = z
		goto j
	}
	W = V + 86
	X = aQ - 1
aK:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aS = base.B2i32(16383 < uint32(aR))
	if 16383 < uint32(aR) {
		s = aS
		goto j
	}
	if X != 0 {
		W = W + 2
		X = X - 1
		goto aK
	}
	s = aS
j:
	if s == 0 {
		goto aJ
	}
	goto aa
ab:
	A = 43
	goto l
ac:
	Fn21514(m, l0, 8918097, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	A = Z
	goto l
ad:
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+1528))
	*(*int64)(unsafe.Add(a, uint32(h))) = cD
	Fn21514(m, l0, 8886748, h)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	A = Z
	goto l
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn21711(m, l0, cd, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto af
ag:
	aV = 55
	goto ah
ai:
	aW = 81
	goto aj
an:
	cm = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cm <= 0 {
		d = t
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, _consts[140]))
	if 0 < cn {
		goto ao
	}
	d = t
	goto c
ap:
	a4 = 0
	goto ar
as:
	cu = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cu <= 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, _consts[140]))
	if 0 < cv {
		goto at
	}
	goto e
T:
	a6 = d
	goto U
}
func Fn22175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[141]))))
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
	bi = Fn21683(m, b - -64, 16, 8953836, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto p
	}
	ah = 100
	t = Fn28022(m, b - -64)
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
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a9)>>12))+uint32(_consts[141]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(bC)
	Q = b - -64 | 1
	goto ao
ap:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>8)&15)+uint32(_consts[141]))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bD)
	R = Q + 1
	goto aq
ar:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&15)+uint32(_consts[141]))))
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
	bO = Fn21683(m, b+112, ba, 8953836, b+ba)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto p
	}
	F = Fn28022(m, b+112)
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
	bS = Fn28022(m, s)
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
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[141]))))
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
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>12))+uint32(_consts[141]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bT)
	S = j + 2
	goto a6
a7:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>8)&15)+uint32(_consts[141]))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bU)
	T = S + 1
	goto a8
a9:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>4)&15)+uint32(_consts[141]))))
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
func Fn22479(m *base.Module, l0 int32) {
	a := m.M
	var af, E, F, ag, ah, ai, G, H, j, k, aj, ak, I, al, am, an int32
	var l, d, J, ao, ap, aq, K, n, e, L, N, ar, as, at, O, o int32
	var f, P, Q, au, av, aw, h, b, R, S, ax, ay, az, p, z, c int32
	var T, U, aA, aB, aC, i, q, V, aD, aE, aF, aG, W, r, X, g int32
	var s, Y, A, B, t, Z, aH, aI int32
	var aa, C, D, u, v, w, x, ab, ac, y, ad, ae int64
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch af {
	case 0:
		goto c
	case 1:
		goto d
	case 2, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = 9
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.T0[aH].(func(*base.Module, int32))(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if T != 100 {
		goto i
	}
j:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = q
	if uint32(q-11) <= 4294967285 {
		goto k
	}
	r = q
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r != 1 {
		goto m
	}
	B = i
n:
	t = X + B*84
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(t))) = B
b:
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 100 {
		goto o
	}
p:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = p
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 21474836484
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = z
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+268)) = ab
	ac = 8589934594
	*(*int64)(unsafe.Add(a, uint32(c)+260)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = p
	y = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	return
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P != 100 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 17179869188
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = w
	x = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 75
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 89
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 77
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = 67
	return
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L != 100 {
		goto s
	}
t:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 12884901891
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = o
	v = 4294967297
	*(*int64)(unsafe.Add(a, uint32(f)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+100)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if ak != 0 {
		goto u
	}
	if k != 100 {
		goto v
	}
w:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = K
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 12884901891
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = n
	u = 4294967297
	*(*int64)(unsafe.Add(a, uint32(e)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	return
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 100 {
		goto x
	}
y:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = G
	aa = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = aa
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = H
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	return
x:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 20
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.T0[ah].(func(*base.Module, int32))(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto y
	}
a:
	return
u:
	if k != 100 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 1
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 8589934595
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = l
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = C
	D = 4294967297
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 66
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 71
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = 82
	return
z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 20
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto A
v:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 20
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto w
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 20
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.T0[as].(func(*base.Module, int32))(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto t
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 20
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.T0[av].(func(*base.Module, int32))(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto r
o:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = 20
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.T0[ay].(func(*base.Module, int32))(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto p
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = 20
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.T0[aB].(func(*base.Module, int32))(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 26
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = 10
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.T0[aF].(func(*base.Module, int32))(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if W <= 0 {
		goto b
	}
	r = W
	goto l
m:
	g = X
	s = i
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(g+108))) = Y
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(g+100))) = ad
	ae = 4294967297
	*(*int64)(unsafe.Add(a, uint32(g+92))) = ae
	*(*int32)(unsafe.Add(a, uint32(g+84))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(g+24))) = Y
	*(*int64)(unsafe.Add(a, uint32(g+16))) = ad
	*(*int64)(unsafe.Add(a, uint32(g+8))) = ae
	A = s + 2
	if A != r&-2 {
		g = g + 168
		s = A
		goto B
	}
	if r&1 == 0 {
		goto b
	}
	B = A
	goto n
}
func Fn22769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a0, s, a1, a2, a3, a4, J, j, c, a5, h, t, d, k, K, a6 int32
	var B, a7, C, D, a8, u, a9, E, L, N, ba, bb, v, O, bc, bd int32
	var w, P, Q, be, bf, l, bg, bh, q, R, S, bi, bj, n, T, U int32
	var V, bk, bl, W, x, X, g, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, i, F, bm int32
	var e, au, G, y, o, av, r, aw, p, ax, ay, az, H, I, aA, aB int32
	var bn, z, b, A, aC, aD, f, bo, bp, aE, aF, aG, aH, aI, bq, br int32
	var aJ, aK, aL, aM, bs, bt, aN, aO, aP, bu, bv, aQ, aR, aS, aT, bw int32
	var bx, aU, aV, aW, by, bz, aX, aY, bA, bB, aZ int32
	a0 = m.G0
	s = a0 - 448
	m.G0 = s
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+124))
	if a3 == 8 {
		a4 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if a4 == 12 {
			J = 16
		} else {
			J = 1
		}
		j = J
	} else {
		j = 1
	}
	c = a1 + 4096
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	t = 0
	for {
		d = t + s
		k = t + a5
		K = 192
		a6 = *(*int32)(unsafe.Add(a, uint32(k+K)))
		B = 96
		a7 = int32(*(*int16)(unsafe.Add(a, uint32(h+B))))
		C = a6 * (j * a7)
		D = -64
		a8 = *(*int32)(unsafe.Add(a, uint32(k-D)))
		u = 32
		a9 = int32(*(*int16)(unsafe.Add(a, uint32(h+u))))
		E = a8 * (j * a9)
		L = (C + E) * 9058
		N = L + E*2237
		ba = *(*int32)(unsafe.Add(a, uint32(k)))
		bb = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		v = ba*(j<<13*bb) | 2048
		O = 128
		bc = *(*int32)(unsafe.Add(a, uint32(k+O)))
		bd = int32(*(*int16)(unsafe.Add(a, uint32(h-D))))
		w = bc * (j * bd)
		P = v + w*10438
		Q = N + P
		be = *(*int32)(unsafe.Add(a, uint32(k+B)))
		bf = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		l = be * (j * bf)
		bg = *(*int32)(unsafe.Add(a, uint32(k+u)))
		bh = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		q = bg * (j * bh)
		R = (l + q) * 10935
		S = 160
		bi = *(*int32)(unsafe.Add(a, uint32(k+S)))
		bj = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		n = bi * (j * bj)
		T = n + q
		U = T * 9810
		V = 224
		bk = *(*int32)(unsafe.Add(a, uint32(k+V)))
		bl = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		W = bk * (j * bl)
		x = W << 13
		X = R + q*-9232 + U + x
		g = 12
		*(*int32)(unsafe.Add(a, uint32(d+416))) = (Q - X) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (Q + X) >> (uint(g) % 32)
		Y = L + C*-14084
		Z = w*2578 + v
		aa = Y + Z
		ab = (l+n)*-1297 - x
		ac = R + l*-3474 + ab
		*(*int32)(unsafe.Add(a, uint32(d+384))) = (aa - ac) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+u))) = (aa + ac) >> (uint(g) % 32)
		ad = U + n*-19447 + ab
		ae = C*-11295 + E*5027
		af = w*-7223 + v
		ag = ae + af
		*(*int32)(unsafe.Add(a, uint32(d-D))) = (ad + ag) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+352))) = (ag - ad) >> (uint(g) % 32)
		ah = q - l
		ai = (ah - n + W) << 1
		aj = (w*-11586 + v) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+B))) = ai + aj
		*(*int32)(unsafe.Add(a, uint32(d+320))) = aj - ai
		ak = (n - l) * 11512
		al = T * 6164
		am = ak + n*-13850 + al + x
		an = af - ae
		*(*int32)(unsafe.Add(a, uint32(d+O))) = (am + an) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (an - am) >> (uint(g) % 32)
		ao = ah*3826 - x
		ap = ao + (ak + l*5529)
		aq = Z - Y
		*(*int32)(unsafe.Add(a, uint32(d+S))) = (ap + aq) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (aq - ap) >> (uint(g) % 32)
		ar = al + q*-8693 + ao
		as = P - N
		*(*int32)(unsafe.Add(a, uint32(d+K))) = (ar + as) >> (uint(g) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+V))) = (as - ar) >> (uint(g) % 32)
		at = t + 4
		if at != u {
			h = h + 2
			t = at
			continue
		}
		break
		break
	}
	i = s
	F = 0
	for {
		bm = *(*int32)(unsafe.Add(a, uint32(l3+F)))
		e = bm + l4<<1
		au = *(*int32)(unsafe.Add(a, uint32(i+28)))
		G = 13
		y = au << (uint(G) % 32)
		o = *(*int32)(unsafe.Add(a, uint32(i+12)))
		av = 4
		r = *(*int32)(unsafe.Add(a, uint32(i+av)))
		aw = (o + r) * 10935
		p = *(*int32)(unsafe.Add(a, uint32(i+20)))
		ax = p + r
		ay = ax * 9810
		az = y + (aw + r*-9232 + ay)
		H = *(*int32)(unsafe.Add(a, uint32(i+24)))
		I = *(*int32)(unsafe.Add(a, uint32(i+8)))
		aA = (H + I) * 9058
		aB = aA + I*2237
		bn = *(*int32)(unsafe.Add(a, uint32(i)))
		z = bn<<(uint(G)%32) + 65536
		b = 16
		A = *(*int32)(unsafe.Add(a, uint32(i+b)))
		aC = z + A*10438
		aD = aB + aC
		f = 32766
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(az+aD)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bo)
		bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aD-az)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(bp)
		aE = (o+p)*-1297 - y
		aF = aw + o*-3474 + aE
		aG = aA + H*-14084
		aH = z + A*2578
		aI = aG + aH
		bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aF+aI)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(bq)
		br = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aI-aF)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(br)
		aJ = ay + p*-19447 + aE
		aK = H*-11295 + I*5027
		aL = A*-7223 + z
		aM = aK + aL
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aJ+aM)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bs)
		bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aM-aJ)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(bt)
		aN = r - o
		aO = (au + (aN - p)) << (uint(G) % 32)
		aP = A*-11586 + z
		bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aO+aP)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bu)
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aP-aO)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(bv)
		aQ = ax * 6164
		aR = (p - o) * 11512
		aS = aQ + (y + p*-13850 + aR)
		aT = aL - aK
		bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aS+aT)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bw)
		bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aT-aS)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(bx)
		aU = aN*3826 - y
		aV = aR + o*5529 + aU
		aW = aH - aG
		by = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aV+aW)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(by)
		bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aW-aV)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bz)
		aX = aQ + r*-8693 + aU
		aY = aC - aB
		bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aX+aY)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bA)
		bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aY-aX)>>(uint(b)%32))&f))))
		*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bB)
		aZ = F + av
		if aZ != 56 {
			i = i + 32
			F = aZ
			continue
		}
		break
		break
	}
	m.G0 = s + 448
	return
}
func Fn22937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, az, aA, aB, o, aC, d, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, I int32
	var bg, bh, bi, bj, bk, bl, bm, c, bn, bo, bp, g, bq, w, br, t int32
	var bs, bt, bu, b, bv, bw, J, bx, by, bz, bA, K, L, N, bB, O int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, P int32
	var Q, bR, R, p, h, x, S, y, z, A, B, T, C, U, D, V int32
	var W, X, Y, u, Z, aa, ab, ac, bS, ad, E, ae, af, i, bT, bU int32
	var bV, bW, ag, bX, bY, bZ, b0, ah, b1, ai, aj, ak, b2, al, b3, b4 int32
	var b5, b6, am, b7, b8, b9, an, ca, cb, j, k, F, v, cc, cd, ce int32
	var q, ao, cf, ap, cg, ch, ci, aq, cj, ar, as, at, au, ck, av, cl int32
	var cm, cn, aw, co, cp, cq, ax, cr, cs, l, n, G, r, ct, cu, cv int32
	var s, ay, e, cw int32
	H = 0
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < H {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB <= 0 {
		goto j
	}
	ay = 0
k:
	e = ay
b:
	cw = m.G0
	m.G0 = cw + 32
	return e
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 24 <= uint32(l1) {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch l1 - 5 {
	case 0:
		goto m
	case 1:
		goto n
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16:
		goto o
	default:
	case 18:
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)+80))
	c = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	g = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	w = 0
	br = m.G0
	t = br - 16
	m.G0 = t
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w < bs {
		s = w
		goto f
	}
	if 24 <= uint32(l1) {
		goto q
	}
	if c == g {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	b = m.T0[bu].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bw {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if J&1 == 0 {
		goto t
	}
	O = J
u:
	if O&2 != 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	m.T0[bD].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bF {
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bH = bG | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bH)
c:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bJ = bI | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+148))
	m.T0[bL].(func(*base.Module, int32, int32, int32, int32))(m, b, l1, base.B2i32(g <= c), l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bN&8 != 0 {
		goto v
	}
w:
	P = b + l1<<2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = c
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if Q == 127 {
		goto x
	}
	E = Q
y:
	ae = 4
	af = P + ae
	i = 1
	bT = E + i
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(l1+b)+100)) = uint8(E)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bV = bU & 244
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bV)
	bW = base.B2i32(c < g)
	ag = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag < bX {
		j = i
		k = ag
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+124))
	m.T0[bZ].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ah = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah < b1 {
		j = i
		k = ah
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ai&20 == 4 {
		goto z
	}
	aj = -12
A:
	ak = aj & ai
	b2 = ak | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(b2)
	al = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al < b3 {
		j = i
		k = al
		goto d
	}
	if ak&2 == 0 {
		goto B
	}
C:
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	j = 0
	k = cb
d:
	if bW&(base.B2i32(l1 != ae)&base.B2i32(k != c)) != 0 {
		goto D
	}
	if j != 0 {
		goto E
	}
	if c < g {
		goto F
	}
	F = -1
G:
	v = c
H:
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+28))
	m.T0[cd].(func(*base.Module, int32, int32, int32, int32))(m, b, l1, F, l2)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	q = 1
	ao = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao < cf {
		l = q
		n = ao
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ap&1 == 0 {
		goto I
	}
	av = ap
J:
	if av&2 == 0 {
		goto K
	}
h:
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	l = 0
	n = cs
e:
	G = v + F
	if n != G {
		r = v
		goto g
	}
	if l != 0 {
		r = v
		goto g
	}
	if g != G {
		v = G
		goto H
	}
	r = g
g:
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	m.T0[cu].(func(*base.Module, int32))(m, b)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	s = r
f:
	m.G0 = t + 16
	ay = s
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = 0
	goto b
p:
	bd = *(*int32)(unsafe.Add(a, uint32(o)+112))
	be = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be != 0 {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)+80))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l0, 23)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = bk
	goto b
o:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+64))
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = bb
	goto b
n:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = m.T0[aU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if f == 0 {
		goto M
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	aX = aW | 16
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+148))
	m.T0[aZ].(func(*base.Module, int32, int32, int32, int32))(m, f, 6, 0, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn22890(m, f, 19, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+168))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, l0, a1, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	m.T0[a8].(func(*base.Module, int32))(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = a5
	goto b
m:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = m.T0[aC].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d == 0 {
		goto N
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	aF = aE | 16
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+148))
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32))(m, d, 5, 0, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn22890(m, d, 19, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn22890(m, d, 2, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+164))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aJ, aL, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32))(m, d)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		e = aP
		goto b
	}
a:
	return 0
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	e = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	e = 0
	goto b
L:
	bg = *(*int32)(unsafe.Add(a, uint32(I)+64))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, 23)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	e = bh
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	s = w
	goto f
r:
	s = c
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	s = c
	goto f
t:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+124))
	m.T0[by].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bA {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if K&20 == 4 {
		goto O
	}
	L = -12
P:
	N = L&K | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(N)
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bB {
		goto c
	}
	O = N
	goto u
O:
	L = -10
	goto P
v:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	m.T0[bP].(func(*base.Module, int32, int32))(m, b, t+12)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto w
x:
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(bR)
	R = H
Q:
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+124)))
	h = 0
	x = 127
	S = -1
R:
	y = h + b
	z = int32(*(*int8)(unsafe.Add(a, uint32(y+102))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(y+101))))
	B = int32(*(*int8)(unsafe.Add(a, uint32(y+100))))
	T = base.B2i32(p < B) & base.B2i32(B < x)
	if T != 0 {
		goto S
	}
	C = x
T:
	U = base.B2i32(p < A) & base.B2i32(A < C)
	if U != 0 {
		goto U
	}
	D = C
V:
	V = base.B2i32(p < z) & base.B2i32(z < D)
	if V != 0 {
		goto W
	}
	W = D
X:
	if T != 0 {
		goto Y
	}
	X = S
Z:
	if U != 0 {
		goto aa
	}
	Y = X
ab:
	if V != 0 {
		goto ac
	}
	u = Y
ad:
	Z = h + 3
	if Z != 24 {
		h = Z
		x = W
		S = u
		goto R
	}
	if u < 0 {
		ad = p
		goto ae
	}
	aa = 1
	ab = p + aa
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(u+(b+100)))) = uint8(ab)
	ac = R + aa
	if ac != 24 {
		R = ac
		goto Q
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	ad = bS
ae:
	E = ad + 1
	goto y
S:
	C = B
	goto T
U:
	D = A
	goto V
W:
	W = z
	goto X
Y:
	X = h
	goto Z
aa:
	Y = h + 1
	goto ab
ac:
	u = h + 2
	goto ad
z:
	aj = -10
	goto A
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+128))
	m.T0[b5].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	am = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am < b7 {
		j = i
		k = am
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	b9 = b8 | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(b9)
	an = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an < ca {
		j = i
		k = an
		goto d
	}
	goto C
D:
	r = c
	goto g
E:
	r = c
	goto g
F:
	F = 1
	goto G
I:
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+124))
	m.T0[ch].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aq = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aq < cj {
		l = q
		n = aq
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ar&20 == 4 {
		goto af
	}
	as = -12
ag:
	at = as&ar | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(at)
	au = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au < ck {
		l = q
		n = au
		goto e
	}
	av = at
	goto J
af:
	as = -10
	goto ag
K:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	m.T0[cm].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aw = 0
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aw < co {
		l = q
		n = aw
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	cq = cp | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cq)
	ax = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax < cr {
		l = q
		n = ax
		goto e
	}
	goto h
	goto h
}
func Fn23588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bC = *(*float64)(unsafe.Add(a, uint32(am<<(uint(ap)%32))+uint32(_consts[142])))
	bD = *(*float64)(unsafe.Add(a, uint32(an<<(uint(ap)%32))+uint32(_consts[142])))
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
	br = int32(*(*int16)(unsafe.Add(a, uint32(H)+uint32(_consts[143]))))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = br
	bz = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(aw))) = bz
	bs = int32(*(*int16)(unsafe.Add(a, uint32(H)+uint32(_consts[145]))))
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
	bA = *(*float64)(unsafe.Add(a, uint32((A-l1)<<3)+uint32(_consts[142])))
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
	bB = *(*float64)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[142])))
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
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[146]))))
	aW = aV * (v & 4294967295)
	U = 32
	aX = 2147483648
	if 19-b < n {
		goto ad
	}
	aY = T
ae:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[147]))))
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
func Fn24125(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, at, b, au, K, L, c, av, aw, ax, ay, az, aA, aB, p, aC int32
	var r, aD, aE, aF, aG, aH, aI, aJ, aK, aL, z, aM, s, aN, A, aO int32
	var t, aP, aQ, N, B, aR, O, P, aS, Q, R, h, aT, aU, aV, aW int32
	var S, aX, aY, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, T, bk, bl, bm, C, bn, bo int32
	var D, bp, u, bq, br, U, E, bs, V, W, bt, X, Y, i, bu, bv int32
	var bw, bx, Z, by, bz, n, bA, aa, bB, bC, bD, bE, bF, bG, ab, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, ac, b6, b7, b8, F, b9, ca, G int32
	var cb, v, cc, cd, ad, H, ce, ae, af, cf, ag, ah, j, cg, ch, ci int32
	var cj, ai, ck, cl, o, cm, cn, co, cp, cq, aj, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, I, cA, cB, cC, ak, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, f, e, J, cU, cV, cW int32
	var cX, cY, cZ, al, k, l, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db int32
	var am int64
	var q, an, ao, w, dc, dd, ap, aq, x, de, df, ar, as, y, dg float64
	_, _, _, _, _, _, _ = a4, bF, cp, cX, c0, c2, da
	d = 0
	at = m.G0
	b = at - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	au = *(*int32)(unsafe.Add(a, uint32(l5)))
	if au <= d {
		goto o
	}
p:
	m.G0 = b + 192
	return
o:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(K)
	L = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	c = b + 32
	am = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(c))) = 23943252
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+56))
	ax = m.T0[aw].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 0, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+60))
	cI = m.T0[cH].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 1, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto r
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+24))
	m.T0[cR].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l1, 0, b+188, b+184, l5)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cT {
		k = d
		l = d
		goto c
	}
	f = d
	e = d
b:
	J = Fn25472(m, 76)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if J != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	if e == 0 {
		goto u
	}
	if f == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if cZ != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
x:
	al = 0
	k = al
	l = al
c:
	c0 = Fn24982(m, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn26714(m, b+56)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if l != 0 {
		goto y
	}
z:
	if k != 0 {
		goto A
	}
g:
	da = Fn26714(m, b+120)
	a = m.M
	db = m.ExcPending
	if db == 0 {
		goto p
	}
a:
	return
q:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn24945(m, az, b+120)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if aE == 0 {
		goto B
	}
C:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if aI == 0 {
		f = d
		e = d
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if base.F64_gt(base.F64_add(l1, float64(3.1536e+10)), q) == 0 {
		f = d
		e = d
		goto b
	}
	if aK != 0 {
		f = d
		e = d
		goto b
	}
D:
	an = base.F64_add(base.F64_add(q, base.F64_convert_i32_s(p)), base.F64_convert_i32_s(r))
	aL = m.G0
	z = aL - 16
	m.G0 = z
	aM = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aM {
		goto h
	}
	ao = float64(8.64e+07)
	w = base.F64_floor(base.F64_div(an, ao))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(an), base.F64_mul(w, ao)))
	if base.F64_lt(w, float64(-2.147483648e+09))|base.F64_gt(w, float64(2.147483647e+09)) != 0 {
		goto E
	}
	Fn23348(m, base.I32_trunc_sat_f64_s(w), b+28, b+23, b+22, b+21, z+14, l5)
	a = m.M
h:
	m.G0 = z + 16
	s = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if s < aN {
		k = d
		l = s
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	if uint32(t-22) <= 6 {
		goto F
	}
	P = 7
	aS = base.I32_div_s(t+6, P)
	if uint32(t-29) < uint32(P) {
		goto G
	}
	Q = aS
H:
	R = Q
I:
	h = Fn25472(m, 32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if h != 0 {
		goto J
	}
K:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn24945(m, aX, b+56)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = Fn25472(m, 88)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if g != 0 {
		goto L
	}
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	if p != a7 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+56))
	ba = m.T0[a9].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, q, 0, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if bd == 0 {
		goto N
	}
O:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if bh == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if bj != 0 {
		goto d
	}
P:
	dc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(dc, base.F64_add(q, float64(3.1536e+10))) == 0 {
		goto d
	}
	dd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+68))
	bl = *(*int32)(unsafe.Add(a, uint32(T)+72))
	ap = base.F64_add(base.F64_add(dd, base.F64_convert_i32_s(bk)), base.F64_convert_i32_s(bl))
	bm = m.G0
	C = bm - 16
	m.G0 = C
	bn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bn {
		goto i
	}
	aq = float64(8.64e+07)
	x = base.F64_floor(base.F64_div(ap, aq))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(ap), base.F64_mul(x, aq)))
	if base.F64_lt(x, float64(-2.147483648e+09))|base.F64_gt(x, float64(2.147483647e+09)) != 0 {
		goto Q
	}
	Fn23348(m, base.I32_trunc_sat_f64_s(x), b+28, b+23, b+22, b+21, C+14, l5)
	a = m.M
i:
	m.G0 = C + 16
	bo = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bo {
		k = g
		l = s
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	if uint32(u-22) <= 6 {
		goto R
	}
	W = 7
	bt = base.I32_div_s(u+6, W)
	if uint32(u-29) < uint32(W) {
		goto S
	}
	X = bt
T:
	Y = X
U:
	i = Fn25472(m, 32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if i != 0 {
		goto V
	}
W:
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn24945(m, by, b+56)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	n = Fn25472(m, 88)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if n != 0 {
		goto X
	}
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+40))
	bL = m.T0[bK].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, n, l1, bH, bI, 1, b+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto e
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_gt(de, l1) != 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+68))
	if p != bO {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if r == bQ {
		ak = n
		goto j
	}
e:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	m.T0[bS].(func(*base.Module, int32))(m, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+60))
	bW = m.T0[bV].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 1, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if bZ == 0 {
		goto Z
	}
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if b3 == 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if b5 != 0 {
		goto f
	}
ab:
	df = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	ar = base.F64_add(base.F64_add(df, base.F64_convert_i32_s(b6)), base.F64_convert_i32_s(b7))
	b8 = m.G0
	F = b8 - 16
	m.G0 = F
	b9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < b9 {
		goto k
	}
	as = float64(8.64e+07)
	y = base.F64_floor(base.F64_div(ar, as))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(ar), base.F64_mul(y, as)))
	if base.F64_lt(y, float64(-2.147483648e+09))|base.F64_gt(y, float64(2.147483647e+09)) != 0 {
		goto ac
	}
	Fn23348(m, base.I32_trunc_sat_f64_s(y), b+28, b+23, b+22, b+21, F+14, l5)
	a = m.M
k:
	m.G0 = F + 16
	ca = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ca {
		k = g
		l = s
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(b)+22)))
	if uint32(v-22) <= 6 {
		goto ad
	}
	af = 7
	cf = base.I32_div_s(v+6, af)
	if uint32(v-29) < uint32(af) {
		goto ae
	}
	ag = cf
af:
	ah = ag
ag:
	j = Fn25472(m, 32)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if j != 0 {
		goto ah
	}
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn24945(m, ck, b+56)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	o = Fn25472(m, 88)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if o != 0 {
		goto aj
	}
ak:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+68))
	cs = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+36))
	cv = m.T0[cu].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, o, l1, cr, cs, 0, b+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto al
	}
am:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	m.T0[cy].(func(*base.Module, int32))(m, o)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
f:
	I = 0
	if g == I {
		goto an
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	m.T0[cB].(func(*base.Module, int32))(m, g)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	f = I
	e = 0
	goto b
ao:
	if base.F64_gt(base.F64_add(l1, float64(3.1536e+10)), q) == 0 {
		f = d
		e = d
		goto b
	}
	goto D
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if aG != 0 {
		goto ao
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto h
F:
	if A&3 != 0 {
		B = 0
		goto l
	}
	aP = base.I32_rem_s(A, int32(100))
	if aP != 0 {
		B = 12
		goto l
	}
	aQ = base.I32_rem_s(A, int32(400))
	if aQ != 0 {
		goto ap
	}
	N = 12
aq:
	B = N
l:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(B+aO)+uint32(_consts[148]))))
	if aR < t+7 {
		goto ar
	}
	O = 4
as:
	R = O
	goto I
ap:
	N = 0
	goto aq
ar:
	O = -1
	goto as
G:
	Q = -1
	goto H
J:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(h))) = 23921636
	goto K
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, _consts[149]))
	a4 = Fn24955(m, g, b+56, p, a1, h, a2, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto M
j:
	Fn24945(m, g, b+120)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cF
	f = ak
	e = g
	goto b
N:
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if bf != 0 {
		goto P
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto i
R:
	if D&3 != 0 {
		E = 0
		goto m
	}
	bq = base.I32_rem_s(D, int32(100))
	if bq != 0 {
		E = 12
		goto m
	}
	br = base.I32_rem_s(D, int32(400))
	if br != 0 {
		goto at
	}
	U = 12
au:
	E = U
m:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(E+bp)+uint32(_consts[148]))))
	if bs < u+7 {
		goto av
	}
	V = 4
aw:
	Y = V
	goto U
at:
	U = 0
	goto au
av:
	V = -1
	goto aw
S:
	X = -1
	goto T
V:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(i))) = 23921636
	goto W
X:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	bC = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, _consts[149]))
	bF = Fn24955(m, n, b+56, bB, bC, i, bD-1, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto Y
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if b1 != 0 {
		goto ab
	}
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto k
ad:
	if G&3 != 0 {
		H = 0
		goto n
	}
	cc = base.I32_rem_s(G, int32(100))
	if cc != 0 {
		H = 12
		goto n
	}
	cd = base.I32_rem_s(G, int32(400))
	if cd != 0 {
		goto ax
	}
	ad = 12
ay:
	H = ad
n:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(H+cb)+uint32(_consts[148]))))
	if ce < v+7 {
		goto az
	}
	ae = 4
aA:
	ah = ae
	goto ag
ax:
	ad = 0
	goto ay
az:
	ae = -1
	goto aA
ae:
	ag = -1
	goto af
ah:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(b)+21)))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cj
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(j))) = 23921636
	goto ai
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+80))
	co = *(*int32)(unsafe.Add(a, _consts[149]))
	cp = Fn24955(m, o, b+56, p, r, j, cn-1, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ak
al:
	dg = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_le(dg, q) == 0 {
		ak = o
		goto j
	}
	goto am
an:
	f = I
	e = 0
	goto b
r:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn24945(m, cK, b+120)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cP
	f = d
	e = d
	goto b
s:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cX = Fn24948(m, J, b+120, cV, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto t
u:
	k = e
	l = f
	goto c
v:
	k = e
	l = f
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	goto x
y:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	m.T0[c5].(func(*base.Module, int32))(m, l)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto z
A:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	m.T0[c8].(func(*base.Module, int32))(m, k)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn24443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, a8, l, aa, ab, a9, ba, bb, bc, bd, be, bf, bg, E, q, ac int32
	var F, g, e, ad, ae, bh, bi, bj, af, G, H, ag, n, ah, ai, aj int32
	var ak, al, am, bk, bl, bm, bn, bo, bp, bq, br, bs, r, s, an, f int32
	var I, J, ao, ap, bt, bu, aq, t, ar, u, as, v, at, au, K, av int32
	var aw, ax, L, N, ay, az, aA, aB, aC, aD, aE, aF, bv, bw, bx, by int32
	var bz, bA, bB, bC, aG, O, P, bD, bE, bF, o, c, aH, bG, bH, bI int32
	var aI, bJ, aJ, h, bK, aK, bL, bM, bN, bO, bP, aL, w, aM, aN, x int32
	var y, bQ, aO, Q, bR, bS, bT, b, z, bU, aP, R, bV, bW, bX, S int32
	var aQ, bY, bZ, b0, b1, aR, i, b2, b3, b4, b5, b6, b7, aS, A, b8 int32
	var T, aT, b9, aU, ca, B, cb, aV, cc, j, cd, aW, U, C, aX, aY int32
	var V, aZ, W, a0, X, Y, ce, cf, cg, ch, ci, a1, d int32
	var a2, D, a3, a4, Z, k, a5, a6, cj, ck, cl, cm, cn, a7 int64
	_, _, _, _ = bL, b3, ce, ch
	p = 0
	a8 = m.G0
	l = a8 + -64
	m.G0 = l
	aa = 192
	if l1&aa != aa {
		goto p
	}
	switch l1&15 - 5 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
		d = l1
	}
b:
	m.G0 = l - -64
	return d
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	a2 = m.T0[ba].(func(*base.Module, int32, int32) int64)(m, ab, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if a2 == 4311744768 {
		d = l1
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = Fn24437(m, bc, a2, l0+264)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		d = bd
		goto b
	}
a:
	return 0
s:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = bC + 60
	O = int32(uint32(l1) >> 13)
	P = 0
	if O < P {
		o = P
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bD <= O {
		o = P
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+O<<2)))
	o = bF
e:
	c = l0 + 264
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+68))
	bH = Fn24443(m, l0, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aI = -1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if 0 < bJ {
		w = aI
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	if 524288 <= aJ {
		goto t
	}
	h = Fn25472(m, 88)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if h != 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bN {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
g:
	Fn27072(m, aH+60, h, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bP {
		goto v
	}
	aL = aJ
w:
	w = aL
f:
	aM = w<<13 | 199
	aN = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if aN < 0 {
		d = aM
		goto b
	}
	x = aN
	y = w
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = bQ + 60
	Q = 0
	if x < Q {
		b = Q
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bR <= x {
		b = Q
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+x<<2)))
	b = bT
h:
	z = b + 4
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = bU + 60
	R = 0
	if y < R {
		S = R
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if bV <= y {
		S = R
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+y<<2)))
	S = bX
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bZ = Fn24443(m, l0, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if 0 < b1 {
		A = -1
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+64))
	if 524288 <= aR {
		goto y
	}
	i = Fn25472(m, 88)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if i != 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < b5 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
k:
	Fn27072(m, aQ+60, i, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < b7 {
		goto A
	}
	aS = aR
B:
	A = aS
j:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if T < 0 {
		goto C
	}
	aT = T >> 5
D:
	if aT != 0 {
		goto E
	}
	B = 65536
F:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = 2147483647
	cc = m.G0
	j = cc - 16
	m.G0 = j
	cd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	U = base.I32_extend16_s(aW)
	if U < 0 {
		goto G
	}
	C = U >> 5
H:
	if B < C {
		goto I
	}
	aX = C
J:
	aY = 0
	if aY <= B {
		goto K
	}
	V = aY
L:
	if aW&17 == 0 {
		goto M
	}
N:
	X = -2
	Y = b + 10
l:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y + V<<1
	ce = Fn26703(m, l, 0, j+12, X)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cf
	m.G0 = j + 16
	Fn26634(m, cb+304, l)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn26714(m, l)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = A
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 0 <= a1 {
		x = a1
		y = A
		goto x
	}
	d = aM
	goto b
r:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	r = bs + int32(uint32(l1)>>13)<<3
	s = int32(uint32(l1)>>8) & 31
	if s == 0 {
		goto m
	}
	an = l0 + 16
	f = 0
	I = p
	J = p
O:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = f << 3
	a5 = *(*int64)(unsafe.Add(a, uint32(r+ap)))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	a6 = m.T0[bu].(func(*base.Module, int32, int64) int64)(m, ao, a5)
	a = m.M
	if a6 == 4311744768 {
		goto P
	}
	if I&255 != 0 {
		goto d
	}
	if f == 0 {
		goto d
	}
	aq = 0
	if 4 <= uint32(f) {
		goto Q
	}
	av = aq
R:
	aw = 3
	ax = av << (uint(aw) % 32)
	L = r + ax
	N = ax + an
	ay = J & aw
S:
	cn = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(N))) = cn
	az = 8
	aA = ay - 1
	if aA != 0 {
		L = L + az
		N = N + az
		ay = aA
		goto S
	}
d:
	a7 = a6
T:
	*(*int64)(unsafe.Add(a, uint32(ap+an))) = a7
	aB = 0
	aC = 1
U:
	aD = 1
	aE = f + aD
	if aE != s {
		f = aE
		I = aC
		J = J + aD
		goto O
	}
	if aB != 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aF)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int32) int32)(m, aF, l0+16, s, l0+264)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d = bx
	goto b
q:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	E = bg + int32(uint32(l1)>>11)&2097148
	q = int32(uint32(l1)>>8) & 31
	if q == 0 {
		goto n
	}
	ac = l0 + 16
	F = p
	g = p
V:
	e = *(*int32)(unsafe.Add(a, uint32(E+g<<2)))
	ad = 192
	if e&ad != ad {
		goto W
	}
X:
	if F&255 == 0 {
		goto Y
	}
	af = e & 255
	if uint32(af) <= 191 {
		goto Z
	}
	a3 = base.I64_extend_i32_u(e & -256)
	if e&15 != 1 {
		k = a3
		goto c
	}
	k = a3<<32 | 83887360
c:
	*(*int64)(unsafe.Add(a, uint32(ac+g<<3))) = k
	aj = 1
	ak = 0
aa:
	al = g + 1
	if al != q {
		F = aj
		g = al
		goto V
	}
	if ak != 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, am, l0+16, q, l0+264)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = bm
	goto b
n:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bp = Fn24440(m, bo, E, q, l0+264)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	d = bp
	goto b
ab:
	if F&255 != 0 {
		k = D
		goto c
	}
	if g == 0 {
		k = D
		goto c
	}
	G = ac
	H = E
	ag = g
ac:
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	ah = n & 255
	if uint32(ah) <= 191 {
		goto ad
	}
	a4 = base.I64_extend_i32_u(n & -256)
	if n&15 != 1 {
		Z = a4
		goto o
	}
	Z = a4<<32 | 83887360
o:
	*(*int64)(unsafe.Add(a, uint32(G))) = Z
	ai = ag - 1
	if ai != 0 {
		G = G + 8
		H = H + 4
		ag = ai
		goto ac
	}
	k = D
	goto c
W:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	D = m.T0[bi].(func(*base.Module, int32, int32) int64)(m, ae, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if D != 4311744768 {
		goto ab
	}
	goto X
Y:
	aj = 0
	ak = 1
	goto aa
Z:
	k = base.I64_extend_i32_u(af<<8) | (base.I64_extend_i32_u(e<<16&-16777216) | base.I64_extend_i32_u(e&-65536)<<32)
	goto c
ad:
	Z = base.I64_extend_i32_u(ah<<8) | (base.I64_extend_i32_u(n<<16&-16777216) | base.I64_extend_i32_u(n&-65536)<<32)
	goto o
m:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = Fn24439(m, bz, r, s, l0+264)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d = bA
	goto b
P:
	if I&255 != 0 {
		a7 = a5
		goto T
	}
	aB = 1
	aC = 0
	goto U
Q:
	t = 0
	ar = aq
ae:
	u = l0 + t
	as = 16
	v = t + r
	cj = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(u+as))) = cj
	at = 24
	ck = *(*int64)(unsafe.Add(a, uint32(v+8)))
	*(*int64)(unsafe.Add(a, uint32(u+at))) = ck
	au = 32
	cl = *(*int64)(unsafe.Add(a, uint32(v+as)))
	*(*int64)(unsafe.Add(a, uint32(u+au))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(v+at)))
	*(*int64)(unsafe.Add(a, uint32(u+40))) = cm
	K = ar + 4
	if f&-4 != K {
		t = t + au
		ar = K
		goto ae
	}
	if f&3 == 0 {
		goto d
	}
	av = K
	goto R
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	w = aI
	goto f
u:
	aK = 4
	bL = Fn26707(m, h+aK, o+aK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = bH
	goto g
v:
	aL = -1
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	A = -1
	goto j
z:
	b3 = Fn26707(m, i+4, z)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = bZ
	goto k
A:
	aS = -1
	goto B
C:
	aT = b8
	goto D
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if T&2 != 0 {
		goto af
	}
	aU = b9
ag:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	B = ca + 1
	goto F
af:
	aU = b + 10
	goto ag
G:
	C = cd
	goto H
I:
	aX = B
	goto J
K:
	V = aX
	goto L
M:
	aZ = C - V
	if aV < aZ {
		goto ah
	}
	W = aZ
ai:
	if U&2 != 0 {
		goto aj
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if a0 != 0 {
		X = W
		Y = a0
		goto l
	}
	goto N
ah:
	W = aV
	goto ai
aj:
	X = W
	Y = b + 10
	goto l
}
func Fn25158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, bm, b, j, k, R, S, x, bn, p, T, bo, U, bp, V, bq int32
	var W, X, Y, y, Z, z, f, br, aa, ab, l, bs, q, g, ac, bt int32
	var ad, bu, ae, bv, r, bw, af, bx, ag, n, ah, by, ai, aj, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, ak, A, bJ, s, al, bK, am, bL int32
	var an, bM, ao, ap, B, bN, C, aq, bO, ar, as, bP, at, au, bQ, av int32
	var aw, d, bR, D, bS, ax, ay, h, bT, E, F, bU, G, az, e, aA int32
	var aB, aC, i, o, bV, aD, aE, aF, bW, aG, bX, bY, bZ, H, aH, b0 int32
	var aI, b1, b2, b3, aJ, I, b4, aK, aL, J, b5, aM, aN, b6, b7, K int32
	var b8, b9, ca, cb, aO, L, cc, t, aP, cd, aQ, ce, aR, cf, aS, aT int32
	var cg, ch, aU, N, ci, u, aV, cj, aW, ck, aX, cl, aY, aZ, cm, a0 int32
	var a1, cn, a2, a3, a4, co, cp, O, cq, a5, a6, a7, cr, a8, a9, cs int32
	var ct, ba, cu, bb, bc, cv, cw, cx, bd, be, bf, cy, bg, bh, bi, cz int32
	var cA, bj, cB, bk, bl, cC, cD, c, cE, v, w, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, P, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bH, b2, b6, b8, ca, cg, co, cv, cC, cF, cH, cJ, cL, cN, cP, cR
	_, _ = cT, cV
	Q = 0
	bm = m.G0
	b = bm - 496
	m.G0 = b
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+436)) = uint16(j)
	k = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+244)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+180)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	x = base.I32_extend16_s(S)
	if S&17 != 0 {
		p = Q
		goto h
	}
	if x&2 != 0 {
		p = l0 + 6
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = bn
h:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x < 0 {
		goto s
	}
	U = x >> 5
t:
	bp = Fn25774(m, p+T<<1, U-T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (bp - p) >> 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto u
	}
	X = W >> 5
v:
	if V == X {
		goto c
	}
	Y = V
	y = Q
w:
	Z = Y
	z = 0
x:
	f = Z
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+180)))
	if aa < 0 {
		goto z
	}
	ab = aa >> 5
A:
	if ab != 0 {
		goto i
	}
	l = f + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto B
	}
	g = q >> 5
C:
	if g <= l {
		goto j
	}
	if uint32(g) <= uint32(f) {
		goto j
	}
	ac = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		goto D
	}
	ad = bt
E:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(f<<(uint(ac)%32)+ad))))
	if bu == 91 {
		n = ac
		goto d
	}
j:
	if g < f+5 {
		goto e
	}
	if uint32(g) <= uint32(f) {
		goto e
	}
	ae = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		goto F
	}
	r = bv
G:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(r+f<<1))))
	switch bw - 91 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		n = ae
	}
d:
	ah = n
J:
	if ah == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = -1
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 23990908
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = Fn26669(m, b+8, l0, b+164, ai, b+160)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if 0 < bA {
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	m.T0[bE].(func(*base.Module, int32, int32, int32, int32))(m, l0, bB, bC, b+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bG
	bH = Fn26607(m, aj)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	A = base.I32_extend16_s(ak)
	if ak&17 != 0 {
		s = 0
		goto k
	}
	if A&2 != 0 {
		s = l0 + 6
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = bJ
k:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A < 0 {
		goto L
	}
	am = A >> 5
M:
	bL = Fn25774(m, s+al<<1, am-al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (bL - s) >> 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ao < 0 {
		goto N
	}
	ap = ao >> 5
O:
	if an != ap {
		f = an
		goto y
	}
c:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+440))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(b)+436)))
	if a0 < 0 {
		goto P
	}
	a1 = a0 >> 5
Q:
	if a1 != 0 {
		goto R
	}
S:
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+376))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+372)))
	if a5 < 0 {
		goto T
	}
	a6 = a5 >> 5
U:
	if a6 == 0 {
		goto V
	}
	bd = O
	be = 1
W:
	bf = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bg = base.I32_extend16_s(bd)
	if bg < bf {
		goto X
	}
	bh = bg >> 5
Y:
	if bh == 0 {
		goto Z
	}
aa:
	c = Fn25472(m, 264)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if c == 0 {
		P = bf
		goto l
	}
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(v)
	w = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	cF = Fn26720(m, c+4, b+368)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn26720(m, c+68, b+304)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn26720(m, c+132, b+240)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(be)
	cL = Fn26720(m, c+196, b+176)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	P = c
l:
	cN = Fn26714(m, b+176)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn26714(m, b+240)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn26714(m, b+304)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn26714(m, b+368)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = Fn26714(m, b+432)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.G0 = b + 496
	return P
s:
	U = bo
	goto t
m:
	P = 0
	goto l
u:
	X = bq
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	N = base.I32_extend16_s(aU)
	if aU&17 != 0 {
		u = 0
		goto o
	}
	if N&2 != 0 {
		u = l0 + 6
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = ci
o:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N < 0 {
		goto ab
	}
	aW = N >> 5
ac:
	ck = Fn25774(m, u+aV<<1, aW-aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (ck - u) >> 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aY < 0 {
		goto ad
	}
	aZ = aY >> 5
ae:
	if aX != aZ {
		Z = aX
		z = as
		goto x
	}
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	cg = Fn26607(m, aj)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto m
i:
	if z == 0 {
		goto af
	}
ag:
	d = b + 8
	bR = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ax < 0 {
		goto ah
	}
	ay = ax >> 5
ai:
	if ay <= D {
		J = D
		goto p
	}
	h = D
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if E < 0 {
		goto ak
	}
	F = E >> 5
al:
	if uint32(F) <= uint32(h) {
		i = 65535
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E&2 != 0 {
		goto am
	}
	G = bU
an:
	az = G + h<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if e&63488 != 55296 {
		i = e
		goto b
	}
	if e&1024 == 0 {
		goto ao
	}
	if h <= 0 {
		i = e
		goto b
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(az-2))))
	if aC&64512 != 55296 {
		i = e
		goto b
	}
	i = e + aC<<10 - 56613888
b:
	o = i
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aD < 0 {
		goto aq
	}
	aE = aD >> 5
ar:
	if aE == 0 {
		goto as
	}
	aI = 1
	b1 = Fn26114(m, o, aI)
	a = m.M
	if int32(uint32(b1)>>25)&aI == 0 {
		J = h
		goto p
	}
at:
	b2 = Fn26725(m, d, o)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if uint32(o) < 65536 {
		goto au
	}
	aJ = 2
av:
	I = aJ + h
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aK < 0 {
		goto aw
	}
	aL = aK >> 5
ax:
	if I < aL {
		h = I
		goto aj
	}
	J = I
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if aM < 0 {
		goto ay
	}
	aN = aM >> 5
az:
	if aN == 0 {
		goto aA
	}
	switch z - 45 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	K = b + 432
q:
	b8 = Fn26720(m, K, b+8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn26714(m, b+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = base.I32_extend16_s(aO)
	if aO&17 != 0 {
		t = 0
		goto r
	}
	if L&2 != 0 {
		t = l0 + 6
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = cc
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L < 0 {
		goto aE
	}
	aQ = L >> 5
aF:
	ce = Fn25774(m, t+aP<<1, aQ-aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = (ce - t) >> 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aS < 0 {
		goto aG
	}
	aT = aS >> 5
aH:
	if aR != aT {
		Y = aR
		y = y + 1
		goto w
	}
	goto c
z:
	ab = br
	goto A
B:
	g = bs
	goto C
D:
	ad = l0 + 6
	goto E
I:
	if uint32(g) <= uint32(l) {
		n = ae
		goto d
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(r+l<<1))))
	n = base.B2i32(ag&65503 == 80) | base.B2i32(ag == 78)
	goto d
e:
	ah = 0
	goto J
H:
	if uint32(g) <= uint32(l) {
		goto e
	}
	af = 1
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(r+l<<(uint(af)%32)))))
	if bx == 58 {
		n = af
		goto d
	}
	goto e
F:
	r = l0 + 6
	goto G
a:
	return 0
L:
	am = bK
	goto M
N:
	ap = bM
	goto O
af:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C < 0 {
		goto aI
	}
	aq = C >> 5
aJ:
	if uint32(aq) <= uint32(B) {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C&2 != 0 {
		goto aK
	}
	ar = bO
aL:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1+ar))))
	switch as - 45 {
	case 0:
		goto aM
	default:
	case 2:
		goto aN
	}
g:
	if y != 0 {
		goto c
	}
	goto ag
aI:
	aq = bN
	goto aJ
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	av = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if av < 0 {
		goto aO
	}
	aw = av >> 5
aP:
	if aw == 0 {
		goto n
	}
	goto g
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	at = int32(*(*int16)(unsafe.Add(a, uint32(b)+244)))
	if at < 0 {
		goto aQ
	}
	au = at >> 5
aR:
	if au != 0 {
		goto g
	}
	goto n
aK:
	ar = l0 + 6
	goto aL
aQ:
	au = bP
	goto aR
aO:
	aw = bQ
	goto aP
ah:
	ay = bS
	goto ai
ak:
	F = bT
	goto al
am:
	G = l0 + 6
	goto an
ao:
	aA = h + 1
	if aA == F {
		i = e
		goto b
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(G+aA<<1))))
	if aB&64512 != 56320 {
		i = e
		goto b
	}
	o = e<<10 + aB - 56613888
	goto ap
aq:
	aE = bV
	goto ar
as:
	aF = 1
	bW = Fn26114(m, o, aF)
	a = m.M
	if int32(uint32(bW)>>24)&aF != 0 {
		goto at
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aG&1 != 0 {
		goto aS
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = base.I32_extend16_s(aG)
	if H < 0 {
		goto aT
	}
	aH = H >> 5
aU:
	if aH == 0 {
		goto f
	}
	b0 = H & 30
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(b0)
	goto f
aS:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bX&1 != 0 {
		goto aV
	}
aW:
	goto f
aV:
	bY = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bY)
	goto aW
aT:
	aH = bZ
	goto aU
au:
	aJ = 1
	goto av
aw:
	aL = b4
	goto ax
ay:
	aN = b5
	goto az
aA:
	b6 = Fn26714(m, b+8)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	K = b + 240
	goto q
aB:
	K = b + 304
	goto q
aE:
	aQ = cd
	goto aF
aG:
	aT = cf
	goto aH
ab:
	aW = cj
	goto ac
ad:
	aZ = cl
	goto ae
P:
	a1 = cm
	goto Q
R:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+312))
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if a2 < 0 {
		goto aX
	}
	a3 = a2 >> 5
aY:
	if a3 != 0 {
		goto aZ
	}
	a4 = b + 304
a0:
	co = Fn26720(m, a4, b+432)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto S
aX:
	a3 = cn
	goto aY
aZ:
	a4 = b + 368
	goto a0
T:
	a6 = cq
	goto U
V:
	a7 = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if O < a7 {
		goto a1
	}
	a8 = O >> 5
a2:
	if a8 == 0 {
		goto a3
	}
	a9 = b + 368
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	if cs&1 != 0 {
		goto a4
	}
a5:
	ba = 0
	cu = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(b)+372)))
	if bb < ba {
		goto a6
	}
	bc = bb >> 5
a7:
	cv = Fn26711(m, b+368, ba, bc, 23945314, 0, 3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+308)))
	bd = cx
	be = a7
	goto W
a1:
	a8 = cr
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto m
a4:
	ct = 2
	*(*uint16)(unsafe.Add(a, uint32(a9)+4)) = uint16(ct)
	goto a5
a6:
	bc = cu
	goto a7
X:
	bh = cy
	goto Y
Z:
	bi = b + 304
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	if cz&1 != 0 {
		goto a8
	}
a9:
	bj = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if bk < bj {
		goto ba
	}
	bl = bk >> 5
bb:
	cC = Fn26711(m, b+304, bj, bl, 23945314, 0, 3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aa
a8:
	cA = 2
	*(*uint16)(unsafe.Add(a, uint32(bi)+4)) = uint16(cA)
	goto a9
ba:
	bl = cB
	goto bb
}
func Fn25761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, bs, an, ao, ap, aq, ar, e, as, at, au, w, av, A, B, C int32
	var D, E, aw, q, c, h, r, F, k, ax, bt, bu, ay, bv, s, az int32
	var aA, l, bw, bx, G, by, aB, bz, aC, aD, P, aE, aF, bA, Q, aG int32
	var aH, bB, aI, bC, aJ, bD, R, bE, H, b, d, f, bF, aK, i, t int32
	var aL, u, aM, bG, aN, S, bH, aO, T, I, U, V, W, bI, aP, aQ int32
	var aR, J, x, X, Y, aS, aT, aU, aV, aW, Z, aa, ab, aX, aY, bJ int32
	var aZ, a0, n, K, a1, ac, bK, j, g, a2, a3, ad, o, bL, bM, a4 int32
	var a5, a6, ae, af, bN, bO, bP, a7, v, L, ag, ah, bQ, a8, a9, ba int32
	var ai, aj, bb, bR, bS, bT, bU, bV, N, bW, bc, bX, bd, be, ak, bf int32
	var bg, bY, al, bh, bi, bZ, bj, b0, bk, b1, b2, O, y, b3, am, b4 int32
	var bl, bm, b5, bn, bo, b6, bp, bq, br, p, b7, b8, b9 int32
	z = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = bs + l2<<1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if an != ao {
		goto n
	}
o:
	return
n:
	ap = an
	aq = ao
	ar = z
	e = z
	as = z
	at = z
p:
	au = e + 6
	w = e + 2
	av = e + 4
	A = ap
	B = aq
	C = ar
	D = as
	E = at
c:
	aw = E & 255
	q = A
	c = B
	h = C
	r = D
d:
	F = q + 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if k&63488 != 55296 {
		goto q
	}
	ay = 0
	if base.B2i32(k&1024 == ay)&base.B2i32(F != c) == ay {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if az&64512 != 56320 {
		R = s
		goto g
	}
	aA = q + 4
	l = k<<10 + az - 56613888
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bw <= l {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(s)+22)))
	if by != 0 {
		goto t
	}
	aB = 2040
u:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(G+l>>14<<1+aB))))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(G+int32(uint32(l)>>8)&62+bz<<1))))
	aD = aC & 65535
	P = int32(uint32(l) >> 4)
	aE = P & 31
	if 0 <= aC {
		goto v
	}
	Q = 1
	aG = 2
	aH = G + aD&32767<<(uint(Q)%32) + P&24<<(uint(Q)%32) + int32(uint32(aE)>>(uint(aG)%32))&6
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	aI = P & 7 << (uint(Q) % 32)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aH+aI)+2)))
	aJ = bB<<(uint(aI+aG)%32)&196608 | bC
w:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = aJ + l&15
	b = aA
	d = l
	f = bD
e:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(bF+H<<(uint(aK)%32)))))
	if 64511 < uint32(i) {
		goto x
	}
	t = 0
y:
	aL = t & 255
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if 65024 < uint32(i) {
		goto a
	}
	if uint32(i) < uint32(u) {
		goto a
	}
	if h == 0 {
		goto a
	}
	aM = 0
	if base.B2i32(aw == aM)|base.B2i32(uint32(aw) < uint32(aL)) == aM {
		goto a
	}
	if i == 65024 {
		goto z
	}
	if uint32(d) <= 13311 {
		goto A
	}
	aZ = d << 6 & 65472
	a0 = (int32(uint32(d)>>9) + 13312) & 65534
	n = h
h:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(K) < uint32(a0) {
		goto B
	}
	if a0 != K&32766 {
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if uint32(ac) < uint32(aZ) {
		goto C
	}
	if aZ != ac&65472 {
		goto a
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	j = bK | ac<<16&4128768
i:
	g = int32(uint32(j) >> 1)
	a2 = 65536
	a3 = g - a2
	if uint32(d) < uint32(a2) {
		goto D
	}
	ad = -4
E:
	o = b + ad
	if r != 0 {
		goto F
	}
	if uint32(a3) <= 1048575 {
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(g)
	a7 = o
H:
	v = a7
	L = 0
j:
	if uint32(v) < uint32(b) {
		goto I
	}
	if b == c {
		p = c
		goto b
	}
	ai = b
	aj = c
J:
	bb = 0
	if j&1 == bb {
		q = ai
		c = aj
		h = bb
		r = L
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(j) <= 131071 {
		goto K
	}
	if uint32(j) <= 2228223 {
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = b2 - 1
	y = u
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(bR+O<<1))))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(am) < uint32(y) {
		goto M
	}
	bl = b4 + (am - y)
N:
	bm = b3 + bl&65534
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	q = ai
	c = aj
	h = bm + b5&31<<1 + 2
	r = L
	goto d
O:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b9 + (b8-p)>>1
	goto o
b:
	goto O
P:
	if b == c {
		p = c
		goto b
	}
	if aL == 0 {
		goto Q
	}
	if l3 != 0 {
		goto R
	}
	br = h
S:
	A = b
	B = c
	C = br
	D = r
	E = t
	goto c
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt+int32(uint32(k)>>5)&2046))))
	H = bu + k&63
	b = F
	d = k
	f = ax
	goto e
g:
	bE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	H = bE - 1
	b = F
	d = k
	f = R
	goto e
r:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = bv
	goto g
s:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = bx - 2
	b = aA
	d = l
	f = s
	goto e
t:
	aB = 128
	goto u
v:
	aF = 1
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(G+aE<<(uint(aF)%32)+aD<<(uint(aF)%32)))))
	aJ = bA
	goto w
x:
	t = int32(uint32(i) >> (uint(aK) % 32))
	goto y
a:
	goto P
z:
	if 4518 < uint32(d) {
		goto T
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	aN = bG - 4352
	if 18 < uint32(aN&65535) {
		goto U
	}
	S = (d+aN*21)*28 - 15004
	if b == c {
		T = S
		I = b
		goto k
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aO = bH - 4519
	if 27 < uint32(aO&65535) {
		T = S
		I = b
		goto k
	}
	T = aO + S
	I = b + 2
k:
	U = b - 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(T)
	if uint32(c) <= uint32(I) {
		goto V
	}
	V = I
	W = U
W:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bI)
	aP = 2
	aQ = W + aP
	aR = V + aP
	if uint32(aR) < uint32(c) {
		V = aR
		W = aQ
		goto W
	}
	J = U
	x = aQ
l:
	if J != x {
		q = J
		c = x
		h = 0
		goto d
	}
	p = x
	goto b
T:
	J = b
	x = c
	goto l
U:
	J = b
	x = c
	goto l
V:
	p = U
	goto b
A:
	X = d << 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(X) <= uint32(Y) {
		goto X
	}
	aS = Y
	aT = h
Y:
	aU = 1
	aV = aT + aS&aU<<(uint(aU)%32)
	aW = aV + 4
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+4)))
	if uint32(Z) < uint32(X) {
		aS = Z
		aT = aW
		goto Y
	}
	aa = Z
	ab = aW
Z:
	if X != aa&32766 {
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+2)))
	if aa&1 == 0 {
		j = aX
		goto i
	}
	aY = aX << 16
	if aY < 0 {
		goto a
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+4)))
	j = aY | bJ
	goto i
X:
	aa = Y
	ab = h
	goto Z
B:
	a1 = 1
	n = n + K&a1<<(uint(a1)%32) + 4
	goto h
C:
	if base.I32_extend16_s(K) < 0 {
		goto a
	}
	n = n + 6
	goto h
D:
	ad = -2
	goto E
F:
	if uint32(a3) <= 1048575 {
		goto aa
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(g)
	if uint32(o) <= uint32(av) {
		goto m
	}
	a4 = b + ad
	if uint32(au) < uint32(a4) {
		goto ab
	}
	a5 = au
ac:
	a6 = (a5+(-5-e))&-2 + 2
	if a6 == 0 {
		goto m
	}
	base.MemoryCopy(m, w, av, a6)
m:
	a7 = o - 2
	goto H
aa:
	bL = g&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bL)
	bM = int32(uint32(j)>>11) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bM)
	v = o
	L = 1
	goto j
ab:
	a5 = a4
	goto ac
G:
	if uint32(w) < uint32(o) {
		goto ad
	}
ae:
	bO = int32(uint32(j)>>11) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bO)
	bP = g&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bP)
	v = o + 2
	L = 1
	goto j
ad:
	ae = o
af:
	af = ae - 2
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bN)
	if uint32(w) < uint32(af) {
		ae = af
		goto af
	}
	goto ae
I:
	if uint32(c) <= uint32(b) {
		goto ag
	}
	ag = v
	ah = b
ah:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bQ)
	a8 = 2
	a9 = ag + a8
	ba = ah + a8
	if uint32(ba) < uint32(c) {
		ag = a9
		ah = ba
		goto ah
	}
	ai = v
	aj = a9
	goto J
ag:
	p = v
	goto b
K:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS+int32(uint32(j)>>6)&67108862))))
	O = bT + g&63
	y = u
	goto f
L:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bU <= g {
		goto ai
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if bW != 0 {
		goto aj
	}
	bc = 2040
ak:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(N+g>>14<<1+bc))))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(N+int32(uint32(g)>>8)&62+bX<<1))))
	be = bd & 65535
	ak = int32(uint32(g) >> 4)
	bf = ak & 31
	if 0 <= bd {
		goto al
	}
	al = 1
	bh = 2
	bi = N + be&32767<<(uint(al)%32) + ak&24<<(uint(al)%32) + int32(uint32(bf)>>(uint(bh)%32))&6
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	bj = ak & 7 << (uint(al) % 32)
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bi+bj)+2)))
	bk = bZ<<(uint(bj+bh)%32)&196608 | b0
am:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	O = bk + g&15
	y = b1
	goto f
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = bV - 2
	y = u
	goto f
aj:
	bc = 128
	goto ak
al:
	bg = 1
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(N+bf<<(uint(bg)%32)+be<<(uint(bg)%32)))))
	bk = bY
	goto am
M:
	bl = am
	goto N
Q:
	bn = 0
	if uint32((i+1024)&65535) < 1026 {
		A = b
		B = c
		C = bn
		D = r
		E = t
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bo == 0 {
		A = b
		B = c
		C = bn
		D = r
		E = t
		goto c
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(i) < uint32(u) {
		goto an
	}
	bp = b6 + (i - u)
ao:
	if uint32(d) < 65536 {
		goto ap
	}
	bq = -4
aq:
	ap = b
	aq = c
	ar = bo + bp&65534
	e = b + bq
	as = base.B2i32(65535 < uint32(d))
	at = t
	goto p
an:
	bp = i
	goto ao
ap:
	bq = -2
	goto aq
R:
	br = 0
	goto S
}
func Fn26216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bO, b, l, C, D, x, bP, j, E, ab, bQ, bR, F, bS, bT, G int32
	var aT, aU, bU, aV, aW, bV, ac, aX, ad, aY, n, e, o, r, bW, c int32
	var bX, aZ, ae, bY, a0, bZ, a1, a2, H, af, a3, s, b0, I, b1, ag int32
	var ah, a4, a5, J, a6, y, t, ai, a7, a8, aj, b2, a9, d, K, ba int32
	var ak, b3, bb, bc, bd, al, b4, be, b5, bf, bg, am, b6, bh, an, bi int32
	var b7, ao, bj, bk, b8, bl, ap, bm, b9, ca, cb, aq, bn, cc, p, bo int32
	var bp, ar, L, as, z, at, A, cd, bq, br, bs, N, O, P, Q, R int32
	var ce, f, q, g, cf, cg, S, ch, au, bt, av, bu, T, ci, cj, U int32
	var V, W, bv, aw, u, ax, ay, az, aA, ck, aB, aC, X, aD, aE, aF int32
	var aG, aH, cl, aI, aJ, aK, Y, aL, aM, aN, aO, aP, B, Z, k, bw int32
	var bx, aQ, by, aR, cm, aS, bz, bA, bB, bC, bD, bE, h, bF, i, cn int32
	var bG, co, bH, cp, bI, cq, bJ, cr, bK, cs, bL, ct, bM, cu, aa, bN int32
	var cv, v, w, cw int32
	_ = cd
	bO = m.G0
	b = bO - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+40))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if bQ == 1 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+52))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(j)+35)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if aY == 0 {
		goto h
	}
	if uint32(l) <= uint32(C) {
		goto h
	}
	L = aY
	as = C
	z = x
	at = ac
t:
	if uint32(D) <= uint32(z) {
		N = L
		O = as
		P = z
		Q = at
		R = 0
		goto e
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	cd = base.B2i32(A&64512 == 56320)
	if A&64512 == 56320 {
		goto u
	}
	bq = L
v:
	if A&64512 == 56320 {
		goto w
	}
	br = 0
x:
	if A&64512 == 56320 {
		goto y
	}
	bs = 12
z:
	N = bq
	O = as
	P = z + br
	Q = at
	R = bs
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ce)+56)) = N
	f = O
	q = P
	g = Q
c:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cf {
		v = f
		w = g
		goto b
	}
	if g&255 == 0 {
		v = f
		w = g
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cg == 0 {
		v = f
		w = g
		goto b
	}
	if uint32(q) < uint32(D) {
		v = f
		w = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if ch != 0 {
		v = f
		w = g
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = q - au
	av = bt >> 1
	if av <= 0 {
		goto A
	}
	bu = 1
	T = av - bu
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(au+T<<(uint(bu)%32)))))
	if ci&64512 != 56320 {
		U = T
		goto f
	}
	if T != 0 {
		goto B
	}
C:
	U = av - 2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	V = 24282548
	W = 1
	bv = b + 12
	aw = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(bv)))
	if aw == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto i
	}
	if uint32(u) < uint32(l) {
		goto D
	}
	aM = V
	aN = u
	aO = W
	aP = ax
j:
	*(*int32)(unsafe.Add(a, uint32(aw))) = aP
	B = aM
	Z = aN
	k = aO
g:
	*(*int32)(unsafe.Add(a, uint32(bv))) = Z
	if 0 < k {
		goto E
	}
F:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = cv
	w = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cw)+52)) = base.I32_extend8_s(w)
G:
	m.G0 = b + 16
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	bR = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = bR
	Fn26356(m, l0, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(E)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bT == 15 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto G
H:
	G = int32(*(*int8)(unsafe.Add(a, uint32(F)+63)))
	if 0 < G {
		goto J
	}
	aV = F
	aW = G
K:
	*(*uint8)(unsafe.Add(a, uint32(j)+63)) = uint8(aW)
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(aV)+63)) = uint8(bV)
	goto I
J:
	if G != 0 {
		goto L
	}
M:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+40))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+63)))
	aV = aU
	aW = bU
	goto K
L:
	aT = 76
	base.MemoryCopy(m, j+aT, F+aT, G)
	goto M
h:
	if uint32(D) <= uint32(x) {
		goto N
	}
	n = x
	e = C
	o = ac
	r = x + 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 65535
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(bW) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	f = e
	q = n
	g = o
	goto c
N:
	f = C
	q = x
	g = ac
	goto c
k:
	ar = n + 2
	if c&63488 != 55296 {
		N = c
		O = e
		P = ar
		Q = o
		R = 10
		goto e
	}
	if c&1024 == 0 {
		L = c
		as = e
		z = ar
		at = o
		goto t
	}
	N = c
	O = e
	P = ar
	Q = o
	R = 12
	goto e
Q:
	f = p
	q = n + 2
	g = ai
	goto c
a:
	bo = 2
	bp = n + bo
	if uint32(bp) < uint32(D) {
		n = bp
		e = p
		o = ai
		r = r + bo
		goto O
	}
	goto Q
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	p = d
	goto a
R:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(aq)+63)))
	cc = bn + 1
	*(*uint8)(unsafe.Add(a, uint32(aq)+63)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(aq+bn+76))) = uint8(K)
	goto l
P:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 31 < uint32(c) {
		goto S
	}
	if int32(1)<<(uint(c)%32)&134266880 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 12
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(bX)+56)) = c
		f = e
		q = n + 2
		g = o
		goto c
	}
S:
	aZ = 1
	ae = 2
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+188))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(a0+int32(uint32(c)>>9)&126))))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+int32(uint32(c)>>(uint(ae)%32))&252+bZ<<(uint(ae)%32))))
	a2 = c & 15
	H = int32(*(*uint16)(unsafe.Add(a, uint32(bY+a1<<5&2097120+a2<<(uint(aZ)%32)))))
	if uint32(H) < 256 {
		goto T
	}
	af = ae
U:
	if int32(uint32(a1)>>(uint(a2)%32))&65536 != 0 {
		goto V
	}
	if base.B2i32(aX == 0)&base.B2i32(uint32((c+1792)&65535) < 59136) != 0 {
		goto m
	}
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	y = af
n:
	if uint32(y-3) < 4294967294 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(y == 1)&base.B2i32(127 < uint32(t)) != 0 {
		goto d
	}
	if y != 2 {
		goto o
	}
	if 23901 < uint32((t+24159)&65534) {
		goto d
	}
	if uint32((t+95)&254) < 94 {
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 65535
	goto k
T:
	af = aZ
	goto U
o:
	if t == 65535 {
		goto k
	}
	ai = base.B2i32(255 < uint32(t))
	if base.I32_extend8_s(o) == ai {
		d = e
		goto p
	}
	if 255 < uint32(t) {
		goto W
	}
	a7 = 15
X:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a7)
	a8 = e + 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		d = a8
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = (r-b2)>>(uint(a9)%32) - a9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj + 4
	d = a8
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(K) <= 255 {
		goto Y
	}
	bc = int32(uint32(K)>>8) ^ -128
	if uint32(d) < uint32(l) {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ao)+63)))
	bk = 1
	b8 = bj + bk
	*(*uint8)(unsafe.Add(a, uint32(ao)+63)) = uint8(b8)
	bl = 76
	*(*uint8)(unsafe.Add(a, uint32(ao+bj+bl))) = uint8(bc)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(ap)+63)))
	b9 = bm + bk
	*(*uint8)(unsafe.Add(a, uint32(ap)+63)) = uint8(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cb = ca ^ 128
	*(*uint8)(unsafe.Add(a, uint32(bm+ap+bl))) = uint8(cb)
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	y = af
	goto n
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+224))
	if a3 == 0 {
		goto d
	}
	s = 0
	b0 = m.G0
	I = b0 - 16
	m.G0 = I
	b1 = Fn26248(m, a3, c, s, s, s, s, I+12, aX, 1)
	a = m.M
	if b1 < 2 {
		J = s
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = int32(uint32(ag)>>24) & 31
	if 3 < uint32(ah) {
		J = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ag & 16777215
	a4 = 0
	if ag < a4 {
		goto aa
	}
	a5 = a4 - ah
ab:
	J = a5
q:
	m.G0 = I + 16
	a6 = J >> 31
	y = J ^ a6 - a6
	goto n
aa:
	a5 = ah
	goto ab
W:
	a7 = 14
	goto X
Y:
	if uint32(l) <= uint32(d) {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	ba = d + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak == 0 {
		p = ba
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = (r-b3)>>(uint(bb)%32) - bb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak + 4
	p = ba
	goto a
Z:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bc)
	bd = d + 1
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al != 0 {
		goto ac
	}
ad:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bf = b5 ^ -128
	if uint32(bd) < uint32(l) {
		goto ae
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(an)+63)))
	b7 = bi + 1
	*(*uint8)(unsafe.Add(a, uint32(an)+63)) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(an+bi+76))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	p = bd
	goto a
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = (r-b4)>>(uint(be)%32) - be
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al + 4
	goto ad
ae:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bf)
	bg = d + 2
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if am == 0 {
		p = bg
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = (r-b6)>>(uint(bh)%32) - bh
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am + 4
	p = bg
	goto a
u:
	bq = A + L<<10 - 56613888
	goto v
w:
	br = 2
	goto x
y:
	bs = 10
	goto z
A:
	U = -1
	goto f
B:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(au+bt-4))))
	if cj&64512 != 55296 {
		U = T
		goto f
	}
	goto C
D:
	aE = V
	aF = W
	aG = u
	aH = ax
af:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(aH))) = U
	aI = 1
	aJ = aF - aI
	aK = aH + 4
	Y = aG + aI
	aL = aE + aI
	if uint32(aF) < 2 {
		aM = aL
		aN = Y
		aO = aJ
		aP = aK
		goto j
	}
	if uint32(Y) < uint32(l) {
		aE = aL
		aF = aJ
		aG = Y
		aH = aK
		goto af
	}
	aM = aL
	aN = Y
	aO = aJ
	aP = aK
	goto j
i:
	if uint32(l) <= uint32(u) {
		goto ag
	}
	ay = V
	az = W
	aA = u
ah:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ck)
	aB = 1
	aC = az - aB
	X = aA + aB
	aD = ay + aB
	if uint32(az) < 2 {
		B = aD
		Z = X
		k = aC
		goto g
	}
	if uint32(X) < uint32(l) {
		ay = aD
		az = aC
		aA = X
		goto ah
	}
	B = aD
	Z = X
	k = aC
	goto g
ag:
	B = V
	Z = u
	k = W
	goto g
E:
	if S == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(S)+63)) = uint8(k)
	bw = S + 76
	bx = k & 7
	if bx == 0 {
		goto ai
	}
	aQ = B
	by = bx
	aR = bw
aj:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cm)
	aS = 1
	bz = aR + aS
	bA = aQ + aS
	bB = by - aS
	if bB != 0 {
		aQ = bA
		by = bB
		aR = bz
		goto aj
	}
	bC = bA
	bD = bz
	bE = k & -8
ak:
	if uint32(k) < 8 {
		goto r
	}
	h = bC
	bF = bE + 8
	i = bD
al:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cn)
	bG = 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h+bG))))
	*(*uint8)(unsafe.Add(a, uint32(i+bG))) = uint8(co)
	bH = 2
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h+bH))))
	*(*uint8)(unsafe.Add(a, uint32(i+bH))) = uint8(cp)
	bI = 3
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(h+bI))))
	*(*uint8)(unsafe.Add(a, uint32(i+bI))) = uint8(cq)
	bJ = 4
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(i+bJ))) = uint8(cr)
	bK = 5
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(h+bK))))
	*(*uint8)(unsafe.Add(a, uint32(i+bK))) = uint8(cs)
	bL = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(h+bL))))
	*(*uint8)(unsafe.Add(a, uint32(i+bL))) = uint8(ct)
	bM = 7
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(h+bM))))
	*(*uint8)(unsafe.Add(a, uint32(i+bM))) = uint8(cu)
	aa = 8
	bN = bF - aa
	if aa < bN {
		h = h + aa
		bF = bN
		i = i + aa
		goto al
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto F
ai:
	bC = B
	bD = bw
	bE = k
	goto ak
}
func Fn26321(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, c, aB, aC, aD, O, aE, g, bI, aF, aG, aH, aI, ae, t, e int32
	var j, af, ag, P, ah, aJ, aK, aL, ai, Q, A, u, B, C, D, aj int32
	var aM, ak, al, aN, aO, R, S, T, U, k, am, V, an, W, bJ, X int32
	var ao, Y, aP, aQ, ap, aR, aS, aT, aU, aV, aW, aX, l, n, aY, aZ int32
	var aq, E, Z, aa, d, o, f, F, b, p, h, q, a0, v, i, r int32
	var a1, ab, G, a2, a3, s, a4, H, w, a5, a6, ar, a7, a8, I, bK int32
	var as, a9, at, au, ba, bb, bc, bd, ac, bL, be, bf, bM, bg, bh, bi int32
	var bj, bk, ad, bl, bm, av, bn, aw, J, bN, bo, bp, bO, bq, br, bs int32
	var bt, bu, ax, ay, az, x, y, K, L, z, N, bP, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	aA = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = c + 37
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aC != 0 {
		goto t
	}
	aD = 64
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+36)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = aG & 3
	if aH == 0 {
		goto f
	}
	if aF <= 0 {
		goto f
	}
	if uint32(aE) < uint32(O) {
		goto v
	}
f:
	aI = 0
w:
	ae = aI
	t = bI
	e = aE
	j = aD
	af = aA
	ag = aH
	P = aF
	ah = aA
	aJ = O
	aK = aG
g:
	if ae == 0 {
		goto x
	}
	k = t
	am = ag
	V = P
	an = aK >> 2
y:
	if uint32(g) <= uint32(k) {
		x = k
		y = e
		K = j
		L = am
		z = V
		N = an
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(aB+base.I32_extend8_s(V)))) = uint8(W)
	if uint32(W) <= 32 {
		goto z
	}
	X = W - 13
A:
	ao = am - 1
	switch ao {
	case 0:
		Y = X
		goto h
	case 1:
		goto B
	default:
	}
	Y = X * 59049
h:
	aP = V + 1
	if Y < 0 {
		goto C
	}
	aQ = k + 1
	ap = Y + an
	if ao != 0 {
		k = aQ
		am = ao
		V = aP
		an = ap
		goto y
	}
	aR = 0
	aS = j + ap
	if 1114111 < uint32(aS) {
		goto D
	}
	aT = 1
	aU = aQ
	aV = e
	aW = j
	aX = aS
	l = 0
	n = aR
	aY = ap
	aZ = e
E:
	aq = aT
	E = aU
	Z = aV
	aa = aW
	d = aX
	o = aY
	f = aZ
i:
	if aq == 0 {
		goto F
	}
	if 4294924444 <= uint32(d-55204) {
		goto G
	}
	aw = d&2147483520 | 64
	if 65535 < uint32(d) {
		goto H
	}
	J = aw
b:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(d)
	bt = f + 2
	bu = J
I:
	aq = 0
	Z = bt
	aa = bu
	goto i
t:
	aD = aC
	goto u
v:
	aI = 1
	goto w
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bE
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bA
	bE = by
	bF = bz
	bG = bC
	bH = bD<<2 | bB
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 64
	bE = bv
	bF = bw
	bG = bx
	bH = 0
	goto j
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bP != 12 {
		by = x
		bz = y
		bA = K
		bB = L
		bC = z
		bD = N
		goto k
	}
	bv = x
	bw = y
	bx = z
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	bv = ax
	bw = ay
	bx = az
	goto l
d:
	goto J
x:
	aL = (aJ - e) >> 1
	ai = g - t
	if aL < ai {
		goto K
	}
	Q = ai
L:
	if Q <= 0 {
		R = t
		S = e
		T = j
		U = Q
		goto e
	}
	A = t
	u = e
	B = j
	C = Q
M:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 0 <= base.I32_extend8_s(D-80) {
		goto N
	}
	if 32 < uint32(D) {
		R = A
		S = u
		T = B
		U = C
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(D)
	if D != 32 {
		goto O
	}
	aM = B
P:
	ak = aM
Q:
	al = 1
	aN = A + al
	aO = u + 2
	if al < C {
		A = aN
		u = aO
		B = ak
		C = C - al
		goto M
	}
	R = aN
	S = aO
	T = ak
	U = 0
e:
	aT = 0
	aU = R
	aV = S
	aW = T
	aX = af
	l = U
	n = P
	aY = ai
	aZ = ah
	goto E
K:
	Q = aL
	goto L
N:
	aj = D + B - 144
	if 12287 < aj {
		R = A
		S = u
		T = B
		U = C
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aj)
	ak = aj&-128 | 64
	goto Q
O:
	aM = 64
	goto P
D:
	ax = k + 1
	ay = e
	az = aR
	goto d
C:
	ax = k + 1
	ay = e
	az = aP
	goto d
z:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[150]))))
	X = bJ
	goto A
B:
	Y = X * 243
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	by = bq
	bz = br
	bA = bs
	bB = l
	bC = n
	bD = o
	goto k
F:
	if uint32(g) <= uint32(E) {
		x = E
		y = Z
		K = aa
		L = l
		z = n
		N = o
		goto a
	}
	F = E
	b = Z
	p = aa
R:
	if uint32(O) <= uint32(b) {
		bq = F
		br = b
		bs = p
		goto m
	}
	h = F + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if base.I32_extend8_s(q-80) < 0 {
		goto S
	}
	a6 = q
	ar = h
	a7 = p
	a8 = p - 144
T:
	I = a8 + a6&255
	if 12287 < I {
		goto U
	}
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(I)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = 0
	t = ar
	e = b + 2
	j = I&-128 | 64
	af = I
	ag = l
	P = n
	ah = f
	aJ = bK
	goto g
V:
	x = ad
	y = bn
	K = av
	L = l
	z = n
	N = o
	goto a
n:
	bm = bk & 255
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bm)
	if bm != 32 {
		goto W
	}
	av = bl
X:
	bn = b + 2
	if uint32(ad) < uint32(g) {
		F = ad
		b = bn
		p = av
		goto R
	}
	goto V
o:
	aq = 1
	E = bg
	Z = b
	aa = bh
	d = bi
	o = bj
	f = b
	goto i
p:
	ba = as & 255
	if 143 < uint32(ba) {
		goto Y
	}
	bb = -19504
Z:
	bc = ba*243 + bb
	bd = a9 + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if 33 <= uint32(ac) {
		goto aa
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[150]))))
	if int64(1)<<(uint(base.I64_extend_i32_u(ac))%64)&4496359297 != 0 {
		goto q
	}
	be = bL
ab:
	bf = at + bc + be
	if 1114112 <= uint32(bf) {
		goto q
	}
	bg = bd
	bh = at
	bi = bf
	bj = bc
	goto o
S:
	a0 = q & 255
	if uint32(a0) < 33 {
		goto ac
	}
	if 213 < uint32((q-37)&255) {
		goto r
	}
	if uint32(g) <= uint32(h) {
		goto r
	}
	as = q
	a9 = F
	at = p
	au = h
	goto p
ac:
	bk = q
	ad = h
	bl = p
	goto n
r:
	if a0 != 255 {
		goto ad
	}
	v = 64
	if uint32(g) <= uint32(h) {
		goto ae
	}
	i = h
af:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 0 <= base.I32_extend8_s(r-80) {
		goto ag
	}
	a1 = r & 255
	if uint32(a1) <= 32 {
		goto ah
	}
	ab = i + 1
	if 213 < uint32((r-37)&255) {
		goto s
	}
	if uint32(g) <= uint32(ab) {
		goto s
	}
	as = r
	a9 = i
	at = v
	au = i + 1
	goto p
ad:
	G = q
	a2 = p
	a3 = h
ai:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(G)
	s = G & 255
	if 80 <= uint32(s) {
		goto aj
	}
	if 37 <= uint32(s) {
		goto ak
	}
	if G&255 == 33 {
		H = -14536567
		w = 3
		goto c
	}
	a4 = s*59049 - 2195326
al:
	H = a4
	w = 2
c:
	a5 = 1
	ae = a5
	t = a3
	e = b
	j = a2
	af = d
	ag = w
	P = a5
	ah = f
	aK = w | H<<2
	goto g
ae:
	x = h
	y = b
	K = v
	L = l
	z = n
	N = o
	goto a
am:
	G = r
	a2 = v
	a3 = i + 1
	goto ai
ag:
	a6 = r
	ar = i + 1
	a7 = v
	a8 = -80
	goto T
ah:
	bk = r
	ad = i + 1
	bl = v
	goto n
s:
	if a1 != 255 {
		goto am
	}
	if uint32(g) <= uint32(ab) {
		x = ab
		y = b
		K = v
		L = l
		z = n
		N = o
		goto a
	}
	i = ab
	goto af
aj:
	if uint32(s) <= 250 {
		goto an
	}
	if G&255 == 254 {
		H = 187660
		w = 3
		goto c
	}
	a4 = s*59049 - 14810786
	goto al
an:
	H = s*243 - 50480
	w = 1
	goto c
ak:
	H = s*243 - 19504
	w = 1
	goto c
U:
	bg = ar
	bh = a7
	bi = I
	bj = o
	goto o
Y:
	bb = -50480
	goto Z
q:
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(as)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(bM)
	ax = bd
	ay = b
	az = 2
	goto d
aa:
	be = ac - 13
	goto ab
W:
	av = 64
	goto X
H:
	bN = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bN)
	bo = d&1023 | -9216
	bp = f + 2
	if uint32(bp) < uint32(O) {
		goto ao
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(bO)
	*(*uint16)(unsafe.Add(a, uint32(c)+116)) = uint16(bo)
	bq = E
	br = bp
	bs = aw
	goto m
G:
	if uint32(d) < 12448 {
		J = 12400
		goto b
	}
	if uint32(d-19968) < 20902 {
		J = 30481
		goto b
	}
	if 44031 < uint32(d) {
		J = 49617
		goto b
	}
	J = d&65408 | 64
	goto b
ao:
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bo)
	bt = f + 4
	bu = aw
	goto I
}
