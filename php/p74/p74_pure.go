//go:build !arm64 && !amd64

package p74

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p73"
	"unsafe"
)

func Fn989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, aI, aJ, J, aK, aL, aM, c, aN, aO, aP, aQ, K, L, d, aR int32
	var N, O, aS, aT, aU, i, aV, P, Q, aW, aX, aY, j, aZ, k, a0 int32
	var R, a1, a2, a3, l, a4, a5, e, a6, S, T, a7, a8, a9, n, ba int32
	var U, V, bb, bc, bd, o, be, p, bf, W, bg, bh, bi, q, bj, bk int32
	var X, f, bl, Y, Z, bm, bn, bo, r, bp, aa, ab, bq, br, bs, s int32
	var bt, t, bu, ac, bv, bw, bx, u, by, bz, bA, ad, ae, bB, bC, bD int32
	var v, bE, af, ag, bF, bG, bH, w, bI, bJ, ah, ai, bK, bL, bM, x int32
	var bN, aj, ak, bO, bP, bQ, y, bR, bS, al, am, bT, bU, bV, z, bW int32
	var an, ao, bX, bY, bZ, A, b0, b1, ap, aq, b2, b3, b4, B, b5, ar int32
	var as, b6, b7, b8, C, b9, ca, at, au, cb, cc, cd, D, ce, av, aw int32
	var cf, cg, ch, E, ci, cj, ax, ay, ck, cl, cm, F, cn, az, aA, co int32
	var cp, cq, G, cr, cs, aB, aC, ct, cu, cv, H, cw, aD, aE, cx, cy int32
	var cz, I, cA, cB, aF, cC, cD, cE, g, cF, cG, cH, cI, cJ, aG, cK int32
	var cL, cM, h, cN, cO, cP, cQ, aH, cR int32
	var cS, cT, cU int64
	b = 25639280
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0-31))))
	if aJ != 0 {
		goto o
	}
p:
	K = l0 - 496
	L = l0 - 488
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	if d == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != 0 {
		goto q
	}
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	if Q == aW {
		goto s
	}
	j = Q
t:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aZ + 16
c:
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+41)))
	if a0 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if R == a1 {
		goto u
	}
	l = R
v:
	cS = *(*int64)(unsafe.Add(a, uint32(k)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(l))) = cS
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = a5 + 16
b:
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	if e == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a6 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S != 0 {
		goto w
	}
x:
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if U == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	if V == bb {
		goto y
	}
	o = V
z:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = be + 16
e:
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+49)))
	if bf == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	if W == bg {
		goto A
	}
	q = W
B:
	cT = *(*int64)(unsafe.Add(a, uint32(p)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+48))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(q))) = cT
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bk + 16
d:
	X = l0 - 492
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	if f == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Y != 0 {
		goto C
	}
D:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aa == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	if ab == bq {
		goto E
	}
	s = ab
F:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bt + 16
g:
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+49)))
	if bu == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac == bv {
		goto G
	}
	u = ac
H:
	cU = *(*int64)(unsafe.Add(a, uint32(t)+40))
	by = *(*int32)(unsafe.Add(a, uint32(t)+48))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(u))) = cU
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bz + 16
f:
	bA = *(*int32)(unsafe.Add(a, uint32(l0-464)))
	if bA == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0-452)))
	if ad != 0 {
		goto I
	}
J:
	af = *(*int32)(unsafe.Add(a, uint32(l0-448)))
	if af == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	if ag == bF {
		goto K
	}
	w = ag
L:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bI + 16
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0-444)))
	if bJ == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0-432)))
	if ah != 0 {
		goto M
	}
N:
	aj = *(*int32)(unsafe.Add(a, uint32(l0-428)))
	if aj == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak == bO {
		goto O
	}
	y = ak
P:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bR + 16
i:
	bS = *(*int32)(unsafe.Add(a, uint32(l0-424)))
	if bS == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0-412)))
	if al != 0 {
		goto Q
	}
R:
	an = *(*int32)(unsafe.Add(a, uint32(l0-408)))
	if an == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	if ao == bX {
		goto S
	}
	A = ao
T:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b0 + 16
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0-404)))
	if b1 == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0-392)))
	if ap != 0 {
		goto U
	}
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l0-388)))
	if ar == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	if as == b6 {
		goto W
	}
	C = as
X:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b9 + 16
k:
	ca = *(*int32)(unsafe.Add(a, uint32(l0-384)))
	if ca == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0-372)))
	if at != 0 {
		goto Y
	}
Z:
	av = *(*int32)(unsafe.Add(a, uint32(l0-368)))
	if av == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
	if aw == cf {
		goto aa
	}
	E = aw
ab:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ci + 16
l:
	cj = *(*int32)(unsafe.Add(a, uint32(l0-364)))
	if cj == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0-352)))
	if ax != 0 {
		goto ac
	}
ad:
	az = *(*int32)(unsafe.Add(a, uint32(l0-348)))
	if az == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	if aA == co {
		goto ae
	}
	G = aA
af:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cr + 16
m:
	cs = *(*int32)(unsafe.Add(a, uint32(l0-344)))
	if cs == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0-332)))
	if aB != 0 {
		goto ag
	}
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(l0-328)))
	if aD == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE == cx {
		goto ai
	}
	I = aE
aj:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(I))) = aD
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cA + 16
n:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0-471))))
	if cB != 0 {
		goto ak
	}
al:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0-15))))
	if cJ != 0 {
		goto am
	}
an:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (cR - aH) >> 4
	return 0
o:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	if J == aK {
		goto ao
	}
	c = J
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(l0-36)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aQ + 16
	goto p
ao:
	Fn11225(m, b)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		aM = *(*int32)(unsafe.Add(a, _consts[1]))
		c = aM
		goto ap
	}
a:
	return 0
q:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	if O == aS {
		goto aq
	}
	i = O
ar:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aV + 16
	goto r
aq:
	Fn11225(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aU
	goto ar
s:
	Fn11225(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aY
	goto t
u:
	Fn11225(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	l = a3
	goto v
w:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	if T == a7 {
		goto as
	}
	n = T
at:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ba + 16
	goto x
as:
	Fn11225(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	n = a9
	goto at
y:
	Fn11225(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	o = bd
	goto z
A:
	Fn11225(m, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	q = bi
	goto B
C:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	if Z == bm {
		goto au
	}
	r = Z
av:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bp + 16
	goto D
au:
	Fn11225(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	r = bo
	goto av
E:
	Fn11225(m, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	s = bs
	goto F
G:
	Fn11225(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	u = bx
	goto H
I:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	if ae == bB {
		goto aw
	}
	v = ae
ax:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bE + 16
	goto J
aw:
	Fn11225(m, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bD
	goto ax
K:
	Fn11225(m, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	w = bH
	goto L
M:
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = *(*int32)(unsafe.Add(a, _consts[2]))
	if ai == bK {
		goto ay
	}
	x = ai
az:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bN + 16
	goto N
ay:
	Fn11225(m, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	x = bM
	goto az
O:
	Fn11225(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	y = bQ
	goto P
Q:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*int32)(unsafe.Add(a, _consts[2]))
	if am == bT {
		goto aA
	}
	z = am
aB:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bW + 16
	goto R
aA:
	Fn11225(m, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	z = bV
	goto aB
S:
	Fn11225(m, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	A = bZ
	goto T
U:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if aq == b2 {
		goto aC
	}
	B = aq
aD:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b5 + 16
	goto V
aC:
	Fn11225(m, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	B = b4
	goto aD
W:
	Fn11225(m, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	C = b8
	goto X
Y:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	if au == cb {
		goto aE
	}
	D = au
aF:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ce + 16
	goto Z
aE:
	Fn11225(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	D = cd
	goto aF
aa:
	Fn11225(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	E = ch
	goto ab
ac:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	ck = *(*int32)(unsafe.Add(a, _consts[2]))
	if ay == ck {
		goto aG
	}
	F = ay
aH:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cn + 16
	goto ad
aG:
	Fn11225(m, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	F = cm
	goto aH
ae:
	Fn11225(m, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	G = cq
	goto af
ag:
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*int32)(unsafe.Add(a, _consts[2]))
	if aC == ct {
		goto aI
	}
	H = aC
aJ:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(H))) = aB
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cw + 16
	goto ah
aI:
	Fn11225(m, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	H = cv
	goto aJ
ai:
	Fn11225(m, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	I = cz
	goto aj
ak:
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = *(*int32)(unsafe.Add(a, _consts[2]))
	if aF == cC {
		goto aK
	}
	g = aF
aL:
	cF = *(*int32)(unsafe.Add(a, uint32(l0-476)))
	cG = *(*int32)(unsafe.Add(a, uint32(l0-480)))
	cH = *(*int32)(unsafe.Add(a, uint32(l0-472)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cI + 16
	goto al
aK:
	Fn11225(m, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	g = cE
	goto aL
am:
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	if aG == cK {
		goto aM
	}
	h = aG
aN:
	cN = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cQ + 16
	goto an
aM:
	Fn11225(m, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	h = cM
	goto aN
}
func Fn1309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, aM, b, aN, aO, aP, V, aQ, aR, W, aS, D, aT, aU, aV, aW int32
	var aX, w, aY, X, E, Y, F, Z, aZ, f, a0, G, a1, aa, ab, ac int32
	var ad, a2, a3, a4, h, a5, a6, a7, ae, a8, a9, i, ba, af, H, ag int32
	var bb, d, I, bc, ah, ai, aj, ak, J, bd, be, al, bf, o, k, c int32
	var bg, bh, bi, am, x, K, bj, an, bk, bl, bm, ao, ap, bn, bo, y int32
	var bp, aq, bq, br, bs, bt, bu, bv, l, bw, ar, as, bx, L, by, bz int32
	var bA, bB, p, bC, bD, bE, bF, at, N, bG, au, q, bH, bI, bJ, av int32
	var z, bK, bL, bM, bN, bO, bP, aw, bQ, ax, bR, bS, bT, bU, ay, g int32
	var bV, az, aA, O, n, P, r, aB, Q, aC, aD, A, B, aE, aF, bW int32
	var R, bX, bY, bZ, aG, b0, aH, b1, b2, b3, e, b4, b5, b6, b7, b8 int32
	var S, b9, s, ca, cb, aI, cc, cd, ce, cf, cg, T, ch, aJ, ci, cj int32
	var ck, cl, U, cm, cn, co, cp, cq, t, cr, cs, aK, ct int32
	var aL, j, u, v int64
	_, _, _, _, _ = a8, bE, cd, cn, cp
	C = 0
	aM = m.G0
	b = aM - 24832
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 24816
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 24828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 24820
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 24812
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 24824
	aO = Fn9565(m, aN, 9289116, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == -1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	aQ = Fn28030(m, V, 9211289)
	a = m.M
	if aQ != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if W&2147409887 != 0 {
		goto r
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4294967297
	aT = int32(uint32(W)>>13) & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = D
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aL
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))))
	if aU&32 != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	if base.B2i32(aV == 179) == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 716
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 715
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b + 24776
	w = 20866056
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(aY)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	X = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8388673
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 4272
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 20656
	E = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if E != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	a3 = Fn375(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = Fn9269(m, a2, 8992232, 8, b+76, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if h == 0 {
		goto w
	}
	if E != 0 {
		o = C
		goto d
	}
	i = Fn412(m, h)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if i == 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = 0
	if af == H {
		d = H
		goto j
	}
	ag = Fn2994(m, 20866448, i+16, af)
	a = m.M
	if ag == 0 {
		d = H
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	d = bb
j:
	if d != 0 {
		goto y
	}
z:
	J = base.B2i32(d == 0)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bd&64 != 0 {
		o = J
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	al = be - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		o = J
		goto d
	}
	Fn9443(m, i)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = J
d:
	k = 0
	c = Fn3345(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if c == 0 {
		e = k
		goto c
	}
	bh = Fn3346(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		e = k
		goto c
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	x = *(*int32)(unsafe.Add(a, uint32(c)+108))
	K = Fn9240(m, h, b+20656, 4096)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	if 0 < K {
		goto A
	}
B:
	bs = Fn1306(m, b+24756, c, x, b+80, b+72, b+68)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		e = k
		goto c
	}
	bu = Fn3347(m, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		e = k
		goto c
	}
	l = Fn1571(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	as = Fn1326(m, c, b+56, int32(uint32(ar&65536)>>16), int32(uint32(ar^-1)>>31), l)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(L)+43)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = uint8(by)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(L)+44)))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = uint16(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bB
	if as != 0 {
		goto C
	}
	bE = Fn3344(m, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if bG&8192 == N {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if au == 0 {
		z = N
		goto l
	}
	q = au
D:
	bH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bH != 1 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bJ = Fn28015(m, bI, 8709582)
	a = m.M
	if bJ != 0 {
		goto m
	}
	z = q
l:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))))
	if bK == 0 {
		goto E
	}
F:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))))
	if bM == 0 {
		goto G
	}
H:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))))
	if bO != 0 {
		goto k
	}
	Fn1307(m, at, 8709582)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aw != 0 {
		goto I
	}
	ax = 9165880
J:
	bR = Fn12689(m, ax)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bT)+60)) = bR
	bU = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if bU != 25493460 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto n
	}
	g = Fn12583(m, ay+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if g == 0 {
		e = l
		goto c
	}
	az = 9214212
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aA == 0 {
		goto K
	}
	O = g + 1
	n = az
	P = 5
	r = aA
L:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if r != aB {
		A = n
		B = r
		goto f
	}
	if aB == 0 {
		A = n
		B = r
		goto f
	}
	if P == 0 {
		A = n
		B = r
		goto f
	}
	Q = 1
	aC = n + Q
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aD != 0 {
		O = O + Q
		n = aC
		P = P - Q
		r = aD
		goto L
	}
	A = aC
	B = 0
f:
	aE = A
	aF = B
M:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF-bW == 0 {
		goto N
	}
	R = Fn12689(m, 9215624)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if R == 0 {
		goto O
	}
	aG = Fn12703(m, R, g)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	if aG != 0 {
		goto P
	}
	m.T0[aH].(func(*base.Module, int32))(m, R)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[b2].(func(*base.Module, int32))(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e = l
c:
	Fn1206(m, 11, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	U = e
Q:
	if U != 0 {
		goto R
	}
o:
	cn = Fn3344(m, c)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn9235(m, h, 3)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cr&64 != 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = cs - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto b
	}
	Fn9443(m, t)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
b:
	m.G0 = b + 24832
	return
a:
	return
q:
	Fn9538(m, 1, 8541939, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
r:
	Fn9538(m, 2, 9246377, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
s:
	aW = *(*int32)(unsafe.Add(a, _consts[20]))
	aX = *(*int32)(unsafe.Add(a, _consts[21]))
	if (aW|aX)&2 == 0 {
		goto i
	}
	goto t
u:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	F = 0
	if Y == F {
		f = F
		goto p
	}
	Z = Fn2994(m, 20866448, E, Y)
	a = m.M
	if Z == 0 {
		f = F
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = aZ
p:
	if f == 0 {
		goto S
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 9907408
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = base.B2i32(f == G)
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(a1)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aa
	if f == G {
		goto T
	}
	ab = aa
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ab
	ac = b + 4272
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	if f == G {
		goto V
	}
	ad = ac
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ad
	goto v
S:
	Fn9538(m, 3, 8762934, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
T:
	ab = b + 20656
	goto U
V:
	ad = 0
	goto W
w:
	a6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	ae = 0
	a8 = Fn10008(m, ae, ae, 9265817, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
x:
	o = 1
	goto d
y:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 9907408
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bc = base.B2i32(d == I)
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(bc)
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	if d == I {
		goto X
	}
	ai = ah
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ai
	aj = b + 4272
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	if d == I {
		goto Z
	}
	ak = aj
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ak
	goto z
X:
	ai = b + 20656
	goto Y
Z:
	ak = 0
	goto aa
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b9)+72)) = S
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto h
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ca&64 != 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = cb - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto h
	}
	Fn9443(m, s)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
h:
	cd = Fn9235(m, h, 3)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, _consts[26]))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = Fn1545(m, l1, cf, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 9928960
	ci = 2
	*(*uint8)(unsafe.Add(a, uint32(aJ)+24)) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(cj+25))) = uint8(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = l
	goto b
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	b7 = Fn12689(m, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	S = b7
	goto g
P:
	m.T0[aH].(func(*base.Module, int32))(m, g)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	S = aG
	goto g
A:
	an = b + 20656
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	if o != 0 {
		goto ab
	}
	ao = an
	ap = K
ac:
	bn = Fn1305(m, b+24756, c, x, b+60, ap+ao, b+80, b+72, b+68)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		e = k
		goto c
	}
ad:
	y = Fn9240(m, h, b+20656, 4096)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if y <= 0 {
		goto ae
	}
	aq = b + 20656
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	bq = Fn1305(m, b+24756, c, x, b+60, aq+y, b+80, b+72, b+68)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	e = k
	goto c
ab:
	Fn1304(m, b+60, b - -64, b+80, b+24776)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ao = bl
	ap = bm
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	goto B
C:
	switch as - 1 {
	case 0:
		p = 8544538
		goto e
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	default:
	}
	p = 8590136
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	bC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	Fn379(m, 0, 8566764, b+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	U = l
	goto Q
ah:
	p = 8397351
	goto e
ag:
	p = 8424297
	goto e
af:
	p = 8754542
	goto e
ai:
	z = N
	goto l
m:
	av = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if av != 0 {
		q = av
		goto D
	}
	goto ai
E:
	Fn1307(m, z, 8949749)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto F
G:
	Fn1307(m, z, 8411944)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto H
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	ax = bQ
	goto J
K:
	aE = az
	aF = 0
	goto M
N:
	S = g
	goto g
O:
	bY = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[bY].(func(*base.Module, int32))(m, g)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	e = l
	goto c
R:
	Fn1574(m, U)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b8, b, h, b9, ca, c, cb, ay, cc, cd, ce, cf, cg, az, ch, aA int32
	var aB, A, aC, B, aD, i, C, aE, aF, ci, D, cj, ck, j, aG, E int32
	var aH, aI, cl, F, G, aJ, H, cm, cn, co, aK, cp, aL, aM, k, cq int32
	var aN, I, cr, cs, ct, aO, cu, aP, aQ, cv, cw, cx, cy, cz, cA, aR int32
	var cB, aS, cC, cD, l, cE, aT, aU, cF, cG, cH, aV, cI, aW, aX, aY int32
	var cJ, cK, n, aZ, a0, J, cL, cM, cN, a1, cO, a2, a3, a4, cP, cQ int32
	var K, a5, L, a6, o, N, a7, a8, cR, O, cS, cT, p, a9, P, ba int32
	var bb, cU, Q, R, bc, S, cV, cW, cX, bd, cY, be, bf, bg, q, cZ int32
	var bh, r, c0, c1, c2, bi, c3, bj, bk, c4, bl, bm, T, bn, U, c5 int32
	var c6, c7, bo, c8, bp, bq, br, c9, da, db, d, dc, V, bs, W, dd int32
	var X, de, df, bt, dg, s, Y, bu, e, t, Z, bv, aa, dh, ab, di int32
	var dj, bw, dk, bx, by, bz, bA, ac, dl, dm, bB, dn, bC, u, do, bD int32
	var ad, ae, dp, af, dq, dr, bE, ds, bF, bG, bH, dt, bI, v, ag, du int32
	var w, dv, dw, dx, bJ, dy, bK, bL, dz, bM, bN, ah, bO, ai, dA, dB int32
	var dC, bP, dD, aj, bQ, bR, f, dE, ak, bS, al, dF, am, dG, dH, bT int32
	var dI, x, bU, an, g, y, ao, bV, ap, dJ, aq, dK, dL, bW, dM, bX int32
	var bY, bZ, b0, ar, dN, dO, b1, dP, b2, z, dQ, b3, as, at, dR, au int32
	var dS, dT, b4, dU, b5, av, b6, dV, b7, aw, ax, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b9, cf, cn, cs, cC, cG, cM, cW, c1, c6, de, di, dq, dw, dB, dG
	_, _ = dK, dS
	b8 = m.G0
	b = b8 - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	h = 12
	b9 = Fn11745(m, l0, h, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = c + cb
	cc = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = cc
	dX = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 12
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cd {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cw < 0 {
		goto i
	}
	aU = 15
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cF) <= uint32(aU) {
		goto j
	}
	aW = c
	aX = h
k:
	aY = aX + aW
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(aY)+18)) = uint8(cJ)
	cK = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(cK)
	n = aU
	aZ = l1 + 4
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = n
	J = n + 7
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cL) <= uint32(J) {
		goto m
	}
	a2 = a0
	a3 = n
n:
	a4 = a2 + a3
	cP = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(a4)+19)) = cP
	cQ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = cQ
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
	a5 = b + 31
	L = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if L < 0 {
		goto o
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(cT)
	p = L
	a9 = a5
p:
	P = a9 - 1
	ba = 10
	bb = base.I32_div_u_s(p, ba)
	cU = p - bb*ba | 48
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cU)
	if 9 < uint32(p) {
		p = bb
		a9 = P
		goto p
	}
	Q = P
q:
	R = a5 - Q
	bc = *(*int32)(unsafe.Add(a, uint32(K)+12))
	S = R + bc
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cV) <= uint32(S) {
		goto r
	}
	be = bc
	bf = K
s:
	if R != 0 {
		goto t
	}
u:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = S
	q = bg
v:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if cZ == 0 {
		v = q
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bh + 2
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c0) <= uint32(r) {
		goto x
	}
	bj = q
	bk = bh
y:
	c4 = 8236
	*(*uint16)(unsafe.Add(a, uint32(bk+bj)+16)) = uint16(c4)
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = r
	bm = bl
	T = r
	bn = l1 + 8
z:
	U = T + 7
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c5) <= uint32(U) {
		goto A
	}
	bp = bm
	bq = T
B:
	br = bp + bq
	c9 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(br)+19)) = c9
	da = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = U
	d = Fn2370(m, bn, -1, b)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if d == 0 {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto D
	}
	ab = t
E:
	di = Fn11745(m, l0, ab, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = ab
	by = bw
	bz = dk
F:
	if t != 0 {
		goto G
	}
H:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bx
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dl&64 != 0 {
		u = ac
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = dm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		u = ac
		goto b
	}
	Fn9443(m, d)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bC != 0 {
		u = bC
		goto b
	}
	af = 1
I:
	dq = Fn11745(m, l0, af, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = bE
	bG = ds
	bH = af
J:
	dt = 34
	*(*uint8)(unsafe.Add(a, uint32(bF+bG)+16)) = uint8(dt)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bH
	v = bI
w:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+12))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+40)))
	if du == 0 {
		aw = v
		ax = ag
		goto d
	}
	w = ag + 2
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dv) <= uint32(w) {
		goto K
	}
	bK = v
	bL = ag
L:
	dz = 8236
	*(*uint16)(unsafe.Add(a, uint32(bK+bL)+16)) = uint16(dz)
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = w
	bN = bM
	ah = w
	bO = l1 + 40
M:
	ai = ah + 14
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dA) <= uint32(ai) {
		goto N
	}
	aj = bN
	bQ = ah
O:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	bR = aj + bQ
	d7 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(bR)+22)) = d7
	d8 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(bR)+16)) = d8
	f = Fn2370(m, bO, -1, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if f == 0 {
		goto P
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 0 {
		goto Q
	}
	aq = y
R:
	dK = Fn11745(m, l0, aq, 0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = dM
	bY = aq
	bZ = bW
S:
	if y != 0 {
		goto T
	}
U:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bY
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dN&64 != 0 {
		z = ar
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = dO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		z = ar
		goto c
	}
	Fn9443(m, f)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b2 != 0 {
		z = b2
		goto c
	}
	au = 1
V:
	dS = Fn11745(m, l0, au, 0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = b4
	av = au
	b6 = dU
W:
	dV = 34
	*(*uint8)(unsafe.Add(a, uint32(b5+b6)+16)) = uint8(dV)
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = av
	aw = b7
	ax = av
d:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+ax)+16)) = uint8(dW)
	m.G0 = b + 32
	return
a:
	return
h:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ce) <= 20 {
		goto X
	}
	aA = c
	aB = h
Y:
	*(*int64)(unsafe.Add(a, uint32(aB+aA)+16)) = 2334393380926156399
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 20
	aC = b + 31
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B < 0 {
		goto Z
	}
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ck)
	j = B
	aG = aC
aa:
	E = aG - 1
	aH = 10
	aI = base.I32_div_u_s(j, aH)
	cl = j - aI*aH | 48
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cl)
	if 9 < uint32(j) {
		j = aI
		aG = E
		goto aa
	}
	F = E
ab:
	G = aC - F
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	H = G + aJ
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cm) <= uint32(H) {
		goto ac
	}
	aL = aJ
	aM = A
ad:
	if G != 0 {
		goto ae
	}
af:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cq < 0 {
		q = k
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	I = aN + 2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cr) <= uint32(I) {
		goto ag
	}
	aP = k
	aQ = aN
ah:
	cv = 8236
	*(*uint16)(unsafe.Add(a, uint32(aQ+aP)+16)) = uint16(cv)
	n = I
	aZ = l1 + 4
	goto l
X:
	cf = Fn11745(m, l0, 20, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = az
	aB = ch
	goto Y
Z:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	i = aD - B
	C = b + 30
ai:
	aE = 10
	aF = base.I32_div_u_s(i, aE)
	ci = i - aF*aE | 48
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ci)
	D = C - 1
	if 9 < uint32(i) {
		i = aF
		C = D
		goto ai
	}
	cj = 45
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cj)
	F = D
	goto ab
ac:
	cn = Fn11745(m, l0, H, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cp
	aM = aK
	goto ad
ae:
	base.MemoryCopy(m, aL+aM+16, F, G)
	goto af
ag:
	cs = Fn11745(m, l0, I, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = aO
	aQ = cu
	goto ah
i:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if cx != 0 {
		goto aj
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+40)))
	if cy != 0 {
		goto ak
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cz&64 != 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = cA - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	aS = 14
	cC = Fn11745(m, l0, aS, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 14
	aT = l + cE
	dY = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = dY
	dZ = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(aT)+22)) = dZ
	aw = l
	ax = aS
	goto d
aj:
	bm = c
	T = 12
	bn = l1 + 8
	goto z
ak:
	bN = c
	ah = h
	bO = l1 + 40
	goto M
j:
	cG = Fn11745(m, l0, 15, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = aV
	aX = cI
	goto k
m:
	cM = Fn11745(m, l0, J, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	a3 = cO
	goto n
o:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(a6)
	o = a6 - L
	N = b + 30
al:
	a7 = 10
	a8 = base.I32_div_u_s(o, a7)
	cR = o - a8*a7 | 48
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cR)
	O = N - 1
	if 9 < uint32(o) {
		o = a8
		N = O
		goto al
	}
	cS = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cS)
	Q = O
	goto q
r:
	cW = Fn11745(m, l0, S, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = cY
	bf = bd
	goto s
t:
	base.MemoryCopy(m, be+bf+16, Q, R)
	goto u
x:
	c1 = Fn11745(m, l0, r, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = bi
	bk = c3
	goto y
A:
	c6 = Fn11745(m, l0, U, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = bo
	bq = c8
	goto B
f:
	ae = ad + 1
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(dp) {
		bF = bD
		bG = ad
		bH = ae
		goto J
	}
	af = ae
	goto I
C:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == 0 {
		goto am
	}
	bs = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = bs + 53
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(dd) {
		s = V
		Y = W
		bu = bs
		goto an
	}
	X = W
ao:
	de = Fn11745(m, l0, X, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	s = bt
	Y = X
	bu = dg
an:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Y
	e = s + bu
	d0 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(e)+61)) = d0
	d1 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d2
	d3 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d6
	bD = s
	ad = Y
	goto f
am:
	X = 53
	goto ao
D:
	bv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = bv + t
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(dh) {
		bx = aa
		by = Z
		bz = bv
		goto F
	}
	ab = aa
	goto E
G:
	bA = 16
	base.MemoryCopy(m, by+bz+bA, d+bA, t)
	goto H
b:
	do = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = u
	ad = do
	goto f
K:
	dw = Fn11745(m, l0, w, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = bJ
	bL = dy
	goto L
N:
	dB = Fn11745(m, l0, ai, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aj = bP
	bQ = dD
	goto O
g:
	at = as + 1
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(dR) {
		b5 = b3
		av = at
		b6 = as
		goto W
	}
	au = at
	goto V
P:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto ap
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bS + 54
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(al) < uint32(dF) {
		x = ak
		bU = bS
		an = al
		goto aq
	}
	am = al
ar:
	dG = Fn11745(m, l0, am, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	x = bT
	bU = dI
	an = am
aq:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = an
	g = x + bU
	d9 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(g)+62)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eb
	ec = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ef
	b3 = x
	as = an
	goto g
ap:
	am = 54
	goto ar
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = bV + y
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(dJ) {
		bX = bV
		bY = ap
		bZ = ao
		goto S
	}
	aq = ap
	goto R
T:
	b0 = 16
	base.MemoryCopy(m, bX+bZ+b0, f+b0, y)
	goto U
c:
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b3 = z
	as = dQ
	goto g
}
func Fn3676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, bl, b, bm, am, H, bn, S, bo, bp, an, ao, bq, e, T, br int32
	var bs, ap, bt, bu, U, bv, bw, aq, ar, bx, s, V, by, bz, as, bA int32
	var bB, W, at, au, av, bC, bD, t, f, g, bE, bF, aw, bG, bH, bI int32
	var bJ, X, ax, ay, Y, bK, az, aA, aB, I, aC, bL, bM, bN, aD, bO int32
	var u, aE, aF, bP, bQ, w, bR, bS, bT, bU, aG, bV, bW, bX, aH, aI int32
	var Z, bY, aJ, aK, aL, aM, bZ, b0, b1, aN, b2, o, b3, b4, J, aO int32
	var b5, aP, x, y, aa, ab, v, aQ, ac, h, ad, b6, b7, aR, ae, p int32
	var z, b8, aS, b9, ca, cb, cc, cd, ce, d, k, A, cf, cg, aT, ch int32
	var af, q, B, ci, aU, cj, ck, cl, cm, cn, co, c, aV, l, aW, aX int32
	var aY, ag, ah, r, cp, cq, cr, aZ, cs, ct, cu, a0, cv, a1, i, C int32
	var cw, a2, a3, D, a4, a5, K, ai, E, aj, a6, ak, n, F, cx, a7 int32
	var a8, G, a9, ba, L, al, N, bb, cy, cz, cA, cB, bc, cC, cD, cE int32
	var bd, cF, cG, cH, be, cI, cJ, cK, bf, cL, bg, cM, bh, bi, bj, bk int32
	var O, P, Q, R, cN int32
	j = 0
	bl = m.G0
	b = bl - 544
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, _consts[53]))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-6) <= 4294967291 {
		goto w
	}
	S = l0 + 48
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bo == 6 {
		goto x
	}
	an = 1
	ao = Fn9547(m, S, an)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ao == 0 {
		bj = S
		bk = an
		goto m
	}
	e = ao
y:
	T = l0 - -64
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if br == 4 {
		goto z
	}
	ap = 2
	bt = Fn9553(m, T, b+16, ap)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		bh = T
		bi = ap
		goto n
	}
A:
	if H == 2 {
		t = j
		f = bm
		goto c
	}
	U = l0 + 80
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bv == 6 {
		goto B
	}
	aq = 3
	ar = Fn9547(m, U, aq)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ar == 0 {
		bj = U
		bk = aq
		goto m
	}
	s = ar
C:
	if uint32(H) < 4 {
		t = j
		f = s
		goto c
	}
	V = l0 + 96
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if by == 4 {
		goto D
	}
	as = 4
	bA = Fn9553(m, V, b+12, as)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		bh = V
		bi = as
		goto n
	}
E:
	if H != 5 {
		t = j
		f = s
		goto c
	}
	W = l0 + 112
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if at != 6 {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	t = bD
	f = s
c:
	g = Fn3621(m, t, 5)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = bF & 7
	if aw != 0 {
		goto G
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 4 < uint32(bI-21) {
		goto o
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bJ&2 == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X == 0 {
		goto H
	}
	ax = e + 16
	ay = X
	Y = ax
I:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	az = ay - base.B2i32(bK < -64)
	aA = Y + 1
	if uint32(aA) < uint32(ax+X) {
		ay = az
		Y = aA
		goto I
	}
	u = az
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = 0
	if base.B2i32(aF <= aE)&base.B2i32(uint32(u) < uint32(aE)) == aF {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == 0 {
		goto K
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 3 <= uint32(bS) {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aG = bU & 7
	if aG != 0 {
		goto M
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 4 < uint32(bW-21) {
		goto p
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bX&2 == 0 {
		goto p
	}
	aH = f + 16
	aI = w
	Z = aH
N:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aJ = aI - base.B2i32(bY < -64)
	aK = Z + 1
	if uint32(aK) < uint32(aH+w) {
		aI = aJ
		Z = aK
		goto N
	}
	o = aJ
q:
	if o == 0 {
		goto O
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = b4 - u
	aO = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch b5 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
		x = aO
		y = j
	}
j:
	aa = base.I32_div_u_s(x, o)
	ab = base.I32_div_u_s(y, o)
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = base.I32_div_u_s(int32(-1), v)
	if uint32(aQ) < uint32(ab) {
		goto d
	}
	if uint32(aQ) < uint32(aa) {
		goto d
	}
	ac = x - o*aa
	h = f + 16
	ad = y - o*ab
	if ad == 0 {
		goto S
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = b7 & 7
	if aR != 0 {
		goto T
	}
	cd = Fn3631(m, h, v, 0, ad, g)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = cd
g:
	k = v * ab
	if ac != 0 {
		goto U
	}
V:
	cf = *(*int32)(unsafe.Add(a, _consts[54]))
	c = cf
e:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(-25-aV) < uint32(k) {
		goto h
	}
	l = v * aa
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(-25-aW) < uint32(l) {
		goto h
	}
	aX = k + aV
	aY = aW + l
	if uint32(-25-aY) < uint32(aX) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = aX + aY
	if uint32(-25-ah) < uint32(ag) {
		goto h
	}
	r = Fn9504(m, 1, ag, ah&-8+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if r == 0 {
		goto W
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ag + ah
	i = r + 16
	if k == a1 {
		E = i
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == 1 {
		goto X
	}
	if C != 0 {
		goto Y
	}
Z:
	a2 = i + C
	if k <= C {
		E = a2
		goto k
	}
	a3 = k + i
	D = a2
aa:
	a4 = D - i
	a5 = a3 - D
	if a4 < a5 {
		goto ab
	}
	K = a5
ac:
	if K != 0 {
		goto ad
	}
ae:
	ai = D + K
	if uint32(ai) < uint32(a3) {
		D = ai
		goto aa
	}
	E = ai
k:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != 0 {
		goto af
	}
ag:
	a6 = E + aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != 0 {
		goto ah
	}
ai:
	n = a6 + ak
	if l == 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F == 1 {
		goto ak
	}
	if F != 0 {
		goto al
	}
am:
	a7 = F + n
	if l <= F {
		N = a7
		goto l
	}
	a8 = n + l
	G = a7
an:
	a9 = G - n
	ba = a8 - G
	if a9 < ba {
		goto ao
	}
	L = ba
ap:
	if L != 0 {
		goto aq
	}
ar:
	al = G + L
	if uint32(al) < uint32(a8) {
		G = al
		goto an
	}
	N = al
l:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bb != 0 {
		goto as
	}
at:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(i+cy))) = uint8(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cA&64 != 0 {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = cB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto r
	}
	Fn9443(m, d)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
r:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cD&64 != 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = cE - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto s
	}
	Fn9443(m, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
b:
	m.G0 = b + 544
	return
i:
	Fn9530(m, Q, P, 0, R, O)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
w:
	Fn9529(m, 2, 5)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		O = j
		P = j
		Q = am
		R = 0
		goto i
	}
a:
	return
m:
	O = bj
	P = bk
	Q = 9
	R = 4
	goto i
x:
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	e = bp
	goto y
n:
	O = bh
	P = bi
	Q = 9
	R = 0
	goto i
z:
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	goto A
B:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	s = bw
	goto C
D:
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	goto E
F:
	if at == 1 {
		t = j
		f = s
		goto c
	}
	au = 5
	av = Fn9547(m, W, au)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if av != 0 {
		t = av
		f = s
		goto c
	}
	O = W
	P = au
	Q = 9
	R = 5
	goto i
G:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = base.I32_div_u_s(bG, aw)
	u = bH
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 16
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	if aB == I {
		u = I
		goto f
	}
	aC = I
au:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+28, b+24, b+32, 128, b+20)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aD = bM + aC
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bO != 0 {
		aC = aD
		goto au
	}
	u = aD
	goto f
H:
	u = 0
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bP&64 == 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
K:
	Fn9543(m, 3)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
L:
	Fn9538(m, 4, 9091189, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
M:
	bV = base.I32_div_u_s(w, aG)
	o = bV
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	aM = aL
av:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+28, b+24, b+32, 128, b+20)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aN = b0 + aM
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b2 != 0 {
		aM = aN
		goto av
	}
	o = aN
	goto q
O:
	Fn9543(m, 3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
R:
	aP = int32(uint32(J) >> 1)
	x = J - aP
	y = aP
	goto j
P:
	x = aO
	y = J
	goto j
Q:
	x = J
	y = j
	goto j
d:
	bg = 0
	Fn11878(m, bg, 8424334, bg)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
S:
	b6 = *(*int32)(unsafe.Add(a, _consts[54]))
	d = b6
	goto g
T:
	ae = ad * aR
	if uint32(ae) < uint32(v) {
		goto aw
	}
	p = v
ax:
	if 2 <= uint32(p) {
		goto ay
	}
	if ae == 0 {
		goto az
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cc = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[55])))
	d = cc
	goto g
aw:
	p = ae
	goto ax
ay:
	z = Fn9493(m, p, 1, 24)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	aS = z + 16
	if p != 0 {
		goto aA
	}
aB:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aS))) = uint8(b9)
	d = z
	goto g
aA:
	base.MemoryCopy(m, aS, h, p)
	goto aB
az:
	ca = *(*int32)(unsafe.Add(a, _consts[54]))
	d = ca
	goto g
t:
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aT = cg & 7
	if aT != 0 {
		goto aC
	}
	cn = Fn3631(m, h, A, 0, ac, g)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	c = cn
	goto e
U:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 22405776 {
		goto t
	}
	if A != 0 {
		goto t
	}
	goto V
aC:
	if A == 0 {
		goto aD
	}
	af = aT * ac
	if uint32(af) < uint32(A) {
		goto aE
	}
	q = A
aF:
	if 2 <= uint32(q) {
		goto aG
	}
	if af == 0 {
		goto aH
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cm = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[55])))
	c = cm
	goto e
aD:
	ch = *(*int32)(unsafe.Add(a, _consts[54]))
	c = ch
	goto e
aE:
	q = af
	goto aF
aG:
	B = Fn9493(m, q, 1, 24)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	aU = B + 16
	if q != 0 {
		goto aI
	}
aJ:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aU))) = uint8(cj)
	c = B
	goto e
aI:
	base.MemoryCopy(m, aU, h, q)
	goto aJ
aH:
	ck = *(*int32)(unsafe.Add(a, _consts[54]))
	c = ck
	goto e
h:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cG&64 != 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	be = cH - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto u
	}
	Fn9443(m, d)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
u:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cJ&64 != 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = cK - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto d
W:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cq&64 != 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = cr - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto v
	}
	Fn9443(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
v:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ct&64 != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = cu - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
X:
	if k != 0 {
		goto aK
	}
aL:
	E = k + i
	goto k
aK:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, i, cw, k)
	goto aL
Y:
	base.MemoryCopy(m, i, h, C)
	goto Z
ab:
	K = a4
	goto ac
ad:
	base.MemoryCopy(m, D, i, K)
	goto ae
af:
	base.MemoryCopy(m, E, d+16, aj)
	goto ag
ah:
	base.MemoryCopy(m, a6, e+16, ak)
	goto ai
aj:
	N = n
	goto l
ak:
	if l != 0 {
		goto aM
	}
aN:
	N = n + l
	goto l
aM:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, n, cx, l)
	goto aN
al:
	base.MemoryCopy(m, n, h, F)
	goto am
ao:
	L = a9
	goto ap
aq:
	base.MemoryCopy(m, G, n, L)
	goto ar
as:
	base.MemoryCopy(m, N, c+16, bb)
	goto at
}
func Fn3902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a1, d, aq, ac, ad, a2, e, ar, b, c, as, ae, W, v, at, a3 int32
	var J, au, af, w, av, K, aw, x, ax, L, ag, X, q, ah, ay, az int32
	var aA, aB, a4, r, aC, ai, g, y, N, z, aD, O, aE, aj, A, aF int32
	var P, aG, B, aH, C, aI, Q, ak, Y, D, al, aJ, aK, aL, a5, s int32
	var aM, aN, am, f, Z, R, aO, S, E, aP, T, aQ, aR, F, aS, aT int32
	var aU, an, aa, k, l, aV, G, ao, ab, aW, aX, a6, aY, a7, t, aZ int32
	var U, V, ap, a0, a8, h, i, j, n, o, p, H, u, I, a9 int32
	a1 = m.G0
	d = a1 - 16
	m.G0 = d
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	a2 = int32(uint32(ad) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(a2)
	e = aq + ac
	if aq == 0 {
		goto y
	}
	ar = l2 + l3<<2 - 4
	b = l2
	c = ac
	as = ad
z:
	if as&1 != 0 {
		goto A
	}
	V = c + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap == 38 {
		goto B
	}
	if uint32((ap-32)&255) <= 94 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
D:
	h = b + 4
	i = V
	j = 0
a:
	if uint32(e) <= uint32(i) {
		n = h
		o = i
		p = j
		goto c
	}
	if uint32(h) < uint32(ar) {
		b = h
		c = i
		as = j
		goto z
	}
	n = h
	o = i
	p = j
c:
	if o != e {
		H = n
		u = o
		I = p
		goto d
	}
	if p == 0 {
		H = n
		u = o
		I = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	H = n + 4
	u = o
	I = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - u
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a9<<1 | I
	m.G0 = d + 16
	return (H - l2) >> 2
y:
	n = l2
	o = ac
	p = ad & 1
	goto c
A:
	ae = 1
	if ar-b < 16 {
		goto E
	}
	W = c + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = v - 65
	if uint32(at&255) < 26 {
		J = at
		goto e
	}
	if uint32((v-97)&255) <= 25 {
		goto F
	}
	if uint32((v-48)&255) <= 9 {
		goto G
	}
	switch v - 43 {
	case 0:
		J = 62
		goto e
	case 1:
		goto H
	case 2:
		goto I
	default:
		k = b
		l = W
	}
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aV)
	h = k + 4
	i = l
	j = aV
	goto a
E:
	n = b
	o = c
	p = ae
	goto c
J:
	G = (T&255<<6 | Y<<12 | aa) & 65535
	ao = G & 64512
	ab = d + 14
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if aW != 0 {
		goto K
	}
	t = f
L:
	if ao != 56320 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	U = t + 4
m:
	h = U
	i = aR
	j = 1
	goto a
e:
	if W == e {
		goto N
	}
	af = c + 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	av = w - 65
	if uint32(av&255) < 26 {
		K = av
		goto f
	}
	if uint32((w-97)&255) <= 25 {
		goto O
	}
	if uint32((w-48)&255) <= 9 {
		goto P
	}
	switch w - 43 {
	case 0:
		K = 62
		goto f
	case 1:
		goto Q
	default:
		k = b
		l = af
		goto b
	}
F:
	J = v - 71
	goto e
G:
	J = v + 4
	goto e
H:
	J = 63
	goto e
I:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	if a3 != 0 {
		k = b
		l = W
		goto b
	}
	h = b
	i = W
	j = 0
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(au)
	H = b + 4
	u = e
	I = au
	goto d
f:
	if af == e {
		k = b
		l = af
		goto b
	}
	aw = c + 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ax = x - 65
	if uint32(ax&255) < 26 {
		L = ax
		goto g
	}
	if uint32((x-97)&255) <= 25 {
		goto R
	}
	if uint32((x-48)&255) <= 9 {
		goto S
	}
	switch x - 43 {
	case 0:
		L = 62
		goto g
	case 1:
		goto T
	default:
		k = b
		l = aw
		goto b
	}
O:
	K = w - 71
	goto f
P:
	K = w + 4
	goto f
Q:
	K = 63
	goto f
g:
	ag = 255
	X = L & ag
	q = K&ag<<4 | J&ag<<10 | int32(uint32(X)>>2)
	ah = q & 64512
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	if ay != 0 {
		goto U
	}
	r = b
V:
	if ah != 56320 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	ai = r + 4
o:
	g = ai
	y = 0
p:
	if aw == e {
		goto X
	}
	N = c + 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aD = z - 65
	if uint32(aD&255) < 26 {
		O = aD
		goto h
	}
	if uint32((z-97)&255) <= 25 {
		goto Y
	}
	if uint32((z-48)&255) <= 9 {
		goto Z
	}
	switch z - 43 {
	case 0:
		O = 62
		goto h
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		C = N
	}
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aI)
	h = g + 4
	i = C
	j = aI
	goto a
R:
	L = x - 71
	goto g
S:
	L = x + 4
	goto g
T:
	L = 63
	goto g
U:
	az = b + 4
	if ah != 56320 {
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		a4 = 0
		*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(a4)
		r = az
		goto V
	}
	aA = 1023
	*(*int32)(unsafe.Add(a, uint32(b))) = q&aA | ay&aA<<10 + 65536
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aB)
	g = az
	y = aB
	goto p
ac:
	aC = r + 4
	if q == 38 {
		goto q
	}
	if 94 < uint32((q-32)&65535) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	ai = aC
	goto o
W:
	if ah != 55296 {
		goto ac
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(q)
	g = r
	y = q
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	ai = aC
	goto o
ad:
	S = c + 7
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aP = E - 65
	if uint32(aP&255) < 26 {
		T = aP
		goto j
	}
	if uint32((E-97)&255) <= 25 {
		goto ae
	}
	if uint32((E-48)&255) <= 9 {
		goto af
	}
	switch E - 43 {
	case 0:
		T = 62
		goto j
	case 1:
		goto ag
	case 2:
		goto ah
	default:
		k = f
		l = S
		goto b
	}
r:
	n = aO
	o = e
	p = ae
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = -1
	aO = R + 4
	goto r
X:
	if X&3 != 0 {
		R = g
		goto n
	}
	if y&65535 != 0 {
		R = g
		goto n
	}
	n = g
	o = e
	p = ae
	goto c
k:
	ak = 255
	Y = Q & ak
	D = O&ak<<8 | X<<14 | P&ak<<2 | int32(uint32(Y)>>4)
	al = D & 64512
	if y&65535 != 0 {
		goto ai
	}
	s = g
aj:
	if al != 56320 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	am = s + 4
s:
	f = am
	Z = 0
t:
	if aG != e {
		goto ad
	}
	if Y&15 != 0 {
		goto al
	}
	if Z&65535 == 0 {
		aO = f
		goto r
	}
	R = f
	goto n
am:
	Q = 63
	goto k
h:
	if N == e {
		goto an
	}
	aj = c + 5
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aF = A - 65
	if uint32(aF&255) < 26 {
		P = aF
		goto l
	}
	if uint32((A-97)&255) <= 25 {
		goto ao
	}
	if uint32((A-48)&255) <= 9 {
		goto ap
	}
	switch A - 43 {
	case 0:
		P = 62
		goto l
	case 1:
		goto aq
	default:
		C = aj
		goto i
	}
Y:
	O = z - 71
	goto h
Z:
	O = z + 4
	goto h
aa:
	O = 63
	goto h
ab:
	if X&3 != 0 {
		C = N
		goto i
	}
	if y&65535 != 0 {
		C = N
		goto i
	}
	h = g
	i = N
	j = 0
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aE)
	H = g + 4
	u = e
	I = aE
	goto d
l:
	if aj == e {
		C = aj
		goto i
	}
	aG = c + 6
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aH = B - 65
	if uint32(aH&255) < 26 {
		Q = aH
		goto k
	}
	if uint32((B-97)&255) <= 25 {
		goto ar
	}
	if uint32((B-48)&255) <= 9 {
		goto as
	}
	switch B - 43 {
	case 0:
		Q = 62
		goto k
	case 1:
		goto am
	default:
		C = aG
		goto i
	}
ao:
	P = A - 71
	goto l
ap:
	P = A + 4
	goto l
aq:
	P = 63
	goto l
ar:
	Q = B - 71
	goto k
as:
	Q = B + 4
	goto k
ai:
	aJ = g + 4
	if al != 56320 {
		*(*int32)(unsafe.Add(a, uint32(g))) = -1
		a5 = 0
		*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(a5)
		s = aJ
		goto aj
	}
	aK = 1023
	*(*int32)(unsafe.Add(a, uint32(g))) = D&aK | y&aK<<10 + 65536
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aL)
	f = aJ
	Z = aL
	goto t
at:
	aM = s + 4
	aN = D & 65535
	if aN == 38 {
		goto u
	}
	if 94 < uint32((D-32)&65535) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	am = aM
	goto s
ak:
	if al != 55296 {
		goto at
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(D)
	f = s
	Z = D
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	am = aM
	goto s
al:
	R = f
	goto n
j:
	if S == e {
		goto au
	}
	aR = c + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	aS = F - 65
	if uint32(aS&255) < 26 {
		an = aS
		goto v
	}
	if uint32((F-97)&255) <= 25 {
		goto av
	}
	aT = 255
	if uint32((F-48)&aT) <= 9 {
		goto aw
	}
	aU = F - 43
	if 2 < uint32(aU&255) {
		an = aT
		goto v
	}
	an = int32(base.Ui32(int32(16531262)) >> (uint(aU<<3&248) % 32))
v:
	aa = an & 255
w:
	if uint32(aa) < 252 {
		goto J
	}
	k = f
	l = aR
	goto b
ae:
	T = E - 71
	goto j
af:
	T = E + 4
	goto j
ag:
	T = 63
	goto j
ah:
	if Y&15 != 0 {
		k = f
		l = S
		goto b
	}
	if Z&65535 != 0 {
		k = f
		l = S
		goto b
	}
	h = f
	i = S
	j = 0
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aQ)
	H = f + 4
	u = e
	I = aQ
	goto d
av:
	aa = (F - 71) & 255
	goto w
aw:
	aa = (F + 4) & 255
	goto w
K:
	aX = f + 4
	if ao != 56320 {
		a7 = 0
		*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(a7)
		*(*int32)(unsafe.Add(a, uint32(f))) = -1
		t = aX
		goto L
	}
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(a6)
	aY = 1023
	*(*int32)(unsafe.Add(a, uint32(f))) = G&aY | aW&aY<<10 + 65536
	U = aX
	goto m
ax:
	aZ = t + 4
	if G == 38 {
		goto x
	}
	if 94 < uint32((G-32)&65535) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	U = aZ
	goto m
M:
	if ao != 55296 {
		goto ax
	}
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(G)
	U = t
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	U = aZ
	goto m
B:
	a0 = 1
	if uint32(e) <= uint32(V) {
		h = b
		i = V
		j = a0
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a8 != 45 {
		h = b
		i = V
		j = a0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	h = b + 4
	i = c + 2
	j = 0
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	goto D
}
func Fn5616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, a3, b, a4, I, a5, c, a6, a7, a8, a9, ba, n, bb, bc, Z int32
	var J, bd, z, o, be, bf, aa, ab, ac, bg, K, bh, bi, bj, ad, bk int32
	var bl, bm, ae, bn, bo, bp, bq, br, bs, A, e, B, bt, C, bu, i int32
	var bv, bw, D, bx, af, by, ag, g, E, j, ah, bz, bA, bB, d, ai int32
	var aj, ak, bC, bD, al, bE, bF, L, h, N, am, bG, bH, O, an, p int32
	var ao, bI, ap, bJ, aq, bK, bL, bM, bN, bO, ar, bP, bQ, bR, q, bS int32
	var as, bT, P, at, au, r, bU, av, bV, s, bW, bX, bY, Q, R, S int32
	var aw, T, bZ, t, k, b0, b1, ax, b2, U, ay, b3, b4, az, b5, b6 int32
	var V, W, aA, b7, aB, b8, aC, F, b9, aD, ca, cb, cc, cd, ce, cf int32
	var cg, f, aE, ch, ci, u, cj, X, aF, ck, G, aG, l, aH, cl, cm int32
	var cn, aI, aJ, v, aK, co, w, x, cp, aL, cq, aM, aN, cr, cs, aO int32
	var ct, cu, aP, cv, cw, aQ, cx, cy, cz, cA, aR, cB, aS, cC, cD, cE int32
	var aT, cF, aU, aV, cG, cH, aW, cI, cJ, aX, cK, aY, cL, cM, Y, aZ int32
	var y, a0, cN, a1, cO, a2, cP, cQ, cR, cS int32
	_, _, _, _ = bi, cd, cr, cy
	H = 0
	a3 = m.G0
	b = a3 - 144
	m.G0 = b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a4 == 8 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 144
	return
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a6 != 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bp = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 136
	bq = Fn9566(m, bo, I, 9005873, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	A = *(*int32)(unsafe.Add(a, uint32(bs)))
	e = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if e == 0 {
		goto p
	}
	B = Fn9498(m, e, 4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	C = Fn9498(m, e, 4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	i = Fn9498(m, e, 4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	D = Fn9498(m, bw, 4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if af != 0 {
		goto q
	}
r:
	r = Fn9464(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1413829453
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if av < bV {
		goto s
	}
t:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cK - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11804(m, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
g:
	if 0 < e {
		goto u
	}
v:
	Fn9443(m, i)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn9443(m, B)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn9443(m, C)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn9443(m, D)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	I = l0 + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	c = *(*int32)(unsafe.Add(a, uint32(a5-8)))
	if c != 0 {
		goto m
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 104
	a9 = Fn9566(m, a7, I, 9227700, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto w
	}
	n = Fn11261(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if 0 < bc {
		goto x
	}
y:
	Fn5595(m, l0, l1, c, 9029067, 4, b+48, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = bm - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto b
	}
	Fn11804(m, n)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		goto b
	}
a:
	return
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	Z = H
	J = 8
z:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	z = bd + J
	o = *(*int32)(unsafe.Add(a, uint32(z-8)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if be != 10 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	bg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	if ac&65280 == 0 {
		goto h
	}
	K = ab
B:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
h:
	bi = Fn11308(m, n, b+120)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ad = Z + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad < bk {
		Z = ad
		J = J + 16
		goto z
	}
	goto y
A:
	bf = *(*int32)(unsafe.Add(a, uint32(z-4)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	if aa&65280 != 0 {
		K = o
		goto B
	}
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	by = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ag = 0
	g = by
	E = H
	j = H
	ah = af
C:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bz&4 != 0 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = bA
	ai = bB
	aj = E
	ak = g + 24
E:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bC != 0 {
		goto F
	}
	at = j
G:
	au = ah - 1
	if au != 0 {
		ag = d
		g = ak
		E = aj
		j = at
		ah = au
		goto C
	}
	goto r
D:
	d = ag
	ai = E
	aj = E + 1
	ak = g + 16
	goto E
F:
	if d != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	al = b + 48
	bE = Fn9116(m, al, 40, 8433263, b)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	L = al
	h = bE
I:
	N = j << 2
	am = C + N
	bG = Fn5631(m, c, L, h, am)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	ar = D + bO<<2
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bP + 1
	if d != 0 {
		goto K
	}
	q = Fn9490(m, h&-8+24)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	as = q + 16
	if h != 0 {
		goto L
	}
M:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(h+as))) = uint8(bT)
	P = q
i:
	*(*int32)(unsafe.Add(a, uint32(N+B))) = g
	*(*int32)(unsafe.Add(a, uint32(N+i))) = P
	at = j + 1
	goto G
H:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = d + 16
	h = bD
	goto I
J:
	if 0 < j {
		goto N
	}
O:
	Fn9443(m, i)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn9443(m, B)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn9443(m, C)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn9443(m, D)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
N:
	O = i
	an = j
P:
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ao&64 != 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = bI - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto e
	}
	if ao&128 != 0 {
		goto Q
	}
	Fn9443(m, p)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
e:
	aq = an - 1
	if aq != 0 {
		O = O + 4
		an = aq
		goto P
	}
	goto O
Q:
	Fn28045(m, p)
	a = m.M
	goto e
K:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bQ&64 != 0 {
		P = d
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
	P = d
	goto i
L:
	base.MemoryCopy(m, as, L, h)
	goto M
s:
	s = 0
R:
	bW = *(*int32)(unsafe.Add(a, uint32(D+s<<2)))
	if bW == 0 {
		goto c
	}
	bX = Fn11261(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	if 0 < e {
		goto S
	}
T:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if b7 == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto c
	}
	aV = b + 120
U:
	cG = *(*int32)(unsafe.Add(a, uint32(aV)))
	Fn11804(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
c:
	aW = s + 1
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW < cI {
		s = aW
		goto R
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if cJ == 0 {
		goto g
	}
	goto t
V:
	F = s << 4
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = F + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ca == 1 {
		goto W
	}
	cy = Fn10036(m, aD, b+104, b+88, 1, b+120)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
X:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	if cA == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cB = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cB - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn11804(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
j:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if cE == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cF - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto c
	}
	aV = b + 88
	goto U
S:
	Q = 0
	R = C
	S = B
	aw = e
	T = i
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if s == bZ {
		goto Z
	}
	V = Q
aa:
	W = 4
	aA = aw - 1
	if aA != 0 {
		Q = V
		R = R + W
		S = S + W
		aw = aA
		T = T + W
		goto Y
	}
	if V != 0 {
		goto V
	}
	goto T
Z:
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	if t == 0 {
		goto ab
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if b0 != 10 {
		goto ac
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	if ay&65280 == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
d:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	b5 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Fn9584(m, b+120, az+16, b5, b+88)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	V = Q + 1
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1
	if ax&65280 == 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b2 + 1
	goto d
W:
	Fn5633(m, aD, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cd = Fn10036(m, cc+F, b+104, b+88, 1, b+120)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = m.G0
	f = cg - 32
	m.G0 = f
	aE = b + 120
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+24))
	u = Fn11264(m, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	X = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aF != 0 {
		goto ad
	}
ae:
	Fn5634(m, 9126261, f+16, cf+F)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = cu - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP == 0 {
		goto af
	}
ag:
	m.G0 = f + 32
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = 0
	Fn5636(m, cw+F, aQ, aQ)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto X
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(X)+16))
	G = 0
	aG = aF
	l = ck
	aH = 0
ah:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if cl&4 != 0 {
		goto ai
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aI = G
	aJ = cn
	v = cm
	aK = l + 24
aj:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if co != 0 {
		goto ak
	}
al:
	aO = aG - 1
	if aO != 0 {
		G = aI
		aG = aO
		l = aK
		aH = v
		goto ah
	}
	goto ae
ai:
	aI = G + 1
	aJ = G
	v = aH
	aK = l + 16
	goto aj
ak:
	if v != 0 {
		goto am
	}
	aM = aJ
	aN = 4
an:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	cr = Fn11308(m, u, f)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto al
am:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = Fn9490(m, w&-8+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aL = x + 16
	if w != 0 {
		goto ao
	}
ap:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+w))) = uint8(cq)
	aM = x
	aN = 262
	goto an
ao:
	base.MemoryCopy(m, aL, v+16, w)
	goto ap
af:
	Fn11804(m, u)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto ag
u:
	Y = i
	aZ = e
aq:
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if a0&64 != 0 {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto f
	}
	if a0&128 != 0 {
		goto ar
	}
	Fn9443(m, y)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
f:
	a2 = aZ - 1
	if a2 != 0 {
		Y = Y + 4
		aZ = a2
		goto aq
	}
	goto v
ar:
	Fn28045(m, y)
	a = m.M
	goto f
}
func Fn7236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var br, dv, g, dw, dx, dy, o, f, dz, b, p, an, dA, bs, bt, dB int32
	var bu, bv, dC, dD, dE, bw, c, dF, bx, ao, by, dG, dH, bz, N, dI int32
	var dJ, bA, dK, dL, dM, j, bB, bC, dN, q, bD, bE, O, dO, dP, dQ int32
	var P, bF, bG, bH, dR, dS, dT, dU, dV, bI, bJ, dW, dX, dY, bK, dZ int32
	var ap, bL, d0, d1, A, bM, bN, bO, d2, Q, bP, aq, bQ, d3, bR, d4 int32
	var d5, ar, d6, r, s, as, R, d7, at, au, t, bS, av, bT, aw, bU int32
	var ax, bV, bW, bX, ay, d8, bY, az, bZ, b0, S, d9, k, ea, eb, ec int32
	var ed, ee, ef, eg, b1, eh, b2, B, aA, b3, ei, b4, ej, C, b5, b6 int32
	var b7, ek, T, b8, b9, ca, aB, el, d, u, aC, U, em, aD, aE, v int32
	var cb, aF, cc, aG, cd, aH, ce, cf, cg, aI, en, ch, aJ, ci, cj, V int32
	var eo, l, D, W, ck, ep, eq, er, cl, es, cm, et, cn, co, X, eu int32
	var ev, cp, aK, aL, ew, E, F, cq, ex, ey, ez, cr, eA, cs, eB, ct int32
	var cu, Y, eC, eD, cv, aM, aN, cw, cx, eE, eF, aO, aP, eG, cy, aQ int32
	var cz, Z, aa, eH, cA, eI, eJ, cB, aR, cC, aS, aT, G, eK, eL, cD int32
	var eM, i, eN, cE, cF, ab, eO, eP, cG, eQ, eR, eS, h, aU, aV, aW int32
	var aX, ac, eT, eU, cH, w, cI, cJ, cK, ad, aY, eV, aZ, cL, cM, eW int32
	var ae, cN, H, a0, eX, a1, cO, e, x, a2, af, eY, a3, a4, y, cP int32
	var a5, cQ, a6, cR, a7, cS, cT, cU, a8, eZ, cV, a9, cW, cX, ag, e0 int32
	var n, I, ah, cY, e1, e2, e3, cZ, e4, c0, e5, c1, c2, ai, e6, e7 int32
	var c3, ba, bb, e8, J, c4, e9, fa, fb, c5, fc, c6, fd, c7, c8, aj int32
	var fe, ff, c9, bc, bd, da, db, fg, fh, be, bf, fi, dc, bg, dd, ak int32
	var al, fj, de, fk, fl, df, bh, dg, bi, bj, K, fm, fn, dh, fo, z int32
	var fp, di, fq, dj, dk, bk, fr, fs, dl, ft, dm, fu, L, bl, bm, am int32
	var dn, bn, bo, bp, fv, fw, fx, fy, do, dp, fz, fA, fB, fC, fD, dq int32
	var dr, ds, fE, bq, fF, fG, fH, dt, fI, du, fJ int32
	_, _, _, _, _, _, _, _, _, _ = dS, dU, d4, eb, ed, eE, fg, fw, fz, fC
	br = 0
	dv = m.G0
	g = dv - 16
	m.G0 = g
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 12
	dx = Fn9565(m, dw, 9227550, g)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == -1 {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 2 <= uint32(o) {
		goto V
	}
	du = 0
	Fn7234(m, l0, l1, 1, du, du)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
w:
	m.G0 = g + 16
	return
a:
	return
V:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dz = m.G0
	b = dz - 80
	m.G0 = b
	p = f
	an = br
W:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if dA != 7 {
		goto X
	}
	bx = an + 1
	if o != bx {
		p = p + 16
		an = bx
		goto W
	}
	ao = f
	by = o
Y:
	dG = *(*int32)(unsafe.Add(a, uint32(ao)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+24))
	if dH != 0 {
		goto Z
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if dI == 0 {
		goto x
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if dJ&192 != 0 {
		goto x
	}
	bA = 1
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if dK == bA {
		j = N
		bB = bA
		goto aa
	}
x:
	dL = Fn11286(m, N)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	j = dL
	bB = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bC != 0 {
		goto ab
	}
ac:
	if bB == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dW + 1
c:
	m.G0 = b + 80
	goto w
X:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bs == 10 {
		goto ad
	}
	bu = p
	bv = bs
ae:
	switch bv&255 - 2 {
	case 0:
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
	case 6:
		goto al
	case 7:
		goto am
	case 8, 9, 13, 15:
		goto an
	case 10:
		goto ao
	case 11:
		goto ap
	case 12:
		goto aq
	case 14:
		goto ar
	case 16:
		goto as
	case 17:
		goto at
	default:
		bw = 8710982
	}
au:
	c = bw
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9537(m, an+1, 8678550, b)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto c
as:
	bw = 8705109
	goto au
ag:
	c = 8780740
	goto b
af:
	c = 8800673
	goto b
an:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	c = 8493992
	goto b
ar:
	c = 8896023
	goto b
aq:
	c = 8891287
	goto b
ak:
	c = 8414685
	goto b
ap:
	c = 8839066
	goto b
ao:
	c = 8839331
	goto b
am:
	c = 8869551
	goto b
aj:
	c = 8758555
	goto b
ai:
	c = 8494133
	goto b
ah:
	c = 8459864
	goto b
al:
	dC = *(*int32)(unsafe.Add(a, uint32(bu)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	c = dE + 16
	goto b
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	bu = bt + 8
	bv = dB
	goto ae
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	dX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+24))
	bK = 0
	Fn11260(m, b+12, dY, bK, bK)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bL != 0 {
		goto aw
	}
ax:
	if 3 <= uint32(o) {
		goto ay
	}
az:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if eO == 0 {
		goto y
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if eP&192 != 0 {
		goto y
	}
	cG = 1
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eQ == cG {
		h = ab
		aU = cG
		goto aA
	}
y:
	eR = Fn11286(m, ab)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	h = eR
	aU = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aW = aV + 31
	aX = int32(uint32(aW) >> 5)
	ac = aX << 2
	if 262176 <= uint32(aW) {
		goto aB
	}
	cH = b - (ac+15)&1073741808
	m.G0 = cH
	w = cH
aC:
	if ac != 0 {
		goto aD
	}
aE:
	cI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cJ = cI<<1&8 ^ 24
	if aV != 0 {
		goto aF
	}
aG:
	dk = 0
	if aU == dk {
		goto aH
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if fr == 0 {
		goto z
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	if fs&192 != 0 {
		goto z
	}
	dl = 1
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ft == dl {
		L = h
		bl = dl
		goto A
	}
z:
	dm = Fn11286(m, bk)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = dm
	L = dm
	bl = 0
A:
	if aX == 0 {
		goto aI
	}
	bm = 16
	am = 0
aJ:
	dn = *(*int32)(unsafe.Add(a, uint32(w+am<<2)))
	if dn != 0 {
		goto aK
	}
aL:
	ds = am + 1
	if aX != ds {
		bm = bm + (cI<<6&256 ^ 768)
		am = ds
		goto aJ
	}
aI:
	bq = bl
aM:
	if uint32(aW) < 262176 {
		goto B
	}
	if w == 0 {
		goto B
	}
	Fn9443(m, w)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Fn11320(m, b+12)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if bq != 0 {
		goto m
	}
	goto c
Z:
	bz = by - 1
	if bz != 0 {
		ao = ao + 16
		by = bz
		goto Y
	}
	goto av
ab:
	dN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	q = dN
	bD = br
	bE = bC
	O = 0
aN:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if dO&4 != 0 {
		goto aO
	}
	dP = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	P = dP
	bF = O
	bG = dQ
	bH = q + 24
aP:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if dR == 0 {
		goto C
	}
	if P != 0 {
		goto aQ
	}
	dU = Fn11319(m, j, bG)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
C:
	bI = bE - 1
	if bI != 0 {
		q = bH
		bD = P
		bE = bI
		O = bF
		goto aN
	}
	goto ac
aO:
	P = bD
	bF = O + 1
	bG = O
	bH = q + 16
	goto aP
aQ:
	dS = Fn11316(m, j, P)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto C
D:
	Fn11320(m, b+12)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto c
aw:
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	A = d1
	bM = bL
aR:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	switch bN {
	case 0:
		goto g
	default:
		Q = A
		bP = bN
	case 10:
		goto aS
	}
aT:
	switch bP&255 - 4 {
	case 0:
		goto aU
	default:
	case 2:
		goto aV
	}
	ar = Fn11650(m, Q)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if ar == 0 {
		goto D
	}
	r = ar
	s = ar
aW:
	as = int32(*(*int8)(unsafe.Add(a, uint32(r)+16)))
	if 57 < as {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if as <= 47 {
		goto aX
	}
aY:
	at = r + 16
	au = b + 76
	t = 0
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	av = base.B2i32(bS == 45)
	bT = at + av
	aw = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	if base.B2i32(aw == 48)&base.B2i32(2 <= uint32(R)) != 0 {
		k = t
		goto d
	}
	bU = R - av
	if 10 < bU {
		k = t
		goto d
	}
	if base.B2i32(bU == 10)&base.B2i32(51 <= aw) != 0 {
		k = t
		goto d
	}
	ax = aw - 48
	*(*int32)(unsafe.Add(a, uint32(au))) = ax
	if bS == 45 {
		goto aZ
	}
	bV = 1
a0:
	if R != bV {
		goto a1
	}
	S = ax
a2:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if d9 == 45 {
		goto a3
	}
	if S < 0 {
		k = t
		goto d
	}
a4:
	k = 1
d:
	if k == 0 {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eb = Fn11310(m, b+12, ea, b+56)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
a5:
	if s == 0 {
		goto g
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ef&64 != 0 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	b1 = eg - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto g
	}
	Fn9443(m, s)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
g:
	b2 = bM - 1
	if b2 != 0 {
		A = A + (d0<<1&8 ^ 24)
		bM = b2
		goto aR
	}
	goto ax
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	Q = bO + 8
	bP = d2
	goto aT
E:
	d4 = Fn11310(m, b+12, bR, b+56)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto g
aU:
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bR = d3
	goto E
aV:
	aq = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bQ == aq {
		bR = aq
		goto E
	}
	r = bQ
	s = aq
	goto aW
i:
	ed = Fn11293(m, b+12, r, b+56)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto a5
aX:
	if as != 45 {
		goto i
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if uint32((d7-58)&255) < 246 {
		goto i
	}
	goto aY
aZ:
	bV = 2
	goto a0
a1:
	bW = av ^ -1 + R
	bX = ax
	ay = bT + 1
a6:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bY = (d8 - 48) & 255
	if 9 < uint32(bY) {
		k = t
		goto d
	}
	az = bX*10 + bY
	*(*int32)(unsafe.Add(a, uint32(au))) = az
	bZ = 1
	b0 = bW - bZ
	if b0 != 0 {
		bW = b0
		bX = az
		ay = ay + bZ
		goto a6
	}
	S = az
	goto a2
a3:
	if S-1 < 0 {
		k = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 0 - S
	goto a4
ay:
	B = 2
a7:
	aA = *(*int32)(unsafe.Add(a, uint32(f+B<<4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if b3 != 0 {
		goto a8
	}
a9:
	cF = B + 1
	if cF != o {
		B = cF
		goto a7
	}
	goto az
a8:
	ei = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	b4 = 1
	ej = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	C = ej
	b5 = b3
ba:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	switch b6 {
	case 0:
		goto n
	default:
		T = C
		b8 = b6
	case 10:
		goto bb
	}
bc:
	switch b8&255 - 4 {
	case 0:
		goto bd
	default:
	case 2:
		goto be
	}
	aB = Fn11650(m, T)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if aB == 0 {
		goto D
	}
	d = aB
	u = aB
bf:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < aC {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC <= 47 {
		goto bg
	}
bh:
	aD = d + 16
	aE = b + 76
	v = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = base.B2i32(cb == 45)
	cc = aD + aF
	aG = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	if base.B2i32(aG == 48)&base.B2i32(2 <= uint32(U)) != 0 {
		l = v
		goto e
	}
	cd = U - aF
	if 10 < cd {
		l = v
		goto e
	}
	if base.B2i32(cd == 10)&base.B2i32(51 <= aG) != 0 {
		l = v
		goto e
	}
	aH = aG - 48
	*(*int32)(unsafe.Add(a, uint32(aE))) = aH
	if cb == 45 {
		goto bi
	}
	ce = 1
bj:
	if U != ce {
		goto bk
	}
	V = aH
bl:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eo == 45 {
		goto bm
	}
	if V < 0 {
		l = v
		goto e
	}
bn:
	l = 1
e:
	if l == 0 {
		goto j
	}
	D = b + 12
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ck = 0
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ep&4 != 0 {
		goto bo
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)+16))
	et = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+(et|W)<<2)))
	if cn == -1 {
		aK = ck
		goto o
	}
	co = cn
bp:
	X = co + cm
	eu = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if eu != W {
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if ev != 0 {
		goto F
	}
	aL = X
G:
	G = aL
bq:
	if u == 0 {
		i = G
		goto k
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if eK&64 != 0 {
		i = G
		goto k
	}
	eL = *(*int32)(unsafe.Add(a, uint32(u)))
	cD = eL - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		i = G
		goto k
	}
	Fn9443(m, u)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	i = G
k:
	if i == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if eN != B-b4 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = B
n:
	cE = b5 - 1
	if cE != 0 {
		C = C + (ei<<(uint(b4)%32)&8 ^ 24)
		b5 = cE
		goto ba
	}
	goto a9
bb:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+16)))
	T = b7 + 8
	b8 = ek
	goto bc
j:
	cw = b + 12
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cx == 0 {
		goto br
	}
	aO = cx
bs:
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aP+(eG|aO)<<2)))
	if cy == -1 {
		goto bt
	}
	aQ = cy + aP
	cz = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if cz == d {
		aS = aQ
		goto H
	}
	Z = aQ
	aa = cz
bu:
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if eH != aO {
		goto p
	}
	if aa == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cA != eI {
		goto p
	}
	eJ = Fn28009(m, aa+16, d+16, cA)
	a = m.M
	if eJ == 0 {
		aS = Z
		goto H
	}
p:
	cB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if cB == -1 {
		goto bv
	}
	aR = cB + aP
	cC = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if cC != d {
		Z = aR
		aa = cC
		goto bu
	}
	aS = aR
H:
	aT = aS
I:
	G = aT
	goto bq
J:
	F = b + 12
	cq = 0
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ex&4 != 0 {
		goto bw
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+(eB|E)<<2)))
	if ct == -1 {
		aM = cq
		goto q
	}
	cu = ct
bx:
	Y = cu + cs
	eC = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if eC != E {
		goto K
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if eD != 0 {
		goto K
	}
	aN = Y
L:
	i = aN
	goto k
bd:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	E = ew
	goto J
be:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if ca != 0 {
		d = ca
		u = b9
		goto bf
	}
	E = b9
	goto J
bg:
	if aC != 45 {
		goto j
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((em-58)&255) < 246 {
		goto j
	}
	goto bh
bi:
	ce = 2
	goto bj
bk:
	cf = aF ^ -1 + U
	cg = aH
	aI = cc + 1
by:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	ch = (en - 48) & 255
	if 9 < uint32(ch) {
		l = v
		goto e
	}
	aJ = cg*10 + ch
	*(*int32)(unsafe.Add(a, uint32(aE))) = aJ
	ci = 1
	cj = cf - ci
	if cj != 0 {
		cf = cj
		cg = aJ
		aI = aI + ci
		goto by
	}
	V = aJ
	goto bl
bm:
	if V-1 < 0 {
		l = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0 - V
	goto bn
o:
	aL = aK
	goto G
bo:
	eq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if uint32(W) < uint32(eq) {
		goto bz
	}
bA:
	aL = 0
	goto G
bz:
	er = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cl = er + W<<4
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	if es != 0 {
		aK = cl
		goto o
	}
	goto bA
bB:
	aK = ck
	goto o
F:
	cp = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if cp != -1 {
		co = cp
		goto bp
	}
	goto bB
q:
	aN = aM
	goto L
bw:
	ey = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if uint32(E) < uint32(ey) {
		goto bC
	}
bD:
	aN = 0
	goto L
bC:
	ez = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cr = ez + E<<4
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+8)))
	if eA != 0 {
		aM = cr
		goto q
	}
	goto bD
bE:
	aM = cq
	goto q
K:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cv != -1 {
		cu = cv
		goto bx
	}
	goto bE
br:
	eE = Fn11774(m, d)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = eF
	goto bs
bt:
	aT = 0
	goto I
bv:
	aT = 0
	goto I
aB:
	eT = Fn9490(m, ac)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	w = eT
	goto aC
aD:
	base.MemoryFill(m, w, int32(0), ac)
	goto aE
aF:
	cK = 0
	ad = cK
	aY = cK
bF:
	eV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aZ = eV + aY
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+8))))
	switch cL {
	case 0:
		goto r
	default:
		ae = aZ
		cN = cL
	case 10:
		goto bG
	}
bH:
	H = b + 12
	switch cN&255 - 4 {
	case 0:
		goto bI
	default:
	case 2:
		goto bJ
	}
	a0 = Fn11650(m, ae)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if a0 != 0 {
		e = a0
		x = a0
		goto M
	}
	bq = aU
	goto aM
r:
	dj = ad + 1
	if aV != dj {
		ad = dj
		aY = aY + cJ
		goto bF
	}
	goto aG
bG:
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+16)))
	ae = cM + 8
	cN = eW
	goto bH
h:
	if z != 0 {
		goto bK
	}
bL:
	di = w + int32(uint32(ad)>>3)&536870908
	fq = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = int32(int64(fq) | int64(int32(1)<<(uint(ad)%32)))
	goto r
N:
	if x == 0 {
		z = K
		goto h
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if fm&64 != 0 {
		z = K
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(x)))
	dh = fn - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		z = K
		goto h
	}
	Fn9443(m, x)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	z = K
	goto h
l:
	da = b + 12
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if db == 0 {
		goto bM
	}
	be = db
bN:
	bf = *(*int32)(unsafe.Add(a, uint32(da)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bf+(fi|be)<<2)))
	if dc == -1 {
		goto bO
	}
	bg = dc + bf
	dd = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if dd == e {
		bi = bg
		goto O
	}
	ak = bg
	al = dd
bP:
	fj = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if fj != be {
		goto s
	}
	if al == 0 {
		goto s
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if de != fk {
		goto s
	}
	fl = Fn28009(m, al+16, e+16, de)
	a = m.M
	if fl == 0 {
		bi = ak
		goto O
	}
s:
	df = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if df == -1 {
		goto bQ
	}
	bh = df + bf
	dg = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if dg != e {
		ak = bh
		al = dg
		goto bP
	}
	bi = bh
O:
	bj = bi
P:
	K = bj
	goto N
Q:
	c4 = 0
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if e9&4 != 0 {
		goto bR
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+(fd|J)<<2)))
	if c7 == -1 {
		bc = c4
		goto t
	}
	c8 = c7
bS:
	aj = c8 + c6
	fe = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if fe != J {
		goto R
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if ff != 0 {
		goto R
	}
	bd = aj
S:
	z = bd
	goto h
bI:
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = e8
	goto Q
M:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < a2 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a2 <= 47 {
		goto bT
	}
bU:
	a3 = e + 16
	a4 = b + 76
	y = 0
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a5 = base.B2i32(cP == 45)
	cQ = a3 + a5
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	if base.B2i32(a6 == 48)&base.B2i32(2 <= uint32(af)) != 0 {
		n = y
		goto f
	}
	cR = af - a5
	if 10 < cR {
		n = y
		goto f
	}
	if base.B2i32(cR == 10)&base.B2i32(51 <= a6) != 0 {
		n = y
		goto f
	}
	a7 = a6 - 48
	*(*int32)(unsafe.Add(a, uint32(a4))) = a7
	if cP == 45 {
		goto bV
	}
	cS = 1
bW:
	if af != cS {
		goto bX
	}
	ag = a7
bY:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if e0 == 45 {
		goto bZ
	}
	if ag < 0 {
		n = y
		goto f
	}
b0:
	n = 1
f:
	if n == 0 {
		goto l
	}
	I = b + 12
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cY = 0
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if e1&4 != 0 {
		goto b1
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+(e5|ah)<<2)))
	if c1 == -1 {
		ba = cY
		goto u
	}
	c2 = c1
b2:
	ai = c2 + c0
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if e6 != ah {
		goto T
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if e7 != 0 {
		goto T
	}
	bb = ai
U:
	K = bb
	goto N
bJ:
	a1 = 0
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cO == a1 {
		J = a1
		goto Q
	}
	e = cO
	x = a1
	goto M
bT:
	if a2 != 45 {
		goto l
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((eY-58)&255) < 246 {
		goto l
	}
	goto bU
bV:
	cS = 2
	goto bW
bX:
	cT = a5 ^ -1 + af
	cU = a7
	a8 = cQ + 1
b3:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cV = (eZ - 48) & 255
	if 9 < uint32(cV) {
		n = y
		goto f
	}
	a9 = cU*10 + cV
	*(*int32)(unsafe.Add(a, uint32(a4))) = a9
	cW = 1
	cX = cT - cW
	if cX != 0 {
		cT = cX
		cU = a9
		a8 = a8 + cW
		goto b3
	}
	ag = a9
	goto bY
bZ:
	if ag-1 < 0 {
		n = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0 - ag
	goto b0
u:
	bb = ba
	goto U
b1:
	e2 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(ah) < uint32(e2) {
		goto b4
	}
b5:
	bb = 0
	goto U
b4:
	e3 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cZ = e3 + ah<<4
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+8)))
	if e4 != 0 {
		ba = cZ
		goto u
	}
	goto b5
b6:
	ba = cY
	goto u
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if c3 != -1 {
		c2 = c3
		goto b2
	}
	goto b6
t:
	bd = bc
	goto S
bR:
	fa = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if uint32(J) < uint32(fa) {
		goto b7
	}
b8:
	bd = 0
	goto S
b7:
	fb = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c5 = fb + J<<4
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+8)))
	if fc != 0 {
		bc = c5
		goto t
	}
	goto b8
b9:
	bc = c4
	goto t
R:
	c9 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if c9 != -1 {
		c8 = c9
		goto bS
	}
	goto b9
bM:
	fg = Fn11774(m, e)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = fh
	goto bN
bO:
	bj = 0
	goto P
bQ:
	bj = 0
	goto P
bK:
	fp = *(*int32)(unsafe.Add(a, uint32(z)))
	if fp == o-1 {
		goto r
	}
	goto bL
aH:
	L = h
	bl = dk
	goto A
aK:
	bn = dn
	bo = am << 5
	bp = bm
ca:
	if bn&1 == 0 {
		goto v
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if fv&4 != 0 {
		goto cb
	}
	fy = *(*int32)(unsafe.Add(a, uint32(h)+16))
	do = fy + bp
	dp = *(*int32)(unsafe.Add(a, uint32(do+4)))
	if dp != 0 {
		goto cc
	}
	fB = *(*int32)(unsafe.Add(a, uint32(do)))
	fC = Fn11319(m, L, fB)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
v:
	dq = 1
	dr = int32(uint32(bn) >> (uint(dq) % 32))
	if dr != 0 {
		bn = dr
		bo = bo + dq
		bp = bp + cJ
		goto ca
	}
	goto aL
cb:
	fw = Fn11319(m, L, bo)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto v
cc:
	fz = Fn11316(m, L, dp)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto v
m:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	fI = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = fI + 1
	goto c
B:
	Fn11320(m, b+12)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if bq == 0 {
		goto c
	}
	goto m
	goto m
}
func Fn9872(m *base.Module, l0 int32) {
	a := m.M
	var r, bB, c, b, bC, e, bD, E, ak, bE, al, bF, bG, am, bH, an int32
	var bI, ao, bJ, ap, aq, ar, as, at, bK, bL, bM, bN, bO, au, bP, av int32
	var bQ, aw, bR, ax, ay, az, bS, bT, bU, bV, bW, bX, aA, bY, aB, bZ int32
	var F, b0, aC, b1, aD, aE, b2, aF, b3, b4, aG, aH, b5, aI, b6, s int32
	var t, aJ, b7, b8, b9, aK, aL, ca, cb, u, cc, G, cd, ce, aM, aN int32
	var cf, H, cg, ch, k, ci, cj, ck, cl, cm, aO, I, cn, co, cp, cq int32
	var J, cr, cs, ct, cu, cv, cw, cx, aP, cy, aQ, cz, cA, cB, cC, aR int32
	var cD, cE, aS, aT, cF, aU, aV, cG, cH, cI, cJ, aW, K, cK, L, cL int32
	var cM, cN, cO, cP, l, cQ, f, cR, cS, cT, n, v, aX, cU, cV, cW int32
	var aY, cX, aZ, cY, a0, a1, w, cZ, c0, a2, N, i, O, c1, a3, c2 int32
	var g, d, P, x, c3, a4, Q, R, j, a5, S, a6, T, a7, U, a8 int32
	var a9, ba, V, c4, bb, W, bc, bd, y, c5, h, z, be, c6, c7, c8 int32
	var bf, c9, bg, da, bh, bi, A, db, dc, bj, X, Y, bk, dd, de, Z int32
	var aa, df, bl, ab, bm, B, C, dg, bn, dh, di, bo, ac, bp, ad, ae int32
	var o, af, dj, bq, dk, dl, br, ag, dm, bs, dn, ah, do, dp, dq, D int32
	var bt, dr, ds, dt, du, dv, dw, dx, bu, dy, dz, dA, p, dB, dC, dD int32
	var dE, dF, dG, bv, dH, bw, dI, dJ, ai, dK, dL, bx, dM, q, dN, dO int32
	var dP, dQ, dR, dS, by, dT, dU, dV, dW, dX, dY, dZ, bz, aj, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, bA, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh int32
	_, _, _, _, _, _ = bM, bT, bV, ca, cl, dd
	r = 0
	bB = m.G0
	c = bB - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == r {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(c) <= uint32(bC) {
		goto v
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(e) <= 511 {
		goto w
	}
	switch e - 512 {
	case 0:
		goto x
	case 1, 2:
		goto y
	case 3, 6, 7, 8, 14, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto b
	case 4:
		goto k
	case 5:
		goto z
	case 9:
		goto A
	case 10, 11:
		goto B
	case 12, 13:
		goto C
	case 15:
		goto D
	case 18:
		goto E
	case 37:
		goto F
	default:
	}
	switch e - 770 {
	case 0:
		goto k
	case 1:
		goto G
	default:
	}
	if e != 1028 {
		goto b
	}
	Fn9872(m, b+20)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
H:
	Fn11874(m, 64, 8903252, 0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11874(m, 64, 8765215, 0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn9882(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9690(m, b)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = Fn9668(m, c)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ed
	goto b
J:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if d6 == 1 {
		goto H
	}
	Fn9872(m, b+8)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if d8 != 64 {
		goto b
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	ea = Fn9881(m, c, d9, bA+8)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		goto b
	}
	goto c
y:
	Fn9872(m, b+8)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn9872(m, b+12)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
F:
	Fn9872(m, b+12)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
k:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if dZ != 516 {
		goto K
	}
	bz = 12
L:
	aj = *(*int32)(unsafe.Add(a, uint32(bz+b)))
	if aj == 0 {
		goto b
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if d0 != 3 {
		goto b
	}
	Fn9872(m, aj+16)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto b
D:
	Fn9872(m, b+8)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn9872(m, b+12)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
M:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dV = Fn9880(m, c, dU)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 0 {
		goto c
	}
	goto b
z:
	bw = b + 8
	Fn9872(m, bw)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn9872(m, b+12)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if dK != 64 {
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if dL != 6 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if dM != 64 {
		goto b
	}
	q = Fn9878(m, bx)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dP = Fn9879(m, c, q, dO)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if dR&64 != 0 {
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	by = dS - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto l
	}
	Fn9443(m, q)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
l:
	if dP != 0 {
		goto c
	}
	goto b
N:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+2)))
	dA = *(*int32)(unsafe.Add(a, _consts[58]))
	p = Fn9876(m, dy, dz, c+16, 1, dA)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dD = Fn9877(m, c, p, dC)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dF&64 != 0 {
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = dG - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto m
	}
	Fn9443(m, p)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
m:
	if dD != 0 {
		goto c
	}
	goto b
O:
	if e != 0 {
		goto b
	}
	dw = Fn9875(m, c, b)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 0 {
		goto c
	}
	goto b
P:
	du = Fn9874(m, c, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto c
	}
	goto b
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cJ == 0 {
		goto I
	}
	aW = b + 12
	K = b + 8
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cK&1 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if cL != 512 {
		goto n
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	cN = cM | 1
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(cN)
n:
	Fn9872(m, K)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn9872(m, aW)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if cQ != 64 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(aW)))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if cR != 64 {
		goto b
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	switch cS - 6 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		goto b
	}
G:
	aP = b + 8
	Fn9872(m, aP)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if cz != 64 {
		goto S
	}
	aR = 8
	cD = Fn11668(m, aQ+aR)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto T
	}
	aS = aR
U:
	aT = aP + aS
	cF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cF != 0 {
		goto V
	}
	aU = -4
W:
	aV = aT + aU
	cG = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	Fn9690(m, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cG
	Fn9872(m, l0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
E:
	aO = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if cn == 512 {
		goto X
	}
Y:
	Fn9872(m, aO)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(aO)))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if cr != 64 {
		goto Z
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ct == 1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn9690(m, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
ab:
	Fn9872(m, b+8)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if cd != 64 {
		goto b
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	if ce == 259 {
		goto ac
	}
	aM = -1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aM
	aN = G + 8
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	switch cf - 6 {
	case 0:
		goto ae
	case 1:
		goto b
	default:
	}
af:
	ck = *(*int32)(unsafe.Add(a, _consts[59]))
	cl = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, c+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto c
ag:
	Fn9872(m, b+8)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if b6 != 64 {
		goto b
	}
	s = aI + 8
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	switch t - 13 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	if t != 52 {
		goto f
	}
ai:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if b9 == 5 {
		u = r
		goto g
	}
f:
	if t == 14 {
		goto aj
	}
	aK = 0
ak:
	if t == 13 {
		goto al
	}
	aL = aK
am:
	ca = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	u = 1
g:
	if u != 0 {
		goto c
	}
	goto b
C:
	Fn9872(m, b+8)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aA = b + 12
	Fn9872(m, aA)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if bZ != 64 {
		goto b
	}
	F = Fn11668(m, aB+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	b1 = base.B2i32(aC == 525)
	if F^b1 == 0 {
		goto an
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aA)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if b2 != 64 {
		goto b
	}
	aF = Fn11668(m, aE+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if b4 == 525 {
		goto ao
	}
	if aF&F != 0 {
		goto ap
	}
	aH = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	goto c
B:
	Fn9872(m, b+8)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	au = b + 12
	Fn9872(m, au)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if bQ != 64 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bR != 64 {
		goto b
	}
	ax = 8
	ay = aw + ax
	az = av + ax
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if bS == 522 {
		goto ar
	}
	bV = Fn11698(m, c, ay, az)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
as:
	goto c
A:
	Fn9872(m, b+8)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	am = b + 12
	Fn9872(m, am)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bI != 64 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(am)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if bJ != 64 {
		goto b
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	aq = 8
	ar = an + aq
	as = ao + aq
	at = Fn9870(m, ap, ar, as)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if at == 0 {
		goto at
	}
au:
	if at^1 != 0 {
		goto c
	}
	goto b
av:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bD == 0 {
		goto b
	}
	E = b + 12
	ak = 0
aw:
	Fn9872(m, E)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	al = ak + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(al) < uint32(bF) {
		E = E + 4
		ak = al
		goto aw
	}
	goto b
w:
	switch e - 257 {
	case 0:
		goto N
	case 1, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17:
		goto b
	case 2, 3:
		goto ab
	case 4:
		goto J
	case 12:
		goto ag
	case 18:
		goto M
	default:
	}
	switch e - 128 {
	case 0:
		goto av
	case 1:
		goto P
	default:
		goto O
	}
a:
	return
at:
	bL = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[60])))
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, as)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto au
ar:
	bT = Fn11697(m, c, ay, az)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto as
an:
	if aC == 525 {
		goto ax
	}
	aD = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	goto c
ax:
	aD = 3
	goto ay
ao:
	if (aF|F)&1 != 0 {
		goto az
	}
	aG = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	goto c
az:
	aG = 3
	goto aA
ap:
	aH = 3
	goto aq
ah:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aJ == 6 {
		goto f
	}
	if uint32(aJ) < 4 {
		u = r
		goto g
	}
	b7 = Fn9869(m, s)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto f
	}
	u = r
	goto g
aj:
	aK = 8569
	goto ak
al:
	aL = 8568
	goto am
ac:
	aM = 1
	goto ad
ae:
	H = *(*int32)(unsafe.Add(a, uint32(aN)))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(H)+16)))
	if 57 < cg {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = 0
	ci = Fn11638(m, H+16, ch, k, k, k, k, k)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto b
	}
	goto af
X:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	cp = co | 1
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(cp)
	goto Y
Z:
	Fn9872(m, b+12)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
aa:
	Fn9872(m, b+12)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn9690(m, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
S:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cA != 0 {
		goto aB
	}
aC:
	Fn9872(m, b+16)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
aB:
	Fn9872(m, b+12)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aC
T:
	aS = 4
	goto U
V:
	aU = 0
	goto W
Q:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch dl - 4 {
	case 0:
		goto aD
	default:
		goto b
	case 2:
		goto aE
	}
R:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch cT - 4 {
	case 0:
		goto aF
	default:
		goto b
	case 2:
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < P {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P <= 47 {
		goto aG
	}
aH:
	a4 = 16
	Q = d + a4
	R = c + a4
	j = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = base.B2i32(a5 == 45)
	a6 = Q + S
	T = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	if base.B2i32(T == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		h = j
		goto d
	}
	a7 = x - S
	if 10 < a7 {
		h = j
		goto d
	}
	if base.B2i32(a7 == 10)&base.B2i32(51 <= T) != 0 {
		h = j
		goto d
	}
	U = T - 48
	*(*int32)(unsafe.Add(a, uint32(R))) = U
	if a5 == 45 {
		goto aI
	}
	a8 = 1
aJ:
	if x != a8 {
		goto aK
	}
	y = U
aL:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c5 == 45 {
		goto aM
	}
	if y < 0 {
		h = j
		goto d
	}
aN:
	h = 1
d:
	if h == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = 0
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if c6&4 != 0 {
		goto aO
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	da = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+(da|z)<<2)))
	if bh == -1 {
		X = be
		goto h
	}
	bi = bh
aP:
	A = bi + bg
	db = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if db != z {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if dc != 0 {
		goto o
	}
	Y = A
p:
	o = Y
aQ:
	if o == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if bq&65280 == 0 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = dk + 1
	goto c
aF:
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = 0
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if cU&4 != 0 {
		goto aR
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+(cY|v)<<2)))
	if a0 == -1 {
		N = aX
		goto i
	}
	a1 = a0
aS:
	w = a1 + aZ
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cZ != v {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if c0 != 0 {
		goto q
	}
	i = w
r:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if a3&65280 == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c2 + 1
	goto c
i:
	i = N
	goto r
aR:
	cV = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(v) < uint32(cV) {
		goto aT
	}
aU:
	i = 0
	goto r
aT:
	cW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aY = cW + v<<4
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if cX != 0 {
		N = aY
		goto i
	}
	goto aU
aV:
	N = aX
	goto i
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if a2 != -1 {
		a1 = a2
		goto aS
	}
	goto aV
e:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk == 0 {
		goto aW
	}
	Z = bk
aX:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	df = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aa+(df|Z)<<2)))
	if bl == -1 {
		goto aY
	}
	ab = bl + aa
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if bm == d {
		ad = ab
		goto s
	}
	B = ab
	C = bm
aZ:
	dg = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if dg != Z {
		goto j
	}
	if C == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bn != dh {
		goto j
	}
	di = Fn28009(m, C+16, d+16, bn)
	a = m.M
	if di == 0 {
		ad = B
		goto s
	}
j:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bo == -1 {
		goto a0
	}
	ac = bo + aa
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bp != d {
		B = ac
		C = bp
		goto aZ
	}
	ad = ac
s:
	ae = ad
t:
	o = ae
	goto aQ
aG:
	if P != 45 {
		goto e
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((c3-58)&255) < 246 {
		goto e
	}
	goto aH
aI:
	a8 = 2
	goto aJ
aK:
	a9 = S ^ -1 + x
	ba = U
	V = a6 + 1
a1:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bb = (c4 - 48) & 255
	if 9 < uint32(bb) {
		h = j
		goto d
	}
	W = ba*10 + bb
	*(*int32)(unsafe.Add(a, uint32(R))) = W
	bc = 1
	bd = a9 - bc
	if bd != 0 {
		a9 = bd
		ba = W
		V = V + bc
		goto a1
	}
	y = W
	goto aL
aM:
	if y-1 < 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - y
	goto aN
h:
	Y = X
	goto p
aO:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(z) < uint32(c7) {
		goto a2
	}
a3:
	Y = 0
	goto p
a2:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = c8 + z<<4
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if c9 != 0 {
		X = bf
		goto h
	}
	goto a3
a4:
	X = be
	goto h
o:
	bj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bj != -1 {
		bi = bj
		goto aP
	}
	goto a4
aW:
	dd = Fn11774(m, d)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = de
	goto aX
aY:
	ae = 0
	goto t
a0:
	ae = 0
	goto t
u:
	if D < 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if uint32(dr) <= uint32(D) {
		goto b
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bt+D)+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	dt = *(*int32)(unsafe.Add(a, uint32(ds<<2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	goto c
aE:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dm = int32(*(*int8)(unsafe.Add(a, uint32(ag)+16)))
	if 57 < dm {
		goto b
	}
	bs = 16
	dn = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = 0
	do = Fn11638(m, ag+bs, dn, c+bs, ah, 1, ah, ah)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do != 4 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = dq
	goto u
aD:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	D = br
	goto u
K:
	bz = 16
	goto L
}
func Fn12341(m *base.Module, l0 int32) {
	a := m.M
	var bs, g, u, v, bt, bu, bv, at, bw, bx, by, bz, bA, i, b, bB int32
	var au, av, aw, ax, w, bC, ay, U, V, az, bD, aA, x, aB, W, X int32
	var aC, bE, aD, y, aE, z, bF, aF, Y, aG, aH, aI, aJ, A, bG, bH int32
	var B, C, bI, bJ, aK, bK, bL, bM, bN, aL, bO, aM, bP, bQ, bR, aN int32
	var bS, D, aO, h, aP, E, Z, r, F, aQ, bT, bU, bV, bW, bX, aa int32
	var bY, j, k, d, aR, bZ, c, b0, b1, b2, aS, G, aT, aU, b3, b4 int32
	var b5, b6, b7, aV, ab, ac, aW, b8, aX, H, b9, ca, cb, l, o, cc int32
	var aY, aZ, ad, ae, af, cd, a0, a1, ag, a2, a3, I, a4, a5, J, a6 int32
	var ah, a7, a8, ai, a9, ba, bb, aj, n, ce, ak, cf, s, cg, K, ch int32
	var ci, cj, ck, cl, f, cm, L, cn, co, cp, cq, cr, bc, al, bd, N int32
	var cs, ct, O, be, cu, cv, cw, P, bf, cx, bg, cy, bh, cz, cA, bi int32
	var bj, bk, am, cB, bl, cC, cD, cE, cF, an, cG, cH, cI, Q, bm, e int32
	var q, cJ, ao, ap, aq, t, cK, cL, cM, cN, R, S, bn, p, bo, cO int32
	var bp, cP, cQ, cR, T, cS, cT, cU, cV, bq, ar, br, as, cW, cX, cY int32
	var cZ, c0 int32
	_, _, _, _, _, _ = by, bM, bW, b5, cJ, cX
	bs = m.G0
	g = bs - 48
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bt != 60 {
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if bu != 63 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	at = 2
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = v + at
	bw = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bw + at
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if bx == 0 {
		goto B
	}
C:
	bA = m.G0
	i = bA - 48
	m.G0 = i
	b = Fn12319(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au|32 != 120 {
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if av|32 != 109 {
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aw|32 != 108 {
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if au != 120 {
		goto k
	}
	if av != 109 {
		goto k
	}
	if aw != 108 {
		goto k
	}
	if ax != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 9305617
	w = 0
	Fn12393(m, l0, 1, 64, 3, w, w, w, w, 8580673, i+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
c:
	m.G0 = i + 48
	if b != 0 {
		goto D
	}
	Fn12396(m, l0, 46, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
b:
	m.G0 = g + 48
	return
B:
	by = Fn12398(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		goto C
	}
a:
	return
E:
	Fn12396(m, l0, 64, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto c
h:
	if b == 0 {
		goto u
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aF == 0 {
		goto u
	}
	Y = b
	aG = aF
F:
	if 58 == aG {
		goto G
	}
	aH = Y + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI != 0 {
		Y = aH
		aG = aI
		goto F
	}
u:
	aJ = 0
H:
	if aJ == 0 {
		goto c
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = A
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	Fn12393(m, l0, 3, 205, 2, b, A, A, A, 9346933, i)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto c
t:
	ay = 8486331
	if b == ay {
		goto I
	}
	if b == 0 {
		goto J
	}
	U = b
	V = ay
K:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if az != bD {
		goto L
	}
	aA = 1
	if az != 0 {
		U = U + aA
		V = V + aA
		goto K
	}
	x = 1
l:
	if x != 0 {
		goto c
	}
	aB = 8715072
	if b == aB {
		goto M
	}
	if b == 0 {
		goto N
	}
	W = b
	X = aB
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aC != bE {
		goto P
	}
	aD = 1
	if aC != 0 {
		W = W + aD
		X = X + aD
		goto O
	}
	y = 1
m:
	if y != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	aE = 1
	z = 0
	Fn12393(m, l0, aE, 64, aE, z, z, z, z, 9347427, i+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto h
k:
	if ax == 0 {
		goto E
	}
	goto t
I:
	x = 1
	goto l
J:
	x = 0
	goto l
L:
	x = 0
	goto l
M:
	y = 1
	goto m
N:
	y = 0
	goto m
P:
	y = 0
	goto m
G:
	aJ = Y
	goto H
D:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bI != 63 {
		goto v
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bJ != 62 {
		goto v
	}
	aK = 2
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = C + aK
	bK = *(*int32)(unsafe.Add(a, uint32(B)+32))
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = bK + aK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if bL == 0 {
		goto Q
	}
R:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bO != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if aM == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aM].(func(*base.Module, int32, int32, int32))(m, bP, b, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
v:
	bR = *(*int32)(unsafe.Add(a, _consts[61]))
	aN = m.T0[bR].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if aN != 0 {
		goto S
	}
	Fn12391(m, l0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
Q:
	bM = Fn12398(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto R
S:
	if bv&524288 != 0 {
		goto T
	}
	D = 10000000
U:
	aO = 0
V:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	E = aP
	Z = aP
	r = aO
W:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F == 32 {
		goto n
	}
	if 2 <= uint32((F-9)&255) {
		goto X
	}
	if F != 10 {
		goto n
	}
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aQ
	bT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bT + aQ
Y:
	bq = r + 1
	if bq < r {
		goto Z
	}
	ar = bq
aa:
	br = 1
	as = E + br
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cW != 0 {
		E = as
		Z = Z + br
		r = ar
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = as
	cX = Fn12398(m, l0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aO = ar
	goto V
T:
	D = 1000000000
	goto U
n:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cV + 1
	goto Y
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	if 5 <= r {
		goto ac
	}
	if r != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b
	aa = 0
	Fn12393(m, l0, 1, 65, 3, b, aa, aa, aa, 9324651, g+32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
i:
	j = 100
	k = 0
	d = aN
ad:
	aR = Fn12402(m, l0, g+44)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if aR == 2097152 {
		goto ae
	}
	c = aR
af:
	if c <= 255 {
		goto ag
	}
	if uint32(c) < 55296 {
		goto e
	}
	if uint32(c-57344) < 8190 {
		goto e
	}
	if 1048576 <= uint32(c-65536) {
		goto o
	}
e:
	if uint32(k+5) < uint32(j) {
		goto ah
	}
	if 0 < j {
		goto ai
	}
	am = 1
aj:
	cB = *(*int32)(unsafe.Add(a, _consts[62]))
	bl = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if bl != 0 {
		Q = bl
		bm = am
		goto w
	}
	Fn12391(m, l0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[cE].(func(*base.Module, int32))(m, d)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
X:
	if F != 13 {
		goto ab
	}
	goto n
ac:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+52)))
	if bU&64 != 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 249 < bV-Z {
		goto i
	}
	bW = Fn12398(m, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto i
f:
	cT = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[cT].(func(*base.Module, int32))(m, d)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
ak:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	Fn12393(m, l0, 1, 47, 3, b, T, T, T, 9343905, g+16)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto f
o:
	goto ak
al:
	if c != 63 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+1)))
	if b2 != 62 {
		goto e
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(aS)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aT + aU
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = b3 + aU
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	if b4 == aS {
		goto am
	}
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if b7 != 0 {
		goto g
	}
	aV = 8746605
	if b == aV {
		goto ao
	}
	if b == 0 {
		goto ap
	}
	ab = b
	ac = aV
aq:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aW != b8 {
		goto ar
	}
	aX = 1
	if aW != 0 {
		ab = ab + aX
		ac = ac + aX
		goto aq
	}
	H = 1
p:
	if H == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[63]))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+363)))
	if ca&4 == 0 {
		goto g
	}
	if b9&-2 != 2 {
		goto g
	}
	cb = m.G0
	l = cb - 32
	m.G0 = l
	o = d
as:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aY = cc - 9
	if 23 < uint32(aY) {
		goto x
	}
	if int32(1)<<(uint(aY)%32)&8388627 == 0 {
		goto x
	}
	o = o + 1
	goto as
ae:
	c = 65533
	goto af
ag:
	if 31 < c {
		goto al
	}
	if 13 < uint32(c) {
		goto o
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto e
	}
	goto o
am:
	b5 = Fn12398(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto an
g:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if cy != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	if bh == 0 {
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[bh].(func(*base.Module, int32, int32, int32))(m, cz, b, d)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto f
ao:
	H = 1
	goto p
ap:
	H = 0
	goto p
ar:
	H = 0
	goto p
at:
	aZ = 8746615
	if o == aZ {
		goto y
	}
	if o == 0 {
		goto au
	}
	ad = o
	ae = aZ
	af = 6
av:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	a1 = cd - a0
	if a1 != 0 {
		a2 = a1
		goto aw
	}
	if af == 0 {
		goto y
	}
	ag = 1
	if a0 != 0 {
		ad = ad + ag
		ae = ae + ag
		af = af - ag
		goto av
	}
y:
	a2 = 0
aw:
	a3 = a2
ax:
	if a3 != 0 {
		goto j
	}
	I = o + 8
ay:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(I-1))))
	a5 = a4 - 9
	if 23 < uint32(a5) {
		goto z
	}
	if int32(1)<<(uint(a5)%32)&8388627 == 0 {
		goto z
	}
	I = I + 1
	goto ay
x:
	goto at
d:
	m.G0 = l + 32
	goto g
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	bf = 1
	Fn12393(m, l0, bf, 93, bf, d, P, P, P, 9313844, l)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto d
au:
	a3 = -1
	goto ax
az:
	if a4 != 61 {
		goto d
	}
	J = I
aA:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ah = a6 - 9
	if 30 < uint32(ah) {
		goto j
	}
	if int32(1)<<(uint(ah)%32)&8388627 != 0 {
		goto aB
	}
	if int32(1)<<(uint(ah)%32)&1107296256 == 0 {
		goto j
	}
	a7 = J + 1
	a8 = -1
	ai = a7
aC:
	a9 = 1
	ba = a8 + a9
	bb = ai + a9
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj == 0 {
		goto aD
	}
	if a6 != aj {
		a8 = ba
		ai = bb
		goto aC
	}
aD:
	if aj == 0 {
		goto j
	}
	n = Fn12688(m, a7, ba)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ak = bb
aE:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	switch cf {
	case 0:
		goto aF
	default:
	case 9, 10, 13, 32:
		goto aG
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	be = 1
	Fn12393(m, l0, be, 93, be, d, O, O, O, 9313844, l+16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[cv].(func(*base.Module, int32))(m, n)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto d
z:
	goto az
aB:
	J = J + 1
	goto aA
aF:
	if n == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	cg = m.G0
	K = cg - 16
	m.G0 = K
	Fn12462(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if n == 0 {
		N = s
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, _consts[64]))
	if ci != 0 {
		goto aH
	}
aI:
	ck = *(*int32)(unsafe.Add(a, _consts[65]))
	cl = *(*int32)(unsafe.Add(a, _consts[61]))
	f = m.T0[cl].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if f == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	co = Fn12689(m, n)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = co
	cq = Fn12689(m, n)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ck
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cq
	if s == bc {
		goto aK
	}
	al = s
aL:
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if bd != 0 {
		al = bd
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = f
	N = s
q:
	m.G0 = K + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = N
	cs = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[cs].(func(*base.Module, int32))(m, n)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto d
aG:
	ak = ak + 1
	goto aE
aH:
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	Fn12725(m, 9312011, K)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto aI
aJ:
	L = 0
	Fn12269(m, L, L, L, 20, L)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	N = s
	goto q
aK:
	N = f
	goto q
w:
	if uint32(c) <= 127 {
		goto aM
	}
	e = Q + k
	q = 0
	if e == q {
		R = q
		goto r
	}
	if c < 0 {
		R = q
		goto r
	}
	if 128 <= uint32(c) {
		goto aN
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	R = 1
r:
	S = R
s:
	bn = S + k
aO:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cO == 10 {
		goto aP
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = cQ + 1
aQ:
	cR = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bo + cR
	j = bm
	k = bn
	d = Q
	goto ad
ah:
	Q = d
	bm = j
	goto w
aR:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	an = 0
	Fn12393(m, l0, 1, 47, 3, b, an, an, an, 8882355, g)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[cH].(func(*base.Module, int32))(m, d)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
ai:
	if uint32(D) <= uint32(j) {
		goto aR
	}
	bi = 1
	bj = int32(uint32(j+bi) >> (uint(bi) % 32))
	if D-bj < j {
		goto aS
	}
	bk = bj + j
aT:
	am = bk
	goto aj
aS:
	bk = D
	goto aT
aM:
	*(*uint8)(unsafe.Add(a, uint32(Q+k))) = uint8(c)
	bn = k + 1
	goto aO
aN:
	cJ = base.B2i32(uint32(c) < 2048)
	if uint32(c) < 2048 {
		goto aU
	}
	if uint32(c) < 65536 {
		goto aV
	}
	if 1114111 < uint32(c) {
		R = q
		goto r
	}
	ao = 1
	ap = 240
	aq = 18
	t = 12
A:
	cK = ap | int32(uint32(c)>>(uint(aq)%32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cK)
	cL = int32(uint32(c)>>(uint(t)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cL)
	if uint32(c) < 2048 {
		goto aW
	}
	cM = int32(uint32(c)>>(uint(t-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cM)
	if ao == 0 {
		goto aX
	}
	cN = int32(uint32(c)>>(uint(t-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(cN)
	S = e + 4 - e
	goto s
aU:
	ao = q
	ap = 192
	aq = 6
	t = 0
	goto A
aV:
	ao = q
	ap = 224
	aq = 12
	t = 6
	goto A
aW:
	S = e + 2 - e
	goto s
aX:
	S = e + 3 - e
	goto s
aP:
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bp
	cP = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cP + bp
	goto aQ
Z:
	ar = 2147483647
	goto aa
}
func Fn12794(m *base.Module, l0 int32) {
	a := m.M
	var aD, o, P, aE, aF, aG, g, aH, s, bG, aI, Q, bH, bI, R, bJ int32
	var bK, S, aJ, aK, bL, bM, bN, t, T, aL, aM, aN, bO, f, aO, bP int32
	var e, aP, aQ, aR, aS, aT, aU, bQ, U, k, V, aV, aW, aX, aY, bR int32
	var W, c, aZ, a0, bS, bT, bU, bV, b, bW, a1, bX, h, a2, u, bY int32
	var a3, X, bZ, b0, Y, b1, b2, Z, a4, a5, aa, b3, A, a6, v, ab int32
	var a7, b4, a8, w, ac, ad, B, C, b5, b6, b7, b8, b9, ca, a9, cb int32
	var cc, ae, cd, D, E, ce, af, ag, ah, ba, cf, bb, x, cg, bc, ch int32
	var bd, ci, cj, ck, cl, ai, cm, be, aj, F, cn, co, cp, l, cq, cr int32
	var cs, ct, bf, cu, ak, cv, cw, cx, cy, cz, cA, bg, al, am, bh, cB int32
	var bi, G, cC, cD, cE, cF, d, cG, H, bj, cH, bk, cI, cJ, bl, cK int32
	var bm, bn, I, cL, cM, cN, cO, cP, cQ, bo, cR, cS, an, cT, J, K int32
	var cU, ao, ap, aq, bp, cV, bq, y, cW, br, cX, bs, cY, cZ, c0, c1 int32
	var ar, c2, bt, as, L, c3, c4, c5, n, c6, c7, c8, c9, bu, da, at int32
	var db, dc, dd, de, df, dg, dh, di, dj, bv, au, av, bw, dk, bx, N int32
	var by, dl, dm, dn, do, bz, dp, dq, i, bA, z, dr, bB, aw, ds, dt int32
	var ax, du, dv, ay, bC, az, bD, bE, bF, aA, aB, aC, p, q, j, dw int32
	var dx, dy, dz, dA, dB, dC, dD, O, r, dE, dF, dG, dH int32
	_ = cI
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aD
	P = aD
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch aE - 9 {
	case 0, 1, 4, 23:
		goto E
	default:
	case 37:
		goto F
	case 55:
		goto G
	}
	t = o + 1
	T = P
	aL = aE
H:
	aM = aL&255 - 9
	if 23 < uint32(aM) {
		goto o
	}
	if int32(1)<<(uint(aM)%32)&8388627 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	aN = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	t = t + aN
	T = T + aN
	aL = bO
	goto H
G:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+16)))
	if bM&2 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	Fn12793(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	return
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	s = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aH < s {
		goto J
	}
	if s <= 0 {
		goto K
	}
	if 178956970 < uint32(s) {
		goto p
	}
	aI = 1
	Q = int32(uint32(s+aI)>>(uint(aI)%32)) + s
L:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bI = *(*int32)(unsafe.Add(a, _consts[62]))
	R = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, bH, Q*12)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if R == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = R
	bK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	S = bK
	aJ = R
M:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S + 1
	aK = aJ + S*12
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = 2
	return
E:
	aF = 1
	aG = o + aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	o = aG
	P = P + aF
	goto D
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	return
J:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	S = aH
	aJ = bG
	goto M
K:
	Q = 10
	goto L
a:
	return
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	return
N:
	f = t - 1
	aO = 50000
	bP = m.G0
	e = bP - 16
	m.G0 = e
	aP = 58
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if aQ < 0 {
		goto O
	}
	aS = aQ & 255
	if aP == aS {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	aT = aS
P:
	aU = 0
	bQ = Fn12326(m, aT, aU)
	a = m.M
	if bQ == 0 {
		c = f
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aO) < uint32(U) {
		goto q
	}
	k = f + U
	V = aO - U
Q:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= aV {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	aX = Fn12706(m, k, e+12)
	a = m.M
	if aX < 0 {
		c = k
		goto c
	}
	aY = aX
S:
	bR = Fn12325(m, aY, aU)
	a = m.M
	if bR == 0 {
		c = k
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(V) < uint32(W) {
		goto q
	}
	k = k + W
	V = V - W
	goto Q
o:
	goto N
b:
	return
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	aa = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b3 < aa {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a6 = A - 9
	if 23 < uint32(a6) {
		w = c
		ac = A
		ad = aa
		goto j
	}
	if int32(1)<<(uint(a6)%32)&8388627 == 0 {
		w = c
		ac = A
		ad = aa
		goto j
	}
	v = c + 1
	ab = A
U:
	a7 = ab&255 - 9
	if 23 < uint32(a7) {
		goto r
	}
	if int32(1)<<(uint(a7)%32)&8388627 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	v = v + 1
	ab = b4
	goto U
s:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bW < 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if bX == 42 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	return
W:
	if c == 0 {
		goto s
	}
	if c == f {
		goto s
	}
	aZ = c - T
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a0 != 0 {
		goto X
	}
	bU = Fn12688(m, f, aZ)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b = bU
Y:
	if b != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	return
c:
	m.G0 = e + 16
	goto W
O:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	aR = Fn12706(m, f, e+12)
	a = m.M
	if 0 <= aR {
		aT = aR
		goto P
	}
	c = f
	goto c
q:
	c = 0
	goto c
R:
	aW = aV & 255
	if aP == aW {
		c = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	aY = aW
	goto S
X:
	bS = Fn12225(m, a0, f, aZ)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	b = bS
	goto Y
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1 + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if a2 < u {
		goto Z
	}
	if u <= 0 {
		goto aa
	}
	if 178956970 < uint32(u) {
		goto t
	}
	a3 = 1
	X = int32(uint32(u+a3)>>(uint(a3)%32)) + u
ab:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b0 = *(*int32)(unsafe.Add(a, _consts[62]))
	Y = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, bZ, X*12)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if Y == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Y
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Z = b2
	a4 = Y
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z + 1
	a5 = a4 + Z*12
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a5))) = 8
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	return
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Z = a2
	a4 = bY
	goto ac
aa:
	X = 10
	goto ab
j:
	switch ac&255 - 42 {
	case 0:
		goto ad
	default:
	case 16:
		goto ae
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bA < z {
		goto af
	}
	if z <= 0 {
		goto ag
	}
	if 178956970 < uint32(z) {
		goto u
	}
	bB = 1
	aw = int32(uint32(z+bB)>>(uint(bB)%32)) + z
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dt = *(*int32)(unsafe.Add(a, _consts[62]))
	ax = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, ds, aw*12)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if ax == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ax
	dv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ay = dv
	bC = ax
ai:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ay + 1
	az = bC + ay*12
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(az))) = 2
	return
aj:
	a8 = 1
	w = v - a8
	ac = ab
	ad = a8
	goto j
r:
	goto aj
d:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if dF != 0 {
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[dG].(func(*base.Module, int32))(m, r)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
k:
	if O == 0 {
		goto b
	}
	r = O
	goto d
e:
	if p == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx != 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[dy].(func(*base.Module, int32))(m, p)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
v:
	if q == 0 {
		O = j
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if dB != 0 {
		O = j
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[dC].(func(*base.Module, int32))(m, q)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if j != 0 {
		r = j
		goto d
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	p = aA
	q = aB
	j = aC
	goto e
w:
	bF = 0
	aA = bE
	aB = bF
	aC = bF
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	r = bD
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	if b != 0 {
		r = b
		goto d
	}
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if B != 58 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 2
	bg = 8887688
	if b == bg {
		goto al
	}
	if b == 0 {
		goto am
	}
	al = b
	am = bg
an:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bh != cB {
		goto ao
	}
	bi = 1
	if bh != 0 {
		al = al + bi
		am = am + bi
		goto an
	}
	G = 1
m:
	if G != 0 {
		goto ap
	}
	bv = 8786714
	if b == bv {
		goto aq
	}
	if b == 0 {
		goto ar
	}
	au = b
	av = bv
as:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bw != dk {
		goto at
	}
	bx = 1
	if bw != 0 {
		au = au + bx
		av = av + bx
		goto as
	}
	N = 1
n:
	if N == 0 {
		bD = b
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if dl != 0 {
		goto au
	}
	dm = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[dm].(func(*base.Module, int32))(m, b)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = do
av:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	if dp&2 != 0 {
		goto aw
	}
	Fn12793(m, l0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	return
ak:
	if ad|base.B2i32(B == 32) == 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	if b != 0 {
		r = b
		goto d
	}
	goto b
y:
	C = Fn12795(m, l0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b6 != 120 {
		goto f
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if b7 != 109 {
		goto f
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if b8 != 108 {
		goto f
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if b9 != 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if a9 == 0 {
		goto az
	}
	cb = Fn12225(m, a9, 8874834, -1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	l = cb
z:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto aA
	}
aB:
	if C == 0 {
		goto aC
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cz = Fn12792(m, l0, cy, 2, C, l)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto b
	}
	p = l
	q = C
	j = 0
	goto e
ax:
	if 13 < uint32(B) {
		goto y
	}
	if int32(1)<<(uint(B)%32)&9728 == 0 {
		goto y
	}
	goto ay
az:
	co = Fn12689(m, 8874834)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	l = co
	goto z
f:
	ae = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae < cd {
		goto aD
	}
	be = ae
aE:
	aj = be
	F = 0
A:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj < cn {
		l = F
		goto z
	}
	aA = F
	aB = C
	aC = b
	goto l
aD:
	D = 0
	E = ae
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = *(*int32)(unsafe.Add(a, uint32(ce+D+4)))
	if af == b {
		goto aG
	}
	if af == 0 {
		goto aH
	}
	if b == 0 {
		goto aI
	}
	ag = af
	ah = b
aJ:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ba != cf {
		goto aK
	}
	bb = 1
	if ba != 0 {
		ag = ag + bb
		ah = ah + bb
		goto aJ
	}
	x = 1
g:
	if x != 0 {
		goto aL
	}
	ai = E + 1
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai < cm {
		D = D + 8
		E = ai
		goto aF
	}
	be = ai
	goto aE
aG:
	x = 1
	goto g
aH:
	x = 0
	goto g
aI:
	x = 0
	goto g
aK:
	x = 0
	goto g
aL:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(cg+D)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if bd != 0 {
		goto aM
	}
	ck = Fn12689(m, bc)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aj = E
	F = ck
	goto A
aM:
	ci = Fn12225(m, bd, bc, -1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aj = E
	F = ci
	goto A
aA:
	cs = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[cs].(func(*base.Module, int32))(m, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aB
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cu != 42 {
		bE = l
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bf + 1
	ak = 0
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cw = Fn12792(m, l0, cv, 7, l, ak)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto b
	}
	p = l
	q = ak
	j = ak
	goto e
al:
	G = 1
	goto m
am:
	G = 0
	goto m
ao:
	G = 0
	goto m
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if cD == 0 {
		goto aN
	}
aO:
	d = Fn12795(m, l0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if d == 0 {
		goto aP
	}
	if bj&255 == 58 {
		goto aQ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	di = Fn12792(m, l0, dh, 2, d, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		r = d
		goto d
	}
	goto b
aN:
	cE = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[cE].(func(*base.Module, int32))(m, b)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aO
aP:
	if bj&255 != 42 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 1
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = 0
	cI = Fn12792(m, l0, cH, 8, bk, bk)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	return
aQ:
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + bl
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	bm = cK - 9
	if bl<<(uint(bm)%32)&8388627 != 0 {
		goto aR
	}
	bn = 0
aS:
	if bn != 0 {
		bD = d
		goto x
	}
	I = Fn12795(m, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cM != 120 {
		goto h
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cN != 109 {
		goto h
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cO != 108 {
		goto h
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if cP != 0 {
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if bo == 0 {
		goto aT
	}
	cR = Fn12225(m, bo, 8874834, -1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	n = cR
B:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if c7 == 0 {
		goto aU
	}
aV:
	if I == 0 {
		goto aW
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	df = Fn12792(m, l0, de, 2, I, n)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		goto b
	}
	p = n
	q = I
	j = 0
	goto e
aR:
	bn = base.B2i32(uint32(bm) <= 23)
	goto aS
aT:
	c4 = Fn12689(m, 8874834)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	n = c4
	goto B
h:
	an = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an < cT {
		goto aX
	}
	bt = an
aY:
	as = bt
	L = 0
C:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c3 <= as {
		aA = L
		aB = I
		aC = d
		goto l
	}
	n = L
	goto B
aX:
	J = 0
	K = an
aZ:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(cU+J+4)))
	if ao == d {
		goto a0
	}
	if ao == 0 {
		goto a1
	}
	if d == 0 {
		goto a2
	}
	ap = ao
	aq = d
a3:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bp != cV {
		goto a4
	}
	bq = 1
	if bp != 0 {
		ap = ap + bq
		aq = aq + bq
		goto a3
	}
	y = 1
i:
	if y != 0 {
		goto a5
	}
	ar = K + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar < c2 {
		J = J + 8
		K = ar
		goto aZ
	}
	bt = ar
	goto aY
a0:
	y = 1
	goto i
a1:
	y = 0
	goto i
a2:
	y = 0
	goto i
a4:
	y = 0
	goto i
a5:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	br = *(*int32)(unsafe.Add(a, uint32(cW+J)))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if bs != 0 {
		goto a6
	}
	c0 = Fn12689(m, br)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	as = K
	L = c0
	goto C
a6:
	cY = Fn12225(m, bs, br, -1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	as = K
	L = cY
	goto C
aU:
	c8 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[c8].(func(*base.Module, int32))(m, d)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aV
aW:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if da != 42 {
		bE = n
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu + 1
	at = 0
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = Fn12792(m, l0, db, 7, n, at)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		p = n
		q = at
		j = at
		goto e
	}
	goto b
aq:
	N = 1
	goto n
ar:
	N = 0
	goto n
at:
	N = 0
	goto n
au:
	bz = by
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	O = b
	goto k
af:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ay = bA
	bC = dr
	goto ai
ag:
	aw = 10
	goto ah
}
func Fn13436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aq, ar, C, as, w, at, au, av, D, aw, ax, ay, az, aA, aB int32
	var E, aC, aD, aE, aF, F, aG, aH, aI, aJ, aK, G, aL, n, o, p int32
	var q, r, aM, aN, aO, aP, aQ, aR, H, I, aS, aT, aU, J, aV, K int32
	var aW, aX, aY, L, aZ, N, a0, O, a1, a2, a3, P, a4, a5, a6, a7 int32
	var a8, a9, Q, R, S, x, b, ba, T, y, f, U, V, W, g, bb int32
	var bc, bd, be, X, bf, bg, z, Y, A, h, s, bh, bi, bj, t, Z int32
	var aa, ab, bk, bl, bm, ac, ad, ae, i, bn, j, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, u, bA, bB, af, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, ag, k, bP, bQ, bR, ah, bS, ai int32
	var bT, bU, bV, bW, aj, bX, ak, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, d, ch, ci, cj, al, am int32
	var ck, v, B, cl, l, an, cm, cn, ao, ap, e int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH int64
	c = 0
	switch l1 - 3 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		e = c
	case 3:
		goto q
	case 11:
		goto r
	case 51:
		goto s
	case 55, 56:
		goto t
	case 61:
		goto u
	case 62:
		goto v
	case 75:
		goto w
	case 76:
		goto x
	case 77:
		goto y
	case 78:
		goto z
	case 79:
		goto A
	case 80:
		goto B
	case 85:
		goto C
	case 86:
		goto D
	case 88:
		goto E
	case 89:
		goto F
	case 94:
		goto G
	case 95:
		goto H
	case 98:
		goto I
	case 99:
		goto J
	case 101:
		goto K
	case 102:
		goto L
	case 103:
		goto M
	case 104:
		goto N
	case 112:
		goto O
	case 113:
		goto P
	case 114:
		goto Q
	case 115:
		goto R
	case 124:
		goto S
	case 125:
		goto T
	case 126:
		goto U
	case 134:
		goto V
	case 135:
		goto W
	case 136:
		goto X
	}
b:
	return e
Q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if d == 0 {
		goto c
	}
	switch l2 - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
c:
	ap = 0
aa:
	e = ap
	goto b
P:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	cf = Fn13472(m, ce, l3)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	return cf
O:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cd
	return 1
D:
	if l2 != 0 {
		goto ab
	}
	b9 = Fn13470(m, 0, l0, l3)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	return b9
C:
	if l2 != 0 {
		goto ac
	}
	b5 = Fn13468(m, 0, l0, l3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	return b5
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	Fn16595(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	return 1
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if l2 != 0 {
		goto h
	}
	if ak != 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b0
	return 1
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if ag != 0 {
		ai = ag
		goto i
	}
	k = Fn16511(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if k != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = k
	if k != 0 {
		ai = k
		goto i
	}
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4609, 8703678)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 20, 524303, ah, ah)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	return 0
W:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+60)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bO
	return 1
V:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+64)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bM
	return 1
N:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bJ = Fn13487(m, bI, l3, 1, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	return bJ
M:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bG = Fn13487(m, bF, l3, 0, l2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	return bG
L:
	bD = Fn13486(m, 0, l0, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	return bD
K:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Fn15908(m, bA, 8988994, 5049)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = 0
	if l2 == 0 {
		goto af
	}
	if l3 == 0 {
		goto ag
	}
	if 255 < uint32(l2) {
		e = c
		goto b
	}
	af = Fn15922(m, l3, l2, 8988994, 5056)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = af
	if af == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = l2
	return 1
J:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	by = Fn13728(m, l0, bx, l3, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	return by
I:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bv = Fn13731(m, bu, l3, l2, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	return bv
H:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bs = Fn13728(m, l0, br, l3, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	return bs
G:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bp = Fn13731(m, bo, l3, l2, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	return bp
X:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+980))
	if x < 0 {
		j = c
		goto d
	}
	if S == 0 {
		j = c
		goto d
	}
	if l3 == 0 {
		j = c
		goto d
	}
	b = Fn16514(m, 9141)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if b != 0 {
		goto ah
	}
ai:
	if b != 0 {
		goto aj
	}
ak:
	if b == 0 {
		j = c
		goto d
	}
	if x != 0 {
		goto al
	}
am:
	Fn16531(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if b == 0 {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	z = bg
ao:
	if z <= 0 {
		i = 1
		goto e
	}
	Y = 0
	A = Y
	h = Y
ap:
	s = 0
	if b == s {
		t = s
		goto f
	}
	if h < 0 {
		t = s
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if bh <= h {
		t = s
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+h<<2)))
	t = bj
f:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+16)))
	if l2 == 0 {
		goto aq
	}
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	bl = Fn16524(m, l3, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if 0 < bl {
		ac = aa
		goto j
	}
	i = 0
e:
	if b != 0 {
		goto as
	}
at:
	Fn16527(m, b, 9144)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	j = i
d:
	return j
F:
	a8 = Fn13700(m, l0, l0+400, l0+396, l0+408, l0+404, l0+416, l0+412, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return a8
E:
	a6 = Fn13699(m, l0+400, l0+396, l0+408, l0+404, l0+416, l0+412, l3, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	return a6
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = l2
	return 1
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = l3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = a5 | 32
	return 1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = 9047
	N = *(*int32)(unsafe.Add(a, uint32(l0)+568))
	if N != 0 {
		goto au
	}
av:
	O = Fn15919(m, l3, 8988994, 4535)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = O
	if O != 0 {
		goto aw
	}
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4536, 8703678)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 20, 786691, P, P)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 0
x:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = aP | 32
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	Fn15908(m, aQ, 8988994, 4518)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = H
	I = 1
	if l3 == H {
		e = I
		goto b
	}
	aS = Fn28022(m, l3)
	a = m.M
	if uint32(aS-256) <= 4294967040 {
		goto ax
	}
	K = Fn15919(m, l3, 8988994, 4526)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = K
	if K != 0 {
		e = I
		goto b
	}
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4527, 8703678)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 20, 786691, L, L)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	return 0
T:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aO
	return 1
U:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN
	return 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = l3
	return 1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = l2
	return 1
S:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	return aM
t:
	if l3 == 0 {
		goto ay
	}
	if l2 != 80 {
		goto az
	}
	n = l0 + 344
	if l1 == 59 {
		goto aA
	}
	cy = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cz
	q = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	cA = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = cD
	r = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	cE = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+56)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(r)+48))
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(r)+56))
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = cH
	return 1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = l3
	return 1
p:
	if l3 == 0 {
		goto aB
	}
	aH = Fn13757(m, l0+400, l0+396, l0+408, l0+404, l0+416, l0+412, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return aH
R:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = l2
	return 1
q:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4439, 8703678)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 20, 786689, E, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return 0
o:
	if l3 == 0 {
		goto aC
	}
	w = Fn13756(m, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if w == 0 {
		goto aD
	}
	ax = Fn13609(m, l0, w)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto aE
	}
	Fn15665(m, w)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return 0
aC:
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4424, 8703678)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 20, 786690, C, C)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		return 0
	}
a:
	return 0
aD:
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4429, 8703678)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 20, 524293, D, D)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return 0
aE:
	return 1
aB:
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4449, 8703678)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 20, 786690, F, F)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return 0
ay:
	return 80
az:
	Fn15026(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4471, 8703678)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 20, 325, G, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return 0
aA:
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cp
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = ct
	p = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+56))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+64))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+72))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = cx
	return 1
ax:
	Fn15026(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4523, 8703678)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 20, 357, J, J)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return 0
au:
	Fn15908(m, N, 8988994, 4534)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto av
aw:
	return 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9142
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9143
	goto ak
al:
	T = 0
	y = T
	f = S
aF:
	U = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if U <= R {
		goto k
	}
	if R <= T {
		goto k
	}
	if 0 < U {
		goto g
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if Q <= V {
		goto l
	}
	if Q <= 0 {
		goto l
	}
	if 0 < V {
		goto g
	}
l:
	W = 0
	g = Fn15905(m, 8, 8989007, 987)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if g == 0 {
		i = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	bc = Fn16524(m, b, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if 0 < bc {
		goto g
	}
	Fn15908(m, g, 8989007, 992)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	i = W
	goto e
g:
	X = y + 1
	if x != X {
		y = X
		f = f + 40
		goto aF
	}
	goto am
an:
	z = -1
	goto ao
aG:
	i = ad
	goto e
j:
	ad = 1
	ae = h + ad
	if z != ae {
		A = ac
		h = ae
		goto ap
	}
	goto aG
aq:
	ab = 65535
	if aa&ab == A&ab {
		ac = A
		goto j
	}
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9143
	goto at
af:
	return 1
ag:
	return 1
i:
	bT = Fn16524(m, ai, l3)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto aH
	}
	Fn15026(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn15027(m, 8988994, 4614, 8703678)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 20, 524303, aj, aj)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	return 0
ad:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 9048
	goto ae
aH:
	return 1
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	return 1
ac:
	b3 = Fn13469(m, 0, l0, l3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	return b3
ab:
	b7 = Fn13471(m, 0, l0, l3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	return b7
m:
	if uint32(B) <= uint32(v) {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = cl + v*20
	an = B - v
aI:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if cm == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cn == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	ap = 1
	goto aa
Y:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+24))
	v = 0
	B = ck
	goto m
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = base.I32_div_s(ch-ci, int32(20))
	al = cj + 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(al) < uint32(am) {
		v = al
		B = am
		goto m
	}
	goto c
n:
	ao = an - 1
	if ao != 0 {
		l = l + 20
		an = ao
		goto aI
	}
	goto c
	goto c
}
func Fn13690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bH, g, bI, f, v, ah, bJ, bK, bL, bM, bN, h, bO, bP, bQ, ai int32
	var bR, b, aj, w, ak, bS, al, am, i, bT, bU, bV, x, bW, bX, bY int32
	var bZ, an, b0, e, ao, y, ap, b1, aq, ar, j, b2, b3, b4, as, b5 int32
	var b6, b7, b8, at, b9, au, z, av, ca, aw, ax, A, cb, cc, ay, cd int32
	var ce, az, cf, aA, B, aB, cg, aC, aD, C, ch, ci, cj, ck, aE, cl int32
	var aF, D, aG, cm, aH, aI, k, cn, co, cp, cq, aJ, cr, aK, E, aL int32
	var cs, aM, aN, l, ct, cu, cv, cw, aO, cx, aP, F, aQ, cy, aR, aS int32
	var n, cz, cA, cB, cC, aT, cD, aU, G, aV, cE, aW, aX, o, cF, cG int32
	var cH, cI, aY, cJ, aZ, H, a0, cK, a1, a2, p, cL, cM, cN, cO, a3 int32
	var cP, a4, I, a5, cQ, a6, a7, q, cR, cS, cT, cU, a8, cV, a9, J int32
	var ba, cW, bb, bc, r, cX, cY, cZ, c0, bd, c1, s, be, K, bf, c2 int32
	var bg, bh, L, c3, c4, c5, c6, N, c7, O, bi, P, bj, c8, bk, bl int32
	var Q, c9, da, db, dc, R, dd, bm, de, df, dg, S, dh, bn, bo, T int32
	var bp, di, bq, br, U, V, dj, dk, dl, dm, W, dn, bs, X, bt, do int32
	var bu, bv, Y, Z, dp, dq, dr, ds, aa, dt, ab, t, du, dv, ac, dw int32
	var bw, dx, dy, dz, bx, by, dA, u, dB, dC, ad, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, bz, dT, bA, dU, dV int32
	var dW, bB, dX, dY, dZ, bC, d0, d1, d2, d3, d4, d5, bD, d6, d7, bE int32
	var d8, d9, ea, eb, ec, bF, ed, bG, ee, ef, ae, af, c, d, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ag int32
	_, _, _, _, _, _, _ = dy, dH, dV, dY, d1, ea, ee
	bH = m.G0
	g = bH - 16
	m.G0 = g
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(f)+996))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+992))
	if v == ah {
		goto A
	}
	ai = ah
B:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+988))
	b = bR + ai*60
	if l0 == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto c
	}
	w = l0
	ak = aj
C:
	bS = Fn28015(m, 8825586, ak)
	a = m.M
	if bS == 0 {
		goto D
	}
	al = w + 20
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 0 {
		w = al
		ak = am
		goto C
	}
c:
	i = 0
E:
	if i != 0 {
		goto F
	}
G:
	Fn15026(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15027(m, 8989007, 436, 8536840)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 20, 524550, x, x)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ae = b
	af = x
H:
	if ae == 0 {
		ag = af
		goto d
	}
	c = ae
	d = af
b:
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn15908(m, eg, 8989007, 658)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15908(m, ei, 8989007, 660)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, ek, 8989007, 662)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn15908(m, em, 8989007, 664)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15908(m, eo, 8989007, 666)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn15908(m, eq, 8989007, 668)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15908(m, es, 8989007, 670)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn15908(m, eu, 8989007, 672)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn15908(m, ew, 8989007, 674)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	ag = d
d:
	m.G0 = g + 16
	return ag
A:
	if v == 0 {
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+988))
	bM = Fn15813(m, bL, v+10, 60, 8989007, 422)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	h = bM
J:
	if h == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+988)) = h
	bO = *(*int32)(unsafe.Add(a, uint32(f)+996))
	base.MemoryFill(m, h+bO*60, int32(0), int32(600))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+996))
	*(*int32)(unsafe.Add(a, uint32(f)+996)) = bP + 10
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+992))
	ai = bQ
	goto B
I:
	bJ = Fn15810(m, 10, 60, 8989007, 417)
	a = m.M
	bK = m.ExcPending
	if bK == 0 {
		h = bJ
		goto J
	}
a:
	return 0
K:
	ag = 0
	goto d
L:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, bX, 8989007, 439)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = Fn15919(m, bZ, 8989007, 440)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	e = 0
	if an == e {
		c = b
		d = e
		goto b
	}
	if l0 == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao == 0 {
		goto e
	}
	y = l0
	ap = ao
M:
	b1 = Fn28015(m, 8825965, ap)
	a = m.M
	if b1 == 0 {
		goto N
	}
	aq = y + 20
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		y = aq
		ap = ar
		goto M
	}
e:
	j = 0
O:
	if j != 0 {
		goto P
	}
Q:
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8989007, 446, 8536840)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	as = 0
	Fn15028(m, 20, 524550, as, as)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = b
	d = e
	goto b
D:
	i = w
	goto E
F:
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bT == 4 {
		goto L
	}
	goto G
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, b6, 8989007, 449)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = Fn15919(m, b8, 8989007, 450)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at == 0 {
		c = b
		d = e
		goto b
	}
	if l0 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au == 0 {
		goto f
	}
	z = l0
	av = au
S:
	ca = Fn28015(m, 8457639, av)
	a = m.M
	if ca == 0 {
		goto T
	}
	aw = z + 20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		z = aw
		av = ax
		goto S
	}
f:
	A = 0
U:
	if A == 0 {
		goto g
	}
	cb = Fn15979(m, A, g+12)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(ay) < 65536 {
		goto V
	}
g:
	Fn15026(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15027(m, 8989007, 459, 8536840)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	az = 0
	Fn15028(m, 20, 524550, az, az)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	c = b
	d = e
	goto b
N:
	j = y
	goto O
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b2 == 4 {
		goto R
	}
	goto Q
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ay)
	if l0 == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA == 0 {
		goto h
	}
	B = l0
	aB = aA
W:
	cg = Fn28015(m, 8507895, aB)
	a = m.M
	if cg == 0 {
		goto X
	}
	aC = B + 20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		B = aC
		aB = aD
		goto W
	}
h:
	C = 0
Y:
	if C != 0 {
		goto Z
	}
aa:
	Fn15026(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn15027(m, 8989007, 467, 8536840)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aE = 0
	Fn15028(m, 20, 524550, aE, aE)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	c = b
	d = e
	goto b
T:
	A = z
	goto U
ab:
	if l0 == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF == 0 {
		goto i
	}
	D = l0
	aG = aF
ac:
	cm = Fn28015(m, 8891400, aG)
	a = m.M
	if cm == 0 {
		goto ad
	}
	aH = D + 20
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 0 {
		D = aH
		aG = aI
		goto ac
	}
i:
	k = 0
ae:
	if k == 0 {
		goto af
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cn != 4 {
		c = b
		d = e
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, co, 8989007, 478)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aJ = Fn15919(m, cq, 8989007, 479)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	if aJ == 0 {
		c = b
		d = e
		goto b
	}
ag:
	if l0 == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK == 0 {
		goto j
	}
	E = l0
	aL = aK
ah:
	cs = Fn28015(m, 8825602, aL)
	a = m.M
	if cs == 0 {
		goto ai
	}
	aM = E + 20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		E = aM
		aL = aN
		goto ah
	}
j:
	l = 0
aj:
	if l == 0 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ct != 4 {
		c = b
		d = e
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15908(m, cu, 8989007, 490)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aO = Fn15919(m, cw, 8989007, 491)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	if aO == 0 {
		c = b
		d = e
		goto b
	}
al:
	if l0 == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aP == 0 {
		goto k
	}
	F = l0
	aQ = aP
am:
	cy = Fn28015(m, 8891415, aQ)
	a = m.M
	if cy == 0 {
		goto an
	}
	aR = F + 20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != 0 {
		F = aR
		aQ = aS
		goto am
	}
k:
	n = 0
ao:
	if n == 0 {
		goto ap
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cz != 4 {
		c = b
		d = e
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15908(m, cA, 8989007, 502)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aT = Fn15919(m, cC, 8989007, 503)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	if aT == 0 {
		c = b
		d = e
		goto b
	}
aq:
	if l0 == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == 0 {
		goto l
	}
	G = l0
	aV = aU
ar:
	cE = Fn28015(m, 8825565, aV)
	a = m.M
	if cE == 0 {
		goto as
	}
	aW = G + 20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		G = aW
		aV = aX
		goto ar
	}
l:
	o = 0
at:
	if o == 0 {
		goto au
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cF != 4 {
		c = b
		d = e
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15908(m, cG, 8989007, 514)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = Fn15919(m, cI, 8989007, 515)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	if aY == 0 {
		c = b
		d = e
		goto b
	}
av:
	if l0 == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aZ == 0 {
		goto m
	}
	H = l0
	a0 = aZ
aw:
	cK = Fn28015(m, 8891380, a0)
	a = m.M
	if cK == 0 {
		goto ax
	}
	a1 = H + 20
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 != 0 {
		H = a1
		a0 = a2
		goto aw
	}
m:
	p = 0
ay:
	if p == 0 {
		goto az
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cL != 4 {
		c = b
		d = e
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15908(m, cM, 8989007, 526)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = Fn15919(m, cO, 8989007, 527)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	if a3 == 0 {
		c = b
		d = e
		goto b
	}
aA:
	if l0 == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a4 == 0 {
		goto n
	}
	I = l0
	a5 = a4
aB:
	cQ = Fn28015(m, 8808089, a5)
	a = m.M
	if cQ == 0 {
		goto aC
	}
	a6 = I + 20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		I = a6
		a5 = a7
		goto aB
	}
n:
	q = 0
aD:
	if q == 0 {
		goto aE
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cR != 4 {
		c = b
		d = e
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15908(m, cS, 8989007, 538)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a8 = Fn15919(m, cU, 8989007, 539)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	if a8 == 0 {
		c = b
		d = e
		goto b
	}
aF:
	if l0 == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 == 0 {
		goto o
	}
	J = l0
	ba = a9
aG:
	cW = Fn28015(m, 8891434, ba)
	a = m.M
	if cW == 0 {
		goto aH
	}
	bb = J + 20
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != 0 {
		J = bb
		ba = bc
		goto aG
	}
o:
	r = 0
aI:
	if r == 0 {
		goto aJ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cX != 4 {
		c = b
		d = e
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15908(m, cY, 8989007, 550)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bd = Fn15919(m, c0, 8989007, 551)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	if bd == 0 {
		c = b
		d = e
		goto b
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -1
	s = b + 52
	if l0 == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be == 0 {
		goto p
	}
	K = l0
	bf = be
aL:
	c2 = Fn28015(m, 8532146, bf)
	a = m.M
	if c2 == 0 {
		goto aM
	}
	bg = K + 20
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh != 0 {
		K = bg
		bf = bh
		goto aL
	}
p:
	L = 0
aN:
	if L == 0 {
		goto q
	}
	c3 = Fn15974(m, L, s)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 != 0 {
		goto q
	}
	Fn15026(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn15027(m, 8989007, 560, 8536840)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 20, 524550, N, N)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c = b
	d = N
	goto b
X:
	C = B
	goto Y
Z:
	ch = Fn15979(m, C, b+40)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto ab
	}
	goto aa
ad:
	k = D
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto ag
ai:
	l = E
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto al
an:
	n = F
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto aq
as:
	o = G
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto av
ax:
	p = H
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aA
aC:
	q = I
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto aF
aH:
	r = J
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto aK
q:
	O = b + 56
	if l0 == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi == 0 {
		goto r
	}
	P = l0
	bj = bi
aO:
	c8 = Fn28015(m, 8532133, bj)
	a = m.M
	if c8 == 0 {
		goto aP
	}
	bk = P + 20
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		P = bk
		bj = bl
		goto aO
	}
r:
	Q = 0
aQ:
	if Q == 0 {
		goto s
	}
	c9 = Fn15974(m, Q, O)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto s
	}
	Fn15026(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn15027(m, 8989007, 565, 8536840)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 20, 524550, R, R)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	c = b
	d = R
	goto b
aM:
	L = K
	goto aN
s:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 4294967293 < uint32(bm-1) {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	if bm <= de {
		goto t
	}
	Fn15026(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn15027(m, 8989007, 570, 8536840)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	S = 0
	Fn15028(m, 20, 524550, S, S)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	c = b
	d = S
	goto b
aP:
	Q = P
	goto aQ
t:
	bn = -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if l0 == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bo == 0 {
		goto u
	}
	T = l0
	bp = bo
aR:
	di = Fn28015(m, 8532171, bp)
	a = m.M
	if di == 0 {
		goto aS
	}
	bq = T + 20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != 0 {
		T = bq
		bp = br
		goto aR
	}
u:
	U = 0
aT:
	if U != 0 {
		goto aU
	}
aV:
	Fn15026(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn15027(m, 8989007, 579, 8536840)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	W = 0
	Fn15028(m, 20, 524550, W, W)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	c = b
	d = W
	goto b
aW:
	if l0 == 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bs == 0 {
		goto v
	}
	X = l0
	bt = bs
aX:
	do = Fn28015(m, 8532159, bt)
	a = m.M
	if do == 0 {
		goto aY
	}
	bu = X + 20
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != 0 {
		X = bu
		bt = bv
		goto aX
	}
v:
	Y = 0
aZ:
	if Y != 0 {
		goto a0
	}
a1:
	Fn15026(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn15027(m, 8989007, 584, 8536840)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 20, 524550, aa, aa)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	c = b
	d = aa
	goto b
aS:
	U = T
	goto aT
aU:
	V = b + 44
	dj = Fn15974(m, U, V)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 0 {
		goto aW
	}
	goto aV
a2:
	ab = *(*int32)(unsafe.Add(a, uint32(V)))
	t = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 4294967293 < uint32(t-1) {
		goto w
	}
	if ab <= t {
		goto w
	}
	Fn15026(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn15027(m, 8989007, 588, 8536840)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 20, 524550, ac, ac)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	c = b
	d = ac
	goto b
aY:
	Y = X
	goto aZ
a0:
	Z = b + 48
	dp = Fn15974(m, Y, Z)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		goto a2
	}
	goto a1
w:
	if 772 < ab {
		goto x
	}
	if base.B2i32(uint32(t-1) < 4294967294)&base.B2i32(t <= 771) != 0 {
		goto x
	}
	if ab == -1 {
		goto y
	}
a3:
	dy = Fn15030(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bx != 0 {
		u = bx
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if by != 0 {
		u = by
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = dA
z:
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+672))
	ad = Fn15530(m, dB, u, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if ad != 0 {
		goto a4
	}
	bG = b
a5:
	ee = Fn15031(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ae = bG
	af = 1
	goto H
y:
	dx = *(*int32)(unsafe.Add(a, uint32(s)))
	if dx != -1 {
		goto a3
	}
	c = b
	d = 1
	goto b
x:
	bw = -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bw
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw
	goto y
a4:
	dE = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if bI == dE {
		goto a6
	}
	bF = b
a7:
	Fn15528(m, ad)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bG = bF
	goto a5
a6:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dH = Fn16147(m, dF, dG, 0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dK = Fn16145(m, dJ)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK != 0 {
		goto a8
	}
a9:
	Fn15026(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn15027(m, 8989007, 636, 8536840)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bz = 0
	Fn15028(m, 20, 524550, bz, bz)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	c = b
	d = 1
	goto b
ba:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bA != 0 {
		goto bb
	}
bc:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bB != 0 {
		goto bd
	}
be:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bC != 0 {
		goto bf
	}
bg:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d4 = Fn16145(m, d3)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD != 0 {
		goto bh
	}
	bE = 0
bi:
	d8 = Fn16145(m, u)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = Fn16158(m, d4, bE, d8)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)+992))
	*(*int32)(unsafe.Add(a, uint32(f)+992)) = ec + 1
	bF = 0
	goto a7
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dN = Fn16145(m, dM)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn16134(m, dN)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto ba
	}
	goto a9
bb:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dV = Fn16147(m, dU, bA, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto bc
bd:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dY = Fn16147(m, dX, bB, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto be
bf:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d1 = Fn16147(m, d0, bC, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto bg
bh:
	d6 = Fn16145(m, bD)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bE = d6
	goto bi
}
func Fn13767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32 {
	a := m.M
	var p, a1, b, X, Y, Z, a2, aa, ab, a3, ac, ad, a4, a5, a6, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, q, aq, a7, r, a8 int32
	var s, a9, e, f, g, C, t, ba, u, bb, D, bc, bd, ar, E, as int32
	var v, be, w, bf, F, bg, bh, G, at, au, H, bi, h, bj, bk, i int32
	var bl, bm, j, av, aw, bn, bo, c, I, ax, J, bp, bq, ay, az, K int32
	var br, aA, aB, aC, bs, bt, aD, bu, aE, bv, d, aF, bw, x, bx, by int32
	var L, bz, N, bA, bB, bC, bD, bE, O, P, aG, Q, bF, y, aH, z int32
	var bG, bH, bI, bJ, bK, l, A, B, bL, R, aI, aJ, bM, aK, bN, bO int32
	var bP, aL, bQ, bR, aM, bS, bT, bU, aN, aO, S, n, o, bV, bW, T int32
	var bX, bY, bZ, b0, aP, b1, b2, b3, aQ, b4, b5, b6, b7, b8, b9, U int32
	var ca, cb, aR, aS, aT, aU, cc, cd, aV, ce, V, aW, aX, cf, cg, ch int32
	var W, ci, k int32
	var cj, ck, cl, cm, cn, co, cp, cq, aY, cr, cs, ct, cu, cv, cw, aZ int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, a0, cJ, cK, cL int64
	var cM, cN, cO int64
	_ = bT
	p = 0
	a1 = m.G0
	b = a1 - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	if l2 == 1 {
		goto o
	}
	ab = 16384
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	if l16 != 0 {
		goto q
	}
	ac = p
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2712))
	if ad == 0 {
		goto s
	}
	af = ad
t:
	if l2 != 0 {
		goto u
	}
	ag = 2728
v:
	if l2 != 0 {
		goto w
	}
	ah = 2720
x:
	if l2 != 0 {
		goto y
	}
	ai = 40
z:
	ao = ag
	ap = af
	q = l0 + ah
	aq = ai
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(aq+l0)))
	r = b - -64
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l0 + 2008
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(r))) = 8524441
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a8
	cj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	s = b - -64
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l0 + 2016
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(s))) = 8855566
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a9
	cl = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cm
	e = b + 272
	f = b + 252
	g = b + 232
	C = base.B2i32(l2 == 0)
	if l2 == 0 {
		goto B
	}
	v = b - -64
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l0 + 2788
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(v))) = 8765030
	be = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = be
	ct = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g))) = cu
	w = b - -64
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l0 + 2792
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(w))) = 8765019
	bf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bf
	cv = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f))) = cw
	F = b - -64
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(F))) = aZ
	bg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bg
	cx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = cy
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	G = int32(uint32(bh)>>10) & 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	if at&2 != 0 {
		goto C
	}
D:
	if at&8 == 0 {
		H = G
		goto h
	}
	au = G
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	H = au
h:
	if H != 0 {
		goto F
	}
	h = b - -64
G:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj != 0 {
		goto H
	}
	i = h
I:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bl != 0 {
		goto J
	}
	j = i
K:
	if C == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if av == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+768)))
	if 3 < uint32((aw-1)&255) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = int32(256) << (uint(aw) % 32)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8686859
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bo
	cF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cG
	c = j + 20
M:
	I = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if base.B2i32(C == I)|base.B2i32(ax == I) == I {
		goto N
	}
	if l2 != 1 {
		d = c
		goto b
	}
	if l3 != 1 {
		d = c
		goto b
	}
	if ax != 0 {
		d = c
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aA = *(*int32)(unsafe.Add(a, uint32(br)+756))
	if aA != 0 {
		aE = aA
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if aB != 0 {
		goto O
	}
P:
	Fn15026(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15027(m, 8989911, 132, 8996581)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aD = 0
	Fn13998(m, l0, 80, 786691, aD, aD)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d = c
b:
	aF = l0 + ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bw
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[66]))
	cM = *(*int64)(unsafe.Add(a, _consts[67]))
	cN = *(*int64)(unsafe.Add(a, _consts[68]))
	cO = *(*int64)(unsafe.Add(a, _consts[69]))
	x = ap
Q:
	if l2 == 0 {
		goto R
	}
	y = 0
	if l3 == y {
		goto S
	}
	z = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+40))
	if bI&8 == z {
		l = y
		A = z
		B = z
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+2776))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+2))))
	l = y
	A = z
	B = bK
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if bL == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	R = 2
	aI = b + 16
U:
	*(*int64)(unsafe.Add(a, uint32(aI))) = cM
	aJ = R + 1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+2780))
	if bM != 0 {
		goto V
	}
	aK = aJ
W:
	*(*int64)(unsafe.Add(a, uint32(b+aK<<3))) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	bO = *(*int32)(unsafe.Add(a, uint32(X)+672))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aL = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+2716))
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	aM = m.T0[bR].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, bN, bO, l1, bP, l2, l3, B, l4, l5, l6, l7, l8, l9, l10, l11, l12, l13, l14, l15, ac, l17, l, a7, A, aL, aL, b - -64, b+192, b, l0, bQ, b+60)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn14297(m, l)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if aM != -1 {
		goto X
	}
	aN = 322
	aO = 1438
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if S == x {
		n = aN
		o = aO
		goto d
	}
	if S == 0 {
		n = aN
		o = aO
		goto d
	}
	x = S
	goto Q
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if Y == 0 {
		goto j
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+768)))
	if 3 < uint32((Z-1)&255) {
		goto j
	}
	aa = int32(256) << (uint(Z) % 32)
Y:
	ab = aa
	goto p
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	aa = a2
	goto Y
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(l16)+8))
	ac = a3
	goto r
c:
	m.G0 = b + 304
	return k
Z:
	Fn15026(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15027(m, 8989911, 1278, 8596073)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	W = 0
	Fn15028(m, 20, 786691, W, W)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	k = W
	goto c
aa:
	if l2 != 0 {
		goto ab
	}
	aj = 2720
ac:
	ak = l0 + aj
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		goto Z
	}
	if l2 != 0 {
		goto ad
	}
	am = 2728
ae:
	if l2 != 0 {
		goto af
	}
	an = 40
ag:
	ao = am
	ap = al
	q = ak
	aq = an
	goto A
s:
	if l3 != 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+116))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+40)))
	if a6&8 != 0 {
		goto ah
	}
	ae = 23326660
ai:
	af = ae
	goto t
ah:
	ae = 23326344
	goto ai
u:
	ag = 2732
	goto v
w:
	ah = 2724
	goto x
y:
	ai = 44
	goto z
ab:
	aj = 2724
	goto ac
ad:
	am = 2732
	goto ae
af:
	an = 44
	goto ag
B:
	t = b - -64
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l0 + 2740
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(t))) = 8686843
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ba
	cn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g))) = co
	u = b - -64
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l0 + 2744
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = 8949743
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bb
	cp = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f))) = cq
	D = b - -64
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(D))) = aY
	bc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bc
	cr = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = cs
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	ar = 1
	E = int32(uint32(bd)>>8) & ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	as = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	if as&ar != 0 {
		goto aj
	}
ak:
	if as&4 != 0 {
		au = E
		goto E
	}
	H = E
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	goto ak
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	goto D
F:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8693918
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	cz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	h = b + 84
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8973540
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bk
	cB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cC
	i = h + 20
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8851096
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bm
	cD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cE
	j = i + 20
	goto K
e:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bn == 16384 {
		c = j
		goto M
	}
	goto L
k:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8996590
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bv
	cH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cI
	d = c + 20
	goto b
N:
	if 2 <= uint32(l3-1) {
		d = c
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if bp == 2 {
		goto al
	}
	K = J
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K != 0 {
		goto k
	}
	d = c
	goto b
al:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	ay = *(*int32)(unsafe.Add(a, uint32(bq)+756))
	if uint32(J) < uint32(ay) {
		goto an
	}
	az = ay
ao:
	K = az
	goto am
an:
	az = J
	goto ao
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	goto k
O:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+756))
	if aC != 0 {
		aE = aC
		goto i
	}
	goto P
a:
	return 0
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+116))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+40)))
	aP = 0
	if C|base.B2i32(b0&8 == aP) == aP {
		goto aq
	}
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aQ == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15027(m, 8989911, 1463, 8596073)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	U = 0
	Fn13998(m, l0, 80, 786691, U, U)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	k = U
	goto c
d:
	Fn15026(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn15027(m, 8989911, o, 8596073)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	T = 0
	Fn13998(m, l0, 80, n, T, T)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	k = T
	goto c
as:
	n = 786691
	o = 1446
	goto d
R:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+116))
	L = *(*int32)(unsafe.Add(a, uint32(by)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+2736))
	N = 0
	if l3 == N {
		O = L
		P = N
		goto l
	}
	if L&8 == 0 {
		O = L
		P = N
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+2776))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+0))))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+116))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+40))
	O = bE
	P = bB
l:
	if O&8 != 0 {
		goto at
	}
	aG = 23331388
au:
	Q = Fn14296(m, aG)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if Q == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2736)) = Q
	l = bz
	A = Q
	B = P
	goto f
at:
	aG = 23331276
	goto au
av:
	n = 786691
	o = 1385
	goto d
S:
	aH = 0
	l = y
	A = aH
	B = aH
	goto f
T:
	R = 1
	aI = b | 8
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(b+aJ<<3))) = cL
	aK = R + 2
	goto W
X:
	switch aM + 2 {
	case 0:
		n = 313
		o = 1426
		goto d
	default:
		goto as
	case 3:
		goto ap
	}
g:
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	cb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cb
	if l2 == 0 {
		goto aw
	}
	aR = 2724
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+aR)))
	if l2 == 0 {
		goto ay
	}
	aT = 2732
az:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if cc != 0 {
		goto aA
	}
m:
	aV = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if aV == 0 {
		goto n
	}
	m.T0[aV].(func(*base.Module, int32, int32))(m, aU, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
n:
	V = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+2048))
	if aW == 0 {
		k = V
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aS)+60))
	if aX == 0 {
		k = V
		goto c
	}
	m.T0[aX].(func(*base.Module, int32, int32))(m, aU, aW)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	k = V
	goto c
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+276))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 != 0 {
		goto g
	}
	goto ar
aw:
	aR = 2720
	goto ax
ay:
	aT = 2728
	goto az
aA:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if cd != 0 {
		goto n
	}
	goto m
	goto m
}
func Fn14595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var af, c, g, ag, ah, i, C, D, ai, aj, ak, al, am, an, ao, E int32
	var ap, aq, e, ar, as, F, at, au, av, G, aw, H, t, k, I, J int32
	var K, ax, ay, az, aA, u, L, N, aB, aC, aD, aE, aF, aG, aH, l int32
	var aI, aJ, aK, aL, O, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var P, aX, aY, aZ, v, Q, w, a0, x, a1, a2, a3, a4, a5, R, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, n, o, be, S, T, j, y, bf, U int32
	var p, d, q, r, bg, bh, bi, bj, V, bk, z, W, X, bl, bm, A int32
	var bn, bo, bp, bq, Y, br, bs, bt, Z, bu, bv, aa, bw, f, bx, by int32
	var ab, bz, bA, bB, ac, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var h, bN, bO, bP, bQ, bR, s, bS, bT, bU, bV, bW, bX, ad, ae, bY int32
	var bZ, b0, B, b int32
	_, _ = bc, bA
	af = m.G0
	c = af - 80
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if g != 0 {
		goto p
	}
	i = 0
q:
	C = int32(*(*int8)(unsafe.Add(a, uint32(l3))))
	D = C & 255
	if D == 0 {
		goto r
	}
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj == 0 {
		goto t
	}
	switch D {
	case 0:
		goto h
	case 1, 6:
		goto u
	case 2:
		goto v
	default:
	case 4:
		goto w
	case 5:
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	bc = Fn14335(m, l0, 9326744, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b = 0
b:
	m.G0 = c + 80
	return b
p:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l2
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g+ag&8)+16))
	i = ah
	goto q
c:
	b = 1
	goto b
e:
	if q != 5 {
		goto x
	}
	bP = Fn14312(m, l0, 9328934)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if 0 < bP {
		goto c
	}
	b = e
	goto b
j:
	if j&-9 == 258 {
		goto y
	}
	y = j
z:
	if uint32(y) <= 30 {
		goto A
	}
	U = 9236288
B:
	p = S
	d = T
	q = j
	r = U
	goto e
f:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if be&8 != 0 {
		S = l1
		T = n
		j = o
		goto j
	}
	p = l1
	d = n
	q = o
	r = 0
	goto e
u:
	if l6 != 0 {
		goto k
	}
	aQ = Fn14596(m, l0, l2, l4, l5, l7)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto k
	}
	b = 0
	goto b
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	l = *(*int32)(unsafe.Add(a, uint32(aG+aH)))
	if 0 <= l {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	aJ = Fn14335(m, l0, 9323959, c+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = base.B2i32(0 < aJ)
	goto b
w:
	if l6 == 0 {
		goto E
	}
	u = g
F:
	if u == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if L == 0 {
		goto l
	}
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, 9357320, l7)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	switch N {
	case 0:
		b = N
		goto b
	default:
		goto c
	case 2:
		goto G
	}
i:
	e = 0
	ar = Fn14596(m, l0, l2, l4, l5, l7)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		b = e
		goto b
	}
	if g == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if F == 0 {
		goto m
	}
	at = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l3, l2, l7)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto c
	}
	b = e
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E == 0 {
		goto i
	}
	ap = Fn14597(m, l0, l1, l2, E, l7)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	b = 0
	goto b
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ai == 1 {
		goto h
	}
	goto s
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if ak&1 == 0 {
		goto c
	}
	if l6 != 0 {
		goto H
	}
	al = Fn14596(m, l0, l2, l4, l5, l7)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		b = 0
		goto b
	}
H:
	an = Fn14312(m, l0, 9337552)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 0 < an {
		goto c
	}
	b = 0
	goto b
a:
	return 0
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if av == 5 {
		goto I
	}
	H = 1
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == H {
		n = 0
		o = H
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != -4 {
		goto J
	}
	I = k + 4
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if ax&16 == 0 {
		S = I
		T = J
		j = K
		goto j
	}
	p = I
	d = J
	q = K
	r = 0
	goto e
I:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = G
	o = aw & -257
	goto f
J:
	n = k
	o = t
	goto f
E:
	ay = Fn14596(m, l0, l2, l4, l5, l7)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
		u = aA
		goto F
	}
	b = 0
	goto b
l:
	if l5 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l5
	aE = Fn14335(m, l0, 9313618, c+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 0 < aE {
		goto c
	}
	b = 0
	goto b
G:
	aC = Fn14312(m, l0, 9356698)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if 0 < aC {
		goto c
	}
	b = 0
	goto b
K:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	O = aL + l*20
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aO = Fn14597(m, l0, aM+aN, l2, O, l7)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto c
	}
	b = 0
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if l < aI {
		goto K
	}
	goto D
k:
	if l4|l5 == 0 {
		goto n
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if aS&2 != 0 {
		goto L
	}
	aV = Fn14312(m, l0, 9356698)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if !(0 < aV) {
		b = 0
		goto b
	}
n:
	if i == 0 {
		goto M
	}
	P = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l1, l3, c+68)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	switch P {
	case 0:
		b = P
		goto b
	default:
	case 2:
		goto c
	}
M:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if 0 < aY {
		goto N
	}
O:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if a7&2 != 0 {
		goto P
	}
Q:
	if i == 0 {
		goto c
	}
	ba = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, 9, l1, l3, c+68)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto c
	}
	b = 0
	goto b
L:
	aT = Fn14312(m, l0, 9302134)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 < aT {
		goto n
	}
	b = 0
	goto b
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = 0
	Q = v
	w = aZ
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn14234(m, a0, w, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if x == 0 {
		b = v
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a4 = Fn14597(m, l0, a2+a3, l2+2, x, l7)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		b = v
		goto b
	}
	R = Q + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if R < a6 {
		Q = R
		w = w + 20
		goto R
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	a8 = Fn14335(m, l0, 9300168, c+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 < 0 {
		b = 0
		goto b
	}
	goto Q
y:
	y = j & 10
	goto z
A:
	bf = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[71])))
	U = bf
	goto B
S:
	bR = m.G0
	s = bR - 16
	m.G0 = s
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bS == 3 {
		goto T
	}
	bW = Fn14312(m, l0, 9356698)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW <= 0 {
		goto g
	}
U:
	ad = 1
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae <= 0 {
		B = ad
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = Fn14293(m, l0, bY, ae, l2+2)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if 0 < bZ {
		B = ad
		goto o
	}
g:
	B = 0
o:
	m.G0 = s + 16
	if B == 0 {
		b = e
		goto b
	}
	goto c
x:
	if r != 0 {
		goto V
	}
W:
	switch q + 3 {
	case 0, 19, 20:
		goto X
	default:
	case 4:
		goto Y
	case 5, 13:
		goto Z
	case 6, 7:
		goto S
	case 9:
		goto aa
	case 26:
		goto ab
	case 27:
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	bL = Fn14126(m, l0, bK, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	h = bL
d:
	if h == 0 {
		b = e
		goto b
	}
	bN = Fn14312(m, l0, 9356698)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if 0 < bN {
		goto c
	}
	b = e
	goto b
V:
	bg = Fn14312(m, l0, r)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg <= 0 {
		b = e
		goto b
	}
	bi = Fn14312(m, l0, 9159778)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi <= 0 {
		b = e
		goto b
	}
	goto W
X:
	bE = Fn14312(m, l0, 9356698)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE <= 0 {
		b = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = Fn14157(m, l0, bG, bH, l2, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 < bI {
		goto c
	}
	b = e
	goto b
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = m.G0
	f = bw - 96
	m.G0 = f
	bx = Fn16144(m, aa)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ab = Fn16137(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn16143(m, f+16, 80, aa, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if ab != 0 {
		goto ad
	}
	ac = 9357320
ae:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	bC = Fn14335(m, l0, 9234158, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.G0 = f + 96
	h = base.B2i32(0 < bC)
	goto d
ac:
	bu = Fn14586(m, l0, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	h = bu
	goto d
ab:
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if br == 23 {
		goto af
	}
	Z = 0
ag:
	h = Z
	goto d
Z:
	A = Fn16858(m, 0, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if A != 0 {
		goto ah
	}
	Y = 0
ai:
	h = Y
	goto d
Y:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if V == -1 {
		goto aj
	}
	z = V
ak:
	if z != 0 {
		goto al
	}
	W = 9107552
am:
	if z == -1 {
		goto an
	}
	X = W
ao:
	bl = Fn14312(m, l0, X)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	h = base.B2i32(0 < bl)
	goto d
aj:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	z = bk
	goto ak
al:
	W = 9104459
	goto am
an:
	X = 9024621
	goto ao
ah:
	bo = Fn14312(m, l0, A)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15908(m, A, 8980567, 398)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Y = base.B2i32(0 < bo)
	goto ai
af:
	bs = Fn14593(m, l0, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Z = bs
	goto ag
ad:
	ac = ab
	goto ae
T:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(s))) = bT & 7
	bU = Fn14335(m, l0, 9345213, s)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if 0 < bU {
		goto U
	}
	goto g
	goto g
}
func Fn14597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, A, b, j, q, B, C, D, E, F, k, r, G, f, l, H int32
	var s, I, J, K, L, n, c, N, t, g, O, P, Q, o, R, S int32
	var T, u, U, V, W, v, e, X, Y, h, Z, aa, ab, i, ac, ad int32
	var ae, w, af, ag, x, ah, y, z, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, d int32
	p = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q&128 != 0 {
		goto h
	}
	k = q
	r = p
i:
	if k&64 == 0 {
		goto j
	}
	f = p
k:
	if j&4096 != 0 {
		goto l
	}
	l = l1
m:
	if j&6 != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	al = m.T0[ak].(func(*base.Module) int32)(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn14595(m, l0, l, l2, al, f, r, 0, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
b:
	m.G0 = b + 80
	return d
h:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	C = m.T0[B].(func(*base.Module) int32)(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(C)+24))
		F = *(*int32)(unsafe.Add(a, uint32(l4)))
		k = F
		r = E
		goto i
	}
a:
	return 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	f = G
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	l = b + 76
	goto m
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if ap&2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	aq = Fn14335(m, l0, 9300168, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto e
	}
	d = 0
	goto b
n:
	if f == 0 {
		goto f
	}
	if k&4 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	K = Fn14335(m, l0, 9338688, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if !(0 < K) {
		d = 0
		goto b
	}
f:
	n = l2 + 2
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	t = N
q:
	if 0 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if c != 0 {
		goto s
	}
	z = 9024626
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	ai = Fn14335(m, l0, 9330234, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 < ai {
		goto c
	}
	d = 0
	goto b
o:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	if j&2 != 0 {
		goto u
	}
	s = 9117852
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	I = Fn14335(m, l0, 9301686, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < I {
		goto f
	}
	d = 0
	goto b
u:
	s = 9029249
	goto v
p:
	t = -1
	goto q
r:
	g = 0
	if c == g {
		o = g
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= g {
		o = g
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P+0)))
	o = Q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	R = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	S = m.T0[R].(func(*base.Module) int32)(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 0
	U = Fn14595(m, l0, b+72, n, S, u, u, 1, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto w
	}
	if c == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	v = W
y:
	if v < 2 {
		goto c
	}
	e = 1
z:
	X = Fn14312(m, l0, 9356698)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		goto A
	}
	h = 0
	if c == h {
		i = h
		goto d
	}
	if e < 0 {
		i = h
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= e {
		i = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+e<<2)))
	i = ab
d:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ad = m.T0[ac].(func(*base.Module) int32)(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = 0
	af = Fn14595(m, l0, b+72, n, ad, w, w, 1, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		d = 0
		goto b
	}
	x = e + 1
	if c == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ah
C:
	if x < y {
		e = x
		goto z
	}
	goto c
w:
	d = 0
	goto b
x:
	v = -1
	goto y
A:
	d = 0
	goto b
B:
	y = -1
	goto C
s:
	z = 9008631
	goto t
e:
	d = 1
	goto b
}
func Fn14886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, du, b, bf, L, bg, dv, bh, bi, r, bj, dw, dx, dy, dz, N int32
	var e, bk, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, f, dP, O, w, dQ, x, P, dR, Q, dS, bl, bm, dT, bn, bo int32
	var dU, bp, y, dV, dW, bq, dX, l, dY, dZ, d0, br, R, bs, d1, bt int32
	var bu, S, d2, d3, d4, c, d5, d6, d7, T, d8, d9, ea, eb, ec, ed int32
	var ee, ef, bv, eg, eh, ei, bw, ej, bx, U, by, ek, bz, bA, s, el int32
	var em, en, bB, eo, ep, z, V, eq, W, er, bC, bD, es, bE, bF, et int32
	var A, X, eu, Y, ev, bG, bH, ew, bI, ex, ey, Z, ez, bJ, aa, bK int32
	var eA, bL, bM, bN, eB, eC, eD, eE, ab, eF, bO, ac, bP, eG, bQ, bR int32
	var bS, eH, eI, eJ, eK, ad, eL, bT, ae, bU, eM, bV, bW, bX, eN, eO int32
	var eP, eQ, af, eR, bY, eS, eT, eU, eV, eW, ag, eX, t, ah, ai, aj int32
	var eY, bZ, eZ, ak, B, b0, b1, b2, al, b3, b4, am, an, b5, b6, ao int32
	var ap, b7, aq, ar, b8, as, at, b9, ca, cb, cc, cd, ce, cf, cg, e0 int32
	var au, ch, ci, av, cj, aw, ax, ck, ay, az, cl, aA, aB, cm, cn, C int32
	var e1, e2, aC, e3, e4, e5, D, e6, co, e7, e8, e9, cp, fa, fb, fc int32
	var fd, cq, fe, ff, fg, aD, fh, d, cr, cs, aE, ct, fi, cu, cv, u int32
	var fj, fk, fl, cw, fm, fn, fo, fp, fq, cx, aF, cy, fr, cz, cA, o int32
	var fs, ft, fu, fv, cB, fw, cC, p, fx, fy, fz, fA, fB, E, F, cD int32
	var aG, cE, fC, cF, cG, cH, fD, fE, fF, fG, fH, fI, v, aH, aI, aJ int32
	var fJ, cI, fK, aK, G, cJ, cK, cL, aL, cM, cN, aM, aN, cO, cP, aO int32
	var aP, cQ, aQ, aR, cR, aS, aT, cS, cT, cU, cV, cW, cX, cY, cZ, fL int32
	var aU, c0, c1, aV, c2, aW, aX, c3, aY, aZ, c4, a0, a1, c5, c6, a2 int32
	var c7, a3, c8, fM, c9, da, a4, db, fN, dc, dd, fO, fP, fQ, de, fR int32
	var fS, fT, df, fU, fV, fW, fX, fY, fZ, h, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, dg, f8, q, f9, ga, gb, a5, gc, H, gd, ge, I, dh, gf int32
	var gg, gh, a6, i, j, gi, gj, a7, gk, gl, di, gm, dj, gn, gp, gq int32
	var gr, dk, gs, g, gt, dl, dm, gu, dn, a8, gv, J, do, K, a9, ba int32
	var dp, dq, gw, gx, bb, bc, bd, dr, gy, gz, be, gA, gB, ds, dt, gC int32
	var gD, n int32
	k = 0
	du = m.G0
	b = du - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == k {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bf == 0 {
		goto h
	}
	L = l0
	bg = bf
E:
	dv = Fn28015(m, 8624902, bg)
	a = m.M
	if dv == 0 {
		goto F
	}
	bh = L + 20
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi != 0 {
		L = bh
		bg = bi
		goto E
	}
h:
	r = 0
G:
	if r != 0 {
		goto H
	}
	c = Fn14379(m, l1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if c == 0 {
		goto I
	}
	Fn14384(m, c)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = Fn14386(m, c)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ea
	ec = Fn14386(m, c)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ec
	ee = Fn14386(m, c)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	bv = Fn14386(m, c)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	if bv == 0 {
		goto J
	}
	if l0 == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx == 0 {
		goto i
	}
	U = l0
	by = bx
K:
	ek = Fn28015(m, 8809681, by)
	a = m.M
	if ek == 0 {
		goto L
	}
	bz = U + 20
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA != 0 {
		U = bz
		by = bA
		goto K
	}
i:
	s = 0
M:
	if s != 0 {
		goto N
	}
O:
	Fn15026(m)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1632, 8531335)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bB = 0
	Fn15028(m, 16, 103, bB, bB)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	g = k
c:
	Fn14853(m, g)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dl = 0
P:
	if c != 0 {
		goto Q
	}
j:
	Fn14383(m, c)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	n = dl
e:
	m.G0 = b + 32
	return n
k:
	Fn14853(m, l)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	n = 0
	goto e
R:
	Fn15026(m)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1602, 8531335)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	dk = 0
	Fn15028(m, 16, 145, dk, dk)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto k
F:
	r = L
	goto G
H:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	dw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	switch dw - 4 {
	case 0:
		goto S
	default:
	case 2:
		goto T
	}
g:
	n = 0
	goto e
U:
	l = Fn14733(m, l1, y)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if l == 0 {
		goto V
	}
	dZ = Fn14885(m, l, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if br == 0 {
		goto l
	}
	R = l0
	bs = br
W:
	d1 = Fn28015(m, 8476381, bs)
	a = m.M
	if d1 == 0 {
		goto X
	}
	bt = R + 20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != 0 {
		R = bt
		bs = bu
		goto W
	}
l:
	S = 0
Y:
	if S == 0 {
		goto Z
	}
	d2 = Fn15974(m, S, b+8)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		goto R
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = base.B2i32(0 < d4)
	n = l
	goto e
m:
	bk = 0
	if e == bk {
		y = bk
		goto n
	}
	dA = Fn28015(m, 9187897, e)
	a = m.M
	if dA == 0 {
		f = 23376224
		goto b
	}
	dB = Fn28015(m, 9188100, e)
	a = m.M
	if dB == 0 {
		f = 23376232
		goto b
	}
	dC = Fn28015(m, 9187871, e)
	a = m.M
	if dC == 0 {
		f = 23376240
		goto b
	}
	dD = Fn28015(m, 9160804, e)
	a = m.M
	if dD == 0 {
		f = 23376248
		goto b
	}
	dE = Fn28015(m, 9204259, e)
	a = m.M
	if dE == 0 {
		f = 23376256
		goto b
	}
	dF = Fn28015(m, 9187891, e)
	a = m.M
	if dF == 0 {
		f = 23376264
		goto b
	}
	dG = Fn28015(m, 9188094, e)
	a = m.M
	if dG == 0 {
		f = 23376272
		goto b
	}
	dH = Fn28015(m, 9187865, e)
	a = m.M
	if dH == 0 {
		f = 23376280
		goto b
	}
	dI = Fn28015(m, 9160798, e)
	a = m.M
	if dI == 0 {
		f = 23376288
		goto b
	}
	dJ = Fn28015(m, 9204253, e)
	a = m.M
	if dJ == 0 {
		f = 23376296
		goto b
	}
	dK = Fn28015(m, 9192239, e)
	a = m.M
	if dK == 0 {
		f = 23376304
		goto b
	}
	dL = Fn28015(m, 9183063, e)
	a = m.M
	if dL == 0 {
		f = 23376312
		goto b
	}
	dM = Fn28015(m, 9173025, e)
	a = m.M
	if dM == 0 {
		f = 23376320
		goto b
	}
	dN = Fn28015(m, 9181784, e)
	a = m.M
	if dN == 0 {
		f = 23376328
		goto b
	}
	dO = Fn28015(m, 9204641, e)
	a = m.M
	if dO != 0 {
		O = k
		goto aa
	}
	f = 23376336
b:
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = dP
aa:
	if O != 0 {
		goto ab
	}
	w = -656
ac:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72])))
	x = dQ
	P = e
ad:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	Q = Fn15868(m, dR)
	a = m.M
	dS = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	bl = Fn15868(m, dS)
	a = m.M
	if Q != bl {
		bn = bl
		goto ae
	}
	bm = 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if dT != 0 {
		x = x + bm
		P = P + bm
		goto ad
	}
	bn = Q
ae:
	if Q-bn == 0 {
		goto af
	}
	bo = w + 8
	if bo != 0 {
		w = bo
		goto ac
	}
	y = 0
n:
	if y != 0 {
		goto U
	}
	Fn15026(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1521, 8825224)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bq = 0
	Fn15028(m, 16, 141, bq, bq)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto g
S:
	N = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if N == 0 {
		goto g
	}
	e = N
	goto m
T:
	dx = Fn15999(m, r, b+28)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = dz
	goto m
a:
	return 0
ab:
	bp = O
ag:
	y = bp
	goto n
af:
	dU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	bp = dU
	goto ag
V:
	n = 0
	goto e
X:
	S = R
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	n = l
	goto e
I:
	Fn15026(m)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1616, 8531335)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 16, 524291, T, T)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	n = T
	goto e
J:
	Fn15026(m)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1626, 8531335)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bw = 0
	Fn15028(m, 16, 524291, bw, bw)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	g = k
	goto c
ah:
	ep = *(*int32)(unsafe.Add(a, uint32(s)+8))
	z = ep
	V = 8887901
ai:
	eq = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	W = Fn15868(m, eq)
	a = m.M
	er = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	bC = Fn15868(m, er)
	a = m.M
	if W != bC {
		bE = bC
		goto aj
	}
	bD = 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if es != 0 {
		z = z + bD
		V = V + bD
		goto ai
	}
	bE = W
aj:
	bF = W - bE
	if bF == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(s)+8))
	A = et
	X = 8887876
ak:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	Y = Fn15868(m, eu)
	a = m.M
	ev = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	bG = Fn15868(m, ev)
	a = m.M
	if Y != bG {
		bI = bG
		goto al
	}
	bH = 1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ew != 0 {
		A = A + bH
		X = X + bH
		goto ak
	}
	bI = Y
al:
	if Y-bI == 0 {
		goto o
	}
	Fn15026(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1643, 8531335)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 16, 131, Z, Z)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	g = Z
	goto c
L:
	s = U
	goto M
N:
	el = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if el == 4 {
		goto ah
	}
	goto O
o:
	if l0 == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bJ == 0 {
		goto p
	}
	aa = l0
	bK = bJ
am:
	eA = Fn28015(m, 9005980, bK)
	a = m.M
	if eA == 0 {
		goto an
	}
	bL = aa + 20
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bM != 0 {
		aa = bL
		bK = bM
		goto am
	}
p:
	bN = 0
ao:
	eB = Fn15988(m, bN, b+20)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		goto ap
	}
	if l0 == 0 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bO == 0 {
		goto q
	}
	ac = l0
	bP = bO
aq:
	eG = Fn28015(m, 8994907, bP)
	a = m.M
	if eG == 0 {
		goto ar
	}
	bQ = ac + 20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 0 {
		ac = bQ
		bP = bR
		goto aq
	}
q:
	bS = 0
as:
	eH = Fn15988(m, bS, b+16)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		goto at
	}
	if l0 == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bT == 0 {
		goto r
	}
	ae = l0
	bU = bT
au:
	eM = Fn28015(m, 8632053, bU)
	a = m.M
	if eM == 0 {
		goto av
	}
	bV = ae + 20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW != 0 {
		ae = bV
		bU = bW
		goto au
	}
r:
	bX = 0
aw:
	eN = Fn15988(m, bX, b+24)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		goto ax
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bF == 0 {
		goto ay
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = Fn14790(m, bY, e4, e5, 0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if D == 0 {
		goto s
	}
	co = Fn14868(m, D)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if co < 662 {
		d = D
		cr = co
		goto t
	}
	Fn15026(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1688, 8531335)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	cp = 0
	Fn15028(m, 16, 143, cp, cp)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	g = D
	goto c
an:
	bN = aa
	goto ao
ap:
	Fn15026(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1649, 8531335)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 16, 168, ab, ab)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	g = ab
	goto c
ar:
	bS = ac
	goto as
at:
	Fn15026(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1654, 8531335)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 16, 169, ad, ad)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	g = ad
	goto c
av:
	bX = ae
	goto aw
ax:
	Fn15026(m)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1661, 8531335)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 16, 172, af, af)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	g = af
	goto c
t:
	if l0 == 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cs == 0 {
		goto u
	}
	aE = l0
	ct = cs
az:
	fi = Fn28015(m, 8934631, ct)
	a = m.M
	if fi == 0 {
		goto aA
	}
	cu = aE + 20
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv != 0 {
		aE = cu
		ct = cv
		goto az
	}
u:
	u = 0
aB:
	if u != 0 {
		goto aC
	}
aD:
	if l0 == 0 {
		goto v
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cx == 0 {
		goto v
	}
	aF = l0
	cy = cx
aE:
	fr = Fn28015(m, 8587616, cy)
	a = m.M
	if fr == 0 {
		goto aF
	}
	cz = aF + 20
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA != 0 {
		aF = cz
		cy = cA
		goto aE
	}
v:
	o = 0
aG:
	if o == 0 {
		goto w
	}
	fs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fs != 5 {
		goto w
	}
	ft = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ft != 0 {
		goto aH
	}
w:
	Fn15026(m)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1716, 8531335)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cB = 0
	Fn15028(m, 16, 173, cB, cB)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	g = d
	goto c
s:
	Fn15026(m)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1696, 8531335)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	aD = 0
	Fn15028(m, 16, 524304, aD, aD)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	g = aD
	goto c
aI:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cq = Fn14789(m, fb, fc, fd, c)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if cq != 0 {
		d = cq
		cr = C
		goto t
	}
	goto s
ay:
	eS = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if base.B2i32(eS != 0) == 0 {
		goto aJ
	}
aK:
	Fn15026(m)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1667, 8531335)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 16, 172, ag, ag)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	g = ag
	goto c
aL:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aj = ai - 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if eY&4 != 0 {
		goto aM
	}
	if ai == 0 {
		goto aN
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(e0+aj<<2)))
	ch = 0
	ci = 16
	av = int32(uint32(au) >> (uint(ci) % 32))
	if av != 0 {
		goto aO
	}
	cj = ch
aP:
	if av != 0 {
		goto aQ
	}
	aw = au
aR:
	ax = int32(uint32(aw) >> 8)
	if ax != 0 {
		goto aS
	}
	ck = 0
aT:
	if ax != 0 {
		goto aU
	}
	ay = aw
aV:
	az = int32(uint32(ay) >> 4)
	if az != 0 {
		goto aW
	}
	cl = 0
aX:
	if az != 0 {
		goto aY
	}
	aA = ay
aZ:
	aB = int32(uint32(aA) >> 2)
	if aB != 0 {
		goto a0
	}
	cm = 0
a1:
	if aB != 0 {
		goto a2
	}
	cn = aA
a3:
	C = aj<<5 | base.B2i32(au != ch) | cj | ck | cl | cm + base.B2i32(1 < uint32(cn))
x:
	if C < 662 {
		goto aI
	}
	Fn15026(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1672, 8531335)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	aC = 0
	Fn15028(m, 16, 143, aC, aC)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	g = aC
	goto c
aJ:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if base.B2i32(eU == 0) == 0 {
		goto aL
	}
	goto aK
aM:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < bZ {
		goto a4
	}
	cf = ah
a5:
	if ai != 0 {
		goto a6
	}
	cg = 0
a7:
	C = cg
	goto x
a4:
	eZ = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = eZ
	B = aj
	b0 = ah
	b1 = bZ
	b2 = ah
a8:
	if B != 0 {
		goto a9
	}
	al = -1
ba:
	b3 = 0
	b4 = 16
	am = *(*int32)(unsafe.Add(a, uint32(ak)))
	an = int32(uint32(am) >> (uint(b4) % 32))
	if an != 0 {
		goto bb
	}
	b5 = b3
bc:
	b6 = 0
	if an != 0 {
		goto bd
	}
	ao = am
be:
	ap = int32(uint32(ao) >> 8)
	if ap != 0 {
		goto bf
	}
	b7 = b6
bg:
	if ap != 0 {
		goto bh
	}
	aq = ao
bi:
	ar = int32(uint32(aq) >> 4)
	if ar != 0 {
		goto bj
	}
	b8 = 0
bk:
	if ar != 0 {
		goto bl
	}
	as = aq
bm:
	at = int32(uint32(as) >> 2)
	if at != 0 {
		goto bn
	}
	b9 = 0
bo:
	if at != 0 {
		goto bp
	}
	ca = as
bq:
	if B != 0 {
		goto br
	}
	cb = b5 | base.B2i32(am != b6) | b7 | b8 | b9 + base.B2i32(1 < uint32(ca))
bs:
	cc = (al^-1)&32 + b0 + cb
	cd = 1
	ce = b1 - cd
	if ce != 0 {
		ak = ak + 4
		B = B - cd
		b0 = cc
		b1 = ce
		b2 = al
		goto a8
	}
	cf = cc
	goto a5
a9:
	al = b2
	goto ba
bb:
	b5 = b4
	goto bc
bd:
	ao = an
	goto be
bf:
	b7 = 8
	goto bg
bh:
	aq = ap
	goto bi
bj:
	b8 = 4
	goto bk
bl:
	as = ar
	goto bm
bn:
	b9 = 2
	goto bo
bp:
	ca = at
	goto bq
br:
	cb = b3
	goto bs
a6:
	cg = cf
	goto a7
aN:
	C = 0
	goto x
aO:
	cj = ci
	goto aP
aQ:
	aw = av
	goto aR
aS:
	ck = 8
	goto aT
aU:
	ay = ax
	goto aV
aW:
	cl = 4
	goto aX
aY:
	aA = az
	goto aZ
a0:
	cm = 2
	goto a1
a2:
	cn = aB
	goto a3
aA:
	u = aE
	goto aB
aC:
	fj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fj != 5 {
		goto bt
	}
	fn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fp = Fn14865(m, d, fn, fo)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if fp == 0 {
		g = d
		goto c
	}
	goto aD
bt:
	Fn15026(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1704, 8531335)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cw = 0
	Fn15028(m, 16, 175, cw, cw)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	g = d
	goto c
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = Fn14857(m, d)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if p == 0 {
		g = d
		goto c
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fy & 254
	fz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fA = Fn14892(m, d, p, cC, fz, c)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		goto bu
	}
	E = 122
	F = 1734
	if l0 == 0 {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cD == 0 {
		goto y
	}
	aG = l0
	cE = cD
bv:
	fC = Fn28015(m, 8610918, cE)
	a = m.M
	if fC == 0 {
		goto bw
	}
	cF = aG + 20
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG != 0 {
		aG = cF
		cE = cG
		goto bv
	}
y:
	cH = 0
bx:
	fD = Fn15988(m, cH, b+28)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD == 0 {
		i = F
		j = E
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	if fG != 0 {
		i = F
		j = E
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	if fI == 0 {
		i = F
		j = E
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = aI - 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if fJ&4 != 0 {
		goto by
	}
	if aI == 0 {
		goto bz
	}
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	aU = *(*int32)(unsafe.Add(a, uint32(fL+aJ<<2)))
	c0 = 0
	c1 = 16
	aV = int32(uint32(aU) >> (uint(c1) % 32))
	if aV != 0 {
		goto bA
	}
	c2 = c0
bB:
	if aV != 0 {
		goto bC
	}
	aW = aU
bD:
	aX = int32(uint32(aW) >> 8)
	if aX != 0 {
		goto bE
	}
	c3 = 0
bF:
	if aX != 0 {
		goto bG
	}
	aY = aW
bH:
	aZ = int32(uint32(aY) >> 4)
	if aZ != 0 {
		goto bI
	}
	c4 = 0
bJ:
	if aZ != 0 {
		goto bK
	}
	a0 = aY
bL:
	a1 = int32(uint32(a0) >> 2)
	if a1 != 0 {
		goto bM
	}
	c5 = 0
bN:
	if a1 != 0 {
		goto bO
	}
	c6 = a0
bP:
	a2 = aJ<<5 | base.B2i32(aU != c0) | c2 | c3 | c4 | c5 + base.B2i32(1 < uint32(c6))
z:
	if cr+1 < a2 {
		i = F
		j = E
		goto d
	}
	if l0 == 0 {
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c7 == 0 {
		goto A
	}
	a3 = l0
	c8 = c7
bQ:
	fM = Fn28015(m, 8585337, c8)
	a = m.M
	if fM == 0 {
		goto bR
	}
	c9 = a3 + 20
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da != 0 {
		a3 = c9
		c8 = da
		goto bQ
	}
A:
	a4 = 0
bS:
	if a4 != 0 {
		goto bT
	}
	de = 0
bU:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fS = Fn14860(m, d, p, fR, de)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS == 0 {
		goto bV
	}
	df = 0
	fU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Fn14852(m, fX, fY, fZ)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if h == 0 {
		H = df
		goto f
	}
	f1 = Fn14856(m, h, d)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 == 0 {
		goto bW
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	Fn15908(m, f4, 8988868, 560)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	f6 = Fn14860(m, h, fW, fV, 0)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		goto bX
	}
	dg = Fn14736(m, h, c)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if dg == 0 {
		a5 = d
		goto B
	}
	q = Fn14733(m, l1, dg)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if q == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	if fU != 0 {
		a5 = q
		goto B
	}
	ga = *(*int32)(unsafe.Add(a, uint32(q)+32))
	Fn15908(m, ga, 8988868, 560)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 0
	a5 = q
B:
	Fn14853(m, h)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	I = a5
bZ:
	if I == 0 {
		goto b0
	}
	if I == d {
		goto b1
	}
	Fn14853(m, d)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	a6 = I
b2:
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = 1
	di = a6
b3:
	gm = *(*int32)(unsafe.Add(a, uint32(p)))
	dj = *(*int32)(unsafe.Add(a, uint32(gm)+48))
	if dj != 0 {
		goto b4
	}
b5:
	Fn15908(m, p, 8988868, 780)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dl = di
	goto P
aF:
	o = aF
	goto aG
d:
	Fn15026(m)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	Fn15027(m, 8988868, i, 8531335)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	a7 = 0
	Fn15028(m, 16, j, a7, a7)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	Fn14853(m, d)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	di = a7
	goto b3
bu:
	i = 1725
	j = 173
	goto d
bw:
	cH = aG
	goto bx
by:
	cI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 0 < cI {
		goto b6
	}
	cY = aH
b7:
	if aI != 0 {
		goto b8
	}
	cZ = 0
b9:
	a2 = cZ
	goto z
b6:
	fK = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = fK
	G = aJ
	cJ = aH
	cK = cI
	cL = aH
ca:
	if G != 0 {
		goto cb
	}
	aL = -1
cc:
	cM = 0
	cN = 16
	aM = *(*int32)(unsafe.Add(a, uint32(aK)))
	aN = int32(uint32(aM) >> (uint(cN) % 32))
	if aN != 0 {
		goto cd
	}
	cO = cM
ce:
	cP = 0
	if aN != 0 {
		goto cf
	}
	aO = aM
cg:
	aP = int32(uint32(aO) >> 8)
	if aP != 0 {
		goto ch
	}
	cQ = cP
ci:
	if aP != 0 {
		goto cj
	}
	aQ = aO
ck:
	aR = int32(uint32(aQ) >> 4)
	if aR != 0 {
		goto cl
	}
	cR = 0
cm:
	if aR != 0 {
		goto cn
	}
	aS = aQ
co:
	aT = int32(uint32(aS) >> 2)
	if aT != 0 {
		goto cp
	}
	cS = 0
cq:
	if aT != 0 {
		goto cr
	}
	cT = aS
cs:
	if G != 0 {
		goto ct
	}
	cU = cO | base.B2i32(aM != cP) | cQ | cR | cS + base.B2i32(1 < uint32(cT))
cu:
	cV = (aL^-1)&32 + cJ + cU
	cW = 1
	cX = cK - cW
	if cX != 0 {
		aK = aK + 4
		G = G - cW
		cJ = cV
		cK = cX
		cL = aL
		goto ca
	}
	cY = cV
	goto b7
cb:
	aL = cL
	goto cc
cd:
	cO = cN
	goto ce
cf:
	aO = aN
	goto cg
ch:
	cQ = 8
	goto ci
cj:
	aQ = aP
	goto ck
cl:
	cR = 4
	goto cm
cn:
	aS = aR
	goto co
cp:
	cS = 2
	goto cq
cr:
	cT = aT
	goto cs
ct:
	cU = cM
	goto cu
b8:
	cZ = cY
	goto b9
bz:
	a2 = 0
	goto z
bA:
	c2 = c1
	goto bB
bC:
	aW = aV
	goto bD
bE:
	c3 = 8
	goto bF
bG:
	aY = aX
	goto bH
bI:
	c4 = 4
	goto bJ
bK:
	a0 = aZ
	goto bL
bM:
	c5 = 2
	goto bN
bO:
	c6 = a1
	goto bP
bR:
	a4 = a3
	goto bS
bT:
	db = Fn14386(m, c)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = db
	dc = 171
	dd = 1743
	if db == 0 {
		i = dd
		j = dc
		goto d
	}
	fO = Fn15988(m, a4, b+12)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if fO == 0 {
		i = dd
		j = dc
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	de = fQ
	goto bU
bV:
	i = 1750
	j = 173
	goto d
f:
	Fn14853(m, H)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	Fn14853(m, 0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	I = 0
	goto bZ
bW:
	Fn14853(m, h)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	H = df
	goto f
bX:
	H = h
	goto f
bY:
	H = h
	goto f
b0:
	i = 1756
	j = 174
	goto d
cv:
	i = 1762
	j = 129
	goto d
b1:
	dh = 0
	gf = Fn14731(m, d, dh, dh)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf == 0 {
		goto cv
	}
	a6 = d
	goto b2
b4:
	m.T0[dj].(func(*base.Module, int32))(m, p)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto b5
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dm != 0 {
		goto cw
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dn = gu - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dn
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(gv+dn<<2)))
	if uint32(a8) <= uint32(J) {
		goto C
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = a8 - J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = do - K
	a9 = 1
	ba = (do - a9) & 15
	if K&a9 == 0 {
		bb = K
		bc = ba
		goto D
	}
	dp = 1
	dq = K - dp
	if ba != 0 {
		bb = dq
		bc = ba - dp
		goto D
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gx
	bb = dq
	bc = 15
D:
	if a8 == J+a9 {
		goto C
	}
	bd = bc
	dr = bb
cx:
	if bd == 0 {
		goto cy
	}
	be = bd - 1
cz:
	if be != 0 {
		goto cA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gB
	ds = 15
cB:
	dt = dr - 2
	if dt != 0 {
		bd = ds
		dr = dt
		goto cx
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	goto j
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dm - 1
	goto j
cy:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gz
	be = 15
	goto cz
cA:
	ds = be - 1
	goto cB
}
func Fn15128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, ao, ap, aq, c, ar, as, at, N, au, O, P, av, aw, ax, Q int32
	var ay, az, R, l, e, d, k, A, B, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, i, j, bf, bg, bh, bi, bj, bk, b, f, q, r, bl, s int32
	var bm, t, bn, u, bo, v, bp, w, bq, x, br, y, bs, z, bt, C int32
	var bu, S, bv, T, bw, bx, U, by, bz, bA, n, bB, bC, bD, D, bE int32
	var V, E, bF, W, F, bG, X, G, bH, Y, H, bI, Z, I, bJ, aa int32
	var ab, bK, J, bL, ac, ad, bM, ae, bN, bO, bP, o, af, K, ag, bQ int32
	var ah, ai, aj, bR, g, h, bS, bT, ak, bU, bV, al, am, bW, bX, bY int32
	var bZ, b0, L, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, an, ck, cl int64
	p = 0
	ao = m.G0
	m.G0 = ao - 32
	ap = m.G0
	if ap < p {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn15906(m, 124, 8987827, 1303)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	if c == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	O = 786691
	P = 1360
	av = Fn15155(m, l2, l0, 9818, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if av == 0 {
		g = O
		h = P
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax == -1 {
		g = O
		h = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	Q = Fn15834(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	if Q == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = az
	R = 0
	l = R
	e = R
	d = aq
	k = p
	A = p
	B = p
b:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aA {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	case 16:
		goto E
	case 17:
		goto F
	case 18:
		goto G
	case 19:
		goto H
	case 20:
		goto I
	default:
	}
a:
	d = d + 8
	goto b
m:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b1 = m.G0
	m.G0 = b1 + 32
	return L
c:
	return 0
n:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	Fn15027(m, 8987827, 1352, 8696316)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	N = 0
	Fn15028(m, 6, 524294, N, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	L = 0
	goto f
e:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bV != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+40))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = al - am
	if am < al {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15908(m, bW, 8987827, 1569)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn16042(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	Fn15908(m, c, 8987827, 1572)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
i:
	L = 0
	goto f
d:
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	Fn15027(m, 8987827, h, 8696316)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	ak = 0
	Fn15028(m, 6, g, ak, ak)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	goto e
J:
	i = 193
	j = 1498
	switch l + A + B {
	case 0:
		goto K
	default:
		g = i
		h = j
		goto d
	case 3, 4:
		goto g
	}
o:
	goto J
C:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = be
	goto a
B:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bc
	d = d + 8
	goto b
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ba
	d = d + 8
	goto b
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a8
	d = d + 8
	goto b
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a6
	d = d + 8
	goto b
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = a4
	d = d + 8
	goto b
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = a2
	d = d + 8
	goto b
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a0
	d = d + 8
	k = k + 1
	goto b
G:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aY
	e = e + 1
	d = d + 8
	goto b
F:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aW
	e = e + 1
	d = d + 8
	goto b
E:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aU
	e = e + 1
	d = d + 8
	goto b
D:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aS
	e = e + 1
	d = d + 8
	goto b
u:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	d = d + 8
	goto b
t:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aO
	l = l + 1
	d = d + 8
	goto b
s:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aM
	l = l + 1
	d = d + 8
	goto b
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aK
	d = d + 8
	B = 1
	goto b
H:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aI
	d = d + 8
	A = 1
	goto b
r:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG
	d = d + 8
	B = 1
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aE
	d = d + 8
	A = 1
	goto b
p:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aC
	d = d + 8
	k = k + 1
	goto b
g:
	if e != 0 {
		goto L
	}
	if k != 2 {
		g = i
		h = j
		goto d
	}
M:
	if l2 != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	bk = m.G0
	b = bk - 304
	m.G0 = b
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f
	q = b + 32
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q))) = 8773076
	r = b + 12
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 276
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(r))) = 8686228
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = b3
	s = b + 12
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 268
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(s))) = 8686214
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	t = b + 12
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(t))) = 8855566
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = b7
	u = b + 12
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 300
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = 8949868
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	v = b + 12
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = 8426926
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	ca = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cb
	w = b + 12
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 292
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = 8509077
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	cc = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cd
	x = b + 12
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 288
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = 8727236
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	ce = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = cf
	y = b + 12
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 284
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = 8406213
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bs
	cg = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ch
	z = b + 12
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 280
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = 8973653
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	ci = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cj
	C = b + 12
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	an = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(C))) = an
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bu
	ck = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cl
	S = 0
	if c == S {
		n = S
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bv == 0 {
		n = -1
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if T == 0 {
		goto P
	}
	bz = m.T0[T].(func(*base.Module, int32) int32)(m, b+32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	n = bz
h:
	if n <= 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	D = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	bE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bE != 0 {
		goto Q
	}
	E = D
R:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bF != 0 {
		goto S
	}
	F = E
T:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bG != 0 {
		goto U
	}
	G = F
V:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bH != 0 {
		goto W
	}
	H = G
X:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bI != 0 {
		goto Y
	}
	I = H
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bJ != 0 {
		goto aa
	}
	ab = I
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bK != 0 {
		goto ac
	}
ad:
	J = 0
	if c == J {
		o = J
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bL == 0 {
		o = J
		goto k
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ad == ac {
		goto ae
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ad)+108))
	ae = bM
af:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, ac, ae)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	o = bO
k:
	if o == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if af == 0 {
		goto l
	}
	K = o
	ag = af
ag:
	bQ = Fn28015(m, 8531600, ag)
	a = m.M
	if bQ == 0 {
		goto ah
	}
	ah = K + 20
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != 0 {
		K = ah
		ag = ai
		goto ag
	}
l:
	aj = 0
ai:
	if aj == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR | 16777216
j:
	m.G0 = b + 304
	if 0 < n {
		goto aj
	}
	g = 225
	h = 1507
	goto d
K:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bf != 0 {
		goto g
	}
	if e == 0 {
		g = i
		h = j
		goto d
	}
	goto g
L:
	if e < 3 {
		g = i
		h = j
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bg == 0 {
		g = i
		h = j
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bh == 0 {
		g = i
		h = j
		goto d
	}
	if k == 2 {
		goto M
	}
	g = i
	h = j
	goto d
N:
	bi = Fn16045(m, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	if bi == 0 {
		goto e
	}
	goto O
P:
	Fn15026(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	Fn15027(m, 8978861, 65, 8582149)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	U = 0
	Fn15028(m, 6, 197, U, U)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	n = 0
	goto h
Q:
	V = D | 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	E = V
	goto R
S:
	W = E | 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	F = W
	goto T
U:
	X = F | 16384
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	G = X
	goto V
W:
	Y = G | 4194304
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	H = Y
	goto X
Y:
	Z = H | 1048576
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	I = Z
	goto Z
aa:
	aa = I | 512
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = aa
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab | 268435456
	goto ad
ae:
	ae = 0
	goto af
ah:
	aj = K
	goto ai
aj:
	L = c
	goto f
}
func Fn15770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var y, cw, z, cx, P, bb, bc, K, S, ah, cy, c, cz, ai, aA, cA int32
	var bd, A, cB, cC, be, cD, cE, cF, cG, cH, cI, bf, cJ, e, cK, b int32
	var cL, bg, cM, r, cN, aB, cO, aC, cP, cQ, cR, T, cS, bh, G, cT int32
	var bi, cU, aD, cV, cW, aE, C, bj, cX, L, cY, D, cZ, p, c0, bk int32
	var c1, bl, bm, bn, h, aj, bo, c2, c3, c4, Q, c5, E, aF, N, c6 int32
	var U, bp, bq, V, c7, c8, br, bs, W, bt, bu, X, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, bv, dl, dm, R, aG, aH, Y, bw int32
	var bx, aI, ak, dn, Z, by, bz, bA, do, dp, aJ, aK, bB, bC, bD, bE int32
	var bF, al, am, an, dq, dr, ds, dt, bG, du, dv, dw, dx, dy, aa, bH int32
	var bI, aL, ao, dz, ab, bJ, bK, bL, dA, dB, aM, aN, bM, bN, bO, bP int32
	var bQ, ap, aq, bR, f, H, q, ac, B, g, dC, dD, dE, aO, dF, dG int32
	var dH, dI, dJ, dK, dL, bS, aP, dM, I, bT, dN, O, dO, J, ar, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bU int32
	var aQ, as, d5, ad, bV, bW, bX, d6, d7, aR, aS, bY, bZ, b0, b1, b2 int32
	var at, au, b3, b4, F, d8, aT, b5, ae, b6, b7, aU, av, d9, af, b8 int32
	var b9, ca, ea, eb, aV, aW, cb, cc, cd, ce, cf, aw, ax, aX, ec, ed int32
	var ag, ee, ef, cg, eg, eh, ei, ch, ej, ek, el, ci, em, cj, en, ck int32
	var eo, ep, eq, er, es, et, aY, aZ, a0, a1, a2, cl, cm, cn, a3, s int32
	var t, u, v, w, x, i, j, d, k, l, n, o, eu, ev, ew, co int32
	var ex, cp, a4, ey, ay, cq, az, a5, a6, cr, cs, ez, eA, a7, a8, a9 int32
	var ct, eB, eC, ba, eD, eE, cu, cv, eF, eG, eH, eI int32
	_ = d4
	y = 0
	cw = m.G0
	z = cw - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	if l2 == y {
		goto L
	}
	P = y
M:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bb != 0 {
		S = l5
		ah = bb
		goto n
	}
	if 2047 < uint32(l4) {
		goto N
	}
	bc = 160
O:
	if l5 != 0 {
		goto P
	}
	K = bc
Q:
	if K == 160 {
		goto R
	}
	if K != 256 {
		goto S
	}
	S = K
	ah = 9173081
n:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	c = Fn15101(m, l0, ah, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if c != 0 {
		goto T
	}
U:
	ai = 0
	s = ai
	t = ai
	u = ai
	v = y
	w = ai
	x = y
c:
	i = s
	j = t
	d = u
	k = v
	l = 0
	n = w
	o = x
b:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eu != i {
		goto V
	}
W:
	Fn15908(m, o, 8986001, 805)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if d != 0 {
		goto X
	}
Y:
	Fn14383(m, d)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn14472(m, k)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn15083(m, j)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn15079(m, n)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.G0 = z + 16
	return l
L:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	P = cx
	goto M
T:
	aA = Fn15178(m, c)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if aA <= 0 {
		goto v
	}
	bd = aA << 3
	if S != 0 {
		goto Z
	}
	A = bd
aa:
	if uint32(l4) <= uint32(A) {
		goto g
	}
	switch l3 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 131072
v:
	a3 = 0
	s = a3
	t = a3
	u = a3
	v = y
	w = c
	x = y
	goto c
N:
	bc = 256
	goto O
P:
	K = l5
	goto Q
R:
	S = K
	ah = 9203405
	goto n
S:
	if K != 224 {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 32
		goto U
	}
	S = K
	ah = 9183080
	goto n
a:
	return 0
e:
	e = Fn15082(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	b = Fn14379(m, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if b == 0 {
		goto ad
	}
	Fn14384(m, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	r = Fn14386(m, b)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aB = Fn14386(m, b)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aC = Fn14386(m, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn14386(m, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	T = Fn14386(m, b)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if T == 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l2 != 0 {
		goto af
	}
	aD = P & 1
	if aD == 0 {
		goto w
	}
	if G != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 512
h:
	cn = 0
	s = G
	t = e
	u = b
	v = cn
	w = c
	x = cn
	goto c
Z:
	A = S
	goto aa
ab:
	if 513 <= uint32(A) {
		goto ai
	}
	if base.B2i32(255 < uint32(A))&base.B2i32(3072 <= uint32(l4)) != 0 {
		goto e
	}
	if base.B2i32(223 < uint32(A))&base.B2i32(2048 <= uint32(l4)) != 0 {
		goto e
	}
	if base.B2i32(159 < uint32(A))&base.B2i32(1024 <= uint32(l4)) != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn15027(m, 8986001, 94, 9074164)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bf = 0
	Fn15028(m, 10, 114, bf, bf)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto g
ac:
	if base.B2i32(l4 == 1024)&base.B2i32(A == 160) != 0 {
		goto e
	}
	if l4 == 2048 {
		goto aj
	}
ak:
	Fn15026(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15027(m, 8986001, 77, 9074164)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	be = 0
	Fn15028(m, 5, 127, be, be)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto g
aj:
	if A == 224 {
		goto e
	}
	if A == 256 {
		goto e
	}
	goto ak
ai:
	Fn15026(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn15027(m, 8986001, 82, 9074164)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	Fn15028(m, 10, 114, 9195068, z)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto g
ad:
	bg = 0
	s = bg
	t = e
	u = bg
	v = y
	w = c
	x = y
	goto c
ae:
	s = 0
	t = e
	u = b
	v = y
	w = c
	x = y
	goto c
o:
	if bh != 0 {
		goto al
	}
	C = aA
am:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bj == 0 {
		goto x
	}
	if aE != 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = G
	H = bj
	q = 0
	ac = cX
an:
	B = 0
	g = Fn14471(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if g == 0 {
		goto ao
	}
	dD = Fn14473(m, g, H, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		i = f
		j = e
		d = b
		k = g
		l = B
		n = c
		o = q
		goto b
	}
	aO = P & 2
	if aO != 0 {
		goto ap
	}
aq:
	dI = Fn14450(m, aB, H, 23346280)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		i = f
		j = e
		d = b
		k = g
		l = B
		n = c
		o = q
		goto b
	}
	dK = Fn14396(m, aC, 0, aB, ac, b)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK == 0 {
		i = f
		j = e
		d = b
		k = g
		l = B
		n = c
		o = q
		goto b
	}
	if f == 0 {
		goto y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bS == -1 {
		goto y
	}
	aP = 0
	dM = m.G0
	I = dM + -64
	m.G0 = I
	bT = Fn15178(m, c)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if bT <= 0 {
		aT = aP
		goto z
	}
	O = Fn15082(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if O == 0 {
		aT = aP
		goto z
	}
	J = aP
	ar = 1
ar:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(ar)
	dP = int32(uint32(ar) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(I)+1)) = uint8(dP)
	dQ = Fn15089(m, O, c)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		F = J
		goto d
	}
	dS = Fn15090(m, O, f, C)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		F = J
		goto d
	}
	dU = Fn15090(m, O, 23447752, 4)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		F = J
		goto d
	}
	dW = Fn15090(m, O, I, 3)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		F = J
		goto d
	}
	dY = Fn15092(m, O, I, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		F = J
		goto d
	}
	d0 = Fn14416(m, I, bT, T)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		F = J
		goto d
	}
	d2 = Fn14398(m, r, T, aC, H, b, g)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		F = J
		goto d
	}
	d4 = 23346280
	if r == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aQ != 0 {
		goto at
	}
	as = 1
au:
	d5 = *(*int32)(unsafe.Add(a, _consts[74]))
	if aQ != d5 {
		at = as
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bV = *(*int32)(unsafe.Add(a, _consts[75]))
	if bV < ad {
		at = as
		goto i
	}
	if aQ != 0 {
		goto av
	}
	bW = -1
aw:
	if ad < bV {
		goto A
	}
	if ad <= 0 {
		goto ax
	}
	bX = ad<<2 - 4
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	d7 = *(*int32)(unsafe.Add(a, _consts[76]))
	aR = bX + d6
	aS = d7 + bX
	bY = ad + 1
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(b0) < uint32(bZ) {
		at = as
		goto i
	}
	if uint32(bZ) < uint32(b0) {
		goto A
	}
	b1 = 4
	b2 = bY - 1
	if 2 <= b2 {
		aR = aR - b1
		aS = aS - b1
		bY = b2
		goto ay
	}
	au = 0
p:
	if 0 < au {
		F = 1
		goto d
	}
	b3 = 0
	b4 = ar + 1
	if b4 != 65536 {
		J = b3
		ar = b4
		goto ar
	}
	F = b3
d:
	Fn15083(m, O)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aT = F
z:
	m.G0 = I - -64
	if aT == 0 {
		goto az
	}
	b5 = 1
	if l2 != 0 {
		ag = b5
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != 0 {
		goto aA
	}
	b6 = 0
aB:
	if b6 == 0 {
		goto aC
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aU != 0 {
		goto aD
	}
	av = 1
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if aU != d9 {
		aw = av
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if b8 < af {
		aw = av
		goto k
	}
	if aU != 0 {
		goto aF
	}
	b9 = -1
aG:
	if af < b8 {
		goto B
	}
	if af <= 0 {
		goto aH
	}
	ca = af<<2 - 4
	ea = *(*int32)(unsafe.Add(a, uint32(r)))
	eb = *(*int32)(unsafe.Add(a, uint32(ae)))
	aV = ca + ea
	aW = eb + ca
	cb = af + 1
aI:
	cc = *(*int32)(unsafe.Add(a, uint32(aV)))
	cd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(cd) < uint32(cc) {
		aw = av
		goto k
	}
	if uint32(cc) < uint32(cd) {
		goto B
	}
	ce = 4
	cf = cb - 1
	if 2 <= cf {
		aV = aV - ce
		aW = aW - ce
		cb = cf
		goto aI
	}
	ax = 0
q:
	if ax == 0 {
		ag = b5
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 32768
	i = f
	j = e
	d = b
	k = g
	l = B
	n = c
	o = q
	goto b
af:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(cT == bi) == base.B2i32(cU != bi) {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 2048
		s = G
		t = e
		u = b
		v = y
		w = c
		x = 0
		goto c
	}
	aE = P & 1
	goto o
w:
	if P&2 == 0 {
		aE = aD
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cW != 0 {
		aE = aD
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1024
	goto h
ag:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if 0 <= cV {
		goto w
	}
	goto ah
al:
	C = bh
	goto am
C:
	s = h
	t = e
	u = b
	v = 0
	w = c
	x = p
	goto c
r:
	if a0 != 0 {
		goto aJ
	}
	cl = 2
aK:
	if aZ != 0 {
		goto aL
	}
	cm = 1
aM:
	i = aY
	j = e
	d = b
	k = a1
	l = cm
	n = c
	o = a2
	goto b
x:
	L = Fn14386(m, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	D = Fn14386(m, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	if uint32(C<<3) < uint32(A) {
		goto aN
	}
	p = Fn15905(m, C, 8986001, 653)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	if G == 0 {
		goto aO
	}
	bm = l4<<2 - 1
	if l2 != 0 {
		h = G
		aj = bm
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bn <= bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 4096
	s = G
	t = e
	u = b
	v = 0
	w = c
	x = p
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 262144
	goto h
s:
	bo = l4 - 1
	c2 = base.I32_div_u_s(bo, bd)
	c3 = Fn14486(m, cQ, 23346280, bo)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto C
	}
	Q = int32(uint32(A) >> 3)
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = 0
	aF = base.B2i32(h != c5)
aQ:
	N = 0
	c6 = m.G0
	U = c6 + -64
	m.G0 = U
	bp = z + 8
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	V = Fn15178(m, c)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if b == 0 {
		goto aR
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	br = c8
aS:
	if V <= 0 {
		aG = bq
		aH = N
		goto D
	}
	bs = V + U
	if uint32(Q) < uint32(V) {
		goto aT
	}
	W = U
aU:
	bt = W + Q - 1
	bu = Q - V
	X = bq
aV:
	c9 = Fn15223(m, l7, 0, X)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		R = N
		goto f
	}
	if aF != 0 {
		goto aW
	}
aX:
	dd = Fn15099(m, h, C, U, 0, c)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		R = N
		goto f
	}
	if uint32(Q) <= uint32(V) {
		goto E
	}
	if bu == 0 {
		goto E
	}
	base.MemoryFill(m, bs, int32(0), bu)
E:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	dg = df | 128
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	di = dh | 1
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(di)
	dj = Fn14416(m, W, Q, D)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		R = N
		goto f
	}
	bv = Fn15228(m, D, b, l7)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if 0 < bv {
		goto aY
	}
	if aF == 0 {
		goto aZ
	}
	if bv == 0 {
		X = X + 1
		goto aV
	}
	R = N
f:
	aG = X + 1
	aH = R
D:
	*(*int32)(unsafe.Add(a, uint32(bp))) = aG
	m.G0 = U - -64
	if aH == 0 {
		s = h
		t = e
		u = b
		v = E
		w = c
		x = p
		goto c
	}
	if l2 != 0 {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Y != 0 {
		goto a0
	}
	bw = 0
a1:
	if bw == 0 {
		goto a2
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aI != 0 {
		goto a3
	}
	ak = 1
a4:
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aI != dn {
		al = ak
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)+4))
	by = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if by < Z {
		al = ak
		goto l
	}
	if aI != 0 {
		goto a5
	}
	bz = -1
a6:
	if Z < by {
		goto G
	}
	if Z <= 0 {
		goto a7
	}
	bA = Z<<2 - 4
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	dp = *(*int32)(unsafe.Add(a, uint32(Y)))
	aJ = bA + do
	aK = dp + bA
	bB = Z + 1
a8:
	bC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(bD) < uint32(bC) {
		al = ak
		goto l
	}
	if uint32(bC) < uint32(bD) {
		goto G
	}
	bE = 4
	bF = bB - 1
	if 2 <= bF {
		aJ = aJ - bE
		aK = aK - bE
		bB = bF
		goto a8
	}
	am = 0
t:
	if am == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 16384
	s = h
	t = e
	u = b
	v = E
	w = c
	x = p
	goto c
a9:
	h = bk
	aj = l4<<2 - 1
	goto s
aO:
	if l2 == 0 {
		goto ba
	}
	bk = Fn15905(m, C, 8986001, 664)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if bk != 0 {
		goto a9
	}
bb:
	bl = 0
	s = bl
	t = e
	u = b
	v = bl
	w = c
	x = p
	goto c
ba:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 512
	goto bb
aP:
	h = G
	aj = bn
	goto s
bc:
	dw = Fn15223(m, l7, 2, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto C
	}
	if l2 == 0 {
		goto bd
	}
be:
	bR = 0
	if P&3 == 1 {
		aY = h
		aZ = bR
		a0 = bR
		a1 = E
		a2 = p
		goto r
	}
	f = h
	H = L
	q = p
	ac = D
	goto an
bf:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	s = h
	t = e
	u = b
	v = E
	w = c
	x = p
	goto c
aR:
	br = 0
	goto aS
aT:
	W = bs - Q
	goto aU
aW:
	db = Fn16360(m, br, h, C, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db <= 0 {
		R = N
		goto f
	}
	goto aX
aY:
	R = 1
	goto f
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = dm | 16
	aG = X + 1
	aH = N
	goto D
F:
	an = 0
	dq = Fn15223(m, l7, 2, an)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		i = h
		j = e
		d = b
		k = E
		l = an
		n = c
		o = p
		goto b
	}
	ds = Fn15223(m, l7, 3, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == 0 {
		i = h
		j = e
		d = b
		k = E
		l = an
		n = c
		o = p
		goto b
	}
	if C != 0 {
		goto bg
	}
bh:
	bG = Fn15771(m, b, c, aj, c2, p, C, D, L, l4, l7, z+12, l6)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if 0 < bG {
		goto bc
	}
	if bG < 0 {
		i = h
		j = e
		d = b
		k = E
		l = an
		n = c
		o = p
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != dv {
		aF = 1
		goto aQ
	}
	goto bf
a0:
	bw = D
	goto a1
a2:
	if D != 0 {
		goto bi
	}
	bx = base.B2i32(Y != 0)
bj:
	am = bx
	goto t
bi:
	bx = -1
	goto bj
a3:
	ak = -1
	goto a4
l:
	am = al
	goto t
a5:
	bz = 1
	goto a6
G:
	al = bz
	goto l
a7:
	am = 0
	goto t
bg:
	base.MemoryCopy(m, p, h, C)
	goto bh
bd:
	dy = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dy != aj {
		s = h
		t = e
		u = b
		v = E
		w = c
		x = p
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa != 0 {
		goto bk
	}
	bH = 0
bl:
	if bH == 0 {
		goto bm
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if aL != 0 {
		goto bn
	}
	ao = 1
bo:
	dz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if aL != dz {
		ap = ao
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bJ < ab {
		ap = ao
		goto m
	}
	if aL != 0 {
		goto bp
	}
	bK = -1
bq:
	if ab < bJ {
		goto H
	}
	if ab <= 0 {
		goto br
	}
	bL = ab<<2 - 4
	dA = *(*int32)(unsafe.Add(a, uint32(L)))
	dB = *(*int32)(unsafe.Add(a, uint32(aa)))
	aM = bL + dA
	aN = dB + bL
	bM = ab + 1
bs:
	bN = *(*int32)(unsafe.Add(a, uint32(aM)))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(bO) < uint32(bN) {
		ap = ao
		goto m
	}
	if uint32(bN) < uint32(bO) {
		goto H
	}
	bP = 4
	bQ = bM - 1
	if 2 <= bQ {
		aM = aM - bP
		aN = aN - bP
		bM = bQ
		goto bs
	}
	aq = 0
u:
	if aq != 0 {
		s = h
		t = e
		u = b
		v = E
		w = c
		x = p
		goto c
	}
	goto be
bk:
	bH = L
	goto bl
bm:
	if L != 0 {
		goto bt
	}
	bI = base.B2i32(aa != 0)
bu:
	aq = bI
	goto u
bt:
	bI = -1
	goto bu
bn:
	ao = -1
	goto bo
m:
	aq = ap
	goto u
bp:
	bK = 1
	goto bq
H:
	ap = bK
	goto m
br:
	aq = 0
	goto u
ao:
	i = f
	j = e
	d = b
	k = 0
	l = B
	n = c
	o = q
	goto b
ap:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dG = Fn15776(m, b, g, H, ac, dF, T, l6)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG == 0 {
		i = f
		j = e
		d = b
		k = g
		l = B
		n = c
		o = q
		goto b
	}
	goto aq
j:
	ee = Fn15223(m, l7, 3, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		i = f
		j = e
		d = b
		k = g
		l = B
		n = c
		o = q
		goto b
	}
	if l2 == 0 {
		aY = f
		aZ = aO
		a0 = ag
		a1 = g
		a2 = q
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cg != H {
		goto bv
	}
bw:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ch != ac {
		goto bx
	}
by:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ci != r {
		goto bz
	}
	ck = r
bA:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eo == 0 {
		i = f
		j = e
		d = b
		k = g
		l = B
		n = c
		o = q
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ep == 0 {
		i = f
		j = e
		d = b
		k = g
		l = B
		n = c
		o = q
		goto b
	}
	if ck == 0 {
		i = f
		j = e
		d = b
		k = g
		l = B
		n = c
		o = q
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	er = Fn15764(m, l1, f, C, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		i = f
		j = e
		d = b
		k = g
		l = B
		n = c
		o = q
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = et
	aY = f
	aZ = aO
	a0 = ag
	a1 = g
	a2 = q
	goto r
y:
	aX = 0
	if l2 == aX {
		ag = aX
		goto j
	}
	ec = Fn15772(m, b, g, r, T, H, aC, aB, z+4)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		s = f
		t = e
		u = b
		v = g
		w = c
		x = q
		goto c
	}
	ag = aX
	goto j
as:
	if r != 0 {
		goto bB
	}
	bU = 1
bC:
	au = bU
	goto p
bB:
	bU = -1
	goto bC
at:
	as = -1
	goto au
i:
	au = at
	goto p
av:
	bW = 1
	goto aw
A:
	at = bW
	goto i
ax:
	au = 0
	goto p
az:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1024
	i = f
	j = e
	d = b
	k = g
	l = B
	n = c
	o = q
	goto b
aA:
	b6 = r
	goto aB
aC:
	if r != 0 {
		goto bD
	}
	b7 = base.B2i32(ae != 0)
bE:
	ax = b7
	goto q
bD:
	b7 = -1
	goto bE
aD:
	av = -1
	goto aE
k:
	ax = aw
	goto q
aF:
	b9 = 1
	goto aG
B:
	aw = b9
	goto k
aH:
	ax = 0
	goto q
bv:
	Fn14406(m, cg)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = Fn14410(m, H)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eh
	goto bw
bx:
	Fn14406(m, ch)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = Fn14410(m, ac)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ek
	goto by
bz:
	Fn14406(m, ci)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cj = Fn14410(m, r)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cj
	ck = cj
	goto bA
aJ:
	cl = 1
	goto aK
aL:
	cm = cl
	goto aM
V:
	Fn15908(m, i, 8986001, 804)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto W
X:
	if d != 0 {
		goto bF
	}
I:
	goto Y
bF:
	co = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if co != 0 {
		goto bG
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cp = ex - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cp
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ey+cp<<2)))
	if uint32(a4) <= uint32(ay) {
		goto J
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = a4 - ay
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cq - az
	a5 = 1
	a6 = (cq - a5) & 15
	if az&a5 == 0 {
		a7 = az
		a8 = a6
		goto K
	}
	cr = 1
	cs = az - cr
	if a6 != 0 {
		a7 = cs
		a8 = a6 - cr
		goto K
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eA
	a7 = cs
	a8 = 15
K:
	if a4 == ay+a5 {
		goto J
	}
	a9 = a8
	ct = a7
bH:
	if a9 == 0 {
		goto bI
	}
	ba = a9 - 1
bJ:
	if ba != 0 {
		goto bK
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eE
	cu = 15
bL:
	cv = ct - 2
	if cv != 0 {
		a9 = cu
		ct = cv
		goto bH
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	goto I
bG:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = co - 1
	goto I
bI:
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eC
	ba = 15
	goto bJ
bK:
	cu = ba - 1
	goto bL
}
func Fn17043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, c, b, l, aP, K, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, L, a2, s, a3, a4, a5, a6, a7, a8, a9, ba, N, bb, e int32
	var bc, O, bd, be, P, bf, Q, R, bg, S, z, A, bh, T, B, U int32
	var V, W, C, X, t, Y, bi, Z, aa, D, ab, bj, ac, E, bk, F int32
	var bl, o, bm, bn, bo, ad, bp, ae, af, bq, br, bs, ag, bt, bu, bv int32
	var ah, bw, bx, by, bz, ai, bA, G, bB, bC, bD, bE, aj, bF, bG, bH int32
	var h, bI, ak, p, u, bJ, bK, bL, i, bM, al, v, bN, bO, bP, am int32
	var bQ, an, bR, ao, bS, bT, bU, bV, ap, bW, j, bX, aq, ar, q, w int32
	var bY, bZ, b0, f, b1, b2, b3, b4, as, b5, n, b6, b7, at, b8, b9 int32
	var ca, cb, au, cc, cd, av, r, ce, aw, cf, cg, H, x, ch, ci, cj int32
	var ck, cl, ax, k, cm, ay, I, y, cn, co, cp, g, cq, az, aA, cr int32
	var aB, cs, ct, cu, cv, aC, cw, cx, cy, aD, cz, cA, aE, cB, aF, aG int32
	var cC, aH, cD, cE, aI, cF, cG, cH, aJ, aK, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, aL, cW, cX, cY, aM, aN, cZ, c0 int32
	var d int32
	var J, c1, c2 int64
	aO = m.G0
	c = aO - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 1
	switch l0 - l {
	case 0:
		goto h
	default:
		d = l
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 14:
		goto B
	}
b:
	m.G0 = c + 16
	return d
i:
	Fn16624(m, n)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d = 0
	goto b
B:
	if b == 0 {
		d = l
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn15908(m, cX, 8982573, 595)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aM
	if aL == aM {
		d = l
		goto b
	}
	aN = Fn15919(m, aL, 8982573, 598)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	d = base.B2i32(aN != 0)
	goto b
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK == 0 {
		goto d
	}
	cI = m.T0[aK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto d
	}
	d = 0
	goto b
A:
	s = b + 104
	a3 = Fn15168(m, 23440220, 9203405)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5&1048832 != 256 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a6
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(s))) = c2
	N = 1
C:
	if N == 0 {
		goto D
	}
E:
	e = Fn16911(m, b, 770, c+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto k
	}
	if O == -1 {
		goto k
	}
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15027(m, 8982573, 252, 8994543)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 13, 183, 8457684, P)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	d = P
	goto b
h:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 32895
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = J
	a2 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	d = l
	goto b
z:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	K = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if K == 0 {
		goto F
	}
	aQ = m.T0[K].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		d = 0
		goto b
	}
F:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn16639(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn16655(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn14151(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn14151(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn16527(m, a0, 10751)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		goto h
	}
a:
	return 0
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a9 = Fn14663(m, 23566536, 23440220, b, s, 0, a7, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	N = a9
	goto C
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb | 1048576
	goto E
k:
	if e != 0 {
		goto G
	}
	if O == -1 {
		goto l
	}
H:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs | 128
l:
	ag = Fn16911(m, b, 90, c+8)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	if ag != 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu == -1 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv | 128
m:
	ah = Fn16911(m, b, 88, c+8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if ah != 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx == -1 {
		goto n
	}
	Fn15026(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15027(m, 8982573, 271, 8994543)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 13, 183, 8672290, ai)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d = ai
	goto b
G:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = Q | 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bg <= 0 {
		goto I
	}
	S = Q | 5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	z = S
	A = 1
J:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < bh {
		goto K
	}
	B = z
	U = A
L:
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = base.B2i32(0 < V)
	if 0 < V {
		goto M
	}
	C = B
N:
	X = U + W
	if 1 < uint32(X) {
		goto O
	}
	t = C
P:
	Y = 0
	if base.B2i32(W == Y)&base.B2i32(uint32(X) < 2) == Y {
		goto Q
	}
R:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 0 < bi {
		goto S
	}
	aa = t
T:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D != 0 {
		goto U
	}
V:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		af = 1
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if bm == 1 {
		goto X
	}
	ae = 1
Y:
	af = ae
W:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bq != 1 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 3
o:
	if af == 0 {
		goto H
	}
	goto l
I:
	z = R
	A = 0
	goto J
K:
	T = z | 8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	B = T
	U = A + 1
	goto L
M:
	C = B | 16
	goto N
O:
	t = C | 2
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto R
S:
	Z = t | 32
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = Z
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa | 64
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if ab <= 0 {
		goto Z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if ab == 1 {
		F = E
		goto p
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	F = bk<<8 | E
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F & 32895
	goto V
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	F = bj
	goto p
X:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn17054(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ad = Fn16660(m, o, bl)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	ae = base.B2i32(ad != 0)
	goto Y
n:
	G = Fn16911(m, b, 140, c+8)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if G != 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC == -1 {
		goto q
	}
	Fn15026(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn15027(m, 8982573, 277, 8994543)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 13, 183, 8588228, aj)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d = aj
	goto b
q:
	if G == 0 {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bG != 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH | 128
r:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto aa
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = bI
ab:
	if ak <= 0 {
		goto s
	}
	p = 0
ac:
	u = 0
	if h == u {
		i = u
		goto e
	}
	if p < 0 {
		i = u
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bJ <= p {
		i = u
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+p<<2)))
	i = bL
e:
	if i == 0 {
		goto ad
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	al = bM
ae:
	v = Fn16144(m, al)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if v == 857 {
		goto af
	}
ag:
	if i == 0 {
		goto ah
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = base.B2i32(0 < bP)
ai:
	if am == 0 {
		goto c
	}
	if v == 90 {
		goto c
	}
	if v == 140 {
		goto c
	}
	if v == 770 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ | 512
s:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bS == 0 {
		goto aj
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto ak
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = bX
al:
	if aq <= 0 {
		goto t
	}
	ar = 0
	q = 0
am:
	w = 0
	if j == w {
		f = w
		goto f
	}
	if q < 0 {
		f = w
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if bY <= q {
		f = w
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+q<<2)))
	f = b0
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == 0 {
		goto an
	}
	n = Fn16916(m, f, 771, c+12)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if n == 0 {
		goto ao
	}
ap:
	if n != 0 {
		goto aq
	}
	H = ar
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	x = Fn16916(m, f, 141, c+12)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if x == 0 {
		goto as
	}
at:
	if x != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = -1
av:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == ax {
		goto aw
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = cm
ax:
	if 0 < ay {
		goto u
	}
ay:
	aG = q + 1
	if j == 0 {
		goto az
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = cC
aA:
	if aG < aH {
		ar = H
		q = aG
		goto am
	}
t:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aI = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if aI == 0 {
		goto v
	}
	cF = m.T0[aI].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto v
	}
	d = 0
	goto b
aa:
	ak = -1
	goto ab
ad:
	al = 0
	goto ae
af:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO | 4096
	goto ag
c:
	an = p + 1
	if h == 0 {
		goto aB
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = bR
aC:
	if an < ao {
		p = an
		goto ac
	}
	goto s
ah:
	am = 0
	goto ai
aB:
	ao = -1
	goto aC
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT | 128
	Fn15026(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15027(m, 8982573, 92, 8516201)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 13, 184, 8923540, ap)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = ap
	goto b
ak:
	aq = -1
	goto al
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD | 128
	goto t
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2 | 128
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8982573, 124, 8516201)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	as = 0
	Fn15028(m, 13, 184, 8923618, as)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = as
	goto b
w:
	goto aD
ao:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b7 != -1 {
		goto w
	}
	goto ap
aq:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != 0 {
		goto aE
	}
aF:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9 | 128
	Fn15026(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15027(m, 8982573, 144, 8516201)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = 0
	Fn15028(m, 13, 219, 8483310, au)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn16624(m, n)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = au
	goto b
aG:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto aH
	}
	aw = av
aI:
	cf = Fn16524(m, aw, n)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto i
	}
	H = n
	goto ar
aE:
	b8 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if b8 != 0 {
		goto aG
	}
	goto aF
aH:
	r = Fn16511(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if r != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r == 0 {
		goto i
	}
	aw = r
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 10752
	goto aK
as:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ci != -1 {
		goto w
	}
	goto at
au:
	cj = Fn14105(m, x)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cj
	Fn14151(m, x)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto av
aw:
	ay = -1
	goto ax
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = 0
	if k == y {
		g = y
		goto g
	}
	if I < 0 {
		g = y
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if cn <= I {
		g = y
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co+I<<2)))
	g = cp
g:
	if g == 0 {
		goto aL
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	az = cq
aM:
	aA = Fn16144(m, az)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aA == 142 {
		goto aN
	}
aO:
	if g == 0 {
		goto aP
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = base.B2i32(0 < cy)
aQ:
	if aA == 771 {
		goto x
	}
	if aD == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz | 512
x:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = cA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	if k == 0 {
		goto aR
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = cB
aS:
	if aE < aF {
		goto u
	}
	goto ay
aL:
	az = 0
	goto aM
aN:
	aB = Fn16755(m, g)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if aB == 0 {
		goto aT
	}
	Fn14151(m, aB)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aO
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct | 128
	Fn15026(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn15027(m, 8982573, 192, 8516201)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aC = 0
	Fn15028(m, 13, 184, 8923577, aC)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	d = aC
	goto b
aP:
	aD = 0
	goto aQ
aR:
	aF = -1
	goto aS
az:
	aH = -1
	goto aA
v:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH | 256
	d = 1
	goto b
d:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn16639(m, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn16655(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn14151(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn14151(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn16527(m, cS, 10751)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn15908(m, cU, 8982573, 331)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	d = l
	goto b
}
func Fn21297(m *base.Module, l0 int32) int32 {
	a := m.M
	var bx, c, aw, E, n, by, F, ax, bz, ay, d, bA, G, H, az, bB int32
	var bC, aA, aB, bD, bE, aC, I, bF, bG, p, J, bH, aD, b, K, e int32
	var aE, bI, g, q, j, bJ, L, N, aF, aG, r, O, P, aH, aI, s int32
	var Q, R, aJ, aK, t, S, T, aL, aM, u, U, V, aN, aO, v, W int32
	var X, aP, aQ, w, Y, Z, aR, aS, x, aa, ab, aT, aU, y, ac, ad int32
	var aV, aW, z, ae, af, aX, aY, A, ag, bK, aZ, bL, bM, ah, a0, bN int32
	var bO, a1, bP, a2, ai, bQ, a3, bR, aj, ak, a4, B, al, a5, a6, am int32
	var a7, a8, an, a9, ba, ao, bb, bc, bS, bd, bT, h, be, bU, k, ap int32
	var bf, bg, bh, bV, bi, aq, bj, bW, ar, bk, bl, C, bX, D, bY, bZ int32
	var l int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, as, ch, ci, at int64
	var f, bm, bn, au, bo, bp, o, cj, ck, cl, cm, bq, br, bs, cn, bt float64
	var co, bu, cp, i, av, bv, bw float64
	bx = m.G0
	c = bx - 96
	m.G0 = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(E)+22)))
	by = base.B2i32(n == 1)
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if F == 0 {
		goto p
	}
	d = l0 + 40
q:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bA != 0 {
		goto r
	}
	G = 0
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(G)
	l = 0
c:
	m.G0 = c + 96
	return l
r:
	H = l0 - -64 + (1-F)<<2
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if az != 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 1 {
		goto t
	}
	aA = l0 + 48
u:
	b0 = *(*int64)(unsafe.Add(a, uint32(aA)))
	aB = Fn21296(m, bB, b0, 0, H)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto d
	}
	if aB != 0 {
		l = aB
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	aC = bE
v:
	I = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	p = bF<<8 | bG
	if 51 < uint32(p) {
		goto w
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if uint32(p) <= uint32(J) {
		goto g
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(E)+23)))
	aD = I + J*bH + 4
	if aw <= 0 {
		goto x
	}
	b = aD
y:
	K = 8
	f = float64(-1)
	e = 2
	aE = aw
z:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = bI + K
	q = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if 70 <= q {
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g-8)))
	a3 = bQ << 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bR == 1 {
		goto B
	}
	B = b + a3&1016
	switch q - 63 {
	case 0:
		i = f
		h = e
		goto b
	case 1:
		goto a
	case 2:
		goto C
	case 3, 4:
		goto D
	default:
	}
	co = *(*float64)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bb = 8
	bc = int32(uint32((ao^base.I32_rotr(ao, int32(16)))&-16711936)>>(uint(bb)%32)) ^ base.I32_rotr(ao, bb)
	if n == 1 {
		goto E
	}
	bu = base.F64_promote_f32(base.F32_reinterpret_i32(bc))
F:
	if base.F64_le(co, bu) == 0 {
		goto a
	}
	i = f
	h = e
b:
	be = aE - 1
	if be != 0 {
		K = K + 24
		f = i
		e = h
		aE = be
		goto z
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	k = b
	ap = bU
	av = i
	bf = h
G:
	bg = 1
	bh = ap + bg
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bh)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bi = (bV - bg) & 255
	if bi != 0 {
		goto H
	}
	ci = *(*int64)(unsafe.Add(a, uint32(d)+8))
	C = ap
	at = ci
h:
	if uint32(p) <= uint32(bh&255) {
		goto I
	}
J:
	bv = float64(0)
	if base.F64_lt(av, bv) != 0 {
		goto K
	}
	bw = av
L:
	D = Fn21295(m, l0, bw, bi)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto d
	}
	if D == 0 {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+18)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = at
	*(*uint8)(unsafe.Add(a, uint32(D)+17)) = uint8(bf)
	if uint32(C&255) < uint32(p) {
		goto e
	}
g:
	Fn21300(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto d
	}
	goto e
p:
	ax = 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bz == 0 {
		G = ax
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ay == 0 {
		G = ax
		goto f
	}
	d = ay
	goto q
s:
	aC = az
	goto v
t:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aA = bC + 8
	goto u
d:
	return 0
w:
	l = 267
	goto c
x:
	k = aD
	ap = J
	av = float64(-1)
	bf = 2
	goto G
a:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	bd = bS + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bd)
	if uint32(p) <= uint32(bd&255) {
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+23)))
	b = b + bT
	goto y
A:
	j = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if q != 71 {
		goto i
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bJ != 1 {
		goto i
	}
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = b1 + (b2<<48 | b3<<56 | b4<<40 | b5<<32 | b6<<24 | b7<<16 | b8<<8)
i:
	L = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if by == 0 {
		goto N
	}
	switch L - 4 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 4:
		goto l
	case 6:
		goto O
	}
P:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = 16
	aY = -16711936
	A = 8
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_s(int32(uint32((af^base.I32_rotr(af, aX))&aY)>>(uint(A)%32)) ^ base.I32_rotr(af, A))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = base.F64_convert_i32_s(int32(uint32((ag^base.I32_rotr(ag, aX))&aY)>>(uint(A)%32)) ^ base.I32_rotr(ag, A))
Q:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = bm
	if q == 70 {
		goto R
	}
	bn = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(j)+64)) = bn
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = bn
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = a0
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = bN - 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c + 16
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = m.T0[bO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto d
	}
	if a1 != 0 {
		l = a1
		goto c
	}
	au = *(*float64)(unsafe.Add(a, uint32(j)+64))
	if base.F64_lt(au, f) != 0 {
		goto S
	}
	bo = f
T:
	if base.F64_lt(f, float64(0)) != 0 {
		goto U
	}
	bp = bo
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if a2 < e {
		goto W
	}
	ai = e
X:
	if ai != 0 {
		i = bp
		h = ai
		goto b
	}
	goto a
N:
	switch L - 4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 4:
		goto o
	case 6:
		goto Y
	}
Z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = 16
	aO = -16711936
	v = 8
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((V^base.I32_rotr(V, aN))&aO)>>(uint(v)%32)) ^ base.I32_rotr(V, v)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((W^base.I32_rotr(W, aN))&aO)>>(uint(v)%32)) ^ base.I32_rotr(W, v)))
	goto Q
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = 16
	aM = -16711936
	u = 8
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((T^base.I32_rotr(T, aL))&aM)>>(uint(u)%32)) ^ base.I32_rotr(T, u)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((U^base.I32_rotr(U, aL))&aM)>>(uint(u)%32)) ^ base.I32_rotr(U, u)))
	goto Z
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = 16
	aK = -16711936
	t = 8
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((R^base.I32_rotr(R, aJ))&aK)>>(uint(t)%32)) ^ base.I32_rotr(R, t)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((S^base.I32_rotr(S, aJ))&aK)>>(uint(t)%32)) ^ base.I32_rotr(S, t)))
	goto m
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aH = 16
	aI = -16711936
	s = 8
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((P^base.I32_rotr(P, aH))&aI)>>(uint(s)%32)) ^ base.I32_rotr(P, s)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((Q^base.I32_rotr(Q, aH))&aI)>>(uint(s)%32)) ^ base.I32_rotr(Q, s)))
	goto n
Y:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aF = 16
	aG = -16711936
	r = 8
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((N^base.I32_rotr(N, aF))&aG)>>(uint(r)%32)) ^ base.I32_rotr(N, r)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((O^base.I32_rotr(O, aF))&aG)>>(uint(r)%32)) ^ base.I32_rotr(O, r)))
	goto o
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = 16
	aW = -16711936
	z = 8
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_s(int32(uint32((ad^base.I32_rotr(ad, aV))&aW)>>(uint(z)%32)) ^ base.I32_rotr(ad, z))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_s(int32(uint32((ae^base.I32_rotr(ae, aV))&aW)>>(uint(z)%32)) ^ base.I32_rotr(ae, z))
	goto P
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aT = 16
	aU = -16711936
	y = 8
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_s(int32(uint32((ab^base.I32_rotr(ab, aT))&aU)>>(uint(y)%32)) ^ base.I32_rotr(ab, y))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_s(int32(uint32((ac^base.I32_rotr(ac, aT))&aU)>>(uint(y)%32)) ^ base.I32_rotr(ac, y))
	goto j
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = 16
	aS = -16711936
	x = 8
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_s(int32(uint32((Z^base.I32_rotr(Z, aR))&aS)>>(uint(x)%32)) ^ base.I32_rotr(Z, x))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_s(int32(uint32((aa^base.I32_rotr(aa, aR))&aS)>>(uint(x)%32)) ^ base.I32_rotr(aa, x))
	goto k
O:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = 16
	aQ = -16711936
	w = 8
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_s(int32(uint32((X^base.I32_rotr(X, aP))&aQ)>>(uint(w)%32)) ^ base.I32_rotr(X, w))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_s(int32(uint32((Y^base.I32_rotr(Y, aP))&aQ)>>(uint(w)%32)) ^ base.I32_rotr(Y, w))
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = m.T0[bK].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, L, c+16, c+12)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto d
	}
	if aZ != 0 {
		l = aZ
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM != 0 {
		goto aa
	}
	ah = 0
ab:
	if ah != 0 {
		i = float64(0)
		h = ah
		goto b
	}
	goto a
aa:
	ah = e
	goto ab
S:
	bo = au
	goto T
U:
	bp = au
	goto V
W:
	ai = a2
	goto X
ac:
	cp = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_le(o, cp) != 0 {
		i = f
		h = e
		goto b
	}
	goto a
B:
	aj = 8
	ak = *(*int32)(unsafe.Add(a, uint32(b+a3+aj)))
	a4 = int32(uint32((ak^base.I32_rotr(ak, int32(16)))&-16711936)>>(uint(aj)%32)) ^ base.I32_rotr(ak, aj)
	if n == 1 {
		goto ad
	}
	o = base.F64_promote_f32(base.F32_reinterpret_i32(a4))
ae:
	switch q - 63 {
	case 0:
		i = f
		h = e
		goto b
	case 1:
		goto a
	default:
	case 3:
		goto ac
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	}
	cm = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_eq(o, cm) != 0 {
		i = f
		h = e
		goto b
	}
	goto a
ad:
	o = base.F64_convert_i32_s(a4)
	goto ae
ah:
	cl = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_gt(o, cl) != 0 {
		i = f
		h = e
		goto b
	}
	goto a
ag:
	ck = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_ge(o, ck) != 0 {
		i = f
		h = e
		goto b
	}
	goto a
af:
	cj = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(o, cj) != 0 {
		i = f
		h = e
		goto b
	}
	goto a
D:
	cn = *(*float64)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a9 = 8
	ba = int32(uint32((an^base.I32_rotr(an, int32(16)))&-16711936)>>(uint(a9)%32)) ^ base.I32_rotr(an, a9)
	if n == 1 {
		goto ai
	}
	bt = base.F64_promote_f32(base.F32_reinterpret_i32(ba))
aj:
	if base.F64_ge(cn, bt) != 0 {
		i = f
		h = e
		goto b
	}
	goto a
C:
	bq = *(*float64)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a5 = 8
	a6 = int32(uint32((al^base.I32_rotr(al, int32(16)))&-16711936)>>(uint(a5)%32)) ^ base.I32_rotr(al, a5)
	if n == 1 {
		goto ak
	}
	br = base.F64_promote_f32(base.F32_reinterpret_i32(a6))
al:
	if base.F64_ge(bq, br) == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a7 = 8
	a8 = int32(uint32((am^base.I32_rotr(am, int32(16)))&-16711936)>>(uint(a7)%32)) ^ base.I32_rotr(am, a7)
	if n == 1 {
		goto am
	}
	bs = base.F64_promote_f32(base.F32_reinterpret_i32(a8))
an:
	if base.F64_le(bq, bs) != 0 {
		i = f
		h = e
		goto b
	}
	goto a
ak:
	br = base.F64_convert_i32_s(a6)
	goto al
am:
	bs = base.F64_convert_i32_s(a8)
	goto an
ai:
	bt = base.F64_convert_i32_s(ba)
	goto aj
E:
	bu = base.F64_convert_i32_s(bc)
	goto F
H:
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	as = b9 + (ca<<48 | cb<<56 | cc<<40 | cd<<32 | ce<<24 | cf<<16 | cg<<8)
	aq = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bj <= aq {
		C = aq
		at = as
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = bW + 8
	bk = bj
ao:
	ch = *(*int64)(unsafe.Add(a, uint32(ar)))
	if as == ch {
		l = 267
		goto c
	}
	bl = bk - 1
	if bl != 0 {
		ar = ar + 24
		bk = bl
		goto ao
	}
	C = aq
	at = as
	goto h
I:
	Fn21300(m, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto d
	}
	goto J
K:
	bw = bv
	goto L
M:
	l = 7
	goto c
}
func Fn21438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, aC, d, aD, aE, b, H, t, I, J, aF, aG, K, aH, aI, aJ int32
	var aK, c, L, aL, u, aM, aN, N, aO, aP, O, v, k, aQ, aR, P int32
	var aS, aT, Q, w, l, aU, aV, R, aW, aX, S, x, T, aY, aZ, a0 int32
	var y, U, a1, a2, a3, a4, V, o, W, a5, a6, a7, a8, X, p, Y int32
	var a9, ba, bb, bc, f, bd, be, bf, bg, bh, Z, bi, z, bj, aa, bk int32
	var bl, ab, ac, ad, ae, af, bm, ag, bn, bo, bp, bq, br, bs, bt, q int32
	var bu, bv, bw, bx, by, bz, ah, bA, bB, ai, aj, bC, A, bD, bE, ak int32
	var bF, bG, bH, al, am, bI, an, bJ, ao, bK, bL, B, C, e, bM, bN int32
	var bO, bP, ap, bQ, bR, bS, bT, bU, bV, aq, bW, bX, bY, bZ, ar, b0 int32
	var b1, b2, b3, b4, b5, D, b6, b7, b8, b9, ca, cb, cc, as, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, E, co, cp, at, cq, cr, cs int32
	var au, av, ct, aw, cu, ax, cv, cw, F, n, cx, cy, cz, cA, ay, cB int32
	var cC, cD, cE, cF, h, az, g, i, cG, aA, cH, cI, cJ, cK, cL, j int32
	var cM, cN, cO, cP, cQ, G, r, aB, cR, cS int64
	_ = b9
	s = 0
	aC = m.G0
	d = aC - 112
	m.G0 = d
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aD&1 != 0 {
		goto C
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(H)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if t&1 == H {
		goto D
	}
	J = t
E:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aF {
	case 0:
		goto F
	case 1:
		goto q
	case 2:
		aj = J
		goto r
	case 3:
		goto G
	case 4:
		goto H
	default:
		g = s
	}
d:
	if l1 == 0 {
		j = g
		goto e
	}
	i = g
I:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cG&8 == 0 {
		j = i
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aA != 0 {
		goto J
	}
s:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if cJ <= 0 {
		j = i
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	Fn21519(m, l1, l0, 8952358, d)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	j = i
e:
	m.G0 = d + 112
	return j
C:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aE)
	j = s
	goto e
D:
	I = t | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(I)
	J = I
	goto E
r:
	if aj&4 == 0 {
		goto K
	}
L:
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if A == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bD != 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	ak = Fn21372(m, A, l1, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	if ak != 0 {
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bH != 1 {
		goto f
	}
	al = b + 32
	am = 2
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bI != 0 {
		B = am
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if an == 0 {
		B = am
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	bL = bK | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(bL)
	Fn21516(m, l1)
	a = m.M
	B = ao
t:
	g = B
	goto d
k:
	Fn21439(m, l0, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = l1 + 1056
	Fn22200(m, q)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	bw = Fn21436(m, l0, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(bz) <= 1 {
		goto M
	}
N:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	Fn21722(m, l1, 10, cO, q)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	ai = bB
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	aj = ai
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bm&8 == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ag != 0 {
		goto P
	}
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if bp <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ae
	Fn21519(m, l1, l0, 8567024, d+96)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
l:
	if af == 0 {
		goto k
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2065)))
	bs = br & 253
	*(*uint8)(unsafe.Add(a, uint32(l1)+2065)) = uint8(bs)
	goto k
v:
	ad = ab
	ae = ac
	af = 0
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 32
	bj = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bj)
	aa = 9187180
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	bl = bk & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bl)
	ab = z
	ac = aa
	goto v
G:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	Z = 1
	bi = bh | Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(Z)
	g = s
	goto d
H:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	bf = be & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(bf)
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bg)
	g = bd
	goto d
q:
	if l1 == 0 {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aG&8 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if K != 0 {
		goto R
	}
S:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if aJ <= 0 {
		goto g
	}
	Fn21519(m, l1, l0, 8475201, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2067)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2066)))
	if L&aL == 0 {
		goto w
	}
	u = 8670361
	switch L - 1 {
	case 0:
		y = u
		goto n
	case 1:
		x = u
		goto o
	default:
	case 3:
		goto T
	}
w:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2065)))
	if v&4 == 0 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+113)))
	if aQ&2 != 0 {
		goto U
	}
	P = 4
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = P
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+113)))
	aT = aS | 2
	*(*uint8)(unsafe.Add(a, uint32(k)+113)) = uint8(aT)
	Q = P
V:
	if Q != 0 {
		goto x
	}
	z = 8526700
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto q
R:
	aH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aH <= 0 {
		goto g
	}
	goto S
a:
	return 0
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	V = a4 & 134217728
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o != 0 {
		goto X
	}
	p = 2
	if V == 0 {
		f = p
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if Y != 0 {
		goto Y
	}
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bb <= 0 {
		f = p
		goto c
	}
	Fn21519(m, l1, l0, 8670741, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	f = p
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	i = f
	goto I
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	U = 9201932
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	a3 = a2 & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(a3)
	ad = y
	ae = U
	af = 1
	goto u
aa:
	if w&1 == 0 {
		goto W
	}
	y = 8526683
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	T = 9190860
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	a0 = aZ & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(a0)
	ab = x
	ac = T
	goto v
T:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+113)))
	if aM&2 != 0 {
		goto ab
	}
	N = 4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+113)))
	aP = aO | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+113)) = uint8(aP)
	O = N
ac:
	if O != 0 {
		goto w
	}
	z = u
	goto m
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = aN
	goto ac
x:
	if v&2 != 0 {
		goto ad
	}
	if v&1 != 0 {
		goto ae
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2066)))
	if w&4 == 0 {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+113)))
	if aU&2 != 0 {
		goto af
	}
	R = 4
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = R
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+113)))
	aX = aW | 2
	*(*uint8)(unsafe.Add(a, uint32(l)+113)) = uint8(aX)
	S = R
ag:
	if S != 0 {
		goto y
	}
	z = 8526683
	goto m
U:
	aR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Q = aR
	goto V
ad:
	x = 8526700
	goto o
ae:
	y = 8526700
	goto n
y:
	if w&2 == 0 {
		goto aa
	}
	x = 8526683
	goto o
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	S = aV
	goto ag
X:
	if V == 0 {
		f = o
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if W != 0 {
		goto ah
	}
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if a7 <= 0 {
		f = o
		goto c
	}
	Fn21519(m, l1, l0, 9188767, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if X == 0 {
		goto k
	}
	f = X
	goto c
ah:
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a5 <= 0 {
		f = o
		goto c
	}
	goto ai
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if a9 <= 0 {
		f = p
		goto c
	}
	goto Z
P:
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bn <= 0 {
		goto l
	}
	goto Q
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if ah&4 != 0 {
		ai = ah
		goto O
	}
	goto N
K:
	Fn21439(m, l0, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto L
f:
	C = l1 + 1056
	Fn22200(m, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if uint32(bM) < 2 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if bN != 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bO != 0 {
		goto aj
	}
	aq = e + 8
	cP = *(*int64)(unsafe.Add(a, uint32(C)))
	cQ = *(*int64)(unsafe.Add(a, uint32(aq)))
	G = cP - cQ
	if 9223372036854774 < G {
		goto ak
	}
	if G < -9223372036854774 {
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bY = base.I32_div_s(bW-bX, int32(1000))
	r = base.I64_extend_i32_s(bY) + G*1000
z:
	aB = *(*int64)(unsafe.Add(a, uint32(e)+104))
	if aB <= r {
		goto am
	}
	cR = *(*int64)(unsafe.Add(a, uint32(e)+96))
	if r < cR {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if D == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if 0 <= b6 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+52))
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, D, l1, 2, e+44, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
A:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if 0 <= cb {
		goto h
	}
	if l1 == 0 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cc&8 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if as != 0 {
		goto an
	}
ao:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if cf <= 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cS = *(*int64)(unsafe.Add(a, uint32(e)+96))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = ch
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cS
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cg
	Fn21519(m, l1, l0, 8567142, d+16)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
b:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	cl = Fn21436(m, l0, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if co != 0 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	at = Fn21372(m, E, l1, l2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	if at != 0 {
		goto i
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cs != 1 {
		goto i
	}
	au = b + 60
	av = 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ct != 0 {
		F = av
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if aw == 0 {
		F = av
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(cu))) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	cw = cv | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(cw)
	Fn21516(m, l1)
	a = m.M
	F = ax
B:
	g = F
	goto d
aj:
	if l1 == 0 {
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bP&8 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ap != 0 {
		goto ap
	}
aq:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if bS <= 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bU
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bT
	Fn21519(m, l1, l0, 8567233, d+80)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bQ <= 0 {
		goto b
	}
	goto aq
ak:
	r = 9223372036854775807
	goto z
al:
	r = int64(-9223372036854775807 - 1)
	goto z
am:
	if l1 == 0 {
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bZ&8 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ar != 0 {
		goto ar
	}
as:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if b2 <= 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = b4
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b3
	Fn21519(m, l1, l0, 8567193, d+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
ar:
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if b0 <= 0 {
		goto b
	}
	goto as
an:
	cd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if cd <= 0 {
		goto b
	}
	goto ao
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n == 0 {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cx == 0 {
		goto at
	}
au:
	if l1 == 0 {
		h = n
		goto j
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cA&8 == 0 {
		h = n
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ay != 0 {
		goto av
	}
aw:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if cD <= 0 {
		h = n
		goto j
	}
	Fn21519(m, l1, l0, 8924481, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = cF
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	g = h
	goto d
p:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	g = az
	goto d
at:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if cy&4 == 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint32(cz) {
		goto p
	}
	goto au
av:
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if cB <= 0 {
		h = n
		goto j
	}
	goto aw
J:
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if cH <= 0 {
		j = i
		goto e
	}
	goto s
	goto s
}
func Fn21791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aK, b, aL, c, aM, e, aN, H, I, aO, aP, J, aQ, aR, K, aS int32
	var aT, aU, aV, d, j, aW, h, q, aX, w, aY, aZ, a0, a1, L, a2 int32
	var N, a3, a4, a5, O, a6, a7, a8, a9, ba, bb, bc, k, bd, be, P int32
	var bf, bg, bh, Q, bi, x, bj, bk, R, bl, bm, bn, bo, S, bp, bq int32
	var y, br, bs, bt, T, bu, bv, bw, i, bx, U, by, t, bz, bA, bB int32
	var bC, bD, bE, bF, bG, l, bH, z, bI, bJ, bK, bL, bM, V, bN, bO int32
	var bP, bQ, A, W, X, o, r, B, bR, Y, Z, aa, ab, bS, bT, bU int32
	var bV, bW, ac, C, u, bX, bY, bZ, b0, ad, b1, b2, b3, b4, b5, b6 int32
	var b7, ae, b8, b9, ca, af, cb, cc, cd, D, ag, ah, p, s, E, ce int32
	var ai, aj, ak, al, cf, cg, ch, ci, am, F, v, cj, ck, cl, cm, cn int32
	var co, an, ao, ap, cp, cq, aq, ar, as, cr, cs, at, f, ct, cu, au int32
	var cv, cw, cx, cy, cz, cA, av, cB, cC, cD, cE, cF, cG, cH, cI, aw int32
	var cJ, ax, ay, cK, cL, az, aA, cM, cN, cO, G, cP, aB, aC, cQ, cR int32
	var cS, cT, aD, cU, cV, cW, cX, cY, cZ, c0, c1, aE, c2, c3, c4, c5 int32
	var c6, c7, c8, aF, c9, da, aG, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, aH, dm, dn, do, aI, dp, dq, dr, aJ, ds, dt, du, g int32
	var dv, n int64
	_ = ch
	aK = m.G0
	b = aK - 128
	m.G0 = b
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22008(m, aL, 8673860)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = Fn21540(m, l0, 8394632)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(H)
	I = 2
	if c == H {
		g = I
		goto c
	}
	if e == 0 {
		g = I
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+155)))
	aP = aO & 223
	*(*uint8)(unsafe.Add(a, uint32(c)+155)) = uint8(aP)
	J = Fn21888(m, b+120, l0, 23806436, 4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if J != 0 {
		g = J
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	K = Fn21891(m, l0, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if K != 0 {
		goto v
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2076)))
	if aV&128 != 0 {
		goto w
	}
	au = Fn21792(m, l0, c, e)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if au != 0 {
		g = au
		goto c
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = -1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+1200)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+1096)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+1296)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+1552)) = n
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	cx = cw & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+155)))
	cz = cy | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+155)) = uint8(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cA&8 == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if av != 0 {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, _consts[78]))
	if cD <= 0 {
		goto i
	}
z:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	Fn21526(m, l0, 8501842, b - -64)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
i:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if cH&1 != 0 {
		goto A
	}
B:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cI)
	aw = Fn21794(m, l0, c, e, 1, 12)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if aw != 0 {
		aI = aw
		goto o
	}
	ax = 0
	ay = Fn21783(m, l0, c, ax, ax)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(base.B2i32(cL == 0))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az+4)+192))
	if aA != 0 {
		goto C
	}
	cN = *(*int32)(unsafe.Add(a, uint32(az)+36))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+24)))
	G = int32(uint32(cO&16) >> 4)
D:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	aB = cP & 134217728
	if G != 0 {
		goto E
	}
	if aB == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aD != 0 {
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, _consts[78]))
	if cW <= 0 {
		goto d
	}
G:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	Fn21526(m, l0, 8489581, b+48)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
d:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c0 != 1 {
		goto f
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if c1&8 == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aE != 0 {
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[78]))
	if c4 <= 0 {
		goto f
	}
I:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c6
	Fn21526(m, l0, 9202094, b+16)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
f:
	if ay != 0 {
		aI = ay
		goto o
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c8 != 1 {
		g = 0
		goto c
	}
	if G != 0 {
		goto J
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dk == 0 {
		goto K
	}
L:
	Fn21962(m, l0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
p:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+155)))
	do = dn | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+155)) = uint8(do)
	g = 0
c:
	m.G0 = b + 128
	return g
a:
	return 0
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn21889(m, l0, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = K
	goto c
w:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2080))
	j = d + 8
g:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	switch aW {
	case 0, 6, 7:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	default:
		goto g
	}
b:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+2080))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+32)))
	switch cu - 5 {
	case 0, 2:
		g = 0
		goto c
	default:
	}
	if f == 0 {
		goto x
	}
	g = f
	goto c
M:
	as = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if as == 0 {
		goto S
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.T0[as].(func(*base.Module, int32))(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at
	f = at
	goto b
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ap == 0 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if aq != 0 {
		goto U
	}
	ar = 7
V:
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ar)
	f = aq
	goto b
q:
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ao)
	goto g
R:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+900))
	if cd != 0 {
		goto W
	}
X:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn21636(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if co != 0 {
		goto Y
	}
	an = 4
Z:
	ao = an
	goto q
P:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bF
	z = Fn21687(m, 8559703, b+112)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if z == 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[bK].(func(*base.Module, int32))(m, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bM&8 == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if V != 0 {
		goto ab
	}
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	Fn21517(m, l0, 9280718, b+96)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+896))
	if bQ == 0 {
		goto ad
	}
	A = b + 120
	W = 0
	X = 16384
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(W)
	if l0 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		goto j
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o)+84)))
	if r == 0 {
		goto ae
	}
	B = r << 1
af:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(B+(o+84)))))
	if X == bR {
		goto j
	}
	Y = B - 2
	if Y != 0 {
		B = Y
		goto af
	}
	if 14 < uint32(r) {
		goto j
	}
	Z = r
ag:
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(o+Z<<(uint(aa)%32))+86)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	ab = r + aa
	*(*uint16)(unsafe.Add(a, uint32(o)+84)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(ab)
j:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+896))
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, l, bS, bT)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ac = b + 120
	C = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+4)))
	if C == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(ac)))
	if u == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if bX != 764702 {
		goto k
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(u)+84)))
	if uint32(bY) < uint32(C) {
		goto k
	}
	bZ = C - 1
	*(*uint16)(unsafe.Add(a, uint32(u)+84)) = uint16(bZ)
k:
	switch bV - 1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b5 != 0 {
		goto aj
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+64)))
	if b7&64 != 0 {
		goto ak
	}
al:
	ae = Fn21792(m, l0, c, e)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if ae != 0 {
		f = ae
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn21636(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	af = 0
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cb != 0 {
		f = af
		goto b
	}
	cc = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(cc)
	f = af
	goto b
O:
	by = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(by)
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = bA
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if bC != 0 {
		ao = 4
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bD != 0 {
		goto g
	}
	bE = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(bE)
	f = 78
	goto b
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2080))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = Fn28022(m, q)
	a = m.M
	w = Fn28010(m, q, 47, aX+1)
	a = m.M
	if w != 0 {
		goto am
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a4 != 0 {
		goto an
	}
	a8 = 4
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(a8)
	a9 = Fn21792(m, l0, c, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	i = a9
e:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if bx == 4 {
		f = i
		goto b
	}
	if i != 0 {
		goto ao
	}
	U = 2
ap:
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(U)
	f = i
	goto b
s:
	bc = *(*int32)(unsafe.Add(a, _consts[81]))
	k = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, 1, 12)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if k == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, _consts[81]))
	P = m.T0[be].(func(*base.Module, int32, int32) int32)(m, 1, 52)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P == 0 {
		y = 27
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 14730
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	if bg == 2 {
		goto ar
	}
as:
	Q = Fn21792(m, l0, c, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if Q != 0 {
		y = Q
		goto n
	}
	x = 0
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, _consts[82]))
	R = m.T0[bk].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R == 0 {
		y = 27
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 14731
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = l0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bo&8 == 0 {
		i = x
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if S != 0 {
		goto at
	}
au:
	Fn21517(m, l0, 8904296, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	i = x
	goto e
av:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bb)
	goto s
am:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if aY == 0 {
		goto aw
	}
	L = w + 1
	a2 = *(*int32)(unsafe.Add(a, _consts[82]))
	N = m.T0[a2].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	if N != 0 {
		goto av
	}
	i = 27
	goto e
aw:
	aZ = 4
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(aZ)
	a0 = Fn21792(m, l0, c, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	i = a0
	goto e
an:
	a5 = *(*int32)(unsafe.Add(a, _consts[82]))
	O = m.T0[a5].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	if O != 0 {
		a7 = 0
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a7)
		goto s
	}
	i = 27
	goto e
t:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[bv].(func(*base.Module, int32))(m, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	i = T
	goto e
aq:
	T = 27
	goto t
n:
	Fn21694(m, k)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[bs].(func(*base.Module, int32))(m, k)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	T = y
	goto t
ar:
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1018)) = uint8(bh)
	goto as
at:
	bp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bp <= 0 {
		i = x
		goto e
	}
	goto au
ao:
	U = 6
	goto ap
aa:
	f = 27
	goto b
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if bN <= 0 {
		goto r
	}
	goto ac
ae:
	Z = W
	goto ag
ai:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if b0&8 == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ad != 0 {
		goto ax
	}
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	Fn21517(m, l0, 8602684, b+80)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
u:
	b4 = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(b4)
	goto g
ah:
	f = 88
	goto b
ax:
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if b1 <= 0 {
		goto u
	}
	goto ay
aj:
	b6 = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(b6)
	goto g
ak:
	dv = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = dv
	goto al
W:
	D = b + 120
	ag = 0
	ah = 16385
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(ag)
	if l0 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto l
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(p)+84)))
	if s == 0 {
		goto az
	}
	E = s << 1
aA:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(E+(p+84)))))
	if ah == ce {
		goto l
	}
	ai = E - 2
	if ai != 0 {
		E = ai
		goto aA
	}
	if 14 < uint32(s) {
		goto l
	}
	aj = s
aB:
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(p+aj<<(uint(ak)%32))+86)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	al = s + ak
	*(*uint16)(unsafe.Add(a, uint32(p)+84)) = uint16(al)
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(al)
l:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+900))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, cf)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	am = b + 120
	F = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	if F == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(am)))
	if v == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if cj != 764702 {
		goto m
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(v)+84)))
	if uint32(ck) < uint32(F) {
		goto m
	}
	cl = F - 1
	*(*uint16)(unsafe.Add(a, uint32(v)+84)) = uint16(cl)
m:
	goto X
az:
	aj = ag
	goto aB
Y:
	an = 3
	goto Z
T:
	cp = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(cp)
	f = 0
	goto b
U:
	ar = 6
	goto V
S:
	f = 0
	goto b
y:
	cB = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if cB <= 0 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, _consts[78]))
	if 0 < cC {
		goto z
	}
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto B
o:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dq = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[dq].(func(*base.Module, int32))(m, dp)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aJ
	ds = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dt = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[dt].(func(*base.Module, int32))(m, ds)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	g = aI
	goto c
C:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+17)))
	G = cM & 1
	goto D
E:
	if aB == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aC != 0 {
		goto aC
	}
aD:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cS
	Fn21517(m, l0, 8933221, b+32)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto d
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if cQ <= 0 {
		goto d
	}
	goto aD
F:
	cU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if cU <= 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, _consts[78]))
	if 0 < cV {
		goto G
	}
	goto d
H:
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if c2 <= 0 {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[78]))
	if 0 < c3 {
		goto I
	}
	goto f
K:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(aH)+440))
	*(*int32)(unsafe.Add(a, uint32(aH)+440)) = dm | 64
	goto p
J:
	aF = Fn21795(m, l0, b+120)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if aF != 0 {
		goto aE
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dj != 0 {
		goto L
	}
	goto p
aE:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if da&8 == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aG != 0 {
		goto aF
	}
	dd = *(*int32)(unsafe.Add(a, _consts[78]))
	if dd <= 0 {
		goto h
	}
aG:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	df = *(*int32)(unsafe.Add(a, uint32(de<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	Fn21526(m, l0, 8655126, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
h:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn21362(m, l0, dh, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	g = aF
	goto c
aF:
	db = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if db <= 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, _consts[78]))
	if 0 < dc {
		goto aG
	}
	goto h
	goto h
}
func Fn22176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, bc, d, ad, aG, C, aH, ae, D, p, q, y, aI, aJ, E, aK int32
	var af, ag, ah, ai, F, aj, aL, bd, G, be, aM, c, ak, j, e, aN int32
	var aO, g, f, bf, al, H, aP, bg, am, I, aQ, bh, an, J, aR, bi int32
	var aS, ao, ap, aT, K, z, bj, aq, L, bk, ar, N, bl, as, O, bm int32
	var aU, at, aV, P, Q, r, s, t, bn, aW, aX, h, i, k, A, bo int32
	var au, aY, av, aZ, u, v, R, S, T, a0, U, a1, V, aw, ax, W int32
	var ay, az, a2, bp, l, X, w, B, bq, n, x, aA, a3, aB, Y, Z int32
	var aa, a4, a5, br, ab, a6, bs, a7, bt, a8, bu, aC, aD, aE, a9, ac int32
	var bv, bw, aF, ba, b int32
	var bb, bx, by int64
	o = 0
	bc = m.G0
	d = bc - 16
	m.G0 = d
	switch l0 - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		b = -1
	}
a:
	m.G0 = d + 16
	return b
r:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(d))) = bb
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 0 {
		b = G
		goto a
	}
	if G == 58 {
		goto s
	}
	aM = l1
t:
	c = aM
	ak = G
	j = o
	e = o
u:
	aN = 255
	aO = ak & aN
	g = j + d
	if uint32((ak-48)&aN) < 10 {
		goto k
	}
	f = 0
	switch aO - 46 {
	case 0:
		h = f
		i = c
		k = e
		goto b
	default:
		b = f
		goto a
	case 12:
		goto v
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto k
	}
q:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aG == ad {
		b = ad
		goto a
	}
	C = aG
	aH = o
	ae = l1 + 1
	D = o
	p = d
	q = o
w:
	if uint32((C-48)&255) <= 9 {
		goto x
	}
	af = 0
	if C&255 != 46 {
		b = af
		goto a
	}
	if D == 0 {
		b = af
		goto a
	}
	if q == 4 {
		b = af
		goto a
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(ag)
	ah = ag
	ai = p + 1
	F = q
	aj = ag
l:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aL != 0 {
		C = aL
		aH = ah
		ae = ae + 1
		D = aj
		p = ai
		q = F
		goto w
	}
	if F < 4 {
		b = 0
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bd
	b = 1
	goto a
x:
	y = 0
	aI = aH & 255
	if base.B2i32(aI == y)&base.B2i32(D != y) != 0 {
		b = y
		goto a
	}
	aJ = 255
	E = aI*10 + C&aJ - 48
	if uint32(aJ) < uint32(E) {
		b = y
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(E)
	if D != 0 {
		ah = E
		ai = p
		F = q
		aj = 1
		goto l
	}
	if 3 < q {
		b = y
		goto a
	}
	aK = 1
	ah = E
	ai = p
	F = q + aK
	aj = aK
	goto l
g:
	bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = by
	b = 1
	goto a
d:
	b = 0
	goto a
s:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if be != 58 {
		goto d
	}
	aM = l1 + 1
	goto t
h:
	if x != 0 {
		goto y
	}
	if n == 16 {
		goto g
	}
	goto d
z:
	n = j
	x = j + d
	goto h
e:
	if 14 < uint32(j) {
		goto d
	}
	bq = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(w)
	n = j + 2
	x = B
	goto h
i:
	w = X
	B = g
	goto e
b:
	if 12 < uint32(j) {
		b = h
		goto a
	}
	A = 0
	bo = m.G0
	au = bo - 16
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(A)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aY == A {
		l = A
		goto c
	}
	av = i + 1
	aZ = A
	u = A
	v = au + 12
	R = o
	S = aY
A:
	if uint32((S-48)&255) <= 9 {
		goto B
	}
	V = 0
	if R == V {
		l = V
		goto c
	}
	if S != 46 {
		l = V
		goto c
	}
	if u == 4 {
		l = V
		goto c
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(aw)
	ax = aw
	W = u
	ay = v + 1
	az = aw
m:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if a2 != 0 {
		av = av + 1
		aZ = ax
		u = W
		v = ay
		R = az
		S = a2
		goto A
	}
	if W < 4 {
		l = 0
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	l = 1
c:
	if l == 0 {
		b = h
		goto a
	}
	n = j + 4
	x = k
	goto h
C:
	if aV != 46 {
		b = f
		goto a
	}
	h = f
	i = z
	k = g
	goto b
f:
	if 14 < uint32(j) {
		goto d
	}
	bn = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(r)
	aW = j + 2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX != 0 {
		c = s
		ak = aX
		j = aW
		e = t
		goto u
	}
	n = aW
	x = t
	goto h
v:
	if e != 0 {
		b = f
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if K == 0 {
		goto z
	}
	z = c + 1
	if uint32((K-48)&255) < 10 {
		goto n
	}
	switch K&255 - 46 {
	case 0:
		h = f
		i = z
		k = g
		goto b
	default:
		b = f
		goto a
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto n
	}
k:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[83]))))
	al = bf & 15
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if H == 0 {
		w = al
		B = e
		goto e
	}
	if uint32((H-48)&255) < 10 {
		goto D
	}
	aP = 0
	switch H&255 - 46 {
	case 0:
		h = aP
		i = c
		k = e
		goto b
	default:
		b = aP
		goto a
	case 12:
		r = al
		s = c + 2
		t = e
		goto f
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
D:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[83]))))
	am = bg&15 | al<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if I == 0 {
		w = am
		B = e
		goto e
	}
	if uint32((I-48)&255) < 10 {
		goto E
	}
	aQ = 0
	switch I&255 - 46 {
	case 0:
		h = aQ
		i = c
		k = e
		goto b
	default:
		b = aQ
		goto a
	case 12:
		r = am
		s = c + 3
		t = e
		goto f
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
E:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[83]))))
	an = bh&15 | am<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if J == 0 {
		w = an
		B = e
		goto e
	}
	if uint32((J-48)&255) < 10 {
		goto F
	}
	aR = 0
	switch J&255 - 46 {
	case 0:
		h = aR
		i = c
		k = e
		goto b
	default:
		b = aR
		goto a
	case 12:
		r = an
		s = c + 4
		t = e
		goto f
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
F:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[83]))))
	aS = bi&15 | an<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao == 0 {
		w = aS
		B = e
		goto e
	}
	ap = 0
	if uint32((ao-48)&255) < 10 {
		b = ap
		goto a
	}
	aT = ao & 255
	if aT == 58 {
		goto G
	}
	if aT == 46 {
		h = ap
		i = c
		k = e
		goto b
	}
	b = ap
	goto a
G:
	r = aS
	s = c + 5
	t = e
	goto f
n:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[83]))))
	aq = bj & 15
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if L == 0 {
		X = aq
		goto i
	}
	if uint32((L-48)&255) < 10 {
		goto o
	}
	switch L&255 - 46 {
	case 0:
		h = f
		i = z
		k = g
		goto b
	default:
		b = f
		goto a
	case 12:
		goto H
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto o
	}
j:
	r = P
	s = Q
	t = g
	goto f
H:
	P = aq
	Q = c + 3
	goto j
o:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[83]))))
	ar = bk&15 | aq<<4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if N == 0 {
		X = ar
		goto i
	}
	if uint32((N-48)&255) < 10 {
		goto I
	}
	switch N&255 - 46 {
	case 0:
		h = f
		i = z
		k = g
		goto b
	default:
		b = f
		goto a
	case 12:
		goto J
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
I:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[83]))))
	as = bl&15 | ar<<4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O == 0 {
		X = as
		goto i
	}
	if uint32((O-48)&255) < 10 {
		goto p
	}
	switch O&255 - 46 {
	case 0:
		h = f
		i = z
		k = g
		goto b
	default:
		b = f
		goto a
	case 12:
		goto K
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto p
	}
J:
	P = ar
	Q = c + 4
	goto j
p:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[83]))))
	aU = bm&15 | as<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if at == 0 {
		X = aU
		goto i
	}
	if uint32((at-48)&255) < 10 {
		b = f
		goto a
	}
	aV = at & 255
	if aV != 58 {
		goto C
	}
	P = aU
	Q = c + 6
	goto j
K:
	P = as
	Q = c + 5
	goto j
B:
	T = 0
	a0 = aZ & 255
	if R&base.B2i32(a0 == T) != 0 {
		l = T
		goto c
	}
	U = S + a0*10 - 48
	if 255 < uint32(U) {
		l = T
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(U)
	if R != 0 {
		ax = U
		W = u
		ay = v
		az = 1
		goto m
	}
	if 3 < u {
		l = T
		goto c
	}
	a1 = 1
	ax = U
	W = u + a1
	ay = v
	az = a1
	goto m
y:
	if n == 16 {
		goto d
	}
	aA = n + d - x
	if aA <= 0 {
		goto g
	}
	a3 = aA & 3
	aB = n + d
	if uint32(x-aB) <= 4294967292 {
		goto L
	}
	aD = 1
M:
	aE = d - aD + 16
	a9 = a3
	ac = aB - aD
N:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bv)
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bw)
	aF = 1
	ba = a9 - aF
	if ba != 0 {
		aE = aE - aF
		a9 = ba
		ac = ac - aF
		goto N
	}
	goto g
L:
	Y = -1
O:
	Z = Y + d
	aa = Y + (aB - 4)
	a4 = 4
	a5 = aa + a4
	br = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(Z+16))) = uint8(br)
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(ab)
	a6 = aa + 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(Z+15))) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(ab)
	a7 = aa + 2
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(Z+14))) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(ab)
	a8 = aa + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(Z+13))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(ab)
	aC = Y - a4
	if aA&2147483644+aC != -1 {
		Y = aC
		goto O
	}
	if a3 == 0 {
		goto g
	}
	aD = 0 - aC
	goto M
}
func Fn23610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, eH, J, eI, K, aS, L, t, eJ, eK, b, d, e, eL, N, c int32
	var eM, f, ak, O, P, bX, Q, eN, aT, eO, bY, bZ, b0, i, R, b1 int32
	var u, eP, eQ, al, b2, eR, b3, aU, aV, eS, b4, b5, v, eT, b6, aW int32
	var aX, eU, b7, b8, aY, S, w, eV, aZ, a0, b9, eW, eX, eY, ca, x int32
	var eZ, a1, y, e0, e1, e2, e3, e4, cb, e5, e6, e7, e8, z, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, a2, fi, fj, fk, fl, fm, am, cc, fn int32
	var cd, a3, a4, fo, ce, cf, fp, fq, cg, fr, ch, ci, a5, a6, fs, ft int32
	var fu, cj, ck, an, a7, cl, cm, ao, fv, ap, T, a8, fw, fx, g, U int32
	var a9, ba, fy, aq, cn, co, ar, cp, cq, as, cr, cs, ct, bb, cu, bc int32
	var fz, p, cv, V, cw, fA, cx, bd, be, cy, cz, fB, bf, bg, cA, cB int32
	var fC, bh, fD, fE, cC, cD, cE, cF, A, cG, at, cH, au, av, aw, cI int32
	var j, ax, W, B, bi, ay, cJ, cK, cL, cM, cN, s, C, bj, az, aA int32
	var fF, X, aB, fG, cO, fH, cP, Y, aC, cQ, bk, cR, cS, fI, aD, cT int32
	var cU, cV, bl, bm, bn, fJ, aE, cW, cX, fK, o, k, cY, fL, cZ, c0 int32
	var bo, fM, c1, bp, c2, Z, aa, fN, ab, c3, bq, br, ac, bs, c4, fO int32
	var fP, D, c5, fQ, c6, c7, fR, aF, bt, c8, c9, bu, da, aG, db, bv int32
	var aH, ad, ae, dc, fS, fT, dd, de, df, E, dg, fU, dh, di, fV, aI int32
	var bw, dj, af, dk, dl, aJ, fW, bx, by, dm, dn, bz, do, dp, dq, fX int32
	var h, aK, F, bA, dr, bB, bC, ds, fY, bD, dt, du, dv, dw, dx, dy int32
	var l, n, dz, fZ, dA, f0, dB, f1, dC, f2, dD, f3, dE, f4, dF, f5 int32
	var dG, f6, aL, dH, f7, f8, f9, ga, dI, aM, aN, dJ, dK, dL, bE, dM int32
	var gb, bF, dN, gc, gd, G, dO, dP, ge, dQ, dR, gf, dS, dT, gg, dU int32
	var dV, gh, dW, aO, dX, dY, dZ, d0, d1, d2, bG, d3, gi, d4, bH, d5 int32
	var d6, d7, d8, ag, bI, d9, ah, ai, bJ, ea, eb, ec, H, ed, ee, ef int32
	var bK, eg, bL, bM, gj, eh, ei, ej, ek, el, em, aP, q, r, en, gk int32
	var eo, gl, ep, gm, eq, gn, er, gp, es, gq, et, gr, aQ, gs, eu, ev int32
	var gt, bN, gu, ew, bO, gv, aR, ex, ey, ez, gw, eA, gx, gy, bP, bQ int32
	var bR, eB, eC, bS, gz, bT, eD, eE, gA, gB, gC, gD, gE, eF, gF, gG int32
	var gH, I, gI, bU, gJ, eG, gK, gL, gM, gN, gO, bV, gP, gQ, gR, gS int32
	var gT, bW int64
	_, _ = fG, fN
	aj = 0
	eH = m.G0
	J = eH - 96
	m.G0 = J
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eI == aj {
		goto o
	}
	K = J + 8
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 20
	L = J + 68
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(L))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = aS
	t = Fn23609(m, l0, K, l2)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < eK {
		goto p
	}
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = t + 60
	eL = m.G0
	N = eL - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	c = N + 12
	eM = m.G0
	f = eM - 144
	m.G0 = f
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	P = (ak ^ O) & 128
	bX = ak | O
	if bX&112 != 0 {
		goto I
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if e9 != 0 {
		goto h
	}
	if ak&112 != 0 {
		goto h
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	if fa != 1 {
		goto h
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if fb != 0 {
		goto i
	}
	if O&112 != 0 {
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)))
	if fc != 1 {
		goto i
	}
	fd = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(fd)
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fe | 8
b:
	m.G0 = f + 144
	I = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if I != 0 {
		goto J
	}
K:
	m.G0 = N + 16
	eG = *(*int32)(unsafe.Add(a, uint32(t)+80))
	if eG == 0 {
		goto q
	}
	if eG&32 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
q:
	gK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gK {
		goto p
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gL == 1 {
		goto L
	}
M:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bW
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bV)
	Fn23615(m, l0, t, l2)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
p:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if gQ == 0 {
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn25474(m, gR)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
o:
	m.G0 = J + 96
	return
a:
	return
I:
	if bX&48 != 0 {
		goto N
	}
	if O&64 != 0 {
		goto O
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(P)
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e5 - e6 + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 | 1024
	Fn23944(m, b, e, f+12, c)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
N:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q&16 != 0 {
		goto P
	}
	if d == 0 {
		i = b
		R = Q
		goto j
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aT&16 != 0 {
		goto Q
	}
	bY = Q & 32
	if bY != 0 {
		goto R
	}
	bZ = aT
S:
	if bY != 0 {
		goto T
	}
	b0 = d
U:
	i = b0
	R = bZ
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if b1 <= u {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(R)
	v = b + 9
	if u <= 49 {
		goto W
	}
	b6 = u
X:
	aW = v
	aX = i + 9
Y:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(eU)
	b7 = 1
	b8 = aW + b7
	if uint32(b8) < uint32(v+b6) {
		aW = b8
		aX = aX + b7
		goto Y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 49 < aY {
		y = aY
		goto c
	}
	S = aY
Z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[84]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w <= S {
		goto e
	}
	if S <= 0 {
		goto aa
	}
	aZ = 1
	a0 = w + v - aZ
	b9 = S - w + aZ
	if b9 != aZ {
		goto ab
	}
ac:
	if uint32(a0) < uint32(v) {
		goto ad
	}
	ca = b + 8
	x = w
ae:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(x+ca))))
	if eZ != 0 {
		y = x
		goto c
	}
	if x == 1 {
		y = x
		goto c
	}
	a1 = x - 1
	if uint32(v) <= uint32(ca+a1) {
		x = a1
		goto ae
	}
	y = a1
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	e1 = e0&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(e1)
	goto b
P:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eN | 1073741952
	i = b
	R = Q
	goto j
Q:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eO | 1073741952
	i = d
	R = aT
	goto j
R:
	bZ = Q
	goto S
T:
	b0 = b
	goto U
V:
	if b == i {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	eP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(eQ)
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if al < 2 {
		goto e
	}
	b2 = 10
	if uint32(al) <= 49 {
		goto af
	}
	b3 = al
ag:
	aU = i + b2
	aV = b + b2
ah:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(eS)
	b4 = 1
	b5 = aU + b4
	if uint32(b5) < uint32(b3+(i+9)) {
		aU = b5
		aV = aV + b4
		goto ah
	}
	goto e
af:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[84]))))
	b3 = eR
	goto ag
W:
	if u == 0 {
		S = u
		goto Z
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[84]))))
	b6 = eT
	goto X
aa:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eV)
	y = 1
	goto c
ab:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	eX = *(*int32)(unsafe.Add(a, uint32(b9<<2)+uint32(_consts[85])))
	eY = base.I32_rem_u_s(eW, eX)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(eY)
	goto ac
ad:
	y = w
	goto c
O:
	if ak&64 == 0 {
		e3 = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(e3)
		*(*int64)(unsafe.Add(a, uint32(b))) = 1
		e4 = P | 64
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(e4)
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e2 | 128
	goto b
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if fi != 0 {
		goto k
	}
	if O&112 != 0 {
		goto k
	}
	if a2 != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b == b {
		goto r
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fl)
	gT = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gT
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(fm)
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am < 2 {
		goto r
	}
	cc = b + 10
	if uint32(am) <= 49 {
		goto ai
	}
	cd = am
aj:
	a3 = cc
	a4 = cc
ak:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(fo)
	ce = 1
	cf = a3 + ce
	if uint32(cf) < uint32(cd+(b+9)) {
		a3 = cf
		a4 = a4 + ce
		goto ak
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fk - fj
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(P)
	Fn23944(m, b, e, f+12, c)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b
i:
	ff = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ff)
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	fh = P | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(c))) = fg | 2
	goto b
k:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = a2 + fq - (cg + fr)
	if 48 < z {
		goto al
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[86]))))
	if 47 <= z {
		a5 = ci
		goto s
	}
	cj = cg
	ck = ci
	an = a2
	a7 = aj
	cl = f + 96
am:
	cm = cj + z
	if an < cm {
		goto an
	}
	ao = an
ao:
	if ao <= 49 {
		goto ap
	}
	ap = ao
aq:
	T = ap + 2
	if uint32(T) < 73 {
		goto ar
	}
	a8 = Fn25472(m, ap+3)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if a8 == 0 {
		goto as
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)))
	g = a8
	U = fx
	a9 = a8
at:
	ba = g + T - 1
	if U <= 49 {
		goto au
	}
	aq = U
av:
	cn = 10
	co = aq + 9
	if cn <= co {
		goto aw
	}
	ar = co
ax:
	cp = T + ar - aq + g
	cq = aq - ar + 10
	if cq != 0 {
		goto ay
	}
az:
	as = cp - 11
aA:
	if uint32(as) < uint32(g) {
		goto t
	}
	cr = 1
	cs = as - cr
	ct = g - cr
	if uint32(cs) < uint32(ct) {
		goto aB
	}
	bb = ct
aC:
	cu = as - bb
	if cu == 0 {
		goto t
	}
	base.MemoryFill(m, bb+1, int32(0), cu)
t:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc <= 49 {
		goto aD
	}
	p = bc
aE:
	cv = p + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+cv))))
	cw = V * 10
	if 2 <= uint32(p) {
		goto aF
	}
	cx = cw
aG:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if 10 <= uint32(bd) {
		goto aH
	}
	bf = ch
aI:
	if 10 <= uint32(V) {
		goto aJ
	}
	bh = bf
aK:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(V) <= uint32(bd) {
		cD = bh
		cE = T
		goto aL
	}
	cC = 1
	cD = bh - cC
	cE = ap + cC
aL:
	cF = d + 9
	A = cE
	cG = T
	at = cD
	cH = ba
	au = ck + cl - 1
	av = aj
	aw = aj
aM:
	cI = A - p
	j = g + cI
	ax = cG
	W = 0
	B = cH
aN:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(B) <= uint32(g) {
		s = ax
		C = B
		bj = bi
		goto u
	}
	if bi != 0 {
		s = ax
		C = B
		bj = bi
		goto u
	}
	ay = B - 1
	cJ = ax
aO:
	cK = 1
	cL = ay - cK
	cM = cJ - cK
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32(ay) <= uint32(g) {
		goto aP
	}
	if cN == 0 {
		ay = cL
		cJ = cM
		goto aO
	}
aP:
	s = cM
	C = cL + 1
	bj = cN
u:
	if s < A {
		Y = s
		aC = W
		goto l
	}
	if A != s {
		cZ = base.B2i32(1 < uint32(p)) + V
		goto v
	}
	az = cv
	aA = C
aQ:
	if 9 <= az {
		goto aR
	}
	X = 0
aS:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	fG = base.B2i32(X != aB)
	if X != aB {
		goto w
	}
	if aA == g {
		goto w
	}
	cO = 1
	az = az - cO
	aA = aA - cO
	goto aQ
ai:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[84]))))
	cd = fn
	goto aj
m:
	if a7 == 0 {
		goto b
	}
	Fn25474(m, a7)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto b
aT:
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gG | 16
	goto b
s:
	a6 = Fn25472(m, a5)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if a6 == 0 {
		goto aT
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)))
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = fu
	ck = a5
	an = ft
	a7 = a6
	cl = a6
	goto am
al:
	a5 = z + 1
	goto s
as:
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gF | 16
	goto m
an:
	ao = cm - 1
	goto ao
ap:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[84]))))
	ap = fv
	goto aq
ar:
	g = f + 16
	U = an
	a9 = 0
	goto at
au:
	if U == 0 {
		as = ba
		goto aA
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[84]))))
	aq = fy
	goto av
aw:
	ar = cn
	goto ax
ay:
	base.MemoryCopy(m, cp-10, ar+b-1, cq)
	goto az
aB:
	bb = cs
	goto aC
aD:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[84]))))
	p = fz
	goto aE
aF:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(d+p)+7)))
	cx = fA + (cw | base.B2i32(p != 2))
	goto aG
aH:
	be = 23917160
	cy = ch
aU:
	cz = cy - 1
	fB = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(fB) <= uint32(bd) {
		be = be + 4
		cy = cz
		goto aU
	}
	bf = cz
	goto aI
aJ:
	bg = 23917160
	cA = bf
aV:
	cB = cA + 1
	fC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(fC) <= uint32(V) {
		bg = bg + 4
		cA = cB
		goto aV
	}
	bh = cB
	goto aK
x:
	eF = 1
	A = A - eF
	cG = Y
	at = at - eF
	cH = C
	au = bl
	av = bm
	aw = bn
	goto aM
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	fX = P & 128
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fX)
	h = f + 12
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	F = k - aK
	if F <= 0 {
		goto aX
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f9 + F
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ga | 2048
	dI = 1
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM <= dI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	if aK < 0 {
		goto f
	}
	aN = dI
aZ:
	if F == 1 {
		ag = o
		bI = aN
		d9 = 0
		goto a0
	}
	dJ = k + (aK ^ -1)
	dK = 3
	dL = dJ & dK
	if uint32(dK) <= uint32(F-2) {
		goto a1
	}
	d0 = o
	d1 = aN
a2:
	d2 = dL
	bG = d0
	d3 = d1
a3:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if gi != 0 {
		goto a4
	}
	bH = d3
a5:
	d5 = 1
	d6 = d2 - d5
	if d6 != 0 {
		d2 = d6
		bG = bG + d5
		d3 = bH
		goto a3
	}
	d7 = bH
a6:
	d8 = F - 1
	ag = o + d8
	bI = d7
	d9 = d8
a0:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ai = F - d9
	bJ = ai - 1
	if bJ == 0 {
		goto a7
	}
	ev = bJ << 2
	gt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[87])))
	bN = int32(uint32(gt*int32(uint32(ah)>>(uint(bJ)%32))) >> 17)
	gu = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[85])))
	if bN*gu != ah {
		goto a8
	}
	ew = bI
a9:
	bO = int32(uint32(bN*6554) >> 16)
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bO*-10+bN)+uint32(_consts[88]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = ew + gv
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	ex = 1 - ai
	if aR-ex <= 0 {
		goto d
	}
	ey = 1
	ez = 2
	gw = *(*int32)(unsafe.Add(a, uint32(ex<<(uint(ez)%32))+uint32(_consts[85])))
	eA = ai << (uint(ez) % 32)
	gx = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[85])))
	gy = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[87])))
	bP = ag + ey
	bQ = b + 9
	bR = aR - ey
	eB = bO
ba:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	bS = int32(uint32(int32(uint32(eC)>>(uint(ai)%32))*gy) >> 17)
	gz = (eC-bS*gx)*gw + eB
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(gz)
	if bR <= 0 {
		goto d
	}
	bT = 1
	eD = bQ + bT
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(bS)
	eE = bR - bT
	if 0 < ai+eE {
		bP = bP + bT
		bQ = eD
		bR = eE
		eB = bS
		goto ba
	}
d:
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	if gB == 0 {
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gC | 32
g:
	Fn23944(m, b, e, f+12, c)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if a9 == 0 {
		goto m
	}
	Fn25474(m, a9)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto m
z:
	goto aW
v:
	c0 = s - cI
	bo = 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(C-bo))))
	c1 = base.I32_div_u_s(fM+bj*10, cZ)
	if uint32(c1) <= uint32(bo) {
		goto bb
	}
	bp = c1
bc:
	c2 = 0 - bp
	Z = p + j
	aa = c0 + j
	fN = base.B2i32(uint32(aa) < uint32(Z))
	if uint32(aa) < uint32(Z) {
		goto bd
	}
	ab = aa
be:
	c3 = 0
	if uint32(aa) < uint32(Z) {
		goto bf
	}
	bq = Z
bg:
	if uint32(j) < uint32(bq) {
		goto bh
	}
	da = cF
	aG = j
	db = j
	bv = c3
bi:
	if uint32(aG) < uint32(ab) {
		goto bj
	}
	dj = aG
	af = bv
bk:
	if af != 0 {
		goto bl
	}
n:
	ax = s
	W = bp + W
	B = C
	goto aN
l:
	cQ = aC & 255
	if aw != 0 {
		goto A
	}
	if cQ != 0 {
		goto A
	}
	bl = au
	bm = av
	bn = 0
bm:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fJ != 0 {
		goto B
	}
	if Y != 1 {
		goto B
	}
	if at <= fD-fE {
		aE = bl
		cW = bm
		cX = bn
		goto C
	}
	goto x
bn:
	if uint32(aB) < uint32(X) {
		goto bo
	}
	if X != aB {
		cZ = cx
		goto v
	}
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fH)
	cP = 1
	Y = cP
	aC = W + cP
	goto l
aR:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(az+d))))
	X = fF
	goto aS
w:
	goto bn
bo:
	Y = A
	aC = W
	goto l
C:
	if cX == 0 {
		goto bp
	}
	o = aE + 1
	k = cW
bq:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cY
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(fL == cY)&base.B2i32(Y < 2) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(aC)
	if aw == 0 {
		goto br
	}
	aD = av + 1
bs:
	cT = 1
	cU = au - cT
	cV = aw + cT
	if z < aD {
		aE = cU
		cW = aD
		cX = cV
		goto C
	}
	bl = cU
	bm = aD
	bn = cV
	goto bm
br:
	bk = 23917156
	cR = av
bt:
	cS = cR + 1
	fI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(fI) <= uint32(cQ) {
		bk = bk + 4
		cR = cS
		goto bt
	}
	aD = cS
	goto bs
B:
	goto x
bp:
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(fK)
	o = aE
	k = 1
	goto bq
bb:
	bp = bo
	goto bc
bd:
	ab = Z
	goto be
bf:
	bq = aa
	goto bg
bh:
	br = cF
	ac = j
	bs = j
	c4 = c3
bu:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	D = c4 + fO + c2*fP
	if uint32(D) <= 9 {
		goto bv
	}
	if 0 <= D {
		goto bw
	}
	c6 = D + 100
	c7 = int32(uint32(int32(uint32(c6)>>1)*26215) >> 17)
	fR = c7*246 + c6
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fR)
	aF = c7 - 10
D:
	bt = 1
	c8 = br + bt
	c9 = bs + bt
	bu = ac + bt
	if uint32(bu) < uint32(bq) {
		br = c8
		ac = bu
		bs = c9
		c4 = aF
		goto bu
	}
	da = c8
	aG = bu
	db = c9
	bv = aF
	goto bi
bv:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(D)
	aF = 0
	goto D
bw:
	c5 = int32(uint32(int32(uint32(D)>>1)*26215) >> 17)
	fQ = c5*246 + D
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fQ)
	aF = c5
	goto D
bj:
	aH = da
	ad = aG
	ae = db
	dc = bv
bx:
	if uint32(ae) < uint32(j+c0) {
		goto by
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dd = aH + 1
	de = ae
	df = c2 * fT
bz:
	E = dc + df
	if uint32(E) <= 9 {
		goto bA
	}
	if 0 <= E {
		goto bB
	}
	dh = E + 100
	di = int32(uint32(int32(uint32(dh)>>1)*26215) >> 17)
	fV = di*246 + dh
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(fV)
	aI = di - 10
E:
	bw = ad + 1
	if uint32(bw) < uint32(ab) {
		aH = dd
		ad = bw
		ae = de
		dc = aI
		goto bx
	}
	dj = bw
	af = aI
	goto bk
by:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	dd = aH
	de = ae + 1
	df = fS
	goto bz
bA:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(E)
	aI = 0
	goto E
bB:
	dg = int32(uint32(int32(uint32(E)>>1)*26215) >> 17)
	fU = dg*246 + E
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(fU)
	aI = dg
	goto E
bC:
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(af)
	goto n
bl:
	if 0 < af {
		goto bC
	}
	dk = 1
	if uint32(j) < uint32(ab) {
		goto bD
	}
	do = dk
	dp = j
bE:
	dq = do + (af ^ -1)
	if dq == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(dq)
	goto n
bD:
	dl = dk
	aJ = j
bF:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bx = 9
	by = dl - fW + bx
	dm = base.B2i32(bx < by)
	if bx < by {
		goto bG
	}
	dn = by
bH:
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(dn)
	bz = aJ + 1
	if uint32(bz) < uint32(ab) {
		dl = dm
		aJ = bz
		goto bF
	}
	do = dm
	dp = bz
	goto bE
bG:
	dn = 0
	goto bH
aX:
	bA = b + 9
	if o != bA {
		goto bI
	}
bJ:
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f7 == 0 {
		goto g
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f8 | 2080
	goto g
bI:
	if k <= 0 {
		goto F
	}
	dr = k & 7
	if dr == 0 {
		goto bK
	}
	bB = o
	bC = bA
	ds = dr
bL:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(fY)
	bD = 1
	dt = bB + bD
	du = bC + bD
	dv = ds - bD
	if dv != 0 {
		bB = dt
		bC = du
		ds = dv
		goto bL
	}
	dw = dt
	dx = du
	dy = k & -8
bM:
	if uint32(k) < 8 {
		goto F
	}
	l = dw
	n = dx
	dz = dy + 8
bN:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(fZ)
	dA = 1
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dA))))
	*(*uint8)(unsafe.Add(a, uint32(n+dA))) = uint8(f0)
	dB = 2
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dB))))
	*(*uint8)(unsafe.Add(a, uint32(n+dB))) = uint8(f1)
	dC = 3
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dC))))
	*(*uint8)(unsafe.Add(a, uint32(n+dC))) = uint8(f2)
	dD = 4
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dD))))
	*(*uint8)(unsafe.Add(a, uint32(n+dD))) = uint8(f3)
	dE = 5
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dE))))
	*(*uint8)(unsafe.Add(a, uint32(n+dE))) = uint8(f4)
	dF = 6
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dF))))
	*(*uint8)(unsafe.Add(a, uint32(n+dF))) = uint8(f5)
	dG = 7
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+dG))))
	*(*uint8)(unsafe.Add(a, uint32(n+dG))) = uint8(f6)
	aL = 8
	dH = dz - aL
	if aL < dH {
		l = l + aL
		n = n + aL
		dz = dH
		goto bN
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	goto bJ
bK:
	dw = o
	dx = bA
	dy = k
	goto bM
a1:
	G = o
	dO = aN
	dP = dJ & -4
bO:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ge != 0 {
		goto bP
	}
	dR = dO
bQ:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if gf != 0 {
		goto bR
	}
	dT = dR
bS:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	if gg != 0 {
		goto bT
	}
	dV = dT
bU:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	if gh != 0 {
		goto bV
	}
	aO = dV
bW:
	dX = 4
	dY = G + dX
	dZ = dP - dX
	if dZ != 0 {
		G = dY
		dO = aO
		dP = dZ
		goto bO
	}
	if dL == 0 {
		d7 = aO
		goto a6
	}
	d0 = dY
	d1 = aO
	goto a2
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(gd)
	goto g
f:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gc | 32
	goto G
bX:
	if aM == 1 {
		goto f
	}
	if 0 < k {
		goto bY
	}
bZ:
	if aM == 0 {
		goto G
	}
	goto f
aY:
	if aK < 0 {
		goto bX
	}
	aN = aM
	goto aZ
bY:
	bE = o
	dM = k + 1
b0:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if gb != 0 {
		goto b1
	}
	bF = 1
	dN = dM - bF
	if bF < dN {
		bE = bE + bF
		dM = dN
		goto b0
	}
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto f
bP:
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ
	dR = dQ
	goto bQ
bR:
	dS = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	dT = dS
	goto bS
bT:
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dU
	dV = dU
	goto bU
bV:
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	aO = dW
	goto bW
a4:
	d4 = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = d4
	bH = d4
	goto a5
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(gA)
	goto d
a7:
	if 5 <= uint32(ah) {
		goto b2
	}
	if ah == 0 {
		goto b3
	}
	ec = 3
b4:
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
b3:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H <= 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ed = b + 9
	ee = H & 7
	if ee == 0 {
		goto b5
	}
	ef = ag
	bK = ed
	eg = ee
b6:
	bL = 1
	bM = ef + bL
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(gj)
	eh = bK + bL
	ei = eg - bL
	if ei != 0 {
		ef = bM
		bK = eh
		eg = ei
		goto b6
	}
	ej = bM
	ek = eh
	el = H & -8
b7:
	if uint32(H) < 8 {
		goto d
	}
	em = el + 8
	aP = 0
b8:
	q = ek + aP
	r = ej + aP
	en = 1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(r+en))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(gk)
	eo = 2
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(r+eo))))
	*(*uint8)(unsafe.Add(a, uint32(q+en))) = uint8(gl)
	ep = 3
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(r+ep))))
	*(*uint8)(unsafe.Add(a, uint32(q+eo))) = uint8(gm)
	eq = 4
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(r+eq))))
	*(*uint8)(unsafe.Add(a, uint32(q+ep))) = uint8(gn)
	er = 5
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(r+er))))
	*(*uint8)(unsafe.Add(a, uint32(q+eq))) = uint8(gp)
	es = 6
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(r+es))))
	*(*uint8)(unsafe.Add(a, uint32(q+er))) = uint8(gq)
	et = 7
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(r+et))))
	*(*uint8)(unsafe.Add(a, uint32(q+es))) = uint8(gr)
	aQ = 8
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(r+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(q+et))) = uint8(gs)
	eu = em - aQ
	if aQ < eu {
		em = eu
		aP = aP + aQ
		goto b8
	}
	goto d
b2:
	ea = 5
	if ah != ea {
		goto b9
	}
	eb = bI + ea
ca:
	ec = eb
	goto b4
b9:
	eb = 7
	goto ca
b5:
	ej = ag
	ek = ed
	el = H
	goto b7
a8:
	ew = 1
	goto a9
J:
	if I&221 == 0 {
		bU = I
		goto H
	}
	if I&1073741824 != 0 {
		goto cb
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	gI = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(gI)
	bU = I
H:
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = gJ | bU
	goto K
cb:
	bU = I & -1073741825
	goto H
L:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25474(m, gM)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(gO)
	goto M
}
func Fn24254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cF, cG, V, cH, y, cI, cJ, z, a2, cK, cL, cM, cN, a3, A, W int32
	var cO, X, cP, cQ, B, a4, cR, cS, cT, cU, a5, Y, a6, cV, c, C int32
	var q, cW, cX, r, cY, cZ, a7, a8, k, c0, c1, Z, aa, ab, c2, c3 int32
	var a9, f, c4, c5, D, l, ac, ba, ad, c6, E, c7, ae, af, c8, s int32
	var bb, ag, bc, c9, ah, F, ai, bd, be, bf, o, da, bg, aj, db, t int32
	var dc, ak, al, bh, bi, am, bj, an, bk, bl, bm, bn, bo, u, ao, dd int32
	var de, df, dg, dh, di, dj, bp, dk, dl, dm, dn, do, bq, dp, br, bs int32
	var dq, dr, ds, dt, bt, bu, du, dv, ap, dw, aq, dx, dy, G, bv, dz int32
	var dA, dB, dC, bw, ar, dD, dE, n, h, as, dF, H, dG, dH, I, bx int32
	var dI, dJ, dK, dL, by, at, au, av, dM, aw, dN, dO, J, bz, dP, dQ int32
	var dR, dS, bA, ax, bB, bC, dT, b, K, L, dU, dV, N, dW, dX, j int32
	var dY, dZ, d0, d1, d2, bD, bE, ay, az, aA, d3, d4, bF, d, d5, d6 int32
	var O, i, aB, bG, aC, d7, P, d8, aD, aE, d9, v, bH, aF, bI, ea int32
	var aG, Q, aH, bJ, bK, bL, p, eb, bM, aI, ec, w, ed, aJ, aK, bN int32
	var bO, aL, bP, aM, bQ, bR, bS, bT, bU, x, aN, ee, bV, ef, eg, eh int32
	var bW, ei, bX, bY, ej, ek, el, em, en, eo, ep, eq, er, bZ, es, b0 int32
	var et, eu, ev, b1, ew, b2, b3, ex, ey, ez, eA, eB, eC, eD, eE, b4 int32
	var eF, aO, eG, aP, eH, eI, R, b5, eJ, eK, eL, eM, b6, aQ, eN, e int32
	var g, b7, b8, eO, eP, aR, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, aS, cl, aT, cm, cn, aU, eQ, eR, co, cp, eS, eT, aV, aW int32
	var cq, eU, eV, cr, cs, ct, cu, aX, eW, eX, cv, cw, eY, eZ, aY, aZ int32
	var cx, cy, cz, a0, cA, e0, e1, e2, e3, e4, e5, e6, e7, cB, e8, e9 int32
	var fa, fb, a1, fc, fd, fe, ff, fg, S, fh, fi, fj, T, cC, fk, cD int32
	var cE, fl, fm, fn, fo, fp, fq, fr int32
	var U, fs, ft int64
	_, _, _, _, _, _, _, _, _, _ = dg, dn, d1, em, eo, eA, ff, fi, fl, fp
	cF = m.G0
	m.G0 = cF - 32
	cG = m.G0
	if cG < 0 {
		goto v
	}
	if l2&207 == 200 {
		goto w
	}
	if l3&207 != 200 {
		n = l2
		h = l3
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = dw + int32(uint32(l3)>>12)&1048574
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+2)))
	G = dx<<16 | dy
	bv = 192
	if G&bv != bv {
		goto x
	}
	switch G&15 - 10 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 3:
		bw = -1
		goto A
	}
x:
	bw = G
A:
	ar = bw
h:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24255(m, l0, dD, l1, aq+4)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	n = l2
	h = ar
f:
	if n&207 == 201 {
		goto B
	}
	if h&207 != 201 {
		e = n
		g = h
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = eG + int32(uint32(h)>>12)&1048574
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+2)))
	R = eH<<16 | eI
	b5 = 192
	if R&b5 != b5 {
		goto C
	}
	switch R&15 - 10 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	case 3:
		b6 = -1
		goto F
	}
C:
	b6 = R
F:
	aQ = b6
i:
	Fn24256(m, l0, l1, aP+4)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	e = n
	g = aQ
g:
	b7 = 192
	if g&b7 != b7 {
		aS = -1
		goto j
	}
	b8 = g & 15
	if b8 != 14 {
		aS = b8
		goto j
	}
	if e&207 != 193 {
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	U = *(*int64)(unsafe.Add(a, uint32(eP+int32(uint32(g)>>10)&4194296)))
	aR = base.I32_wrap_i64(U)
	b9 = 255
	ca = (l1-aR>>8)*(aR&127) + base.I32_wrap_i64(int64(uint64(U)>>40))&b9 - 2
	cb = base.I32_div_s(ca, int32(254))
	cc = cb + base.I32_wrap_i64(int64(uint64(U)>>48))&b9
	if aR&128 != 0 {
		goto G
	}
	cg = cc - 2
	ch = 254
	ci = base.I32_div_s(cg, ch)
	cj = ci
	ck = (cg-ci*ch)<<16 + 131072
H:
	if base.I32_wrap_i64(int64(uint64(U)>>32))&-16777216+cj<<24|(ck|((ca-cb*254)<<8+512)) != e&-256 {
		goto b
	}
	aS = 14
j:
	cl = 192
	if e&cl != cl {
		goto I
	}
	aT = e & 15
J:
	if aT != aS {
		goto b
	}
	switch aT - 5 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	case 7:
		goto M
	}
	if e == g {
		goto c
	}
b:
	fb = m.G0
	a1 = fb + -64
	m.G0 = a1
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 31 < uint32(fc) {
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if fd != 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ff = Fn26600(m, fe, l1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
N:
	m.G0 = a1 - -64
c:
	fr = m.G0
	m.G0 = fr + 32
	return
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = cH + int32(uint32(l2)>>12)&1048574
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	z = cI<<16 | cJ
	a2 = 192
	if z&a2 != a2 {
		goto O
	}
	switch z&15 - 10 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	case 3:
		a3 = -1
		goto R
	}
O:
	a3 = z
R:
	A = a3
l:
	if l3&207 == 200 {
		goto S
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn24255(m, l0, du, l1, y+4)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	n = A
	h = l3
	goto f
Q:
	cM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	A = cN
	goto l
P:
	cK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+int32(uint32(z)>>11)&2097148)))
	A = cL
	goto l
S:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = cO + int32(uint32(l3)>>12)&1048574
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	B = cP<<16 | cQ
	a4 = 192
	if B&a4 != a4 {
		goto T
	}
	switch B&15 - 10 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	case 3:
		a5 = -1
		goto W
	}
T:
	a5 = B
W:
	Y = a5
m:
	a6 = 4
	cV = m.G0
	c = cV - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = y + a6
	C = l0 + 80
	q = Fn26159(m, c+188, c+184, C)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = X + a6
	r = Fn26159(m, c+84, c+80, C)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cZ
	a7 = l0 + 12
	a8 = 24
	k = c + 16
	c0 = 65535
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(c0)
	c1 = 34
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24309316
	Z = 0
n:
	aa = Z
	ab = 0
X:
	if ab == 0 {
		goto Y
	}
	f = ab
Z:
	if aa == 0 {
		goto aa
	}
	D = aa
ab:
	if k != f {
		goto ac
	}
	if D == k {
		goto ad
	}
	l = D
o:
	ac = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if ba&1 != 0 {
		goto ae
	}
	ad = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac < ad {
		goto af
	}
	E = ac >> 5
ag:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = base.I32_extend16_s(ba)
	if ae&2 != 0 {
		goto ah
	}
	af = c7
ai:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ae < 0 {
		goto aj
	}
	s = ae >> 5
ak:
	bb = 0
	if bb < s {
		goto al
	}
	ag = bb
am:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bc&1 != 0 {
		u = 255
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = base.I32_extend16_s(bc)
	if ah < 0 {
		goto an
	}
	F = ah >> 5
ao:
	if ad < F {
		goto ap
	}
	ai = F
aq:
	bd = F - ai
	if E < bd {
		goto ar
	}
	be = bd
as:
	bf = 0
	if bf <= E {
		goto at
	}
	o = bf
au:
	if af == 0 {
		goto av
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = s & (s >> 31) << 1
	aj = af + bg
	if ag < 0 {
		goto aw
	}
	t = ag
ax:
	dc = base.B2i32(o < t)
	ak = base.B2i32(t < o) - dc
	if o < t {
		goto ay
	}
	al = t
az:
	if al <= 0 {
		u = ak
		goto d
	}
	if ah&2 != 0 {
		goto aA
	}
	bh = da
aB:
	bi = ai<<1 + bh
	if bi == aj {
		u = ak
		goto d
	}
	am = bi
	bj = al + 1
	an = aj
aC:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bk == bl {
		goto aD
	}
	u = int32(uint32(bk-bl)>>15) | 1
d:
	ao = base.I32_extend8_s(u)
aE:
	if 0 <= ao {
		bp = ao
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(q)+92))
	Fn24257(m, l0, dd, f, l1, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Z = l
	goto n
V:
	cT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	Y = cU
	goto m
U:
	cR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+int32(uint32(B)>>11)&2097148)))
	Y = cS
	goto m
a:
	return
aF:
	n = A
	h = Y
	goto f
aG:
	dn = Fn26720(m, a7, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bq = 0
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	br = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if br < bq {
		goto aH
	}
	bs = br >> 5
aI:
	Fn26757(m, a7, bs)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(q)+92))
	ds = *(*int32)(unsafe.Add(a, uint32(r)+92))
	Fn24254(m, l0, l1, dr, ds)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if bt&1 != 0 {
		goto aJ
	}
	bu = bt & 30
aK:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bu)
	Z = bq
	goto n
Y:
	c2 = Fn26161(m, q, C)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		goto aL
	}
	a9 = k
aM:
	f = a9
	goto Z
aL:
	a9 = q + a8
	goto aM
p:
	if bp != 0 {
		goto aN
	}
	goto aG
ad:
	dg = Fn26714(m, k)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn26160(m, r)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn26160(m, q)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.G0 = c + 288
	goto aF
aa:
	c4 = Fn26161(m, r, C)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != 0 {
		l = r + a8
		goto o
	}
	D = k
	goto ab
ac:
	l = D
	goto o
ae:
	bp = (ac ^ -1) & 1
	goto p
af:
	E = c6
	goto ag
ah:
	af = l + 6
	goto ai
aj:
	s = c8
	goto ak
al:
	ag = s
	goto am
an:
	F = c9
	goto ao
ap:
	ai = ad
	goto aq
ar:
	be = E
	goto as
at:
	o = be
	goto au
av:
	ao = base.I32_extend8_s(base.B2i32(o != 0))
	goto aE
aw:
	db = Fn26959(m, aj+bg)
	a = m.M
	t = db
	goto ax
ay:
	al = o
	goto az
aA:
	bh = f + 6
	goto aB
aD:
	bm = 2
	bn = 1
	bo = bj - bn
	if bn < bo {
		am = am + bm
		bj = bo
		an = an + bm
		goto aC
	}
	u = ak
	goto d
aN:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+92))
	Fn24257(m, l0, dk, l, l1, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aa = 0
	ab = f
	goto X
aH:
	bs = dp
	goto aI
aJ:
	bu = 2
	goto aK
z:
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ar = dC
	goto h
y:
	dz = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+int32(uint32(G)>>11)&2097148)))
	ar = dA
	goto h
B:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	dF = *(*int32)(unsafe.Add(a, uint32(as)+12))
	H = dF + int32(uint32(n)>>12)&1048574
	if n&256 == 0 {
		goto aO
	}
	au = 1
aP:
	if h&207 == 201 {
		goto aQ
	}
	Fn24256(m, l0, l1, H+4)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	e = au
	g = h
	goto g
aO:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	I = dG | dH<<16
	bx = 192
	if I&bx != bx {
		goto aR
	}
	switch I&15 - 10 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	case 3:
		by = -1
		goto aU
	}
aR:
	by = I
aU:
	at = by
q:
	au = at
	goto aP
aT:
	dK = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	at = dL
	goto q
aS:
	dI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+int32(uint32(I)>>11)&2097148)))
	at = dJ
	goto q
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = dM + int32(uint32(h)>>12)&1048574
	if h&256 == 0 {
		goto aV
	}
	bB = 1
aW:
	bC = 4
	dT = m.G0
	b = dT - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H + bC
	K = l0 + 80
	L = Fn26159(m, b+188, b+184, K)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw + bC
	N = Fn26159(m, b+84, b+80, K)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dX
	j = b + 16
	dY = 65535
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(dY)
	dZ = 34
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(dZ)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24309316
	d0 = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(d0)
	d1 = Fn26695(m, j, b+288, 0, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bD = l0 + 12
	bE = 24
	ay = 0
r:
	az = ay
	aA = 0
aX:
	if aA == 0 {
		goto aY
	}
	d = aA
aZ:
	if az == 0 {
		goto a0
	}
	O = az
a1:
	if j != d {
		goto a2
	}
	if O == j {
		goto a3
	}
	i = O
s:
	aB = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if bG&1 != 0 {
		goto a4
	}
	aC = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB < aC {
		goto a5
	}
	P = aB >> 5
a6:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aD = base.I32_extend16_s(bG)
	if aD&2 != 0 {
		goto a7
	}
	aE = d8
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aD < 0 {
		goto a9
	}
	v = aD >> 5
ba:
	bH = 0
	if bH < v {
		goto bb
	}
	aF = bH
bc:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if bI&1 != 0 {
		x = 255
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = base.I32_extend16_s(bI)
	if aG < 0 {
		goto bd
	}
	Q = aG >> 5
be:
	if aC < Q {
		goto bf
	}
	aH = Q
bg:
	bJ = Q - aH
	if P < bJ {
		goto bh
	}
	bK = bJ
bi:
	bL = 0
	if bL <= P {
		goto bj
	}
	p = bL
bk:
	if aE == 0 {
		goto bl
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = v & (v >> 31) << 1
	aI = aE + bM
	if aF < 0 {
		goto bm
	}
	w = aF
bn:
	ed = base.B2i32(p < w)
	aJ = base.B2i32(w < p) - ed
	if p < w {
		goto bo
	}
	aK = w
bp:
	if aK <= 0 {
		x = aJ
		goto e
	}
	if aG&2 != 0 {
		goto bq
	}
	bN = eb
br:
	bO = aH<<1 + bN
	if bO == aI {
		x = aJ
		goto e
	}
	aL = bO
	bP = aK + 1
	aM = aI
bs:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if bQ == bR {
		goto bt
	}
	x = int32(uint32(bQ-bR)>>15) | 1
e:
	aN = base.I32_extend8_s(x)
bu:
	if 0 <= aN {
		bZ = aN
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = Fn26707(m, b+288, bD)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn26725(m, bV, l1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bW = 0
	ei = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if bX < bW {
		goto bv
	}
	bY = bX >> 5
bw:
	ej = Fn26753(m, eg, d, bW, bY)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn26633(m, ee, ej)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = Fn26714(m, bV)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ay = i
	goto r
aV:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	J = dN | dO<<16
	bz = 192
	if J&bz != bz {
		goto bx
	}
	switch J&15 - 10 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	case 3:
		bA = -1
		goto bA
	}
bx:
	bA = J
bA:
	ax = bA
u:
	bB = ax
	goto aW
bz:
	dR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ax = dS
	goto u
by:
	dP = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+int32(uint32(J)>>11)&2097148)))
	ax = dQ
	goto u
bB:
	e = au
	g = bB
	goto g
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	eC = *(*int32)(unsafe.Add(a, uint32(L)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(N)+92))
	Fn24254(m, l0, l1, eC, eD)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b4
	ay = b4
	goto r
aY:
	d3 = Fn26161(m, L, K)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		goto bD
	}
	bF = j
bE:
	d = bF
	goto aZ
bD:
	bF = L + bE
	goto bE
t:
	if bZ != 0 {
		goto bF
	}
	goto bC
a3:
	eo = Fn26714(m, j)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn26160(m, N)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn26160(m, L)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.G0 = b + 352
	goto bB
a0:
	d5 = Fn26161(m, N, K)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		i = N + bE
		goto s
	}
	O = j
	goto a1
a2:
	i = O
	goto s
a4:
	bZ = (aB ^ -1) & 1
	goto t
a5:
	P = d7
	goto a6
a7:
	aE = i + 6
	goto a8
a9:
	v = d9
	goto ba
bb:
	aF = v
	goto bc
bd:
	Q = ea
	goto be
bf:
	aH = aC
	goto bg
bh:
	bK = P
	goto bi
bj:
	p = bK
	goto bk
bl:
	aN = base.I32_extend8_s(base.B2i32(p != 0))
	goto bu
bm:
	ec = Fn26959(m, aI+bM)
	a = m.M
	w = ec
	goto bn
bo:
	aK = p
	goto bp
bq:
	bN = d + 6
	goto br
bt:
	bS = 2
	bT = 1
	bU = bP - bT
	if bT < bU {
		aL = aL + bS
		bP = bU
		aM = aM + bS
		goto bs
	}
	x = aJ
	goto e
bv:
	bY = ei
	goto bw
bF:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = Fn26707(m, b+288, bD)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = Fn26725(m, b0, l1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b1 = 0
	ew = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if b2 < b1 {
		goto bG
	}
	b3 = b2 >> 5
bH:
	ex = Fn26753(m, eu, i, b1, b3)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn26633(m, es, ex)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = Fn26714(m, b0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	az = 0
	aA = d
	goto aX
bG:
	b3 = ew
	goto bH
E:
	eL = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aQ = eM
	goto i
D:
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+int32(uint32(R)>>11)&2097148)))
	aQ = eK
	goto i
G:
	cd = cc - 4
	ce = 251
	cf = base.I32_div_s(cd, ce)
	cj = cf
	ck = (cd-cf*ce)<<16 + 262144
	goto H
I:
	aT = -1
	goto J
M:
	a0 = l1 - 44032
	cA = base.I32_div_s(a0, int32(28))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e1 = base.I32_div_s(a0, int32(588))
	e2 = Fn26618(m, e0, (e1+4352)&65535)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 != 0 {
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e5 = base.I32_rem_s(cA, int32(21))
	e6 = Fn26618(m, e4, e5+4449)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 != 0 {
		goto b
	}
	cB = a0 - cA*28
	if cB == 0 {
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e9 = Fn26618(m, e8, cB+4519)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		goto b
	}
	goto c
L:
	ct = 8
	cu = 31
	aX = int32(uint32(e)>>(uint(ct)%32)) & cu
	if aX != int32(uint32(g)>>(uint(ct)%32))&cu {
		goto b
	}
	if aX == 0 {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	cv = 10
	cw = 4194296
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	aY = eZ + int32(uint32(e)>>(uint(cv)%32))&cw
	aZ = eX + int32(uint32(g)>>(uint(cv)%32))&cw
	cx = aX
bI:
	fs = *(*int64)(unsafe.Add(a, uint32(aY)))
	ft = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if fs != ft {
		goto b
	}
	cy = 8
	cz = cx - 1
	if cz != 0 {
		aY = aY + cy
		aZ = aZ + cy
		cx = cz
		goto bI
	}
	goto c
K:
	cm = 8
	cn = 31
	aU = int32(uint32(e)>>(uint(cm)%32)) & cn
	if aU != int32(uint32(g)>>(uint(cm)%32))&cn {
		goto b
	}
	if aU == 0 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	co = 11
	cp = 2097148
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	aV = eT + int32(uint32(e)>>(uint(co)%32))&cp
	aW = eR + int32(uint32(g)>>(uint(co)%32))&cp
	cq = aU
bJ:
	eU = *(*int32)(unsafe.Add(a, uint32(aV)))
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eU != eV {
		goto b
	}
	cr = 4
	cs = cq - 1
	if cs != 0 {
		aV = aV + cr
		aW = aW + cr
		cq = cs
		goto bJ
	}
	goto c
k:
	S = Fn26707(m, a1, l0+12)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = Fn26725(m, S, l1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if T != 0 {
		goto bK
	}
bL:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn26633(m, fn, S)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = Fn26714(m, S)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto N
bK:
	cC = 0
	fk = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cD = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	if cD < cC {
		goto bM
	}
	cE = cD >> 5
bN:
	fl = Fn26753(m, S, T, cC, cE)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto bL
bM:
	cE = fk
	goto bN
}
func Fn24665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, bk, e, bl, bm, bn, bo, bp, y, av, bq, aw, z, ax, U, br int32
	var bs, J, bt, ay, V, bu, bv, A, K, az, W, aA, bw, aB, bx, by int32
	var aC, aD, aE, L, aF, d, bz, h, bA, bB, bC, bD, aG, bE, X, bF int32
	var bG, bH, bI, bJ, Y, bK, B, aH, bL, bM, bN, bO, Z, bP, bQ, bR int32
	var bS, bT, bU, bV, aI, bW, bX, bY, bZ, aJ, b0, b1, b2, b3, aa, b4 int32
	var b5, b6, b7, b8, f, b9, ca, cb, cc, cd, ce, cf, cg, ch, k, aK int32
	var aL, ab, ci, v, aM, N, aN, cj, aO, aP, aQ, b, l, n, aR, ac int32
	var ck, w, cl, cm, cn, co, cp, ad, cq, cr, cs, ct, cu, ae, cv, cw int32
	var cx, cy, cz, o, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, g, cK int32
	var cL, C, u, af, cM, aS, D, aT, ag, cN, cO, O, cP, ah, cQ, cR int32
	var E, P, aU, ai, aV, cS, aW, cT, cU, aX, aj, p, q, cV, aY, i int32
	var aZ, ak, cW, cX, cY, F, cZ, a0, c0, Q, al, c1, c2, c3, G, c4 int32
	var c5, c6, c7, j, c8, a1, a2, x, c9, H, a3, R, a4, da, a5, a6 int32
	var a7, c, r, s, a8, db, am, a9, an, dc, dd, ba, bb, bc, de, df int32
	var bd, ao, dg, dh, be, di, dj, bf, dk, S, ap, dl, dm, dn, T, do int32
	var dp, dq, dr, aq, ds, dt, du, dv, dw, bg, bh, dx, ar, dy, dz, dA int32
	var dB, dC, as, dD, dE, dF, dG, dH, bi, dI, dJ, bj, at, au, dK, dL int32
	var dM, t, dN, dO, dP int32
	_, _, _, _, _, _, _, _, _, _ = cn, cr, cw, cA, cK, dc, dg, dt, dz, dE
	I = 0
	bk = m.G0
	e = bk - 112
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = l1
	bl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if I < bl {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
	m.T0[bn].(func(*base.Module, int32, int32, int32))(m, e+84, l2, l4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bp {
		goto f
	}
	y = e + 84
	av = 0
	bq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bq <= av {
		aD = av
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw != 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ay = 0
	V = *(*int32)(unsafe.Add(a, uint32(bt+ay)))
	if ay <= V {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	A = J
	K = bv + V&2147483647
h:
	*(*int32)(unsafe.Add(a, uint32(e+108))) = K
	az = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if az != 0 {
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	by = *(*int32)(unsafe.Add(a, uint32(bx+0)))
	aC = by
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aC
	aD = 1
A:
	if aD != 0 {
		goto F
	}
	p = I
G:
	q = l0 + 220
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aY = cV
H:
	if aY <= 0 {
		goto l
	}
	i = 0
	aZ = 1
m:
	ak = 0
	if i < ak {
		F = ak
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cW <= i {
		F = ak
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+i<<2)))
	F = cY
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = Fn26443(m, cZ, F)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if a0 != 0 {
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bf = Fn26443(m, dj, F)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if bf != 0 {
		goto J
	}
	bg = i + 2
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bg < bh {
		i = bg
		goto m
	}
	if aZ&1 != 0 {
		goto l
	}
	at = bh
K:
	if at != 0 {
		aY = at
		goto H
	}
l:
	if p == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if au != 0 {
		goto L
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = p
f:
	m.G0 = e + 112
	return
a:
	return
d:
	if t == 0 {
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	m.T0[dO].(func(*base.Module, int32))(m, t)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto f
B:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+20))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aw+0))))
	if !(U < ax) {
		bs = *(*int32)(unsafe.Add(a, uint32(z)+12))
		A = z
		K = bs + U - ax
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = z
	K = br + U
	goto h
C:
	bu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	A = J
	K = bu + V
	goto h
D:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(az+0))))
	aA = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if aA <= W {
		goto M
	}
	aB = W
N:
	aC = aB | 1610612736
	goto E
M:
	bw = *(*int32)(unsafe.Add(a, uint32(A)+28))
	aB = bw + (W - aA)
	goto N
F:
	aE = l0 + 220
	L = l0 + 376
	aF = I
	d = I
O:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+108))
	h = Fn26705(m, e+20, bz, -1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn24666(m, l0, h, l2, l4)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bD {
		o = d
		goto c
	}
	switch bB - 1 {
	case 0:
		goto P
	case 1:
		g = d
		goto b
	case 2:
		goto Q
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = Fn26443(m, bQ, L)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		g = d
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bU = Fn26443(m, bT, L)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		g = d
		goto b
	}
	aI = Fn26713(m, L)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aI != 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bX {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
p:
	Fn27072(m, aE, aI, l4)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bZ {
		o = d
		goto c
	}
	aJ = Fn26713(m, h)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aJ != 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
q:
	Fn27072(m, aE, aJ, l4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b3 {
		o = d
		goto c
	}
	g = d
b:
	cK = Fn26714(m, h)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	C = e + 84
	u = aF + 1
	af = 0
	if u < af {
		aj = af
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cM <= u {
		aj = af
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if aS != 0 {
		goto R
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(cP+u<<2)))
	if 0 <= ah {
		goto S
	}
	cR = *(*int32)(unsafe.Add(a, uint32(O)+12))
	E = O
	P = cR + ah&2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(e+108))) = P
	aU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aU != 0 {
		goto T
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+u<<2)))
	aX = cU
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aX
	aj = 1
r:
	if aj != 0 {
		aF = u
		d = g
		goto O
	}
	p = g
	goto G
V:
	cC = Fn28015(m, f, 23938073)
	a = m.M
	if cC == 0 {
		goto e
	}
	cD = Fn28015(m, f, 23938151)
	a = m.M
	if cD == 0 {
		goto e
	}
	cE = Fn28015(m, f, 23938078)
	a = m.M
	if cE == 0 {
		goto e
	}
	cF = Fn28015(m, f, 23938142)
	a = m.M
	if cF == 0 {
		goto e
	}
	cG = Fn28015(m, f, 23938053)
	a = m.M
	if cG == 0 {
		goto e
	}
	cH = Fn28015(m, f, 23937762)
	a = m.M
	if cH == 0 {
		goto e
	}
	cI = Fn28015(m, f, 23937831)
	a = m.M
	if cI != 0 {
		g = d
		goto b
	}
e:
	Fn24667(m, l0, h, f, l2, l4)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	g = d
	goto b
c:
	cA = Fn26714(m, h)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = o
	goto d
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if aa == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if b4 == 0 {
		goto j
	}
	b5 = Fn27080(m, aa, h)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if 0 <= b5 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	b8 = Fn28015(m, b7, 23938096)
	a = m.M
	if b8 != 0 {
		g = d
		goto b
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)+108))
	b9 = Fn28015(m, f, 23938130)
	a = m.M
	if b9 == 0 {
		goto s
	}
	ca = Fn28015(m, f, 23938096)
	a = m.M
	if ca == 0 {
		goto s
	}
	cb = Fn28015(m, f, 23938112)
	a = m.M
	if cb != 0 {
		goto V
	}
s:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cd = Fn26443(m, cc, h)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		g = d
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+40))
	m.T0[cg].(func(*base.Module, int32, int32, int32))(m, e+4, l2, l4)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = k << 6
	if 67108863 < uint32(k) {
		goto W
	}
	aL = aK | 4
X:
	ab = Fn25472(m, aL)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ab != 0 {
		goto Y
	}
	ac = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ac < ck {
		w = ac
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	w = ac
g:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+52))
	cn = m.T0[cm].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, w, k, l4)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = Fn25472(m, 64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if ad != 0 {
		goto Z
	}
aa:
	Fn26445(m, cp, ad, w, l4)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ae = Fn25472(m, 64)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if ae != 0 {
		goto ab
	}
ac:
	Fn26449(m, cu, ae, k, l4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cz <= 0 {
		g = d
		goto b
	}
	o = d
	goto c
P:
	if d != 0 {
		B = d
		goto t
	}
	aG = Fn25472(m, 24)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aG == 0 {
		goto ad
	}
	X = Fn27066(m, aG, 15819, 15836, l4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bG <= 0 {
		B = X
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	m.T0[bI].(func(*base.Module, int32))(m, X)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Y = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y < bK {
		o = Y
		goto c
	}
	B = Y
t:
	aH = Fn26713(m, L)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aH != 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bM {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
u:
	Fn27072(m, B, aH, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bO {
		o = B
		goto c
	}
	g = B
	goto b
ad:
	Z = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Z < bP {
		o = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	o = Z
	goto c
W:
	aL = -1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(ab))) = k
	v = ab + 4
	if k == 0 {
		w = v
		goto g
	}
	aM = k & 7
	if aM != 0 {
		goto ae
	}
	aQ = v
af:
	if uint32((k-1)&67108863) < 7 {
		w = v
		goto g
	}
	b = aQ
ag:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b+452))) = uint16(l)
	n = 24309316
	*(*int32)(unsafe.Add(a, uint32(b+448))) = n
	*(*uint16)(unsafe.Add(a, uint32(b+388))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b+384))) = n
	*(*uint16)(unsafe.Add(a, uint32(b+324))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b+320))) = n
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b+256))) = n
	*(*uint16)(unsafe.Add(a, uint32(b+196))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b+192))) = n
	*(*uint16)(unsafe.Add(a, uint32(b+132))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b+128))) = n
	*(*uint16)(unsafe.Add(a, uint32(b+68))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = n
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	aR = b + 512
	if aR != v+aK {
		b = aR
		goto ag
	}
	w = v
	goto g
ae:
	N = v
	aN = aM
ah:
	cj = 2
	*(*uint16)(unsafe.Add(a, uint32(N+4))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(N))) = 24309316
	aO = N - -64
	aP = aN - 1
	if aP != 0 {
		N = aO
		aN = aP
		goto ah
	}
	aQ = aO
	goto af
Z:
	cr = Fn26707(m, ad, h)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aa
ab:
	cw = Fn26707(m, ae, h)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto ac
R:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(aS+u<<1))))
	if !(ag < aT) {
		cO = *(*int32)(unsafe.Add(a, uint32(D)+12))
		E = D
		P = cO + ag - aT
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	P = cN + ag
	goto i
S:
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	E = O
	P = cQ + ah
	goto i
T:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(aU+u<<1))))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if aV <= ai {
		goto ai
	}
	aW = ai
aj:
	aX = aW | 1610612736
	goto U
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aW = cS + (ai - aV)
	goto aj
v:
	Fn27077(m, q, bi)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn27077(m, q, i)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if i < bj {
		aZ = 0
		goto m
	}
	at = bj
	goto K
w:
	dH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dH {
		t = p
		goto d
	}
	bi = Q
	goto v
k:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = Fn25472(m, 64)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if ar != 0 {
		goto ak
	}
al:
	Fn26445(m, dx, ar, H, l4)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	as = Fn25472(m, 64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if as != 0 {
		goto am
	}
an:
	Fn26449(m, dC, as, j, l4)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto w
I:
	Q = i + 1
	al = 0
	if Q < al {
		G = al
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if c1 <= Q {
		G = al
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+Q<<2)))
	G = c3
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c5 = Fn26443(m, c4, G)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		goto w
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	j = Fn26443(m, c7, F)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a1 = j << 6
	if 67108863 < uint32(j) {
		goto ao
	}
	a2 = a1 | 4
ap:
	x = Fn25472(m, a2)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if x != 0 {
		goto aq
	}
	de = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < de {
		t = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	t = p
	goto d
y:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if bd != 0 {
		goto ar
	}
as:
	Fn24939(m, x)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	t = p
	goto d
at:
	df = *(*int32)(unsafe.Add(a, uint32(l4)))
	if df <= 0 {
		goto k
	}
	goto y
ao:
	a2 = -1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	H = x + 4
	if j == 0 {
		goto at
	}
	a3 = j & 7
	if a3 != 0 {
		goto au
	}
	a7 = H
av:
	if 7 <= uint32((j-1)&67108863) {
		goto aw
	}
ax:
	db = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < db {
		goto y
	}
	if j <= 0 {
		goto k
	}
	am = H
	a9 = j + 1
	an = a0
ay:
	dc = Fn26720(m, am, an)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ba = -64
	bb = 1
	bc = a9 - bb
	if uint32(bb) < uint32(bc) {
		am = am - ba
		a9 = bc
		an = an - ba
		goto ay
	}
	goto k
au:
	R = H
	a4 = a3
az:
	da = 2
	*(*uint16)(unsafe.Add(a, uint32(R+4))) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(R))) = 24309316
	a5 = R - -64
	a6 = a4 - 1
	if a6 != 0 {
		R = a5
		a4 = a6
		goto az
	}
	a7 = a5
	goto av
aw:
	c = a7
aA:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(r)
	s = 24309316
	*(*int32)(unsafe.Add(a, uint32(c+448))) = s
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = s
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = s
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = s
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = s
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = s
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = s
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	a8 = c + 512
	if a8 != H+a1 {
		c = a8
		goto aA
	}
	goto ax
ar:
	ao = bd << 6
aB:
	dg = Fn26714(m, ao+(x-60))
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	be = ao + -64
	if be != 0 {
		ao = be
		goto aB
	}
	goto as
J:
	S = i + 1
	ap = 0
	if S < ap {
		T = ap
		goto z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dl <= S {
		T = ap
		goto z
	}
	dm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+S<<2)))
	T = dn
z:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dp = Fn26443(m, do, T)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		goto aC
	}
aD:
	dw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dw {
		t = p
		goto d
	}
	bi = S
	goto v
aC:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aq = Fn25472(m, 64)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if aq != 0 {
		goto aE
	}
aF:
	Fn26445(m, dr, aq, bf, l4)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aD
aE:
	dt = Fn26707(m, aq, T)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aF
ak:
	dz = Fn26707(m, ar, G)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto al
am:
	dE = Fn26707(m, as, G)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto an
L:
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	m.T0[dL].(func(*base.Module, int32))(m, au)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn25638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aA, c, aB, aC, aD, C, aE, aF, aG, D, e, i, aH, aI, aJ, Z int32
	var aK, E, aa, F, ab, G, ac, ad, aL, aM, j, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, d, aV, b, aW, ae, aX, aY, af, H, aZ, a0, a1, a2 int32
	var a3, a4, a5, ag, ah, a6, a7, ai, k, l, I, a8, a9, ba, bb, bc int32
	var bd, aj, be, bf, bg, bh, f, n, J, bi, K, ak, bj, L, al, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, am, o, p, N, bu, bv, bw int32
	var bx, by, bz, an, bA, bB, bC, bD, g, q, O, bE, P, ao, bF, r int32
	var Q, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ap, s, t, R, bQ int32
	var bR, bS, bT, bU, bV, aq, bW, bX, bY, bZ, h, u, S, b0, v, T int32
	var b1, U, ar, b2, b3, w, V, b4, x, W, b5, y, X, b6, b7, b8 int32
	var b9, ca, cb, cc, as, cd, Y, at, au, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB int32
	var cC, cD, cE, cF, cG, av, z, A, B, aw, cH, cI, cJ, ax, cK, cL int64
	var cM, ay, cN, cO, cP, az, cQ, cR, cS, cT, cU, cV int64
	_, _ = bp, bL
	aA = m.G0
	c = aA - 400
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aB {
		goto j
	}
	if l0 == 0 {
		goto n
	}
	C = l0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	aE = Fn28022(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aE
	cC = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cC
	Fn26512(m, c+56, c+40, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aG {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if D == 0 {
		goto p
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = e
	i = 40
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+352)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = c + 353
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = c + 297
	*(*uint16)(unsafe.Add(a, uint32(c)+296)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = c + 241
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = c + 185
	*(*uint16)(unsafe.Add(a, uint32(c)+184)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = D
	aH = Fn28022(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aH
	cD = *(*int64)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cD
	Fn26501(m, c+32, c+344, c+288, c+232, c+176, c+172, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aJ {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if 0 < Z {
		goto q
	}
r:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aM = Fn28022(m, aL)
	a = m.M
	j = Fn25646(m, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aO {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aU
	cE = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cG
	d = c + 136
	aV = m.G0
	b = aV - 464
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aW {
		goto s
	}
	z = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c+8)))
	B = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	Fn25648(m, b+420, j, b+184, b+176, b+168, 1, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aY {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+420))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aZ != 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if a1 != 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if a3 != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn25660(m, d, b+16, b+8, b, 7, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
i:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if ca == 0 {
		goto k
	}
	Fn25661(m, b+420)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
k:
	m.G0 = b + 464
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cc <= 0 {
		goto u
	}
v:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if cl == 0 {
		goto c
	}
	Fn25661(m, c+136)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
c:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if cn != 0 {
		goto w
	}
x:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if cq != 0 {
		goto y
	}
z:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+296)))
	if ct != 0 {
		goto A
	}
l:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+352)))
	if cw == 0 {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+344))
	Fn25474(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
g:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if cz == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Fn25474(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
j:
	m.G0 = c + 400
	return
n:
	aC = Fn25585(m)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		C = aC
		goto o
	}
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
q:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+176))
	E = 0
	aa = Z
	F = aK
C:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ab == 45 {
		G = 0
		goto m
	}
	if ab == 95 {
		G = 0
		goto m
	}
	if E == 8 {
		goto B
	}
	G = E + 1
m:
	ac = 1
	ad = aa - ac
	if ad != 0 {
		E = G
		aa = ad
		F = F + ac
		goto C
	}
	goto r
s:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = av
	ae = 9357320
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(d))) = 8884054
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = av
	goto k
t:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aw
	af = 9357320
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d))) = 8884054
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aw
	goto i
h:
	a5 = Fn28022(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = H
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ag
	ah = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ah
	cH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	Fn25648(m, b+340, j, b+160, b+152, b+144, 1, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a7 {
		goto D
	}
	k = b + 340
	l = b + 420
	I = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ba = Fn28015(m, a8, a9)
	a = m.M
	if ba != 0 {
		f = I
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = Fn28015(m, bb, bc)
	a = m.M
	if bd != 0 {
		f = I
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aj != be {
		f = I
		goto d
	}
	if 0 < aj {
		f = 1
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bh = Fn28015(m, bf, bg)
	a = m.M
	f = base.B2i32(bh == 0)
d:
	if f != 0 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+428))
	Fn25649(m, b+288, j, bm, 9357320, bn, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn25662(m, b+340, b+288)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if br != 0 {
		goto F
	}
G:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bt {
		goto H
	}
	o = b + 340
	p = b + 420
	N = 0
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = Fn28015(m, bu, bv)
	a = m.M
	if bw != 0 {
		g = N
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = Fn28015(m, bx, by)
	a = m.M
	if bz != 0 {
		g = N
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if an != bA {
		g = N
		goto e
	}
	if 0 < an {
		g = 1
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bD = Fn28015(m, bB, bC)
	a = m.M
	g = base.B2i32(bD == 0)
e:
	if g != 0 {
		goto I
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	Fn25649(m, b+288, j, bI, bJ, 9357320, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn25662(m, b+340, b+288)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bN != 0 {
		goto J
	}
K:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bP {
		goto L
	}
	s = b + 340
	t = b + 420
	R = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	bS = Fn28015(m, bQ, bR)
	a = m.M
	if bS != 0 {
		h = R
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bV = Fn28015(m, bT, bU)
	a = m.M
	if bV != 0 {
		h = R
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aq != bW {
		h = R
		goto f
	}
	if 0 < aq {
		h = 1
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bZ = Fn28015(m, bX, bY)
	a = m.M
	h = base.B2i32(bZ == 0)
f:
	if h != 0 {
		goto M
	}
	w = b + 208
	V = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	if V == 0 {
		goto N
	}
	b4 = Fn28022(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b4
O:
	x = b + 200
	W = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	if W == 0 {
		goto P
	}
	b5 = Fn28022(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b5
Q:
	y = b + 192
	X = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	if X == 0 {
		goto R
	}
	b6 = Fn28022(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b6
S:
	cT = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cV
	Fn25660(m, d, b+40, b+32, b+24, 0, l2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if b8 == 0 {
		goto i
	}
	Fn25661(m, b+340)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto i
D:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ax
	ai = 9357320
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(d))) = 8884054
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ax
	goto b
E:
	n = b + 332
	J = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J == 0 {
		goto T
	}
	bi = Fn28022(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bi
U:
	K = b + 324
	ak = 9357320
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	bj = Fn28022(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bj
	L = b + 316
	al = 9357320
	*(*int32)(unsafe.Add(a, uint32(L))) = al
	bk = Fn28022(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bk
	cK = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	Fn25660(m, d, b+136, b+128, b+120, 0, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto U
F:
	Fn25661(m, b+288)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto G
H:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ay
	am = 9357320
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(d))) = 8884054
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ay
	goto b
I:
	q = b + 280
	O = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O == 0 {
		goto V
	}
	bE = Fn28022(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bE
W:
	P = b + 272
	ao = 9357320
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	bF = Fn28022(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bF
	r = b + 264
	Q = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q == 0 {
		goto X
	}
	bG = Fn28022(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bG
Y:
	cN = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	Fn25660(m, d, b+112, b+104, b+96, 0, l2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	goto Y
J:
	Fn25661(m, b+288)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto K
L:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = az
	ap = 9357320
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(d))) = 8884054
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = az
	goto b
M:
	u = b + 256
	S = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S == 0 {
		goto Z
	}
	b0 = Fn28022(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b0
aa:
	v = b + 248
	T = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if T == 0 {
		goto ab
	}
	b1 = Fn28022(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b1
ac:
	U = b + 240
	ar = 9357320
	*(*int32)(unsafe.Add(a, uint32(U))) = ar
	b2 = Fn28022(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = b2
	cQ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	Fn25660(m, d, b+88, b+80, b+72, 0, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto ac
N:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 0
	goto S
u:
	as = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cd = Fn28015(m, as, 8884054)
	a = m.M
	if cd != 0 {
		goto ad
	}
	Y = 9357320
ae:
	at = *(*int32)(unsafe.Add(a, uint32(c)+140))
	au = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ce = Fn28022(m, Y)
	a = m.M
	cf = Fn28022(m, at)
	a = m.M
	cg = Fn28022(m, au)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+172))
	Fn25637(m, Y, ce, at, cf, au, cg, ch, ci, cj, aM, l1, l2)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto v
ad:
	Y = as
	goto ae
w:
	co = *(*int32)(unsafe.Add(a, uint32(c)+176))
	Fn25474(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto x
y:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+232))
	Fn25474(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto z
A:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+288))
	Fn25474(m, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn26218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, dh, b, aB, di, q, bQ, f, dj, l, aC, bR, bS, aD, L, N int32
	var O, e, P, d, aE, Q, aF, aG, aH, bT, aI, aJ, R, bU, c, Y int32
	var C, dk, bV, aK, bW, bX, aL, aM, dl, aN, dm, dn, do, dp, dq, dr int32
	var D, bY, aO, bZ, b0, ds, dt, du, aP, Z, t, r, z, i, A, aa int32
	var ab, dv, b1, aQ, dw, b2, dx, b3, aR, b4, b5, dy, b6, aS, dz, aT int32
	var b7, G, dA, ac, dB, aU, aV, b8, b9, aW, aX, ad, dC, dD, ca, cb int32
	var cc, dE, cd, S, dF, ce, cf, cg, H, dG, ae, dH, aY, aZ, ch, ci int32
	var af, cj, ck, a0, dI, cl, ag, ah, ai, aj, a1, dJ, cm, cn, j, k int32
	var g, n, h, co, a2, cp, dK, cq, cr, dL, dM, cs, E, a3, ct, dN int32
	var dO, cu, dP, dQ, dR, dS, T, cv, dT, dU, dV, dW, dX, cw, a4, cx int32
	var a5, cy, ak, dY, dZ, al, am, an, cz, a6, I, a7, a8, a9, ba, d0 int32
	var bb, bc, ao, bd, be, bf, bg, bh, d1, bi, bj, bk, ap, bl, bm, bn int32
	var bo, bp, U, aq, B, cA, cB, bq, cC, br, d2, bs, cD, cE, cF, cG int32
	var cH, cI, u, cJ, v, d3, cK, d4, cL, d5, cM, d6, cN, d7, cO, d8 int32
	var cP, d9, cQ, ea, ar, cR, eb, bt, s, bu, bv, ec, cS, bw, ed, cT int32
	var bx, ee, ef, as, eg, cU, cV, eh, J, cW, by, cX, F, at, bz, bA int32
	var bB, ei, bC, bD, au, bE, bF, bG, bH, bI, ej, bJ, bK, bL, av, bM int32
	var aw, ax, ay, az, K, V, w, cY, cZ, bN, c0, bO, ek, bP, c1, c2 int32
	var c3, c4, c5, c6, x, c7, y, el, c8, em, c9, en, da, eo, db, ep int32
	var dc, eq, dd, er, de, es, aA, df, dg, et, o, p, W int32
	_, _, _ = dt, du, dJ
	X = 0
	dh = m.G0
	b = dh - 32
	m.G0 = b
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = l + 54
	bR = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if bR == X {
		goto D
	}
	if uint32(bQ) < uint32(q) {
		goto E
	}
D:
	bS = 0
F:
	L = bS
	O = bR
	P = di
	aE = bQ
	aF = X
	aH = X
	aI = X
	aD = L
	N = O
	e = P
	d = aE
	Q = aF
	aG = aH
	bT = aI
n:
	if aD == 0 {
		goto G
	}
	if uint32(aB) <= uint32(e) {
		goto H
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bU&64512 == 56320 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	o = e
	p = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	m.G0 = b + 32
	return
E:
	bS = 1
	goto F
c:
	L = 0
	O = c
	P = C
	aE = W
	aF = bu
	aH = bv
	aD = L
	N = O
	e = P
	d = aE
	Q = aF
	aG = aH
	goto n
f:
	switch s - 1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
L:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	J = b + 16
	cW = b + 28
	by = b + 24
	if uint32(c) < 65536 {
		goto M
	}
	cX = -2
N:
	F = *(*int32)(unsafe.Add(a, uint32(cW)))
	if by == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(by)))
	if at == 0 {
		goto o
	}
	if s <= 0 {
		goto O
	}
	if uint32(F) < uint32(q) {
		goto P
	}
	aw = J
	ax = F
	ay = s
	az = at
g:
	*(*int32)(unsafe.Add(a, uint32(by))) = az
	K = aw
	V = ax
	w = ay
e:
	*(*int32)(unsafe.Add(a, uint32(cW))) = V
	if 0 < w {
		goto Q
	}
R:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	if et <= 0 {
		W = dg
		goto c
	}
	o = C
	p = dg
	goto a
S:
	bt = 0
	*(*uint16)(unsafe.Add(a, uint32(aC)+4)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(aC))) = bt
	s = aK
	bu = bt
	bv = Y
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	o = e
	p = d
	goto a
p:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dU {
		o = e
		p = d
		goto a
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+58)))
	if dV == 0 {
		o = e
		p = d
		goto a
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if dW == 0 {
		o = e
		p = d
		goto a
	}
	if uint32(e) < uint32(aB) {
		o = e
		p = d
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if dX != 0 {
		o = e
		p = d
		goto a
	}
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+58)) = uint8(cw)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = e - a4
	a5 = cx >> 1
	if a5 <= cw {
		goto U
	}
	cy = 1
	ak = a5 - cy
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(a4+ak<<(uint(cy)%32)))))
	if dY&64512 != 56320 {
		al = ak
		goto h
	}
	if ak != 0 {
		goto V
	}
W:
	al = a5 - 2
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	am = 24282548
	an = 1
	cz = b + 28
	a6 = b + 24
	I = *(*int32)(unsafe.Add(a, uint32(cz)))
	if a6 == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 == 0 {
		goto q
	}
	if uint32(I) < uint32(q) {
		goto X
	}
	bm = am
	bn = I
	bo = an
	bp = a7
r:
	*(*int32)(unsafe.Add(a, uint32(a6))) = bp
	U = bm
	aq = bn
	B = bo
i:
	*(*int32)(unsafe.Add(a, uint32(cz))) = aq
	if 0 < B {
		goto Y
	}
Z:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = e
	p = eb
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = N
	goto p
s:
	if c <= 127 {
		goto aa
	}
	if Q == 0 {
		goto ab
	}
	if Q <= 0 {
		goto j
	}
	D = Q
d:
	bY = int32(uint32(c) >> 10)
	aO = c & 15
	bZ = int32(65536) << (uint(aO) % 32)
	b0 = int32(uint32(c)>>4) & 63
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	dt = base.B2i32(uint32(c-57344) < 6400)
	du = base.B2i32(131071 < uint32(c-983040))
	aP = 0
	Z = 1
	t = aP
	r = aP
	z = Y
	i = ds
	A = aP
ac:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(Z+b+12))))
	if aa <= 0 {
		goto ad
	}
	if 32 <= uint32(aa) {
		goto ae
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l+aa<<2)))
	if 65536 <= uint32(c) {
		goto af
	}
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(ad)+188))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	cb = 2
	cc = 1
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(ca+bY<<(uint(cc)%32)))))
	cd = *(*int32)(unsafe.Add(a, uint32(ca+b0<<(uint(cb)%32)+dE<<(uint(cb)%32))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(dD+cd<<5&2097120+aO<<(uint(cc)%32)))))
	dF = base.B2i32(uint32(S) < 256)
	if cd&bZ != 0 {
		goto ah
	}
	if i != 0 {
		goto t
	}
	if uint32(c-57344) < 6400 {
		goto t
	}
	if 131071 < uint32(c-983040) {
		goto k
	}
t:
	if S == 0 {
		goto k
	}
	if uint32(S) < 256 {
		goto ai
	}
	ce = -2
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	cj = ce
ak:
	ck = -2
	if cj != ck {
		goto al
	}
	if r != 0 {
		j = t
		k = r
		g = z
		n = i
		h = A
		goto b
	}
	a0 = ck
u:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = 1
	k = a0
	g = dI
	n = 0
	h = aa
b:
	if uint32(Z) < uint32(D) {
		goto am
	}
an:
	if k == 0 {
		goto j
	}
	co = 255
	a2 = j & co
	cp = aC + a2
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if dK != h&co {
		goto ao
	}
	E = 0
	a3 = b + 16
	ct = D
ap:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+58)))
	if a2 == dN {
		T = E
		goto l
	}
	switch j&255 - 1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	dR = 27
	*(*uint8)(unsafe.Add(a, uint32(b+16+E))) = uint8(dR)
	dS = 79
	*(*uint8)(unsafe.Add(a, uint32(a3)+1)) = uint8(dS)
	T = E | 2
l:
	cv = 8
	dT = g<<(uint(cv)%32) | int32(uint32(g&65280)>>(uint(cv)%32))
	*(*uint16)(unsafe.Add(a, uint32(b+16+T))) = uint16(dT)
	s = T + 2
	bu = ct
	bv = g
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 0
	c = N<<10 + bU - 56613888
	Y = bT
	C = e + 2
	goto s
as:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	o = aJ
	p = d
	goto a
G:
	if uint32(aB) <= uint32(e) {
		goto p
	}
	if uint32(q) <= uint32(d) {
		goto T
	}
	aJ = e + 2
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if R&63488 != 55296 {
		c = R
		Y = aG
		C = aJ
		goto s
	}
	if R&1024 != 0 {
		goto as
	}
	L = 1
	O = R
	P = aJ
	aI = aG
	aD = L
	N = O
	e = P
	bT = aI
	goto n
aa:
	if 31 < c {
		goto at
	}
	if int32(1)<<(uint(c)%32)&134266880 != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+56)) = c
		*(*int32)(unsafe.Add(a, uint32(l1))) = 12
		o = C
		p = d
		goto a
	}
at:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+58)))
	if dk != 0 {
		goto au
	}
	aK = 1
	bW = Q
	bX = c
av:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bX)
	switch c - 10 {
	case 0, 3:
		goto S
	default:
		s = aK
		bu = bW
		bv = Y
		goto f
	}
au:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+58)) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(c)
	aK = 2
	bW = bV
	bX = 15
	goto av
j:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	o = C
	p = d
	goto a
ab:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+55)))
	aM = 1
	dl = base.B2i32(uint32(aM) < uint32(aL))
	if uint32(aM) < uint32(aL) {
		goto aw
	}
	aN = aM
ax:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aN)
	dm = *(*int32)(unsafe.Add(a, uint32(l)+64))
	switch dm {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		goto j
	}
aw:
	aN = aL
	goto ax
az:
	switch aN - 1 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	dr = 513
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(dr)
	D = 3
	goto d
ay:
	if dl != 0 {
		do = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(do)
		D = 2
		goto d
	}
	dn = 33
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(dn)
	D = 2
	goto d
aB:
	dq = 8449
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(dq)
	D = 3
	goto d
aA:
	dp = 545
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(dp)
	D = 3
	goto d
ad:
	j = t
	k = r
	g = z
	n = i
	h = A
	goto b
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = int32(uint32(ai)>>16) - 96
	switch aj&255 - 33 {
	case 0:
		j = 1
		k = ah
		g = ai
		n = ag
		h = aj
		goto b
	case 1:
		goto aC
	default:
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+64))
	dJ = base.B2i32(a1 == 1)
	if a1 == 1 {
		goto aD
	}
	cm = t
aE:
	if a1 == 1 {
		goto aF
	}
	cn = 0
aG:
	j = cm
	k = cn
	g = ai
	n = ag
	h = aj
	goto b
w:
	if cl != -3 {
		goto aH
	}
	if r != 0 {
		goto aI
	}
	ag = 0
	ah = -2
	goto v
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 65536 <= uint32(c) {
		goto aJ
	}
aK:
	b1 = 3
	aQ = 2
	dw = *(*int32)(unsafe.Add(a, uint32(ab)+188))
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(b2+bY<<1))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+b0<<(uint(aQ)%32)+dx<<(uint(aQ)%32))))
	aR = dw + (b3<<4&1048560|aO)*b1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if b4 != 0 {
		goto aL
	}
	b5 = aQ
aM:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	b6 = dy<<8 | b4<<16
	if b6 != 0 {
		goto aN
	}
	aS = 1
aO:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	aT = b6 | dz
	if b3&bZ != 0 {
		goto aP
	}
	if i != 0 {
		goto x
	}
	if uint32(c-57344) < 6400 {
		goto x
	}
	if 131071 < uint32(c-983040) {
		goto m
	}
x:
	if aT == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	cl = 0 - aS
	goto w
y:
	if aX != 3 {
		cl = aX
		goto w
	}
	ag = i
	ah = 2
	goto v
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+224))
	if b7 == 0 {
		goto aQ
	}
	G = 0
	dA = m.G0
	ac = dA - 16
	m.G0 = ac
	dB = Fn26248(m, b7, c, G, G, G, G, ac+12, base.I32_extend8_s(i), 1)
	a = m.M
	if dB < 2 {
		aW = G
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aV = int32(uint32(aU)>>24) & 31
	if 3 < uint32(aV) {
		aW = G
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aU & 16777215
	b8 = 0
	if aU < b8 {
		goto aR
	}
	b9 = b8 - aV
aS:
	aW = b9
z:
	m.G0 = ac + 16
	aX = aW
	goto y
aJ:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+201)))
	if dv&1 == 0 {
		goto m
	}
	goto aK
aL:
	b5 = b1
	goto aM
aN:
	aS = b5
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	aX = aS
	goto y
aQ:
	j = t
	k = r
	g = z
	n = i
	h = A
	goto b
aR:
	b9 = aV
	goto aS
k:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+224))
	if cf == 0 {
		goto aT
	}
	cg = 2
	H = 0
	dG = m.G0
	ae = dG - 16
	m.G0 = ae
	dH = Fn26248(m, cf, c, H, H, H, H, ae+12, base.I32_extend8_s(i), 1)
	a = m.M
	if dH < cg {
		af = H
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aZ = int32(uint32(aY)>>24) & 31
	if 3 < uint32(aZ) {
		af = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aY & 16777215
	ch = 0
	if aY < ch {
		goto aU
	}
	ci = ch - aZ
aV:
	af = ci
A:
	m.G0 = ae + 16
	if af == 2 {
		a0 = cg
		goto u
	}
	cj = af
	goto ak
af:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+201)))
	if dC&1 == 0 {
		goto k
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	if dF == 0 {
		a0 = 2
		goto u
	}
	j = t
	k = r
	g = z
	n = i
	h = A
	goto b
ai:
	ce = -1
	goto aj
aT:
	j = t
	k = r
	g = z
	n = i
	h = A
	goto b
aU:
	ci = aZ
	goto aV
al:
	j = t
	k = r
	g = z
	n = i
	h = A
	goto b
aH:
	j = t
	k = r
	g = z
	n = i
	h = A
	goto b
aI:
	j = t
	k = r
	g = z
	n = i
	h = A
	goto b
aC:
	j = 2
	k = ah
	g = ai
	n = ag
	h = aj
	goto b
aD:
	cm = 3
	goto aE
aF:
	cn = ah
	goto aG
am:
	if k <= 0 {
		Z = Z + 1
		t = j
		r = k
		z = g
		i = n
		A = h
		goto ac
	}
	goto an
ao:
	cq = base.I32_extend8_s(h)
	if 3 <= cq {
		goto aW
	}
	cr = 0
aX:
	dL = *(*int32)(unsafe.Add(a, uint32(cq<<2+cr)+uint32(_consts[89])))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dM
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(h)
	if a2 != 1 {
		goto aY
	}
	cs = 0
aZ:
	E = 4
	a3 = b + 20
	ct = cs
	goto ap
aW:
	cr = -120
	goto aX
aY:
	cs = D
	goto aZ
ar:
	dP = 27
	*(*uint8)(unsafe.Add(a, uint32(b+16+E))) = uint8(dP)
	dQ = 78
	*(*uint8)(unsafe.Add(a, uint32(a3)+1)) = uint8(dQ)
	T = E | 2
	goto l
aq:
	dO = 14
	*(*uint8)(unsafe.Add(a, uint32(b+16+E))) = uint8(dO)
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+58)) = uint8(cu)
	T = E | cu
	goto l
U:
	al = -1
	goto h
V:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(a4+cx-4))))
	if dZ&64512 != 55296 {
		al = ak
		goto h
	}
	goto W
X:
	be = am
	bf = an
	bg = I
	bh = a7
a0:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(d1)
	*(*int32)(unsafe.Add(a, uint32(bh))) = al
	bi = 1
	bj = bf - bi
	bk = bh + 4
	ap = bg + bi
	bl = be + bi
	if uint32(bf) < 2 {
		bm = bl
		bn = ap
		bo = bj
		bp = bk
		goto r
	}
	if uint32(ap) < uint32(q) {
		be = bl
		bf = bj
		bg = ap
		bh = bk
		goto a0
	}
	bm = bl
	bn = ap
	bo = bj
	bp = bk
	goto r
q:
	if uint32(q) <= uint32(I) {
		goto a1
	}
	a8 = am
	a9 = an
	ba = I
a2:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(d0)
	bb = 1
	bc = a9 - bb
	ao = ba + bb
	bd = a8 + bb
	if uint32(a9) < 2 {
		U = bd
		aq = ao
		B = bc
		goto i
	}
	if uint32(ao) < uint32(q) {
		a8 = bd
		a9 = bc
		ba = ao
		goto a2
	}
	U = bd
	aq = ao
	B = bc
	goto i
a1:
	U = am
	aq = I
	B = an
	goto i
Y:
	if f == 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+63)) = uint8(B)
	cA = f + 76
	cB = B & 7
	if cB == 0 {
		goto a3
	}
	bq = U
	cC = cB
	br = cA
a4:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(d2)
	bs = 1
	cD = br + bs
	cE = bq + bs
	cF = cC - bs
	if cF != 0 {
		bq = cE
		cC = cF
		br = cD
		goto a4
	}
	cG = cE
	cH = cD
	cI = B & -8
a5:
	if uint32(B) < 8 {
		goto B
	}
	u = cG
	cJ = cI + 8
	v = cH
a6:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(d3)
	cK = 1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cK))))
	*(*uint8)(unsafe.Add(a, uint32(v+cK))) = uint8(d4)
	cL = 2
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cL))))
	*(*uint8)(unsafe.Add(a, uint32(v+cL))) = uint8(d5)
	cM = 3
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cM))))
	*(*uint8)(unsafe.Add(a, uint32(v+cM))) = uint8(d6)
	cN = 4
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cN))))
	*(*uint8)(unsafe.Add(a, uint32(v+cN))) = uint8(d7)
	cO = 5
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cO))))
	*(*uint8)(unsafe.Add(a, uint32(v+cO))) = uint8(d8)
	cP = 6
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cP))))
	*(*uint8)(unsafe.Add(a, uint32(v+cP))) = uint8(d9)
	cQ = 7
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(u+cQ))))
	*(*uint8)(unsafe.Add(a, uint32(v+cQ))) = uint8(ea)
	ar = 8
	cR = cJ - ar
	if ar < cR {
		u = u + ar
		cJ = cR
		v = v + ar
		goto a6
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto Z
a3:
	cG = U
	cH = cA
	cI = B
	goto a5
K:
	bx = d + 2
	if uint32(q) < uint32(bx) {
		goto L
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ee)
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ef)
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if as == 0 {
		goto a7
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) < 65536 {
		goto a8
	}
	cU = -2
a9:
	cV = (C-eg)>>1 + cU
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + 8
	W = bx
	goto c
J:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ec)
	cS = d + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bw == 0 {
		W = cS
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = (C-ed)>>(uint(cT)%32) - cT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw + 4
	W = cS
	goto c
a7:
	W = bx
	goto c
a8:
	cU = -1
	goto a9
M:
	cX = -1
	goto N
P:
	bF = J
	bG = s
	bH = F
	bI = at
ba:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(ej)
	*(*int32)(unsafe.Add(a, uint32(bI))) = (C-eh)>>1 + cX
	bJ = 1
	bK = bG - bJ
	bL = bI + 4
	av = bH + bJ
	bM = bF + bJ
	if uint32(bG) < 2 {
		aw = bM
		ax = av
		ay = bK
		az = bL
		goto g
	}
	if uint32(av) < uint32(q) {
		bF = bM
		bG = bK
		bH = av
		bI = bL
		goto ba
	}
	aw = bM
	ax = av
	ay = bK
	az = bL
	goto g
o:
	if s <= 0 {
		goto bb
	}
	if uint32(q) <= uint32(F) {
		goto bc
	}
	bz = J
	bA = s
	bB = F
bd:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(ei)
	bC = 1
	bD = bA - bC
	au = bB + bC
	bE = bz + bC
	if uint32(bA) < 2 {
		K = bE
		V = au
		w = bD
		goto e
	}
	if uint32(au) < uint32(q) {
		bz = bE
		bA = bD
		bB = au
		goto bd
	}
	K = bE
	V = au
	w = bD
	goto e
O:
	aw = J
	ax = F
	ay = s
	az = at
	goto g
bb:
	K = J
	V = F
	w = s
	goto e
bc:
	K = J
	V = F
	w = s
	goto e
Q:
	if f == 0 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+63)) = uint8(w)
	cY = f + 76
	cZ = w & 7
	if cZ == 0 {
		goto be
	}
	bN = K
	c0 = cZ
	bO = cY
bf:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(ek)
	bP = 1
	c1 = bO + bP
	c2 = bN + bP
	c3 = c0 - bP
	if c3 != 0 {
		bN = c2
		c0 = c3
		bO = c1
		goto bf
	}
	c4 = c2
	c5 = c1
	c6 = w & -8
bg:
	if uint32(w) < 8 {
		goto C
	}
	x = c4
	c7 = c6 + 8
	y = c5
bh:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(el)
	c8 = 1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(x+c8))))
	*(*uint8)(unsafe.Add(a, uint32(y+c8))) = uint8(em)
	c9 = 2
	en = int32(*(*uint8)(unsafe.Add(a, uint32(x+c9))))
	*(*uint8)(unsafe.Add(a, uint32(y+c9))) = uint8(en)
	da = 3
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(x+da))))
	*(*uint8)(unsafe.Add(a, uint32(y+da))) = uint8(eo)
	db = 4
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(x+db))))
	*(*uint8)(unsafe.Add(a, uint32(y+db))) = uint8(ep)
	dc = 5
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(x+dc))))
	*(*uint8)(unsafe.Add(a, uint32(y+dc))) = uint8(eq)
	dd = 6
	er = int32(*(*uint8)(unsafe.Add(a, uint32(x+dd))))
	*(*uint8)(unsafe.Add(a, uint32(y+dd))) = uint8(er)
	de = 7
	es = int32(*(*uint8)(unsafe.Add(a, uint32(x+de))))
	*(*uint8)(unsafe.Add(a, uint32(y+de))) = uint8(es)
	aA = 8
	df = c7 - aA
	if aA < df {
		x = x + aA
		c7 = df
		y = y + aA
		goto bh
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto R
be:
	c4 = K
	c5 = cY
	c6 = w
	goto bg
}
func Fn26266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bi, c8, b, bj, c9, da, e, bk, as, db, dc, dd, de, g, bl, df int32
	var bm, bn, bo, d, f, bp, aa, bq, dg, dh, h, br, bs, bt, bu, bv int32
	var bw, bx, di, dj, dk, at, ab, dl, B, dm, dn, N, do, by, n, O int32
	var dp, au, dq, dr, bz, av, ds, dt, bA, aw, bB, du, ax, ay, az, ac int32
	var c, i, aA, bC, C, aB, dv, ad, dw, dx, ae, dy, dz, bD, dA, bE int32
	var bF, dB, bG, bH, aC, bI, bJ, bK, bL, bM, w, bN, P, dC, bO, x int32
	var dD, aD, dE, dF, aE, bP, dG, dH, aF, bQ, bR, bS, dI, D, aG, dJ int32
	var af, dK, dL, ag, dM, dN, bT, dO, bU, bV, dP, bW, bX, aH, bY, bZ int32
	var b0, b1, b2, y, dQ, Q, dR, aI, dS, dT, b3, aJ, dU, dV, b4, aK int32
	var b5, b6, dW, dX, b7, u, ah, dY, E, dZ, d0, R, d1, b8, o, S int32
	var d2, aL, d3, d4, b9, aM, d5, d6, ca, aN, cb, d7, ai, aj, j, ak int32
	var d8, F, d9, ea, T, eb, cc, p, U, ec, aO, ed, ee, cd, aP, ef int32
	var eg, ce, aQ, cf, eh, aR, G, k, al, ei, H, ej, ek, V, el, cg int32
	var q, W, em, aS, en, eo, ch, aT, ep, eq, ci, aU, cj, er, aV, am int32
	var ck, an, aW, aX, aY, aZ, es, et, v, ao, eu, I, ev, ew, X, ex int32
	var cl, r, Y, ey, a0, ez, eA, cm, a1, eB, eC, cn, a2, co, eD, a3 int32
	var J, cp, cq, K, a4, eE, ap, eF, eG, aq, eH, eI, cr, eJ, cs, ct int32
	var eK, cu, cv, a5, cw, cx, cy, cz, cA, z, cB, Z, eL, a6, eM, eN int32
	var cC, a7, eO, eP, cD, a8, cE, eQ, L, eR, cF, cG, cH, cI, cJ, l int32
	var eS, cK, eT, ar, a9, ba, eU, bb, cL, eV, bc, cM, bd, A, cN, cO int32
	var cP, be, bf, cQ, eW, bg, cR, cS, cT, cU, cV, cW, s, t, cX, eX int32
	var cY, eY, cZ, eZ, c0, e0, c1, e1, c2, e2, c3, e3, c4, e4, bh, c5 int32
	var c6, e5 int32
	var c7 int64
	bi = 0
	c8 = m.G0
	b = c8 - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c9) <= uint32(bj) {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(da)+8))
	bk = bj
	as = bi
ag:
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < db {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dd) <= uint32(dc) {
		goto ah
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(g)
	if g&65408 == 128 {
		goto ai
	}
	bm = g - 128
	if uint32(bm&65535) < 65440 {
		bn = bm
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(g)
	l = 1
a:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eS + 2
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cK) < uint32(eT) {
		goto aj
	}
	bd = b + 21
	A = l
ak:
	if A <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(cN)+63)) = uint8(A)
	cO = cN + 76
	cP = A & 7
	if cP == 0 {
		goto al
	}
	be = bd
	bf = cO
	cQ = cP
am:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(eW)
	bg = 1
	cR = bf + bg
	cS = be + bg
	cT = cQ - bg
	if cT != 0 {
		be = cS
		bf = cR
		cQ = cT
		goto am
	}
	cU = cS
	cV = cR
	cW = A & -8
an:
	if uint32(A) < 8 {
		goto b
	}
	s = cU
	t = cV
	cX = cW
ao:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(eX)
	cY = 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(s+cY))))
	*(*uint8)(unsafe.Add(a, uint32(t+cY))) = uint8(eY)
	cZ = 2
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+cZ))))
	*(*uint8)(unsafe.Add(a, uint32(t+cZ))) = uint8(eZ)
	c0 = 3
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c0))))
	*(*uint8)(unsafe.Add(a, uint32(t+c0))) = uint8(e0)
	c1 = 4
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c1))))
	*(*uint8)(unsafe.Add(a, uint32(t+c1))) = uint8(e1)
	c2 = 5
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c2))))
	*(*uint8)(unsafe.Add(a, uint32(t+c2))) = uint8(e2)
	c3 = 6
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c3))))
	*(*uint8)(unsafe.Add(a, uint32(t+c3))) = uint8(e3)
	c4 = 7
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+c4))))
	*(*uint8)(unsafe.Add(a, uint32(t+c4))) = uint8(e4)
	bh = 8
	c5 = cX - bh
	if c5 != 0 {
		s = s + bh
		t = t + bh
		cX = c5
		goto ao
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(de)
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c6) < uint32(e5) {
		bk = c6
		as = as + 1
		goto ag
	}
l:
	m.G0 = b + 32
	return
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto l
t:
	bo = b + 21
	d = g & 65535
	if 25 < uint32(d) {
		f = bo
		goto u
	}
	if int32(1)<<(uint(d)%32)&33564161 == 0 {
		f = bo
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(g)
	f = b + 22
u:
	if uint32(d) < 26 {
		goto ap
	}
aq:
	aa = 24289114
ar:
	bq = aa + 6
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aa+8))))
	if uint32(dg) < uint32(d) {
		aa = bq
		goto ar
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if uint32(d) < uint32(dh) {
		goto v
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(aa+10))))
	switch h - 15 {
	case 0:
		goto as
	default:
	case 5:
		goto v
	}
	if 19 < uint32(h) {
		c = f
		i = h
		goto at
	}
	ab = 0
	dl = m.G0
	B = dl - 16
	m.G0 = B
	dm = *(*int32)(unsafe.Add(a, uint32(e+h<<2)))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	N = Fn26358(m, dm, dn, B+12, ab)
	a = m.M
	if ab < N {
		goto au
	}
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(du)
	ax = ab
w:
	m.G0 = B + 16
	ay = f
	az = h
	ac = ax
x:
	if ac != 0 {
		l = ac
		goto a
	}
	c = ay
	i = az
at:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if aA == 1 {
		goto m
	}
	if base.B2i32(i == 128)&base.B2i32(uint32(aA) < 16) != 0 {
		goto n
	}
	switch i - 129 {
	case 0:
		goto av
	case 1:
		goto n
	default:
	}
m:
	aj = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if j == aj {
		G = aj
		goto o
	}
	if base.B2i32(i == 128)&base.B2i32(uint32(j) < 16) != 0 {
		goto p
	}
	switch i - 129 {
	case 0:
		goto aw
	case 1:
		goto p
	default:
		G = aj
	}
o:
	if G != 0 {
		am = G
		goto y
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if k == 0 {
		am = G
		goto y
	}
	if base.B2i32(i == 128)&base.B2i32(uint32(k) < 16) != 0 {
		goto z
	}
	if i == 130 {
		goto z
	}
	if base.B2i32(i == 129)&base.B2i32(15 < uint32(k)) == 0 {
		goto ax
	}
z:
	al = 0
	ei = m.G0
	H = ei - 16
	m.G0 = H
	ej = *(*int32)(unsafe.Add(a, uint32(e+k<<2)))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	V = Fn26358(m, ej, ek, H+12, al)
	a = m.M
	if al < V {
		goto ay
	}
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(k+b))) = uint8(er)
	aV = al
A:
	m.G0 = H + 16
	am = aV
y:
	if am != 0 {
		l = am
		goto a
	}
ax:
	if uint32((i+127)&255) < 2 {
		goto az
	}
	ck = 11
aA:
	if i != 129 {
		goto aB
	}
	an = 16
aC:
	aW = e + an<<2
	aX = b + an
	aY = an
aD:
	aZ = 0
	es = *(*int32)(unsafe.Add(a, uint32(aW)))
	if es == aZ {
		J = aZ
		goto B
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if et != 0 {
		J = aZ
		goto B
	}
	v = aY & 255
	ao = 0
	eu = m.G0
	I = eu - 16
	m.G0 = I
	ev = *(*int32)(unsafe.Add(a, uint32(e+v<<2)))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	X = Fn26358(m, ev, ew, I+12, ao)
	a = m.M
	if ao < X {
		goto aE
	}
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(v+b))) = uint8(eD)
	a3 = ao
C:
	m.G0 = I + 16
	J = a3
B:
	if J == 0 {
		goto aF
	}
aG:
	if i == 129 {
		L = J
		goto c
	}
	if J != 0 {
		L = J
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = b + 28
	if 65536 <= d {
		goto aH
	}
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(K)+52))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+200)))
	switch eF {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
		cA = -1
	}
aL:
	z = cA
q:
	if 0 < z {
		goto aM
	}
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(eQ)
	L = 0
c:
	if L != 0 {
		l = L
		goto a
	}
	eR = 20
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eR)
	cF = 255
	cG = int32(uint32(g)>>8) & cF
	cH = g & cF
	if cH != 0 {
		goto aN
	}
	cI = cG
aO:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cI)
	if cH != 0 {
		goto aP
	}
	cJ = -10
aQ:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cJ)
	l = c - b - 18
	goto a
ai:
	bl = g & 255
	switch bl - 167 {
	case 0, 1, 9, 10, 13, 15, 48:
		goto D
	case 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47:
		goto aR
	default:
	}
	if bl == 247 {
		goto D
	}
aR:
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+81)) = uint8(df)
D:
	bn = g - 128
	goto t
ap:
	bp = 1
	if int32(base.Ui32(int32(33564161))>>(uint(d)%32))&bp != 0 {
		l = bp
		goto a
	}
	goto aq
as:
	if uint32(d) <= 31 {
		goto aS
	}
	if 32 < uint32(bn&65535) {
		at = f
		goto aT
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(g)
	dk = 15
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dk)
aU:
	at = f + 2
aT:
	ay = at
	az = 15
	ac = at - (b + 21)
	goto x
v:
	br = 20
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(br)
	bs = 255
	bt = int32(uint32(g)>>8) & bs
	bu = g & bs
	if bu != 0 {
		goto aV
	}
	bv = bt
aW:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bv)
	if bu != 0 {
		goto aX
	}
	bw = -10
aY:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bw)
	bx = f + 3
	ay = bx
	az = br
	ac = bx - (b + 21)
	goto x
aV:
	bv = g
	goto aW
aX:
	bw = bt
	goto aY
aS:
	di = 15
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(di)
	dj = g | 32
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(dj)
	goto aU
au:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(h)
	if h == 0 {
		n = f
		goto d
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if do == h {
		n = f
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(h)
	by = f + 1
	if uint32(h) < 16 {
		n = by
		goto d
	}
	if N != 1 {
		n = by
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(h)
	n = f + 2
d:
	O = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if N == 1 {
		goto aZ
	}
a0:
	switch N - 1 {
	case 0:
		bA = O
		aw = n
		goto E
	case 1:
		bz = O
		av = n
		goto F
	case 2:
		au = n
		goto G
	case 3:
		goto a1
	default:
		bB = n
	}
a2:
	ax = bB - f
	goto w
aZ:
	if O&(int32(224)<<(uint(N<<3-8)%32)) == 0 {
		ax = ab
		goto w
	}
	goto a0
E:
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bA)
	bB = aw + 1
	goto a2
F:
	ds = int32(uint32(bz) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bA = dt
	aw = av + 1
	goto E
G:
	dq = int32(uint32(O) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bz = dr
	av = au + 1
	goto F
a1:
	dp = int32(uint32(O) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dp)
	au = n + 1
	goto G
n:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	if uint32(bC) <= 15 {
		goto a3
	}
	b7 = bC
a4:
	u = b7 & 255
	ah = 0
	dY = m.G0
	E = dY - 16
	m.G0 = E
	dZ = *(*int32)(unsafe.Add(a, uint32(e+u<<2)))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	R = Fn26358(m, dZ, d0, E+12, ah)
	a = m.M
	if ah < R {
		goto a5
	}
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(u+b))) = uint8(d7)
	ai = ah
H:
	m.G0 = E + 16
	if ai != 0 {
		l = ai
		goto a
	}
	goto m
av:
	if uint32(aA) < 16 {
		goto m
	}
	goto n
a3:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = b + 28
	if 65536 <= d {
		goto a6
	}
a7:
	ad = *(*int32)(unsafe.Add(a, uint32(C)+52))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+200)))
	switch dw {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
		bM = -1
	}
ba:
	w = bM
r:
	if 0 < w {
		goto bb
	}
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dI)
I:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = b + 28
	if 65536 <= d {
		goto bc
	}
bd:
	af = *(*int32)(unsafe.Add(a, uint32(D)+52))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+200)))
	switch dK {
	case 0:
		goto be
	case 1:
		goto bf
	default:
		b2 = -1
	}
bg:
	y = b2
s:
	if 0 < y {
		goto bh
	}
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dW)
J:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	b7 = dX
	goto a4
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+224))
	if bJ == 0 {
		goto bi
	}
	bK = Fn26249(m, bJ, d, aB, 0)
	a = m.M
	bL = bK >> 31
	bM = bK ^ bL - bL
	goto ba
a6:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+201)))
	if dv&1 == 0 {
		goto e
	}
	goto a7
a9:
	dA = *(*int32)(unsafe.Add(a, uint32(C)+188))
	bE = 2
	bF = 1
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ad+d>>10<<(uint(bF)%32)))))
	bG = *(*int32)(unsafe.Add(a, uint32(ad+int32(uint32(d)>>(uint(bE)%32))&252+dB<<(uint(bE)%32))))
	bH = d & 15
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(dA+bG<<5&2097120+bH<<(uint(bF)%32)))))
	if int32(uint32(bG)>>(uint(bH)%32))&65536 == 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if uint32(aC) < 256 {
		goto bl
	}
	bI = 2
bm:
	w = bI
	goto r
a8:
	dx = *(*int32)(unsafe.Add(a, uint32(C)+188))
	ae = 1
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ad+d>>10<<(uint(ae)%32)))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(ad+int32(uint32(d)>>3)&126+dy<<(uint(ae)%32)))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(dx+d&15<<(uint(ae)%32)+dz<<(uint(ae)%32)))))
	if uint32(bD&65535) < 3072 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bD & 255
	w = 1
	goto r
bj:
	if uint32(d-57344) < 6400 {
		goto bn
	}
	if 131071 < uint32(d-983040) {
		goto e
	}
bn:
	if aC == 0 {
		goto e
	}
	goto bk
bl:
	bI = 1
	goto bm
bi:
	w = 0
	goto r
bb:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bN)
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if dC != bN {
		goto bo
	}
	x = c
bp:
	if w == 1 {
		goto bq
	}
br:
	switch w - 1 {
	case 0:
		aF = x
		bQ = P
		goto K
	case 1:
		aE = x
		bP = P
		goto L
	case 2:
		aD = x
		goto M
	case 3:
		goto bs
	default:
		bR = x
	}
bt:
	bS = bR - c
	if bS == 0 {
		goto I
	}
	l = bS
	goto a
bo:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bO)
	x = c + bO
	goto bp
bq:
	if P&(int32(224)<<(uint(w<<3-8)%32)) == 0 {
		goto I
	}
	goto br
K:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bQ)
	bR = aF + 1
	goto bt
L:
	dG = int32(uint32(bP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = aE + 1
	bQ = dH
	goto K
M:
	dE = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aE = aD + 1
	bP = dF
	goto L
bs:
	dD = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(dD)
	aD = x + 1
	goto M
f:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+224))
	if bZ == 0 {
		goto bu
	}
	b0 = Fn26249(m, bZ, d, aG, 0)
	a = m.M
	b1 = b0 >> 31
	b2 = b0 ^ b1 - b1
	goto bg
bc:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+201)))
	if dJ&1 == 0 {
		goto f
	}
	goto bd
bf:
	dO = *(*int32)(unsafe.Add(a, uint32(D)+188))
	bU = 2
	bV = 1
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(af+d>>10<<(uint(bV)%32)))))
	bW = *(*int32)(unsafe.Add(a, uint32(af+int32(uint32(d)>>(uint(bU)%32))&252+dP<<(uint(bU)%32))))
	bX = d & 15
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(dO+bW<<5&2097120+bX<<(uint(bV)%32)))))
	if int32(uint32(bW)>>(uint(bX)%32))&65536 == 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if uint32(aH) < 256 {
		goto bx
	}
	bY = 2
by:
	y = bY
	goto s
be:
	dL = *(*int32)(unsafe.Add(a, uint32(D)+188))
	ag = 1
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(af+d>>10<<(uint(ag)%32)))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(af+int32(uint32(d)>>3)&126+dM<<(uint(ag)%32)))))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(dL+d&15<<(uint(ag)%32)+dN<<(uint(ag)%32)))))
	if uint32(bT&65535) < 3072 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bT & 255
	y = 1
	goto s
bv:
	if uint32(d-57344) < 6400 {
		goto bz
	}
	if 131071 < uint32(d-983040) {
		goto f
	}
bz:
	if aH == 0 {
		goto f
	}
	goto bw
bx:
	bY = 1
	goto by
bu:
	y = 0
	goto s
bh:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(dQ)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 1 {
		goto bA
	}
bB:
	switch y - 1 {
	case 0:
		b4 = Q
		aK = c
		goto N
	case 1:
		b3 = Q
		aJ = c
		goto O
	case 2:
		aI = c
		goto P
	case 3:
		goto bC
	default:
		b5 = c
	}
bD:
	b6 = b5 - c
	if b6 == 0 {
		goto J
	}
	l = b6
	goto a
bA:
	if Q&(int32(224)<<(uint(y<<3-8)%32)) == 0 {
		goto J
	}
	goto bB
N:
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(b4)
	b5 = aK + 1
	goto bD
O:
	dU = int32(uint32(b3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b4 = dV
	aK = aJ + 1
	goto N
P:
	dS = int32(uint32(Q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b3 = dT
	aJ = aI + 1
	goto O
bC:
	dR = int32(uint32(Q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dR)
	aI = c + 1
	goto P
a5:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(u)
	if u == 0 {
		o = c
		goto g
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if d1 == u {
		o = c
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u)
	b8 = c + 1
	if uint32(u) < 16 {
		o = b8
		goto g
	}
	if R != 1 {
		o = b8
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(u)
	o = c + 2
g:
	S = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if R == 1 {
		goto bE
	}
bF:
	switch R - 1 {
	case 0:
		ca = S
		aN = o
		goto Q
	case 1:
		b9 = S
		aM = o
		goto R
	case 2:
		aL = o
		goto S
	case 3:
		goto bG
	default:
		cb = o
	}
bH:
	ai = cb - c
	goto H
bE:
	if S&(int32(224)<<(uint(R<<3-8)%32)) == 0 {
		ai = ah
		goto H
	}
	goto bF
Q:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ca)
	cb = aN + 1
	goto bH
R:
	d5 = int32(uint32(b9) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ca = d6
	aN = aM + 1
	goto Q
S:
	d3 = int32(uint32(S) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b9 = d4
	aM = aL + 1
	goto R
bG:
	d2 = int32(uint32(S) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d2)
	aL = o + 1
	goto S
p:
	ak = 0
	d8 = m.G0
	F = d8 - 16
	m.G0 = F
	d9 = *(*int32)(unsafe.Add(a, uint32(e+j<<2)))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	T = Fn26358(m, d9, ea, F+12, ak)
	a = m.M
	if ak < T {
		goto bI
	}
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(j+b))) = uint8(eh)
	aR = ak
T:
	m.G0 = F + 16
	G = aR
	goto o
aw:
	if uint32(j) < 16 {
		G = aj
		goto o
	}
	goto p
bI:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(j)
	if j == 0 {
		p = c
		goto h
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if eb == j {
		p = c
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	cc = c + 1
	if uint32(j) < 16 {
		p = cc
		goto h
	}
	if T != 1 {
		p = cc
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	p = c + 2
h:
	U = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if T == 1 {
		goto bJ
	}
bK:
	switch T - 1 {
	case 0:
		ce = U
		aQ = p
		goto U
	case 1:
		cd = U
		aP = p
		goto V
	case 2:
		aO = p
		goto W
	case 3:
		goto bL
	default:
		cf = p
	}
bM:
	aR = cf - c
	goto T
bJ:
	if U&(int32(224)<<(uint(T<<3-8)%32)) == 0 {
		aR = ak
		goto T
	}
	goto bK
U:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ce)
	cf = aQ + 1
	goto bM
V:
	ef = int32(uint32(cd) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ce = eg
	aQ = aP + 1
	goto U
W:
	ed = int32(uint32(U) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cd = ee
	aP = aO + 1
	goto V
bL:
	ec = int32(uint32(U) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ec)
	aO = p + 1
	goto W
ay:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(k)
	if k == 0 {
		q = c
		goto i
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if el == k {
		q = c
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	cg = c + 1
	if uint32(k) < 16 {
		q = cg
		goto i
	}
	if V != 1 {
		q = cg
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(k)
	q = c + 2
i:
	W = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if V == 1 {
		goto bN
	}
bO:
	switch V - 1 {
	case 0:
		ci = W
		aU = q
		goto X
	case 1:
		ch = W
		aT = q
		goto Y
	case 2:
		aS = q
		goto Z
	case 3:
		goto bP
	default:
		cj = q
	}
bQ:
	aV = cj - c
	goto A
bN:
	if W&(int32(224)<<(uint(V<<3-8)%32)) == 0 {
		aV = al
		goto A
	}
	goto bO
X:
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(ci)
	cj = aU + 1
	goto bQ
Y:
	ep = int32(uint32(ch) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ci = eq
	aU = aT + 1
	goto X
Z:
	en = int32(uint32(W) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(en)
	eo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ch = eo
	aT = aS + 1
	goto Y
bP:
	em = int32(uint32(W) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(em)
	aS = q + 1
	goto Z
az:
	ck = 19
	goto aA
aB:
	an = 1
	goto aC
aE:
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(v)
	if v == 0 {
		r = c
		goto j
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if ex == v {
		r = c
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	cl = c + 1
	if uint32(v) < 16 {
		r = cl
		goto j
	}
	if X != 1 {
		r = cl
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(v)
	r = c + 2
j:
	Y = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if X == 1 {
		goto bR
	}
bS:
	switch X - 1 {
	case 0:
		cn = Y
		a2 = r
		goto aa
	case 1:
		cm = Y
		a1 = r
		goto ab
	case 2:
		a0 = r
		goto ac
	case 3:
		goto bT
	default:
		co = r
	}
bU:
	a3 = co - c
	goto C
bR:
	if Y&(int32(224)<<(uint(X<<3-8)%32)) == 0 {
		a3 = ao
		goto C
	}
	goto bS
aa:
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(cn)
	co = a2 + 1
	goto bU
ab:
	eB = int32(uint32(cm) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cn = eC
	a2 = a1 + 1
	goto aa
ac:
	ez = int32(uint32(Y) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cm = eA
	a1 = a0 + 1
	goto ab
bT:
	ey = int32(uint32(Y) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ey)
	a0 = r + 1
	goto ac
aF:
	cp = 1
	cq = aY + cp
	if uint32(cq&255) <= uint32(ck) {
		aW = aW + 4
		aX = aX + cp
		aY = cq
		goto aD
	}
	goto aG
k:
	cx = *(*int32)(unsafe.Add(a, uint32(K)+224))
	if cx == 0 {
		goto bV
	}
	cy = Fn26249(m, cx, d, a4, 0)
	a = m.M
	cz = cy >> 31
	cA = cy ^ cz - cz
	goto aL
aH:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+201)))
	if eE&1 == 0 {
		goto k
	}
	goto aI
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+188))
	cs = 2
	ct = 1
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ap+d>>10<<(uint(ct)%32)))))
	cu = *(*int32)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>(uint(cs)%32))&252+eK<<(uint(cs)%32))))
	cv = d & 15
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(eJ+cu<<5&2097120+cv<<(uint(ct)%32)))))
	if int32(uint32(cu)>>(uint(cv)%32))&65536 == 0 {
		goto bW
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	if uint32(a5) < 256 {
		goto bY
	}
	cw = 2
bZ:
	z = cw
	goto q
aJ:
	eG = *(*int32)(unsafe.Add(a, uint32(K)+188))
	aq = 1
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(ap+d>>10<<(uint(aq)%32)))))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(ap+int32(uint32(d)>>3)&126+eH<<(uint(aq)%32)))))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(eG+d&15<<(uint(aq)%32)+eI<<(uint(aq)%32)))))
	if uint32(cr&65535) < 3072 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cr & 255
	z = 1
	goto q
bW:
	if uint32(d-57344) < 6400 {
		goto b0
	}
	if 131071 < uint32(d-983040) {
		goto k
	}
b0:
	if a5 == 0 {
		goto k
	}
	goto bX
bY:
	cw = 1
	goto bZ
bV:
	z = 0
	goto q
aM:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(cB)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == 1 {
		goto b1
	}
b2:
	switch z - 1 {
	case 0:
		cD = Z
		a8 = c
		goto ad
	case 1:
		cC = Z
		a7 = c
		goto ae
	case 2:
		a6 = c
		goto af
	case 3:
		goto b3
	default:
		cE = c
	}
b4:
	L = cE - c
	goto c
b1:
	if Z&(int32(224)<<(uint(z<<3-8)%32)) == 0 {
		L = cB
		goto c
	}
	goto b2
ad:
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cD)
	cE = a8 + 1
	goto b4
ae:
	eO = int32(uint32(cC) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(eO)
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cD = eP
	a8 = a7 + 1
	goto ad
af:
	eM = int32(uint32(Z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cC = eN
	a7 = a6 + 1
	goto ae
b3:
	eL = int32(uint32(Z) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eL)
	a6 = c + 1
	goto af
aN:
	cI = g
	goto aO
aP:
	cJ = cG
	goto aQ
aj:
	if l == 0 {
		goto b
	}
	ar = b + 21
	a9 = cK
	ba = 1 - l
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9 + 1
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(eU)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bb != 0 {
		goto b6
	}
b7:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cL) < uint32(eV) {
		goto b8
	}
	bd = ar + 1
	A = 0 - ba
	goto ak
b6:
	*(*int32)(unsafe.Add(a, uint32(bb))) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bb + 4
	goto b7
b8:
	bc = 1
	cM = ba + bc
	if cM == bc {
		goto b
	}
	ar = ar + bc
	a9 = cL
	ba = cM
	goto b5
al:
	cU = bd
	cV = cO
	cW = A
	goto an
}
func Fn27506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c9, b, a6, r, a7, a8, aw, a9, ax, ba, bb, bc, bd, ay, az, aA int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, aB, aC, ap, i, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, aD, aE, f, g, I, aF, dk, dl int32
	var aG, J, dm, aH, dn, aq, do, K, bu, dp, dq, dr, L, ds, bv, dt int32
	var bw, du, N, bx, dv, dw, dx, O, dy, dz, dA, P, dB, dC, dD, Q int32
	var dE, dF, dG, R, dH, dI, dJ, ar, dK, dL, dM, dN, dO, by, aI, bz int32
	var aJ, bA, aK, bB, aL, bC, aM, bD, aN, bE, aO, bF, aP, bG, aQ, bH int32
	var aR, d, e, c, h, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, S int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, bS, bT, bU, bV, aS, bW, aT, bX, bY, bZ, b0, aU int32
	var aV, j, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var s, aW, t, E, F, k, w, l, x, as, n, aX, at, T, U, aY int64
	var cf, y, cg, z, ch, V, ci, W, cj, ck, X, d9, cl, aZ, a0, cm int64
	var cn, co, cp, cq, cr, cs, ea, ct, cu, Y, eb, cv, cw, ec, cx, cy int64
	var cz, ed, cA, cB, cC, ee, ef, cD, cE, eg, cF, cG, eh, ei, u, a1 int64
	var v, G, H, o, A, p, B, au, q, a2, av, Z, aa, a3, cH, C int64
	var cI, D, cJ, ab, cK, ac, cL, cM, ad, ej, cN, a4, a5, cO, cP, cQ int64
	var cR, cS, cT, cU, ek, cV, cW, ae, el, cX, cY, em, cZ, c0, c1, en int64
	var c2, c3, c4, eo, ep, c5, c6, eq, c7, c8, er, es int64
	c9 = m.G0
	b = c9 - 624
	m.G0 = b
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	r = 1
	s = base.I64_extend_i32_s(a6 << (uint(r) % 32))
	aW = base.I64_extend_i32_s(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	t = base.I64_extend_i32_s(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	E = base.I64_extend_i32_s(a8 << (uint(r) % 32))
	aw = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	F = base.I64_extend_i32_s(aw << (uint(r) % 32))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = base.I64_extend_i32_s(a9 << (uint(r) % 32))
	ax = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	w = base.I64_extend_i32_s(ax)
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = base.I64_extend_i32_s(ba << (uint(r) % 32))
	bb = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	bc = 19
	x = base.I64_extend_i32_s(bb * bc)
	as = base.I64_extend_i32_s(bb)
	bd = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ay = 38
	n = base.I64_extend_i32_s(bd * ay)
	az = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aX = base.I64_extend_i32_s(az << (uint(r) % 32))
	at = base.I64_extend_i32_s(aw)
	T = base.I64_extend_i32_s(a8)
	U = base.I64_extend_i32_s(az * ay)
	aY = base.I64_extend_i32_s(az)
	cf = k*s + T*T + l*t + U*aY + x*base.I64_extend_i32_s(ax<<(uint(r)%32)) + n*F
	y = 33554432
	cg = cf + y
	z = 26
	ch = k*t + E*aW + at*l + x*aX + n*w + cg>>(uint(z)%64)
	V = 16777216
	ci = ch + V
	W = 25
	cj = s*aW + t*E + F*k + w*l + x*as + n*aX + ci>>(uint(W)%64)
	ck = cj + y
	X = 4227858432
	d9 = cj - ck&X
	*(*uint32)(unsafe.Add(a, uint32(b+504))) = uint32(d9)
	cl = base.I64_extend_i32_s(a9)
	aZ = base.I64_extend_i32_s(ax * bc)
	a0 = base.I64_extend_i32_s(a7 << (uint(r) % 32))
	cm = base.I64_extend_i32_s(ba)
	cn = base.I64_extend_i32_s(aw*ay)*at + cm*cm + aZ*a0 + s*U + x*E + k*n
	co = cn + y
	cp = F*aZ + l*cl + t*U + x*s + n*T + co>>(uint(z)%64)
	cq = cp + V
	cr = l*T + k*cl + aZ*w + F*U + x*a0 + n*s + cq>>(uint(W)%64)
	cs = cr + y
	ea = cr - cs&X
	*(*uint32)(unsafe.Add(a, uint32(b+488))) = uint32(ea)
	ct = E*at + t*s + k*w + l*aY + n*as + ck>>(uint(z)%64)
	cu = ct + V
	Y = 4261412864
	eb = ct - cu&Y
	*(*uint32)(unsafe.Add(a, uint32(b+508))) = uint32(eb)
	cv = l*aW + k*T + w*U + x*F + n*t + cs>>(uint(z)%64)
	cw = cv + V
	ec = cv - cw&Y
	*(*uint32)(unsafe.Add(a, uint32(b+492))) = uint32(ec)
	cx = base.I64_extend_i32_s(bd)
	cy = w*E + t*t + s*F + k*aX + l*as + n*cx + cu>>(uint(W)%64)
	cz = cy + y
	ed = cy - cz&X
	*(*uint32)(unsafe.Add(a, uint32(b+512))) = uint32(ed)
	cA = -67108864
	cB = cf - cg&cA + cw>>(uint(W)%64)
	cC = cB + y
	ee = ch - ci&Y + int64(uint64(cC)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+500))) = uint32(ee)
	ef = cB - cC&X
	*(*uint32)(unsafe.Add(a, uint32(b+496))) = uint32(ef)
	cD = s*w + at*a0 + E*aY + k*as + l*cx + cz>>(uint(z)%64)
	cE = cD + V
	eg = cD - cE&Y
	*(*uint32)(unsafe.Add(a, uint32(b+516))) = uint32(eg)
	cF = cn - co&cA + cE>>(uint(W)%64)*19
	cG = cF + y
	eh = cp - cq&Y + int64(uint64(cG)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+484))) = uint32(eh)
	ei = cF - cG&X
	*(*uint32)(unsafe.Add(a, uint32(b+480))) = uint32(ei)
	aA = b + 480
	Fn27483(m, aA, 24424928, aA)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+480))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ao + aB
	aC = b + 240
	Fn27483(m, aC, aC, 24457264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = af - 12055116
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ag - 18696448
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ah - 3247719
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ai - 6275908
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = aj - 8787816
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ak + 114729
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = al + 6949391
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = am - 15372611
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = an + 13857413
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ao - 10913610
	ap = b + 192
	Fn27483(m, ap, aA, 24424880)
	a = m.M
	i = 0
	da = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i - da
	db = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i - db
	dc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i - dc
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = i - dd
	de = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i - de
	df = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i - df
	dg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i - dg
	dh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i - dh
	di = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i - di
	dj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dj ^ -1
	Fn27483(m, ap, ap, b+432)
	a = m.M
	be = b + 384
	bf = Fn27503(m, be, aC, ap)
	a = m.M
	bg = b + 336
	Fn27483(m, bg, be, l1)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b+368)))
	bi = *(*int32)(unsafe.Add(a, uint32(b+364)))
	bj = 24
	bk = *(*int32)(unsafe.Add(a, uint32(b+360)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+356)))
	bm = 16
	bn = *(*int32)(unsafe.Add(a, uint32(b+352)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+348)))
	bp = 8
	bq = *(*int32)(unsafe.Add(a, uint32(b+344)))
	br = 4
	bs = *(*int32)(unsafe.Add(a, uint32(b+340)))
	bt = *(*int32)(unsafe.Add(a, uint32(bg)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+372)))
	aE = 19
	f = 25
	g = 26
	I = ((bh+(bi+(bk+(bl+(bn+(bo+(bq+(bs+(bt+int32(uint32(aD*aE+16777216)>>(uint(f)%32)))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32)+aD)>>(uint(f)%32)*aE + bt
	*(*uint8)(unsafe.Add(a, uint32(b+576))) = uint8(I)
	aF = 2
	dk = int32(uint32(I) >> (uint(bm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+578))) = uint8(dk)
	dl = int32(uint32(I) >> (uint(bp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+577))) = uint8(dl)
	aG = 5
	J = bs + I>>(uint(g)%32)
	dm = int32(uint32(J) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b+581))) = uint8(dm)
	aH = 6
	dn = int32(uint32(J) >> (uint(aH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+580))) = uint8(dn)
	aq = 3
	do = int32(uint32(I)>>(uint(bj)%32))&aq | J<<(uint(aF)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+579))) = uint8(do)
	K = bq + J>>(uint(f)%32)
	bu = 13
	dp = int32(uint32(K) >> (uint(bu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+584))) = uint8(dp)
	dq = int32(uint32(K) >> (uint(aG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+583))) = uint8(dq)
	dr = K<<(uint(aq)%32) | int32(uint32(J&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b+582))) = uint8(dr)
	L = bo + K>>(uint(g)%32)
	ds = int32(uint32(L) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b+587))) = uint8(ds)
	bv = 10
	dt = int32(uint32(L) >> (uint(aq) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+586))) = uint8(dt)
	bw = 21
	du = L<<(uint(aG)%32) | int32(uint32(K&65011712)>>(uint(bw)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+585))) = uint8(du)
	N = bn + L>>(uint(f)%32)
	bx = 18
	dv = int32(uint32(N) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+591))) = uint8(dv)
	dw = int32(uint32(N) >> (uint(bv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+590))) = uint8(dw)
	dx = int32(uint32(N) >> (uint(aF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+589))) = uint8(dx)
	O = bl + N>>(uint(g)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+592))) = uint8(O)
	dy = N<<(uint(aH)%32) | int32(uint32(L&33030144)>>(uint(aE)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+588))) = uint8(dy)
	dz = int32(uint32(O) >> (uint(bm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+594))) = uint8(dz)
	dA = int32(uint32(O) >> (uint(bp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+593))) = uint8(dA)
	P = bk + O>>(uint(f)%32)
	dB = int32(uint32(P) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b+597))) = uint8(dB)
	dC = int32(uint32(P) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b+596))) = uint8(dC)
	dD = int32(uint32(O)>>(uint(bj)%32))&aB | P<<(uint(aB)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+595))) = uint8(dD)
	Q = bi + P>>(uint(g)%32)
	dE = int32(uint32(Q) >> (uint(bu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+600))) = uint8(dE)
	dF = int32(uint32(Q) >> (uint(aG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+599))) = uint8(dF)
	dG = Q<<(uint(aq)%32) | int32(uint32(P&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b+598))) = uint8(dG)
	R = bh + Q>>(uint(f)%32)
	dH = int32(uint32(R) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+603))) = uint8(dH)
	dI = int32(uint32(R) >> (uint(br) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+602))) = uint8(dI)
	dJ = R<<(uint(br)%32) | int32(uint32(Q&31457280)>>(uint(bw)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+601))) = uint8(dJ)
	ar = aD + R>>(uint(g)%32)
	dK = int32(uint32(ar) >> (uint(bv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+606))) = uint8(dK)
	dL = int32(uint32(ar) >> (uint(aF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+605))) = uint8(dL)
	dM = int32(uint32(ar&33292288) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+607))) = uint8(dM)
	dN = ar<<(uint(aH)%32) | int32(uint32(R&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+604))) = uint8(dN)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+420))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+364))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+404))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+356))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+400))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+396))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+344))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+388))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+336))
	d = 1
	e = bf - d
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = af & e
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = e & ag
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = e & ah
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = e & ai
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = e & aj
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = e & ak
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = e & al
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = e & am
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = e & an
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ao | (c - bf)
	h = c - dO&d
	bI = bH ^ (bH^(c-(aR^h&(aR^(c-aR)))))&e
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bI
	bJ = bG ^ (bG^(c-(aQ^(aQ^(c-aQ))&h)))&e
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bJ
	bK = bF ^ (bF^(c-(aP^(aP^(c-aP))&h)))&e
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bK
	bL = bE ^ (bE^(c-(aO^(aO^(c-aO))&h)))&e
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = bL
	bM = bD ^ (bD^(c-(aN^(aN^(c-aN))&h)))&e
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bM
	bN = bC ^ (bC^(c-(aM^(aM^(c-aM))&h)))&e
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bN
	bO = bB ^ (bB^(c-(aL^(aL^(c-aL))&h)))&e
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bO
	bP = bA ^ (bA^(c-(aK^(aK^(c-aK))&h)))&e
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bP
	bQ = bz ^ (bz^(c-(aJ^(aJ^(c-aJ))&h)))&e
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = by ^ (by^(c-(aI^(aI^(c-aI))&h)))&e
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ao - d
	S = b + 528
	Fn27483(m, S, S, b+576)
	a = m.M
	Fn27483(m, S, S, 24457312)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+528))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+532))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+536))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+540))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+544))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+548))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+556))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bR << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bQ << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bL << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bK << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = d8 - d7
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = d6 - d5
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = d4 - d3
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d2 - d1
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d0 - dZ
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY - dX
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dW - dV
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dU - dT
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dS - dR
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dQ - dP
	bS = b + 144
	Fn27483(m, bS, bS, b+192)
	a = m.M
	Fn27483(m, b+96, S, 24457360)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b+396)))
	u = base.I64_extend_i32_s(bT << (uint(d) % 32))
	a1 = base.I64_extend_i32_s(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(b+400)))
	v = base.I64_extend_i32_s(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(b+392)))
	G = base.I64_extend_i32_s(bV << (uint(d) % 32))
	aS = *(*int32)(unsafe.Add(a, uint32(b+404)))
	H = base.I64_extend_i32_s(aS << (uint(d) % 32))
	bW = *(*int32)(unsafe.Add(a, uint32(b+388)))
	o = base.I64_extend_i32_s(bW << (uint(d) % 32))
	aT = *(*int32)(unsafe.Add(a, uint32(b+408)))
	A = base.I64_extend_i32_s(aT)
	bX = *(*int32)(unsafe.Add(a, uint32(b+384)))
	p = base.I64_extend_i32_s(bX << (uint(d) % 32))
	bY = *(*int32)(unsafe.Add(a, uint32(b+416)))
	bZ = 19
	B = base.I64_extend_i32_s(bY * bZ)
	au = base.I64_extend_i32_s(bY)
	b0 = *(*int32)(unsafe.Add(a, uint32(b+420)))
	aU = 38
	q = base.I64_extend_i32_s(b0 * aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b+412)))
	a2 = base.I64_extend_i32_s(aV << (uint(d) % 32))
	av = base.I64_extend_i32_s(aS)
	Z = base.I64_extend_i32_s(bV)
	aa = base.I64_extend_i32_s(aV * aU)
	a3 = base.I64_extend_i32_s(aV)
	cH = o*u + Z*Z + p*v + aa*a3 + B*base.I64_extend_i32_s(aT<<(uint(d)%32)) + q*H
	C = 33554432
	cI = cH + C
	D = 26
	cJ = o*v + G*a1 + av*p + B*a2 + q*A + cI>>(uint(D)%64)
	ab = 16777216
	cK = cJ + ab
	ac = 25
	cL = u*a1 + v*G + H*o + A*p + B*au + q*a2 + cK>>(uint(ac)%64)
	cM = cL + C
	ad = 4227858432
	ej = cL - cM&ad
	*(*uint32)(unsafe.Add(a, uint32(b+312))) = uint32(ej)
	cN = base.I64_extend_i32_s(bW)
	a4 = base.I64_extend_i32_s(aT * bZ)
	a5 = base.I64_extend_i32_s(bU << (uint(d) % 32))
	cO = base.I64_extend_i32_s(bX)
	cP = base.I64_extend_i32_s(aS*aU)*av + cO*cO + a4*a5 + u*aa + B*G + o*q
	cQ = cP + C
	cR = H*a4 + p*cN + v*aa + B*u + q*Z + cQ>>(uint(D)%64)
	cS = cR + ab
	cT = p*Z + o*cN + a4*A + H*aa + B*a5 + q*u + cS>>(uint(ac)%64)
	cU = cT + C
	ek = cT - cU&ad
	*(*uint32)(unsafe.Add(a, uint32(b+296))) = uint32(ek)
	cV = G*av + v*u + o*A + p*a3 + q*au + cM>>(uint(D)%64)
	cW = cV + ab
	ae = 4261412864
	el = cV - cW&ae
	*(*uint32)(unsafe.Add(a, uint32(b+316))) = uint32(el)
	cX = p*a1 + o*Z + A*aa + B*H + q*v + cU>>(uint(D)%64)
	cY = cX + ab
	em = cX - cY&ae
	*(*uint32)(unsafe.Add(a, uint32(b+300))) = uint32(em)
	cZ = base.I64_extend_i32_s(b0)
	c0 = A*G + v*v + u*H + o*a2 + p*au + q*cZ + cW>>(uint(ac)%64)
	c1 = c0 + C
	en = c0 - c1&ad
	*(*uint32)(unsafe.Add(a, uint32(b+320))) = uint32(en)
	c2 = -67108864
	c3 = cH - cI&c2 + cY>>(uint(ac)%64)
	c4 = c3 + C
	eo = cJ - cK&ae + int64(uint64(c4)>>(uint(D)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+308))) = uint32(eo)
	ep = c3 - c4&ad
	*(*uint32)(unsafe.Add(a, uint32(b+304))) = uint32(ep)
	c5 = u*A + av*a5 + G*a3 + o*au + p*cZ + c1>>(uint(D)%64)
	c6 = c5 + ab
	eq = c5 - c6&ae
	*(*uint32)(unsafe.Add(a, uint32(b+324))) = uint32(eq)
	c7 = cP - cQ&c2 + c6>>(uint(ac)%64)*19
	c8 = c7 + C
	er = cR - cS&ae + int64(uint64(c8)>>(uint(D)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+292))) = uint32(er)
	es = c7 - c8&ad
	*(*uint32)(unsafe.Add(a, uint32(b+288))) = uint32(es)
	j = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j - b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j - b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j - b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j - b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j - b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j - b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j - b7
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j - b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j - b9
	ca = 1
	cb = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca - cb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(b))) = cb + ca
	cc = b + 144
	Fn27483(m, l0, cc, b)
	a = m.M
	cd = b + 48
	ce = b + 96
	Fn27483(m, l0+40, cd, ce)
	a = m.M
	Fn27483(m, l0+80, ce, b)
	a = m.M
	Fn27483(m, l0+120, cc, cd)
	a = m.M
	m.G0 = b + 624
	return
}
func Fn27595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, dd, b, de, df, n, aZ, dg, dh, a0, di, dj, dk, N, a1, a2 int32
	var af, O, dl, ag, ah, P, a3, a4, ai, dm, o, p, dn, a5, Q, a6 int32
	var do, q, a7, dp, dq, a8, a9, dr, ds, r, dt, ba, bb, aj, ak, h int32
	var bc, du, bd, be, bf, dv, bg, dw, dx, dy, dz, dA, dB, al, am, dC int32
	var dD, s, bh, bi, dE, dF, bj, R, dG, dH, an, ao, bk, bl, S, ap int32
	var dI, bm, bn, bo, dJ, dK, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, aq, dL, bD, bE, bF, bG, ar, as, dM, dN, bH, dO int32
	var dP, T, dQ, bI, dR, dS, U, bJ, dT, dU, V, dV, dW, bK, dX, dY int32
	var l, bL, dZ, bM, bN, bO, at, au, bP, d0, d1, d2, av, bQ, d3, d4 int32
	var aw, W, bR, d5, d6, c, d7, d8, d9, t, bS, ea, eb, bT, i, ec int32
	var bU, ed, bV, ee, bW, ef, bX, eg, bY, eh, u, bZ, ei, ax, b0, ay int32
	var ej, b1, ek, el, em, e, b2, b3, az, en, b4, b5, eo, ep, aA, b6 int32
	var aB, eq, er, es, et, v, b7, b8, eu, ev, b9, ew, ex, ey, ca, ez int32
	var eA, eB, eC, eD, eE, eF, aC, eG, w, cb, eH, eI, cc, X, eJ, eK int32
	var x, cd, eL, eM, ce, cf, eN, eO, y, cg, eP, eQ, ch, ci, eR, eS int32
	var eT, z, cj, eU, eV, ck, A, eW, eX, g, eY, eZ, B, cl, cm, e0 int32
	var e1, cn, aD, co, cp, cq, e2, cr, aE, cs, C, Y, e3, j, ct, e4 int32
	var cu, e5, cv, e6, Z, cw, e7, cx, D, e8, cy, e9, aa, E, cz, fa int32
	var aF, cA, aG, fb, cB, fc, fd, fe, f, cC, cD, aH, ff, cE, cF, cG int32
	var fg, fh, aI, cH, cI, aJ, fi, fj, aK, cJ, aL, aM, k, cK, fk, cL int32
	var cM, cN, fl, cO, fm, fn, fo, fp, fq, fr, aN, ab, fs, ft, fu, F int32
	var cP, cQ, fv, fw, cR, cS, fx, aO, fy, fz, fA, G, cT, cU, fB, fC int32
	var cV, fD, fE, fF, d int32
	var aP, cW, H, fG, cX, cY, I, cZ, aQ, J, fH, fI, c0, c1, c2, K int64
	var c3, c4, fJ, fK, fL, c5, c6, aR, aS, fM, fN, c7, aT, aU, aV, L int64
	var c8, aW, ac, aX, c9, ad, fO, da, fP, fQ, fR, fS, aY, fT, fU, db int64
	var dc, fV int64
	_, _, _, _ = dt, ei, eJ, fa
	ae = 0
	dd = m.G0
	b = dd - 8288
	m.G0 = b
	de = Fn27723(m, l1, b+32)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de < 0 {
		goto U
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+12)))
	dj = di & 65527
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(dj)
	aP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if aP&64 == 0 {
		goto V
	}
	H = aP
W:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if N != -1 {
		goto X
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	if a2 == 0 {
		goto h
	}
	af = a2
Y:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = af
	O = af
	I = H
p:
	if I&128 == 0 {
		goto Z
	}
	aQ = I
aa:
	ag = 1280
	ah = 1
	if aQ&4 == 0 {
		goto ab
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = J
	if aQ&8 == 0 {
		goto ac
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c1
	c2 = c1
ad:
	K = c2
	o = 256
	p = 0
i:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dn&32 != 0 {
		am = 0
		goto j
	}
	a5 = -1
	Q = l2 + 20
	a6 = Fn27704(m, l1, Q)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if a6 < 0 {
		goto ae
	}
	a9 = 1
	if a6 == a9 {
		am = a9
		goto j
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if dr&16 != 0 {
		goto af
	}
	ds = m.G0
	r = ds - 16
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	c4 = 1000000000
	dt = Fn27780(m, 0, c4, r+8)
	a = m.M
	fJ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	fK = base.I64_div_u_s(fJ, c4)
	if b != 0 {
		goto ag
	}
ah:
	m.G0 = r + 16
	fL = *(*int64)(unsafe.Add(a, uint32(b)))
	c5 = fL
ai:
	ba = 0
	bb = l0 + 8
	aj = m.G0
	ak = aj + -64
	m.G0 = ak
	*(*int64)(unsafe.Add(a, uint32(ak)+56)) = c5
	h = Fn27853(m, aj+-8, aj+-56)
	a = m.M
	if h == ba {
		goto aj
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bd <= 79 {
		goto ak
	}
	bf = bd
al:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = 5
	dw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	dy = dv<<(uint(bg)%32) + dw<<11 + int32(uint32(dx)>>1)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dB = dz + (bf<<9 + dA<<(uint(bg)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(dB)
	al = 0
q:
	m.G0 = ak - -64
	if 0 <= al {
		am = ba
		goto j
	}
	d = a5
b:
	m.G0 = b + 8288
	return d
a:
	return 0
U:
	n = l0 + 8
	if l1 == 0 {
		goto am
	}
	aZ = Fn27692(m, l1)
	a = m.M
	if n == 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = dh
an:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a0
r:
	d = -1
	goto b
am:
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 18
	a0 = 0
	goto an
V:
	dk = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(dk)
	cW = aP | 64
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	H = cW
	goto W
h:
	cY = H & 4294967287
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	O = N
	I = cY
	goto p
X:
	if N == -2 {
		goto ao
	}
ap:
	if N != 0 {
		goto h
	}
	if H&4 == 0 {
		goto h
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	cX = H | 8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	O = 0
	I = cX
	goto p
ao:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	if a1 != 0 {
		af = a1
		goto Y
	}
	goto ap
Z:
	dl = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+86)) = uint16(dl)
	cZ = I | 128
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	aQ = cZ
	goto aa
ab:
	K = -1
	o = ag
	p = ah
	goto i
ac:
	if 4294967293 < uint32(O) {
		goto aq
	}
	P = O & 65535
ar:
	if P != 0 {
		goto as
	}
	c0 = J
at:
	if uint64(c0) < 4294967296 {
		c2 = J
		goto ad
	}
	K = J
	o = ag
	p = ah
	goto i
aq:
	P = 8
	goto ar
as:
	a3 = 25527028
	if P&65535 == 8 {
		goto au
	}
	a4 = 0
av:
	if 4294967293 < uint32(P) {
		goto aw
	}
	ai = a4
ax:
	if ai == 0 {
		K = J
		o = ag
		p = ah
		goto i
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	dm = *(*int32)(unsafe.Add(a, uint32(ai)))
	fI = m.T0[dm].(func(*base.Module, int64) int64)(m, fH)
	a = m.M
	c0 = fI
	goto at
au:
	a4 = a3
	goto av
aw:
	ai = a3
	goto ax
j:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = Fn27726(m, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if c6 < 0 {
		goto ay
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dG&8 != 0 {
		goto az
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 4294967293 < uint32(an) {
		goto aA
	}
	ao = an & 65535
aB:
	if ao == R {
		goto aC
	}
	bk = an
aD:
	bl = 0
	bm = base.B2i32(bk != bl)
	bn = 1
	bo = base.B2i32(R != bl)
aE:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+84)))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+86)))
	bs = bo
	bt = bm
	bu = dJ
	bv = dK
	bw = bn
aF:
	bx = 65535
	by = 0
	bz = bs
	bA = bw
	bB = base.B2i32(bu&bx != by)
	bC = bt
	aq = base.B2i32(bv&bx != by)
aG:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = dL + 1
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+86)))
	if aq != 0 {
		goto k
	}
	if bD&65535 != 1 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bE&32 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bE & -33
k:
	if aq == 0 {
		T = l1
		goto s
	}
	bF = bD & 65535
	if 3 <= uint32(bF-257) {
		goto aH
	}
	bG = 18416
aI:
	ar = bG
aJ:
	if ar == 0 {
		goto aK
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+86)))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bH = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, dM, 0, dN)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if bH != 0 {
		T = bH
		goto s
	}
aL:
	Fn27700(m, l1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	d = -1
	goto b
ae:
	q = l0 + 8
	if l1 == 0 {
		goto aM
	}
	a7 = Fn27692(m, l1)
	a = m.M
	if q == 0 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = dq
aN:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a8
t:
	d = a5
	goto b
aM:
	if q == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 18
	a8 = 0
	goto aN
af:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b))) = c3
	c5 = c3
	goto ai
ag:
	*(*int64)(unsafe.Add(a, uint32(b))) = fK
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2162688
	bc = -1
	if bb == 0 {
		al = bc
		goto q
	}
	du = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn27619(m, bb, 18, du)
	a = m.M
	al = bc
	goto q
ak:
	be = 80
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = be
	bf = be
	goto al
ay:
	s = l0 + 8
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh == 0 {
		goto aO
	}
	bi = Fn27692(m, bh)
	a = m.M
	if s == 0 {
		goto u
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = dF
aP:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bj
u:
	d = -1
	goto b
aO:
	if s == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 18
	bj = 0
	goto aP
aQ:
	bp = 0
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+84)))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+86)))
	if bq == br {
		bz = ae
		bA = ap
		bB = ae
		bC = ae
		aq = bp
		goto aG
	}
	bs = bp
	bt = S
	bu = bq
	bv = br
	bw = ap
	goto aF
aC:
	S = 0
	ap = base.B2i32(R == S) | base.B2i32(R != ao)
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dI&128 == S {
		goto aQ
	}
	bm = S
	bn = ap
	bo = 0
	goto aE
az:
	dH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bk = dH
	goto aD
aA:
	ao = 8
	goto aB
s:
	if bz == 0 {
		goto aR
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	bI = Fn27689(m, l0, T, dQ)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if bI != 0 {
		U = bI
		goto v
	}
	Fn27700(m, T)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	d = -1
	goto b
aH:
	if bF != 1 {
		bG = 0
		goto aI
	}
	ar = 18414
	goto aJ
aK:
	as = l0 + 8
	if as != 0 {
		goto aS
	}
aT:
	goto aL
aS:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = 24
	goto aT
v:
	if bA == 0 {
		goto aU
	}
	bJ = Fn27690(m, U, 0, l0+8)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bJ != 0 {
		V = bJ
		goto w
	}
	Fn27700(m, U)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	d = -1
	goto b
aR:
	U = T
	goto v
w:
	if bC == 0 {
		goto aV
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	bK = Fn27687(m, l0, V, dV, 1, dW)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if bK != 0 {
		l = bK
		goto x
	}
	Fn27700(m, V)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	d = -1
	goto b
aU:
	V = U
	goto w
x:
	if bB == 0 {
		c = l
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if bL == 0 {
		goto aW
	}
	bM = bL
aX:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+84)))
	if 3 <= uint32(bN-257) {
		goto aY
	}
	bO = 18415
aZ:
	at = bO
a0:
	if at == 0 {
		goto a1
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+84)))
	if bP != 1 {
		goto a2
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+12)))
	d1 = d0 | 8
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(d1)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if d2&32 == 0 {
		goto a3
	}
	aR = 0
	av = 0
	bQ = Fn27727(m, l, aR, -1, av, aR, av, l2+20, av, aR, 1, l0+8)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if bQ == 0 {
		A = l
		goto e
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+84)))
	aw = d4
	W = bQ
z:
	bR = m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, W, aw&65535, 1, bM)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if bR != 0 {
		c = bR
		goto y
	}
	Fn27700(m, W)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d = -1
	goto b
aV:
	l = V
	goto x
A:
	Fn27700(m, c)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	g = -1
	if ci < 0 {
		d = g
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = Fn27726(m, eY)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if ad < 0 {
		goto a4
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	da = 100
	if fO&da != da {
		goto a5
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 4294967293 < uint32(cp) {
		goto a6
	}
	cq = cp & 65535
a7:
	if co != cq {
		goto a8
	}
	cr = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE != cs {
		goto a9
	}
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if fP != fQ {
		C = cr
		Y = aE
		goto l
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	C = base.B2i32(fR != ad-aT)
	Y = aE
l:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = fS
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = co
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = ad - aT
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e3&8 != 0 {
		ab = C
		goto f
	}
	j = b + 8
	ct = 0
	aY = *(*int64)(unsafe.Add(a, uint32(j)))
	if aY&16 == 0 {
		Z = ct
		goto B
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+18)))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+12)))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	cv = e4 & (cu ^ e5) & 2110
	if cv == 0 {
		Z = ct
		goto B
	}
	e6 = cu ^ cv
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(e6)
	Z = 1
B:
	if aY&2 == 0 {
		D = Z
		goto C
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+64)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	cx = cw&65534 | base.B2i32(e7 != 0)
	if cw == cx {
		D = Z
		goto C
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+64)) = uint16(cx)
	D = 1
C:
	if aY&8 == 0 {
		aa = D
		goto m
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e8&16 != 0 {
		aa = D
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if cy == e9 {
		aa = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = cy
	aa = 1
m:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if E == 14 {
		goto ba
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+84)))
	if uint32((cz-257)&65535) < 3 {
		goto bb
	}
	fa = base.B2i32(E == 12)
	if E == 12 {
		goto bc
	}
	aF = 45
bd:
	if p != 0 {
		f = aF
		goto c
	}
	if E == 12 {
		f = aF
		goto c
	}
	cA = 45
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if 4294967294 < uint64(fT) {
		f = cA
		goto c
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if 4294967294 < uint64(fU) {
		f = cA
		goto c
	}
	aG = 20
	if E == 8 {
		f = aG
		goto c
	}
	if cz == 1 {
		f = aG
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	cB = Fn27739(m, fb)
	a = m.M
	if cB != 0 {
		goto be
	}
bf:
	f = 10
c:
	db = *(*int64)(unsafe.Add(a, uint32(j)))
	if db&4 != 0 {
		goto bg
	}
	aH = f
bh:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+10)))
	if aH != ff {
		goto bi
	}
	cE = aa
bj:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	cG = cF & 65280
	if db&1 == 0 {
		aI = cG
		goto D
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fg&16 != 0 {
		aI = cG
		goto D
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	aI = fh << 8
D:
	cH = aI | 63
	if base.I32_extend16_s(cH) != cF {
		goto bk
	}
	cI = cE
bl:
	aJ = cI | C
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if am|int32(uint32(fi&32)>>5) != 0 {
		ab = aJ
		goto f
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if fj&16 == 0 {
		ab = aJ
		goto f
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	fV = *(*int64)(unsafe.Add(a, uint32(b)))
	if dc == fV {
		ab = aJ
		goto f
	}
	aK = l2 + 20
	cJ = l0 + 8
	aL = m.G0
	aM = aL + -64
	m.G0 = aM
	*(*int64)(unsafe.Add(a, uint32(aM)+56)) = dc
	k = Fn27853(m, aL+-8, aL+-56)
	a = m.M
	if k == 0 {
		goto bm
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cL <= 79 {
		goto bn
	}
	cN = cL
bo:
	fl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cO = 5
	fm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	fo = fl<<(uint(cO)%32) + fm<<11 + int32(uint32(fn)>>1)
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fr = fp + (cN<<9 + fq<<(uint(cO)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(aK)+2)) = uint16(fr)
	aN = 0
E:
	m.G0 = aM - -64
	if 0 <= aN {
		goto F
	}
	d = g
	goto b
e:
	Fn27700(m, A)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	d = -1
	goto b
y:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if d7&8 == 0 {
		goto bp
	}
bq:
	aB = Fn27600(m, l0, l2, o)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if aB < 0 {
		goto br
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = Fn27726(m, es)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if aT < 0 {
		goto bs
	}
	ew = Fn27709(m, c)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if 0 <= ew {
		goto bt
	}
	x = l0 + 8
	if c == 0 {
		goto bu
	}
	cd = Fn27692(m, c)
	a = m.M
	if x == 0 {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = eM
bv:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ce
G:
	cf = -1
bw:
	eN = Fn27723(m, c, b+32)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN < 0 {
		goto bx
	}
	ci = cf
by:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if eR&8 != 0 {
		goto A
	}
	eS = Fn27706(m, c, b+8)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS == 0 {
		goto A
	}
	z = l0 + 8
	if c == 0 {
		goto bz
	}
	cj = Fn27692(m, c)
	a = m.M
	if z == 0 {
		goto H
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = eV
bA:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ck
H:
	A = c
	goto e
aW:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bM = dZ
	goto aX
aY:
	if bN != 1 {
		bO = 0
		goto aZ
	}
	at = 18413
	goto a0
a1:
	au = l0 + 8
	if au != 0 {
		goto bB
	}
bC:
	A = l
	goto e
bB:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = 24
	goto bC
a2:
	aw = bP
	W = l
	goto z
a3:
	aw = 1
	W = l
	goto z
bp:
	d8 = Fn27706(m, c, b+8)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 0 {
		goto bD
	}
	i = b + 8
	aS = *(*int64)(unsafe.Add(a, uint32(i)))
	if aS&16 == 0 {
		goto I
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(i)+18)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+12)))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	bV = ec & (bU ^ ed) & 2110
	if bV == 0 {
		goto I
	}
	ee = bU ^ bV
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(ee)
I:
	if aS&2 == 0 {
		goto J
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+64)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	bX = bW&65534 | base.B2i32(ef != 0)
	if bW == bX {
		goto J
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+64)) = uint16(bX)
J:
	if aS&8 == 0 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eg&16 != 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if bY == eh {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = bY
n:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if u == 14 {
		goto bE
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+84)))
	if uint32((bZ-257)&65535) < 3 {
		goto bF
	}
	ei = base.B2i32(u == 12)
	if u == 12 {
		goto bG
	}
	ax = 45
bH:
	if p != 0 {
		e = ax
		goto d
	}
	if u == 12 {
		e = ax
		goto d
	}
	b0 = 45
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if 4294967294 < uint64(fM) {
		e = b0
		goto d
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if 4294967294 < uint64(fN) {
		e = b0
		goto d
	}
	ay = 20
	if u == 8 {
		e = ay
		goto d
	}
	if bZ == 1 {
		e = ay
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	b1 = Fn27739(m, ej)
	a = m.M
	if b1 != 0 {
		goto bI
	}
bJ:
	e = 10
d:
	c7 = *(*int64)(unsafe.Add(a, uint32(i)))
	if c7&4 != 0 {
		goto bK
	}
	az = e
bL:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+10)))
	if az != en {
		goto bM
	}
bN:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	b5 = b4 & 65280
	if c7&1 == 0 {
		aA = b5
		goto K
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eo&16 != 0 {
		aA = b5
		goto K
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	aA = ep << 8
K:
	b6 = aA | 63
	if base.I32_extend16_s(b6) != b4 {
		goto bO
	}
bP:
	goto bq
bD:
	t = l0 + 8
	if c == 0 {
		goto bQ
	}
	bS = Fn27692(m, c)
	a = m.M
	if t == 0 {
		goto L
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = eb
bR:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bT
L:
	A = c
	goto e
bQ:
	if t == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 18
	bT = 0
	goto bR
bE:
	e = 63
	goto d
bF:
	e = 51
	goto d
bG:
	ax = 46
	goto bH
bI:
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+b1-1))))
	if em == 47 {
		e = ay
		goto d
	}
	goto bJ
bK:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	if uint32(b2) < uint32(e) {
		goto bS
	}
	b3 = b2
bT:
	az = b3
	goto bL
bS:
	b3 = e
	goto bT
bM:
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(az)
	goto bN
bO:
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(b6)
	goto bP
br:
	Fn27700(m, c)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	d = -1
	goto b
bs:
	v = l0 + 8
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b7 == 0 {
		goto bU
	}
	b8 = Fn27692(m, b7)
	a = m.M
	if v == 0 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = ev
bV:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b9
M:
	A = c
	goto e
bU:
	if v == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 18
	b9 = 0
	goto bV
bt:
	aU = Fn27718(m, c, b+96, 8192)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if 0 < aU {
		goto bW
	}
	c9 = aU
bX:
	if 0 <= c9 {
		X = 0
		goto o
	}
	w = l0 + 8
	if c == 0 {
		goto bY
	}
	cb = Fn27692(m, c)
	a = m.M
	if w == 0 {
		goto N
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(w))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = eI
bZ:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cc
N:
	X = -1
o:
	eJ = Fn27677(m, c)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cf = X
	goto bw
bW:
	aV = aU
	L = 0
b0:
	ca = -1
	ez = Fn27658(m, l0, b+96, aV)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez < 0 {
		X = ca
		goto o
	}
	if aV != 8192 {
		ac = L
		goto g
	}
	if K <= 0 {
		ac = L
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if eB == 0 {
		ac = L
		goto g
	}
	c8 = Fn27725(m, l1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if c8 < 0 {
		goto b1
	}
	aW = c8
b2:
	eE = Fn27667(m, eD, base.F64_div(base.F64_convert_i64_u(aW), base.F64_convert_i64_u(K)))
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		ac = aW
		goto g
	}
	aC = l0 + 8
	if aC != 0 {
		goto b3
	}
b4:
	X = ca
	goto o
b5:
	c9 = aX
	goto bX
g:
	aX = Fn27718(m, c, b+96, 8192)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if 0 < aX {
		aV = aX
		L = ac
		goto b0
	}
	goto b5
b1:
	aW = L - -8192
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = 32
	goto b4
bY:
	if w == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 18
	cc = 0
	goto bZ
bu:
	if x == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 18
	ce = 0
	goto bv
bx:
	y = l0 + 8
	if c == 0 {
		goto b6
	}
	cg = Fn27692(m, c)
	a = m.M
	if y == 0 {
		goto O
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(y))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ch = eQ
b7:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ch
O:
	ci = -1
	goto by
b6:
	if y == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 18
	ch = 0
	goto b7
bz:
	if z == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 18
	ck = 0
	goto bA
a4:
	B = l0 + 8
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cl == 0 {
		goto b8
	}
	cm = Fn27692(m, cl)
	a = m.M
	if B == 0 {
		goto P
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = e1
b9:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cn
P:
	d = g
	goto b
b8:
	if B == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 18
	cn = 0
	goto b9
a5:
	aD = l0 + 8
	if aD != 0 {
		goto ca
	}
cb:
	d = g
	goto b
ca:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = 20
	goto cb
a6:
	cq = 8
	goto a7
a8:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = 1
	Y = e2
	goto l
a9:
	C = cr
	Y = cs
	goto l
Q:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if fD&8 != 0 {
		goto cc
	}
R:
	d = 0
	goto b
F:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	ft = Fn27722(m, fs, c6)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft < 0 {
		goto cd
	}
	cS = Fn27600(m, l0, l2, o)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if cS < 0 {
		d = g
		goto b
	}
	if cS != aB {
		goto ce
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = Fn27722(m, fy, ad)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if 0 <= fz {
		goto Q
	}
	G = l0 + 8
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cT == 0 {
		goto cf
	}
	cU = Fn27692(m, cT)
	a = m.M
	if G == 0 {
		goto S
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = fC
cg:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cV
S:
	d = g
	goto b
f:
	if ab == 0 {
		goto Q
	}
	goto F
ba:
	f = 63
	goto c
bb:
	f = 51
	goto c
bc:
	aF = 46
	goto bd
be:
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+cB-1))))
	if fe == 47 {
		f = aG
		goto c
	}
	goto bf
bg:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+11)))
	if uint32(cC) < uint32(f) {
		goto ch
	}
	cD = cC
ci:
	aH = cD
	goto bh
ch:
	cD = f
	goto ci
bi:
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(aH)
	cE = 1
	goto bj
bk:
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(cH)
	cI = 1
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 2162688
	cK = -1
	if cJ == 0 {
		aN = cK
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn27619(m, cJ, 18, fk)
	a = m.M
	aN = cK
	goto E
bn:
	cM = 80
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cM
	cN = cM
	goto bo
cd:
	F = l0 + 8
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cP == 0 {
		goto cj
	}
	cQ = Fn27692(m, cP)
	a = m.M
	if F == 0 {
		goto T
	}
	fv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	cR = fw
ck:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cR
T:
	d = g
	goto b
cj:
	if F == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 18
	cR = 0
	goto ck
ce:
	aO = l0 + 8
	if aO != 0 {
		goto cl
	}
cm:
	d = g
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = 20
	goto cm
cf:
	if G == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 18
	cV = 0
	goto cg
cc:
	fE = Fn27596(m, l0, l2, aB)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE < 0 {
		d = g
		goto b
	}
	goto R
	goto R
}
