//go:build !arm64 && !amd64

package p83

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p82"
	"unsafe"
)

func Fn565(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9443(m, F)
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
	aN = Fn12030(m, R)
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
	Fn9443(m, G)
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
	Fn9443(m, H)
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
	Fn9443(m, af)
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
	Fn9443(m, al)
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
	Fn9443(m, aq)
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
	Fn9443(m, t)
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
	Fn9443(m, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	return 0
w:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aB = Fn13564(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
		goto x
	}
a:
	return 0
y:
	Fn13533(m, I)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto z
A:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if K < 0 {
		goto aa
	}
	N = K
ab:
	aF = Fn15875(m, J+152, N)
	a = m.M
	if aF == l0 {
		goto ac
	}
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn13530(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto B
aa:
	w = 0
	L = Fn15873(m, 1, w, w, w, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	N = L
	goto ab
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if O < 0 {
		goto ae
	}
	Q = O
af:
	Fn13594(m, aG, Q, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto ad
ae:
	x = 0
	P = Fn15873(m, 1, x, x, x, x)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	Q = P
	goto af
C:
	Fn28045(m, F)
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
	Fn9443(m, X)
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
	Fn13530(m, U)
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
	Fn9443(m, V)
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
	Fn28045(m, V)
	a = m.M
	goto v
ai:
	Fn28045(m, X)
	a = m.M
	goto aj
F:
	Fn28045(m, G)
	a = m.M
	goto t
G:
	Fn28045(m, H)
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
	Fn11215(m, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	Fn9628(m, z)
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
	Fn11215(m, g)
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
	Fn11600(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
an:
	Fn11600(m, g)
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
	Fn11215(m, i)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	Fn9628(m, A)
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
	Fn11215(m, j)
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
	Fn11600(m, i)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto h
ap:
	Fn11600(m, j)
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
	Fn11215(m, k)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
j:
	Fn9628(m, B)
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
	Fn11215(m, l)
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
	Fn11600(m, k)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto j
ar:
	Fn11600(m, l)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto k
N:
	Fn28045(m, af)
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
	Fn11215(m, n)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
l:
	Fn9628(m, C)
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
	Fn11215(m, o)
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
	Fn11600(m, n)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto l
at:
	Fn11600(m, o)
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
	Fn11215(m, p)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
n:
	Fn9628(m, D)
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
	Fn11215(m, q)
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
	Fn11600(m, p)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto n
av:
	Fn11600(m, q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto o
S:
	Fn28045(m, al)
	a = m.M
	goto d
T:
	Fn9443(m, am)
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
	Fn11215(m, r)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
p:
	Fn9628(m, E)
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
	Fn11215(m, s)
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
	Fn11600(m, r)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto p
ax:
	Fn11600(m, s)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto q
X:
	Fn28045(m, aq)
	a = m.M
	goto e
Y:
	Fn28045(m, t)
	a = m.M
	goto b
Z:
	Fn28045(m, b)
	a = m.M
	return 0
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[1])) = f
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
	Fn697(m, l0, am, 8459799, am)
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
	Fn11805(m, b+272)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11805(m, b+208)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11805(m, b+224)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11805(m, b+240)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	Fn11805(m, b+256)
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
	Fn11862(m)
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
	O = *(*int32)(unsafe.Add(a, _consts[2]))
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
	P = 9159327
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
	aw = Fn8912(m, l2)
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
	aI = 25638312
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 16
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
	o = Fn28022(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	p = Fn9490(m, o&-8+24)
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
	q = Fn28022(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	r = Fn9490(m, q&-8+24)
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
	s = Fn28022(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	t = Fn9490(m, s&-8+24)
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
	u = Fn28022(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	v = Fn9490(m, u&-8+24)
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
	Fn10039(m, aj, aP, aQ, b+272, 5, b+192, ak, ak)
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
	A = Fn9474(m)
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
	Fn697(m, l0, 0, 8962315, b)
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
	Fn697(m, l0, al, 8725510, al)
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
	Fn12165(m, J, ap)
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
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cr, D, q, r, E, F, G, aG, cs, c, ct, d, cu, s, cv, aH int32
	var aI, aJ, aK, aL, aM, g, i, aN, cw, cx, cy, aO, H, cz, I, aP int32
	var aQ, aR, aS, aT, aU, J, K, aV, cA, aW, aX, aY, t, L, aZ, a0 int32
	var a1, a2, a3, h, a4, j, a5, cB, cC, cD, a6, N, cE, O, a7, a8 int32
	var a9, ba, bb, P, bc, Q, bd, cF, be, bf, bg, u, R, S, cG, bh int32
	var T, U, bi, bj, cH, bk, cI, V, W, bl, X, Y, Z, k, v, aa int32
	var cJ, cK, l, n, w, ab, bm, x, bn, ac, ad, bo, cL, bp, bq, br int32
	var bs, bt, bu, bv, bw, y, o, z, ae, bx, A, by, af, ag, bz, cM int32
	var bA, bB, bC, bD, bE, bF, bG, bH, e, bI, f, bJ, ah, ai, aj, ak int32
	var al, cN, bK, am, an, bL, bM, ao, cO, bN, bO, ap, bP, aq, p, bQ int32
	var ar, cP, cQ, cR, bR, bS, cS, cT, cU, as, bT, bU, bV, cV, cW, cX int32
	var bW, bX, cY, bY, at, au, bZ, b0, av, cZ, b1, b2, aw, c0, ax, b3 int32
	var b4, ay, az, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, aA, c1, aB int32
	var aC, cf, cg, c2, ch, c3, b, c4, c5, c6, ci, c7, cj, B, ck, aD int32
	var c8, cl, c9, da, db, cm, dc, aE, aF, cn, co, cp, C, cq int32
	cr = m.G0
	D = cr - 32
	m.G0 = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(r) < uint32(q) {
		goto k
	}
	E = r
l:
	if uint32(E) < uint32(l2) {
		goto m
	}
	F = E
n:
	G = q + r
	if uint32(F) < uint32(G) {
		goto o
	}
	aG = G
p:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = r + cs
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = q + ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = d + cu
	if 4 < uint32(d) {
		goto g
	}
	if 4 < uint32(c) {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d {
	case 0:
		t = d
		goto b
	default:
	case 4:
		goto q
	}
	aH = 3
	aI = d & aH
	if uint32(aH) <= uint32(d-1) {
		goto r
	}
	aR = 0
	aS = 1
	aT = s
s:
	aU = aR
	J = aS
	K = aT - 1
	aV = aI
t:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aW = J*cA + aU
	aX = 1
	aY = aV - aX
	if aY != 0 {
		aU = aW
		J = J * 10
		K = K - aX
		aV = aY
		goto t
	}
	t = aW
b:
	L = c + cv
	switch c {
	case 0:
		u = c
		goto c
	default:
	case 4:
		goto u
	}
	aZ = 3
	a0 = c & aZ
	if uint32(aZ) <= uint32(c-1) {
		goto v
	}
	a9 = 1
	ba = 0
	bb = L
w:
	P = a9
	bc = ba
	Q = bb - 1
	bd = a0
x:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	be = P*cF + bc
	bf = 1
	bg = bd - bf
	if bg != 0 {
		P = P * 10
		bc = be
		Q = Q - bf
		bd = bg
		goto x
	}
	u = be
c:
	R = c + d
	S = Fn894(m, R, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if R == 0 {
		b = S
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = t * u
	U = bh + R - 1
y:
	bi = 10
	bj = base.I32_div_u_s(T, bi)
	cH = T - bj*bi
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cH)
	bk = U - 1
	if uint32(bh) <= uint32(bk) {
		T = bj
		U = bk
		goto y
	}
	b = S
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.B2i32(c4 != c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c6 - G
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if c7 != 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(cj) < 2 {
		goto e
	}
	B = ci + 1
	ck = cj
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	aD = ck - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if c8 != 0 {
		goto e
	}
	if 2 <= uint32(aD) {
		B = B + 1
		ck = aD
		goto z
	}
e:
	cl = 1
	c9 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b == c9 {
		C = cl
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = da + db
	if cm == 0 {
		C = cl
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = dc
	aF = cm - 1
A:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	co = base.B2i32(cn == 0)
	if cn != 0 {
		C = co
		goto f
	}
	cp = 1
	if aF != 0 {
		aE = aE + cp
		aF = aF - cp
		goto A
	}
	C = co
f:
	if C != 0 {
		goto B
	}
C:
	m.G0 = D + 32
	return b
k:
	E = q
	goto l
m:
	F = l2
	goto n
o:
	aG = F
	goto p
g:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = c + d
	W = 3
	bl = V + W
	X = 2
	Y = int32(uint32(bl) >> (uint(X) % 32))
	Z = c + W
	k = int32(uint32(Z) >> (uint(X) % 32))
	v = int32(uint32(d+W) >> (uint(X) % 32))
	aa = Y + (k + v)
	if 9 <= uint32(aa) {
		goto D
	}
	l = D
E:
	if d != 0 {
		goto F
	}
G:
	y = v<<2 + l
	if c != 0 {
		goto H
	}
I:
	e = y + k<<2
	if Y == 0 {
		goto h
	}
	bI = bl & -4
	if bI == 0 {
		goto h
	}
	base.MemoryFill(m, e, int32(0), bI)
h:
	f = Y - 1
	if v != 0 {
		goto J
	}
K:
	if f != 0 {
		goto L
	}
M:
	aw = Fn894(m, V, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	b3 = ax + V - 1
	if f != 0 {
		goto N
	}
	aA = b3
O:
	if uint32(ax) <= uint32(aA) {
		goto P
	}
Q:
	if uint32(aa) < 9 {
		b = aw
		goto d
	}
	Fn9443(m, l)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	b = aw
	goto d
r:
	aM = 0
	g = 1
	i = s
	aN = d & 4
R:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(i-1))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(i-2))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(i-3))))
	aO = 4
	H = i - aO
	cz = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	I = g*cw + aM + g*cx*10 + g*cy*100 + g*cz*1000
	aP = g * 10000
	aQ = aN - aO
	if aQ != 0 {
		aM = I
		g = aP
		i = H
		aN = aQ
		goto R
	}
	if aI == 0 {
		t = I
		goto b
	}
	aR = I
	aS = aP
	aT = H
	goto s
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(s-4)))
	aK = 983055
	aL = int32(uint32(aJ)>>8)&aK + aJ&aK*10
	t = aL&255*100 + int32(uint32(aL)>>16)
	goto b
v:
	h = 1
	a4 = 0
	j = L
	a5 = c & 4
S:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(j-1))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(j-2))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(j-3))))
	a6 = 4
	N = j - a6
	cE = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	O = h*cB + a4 + h*cC*10 + h*cD*100 + h*cE*1000
	a7 = h * 10000
	a8 = a5 - a6
	if a8 != 0 {
		h = a7
		a4 = O
		j = N
		a5 = a8
		goto S
	}
	if a0 == 0 {
		u = O
		goto c
	}
	a9 = a7
	ba = O
	bb = N
	goto w
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(L-4)))
	a2 = 983055
	a3 = int32(uint32(a1)>>8)&a2 + a1&a2*10
	u = a3&255*100 + int32(uint32(a3)>>16)
	goto c
a:
	return 0
D:
	cJ = Fn9493(m, aa, 4, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	l = cJ
	goto E
F:
	n = d
	w = s - 1
	ab = 0
T:
	bm = 4
	if uint32(bm) <= uint32(n) {
		goto U
	}
	x = n
V:
	if uint32(n) <= 3 {
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w-3)))
	bt = 983055
	bu = int32(uint32(bs)>>8)&bt + bs&bt*10
	bv = bu&255*100 + int32(uint32(bu)>>16)
X:
	*(*int32)(unsafe.Add(a, uint32(l+ab<<2))) = bv
	bw = n - x
	if bw != 0 {
		n = bw
		w = w - x
		ab = ab + 1
		goto T
	}
	goto G
U:
	x = bm
	goto V
W:
	bn = 0
	ac = 1
	ad = w
	bo = x
Y:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bp = ac*cL + bn
	bq = 1
	br = bo - bq
	if br != 0 {
		bn = bp
		ac = ac * 10
		ad = ad - bq
		bo = br
		goto Y
	}
	bv = bp
	goto X
H:
	o = c
	z = c + cI - 1
	ae = 0
Z:
	bx = 4
	if uint32(bx) <= uint32(o) {
		goto aa
	}
	A = o
ab:
	if uint32(o) <= 3 {
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z-3)))
	bE = 983055
	bF = int32(uint32(bD)>>8)&bE + bD&bE*10
	bG = bF&255*100 + int32(uint32(bF)>>16)
ad:
	*(*int32)(unsafe.Add(a, uint32(y+ae<<2))) = bG
	bH = o - A
	if bH != 0 {
		o = bH
		z = z - A
		ae = ae + 1
		goto Z
	}
	goto I
aa:
	A = bx
	goto ab
ac:
	by = 0
	af = 1
	ag = z
	bz = A
ae:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bA = af*cM + by
	bB = 1
	bC = bz - bB
	if bC != 0 {
		by = bA
		af = af * 10
		ag = ag - bB
		bz = bC
		goto ae
	}
	bG = bA
	goto ad
J:
	bJ = 2
	ah = 0
	ai = k << (uint(bJ) % 32)
	aj = ah
	ak = ah
af:
	if uint32(aj) < 42 {
		ap = aj
		goto i
	}
	al = 0
	if f == al {
		ap = al
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = f
	am = e
	an = cN
ag:
	bL = 10000
	bM = base.I32_div_u_s(an, bL)
	*(*int32)(unsafe.Add(a, uint32(am))) = an - bM*bL
	ao = am + 4
	cO = *(*int32)(unsafe.Add(a, uint32(ao)))
	bN = cO + bM
	*(*int32)(unsafe.Add(a, uint32(ao))) = bN
	bO = bK - 1
	if bO != 0 {
		bK = bO
		am = ao
		an = bN
		goto ag
	}
	ap = al
i:
	if k == 0 {
		goto j
	}
	bP = ak << 2
	aq = l + bP
	if k != 1 {
		goto ah
	}
	bT = 0
ai:
	bU = bT << 2
	bV = bU + (e + bP)
	cV = *(*int32)(unsafe.Add(a, uint32(bV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bU+y)))
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = cV + cW*cX
j:
	bW = 1
	bX = ak + bW
	if bX != v {
		ai = ai + 4
		aj = ap + bW
		ak = bX
		goto af
	}
	goto K
ah:
	p = y
	bQ = 0
aj:
	ar = p + ai
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cP + cQ*cR
	bR = 4
	bS = ar + bR
	cS = *(*int32)(unsafe.Add(a, uint32(bS)))
	cT = *(*int32)(unsafe.Add(a, uint32(p+bR)))
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = cS + cT*cU
	as = bQ - 2
	if ah-int32(uint32(Z)>>(uint(bJ)%32))&1073741822 != as {
		p = p + 8
		bQ = as
		goto aj
	}
	if Z&4 == 0 {
		goto j
	}
	bT = 0 - as
	goto ai
L:
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = f
	at = e
	au = cY
ak:
	bZ = 10000
	b0 = base.I32_div_u_s(au, bZ)
	*(*int32)(unsafe.Add(a, uint32(at))) = au - b0*bZ
	av = at + 4
	cZ = *(*int32)(unsafe.Add(a, uint32(av)))
	b1 = cZ + b0
	*(*int32)(unsafe.Add(a, uint32(av))) = b1
	b2 = bY - 1
	if b2 != 0 {
		bY = b2
		at = av
		au = b1
		goto ak
	}
	goto M
N:
	b4 = f
	ay = b3
	az = e
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	b6 = 100
	b7 = base.I32_div_u_s(b5, b6)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b5-b7*b6)+uint32(_consts[4]))))
	b9 = 4
	ca = 3855
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(ay-3))) = (b8<<(uint(b9)%32)|b8)&ca<<16 | (cb<<(uint(b9)%32)|cb)&ca
	cc = 4
	cd = ay - cc
	ce = b4 - 1
	if ce != 0 {
		b4 = ce
		ay = cd
		az = az + cc
		goto al
	}
	aA = cd
	goto O
P:
	c1 = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	aB = aA
	aC = c1
am:
	cf = 10
	cg = base.I32_div_u_s(aC, cf)
	c2 = aC - cg*cf
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(c2)
	ch = aB - 1
	if uint32(ax) <= uint32(ch) {
		aB = ch
		aC = cg
		goto am
	}
	goto Q
B:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cq
	goto C
}
func Fn1424(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bq = Fn9565(m, ab, 9291161, b+48)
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
	Fn1205(m, 3, 9217629, 1)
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
	bo = Fn9565(m, ab, 9291162, b+32)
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
	Fn11878(m, 0, 9036108, b)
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
	bK = Fn28009(m, D+16, g+16, ap)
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
	k = Fn13253(m, i)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	E = Fn11258(m, Q, 8552791, 10)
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
	bY = Fn13250(m, k, aJ+aK, bX+aK)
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
	u = Fn13318(m, bR+16, k)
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
	Fn13254(m, k)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aN = 0
	Fn11878(m, aN, 8481227, aN)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
d:
	if P == 0 {
		goto c
	}
	Fn1365(m, b+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn11320(m, b+80)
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
	Fn11878(m, ak, 8465124, ak)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
A:
	N = 0
	Fn11260(m, b+80, N, N, N)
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
	Fn1363(m, b+80, O)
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
	Fn9538(m, l2+3, 8410664, 0)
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
	Fn8929(m, ba, 8, 9223774, ba)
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
	cm = Fn12662(m, 0)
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
	cq = Fn12710(m, i, 8872, Z, bd, p, bc, c)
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
	cy = Fn12209(m, bg)
	a = m.M
	f = cy
e:
	if f != 0 {
		goto ah
	}
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = cF
	bm = 6
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l1))) = bl
	cG = Fn12663(m, c)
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
	bF = Fn11774(m, g)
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
		az = 8710982
	}
aA:
	e = az
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9537(m, l2+3, 8681633, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
ay:
	az = 8705109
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
	Fn13232(m, u)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto R
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	v = Fn9493(m, b8+1, 4, 0)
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
	ck = Fn12671(m, cj, bb, bb)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	c = ck
	goto X
Y:
	co = Fn12710(m, i, 727, h, bd, p, bc, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	K = co
	goto r
Z:
	Fn9443(m, p)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aa
ab:
	Fn13232(m, G)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto ac
ad:
	Fn13254(m, F)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ae
t:
	cI = Fn12663(m, c)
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
	cC = Fn12206(m, bj)
	a = m.M
	s = cC
f:
	A = Fn9490(m, f&-8+24)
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
func Fn1667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cY, eG, i, j, k, cZ, eH, c0, l, eI, n, eJ, o, p, q, c1 int32
	var eK, c2, r, eL, s, c3, eM, t, u, v, c4, eN, c5, w, c6, eO int32
	var x, y, z, c7, eP, c8, A, eQ, d, eR, B, C, D, c9, eS, da int32
	var E, eT, F, G, eU, H, I, J, db, eV, dc, K, dd, eW, L, N int32
	var O, de, eX, df, P, dg, eY, Q, R, S, dh, eZ, di, T, e0, c int32
	var e1, U, V, W, dj, e2, dk, X, e3, Y, e4, Z, aa, ab, dl, e5 int32
	var dm, ac, e6, ad, e7, ae, af, ag, dn, e8, do, ah, e9, ai, dp, fa int32
	var aj, ak, al, dq, fb, dr, am, ds, fc, an, ao, ap, dt, fd, du, aq int32
	var fe, e, ff, ar, as, at, dv, fg, dw, au, fh, av, fi, aw, ax, ay int32
	var dx, fj, dy, az, fk, aA, fl, aB, aC, aD, dz, fm, dA, aE, fn, aF int32
	var fo, aG, aH, aI, dB, fp, dC, aJ, fq, aK, fr, aL, aM, aN, dD, fs int32
	var dE, aO, ft, aP, fu, aQ, aR, aS, dF, fv, dG, aT, fw, aU, fx, aV int32
	var aW, aX, dH, fy, dI, aY, fz, aZ, fA, a0, a1, a2, dJ, fB, dK, a3 int32
	var fC, a4, fD, a5, a6, a7, dL, fE, dM, a8, fF, a9, fG, ba, bb, bc int32
	var dN, fH, dO, bd, fI, be, fJ, bf, bg, bh, dP, fK, dQ, bi, fL, bj int32
	var fM, bk, bl, bm, dR, fN, dS, bn, fO, bo, fP, bp, bq, br, dT, fQ int32
	var dU, bs, fR, bt, fS, bu, bv, bw, dV, fT, dW, bx, fU, by, fV, bz int32
	var bA, bB, dX, fW, dY, bC, fX, bD, fY, bE, bF, bG, dZ, fZ, d0, bH int32
	var f0, bI, f1, bJ, bK, bL, d1, f2, d2, bM, f3, bN, f4, bO, bP, bQ int32
	var d3, f5, d4, bR, f6, bS, f7, bT, bU, bV, d5, f8, d6, bW, f9, bX int32
	var ga, bY, bZ, b0, d7, gb, d8, b1, gc, b2, d9, gd, b3, b4, b5, ea int32
	var ge, eb, b6, ec, gf, b7, b8, b9, ed, gg, ee, ca, gh, f, ef, gi int32
	var cb, cc, cd, eg, gj, eh, ce, ei, gk, cf, cg, ch, ej, gl, ek, ci int32
	var gm, g, gn, cj, ck, cl, el, gp, em, cm, gq, cn, gr, co, cp, cq int32
	var en, gs, eo, cr, gt, cs, gu, ct, cu, cv, ep, gv, eq, cw, gw, cx int32
	var gx, cy, cz, cA, er, gy, es, cB, gz, cC, et, gA, cD, cE, cF, eu int32
	var gB, ev, cG, ew, gC, cH, cI, cJ, ex, gD, ey, cK, gE, h, gF, cL int32
	var cM, cN, ez, gG, eA, cO, gH, cP, gI, cQ, cR, cS, eB, gJ, eC, cT int32
	var gK, eD, gL, cU, cV, cW, eE, gM, eF, cX, b, gN int32
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cY == 6 {
		goto h
	}
	n = cY
i:
	if n == 14 {
		goto j
	}
	s = n
k:
	if s != 5 {
		d = s
		goto c
	}
	c3 = 1
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = 8677553
	u = eM
	v = 4
l:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[7]))))
	if c4 != c5 {
		goto m
	}
	w = 1
	if v != 0 {
		t = t + w
		u = u + w
		v = v - w
		goto l
	}
m:
	if c4 == c5 {
		b = c3
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c6 != 5 {
		d = c6
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = 8722287
	y = eO
	z = 4
n:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[7]))))
	if c7 != c8 {
		goto o
	}
	A = 1
	if z != 0 {
		x = x + A
		y = y + A
		z = z - A
		goto n
	}
o:
	if c7 == c8 {
		b = c3
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = eQ
c:
	if d == 4 {
		goto p
	}
	F = d
q:
	if F != 7 {
		c = F
		goto b
	}
	G = 1
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = 8593898
	I = eU
	J = 6
r:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[7]))))
	if db != dc {
		goto s
	}
	K = 1
	if J != 0 {
		H = H + K
		I = I + K
		J = J - K
		goto r
	}
s:
	if db == dc {
		b = G
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dd != 7 {
		c = dd
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = 8480112
	N = eW
	O = 6
t:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[7]))))
	if de != df {
		goto u
	}
	P = 1
	if O != 0 {
		L = L + P
		N = N + P
		O = O - P
		goto t
	}
u:
	if de == df {
		b = G
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dg != 7 {
		c = dg
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = 8930883
	R = eY
	S = 6
v:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[7]))))
	if dh != di {
		goto w
	}
	T = 1
	if S != 0 {
		Q = Q + T
		R = R + T
		S = S - T
		goto v
	}
w:
	if dh == di {
		b = G
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = e0
b:
	if c == 5 {
		goto x
	}
	Y = c
y:
	if Y == 8 {
		goto z
	}
	ad = Y
A:
	if ad == 5 {
		goto B
	}
	ai = ad
C:
	if ai != 7 {
		e = ai
		goto d
	}
	dp = 1
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = 8493727
	ak = fa
	al = 6
D:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[7]))))
	if dq != dr {
		goto E
	}
	am = 1
	if al != 0 {
		aj = aj + am
		ak = ak + am
		al = al - am
		goto D
	}
E:
	if dq == dr {
		b = dp
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ds != 7 {
		e = ds
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = 8807880
	ao = fc
	ap = 6
F:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[7]))))
	if dt != du {
		goto G
	}
	aq = 1
	if ap != 0 {
		an = an + aq
		ao = ao + aq
		ap = ap - aq
		goto F
	}
G:
	if dt == du {
		b = dp
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = fe
d:
	if e == 5 {
		goto H
	}
	av = e
I:
	if av == 3 {
		goto J
	}
	aA = av
K:
	if aA == 9 {
		goto L
	}
	aF = aA
M:
	if aF == 8 {
		goto N
	}
	aK = aF
O:
	if aK == 7 {
		goto P
	}
	aP = aK
Q:
	if aP == 4 {
		goto R
	}
	aU = aP
S:
	if aU == 5 {
		goto T
	}
	aZ = aU
U:
	if aZ == 8 {
		goto V
	}
	a4 = aZ
W:
	if a4 == 10 {
		goto X
	}
	a9 = a4
Y:
	if a9 == 4 {
		goto Z
	}
	be = a9
aa:
	if be == 8 {
		goto ab
	}
	bj = be
ac:
	if bj == 4 {
		goto ad
	}
	bo = bj
ae:
	if bo == 5 {
		goto af
	}
	bt = bo
ag:
	if bt == 6 {
		goto ah
	}
	by = bt
ai:
	if by == 8 {
		goto aj
	}
	bD = by
ak:
	if bD == 6 {
		goto al
	}
	bI = bD
am:
	if bI == 8 {
		goto an
	}
	bN = bI
ao:
	if bN == 7 {
		goto ap
	}
	bS = bN
aq:
	if bS == 6 {
		goto ar
	}
	bX = bS
as:
	if bX == 8 {
		goto at
	}
	b2 = bX
au:
	if b2 != 3 {
		f = b2
		goto e
	}
	d9 = 1
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = 8714862
	b4 = gd
	b5 = 2
av:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[7]))))
	if ea != eb {
		goto aw
	}
	b6 = 1
	if b5 != 0 {
		b3 = b3 + b6
		b4 = b4 + b6
		b5 = b5 - b6
		goto av
	}
aw:
	if ea == eb {
		b = d9
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ec != 3 {
		f = ec
		goto e
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = 8427081
	b8 = gf
	b9 = 2
ax:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+uint32(_consts[7]))))
	if ed != ee {
		goto ay
	}
	ca = 1
	if b9 != 0 {
		b7 = b7 + ca
		b8 = b8 + ca
		b9 = b9 - ca
		goto ax
	}
ay:
	if ed == ee {
		b = d9
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = gh
e:
	if f != 5 {
		g = f
		goto f
	}
	ef = 1
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = 8547345
	cc = gi
	cd = 4
az:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+uint32(_consts[7]))))
	if eg != eh {
		goto aA
	}
	ce = 1
	if cd != 0 {
		cb = cb + ce
		cc = cc + ce
		cd = cd - ce
		goto az
	}
aA:
	if eg == eh {
		b = ef
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ei != 5 {
		g = ei
		goto f
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = 8817064
	cg = gk
	ch = 4
aB:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[7]))))
	if ej != ek {
		goto aC
	}
	ci = 1
	if ch != 0 {
		cf = cf + ci
		cg = cg + ci
		ch = ch - ci
		goto aB
	}
aC:
	if ej == ek {
		b = ef
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = gm
f:
	if g == 9 {
		goto aD
	}
	cn = g
aE:
	if cn == 8 {
		goto aF
	}
	cs = cn
aG:
	if cs == 5 {
		goto aH
	}
	cx = cs
aI:
	if cx == 6 {
		goto aJ
	}
	cC = cx
aK:
	if cC != 4 {
		h = cC
		goto g
	}
	et = 1
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = 8436128
	cE = gA
	cF = 3
aL:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[7]))))
	if eu != ev {
		goto aM
	}
	cG = 1
	if cF != 0 {
		cD = cD + cG
		cE = cE + cG
		cF = cF - cG
		goto aL
	}
aM:
	if eu == ev {
		b = et
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ew != 4 {
		h = ew
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cH = 8815075
	cI = gC
	cJ = 3
aN:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[7]))))
	if ex != ey {
		goto aO
	}
	cK = 1
	if cJ != 0 {
		cH = cH + cK
		cI = cI + cK
		cJ = cJ - cK
		goto aN
	}
aO:
	if ex == ey {
		b = et
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = gE
g:
	if h == 6 {
		goto aP
	}
	cP = h
aQ:
	if cP == 9 {
		goto aR
	}
	eD = cP
aS:
	if eD != 5 {
		goto aT
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = 8722071
	cV = gL
	cW = 4
aU:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+uint32(_consts[7]))))
	if eE != eF {
		goto aV
	}
	cX = 1
	if cW != 0 {
		cU = cU + cX
		cV = cV + cX
		cW = cW - cX
		goto aU
	}
aV:
	b = base.B2i32(eE == eF)
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b)
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = gN
	return
h:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = 8454043
	j = eG
	k = 5
aW:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[7]))))
	if cZ != c0 {
		goto aX
	}
	l = 1
	if k != 0 {
		i = i + l
		j = j + l
		k = k - l
		goto aW
	}
aX:
	if cZ != c0 {
		eI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		n = eI
		goto i
	}
	b = 1
	goto a
j:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 8480105
	p = eJ
	q = 13
aY:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[7]))))
	if c1 != c2 {
		goto aZ
	}
	r = 1
	if q != 0 {
		o = o + r
		p = p + r
		q = q - r
		goto aY
	}
aZ:
	if c1 != c2 {
		eL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		s = eL
		goto k
	}
	b = 1
	goto a
p:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = 8534341
	C = eR
	D = 3
a0:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[7]))))
	if c9 != da {
		goto a1
	}
	E = 1
	if D != 0 {
		B = B + E
		C = C + E
		D = D - E
		goto a0
	}
a1:
	if c9 != da {
		eT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		F = eT
		goto q
	}
	b = 1
	goto a
x:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = 8621936
	V = e1
	W = 4
a2:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[7]))))
	if dj != dk {
		goto a3
	}
	X = 1
	if W != 0 {
		U = U + X
		V = V + X
		W = W - X
		goto a2
	}
a3:
	if dj != dk {
		e3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		Y = e3
		goto y
	}
	b = 1
	goto a
z:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = 8808424
	aa = e4
	ab = 7
a4:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[7]))))
	if dl != dm {
		goto a5
	}
	ac = 1
	if ab != 0 {
		Z = Z + ac
		aa = aa + ac
		ab = ab - ac
		goto a4
	}
a5:
	if dl != dm {
		e6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		ad = e6
		goto A
	}
	b = 1
	goto a
B:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = 8594102
	af = e7
	ag = 4
a6:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[7]))))
	if dn != do {
		goto a7
	}
	ah = 1
	if ag != 0 {
		ae = ae + ah
		af = af + ah
		ag = ag - ah
		goto a6
	}
a7:
	if dn != do {
		e9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		ai = e9
		goto C
	}
	b = 1
	goto a
H:
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = 8610301
	as = ff
	at = 4
a8:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[7]))))
	if dv != dw {
		goto a9
	}
	au = 1
	if at != 0 {
		ar = ar + au
		as = as + au
		at = at - au
		goto a8
	}
a9:
	if dv != dw {
		fh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		av = fh
		goto I
	}
	b = 1
	goto a
J:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = 8594873
	ax = fi
	ay = 2
ba:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[7]))))
	if dx != dy {
		goto bb
	}
	az = 1
	if ay != 0 {
		aw = aw + az
		ax = ax + az
		ay = ay - az
		goto ba
	}
bb:
	if dx != dy {
		fk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aA = fk
		goto K
	}
	b = 1
	goto a
L:
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = 8654369
	aC = fl
	aD = 8
bc:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+uint32(_consts[7]))))
	if dz != dA {
		goto bd
	}
	aE = 1
	if aD != 0 {
		aB = aB + aE
		aC = aC + aE
		aD = aD - aE
		goto bc
	}
bd:
	if dz != dA {
		fn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aF = fn
		goto M
	}
	b = 1
	goto a
N:
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = 8929587
	aH = fo
	aI = 7
be:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+uint32(_consts[7]))))
	if dB != dC {
		goto bf
	}
	aJ = 1
	if aI != 0 {
		aG = aG + aJ
		aH = aH + aJ
		aI = aI - aJ
		goto be
	}
bf:
	if dB != dC {
		fq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aK = fq
		goto O
	}
	b = 1
	goto a
P:
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = 8808470
	aM = fr
	aN = 6
bg:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+uint32(_consts[7]))))
	if dD != dE {
		goto bh
	}
	aO = 1
	if aN != 0 {
		aL = aL + aO
		aM = aM + aO
		aN = aN - aO
		goto bg
	}
bh:
	if dD != dE {
		ft = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aP = ft
		goto Q
	}
	b = 1
	goto a
R:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = 8876340
	aR = fu
	aS = 3
bi:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+uint32(_consts[7]))))
	if dF != dG {
		goto bj
	}
	aT = 1
	if aS != 0 {
		aQ = aQ + aT
		aR = aR + aT
		aS = aS - aT
		goto bi
	}
bj:
	if dF != dG {
		fw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aU = fw
		goto S
	}
	b = 1
	goto a
T:
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = 8823176
	aW = fx
	aX = 4
bk:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[7]))))
	if dH != dI {
		goto bl
	}
	aY = 1
	if aX != 0 {
		aV = aV + aY
		aW = aW + aY
		aX = aX - aY
		goto bk
	}
bl:
	if dH != dI {
		fz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aZ = fz
		goto U
	}
	b = 1
	goto a
V:
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = 8765498
	a1 = fA
	a2 = 7
bm:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[7]))))
	if dJ != dK {
		goto bn
	}
	a3 = 1
	if a2 != 0 {
		a0 = a0 + a3
		a1 = a1 + a3
		a2 = a2 - a3
		goto bm
	}
bn:
	if dJ != dK {
		fC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		a4 = fC
		goto W
	}
	b = 1
	goto a
X:
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = 8426702
	a6 = fD
	a7 = 9
bo:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[7]))))
	if dL != dM {
		goto bp
	}
	a8 = 1
	if a7 != 0 {
		a5 = a5 + a8
		a6 = a6 + a8
		a7 = a7 - a8
		goto bo
	}
bp:
	if dL != dM {
		fF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		a9 = fF
		goto Y
	}
	b = 1
	goto a
Z:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = 8765525
	bb = fG
	bc = 3
bq:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+uint32(_consts[7]))))
	if dN != dO {
		goto br
	}
	bd = 1
	if bc != 0 {
		ba = ba + bd
		bb = bb + bd
		bc = bc - bd
		goto bq
	}
br:
	if dN != dO {
		fI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		be = fI
		goto aa
	}
	b = 1
	goto a
ab:
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = 8847876
	bg = fJ
	bh = 7
