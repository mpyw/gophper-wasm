//go:build !arm64 && !amd64

package p76

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p75"
	"unsafe"
)

func Fn990(m *base.Module, l0 int32) {
	a := m.M
	var P, aI, aJ, Q, aK, e, V, aL, aM, aN, W, R, L, aO, aP, aQ int32
	var X, Y, aR, Z, N, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, O int32
	var f, B, a2, a3, aa, a4, a5, S, b, a6, g, a7, ab, a8, a9, ba int32
	var bb, h, bc, ac, bd, be, bf, T, c, bg, i, bh, ad, bi, bj, bk int32
	var bl, j, bm, ae, bn, bo, bp, U, d, bq, k, br, af, bs, bt, bu int32
	var bv, l, bw, ag, bx, by, bz, bA, C, bB, bC, ah, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, D, bQ, n, bR, ai, bS, bT int32
	var bU, bV, o, bW, aj, bX, bY, bZ, E, b0, p, b1, ak, b2, b3, b4 int32
	var b5, q, b6, al, b7, b8, b9, F, ca, r, cb, am, cc, cd, ce, cf int32
	var s, cg, an, ch, ci, cj, G, ck, t, cl, ao, cm, cn, co, cp, u int32
	var cq, ap, cr, cs, ct, H, cu, v, cv, aq, cw, cx, cy, cz, w, cA int32
	var ar, cB, cC, cD, I, cE, x, cF, as, cG, cH, cI, cJ, y, cK, at int32
	var cL, cM, cN, J, cO, z, cP, au, cQ, cR, cS, cT, A, cU, av, cV int32
	var cW, cX, cY, cZ, K, c0, aw, ax, c1, c2, c3, c4, c5 int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	P = l0 - 504
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if aI == 0 {
		goto c
	}
	Fn986(m, P, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	aK = m.G0
	e = aK - 16
	m.G0 = e
	V = 0
	aL = Fn21399(m, e+8, Q, V, V)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if Q == 0 {
		goto y
	}
	if aL == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	Fn21997(m, e+4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
y:
	W = e + 8
	R = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	if R == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(W)))
	if L == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if aO != -1059136595 {
		goto b
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(L)+24)))
	if uint32(aP) < uint32(R) {
		goto b
	}
	aQ = R - 1
	*(*uint16)(unsafe.Add(a, uint32(L)+24)) = uint16(aQ)
b:
	m.G0 = e + 16
	X = l0 - 44
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aR - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z == 0 {
		goto A
	}
B:
	O = l0 - 496
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if B != 0 {
		goto C
	}
	b = f
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a6 != 0 {
		goto E
	}
F:
	T = l0 - 492
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg != 0 {
		goto G
	}
H:
	U = l0 - 488
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq != 0 {
		goto I
	}
J:
	Fn11805(m, l0-480)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0-316)))
	if C == 0 {
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bB&64 != 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = bC - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if ah != 0 {
		goto d
	}
	Fn9443(m, C)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
d:
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn11805(m, bE+40)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn11805(m, bG+40)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn11805(m, bI+32)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn9443(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn9443(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn9443(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	D = l0 - 464
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if bQ != 0 {
		goto K
	}
L:
	E = l0 - 444
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b0 != 0 {
		goto M
	}
N:
	F = l0 - 424
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if ca != 0 {
		goto O
	}
P:
	G = l0 - 404
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if ck != 0 {
		goto Q
	}
R:
	H = l0 - 384
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	if cu != 0 {
		goto S
	}
T:
	I = l0 - 364
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	if cE != 0 {
		goto U
	}
V:
	J = l0 - 344
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	if cO != 0 {
		goto W
	}
X:
	Fn11805(m, l0-40)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn11805(m, l0-24)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if K == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aw = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aw
	ax = K + 8
	if aw == 0 {
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if c3&-1008 != 0 {
		goto c
	}
	Fn11215(m, ax)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
c:
	Fn11604(m, l0)
	a = m.M
	c5 = m.ExcPending
	if c5 == 0 {
		return
	}
a:
	return
A:
	N = l0 - 320
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11524(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11524(m, aU+28)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11320(m, aW+56)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn9443(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn9443(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto B
C:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if a2&64 != 0 {
		S = f
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	if aa != 0 {
		S = f
		goto z
	}
	Fn9443(m, B)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	S = a5
z:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	b = S
	goto D
E:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab == 0 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a9&-1008 != 0 {
		goto e
	}
	Fn11215(m, g)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
e:
	Fn9628(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = bc - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac == 0 {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if be&-1008 != 0 {
		goto f
	}
	Fn11215(m, h)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	goto F
Z:
	Fn11600(m, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
aa:
	Fn11600(m, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto f
G:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = bh - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad == 0 {
		goto ab
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bj&-1008 != 0 {
		goto g
	}
	Fn11215(m, i)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
g:
	Fn9628(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = bm - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae == 0 {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bo&-1008 != 0 {
		goto h
	}
	Fn11215(m, j)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	az = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	goto H
ab:
	Fn11600(m, i)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto g
ac:
	Fn11600(m, j)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto h
I:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	af = br - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af == 0 {
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bt&-1008 != 0 {
		goto i
	}
	Fn11215(m, k)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
i:
	Fn9628(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = bw - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag == 0 {
		goto ae
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if by&-1008 != 0 {
		goto j
	}
	Fn11215(m, l)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
	goto J
ad:
	Fn11600(m, k)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto i
ae:
	Fn11600(m, l)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto j
K:
	n = *(*int32)(unsafe.Add(a, uint32(l0-452)))
	if n == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = bR - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai == 0 {
		goto af
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bT&-1008 != 0 {
		goto k
	}
	Fn11215(m, n)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
k:
	Fn9628(m, D)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0-448)))
	if o == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = bW - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj == 0 {
		goto ag
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bY&-1008 != 0 {
		goto l
	}
	Fn11215(m, o)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(D))) = aB
	goto L
af:
	Fn11600(m, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto k
ag:
	Fn11600(m, o)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto l
M:
	p = *(*int32)(unsafe.Add(a, uint32(l0-432)))
	if p == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak == 0 {
		goto ah
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b3&-1008 != 0 {
		goto m
	}
	Fn11215(m, p)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
m:
	Fn9628(m, E)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-428)))
	if q == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	al = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al == 0 {
		goto ai
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if b8&-1008 != 0 {
		goto n
	}
	Fn11215(m, q)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(E))) = aC
	goto N
ah:
	Fn11600(m, p)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto m
ai:
	Fn11600(m, q)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto n
O:
	r = *(*int32)(unsafe.Add(a, uint32(l0-412)))
	if r == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	am = cb - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am == 0 {
		goto aj
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cd&-1008 != 0 {
		goto o
	}
	Fn11215(m, r)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
o:
	Fn9628(m, F)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0-408)))
	if s == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	an = cg - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an == 0 {
		goto ak
	}
	ci = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ci&-1008 != 0 {
		goto p
	}
	Fn11215(m, s)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(F))) = aD
	goto P
aj:
	Fn11600(m, r)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto o
ak:
	Fn11600(m, s)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto p
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l0-392)))
	if t == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	ao = cl - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao == 0 {
		goto al
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cn&-1008 != 0 {
		goto q
	}
	Fn11215(m, t)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
q:
	Fn9628(m, G)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0-388)))
	if u == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = cq - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap == 0 {
		goto am
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cs&-1008 != 0 {
		goto r
	}
	Fn11215(m, u)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(G))) = aE
	goto R
al:
	Fn11600(m, t)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto q
am:
	Fn11600(m, u)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto r
S:
	v = *(*int32)(unsafe.Add(a, uint32(l0-372)))
	if v == 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = cv - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq == 0 {
		goto an
	}
	cx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cx&-1008 != 0 {
		goto s
	}
	Fn11215(m, v)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
s:
	Fn9628(m, H)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0-368)))
	if w == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = cA - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar == 0 {
		goto ao
	}
	cC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cC&-1008 != 0 {
		goto t
	}
	Fn11215(m, w)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(H))) = aF
	goto T
an:
	Fn11600(m, v)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto s
ao:
	Fn11600(m, w)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto t
U:
	x = *(*int32)(unsafe.Add(a, uint32(l0-352)))
	if x == 0 {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	as = cF - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as == 0 {
		goto ap
	}
	cH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cH&-1008 != 0 {
		goto u
	}
	Fn11215(m, x)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
u:
	Fn9628(m, I)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0-348)))
	if y == 0 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(y)))
	at = cK - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at == 0 {
		goto aq
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cM&-1008 != 0 {
		goto v
	}
	Fn11215(m, y)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(I))) = aG
	goto V
ap:
	Fn11600(m, x)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto u
aq:
	Fn11600(m, y)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto v
W:
	z = *(*int32)(unsafe.Add(a, uint32(l0-332)))
	if z == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	au = cP - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au == 0 {
		goto ar
	}
	cR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cR&-1008 != 0 {
		goto w
	}
	Fn11215(m, z)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
w:
	Fn9628(m, J)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0-328)))
	if A == 0 {
		goto x
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	av = cU - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	if av == 0 {
		goto as
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cW&-1008 != 0 {
		goto x
	}
	Fn11215(m, A)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(J))) = aH
	goto X
ar:
	Fn11600(m, z)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto w
as:
	Fn11600(m, A)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto x
Y:
	Fn11600(m, ax)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	return
}
func Fn1172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, au, g, bR, bS, aU, aV, bT, bU, bV, h, bW, l, av, bX, n int32
	var bY, o, bZ, p, b0, q, b1, c, b2, aW, aX, b3, aY, b4, aZ, a0 int32
	var aw, b5, a1, Y, b6, a2, ax, b7, ay, i, az, b8, O, b9, ca, a3 int32
	var cb, cc, cd, ce, a4, cf, cg, ch, ci, a5, cj, ck, cl, Z, cm, aA int32
	var cn, aa, R, a6, b, co, cp, ab, P, cq, a7, a8, a9, cr, C, cs int32
	var ct, cu, cv, cw, cx, cy, aB, ba, cz, cA, cB, cC, ac, cD, cE, bb int32
	var aC, aD, bc, cF, cG, cH, cI, cJ, cK, aE, bd, cL, ad, aF, be, aG int32
	var bf, aH, cM, ae, af, cN, bg, bh, bi, cO, bj, bk, cP, bl, bm, cQ int32
	var aI, bn, cR, ag, Q, ah, aJ, A, ai, bo, bp, aj, ak, al, am, an int32
	var aK, bq, cS, cT, cU, br, bs, aL, S, cV, cW, bt, T, cX, cY, d int32
	var D, f, E, F, G, H, I, J, K, L, N, bu, cZ, bv, c0, c1 int32
	var c2, c3, c4, bw, ao, c5, bx, U, c6, c7, r, aM, c8, c9, aN, da int32
	var by, ap, bz, bA, db, dc, dd, de, aq, df, dg, dh, aO, di, dj, dk int32
	var V, dl, dm, dn, do, dp, W, bB, aP, bC, ar, bD, bE, dq, bF, dr int32
	var ds, dt, bG, bH, aQ, bI, as, aR, bJ, bK, X, du, aS, dv, bL, bM int32
	var dw, dx, dy, dz, dA, bN, at, dB, dC, j, t, u, k, v, w, x int32
	var y, z, s, dD, dE, dF, bO, bP, dG, dH, bQ, dI, dJ, dK, dL, aT int32
	var B int64
	_, _, _, _, _, _, _, _, _ = bW, bX, bY, bZ, b0, b9, cV, cX, dB
	e = 0
	au = m.G0
	g = au + -64
	m.G0 = g
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bR != 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(aU-16)))
	if aV == 0 {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	bW = 25697564
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	av = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = av
	bX = 25697552
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = av
	bY = 25697568
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = av
	bZ = 25697572
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	b0 = 25697560
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = 1
	b1 = *(*int32)(unsafe.Add(a, _consts[5]))
	c = m.T0[b1].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
t:
	aW = 172
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if aX != 0 {
		goto u
	}
v:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(b4)
e:
	ay = m.G0
	i = ay + -64
	m.G0 = i
	if h == 0 {
		j = c
		t = l1
		u = i
		k = g
		v = e
		w = l
		x = n
		y = o
		z = p
		s = q
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if az == 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if a3 == 0 {
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if cd != 0 {
		d = c
		D = l1
		f = h
		E = i
		F = g
		G = e
		H = e
		I = l
		J = n
		K = o
		L = p
		N = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(h)+72))
	a4 = Fn12580(m, a3, ce, ay+-4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if a4 < 0 {
		goto y
	}
	if a4 != 0 {
		goto z
	}
	aA = h + 48
A:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(cn)+52))
	R = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if aa|R == 0 {
		ag = e
		goto f
	}
	a6 = 0
	b = Fn12424(m, a6, a6)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if b == 0 {
		ag = e
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cp != 0 {
		goto B
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 4294967300
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 1
C:
	P = Fn12583(m, R)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if P != 0 {
		goto D
	}
	a7 = R
E:
	if a7 == 0 {
		goto F
	}
	bn = e
G:
	Fn12422(m, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ag = bn
f:
	Q = c
	ah = l1
	aJ = h
	A = i
	ai = g
	bo = e
	bp = e
	aj = l
	ak = n
	al = o
	am = p
	an = q
	aK = ag
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aK
	bq = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if bq != 0 {
		goto I
	}
	br = aK
J:
	if br != 0 {
		d = Q
		D = ah
		f = aJ
		E = A
		F = ai
		G = bo
		H = bp
		I = aj
		J = ak
		K = al
		L = am
		N = an
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if aL != 0 {
		goto K
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bt
	T = 0
	cX = Fn12600(m, Q, T, 517, 2, bt, T, T, T, 9348764, A+16)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	j = Q
	t = ah
	u = A
	k = ai
	v = T
	w = aj
	x = ak
	y = al
	z = am
	s = an
b:
	m.G0 = u - -64
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	if dD == 1 {
		goto L
	}
M:
	if v != 0 {
		goto N
	}
	bO = 2
O:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bO
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	*(*int32)(unsafe.Add(a, _consts[1])) = x
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	*(*int32)(unsafe.Add(a, _consts[3])) = z
	*(*int32)(unsafe.Add(a, _consts[4])) = s
	if s == 0 {
		goto P
	}
Q:
	if j != 0 {
		goto R
	}
S:
	aT = k
h:
	m.G0 = aT - -64
	return
q:
	Fn9528(m)
	a = m.M
	bS = m.ExcPending
	if bS == 0 {
		aT = g
		goto h
	}
a:
	return
r:
	bT = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	Fn11878(m, 0, 9036108, g)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aT = g
	goto h
s:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 4
	goto t
T:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+24)))
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(base.B2i32(aZ == a0))
	if aZ != a0 {
		goto e
	}
	aw = 0
	Fn11260(m, au+-48, aw, aw, aw)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a1 == 0 {
		goto i
	}
	Y = a1
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if b6 == 1 {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if a2 != 0 {
		Y = a2
		goto U
	}
i:
	ax = 0
W:
	if ax == 0 {
		goto e
	}
	Fn1363(m, au+-48, ax)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto e
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if aY != 0 {
		goto T
	}
	goto v
V:
	ax = Y
	goto W
z:
	dA = *(*int32)(unsafe.Add(a, uint32(h)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bN
	at = 0
	dB = Fn12600(m, c, at, 517, 2, bN, at, at, at, 9348718, ay+-16)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	j = c
	t = l1
	u = i
	k = g
	v = e
	w = l
	x = n
	y = o
	z = p
	s = q
	goto b
c:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if bu != 0 {
		goto X
	}
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bv != 0 {
		goto Z
	}
aa:
	c1 = Fn12648(m, d, f)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = Fn12644(m, d, f)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		j = d
		t = D
		u = E
		k = F
		v = H
		w = I
		x = J
		y = K
		z = L
		s = N
		goto b
	}
	if f == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bw == 0 {
		goto j
	}
	ao = bw
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if c5 == 1 {
		goto ac
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if bx != 0 {
		ao = bx
		goto ab
	}
j:
	U = 0
ad:
	if f == 0 {
		X = G
		goto d
	}
	if U == 0 {
		X = G
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if c6 == 0 {
		goto ae
	}
af:
	r = U
	aM = 1
k:
	c8 = Fn12642(m, d, f, r)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aN = c8 & aM
	da = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if da == 1 {
		goto ag
	}
	as = aN
ah:
	if r == U {
		X = as
		goto d
	}
	aR = r
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	if bJ != 0 {
		r = bJ
		aM = as
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if bK != U {
		aR = bK
		goto ai
	}
	X = as
d:
	if d == 0 {
		j = d
		t = D
		u = E
		k = F
		v = H
		w = I
		x = J
		y = K
		z = L
		s = N
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if du&2 != 0 {
		goto aj
	}
	bL = 0
	bM = H
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	dw = *(*int32)(unsafe.Add(a, uint32(f)+68))
	Fn12300(m, dw, 8851, d)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dy&2 != 0 {
		goto al
	}
am:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	j = d
	t = D
	u = E
	k = F
	v = c1 & X & dz
	w = I
	x = J
	y = K
	z = L
	s = N
	goto b
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if b8 != 0 {
		d = c
		D = l1
		f = h
		E = i
		F = g
		G = e
		H = e
		I = l
		J = n
		K = o
		L = p
		N = q
		goto c
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	b9 = Fn12600(m, c, O, 522, 2, O, O, O, O, 9350735, i)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	j = c
	t = l1
	u = i
	k = g
	v = e
	w = l
	x = n
	y = o
	z = p
	s = q
	goto b
x:
	cb = *(*int32)(unsafe.Add(a, uint32(az)+52))
	if cb == 0 {
		d = c
		D = l1
		f = h
		E = i
		F = g
		G = e
		H = e
		I = l
		J = n
		K = o
		L = p
		N = q
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if cc != 0 {
		d = c
		D = l1
		f = h
		E = i
		F = g
		G = e
		H = e
		I = l
		J = n
		K = o
		L = p
		N = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 0
	aA = h + 48
	goto A
y:
	if c != 0 {
		goto an
	}
	Z = 0
	Fn12269(m, Z, Z, Z, 23, Z)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	j = c
	t = l1
	u = i
	k = g
	v = e
	w = l
	x = n
	y = o
	z = p
	s = q
	goto b
an:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cg&2 != 0 {
		goto ao
	}
	a5 = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12269(m, a5, cj, ck, 23, a5)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	j = c
	t = l1
	u = i
	k = g
	v = e
	w = l
	x = n
	y = o
	z = p
	s = q
	goto b
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12391(m, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	j = c
	t = l1
	u = i
	k = g
	v = e
	w = l
	x = n
	y = o
	z = p
	s = q
	goto b
B:
	if b == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
ap:
	goto C
D:
	a7 = 0
	goto E
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a8 == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if a9 == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, cr, aa, P)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if C != 0 {
		goto aq
	}
l:
	Fn12422(m, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if P == 0 {
		ag = e
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[cu].(func(*base.Module, int32))(m, P)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Q = c
	ah = l1
	aJ = h
	A = i
	ai = g
	bo = e
	bp = e
	aj = l
	ak = n
	al = o
	am = p
	an = q
	aK = 0
	goto H
aq:
	cw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cw == 0 {
		goto ar
	}
	cx = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[cx].(func(*base.Module, int32))(m, P)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
as:
	aB = 0
	if C != 0 {
		goto at
	}
	ba = aB
au:
	if ba == 0 {
		goto av
	}
	cB = Fn12312(m, b, C)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if 0 <= cB {
		goto aw
	}
	bl = C
	bm = aB
ax:
	Fn12410(m, bl)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aI = bm
m:
	bn = aI
	goto G
ar:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = P
	goto as
at:
	ba = b
	goto au
av:
	Fn12396(m, b, 115, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn12410(m, C)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aI = 0
	goto m
aw:
	ac = Fn12483(m, 9212236)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	if ac == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+92)) = 64
	bb = 8818017
	if aa != 0 {
		goto az
	}
	aC = bb
aA:
	if R != 0 {
		goto aB
	}
	aD = 8818017
aC:
	bc = Fn12475(m, ac, bb, aC, aD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cG)+48)) = bc
	if bc == 0 {
		goto aD
	}
	Fn12351(m, b, aC, aD)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cL == bd {
		aH = bd
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+48)) = aF
	if ad == aF {
		aH = aF
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if be != 0 {
		goto aE
	}
aF:
	aH = ad
n:
	Fn12484(m, aE)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ae = aH
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af <= 0 {
		goto aG
	}
	bg = 1
	bh = af - bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if af != bg {
		goto aH
	}
	bj = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	bk = bi + bh<<2
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = cP
	bm = ae
	goto ax
ay:
	Fn12391(m, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ae = aB
	goto o
az:
	aC = aa
	goto aA
aB:
	aD = R
	goto aC
aD:
	Fn12391(m, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12484(m, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ae = 0
	goto o
aE:
	aG = be
aJ:
	*(*int32)(unsafe.Add(a, uint32(aG)+32)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	if bf != 0 {
		aG = bf
		goto aJ
	}
	goto aF
aG:
	Fn12410(m, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aI = ae
	goto m
aH:
	cO = *(*int32)(unsafe.Add(a, uint32(bi+af<<2-8)))
	bj = cO
	goto aI
I:
	cS = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[cS].(func(*base.Module, int32))(m, bq)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aA)))
	br = cU
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = aL
	S = 0
	cV = Fn12600(m, Q, S, 517, 2, aL, S, S, S, 9348764, A+32)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	j = Q
	t = ah
	u = A
	k = ai
	v = S
	w = aj
	x = ak
	y = al
	z = am
	s = an
	goto b
X:
	Fn12287(m, bu, 8846)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 0
	goto Y
Z:
	Fn12287(m, bv, 8849)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = 0
	goto aa
ac:
	U = ao
	goto ad
ae:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if c7 == 0 {
		X = G
		goto d
	}
	goto af
ag:
	by = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if by != 0 {
		goto aK
	}
	aP = aN
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if bC != 0 {
		goto aM
	}
	aQ = aP
aN:
	bI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bI != 0 {
		r = bI
		aM = aQ
		goto k
	}
	as = aQ
	goto ah
aK:
	ap = by
	bz = aN
aO:
	bA = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if bA == 0 {
		goto aP
	}
	dd = Fn12489(m, f, bA, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aq = dd
aQ:
	if aq == 0 {
		goto aR
	}
	dm = Fn12635(m, d, f, r, ap, aq)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[do].(func(*base.Module, int32))(m, aq)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	W = dm & bz
g:
	bB = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if bB != 0 {
		ap = bB
		bz = W
		goto aO
	}
	aP = W
	goto aL
aP:
	db = Fn12689(m, 9357320)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aq = db
	goto aQ
aR:
	if d != 0 {
		goto aS
	}
	V = 0
	Fn12269(m, V, V, V, 23, V)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	W = V
	goto g
aS:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if df&2 != 0 {
		goto aT
	}
	aO = 0
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12269(m, aO, di, dj, 23, aO)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	W = aO
	goto g
aT:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12391(m, dg)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	W = 0
	goto g
aM:
	ar = bC
	bD = aP
aU:
	bE = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if bE != 0 {
		goto aV
	}
	bF = 0
aW:
	dr = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ds = Fn12637(m, d, f, r, bF, ar, dr)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bG = ds & bD
	bH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bH != 0 {
		ar = bH
		bD = bG
		goto aU
	}
	aQ = bG
	goto aN
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = dq
	goto aW
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	dv = *(*int32)(unsafe.Add(a, uint32(aS)+36))
	*(*int32)(unsafe.Add(a, uint32(aS)+36)) = 0
	bL = dv
	bM = aS
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(bM)+36)) = bL
	goto am
L:
	Fn1365(m, k+16)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn11320(m, k+16)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto M
N:
	bO = 3
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	goto Q
R:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if bP != 0 {
		goto aX
	}
aY:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bQ != 0 {
		goto aZ
	}
p:
	dK = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[dK].(func(*base.Module, int32))(m, j)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto S
aX:
	dG = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[dG].(func(*base.Module, int32))(m, bP)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aY
aZ:
	dI = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[dI].(func(*base.Module, int32))(m, bQ)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn4154(m *base.Module, l0 int32) {
	a := m.M
	var K, b, L, i, N, j, O, k, P, Q, l, R, n, S, o, T int32
	var U, p, V, W, q, X, Y, Z, r, s, aa, ab, ac, ad, t, u int32
	var ae, af, g, ag, ah, ai, aj, ak, al, am, an, ao, v, w, ap, aq int32
	var ar, x, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, y, aT int32
	var aU, aV, aW, aX, aY, h, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, z, bs, bt, d, bu, bv, A, bw, B, bx, by, C, bz int32
	var e, bA, bB, D, bC, E, bD, bE, bF, F, bG, f, bH, bI, G, bJ int32
	var H, bK, bL, bM, bN int32
	var bO, I, J int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = am, as, aA, aF, aK, aQ, aV, a0, a5, ba, bf, bk, bp
	K = m.G0
	b = K - 688
	m.G0 = b
	Fn7601(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 8762133
	i = 8760147
	N = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if N&1 != 0 {
		goto f
	}
	j = 8929614
g:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if O != 0 {
		goto h
	}
	k = j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = k
	Fn7603(m, 2, b+640)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 8656648
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	if Q != 0 {
		goto j
	}
	l = 8929614
k:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if R&1 != 0 {
		goto l
	}
	n = 8929614
m:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if S != 0 {
		goto n
	}
	o = 8929614
o:
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = o
	Fn7603(m, 2, b+624)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 8844209
	U = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if U != 0 {
		goto p
	}
	p = 8930265
q:
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = p
	Fn7603(m, 2, b+608)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 8844198
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if W != 0 {
		goto r
	}
	q = 8929614
s:
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = q
	Fn7603(m, 2, b+592)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 8840378
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 9028267
	Fn7603(m, 2, b+576)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if Z == 1 {
		goto t
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if ad != 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = 0
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if base.B2i32(t == u)&base.B2i32(ae == 1) == u {
		goto u
	}
	g = Fn9960(m, 9205407, 12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 9087067
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 8624493
	Fn7603(m, 2, b+544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 8715082
	Fn7603(m, 2, b+528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = al
	am = Fn9116(m, b+656, 32, 8433263, b+512)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 8507441
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = b + 656
	Fn7603(m, 2, b+496)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if aq != 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = w - ar
w:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = x
	as = Fn9116(m, b+656, 32, 8433263, b+480)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 8543668
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b + 656
	Fn7603(m, 2, b+464)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = av - (ax + az)
	aA = Fn9116(m, b+656, 32, 8963206, b+448)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 8397512
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 656
	Fn7603(m, 2, b+432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aE
	aF = Fn9116(m, b+656, 32, 8428696, b+416)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 8397469
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = b + 656
	Fn7603(m, 2, b+400)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[17]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = Fn9116(m, b+656, 32, 8428696, b+384)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 8397481
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 656
	Fn7603(m, 2, b+368)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aN == 0 {
		h = c
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if aO == 0 {
		h = c
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aP - c - 144
	aQ = Fn9116(m, b+656, 32, 8428696, b+352)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 8397495
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b + 656
	Fn7603(m, 2, b+336)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+136))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aT - aU
	aV = Fn9116(m, b+656, 32, 8428696, b+320)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8397452
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 656
	Fn7603(m, 2, b+304)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[16]))
	h = aY
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = Fn9116(m, b+656, 32, 8433263, b+288)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8502057
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b + 656
	Fn7603(m, 2, b+272)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[16]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a4
	a5 = Fn9116(m, b+656, 32, 8433263, b+256)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8496816
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b + 656
	Fn7603(m, 2, b+240)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[16]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a9
	ba = Fn9116(m, b+656, 32, 8433263, b+224)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8496553
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 656
	Fn7603(m, 2, b+208)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = be
	bf = Fn9116(m, b+656, 32, 8433263, b+192)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 8501829
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 656
	Fn7603(m, 2, b+176)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[16]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = Fn9116(m, b+656, 32, 8433263, b+160)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8501794
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 656
	Fn7603(m, 2, b+144)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[16]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = Fn9116(m, b+656, 32, 8433263, b+128)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8501813
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 656
	Fn7603(m, 2, b+112)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bt = *(*int32)(unsafe.Add(a, _consts[16]))
	bO = *(*int64)(unsafe.Add(a, uint32(bt)+56))
	d = Fn126(m, z+16, bs, bO, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8821060
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d + 16
	Fn7603(m, 2, b+96)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&64 != 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	B = bw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto d
	}
	if A&128 != 0 {
		goto x
	}
	Fn9443(m, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
d:
	by = *(*int32)(unsafe.Add(a, _consts[16]))
	I = *(*int64)(unsafe.Add(a, uint32(by)+64))
	if I != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8818017
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8821018
	Fn7603(m, 2, b - -64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
c:
	bF = *(*int32)(unsafe.Add(a, _consts[16]))
	J = *(*int64)(unsafe.Add(a, uint32(bF)+72))
	if J != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8818017
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8821036
	Fn7603(m, 2, b+32)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
b:
	Fn7604(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		m.G0 = b + 688
		return
	}
a:
	return
f:
	j = i
	goto g
h:
	k = i
	goto i
j:
	l = 8930265
	goto k
l:
	n = l
	goto m
n:
	o = n
	goto o
p:
	p = 8929614
	goto q
r:
	q = 8930265
	goto s
t:
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	s = 0
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if base.B2i32(r == s)&base.B2i32(aa == 1) == s {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9087067
	*(*int32)(unsafe.Add(a, uint32(b))) = 8624493
	Fn7603(m, 2, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8929070
	Fn7603(m, 2, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 8929070
	Fn7603(m, 2, b+560)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
v:
	x = w
	goto w
x:
	Fn28045(m, d)
	a = m.M
	goto d
y:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e = Fn126(m, C+16, bz, I, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8821018
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e + 16
	Fn7603(m, 2, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	E = bC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto c
	}
	if D&128 != 0 {
		goto B
	}
	Fn9443(m, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto c
B:
	Fn28045(m, e)
	a = m.M
	goto c
z:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	f = Fn126(m, F+16, bG, J, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8821036
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f + 16
	Fn7603(m, 2, b+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G&64 != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	if G&128 != 0 {
		goto C
	}
	Fn9443(m, f)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
C:
	Fn28045(m, f)
	a = m.M
	goto b
}
func Fn4251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, ar, b, G, H, p, q, as, at, au, av, I, J, c, d, K int32
	var aw, ax, ay, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, j, L int32
	var aJ, N, aK, aL, aM, aN, aO, e, aP, aQ, aR, r, s, t, u, aS int32
	var O, P, aT, aU, aV, aW, v, w, x, aX, y, Q, R, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, S, T, U, V, W, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, X, Y, Z, aa, ab, bm int32
	var bn, bo, bp, bq, br, i, z, bs, bt, ac, bu, bv, bw, bx, by, bz int32
	var k, ad, A, ae, af, B, h, bA, f, bB, C, bC, ag, n, bD, bE int32
	var ah, bF, bG, bH, ai, bI, aj, bJ, bK, bL, l, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, ak, D, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, al, am, E, an, ao, b8, F, b9, ca, cb, cc, cd, ap int32
	var aq, ce int64
	_, _, _, _, _, _ = at, aw, ay, bG, bU, bX
	o = 0
	ar = m.G0
	b = ar - 320
	m.G0 = b
	G = -1
	H = o
	p = o
	q = o
l:
	if G != 1 {
		goto m
	}
	c = p
	d = q
	K = H
n:
	if K == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = c
	*(*int32)(unsafe.Add(a, _consts[20])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	Fn11876(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn11877(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn11862(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 320
	return ap
p:
	cc = *(*int32)(unsafe.Add(a, uint32(D)+132))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ap = cd
	goto f
a:
	b7 = int32(m.ExcTag)
	ce = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b7 == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	l = Fn4172(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.MemoryCopy(m, l+4, g, int32(156))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn9488(m, g)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bO == 1 {
		goto s
	}
t:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if bR == 1 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	bS = Fn11214(m, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	bU = 25545848
	bV = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = ak
	D = Fn4252(m, l, ak, b+63)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	bX = Fn11214(m, bS)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if bZ == 1 {
		goto w
	}
x:
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if b0 == 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn11876(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn11877(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto p
b:
	br = *(*int32)(unsafe.Add(a, uint32(g)+128))
	i = *(*int32)(unsafe.Add(a, uint32(br)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bs&64 == 0 {
		goto A
	}
B:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+84))
	bu = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	Fn11621(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn9443(m, g)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if bx&64 == 0 {
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if by != 2 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if bz == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 160 <= uint32(ad-A) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	ae = 176
	af = ad - k
	if uint32(af) <= uint32(ae) {
		goto D
	}
	B = af
E:
	h = Fn9490(m, B)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[23])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + B
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 176
	f = h + 16
F:
	base.MemoryCopy(m, f, l3, int32(156))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bB == 2 {
		goto G
	}
H:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n == 0 {
		goto h
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bD&64 != 0 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bE + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	ah = Fn9493(m, 1, 4, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	bG = Fn11292(m, 25639432, e, b+232)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai&64 != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = bI - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto d
	}
	if ai&128 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn9443(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn11876(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn11877(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ap = i
	goto f
i:
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bi != 0 {
		goto g
	}
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	bj = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 280
	bk = Fn12031(m, bj, 8, b+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	X = *(*int32)(unsafe.Add(a, _consts[26]))
	Y = *(*int32)(unsafe.Add(a, _consts[27]))
	if Y == 0 {
		goto J
	}
	aa = Y
K:
	if uint32(X) <= 76 {
		goto L
	}
	ab = 0
M:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[28]))))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	bo = Fn27883(m, bm+24459168, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	bp = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	Fn4144(m, 4, 9243454, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
N:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+248)))
	if bf != 2 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[16]))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(bg)+89)) = uint8(bh)
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	as = 1
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(as)
	at = 25638312
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = b - -64
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	I = b - -64
	J = b + 56
	if J != 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(I))) = J
		c = av
		d = au
		K = 0
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aw = 25637712
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ax | 270436
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, _consts[31])) = l0
	ay = 25637661
	az = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	aA = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, _consts[33]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aC&64 == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[33])) = l1
	g = Fn11485(m, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(az)
	Fn9842(m, aB)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = d
	*(*int32)(unsafe.Add(a, _consts[19])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	Fn9690(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	j = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L&64 != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	N = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto e
	}
	if L&128 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	Fn9443(m, j)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aL&64 == 0 {
		goto R
	}
S:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+128))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	e = Fn9466(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aQ = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aQ
	aR = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(aR)
	r = e + 23
	s = l2
	t = 24
T:
	u = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(r-u))) = uint8(aS)
	O = r + u
	P = int32(uint32(s) >> 4)
	if P != 0 {
		r = O
		s = P
		t = t + u
		goto T
	}
	aT = 58
	*(*uint8)(unsafe.Add(a, uint32(O-1))) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if aU&64 == 0 {
		v = l3
		goto j
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aV != 2 {
		v = l3
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	v = aW
j:
	w = v
	x = t
U:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(x+e))) = uint8(aX)
	y = x + 1
	Q = int32(uint32(w) >> 4)
	if Q != 0 {
		w = Q
		x = y
		goto U
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(y+e))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y - 16
	if l5 == R {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aY&1 == 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if aZ&1 != 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a0 == 2 {
		goto V
	}
W:
	a2 = *(*int32)(unsafe.Add(a, _consts[16]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+89)))
	if a3 != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	a4 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 248
	a5 = Fn12031(m, a4, 7, b+48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != -1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	if T == 0 {
		goto X
	}
	V = T
Y:
	if uint32(S) <= 76 {
		goto Z
	}
	W = 0
aa:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[28]))))
	a8 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	a9 = Fn27883(m, a7+24459168, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	ba = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	Fn4144(m, 4, 9243349, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
O:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD + 1
	goto P
Q:
	Fn28045(m, j)
	a = m.M
	goto e
R:
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aM + 1
	goto S
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if a1 != 0 {
		goto b
	}
	goto W
X:
	U = 25711880
	*(*int32)(unsafe.Add(a, _consts[27])) = U
	V = U
	goto Y
Z:
	W = S
	goto aa
J:
	Z = 25711880
	*(*int32)(unsafe.Add(a, _consts[27])) = Z
	aa = Z
	goto K
L:
	ab = X
	goto M
A:
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bt + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 160
	f = A
	goto F
D:
	B = ae
	goto E
G:
	C = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if C != 0 {
		goto ab
	}
ac:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ag
	goto H
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bC + 1
	goto ac
I:
	Fn28045(m, e)
	a = m.M
	goto d
s:
	bP = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = bP
	bQ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l)+276)) = bQ
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	goto x
y:
	b1 = 0
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+268))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+276))
	Fn11868(m, b2, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto z
q:
	al = int32(ce)
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(al+4)))
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	an = b + 56
	ao = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ao == 0 {
		goto k
	}
	if an == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b8 == an {
		goto ad
	}
	F = 0
ae:
	if F != 0 {
		goto af
	}
	Fn12165(m, E, am)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	F = ao
	goto ae
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+312))
	G = F
	H = am
	p = b9
	q = ca
	goto l
}
func Fn7302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, bU, b, aJ, ab, bV, ac, bW, bX, aK, aL, bY, ad, ae, af, bZ int32
	var r, b0, b1, b2, s, ag, ah, b3, b4, b5, b6, b7, aM, b8, t, ai int32
	var aN, b9, aO, aj, aP, G, H, ca, aQ, cb, cc, aR, ak, aS, al, h int32
	var aT, aU, aV, cd, ce, u, am, aW, cf, aX, an, aY, I, J, cg, aZ int32
	var ch, ci, a0, ao, a1, ap, i, a2, a3, a4, v, K, L, cj, w, j int32
	var ck, aq, a5, cl, cm, x, N, a6, a7, a8, cn, co, k, a9, cp, cq int32
	var O, cr, cs, ba, ct, y, bb, z, P, bc, ar, bd, be, bf, bg, bh int32
	var bi, as, at, bj, bk, bl, bm, f, Q, cu, au, av, l, aw, g, bn int32
	var bo, bp, bq, cv, A, R, cw, br, ax, cx, bs, ay, bt, az, bu, cy int32
	var cz, c, B, bv, bw, bx, cA, cB, n, by, aA, cC, S, bz, cD, cE int32
	var bA, cF, cG, bB, cH, cI, cJ, bC, T, cK, cL, bD, cM, o, bE, bF int32
	var cN, U, e, cO, cP, cQ, aB, cR, cS, cT, bG, p, aC, C, D, cU int32
	var bH, cV, bI, V, bJ, W, cW, cX, E, X, bK, cY, cZ, c0, bL, c1 int32
	var bM, c2, bN, bO, Y, c3, c4, bP, aD, q, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, Z, df, dg, dh, di, dj, dk, dl, F, dm, dn, do int32
	var dp, dq, dr, aa, bQ, ds, dt, du, aE, bR, bS, dv, bT, dw, aF, aG int32
	var aH, aI, dx int32
	_, _, _, _ = cd, c8, dc, di
	d = 0
	bU = m.G0
	b = bU - 48
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+46)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab-4) <= 4294967292 {
		goto C
	}
	ac = l0 + 48
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bW == 6 {
		goto D
	}
	aK = 1
	aL = Fn9547(m, ac, aK)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aL != 0 {
		ad = aL
		goto m
	}
	aF = 4
	aG = 9
	aH = ac
	aI = aK
n:
	Fn9530(m, aG, aI, 0, aF, aH)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
C:
	Fn9529(m, 1, 3)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		aF = d
		aG = aJ
		aH = d
		aI = d
		goto n
	}
a:
	return
m:
	ae = 1
	if ab == ae {
		goto E
	}
	af = l0 - -64
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bZ != 7 {
		goto F
	}
	if ab != 3 {
		s = af
		ag = ae
		ah = d
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if b0 != 0 {
		goto G
	}
	Fn11806(m, r+8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
H:
	s = af
	ag = 0
	ah = l0 + 80
o:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if b3 != 7 {
		goto I
	}
J:
	aM = *(*int32)(unsafe.Add(a, _consts[39]))
	b8 = *(*int32)(unsafe.Add(a, _consts[40]))
	t = *(*int32)(unsafe.Add(a, uint32(b8)+200))
	ai = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ai+(aN|b9)<<2)))
	if aO == -1 {
		goto K
	}
	aj = aO + ai
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if aP == t {
		al = aj
		goto p
	}
	G = aj
	H = aP
L:
	ca = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if ca != aN {
		goto g
	}
	if H == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aQ != cb {
		goto g
	}
	cc = Fn28009(m, H+16, t+16, aQ)
	a = m.M
	if cc == 0 {
		al = G
		goto p
	}
g:
	aR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aR == -1 {
		goto M
	}
	ak = aR + ai
	aS = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if aS != t {
		G = ak
		H = aS
		goto L
	}
	al = ak
p:
	h = al
q:
	if h != 0 {
		goto N
	}
O:
	cd = 25638224
	ce = *(*int32)(unsafe.Add(a, _consts[40]))
	u = *(*int32)(unsafe.Add(a, uint32(ce)+200))
	am = *(*int32)(unsafe.Add(a, _consts[41]))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cf = *(*int32)(unsafe.Add(a, _consts[42]))
	aX = *(*int32)(unsafe.Add(a, uint32(am+(aW|cf)<<2)))
	if aX == -1 {
		goto P
	}
	an = aX + am
	aY = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if aY == u {
		ap = an
		goto r
	}
	I = an
	J = aY
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cg != aW {
		goto h
	}
	if J == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aZ != ch {
		goto h
	}
	ci = Fn28009(m, J+16, u+16, aZ)
	a = m.M
	if ci == 0 {
		ap = I
		goto r
	}
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if a0 == -1 {
		goto R
	}
	ao = a0 + am
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if a1 != u {
		I = ao
		J = a1
		goto Q
	}
	ap = ao
r:
	i = ap
s:
	if i == 0 {
		goto i
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a2 != 12 {
		v = i
		K = a2
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if a4 == 0 {
		goto i
	}
	v = a3
	K = a4
j:
	if K != 7 {
		goto S
	}
	L = ad + 16
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(cj)+24))
	j = Fn9493(m, 4, w+1, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if a5 != 0 {
		goto T
	}
U:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(j+w<<2))) = z
	P = Fn28022(m, L)
	a = m.M
	if P == z {
		f = z
		goto t
	}
	bc = 0
	if P != 1 {
		goto V
	}
	bj = bc
	bk = z
W:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bj+L))))
	if uint32((bl-48)&255) < 10 {
		goto X
	}
	bm = base.B2i32(uint32((bl&223-65)&255) < 26)
Y:
	f = bm + bk
t:
	Q = Fn9493(m, 12, f, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	au = f * 12
	if au != 0 {
		goto Z
	}
aa:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 10 <= uint32((av-48)&255) {
		goto ab
	}
ac:
	l = Q
	aw = av
	g = L
u:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aw)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 0
	bo = l + 4
	bp = 58
	*(*int32)(unsafe.Add(a, uint32(bo))) = base.B2i32(bn == bp)
	bq = l + 12
	if bn != bp {
		A = g + 1
		goto v
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cv != 58 {
		A = g + 2
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 2
	A = g + 3
v:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((R-48)&255) < 10 {
		l = bq
		aw = R
		g = A
		goto u
	}
	if uint32((R&-33-65)&255) < 26 {
		l = bq
		aw = R
		g = A
		goto u
	}
ad:
	if s == 0 {
		goto ae
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	br = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	ax = Fn9495(m, Q, 12, f+br+1, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bs = 12
	ay = ax + f*bs
	bt = br * bs
	if bt != 0 {
		goto af
	}
ag:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	bu = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if bu == 0 {
		U = ay
		e = ax
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(az)+16))
	c = ay
	B = cz
	bv = bu
ah:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	if bw != 6 {
		goto ai
	}
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	n = 0
	by = cB
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aA = Fn9499(m, by+16)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	S = Fn28022(m, aA)
	a = m.M
	if S == 0 {
		goto d
	}
	bz = aA + S - 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if cD != 58 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cE + bA
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(cF)
	if S == bA {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = cG + S - 2
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if cH != 58 {
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cI + 1
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(cJ)
d:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bC)
	T = c + 12
	if n == bC {
		o = T
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cK&64 != 0 {
		o = T
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	bD = cL - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		o = T
		goto e
	}
	Fn9443(m, n)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	o = T
e:
	bE = bv - 1
	if bE != 0 {
		c = o
		B = B + (cy<<1&8 ^ 24)
		bv = bE
		goto ah
	}
	U = o
	e = ax
w:
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 0
	cO = 45
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cO)
	cP = Fn11261(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cP
b:
	aB = Fn8919(m, w, j, e, b+40, b+36, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	switch aB + 2 {
	case 0:
		goto b
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	if aB == 1 {
		goto am
	}
	bG = aB
an:
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(bG)
	p = b + 46
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aC != 0 {
		goto ap
	}
	bI = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	V = Fn28022(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(bJ == 48)&base.B2i32(1 < uint32(V)) != 0 {
		goto k
	}
	if 57 < base.I32_extend8_s(bJ) {
		goto k
	}
	W = 0
	cW = Fn11638(m, p, V, b+12, W, W, W, W)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 4 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bK = 0
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cY&4 != 0 {
		goto ar
	}
	bM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+(c2|X)<<2)))
	if bN == -1 {
		aD = bK
		goto l
	}
	bO = bN
as:
	Y = bO + bM
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if c3 != X {
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if c4 != 0 {
		goto x
	}
	q = Y
y:
	if q != 0 {
		goto at
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = Fn11307(m, da, db, b+16)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto b
D:
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bX
	goto m
E:
	s = 0
	ag = ae
	ah = d
	goto o
F:
	aF = 6
	aG = 9
	aH = af
	aI = 2
	goto n
G:
	Fn9640(m, r, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto H
ae:
	bF = Fn9491(m, Q, au+12)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	U = bF + f*12
	e = bF
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
I:
	b4 = *(*int32)(unsafe.Add(a, _consts[40]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+292))
	b6 = Fn9860(m, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto i
	}
	goto J
K:
	h = 0
	goto q
M:
	h = 0
	goto q
N:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aT != 12 {
		v = h
		K = aT
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if aV != 0 {
		v = aU
		K = aV
		goto j
	}
	goto O
P:
	i = 0
	goto s
R:
	i = 0
	goto s
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
T:
	cl = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	x = cm
	N = d
	a6 = a5
au:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if a7 != 6 {
		goto av
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	k = 0
	a9 = co
aw:
	cp = Fn9499(m, a9+16)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+N<<2))) = cp
	O = N + 1
	if k == 0 {
		y = O
		goto f
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cr&64 != 0 {
		y = O
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = cs - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		y = O
		goto f
	}
	Fn9443(m, k)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	y = O
f:
	bb = a6 - 1
	if bb != 0 {
		x = x + (cl<<1&8 ^ 24)
		N = y
		a6 = bb
		goto au
	}
	goto U
av:
	if a7 == 0 {
		y = N
		goto f
	}
	a8 = Fn11655(m, x)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	k = a8
	a9 = a8
	goto aw
V:
	ar = bc
	bd = z
ax:
	be = ar + ad
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+16))))
	if uint32((bf-48)&255) < 10 {
		goto ay
	}
	bg = base.B2i32(uint32((bf&223-65)&255) < 26)
az:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(be+17))))
	if uint32((bh-48)&255) < 10 {
		goto aA
	}
	bi = base.B2i32(uint32((bh&223-65)&255) < 26)
aB:
	as = bg + bd + bi
	at = ar + 2
	if P&-2 != at {
		ar = at
		bd = as
		goto ax
	}
	if P&1 == 0 {
		f = as
		goto t
	}
	bj = at
	bk = as
	goto W
ay:
	bg = 1
	goto az
aA:
	bi = 1
	goto aB
X:
	bm = 1
	goto Y
Z:
	base.MemoryFill(m, Q, int32(0), au)
	goto aa
ab:
	if 25 < uint32((av&-33-65)&255) {
		goto ad
	}
	goto ac
af:
	base.MemoryFill(m, ay, int32(0), bt)
	goto ag
ai:
	if bw == 0 {
		o = c
		goto e
	}
	bx = Fn11655(m, B)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	n = bx
	by = bx
	goto aj
ak:
	if ag != 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	dm = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if dm != 0 {
		goto aC
	}
	Fn11806(m, F+8)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 4
	dq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = dq
z:
	if e == 0 {
		goto A
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dr == 45 {
		goto A
	}
	aa = e + 12
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	if bQ != 0 {
		goto aE
	}
aF:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dt != 45 {
		aa = aa + 12
		goto aD
	}
A:
	Fn9443(m, e)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	if 0 < w {
		goto aG
	}
aH:
	Fn9443(m, j)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto c
al:
	cS = *(*int32)(unsafe.Add(a, _consts[43]))
	cT = *(*int32)(unsafe.Add(a, uint32(e+cS*12)+8))
	p = cT
	goto ao
am:
	bG = 45
	goto an
ap:
	C = Fn28022(m, aC)
	a = m.M
	D = Fn9490(m, C&-8+24)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	bH = D + 16
	if C != 0 {
		goto aI
	}
aJ:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(C+bH))) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	bI = 262
	goto aq
aI:
	base.MemoryCopy(m, bH, aC, C)
	goto aJ
k:
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn11258(m, de, p, V)
	a = m.M
	if Z != 0 {
		goto aK
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, dk, p, V, b+16)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto b
l:
	q = aD
	goto y
ar:
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if uint32(X) < uint32(cZ) {
		goto aL
	}
aM:
	q = 0
	goto y
aL:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bL = c0 + X<<4
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+8)))
	if c1 != 0 {
		aD = bL
		goto l
	}
	goto aM
aN:
	aD = bK
	goto l
x:
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bP != -1 {
		bO = bP
		goto as
	}
	goto aN
at:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if c5 != 7 {
		goto aO
	}
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	c8 = Fn11309(m, c7, b+16)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto b
aO:
	Fn11651(m, q)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aP
aK:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if df != 7 {
		goto aQ
	}
aR:
	dh = *(*int32)(unsafe.Add(a, uint32(Z)))
	di = Fn11309(m, dh, b+16)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto b
aQ:
	Fn11651(m, Z)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aR
aC:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9640(m, F, dn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto z
aE:
	Fn9443(m, bQ)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aF
aG:
	aE = j
	bR = w
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bS != 0 {
		goto aT
	}
B:
	bT = bR - 1
	if bT != 0 {
		aE = aE + 4
		bR = bT
		goto aS
	}
	goto aH
aT:
	Fn9443(m, bS)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto B
	goto B
}
func Fn7673(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, dQ, b, bf, dR, bg, p, x, bh, dS, dT, dU, c, bi, bj, bk int32
	var bl, dV, s, t, dW, dX, bm, dY, dZ, d, bn, y, bo, H, I, bp int32
	var d0, bq, d1, br, J, bs, K, d2, d3, d4, bt, L, N, bu, d5, bv int32
	var d6, bw, O, bx, P, d7, d8, by, bz, d9, bA, bB, ea, eb, ec, bC int32
	var e, ed, ee, Q, z, bD, R, S, bE, ef, bF, eg, bG, T, bH, U int32
	var eh, V, A, bI, W, X, bJ, ei, bK, ej, bL, Y, bM, Z, ek, el int32
	var em, en, bN, aa, ab, bO, eo, bP, ep, bQ, ac, bR, ad, eq, er, bS int32
	var bT, es, bU, bV, et, eu, ev, bW, f, ew, ex, ey, bX, ae, af, bY int32
	var ez, bZ, eA, b0, ag, b1, ah, eB, eC, b2, b3, eD, b4, b5, eE, eF int32
	var eG, b6, g, eH, eI, ai, B, b7, aj, ak, b8, eJ, b9, eK, ca, al int32
	var cb, am, eL, an, r, cc, ao, ap, cd, eM, ce, eN, cf, aq, cg, ar int32
	var eO, eP, eQ, eR, ch, as, at, ci, eS, cj, eT, ck, au, cl, av, eU int32
	var eV, cm, cn, eW, co, cp, eX, eY, eZ, cq, h, e0, cr, cs, aw, ax int32
	var ct, e1, cu, e2, cv, ay, cw, az, e3, e4, e5, cx, aA, aB, cy, e6 int32
	var cz, e7, cA, aC, cB, aD, e8, e9, cC, cD, fa, cE, cF, fb, fc, fd int32
	var cG, i, fe, ff, C, D, cH, aE, aF, cI, fg, cJ, fh, cK, aG, cL int32
	var aH, fi, fj, fk, cM, aI, aJ, cN, fl, cO, fm, cP, aK, cQ, aL, fn int32
	var fo, cR, cS, fp, cT, cU, fq, fr, fs, cV, j, ft, fu, aM, q, cW int32
	var aN, aO, cX, fv, cY, fw, cZ, aP, c0, aQ, fx, fy, fz, c1, aR, aS int32
	var c2, fA, c3, fB, c4, aT, c5, aU, fC, fD, c6, c7, fE, c8, c9, fF int32
	var fG, fH, da, k, fI, db, dc, aV, aW, dd, fJ, de, fK, df, aX, dg int32
	var aY, fL, fM, fN, dh, aZ, a0, di, fO, dj, fP, dk, a1, dl, a2, fQ int32
	var fR, dm, dn, fS, do, dp, fT, fU, fV, dq, l, fW, fX, E, F, dr int32
	var a3, a4, ds, fY, dt, fZ, du, a5, dv, a6, f0, dw, dx, dy, a7, a8 int32
	var dz, f1, dA, f2, dB, a9, dC, ba, f3, f4, f5, f6, dD, bb, bc, dE int32
	var f7, dF, f8, dG, bd, dH, be, f9, ga, dI, dJ, gb, dK, dL, gc, gd int32
	var ge, dM, n, gf, gg, gh, u, v, gi, gj, dN, gk, dO, G, gl, dP int32
	var gm, gn, o int32
	w = 0
	dQ = m.G0
	b = dQ - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bf == w {
		goto U
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = w
	p = dR
	x = w
	bh = bf
V:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dS&4 != 0 {
		goto W
	}
	dT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = dT
	bi = dU
	bj = x
	bk = p + 24
X:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bl == 0 {
		goto n
	}
	if c == 0 {
		goto Y
	}
	if bl == 10 {
		goto Z
	}
	d = p
aa:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bn == 9 {
		goto ab
	}
	Q = bn
ac:
	if Q == 4 {
		goto ad
	}
	V = Q
ae:
	if V != 6 {
		ai = V
		goto o
	}
	A = c + 16
	bI = 8615630
	if A == bI {
		goto af
	}
	W = A
	X = bI
	bJ = 6
ag:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[44]))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[44]))))
	if bK == bL {
		goto ah
	}
	Z = bK - bL
p:
	if Z != 0 {
		goto ai
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ek - 6 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b2 == 10 {
		goto al
	}
	b4 = d
	b5 = b2
am:
	switch b5&255 - 2 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	case 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	case 8, 9, 13, 15:
		goto av
	case 10:
		goto aw
	case 11:
		goto ax
	case 12:
		goto ay
	case 14:
		goto az
	case 16:
		goto aA
	case 17:
		goto aB
	default:
		b6 = 8710982
	}
aC:
	g = b6
c:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn11880(m, 8681203, b+80)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
b:
	gh = *(*int32)(unsafe.Add(a, _consts[45]))
	if gh == 0 {
		goto n
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if v == u {
		o = u
		goto l
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if gi&64 != 0 {
		o = u
		goto l
	}
	gj = *(*int32)(unsafe.Add(a, uint32(v)))
	dN = gj - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = dN
	if dN != 0 {
		o = u
		goto l
	}
	Fn9443(m, v)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	o = u
l:
	m.G0 = b + 304
	return o
U:
	o = w
	goto l
aD:
	G = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if G == 0 {
		goto aE
	}
	gl = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dP = gl - 2
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dP
	gm = 0
	*(*uint8)(unsafe.Add(a, uint32(G+dP)+16)) = uint8(gm)
	gn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	o = gn
	goto l
W:
	c = bg
	bi = x
	bj = x + 1
	bk = p + 16
	goto X
n:
	dO = bh - 1
	if dO != 0 {
		bg = c
		p = bk
		x = bj
		bh = dO
		goto V
	}
	goto aD
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	Fn11880(m, 8683415, b)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if t == s {
		o = s
		goto l
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dW&64 != 0 {
		o = s
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	bm = dX - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		o = s
		goto l
	}
	Fn9443(m, t)
	a = m.M
	dY = m.ExcPending
	if dY == 0 {
		o = s
		goto l
	}
a:
	return 0
Z:
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	d = dZ + 8
	goto aa
ab:
	y = c + 16
	bo = 8793828
	if y == bo {
		goto aF
	}
	H = y
	I = bo
	bp = 9
aG:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[44]))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[44]))))
	if bq == br {
		goto aH
	}
	K = bq - br
q:
	if K == 0 {
		goto aI
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = ee
	goto ac
aF:
	K = 0
	goto q
aJ:
	K = 0
	goto q
aH:
	J = 1
	bs = bp - J
	if bs != 0 {
		H = H + J
		I = I + J
		bp = bs
		goto aG
	}
	goto aJ
aI:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch d2 - 6 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if by == 10 {
		goto aM
	}
	bA = d
	bB = by
aN:
	switch bB&255 - 2 {
	case 0:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
		goto aR
	case 4:
		goto aS
	case 5:
		goto aT
	case 6:
		goto aU
	case 7:
		goto aV
	case 8, 9, 13, 15:
		goto aW
	case 10:
		goto aX
	case 11:
		goto aY
	case 12:
		goto aZ
	case 14:
		goto a0
	case 16:
		goto a1
	case 17:
		goto a2
	default:
		bC = 8710982
	}
a3:
	e = bC
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn11880(m, 8681203, b+16)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto b
aL:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d4 != 9 {
		goto r
	}
	bt = 8793828
	if y == bt {
		goto a4
	}
	L = y
	N = bt
	bu = 9
a5:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[44]))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[44]))))
	if bv == bw {
		goto a6
	}
	P = bv - bw
s:
	if P != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8793828
	Fn11880(m, 8677907, b+32)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto b
aK:
	Fn7674(m, b+296, c, d)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto b
r:
	Fn7675(m, b+296, c, d)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
a4:
	P = 0
	goto s
a7:
	P = 0
	goto s
a6:
	O = 1
	bx = bu - O
	if bx != 0 {
		L = L + O
		N = N + O
		bu = bx
		goto a5
	}
	goto a7
a1:
	bC = 8705109
	goto a3
aP:
	e = 8780740
	goto d
aO:
	e = 8800673
	goto d
aW:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	e = 8493992
	goto d
a0:
	e = 8896023
	goto d
aZ:
	e = 8891287
	goto d
aT:
	e = 8414685
	goto d
aY:
	e = 8839066
	goto d
aX:
	e = 8839331
	goto d
aV:
	e = 8869551
	goto d
aS:
	e = 8758555
	goto d
aR:
	e = 8494133
	goto d
aQ:
	e = 8459864
	goto d
aU:
	ea = *(*int32)(unsafe.Add(a, uint32(bA)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	e = ec + 16
	goto d
aM:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	bA = bz + 8
	bB = d9
	goto aN
o:
	if ai == 8 {
		goto a8
	}
	an = ai
a9:
	if an != 2 {
		C = an
		goto m
	}
	r = c + 16
	cc = 8632947
	if r == cc {
		goto ba
	}
	ao = r
	ap = cc
	cd = 2
bb:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[44]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[44]))))
	if ce == cf {
		goto bc
	}
	ar = ce - cf
t:
	if ar != 0 {
		goto bd
	}
	Fn11882(m, 8617403, 0)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto b
ai:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = eI
	goto o
ak:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ey != 6 {
		goto u
	}
	bX = 8615630
	if A == bX {
		goto be
	}
	ae = A
	af = bX
	bY = 6
bf:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[44]))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[44]))))
	if bZ == b0 {
		goto bg
	}
	ah = bZ - b0
v:
	if ah != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8615630
	Fn11880(m, 8677907, b+96)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto b
aj:
	Fn7674(m, b+296, c, d)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto b
bh:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch el - 6 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bS == 10 {
		goto bk
	}
	bU = d
	bV = bS
bl:
	switch bV&255 - 2 {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	case 4:
		goto bq
	case 5:
		goto br
	case 6:
		goto bs
	case 7:
		goto bt
	case 8, 9, 13, 15:
		goto bu
	case 10:
		goto bv
	case 11:
		goto bw
	case 12:
		goto bx
	case 14:
		goto by
	case 16:
		goto bz
	case 17:
		goto bA
	default:
		bW = 8710982
	}
bB:
	f = bW
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn11880(m, 8681203, b+48)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto b
ad:
	z = c + 16
	bD = 8695087
	if z == bD {
		goto bC
	}
	R = z
	S = bD
	bE = 4
bD:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[44]))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[44]))))
	if bF == bG {
		goto bE
	}
	U = bF - bG
w:
	if U == 0 {
		goto bh
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = eh
	goto ae
bC:
	U = 0
	goto w
bF:
	U = 0
	goto w
bE:
	T = 1
	bH = bE - T
	if bH != 0 {
		R = R + T
		S = S + T
		bE = bH
		goto bD
	}
	goto bF
af:
	Z = 0
	goto p
bG:
	Z = 0
	goto p
ah:
	Y = 1
	bM = bJ - Y
	if bM != 0 {
		W = W + Y
		X = X + Y
		bJ = bM
		goto ag
	}
	goto bG
bj:
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if en != 4 {
		goto x
	}
	bN = 8695087
	if z == bN {
		goto bH
	}
	aa = z
	ab = bN
	bO = 4
bI:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[44]))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[44]))))
	if bP == bQ {
		goto bJ
	}
	ad = bP - bQ
y:
	if ad != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8695087
	Fn11880(m, 8677907, b - -64)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto b
bi:
	Fn7674(m, b+296, c, d)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto b
x:
	Fn7675(m, b+296, c, d)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto b
bH:
	ad = 0
	goto y
bK:
	ad = 0
	goto y
bJ:
	ac = 1
	bR = bO - ac
	if bR != 0 {
		aa = aa + ac
		ab = ab + ac
		bO = bR
		goto bI
	}
	goto bK
bz:
	bW = 8705109
	goto bB
bn:
	f = 8780740
	goto e
bm:
	f = 8800673
	goto e
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	f = 8493992
	goto e
by:
	f = 8896023
	goto e
bx:
	f = 8891287
	goto e
br:
	f = 8414685
	goto e
bw:
	f = 8839066
	goto e
bv:
	f = 8839331
	goto e
bt:
	f = 8869551
	goto e
bq:
	f = 8758555
	goto e
bp:
	f = 8494133
	goto e
bo:
	f = 8459864
	goto e
bs:
	et = *(*int32)(unsafe.Add(a, uint32(bU)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	f = ev + 16
	goto e
bk:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+16)))
	bU = bT + 8
	bV = es
	goto bl
u:
	Fn7675(m, b+296, c, d)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto b
be:
	ah = 0
	goto v
bL:
	ah = 0
	goto v
bg:
	ag = 1
	b1 = bY - ag
	if b1 != 0 {
		ae = ae + ag
		af = af + ag
		bY = b1
		goto bf
	}
	goto bL
aA:
	b6 = 8705109
	goto aC
ao:
	g = 8780740
	goto c
an:
	g = 8800673
	goto c
av:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	g = 8493992
	goto c
az:
	g = 8896023
	goto c
ay:
	g = 8891287
	goto c
as:
	g = 8414685
	goto c
ax:
	g = 8839066
	goto c
aw:
	g = 8839331
	goto c
au:
	g = 8869551
	goto c
ar:
	g = 8758555
	goto c
aq:
	g = 8494133
	goto c
ap:
	g = 8459864
	goto c
at:
	eE = *(*int32)(unsafe.Add(a, uint32(b4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	g = eG + 16
	goto c
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+16)))
	b4 = b3 + 8
	b5 = eD
	goto am
m:
	if C == 3 {
		goto bM
	}
	aM = C
bN:
	if aM != 10 {
		E = aM
		goto z
	}
	q = c + 16
	cW = 8894250
	if q == cW {
		goto bO
	}
	aN = q
	aO = cW
	cX = 10
bP:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+uint32(_consts[44]))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[44]))))
	if cY == cZ {
		goto bQ
	}
	aQ = cY - cZ
A:
	if aQ == 0 {
		goto bR
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if db != 10 {
		E = db
		goto z
	}
	dc = 8552448
	if q == dc {
		goto bS
	}
	aV = q
	aW = dc
	dd = 10
bT:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[44]))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+uint32(_consts[44]))))
	if de == df {
		goto bU
	}
	aY = de - df
B:
	if aY == 0 {
		goto bV
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = fX
z:
	if E == 11 {
		goto bW
	}
	dw = E
bX:
	if dw != 7 {
		goto C
	}
	dx = c + 16
	dy = 8489827
	if dx == dy {
		goto bY
	}
	a7 = dx
	a8 = dy
	dz = 7
bZ:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+uint32(_consts[44]))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[44]))))
	if dA == dB {
		goto b0
	}
	ba = dA - dB
D:
	if ba != 0 {
		goto C
	}
	Fn11882(m, 8617344, 0)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto b
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cr != 2 {
		C = cr
		goto m
	}
	cs = 8972870
	if r == cs {
		goto b1
	}
	aw = r
	ax = cs
	ct = 2
b2:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[44]))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[44]))))
	if cu == cv {
		goto b3
	}
	az = cu - cv
E:
	if az == 0 {
		goto b4
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = ff
	goto m
b5:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch eP - 6 {
	case 0:
		goto b6
	case 1:
		goto b7
	default:
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cm == 10 {
		goto b8
	}
	co = d
	cp = cm
b9:
	switch cp&255 - 2 {
	case 0:
		goto ca
	case 1:
		goto cb
	case 2:
		goto cc
	case 3:
		goto cd
	case 4:
		goto ce
	case 5:
		goto cf
	case 6:
		goto cg
	case 7:
		goto ch
	case 8, 9, 13, 15:
		goto ci
	case 10:
		goto cj
	case 11:
		goto ck
	case 12:
		goto cl
	case 14:
		goto cm
	case 16:
		goto cn
	case 17:
		goto co
	default:
		cq = 8710982
	}
cp:
	h = cq
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Fn11880(m, 8681203, b+112)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto b
a8:
	B = c + 16
	b7 = 8632826
	if B == b7 {
		goto cq
	}
	aj = B
	ak = b7
	b8 = 8
cr:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[44]))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[44]))))
	if b9 == ca {
		goto cs
	}
	am = b9 - ca
F:
	if am == 0 {
		goto b5
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = eL
	goto a9
cq:
	am = 0
	goto F
ct:
	am = 0
	goto F
cs:
	al = 1
	cb = b8 - al
	if cb != 0 {
		aj = aj + al
		ak = ak + al
		b8 = cb
		goto cr
	}
	goto ct
ba:
	ar = 0
	goto t
cu:
	ar = 0
	goto t
bc:
	aq = 1
	cg = cd - aq
	if cg != 0 {
		ao = ao + aq
		ap = ap + aq
		cd = cg
		goto bb
	}
	goto cu
b7:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eR != 8 {
		goto G
	}
	ch = 8632826
	if B == ch {
		goto cv
	}
	as = B
	at = ch
	ci = 8
cw:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[44]))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[44]))))
	if cj == ck {
		goto cx
	}
	av = cj - ck
H:
	if av != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8632826
	Fn11880(m, 8677907, b+128)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto b
b6:
	Fn7674(m, b+296, c, d)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto b
G:
	Fn7675(m, b+296, c, d)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto b
cv:
	av = 0
	goto H
cy:
	av = 0
	goto H
cx:
	au = 1
	cl = ci - au
	if cl != 0 {
		as = as + au
		at = at + au
		ci = cl
		goto cw
	}
	goto cy
cn:
	cq = 8705109
	goto cp
cb:
	h = 8780740
	goto f
ca:
	h = 8800673
	goto f
ci:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	h = 8493992
	goto f
cm:
	h = 8896023
	goto f
cl:
	h = 8891287
	goto f
cf:
	h = 8414685
	goto f
ck:
	h = 8839066
	goto f
cj:
	h = 8839331
	goto f
ch:
	h = 8869551
	goto f
ce:
	h = 8758555
	goto f
cd:
	h = 8494133
	goto f
cc:
	h = 8459864
	goto f
cg:
	eX = *(*int32)(unsafe.Add(a, uint32(co)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	h = eZ + 16
	goto f
b8:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+16)))
	co = cn + 8
	cp = eW
	goto b9
b1:
	az = 0
	goto E
cz:
	az = 0
	goto E
b3:
	ay = 1
	cw = ct - ay
	if cw != 0 {
		aw = aw + ay
		ax = ax + ay
		ct = cw
		goto b2
	}
	goto cz
b4:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch e3 - 6 {
	case 0:
		goto cA
	case 1:
		goto cB
	default:
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cC == 10 {
		goto cC
	}
	cE = d
	cF = cC
cD:
	switch cF&255 - 2 {
	case 0:
		goto cE
	case 1:
		goto cF
	case 2:
		goto cG
	case 3:
		goto cH
	case 4:
		goto cI
	case 5:
		goto cJ
	case 6:
		goto cK
	case 7:
		goto cL
	case 8, 9, 13, 15:
		goto cM
	case 10:
		goto cN
	case 11:
		goto cO
	case 12:
		goto cP
	case 14:
		goto cQ
	case 16:
		goto cR
	case 17:
		goto cS
	default:
		cG = 8710982
	}
cT:
	i = cG
g:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	Fn11880(m, 8681203, b+144)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto b
cB:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e5 != 2 {
		goto I
	}
	cx = 8972870
	if r == cx {
		goto cU
	}
	aA = r
	aB = cx
	cy = 2
cV:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[44]))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[44]))))
	if cz == cA {
		goto cW
	}
	aD = cz - cA
J:
	if aD != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8972870
	Fn11880(m, 8677907, b+160)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
cA:
	Fn7674(m, b+296, c, d)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto b
I:
	Fn7675(m, b+296, c, d)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto b
cU:
	aD = 0
	goto J
cX:
	aD = 0
	goto J
cW:
	aC = 1
	cB = cy - aC
	if cB != 0 {
		aA = aA + aC
		aB = aB + aC
		cy = cB
		goto cV
	}
	goto cX
cR:
	cG = 8705109
	goto cT
cF:
	i = 8780740
	goto g
cE:
	i = 8800673
	goto g
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	i = 8493992
	goto g
cQ:
	i = 8896023
	goto g
cP:
	i = 8891287
	goto g
cJ:
	i = 8414685
	goto g
cO:
	i = 8839066
	goto g
cN:
	i = 8839331
	goto g
cL:
	i = 8869551
	goto g
cI:
	i = 8758555
	goto g
cH:
	i = 8494133
	goto g
cG:
	i = 8459864
	goto g
cK:
	fb = *(*int32)(unsafe.Add(a, uint32(cE)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	i = fd + 16
	goto g
cC:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+16)))
	cE = cD + 8
	cF = fa
	goto cD
bM:
	D = c + 16
	cH = 8972660
	if D == cH {
		goto cY
	}
	aE = D
	aF = cH
	cI = 3
cZ:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[44]))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+uint32(_consts[44]))))
	if cJ == cK {
		goto c0
	}
	aH = cJ - cK
K:
	if aH == 0 {
		goto c1
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = fu
	goto bN
cY:
	aH = 0
	goto K
c2:
	aH = 0
	goto K
c0:
	aG = 1
	cL = cI - aG
	if cL != 0 {
		aE = aE + aG
		aF = aF + aG
		cI = cL
		goto cZ
	}
	goto c2
c1:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch fi - 6 {
	case 0:
		goto c3
	case 1:
		goto c4
	default:
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cR == 10 {
		goto c5
	}
	cT = d
	cU = cR
c6:
	switch cU&255 - 2 {
	case 0:
		goto c7
	case 1:
		goto c8
	case 2:
		goto c9
	case 3:
		goto da
	case 4:
		goto db
	case 5:
		goto dc
	case 6:
		goto dd
	case 7:
		goto de
	case 8, 9, 13, 15:
		goto df
	case 10:
		goto dg
	case 11:
		goto dh
	case 12:
		goto di
	case 14:
		goto dj
	case 16:
		goto dk
	case 17:
		goto dl
	default:
		cV = 8710982
	}
dm:
	j = cV
h:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	Fn11880(m, 8681203, b+176)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto b
c4:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fk != 3 {
		goto L
	}
	cM = 8972660
	if D == cM {
		goto dn
	}
	aI = D
	aJ = cM
	cN = 3
do:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[44]))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+uint32(_consts[44]))))
	if cO == cP {
		goto dp
	}
	aL = cO - cP
M:
	if aL != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8972660
	Fn11880(m, 8677907, b+192)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto b
c3:
	Fn7674(m, b+296, c, d)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto b
L:
	Fn7675(m, b+296, c, d)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto b
dn:
	aL = 0
	goto M
dq:
	aL = 0
	goto M
dp:
	aK = 1
	cQ = cN - aK
	if cQ != 0 {
		aI = aI + aK
		aJ = aJ + aK
		cN = cQ
		goto do
	}
	goto dq
dk:
	cV = 8705109
	goto dm
c8:
	j = 8780740
	goto h
c7:
	j = 8800673
	goto h
df:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	j = 8493992
	goto h
dj:
	j = 8896023
	goto h
di:
	j = 8891287
	goto h
dc:
	j = 8414685
	goto h
dh:
	j = 8839066
	goto h
dg:
	j = 8839331
	goto h
de:
	j = 8869551
	goto h
db:
	j = 8758555
	goto h
da:
	j = 8494133
	goto h
c9:
	j = 8459864
	goto h
dd:
	fq = *(*int32)(unsafe.Add(a, uint32(cT)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	j = fs + 16
	goto h
c5:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+16)))
	cT = cS + 8
	cU = fp
	goto c6
bO:
	aQ = 0
	goto A
dr:
	aQ = 0
	goto A
bQ:
	aP = 1
	c0 = cX - aP
	if c0 != 0 {
		aN = aN + aP
		aO = aO + aP
		cX = c0
		goto bP
	}
	goto dr
bR:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch fx - 6 {
	case 0:
		goto ds
	case 1:
		goto dt
	default:
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if c6 == 10 {
		goto du
	}
	c8 = d
	c9 = c6
dv:
	switch c9&255 - 2 {
	case 0:
		goto dw
	case 1:
		goto dx
	case 2:
		goto dy
	case 3:
		goto dz
	case 4:
		goto dA
	case 5:
		goto dB
	case 6:
		goto dC
	case 7:
		goto dD
	case 8, 9, 13, 15:
		goto dE
	case 10:
		goto dF
	case 11:
		goto dG
	case 12:
		goto dH
	case 14:
		goto dI
	case 16:
		goto dJ
	case 17:
		goto dK
	default:
		da = 8710982
	}
dL:
	k = da
i:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	Fn11880(m, 8681203, b+208)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto b
dt:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fz != 10 {
		goto N
	}
	c1 = 8894250
	if q == c1 {
		goto dM
	}
	aR = q
	aS = c1
	c2 = 10
dN:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+uint32(_consts[44]))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[44]))))
	if c3 == c4 {
		goto dO
	}
	aU = c3 - c4
O:
	if aU != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8894250
	Fn11880(m, 8677907, b+224)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto b
ds:
	Fn7674(m, b+296, c, d)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto b
N:
	Fn7675(m, b+296, c, d)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto b
dM:
	aU = 0
	goto O
dP:
	aU = 0
	goto O
dO:
	aT = 1
	c5 = c2 - aT
	if c5 != 0 {
		aR = aR + aT
		aS = aS + aT
		c2 = c5
		goto dN
	}
	goto dP
dJ:
	da = 8705109
	goto dL
dx:
	k = 8780740
	goto i
dw:
	k = 8800673
	goto i
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	k = 8493992
	goto i
dI:
	k = 8896023
	goto i
dH:
	k = 8891287
	goto i
dB:
	k = 8414685
	goto i
dG:
	k = 8839066
	goto i
dF:
	k = 8839331
	goto i
dD:
	k = 8869551
	goto i
dA:
	k = 8758555
	goto i
dz:
	k = 8494133
	goto i
dy:
	k = 8459864
	goto i
dC:
	fF = *(*int32)(unsafe.Add(a, uint32(c8)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	k = fH + 16
	goto i
du:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+16)))
	c8 = c7 + 8
	c9 = fE
	goto dv
bS:
	aY = 0
	goto B
dQ:
	aY = 0
	goto B
bU:
	aX = 1
	dg = dd - aX
	if dg != 0 {
		aV = aV + aX
		aW = aW + aX
		dd = dg
		goto bT
	}
	goto dQ
bV:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch fL - 6 {
	case 0:
		goto dR
	case 1:
		goto dS
	default:
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dm == 10 {
		goto dT
	}
	do = d
	dp = dm
dU:
	switch dp&255 - 2 {
	case 0:
		goto dV
	case 1:
		goto dW
	case 2:
		goto dX
	case 3:
		goto dY
	case 4:
		goto dZ
	case 5:
		goto d0
	case 6:
		goto d1
	case 7:
		goto d2
	case 8, 9, 13, 15:
		goto d3
	case 10:
		goto d4
	case 11:
		goto d5
	case 12:
		goto d6
	case 14:
		goto d7
	case 16:
		goto d8
	case 17:
		goto d9
	default:
		dq = 8710982
	}
ea:
	l = dq
j:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	Fn11880(m, 8681203, b+240)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto b
dS:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fN != 10 {
		goto P
	}
	dh = 8552448
	if q == dh {
		goto eb
	}
	aZ = q
	a0 = dh
	di = 10
ec:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+uint32(_consts[44]))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[44]))))
	if dj == dk {
		goto ed
	}
	a2 = dj - dk
Q:
	if a2 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 8552448
	Fn11880(m, 8677907, b+256)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto b
dR:
	Fn7674(m, b+296, c, d)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto b
P:
	Fn7675(m, b+296, c, d)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto b
eb:
	a2 = 0
	goto Q
ee:
	a2 = 0
	goto Q
ed:
	a1 = 1
	dl = di - a1
	if dl != 0 {
		aZ = aZ + a1
		a0 = a0 + a1
		di = dl
		goto ec
	}
	goto ee
d8:
	dq = 8705109
	goto ea
dW:
	l = 8780740
	goto j
dV:
	l = 8800673
	goto j
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	l = 8493992
	goto j
d7:
	l = 8896023
	goto j
d6:
	l = 8891287
	goto j
d0:
	l = 8414685
	goto j
d5:
	l = 8839066
	goto j
d4:
	l = 8839331
	goto j
d2:
	l = 8869551
	goto j
dZ:
	l = 8758555
	goto j
dY:
	l = 8494133
	goto j
dX:
	l = 8459864
	goto j
d1:
	fT = *(*int32)(unsafe.Add(a, uint32(do)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	l = fV + 16
	goto j
dT:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+16)))
	do = dn + 8
	dp = fS
	goto dU
C:
	Fn7674(m, b+296, c, d)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto b
ef:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch f4 - 6 {
	case 0:
		goto eg
	case 1:
		goto eh
	default:
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dI == 10 {
		goto ei
	}
	dK = d
	dL = dI
ej:
	switch dL&255 - 2 {
	case 0:
		goto ek
	case 1:
		goto el
	case 2:
		goto em
	case 3:
		goto en
	case 4:
		goto eo
	case 5:
		goto ep
	case 6:
		goto eq
	case 7:
		goto er
	case 8, 9, 13, 15:
		goto es
	case 10:
		goto et
	case 11:
		goto eu
	case 12:
		goto ev
	case 14:
		goto ew
	case 16:
		goto ex
	case 17:
		goto ey
	default:
		dM = 8710982
	}
ez:
	n = dM
k:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	Fn11880(m, 8681203, b+272)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto b
bW:
	F = c + 16
	dr = 8632823
	if F == dr {
		goto eA
	}
	a3 = F
	a4 = dr
	ds = 11
eB:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[44]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[44]))))
	if dt == du {
		goto eC
	}
	a6 = dt - du
R:
	if a6 == 0 {
		goto ef
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dw = f0
	goto bX
eA:
	a6 = 0
	goto R
eD:
	a6 = 0
	goto R
eC:
	a5 = 1
	dv = ds - a5
	if dv != 0 {
		a3 = a3 + a5
		a4 = a4 + a5
		ds = dv
		goto eB
	}
	goto eD
bY:
	ba = 0
	goto D
eE:
	ba = 0
	goto D
b0:
	a9 = 1
	dC = dz - a9
	if dC != 0 {
		a7 = a7 + a9
		a8 = a8 + a9
		dz = dC
		goto bZ
	}
	goto eE
eh:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f6 != 11 {
		goto S
	}
	dD = 8632823
	if F == dD {
		goto eF
	}
	bb = F
	bc = dD
	dE = 11
eG:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[44]))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+uint32(_consts[44]))))
	if dF == dG {
		goto eH
	}
	be = dF - dG
T:
	if be != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 8632823
	Fn11880(m, 8677907, b+288)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto b
eg:
	Fn7674(m, b+296, c, d)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto b
S:
	Fn7675(m, b+296, c, d)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto b
eF:
	be = 0
	goto T
eI:
	be = 0
	goto T
eH:
	bd = 1
	dH = dE - bd
	if dH != 0 {
		bb = bb + bd
		bc = bc + bd
		dE = dH
		goto eG
	}
	goto eI
ex:
	dM = 8705109
	goto ez
el:
	n = 8780740
	goto k
ek:
	n = 8800673
	goto k
es:
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	n = 8493992
	goto k
ew:
	n = 8896023
	goto k
ev:
	n = 8891287
	goto k
ep:
	n = 8414685
	goto k
eu:
	n = 8839066
	goto k
et:
	n = 8839331
	goto k
er:
	n = 8869551
	goto k
eo:
	n = 8758555
	goto k
en:
	n = 8494133
	goto k
em:
	n = 8459864
	goto k
eq:
	gc = *(*int32)(unsafe.Add(a, uint32(dK)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	n = ge + 16
	goto k
ei:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+16)))
	dK = dJ + 8
	dL = gb
	goto ej
aE:
	o = 0
	goto l
}
func Fn8063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aP, i, ae, j, af, J, D, ag, ah, H, K, ai, aj int32
	var ak, al, aQ, am, an, ao, ap, aq, ar, as, at, L, N, O, P, Q int64
	var R, S, T, k, b, c, d, e, f, g, h, l, n, o, p, q int64
	var r, s, t, u, v, w, x, y, z, A, aR, aS, U, V, E, W int64
	var I, X, F, Y, au, Z, B, aa, av, ab, C, ac, G, ad, aT, aU int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO int64
	aP = m.G0
	i = aP - 640
	m.G0 = i
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	al = ak + base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = al
	ae = int32(uint32(l1) >> 3)
	if uint64(al) < uint64(ak) {
		aQ = *(*int64)(unsafe.Add(a, uint32(l2)+72))
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = aQ + 1
	} else {
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ae != 0 {
		j = l0
		L = am
		N = an
		O = ao
		P = ap
		Q = aq
		R = ar
		S = as
		T = at
		af = ae
		for {
			k = *(*int64)(unsafe.Add(a, uint32(j)))
			b = 56
			c = 65280
			d = 40
			e = 16711680
			f = 24
			g = 4278190080
			h = 8
			*(*int64)(unsafe.Add(a, uint32(i))) = k<<(uint(b)%64) | k&c<<(uint(d)%64) | (k&e<<(uint(f)%64) | k&g<<(uint(h)%64)) | (int64(uint64(k)>>(uint(h)%64))&g | int64(uint64(k)>>(uint(f)%64))&e | (int64(uint64(k)>>(uint(d)%64))&c | int64(uint64(k)>>(uint(b)%64))))
			l = *(*int64)(unsafe.Add(a, uint32(j)+8))
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = l<<(uint(b)%64) | l&c<<(uint(d)%64) | (l&e<<(uint(f)%64) | l&g<<(uint(h)%64)) | (int64(uint64(l)>>(uint(h)%64))&g | int64(uint64(l)>>(uint(f)%64))&e | (int64(uint64(l)>>(uint(d)%64))&c | int64(uint64(l)>>(uint(b)%64))))
			n = *(*int64)(unsafe.Add(a, uint32(j)+16))
			*(*int64)(unsafe.Add(a, uint32(i)+16)) = n<<(uint(b)%64) | n&c<<(uint(d)%64) | (n&e<<(uint(f)%64) | n&g<<(uint(h)%64)) | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))&e | (int64(uint64(n)>>(uint(d)%64))&c | int64(uint64(n)>>(uint(b)%64))))
			o = *(*int64)(unsafe.Add(a, uint32(j)+24))
			*(*int64)(unsafe.Add(a, uint32(i)+24)) = o<<(uint(b)%64) | o&c<<(uint(d)%64) | (o&e<<(uint(f)%64) | o&g<<(uint(h)%64)) | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))&e | (int64(uint64(o)>>(uint(d)%64))&c | int64(uint64(o)>>(uint(b)%64))))
			p = *(*int64)(unsafe.Add(a, uint32(j)+32))
			*(*int64)(unsafe.Add(a, uint32(i)+32)) = p<<(uint(b)%64) | p&c<<(uint(d)%64) | (p&e<<(uint(f)%64) | p&g<<(uint(h)%64)) | (int64(uint64(p)>>(uint(h)%64))&g | int64(uint64(p)>>(uint(f)%64))&e | (int64(uint64(p)>>(uint(d)%64))&c | int64(uint64(p)>>(uint(b)%64))))
			q = *(*int64)(unsafe.Add(a, uint32(j)+40))
			*(*int64)(unsafe.Add(a, uint32(i)+40)) = q<<(uint(b)%64) | q&c<<(uint(d)%64) | (q&e<<(uint(f)%64) | q&g<<(uint(h)%64)) | (int64(uint64(q)>>(uint(h)%64))&g | int64(uint64(q)>>(uint(f)%64))&e | (int64(uint64(q)>>(uint(d)%64))&c | int64(uint64(q)>>(uint(b)%64))))
			r = *(*int64)(unsafe.Add(a, uint32(j)+48))
			*(*int64)(unsafe.Add(a, uint32(i)+48)) = r<<(uint(b)%64) | r&c<<(uint(d)%64) | (r&e<<(uint(f)%64) | r&g<<(uint(h)%64)) | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64))&e | (int64(uint64(r)>>(uint(d)%64))&c | int64(uint64(r)>>(uint(b)%64))))
			s = *(*int64)(unsafe.Add(a, uint32(j)+56))
			*(*int64)(unsafe.Add(a, uint32(i)+56)) = s<<(uint(b)%64) | s&c<<(uint(d)%64) | (s&e<<(uint(f)%64) | s&g<<(uint(h)%64)) | (int64(uint64(s)>>(uint(h)%64))&g | int64(uint64(s)>>(uint(f)%64))&e | (int64(uint64(s)>>(uint(d)%64))&c | int64(uint64(s)>>(uint(b)%64))))
			t = *(*int64)(unsafe.Add(a, uint32(j)+64))
			*(*int64)(unsafe.Add(a, uint32(i)+64)) = t<<(uint(b)%64) | t&c<<(uint(d)%64) | (t&e<<(uint(f)%64) | t&g<<(uint(h)%64)) | (int64(uint64(t)>>(uint(h)%64))&g | int64(uint64(t)>>(uint(f)%64))&e | (int64(uint64(t)>>(uint(d)%64))&c | int64(uint64(t)>>(uint(b)%64))))
			u = *(*int64)(unsafe.Add(a, uint32(j)+72))
			*(*int64)(unsafe.Add(a, uint32(i)+72)) = u<<(uint(b)%64) | u&c<<(uint(d)%64) | (u&e<<(uint(f)%64) | u&g<<(uint(h)%64)) | (int64(uint64(u)>>(uint(h)%64))&g | int64(uint64(u)>>(uint(f)%64))&e | (int64(uint64(u)>>(uint(d)%64))&c | int64(uint64(u)>>(uint(b)%64))))
			v = *(*int64)(unsafe.Add(a, uint32(j)+80))
			*(*int64)(unsafe.Add(a, uint32(i)+80)) = v<<(uint(b)%64) | v&c<<(uint(d)%64) | (v&e<<(uint(f)%64) | v&g<<(uint(h)%64)) | (int64(uint64(v)>>(uint(h)%64))&g | int64(uint64(v)>>(uint(f)%64))&e | (int64(uint64(v)>>(uint(d)%64))&c | int64(uint64(v)>>(uint(b)%64))))
			w = *(*int64)(unsafe.Add(a, uint32(j)+88))
			*(*int64)(unsafe.Add(a, uint32(i)+88)) = w<<(uint(b)%64) | w&c<<(uint(d)%64) | (w&e<<(uint(f)%64) | w&g<<(uint(h)%64)) | (int64(uint64(w)>>(uint(h)%64))&g | int64(uint64(w)>>(uint(f)%64))&e | (int64(uint64(w)>>(uint(d)%64))&c | int64(uint64(w)>>(uint(b)%64))))
			x = *(*int64)(unsafe.Add(a, uint32(j)+96))
			*(*int64)(unsafe.Add(a, uint32(i)+96)) = x<<(uint(b)%64) | x&c<<(uint(d)%64) | (x&e<<(uint(f)%64) | x&g<<(uint(h)%64)) | (int64(uint64(x)>>(uint(h)%64))&g | int64(uint64(x)>>(uint(f)%64))&e | (int64(uint64(x)>>(uint(d)%64))&c | int64(uint64(x)>>(uint(b)%64))))
			y = *(*int64)(unsafe.Add(a, uint32(j)+104))
			*(*int64)(unsafe.Add(a, uint32(i)+104)) = y<<(uint(b)%64) | y&c<<(uint(d)%64) | (y&e<<(uint(f)%64) | y&g<<(uint(h)%64)) | (int64(uint64(y)>>(uint(h)%64))&g | int64(uint64(y)>>(uint(f)%64))&e | (int64(uint64(y)>>(uint(d)%64))&c | int64(uint64(y)>>(uint(b)%64))))
			z = *(*int64)(unsafe.Add(a, uint32(j)+112))
			*(*int64)(unsafe.Add(a, uint32(i)+112)) = z<<(uint(b)%64) | z&c<<(uint(d)%64) | (z&e<<(uint(f)%64) | z&g<<(uint(h)%64)) | (int64(uint64(z)>>(uint(h)%64))&g | int64(uint64(z)>>(uint(f)%64))&e | (int64(uint64(z)>>(uint(d)%64))&c | int64(uint64(z)>>(uint(b)%64))))
			A = *(*int64)(unsafe.Add(a, uint32(j)+120))
			*(*int64)(unsafe.Add(a, uint32(i)+120)) = A<<(uint(b)%64) | A&c<<(uint(d)%64) | (A&e<<(uint(f)%64) | A&g<<(uint(h)%64)) | (int64(uint64(A)>>(uint(h)%64))&g | int64(uint64(A)>>(uint(f)%64))&e | (int64(uint64(A)>>(uint(d)%64))&c | int64(uint64(A)>>(uint(b)%64))))
			J = 0
			for {
				D = i + J
				aR = *(*int64)(unsafe.Add(a, uint32(D)))
				aS = *(*int64)(unsafe.Add(a, uint32(D+72)))
				U = *(*int64)(unsafe.Add(a, uint32(D+112)))
				ag = 8
				V = *(*int64)(unsafe.Add(a, uint32(D+ag)))
				*(*int64)(unsafe.Add(a, uint32(D+128))) = aR + (aS + (base.I64_rotl(U, int64(45)) ^ base.I64_rotl(U, int64(3)) ^ int64(uint64(U)>>6))) + (base.I64_rotl(V, int64(63)) ^ base.I64_rotl(V, int64(56)) ^ int64(uint64(V)>>7))
				ah = J + ag
				if ah != 512 {
					J = ah
					continue
				}
				break
				break
			}
			K = 0
			W = S
			X = O
			Y = R
			Z = Q
			aa = P
			ab = L
			ac = T
			ad = N
			H = K
			E = W
			I = X
			F = Y
			au = Z
			B = aa
			av = ab
			C = ac
			G = ad
			for {
				aT = *(*int64)(unsafe.Add(a, uint32(H+i)))
				aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
				aw = aT + (aU + (av + (G ^ (G^I)&B) + (base.I64_rotl(B, int64(50)) ^ base.I64_rotl(B, int64(46)) ^ base.I64_rotl(B, int64(23)))))
				ax = aw + (base.I64_rotl(C, int64(36)) ^ base.I64_rotl(C, int64(30)) ^ base.I64_rotl(C, int64(25)) + (C&(E^F) ^ E&F))
				ay = aw + au
				ai = H + 8
				if ai != 640 {
					K = ai
					W = C
					X = B
					Y = E
					Z = F
					aa = ay
					ab = G
					ac = ax
					ad = I
					H = K
					E = W
					I = X
					F = Y
					au = Z
					B = aa
					av = ab
					C = ac
					G = ad
					continue
				}
				break
				break
			}
			az = L + G
			aA = N + I
			aB = B + O
			aC = ay + P
			aD = F + Q
			aE = E + R
			aF = C + S
			aG = T + ax
			aj = af - 16
			if aj != 0 {
				j = j + 128
				L = az
				N = aA
				O = aB
				P = aC
				Q = aD
				R = aE
				S = aF
				T = aG
				af = aj
				continue
			}
			break
			break
		}
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = aE
		aN = aF
		aO = aG
	} else {
		aH = am
		aI = an
		aJ = ao
		aK = ap
		aL = aq
		aM = ar
		aN = as
		aO = at
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = aI
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l2))) = aO
	m.G0 = i + 640
	return
}
func Fn8304(m *base.Module, l0 int32) {
	a := m.M
	var P, aR, aS, aT, aU, b, aV, Q, aW, R, S, aX, T, U, aY, aZ int32
	var B, V, W, X, C, D, A, a0, y, a1, a2, Y, a3, a4, z, Z int32
	var a5, aa, a6, E, a7, c, a8, ab, a9, ba, bb, bc, d, bd, ac, be int32
	var bf, bg, ad, F, bh, e, bi, ae, bj, bk, bl, bm, f, bn, af, bo int32
	var bp, bq, ag, G, br, g, bs, ah, bt, bu, bv, bw, h, bx, ai, by int32
	var bz, bA, aj, H, bB, i, bC, ak, bD, bE, bF, bG, j, bH, al, bI int32
	var bJ, bK, am, I, bL, k, bM, an, bN, bO, bP, bQ, l, bR, ao, bS int32
	var bT, bU, ap, J, bV, n, bW, aq, bX, bY, bZ, b0, o, b1, ar, b2 int32
	var b3, b4, as, K, b5, p, b6, at, b7, b8, b9, ca, q, cb, au, cc int32
	var cd, ce, av, L, cf, r, cg, aw, ch, ci, cj, ck, s, cl, ax, cm int32
	var cn, co, ay, N, cp, t, cq, az, cr, cs, ct, cu, u, cv, aA, cw int32
	var cx, cy, aB, O, cz, v, cA, aC, cB, cC, cD, cE, w, cF, aD, cG int32
	var cH, cI, aE, aF, cJ, x, cK, aG, cL, cM, cN, cO, cP, cQ int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	P = 0
	aR = m.G0
	m.G0 = aR - 32
	aS = m.G0
	if aS < P {
		goto z
	}
	Fn11805(m, l0-48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn11805(m, l0+-64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-280)))
	if b != 0 {
		goto A
	}
B:
	B = l0 - 16
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V != 0 {
		goto C
	}
D:
	E = l0 - 268
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a7 != 0 {
		goto E
	}
F:
	F = l0 - 248
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if bh != 0 {
		goto G
	}
H:
	G = l0 - 228
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if br != 0 {
		goto I
	}
J:
	H = l0 - 208
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		goto K
	}
L:
	I = l0 - 188
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if bL != 0 {
		goto M
	}
N:
	J = l0 - 168
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if bV != 0 {
		goto O
	}
P:
	K = l0 - 148
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b5 != 0 {
		goto Q
	}
R:
	L = l0 - 128
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if cf != 0 {
		goto S
	}
T:
	N = l0 - 108
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if cp != 0 {
		goto U
	}
V:
	O = l0 - 88
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if cz != 0 {
		goto W
	}
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if aF != 0 {
		goto Y
	}
Z:
	x = *(*int32)(unsafe.Add(a, uint32(l0-272)))
	if x == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = cK - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG == 0 {
		goto aa
	}
	cN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cN&-1008 != 0 {
		goto w
	}
	Fn11215(m, x)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
w:
	Fn11604(m, l0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
x:
	cQ = m.G0
	m.G0 = cQ + 32
	return
z:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q == 0 {
		goto y
	}
	Fn9443(m, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S != 0 {
		goto ab
	}
	U = R
ac:
	Fn12422(m, U)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto B
ab:
	Fn12484(m, S)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	U = T
	goto ac
C:
	W = l0 - 32
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 0 < X {
		goto ad
	}
	aa = V
ae:
	Fn9443(m, aa)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto D
ad:
	C = P
	D = 0
	A = X
af:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	y = *(*int32)(unsafe.Add(a, uint32(a0+C)))
	if y == 0 {
		z = A
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if a1&64 != 0 {
		z = A
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if Y != 0 {
		z = A
		goto b
	}
	Fn9443(m, y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	z = a4
b:
	Z = D + 1
	if Z < z {
		goto ag
	}
ah:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = a5
	goto ae
ag:
	if uint32(D) < 254 {
		C = C + 4
		D = Z
		A = z
		goto af
	}
	goto ah
E:
	c = *(*int32)(unsafe.Add(a, uint32(l0-256)))
	if c == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		goto ai
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ba&-1008 != 0 {
		goto c
	}
	Fn11215(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	Fn9628(m, E)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0-252)))
	if d == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = bd - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf&-1008 != 0 {
		goto d
	}
	Fn11215(m, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ad = l0 - 264
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(ad))) = aH
	goto F
ai:
	Fn11600(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
aj:
	Fn11600(m, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
G:
	e = *(*int32)(unsafe.Add(a, uint32(l0-236)))
	if e == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = bi - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae == 0 {
		goto ak
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bk&-1008 != 0 {
		goto e
	}
	Fn11215(m, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
e:
	Fn9628(m, F)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-232)))
	if f == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	af = bn - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af == 0 {
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bp&-1008 != 0 {
		goto f
	}
	Fn11215(m, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	ag = l0 - 244
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(ag))) = aI
	goto H
ak:
	Fn11600(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
al:
	Fn11600(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto f
I:
	g = *(*int32)(unsafe.Add(a, uint32(l0-216)))
	if g == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = bs - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah == 0 {
		goto am
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bu&-1008 != 0 {
		goto g
	}
	Fn11215(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
g:
	Fn9628(m, G)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-212)))
	if h == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = bx - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai == 0 {
		goto an
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bz&-1008 != 0 {
		goto h
	}
	Fn11215(m, h)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	aj = l0 - 224
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(aj))) = aJ
	goto J
am:
	Fn11600(m, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
an:
	Fn11600(m, h)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto h
K:
	i = *(*int32)(unsafe.Add(a, uint32(l0-196)))
	if i == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = bC - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bE&-1008 != 0 {
		goto i
	}
	Fn11215(m, i)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
i:
	Fn9628(m, H)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0-192)))
	if j == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	al = bH - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al == 0 {
		goto ap
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bJ&-1008 != 0 {
		goto j
	}
	Fn11215(m, j)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	am = l0 - 204
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(am))) = aK
	goto L
ao:
	Fn11600(m, i)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto i
ap:
	Fn11600(m, j)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto j
M:
	k = *(*int32)(unsafe.Add(a, uint32(l0-176)))
	if k == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an == 0 {
		goto aq
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bO&-1008 != 0 {
		goto k
	}
	Fn11215(m, k)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
k:
	Fn9628(m, I)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0-172)))
	if l == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = bR - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao == 0 {
		goto ar
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bT&-1008 != 0 {
		goto l
	}
	Fn11215(m, l)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	ap = l0 - 184
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(ap))) = aL
	goto N
aq:
	Fn11600(m, k)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto k
ar:
	Fn11600(m, l)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto l
O:
	n = *(*int32)(unsafe.Add(a, uint32(l0-156)))
	if n == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = bW - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq == 0 {
		goto as
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bY&-1008 != 0 {
		goto m
	}
	Fn11215(m, n)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
m:
	Fn9628(m, J)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0-152)))
	if o == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar == 0 {
		goto at
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b3&-1008 != 0 {
		goto n
	}
	Fn11215(m, o)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	as = l0 - 164
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(as))) = aM
	goto P
as:
	Fn11600(m, n)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto m
at:
	Fn11600(m, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto n
Q:
	p = *(*int32)(unsafe.Add(a, uint32(l0-136)))
	if p == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	at = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at == 0 {
		goto au
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b8&-1008 != 0 {
		goto o
	}
	Fn11215(m, p)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
o:
	Fn9628(m, K)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-132)))
	if q == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	au = cb - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au == 0 {
		goto av
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cd&-1008 != 0 {
		goto p
	}
	Fn11215(m, q)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	av = l0 - 144
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(av))) = aN
	goto R
au:
	Fn11600(m, p)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto o
av:
	Fn11600(m, q)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto p
S:
	r = *(*int32)(unsafe.Add(a, uint32(l0-116)))
	if r == 0 {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = cg - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw == 0 {
		goto aw
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ci&-1008 != 0 {
		goto q
	}
	Fn11215(m, r)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
q:
	Fn9628(m, L)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0-112)))
	if s == 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = cl - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax == 0 {
		goto ax
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cn&-1008 != 0 {
		goto r
	}
	Fn11215(m, s)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	ay = l0 - 124
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(ay))) = aO
	goto T
aw:
	Fn11600(m, r)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto q
ax:
	Fn11600(m, s)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto r
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if t == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	az = cq - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az == 0 {
		goto ay
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cs&-1008 != 0 {
		goto s
	}
	Fn11215(m, t)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
s:
	Fn9628(m, N)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0-92)))
	if u == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = cv - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cx&-1008 != 0 {
		goto t
	}
	Fn11215(m, u)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	aB = l0 - 104
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(aB))) = aP
	goto V
ay:
	Fn11600(m, t)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto s
az:
	Fn11600(m, u)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto t
W:
	v = *(*int32)(unsafe.Add(a, uint32(l0-76)))
	if v == 0 {
		goto u
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = cA - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC == 0 {
		goto aA
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cC&-1008 != 0 {
		goto u
	}
	Fn11215(m, v)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
u:
	Fn9628(m, O)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0-72)))
	if w == 0 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = cF - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD == 0 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cH&-1008 != 0 {
		goto v
	}
	Fn11215(m, w)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	aE = l0 - 84
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(aE))) = aQ
	goto X
aA:
	Fn11600(m, v)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto u
aB:
	Fn11600(m, w)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto v
Y:
	Fn9443(m, aF)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto Z
aa:
	Fn11600(m, x)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn10929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, bE, t, L, N, u, p, b, bF, bG, O, bH, P, af, Q, v int32
	var w, ag, ah, bI, ai, aj, ak, al, am, an, R, c, d, ao, ap, bJ int32
	var aq, ar, bK, as, at, bL, au, av, bM, aw, ax, ay, x, bN, bO, y int32
	var bP, bQ, bR, az, bS, aA, bT, f, aB, aC, aD, bU, S, bV, bW, aE int32
	var bX, bY, bZ, b0, T, b1, b2, b3, g, b4, U, b5, b6, aF, b7, aG int32
	var j, b8, z, A, n, b9, ca, aH, cb, cc, aI, V, aJ, cd, aK, aL int32
	var aM, aN, k, aO, aP, B, aQ, aR, aS, aT, W, aU, aV, aW, aX, X int32
	var aY, aZ, a0, q, a1, a2, a3, ce, cf, C, a4, a5, Y, Z, a6, a7 int32
	var a8, a9, ba, e, bb, i, bc, bd, aa, cg, ch, be, D, ci, ab, cj int32
	var E, ck, cl, bf, cm, bg, cn, bh, co, cp, ac, cq, F, cr, cs, bi int32
	var ct, bj, cu, bk, cv, cw, cx, G, cy, cz, o, ad, cA, H, cB, cC int32
	var bl, cD, bm, cE, bn, cF, cG, bo, cH, bp, cI, cJ, cK, bq, cL, cM int32
	var br, r, bs, cN, bt, cO, bu, cP, cQ, bv, cR, cS, cT, I, J, bw int32
	var cU, s, cV, bx, cW, cX, cY, cZ, c0, h, by, c1, bz, bA, c2, c3 int32
	var c4, bB, c5, c6, c7, c8, K, c9, da, bC, bD, l int32
	var db, dc, dd, de, df, dg, dh, di, dj int64
	_, _, _ = c0, c2, c6
	ae = 0
	bE = m.G0
	t = bE - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == ae {
		goto p
	}
	b = Fn11264(m, p)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn11270(m, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	O = l0 + 48
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = bH + P<<4
	Q = p & 3
	if Q == 0 {
		goto q
	}
	v = af
	w = O
	ag = Q
r:
	db = *(*int64)(unsafe.Add(a, uint32(w)))
	ah = 8
	bI = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	*(*int32)(unsafe.Add(a, uint32(v+ah))) = bI
	*(*int64)(unsafe.Add(a, uint32(v))) = db
	ai = 16
	aj = w + ai
	ak = v + ai
	al = ag - 1
	if al != 0 {
		v = ak
		w = aj
		ag = al
		goto r
	}
	am = ak
	an = aj
	R = Q + P
s:
	if 3 <= uint32((p-1)&268435455) {
		goto t
	}
	x = R
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO + (x - bN)
	y = b
v:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[47])) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bR&16 != 0 {
		goto w
	}
	az = 216
x:
	bS = *(*int32)(unsafe.Add(a, uint32(bQ+az)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	aA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA
	bT = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if y != 0 {
		goto y
	}
	f = 23161624
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if y != 0 {
		goto A
	}
	aB = 7
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aB
	if bT&64 != 0 {
		goto C
	}
	aC = 262
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aC
	aD = L & 134217728
	if aD == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bU == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bW) < 2 {
		goto F
	}
	aE = Fn11286(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aE
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bY&64 != 0 {
		T = aE
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ - 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = b0
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn11328(m, T, b1, 1894)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
h:
	Fn11577(m, u)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b4 == 2 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = l0
	if N != 0 {
		goto H
	}
	o = t
I:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if cA&260 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	if H == 0 {
		goto d
	}
	if H&1 != 0 {
		goto J
	}
	bl = H
K:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cD == 1 {
		goto L
	}
	bm = 25643192
M:
	cE = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = bl + cE<<2
	cF = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cF == 3 {
		goto d
	}
	Fn11611(m, l0, bn)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
d:
	bo = *(*int32)(unsafe.Add(a, _consts[48]))
	if bo != 0 {
		goto N
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+56))
	bp = cH
O:
	m.T0[bp].(func(*base.Module, int32, int32))(m, l0, o)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[49]))
	if cJ == l0 {
		goto P
	}
Q:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[47])) = cM
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if br != 0 {
		goto R
	}
S:
	if aD != 0 {
		goto T
	}
U:
	if o != t {
		goto j
	}
	Fn11805(m, o)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
j:
	I = 1
	J = *(*int32)(unsafe.Add(a, _consts[47]))
	if J == 0 {
		l = I
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bw == 0 {
		l = I
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if cU == 1 {
		l = I
		goto b
	}
	if L&131072 != 0 {
		l = I
		goto b
	}
	if L&2097152 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = cV - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx == 0 {
		goto V
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cX&-1008 != 0 {
		goto e
	}
	Fn11215(m, s)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
e:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if cZ&4 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = l0
c:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	c9 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c9 != 0 {
		goto X
	}
	l = K + 28 | 1
b:
	m.G0 = t + 16
	return l
p:
	y = ae
	goto v
a:
	return 0
q:
	am = af
	an = O
	R = P
	goto s
t:
	c = am
	d = an
	ao = R
Y:
	dc = *(*int64)(unsafe.Add(a, uint32(d)))
	ap = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(d+ap)))
	*(*int32)(unsafe.Add(a, uint32(c+ap))) = bJ
	*(*int64)(unsafe.Add(a, uint32(c))) = dc
	aq = 16
	dd = *(*int64)(unsafe.Add(a, uint32(d+aq)))
	ar = 24
	bK = *(*int32)(unsafe.Add(a, uint32(d+ar)))
	*(*int32)(unsafe.Add(a, uint32(c+ar))) = bK
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = dd
	as = 32
	de = *(*int64)(unsafe.Add(a, uint32(d+as)))
	at = 40
	bL = *(*int32)(unsafe.Add(a, uint32(d+at)))
	*(*int32)(unsafe.Add(a, uint32(c+at))) = bL
	*(*int64)(unsafe.Add(a, uint32(c+as))) = de
	au = 48
	df = *(*int64)(unsafe.Add(a, uint32(d+au)))
	av = 56
	bM = *(*int32)(unsafe.Add(a, uint32(d+av)))
	*(*int32)(unsafe.Add(a, uint32(c+av))) = bM
	*(*int64)(unsafe.Add(a, uint32(c+au))) = df
	aw = ao + 4
	ax = -64
	ay = d - ax
	if ay != O+p<<4 {
		c = c - ax
		d = ay
		ao = aw
		goto Y
	}
	x = aw
	goto u
w:
	az = 220
	goto x
y:
	f = y
	goto z
A:
	aB = 775
	goto B
C:
	aC = 6
	goto D
E:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = S
	goto h
F:
	T = f
	goto i
G:
	U = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if U&1 != 0 {
		goto Z
	}
	aF = U
aa:
	if aF == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(b8) < uint32(j) {
		goto ad
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if cf&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + j*28
k:
	C = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(C) <= uint32(j) {
		goto l
	}
	a4 = l0 + j<<4 + 48
	a5 = C - j
	Y = a5 & 7
	if Y != 0 {
		goto ae
	}
	a9 = a4
	ba = a5
af:
	if 4294967288 < uint32(j-C) {
		goto l
	}
	e = a9
	bb = ba
ag:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e+120))) = i
	*(*int32)(unsafe.Add(a, uint32(e+104))) = i
	*(*int32)(unsafe.Add(a, uint32(e+88))) = i
	*(*int32)(unsafe.Add(a, uint32(e+72))) = i
	*(*int32)(unsafe.Add(a, uint32(e+56))) = i
	*(*int32)(unsafe.Add(a, uint32(e+40))) = i
	*(*int32)(unsafe.Add(a, uint32(e+24))) = i
	bc = 8
	*(*int32)(unsafe.Add(a, uint32(e+bc))) = i
	bd = bb - bc
	if bd != 0 {
		e = e + 128
		bb = bd
		goto ag
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aa&1 != 0 {
		goto ah
	}
	be = aa
ai:
	*(*int32)(unsafe.Add(a, _consts[47])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = be
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	if D == 7408 {
		goto aj
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+6)))
	if cq&260 != 0 {
		G = D
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if F == 0 {
		G = D
		goto f
	}
	if F&1 != 0 {
		goto ak
	}
	bi = F
al:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ct == 1 {
		goto am
	}
	bj = 25643192
an:
	cu = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = bi + cu<<2
	cv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cv == 3 {
		G = D
		goto f
	}
	Fn11611(m, l0, bk)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[51]))
	G = cx
f:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cy | 131072
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto j
Z:
	b5 = *(*int32)(unsafe.Add(a, _consts[52]))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+U)))
	aF = b6
	goto aa
ab:
	Fn10117(m, g)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ac
ad:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if b9&1 == 0 {
		goto ao
	}
ap:
	aH = z << 4
	cb = *(*int32)(unsafe.Add(a, uint32(A)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+60))
	aI = cb + cc
	if n == aI {
		goto aq
	}
	aL = l0 + aH
	aM = (aI - n) << 4
	if n+1 == z {
		goto ar
	}
	aN = z - n
	k = aL
	aO = 0
	aP = aN & -2
as:
	B = k + aM
	aQ = 40
	aR = k + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(B+aQ))) = aS
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT
	W = 32
	dg = *(*int64)(unsafe.Add(a, uint32(k+W)))
	*(*int64)(unsafe.Add(a, uint32(B+W))) = dg
	aU = 24
	aV = k + aU
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(B+aU))) = aW
	aX = 16
	dh = *(*int64)(unsafe.Add(a, uint32(k+aX)))
	*(*int64)(unsafe.Add(a, uint32(B+aX))) = dh
	*(*int32)(unsafe.Add(a, uint32(aV))) = aT
	X = aW | (aO | aS)
	aY = k - W
	aZ = aP - 2
	if aZ != 0 {
		k = aY
		aO = X
		aP = aZ
		goto as
	}
	if aN&1 == 0 {
		a3 = X
		goto at
	}
	a0 = X
	q = aY + 32
au:
	a1 = aM + q
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a2
	di = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = di
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	a3 = a0 | a2
at:
	if a3&65280 == 0 {
		goto m
	}
av:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ce | 524288
m:
	goto k
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ca + n*28
	goto ap
aq:
	V = l0 + aH + 41
	aJ = n - z
aw:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cd != 0 {
		goto av
	}
	aK = aJ + 1
	if aK != 0 {
		V = V - 16
		aJ = aK
		goto aw
	}
	goto m
ar:
	a0 = 0
	q = aL + 32
	goto au
ae:
	Z = a4
	a6 = Y
ax:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = 0
	a7 = Z + 16
	a8 = a6 - 1
	if a8 != 0 {
		Z = a7
		a6 = a8
		goto ax
	}
	a9 = a7
	ba = C - j - Y
	goto af
ah:
	cg = *(*int32)(unsafe.Add(a, _consts[52]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aa)))
	be = ch
	goto ai
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if cj&260 != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	if E == 0 {
		goto g
	}
	if E&1 != 0 {
		goto ay
	}
	bf = E
az:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cm == 1 {
		goto aA
	}
	bg = 25643192
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = bf + cn<<2
	co = *(*int32)(unsafe.Add(a, uint32(bh)))
	if co == 3 {
		goto g
	}
	Fn11611(m, l0, bh)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
g:
	l = ci | 1
	goto b
ay:
	ck = *(*int32)(unsafe.Add(a, _consts[52]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+E)))
	bf = cl
	goto az
aA:
	bg = 25643196
	goto aB
ak:
	cr = *(*int32)(unsafe.Add(a, _consts[52]))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+F)))
	bi = cs
	goto al
am:
	bj = 25643196
	goto an
H:
	o = N
	goto I
J:
	cB = *(*int32)(unsafe.Add(a, _consts[52]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+H)))
	bl = cC
	goto K
L:
	bm = 25643196
	goto M
N:
	bp = bo
	goto O
P:
	cK = *(*int32)(unsafe.Add(a, _consts[45]))
	if cK != 0 {
		goto aC
	}
	bq = o
aD:
	Fn11613(m, l0, bq)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto Q
aC:
	bq = 0
	goto aD
R:
	r = l0 + 48
	bs = br
aE:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	if cN == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	cO = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = cO - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
n:
	bv = bs - 1
	if bv != 0 {
		r = r + 16
		bs = bv
		goto aE
	}
	goto S
T:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn10122(m, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto U
V:
	Fn11600(m, s)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto e
W:
	c0 = 25638368
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, _consts[53])) = by
	dj = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, _consts[50])) = dj
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bz = c1 - h
	if bz == 16384 {
		goto aF
	}
	bB = *(*int32)(unsafe.Add(a, _consts[54]))
	if 31 < uint32(bB) {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if bz != c5 {
		goto o
	}
	c6 = 25639492
	c7 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c7
	*(*int32)(unsafe.Add(a, _consts[54])) = bB + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = h
	goto c
aF:
	bA = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(bA) <= 31 {
		goto aG
	}
	Fn9443(m, h)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
aG:
	c2 = 25639500
	c3 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c3
	*(*int32)(unsafe.Add(a, _consts[57])) = bA + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = h
	goto c
o:
	Fn9443(m, h)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto c
X:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if da != 149 {
		goto aH
	}
	bD = K
aI:
	l = bD | 1
	goto b
aH:
	*(*int32)(unsafe.Add(a, _consts[59])) = K
	bC = 25638744
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	bD = bC
	goto aI
}
func Fn11373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a0, b, f, a1, a2, q, Q, F, R, S, G, h, a3, C, n, a4 int32
	var T, U, a5, a6, a7, V, W, X, a8, Y, a9, ba, D, Z, aa, ab int32
	var ac, bb, bc, ad, ae, af, bd, ag, be, ah, bf, ai, bg, aj, bh, bi int32
	var ak, al, am, bj, an, bk, ao, bl, ap, bm, aq, ar, bn, bo, bp, as int32
	var at, au, bq, av, br, aw, bs, ax, bt, bu, bv, r, ay, H, az, aA int32
	var I, i, bw, s, bx, aB, J, aC, d, e, aD, t, by, j, bz, bA int32
	var bB, u, aE, K, aF, aG, L, k, bC, E, v, o, g, c, aH, aI int32
	var bD, bE, bF, aJ, aK, aL, aM, bG, aN, bH, aO, bI, aP, aQ, aR, aS int32
	var aT, bJ, N, bK, bL, w, bM, bN, p, bO, aU, aV, bP, aW, bQ, bR int32
	var bS, bT, x, bU, bV, y, aX, O, aY, aZ, P, l, bW, z, bX, A int32
	var B int32
	_ = bR
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f&2097220 == 4 {
		goto m
	}
	T = l6 & 4
	if T == 0 {
		goto h
	}
	if f&32 == 0 {
		goto h
	}
	if l6&2 != 0 {
		goto b
	}
	U = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a5 == 2 {
		goto n
	}
	V = U
	W = U
o:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if X != 0 {
		goto p
	}
	Y = 9357320
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn11873(m, V, W, 9257630, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
m:
	if l6&16 == 0 {
		goto b
	}
	if l1 == l4 {
		goto r
	}
	if l6&1 == 0 {
		goto s
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a1&2 != 0 {
		goto t
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a2 != 2 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 160 <= uint32(Q-F) {
		goto v
	}
	R = 176
	S = Q - q
	if uint32(S) <= uint32(R) {
		goto w
	}
	G = S
x:
	h = Fn9490(m, G)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[23])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + G
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 176
	C = h + 16
y:
	base.MemoryCopy(m, C, l0, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	n = C
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a4 | 8
	goto b
r:
	n = l0
	goto c
s:
	n = l0
	goto c
t:
	n = l0
	goto c
u:
	n = l0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 160
	C = F
	goto y
w:
	G = R
	goto x
a:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T == 0 {
		goto i
	}
	Z = 16
	aa = D & Z
	if aa != f&Z {
		goto z
	}
	aq = 64
	if uint32(D&aq) <= uint32(f&aq) {
		goto i
	}
	if l6&2 != 0 {
		goto b
	}
	ar = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bn == 2 {
		goto A
	}
	as = ar
	at = ar
B:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if au != 0 {
		goto C
	}
	av = 9357320
D:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw != 0 {
		goto E
	}
	ax = 9357320
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	Fn11873(m, as, at, 8563878, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	V = a7
	W = a6
	goto o
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = a8 + 16
	goto q
i:
	if l6&16 == 0 {
		goto G
	}
	if f&12 == 0 {
		goto H
	}
	if l1 == l4 {
		goto d
	}
	if l6&1 == 0 {
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bu&2 != 0 {
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bv != 2 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(ay-H) {
		goto I
	}
	az = 176
	aA = ay - r
	if uint32(aA) <= uint32(az) {
		goto J
	}
	I = aA
K:
	i = Fn9490(m, I)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[23])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + I
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 176
	s = i + 16
L:
	base.MemoryCopy(m, s, l0, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aB = l6 & 126
	J = s
	aC = bx
M:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aC | 8
	d = aB
	e = J
j:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aD != 0 {
		goto N
	}
	t = l2
O:
	if f&2097152 != 0 {
		goto P
	}
	j = l2
Q:
	if d&32 == 0 {
		goto R
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if t == bz {
		goto S
	}
	if l1 == l4 {
		goto T
	}
	if d&1 == 0 {
		goto U
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bA&2 != 0 {
		goto V
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bB != 2 {
		goto W
	}
	u = *(*int32)(unsafe.Add(a, _consts[23]))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 160 <= uint32(aE-K) {
		goto X
	}
	aF = 176
	aG = aE - u
	if uint32(aG) <= uint32(aF) {
		goto Y
	}
	L = aG
Z:
	k = Fn9490(m, L)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[23])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + L
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 176
	E = k + 16
aa:
	base.MemoryCopy(m, E, e, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = E
	v = d & -2
	o = E
e:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = t
	g = v
	c = o
k:
	if g&8 == 0 {
		goto l
	}
	aH = 7
	if uint32(D&aH) <= uint32(f&aH) {
		goto l
	}
	if g&2 != 0 {
		goto b
	}
	aI = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bD == 2 {
		goto ab
	}
	aJ = aI
	aK = aI
ac:
	aL = 9357320
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 0 {
		goto ad
	}
	aN = aL
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aO != 0 {
		goto af
	}
	aP = aL
ag:
	aQ = f & 1
	if aQ != 0 {
		goto ah
	}
	aR = 8605473
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if f&4 != 0 {
		goto aj
	}
	aS = 8907126
ak:
	if aQ != 0 {
		goto al
	}
	aT = aS
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn11873(m, aK, aJ, 8562695, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if l6&2 != 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 0 {
		goto an
	}
	aj = 0
	if ab&255 == 2 {
		goto ao
	}
	ak = aj
	al = aj
ap:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if am != 0 {
		goto aq
	}
	an = 9357320
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao != 0 {
		goto as
	}
	ap = 9357320
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	Fn11873(m, al, ak, 8563941, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ac = 0
	if ab&255 == 2 {
		goto au
	}
	ad = ac
	ae = ac
av:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if af != 0 {
		goto aw
	}
	ag = 9357320
ax:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ah != 0 {
		goto ay
	}
	ai = 9357320
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn11873(m, ae, ad, 8564000, b - -64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ad = bc
	ae = bb
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = bd + 16
	goto ax
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bf + 16
	goto az
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ak = bi
	al = bh
	goto ap
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = bj + 16
	goto ar
as:
	bl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = bl + 16
	goto at
A:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	as = bp
	at = bo
	goto B
C:
	bq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = bq + 16
	goto D
E:
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = bs + 16
	goto F
G:
	d = l6
	e = l0
	goto j
H:
	d = l6
	e = l0
	goto j
d:
	aB = l6
	J = l0
	aC = D
	goto M
I:
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 160
	s = H
	goto L
J:
	I = az
	goto K
N:
	t = aD
	goto O
P:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if by&64 == 0 {
		goto b
	}
	j = t
	goto Q
R:
	g = d
	c = e
	goto k
S:
	g = d
	c = e
	goto k
T:
	v = d
	o = e
	goto e
U:
	v = d
	o = e
	goto e
V:
	v = d
	o = e
	goto e
W:
	v = d
	o = e
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 160
	E = K
	goto aa
Y:
	L = aF
	goto Z
l:
	if g&4 == 0 {
		goto g
	}
	N = Fn11388(m, c, l1, j, l3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if g&2 != 0 {
		goto b
	}
	if N == 2 {
		goto g
	}
	if N == -1 {
		goto aA
	}
	Fn11389(m, c, l1, j, l3, N)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
g:
	if g&64 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&268435456 == 0 {
		goto b
	}
	if l1 == l4 {
		goto aB
	}
	if g&1 == 0 {
		goto aC
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bU&2 != 0 {
		goto aD
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bV != 2 {
		goto aE
	}
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 160 <= uint32(aX-O) {
		goto aF
	}
	aY = 176
	aZ = aX - y
	if uint32(aZ) <= uint32(aY) {
		goto aG
	}
	P = aZ
aH:
	l = Fn9490(m, P)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[23])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + P
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 176
	z = l + 16
aI:
	base.MemoryCopy(m, z, c, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = z
	bX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = bX
	B = z
f:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A & -268435457
	goto b
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aJ = bF
	aK = bE
	goto ac
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = bG + 16
	goto ae
af:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = bI + 16
	goto ag
ah:
	aR = 9357320
	goto ai
aj:
	aS = 8789122
	goto ak
al:
	aT = 8970458
	goto am
aA:
	bL = m.G0
	w = bL - 16
	m.G0 = w
	bM = Fn11378(m, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	p = Fn9479(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	aV = p + 160
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bP == aU {
		goto aJ
	}
	base.MemoryCopy(m, aV, c, int32(156))
aK:
	aW = p + 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bQ == 1 {
		goto aL
	}
	base.MemoryCopy(m, aW, j, int32(156))
aM:
	*(*int32)(unsafe.Add(a, uint32(p)+320)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+316)) = l1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	bR = Fn11308(m, bM, w)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.G0 = w + 16
	goto g
aJ:
	base.MemoryCopy(m, aV, c, int32(92))
	goto aK
aL:
	base.MemoryCopy(m, aW, j, int32(92))
	goto aM
aB:
	A = x
	B = c
	goto f
aC:
	A = x
	B = c
	goto f
aD:
	A = x
	B = c
	goto f
aE:
	A = x
	B = c
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 160
	z = O
	goto aI
aG:
	P = aY
	goto aH
}
func Fn11493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, c, an, H, ao, ap, aq, j, ar, n, o, as, p, I, at, J int32
	var v, K, L, q, i, N, au, O, k, P, av, Q, w, R, l, b int32
	var e, S, g, aw, x, ax, ay, az, aA, aB, aC, aD, aE, T, U, aF int32
	var A, V, aG, aH, aI, aJ, aK, aL, W, X, B, C, D, Y, r, Z int32
	var aM, aN, aO, aP, aa, h, aQ, aR, aS, aT, aU, aV, aW, aX, ab, ac int32
	var aY, aZ, a0, E, F, a1, a2, a3, a4, ad, ae, af, G, a5, a6, s int32
	var a7, a8, a9, ba, d, f, bb, bc, bd, be, ag, y, bf, ah, ai, aj int32
	var ak, bg, bh, bi, bj, bk, t, u, bl, al, bm, bn, bo, z int32
	_, _, _, _, _ = ao, aN, aT, bd, bh
	am = m.G0
	c = am - 16
	m.G0 = c
	if uint32(l2) <= 1 {
		goto t
	}
	j = Fn9490(m, l2&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	n = j + 16
	if l2 != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	o = l2 + n
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(as)
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	if l2&1 != 0 {
		goto w
	}
	K = p
	L = n
x:
	q = K
	i = L
y:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch N - 10 {
	case 0:
		goto i
	case 1, 2:
		k = q
		goto c
	case 3:
		goto z
	default:
	}
	if N != 92 {
		k = q
		goto c
	}
	l = i
j:
	if uint32(o) <= uint32(l) {
		goto A
	}
	b = l
	e = l
B:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if S == 92 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	d = e
	f = b + 1
a:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch bb - 10 {
	case 0:
		goto k
	default:
	case 3:
		goto D
	}
l:
	ag = d + 1
	if uint32(ag) < uint32(o) {
		b = f
		e = ag
		goto B
	}
	y = f
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bf)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = y - ah - 16
g:
	ai = *(*int32)(unsafe.Add(a, _consts[61]))
	if ai == 0 {
		goto E
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	bh = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+8, c+12, ak+16, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	Fn11805(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn9490(m, t&-8+24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	al = u + 16
	if t != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(t+al))) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9443(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	z = aj
h:
	m.G0 = c + 16
	return z
t:
	if l2 == 0 {
		goto H
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch H - 10 {
	case 0, 3:
		goto I
	default:
	}
J:
	aq = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	an = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	goto g
I:
	ao = 25637640
	ap = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = ap + 1
	goto J
b:
	return 0
u:
	base.MemoryCopy(m, n, l1, l2)
	goto v
w:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch I - 10 {
	case 0:
		goto n
	case 1, 2:
		v = p
		goto d
	case 3:
		goto K
	default:
	}
	if I != 92 {
		v = p
		goto d
	}
	l = n
	goto j
d:
	K = v
	L = j + 17
	goto x
n:
	J = p + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = J
	v = J
	goto d
K:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if at == 10 {
		v = p
		goto d
	}
	goto n
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	switch P - 10 {
	case 0:
		goto o
	case 1, 2:
		w = k
		goto e
	case 3:
		goto L
	default:
	}
	if P != 92 {
		w = k
		goto e
	}
	l = i + 1
	goto j
i:
	O = q + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = O
	k = O
	goto c
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if au == 10 {
		k = q
		goto c
	}
	goto i
e:
	R = i + 2
	if R != o {
		q = w
		i = R
		goto y
	}
	goto g
o:
	Q = k + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = Q
	w = Q
	goto e
L:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if av == 10 {
		w = k
		goto e
	}
	goto o
A:
	y = l
	goto m
C:
	g = e + 1
	if uint32(o) <= uint32(g) {
		goto M
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch x - 34 {
	case 0, 62:
		goto N
	default:
	case 2, 58:
		goto p
	case 54, 86:
		goto O
	case 67:
		goto P
	case 68:
		goto Q
	case 76:
		goto R
	case 80:
		goto S
	case 82:
		goto T
	case 83:
		goto U
	case 84:
		goto V
	}
	if x&248 == 48 {
		goto W
	}
	a9 = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ba)
	d = g
	f = b + 2
	goto a
M:
	aw = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aw)
	y = b + 1
	goto m
U:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aK != 123 {
		goto X
	}
	W = e + 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if X != 125 {
		goto Y
	}
	r = W
	Z = 0
Z:
	if Z != 0 {
		goto aa
	}
ab:
	aM = *(*int32)(unsafe.Add(a, _consts[64]))
	aN = Fn9987(m, aM, 8870606, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	Fn11805(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = -1
	goto h
O:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((T-48)&255) < 10 {
		goto q
	}
	switch T&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto q
	default:
	}
	aI = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aJ)
	d = g
	f = b + 2
	goto a
p:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	d = g
	f = b + 1
	goto a
N:
	if x == l3&255 {
		goto p
	}
	aD = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aE)
	d = g
	f = b + 2
	goto a
P:
	aC = 27
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	d = g
	f = b + 1
	goto a
V:
	aB = 11
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aB)
	d = g
	f = b + 1
	goto a
Q:
	aA = 12
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aA)
	d = g
	f = b + 1
	goto a
T:
	az = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(az)
	d = g
	f = b + 1
	goto a
S:
	ay = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ay)
	d = g
	f = b + 1
	goto a
R:
	ax = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	d = g
	f = b + 1
	goto a
q:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(U)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aF)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32((A-48)&255) < 10 {
		goto r
	}
	switch A&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto r
	default:
		V = e + 2
	}
ac:
	aG = Fn28007(m, c+12, 0, 16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aG)
	d = V
	f = b + 1
	goto a
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(A)
	V = e + 3
	goto ac
X:
	aL = 30044
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aL)
	d = g
	f = b + 2
	goto a
aa:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = aa
	h = Fn28006(m, W, aa, 16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if uint32(h) <= 1114111 {
		goto ad
	}
ae:
	aS = *(*int32)(unsafe.Add(a, _consts[64]))
	aT = Fn9987(m, aS, 8844544, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	Fn11805(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = -1
	goto h
Y:
	B = -1
	C = X
af:
	if uint32((C-48)&255) < 10 {
		goto s
	}
	switch C&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto s
	default:
		goto ab
	}
ag:
	r = D + e + 4
	Z = base.B2i32(uint32(D) < 4294967293)
	goto Z
s:
	D = B + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B+e+5))))
	if Y != 125 {
		B = D
		C = Y
		goto af
	}
	goto ag
ah:
	if uint32(h) <= 127 {
		goto ai
	}
	if uint32(h) <= 2047 {
		goto aj
	}
	if uint32(h) <= 65535 {
		goto ak
	}
	E = 63
	F = 128
	a1 = h&E | F
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(a1)
	a2 = int32(uint32(h)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a2)
	a3 = int32(uint32(h)>>6)&E | F
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a3)
	a4 = int32(uint32(h)>>12)&E | F
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a4)
	d = r
	f = b + 4
	goto a
ad:
	aR = *(*int32)(unsafe.Add(a, _consts[26]))
	if aR == 0 {
		goto ah
	}
	goto ae
ai:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	d = r
	f = b + 1
	goto a
aj:
	aW = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aW)
	aX = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aX)
	d = r
	f = b + 2
	goto a
ak:
	ab = 63
	ac = 128
	aY = h&ab | ac
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aY)
	aZ = int32(uint32(h)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aZ)
	a0 = int32(uint32(h)>>6)&ab | ac
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a0)
	d = r
	f = b + 3
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ae&248 != 48 {
		s = g
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if af&248 != 48 {
		goto al
	}
	G = e + 3
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(af)
	if ad < 52 {
		s = G
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if a5&1 != 0 {
		s = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	Fn11872(m, 128, 9166679, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	s = G
f:
	a7 = Fn28007(m, c+12, 0, 8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a7)
	d = s
	f = b + 1
	goto a
al:
	s = e + 2
	goto f
k:
	bd = 25637640
	be = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = be + 1
	goto l
D:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bc == 10 {
		goto l
	}
	goto k
E:
	z = 0
	goto h
F:
	base.MemoryCopy(m, al, bk, t)
	goto G
}
func Fn12749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ay, cp, b, i, cq, ba, cr, cs, bb, ct, cu, az, aA, bc, bd, cv int32
	var v, H, be, I, bf, bg, Q, cw, aB, R, S, f, T, h, g, aC int32
	var ac, d, ad, cx, cy, aD, bh, cz, bi, c, j, A, ae, J, e, w int32
	var cA, U, bj, cB, bk, bl, cC, bm, bn, bo, bp, bq, br, bs, K, L int32
	var cD, bt, bu, bv, bw, aE, bx, cE, by, aF, aG, bz, bA, cF, cG, aH int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, bB, cP, bC, bD, bE, bF, k, l int32
	var s, n, o, p, q, bG, cQ, aI, aJ, aK, aL, aM, aN, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, af, ag, ah, ai, aj, ak, al, am, an, bP, aO int32
	var B, x, r, C, t, y, u, D, z, E, cR, cS, aP, N, F, cT int32
	var bQ, bR, bS, G, V, cU, bT, bU, bV, bW, bX, bY, bZ, ao, W, ap int32
	var b0, aQ, aq, ar, cV, cW, cX, cY, b1, b2, b3, aR, aS, b4, cZ, b5 int32
	var b6, as, aT, b7, b8, X, Y, aU, Z, c0, b9, ca, c1, cb, c2, aa int32
	var aV, cc, c3, at, cd, c4, aW, au, c5, ce, c6, c7, O, aX, c8, c9 int32
	var av, da, aY, cf, cg, ch, ci, db, dc, cj, aZ, a0, a1, a2, a3, ck int32
	var dd, P, ab, a4, aw, a5, de, ax, df, dg, cl, cm, dh, a6, a7, a8 int32
	var a9, cn, co int32
	_, _ = cx, cT
	ay = 0
	cp = m.G0
	b = cp - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+52))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ba != 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = m.T0[cs].(func(*base.Module, int32) int32)(m, 501)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if bb != 0 {
		az = bb
		aA = 500
		goto i
	}
	Fn12391(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cn = ay
	co = b
v:
	m.G0 = co + 32
	return cn
i:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < cv {
		goto w
	}
	v = ay
	H = az
	be = bc
	I = aA
	bf = bd
	bg = cq & 64
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	cw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = aB
	S = cw - aB
	f = Q
	T = Q
	h = 9357320
	g = Q
	aC = be
	ac = aB
	d = bf
	ad = bg
y:
	if ad != 0 {
		goto z
	}
	if 64 < uint32(S) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	cx = Fn12398(m, l0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = ac - R + aD
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bh
	cz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = cz - aD
	c = aD
	j = bi
	A = bh
	ae = base.B2i32(S == bi)
j:
	J = 1
	if j == 0 {
		bP = aC
		goto k
	}
	e = aC + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 63 < uint32(w) {
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1+int32(uint32(w)>>3)&28)))
	if int32(uint32(cA)>>(uint(w)%32))&1 == 0 {
		goto d
	}
	if l2 == 0 {
		bP = e
		goto k
	}
	U = 0
	if j == 1 {
		goto B
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cB != 45 {
		goto d
	}
	if uint32(j) < 3 {
		goto C
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bk != 33 {
		goto D
	}
	bl = 3
	if j == bl {
		B = U
		x = c
		r = f
		C = h
		t = g
		y = bl
		u = e
		D = J
		z = d
		E = 1
		goto c
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if cC != 62 {
		goto d
	}
	B = U
	x = c
	r = f
	C = h
	t = g
	y = 4
	u = e
	D = J
	z = d
	E = 1
c:
	if t <= 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if r&-32 == 128 {
		goto F
	}
	aP = 65533
	if r <= 0 {
		F = aP
		goto g
	}
	if 1114111 < uint32(r) {
		F = aP
		goto g
	}
	if r&2147481600 == 55296 {
		F = aP
		goto g
	}
	N = r
G:
	if N < 128 {
		goto H
	}
	if uint32(N) < 2048 {
		goto I
	}
	F = N
g:
	cT = base.B2i32(uint32(F) < 65536)
	if uint32(F) < 65536 {
		goto J
	}
	bQ = 240
K:
	if uint32(F) < 65536 {
		goto L
	}
	bR = 18
M:
	bS = bQ
	G = F
	V = bR
N:
	cU = int32(uint32(G)>>(uint(V)%32)) | bS
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cU)
	bT = 2
	bU = V - bT
	bV = base.I32_div_u_s(bU&255, int32(6))
	bW = bV + bT
	bX = 1
	bY = bV + bX
	bZ = bY & 3
	if 18 <= uint32(bU) {
		goto O
	}
	b2 = bX
	b3 = V
P:
	aR = b + 28 + b2
	aS = b3 - 6
	b4 = bZ
Q:
	cZ = int32(uint32(G)>>(uint(aS)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cZ)
	b5 = 1
	b6 = b4 - b5
	if b6 != 0 {
		aR = aR + b5
		aS = aS - 6
		b4 = b6
		goto Q
	}
	as = bW
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	aT = x - t
	b7 = b + 28
	b8 = t
	X = as
R:
	Y = aT - A
	aU = Y + X
	if uint32(l4-v) < uint32(aU) {
		goto S
	}
	if uint32(aU) <= uint32(I-v) {
		goto T
	}
	b9 = 1
	ca = (aU + v) << (uint(b9) % 32)
	c1 = *(*int32)(unsafe.Add(a, _consts[66]))
	cb = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, H, ca|b9)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if cb == 0 {
		cl = H
		cm = I
		goto m
	}
	aa = cb
	aV = ca
U:
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aT != A {
		goto V
	}
	at = v
	cd = cc
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cd + b8
	if 0 < X {
		goto X
	}
	aW = at
Y:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+52)))
	if c5&64 != 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(au)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if ce-c6 < 501 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if 499 < c7-ce {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if aX == 0 {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	av = c8 - c9
	if uint32(av) < 81 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	aY = Fn12203(m, da, av-80)
	a = m.M
	if aY != 0 {
		goto Z
	}
	ci = av
aa:
	db = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	Fn12215(m, db, O, ci)
	a = m.M
e:
	if D == 0 {
		goto ab
	}
	if E != 0 {
		goto ac
	}
	cj = u
ad:
	P = aW
	ab = aa
	a4 = cj
	aw = aV
	a5 = z
n:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a5
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = m.T0[de].(func(*base.Module, int32) int32)(m, P+1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if ax == 0 {
		cl = ab
		cm = aw
		goto m
	}
	if P != 0 {
		goto ae
	}
af:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+P))) = uint8(dg)
	a6 = ax
	a7 = b
	a8 = ab
	a9 = aw
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = a8
	cn = a6
	co = a7
	goto v
u:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	az = ba
	aA = cr
	goto i
a:
	return 0
m:
	Fn12391(m, l0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a6 = 0
	a7 = b
	a8 = cl
	a9 = cm
	goto o
w:
	P = ay
	ab = az
	a4 = bc
	aw = aA
	a5 = bd
	goto n
ag:
	P = aZ
	ab = a0
	a4 = a1
	aw = a2
	a5 = a3
	goto n
p:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dd < 2 {
		v = aZ
		H = a0
		be = a1
		I = a2
		bf = a3
		bg = ck
		goto x
	}
	goto ag
k:
	aO = 0
	B = aO
	x = c
	r = f
	C = h
	t = g
	y = aO
	u = bP
	D = J
	z = d
	E = aO
	goto c
f:
	B = af
	x = ag
	r = ah
	C = ai
	t = aj
	y = ak
	u = al
	D = am
	z = an
	E = 0
	goto c
q:
	af = bH
	ag = bI
	ah = bJ
	ai = bK
	aj = bL
	ak = bO
	al = bM
	am = 0
	an = bN
	goto f
ah:
	bH = 0
	bI = aI
	bJ = aJ
	bK = aK
	bL = aL
	bM = aM
	bN = aN
	bO = -1
	goto q
z:
	c = R
	j = S
	A = ac
	ae = ad
	goto j
A:
	c = R
	j = S
	A = ac
	ae = ad
	goto j
d:
	if T != 0 {
		goto ai
	}
	switch w {
	case 0:
		goto aj
	default:
	case 10:
		goto ak
	case 13:
		goto al
	case 38:
		goto am
	}
	if 0 <= base.I32_extend8_s(w) {
		goto an
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+52)))
	if cG&1 == 0 {
		goto ao
	}
	bB = Fn12756(m, l0, c, j)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if 0 < bB {
		k = bB
		l = f
		s = 0
		n = h
		o = g
		p = e
		q = d
		goto b
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	af = bC
	ag = c
	ah = f
	ai = 8388673
	aj = g
	ak = -1
	al = e
	am = 0
	an = d
	goto f
B:
	bj = 1
	B = U
	x = c
	r = f
	C = h
	t = g
	y = bj
	u = e
	D = J
	z = d
	E = bj
	goto c
C:
	B = U
	x = c
	r = f
	C = h
	t = g
	y = 2
	u = e
	D = J
	z = d
	E = 1
	goto c
D:
	if bk != 62 {
		goto d
	}
	B = U
	x = c
	r = f
	C = h
	t = g
	y = 3
	u = e
	D = J
	z = d
	E = 1
	goto c
h:
	goto ah
b:
	bG = k + c
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if cQ < 2 {
		R = bG
		S = j - k
		f = l
		T = s
		h = n
		g = o
		aC = p
		ac = A
		d = q
		ad = ae
		goto y
	}
	aI = bG
	aJ = l
	aK = n
	aL = o
	aM = p
	aN = q
	goto h
ai:
	bm = w - 48
	if 9 < uint32(bm&255) {
		goto ap
	}
	bo = bm
aq:
	bp = bo + f*T
	if 1114112 <= bp {
		goto ar
	}
	bq = bp
as:
	br = 1
	k = br
	l = bq
	s = T
	n = h
	o = g + br
	p = e
	q = d
	goto b
r:
	bs = base.B2i32(w == 59)
	aI = c + bs
	aJ = f
	aK = h
	aL = g + bs
	aM = e
	aN = d
	goto h
ap:
	if T != 16 {
		goto r
	}
	bn = w | 32
	if 5 < uint32(bn-97) {
		goto r
	}
	bo = bn - 87
	goto aq
ar:
	bq = 1114112
	goto as
s:
	k = bE
	l = f
	s = 0
	n = bF
	o = g
	p = e
	q = d
	goto b
at:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	bE = K
	bF = bD
	goto s
al:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	bz = -1
	bA = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cF == 10 {
		af = aG
		ag = c
		ah = f
		ai = h
		aj = g
		ak = bz
		al = e
		am = bA
		an = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	af = aG
	ag = c
	ah = f
	ai = 9356698
	aj = g
	ak = bz
	al = e
	am = bA
	an = d
	goto f
ak:
	aF = 1
	k = aF
	l = f
	s = 0
	n = h
	o = g
	p = aF
	q = d + aF
	goto b
am:
	K = 1
	L = 0
	if l3 == L {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	if j == 1 {
		goto t
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cD != 35 {
		goto t
	}
	if uint32(j) < 3 {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bt&223 == 88 {
		goto au
	}
	if 9 < uint32((bt-48)&255) {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	bw = 2
	k = bw
	l = 0
	s = 10
	n = h
	o = bw
	p = e
	q = d
	goto b
t:
	aE = 1
	bx = Fn12757(m, c+aE, j-aE, aE, b+20, b+24)
	a = m.M
	if bx == 0 {
		goto at
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = cE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	bH = by
	bI = c
	bJ = f
	bK = bx
	bL = g
	bM = e
	bN = d
	bO = -1
	goto q
au:
	if j == 3 {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 10 <= uint32((bu-48)&255) {
		goto av
	}
aw:
	bv = 3
	k = bv
	l = 0
	s = 16
	n = h
	o = bv
	p = e
	q = d
	goto b
av:
	if 5 < uint32((bu|32-97)&255) {
		k = K
		l = f
		s = L
		n = h
		o = g
		p = e
		q = d
		goto b
	}
	goto aw
an:
	bE = 1
	bF = h
	goto s
ao:
	if uint32(A) < uint32(c) {
		aI = c
		aJ = f
		aK = h
		aL = g
		aM = e
		aN = d
		goto h
	}
	aH = Fn12758(m, l0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if aH == 0 {
		goto ax
	}
	Fn12407(m, l0, aH)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[6]))
	m.T0[cK].(func(*base.Module, int32))(m, aH)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
ay:
	cM = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cM | 1
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+52))
	aZ = v
	a0 = H
	a1 = e
	a2 = I
	a3 = d
	ck = cO & 64
	goto p
ax:
	Fn12404(m, l0, 31)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ay
E:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = x
	b7 = C
	b8 = B
	X = cR
	goto R
I:
	bS = 192
	G = N
	V = 6
	goto N
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(N)
	as = 1
	goto l
F:
	cS = int32(*(*int16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[67]))))
	N = cS
	goto G
J:
	bQ = 224
	goto K
L:
	bR = 12
	goto M
O:
	ao = 0
	W = V
az:
	ap = b + 28 + ao
	b0 = 4
	aQ = W - 24
	aq = 63
	ar = 128
	cV = int32(uint32(G)>>(uint(aQ)%32))&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(ap+b0))) = uint8(cV)
	cW = int32(uint32(G)>>(uint(W-18)%32))&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(ap+3))) = uint8(cW)
	cX = int32(uint32(G)>>(uint(W-12)%32))&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(ap+2))) = uint8(cX)
	cY = int32(uint32(G)>>(uint(W-6)%32))&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(ap+1))) = uint8(cY)
	b1 = ao + b0
	if bY&124 != b1 {
		ao = b1
		W = aQ
		goto az
	}
	if bZ == 0 {
		as = bW
		goto l
	}
	b2 = ao + 5
	b3 = aQ
	goto P
S:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Z = 0
	Fn12393(m, l0, 5, 114, 2, Z, Z, Z, Z, 9319059, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a6 = Z
	a7 = b
	a8 = H
	a9 = I
	goto o
T:
	aa = H
	aV = I
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y + cc
	if Y != 0 {
		goto aA
	}
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = Y + v
	cd = c3
	goto W
aA:
	base.MemoryCopy(m, aa+v, A, Y)
	goto aB
X:
	if X != 0 {
		goto aC
	}
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = c4 + at
	goto Y
aC:
	base.MemoryCopy(m, aa+at, b7, X)
	goto aD
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(O)+36))
	cg = cf + aY
	if uint32(cg) < uint32(cf) {
		goto aE
	}
	ch = cg
aF:
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = ch
	ci = av - aY
	goto aa
aE:
	ch = -1
	goto aF
ab:
	aZ = aW
	a0 = aa
	a1 = u
	a2 = aV
	a3 = z
	ck = ae
	goto p
ac:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dc + y
	cj = y + u
	goto ad
ae:
	base.MemoryCopy(m, ax, ab, P)
	goto af
}
func Fn12850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, d, j, y, z, A, k, B, l, n, b, C, D, e, E, F int32
	var G, g, o, H, I, J, K, L, h, N, p, q, O, P, Q, r int32
	var R, S, T, s, U, t, u, c, V, W, f, X, Y, Z, i, v int32
	var aa, ab, ac, ad, ae, w, af, ag int32
	x = m.G0
	d = x - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = Fn12883(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	p = l1
i:
	q = -1
	Fn12855(m, l0, j, 0, p, q, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = Q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	R = Fn12883(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if T != 0 {
		goto c
	}
	s = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 8908852
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	c = 0
	V = Fn12280(m, c, c, c, c, c, 14, s, 3, c, u, t, c, U-t, 9314194, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 <= V {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	Fn12269(m, f, f, f, 14, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Fn12884(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if i == 0 {
		goto d
	}
	if i == 124 {
		goto d
	}
	if i != 41 {
		v = 0
		goto l
	}
d:
	v = l1
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = Fn12873(m, l0, r, v, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		goto m
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == w {
		r = af
		goto k
	}
	goto b
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A != 0 {
		goto e
	}
	k = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 8908852
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	b = 0
	C = Fn12280(m, b, b, b, b, b, 14, k, 3, b, n, l, b, B-l, 9314194, d+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	Fn12269(m, e, e, e, 14, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	Fn12884(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if g == 0 {
		goto f
	}
	if g == 124 {
		goto f
	}
	if g != 41 {
		o = 0
		goto n
	}
f:
	o = l1
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = Fn12873(m, l0, j, o, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn12859(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto b
h:
	h = Fn12849(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	p = h
	goto i
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn12859(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto b
}
func Fn12883(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, b, g, i, u, y, z, aI, aJ, aK, Z, aL, L, aM, aa, aN int32
	var aO, ab, aP, ac, aQ, N, j, ad, aR, ae, af, p, aS, aT, A, aU int32
	var ag, O, ah, aV, e, aW, B, aX, ai, aj, h, k, v, C, D, aY int32
	var aZ, a0, ak, a1, P, a2, al, a3, a4, am, a5, an, a6, Q, w, ao int32
	var a7, ap, aq, q, a8, a9, E, ba, bb, bc, bd, ar, be, as, at, au int32
	var av, r, bf, bg, F, bh, bi, R, bj, aw, bk, ax, S, bl, ay, bm int32
	var T, bn, bo, az, bp, U, V, bq, W, br, bs, X, bt, aA, G, bu int32
	var bv, aB, aC, aD, s, bw, bx, H, by, bz, c, bA, I, bB, bC, x int32
	var bD, f, bE, J, bF, bG, Y, bH, aE, aF, aG, t, bI, bJ, K, bK int32
	var bL, d int32
	var l, n, o int64
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = b + 76
	if g == 0 {
		goto k
	}
	if i == 0 {
		goto k
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	y = u & 255
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= u {
		goto r
	}
	if z < 2 {
		goto b
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if -65 < aI {
		goto b
	}
	if uint32(u) <= 4294967263 {
		goto s
	}
	if z == 2 {
		goto b
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if -65 < aK {
		goto b
	}
	if uint32(u) <= 4294967279 {
		goto t
	}
	if uint32(z) < 4 {
		goto b
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	if -65 < aN {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ab = y<<18&1835008 | aO&63<<12
	if uint32(ab-1114112) < 4293918720 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	ac = 63
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	j = aP&ac | aQ&ac<<6 | ab
f:
	if j < 0 {
		goto u
	}
	if j&2147483644 == 40 {
		goto e
	}
	switch j - 46 {
	case 0, 17, 45, 46, 47:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44:
		goto l
	default:
	}
	if j == 124 {
		goto e
	}
	if j != 0 {
		goto l
	}
e:
	ag = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch ah - 40 {
	case 0:
		goto v
	case 1, 2, 3, 4, 5:
		d = ag
		goto c
	case 6:
		goto m
	default:
	}
	switch ah - 91 {
	case 0:
		goto w
	case 1:
		goto m
	default:
		d = ag
	}
c:
	m.G0 = b + 80
	return d
g:
	d = 1
	goto c
m:
	Fn12886(m, l0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto g
w:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + x
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	f = m.T0[bD].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if f == 0 {
		goto x
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	Fn12885(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bH == 93 {
		goto y
	}
	aE = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 8908188
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	t = 0
	bI = Fn12280(m, t, t, t, t, t, 14, aE, 3, t, aG, aF, t, Y-aF, 9314194, b+32)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 <= bI {
		d = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	K = 0
	Fn12269(m, K, K, K, 14, K)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = x
	goto c
v:
	ar = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	be = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if 50 <= be {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = Fn12849(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if R != 0 {
		goto A
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = Fn12849(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if S != 0 {
		goto C
	}
D:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bo + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn12850(m, l0, T)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bq == 124 {
		goto E
	}
	G = V
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bu - 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bv == 41 {
		goto G
	}
	aB = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = 9272418
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	s = 0
	bw = Fn12280(m, s, s, s, s, s, 14, aB, 3, s, aD, aC, s, G-aC, 9314194, b+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 <= bw {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	H = 0
	Fn12269(m, H, H, H, 14, H)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
n:
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	c = m.T0[bz].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if c == 0 {
		goto H
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bn
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bC
	goto g
l:
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	e = m.T0[aV].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if e == 0 {
		goto I
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	ai = 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 4
	aj = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = b + 76
	if h == 0 {
		goto o
	}
	if k == 0 {
		goto o
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	C = v & 255
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= v {
		goto J
	}
	if D < 2 {
		goto d
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	if -65 < aY {
		goto d
	}
	if uint32(v) <= 4294967263 {
		goto K
	}
	if D == 2 {
		goto d
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if -65 < a0 {
		goto d
	}
	if uint32(v) <= 4294967279 {
		goto L
	}
	if uint32(D) < 4 {
		goto d
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if -65 < a3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	am = C<<18&1835008 | a4&63<<12
	if uint32(am-1114112) < 4293918720 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	an = 63
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	w = a5&an | a6&an<<6 | am
h:
	if w < 0 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = w
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc + bd
	goto g
i:
	j = N
	goto f
p:
	N = -1
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto p
k:
	if i == 0 {
		goto p
	}
	goto b
r:
	if z <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	j = y
	goto f
s:
	if uint32(u) < 4294967234 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	j = y<<6&1984 | aJ&63
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	Z = y << 12 & 61440
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	L = Z | aL&63<<6
	if uint32(L) < 2048 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aa = L | aM&63
	if uint32(L) < 55296 {
		N = aa
		goto i
	}
	if uint32(Z) < 57344 {
		goto b
	}
	N = aa
	goto i
u:
	ad = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = 9165809
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	p = 0
	aS = Fn12280(m, p, p, p, p, p, 14, ad, 3, p, af, ae, p, aR-ae, 9314194, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if 0 <= aS {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	A = 0
	Fn12269(m, A, A, A, 14, A)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		goto e
	}
a:
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	B = 0
	Fn12269(m, B, B, B, 14, B)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = -1
	goto c
j:
	w = Q
	goto h
q:
	Q = -1
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto q
o:
	if k == 0 {
		goto q
	}
	goto d
J:
	if D <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	w = C
	goto h
K:
	if uint32(v) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	w = C<<6&1984 | aZ&63
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	ak = C << 12 & 61440
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	P = ak | a1&63<<6
	if uint32(P) < 2048 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	al = P | a2&63
	if uint32(P) < 55296 {
		Q = al
		goto j
	}
	if uint32(ak) < 57344 {
		goto d
	}
	Q = al
	goto j
M:
	ao = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = 9165809
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	q = 0
	a8 = Fn12280(m, q, q, q, q, q, 14, ao, 3, q, aq, ap, q, a7-ap, 9314194, b - -64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 <= a8 {
		d = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	E = 0
	Fn12269(m, E, E, E, 14, E)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = aj
	goto c
z:
	as = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = 8936578
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = -1
	r = 0
	bf = Fn12280(m, r, r, r, r, r, 14, as, 3, r, au, at, r, ar-at, 9314194, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if 0 <= bf {
		d = av
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	F = 0
	Fn12269(m, F, F, F, 14, F)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = av
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	aw = -1
	Fn12855(m, l0, bi, 0, R, aw, aw)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	ay = -1
	Fn12855(m, l0, ax, 0, S, ay, ay)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto D
E:
	W = V
N:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if br == 0 {
		goto O
	}
	aA = W
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U
	G = aA
	goto F
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W + 1
	Fn12850(m, l0, U)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bt == 124 {
		W = X
		goto N
	}
	aA = X
	goto P
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	goto n
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	I = 0
	Fn12269(m, I, I, I, 14, I)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = -1
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	J = 0
	Fn12269(m, J, J, J, 14, J)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = x
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y + 1
	d = x
	goto c
}
func Fn13505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, aG, bC, n, aH, j, t, aI, k, h, u, v, w, I, J, K int32
	var L, N, o, g, O, aj, P, aJ, aK, bD, bE, aL, bF, aM, Q, aN int32
	var bG, aO, R, aP, bH, bI, bJ, bK, aQ, ak, bL, aR, al, aS, am, bM int32
	var bN, aT, aU, S, aV, bO, bP, bQ, bR, aW, an, bS, aX, ao, aY, aZ int32
	var bT, bU, a0, a1, i, ap, a2, x, aq, a3, y, ar, a4, z, as, a5 int32
	var A, at, a6, a7, p, bV, bW, T, U, q, B, a8, a9, V, C, D int32
	var ba, au, av, bb, bc, bd, be, c, b, d, bf, l, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, W, aw, bg, b6, X, ax, bh, b7, Y, ay, bi int32
	var bj, b8, Z, az, bk, E, b9, bl, ca, bm, aA, e, f, aa, ab, cb int32
	var aB, ac, bn, cc, cd, ce, cf, bo, aC, cg, bp, aD, bq, ad, br, ch int32
	var ci, cj, ck, bs, aE, cl, bt, aF, ae, cm, cn, bu, co, cp, cq, af int32
	var F, ag, bv, bw, bx, by, G, ah, bz, bA, H, r, s, bB int32
	ai = l0
	aG = 1
y:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	n = ai
	aH = bC
	j = aG
z:
	t = 0
	switch aH & 255 {
	case 0:
		bB = j
		goto k
	default:
		k = n
		h = 1
		u = t
	case 32, 44, 58, 59:
		goto A
	case 33:
		goto B
	case 43:
		goto C
	case 45:
		goto D
	case 64:
		goto E
	}
e:
	v = 0
	w = v
	I = t
	J = v
	K = v
	L = v
	N = v
	o = k
F:
	g = 0
G:
	O = g + o
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((aj&223-65)&255) < 26 {
		goto f
	}
	if uint32((aj-48)&255) < 10 {
		goto f
	}
	P = aj & 255
	aJ = P - 45
	if int32(1)<<(uint(aJ)%32)&65539 != 0 {
		goto H
	}
	aK = 0
I:
	if aK != 0 {
		goto f
	}
	if P == 95 {
		goto f
	}
	if g != 0 {
		goto J
	}
	Fn15026(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	Fn15027(m, 8984303, 991, 8581272)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	aL = 0
	Fn15028(m, 20, 280, aL, aL)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	return 0
K:
	return bB
k:
	goto K
d:
	if r&255 != 0 {
		n = H
		aH = r
		j = s
		goto z
	}
	bB = s
	goto k
b:
	bx = g + o
	if P == 43 {
		goto L
	}
	by = bx
M:
	G = by
N:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bz = ah - 32
	if int32(1)<<(uint(bz)%32)&201330689 != 0 {
		goto O
	}
	bA = 0
P:
	if bA != 0 {
		H = G
		r = ah
		s = j
		goto d
	}
	if ah == 0 {
		H = G
		r = ah
		s = j
		goto d
	}
	G = G + 1
	goto N
g:
	F = g + o
Q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bv = ag - 32
	if int32(1)<<(uint(bv)%32)&201330689 != 0 {
		goto R
	}
	bw = 0
S:
	if bw != 0 {
		H = F
		r = ag
		s = af
		goto d
	}
	if ag == 0 {
		H = F
		r = ag
		s = af
		goto d
	}
	F = F + 1
	goto Q
l:
	af = 0
	goto g
T:
	cp = Fn13504(m, l1, l2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	if cp != 0 {
		af = j
		goto g
	}
	goto l
A:
	ai = n + 1
	aG = j
	goto y
E:
	aI = 1
	k = n + aI
	h = 5
	u = aI
	goto e
B:
	k = n + 1
	h = 2
	u = t
	goto e
C:
	k = n + 1
	h = 4
	u = t
	goto e
D:
	k = n + 1
	h = 3
	u = t
	goto e
U:
	aB = 1154
	switch g - 8 {
	case 0:
		goto V
	default:
		ae = aB
	case 2:
		goto W
	}
h:
	Fn15026(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	Fn15027(m, 8984303, ae, 8581272)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	bu = 0
	Fn15028(m, 20, 280, bu, bu)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto c
	}
	goto l
X:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = base.B2i32(h != 3) & base.B2i32(h != 6)
	if ba != 0 {
		goto Y
	}
	au = D
Z:
	if au == 0 {
		goto aa
	}
	if ba != 0 {
		goto ab
	}
	av = C
ac:
	if av == 0 {
		goto ad
	}
	bb = 16
	if h == 3 {
		goto ae
	}
	bc = 12
af:
	if h == 6 {
		goto ag
	}
	bd = bc
ah:
	be = V & 31
	c = D
	b = av
	d = C
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(b+bd)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if B == bX {
		goto m
	}
	e = c
	f = d
a:
	if b == au {
		aa = e
		ab = f
		goto i
	}
	if bf != 0 {
		c = e
		b = bf
		d = f
		goto ai
	}
	aa = e
	ab = f
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	H = O
	r = cb
	s = j
	goto d
J:
	if u != 0 {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aM == 0 {
		goto b
	}
	Q = l3
	aN = aM
aj:
	bG = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = 0
	if g == aO {
		goto ak
	}
	R = aO
al:
	aP = o + R
	bH = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	bI = Fn15868(m, bH)
	a = m.M
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(bG+R))))
	bK = Fn15868(m, bJ)
	a = m.M
	aQ = bI - bK
	if aQ != 0 {
		al = aQ
		goto n
	}
	ak = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bL == ak {
		al = ak
		goto n
	}
	aR = R + 1
	if uint32(aR) < uint32(g) {
		R = aR
		goto al
	}
	al = ak
n:
	aS = al
am:
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aS == 0 {
		goto an
	}
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if aT == 0 {
		goto o
	}
	aU = 0
	if g == aU {
		goto ap
	}
	S = aU
aq:
	aV = o + S
	bO = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	bP = Fn15868(m, bO)
	a = m.M
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aT+S))))
	bR = Fn15868(m, bQ)
	a = m.M
	aW = bP - bR
	if aW != 0 {
		ao = aW
		goto p
	}
	an = 0
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if bS == an {
		ao = an
		goto p
	}
	aX = S + 1
	if uint32(aX) < uint32(g) {
		S = aX
		goto aq
	}
	ao = an
p:
	aY = ao
ar:
	if aY != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+g))))
	if bU == 0 {
		i = aZ
		goto q
	}
o:
	a0 = Q + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 != 0 {
		Q = a0
		aN = a1
		goto aj
	}
	goto b
f:
	g = g + 1
	goto G
H:
	aK = base.B2i32(uint32(aJ) <= 16)
	goto I
c:
	return 0
as:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ap == 0 {
		x = I
		goto r
	}
	if I == 0 {
		goto at
	}
	a2 = ap & I
	if a2 == 0 {
		goto b
	}
	x = a2
r:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aq == 0 {
		y = K
		goto s
	}
	if K == 0 {
		goto au
	}
	a3 = aq & K
	if a3 == 0 {
		goto b
	}
	y = a3
s:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ar == 0 {
		z = L
		goto t
	}
	if L == 0 {
		goto av
	}
	a4 = ar & L
	if a4 == 0 {
		goto b
	}
	z = a4
t:
	as = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if as == 0 {
		A = N
		goto u
	}
	if N == 0 {
		goto aw
	}
	a5 = as & N
	if a5 == 0 {
		goto b
	}
	A = a5
u:
	at = *(*int32)(unsafe.Add(a, uint32(i)+48))
	a6 = at & 31
	if a6 == 0 {
		goto ax
	}
	if J&31 == 0 {
		p = a6
		goto v
	}
	a7 = (at | -32) & J
	if a7&31 == 0 {
		goto b
	}
	p = a7
v:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	if bV != 0 {
		goto ay
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if U == T {
		q = w
		B = T
		goto j
	}
	if w == 0 {
		goto az
	}
	if w != U {
		goto b
	}
	q = U
	B = T
j:
	a8 = 32
	if p&a8 != 0 {
		goto aA
	}
	a9 = p | a8
aB:
	if int32(uint32(at&32)>>5) != 0 {
		goto aC
	}
	V = p
aD:
	if P == 43 {
		w = q
		I = x
		J = V
		K = y
		L = z
		N = A
		o = O + 1
		goto F
	}
	goto X
q:
	goto as
ak:
	aS = 0
	goto am
an:
	bM = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+g))))
	if bN == 0 {
		i = am
		goto q
	}
	goto ao
ap:
	aY = 0
	goto ar
at:
	x = ap
	goto r
au:
	y = aq
	goto s
av:
	z = ar
	goto t
aw:
	A = as
	goto u
ax:
	p = J
	goto v
ay:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = w
	B = bW
	goto j
az:
	q = U
	B = T
	goto j
aA:
	a9 = p
	goto aB
aC:
	V = a9
	goto aD
Y:
	au = C
	goto Z
aa:
	aa = D
	ab = C
	goto i
ab:
	av = D
	goto ac
ad:
	aa = D
	ab = C
	goto i
ae:
	bc = bb
	goto af
ag:
	bd = bb
	goto ah
m:
	if x == 0 {
		goto aE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bY&x == 0 {
		e = c
		f = d
		goto a
	}
aE:
	if y == 0 {
		goto aF
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bZ&y == 0 {
		e = c
		f = d
		goto a
	}
aF:
	if z == 0 {
		goto aG
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if b0&z == 0 {
		e = c
		f = d
		goto a
	}
aG:
	if A == 0 {
		goto aH
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if b1&A == 0 {
		e = c
		f = d
		goto a
	}
aH:
	if q == 0 {
		goto aI
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if q != b2 {
		e = c
		f = d
		goto a
	}
aI:
	if be == 0 {
		goto aJ
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if b3&be == 0 {
		e = c
		f = d
		goto a
	}
aJ:
	if uint32(V) < 32 {
		goto aK
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	if b4&32 == 0 {
		e = c
		f = d
		goto a
	}
aK:
	switch h - 1 {
	case 0:
		goto aL
	default:
	case 3:
		goto aM
	}
	if h == 3 {
		goto aN
	}
	if h == 6 {
		goto aO
	}
	if h != 2 {
		goto aP
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != b {
		goto aQ
	}
	bl = E
aR:
	if b == d {
		goto aS
	}
	bm = d
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		goto aU
	}
aV:
	if aA != 0 {
		goto aW
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	e = bl
	f = bm
	goto a
aM:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b6 == 0 {
		goto aY
	}
	if b == d {
		goto aZ
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ax != 0 {
		goto a0
	}
a1:
	if X != 0 {
		goto a2
	}
a3:
	if c == b {
		goto a4
	}
	bh = c
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = bh
	f = b
	goto a
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b5 != 0 {
		goto a6
	}
	if b == d {
		goto a7
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw != 0 {
		goto a8
	}
a9:
	if W != 0 {
		goto ba
	}
bb:
	if c == b {
		goto bc
	}
	bg = c
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	e = bg
	f = b
	goto a
a6:
	e = c
	f = d
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	e = c
	f = d
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = W
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aw
	goto bb
bc:
	bg = W
	goto bd
aY:
	e = c
	f = d
	goto a
aZ:
	e = c
	f = d
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = X
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = ax
	goto a3
a4:
	bh = X
	goto a5
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b7 == 0 {
		goto be
	}
	if c == b {
		goto bf
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ay != 0 {
		goto bg
	}
bh:
	if Y != 0 {
		goto bi
	}
bj:
	if b == d {
		goto bk
	}
	bi = d
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	e = b
	f = bi
	goto a
be:
	e = c
	f = d
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	e = c
	f = d
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = Y
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ay
	goto bj
bk:
	bi = Y
	goto bl
aO:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b8 == 0 {
		goto bm
	}
	if c == b {
		goto bn
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if az != 0 {
		goto bo
	}
bp:
	if Z != 0 {
		goto bq
	}
br:
	if b == d {
		goto bs
	}
	bk = d
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	e = b
	f = bk
	goto a
bm:
	e = c
	f = d
	goto a
bn:
	e = c
	f = d
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = Z
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	goto br
bs:
	bk = Z
	goto bt
aP:
	e = c
	f = d
	goto a
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = E
	bl = c
	goto aR
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = ca
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aA
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = E
	goto aX
V:
	ad = 0
bu:
	br = k + ad
	ch = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	ci = Fn15868(m, ch)
	a = m.M
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ad)+uint32(_consts[68]))))
	ck = Fn15868(m, cj)
	a = m.M
	bs = ci - ck
	if bs != 0 {
		aF = bs
		goto w
	}
	aE = 0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cl == aE {
		aF = aE
		goto w
	}
	bt = ad + 1
	if uint32(bt) < 8 {
		ad = bt
		goto bu
	}
	aF = aE
w:
	if aF == 0 {
		goto T
	}
	ae = aB
	goto h
W:
	ac = 0
bv:
	bn = k + ac
	cc = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	cd = Fn15868(m, cc)
	a = m.M
	ce = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[69]))))
	cf = Fn15868(m, ce)
	a = m.M
	bo = cd - cf
	if bo != 0 {
		aD = bo
		goto x
	}
	aC = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cg == aC {
		aD = aC
		goto x
	}
	bp = ac + 1
	if uint32(bp) < 9 {
		ac = bp
		goto bv
	}
	aD = aC
x:
	if aD != 0 {
		ae = aB
		goto h
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if uint32((bq-54)&255) < 250 {
		ae = 1148
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+80)) = bq - 48
	af = j
	goto g
R:
	bw = base.B2i32(uint32(bv) <= 27)
	goto S
L:
	by = bx + 1
	goto M
O:
	bA = base.B2i32(uint32(bz) <= 27)
	goto P
}
func Fn15890(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, p, s, u, y, A, E, G, J, L, P, Y, aa, ag, ai, ap
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, az, aB, aD, aF, aH, aN, aP, aR, aX, aZ, a1, a3, bh, bk, bm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bo, bB, bE, bG, bI, bW, bZ, b1, b3, ci, ck, cv, cx, cI, cK, cS
	_, _, _, _, _ = cU, c2, c4, dc, de
	Fn15567(m, 23456228)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn15567(m, 23456600)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15567(m, 23456724)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15567(m, 23374324)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15567(m, 23374820)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15567(m, 23375192)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15567(m, 23375316)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15567(m, 23456352)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15567(m, 23374448)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15567(m, 23374944)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15567(m, 23456848)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn16123(m, 9014142, 32770, 9129357)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn16123(m, 8416166, 32770, 9129357)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15567(m, 23456104)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn16123(m, 9051945, 32770, 9129488)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn16123(m, 8552051, 32770, 9129488)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15567(m, 23374200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15567(m, 23374696)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn16123(m, 9187518, 32770, 9129654)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn16123(m, 9185313, 32770, 9129654)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15567(m, 23456476)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15567(m, 23374572)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn16123(m, 9132340, 32770, 9117560)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn16123(m, 8994244, 32770, 9117560)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15567(m, 23375068)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn16123(m, 9132480, 32770, 9187688)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn16123(m, 8994405, 32770, 9187688)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15567(m, 23375440)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn16123(m, 8630875, 32770, 8630685)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15567(m, 23456972)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15567(m, 23457096)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15567(m, 23457220)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15567(m, 23457716)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15567(m, 23457468)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15567(m, 23457592)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15567(m, 23457344)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn16123(m, 9137308, 32770, 9129524)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn16123(m, 9005264, 32770, 9129524)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15567(m, 23458212)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15567(m, 23457964)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15567(m, 23458088)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15567(m, 23457840)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn16123(m, 9125705, 32770, 9129515)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn16123(m, 8934631, 32770, 9129515)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15567(m, 23458460)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15567(m, 23458336)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15567(m, 23458708)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15567(m, 23458584)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15567(m, 23458832)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn16123(m, 9179211, 32770, 9129635)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn16123(m, 9178866, 32770, 9129635)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15567(m, 23459328)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15567(m, 23459080)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15567(m, 23459204)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15567(m, 23458956)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15567(m, 23459576)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15567(m, 23459452)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn16123(m, 9191790, 32770, 9129778)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn16123(m, 9191091, 32770, 9129778)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn16123(m, 9164521, 32770, 9129778)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn16123(m, 9182416, 32770, 9129643)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn16123(m, 9209463, 32770, 9129828)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15567(m, 23460072)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15567(m, 23459824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15567(m, 23459948)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15567(m, 23459700)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn16123(m, 9101853, 32770, 9129496)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn16123(m, 8772353, 32770, 9129496)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn16123(m, 8740221, 32770, 9129496)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15567(m, 23460568)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15567(m, 23460320)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15567(m, 23460444)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15567(m, 23460196)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn16123(m, 9021717, 32770, 9129617)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn16123(m, 8446359, 32770, 9129617)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn16123(m, 8972961, 32770, 9129617)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn16123(m, 8972882, 32770, 9129617)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15567(m, 23460816)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15567(m, 23460692)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15567(m, 23461064)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn15567(m, 23461188)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15567(m, 23461312)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn15567(m, 23460940)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15567(m, 23461436)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15567(m, 23463296)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15567(m, 23465032)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15567(m, 23463668)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn15567(m, 23463916)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15567(m, 23464288)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn16123(m, 8630780, 32770, 8630777)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15567(m, 23464660)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn16123(m, 8938192, 32770, 8938189)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn16123(m, 9164277, 32770, 9129533)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn16123(m, 9164052, 32770, 9129533)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15567(m, 23461684)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn15567(m, 23461560)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15567(m, 23461932)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15567(m, 23462056)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn15567(m, 23462180)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn15567(m, 23461808)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15567(m, 23462304)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn15567(m, 23463420)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15567(m, 23465156)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15567(m, 23464040)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15567(m, 23464412)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn16123(m, 8630888, 32770, 8630885)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15567(m, 23464784)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn16123(m, 8938230, 32770, 8938227)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn16123(m, 9192155, 32770, 9129786)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn16123(m, 9192128, 32770, 9129786)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15567(m, 23462552)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn15567(m, 23462428)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15567(m, 23462800)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15567(m, 23462924)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15567(m, 23463048)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15567(m, 23462676)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn15567(m, 23463172)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15567(m, 23463544)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn15567(m, 23465280)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15567(m, 23463792)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn15567(m, 23464164)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15567(m, 23464536)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn16123(m, 8630830, 32770, 8630827)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15567(m, 23464908)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn16123(m, 8938211, 32770, 8938208)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn16123(m, 9169201, 32770, 9129575)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn16123(m, 9168431, 32770, 9129575)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15567(m, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn15567(m, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15567(m, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn15567(m, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15567(m, 23465776)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15567(m, 23465404)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15567(m, 23465528)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15567(m, 23466892)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn15567(m, 23467264)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15567(m, 23467636)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn15567(m, 23465652)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15567(m, 23468008)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15567(m, 23468380)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn16123(m, 9164430, 32770, 9129545)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn16123(m, 9164234, 32770, 9129545)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15567(m, 23466272)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn15567(m, 23465900)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15567(m, 23466024)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15567(m, 23467016)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn15567(m, 23467388)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn15567(m, 23467760)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15567(m, 23466148)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn15567(m, 23468132)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn15567(m, 23468504)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn16123(m, 9192172, 32770, 9129798)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn16123(m, 9192135, 32770, 9129798)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn15567(m, 23466768)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn15567(m, 23466396)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15567(m, 23466520)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15567(m, 23467140)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15567(m, 23467512)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn15567(m, 23467884)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn15567(m, 23466644)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn15567(m, 23468256)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn15567(m, 23468628)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn16123(m, 9169410, 32770, 9129587)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn16123(m, 9168701, 32770, 9129587)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15567(m, 23468876)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn15567(m, 23468752)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn15567(m, 23469124)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn15567(m, 23469248)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn15567(m, 23469372)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn15567(m, 23469000)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = Fn16123(m, 9164438, 32770, 9129558)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn16123(m, 9164242, 32770, 9129558)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn15567(m, 23469744)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn15567(m, 23469620)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn15567(m, 23469992)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn15567(m, 23470116)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn15567(m, 23470240)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn15567(m, 23469868)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn16123(m, 9192180, 32770, 9129811)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = Fn16123(m, 9192143, 32770, 9129811)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn15567(m, 23470612)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn15567(m, 23470488)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn15567(m, 23470860)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn15567(m, 23470984)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn15567(m, 23471108)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn15567(m, 23470736)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn16123(m, 9169418, 32770, 9129600)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn16123(m, 9168709, 32770, 9129600)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn15567(m, 23469496)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15567(m, 23470364)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn15567(m, 23471232)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn15567(m, 23471356)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn15567(m, 23471480)
	a = m.M
	dk = m.ExcPending
	if dk == 0 {
		dl = 1
		*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(dl)
		return
	}
a:
	return
}
func Fn17163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, bn, bo, dE, bp, dF, z, A, F, dG, w, Z, aa, ab, dH, bq int32
	var dI, ac, G, br, bs, bt, ad, bu, bv, ae, af, bw, bx, ag, ah, by int32
	var ai, aj, bz, ak, al, bA, bB, bC, bD, bE, bF, bG, bH, dJ, am, bI int32
	var bJ, an, bK, ao, ap, bL, aq, ar, bM, as, at, bN, bO, au, dK, av int32
	var x, dL, B, bP, bQ, bR, bS, bT, aw, bU, bV, bW, bX, bY, bZ, b0 int32
	var ax, b1, b2, b3, b4, b5, b6, b7, ay, b8, b9, C, ca, cb, cc, cd int32
	var ce, az, cf, cg, H, dM, dN, ch, dO, dP, r, v, dQ, u, ci, dR int32
	var aA, dS, aB, cj, dT, dU, ck, dV, cl, cm, dW, dX, cn, dY, y, aC int32
	var aD, aE, dZ, co, d0, aF, I, cp, cq, cr, aG, cs, ct, aH, aI, cu int32
	var cv, aJ, aK, cw, aL, aM, cx, aN, aO, cy, cz, cA, cB, cC, cD, cE int32
	var cF, d1, aP, cG, cH, aQ, cI, aR, aS, cJ, aT, aU, cK, aV, aW, cL int32
	var cM, J, s, cN, d2, d3, cO, d4, d, d5, e, d6, cP, d7, d8, cQ int32
	var d9, c, ea, eb, ec, cR, ed, ee, K, ef, cS, eg, cT, eh, cU, ei int32
	var aX, ej, ek, el, cV, em, f, en, h, eo, cW, g, ep, cX, eq, er int32
	var cY, aY, cZ, c0, es, et, eu, ev, ew, ex, ey, ez, eA, eB, c1, eC int32
	var eD, c2, eE, c3, eF, eG, c4, eH, c5, eI, eJ, eK, eL, c6, eM, D int32
	var c7, aZ, L, eN, eO, eP, eQ, a0, a1, c8, c9, da, db, a2, eR, dc int32
	var dd, de, df, dg, dh, N, E, eS, O, eT, eU, di, dj, eV, eW, eX int32
	var dk, dl, eY, eZ, e0, dm, dn, e1, e2, e3, a3, a4, a5, P, do, e4 int32
	var e5, e6, a6, dp, e7, e8, t, e9, fa, fb, a7, fc, fd, fe, ff, fg int32
	var dq, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, a8, fu int32
	var a9, fv, ba, fw, dr, fx, fy, bb, fz, fA, fB, fC, fD, fE, fF, bc int32
	var fG, bd, ds, fH, fI, fJ, dt, fK, fL, fM, fN, du, fO, dv, fP, fQ int32
	var fR, be, fS, Q, R, S, T, U, V, W, b, j, k, l, n, o int32
	var p, q, fT, fU, fV, fW, fX, fY, fZ, f0, f1, dw, f2, dx, bf, f3 int32
	var X, dy, Y, bg, bh, dz, dA, f4, f5, bi, bj, bk, dB, f6, f7, bl int32
	var f8, f9, dC, dD, ga, gb, gc, bm int32
	i = 0
	bn = l0 + 8
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo == i {
		goto o
	}
	z = bo
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == 0 {
		goto q
	}
	dP = m.G0
	r = dP - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l1
	v = Fn15082(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aA = Fn15178(m, z)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = 0
	if 1073741824 <= uint32(l5) {
		goto r
	}
	cl = 0
	if cl < aA {
		goto s
	}
	cm = cl
t:
	if cm == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if y != 0 {
		goto v
	}
w:
	Fn15026(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn15027(m, 8976803, 152, 8451953)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	cO = 0
	Fn15028(m, 53, 786691, cO, cO)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
x:
	Q = i
	R = i
d:
	S = 0
	T = i
	U = i
	V = Q
	W = R
e:
	b = S
	j = 0
	k = i
	l = i
	n = T
	o = U
	p = V
	q = W
b:
	Fn15079(m, k)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(r)+24))
	Fn14151(m, fU)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(r)+20))
	Fn14151(m, fW)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	Fn15908(m, l, 8976803, 281)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	Fn15908(m, n, 8976803, 282)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	Fn15908(m, o, 8976803, 283)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	Fn15083(m, v)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if b != 0 {
		goto y
	}
h:
	Fn14383(m, b)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	Fn14854(m, p)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	Fn14854(m, q)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	m.G0 = r + 32
	bm = j
i:
	return bm
o:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = Fn17140(m, bn, dE)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if bp == 0 {
		bm = i
		goto i
	}
	z = bp
	goto p
a:
	return 0
q:
	F = 0
	dG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	w = *(*int32)(unsafe.Add(a, uint32(dG)+40))
	if w != 0 {
		goto z
	}
	av = F
A:
	x = Fn15178(m, z)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if 1073741823 < uint32(l5) {
		H = F
		goto f
	}
	if av == 0 {
		H = F
		goto f
	}
	if x <= 0 {
		H = F
		goto f
	}
	B = av + 1
	if B < 0 {
		goto B
	}
	bP = 2
	if uint32(B) < 128 {
		aw = bP
		goto C
	}
	bQ = bP
	bR = B
D:
	bS = bQ + 1
	bT = int32(uint32(bR) >> 8)
	if bT != 0 {
		bQ = bS
		bR = bT
		goto D
	}
	aw = bS
C:
	if B^2147483647 <= aw {
		goto E
	}
	bU = B + aw
F:
	bV = bU
G:
	if x < 0 {
		goto H
	}
	bW = 2
	if uint32(x) < 128 {
		ax = bW
		goto I
	}
	bX = bW
	bY = x
J:
	bZ = bX + 1
	b0 = int32(uint32(bY) >> 8)
	if b0 != 0 {
		bX = bZ
		bY = b0
		goto J
	}
	ax = bZ
I:
	if x^2147483647 <= ax {
		goto K
	}
	b1 = x + ax
L:
	b2 = b1
M:
	if l5 < 0 {
		goto N
	}
	b3 = 2
	if uint32(l5) < 128 {
		ay = b3
		goto O
	}
	b4 = b3
	b5 = l5
P:
	b6 = b4 + 1
	b7 = int32(uint32(b5) >> 8)
	if b7 != 0 {
		b4 = b6
		b5 = b7
		goto P
	}
	ay = b6
O:
	if l5^2147483647 <= ay {
		goto Q
	}
	b8 = l5 + ay
R:
	b9 = b8
S:
	C = bV<<1 + b2 + b9
	if C < 0 {
		goto T
	}
	ca = 2
	if uint32(C) < 128 {
		az = ca
		goto U
	}
	cb = ca
	cc = C
V:
	cd = cb + 1
	ce = int32(uint32(cc) >> 8)
	if ce != 0 {
		cb = cd
		cc = ce
		goto V
	}
	az = cd
U:
	if C^2147483647 <= az {
		goto W
	}
	cf = C + az
X:
	cg = cf
Y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cg
	H = 1
f:
	if H != 0 {
		bm = 1
		goto i
	}
	Fn15026(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn15027(m, 8987969, 96, 8451363)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ch = 0
	Fn15028(m, 57, 158, ch, ch)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	return 0
z:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = aa - 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if dH&4 != 0 {
		goto Z
	}
	if aa == 0 {
		goto aa
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	am = *(*int32)(unsafe.Add(a, uint32(dJ+ab<<2)))
	bI = 0
	bJ = 16
	an = int32(uint32(am) >> (uint(bJ) % 32))
	if an != 0 {
		goto ab
	}
	bK = bI
ac:
	if an != 0 {
		goto ad
	}
	ao = am
ae:
	ap = int32(uint32(ao) >> 8)
	if ap != 0 {
		goto af
	}
	bL = 0
ag:
	if ap != 0 {
		goto ah
	}
	aq = ao
ai:
	ar = int32(uint32(aq) >> 4)
	if ar != 0 {
		goto aj
	}
	bM = 0
ak:
	if ar != 0 {
		goto al
	}
	as = aq
am:
	at = int32(uint32(as) >> 2)
	if at != 0 {
		goto an
	}
	bN = 0
ao:
	if at != 0 {
		goto ap
	}
	bO = as
aq:
	au = ab<<5 | base.B2i32(am != bI) | bK | bL | bM | bN + base.B2i32(1 < uint32(bO))
j:
	dK = base.I32_div_s(au+7, int32(8))
	av = dK
	goto A
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < bq {
		goto ar
	}
	bG = Z
as:
	if aa != 0 {
		goto at
	}
	bH = 0
au:
	au = bH
	goto j
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = dI
	G = ab
	br = Z
	bs = bq
	bt = Z
av:
	if G != 0 {
		goto aw
	}
	ad = -1
ax:
	bu = 0
	bv = 16
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = int32(uint32(ae) >> (uint(bv) % 32))
	if af != 0 {
		goto ay
	}
	bw = bu
az:
	bx = 0
	if af != 0 {
		goto aA
	}
	ag = ae
aB:
	ah = int32(uint32(ag) >> 8)
	if ah != 0 {
		goto aC
	}
	by = bx
aD:
	if ah != 0 {
		goto aE
	}
	ai = ag
aF:
	aj = int32(uint32(ai) >> 4)
	if aj != 0 {
		goto aG
	}
	bz = 0
aH:
	if aj != 0 {
		goto aI
	}
	ak = ai
aJ:
	al = int32(uint32(ak) >> 2)
	if al != 0 {
		goto aK
	}
	bA = 0
aL:
	if al != 0 {
		goto aM
	}
	bB = ak
aN:
	if G != 0 {
		goto aO
	}
	bC = bw | base.B2i32(ae != bx) | by | bz | bA + base.B2i32(1 < uint32(bB))
aP:
	bD = (ad^-1)&32 + br + bC
	bE = 1
	bF = bs - bE
	if bF != 0 {
		ac = ac + 4
		G = G - bE
		br = bD
		bs = bF
		bt = ad
		goto av
	}
	bG = bD
	goto as
aw:
	ad = bt
	goto ax
ay:
	bw = bv
	goto az
aA:
	ag = af
	goto aB
aC:
	by = 8
	goto aD
aE:
	ai = ah
	goto aF
aG:
	bz = 4
	goto aH
aI:
	ak = aj
	goto aJ
aK:
	bA = 2
	goto aL
aM:
	bB = al
	goto aN
aO:
	bC = bu
	goto aP
at:
	bH = bG
	goto au
aa:
	au = 0
	goto j
ab:
	bK = bJ
	goto ac
ad:
	ao = an
	goto ae
af:
	bL = 8
	goto ag
ah:
	aq = ap
	goto ai
aj:
	bM = 4
	goto ak
al:
	as = ar
	goto am
an:
	bN = 2
	goto ao
ap:
	bO = at
	goto aq
B:
	bV = -1
	goto G
E:
	bU = -1
	goto F
H:
	b2 = -1
	goto M
K:
	b1 = -1
	goto L
N:
	b9 = -1
	goto S
Q:
	b8 = -1
	goto R
T:
	cg = -1
	goto Y
W:
	cf = -1
	goto X
r:
	Fn15026(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn15027(m, 8976803, 141, 8451953)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ck = 0
	Fn15028(m, 53, 524550, ck, ck)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Q = i
	R = i
	goto d
s:
	cm = v
	goto t
u:
	Fn15026(m)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn15027(m, 8976803, 146, 8451953)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cn = 0
	Fn15028(m, 53, 786691, cn, cn)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto x
aQ:
	d = Fn14857(m, u)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	e = Fn14857(m, u)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if e != 0 {
		goto aR
	}
	cP = 0
aS:
	if cP == 0 {
		goto aT
	}
	c = Fn14379(m, aB)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if c == 0 {
		goto aU
	}
	Fn14384(m, c)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	K = Fn14386(m, c)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	cS = Fn14386(m, c)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cT = Fn14386(m, c)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cU = Fn14386(m, c)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	aX = Fn14386(m, c)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if aX == 0 {
		goto aV
	}
	f = Fn15811(m, 2, s, 8976803, 180)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	h = Fn15906(m, aA, 8976803, 181)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if f == 0 {
		S = c
		T = f
		U = h
		V = d
		W = e
		goto e
	}
	if h == 0 {
		S = c
		T = f
		U = h
		V = d
		W = e
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cW != 0 {
		goto aW
	}
aX:
	g = Fn15906(m, l5, 8976803, 188)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if g == 0 {
		goto aY
	}
	eq = Fn14748(m, K, ci, c)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 0 {
		goto aZ
	}
a0:
	Fn15026(m)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	Fn15027(m, 8976803, 194, 8451953)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	dq = 0
	Fn15028(m, 53, 786691, dq, dq)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	b = c
	j = 0
	k = i
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
v:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aE = aD - 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if dZ&4 != 0 {
		goto a1
	}
	if aD == 0 {
		goto a2
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	aP = *(*int32)(unsafe.Add(a, uint32(d1+aE<<2)))
	cG = 0
	cH = 16
	aQ = int32(uint32(aP) >> (uint(cH) % 32))
	if aQ != 0 {
		goto a3
	}
	cI = cG
a4:
	if aQ != 0 {
		goto a5
	}
	aR = aP
a6:
	aS = int32(uint32(aR) >> 8)
	if aS != 0 {
		goto a7
	}
	cJ = 0
a8:
	if aS != 0 {
		goto a9
	}
	aT = aR
ba:
	aU = int32(uint32(aT) >> 4)
	if aU != 0 {
		goto bb
	}
	cK = 0
bc:
	if aU != 0 {
		goto bd
	}
	aV = aT
be:
	aW = int32(uint32(aV) >> 2)
	if aW != 0 {
		goto bf
	}
	cL = 0
bg:
	if aW != 0 {
		goto bh
	}
	cM = aV
bi:
	J = aE<<5 | base.B2i32(aP != cG) | cI | cJ | cK | cL + base.B2i32(1 < uint32(cM))
k:
	s = base.I32_div_s(J+7, int32(8))
	cN = 14
	if uint32(cN) < uint32(J+cN) {
		goto aQ
	}
	goto w
a1:
	co = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < co {
		goto bj
	}
	cE = aC
bk:
	if aD != 0 {
		goto bl
	}
	cF = 0
bm:
	J = cF
	goto k
bj:
	d0 = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = d0
	I = aE
	cp = aC
	cq = co
	cr = aC
bn:
	if I != 0 {
		goto bo
	}
	aG = -1
bp:
	cs = 0
	ct = 16
	aH = *(*int32)(unsafe.Add(a, uint32(aF)))
	aI = int32(uint32(aH) >> (uint(ct) % 32))
	if aI != 0 {
		goto bq
	}
	cu = cs
br:
	cv = 0
	if aI != 0 {
		goto bs
	}
	aJ = aH
bt:
	aK = int32(uint32(aJ) >> 8)
	if aK != 0 {
		goto bu
	}
	cw = cv
bv:
	if aK != 0 {
		goto bw
	}
	aL = aJ
bx:
	aM = int32(uint32(aL) >> 4)
	if aM != 0 {
		goto by
	}
	cx = 0
bz:
	if aM != 0 {
		goto bA
	}
	aN = aL
bB:
	aO = int32(uint32(aN) >> 2)
	if aO != 0 {
		goto bC
	}
	cy = 0
bD:
	if aO != 0 {
		goto bE
	}
	cz = aN
bF:
	if I != 0 {
		goto bG
	}
	cA = cu | base.B2i32(aH != cv) | cw | cx | cy + base.B2i32(1 < uint32(cz))
bH:
	cB = (aG^-1)&32 + cp + cA
	cC = 1
	cD = cq - cC
	if cD != 0 {
		aF = aF + 4
		I = I - cC
		cp = cB
		cq = cD
		cr = aG
		goto bn
	}
	cE = cB
	goto bk
bo:
	aG = cr
	goto bp
bq:
	cu = ct
	goto br
bs:
	aJ = aI
	goto bt
bu:
	cw = 8
	goto bv
bw:
	aL = aK
	goto bx
by:
	cx = 4
	goto bz
bA:
	aN = aM
	goto bB
bC:
	cy = 2
	goto bD
bE:
	cz = aO
	goto bF
bG:
	cA = cs
	goto bH
bl:
	cF = cE
	goto bm
a2:
	J = 0
	goto k
a3:
	cI = cH
	goto a4
a5:
	aR = aQ
	goto a6
a7:
	cJ = 8
	goto a8
a9:
	aT = aS
	goto ba
bb:
	cK = 4
	goto bc
bd:
	aV = aU
	goto be
bf:
	cL = 2
	goto bg
bh:
	cM = aW
	goto bi
aR:
	cP = d
	goto aS
aT:
	Fn15026(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn15027(m, 8976803, 159, 8451953)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cQ = 0
	Fn15028(m, 53, 524304, cQ, cQ)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Q = d
	R = e
	goto d
aU:
	Fn15026(m)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn15027(m, 8976803, 164, 8451953)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cR = 0
	Fn15028(m, 53, 524291, cR, cR)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Q = d
	R = e
	goto d
aV:
	Fn15026(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn15027(m, 8976803, 176, 8451953)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cV = 0
	Fn15028(m, 53, 524291, cV, cV)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	S = c
	T = i
	U = i
	V = d
	W = e
	goto e
aW:
	base.MemoryFill(m, l1, int32(0), cW)
	goto aX
aY:
	cX = 0
	b = c
	j = cX
	k = i
	l = cX
	n = f
	o = h
	p = d
	q = e
	goto b
bI:
	fi = Fn15088(m, v, t)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi == 0 {
		goto c
	}
	fk = Fn15090(m, v, f, s)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk == 0 {
		goto c
	}
	fm = Fn15090(m, v, l4, l5)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm == 0 {
		goto c
	}
	fo = Fn15090(m, v, cZ, s)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo == 0 {
		goto c
	}
	fq = Fn15091(m, v, h, 0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq != 0 {
		goto bJ
	}
c:
	Fn15026(m)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn15027(m, 8976803, 237, 8451953)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	a8 = 0
	Fn15028(m, 53, 524294, a8, a8)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	b = c
	j = a8
	k = t
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
aZ:
	cY = l5 & 3
	aY = s << 1
	cZ = f + s
bK:
	c0 = 0
	es = Fn14879(m, u, d, K, c0, c0, c)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		goto g
	}
	eu = Fn14874(m, u, d, cS, cU, c)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		goto g
	}
	ew = Fn14879(m, u, e, 0, dR, K, c)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		goto g
	}
	ey = Fn14874(m, u, e, cT, aX, c)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != 0 {
		goto bL
	}
g:
	Fn15026(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	Fn15027(m, 8976803, 202, 8451953)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	c1 = 0
	Fn15028(m, 53, 524304, c1, c1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b = c
	j = 0
	k = i
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
bL:
	if s < 0 {
		goto bM
	}
	eD = Fn14419(m, cT, f, s, 0, 1)
	a = m.M
	c2 = eD
bN:
	if 0 <= c2 {
		goto bO
	}
bP:
	Fn15026(m)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn15027(m, 8976803, 208, 8451953)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	c4 = 0
	Fn15028(m, 53, 786691, c4, c4)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	b = c
	j = 0
	k = i
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
bQ:
	c5 = 0
	eI = Fn17159(m, g, l5, f, aY, c5, c5, z, aB, cj)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == 0 {
		goto bR
	}
	if l5 == 0 {
		goto l
	}
	D = 0
	if base.B2i32(uint32(l5) < 4) == D {
		goto bS
	}
	c8 = D
	c9 = D
bT:
	da = c8
	db = cY
	a2 = c9 + g
bU:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	dc = da | eR
	dd = 1
	de = db - dd
	if de != 0 {
		da = dc
		db = de
		a2 = a2 + dd
		goto bU
	}
	df = dc
bV:
	if df == 0 {
		goto l
	}
	dg = l5 & 3
	dh = 0
	if 4 <= uint32(l5) {
		goto bW
	}
	a4 = dh
bX:
	a5 = l4 + a4
	P = a4 + g
	do = dg
bY:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	e6 = e4 ^ e5
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(e6)
	a6 = 1
	dp = do - a6
	if dp != 0 {
		a5 = a5 + a6
		P = P + a6
		do = dp
		goto bY
	}
bZ:
	e7 = Fn15176(m, z)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	t = Fn15101(m, aB, e7, cj)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if t != 0 {
		goto bI
	}
	Fn15026(m)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	Fn15027(m, 8976803, 229, 8451953)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	a7 = 0
	Fn15028(m, 53, 786691, a7, a7)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	b = c
	j = 0
	k = a7
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
bM:
	c2 = -1
	goto bN
bO:
	if s < 0 {
		goto b0
	}
	eE = Fn14419(m, aX, cZ, s, 0, 1)
	a = m.M
	c3 = eE
b1:
	if 0 <= c3 {
		goto bQ
	}
	goto bP
b0:
	c3 = -1
	goto b1
bR:
	Fn15026(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	Fn15027(m, 8976803, 215, 8451953)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	c6 = 0
	Fn15028(m, 53, 524294, c6, c6)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b = c
	j = 0
	k = i
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
l:
	if aY != 0 {
		goto b2
	}
b3:
	fd = Fn14748(m, K, ci, c)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != 0 {
		goto bK
	}
	goto a0
bS:
	c7 = D
	aZ = D
b4:
	L = aZ + g
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	a0 = c7 | eN | eO | eP | eQ
	a1 = aZ + 4
	if l5&1073741820 != a1 {
		c7 = a0
		aZ = a1
		goto b4
	}
	if cY == 0 {
		df = a0
		goto bV
	}
	c8 = a0
	c9 = a1
	goto bT
bW:
	N = dh
b5:
	E = N + g
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	O = l4 + N
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	eU = eS ^ eT
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(eU)
	di = 1
	dj = E + di
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(O+di))))
	eX = eV ^ eW
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(eX)
	dk = 2
	dl = E + dk
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+dk))))
	e0 = eY ^ eZ
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(e0)
	dm = 3
	dn = E + dm
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(O+dm))))
	e3 = e1 ^ e2
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(e3)
	a3 = N + 4
	if l5&1073741820 != a3 {
		N = a3
		goto b5
	}
	if dg == 0 {
		goto bZ
	}
	a4 = a3
	goto bX
b2:
	base.MemoryFill(m, f, int32(0), aY)
	goto b3
bJ:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cS
	a9 = Fn14153(m, 4)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = a9
	ba = Fn14153(m, 4)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ba
	if ba != 0 {
		goto b6
	}
	dr = 0
b7:
	if dr == 0 {
		goto b8
	}
	fA = Fn14148(m, a9, h, aA)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA != 0 {
		goto b9
	}
ca:
	Fn15026(m)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Fn15027(m, 8976803, 252, 8451953)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	bc = 0
	Fn15028(m, 53, 786691, bc, bc)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	b = c
	j = bc
	k = t
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
b6:
	dr = a9
	goto b7
b8:
	Fn15026(m)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	Fn15027(m, 8976803, 247, 8451953)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	bb = 0
	Fn15028(m, 53, 524301, bb, bb)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	b = c
	j = bb
	k = t
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
cb:
	bd = 0
	ds = Fn14188(m, r+12, bd, 23594540)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if ds < 0 {
		goto cc
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(fL) < uint32(ds) {
		goto cd
	}
	dv = Fn14188(m, r+12, r+28, 23594540)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if dv < 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dv
	b = c
	j = 1
	k = t
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
b9:
	fC = Fn14148(m, ba, g, l5)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC != 0 {
		goto cb
	}
	goto ca
cc:
	Fn15026(m)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	Fn15027(m, 8976803, 259, 8451953)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	dt = 0
	Fn15028(m, 53, 786691, dt, dt)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	b = c
	j = bd
	k = t
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
cd:
	Fn15026(m)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	Fn15027(m, 8976803, 264, 8451953)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	du = 0
	Fn15028(m, 53, 107, du, du)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	b = c
	j = bd
	k = t
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
ce:
	Fn15026(m)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	Fn15027(m, 8976803, 270, 8451953)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	be = 0
	Fn15028(m, 53, 786691, be, be)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	b = c
	j = be
	k = t
	l = g
	n = f
	o = h
	p = d
	q = e
	goto b
y:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dw != 0 {
		goto cf
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dx = f2 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dx
	bf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(f3+dx<<2)))
	if uint32(bf) <= uint32(X) {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = bf - X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy - Y
	bg = 1
	bh = (dy - bg) & 15
	if Y&bg == 0 {
		bi = Y
		bj = bh
		goto n
	}
	dz = 1
	dA = Y - dz
	if bh != 0 {
		bi = dA
		bj = bh - dz
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f5
	bi = dA
	bj = 15
n:
	if bf == X+bg {
		goto m
	}
	bk = bj
	dB = bi
cg:
	if bk == 0 {
		goto ch
	}
	bl = bk - 1
ci:
	if bl != 0 {
		goto cj
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f9
	dC = 15
ck:
	dD = dB - 2
	if dD != 0 {
		bk = dC
		dB = dD
		goto cg
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	goto h
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dw - 1
	goto h
ch:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f7
	bl = 15
	goto ci
cj:
	dC = bl - 1
	goto ck
}
func Fn17494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, ao, ap, D, E, aq, k, q, ar, as, at, au, h, F, G, av int32
	var aw, ax, ay, H, v, az, l, i, aA, aB, aC, aD, I, J, aE, aF int32
	var aG, aH, K, w, aI, aJ, aK, aL, L, N, O, P, Q, aM, aN, aO int32
	var aP, R, r, aQ, S, n, T, aR, aS, aT, aU, U, V, e, x, aV int32
	var aW, aX, aY, W, X, Y, Z, aa, aZ, a0, a1, a2, ab, y, j, b int32
	var c, a3, a4, a5, a6, ac, ad, z, a7, a8, a9, ba, s, A, B, bb int32
	var bc, bd, be, ae, t, af, o, ag, ah, bf, ai, bg, bh, aj, bi, bj int32
	var bk, C, u, bl, bm, bn, bo, bp, bq, br, p, bs, bt, bu, bv, ak int32
	var bw, bx, al, by, bz, f, bA, bB, am, g, bC int32
	var bD, bE, bF, an, bG, bH, bI, bJ, bK int64
	d = 0
	ao = m.G0
	m.G0 = ao - 32
	ap = m.G0
	if ap < d {
		goto h
	}
	if uint32(l5) < 16 {
		g = d
		goto b
	}
	if uint32(l3) < uint32(l5) {
		g = d
		goto b
	}
	if l1 != 0 {
		goto i
	}
	am = l5
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	g = 1
b:
	bC = m.G0
	m.G0 = bC + 32
	return g
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if D&16 != 0 {
		g = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D&2 != 0 {
		goto k
	}
	switch E {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		g = d
		goto b
	}
c:
	if f == 0 {
		g = d
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	bB = bA | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(bB)
	am = f
	goto j
k:
	switch E {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
	default:
		g = d
		goto b
	}
	aQ = m.G0
	S = 16
	n = aQ - S
	m.G0 = n
	if l5 == S {
		goto q
	}
	V = l5 & 15
	if V != 0 {
		goto r
	}
	e = 16
s:
	x = l5 - e
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, x)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		y = 0
		goto f
	}
	W = 16 - e
	if W != 0 {
		goto t
	}
u:
	X = 0
	Y = base.B2i32(e == X)
	if Y == X {
		goto v
	}
w:
	Z = l1 + x
	aa = Z - 16
	if Y == 0 {
		goto x
	}
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aa, n, 16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto z
	}
	ab = 0
A:
	y = ab
f:
	m.G0 = n + 16
	f = y
	goto c
p:
	az = m.G0
	l = az - 16
	m.G0 = l
	i = l5 & 15
	if i == 0 {
		goto B
	}
	if l5 == 16 {
		goto C
	}
	w = l5 & -16
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, w)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		r = 0
		goto e
	}
	L = 16 - i
	if L != 0 {
		goto D
	}
E:
	N = 0
	O = base.B2i32(i == N)
	if O == N {
		goto F
	}
G:
	P = l1 + w
	Q = P - 16
	if O == 0 {
		goto H
	}
I:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, Q, l, 16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto J
	}
	R = 0
K:
	r = R
e:
	m.G0 = l + 16
	f = r
	goto c
o:
	aq = m.G0
	k = aq - 16
	m.G0 = k
	q = l5 & -16
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto L
	}
	h = l5 & 15
	if h == 0 {
		v = q
		goto g
	}
	F = 16 - h
	if F != 0 {
		goto M
	}
N:
	if h != 0 {
		goto O
	}
P:
	G = 16
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+q+h-G, k, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto Q
	}
	H = 0
R:
	v = H
g:
	m.G0 = k + 16
	f = v
	goto c
a:
	return 0
L:
	v = 0
	goto g
M:
	base.MemoryFill(m, h+k, int32(0), F)
	goto N
O:
	base.MemoryCopy(m, k, l4+q, h)
	goto P
Q:
	H = l5
	goto R
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto S
	}
	I = 0
T:
	r = I
	goto e
S:
	I = l5
	goto T
C:
	J = 16
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, J)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto U
	}
	K = 0
V:
	r = K
	goto e
U:
	K = J
	goto V
D:
	base.MemoryFill(m, i+l, int32(0), L)
	goto E
F:
	base.MemoryCopy(m, l, l4+w, i)
	goto G
H:
	base.MemoryCopy(m, P, Q, i)
	goto I
J:
	R = l5
	goto K
q:
	T = 16
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, T)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto W
	}
	U = 0
X:
	y = U
	goto f
W:
	U = T
	goto X
r:
	e = V
	goto s
t:
	base.MemoryFill(m, e+n, int32(0), W)
	goto u
v:
	base.MemoryCopy(m, n, l4+x, e)
	goto w
x:
	base.MemoryCopy(m, Z, aa, e)
	goto y
z:
	ab = l5
	goto A
n:
	by = Fn17495(m, l0, l4, l1, l5)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = by
	goto c
m:
	if l5&15 == 0 {
		goto Y
	}
	bw = Fn17495(m, l0, l4, l1, l5)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	al = bw
Z:
	f = al
	goto c
l:
	j = m.G0
	b = j + -64
	m.G0 = b
	c = l5 & 15
	if c == 0 {
		goto aa
	}
	ad = c | 16
	if ad != l5 {
		goto ab
	}
	s = l1
	A = l4
ac:
	B = A + c
	bD = *(*int64)(unsafe.Add(a, uint32(B)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(B)))
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, B, 16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto ad
	}
	if c != 0 {
		goto ae
	}
af:
	ae = 16 - c
	if ae != 0 {
		goto ag
	}
ah:
	t = l0 + 32
	af = 0
	if c != 1 {
		goto ai
	}
	u = af
aj:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j+-32+u))))
	bn = bl ^ bm
	*(*uint8)(unsafe.Add(a, uint32(s+16+u))) = uint8(bn)
ak:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(t))) = bI
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, s, j+-32, 16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto al
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = bK
	p = l5
d:
	m.G0 = b - -64
	f = p
	goto c
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto am
	}
	ac = 0
an:
	p = ac
	goto d
am:
	ac = l5
	goto an
ab:
	z = l5 - ad
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, z)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		s = l1 + z
		A = l4 + z
		goto ac
	}
	p = 0
	goto d
ad:
	p = 0
	goto d
ae:
	base.MemoryCopy(m, j+-32, A, c)
	goto af
ag:
	base.MemoryCopy(m, j+-32+c, b+c, ae)
	goto ah
ai:
	o = af
ao:
	ag = s + o
	ah = b + o
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = j + -32 + o
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bh = bf ^ bg
	*(*uint8)(unsafe.Add(a, uint32(ag+16))) = uint8(bh)
	aj = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah+aj))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aj))))
	bk = bi ^ bj
	*(*uint8)(unsafe.Add(a, uint32(ag+17))) = uint8(bk)
	C = o + 2
	if l5&14 != C {
		o = C
		goto ao
	}
	if l5&1 == 0 {
		goto ak
	}
	u = C
	goto aj
al:
	p = 0
	goto d
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto ap
	}
	ak = 0
aq:
	al = ak
	goto Z
ap:
	ak = l5
	goto aq
}
func Fn17786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, ai, ax, aj, am, ak, an, ao, ay, Z, ap, al int32
	var i, aa, ab, ac, ad, ae, af, ag, j, k, J, L, K, N, O, P int64
	var Q, l, n, ah, az, aA, aB, aC, o, b, c, d, e, f, g, h int64
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, R, S, T, U, V, W, X, G, H, I, aq, ar, as, at, au int64
	var av, aw int64
	Y = l1 + 80
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	ax = 128
	*(*uint8)(unsafe.Add(a, uint32(Y+ai))) = uint8(ax)
	aj = ai + 1
	if uint32(aj) < 113 {
		goto c
	}
	am = 127 - ai
	if am != 0 {
		goto d
	}
e:
	Fn17787(m, l1, Y, 1)
	a = m.M
	ak = 0
f:
	an = 0
	ao = 112 - ak
	if ao != 0 {
		goto g
	}
h:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	aa = 56
	ab = 65280
	ac = 40
	ad = 16711680
	ae = 24
	af = 4278190080
	ag = 8
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = i<<(uint(aa)%64) | i&ab<<(uint(ac)%64) | (i&ad<<(uint(ae)%64) | i&af<<(uint(ag)%64)) | (int64(uint64(i)>>(uint(ag)%64))&af | int64(uint64(i)>>(uint(ae)%64))&ad | (int64(uint64(i)>>(uint(ac)%64))&ab | int64(uint64(i)>>(uint(aa)%64))))
	j = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = j<<(uint(aa)%64) | j&ab<<(uint(ac)%64) | (j&ad<<(uint(ae)%64) | j&af<<(uint(ag)%64)) | (int64(uint64(j)>>(uint(ag)%64))&af | int64(uint64(j)>>(uint(ae)%64))&ad | (int64(uint64(j)>>(uint(ac)%64))&ab | int64(uint64(j)>>(uint(aa)%64))))
	Fn17787(m, l1, Y, 1)
	a = m.M
	if l0 == 0 {
		al = an
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	switch ay - 24 {
	case 0:
		goto i
	default:
		al = an
	case 4:
		goto j
	case 8:
		goto k
	case 24:
		goto l
	case 40:
		goto m
	}
b:
	return al
c:
	ak = aj
	goto f
d:
	base.MemoryFill(m, Y+aj, int32(0), am)
	goto e
g:
	base.MemoryFill(m, Y+ak, int32(0), ao)
	goto h
a:
	al = 1
	goto b
m:
	Z = 0
n:
	I = *(*int64)(unsafe.Add(a, uint32(l1+Z)))
	aq = 56
	ar = 65280
	as = 40
	at = 16711680
	au = 24
	av = 4278190080
	aw = 8
	*(*int64)(unsafe.Add(a, uint32(l0+Z))) = I<<(uint(aq)%64) | I&ar<<(uint(as)%64) | (I&at<<(uint(au)%64) | I&av<<(uint(aw)%64)) | (int64(uint64(I)>>(uint(aw)%64))&av | int64(uint64(I)>>(uint(au)%64))&at | (int64(uint64(I)>>(uint(as)%64))&ar | int64(uint64(I)>>(uint(aq)%64))))
	ap = Z + 8
	if ap != 64 {
		Z = ap
		goto n
	}
	goto a
i:
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	R = 56
	S = 65280
	T = 40
	U = 16711680
	V = 24
	W = 4278190080
	X = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = F<<(uint(R)%64) | F&S<<(uint(T)%64) | (F&U<<(uint(V)%64) | F&W<<(uint(X)%64)) | (int64(uint64(F)>>(uint(X)%64))&W | int64(uint64(F)>>(uint(V)%64))&U | (int64(uint64(F)>>(uint(T)%64))&S | int64(uint64(F)>>(uint(R)%64))))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G<<(uint(R)%64) | G&S<<(uint(T)%64) | (G&U<<(uint(V)%64) | G&W<<(uint(X)%64)) | (int64(uint64(G)>>(uint(X)%64))&W | int64(uint64(G)>>(uint(V)%64))&U | (int64(uint64(G)>>(uint(T)%64))&S | int64(uint64(G)>>(uint(R)%64))))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H<<(uint(R)%64) | H&S<<(uint(T)%64) | (H&U<<(uint(V)%64) | H&W<<(uint(X)%64)) | (int64(uint64(H)>>(uint(X)%64))&W | int64(uint64(H)>>(uint(V)%64))&U | (int64(uint64(H)>>(uint(T)%64))&S | int64(uint64(H)>>(uint(R)%64))))
	goto a
k:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = u<<(uint(v)%64) | u&w<<(uint(x)%64) | (u&y<<(uint(z)%64) | u&A<<(uint(B)%64)) | (int64(uint64(u)>>(uint(B)%64))&A | int64(uint64(u)>>(uint(z)%64))&y | (int64(uint64(u)>>(uint(x)%64))&w | int64(uint64(u)>>(uint(v)%64))))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C<<(uint(v)%64) | C&w<<(uint(x)%64) | (C&y<<(uint(z)%64) | C&A<<(uint(B)%64)) | (int64(uint64(C)>>(uint(B)%64))&A | int64(uint64(C)>>(uint(z)%64))&y | (int64(uint64(C)>>(uint(x)%64))&w | int64(uint64(C)>>(uint(v)%64))))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D<<(uint(v)%64) | D&w<<(uint(x)%64) | (D&y<<(uint(z)%64) | D&A<<(uint(B)%64)) | (int64(uint64(D)>>(uint(B)%64))&A | int64(uint64(D)>>(uint(z)%64))&y | (int64(uint64(D)>>(uint(x)%64))&w | int64(uint64(D)>>(uint(v)%64))))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E<<(uint(v)%64) | E&w<<(uint(x)%64) | (E&y<<(uint(z)%64) | E&A<<(uint(B)%64)) | (int64(uint64(E)>>(uint(B)%64))&A | int64(uint64(E)>>(uint(z)%64))&y | (int64(uint64(E)>>(uint(x)%64))&w | int64(uint64(E)>>(uint(v)%64))))
	goto a
l:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = o<<(uint(b)%64) | o&c<<(uint(d)%64) | (o&e<<(uint(f)%64) | o&g<<(uint(h)%64)) | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))&e | (int64(uint64(o)>>(uint(d)%64))&c | int64(uint64(o)>>(uint(b)%64))))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p<<(uint(b)%64) | p&c<<(uint(d)%64) | (p&e<<(uint(f)%64) | p&g<<(uint(h)%64)) | (int64(uint64(p)>>(uint(h)%64))&g | int64(uint64(p)>>(uint(f)%64))&e | (int64(uint64(p)>>(uint(d)%64))&c | int64(uint64(p)>>(uint(b)%64))))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q<<(uint(b)%64) | q&c<<(uint(d)%64) | (q&e<<(uint(f)%64) | q&g<<(uint(h)%64)) | (int64(uint64(q)>>(uint(h)%64))&g | int64(uint64(q)>>(uint(f)%64))&e | (int64(uint64(q)>>(uint(d)%64))&c | int64(uint64(q)>>(uint(b)%64))))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r<<(uint(b)%64) | r&c<<(uint(d)%64) | (r&e<<(uint(f)%64) | r&g<<(uint(h)%64)) | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64))&e | (int64(uint64(r)>>(uint(d)%64))&c | int64(uint64(r)>>(uint(b)%64))))
	s = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s<<(uint(b)%64) | s&c<<(uint(d)%64) | (s&e<<(uint(f)%64) | s&g<<(uint(h)%64)) | (int64(uint64(s)>>(uint(h)%64))&g | int64(uint64(s)>>(uint(f)%64))&e | (int64(uint64(s)>>(uint(d)%64))&c | int64(uint64(s)>>(uint(b)%64))))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = t<<(uint(b)%64) | t&c<<(uint(d)%64) | (t&e<<(uint(f)%64) | t&g<<(uint(h)%64)) | (int64(uint64(t)>>(uint(h)%64))&g | int64(uint64(t)>>(uint(f)%64))&e | (int64(uint64(t)>>(uint(d)%64))&c | int64(uint64(t)>>(uint(b)%64))))
	goto a
j:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	J = 56
	L = 65280
	K = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = k<<(uint(J)%64) | k&L<<(uint(K)%64) | (k&N<<(uint(O)%64) | k&P<<(uint(Q)%64)) | (int64(uint64(k)>>(uint(Q)%64))&P | int64(uint64(k)>>(uint(O)%64))&N | (int64(uint64(k)>>(uint(K)%64))&L | int64(uint64(k)>>(uint(J)%64))))
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l<<(uint(J)%64) | l&L<<(uint(K)%64) | (l&N<<(uint(O)%64) | l&P<<(uint(Q)%64)) | (int64(uint64(l)>>(uint(Q)%64))&P | int64(uint64(l)>>(uint(O)%64))&N | (int64(uint64(l)>>(uint(K)%64))&L | int64(uint64(l)>>(uint(J)%64))))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n<<(uint(J)%64) | n&L<<(uint(K)%64) | (n&N<<(uint(O)%64) | n&P<<(uint(Q)%64)) | (int64(uint64(n)>>(uint(Q)%64))&P | int64(uint64(n)>>(uint(O)%64))&N | (int64(uint64(n)>>(uint(K)%64))&L | int64(uint64(n)>>(uint(J)%64))))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	az = int64(uint64(ah) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(az)
	aA = int64(uint64(ah) >> (uint(K) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aA)
	aB = int64(uint64(ah) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aB)
	aC = int64(uint64(ah) >> (uint(J) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aC)
	goto a
}
func Fn17997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var dd, b, de, P, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, y, d, z, c, aZ, a0, r, e, Q, R, S, T, s, g int32
	var t, A, U, h, a1, a2, dt, du, V, B, W, X, Y, Z, aa, dv int32
	var a3, a4, dw, a5, dx, a6, dy, a7, a8, C, ab, ac, a9, ba, dz, ad int32
	var ae, bb, bc, bd, dA, be, bf, af, bg, bh, bi, bj, ag, bk, bl, dB int32
	var bm, ah, bn, bo, dC, bp, ai, bq, br, bs, dD, bt, bu, aj, ak, al int32
	var u, i, v, D, am, j, bv, bw, dE, dF, an, E, ao, ap, aq, bx int32
	var by, ar, as, dG, bz, bA, dH, bB, dI, bC, dJ, bD, bE, bF, n, at int32
	var bG, au, bH, bI, bJ, bK, bL, bM, bN, bO, av, bP, bQ, dK, dL, bR int32
	var bS, aw, bT, bU, bV, bW, ax, bX, bY, dM, ay, az, aA, aB, o, aC int32
	var bZ, b0, dN, b1, b2, b3, b4, b5, b6, b7, b8, b9, aD, ca, cb, dO int32
	var cc, dP, dQ, cd, ce, aE, cf, cg, ch, ci, aF, cj, ck, dR, w, cl int32
	var cm, x, aG, aH, cn, dS, F, co, cp, cq, cr, cs, ct, cu, aI, cv int32
	var cw, dT, cx, aJ, cy, cz, dU, aK, cA, G, cB, dV, cC, cD, aL, cE int32
	var cF, dW, H, aM, dX, cG, dY, cH, aN, cI, cJ, dZ, cK, cL, d0, d1 int32
	var cM, aO, cN, cO, d2, cP, aP, cQ, cR, cS, cT, I, cU, d3, cV, aQ int32
	var aR, f, d4, aS, cW, d5, d6, cX, d7, d8, cY, d9, ea, eb, ec, cZ int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, p int32
	var J, K, c0, c1, es, c2, et, c3, eu, ev, aT, aU, aV, c4, ew, ex int32
	var c5, c6, q, L, N, O, c7, ey, ez, c8, eA, c9, eB, eC, eD, da int32
	var aW, eE int32
	var db, eF, k, aX, dc, eG, l, aY, eH, eI, eJ, eK int64
	dd = m.G0
	b = dd - 1168
	m.G0 = b
	de = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l5)))
	df = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	dh = Fn15089(m, l4, dg)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		goto c
	}
	dj = Fn15090(m, l4, de, 32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		goto c
	}
	dl = Fn15090(m, l4, l1, df)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		goto c
	}
	dn = Fn15093(m, l4, b+16, 32)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		goto i
	}
c:
	Fn15026(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn15027(m, 8981648, 1549, 8631631)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	Fn15028(m, 15, 786691, 8662139, b)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aW = 0
d:
	Fn15911(m, b+16, 128)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	m.G0 = b + 1168
	return aW
i:
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	d = *(*int32)(unsafe.Add(a, uint32(y)+48))
	z = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if 0 < z {
		goto j
	}
k:
	bs = b + 112
	dD = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bt = -1
	bu = bt << (uint(d) % 32)
	aj = int32(int64(bu) ^ int64(bt))
	ak = 0
	al = ak
	u = ak
	i = d
	v = aj
	D = l1 + dD
	dc = 0
	am = ak
l:
	if al == 0 {
		goto m
	}
	j = al
	bv = D
	l = dc
n:
	bw = b + 656 + u
	if i != d {
		goto e
	}
	if j < d {
		goto e
	}
	dE = v & base.I32_wrap_i64(l)
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(dE)
	an = j - d
	E = u + 2
	ao = d
	ap = v
	aY = int64(uint64(l) >> (uint(base.I64_extend_i32_u(d)) % 64))
	aq = am
f:
	if E < 512 {
		al = an
		u = E
		i = ao
		v = ap
		D = bv
		dc = aY
		am = aq
		goto l
	}
	bx = d - 1
	by = int32(int64(bu) ^ int64(int32(-1)))
	ar = 0
o:
	as = b + 656 + ar
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	bz = 3329
	bA = dG * bz
	dH = int32(uint32(bA&by)>>(uint(bx)%32)) + int32(uint32(bA)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(dH)
	bB = as + 2
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	bC = dI * bz
	dJ = int32(uint32(bC&by)>>(uint(bx)%32)) + int32(uint32(bC)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(dJ)
	bD = ar + 4
	if bD != 512 {
		ar = bD
		goto o
	}
	bE = b + 144
	bF = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	n = 0
	at = 23649824
p:
	bG = bE + n
	au = 2
	bH = l3 + n
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+au))))
	bJ = bF + n
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+au))))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	bN = bI*bK + bL*bM
	bO = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bN)*5039)>>24))*62207 + bN
	av = base.I32_extend16_s(bO - 3329)
	bP = 0
	if bP < av {
		goto q
	}
	bQ = bP
r:
	dK = int32(uint32(av)>>15)&bO | bQ
	*(*uint16)(unsafe.Add(a, uint32(bG+au))) = uint16(dK)
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	bR = bI * bL
	bS = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bR)*5039)>>24))*62207 + bR
	aw = base.I32_extend16_s(bS - 3329)
	bT = 0
	if bT < aw {
		goto s
	}
	bU = bT
t:
	bV = dL*((int32(uint32(aw)>>15)&bS|bU)&65535) + bK*bM
	bW = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bV)*5039)>>24))*62207 + bV
	ax = base.I32_extend16_s(bW - 3329)
	bX = 0
	if bX < ax {
		goto u
	}
	bY = bX
v:
	dM = int32(uint32(ax)>>15)&bW | bY
	*(*uint16)(unsafe.Add(a, uint32(bG))) = uint16(dM)
	if uint32(n) < 508 {
		n = n + 4
		at = at + 2
		goto p
	}
	if 2 <= z {
		goto w
	}
x:
	w = b + 144
	cl = 23650080
	cm = 2
y:
	x = cm << 1
	aG = cl
	aH = 0
z:
	cn = aG + 2
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+2)))
	F = aH
A:
	co = F + (w + x)
	cp = w + F
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	cs = 3329
	ct = (cq - cr + cs) * dS
	cu = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ct)*5039)>>24))*62207 + ct
	aI = base.I32_extend16_s(cu - cs)
	cv = 0
	if cv < aI {
		goto B
	}
	cw = cv
C:
	dT = int32(uint32(aI)>>15)&cu | cw
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(dT)
	cx = cq + cr
	aJ = base.I32_extend16_s(cx - 3329)
	cy = 0
	if cy < aJ {
		goto D
	}
	cz = cy
E:
	dU = int32(uint32(aJ)>>15)&cx | cz
	*(*uint16)(unsafe.Add(a, uint32(cp))) = uint16(dU)
	aK = F + 2
	if uint32(w+aK) < uint32(w+(aH+x)) {
		F = aK
		goto A
	}
	cA = aK + x
	if cA-2 < 510 {
		aG = cn
		aH = cA
		goto z
	}
	if x < 256 {
		cl = cn
		cm = x
		goto y
	}
	G = 0
F:
	cB = w + G
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	cC = dV * 3303
	cD = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cC)*5039)>>24))*62207 + cC
	aL = base.I32_extend16_s(cD - 3329)
	cE = 0
	if cE < aL {
		goto G
	}
	cF = cE
H:
	dW = int32(uint32(aL)>>15)&cD | cF
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(dW)
	if uint32(G) < 510 {
		G = G + 2
		goto F
	}
	H = 0
I:
	aM = b + 656 + H
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	cG = b + 144 + H
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	cH = dX - dY
	aN = base.I32_extend16_s(cH)
	cI = 0
	if cI < aN {
		goto J
	}
	cJ = cI
K:
	dZ = int32(uint32(aN)>>15)&(cH+3329) | cJ
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(dZ)
	cK = 2
	cL = aM + cK
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(cG+cK))))
	cM = d0 - d1
	aO = base.I32_extend16_s(cM)
	cN = 0
	if cN < aO {
		goto L
	}
	cO = cN
M:
	d2 = int32(uint32(aO)>>15)&(cM+3329) | cO
	*(*uint16)(unsafe.Add(a, uint32(cL))) = uint16(d2)
	cP = H + 4
	if cP != 512 {
		H = cP
		goto I
	}
	aP = 0
N:
	cQ = b + 656 + aP
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	cS = int32(uint32(cR*10078) >> 24)
	cT = 1
	I = cS*-3329 + cR<<(uint(cT)%32)
	cU = 31
	d3 = (int32(uint32(1664-I|I)>>(uint(cU)%32)) + cS + int32(uint32(4993-I|I)>>(uint(cU)%32))) & cT
	*(*uint16)(unsafe.Add(a, uint32(cQ))) = uint16(d3)
	cV = aP + 2
	if cV != 512 {
		aP = cV
		goto N
	}
	aQ = b + 112
	aR = -512
O:
	f = b + 656 + aR
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+514))))
	aS = 1
	cW = 2
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+512))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+516))))
	cX = 4
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+518))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+520))))
	cY = 16
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+522))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(f+524))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(f+526))))
	ec = d4<<(uint(aS)%32)&cW | d5&aS | d6<<(uint(cW)%32)&cX | d7<<3&8 | d8<<(uint(cX)%32)&cY | d9<<5&32 | ea<<6&64 | eb<<7
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ec)
	cZ = aR + cY
	if cZ != 0 {
		aQ = aQ + aS
		aR = cZ
		goto O
	}
	Fn15911(m, b+656, 512)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn15911(m, b+144, 512)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	eg = Fn15089(m, l4, ef)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto b
	}
	ei = Fn15090(m, l4, bs, 32)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	el = Fn15090(m, l4, ek, 32)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		goto b
	}
	en = Fn15092(m, l4, b+48, b+656)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if ep != 64 {
		goto b
	}
	eq = Fn17994(m, l2, bs, b+80, l3, l4, l5)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 0 {
		goto P
	}
b:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eK
	aW = 1
	goto d
a:
	return 0
j:
	c = *(*int32)(unsafe.Add(a, uint32(y)+44))
	aZ = c - 1
	a0 = -1
	r = int32(int64(a0<<(uint(c)%32)) ^ int64(a0))
	e = l3
	Q = z
	R = l1
Q:
	S = 0
	T = S
	s = S
	g = c
	t = r
	db = 0
	A = R
	U = S
R:
	if T == 0 {
		goto S
	}
	h = T
	k = db
	a1 = A
T:
	a2 = s + e
	if g != c {
		goto g
	}
	if h < c {
		goto g
	}
	dt = t & base.I32_wrap_i64(k)
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(dt)
	V = h - c
	B = s + 2
	W = c
	X = t
	aX = int64(uint64(k) >> (uint(base.I64_extend_i32_u(c)) % 64))
	Y = U
h:
	if B < 512 {
		T = V
		s = B
		g = W
		t = X
		db = aX
		A = a1
		U = Y
		goto R
	}
	Z = 0
U:
	aa = Z + e
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	a3 = 3329
	a4 = dv * a3
	dw = int32(uint32(a4&r)>>(uint(aZ)%32)) + int32(uint32(a4)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(dw)
	a5 = aa + 2
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	a6 = dx * a3
	dy = int32(uint32(a6&r)>>(uint(aZ)%32)) + int32(uint32(a6)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(dy)
	a7 = Z + 4
	if a7 != 512 {
		Z = a7
		goto U
	}
	a8 = 23649568
	C = 128
V:
	ab = 0
	ac = a8
W:
	a9 = ac + 2
	ba = ab + C<<1
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	ad = ba
	ae = ab
X:
	bb = ad + e
	bc = ae + e
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	be = dA * dz
	bf = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(be)*5039)>>24))*62207 + be
	af = base.I32_extend16_s(bf - 3329)
	bg = 0
	if bg < af {
		goto Y
	}
	bh = bg
Z:
	bi = af>>15&bf | bh
	bj = bd - bi
	ag = base.I32_extend16_s(bj)
	bk = 0
	if bk < ag {
		goto aa
	}
	bl = bk
ab:
	dB = int32(uint32(ag)>>15)&(bj+3329) | bl
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(dB)
	bm = bd + bi
	ah = base.I32_extend16_s(bm - 3329)
	bn = 0
	if bn < ah {
		goto ac
	}
	bo = bn
ad:
	dC = int32(uint32(ah)>>15)&bm | bo
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(dC)
	bp = 2
	ai = ad + bp
	bq = ae + bp
	if uint32(e+bq) < uint32(e+ba) {
		ad = ai
		ae = bq
		goto X
	}
	if ai-2 < 510 {
		ab = ai
		ac = a9
		goto W
	}
	if 3 < uint32(C) {
		a8 = a9
		C = int32(uint32(C) >> 1)
		goto V
	}
	br = 1
	if br < Q {
		e = e + 512
		Q = Q - br
		R = R + c<<5
		goto Q
	}
	goto k
S:
	eF = *(*int64)(unsafe.Add(a, uint32(A)))
	h = 64
	k = eF
	a1 = A + 8
	goto T
g:
	if !(g <= h) {
		V = 0
		B = s
		W = g - h
		X = int32(uint32(r&65535) >> (uint(h) % 32))
		aX = k
		Y = t & base.I32_wrap_i64(k)
		goto h
	}
	du = int32(int64(U) | int64(base.I32_wrap_i64(k)&t<<(uint(c-g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(du)
	V = h - g
	B = s + 2
	W = c
	X = r
	aX = int64(uint64(k) >> (uint(base.I64_extend_i32_u(g)) % 64))
	Y = 0
	goto h
Y:
	bh = af
	goto Z
aa:
	bl = ag
	goto ab
ac:
	bo = ah
	goto ad
m:
	eG = *(*int64)(unsafe.Add(a, uint32(D)))
	j = 64
	bv = D + 8
	l = eG
	goto n
e:
	if !(i <= j) {
		an = 0
		E = u
		ao = i - j
		ap = int32(uint32(aj&65535) >> (uint(j) % 32))
		aY = l
		aq = v & base.I32_wrap_i64(l)
		goto f
	}
	dF = int32(int64(am) | int64(base.I32_wrap_i64(l)&v<<(uint(d-i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(dF)
	an = j - i
	E = u + 2
	ao = d
	ap = aj
	aY = int64(uint64(l) >> (uint(base.I64_extend_i32_u(i)) % 64))
	aq = 0
	goto f
q:
	bQ = av
	goto r
s:
	bU = aw
	goto t
u:
	bY = ax
	goto v
w:
	ay = bF
	az = l3
	aA = z
ae:
	aB = 512
	o = aB
	aC = 23649824
af:
	bZ = bE + o
	b0 = bZ - 510
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	b1 = az + o
	b2 = 2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+b2))))
	b4 = ay + o
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+b2))))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	b8 = dN + (b3*b5 + b6*b7)
	b9 = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b8)*5039)>>24))*62207 + b8
	aD = base.I32_extend16_s(b9 - 3329)
	ca = 0
	if ca < aD {
		goto ag
	}
	cb = ca
ah:
	dO = int32(uint32(aD)>>15)&b9 | cb
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(dO)
	cc = bZ - 512
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	cd = b3 * b6
	ce = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cd)*5039)>>24))*62207 + cd
	aE = base.I32_extend16_s(ce - 3329)
	cf = 0
	if cf < aE {
		goto ai
	}
	cg = cf
aj:
	ch = dP + b7*b5 + dQ*((int32(uint32(aE)>>15)&ce|cg)&65535)
	ci = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ch)*5039)>>24))*62207 + ch
	aF = base.I32_extend16_s(ci - 3329)
	cj = 0
	if cj < aF {
		goto ak
	}
	ck = cj
al:
	dR = int32(uint32(aF)>>15)&ci | ck
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(dR)
	if uint32(o-512) < 508 {
		o = o + 4
		aC = aC + 2
		goto af
	}
	if 2 < aA {
		ay = ay + aB
		az = az + aB
		aA = aA - 1
		goto ae
	}
	goto x
ag:
	cb = aD
	goto ah
ai:
	cg = aE
	goto aj
ak:
	ck = aF
	goto al
B:
	cw = aI
	goto C
D:
	cz = aJ
	goto E
G:
	cF = aL
	goto H
J:
	cJ = aN
	goto K
L:
	cO = aO
	goto M
P:
	p = 0
	J = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if J == p {
		goto am
	}
	if J != 1 {
		goto an
	}
	aV = p
	c4 = p
ao:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aV))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aV))))
	c5 = c4 | (ew ^ ex)
ap:
	c6 = c5
aq:
	if c6 != 0 {
		goto ar
	}
	q = 255
as:
	L = q ^ -1
	N = -32
at:
	O = b + 16 + N
	c7 = 32
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(O+c7))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(O - -64))))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = L
	c8 = l0 + N
	eA = ey&L | ez&q
	*(*uint8)(unsafe.Add(a, uint32(c8+c7))) = uint8(eA)
	c9 = 33
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(O+c9))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(O+65))))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = L
	eD = eB&L | eC&q
	*(*uint8)(unsafe.Add(a, uint32(c8+c9))) = uint8(eD)
	da = N + 2
	if da != 0 {
		N = da
		goto at
	}
	aW = 1
	goto d
am:
	c6 = 0
	goto aq
an:
	K = p
	c0 = p
au:
	c1 = l1 + K
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	c2 = l2 + K
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	c3 = 1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c1+c3))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c2+c3))))
	aT = c0 | (es ^ et) | (eu ^ ev)
	aU = K + 2
	if J&-2 != aU {
		K = aU
		c0 = aT
		goto au
	}
	if J&1 == 0 {
		c5 = aT
		goto ap
	}
	aV = aU
	c4 = aT
	goto ao
ar:
	q = p
	goto as
}
func Fn19996(m *base.Module, l0 int32) {
	a := m.M
	var al, am, z, an, i, A, B, ao, C, ap, aq, ar, j, D, as, E int32
	var at, F, G, au, av, k, H, aw, I, J, K, ax, L, N, ay, az int32
	var O, aA, P, l, Q, aB, aC, R, n, aD, c, aE, S, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, T, aW int32
	var o, p, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, q, f, U, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, V, r, b, W, bh, bi, X int32
	var bj, bk, Y, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, Z, bE, s, t, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, aa, g, ab, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, ac, ad, u, v, e, bZ, b0, b1, ae, b2, b3, af, b4, w, x int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, ag, h, ah, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, ai, cp, cq, cr, aj, cs, ct, cu, d int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, ak, cM, cN, cO, cP, y, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, a1, a3, bb, bd, by, bA, bJ, bL, bT, bV, b9, cb, cj, cl
	_, _, _, _, _, _ = cG, cI, cU, cW, c4, c6
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	if al != 167 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < z {
		goto k
	}
l:
	Fn20042(m, l0, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn20043(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ar <= 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if D != 0 {
		goto m
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if at < 2 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G != 0 {
		goto o
	}
p:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av < 3 {
		goto d
	}
	k = 44
	H = 2
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = aw + k
	J = I - 8
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		goto r
	}
s:
	N = H + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N < ay {
		k = k + 16
		H = N
		goto q
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if O != 0 {
		goto t
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if P != 0 {
		goto v
	}
w:
	Fn20022(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	if R != 0 {
		goto x
	}
	o = 0
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if p != 0 {
		goto z
	}
A:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = q
	if o != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if V != 0 {
		goto D
	}
	s = q
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if t != 0 {
		goto F
	}
G:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+432)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = aa
	if s != 0 {
		goto H
	}
I:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if ad != 0 {
		goto J
	}
	w = ac
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if x != 0 {
		goto L
	}
M:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = ag
	if w != 0 {
		goto N
	}
O:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = ai
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if cp != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
	aj = 0
Q:
	Fn20047(m, aj)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = 213
	*(*uint8)(unsafe.Add(a, uint32(l0)+97)) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(cu)+28))
	if d == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(cv) <= uint32(d) {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(cw) <= uint32(d) {
		goto R
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(cy) {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if ak != 0 {
		goto S
	}
T:
	cO = 206
	*(*uint8)(unsafe.Add(a, uint32(l0)+97)) = uint8(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+312)))
	if cP == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if y == 0 {
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[71]))
	if cQ != 0 {
		goto U
	}
V:
	cY = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[cY].(func(*base.Module, int32))(m, y)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
h:
	c0 = *(*int32)(unsafe.Add(a, _consts[71]))
	if c0 != 0 {
		goto W
	}
X:
	c8 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[c8].(func(*base.Module, int32))(m, l0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
c:
	return
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = an + 4
	A = z
Y:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		goto Z
	}
aa:
	C = A - 1
	if C != 0 {
		i = i + 16
		A = C
		goto Y
	}
	goto l
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ao != 0 {
		goto c
	}
	goto aa
a:
	return
m:
	Fn20044(m, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	goto n
o:
	Fn20044(m, G)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 0
	goto p
r:
	Fn20044(m, K)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	*(*int32)(unsafe.Add(a, uint32(J))) = L
	goto s
t:
	Fn20020(m, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = 0
	l = P
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+24))
	Fn20021(m, l)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if Q != 0 {
		l = Q
		goto ab
	}
	goto w
x:
	n = R
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = aD
ad:
	Fn20045(m, l0, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aF) <= uint32(c) {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aG) <= uint32(c) {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(aI) {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
e:
	if S != 0 {
		c = S
		goto ad
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if T != 0 {
		n = T
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	o = aW
	goto y
i:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aK != 0 {
		goto af
	}
	aM = *(*int32)(unsafe.Add(a, _consts[71]))
	if aM != 0 {
		goto ag
	}
ah:
	aU = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[aU].(func(*base.Module, int32))(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto e
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto e
af:
	Fn19923(m, l0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
ag:
	aN = *(*int32)(unsafe.Add(a, _consts[73]))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 25704416
	aR = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = aR - aO
	aS = 25704452
	aT = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = aT - 1
	goto ah
z:
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	if aX != 0 {
		goto ai
	}
aj:
	a5 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[a5].(func(*base.Module, int32))(m, p)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto A
ai:
	aY = *(*int32)(unsafe.Add(a, _consts[73]))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 25704416
	a2 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = a2 - aZ
	a3 = 25704452
	a4 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = a4 - 1
	goto aj
B:
	f = o
ak:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, _consts[71]))
	if a7 != 0 {
		goto al
	}
am:
	bf = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[bf].(func(*base.Module, int32))(m, f)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if U != 0 {
		f = U
		goto ak
	}
	goto C
al:
	a8 = *(*int32)(unsafe.Add(a, _consts[73]))
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 25704416
	bc = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bc - a9
	bd = 25704452
	be = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = be - 1
	goto am
D:
	r = V
an:
	b = *(*int32)(unsafe.Add(a, uint32(r)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W != 0 {
		goto ao
	}
ap:
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if X != 0 {
		goto aq
	}
ar:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y != 0 {
		goto as
	}
at:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bn) <= uint32(b) {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bo) <= uint32(b) {
		goto au
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(bq) {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
f:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z != 0 {
		r = Z
		goto an
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	s = bE
	goto E
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[W].(func(*base.Module, int32))(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto ap
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.T0[X].(func(*base.Module, int32))(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto ar
as:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.T0[Y].(func(*base.Module, int32))(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto at
j:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bs != 0 {
		goto av
	}
	bu = *(*int32)(unsafe.Add(a, _consts[71]))
	if bu != 0 {
		goto aw
	}
ax:
	bC = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[bC].(func(*base.Module, int32))(m, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto f
au:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto f
av:
	Fn19923(m, l0, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto f
aw:
	bv = *(*int32)(unsafe.Add(a, _consts[73]))
	bw = m.T0[bv].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = 25704416
	bz = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bz - bw
	bA = 25704452
	bB = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = bB - 1
	goto ax
F:
	bF = *(*int32)(unsafe.Add(a, _consts[71]))
	if bF != 0 {
		goto ay
	}
az:
	bN = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[bN].(func(*base.Module, int32))(m, t)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto G
ay:
	bG = *(*int32)(unsafe.Add(a, _consts[73]))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 25704416
	bK = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bK - bH
	bL = 25704452
	bM = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = bM - 1
	goto az
H:
	g = s
aA:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = *(*int32)(unsafe.Add(a, _consts[71]))
	if bP != 0 {
		goto aB
	}
aC:
	bX = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[bX].(func(*base.Module, int32))(m, g)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if ab != 0 {
		g = ab
		goto aA
	}
	goto I
aB:
	bQ = *(*int32)(unsafe.Add(a, _consts[73]))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 25704416
	bU = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bU - bR
	bV = 25704452
	bW = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = bW - 1
	goto aC
J:
	u = ad
aD:
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if e != 0 {
		goto aE
	}
aF:
	Fn20046(m, l0, v)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if af != 0 {
		u = af
		goto aD
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	w = b4
	goto K
aE:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bZ | 16384
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if b0 == 0 {
		goto aG
	}
aH:
	Fn19920(m, l0, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 0
	goto aF
aG:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ae = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ae
	if ae != 0 {
		goto aI
	}
	goto aH
L:
	b5 = *(*int32)(unsafe.Add(a, _consts[71]))
	if b5 != 0 {
		goto aJ
	}
aK:
	cd = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[cd].(func(*base.Module, int32))(m, x)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto M
aJ:
	b6 = *(*int32)(unsafe.Add(a, _consts[73]))
	b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = 25704416
	ca = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ca - b7
	cb = 25704452
	cc = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cc - 1
	goto aK
N:
	h = w
aL:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	cf = *(*int32)(unsafe.Add(a, _consts[71]))
	if cf != 0 {
		goto aM
	}
aN:
	cn = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[cn].(func(*base.Module, int32))(m, h)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if ah != 0 {
		h = ah
		goto aL
	}
	goto O
aM:
	cg = *(*int32)(unsafe.Add(a, _consts[73]))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 25704416
	ck = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ck - ch
	cl = 25704452
	cm = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cm - 1
	goto aN
P:
	Fn19992(m, l0, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	aj = cr
	goto Q
g:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if cA != 0 {
		goto aO
	}
	cC = *(*int32)(unsafe.Add(a, _consts[71]))
	if cC != 0 {
		goto aP
	}
aQ:
	cK = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[cK].(func(*base.Module, int32))(m, d)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
R:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto b
aO:
	Fn19923(m, l0, d)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
aP:
	cD = *(*int32)(unsafe.Add(a, _consts[73]))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = 25704416
	cH = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cH - cE
	cI = 25704452
	cJ = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cJ - 1
	goto aQ
S:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.T0[ak].(func(*base.Module, int32))(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto T
U:
	cR = *(*int32)(unsafe.Add(a, _consts[73]))
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = 25704416
	cV = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cV - cS
	cW = 25704452
	cX = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cX - 1
	goto V
W:
	c1 = *(*int32)(unsafe.Add(a, _consts[73]))
	c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = 25704416
	c5 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = c5 - c2
	c6 = 25704452
	c7 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = c7 - 1
	goto X
}
func Fn20121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aW, b, W, w, aX, aY, aZ, a0, X, i, j, q, Y, a1, a2 int32
	var Z, aa, ab, ac, e, a3, a4, ad, a5, a6, ae, G, o, a7, a8, a9 int32
	var af, H, ba, I, bb, bc, k, J, x, K, l, y, L, z, N, bd int32
	var be, bf, O, bg, ag, P, ah, bh, bi, ai, aj, ak, al, am, an, ao int32
	var A, bj, bk, B, Q, ap, bl, bm, aq, R, ar, as, at, au, C, bn int32
	var bo, av, bp, bq, br, f, g, n, bs, bt, aw, ax, bu, S, ay, az int32
	var D, r, bv, E, bw, bx, by, bz, aA, bA, bB, T, aB, bC, bD, bE int32
	var bF, bG, bH, bI, d, bJ, bK, aC, aD, bL, bM, s, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, aE, cc, cd, h, p, F, ce, cf, cg, ch, ci int32
	var cj, c, ck, cl, cm, cn, aF, co, aG, cp, aH, aI, t, cq, aJ, aK int32
	var aL, cr, aM, cs, ct, aN, cu, cv, cw, aO, U, aP, aQ, cx, aR, cy int32
	var cz, cA, V, aS, u, cB int32
	var aT, aU, aV, cC int64
	_, _, _, _, _ = aY, bY, b0, b4, ci
	v = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+181)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9230535
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 9207755
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8838654
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	if l1 == W {
		goto p
	}
	w = 8598866
q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aY = Fn20328(m, b+20, l0, b+48, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a0 & (aX | -65)
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if X != 0 {
		c = X
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i + l1<<4
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ab == 0 {
		goto s
	}
	ae = aa
	G = Z
t:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ae
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if a7&2 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	f = o
	g = v
	n = v
e:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	*(*uint8)(unsafe.Add(a, uint32(f)+77)) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if bt == 0 {
		goto v
	}
	T = f
w:
	*(*uint8)(unsafe.Add(a, uint32(T)+76)) = uint8(n)
	aB = n & 255
	if aB == 0 {
		goto x
	}
	if uint32(aB) < 5 {
		goto i
	}
	Fn20374(m, l2, l0, 8495104)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	h = 1
	p = i
d:
	if ab != 0 {
		c = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(p+l1<<4)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cf
	cg = Fn20019(m, F, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		c = h
		goto b
	}
	ci = Fn20018(m, F, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	c = h
b:
	switch c {
	case 0:
		u = c
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto y
	default:
	}
	if c != 3082 {
		goto c
	}
y:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if ck != 0 {
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cl != 0 {
		goto c
	}
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < cn {
		goto z
	}
A:
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(aF)
	co = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = co + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if aG == aF {
		goto c
	}
	Fn19984(m, aG, 8397351, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 7
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+168))
	if aI == 0 {
		goto c
	}
	t = aI
B:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 7
	cq = *(*int32)(unsafe.Add(a, uint32(t)+40))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = cq + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+168))
	if aJ != 0 {
		t = aJ
		goto B
	}
c:
	if 0 <= l1 {
		goto C
	}
D:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cw != 0 {
		u = c
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aO <= 0 {
		u = c
		goto f
	}
	U = 12
	aP = 0
	aQ = aO
E:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(cx+U)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+78)))
	if cy&8 != 0 {
		goto F
	}
	V = aQ
G:
	aS = aP + 1
	if aS < V {
		U = U + 16
		aP = aS
		aQ = V
		goto E
	}
	u = c
f:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+181)) = uint8(cB)
	m.G0 = b + 80
	return u
p:
	w = 8598847
	goto q
a:
	return 0
r:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+78)))
	a2 = a1 | 1
	*(*uint16)(unsafe.Add(a, uint32(Y)+78)) = uint16(a2)
	u = 0
	goto f
u:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	J = *(*int32)(unsafe.Add(a, uint32(k+48)))
	x = 16
	K = -16711936
	l = 8
	y = int32(uint32((J^base.I32_rotr(J, x))&K)>>(uint(l)%32)) ^ base.I32_rotr(J, l)
	L = *(*int32)(unsafe.Add(a, uint32(k+44)))
	z = int32(uint32((L^base.I32_rotr(L, x))&K)>>(uint(l)%32)) ^ base.I32_rotr(L, l)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+59))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k+58))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k+57))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k+56))))
	O = *(*int32)(unsafe.Add(a, uint32(k+40)))
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(uint32((O^base.I32_rotr(O, x))&K)>>(uint(l)%32)) ^ base.I32_rotr(O, l)
	if N|(be<<(uint(x)%32)|bf<<24|bd<<(uint(l)%32)) == 0 {
		f = o
		g = y
		n = z
		goto e
	}
	if l1 != 0 {
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bg&64 != 0 {
		goto j
	}
	ag = N & 3
	if ag != 0 {
		goto H
	}
	P = 1
I:
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(P)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if ah != 0 {
		goto J
	}
	aj = l0 + 436
	ak = l0 + 440
K:
	al = 25704900
	am = *(*int32)(unsafe.Add(a, uint32(aj)))
	if am == 0 {
		R = al
		goto h
	}
	an = ak
	ao = am
L:
	A = *(*int32)(unsafe.Add(a, uint32(an)))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bj != -1458796171 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = 0
M:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(B+bk))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[76]))))
	if Q == ap {
		goto N
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[77]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[77]))))
	if bl != bm {
		goto k
	}
O:
	B = B + 1
	goto M
P:
	af = 8590136
	H = e & 255
	if 28 < uint32(H) {
		I = af
		goto l
	}
	if int32(1)<<(uint(H)%32)&21037060 != 0 {
		I = af
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[78])))
	I = ba
l:
	Fn20374(m, l2, l0, I)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = e
	goto b
Q:
	Fn20374(m, l2, l0, 8839872)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = e
	goto b
R:
	Fn20374(m, l2, l0, 8839561)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = e
	goto b
s:
	ac = 0
	e = Fn20005(m, q, ac, ac)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	switch e - 100 {
	case 0:
		goto R
	case 1:
		goto Q
	default:
	}
	if e == 516 {
		goto S
	}
	if e != 0 {
		goto P
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = a5
	G = a6
	goto t
S:
	Fn20374(m, l2, l0, 9088135)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = e
	goto b
j:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if bq == N&3 {
		f = o
		g = y
		n = z
		goto e
	}
	Fn20374(m, l2, l0, 8802079)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	h = 1
	p = i
	goto d
H:
	P = ag
	goto I
J:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	bi = base.I32_rem_u_s(int32(-1458796171), bh)
	ai = ah + bi<<3
	aj = ai
	ak = ai + 4
	goto K
h:
	ar = *(*int32)(unsafe.Add(a, uint32(R)+8))
	as = 20
	if ar != 0 {
		goto T
	}
	at = 0
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au == 0 {
		f = o
		g = y
		n = z
		goto e
	}
	C = au
V:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(C)+152)))
	bo = bn&65532 | 2
	*(*uint16)(unsafe.Add(a, uint32(C)+152)) = uint16(bo)
	av = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if av != 0 {
		C = av
		goto V
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = bp
	g = y
	n = z
	goto e
W:
	R = al
	goto h
k:
	aq = ao - 1
	if aq != 0 {
		an = A
		ao = aq
		goto L
	}
	goto W
N:
	if Q != 0 {
		goto O
	}
	R = A
	goto h
T:
	at = ar + P*as - as
	goto U
v:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bu
	S = 0
	ay = S - g
	if base.B2i32(ay < S)^base.B2i32(S < g) != 0 {
		goto X
	}
	az = ay
Y:
	if g < 0 {
		goto Z
	}
	D = g
aa:
	if D != 0 {
		goto ab
	}
	r = -2000
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = r
	bv = *(*int32)(unsafe.Add(a, uint32(ax)))
	E = *(*int32)(unsafe.Add(a, uint32(bv)+228))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = r
	bw = *(*int32)(unsafe.Add(a, _consts[79]))
	bx = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if r < 0 {
		goto ad
	}
	aA = D
ae:
	m.T0[bw].(func(*base.Module, int32, int32))(m, bx, aA)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	T = bB
	goto w
X:
	az = 2147483647
	goto Y
Z:
	D = az
	goto aa
ab:
	r = D
	goto ac
ad:
	aT = 1000000000
	by = *(*int32)(unsafe.Add(a, uint32(E)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(E)+32))
	aU = base.I64_div_s(0-base.I64_extend_i32_s(r)<<10, base.I64_extend_i32_s(by+bz))
	if aT <= aU {
		goto af
	}
	aV = aU
ag:
	aA = base.I32_wrap_i64(aV)
	goto ae
af:
	aV = aT
	goto ag
i:
	if l1 != 0 {
		goto m
	}
	if n < 4 {
		goto m
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cC & -3
m:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+l1<<4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	d = Fn20114(m, l0, 8890757, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = aC
	aD = Fn19975(m, l0, d, 14057, b+20, aC)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = bK
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD != 0 {
		goto ah
	}
	s = bM
ai:
	if d == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bN) <= uint32(d) {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bO) <= uint32(d) {
		goto aj
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(bQ) {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
g:
	if s == 0 {
		goto ak
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if b7 == 0 {
		goto al
	}
am:
	Fn20011(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 7
	p = b9
	goto d
x:
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+76)) = uint8(bC)
	goto i
ah:
	s = aD
	goto ai
n:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bS != 0 {
		goto an
	}
	bU = *(*int32)(unsafe.Add(a, _consts[71]))
	if bU != 0 {
		goto ao
	}
ap:
	b2 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[b2].(func(*base.Module, int32))(m, d)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto g
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto g
an:
	Fn19923(m, l0, d)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto g
ao:
	bV = *(*int32)(unsafe.Add(a, _consts[73]))
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = 25704416
	bZ = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bZ - bW
	b0 = 25704452
	b1 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = b1 - 1
	goto ap
o:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(cb+l1<<4)+12))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+78)))
	cd = cc | 1
	*(*uint16)(unsafe.Add(a, uint32(aE)+78)) = uint16(cd)
	h = 0
	p = i
	goto d
al:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if ca&8 == 0 {
		h = s
		p = i
		goto d
	}
	if s == 7 {
		h = s
		p = i
		goto d
	}
	goto o
ak:
	b4 = Fn20327(m, l0, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if b6 != 0 {
		goto am
	}
	goto o
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto A
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+l1<<4)+12))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+78)))
	aM = 8
	cs = cr | aM
	*(*uint16)(unsafe.Add(a, uint32(aL)+78)) = uint16(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ct & -17
	aN = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+78)))
	cv = cu | aM
	*(*uint16)(unsafe.Add(a, uint32(aN)+78)) = uint16(cv)
	goto D
F:
	Fn20020(m, aR)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = cA
	goto G
}
func Fn20237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, n, c, ab, ac, a0, a1, ad, a2, a3, a4, L, a5, b, a6, a7 int32
	var a8, t, a9, N, O, q, P, ba, Q, ae, af, z, ag, u, A, ah int32
	var bb, bc, ai, v, aj, bd, ak, R, al, be, bf, am, B, bg, C, an int32
	var D, E, d, ao, bh, bi, i, bj, ap, aq, bk, ar, bl, bm, as, at int32
	var bn, bo, au, bp, av, F, bq, br, l, k, bs, S, o, bt, aw, bu int32
	var bv, bw, bx, ax, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, j, bM, ay, bN, az, bO, bP, bQ, bR, aA, bS, w, bT, x int32
	var bU, bV, bW, aB, bX, bY, aC, aD, bZ, y, s, aE, b0, b1, b2, T int32
	var b3, b4, b5, aF, b6, aG, b7, aH, b8, b9, ca, U, aI, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, V, cm, aJ, aK, aL, cn, co, cp int32
	var aM, aN, cq, cr, aO, r, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var G, aP, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, H int32
	var I, J, cP, g, e, f, h, cQ, cR, aQ, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, aR, c2, aS, c3, c4, c5, c6, aT, c7, aU, W, c8 int32
	var aV, aW, K int32
	var c9, da, db, dc, dd, de, X, Y, df, dg, dh, di, Z, dj, dk, aX int64
	var dl, aY, aZ, dm, dn, aa int64
	_, _, _, _, _, _, _, _, _, _, _ = b9, cg, ci, co, cw, cy, cD, cJ, cL, cW, cY
	p = 0
	n = m.G0
	c = n + -64
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(c9)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	ad = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, ac, n+-24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ad != 0 {
		H = ad
		I = p
		J = p
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = int64(*(*int32)(unsafe.Add(a, uint32(a4)+8)))
	L = Fn20242(m, a3, da+1, n+-40)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L != 0 {
		t = L
		goto k
	}
	if b == 0 {
		t = L
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, ab, b, 0, n+-36)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	t = a7
k:
	if t != 0 {
		D = t
		E = p
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 == 0 {
		D = t
		E = p
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	N = l0 + 80
	O = base.B2i32(l1 == 0)
	q = p
g:
	db = *(*int64)(unsafe.Add(a, uint32(c)+40))
	P = Fn20243(m, l0, l1, db, n+-28, n+-32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if P != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ae == -1 {
		goto s
	}
	z = ae
t:
	X = *(*int64)(unsafe.Add(a, uint32(N)))
	if l1|z != 0 {
		goto u
	}
	Y = base.I64_extend_i32_u(Q)
	df = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if Y+df != X {
		u = z
		Z = Y
		goto l
	}
	dg = *(*int64)(unsafe.Add(a, uint32(c)+40))
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	di = base.I64_div_s(dg-X, dh+8)
	ag = base.I32_wrap_i64(di)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	u = ag
	Z = Y
l:
	if X != Z {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ah = Fn20029(m, l0, A)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ah != 0 {
		H = ah
		I = b
		J = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(A) <= uint32(bc) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = A
m:
	if u == 0 {
		goto g
	}
	ai = O
	v = q
	aj = 0
v:
	if ai&1 == 0 {
		goto w
	}
x:
	am = 0
	B = Fn20244(m, l0, N, am, 1, am)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if B != 0 {
		goto y
	}
	C = 1
	an = aj + C
	if an != u {
		ai = C
		v = v + C
		aj = an
		goto v
	}
	O = C
	q = u + q
	goto g
b:
	if l1 == 0 {
		goto n
	}
	if f == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn19918(m, 539, 8566997, c)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
n:
	if e != 0 {
		goto z
	}
A:
	aR = 512
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c2 != 0 {
		K = aR
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+48))
	c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5&4096 != 0 {
		K = aR
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	if aU == 0 {
		K = 4096
		goto h
	}
	W = m.T0[aU].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if 65536 <= uint32(W) {
		goto B
	}
	aV = W
C:
	if W < 32 {
		goto D
	}
	aW = aV
E:
	K = aW
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = K
	m.G0 = c - -64
	return g
d:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cP)
	g = H
	e = I
	f = J
	h = l0 + 12
	goto b
a:
	return 0
i:
	ao = Fn20184(m, l0, n+-44, -1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bi)
	i = l0 + 12
	if ao != 0 {
		g = ao
		e = b
		f = d
		h = i
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if 252 < uint32((bj-4)&255) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	ar = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, ap, 21, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	switch ar {
	case 0, 12:
		goto o
	default:
		g = ar
		e = b
		f = d
		h = i
		goto b
	}
f:
	if D != 0 {
		H = D
		I = b
		J = E
		goto d
	}
	d = E
	goto i
r:
	if P == 101 {
		d = q
		goto i
	}
	H = P
	I = b
	J = q
	goto d
s:
	dc = *(*int64)(unsafe.Add(a, uint32(c)+40))
	dd = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	de = base.I64_div_s(dc-base.I64_extend_i32_u(Q), dd+8)
	af = base.I32_wrap_i64(de)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	z = af
	goto t
u:
	u = z
	Z = base.I64_extend_i32_u(Q)
	goto l
F:
	dj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(N))) = dj
	O = 1
	q = v
	goto g
w:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bd + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ak != 0 {
		goto G
	}
H:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn20185(m, be, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto x
G:
	R = ak
I:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if al != 0 {
		R = al
		goto I
	}
	goto H
y:
	if B == 101 {
		goto F
	}
	if B == 522 {
		d = v
		goto i
	}
	D = B
	E = v
	goto f
e:
	av = 0
	F = Fn20030(m, l0, base.B2i32(b != av), av)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if b == 0 {
		g = F
		e = b
		f = d
		h = i
		goto b
	}
	if F != 0 {
		g = F
		e = b
		f = d
		h = i
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if br == 0 {
		g = F
		e = b
		f = d
		h = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 0
	bs = Fn28022(m, b)
	a = m.M
	S = bs & 1073741823
	if uint32(S) < 4 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	o = S + b
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o-3))))
	if bt != 57 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	if uint32(S) < 12 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	aw = o - 12
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	if bu^27949|(bv^106) != 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o-9))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[80]))))
	if bx&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	ax = 8
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o-ax))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[80]))))
	if bz&ax == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o-7))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[80]))))
	if bB&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(o-6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[80]))))
	if bD&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o-5))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[80]))))
	if bF&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[80]))))
	if bH&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o-2))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[80]))))
	if bJ&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[80]))))
	if bL&8 == 0 {
		g = k
		e = b
		f = d
		h = i
		goto b
	}
	dk = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	aX = dk << 1
	j = Fn19930(m, aX)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if j == 0 {
		goto J
	}
	ay = base.I32_wrap_i64(aX)
	if ay != 0 {
		goto K
	}
L:
	bN = *(*int32)(unsafe.Add(a, uint32(l)+24))
	az = m.T0[bN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, b, j, 16385, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if az != 0 {
		G = az
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	aA = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, n+-8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if aA != 0 {
		G = aA
		goto j
	}
	dl = *(*int64)(unsafe.Add(a, uint32(c)+56))
	w = Fn19930(m, dl+6)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if w == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = w + 4
	bU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aB = m.T0[bW].(func(*base.Module, int32, int32, int32, int64) int32)(m, j, x, bU, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aB != 0 {
		r = aB
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bY))) = uint8(aC)
	aD = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(x+bZ+aD))) = uint8(aC)
	aY = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if 0 < aY {
		goto N
	}
	aK = aD
O:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if aL != 0 {
		goto P
	}
Q:
	aM = 0
	if aK != 0 {
		r = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if aN == 0 {
		r = aM
		goto c
	}
	cq = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, l, b, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	r = cq
c:
	cs = *(*int32)(unsafe.Add(a, _consts[71]))
	if cs != 0 {
		goto R
	}
S:
	cA = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[cA].(func(*base.Module, int32))(m, w)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	G = r
j:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP != 0 {
		goto T
	}
U:
	cF = *(*int32)(unsafe.Add(a, _consts[71]))
	if cF != 0 {
		goto V
	}
W:
	cN = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[cN].(func(*base.Module, int32))(m, j)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	g = G
	e = b
	f = d
	h = i
	goto b
o:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bm != 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if as == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bn = *(*int32)(unsafe.Add(a, uint32(at)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	au = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, at, as)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if au != 0 {
		g = au
		e = b
		f = d
		h = i
		goto b
	}
	goto e
J:
	g = 7
	e = b
	f = d
	h = i
	goto b
K:
	base.MemoryFill(m, j, int32(0), ay)
	goto L
M:
	G = 7
	goto j
p:
	r = aO
	goto c
N:
	y = j + bP
	s = x
	aZ = aY
	aE = p
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	b1 = Fn28015(m, s, b0)
	a = m.M
	if b1 != 0 {
		goto Y
	}
	V = 1
	aa = aZ
Z:
	cm = Fn28022(m, s)
	a = m.M
	aJ = s + cm&1073741823 + 1
	if base.I64_extend_i32_s(aJ-x) < aa {
		s = aJ
		aZ = aa
		aE = V
		goto X
	}
	aK = base.B2i32(V == 0)
	goto O
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	T = m.T0[b2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, s, 0, n+-12)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if T != 0 {
		r = T
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b4 == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aF = m.T0[b5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, s, y, 16385, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aF != 0 {
		aO = aF
		goto p
	}
	dm = int64(*(*int32)(unsafe.Add(a, uint32(l)+8)))
	aG = Fn20242(m, y, dm+1, n+-16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if aH != 0 {
		goto aa
	}
ab:
	if aG != 0 {
		aO = aG
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if U == 0 {
		goto q
	}
	aI = U - 4
	cb = Fn28015(m, U, b)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[71]))
	if cc != 0 {
		goto ac
	}
ad:
	ck = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[ck].(func(*base.Module, int32))(m, aI)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if cb == 0 {
		r = T
		goto c
	}
q:
	dn = *(*int64)(unsafe.Add(a, uint32(c)+56))
	V = aE
	aa = dn
	goto Z
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto ab
ac:
	cd = *(*int32)(unsafe.Add(a, _consts[73]))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 25704416
	ch = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ch - ce
	ci = 25704452
	cj = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cj - 1
	goto ad
P:
	cn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	co = m.T0[cn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, _consts[73]))
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 25704416
	cx = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cx - cu
	cy = 25704452
	cz = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cz - 1
	goto S
T:
	cC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto U
V:
	cG = *(*int32)(unsafe.Add(a, _consts[73]))
	cH = m.T0[cG].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = 25704416
	cK = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cK - cH
	cL = 25704452
	cM = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cM - 1
	goto W
z:
	aQ = e - 4
	cS = *(*int32)(unsafe.Add(a, _consts[71]))
	if cS != 0 {
		goto ae
	}
af:
	c0 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[c0].(func(*base.Module, int32))(m, aQ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto A
ae:
	cT = *(*int32)(unsafe.Add(a, _consts[73]))
	cU = m.T0[cT].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = 25704416
	cX = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cX - cU
	cY = 25704452
	cZ = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cZ - 1
	goto af
B:
	aV = 65536
	goto C
D:
	aW = 512
	goto E
}
func Fn20333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, b, s, D, aN, t, O, aO, P, Q, R, aP, aQ, aR, d, aS int32
	var aT, e, aU, S, E, F, T, aV, aW, aX, U, V, aY, W, aZ, a0 int32
	var a1, X, a2, a3, l, u, a4, a5, Y, G, a6, a7, Z, aa, ab, a8 int32
	var a9, ba, h, bb, bc, ac, bd, be, n, v, bf, bg, ad, H, bh, bi int32
	var ae, af, bj, bk, bl, bm, bn, ag, bo, ah, bp, bq, ai, br, bs, I int32
	var aj, ak, al, bt, c, am, an, J, ao, ap, o, bu, bv, bw, aq, bx int32
	var by, i, w, bz, bA, ar, bB, bC, bD, as, K, bE, bF, bG, bH, bI int32
	var bJ, bK, p, at, bL, bM, bN, au, bO, f, bP, av, aw, bQ, L, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, q, x, j, N, cg, ax, ch, ci int32
	var ay, cj, ck, y, cl, cm, cn, co, cp, az, cq, aA, cr, z, cs, ct int32
	var cu, aB, aC, cv, cw, cx, cy, A, aD, cz, aE, cA, cB, cC, cD, cE int32
	var aF, cF, B, aG, cG, cH, r, cI, C, cJ, cK, cL, aH, cM, aI, cN int32
	var aJ, cO, g, cP, k int32
	var cQ, aK, aL int64
	_, _, _, _ = bY, b0, ca, cc
	aM = m.G0
	b = aM - 96
	m.G0 = b
	s = 14100
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	if 13 < uint32(aN) {
		d = s
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if P == 0 {
		goto l
	}
	if P&2 != 0 {
		d = s
		goto e
	}
	Q = 1
	R = 255
m:
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(Q)
	if O&4 != 0 {
		goto n
	}
	if O&57 != 0 {
		d = s
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aP != 0 {
		d = s
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aR
	d = 14102
e:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aT != 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aU == 0 {
		goto g
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if 0 < S {
		goto o
	}
p:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if V != aY-1 {
		goto c
	}
	W = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	X = a1 + V<<(uint(W)%32)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	l = aZ + a0&(a2<<8|a3)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if uint32(u) <= uint32(a4) {
		goto q
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if Y < 0 {
		goto c
	}
	G = u<<7&16256 | Y
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if uint32(a6) < uint32(G) {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(a7) <= uint32(G+l) {
		goto c
	}
	Z = G
	aa = 2
r:
	ab = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, Z, l+aa, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 < ab {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if a9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	k = 0
f:
	m.G0 = b + 96
	return k
l:
	Q = 255
	R = 1
	goto m
n:
	cQ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cQ
	d = 14101
	goto e
i:
	aj = l0 + 120
	ak = l0 + 32
	al = l0 + 116
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(I)+24)))
	c = I
	am = bt
s:
	an = am&65535 - 1
	J = an
	ao = an
	ap = 0
t:
	o = J >> 1
	bu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aq = bw + J&-2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	i = bu + bv&(bx<<8|by)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if uint32(w) <= uint32(bz) {
		goto u
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if as < 0 {
		goto h
	}
	K = w<<7&16256 | as
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if uint32(bE) < uint32(K) {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bF) <= uint32(i+K) {
		goto h
	}
	bG = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, K, i+2, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	q = bG
j:
	if q < 0 {
		goto v
	}
	if q == 0 {
		goto w
	}
	x = o - 1
	j = ap
x:
	if x < j {
		goto y
	}
	J = x + j
	ao = x
	ap = j
	goto t
g:
	ai = Fn20339(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	switch ai {
	case 0:
		goto z
	default:
		k = ai
		goto f
	case 16:
		goto A
	}
o:
	E = l0 + 120
	F = l0 + 72
	T = S
B:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+24)))
	if uint32(aV) < uint32(aX) {
		goto g
	}
	U = T - 1
	if U != 0 {
		E = E + 4
		F = F + 2
		T = U
		goto B
	}
	goto p
c:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if ba <= 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+68))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(h)+26)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+64))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	n = bb + bc&(bd<<8|be)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if uint32(v) <= uint32(bf) {
		goto C
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	if ad < 0 {
		goto d
	}
	H = v<<7&16256 | ad
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(h)+14)))
	if uint32(bh) < uint32(H) {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(bi) <= uint32(H+n) {
		goto d
	}
	ae = H
	af = 2
D:
	bj = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, ae, af+n, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if 0 < bj {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if bl != 0 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bn = bm & 243
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bn)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bo != 0 {
		I = ag
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 79315
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8646157
	ah = 11
	Fn19918(m, ah, 9006668, b+80)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	k = ah
	goto f
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(u+l) < uint32(a5) {
		Z = u
		aa = W
		goto r
	}
	goto c
a:
	return 0
d:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(bq)
	goto g
C:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(bg) <= uint32(v+n) {
		goto d
	}
	ae = v
	af = 1
	goto D
z:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	I = bs
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	k = 0
	goto f
b:
	cP = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(cP)
	k = g
	goto f
k:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	aJ = cN - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aJ)
	cO = *(*int32)(unsafe.Add(a, uint32(aj+base.I32_extend8_s(aJ)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cO
	g = aI
	goto b
E:
	r = *(*int32)(unsafe.Add(a, uint32(B)+72))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if cI&32 != 0 {
		goto F
	}
	Fn19977(m, r)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 79479
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	aH = 11
	Fn19918(m, aH, 9006668, b+32)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aI = aH
	goto k
y:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ci != 0 {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if cj <= j {
		goto I
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	az = cp + j<<1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = 8
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	z = ay + co&(cq<<(uint(aA)%32)|cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	aB = cs<<16 | ct<<24 | cu<<(uint(aA)%32)
	aC = z + 3
J:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cw = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	cy = cx & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(cy)
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if 19 <= A {
		goto K
	}
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+72+A<<(uint(aE)%32)))) = uint16(j)
	cA = A + aE
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(aj+A<<2))) = cB
	cC = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	aF = Fn20362(m, cD, aB|cv, al, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if aF != 0 {
		aI = aF
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(al)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(B)+24)))
	if aG != 0 {
		goto L
	}
M:
	goto E
w:
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(o)
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if cg == N {
		g = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 79437
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8646157
	ax = 11
	Fn19918(m, ax, 9006668, b+48)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	g = ax
	goto b
u:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bA) <= uint32(i+w) {
		goto N
	}
	bC = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, w, i+1, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	q = bC
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 79374
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8646157
	ar = 11
	Fn19918(m, ar, 9006668, b - -64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	g = ar
	goto b
h:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[bJ].(func(*base.Module, int32, int32, int32))(m, c, i-bI, ak)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(ak)))
	p = base.I32_wrap_i64(aK)
	if 2 <= p {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 79405
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	au = 11
	Fn19918(m, au, 9006668, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	g = au
	goto b
Q:
	f = Fn19930(m, aK&2147483647+18)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if f == 0 {
		goto R
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(o)
	av = 0
	aw = Fn20137(m, l0, av, p, f, av)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	L = p + f
	bR = 0
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(bR)
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(L))) = aL
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bT = bS & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bT)
	if aw != 0 {
		goto S
	}
	b4 = Fn20332(m, p, f, l1, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[71]))
	if b6 != 0 {
		goto T
	}
U:
	ce = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[ce].(func(*base.Module, int32))(m, f)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	q = b4
	goto j
O:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+40))
	bM = base.I32_div_u_s(p, bL)
	bN = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if uint32(bM) <= uint32(bN) {
		goto Q
	}
	goto P
R:
	g = 7
	goto b
S:
	bU = *(*int32)(unsafe.Add(a, _consts[71]))
	if bU != 0 {
		goto V
	}
W:
	b2 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[b2].(func(*base.Module, int32))(m, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	g = aw
	goto b
V:
	bV = *(*int32)(unsafe.Add(a, _consts[73]))
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = 25704416
	bZ = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bZ - bW
	b0 = 25704452
	b1 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = b1 - 1
	goto W
T:
	b7 = *(*int32)(unsafe.Add(a, _consts[73]))
	b8 = m.T0[b7].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = 25704416
	cb = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cb - b8
	cc = 25704452
	cd = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cd - 1
	goto U
v:
	x = ao
	j = o + 1
	goto x
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(o)
	g = 0
	goto b
I:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	y = ay + ck
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(y)+10)))
	aB = cl<<16 | cm<<24 | cn<<8
	aC = y + 11
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79468
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	aD = 11
	Fn19918(m, aD, 9006668, b+16)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	k = aD
	goto f
L:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if cG == cH {
		c = B
		am = aG
		goto s
	}
	goto M
F:
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(C)+144))
	*(*int32)(unsafe.Add(a, uint32(C)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(C)+128))
	*(*int32)(unsafe.Add(a, uint32(C)+128)) = cK - 1
	goto G
}
func Fn20649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var o, ap, d, bA, p, b, L, bB, bC, bD, bE, e, bF, bG, bH, bI int32
	var u, N, aq, ar, as, O, at, au, P, av, bJ, bK, aw, ax, ay, az int32
	var aA, aB, aC, v, bL, bM, Q, R, S, aD, bN, bO, aE, aF, T, bP int32
	var bQ, aG, aH, bR, f, q, bS, bT, bU, aI, aJ, aK, r, bV, bW, aL int32
	var aM, bX, bY, aN, bZ, k, aO, U, b0, b1, aP, g, b2, V, b3, b4 int32
	var b5, b6, s, aQ, aR, aS, W, c, X, w, b7, Y, x, l, aT, aU int32
	var b8, y, z, A, b9, ca, cb, Z, aa, aV, aW, ab, aX, aY, cc, aZ int32
	var a0, a1, B, cd, ce, C, cf, cg, D, a2, a3, ch, h, ci, cj, ck int32
	var cl, cm, cn, a4, E, co, cp, cq, cr, i, cs, ct, ac, ad, cu, n int32
	var F, cv, cw, ae, cx, cy, cz, cA, t, a5, cB, a6, G, af, a7, cC int32
	var cD, cE, cF, cG, cH, a8, cI, a9, cJ, cK, ag, cL, ba, cM, cN, cO int32
	var H, bb, cP, bc, bd, cQ, cR, I, ah, be, bf, ai, bg, bh, bi, aj int32
	var bj, cS, cT, bk, bl, bm, bn, bo, bp, bq, J, cU, cV, ak, al, am int32
	var br, cW, cX, bs, bt, an, bu, ao, bv, cY, cZ, bw, j, c0, c1, c2 int32
	var c3, c4, c5, bx, by, bz, K, c6, c7, c8, c9, da int32
	var db int64
	_, _, _, _, _ = bC, b4, cp, cy, cM
	o = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = ap - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bA&128 != 0 {
		goto y
	}
	p = 31
z:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l9 != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bB <= L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = bE + L*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	bF = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(bF)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	bG = 253
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bG)
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int64)(unsafe.Add(a, uint32(bH)+32))
	if db&16384 == 0 {
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bI != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aq == 0 {
		goto B
	}
	ar = aq
	as = 0
	O = N + 1
C:
	at = (as + ar&223) * -1640531535
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if au != 0 {
		ar = au
		as = at
		O = O + 1
		goto C
	}
	P = at
D:
	av = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if av != 0 {
		goto E
	}
	ax = u + 60
	ay = u - -64
F:
	az = 25704900
	aA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if aA == 0 {
		T = az
		goto g
	}
	aB = ay
	aC = aA
G:
	v = *(*int32)(unsafe.Add(a, uint32(aB)))
	bL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if P != bL {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = bM
	R = N
H:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == aD {
		goto I
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[77]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[77]))))
	if bN != bO {
		goto n
	}
J:
	aE = 1
	Q = Q + aE
	R = R + aE
	goto H
y:
	p = 28
	goto z
A:
	bC = Fn20116(m, b, p, l3, d, l5, l6)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		goto m
	}
a:
	return
o:
	if l2|aH != 0 {
		goto K
	}
	n = l10
	F = o
L:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if cv == 2 {
		goto h
	}
	Fn20662(m, l0, l1, l3, l4, 0, n)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx <= ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = cA + ae*20
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(t))) = 132
N:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if cB == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a6 == 0 {
		goto b
	}
	G = 0
O:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G+a6))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[81]))))
	if af == a7 {
		goto P
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[77]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[77]))))
	if cC != cD {
		goto b
	}
Q:
	G = G + 1
	goto O
q:
	aH = aG
	goto o
f:
	aG = 0
	goto q
R:
	if bQ != 0 {
		aG = 1
		goto q
	}
	goto f
B:
	P = 0
	goto D
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+56))
	bK = base.I32_rem_u_s(P, bJ)
	aw = av + bK<<3
	ax = aw
	ay = aw + 4
	goto F
g:
	bP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bP != 0 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	goto R
T:
	T = az
	goto g
n:
	aF = aC - 1
	if aF != 0 {
		aB = v
		aC = aF
		goto G
	}
	goto T
I:
	if S != 0 {
		goto J
	}
	T = v
	goto g
S:
	aH = 1
	goto o
K:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bR == 2 {
		goto U
	}
	if l2 == 0 {
		U = o
		goto r
	}
	f = l2
	q = o
V:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bS != 129 {
		k = q
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bT&3 == 0 {
		k = q
		goto c
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if bU != 0 {
		k = -1
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aI != 0 {
		goto W
	}
	aJ = l0
X:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if aK != 0 {
		goto Y
	}
Z:
	aM = Fn20836(m, l0, f, l1, l8)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bY)+68)) = -1
	if aM != 0 {
		aN = aM
		goto s
	}
	k = q
c:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aO != 0 {
		f = aO
		q = k
		goto V
	}
	U = k
r:
	b0 = Fn20656(m, l0, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = aP + 1
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g + b2
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 <= V {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = b6 + V*20
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(s))) = 82
ab:
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if 0 < aR {
		goto ac
	}
ad:
	if l2 == 0 {
		ac = l10
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = l2
ae:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ci != 129 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if cj != 1 {
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if ck == 0 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cm != 0 {
		goto d
	}
	Fn20838(m, l0, h, l1, g)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if a4 != 0 {
		h = a4
		goto ae
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E <= ch {
		ac = l10
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co <= E {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = cr + E*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	cs = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(cs)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(p)
	ct = 253
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(ct)
ah:
	ac = -1
t:
	ad = 0
	Fn20661(m, l0, l1, g, ad, ad, ad)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	n = ac
	F = g
	goto L
U:
	U = -1
	goto r
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	k = bZ | q
	goto c
W:
	aJ = aI
	goto X
Y:
	r = aK
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == bV {
		goto aj
	}
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aL != 0 {
		r = aL
		goto ai
	}
	goto Z
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bW == l8 {
		aN = r
		goto s
	}
	goto ak
aa:
	b4 = Fn20127(m, b, 82, l5, g, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ab
ac:
	aS = b0 | U
	W = aR
	c = o
	X = o
al:
	if aS != -1 {
		goto am
	}
an:
	w = base.I32_extend16_s(c)
	if w < 0 {
		C = w
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if b7&32 == 0 {
		C = w
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c&65535 == 0 {
		goto ao
	}
	x = 0
	if 3 <= uint32(c-1) {
		goto ap
	}
	aV = x
	aW = x
aq:
	ab = Y + aW*12 + 10
	aX = aV
	aY = X & 3
ar:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	aZ = 1
	a0 = int32(uint32(cc^-1)>>5)&aZ + aX
	a1 = aY - aZ
	if a1 != 0 {
		ab = ab + 12
		aX = a0
		aY = a1
		goto ar
	}
	B = a0
u:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Y+w*12)+10)))
	if cd&32 == 0 {
		goto as
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	C = ce + (c - B)
i:
	Fn20645(m, b, l1, l3, c, aP+2+base.I32_extend16_s(C))
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+34)))
	D = cg
v:
	a2 = 1
	a3 = c + a2
	if a3 < base.I32_extend16_s(D) {
		W = D
		c = a3
		X = X + a2
		goto al
	}
	goto ad
am:
	if 31 < uint32(c) {
		D = W
		goto v
	}
	if int32(uint32(aS)>>(uint(c)%32))&1 == 0 {
		D = W
		goto v
	}
	goto an
ao:
	B = 0
	goto u
ap:
	l = Y + 46
	aT = x
	aU = x
at:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l-36))))
	y = -1
	z = 5
	A = 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l-24))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l-12))))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	Z = int32(uint32(b8^y)>>(uint(z)%32))&A + aT + int32(uint32(b9^y)>>(uint(z)%32))&A + int32(uint32(ca^y)>>(uint(z)%32))&A + int32(uint32(cb^y)>>(uint(z)%32))&A
	aa = aU + 4
	if c&2147450876 != aa {
		l = l + 48
		aT = Z
		aU = aa
		goto at
	}
	if c&3 == 0 {
		B = Z
		goto u
	}
	aV = Z
	aW = aa
	goto aq
as:
	C = B
	goto i
af:
	Fn20837(m, l0, h, l1, g, l8, d)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
ag:
	cp = Fn20116(m, b, p, l3, d, l5, l6)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ah
h:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+33)))
	if cR&64 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if be == 0 {
		goto au
	}
	bf = be
	ai = ah + 1
	bg = 0
av:
	bh = (bg + bf&223) * -1640531535
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bi != 0 {
		bf = bi
		ai = ai + 1
		bg = bh
		goto av
	}
	aj = bh
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(I)+68))
	if bj != 0 {
		goto ax
	}
	bl = I + 60
	bm = I - -64
ay:
	bn = 25704900
	bo = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bo == 0 {
		an = bn
		goto k
	}
	bp = bm
	bq = bo
az:
	J = *(*int32)(unsafe.Add(a, uint32(bp)))
	cU = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if aj != cU {
		goto w
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ak = cV
	al = ah
aA:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == br {
		goto aB
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[77]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[77]))))
	if cW != cX {
		goto w
	}
aC:
	bs = 1
	ak = ak + bs
	al = al + bs
	goto aA
M:
	cy = Fn20127(m, b, 132, l3, l7, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto N
b:
	if l9 == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a9 <= 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = 4
	*(*uint16)(unsafe.Add(a, uint32(cJ+a9*20-18))) = uint16(cK)
x:
	if n < 0 {
		goto l
	}
	if l3 == n {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cL <= ag {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag + 1
	cO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = cO + ag*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H))) = 132
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb <= 0 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = 2
	if l9 == bc {
		goto aE
	}
	bd = 0
aF:
	*(*uint16)(unsafe.Add(a, uint32(cP+bb*20-18))) = uint16(bd)
	goto h
p:
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+87)))
	if cF != 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a8 = cG + cH*20
	*(*int32)(unsafe.Add(a, uint32(a8-4))) = l1
	cI = 251
	*(*uint8)(unsafe.Add(a, uint32(a8-19))) = uint8(cI)
	goto b
P:
	if af != 0 {
		goto Q
	}
	goto p
aD:
	ba = 0
	cM = Fn20127(m, b, 132, n, ba, ba)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto l
aE:
	bd = bc
	goto aF
j:
	if l2 != 0 {
		goto aG
	}
aH:
	by = 0
	bz = by - ap
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+64))
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if c6+c7 < by {
		goto aI
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+72))
	da = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c9+bz<<2))) = da
	return
au:
	aj = 0
	goto aw
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(I)+56))
	cT = base.I32_rem_u_s(aj, cS)
	bk = bj + cT<<3
	bl = bk
	bm = bk + 4
	goto ay
k:
	bu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if bu == 0 {
		goto j
	}
	ao = bu
aJ:
	bv = Fn20839(m, l0, l1, ao, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if bv != 0 {
		goto aK
	}
aL:
	bw = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if bw != 0 {
		ao = bw
		goto aJ
	}
	goto j
aM:
	an = bn
	goto k
w:
	bt = bq - 1
	if bt != 0 {
		bp = J
		bq = bt
		goto az
	}
	goto aM
aB:
	if am != 0 {
		goto aC
	}
	an = J
	goto k
aK:
	Fn20837(m, l0, bv, l1, F, 2, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto aL
aG:
	j = l2
aN:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if c0 != 129 {
		goto e
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if c1 != 2 {
		goto e
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if c2 == 0 {
		goto aO
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c4 != 0 {
		goto e
	}
	Fn20838(m, l0, j, l1, F)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
e:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bx != 0 {
		j = bx
		goto aN
	}
	goto aH
aO:
	Fn20837(m, l0, j, l1, F, l8, d)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto e
aI:
	Fn20684(m, K, b, bz)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	return
}
func Fn21712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, bR, b, bS, bT, B, al, am, an, C, bU, c, ao, bV, bW, s int32
	var D, t, bX, bY, bZ, b0, b1, b2, ap, b3, u, aq, b4, b5, b6, ar int32
	var as, b7, at, au, b8, b9, ca, av, aw, cb, ax, ay, cc, az, cd, ce int32
	var cf, aA, aB, cg, aC, aD, ch, aE, ci, cj, ck, aF, cl, cm, aG, cn int32
	var co, cp, E, aH, cq, aI, cr, cs, ct, aJ, aK, cu, cv, cw, F, cx int32
	var aL, cy, e, cz, h, cA, cB, cC, G, f, cD, i, cE, cF, cG, H int32
	var cH, n, aM, cI, I, J, cJ, aN, cK, cL, aO, aP, aQ, cM, aR, cN int32
	var K, L, cO, cP, cQ, aS, aT, aU, cR, cS, o, aV, cT, N, O, cU int32
	var aW, cV, cW, aX, aY, aZ, cX, a0, cY, P, Q, cZ, c0, c1, a1, a2 int32
	var a3, c2, v, k, c3, c4, a4, c5, R, S, c6, a5, c7, c8, a6, a7 int32
	var c9, da, db, dc, a8, dd, T, U, de, a9, df, dg, ba, bb, dh, di int32
	var dj, bc, dk, dl, dm, dn, bd, V, w, x, do, dp, be, dq, j, W int32
	var dr, ds, d, dt, X, du, g, dv, dw, dx, bf, bg, bh, bi, bj, p int32
	var bk, dy, dz, dA, dB, dC, dD, bl, dE, dF, bm, bn, dG, dH, bo, bp int32
	var bq, dI, dJ, br, bs, bt, bu, bv, dK, dL, dM, dN, bw, dO, dP, dQ int32
	var dR, y, dS, bx, dT, dU, dV, by, dW, bz, bA, bB, Y, dX, bC, dY int32
	var dZ, d0, d1, bD int32
	var d2, d3, d4, bE, d5, Z, aa, d6, d7, ab, bF, bG, d8, ac, bH, ad int64
	var z, ae, bI, bJ, d9, l, ea, eb, ec, bK, ed, af, ag, ee, ef, ah int64
	var bL, bM, eg, ai, bN, aj, A, ak, bO, bP, eh, q, bQ, ei, ej, ek int64
	r = 0
	bR = m.G0
	b = bR - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bS != 0 {
		goto z
	}
	C = r
A:
	if C != 0 {
		goto B
	}
C:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch ao {
	case 0, 1, 2, 3, 12, 13, 14, 15:
		goto i
	case 4:
		goto D
	case 5, 6:
		goto E
	case 7, 8:
		goto F
	case 9:
		goto G
	case 10, 11:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	Fn21514(m, l0, 8958358, b+80)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
i:
	X = 0
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if du&8 == X {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g != 0 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, _consts[82]))
	if dx <= 0 {
		goto d
	}
J:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if uint32(bf) <= 11 {
		goto K
	}
	p = X
L:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bk {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	if g != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	Fn21522(m, l0, 8427331, b)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
f:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dN&8 == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bw != 0 {
		goto R
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[83]))
	if dQ <= 0 {
		goto d
	}
S:
	dR = m.G0
	y = dR - 16
	m.G0 = y
	if l0 == 0 {
		goto e
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dS&8 == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bx != 0 {
		goto T
	}
	dV = *(*int32)(unsafe.Add(a, _consts[83]))
	if dV <= 0 {
		goto e
	}
U:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if by == 0 {
		goto e
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(dW) {
		goto e
	}
	bz = l0 + 1056
	Fn22200(m, bz)
	a = m.M
	ej = Fn22202(m, bz, by+216)
	a = m.M
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(bA) {
		goto e
	}
	bB = bA
V:
	Y = bB & 255
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dX&8 == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bC != 0 {
		goto W
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[83]))
	if d0 <= 0 {
		goto h
	}
X:
	ek = *(*int64)(unsafe.Add(a, uint32(l0+1760+Y<<3)))
	*(*int64)(unsafe.Add(a, uint32(y))) = ek - ej
	Fn21520(m, l0, Y, 8499142, y)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
h:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y+(l0+1856)))))
	if uint32(bD) < 12 {
		bB = bD
		goto V
	}
e:
	m.G0 = y + 16
d:
	m.G0 = b + 112
	return
z:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = bT
	al = r
Y:
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	am = al + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(am) < uint32(an) {
		B = B + 4
		al = am
		goto Y
	}
	C = an
	goto A
B:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryFill(m, bU, int32(0), C)
	goto C
c:
	if d == 0 {
		goto i
	}
	if d == 27 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	Fn21514(m, l0, 8961884, b+96)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto d
o:
	dr = Fn21392(m, l0, c, l1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	d = dr
	goto c
b:
	aL = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cy == aL {
		W = aL
		goto Z
	}
	e = l0 + 1216
	cz = m.G0
	h = cz - 16
	m.G0 = h
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if cA&1 != 0 {
		l = 0
		goto p
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if d2 == 0 {
		l = 9223372036854775807
		goto p
	}
	Fn22200(m, h)
	a = m.M
	d3 = *(*int64)(unsafe.Add(a, uint32(e)+56))
	d4 = *(*int64)(unsafe.Add(a, uint32(h)))
	if d3 == d4 {
		goto aa
	}
ab:
	G = l0 + 1272
	bE = Fn22202(m, h, G)
	a = m.M
	if bE < 0 {
		goto k
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(e)+48))
	Z = d5 + bE
	aa = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if Z < aa {
		goto k
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(G))) = d7
	ab = base.I64_div_s(Z, aa)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = Z - ab*aa
	bF = 9223372036854775807
	bG = *(*int64)(unsafe.Add(a, uint32(e)+16))
	d8 = base.I64_div_s(bF, ab)
	if d8 < bG {
		goto ac
	}
	ac = bG * ab
ad:
	bH = *(*int64)(unsafe.Add(a, uint32(e)+40))
	ad = ac + bH
	if base.B2i32(bH < 0)^base.B2i32(ad < ac) != 0 {
		goto ae
	}
	z = ad
af:
	ae = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if z < ae {
		goto ag
	}
	bI = ae
ah:
	if ae == 0 {
		goto ai
	}
	bJ = bI
aj:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bJ
k:
	d9 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	l = d9
p:
	m.G0 = h + 16
	f = l0 + 1112
	cD = m.G0
	i = cD - 16
	m.G0 = i
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if cE&1 != 0 {
		q = 0
		goto q
	}
	ea = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if ea == 0 {
		q = 9223372036854775807
		goto q
	}
	Fn22200(m, i)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(f)+56))
	ec = *(*int64)(unsafe.Add(a, uint32(i)))
	if eb == ec {
		goto ak
	}
al:
	H = l0 + 1168
	bK = Fn22202(m, i, H)
	a = m.M
	if bK < 0 {
		goto l
	}
	ed = *(*int64)(unsafe.Add(a, uint32(f)+48))
	af = ed + bK
	ag = *(*int64)(unsafe.Add(a, uint32(f)+32))
	if af < ag {
		goto l
	}
	ee = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(H))) = ef
	ah = base.I64_div_s(af, ag)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = af - ah*ag
	bL = 9223372036854775807
	bM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	eg = base.I64_div_s(bL, ah)
	if eg < bM {
		goto am
	}
	ai = bM * ah
an:
	bN = *(*int64)(unsafe.Add(a, uint32(f)+40))
	aj = ai + bN
	if base.B2i32(bN < 0)^base.B2i32(aj < ai) != 0 {
		goto ao
	}
	A = aj
ap:
	ak = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if A < ak {
		goto aq
	}
	bO = ak
ar:
	if ak == 0 {
		goto as
	}
	bP = bO
at:
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bP
l:
	eh = *(*int64)(unsafe.Add(a, uint32(f)+40))
	q = eh
q:
	m.G0 = i + 16
	bQ = 0
	if base.B2i32(bQ < q)&base.B2i32(bQ < l) == 0 {
		goto au
	}
	k = r
av:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+216))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 != 0 {
		goto aw
	}
ax:
	a7 = 0
ay:
	if a7 != 0 {
		goto az
	}
aA:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+220))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a8 != 0 {
		goto aB
	}
aC:
	bb = 0
aD:
	if bb == 0 {
		j = k
		goto g
	}
	dh = Fn21389(m, l0, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		j = k
		goto g
	}
aE:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dj&8 == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bc != 0 {
		goto aF
	}
	dm = *(*int32)(unsafe.Add(a, _consts[82]))
	if dm <= 0 {
		goto j
	}
aG:
	Fn21522(m, l0, 8390409, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
j:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bd == 0 {
		j = k
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == -1 {
		j = k
		goto g
	}
	w = bd + 48
	x = int32(uint32(V) >> 6)
	do = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(do) <= uint32(x) {
		goto r
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	be = dp + x<<3
	ei = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(be))) = ei | int64(1)<<(uint(base.I64_extend_i32_u(V))%64)
	dq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(dq) <= uint32(x) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
r:
	j = k
g:
	W = j
Z:
	if W != 0 {
		d = W
		goto c
	}
	goto o
H:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ck)+40))
	if aF != 0 {
		goto aH
	}
	aG = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if cn&2 != 0 {
		E = aG
		goto s
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1216)+72)))
	if co&1 != 0 {
		E = aG
		goto s
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	E = cp
s:
	if E&1 == 0 {
		goto t
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+452)))
	if 1 < uint32(aH) {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+aH<<2)+216))
	aI = Fn21865(m, l0, l1, cq, 1, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aI != 0 {
		d = aI
		goto c
	}
t:
	cs = Fn21852(m, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+453)))
	if 1 < uint32(aJ) {
		goto b
	}
	aK = 2
	cu = *(*int32)(unsafe.Add(a, uint32(c+aJ<<(uint(aK)%32))+216))
	cv = Fn21865(m, l0, l1, cu, aK, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	F = cv
aI:
	if F == 0 {
		goto b
	}
	d = F
	goto c
G:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cf)+36))
	if aA != 0 {
		goto aJ
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+453)))
	if 1 < uint32(aC) {
		goto b
	}
	aD = 2
	ch = *(*int32)(unsafe.Add(a, uint32(c+aC<<(uint(aD)%32))+216))
	aE = Fn21865(m, l0, l1, ch, aD, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	d = aE
	goto c
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	if av != 0 {
		goto aK
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+453)))
	if 1 < uint32(ax) {
		goto b
	}
	ay = 2
	cc = *(*int32)(unsafe.Add(a, uint32(c+ax<<(uint(ay)%32))+216))
	az = Fn21865(m, l0, l1, cc, ay, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	d = az
	goto c
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b6)+28))
	if ar != 0 {
		goto aL
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if at == -1 {
		goto b
	}
	au = Fn21865(m, l0, l1, at, 1, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	d = au
	goto c
D:
	bV = Fn21839(m, l0+1216)
	a = m.M
	if bV != 0 {
		goto i
	}
	bW = m.G0
	s = bW - 16
	m.G0 = s
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		u = -1
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(D)+192))
	if t == 0 {
		goto v
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if bX&1 != 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+52))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, t, l0, 3, 0, s+12)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b0 != 0 {
		goto aM
	}
	ap = b2
aN:
	u = ap
u:
	m.G0 = s + 16
	if u == -1 {
		goto o
	}
	aq = Fn21865(m, l0, l1, u, 1, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if aq != 0 {
		d = aq
		goto c
	}
	goto b
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+216))
	u = b3
	goto u
a:
	return
aM:
	ap = -1
	goto aN
aL:
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	d = as
	goto c
aK:
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	d = aw
	goto c
aJ:
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	d = aB
	goto c
aH:
	cl = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	F = cl
	goto aI
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cB == cC {
		goto k
	}
	goto ab
ac:
	ac = bF
	goto ad
ae:
	z = ad>>63 ^ int64(-9223372036854775807-1)
	goto af
ag:
	bI = z
	goto ah
ai:
	bJ = z
	goto aj
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cF == cG {
		goto l
	}
	goto al
am:
	ai = bL
	goto an
ao:
	A = aj>>63 ^ int64(-9223372036854775807-1)
	goto ap
aq:
	bO = A
	goto ar
as:
	bP = A
	goto at
au:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(cH)+216))
	if n == -1 {
		goto m
	}
	if 0 < l {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM != 0 {
		goto aO
	}
aP:
	aP = 0
aQ:
	if aP == 0 {
		goto w
	}
	aQ = Fn21865(m, l0, l1, n, 0, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if aQ != 0 {
		j = aQ
		goto g
	}
w:
	if 0 < q {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR != 0 {
		goto aR
	}
aS:
	aT = 0
aT:
	if aT == 0 {
		goto m
	}
	aU = Fn21865(m, l0, l1, n, 0, 2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if aU != 0 {
		v = aU
		goto x
	}
m:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(cS)+220))
	if o == -1 {
		goto n
	}
	if 0 < l {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aV != 0 {
		goto aU
	}
aV:
	aY = 0
aW:
	if aY == 0 {
		goto y
	}
	aZ = Fn21865(m, l0, l1, o, 0, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if aZ != 0 {
		j = aZ
		goto g
	}
y:
	if 0 < q {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0 != 0 {
		goto aX
	}
aY:
	a2 = 0
aZ:
	if a2 == 0 {
		goto n
	}
	a3 = Fn21865(m, l0, l1, o, 0, 2)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if a3 != 0 {
		v = a3
		goto x
	}
n:
	v = 0
x:
	if l <= 0 {
		j = v
		goto g
	}
	k = v
	goto av
aO:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = cI
	J = 0
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if n == cJ {
		goto a1
	}
a2:
	aO = J + 1
	if aM != aO {
		I = I + 4
		J = aO
		goto a0
	}
	goto aP
a1:
	aN = 1
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+J))))
	if cL&aN != 0 {
		aP = aN
		goto aQ
	}
	goto a2
aR:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = cN
	L = 0
a3:
	cO = *(*int32)(unsafe.Add(a, uint32(K)))
	if cO != n {
		goto a4
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+L))))
	if cQ&2 != 0 {
		aT = 1
		goto aT
	}
a4:
	aS = L + 1
	if aR != aS {
		K = K + 4
		L = aS
		goto a3
	}
	goto aS
aU:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = cT
	O = 0
a5:
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	if o == cU {
		goto a6
	}
a7:
	aX = O + 1
	if aV != aX {
		N = N + 4
		O = aX
		goto a5
	}
	goto aV
a6:
	aW = 1
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+O))))
	if cW&aW != 0 {
		aY = aW
		goto aW
	}
	goto a7
aX:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = cY
	Q = 0
a8:
	cZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if cZ != o {
		goto a9
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+Q))))
	if c1&2 != 0 {
		a2 = 1
		goto aZ
	}
a9:
	a1 = Q + 1
	if a0 != a1 {
		P = P + 4
		Q = a1
		goto a8
	}
	goto aY
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = c5
	S = 0
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if c4 == c6 {
		goto bb
	}
bc:
	a6 = S + 1
	if a4 != a6 {
		R = R + 4
		S = a6
		goto ba
	}
	goto ax
bb:
	a5 = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+S))))
	if c8&a5 != 0 {
		a7 = a5
		goto ay
	}
	goto bc
az:
	c9 = Fn21389(m, l0, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto aE
	}
	goto aA
aB:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = dd
	U = 0
bd:
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if dc == de {
		goto be
	}
bf:
	ba = U + 1
	if a8 != ba {
		T = T + 4
		U = ba
		goto bd
	}
	goto aC
be:
	a9 = 1
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+U))))
	if dg&a9 != 0 {
		bb = a9
		goto aD
	}
	goto bf
aF:
	dk = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if dk <= 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, _consts[82]))
	if 0 < dl {
		goto aG
	}
	goto j
I:
	dv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dv <= 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, _consts[82]))
	if 0 < dw {
		goto J
	}
	goto d
K:
	bg = bf
	bh = X
bg:
	bi = bh + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1856+bg&255))))
	if uint32(bj) < 12 {
		bg = bj
		bh = bi
		goto bg
	}
	p = bi
	goto L
O:
	if g != 0 {
		goto bh
	}
bi:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(bq)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = p
	if br&2 != 0 {
		goto bj
	}
	bs = 9357320
bk:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = bs
	if br&1 != 0 {
		goto bl
	}
	bt = 9357320
bm:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dI
	if bp&2 != 0 {
		goto bn
	}
	bu = 9357320
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	if bp&1 != 0 {
		goto bp
	}
	bv = 9357320
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	Fn21522(m, l0, 8427395, b+48)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto f
N:
	if g != 0 {
		goto br
	}
bs:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dF
	if bl&2 != 0 {
		goto bt
	}
	bm = 9357320
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	if bl&1 != 0 {
		goto bv
	}
	bn = 9357320
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn
	Fn21522(m, l0, 8427361, b+32)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto f
M:
	if g != 0 {
		goto bx
	}
by:
	dz = Fn21839(m, l0+1112)
	a = m.M
	dA = Fn21839(m, l0+1216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	Fn21522(m, l0, 9229258, b+16)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto f
bx:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dy <= 0 {
		goto f
	}
	goto by
br:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dC <= 0 {
		goto f
	}
	goto bs
bt:
	bm = 9020265
	goto bu
bv:
	bn = 9074952
	goto bw
bh:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dH <= 0 {
		goto f
	}
	goto bi
bj:
	bs = 9020265
	goto bk
bl:
	bt = 9074952
	goto bm
bn:
	bu = 9020265
	goto bo
bp:
	bv = 9074952
	goto bq
P:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dL <= 0 {
		goto f
	}
	goto Q
R:
	dO = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dO <= 0 {
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, _consts[83]))
	if 0 < dP {
		goto S
	}
	goto d
T:
	dT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if dT <= 0 {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, _consts[83]))
	if 0 < dU {
		goto U
	}
	goto e
W:
	dY = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dY <= 0 {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[83]))
	if 0 < dZ {
		goto X
	}
	goto h
	goto h
}
func Fn22118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bj, cR, au, bk, cS, cT, bl, cU, s, cV, av, t, cW, g, aw, bm int32
	var L, bn, ax, N, v, w, E, bo, bp, O, bq, ay, az, aA, aB, P int32
	var aC, br, cX, Q, cY, bs, e, aD, o, h, bt, bu, k, i, cZ, aE int32
	var R, bv, c0, aF, S, bw, c1, aG, T, bx, c2, by, aH, aI, bz, U int32
	var F, c3, aJ, V, c4, aK, W, c5, aL, X, c6, bA, aM, bB, Y, Z int32
	var x, y, z, c7, bC, bD, l, n, p, G, c8, aN, bE, aO, bF, A int32
	var B, aa, ab, ac, bG, ad, bH, ae, aP, aQ, af, aR, aS, bI, c9, r int32
	var ag, C, H, da, u, D, aT, bJ, aU, ah, ai, aj, bK, bL, db, ak int32
	var bM, dc, bN, dd, bO, de, aV, aW, aX, bP, al, df, dg, aY, bQ, c int32
	var dh, aZ, a0, di, bR, I, bS, dj, a1, dk, dl, a2, am, a3, dm, dn int32
	var do, a4, dp, dq, dr, b, bT, a5, a6, bU, ds, dt, bV, du, bW, dv int32
	var dw, dx, dy, dz, dA, dB, dC, J, bX, bY, dD, dE, a7, bZ, dF, dG int32
	var a8, b0, dH, dI, b1, b2, K, an, a9, dJ, dK, dL, ao, b3, b4, dM int32
	var dN, b5, dO, b6, b7, b8, dP, b9, ca, dQ, cb, cc, dR, cd, ce, dS int32
	var cf, cg, dT, ch, ci, dU, dV, dW, cj, dX, dY, ck, dZ, d0, cl, d1 int32
	var d2, cm, d3, cn, co, d4, cp, cq, d5, cr, cs, d6, ba, d7, ct, d8 int32
	var q, cu, d9, f, ap, cv, bb, ea, eb, ec, ed, ee, bc, aq, cw, bd int32
	var ef, eg, eh, ei, ej, be, ar, ek, cx, el, em, en, cy, eo, bf, ep int32
	var cz, eq, cA, cB, er, cC, es, bg, et, cD, eu, cE, cF, ev, bh, cG int32
	var ew, cH, ex, bi, ey, cI, ez, cJ, cK, eA, j, cL, eB, cM, eC, eD int32
	var cN, cO, eE, as, eF, eG, d, eH, cP, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, at int32
	var cQ, eR, eS int64
	bj = 0
	cR = m.G0
	au = cR - 16
	m.G0 = au
	bk = 2
	if l0 == bj {
		at = bk
		goto n
	}
	if l1 == 0 {
		at = bk
		goto n
	}
	cS = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(cS)
	Fn21755(m, l0, l1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bl = l0 + 4
	Fn21755(m, bl, l2)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cV != 0 {
		goto G
	}
	aZ = s
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = Fn28022(m, aZ)
	a = m.M
	if a0 != 0 {
		goto I
	}
	I = bj
J:
	bS = 1
	dj = *(*int32)(unsafe.Add(a, _consts[84]))
	a1 = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, bS, I+bS)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	if a1 == 0 {
		goto K
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I == 0 {
		goto s
	}
	a2 = a1
	am = dl
	a3 = I - 1
L:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if do == 0 {
		goto s
	}
	a4 = 1
	if a3 != 0 {
		a2 = a2 + a4
		am = am + a4
		a3 = a3 - a4
		goto L
	}
s:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(dp+I))) = uint8(dq)
t:
	dr = m.G0
	b = dr - 192
	m.G0 = b
	bT = l0 + 12
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(bT))) = a5
	*(*uint8)(unsafe.Add(a, uint32(b)+171)) = uint8(a5)
	a6 = b + 176
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 10240
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(a6))) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	bV = Fn22171(m, b+176, 8953744, b+160)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if bV != 0 {
		d = bV
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	switch bW - 3 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bW
	dB = Fn22171(m, b+176, 8954144, b+144)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	J = dB
o:
	if J != 0 {
		d = J
		goto c
	}
M:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	if bX&1 == 0 {
		goto Q
	}
	a7 = bX
R:
	if a7&2 == 0 {
		goto S
	}
	a8 = a7
T:
	if a8&4 != 0 {
		goto U
	}
	b1 = a8
V:
	b2 = 3
	if b1&b2 == b2 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = 0
	if an == K {
		goto W
	}
	if an == 0 {
		ao = a9
		goto q
	}
	if K == 0 {
		ao = a9
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(an)))
	dK = *(*int32)(unsafe.Add(a, uint32(K)))
	if dJ != dK {
		ao = a9
		goto q
	}
	dL = Fn21757(m, an, K)
	a = m.M
	ao = dL
q:
	b3 = ao
X:
	if b3 != 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dM
	b5 = Fn22171(m, b+176, 8431396, b+128)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if b5 != 0 {
		d = b5
		goto c
	}
p:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+77)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if b6|b7 != 0 {
		goto Y
	}
Z:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+76)))
	if b9 != 0 {
		goto aa
	}
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if cb != 0 {
		goto ac
	}
ad:
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if cd != 0 {
		goto ae
	}
af:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if cf != 0 {
		goto ag
	}
ah:
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if ch != 0 {
		goto ai
	}
aj:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	if dV&1 == 0 {
		goto u
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cj = Fn22152(m, b+176, 9137554, dW, b+171)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if cj != 0 {
		d = cj
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l3)))
	ck = Fn22152(m, b+176, 8738990, dY, b+171)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if ck != 0 {
		d = ck
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	cl = Fn22152(m, b+176, 9080841, d0, b+171)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if cl != 0 {
		d = cl
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cm = Fn22152(m, b+176, 8597713, d2, b+171)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if cm != 0 {
		d = cm
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	if cn != 0 {
		goto ak
	}
al:
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	if cp == 0 {
		goto u
	}
	cq = Fn22153(m, b+176, 8992758, cp)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if cq != 0 {
		d = cq
		goto c
	}
u:
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if cr != 0 {
		goto am
	}
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if ba == 0 {
		goto v
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if d7 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	ct = Fn22171(m, b+176, 8562576, b+16)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if ct != 0 {
		d = ct
		goto c
	}
v:
	q = b + 176
	cu = b + 171
	d9 = m.G0
	f = d9 - 128
	m.G0 = f
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ap == 0 {
		goto w
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cv == 0 {
		goto w
	}
	if cv != 47 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 9022840
	eb = Fn22171(m, q, 8562569, f - -64)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bc = eb
aq:
	if bc != 0 {
		j = bc
		goto d
	}
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if aq == 0 {
		goto x
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cw == 0 {
		goto x
	}
	if cw != 47 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 9013102
	eg = Fn22171(m, q, 8562569, f+32)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	be = eg
at:
	if be != 0 {
		j = be
		goto d
	}
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if ar == 0 {
		goto y
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if ek == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8992800
	cx = Fn22171(m, q, 9226961, f+16)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if cx != 0 {
		j = cx
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cy = Fn21929(m, f+96, em, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if cy != 0 {
		j = cy
		goto d
	}
	bf = 0
au:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f+96+bf))))
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	cz = Fn22171(m, q, 8421946, f)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if cz != 0 {
		j = cz
		goto d
	}
	cA = bf + 1
	if cA != 32 {
		bf = cA
		goto au
	}
y:
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cB == 0 {
		goto r
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if er == 0 {
		goto r
	}
	cC = Fn22170(m, q, 9227055)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if cC != 0 {
		j = cC
		goto d
	}
	bg = 0
av:
	et = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(et+bg))))
	if cD == 0 {
		goto r
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(eu)
	cE = 1
	cF = Fn22169(m, q, f+96, cE)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if cF == 0 {
		bg = bg + cE
		goto av
	}
	j = cF
d:
	m.G0 = f + 128
	if j != 0 {
		d = j
		goto c
	}
	cL = 2
	if l4 == 0 {
		d = cL
		goto c
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if eB == 0 {
		d = cL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	cM = Fn22171(m, b+176, 8562621, b)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if cM != 0 {
		d = cM
		goto c
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+171)))
	if eD != 0 {
		goto aw
	}
	cN = 9100302
ax:
	cO = Fn22171(m, b+176, cN, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if cO != 0 {
		d = cO
		goto c
	}
	as = b + 176
	eF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b+172))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bT))) = eG
	d = 0
c:
	Fn21972(m, b+176)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	m.G0 = b + 192
	if d != 0 {
		cP = d
		goto z
	}
	at = 0
n:
	m.G0 = au + 16
	return at
a:
	return 0
z:
	Fn21754(m, l0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn21754(m, bl)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eL = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[eL].(func(*base.Module, int32))(m, eK)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eO = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[eO].(func(*base.Module, int32))(m, eN)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(eQ)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	at = cP
	goto n
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto t
G:
	av = au + 12
	t = 0
	cW = m.G0
	g = cW - 16
	m.G0 = g
	switch t {
	case 0:
		goto az
	case 1:
		goto aA
	default:
		c = -1
	}
b:
	m.G0 = g + 16
	if c != 0 {
		goto ay
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = dh
	goto H
aA:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(g))) = cQ
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q == 0 {
		c = Q
		goto b
	}
	if Q == 58 {
		goto aB
	}
	bs = s
aC:
	e = bs
	aD = Q
	o = t
	h = t
aD:
	bt = 255
	bu = aD & bt
	k = o + g
	if uint32((aD-48)&bt) < 10 {
		goto A
	}
	i = 0
	switch bu - 46 {
	case 0:
		l = i
		n = e
		p = h
		goto e
	default:
		c = i
		goto b
	case 12:
		goto aE
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto A
	}
az:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aw)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bm == aw {
		c = aw
		goto b
	}
	L = bm
	bn = t
	ax = s + 1
	N = t
	v = g
	w = t
aF:
	if uint32((L-48)&255) <= 9 {
		goto aG
	}
	ay = 0
	if L&255 != 46 {
		c = ay
		goto b
	}
	if N == 0 {
		c = ay
		goto b
	}
	if w == 4 {
		c = ay
		goto b
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(az)
	aA = az
	aB = v + 1
	P = w
	aC = az
B:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if br != 0 {
		L = br
		bn = aA
		ax = ax + 1
		N = aC
		v = aB
		w = P
		goto aF
	}
	if P < 4 {
		c = 0
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cX
	c = 1
	goto b
aG:
	E = 0
	bo = bn & 255
	if base.B2i32(bo == E)&base.B2i32(N != E) != 0 {
		c = E
		goto b
	}
	bp = 255
	O = bo*10 + L&bp - 48
	if uint32(bp) < uint32(O) {
		c = E
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(O)
	if N != 0 {
		aA = O
		aB = v
		P = w
		aC = 1
		goto B
	}
	if 3 < w {
		c = E
		goto b
	}
	bq = 1
	aA = O
	aB = v
	P = w + bq
	aC = bq
	goto B
j:
	eR = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(av))) = eS
	c = 1
	goto b
g:
	c = 0
	goto b
aB:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cY != 58 {
		goto g
	}
	bs = s + 1
	goto aC
k:
	if D != 0 {
		goto aH
	}
	if u == 16 {
		goto j
	}
	goto g
aI:
	u = o
	D = o + g
	goto k
h:
	if 14 < uint32(o) {
		goto g
	}
	da = int32(uint32(C) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(C)
	u = o + 2
	D = H
	goto k
l:
	C = ag
	H = k
	goto h
e:
	if 12 < uint32(o) {
		c = l
		goto b
	}
	G = 0
	c8 = m.G0
	aN = c8 - 16
	*(*uint8)(unsafe.Add(a, uint32(aN)+12)) = uint8(G)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bE == G {
		r = G
		goto f
	}
	aO = n + 1
	bF = G
	A = G
	B = aN + 12
	aa = t
	ab = bE
aJ:
	if uint32((ab-48)&255) <= 9 {
		goto aK
	}
	ae = 0
	if aa == ae {
		r = ae
		goto f
	}
	if ab != 46 {
		r = ae
		goto f
	}
	if A == 4 {
		r = ae
		goto f
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(aP)
	aQ = aP
	af = A
	aR = B + 1
	aS = aP
C:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bI != 0 {
		aO = aO + 1
		bF = aQ
		A = af
		B = aR
		aa = aS
		ab = bI
		goto aJ
	}
	if af < 4 {
		r = 0
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = c9
	r = 1
f:
	if r == 0 {
		c = l
		goto b
	}
	u = o + 4
	D = p
	goto k
aL:
	if bB != 46 {
		c = i
		goto b
	}
	l = i
	n = F
	p = k
	goto e
i:
	if 14 < uint32(o) {
		goto g
	}
	c7 = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(x)
	bC = o + 2
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bD != 0 {
		e = y
		aD = bD
		o = bC
		h = z
		goto aD
	}
	u = bC
	D = z
	goto k
aE:
	if h != 0 {
		c = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if U == 0 {
		goto aI
	}
	F = e + 1
	if uint32((U-48)&255) < 10 {
		goto D
	}
	switch U&255 - 46 {
	case 0:
		l = i
		n = F
		p = k
		goto e
	default:
		c = i
		goto b
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto D
	}
A:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[88]))))
	aE = cZ & 15
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if R == 0 {
		C = aE
		H = h
		goto h
	}
	if uint32((R-48)&255) < 10 {
		goto aM
	}
	bv = 0
	switch R&255 - 46 {
	case 0:
		l = bv
		n = e
		p = h
		goto e
	default:
		c = bv
		goto b
	case 12:
		x = aE
		y = e + 2
		z = h
		goto i
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
aM:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[88]))))
	aF = c0&15 | aE<<4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if S == 0 {
		C = aF
		H = h
		goto h
	}
	if uint32((S-48)&255) < 10 {
		goto aN
	}
	bw = 0
	switch S&255 - 46 {
	case 0:
		l = bw
		n = e
		p = h
		goto e
	default:
		c = bw
		goto b
	case 12:
		x = aF
		y = e + 3
		z = h
		goto i
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
aN:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[88]))))
	aG = c1&15 | aF<<4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if T == 0 {
		C = aG
		H = h
		goto h
	}
	if uint32((T-48)&255) < 10 {
		goto aO
	}
	bx = 0
	switch T&255 - 46 {
	case 0:
		l = bx
		n = e
		p = h
		goto e
	default:
		c = bx
		goto b
	case 12:
		x = aG
		y = e + 4
		z = h
		goto i
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
aO:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[88]))))
	by = c2&15 | aG<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aH == 0 {
		C = by
		H = h
		goto h
	}
	aI = 0
	if uint32((aH-48)&255) < 10 {
		c = aI
		goto b
	}
	bz = aH & 255
	if bz == 58 {
		goto aP
	}
	if bz == 46 {
		l = aI
		n = e
		p = h
		goto e
	}
	c = aI
	goto b
aP:
	x = by
	y = e + 5
	z = h
	goto i
D:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[88]))))
	aJ = c3 & 15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if V == 0 {
		ag = aJ
		goto l
	}
	if uint32((V-48)&255) < 10 {
		goto E
	}
	switch V&255 - 46 {
	case 0:
		l = i
		n = F
		p = k
		goto e
	default:
		c = i
		goto b
	case 12:
		goto aQ
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto E
	}
m:
	x = Y
	y = Z
	z = k
	goto i
aQ:
	Y = aJ
	Z = e + 3
	goto m
E:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[88]))))
	aK = c4&15 | aJ<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if W == 0 {
		ag = aK
		goto l
	}
	if uint32((W-48)&255) < 10 {
		goto aR
	}
	switch W&255 - 46 {
	case 0:
		l = i
		n = F
		p = k
		goto e
	default:
		c = i
		goto b
	case 12:
		goto aS
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
aR:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[88]))))
	aL = c5&15 | aK<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if X == 0 {
		ag = aL
		goto l
	}
	if uint32((X-48)&255) < 10 {
		goto F
	}
	switch X&255 - 46 {
	case 0:
		l = i
		n = F
		p = k
		goto e
	default:
		c = i
		goto b
	case 12:
		goto aT
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto F
	}
aS:
	Y = aK
	Z = e + 4
	goto m
F:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[88]))))
	bA = c6&15 | aL<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aM == 0 {
		ag = bA
		goto l
	}
	if uint32((aM-48)&255) < 10 {
		c = i
		goto b
	}
	bB = aM & 255
	if bB != 58 {
		goto aL
	}
	Y = bA
	Z = e + 6
	goto m
aT:
	Y = aL
	Z = e + 5
	goto m
aK:
	ac = 0
	bG = bF & 255
	if aa&base.B2i32(bG == ac) != 0 {
		r = ac
		goto f
	}
	ad = ab + bG*10 - 48
	if 255 < uint32(ad) {
		r = ac
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ad)
	if aa != 0 {
		aQ = ad
		af = A
		aR = B
		aS = 1
		goto C
	}
	if 3 < A {
		r = ac
		goto f
	}
	bH = 1
	aQ = ad
	af = A + bH
	aR = B
	aS = bH
	goto C
aH:
	if u == 16 {
		goto g
	}
	aT = u + g - D
	if aT <= 0 {
		goto j
	}
	bJ = aT & 3
	aU = u + g
	if uint32(D-aU) <= 4294967292 {
		goto aU
	}
	aW = 1
aV:
	aX = g - aW + 16
	bP = bJ
	al = aU - aW
aW:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(df)
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(dg)
	aY = 1
	bQ = bP - aY
	if bQ != 0 {
		aX = aX - aY
		bP = bQ
		al = al - aY
		goto aW
	}
	goto j
aU:
	ah = -1
aX:
	ai = ah + g
	aj = ah + (aU - 4)
	bK = 4
	bL = aj + bK
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(ai+16))) = uint8(db)
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(ak)
	bM = aj + 3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(ai+15))) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(ak)
	bN = aj + 2
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	*(*uint8)(unsafe.Add(a, uint32(ai+14))) = uint8(dd)
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(ak)
	bO = aj + 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	*(*uint8)(unsafe.Add(a, uint32(ai+13))) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(ak)
	aV = ah - bK
	if aT&2147483644+aV != -1 {
		ah = aV
		goto aX
	}
	if bJ == 0 {
		goto j
	}
	aW = 0 - aV
	goto aV
I:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a0+aZ-1))))
	bR = a0 - base.B2i32(di == 46)
	if 65534 < uint32(bR) {
		goto t
	}
	I = bR
	goto J
K:
	cP = 27
	goto z
P:
	dz = Fn22170(m, b+176, 9014392)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	J = dz
	goto o
O:
	dx = Fn22170(m, b+176, 9128042)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	J = dx
	goto o
N:
	dv = Fn22170(m, b+176, 9067323)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	J = dv
	goto o
Q:
	bY = Fn22170(m, b+176, 9061812)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bY != 0 {
		d = bY
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	a7 = dE
	goto R
S:
	bZ = Fn22170(m, b+176, 9020724)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if bZ != 0 {
		d = bZ
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	a8 = dG
	goto T
U:
	b0 = Fn22170(m, b+176, 9038620)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if b0 != 0 {
		d = b0
		goto c
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+78)))
	b1 = dI
	goto V
W:
	b3 = 1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = int32(uint32(b7) >> 16)
	b8 = Fn22171(m, b+176, 8431382, b+112)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if b8 != 0 {
		d = b8
		goto c
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = Fn22171(m, b+176, 8422252, b+96)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if ca != 0 {
		d = ca
		goto c
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = Fn22171(m, b+176, 8562610, b+80)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if cc != 0 {
		d = cc
		goto c
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = Fn22171(m, b+176, 8562630, b - -64)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if ce != 0 {
		d = ce
		goto c
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = Fn22171(m, b+176, 8562599, b+48)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if cg != 0 {
		d = cg
		goto c
	}
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = Fn22171(m, b+176, 8562587, b+32)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if ci != 0 {
		d = ci
		goto c
	}
	goto aj
ak:
	co = Fn22153(m, b+176, 8992769, cn)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if co != 0 {
		d = co
		goto c
	}
	goto al
am:
	cs = Fn22153(m, b+176, 8992749, cr)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if cs != 0 {
		d = cs
		goto c
	}
	goto an
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 9022840
	ed = Fn22171(m, q, 8562569, f+80)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn28045(m, bb)
	a = m.M
	bc = ed
	goto aq
ao:
	bb = Fn27831(m, ap)
	a = m.M
	if bb != 0 {
		goto aY
	}
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ea)
	goto ap
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 9013102
	ei = Fn22171(m, q, 8562569, f+48)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn28045(m, bd)
	a = m.M
	be = ei
	goto at
ar:
	bd = Fn27831(m, aq)
	a = m.M
	if bd != 0 {
		goto aZ
	}
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ef)
	goto as
r:
	bh = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if cG == bh {
		j = bh
		goto d
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if ew == 0 {
		j = bh
		goto d
	}
	cH = Fn22170(m, q, 9227050)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if cH != 0 {
		j = cH
		goto d
	}
	bi = 0
a0:
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ey+bi))))
	if cI == 0 {
		goto a1
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(ez)
	cJ = 1
	cK = Fn22169(m, q, f+96, cJ)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if cK == 0 {
		bi = bi + cJ
		goto a0
	}
	j = cK
	goto d
a1:
	j = 0
	goto d
aw:
	cN = 9086154
	goto ax
}
func Fn22762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bS, bT, bU, bV, A, f, n, p, bW, q, b, c, bX, bY, B, bZ int32
	var b0, C, h, D, i, E, b1, r, b2, s, F, b3, b4, G, b5, b6 int32
	var H, I, j, J, k, K, L, g, N, b7, b8, O, b9, ca, P, Q int32
	var R, cb, cc, S, cd, ce, T, cf, cg, U, V, W, X, Y, Z, aa int32
	var ab, ch, ci, ac, cj, ck, ad, ae, af, cl, cm, ag, cn, co, ah, cp int32
	var cq, ai, aj, ak, al, am, an, cr, cs, ao, ct, cu, ap, aq, ar, cv int32
	var cw, as, cx, cy, at, cz, cA, au, av, aw, ax, ay, az, aA, cB, cC int32
	var aB, cD, cE, aC, aD, aE, cF, cG, aF, cH, cI, aG, aH, cJ, cK, aI int32
	var aJ, aK, aL, t, u, aM, aN, aO, aP, d, e, cL, cM, l, aQ, aR int32
	var cN, cO, o, cP, cQ, v, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, cR, cS, bd, be, cT int32
	var cU, cV, cW, w, z, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var cX, cY, bq, br, cZ, c0, c1, c2, x, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, c3, c4, bD, bE, c5, c6, c7, c8, y, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, c9, da, bQ, bR, db, dc, dd int32
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+124))
	if bU == 8 {
		bV = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if bV == 12 {
			A = 16
		} else {
			A = 1
		}
		f = A
	} else {
		f = 1
	}
	n = 1
	p = l4 << (uint(n) % 32)
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = p + bW
	b = bS + 4096
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(l2)+54)))
	B = bX * (f * bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+22)))
	C = bZ * (f * b0)
	h = 6810
	D = (B + C) * h
	i = 4209
	E = D + C*i
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = f << 13
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+6)))
	s = 2048
	F = b1*(r*b2) | s
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+38)))
	G = b3 * (f * b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+70)))
	H = b5 * (f * b6)
	I = G - H
	j = 2896
	J = F + I*j
	k = 6476
	K = (G + H) * k
	L = J + K
	g = 12
	N = (E + L) >> (uint(g) % 32)
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+50)))
	O = b7 * (f * b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(l2)+18)))
	P = b9 * (f * ca)
	Q = (O + P) * h
	R = Q + P*i
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	S = cb*(r*cc) | s
	cd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ce = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	T = cd * (f * ce)
	cf = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(l2)+66)))
	U = cf * (f * cg)
	V = T - U
	W = S + V*j
	X = (T + U) * k
	Y = W + X
	Z = (R + Y) >> (uint(g) % 32)
	aa = (N + Z) * h
	ab = aa + Z*i
	ch = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(l2)+52)))
	ac = ch * (f * ci)
	cj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	ad = cj * (f * ck)
	ae = (ac + ad) * h
	af = ae + ad*i
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	ag = cl*(r*cm) | s
	cn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	co = int32(*(*int16)(unsafe.Add(a, uint32(l2)+36)))
	ah = cn * (f * co)
	cp = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(l2)+68)))
	ai = cp * (f * cq)
	aj = ah - ai
	ak = ag + aj*j
	al = (ah + ai) * k
	am = ak + al
	an = (af + am) >> (uint(g) % 32)
	cr = *(*int32)(unsafe.Add(a, uint32(c)+112))
	cs = int32(*(*int16)(unsafe.Add(a, uint32(l2)+56)))
	ao = cr * (f * cs)
	ct = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(l2)+24)))
	ap = ct * (f * cu)
	aq = (ao + ap) * h
	ar = aq + ap*i
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	as = cv*(r*cw) | s
	cx = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cy = int32(*(*int16)(unsafe.Add(a, uint32(l2)+40)))
	at = cx * (f * cy)
	cz = *(*int32)(unsafe.Add(a, uint32(c)+144))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(l2)+72)))
	au = cz * (f * cA)
	av = at - au
	aw = as + av*j
	ax = (at + au) * k
	ay = aw + ax
	az = (ar + ay) >> (uint(g) % 32)
	aA = an - az
	cB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(l2)+48)))
	aB = cB * (f * cC)
	cD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(l2)+16)))
	aC = cD * (f * cE)
	aD = (aB + aC) * h
	aE = aD + aC*i
	cF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	aF = cF * (f * cG)
	cH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(l2)+64)))
	aG = cH * (f * cI)
	aH = aF - aG
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	aI = cJ*(r*cK) | s
	aJ = aH*j + aI
	aK = (aG + aF) * k
	aL = aJ + aK
	t = -8192
	u = 65536
	aM = (aE+aL)<<(uint(n)%32)&t + u
	aN = aA*j + aM
	aO = (an + az) * k
	aP = aN + aO
	d = 16
	e = 32766
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(ab+aP)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(cL)
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(aP-ab)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(cM)
	l = -17828
	aQ = aa + N*l
	aR = aN - aO
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(aQ+aR)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(cN)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(aR-aQ)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(cO)
	o = 2147472064
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(aA*o+aM)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v = cQ + p
	aS = D + B*l
	aT = J - K
	aU = (aS + aT) >> (uint(g) % 32)
	aV = Q + O*l
	aW = W - X
	aX = (aV + aW) >> (uint(g) % 32)
	aY = (aU + aX) * h
	aZ = aY + aX*i
	a0 = ae + ac*l
	a1 = ak - al
	a2 = (a0 + a1) >> (uint(g) % 32)
	a3 = aq + ao*l
	a4 = aw - ax
	a5 = (a3 + a4) >> (uint(g) % 32)
	a6 = a2 - a5
	a7 = aD + aB*l
	a8 = aJ - aK
	a9 = (a7+a8)<<(uint(n)%32)&t + u
	ba = a6*j + a9
	bb = (a2 + a5) * k
	bc = ba + bb
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(aZ+bc)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cR)
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bc-aZ)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(cS)
	bd = aY + aU*l
	be = ba - bb
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bd+be)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(cT)
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(be-bd)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(cU)
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(a6*o+a9)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = cW + p
	z = -11584
	bf = (I*z + F) >> (uint(g) % 32)
	bg = (V*z + S) >> (uint(g) % 32)
	bh = (bf + bg) * h
	bi = bh + bg*i
	bj = (aH*o+aI)<<(uint(n)%32)&t + u
	bk = (aj*z + ag) >> (uint(g) % 32)
	bl = (av*z + as) >> (uint(g) % 32)
	bm = bk - bl
	bn = bj + bm*j
	bo = (bl + bk) * k
	bp = bn + bo
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bi+bp)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cX)
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bp-bi)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(cY)
	bq = bh + bf*l
	br = bn - bo
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bq+br)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(cZ)
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(br-bq)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(c0)
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bm*o+bj)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	x = c2 + p
	bs = (aT - aS) >> (uint(g) % 32)
	bt = (aW - aV) >> (uint(g) % 32)
	bu = (bs + bt) * h
	bv = bu + bt*i
	bw = (a8-a7)<<(uint(n)%32)&t + u
	bx = (a1 - a0) >> (uint(g) % 32)
	by = (a4 - a3) >> (uint(g) % 32)
	bz = bx - by
	bA = bw + bz*j
	bB = (by + bx) * k
	bC = bA + bB
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bv+bC)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(c3)
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bC-bv)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(c4)
	bD = bu + bs*l
	bE = bA - bB
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bD+bE)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(c5)
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bE-bD)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(c6)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bz*o+bw)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	y = c8 + p
	bF = (L - E) >> (uint(g) % 32)
	bG = (Y - R) >> (uint(g) % 32)
	bH = (bF + bG) * h
	bI = bH + bG*i
	bJ = (aL-aE)<<(uint(n)%32)&t + u
	bK = (am - af) >> (uint(g) % 32)
	bL = (ay - ar) >> (uint(g) % 32)
	bM = bK - bL
	bN = bJ + bM*j
	bO = (bL + bK) * k
	bP = bN + bO
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bI+bP)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(c9)
	da = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bP-bI)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(y)+8)) = uint16(da)
	bQ = bH + bF*l
	bR = bN - bO
	db = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bQ+bR)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(db)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bR-bQ)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(dc)
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(bM*o+bJ)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(dd)
	return
}
func Fn24041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ck, c, L, cl, aZ, ac, a0, a1, b, ad, cm, a2, a3, cn, co int32
	var cp, cq, ae, a4, a5, af, f, i, o, e, j, g, l, N, E, cr int32
	var ag, a6, cs, a7, ah, ct, cu, O, a8, d, cv, a9, cw, cx, cy, P int32
	var cz, ba, cA, cB, bb, cC, cD, cE, Q, bc, bd, be, F, bf, ai, bg int32
	var cF, bh, aj, ak, R, cG, al, bi, cH, cI, am, cJ, bj, bk, bl, cK int32
	var cL, S, bm, an, bn, cM, bo, bp, cN, cO, cP, cQ, cR, bq, T, br int32
	var cS, cT, cU, bs, cV, cW, ao, bt, cX, bu, bv, cY, cZ, U, A, bw int32
	var c0, bx, c1, c2, by, c3, ap, bz, bA, bB, aq, c4, c5, c6, c7, bC int32
	var c8, c9, ar, da, bD, bE, db, dc, G, V, dd, de, df, dg, dh, di int32
	var bF, bG, bH, dj, dk, dl, dm, B, w, h, dn, do, dp, dq, dr, ds int32
	var dt, du, bI, bJ, bK, dv, dw, dx, dy, W, dz, as, bL, dA, dB, X int32
	var dC, Y, at, au, bM, dD, dE, dF, bN, bO, dG, bP, bQ, dH, dI, bR int32
	var bS, dJ, bT, av, bU, aw, ax, ay, az, aA, aB, dK, dL, p, x, q int32
	var r, s, t, u, v, bV, z, H, C, n, aC, I, aD, aE, bW, dM int32
	var dN, dO, Z, dP, bX, aF, bY, bZ, aG, dQ, aH, dR, dS, dT, dU, dV int32
	var dW, dX, dY, aI, aa, aJ, dZ, b0, aK, d0, b1, d1, aL, b2, aM, aN int32
	var aO, d2, d3, b3, b4, d4, aP, d5, y, b5, d6, d7, d8, aQ, b6, b7 int32
	var d9, aR, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, b8, el, em int32
	var aS, ab, b9, en, D, aT, aU, eo, J, ep, ca, cb, eq, aV, er, es int32
	var et, eu, ev, ew, ex, ey, aW, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, cc, eJ, eK, eL, eM, eN, eO, cd int32
	var K, eP, ce, cf, cg, ch, ci, cj, aX, aY int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cY, db, dj, dl, dv, dx, dY, eh, eC, eJ, eL, eN
	k = 0
	ck = m.G0
	c = ck - 256
	m.G0 = c
	L = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cl != L {
		ac = L
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if aZ&64 != 0 {
		ac = L
		goto n
	}
	ac = int32(uint32(aZ&128) >> 7)
n:
	if ac != 0 {
		goto I
	}
	a0 = L
J:
	if a0 != 0 {
		goto K
	}
	cd = k
L:
	m.G0 = c + 256
	return cd & 1
I:
	a0 = l3
	goto J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = c + 192
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ad)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910404
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cm)
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(a2)
	a3 = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a3
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a3
	Fn26696(m, c+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn26696(m, c - -64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cp-cq <= 0 {
		goto M
	}
	a4 = l0 + 12
	a5 = l0 + 76
	af = -1
	f = af
	i = af
	o = af
	e = k
	j = k
	g = k
	l = k
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if ag < 0 {
		goto O
	}
	a6 = ag >> 5
P:
	if uint32(a6) <= uint32(N) {
		O = 65535
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if ag&2 != 0 {
		goto Q
	}
	a7 = cs
R:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1+a7))))
	if ah&64512 != 55296 {
		O = ah
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ct <= N+1 {
		O = ah
		goto i
	}
	cu = Fn26731(m, E, N)
	a = m.M
	d = cu
S:
	if uint32(d) <= 55295 {
		goto T
	}
	if uint32(d) <= 65535 {
		goto U
	}
	if 1114111 < uint32(d) {
		P = 4756
		goto j
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[89]))))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cx<<1)+uint32(_consts[90]))))
	P = d&31 + cy<<2
j:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[90]))))
	if cz&31 == 9 {
		goto V
	}
W:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if cF == 0 {
		goto X
	}
	bh = 0
	aj = bh
	ak = 8
	R = bh
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	al = cG + ak
	bi = al - 4
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if uint32(cH) < 32 {
		S = R
		goto o
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	am = Fn24748(m, l1, al-8, cI)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(bi))))
	if bj < 0 {
		goto Z
	}
	bk = bj >> 5
aa:
	if am == bk {
		goto ab
	}
	bl = 1
	if R&bl != 0 {
		S = bl
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = base.B2i32(cK-cL == am)
o:
	bm = aj + 1
	if bm != 10 {
		aj = bm
		ak = ak - -64
		R = S
		goto Y
	}
	T = S
p:
	br = 0
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if cS&1 == br {
		goto q
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if uint32(cT) < 32 {
		goto q
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bs = Fn24748(m, l1, a5, cU)
	a = m.M
	if T&1 == 0 {
		goto ac
	}
	ao = 1
ad:
	bt = 0
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(l0)+80)))
	if bu < bt {
		goto ae
	}
	bv = bu >> 5
af:
	if bs != bv {
		U = ao
		A = bt
		goto r
	}
	cY = Fn26720(m, c - -64, a5)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	U = ao
	A = 1
r:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if bw&1 != 0 {
		goto ag
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bx = Fn24748(m, l1, c+128, c0)
	a = m.M
	if U&1 == 0 {
		goto ah
	}
	by = 1
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if ap < 0 {
		goto aj
	}
	bz = ap >> 5
ak:
	bA = ap
	bB = base.B2i32(bx == bz)
	aq = by
al:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if c4 != 0 {
		goto d
	}
	if bA&1 == 0 {
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if c5&1 == 0 {
		goto d
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if uint32(c6) < 32 {
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bC = Fn24748(m, l1, a4, c7)
	a = m.M
	if aq&1 == 0 {
		goto am
	}
	ar = 1
an:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if bD < 0 {
		goto ao
	}
	bE = bD >> 5
ap:
	if bC != bE {
		G = ar
		goto s
	}
	db = Fn26720(m, c+128, a4)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	B = 1
	w = A
	h = ar
e:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dn != 0 {
		goto f
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if do&1 == 0 {
		goto f
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if dp&1 == 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	dr = Fn26618(m, dq, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto f
	}
	dt = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	if uint32(d) <= 65535 {
		goto aq
	}
	if 1114111 < uint32(d) {
		goto ar
	}
	du = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(du)
	bI = d&1023 | -9216
	bJ = 8
	bK = 66
as:
	*(*uint16)(unsafe.Add(a, uint32(c+bJ))) = uint16(bI)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bK)
ar:
	dv = Fn26722(m, c+128, c)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = Fn26714(m, c)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	W = 1
at:
	if w != 0 {
		goto au
	}
av:
	if W&base.B2i32(g == 2) != 0 {
		goto aw
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if as == 1 {
		goto ax
	}
	Y = 1
	at = base.B2i32(f != Y) | base.B2i32(i != Y)
	au = base.B2i32(e != Y) | base.B2i32(g != Y)
t:
	if au|(w^1) != 0 {
		goto ay
	}
	bM = 0
az:
	if bM == 0 {
		goto aA
	}
	if as == 0 {
		goto k
	}
	if e != 0 {
		goto k
	}
	if g != 1 {
		goto k
	}
	p = f
	x = h
	q = i
	r = o
	s = 0
	t = j
	u = 1
	v = l
b:
	if u == 2 {
		goto u
	}
	if s != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	bV = 1
	z = bV
	H = 0
	C = p
	n = bV
	aC = -1
	I = q
	aD = r
	aE = v
v:
	bW = 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dM == bW {
		goto aB
	}
	bY = 1
	if base.B2i32(z == bY)&base.B2i32(H == bY) == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	if C == -1 {
		y = n
		goto c
	}
	bZ = n
	aG = C ^ -1
aD:
	dQ = m.G0
	aH = dQ - 16
	m.G0 = aH
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dR == 0 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dT = Fn25788(m, dS, aG, c+200)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dV = Fn25788(m, dU, aG, c+224)
	a = m.M
	if (dT|dV)&255 != 0 {
		goto w
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = Fn25788(m, dW, dX, aH+12)
	a = m.M
w:
	m.G0 = aH + 16
	aI = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa < aI {
		goto aE
	}
aF:
	y = bZ
c:
	b5 = 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d6 != b5 {
		goto aG
	}
	if y&1 != 0 {
		aQ = b5
		goto x
	}
aH:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = base.B2i32(d7-d8 == 0)
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1
	cc = aQ
aI:
	eJ = Fn26714(m, c - -64)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = Fn26714(m, c+128)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = Fn23597(m, b)
	a = m.M
	eO = m.ExcPending
	if eO == 0 {
		cd = cc
		goto L
	}
a:
	return 0
M:
	ae = -1
	p = ae
	x = k
	q = ae
	r = ae
	s = k
	t = k
	u = k
	v = k
	goto b
aJ:
	p = av
	x = bU
	q = aw
	r = ax
	s = aB
	t = ay
	u = az
	v = aA
	goto b
y:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < dK-dL {
		f = av
		i = aw
		o = ax
		e = aB
		j = ay
		g = az
		l = aA
		goto N
	}
	goto aJ
z:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cN == 1 {
		goto aK
	}
aL:
	Fn23639(m, b, base.I32_extend8_s(bo), 0, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	bq = 1
	av = f
	bU = bp
	aw = i
	ax = o
	ay = j
	az = g
	aA = l + (cR^-1)&bq
	aB = e + bq
	goto y
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cM + am
	bo = aj
	bp = R
	goto z
aM:
	an = 0
	bn = base.I32_extend8_s(ai)
	if bn < an {
		T = an
		goto p
	}
	bo = bn
	bp = an
	goto z
i:
	if O&63488 == 55296 {
		goto aN
	}
	a8 = O
aO:
	d = a8
	goto S
O:
	a6 = cr
	goto P
Q:
	a7 = E + 6
	goto R
aN:
	a8 = -1
	goto aO
T:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[90]))))
	P = d&31 + cv<<2
	goto j
U:
	if uint32(d) < 56320 {
		goto aP
	}
	a9 = 0
aQ:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+a9)+uint32(_consts[90]))))
	P = d&31 + cw<<2
	goto j
aP:
	a9 = 640
	goto aQ
V:
	if uint32(d) < 65536 {
		goto aR
	}
	ba = 2
aS:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cA + ba
	if uint32(d) <= 55295 {
		goto aT
	}
	if uint32(d) <= 65535 {
		goto aU
	}
	if 1114111 < uint32(d) {
		Q = 4756
		goto l
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[89]))))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cD<<1)+uint32(_consts[90]))))
	Q = d&31 + cE<<2
l:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[90]))))
	if 703 < uint32(bc) {
		goto A
	}
	bd = int32(uint32(bc) >> 6)
	if bd == 0 {
		goto A
	}
	F = bd - 1
g:
	bf = base.I32_extend8_s(F)
	if 10 <= bf {
		goto aV
	}
	ai = bf
aW:
	bg = 255
	if ai&bg != bg {
		goto aM
	}
	goto W
aR:
	ba = 1
	goto aS
A:
	if uint32(d-97) <= 25 {
		F = d - 87
		goto g
	}
	if uint32(d-65) <= 25 {
		F = d - 55
		goto g
	}
	if uint32(d-65345) <= 25 {
		F = d - 55
		goto g
	}
	if 26 <= uint32(d-65313) {
		goto aX
	}
	be = d - 23
aY:
	F = be
	goto g
aT:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[90]))))
	Q = d&31 + cB<<2
	goto l
aU:
	if uint32(d) < 56320 {
		goto aZ
	}
	bb = 0
a0:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bb)+uint32(_consts[90]))))
	Q = d&31 + cC<<2
	goto l
aZ:
	bb = 640
	goto a0
aX:
	be = -1
	goto aY
aV:
	ai = -1
	goto aW
X:
	T = 0
	goto p
Z:
	bk = cJ
	goto aa
aK:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cO)
	Fn23601(m, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aL
q:
	U = T
	A = 0
	goto r
ac:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = base.B2i32(cV-cW == bs)
	goto ad
ae:
	bv = cX
	goto af
ag:
	bA = bw
	bB = br
	aq = U
	goto al
ah:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = base.B2i32(c1-c2 == bx)
	goto ai
aj:
	bz = c3
	goto ak
s:
	if bB != 0 {
		B = 1
		w = A
		h = G
		goto e
	}
	V = 0
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if dd&1 == V {
		B = V
		w = A
		h = G
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	df = Fn26618(m, de, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		B = V
		w = A
		h = G
		goto e
	}
	dh = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	if uint32(d) <= 65535 {
		goto a1
	}
	if 1114111 < uint32(d) {
		goto a2
	}
	di = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(di)
	bF = d&1023 | -9216
	bG = 8
	bH = 66
a3:
	*(*uint16)(unsafe.Add(a, uint32(c+bG))) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bH)
a2:
	dj = Fn26722(m, c - -64, c)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn26714(m, c)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	B = V
	w = 1
	h = G
	goto e
d:
	G = aq
	goto s
am:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = base.B2i32(c8-c9 == bC)
	goto an
ao:
	bE = da
	goto ap
a1:
	bF = d
	bG = 6
	bH = 34
	goto a3
f:
	if B|w != 1 {
		p = f
		x = h
		q = i
		r = o
		s = e
		t = j
		u = g
		v = l
		goto b
	}
	W = B
	goto at
aq:
	bI = d
	bJ = 6
	bK = 34
	goto as
au:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if dz != 0 {
		p = f
		x = h
		q = i
		r = o
		s = e
		t = j
		u = g
		v = l
		goto b
	}
	goto av
aw:
	z = f
	H = i
	C = e
	n = h
	aC = o
	I = 2
	aD = j
	aE = l
	goto v
ax:
	bL = 1
	switch i {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
		X = bL
	}
B:
	if g != 1 {
		at = X
		au = bL
		goto t
	}
	dC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	at = X
	au = base.B2i32(e == dC)
	goto t
a5:
	dB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	X = base.B2i32(f == dB)
	goto B
a4:
	dA = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	X = base.B2i32(f != 0) & base.B2i32(f <= dA)
	goto B
ay:
	bM = at
	goto az
aA:
	if W&base.B2i32(e == 0) != 0 {
		p = f
		x = h
		q = i
		r = o
		s = e
		t = j
		u = g
		v = l
		goto b
	}
	if as == 0 {
		p = f
		x = h
		q = i
		r = o
		s = e
		t = j
		u = g
		v = l
		goto b
	}
	Fn23601(m, b)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dE)
	p = f
	x = h
	q = i
	r = o
	s = e
	t = j
	u = g
	v = l
	goto b
k:
	if e != 0 {
		goto a6
	}
	bN = j
a7:
	if w != 0 {
		goto a8
	}
	bO = g
a9:
	if W != 0 {
		goto ba
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if bR < 0 {
		goto bb
	}
	bS = bR >> 5
bc:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dJ + bS
	bT = 2
bd:
	av = e
	bU = h
	aw = bO
	ax = j
	ay = bN
	az = bT
	aA = l
	aB = 0
	goto y
a6:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = dF
	goto a7
a8:
	bO = -1
	goto a9
ba:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if bP < 0 {
		goto be
	}
	bQ = bP >> 5
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dH + bQ
	bT = 1
	goto bd
be:
	bQ = dG
	goto bf
bb:
	bS = dI
	goto bc
u:
	z = p
	H = q
	C = s
	n = x
	aC = r
	I = u
	aD = t
	aE = v
	goto v
aG:
	b6 = 0
	b7 = b6 - aE
	d9 = m.G0
	aR = d9 - 16
	m.G0 = aR
	ea = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ea == b6 {
		goto C
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ec = Fn25788(m, eb, b7, c+200)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ee = Fn25788(m, ed, b7, c+224)
	a = m.M
	if (ec|ee)&255 != 0 {
		goto C
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eh = Fn25788(m, ef, eg, aR+12)
	a = m.M
C:
	m.G0 = aR + 16
	if l3 == 0 {
		goto D
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a1 == ei {
		goto D
	}
	ej = Fn23636(m, b, 0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto E
	}
	ce = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b)+8))
	em = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aS = el + em
	ab = b8 + aS - 1
	if 0 <= ab {
		goto bg
	}
	aX = ce
bh:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ep&1 != 0 {
		goto bi
	}
	aY = aX
bj:
	if 2147483647 < aY {
		goto E
	}
	ca = base.I32_wrap_i64(aY) * l3
	cb = 0
	eq = m.G0
	aV = eq - 16
	m.G0 = aV
	er = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if er == cb {
		goto bk
	}
	es = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	et = Fn25788(m, es, ca, l2+8)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ev = Fn25788(m, eu, ca, l2+32)
	a = m.M
	if (et|ev)&255 != 0 {
		aW = 1
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ey = Fn25788(m, ew, ex, aV+12)
	a = m.M
	aW = base.B2i32(ey != 0)
F:
	m.G0 = aV + 16
	if aW == 0 {
		goto m
	}
E:
	if l3 == -1 {
		goto bl
	}
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = eB | 128
m:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if eE&1 == 0 {
		goto bm
	}
bn:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = base.B2i32(eH-eI == 0) | y
	goto aI
aB:
	switch H {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
		Z = bW
	}
G:
	if I == 1 {
		goto bq
	}
	bX = Z
br:
	if I == 2 {
		y = n
		goto c
	}
	if bX != 0 {
		y = n
		goto c
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aF)
	if n&aF == 0 {
		goto aH
	}
	aQ = aF
	goto x
bp:
	dO = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	Z = base.B2i32(z == dO)
	goto G
bo:
	dN = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	Z = base.B2i32(z != 0) & base.B2i32(z <= dN)
	goto G
bq:
	dP = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	bX = Z & base.B2i32(C == dP)
	goto br
aC:
	if z|H == 0 {
		y = n
		goto c
	}
	if C != 1 {
		y = n
		goto c
	}
	if I != 1 {
		y = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aD
	bZ = 1
	aG = -1
	goto aD
aE:
	aJ = 0 - aa
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dZ == 1 {
		goto bs
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = int64(uint64(eP) >> (uint(base.I64_extend_i32_u(aJ<<2)) % 64))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = d4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP + aa
	Fn23606(m, b)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto aF
bs:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aJ < b0 {
		goto bt
	}
	aM = b0
	aN = aI
bu:
	if aM <= aN {
		aP = aM
		goto H
	}
	aO = aN
bv:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d2+aO))) = uint8(d3)
	b3 = aO + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b3 < b4 {
		aO = b3
		goto bv
	}
	aP = b4
	goto H
bt:
	aK = aI
bw:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b1 = d0 + aK
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(d1)
	aL = aK + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL < b2+aa {
		aK = aL
		goto bw
	}
	aM = b2
	aN = aL
	goto bu
D:
	eC = Fn23600(m, l2, b)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto m
bg:
	b9 = 2
	cf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	D = ab - aS
	cg = ce
	aT = ab<<(uint(b9)%32) - aS<<(uint(b9)%32)
	ch = base.I64_extend_i32_u(ab) + 1
bx:
	if en&1 != 0 {
		goto by
	}
	if 15 < uint32(D) {
		J = 0
		goto h
	}
	J = base.I32_wrap_i64(int64(uint64(cf)>>(uint(base.I64_extend_i32_u(aT))%64))) & 15
h:
	ci = base.I64_extend8_s(base.I64_extend_i32_u(J)) + cg*10
	cj = ch - 1
	if 0 < cj {
		D = D - 1
		cg = ci
		aT = aT - 4
		ch = cj
		goto bx
	}
	aX = ci
	goto bh
by:
	aU = 0
	if D < aU {
		J = aU
		goto h
	}
	if b8 <= D {
		J = aU
		goto h
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(cf)))))
	J = eo
	goto h
bi:
	aY = 0 - aX
	goto bj
bk:
	aW = cb
	goto F
bl:
	Fn23601(m, l2)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto m
bm:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = eF | 32
	goto bn
}
func Fn24609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, aB, b, aC, aD, L, aE, aF, N, O, P, o, aG, Q, p, aH int32
	var aI, aJ, q, R, aK, aL, aM, aN, S, aO, aP, aQ, aR, i, aS, aT int32
	var aU, T, U, V, aV, aW, aX, aY, aZ, a0, a1, a2, a3, e, a4, a5 int32
	var a6, W, a7, a8, a9, ba, bb, bc, bd, be, bf, f, bg, bh, bi, X int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, r, bs, bt, bu, Y, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, s, bE, bF, bG, bH, bI, bJ, bK, Z int32
	var t, u, aa, bL, bM, ab, ac, c, j, ad, bN, bO, v, ae, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, af, b2, b3, b4, b5 int32
	var b6, b7, ag, w, x, ah, b8, b9, ai, aj, ca, k, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, ak, y, cn, co, cp, cq, cr, cs int32
	var al, z, A, am, ct, cu, an, ao, ap, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, aq, B, cH, cI, cJ, cK, cL, cM, ar, C, D int32
	var as, cN, cO, at, au, E, F, cP, cQ, cR, cS, cT, cU, av, G, H int32
	var aw, cV, cW, ax, ay, cX, I, az, g, cY, cZ, c0, d, aA, c1, l int32
	var c2, J, K, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, h int32
	var dl, dm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM, aP, aW, aY, a1, a8, ba, bd, bk, bm, bp, bw, by, bB, bH, bJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bL, bQ, bS, bU, bW, bY, b0, b4, b6, b8, cf, ch, ck, cp, cr, ct
	_, _, _, _, _, _, _, _, _ = cz, cB, cE, cJ, cL, cN, cR, cT, cV
	n = 0
	aB = m.G0
	b = aB - 528
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < aC {
		h = n
		goto b
	}
	if l2 == 0 {
		goto u
	}
	if 0 <= l3 {
		goto h
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	h = n
b:
	m.G0 = b + 528
	return h
h:
	if l1 != 0 {
		p = l1
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aD == 0 {
		goto w
	}
	L = l0 + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	switch aE {
	case 0:
		P = 9357320
		goto i
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if l3 != 0 {
		goto v
	}
	goto h
e:
	aH = Fn26875(m, b+368, 157, 8711367, 23943416, 8662724, p, 1, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aJ {
		h = 0
		goto b
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+368+aH))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b + 321
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if R&2 != 0 {
		goto z
	}
	i = R
A:
	if i&4 == 0 {
		e = i
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aS {
		e = i
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	T = aU & 768
	if T == 512 {
		goto B
	}
	U = 25
C:
	if T != 0 {
		goto D
	}
	V = 16
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aV != 0 {
		goto F
	}
G:
	aY = Fn25467(m, b+312, 67, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[91]))))
	a1 = Fn25467(m, b+312, a0, l4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = a3
j:
	if e&128 == 0 {
		f = e
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a4 {
		f = e
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+16)))
	if a6&2 != 0 {
		goto H
	}
	W = 16
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if a7 != 0 {
		goto J
	}
K:
	ba = Fn25467(m, b+312, 68, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[91]))))
	bd = Fn25467(m, b+312, bc, l4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = bf
k:
	if f&8 == 0 {
		r = f
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bg {
		r = f
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+17)))
	if bi&4 != 0 {
		goto L
	}
	X = 16
M:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if bj != 0 {
		goto N
	}
O:
	bm = Fn25467(m, b+312, 69, l4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(X)+uint32(_consts[91]))))
	bp = Fn25467(m, b+312, bo, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = br
l:
	if r&1 == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bs {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+17)))
	if bu&8 != 0 {
		goto P
	}
	Y = 16
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if bv != 0 {
		goto R
	}
S:
	by = Fn25467(m, b+312, 70, l4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(Y)+uint32(_consts[91]))))
	bB = Fn25467(m, b+312, bA, l4)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 8662724
	dl = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dl
	Fn26494(m, b+256, b+368, b+8, l4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if s == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bE {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if bG != 0 {
		goto T
	}
U:
	bJ = Fn25467(m, b+312, 75, l4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if s <= 0 {
		goto f
	}
	Z = s
	t = bF
V:
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if uint32((u-97)&255) < 26 {
		goto W
	}
	aa = u
X:
	bL = Fn25467(m, b+312, base.I32_extend8_s(aa), l4)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ab = 1
	ac = Z - ab
	if ac != 0 {
		Z = ac
		t = t + ab
		goto V
	}
f:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	j = 40
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 201
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 145
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 89
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 33
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(c)
	ad = b + 368
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	bN = Fn28022(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN
	dm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = dm
	Fn26501(m, b, b+192, b+136, b+80, b+24, c, l4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if v == 0 {
		goto Y
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < af {
		k = af
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if b3 != 0 {
		goto Z
	}
aa:
	b6 = Fn25467(m, b+312, 76, l4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if v <= 0 {
		goto o
	}
	ag = v
	w = b2
ab:
	x = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if uint32((x-97)&255) < 26 {
		goto ac
	}
	ah = x
ad:
	b8 = Fn25467(m, b+312, base.I32_extend8_s(ah), l4)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ai = 1
	aj = ag - ai
	if aj != 0 {
		ag = aj
		w = w + ai
		goto ab
	}
o:
	ca = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = ca
n:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cb&16 != 0 {
		goto ae
	}
	ak = k
af:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto c
	}
	if 0 < ak {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	co = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if co != 0 {
		goto ag
	}
ah:
	cr = Fn25467(m, b+312, 82, l4)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if y <= 0 {
		goto c
	}
	al = y
	z = cn
ai:
	A = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if uint32((A-97)&255) < 26 {
		goto aj
	}
	am = A
ak:
	ct = Fn25467(m, b+312, base.I32_extend8_s(am), l4)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	an = 1
	ao = al - an
	if ao != 0 {
		al = ao
		z = z + an
		goto ai
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cv&32 != 0 {
		goto al
	}
	aq = ap
am:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto d
	}
	if 0 < aq {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cI != 0 {
		goto an
	}
ao:
	cL = Fn25467(m, b+312, 86, l4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if B <= 0 {
		goto d
	}
	ar = B
	C = cH
ap:
	D = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if uint32((D-97)&255) < 26 {
		goto aq
	}
	as = D
ar:
	cN = Fn25467(m, b+312, base.I32_extend8_s(as), l4)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	at = 1
	au = ar - at
	if au != 0 {
		ar = au
		C = C + at
		goto ap
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if F == 0 {
		I = E
		goto p
	}
	if 0 < E {
		I = E
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cQ != 0 {
		goto as
	}
at:
	cT = Fn25467(m, b+312, 90, l4)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if 0 < F {
		goto au
	}
av:
	cX = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = cX
p:
	az = 0
	if I <= az {
		goto aw
	}
	K = az
ax:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if c3 != 0 {
		goto ay
	}
az:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if c6 != 0 {
		goto aA
	}
aB:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if c9 != 0 {
		goto aC
	}
aD:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if dc != 0 {
		goto aE
	}
aF:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if df != 0 {
		goto aG
	}
q:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if di == 0 {
		h = K
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn25474(m, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	h = K
	goto b
w:
	p = 0
	goto e
r:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aG != 0 {
		goto aH
	}
	Q = 8454427
aI:
	p = Q
	goto e
i:
	o = P
	goto r
x:
	P = l0 + 39
	goto i
y:
	aF = *(*int32)(unsafe.Add(a, uint32(L)+28))
	N = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if N != 0 {
		goto aJ
	}
	O = 9357320
aK:
	o = O
	goto r
aJ:
	O = N
	goto aK
aH:
	Q = o
	goto aI
a:
	return 0
z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = Fn25467(m, b+312, 65, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aL&12 != 0 {
		goto aL
	}
	S = 21
aM:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(S)+uint32(_consts[91]))))
	aP = Fn25467(m, b+312, aO, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = aR
	goto A
aL:
	S = 20
	goto aM
B:
	U = 24
	goto C
D:
	V = U
	goto E
F:
	aW = Fn25467(m, b+312, 95, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto G
H:
	W = 17
	goto I
J:
	a8 = Fn25467(m, b+312, 95, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto K
L:
	X = 17
	goto M
N:
	bk = Fn25467(m, b+312, 95, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto O
P:
	Y = 17
	goto Q
R:
	bw = Fn25467(m, b+312, 95, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto S
T:
	bH = Fn25467(m, b+312, 95, l4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto U
W:
	aa = u - 32
	goto X
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ae {
		k = ae
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if bP != 0 {
		goto aN
	}
aO:
	bS = Fn25467(m, b+312, 76, l4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn25467(m, b+312, base.I32_extend8_s(int32(82)), l4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn25467(m, b+312, base.I32_extend8_s(int32(79)), l4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn25467(m, b+312, base.I32_extend8_s(int32(79)), l4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn25467(m, b+312, base.I32_extend8_s(int32(84)), l4)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto o
aN:
	bQ = Fn25467(m, b+312, 95, l4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto aO
Z:
	b4 = Fn25467(m, b+312, 95, l4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto aa
ac:
	ah = x - 32
	goto ad
ae:
	if 0 < k {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ce != 0 {
		goto aP
	}
aQ:
	ch = Fn25467(m, b+312, 78, l4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(cd&1)+uint32(_consts[92]))))
	ck = Fn25467(m, b+312, cj, l4)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l4)))
	ak = cm
	goto af
aP:
	cf = Fn25467(m, b+312, 95, l4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto aQ
ag:
	cp = Fn25467(m, b+312, 95, l4)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ah
aj:
	am = A - 32
	goto ak
al:
	if 0 < ap {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cy != 0 {
		goto aR
	}
aS:
	cB = Fn25467(m, b+312, 83, l4)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(cx>>12)+uint32(_consts[91]))))
	cE = Fn25467(m, b+312, cD, l4)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l4)))
	aq = cG
	goto am
aR:
	cz = Fn25467(m, b+312, 95, l4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto aS
an:
	cJ = Fn25467(m, b+312, 95, l4)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ao
aq:
	as = D - 32
	goto ar
as:
	cR = Fn25467(m, b+312, 95, l4)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto at
au:
	av = F
	G = cP
aT:
	H = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if uint32((H-97)&255) < 26 {
		goto aU
	}
	aw = H
aV:
	cV = Fn25467(m, b+312, base.I32_extend8_s(aw), l4)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ax = 1
	ay = av - ax
	if ay != 0 {
		av = ay
		G = G + ax
		goto aT
	}
	goto av
aU:
	aw = H - 32
	goto aV
aw:
	g = b + 312
	cY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cY {
		goto aW
	}
	if 0 <= l3 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	J = c0
s:
	K = J
	goto ax
aW:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+52))
	J = cZ
	goto s
t:
	d = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA == l2 {
		l = d
		goto g
	}
	if d <= 0 {
		l = d
		goto g
	}
	if l3 < d {
		l = d
		goto g
	}
	if d != 0 {
		goto aZ
	}
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	l = c1
g:
	c2 = Fn26974(m, l2, l3, l, l4)
	a = m.M
	J = c2
	goto s
aX:
	if l2 != 0 {
		goto t
	}
	if l3 == 0 {
		goto t
	}
	goto aY
aZ:
	base.MemoryCopy(m, l2, aA, d)
	goto a0
ay:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25474(m, c4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto az
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn25474(m, c7)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto aB
aC:
	da = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn25474(m, da)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto aD
aE:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn25474(m, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aF
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn25474(m, dg)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn25889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var be, e, bf, A, bg, c, aq, ar, as, bh, b, bi, at, bj, bk, au int32
	var i, U, av, bl, aw, ax, bm, ay, bn, bo, f, bp, B, V, bq, C int32
	var az, br, aA, bs, D, W, aB, aC, bt, j, bu, aD, E, bv, bw, bx int32
	var by, bz, bA, bB, bC, X, bD, bE, Y, q, F, g, G, bF, bG, bH int32
	var aE, aF, bI, bJ, aG, r, bK, bL, bM, bN, aH, bO, bP, k, aI, aJ int32
	var H, bQ, Z, aa, bR, bS, bT, bU, I, aK, bV, bW, ab, ac, aL, ad int32
	var l, n, J, K, ae, bX, aM, af, bY, aN, bZ, aO, aP, ag, aQ, aR int32
	var ah, d, L, N, b0, b1, b2, aS, aT, b3, b4, aU, s, b5, b6, b7 int32
	var b8, aV, b9, ca, cb, O, aW, cc, cd, o, t, P, ce, cf, cg, aX int32
	var aY, ch, ci, aZ, u, cj, ck, cl, cm, a0, cn, co, h, p, v, a1 int32
	var ai, cp, a2, a3, a4, aj, cq, cr, Q, ak, R, a5, w, cs, ct, cu int32
	var x, al, S, a6, am, cv, a7, a8, a9, an, cw, cx, T, ao, ap, y int32
	var cy, ba, bb, cz, bc, bd, z, cA int32
	var cB int64
	be = m.G0
	e = be - 16
	m.G0 = e
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bf {
		goto b
	}
	A = l0 + 24
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(A+bg<<2)))
	if c == 0 {
		goto b
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	ar = e + 12
	as = e + 8
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(bh)+244))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bi < c {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	D = 0
d:
	if D == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = (bd - 1) & 127
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == cA {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bc
	*(*uint16)(unsafe.Add(a, uint32(l0+z<<1)+536)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(A+z<<2))) = bc
b:
	m.G0 = e + 16
	return
t:
	if at != c {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = bk - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	i = au
v:
	if 0 < i {
		goto w
	}
	if i == 0 {
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = bo
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f - 1
	if f <= 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = f
	V = bp + f<<2 - 4
y:
	if B <= f {
		goto z
	}
	C = 0
A:
	if c <= C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == br {
		goto C
	}
	aA = 40
D:
	bs = *(*int32)(unsafe.Add(a, uint32(b+aA)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bs
	D = 1
	goto d
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c <= at {
		goto t
	}
	goto p
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = bj
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	D = 0
	goto d
w:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U <= i {
		f = U
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(av+i<<2)))
	if bl != c {
		f = U
		goto e
	}
	aw = i - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(av+aw<<2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ax
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ax == bm {
		goto E
	}
	ay = 40
F:
	bn = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bn
	D = 1
	goto d
E:
	ay = 36
	goto F
f:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	C = bq
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B - 2
	az = B - 1
	if az <= 0 {
		goto f
	}
	B = az
	V = V - 4
	goto y
C:
	aA = 36
	goto D
q:
	W = c
G:
	aB = 0
	if W < 31 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn25872(m, bt, W-30)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if uint32(j+1) < 2 {
		Y = j
		q = aB
		F = 0
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+232)) = j
	E = Fn25871(m, aD)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if j+4 < E {
		X = E
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26986(m, bw+112, base.I64_extend_i32_s(E))
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = Fn26987(m, by+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if cB != base.I64_extend_i32_s(j) {
		X = E
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = Fn25871(m, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	X = bB
h:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+236))
	Y = j
	q = X
	F = bE
g:
	if c <= q {
		W = Y
		goto G
	}
	g = l0 + 792
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if -1 <= G {
		goto I
	}
J:
	bG = Fn27095(m, g, G+1, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if bG == 0 {
		r = aE
		goto K
	}
	aF = aE
L:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(bI+aF<<2))) = q
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aG = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = aG
	r = aG
K:
	if -1 <= r {
		goto M
	}
N:
	bL = Fn27095(m, g, r+1, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto O
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aH = bN
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(bO+aH<<2))) = F
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = bP + 1
O:
	k = q
	aI = F
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+232)) = k
	H = Fn25871(m, aJ)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if H == -1 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+236))
	bR = *(*int32)(unsafe.Add(a, uint32(Z)+256))
	if bR != 0 {
		goto S
	}
T:
	o = H
	t = aa
U:
	if c <= o {
		h = o
		p = t
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if -1 <= P {
		goto V
	}
W:
	cf = Fn27095(m, g, P+1, l1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if cf == 0 {
		u = aX
		goto X
	}
	aY = aX
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(ch+aY<<2))) = o
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aZ = ci + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = aZ
	u = aZ
X:
	if -1 <= u {
		goto Z
	}
aa:
	ck = Fn27095(m, g, u+1, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		h = o
		p = t
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	a0 = cm
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(cn+a0<<2))) = t
	co = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = co + 1
	h = o
	p = t
c:
	if h < c {
		k = h
		aI = p
		goto Q
	}
R:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if v == 0 {
		goto b
	}
	if v <= 0 {
		goto ac
	}
	ai = v - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = ai
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	a2 = *(*int32)(unsafe.Add(a, uint32(cp+ai<<2)))
	if ai == 0 {
		goto ad
	}
	a4 = 2
	aj = v - a4
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = aj
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aj<<(uint(a4)%32))))
	Q = aj
	ak = a2
	R = cr
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = (a5 - 1) & 127
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == cs {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*uint16)(unsafe.Add(a, uint32(l0+w<<1)+536)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(A+w<<2))) = R
	if Q == 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Q
	al = cu
	S = ct
ag:
	if x <= 0 {
		goto ah
	}
	am = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = am
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	a7 = *(*int32)(unsafe.Add(a, uint32(cv+am<<2)))
	if am == 0 {
		goto ai
	}
	a9 = 2
	an = x - a9
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = an
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+an<<(uint(a9)%32))))
	T = an
	ao = a7
	ap = cx
j:
	y = (al - 1) & 127
	if S == y {
		goto aj
	}
	bb = S
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*uint16)(unsafe.Add(a, uint32(l0+536+y<<1))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(A+y<<2))) = ap
	if T != 0 {
		x = T
		al = y
		S = bb
		goto ag
	}
	goto b
H:
	aC = 0
	Y = aC
	q = aB
	F = aC
	goto g
a:
	return
I:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if G < bF {
		aF = G
		goto L
	}
	goto J
M:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if r < bK {
		aH = r
		goto P
	}
	goto N
k:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bS = *(*int32)(unsafe.Add(a, uint32(Z)+244))
	Fn25881(m, bS, k, H, aI, aa)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(bU)+244))
	aK = I + 24
	bV = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if bV <= k {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if k < bW {
		goto l
	}
	ab = H
	ac = aa
	aL = 1
	ad = k
	l = I
	n = aK
al:
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if K < 0 {
		goto m
	}
	if J <= K {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(ae+K<<2)))
	if ad != bX {
		goto am
	}
	af = K + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if uint32(J) <= uint32(af) {
		goto an
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	d = bY
ao:
	L = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if c <= d {
		h = d
		p = L
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if -1 <= N {
		goto ap
	}
aq:
	b1 = Fn27095(m, g, N+1, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	if b1 == 0 {
		s = aS
		goto ar
	}
	aT = aS
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(b3+aT<<2))) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aU = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = aU
	s = aU
ar:
	if -1 <= s {
		goto at
	}
au:
	b6 = Fn27095(m, g, s+1, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto av
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	aV = b8
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	*(*int32)(unsafe.Add(a, uint32(b9+aV<<2))) = L
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+796))
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = ca + 1
av:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(cb)+244))
	aW = O + 24
	cc = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if d < cc {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(aW))) = -1
	h = d
	p = L
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(aK))) = -1
	goto T
an:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	if aL != 0 {
		o = ab
		t = ac
		goto U
	}
	h = ab
	p = ac
	goto c
n:
	ag = aO
	aQ = aP
az:
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ad < aR {
		d = aR
		goto ao
	}
	ah = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if J != ah {
		ag = ag + 4
		aQ = ah
		goto az
	}
	goto k
m:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if J <= aN {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aO = bZ
	aP = 0
	goto n
am:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	aO = ae
	aP = aM
	goto n
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if N < b0 {
		aT = N
		goto as
	}
	goto aq
at:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if s < b5 {
		aV = s
		goto aw
	}
	goto au
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if cd <= d {
		ab = d
		ac = L
		aL = 0
		ad = d
		l = O
		n = aW
		goto al
	}
	goto ay
V:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if P < ce {
		aY = P
		goto Y
	}
	goto W
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	if u < cj {
		a0 = u
		goto ab
	}
	goto aa
ac:
	a1 = 0
	Q = v
	ak = a1
	R = a1
	goto i
ad:
	a3 = 0
	Q = a3
	ak = a2
	R = a3
	goto i
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (a5 + 126) & 127
	goto af
ah:
	a6 = 0
	T = x
	ao = a6
	ap = a6
	goto j
ai:
	a8 = 0
	T = a8
	ao = a7
	ap = a8
	goto j
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S == cy {
		goto b
	}
	ba = (al + 126) & 127
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	bb = ba
	goto ak
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (bd + 126) & 127
	goto s
}
func Fn27391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var bA, bw, c, v, bB, w, x, bC, bD, q, bE, bF, r, bG, bH, y int32
	var bI, bJ, s, p, bK, f, cc, b, bL, bx, bM, bN, bO, bP, z, cd int32
	var A, ce, cf, cg, B, ch, C, ci, cj, ck, D, bQ, E, cl, F, cm int32
	var G, bR, bS, cn, co, bT, H, bU, I, cp, J, cq, K, bV, cr, cs int32
	var ct, cu, cv, cw, cx, bW, bX, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, L, N, O, cJ, P, Q, g, cK, R, S, cL, T, U, cM int32
	var V, W, X, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, Y, Z, aa, c3, ab, ac, h, c4, ad, ae, c5, af, ag int32
	var c6, ah, ai, aj, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, t, u, ak, al, am, dn, an, ao, i, do, ap, aq int32
	var dp, ar, as, dq, at, au, av, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, aw, ax, ay, dH, az, aA, j, dI, aB int32
	var aC, dJ, aD, aE, dK, aF, aG, aH, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, aI, aJ, aK, d1, aL, aM, k, d2 int32
	var aN, aO, d3, aP, aQ, d4, aR, aS, aT, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, aU, aV, aW, el, aX, aY, l int32
	var em, aZ, a0, en, a1, a2, eo, a3, a4, a5, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, a6, a7, a8, eF, a9, ba int32
	var n, eG, bb, bc, eH, bd, be, eI, bf, bg, bh, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bi, bj, eZ, bk, bl int32
	var o, e0, bm, bn, e1, bo, bp, e2, bq, br, bs, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var bY, fo, fp, bZ, fq, b0, fr, d, bt, fs, ft, b1, fu, fv, b2, fw int32
	var fx, fy, b3, fz, fA, fB, b4, fC, fD, b5, fE, fF, fG, fH, fI, b6 int32
	var fJ, e, bu, fK, fL, b7, fM, fN, b8, fO, fP, fQ, b9, fR, fS, fT int32
	var ca, fU, fV, cb, fW, fX, fY, fZ, f0, by, bv, bz int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP int64
	bA = 0
	bw = m.G0
	c = (bw - 224) & -32
	m.G0 = c
	Fn27386(m, l8, l7, c+96)
	a = m.M
	if 64 <= uint32(l6) {
		goto d
	}
	w = bA
e:
	if uint32(w|32) <= uint32(l6) {
		goto f
	}
	bD = w
g:
	q = l6 & 31
	if q != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
	bH = 0
	if uint32(l2) < 32 {
		s = bH
		goto a
	}
	y = bH
k:
	bI = 32
	Fn27392(m, c+bI, l1+y, c+96)
	a = m.M
	bJ = y + bI
	if uint32(y - -64) <= uint32(l2) {
		y = bJ
		goto k
	}
	s = bJ
a:
	p = l2 & 31
	if p != 0 {
		goto l
	}
m:
	Fn27390(m, c, l4, base.I64_extend_i32_u(l6), base.I64_extend_i32_u(l2), c+96)
	a = m.M
	switch l4 - 16 {
	case 0:
		goto n
	default:
		bv = -1
	case 16:
		goto o
	}
p:
	if l0 == 0 {
		bz = bv
		goto b
	}
	if l2 == 0 {
		bz = bv
		goto b
	}
	base.MemoryFill(m, l0, int32(0), l2)
	m.G0 = bw
	return bv
d:
	v = bA
q:
	Fn27387(m, l5+v, c+96)
	a = m.M
	bB = v - -64
	if uint32(v+128) <= uint32(l6) {
		v = bB
		goto q
	}
	w = bB
	goto e
f:
	x = w
r:
	Fn27388(m, l5+x, c+96)
	a = m.M
	bC = x + 32
	if uint32(x - -64) <= uint32(l6) {
		x = bC
		goto r
	}
	bD = bC
	goto g
h:
	bE = 32 - q
	if bE != 0 {
		goto s
	}
t:
	if q != 0 {
		goto u
	}
v:
	Fn27388(m, c - -64, c+96)
	a = m.M
	goto i
s:
	base.MemoryFill(m, c - -64 | q, int32(0), bE)
	goto t
u:
	base.MemoryCopy(m, c - -64, l5+bD, q)
	goto v
j:
	bF = 0
	if uint32(l2) < 32 {
		s = bF
		goto a
	}
	r = bF
w:
	Fn27392(m, l0+r, l1+r, c+96)
	a = m.M
	bG = r + 32
	if uint32(r - -64) <= uint32(l2) {
		r = bG
		goto w
	}
	s = bG
	goto a
l:
	if l0 != 0 {
		goto x
	}
	bK = c + 32
y:
	f = c + 96
	cc = m.G0
	b = cc - 320
	m.G0 = b
	bL = b + 256 + p
	bx = 32 - p
	bM = 0
	bN = base.B2i32(bx == bM)
	if bN == bM {
		goto z
	}
A:
	bO = 0
	bP = base.B2i32(p == bO)
	if bP == bO {
		goto B
	}
C:
	z = c + 112
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	A = c + 144
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+116)))
	cg = *(*int32)(unsafe.Add(a, uint32(c+148)))
	B = c + 120
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	C = c + 152
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	cj = *(*int32)(unsafe.Add(a, uint32(c+124)))
	ck = *(*int32)(unsafe.Add(a, uint32(c+156)))
	D = c + 128
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	E = c + 176
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	F = c + 208
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	G = c + 192
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	bS = *(*int32)(unsafe.Add(a, uint32(c+132)))
	cn = *(*int32)(unsafe.Add(a, uint32(c+180)))
	co = *(*int32)(unsafe.Add(a, uint32(c+212)))
	bT = *(*int32)(unsafe.Add(a, uint32(c+196)))
	H = c + 136
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	I = c + 184
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	J = c + 216
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	K = c + 200
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	bW = *(*int32)(unsafe.Add(a, uint32(c+140)))
	bX = *(*int32)(unsafe.Add(a, uint32(c+204)))
	cy = *(*int32)(unsafe.Add(a, uint32(c+220)))
	cz = *(*int32)(unsafe.Add(a, uint32(c+188)))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bW ^ (bX&cy ^ (cz ^ cA))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bU ^ (bV&cq ^ (cp ^ cx))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bS ^ (bT&co ^ (cn ^ cw))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bQ ^ (bR&cm ^ (cl ^ cv))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bX ^ (ck&bW ^ (cj ^ cu))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bV ^ (bU&ci ^ (ch ^ ct))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bT ^ (bS&cg ^ (cf ^ cs))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bR ^ (bQ&ce ^ (cd ^ cr))
	if bN == 0 {
		goto D
	}
E:
	if bP == 0 {
		goto F
	}
G:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+268))
	f1 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f6
	L = b + 288
	N = b + 240
	O = b + 224
	cJ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Q = 22
	g = 1020
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&g)+uint32(_consts[93])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = 14
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&g)+uint32(_consts[94])))
	T = *(*int32)(unsafe.Add(a, uint32(N)+4))
	U = 6
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&g)+uint32(_consts[95])))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	W = 255
	X = 2
	cN = *(*int32)(unsafe.Add(a, uint32(V&W<<(uint(X)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ ^ (cK ^ (cL ^ (cM ^ cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&g)+uint32(_consts[93])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&g)+uint32(_consts[94])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&g)+uint32(_consts[95])))
	cS = *(*int32)(unsafe.Add(a, uint32(T&W<<(uint(X)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cO ^ (cP ^ (cQ ^ (cR ^ cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(Q)%32))&g)+uint32(_consts[93])))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&g)+uint32(_consts[94])))
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&g)+uint32(_consts[95])))
	cX = *(*int32)(unsafe.Add(a, uint32(R&W<<(uint(X)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cT ^ (cU ^ (cV ^ (cW ^ cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&g)+uint32(_consts[93])))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&g)+uint32(_consts[94])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&g)+uint32(_consts[95])))
	c2 = *(*int32)(unsafe.Add(a, uint32(P&W<<(uint(X)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cY ^ (cZ ^ (c0 ^ (c1 ^ c2)))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(J))) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(F))) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gc
	Y = b + 288
	Z = b + 208
	aa = b + 192
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ac = 22
	h = 1020
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&h)+uint32(_consts[93])))
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ae = 14
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&h)+uint32(_consts[94])))
	af = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ag = 6
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&h)+uint32(_consts[95])))
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	ai = 255
	aj = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3 ^ (c4 ^ (c5 ^ (c6 ^ c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ac)%32))&h)+uint32(_consts[93])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ae)%32))&h)+uint32(_consts[94])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&h)+uint32(_consts[95])))
	dc = *(*int32)(unsafe.Add(a, uint32(af&ai<<(uint(aj)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c8 ^ (c9 ^ (da ^ (db ^ dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ac)%32))&h)+uint32(_consts[93])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&h)+uint32(_consts[94])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ag)%32))&h)+uint32(_consts[95])))
	dh = *(*int32)(unsafe.Add(a, uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dd ^ (de ^ (df ^ (dg ^ dh)))
	di = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&h)+uint32(_consts[93])))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&h)+uint32(_consts[94])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&h)+uint32(_consts[95])))
	dm = *(*int32)(unsafe.Add(a, uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = di ^ (dj ^ (dk ^ (dl ^ dm)))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(K))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(G))) = ge
	t = f - -64
	gf = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gf
	u = c + 168
	gg = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gi
	ak = b + 288
	al = b + 176
	am = b + 160
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ao = 22
	i = 1020
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&i)+uint32(_consts[93])))
	ap = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aq = 14
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&i)+uint32(_consts[94])))
	ar = *(*int32)(unsafe.Add(a, uint32(al)+4))
	as = 6
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&i)+uint32(_consts[95])))
	at = *(*int32)(unsafe.Add(a, uint32(al)))
	au = 255
	av = 2
	dr = *(*int32)(unsafe.Add(a, uint32(at&au<<(uint(av)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn ^ (do ^ (dp ^ (dq ^ dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ao)%32))&i)+uint32(_consts[93])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(aq)%32))&i)+uint32(_consts[94])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&i)+uint32(_consts[95])))
	dw = *(*int32)(unsafe.Add(a, uint32(ar&au<<(uint(av)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ds ^ (dt ^ (du ^ (dv ^ dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(ao)%32))&i)+uint32(_consts[93])))
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&i)+uint32(_consts[94])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(as)%32))&i)+uint32(_consts[95])))
	dB = *(*int32)(unsafe.Add(a, uint32(ap&au<<(uint(av)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dx ^ (dy ^ (dz ^ (dA ^ dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(am)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&i)+uint32(_consts[93])))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&i)+uint32(_consts[94])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&i)+uint32(_consts[95])))
	dG = *(*int32)(unsafe.Add(a, uint32(an&au<<(uint(av)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = dC ^ (dD ^ (dE ^ (dF ^ dG)))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(I))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(E))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gp
	aw = b + 288
	ax = b + 144
	ay = b + 128
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aA = 22
	j = 1020
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&j)+uint32(_consts[93])))
	aB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aC = 14
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&j)+uint32(_consts[94])))
	aD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aE = 6
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&j)+uint32(_consts[95])))
	aF = *(*int32)(unsafe.Add(a, uint32(ax)))
	aG = 255
	aH = 2
	dL = *(*int32)(unsafe.Add(a, uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH ^ (dI ^ (dJ ^ (dK ^ dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aA)%32))&j)+uint32(_consts[93])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aC)%32))&j)+uint32(_consts[94])))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&j)+uint32(_consts[95])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dM ^ (dN ^ (dO ^ (dP ^ dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aA)%32))&j)+uint32(_consts[93])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&j)+uint32(_consts[94])))
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aE)%32))&j)+uint32(_consts[95])))
	dV = *(*int32)(unsafe.Add(a, uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = dR ^ (dS ^ (dT ^ (dU ^ dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&j)+uint32(_consts[93])))
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&j)+uint32(_consts[94])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&j)+uint32(_consts[95])))
	d0 = *(*int32)(unsafe.Add(a, uint32(az&aG<<(uint(aH)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dW ^ (dX ^ (dY ^ (dZ ^ d0)))
	gq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(u))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(t))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gv
	aI = b + 288
	aJ = b + 112
	aK = b + 96
	d1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aM = 22
	k = 1020
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&k)+uint32(_consts[93])))
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aO = 14
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&k)+uint32(_consts[94])))
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aQ = 6
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&k)+uint32(_consts[95])))
	aR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aS = 255
	aT = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aI))) = d1 ^ (d2 ^ (d3 ^ (d4 ^ d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&k)+uint32(_consts[93])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aO)%32))&k)+uint32(_consts[94])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&k)+uint32(_consts[95])))
	ea = *(*int32)(unsafe.Add(a, uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = d6 ^ (d7 ^ (d8 ^ (d9 ^ ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&k)+uint32(_consts[93])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&k)+uint32(_consts[94])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aQ)%32))&k)+uint32(_consts[95])))
	ef = *(*int32)(unsafe.Add(a, uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = eb ^ (ec ^ (ed ^ (ee ^ ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&k)+uint32(_consts[93])))
	ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&k)+uint32(_consts[94])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&k)+uint32(_consts[95])))
	ek = *(*int32)(unsafe.Add(a, uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = eg ^ (eh ^ (ei ^ (ej ^ ek)))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(C))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(A))) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gB
	aU = b + 288
	aV = b + 80
	aW = b - -64
	el = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aY = 22
	l = 1020
	em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(aY)%32))&l)+uint32(_consts[93])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	a0 = 14
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a0)%32))&l)+uint32(_consts[94])))
	a1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	a2 = 6
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a2)%32))&l)+uint32(_consts[95])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a4 = 255
	a5 = 2
	ep = *(*int32)(unsafe.Add(a, uint32(a3&a4<<(uint(a5)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aU))) = el ^ (em ^ (en ^ (eo ^ ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aY)%32))&l)+uint32(_consts[93])))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a0)%32))&l)+uint32(_consts[94])))
	et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(a2)%32))&l)+uint32(_consts[95])))
	eu = *(*int32)(unsafe.Add(a, uint32(a1&a4<<(uint(a5)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = eq ^ (er ^ (es ^ (et ^ eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aY)%32))&l)+uint32(_consts[93])))
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a0)%32))&l)+uint32(_consts[94])))
	ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(a2)%32))&l)+uint32(_consts[95])))
	ez = *(*int32)(unsafe.Add(a, uint32(aZ&a4<<(uint(a5)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ev ^ (ew ^ (ex ^ (ey ^ ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aY)%32))&l)+uint32(_consts[93])))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(a0)%32))&l)+uint32(_consts[94])))
	eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(a2)%32))&l)+uint32(_consts[95])))
	eE = *(*int32)(unsafe.Add(a, uint32(aX&a4<<(uint(a5)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = eA ^ (eB ^ (eC ^ (eD ^ eE)))
	gC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(H))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(D))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gH
	a6 = b + 288
	a7 = b + 48
	a8 = b + 32
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ba = 22
	n = 1020
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(ba)%32))&n)+uint32(_consts[93])))
	bb = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bc = 14
	eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(bc)%32))&n)+uint32(_consts[94])))
	bd = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	be = 6
	eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(be)%32))&n)+uint32(_consts[95])))
	bf = *(*int32)(unsafe.Add(a, uint32(a7)))
	bg = 255
	bh = 2
	eJ = *(*int32)(unsafe.Add(a, uint32(bf&bg<<(uint(bh)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(a6))) = eF ^ (eG ^ (eH ^ (eI ^ eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(ba)%32))&n)+uint32(_consts[93])))
	eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(bc)%32))&n)+uint32(_consts[94])))
	eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(be)%32))&n)+uint32(_consts[95])))
	eO = *(*int32)(unsafe.Add(a, uint32(bd&bg<<(uint(bh)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eK ^ (eL ^ (eM ^ (eN ^ eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(ba)%32))&n)+uint32(_consts[93])))
	eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bc)%32))&n)+uint32(_consts[94])))
	eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(be)%32))&n)+uint32(_consts[95])))
	eT = *(*int32)(unsafe.Add(a, uint32(bb&bg<<(uint(bh)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = eP ^ (eQ ^ (eR ^ (eS ^ eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(ba)%32))&n)+uint32(_consts[93])))
	eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(bc)%32))&n)+uint32(_consts[94])))
	eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(be)%32))&n)+uint32(_consts[95])))
	eY = *(*int32)(unsafe.Add(a, uint32(a9&bg<<(uint(bh)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = eU ^ (eV ^ (eW ^ (eX ^ eY)))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(B))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(z))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gN
	bi = b + 288
	bj = b + 16
	eZ = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bl = 22
	o = 1020
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bl)%32))&o)+uint32(_consts[93])))
	bm = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	bn = 14
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bn)%32))&o)+uint32(_consts[94])))
	bo = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bp = 6
	e2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(bp)%32))&o)+uint32(_consts[95])))
	bq = *(*int32)(unsafe.Add(a, uint32(bj)))
	br = 255
	bs = 2
	e3 = *(*int32)(unsafe.Add(a, uint32(bq&br<<(uint(bs)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bi))) = eZ ^ (e0 ^ (e1 ^ (e2 ^ e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bl)%32))&o)+uint32(_consts[93])))
	e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bn)%32))&o)+uint32(_consts[94])))
	e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bp)%32))&o)+uint32(_consts[95])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bo&br<<(uint(bs)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = e4 ^ (e5 ^ (e6 ^ (e7 ^ e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(bl)%32))&o)+uint32(_consts[93])))
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bn)%32))&o)+uint32(_consts[94])))
	fc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bp)%32))&o)+uint32(_consts[95])))
	fd = *(*int32)(unsafe.Add(a, uint32(bm&br<<(uint(bs)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = e9 ^ (fa ^ (fb ^ (fc ^ fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bl)%32))&o)+uint32(_consts[93])))
	fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(bn)%32))&o)+uint32(_consts[94])))
	fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(bp)%32))&o)+uint32(_consts[95])))
	fi = *(*int32)(unsafe.Add(a, uint32(bk&br<<(uint(bs)%32))+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = fe ^ (ff ^ (fg ^ (fh ^ fi)))
	gO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f))) = gP
	fj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cI ^ fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cH ^ fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cG ^ fl
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cF ^ fm
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cE ^ fn
	bY = c + 164
	fo = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = cD ^ fo
	fp = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cC ^ fp
	bZ = c + 172
	fq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cB ^ fq
	m.G0 = b + 320
	goto m
x:
	bK = l0 + s
	goto y
z:
	base.MemoryFill(m, bL, int32(0), bx)
	goto A
B:
	base.MemoryCopy(m, b+256, l1+s, p)
	goto C
D:
	base.MemoryFill(m, bL, int32(0), bx)
	goto E
F:
	base.MemoryCopy(m, bK, b+256, p)
	goto G
b:
	m.G0 = bw
	return bz
H:
	bz = 0
	goto b
c:
	if by == 0 {
		goto H
	}
	bv = by
	goto p
o:
	b6 = 0
	fJ = m.G0
	e = fJ - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(b6)
	bu = b6
I:
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	fL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b7 = fL + bu
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	fN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b8 = fN + bu
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	fP = fK | (fM ^ fO)
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fP)
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	b9 = 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b7+b9))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b8+b9))))
	fT = fQ | (fR ^ fS)
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fT)
	ca = bu + 2
	if ca != 32 {
		bu = ca
		goto I
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fU)
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	cb = 1
	fW = fV - cb
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fW)
	fX = int32(*(*uint16)(unsafe.Add(a, _consts[97])))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	fZ = int32(uint32(fX)>>2) ^ int32(uint32(fY)>>15)
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fZ)
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	by = f0 - cb
	goto c
n:
	b0 = 0
	fr = m.G0
	d = fr - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(b0)
	bt = b0
J:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = ft + bt
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b2 = fv + bt
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	fx = fs | (fu ^ fw)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fx)
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	b3 = 1
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b1+b3))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b2+b3))))
	fB = fy | (fz ^ fA)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fB)
	b4 = bt + 2
	if b4 != 16 {
		bt = b4
		goto J
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fC)
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	b5 = 1
	fE = fD - b5
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fE)
	fF = int32(*(*uint16)(unsafe.Add(a, _consts[97])))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	fH = int32(uint32(fF)>>2) ^ int32(uint32(fG)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(fH)
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	by = fI - b5
	goto c
}
func Fn27857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bg, cZ, e, bh, B, h, an, bi, bj, J, c0, ao, U, ap, bk, K int32
	var c1, c2, c3, c4, aq, v, bl, ar, bm, C, c5, bn, bo, f, c6, d int32
	var c, g, bp, bq, br, bs, bt, bu, bv, V, bw, bx, W, c7, c8, as int32
	var c9, at, au, da, db, by, bz, dc, dd, de, av, aw, bA, df, dg, o int32
	var bB, X, bC, bD, Y, dh, di, ax, dj, ay, az, dk, dl, bE, bF, dm int32
	var dn, do, aA, aB, bG, dp, dq, p, bH, bI, aC, dr, ds, dt, bJ, aD int32
	var du, Z, bK, D, aa, aE, bL, ab, bM, aF, aG, aH, bN, bO, bP, aI int32
	var bQ, l, dv, bR, L, N, aJ, aK, bS, bT, bU, aL, bV, bW, aM, aN int32
	var aO, aP, dw, bX, bY, dx, bZ, b0, dy, dz, b1, dA, dB, dC, aQ, dD int32
	var dE, ac, b2, b3, ad, dF, dG, aR, dH, aS, aT, dI, dJ, b4, b5, dK int32
	var dL, dM, aU, aV, b6, dN, dO, q, b7, dP, dQ, dR, b8, b9, ca, cb int32
	var dS, dT, dU, dV, dW, i, r, w, aW, dX, dY, dZ, d0, d1, d2, x int32
	var d3, cc, O, cd, y, ce, cf, E, ae, aX, cg, d4, ch, ci, cj, aY int32
	var af, d5, d6, d7, s, aZ, z, d8, F, d9, ck, P, cl, A, cm, cn int32
	var G, ag, a0, co, ea, cp, cq, cr, a1, ah, eb, ec, ed, t, a2, Q int32
	var cs, ee, ct, b, ef, cu, eg, eh, cv, ei, a3, cw, a4, a5, a6, a7 int32
	var cx, cy, H, j, a8, cz, ej, R, ek, el, cA, cB, cC, ai, u, cD int32
	var cE, cF, a9, aj, I, S, cG, T, cH, ak, ba, cI, cJ, cK, cL, em int32
	var cM int32
	var en, eo, ep, bb, bc, cN, cO, al, eq, cP, cQ, er, cR, am, bd, cS int64
	var cT, be, cU, es, et, eu, ev, ew, ex, bf, ey, cV, cW, cX, cY, ez int64
	var k, n int64
	bg = 0
	cZ = m.G0
	e = cZ - 128
	m.G0 = e
	if l1 != 0 {
		goto N
	}
	cM = bg
O:
	m.G0 = e + 128
	return cM
N:
	bh = l1 - 1
	B = l2
	h = bg
P:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an != 37 {
		goto Q
	}
	bi = 0
	bj = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	switch J - 45 {
	case 0, 3:
		goto R
	case 1, 2:
		ao = bj
		U = bi
		ap = J
		goto s
	default:
	}
	if J != 95 {
		ao = bj
		U = bi
		ap = J
		goto s
	}
R:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	ao = 2
	U = J
	ap = c0
s:
	bk = ap & 255
	K = B + ao + base.B2i32(bk == 43)
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if uint32(c1-48) <= 9 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	aq = 0
	v = K
T:
	bl = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bm = ar - 67
	if 22 < uint32(bm) {
		C = bl
		goto n
	}
	if int32(1)<<(uint(bm)%32)&4194329 == 0 {
		C = bl
		goto n
	}
	if aq != 0 {
		C = aq
		goto n
	}
	C = base.B2i32(K != v)
n:
	switch ar - 69 {
	case 0, 10:
		goto U
	default:
		bn = v
		bo = ar
	}
V:
	f = e + 16
	c6 = m.G0
	d = c6 - 80
	m.G0 = d
	c = 48
	g = e + 124
	bp = base.I32_extend8_s(bo)
	switch bp - 37 {
	case 0:
		goto W
	default:
		b = 0
	case 28:
		goto X
	case 29:
		goto Y
	case 30:
		goto Z
	case 31:
		Q = 8415648
		goto k
	case 33:
		goto aa
	case 34, 66:
		goto ab
	case 35:
		goto ac
	case 36:
		goto ad
	case 40:
		goto ae
	case 45:
		goto af
	case 46:
		goto ag
	case 47:
		goto ah
	case 48:
		goto ai
	case 49:
		goto aj
	case 50:
		goto ak
	case 51:
		goto al
	case 52:
		goto am
	case 53:
		goto an
	case 60:
		goto ao
	case 61, 67:
		goto ap
	case 62:
		F = 131112
		goto m
	case 63:
		bu = c
		goto t
	case 64:
		goto aq
	case 69:
		goto ar
	case 72:
		goto as
	case 73:
		goto at
	case 75:
		goto au
	case 77:
		goto av
	case 78:
		goto aw
	case 79:
		goto ax
	case 80:
		goto ay
	case 82:
		goto az
	case 83:
		goto aA
	case 84:
		goto aB
	case 85:
		goto aC
	}
a:
	m.G0 = d + 80
	if b == 0 {
		ba = h
		cI = bh
		goto aD
	}
	if C == 0 {
		goto aE
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch cu - 43 {
	case 0, 2:
		goto aF
	default:
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+124))
	a3 = b
	cw = cu
	a4 = eg
aG:
	if cw&255 != 48 {
		H = a3
		j = a4
		goto u
	}
	a5 = a3
	a6 = a4
aH:
	a7 = a5 + 1
	cx = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	if 9 < uint32(cx-48) {
		goto aI
	}
	cy = a6 - 1
	if cx == 48 {
		a5 = a7
		a6 = cy
		goto aH
	}
	H = a7
	j = cy
u:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = j
	a8 = 0
aJ:
	cz = a8 + 1
	ej = int32(*(*int8)(unsafe.Add(a, uint32(H+a8))))
	if uint32(ej-48) < 10 {
		a8 = cz
		goto aJ
	}
	if uint32(j) < uint32(C) {
		goto aK
	}
	R = j
aL:
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if ek < -1900 {
		goto aM
	}
	if bk != 43 {
		ai = R
		u = h
		goto v
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if el == 67 {
		goto aN
	}
	cA = 5
aO:
	if uint32(j^-1+R+cz) < uint32(cA) {
		ai = R
		u = h
		goto v
	}
	cB = 43
aP:
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(cB)
	cC = 1
	ai = R - cC
	u = h + cC
v:
	if uint32(ai) <= uint32(j) {
		aj = H
		I = u
		S = j
		goto o
	}
	if uint32(l1) <= uint32(u) {
		aj = H
		I = u
		S = j
		goto o
	}
	cD = ai + (j ^ -1)
	cE = bh - u
	if uint32(cD) < uint32(cE) {
		goto aQ
	}
	cF = cE
aR:
	a9 = cF + 1
	if a9 != 0 {
		goto aS
	}
aT:
	aj = H
	I = a9 + u
	S = j
o:
	cG = l1 - I
	if uint32(S) < uint32(cG) {
		goto aU
	}
	T = cG
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = T
	if T != 0 {
		goto aW
	}
aX:
	cH = bn
	ak = T + I
aY:
	if uint32(ak) < uint32(l1) {
		B = cH + 1
		h = ak
		goto P
	}
	ba = ak
	cI = l1 - 1
aD:
	if l1 == ba {
		goto aZ
	}
	cJ = ba
a0:
	cK = cJ
	cL = 0
a1:
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+cK))) = uint8(em)
	cM = cL
	goto O
a2:
	cK = h
	cL = h
	goto a1
Q:
	if an == 0 {
		goto a2
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(an)
	cH = B
	ak = h + 1
	goto aY
S:
	c2 = Fn28006(m, K, e+12, 10)
	a = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		aq = c2
		v = c4
		goto T
	}
i:
	return 0
U:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bn = v + 1
	bo = c5
	goto V
k:
	cs = Fn27857(m, f, 100, Q, l3, l4)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cs
	if cs != 0 {
		goto a3
	}
	ct = 0
a4:
	b = ct
	goto a
m:
	if F == 14 {
		goto a5
	}
	P = F >> 16
	cl = 65535
	A = F & cl
	if A != cl {
		goto w
	}
	if 5 < P {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l4+P<<2)))
	if cm != 0 {
		goto a6
	}
	cn = 9130494
a7:
	a2 = cn
x:
	Q = a2
	goto k
av:
	F = 131115
	goto m
j:
	d8 = Fn28022(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = d8
	b = z
	goto a
l:
	if x == 14 {
		goto a8
	}
	O = x >> 16
	cd = 65535
	y = x & cd
	if y != cd {
		goto y
	}
	if 5 < O {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l4+O<<2)))
	if ce != 0 {
		goto a9
	}
	cf = 9130494
ba:
	aZ = cf
z:
	z = aZ
	goto j
bb:
	x = bq | 131072
	goto l
c:
	if U != 0 {
		goto bc
	}
	aW = w
bd:
	if aW != 95 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	dZ = Fn27984(m, f, 100, 8886704, d+32)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	b = f
	goto a
b:
	r = 2
	n = k
	w = i
	goto c
bf:
	ez = base.I64_rem_s(al, int64(100))
	i = c
	k = ez
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	b = 9273839
	goto a
an:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if dV < 0 {
		goto bg
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	z = dW
	goto j
aC:
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if dR < 0 {
		goto bh
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	b9 = 3600
	ca = base.I32_div_s(b8, b9)
	cb = 100
	dS = base.I32_div_s(base.I32_extend16_s(b8-ca*b9), int32(60))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ca*cb + base.I32_extend16_s(dS)
	dT = Fn27984(m, f, cb, 8950352, d - -64)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dT
	b = f
	goto a
am:
	cX = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	cY = cX + 1900
	if cX < 8100 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cY
	dP = Fn27984(m, f, 100, 8886722, d+48)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	b = f
	goto a
aB:
	ey = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	cV = base.I64_rem_s(ey+1900, int64(100))
	cW = cV >> 63
	i = c
	k = cV ^ cW - cW
	goto b
al:
	F = 131114
	goto m
aA:
	F = 131113
	goto m
p:
	r = 1
	n = bf
	w = c
	goto c
az:
	ex = int64(*(*int32)(unsafe.Add(a, uint32(l3)+24)))
	bf = ex
	goto p
aj:
	ac = 53
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ad = 7
	dF = base.I32_rem_u_s(b3+6, ad)
	dG = base.I32_div_u_s(b2-dF+ad, ad)
	aR = b3 - b2
	dH = base.I32_rem_u_s(aR+369, ad)
	aS = dG + base.B2i32(uint32(dH) < 3)
	if aS != ac {
		goto bj
	}
	dM = base.I32_rem_u_s(aR+371, int32(7))
	switch dM - 3 {
	case 0:
		goto bk
	case 1:
		q = ac
		goto d
	default:
	}
A:
	q = 1
d:
	b7 = q
bl:
	i = c
	k = base.I64_extend_i32_u(b7)
	goto b
ak:
	dB = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aQ = 7
	dD = base.I32_rem_u_s(dC+6, aQ)
	dE = base.I32_div_u_s(dB-dD+aQ, aQ)
	i = c
	k = base.I64_extend_i32_u(dE)
	goto b
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	b1 = 7
	dA = base.I32_div_u_s(dy-dz+b1, b1)
	i = c
	k = base.I64_extend_i32_u(dA)
	goto b
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if bZ != 0 {
		goto bm
	}
	b0 = 7
bn:
	bf = base.I64_extend_i32_s(b0)
	goto p
ah:
	Q = 9053134
	goto k
ax:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	b = 9357258
	goto a
ag:
	ew = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	i = c
	k = ew
	goto b
aw:
	aD = 0
	du = m.G0
	Z = du - 16
	m.G0 = Z
	cR = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bK = 12
	D = Z + bK
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(bK) <= uint32(aa) {
		goto bo
	}
	am = cR
	aF = aa
bp:
	if uint64(am-2) <= 136 {
		goto bq
	}
	bd = am - 100
	cS = 400
	cT = base.I64_div_s(bd, cS)
	be = bd - cT*cS
	bQ = base.I32_wrap_i64(be)
	if be < 0 {
		goto br
	}
	l = bQ
bs:
	if l != 0 {
		goto bt
	}
	aJ = aD
	aK = 1
bu:
	if D != 0 {
		aL = aK
		bV = aJ
		bW = aD
		goto B
	}
	aM = aK
	aN = aJ
	aO = aD
C:
	cU = bd*31536000 + base.I64_extend_i32_s(aO+(aN*24+(base.I32_wrap_i64(be>>63)+base.I32_wrap_i64(cT))*97)-aM)*86400 + 946771200
bv:
	aP = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[98])))
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if dw != 0 {
		goto bw
	}
	bX = aP
bx:
	if 1 < aF {
		goto by
	}
	bY = aP
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	es = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	et = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	eu = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	m.G0 = Z + 16
	ev = int64(*(*int32)(unsafe.Add(a, uint32(l3)+36)))
	bf = eu + (cU + base.I64_extend_i32_s(bY) + base.I64_extend_i32_s(dx-1)*86400 + es*3600 + et*60) - ev
	goto p
af:
	Q = 9079592
	goto k
au:
	dt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 11 < dt {
		goto bA
	}
	bJ = 131110
bB:
	x = bJ
	goto l
at:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	b = 9356698
	goto a
ae:
	er = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	i = c
	k = er
	goto b
as:
	ds = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	i = c
	k = base.I64_extend_i32_s(ds + 1)
	goto b
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	r = 3
	n = base.I64_extend_i32_s(dr + 1)
	w = c
	goto c
ad:
	bI = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC == 0 {
		goto bC
	}
	cP = base.I64_extend_i32_s(aC)
	if 12 < aC {
		goto bD
	}
	cQ = cP
bE:
	r = bI
	n = cQ
	w = c
	goto c
ac:
	eq = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	i = c
	k = eq
	goto b
ab:
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bc = bb + 1900
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if bv <= 2 {
		goto bF
	}
	if uint32(bv) < 361 {
		al = bc
		goto D
	}
	X = 53
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	Y = 7
	dh = base.I32_rem_u_s(bD+6, Y)
	di = base.I32_div_u_s(bC-dh+Y, Y)
	ax = bD - bC
	dj = base.I32_rem_u_s(ax+369, Y)
	ay = di + base.B2i32(uint32(dj) < 3)
	if ay != X {
		goto bG
	}
	do = base.I32_rem_u_s(ax+371, int32(7))
	switch do - 3 {
	case 0:
		goto bH
	case 1:
		p = X
		goto e
	default:
	}
E:
	p = 1
e:
	bH = p
bI:
	if bH == 1 {
		goto bJ
	}
	cO = bc
bK:
	al = cO
D:
	if bp == 103 {
		goto bf
	}
	r = 4
	n = al
	w = c
	goto c
aa:
	Q = 8954135
	goto k
t:
	ep = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	i = bu
	k = ep
	goto b
aq:
	bu = 95
	goto t
Z:
	en = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	eo = base.I64_div_s(en+1900, int64(100))
	i = c
	k = eo
	goto b
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 11 < uint32(bt) {
		z = 9227324
		goto j
	}
	x = bt + 131098
	goto l
ap:
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 11 < uint32(bs) {
		z = 9227324
		goto j
	}
	x = bs + 131086
	goto l
X:
	br = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if 6 < uint32(br) {
		z = 9227324
		goto j
	}
	x = br + 131079
	goto l
ao:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(bq) <= 6 {
		goto bb
	}
	z = 9227324
	goto j
bF:
	V = 53
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	W = 7
	c7 = base.I32_rem_u_s(bx+6, W)
	c8 = base.I32_div_u_s(bw-c7+W, W)
	as = bx - bw
	c9 = base.I32_rem_u_s(as+369, W)
	at = c8 + base.B2i32(uint32(c9) < 3)
	if at != V {
		goto bL
	}
	de = base.I32_rem_u_s(as+371, int32(7))
	switch de - 3 {
	case 0:
		goto bM
	case 1:
		o = V
		goto f
	default:
	}
F:
	o = 1
f:
	bB = o
bN:
	if bB == 1 {
		goto bO
	}
	cN = bb + 1899
bP:
	al = cN
	goto D
bL:
	if at != 0 {
		o = at
		goto f
	}
	au = 52
	da = base.I32_rem_u_s(as+6, int32(7))
	switch da - 4 {
	case 0:
	case 1:
		goto bQ
	default:
		o = au
		goto f
	}
G:
	bB = 53
	goto bN
bQ:
	db = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	by = base.I32_rem_s(db, int32(400))
	if by&3 != 1 {
		o = au
		goto f
	}
	bz = (by + 1899) & 65535
	dc = base.I32_rem_u_s(bz, int32(400))
	dd = base.I32_rem_u_s(bz, int32(100))
	if dd != 0 {
		goto G
	}
	if dc != 0 {
		o = au
		goto f
	}
	goto G
bM:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < av {
		goto bR
	}
	aw = av
bS:
	if aw&3 != 0 {
		goto F
	}
	bA = aw + 1900
	df = base.I32_rem_s(bA, int32(400))
	dg = base.I32_rem_s(bA, int32(100))
	if dg != 0 {
		o = V
		goto f
	}
	if df == 0 {
		o = V
		goto f
	}
	goto F
bR:
	aw = av - 2000
	goto bS
bO:
	cN = bc
	goto bP
bG:
	if ay != 0 {
		p = ay
		goto e
	}
	az = 52
	dk = base.I32_rem_u_s(ax+6, int32(7))
	switch dk - 4 {
	case 0:
	case 1:
		goto bT
	default:
		p = az
		goto e
	}
H:
	bH = 53
	goto bI
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bE = base.I32_rem_s(dl, int32(400))
	if bE&3 != 1 {
		p = az
		goto e
	}
	bF = (bE + 1899) & 65535
	dm = base.I32_rem_u_s(bF, int32(400))
	dn = base.I32_rem_u_s(bF, int32(100))
	if dn != 0 {
		goto H
	}
	if dm != 0 {
		p = az
		goto e
	}
	goto H
bH:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < aA {
		goto bU
	}
	aB = aA
bV:
	if aB&3 != 0 {
		goto E
	}
	bG = aB + 1900
	dp = base.I32_rem_s(bG, int32(400))
	dq = base.I32_rem_s(bG, int32(100))
	if dq != 0 {
		p = X
		goto e
	}
	if dp == 0 {
		p = X
		goto e
	}
	goto E
bU:
	aB = aA - 2000
	goto bV
bJ:
	cO = bb + 1901
	goto bK
bC:
	r = bI
	n = 12
	w = c
	goto c
bD:
	cQ = cP - 12
	goto bE
bA:
	bJ = 131111
	goto bB
bo:
	aE = 12
	bL = base.I32_div_s(aa, aE)
	ab = aa - bL*aE
	if ab < 0 {
		goto bW
	}
	bM = ab
bX:
	am = base.I64_extend_i32_s(bL+ab>>31) + cR
	aF = bM
	goto bp
bW:
	bM = ab + aE
	goto bX
bq:
	aG = base.I32_wrap_i64(am)
	aH = (aG - 68) >> 2
	if aG&3 == 0 {
		goto bY
	}
	if D == 0 {
		aI = aH
		goto I
	}
	bO = aH
	bP = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	aI = bO
I:
	cU = base.I64_extend_i32_s(aG*31536000 + aI*86400 + 2087447296)
	goto bv
bY:
	bN = aH - 1
	if D == 0 {
		aI = bN
		goto I
	}
	bO = bN
	bP = 1
	goto bZ
B:
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	aM = aL
	aN = bV
	aO = bW
	goto C
b0:
	bS = int32(uint32(N) >> 2)
	bT = 0
	bU = base.B2i32(N&3 == bT)
	if D == bT {
		aM = bU
		aN = L
		aO = bS
		goto C
	}
	aL = bU
	bV = L
	bW = bS
	goto B
br:
	l = bQ + 400
	goto bs
bt:
	if 200 <= l {
		goto b1
	}
	dv = base.B2i32(99 < l)
	if 99 < l {
		goto b2
	}
	bR = l
b3:
	L = dv
	N = bR
J:
	if N != 0 {
		goto b0
	}
	aJ = L
	aK = 0
	goto bu
b1:
	if !(300 <= uint32(l)) {
		L = 2
		N = l - 200
		goto J
	}
	L = 3
	N = l - 300
	goto J
b2:
	bR = l - 100
	goto b3
bw:
	bX = aP + 86400
	goto bx
by:
	bY = bX
	goto bz
bm:
	b0 = bZ
	goto bn
bj:
	if aS != 0 {
		q = aS
		goto d
	}
	aT = 52
	dI = base.I32_rem_u_s(aR+6, int32(7))
	switch dI - 4 {
	case 0:
	case 1:
		goto b4
	default:
		q = aT
		goto d
	}
K:
	b7 = 53
	goto bl
b4:
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b4 = base.I32_rem_s(dJ, int32(400))
	if b4&3 != 1 {
		q = aT
		goto d
	}
	b5 = (b4 + 1899) & 65535
	dK = base.I32_rem_u_s(b5, int32(400))
	dL = base.I32_rem_u_s(b5, int32(100))
	if dL != 0 {
		goto K
	}
	if dK != 0 {
		q = aT
		goto d
	}
	goto K
bk:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < aU {
		goto b5
	}
	aV = aU
b6:
	if aV&3 != 0 {
		goto A
	}
	b6 = aV + 1900
	dN = base.I32_rem_s(b6, int32(400))
	dO = base.I32_rem_s(b6, int32(100))
	if dO != 0 {
		q = ac
		goto d
	}
	if dN == 0 {
		q = ac
		goto d
	}
	goto A
b5:
	aV = aU - 2000
	goto b6
bi:
	r = 4
	n = cY
	w = c
	goto c
bh:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	b = 9357320
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	b = 9357320
	goto a
b7:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	d1 = Fn27984(m, f, 100, 8886697, d)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	b = f
	goto a
bc:
	aW = U
	goto bd
be:
	if aW != 45 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	dX = Fn27984(m, f, 100, 8887330, d+16)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	b = f
	goto a
a8:
	d3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d3 != 0 {
		goto b8
	}
	cc = 9090212
b9:
	aZ = cc
	goto z
b8:
	cc = 9165880
	goto b9
y:
	E = 9357320
	switch O - 1 {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
		s = E
	case 3:
		goto cc
	case 4:
		goto cd
	}
g:
	aZ = s
	goto z
a9:
	cf = ce + 8
	goto ba
L:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if d5 == 0 {
		s = af
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l4+O<<2)))
	d7 = Fn27883(m, af, d6)
	a = m.M
	s = d7
	goto g
q:
	if y != 0 {
		goto ce
	}
	aY = ae
cf:
	if O == 1 {
		s = aY
		goto g
	}
	af = aY
	goto L
cd:
	if 3 < uint32(y) {
		s = E
		goto g
	}
	ae = 24601536
	goto q
cc:
	if y == 0 {
		af = E
		goto L
	}
	s = E
	goto g
cb:
	if 49 < uint32(y) {
		s = E
		goto g
	}
	ae = 24601216
	goto q
ca:
	if 1 < uint32(y) {
		s = E
		goto g
	}
	ae = 24601204
	goto q
ce:
	aX = ae
	cg = y
cg:
	d4 = Fn28022(m, aX)
	a = m.M
	ch = 1
	ci = d4 + aX + ch
	cj = cg - ch
	if cj != 0 {
		aX = ci
		cg = cj
		goto cg
	}
	aY = ci
	goto cf
a5:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d9 != 0 {
		goto ch
	}
	ck = 9090212
ci:
	a2 = ck
	goto x
ch:
	ck = 9165880
	goto ci
w:
	G = 9357320
	switch P - 1 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
		t = G
	case 3:
		goto cl
	case 4:
		goto cm
	}
h:
	a2 = t
	goto x
a6:
	cn = cm + 8
	goto a7
M:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eb == 0 {
		t = ah
		goto h
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l4+P<<2)))
	ed = Fn27883(m, ah, ec)
	a = m.M
	t = ed
	goto h
r:
	if A != 0 {
		goto cn
	}
	a1 = ag
co:
	if P == 1 {
		t = a1
		goto h
	}
	ah = a1
	goto M
cm:
	if 3 < uint32(A) {
		t = G
		goto h
	}
	ag = 24601536
	goto r
cl:
	if A == 0 {
		ah = G
		goto M
	}
	t = G
	goto h
ck:
	if 49 < uint32(A) {
		t = G
		goto h
	}
	ag = 24601216
	goto r
cj:
	if 1 < uint32(A) {
		t = G
		goto h
	}
	ag = 24601204
	goto r
cn:
	a0 = ag
	co = A
cp:
	ea = Fn28022(m, a0)
	a = m.M
	cp = 1
	cq = ea + a0 + cp
	cr = co - cp
	if cr != 0 {
		a0 = cq
		co = cr
		goto cp
	}
	a1 = cq
	goto co
a3:
	ct = f
	goto a4
aE:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+124))
	aj = b
	I = h
	S = ef
	goto o
aF:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cv = 1
	ei = *(*int32)(unsafe.Add(a, uint32(e)+124))
	a3 = b + cv
	cw = eh
	a4 = ei - cv
	goto aG
aI:
	H = a5
	j = a6
	goto u
aK:
	R = C
	goto aL
aM:
	cB = 45
	goto aP
aN:
	cA = 3
	goto aO
aQ:
	cF = cD
	goto aR
aS:
	base.MemoryFill(m, l0+u, int32(48), a9)
	goto aT
aU:
	T = S
	goto aV
aW:
	base.MemoryCopy(m, l0+I, aj, T)
	goto aX
aZ:
	cJ = cI
	goto a0
}