bs:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+uint32(_consts[7]))))
	if dP != dQ {
		goto bt
	}
	bi = 1
	if bh != 0 {
		bf = bf + bi
		bg = bg + bi
		bh = bh - bi
		goto bs
	}
bt:
	if dP != dQ {
		fL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bj = fL
		goto ac
	}
	b = 1
	goto a
ad:
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = 8722385
	bl = fM
	bm = 3
bu:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+uint32(_consts[7]))))
	if dR != dS {
		goto bv
	}
	bn = 1
	if bm != 0 {
		bk = bk + bn
		bl = bl + bn
		bm = bm - bn
		goto bu
	}
bv:
	if dR != dS {
		fO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bo = fO
		goto ae
	}
	b = 1
	goto a
af:
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = 9004311
	bq = fP
	br = 4
bw:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+uint32(_consts[7]))))
	if dT != dU {
		goto bx
	}
	bs = 1
	if br != 0 {
		bp = bp + bs
		bq = bq + bs
		br = br - bs
		goto bw
	}
bx:
	if dT != dU {
		fR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bt = fR
		goto ag
	}
	b = 1
	goto a
ah:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = 8880734
	bv = fS
	bw = 5
by:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[7]))))
	if dV != dW {
		goto bz
	}
	bx = 1
	if bw != 0 {
		bu = bu + bx
		bv = bv + bx
		bw = bw - bx
		goto by
	}
bz:
	if dV != dW {
		fU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		by = fU
		goto ai
	}
	b = 1
	goto a
aj:
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = 8830214
	bA = fV
	bB = 7
bA:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[7]))))
	if dX != dY {
		goto bB
	}
	bC = 1
	if bB != 0 {
		bz = bz + bC
		bA = bA + bC
		bB = bB - bC
		goto bA
	}
bB:
	if dX != dY {
		fX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bD = fX
		goto ak
	}
	b = 1
	goto a
al:
	fY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = 8771698
	bF = fY
	bG = 5
bC:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[7]))))
	if dZ != d0 {
		goto bD
	}
	bH = 1
	if bG != 0 {
		bE = bE + bH
		bF = bF + bH
		bG = bG - bH
		goto bC
	}
bD:
	if dZ != d0 {
		f0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bI = f0
		goto am
	}
	b = 1
	goto a
an:
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = 8773095
	bK = f1
	bL = 7
bE:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[7]))))
	if d1 != d2 {
		goto bF
	}
	bM = 1
	if bL != 0 {
		bJ = bJ + bM
		bK = bK + bM
		bL = bL - bM
		goto bE
	}
bF:
	if d1 != d2 {
		f3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bN = f3
		goto ao
	}
	b = 1
	goto a
ap:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = 8868925
	bP = f4
	bQ = 6
bG:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[7]))))
	if d3 != d4 {
		goto bH
	}
	bR = 1
	if bQ != 0 {
		bO = bO + bR
		bP = bP + bR
		bQ = bQ - bR
		goto bG
	}
bH:
	if d3 != d4 {
		f6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bS = f6
		goto aq
	}
	b = 1
	goto a
ar:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = 8630647
	bU = f7
	bV = 5
bI:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+uint32(_consts[7]))))
	if d5 != d6 {
		goto bJ
	}
	bW = 1
	if bV != 0 {
		bT = bT + bW
		bU = bU + bW
		bV = bV - bW
		goto bI
	}
bJ:
	if d5 != d6 {
		f9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		bX = f9
		goto as
	}
	b = 1
	goto a
at:
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = 8401880
	bZ = ga
	b0 = 7
bK:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[7]))))
	if d7 != d8 {
		goto bL
	}
	b1 = 1
	if b0 != 0 {
		bY = bY + b1
		bZ = bZ + b1
		b0 = b0 - b1
		goto bK
	}
bL:
	if d7 != d8 {
		gc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		b2 = gc
		goto au
	}
	b = 1
	goto a
aD:
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = 8760841
	ck = gn
	cl = 8
bM:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[7]))))
	if el != em {
		goto bN
	}
	cm = 1
	if cl != 0 {
		cj = cj + cm
		ck = ck + cm
		cl = cl - cm
		goto bM
	}
bN:
	if el != em {
		gq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cn = gq
		goto aE
	}
	b = 1
	goto a
aF:
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = 8908738
	cp = gr
	cq = 7
bO:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+uint32(_consts[7]))))
	if en != eo {
		goto bP
	}
	cr = 1
	if cq != 0 {
		co = co + cr
		cp = cp + cr
		cq = cq - cr
		goto bO
	}
bP:
	if en != eo {
		gt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cs = gt
		goto aG
	}
	b = 1
	goto a
aH:
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = 8817189
	cu = gu
	cv = 4
bQ:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[7]))))
	if ep != eq {
		goto bR
	}
	cw = 1
	if cv != 0 {
		ct = ct + cw
		cu = cu + cw
		cv = cv - cw
		goto bQ
	}
bR:
	if ep != eq {
		gw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cx = gw
		goto aI
	}
	b = 1
	goto a
aJ:
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = 8485724
	cz = gx
	cA = 5
bS:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[7]))))
	if er != es {
		goto bT
	}
	cB = 1
	if cA != 0 {
		cy = cy + cB
		cz = cz + cB
		cA = cA - cB
		goto bS
	}
bT:
	if er != es {
		gz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cC = gz
		goto aK
	}
	b = 1
	goto a
aP:
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = 8677552
	cM = gF
	cN = 5
bU:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(gG)+uint32(_consts[7]))))
	if ez != eA {
		goto bV
	}
	cO = 1
	if cN != 0 {
		cL = cL + cO
		cM = cM + cO
		cN = cN - cO
		goto bU
	}
bV:
	if ez != eA {
		gH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		cP = gH
		goto aQ
	}
	b = 1
	goto a
aR:
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cQ = 8808291
	cR = gI
	cS = 8
bW:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+uint32(_consts[7]))))
	if eB != eC {
		goto bX
	}
	cT = 1
	if cS != 0 {
		cQ = cQ + cT
		cR = cR + cT
		cS = cS - cT
		goto bW
	}
bX:
	if eB != eC {
		gK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		eD = gK
		goto aS
	}
	b = 1
	goto a
aT:
	b = 0
	goto a
}
func Fn1945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bx, b, by, ay, bz, y, bA, z, g, bB, bC, A, bD, az, bE, R int32
	var S, aA, aB, aC, B, aD, C, aE, aF, T, bF, h, n, bG, bH, D int32
	var bI, aG, bJ, U, V, aH, aI, aJ, E, aK, F, aL, bK, W, aM, bL int32
	var aN, aO, bM, bN, bO, G, X, bP, bQ, bR, bS, aP, bT, bU, bV, Y int32
	var bW, bX, bY, bZ, aQ, b0, Z, b1, b2, b3, b4, aR, b5, aa, b6, b7 int32
	var b8, b9, aS, ca, ab, cb, cc, cd, ce, aT, cf, ac, cg, ch, ci, cj int32
	var aU, ck, ad, cl, aV, cm, cn, aW, aX, co, cp, ae, cq, aY, c, cr int32
	var d, i, j, aZ, cs, H, I, af, ag, a0, a1, a2, a3, a4, s, ah int32
	var ai, a5, J, aj, ak, al, a6, a7, a8, a9, ba, bb, bc, k, o, am int32
	var t, p, an, K, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, e int32
	var cE, L, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, f, ao, cQ int32
	var bd, ap, cR, be, aq, cS, bf, cT, bg, ar, cU, bh, cV, bi, as, N int32
	var cW, u, bj, l, q, O, P, v, cX, cY, cZ, bk, c0, bl, c1, bm int32
	var c2, bn, at, r, w, Q, bo, au, x, bp, av, bq, br, bs, bt, bu int32
	var bv int32
	var bw, aw, ax float64
	bx = m.G0
	b = bx - 32
	m.G0 = b
	by = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if by != 9 {
		goto t
	}
	z = l0 + 48
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bB == 8 {
		goto u
	}
	T = g
v:
	if T != 0 {
		goto w
	}
	Fn9530(m, 9, 1, 0, 18, z)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
t:
	ay = 9
	Fn9529(m, ay, ay)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	y = 0
	Fn9530(m, 1, y, y, y, y)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto b
	}
a:
	return
j:
	Y = l0 + 96
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bW == 4 {
		goto x
	}
	bY = Fn9553(m, Y, b+8, 4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto k
	}
	aQ = 0
	Fn9530(m, 9, 4, aQ, aQ, Y)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
w:
	bU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Fn9530(m, 3, 1, bU+16, 0, z)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
f:
	X = l0 + 80
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bP == 4 {
		goto y
	}
	bR = Fn9553(m, X, b+12, 3)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto j
	}
	aP = 0
	Fn9530(m, 9, 3, aP, aP, X)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
z:
	bN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Fn9530(m, 3, 2, bN+16, 0, n)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
l:
	Fn9530(m, 9, 2, 0, aO, aN)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
A:
	aM = l0 - -64
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bL == 8 {
		G = aM
		goto f
	}
	aN = aM
	aO = 18
	goto l
m:
	n = l0 - -64
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bG == 8 {
		goto B
	}
	W = h
C:
	if W != 0 {
		goto z
	}
	aN = n
	aO = 18
	goto l
u:
	if g == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if A == g {
		h = g
		goto m
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bD&1 != 0 {
		goto D
	}
	aC = A
E:
	B = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = base.B2i32(B == g)
	if B == g {
		C = aD
		goto h
	}
	if B != 0 {
		aC = B
		goto E
	}
	C = aD
h:
	aE = C
F:
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	if aE != 0 {
		h = aF
		goto m
	}
	T = aF
	goto v
D:
	az = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if az == 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)+288))
	R = bE
	S = az - 1
H:
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = base.B2i32(aA == g)
	if aA == g {
		C = aB
		goto h
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto H
	}
	C = aB
	goto h
G:
	aE = 0
	goto F
B:
	if h == 0 {
		G = n
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	if D == h {
		G = n
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bI&1 != 0 {
		goto I
	}
	aJ = D
J:
	E = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = base.B2i32(E == h)
	if E == h {
		F = aK
		goto i
	}
	if E != 0 {
		aJ = E
		goto J
	}
	F = aK
i:
	aL = F
K:
	if aL != 0 {
		G = n
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, _consts[8]))
	W = bK
	goto C
I:
	aG = *(*int32)(unsafe.Add(a, uint32(D)+272))
	if aG == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+288))
	U = bJ
	V = aG - 1
M:
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	aI = base.B2i32(aH == h)
	if aH == h {
		F = aI
		goto i
	}
	if V != 0 {
		U = U + 4
		V = V - 1
		goto M
	}
	F = aI
	goto i
L:
	aL = 0
	goto K
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	goto j
k:
	Z = l0 + 112
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b1 == 4 {
		goto N
	}
	b3 = Fn9553(m, Z, b+28, 5)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto n
	}
	aR = 0
	Fn9530(m, 9, 5, aR, aR, Z)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	goto k
n:
	aa = l0 + 128
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if b6 == 4 {
		goto O
	}
	b8 = Fn9553(m, aa, b+24, 6)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto o
	}
	aS = 0
	Fn9530(m, 9, 6, aS, aS, aa)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b2
	goto n
o:
	ab = l0 + 144
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if cb == 4 {
		goto P
	}
	cd = Fn9553(m, ab, b+20, 7)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto p
	}
	aT = 0
	Fn9530(m, 9, 7, aT, aT, ab)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b7
	goto o
p:
	ac = l0 + 160
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if cg == 4 {
		goto Q
	}
	ci = Fn9553(m, ac, b+16, 8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto q
	}
	aU = 0
	Fn9530(m, 9, 8, aU, aU, ac)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
P:
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc
	goto p
q:
	ad = l0 + 176
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if cl == 4 {
		goto R
	}
	cm = Fn9553(m, ad, b+4, 9)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = cp
T:
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	aY = 8
	c = *(*int32)(unsafe.Add(a, uint32(cq-aY)))
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	d = *(*int32)(unsafe.Add(a, uint32(cr-aY)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I <= 0 {
		goto c
	}
	if H <= 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af <= i {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag <= j {
		goto c
	}
	a0 = 0
	a1 = I + i
	if (base.B2i32(i <= a0)|base.B2i32(uint32(I) <= uint32(i^2147483647)))&base.B2i32(a1 <= a0) != 0 {
		goto c
	}
	a2 = 0
	a3 = H + j
	if (base.B2i32(j <= a2)|base.B2i32(uint32(H) <= uint32(j^2147483647)))&base.B2i32(a3 <= a2) != 0 {
		goto c
	}
	a4 = 0
	if a4 < i {
		goto U
	}
	s = a4
V:
	if i < 0 {
		goto W
	}
	ah = I
X:
	if af < ah+s {
		goto Y
	}
	ai = ah
Z:
	if ai <= 0 {
		goto c
	}
	a5 = 0
	if a5 < j {
		goto aa
	}
	J = a5
ab:
	if j < 0 {
		goto ac
	}
	aj = H
ad:
	if ag < aj+J {
		goto ae
	}
	ak = aj
af:
	if ak <= 0 {
		goto c
	}
	al = 2
	a6 = 31
	a7 = i & (i >> (uint(a6) % 32))
	a8 = 2064
	a9 = 1040
	ba = 16
	bb = aZ - a7
	bw = float64(100)
	aw = base.F64_div(base.F64_convert_i32_s(ae), bw)
	ax = base.F64_div(base.F64_convert_i32_s(100-ae), bw)
	bc = cs - j&(j>>(uint(a6)%32))
	k = J
	o = bc
ag:
	am = s << (uint(al) % 32)
	t = bb
	p = s
	an = aZ<<(uint(al)%32) - a7<<(uint(al)%32)
ah:
	K = 0
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if o < ct {
		e = K
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if cu < o {
		e = K
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if t < cv {
		e = K
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if cw < t {
		e = K
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if cx != 0 {
		goto ai
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+o<<2)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+t))))
	e = cD
d:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if e != cE {
		goto aj
	}
ak:
	br = 4
	bs = 1
	bt = t + bs
	if bt < ai+bb {
		am = am + br
		t = bt
		p = p + bs
		an = an + br
		goto ah
	}
	bu = 1
	bv = o + bu
	if bv < ak+bc {
		k = k + bu
		o = bv
		goto ag
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	goto q
R:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	ae = aV
	goto T
S:
	aW = 9
	aX = 0
	Fn9530(m, aW, aW, aX, aX, ad)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
U:
	s = i
	goto V
W:
	ah = a1
	goto X
Y:
	ai = af - s
	goto Z
aa:
	J = j
	goto ab
ac:
	aj = a3
	goto ad
ae:
	ak = ag - J
	goto af
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+o<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+an)))
	e = cA
	goto d
aj:
	if c != d {
		goto al
	}
	bq = e
am:
	Fn2120(m, c, p, k, bq)
	a = m.M
	goto ak
al:
	L = 0
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if k < cF {
		f = L
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if cG < k {
		f = L
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if p < cH {
		f = L
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if cI < p {
		f = L
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if cJ != 0 {
		goto an
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+k<<2)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+p))))
	f = cP
e:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if ao != 0 {
		goto ao
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d+ba+e<<2)))
	bd = cQ
ap:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if ap != 0 {
		goto aq
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+ba+f<<2)))
	be = cR
ar:
	aq = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aw, base.F64_convert_i32_s(bd)), base.F64_mul(ax, base.F64_convert_i32_s(be))))
	if ao != 0 {
		goto as
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d+a9+e<<2)))
	bf = cS
at:
	if ap != 0 {
		goto au
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+a9+f<<2)))
	bg = cT
av:
	ar = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aw, base.F64_convert_i32_s(bf)), base.F64_mul(ax, base.F64_convert_i32_s(bg))))
	if ao != 0 {
		goto aw
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d+a8+e<<2)))
	bh = cU
ax:
	if ap != 0 {
		goto ay
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+a8+f<<2)))
	bi = cV
az:
	as = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aw, base.F64_convert_i32_s(bh)), base.F64_mul(ax, base.F64_convert_i32_s(bi))))
	N = 0
	cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if cW == N {
		goto aA
	}
	av = ar<<8 + aq<<16 + as + 0
r:
	bq = av
	goto am
an:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+k<<2)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+am)))
	f = cM
	goto e
ao:
	bd = int32(uint32(e)>>16) & 255
	goto ap
aq:
	be = int32(uint32(f)>>16) & 255
	goto ar
as:
	bf = int32(uint32(e)>>8) & 255
	goto at
au:
	bg = int32(uint32(f)>>8) & 255
	goto av
aw:
	bh = e & 255
	goto ax
ay:
	bi = f & 255
	goto az
aA:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < u {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 1
	au = u
aD:
	x = c + au<<2
	*(*int32)(unsafe.Add(a, uint32(x+1040))) = ar
	*(*int32)(unsafe.Add(a, uint32(x+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(x+2064))) = as
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16]))) = N
	*(*int32)(unsafe.Add(a, uint32(x+3088))) = 0
	av = au
	goto r
s:
	av = bp
	goto r
aB:
	bj = -1
	l = c + 6200
	q = N
	O = bj
	P = bj
	v = 260100
aE:
	cX = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if cX != 0 {
		goto aF
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if q == cY {
		r = O
		w = P
		Q = v
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	bk = cZ - ar
	c0 = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	bl = c0 - aq
	c1 = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	bm = c1 - as
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = c2 - N
	at = bk*bk + bl*bl + bm*bm + bn*bn
	if v <= at {
		r = O
		w = P
		Q = v
		goto g
	}
	if at != 0 {
		r = O
		w = q
		Q = at
		goto g
	}
	bp = q
	goto s
aG:
	if r != -1 {
		au = r
		goto aD
	}
	if u == 256 {
		bp = w
		goto s
	}
	goto aC
g:
	bo = q + 1
	if u != bo {
		l = l + 4
		q = bo
		O = r
		P = w
		v = Q
		goto aE
	}
	goto aG
aF:
	r = q
	w = P
	Q = v
	goto g
}
func Fn2782(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, aF, Y, b, Z, aG, w, aH, L, aI, aJ, aa, ab, aK, s, ac int32
	var N, aL, aM, ad, aN, aO, O, aP, aQ, ae, aR, aS, af, o, ag, aT int32
	var aU, aV, aW, ah, ai, aX, aY, x, aZ, t, a0, a1, a2, p, a3, aj int32
	var y, a4, n, a5, a6, a7, a8, a9, ba, bb, j, ak, bc, h, z, bd int32
	var A, B, C, D, d, e, be, al, am, bf, an, P, bg, k, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, q, bq, ao, br, ap, bs, aq, ar, Q int32
	var u, E, bt, F, G, H, I, f, g, bu, as, at, bv, au, R, bw int32
	var l, bx, by, bz, bA, bB, bC, bD, bE, bF, r, bG, av, bH, aw, bI int32
	var ax, ay, S, v, c, az, J, aA, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, aB, T, bW, bX, aC, bY, K, bZ, aD, aE, U int32
	var V, W, X, b0 int32
	var b1, b2, b3, b4 int64
	i = 0
	aF = m.G0
	Y = 48
	b = aF - Y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	Fn2376(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-5) <= 4294967291 {
		goto t
	}
	L = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 6 {
		goto u
	}
	aa = 1
	ab = Fn9547(m, L, aa)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if ab != 0 {
		s = ab
		goto j
	}
	U = L
	V = 9
	W = aa
	X = 4
k:
	Fn9530(m, V, W, 0, X, U)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
t:
	Fn9529(m, 1, 4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	U = i
	V = Z
	W = i
	X = 0
	goto k
j:
	ac = 0
	if w == 1 {
		o = ac
		goto l
	}
	N = l0 - -64
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL == 4 {
		goto v
	}
	ad = 2
	aN = Fn9553(m, N, b+20, ad)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		aD = N
		aE = ad
		goto m
	}
w:
	if uint32(w) < 3 {
		o = ac
		goto l
	}
	O = l0 + 80
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aP == 4 {
		goto x
	}
	ae = 3
	aR = Fn9553(m, O, b+16, ae)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		aD = O
		aE = ae
		goto m
	}
y:
	if w == 4 {
		goto z
	}
	af = 0
A:
	o = af
l:
	ag = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ag == 0 {
		goto B
	}
	if 2147483647 <= uint32(ag) {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aV != 1 {
		goto D
	}
	ah = 0
	if o == ah {
		p = ah
		goto n
	}
	ai = Fn11261(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aY != 10 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if aZ != 0 {
		goto F
	}
	t = x + 8
G:
	Fn11806(m, t)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	p = t
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	b1 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	y = b + 44
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a4 <= aj {
		goto H
	}
I:
	j = 0
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[19])) = ak
	if 0 < ak {
		goto J
	}
	h = s + 16
	if l2 == 0 {
		goto K
	}
	E = Fn9481(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4329327034368
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = E + 16
	H = b + 24
	I = m.G0
	f = I + -64
	m.G0 = f
	g = b + 44
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bu {
		v = i
		goto c
	}
	if H != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	v = i
c:
	m.G0 = f - -64
	c = E
	az = 1008
	J = v
N:
	if J < az {
		goto O
	}
P:
	Fn23998(m, j)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	s = aJ
	goto j
m:
	U = aD
	V = 9
	W = aE
	X = 0
	goto k
v:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	goto w
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	goto y
z:
	af = l0 + 96
	goto A
B:
	Fn9543(m, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 1, 8541637, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
D:
	Fn9538(m, 3, 9173660, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
F:
	a1 = Fn9646(m, x, ai)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		goto b
	}
	p = x + 8
	goto n
E:
	t = o
	goto G
H:
	n = Fn25472(m, 12)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if n == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 24330784
	a6 = Fn25530(m, 9173654, 0, y)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a6
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a8 <= 0 {
		j = n
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.T0[ba].(func(*base.Module, int32))(m, n)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto I
Q:
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	j = 0
	goto o
J:
	Fn2377(m, 0, 8872748)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	z = Fn9478(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 1095216660480
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	A = *(*int32)(unsafe.Add(a, uint32(s)+12))
	B = z + 16
	C = b + 24
	D = m.G0
	d = D + -64
	m.G0 = d
	e = b + 44
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < be {
		u = i
		goto d
	}
	if C != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	u = i
d:
	m.G0 = d - -64
	c = z
	az = 255
	J = u
	goto N
T:
	if h == 0 {
		goto U
	}
	if A < -1 {
		goto g
	}
V:
	if B == 0 {
		goto g
	}
	if h == 0 {
		goto p
	}
	if h != B {
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	u = i
	goto d
R:
	al = int32(*(*int16)(unsafe.Add(a, uint32(C))))
	if 15 < al {
		goto T
	}
	goto S
p:
	am = al - 2
	if am != 0 {
		goto W
	}
X:
	if A < 0 {
		goto Y
	}
	an = A
Z:
	P = 0
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if P < bg {
		u = P
		goto d
	}
	k = D + -48
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23950668
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 255
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+58)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+36))
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b3
	m.T0[bl].(func(*base.Module, int32, int32, int32, int32, int32))(m, j, D+-56, k, D+-16, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bp {
		Q = P
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if bq != 0 {
		goto aa
	}
	ao = 255
	if e == 0 {
		goto e
	}
	if q < 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < br {
		goto e
	}
	if q < ao {
		goto ab
	}
	if ao == q {
		goto ac
	}
	aq = 15
ad:
	ar = aq
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
e:
	Q = q
q:
	u = Q
	goto d
U:
	if A == 0 {
		goto V
	}
	goto g
W:
	base.MemoryFill(m, b+26, int32(0), am)
	goto X
Y:
	bf = Fn28022(m, h)
	a = m.M
	an = bf
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(e))) = 15
	Q = q
	goto q
ab:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(B+q))) = uint8(ap)
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs == -124 {
		ar = ap
		goto ae
	}
	goto e
ac:
	aq = -124
	goto ad
af:
	if h == 0 {
		goto ag
	}
	if F < -1 {
		goto h
	}
ah:
	if G == 0 {
		goto h
	}
	if h == 0 {
		goto r
	}
	if h != G {
		goto r
	}
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	v = i
	goto c
L:
	as = int32(*(*int16)(unsafe.Add(a, uint32(H))))
	if 15 < as {
		goto af
	}
	goto M
r:
	at = as - 2
	if at != 0 {
		goto ai
	}
aj:
	if F < 0 {
		goto ak
	}
	au = F
al:
	R = 0
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if R < bw {
		v = R
		goto c
	}
	l = I + -48
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(l))) = 23950668
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1008
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = h
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+58)) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+40))
	b4 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b4
	m.T0[bB].(func(*base.Module, int32, int32, int32, int32, int32))(m, j, I+-56, l, I+-16, g)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bF {
		S = R
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if bG != 0 {
		goto am
	}
	av = 1008
	if g == 0 {
		goto f
	}
	if r < 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bH {
		goto f
	}
	if r < av {
		goto an
	}
	if av == r {
		goto ao
	}
	ax = 15
ap:
	ay = ax
aq:
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
f:
	S = r
s:
	v = S
	goto c
ag:
	if F == 0 {
		goto ah
	}
	goto h
ai:
	base.MemoryFill(m, b+26, int32(0), at)
	goto aj
ak:
	bv = Fn28022(m, h)
	a = m.M
	au = bv
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(g))) = 15
	S = r
	goto s
an:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(G+r))) = uint8(aw)
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if bI == -124 {
		ay = aw
		goto aq
	}
	goto f
ao:
	ax = -124
	goto ap
ar:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(c+J+16))) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if p != 0 {
		goto as
	}
at:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bU == 0 {
		goto au
	}
	T = 2
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bW&64 != 0 {
		K = T
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = bX - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		K = T
		goto i
	}
	Fn9443(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	K = T
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	Fn23998(m, j)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
O:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[19])) = aA
	if aA <= 0 {
		goto ar
	}
	Fn2377(m, 0, 8826098)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto P
as:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bN&64 == 0 {
		goto av
	}
aw:
	Fn9581(m, p, 8472005, 6, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	Fn9579(m, p, 8462687, 23, base.B2i32(bQ != 0))
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9577(m, p, 8515749, 6, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto at
av:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
	goto aw
au:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bV&64 != 0 {
		goto ax
	}
	aB = 262
ay:
	K = aB
	goto i
ax:
	aB = 6
	goto ay
}
func Fn2792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, a2, c, a3, aj, ak, a4, u, a5, al, am, a6, an, a7, v, ao int32
	var ap, a8, aq, O, P, Q, ar, as, at, a9, au, R, ba, av, bb, aw int32
	var w, x, y, z, bc, j, bd, be, bf, n, bg, A, S, T, ax, U int32
	var o, p, V, bh, bi, ay, az, aA, B, C, bj, bk, bl, aB, bm, q int32
	var W, X, aC, Y, r, s, Z, bn, bo, aD, aE, aF, D, E, bp, bq int32
	var br, aG, aH, bs, aI, bt, bu, bv, g, bw, bx, by, bz, h, d, aJ int32
	var e, bA, bB, bC, bD, bE, F, bF, b, f, bG, aK, bH, bI, aa, bJ int32
	var bK, bL, bM, G, ab, aL, ac, aM, aN, aO, bN, bO, t, bP, bQ, bR int32
	var ad, ae, bS, bT, bU, af, bV, bW, bX, bY, aP, bZ, aQ, aR, b0, b1 int32
	var H, b2, b3, b4, I, aS, J, b5, b6, b7, ag, b8, b9, ca, cb, K int32
	var aT, ah, aU, aV, aW, cc, cd, L, ce, cf, cg, aX, aY, k, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, i, aZ, cq, a0, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, a1, cG, N, cH, cI int32
	var ai, cJ, cK, cL int64
	_, _ = cs, cz
	l = 0
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	Fn2376(m, l)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(aj-3) <= 4294967293 {
		goto z
	}
	u = l1 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if a5 != 6 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if an != 0 {
		v = an
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, 12))
	aq = 0
	O = a7
B:
	P = 0
	if aj == 1 {
		j = P
		goto e
	}
	Q = l1 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if ar != 6 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if au == 0 {
		j = P
		goto e
	}
	R = au
D:
	ba = *(*int32)(unsafe.Add(a, uint32(R)+12))
	av = R + 16
	bb = Fn28022(m, av)
	a = m.M
	if ba == bb {
		j = av
		goto e
	}
	aw = 2
E:
	w = 9
	x = Q
	y = 17
	z = aw
g:
	Fn9530(m, w, z, 0, y, x)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return
a:
	return
e:
	if 158 <= uint32(O) {
		goto F
	}
	if O != 0 {
		goto G
	}
	be = Fn2387(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	n = be
H:
	bg = Fn28015(m, l0, 8827883)
	a = m.M
	if bg == 0 {
		goto b
	}
	A = 0
	S = 8689900
I:
	T = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ax == T {
		B = S
		C = T
		goto h
	}
	U = n + 1
	o = S
	p = ax
J:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if V == 0 {
		goto K
	}
	if p == V {
		goto n
	}
	bh = Fn27873(m, p)
	a = m.M
	bi = Fn27873(m, V)
	a = m.M
	if bh == bi {
		goto n
	}
	B = o
	C = p
h:
	bj = Fn27873(m, C)
	a = m.M
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bl = Fn27873(m, bk)
	a = m.M
	if bj-bl != 0 {
		goto L
	}
	if A&131072 != 0 {
		goto b
	}
	bm = Fn28015(m, l0, 8847876)
	a = m.M
	if bm == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto f
z:
	ak = 1
	Fn9529(m, ak, 2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = ak
	x = l
	y = l
	z = l
	goto g
m:
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a8 = Fn28022(m, v+ao)
	a = m.M
	if ap == a8 {
		aq = v
		O = ap
		goto B
	}
	w = 9
	x = u
	y = ao
	z = 1
	goto g
A:
	al = 1
	am = Fn9547(m, u, al)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if am != 0 {
		v = am
		goto m
	}
	w = 9
	x = u
	y = 16
	z = al
	goto g
C:
	if ar == 1 {
		j = P
		goto e
	}
	as = 2
	at = Fn9547(m, Q, as)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if at != 0 {
		R = at
		goto D
	}
	aw = as
	goto E
F:
	Fn2381(m, 1, 8751779)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto f
G:
	n = aq + 16
	goto H
o:
	if j == 0 {
		goto N
	}
	h = j
O:
	d = 512
	aJ = 0
P:
	e = Fn9491(m, aJ, d<<1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn28015(m, l0, 8847876)
	a = m.M
	if bB == 0 {
		goto Q
	}
	bE = Fn28015(m, l0, 8453792)
	a = m.M
	if bE == 0 {
		goto R
	}
	ch = Fn28015(m, l0, 8673542)
	a = m.M
	if ch == 0 {
		goto S
	}
	ck = Fn28015(m, l0, 8470767)
	a = m.M
	if ck == 0 {
		goto T
	}
	cn = Fn28015(m, l0, 8827883)
	a = m.M
	if cn != 0 {
		i = d
		goto d
	}
	co = Fn25557(m, g, h, e, d, c+28)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	i = co
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < aZ {
		goto U
	}
V:
	if d < i {
		d = i
		aJ = e
		goto P
	}
	if j == 0 {
		goto W
	}
X:
	a0 = Fn2370(m, e, i, c+28)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if a0 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	cs = Fn11852(m, c+24, 0, 9165447, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn2381(m, cu, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn9443(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	N = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = N
	if g != 0 {
		goto Z
	}
p:
	if e == 0 {
		goto f
	}
	Fn9443(m, e)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto f
b:
	bu = Fn9499(m, n)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = bu
	goto o
aa:
	B = az
	C = T
	goto h
K:
	B = o
	C = p
	goto h
n:
	ay = 1
	az = o + ay
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aA != 0 {
		U = U + ay
		o = az
		p = aA
		goto J
	}
	goto aa
L:
	aB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	if aB != 0 {
		A = A + 4
		S = aB
		goto I
	}
	goto b
ab:
	if q&131072 != 0 {
		goto b
	}
	if int64(1)<<(uint(ai)%64)&1196268651021410 == 0 {
		goto ac
	}
	aH = 20844944
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(aH+q)))
	aI = Fn9499(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aI != 0 {
		g = aI
		goto o
	}
	goto b
M:
	q = 0
	W = 8689900
	ai = 0
ae:
	X = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aC == X {
		D = W
		E = X
		goto j
	}
	Y = n + 1
	r = W
	s = aC
af:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z == 0 {
		goto ag
	}
	if s == Z {
		goto q
	}
	bn = Fn27873(m, s)
	a = m.M
	bo = Fn27873(m, Z)
	a = m.M
	if bn == bo {
		goto q
	}
	D = r
	E = s
j:
	bp = Fn27873(m, E)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	br = Fn27873(m, bq)
	a = m.M
	if bp-br == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[20])))
	if aG != 0 {
		q = q + 4
		W = aG
		ai = ai + 1
		goto ae
	}
	goto b
ah:
	D = aE
	E = X
	goto j
ag:
	D = r
	E = s
	goto j
q:
	aD = 1
	aE = r + aD
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aF != 0 {
		Y = Y + aD
		r = aE
		s = aF
		goto af
	}
	goto ah
ac:
	aH = 20845152
	goto ad
N:
	bw = Fn2387(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn9499(m, bw)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	h = by
	goto O
Y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0
	N = 262
	goto i
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	cz = Fn11852(m, c+24, 0, 8568560, c+16)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn2381(m, cB, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn9443(m, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a1 = 2
	if j != 0 {
		N = a1
		goto i
	}
	Fn9443(m, h)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	N = a1
	goto i
Q:
	bC = Fn25553(m, g, h, e, d, c+28)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	i = bC
	goto d
R:
	F = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	f = c + 28
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if F < bG {
		k = F
		goto c
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	if aK <= d {
		goto aj
	}
ak:
	aX = F
	aY = 1
al:
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	k = aX
c:
	m.G0 = b + 96
	i = k
	goto d
r:
	if g == 0 {
		goto am
	}
	aa = g
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	bJ = Fn28022(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	Fn26498(m, b+36, b+16, b+92)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < bL {
		goto ao
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bM == 0 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bN = Fn25554(m, 8765516, h, 23951856, 0, aO, aO, e, d, b+24)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	t = bN
s:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bP != 0 {
		goto aq
	}
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != 0 {
		goto t
	}
	if ad != 15 {
		goto t
	}
	ae = 0
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae < bS {
		I = ae
		goto u
	}
	if g == 0 {
		goto as
	}
	af = g
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	bV = Fn28022(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV
	cK = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	Fn26498(m, b+36, b, b+92)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < bX {
		goto au
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bY == 0 {
		goto av
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b0 = Fn25554(m, 8765516, h, 23951876, aQ, aR, aR, e, aQ, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	H = b0
v:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if b2 == 0 {
		I = H
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25474(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	I = H
u:
	if t < I {
		goto aw
	}
	aS = t
ax:
	k = aS
	goto c
aj:
	if e != 0 {
		goto r
	}
	if d == 0 {
		goto r
	}
	goto ak
am:
	bH = Fn25585(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aa = bH
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = F
	goto s
ap:
	G = 0
	ab = b + 24
	if ab == G {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 0 < aL {
		goto k
	}
	if G < d {
		goto ay
	}
	if d == G {
		goto az
	}
	aM = 15
aA:
	aN = aM
aB:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN
k:
	t = G
	goto s
ay:
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(e+ac))) = uint16(ac)
	if aL == -124 {
		aN = ac
		goto aB
	}
	goto k
az:
	aM = -124
	goto aA
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25474(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ar
t:
	if ad != -127 {
		aX = t
		aY = ad
		goto al
	}
	J = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if J < b5 {
		k = J
		goto c
	}
	if e != 0 {
		goto w
	}
	if d == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	k = J
	goto c
as:
	bT = Fn25585(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	af = bT
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	H = ae
	goto v
av:
	aP = 0
	if f == aP {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bZ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -124
x:
	H = aP
	goto v
aw:
	aS = I
	goto ax
w:
	if g == 0 {
		goto aC
	}
	ag = g
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	b8 = Fn28022(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	cL = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	Fn26498(m, b+36, b+8, b+92)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < ca {
		goto aE
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cb == 0 {
		goto aF
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cc = Fn25554(m, 8765516, h, 23951876, 0, aW, aW, e, d, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	L = cc
y:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ce == 0 {
		k = L
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn25474(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	k = L
	goto c
aC:
	b6 = Fn25585(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ag = b6
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	L = J
	goto y
aF:
	K = 0
	if f == K {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aT {
		goto l
	}
	if K < d {
		goto aG
	}
	if d == K {
		goto aH
	}
	aU = 15
aI:
	aV = aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
l:
	L = K
	goto y
aG:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(e+ah))) = uint16(ah)
	if aT == -124 {
		aV = ah
		goto aJ
	}
	goto l
aH:
	aU = -124
	goto aI
S:
	ci = Fn25555(m, g, h, e, d, c+28)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	i = ci
	goto d
T:
	cl = Fn25556(m, g, h, e, d, c+28)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	i = cl
	goto d
U:
	if aZ != 15 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto V
W:
	Fn9443(m, h)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto X
Z:
	Fn9443(m, g)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn3467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a1 = Fn3473(m, n)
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
	ce = Fn3508(m, l2, l1)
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
	cg = Fn3507(m, l2, l1)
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
	Fn3472(m, l2, l1, 22)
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
	Fn3472(m, l2, l1, 22)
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
	cc = Fn3507(m, l2, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	b = cc
	goto b
H:
	Fn3472(m, l2, l1, 35)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	b = 1
	goto b
G:
	b9 = Fn3506(m, l2, l1)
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
	bS = Fn3359(m, l1, c+8, bR)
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
	Fn3472(m, l2, l1, 2)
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
	bH = Fn2995(m, s, bG, L)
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
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bJ)
	bK = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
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
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bN)
	bO = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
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
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bL)
	bM = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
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
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	i = aA
ax:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bY == aC {
		goto ay
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[23]))))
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
	aF = Fn3480(m, l2, c+8)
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
	Fn2997(m, c+8, bV)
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
	b0 = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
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
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, aw, j, L, ax, W, n, o, R, f, w, S, x, p, ay, y int32
	var z, C, q, X, D, Y, Z, az, aa, aA, E, ab, N, ac, ad, ae int32
	var r, A, af, T, F, G, s, t, c, g, u, k, O, aB, ag, ah int32
	var U, ai, aj, aC, h, ak, aD, aE, b, v, al, H, am, an, aF, ao int32
	var aG, I, ap, P, aq, ar, as, J, at, au, av, i, l, d, e, Q int32
	var K, B int32
	_ = ay
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = V + aw
	L = l2 + l3<<2 - 4
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ax != 0 {
		goto u
	}
	W = 0
v:
	n = l2
	o = V
	R = W
j:
	if R != 0 {
		goto w
	}
	s = n
	t = o
h:
	if uint32(j) <= uint32(t) {
		K = s
		B = t
		goto d
	}
	if uint32(L) <= uint32(s) {
		K = s
		B = t
		goto d
	}
	c = s
	g = t
x:
	u = g + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k == 27 {
		goto y
	}
	aj = base.I32_extend8_s(k)
	if 0 <= aj {
		goto z
	}
	if uint32((aj+95)&255) <= 62 {
		goto A
	}
	if u == j {
		goto B
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	h = g + 2
	ak = 1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(ak)%32))+uint32(_consts[24]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(k<<(uint(ak)%32))+uint32(_consts[25]))))
	b = aD + aE
	if uint32(b) <= 137 {
		goto C
	}
	if uint32(b-10153) <= 908 {
		goto D
	}
	if uint32(b-1128) <= 93 {
		J = b<<1 + 22137952
		goto f
	}
	if 7807 < uint32(b) {
		goto E
	}
k:
	J = b<<1 + 22056768
f:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if at != 0 {
		goto F
	}
	au = -1
G:
	i = c
	l = au
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	s = i + 4
	t = h
	goto h
u:
	W = 1
	goto v
H:
	return (K - l2) >> 2
w:
	if uint32(j) <= uint32(o) {
		F = n
		G = o
		goto g
	}
	if uint32(L) <= uint32(n) {
		F = n
		G = o
		goto g
	}
	f = n
	w = o
I:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S == 15 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = (S - 33) & 255
	ay = base.B2i32(89 < uint32(p))
	if 89 < uint32(p) {
		goto l
	}
	if x != 71 {
		goto l
	}
	y = 10528
e:
	z = y + S
	C = z - 33
	if uint32(z-10186) <= 184 {
		goto K
	}
	if uint32(z-10562) <= 171 {
		goto L
	}
	if 156 < uint32(z-10938) {
		goto i
	}
	if uint32(z-11043) <= 9 {
		goto M
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[26]))))
	if 61440 < uint32(E) {
		goto N
	}
	if 57344 < uint32(E) {
		goto O
	}
	ab = E
P:
	N = ab
m:
	if N != 0 {
		r = f
		A = N
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	F = f + 4
	G = w + 1
g:
	n = F
	o = G
	R = 0
	goto j
Q:
	F = T
	G = w + 1
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	F = f
	G = w + 1
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	af = w + 1
	T = r + 4
	if base.B2i32(uint32(af) < uint32(j))&base.B2i32(uint32(T) < uint32(L)) != 0 {
		f = T
		w = af
		goto I
	}
	goto Q
N:
	r = f
	A = E | 65536
	goto c
R:
	r = f
	A = q | 65536
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	r = f + 4
	A = ad
	goto c
o:
	ac = 8419
	if q == 0 {
		r = f
		A = ac
		goto c
	}
	ad = ac
	ae = q
	goto n
l:
	if 89 < uint32(p) {
		goto S
	}
	if x == 69 {
		y = 10152
		goto e
	}
S:
	if 89 < uint32(p) {
		goto T
	}
	if x == 70 {
		y = 10246
		goto e
	}
T:
	if 76 < uint32(p) {
		goto U
	}
	if x == 79 {
		y = 10622
		goto e
	}
U:
	if 75 < uint32(p) {
		goto V
	}
	if x == 80 {
		y = 10904
		goto e
	}
V:
	if 61 < uint32(p) {
		goto i
	}
	if x != 81 {
		goto i
	}
	y = 10998
	goto e
K:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[27]))))
	if C == 10263 {
		goto o
	}
	if uint32(z-10308) < 10 {
		goto o
	}
	if 61440 < uint32(q) {
		goto R
	}
	if 57344 < uint32(q) {
		goto W
	}
	X = q
X:
	N = X
	goto m
W:
	X = q | 983040
	goto X
L:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[28]))))
	if !(uint32(D) <= 61440) {
		r = f
		A = D | 65536
		goto c
	}
	if 57344 < uint32(D) {
		goto Y
	}
	Y = D
Z:
	N = Y
	goto m
Y:
	Y = D | 983040
	goto Z
M:
	Z = C << 1
	az = int32(*(*int8)(unsafe.Add(a, uint32(Z)+uint32(_consts[29]))))
	aa = 127397
	aA = int32(*(*int8)(unsafe.Add(a, uint32(Z)+uint32(_consts[30]))))
	ad = az + aa
	ae = aA + aa
	goto n
O:
	ab = E | 983040
	goto P
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - B
	goto H
d:
	goto aa
ab:
	K = Q
	B = d
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Q = c + 4
	if uint32(j) <= uint32(d) {
		K = Q
		B = d
		goto d
	}
	if uint32(Q) < uint32(L) {
		c = Q
		g = d
		goto x
	}
	goto ab
y:
	O = -1
	if u == j {
		goto ac
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ag = g + 2
	if base.B2i32(aB == 36)&base.B2i32(ag != j) == 0 {
		goto ad
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	U = g + 3
	ai = ah - 69
	if 12 < uint32(ai) {
		d = U
		e = O
		goto a
	}
	if int32(1)<<(uint(ai)%32)&7175 == 0 {
		d = U
		e = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
	n = c
	o = U
	R = 1
	goto j
ac:
	d = u
	e = O
	goto a
ad:
	d = ag
	e = O
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	s = c + 4
	t = u
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 65216
	s = c + 4
	t = u
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	K = c + 4
	B = u
	goto d
ae:
	i = c
	l = I | 65536
	goto b
af:
	av = -1
	if uint32(k-253) < 3 {
		goto p
	}
	if k == 160 {
		goto p
	}
	if k != 128 {
		d = h
		e = av
		goto a
	}
p:
	d = u
	e = av
	goto a
q:
	i = c
	l = b + 48508
	goto b
ag:
	if 1879 < uint32(b-8836) {
		goto af
	}
	goto q
E:
	if uint32(b-8272) <= 375 {
		J = b<<1 + 22124192
		goto f
	}
	if 387 < uint32(b-10716) {
		goto ag
	}
	J = b<<1 + 22120056
	goto f
C:
	switch b - 31 {
	case 0:
		d = h
		e = 65340
		goto a
	case 1:
		goto ah
	case 2:
		goto ai
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto k
	case 29:
		goto aj
	case 49:
		goto ak
	case 50:
		goto al
	default:
	}
	if b != 137 {
		goto k
	}
	d = h
	e = 65506
	goto a
al:
	d = h
	e = 65505
	goto a
ak:
	d = h
	e = 65504
	goto a
aj:
	d = h
	e = 65293
	goto a
ai:
	d = h
	e = 8741
	goto a
ah:
	d = h
	e = 65374
	goto a
D:
	if uint32(b) <= 10337 {
		goto am
	}
	if uint32(b-10529) <= 171 {
		goto an
	}
	if 156 < uint32(b-10905) {
		goto ao
	}
	if uint32(b-11010) <= 9 {
		goto ap
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[26]))))
	if 61440 < uint32(I) {
		goto ae
	}
	if 57344 < uint32(I) {
		goto aq
	}
	ap = I
ar:
	P = ap
r:
	if P != 0 {
		i = c
		l = P
		goto b
	}
ao:
	if 387 < uint32(b-10716) {
		goto q
	}
	J = b<<1 + 22120056
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	i = c + 4
	l = ar
	goto b
t:
	aq = 8419
	if v == 0 {
		i = c
		l = aq
		goto b
	}
	ar = aq
	as = v
	goto s
am:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[27]))))
	if b == 10263 {
		goto t
	}
	if uint32(b-10275) < 10 {
		goto t
	}
	if 57344 < uint32(v) {
		goto as
	}
	al = v
at:
	if uint32(v) <= 61440 {
		P = al
		goto r
	}
	i = c
	l = v | 65536
	goto b
as:
	al = v | 983040
	goto at
an:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[28]))))
	if !(uint32(H) <= 61440) {
		i = c
		l = H | 65536
		goto b
	}
	if 57344 < uint32(H) {
		goto au
	}
	am = H
av:
	P = am
	goto r
au:
	am = H | 983040
	goto av
ap:
	an = b << 1
	aF = int32(*(*int8)(unsafe.Add(a, uint32(an)+uint32(_consts[29]))))
	ao = 127397
	aG = int32(*(*int8)(unsafe.Add(a, uint32(an)+uint32(_consts[30]))))
	ar = aF + ao
	as = aG + ao
	goto s
aq:
	ap = I | 983040
	goto ar
F:
	au = at
	goto G
}
func Fn4308(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, a8, b, G, U, a9, w, ba, V, W, bb, X, x, Y, bc, bd int32
	var Z, y, H, aa, ab, be, ac, ad, bf, o, p, q, r, bg, bh, k int32
	var d, ae, bi, I, bj, af, J, K, z, ag, bk, ah, ai, aj, ak, bl int32
	var s, A, al, bm, bn, bo, am, an, ao, bp, ap, bq, br, bs, bt, l int32
	var bu, g, bv, aq, ar, bw, bx, t, B, as, by, bz, bA, bB, at, bC int32
	var au, bD, bE, bF, L, av, aw, ax, bG, ay, h, bH, az, aA, bI, aB int32
	var f, C, aC, D, bJ, bK, bL, e, aD, aE, aF, aG, aH, bM, u, bN int32
	var bO, c, aI, aJ, bP, bQ, bR, bS, aK, bT, aL, bU, bV, bW, aM, bX int32
	var bY, bZ, b0, aN, b1, b2, b3, i, j, n, aO, N, b4, O, b5, b6 int32
	var b7, b8, aP, b9, ca, cb, aQ, cc, P, aR, aS, cd, E, aT, aU, aV int32
	var aW, ce, cf, cg, ch, aX, aY, Q, ci, aZ, cj, R, ck, S, cl, cm int32
	var F, a0, a1, a2, a3, cn, co, cp, cq, a4, cr, cs, a5, ct, a6, cu int32
	var a7, cv int32
	var T int64
	v = 0
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-4) <= 4294967292 {
		goto s
	}
	w = l0 + 48
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ba != 6 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if X != 0 {
		x = X
		goto g
	}
	Z = 0
u:
	y = Z + 16
	if G == 1 {
		goto v
	}
	H = l0 - -64
	aa = 9
	ab = 6
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if be != 7 {
		goto w
	}
	ac = 3
	if G != ac {
		k = 0
		goto h
	}
	ad = l0 + 80
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bf == 7 {
		goto x
	}
	o = ab
	p = aa
	q = ac
	r = ad
d:
	Fn9530(m, p, q, 0, o, r)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	return
y:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -4294967295
	Fn11874(m, a7, 9229755, b - -64)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	Fn11874(m, a6, 9229755, b+48)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	Fn11874(m, a5, 9229755, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9538(m, 2, 8413736, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto e
i:
	Fn9443(m, a4)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
j:
	cl = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn12059(m, y, S, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[33])) = F
	a0 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a0 == 0 {
		goto B
	}
	a2 = a0
C:
	if uint32(F) <= 76 {
		goto D
	}
	a3 = 0
E:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[35]))))
	co = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	cp = Fn27883(m, cn+24459168, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn8929(m, 0, 2, 8580330, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a4 = S
	goto i
v:
	R = Fn9462(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	S = R
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ae == 0 {
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bi&4 != 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = bl + 20
	A = 0
	al = ak * 24
G:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s-12))))
	if bm != 0 {
		goto H
	}
	am = A
I:
	an = 24
	ao = al - an
	if ao != 0 {
		s = s + an
		A = am
		al = ao
		goto G
	}
c:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bp) < 2 {
		goto J
	}
	ap = Fn11286(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ap
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if br&64 != 0 {
		l = ap
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bs - 1
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	l = bt
k:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	g = Fn9493(m, bu+2, 4, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	aq = g + 4
	ar = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ar != 0 {
		goto K
	}
	aw = aq
L:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if k == ax {
		S = g
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ay = bG + 1
	h = Fn9493(m, ay, 4, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	az = ay << 2
	if az != 0 {
		goto M
	}
N:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aA != 0 {
		goto O
	}
	aS = h
P:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	Fn12059(m, y, g, h)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[33])) = E
	aT = *(*int32)(unsafe.Add(a, _consts[34]))
	if aT == 0 {
		goto Q
	}
	aV = aT
R:
	if uint32(E) <= 76 {
		goto S
	}
	aW = 0
T:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[35]))))
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	cg = Fn27883(m, ce+24459168, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn8929(m, 0, 2, 8580330, b+16)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
b:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if aX != 0 {
		goto U
	}
V:
	Fn9443(m, h)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a4 = g
	goto i
x:
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = bh
	goto h
s:
	U = 1
	Fn9529(m, U, 3)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		o = v
		p = U
		q = v
		r = v
		goto d
	}
a:
	return
g:
	Y = 16
	bc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bd = Fn28022(m, x+Y)
	a = m.M
	if bc == bd {
		Z = x
		goto u
	}
	o = Y
	p = 9
	q = 1
	r = w
	goto d
t:
	V = 1
	W = Fn9547(m, w, V)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if W != 0 {
		x = W
		goto g
	}
	o = 16
	p = 9
	q = V
	r = w
	goto d
w:
	o = ab
	p = aa
	q = 2
	r = H
	goto d
F:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == ae {
		goto c
	}
	if I == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = 0
	J = bj + 8
	K = af
	z = af
	ag = I << 4
W:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bk != 0 {
		goto X
	}
	ah = z
Y:
	ai = 16
	aj = ag - ai
	if aj != 0 {
		J = J + ai
		K = K + 1
		z = ah
		ag = aj
		goto W
	}
	goto c
X:
	if K != z {
		goto f
	}
	ah = z + 1
	goto Y
H:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if bn != 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s-4)))
	if bo != A {
		goto f
	}
	am = A + 1
	goto I
J:
	l = d
	goto k
K:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	t = bx
	B = aq
	as = ar
Z:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	switch by {
	case 0:
		L = B
		goto l
	default:
	case 6:
		goto m
	}
	bz = Fn11649(m, t)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto m
	}
	Fn9443(m, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
aa:
	aw = L
	goto L
l:
	av = as - 1
	if av != 0 {
		t = t + (bw<<1&8 ^ 24)
		B = L
		as = av
		goto Z
	}
	goto aa
m:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = at + 16
	bD = Fn28022(m, au)
	a = m.M
	if bC == bD {
		*(*int32)(unsafe.Add(a, uint32(B))) = au
		L = B + 4
		goto l
	}
	Fn9538(m, 2, 8540688, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto e
M:
	base.MemoryFill(m, h, int32(0), az)
	goto N
O:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aB = 0
	f = bI
	C = h
	aC = aA
	D = v
ab:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bJ&4 != 0 {
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = bK
	aD = bL
	aE = D
	aF = f + 24
ad:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aG != 6 {
		goto ae
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bN&64 != 0 {
		c = u
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bO + 1
	c = u
n:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = c + 16
	bP = Fn28022(m, aJ)
	a = m.M
	if aI != bP {
		goto af
	}
	if e == 0 {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bX = Fn28022(m, e+16)
	a = m.M
	if aM != bX {
		goto ah
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b2&64 == 0 {
		goto ai
	}
aj:
	i = aM
	j = aI
	n = e
ak:
	if i == -1 {
		goto A
	}
	aO = i + 1
	T = base.I64_extend_i32_u(aO) + base.I64_extend_i32_u(j)
	if 4294967296 <= uint64(T) {
		goto z
	}
	if T == 4294967295 {
		goto y
	}
	N = Fn9490(m, base.I32_wrap_i64(T)+1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if i == 0 {
		goto o
	}
	if i == 0 {
		goto o
	}
	base.MemoryCopy(m, N, n+16, i)
o:
	O = i + N
	b5 = 61
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(b5)
	if j == 0 {
		goto p
	}
	if j == 0 {
		goto p
	}
	base.MemoryCopy(m, O+1, aJ, j)
p:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(O+j+1))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(C))) = N
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if b7&64 != 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto q
	}
	Fn9443(m, n)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
q:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ca&64 != 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = cb - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto r
	}
	Fn9443(m, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
r:
	P = C + 4
al:
	aR = aC - 1
	if aR != 0 {
		aB = e
		f = aF
		C = P
		aC = aR
		D = aE
		goto ab
	}
	aS = P
	goto P
ac:
	e = aB
	aD = D
	aE = D + 1
	aF = f + 16
	goto ad
ae:
	if aG == 0 {
		P = C
		goto al
	}
	aH = Fn11650(m, f)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if aH != 0 {
		c = aH
		goto n
	}
	goto b
af:
	Fn9538(m, 3, 8540777, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bR&64 != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = bS - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
ag:
	aL = Fn11648(m, aD)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	i = bW
	j = bV
	n = aL
	goto ak
ah:
	Fn9538(m, 3, 8540836, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bZ&64 != 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 + 1
	goto aj
Q:
	aU = 25711880
	*(*int32)(unsafe.Add(a, _consts[34])) = aU
	aV = aU
	goto R
S:
	aW = E
	goto T
U:
	aY = aX
	Q = h + 4
am:
	Fn9443(m, aY)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aZ != 0 {
		aY = aZ
		Q = Q + 4
		goto am
	}
	goto V
B:
	a1 = 25711880
	*(*int32)(unsafe.Add(a, _consts[34])) = a1
	a2 = a1
	goto C
D:
	a3 = F
	goto E
}
func Fn4792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, S, b, T, j, p, U, q, r, k, V, W, s, t, X, Y int32
	var Z, aa, ab, u, l, ac, ad, v, ae, af, w, ag, ah, ai, aj, ak int32
	var f, h, x, al, y, am, z, an, A, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, B, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, C, D, E int32
	var n, i, aX, F, d, aY, aZ, a0, G, a1, a2, H, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, I, J, bp, bq, br, bs, K, bt, bu, L, e, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, N, bI, bJ, bK, bL, bM int32
	var bN, bO, O, P, Q, bP, bQ, bR, bS, bT, bU, bV, bW, o, R, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, ag, ao, av, aG, aR, a9, bj, by, bP, bR, bV, b1, b5, ce, ci
	_, _ = ck, cs
	g = 0
	S = m.G0
	b = S - 400
	m.G0 = b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if T&16 != 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	q = base.B2i32(U == 47)
	r = p - q
	if uint32(r) < 5 {
		goto c
	}
	k = j + 16 + q
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if V^1634234414|(W^114) != 0 {
		goto c
	}
	if r == 5 {
		c = g
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if s == 47 {
		c = g
		goto b
	}
	if s == 92 {
		c = g
		goto b
	}
c:
	t = Fn9462(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 47
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aa = Fn11814(m, b+244, Z+16, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ac = *(*int32)(unsafe.Add(a, _consts[32]))
	if ac != 28 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(ad) < 51 {
		goto e
	}
	v = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2 + v
	*(*int32)(unsafe.Add(a, uint32(b))) = l + v
	ae = Fn11852(m, l3, 4096, 8698648, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9443(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 400
	return c
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l2 + 16
	ak = *(*int32)(unsafe.Add(a, uint32(b)+244))
	f = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f
	h = -1
	x = Fn11852(m, b+252, 0, 8562068, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 4096 <= uint32(x) {
		goto n
	}
	if x == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aC = Fn8912(m, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto p
	}
	if l0 != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	B = 0
	aN = Fn9266(m, aM, B, b+256, B)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aP + 16
	aR = Fn11852(m, l3, 4096, 8500206, b+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9443(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = h
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint32(u) {
		goto m
	}
	goto k
e:
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + w
	ag = Fn11852(m, l3, 4096, 8591160, b+w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+252))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+50)) = uint8(am)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	an = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 16
	if 50 < uint32(an) {
		goto q
	}
	A = 8698570
r:
	ao = Fn11852(m, l3, 4096, A, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9443(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = h
	goto b
q:
	A = 8698648
	goto r
o:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au + 16
	av = Fn11852(m, l3, 4096, 8591160, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9443(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = h
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aE + 16
	aG = Fn11852(m, l3, 4096, 8493022, b+208)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9443(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = h
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+252))
	E = u - 1
	n = 0
	if E == n {
		d = n
		goto g
	}
	i = E
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i+(f-1)))))
	if 47 != aX {
		goto t
	}
	d = f + i - 1
g:
	if d != 0 {
		goto u
	}
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(C+D))) = uint8(aZ)
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	G = 0
	a1 = Fn9266(m, a0, G, b+256, G)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != -1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+252))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if a3&8 != 0 {
		goto w
	}
	bf = Fn9265(m, H, 511, 1, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 16
	bj = Fn11852(m, l3, 4096, 9275372, b - -64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9443(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = -1
	goto b
t:
	F = i - 1
	if F != 0 {
		i = F
		goto s
	}
	d = n
	goto g
u:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(C+D+(d-f)+1))) = uint8(aY)
	goto v
d:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if d != 0 {
		goto x
	}
	bq = 47
	*(*uint8)(unsafe.Add(a, uint32(J+I))) = uint8(bq)
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9443(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if bt&8 != 0 {
		goto z
	}
	L = 0
	e = Fn9269(m, K, 8994876, 8, L, L)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if e == 0 {
		goto A
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+107)))
	if bC&1 != 0 {
		goto B
	}
	N = l1 + 72
C:
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if bI == 0 {
		goto D
	}
E:
	bK = Fn4876(m, l1, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto h
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	bM = Fn4887(m, l1, b+240, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != -1 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	O = bO + 16
	P = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if Q != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	bR = Fn11852(m, l3, 4096, 8599468, b+96)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
H:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn9235(m, e, 3)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = -1
	goto b
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = Fn9265(m, H, a4&511, 1, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a7 + 16
	a9 = Fn11852(m, l3, 4096, 9275372, b+176)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn9443(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = -1
	goto b
x:
	bp = 47
	*(*uint8)(unsafe.Add(a, uint32(J+I+(d-f)+1))) = uint8(bp)
	goto y
i:
	c = 0
	goto b
z:
	Fn9443(m, K)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto i
A:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw + 16
	by = Fn11852(m, l3, 4096, 9280508, b+80)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = -1
	goto b
h:
	o = -1
	R = 0
	bX = Fn4878(m, l1, R, R)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == -1 {
		goto I
	}
	b7 = Fn4876(m, l1, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = Fn9258(m, b7, e, b9, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto J
	}
	ck = Fn9235(m, e, 3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	co = Fn12076(m, cm, cn&511)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == -1 {
		goto K
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto i
B:
	bD = *(*int32)(unsafe.Add(a, _consts[36]))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+224))
	bG = *(*int32)(unsafe.Add(a, uint32(bD+bF*12)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	N = bG + bH<<3
	goto C
D:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if bJ&240 != 0 {
		goto F
	}
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	bP = Fn11852(m, l3, 4096, 8572219, b+112)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto H
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ + 16
	b1 = Fn11852(m, l3, 4096, 8599534, b+128)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn9235(m, e, 3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	c = o
	goto b
J:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc + 16
	ce = Fn11852(m, l3, 4096, 8924510, b+160)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn9235(m, e, 3)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	c = o
	goto b
K:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq + 16
	cs = Fn11852(m, l3, 4096, 8924609, b+144)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn9443(m, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	c = o
	goto b
}
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, o, z, ac, A, bI, B, bJ, bK, ad, bL, ae, e, af, ag, C int32
	var bM, bN, bO, ah, bP, ai, aj, ak, bQ, al, f, bR, bS, bT, bU, am int32
	var bV, j, k, bW, bX, bY, an, bZ, ao, ap, aq, b0, D, p, b1, b2 int32
	var b3, ar, b4, as, at, b5, au, av, E, q, b6, b7, b8, aw, b9, ax int32
	var ay, az, aA, F, G, r, ca, cb, cc, aB, cd, aC, aD, ce, aE, H int32
	var cf, aF, I, s, cg, ch, ci, aG, cj, aH, aI, aJ, ck, aK, aL, J int32
	var K, cl, cm, cn, aM, co, aN, aO, cp, cq, aP, aQ, cr, aR, aS, cs int32
	var ct, cu, aT, b, t, L, aU, N, cv, O, cw, cx, aV, cy, aW, P int32
	var aX, aY, h, cz, cA, cB, cC, aZ, cD, a0, Q, l, cE, cF, cG, a1 int32
	var cH, a2, a3, a4, a5, c, cI, cJ, cK, a6, cL, a7, a8, a9, cM, cN int32
	var n, cO, cP, ba, R, u, cQ, cR, cS, bb, cT, bc, bd, be, bf, S int32
	var v, cU, cV, cW, bg, cX, bh, bi, bj, cY, cZ, c0, bk, T, w, c1 int32
	var c2, c3, bl, c4, bm, bn, bo, c5, bp, U, x, c6, c7, c8, bq, c9 int32
	var br, bs, bt, i, da, y, V, bu, W, db, X, dc, dd, bv, de, bw int32
	var bx, by, bz, df, dg, dh, bA, di, Y, dj, d, bB, bC, Z, aa, dk int32
	var ab, dl, dm, bD, dn, bE, bF, bG, bH, do, dp, dq int32
	var dr, ds, dt, du, dv int64
	var dw float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bJ, bN, bS, bX, b2, b7, cb, ch, cm, cw, cA, cF, cJ, cR, cV, c2
	_, _, _ = c7, dc, dl
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = Fn28022(m, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto f
	}
	B = o
g:
	bJ = Fn11745(m, l0, B, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ad
	e = B
	af = bL
h:
	if o != 0 {
		goto i
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = e
	C = e + 11
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bM) <= uint32(C) {
		goto k
	}
	ai = e
	aj = ag
l:
	ak = ai + aj
	bQ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ak)+23)) = bQ
	dr = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = dr
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = C
	if g&7 != 0 {
		goto m
	}
n:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aP == 10 {
		goto o
	}
	aR = l2
	aS = aP
p:
	switch aS&255 - 2 {
	case 0, 1, 16:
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
	case 17:
		goto C
	default:
		aT = 8710982
	}
D:
	b = aT
b:
	t = Fn28022(m, b)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto E
	}
	O = t
F:
	cw = Fn11745(m, l0, O, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = aV
	P = O
	aX = cy
G:
	if t != 0 {
		goto H
	}
I:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = P
	h = P + 1
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cz) <= uint32(h) {
		goto J
	}
	aZ = aY
K:
	cD = 32
	*(*uint8)(unsafe.Add(a, uint32(aZ+h+15))) = uint8(cD)
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = h
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = Q + h
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cE) <= uint32(l) {
		goto L
	}
	a2 = h
	a3 = a0
M:
	if Q != 0 {
		goto N
	}
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = l
	c = l + 5
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cI) <= uint32(c) {
		goto P
	}
	a7 = a5
	a8 = l
Q:
	a9 = a8 + a7
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(a9)+20)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = cN
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch cO - 2 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	}
	i = Fn11655(m, l2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		goto W
	}
	X = y
X:
	dc = Fn11745(m, l0, X, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bv
	bx = X
	by = de
Y:
	if y != 0 {
		goto Z
	}
aa:
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = bx
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if dg&64 != 0 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = dh - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto d
	}
	Fn9443(m, i)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == 0 {
		goto ab
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bC = Y
	Z = dj
ac:
	aa = Z + 3
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(dk) {
		bE = bC
		bF = aa
		bG = Z
		goto ad
	}
	ab = aa
ae:
	dl = Fn11745(m, l0, ab, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dn = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = bD
	bF = ab
	bG = dn
ad:
	bH = bE + bG
	do = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(bH)+18)) = uint8(do)
	dp = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(bH)+16)) = uint16(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = bF
	return
f:
	ac = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = ac + o
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(bI) {
		ae = z
		e = A
		af = ac
		goto h
	}
	B = A
	goto g
a:
	return
i:
	base.MemoryCopy(m, ae+af+16, l3, o)
	goto j
k:
	bN = Fn11745(m, l0, C, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = bP
	aj = ah
	goto l
m:
	f = e + 12
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bR) <= uint32(f) {
		goto af
	}
	am = al
ag:
	bV = 60
	*(*uint8)(unsafe.Add(a, uint32(am+f+15))) = uint8(bV)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	if g&1 != 0 {
		goto ah
	}
	if g&2 == 0 {
		goto ai
	}
	av = j
	E = f
aj:
	q = E + 13
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b6) <= uint32(q) {
		goto ak
	}
	ax = av
	ay = E
al:
	az = ay + ax
	dt = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(az)+21)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = du
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = q
	F = q
	G = aA
am:
	if g&4 == 0 {
		H = G
		goto e
	}
	r = F + 2
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ca) <= uint32(r) {
		goto an
	}
	aC = G
	aD = F
ao:
	ce = 8236
	*(*uint16)(unsafe.Add(a, uint32(aD+aC)+16)) = uint16(ce)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = r
	aF = aE
	I = r
ap:
	s = I + 10
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cg) <= uint32(s) {
		goto aq
	}
	aH = aF
	aI = I
ar:
	aJ = aI + aH
	ck = int32(*(*uint16)(unsafe.Add(a, _consts[45])))
	*(*uint16)(unsafe.Add(a, uint32(aJ)+24)) = uint16(ck)
	dv = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = dv
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = s
	aL = aK
	J = s
as:
	K = J + 2
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cl) <= uint32(K) {
		goto at
	}
	aN = aL
	aO = J
au:
	cp = 8254
	*(*uint16)(unsafe.Add(a, uint32(aO+aN)+16)) = uint16(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = K
	goto n
af:
	bS = Fn11745(m, l0, f, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = bU
	goto ag
e:
	cf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aL = H
	J = cf
	goto as
ai:
	if g&4 != 0 {
		aF = j
		I = f
		goto ap
	}
	H = j
	goto e
ah:
	k = e + 22
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bW) <= uint32(k) {
		goto av
	}
	ao = j
	ap = f
aw:
	aq = ap + ao
	b0 = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(aq)+24)) = uint16(b0)
	ds = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = ds
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	if g&2 == 0 {
		F = k
		G = D
		goto am
	}
	p = e + 24
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b1) <= uint32(p) {
		goto ax
	}
	as = D
	at = k
ay:
	b5 = 8236
	*(*uint16)(unsafe.Add(a, uint32(at+as)+16)) = uint16(b5)
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = p
	av = au
	E = p
	goto aj
av:
	bX = Fn11745(m, l0, k, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = an
	ap = bZ
	goto aw
ax:
	b2 = Fn11745(m, l0, p, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = ar
	at = b4
	goto ay
ak:
	b7 = Fn11745(m, l0, q, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = b9
	goto al
an:
	cb = Fn11745(m, l0, r, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	aD = cd
	goto ao
aq:
	ch = Fn11745(m, l0, s, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = aG
	aI = cj
	goto ar
at:
	cm = Fn11745(m, l0, K, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = aM
	aO = co
	goto au
q:
	aT = 8705109
	goto D
x:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b = 8493992
	goto b
B:
	b = 8896023
	goto b
A:
	b = 8891287
	goto b
u:
	b = 8414685
	goto b
z:
	b = 8839066
	goto b
y:
	b = 8839331
	goto b
w:
	b = 8869551
	goto b
t:
	b = 8758555
	goto b
s:
	b = 8494133
	goto b
r:
	b = 8459864
	goto b
v:
	cs = *(*int32)(unsafe.Add(a, uint32(aR)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	b = cu + 16
	goto b
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	aR = aQ + 8
	aS = cr
	goto p
E:
	aU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = aU + t
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(cv) {
		aW = L
		P = N
		aX = aU
		goto G
	}
	O = N
	goto F
H:
	base.MemoryCopy(m, aW+aX+16, b, t)
	goto I
J:
	cA = Fn11745(m, l0, h, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = cC
	goto K
L:
	cF = Fn11745(m, l0, l, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = cH
	a3 = a1
	goto M
N:
	a4 = 16
	base.MemoryCopy(m, a2+a3+a4, l1+a4, Q)
	goto O
P:
	cJ = Fn11745(m, l0, c, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = a6
	a8 = cL
	goto Q
c:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = d
	bC = bB
	Z = d
	goto ac
S:
	c5 = *(*int32)(unsafe.Add(a, _consts[5]))
	bp = *(*int32)(unsafe.Add(a, uint32(c5)+244))
	U = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	x = U + c
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c6) <= uint32(x) {
		goto az
	}
	br = c
	bs = n
aA:
	if U == 0 {
		d = x
		goto c
	}
	bt = 16
	base.MemoryCopy(m, br+bs+bt, bp+bt, U)
	d = x
	goto c
R:
	c0 = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = *(*int32)(unsafe.Add(a, uint32(c0)+240))
	T = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	w = T + c
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c1) <= uint32(w) {
		goto aB
	}
	bm = c
	bn = n
aC:
	if T == 0 {
		d = w
		goto c
	}
	bo = 16
	base.MemoryCopy(m, bm+bn+bo, bk+bo, T)
	d = w
	goto c
T:
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn11748(m, l0, dw, cY, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto d
U:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	v = S + c
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cU) <= uint32(v) {
		goto aD
	}
	bh = c
	bi = n
aE:
	if S == 0 {
		d = v
		goto c
	}
	bj = 16
	base.MemoryCopy(m, bh+bi+bj, bf+bj, S)
	d = v
	goto c
V:
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = *(*int32)(unsafe.Add(a, uint32(cP)+208))
	R = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	u = R + c
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cQ) <= uint32(u) {
		goto aF
	}
	bc = c
	bd = n
aG:
	if R == 0 {
		d = u
		goto c
	}
	be = 16
	base.MemoryCopy(m, bc+bd+be, ba+be, R)
	d = u
	goto c
aF:
	cR = Fn11745(m, l0, u, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = cT
	bd = bb
	goto aG
aD:
	cV = Fn11745(m, l0, v, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = cX
	bi = bg
	goto aE
aB:
	c2 = Fn11745(m, l0, w, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = c4
	bn = bl
	goto aC
az:
	c7 = Fn11745(m, l0, x, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = c9
	bs = bq
	goto aA
W:
	bu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = bu + y
	db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(db) {
		bw = V
		bx = W
		by = bu
		goto Y
	}
	X = W
	goto X
Z:
	bz = 16
	base.MemoryCopy(m, bw+by+bz, i+bz, y)
	goto aa
ab:
	ab = 3
	goto ae
}
func Fn6323(m *base.Module) int32 {
	a := m.M
	var C, j, b, D, u, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, E, aA, aB, aC, aD, aE, f, aF, aG, aH, F, aI, aJ, aK int32
	var G, aL, aM, aN, aO, aP, aQ, aR, aS, H, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, I, a1, a2, n, a3, a4, J, a5, a6, a7, a8, K, a9, ba int32
	var bb, bc, bd, be, bf, bg, L, bh, bi, bj, bk, bl, bm, bn, o, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, d, bR, bS, bT int32
	var bU, N, bV, bW, bX, bY, O, bZ, g, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, k, ca, cb, P, cc, h, cd, ce, cf, cg, ch, p, ci int32
	var cj, Q, ck, i, R, cl, S, cm, T, U, v, V, w, x, cn, W int32
	var co, e, cp, cq, X, y, Y, q, z, cr, Z, r, cs, ct, cu, cv int32
	var aa, A, cw, s, c int32
	var cx, cy, ab, ac, ad, t, l, ae, af, B, ag, ah, ai, aj, ak, al int64
	var am, cz, cA int64
	_, _, _, _, _, _, _, _ = ay, aR, a6, bf, bv, bJ, b8, cg
	C = 0
	j = m.G0
	b = j + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[50])) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	if D == C {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, _consts[52]))
	ap = *(*int32)(unsafe.Add(a, _consts[53]))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, 25551652, ao, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, _consts[54]))
	if f != 0 {
		goto q
	}
r:
	aJ = *(*int32)(unsafe.Add(a, _consts[51]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	G = m.T0[aK].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = G
	if G == 0 {
		goto s
	}
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aY != 0 {
		goto j
	}
c:
	o = -1
	bo = Fn6319(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == -1 {
		goto t
	}
	Fn6324(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[54]))
	bz = *(*int32)(unsafe.Add(a, _consts[56]))
	bA = *(*int32)(unsafe.Add(a, _consts[51]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25551652, by, j+-4, bz)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == -1 {
		goto u
	}
	bQ = m.G0
	d = bQ - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = -1
	bR = *(*int32)(unsafe.Add(a, _consts[57]))
	if bR == 0 {
		goto v
	}
w:
	bT = *(*int32)(unsafe.Add(a, _consts[58]))
	if bT <= 0 {
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bU == 0 {
		goto x
	}
y:
	cA = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cA
	b1 = *(*int32)(unsafe.Add(a, _consts[61]))
	b2 = Fn4976(m, d+8, 0, b1-1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b4 <= b2 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[56]))
	b6 = *(*int32)(unsafe.Add(a, _consts[51]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+24))
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, 25551652, b5, d+44)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
d:
	m.G0 = d + 48
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	if k != 0 {
		goto z
	}
A:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h == 0 {
		goto e
	}
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if cd == 1 {
		goto B
	}
C:
	cg = Fn6325(m, h)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ci&64 != 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = cj - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		goto e
	}
	Fn9443(m, p)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[64]))
	if i != 0 {
		goto D
	}
E:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	if U != 0 {
		e = U
		goto f
	}
	v = 0
	V = *(*int32)(unsafe.Add(a, _consts[66]))
	if V == v {
		e = v
		goto f
	}
	w = V
F:
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		goto G
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if W != 0 {
		w = W
		goto F
	}
	e = v
f:
	if e == 0 {
		c = T
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cp&64 == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[64])) = e
	X = *(*int32)(unsafe.Add(a, _consts[67]))
	if X != -1 {
		s = X
		goto g
	}
	y = 0
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
	if Y == y {
		s = y
		goto g
	}
	q = Y
K:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if z != 0 {
		goto L
	}
M:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if Z != 0 {
		q = Z
		goto K
	}
	s = y
g:
	*(*int32)(unsafe.Add(a, _consts[68])) = s
	c = T
b:
	m.G0 = b - -64
	return c
o:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = u
	Fn8929(m, u, 2, 8666005, u)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		c = -1
		goto b
	}
a:
	return 0
p:
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	if at == 2 {
		goto N
	}
O:
	E = -1
	aA = *(*int32)(unsafe.Add(a, _consts[69]))
	if aA != 0 {
		c = E
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[51]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	Fn8929(m, 0, 2, 9246027, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = E
	goto b
N:
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	if au == 0 {
		goto P
	}
Q:
	aw = *(*int32)(unsafe.Add(a, _consts[51]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	goto O
P:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if av&1 == 0 {
		goto R
	}
	goto Q
j:
	bn = 1
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(bn)
	goto c
S:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if aZ != 1 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
	I = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if I == 0 {
		goto c
	}
	a1 = m.T0[I].(func(*base.Module, int32, int32) int32)(m, 25551652, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != -1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if a3&64 != 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	J = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto k
	}
	Fn9443(m, n)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
k:
	a6 = 25551608
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[51]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	K = m.T0[a8].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = K
	if K == 0 {
		goto T
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if bm != 1 {
		goto c
	}
	goto j
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aF != 0 {
		goto S
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aG&64 != 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	F = aH - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto l
	}
	Fn9443(m, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	goto r
s:
	aM = *(*int32)(unsafe.Add(a, _consts[50]))
	if aM == 2 {
		goto U
	}
V:
	H = -1
	aT = *(*int32)(unsafe.Add(a, _consts[69]))
	if aT != 0 {
		c = H
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, _consts[51]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	Fn11878(m, 0, 9246171, j+-48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = H
	goto b
U:
	aN = *(*int32)(unsafe.Add(a, _consts[57]))
	if aN == 0 {
		goto W
	}
X:
	aP = *(*int32)(unsafe.Add(a, _consts[51]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	goto V
W:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if aO&1 == 0 {
		goto Y
	}
	goto X
T:
	ba = *(*int32)(unsafe.Add(a, _consts[50]))
	if ba == 2 {
		goto Z
	}
aa:
	L = -1
	bh = *(*int32)(unsafe.Add(a, _consts[69]))
	if bh != 0 {
		c = L
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk + 16
	Fn11878(m, 0, 9235506, j+-16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c = L
	goto b
Z:
	bb = *(*int32)(unsafe.Add(a, _consts[57]))
	if bb == 0 {
		goto ab
	}
ac:
	bd = *(*int32)(unsafe.Add(a, _consts[51]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	goto aa
ab:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if bc&1 == 0 {
		goto ad
	}
	goto ac
t:
	bq = *(*int32)(unsafe.Add(a, _consts[50]))
	if bq != 2 {
		c = o
		goto b
	}
	br = *(*int32)(unsafe.Add(a, _consts[57]))
	if br == 0 {
		goto ae
	}
af:
	bt = *(*int32)(unsafe.Add(a, _consts[51]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	c = o
	goto b
ae:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if bs&1 == 0 {
		goto ag
	}
	goto af
u:
	bE = *(*int32)(unsafe.Add(a, _consts[50]))
	if bE == 2 {
		goto ah
	}
ai:
	bL = *(*int32)(unsafe.Add(a, _consts[69]))
	if bL != 0 {
		c = o
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, _consts[51]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bO
	Fn8929(m, 0, 2, 9246079, j+-32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c = o
	goto b
ah:
	bF = *(*int32)(unsafe.Add(a, _consts[57]))
	if bF == 0 {
		goto aj
	}
ak:
	bH = *(*int32)(unsafe.Add(a, _consts[51]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
al:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	goto ai
aj:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if bG&1 == 0 {
		goto al
	}
	goto ak
v:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if bS&1 == 0 {
		goto d
	}
	goto w
x:
	N = 16
	bV = Fn4941(m, d+N, N, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != -1 {
		goto am
	}
	ab = Fn4980(m, 25547750)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ac = Fn4980(m, 25547750)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
	ad = ab
	t = ac
an:
	O = *(*int32)(unsafe.Add(a, _consts[73]))
	bZ = m.G0
	g = bZ - 16
	m.G0 = g
	l = 32
	ae = 1132846948
	af = int64(uint64(t) >> (uint(l) % 64))
	B = 4294967295
	ag = 2681009733
	ah = t & B
	ai = ag * ah
	aj = int64(uint64(ai)>>(uint(l)%64)) + ag*af
	ak = ah*ae + aj&B
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = t*2549297995355413924 + ad*4865540595714422341 + ae*af + int64(uint64(aj)>>(uint(l)%64)) + int64(uint64(ak)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(g))) = ai&B | ak<<(uint(l)%64)
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	am = al - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(O))) = am
	cz = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cz + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(al))) + 5220163216168088568
	m.G0 = g + 16
	b0 = 1
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(b0)
	goto y
am:
	cx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cy = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ad = cx
	t = cy
	goto an
z:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ca&64 != 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	P = cb - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto m
	}
	Fn9443(m, k)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	goto A
B:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ce&64 == 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[62])) = h
	goto C
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cf + 1
	goto ap
D:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	S = cl - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto h
	}
	if R&128 != 0 {
		goto aq
	}
	Fn9443(m, i)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	goto E
aq:
	Fn28045(m, i)
	a = m.M
	goto h
ar:
	co = *(*int32)(unsafe.Add(a, uint32(x)+104))
	e = co
	goto f
G:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cn != 1 {
		goto ar
	}
	goto H
I:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
	goto J
as:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto at
	}
	ct = *(*int32)(unsafe.Add(a, _consts[69]))
	if ct == 0 {
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if cu != 149 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cv != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, _consts[74]))
	if aa != 0 {
		A = aa
		goto n
	}
i:
	A = r
n:
	cw = *(*int32)(unsafe.Add(a, uint32(A)+20))
	s = cw
	goto g
L:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cr != 1 {
		goto as
	}
	goto M
at:
	cs = *(*int32)(unsafe.Add(a, uint32(z)+68))
	A = cs
	goto n
}
func Fn7205(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, aY, p, j, aZ, I, a0, J, k, K, a1, T, U, a2, V, W int32
	var a3, a4, a5, X, d, a6, a7, Y, a8, e, Z, a9, ba, f, v, bb int32
	var bc, bd, be, aa, bf, ab, bg, z, ac, bh, bi, ad, ae, bj, af, bk int32
	var bl, bm, bn, bo, bp, ag, bq, g, br, bs, A, ah, ai, bt, bu, q int32
	var L, w, aj, bv, ak, bw, r, N, bx, by, bz, al, O, am, an, ao int32
	var bA, B, ap, aq, bB, c, bC, bD, ar, bE, l, as, at, au, bF, n int32
	var h, bG, av, bH, aw, ax, bI, x, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var ay, bR, az, bS, bT, bU, bV, bW, bX, aA, aB, b, C, aC, aD, aE int32
	var P, o, aF, bY, bZ, b0, b1, b2, D, aG, aH, b3, b4, s, Q, aI int32
	var y, b5, aJ, b6, t, R, b7, b8, b9, aK, S, aL, aM, aN, ca, E int32
	var aO, cb, aP, cc, aQ, i, aR, cd, ce, F, aS, cf, aT, cg, u, ch int32
	var aU, ci, cj, ck, cl, cm, aV, aW, cn int32
	var aX, co, G, cp, cq, cr int64
	_, _, _ = bW, cj, cl
	H = 0
	aY = m.G0
	p = aY - 32
	m.G0 = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aZ&8 != 0 {
		goto n
	}
	if j != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
c:
	m.G0 = p + 32
	return
n:
	I = 0
	Fn9530(m, 10, j, I, I, I)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		goto c
	}
b:
	return
o:
	J = l0 + 48
	k = J
	K = H
	aX = 0
p:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if a1 != 7 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(a7)+24)))
	G = aX + co
	Y = K + 1
	if j != Y {
		k = k + 16
		K = Y
		aX = G
		goto p
	}
	if 33554432 <= uint64(G) {
		goto r
	}
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	if j != 2 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a9 == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if ba != 0 {
		goto d
	}
	f = e
	v = J
t:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bb&4 != 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ab != 0 {
		goto v
	}
w:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if af&65280 == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + 1
	goto c
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if T == 10 {
		goto x
	}
	V = k
	W = T
y:
	switch W&255 - 2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8, 9, 13, 15:
		goto H
	case 10:
		goto I
	case 11:
		goto J
	case 12:
		goto K
	case 14:
		goto L
	case 16:
		goto M
	case 17:
		goto N
	default:
		X = 8710982
	}
O:
	d = X
a:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	Fn9537(m, K+1, 8678550, p+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto c
M:
	X = 8705109
	goto O
A:
	d = 8780740
	goto a
z:
	d = 8800673
	goto a
H:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	d = 8493992
	goto a
L:
	d = 8896023
	goto a
K:
	d = 8891287
	goto a
E:
	d = 8414685
	goto a
J:
	d = 8839066
	goto a
I:
	d = 8839331
	goto a
G:
	d = 8869551
	goto a
D:
	d = 8758555
	goto a
C:
	d = 8494133
	goto a
B:
	d = 8459864
	goto a
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	d = a5 + 16
	goto a
x:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = U + 8
	W = a2
	goto y
r:
	*(*int32)(unsafe.Add(a, uint32(p))) = 33554432
	Fn11878(m, 0, 8431914, p)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto c
d:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bl&4 != 0 {
		goto P
	}
	c = Fn11264(m, base.I32_wrap_i64(G))
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Fn11272(m, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ar == 0 {
		b = c
		C = H
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bE
	as = ar * 24
Q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if at == 0 {
		goto h
	}
	if at != 10 {
		n = l
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	if bF != 1 {
		n = l
		goto i
	}
	n = au + 8
i:
	h = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if bG != 0 {
		goto R
	}
S:
	if h != 0 {
		goto T
	}
	bW = Fn11309(m, c, n)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
h:
	aA = 24
	aB = as - aA
	if aB != 0 {
		l = l + aA
		as = aB
		goto Q
	}
	b = c
	C = H
e:
	if j != 1 {
		goto U
	}
V:
	if C == 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn + 1
	goto c
s:
	f = Z
	v = l0 - -64
	goto t
u:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bc != bd {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if aa&65280 == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
	goto c
v:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = bg + 20
	ac = ab * 24
W:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z-12))))
	if bh != 0 {
		goto X
	}
Y:
	ad = 24
	ae = ac - ad
	if ae != 0 {
		z = z + ad
		ac = ae
		goto W
	}
	goto w
X:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if bi == 0 {
		goto d
	}
	goto Y
P:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bm != bn {
		goto f
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if bo == 0 {
		goto f
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bp&192 != 0 {
		goto f
	}
	ag = 1
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq == ag {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		b = e
		C = ag
		goto e
	}
f:
	g = Fn11264(m, base.I32_wrap_i64(G))
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Fn11270(m, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ah != 0 {
		goto Z
	}
	B = A
	ap = A
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aq
	bB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bB + (B - ap)
	b = g
	C = aq
	goto e
Z:
	ai = 4
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = bt
	L = A
	w = bu + A<<(uint(ai)%32)
	aj = ah << (uint(ai) % 32)
ab:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	switch bv {
	case 0:
		O = L
		am = w
		goto ac
	default:
	case 10:
		goto ad
	}
	r = q
j:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bx != 0 {
		goto ae
	}
	al = N
af:
	cp = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	O = L + 1
	am = w + 16
ac:
	an = 16
	ao = aj - an
	if ao != 0 {
		q = q + an
		L = O
		w = am
		aj = ao
		goto ab
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = O
	ap = bA
	goto aa
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bw != 1 {
		r = q
		goto j
	}
	r = ak + 8
	goto j
ae:
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = by + 1
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	al = bz
	goto af
R:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	bH = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bH + 1
	goto S
T:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + 1
	cq = *(*int64)(unsafe.Add(a, uint32(n)))
	ax = aw * 24
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = ax + bI
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(x))) = cq
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bK&64 != 0 {
		goto ag
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL & -17
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bM&64 == 0 {
		goto ah
	}
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bO == 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
		bQ = Fn11775(m, h+16, bP)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = bQ
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = h
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ay
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = (ay | bR) << 2
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(az+bS)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bU+az))) = ax
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bV + 1
	goto h
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bN + 1
	goto ai
U:
	aC = 2
	if uint32(j) <= uint32(aC) {
		goto aj
	}
	aD = j
ak:
	aE = aD - 1
	P = l0 - -64
al:
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	aF = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bY&4 == aF {
		goto k
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bZ&4 == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11277(m, b, b0+b1, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aG != 0 {
		goto am
	}
	E = D
	aO = D
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb + (E - aO)
ao:
	aW = aE - 1
	if aW != 0 {
		aE = aW
		P = P + 16
		goto al
	}
	goto V
aj:
	aD = aC
	goto ak
k:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aP != 0 {
		goto ap
	}
aq:
	goto ao
am:
	aH = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = b3
	Q = D
	aI = aG << (uint(aH) % 32)
	y = b4 + D<<(uint(aH)%32)
ar:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	switch b5 {
	case 0:
		S = Q
		aL = y
		goto as
	default:
		t = s
	case 10:
		goto at
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if b7 != 0 {
		goto au
	}
	aK = R
av:
	cr = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	S = Q + 1
	aL = y + 16
as:
	aM = 16
	aN = aI - aM
	if aN != 0 {
		s = s + aM
		Q = S
		aI = aN
		y = aL
		goto ar
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = S
	aO = ca
	goto an
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b6 != 1 {
		t = s
		goto l
	}
	t = aJ + 8
	goto l
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = b9
	goto av
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aQ = aF
	i = cc
	aR = aP
aw:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if cd&4 != 0 {
		goto ax
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = ce
	aS = i + 24
ay:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch cf {
	case 0:
		goto g
	default:
		u = i
	case 10:
		goto az
	}
m:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ch != 0 {
		goto aA
	}
aB:
	if F != 0 {
		goto aC
	}
	cl = Fn11309(m, b, u)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
g:
	aV = aR - 1
	if aV != 0 {
		aQ = F
		i = aS
		aR = aV
		goto aw
	}
	goto aq
ax:
	F = aQ
	aS = i + 16
	goto ay
az:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cg != 1 {
		u = i
		goto m
	}
	u = aT + 8
	goto m
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
	goto aB
aC:
	cj = Fn11293(m, b, F, u)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn7495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8929(m, 0, 2, 8601225, x)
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
	aL = Fn28014(m, l0, aK)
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
	bz = Fn9156(m, l1, x+12)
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
	bD = Fn9474(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	h = bD
x:
	aM = 8865739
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
	bF = Fn27873(m, G)
	a = m.M
	bG = Fn27873(m, au)
	a = m.M
	if bF == bG {
		goto o
	}
	W = F
	X = G
i:
	bH = Fn27873(m, X)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bJ = Fn27873(m, bI)
	a = m.M
	if bH-bJ == 0 {
		af = 1
		goto j
	}
	aR = 8866371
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
	bK = Fn27873(m, I)
	a = m.M
	bL = Fn27873(m, ax)
	a = m.M
	if bK == bL {
		goto p
	}
	Y = H
	Z = I
k:
	bM = Fn27873(m, Z)
	a = m.M
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bO = Fn27873(m, bN)
	a = m.M
	if bM-bO == 0 {
		af = 2
		goto j
	}
	aW = 8865715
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
	bP = Fn27873(m, K)
	a = m.M
	bQ = Fn27873(m, aA)
	a = m.M
	if bP == bQ {
		goto q
	}
	aa = J
	ab = K
l:
	bR = Fn27873(m, ab)
	a = m.M
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bT = Fn27873(m, bS)
	a = m.M
	if bR-bT == 0 {
		af = 3
		goto j
	}
	ac = 0
	a1 = 8866347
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
	bU = Fn27873(m, N)
	a = m.M
	bV = Fn27873(m, aC)
	a = m.M
	if bU == bV {
		goto r
	}
	ad = L
	ae = N
m:
	bW = Fn27873(m, ae)
	a = m.M
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bY = Fn27873(m, bX)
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
	b2 = Fn9499(m, l0)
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
	Fn28045(m, h)
	a = m.M
	E = 0
	goto c
a:
	return 0
u:
	p = aL
	goto v
w:
	bB = Fn9441(m, 144)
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
	b0 = Fn9520(m, l0)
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
	dl = Fn9155(m, 22921780, h, c, 1, dk)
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
	Fn9443(m, i)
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
	Fn9443(m, b)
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
	ap = Fn11258(m, g, 8521735, 16)
	a = m.M
	if ap == 0 {
		goto aa
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if cY == 6 {
		goto ab
	}
	bm = Fn11655(m, ap)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	D = bm
	aq = bm
ac:
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	T = Fn9490(m, c1+1)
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
	Fn9443(m, D)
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
	c8 = Fn9467(m)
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
	am = Fn11258(m, g, 8521735, 16)
	a = m.M
	if am == 0 {
		goto aj
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if cw == 6 {
		goto ak
	}
	bc = Fn11655(m, am)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	A = bc
	an = bc
al:
	cz = *(*int32)(unsafe.Add(a, uint32(an)+12))
	Q = Fn9490(m, cz+1)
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
	Fn9443(m, A)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	n = Q
	t = R
e:
	ao = Fn11258(m, g, 8736192, 11)
	a = m.M
	if ao != 0 {
		goto ao
	}
	B = aG
ap:
	bh = Fn11258(m, g, 8400119, 6)
	a = m.M
	if bh != 0 {
		goto aq
	}
	aI = 0
ar:
	bi = Fn11258(m, g, 8438365, 18)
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
	cN = Fn9499(m, 9352412)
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
	cR = Fn9467(m)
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
	cu = Fn9465(m)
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
	ah = Fn11258(m, g, 8521735, 16)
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
	a7 = Fn11655(m, ah)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	y = a7
	ai = a7
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	O = Fn9490(m, b7+1)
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
	Fn9443(m, y)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	q = P
	k = O
g:
	aj = Fn11258(m, g, 8736192, 11)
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
	Fn9443(m, k)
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
	cl = Fn9466(m)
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
	cp = Fn9500(m, l, r)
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
	Fn9443(m, l)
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
	ch = Fn9499(m, 9352412)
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
	ce = Fn11642(m, aj, 0)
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
	cj = Fn9441(m, 40)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	e = cj
	goto aI
aJ:
	cn = Fn9501(m, l, r)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bb = cn
	goto aK
ay:
	cs = Fn9441(m, 28)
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
	cG = Fn11642(m, ao, 0)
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
	cI = Fn11668(m, bh)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aI = cI
	goto ar
as:
	cK = Fn11668(m, bi)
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
	Fn9443(m, n)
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
	cP = Fn9441(m, 48)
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
	cV = Fn9500(m, i, v)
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
	Fn9443(m, i)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	w = b
	goto b
aY:
	cT = Fn9501(m, i, v)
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
	c6 = Fn9441(m, 44)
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
	dc = Fn9500(m, j, o)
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
	Fn9443(m, j)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	w = d
	goto b
a0:
	da = Fn9501(m, j, o)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bp = da
	goto a1
Z:
	Fn28045(m, b)
	a = m.M
	goto t
s:
	Fn9443(m, h)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	E = 0
	goto c
a2:
	Fn9443(m, ar)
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
	Fn28045(m, ar)
	a = m.M
	goto S
}
func Fn8149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, S, aY, T, aZ, y, U, V, W, a0, X, Y, Z, aa, a1, ab int32
	var ac, a2, a3, i, a4, b, z, ad, q, j, ae, A, c, B, af, ag int32
	var ah, ai, a5, k, aj, ak, al, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, am, br, bs, bt int32
	var bu, bv, g, C, d, bw, D, an, h, r, ao, E, ap, s, aq, F int32
	var ar, t, G, as, u, H, at, v, au, av, aw, ax, ay, I, w, az int32
	var J, aA, K, aB, aC, e, aD, bx, L, by, aE, bz, aF, aG, bA, aH int32
	var bB, bC, aI, aJ, aK, N, bD, x, O, bE, bF, l, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, aL, bO, bP, bQ, n, aM, aN, bR, bS, P, aO, aP int32
	var bT, aQ, bU, bV, bW, o, aR, aS, aT, bX, aU, bY, bZ, b0, b1, b2 int32
	var b3, Q, b4, aV, b5, b6, b7, b8, p, aW, b9, ca, R, cb, aX, cc int32
	_, _, _, _, _ = a8, bo, bG, bK, bU
	f = 0
	S = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aY != S {
		goto p
	}
	y = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto q
	}
	V = 1
	if U == V {
		goto f
	}
	W = Fn9547(m, y, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if W != 0 {
		i = W
		goto g
	}
	X = y
	Y = 9
	Z = V
	aa = 5
r:
	Fn9530(m, Y, Z, 0, aa, X)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	return
d:
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	if aX&65280 == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cc + 1
	goto d
g:
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == 0 {
		p = f
		goto b
	}
	ad = i + 16
	q = ad + z
	j = ad
s:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 13 < uint32(ae) {
		c = j
		goto i
	}
	if int32(1)<<(uint(ae)%32)&9728 == 0 {
		c = j
		goto i
	}
	A = j + 1
	if uint32(A) < uint32(q) {
		j = A
		goto s
	}
	c = A
i:
	if uint32(c) < uint32(q) {
		goto t
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bv != 91 {
		p = f
		goto b
	}
	g = q
e:
	C = g - c
	d = Fn9490(m, C+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	D = 0
	if uint32(g) <= uint32(c) {
		e = D
		goto j
	}
	an = C & 3
	if uint32(c-g) <= 4294967292 {
		goto u
	}
	ax = c
	ay = D
v:
	I = ax
	w = ay
	az = an
w:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if int32(1)<<(uint(J)%32)&9728 != 0 {
		goto x
	}
	aA = 0
y:
	if aA == 0 {
		goto z
	}
	K = w
A:
	aB = 1
	aC = az - aB
	if aC != 0 {
		I = I + aB
		w = K
		az = aC
		goto w
	}
	e = K
j:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(aD)
	bx = m.G0
	L = bx - 32
	m.G0 = L
	if e == aD {
		goto B
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if by != 91 {
		x = d
		O = e
		goto k
	}
	aE = d + e - 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bz != 93 {
		goto C
	}
	x = d + 1
	O = e - 2
k:
	bE = Fn3577(m, 25634244, x, x+O, b - -64)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	l = bE
c:
	if L != 25634232 {
		goto l
	}
	bG = 25634252
	bH = *(*int32)(unsafe.Add(a, _consts[75]))
	bI = Fn2991(m, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = bI
	bK = 25634256
	bL = *(*int32)(unsafe.Add(a, _consts[76]))
	bM = Fn3544(m, bL, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = bM
	aL = *(*int32)(unsafe.Add(a, _consts[77]))
	if aL == 0 {
		goto l
	}
	bO = Fn3537(m, aL)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = bO
l:
	m.G0 = L + 32
	Fn9443(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if l == 0 {
		p = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if n == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aM == 0 {
		goto D
	}
	aN = aM - 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aN
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	P = bR + bS*aN
E:
	if P == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aP = Fn11261(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	if aO != 29 {
		goto F
	}
	o = aQ
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8439155
	if o != 0 {
		goto H
	}
	aR = 9357320
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	if o != 0 {
		goto J
	}
	aS = 9357320
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	if o != 0 {
		goto L
	}
	aT = 9357320
M:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	bX = *(*int32)(unsafe.Add(a, _consts[78]))
	aU = Fn10008(m, bX, 0, 8558726, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	Fn9651(m, bZ, aU, 8515749, 6, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn11805(m, b+80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
n:
	p = -1
b:
	m.G0 = b + 96
	if p == -1 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	Fn9656(m, b9, aW, 8439155, 4, i)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto h
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	Fn9652(m, a2, ac, 8439155, 4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto h
q:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab != 0 {
		i = ab
		goto g
	}
	goto f
p:
	T = 1
	Fn9529(m, T, T)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		X = f
		Y = S
		Z = f
		aa = 0
		goto r
	}
a:
	return
t:
	B = 0
N:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	ag = af - 35
	if int32(1)<<(uint(ag)%32)&268439553 != 0 {
		goto O
	}
	ah = 0
P:
	if ah != 0 {
		goto o
	}
	if af == 92 {
		goto o
	}
	ai = B + 1
	if i+z-c+16 != ai {
		B = ai
		goto N
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a5 != 91 {
		p = f
		goto b
	}
	k = q
Q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 13 < uint32(aj) {
		g = k
		goto e
	}
	if int32(1)<<(uint(aj)%32)&9728 == 0 {
		g = k
		goto e
	}
	ak = k - 1
	if uint32(c) < uint32(ak) {
		k = ak
		goto Q
	}
	g = c
	goto e
o:
	al = Fn11261(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	a7 = *(*int32)(unsafe.Add(a, _consts[79]))
	a8 = Fn9574(m, b+80, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[79]))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9657(m, ba, bb, 8435234, 7, 9357320)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[80]))
	be = Fn9977(m, bd, 8457936)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bg = *(*int32)(unsafe.Add(a, _consts[79]))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	Fn9650(m, bg, bh, bj, b - -64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[79]))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9654(m, bl, bm, 8806039, 7, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn11308(m, al, b+80)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8439155
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9260379
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8457936
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 9260179
	bq = *(*int32)(unsafe.Add(a, _consts[78]))
	am = Fn10008(m, bq, 0, 8558726, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(am)+16))
	Fn9651(m, bs, am, 8515749, 6, b+48)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto n
O:
	ah = base.B2i32(uint32(ag) <= 28)
	goto P
u:
	h = c
	r = D
	ao = C & -4
R:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if int32(1)<<(uint(E)%32)&9728 != 0 {
		goto S
	}
	ap = 0
T:
	if ap == 0 {
		goto U
	}
	s = r
V:
	aq = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h+aq))))
	if aq<<(uint(F)%32)&9728 != 0 {
		goto W
	}
	ar = 0
X:
	if ar == 0 {
		goto Y
	}
	t = s
Z:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if int32(1)<<(uint(G)%32)&9728 != 0 {
		goto aa
	}
	as = 0
ab:
	if as == 0 {
		goto ac
	}
	u = t
ad:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if int32(1)<<(uint(H)%32)&9728 != 0 {
		goto ae
	}
	at = 0
af:
	if at == 0 {
		goto ag
	}
	v = u
ah:
	au = 4
	av = h + au
	aw = ao - au
	if aw != 0 {
		h = av
		r = v
		ao = aw
		goto R
	}
	if an == 0 {
		e = v
		goto j
	}
	ax = av
	ay = v
	goto v
S:
	ap = base.B2i32(uint32(E) <= 13)
	goto T
U:
	*(*uint8)(unsafe.Add(a, uint32(r+d))) = uint8(E)
	s = r + 1
	goto V
W:
	ar = base.B2i32(uint32(F) <= 13)
	goto X
Y:
	*(*uint8)(unsafe.Add(a, uint32(s+d))) = uint8(F)
	t = s + 1
	goto Z
aa:
	as = base.B2i32(uint32(G) <= 13)
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(t+d))) = uint8(G)
	u = t + 1
	goto ad
ae:
	at = base.B2i32(uint32(H) <= 13)
	goto af
ag:
	*(*uint8)(unsafe.Add(a, uint32(u+d))) = uint8(H)
	v = u + 1
	goto ah
x:
	aA = base.B2i32(uint32(J) <= 13)
	goto y
z:
	*(*uint8)(unsafe.Add(a, uint32(w+d))) = uint8(J)
	K = w + 1
	goto A
B:
	x = d
	O = 0
	goto k
C:
	aF = *(*int32)(unsafe.Add(a, _consts[75]))
	if aF == 0 {
		goto ai
	}
	aJ = aF
aj:
	aK = 12
	N = Fn2951(m, aJ)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if N == 0 {
		l = aK
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = 38654705664
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	l = aK
	goto c
ai:
	aG = Fn3536(m, 1, 16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = aG
	aH = 12
	bB = Fn2990(m, aG)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		l = aH
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, _consts[75]))
	if aI == 0 {
		l = aH
		goto c
	}
	aJ = aI
	goto aj
m:
	b2 = Fn11261(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8439155
	Q = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	b4 = *(*int32)(unsafe.Add(a, _consts[78]))
	aV = Fn10008(m, b4, 0, 8558726, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	Fn9651(m, b6, aV, 8515749, 6, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn11805(m, b+80)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto n
D:
	P = 0
	goto E
F:
	bU = Fn8193(m, aP, aO, 9357320, b+48)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = bW
	goto G
H:
	aR = 9260379
	goto I
J:
	aS = o
	goto K
L:
	aT = 9260179
	goto M
}
func Fn10928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, bn, t, G, H, u, o, b, bo, bp, I, bq, J, X, K, v int32
	var w, Y, Z, br, aa, ab, ac, ad, ae, af, L, c, d, ag, ah, bs int32
	var ai, aj, bt, ak, al, bu, am, an, bv, ao, ap, aq, x, bw, bx, y int32
	var by, bz, bA, ar, bB, as, bC, f, at, au, av, bD, N, bE, bF, aw int32
	var bG, bH, bI, bJ, O, bK, bL, bM, g, bN, P, bO, bP, ax, bQ, ay int32
	var j, bR, z, A, n, bS, bT, az, bU, bV, aA, Q, aB, bW, aC, aD int32
	var aE, aF, k, aG, aH, B, aI, aJ, aK, aL, R, aM, aN, aO, aP, S int32
	var aQ, aR, aS, p, aT, aU, aV, bX, bY, C, aW, aX, T, U, aY, aZ int32
	var a0, a1, a2, e, a3, i, a4, a5, V, bZ, b0, a6, a7, b1, b2, b3 int32
	var q, a8, b4, a9, b5, b6, ba, r, bb, b7, bc, b8, bd, b9, ca, be int32
	var cb, cc, cd, D, E, bf, ce, s, cf, bg, cg, ch, ci, cj, ck, h int32
	var bh, cl, bi, bj, cm, cn, co, bk, cp, cq, cr, cs, F, ct, cu, bl int32
	var bm, l int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	_, _, _ = ck, cm, cq
	W = 0
	bn = m.G0
	t = bn - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == W {
		goto m
	}
	b = Fn11264(m, o)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn11270(m, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	I = l0 + 48
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = bq + J<<4
	K = o & 3
	if K == 0 {
		goto n
	}
	v = X
	w = I
	Y = K
o:
	cv = *(*int64)(unsafe.Add(a, uint32(w)))
	Z = 8
	br = *(*int32)(unsafe.Add(a, uint32(w+Z)))
	*(*int32)(unsafe.Add(a, uint32(v+Z))) = br
	*(*int64)(unsafe.Add(a, uint32(v))) = cv
	aa = 16
	ab = w + aa
	ac = v + aa
	ad = Y - 1
	if ad != 0 {
		v = ac
		w = ab
		Y = ad
		goto o
	}
	ae = ac
	af = ab
	L = K + J
p:
	if 3 <= uint32((o-1)&268435455) {
		goto q
	}
	x = L
r:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx + (x - bw)
	y = b
s:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[66])) = by
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bA&16 != 0 {
		goto t
	}
	ar = 216
u:
	bB = *(*int32)(unsafe.Add(a, uint32(bz+ar)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	as = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = as
	bC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if y != 0 {
		goto v
	}
	f = 23161624
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if y != 0 {
		goto x
	}
	at = 7
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = at
	if bC&64 != 0 {
		goto z
	}
	au = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = au
	av = G & 134217728
	if av == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bD == 0 {
		goto B
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bF) < 2 {
		goto C
	}
	aw = Fn11286(m, f)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aw
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bH&64 != 0 {
		O = aw
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bI - 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = bJ
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn11328(m, O, bK, 1894)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
e:
	Fn11577(m, u)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bN == 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = l0
	if H != 0 {
		goto E
	}
	q = t
F:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	a8 = *(*int32)(unsafe.Add(a, _consts[81]))
	if a8 != 0 {
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	a9 = b4
H:
	m.T0[a9].(func(*base.Module, int32, int32))(m, l0, q)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[66])) = b6
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ba != 0 {
		goto I
	}
J:
	if av != 0 {
		goto K
	}
L:
	if q != t {
		goto g
	}
	Fn11805(m, q)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
g:
	D = 1
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	if E == 0 {
		l = D
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bf == 0 {
		l = D
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if ce == 1 {
		l = D
		goto b
	}
	if G&131072 != 0 {
		l = D
		goto b
	}
	if G&2097152 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	bg = cf - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg == 0 {
		goto M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ch&-1008 != 0 {
		goto d
	}
	Fn11215(m, s)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
d:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if cj&4 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = l0
c:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	ct = *(*int32)(unsafe.Add(a, _consts[69]))
	if ct != 0 {
		goto O
	}
	l = F + 28 | 1
b:
	m.G0 = t + 16
	return l
m:
	y = W
	goto s
a:
	return 0
n:
	ae = X
	af = I
	L = J
	goto p
q:
	c = ae
	d = af
	ag = L
P:
	cw = *(*int64)(unsafe.Add(a, uint32(d)))
	ah = 8
	bs = *(*int32)(unsafe.Add(a, uint32(d+ah)))
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = bs
	*(*int64)(unsafe.Add(a, uint32(c))) = cw
	ai = 16
	cx = *(*int64)(unsafe.Add(a, uint32(d+ai)))
	aj = 24
	bt = *(*int32)(unsafe.Add(a, uint32(d+aj)))
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = bt
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = cx
	ak = 32
	cy = *(*int64)(unsafe.Add(a, uint32(d+ak)))
	al = 40
	bu = *(*int32)(unsafe.Add(a, uint32(d+al)))
	*(*int32)(unsafe.Add(a, uint32(c+al))) = bu
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = cy
	am = 48
	cz = *(*int64)(unsafe.Add(a, uint32(d+am)))
	an = 56
	bv = *(*int32)(unsafe.Add(a, uint32(d+an)))
	*(*int32)(unsafe.Add(a, uint32(c+an))) = bv
	*(*int64)(unsafe.Add(a, uint32(c+am))) = cz
	ao = ag + 4
	ap = -64
	aq = d - ap
	if aq != I+o<<4 {
		c = c - ap
		d = aq
		ag = ao
		goto P
	}
	x = ao
	goto r
t:
	ar = 220
	goto u
v:
	f = y
	goto w
x:
	at = 775
	goto y
z:
	au = 6
	goto A
B:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = N
	goto e
C:
	O = f
	goto f
D:
	P = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if P&1 != 0 {
		goto Q
	}
	ax = P
R:
	if ax == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bR) < uint32(j) {
		goto U
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if bY&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay + j*28
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(C) <= uint32(j) {
		goto i
	}
	aW = l0 + j<<4 + 48
	aX = C - j
	T = aX & 7
	if T != 0 {
		goto V
	}
	a1 = aW
	a2 = aX
W:
	if 4294967288 < uint32(j-C) {
		goto i
	}
	e = a1
	a3 = a2
X:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e+120))) = i
	*(*int32)(unsafe.Add(a, uint32(e+104))) = i
	*(*int32)(unsafe.Add(a, uint32(e+88))) = i
	*(*int32)(unsafe.Add(a, uint32(e+72))) = i
	*(*int32)(unsafe.Add(a, uint32(e+56))) = i
	*(*int32)(unsafe.Add(a, uint32(e+40))) = i
	*(*int32)(unsafe.Add(a, uint32(e+24))) = i
	a4 = 8
	*(*int32)(unsafe.Add(a, uint32(e+a4))) = i
	a5 = a3 - a4
	if a5 != 0 {
		e = e + 128
		a3 = a5
		goto X
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if V&1 != 0 {
		goto Y
	}
	a6 = V
Z:
	*(*int32)(unsafe.Add(a, _consts[66])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a6
	a7 = *(*int32)(unsafe.Add(a, _consts[83]))
	if a7 == 7408 {
		goto aa
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b2 | 131072
	m.T0[a7].(func(*base.Module, int32))(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto g
Q:
	bO = *(*int32)(unsafe.Add(a, _consts[84]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+P)))
	ax = bP
	goto R
S:
	Fn10117(m, g)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto T
U:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if bS&1 == 0 {
		goto ab
	}
ac:
	az = z << 4
	bU = *(*int32)(unsafe.Add(a, uint32(A)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+60))
	aA = bU + bV
	if n == aA {
		goto ad
	}
	aD = l0 + az
	aE = (aA - n) << 4
	if n+1 == z {
		goto ae
	}
	aF = z - n
	k = aD
	aG = 0
	aH = aF & -2
af:
	B = k + aE
	aI = 40
	aJ = k + aI
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(B+aI))) = aK
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL
	R = 32
	cA = *(*int64)(unsafe.Add(a, uint32(k+R)))
	*(*int64)(unsafe.Add(a, uint32(B+R))) = cA
	aM = 24
	aN = k + aM
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(B+aM))) = aO
	aP = 16
	cB = *(*int64)(unsafe.Add(a, uint32(k+aP)))
	*(*int64)(unsafe.Add(a, uint32(B+aP))) = cB
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	S = aO | (aG | aK)
	aQ = k - R
	aR = aH - 2
	if aR != 0 {
		k = aQ
		aG = S
		aH = aR
		goto af
	}
	if aF&1 == 0 {
		aV = S
		goto ag
	}
	aS = S
	p = aQ + 32
ah:
	aT = aE + p
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aU
	cC = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = cC
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	aV = aS | aU
ag:
	if aV&65280 == 0 {
		goto j
	}
ai:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bX | 524288
j:
	goto h
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bT + n*28
	goto ac
ad:
	Q = l0 + az + 41
	aB = n - z
aj:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bW != 0 {
		goto ai
	}
	aC = aB + 1
	if aC != 0 {
		Q = Q - 16
		aB = aC
		goto aj
	}
	goto j
ae:
	aS = 0
	p = aD + 32
	goto ah
V:
	U = aW
	aY = T
ak:
	*(*int32)(unsafe.Add(a, uint32(U+8))) = 0
	aZ = U + 16
	a0 = aY - 1
	if a0 != 0 {
		U = aZ
		aY = a0
		goto ak
	}
	a1 = aZ
	a2 = C - j - T
	goto W
Y:
	bZ = *(*int32)(unsafe.Add(a, _consts[84]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+V)))
	a6 = b0
	goto Z
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = b1 | 1
	goto b
E:
	q = H
	goto F
G:
	a9 = a8
	goto H
I:
	r = l0 + 48
	bb = ba
al:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	if b7 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
k:
	be = bb - 1
	if be != 0 {
		r = r + 16
		bb = be
		goto al
	}
	goto J
K:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn10122(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto L
M:
	Fn11600(m, s)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto d
N:
	ck = 25638368
	h = *(*int32)(unsafe.Add(a, _consts[85]))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, _consts[85])) = bh
	cD = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, _consts[82])) = cD
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = cl - h
	if bi == 16384 {
		goto am
	}
	bk = *(*int32)(unsafe.Add(a, _consts[86]))
	if 31 < uint32(bk) {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, _consts[87]))
	if bi != cp {
		goto l
	}
	cq = 25639492
	cr = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cr
	*(*int32)(unsafe.Add(a, _consts[86])) = bk + 1
	*(*int32)(unsafe.Add(a, _consts[88])) = h
	goto c
am:
	bj = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(bj) <= 31 {
		goto an
	}
	Fn9443(m, h)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto c
an:
	cm = 25639500
	cn = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cn
	*(*int32)(unsafe.Add(a, _consts[89])) = bj + 1
	*(*int32)(unsafe.Add(a, _consts[90])) = h
	goto c
l:
	Fn9443(m, h)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(F)+24)))
	if cu != 149 {
		goto ao
	}
	bm = F
ap:
	l = bm | 1
	goto b
ao:
	*(*int32)(unsafe.Add(a, _consts[74])) = F
	bl = 25638744
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	bm = bl
	goto ap
}
func Fn11677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn9490(m, q&-8+24)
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
	Fn11215(m, aM)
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
	z = Fn11650(m, k)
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
	ad = Fn11650(m, v)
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
	Fn9443(m, f)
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
	Fn9443(m, y)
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
	Fn9443(m, c)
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
	Fn11215(m, aj)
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
	Fn11804(m, o)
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
	Fn11215(m, aq)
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
	Fn11804(m, p)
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
	Fn9443(m, c)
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
	Fn9443(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
p:
	ax = 0
	Fn11878(m, ax, 8424334, ax)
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
	C = Fn9495(m, c, 1, q, 24)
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
	Fn9443(m, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto g
z:
	x = Fn9490(m, q&-8+24)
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
	Fn11215(m, aB)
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
	Fn11804(m, r)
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
	Fn11804(m, s)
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
func Fn12451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bd, e, be, H, bf, p, bg, bh, bi, bj, u, bk, v, bl, bm, ai int32
	var bn, bo, aj, ak, bp, bq, g, h, c, br, bs, al, bt, bu, am, bv int32
	var bw, bx, by, bz, bA, bB, bC, an, ao, bD, bE, bF, bG, w, bH, ap int32
	var bI, bJ, bK, bL, b, aq, x, y, ar, n, i, bM, bN, bO, as, I int32
	var J, z, at, au, A, K, av, aw, q, L, N, O, ax, ay, P, r int32
	var az, aA, aB, aC, aD, aE, Q, R, bP, bQ, B, bR, aF, S, aG, aH int32
	var aI, T, U, bS, bT, bU, bV, bW, V, bX, bY, bZ, b0, b1, aJ, aK int32
	var b2, b3, b4, b5, b6, aL, b7, j, W, b8, aM, aN, aO, aP, b9, ca int32
	var cb, cc, cd, aQ, X, ce, Y, o, cf, cg, aR, Z, s, aS, aT, aU int32
	var aV, aW, aX, aa, ab, ch, ci, C, cj, aY, ac, aZ, a0, a1, ad, ae int32
	var ck, cl, cm, f, a2, af, ag, a3, cn, a4, D, co, cp, cq, cr, cs int32
	var ct, cu, E, cv, F, cw, t, a5, d, G, cx, cy, cz, cA, a6, cB int32
	var cC, cD, cE, cF, cG, cH, a7, ah, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, k, cV, a8, a9, cW, cX, ba, cY, bb, cZ, bc int32
	var c0, c1, c2, c3, c4 int32
	var l int64
	_, _ = bR, cj
	bd = m.G0
	e = bd - 48
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if be == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if bf != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if p == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if bg != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if bh != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if bi != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if bj != 0 {
		goto c
	}
m:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	u = 0
	Fn12393(m, l0, 4, 522, 2, u, u, u, u, 9291662, e+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
c:
	v = 0
	if l2 == v {
		g = l1
		h = v
		goto h
	}
	if l3 != 0 {
		g = l1
		h = v
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if bl != 0 {
		goto y
	}
	aj = 0
	ak = Fn12464(m, l1, l2, aj, aj)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ak != 0 {
		g = l1
		h = ak
		goto h
	}
	Fn12391(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	m.G0 = e + 48
	return
a:
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if c != 0 {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if bz != 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto B
	}
	bF = Fn12497(m, an, 0, h)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	w = bF
n:
	if w != 0 {
		b = w
		goto i
	}
	Fn12391(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
y:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	ai = Fn12229(m, bm, l2, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ai != 0 {
		g = ai
		h = v
		goto h
	}
	Fn12391(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
i:
	if 0 < l4 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch b2 - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aL != 0 {
		j = aL
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = b7
j:
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if W == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b8 == 3 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aM == 0 {
		goto o
	}
	aN = 65535
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	if uint32(aN) <= uint32(aO) {
		goto I
	}
	aP = aO
J:
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aP)
o:
	b9 = Fn12314(m, l0, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 < 0 {
		goto K
	}
	if l7 != 0 {
		goto L
	}
	X = l6
M:
	if l3 == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ce != 0 {
		goto f
	}
	Y = b + 36
	o = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 == cf {
		f = o
		goto d
	}
	if l2 != 0 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if a1 == 2147483647 {
		f = o
		goto d
	}
	ad = a0
	ae = a1
O:
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if ae < ck {
		f = o
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+ae*20)))
	f = cm
d:
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	if f != 0 {
		goto f
	}
	a2 = 8709409
	if l2 == a2 {
		goto P
	}
	if l2 == 0 {
		goto Q
	}
	af = l2
	ag = a2
R:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a3 != cn {
		goto S
	}
	a4 = 1
	if a3 != 0 {
		af = af + a4
		ag = ag + a4
		goto R
	}
	D = 1
k:
	if D == 0 {
		goto p
	}
	co = Fn12520(m, b, l2, Y)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if 0 <= co {
		goto p
	}
	Fn12391(m, l0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
p:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cr != 0 {
		goto f
	}
	cs = Fn12471(m, b, 0, l2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto T
	}
	if l2 != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	F = 0
	Fn12393(m, l0, 3, 201, 1, F, F, F, F, 9323575, e+16)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
f:
	if 0 < X {
		goto V
	}
W:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cW == 0 {
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cX&1 != 0 {
		goto b
	}
	ba = l0 + 108
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = Fn12648(m, ba, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if 0 < bb {
		goto q
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bc
	if bc <= bb {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = Fn12644(m, ba, c0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c1 & c3
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c4 | 1
	goto b
r:
	bI = *(*int32)(unsafe.Add(a, _consts[91]))
	if bI == 0 {
		b = c
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[92]))
	if bJ == 0 {
		b = c
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[bK].(func(*base.Module, int32))(m, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	b = c
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	goto r
z:
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = bs - al
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if bu != 0 {
		goto X
	}
	if h != 0 {
		ap = h
		goto s
	}
	am = Fn12689(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	if am != 0 {
		goto r
	}
	Fn12391(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[bx].(func(*base.Module, int32))(m, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
X:
	ap = g
	goto s
A:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bB = Fn12497(m, bA, 0, g)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	w = bB
	goto n
B:
	ao = 0
	bD = Fn12496(m, an, ao, g, ao)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	w = bD
	goto n
C:
	aq = l4
	x = l5
	y = 0
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(x+4)))
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	i = Fn12471(m, 0, ar, n)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if i != 0 {
		goto Z
	}
	Fn12391(m, l0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aJ = y
aa:
	aK = aq - 1
	if aK != 0 {
		aq = aK
		x = x + 8
		y = aJ
		goto Y
	}
	goto D
Z:
	if y == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = i
ac:
	if l3 == 0 {
		goto t
	}
	if l2 != n {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
t:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if n == bN {
		goto e
	}
	if n != 0 {
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if aI == 2147483647 {
		goto e
	}
	T = aH
	U = aI
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if U < bS {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(bT+U*20))) = i
e:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bU != 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bV == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bW == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if bX == 0 {
		goto g
	}
	bY = Fn12637(m, l0+108, V, b, l2, i, ar)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bY & b0
g:
	aJ = i
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	goto ac
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	I = base.I32_rotl(as, int32(15))
	J = as ^ 15104
	z = 0
af:
	at = n + z
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au == 0 {
		q = I
		L = J
		goto l
	}
	A = (J + au) * 9
	K = base.I32_rotl(A+I, int32(7)) * 5
	if z == -2 {
		q = K
		L = A
		goto l
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	if av == 0 {
		q = K
		L = A
		goto l
	}
	aw = (A + av) * 9
	I = base.I32_rotl(aw+K, int32(7)) * 5
	J = aw
	z = z + 2
	goto af
ag:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	r = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if r == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aA = (r - 1) & ay
	aB = az + aA<<3
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto e
	}
	aD = aA
	aE = aC
	Q = aB
ah:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 2147483647 {
		goto u
	}
	if aE != ay {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+R<<3)))
	if bQ == n {
		T = P
		U = R
		goto ae
	}
u:
	B = aD + 1
	bR = base.B2i32(B == r)
	if B == r {
		goto ai
	}
	aF = B
aj:
	if B == r {
		goto ak
	}
	S = Q + 8
al:
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if aG != 0 {
		aD = aF
		aE = aG
		Q = S
		goto ah
	}
	goto e
am:
	N = q ^ L + base.I32_rotl(q, int32(14))
	O = N ^ q + base.I32_rotl(N, int32(26))
	ax = O ^ N + base.I32_rotl(O, int32(5))
	ay = ax ^ O + base.I32_rotl(ax, int32(24)) | -2147483648
	goto ag
l:
	goto am
ai:
	aF = 0
	goto aj
ak:
	S = az
	goto al
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+48))
	j = b6
	goto j
E:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	j = b4
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	goto H
I:
	aP = aN
	goto J
K:
	Fn12516(m, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn12477(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
L:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cd&4 != 0 {
		goto an
	}
	aQ = l7
ao:
	X = l6 - aQ
	goto M
an:
	aQ = 0
	goto ao
N:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	aR = Fn12223(m, cg, l2)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	s = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if s == 0 {
		f = o
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aT = (s - 1) & aR
	aU = aS + aT<<3
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		f = o
		goto d
	}
	aW = aT
	aX = aV
	aa = aU
ap:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 2147483647 {
		goto v
	}
	if aX != aR {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+ab<<3)))
	if ci == l2 {
		ad = Z
		ae = ab
		goto O
	}
v:
	C = aW + 1
	cj = base.B2i32(C == s)
	if C == s {
		goto aq
	}
	aY = C
ar:
	if C == s {
		goto as
	}
	ac = aa + 8
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aZ != 0 {
		aW = aY
		aX = aZ
		aa = ac
		goto ap
	}
	f = o
	goto d
aq:
	aY = 0
	goto ar
as:
	ac = aS
	goto at
P:
	D = 1
	goto k
Q:
	D = 0
	goto k
S:
	D = 0
	goto k
T:
	Fn12391(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
U:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	Fn12393(m, l0, 3, 201, 1, l2, E, E, E, 9323615, e)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto f
V:
	t = 0
	a5 = X
	d = l8
au:
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cx != 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if cy != 0 {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = 0
	ah = Fn12464(m, cH, G, a7, a7)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if ah == 0 {
		goto aw
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cM = Fn12452(m, l0, ah, 0, cK, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[cO].(func(*base.Module, int32))(m, ah)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	k = cM
x:
	if k != 0 {
		goto ax
	}
	a8 = t
ay:
	a9 = a5 - 1
	if a9 != 0 {
		t = a8
		a5 = a9
		d = d + 20
		goto au
	}
	goto W
w:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cT = Fn12452(m, l0, cQ, G, cR, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	k = cT
	goto x
av:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = Fn12229(m, cz, G, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if a6 == 0 {
		goto az
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cF = Fn12452(m, l0, a6, 0, cD, cE)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	k = cF
	goto x
az:
	Fn12391(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
aw:
	Fn12391(m, l0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
ax:
	if t == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = k
aB:
	a8 = k
	goto ay
aA:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(cV)+44)) = k
	goto aB
}
func Fn13739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, aS, k, O, aT, P, Q, R, S, aU, aV, aW, T, aX, e, aY int32
	var aZ, a0, U, a1, t, l, a2, a3, V, a4, a5, a6, a7, a8, a9, W int32
	var ba, bb, bc, bd, be, bf, bg, n, bh, X, Y, u, v, bi, f, bj int32
	var bk, bl, w, g, Z, bm, bn, aa, o, ab, bo, bp, bq, br, ac, bs int32
	var bt, bu, bv, ad, bw, bx, ae, by, bz, af, ag, ah, ai, x, bA, bB int32
	var c, y, bC, aj, ak, bD, al, am, bE, bF, bG, an, ao, bH, ap, aq int32
	var ar, as, bI, bJ, bK, bL, bM, bN, at, bO, bP, au, bQ, p, bR, bS int32
	var bT, bU, bV, bW, bX, b, z, bY, av, aw, bZ, b0, b1, A, b2, b3 int32
	var b4, B, b5, b6, b7, C, D, b8, b9, E, ca, ax, cb, cc, cd, F int32
	var ce, h, cf, cg, ch, G, ci, ay, i, cj, ck, az, aA, aB, cl, H int32
	var I, aC, q, r, J, K, cm, cn, s, co, aD, aE, aF, cp, aG, aH int32
	var cq, cr, cs, aI, aJ, ct, aK, aL, aM, cu, cv, cw, aN, cx, cy, L int32
	var cz, j, cA, aO, aP, aQ, cB, aR, d int32
	N = 0
	aS = m.G0
	k = aS + -64
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(l0)+716)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(O)+116))
	P = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if P&8 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	if Q < 772 {
		goto g
	}
	if Q == 65536 {
		goto g
	}
	R = 0
	S = Fn13733(m, l0, R, R)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if S != 0 {
		j = S
		goto e
	}
	if l1 == 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8989007, 4828, 8765655)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = 0
	Fn13998(m, l0, 40, 118, T, T)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = N
c:
	m.G0 = k - -64
	return d
i:
	d = 1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+716)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cB = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	aR = cB + aO*20
	*(*int32)(unsafe.Add(a, uint32(l0)+720)) = aR
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	goto i
e:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aO = cA
	aP = j
	goto j
g:
	e = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+20)))
	if aZ&171 == 0 {
		d = e
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if a0 == 0 {
		goto t
	}
u:
	if P&2 != 0 {
		goto v
	}
	ax = Fn13707(m, l0, -1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ax != 0 {
		j = ax
		goto e
	}
	if l1 == 0 {
		d = e
		goto c
	}
	Fn15026(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn15027(m, 8989007, 4945, 8765655)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	F = 0
	Fn13998(m, l0, 80, 118, F, F)
	a = m.M
	ce = m.ExcPending
	if ce == 0 {
		d = F
		goto c
	}
a:
	return 0
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	t = *(*int32)(unsafe.Add(a, uint32(U)+20))
	l = a1 - t
	if l < 0 {
		d = e
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	a3 = base.I32_div_u_s(l, int32(20))
	if a2 <= a3 {
		d = e
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if V != 0 {
		goto w
	}
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+t)))
	if a6 == 0 {
		d = e
		goto c
	}
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+t)+4))
	if a7 == 0 {
		d = e
		goto c
	}
	goto u
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	a5 = Fn28008(m, V, 2, a4)
	a = m.M
	if a5 != 0 {
		goto y
	}
	goto x
z:
	h = Fn13707(m, l0, -1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if h == 0 {
		goto A
	}
	ay = 23323700
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(i)+18)))
	switch cj&3 - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		q = ay
		r = 2
		goto h
	default:
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ck != 1 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if az == 0 {
		goto k
	}
	H = az
	I = i + 48
l:
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	if aC == 0 {
		goto m
	}
	q = H
	r = aC
h:
	J = q
	K = r
D:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if cm != cn {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if s < 0 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if co <= s {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aD != 0 {
		goto E
	}
	aE = 4160
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	if aF == 0 {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if aD != 0 {
		goto H
	}
	aH = 4164
I:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	cr = Fn28008(m, aF, 2, cq)
	a = m.M
	if cr == 0 {
		aI = aG
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	aK = cs
J:
	aL = aK + s*20
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aL)))
	cv = Fn13736(m, l0, h, cu, aM)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto K
	}
d:
	aN = K - 1
	if aN != 0 {
		J = J + 2
		K = aN
		goto D
	}
m:
	if l1 == 0 {
		d = e
		goto c
	}
	Fn15026(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn15027(m, 8989007, 4936, 8765655)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	L = 0
	Fn13998(m, l0, 40, 370, L, L)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	d = L
	goto c
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W)+18)))
	if ba&3 == 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	bd = Fn15683(m, bc, k, 50, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd <= 0 {
		n = N
		goto o
	}
	bf = Fn16145(m, k)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	n = bf
o:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if bh != 0 {
		goto M
	}
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+20)))
	if b1&160 == 0 {
		goto p
	}
	A = Fn13707(m, l0, -1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if A == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if b6 == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	C = b7
	D = A
P:
	if C != -1 {
		aO = C
		aP = D
		goto j
	}
	j = D
	goto e
L:
	n = -1
	goto o
p:
	if l1 == 0 {
		d = e
		goto c
	}
	Fn15026(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15027(m, 8989007, 4907, 8765655)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 40, 118, E, E)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d = E
	goto c
M:
	X = 0
	Y = -1
	u = X
	v = X
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	f = *(*int32)(unsafe.Add(a, uint32(bi+u)))
	bj = Fn13711(m, l0, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		b = Y
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bl != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	af = by - bz
	ag = base.I32_div_s(af, int32(20))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ag != ah {
		b = ah
		goto b
	}
	if af == -20 {
		b = -1
		goto b
	}
	c = ag
	y = 0
S:
	if c < 0 {
		goto T
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if bC <= c {
		goto U
	}
	if y != 0 {
		goto V
	}
	aj = 4160
W:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	if ak == 0 {
		goto X
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if y != 0 {
		goto Y
	}
	am = 4164
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+am)))
	bF = Fn28008(m, ak, 2, bE)
	a = m.M
	if bF == 0 {
		an = al
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(al)+20))
	ap = bG
aa:
	aq = c * 20
	ar = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto ab
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	bJ = Fn13736(m, l0, f, bI, as)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto ac
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bL != 912 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	at = *(*int32)(unsafe.Add(a, uint32(bN+aq)+4))
	if at == 0 {
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bO == 0 {
		goto ae
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = bP & 255
	if uint32(au) <= 14 {
		goto af
	}
	p = 0
ag:
	if p == 0 {
		goto ah
	}
	bR = Fn15178(m, p)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR <= 0 {
		goto ai
	}
	bT = Fn15690(m, at)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn15178(m, p)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV<<1+2 <= bT {
		goto r
	}
	b = c
b:
	z = v + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if uint32(z) < uint32(bY) {
		Y = b
		u = u + 4
		v = z
		goto Q
	}
	av = b
	aw = z
aj:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if aw != bZ {
		C = av
		D = f
		goto P
	}
	goto N
s:
	x = -1
	if g == x {
		b = x
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+g<<2)))
	if bB&ai == 0 {
		b = x
		goto b
	}
	c = g
	y = ac
	goto S
f:
	ai = 1
	goto s
R:
	w = -1
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+992))
	if uint32(g) < uint32(bm+9) {
		goto ak
	}
	aa = 0
al:
	o = aa
am:
	if o == 0 {
		b = w
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bo&bp == 0 {
		b = w
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if bq == 912 {
		goto an
	}
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != 0 {
		goto ap
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	if bt != 2 {
		goto f
	}
aq:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	ad = bv + g*20
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bw == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bx != 0 {
		goto f
	}
	ai = 4096
	goto s
ak:
	if !(9 <= uint32(g)) {
		aa = g<<3 + 23314704
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Z)+220))
	o = bn + g<<3 - 72
	goto am
an:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if br&1 != 0 {
		b = w
		goto b
	}
	goto ao
ap:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2282)))
	if bs == 2 {
		goto aq
	}
	goto f
T:
	b = c
	goto b
U:
	b = c
	goto b
q:
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ao+c*20)))
	if bH != 0 {
		ap = ao
		goto aa
	}
	b = c
	goto b
V:
	aj = 4168
	goto W
X:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	an = bD
	goto q
Y:
	am = 4172
	goto Z
ab:
	b = c
	goto b
ac:
	b = c
	goto b
r:
	if n != -1 {
		goto ar
	}
as:
	av = c
	aw = v
	goto aj
ad:
	b = c
	goto b
ae:
	b = c
	goto b
af:
	bQ = *(*int32)(unsafe.Add(a, uint32(a9+au<<2)+840))
	p = bQ
	goto ag
ah:
	b = c
	goto b
ai:
	b = c
	goto b
ar:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bX != n {
		b = c
		goto b
	}
	goto as
O:
	if l1 == 0 {
		d = e
		goto c
	}
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8989007, 4895, 8765655)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 40, 118, B, B)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = B
	goto c
A:
	if l1 == 0 {
		d = e
		goto c
	}
	Fn15026(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn15027(m, 8989007, 4921, 8765655)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	G = 0
	Fn13998(m, l0, 40, 118, G, G)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = G
	goto c
C:
	q = 23323702
	r = 1
	goto h
B:
	q = ay
	r = 1
	goto h
k:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aA == 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		cl = *(*int32)(unsafe.Add(a, uint32(aB)+972))
		H = cl
		I = aB + 964
		goto l
	}
	H = aA
	I = i + 40
	goto l
K:
	if K != 0 {
		j = h
		goto e
	}
	goto m
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(aJ+s*20)))
	if ct == 0 {
		goto d
	}
	aK = aJ
	goto J
E:
	aE = 4168
	goto F
G:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aI = cp
	goto n
H:
	aH = 4172
	goto I
}
func Fn14616(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1070, 8451337)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aC = 0
	Fn15028(m, 46, 154, aC, aC)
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
	Fn14152(m, c9, l, U)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn15124(m, k)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn15126(m, h)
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
	V = Fn14610(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cD = Fn14618(m, l1, cC)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		E = b
		goto e
	}
	cF = Fn14609(m, l1, 0)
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
	cI = Fn15510(m, cH, aB, c+12, aB, c+8)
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
	r = Fn15905(m, cK, 8983432, 344)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = Fn15905(m, cM, 8983432, 345)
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
	cP = Fn15510(m, cO, r, c+12, L, c+8)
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
	Fn14152(m, cR, r, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(V)+20))
	cX = Fn14601(m, c+4, c, L, cU, cV, cW, B, 1)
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
	Fn14152(m, cZ, c0, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	C = 0
	D = 1
f:
	Fn15908(m, C, 8983432, 362)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15910(m, L, c4, 8983432, 363)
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
	ct = Fn14642(m, l0, l1, 1)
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
	ao = Fn16144(m, bK)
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
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8976183, 57, 8809455)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 46, 107, ar, ar)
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
	P = Fn14610(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bk = Fn14618(m, l1, bj)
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
	Fn15026(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn15027(m, 8983455, 454, 8451533)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	am = 0
	Fn15028(m, 46, 196, am, am)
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
	W = Fn16144(m, aJ)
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
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8976183, 57, 8809455)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 46, 107, Z, Z)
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
	G = Fn15713(m, ad, aT, ae)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if G == 0 {
		goto S
	}
	aW = Fn15046(m, G)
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
	Fn15712(m, n)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 0
	Fn15908(m, p, 8976183, 583)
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
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8976183, 543, 8451433)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 46, 124, N, N)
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
	a0 = Fn15051(m, i, t, d+4, aY, aZ)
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
	H = Fn15905(m, a2, 8976183, 568)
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
	a6 = Fn15051(m, i, H, d+4, a4, a5)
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
	Fn14152(m, a8, H, a9)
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
	aQ = Fn14609(m, l1, ac)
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
	Fn15026(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15027(m, 8983455, 430, 8451533)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 46, 181, ag, ag)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	g = b
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2
	ah = Fn14198(m, 23347476)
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
	bo = Fn14609(m, l1, 0)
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
	bw = Fn15495(m, bu, bv)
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
	bA = Fn14606(m, q+12, q+8, by, bz, I, 1)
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
	Fn14152(m, bC, bD, bE)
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
		R = 9067482
		goto j
	default:
	case 8:
		goto ab
	case 16:
		goto ac
	}
ad:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8976183, 907, 8451501)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	S = 0
	Fn15028(m, 46, 118, S, S)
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
	Fn15124(m, y)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn15908(m, A, 8976183, 942)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15126(m, z)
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
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8976183, 901, 8451501)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	at = 0
	Fn15028(m, 46, 130, at, at)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = b
	goto b
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	l = Fn15905(m, b0+8, 8976183, 912)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if l == 0 {
		goto af
	}
	h = Fn15125(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if h == 0 {
		goto ag
	}
	Fn15184(m, h)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	b8 = Fn15137(m, h, k, b7, 0)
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
	cc = Fn15132(m, h, l, d+12, ca, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cf = Fn15135(m, h, l+ce, d+8)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto ah
	}
m:
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8976183, 926, 8451501)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ay = 0
	Fn15028(m, 46, 159, ay, ay)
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
	k = Fn15145(m, au, R, av)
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
	R = 9067495
	goto j
ab:
	R = 9067518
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
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8976183, 918, 8451501)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 46, 524294, T, T)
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
	Fn15026(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15027(m, 8976183, 931, 8451501)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	az = 0
	Fn15028(m, 46, 159, az, az)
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
	Fn15026(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn15027(m, 8983432, 327, 8451464)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 46, 197, aA, aA)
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
func Fn14626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, bi, A, bj, bk, bl, bm, bn, bo, bp, bq, br, B, bs, bt, aj int32
	var bu, C, bv, ak, bw, bx, by, al, bz, bA, R, am, bB, bC, an, bD int32
	var bE, q, bF, n, c, f, bG, ao, g, bH, h, bI, ap, r, D, bJ int32
	var bK, bL, E, bM, bN, aq, bO, ar, bP, bQ, S, bR, bS, bT, bU, bV int32
	var bW, bX, i, bY, bZ, T, b0, b1, as, b2, at, b3, b4, b5, b6, U int32
	var b7, b8, b9, au, ca, cb, cc, cd, ce, V, cf, av, cg, ch, ci, aw int32
	var cj, ck, ax, cl, cm, cn, o, co, cp, cq, ay, cr, cs, W, ct, X int32
	var cu, az, cv, cw, cx, cy, cz, cA, cB, j, cC, cD, aA, cE, Y, cF int32
	var cG, cH, cI, cJ, aB, cK, b, cL, cM, aC, cN, aD, s, Z, F, cO int32
	var cP, cQ, G, cR, aE, cS, aF, cT, cU, aa, aG, aH, cV, aI, aJ, cW int32
	var aK, t, ab, H, cX, cY, cZ, I, c0, c1, aL, aM, c2, aN, c3, c4 int32
	var c5, c6, c7, aO, c8, aP, u, ac, J, c9, da, db, k, aQ, dc, dd int32
	var de, aR, aS, df, aT, dg, aU, dh, aV, v, w, ad, K, di, dj, dk int32
	var L, aW, ae, dl, dm, dn, af, aX, aY, do, aZ, dp, N, a0, dq, e int32
	var x, d, dr, a1, ds, dt, a2, y, du, a3, a4, dv, dw, a5, a6, dx int32
	var dy, a7, a8, dz, a9, dA, dB, dC, ag, ah, dD, dE, ba, dF, dG, dH int32
	var dI, dJ, dK, l, dL, bb, z, O, dM, dN, dO, P, dP, dQ, bc, dR int32
	var bd, dS, dT, be, dU, bf, dV, dW, dX, dY, dZ, bg, d0, d1, d2, Q int32
	var p, d3, d4, bh, d5, d6 int32
	_, _, _, _, _, _ = bV, cr, cA, dm, dY, d5
	if l1 != 0 {
		C = l1
		goto r
	}
	ai = Fn14624(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ai != 0 {
		goto F
	}
G:
	Fn15026(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15027(m, 8988330, 154, 8475424)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 46, 127, aj, aj)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	return 0
r:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = Fn16144(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	switch ak - 21 {
	case 0:
		bh = C
		goto s
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	default:
	}
	if ak == 1059 {
		goto M
	}
J:
	Fn15026(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15027(m, 8988330, 188, 8475424)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 46, 156, aA, aA)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
N:
	if l1 == 0 {
		goto O
	}
t:
	return 0
a:
	return 0
F:
	A = *(*int32)(unsafe.Add(a, uint32(ai)))
	if A == 0 {
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bl == 32 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = Fn14356(m, bo, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	B = bq
u:
	if B != 0 {
		C = B
		goto r
	}
	goto G
P:
	bj = Fn14296(m, 23331500)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	B = bj
	goto u
Q:
	bm = Fn14296(m, 23331388)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	B = bm
	goto u
s:
	return bh
c:
	if p == 0 {
		goto N
	}
	d3 = Fn14319(m, p, C)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bh = d3
	goto s
M:
	dq = m.G0
	e = dq - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dr == 0 {
		goto R
	}
S:
	if l0 != 0 {
		goto T
	}
	a2 = 0
U:
	y = Fn14607(m, d, a2, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if y == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a3 != 0 {
		goto W
	}
X:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dK == 0 {
		goto Y
	}
	l = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if l == 0 {
		goto Z
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = dL
aa:
	if bb <= 0 {
		goto v
	}
	z = 0
ab:
	O = 0
	if l == O {
		P = O
		goto f
	}
	if z < 0 {
		P = O
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if dM <= z {
		P = O
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+z<<2)))
	P = dO
f:
	dP = Fn14616(m, l0, P)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if 0 < dP {
		goto ac
	}
	Fn15026(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1301, 8635315)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	be = 0
	Fn15028(m, 46, 116, be, be)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
w:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn15910(m, dV, dW, 8976183, 1156)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	dY = Fn14297(m, y)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Q = bf
g:
	m.G0 = e + 16
	p = Q
	goto c
H:
	Y = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = Fn16144(m, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 22 {
		goto ad
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		N = Y
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if cM == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC == 0 {
		goto ae
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cN
af:
	if 0 < aD {
		goto ag
	}
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aJ == 0 {
		goto ai
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cW
aj:
	if 0 < aK {
		goto ak
	}
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = Fn16144(m, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 21 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < c7 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
y:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aO == 0 {
		goto am
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = c8
an:
	if 0 < aP {
		goto ao
	}
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < dg {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
x:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aU == 0 {
		goto aq
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = dh
ar:
	if aV <= 0 {
		N = Y
		goto h
	}
	v = 0
	w = Y
as:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = 0
	if ad == K {
		L = K
		goto i
	}
	if v < 0 {
		L = K
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)))
	if di <= v {
		L = K
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+v<<2)))
	L = dk
i:
	if l0 != 0 {
		goto at
	}
	aW = 0
au:
	ae = Fn14630(m, L, aW)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if ae != 0 {
		goto av
	}
	Fn14323(m, w)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	N = 0
h:
	a0 = N
aw:
	p = a0
	goto c
I:
	q = 0
	bF = m.G0
	n = bF - 16
	m.G0 = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l0 != 0 {
		goto ax
	}
	ao = q
ay:
	g = Fn14607(m, f, ao, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto az
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ay
	if g == ay {
		j = q
		goto b
	}
	cr = Fn14304(m, g, 129, 0, n+12)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W == 0 {
		goto z
	}
	if W == 0 {
		goto aA
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	X = ct
aB:
	if X == 0 {
		goto aC
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)+16))
	az = cu
aD:
	if az&33554432 == 0 {
		goto aE
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	cy = Fn15141(m, cv, 40, 0, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy <= 0 {
		goto z
	}
	j = g
b:
	m.G0 = n + 16
	p = j
	goto c
L:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bB == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bC == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 2
A:
	if l0 != 0 {
		goto aF
	}
	an = 0
aG:
	bD = Fn14607(m, am, an, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	p = bD
	goto c
K:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if l0 != 0 {
		goto aH
	}
	al = 0
aI:
	bz = Fn14630(m, by, al)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	p = bz
	goto c
aH:
	al = l0 + 8
	goto aI
aF:
	an = l0 + 8
	goto aG
ax:
	ao = l0 + 8
	goto ay
az:
	if g == 0 {
		j = q
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = bI
aK:
	if ap <= 0 {
		goto B
	}
	r = q
aL:
	D = 0
	if h == D {
		E = D
		goto j
	}
	if r < 0 {
		E = D
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bJ <= r {
		E = D
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+r<<2)))
	E = bL
j:
	bM = Fn14616(m, l0, E)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if 0 < bM {
		goto aM
	}
	Fn15026(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1213, 8635243)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	S = 0
	Fn15028(m, 46, 116, S, S)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn15910(m, bS, bT, 8976183, 1156)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bV = Fn14297(m, g)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	j = S
	goto b
B:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 3 < bX {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = Fn16528(m, bY)
	a = m.M
	if 0 < bZ {
		goto aN
	}
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b6 = Fn16528(m, b5)
	a = m.M
	if b6 <= 0 {
		goto l
	}
	U = 0
aP:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b8 = Fn16529(m, b7, U)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 != 1 {
		goto aQ
	}
	o = 4
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn15910(m, co, cp, 8976183, 1156)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	j = g
	goto b
aJ:
	ap = -1
	goto aK
aM:
	aq = r + 1
	if h == 0 {
		goto aR
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = bO
aS:
	if aq < ar {
		r = aq
		goto aL
	}
	goto B
aR:
	ar = -1
	goto aS
l:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < cc {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = Fn16528(m, cd)
	a = m.M
	if 0 < ce {
		goto aT
	}
aU:
	ax = 2
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cl != 0 {
		o = ax
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cm != 0 {
		o = ax
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if cn == 2 {
		goto k
	}
	o = 0
	goto d
aN:
	T = 0
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = Fn16529(m, b0, T)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b1)))
	switch as - 3 {
	case 0:
		goto aW
	case 1:
		o = as
		goto d
	default:
	}
C:
	at = T + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = Fn16528(m, b3)
	a = m.M
	if at < b4 {
		T = at
		goto aV
	}
	goto aO
aW:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < b2 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto C
aQ:
	au = U + 1
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = Fn16528(m, ca)
	a = m.M
	if au < cb {
		U = au
		goto aP
	}
	goto l
aX:
	o = 3
	goto d
aT:
	V = 0
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = Fn16529(m, cf, V)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	switch cg {
	case 0:
		goto aZ
	default:
	case 3, 4, 5:
		goto aX
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
a1:
	aw = V + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = Fn16528(m, cj)
	a = m.M
	if aw < ck {
		V = aw
		goto aY
	}
	goto aU
aZ:
	ch = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci == 0 {
		goto a1
	}
	goto a0
z:
	cA = Fn14297(m, g)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	j = q
	goto b
aA:
	X = 0
	goto aB
aC:
	az = 0
	goto aD
aE:
	j = g
	goto b
ad:
	Fn15026(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn15027(m, 8987065, 30, 8922858)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aB = 0
	Fn15028(m, 46, 108, aB, aB)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a0 = 0
	goto aw
ae:
	aD = -1
	goto af
ag:
	s = 0
a2:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 0
	if Z == F {
		G = F
		goto m
	}
	if s < 0 {
		G = F
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cO <= s {
		G = F
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+s<<2)))
	G = cQ
m:
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	switch cR - 2 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	default:
	}
e:
	aG = s + 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aH == 0 {
		goto a6
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cV
a7:
	if aG < aI {
		s = aG
		goto a2
	}
	goto ah
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	goto e
a3:
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < cU {
		goto e
	}
	aa = 3
	goto n
a4:
	aF = 4
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	if cT < aF {
		aa = aF
		goto n
	}
	goto e
a5:
	aE = 5
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	if cS < aE {
		aa = aE
		goto n
	}
	goto e
a6:
	aI = -1
	goto a7
ai:
	aK = -1
	goto aj
ak:
	t = 0
a8:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = 0
	if ab == H {
		I = H
		goto o
	}
	if t < 0 {
		I = H
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cX <= t {
		I = H
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+t<<2)))
	I = cZ
o:
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if c0 != 1 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 4 < c1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
D:
	aL = t + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM == 0 {
		goto a9
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = c2
ba:
	if aL < aN {
		t = aL
		goto a8
	}
	goto al
a9:
	aN = -1
	goto ba
am:
	aP = -1
	goto an
ao:
	u = 0
bb:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = 0
	if ac == J {
		k = J
		goto p
	}
	if u < 0 {
		k = J
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c9 <= u {
		k = J
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da+u<<2)))
	k = db
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if dd == 1 {
		goto bc
	}
	if 0 < aQ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
q:
	aR = u + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aS == 0 {
		goto bd
	}
	df = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = df
be:
	if aR < aT {
		u = aR
		goto bb
	}
	goto ap
bc:
	if aQ <= 2 {
		goto bf
	}
bg:
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < de {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	goto q
bf:
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	goto bg
bd:
	aT = -1
	goto be
aq:
	aV = -1
	goto ar
at:
	aW = l0 + 8
	goto au
av:
	if w == 0 {
		goto bh
	}
	dm = Fn14319(m, w, ae)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	af = w
bi:
	aX = v + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aY == 0 {
		goto bj
	}
	do = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = do
bk:
	if aX < aZ {
		v = aX
		w = af
		goto as
	}
	N = af
	goto h
bh:
	af = ae
	goto bi
bj:
	aZ = -1
	goto bk
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dt
	goto S
T:
	a2 = l0 + 8
	goto U
V:
	Q = 0
	goto g
v:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn15910(m, d0, d1, 8976183, 1156)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	Q = y
	goto g
W:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	dv = Fn14304(m, y, 129, a4, e+12)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto w
	}
	a5 = 524301
	a6 = 1257
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy != 0 {
		goto bl
	}
	a7 = 23349172
bm:
	a8 = Fn14188(m, a3, e+8, a7)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if a8 <= 0 {
		ag = a5
		ah = a6
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 == 0 {
		ag = a5
		ah = a6
		goto E
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dB = Fn15131(m, dA, 0, e+4, a9, a8)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if 0 < dB {
		goto bn
	}
	ag = 111
	ah = 1261
E:
	Fn15026(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn15027(m, 8976183, ah, 8949941)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ba = 0
	Fn15028(m, 46, ag, ba, ba)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15908(m, dG, 8976183, 1266)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto w
bn:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15908(m, dI, 8976183, 1266)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto X
bl:
	a7 = 23349124
	goto bm
Y:
	Q = y
	goto g
Z:
	bb = -1
	goto aa
ac:
	bc = z + 1
	if l == 0 {
		goto bo
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = dR
bp:
	if bc < bd {
		z = bc
		goto ab
	}
	goto v
bo:
	bd = -1
	goto bp
O:
	d5 = Fn14297(m, C)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn14709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn15832(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn15030(m)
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
	G = 9100799
	H = 0
	Fn27800(m)
	a = m.M
	ar = Fn28014(m, G, 61)
	a = m.M
	if G == ar {
		goto w
	}
	Q = ar - G
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[98]))))
	if bg != 0 {
		t = H
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[31]))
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
	bh = Fn28025(m, G, S, Q)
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
	bl = Fn28022(m, 8703247)
	a = m.M
	av = bl + 13
	V = Fn15905(m, av, 8987104, 671)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if V == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 8770029
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 9216739
	*(*int32)(unsafe.Add(a, uint32(k))) = 8703247
	bn = Fn14337(m, V, av, 8559066, k)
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
	Fn15908(m, am, 8987104, 193)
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
	Fn14695(m, a7)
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
	df = Fn15033(m)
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
	b = Fn14694(m, l0)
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
	br = Fn14696(m, b, n)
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
	bu = Fn15030(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn14692(m, b, 0, 8554481, o+-4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn15031(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < bw {
		goto M
	}
	bK = Fn15832(m, W)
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
	bM = Fn15030(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if l2 != 0 {
		goto Q
	}
R:
	aE = Fn14691(m, b, 0, 8769933)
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
	bQ = Fn15031(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	i = 1
b:
	m.G0 = c - -64
	c9 = Fn15832(m, l0)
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
	bj = Fn15919(m, U, 8987104, 652)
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
	aw = Fn15019(m)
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
	bB = Fn16111(m, 25698644, 10089)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		f = u
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, _consts[99]))
	if bD == 0 {
		f = u
		goto e
	}
	bE = Fn16111(m, 25698652, 10090)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		f = u
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, _consts[100]))
	if bG == 0 {
		f = u
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(ay) <= 255 {
		goto W
	}
	az = 0
X:
	f = az
e:
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(ay<<3)+uint32(_consts[103])))
	az = bH
	goto X
Y:
	aB = 25698476
	goto Z
aa:
	X = f
	goto ab
O:
	p = l3
	goto P
q:
	g = Fn14690(m, b, Z)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if g == 0 {
		goto ad
	}
	b0 = Fn15031(m)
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
	b6 = Fn15030(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = Fn16111(m, 25698432, 9611)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if ca&1 == 0 {
		goto c
	}
	cb = Fn28022(m, d)
	a = m.M
	aH = Fn28010(m, d, 46, cb+1)
	a = m.M
	if aH != 0 {
		goto ah
	}
	cc = Fn28022(m, d)
	a = m.M
	ab = cc
ai:
	cd = Fn16111(m, 25698440, 9612)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, _consts[105]))
	if cf == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, _consts[106]))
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
	e = Fn15905(m, 24, 8987104, 400)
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
	Fn15026(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn15027(m, 8987104, 246, 8641909)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	Fn15028(m, 14, 109, 8950305, o+-16)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
c:
	if p&1 != 0 {
		goto t
	}
	cZ = Fn15033(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	i = -1
	goto b
Q:
	aD = Fn14691(m, b, 0, l2)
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
	bY = Fn15031(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	i = 0
	goto b
av:
	bT = Fn15033(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn15027(m, 8987104, 127, 8938460)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	Fn15028(m, 14, 124, 8560340, c)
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
	c6 = Fn15031(m)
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
	*(*int32)(unsafe.Add(a, _consts[107])) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn16104(m, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn16515(m, ai)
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
	Fn15026(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn15027(m, 8987104, 236, 8641909)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	Fn15028(m, 14, 113, 8560555, o+-48)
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
	aU = Fn14668(m, b, aa, 8739308)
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
	A = Fn14729(m, 0, af)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if A == 0 {
		ag = 110
		goto u
	}
	aV = Fn14730(m, A, 8474963)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aV == 0 {
		ag = 112
		goto u
	}
	cp = Fn14730(m, A, 8740170)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aW = Fn14708(m, A, d, aV, cp)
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
	Fn14728(m, A)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn15027(m, 8987104, 291, 8633213)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	Fn15028(m, 14, ag, 8560314, o+-32)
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
	aX = Fn15919(m, d, 8987104, 405)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX
	aY = Fn15919(m, aa, 8987104, 406)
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
	cE = Fn16111(m, 25698440, 9612)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		O = N
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, _consts[105]))
	if cG == 0 {
		O = N
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, _consts[107]))
	if ai == 0 {
		goto aI
	}
	cI = Fn16510(m, ai)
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
	cK = Fn16524(m, B, e)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto az
	}
	Fn16515(m, B)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a1 = 443
aL:
	Fn15026(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn15027(m, 8987104, a1, 8474775)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a2 = 0
	Fn15028(m, 14, 524303, a2, a2)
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
	Fn15908(m, cR, 8987104, 463)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15908(m, cT, 8987104, 464)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn15908(m, e, 8987104, 465)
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
	aj = Fn16511(m)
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
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = 9613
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
	dd = Fn15031(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn16033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, b, aW, g, aX, aY, ag, ah, aZ, a0, O, a1, l, B, a2, a3 int32
	var a4, n, o, C, ai, P, aj, ak, a5, Q, h, a6, R, a7, al, am int32
	var p, q, r, D, a8, a9, ba, s, E, an, ao, ap, bb, S, i, bc int32
	var bd, be, bf, bg, bh, bi, bj, d, e, aq, bk, ar, bl, as, t, bm int32
	var bn, bo, bp, bq, j, br, T, at, u, F, bs, bt, bu, G, bv, bw int32
	var au, H, bx, by, bz, av, bA, bB, bC, bD, bE, U, bF, bG, aw, bH int32
	var ax, bI, bJ, ay, f, bK, bL, az, bM, bN, v, bO, aA, I, bP, bQ int32
	var J, bR, bS, bT, bU, bV, bW, aB, bX, bY, bZ, b0, aC, w, b1, aD int32
	var b2, b3, b4, b5, b6, b7, b8, b9, k, ca, K, cb, cc, cd, aE, ce int32
	var V, aF, W, cf, aG, aH, aI, cg, x, ch, aJ, X, ci, cj, ck, cl int32
	var y, c, cm, cn, co, aK, cp, cq, cr, cs, aL, ct, cu, cv, cw, aM int32
	var cx, cy, cz, Y, Z, cA, aN, cB, cC, cD, aO, aa, cE, ab, cF, ac int32
	var cG, cH, aP, ad, z, L, ae, cI, cJ, cK, cL, af, cM, A, aQ, aR int32
	var cN, aS, N int32
	var aT, aU, cO, cP int64
	_, _ = bV, b6
	aV = m.G0
	b = aV - 48
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn14690(m, l1, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if g != 0 {
		goto x
	}
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8985304, 412, 8474500)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 15, 105, O, O)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	N = O
g:
	m.G0 = b + 48
	return N
y:
	l = 0
z:
	B = 0
	if g == B {
		n = B
		goto h
	}
	if l < 0 {
		n = B
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a2 <= l {
		n = B
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+l<<2)))
	n = a4
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	aj = 46
	ak = Fn28014(m, ai, aj)
	a = m.M
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a5 == aj {
		goto A
	}
	Q = P
B:
	h = Fn14690(m, l1, C)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if h != 0 {
		goto C
	}
	Fn15026(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15027(m, 8985304, 328, 8938490)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn15028(m, 15, 105, 8881118, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
i:
	N = 0
	goto g
a:
	return 0
x:
	if g == 0 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = aY
E:
	if ag <= 0 {
		N = 1
		goto g
	}
	ah = b + 20
	goto y
D:
	ag = -1
	goto E
A:
	Q = ak
	goto B
b:
	if A < 0 {
		goto i
	}
	aQ = 1
	aR = l + aQ
	if g == 0 {
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = cN
G:
	if aR < aS {
		l = aR
		goto z
	}
	N = aQ
	goto g
d:
	ae = b + 16
	cI = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn15908(m, cI, 8986368, 282)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Fn15908(m, cK, 8986368, 283)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if af != 0 {
		goto H
	}
I:
	Fn16527(m, af, 10145)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	A = L
	goto b
j:
	L = 0
	goto d
k:
	x = Fn16511(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if x != 0 {
		goto J
	}
K:
	if x == 0 {
		goto L
	}
	aJ = 0
	X = Fn16035(m, aJ, b+16, aJ, C, l1, x)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn16515(m, x)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if X <= 0 {
		L = X
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ck|cl == 0 {
		L = X
		goto d
	}
	y = b + 16
	c = Fn15829(m, o, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if c == 0 {
		goto M
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if cu != 0 {
		goto N
	}
O:
	Fn15026(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn15027(m, 8986368, 362, 8806510)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aM = 0
	Fn15028(m, 15, 786690, aM, aM)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	z = 0
l:
	if z != 0 {
		A = z
		goto b
	}
	goto j
o:
	aI = Fn15919(m, aH, 8985304, 374)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	if aI == 0 {
		goto j
	}
	goto k
p:
	W = Fn15919(m, aF, 8985304, 369)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	if V != 0 {
		goto P
	}
	aG = 0
Q:
	if aG != 0 {
		aH = V
		goto o
	}
	if W != 0 {
		goto k
	}
	goto j
R:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(ah))) = aU
	V = 0
	aF = R
	goto p
q:
	aE = 0
	Fn15028(m, 15, 786691, aE, aE)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	A = -1
	goto b
C:
	if Q != 0 {
		goto S
	}
	R = ai
T:
	if h == 0 {
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	al = a7
V:
	if al <= 0 {
		goto R
	}
	am = 0
	p = am
	q = am
	r = R
W:
	D = 0
	if h == D {
		s = D
		goto m
	}
	if p < 0 {
		s = D
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8 <= p {
		s = D
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+p<<2)))
	s = ba
m:
	E = *(*int32)(unsafe.Add(a, uint32(s)+8))
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = 46
	ap = Fn28014(m, an, ao)
	a = m.M
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bb == ao {
		goto X
	}
	S = 0
Y:
	if S != 0 {
		goto Z
	}
	i = an
aa:
	bc = Fn28015(m, i, 8392544)
	a = m.M
	if bc == 0 {
		goto ab
	}
	bd = Fn28015(m, i, 8938450)
	a = m.M
	if bd == 0 {
		goto ac
	}
	bg = Fn28015(m, i, 8829866)
	a = m.M
	if bg == 0 {
		goto ad
	}
	bh = Fn28015(m, i, 8788516)
	a = m.M
	if bh != 0 {
		d = q
		e = r
		goto e
	}
	bi = Fn16034(m, i, E, b+40)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto i
	}
	d = q
	e = r
e:
	aq = p + 1
	if h == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = bk
af:
	if aq < ar {
		p = aq
		q = d
		r = e
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bl != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	if e != 0 {
		V = d
		aF = e
		goto p
	}
	if d == 0 {
		goto k
	}
	aH = d
	goto o
S:
	R = Q + 1
	goto T
U:
	al = -1
	goto V
X:
	S = ap
	goto Y
Z:
	i = S + 1
	goto aa
ab:
	d = q
	e = E
	goto e
ac:
	be = Fn16034(m, i, E, b+44)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		d = q
		e = r
		goto e
	}
	goto i
ad:
	d = E
	e = r
	goto e
ae:
	ar = -1
	goto af
ag:
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = Fn15829(m, o, 16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if t != 0 {
		goto ah
	}
ai:
	Fn15026(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15027(m, 8985304, 211, 8788502)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto q
aj:
	j = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if j == 0 {
		goto r
	}
	if j == 0 {
		goto ak
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	T = br
al:
	if T <= 0 {
		goto r
	}
	at = 0
	u = at
am:
	F = 0
	if j == F {
		G = F
		goto n
	}
	if u < 0 {
		G = F
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs <= u {
		G = F
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+u<<2)))
	G = bu
n:
	bv = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bw = Fn28015(m, bv, e)
	a = m.M
	if bw == 0 {
		K = at
		goto f
	}
	au = u + 1
	if T != au {
		u = au
		goto am
	}
r:
	H = Fn15829(m, o, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if H == 0 {
		goto an
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if base.B2i32(bC == 1) == 0 {
		U = 0
		goto s
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+36)))
	bE = bD & 254
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(bE)
	U = 1
s:
	if U == 0 {
		goto ao
	}
	aw = Fn16044(m, o, e, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aw != 0 {
		f = aw
		goto t
	}
	ax = Fn16046(m, o, e, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ax != 0 {
		f = ax
		goto t
	}
	if as != 0 {
		goto ap
	}
aq:
	if as != 0 {
		goto ar
	}
	ay = -1
as:
	A = ay
	goto b
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo == 1 {
		goto aj
	}
	goto ai
f:
	A = K
	goto b
ak:
	T = -1
	goto al
an:
	Fn15026(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	av = 0
	Fn15028(m, 15, 786691, av, av)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	U = 0
	goto s
ao:
	Fn15026(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn15027(m, 8985304, 224, 8788502)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto q
t:
	if d != 0 {
		goto at
	}
au:
	v = Fn16511(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if v != 0 {
		goto av
	}
aw:
	if v == 0 {
		goto ax
	}
	aA = 0
	I = Fn16035(m, f, aA, aA, C, l1, v)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn16515(m, v)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if I == 1 {
		goto ay
	}
	if 0 < I {
		K = I
		goto f
	}
	k = I
c:
	Fn16042(m, f)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	K = k
	goto f
ap:
	Fn15013(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto aq
ar:
	ay = 0
	goto as
at:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn15908(m, bK, 8986368, 800)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = az
	if d == az {
		goto az
	}
	bM = Fn15919(m, d, 8986368, 804)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bM
az:
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 10143
	goto aw
ax:
	k = -1
	goto c
ay:
	J = 0
	bR = Fn16052(m, f, 1, J)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		k = J
		goto c
	}
	bT = Fn16050(m, f, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto aA
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB == f {
		goto u
	}
	bX = Fn16052(m, aB, 1, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16042(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	k = J
	goto c
aA:
	bV = Fn16051(m, f, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	k = J
	goto c
u:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aC == 0 {
		goto aB
	}
	aD = aC
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b3 = Fn16524(m, aD, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		K = 1
		goto f
	}
aD:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b6 = Fn16051(m, b5, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16042(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	k = 0
	goto c
aB:
	w = Fn16511(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if w != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = w
	if w == 0 {
		goto aD
	}
	aD = w
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 10140
	goto aF
P:
	aG = W
	goto Q
J:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 10143
	goto K
L:
	L = -1
	goto d
N:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if base.B2i32(cz == 1) == 0 {
		z = 0
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Y == 0 {
		goto aG
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Y != cB {
		goto aH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = Y + 10
	aa = Fn15813(m, cD, aO, 20, 8986368, 384)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aa == 0 {
		ad = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = aa
w:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = ab + cF*20
	cG = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cG
	cO = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = cP
	cH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cH + aP
	ad = aP
v:
	z = ad
	goto l
M:
	Fn15026(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aK = 0
	Fn15028(m, 15, 786691, aK, aK)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if cq == 0 {
		goto O
	}
	Fn15026(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15027(m, 8986368, 367, 8806510)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 15, 786691, aL, aL)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	z = 0
	goto l
aG:
	Z = Fn15811(m, 10, 20, 8986368, 375)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	aN = 0
	if Z == aN {
		ad = aN
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 10
	ab = Z
	goto w
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = cC
	goto w
H:
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 10144
	goto I
F:
	aS = -1
	goto G
}
func Fn16533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8834400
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
	bb = Fn28022(m, aj)
	a = m.M
	ak = 58
	al = Fn28014(m, b+80, ak)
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
	G = 8834400
t:
	be = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	H = Fn15868(m, be)
	a = m.M
	bf = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	am = Fn15868(m, bf)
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
	bj = Fn15030(m)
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
	bl = Fn15030(m)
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
	bo = Fn16111(m, 25701816, 10416)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto A
	}
B:
	Fn15026(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15027(m, 8979698, 223, 8459066)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aw = 0
	Fn15028(m, 44, 524303, aw, aw)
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
	bL = Fn15031(m)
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
	R = Fn15829(m, bO, 15)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	l = Fn15854(m, bQ)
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
	C = 9357320
H:
	n = Fn15853(m, l, i)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if n != 0 {
		goto I
	}
J:
	bY = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bY
	cN = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cP
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	b0 = bZ & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	S = Fn15835(m, b1, 22, t+-36, t+-32, e)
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
	aJ = 9297693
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
	Fn15026(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15027(m, 8984049, 362, 8742181)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = Fn15831(m, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if l2 != 0 {
		goto T
	}
	aN = 9140878
U:
	*(*int32)(unsafe.Add(a, uint32(t+-48))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if V != 0 {
		goto V
	}
	aO = 9140878
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	Fn15028(m, 44, aK, 9234061, c)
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
	aQ = Fn16548(m, d)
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
	aV = m.T0[aR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, X, l0, 0, 9737, b+336)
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
	Fn16546(m, d)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aW = 0
	F = aW
	w = aW
c:
	Fn16017(m, b+336)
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
	aY = Fn15919(m, l2, 8988820, 189)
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
	cH = Fn15033(m)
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
	Fn16534(m, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a2 = a1
ag:
	Fn16546(m, o)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn15908(m, a2, 8988820, 235)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a3 = 0
	Fn15908(m, a3, 8988820, 236)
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
	Fn15026(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn15027(m, 8988820, 82, 8419880)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 44, 786690, ad, ad)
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
	bu = *(*int32)(unsafe.Add(a, _consts[113]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if base.B2i32(bv == 1) == 0 {
		h = L
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, _consts[114]))
	if ax != 0 {
		ay = ax
		goto l
	}
	j = Fn15799(m, 10417, 10418)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if j != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[114])) = j
	if j != 0 {
		ay = j
		goto l
	}
	Fn15026(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15027(m, 8979698, 230, 8459066)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 44, 786691, N, N)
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
	bq = *(*int32)(unsafe.Add(a, _consts[115]))
	if bq != 0 {
		goto ah
	}
	goto B
l:
	az = Fn15805(m, ay, g+8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if az != 0 {
		O = az
		goto m
	}
	Fn15026(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn15027(m, 8979698, 234, 8459066)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	Fn15028(m, 44, 105, 8560516, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	O = 0
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 10422
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 10421
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 10419
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 10420
	goto aj
C:
	bE = Fn15033(m)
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
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8984049, 300, 8742181)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aE = 0
	Fn15028(m, 44, 524550, aE, aE)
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
	bW = Fn16310(m, R, 0, n, C, t+-4)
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
	Fn16311(m, R, b6, T, C, aF, 10407, 10408)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aG = T
	goto L
al:
	b3 = Fn15853(m, l, i)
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
	aJ = 9357320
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
	ca = Fn16109(m, b9)
	a = m.M
	if ca == 0 {
		E = D
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = Fn16529(m, cb, u-1)
	a = m.M
	if aL != 0 {
		goto an
	}
	aM = 0
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ce = Fn16109(m, cd)
	a = m.M
	E = aM
f:
	V = E
	goto S
an:
	cc = Fn16529(m, aL, 0)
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
	Fn16294(m, aP)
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
	cq = Fn28022(m, l2)
	a = m.M
	aU = cq
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 8549627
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
	f = Fn15906(m, 64, 8988820, 190)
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
	cF = Fn15031(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ab = f
	goto k
i:
	cC = Fn15033(m)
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
func Fn19736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn17568(m, b+24, l4, 1)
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
	Fn17568(m, b+24, l4, 1)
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
func Fn20137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aJ, b, aK, I, aL, Y, aM, g, aN, J, aO, aP, t, Z, aQ, k int32
	var aa, p, u, aR, aS, aT, aU, aV, aW, ab, aX, aY, aZ, a0, a1, a2 int32
	var z, K, A, q, B, ac, a3, ad, L, ae, N, af, h, a4, ag, a5 int32
	var a6, a7, a8, ah, a9, ba, bb, O, bc, ai, aj, bd, be, bf, P, Q int32
	var R, ak, al, am, an, l, n, f, S, d, bg, ao, bh, bi, ap, aq int32
	var ar, bj, i, C, as, at, bk, bl, au, bm, bn, bo, av, bp, aw, ax int32
	var bq, br, bs, v, bt, bu, ay, bv, bw, bx, by, bz, bA, bB, bC, az int32
	var bD, aA, bE, c, bF, bG, bH, bI, D, bJ, bK, aB, T, aC, aD, w int32
	var bL, bM, bN, bO, bP, bQ, aE, bR, bS, bT, bU, bV, bW, E, x, F int32
	var r, bX, G, bY, bZ, b0, b1, aF, b2, o, y, U, H, V, W, aG int32
	var j, s, aH, b3, e int32
	var b4, aI, X, b5 int64
	_ = bm
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(I)+24)))
	if uint32(aL) <= uint32(aK) {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn20079(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(I)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if uint32(aP-t) < uint32(J-aO) {
		goto s
	}
	if uint32(l1) < uint32(t) {
		goto t
	}
	A = 0
	q = l2
	B = l1 - t
	ac = l3
u:
	if A != 0 {
		j = A
		s = q
		goto d
	}
	if q == 0 {
		j = A
		s = q
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	L = *(*int32)(unsafe.Add(a, uint32(J+ad)))
	ae = 8
	N = int32(uint32((L^base.I32_rotr(L, int32(16)))&-16711936)>>(uint(ae)%32)) ^ base.I32_rotr(L, ae)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	af = 4
	h = a3 - af
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a4&af == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = base.I32_div_u_s(B, h)
	Q = *(*int32)(unsafe.Add(a, uint32(bf+P<<2)))
	if Q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	ak = P
	al = Q
	am = B - P*h
w:
	if l4 != 0 {
		goto x
	}
	an = 2
y:
	l = q
	n = al
	f = am
	S = ak << 2
	d = ac
z:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if uint32(bg) < uint32(n) {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = bi + S
	*(*int32)(unsafe.Add(a, uint32(ap))) = n
	if uint32(h) <= uint32(f) {
		goto B
	}
	if uint32(h) < uint32(l+f) {
		goto C
	}
	i = l
D:
	if l4|f != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(C)+64))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)+228))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(C)+232))
	if au != 0 {
		goto E
	}
	aw = as
	ax = at
F:
	bq = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br&32768 == 0 {
		goto c
	}
	v = d - 4
	if uint32(v) < uint32(l3) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+64))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+36)))
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int64) int32)(m, ay, v, i+4, b5*base.I64_extend_i32_u(n-1))
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz | (bA<<16 | bB<<24 | bC<<8)
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	o = bx
	y = 0
e:
	U = l - i
	if U == 0 {
		e = o
		goto b
	}
	if o != 0 {
		j = o
		s = U
		goto d
	}
	H = U
	V = y
	W = i + d
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG != 0 {
		l = H
		n = aG
		f = V
		S = S + 4
		d = W
		goto z
	}
	j = 0
	s = H
d:
	if j != 0 {
		e = j
		goto b
	}
	if s == 0 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78548
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	aH = 11
	Fn19918(m, aH, 9006668, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e = aH
b:
	m.G0 = b + 96
	return e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 78370
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8646157
	Y = 11
	Fn19918(m, Y, 9006668, b - -64)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		e = Y
		goto b
	}
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 78385
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	Z = 11
	Fn19918(m, Z, 9006668, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = Z
	goto b
t:
	if uint32(t) < uint32(l1+l2) {
		goto G
	}
	k = l2
H:
	aa = l1 + J
	if l4 != 0 {
		goto I
	}
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, l3, aa, k)
f:
	K = 0
j:
	A = K
	q = l2 - k
	B = 0
	ac = l3 + k
	goto u
G:
	k = t - l1
	goto H
I:
	p = *(*int32)(unsafe.Add(a, uint32(I)+72))
	u = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if aR&4 == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(aS) < uint32(aT) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if aU == 0 {
		goto J
	}
	aV = Fn20013(m, p)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = aV
l:
	if z != 0 {
		K = z
		goto j
	}
J:
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, aa, l3, k)
	goto f
k:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if ab != 0 {
		K = ab
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+156))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+168))
	if uint32(aY) < uint32(aX) {
		goto K
	}
	a1 = Fn20015(m, p)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = a1
	goto l
K:
	aZ = Fn20014(m, p)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = aZ
	goto l
h:
	R = 0
	if N == R {
		j = R
		s = q
		goto d
	}
	ak = R
	al = N
	am = B
	goto w
v:
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	aI = base.I64_extend_i32_u(h)
	X = base.I64_div_s(b4+(aI+(base.I64_extend_i32_u(ad)^-1)), aI)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[116]))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if base.I64_extend_i32_s(a6) < X<<2 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = a8
L:
	aj = base.I32_wrap_i64(X) << 2
	if aj != 0 {
		goto M
	}
N:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	be = bd | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(be)
	goto h
m:
	ah = *(*int32)(unsafe.Add(a, _consts[117]))
	if ah == 0 {
		goto O
	}
	a9 = m.T0[ah].(func(*base.Module, int32) int32)(m, 413)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		e = 7
		goto b
	}
O:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = Fn19932(m, bb, X<<3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if O != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
		ai = O
		goto L
	}
	e = 7
	goto b
M:
	base.MemoryFill(m, ai, int32(0), aj)
	goto N
x:
	an = 0
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 78458
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	ao = 11
	Fn19918(m, ao, 9006668, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = ao
	goto b
B:
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if aq != 0 {
		goto P
	}
	ar = Fn20281(m, g, n, 0, b+88)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ar != 0 {
		j = ar
		s = l
		goto d
	}
	H = l
	V = f - h
	W = d
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	H = l
	V = f - h
	W = d
	goto i
C:
	i = h - f
	goto D
c:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = *(*int32)(unsafe.Add(a, uint32(az)+220))
	aA = m.T0[bD].(func(*base.Module, int32, int32, int32, int32) int32)(m, az, n, b+92, an)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aA != 0 {
		o = aA
		y = f
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l4 == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bF == 1 {
		goto Q
	}
R:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bI&32 == 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(D)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(D)+128))
	*(*int32)(unsafe.Add(a, uint32(D)+128)) = bK - 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 78528
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8646157
	aF = 11
	Fn19918(m, aF, 9006668, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = aF
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bm = Fn20254(m, au, n, b+92)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bo != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = av
	ax = bp
	goto F
S:
	Fn19977(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto T
n:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = int32(uint32((T^base.I32_rotr(T, int32(16)))&-16711936)>>(uint(aC)%32)) ^ base.I32_rotr(T, aC)
	aD = f + aB + 4
	if l4 != 0 {
		goto U
	}
	if i == 0 {
		goto g
	}
	base.MemoryCopy(m, d, aD, i)
g:
	x = 0
o:
	F = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == F {
		o = x
		y = F
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if bX&32 != 0 {
		goto V
	}
	Fn19977(m, r)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	o = x
	y = F
	goto e
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if bH == 0 {
		goto n
	}
	goto R
U:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bL&4 == 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bM) < uint32(bN) {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if bO == 0 {
		goto W
	}
	bP = Fn20013(m, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	E = bP
q:
	if E != 0 {
		x = E
		goto o
	}
W:
	if i == 0 {
		goto g
	}
	base.MemoryCopy(m, aD, d, i)
	goto g
p:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if aE != 0 {
		x = aE
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)+156))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+168))
	if uint32(bS) < uint32(bR) {
		goto X
	}
	bV = Fn20015(m, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	E = bV
	goto q
X:
	bT = Fn20014(m, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	E = bT
	goto q
V:
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+144))
	*(*int32)(unsafe.Add(a, uint32(G)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+128))
	*(*int32)(unsafe.Add(a, uint32(G)+128)) = bZ - 1
	o = x
	y = F
	goto e
}
func Fn20334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, b, h, v, D, w, ax, ay, c, E, i, F, az, j, G, H int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, I, J, p, K, aJ, L, N int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, O, aS, x, y, aT, aU, aV, aW int32
	var aX, P, aY, aZ, a0, Q, a1, R, S, z, k, a2, T, a3, A, a4 int32
	var a5, a6, a7, a8, a9, U, f, ba, bb, bc, bd, V, g, l, be, bf int32
	var bg, bh, bi, bj, W, bk, bl, bm, bn, bo, bp, q, bq, br, bs, bt int32
	var bu, bv, X, bw, bx, Y, by, e, bz, Z, bA, bB, bC, bD, aa, ab int32
	var bE, bF, ac, ad, bG, bH, ae, bI, bJ, bK, af, bL, ag, bM, bN, bO int32
	var ah, bP, ai, bQ, bR, bS, bT, aj, bU, bV, bW, bX, ak, bY, bZ, b0 int32
	var n, b1, r, b2, b3, b4, b5, al, s, am, an, B, ao, o, b6, t int32
	var b7, b8, b9, ca, u, C, ap, cb, aq, cc, cd, ar, ce, as, cf, cg int32
	var ch, at, au, ci, av, cj, d int32
	var ck, cl int64
	aw = m.G0
	b = aw - 112
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if uint32(E) <= uint32(i) {
		goto p
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+64))
	H = G + i<<1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aE < 0 {
		goto q
	}
	I = E
	J = G
r:
	p = aD + (aA<<8|aB)&aC
	if uint32(p) < uint32(J+I&65535) {
		goto s
	}
	L = 0
	N = l1 & 2
	if N == L {
		x = L
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aK == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)+40))
	aQ = base.I32_div_u_s(aP<<1, int32(3))
	if aQ < aL+aN+2 {
		goto g
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if aR != 1 {
		x = 1
		goto f
	}
g:
	O = Fn20279(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if O != 0 {
		d = O
		goto b
	}
	x = 0
f:
	y = l0 + 116
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aT != 0 {
		goto h
	}
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aW = aV & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aX != 0 {
		goto c
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if P == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if aZ == 0 {
		goto c
	}
	a0 = P - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(a0)
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if R&32 == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if S != 0 {
		goto t
	}
u:
	a3 = R & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a3)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a5 != 0 {
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if a6 == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if U != 0 {
		goto w
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if be&4 == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(bf) < uint32(bg) {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if bh == 0 {
		goto x
	}
	bi = Fn20013(m, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	q = bi
k:
	if q != 0 {
		d = q
		goto b
	}
x:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[bq].(func(*base.Module, int32, int32, int32))(m, c, p, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	if bs != bt {
		goto y
	}
	X = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+98)))
	Fn20368(m, c, i, bw, b+108)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y != 0 {
		d = Y
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if by == 0 {
		goto A
	}
B:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	if bX<<1 < bV*3 {
		goto C
	}
D:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if j < bZ {
		goto E
	}
F:
	if x != 0 {
		goto G
	}
	as = Fn20339(m, l0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if N != 0 {
		goto H
	}
I:
	if as != 16 {
		goto J
	}
	at = 0
K:
	d = at
b:
	m.G0 = b + 112
	return d
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 83103
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	av = 11
	Fn19918(m, av, 9006668, b+32)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d = av
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 83090
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8646157
	au = 11
	Fn19918(m, au, 9006668, b - -64)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = au
	goto b
n:
	if uint32(D) < 3 {
		goto M
	}
	w = Fn20140(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w != 0 {
		d = w
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ay != 0 {
		d = 0
		goto b
	}
	goto o
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 83099
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8646157
	F = 11
	Fn19918(m, F, 9006668, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = F
	goto b
q:
	aF = Fn20366(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	I = aI
	J = aH
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 83106
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	K = 11
	Fn19918(m, K, 9006668, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = K
	goto b
c:
	Q = Fn20337(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if Q != 0 {
		d = Q
		goto b
	}
	goto h
l:
	A = Fn20035(m, k, z, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	if A != 0 {
		d = A
		goto b
	}
	goto i
t:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = S
N:
	if l0 != k {
		goto O
	}
P:
	T = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if T != 0 {
		k = T
		goto N
	}
	if l0 == 0 {
		goto v
	}
	goto u
O:
	if z == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if a2 == z {
		goto l
	}
	goto P
w:
	f = U
Q:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ba&16 == 0 {
		goto e
	}
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if bc != a7 {
		goto e
	}
	cl = *(*int64)(unsafe.Add(a, uint32(f)+32))
	if cl != ck {
		goto e
	}
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bd)
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if V != 0 {
		f = V
		goto Q
	}
	goto d
j:
	W = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if W != 0 {
		d = W
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+156))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+168))
	if uint32(bl) < uint32(bk) {
		goto R
	}
	bo = Fn20015(m, g)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	q = bo
	goto k
R:
	bm = Fn20014(m, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	q = bm
	goto k
y:
	bu = Fn20367(m, c, p, b+80)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	X = bu
	goto z
A:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bz < 0 {
		goto S
	}
T:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	aa = 1
	ab = bC + bD<<(uint(aa)%32)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ab-2))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ab-aa))))
	ac = bB & (bE<<8 | bF)
	if uint32(ac) <= 3 {
		goto U
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if j < bH-1 {
		goto V
	}
	ae = y
W:
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+56))
	af = bK + ac
	bL = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ag = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v)+84))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ah = Fn20023(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if ah == 0 {
		goto X
	}
Y:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	Fn20368(m, e, bS-1, ag, b+108)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		d = aj
		goto b
	}
	goto B
S:
	Z = Fn20366(m, e)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if Z != 0 {
		d = Z
		goto b
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83197
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	ad = 11
	Fn19918(m, ad, 9006668, b+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = ad
	goto b
V:
	ae = l0 + j<<2 + 124
	goto W
X:
	ai = 4
	bQ = Fn20372(m, c, i, af-ai, ag+ai, bN, bJ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	goto Y
C:
	ak = Fn20371(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if ak != 0 {
		d = ak
		goto b
	}
	goto D
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if b1&32 != 0 {
		goto Z
	}
	Fn19977(m, n)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
aa:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	al = b5 - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(al)
	s = base.I32_extend8_s(al)
	if j < s {
		goto ab
	}
	ap = s
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+ap<<2+120)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cb
	aq = Fn20371(m, l0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aq != 0 {
		d = aq
		goto b
	}
	goto F
Z:
	r = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+144))
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+128))
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = b3 - 1
	goto aa
ab:
	am = s
	an = s
ad:
	B = an - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(B)
	ao = *(*int32)(unsafe.Add(a, uint32(l0+120+am<<2)))
	if ao == 0 {
		u = B
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if b6&32 != 0 {
		goto ae
	}
	Fn19977(m, o)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	u = ca
m:
	C = base.I32_extend8_s(u)
	if j < C {
		am = C
		an = u
		goto ad
	}
	ap = C
	goto ac
ae:
	t = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+144))
	*(*int32)(unsafe.Add(a, uint32(t)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+128))
	*(*int32)(unsafe.Add(a, uint32(t)+128)) = b8 - 1
	u = B
	goto m
G:
	cd = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cd)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if !(uint32(ar) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	ce = ar - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(ce)
	d = 0
	goto b
H:
	Fn20280(m, l0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ch)
	goto I
J:
	at = as
	goto K
}
func Fn20535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bd, o, b, be, bf, ab, bg, ac, bh, bi, ad, ae, bj, B, af, C int32
	var D, bk, bl, bm, ag, bn, ah, bo, bp, bq, br, bs, bt, E, bu, ai int32
	var bv, bw, aj, bx, by, bz, ak, bA, bB, al, bC, bD, bE, bF, bG, p int32
	var d, am, q, c, bH, an, F, bI, r, s, t, ao, ap, bJ, aq, ar int32
	var as, bK, at, au, bL, l, av, aw, u, bM, G, H, I, ax, bN, bO int32
	var ay, v, J, az, bP, bQ, aA, aB, K, aC, aD, aE, L, aF, bR, bS int32
	var aG, aH, aI, aJ, aK, aL, aM, w, bT, bU, N, O, P, aN, bV, bW int32
	var aO, aP, Q, aQ, aR, n, aS, aT, bX, bY, R, aU, aV, bZ, e, aW int32
	var f, aX, S, b0, b1, b2, T, b3, b4, b5, b6, b7, aY, b8, b9, ca int32
	var cb, cc, aZ, cd, g, U, ce, a0, cf, cg, ch, x, y, ci, a1, cj int32
	var ck, V, a2, a3, cl, h, a4, i, a5, W, cm, cn, co, X, cp, cq int32
	var cr, cs, ct, a6, cu, cv, cw, cx, cy, a7, cz, j, Y, cA, a8, cB int32
	var cC, cD, z, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, a9, cW, cX, cY, cZ, c0, ba, c1, k, Z, c2 int32
	var aa, c3, c4, c5, A, c6, bb, c7 int32
	var bc int64
	_, _, _, _, _, _, _ = b0, cf, cm, cB, cP, cR, c3
	bd = m.G0
	o = bd - 16
	m.G0 = o
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if be != 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+77)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(bg)
	ac = l0 + 4
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+78)))
	if bi&1 == 0 {
		goto s
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 2 <= B {
		goto u
	}
v:
	if bh&1 == 0 {
		goto w
	}
x:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if bp == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq | 16
h:
	if l1 == 0 {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bw != 0 {
		goto i
	}
	aj = Fn20547(m, b, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 <= aj {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bz != 0 {
		goto i
	}
	p = l1
	d = 0
j:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if am == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = Fn19943(m, b, base.I64_extend_i32_u(q)+1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if q != 0 {
		goto A
	}
B:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(an)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(F)+uint32(_consts[118]))))
	if bI < an {
		goto C
	}
D:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if at < au {
		goto E
	}
F:
	n = 0
G:
	if n != 0 {
		goto H
	}
	y = Fn20112(m, l0, 0, c, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if a1 == 0 {
		goto I
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	V = ck + 12
	a2 = -1
J:
	a3 = a2 + 1
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if cl != a1 {
		V = V + 16
		a2 = a3
		goto J
	}
	h = a3
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a4 != 0 {
		goto L
	}
	i = l0
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	W = int32(1) << (uint(h) % 32)
	if a5&W != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = int32(int64(W) | int64(a5))
	if h != 1 {
		goto k
	}
	cm = Fn20002(m, i)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
k:
	co = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = int32(int64(co) | int64(W))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = X + 3
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn20692(m, l0, h, X, cp, 8715946)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20693(m, l0, y, 0, X, cr+1, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a6 == 0 {
		goto N
	}
	j = a6
O:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if cA <= Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = Y + 1
	cD = *(*int32)(unsafe.Add(a, uint32(j)+104))
	z = cD + Y*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z))) = 152
c:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(cE) <= uint32(c) {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(cF) <= uint32(c) {
		goto Q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(cH) {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
b:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if cV != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a9 == 0 {
		goto R
	}
	k = a9
S:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+108))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if c2 <= Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = Z + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+104))
	A = c5 + Z*20
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(A)+1)) = bc
	c6 = 168
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(c6)
	*(*int64)(unsafe.Add(a, uint32(A)+9)) = bc
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
d:
	m.G0 = o + 16
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bb
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c7 + 1
	goto d
s:
	ad = 0
	ae = Fn20121(m, b, ad, ac, ad)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ae != 0 {
		bb = ae
		goto m
	}
	goto t
a:
	return
u:
	af = 4
	C = B<<(uint(af)%32) - af
	D = B + 1
U:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+C)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+78)))
	if bm&1 == 0 {
		goto V
	}
W:
	ah = D - 1
	if 2 < uint32(ah) {
		C = C - 16
		D = ah
		goto U
	}
	goto v
V:
	ag = Fn20121(m, b, D-2, ac, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ag != 0 {
		bb = ag
		goto m
	}
	goto W
w:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo & -2
	goto x
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if br <= 0 {
		goto b
	}
	Fn20691(m, l0, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bt < 3 {
		goto b
	}
	E = 2
X:
	Fn20691(m, l0, E)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ai = E + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ai < bv {
		E = ai
		goto X
	}
	goto b
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+181)))
	if bA != 0 {
		goto Y
	}
	al = Fn20547(m, ak, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if al < 0 {
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bE == 0 {
		goto aa
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+al<<4)))
	p = l2
	d = bG
	goto j
z:
	Fn20691(m, l0, aj)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
Y:
	Fn19984(m, l0, 8802038, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	Fn19984(m, l0, 9031428, o)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
aa:
	p = l2
	d = 0
	goto j
A:
	base.MemoryCopy(m, c, am, q)
	goto B
C:
	if F == 91 {
		goto ab
	}
	r = F
ac:
	s = 1
	t = c
ad:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	if r == ao {
		goto ae
	}
	aq = ao
	ar = s
af:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aq)
	as = 1
	s = ar + as
	t = t + as
	goto ad
ab:
	r = 93
	goto ac
ag:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bK)
	goto D
ae:
	ap = s + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+ap))))
	if r != bJ {
		goto ag
	}
	aq = r
	ar = ap
	goto af
E:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = at
ah:
	av = base.B2i32(uint32(l) < 2)
	aw = bL + (l^av)<<4
	u = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if d == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	G = bM
	H = d
ai:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I == ax {
		goto aj
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[119]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[119]))))
	if bN != bO {
		goto ak
	}
al:
	ay = 1
	G = G + ay
	H = H + ay
	goto ai
f:
	aR = l + 1
	if aR != au {
		l = aR
		goto ah
	}
	goto F
e:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA == 0 {
		goto am
	}
	aB = aA
	K = c + 1
	aC = 0
an:
	aD = (aC + aB&223) * -1640531535
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aE != 0 {
		aB = aE
		K = K + 1
		aC = aD
		goto an
	}
	L = aD
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if aF != 0 {
		goto ap
	}
	aH = u + 28
	aI = u + 32
aq:
	aJ = 25704900
	aK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aK == 0 {
		Q = aJ
		goto g
	}
	aL = aI
	aM = aK
ar:
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if L != bT {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	N = bU
	O = c
as:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if P == aN {
		goto at
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[119]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[119]))))
	if bV != bW {
		goto n
	}
au:
	aO = 1
	N = N + aO
	O = O + aO
	goto as
ak:
	if av != l {
		goto f
	}
	v = 0
av:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[120]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v+d))))
	if J == az {
		goto aw
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[119]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[119]))))
	if bP != bQ {
		goto f
	}
ax:
	v = v + 1
	goto av
aj:
	if I != 0 {
		goto al
	}
	goto e
aw:
	if J != 0 {
		goto ax
	}
	goto e
am:
	L = 0
	goto ao
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bS = base.I32_rem_u_s(L, bR)
	aG = aF + bS<<3
	aH = aG
	aI = aG + 4
	goto aq
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aQ != 0 {
		n = aQ
		goto G
	}
	goto f
ay:
	Q = aJ
	goto g
n:
	aP = aM - 1
	if aP != 0 {
		aL = w
		aM = aP
		goto ar
	}
	goto ay
at:
	if P != 0 {
		goto au
	}
	Q = w
	goto g
H:
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+60))
	if aT == 0 {
		goto az
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	R = bY + 12
	aU = -1
aA:
	aV = aU + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if bZ != aT {
		R = R + 16
		aU = aV
		goto aA
	}
	e = aV
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aW != 0 {
		goto aC
	}
	f = l0
aD:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+92))
	S = int32(1) << (uint(e) % 32)
	if aX&S != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = int32(int64(S) | int64(aX))
	if e != 1 {
		goto o
	}
	b0 = Fn20002(m, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = int32(int64(b2) | int64(S))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = T + 3
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn20692(m, l0, e, T, b3, 8420780)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn20693(m, l0, aS, n, T, b5+1, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aY == 0 {
		goto aE
	}
	g = aY
aF:
	U = *(*int32)(unsafe.Add(a, uint32(g)+108))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if ce <= U {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = U + 1
	ch = *(*int32)(unsafe.Add(a, uint32(g)+104))
	x = ch + U*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x))) = 152
	goto c
az:
	e = -32768
	goto aB
aC:
	f = aW
	goto aD
aE:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b8 != 0 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+80)))
	if ca&8 != 0 {
		goto p
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cc = cb | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cc)
p:
	aZ = Fn20115(m, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aZ == 0 {
		goto c
	}
	g = aZ
	goto aF
aG:
	a0 = 0
	cf = Fn20127(m, g, 152, e, a0, a0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto c
I:
	h = -32768
	goto K
L:
	i = a4
	goto M
N:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cu != 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+80)))
	if cw&8 != 0 {
		goto q
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cy = cx | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cy)
q:
	a7 = Fn20115(m, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	j = a7
	goto O
P:
	a8 = 0
	cB = Fn20127(m, j, 152, h, a8, a8)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
l:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if cJ != 0 {
		goto aH
	}
	cL = *(*int32)(unsafe.Add(a, _consts[121]))
	if cL != 0 {
		goto aI
	}
aJ:
	cT = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[cT].(func(*base.Module, int32))(m, c)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto b
aH:
	Fn19923(m, b, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
aI:
	cM = *(*int32)(unsafe.Add(a, _consts[116]))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = 25704416
	cQ = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = cQ - cN
	cR = 25704452
	cS = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = cS - 1
	goto aJ
R:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cW != 0 {
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+80)))
	if cY&8 != 0 {
		goto r
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	c0 = cZ | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(c0)
r:
	ba = Fn20115(m, l0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if ba == 0 {
		goto d
	}
	k = ba
	goto S
T:
	aa = 0
	c3 = Fn20127(m, k, 168, aa, aa, aa)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	i = 25704920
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
	z = 9076934
v:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	if an&4 != 0 {
		goto w
	}
	A = 9357320
x:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 128
	Fn19939(m, b+232, 8560005, b+112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8890828
	Fn19939(m, b+232, 8562922, b+96)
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
	Fn19939(m, b+232, 9248220, b - -64)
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
	bz = Fn19946(m, b+232)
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
	z = 9094446
	goto v
w:
	A = 9038983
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
		l = 9015038
		goto e
	}
	if e&16384 != 0 {
		l = 9015071
		goto e
	}
	if e&67108928 != 0 {
		goto I
	}
	C = 8569309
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
	av = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(F)+3)) = av
	aw = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
L:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn19939(m, b+232, l, b+32)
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
		n = 9139997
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
	K = 9139187
S:
	Fn19939(m, b+232, K, b+16)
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
		q = 9139997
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
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	*(*uint8)(unsafe.Add(a, uint32(P)+4)) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if uint32(p) < uint32(G) {
		goto X
	}
	Q = 9139187
Y:
	Fn19939(m, b+232, Q, b)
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
	l = 9011697
	goto e
G:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(B)+55)))
	if ar&3 == 2 {
		goto ae
	}
	goto H
I:
	C = 8569300
	goto J
K:
	Fn19934(m, b+232, 9296124, 7)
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
	Fn19934(m, b+232, 9260379, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto P
Q:
	n = 8890828
	goto m
R:
	K = 9233657
	goto S
U:
	q = 8890828
	goto n
V:
	Fn19934(m, b+232, 9296553, 5)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto W
X:
	Q = 9233657
	goto Y
Z:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	Fn20832(m, b+232, h, aT, g, g, 9156401)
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
	Fn20832(m, b+232, h, aW, g, T, 9156972)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto ac
ad:
	Fn19934(m, b+232, 9260179, 1)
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
	bC = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(s)+13)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[131]))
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
	aa = 8561966
ai:
	Fn19939(m, b+232, aa, b+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8890828
	Fn19939(m, b+232, 8569642, b+80)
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
	Fn19934(m, b+232, 9295267, 21)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto ag
ah:
	aa = 8560649
	goto ai
C:
	Fn19939(m, b+232, 9074454, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto D
j:
	bl = *(*int32)(unsafe.Add(a, _consts[121]))
	if bl != 0 {
		goto aj
	}
ak:
	bt = *(*int32)(unsafe.Add(a, _consts[122]))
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
	Fn19923(m, d, f)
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
	bm = *(*int32)(unsafe.Add(a, _consts[116]))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 25704416
	bq = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = bq - bn
	br = 25704452
	bs = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = bs - 1
	goto ak
d:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ad = bB
	goto F
}
func Fn20981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, B, V, aI, aJ, aK, aL, w, x, aM, aN, W, aO, aP, aQ, i int32
	var aR, X, y, aS, Y, r, C, j, Z, D, E, aT, aU, aa, F, G int32
	var ab, aV, aW, H, I, J, ac, ad, ae, K, af, L, ag, k, ah, ai int32
	var aj, N, aX, ak, al, am, s, aY, an, e, ao, ap, aZ, l, h, a0 int32
	var a1, a2, a3, aq, a4, a5, a6, d, a7, a8, a9, ba, bb, O, bc, bd int32
	var be, P, bf, ar, bg, bh, bi, c, Q, bj, bk, b, bl, bm, bn, bo int32
	var z, as, bp, bq, br, bs, bt, t, R, bu, bv, at, au, bw, bx, by int32
	var u, bz, av, bA, bB, bC, bD, bE, aw, bF, bG, bH, S, bI, T, ax int32
	var bJ, bK, bL, bM, ay, bN, bO, bP, bQ, bR, az, bS, bT, bU, aA, aB int32
	var bV, bW, n, v, A, bX, bY, bZ, f, b0, b1, b2, q int32
	var U, aC, aD, aE, aF, o, p, aG, b3, b4, aH int64
	_, _ = bd, bT
	g = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	U = int64(1) << (uint(base.I64_extend_i32_u(B)) % 64)
	if U&-6148914691236517206 != 0 {
		q = g
		goto d
	}
	if U&1125899907104772 == 0 {
		e = g
		goto c
	}
	V = 514
	if B&V != V {
		goto j
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aI != 1 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = aJ
u:
	if w == 0 {
		e = g
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if x&2 == 0 {
		goto k
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aM != 1 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = aN
e:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+228))
	if X == 0 {
		e = g
		goto c
	}
	y = X
v:
	aS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aS == -429938 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if Y != 0 {
		y = Y
		goto v
	}
	e = g
c:
	if uint32(l2) < 2 {
		goto x
	}
	ao = 0
y:
	ap = l2 & 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	h = e
z:
	if l != 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[121]))
	if a2 != 0 {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, _consts[132]))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = bh
C:
	if c == 0 {
		goto D
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	if h == 0 {
		b = c
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = base.I64_extend_i32_u(Q)
	if l == 0 {
		aA = c
		aB = Q
		aH = aG
		goto m
	}
	bj = Fn19943(m, l, aG)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	n = c
	v = Q
	A = bj
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A == 0 {
		goto F
	}
	if v != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+37)))
	*(*uint8)(unsafe.Add(a, uint32(n)+37)) = uint8(bY)
	Fn20477(m, h)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	return n
d:
	return q
j:
	if B&1 != 0 {
		e = g
		goto c
	}
	aK = Fn19937(m, l1, 1)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		w = aK
		goto u
	}
a:
	return 0
k:
	if x&16 != 0 {
		goto I
	}
	if x&1 != 0 {
		i = 0
		goto e
	}
	aP = Fn20054(m, l1, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = aP
	goto e
I:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x&1024 == 0 {
		i = W
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = aO + W
	goto e
w:
	r = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if r == 0 {
		e = g
		goto c
	}
	C = 0
	j = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if j <= C {
		k = C
		goto f
	}
	Z = r + 8
	D = C
	E = Z
J:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if aU == w {
		k = D
		goto f
	}
	aa = D + 1
	if j != aa {
		D = aa
		E = E + 4
		goto J
	}
	F = 0
	G = Z
K:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if i == aV {
		goto L
	}
M:
	ag = F + 1
	if j != ag {
		F = ag
		G = G + 4
		goto K
	}
	e = g
	goto c
f:
	if j <= k {
		goto N
	}
	ah = j - 1
	if ah <= k {
		goto O
	}
	ai = r + 8
	aj = 2
	N = ai + k<<(uint(aj)%32)
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	ak = (j + (k ^ -1)) << (uint(aj) % 32)
	if ak != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(ai+j<<2-4))) = aX
	al = ah
R:
	am = 0
	s = *(*int32)(unsafe.Add(a, uint32(r+al<<2+8)))
	if s == am {
		e = am
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+24))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aY + an
	if l2&an == 0 {
		q = s
		goto d
	}
	e = s
	goto c
L:
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	H = 0
	if i == H {
		L = H
		goto n
	}
	I = aW
	J = w
	ac = i
S:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ad == ae {
		goto T
	}
	L = ad - ae
n:
	if L == 0 {
		k = F
		goto f
	}
	goto M
T:
	K = 1
	af = ac - K
	if af != 0 {
		I = I + K
		J = J + K
		ac = af
		goto S
	}
	L = H
	goto n
N:
	e = g
	goto c
O:
	al = k
	goto R
P:
	base.MemoryCopy(m, N, N+4, ak)
	goto Q
x:
	ao = l0
	goto y
g:
	q = 0
	goto d
b:
	Fn20477(m, h)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn20477(m, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn20064(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto g
m:
	bV = Fn19930(m, aH)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	n = aA
	v = aB
	A = bV
	goto E
U:
	if 2 <= uint32(l2) {
		goto V
	}
	Fn20477(m, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = Fn19988(m, bS, 9070346, -1, az, -1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto g
l:
	if U&281474976776193 == 0 {
		goto o
	}
	bl = Fn20439(m, l1, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto o
	}
	if ap == 0 {
		q = b
		goto d
	}
	bn = Fn20459(m, b, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		f = b
		goto b
	}
	q = b
	goto d
A:
	a0 = Fn19943(m, l, 56)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = a0
	goto C
B:
	a3 = *(*int32)(unsafe.Add(a, _consts[133]))
	aq = m.T0[a3].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[134]))
	if uint32(a5) <= 55 {
		goto W
	}
X:
	aC = *(*int64)(unsafe.Add(a, _consts[135]))
	if aC <= 0 {
		goto h
	}
	aD = base.I64_extend_i32_s(aq)
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[123])))
	if aC-aD <= aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 0
h:
	a6 = *(*int32)(unsafe.Add(a, _consts[132]))
	d = m.T0[a6].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if d == 0 {
		f = 0
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[116]))
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[123]))
	O = a9 + bb
	*(*int32)(unsafe.Add(a, _consts[123])) = O
	bc = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(bc) < uint32(O) {
		goto Z
	}
aa:
	bd = 25704452
	be = *(*int32)(unsafe.Add(a, _consts[124]))
	P = be + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = P
	bf = *(*int32)(unsafe.Add(a, _consts[138]))
	if uint32(bf) < uint32(P) {
		goto ab
	}
ac:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	if h == 0 {
		b = d
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = d
	aB = ar
	aH = base.I64_extend_i32_u(ar)
	goto m
W:
	*(*int32)(unsafe.Add(a, _consts[134])) = 56
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[136])) = 1
	aF = *(*int64)(unsafe.Add(a, _consts[139]))
	if aF == 0 {
		goto h
	}
	if aE < aF-aD {
		goto h
	}
	f = 0
	goto b
Z:
	*(*int32)(unsafe.Add(a, _consts[137])) = O
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[138])) = P
	goto ac
D:
	f = 0
	goto b
o:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	as = 514
	if z&as != as {
		goto p
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if bp != 1 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = z
	R = bq
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	if t&2 == 0 {
		goto r
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if bu != 1 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = bv
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if bz == 0 {
		goto ad
	}
	f = b
	goto b
p:
	if z&1 != 0 {
		t = z
		R = 0
		goto q
	}
	br = Fn19937(m, l1, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	t = bt
	R = br
	goto q
s:
	goto U
ad:
	if u == 0 {
		goto s
	}
	bB = Fn20453(m, b, ao)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto ae
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if aw&18 == 0 {
		goto t
	}
	if aw&4096 == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bF == 14053 {
		goto af
	}
t:
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	bG = Fn19928(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto ag
	}
	S = Fn19930(m, b3+9)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if S == 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = 1
	T = S + 8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ax != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(T+bK))) = uint8(bL)
ak:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bN)
	bO = Fn20475(m, l0, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 7 {
		goto al
	}
	if ap != 0 {
		h = b
		goto z
	}
	q = b
	goto d
am:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if bA == av {
		goto s
	}
	f = b
	goto b
r:
	at = t & 65535
	if t&16 != 0 {
		goto an
	}
	if at&1 != 0 {
		goto am
	}
	bx = Fn20054(m, l1, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	u = bx
	goto i
an:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if at&1024 == 0 {
		u = au
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = bw + au
	goto i
ae:
	if 2 <= uint32(l2) {
		goto ao
	}
	Fn20477(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto g
ao:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(bD)
	return b
af:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = bM - 8
	b4 = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = b4 + 1
	goto ak
ag:
	f = b
	goto b
ah:
	f = b
	goto b
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, T, bJ, ax)
	goto aj
al:
	f = b
	goto b
V:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(bQ)
	return b
F:
	f = n
	goto b
G:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, A, bX, v)
	goto H
}
func Fn22023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, r, ag, ah, E, ai, aj, ak, d, s, al, am, an, f, i int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, e, t, az, aA, aB int32
	var h, aC, u, aD, aE, aF, aG, F, aH, aI, aJ, aK, G, H, I, aL int32
	var J, aM, aN, K, aO, aP, L, aQ, aR, N, aS, O, v, aT, aU, w int32
	var P, Q, R, x, p, S, aV, aW, aX, T, U, aY, aZ, a0, V, a1 int32
	var a2, a3, y, W, X, Y, q, a4, Z, a5, a6, a7, a8, a9, ba, aa int32
	var z, bb, g int32
	var A, j, k, l, n, o, ab, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var B, ac, ad, bl, ae, bm, C, bn, bo, bp, bq, af, br, D int64
	_ = aD
	c = m.G0
	b = c + -64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = base.B2i32(uint32(ah) <= uint32(ag))
q:
	if E != 0 {
		g = 81
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch ai {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
		g = 2
	}
d:
	m.G0 = b - -64
	return g
p:
	E = 1
	goto q
l:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	C = ae - bm
	w = -1
	if 0 <= C {
		goto t
	}
	R = 0
u:
	x = R
v:
	if x != 0 {
		goto w
	}
x:
	Fn22024(m, l0, l1, 8754416)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa
	g = aa
	goto d
s:
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ae = bl
	goto l
k:
	aj = Fn21348(m, l2, c+-4, c+-8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto y
	}
z:
	g = 81
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 4294967296
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	goto k
a:
	return 0
y:
	d = l0 + 36
A:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	switch s {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s < F {
		goto D
	}
	I = F
E:
	switch I - 2 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	case 8:
		goto H
	}
	Fn21514(m, l1, 8736979, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
e:
	K = 56
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn21514(m, l1, 8956187, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = K
	goto d
g:
	aT = Fn21348(m, l2, c+-4, c+-8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto A
	}
	goto z
m:
	if v&3 != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	Fn22024(m, l0, l1, 8949749)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		ae = ac
		goto l
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(L)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = 0
	N = Fn22031(m, c+-8, L, aQ, aR, ad, ad, l3, c+-4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if N != 0 {
		g = N
		goto d
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O
	g = O
	goto d
G:
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	B = bj | bk<<8
	goto h
H:
	ab = int64(*(*int8)(unsafe.Add(a, uint32(l0)+26)))
	if ab < 0 {
		goto K
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	be = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+30)))
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	B = bc | (bd<<48 | ab<<56 | be<<40 | bf<<32 | bg<<24 | bh<<16 | bi<<8)
	goto h
n:
	B = base.I64_extend_i32_u(J) & 255
	goto h
C:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aA)
	Fn21349(m, l2, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if base.I32_extend8_s(h) < 0 {
		goto L
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = base.B2i32(uint32(h) < 126)
	if uint32(h) < 126 {
		goto o
	}
	if u&16 == 0 {
		goto o
	}
	Fn21514(m, l1, 8766697, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	goto e
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(am)
	Fn21349(m, l2, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	switch i - 128 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3, 4, 5, 6, 7:
		goto P
	case 8:
		e = 8
		goto c
	case 9:
		goto Q
	case 10:
		goto R
	default:
	}
	switch i {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	case 8:
		goto V
	case 9:
		goto W
	case 10:
		goto X
	}
P:
	if i&112 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn21514(m, l1, 8421925, c+-32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	goto e
Z:
	t = f & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	if t != 0 {
		v = t
		goto m
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	v = e
	goto m
Q:
	e = 16
	goto c
R:
	e = 64
	goto c
X:
	Fn21514(m, l1, 8823076, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
W:
	Fn21514(m, l1, 8823111, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
V:
	Fn21514(m, l1, 8823146, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
O:
	if f&4 == 0 {
		goto aa
	}
	Fn21514(m, l1, 8746066, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
U:
	if f&4 == 0 {
		goto ab
	}
	Fn21514(m, l1, 8746066, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
N:
	if f&4 == 0 {
		goto ac
	}
	Fn21514(m, l1, 8746120, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
T:
	if f&4 == 0 {
		goto ad
	}
	Fn21514(m, l1, 8746120, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
M:
	if f&4 != 0 {
		goto Z
	}
	Fn21514(m, l1, 8819981, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
S:
	if f&4 != 0 {
		e = f
		goto c
	}
	Fn21514(m, l1, 8819981, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
ad:
	e = 5
	goto c
ac:
	e = 1
	goto c
ab:
	e = 6
	goto c
aa:
	e = 2
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	Fn21514(m, l1, 8421870, c+-16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
L:
	Fn21514(m, l1, 8823013, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	goto e
o:
	if u&64 != 0 {
		goto ae
	}
	if uint32(h) < 126 {
		goto i
	}
	if u&8 == 0 {
		goto i
	}
	Fn21514(m, l1, 8766767, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	goto e
i:
	switch h - 126 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	J = h
	goto n
ae:
	if uint32(h) < 126 {
		goto i
	}
	Fn21514(m, l1, 8766628, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 10
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 4
	goto g
D:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(s+(l0+24)))) = uint8(aI)
	Fn21349(m, l2, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G < H {
		goto g
	}
	I = H
	goto E
F:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	J = aL
	goto n
K:
	Fn21514(m, l1, 8900401, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	goto J
j:
	Fn22024(m, l0, l1, 8754416)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	g = z
	goto d
t:
	if 4294967295 < uint64(C) {
		goto ah
	}
	P = base.I32_wrap_i64(C)
	if uint32(P) < uint32(w) {
		goto ai
	}
	Q = w
aj:
	R = Q
	goto u
ah:
	x = w
	goto v
ai:
	Q = P
	goto aj
w:
	p = x
ak:
	S = 81
	aV = Fn21348(m, l2, c+-4, c+-8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		z = S
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+204)))
	if aX&1 != 0 {
		z = S
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(p) < uint32(T) {
		goto al
	}
	U = T
am:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	V = Fn22031(m, aY, U, aZ, a0, bn, bo, l3, c+-12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if V != 0 {
		z = V
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn21349(m, l2, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	af = bp + bq
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	br = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	D = br - af
	y = -1
	if 0 <= D {
		goto an
	}
	Y = 0
ao:
	q = Y
ap:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if a4&8 == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if Z != 0 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[140]))
	if a7 <= 0 {
		goto f
	}
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	Fn21528(m, l1, 8676041, c+-48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
f:
	if q != 0 {
		p = q
		goto ak
	}
	goto x
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	U = p
	goto am
an:
	if 4294967295 < uint64(D) {
		goto as
	}
	W = base.I32_wrap_i64(D)
	if uint32(W) < uint32(y) {
		goto at
	}
	X = y
au:
	Y = X
	goto ao
as:
	q = y
	goto ap
at:
	X = W
	goto au
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if a5 <= 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[140]))
	if 0 < a6 {
		goto ar
	}
	goto f
	goto f
}
func Fn22758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn24799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, bz, b, bA, av, bB, c, bC, aw, ax, bD, bE, ay, bF, U, az int32
	var I, aA, r, n, V, aB, J, W, bG, aC, aD, aE, aF, aG, aH, X int32
	var Y, Z, K, z, s, L, N, t, A, l, e, O, aa, o, B, aI int32
	var C, ab, bH, u, bI, ac, bJ, bK, ad, bL, v, bM, ae, bN, bO, aJ int32
	var aK, bP, bQ, bR, aL, aM, bS, aN, aO, af, bT, w, bU, bV, ag, bW int32
	var bX, bY, bZ, b0, b1, aP, aQ, P, ah, b2, ai, aR, b3, b4, b5, b6 int32
	var aS, aT, aU, aV, b7, aj, aW, b8, aX, aY, aZ, a0, b9, a1, ak, a2 int32
	var a3, a4, a5, a6, a7, a8, ca, cb, a9, D, Q, ba, E, bb, F, G int32
	var cc, al, bc, cd, bd, be, am, ce, x, cf, an, cg, ch, bf, bg, bh int32
	var bi, bj, ci, bk, cj, ck, bl, bm, bn, bo, bp, bq, R, S, ao, ap int32
	var aq, T, br, cl, ar, bs, y, p, H, cm, cn, bt, bu, co, cp, q int32
	var cq, as, cr, cs, ct, bv, f, g, h, i, d, j, cu, cv, cw, bw int32
	var bx, by, cx, cy, at, au int32
	_, _, _, _ = bP, ca, cj, cx
	k = 0
	bz = m.G0
	b = bz - 144
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < bA {
		at = k
		au = b
		goto f
	}
	av = Fn25472(m, 24)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if av == 0 {
		goto B
	}
	c = Fn27066(m, av, 16957, 0, l2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aw = b - -64
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	if aw == ax {
		goto C
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32
D:
	ay = 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < 0 {
		goto E
	}
	az = U >> 5
F:
	if az <= 0 {
		y = k
		p = ay
		H = k
		goto d
	}
	I = l0 + 6
	aA = U
	r = k
	n = ay
	V = k
	aB = k
	J = 0
	W = k
G:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA&2 != 0 {
		goto H
	}
	aC = bG
I:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1+aC))))
	if aD != 39 {
		X = r
		Y = n
		Z = 0
		goto l
	}
	if aB&255 != 0 {
		bf = r
		bg = n
		bh = V
		bi = J
		bj = W
		goto m
	}
	switch r - 1 {
	case 0:
		goto J
	case 1, 3:
		goto K
	case 2:
		goto e
	default:
	}
	X = r
	Y = n
	Z = 2
l:
	K = Z
	z = X
	s = Y
	L = V
	N = aD
	t = J
	A = W
g:
	switch K {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	a9 = 0
	D = s
	Q = base.B2i32(L&255 == a9)
	ba = t
	E = A
	bb = a9
N:
	F = 0
	G = ba + 1
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if al < F {
		goto O
	}
	bc = al >> 5
P:
	if bc <= G {
		y = F
		p = D
		H = E
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al&2 != 0 {
		goto Q
	}
	bd = cd
R:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1+bd))))
	if be == 39 {
		goto S
	}
	K = 0
	z = F
	s = D
	L = Q
	N = be
	t = G
	A = E
	goto g
f:
	m.G0 = au + 144
	return at
a:
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	at = k
	au = b
	goto f
C:
	bD = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bD)
	goto D
n:
	cx = Fn26714(m, bw)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	at = bx
	au = by
	goto f
b:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.T0[cv].(func(*base.Module, int32))(m, d)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bw = i
	bx = 0
	by = j
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	i = f
	d = g
	j = h
	goto b
o:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cs {
		i = b
		d = c
		j = b
		goto b
	}
	if uint32(l1) <= 2 {
		goto T
	}
	bv = 0
U:
	if bv != H {
		i = b
		d = c
		j = b
		goto b
	}
	bw = b
	bx = c
	by = b
	goto n
h:
	Fn27072(m, c, as, l2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto o
p:
	q = Fn25472(m, 16)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if q == 0 {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 23940748
	as = q
	goto h
W:
	if p != 2 {
		f = b
		g = c
		h = b
		goto c
	}
	goto p
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cm {
		i = b
		d = c
		j = b
		goto b
	}
	switch y - 1 {
	case 0:
		goto X
	case 1, 3:
		goto W
	case 2:
		goto e
	default:
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if bt < 0 {
		goto Y
	}
	bu = bt >> 5
Z:
	if bu <= 0 {
		goto o
	}
	co = Fn24793(m, b, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	as = co
	goto h
E:
	az = bF
	goto F
aa:
	y = R
	p = S
	H = T
	goto d
i:
	br = aq + 1
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ar < 0 {
		goto ab
	}
	bs = ar >> 5
ac:
	if br < bs {
		aA = ar
		r = R
		n = S
		V = ao
		aB = ap
		J = br
		W = T
		goto G
	}
	goto aa
q:
	R = bl
	S = bm
	ao = base.B2i32(bn&255 == 0)
	ap = bo
	aq = bp
	T = bq
	goto i
m:
	ci = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(ci)
	bk = 0
	cj = Fn26695(m, b, b+142, bk, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bl = bf
	bm = bg
	bn = bh
	bo = bk
	bp = bi
	bq = bj
	goto q
H:
	aC = I
	goto I
r:
	X = aG
	Y = aH
	Z = 1
	goto l
K:
	aF = 2
	if base.B2i32(n == aF) == 0 {
		f = b
		g = c
		h = b
		goto c
	}
	aG = r
	aH = aF
	goto r
J:
	aE = 1
	if uint32(n-aE) < 2 {
		aG = aE
		aH = n
		goto r
	}
	f = b
	g = c
	h = b
	goto c
M:
	am = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am < ce {
		an = am
		goto s
	}
	x = Fn25472(m, 16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if x == 0 {
		goto ad
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = 23940748
	an = x
s:
	Fn27072(m, c, an, l2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ch {
		i = b
		d = c
		j = b
		goto b
	}
	K = 2
	goto g
L:
	if L&255 == 0 {
		goto ae
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(N)
	a7 = 1
	a8 = 0
	ca = Fn26695(m, b, b+142, a8, a7)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	R = z
	S = s
	ao = a7
	ap = a8
	aq = t
	T = A
	goto i
ae:
	l = z
	e = s
	O = t<<1 + 2
	aa = N
	o = t
	B = A
af:
	aI = aa & 65535
	switch aI - 109 {
	case 0:
		C = 2
		goto t
	case 1, 2, 3, 4, 5:
		goto ag
	case 6:
		goto ah
	default:
	}
	if aI == 72 {
		goto ai
	}
ag:
	switch l - 1 {
	case 0:
		goto aj
	case 1, 3:
		goto ak
	case 2:
		goto e
	default:
	}
al:
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(aa)
	aJ = 1
	aK = 0
	bP = Fn26695(m, b, b+142, aK, aJ)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	D = e
	Q = aK
	ba = o
	E = B
	bb = aJ
	goto N
am:
	a6 = 1
	K = a0
	z = P
	s = a6
	L = 0
	N = ak
	t = o + a6
	A = ah
	goto g
u:
	a5 = 1
	l = a2
	e = a5
	O = O + 2
	aa = a3
	o = o + a5
	B = a4
	goto af
an:
	a0 = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai&2 != 0 {
		goto ao
	}
	a1 = b9
ap:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(a1+O))))
	if ak == 39 {
		goto am
	}
	a2 = a0
	a3 = ak
	a4 = ah
	goto u
v:
	aZ = 0
	R = l
	S = e + 1
	ao = aZ
	ap = aZ
	aq = o
	T = B
	goto i
j:
	aU = 1
	aV = C | B
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aj < 0 {
		goto aq
	}
	aW = aj >> 5
ar:
	if aW <= o+aU {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj&2 != 0 {
		goto at
	}
	aX = b8
au:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+O))))
	if aY != 39 {
		a2 = C
		a3 = aY
		a4 = aV
		goto u
	}
	f = b
	g = c
	h = b
	goto c
av:
	b3 = Fn24793(m, b, l2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn27072(m, c, b3, l2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b6 {
		i = b
		d = c
		j = b
		goto b
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aS&1 != 0 {
		goto aw
	}
	aT = aS & 30
ax:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aT)
	goto j
ai:
	switch l {
	case 0:
		goto ay
	case 1:
		goto v
	default:
	}
	if e != 2 {
		f = b
		g = c
		h = b
		goto c
	}
	af = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af < bT {
		ag = af
		goto w
	}
	w = Fn25472(m, 16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if w == 0 {
		goto az
	}
	bV = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = 23940748
	ag = w
w:
	Fn27072(m, c, ag, l2)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bX <= 0 {
		goto k
	}
	i = b
	d = c
	j = b
	goto b
aA:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aL < 0 {
		goto aB
	}
	aM = aL >> 5
aC:
	if 0 < aM {
		goto av
	}
	goto j
t:
	if C == l {
		goto v
	}
	switch l - 1 {
	case 0:
		goto aD
	case 1, 3:
		goto aE
	case 2:
		goto e
	default:
		goto aA
	}
ah:
	C = 4
	goto t
x:
	ab = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab < bH {
		ac = ab
		goto y
	}
	u = Fn25472(m, 16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if u == 0 {
		goto aF
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = 23940748
	ac = u
y:
	Fn27072(m, c, ac, l2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bK <= 0 {
		goto j
	}
	i = b
	d = c
	j = b
	goto b
aD:
	if 2 <= uint32(e-1) {
		f = b
		g = c
		h = b
		goto c
	}
	goto x
aE:
	if e == 2 {
		goto x
	}
	f = b
	g = c
	h = b
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	ac = ab
	goto y
z:
	ad = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad < bL {
		ae = ad
		goto A
	}
	v = Fn25472(m, 16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if v == 0 {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = 23940748
	ae = v
A:
	Fn27072(m, c, ae, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bO {
		i = b
		d = c
		j = b
		goto b
	}
	goto al
ak:
	if e != 2 {
		f = b
		g = c
		h = b
		goto c
	}
	goto z
aj:
	if uint32(e-1) < 2 {
		goto z
	}
	f = b
	g = c
	h = b
	goto c
aG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	ae = ad
	goto A
aB:
	aM = bR
	goto aC
k:
	P = 1
	ah = B | P
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ai < 0 {
		goto aH
	}
	aR = ai >> 5
aI:
	if o+P < aR {
		goto an
	}
	y = P
	p = 1
	H = ah
	goto d
aJ:
	bY = Fn24793(m, b, l2)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn27072(m, c, bY, l2)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b1 {
		i = b
		d = c
		j = b
		goto b
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aP&1 != 0 {
		goto aK
	}
	aQ = aP & 30
aL:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aQ)
	goto k
ay:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aN < 0 {
		goto aM
	}
	aO = aN >> 5
aN:
	if 0 < aO {
		goto aJ
	}
	goto k
aM:
	aO = bS
	goto aN
az:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	ag = af
	goto w
aK:
	aQ = 2
	goto aL
aH:
	aR = b2
	goto aI
aw:
	aT = 2
	goto ax
aq:
	aW = b7
	goto ar
as:
	y = C
	p = aU
	H = aV
	goto d
at:
	aX = I
	goto au
ao:
	a1 = I
	goto ap
O:
	bc = cc
	goto P
Q:
	bd = I
	goto R
S:
	if bb == 0 {
		bf = F
		bg = D
		bh = Q
		bi = G
		bj = E
		goto m
	}
	bl = F
	bm = D
	bn = Q
	bo = 1
	bp = G
	bq = E
	goto q
ad:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	an = am
	goto s
ab:
	bs = cl
	goto ac
X:
	if uint32(p-1) < 2 {
		goto p
	}
	f = b
	g = c
	h = b
	goto c
Y:
	bu = cn
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	as = q
	goto h
T:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[141]))))
	bv = ct
	goto U
}
func Fn25404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, a5, b, a6, a7, a8, a9, ba, bb, bc, E, ap, bd, F, be, o int32
	var bf, bg, p, aq, bh, q, bi, G, bj, H, I, J, ar, as, at, K int32
	var au, L, r, av, bk, s, bl, N, bm, O, P, Q, aw, ax, ay, R int32
	var az, S, t, aA, bn, u, bo, T, bp, U, V, W, aB, aC, aD, X int32
	var aE, Y, h, v, bq, br, bs, bt, bu, aF, w, bv, bw, bx, by, aG int32
	var x, bz, bA, bB, Z, aH, bC, aa, bD, y, bE, bF, bG, bH, bI, bJ int32
	var z, aI, bK, A, bL, aJ, bM, ab, ac, ad, aK, aL, aM, ae, aN, af int32
	var B, bN, bO, bP, bQ, aO, bR, bS, bT, bU, k, bV, bW, bX, bY, d int32
	var bZ, f, b0, b1, b2, c, b3, b4, b5, b6, aP, aQ, aR, aS, ag, b7 int32
	var aT, ah, aU, ai, b8, aj, aV, ak, b9, al, aW, am, ca, an, aX, cb int32
	var aY, g, cc, ao, cd, aZ, ce, cf, cg, a0, a1, C, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, a2, l, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, i, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, e, cL, cM int32
	var cN, cO, n int32
	var a3, a4, D, cP, cQ int64
	_, _, _, _ = bt, bQ, co, cq
	j = 0
	a5 = m.G0
	b = a5 - 240
	m.G0 = b
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < a6 {
		n = j
		goto e
	}
	switch l1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	n = j
e:
	m.G0 = b + 240
	return n
G:
	if e == 0 {
		n = j
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	m.T0[cN].(func(*base.Module, int32))(m, e)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	n = j
	goto e
b:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cL {
		goto G
	}
	n = e
	goto e
F:
	cJ = Fn25400(m, l0, 8830037, l2)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	e = cJ
	goto b
E:
	k = Fn25400(m, l0, 8870745, l2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bW = Fn25613(m, l0, 8514543, b+128, 32, b+40)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW <= 0 {
		e = k
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 < bY {
		e = k
		goto b
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if cP|(cQ^7237954635114312819) != 0 {
		e = k
		goto b
	}
	d = b + 40
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bZ {
		goto g
	}
	f = Fn25472(m, 28)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if f == 0 {
		goto H
	}
	b2 = m.G0
	c = b2 - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(f))) = 23951256
	b3 = Fn27064(m, f+4, 15819, 15836, 1, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = 23951288
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < b5 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch b6 {
	case 0:
		ah = 9357320
		goto i
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	E = b + 120
	ap = 8992982
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	bd = Fn28022(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bd
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 137
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(F)
	be = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if F < be {
		goto f
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(E)))
	o = b + 40
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(o))) = 23950596
	*(*int32)(unsafe.Add(a, uint32(o))) = 23944028
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	Fn25614(m, l0, b+16, o, b+188)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < bg {
		goto f
	}
	p = b + 112
	aq = 8488342
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	bh = Fn28022(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bh
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if q == bi {
		goto K
	}
L:
	r = b + 104
	av = 8718890
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	bk = Fn28022(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bk
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if s == bl {
		goto M
	}
N:
	t = b + 96
	aA = 8798543
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	bn = Fn28022(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bn
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if u != bo {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u == 0 {
		h = T
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	U = 0
	if u == U {
		Y = U
		goto m
	}
	V = T
	W = bp
	aB = u
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aC == aD {
		goto P
	}
	Y = aC - aD
m:
	if Y != 0 {
		goto f
	}
	h = T
d:
	v = b + 192
	bq = Fn28022(m, v)
	a = m.M
	br = 95
	*(*uint16)(unsafe.Add(a, uint32(bq+v))) = uint16(br)
	bs = Fn28022(m, v)
	a = m.M
	bt = Fn28016(m, bs+v, h)
	a = m.M
f:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch bu {
	case 0:
		aF = 9357320
		goto n
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a9 = Fn25400(m, l0, 8878571, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = a9
	goto b
B:
	a7 = Fn25400(m, l0, 8822245, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		e = a7
		goto b
	}
a:
	return 0
K:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		h = G
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	H = 0
	if q == H {
		L = H
		goto o
	}
	I = G
	J = bj
	ar = q
S:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if as == at {
		goto T
	}
	L = as - at
o:
	if L == 0 {
		h = G
		goto d
	}
	goto L
T:
	K = 1
	au = ar - K
	if au != 0 {
		I = I + K
		J = J + K
		ar = au
		goto S
	}
	L = H
	goto o
M:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		h = N
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	O = 0
	if s == O {
		S = O
		goto p
	}
	P = N
	Q = bm
	aw = s
U:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ax == ay {
		goto V
	}
	S = ax - ay
p:
	if S == 0 {
		h = N
		goto d
	}
	goto N
V:
	R = 1
	az = aw - R
	if az != 0 {
		P = P + R
		Q = Q + R
		aw = az
		goto U
	}
	S = O
	goto p
P:
	X = 1
	aE = aB - X
	if aE != 0 {
		V = V + X
		W = W + X
		aB = aE
		goto O
	}
	Y = U
	goto m
c:
	aO = Fn25400(m, l0, b+192, l2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bS == 0 {
		e = aO
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25474(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	e = aO
	goto b
q:
	Z = b + 32
	aH = 8424834
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH
	bC = Fn28022(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bC
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 49
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aa)
	bD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bD <= aa {
		goto W
	}
X:
	Fn25459(m, b+128, b+40)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bG != 0 {
		goto Y
	}
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < bJ {
		goto c
	}
	z = b + 24
	aI = 8801085
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	bK = Fn28022(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bK
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if A != bL {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A != 0 {
		goto aa
	}
ab:
	B = b + 192
	bN = Fn28022(m, B)
	a = m.M
	bO = 95
	*(*uint16)(unsafe.Add(a, uint32(bN+B))) = uint16(bO)
	bP = Fn28022(m, B)
	a = m.M
	bQ = Fn28016(m, bP+B, aJ)
	a = m.M
	goto c
j:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch by {
	case 0:
		aG = 9357320
		goto r
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bv != 106 {
		goto j
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bw != 97 {
		goto j
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if bx == 0 {
		goto q
	}
	goto j
n:
	w = aF
	goto s
Q:
	aF = l0 + 5
	goto n
R:
	w = l0 + 5
	goto s
t:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bz != 107 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bA != 111 {
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if bB != 0 {
		goto c
	}
	goto q
r:
	x = aG
	goto t
ac:
	aG = l0 + 5
	goto r
ad:
	x = l0 + 5
	goto t
W:
	a4 = *(*int64)(unsafe.Add(a, uint32(Z)))
	y = b + 232
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(y))) = 23950596
	*(*int32)(unsafe.Add(a, uint32(y))) = 23944028
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn25614(m, l0, b+8, y, b+188)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto X
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn25474(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto Z
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = 0
	if A == ab {
		af = ab
		goto u
	}
	ac = aJ
	ad = bM
	aK = A
ae:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aL == aM {
		goto af
	}
	af = aL - aM
u:
	if af != 0 {
		goto c
	}
	goto ab
af:
	ae = 1
	aN = aK - ae
	if aN != 0 {
		ac = ac + ae
		ad = ad + ae
		aK = aN
		goto ae
	}
	af = ab
	goto u
k:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 < cB {
		e = k
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, i, k, l2)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	m.T0[cH].(func(*base.Module, int32))(m, i)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e = cE
	goto b
g:
	i = 0
	goto k
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < b1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	i = 0
	goto k
h:
	m.G0 = c + 96
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if cx <= 0 {
		i = f
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m.T0[cz].(func(*base.Module, int32))(m, f)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto g
v:
	ai = Fn26851(m, 8581710, aU, c+84)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aV = 0
	if base.B2i32(aj <= aV)&base.B2i32(aj != -127) == aV {
		goto ag
	}
	ak = Fn26853(m, ai, 8524458, 0, c+84)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aW = 0
	if base.B2i32(al <= aW)&base.B2i32(al != -127) == aW {
		goto ah
	}
	am = Fn26853(m, ak, 8726626, 0, c+84)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aX = 0
	if base.B2i32(an <= aX)&base.B2i32(an != -127) == aX {
		goto ai
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cb
	aY = 0
aj:
	g = Fn26847(m, am, aY, c+84)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if g == 0 {
		l = ao
		goto w
	}
	if 0 < ao {
		l = ao
		goto w
	}
	cd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 24309316
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aZ
	if d != 0 {
		goto ak
	}
al:
	C = 0
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if ch <= 0 {
		goto am
	}
	Fn26696(m, c+20)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
an:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, f, c+20, d)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn26714(m, c+20)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if a2 <= 0 {
		aY = g
		goto aj
	}
	l = a2
w:
	if l <= 0 {
		goto l
	}
	if l == 8 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < cs {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
l:
	if g == 0 {
		goto y
	}
	Fn26834(m, g)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
y:
	if am == 0 {
		goto z
	}
	Fn26834(m, am)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
z:
	if ak == 0 {
		goto A
	}
	Fn26834(m, ak)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
A:
	if ai == 0 {
		goto h
	}
	Fn26834(m, ai)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto h
i:
	aU = ah
	goto v
I:
	ah = l0 + 19
	goto i
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ != 0 {
		ah = aQ
		goto i
	}
	aR = 9357320
	aS = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aS != 0 {
		goto ao
	}
	ag = aR
ap:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if b7 == 64 {
		goto aq
	}
	aT = ag
ar:
	aU = aT
	goto v
ao:
	ag = aS
	goto ap
aq:
	aT = aR
	goto ar
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	goto A
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	goto z
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	goto y
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ce {
		C = aZ
		goto x
	}
	if g != 0 {
		goto as
	}
	a1 = 1
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	goto al
as:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+88))
	a0 = Fn26887(m, cf+20, cg, c+92)
	a = m.M
	if a0 != 0 {
		C = a0
		goto x
	}
	a1 = 17
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = C
	ci = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Fn26706(m, c+20, 1, c+88, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	goto an
}
func Fn26084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bQ = Fn26082(m, l0, ak-2, b+12, b+8)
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
	u = Fn26085(m, a3, bZ, U, ao, c, l4)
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
	Fn26081(m, l0)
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
	bx = Fn26082(m, l0, ab, b+12, b+8)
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
	af = Fn26083(m, aG, bH, I, ae, c, l4)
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
	bs = Fn26082(m, l0, Z, b+12, b+8)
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
	bw = Fn26083(m, az, aA, q, C, c, l4)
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
	bv = Fn26085(m, az, aA, q, C, c&65513, l4)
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
	r = Fn26085(m, aG, bB, F, ad, c&65517, l4)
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
	bL = Fn26082(m, l0, aj-2, b+12, b+8)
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
	bP = Fn26085(m, aX, aY, t, O, c, l4)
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
	bO = Fn26083(m, aX, aY, t, O, c&65529, l4)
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
	an = Fn26083(m, a3, a4, R, am, c&65533, l4)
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
func Fn27224(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, ad, ae, i, q, af, r, s, t, ag, c, ah, b, u, j, ai int32
	var d, aj, ak, k, v, al, w, am, an, x, y, ao, ap, aq, ar, as int32
	var at, l, z, e, au, av, aw, ax, ay, f, n, az, aA, aB, A, B int32
	var aC, aD, aE, C, D, aF, aG, E, F, aH, aI, o, G, aJ, aK, aL int32
	var aM, aN, aO, aP, H, I, aQ, aR, aS, J, K, aT, aU, aV, aW, aX int32
	var L, N, aY, aZ, a0, O, P, a1, a2, a3, a4, p, a5, Q, a6, a7 int32
	var a8, R, S, a9, ba, bb, T, U, bc, bd, be, bf, V, bg, bh, W int32
	var X, bi, bj, bk, bl, g, bm, Y, bn, bo int32
	var Z, aa, ab, bp, ac, bq, br int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, am, ao, ar, au, ax, az, aC, aF, aH, aJ, aN, aQ, aT, aV, aY
	_, _, _, _, _ = a1, a3, a6, a9, bk
	h = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	if 0 <= h {
		goto f
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if af == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	if s < t {
		goto h
	}
	c = r + t
	ah = m.G0
	b = ah - 432
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if u&1 == 0 {
		goto i
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 8
	e = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(z)%32)) ^ base.I32_rotr(l, z)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	au = Fn27383(m, at, 9357194, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if e <= 7 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(e) < 16 {
		goto d
	}
	if n != 773247492 {
		goto d
	}
	az = Fn27383(m, f, 9356724, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	B = 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (A<<(uint(B)%32) | int32(uint32(A)>>(uint(B)%32))) & 65535
	aC = Fn27383(m, aB, 8963205, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	D = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (C<<(uint(D)%32) | int32(uint32(C)>>(uint(D)%32))) & 65535
	aF = Fn27383(m, aE, 8963205, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	F = u & 2
	if F != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(G)%32)) ^ base.I32_rotr(o, G)
	aJ = Fn27383(m, E, 8963205, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	Fn27249(m, aL, e-12, c, b+224, base.B2i32(F != 0))
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	bk = Fn27970(m, 10, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
n:
	m.G0 = b + 432
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = g
	if g < 8192 {
		goto e
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+400)))
	if bm == 3 {
		goto o
	}
	Y = g
p:
	bn = Fn27225(m, l0, Y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if 0 <= bn {
		goto e
	}
	return -1
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	i = ae - h
	q = 8
	*(*int32)(unsafe.Add(a, uint32(ad+h))) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(i, q)
	goto g
h:
	Fn27248(m, l0, r+s, 1)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto c
	}
a:
	return 0
i:
	j = b + 416
	ai = m.G0
	d = ai - 16
	m.G0 = d
	if j != 0 {
		goto q
	}
r:
	m.G0 = d + 16
	bp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	k = b + 360
	ac = *(*int64)(unsafe.Add(a, uint32(b+408)))
	if 18310926899920143615 <= uint64(ac-67908586878892801) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[32])) = 61
	w = 0
u:
	am = Fn27858(m, b+224, 128, 9053125, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = b + 224
	y = Fn28022(m, x)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(br)
	ao = Fn27381(m, y+x, 128-y, 8430134, b+208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 224
	ar = Fn27383(m, aq, 9356783, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto j
q:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	aj = Fn27780(m, 0, 1000, d+8)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aa = 1000000000
	ab = base.I64_div_u_s(Z, aa)
	*(*int64)(unsafe.Add(a, uint32(j))) = ab
	ak = base.I32_div_u_s(base.I32_wrap_i64(Z-ab*aa), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(ak)
	goto r
s:
	v = 0
	Fn27852(m, b+392, b+396, v, b+400)
	a = m.M
	bq = int64(*(*int32)(unsafe.Add(a, uint32(k)+36)))
	al = Fn27849(m, ac+bq, k)
	a = m.M
	if v <= al {
		w = k
		goto u
	}
	goto t
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	ax = Fn27383(m, aw, 9322970, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto n
d:
	if n != 806801924 {
		goto v
	}
	aV = Fn27383(m, f, 9356751, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	N = 8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = (L<<(uint(N)%32) | int32(uint32(L)>>(uint(N)%32))) & 65535
	aY = Fn27383(m, aX, 8963205, b+160)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	P = 8
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = (O<<(uint(P)%32) | int32(uint32(O)>>(uint(P)%32))) & 65535
	a1 = Fn27383(m, a0, 8963205, b+144)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
l:
	aH = Fn27383(m, E, 9074111, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto m
w:
	a3 = Fn27383(m, f, 9357138, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	p = 8
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = (Q<<(uint(p)%32) | int32(uint32(Q)>>(uint(p)%32))) & 65535
	a6 = Fn27383(m, a5, 8963205, b+96)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	S = 8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = (R<<(uint(S)%32) | int32(uint32(R)>>(uint(S)%32))) & 65535
	a9 = Fn27383(m, a8, 8963205, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb == 0 {
		goto b
	}
	T = c + 8
	U = p
x:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bd = Fn27383(m, bc, 9283531, b - -64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	V = bd + U - 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + V
	bg = Fn27383(m, bf, 9283531, b+48)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	W = bg + V - 2
	X = c + W
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bi != 0 {
		T = X
		U = W
		goto x
	}
	goto b
v:
	if n != 790024708 {
		goto w
	}
	aN = Fn27383(m, f, 9356739, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	I = 8
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = (H<<(uint(I)%32) | int32(uint32(H)>>(uint(I)%32))) & 65535
	aQ = Fn27383(m, aP, 8963205, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	K = 8
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = (J<<(uint(K)%32) | int32(uint32(J)>>(uint(K)%32))) & 65535
	aT = Fn27383(m, aS, 8963205, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
e:
	return 0
o:
	Y = g & 2147475456
	goto p
}
