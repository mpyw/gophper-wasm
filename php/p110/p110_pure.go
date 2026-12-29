//go:build !arm64 && !amd64

package p110

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p109"
	"unsafe"
)

func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, P, b, k, l, o, g, y, z, Q, i, R, A, S, B, j int32
	var T, C, U, p, V, W, X, D, E, c, d, e, q, F, Y, n int32
	var Z, aa, r, ab, ac, s, G, ad, ae, H, af, f, t, ag, ah, ai int32
	var aj, ak, I, al, am, u, an, ao, v, ap, aq, J, K, w, L, N int32
	var ar, x, as, at, au, av, aw, O int32
	var ax int64
	_ = W
	h = 0
	P = m.G0
	b = P - 256
	m.G0 = b
	k = h
	l = h
	o = h
	g = h
	y = -1
	z = h
d:
	if y != 1 {
		goto e
	}
	c = k
	d = l
	e = o
	q = z
f:
	if q == 0 {
		goto g
	}
	f = g
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11805(m, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11805(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if q != 0 {
		goto k
	}
	I = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if al != 0 {
		v = I
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if am != 4 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+192))
	v = ao
b:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11805(m, b+192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = v
m:
	m.G0 = b + 256
	return O
a:
	aq = int32(m.ExcTag)
	ax = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aq == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return 0
e:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = o
	i = Fn9490(m, l1&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	A = i + 16
	if l1 != 0 {
		goto q
	}
r:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+A))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l
	B = b + 224
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	j = Fn9490(m, l3&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	C = j + 16
	if l3 != 0 {
		goto s
	}
t:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+C))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto u
	}
v:
	W = 25638312
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	D = b + 16
	E = b + 12
	if E == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	c = X
	d = l0 + 28
	e = B
	q = 0
	goto f
p:
	O = 0
	goto m
q:
	base.MemoryCopy(m, A, l2, l1)
	goto r
s:
	base.MemoryCopy(m, C, l4, l3)
	goto t
u:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	if Y&4 != 0 {
		goto x
	}
	s = g
	G = F
y:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 0
	Fn10039(m, G, ad, ae, b+192, 2, b+208, H, H)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = s
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	n = Fn9474(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, n, aa, int32(156))
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ab&64 == 0 {
		goto z
	}
A:
	s = n
	G = n
	goto y
z:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	goto A
i:
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ag - 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11805(m, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11862(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	u = 0
	Fn697(m, u, u, 9224539, u)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = I
	goto b
n:
	J = int32(ax)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	w = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 12
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if N == 0 {
		goto c
	}
	if L == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if ar == L {
		goto B
	}
	x = 0
C:
	if x != 0 {
		goto D
	}
	Fn12165(m, w, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x = N
	goto C
D:
	as = *(*int32)(unsafe.Add(a, uint32(b)+252))
	at = *(*int32)(unsafe.Add(a, uint32(b)+248))
	au = *(*int32)(unsafe.Add(a, uint32(b)+244))
	av = *(*int32)(unsafe.Add(a, uint32(b)+240))
	k = au
	l = at
	o = as
	g = av
	y = x
	z = K
	goto d
}
func Fn736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, ab, b, x, ac, j, k, y, ad, z, ae, af, ag, n, ah, ai int32
	var A, aj, ak, B, C, D, E, F, G, H, al, am, an, I, ao, J int32
	var ap, K, aq, L, ar, o, as, at, au, N, av, O, P, Q, p, aw int32
	var ax, e, c, ay, az, R, d, aA, aB, S, T, aC, U, aD, aE, h int32
	var V, q, aF, r, W, aG, s, t, X, aH, aI, aJ, aK, Y, u, aL int32
	var v, i, aM, aN, Z, aO, aP, aQ, aR, aS, aa, aT, aU, aV, aW, aX int32
	var f, aY, aZ, a0, a1, a2, a3, a4, a5, g, a6, a7 int32
	var l, a8, a9, ba, bb, bc, bd, be, bf int64
	_, _, _ = aR, aY, a6
	w = 0
	ab = m.G0
	b = ab - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x&-2 != 2 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
g:
	if x == 2 {
		goto d
	}
	n = l0 + 80
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah == 4 {
		goto k
	}
	A = 3
	aj = Fn9553(m, n, b+8, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto d
	}
	B = n
	C = A
	D = 9
l:
	E = D
	F = B
	G = C
	H = 0
m:
	Fn9530(m, E, G, 0, H, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	am = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if am != 0 {
		goto n
	}
o:
	I = 0
	Fn11878(m, I, 8916504, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
i:
	Fn9529(m, 2, 3)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		B = w
		C = w
		D = 1
		goto l
	}
a:
	return
j:
	if y == 4 {
		goto p
	}
	z = 1
	ae = Fn9560(m, k, b|4, b, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto g
	}
	E = 9
	F = k
	G = z
	H = 28
	goto m
p:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	goto g
k:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	goto d
q:
	J = j - 16
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if ap == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if L&65280 != 0 {
		goto s
	}
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(at) <= 2 {
		goto u
	}
v:
	P = j - 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto w
	}
	e = Q
x:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	v = aL
z:
	if v <= 0 {
		goto A
	}
	aR = Fn11319(m, e, v)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a1&128 != 0 {
		goto C
	}
	a4 = Fn9465(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = a4
D:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	a6 = Fn11310(m, e, a0, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j-8))))
	if an != 0 {
		goto q
	}
	goto o
r:
	K = 0
	Fn11878(m, K, 8916344, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
s:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	goto t
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	N = (au - 1) & 255
	if uint32(N) <= 4 {
		goto F
	}
	O = 3
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	goto v
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))))
	O = av
	goto G
w:
	p = Fn9467(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn11260(m, p, 13, 369, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	e = p
	goto x
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	switch ay - 58 {
	case 0, 6:
		goto H
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = az + 1
	d = Fn9490(m, R&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 58
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	S = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aC + 1
	if U == S {
		h = d
		goto e
	}
	base.MemoryCopy(m, d+17, T+16, U)
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	q = h + 16
	if q == 0 {
		goto c
	}
	aF = Fn28022(m, q)
	a = m.M
	if V == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(V)+128))
	if r == 0 {
		goto c
	}
	W = aF & 1073741823
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = 2
I:
	t = r + s<<2
	X = t + 8
	aH = Fn28025(m, X, q, W)
	a = m.M
	if aH != 0 {
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W+X))))
	if aI != 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aJ
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = u
	goto z
H:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		h = c
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
	h = c
	goto e
c:
	u = 0
	goto J
h:
	aK = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Y = aK + s
	if Y < aG {
		s = Y
		goto I
	}
	goto c
A:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aM&64 != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = aN - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto f
	}
	Fn9443(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aP != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	Fn11805(m, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto L
B:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&128 != 0 {
		goto M
	}
	aW = Fn9465(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = aW
N:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	aY = Fn11293(m, e, aa, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto E
M:
	aU = Fn9441(m, 32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = aU
	goto N
C:
	a2 = Fn9441(m, 32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = a2
	goto D
}
func Fn1997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, e, ae, af, h, ag, ah, F, G, q, i, r, H, ai, b, aj int32
	var I, J, K, f, d, s, t, u, j, L, N, O, v, k, w, ak int32
	var P, al, Q, x, am, an, ao, ap, aq, y, ar, as, at, R, l, n int32
	var au, av, S, aw, ax, z, T, o, p, A, U, ay, B, C, az, g int32
	var D, V, W, X, Y, aA, aB, aC, Z, E, aa, aD, aE, ab, aF, c int32
	var ac int64
	ad = m.G0
	e = ad - 272
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae != 0 {
		goto f
	}
	F = l1 + 65572
	G = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	q = l1 + 32804
	if uint32(G) <= uint32(q) {
		goto g
	}
	ab = G - 4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3]))) = ab
	aF = *(*int32)(unsafe.Add(a, uint32(ab)))
	c = aF
a:
	m.G0 = e + 272
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = Fn2000(m, l0, l1+65576, af, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h == ah {
		goto h
	}
	c = h
	goto a
b:
	return 0
g:
	i = l1 + 16420
	r = l1 + 36
	H = l1 + 65576
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn2000(m, l0, H, ai, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if b < 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if I == b {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if an == b {
		goto l
	}
	l = -1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if n == F {
		c = l
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b < au {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	S = n + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3]))) = S
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = S
	T = aw
	o = ax
n:
	if T <= o {
		goto o
	}
	g = z
	D = o
p:
	if 4095 < D {
		c = l
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+D<<2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	W = g + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 4095 < X {
		goto d
	}
	Y = X << 2
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(r+Y))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(Y+i))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Z
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Z < E {
		goto d
	}
	if 4095 < E {
		goto d
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E << (uint(aa) % 32)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aD + aa
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b
	if uint32(W) <= uint32(q) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3]))) = g
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	c = aE
	goto a
j:
	c = b
	goto a
k:
	if b != 0 {
		goto q
	}
r:
	v = b << 2
	k = 16384 - v
	w = 0
	ak = base.B2i32(k == w)
	if ak == w {
		goto s
	}
t:
	if k == w {
		goto e
	}
	base.MemoryFill(m, v+r, int32(0), k)
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3]))) = q
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b << (uint(P) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 2
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = al + P
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	x = Fn2000(m, l0, H, Q, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = x
	c = x
	goto a
q:
	J = b & 3
	K = 0
	if 4 <= uint32(b) {
		goto u
	}
	t = K
v:
	u = t
	j = t<<2 + l1 + 16420
	L = J
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j-16384))) = 0
	N = 1
	O = L - N
	if O != 0 {
		u = u + N
		j = j + 4
		L = O
		goto w
	}
x:
	if 4095 < uint32(b) {
		goto e
	}
	goto r
u:
	f = K
	d = l1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = f
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d+36))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = f + 3
	*(*int64)(unsafe.Add(a, uint32(d+44))) = ac
	s = f + 4
	if s != b&2147483644 {
		f = s
		d = d + 16
		goto y
	}
	if J == 0 {
		goto x
	}
	t = s
	goto v
s:
	base.MemoryFill(m, v+i, int32(0), k)
	goto t
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao != 0 {
		goto c
	}
z:
	ap = Fn2058(m, e+271, 1, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 1 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+271)))
	ar = base.B2i32(y == 0)
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	if y == 0 {
		goto c
	}
	as = Fn2058(m, e, y, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+271)))
	if as != R {
		goto c
	}
	if R != 0 {
		goto z
	}
c:
	c = -2
	goto a
m:
	z = n
	T = I
	o = b
	goto n
o:
	p = z
	A = o
A:
	if p == F {
		c = l
		goto a
	}
	if 4095 < A {
		c = l
		goto a
	}
	U = A << 2
	ay = *(*int32)(unsafe.Add(a, uint32(i+U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	B = p + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(U+r)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if az <= C {
		p = B
		A = C
		goto A
	}
	g = B
	D = C
	goto p
}
func Fn2912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, T, b, U, t, V, u, W, j, v, w, x, y, X, Y, z int32
	var A, B, C, Z, D, aa, ab, n, o, ac, ad, c, ae, E, af, ag int32
	var ah, g, h, p, F, k, e, G, H, ai, I, aj, ak, q, J, K int32
	var L, N, al, O, am, an, r, d, ao, ap, aq, P, Q, R, ar, s int32
	var as, f, at, i, au, S, av int32
	l = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	Fn2376(m, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	t = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != t {
		goto h
	}
	j = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto i
	}
	if v == 4 {
		goto j
	}
	y = 1
	X = Fn9560(m, j, b+24, b+20, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto k
	}
	z = j
	A = y
	B = 9
	C = 28
l:
	Fn9530(m, B, A, 0, C, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
d:
	ac = Fn2855(m, b+28, n, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) <= 55295 {
		goto n
	}
	if uint32(c) <= 65535 {
		goto o
	}
	if 1114111 < uint32(c) {
		g = 3596
		goto b
	}
	if 919551 < uint32(c) {
		g = 13540
		goto b
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[8]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+ag<<1)+uint32(_consts[9]))))
	g = c&31 + ah<<2
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[9]))))
	if h&8 == 0 {
		goto p
	}
	p = 3
	F = int32(uint32(h)>>(uint(p)%32)) & 8190
	k = F + 24077218
	e = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[10]))))
	if h&p != 1 {
		goto g
	}
	if e&16 == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[11]))))
	H = 0
	if e&256 == H {
		goto q
	}
	I = k + G<<2
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	q = aj<<16 | ak
r:
	if e&1024 != 0 {
		goto s
	}
	J = q
t:
	d = J + c
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = ab
	o = aa
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	n = D
	o = -1
	goto d
h:
	u = 1
	Fn9529(m, u, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = l
	A = l
	B = t
	C = 0
	goto l
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	n = w
	o = x
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
f:
	d = r
	goto e
n:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[9]))))
	g = c&31 + ae<<2
	goto b
o:
	if uint32(c) < 56320 {
		goto v
	}
	E = 0
w:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+E)+uint32(_consts[9]))))
	g = c&31 + af<<2
	goto b
v:
	E = 640
	goto w
p:
	if h&3 != 1 {
		r = c
		goto f
	}
	d = c + base.I32_extend16_s(h)>>7
	goto e
g:
	if e&8 == 0 {
		goto x
	}
	K = p
y:
	L = -1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(L<<(uint(K)%32))^int64(L))&e)+uint32(_consts[11]))))
	if e&256 == 0 {
		goto z
	}
	O = k + N<<2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	r = am<<16 | an
	goto f
q:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(k+G<<1))))
	q = ai
	goto r
s:
	J = H - q
	goto t
x:
	if e&4 == 0 {
		r = c
		goto f
	}
	K = 2
	goto y
z:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(k+N<<1))))
	d = al
	goto e
u:
	if uint32(d) <= 127 {
		goto A
	}
	if uint32(d) <= 2047 {
		goto B
	}
	if uint32(d) <= 65535 {
		goto C
	}
	aq = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aq)
	P = b + 17
	Q = int32(uint32(d)>>18) | -16
	R = 3
D:
	ar = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(Q)
	s = R
E:
	as = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+15+s))) = uint8(as)
	f = s + 1
F:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(f+(b+15)))) = uint8(at)
	i = Fn9464(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	S = i + 16
	if f != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(f+S))) = uint8(av)
	goto c
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	f = 1
	goto F
B:
	ap = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ap)
	s = 1
	goto E
C:
	P = b + 16
	Q = int32(uint32(d)>>12) | -32
	R = 2
	goto D
G:
	base.MemoryCopy(m, S, b+15, f)
	goto H
}
func Fn3160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, u, af, i, v, ag, w, x, y, z, ah, ai, aj, ak, A int32
	var B, C, al, D, E, F, G, j, b, d, f, H, I, am, g, c int32
	var k, h, l, n, J, an, K, L, N, ao, ap, aq, O, ar, P, o int32
	var Q, R, p, S, T, U, V, W, as, at, au, q, X, Y, Z, aa int32
	var av, aw, ax, r, ab, ac, ad, ae, ay, az, aA, aB, s int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t != 0 {
		goto e
	}
f:
	D = e
	E = e
	F = e
	G = 0
g:
	j = G
	b = D
	d = E
	f = F
	H = t
c:
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = base.I32_extend8_s(R)
	S = R - 65
	if 190 <= uint32(S) {
		goto i
	}
	q = H&255*190 + S - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	if 23750 <= uint32(q) {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	if r == 2097151 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aB+b<<2))) = r
a:
	j = 0
	goto c
b:
	return s
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ak) {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(C) <= uint32(B) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = B
	E = al
	F = C
	G = 1
	goto g
e:
	u = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if af != u {
		goto l
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(i)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == i {
		s = u
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ag) < uint32(w+x) {
		goto o
	}
	z = w << 2
	if z != 0 {
		goto p
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai + aj
	goto f
o:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(y)
	return 15
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ah+x<<2, v, z)
	goto q
m:
	A = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	s = A
	goto b
n:
	return 15
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(I) {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = I
	c = am
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(k) <= uint32(c) {
		s = 15
		goto b
	}
	h = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = base.I32_extend8_s(l)
	if 0 <= n {
		goto t
	}
	if uint32((n+1)&255) <= 129 {
		goto u
	}
	if l2 == h {
		goto v
	}
	j = 1
	b = c
	d = h
	f = k
	H = n
	goto c
r:
	return 0
w:
	return 0
d:
	if uint32(o) < uint32(l2) {
		g = o
		c = Q
		goto s
	}
	goto w
t:
	J = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an+c<<2))) = l
	o = h
	Q = J
	goto d
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) < uint32(L+c) {
		goto y
	}
	N = L << 2
	if N != 0 {
		goto z
	}
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = ap + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = ar
	Q = O
	goto d
x:
	return 1
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ao+c<<2, K, N)
	goto A
v:
	P = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	return P
i:
	if 0 <= p {
		goto B
	}
C:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(U+b) {
		goto E
	}
	W = U << 2
	if W != 0 {
		goto F
	}
G:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at + au
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto C
D:
	return 1
E:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = V
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(V)
	return 15
F:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, as+b<<2, T, W)
	goto G
j:
	if 0 <= p {
		goto H
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(Y+b) {
		goto K
	}
	aa = Y << 2
	if aa != 0 {
		goto L
	}
M:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto I
J:
	return 1
K:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	return 15
L:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+b<<2, X, aa)
	goto M
k:
	if 0 <= p {
		goto N
	}
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(ac+b) {
		goto Q
	}
	ae = ac << 2
	if ae != 0 {
		goto R
	}
S:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az + aA
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto O
P:
	return 1
Q:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ad
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ad)
	return 15
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ay+b<<2, ab, ae)
	goto S
}
func Fn3520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, c, d, aC, j, v, w, k, aD, l, x, n, y, z, aE, aF int32
	var A, B, aG, C, o, aH, p, D, q, E, F, aI, G, H, aJ, e int32
	var aK, aL, I, J, K, L, N, aM, O, P, r, Q, h, aN, aO, R int32
	var S, T, U, V, aP, W, aQ, aR, aS, aT, aU, i, aV, aW, X, Y int32
	var Z, aa, ab, aX, ac, aY, aZ, a0, a1, ad, ae, s, a2, t, af, u int32
	var ag, ah, a3, a4, ai, aj, a5, f, a6, a7, ak, al, am, an, ao, a8 int32
	var ap, aq, g, a9, ba, ar, as, at, au, av, bb, aw, ax, ay, az, aA int32
	var bc, bd, be, b int32
	var bf, bg, bh, bi, bj int64
	aB = m.G0
	c = aB - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aC&1 != 0 {
		goto o
	}
	r = d - 179
	if 10 < uint32(r) {
		goto e
	}
	Q = int32(1) << (uint(r) % 32)
	if Q&161 != 0 {
		goto f
	}
	if Q&66 == 0 {
		goto p
	}
	Fn3472(m, l0, l1, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(aV+aW<<2-4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = Y - 179
	if int32(1)<<(uint(Z)%32)&165 != 0 {
		goto r
	}
	aa = 0
s:
	ab = 0
	if base.B2i32(aa == ab)&base.B2i32(Y != 101) == ab {
		goto t
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ac == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac - 1
v:
	goto q
a:
	m.G0 = c + 48
	return b
c:
	bd = Fn3522(m, l0, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	b = bd
	goto a
d:
	aA = 1
	Fn3472(m, l0, l1, aA)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	b = aA
	goto a
g:
	ay = d - 31
	if int32(1)<<(uint(ay)%32)&1553 != 0 {
		goto w
	}
	az = 0
x:
	if az != 0 {
		goto d
	}
	if d != 101 {
		goto c
	}
	goto d
h:
	b = 0
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(a9+ba<<2-4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = as - 179
	if int32(1)<<(uint(at)%32)&165 != 0 {
		goto y
	}
	au = 0
z:
	av = 0
	if base.B2i32(au == av)&base.B2i32(as != 101) == av {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aw == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw - 1
C:
	goto i
o:
	j = d - 178
	if 11 < uint32(j) {
		goto g
	}
	v = int32(1) << (uint(j) % 32)
	if v&322 == 0 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if o == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	p = aH + o<<2 - 4
	D = o
E:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(d == F)&base.B2i32(E == 2) != 0 {
		H = q
		goto F
	}
	aI = Fn3355(m, F, E, 64)
	a = m.M
	if aI != 0 {
		goto j
	}
	G = D - 1
	if G != 0 {
		p = p - 4
		D = G
		goto E
	}
j:
	H = 0
F:
	if H == 0 {
		goto G
	}
H:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(aK+aL<<2-4)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = J - 179
	if int32(1)<<(uint(K)%32)&165 != 0 {
		goto I
	}
	L = 0
J:
	N = 0
	if base.B2i32(L == N)&base.B2i32(J != 101) == N {
		goto K
	}
L:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O - 1
M:
	goto H
D:
	if v&2180 != 0 {
		goto d
	}
	if j != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if k == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	l = aD + k<<2 - 4
	x = k
N:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = y - 179
	if 7 < uint32(z) {
		goto l
	}
	if int32(1)<<(uint(z)%32)&161 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aE == 2 {
		B = n
		goto O
	}
l:
	aF = Fn3355(m, y, 2, 64)
	a = m.M
	if aF != 0 {
		goto k
	}
	A = x - 1
	if A != 0 {
		l = l - 4
		x = A
		goto N
	}
k:
	B = 0
O:
	if B != 0 {
		goto i
	}
	Fn3472(m, l0, l1, 25)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		b = 1
		goto a
	}
b:
	return 0
G:
	Fn3472(m, l0, l1, 25)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	b = 1
	goto a
P:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P - 1
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	b = 1
	goto a
I:
	L = base.B2i32(uint32(K) <= 7)
	goto J
K:
	aM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aM == 2 {
		goto P
	}
	goto L
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if s == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = a2 + s<<2 - 4
	af = s
R:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ah = ag - 179
	if 7 < uint32(ah) {
		goto n
	}
	if int32(1)<<(uint(ah)%32)&161 == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if a3 == 2 {
		aj = u
		goto S
	}
n:
	a4 = Fn3355(m, ag, 2, 64)
	a = m.M
	if a4 != 0 {
		goto m
	}
	ai = af - 1
	if ai != 0 {
		t = t - 4
		af = ai
		goto R
	}
m:
	aj = 0
S:
	if aj == 0 {
		goto T
	}
U:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(a6+a7<<2-4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	am = al - 179
	if int32(1)<<(uint(am)%32)&165 != 0 {
		goto V
	}
	an = 0
W:
	ao = 0
	if base.B2i32(an == ao)&base.B2i32(al != 101) == ao {
		goto X
	}
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ap == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap - 1
Z:
	goto U
e:
	ad = d - 35
	if 6 < uint32(ad) {
		goto c
	}
	if int32(1)<<(uint(ad)%32)&97 == 0 {
		goto c
	}
	goto f
p:
	if r != 10 {
		goto e
	}
aa:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(aN+aO<<2-4)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = S - 179
	if int32(1)<<(uint(T)%32)&165 != 0 {
		goto ab
	}
	U = 0
ac:
	V = 0
	if base.B2i32(U == V)&base.B2i32(S != 101) == V {
		goto ad
	}
ae:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W - 1
af:
	goto aa
ag:
	aQ = Fn3475(m, l0, l1, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	b = 1
	goto a
ab:
	U = base.B2i32(uint32(T) <= 7)
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aP == 2 {
		goto ag
	}
	goto ae
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+144)) = 3
	b = 1
	goto a
ai:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 189
	aY = Fn3475(m, l0, c, 2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	b = 0
	goto a
r:
	aa = base.B2i32(uint32(Z) <= 7)
	goto s
t:
	aX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aX == 2 {
		goto ai
	}
	goto u
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+144)) = 3
	b = 1
	goto a
T:
	Fn3472(m, l0, l1, 25)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	b = 1
	goto a
ak:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aq == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq - 1
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto h
V:
	an = base.B2i32(uint32(am) <= 7)
	goto W
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if a8 == 2 {
		goto ak
	}
	goto Y
am:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ax == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax - 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto h
y:
	au = base.B2i32(uint32(at) <= 7)
	goto z
A:
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb == 2 {
		goto am
	}
	goto B
w:
	az = base.B2i32(uint32(ay) <= 10)
	goto x
}
func Fn3619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ac, b, ad, w, ae, i, af, ag, x, y, ah, c, j, ai, aj int32
	var z, ak, al, A, B, C, D, E, F, G, am, k, an, ao, ap, H int32
	var l, f, aq, n, ar, as, I, at, J, au, av, aw, ax, g, K, L int32
	var ay, o, az, aA, aB, aC, aD, N, O, p, h, P, q, Q, d, aE int32
	var aF, aG, aH, r, aI, aJ, aK, aL, aM, aN, aO, aP, R, aQ, aR, aS int32
	var S, s, aT, T, t, U, aU, V, W, aV, aW, aX, aY, aZ, X, a0 int32
	var a1, a2, a3, a4, a5, e, u, Y, a6, a7, Z, a8, aa, ab int32
	var a9 int64
	_ = a6
	v = 0
	ac = m.G0
	b = ac - 560
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad != 2 {
		goto m
	}
	i = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto n
	}
	x = 1
	y = Fn9547(m, i, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto g
	}
	D = 9
	E = x
	F = i
	G = 4
o:
	Fn9530(m, D, E, 0, G, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = b + 560
	return
h:
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	if k == 22738196 {
		goto p
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+556)))
	if ap&1 == 0 {
		goto d
	}
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	if l == H {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if f == 0 {
		goto e
	}
	aq = Fn28022(m, l)
	a = m.M
	n = Fn649(m, 0, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if n == 0 {
		goto q
	}
	J = 0
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	av = Fn629(m, f, l, aq, J, J, n, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn650(m, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if av < 0 {
		goto e
	}
r:
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	K = 59
	L = Fn28014(m, g, K)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ay == K {
		goto s
	}
	o = 0
t:
	if o == 0 {
		goto u
	}
	aB = Fn9500(m, g, o-g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	p = 1
	h = aB
i:
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if P == 0 {
		goto f
	}
	q = b + 16
	Q = -1
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	if d == 0 {
		r = Q
		goto j
	}
	switch int32(1) {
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
	default:
		r = Q
	}
j:
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	aI = Fn11852(m, b+528, 0, 8560091, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+528))
	aL = Fn9100(m, aK, aI, 0, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == -1 {
		goto f
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(aN)
f:
	aO = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(aO)
	if p == 0 {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
	R = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if aQ == R {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 0
	a9 = *(*int64)(unsafe.Add(a, _consts[20]))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = Fn9490(m, S+17)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = base.I64_rotl(a9, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = s
	T = 16
	t = s + T
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = S + t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + T
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aU = *(*int32)(unsafe.Add(a, uint32(b)+556))
	V = aU & 8
	if U != 0 {
		goto k
	}
	e = s
	u = t
	Y = R
B:
	a6 = 25540280
	a7 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = a7 + Y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u - e - 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 22
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a8&64 != 0 {
		goto C
	}
	aa = 262
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	if V == 0 {
		goto b
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = ab
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ab)
	goto b
l:
	D = C
	E = A
	F = B
	G = 0
	goto o
m:
	w = 2
	Fn9529(m, w, w)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		A = v
		B = v
		C = 1
		goto l
	}
a:
	return
g:
	j = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai == 4 {
		goto E
	}
	z = 2
	ak = Fn9553(m, j, b+556, z)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
	A = z
	B = j
	C = 9
	goto l
n:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	c = ag
	goto g
E:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = aj
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&64 == 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
e:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aD == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	if N != 0 {
		goto F
	}
	O = 8709551
G:
	p = H
	h = O
	goto i
q:
	Fn595(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = 0
	Fn8929(m, I, 2, 8998612, I)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto r
s:
	o = L
	goto t
u:
	az = Fn9499(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	p = 1
	h = az
	goto i
F:
	O = N
	goto G
c:
	r = 0
	goto j
z:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH | 8192
	goto c
y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG & -81
	goto c
x:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	goto c
w:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = d + 32
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aR&64 == 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
k:
	W = b + 16
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+8, W, 128, 25540288)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	m.T0[a0].(func(*base.Module, int32, int32, int32, int32))(m, W, aX, b+528, base.B2i32(aZ == X)&base.B2i32(V != X))
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 != 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+540))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	e = a5
	u = a3
	Y = a4
	goto B
C:
	aa = 6
	goto D
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, E, F, af, r, ag, ah, G, H, ai, e, s, I, J, K, aj int32
	var t, u, v, w, ak, al, p, f, am, i, j, an, ao, x, ap, g int32
	var k, aq, L, ar, as, at, au, av, b, N, aw, ax, ay, c, az, y int32
	var aA, z, A, B, O, P, Q, C, R, D, aB, aC, S, aD, aE, aF int32
	var T, aG, aH, aI, aJ, U, q, aK, aL, l, aM, V, W, X, h, n int32
	var aN, Y, aO, aP, aQ, aR, aS, d, Z, aT, aU, aa, aV, aW, aX, ab int32
	var aY, aZ, a0, ac, a1, a2, a3, ad, a4, a5, ae int32
	o = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto p
	}
	r = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 6 {
		goto q
	}
	G = 1
	H = Fn9547(m, r, G)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H != 0 {
		e = H
		goto e
	}
	t = 9
	u = r
	v = G
	w = 4
f:
	Fn9530(m, t, v, 0, w, u)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
b:
	f = Fn3621(m, p, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
s:
	return
t:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	p = al
	goto b
p:
	F = 1
	Fn9529(m, F, 2)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		t = F
		u = o
		v = o
		w = 0
		goto f
	}
a:
	return
e:
	if E == 1 {
		p = o
		goto b
	}
	s = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto t
	}
	if I == 1 {
		p = o
		goto b
	}
	J = 2
	K = Fn9547(m, s, J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if K != 0 {
		p = K
		goto b
	}
	t = 9
	u = s
	v = J
	w = 5
	goto f
q:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	e = ah
	goto e
r:
	i = e + 16
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 22405776 {
		goto g
	}
	if j != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[25]))
	b = an
c:
	N = b + 16
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, _consts[20]))
	ay = *(*int32)(unsafe.Add(a, _consts[26]))
	c = Fn3696(m, l2, N, aw, f, f, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != b {
		goto u
	}
v:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aB&64 != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	S = aC - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&64 != 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aF - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aH&64 == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aJ&64 != 0 {
		goto y
	}
	U = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	return
g:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = ao & 7
	if x != 0 {
		goto A
	}
	au = Fn3631(m, i, j, 0, 1, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = au
	goto c
A:
	if j == 0 {
		goto B
	}
	if uint32(x) < uint32(j) {
		goto C
	}
	g = j
D:
	if 2 <= uint32(g) {
		goto E
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[27])))
	b = at
	goto c
B:
	ap = *(*int32)(unsafe.Add(a, _consts[25]))
	b = ap
	goto c
C:
	g = x
	goto D
E:
	k = Fn9493(m, g, 1, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	L = k + 16
	if g != 0 {
		goto F
	}
G:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(g+L))) = uint8(ar)
	b = k
	goto c
F:
	base.MemoryCopy(m, L, i, g)
	goto G
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 22405776 {
		goto k
	}
	if 1 < uint32(q) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, _consts[25]))
	d = aK
d:
	Z = 16
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = Fn11787(m, c+Z, aT, d+Z, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aW&64 != 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = aX - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto l
	}
	Fn9443(m, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
l:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ&64 != 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	Fn9443(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
m:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a2&64 != 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	Fn9443(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a5&64 != 0 {
		goto H
	}
	ae = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != aA {
		goto j
	}
	z = 0
	if y == z {
		D = z
		goto o
	}
	A = N
	B = c + 16
	O = y
J:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if P == Q {
		goto K
	}
	D = P - Q
o:
	if D != 0 {
		goto j
	}
	goto v
K:
	C = 1
	R = O - C
	if R != 0 {
		A = A + C
		B = B + C
		O = R
		goto J
	}
	D = z
	goto o
w:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
	goto x
y:
	U = 6
	goto z
k:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = aL & 7
	if l != 0 {
		goto L
	}
	aR = Fn3631(m, i, q, 1, -1, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = aR
	goto d
L:
	if uint32(q) <= uint32(l) {
		goto M
	}
	V = l + i
	W = 0 - l
	X = q - l
	if uint32(W) < uint32(X) {
		goto N
	}
	h = X
O:
	if 2 <= uint32(h) {
		goto P
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[27])))
	d = aQ
	goto d
M:
	aM = *(*int32)(unsafe.Add(a, _consts[25]))
	d = aM
	goto d
N:
	h = W
	goto O
P:
	n = Fn9493(m, h, 1, 24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	Y = n + 16
	if h != 0 {
		goto Q
	}
R:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+h))) = uint8(aO)
	d = n
	goto d
Q:
	base.MemoryCopy(m, Y, V, h)
	goto R
H:
	ae = 6
	goto I
}
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, g, al, am, z, A, an, b, B, C, ao, ap, aq, D, ar, as int32
	var at, au, av, aw, E, ax, ay, az, aA, aB, F, aC, aD, aE, aF, c int32
	var s, aG, aH, k, aI, G, aJ, aK, aL, aM, t, i, H, e, I, aN int32
	var aO, o, J, aP, d, aQ, aR, aS, l, aT, j, u, K, aU, aV, L int32
	var N, v, aW, aX, aY, O, aZ, p, P, a0, a1, Q, R, a2, q, a3 int32
	var a4, S, T, U, a5, r, V, a6, W, a7, X, Y, Z, w, x, a8 int32
	var a9, ba, n, bb, bc, aa, y, ab, ac, ad, ae, af, bd, ag, ah, be int32
	var bf, bg, ai, f, bh, bi, aj, h int32
	_ = as
	ak = m.G0
	g = ak - 32
	m.G0 = g
	al = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(g) <= uint32(al) {
		goto q
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z == 10 {
		goto r
	}
	b = l1
	B = z
s:
	switch B & 255 {
	case 0:
		goto b
	default:
	case 6:
		goto t
	case 7:
		goto h
	case 8:
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae == 10 {
		goto v
	}
	ag = b
	ah = ae
w:
	switch ah&255 - 2 {
	case 0, 1, 16:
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
	case 8, 9, 13, 15:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 14:
		goto I
	case 17:
		goto J
	default:
		ai = 8710982
	}
K:
	f = ai
a:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	Fn8929(m, 0, 2, 8679540, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	if bi == 0 {
		goto b
	}
	h = 1
d:
	m.G0 = g + 32
	return h
q:
	Fn10096(m)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		h = 1
		goto d
	}
c:
	return 0
b:
	h = 0
	goto d
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj&64 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj & -97
	goto b
L:
	if c == 0 {
		goto b
	}
	goto i
f:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto M
	}
N:
	if e == c {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad&64 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad & -97
j:
	if c == 0 {
		goto b
	}
	goto i
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aI) < 2 {
		goto O
	}
	G = Fn11286(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aK&64 == 0 {
		goto P
	}
	t = G
Q:
	if t == 0 {
		goto L
	}
	i = t
R:
	if i == c {
		e = i
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if H&96 != 0 {
		e = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H | 32
	e = i
	goto f
l:
	if c != 0 {
		goto S
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aH != 7 {
		goto b
	}
	goto k
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	c = aE
	goto l
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	c = aB
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0
	Fn8929(m, 0, 8192, 8939834, g+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if az != 0 {
		goto U
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch aA - 7 {
	case 0:
		goto h
	case 1:
		goto T
	default:
		goto b
	}
t:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, _consts[26]))
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	D = Fn3936(m, C+16, ao, l2, l3, ap, aq, g+28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = 25540280
	at = *(*int32)(unsafe.Add(a, _consts[21]))
	au = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, _consts[21])) = at + au
	Fn11805(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	aw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aw&64 != 0 {
		goto V
	}
	E = 262
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	if ax == 0 {
		goto b
	}
	h = 1
	goto d
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	b = A + 8
	B = an
	goto s
V:
	E = 6
	goto W
U:
	h = 1
	goto d
S:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&32 != 0 {
		goto X
	}
	if s&64 == 0 {
		goto Y
	}
Z:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aG == 7 {
		goto k
	}
	e = c
	goto f
X:
	h = 1
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s | 32
	goto Z
O:
	i = k
	goto R
P:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aL - 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	t = aM
	goto Q
M:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = aO
	J = I
aa:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	switch aP {
	case 0:
		goto m
	default:
	case 12:
		goto ab
	}
	n = o
e:
	bb = Fn3663(m, l0, n, l2, l3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if bb == 0 {
		goto m
	}
	if e == c {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa & -97
n:
	y = 1
	if c == 0 {
		h = y
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab&64 != 0 {
		h = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab & -97
	h = y
	goto d
m:
	ac = J - 1
	if ac != 0 {
		o = o + (aN<<1&8 ^ 24)
		J = ac
		goto aa
	}
	goto N
ab:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ != 10 {
		n = d
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	if aS != 6 {
		n = d
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if aT&64 != 0 {
		goto ac
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+184))
	S = *(*int32)(unsafe.Add(a, uint32(a4+(d-l-32)>>2)))
	if S != 0 {
		x = S
		goto ad
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+108))
	if U != 0 {
		goto ae
	}
af:
	Z = 0
ag:
	w = Z
ah:
	if w == 0 {
		n = d
		goto e
	}
	x = w
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if a8&33554431 == 0 {
		n = d
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn10112(m, a9+24, x)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	n = d
	goto e
ac:
	j = l
ai:
	u = (d - j - 32) >> 4
	if u < 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if aU <= u {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)+184))
	L = *(*int32)(unsafe.Add(a, uint32(aV+u<<2)))
	if L == 0 {
		R = j
		goto p
	}
	q = L
g:
	w = q
	goto ah
p:
	a2 = Fn11601(m, R, d)
	a = m.M
	q = a2
	goto g
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+184))
	Q = *(*int32)(unsafe.Add(a, uint32(a1+(d-p-32)>>2)))
	if Q != 0 {
		q = Q
		goto g
	}
	R = p
	goto p
o:
	N = 0
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v < N {
		q = N
		goto g
	}
	if 1073741824 <= uint32(v) {
		goto ak
	}
	p = j
	P = v
al:
	if P&1073741824 != 0 {
		j = p
		goto ai
	}
	goto aj
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = Fn11333(m, 25638692, aW)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	O = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	p = O
	P = aZ
	goto al
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+104))
	r = a5
	V = U * 24
am:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if a6 != 0 {
		goto an
	}
ao:
	X = 24
	Y = V - X
	if Y != 0 {
		r = r + X
		V = Y
		goto am
	}
	goto af
an:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a7 == d-l {
		Z = W
		goto ag
	}
	goto ao
x:
	ai = 8705109
	goto K
E:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	f = 8493992
	goto a
I:
	f = 8896023
	goto a
H:
	f = 8891287
	goto a
B:
	f = 8414685
	goto a
G:
	f = 8839066
	goto a
F:
	f = 8839331
	goto a
D:
	f = 8869551
	goto a
A:
	f = 8758555
	goto a
z:
	f = 8494133
	goto a
y:
	f = 8459864
	goto a
C:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	f = bg + 16
	goto a
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	ag = af + 8
	ah = bd
	goto w
}
func Fn4588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, e, B, o, aq, ar, C, D, as, h, c, at, au, i, av, E int32
	var aw, p, q, F, G, H, j, I, k, J, ax, r, ay, az, aA, s int32
	var aB, aC, K, aD, aE, aF, L, N, aG, aH, aI, O, P, aJ, Q, R int32
	var aK, S, T, U, aL, V, W, aM, aN, X, b, Y, aO, aP, Z, aQ int32
	var aa, aR, ab, aS, ac, aT, aU, g, aV, ad, l, t, u, aW, aX, aY int32
	var ae, aZ, a0, v, a1, a2, d, a3, af, ag, a4, a5, ah, w, x, ai int32
	var y, aj, n, a6, ak, a7, al, a8, a9, ba, z, f, bb, bc, am, bd int32
	var an, be, bf, bg, bh, bi, A, bj, ao, bk int32
	_ = bh
	ap = m.G0
	e = ap - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 3 {
		goto o
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[30]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	r = c
q:
	if r == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9530(m, 3, 1, az+16, 0, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
s:
	ao = 0
	Fn8929(m, ao, 8, 8854391, ao)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	if l != 0 {
		goto t
	}
u:
	Fn9443(m, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 7 < uint32(w) {
		goto h
	}
	if int32(1)<<(uint(w)%32)&225 == 0 {
		goto h
	}
	if b == 0 {
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if a9 == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+724))
	z = ba
i:
	f = Fn4572(m, z)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	Fn8929(m, 0, 2, 8576053, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am&64 != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	an = bd - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto d
	}
	if am&128 != 0 {
		goto x
	}
	Fn9443(m, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
d:
	Fn27143(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	if b == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ah = a5
A:
	w = ah
	goto g
B:
	ag = 0
	Fn11878(m, ag, 8479709, ag)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
j:
	aO = Fn27191(m, b, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto s
	}
	Z = Fn27163(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if Z != 0 {
		goto C
	}
D:
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	g = Fn4589(m, aU, e+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	ad = Y + 16
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = 0
	u = Fn27167(m, b, ad, l, t, g, t, t)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aX&2 == 0 {
		d = u
		goto k
	}
	if b == 0 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ae = aY
F:
	if ae == 0 {
		d = u
		goto k
	}
	Fn27143(m, u)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn27129(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = 0
	a1 = Fn27167(m, b, ad, l, v, g, v, v)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = a1
k:
	if d == 0 {
		goto y
	}
	if d == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	af = a3
H:
	w = af
	goto g
I:
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	W = 0
	Fn8929(m, W, 8192, 8911708, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if V == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(V-16)))
	X = R
	b = aN
	Y = Q
	goto j
l:
	Fn9530(m, 9, T, 0, U, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
m:
	R = l0 - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aK == 7 {
		goto I
	}
	S = R
	T = 2
	U = 6
	goto l
n:
	N = l0 + 80
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aG != 7 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(aI-16)))
	if O != 0 {
		X = N
		b = O
		Y = L
		goto j
	}
	P = 0
	Fn11878(m, P, 8916859, P)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
K:
	Fn9529(m, 2, 3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
o:
	if B != 2 {
		goto K
	}
	o = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto L
	}
	C = 1
	D = Fn9547(m, o, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if D != 0 {
		Q = D
		goto m
	}
	S = o
	T = C
	U = 4
	goto l
L:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = ar
	goto m
a:
	return
e:
	s = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto M
	}
	K = Fn9547(m, s, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if K != 0 {
		L = K
		goto n
	}
	Fn9530(m, 9, 2, 0, 4, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
p:
	if c == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if i == c {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if av&1 != 0 {
		goto N
	}
	H = i
O:
	j = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(j == c)
	if j == c {
		k = I
		goto f
	}
	if j != 0 {
		H = j
		goto O
	}
	k = I
f:
	J = k
P:
	if J != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	r = ax
	goto q
N:
	E = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if E == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+288))
	p = aw
	q = E - 1
R:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = base.B2i32(F == c)
	if F == c {
		k = G
		goto f
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto R
	}
	k = G
	goto f
Q:
	J = 0
	goto P
r:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
M:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	L = aC
	goto n
J:
	Fn9530(m, 9, 3, 0, 6, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
C:
	aa = Z
S:
	Fn27143(m, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = Fn27163(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ab != 0 {
		aa = ab
		goto S
	}
	ac = 0
	Fn8929(m, ac, 8, 8438384, ac)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto D
E:
	ae = 1
	goto F
G:
	af = 7
	goto H
z:
	ah = 1
	goto A
t:
	x = g
	ai = l
T:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y-12)))
	if aj&64 != 0 {
		goto c
	}
	n = y - 16
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto c
	}
	if aj&128 != 0 {
		goto U
	}
	Fn9443(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	al = ai - 1
	if al != 0 {
		x = x + 4
		ai = al
		goto T
	}
	goto u
U:
	Fn28045(m, n)
	a = m.M
	goto c
h:
	if d != 0 {
		goto V
	}
	Fn27143(m, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	z = 9328803
	goto i
w:
	z = 9303208
	goto i
x:
	Fn28045(m, f)
	a = m.M
	goto d
V:
	bg = *(*int32)(unsafe.Add(a, _consts[33]))
	bh = Fn9574(m, l1, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(A-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(A-12))) = d
	*(*int32)(unsafe.Add(a, uint32(A-16))) = b
	goto b
}
func Fn4591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, e, z, o, aq, ar, A, B, as, h, c, at, au, i, av, C int32
	var aw, p, q, D, E, F, j, G, k, H, ax, r, ay, az, aA, s int32
	var aB, aC, I, aD, aE, aF, J, K, aG, aH, aI, L, N, aJ, O, P int32
	var aK, Q, R, S, aL, T, U, aM, aN, V, b, W, aO, aP, X, aQ int32
	var Y, aR, Z, aS, aa, aT, aU, g, aV, ab, l, ac, t, aW, aX, aY int32
	var ad, aZ, a0, ae, a1, a2, d, a3, af, ag, a4, a5, ah, u, v, ai int32
	var w, aj, n, a6, ak, a7, al, a8, a9, ba, x, f, bb, bc, am, bd int32
	var an, be, bf, bg, bh, bi, y, bj, ao, bk int32
	_ = bh
	ap = m.G0
	e = ap - 16
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 3 {
		goto o
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[30]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	r = c
q:
	if r == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9530(m, 3, 1, az+16, 0, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
s:
	ao = 0
	Fn8929(m, ao, 8, 8854391, ao)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	if l != 0 {
		goto t
	}
u:
	Fn9443(m, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 7 < uint32(u) {
		goto h
	}
	if int32(1)<<(uint(u)%32)&225 == 0 {
		goto h
	}
	if b == 0 {
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if a9 == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+724))
	x = ba
i:
	f = Fn4572(m, x)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	Fn8929(m, 0, 2, 8576053, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am&64 != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	an = bd - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto d
	}
	if am&128 != 0 {
		goto x
	}
	Fn9443(m, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
d:
	Fn27143(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	if b == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ah = a5
A:
	u = ah
	goto g
B:
	ag = 0
	Fn11878(m, ag, 8479709, ag)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
j:
	aO = Fn27191(m, b, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto s
	}
	X = Fn27163(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if X != 0 {
		goto C
	}
D:
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	g = Fn4589(m, aU, e+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	ab = W + 16
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = 0
	t = Fn27169(m, b, ab, l, g, ac, ac)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aX&2 == 0 {
		d = t
		goto k
	}
	if b == 0 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ad = aY
F:
	if ad == 0 {
		d = t
		goto k
	}
	Fn27143(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn27129(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ae = 0
	a1 = Fn27169(m, b, ab, l, g, ae, ae)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = a1
k:
	if d == 0 {
		goto y
	}
	if d == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	af = a3
H:
	u = af
	goto g
I:
	T = *(*int32)(unsafe.Add(a, _consts[32]))
	U = 0
	Fn8929(m, U, 8192, 8911708, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if T == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T-16)))
	V = P
	b = aN
	W = O
	goto j
l:
	Fn9530(m, 9, R, 0, S, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
m:
	P = l0 - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aK == 7 {
		goto I
	}
	Q = P
	R = 2
	S = 6
	goto l
n:
	K = l0 + 80
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aG != 7 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(aI-16)))
	if L != 0 {
		V = K
		b = L
		W = J
		goto j
	}
	N = 0
	Fn11878(m, N, 8916859, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
K:
	Fn9529(m, 2, 3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
o:
	if z != 2 {
		goto K
	}
	o = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto L
	}
	A = 1
	B = Fn9547(m, o, A)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if B != 0 {
		O = B
		goto m
	}
	Q = o
	R = A
	S = 4
	goto l
L:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	O = ar
	goto m
a:
	return
e:
	s = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto M
	}
	I = Fn9547(m, s, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if I != 0 {
		J = I
		goto n
	}
	Fn9530(m, 9, 2, 0, 4, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
p:
	if c == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if i == c {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if av&1 != 0 {
		goto N
	}
	F = i
O:
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == c)
	if j == c {
		k = G
		goto f
	}
	if j != 0 {
		F = j
		goto O
	}
	k = G
f:
	H = k
P:
	if H != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	r = ax
	goto q
N:
	C = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if C == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+288))
	p = aw
	q = C - 1
R:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(D == c)
	if D == c {
		k = E
		goto f
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto R
	}
	k = E
	goto f
Q:
	H = 0
	goto P
r:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
M:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	J = aC
	goto n
J:
	Fn9530(m, 9, 3, 0, 6, K)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
C:
	Y = X
S:
	Fn27143(m, Y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Z = Fn27163(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if Z != 0 {
		Y = Z
		goto S
	}
	aa = 0
	Fn8929(m, aa, 8, 8438384, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto D
E:
	ad = 1
	goto F
G:
	af = 7
	goto H
z:
	ah = 1
	goto A
t:
	v = g
	ai = l
T:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if aj&64 != 0 {
		goto c
	}
	n = w - 16
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto c
	}
	if aj&128 != 0 {
		goto U
	}
	Fn9443(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	al = ai - 1
	if al != 0 {
		v = v + 4
		ai = al
		goto T
	}
	goto u
U:
	Fn28045(m, n)
	a = m.M
	goto c
h:
	if d != 0 {
		goto V
	}
	Fn27143(m, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	x = 9328803
	goto i
w:
	x = 9303208
	goto i
x:
	Fn28045(m, f)
	a = m.M
	goto d
V:
	bg = *(*int32)(unsafe.Add(a, _consts[33]))
	bh = Fn9574(m, l1, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(y-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(y-12))) = d
	*(*int32)(unsafe.Add(a, uint32(y-16))) = b
	goto b
}
func Fn4660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, h, aq, G, ar, i, as, j, d, at, au, k, av, H, aw, r int32
	var s, I, J, K, l, L, n, N, ax, t, ay, az, aA, u, aB, aC int32
	var O, aD, aE, P, Q, aF, aG, aH, b, R, aI, v, aJ, aK, g, aL int32
	var aM, S, aN, T, aO, aP, U, aQ, aR, c, aS, V, e, w, aT, aU int32
	var W, x, y, X, o, aV, Y, aW, Z, aX, aY, aZ, aa, z, A, ab int32
	var p, a0, ac, a1, ad, a2, a3, a4, ae, a5, B, a6, a7, af, C, D int32
	var ag, q, a8, ah, a9, ai, ba, E, bb, aj, bc, f, ak, al, am, an int32
	var bd, be, bf, ao, bg, F int32
	ap = m.G0
	h = ap - 16
	m.G0 = h
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq != 3 {
		goto o
	}
	j = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	t = d
q:
	if t == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn9530(m, 3, 1, az+16, 0, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
o:
	G = 3
	Fn9529(m, G, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto b
	}
a:
	return
f:
	u = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto s
	}
	O = Fn9547(m, u, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if O != 0 {
		P = O
		goto j
	}
	Fn9530(m, 9, 2, 0, 4, u)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
p:
	if d == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if k == d {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if av&1 != 0 {
		goto t
	}
	K = k
u:
	l = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(l == d)
	if l == d {
		n = L
		goto g
	}
	if l != 0 {
		K = l
		goto u
	}
	n = L
g:
	N = n
v:
	if N != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	t = ax
	goto q
t:
	H = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if H == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = aw
	s = H - 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = base.B2i32(I == d)
	if I == d {
		n = J
		goto g
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto x
	}
	n = J
	goto g
w:
	N = 0
	goto v
r:
	Fn9530(m, 9, 1, 0, 18, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	Q = l0 + 80
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aF != 7 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(aH-16)))
	if b == 0 {
		goto z
	}
	v = 0
	if b == v {
		g = v
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aJ == 1 {
		g = v
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	g = aK
k:
	if g != 0 {
		goto l
	}
	aL = Fn27191(m, b, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto l
	}
	S = 0
	Fn8929(m, S, 8, 8854349, S)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	P = aC
	goto j
y:
	Fn9530(m, 9, 3, 0, 6, Q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
z:
	R = 0
	Fn11878(m, R, 8916859, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	T = Fn27163(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if T != 0 {
		goto A
	}
B:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = Fn4589(m, aR, h+12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	V = P + 16
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	w = 0
	aT = Fn27155(m, b, V, e, w, c, w, w)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto C
	}
	if g != 0 {
		goto D
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if a3&2 == 0 {
		goto m
	}
	if b == 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ae = a4
F:
	if ae == 0 {
		goto m
	}
	Fn27129(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
m:
	B = 0
	a6 = Fn27155(m, b, V, e, B, c, B, B)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto h
	}
	if e != 0 {
		goto G
	}
H:
	Fn9443(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	Fn27143(m, T)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = 0
	Fn8929(m, U, 8, 9107476, U)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto B
i:
	switch F + 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
h:
	E = Fn27193(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	switch E + 1 {
	case 0:
		goto K
	case 1:
		goto n
	default:
	}
	aj = 10000
	bc = m.G0
	f = bc - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ak = 1000000
	al = base.I32_div_u_s(aj, ak)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(al)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = (aj - al*ak) * 1000
	am = Fn27774(m, f)
	a = m.M
	if am != 0 {
		goto L
	}
M:
	m.G0 = f + 16
	goto h
C:
	if e != 0 {
		goto N
	}
O:
	Fn9443(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	aY = Fn27193(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	F = aY
	goto i
N:
	W = e
	x = c
P:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(y-12)))
	if X&64 != 0 {
		goto c
	}
	o = y - 16
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = aV - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	if X&128 != 0 {
		goto Q
	}
	Fn9443(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	Z = W - 1
	if Z != 0 {
		W = Z
		x = x + 4
		goto P
	}
	goto O
Q:
	Fn28045(m, o)
	a = m.M
	goto c
D:
	if e != 0 {
		goto R
	}
S:
	Fn9443(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	aa = e
	z = c
T:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if ab&64 != 0 {
		goto d
	}
	p = A - 16
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	if ab&128 != 0 {
		goto U
	}
	Fn9443(m, p)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	ad = aa - 1
	if ad != 0 {
		aa = ad
		z = z + 4
		goto T
	}
	goto S
U:
	Fn28045(m, p)
	a = m.M
	goto d
E:
	ae = 1
	goto F
G:
	af = e
	C = c
V:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D-12)))
	if ag&64 != 0 {
		goto e
	}
	q = D - 16
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto e
	}
	if ag&128 != 0 {
		goto W
	}
	Fn9443(m, q)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	ai = af - 1
	if ai != 0 {
		af = ai
		C = C + 4
		goto V
	}
	goto H
W:
	Fn28045(m, q)
	a = m.M
	goto e
n:
	be = Fn27191(m, b, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		F = E
		goto i
	}
	ao = 0
	Fn8929(m, ao, 8, 8854391, ao)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	F = E
	goto i
K:
	an = 0
	Fn8929(m, an, 8, 8610164, an)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto n
L:
	*(*int32)(unsafe.Add(a, _consts[34])) = am
	goto M
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn4662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, h, aq, E, ar, i, as, j, d, at, au, k, av, F, aw, r int32
	var s, G, H, I, l, J, n, K, ax, t, ay, az, aA, u, aB, aC int32
	var L, aD, aE, N, O, aF, aG, aH, b, P, aI, v, aJ, aK, g, aL int32
	var aM, Q, aN, R, aO, aP, S, aQ, aR, c, aS, T, e, U, aT, aU int32
	var V, w, x, W, o, aV, X, aW, Y, aX, aY, aZ, Z, y, z, aa int32
	var p, a0, ab, a1, ac, a2, a3, a4, ad, a5, ae, a6, a7, af, A, B int32
	var ag, q, a8, ah, a9, ai, ba, C, bb, aj, bc, f, ak, al, am, an int32
	var bd, be, bf, ao, bg, D int32
	ap = m.G0
	h = ap - 16
	m.G0 = h
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq != 3 {
		goto o
	}
	j = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	t = d
q:
	if t == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn9530(m, 3, 1, az+16, 0, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
o:
	E = 3
	Fn9529(m, E, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto b
	}
a:
	return
f:
	u = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto s
	}
	L = Fn9547(m, u, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if L != 0 {
		N = L
		goto j
	}
	Fn9530(m, 9, 2, 0, 4, u)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
p:
	if d == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if k == d {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if av&1 != 0 {
		goto t
	}
	I = k
u:
	l = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(l == d)
	if l == d {
		n = J
		goto g
	}
	if l != 0 {
		I = l
		goto u
	}
	n = J
g:
	K = n
v:
	if K != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, _consts[30]))
	t = ax
	goto q
t:
	F = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if F == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = aw
	s = F - 1
x:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(G == d)
	if G == d {
		n = H
		goto g
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto x
	}
	n = H
	goto g
w:
	K = 0
	goto v
r:
	Fn9530(m, 9, 1, 0, 18, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	O = l0 + 80
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aF != 7 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(aH-16)))
	if b == 0 {
		goto z
	}
	v = 0
	if b == v {
		g = v
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aJ == 1 {
		g = v
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	g = aK
k:
	if g != 0 {
		goto l
	}
	aL = Fn27191(m, b, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto l
	}
	Q = 0
	Fn8929(m, Q, 8, 8854349, Q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	N = aC
	goto j
y:
	Fn9530(m, 9, 3, 0, 6, O)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
z:
	P = 0
	Fn11878(m, P, 8916859, P)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	R = Fn27163(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if R != 0 {
		goto A
	}
B:
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	c = Fn4589(m, aR, h+12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	T = N + 16
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = 0
	aT = Fn27159(m, b, T, e, c, U, U)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto C
	}
	if g != 0 {
		goto D
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if a3&2 == 0 {
		goto m
	}
	if b == 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ad = a4
F:
	if ad == 0 {
		goto m
	}
	Fn27129(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
m:
	ae = 0
	a6 = Fn27159(m, b, T, e, c, ae, ae)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto h
	}
	if e != 0 {
		goto G
	}
H:
	Fn9443(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	Fn27143(m, R)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = 0
	Fn8929(m, S, 8, 9107476, S)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto B
i:
	switch D + 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
h:
	C = Fn27193(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	switch C + 1 {
	case 0:
		goto K
	case 1:
		goto n
	default:
	}
	aj = 10000
	bc = m.G0
	f = bc - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ak = 1000000
	al = base.I32_div_u_s(aj, ak)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(al)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = (aj - al*ak) * 1000
	am = Fn27774(m, f)
	a = m.M
	if am != 0 {
		goto L
	}
M:
	m.G0 = f + 16
	goto h
C:
	if e != 0 {
		goto N
	}
O:
	Fn9443(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	aY = Fn27193(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = aY
	goto i
N:
	V = e
	w = c
P:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(x-12)))
	if W&64 != 0 {
		goto c
	}
	o = x - 16
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	X = aV - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto c
	}
	if W&128 != 0 {
		goto Q
	}
	Fn9443(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	Y = V - 1
	if Y != 0 {
		V = Y
		w = w + 4
		goto P
	}
	goto O
Q:
	Fn28045(m, o)
	a = m.M
	goto c
D:
	if e != 0 {
		goto R
	}
S:
	Fn9443(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	Z = e
	y = c
T:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z-12)))
	if aa&64 != 0 {
		goto d
	}
	p = z - 16
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto d
	}
	if aa&128 != 0 {
		goto U
	}
	Fn9443(m, p)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	ac = Z - 1
	if ac != 0 {
		Z = ac
		y = y + 4
		goto T
	}
	goto S
U:
	Fn28045(m, p)
	a = m.M
	goto d
E:
	ad = 1
	goto F
G:
	af = e
	A = c
V:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B-12)))
	if ag&64 != 0 {
		goto e
	}
	q = B - 16
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto e
	}
	if ag&128 != 0 {
		goto W
	}
	Fn9443(m, q)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	ai = af - 1
	if ai != 0 {
		af = ai
		A = A + 4
		goto V
	}
	goto H
W:
	Fn28045(m, q)
	a = m.M
	goto e
n:
	be = Fn27191(m, b, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		D = C
		goto i
	}
	ao = 0
	Fn8929(m, ao, 8, 8854391, ao)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	D = C
	goto i
K:
	an = 0
	Fn8929(m, an, 8, 8610164, an)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto n
L:
	*(*int32)(unsafe.Add(a, _consts[34])) = am
	goto M
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn5349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var W, aQ, X, b, Y, s, f, aR, t, u, v, w, l, aS, Z, aa int32
	var x, aT, ab, aU, ac, n, y, d, aV, z, g, aW, aX, ad, ae, aY int32
	var c, A, B, aZ, a0, a1, a2, h, i, j, k, a3, a4, af, a5, a6 int32
	var ag, a7, C, ah, ai, D, E, aj, a8, ak, a9, al, F, am, G, ba int32
	var an, ao, ap, H, I, aq, bb, ar, bc, as, J, at, K, au, bd, o int32
	var av, L, N, aw, be, ax, bf, ay, O, az, P, bg, aA, Q, R, aB int32
	var bh, aC, bi, aD, S, aE, T, aF, bj, bk, bl, aG, bm, bn, bo, bp int32
	var bq, br, aH, bs, bt, p, aI, q, bu, bv, aJ, aK, U, aL, bw, bx int32
	var by, r, aM, bz, bA, bB, bC, bD, aN, bE, bF, e int32
	var bG, V, aO, aP float64
	W = 0
	aQ = m.G0
	X = 32
	b = aQ - X
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if uint32(s-65) < 26 {
		goto o
	}
	f = s
p:
	aR = base.B2i32(f == 98)
	if f == 98 {
		goto q
	}
	t = 3
r:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l2+aR))))
	if uint32(u-65) < 26 {
		goto s
	}
	v = u
t:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 98 {
		goto u
	}
	l = 2
v:
	if base.B2i32(uint32(l) <= uint32(w))&base.B2i32(uint32(w) <= uint32(t)) == 0 {
		goto w
	}
	if f != 98 {
		goto x
	}
	aa = 48
	x = l0 + aa
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 5 {
		goto y
	}
	ab = 1
	V = Fn9556(m, x, ab)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if base.F64_eq(V, V) != 0 {
		aO = V
		goto g
	}
	h = x
	i = ab
	j = 9
	k = 20
c:
	Fn9530(m, j, i, 0, k, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = b + 32
	return e
o:
	f = s | X
	goto p
q:
	t = 4
	goto r
s:
	v = u | 32
	goto t
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if a4 == 0 {
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a6 <= 0 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != 122 {
		goto B
	}
	if C != 3 {
		goto h
	}
	o = c + 16
	av = 9074689
	if o == av {
		goto C
	}
	L = o
	N = av
	aw = 3
D:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[35]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[35]))))
	if ax == ay {
		goto E
	}
	P = ax - ay
i:
	if P == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bg != 3 {
		goto h
	}
	aA = 9016064
	if o == aA {
		goto F
	}
	Q = o
	R = aA
	aB = 3
G:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[35]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[35]))))
	if aC == aD {
		goto H
	}
	T = aC - aD
j:
	if T == 0 {
		goto d
	}
h:
	aF = 0
	Fn8929(m, aF, 2, 9269423, aF)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	e = -1
	goto b
u:
	l = 3
	goto v
w:
	Fn9529(m, l, t)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		Z = 0
		h = Z
		i = W
		j = Y
		k = Z
		goto c
	}
a:
	return 0
k:
	y = 9
	d = l0 + ac
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aV != 7 {
		goto I
	}
	z = d + 32
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aW == 6 {
		goto J
	}
	ad = n + 1
	ae = Fn9547(m, z, ad)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ae != 0 {
		c = ae
		goto l
	}
	h = z
	i = ad
	j = y
	k = 4
	goto c
x:
	ac = 32
	aP = float64(0)
	n = 1
	goto k
g:
	ac = aa
	aP = aO
	n = 2
	goto k
y:
	bG = *(*float64)(unsafe.Add(a, uint32(x)))
	aO = bG
	goto g
I:
	h = d + 16
	i = n
	j = y
	k = 6
	goto c
l:
	A = n + 2
	if uint32(w) < uint32(A) {
		goto f
	}
	B = d + 48
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if aZ == 4 {
		goto K
	}
	a1 = Fn9553(m, B, b+12, A)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto f
	}
	h = B
	i = A
	j = y
	k = 0
	goto c
J:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	c = aX
	goto l
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	goto f
z:
	af = 0
	Fn8929(m, af, 2, 8409210, af)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = -1
	goto b
A:
	ag = 0
	Fn8929(m, ag, 2, 9213624, ag)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = -1
	goto b
d:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bl != 1 {
		goto L
	}
	aG = 0
M:
	bm = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+16, bk+l+aG, l2, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if f == 98 {
		goto N
	}
O:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn5481(m, b+16, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l5 != 0 {
		goto P
	}
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aH != 0 {
		goto R
	}
S:
	Fn5484(m, b+16, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bA != 1 {
		goto T
	}
U:
	if v == 122 {
		goto V
	}
	aN = 0
W:
	*(*int32)(unsafe.Add(a, uint32(l6))) = aN
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bF
	e = 0
	goto b
B:
	if C == 4 {
		goto X
	}
	an = C
Y:
	if an == 5 {
		goto Z
	}
aa:
	au = 0
	Fn8929(m, au, 2, 9269642, au)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = -1
	goto b
X:
	ah = c + 16
	ai = 9028707
	if ah == ai {
		goto ab
	}
	D = ah
	E = ai
	aj = 4
ac:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[35]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[35]))))
	if ak == al {
		goto ad
	}
	G = ak - al
m:
	if G == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = ba
	goto Y
ab:
	G = 0
	goto m
ae:
	G = 0
	goto m
ad:
	F = 1
	am = aj - F
	if am != 0 {
		D = D + F
		E = E + F
		aj = am
		goto ac
	}
	goto ae
Z:
	ao = c + 16
	ap = 9028598
	if ao == ap {
		goto af
	}
	H = ao
	I = ap
	aq = 5
ag:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[35]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[35]))))
	if ar == as {
		goto ah
	}
	K = ar - as
n:
	if K == 0 {
		goto d
	}
	goto aa
af:
	K = 0
	goto n
ai:
	K = 0
	goto n
ah:
	J = 1
	at = aq - J
	if at != 0 {
		H = H + J
		I = I + J
		aq = at
		goto ag
	}
	goto ai
C:
	P = 0
	goto i
aj:
	P = 0
	goto i
E:
	O = 1
	az = aw - O
	if az != 0 {
		L = L + O
		N = N + O
		aw = az
		goto D
	}
	goto aj
F:
	T = 0
	goto j
ak:
	T = 0
	goto j
H:
	S = 1
	aE = aB - S
	if aE != 0 {
		Q = Q + S
		R = R + S
		aB = aE
		goto G
	}
	goto ak
L:
	aG = 2
	goto M
N:
	Fn5480(m, b+16, aP)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto O
P:
	br = 65535
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(br)
	goto Q
R:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = bt
	aI = aH
	q = 65535
al:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if bu == 0 {
		r = q
		goto e
	}
	Fn5487(m, b+16, p, l1, l5)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if l5 == 0 {
		r = q
		goto e
	}
	aJ = 65535
	aK = q & aJ
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	if aK == aJ {
		r = U
		goto e
	}
	if U&65535 == aK {
		r = U
		goto e
	}
	aL = 0
	Fn8929(m, aL, 2, 8454772, aL)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	e = -1
	goto b
e:
	aM = aI - 1
	if aM != 0 {
		p = p + (bs<<1&8 ^ 24)
		aI = aM
		q = r
		goto al
	}
	goto S
T:
	Fn5446(m, b+16, 9024139, 5)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5481(m, b+16, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto U
V:
	aN = -559038242
	goto W
}
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, c, aq, ar, as, at, e, au, H, av, I, aw, ax, h, n int32
	var J, o, ay, p, az, aA, K, aB, L, N, O, P, aC, i, q, Q int32
	var r, aD, s, aE, aF, R, aG, t, S, T, U, V, u, aH, v, W int32
	var w, aI, x, aJ, aK, X, aL, Y, y, Z, aM, j, aN, aO, aP, aa int32
	var aQ, aR, aS, aT, z, aU, aV, aW, aX, ab, d, aY, A, ac, k, l int32
	var ad, aZ, a0, B, a1, a2, ae, a3, a4, a5, af, a6, ag, a7, f, a8 int32
	var a9, ah, ba, C, bb, bc, D, bd, E, be, bf, bg, g, ai, bh, aj int32
	var F, G, bi, bj, bk, ak, bl, al, am, bm, an, bn, ao, bo int32
	_, _, _, _, _, _ = aw, az, aE, aJ, be, bj
	ap = m.G0
	b = ap - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l1|l2 == 0 {
		goto b
	}
	c = Fn9464(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	at = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(at)
	e = Fn2302(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aw = Fn11745(m, b+8, 256, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = aH
	W = u
j:
	w = v + 65
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(w) < uint32(aI) {
		Y = v
		y = W
		Z = w
		goto k
	}
	x = w
l:
	aJ = Fn11745(m, b+8, x, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = aL
	y = X
	Z = x
k:
	base.MemoryCopy(m, Y+y+16, int32(25550844), int32(65))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	aM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	j = Fn9490(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[aO].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.T0[aR].(func(*base.Module, int32, int32, int32))(m, j, aa+16, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	z = Fn9490(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.T0[aV].(func(*base.Module, int32, int32))(m, z, j)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d = Fn9493(m, ab, 2, 24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab << 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	A = d + 16
	ac = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ac != 0 {
		goto m
	}
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(A+a3<<1))) = uint8(a4)
	Fn9443(m, z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af&64 != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto c
	}
	if af&128 != 0 {
		goto o
	}
	Fn9443(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a8&64 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto d
	}
	Fn9443(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto p
	}
	E = 1
q:
	be = Fn11745(m, l0, E, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = E
	ai = bg
r:
	bh = 58
	*(*uint8)(unsafe.Add(a, uint32(g+ai+15))) = uint8(bh)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = g
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = F + g
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bi) <= uint32(G) {
		goto s
	}
	al = g
	am = aj
t:
	if F != 0 {
		goto u
	}
v:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = G
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an&64 != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = bn - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto b
	}
	if an&128 != 0 {
		goto w
	}
	Fn9443(m, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
p:
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bc + 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bd) {
		g = D
		ai = C
		goto r
	}
	E = D
	goto q
x:
	Fn9443(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	I = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto b
	}
	if H&128 == 0 {
		goto x
	}
	Fn28045(m, c)
	a = m.M
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto y
	}
	p = h
z:
	az = Fn11745(m, b+8, p, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = p
	N = K
	O = aB
A:
	if h != 0 {
		goto B
	}
C:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = L
	goto g
y:
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = J + h
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(o) < uint32(ay) {
		L = o
		N = n
		O = J
		goto A
	}
	p = o
	goto z
B:
	P = 16
	base.MemoryCopy(m, N+O+P, l1+P, h)
	goto C
h:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto D
	}
	s = i
E:
	aE = Fn11745(m, b+8, s, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = s
	S = R
	T = aG
F:
	if i != 0 {
		goto G
	}
H:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = t
	v = t
	W = V
	goto j
D:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = Q + i
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) < uint32(aD) {
		t = r
		S = q
		T = Q
		goto F
	}
	s = r
	goto E
G:
	U = 16
	base.MemoryCopy(m, S+T+U, l2+U, i)
	goto H
i:
	x = 65
	goto l
m:
	k = A
	l = z
	ad = ac
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>4))+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(a0)
	B = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1&15)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(a2)
	ae = ad - B
	if ae != 0 {
		k = k + 2
		l = l + B
		ad = ae
		goto I
	}
	goto n
o:
	Fn28045(m, c)
	a = m.M
	goto c
s:
	bj = Fn11745(m, l0, G, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bl
	am = ak
	goto t
u:
	base.MemoryCopy(m, al+am+16, A, F)
	goto v
w:
	Fn28045(m, d)
	a = m.M
	goto b
}
func Fn6626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, b, au, av, aw, K, t, u, ax, L, N, v, ay, az, O, h int32
	var aA, P, Q, R, aB, w, x, y, aC, aD, S, T, aE, aF, aG, d int32
	var i, z, aH, aI, aJ, U, V, aK, j, A, c, aL, W, X, Y, p int32
	var aM, Z, g, aN, aO, aa, aP, ab, k, e, B, l, aQ, q, aR, ac int32
	var aS, aT, aU, aV, ad, C, aW, ae, aX, f, af, aY, aZ, a0, a1, a2 int32
	var a3, n, a4, a5, ag, a6, ah, a7, a8, a9, ba, bb, ai, aj, bc, bd int32
	var D, E, be, ak, F, al, r, s, bf, am, bg, bh, an, G, ao, H int32
	var I, J, bi, ap, bj, aq, bk, ar, bl, as, bm int32
	var o int64
	_, _ = aU, bc
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	av = Fn9565(m, au, 9291170, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if K != 0 {
		u = K
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if t != 0 {
		u = t
		goto f
	}
	L = 9
	N = 8629944
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if ay == 92 {
		goto l
	}
	aF = Fn11712(m, v, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
m:
	i = N
	z = L
n:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aH == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if aI != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = 44
	V = Fn28014(m, i, U)
	a = m.M
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aK == U {
		goto o
	}
	j = 0
p:
	if j != 0 {
		goto q
	}
	A = z
r:
	c = Fn11787(m, d+16, aJ, i, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	W = c + 16
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = Fn28008(m, W, 92, X)
	a = m.M
	if Y != 0 {
		goto s
	}
t:
	g = b + 40
	o = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(g))) = o
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&64 == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	aa = 0
	aP = m.G0
	ab = 16
	k = aP - ab
	m.G0 = k
	e = b + 40
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	l = Fn9269(m, B+ab, 8992232, 65665, k+12, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if l == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7097
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7098
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 7099
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(ac)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+64)))
	aT = aS | 16
	*(*uint16)(unsafe.Add(a, uint32(l)+64)) = uint16(aT)
	aU = Fn9243(m, l, ac, q, q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ad = aa
x:
	m.G0 = k + 16
	if ad != 0 {
		J = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C != 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae&64 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = c
	af = ae
B:
	if af&64 == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aZ = Fn11291(m, 25638268, f, b+80)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto E
	}
	n = 0
F:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a4&64 != 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto h
	}
	Fn9443(m, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
h:
	ah = 0
	if n == ah {
		J = ah
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn10128(m, n, b+24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = a7
	Fn11621(m, n)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn9443(m, n)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn11805(m, b+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[41]))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj == 0 {
		goto G
	}
	D = aj
H:
	E = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	be = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E+(be|D)<<2)))
	if ak == -1 {
		goto I
	}
	F = ak + E
	al = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if al == d {
		H = F
		goto i
	}
	r = F
	s = al
J:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bf != D {
		goto d
	}
	if s == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if am != bg {
		goto d
	}
	bh = Fn28009(m, s+16, d+16, am)
	a = m.M
	if bh == 0 {
		H = r
		goto i
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if an == -1 {
		goto K
	}
	G = an + E
	ao = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ao != d {
		r = G
		s = ao
		goto J
	}
	H = G
i:
	I = H
j:
	J = base.B2i32(I != 0)
g:
	Fn11770(m, b+40)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto e
	}
	if ap&128 != 0 {
		goto L
	}
	Fn9443(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
e:
	if J != 0 {
		goto c
	}
	if j != 0 {
		i = j + 1
		z = z + (A ^ -1)
		goto n
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar&64 != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	as = bl - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto b
	}
	if ar&128 != 0 {
		goto M
	}
	Fn9443(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
f:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	L = ax
	N = u + 16
	goto k
l:
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = az - 1
	h = Fn9490(m, O&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	P = h + 16
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = Q + 17
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	w = aB - 1
	if w != 0 {
		goto N
	}
O:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(P+w))) = uint8(aE)
	d = h
	goto m
N:
	x = R
	y = P
P:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aD)
	S = 1
	T = x + S
	if uint32(T) < uint32(R+w) {
		x = T
		y = y + S
		goto P
	}
	goto O
o:
	j = V
	goto p
q:
	A = j - i
	goto r
s:
	p = Y
Q:
	aM = 47
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aM)
	Z = Fn28008(m, p, 92, W+X-p)
	a = m.M
	if Z != 0 {
		p = Z
		goto Q
	}
	goto t
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
	goto v
w:
	ad = -1
	goto x
y:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = C
	af = aW
	goto B
z:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
	goto A
C:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aY + 1
	goto D
E:
	a1 = *(*int32)(unsafe.Add(a, _consts[42]))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b+40, 8)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = a2
	goto F
G:
	bc = Fn11774(m, d)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = bd
	goto H
I:
	I = 0
	goto j
K:
	I = 0
	goto j
L:
	Fn28045(m, c)
	a = m.M
	goto e
M:
	Fn28045(m, d)
	a = m.M
	goto b
}
func Fn6992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, e, P, Q, c, R, p, S, k, q, f, l, T, r, U, g int32
	var V, W, X, Y, h, Z, aa, ab, ac, b, ad, s, ae, af, t, n int32
	var ag, ah, u, ai, aj, ak, v, al, am, w, an, ao, ap, aq, ar, x int32
	var as, at, au, av, y, aw, z, A, ax, ay, o, az, aA, i, aB, aC int32
	var aD, aE, d, aF, aG, j, aH, B, aI, C, aJ, aK, aL, D, aM, aN int32
	var E, aO, aP, F, aQ, aR, G, H, aS, I, aT, aU, J, aV, K, aW int32
	var L, aX, aY, N, aZ int32
	O = m.G0
	e = O - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if R == -1 {
		goto j
	}
	k = c - 80
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q == 0 {
		goto k
	}
	f = c - 88
	l = c - 40
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T&1 != 0 {
		goto l
	}
	switch q - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	ab = Fn11655(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = ab
c:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if ad != 0 {
		goto b
	}
	s = c - 24
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	switch ae {
	case 0, 5:
		goto o
	case 1, 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	default:
	}
d:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aV&2 != 0 {
		goto s
	}
t:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aX&64 != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	N = aY - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	return
i:
	Fn9528(m)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
j:
	p = 0
	Fn11878(m, p, 8923822, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	r = c - 72
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+-64))))
	if U == 6 {
		goto u
	}
	X = Fn11655(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = X
	goto c
u:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		b = g
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	b = g
	goto c
m:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		b = h
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	b = h
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn9660(m, ax, ay, 8469378, 11, 1, e+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aA == 6 {
		goto v
	}
	aD = Fn11650(m, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c-32)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = Fn659(m, aF, b, b+16, aG, d, -1, e+28)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if j == 0 {
		goto w
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aN&1 != 0 {
		goto x
	}
	Fn11805(m, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aR&64 != 0 {
		goto y
	}
	G = 262
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H&64 != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto e
	}
	if H&128 != 0 {
		goto B
	}
	Fn9443(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aU != 0 {
		goto C
	}
	J = 2
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto d
q:
	Fn11805(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c-32)))
	au = *(*int32)(unsafe.Add(a, uint32(c-36)))
	Fn671(m, at, b, f, -1, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 2
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if uint32(z) < uint32(y) {
		goto E
	}
	A = 3
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	goto d
p:
	Fn11805(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	an = *(*int32)(unsafe.Add(a, uint32(c-32)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(c-36)))
	Fn651(m, an, b, e+8, f, base.B2i32(ao == 2), ap, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < ar {
		goto G
	}
	x = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto d
o:
	af = *(*int32)(unsafe.Add(a, uint32(c-32)))
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	n = Fn649(m, 0, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if n == 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = 0
	ai = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = Fn629(m, t, b+16, ah, u, u, n, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 <= aj {
		goto J
	}
	v = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	Fn650(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	v = 3
	goto K
G:
	x = 3
	goto H
E:
	A = y
	goto F
v:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aB&64 != 0 {
		d = i
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
	d = i
	goto g
w:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	C = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto f
	}
	if B&128 != 0 {
		goto L
	}
	Fn9443(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aK&64 != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	D = aL - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
L:
	Fn28045(m, d)
	a = m.M
	goto f
x:
	E = c - 72
	Fn11805(m, E)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aP&64 != 0 {
		goto M
	}
	F = 262
N:
	*(*int32)(unsafe.Add(a, uint32(c+-64))) = F
	goto A
M:
	F = 6
	goto N
y:
	G = 6
	goto z
B:
	Fn28045(m, d)
	a = m.M
	goto e
C:
	J = 3
	goto D
s:
	K = 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aW == K {
		goto O
	}
	L = K
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto t
O:
	L = 2
	goto P
}
func Fn7570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, F, G, av, H, I, J, K, L, N, O, P, aw, i, ax int32
	var Q, ay, R, S, b, az, aA, e, T, aB, aC, f, aD, c, aE, U int32
	var j, k, V, aF, W, aG, X, l, Y, n, aH, o, Z, p, q, aa int32
	var aI, ab, aJ, ac, r, ad, s, aK, aL, aM, ae, af, t, u, ag, aN int32
	var ah, aO, ai, v, aj, w, ak, x, y, al, aP, am, aQ, an, z, ao int32
	var A, aR, aS, ap, B, C, aq, aT, ar, aU, as, D, at, E, aV, aW int32
	var aX, aY, aZ, a0, au, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, g int64
	_, _, _ = bh, bj, bk
	h = m.G0
	d = h + -64
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(F) {
		goto l
	}
	if F == 0 {
		goto f
	}
	I = l0 + 48
	J = 7
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == J {
		goto m
	}
	if K == 1 {
		goto f
	}
	L = 9
	N = I
	O = J
	P = 1
n:
	Fn9530(m, L, P, 0, O, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
o:
	m.G0 = d - -64
	return
b:
	g = 0
	*(*int64)(unsafe.Add(a, _consts[43])) = g
	bp = 0
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(bp)
	*(*int64)(unsafe.Add(a, _consts[45])) = g
	*(*int64)(unsafe.Add(a, _consts[46])) = g
	*(*int64)(unsafe.Add(a, _consts[47])) = g
	*(*int64)(unsafe.Add(a, _consts[48])) = g
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	Fn11882(m, 8463655, h+-48)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
e:
	a2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a2 == 0 {
		goto p
	}
	Fn9095(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[50]))
	if a6 == 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, _consts[51]))
	bq = *(*int64)(unsafe.Add(a, _consts[52]))
	br = *(*int64)(unsafe.Add(a, _consts[53]))
	bb = *(*int32)(unsafe.Add(a, _consts[54]))
	bc = Fn11261(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 775
	*(*int32)(unsafe.Add(a, _consts[51])) = bc
	be = Fn11261(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 775
	*(*int32)(unsafe.Add(a, _consts[53])) = be
	Fn9094(m, 25635672)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 25635760
	bi = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = bb
	bj = 25635752
	bs = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, _consts[53])) = br
	bk = 25635672
	bt = *(*int64)(unsafe.Add(a, _consts[51]))
	bl = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[52])) = bq
	*(*int32)(unsafe.Add(a, _consts[51])) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bl
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bs
	bm = Fn11266(m, h+-16, h+-32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bm
	goto b
f:
	a1 = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(a1)
	goto e
m:
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	ax = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(ax)
	if i == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if Q == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = 0
	S = Q
	b = ay
r:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if az&4 != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = aA
	T = b + 24
t:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aB == 0 {
		goto d
	}
	if e == 0 {
		goto u
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto v
	}
	c = e + 16
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	switch aE - 77 {
	case 0, 32:
		goto w
	default:
		goto c
	case 3, 35:
		goto x
	case 8, 40:
		goto y
	}
l:
	G = 1
	Fn9529(m, 0, G)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		H = 0
		L = G
		N = H
		O = 0
		P = H
		goto n
	}
a:
	return
s:
	e = R
	T = b + 16
	goto t
d:
	au = S - 1
	if au != 0 {
		R = e
		S = au
		b = T
		goto r
	}
	goto e
u:
	Fn11882(m, 8463530, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
v:
	Fn11882(m, 8463571, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
z:
	aZ = Fn7571(m, b, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto b
	}
	goto d
A:
	aX = Fn7571(m, b, 2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == -1 {
		goto b
	}
	goto d
y:
	if f != 19 {
		goto c
	}
	ap = 8773123
	if c == ap {
		goto B
	}
	B = c
	C = ap
	aq = 19
C:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[35]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[35]))))
	if ar == as {
		goto D
	}
	E = ar - as
g:
	if E != 0 {
		goto c
	}
	aV = Fn7571(m, b, 4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != -1 {
		goto d
	}
	goto b
x:
	if f != 13 {
		goto c
	}
	ak = 8773256
	if c == ak {
		goto E
	}
	x = c
	y = ak
	al = 13
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[35]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[35]))))
	if am == an {
		goto G
	}
	A = am - an
h:
	if A != 0 {
		goto c
	}
	aR = Fn7571(m, b, 3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != -1 {
		goto d
	}
	goto b
w:
	if f == 16 {
		goto H
	}
	o = f
I:
	if o == 14 {
		goto J
	}
	ae = o
K:
	if ae != 24 {
		goto c
	}
	af = 8501863
	if c == af {
		goto L
	}
	t = c
	u = af
	ag = 24
M:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[35]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[35]))))
	if ah == ai {
		goto N
	}
	w = ah - ai
i:
	if w == 0 {
		goto A
	}
	goto c
H:
	U = 8554311
	if c == U {
		goto O
	}
	j = c
	k = U
	V = 16
P:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[35]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[35]))))
	if W == X {
		goto Q
	}
	n = W - X
j:
	if n == 0 {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = aH
	goto I
O:
	n = 0
	goto j
R:
	n = 0
	goto j
Q:
	l = 1
	Y = V - l
	if Y != 0 {
		j = j + l
		k = k + l
		V = Y
		goto P
	}
	goto R
J:
	Z = 8521416
	if c == Z {
		goto S
	}
	p = c
	q = Z
	aa = 14
T:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[35]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35]))))
	if ab == ac {
		goto U
	}
	s = ab - ac
k:
	if s == 0 {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = aM
	goto K
S:
	s = 0
	goto k
W:
	s = 0
	goto k
U:
	r = 1
	ad = aa - r
	if ad != 0 {
		p = p + r
		q = q + r
		aa = ad
		goto T
	}
	goto W
V:
	aK = Fn7571(m, b, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != -1 {
		goto d
	}
	goto b
L:
	w = 0
	goto i
X:
	w = 0
	goto i
N:
	v = 1
	aj = ag - v
	if aj != 0 {
		t = t + v
		u = u + v
		ag = aj
		goto M
	}
	goto X
E:
	A = 0
	goto h
Y:
	A = 0
	goto h
G:
	z = 1
	ao = al - z
	if ao != 0 {
		x = x + z
		y = y + z
		al = ao
		goto F
	}
	goto Y
B:
	E = 0
	goto g
Z:
	E = 0
	goto g
D:
	D = 1
	at = aq - D
	if at != 0 {
		B = B + D
		C = C + D
		aq = at
		goto C
	}
	goto Z
p:
	a3 = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn11878(m, a3, 8811014, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
q:
	a7 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn11878(m, a8, 8901175, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7678(m *base.Module, l0 float64, l1 int32, l2 int32) float64 {
	e := m.M
	var k, f, n, h, o, i, T, U, p, V int32
	var l, q int64
	var W, X, b, r, s, t, u, v, j, w, a, d, x, y, z, A float64
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, c float64
	var R, S, g float64
	_ = T
	k = m.G0
	f = k + -64
	m.G0 = f
	l = base.I64_reinterpret_f64(l0) & 9223372036854775807
	q = 9218868437227405312
	if base.B2i32(l == 0)|base.B2i32(l == q)|base.B2i32(uint64(q) < uint64(l)) != 0 {
		g = l0
		goto b
	}
	if base.B2i32(l1 == 0)&base.F64_eq(l0, base.F64_trunc(l0)) != 0 {
		g = l0
		goto b
	}
	n = -2147483647
	if l1 <= n {
		goto d
	}
	h = l1
e:
	o = h >> 31
	i = h ^ o - o
	if 23 <= uint32(i) {
		goto f
	}
	X = *(*float64)(unsafe.Add(e, uint32(i<<3)+uint32(_consts[57])))
	b = X
g:
	if base.F64_ge(l0, float64(0)) != 0 {
		goto h
	}
	if 0 < l1 {
		goto i
	}
	t = base.F64_div(l0, b)
j:
	u = base.F64_ceil(t)
	v = u
	j = base.F64_add(u, float64(-1))
k:
	if 0 < l1 {
		goto l
	}
	w = base.F64_mul(b, j)
m:
	if base.F64_eq(w, l0) != 0 {
		goto n
	}
	a = v
o:
	if base.F64_ge(base.F64_abs(a), float64(1e+16)) != 0 {
		g = l0
		goto b
	}
	d = base.F64_abs(l0)
	switch l2 - 2 {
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
		c = a
		goto a
	case 6:
		goto u
	default:
	}
	x = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto v
	}
	y = base.F64_mul(b, x)
w:
	if base.F64_ge(d, base.F64_abs(y)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
a:
	if uint32(i) <= 22 {
		goto x
	}
	*(*float64)(unsafe.Add(e, uint32(f))) = c
	*(*int32)(unsafe.Add(e, uint32(f)+8)) = 0 - h
	T = Fn9116(m, k+-48, 39, 8951085, f)
	e = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	p = 0
	*(*uint8)(unsafe.Add(e, uint32(f)+55)) = uint8(p)
	R = Fn11789(m, k+-48, p)
	e = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if uint64(base.I64_reinterpret_f64(R)<<1) < 18437736874454810624 {
		goto y
	}
	S = l0
z:
	g = S
b:
	m.G0 = f - -64
	return g
d:
	h = n
	goto e
f:
	W = Fn27915(m, float64(10), base.F64_convert_i32_u(i))
	e = m.M
	b = W
	goto g
h:
	if 0 < l1 {
		goto A
	}
	r = base.F64_div(l0, b)
B:
	s = base.F64_floor(r)
	v = s
	j = base.F64_add(s, float64(1))
	goto k
A:
	r = base.F64_mul(l0, b)
	goto B
i:
	t = base.F64_mul(l0, b)
	goto j
l:
	w = base.F64_div(j, b)
	goto m
n:
	a = j
	goto o
r:
	N = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto C
	}
	O = base.F64_mul(b, N)
D:
	P = base.F64_abs(O)
	if base.F64_lt(P, d) != 0 {
		goto E
	}
	if base.F64_ne(d, P) != 0 {
		c = a
		goto a
	}
	Q = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_ne(base.F64_sub(a, base.F64_add(Q, Q)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
q:
	I = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto F
	}
	J = base.F64_mul(b, I)
G:
	K = base.F64_abs(J)
	if base.F64_lt(K, d) != 0 {
		goto H
	}
	if base.F64_ne(d, K) != 0 {
		c = a
		goto a
	}
	L = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_eq(base.F64_sub(a, base.F64_add(L, L)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
u:
	if 0 < l1 {
		goto I
	}
	H = base.F64_mul(b, a)
J:
	if base.F64_gt(d, base.F64_abs(H)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
t:
	if 0 < l1 {
		goto K
	}
	E = base.F64_mul(b, a)
L:
	if base.F64_gt(d, base.F64_abs(E)) != 0 {
		goto M
	}
	F = a
N:
	if base.F64_lt(l0, float64(0)) != 0 {
		goto O
	}
	G = a
P:
	c = G
	goto a
s:
	if 0 < l1 {
		goto Q
	}
	B = base.F64_mul(b, a)
R:
	if base.F64_gt(d, base.F64_abs(B)) != 0 {
		goto S
	}
	C = a
T:
	if base.F64_gt(l0, float64(0)) != 0 {
		goto U
	}
	D = a
V:
	c = D
	goto a
p:
	z = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto W
	}
	A = base.F64_mul(b, z)
X:
	if base.F64_gt(d, base.F64_abs(A)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
v:
	y = base.F64_div(x, b)
	goto w
W:
	A = base.F64_div(z, b)
	goto X
Q:
	B = base.F64_div(a, b)
	goto R
S:
	C = base.F64_add(a, float64(1))
	goto T
U:
	D = C
	goto V
K:
	E = base.F64_div(a, b)
	goto L
M:
	F = base.F64_add(a, float64(-1))
	goto N
O:
	G = F
	goto P
I:
	H = base.F64_div(a, b)
	goto J
F:
	J = base.F64_div(I, b)
	goto G
H:
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
C:
	O = base.F64_div(N, b)
	goto D
E:
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
x:
	if !(0 < l1) {
		g = base.F64_mul(b, c)
		goto b
	}
	g = base.F64_div(c, b)
	goto b
c:
	return float64(0)
y:
	S = R
	goto z
}
func Fn8015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, K, ay, L, az, w, aA, aB, N, O, aC, P, Q, R, S, aD int32
	var x, y, r, T, b, aE, d, j, s, e, z, U, t, aF, u, c int32
	var V, k, i, aG, W, X, aH, Y, Z, aI, aa, ab, aJ, ac, ad, aK int32
	var ae, af, A, aL, ag, ah, B, C, f, ai, aM, l, D, E, aj, aN int32
	var g, h, ak, F, G, aO, al, am, aP, an, aQ, ao, ap, aR, aS, aT int32
	var aq, ar, aU, as, at, H, v, au, aV, n, aW, aX, o, aY, aZ, p int32
	var a0, a1, q, a2, av, a3, a4, I, a5, aw int32
	var ax float64
	J = 0
	K = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay != K {
		goto g
	}
	w = l0 + 48
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA == 6 {
		goto h
	}
	N = 1
	O = Fn9547(m, w, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if O != 0 {
		x = O
		goto b
	}
	P = 9
	Q = N
	R = w
	S = 4
i:
	Fn9530(m, P, Q, 0, S, R)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return
b:
	y = x + 16
	r = *(*int32)(unsafe.Add(a, uint32(x)+12))
	T = int32(uint32(r) >> 1)
	b = Fn9493(m, T, 3, 64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T*3 + 46
	d = y + r
	j = b + 16
	if 4 <= uint32(r) {
		goto j
	}
	if r == 0 {
		n = j
		goto c
	}
	D = j
	E = y
k:
	aj = d - E
	aN = aj&63 + 32
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aN)
	g = D + 1
	h = E
	ak = 0
	F = aj
l:
	G = 96
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	al = int32(uint32(aO) >> 2)
	if al != 0 {
		goto m
	}
	am = G
n:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(am)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	an = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ao = aP<<(uint(an)%32)&48 | int32(uint32(aQ)>>(uint(an)%32))
	if ao != 0 {
		goto o
	}
	ap = 96
p:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ap)
	if F <= 1 {
		goto q
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	aq = aS<<2&60 | int32(uint32(aT)>>6)
	if aq != 0 {
		goto r
	}
	ar = 96
s:
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ar)
	if F == 2 {
		H = G
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	as = aU & 63
	if as != 0 {
		goto t
	}
	at = 96
u:
	H = at
d:
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(H)
	v = g + 4
	au = ak
v:
	if 44 < uint32(au) {
		n = v
		goto c
	}
	aV = 10
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aV)
	n = v + 1
c:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(aW)
	aX = 2656
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aX)
	o = n + 2 - j
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aY&64 != 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aZ != 1 {
		goto e
	}
	p = Fn9495(m, b, 1, o, 24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a1 & -513
	I = p
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if a5&64 != 0 {
		goto x
	}
	aw = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	return
g:
	L = 1
	Fn9529(m, L, L)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		P = K
		Q = J
		R = J
		S = 0
		goto i
	}
a:
	return
h:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aB
	goto b
j:
	s = j
	e = y
	z = 45
z:
	U = e + z
	if uint32(U) <= uint32(d) {
		u = U
		c = z
		goto f
	}
	t = d - e
	aF = base.I32_rem_u_s(t, int32(3))
	if aF == 0 {
		goto A
	}
	ax = float64(3)
	u = e + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_floor(base.F64_div(base.F64_convert_i32_u(t), ax)), ax))
	c = t
f:
	if c != 0 {
		goto B
	}
	V = 96
C:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(V)
	if uint32(e) < uint32(u) {
		goto D
	}
	C = s
	f = e
E:
	ai = C + 1
	if c != 45 {
		goto F
	}
	aM = 10
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aM)
	l = C + 2
G:
	if uint32(f+3) < uint32(d) {
		s = l
		e = f
		z = c
		goto z
	}
	if uint32(d) <= uint32(f) {
		v = l
		au = c
		goto v
	}
	if c == 45 {
		D = l
		E = f
		goto k
	}
	g = l
	h = f
	ak = c
	F = d - f
	goto l
A:
	u = d
	c = t
	goto f
B:
	V = c&63 + 32
	goto C
D:
	k = s
	i = e
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	W = int32(uint32(aG) >> 2)
	if W != 0 {
		goto I
	}
	X = 96
J:
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(X)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Y = 4
	Z = i + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = aH<<(uint(Y)%32)&48 | int32(uint32(aI)>>(uint(Y)%32))
	if aa != 0 {
		goto K
	}
	ab = 96
L:
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(ab)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ac = 2
	ad = i + ac
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = aJ<<(uint(ac)%32)&60 | int32(uint32(aK)>>6)
	if ae != 0 {
		goto M
	}
	af = 96
N:
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(af)
	A = k + 4
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ag = aL & 63
	if ag != 0 {
		goto O
	}
	ah = 96
P:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ah)
	B = i + 3
	if uint32(B) < uint32(u) {
		k = A
		i = B
		goto H
	}
	C = A
	f = B
	goto E
I:
	X = W + 32
	goto J
K:
	ab = aa + 32
	goto L
M:
	af = ae + 32
	goto N
O:
	ah = ag + 32
	goto P
F:
	l = ai
	goto G
m:
	am = al + 32
	goto n
o:
	ap = ao + 32
	goto p
q:
	aR = 96
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aR)
	H = G
	goto d
r:
	ar = aq + 32
	goto s
t:
	at = as + 32
	goto u
e:
	q = Fn9490(m, o&-8+24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	av = o + 1
	if av != 0 {
		goto Q
	}
R:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a3&64 == 0 {
		goto S
	}
T:
	I = q
	goto w
Q:
	base.MemoryCopy(m, q+16, j, av)
	goto R
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 - 1
	goto T
x:
	aw = 6
	goto y
}
func Fn8144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, ad, k, ae, f, z, e, af, l, ag, A, ah, q, r, B, C int32
	var D, n, E, o, F, ai, G, H, aj, ak, al, g, c, I, am, an int32
	var s, J, ao, ap, K, L, aq, ar, t, N, as, at, O, P, au, av int32
	var u, Q, aw, ax, R, S, ay, az, T, aA, aB, v, U, aC, h, b int32
	var aD, V, w, W, aE, i, X, aF, aG, aH, j, aI, aJ, aK, aL, aM int32
	var d, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, Y int32
	var Z, aa, a1, a2, a3, a4, a5, a6, a7, a8, a9, ab, x, ba, bb, bc int32
	var bd, be, p, bf, bg, bh, ac int32
	_, _, _, _, _, _ = aG, aL, a5, a8, ba, bg
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(y) {
		goto i
	}
	if y == 0 {
		goto j
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto k
	}
	G = z
l:
	if G&255 == 1 {
		g = 0
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[58]))
	if H == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Fn9530(m, 4, 1, ak+16, 0, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
i:
	Fn9529(m, 0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = 0
	Fn9530(m, 1, k, k, k, k)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return
	}
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = c + 32
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if am == 10 {
		goto n
	}
	s = I
o:
	J = c + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ao == 10 {
		goto p
	}
	K = J
q:
	L = c - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aq == 10 {
		goto r
	}
	t = L
s:
	N = c + 80
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if as == 10 {
		goto t
	}
	O = N
u:
	P = c + 96
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if au == 10 {
		goto v
	}
	u = P
w:
	Q = c + 112
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if aw == 10 {
		goto x
	}
	R = Q
y:
	S = c + 128
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if ay == 10 {
		goto z
	}
	T = S
A:
	if g != 0 {
		goto B
	}
	v = 0
C:
	U = 0
	aC = m.G0
	h = aC - 96
	m.G0 = h
	b = Fn9498(m, 1, 176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(V)
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if W == V {
		d = U
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aE != 1 {
		j = U
		goto e
	}
	i = w + 16
D:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch X - 47 {
	case 0:
		j = i
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto E
	case 11:
		goto F
	default:
	}
	if X == 0 {
		j = i
		goto e
	}
E:
	i = i + 1
	goto D
j:
	g = 0
	goto c
k:
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	if e == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if e == l {
		goto H
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ag&1 != 0 {
		goto I
	}
	D = l
J:
	n = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(n == e)
	if n == e {
		o = E
		goto f
	}
	if n != 0 {
		D = n
		goto J
	}
	o = E
f:
	F = o
K:
	if F != 0 {
		goto L
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	G = ai
	goto l
G:
	g = f
	goto c
H:
	g = f
	goto c
I:
	A = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if A == 0 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+288))
	q = ah
	r = A - 1
N:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = base.B2i32(B == e)
	if B == e {
		o = C
		goto f
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto N
	}
	o = C
	goto f
M:
	F = 0
	goto K
L:
	g = f
	goto c
m:
	Fn9530(m, 9, 1, 0, 19, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
n:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	s = an + 8
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ap + 8
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	t = ar + 8
	goto s
t:
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	O = at + 8
	goto u
v:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	u = av + 8
	goto w
x:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax + 8
	goto y
z:
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	T = az + 8
	goto A
B:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA-4)))
	v = aB
	goto C
g:
	m.G0 = h + 96
	if p != 0 {
		goto O
	}
P:
	return
b:
	Fn8272(m, b, 23096680)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	p = 0
	goto g
d:
	aN = Fn8171(m, b, s, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == -1 {
		goto b
	}
	aP = Fn8172(m, b, t, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto b
	}
	aR = Fn8170(m, b, K)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == -1 {
		goto b
	}
	aT = Fn8173(m, b, O, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == -1 {
		goto b
	}
	aV = Fn8174(m, b, u, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto b
	}
	aX = Fn8175(m, b, R, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == -1 {
		goto b
	}
	aZ = Fn8176(m, b, T, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto b
	}
	if v == 0 {
		p = b
		goto g
	}
	Y = h + 12
	Z = 0
	base.MemoryFill(m, Y, Z, int32(84))
	aa = Fn8283(m, Y, b, v)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if aa != 0 {
		goto Q
	}
	ab = Z
R:
	x = ab
h:
	if x == -1 {
		goto b
	}
	ba = Fn8263(m, h+12, 23096680)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn8272(m, b, 23096680)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.MemoryCopy(m, b, h+12, int32(84))
	p = b
	goto g
e:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aI != 1 {
		d = j
		goto d
	}
	if W == 1 {
		d = j
		goto d
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	if aJ != 12079 {
		d = j
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[59]))
	aL = Fn9987(m, aK, 8439005, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
F:
	aF = *(*int32)(unsafe.Add(a, _consts[59]))
	aG = Fn9987(m, aF, 8822812, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
Q:
	a2 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a2 != 0 {
		goto S
	}
	if aa == 5 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
	a8 = Fn9987(m, a7, 9089278, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ab = -1
	goto R
S:
	Fn9518(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	x = -1
	goto h
T:
	a4 = *(*int32)(unsafe.Add(a, _consts[59]))
	a5 = Fn9987(m, a4, 8785624, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	x = -1
	goto h
O:
	bf = *(*int32)(unsafe.Add(a, _consts[58]))
	bg = Fn9574(m, l1, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ac-4))) = p
	*(*int32)(unsafe.Add(a, uint32(ac-8))) = 23096704
	goto P
}
func Fn9069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, d, b, w, aX, aY, aj, aZ, ak, a0, a1, a2, a3, al, a4, am int32
	var a5, a6, F, a7, a8, an, a9, ao, ba, bb, G, bc, ap, bd, be, bf int32
	var k, bg, bh, l, x, aq, H, bi, n, bj, ar, bk, I, bl, bm, o int32
	var as, y, p, at, au, bn, i, q, J, e, bo, av, aw, bp, ax, c int32
	var z, K, A, j, ay, az, L, bq, N, br, aA, aB, bs, aC, O, aD int32
	var aE, P, bt, aF, bu, bv, bw, Q, r, f, R, S, bx, T, by, U int32
	var bz, aG, aH, bA, B, V, aI, aJ, W, bB, aK, bC, bD, bE, aL, X int32
	var bF, bG, aM, aN, Y, s, g, Z, aa, bH, ab, bI, ac, bJ, aO, aP int32
	var bK, C, ad, aQ, aR, aS, bL, ae, bM, bN, bO, aT, h, t, bP, aU int32
	var bQ, bR, bS, bT, D, bU, aV, bV, bW, bX, af, E, ag, bY, u, bZ int32
	var aW, b0, ah, b1, b2, v, b3 int32
	var b4 int64
	_ = bh
	ai = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	if uint32(l0) <= 2 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	if l0 != 3 {
		goto b
	}
	k = l1
t:
	if k == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[61]))
	bh = base.B2i32(l0 == 2)
	if l0 == 2 {
		goto u
	}
	l = bg + 16
v:
	x = d + -44
	if k != 0 {
		H = k
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq != 0 {
		H = aq
		goto h
	}
	o = 0
f:
	if o == 0 {
		goto i
	}
	as = base.B2i32(l0 != 2)
	y = o
	p = ai
w:
	at = 61
	au = Fn28014(m, y, at)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bn == at {
		goto x
	}
	i = 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if as == 0 {
		goto z
	}
	e = y
A:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bo&1 != 0 {
		goto B
	}
	av = 25635828
C:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw <= p {
		goto D
	}
	if i != 0 {
		goto E
	}
	aL = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	X = 0
	bF = Fn9500(m, aL, X)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	if l0 == 2 {
		ae = X
		goto j
	}
	aM = X
F:
	aN = Fn28022(m, e)
	a = m.M
	if aN != 0 {
		goto G
	}
	aS = e
H:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(bL)
	ae = aM
j:
	bM = *(*int32)(unsafe.Add(a, _consts[62]))
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, d+-20, ae, d+-48)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto I
	}
J:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	af = p + 1
k:
	E = d + -44
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	if ag != 0 {
		goto K
	}
	v = 0
g:
	if v != 0 {
		y = v
		p = af
		goto w
	}
i:
	Fn9443(m, k)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
s:
	w = Fn11263(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	switch l0 - 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if aY == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, _consts[51]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn11804(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, _consts[55])) = 775
	*(*int32)(unsafe.Add(a, _consts[51])) = w
	Fn9094(m, d+-40)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		goto b
	}
a:
	return
m:
	bd = Fn9499(m, ap)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	k = bd
	goto t
M:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if a8 == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, _consts[65]))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn11804(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, _consts[66])) = 775
	*(*int32)(unsafe.Add(a, _consts[65])) = w
	G = *(*int32)(unsafe.Add(a, _consts[67]))
	if G == 0 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bc == 0 {
		goto b
	}
	ap = G
	goto m
L:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if a3 == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[69]))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn11804(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, _consts[70])) = 775
	*(*int32)(unsafe.Add(a, _consts[69])) = w
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	if F == 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a7 != 0 {
		ap = F
		goto m
	}
	goto b
u:
	l = 23127201
	goto v
h:
	bi = Fn28029(m, H, l)
	a = m.M
	n = bi + H
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bj == 0 {
		goto N
	}
	bk = Fn28017(m, n, l)
	a = m.M
	I = bk + n
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bl != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	o = n
	goto f
N:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	o = ar
	goto f
O:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
	o = n
	goto f
x:
	i = au
	goto y
z:
	q = y
P:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(5 <= uint32(J-9))&base.B2i32(J != 32) == 0 {
		goto Q
	}
	if q == i {
		af = p
		goto k
	}
	if J == 0 {
		af = p
		goto k
	}
	e = q
	goto A
Q:
	q = q + 1
	goto P
B:
	av = 25636728
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	Fn8929(m, 0, 2, 9220642, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 1
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ax)
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = Fn28022(m, c)
	a = m.M
	if as == ax {
		goto R
	}
	if z != 0 {
		goto S
	}
	W = c
T:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bB)
	aK = W - c
	bC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bD = Fn9500(m, bC, aK)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	aM = aK
	goto F
R:
	if z != 0 {
		goto U
	}
	P = c
V:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bt)
	aF = P - c
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bv = Fn9500(m, bu, aF)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	ae = aF
	goto j
U:
	K = z
	A = c
	j = c
W:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	az = K - 1
	if uint32(az) < 2 {
		goto c
	}
	if ay != 37 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bq = Fn27872(m, L)
	a = m.M
	if bq == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	br = Fn27872(m, N)
	a = m.M
	if br == 0 {
		goto c
	}
	aA = 6
	aB = 9
	bs = int32(uint32(N)>>(uint(aA)%32))*aB + (N&15 | (int32(uint32(L)>>(uint(aA)%32))*aB+L)<<4)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bs)
	aC = j + 2
	O = K - 3
X:
	aD = 1
	aE = A + aD
	if O != 0 {
		K = O
		A = aE
		j = aC + aD
		goto W
	}
	P = aE
	goto V
c:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ay)
	aC = j
	O = az
	goto X
S:
	Q = z
	r = c
	f = c
Y:
	R = Q - 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if S == 43 {
		goto Z
	}
	if uint32(R) < 2 {
		goto d
	}
	if S != 37 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	by = Fn27872(m, T)
	a = m.M
	if by == 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bz = Fn27872(m, U)
	a = m.M
	if bz == 0 {
		goto d
	}
	aG = 6
	aH = 9
	bA = int32(uint32(U)>>(uint(aG)%32))*aH + (U&15 | (int32(uint32(T)>>(uint(aG)%32))*aH+T)<<4)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bA)
	B = Q - 3
	V = f + 2
p:
	aI = 1
	aJ = r + aI
	if B != 0 {
		Q = B
		r = aJ
		f = V + aI
		goto Y
	}
	W = aJ
	goto T
Z:
	bx = 32
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bx)
	B = R
	V = f
	goto p
d:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(S)
	B = R
	V = f
	goto p
G:
	Y = aN
	s = e
	g = e
aa:
	Z = Y - 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aa == 43 {
		goto ab
	}
	if uint32(Z) < 2 {
		goto e
	}
	if aa != 37 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bI = Fn27872(m, ab)
	a = m.M
	if bI == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bJ = Fn27872(m, ac)
	a = m.M
	if bJ == 0 {
		goto e
	}
	aO = 6
	aP = 9
	bK = int32(uint32(ac)>>(uint(aO)%32))*aP + (ac&15 | (int32(uint32(ab)>>(uint(aO)%32))*aP+ab)<<4)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bK)
	C = Y - 3
	ad = g + 2
q:
	aQ = 1
	aR = s + aQ
	if C != 0 {
		Y = C
		s = aR
		g = ad + aQ
		goto aa
	}
	aS = aR
	goto H
ab:
	bH = 32
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bH)
	C = Z
	ad = g
	goto q
e:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aa)
	C = Z
	ad = g
	goto q
I:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 2 <= uint32(h) {
		goto ac
	}
	if h == 0 {
		goto ad
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[27])))
	D = bT
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	bU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bU&64 != 0 {
		goto ae
	}
	aV = 262
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	Fn9063(m, e, d+-16, d+-40)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto J
ac:
	t = Fn9493(m, h, 1, 24)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aU = t + 16
	if h != 0 {
		goto ag
	}
ah:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aU))) = uint8(bQ)
	D = t
	goto r
ag:
	base.MemoryCopy(m, aU, aT, h)
	goto ah
ad:
	bR = *(*int32)(unsafe.Add(a, _consts[25]))
	D = bR
	goto r
ae:
	aV = 6
	goto af
K:
	bY = Fn28029(m, ag, l)
	a = m.M
	u = bY + ag
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bZ == 0 {
		goto ai
	}
	b0 = Fn28017(m, u, l)
	a = m.M
	ah = b0 + u
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if b1 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	v = u
	goto g
ai:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	v = aW
	goto g
aj:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
	v = u
	goto g
}
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, k, r, D, s, E, t, F, G, H, c, I, u, J, o int32
	var K, L, e, f, N, v, O, g, h, P, w, Q, i, R, S, d int32
	var T, U, V, W, X, Y, Z, aa, x, ab, y, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, j, al, am, z, an, l, ao, ap, p, aq, A, ar int32
	var as, at, au, B, av, n, aw, ax, ay, az, aA, aB, aC, aD, q int32
	var aE, aF int64
	C = m.G0
	b = C - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	if r == 0 {
		goto d
	}
	D = Fn28015(m, l1, r)
	a = m.M
	if D != 0 {
		goto d
	}
	s = 0
	Fn9222(m, l0, l5, l3, 38, 8904933, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = s
e:
	m.G0 = b + 112
	return q
d:
	*(*int32)(unsafe.Add(a, _consts[72])) = l1
	t = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if F != 0 {
		goto b
	}
	if l3&128 == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if G&1 != 0 {
		goto b
	}
	H = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(H)
b:
	c = Fn9464(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	o = c + 8
	Fn9302(m, k, l5, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(t)
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
k:
	Fn11805(m, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	Fn11505(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		q = 0
		goto e
	}
a:
	return 0
i:
	e = Fn28022(m, l1)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = f + 16
	if e != 0 {
		goto l
	}
m:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	g = Fn28022(m, l2)
	a = m.M
	h = Fn9490(m, g&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	w = h + 16
	if g != 0 {
		goto n
	}
o:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+w))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	i = Fn9465(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	S = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	aE = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	d = Fn9465(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(U)
	aF = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	V = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = V
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = Fn10041(m, W, d, b+96, 4, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto f
	}
	Fn9443(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	y = b + 80
	Fn11805(m, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if X == -1 {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if ai == 0 {
		goto g
	}
	aj = Fn11668(m, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	B = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au + B
	Fn9222(m, l0, l5, l3, 78, 8926423, b+B)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = 0
h:
	Fn11805(m, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn11805(m, y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(t)
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	if n != 0 {
		q = n
		goto e
	}
	goto k
l:
	base.MemoryCopy(m, v, l1, e)
	goto m
n:
	base.MemoryCopy(m, w, l2, g)
	goto o
g:
	Fn11805(m, y)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto j
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 16
	Fn9222(m, l0, l5, l3, 39, 8905185, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
q:
	j = Fn9233(m, 23128220, c, 0, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if am != 10 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if an != 6 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ao&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = p
	if A&65280 == 0 {
		n = j
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	n = j
	goto h
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
	goto s
}
func Fn9568(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, ap, j, H, w, I, J, x, e, aq, c, ar, K, as, at, au int32
	var L, av, k, N, aw, b, d, O, l, ax, n, P, y, Q, R, z int32
	var f, ay, g, o, az, S, aA, aB, T, aC, U, V, aD, aE, s, W int32
	var aF, aG, A, B, aH, X, C, Y, t, u, aI, Z, aJ, aK, aa, D int32
	var ab, E, v, aL, p, ac, ad, aM, q, aN, aO, aP, aQ, aR, aS, aT int32
	var ae, aU, af, aV, aW, aX, aY, ag, ah, aZ, a0, ai, r, aj, F, ak int32
	var al, G, h, a1, i, a2, a3, a4, am, a5 int32
	var a6, a7, a8, a9, ba, an int64
	_ = aF
	ao = m.G0
	m.G0 = ao - 32
	ap = m.G0
	if ap < 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 48 <= uint32(H-w) {
		goto j
	}
	I = 64
	J = H - j
	if uint32(J) <= uint32(I) {
		goto k
	}
	x = J
l:
	e = Fn9490(m, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[79])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x + e
	*(*int32)(unsafe.Add(a, uint32(e))) = e - -64
	c = e + 16
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	K = 0
	Fn11260(m, c, ar, K, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn11277(m, c, at, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if L != 0 {
		goto n
	}
o:
	aZ = *(*int32)(unsafe.Add(a, _consts[80]))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	ai = *(*int32)(unsafe.Add(a, uint32(aZ+a0)))
	if ai == 0 {
		goto p
	}
	am = ai
q:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = c
	a5 = m.G0
	m.G0 = a5 + 32
	return c
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 48
	c = w
	goto m
k:
	x = I
	goto l
a:
	return 0
n:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	k = av
	N = L * 24
r:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if aw != 0 {
		goto s
	}
t:
	ag = 24
	ah = N - ag
	if ah != 0 {
		k = k + ag
		N = ah
		goto r
	}
	goto o
s:
	b = *(*int32)(unsafe.Add(a, uint32(k+20)))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l0 == l {
		goto u
	}
	if O&255 != 11 {
		p = d
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	if aB&1 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+176))
	if T == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[80]))
	U = *(*int32)(unsafe.Add(a, uint32(aC+T)))
	if U != 0 {
		goto v
	}
w:
	aD = Fn9568(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = aD
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto x
	}
	A = W
y:
	B = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B+(aH|A)<<2)))
	if X == -1 {
		goto z
	}
	C = X + B
	Y = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if Y == b {
		E = C
		goto f
	}
	t = C
	u = Y
A:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aI != A {
		goto c
	}
	if u == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z != aJ {
		goto c
	}
	aK = Fn28009(m, u+16, b+16, Z)
	a = m.M
	if aK == 0 {
		E = t
		goto f
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aa == -1 {
		goto B
	}
	D = aa + B
	ab = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ab != b {
		t = D
		u = ab
		goto A
	}
	E = D
f:
	v = E
g:
	if v == 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	p = aL
b:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac + 1
	ad = ac * 24
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = ad + aM
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aN&64 != 0 {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO & -17
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aP&64 == 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aR == 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aT = Fn11775(m, b+16, aS)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	}
D:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = b
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ae
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = (ae | aU) << 2
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(af+aV)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aX+af))) = ad
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY + 1
	goto t
u:
	if O&255 == 11 {
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if ax&8 != 0 {
		goto h
	}
	o = d
G:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if az == 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
	p = o
	goto b
h:
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 40 <= uint32(P-y) {
		goto I
	}
	Q = 56
	R = P - n
	if uint32(R) <= uint32(Q) {
		goto J
	}
	z = R
K:
	f = Fn9490(m, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[79])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + z
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 56
	g = f + 16
L:
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ba
	o = g
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 40
	g = y
	goto L
J:
	z = Q
	goto K
H:
	p = o
	goto b
d:
	s = l + 132
	goto e
v:
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V != 0 {
		s = V
		goto e
	}
	goto w
x:
	aF = Fn11774(m, b)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = aG
	goto y
z:
	v = 0
	goto g
B:
	v = 0
	goto g
C:
	p = 0
	goto b
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 1
	goto F
p:
	r = *(*int32)(unsafe.Add(a, _consts[79]))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 16 <= uint32(aj-F) {
		goto M
	}
	ak = 32
	al = aj - r
	if uint32(al) <= uint32(ak) {
		goto N
	}
	G = al
O:
	h = Fn9490(m, G)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[79])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + G
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 32
	i = h + 16
P:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(i))) = an
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[80]))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(a3+a4))) = i
	am = i
	goto q
M:
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 16
	i = F
	goto P
N:
	G = ak
	goto O
}
func Fn9628(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, h, e, i, j, d, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if f&4 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		d = b
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if g&64 != 0 {
		d = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		d = b
		goto a
	}
	Fn9443(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = j
a:
	Fn11577(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	return
c:
	return
}
func Fn9812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, K, b, r, s, L, t, N, u, v, k, O, P, w, d, g int32
	var Q, R, x, y, l, z, S, T, U, n, A, V, W, X, c, Y int32
	var Z, h, aa, ab, ac, ad, ae, af, ag, ah, B, ai, C, aj, ak, al int32
	var am, an, ao, ap, e, aq, ar, as, at, au, i, av, D, aw, ax, ay int32
	var j, E, az, aA, o, p, F, aB, aC, aD, G, H, I, J, aE int32
	var f, aF, aG int64
	_, _ = V, aj
	q = 0
	K = m.G0
	b = K - 112
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == q {
		goto i
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 8 {
		goto j
	}
	u = r - 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u != 0 {
		goto k
	}
	v = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if O&8 != 0 {
		goto m
	}
	w = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Q = Fn9813(m, d, k, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	y = 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	l = d + y
	z = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 96
	if z&16777216 != 0 {
		goto o
	}
	c = Fn9476(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 73014444033
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z & 805306368
	h = c + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if aa != 1 {
		goto p
	}
	base.MemoryCopy(m, h, l, int32(92))
q:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == 1 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ad == 1 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if g == ae {
		goto t
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ag | 67108864
	ah = *(*int32)(unsafe.Add(a, uint32(c)+104))
	B = Fn9490(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if C == 0 {
		goto d
	}
	base.MemoryFill(m, B, int32(0), C)
d:
	aj = Fn10037(m, b+48, b+28)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if al == 1 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+7)))
	if an&4 == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn9443(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	e = *(*int32)(unsafe.Add(a, _consts[81]))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c&-2097152)))
	if e == at {
		goto w
	}
	Fn9440(m, 8904480)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	return
f:
	Fn9530(m, G, H, 0, I, J)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
i:
	s = 1
	Fn9529(m, s, -1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		t = 0
		G = s
		H = t
		I = t
		J = q
		goto f
	}
a:
	return
j:
	G = 9
	H = 1
	I = 18
	J = l0 + 48
	goto f
k:
	v = l0 - -64
	goto l
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = P
	goto n
g:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	switch ay {
	case 0:
		goto b
	default:
	case 10:
		goto x
	}
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	aG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aG
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)+208))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9814(m, b+8, l, g, S, k, int32(uint32(z&8388608)>>23), T&805306368)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + A
	V = Fn10037(m, b+A, b+28)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X - 1
	goto g
p:
	base.MemoryCopy(m, h, l, int32(156))
	goto q
r:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ac
	goto s
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	if af&4 == 0 {
		goto d
	}
	goto u
h:
	goto g
v:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+212))
	m.T0[ar].(func(*base.Module, int32))(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
y:
	Fn9440(m, 9239617)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au - 224
	i = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if c == i {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = 8
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = av ^ (c + 220 ^ (int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(D)%32)) ^ base.I32_rotr(i, D)))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = c
	goto h
x:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E - 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	F = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	if F&65280 == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
	goto c
z:
	aF = *(*int64)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn9486(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, f, V, p, y, z, W, k, n, A, B, C, D, b, q, E int32
	var X, Y, Z, g, aa, ab, F, ac, ad, G, ae, af, ag, H, ah, I int32
	var ai, aj, ak, J, al, am, an, ao, h, ap, aq, ar, as, at, K, au int32
	var av, L, aw, ax, c, i, ay, N, az, aA, aB, aC, r, aD, d, aE int32
	var o, aF, aG, s, aH, aI, aJ, aK, aL, O, aM, t, aN, e, u, aO int32
	var P, aP, l, aQ, v, aR, aS, w, Q, aT, j, aU, R, aV, aW, aX int32
	var aY, aZ, a0, x, a1, S, a2, T, a3, a4, a5 int32
	U = m.G0
	f = U - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + V
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if y == 12 {
		goto k
	}
	k = p
	n = y
l:
	A = n & 255
	if A == 7 {
		goto m
	}
	if A == 10 {
		goto n
	}
	b = k
	q = n
o:
	E = q & 255
	if E != 8 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ac != 0 {
		goto q
	}
	Fn10101(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = 25638056
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, g, G, ae, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	H = ag - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if a1 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11804(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return a5 + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	k = z
	n = W
	goto l
c:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aY == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 1
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ay) < 2 {
		goto s
	}
	N = Fn11286(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aA&64 != 0 {
		r = N
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aB - 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	r = aC
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, r, l0+aD, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aF == 0 {
		e = d
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aG == 10 {
		goto t
	}
	t = d
u:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	e = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if P&65280 == 0 {
		l = e
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
	l = e
i:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aS
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if Q&65280 == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aT + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	R = aU - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aW&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
m:
	c = k
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		c = C
		goto d
	}
	b = C
	q = D
	goto o
w:
	if uint32(q&255) <= 2 {
		goto x
	}
	Fn10294(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+L)+8)))
	if aw != 0 {
		goto c
	}
	Fn10105(m, L, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
p:
	if E != 6 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+X, Y, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto b
	}
a:
	return 0
q:
	G = F
	goto r
x:
	if n&255 != 10 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ai == 0 {
		goto e
	}
	aj = Fn10102(m, I)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J)+8)))
	if al == 0 {
		goto y
	}
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aq != 2 {
		c = b
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	K = at - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		c = b
		goto d
	}
	Fn11322(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
y:
	Fn10105(m, J, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto z
s:
	r = i
	goto g
t:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aH != 0 {
		goto A
	}
	O = s + 8
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aM == 0 {
		e = O
		goto h
	}
	t = O
	goto u
A:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = Fn10107(m, d, o, 1, int32(uint32(aJ)>>31), f+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	l = aK
	goto i
v:
	Fn11804(m, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, f, S, k, o, A, B, C, b, p, T, U, V, g, W, X int32
	var D, r, Y, Z, aa, s, ab, ac, E, ad, F, ae, af, ag, ah, ai int32
	var h, aj, ak, al, am, an, G, ao, ap, c, i, aq, H, ar, as, at int32
	var au, t, av, d, aw, I, J, ax, ay, l, az, aA, u, aB, aC, aD int32
	var aE, aF, K, aG, v, aH, e, aI, aJ, q, w, aK, L, aL, n, aM int32
	var x, aN, aO, y, N, aP, j, aQ, O, aR, aS, aT, aU, aV, aW, z int32
	var aX, P, aY, Q, aZ, a0, a1 int32
	R = m.G0
	f = R - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if o == 7 {
		goto l
	}
	if o == 10 {
		goto m
	}
	b = k
	p = o
n:
	if p != 8 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + D
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch Y {
	case 0:
		goto p
	default:
		s = r
	case 10:
		goto q
	}
f:
	Fn10293(m, g, l0+X, s, l1, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	E = ac - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if aX == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aY - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn11804(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return a1 + 56
d:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aq) < 2 {
		goto r
	}
	H = Fn11286(m, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if as&64 != 0 {
		t = H
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at - 1
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	t = au
h:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, t, l0+av, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	J = l0 + I
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ax == 0 {
		goto s
	}
	l = J
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if az == 0 {
		e = d
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aA == 10 {
		goto u
	}
	v = d
v:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	e = v
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aI == 10 {
		goto w
	}
	q = l
x:
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if L&65280 == 0 {
		n = e
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	n = e
j:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + aO
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if N&65280 == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	O = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O == 0 {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aS&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
l:
	c = k
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		c = B
		goto c
	}
	b = B
	p = C
	goto n
z:
	if uint32(p) <= 2 {
		goto A
	}
	Fn10294(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
o:
	if p != 6 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+T, l0+U, l1, l0)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return 0
q:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aa + 8
	goto f
p:
	Fn10105(m, D, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 25638056
	goto f
A:
	if o != 10 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if ae == 0 {
		goto e
	}
	af = Fn10102(m, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah&6 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if ak != 2 {
		c = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		c = b
		goto c
	}
	Fn11322(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
r:
	t = i
	goto h
s:
	Fn10105(m, I, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = 25638056
	goto t
u:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aB != 0 {
		goto B
	}
	K = u + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if aG == 0 {
		e = K
		goto i
	}
	v = K
	goto v
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = Fn10107(m, d, l, 8, int32(uint32(aD)>>31), f+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = aE
	goto j
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	q = aJ + 8
	goto x
y:
	Fn11804(m, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, e, b, c, O, am, an, o, ao, p, ap, aq, h, ar, u, as int32
	var at, d, v, au, av, aw, ax, i, P, ay, Q, az, w, x, R, aA int32
	var S, y, T, q, r, aB, U, aC, aD, V, z, W, A, s, X, aE int32
	var aF, aG, Y, aH, aI, aJ, aK, aL, B, aM, aN, C, Z, aO, D, aP int32
	var aa, aQ, aR, E, ab, F, aS, aT, aU, f, aV, aW, G, aX, aY, aZ int32
	var a0, a1, ac, a2, H, a3, g, I, a4, ad, a5, l, a6, J, a7, a8 int32
	var K, ae, a9, j, ba, bb, bc, bd, be, bf, bg, bh, L, bi, n, af int32
	var ag, ah, bj, N, ai, bk, t, bl, aj, bm, k, bn, ak, bo, bp, bq int32
	var br int32
	var bs int64
	_, _ = aw, aJ
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = am + an
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if O != ao {
		j = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 16 <= p {
		goto m
	}
	if p < 0 {
		goto n
	}
	if p&4 == 0 {
		j = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aP&33554431 != 0 {
		goto o
	}
	aa = 0
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aa
	ab = aQ
q:
	F = c + ab
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aS == 0 {
		j = c
		goto c
	}
	if E == 0 {
		f = F
		goto f
	}
	aT = Fn10323(m, E, F, b, e+12, 0, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	L = aT
r:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bi == 0 {
		goto b
	}
	if L == 0 {
		goto b
	}
	n = L
s:
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if af&65280 == 0 {
		t = n
		goto g
	}
	if af&255 == 10 {
		goto t
	}
	N = n
u:
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bk + 1
	t = N
g:
	bs = *(*int64)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = l0 + bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(aj))) = bs
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = bn - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak == 0 {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bp&-1008 != 0 {
		goto d
	}
	Fn11215(m, k)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
d:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return br + 56
c:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+24))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bb, b, bc+bd)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	L = bg
	goto r
f:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aV == 0 {
		g = f
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aW == 10 {
		goto w
	}
	H = f
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a3
	g = H
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if ad&65280 == 0 {
		l = g
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a5 + 1
	l = g
i:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + a8
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if ae&65280 == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	goto b
m:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	E = ap
	ab = p
	goto q
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR == 0 {
		goto b
	}
	n = 25638056
	goto s
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(ar) {
		goto z
	}
	d = c
	v = O
A:
	au = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if au != 0 {
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if av&128 == 0 {
		goto j
	}
	aw = Fn11542(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto B
	}
C:
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(X)+204))
	if aE != 0 {
		j = d
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if aF&128 == 0 {
		j = d
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aG != 0 {
		goto D
	}
E:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = Fn11292(m, aI, h, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + aN
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if Z&65280 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	goto b
z:
	u = Fn11500(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if u == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = at
	goto A
a:
	return 0
B:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(P) {
		goto F
	}
	w = i
G:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x+(R|aA)<<2)))
	if S == -1 {
		goto H
	}
	y = S + x
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T == h {
		A = y
		goto k
	}
	q = y
	r = T
I:
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != R {
		goto e
	}
	if r == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U != aC {
		goto e
	}
	aD = Fn28009(m, r+16, h+16, U)
	a = m.M
	if aD == 0 {
		A = q
		goto k
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if V == -1 {
		goto J
	}
	z = V + x
	W = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if W != h {
		q = z
		r = W
		goto I
	}
	A = z
k:
	s = A
l:
	if s != 0 {
		f = s
		goto f
	}
	goto C
F:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ay&64 == 0 {
		goto K
	}
L:
	Q = Fn11286(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	w = Q
	goto G
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = P - 1
	goto L
H:
	s = 0
	goto l
J:
	s = 0
	goto l
D:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
	goto E
o:
	aa = D
	goto p
w:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aX != 0 {
		goto M
	}
	ac = G + 8
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if a2 == 0 {
		g = ac
		goto h
	}
	H = ac
	goto x
M:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a0 = Fn10107(m, f, b, 1, int32(uint32(aZ)>>31), e+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	l = a0
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = ag + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if bj == 0 {
		t = ah
		goto g
	}
	N = ah
	goto u
v:
	Fn11804(m, k)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, k, G, c, H, I, J, aC, aD, aE, aF, aG, aH, aI, aJ, g int32
	var K, L, N, p, e, f, O, aK, q, P, aL, r, Q, aM, s, R int32
	var aN, t, S, aO, u, T, aP, U, V, aQ, v, W, X, aR, Y, w int32
	var x, b, aS, h, aT, y, z, A, Z, aa, ab, B, ac, C, ad, aU int32
	var ae, aV, af, aW, aX, aY, aZ, ag, ah, l, a0, a1, D, E, a2, n int32
	var d, ai, aj, a3, ak, i, F, al, am, a4, a5, an, ao, ap, j, a6 int32
	var aq, ar, as, a7, at, au, av, aw, a8, a9, ax, ba, bb, ay, az, aA int32
	var o int32
	var bc int64
	aB = m.G0
	k = aB - 16
	m.G0 = k
	G = 5381
	if 8 <= uint32(l2) {
		goto n
	}
	e = l1
	f = G
	O = l2
o:
	switch O - 1 {
	case 0:
		U = e
		V = f
		goto e
	case 1:
		u = e
		T = f
		goto f
	case 2:
		t = e
		S = f
		goto g
	case 3:
		s = e
		R = f
		goto h
	case 4:
		r = e
		Q = f
		goto i
	case 5:
		q = e
		P = f
		goto j
	case 6:
		goto p
	default:
		v = f
	}
q:
	W = -1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+(v|aR)<<2)))
	if Y == W {
		o = W
		goto c
	}
	w = 0
	x = Y
r:
	b = x + X
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aS != v|-2147483648 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT != l2 {
		goto a
	}
	y = 0
	if l2 == y {
		C = y
		goto k
	}
	z = h + 16
	A = l1
	Z = l2
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aa == ab {
		goto t
	}
	C = aa - ab
k:
	if C != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad&64 != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = aU - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto d
	}
	if ad&128 != 0 {
		goto u
	}
	Fn9443(m, h)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aW+(aX|aY)<<2))) = af
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ - ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = ah - ag
	a0 = base.I32_div_u_s(x, int32(24))
	if l != a0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	if l == 0 {
		d = l
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = l
	E = a1 + ah*24 - 40
x:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a2 != 0 {
		d = D
		goto m
	}
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	if n != 0 {
		D = n
		E = E - 24
		goto x
	}
	d = n
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ai) < uint32(d) {
		goto y
	}
	aj = d
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aj
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if a3 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[82]))
	if ak == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[83]))
	F = 12
	al = ak * F
	am = al - F
	a4 = base.I32_div_u_s(am, F)
	if a4&1 == 0 {
		goto A
	}
	ap = i
B:
	if uint32(am) < 12 {
		goto b
	}
	j = ap
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == a6 {
		goto D
	}
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if l0 == a7 {
		goto F
	}
G:
	aw = j + 24
	if aw != i+al {
		j = aw
		goto C
	}
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if a8 != 0 {
		goto H
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	o = ay
c:
	m.G0 = k + 16
	return o
n:
	c = l1
	H = G
	I = l2
I:
	J = 7
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c+J))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	g = 33
	K = aC + (aD+(aE+(aF+(aG+(aH+(aI+(aJ+H*g)*g)*g)*g)*g)*g)*g)*g
	L = 8
	N = c + L
	p = I - L
	if uint32(J) < uint32(p) {
		c = N
		H = K
		I = p
		goto I
	}
	e = N
	f = K
	O = p
	goto o
e:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	v = aQ + V*33
	goto q
f:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	U = u + 1
	V = aP + T*33
	goto e
g:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = t + 1
	T = aO + S*33
	goto f
h:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = s + 1
	S = aN + R*33
	goto g
i:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	R = aM + Q*33
	goto h
j:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = q + 1
	Q = aL + P*33
	goto i
p:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	q = e + 1
	P = aK + f*33
	goto j
J:
	o = az
	goto c
a:
	az = -1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA != az {
		w = b
		x = aA
		goto r
	}
	goto J
t:
	B = 1
	ac = Z - B
	if ac != 0 {
		z = z + B
		A = A + B
		Z = ac
		goto s
	}
	C = y
	goto k
u:
	Fn28045(m, h)
	a = m.M
	goto d
l:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = af
	goto w
y:
	aj = ai
	goto z
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == a5 {
		goto K
	}
L:
	ap = i + 12
	goto B
K:
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(an) < uint32(d) {
		goto M
	}
	ao = d
N:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao
	goto L
M:
	ao = an
	goto N
D:
	aq = j + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(ar) < uint32(d) {
		goto O
	}
	as = d
P:
	*(*int32)(unsafe.Add(a, uint32(aq))) = as
	goto E
O:
	as = ar
	goto P
F:
	at = j + 16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(au) < uint32(d) {
		goto Q
	}
	av = d
R:
	*(*int32)(unsafe.Add(a, uint32(at))) = av
	goto G
Q:
	av = au
	goto R
H:
	bc = *(*int64)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(k))) = bc
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[ba].(func(*base.Module, int32))(m, k)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto l
	}
	o = ax
	goto c
}
func Fn11319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, e, A, B, q, C, k, aw, ax, D, l, E, ay, r, s, az int32
	var o, b, F, G, H, g, t, I, J, aA, aB, K, L, N, h, aC int32
	var O, P, Q, aD, R, S, T, U, aE, aF, V, aG, aH, W, u, X int32
	var aI, Y, Z, v, w, d, aJ, aK, aa, aL, ab, ac, n, aM, aN, x int32
	var y, aO, p, c, ad, ae, aP, af, i, z, ag, ah, aQ, aR, ai, aj int32
	var ak, j, aS, al, am, an, aT, ao, ap, aq, ar, aU, aV, as, aW, aX int32
	var at, au, f int32
	var aY, aZ int64
	av = m.G0
	e = av - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A&4 != 0 {
		goto g
	}
	u = -1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = X + (aI|l1)<<2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == u {
		f = u
		goto a
	}
	v = Z
	w = 0
h:
	d = v + X
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aJ != l1 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aK != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL - ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = ac - ab
	aM = base.I32_div_u_s(v, int32(24))
	if n != aM {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	if n == 0 {
		c = n
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = n
	y = aN + ac*24 - 40
k:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aO != 0 {
		c = x
		goto e
	}
	p = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	if p != 0 {
		x = p
		y = y - 24
		goto k
	}
	c = p
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ad) < uint32(c) {
		goto l
	}
	ae = c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ae
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aP == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[82]))
	if af == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[83]))
	z = 12
	ag = af * z
	ah = ag - z
	aQ = base.I32_div_u_s(ah, z)
	if aQ&1 == 0 {
		goto n
	}
	ak = i
o:
	if uint32(ah) < 12 {
		goto b
	}
	j = ak
p:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == aS {
		goto q
	}
r:
	aT = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if l0 == aT {
		goto s
	}
t:
	ar = j + 24
	if ar != i+ag {
		j = ar
		goto p
	}
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aU != 0 {
		goto u
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	f = at
a:
	m.G0 = e + 16
	return f
g:
	B = -1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(q) <= uint32(l1) {
		f = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = C + l1<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aw == 0 {
		f = B
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ax - D
	l = q - D
	E = 24
	ay = base.I32_div_u_s(l1*E, E)
	if l != ay {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	if l == 0 {
		b = l
		goto f
	}
	r = q<<4 + C - 24
	s = l
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az != 0 {
		b = s
		goto f
	}
	o = s - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	if o != 0 {
		r = r - 16
		s = o
		goto v
	}
	b = o
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(F) < uint32(b) {
		goto w
	}
	G = b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if A&16711680 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[82]))
	if H == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	t = 12
	I = H * t
	J = I - t
	aA = base.I32_div_u_s(J, t)
	if aA&1 == 0 {
		goto y
	}
	N = g
z:
	if uint32(J) < 12 {
		goto c
	}
	h = N
A:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aC {
		goto B
	}
C:
	aD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l0 == aD {
		goto D
	}
E:
	U = h + 24
	if U != g+I {
		h = U
		goto A
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aE != 0 {
		goto F
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W
	f = W
	goto a
w:
	G = F
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == aB {
		goto G
	}
H:
	N = g + 12
	goto z
G:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(K) < uint32(b) {
		goto I
	}
	L = b
J:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	goto H
I:
	L = K
	goto J
B:
	O = h + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(P) < uint32(b) {
		goto K
	}
	Q = b
L:
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	goto C
K:
	Q = P
	goto L
D:
	R = h + 16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) < uint32(b) {
		goto M
	}
	T = b
N:
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	goto E
M:
	T = S
	goto N
F:
	aY = *(*int64)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(e))) = aY
	V = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aG].(func(*base.Module, int32))(m, e)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		f = V
		goto a
	}
O:
	return 0
P:
	f = u
	goto a
d:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != -1 {
		v = au
		w = d
		goto h
	}
	goto P
i:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aa
	goto j
l:
	ae = ad
	goto m
n:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == aR {
		goto Q
	}
R:
	ak = i + 12
	goto o
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(ai) < uint32(c) {
		goto S
	}
	aj = c
T:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aj
	goto R
S:
	aj = ai
	goto T
q:
	al = j + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(am) < uint32(c) {
		goto U
	}
	an = c
V:
	*(*int32)(unsafe.Add(a, uint32(al))) = an
	goto r
U:
	an = am
	goto V
s:
	ao = j + 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(ap) < uint32(c) {
		goto W
	}
	aq = c
X:
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq
	goto t
W:
	aq = ap
	goto X
u:
	aZ = *(*int64)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(e))) = aZ
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aW].(func(*base.Module, int32))(m, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto O
	}
	f = as
	goto a
}
func Fn11629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, w, x, c, y, d, n, h, e, i, z, j, k, V, A, W int32
	var B, X, Y, C, o, D, E, F, Z, l, G, p, aa, ab, ac, ad int32
	var ae, af, H, q, I, r, J, K, ag, ah, L, ai, s, b, aj, ak int32
	var al, N, am, an, ao, ap, aq, ar, O, P, t, as, at, au, Q, f int32
	var g, av, R, aw, S, ax, ay, T, u, U, az int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = 28
	x = l3 * w
	c = v + x
	y = l2 * w
	d = v + y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch n - 46 {
	case 0, 1, 6, 63:
		goto b
	case 2, 3, 4, 5, 7, 9, 10, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78:
		l = l2
		goto d
	case 8:
		f = l2
		g = 3
		goto c
	case 11:
		goto j
	case 22:
		goto k
	case 31, 79:
		goto l
	default:
	}
	switch n - 146 {
	case 0, 16:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 17, 18, 19, 20:
		l = l2
		goto d
	case 21:
		goto m
	default:
	}
	if n != 14 {
		l = l2
		goto d
	}
b:
	return
c:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	R = av + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = R
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	S = Fn9491(m, aw, R*12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = 12
	u = S + ay*T
	U = 4
	*(*int32)(unsafe.Add(a, uint32(u-U))) = l3
	*(*int32)(unsafe.Add(a, uint32(u-8))) = f
	az = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(u-T))) = (az+l1)<<(uint(U)%32) | g + 48
	goto b
n:
	f = l2 + 1
	g = 0
	goto c
l:
	Q = 1
	f = l2 + Q
	g = Q
	goto c
j:
	f = l2 + 1
	g = 2
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l4 != 0 {
		goto o
	}
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if af != 70 {
		goto n
	}
	H = 4
	q = (l1+ac)<<(uint(H)%32) + 48
	I = c + 28
	r = c - H
q:
	J = 28
	K = I - J
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ag == 70 {
		I = K
		r = r - J
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = base.I32_div_s(K-ah, int32(28))
	if l3 != L {
		goto r
	}
s:
	s = c - 28
	b = c - 24
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if aj != 167 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ak != q {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	N = 28
	am = base.I32_div_s(d-al+N, N)
	Fn11630(m, l0, l1, 0, am, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return
d:
	G = l + 1
	p = 0
	if l4 == p {
		f = G
		g = p
		goto c
	}
	aa = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		f = G
		g = p
		goto c
	}
	goto b
k:
	if uint32(x) <= uint32(y+28) {
		k = l2
		goto g
	}
	h = d + 52
	e = 0
	i = l2 + 1
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z - 59 {
	case 0, 2, 9, 10, 53, 54, 59, 69:
		goto v
	case 1, 70, 71, 72:
		goto w
	case 3, 4, 5, 6, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		j = e
		goto e
	default:
	}
	if z != 209 {
		j = e
		goto e
	}
v:
	j = e + 1
e:
	if uint32(h+4) < uint32(c) {
		h = h + 28
		e = j
		i = i + 1
		goto u
	}
	k = i
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	A = V + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = A
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	B = Fn9491(m, W, A*12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 12
	o = B + Y*C
	D = 4
	E = 1
	F = k + E
	*(*int32)(unsafe.Add(a, uint32(o-D))) = F
	*(*int32)(unsafe.Add(a, uint32(o-8))) = l2 + E
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(o-C))) = (Z+l1)<<(uint(D)%32) + 52
	if l3 == F {
		goto b
	}
	l = k
	goto d
w:
	if e == 0 {
		k = i
		goto g
	}
	j = e - 1
	goto e
a:
	return
o:
	ad = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	goto p
r:
	Fn11630(m, l0, l1, 0, L, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = 28
	as = base.I32_div_s(d-P+t, t)
	at = base.I32_div_s(s-P, t)
	Fn11630(m, l0, l1, 0, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	if ao&6 != 0 {
		goto y
	}
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+22))))
	if aq&6 != 0 {
		goto A
	}
h:
	O = 28
	s = s - O
	b = b - O
	goto t
i:
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap == q {
		goto i
	}
	goto z
A:
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ar == q {
		goto i
	}
	goto h
	goto h
}
func Fn12804(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, n, d, A, o, Z, B, C, aa, ab, ac, ad, D, ae, af, p int32
	var ag, q, ah, ai, aj, ak, E, al, am, an, r, ao, ap, F, j, b int32
	var aq, t, ar, G, u, as, H, v, w, at, I, J, au, av, aw, ax int32
	var K, L, N, ay, az, aA, aB, aC, x, aD, O, aE, P, Q, s, R int32
	var f, S, aF, aG, e, T, aH, aI, U, y, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, g, h, k, c, aR, aS, z, aT, aU, aV, aW, aX, V, W int32
	var aY, aZ, l, X, a0, i int32
	Y = m.G0
	n = Y + -64
	m.G0 = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 1 {
		goto m
	}
	F = A
n:
	j = 0
	if F != 2 {
		i = j
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b == 0 {
		i = j
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aq != 0 {
		i = j
		goto b
	}
	t = -1
	if b == 0 {
		s = t
		goto h
	}
	if d == 0 {
		s = t
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto o
	}
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if N != 0 {
		goto q
	}
	aB = Fn12843(m, L, K, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	x = aB
r:
	if x < 0 {
		goto s
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == P {
		f = P
		goto c
	}
	if Q < 0 {
		R = -1
		goto i
	}
	s = 1
h:
	f = s
c:
	if f == 0 {
		goto t
	}
	X = f
u:
	if X != 1 {
		goto d
	}
	i = j
b:
	m.G0 = n - -64
	return i
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if Z != 1 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if B != 0 {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = Fn12638(m, o+108, aa, d, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+100))
	*(*int32)(unsafe.Add(a, uint32(D)+100)) = ac & ae
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = ap
	goto n
x:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = Fn12464(m, af, C, n, 50)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = Fn12638(m, q+108, ai, d, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(E)+100))
	*(*int32)(unsafe.Add(a, uint32(E)+100)) = aj & al
	if p == n {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[am].(func(*base.Module, int32))(m, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
v:
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != 0 {
		goto x
	}
	goto w
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	i = -1
	goto b
z:
	r = 0
	Fn12269(m, r, r, r, 1, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
y:
	if q == 0 {
		goto z
	}
	Fn12391(m, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = a0 + 1
	i = j
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	f = R
	goto c
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H != 0 {
		goto C
	}
D:
	w = 0
	Fn12931(m, b, 34, w, w, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = -1
	goto c
B:
	u = 0
	Fn12931(m, b, 34, u, u, u)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = -1
	goto c
E:
	I = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if I == 0 {
		goto F
	}
	J = Fn12841(m, I, 8899, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if J == 0 {
		s = t
		goto h
	}
	Fn12933(m, b, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
C:
	v = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if v != 0 {
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	f = 0
	goto c
q:
	ay = *(*int32)(unsafe.Add(a, uint32(N)+8))
	az = Fn12847(m, L, K, ay, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	x = az
	goto r
s:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = 0
	Fn12931(m, b, 38, aD, O, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	R = x
	goto i
t:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if S == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG != 0 {
		h = S
		goto k
	}
	if aF == 0 {
		goto d
	}
G:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+212))
	if 1 < aH {
		g = e
		goto f
	}
	if e == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aI != 0 {
		h = e
		goto k
	}
	U = e
H:
	y = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if y == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aJ == 0 {
		U = y
		goto H
	}
	g = e
f:
	if g == 0 {
		goto d
	}
	h = g
k:
	k = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c == 0 {
		l = k
		goto g
	}
	if h == 0 {
		l = k
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aR == 0 {
		l = k
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = Fn12937(m, c, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if z == 0 {
		l = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aV = Fn12944(m, c, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto I
	}
	W = k
J:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn12940(m, c, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	l = W
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = h
	X = l
	goto u
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = aQ
	goto f
l:
	aK = *(*int32)(unsafe.Add(a, uint32(T)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aK < aL {
		g = e
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 3 {
		g = e
		goto f
	}
	aN = Fn12797(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aP != 3 {
		goto G
	}
	goto K
I:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aX != 0 {
		goto L
	}
	V = 1
M:
	W = V
	goto J
L:
	V = -1
	goto M
}
func Fn12818(m *base.Module, l0 int32) {
	a := m.M
	var k, Y, Z, l, aa, n, ab, ac, o, ad, p, ae, af, q, ag, r int32
	var ah, s, t, f, u, v, ai, w, aj, ak, g, x, al, y, am, an int32
	var ao, z, A, ap, d, B, aq, ar, C, as, at, h, au, av, D, aw int32
	var ax, E, c, ay, F, G, b, az, aA, aB, aC, aD, H, aE, I, aF int32
	var J, i, e, aG, aH, aI, aJ, aK, K, aL, L, aM, aN, N, aO, aP int32
	var O, aQ, aR, P, aS, Q, aT, aU, R, aV, aW, aX, aY, S, T, aZ int32
	var a0, a1, j, a2, a3, a4, a5, U, a6, a7, V, a8, W, a9, ba, X int32
	var bb, bc, bd, be int32
	_ = as
	k = 0
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < k {
		goto j
	}
	if l0 != 0 {
		goto k
	}
l:
	be = m.G0
	m.G0 = be + 32
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l != 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if n != 0 {
		goto o
	}
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if o != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if p != 0 {
		goto s
	}
t:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if q != 0 {
		goto u
	}
v:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if r != 0 {
		goto w
	}
x:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if s != 0 {
		goto y
	}
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != 0 {
		goto A
	}
	z = 0
B:
	if z != 0 {
		goto C
	}
D:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+296))
	if a2 == a3 {
		goto E
	}
F:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if a4&2 == 0 {
		goto b
	}
	Fn12422(m, j)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if U != 0 {
		goto G
	}
H:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V != 0 {
		goto I
	}
J:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if W != 0 {
		goto K
	}
L:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if X != 0 {
		goto M
	}
c:
	bc = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[bc].(func(*base.Module, int32))(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto l
m:
	Fn12893(m, l)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
		goto n
	}
a:
	return
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ab == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto p
N:
	Fn12950(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto O
q:
	Fn13095(m, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if ae == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto t
P:
	Fn12989(m, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto Q
u:
	Fn12983(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto v
w:
	Fn13214(m, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto x
y:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if 0 < t {
		goto R
	}
	y = s
S:
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[am].(func(*base.Module, int32))(m, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto z
R:
	f = 0
	u = t
	v = k
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	w = *(*int32)(unsafe.Add(a, uint32(ai+f)))
	if w != 0 {
		goto U
	}
	g = u
V:
	x = v + 1
	if x < g {
		f = f + 4
		u = g
		v = x
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	y = al
	goto S
U:
	Fn12788(m, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	g = ak
	goto V
A:
	z = base.B2i32(ao != 4)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if A != 0 {
		goto W
	}
X:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if B == 0 {
		c = d
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if aq <= 0 {
		c = d
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if 0 < ar {
		goto Y
	}
	D = B
Z:
	aw = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[aw].(func(*base.Module, int32))(m, D)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(E)+156)) = 0
	c = E
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	ay = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ay != 0 {
		goto f
	}
	F = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if b == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if az != 0 {
		goto aa
	}
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	if aA == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, _consts[86]))
	if aB == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aC].(func(*base.Module, int32))(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I != 0 {
		goto ad
	}
ae:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e == J {
		goto h
	}
	if i == e {
		goto h
	}
	Fn12516(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Fn12476(m, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	if i != 0 {
		goto af
	}
ag:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K != 0 {
		goto ah
	}
ai:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L != 0 {
		goto aj
	}
ak:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 0 {
		goto al
	}
am:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O != 0 {
		goto an
	}
ao:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P != 0 {
		goto ap
	}
aq:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q != 0 {
		goto ar
	}
as:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R != 0 {
		goto at
	}
au:
	aW = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[aW].(func(*base.Module, int32))(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = aY
av:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T == 0 {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aZ&1 == 0 {
		goto i
	}
	Fn12661(m, T)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1 - 1
i:
	goto D
W:
	Fn12477(m, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto X
Y:
	C = d
aw:
	as = Fn12641(m, C+108)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = *(*int32)(unsafe.Add(a, uint32(h)+152))
	if 0 < au {
		C = h
		goto aw
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+160))
	D = av
	goto Z
aa:
	S = G
	goto av
ab:
	Fn12620(m, H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto ac
ad:
	Fn12627(m, I)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto ae
af:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12516(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn12476(m, i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto ag
ah:
	Fn12806(m, l0, K)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto ai
aj:
	aM = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[aM].(func(*base.Module, int32))(m, L)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto ak
al:
	aO = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[aO].(func(*base.Module, int32))(m, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto am
an:
	aQ = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[aQ].(func(*base.Module, int32))(m, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto ao
ap:
	Fn12474(m, P)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto aq
ar:
	aT = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[aT].(func(*base.Module, int32))(m, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto as
at:
	Fn12220(m, R)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto au
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto F
G:
	a6 = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[a6].(func(*base.Module, int32))(m, U)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto H
I:
	Fn12202(m, V)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto J
K:
	a9 = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[a9].(func(*base.Module, int32))(m, W)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto L
M:
	Fn12220(m, X)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12911(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, ae, i, j, D, r, af, s, E, t, u, ag, F, ah, G, g int32
	var k, ai, aj, H, ak, al, I, am, an, ao, v, ap, aq, ar, as, J int32
	var at, K, L, au, w, av, aw, N, ax, e, ay, l, O, az, P, aA int32
	var aB, aC, aD, Q, aE, x, aF, aG, n, aH, R, o, aI, aJ, aK, aL int32
	var aM, b, S, p, aN, T, y, U, aO, aP, aQ, aR, aS, V, q, aT int32
	var W, z, X, Y, aU, aV, aW, c, aX, aY, aZ, Z, aa, a0, a1, a2 int32
	var ab, a3, ac, A, a4, h, a5, B, a6, a7, C, a8, a9, ad, ba, bb int32
	var bc, d int32
	var bd int64
	_ = a8
	f = 0
	ae = m.G0
	i = ae - 16
	m.G0 = i
	j = 9028142
	Fn27800(m)
	a = m.M
	D = Fn28014(m, j, 61)
	a = m.M
	if j == D {
		goto k
	}
	r = D - j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))))
	if af != 0 {
		g = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[88]))
	if s == 0 {
		g = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E == 0 {
		g = f
		goto c
	}
	t = E
	u = s + 4
l:
	ag = Fn28025(m, j, t, r)
	a = m.M
	if ag == 0 {
		goto m
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if G != 0 {
		t = G
		u = u + 4
		goto l
	}
	g = f
c:
	k = g
o:
	Fn12462(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if aj == 0 {
		goto p
	}
q:
	if l0 == 0 {
		d = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ao != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 1000
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	v = Fn28006(m, k, i+12, 10)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	if aq != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as != 0 {
		goto f
	}
	if 0 <= v {
		goto r
	}
f:
	J = 0
	Fn12912(m, l0, J, 1065, 9313517, k, J)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = f
b:
	m.G0 = i + 16
	return d
k:
	k = 0
	goto o
s:
	g = F + 1
	goto c
m:
	F = t + r
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah == 61 {
		goto s
	}
	goto n
a:
	return 0
p:
	H = Fn12285(m, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = H
	if H == 0 {
		goto t
	}
	Fn12902(m, 8544866, 8887, 8888, 8889, 8890, 8891)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = 0
	Fn12902(m, 9212014, 8892, 8893, 8894, I, I)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(an)
t:
	goto q
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if K != 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if N != 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if R != 0 {
		b = R
		goto e
	}
	o = 0
	Fn12912(m, l0, o, 1022, 9321366, o, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = o
	goto b
r:
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = v
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	if b == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == 0 {
		goto g
	}
	p = S
w:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aN == 1 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if T != 0 {
		p = T
		goto w
	}
g:
	y = 0
y:
	if y == 0 {
		goto z
	}
	Fn12914(m, l0, y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V == 0 {
		goto h
	}
	q = V
A:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aT == 1 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if W != 0 {
		q = W
		goto A
	}
h:
	z = 0
C:
	if z == 0 {
		goto D
	}
	c = Fn12915(m, l0, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aa != 0 {
		goto F
	}
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < a1 {
		goto H
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a4 == 20 {
		C = A
		goto j
	}
	h = Fn12917(m, l0, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 20
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a7
	C = h
j:
	a8 = Fn12918(m, l0, C)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
i:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bd
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bc != 1 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	d = c
	goto b
u:
	L = Fn12913(m, l0, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L != 0 {
		b = L
		goto e
	}
	w = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn12912(m, l0, w, 1065, 9313401, av, w)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = w
	goto b
J:
	aJ = Fn12689(m, 8609415)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = aJ
	aL = Fn12689(m, 8609415)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	b = x
	goto e
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = Fn12423(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto K
	}
	if l != 0 {
		goto L
	}
M:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if Q != 0 {
		goto N
	}
O:
	x = Fn12387(m, e, N, ax, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn12422(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if x != 0 {
		goto J
	}
P:
	n = 0
	Fn12912(m, l0, n, 1065, 9309408, n, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = n
	goto b
K:
	O = 0
	if l == O {
		goto Q
	}
	P = O
R:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, l, P, aB, 18, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto P
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = az
	goto R
L:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto S
	}
T:
	goto M
S:
	*(*int32)(unsafe.Add(a, uint32(e)+500)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+496)) = l
	goto T
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if e != 0 {
		goto U
	}
V:
	goto O
U:
	*(*int32)(unsafe.Add(a, uint32(e)+508)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+504)) = Q
	goto V
x:
	y = p
	goto y
z:
	U = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn12912(m, l0, b, 1022, 9302421, aO, U)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn12484(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	d = U
	goto b
B:
	z = q
	goto C
D:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if X != 0 {
		goto W
	}
	Y = 8556082
X:
	Fn12912(m, l0, b, 1022, 9302421, Y, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn12484(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	d = 0
	goto b
W:
	Y = X
	goto X
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn12484(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Z
	d = Z
	goto b
F:
	Fn12300(m, aa, 8896, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto G
H:
	Fn12893(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ab
	Fn12484(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d = ab
	goto b
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = a6
	goto j
}
func Fn13565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, S, T, e, U, V, j, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, p, ag, q, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var r, at, s, au, av, t, aw, u, v, ax, w, x, y, z, A, B int32
	var k, C, D, ay, E, F, G, l, h, f, az, n, H, I, J, K int32
	var L, N, O, aA, P, Q, R, o, i, g, aB, aC, aD, aE, aF, c int32
	var b, aG int32
	d = 0
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < d {
		goto k
	}
	if l1 != 92 {
		goto h
	}
	if l2 != 1 {
		goto h
	}
	e = 0
	U = Fn13700(m, l0, e, e, e, e, e, e, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	b = U
a:
	aG = m.G0
	m.G0 = aG + 32
	return b
k:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l0 == 0 {
		goto l
	}
	switch l1 - 16 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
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
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 17:
		goto z
	case 24:
		goto A
	case 25:
		goto B
	case 26:
		goto C
	case 27:
		goto D
	case 28:
		goto E
	case 29:
		goto F
	case 34:
		goto G
	case 35:
		goto H
	case 36:
		goto I
	case 62:
		goto J
	case 83:
		goto K
	case 84:
		goto L
	case 107:
		goto M
	case 108:
		goto N
	case 109:
		goto O
	case 110:
		goto P
	case 114:
		goto Q
	case 115:
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	c = aE
b:
	b = c
	goto a
e:
	return 0
l:
	switch l1 - 98 {
	case 0, 4:
	default:
		c = d
		goto b
	}
	j = 0
	W = Fn13728(m, j, j, l3, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	b = W
	goto a
R:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	b = aB
	goto a
N:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	H = 0
	I = -256
	J = 65024
	K = base.B2i32(n != 256) & base.B2i32(n&I != J)
	L = base.B2i32(n != H) & K
	if l2&I == J {
		goto S
	}
	N = (K ^ 1) & base.B2i32(l2 != H)
T:
	if l2 == 256 {
		goto U
	}
	O = N
V:
	if O != 0 {
		c = d
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aA)))
	Q = 0
	if l2 == Q {
		goto W
	}
	R = l2 - 769
	if uint32(l2-65277) < 3 {
		goto i
	}
	if uint32(R) < 4 {
		goto i
	}
	if l2 != 256 {
		g = Q
		goto c
	}
i:
	o = 1
	if P != 131071 {
		goto X
	}
	if uint32(l2-65277) < 3 {
		i = l2
		goto f
	}
	if l2 != 256 {
		g = o
		goto c
	}
	i = l2
f:
	*(*int32)(unsafe.Add(a, uint32(l0+208))) = i
	g = 1
c:
	b = base.B2i32(g != 0)
	goto a
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	b = az
	goto a
M:
	x = -256
	y = 65024
	z = base.B2i32(l2 != 256) & base.B2i32(l2&x != y)
	A = 0
	B = z & base.B2i32(l2 != A)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if k&x == y {
		goto Y
	}
	C = (z ^ -1) & base.B2i32(k != A)
Z:
	if k == 256 {
		goto aa
	}
	D = C
ab:
	if D != 0 {
		c = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ay)))
	F = 0
	if l2 == F {
		goto ac
	}
	G = l2 - 769
	if uint32(l2-65277) < 3 {
		goto j
	}
	if uint32(G) < 4 {
		goto j
	}
	if l2 != 256 {
		f = F
		goto d
	}
j:
	l = 1
	if E != 131071 {
		goto ad
	}
	if uint32(l2-65277) < 3 {
		h = l2
		goto g
	}
	if l2 != 256 {
		f = l
		goto d
	}
	h = l2
g:
	*(*int32)(unsafe.Add(a, uint32(l0+204))) = h
	f = 1
d:
	b = base.B2i32(f != 0)
	goto a
L:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = ax & (l2 ^ -1)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = w
	b = w
	goto a
K:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = aw | l2
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u
	b = u
	goto a
P:
	if uint32(l2-33) < 4294967264 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = l2
	b = 1
	goto a
O:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if uint32(av) <= uint32(l2-1) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = l2
	b = 1
	goto a
I:
	if uint32(l2-16385) < 4294951423 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = l2
	au = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if uint32(au) <= uint32(l2) {
		c = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = l2
	b = 1
	goto a
J:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	s = at & (l2 ^ -1)
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = s
	b = s
	goto a
z:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	r = as | l2
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = r
	b = r
	goto a
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = ar
	goto a
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = aq
	goto a
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = ap
	goto a
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b = ao
	goto a
u:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = an
	goto a
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = am
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b = al
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = ak
	goto a
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b = aj
	goto a
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b = ai
	goto a
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = ah
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto ah
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+52))
	q = ag
ai:
	b = q
	goto a
F:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = af
	goto a
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	b = ae
	goto a
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = ad
	goto a
C:
	if l2 < 0 {
		c = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	b = ac
	goto a
H:
	if l2 < 0 {
		c = d
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = l2
	b = ab
	goto a
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	b = aa
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l3
	b = 1
	goto a
B:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l2
	b = Z
	goto a
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	b = Y
	goto a
ah:
	q = 0
	goto ai
ag:
	b = 0
	goto a
af:
	b = 0
	goto a
ae:
	b = 0
	goto a
Y:
	C = B
	goto Z
aa:
	D = B
	goto ab
ac:
	h = 0
	goto g
ad:
	if E != 65536 {
		f = l
		goto d
	}
	if uint32(G) < 4 {
		h = l2
		goto g
	}
	f = l
	goto d
S:
	N = L
	goto T
U:
	O = L
	goto V
W:
	i = 0
	goto f
X:
	if P != 65536 {
		g = o
		goto c
	}
	if uint32(R) < 4 {
		i = l2
		goto f
	}
	g = o
	goto c
}
func Fn13698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, ap, v, aq, h, B, ar, as, at, F, G, H, w, au, I, av int32
	var aw, J, ax, ay, az, o, p, aA, aB, q, r, K, aC, aD, L, aE int32
	var aF, aG, f, g, i, j, b, C, s, N, D, e, aH, O, P, Q int32
	var aI, R, x, aJ, S, T, aK, aL, U, c, aM, aN, aO, aP, aQ, V int32
	var t, aR, E, aS, aT, W, aU, X, y, aV, Y, aW, aX, aY, Z, k int32
	var u, z, aZ, a0, a1, aa, ab, ac, ad, ae, af, A, a2, a3, a4, ag int32
	var ah, ai, aj, ak, al, d, am, an, ao, l int32
	n = 0
	ap = m.G0
	v = ap - 16
	m.G0 = v
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aq == n {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != -2 {
		w = l1
		goto f
	}
	B = 0
	if l2 == B {
		w = B
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	if as&3 == 0 {
		w = B
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	F = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if F == 50380844 {
		goto j
	}
	G = 0
k:
	if F == 50380843 {
		goto l
	}
	H = G
m:
	l = H
b:
	m.G0 = v + 16
	return l & 65535
i:
	l = n
	goto b
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if au&64 != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2164))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	K = 23323624
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+18)))
	switch aD&3 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		f = q
		g = 2
		i = r
		j = K
		goto c
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if L == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	f = q
	g = aG
	i = r
	j = L
c:
	if f != 0 {
		goto r
	}
	an = n
s:
	if w == -1 {
		goto t
	}
	ao = 0
u:
	l = ao
	goto b
j:
	G = 24
	goto k
l:
	H = 23
	goto m
n:
	I = 23323624
	av = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av)+18)))
	switch aw&3 - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		o = 2
		p = I
		goto e
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if J == 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	o = az
	p = J
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2164))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	f = o
	g = aA
	i = p
	j = aB
	goto c
w:
	o = 1
	p = 23323626
	goto e
v:
	o = 1
	p = I
	goto e
x:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+396))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+400))
	o = ax
	p = ay
	goto e
p:
	f = q
	g = 1
	i = r
	j = 23323626
	goto c
o:
	f = q
	g = 1
	i = r
	j = K
	goto c
q:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+396))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+400))
	f = q
	g = aE
	i = r
	j = aF
	goto c
r:
	b = n
	C = n
y:
	if g == 0 {
		d = b
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(i+C<<1))))
	N = g
	D = j
z:
	e = s & 65535
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if e != aH {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+980))
	if Q == 0 {
		d = b
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(P)+976))
	R = Q
	x = aI + 12
D:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(x+4))))
	if e != aJ {
		goto E
	}
	T = 8
	aK = s<<(uint(T)%32) | int32(uint32(e)>>(uint(T)%32))
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	U = 0
	if e == U {
		E = U
		goto h
	}
	c = 0
F:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))))
	if aM == e {
		goto G
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))))
	if aN == e {
		goto H
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))))
	if aO == e {
		goto I
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	if aP == e {
		goto J
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	if aQ == e {
		goto K
	}
	V = c + 40
	if V != 360 {
		c = V
		goto F
	}
	E = 0
h:
	aS = Fn13489(m, l0, 131077, aL, E, v+14)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto L
	}
	if aS == 0 {
		d = b
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+980))
	if W == 0 {
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+976))
	X = W
	y = aU + 24
N:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(y-8))))
	if aV == e {
		goto O
	}
	Y = X - 1
	if Y != 0 {
		X = Y
		y = y + 40
		goto N
	}
	l = 0
	goto b
P:
	an = d
	goto s
a:
	am = C + 1
	if am != f {
		b = d
		C = am
		goto y
	}
	goto P
A:
	O = N - 1
	if O != 0 {
		N = O
		D = D + 2
		goto z
	}
	d = b
	goto a
B:
	if s&65280 != 256 {
		d = b
		goto a
	}
	goto g
C:
	if s&65280 != 256 {
		goto g
	}
	d = b
	goto a
E:
	S = R - 1
	if S != 0 {
		R = S
		x = x + 40
		goto D
	}
	d = b
	goto a
d:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	E = aR
	goto h
H:
	t = c + 23323720
	goto d
I:
	t = c + 23323728
	goto d
J:
	t = c + 23323736
	goto d
K:
	t = c + 23323744
	goto d
G:
	t = c + 23323712
	goto d
L:
	return 0
M:
	l = 0
	goto b
O:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+116))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+40))
	Z = y + aY&8
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k == -1 {
		d = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	if u != 0 {
		goto Q
	}
R:
	if k != 0 {
		goto S
	}
T:
	if w == b {
		l = s
		goto b
	}
	d = b + 1
	goto a
Q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z != u {
		goto U
	}
	ae = 0
V:
	af = ae
W:
	if af < 0 {
		d = b
		goto a
	}
	goto R
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+116))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+40)))
	if a1&8 == 0 {
		goto X
	}
	if z == 256 {
		goto Y
	}
	ab = z
Z:
	if u == 256 {
		goto aa
	}
	ac = u
ab:
	if ac < ab {
		goto ac
	}
	ad = 1
ad:
	ae = ad
	goto V
X:
	if z < u {
		goto ae
	}
	aa = 1
af:
	af = aa
	goto W
ae:
	aa = -1
	goto af
Y:
	ab = 65280
	goto Z
aa:
	ac = 65280
	goto ab
ac:
	ad = -1
	goto ad
S:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A != k {
		goto ag
	}
	ak = 0
ah:
	al = ak
ai:
	if 0 < al {
		d = b
		goto a
	}
	goto T
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+116))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+40)))
	if a4&8 == 0 {
		goto aj
	}
	if A == 256 {
		goto ak
	}
	ah = A
al:
	if k == 256 {
		goto am
	}
	ai = k
an:
	if ai < ah {
		goto ao
	}
	aj = 1
ap:
	ak = aj
	goto ah
aj:
	if A < k {
		goto aq
	}
	ag = 1
ar:
	al = ag
	goto ai
aq:
	ag = -1
	goto ar
ak:
	ah = 65280
	goto al
am:
	ai = 65280
	goto an
ao:
	aj = -1
	goto ap
t:
	ao = an
	goto u
}
func Fn13718(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, k, as, at, au, t, F, G, av, H, aw, I, l, ax, J int32
	var ay, K, az, L, aA, aB, b, c, N, aC, p, q, n, O, u, v int32
	var r, P, f, Q, R, aD, aE, o, S, aF, T, aG, aH, aI, aJ, w int32
	var U, aK, V, d, W, x, aL, X, Y, g, s, e, Z, aa, aM, aN int32
	var j, ab, aO, ac, aP, aQ, aR, aS, y, ad, aT, ae, h, i, af, z int32
	var ag, ah, ai, aj, A, ak, aU, al, B, am, aV, aW, an, aX, ao, aY int32
	var ap, aq, aZ, a0, C, ar, a1 int32
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	Fn15908(m, at, 8989007, 3635)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))) = 0
	t = as & 196608
	F = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if G == 0 {
		goto e
	}
	if t != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+48))
	b = G
	c = av
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	p = aC&64 | t
	if p != 0 {
		goto l
	}
	q = N
m:
	if q == 0 {
		goto h
	}
	if p != 0 {
		goto n
	}
	n = c
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if p != 0 {
		goto p
	}
	u = b
q:
	if p != 0 {
		goto r
	}
	v = O
s:
	r = v
	P = 0
	f = D
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+960))
	if R == 0 {
		d = f
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+968))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	o = aD
	S = R
u:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(o+8))))
	if aE != aF {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o+36)))
	if aG == 0 {
		d = f
		goto b
	}
	aH = Fn13708(m, l0, 327692, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	if n == 0 {
		d = f
		goto b
	}
	if aH == 0 {
		d = f
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	w = u
	U = n
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aK == aJ {
		goto x
	}
	V = U - 1
	if V != 0 {
		w = w + 2
		U = V
		goto w
	}
	d = f
b:
	W = P + 1
	if W != q {
		r = r + 2
		P = W
		f = d
		goto t
	}
	if d == 0 {
		goto h
	}
	x = Fn15810(m, d, 4, 8989007, 3660)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	if x == 0 {
		goto y
	}
	X = 0
	Y = X
	g = X
	s = v
	e = x
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+960))
	if aa == 0 {
		h = g
		i = e
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Z)+968))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	j = aM
	ab = aa
A:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(j+8))))
	if aN != aO {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if aP == 0 {
		h = g
		i = e
		goto c
	}
	aQ = Fn13708(m, l0, 327692, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	if n == 0 {
		h = g
		i = e
		goto c
	}
	if aQ == 0 {
		h = g
		i = e
		goto c
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	y = u
	ad = n
C:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aT == aS {
		goto D
	}
	ae = ad - 1
	if ae != 0 {
		y = y + 2
		ad = ae
		goto C
	}
	h = g
	i = e
c:
	af = Y + 1
	if af != q {
		Y = af
		g = h
		s = s + 2
		e = i
		goto z
	}
	z = h
	ag = x
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if ah == 0 {
		goto i
	}
	ai = ah << 2
	if ai == 0 {
		goto i
	}
	base.MemoryFill(m, E, int32(0), ai)
i:
	if z == 0 {
		goto F
	}
	aj = 0
	A = aj
	ak = aj
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	al = *(*int32)(unsafe.Add(a, uint32(aU+A)))
	B = *(*int32)(unsafe.Add(a, uint32(al)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(am)+116))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+40)))
	if aW&8 != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an < 772 {
		goto f
	}
	if an == 65536 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if aX == 6 {
		goto g
	}
f:
	ao = E + B<<2
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aY != 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 8 < uint32(B) {
		goto H
	}
	aq = Fn13492(m, B, ap)
	a = m.M
	if aq == 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)+1012))
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	C = base.B2i32(aZ&a0 != 0)
j:
	if C != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 258
g:
	ar = ak + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if uint32(ar) < uint32(a1) {
		A = A + 4
		ak = ar
		goto G
	}
	return 1
d:
	return 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if H == 0 {
		goto J
	}
	if t == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(k)+40))
		b = H
		c = aw
		goto a
	}
J:
	I = 23323700
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l)+18)))
	switch ax&3 - 1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		b = I
		c = 2
		goto a
	default:
	}
	if F != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if J == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)+48))
	b = J
	c = ay
	goto a
L:
	b = 23323702
	c = 1
	goto a
K:
	b = I
	c = 1
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		aA = *(*int32)(unsafe.Add(a, uint32(L)+964))
		aB = *(*int32)(unsafe.Add(a, uint32(L)+972))
		b = aB
		c = aA
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+40))
	b = K
	c = az
	goto a
h:
	z = 0
	ag = D
	goto E
l:
	q = c
	goto m
n:
	n = N
	goto o
p:
	u = O
	goto q
r:
	v = b
	goto s
v:
	T = S - 1
	if T != 0 {
		o = o + 60
		S = T
		goto u
	}
	d = f
	goto b
x:
	d = f + 1
	goto b
y:
	return 0
B:
	ac = ab - 1
	if ac != 0 {
		j = j + 60
		ab = ac
		goto A
	}
	h = g
	i = e
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	h = g + 1
	i = e + 4
	goto c
F:
	return 1
H:
	C = 0
	goto j
I:
	C = 1
	goto j
}
func Fn14037(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, ao, ap, aq, E, F, w, G, k, f, x, g, l, y, H int32
	var z, ar, I, as, J, at, K, L, N, O, P, d, n, h, o, Q int32
	var au, av, R, aw, b, i, ax, ay, az, aA, S, T, U, aB, aC, aD int32
	var A, B, aE, aF, aG, aH, V, aI, aJ, aK, W, X, Y, c, aL, Z int32
	var C, j, p, aM, aN, aO, q, aP, aQ, aR, D, aa, e, r, ab, ac int32
	var ad, aS, ae, aT, aU, aV, aW, aX, af, aY, ag, aZ, ah, a0, a1, ai int32
	var aj, a2, ak, a3, al, a4, a5, a6, am, an int32
	var s, t int64
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = Fn13423(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto m
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2075)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+2068)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+2060)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+2052)) = s
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(aq)))
	if E == 65536 {
		goto n
	}
	if E != 131071 {
		goto o
	}
	w = 23328560
p:
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G != 0 {
		goto q
	}
r:
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8988631, 156, 8842650)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = 0
	Fn13998(m, l0, 70, 191, R, R)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		return 0
	}
a:
	return 0
m:
	return 0
j:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+876))
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+116))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+40))
	S = aA & 8
	if S != 0 {
		goto s
	}
	T = 770
t:
	if b == T {
		goto e
	}
	if S == 0 {
		goto u
	}
	if b == 256 {
		goto e
	}
	if b < 65280 {
		goto v
	}
e:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8988631, 169, 8842650)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn13998(m, l0, 40, 297, 8520568, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 0
n:
	w = 23328496
	goto p
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = F
	i = F
	goto j
q:
	k = w + 12
	f = u
	x = G
	g = u
	l = u
	y = 1
w:
	H = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if H == 0 {
		goto x
	}
	z = m.T0[H].(func(*base.Module) int32)(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = Fn14038(m, l0, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = 0
	if base.B2i32(g == J)&base.B2i32(y == 1) == J {
		goto y
	}
	if I != 0 {
		d = f
		n = x
		h = l
		o = 1
		goto f
	}
	K = x
z:
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	N = L
	O = K
	P = L
A:
	d = N
	n = O
	h = P
	o = 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != 0 {
		k = k + 12
		f = d
		x = Q
		g = n
		l = h
		y = o
		goto w
	}
	if d != 0 {
		b = d
		i = h
		goto j
	}
	goto r
x:
	d = f
	n = 0
	h = l
	o = 1
	goto f
y:
	if I != 0 {
		d = f
		n = g
		h = l
		o = 1
		goto f
	}
	if y == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(z)))
		N = f
		O = g
		P = at
		goto A
	}
	K = g
	goto z
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aJ != 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if a0 != 0 {
		goto C
	}
	aj = 68
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	ak = aj + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+284)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+276)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+268)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+260)) = t
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = al
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+116))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+40)))
	if a6&8 != 0 {
		goto E
	}
	an = 1
F:
	return an
g:
	aE = Fn13537(m, l0, 123, B, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8988631, 186, 8842650)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	V = 0
	Fn13998(m, l0, 40, 786691, V, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return 0
v:
	A = 65277
	if i == A {
		goto b
	}
	if i == 256 {
		B = A
		goto g
	}
	if i < 65278 {
		goto b
	}
	B = A
	goto g
s:
	T = 65279
	goto t
u:
	if b < 770 {
		goto e
	}
	U = 771
	if i < U {
		B = U
		goto g
	}
	goto b
B:
	if l0 == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	if W != 0 {
		c = W
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y != 0 {
		c = Y
		goto k
	}
h:
	c = 0
k:
	if c == 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aL
H:
	if 0 < Z {
		goto I
	}
J:
	Fn15026(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15027(m, 8988631, 217, 8842650)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn13998(m, l0, 40, 181, 8670636, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return 0
c:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aW != 0 {
		goto K
	}
L:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	aY = *(*int32)(unsafe.Add(a, uint32(af)+80))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(af)+80)) = aY + ag
	return ag
G:
	Z = -1
	goto H
I:
	if b == 256 {
		goto M
	}
	C = b
N:
	j = 0
O:
	p = 0
	if c == p {
		q = p
		goto i
	}
	if j < 0 {
		q = p
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= j {
		q = p
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+j<<2)))
	q = aO
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+116))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	D = aR & 8
	aa = q + D
	e = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	r = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if r != b {
		goto P
	}
	if e == b {
		goto c
	}
	if D != 0 {
		goto l
	}
	if b < e {
		goto c
	}
d:
	ad = j + 1
	if c == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aS
R:
	if ad < ae {
		j = ad
		goto O
	}
	goto J
M:
	C = 65280
	goto N
l:
	if e == 256 {
		goto S
	}
	ac = e
T:
	if ac < C {
		goto c
	}
	goto d
P:
	if D == 0 {
		goto U
	}
	if r == 256 {
		goto V
	}
	ab = r
W:
	if ab < C {
		goto d
	}
	if e == b {
		goto c
	}
	goto l
U:
	if b < r {
		goto d
	}
	if e < b {
		goto d
	}
	goto c
V:
	ab = 65280
	goto W
S:
	ac = 65280
	goto T
Q:
	ae = -1
	goto R
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+84))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = aZ + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = 0
	return ah
K:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if aX != 0 {
		goto X
	}
	goto L
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if a1 != 0 {
		goto Y
	}
	ai = 68
Z:
	aj = ai
	goto D
Y:
	ai = 72
	goto Z
E:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = am
	an = am
	goto F
}
func Fn14939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, aj, ak, al, n, am, b, C, an, g, ao, o, ap, c, aq, p int32
	var D, E, ar, F, as, at, au, av, aw, ax, ay, az, G, aA, H, aB int32
	var aC, aD, aE, i, I, J, aF, aG, aH, K, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, L, aQ, aR, aS, aT, N, q, aU, aV, aW, aX, aY, aZ, a0 int32
	var O, a1, a2, P, a3, a4, a5, a6, a7, a8, j, Q, r, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, R int32
	var br, bs, bt, bu, bv, bw, bx, s, S, h, by, bz, bA, bB, bC, bD int32
	var bE, T, bF, bG, bH, bI, bJ, bK, bL, bM, bN, U, bO, bP, bQ, bR int32
	var V, bS, W, bT, bU, bV, bW, X, e, f, Y, bX, Z, t, bY, k int32
	var aa, l, u, v, ab, ac, bZ, b0, w, x, y, ad, b1, b2, z, b3 int32
	var b4, ae, af, b5, ag, A, ah, b6, ai, b7, B, b8 int32
	d = 0
	aj = m.G0
	m.G0 = aj - 32
	ak = m.G0
	if ak < d {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	if l3 != 0 {
		b = l3
		C = d
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = Fn14379(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if n != 0 {
		b = n
		C = n
		goto c
	}
	B = 0
d:
	b8 = m.G0
	m.G0 = b8 + 32
	return B
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	B = 1
	goto d
c:
	Fn14384(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = Fn14386(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = Fn14386(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
	c = Fn15810(m, l1, 4, 8982627, 1229)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	p = c
	D = l1
n:
	E = Fn14407(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if E == 0 {
		e = c
		f = d
		goto b
	}
	F = D - 1
	if F != 0 {
		p = p + 4
		D = F
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if base.B2i32(au == 0) == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+152))
	if H != 0 {
		goto p
	}
	aD = Fn14415(m, G, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		e = c
		f = d
		goto b
	}
e:
	if l1 != 1 {
		goto q
	}
r:
	q = l1 - 1
	aU = *(*int32)(unsafe.Add(a, uint32(c+q<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+140))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, aU, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(a2)+144))
	if P != 0 {
		goto t
	}
u:
	if q != 0 {
		goto v
	}
w:
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if base.B2i32(bt == 0) == 0 {
		goto x
	}
y:
	s = l2
	S = l1
z:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	by = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if base.B2i32(bz == 0) == 0 {
		goto A
	}
B:
	X = S - 1
	if X != 0 {
		s = s + 4
		S = X
		goto z
	}
	e = c
	f = 1
b:
	if b != 0 {
		goto C
	}
f:
	Fn14383(m, C)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if e != 0 {
		goto D
	}
E:
	B = f
	goto d
a:
	return 0
l:
	e = d
	f = d
	goto b
m:
	e = 0
	f = d
	goto b
o:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = Fn14411(m, av, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto e
	}
	e = c
	f = d
	goto b
p:
	aB = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, G, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto e
	}
	e = c
	f = d
	goto b
q:
	i = 0
	I = l1 - 1
F:
	J = i + (l2 + 4)
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if base.B2i32(aH == 0) == 0 {
		goto G
	}
	L = i + c
	aQ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	aS = Fn14411(m, aQ, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		e = c
		f = d
		goto b
	}
H:
	N = I - 1
	if N != 0 {
		i = i + 4
		I = N
		goto F
	}
	goto r
G:
	K = i + c
	aI = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aI, aJ, aL, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto H
	}
	e = c
	f = d
	goto b
s:
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8982627, 1273, 8819496)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 16, 524291, O, O)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	e = c
	f = d
	goto b
t:
	a3 = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, g, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		e = c
		f = d
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+144))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, g, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		e = c
		f = d
		goto b
	}
	goto u
v:
	j = l1 << 2
	Q = q
I:
	r = j + (l2 - 4)
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if base.B2i32(bb == 0) == 0 {
		goto J
	}
K:
	R = Q - 1
	if R != 0 {
		j = j - 4
		Q = R
		goto I
	}
	goto w
J:
	bc = *(*int32)(unsafe.Add(a, uint32(j+c-8)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, o, bc, g, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		e = c
		f = d
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, g, bi, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		e = c
		f = d
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	bp = Fn14411(m, bo, o)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		e = c
		f = d
		goto b
	}
	goto K
x:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	bw = Fn14411(m, bv, g)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		e = c
		f = d
		goto b
	}
	goto y
A:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+132))
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, bA, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		e = c
		f = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, T, T, g, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		e = c
		f = d
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, g, bJ, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		e = c
		f = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, U, U, g, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		e = c
		f = d
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(bS)+152))
	if W != 0 {
		goto L
	}
	bV = Fn14415(m, V, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		e = c
		f = d
		goto b
	}
M:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 1
	goto B
L:
	bT = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l0, V, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto M
	}
	e = c
	f = d
	goto b
C:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y != 0 {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = bX - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(bY+Z<<2)))
	if uint32(t) <= uint32(k) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = t - k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa - l
	u = 1
	v = (aa - u) & 15
	if l&u == 0 {
		w = l
		x = v
		goto h
	}
	ab = 1
	ac = l - ab
	if v != 0 {
		w = ac
		x = v - ab
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	w = ac
	x = 15
h:
	if t == k+u {
		goto g
	}
	y = x
	ad = w
O:
	if y == 0 {
		goto P
	}
	z = y - 1
Q:
	if z != 0 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	ae = 15
S:
	af = ad - 2
	if af != 0 {
		y = ae
		ad = af
		goto O
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y - 1
	goto f
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	z = 15
	goto Q
R:
	ae = z - 1
	goto S
D:
	ag = l1
	A = e
T:
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if ah != 0 {
		goto U
	}
i:
	Fn15908(m, e, 8982627, 1357)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto E
U:
	Fn14404(m, ah)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ai = ag - 1
	if ai != 0 {
		ag = ai
		A = A + 4
		goto T
	}
	goto i
	goto i
}
func Fn15127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, S, t, k, l, T, U, n, V, W, X, Y, h, Z, u int32
	var aa, ab, v, w, i, ac, f, ad, x, y, ae, af, ag, ah, ai, aj int32
	var ak, al, o, am, d, e, an, ao, ap, z, A, aq, ar, as, at, au int32
	var av, aw, B, ax, C, D, ay, az, aA, p, aB, E, F, G, aC, aD int32
	var aE, aF, aG, j, H, I, aH, aI, aJ, J, aK, aL, aM, aN, q, aO int32
	var aP, aQ, aR, K, aS, aT, L, aU, aV, N, O, aW, aX, aY, P, aZ int32
	var a0, a1, a2, r, a3, a4, a5, a6, Q, a7, a8, R, a9, ba, c int32
	var g int64
	_ = X
	s = m.G0
	b = s + -64
	m.G0 = b
	if l4 == -1 {
		goto j
	}
	t = base.B2i32(l4 != 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	k = t
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto l
	}
	if l != 0 {
		goto m
	}
n:
	h = l1
o:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if Z != 0 {
		d = h
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != 0 {
		goto p
	}
	v = 9082591
q:
	w = 0
	i = Fn15147(m, w, 2, v, 9357320, 9815, 9816, 9817)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i == 0 {
		c = w
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if f == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ad != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+40))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x - y
	if y < x {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Fn15908(m, ae, 8987827, 1569)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+36))
	Fn16042(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15908(m, f, 8987827, 1572)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aj != 0 {
		d = i
		goto e
	}
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8987827, 127, 8717167)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 6, 134, o, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = o
b:
	m.G0 = b - -64
	return c
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = S
	goto k
l:
	if l != 0 {
		h = l
		goto o
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8987827, 90, 8717167)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 131, n, n)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		c = n
		goto b
	}
a:
	return 0
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	X = Fn15123(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto n
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e != d {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	av = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if av != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+44))
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if B == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B)+108))
	C = ax
u:
	D = m.T0[aw].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = D
	if D != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8987827, 151, 8717167)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 6, 134, p, p)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = p
	goto b
p:
	aa = Fn16136(m, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = aa
	goto q
r:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if an == 0 {
		goto v
	}
w:
	if e == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ap != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z - A
	if A < z {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn15908(m, aq, 8987827, 1569)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+36))
	Fn16042(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15908(m, e, 8987827, 1572)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = d
	goto s
v:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ao + 1
	goto w
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if E&256 == 0 {
		goto g
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = E
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8765137
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aF = Fn15490(m, aD, aE, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		c = F
		goto b
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if N == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l2 != 0 {
		goto B
	}
	Q = 0
C:
	if l3 != 0 {
		goto D
	}
	R = 0
E:
	a9 = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a4, l2, Q, l3, R, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = a9
	goto b
t:
	C = 0
	goto u
x:
	aC = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if aC == 0 {
		goto g
	}
	goto y
z:
	H = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if H == 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l2 != 0 {
		goto G
	}
	K = 0
H:
	if l3 != 0 {
		goto I
	}
	L = 0
J:
	aU = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aP, l2, K, l3, L, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = aU
	goto b
F:
	if l2 != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if I == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l3 != 0 {
		goto K
	}
	J = 0
L:
	aK = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aH, 0, l3, J, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = aK
	goto b
h:
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8987827, 217, 8717167)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 6, 134, q, q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = q
	goto b
K:
	aI = Fn15166(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	J = aI
	goto L
G:
	aQ = Fn15174(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	K = aQ
	goto H
I:
	aS = Fn15166(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	L = aS
	goto J
A:
	if l2 != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if O == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l3 != 0 {
		goto M
	}
	P = 0
N:
	aZ = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aW, 0, l3, P, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = aZ
	goto b
i:
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8987827, 243, 8717167)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 6, 134, r, r)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = r
	goto b
M:
	aX = Fn15166(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	P = aX
	goto N
B:
	a5 = Fn15174(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Q = a5
	goto C
D:
	a7 = Fn15166(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	R = a7
	goto E
}
func Fn16195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, L, c, j, d, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, w, x, aa, y, ab, b, ac, ad, ae, af, k, z, ag, ah int32
	var A, ai, l, n, o, aj, B, ak, al, C, p, am, an, q, D, ao int32
	var ap, E, aq, r, s, t, ar, F, as, at, G, u, au, av, aw, H int32
	var ax, ay, az, v, aA, aB, aC, aD, aE, aF, aG, aH, I, J, g, aI int32
	var aJ, K, aK, aL, aM, i, f, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, e int32
	h = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	j = l7 & 1
	d = h
c:
	if j != 0 {
		goto h
	}
	Fn15908(m, d, 8988655, 251)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15908(m, U, 8988655, 252)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn15908(m, W, 8988655, 253)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
i:
	Y = Fn16196(m, l4, c+24, c+20, c+16, c+12, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = Fn28015(m, b, l3)
	a = m.M
	if ac == 0 {
		goto b
	}
	ad = Fn28015(m, l3, 9012102)
	a = m.M
	if ad == 0 {
		goto k
	}
	an = Fn28015(m, l3, 9041765)
	a = m.M
	if an == 0 {
		goto l
	}
	av = Fn28015(m, b, 9041712)
	a = m.M
	if av == 0 {
		goto m
	}
n:
	H = Fn28015(m, b, 9106750)
	a = m.M
	if H == 0 {
		goto o
	}
p:
	ay = Fn28015(m, b, 9021195)
	a = m.M
	if ay == 0 {
		goto q
	}
r:
	v = Fn28015(m, b, 9106755)
	a = m.M
	if v == 0 {
		goto s
	}
t:
	if H == 0 {
		goto u
	}
v:
	if v == 0 {
		goto w
	}
x:
	aD = Fn28015(m, b, 9134148)
	a = m.M
	if aD == 0 {
		goto y
	}
z:
	if v == 0 {
		goto A
	}
B:
	aG = Fn28015(m, b, 9166283)
	a = m.M
	if aG != 0 {
		d = b
		goto c
	}
	aH = Fn28015(m, l3, 9044332)
	a = m.M
	if aH != 0 {
		d = b
		goto c
	}
b:
	I = 1
	J = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = Fn16197(m, g, c+28)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		i = I
		f = J
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = Fn16198(m, c+28, K, c+12, l5, l6)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		i = I
		f = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	if l2 != 0 {
		goto C
	}
	i = 0
	f = 1
e:
	if j == 0 {
		goto D
	}
	Fn15915(m, b, 0, 8988655, 275)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15915(m, g, 0, 8988655, 276)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15915(m, aP, aQ, 8988655, 278)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = f
d:
	m.G0 = c + 48
	return e
h:
	Fn15915(m, d, 0, 8988655, 251)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15915(m, O, 0, 8988655, 252)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15915(m, Q, R, 8988655, 253)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto i
	}
a:
	return 0
j:
	w = 0
	x = Fn15018(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x < 0 {
		goto E
	}
	y = 8388607
F:
	if y&x != 108 {
		e = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 9298170
	Fn15024(m, 2, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = w
	goto d
E:
	y = 2147483647
	goto F
k:
	ae = Fn28015(m, b, 9012159)
	a = m.M
	if ae == 0 {
		goto b
	}
	af = Fn28015(m, b, 9012442)
	a = m.M
	if af == 0 {
		goto b
	}
	k = Fn28022(m, b)
	a = m.M
	if k < 13 {
		d = b
		goto c
	}
	z = b + k
	ag = Fn28015(m, z-11, 9012442)
	a = m.M
	if ag != 0 {
		d = b
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z-12))))
	if ah != 32 {
		d = b
		goto c
	}
	A = k - 12
	if A == -1 {
		goto G
	}
	l = A
H:
	n = 56
I:
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aj&1 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ak = Fn28022(m, B)
	a = m.M
	if ak != l {
		goto f
	}
	al = Fn15932(m, B, b, l)
	a = m.M
	if al == 0 {
		p = o
		goto J
	}
f:
	C = n - 4
	if C != -4 {
		n = C
		goto I
	}
	p = 0
J:
	if p == 0 {
		d = b
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if am == 0 {
		d = b
		goto c
	}
	goto b
G:
	ai = Fn28022(m, b)
	a = m.M
	l = ai
	goto H
l:
	q = Fn28022(m, b)
	a = m.M
	if q < 12 {
		d = b
		goto c
	}
	D = b + q
	ao = Fn28015(m, D-10, 9041765)
	a = m.M
	if ao != 0 {
		d = b
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D-11))))
	if ap != 32 {
		d = b
		goto c
	}
	E = q - 11
	if E == -1 {
		goto K
	}
	r = E
L:
	s = 56
M:
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ar&1 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	as = Fn28022(m, F)
	a = m.M
	if as != r {
		goto g
	}
	at = Fn15932(m, F, b, r)
	a = m.M
	if at == 0 {
		u = t
		goto N
	}
g:
	G = s - 4
	if G != -4 {
		s = G
		goto M
	}
	u = 0
N:
	if u == 0 {
		d = b
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if au == 0 {
		d = b
		goto c
	}
	goto b
K:
	aq = Fn28022(m, b)
	a = m.M
	r = aq
	goto L
m:
	aw = Fn28015(m, l3, 9041718)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto n
o:
	ax = Fn28015(m, l3, 9106755)
	a = m.M
	if ax == 0 {
		goto b
	}
	goto p
q:
	az = Fn28015(m, l3, 9021199)
	a = m.M
	if az == 0 {
		goto b
	}
	goto r
s:
	aA = Fn28015(m, l3, 9106730)
	a = m.M
	if aA == 0 {
		goto b
	}
	goto t
u:
	aB = Fn28015(m, l3, 9106730)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto v
w:
	aC = Fn28015(m, l3, 9166283)
	a = m.M
	if aC == 0 {
		goto b
	}
	goto x
y:
	aE = Fn28015(m, l3, 9166283)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto z
A:
	aF = Fn28015(m, l3, 9044332)
	a = m.M
	if aF == 0 {
		goto b
	}
	goto B
D:
	Fn15908(m, b, 8988655, 275)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15908(m, g, 8988655, 276)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn15908(m, aW, 8988655, 278)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = f
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if j != 0 {
		goto O
	}
	Fn15908(m, g, 8988655, 276)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = 1
	goto d
O:
	Fn15915(m, g, 0, 8988655, 276)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = 1
	goto d
}
func Fn17368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, an, ao, ap, aq, C, D, ar, as, l, at, n, o, au, p, E int64
	var F, G, H, I, J, av, aw, K, L, ax, ay, az, aA, aB, aC, aD int64
	var N, O, P, aE, Q, R, aF, aG, S, aH, T, aI, aJ, U, V, aK int64
	var aL, aM, aN, aO, aP, aQ, aR int64
	var aS, b, W, aT, aU, aV, X, h, i, j, q, aW, aX, aY, r, Y int32
	var Z, s, d, e, c, aa, f, ab, aZ, ac, t, a0, u, a1, ad, a2 int32
	var v, k, a3, ae, a4, a5, a6, a7, w, a8, a9, ba, bb, g, af, ag int32
	var bc, ah, x, bd, ai, be, aj, bf, y, z, ak, bg, al, bh, bi, bj int32
	var bk, A, am int32
	B = 0
	aS = m.G0
	b = aS - 32
	m.G0 = b
	if uint32(l4) < 16 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	W = b + 16
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[aU].(func(*base.Module, int32, int32, int32))(m, W, W, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l4&15 != 0 {
		goto c
	}
	X = l4
d:
	if l5 != 0 {
		goto e
	}
	h = X
f:
	if 16 <= uint32(h) {
		goto g
	}
	d = l2
	e = l3
	c = h
	I = B
	J = B
h:
	if l5 != 0 {
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	N = 1
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	P = aD<<(uint(N)%64) | int64(uint64(O)>>63)
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P ^ aE
	w = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a8 < w {
		goto j
	}
	Q = 0
k:
	R = O<<(uint(N)%64) ^ Q
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R ^ aF
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[ba].(func(*base.Module, int32, int32, int32))(m, b, b, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	S = aG ^ R
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	T = aH ^ P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	if c != 0 {
		goto l
	}
	U = S
	V = T
m:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = U ^ aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V ^ aL
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, b, b, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM ^ aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO ^ aP
	A = e
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(A))) = aR
o:
	am = 0
p:
	m.G0 = b + 32
	return am
b:
	am = -1
	goto p
a:
	return 0
c:
	X = l4 - 16
	goto d
e:
	h = l4
	goto f
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	i = l2
	j = l3
	q = h
	C = aq
	D = ap
q:
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar ^ C
	as = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as ^ D
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[aX].(func(*base.Module, int32, int32, int32))(m, b, b, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	n = l ^ at
	*(*int64)(unsafe.Add(a, uint32(j))) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = o ^ au
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	if q == 16 {
		goto o
	}
	E = 1
	F = 63
	G = o<<(uint(E)%64) | int64(uint64(l)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = o>>(uint(F)%64)&135 ^ l<<(uint(E)%64)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	r = 16
	Y = i + r
	Z = j + r
	s = q - r
	if 15 < uint32(s) {
		i = Y
		j = Z
		q = s
		C = H
		D = G
		goto q
	}
	d = Y
	e = Z
	c = s
	I = n
	J = p
	goto h
i:
	if c != 0 {
		goto r
	}
	K = I
	L = J
s:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = K ^ ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L ^ ay
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[a6].(func(*base.Module, int32, int32, int32))(m, b, b, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = az ^ aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB ^ aC
	A = e - 16
	goto n
r:
	aa = 0
	if c != 1 {
		goto t
	}
	k = aa
u:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
	ae = k + b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(k+e))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a3)
v:
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	K = aw
	L = av
	goto s
t:
	f = aa
w:
	ab = f + d
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = f + e
	t = f + b
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aZ)
	u = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+u))))
	ad = t + u
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ac+u))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a1)
	v = f + 2
	if c&14 != v {
		f = v
		goto w
	}
	if c&1 == 0 {
		goto v
	}
	k = v
	goto u
j:
	Q = 135
	goto k
l:
	if c != 1 {
		goto x
	}
	z = w
y:
	ak = z + 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d+ak))))
	al = z + b
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(e+ak))) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bg)
z:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	U = aJ
	V = aI
	goto m
x:
	g = w
A:
	af = g + d
	ag = 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(af+ag))))
	ah = g + e
	x = g + b
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(ah+ag))) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bc)
	ai = 17
	be = int32(*(*uint8)(unsafe.Add(a, uint32(af+ai))))
	aj = x + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ah+ai))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(be)
	y = g + 2
	if c&14 != y {
		g = y
		goto A
	}
	if c&1 == 0 {
		goto z
	}
	z = y
	goto y
}
func Fn17676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, ad, b, L, N, d, j, k, l, n, o, p, q, r, w, ae int32
	var af, ag, ah, ai, aj, x, ak, al, am, s, t, u, v, e, f, g int32
	var i, O, P, an, ao, ap, y, B, aq, ar, as, at, au, av, aw, ax int32
	var C, ay, az, D, E, Q, z, F, A, G, aA, H, aB, R, S, aC int32
	var T, aD, aE, aF, U, V, I, aG, aH, W, J, X, aI, aJ, Y, aK int32
	var Z, aL, aM, aa, ab, aN, aO, aP, K, aQ, c int32
	var ac, aR, aS int64
	h = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	if l0 == h {
		c = h
		goto b
	}
	L = 1
	if l1 == 0 {
		c = L
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == 0 {
		c = L
		goto b
	}
	d = l1
	j = 0
	k = N
	l = h
	n = h
	o = h
	p = h
	q = h
	r = h
	w = h
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ae - 99 {
	case 0:
		goto l
	default:
		s = j
		t = l
		u = n
		v = o
		e = p
		f = q
		g = r
		i = w
	case 3:
		goto m
	case 13:
		goto n
	case 16:
		goto o
	case 21:
		goto p
	}
c:
	O = d + 20
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		d = O
		j = s
		k = P
		l = t
		n = u
		o = v
		p = e
		q = f
		r = g
		w = i
		goto k
	}
	if i == 0 {
		goto f
	}
	an = Fn15979(m, i, b+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto q
	}
r:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8975451, 309, 8529935)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 103, C, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = C
b:
	m.G0 = b + 80
	return c
d:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8965196, x, 8612633)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = 0
	goto b
s:
	if o == 0 {
		s = j
		t = l
		u = n
		v = d
		e = p
		f = q
		g = r
		i = d
		goto c
	}
	x = 92
	goto d
e:
	s = j
	t = l
	u = n
	v = o
	e = p
	f = q
	g = r
	i = w
	goto c
p:
	aj = Fn28015(m, 8686697, k+1)
	a = m.M
	if aj == 0 {
		goto s
	}
	goto e
o:
	ai = Fn28015(m, 8775263, k+1)
	a = m.M
	if ai != 0 {
		goto e
	}
	if o == 0 {
		s = j
		t = l
		u = n
		v = d
		e = p
		f = q
		g = r
		i = d
		goto c
	}
	x = 81
	goto d
n:
	ah = Fn28015(m, 8549721, k+1)
	a = m.M
	if ah != 0 {
		goto e
	}
	if n == 0 {
		s = j
		t = l
		u = d
		v = o
		e = p
		f = q
		g = d
		i = w
		goto c
	}
	x = 70
	goto d
m:
	ag = Fn28015(m, 8825541, k+1)
	a = m.M
	if ag != 0 {
		goto e
	}
	if l == 0 {
		s = j
		t = d
		u = n
		v = o
		e = p
		f = d
		g = r
		i = w
		goto c
	}
	x = 59
	goto d
l:
	af = Fn28015(m, 8656635, k+1)
	a = m.M
	if af != 0 {
		goto e
	}
	if j == 0 {
		s = d
		t = l
		u = n
		v = o
		e = d
		f = q
		g = r
		i = w
		goto c
	}
	x = 48
	goto d
a:
	return 0
f:
	if f == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if az != 4 {
		goto t
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == D {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch Q - 75 {
	case 0:
		z = 23642476
		F = 9130010
		goto h
	case 1, 2, 3, 4, 6, 7, 8:
		goto i
	case 5:
		goto u
	case 9:
		goto v
	default:
	}
	if Q != 0 {
		goto i
	}
g:
	if e == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF != 4 {
		goto w
	}
	U = l0 + 540
	V = l0 + 20
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if aG != 0 {
		goto x
	}
y:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	if I == W {
		goto j
	}
	J = Fn28022(m, I)
	a = m.M
	if J == 0 {
		goto j
	}
	X = 0
	if 511 < uint32(J) {
		c = X
		goto b
	}
	aI = Fn17672(m, V, U, I, J)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		c = X
		goto b
	}
j:
	Y = 1
	if g == 0 {
		c = Y
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aK != 4 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, aL, 8975451, 286)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	if Z == aa {
		c = Y
		goto b
	}
	ab = Fn15919(m, Z, 8975451, 289)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	c = base.B2i32(ab != 0)
	goto b
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	y = b + 32
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(y))) = 8686696
	B = b + 12
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(B))) = ac
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	aR = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aS
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if as == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = Fn15094(m, at, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto f
	}
	goto r
i:
	Fn15026(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15027(m, 8975451, 317, 8529935)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 57, 258, K, K)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = K
	goto b
t:
	c = 0
	goto b
h:
	A = F
	G = E
A:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	H = Fn15868(m, aA)
	a = m.M
	aB = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	R = Fn15868(m, aB)
	a = m.M
	if H != R {
		T = R
		goto B
	}
	S = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC != 0 {
		A = A + S
		G = G + S
		goto A
	}
	T = H
B:
	if H-T != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aE
	goto g
u:
	z = 23642500
	F = 8741227
	goto h
v:
	z = 23642488
	F = 8741255
	goto h
w:
	c = 0
	goto b
x:
	Fn15911(m, V, 516)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	c = 0
	goto b
}
func Fn18004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, Q, b, R, x, y, S, T, z, U, V, W, X, Y, Z, j int32
	var aa, A, B, ab, o, ac, ad, ae, af, C, ag, D, ah, p, ai, aj int32
	var ak, al, E, F, am, an, ao, G, ap, aq, ar, k, as, at, au, av int32
	var aw, H, ax, q, ay, az, aA, aB, aC, aD, l, aE, aF, aG, I, aH int32
	var aI, r, aJ, aK, aL, s, aM, J, aN, aO, d, aP, aQ, t, n, aR int32
	var e, aS, aT, aU, aV, aW, aX, f, g, K, aY, L, aZ, h, N, a0 int32
	var a1, i, a2, u, a3, a4, a5, a6, v, w, a7, a8, a9, ba, bb, O int32
	var bc, bd, be, bf, bg, bh, P, bi, bj int64
	_, _, _, _, _, _, _ = Y, ae, aj, at, aA, aC, aE
	c = 0
	Q = m.G0
	b = Q - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	x = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if l2 != 0 {
		goto i
	}
	y = -1
j:
	if x&y == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = Fn18537(m, V, l1, b+124, b+116)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = c
		goto b
	}
	Y = Fn15030(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l2 != 0 {
		goto l
	}
	j = x
m:
	if j&1 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	A = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if B != 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if C == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, 0, b+120, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	p = D
p:
	if p != 0 {
		l = p
		goto c
	}
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if ai == 0 {
		goto e
	}
	aj = Fn15033(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = c
b:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn15908(m, aP, 8974580, 341)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if d == t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	n = b + 32
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = 8815075
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aS != 69 {
		f = e
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aT != 67 {
		f = e
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aU != 0 {
		f = e
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aV&4 != 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	f = aX
d:
	g = b + 8
	K = 0
	if f == K {
		L = K
		goto s
	}
	aY = Fn28022(m, f)
	a = m.M
	L = aY
s:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8809701
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	bc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bd
t:
	i = b + 8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8872158
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	u = b + 8
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(u))) = P
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bj
	a4 = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b+32, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	v = a6
	w = a4
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+48))
	m.T0[a8].(func(*base.Module, int32))(m, v)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn15908(m, ba, 8974580, 370)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	O = w
u:
	m.G0 = b + 128
	return O
i:
	y = l2
	goto j
k:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8974580, 260, 8865923)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 524550, z, z)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		O = c
		goto u
	}
a:
	return 0
c:
	aE = Fn15031(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	I = *(*int32)(unsafe.Add(a, uint32(aG)+40))
	if I != 0 {
		goto v
	}
	s = l
w:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	J = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	if J == 0 {
		goto x
	}
	m.T0[J].(func(*base.Module, int32, int32))(m, s, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = aO
	goto b
e:
	if j&2 == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	E = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if F != 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if G == 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aq = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, 0, b+120, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = aq
A:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	if k != 0 {
		l = k
		goto c
	}
z:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if as == 0 {
		goto g
	}
	at = Fn15033(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = c
	goto b
l:
	j = l2
	goto m
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	o = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b+120, ab, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if ad&1 == 0 {
		p = o
		goto p
	}
	ae = Fn15033(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = o
	w = c
	goto f
g:
	if j&132 == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	H = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if H != 0 {
		goto B
	}
C:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if az == 0 {
		goto h
	}
	aA = Fn15033(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = c
	goto b
y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	an = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, b+120, am, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = an
	goto A
h:
	aC = Fn15033(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = c
	goto b
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	q = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, 0, b+120, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	if q != 0 {
		l = q
		goto c
	}
	goto C
v:
	aH = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH == 0 {
		goto D
	}
	if r == 0 {
		d = c
		goto b
	}
	s = r
	goto w
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	m.T0[aK].(func(*base.Module, int32))(m, r)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	d = c
	goto b
x:
	d = s
	goto b
q:
	v = t
	w = 1
	goto f
r:
	h = b + 8
	N = 9191706
	a0 = Fn28022(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8809701
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	be = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bf
	goto t
}
func Fn20019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, e, ar, b, h, as, at, B, k, au, av, C, aw, d, D, E int32
	var ax, ay, F, az, G, aA, aB, aC, H, I, J, K, aD, L, aE, aF int32
	var aG, q, N, f, O, P, r, s, t, aH, Q, u, aI, aJ, R, aK int32
	var v, aL, w, i, aM, l, aN, aO, S, aP, T, U, V, W, aQ, X int32
	var Y, x, Z, aa, aR, ab, y, c, ac, ad, aS, ae, af, ag, ah, ai int32
	var aT, aj, z, ak, aU, A, n, aV, al, am, o, g, aW, aX, aY, aZ int32
	var a0, a1, an, a2, a3, a4, a5, ao, a6, p, a7, ap, a8, a9, ba, bb int32
	var j int32
	aq = m.G0
	e = aq - 32
	m.G0 = e
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ar != 2 {
		j = 0
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if as == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != 0 {
		goto h
	}
i:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aw != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 <= uint32(d) {
		goto j
	}
	I = 0
k:
	if I != d {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 77455
	*(*int32)(unsafe.Add(a, uint32(e))) = 8646157
	L = 11
	Fn19918(m, L, 9006668, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = L
b:
	m.G0 = e + 32
	return j
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if a8 != 0 {
		goto n
	}
o:
	ba = Fn20016(m, ap, l1, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	j = ba
	goto b
h:
	k = B
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	av = au & 251
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(av)
	C = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if C != 0 {
		k = C
		goto p
	}
	goto i
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	q = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	N = 8
	f = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(N)%32)) ^ base.I32_rotr(q, N)
	O = *(*int32)(unsafe.Add(a, uint32(h)+264))
	if O != 0 {
		goto r
	}
	w = J
	i = f
s:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = base.I32_div_u_s(aM, int32(5))
	if uint32(d) <= 1 {
		goto t
	}
	S = 2
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = base.I32_div_u_s(w, aP)
	U = d - S
	V = 1
	W = l + V
	aQ = base.I32_rem_u_s(U, W)
	X = U - aQ
	if T == X+V {
		goto u
	}
	Y = S
v:
	x = T
	Z = W
	aa = Y + X
w:
	aR = base.I32_div_u_s(aa+(l+(i-d)), l)
	ab = d - (i + aR)
	y = x + 1
	c = ab - base.B2i32(uint32(y) < uint32(d))&base.B2i32(uint32(ab) < uint32(y))
e:
	if 2 <= uint32(c) {
		goto x
	}
	ag = 0
y:
	ah = c - 1
	if ag == c {
		c = ah
		goto e
	}
	if c == y {
		c = ah
		goto e
	}
	if uint32(d) < uint32(c) {
		goto z
	}
	if uint32(d) <= uint32(c) {
		o = 1
		g = 0
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj != 0 {
		goto A
	}
B:
	A = d
C:
	n = Fn20036(m, b, c, A, base.B2i32(i == f))
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	al = base.B2i32(n == 0)
	am = A - 1
	if uint32(am) <= uint32(c) {
		o = al
		g = n
		goto d
	}
	if n == 0 {
		A = am
		goto C
	}
	o = al
	g = n
d:
	if (o^1)&base.B2i32(g != 101) != 0 {
		p = g
		goto f
	}
	if f == 0 {
		p = g
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	aY = Fn20023(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if i == f {
		goto D
	}
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	ao = 8
	*(*int32)(unsafe.Add(a, uint32(a5)+28)) = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(ao)%32)) ^ base.I32_rotr(c, ao)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(a6)
	p = aY
f:
	if p == 0 {
		goto c
	}
	Fn20037(m, at)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	j = p
	goto b
j:
	D = 2
	E = d - D
	ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = base.I32_div_u_s(ax, int32(5))
	F = 1
	az = base.I32_rem_u_s(E, ay+F)
	G = E - az
	aA = *(*int32)(unsafe.Add(a, _consts[99]))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aC = base.I32_div_u_s(aA, aB)
	if G+F == aC {
		goto F
	}
	H = D
G:
	I = H + G
	goto k
F:
	H = 3
	goto G
l:
	J = *(*int32)(unsafe.Add(a, _consts[99]))
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = base.I32_div_u_s(J, K)
	if d != aD+1 {
		goto q
	}
	goto m
a:
	return 0
r:
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r <= 0 {
		goto H
	}
	s = P + 4
	t = 0
I:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if aH == l0 {
		u = t
		goto g
	}
	Q = t + 1
	if r != Q {
		s = s + 16
		t = Q
		goto I
	}
	u = r
g:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+256))
	aJ = *(*int32)(unsafe.Add(a, uint32(P+u<<4)))
	R = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aI, aJ, d, f, K)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if uint32(R) < uint32(f) {
		goto J
	}
	v = f
K:
	if v == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[99]))
	w = aL
	i = v
	goto s
H:
	u = 0
	goto g
J:
	v = R
	goto K
t:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aO = base.I32_div_u_s(w, aN)
	x = aO
	Z = l + 1
	aa = 0
	goto w
u:
	Y = 3
	goto v
x:
	ac = 2
	ad = c - ac
	aS = base.I32_rem_u_s(ad, Z)
	ae = ad - aS
	if ae+1 == x {
		goto L
	}
	af = ac
M:
	ag = af + ae
	goto y
L:
	af = 3
	goto M
z:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 77482
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8646157
	ai = 11
	Fn19918(m, ai, 9006668, e+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	j = ai
	goto b
A:
	z = 0
	ak = Fn20035(m, aj, z, z)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ak != 0 {
		o = z
		g = ak
		goto d
	}
	goto B
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = an
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	*(*int32)(unsafe.Add(a, uint32(a3)+36)) = an
	goto E
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = a9
	goto o
}
func Fn20032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, d, w, X, x, Y, Z, aa, y, ab, e, ac, ad, ae, af, ag int32
	var ah, z, g, ai, A, B, C, p, D, E, aj, ak, F, al, am, an int32
	var G, ao, h, k, q, ap, aq, b, ar, as, l, at, c, au, av, aw int32
	var H, ax, ay, az, aA, aB, I, aC, aD, J, aE, aF, aG, aH, aI, K int32
	var L, s, N, O, aJ, P, aK, aL, aM, aN, aO, t, Q, R, aP, u int32
	var S, aQ, aR, T, aS, v, f, aT, i, aU, r, aV, aW, aX, aY, aZ int32
	var n, a0, a1, j int32
	var a2, a3, o, a4, U, a5, a6, V, a7, a8, a9 int64
	_, _ = aH, aM
	W = m.G0
	d = W - 32
	m.G0 = d
	if l1 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+41)))
	aa = *(*int32)(unsafe.Add(a, _consts[100]))
	y = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, l1, Z&3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y == 0 {
		goto n
	}
	h = y
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if ap == 0 {
		goto p
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	V = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a6 + V
	a7 = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = a7 + V
	c = q
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if au == 0 {
		goto g
	}
	if l3&1 != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = av + 1
	j = 0
b:
	m.G0 = d + 32
	return j
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 65232
	*(*int32)(unsafe.Add(a, uint32(d))) = 8646157
	w = 11
	Fn19918(m, w, 9006668, d)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		j = w
		goto b
	}
a:
	return 0
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	a9 = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if a9 == 0 {
		goto r
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	j = n
	goto b
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if ac == 2 {
		n = 7
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if af <= ah {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z != 0 {
		goto s
	}
t:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if C == B {
		goto d
	}
	p = C
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(p)+32))
	if a3 == 0 {
		E = p
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if D != 0 {
		p = D
		goto u
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(e)+52))
	an = *(*int32)(unsafe.Add(a, _consts[100]))
	G = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, am, l1, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if G == 0 {
		n = 7
		goto c
	}
	h = G
	goto o
i:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+44))
	F = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, aj, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	switch F {
	case 0, 5:
		goto d
	default:
		n = F
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	E = g
	goto i
s:
	g = z
w:
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if a2 == 0 {
		goto x
	}
y:
	A = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if A != 0 {
		g = A
		goto w
	}
	goto t
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if ai&8 == 0 {
		goto v
	}
	goto y
p:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = aq
z:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 48
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at == 0 {
		b = l
		goto z
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	U = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a4 + U
	a5 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = a5 + U
	c = l
	goto q
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aw == l1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aA) < uint32(l1) {
		goto j
	}
	if l3&1 == 0 {
		goto B
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(aB) < uint32(l1) {
		goto C
	}
	if l3&1 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, _consts[102]))
	if J != 0 {
		goto D
	}
E:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(l1) <= uint32(aF) {
		goto F
	}
G:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if K < L {
		goto H
	}
I:
	R = *(*int32)(unsafe.Add(a, _consts[103]))
	if R == 0 {
		goto k
	}
	m.T0[R].(func(*base.Module))(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
k:
	u = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if S == u {
		j = u
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryFill(m, aQ, int32(0), S)
	j = u
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aT&2 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == aU {
		goto J
	}
K:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = i
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a8 - 1
	aW = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[aY].(func(*base.Module, int32, int32, int32))(m, aW, aX, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = v
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 65264
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8646157
	H = 11
	Fn19918(m, H, 9006668, d+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	v = H
	goto e
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = aR + 1
	T = Fn20253(m, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if T != 0 {
		v = T
		goto e
	}
	j = 0
	goto b
C:
	I = 13
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aC) < uint32(l1) {
		v = I
		goto e
	}
	Fn19977(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = I
	goto c
D:
	m.T0[J].(func(*base.Module))(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aH = Fn20187(m, aG, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto G
H:
	s = 16
	N = K
	O = L
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	P = aJ + s
	aK = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if uint32(l1) <= uint32(aK) {
		goto N
	}
	t = O
O:
	Q = N + 1
	if Q < t {
		s = s + 48
		N = Q
		O = t
		goto M
	}
	goto I
N:
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	aM = Fn20187(m, aL, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	t = aO
	goto O
J:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	goto K
l:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = r
	goto f
P:
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+41)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	if i == 0 {
		goto P
	}
	goto l
r:
	Fn20041(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn20889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, d, b, N, y, O, c, e, P, Q, R, S, T, z, h, U int32
	var V, W, X, Y, Z, aa, k, ab, ac, A, ad, ae, af, f, ag, ah int32
	var ai, p, l, n, B, q, aj, ak, al, am, C, D, an, ao, ap, aq int32
	var E, ar, as, at, au, r, F, av, aw, G, ax, H, ay, az, aA, aB int32
	var aC, I, aD, aE, s, t, aF, aG, aH, u, J, aI, aJ, i, K, aK int32
	var j, aL int32
	var v, aM, aN, aO, g, L int64
	var aP, aQ, o, w float64
	_, _ = X, ag
	x = 0
	v = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = v
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	O = *(*int32)(unsafe.Add(a, uint32(y)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e&63)+uint32(_consts[105]))))
	switch P - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	}
	Fn19934(m, d+-24, 9082591, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if G == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(G+ax))) = uint8(H)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay == H {
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if az&4 != 0 {
		goto f
	}
	aA = Fn19946(m, d+-24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	I = aA
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn20062(m, l0, I, aD, 1, 14054)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if aF&144 == 0 {
		goto q
	}
	Fn19989(m, t)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if u != 0 {
		goto r
	}
	J = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+16)))
	if aJ&1 == 0 {
		goto h
	}
	i = u
t:
	switch i - 100 {
	case 0:
		j = 8839561
		goto d
	case 1:
		goto u
	default:
	}
	K = 8590136
	if 28 < uint32(i) {
		j = K
		goto d
	}
	if int32(1)<<(uint(i)%32)&21037060 != 0 {
		j = K
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[106])))
	j = aK
d:
	Fn20062(m, l0, j, -1, 1, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
h:
	m.G0 = b - -64
	return
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	E = 514
	if e&E != E {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ar != 1 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = as
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if aq != 0 {
		goto v
	}
	F = 9064519
w:
	Fn19939(m, d+-24, F, d+-32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
o:
	Z = Fn20050(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if k&2 == 0 {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ab != 1 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = ac
e:
	L = base.I64_extend_i32_s(f) << 1
	ag = Fn19938(m, d+-24, L+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if ai != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < f {
		goto x
	}
y:
	D = base.I32_wrap_i64(L)
	an = 39
	*(*uint16)(unsafe.Add(a, uint32(p+D+2))) = uint16(an)
	ao = 10072
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D + 3
	goto c
l:
	if e&36 != 0 {
		goto z
	}
	if e&8 != 0 {
		goto A
	}
	if e&18 == 0 {
		g = v
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		g = v
		goto b
	}
	T = m.G0
	z = 16
	h = T - z
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	X = Fn20109(m, U, h+8, V, W)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + z
	g = aO
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	Fn19939(m, d+-24, 8887330, d+-48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
m:
	if e&8 != 0 {
		goto B
	}
	if e&36 != 0 {
		goto C
	}
	if e&18 == 0 {
		o = float64(0)
		goto g
	}
	aQ = Fn19936(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = aQ
g:
	*(*float64)(unsafe.Add(a, uint32(b))) = o
	Fn19939(m, d+-24, 8768407, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
B:
	aP = *(*float64)(unsafe.Add(a, uint32(c)))
	o = aP
	goto g
C:
	aM = *(*int64)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i64_s(aM)
	goto g
a:
	return
z:
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	g = aN
	goto b
A:
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(w, float64(-9.223372036854775e+18)) != 0 {
		goto D
	}
	if base.F64_gt(w, float64(9.223372036854775e+18)) != 0 {
		goto E
	}
	g = base.I64_trunc_sat_f64_s(w)
	goto b
D:
	g = int64(-9223372036854775807 - 1)
	goto b
E:
	g = 9223372036854775807
	goto b
k:
	if k&16 != 0 {
		goto F
	}
	if k&1 != 0 {
		f = 0
		goto e
	}
	ae = Fn20054(m, c, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = ae
	goto e
F:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k&1024 == 0 {
		f = A
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	f = ad + A
	goto e
x:
	l = p + 3
	n = Z
	B = f
G:
	q = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>4))+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(l-q))) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al&15)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(am)
	C = B - q
	if C != 0 {
		l = l + 2
		n = n + q
		B = C
		goto G
	}
	goto y
i:
	if e&1 != 0 {
		r = 0
		goto j
	}
	at = Fn19937(m, c, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = at
	goto j
v:
	F = 9064522
	goto w
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = aC
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(aG)
	i = s
	goto t
r:
	J = u
	goto s
u:
	j = 8839872
	goto d
}
func Fn20893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, i, aq, ar, P, Q, as, at, au, av, j, e, r, aw, ax, R int32
	var ay, az, aA, b, k, S, T, aB, aC, aD, aE, l, aF, aG, f, s int32
	var aH, aI, U, aJ, aK, aL, c, n, V, W, aM, aN, aO, aP, x, g int32
	var t, aQ, aR, X, aS, aT, aU, d, Y, aV, aW, aX, aY, y, aZ, a0 int32
	var z, Z, h, u, o, p, aa, ab, a1, A, B, C, ac, ad, ae, D int32
	var af, E, a2, a3, a4, F, ag, a5, a6, a7, ah, G, ai, H, I, aj int32
	var J, ak, v, K, L, N, al, a8, a9 int32
	var am, w, ba, q, an, ao, ap int64
	_, _ = aX, a3
	O = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == O {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	Q = 514
	if P&Q != Q {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if as != 1 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = at
o:
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if r&2 == 0 {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aw != 1 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = ax
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k == 0 {
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	T = 514
	if S&T != T {
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if aB != 1 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = aC
p:
	if l == 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aF == 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if s&2 == 0 {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aH != 1 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = aI
d:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto b
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	W = 514
	if V&W != W {
		goto j
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if aM != 1 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = aN
r:
	if x == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if t&2 == 0 {
		goto k
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if aQ != 1 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = aR
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+120))
	if aW <= b {
		goto s
	}
	am = base.I64_extend_i32_s(b + 1)
	y = Fn19930(m, am)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if y == 0 {
		goto t
	}
	z = 0
	Z = b - c
	if Z < z {
		goto u
	}
	h = y
	u = z
	o = 0
	w = am
	p = O
v:
	aa = u + j
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == a1 {
		goto w
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(ab)
	H = h
	I = o + 1
	ap = w
	aj = p
	J = u
y:
	ak = J + 1
	if J < Z {
		h = H
		u = ak
		o = I
		w = ap
		p = aj
		goto v
	}
	v = H
	K = ak
	L = I
z:
	N = b - K
	if N != 0 {
		goto A
	}
B:
	al = L + N
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(v+al))) = uint8(a8)
	Fn20062(m, l0, v, al, 1, 14052)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
	return
f:
	if P&1 != 0 {
		goto b
	}
	au = Fn19937(m, i, 1)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		j = au
		goto o
	}
a:
	return
g:
	if r&16 != 0 {
		goto C
	}
	if r&1 != 0 {
		b = 0
		goto c
	}
	az = Fn20054(m, e, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = az
	goto c
C:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r&1024 == 0 {
		b = R
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	b = ay + R
	goto c
h:
	if S&1 != 0 {
		goto b
	}
	aD = Fn19937(m, k, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = aD
	goto p
q:
	Fn20062(m, l0, j, b, 1, -1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return
i:
	if s&16 != 0 {
		goto D
	}
	if s&1 != 0 {
		c = 0
		goto d
	}
	aK = Fn20054(m, f, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = aK
	goto d
D:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s&1024 == 0 {
		c = U
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	c = aJ + U
	goto d
j:
	if V&1 != 0 {
		goto b
	}
	aO = Fn19937(m, n, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	x = aO
	goto r
k:
	if t&16 != 0 {
		goto E
	}
	if t&1 != 0 {
		d = 0
		goto e
	}
	aT = Fn20054(m, g, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
	goto e
E:
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t&1024 == 0 {
		d = X
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aS + X
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	aX = Fn19988(m, Y, 8766842, -1, 1, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	return
t:
	Fn20064(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return
u:
	v = y
	K = z
	L = 0
	goto z
F:
	if d <= c {
		an = w
		ah = p
		goto l
	}
	ba = int64(*(*int32)(unsafe.Add(a, uint32(ar)+120)))
	q = w + base.I64_extend_i32_u(d-c)
	if ba < q-1 {
		goto G
	}
	F = p + 1
	if p&F != 0 {
		an = q
		ah = F
		goto l
	}
	ag = Fn19932(m, h, base.I64_extend32_s(q)+(q+base.I64_extend_i32_s(b^-1)))
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ag != 0 {
		G = ag
		ao = q
		ai = F
		goto m
	}
	Fn20064(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
H:
	Fn19931(m, h)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
w:
	A = 0
	if c == A {
		E = A
		goto n
	}
	B = aa
	C = l
	ac = c
I:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ad == ae {
		goto J
	}
	E = ad - ae
n:
	if E == 0 {
		goto F
	}
	goto x
J:
	D = 1
	af = ac - D
	if af != 0 {
		B = B + D
		C = C + D
		ac = af
		goto I
	}
	E = A
	goto n
m:
	if d != 0 {
		goto K
	}
L:
	H = G
	I = o + d
	ap = ao
	aj = ai
	J = u + (c - 1)
	goto y
l:
	G = h
	ao = an
	ai = ah
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = Fn19988(m, a2, 8766842, -1, 1, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto H
K:
	base.MemoryCopy(m, o+G, x, d)
	goto L
A:
	base.MemoryCopy(m, v+L, K+j, N)
	goto B
}
func Fn20920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, K, b, L, N, O, l, n, o, p, q, r, s, f, g, P int32
	var d, e, Q, R, C, S, D, t, T, i, u, E, v, w, x, F int32
	var U, V, G, k, y, H, W, X, h, Y, Z, aa, ab, ac, z, A int32
	var ad, ae, af, I, ag, j, ah, B int32
	var J int64
	c = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	base.MemoryFill(m, l0+4, c, int32(132))
	base.MemoryFill(m, l0+208, c, int32(76))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	L = *(*int32)(unsafe.Add(a, uint32(l2)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = L
	*(*int32)(unsafe.Add(a, uint32(l2)+268)) = l0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+87)))
	if N != 0 {
		goto j
	}
k:
	if l3 == 0 {
		goto l
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if l == 0 {
		goto m
	}
	if l&223 != 67 {
		goto n
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if n == 0 {
		goto o
	}
	if n&223 != 82 {
		goto p
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	if o == 0 {
		goto q
	}
	if o&223 != 69 {
		goto r
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+3)))
	if p == 0 {
		goto s
	}
	if p&223 != 65 {
		goto t
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if q == 0 {
		goto u
	}
	if q&223 != 84 {
		goto v
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	if r == 0 {
		goto w
	}
	if r&223 != 69 {
		goto x
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if s == 0 {
		goto y
	}
	if s == 32 {
		goto f
	}
	f = s + 23764176
	g = 9296166
b:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d = P
	e = g
a:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[108]))))
	if d == R {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 121725
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	C = 11
	Fn19918(m, C, 9006668, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	B = C
g:
	m.G0 = b + 32
	return B
j:
	Fn19984(m, l0, 8397351, 0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto k
	}
e:
	return 0
l:
	B = 7
	goto g
f:
	if l4 != 0 {
		h = 1
		goto c
	}
	if l1 == 0 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	t = D - 1
	if D <= 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = t
	u = T + t<<4
B:
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E == 0 {
		goto h
	}
	v = l1
	w = E
C:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if x == F {
		goto D
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[108]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[108]))))
	if U != V {
		goto h
	}
E:
	G = 1
	v = v + G
	w = w + G
	goto C
m:
	d = c
	e = 9296160
	goto a
n:
	f = l + 23764176
	g = 9296160
	goto b
o:
	d = c
	e = 9296161
	goto a
p:
	f = n + 23764176
	g = 9296161
	goto b
q:
	d = c
	e = 9296162
	goto a
r:
	f = o + 23764176
	g = 9296162
	goto b
s:
	d = c
	e = 9296163
	goto a
t:
	f = p + 23764176
	g = 9296163
	goto b
u:
	d = c
	e = 9296164
	goto a
v:
	f = q + 23764176
	g = 9296164
	goto b
w:
	d = c
	e = 9296165
	goto a
x:
	f = r + 23764176
	g = 9296165
	goto b
y:
	d = c
	e = 9296166
	goto a
c:
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(l2)+180)) = uint8(h)
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	J = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = J | 274877906944
	aa = Fn20148(m, l0, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = J
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+87)))
	if ac != 0 {
		goto F
	}
	z = aa
G:
	if z != 0 {
		j = z
		goto d
	}
	A = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if ad != 0 {
		j = A
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if ae != 0 {
		j = A
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if af != 0 {
		j = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 121746
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	I = 11
	Fn19918(m, I, 9006668, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	j = I
d:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+180)) = uint8(ah)
	B = j
	goto g
z:
	h = -1
	goto c
A:
	h = t
	goto c
H:
	h = -1
	goto c
h:
	if i != 0 {
		goto i
	}
	k = 0
I:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[109]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if y == H {
		goto J
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[108]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[108]))))
	if W != X {
		goto i
	}
K:
	k = k + 1
	goto I
D:
	if x != 0 {
		goto E
	}
	h = i
	goto c
i:
	if 0 < i {
		i = i - 1
		u = u - 16
		goto B
	}
	goto H
J:
	if y != 0 {
		goto K
	}
	h = 0
	goto c
F:
	z = 7
	goto G
}
func Fn21131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, ae, j, af, G, H, ag, f, ah, ai, b, aj, ak, al, I, k int32
	var J, l, q, r, n, K, am, L, s, N, O, t, an, u, ao, o int32
	var P, v, w, x, Q, ap, aq, R, S, g, ar, as, c, at, au, T int32
	var av, d, aw, U, y, z, A, V, W, e, B, X, p, Y, ax, Z int32
	var C, h, aa, ab, ac, ad, i, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, D, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, E int32
	var aS, aT int64
	_, _, _, _ = aC, aE, aM, aO
	F = 0
	ae = m.G0
	j = ae - 16
	m.G0 = j
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H < 0 {
		goto n
	}
	f = H
o:
	ah = Fn19928(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
c:
	D = 0
	if l1 == D {
		E = D
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[110]))
	if aI != 0 {
		goto r
	}
s:
	aQ = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[aQ].(func(*base.Module, int32))(m, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	E = D
d:
	m.G0 = j + 16
	return E
n:
	ag = Fn28022(m, G)
	a = m.M
	f = ag
	goto o
t:
	if f != 0 {
		goto u
	}
v:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch k - 34 {
	case 0, 5:
		goto e
	case 1, 2, 3, 4:
		goto f
	default:
	}
	switch k - 91 {
	case 0, 5:
		goto e
	default:
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if u <= 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I)+20))
	o = 0
x:
	P = *(*int32)(unsafe.Add(a, uint32(ao+o<<2)))
	if P == 0 {
		goto g
	}
	v = P
	w = b
y:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x == Q {
		goto z
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[108]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[108]))))
	if ap != aq {
		goto g
	}
A:
	R = 1
	v = v + R
	w = w + R
	goto y
a:
	return 0
p:
	b = Fn19930(m, base.I64_extend_i32_s(f)+1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b != 0 {
		goto t
	}
	goto q
u:
	base.MemoryCopy(m, b, G, f)
	goto v
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if J == 0 {
		t = F
		goto h
	}
	if k == 91 {
		goto B
	}
	l = k
C:
	q = J
	r = 1
	n = F
D:
	K = r + 1
	if l != q&255 {
		goto E
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+K))))
	if am != l {
		t = n
		goto h
	}
	L = l
	s = r + 2
F:
	*(*uint8)(unsafe.Add(a, uint32(n+b))) = uint8(L)
	N = n + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
	if O != 0 {
		q = O
		r = s
		n = N
		goto D
	}
	t = N
h:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(t+b))) = uint8(an)
	goto f
B:
	l = 93
	goto C
E:
	L = q
	s = K
	goto F
b:
	ay = *(*int32)(unsafe.Add(a, _consts[110]))
	if ay != 0 {
		goto G
	}
H:
	aG = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[aG].(func(*base.Module, int32))(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if i != 0 {
		E = i
		goto d
	}
	goto c
i:
	at = Fn19928(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	i = 0
	goto b
K:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = as
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	Fn21128(m, l0, 8573115, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = 0
	goto b
k:
	if g == u {
		goto j
	}
	if l1 != 0 {
		goto K
	}
	c = 0
	goto i
w:
	g = 0
	goto k
g:
	S = o + 1
	if S != u {
		o = S
		goto x
	}
	goto j
z:
	if x == 0 {
		g = o
		goto k
	}
	goto A
L:
	U = d + 4
	y = 0
	if c <= y {
		e = y
		goto l
	}
	z = U
	A = y
M:
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if V == g {
		i = d
		goto b
	}
	if g < V {
		e = A
		goto l
	}
	W = A + 1
	if c != W {
		z = z + 4
		A = W
		goto M
	}
	e = c
l:
	if c <= e {
		goto m
	}
	B = (c - e) & 3
	if B != 0 {
		goto N
	}
	C = c
O:
	if 4294967292 < uint32(e-c) {
		goto m
	}
	h = C<<2 + d + 4
	aa = C
P:
	ab = 4
	aS = *(*int64)(unsafe.Add(a, uint32(h-8)))
	*(*int64)(unsafe.Add(a, uint32(h-ab))) = aS
	ac = h - 16
	aT = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(h-12))) = aT
	ad = aa - ab
	if e < ad {
		h = ac
		aa = ad
		goto P
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(U+e<<2))) = g
	i = d
	goto b
I:
	T = 3
	av = base.I32_div_s(c+T, int32(2))
	d = Fn19932(m, l1, base.I64_extend_i32_u(av<<(uint(T)%32)))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d != 0 {
		goto L
	}
	goto J
N:
	X = B
	p = d + c<<2
Q:
	Y = 4
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p+Y))) = ax
	Z = X - 1
	if Z != 0 {
		X = Z
		p = p - Y
		goto Q
	}
	C = c - B
	goto O
G:
	az = *(*int32)(unsafe.Add(a, _consts[112]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 25704416
	aD = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = aD - aA
	aE = 25704452
	aF = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aF - 1
	goto H
r:
	aJ = *(*int32)(unsafe.Add(a, _consts[112]))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 25704416
	aN = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = aN - aK
	aO = 25704452
	aP = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aP - 1
	goto s
}
func Fn21286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, aq, c, j, G, H, i, I, J, o, ar, K, as, L, at, N int32
	var au, p, u, O, P, v, Q, R, av, w, S, T, aw, x, f, g int32
	var k, l, y, U, V, ax, z, W, d, X, h, Y, A, Z, aa, q int32
	var ab, ac, ad, r, ae, B, s, ay, az, af, ag, aA, ah, C, ai, aj int32
	var aB, aC, ak, al, am, aD, b, an, aE, aF, D, E, aG, t, aH, F int32
	var n, ao, aI, aJ, aK, ap int64
	e = 0
	n = 0
	aq = m.G0
	c = aq - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= e {
		goto g
	}
	G = j & 3
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 4 <= uint32(j) {
		goto h
	}
	O = e
	P = e
i:
	v = P*12 + H + 4
	Q = O
	R = G
j:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av == 64 {
		goto k
	}
	w = Q
l:
	S = R - 1
	if S != 0 {
		v = v + 12
		Q = w
		R = S
		goto j
	}
	T = w
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = 0
	f = aw
	g = e
	k = x
	l = x
	y = x
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if T == 0 {
		goto o
	}
	if U&255 == 0 {
		b = g
		goto a
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B <= 0 {
		af = B
		goto c
	}
	s = B
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(ay) < uint32(s) {
		af = s
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	ah = s
	C = az
r:
	if base.I32_popcnt(C) != 1 {
		b = g
		goto a
	}
	ai = base.I32_ctz(C) - 1
	if 5 < uint32(ai) {
		b = g
		goto a
	}
	aj = g + c
	aB = ah + 47
	*(*uint8)(unsafe.Add(a, uint32(aj+1))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = aC + l
	al = 2
	am = g + al
	aD = base.I32_div_s(am, al)
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD
	ao = base.I64_extend_i32_u(ai << 3)
	aI = int64(base.Ui64(int64(77259000137025)) >> (uint(ao) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(aI)
	aJ = int64(base.Ui64(int64(1103806660608)) >> (uint(ao) % 64))
	*(*uint8)(unsafe.Add(a, uint32(ak+4))) = uint8(aJ)
	b = am
a:
	an = k + 1
	if an < j {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 2
	if b <= 0 {
		t = b
		goto b
	}
	aE = Fn19928(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	if aE != 0 {
		goto u
	}
	D = b + 1
	E = Fn19930(m, base.I64_extend_i32_u(D))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = E
	if E == 0 {
		F = 7
		goto e
	}
	if D == 0 {
		t = b
		goto b
	}
	base.MemoryCopy(m, E, c, D)
	t = b
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aH = base.I32_div_s(t, int32(2))
	ap = aK >> (uint(base.I64_extend_i32_u(aH)) % 64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ap
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = base.F64_mul(base.F64_convert_i64_s(ap), float64(6))
v:
	F = 0
e:
	m.G0 = c + 48
	return F
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 2
	t = e
	goto b
h:
	i = H + 40
	I = e
	J = e
w:
	o = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i-36))))
	if ar == 64 {
		goto x
	}
	K = I
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i-24))))
	if as == 64 {
		goto z
	}
	L = K
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i-12))))
	if at == 64 {
		goto B
	}
	N = L
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if au == 64 {
		goto D
	}
	p = N
E:
	u = J + 4
	if j&2147483644 != u {
		i = i + 48
		I = p
		J = u
		goto w
	}
	if G == 0 {
		T = p
		goto m
	}
	O = p
	P = u
	goto i
x:
	K = o
	goto y
z:
	L = o
	goto A
B:
	N = o
	goto C
D:
	p = o
	goto E
k:
	w = 1
	goto l
c:
	ag = 64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if aA != ag {
		b = g
		goto a
	}
	ah = af
	C = ag
	goto r
o:
	if U&255 == 0 {
		b = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < V {
		s = V
		goto q
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if ax != 2 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l == 0 {
		goto f
	}
	W = 0
	if 4 <= uint32(k) {
		goto F
	}
	Z = W
G:
	aa = 3
	q = z + Z<<(uint(aa)%32)
	ab = y & aa
H:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	*(*uint8)(unsafe.Add(a, uint32(q+4))) = uint8(ac)
	ad = ab - 1
	if ad != 0 {
		q = q + 8
		ab = ad
		goto H
	}
f:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4629137466983448576
	ae = z + l
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	*(*uint8)(unsafe.Add(a, uint32(ae+4))) = uint8(r)
	goto v
F:
	d = z
	X = W
I:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d+24))) = h
	*(*uint8)(unsafe.Add(a, uint32(d+20))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d+16))) = h
	*(*uint8)(unsafe.Add(a, uint32(d+12))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	Y = 4
	*(*uint8)(unsafe.Add(a, uint32(d+Y))) = uint8(h)
	A = X + Y
	if k&-4 != A {
		d = d + 32
		X = A
		goto I
	}
	if k&3 == 0 {
		goto f
	}
	Z = A
	goto G
s:
	if b < 40 {
		f = f + 12
		g = b
		k = an
		l = l + 8
		y = y + 1
		goto n
	}
	goto t
d:
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	F = 7
	goto e
}
func Fn21321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, t, D, E, i, j, F, u, f, v, w, x, y, aK, aL, G int32
	var aM, b, H, I, J, d, K, k, L, N, e, O, P, z, A, Q int32
	var B, R, S, l, n, T, U, aN, aO, aP, aQ, V, W, o, p, X int32
	var Y, Z, aa, q, g, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var r, h, am, an, ao, ap, aq, aR, s, ar, as, C, at, au, aS, av int32
	var c, aT, aU, aV, aW, aX, aY, aZ, a0, aw, ax, ay, az, aA, aB, aC int64
	var a1, a2, a3, a4, aD, aE, aF, aG, aH, aI float32
	aJ = m.G0
	t = aJ - 48
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto c
	}
	E = 12
	i = l2 + E
	j = t + E
	u = l1
	v = D
	x = 1
	F = u
	f = v
	w = x
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	G = aK<<8 | aL
	if G == 0 {
		goto d
	}
	c = *(*int64)(unsafe.Add(a, uint32(F)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	b = y
	H = G
g:
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	I = b + 4
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(I))))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c != aT+(aU<<48|aV<<56|aW<<40|aX<<32|aY<<24|aZ<<16|a0<<8) {
		goto h
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	K = 0
	k = K
	L = K
i:
	N = k + t
	e = 8
	O = b + k
	P = 12
	z = *(*int32)(unsafe.Add(a, uint32(O+P)))
	A = 16
	Q = -16711936
	*(*int32)(unsafe.Add(a, uint32(N+e))) = int32(uint32((z^base.I32_rotr(z, A))&Q)>>(uint(e)%32)) ^ base.I32_rotr(z, e)
	B = *(*int32)(unsafe.Add(a, uint32(O+A)))
	*(*int32)(unsafe.Add(a, uint32(N+P))) = int32(uint32((B^base.I32_rotr(B, A))&Q)>>(uint(e)%32)) ^ base.I32_rotr(B, e)
	R = L + 2
	if uint32(R) < uint32(d) {
		k = k + e
		L = R
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if S != 1 {
		goto j
	}
	if d == 0 {
		goto a
	}
	l = i
	n = j
	T = 0
k:
	U = 4
	aN = *(*int32)(unsafe.Add(a, uint32(l-U)))
	aO = *(*int32)(unsafe.Add(a, uint32(n-U)))
	if aN < aO {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aQ < aP {
		goto b
	}
	V = 8
	W = T + 2
	if uint32(W) < uint32(d) {
		l = l + V
		n = n + V
		T = W
		goto k
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		goto c
	}
	if base.B2i32(w == 100) == 0 {
		u = f
		v = av
		x = w + 1
		F = u
		f = v
		w = x
		goto f
	}
d:
	return 267
c:
	return 0
h:
	J = H - 1
	if J != 0 {
		b = aM + b
		H = J
		goto g
	}
	goto d
b:
	if S != 0 {
		goto l
	}
	r = i
	h = j
	am = 0
m:
	aD = *(*float32)(unsafe.Add(a, uint32(h)))
	aE = *(*float32)(unsafe.Add(a, uint32(r)))
	if base.F32_gt(aD, aE) != 0 {
		goto n
	}
	aF = aE
o:
	*(*float32)(unsafe.Add(a, uint32(h))) = aF
	an = 4
	ao = h - an
	aG = *(*float32)(unsafe.Add(a, uint32(ao)))
	aH = *(*float32)(unsafe.Add(a, uint32(r-an)))
	if base.F32_lt(aG, aH) != 0 {
		goto p
	}
	aI = aH
q:
	*(*float32)(unsafe.Add(a, uint32(ao))) = aI
	ap = 8
	aq = am + 2
	if uint32(aq) < uint32(d) {
		r = r + ap
		h = h + ap
		am = aq
		goto m
	}
r:
	aw = 56
	ax = 65280
	ay = 40
	az = 16711680
	aA = 24
	aB = 4278190080
	aC = 8
	*(*int64)(unsafe.Add(a, uint32(I))) = c<<(uint(aw)%64) | c&ax<<(uint(ay)%64) | (c&az<<(uint(aA)%64) | c&aB<<(uint(aC)%64)) | (int64(uint64(c)>>(uint(aC)%64))&aB | int64(uint64(c)>>(uint(aA)%64))&az | (int64(uint64(c)>>(uint(ay)%64))&ax | int64(uint64(c)>>(uint(aw)%64))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aR != 0 {
		goto s
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	goto a
t:
	o = i
	p = j
	X = 0
u:
	Y = 4
	a1 = *(*float32)(unsafe.Add(a, uint32(o-Y)))
	a2 = *(*float32)(unsafe.Add(a, uint32(p-Y)))
	if base.F32_lt(a1, a2) != 0 {
		goto b
	}
	a3 = *(*float32)(unsafe.Add(a, uint32(o)))
	a4 = *(*float32)(unsafe.Add(a, uint32(p)))
	if base.F32_gt(a3, a4) != 0 {
		goto b
	}
	Z = 8
	aa = X + 2
	if uint32(aa) < uint32(d) {
		o = o + Z
		p = p + Z
		X = aa
		goto u
	}
	goto a
j:
	if d == 0 {
		goto a
	}
	goto t
l:
	q = i
	g = j
	ab = 0
v:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad < ac {
		goto w
	}
	ae = ad
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	af = 4
	ag = g - af
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(q-af)))
	if ah < ai {
		goto y
	}
	aj = ai
z:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aj
	ak = 8
	al = ab + 2
	if uint32(al) < uint32(d) {
		q = q + ak
		g = g + ak
		ab = al
		goto v
	}
	goto r
w:
	ae = ac
	goto x
y:
	aj = ah
	goto z
n:
	aF = aD
	goto o
p:
	aI = aG
	goto q
s:
	s = 8
	ar = 0
A:
	as = 4
	C = *(*int32)(unsafe.Add(a, uint32(s+t)))
	at = 8
	*(*int32)(unsafe.Add(a, uint32(b+s+as))) = int32(uint32((C^base.I32_rotr(C, int32(16)))&-16711936)>>(uint(at)%32)) ^ base.I32_rotr(C, at)
	au = ar + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(au) < uint32(aS) {
		s = s + as
		ar = au
		goto A
	}
	goto e
	goto e
}
func Fn22164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, an, b, ao, ap, K, aq, ar, as, at, au, av, L, j, N, k int32
	var O, aw, l, ax, s, ay, P, t, u, Q, v, w, R, S, T, x int32
	var U, y, az, V, W, X, z, A, e, d, aA, h, aB, aC, n, aD int32
	var B, aE, Y, C, D, Z, E, F, aa, ab, ac, G, ad, H, aF, I int32
	var aG, ae, aH, aI, o, aJ, af, aK, aL, aM, aN, p, aO, q, aP, aQ int32
	var r, aR, aS, ag, ah, aT, ai, aU, aj, i, ak, aV, aW, aX, f, al int32
	var aY, g, aZ, am, a0, a1, a2, a3, c int32
	var a4, a5, a6, a7, a8, a9, ba, bb int64
	J = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao != 922961 {
		c = 43
		goto a
	}
	if l0 == 0 {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ap&8 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if K != 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, _consts[115]))
	if as <= 0 {
		goto d
	}
p:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	Fn21527(m, l0, 8502113, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
d:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if av == 0 {
		goto h
	}
	L = J
	j = 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = N + j
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O == 0 {
		goto c
	}
	aw = Fn28015(m, l2, O)
	a = m.M
	if aw != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if l == 0 {
		goto i
	}
	if s == 0 {
		goto i
	}
	ay = Fn28015(m, l, s)
	a = m.M
	P = base.B2i32(ay == 0)
s:
	if P == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+8)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	Q = 0
	if t == Q {
		goto j
	}
	if u == 0 {
		goto j
	}
	v = t
	w = u
	R = Q
t:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = R | base.I32_extend8_s(S^T)
	if T == 0 {
		y = x
		goto k
	}
	U = 1
	if S != 0 {
		v = v + U
		w = w + U
		R = x
		goto t
	}
	y = x
k:
	if y != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = az
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + V
	c = 0
a:
	m.G0 = b + 80
	return c
o:
	aq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aq <= 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < ar {
		goto p
	}
	goto d
e:
	return 0
h:
	g = 0
	if l0 == g {
		c = g
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aZ&8 == 0 {
		c = g
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if am != 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[115]))
	if a2 <= 0 {
		c = g
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn21527(m, l0, 8565073, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	c = g
	goto a
x:
	if X == 0 {
		goto h
	}
	z = 0
	A = z
	e = z
	d = z
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = aA + e
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB != 0 {
		f = d
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h+108))))
	if aC&1 == 0 {
		f = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if l3 == 0 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if n == 0 {
		goto l
	}
	if B == 0 {
		goto l
	}
	aE = Fn28015(m, n, B)
	a = m.M
	Y = base.B2i32(aE == 0)
A:
	if Y == 0 {
		f = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+8)))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	Z = 0
	if C == Z {
		goto m
	}
	if D == 0 {
		goto m
	}
	E = C
	F = D
	aa = Z
B:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = aa | base.I32_extend8_s(ab^ac)
	if ac == 0 {
		H = G
		goto n
	}
	ad = 1
	if ab != 0 {
		E = E + ad
		F = F + ad
		aa = G
		goto B
	}
	H = G
n:
	if H != 0 {
		f = d
		goto b
	}
C:
	if d == 0 {
		goto D
	}
	I = d
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = Fn21610(m, aG+e+36, 32, l2, I, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	if ae != 0 {
		c = ae
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = aI + e
	a4 = *(*int64)(unsafe.Add(a, uint32(o+68)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a6 = *(*int64)(unsafe.Add(a, uint32(o+76)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a8 = *(*int64)(unsafe.Add(a, uint32(o+84)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	ba = *(*int64)(unsafe.Add(a, uint32(o+92)))
	bb = *(*int64)(unsafe.Add(a, uint32(b+72)))
	if a4^a5|(a6^a7)|(a8^a9|(ba^bb)) != 0 {
		f = I
		goto b
	}
	if l0 == 0 {
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aJ&8 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if af != 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, _consts[115]))
	if aM <= 0 {
		goto f
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn21527(m, l0, 8575948, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
f:
	p = 0
	aO = *(*int32)(unsafe.Add(a, _consts[116]))
	q = m.T0[aO].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = aQ + e
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if q == 0 {
		goto H
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aR != 0 {
		i = p
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aS != 0 {
		i = p
		goto g
	}
	ag = Fn28022(m, q)
	a = m.M
	if uint32(ag) < 3 {
		i = p
		goto g
	}
	ah = q + ag
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ah-1))))
	if aT != 71 {
		i = p
		goto g
	}
	ai = 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ah-ai))))
	if aU == 58 {
		goto I
	}
	aj = 0
J:
	i = aj
g:
	ak = r + 108
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aW = aV&253 | i
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aX + e
	c = 0
	goto a
c:
	W = L + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(W) < uint32(X) {
		L = W
		j = j + 112
		goto q
	}
	goto x
r:
	if l != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if ax != 0 {
		goto c
	}
	V = N
	goto u
i:
	P = base.B2i32(l|s == 0)
	goto s
j:
	y = base.B2i32(t|u != 0)
	goto k
b:
	al = A + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(al) < uint32(aY) {
		A = al
		e = e + 112
		d = f
		goto y
	}
	goto h
z:
	if n != 0 {
		f = d
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aD != 0 {
		f = d
		goto b
	}
	goto C
l:
	Y = base.B2i32(n|B == 0)
	goto A
m:
	H = base.B2i32(C|D != 0)
	goto n
D:
	aF = Fn28022(m, l2)
	a = m.M
	I = aF
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aK <= 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < aL {
		goto G
	}
	goto f
H:
	c = 27
	goto a
I:
	aj = ai
	goto J
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a0 <= 0 {
		c = g
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < a1 {
		goto w
	}
	c = g
	goto a
}
func Fn22760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, l, aq, ar, as, at, D, d, f, au, b, n, g, h, av, E int32
	var aw, o, ax, F, ay, q, G, az, H, aA, r, I, aB, aC, s, J int32
	var K, aD, aE, t, aF, aG, u, L, aH, aI, v, N, O, P, i, Q int32
	var R, S, T, U, V, W, X, c, w, aJ, j, x, Y, y, Z, aa int32
	var z, ab, ac, e, p, A, ad, B, ae, aK, C, af, ag, k, aL, aM int32
	var ah, ai, aj, ak, aN, aO, al, am, aP, aQ, aR, an, ao int32
	ap = m.G0
	l = ap - 208
	m.G0 = l
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+124))
	if as == 8 {
		at = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if at == 12 {
			D = 16
		} else {
			D = 1
		}
		d = D
	} else {
		d = 1
	}
	f = aq + 4096
	au = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	n = 0
	for {
		g = n + l
		h = n + au
		av = *(*int32)(unsafe.Add(a, uint32(h+128)))
		E = -64
		aw = int32(*(*int16)(unsafe.Add(a, uint32(b-E))))
		o = av * (d * aw)
		ax = *(*int32)(unsafe.Add(a, uint32(h+192)))
		F = 96
		ay = int32(*(*int16)(unsafe.Add(a, uint32(b+F))))
		q = ax * (d * ay)
		G = (o - q) * 7223
		az = *(*int32)(unsafe.Add(a, uint32(h-E)))
		H = 32
		aA = int32(*(*int16)(unsafe.Add(a, uint32(b+H))))
		r = az * (d * aA)
		I = q + r
		aB = *(*int32)(unsafe.Add(a, uint32(h)))
		aC = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		s = aB*(d<<13*aC) | 2048
		J = I*10438 + s
		K = G + q*-637 + J
		aD = *(*int32)(unsafe.Add(a, uint32(h+160)))
		aE = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		t = aD * (d * aE)
		aF = *(*int32)(unsafe.Add(a, uint32(h+H)))
		aG = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		u = aF * (d * aG)
		L = (t + u) * 5027
		aH = *(*int32)(unsafe.Add(a, uint32(h+F)))
		aI = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
		v = aH * (d * aI)
		N = (v + u) * 7663
		O = (u - v) * 1395
		P = L + (N - O)
		i = 12
		*(*int32)(unsafe.Add(a, uint32(g+168))) = (K - P) >> (uint(i) % 32)
		*(*int32)(unsafe.Add(a, uint32(g))) = (K + P) >> (uint(i) % 32)
		Q = (r - o) * 2578
		R = Q + (o*-15083 + s) + G
		S = (v + t) * -11295
		T = S + (O + N)
		*(*int32)(unsafe.Add(a, uint32(g+140))) = (R - T) >> (uint(i) % 32)
		U = 28
		*(*int32)(unsafe.Add(a, uint32(g+U))) = (T + R) >> (uint(i) % 32)
		V = Q + r*-20239 + J
		W = L + t*15326 + S
		*(*int32)(unsafe.Add(a, uint32(g+112))) = (V - W) >> (uint(i) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+56))) = (W + V) >> (uint(i) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+84))) = ((o-I)*11585 + s) >> (uint(i) % 32)
		X = n + 4
		if X != U {
			b = b + 2
			n = X
			continue
		}
		break
		break
	}
	c = l
	w = 0
	for {
		aJ = *(*int32)(unsafe.Add(a, uint32(l3+w)))
		j = aJ + l4<<1
		x = *(*int32)(unsafe.Add(a, uint32(c+12)))
		Y = 4
		y = *(*int32)(unsafe.Add(a, uint32(c+Y)))
		Z = (x + y) * 7663
		aa = (y - x) * 1395
		z = *(*int32)(unsafe.Add(a, uint32(c+20)))
		ab = (z + y) * 5027
		ac = Z - aa + ab
		e = 16
		p = *(*int32)(unsafe.Add(a, uint32(c+e)))
		A = *(*int32)(unsafe.Add(a, uint32(c+24)))
		ad = (p - A) * 7223
		B = *(*int32)(unsafe.Add(a, uint32(c+8)))
		ae = A + B
		aK = *(*int32)(unsafe.Add(a, uint32(c)))
		C = aK<<13 + 65536
		af = ae*10438 + C
		ag = ad + A*-637 + af
		k = 32766
		aL = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ac+ag)>>(uint(e)%32))&k))))
		*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aL)
		aM = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ag-ac)>>(uint(e)%32))&k))))
		*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(aM)
		ah = (x + z) * -11295
		ai = ah + (aa + Z)
		aj = (B - p) * 2578
		ak = aj + (p*-15083 + C) + ad
		aN = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ai+ak)>>(uint(e)%32))&k))))
		*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aN)
		aO = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ak-ai)>>(uint(e)%32))&k))))
		*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(aO)
		al = ab + z*15326 + ah
		am = aj + B*-20239 + af
		aP = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(al+am)>>(uint(e)%32))&k))))
		*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(aP)
		aQ = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(am-al)>>(uint(e)%32))&k))))
		*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(aQ)
		aR = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32((p-ae)*11585+C)>>(uint(e)%32))&k))))
		*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aR)
		an = 28
		ao = w + Y
		if ao != an {
			c = c + an
			w = ao
			continue
		}
		break
		break
	}
	m.G0 = l + 208
	return
}
func Fn22775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, t, ai, i, aj, ak, al, y, d, am, g, b, z, e, h, A int32
	var B, l, an, ao, ap, aq, ar, as, n, j, u, at, au, av, C, aw int32
	var ax, D, E, F, ay, az, G, aA, aB, H, aC, aD, I, J, aE, K int32
	var L, o, N, O, P, Q, R, S, v, w, aF, f, c, x, T, p int32
	var aG, aH, aI, aJ, aK, q, k, aL, U, aM, V, W, X, Y, Z, aa int32
	var ab, r, s, aN, aO, ac, ad, aP, aQ, ae, af, ag int32
	ah = m.G0
	t = ah - 128
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = ai + 4096
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+124))
	if ak == 8 {
		goto c
	}
	d = 1
d:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	g = 0
	b = l2
	z = 9
e:
	if g != 16 {
		goto f
	}
g:
	R = 1
	S = z - R
	if uint32(R) < uint32(S) {
		g = g + 4
		b = b + 2
		z = S
		goto e
	}
	v = 0
	w = l3
h:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	f = aF + l4<<1
	c = v + t
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x|T != 0 {
		k = T
		goto a
	}
	p = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aG != 0 {
		k = p
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aH != 0 {
		k = p
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aI != 0 {
		k = p
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aJ != 0 {
		k = p
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(aK+8)>>3)&32766))))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	ae = q
	af = 6
i:
	*(*uint16)(unsafe.Add(a, uint32(f+af))) = uint16(ae)
	ag = v + 32
	if ag != 128 {
		v = ag
		w = w + 4
		goto h
	}
	return
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if al == 12 {
		goto j
	}
	y = 1
k:
	d = y
	goto d
j:
	y = 16
	goto k
f:
	e = g + am
	h = g + t
	A = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if (A|B)&65535 != 0 {
		j = B
		goto b
	}
	l = 0
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if an != 0 {
		j = l
		goto b
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if ao != 0 {
		j = l
		goto b
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if ap != 0 {
		j = l
		goto b
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if aq != 0 {
		j = l
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	n = ar * (d << 1 * as)
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = n
	*(*int32)(unsafe.Add(a, uint32(h+32))) = n
	P = n
	Q = 96
l:
	*(*int32)(unsafe.Add(a, uint32(t+(Q+g)))) = P
	goto g
b:
	u = 96
	at = int32(*(*int16)(unsafe.Add(a, uint32(b+u))))
	au = *(*int32)(unsafe.Add(a, uint32(e+192)))
	av = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	C = (at*au*-6270 + av*base.I32_extend16_s(j)*15137) * d
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	D = aw * (d << 14 * ax)
	E = 4096
	F = C + D + E
	ay = *(*int32)(unsafe.Add(a, uint32(e+160)))
	az = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	G = ay * (d * az)
	aA = *(*int32)(unsafe.Add(a, uint32(e+224)))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	H = aA * (d * aB)
	aC = *(*int32)(unsafe.Add(a, uint32(e+u)))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	I = aC * (d * aD)
	J = 32
	aE = *(*int32)(unsafe.Add(a, uint32(e+J)))
	K = aE * (d * A)
	L = G*-4926 + H*-4176 + I*7373 + K*20995
	o = 13
	*(*int32)(unsafe.Add(a, uint32(h))) = (F + L) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(h+u))) = (F - L) >> (uint(o) % 32)
	N = D - C + E
	O = G*11893 + H*-1730 + I*-17799 + K*8697
	*(*int32)(unsafe.Add(a, uint32(h+J))) = (N + O) >> (uint(o) % 32)
	P = (N - O) >> (uint(o) % 32)
	Q = 64
	goto l
a:
	aL = *(*int32)(unsafe.Add(a, uint32(c+24)))
	U = aL*-6270 + k*15137
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aM << 14
	W = 131072
	X = U + V + W
	Y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = Y*-4176 + x*20995 + Z*-4926 + aa*7373
	r = 17
	s = 32766
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(X+ab)>>(uint(r)%32))&s))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(X-ab)>>(uint(r)%32))&s))))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aO)
	ac = V - U + W
	ad = Y*-1730 + x*8697 + Z*11893 + aa*-17799
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(ac+ad)>>(uint(r)%32))&s))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(aP)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(ac-ad)>>(uint(r)%32))&s))))
	ae = aQ
	af = 4
	goto i
}
func Fn22806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, i, d, b, c, r, G, ay, az, H, aA, I, s, J, t, K int32
	var L, aB, N, aC, aD, aE, O, e, P, Q, aF, aG, u, R, S, T int32
	var U, V, W, X, aH, aI, v, k, w, x, Y, Z, aa, ab, y, aJ int32
	var j, aK, ac, ad, aL, aM, aN, l, ae, af, ag, ah, ai, aj, n, ak int32
	var al, z, aO, am, A, f, an, aP, g, o, aQ, aR, aS, B, ao, C int32
	var ap, aT, aq, ar, D, h, as, aU, p, aV, at, aW, aX, E, au, F int32
	var av, aY, aw, ax int32
	q = 0
	if l3 <= q {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = i << 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c <= 0 {
		goto c
	}
	if i != 0 {
		goto d
	}
	ai = b + 72
	aj = b + 84
	n = c & 3
	ak = c & 2147483644
	al = base.B2i32(uint32(c) < 4)
	z = q
e:
	aO = *(*int32)(unsafe.Add(a, uint32(l2+z<<2)))
	if d != 0 {
		goto f
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am != 0 {
		goto h
	}
	D = 0
	if al == D {
		goto i
	}
	au = D
j:
	F = ai + au<<2
	av = n
k:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aw = av - 1
	if aw != 0 {
		F = F + 4
		av = aw
		goto k
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = base.B2i32(am == 0)
	ax = z + 1
	if ax != l3 {
		z = ax
		goto e
	}
a:
	return
c:
	r = l2
	G = l3
l:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if d != 0 {
		goto m
	}
n:
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = base.B2i32(az == 0)
	H = G - 1
	if H != 0 {
		r = r + 4
		G = H
		goto l
	}
	goto a
m:
	base.MemoryFill(m, ay, int32(0), d)
	goto n
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	I = b + 72
	s = 1
	J = i - s
	t = q
o:
	K = t << 2
	L = l2 + K
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if d != 0 {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	aC = *(*int32)(unsafe.Add(a, uint32(K+l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = 0
r:
	P = aC + e<<1
	if O != 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I+e<<2)))
	u = 1
	R = aG
	S = P
	T = c
	U = N
t:
	V = 1
	W = 2
	X = e << (uint(W) % 32)
	aH = *(*int32)(unsafe.Add(a, uint32(aD+X)))
	aI = *(*int32)(unsafe.Add(a, uint32(X+aE)))
	v = 0
	k = U
	w = R
	x = S
	Y = v
	Z = v
	aa = v
	ab = i
u:
	y = w + u<<(uint(W)%32)
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	j = 1
	aK = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(aA+(aa+aJ+8)>>4<<(uint(j)%32)+aK<<(uint(j)%32)))))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(aI+ac<<(uint(j)%32)))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aM = ad + aL
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aM)
	aN = int32(*(*int16)(unsafe.Add(a, uint32(aH+ad<<(uint(j)%32)))))
	l = ac - aN
	*(*int32)(unsafe.Add(a, uint32(w))) = l*3 + Y
	ae = l*5 + Z
	af = ab - j
	if af != 0 {
		k = k + u<<(uint(V)%32)
		w = y
		x = x + T<<(uint(V)%32)
		Y = ae
		Z = l
		aa = l * 7
		ab = af
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	ag = e + 1
	if ag != c {
		e = ag
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = base.B2i32(O == 0)
	ah = t + 1
	if ah != l3 {
		t = ah
		goto o
	}
	goto a
p:
	base.MemoryFill(m, aB, int32(0), d)
	goto q
s:
	Q = 2
	aF = *(*int32)(unsafe.Add(a, uint32(I+e<<(uint(Q)%32))))
	u = -1
	R = aF + i<<(uint(Q)%32) + 4
	S = P + J*c<<(uint(s)%32)
	T = 0 - c
	U = N + J<<(uint(s)%32)
	goto t
f:
	base.MemoryFill(m, aO, int32(0), d)
	goto g
h:
	A = 0
	if al == A {
		goto v
	}
	ao = A
w:
	C = ai + ao<<2
	ap = n
x:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(aT+aq))) = 0
	ar = ap - 1
	if ar != 0 {
		C = C + aq
		ap = ar
		goto x
	}
	goto b
v:
	f = aj
	an = A
y:
	aP = *(*int32)(unsafe.Add(a, uint32(f-12)))
	g = 4
	o = 0
	*(*int32)(unsafe.Add(a, uint32(aP+g))) = o
	aQ = *(*int32)(unsafe.Add(a, uint32(f-8)))
	*(*int32)(unsafe.Add(a, uint32(aQ+g))) = o
	aR = *(*int32)(unsafe.Add(a, uint32(f-g)))
	*(*int32)(unsafe.Add(a, uint32(aR+g))) = o
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aS+g))) = o
	B = an + g
	if ak != B {
		f = f + 16
		an = B
		goto y
	}
	if n == 0 {
		goto b
	}
	ao = B
	goto w
i:
	h = aj
	as = D
z:
	aU = *(*int32)(unsafe.Add(a, uint32(h-12)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	aV = *(*int32)(unsafe.Add(a, uint32(h-8)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = p
	at = 4
	aW = *(*int32)(unsafe.Add(a, uint32(h-at)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = p
	E = as + at
	if ak != E {
		h = h + 16
		as = E
		goto z
	}
	if n == 0 {
		goto b
	}
	au = E
	goto j
}
func Fn23806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, b, e, cs, f, aE, aF, aG, U, ct, o, p, cu, cv, aH, cw int32
	var aI, V, W, cx, aJ, aK, q, cy, aL, X, Y, cz, aM, aN, Z, C int32
	var r, cA, aa, ab, aO, cB, cC, cD, aP, s, cE, ac, t, cF, cG, cH int32
	var j, g, c, k, H, u, ad, aQ, ae, af, aR, cI, ag, aS, aT, aU int32
	var aV, aW, aX, h, i, aY, cJ, aZ, cK, a0, cL, a1, cM, a2, cN, a3 int32
	var cO, a4, cP, a5, cQ, I, a6, cR, cS, cT, cU, a7, J, K, a8, a9 int32
	var ba, ah, bb, cV, ai, bc, cW, cX, v, bd, be, cY, bf, bg, cZ, bh int32
	var bi, c0, bj, bk, c1, bl, L, bm, bn, bo, bp, bq, br, aj, bs, c2 int32
	var bt, ak, bu, bv, bw, bx, D, al, by, E, F, am, bz, bA, bB, w int32
	var bC, bD, bE, an, bF, ao, ap, c3, bG, bH, bI, bJ, bK, bL, N, l int32
	var n, bM, c4, bN, c5, bO, c6, bP, c7, bQ, c8, bR, c9, bS, da, O int32
	var db, bT, bU, dc, aq, dd, bV, ar, de, P, bW, bX, bY, df, bZ, dg int32
	var dh, as, at, au, b0, b1, av, di, aw, b2, b3, dj, dk, dl, dm, b4 int32
	var dn, b5, x, y, b6, do, G, b7, b8, Q, dp, dq, dr, ax, b9, d int32
	var ds, z, dt, ca, cb, cc, A, R, S, du, cd, ce, cf, cg, dv, ch int32
	var ay, ci, dw, dx, az, T, cj, ck, cl, aA, dy, cm, cn, co, dz, dA int32
	var B, dB, aB, dC, cp, cq, dD, dE, dF, dG, dH, aC, cr, dI, dJ, dK int32
	var dL int32
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l2 == aD {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = l2 + 60
	cs = m.G0
	f = cs - 16
	m.G0 = f
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aF&48 != 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aF)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	j = b + 9
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = f + 8
	k = f + 12
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	u = g - H
	if u <= 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cT + u
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cU | 2048
	a7 = 1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J <= a7 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	if H < 0 {
		goto e
	}
	K = a7
t:
	if u == 1 {
		D = j
		al = K
		by = 0
		goto u
	}
	a8 = g + (H ^ -1)
	a9 = 3
	ba = a8 & a9
	if uint32(a9) <= uint32(u-2) {
		goto v
	}
	bp = j
	bq = K
w:
	br = ba
	aj = bp
	bs = bq
x:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if c2 != 0 {
		goto y
	}
	ak = bs
z:
	bu = 1
	bv = br - bu
	if bv != 0 {
		br = bv
		aj = aj + bu
		bs = ak
		goto x
	}
	bw = ak
A:
	bx = u - 1
	D = j + bx
	al = bw
	by = bx
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = u - by
	am = F - 1
	if am == 0 {
		goto B
	}
	bU = am << 2
	dc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[117])))
	aq = int32(uint32(dc*int32(uint32(E)>>(uint(am)%32))) >> 17)
	dd = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[118])))
	if aq*dd != E {
		goto C
	}
	bV = al
D:
	ar = int32(uint32(aq*6554) >> 16)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ar*-10+aq)+uint32(_consts[119]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + de
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P <= 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	bW = 1 - F
	if P-bW <= 0 {
		goto b
	}
	bX = 1
	bY = 2
	df = *(*int32)(unsafe.Add(a, uint32(bW<<(uint(bY)%32))+uint32(_consts[118])))
	bZ = F << (uint(bY) % 32)
	dg = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[118])))
	dh = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[117])))
	as = D + bX
	at = b + 9
	au = P - bX
	b0 = ar
E:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	av = int32(uint32(int32(uint32(b1)>>(uint(F)%32))*dh) >> 17)
	di = (b1-av*dg)*df + b0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(di)
	if au <= 0 {
		goto b
	}
	aw = 1
	b2 = at + aw
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(av)
	b3 = au - aw
	if 0 < F+b3 {
		as = as + aw
		at = b2
		au = b3
		b0 = av
		goto E
	}
b:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk == 0 {
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dl | 32
f:
	Fn23944(m, b, e, f+8, f+12)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto h
	}
	b4 = f + 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dn&112 != 0 {
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if b5&1 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if b5 != 0 {
		goto k
	}
	if x != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
a:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B != 0 {
		goto F
	}
G:
	m.G0 = f + 16
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	dD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if dD != 1 {
		goto d
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+9)))
	if dE != 1 {
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(cp)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+8)))
	if int32(uint32(dG)>>7) != 0 {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	dI = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dH + dI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+8)))
	if dJ != 0 {
		goto H
	}
l:
	Fn24939(m, aC)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
d:
	return l0
q:
	aG = f + 12
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U&16 != 0 {
		goto I
	}
J:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if o <= p {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(U)
	q = b + 9
	if p <= 49 {
		goto L
	}
	aL = p
M:
	X = q
	Y = b + 9
N:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cz)
	aM = 1
	aN = X + aM
	if uint32(aN) < uint32(q+aL) {
		X = aN
		Y = Y + aM
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 49 < Z {
		t = Z
		goto c
	}
	C = Z
O:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[120]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r <= C {
		goto g
	}
	if C <= 0 {
		goto P
	}
	aa = 1
	ab = r + q - aa
	aO = C - r + aa
	if aO != aa {
		goto Q
	}
R:
	if uint32(ab) < uint32(q) {
		goto S
	}
	aP = b + 8
	s = r
T:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(s+aP))))
	if cE != 0 {
		t = s
		goto c
	}
	if s == 1 {
		t = s
		goto c
	}
	ac = s - 1
	if uint32(q) <= uint32(aP+ac) {
		s = ac
		goto T
	}
	t = ac
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	cG = cF&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cG)
	goto a
I:
	ct = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ct | 1073741952
	goto J
K:
	if b == b {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cv)
	if o < 2 {
		goto g
	}
	aH = b + 10
	if uint32(o) <= 49 {
		goto U
	}
	aI = o
V:
	V = aH
	W = aH
W:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cx)
	aJ = 1
	aK = V + aJ
	if uint32(aK) < uint32(aI+(b+9)) {
		V = aK
		W = W + aJ
		goto W
	}
	goto g
U:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[120]))))
	aI = cw
	goto V
L:
	if p == 0 {
		C = p
		goto O
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[120]))))
	aL = cy
	goto M
P:
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cA)
	t = 1
	goto c
Q:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cC = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[118])))
	cD = base.I32_rem_u_s(cB, cC)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cD)
	goto R
S:
	t = r
	goto c
r:
	ad = b + 9
	if j != ad {
		goto X
	}
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if cR == 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cS | 2080
	goto f
X:
	if g <= 0 {
		goto m
	}
	aQ = g & 7
	if aQ == 0 {
		goto Z
	}
	ae = j
	af = ad
	aR = aQ
aa:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(cI)
	ag = 1
	aS = ae + ag
	aT = af + ag
	aU = aR - ag
	if aU != 0 {
		ae = aS
		af = aT
		aR = aU
		goto aa
	}
	aV = aS
	aW = aT
	aX = g & -8
ab:
	if uint32(g) < 8 {
		goto m
	}
	h = aV
	i = aW
	aY = aX + 8
ac:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cJ)
	aZ = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(h+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(i+aZ))) = uint8(cK)
	a0 = 2
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h+a0))))
	*(*uint8)(unsafe.Add(a, uint32(i+a0))) = uint8(cL)
	a1 = 3
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(h+a1))))
	*(*uint8)(unsafe.Add(a, uint32(i+a1))) = uint8(cM)
	a2 = 4
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(h+a2))))
	*(*uint8)(unsafe.Add(a, uint32(i+a2))) = uint8(cN)
	a3 = 5
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h+a3))))
	*(*uint8)(unsafe.Add(a, uint32(i+a3))) = uint8(cO)
	a4 = 6
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h+a4))))
	*(*uint8)(unsafe.Add(a, uint32(i+a4))) = uint8(cP)
	a5 = 7
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+a5))))
	*(*uint8)(unsafe.Add(a, uint32(i+a5))) = uint8(cQ)
	I = 8
	a6 = aY - I
	if I < a6 {
		h = h + I
		i = i + I
		aY = a6
		goto ac
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	goto Y
Z:
	aV = j
	aW = ad
	aX = g
	goto ab
v:
	v = j
	bd = K
	be = a8 & -4
ad:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cY != 0 {
		goto ae
	}
	bg = bd
af:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if cZ != 0 {
		goto ag
	}
	bi = bg
ah:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if c0 != 0 {
		goto ai
	}
	bk = bi
aj:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if c1 != 0 {
		goto ak
	}
	L = bk
al:
	bm = 4
	bn = v + bm
	bo = be - bm
	if bo != 0 {
		v = bn
		bd = L
		be = bo
		goto ad
	}
	if ba == 0 {
		bw = L
		goto A
	}
	bp = bn
	bq = L
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cX)
	goto f
e:
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cW | 32
	goto n
am:
	if J == 1 {
		goto e
	}
	if 0 < g {
		goto an
	}
ao:
	if J == 0 {
		goto n
	}
	goto e
s:
	if H < 0 {
		goto am
	}
	K = J
	goto t
an:
	ah = j
	bb = g + 1
ap:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cV != 0 {
		goto aq
	}
	ai = 1
	bc = bb - ai
	if ai < bc {
		ah = ah + ai
		bb = bc
		goto ap
	}
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto e
ae:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	bg = bf
	goto af
ag:
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	bi = bh
	goto ah
ai:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	bk = bj
	goto aj
ak:
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	L = bl
	goto al
y:
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	ak = bt
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(dj)
	goto b
B:
	if 5 <= uint32(E) {
		goto ar
	}
	if E == 0 {
		goto as
	}
	bB = 3
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
as:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	bC = b + 9
	bD = w & 7
	if bD == 0 {
		goto au
	}
	bE = D
	an = bC
	bF = bD
av:
	ao = 1
	ap = bE + ao
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(c3)
	bG = an + ao
	bH = bF - ao
	if bH != 0 {
		bE = ap
		an = bG
		bF = bH
		goto av
	}
	bI = ap
	bJ = bG
	bK = w & -8
aw:
	if uint32(w) < 8 {
		goto b
	}
	bL = bK + 8
	N = 0
ax:
	l = bJ + N
	n = bI + N
	bM = 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bM))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c4)
	bN = 2
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bN))))
	*(*uint8)(unsafe.Add(a, uint32(l+bM))) = uint8(c5)
	bO = 3
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bO))))
	*(*uint8)(unsafe.Add(a, uint32(l+bN))) = uint8(c6)
	bP = 4
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bP))))
	*(*uint8)(unsafe.Add(a, uint32(l+bO))) = uint8(c7)
	bQ = 5
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bQ))))
	*(*uint8)(unsafe.Add(a, uint32(l+bP))) = uint8(c8)
	bR = 6
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n+bR))))
	*(*uint8)(unsafe.Add(a, uint32(l+bQ))) = uint8(c9)
	bS = 7
	da = int32(*(*uint8)(unsafe.Add(a, uint32(n+bS))))
	*(*uint8)(unsafe.Add(a, uint32(l+bR))) = uint8(da)
	O = 8
	db = int32(*(*uint8)(unsafe.Add(a, uint32(n+O))))
	*(*uint8)(unsafe.Add(a, uint32(l+bS))) = uint8(db)
	bT = bL - O
	if O < bT {
		bL = bT
		N = N + O
		goto ax
	}
	goto b
ar:
	bz = 5
	if E != bz {
		goto ay
	}
	bA = al + bz
az:
	bB = bA
	goto at
ay:
	bA = 7
	goto az
au:
	bI = D
	bJ = bC
	bK = w
	goto aw
C:
	bV = 1
	goto D
h:
	return 0
k:
	if x < 2 {
		goto a
	}
	y = b + 9
	b6 = x - 1
	do = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = 0
aA:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(G+b+9))))
	if int32(uint32(int32(uint32(b7)>>1)*26215)>>17)*-10 != 0-b7 {
		goto aB
	}
	b8 = G + 1
	if b6 != b8 {
		G = b8
		goto aA
	}
	Q = b6
aC:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if dp != 0 {
		goto aD
	}
	d = Q
aE:
	if x <= 49 {
		goto aF
	}
	z = x
aG:
	if d != 0 {
		goto aH
	}
i:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dz + d
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dA - d
	*(*int32)(unsafe.Add(a, uint32(b4))) = d
	goto a
aB:
	if G == 0 {
		goto a
	}
	Q = G
	goto aC
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = dq - (do + dr) + 1
	if ax <= 0 {
		goto a
	}
	if Q < ax {
		goto aI
	}
	b9 = ax
aJ:
	d = b9
	goto aE
aI:
	b9 = Q
	goto aJ
aF:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[120]))))
	z = ds
	goto aG
aH:
	if d == z {
		goto aK
	}
	if 49 < d {
		goto aL
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[120]))))
	cb = 1
	cc = ca - cb
	A = d - cc
	if A != cb {
		goto aM
	}
	R = ca
aN:
	if R < z {
		goto aO
	}
aP:
	goto i
aK:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(dt)
	goto i
aM:
	ce = A << 2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[117])))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[120]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(y+cg))))
	ch = int32(uint32(cf*int32(uint32(dv)>>(uint(A)%32))) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ch)
	ay = 1 - A
	ci = z - (d + ay)
	if ci <= 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[118])))
	dx = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[118])))
	az = d ^ -1 + z
	T = y
	cj = ch
	ck = ci
aQ:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(T+(cg+1)))))
	aA = int32(uint32(int32(uint32(cl)>>(uint(A)%32))*cf) >> 17)
	dy = (cl-aA*dx)*dw + cj
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dy)
	if az <= 0 {
		goto o
	}
	cm = 1
	cn = T + cm
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(aA)
	co = ck - A - ay
	if 0 < co {
		az = az - cm
		T = cn
		cj = aA
		ck = co
		goto aQ
	}
o:
	goto i
aL:
	R = d
	goto aN
aO:
	S = y
aR:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(S+R))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(du)
	cd = S + 1
	if uint32(cd+R) < uint32(y+z) {
		S = cd
		goto aR
	}
	goto aP
F:
	if B&221 == 0 {
		aB = B
		goto p
	}
	if B&1073741824 != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	dB = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(dB)
	aB = B
p:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dC | aB
	goto G
aS:
	aB = B & -1073741825
	goto p
H:
	Fn25474(m, cr)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto h
	}
	goto l
	goto l
}
func Fn24938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, U, c, V, W, X, Y, Z, d, aa, B, ab, p, ac, b, ad int32
	var ae, af, C, ag, ah, ai, aj, D, ak, j, al, k, am, an, q, E int32
	var ao, ap, g, h, aq, r, s, t, u, F, v, G, ar, as, H, I int32
	var at, w, x, e, au, av, aw, J, K, ax, f, ay, az, aA, aB, aC int32
	var L, aD, aE, aF, aG, aH, N, y, aI, aJ, aK, aL, aM, aN, O, P int32
	var aO, Q, l, aP, n, aQ, aR, aS, aT, R, aU, o, aV, z, aW, aX int32
	var aY, i int32
	var S, T, aZ int64
	A = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A < V {
		i = A
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[121]))
	if W == 2 {
		goto g
	}
	X = Fn26563(m, 25707596)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Z {
		goto e
	}
	d = Fn25472(m, 32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 17017
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23941868
	*(*int32)(unsafe.Add(a, _consts[122])) = d
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab <= 0 {
		goto k
	}
	y = d
l:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.T0[aJ].(func(*base.Module, int32))(m, y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, _consts[123])) = aM
	Fn26564(m, 25707596)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	P = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P < aO {
		i = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Q != 0 {
		goto o
	}
	l = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		goto q
	}
	aP = Fn28022(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
r:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23942136
	aZ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ
	n = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn26561(m, 25707488)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aR != 0 {
		goto s
	}
t:
	aT = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn27846(m, aT)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if R != 0 {
		goto u
	}
v:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aV <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23942136
	z = 0
	if o == z {
		i = z
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.T0[aX].(func(*base.Module, int32))(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	i = z
c:
	m.G0 = c + 32
	return i
g:
	O = *(*int32)(unsafe.Add(a, _consts[123]))
	if O <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	i = 0
	goto c
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
	goto e
x:
	Fn24990(m, 16, 17016)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
k:
	p = Fn25395(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = Fn25472(m, 124)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if p == 0 {
		goto y
	}
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = 23941888
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ah <= 0 {
		goto z
	}
	if b != 0 {
		goto b
	}
A:
	N = *(*int32)(unsafe.Add(a, _consts[122]))
	if N == 0 {
		goto m
	}
	y = N
	goto l
y:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = 23941888
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = T
	goto f
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	m.T0[aF].(func(*base.Module, int32))(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aH <= 0 {
		goto x
	}
	goto A
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	D = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	j = D
B:
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < al {
		goto b
	}
	k = Fn24934(m, j, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < an {
		goto b
	}
	if k == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if q == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	g = ao
	h = ap
D:
	if h|g == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if r != 0 {
		goto E
	}
	s = 0
F:
	if h == 0 {
		goto i
	}
	if g == 0 {
		goto i
	}
	t = h
	u = g
G:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if v == 0 {
		goto H
	}
	G = 2
	if F == v {
		t = t + G
		u = u + G
		goto G
	}
H:
	ar = Fn25397(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = ar
	x = base.B2i32(v-F == 0)
I:
	e = Fn25472(m, 20)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	av = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn24884(m, av, h, e, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	J = w
	K = x
J:
	if g == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ax {
		goto d
	}
	f = Fn25472(m, 20)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	az = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn24884(m, az, g, f, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	L = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, b, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if L != 0 {
		j = L
		goto B
	}
	goto b
C:
	E = 0
	g = E
	h = E
	goto D
E:
	s = aq
	goto F
i:
	H = 0
	I = Fn25397(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if h == 0 {
		J = I
		K = H
		goto J
	}
	w = I
	x = H
	goto I
o:
	l = Q
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto r
s:
	Fn24886(m, n, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto t
u:
	Fn24888(m, n, R, l1, l2, l2, c+8, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto v
w:
	i = o
	goto c
}
func Fn26009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, L, f, N, b, O, P, Q, R, d, S, r, T, k, U, V int32
	var W, s, t, X, l, Y, Z, u, aa, v, ab, ac, w, g, ad, ae int32
	var x, af, ag, c, ah, y, ai, n, aj, ak, al, z, am, an, ao, ap int32
	var A, h, aq, B, ar, i, as, C, at, o, D, E, au, F, av, aw int32
	var p, ax, ay, az, aA, aB, aC, G, aD, aE, H, aF, aG, aH, aI, I int32
	var aJ, aK, J, aL, aM, aN, aO, j, aP, aQ, aR, aS, e, K int32
	var aT int64
	_, _, _ = am, ay, aB
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L <= q {
		goto i
	}
	K = 0
j:
	return K
i:
	f = l0 + 72
	N = m.G0
	b = N - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	O = *(*int32)(unsafe.Add(a, _consts[125]))
	if O == 2 {
		goto c
	}
	P = Fn26563(m, 25708460)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	Fn26192(m, 4, 17564)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Fn25472(m, 56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = u
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u < aa {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 7
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, _consts[127])) = ab
	Fn26564(m, 25708460)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[126]))
	if g == w {
		e = w
		goto b
	}
	Fn26561(m, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	x = Fn26443(m, ae, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn27846(m, ag)
	a = m.M
	if x != 0 {
		e = x
		goto b
	}
	c = Fn25472(m, 56)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c == 0 {
		e = 0
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	ai = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y < ai {
		goto l
	}
	n = c + 4
	Fn26436(m, n, 15835, 15836, 0, b+132)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < ak {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 15819
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < al {
		goto n
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 85
	am = Fn25470(m, b+76, f, b+132)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ap != 0 {
		goto o
	}
	A = 0
p:
	h = Fn26874(m, A, b+132)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = Fn26430(m, h, 0, b+132)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if B != 0 {
		goto q
	}
r:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < aE {
		goto s
	}
	Fn26561(m, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	I = Fn26443(m, aI, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if I != 0 {
		goto t
	}
	Fn23109(m, g, f, c, b+132)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn27846(m, aO)
	a = m.M
	j = c
g:
	if h != 0 {
		goto u
	}
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if aQ == 0 {
		e = j
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = j
b:
	m.G0 = b + 144
	K = e
	goto j
d:
	*(*int32)(unsafe.Add(a, _consts[126])) = 0
	goto e
c:
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	if v <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	goto f
a:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 17324
	goto e
k:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T <= r {
		goto w
	}
	s = q
x:
	*(*int32)(unsafe.Add(a, _consts[126])) = d
	l = s
y:
	if l != 0 {
		goto z
	}
A:
	Fn24939(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 15819
	*(*int32)(unsafe.Add(a, _consts[126])) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if X <= 0 {
		goto v
	}
	l = t
	goto y
w:
	k = d + 4
	Fn26436(m, k, 15835, 15836, 0, b+132)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if V <= 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	s = W
	goto x
z:
	Fn26438(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto A
l:
	e = c
	goto b
m:
	e = c
	goto b
n:
	e = c
	goto b
o:
	A = ao
	goto p
q:
	i = B
C:
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	C = 0
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if at != 0 {
		goto D
	}
	F = C
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	aT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	Fn26754(m, b+12, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn25472(m, 64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if p != 0 {
		goto F
	}
G:
	Fn26445(m, aw, p, c, b+132)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn26714(m, b+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = Fn26430(m, h, 0, b+132)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if G != 0 {
		i = G
		goto C
	}
	goto r
D:
	o = i + 2
	D = C
H:
	E = D + 1
	au = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if au != 0 {
		o = o + 2
		D = E
		goto H
	}
	F = E
	goto E
F:
	ay = Fn26707(m, p, b+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto G
s:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto I
	}
J:
	Fn24939(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = 0
	goto g
I:
	Fn26438(m, H)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto J
t:
	aK = *(*int32)(unsafe.Add(a, _consts[128]))
	Fn27846(m, aK)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto K
	}
L:
	Fn24939(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	j = I
	goto g
K:
	Fn26438(m, J)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto L
u:
	Fn26426(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn26329(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, k, y, o, p, z, e, c, b, d, Z, f, A, h, g, aa int32
	var B, ab, C, ac, ad, ae, af, ag, ah, D, ai, aj, ak, al, am, q int32
	var E, an, ao, r, s, ap, aq, l, ar, F, G, H, I, J, K, as int32
	var at, au, av, t, n, L, N, O, aw, ax, ay, P, Q, R, S, u int32
	var az, aA, aB, aC, v, w, x, aD, aE, T, U, V, W, X, i, j int32
	Y = m.G0
	k = Y - 16
	m.G0 = k
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) <= uint32(o) {
		i = o
		j = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = o
	b = z
	d = y
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = 0
h:
	if base.B2i32(uint32(Z) <= uint32(d)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	i = c
	j = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	m.G0 = k + 16
	return
j:
	i = W + 1
	j = V
	goto a
d:
	V = d + 2
	W = c + f
	X = W + 1
	if uint32(X) < uint32(p) {
		c = X
		b = U
		d = V
		goto g
	}
	goto j
k:
	i = c + f + 1
	j = d
	goto a
b:
	T = f + 1
	if uint32(c+T) < uint32(p) {
		f = T
		goto h
	}
	goto k
i:
	A = f + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	g = base.I32_extend8_s(h)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == 126 {
		goto l
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if aq != 0 {
		goto m
	}
	if g == 126 {
		goto n
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(J)
	if g < J {
		goto o
	}
	L = h
	N = b
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O != 0 {
		goto q
	}
r:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	U = N
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	switch h - 123 {
	case 0, 2:
		goto s
	case 1:
		goto t
	case 3:
		goto u
	default:
	}
	if h == 10 {
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(al)
	am = 126
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(am)
	q = c + f
	E = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if an != 0 {
		goto v
	}
	if 0 <= g {
		r = q
		s = E
		goto e
	}
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ao)+38)) = uint8(g)
	r = q + 1
	s = 2
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ap)+36)) = uint8(s)
	i = r
	j = d
	goto a
s:
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(base.B2i32(g == 123))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if af != 0 {
		goto x
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ak)
	goto b
u:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B != 0 {
		goto y
	}
z:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ad)
	ae = 126
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ae)
	U = b
	goto d
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(B+(d-ab)<<(uint(C)%32)))) = c - ac + f - C
	goto z
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ag)
	ah = 126
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(ah)
	D = 2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = D
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ai)+38)) = uint8(g)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aj)+36)) = uint8(D)
	i = c + f + 1
	j = d
	goto a
v:
	if 94 <= uint32((g-33)&255) {
		goto w
	}
	r = q
	s = E
	goto e
c:
	*(*uint8)(unsafe.Add(a, uint32(v)+37)) = uint8(w)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+36)) = uint8(aE)
	i = x
	j = d
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	v = b
	w = h
	x = c + f + 1
	goto c
f:
	az = int32(uint32(u) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(S)+37)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aA)+38)) = uint8(u)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(aB)+36)) = uint8(aC)
	i = c + f + 1
	j = d
	goto a
A:
	S = b
	u = I<<8 | h | 65536
	goto f
B:
	if t == 65534 {
		goto C
	}
	P = 12
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	Q = l << 8 & 65280
	R = Q | h
	if Q != 0 {
		S = n
		u = R
		goto f
	}
	v = n
	w = R
	x = c + f + 1
	goto c
E:
	K = 128
	as = g | K
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(as)
	at = l ^ K
	*(*uint8)(unsafe.Add(a, uint32(k)+14)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+24))
	t = Fn26355(m, av, k+14, 2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
	if 65533 < t {
		goto B
	}
	L = t
	N = n
	goto p
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		goto F
	}
	F = g - 33
	G = 255
	if base.B2i32(uint32(F&G) < 94)&base.B2i32(uint32((l+223)&G) <= 92) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	H = 255
	I = l & H
	if 94 <= uint32(F&H) {
		goto A
	}
	v = b
	w = I
	x = A
	goto c
F:
	if g != 126 {
		ar = 0
		*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ar)
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = h | 256
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 126
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 126
	goto b
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(e)+13)))
	*(*int32)(unsafe.Add(a, uint32(O+(d-aw)<<1))) = c - (ax + ay) + f
	goto r
C:
	P = 10
	goto D
}
func Fn26599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, as, at, au, av, aw, ax, ay, g, az, L, c, h, b, i, d int32
	var j, o, k, e, p, f, q, l, r, n, s, N, u, O, P, Q int32
	var aA, R, v, S, T, U, aB, V, W, X, w, Y, Z, aa, aC, ab int32
	var ac, ad, aD, ae, aE, x, af, aF, aG, aH, ag, aI, aJ, ah, ai, aK int32
	var aL, aM, aj, aN, y, z, A, B, aO, ak, aP, aQ, C, D, E, F int32
	var G, H, I, J, K, al, am, an, ao, ap, aq, aR, aS, ar, aT int32
	t = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if as|at != 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if au&1 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = Fn26632(m, l0, av+l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto f
	}
	if aw == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	L = 1
	h = az
	i = t
	j = ay
	k = t
	p = L
	q = L
	r = t
	s = t
	c = h
	b = i
	d = j
	o = k
	e = p
	f = q
	l = r
	n = s
c:
	switch o {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	if c <= d {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aj = 2
	*(*int32)(unsafe.Add(a, uint32(aM+b<<(uint(aj)%32)))) = d
	aN = *(*int32)(unsafe.Add(a, uint32(l1+l<<(uint(aj)%32))))
	y = c
	z = aN
	A = l + 1
	B = f
g:
	h = y
	i = b + 1
	j = z
	k = 0
	p = A
	q = B
	c = h
	b = i
	d = j
	o = k
	e = p
	f = q
	goto c
a:
	return
f:
	return
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(aq+b<<2))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aR
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ar == 0 {
		goto a
	}
	Fn25474(m, ar)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto a
b:
	goto p
h:
	h = al
	i = am
	j = an
	k = 3
	q = ao
	r = ap
	c = h
	b = i
	d = j
	o = k
	f = q
	l = r
	goto c
q:
	h = F
	i = C
	j = D
	k = 2
	p = E
	s = f + 1
	c = h
	b = i
	d = j
	o = k
	e = p
	n = s
	goto c
d:
	h = G
	i = H
	j = I
	k = 1
	r = J
	s = K
	c = h
	b = i
	d = j
	o = k
	l = r
	n = s
	goto c
e:
	goto q
o:
	if c < d {
		goto r
	}
	if c == 1114112 {
		goto b
	}
	ak = 2
	aP = *(*int32)(unsafe.Add(a, uint32(l1+l<<(uint(ak)%32))))
	aQ = *(*int32)(unsafe.Add(a, uint32(g+f<<(uint(ak)%32))))
	C = b
	D = aP
	E = l + 1
	F = aQ
	goto e
n:
	if c < d {
		goto s
	}
	if d < c {
		goto t
	}
	if c == 1114112 {
		goto b
	}
	ah = 1
	ai = 2
	aK = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(ai)%32))))
	aL = *(*int32)(unsafe.Add(a, uint32(g+n<<(uint(ai)%32))))
	al = aL
	am = b
	an = aK
	ao = n + ah
	ap = e + ah
	goto h
m:
	if d <= c {
		goto u
	}
	if d == 1114112 {
		goto b
	}
	ae = d
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = 2
	*(*int32)(unsafe.Add(a, uint32(aE+b<<(uint(x)%32)))) = ae
	af = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l1+l<<(uint(x)%32))))
	aG = *(*int32)(unsafe.Add(a, uint32(g+n<<(uint(x)%32))))
	y = aG
	z = aF
	A = l + af
	B = n + af
	goto g
l:
	if c < d {
		goto w
	}
	if d < c {
		goto x
	}
	if c == 1114112 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b <= 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(X+b<<2-4)))
	if w < c {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if w < Y {
		goto y
	}
	Z = w
z:
	ab = b - 1
	ac = Z
A:
	ad = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	G = ac
	H = ab
	I = aD
	J = e + ad
	K = f + ad
	goto d
w:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b <= 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(N+b<<2-4)))
	if u < c {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	if u < O {
		goto B
	}
	P = u
C:
	C = b - 1
	D = d
	E = e
	F = P
	goto e
j:
	Q = 2
	*(*int32)(unsafe.Add(a, uint32(N+b<<(uint(Q)%32)))) = c
	aA = *(*int32)(unsafe.Add(a, uint32(g+f<<(uint(Q)%32))))
	C = b + 1
	D = d
	E = e
	F = aA
	goto e
B:
	P = O
	goto C
x:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b <= 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(R+b<<2-4)))
	if v < d {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	if v < S {
		goto D
	}
	T = v
E:
	V = T
	W = b - 1
F:
	al = c
	am = W
	an = V
	ao = f
	ap = e + 1
	goto h
k:
	U = 2
	*(*int32)(unsafe.Add(a, uint32(R+b<<(uint(U)%32)))) = d
	aB = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(U)%32))))
	V = aB
	W = b + 1
	goto F
D:
	T = S
	goto E
i:
	aa = 2
	*(*int32)(unsafe.Add(a, uint32(X+b<<(uint(aa)%32)))) = c
	aC = *(*int32)(unsafe.Add(a, uint32(g+f<<(uint(aa)%32))))
	ab = b + 1
	ac = aC
	goto A
y:
	Z = Y
	goto z
u:
	if c != 1114112 {
		ae = c
		goto v
	}
	goto b
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = 2
	*(*int32)(unsafe.Add(a, uint32(aH+b<<(uint(ag)%32)))) = c
	aI = *(*int32)(unsafe.Add(a, uint32(g+n<<(uint(ag)%32))))
	y = aI
	z = d
	A = e
	B = n + 1
	goto g
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	G = c
	H = b
	I = aJ
	J = e + 1
	K = n
	goto d
r:
	aO = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	G = aO
	H = b
	I = d
	J = l
	K = f + 1
	goto d
}
func Fn27049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, ao, ap, K, aq, z, ar, L, N, O, as, at, P, d, Q, au int32
	var R, av, b, c, i, q, g, aw, ax, S, T, ay, az, aA, aB, e int32
	var aC, aD, r, aE, U, j, aF, k, s, aG, A, B, V, t, W, aH int32
	var X, aI, aJ, aK, Y, aL, Z, aM, aN, C, aa, ab, f, ac, D, aO int32
	var E, ad, h, l, F, ae, n, af, ag, u, ah, ai, G, H, aP, aj int32
	var ak, aQ, aR, aS, v, aT, al, o, aU, p, w, aV, I, J, am, x int32
	var an, aW int32
	y = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l6)))
	if y < ao {
		goto q
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if K&17 != 0 {
		goto i
	}
	if l1 == l4 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K&2 != 0 {
		goto r
	}
	z = aq
s:
	if z != 0 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	Fn26696(m, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	return l4
q:
	Fn26696(m, l4)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		return l4
	}
e:
	return 0
t:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if L&1 != 0 {
		goto u
	}
	N = L & 30
v:
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(N)
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+8)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+10)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if P < O {
		goto w
	}
	d = P >> 5
x:
	if d == 0 {
		goto y
	}
	Q = Fn26718(m, l4, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	if Q == 0 {
		goto z
	}
	R = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = y
	c = y
	i = z + R
	q = Q
A:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(i-2))))
	if 127 < uint32(g) {
		e = b
		goto b
	}
	if uint32((g-65)&65535) <= 25 {
		goto B
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[129]))))
	S = 0
	if av&R != 0 {
		goto C
	}
	T = S
D:
	if T != 0 {
		e = b
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(g)
	switch g - 45 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		f = c
	}
c:
	ac = 2
	D = b + 1
	if D != d {
		b = D
		c = f
		i = i + ac
		q = q + ac
		goto A
	}
	if l3 == 0 {
		goto d
	}
	if 64 <= d-f {
		goto G
	}
H:
	if l2 != 0 {
		goto d
	}
	aj = D - 1
	if uint32(aj) < 253 {
		goto d
	}
	ak = 253
	if base.B2i32(uint32(aj) <= uint32(ak))&base.B2i32(ak < f) != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aQ | 4
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)))
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aR | aS
	if d < -1 {
		goto j
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if v&16 == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	al = v & 2
	if al != 0 {
		goto I
	}
	o = aT
J:
	if d == -1 {
		goto K
	}
	if d < o {
		goto L
	}
	am = o
M:
	x = am
N:
	if x <= 1023 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = x
	an = v | -32
P:
	aW = an & 65519
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aW)
j:
	return l4
r:
	z = l1 + 6
	goto s
u:
	N = 2
	goto v
w:
	d = at
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return l4
z:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	return l4
a:
	return l4
k:
	*(*int32)(unsafe.Add(a, uint32(l5))) = Y | 2048
	goto a
f:
	if H != 0 {
		goto a
	}
	goto k
g:
	ad = 0
	h = ad
	l = ad
	F = E - 2
Q:
	ae = F + 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if n == 46 {
		goto R
	}
	if h == l {
		goto S
	}
	if 32 < uint32(n) {
		u = l
		goto h
	}
	ag = 0
	if 27 < uint32(n) {
		G = ag
		goto l
	}
	if uint32((n-9)&65535) < 5 {
		G = ag
		goto l
	}
	u = l
h:
	ah = 1
	ai = h + ah
	if c != ai {
		h = ai
		l = u
		F = ae
		goto Q
	}
	G = ah
l:
	H = G
	goto f
T:
	aO = *(*int32)(unsafe.Add(a, uint32(X)+16))
	E = aO
	goto g
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l5)))
	C = aM | base.B2i32(b == c)
	if 63 < b-c {
		goto V
	}
	aa = C
W:
	if l3 != 0 {
		goto X
	}
	ab = C
Y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aN | ab
	f = b + 1
	goto c
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l5)))
	aD = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aC | aD
	if e < -1 {
		goto m
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if r&16 == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	U = r & 2
	if U != 0 {
		goto Z
	}
	j = aE
aa:
	if e == -1 {
		goto ab
	}
	if e < j {
		goto ac
	}
	V = j
ad:
	t = V
ae:
	if t <= 1023 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = t
	W = r | -32
ag:
	aH = W & 65519
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aH)
m:
	X = Fn27050(m, l0, l1, c, e, l2, l3, l4, l5, l6)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+9)))
	if aJ == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aK {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Y&1984 != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+10)))
	if aL == 0 {
		goto k
	}
	if c <= 0 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if Z&17 != 0 {
		E = 0
		goto g
	}
	if Z&2 == 0 {
		goto T
	}
	E = X + 6
	goto g
B:
	aw = g | 32
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aw)
	f = c
	goto c
C:
	T = base.B2i32(ax < S)
	goto D
F:
	if l2 == 0 {
		goto U
	}
	e = b + 1
	goto b
E:
	if b != c+3 {
		goto ah
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(i-4))))
	if ay == 45 {
		e = b + 1
		goto b
	}
ah:
	if b == c {
		goto ai
	}
aj:
	if b != d-1 {
		goto ak
	}
al:
	aB = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aB | 16
	f = c
	goto c
ai:
	az = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = az | 8
	goto aj
ak:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aA != 46 {
		f = c
		goto c
	}
	goto al
Z:
	j = 29
	goto aa
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if U != 0 {
		goto am
	}
	k = aF
an:
	if j <= 0 {
		B = k
		goto n
	}
	s = k
ao:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aG == 0 {
		B = s
		goto n
	}
	A = s + 2
	if uint32(A) < uint32(k+j<<1) {
		s = A
		goto ao
	}
	B = A
n:
	t = (B - k) >> 1
	goto ae
am:
	k = l4 + 6
	goto an
ac:
	V = e
	goto ad
af:
	W = r&31 | t<<5
	goto ag
V:
	aa = C | 2
	goto W
X:
	ab = aa
	goto Y
R:
	if h <= l {
		goto o
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32((af-97)&65535) < 26 {
		goto o
	}
	if !(uint32((af-48)&65535) <= 9) {
		H = 0
		goto f
	}
o:
	u = h + 1
	goto h
S:
	if uint32((n-97)&65535) < 26 {
		u = h
		goto h
	}
	H = 0
	goto f
G:
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aP | 2
	goto H
I:
	o = 29
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if al != 0 {
		goto ap
	}
	p = aU
aq:
	if o <= 0 {
		J = p
		goto p
	}
	w = p
ar:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aV == 0 {
		J = w
		goto p
	}
	I = w + 2
	if uint32(I) < uint32(p+o<<1) {
		w = I
		goto ar
	}
	J = I
p:
	x = (J - p) >> 1
	goto N
ap:
	p = l4 + 6
	goto aq
L:
	am = d
	goto M
O:
	an = v&31 | x<<5
	goto P
}
func Fn27115(m *base.Module, l0 int32) {
	a := m.M
	var j, z, c, A, d, k, B, l, n, C, D, E, F, G, H, o int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, e, p int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, f, q, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, r, aL, b, s, aM, aN int32
	var aO, aP, aQ, aR, aS, g, t, aT, aU, u, aV, aW, v, aX, w, aY int32
	var aZ, a0, a1, a2, a3, h, x, i, y int32
	_ = E
	j = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if j < A {
		goto a
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn28045(m, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn28045(m, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn28045(m, L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn28045(m, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn28045(m, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn28045(m, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn28045(m, Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn28045(m, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn28045(m, S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn28045(m, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn28045(m, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn28045(m, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn28045(m, W)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e != 0 {
		goto c
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn28045(m, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn28045(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn28045(m, aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn28045(m, ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn28045(m, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn28045(m, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn28045(m, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn28045(m, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn28045(m, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn28045(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn28045(m, ai)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if f != 0 {
		goto e
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Fn28045(m, ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn28045(m, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn28045(m, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Fn28045(m, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn28045(m, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Fn28045(m, ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn28045(m, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Fn28045(m, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn28045(m, as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn28045(m, at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn28045(m, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Fn28045(m, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn28045(m, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn28045(m, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn28045(m, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	Fn28045(m, az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	Fn28045(m, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn28045(m, aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	Fn28045(m, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	Fn28045(m, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	Fn28045(m, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	Fn28045(m, aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Fn28045(m, aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	Fn28045(m, aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	Fn28045(m, aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	Fn28045(m, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Fn28045(m, aK)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if r != 0 {
		goto g
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	Fn28045(m, aX)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if w != 0 {
		goto i
	}
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	Fn28045(m, aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	Fn28045(m, aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	Fn28045(m, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	Fn28045(m, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	Fn28045(m, a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn28045(m, a3)
	a = m.M
	h = l0 + 724
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 24332176 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 24332176
	i = l0 + 740
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y != 24332176 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 24332176
	Fn28045(m, l0)
	a = m.M
	m.G0 = c + 16
	return
a:
	d = 4
	k = j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	l = B + d
	n = 4
	C = *(*int32)(unsafe.Add(a, uint32(l+n)))
	D = *(*int32)(unsafe.Add(a, uint32(l-n)))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, 2, c+12, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	H = *(*int32)(unsafe.Add(a, uint32(G+d)))
	Fn28045(m, H)
	a = m.M
	o = k + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if o < I {
		d = d + 20
		k = o
		goto o
	}
	goto b
p:
	return
c:
	p = Fn28022(m, e)
	a = m.M
	if p != 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn28045(m, X)
	a = m.M
	goto d
q:
	base.MemoryFill(m, e, int32(0), p)
	goto r
e:
	q = Fn28022(m, f)
	a = m.M
	if q != 0 {
		goto s
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn28045(m, aj)
	a = m.M
	goto f
s:
	base.MemoryFill(m, f, int32(0), q)
	goto t
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if 0 < aL {
		goto u
	}
	v = r
v:
	Fn28045(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	goto h
u:
	b = 16
	s = 0
w:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+b-12)))
	Fn28045(m, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+b-8)))
	Fn28045(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+b-4)))
	Fn28045(m, aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	g = *(*int32)(unsafe.Add(a, uint32(aS+b)))
	if g != 0 {
		goto x
	}
y:
	u = s + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if u < aV {
		b = b + 20
		s = u
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	v = aW
	goto v
x:
	t = Fn28022(m, g)
	a = m.M
	if t != 0 {
		goto z
	}
A:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+b)))
	Fn28045(m, aU)
	a = m.M
	goto y
z:
	base.MemoryFill(m, g, int32(0), t)
	goto A
i:
	Fn28045(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 0
	goto j
k:
	Fn28045(m, x)
	a = m.M
	goto l
m:
	Fn28045(m, y)
	a = m.M
	goto n
}
func Fn27396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, i, aV, j, aW, k, aX, l, aY, n, aZ, aN, aO, a0, a1 int32
	var a2, a3, a4, aP, aQ, o, a5, p, a6, q, a7, r, a8, s, a9, aR int32
	var aS, aT, ba, bb, bc, bd, be, t, u, v, bf, w, x, c, bg, y int32
	var z, bh, A, B, bi, C, D, E, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, F, G, H, bz, I, J, d, bA int32
	var K, L, bB, N, O, bC, P, Q, R, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, S, T, U, bT, V, W, e int32
	var bU, X, Y, bV, Z, aa, bW, ab, ac, ad, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ae, af, ag, cd, ah, ai int32
	var f, ce, aj, ak, cf, al, am, cg, an, ao, ap, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aq, ar, as, cx, at int32
	var au, g, cy, av, aw, cz, ax, ay, cA, az, aA, aB, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aC, aD, cR, aE int32
	var aF, h, cS, aG, aH, cT, aI, aJ, cU, aK, aL, aM, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO int64
	aU = m.G0
	b = aU - 224
	m.G0 = b
	i = l2 + 16
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l2 - -64
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	k = l2 + 80
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	l = l2 + 32
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	n = l2 + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = 4
	aO = *(*int32)(unsafe.Add(a, uint32(l1+aN)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2+68)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	aP = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	o = l2 + 24
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = l2 + 72
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	q = l2 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	r = l2 + 40
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	s = l2 + 56
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = 12
	aT = *(*int32)(unsafe.Add(a, uint32(l1+aS)))
	ba = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	bb = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	bc = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(l2+92)))
	be = *(*int32)(unsafe.Add(a, uint32(l2+76)))
	*(*int32)(unsafe.Add(a, uint32(l0+aS))) = aT ^ (ba&bb ^ (bc ^ (bd ^ be)))
	*(*int32)(unsafe.Add(a, uint32(l0+aP))) = aQ ^ (a8&a9 ^ (a5 ^ (a6 ^ a7)))
	*(*int32)(unsafe.Add(a, uint32(l0+aN))) = aO ^ (a3&a4 ^ (a0 ^ (a1 ^ a2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR ^ (aY&aZ ^ (aV ^ (aW ^ aX)))
	df = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dk
	t = b + 192
	u = b + 176
	v = b + 160
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	x = 22
	c = 1020
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(x)%32))&c)+uint32(_consts[130])))
	y = *(*int32)(unsafe.Add(a, uint32(u)+8))
	z = 14
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(z)%32))&c)+uint32(_consts[131])))
	A = *(*int32)(unsafe.Add(a, uint32(u)+4))
	B = 6
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(B)%32))&c)+uint32(_consts[132])))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	D = 255
	E = 2
	bj = *(*int32)(unsafe.Add(a, uint32(C&D<<(uint(E)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(t))) = bf ^ (bg ^ (bh ^ (bi ^ bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(x)%32))&c)+uint32(_consts[130])))
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(z)%32))&c)+uint32(_consts[131])))
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(B)%32))&c)+uint32(_consts[132])))
	bo = *(*int32)(unsafe.Add(a, uint32(A&D<<(uint(E)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bk ^ (bl ^ (bm ^ (bn ^ bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(x)%32))&c)+uint32(_consts[130])))
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(z)%32))&c)+uint32(_consts[131])))
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(B)%32))&c)+uint32(_consts[132])))
	bt = *(*int32)(unsafe.Add(a, uint32(y&D<<(uint(E)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bp ^ (bq ^ (br ^ (bs ^ bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(x)%32))&c)+uint32(_consts[130])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(z)%32))&c)+uint32(_consts[131])))
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(B)%32))&c)+uint32(_consts[132])))
	by = *(*int32)(unsafe.Add(a, uint32(w&D<<(uint(E)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bu ^ (bv ^ (bw ^ (bx ^ by)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(q))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(k))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dq
	F = b + 192
	G = b + 144
	H = b + 128
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(G)+12))
	J = 22
	d = 1020
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(J)%32))&d)+uint32(_consts[130])))
	K = *(*int32)(unsafe.Add(a, uint32(G)+8))
	L = 14
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(L)%32))&d)+uint32(_consts[131])))
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	O = 6
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(O)%32))&d)+uint32(_consts[132])))
	P = *(*int32)(unsafe.Add(a, uint32(G)))
	Q = 255
	R = 2
	bD = *(*int32)(unsafe.Add(a, uint32(P&Q<<(uint(R)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(F))) = bz ^ (bA ^ (bB ^ (bC ^ bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(J)%32))&d)+uint32(_consts[130])))
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(L)%32))&d)+uint32(_consts[131])))
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(O)%32))&d)+uint32(_consts[132])))
	bI = *(*int32)(unsafe.Add(a, uint32(N&Q<<(uint(R)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bE ^ (bF ^ (bG ^ (bH ^ bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(J)%32))&d)+uint32(_consts[130])))
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(L)%32))&d)+uint32(_consts[131])))
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(O)%32))&d)+uint32(_consts[132])))
	bN = *(*int32)(unsafe.Add(a, uint32(K&Q<<(uint(R)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bJ ^ (bK ^ (bL ^ (bM ^ bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(J)%32))&d)+uint32(_consts[130])))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(L)%32))&d)+uint32(_consts[131])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(O)%32))&d)+uint32(_consts[132])))
	bS = *(*int32)(unsafe.Add(a, uint32(I&Q<<(uint(R)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bO ^ (bP ^ (bQ ^ (bR ^ bS)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(p))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(j))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	S = b + 192
	T = b + 112
	U = b + 96
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(T)+12))
	W = 22
	e = 1020
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(W)%32))&e)+uint32(_consts[130])))
	X = *(*int32)(unsafe.Add(a, uint32(T)+8))
	Y = 14
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(Y)%32))&e)+uint32(_consts[131])))
	Z = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aa = 6
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(aa)%32))&e)+uint32(_consts[132])))
	ab = *(*int32)(unsafe.Add(a, uint32(T)))
	ac = 255
	ad = 2
	bX = *(*int32)(unsafe.Add(a, uint32(ab&ac<<(uint(ad)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(S))) = bT ^ (bU ^ (bV ^ (bW ^ bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(W)%32))&e)+uint32(_consts[130])))
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Y)%32))&e)+uint32(_consts[131])))
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(aa)%32))&e)+uint32(_consts[132])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z&ac<<(uint(ad)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bY ^ (bZ ^ (b0 ^ (b1 ^ b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&e)+uint32(_consts[130])))
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(Y)%32))&e)+uint32(_consts[131])))
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(aa)%32))&e)+uint32(_consts[132])))
	b7 = *(*int32)(unsafe.Add(a, uint32(X&ac<<(uint(ad)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b3 ^ (b4 ^ (b5 ^ (b6 ^ b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(W)%32))&e)+uint32(_consts[130])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(Y)%32))&e)+uint32(_consts[131])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(aa)%32))&e)+uint32(_consts[132])))
	cc = *(*int32)(unsafe.Add(a, uint32(V&ac<<(uint(ad)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = b8 ^ (b9 ^ (ca ^ (cb ^ cc)))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(s))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(n))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	ae = b + 192
	af = b + 80
	ag = b - -64
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ai = 22
	f = 1020
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ai)%32))&f)+uint32(_consts[130])))
	aj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ak = 14
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ak)%32))&f)+uint32(_consts[131])))
	al = *(*int32)(unsafe.Add(a, uint32(af)+4))
	am = 6
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(am)%32))&f)+uint32(_consts[132])))
	an = *(*int32)(unsafe.Add(a, uint32(af)))
	ao = 255
	ap = 2
	ch = *(*int32)(unsafe.Add(a, uint32(an&ao<<(uint(ap)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cd ^ (ce ^ (cf ^ (cg ^ ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ai)%32))&f)+uint32(_consts[130])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ak)%32))&f)+uint32(_consts[131])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(am)%32))&f)+uint32(_consts[132])))
	cm = *(*int32)(unsafe.Add(a, uint32(al&ao<<(uint(ap)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ci ^ (cj ^ (ck ^ (cl ^ cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ai)%32))&f)+uint32(_consts[130])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ak)%32))&f)+uint32(_consts[131])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(am)%32))&f)+uint32(_consts[132])))
	cr = *(*int32)(unsafe.Add(a, uint32(aj&ao<<(uint(ap)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cn ^ (co ^ (cp ^ (cq ^ cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ai)%32))&f)+uint32(_consts[130])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ak)%32))&f)+uint32(_consts[131])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(am)%32))&f)+uint32(_consts[132])))
	cw = *(*int32)(unsafe.Add(a, uint32(ah&ao<<(uint(ap)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cs ^ (ct ^ (cu ^ (cv ^ cw)))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(r))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	aq = b + 192
	ar = b + 48
	as = b + 32
	cx = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	au = 22
	g = 1020
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(au)%32))&g)+uint32(_consts[130])))
	av = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aw = 14
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(aw)%32))&g)+uint32(_consts[131])))
	ax = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ay = 6
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(ay)%32))&g)+uint32(_consts[132])))
	az = *(*int32)(unsafe.Add(a, uint32(ar)))
	aA = 255
	aB = 2
	cB = *(*int32)(unsafe.Add(a, uint32(az&aA<<(uint(aB)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cx ^ (cy ^ (cz ^ (cA ^ cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(au)%32))&g)+uint32(_consts[130])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aw)%32))&g)+uint32(_consts[131])))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(ay)%32))&g)+uint32(_consts[132])))
	cG = *(*int32)(unsafe.Add(a, uint32(ax&aA<<(uint(aB)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cC ^ (cD ^ (cE ^ (cF ^ cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(au)%32))&g)+uint32(_consts[130])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aw)%32))&g)+uint32(_consts[131])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ay)%32))&g)+uint32(_consts[132])))
	cL = *(*int32)(unsafe.Add(a, uint32(av&aA<<(uint(aB)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cH ^ (cI ^ (cJ ^ (cK ^ cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(au)%32))&g)+uint32(_consts[130])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(aw)%32))&g)+uint32(_consts[131])))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(ay)%32))&g)+uint32(_consts[132])))
	cQ = *(*int32)(unsafe.Add(a, uint32(at&aA<<(uint(aB)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cM ^ (cN ^ (cO ^ (cP ^ cQ)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(o))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(i))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dO
	aC = b + 192
	aD = b + 16
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = 22
	h = 1020
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	aG = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aH = 14
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	aI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aJ = 6
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[132])))
	aK = *(*int32)(unsafe.Add(a, uint32(aD)))
	aL = 255
	aM = 2
	cV = *(*int32)(unsafe.Add(a, uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cR ^ (cS ^ (cT ^ (cU ^ cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aJ)%32))&h)+uint32(_consts[132])))
	c0 = *(*int32)(unsafe.Add(a, uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cW ^ (cX ^ (cY ^ (cZ ^ c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aJ)%32))&h)+uint32(_consts[132])))
	c5 = *(*int32)(unsafe.Add(a, uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = c1 ^ (c2 ^ (c3 ^ (c4 ^ c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[132])))
	da = *(*int32)(unsafe.Add(a, uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = c6 ^ (c7 ^ (c8 ^ (c9 ^ da)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aT ^ db
	dc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aQ ^ dc
	dd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aO ^ dd
	de = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aR ^ de
	m.G0 = b + 224
	return
}
func Fn27399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, i, aV, j, aW, k, aX, l, aY, n, aZ, a0, a1, a2, aN int32
	var a3, a4, a5, o, a6, p, a7, q, a8, aO, a9, r, ba, s, bb, bc int32
	var aP, bd, be, bf, bg, bh, bi, aQ, aR, aS, aT, t, u, v, bj, w int32
	var x, c, bk, y, z, bl, A, B, bm, C, D, E, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, F, G, H, bD int32
	var I, J, d, bE, K, L, bF, N, O, bG, P, Q, R, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, S, T, U int32
	var bX, V, W, e, bY, X, Y, bZ, Z, aa, b0, ab, ac, ad, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ae, af int32
	var ag, ch, ah, ai, f, ci, aj, ak, cj, al, am, ck, an, ao, ap, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aq int32
	var ar, as, cB, at, au, g, cC, av, aw, cD, ax, ay, cE, az, aA, aB int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var aC, aD, cV, aE, aF, h, cW, aG, aH, cX, aI, aJ, cY, aK, aL, aM int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS int64
	aU = m.G0
	b = aU - 224
	m.G0 = b
	i = l2 + 16
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l2 - -64
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	k = l2 + 80
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	l = l2 + 32
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	n = l2 + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2+68)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	aN = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+aN)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	o = l2 + 24
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = l2 + 72
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	q = l2 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+aO)))
	r = l2 + 40
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	s = l2 + 56
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = 12
	bd = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	be = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	bf = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(l2+76)))
	bh = *(*int32)(unsafe.Add(a, uint32(l2+92)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	aQ = bd&be ^ (bf ^ (bg ^ (bh ^ bi)))
	*(*int32)(unsafe.Add(a, uint32(l0+aP))) = aQ
	aR = ba&bb ^ (a6 ^ (a7 ^ (a8 ^ a9)))
	*(*int32)(unsafe.Add(a, uint32(l0+aO))) = aR
	aS = a4&a5 ^ (a0 ^ (a1 ^ (a2 ^ a3)))
	*(*int32)(unsafe.Add(a, uint32(l0+aN))) = aS
	aT = aY&aZ ^ (aV ^ (aW ^ (aX ^ bc)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
	dj = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = do
	t = b + 192
	u = b + 176
	v = b + 160
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	x = 22
	c = 1020
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(x)%32))&c)+uint32(_consts[130])))
	y = *(*int32)(unsafe.Add(a, uint32(u)+8))
	z = 14
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(z)%32))&c)+uint32(_consts[131])))
	A = *(*int32)(unsafe.Add(a, uint32(u)+4))
	B = 6
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(B)%32))&c)+uint32(_consts[132])))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	D = 255
	E = 2
	bn = *(*int32)(unsafe.Add(a, uint32(C&D<<(uint(E)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj ^ (bk ^ (bl ^ (bm ^ bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(x)%32))&c)+uint32(_consts[130])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(z)%32))&c)+uint32(_consts[131])))
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(B)%32))&c)+uint32(_consts[132])))
	bs = *(*int32)(unsafe.Add(a, uint32(A&D<<(uint(E)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bo ^ (bp ^ (bq ^ (br ^ bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(x)%32))&c)+uint32(_consts[130])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(z)%32))&c)+uint32(_consts[131])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(B)%32))&c)+uint32(_consts[132])))
	bx = *(*int32)(unsafe.Add(a, uint32(y&D<<(uint(E)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bt ^ (bu ^ (bv ^ (bw ^ bx)))
	by = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(x)%32))&c)+uint32(_consts[130])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(z)%32))&c)+uint32(_consts[131])))
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(B)%32))&c)+uint32(_consts[132])))
	bC = *(*int32)(unsafe.Add(a, uint32(w&D<<(uint(E)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = by ^ (bz ^ (bA ^ (bB ^ bC)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(q))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(k))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = du
	F = b + 192
	G = b + 144
	H = b + 128
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(G)+12))
	J = 22
	d = 1020
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(J)%32))&d)+uint32(_consts[130])))
	K = *(*int32)(unsafe.Add(a, uint32(G)+8))
	L = 14
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(L)%32))&d)+uint32(_consts[131])))
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	O = 6
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(O)%32))&d)+uint32(_consts[132])))
	P = *(*int32)(unsafe.Add(a, uint32(G)))
	Q = 255
	R = 2
	bH = *(*int32)(unsafe.Add(a, uint32(P&Q<<(uint(R)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(F))) = bD ^ (bE ^ (bF ^ (bG ^ bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(J)%32))&d)+uint32(_consts[130])))
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(L)%32))&d)+uint32(_consts[131])))
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(O)%32))&d)+uint32(_consts[132])))
	bM = *(*int32)(unsafe.Add(a, uint32(N&Q<<(uint(R)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bI ^ (bJ ^ (bK ^ (bL ^ bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(J)%32))&d)+uint32(_consts[130])))
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(L)%32))&d)+uint32(_consts[131])))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(O)%32))&d)+uint32(_consts[132])))
	bR = *(*int32)(unsafe.Add(a, uint32(K&Q<<(uint(R)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bN ^ (bO ^ (bP ^ (bQ ^ bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(J)%32))&d)+uint32(_consts[130])))
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(L)%32))&d)+uint32(_consts[131])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(O)%32))&d)+uint32(_consts[132])))
	bW = *(*int32)(unsafe.Add(a, uint32(I&Q<<(uint(R)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bS ^ (bT ^ (bU ^ (bV ^ bW)))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(p))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(j))) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	S = b + 192
	T = b + 112
	U = b + 96
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(T)+12))
	W = 22
	e = 1020
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(W)%32))&e)+uint32(_consts[130])))
	X = *(*int32)(unsafe.Add(a, uint32(T)+8))
	Y = 14
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(Y)%32))&e)+uint32(_consts[131])))
	Z = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aa = 6
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(aa)%32))&e)+uint32(_consts[132])))
	ab = *(*int32)(unsafe.Add(a, uint32(T)))
	ac = 255
	ad = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(ab&ac<<(uint(ad)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(S))) = bX ^ (bY ^ (bZ ^ (b0 ^ b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(W)%32))&e)+uint32(_consts[130])))
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Y)%32))&e)+uint32(_consts[131])))
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(aa)%32))&e)+uint32(_consts[132])))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z&ac<<(uint(ad)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = b2 ^ (b3 ^ (b4 ^ (b5 ^ b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&e)+uint32(_consts[130])))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(Y)%32))&e)+uint32(_consts[131])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(aa)%32))&e)+uint32(_consts[132])))
	cb = *(*int32)(unsafe.Add(a, uint32(X&ac<<(uint(ad)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b7 ^ (b8 ^ (b9 ^ (ca ^ cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(W)%32))&e)+uint32(_consts[130])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(Y)%32))&e)+uint32(_consts[131])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(aa)%32))&e)+uint32(_consts[132])))
	cg = *(*int32)(unsafe.Add(a, uint32(V&ac<<(uint(ad)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cc ^ (cd ^ (ce ^ (cf ^ cg)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(s))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(n))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	ae = b + 192
	af = b + 80
	ag = b - -64
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ai = 22
	f = 1020
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ai)%32))&f)+uint32(_consts[130])))
	aj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ak = 14
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ak)%32))&f)+uint32(_consts[131])))
	al = *(*int32)(unsafe.Add(a, uint32(af)+4))
	am = 6
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(am)%32))&f)+uint32(_consts[132])))
	an = *(*int32)(unsafe.Add(a, uint32(af)))
	ao = 255
	ap = 2
	cl = *(*int32)(unsafe.Add(a, uint32(an&ao<<(uint(ap)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch ^ (ci ^ (cj ^ (ck ^ cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ai)%32))&f)+uint32(_consts[130])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ak)%32))&f)+uint32(_consts[131])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(am)%32))&f)+uint32(_consts[132])))
	cq = *(*int32)(unsafe.Add(a, uint32(al&ao<<(uint(ap)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cm ^ (cn ^ (co ^ (cp ^ cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ai)%32))&f)+uint32(_consts[130])))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ak)%32))&f)+uint32(_consts[131])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(am)%32))&f)+uint32(_consts[132])))
	cv = *(*int32)(unsafe.Add(a, uint32(aj&ao<<(uint(ap)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cr ^ (cs ^ (ct ^ (cu ^ cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ai)%32))&f)+uint32(_consts[130])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ak)%32))&f)+uint32(_consts[131])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(am)%32))&f)+uint32(_consts[132])))
	cA = *(*int32)(unsafe.Add(a, uint32(ah&ao<<(uint(ap)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cw ^ (cx ^ (cy ^ (cz ^ cA)))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(r))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	aq = b + 192
	ar = b + 48
	as = b + 32
	cB = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	au = 22
	g = 1020
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(au)%32))&g)+uint32(_consts[130])))
	av = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aw = 14
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(aw)%32))&g)+uint32(_consts[131])))
	ax = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ay = 6
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(ay)%32))&g)+uint32(_consts[132])))
	az = *(*int32)(unsafe.Add(a, uint32(ar)))
	aA = 255
	aB = 2
	cF = *(*int32)(unsafe.Add(a, uint32(az&aA<<(uint(aB)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB ^ (cC ^ (cD ^ (cE ^ cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(au)%32))&g)+uint32(_consts[130])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aw)%32))&g)+uint32(_consts[131])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(ay)%32))&g)+uint32(_consts[132])))
	cK = *(*int32)(unsafe.Add(a, uint32(ax&aA<<(uint(aB)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cG ^ (cH ^ (cI ^ (cJ ^ cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(au)%32))&g)+uint32(_consts[130])))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aw)%32))&g)+uint32(_consts[131])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ay)%32))&g)+uint32(_consts[132])))
	cP = *(*int32)(unsafe.Add(a, uint32(av&aA<<(uint(aB)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cL ^ (cM ^ (cN ^ (cO ^ cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(au)%32))&g)+uint32(_consts[130])))
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(aw)%32))&g)+uint32(_consts[131])))
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(ay)%32))&g)+uint32(_consts[132])))
	cU = *(*int32)(unsafe.Add(a, uint32(at&aA<<(uint(aB)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cQ ^ (cR ^ (cS ^ (cT ^ cU)))
	dN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(o))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(i))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dS
	aC = b + 192
	aD = b + 16
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = 22
	h = 1020
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	aG = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aH = 14
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	aI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aJ = 6
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[132])))
	aK = *(*int32)(unsafe.Add(a, uint32(aD)))
	aL = 255
	aM = 2
	cZ = *(*int32)(unsafe.Add(a, uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cV ^ (cW ^ (cX ^ (cY ^ cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aJ)%32))&h)+uint32(_consts[132])))
	c4 = *(*int32)(unsafe.Add(a, uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = c0 ^ (c1 ^ (c2 ^ (c3 ^ c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aJ)%32))&h)+uint32(_consts[132])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = c5 ^ (c6 ^ (c7 ^ (c8 ^ c9)))
	da = *(*int32)(unsafe.Add(a, uint32(b)+12))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[132])))
	de = *(*int32)(unsafe.Add(a, uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = da ^ (db ^ (dc ^ (dd ^ de)))
	df = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = df ^ aQ
	dg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dg ^ aR
	dh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dh ^ aS
	di = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l2))) = di ^ aT
	m.G0 = b + 224
	return
}
func Fn27486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gO, b, by, n, cG, cH, cI, bz, cJ, bA, cK, cL, cM, cN, bB, bC int32
	var cO, gP, e, bD, gQ, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, bE, c1, bF, c2, c3, c4, c5, bG, bH, bI, c6, A, c7, c8, bJ int32
	var c9, bK, da, db, dc, dd, bL, bM, de, df, B, dg, dh, bN, di, bO int32
	var dj, dk, dl, dm, bP, bQ, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, bR, dA, dB, dC, bS, dD, dE, dF, bT, dG, bU, dH, dI int32
	var bV, be, c, d, ak, bf, gR, bW, gS, bg, al, dJ, gT, bh, gU, am int32
	var gV, an, bX, gW, dK, gX, dL, gY, dM, ao, gZ, bY, g0, bZ, g1, dN int32
	var ap, b0, g2, g3, g4, aq, g5, g6, g7, ar, g8, g9, ha, as, hb, dO int32
	var hc, hd, at, he, hf, hg, bi, hh, hi, hj, hk, dP, hl, f, b1, bj int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, dQ, hy, b2, dR int32
	var dS, b3, dT, dU, dV, b4, dW, dX, dY, b5, dZ, b6, d0, b7, b8, g int32
	var h, au, b9, hz, d1, hA, ca, av, hB, cb, hC, bk, hD, aw, d2, hE int32
	var hF, hG, ax, hH, d3, hI, d4, hJ, ay, d5, hK, hL, hM, az, hN, hO int32
	var hP, aA, hQ, hR, hS, aB, hT, hU, hV, aC, hW, hX, hY, bl, hZ, h0 int32
	var h1, h2, d6, h3, i, cc, bm, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, d7, ih, d8, d9, cd, ea, eb, ec, ce, ed, ee, ef, cf int32
	var eg, cg, eh, ei, ch, ci, j, k, aD, cj, ii, ej, ij, ck, aE, ik int32
	var cl, il, bn, im, aF, ek, in, io, ip, aG, iq, el, ir, em, is, aH int32
	var en, it, iu, iv, aI, iw, ix, iy, aJ, iz, iA, iB, aK, iC, iD, iE int32
	var aL, iF, iG, iH, bo, iI, iJ, iK, iL, iM, iN, l, iO, eo, iP, ep int32
	var iQ, eq, iR, er, iS, es, iT, et, iU, eu, iV, ev, iW, ew, iX, ex int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int64
	var je, jf, jg, jh, ji, jj, jk, jl, jm, ey, aM, ez, aN, eA, ab, eB int64
	var aO, jn, eC, eD, eE, eF, aP, eG, jo, eH, eI, jp, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, jq, jr, eR, eS, eT, eU, js, eV, eW, jt, ju, eX int64
	var eY, jv, jw, bp, C, cm, D, ac, ad, o, K, p, L, bq, q, cn int64
	var br, aQ, aR, co, eZ, N, e0, O, e1, aS, e2, aT, e3, e4, aU, jx int64
	var e5, cp, cq, e6, e7, e8, e9, fa, fb, fc, jy, fd, fe, aV, jz, ff int64
	var fg, jA, fh, fi, fj, jB, fk, fl, fm, jC, jD, fn, fo, jE, fp, fq int64
	var jF, jG, E, cr, F, ae, af, r, P, s, Q, bs, t, cs, bt, aW int64
	var aX, ct, fr, R, fs, S, ft, aY, fu, aZ, fv, fw, a0, jH, fx, cu int64
	var cv, fy, fz, fA, fB, fC, fD, fE, jI, fF, fG, a1, jJ, fH, fI, jK int64
	var fJ, fK, fL, jL, fM, fN, fO, jM, jN, fP, fQ, jO, fR, fS, jP, jQ int64
	var G, cw, H, ag, ah, u, T, v, U, bu, w, cx, bv, a2, a3, cy int64
	var fT, V, fU, W, fV, a4, fW, a5, fX, fY, a6, jR, fZ, cz, cA, f0 int64
	var f1, f2, f3, f4, f5, f6, jS, f7, f8, a7, jT, f9, ga, jU, gb, gc int64
	var gd, jV, ge, gf, gg, jW, jX, gh, gi, jY, gj, gk, jZ, j0, I, cB int64
	var J, ai, aj, x, X, y, Y, bw, z, cC, bx, a8, a9, cD, gl, Z int64
	var gm, aa, gn, ba, gp, bb, gq, gr, bc, j1, gs, cE, cF, gt, gu, gv int64
	var gw, gx, gy, gz, j2, gA, gB, bd, j3, gC, gD, j4, gE, gF, gG, j5 int64
	var gH, gI, gJ, j6, j7, gK, gL, j8, gM, gN, j9, ka int64
	gO = m.G0
	b = gO - 320
	m.G0 = b
	by = l0 + 40
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(l1+31))))
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(l1+30))))
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+29))))
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	i2 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	i7 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	i9 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+10))))
	ja = int64(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	jd = int64(*(*uint8)(unsafe.Add(a, uint32(l1+28))))
	je = int64(*(*uint8)(unsafe.Add(a, uint32(l1+27))))
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(l1+26))))
	jg = int64(*(*uint8)(unsafe.Add(a, uint32(l1+25))))
	jh = int64(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(l1+23))))
	jj = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	jk = int64(*(*uint8)(unsafe.Add(a, uint32(l1+21))))
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	jm = int64(*(*uint8)(unsafe.Add(a, uint32(l1+22))))
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(l1+16))))
	aM = 16777216
	ez = ey + aM
	aN = 25
	eA = jk<<15 | jl<<7 | jm<<23 + int64(uint64(ez)>>(uint(aN)%64))
	ab = 33554432
	eB = eA + ab
	aO = 4227858432
	jn = eA - eB&aO
	*(*uint32)(unsafe.Add(a, uint32(l0+64))) = uint32(jn)
	eC = 13
	eD = 5
	eE = 21
	eF = jh<<(uint(eC)%64) | ji<<(uint(eD)%64) | jg<<(uint(eE)%64)
	aP = 26
	eG = eF + aM
	jo = eF + int64(uint64(eB)>>(uint(aP)%64)) - eG&1040187392
	*(*uint32)(unsafe.Add(a, uint32(l0+68))) = uint32(jo)
	eH = je<<12 | jf<<4 | jd<<20 + int64(uint64(eG)>>(uint(aN)%64))
	eI = eH + ab
	jp = eH - eI&aO
	*(*uint32)(unsafe.Add(a, uint32(l0+72))) = uint32(jp)
	eJ = 10
	eK = 2
	eL = 18
	eM = 19
	eN = i8<<11 | i9<<3 | i7<<(uint(eM)%64)
	eO = eN + aM
	eP = jb<<(uint(eJ)%64) | jc<<(uint(eK)%64) | ja<<(uint(eL)%64) + int64(uint64(eO)>>(uint(aN)%64))
	eQ = eP + ab
	jq = ey - ez&4261412864 + int64(uint64(eQ)>>(uint(aP)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+60))) = uint32(jq)
	jr = eP - eQ&aO
	*(*uint32)(unsafe.Add(a, uint32(l0+56))) = uint32(jr)
	eR = i2<<14 | i3<<6 | i1<<22
	eS = eR + aM
	eT = i5<<(uint(eC)%64) | i6<<(uint(eD)%64) | i4<<(uint(eE)%64) + int64(uint64(eS)>>(uint(aN)%64))
	eU = eT + ab
	js = eT - eU&aO
	*(*uint32)(unsafe.Add(a, uint32(l0+48))) = uint32(js)
	eV = iY<<(uint(eL)%64)&33292288 | (iZ<<(uint(eJ)%64) | i0<<(uint(eK)%64))
	eW = eV + aM
	jt = eV + int64(uint64(eI)>>(uint(aP)%64)) - eW&ab
	*(*uint32)(unsafe.Add(a, uint32(l0+76))) = uint32(jt)
	ju = int64(uint64(eU)>>(uint(aP)%64)) + eN - eO&234881024
	*(*uint32)(unsafe.Add(a, uint32(l0+52))) = uint32(ju)
	eX = jj + int64(uint64(eW)>>(uint(aN)%64))*eM
	eY = eX + ab
	jv = eR - eS&2113929216 + int64(uint64(eY)>>(uint(aP)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+44))) = uint32(jv)
	jw = eX - eY&aO
	*(*uint32)(unsafe.Add(a, uint32(by))) = uint32(jw)
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(l0+84))) = bp
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0+80))) = n
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = bp
	*(*int64)(unsafe.Add(a, uint32(l0+100))) = bp
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = bp
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	C = base.I64_extend_i32_s(cG << (uint(n) % 32))
	cm = base.I64_extend_i32_s(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	D = base.I64_extend_i32_s(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = base.I64_extend_i32_s(cI << (uint(n) % 32))
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ad = base.I64_extend_i32_s(bz << (uint(n) % 32))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	o = base.I64_extend_i32_s(cJ << (uint(n) % 32))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	K = base.I64_extend_i32_s(bA)
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	p = base.I64_extend_i32_s(cK << (uint(n) % 32))
	cL = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	cM = 19
	L = base.I64_extend_i32_s(cL * cM)
	bq = base.I64_extend_i32_s(cL)
	cN = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	bB = 38
	q = base.I64_extend_i32_s(cN * bB)
	bC = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	cn = base.I64_extend_i32_s(bC << (uint(n) % 32))
	br = base.I64_extend_i32_s(bz)
	aQ = base.I64_extend_i32_s(cI)
	aR = base.I64_extend_i32_s(bC * bB)
	co = base.I64_extend_i32_s(bC)
	eZ = o*C + aQ*aQ + p*D + aR*co + L*base.I64_extend_i32_s(bA<<(uint(n)%32)) + q*ad
	N = 33554432
	e0 = eZ + N
	O = 26
	e1 = o*D + ac*cm + br*p + L*cn + q*K + e0>>(uint(O)%64)
	aS = 16777216
	e2 = e1 + aS
	aT = 25
	e3 = C*cm + D*ac + ad*o + K*p + L*bq + q*cn + e2>>(uint(aT)%64)
	e4 = e3 + N
	aU = 4227858432
	jx = e3 - e4&aU
	*(*uint32)(unsafe.Add(a, uint32(b+264))) = uint32(jx)
	e5 = base.I64_extend_i32_s(cJ)
	cp = base.I64_extend_i32_s(bA * cM)
	cq = base.I64_extend_i32_s(cH << (uint(n) % 32))
	e6 = base.I64_extend_i32_s(cK)
	e7 = base.I64_extend_i32_s(bz*bB)*br + e6*e6 + cp*cq + C*aR + L*ac + o*q
	e8 = e7 + N
	e9 = ad*cp + p*e5 + D*aR + L*C + q*aQ + e8>>(uint(O)%64)
	fa = e9 + aS
	fb = p*aQ + o*e5 + cp*K + ad*aR + L*cq + q*C + fa>>(uint(aT)%64)
	fc = fb + N
	jy = fb - fc&aU
	*(*uint32)(unsafe.Add(a, uint32(b+248))) = uint32(jy)
	fd = ac*br + D*C + o*K + p*co + q*bq + e4>>(uint(O)%64)
	fe = fd + aS
	aV = 4261412864
	jz = fd - fe&aV
	*(*uint32)(unsafe.Add(a, uint32(b+268))) = uint32(jz)
	ff = p*cm + o*aQ + K*aR + L*ad + q*D + fc>>(uint(O)%64)
	fg = ff + aS
	jA = ff - fg&aV
	*(*uint32)(unsafe.Add(a, uint32(b+252))) = uint32(jA)
	fh = base.I64_extend_i32_s(cN)
	fi = K*ac + D*D + C*ad + o*cn + p*bq + q*fh + fe>>(uint(aT)%64)
	fj = fi + N
	jB = fi - fj&aU
	*(*uint32)(unsafe.Add(a, uint32(b+272))) = uint32(jB)
	fk = -67108864
	fl = eZ - e0&fk + fg>>(uint(aT)%64)
	fm = fl + N
	jC = e1 - e2&aV + int64(uint64(fm)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+260))) = uint32(jC)
	jD = fl - fm&aU
	*(*uint32)(unsafe.Add(a, uint32(b+256))) = uint32(jD)
	fn = C*K + br*cq + ac*co + o*bq + p*fh + fj>>(uint(O)%64)
	fo = fn + aS
	jE = fn - fo&aV
	*(*uint32)(unsafe.Add(a, uint32(b+276))) = uint32(jE)
	fp = e7 - e8&fk + fo>>(uint(aT)%64)*19
	fq = fp + N
	jF = e9 - fa&aV + int64(uint64(fq)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+244))) = uint32(jF)
	jG = fp - fq&aU
	*(*uint32)(unsafe.Add(a, uint32(b+240))) = uint32(jG)
	cO = b + 192
	Fn27483(m, cO, b+240, 24424880)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e = 1
	bD = gP - e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bD
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gQ + e
	cP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+276))
	cY = *(*int32)(unsafe.Add(a, uint32(b+204)))
	E = base.I64_extend_i32_s(cY << (uint(e) % 32))
	cr = base.I64_extend_i32_s(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(b+208)))
	F = base.I64_extend_i32_s(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(b+200)))
	ae = base.I64_extend_i32_s(c0 << (uint(e) % 32))
	bE = *(*int32)(unsafe.Add(a, uint32(b+212)))
	af = base.I64_extend_i32_s(bE << (uint(e) % 32))
	c1 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	r = base.I64_extend_i32_s(c1 << (uint(e) % 32))
	bF = *(*int32)(unsafe.Add(a, uint32(b+216)))
	P = base.I64_extend_i32_s(bF)
	c2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	s = base.I64_extend_i32_s(c2 << (uint(e) % 32))
	c3 = *(*int32)(unsafe.Add(a, uint32(b+224)))
	c4 = 19
	Q = base.I64_extend_i32_s(c3 * c4)
	bs = base.I64_extend_i32_s(c3)
	c5 = *(*int32)(unsafe.Add(a, uint32(b+228)))
	bG = 38
	t = base.I64_extend_i32_s(c5 * bG)
	bH = *(*int32)(unsafe.Add(a, uint32(b+220)))
	cs = base.I64_extend_i32_s(bH << (uint(e) % 32))
	bt = base.I64_extend_i32_s(bE)
	aW = base.I64_extend_i32_s(c0)
	aX = base.I64_extend_i32_s(bH * bG)
	ct = base.I64_extend_i32_s(bH)
	fr = r*E + aW*aW + s*F + aX*ct + Q*base.I64_extend_i32_s(bF<<(uint(e)%32)) + t*af
	R = 33554432
	fs = fr + R
	S = 26
	ft = r*F + ae*cr + bt*s + Q*cs + t*P + fs>>(uint(S)%64)
	aY = 16777216
	fu = ft + aY
	aZ = 25
	fv = E*cr + F*ae + af*r + P*s + Q*bs + t*cs + fu>>(uint(aZ)%64)
	fw = fv + R
	a0 = 4227858432
	jH = fv - fw&a0
	*(*uint32)(unsafe.Add(a, uint32(b+168))) = uint32(jH)
	fx = base.I64_extend_i32_s(c1)
	cu = base.I64_extend_i32_s(bF * c4)
	cv = base.I64_extend_i32_s(cZ << (uint(e) % 32))
	fy = base.I64_extend_i32_s(c2)
	fz = base.I64_extend_i32_s(bE*bG)*bt + fy*fy + cu*cv + E*aX + Q*ae + r*t
	fA = fz + R
	fB = af*cu + s*fx + F*aX + Q*E + t*aW + fA>>(uint(S)%64)
	fC = fB + aY
	fD = s*aW + r*fx + cu*P + af*aX + Q*cv + t*E + fC>>(uint(aZ)%64)
	fE = fD + R
	jI = fD - fE&a0
	*(*uint32)(unsafe.Add(a, uint32(b+152))) = uint32(jI)
	fF = ae*bt + F*E + r*P + s*ct + t*bs + fw>>(uint(S)%64)
	fG = fF + aY
	a1 = 4261412864
	jJ = fF - fG&a1
	*(*uint32)(unsafe.Add(a, uint32(b+172))) = uint32(jJ)
	fH = s*cr + r*aW + P*aX + Q*af + t*F + fE>>(uint(S)%64)
	fI = fH + aY
	jK = fH - fI&a1
	*(*uint32)(unsafe.Add(a, uint32(b+156))) = uint32(jK)
	fJ = base.I64_extend_i32_s(c5)
	fK = P*ae + F*F + E*af + r*cs + s*bs + t*fJ + fG>>(uint(aZ)%64)
	fL = fK + R
	jL = fK - fL&a0
	*(*uint32)(unsafe.Add(a, uint32(b+176))) = uint32(jL)
	fM = -67108864
	fN = fr - fs&fM + fI>>(uint(aZ)%64)
	fO = fN + R
	jM = ft - fu&a1 + int64(uint64(fO)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+164))) = uint32(jM)
	jN = fN - fO&a0
	*(*uint32)(unsafe.Add(a, uint32(b+160))) = uint32(jN)
	fP = E*P + bt*cv + ae*ct + r*bs + s*fJ + fL>>(uint(S)%64)
	fQ = fP + aY
	jO = fP - fQ&a1
	*(*uint32)(unsafe.Add(a, uint32(b+180))) = uint32(jO)
	fR = fz - fA&fM + fQ>>(uint(aZ)%64)*19
	fS = fR + R
	jP = fB - fC&a1 + int64(uint64(fS)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+148))) = uint32(jP)
	jQ = fR - fS&a0
	*(*uint32)(unsafe.Add(a, uint32(b+144))) = uint32(jQ)
	bI = b + 144
	Fn27483(m, bI, bI, b+192)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	A = 1
	G = base.I64_extend_i32_s(c6 << (uint(A) % 32))
	cw = base.I64_extend_i32_s(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b+160)))
	H = base.I64_extend_i32_s(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b+152)))
	ag = base.I64_extend_i32_s(c8 << (uint(A) % 32))
	bJ = *(*int32)(unsafe.Add(a, uint32(b+164)))
	ah = base.I64_extend_i32_s(bJ << (uint(A) % 32))
	c9 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	u = base.I64_extend_i32_s(c9 << (uint(A) % 32))
	bK = *(*int32)(unsafe.Add(a, uint32(b+168)))
	T = base.I64_extend_i32_s(bK)
	da = *(*int32)(unsafe.Add(a, uint32(bI)))
	v = base.I64_extend_i32_s(da << (uint(A) % 32))
	db = *(*int32)(unsafe.Add(a, uint32(b+176)))
	dc = 19
	U = base.I64_extend_i32_s(db * dc)
	bu = base.I64_extend_i32_s(db)
	dd = *(*int32)(unsafe.Add(a, uint32(b+180)))
	bL = 38
	w = base.I64_extend_i32_s(dd * bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b+172)))
	cx = base.I64_extend_i32_s(bM << (uint(A) % 32))
	bv = base.I64_extend_i32_s(bJ)
	a2 = base.I64_extend_i32_s(c8)
	a3 = base.I64_extend_i32_s(bM * bL)
	cy = base.I64_extend_i32_s(bM)
	fT = u*G + a2*a2 + v*H + a3*cy + U*base.I64_extend_i32_s(bK<<(uint(A)%32)) + w*ah
	V = 33554432
	fU = fT + V
	W = 26
	fV = u*H + ag*cw + bv*v + U*cx + w*T + fU>>(uint(W)%64)
	a4 = 16777216
	fW = fV + a4
	a5 = 25
	fX = G*cw + H*ag + ah*u + T*v + U*bu + w*cx + fW>>(uint(a5)%64)
	fY = fX + V
	a6 = 4227858432
	jR = fX - fY&a6
	*(*uint32)(unsafe.Add(a, uint32(l0+24))) = uint32(jR)
	fZ = base.I64_extend_i32_s(c9)
	cz = base.I64_extend_i32_s(bK * dc)
	cA = base.I64_extend_i32_s(c7 << (uint(A) % 32))
	f0 = base.I64_extend_i32_s(da)
	f1 = base.I64_extend_i32_s(bJ*bL)*bv + f0*f0 + cz*cA + G*a3 + U*ag + u*w
	f2 = f1 + V
	f3 = ah*cz + v*fZ + H*a3 + U*G + w*a2 + f2>>(uint(W)%64)
	f4 = f3 + a4
	f5 = v*a2 + u*fZ + cz*T + ah*a3 + U*cA + w*G + f4>>(uint(a5)%64)
	f6 = f5 + V
	jS = f5 - f6&a6
	*(*uint32)(unsafe.Add(a, uint32(l0+8))) = uint32(jS)
	f7 = ag*bv + H*G + u*T + v*cy + w*bu + fY>>(uint(W)%64)
	f8 = f7 + a4
	a7 = 4261412864
	jT = f7 - f8&a7
	*(*uint32)(unsafe.Add(a, uint32(l0+28))) = uint32(jT)
	f9 = v*cw + u*a2 + T*a3 + U*ah + w*H + f6>>(uint(W)%64)
	ga = f9 + a4
	jU = f9 - ga&a7
	*(*uint32)(unsafe.Add(a, uint32(l0+12))) = uint32(jU)
	gb = base.I64_extend_i32_s(dd)
	gc = T*ag + H*H + G*ah + u*cx + v*bu + w*gb + f8>>(uint(a5)%64)
	gd = gc + V
	jV = gc - gd&a6
	*(*uint32)(unsafe.Add(a, uint32(l0+32))) = uint32(jV)
	ge = -67108864
	gf = fT - fU&ge + ga>>(uint(a5)%64)
	gg = gf + V
	jW = fV - fW&a7 + int64(uint64(gg)>>(uint(W)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+20))) = uint32(jW)
	jX = gf - gg&a6
	*(*uint32)(unsafe.Add(a, uint32(l0+16))) = uint32(jX)
	gh = G*T + bv*cA + ag*cy + u*bu + v*gb + gd>>(uint(W)%64)
	gi = gh + a4
	jY = gh - gi&a7
	*(*uint32)(unsafe.Add(a, uint32(l0+36))) = uint32(jY)
	gj = f1 - f2&ge + gi>>(uint(a5)%64)*19
	gk = gj + V
	jZ = f3 - f4&a7 + int64(uint64(gk)>>(uint(W)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+4))) = uint32(jZ)
	j0 = gj - gk&a6
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(j0)
	Fn27483(m, l0, l0, b+192)
	a = m.M
	de = b + 240
	Fn27483(m, l0, l0, de)
	a = m.M
	Fn27485(m, l0, l0)
	a = m.M
	Fn27483(m, l0, l0, b+144)
	a = m.M
	Fn27483(m, l0, l0, de)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = 1
	I = base.I64_extend_i32_s(df << (uint(B) % 32))
	cB = base.I64_extend_i32_s(df)
	dg = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	J = base.I64_extend_i32_s(dg)
	dh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = base.I64_extend_i32_s(dh << (uint(B) % 32))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aj = base.I64_extend_i32_s(bN << (uint(B) % 32))
	di = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = base.I64_extend_i32_s(di << (uint(B) % 32))
	bO = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = base.I64_extend_i32_s(bO)
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = base.I64_extend_i32_s(dj << (uint(B) % 32))
	dk = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dl = 19
	Y = base.I64_extend_i32_s(dk * dl)
	bw = base.I64_extend_i32_s(dk)
	dm = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bP = 38
	z = base.I64_extend_i32_s(dm * bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cC = base.I64_extend_i32_s(bQ << (uint(B) % 32))
	bx = base.I64_extend_i32_s(bN)
	a8 = base.I64_extend_i32_s(dh)
	a9 = base.I64_extend_i32_s(bQ * bP)
	cD = base.I64_extend_i32_s(bQ)
	gl = x*I + a8*a8 + y*J + a9*cD + Y*base.I64_extend_i32_s(bO<<(uint(B)%32)) + z*aj
	Z = 33554432
	gm = gl + Z
	aa = 26
	gn = x*J + ai*cB + bx*y + Y*cC + z*X + gm>>(uint(aa)%64)
	ba = 16777216
	gp = gn + ba
	bb = 25
	gq = I*cB + J*ai + aj*x + X*y + Y*bw + z*cC + gp>>(uint(bb)%64)
	gr = gq + Z
	bc = 4227858432
	j1 = gq - gr&bc
	*(*uint32)(unsafe.Add(a, uint32(b+120))) = uint32(j1)
	gs = base.I64_extend_i32_s(di)
	cE = base.I64_extend_i32_s(bO * dl)
	cF = base.I64_extend_i32_s(dg << (uint(B) % 32))
	gt = base.I64_extend_i32_s(dj)
	gu = base.I64_extend_i32_s(bN*bP)*bx + gt*gt + cE*cF + I*a9 + Y*ai + x*z
	gv = gu + Z
	gw = aj*cE + y*gs + J*a9 + Y*I + z*a8 + gv>>(uint(aa)%64)
	gx = gw + ba
	gy = y*a8 + x*gs + cE*X + aj*a9 + Y*cF + z*I + gx>>(uint(bb)%64)
	gz = gy + Z
	j2 = gy - gz&bc
	*(*uint32)(unsafe.Add(a, uint32(b+104))) = uint32(j2)
	gA = ai*bx + J*I + x*X + y*cD + z*bw + gr>>(uint(aa)%64)
	gB = gA + ba
	bd = 4261412864
	j3 = gA - gB&bd
	*(*uint32)(unsafe.Add(a, uint32(b+124))) = uint32(j3)
	gC = y*cB + x*a8 + X*a9 + Y*aj + z*J + gz>>(uint(aa)%64)
	gD = gC + ba
	j4 = gC - gD&bd
	*(*uint32)(unsafe.Add(a, uint32(b+108))) = uint32(j4)
	gE = base.I64_extend_i32_s(dm)
	gF = X*ai + J*J + I*aj + x*cC + y*bw + z*gE + gB>>(uint(bb)%64)
	gG = gF + Z
	j5 = gF - gG&bc
	*(*uint32)(unsafe.Add(a, uint32(b+128))) = uint32(j5)
	gH = -67108864
	gI = gl - gm&gH + gD>>(uint(bb)%64)
	gJ = gI + Z
	j6 = gn - gp&bd + int64(uint64(gJ)>>(uint(aa)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+116))) = uint32(j6)
	j7 = gI - gJ&bc
	*(*uint32)(unsafe.Add(a, uint32(b+112))) = uint32(j7)
	gK = I*X + bx*cF + ai*cD + x*bw + y*gE + gG>>(uint(aa)%64)
	gL = gK + ba
	j8 = gK - gL&bd
	*(*uint32)(unsafe.Add(a, uint32(b+132))) = uint32(j8)
	gM = gu - gv&gH + gL>>(uint(bb)%64)*19
	gN = gM + Z
	j9 = gw - gx&bd + int64(uint64(gN)>>(uint(aa)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+100))) = uint32(j9)
	ka = gM - gN&bc
	*(*uint32)(unsafe.Add(a, uint32(b+96))) = uint32(ka)
	dn = b + 96
	Fn27483(m, dn, dn, b+192)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do - cX
	dp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp - cW
	dq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dq - cV
	dr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr - cU
	ds = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds - cT
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dt - cS
	du = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du - cR
	dv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv - cQ
	dw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw - cP
	dx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dx - bD
	dy = *(*int32)(unsafe.Add(a, uint32(b+80)))
	dz = *(*int32)(unsafe.Add(a, uint32(b+76)))
	bR = 24
	dA = *(*int32)(unsafe.Add(a, uint32(b+72)))
	dB = 20
	dC = *(*int32)(unsafe.Add(a, uint32(b+68)))
	bS = 16
	dD = *(*int32)(unsafe.Add(a, uint32(b+64)))
	dE = 12
	dF = *(*int32)(unsafe.Add(a, uint32(b+60)))
	bT = 8
	dG = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bU = 4
	dH = *(*int32)(unsafe.Add(a, uint32(b+52)))
	dI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bV = *(*int32)(unsafe.Add(a, uint32(b+84)))
	be = 19
	c = 25
	d = 26
	ak = ((dy+(dz+(dA+(dC+(dD+(dF+(dG+(dH+(dI+int32(uint32(bV*be+16777216)>>(uint(c)%32)))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32)+bV)>>(uint(c)%32)*be + dI
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ak)
	bf = 2
	gR = int32(uint32(ak) >> (uint(bS) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bf))) = uint8(gR)
	bW = 1
	gS = int32(uint32(ak) >> (uint(bT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bW))) = uint8(gS)
	bg = 5
	al = dH + ak>>(uint(d)%32)
	dJ = 14
	gT = int32(uint32(al) >> (uint(dJ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bg))) = uint8(gT)
	bh = 6
	gU = int32(uint32(al) >> (uint(bh) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bU))) = uint8(gU)
	am = 3
	gV = int32(uint32(ak)>>(uint(bR)%32))&am | al<<(uint(bf)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+am))) = uint8(gV)
	an = dG + al>>(uint(c)%32)
	bX = 13
	gW = int32(uint32(an) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bT))) = uint8(gW)
	dK = 7
	gX = int32(uint32(an) >> (uint(bg) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dK))) = uint8(gX)
	dL = 22
	gY = an<<(uint(am)%32) | int32(uint32(al&29360128)>>(uint(dL)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+bh))) = uint8(gY)
	dM = 11
	ao = dF + an>>(uint(d)%32)
	gZ = int32(uint32(ao) >> (uint(dM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dM))) = uint8(gZ)
	bY = 10
	g0 = int32(uint32(ao) >> (uint(am) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bY))) = uint8(g0)
	bZ = 21
	g1 = ao<<(uint(bg)%32) | int32(uint32(an&65011712)>>(uint(bZ)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(g1)
	dN = 15
	ap = dD + ao>>(uint(c)%32)
	b0 = 18
	g2 = int32(uint32(ap) >> (uint(b0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dN))) = uint8(g2)
	g3 = int32(uint32(ap) >> (uint(bY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dJ))) = uint8(g3)
	g4 = int32(uint32(ap) >> (uint(bf) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bX))) = uint8(g4)
	aq = dC + ap>>(uint(d)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+bS))) = uint8(aq)
	g5 = ap<<(uint(bh)%32) | int32(uint32(ao&33030144)>>(uint(be)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+dE))) = uint8(g5)
	g6 = int32(uint32(aq) >> (uint(bS) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+b0))) = uint8(g6)
	g7 = int32(uint32(aq) >> (uint(bT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(g7)
	ar = dA + aq>>(uint(c)%32)
	g8 = int32(uint32(ar) >> (uint(dN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bZ))) = uint8(g8)
	g9 = int32(uint32(ar) >> (uint(dK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dB))) = uint8(g9)
	ha = int32(uint32(aq)>>(uint(bR)%32))&bW | ar<<(uint(bW)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+be))) = uint8(ha)
	as = dz + ar>>(uint(d)%32)
	hb = int32(uint32(as) >> (uint(bX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+bR))) = uint8(hb)
	dO = 23
	hc = int32(uint32(as) >> (uint(bg) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+dO))) = uint8(hc)
	hd = as<<(uint(am)%32) | int32(uint32(ar&58720256)>>(uint(dO)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+dL))) = uint8(hd)
	at = dy + as>>(uint(c)%32)
	he = int32(uint32(at) >> (uint(dE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(he)
	hf = int32(uint32(at) >> (uint(bU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(hf)
	hg = at<<(uint(bU)%32) | int32(uint32(as&31457280)>>(uint(bZ)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(hg)
	bi = bV + at>>(uint(d)%32)
	hh = int32(uint32(bi) >> (uint(bY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+30))) = uint8(hh)
	hi = int32(uint32(bi) >> (uint(bf) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(hi)
	hj = int32(uint32(bi&33292288) >> (uint(b0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+31))) = uint8(hj)
	hk = bi<<(uint(bh)%32) | int32(uint32(at&66060288)>>(uint(dB)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(hk)
	dP = 0
	hl = m.G0
	f = hl - 16
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(dP)
	b1 = dP
a:
	bj = b + b1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	ho = hm | hn
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(ho)
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	hr = hp | hq
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(hr)
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bj+2))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	hu = hs | ht
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(hu)
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bj+3))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	hx = hv | hw
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(hx)
	dQ = b1 + 4
	if 32 != dQ {
		b1 = dQ
		goto a
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if int32(uint32(hy-1)>>31) == 0 {
		goto b
	}
c:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cd = 24
	ea = *(*int32)(unsafe.Add(a, uint32(l0+cd)))
	eb = 20
	ec = *(*int32)(unsafe.Add(a, uint32(l0+eb)))
	ce = 16
	ed = *(*int32)(unsafe.Add(a, uint32(l0+ce)))
	ee = 12
	ef = *(*int32)(unsafe.Add(a, uint32(l0+ee)))
	cf = 8
	eg = *(*int32)(unsafe.Add(a, uint32(l0+cf)))
	cg = 4
	eh = *(*int32)(unsafe.Add(a, uint32(l0+cg)))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ci = 19
	j = 25
	k = 26
	aD = ((d8+(d9+(ea+(ec+(ed+(ef+(eg+(eh+(ei+int32(uint32(ch*ci+16777216)>>(uint(j)%32)))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32)+ch)>>(uint(j)%32)*ci + ei
	*(*uint8)(unsafe.Add(a, uint32(b+288))) = uint8(aD)
	cj = 2
	ii = int32(uint32(aD) >> (uint(ce) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+290))) = uint8(ii)
	ej = 1
	ij = int32(uint32(aD) >> (uint(cf) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+289))) = uint8(ij)
	ck = 5
	aE = eh + aD>>(uint(k)%32)
	ik = int32(uint32(aE) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b+293))) = uint8(ik)
	cl = 6
	il = int32(uint32(aE) >> (uint(cl) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+292))) = uint8(il)
	bn = 3
	im = int32(uint32(aD)>>(uint(cd)%32))&bn | aE<<(uint(cj)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+291))) = uint8(im)
	aF = eg + aE>>(uint(j)%32)
	ek = 13
	in = int32(uint32(aF) >> (uint(ek) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+296))) = uint8(in)
	io = int32(uint32(aF) >> (uint(ck) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+295))) = uint8(io)
	ip = aF<<(uint(bn)%32) | int32(uint32(aE&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b+294))) = uint8(ip)
	aG = ef + aF>>(uint(k)%32)
	iq = int32(uint32(aG) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b+299))) = uint8(iq)
	el = 10
	ir = int32(uint32(aG) >> (uint(bn) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+298))) = uint8(ir)
	em = 21
	is = aG<<(uint(ck)%32) | int32(uint32(aF&65011712)>>(uint(em)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+297))) = uint8(is)
	aH = ed + aG>>(uint(j)%32)
	en = 18
	it = int32(uint32(aH) >> (uint(en) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+303))) = uint8(it)
	iu = int32(uint32(aH) >> (uint(el) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+302))) = uint8(iu)
	iv = int32(uint32(aH) >> (uint(cj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+301))) = uint8(iv)
	aI = ec + aH>>(uint(k)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+304))) = uint8(aI)
	iw = aH<<(uint(cl)%32) | int32(uint32(aG&33030144)>>(uint(ci)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+300))) = uint8(iw)
	ix = int32(uint32(aI) >> (uint(ce) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+306))) = uint8(ix)
	iy = int32(uint32(aI) >> (uint(cf) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+305))) = uint8(iy)
	aJ = ea + aI>>(uint(j)%32)
	iz = int32(uint32(aJ) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b+309))) = uint8(iz)
	iA = int32(uint32(aJ) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b+308))) = uint8(iA)
	iB = int32(uint32(aI)>>(uint(cd)%32))&ej | aJ<<(uint(ej)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+307))) = uint8(iB)
	aK = d9 + aJ>>(uint(k)%32)
	iC = int32(uint32(aK) >> (uint(ek) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+312))) = uint8(iC)
	iD = int32(uint32(aK) >> (uint(ck) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+311))) = uint8(iD)
	iE = aK<<(uint(bn)%32) | int32(uint32(aJ&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b+310))) = uint8(iE)
	aL = d8 + aK>>(uint(j)%32)
	iF = int32(uint32(aL) >> (uint(ee) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+315))) = uint8(iF)
	iG = int32(uint32(aL) >> (uint(cg) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+314))) = uint8(iG)
	iH = aL<<(uint(cg)%32) | int32(uint32(aK&31457280)>>(uint(em)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+313))) = uint8(iH)
	bo = ch + aL>>(uint(k)%32)
	iI = int32(uint32(bo) >> (uint(el) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+318))) = uint8(iI)
	iJ = int32(uint32(bo) >> (uint(cj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+317))) = uint8(iJ)
	iK = int32(uint32(bo&33292288) >> (uint(en) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+319))) = uint8(iK)
	iL = bo<<(uint(cl)%32) | int32(uint32(aL&66060288)>>(uint(eb)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+316))) = uint8(iL)
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+31))))
	if iM&1 == int32(uint32(iN)>>7) {
		goto d
	}
e:
	Fn27483(m, l0+120, l0, by)
	a = m.M
	ex = 0
f:
	m.G0 = b + 320
	return ex
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cX + do
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cW + dp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cV + dq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU + dr
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cT + ds
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cS + dt
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR + du
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cQ + dv
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP + dw
	b2 = bD + dx
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	dR = *(*int32)(unsafe.Add(a, uint32(b+32)))
	dS = *(*int32)(unsafe.Add(a, uint32(b+28)))
	b3 = 24
	dT = *(*int32)(unsafe.Add(a, uint32(b+b3)))
	dU = 20
	dV = *(*int32)(unsafe.Add(a, uint32(b+dU)))
	b4 = 16
	dW = *(*int32)(unsafe.Add(a, uint32(b+b4)))
	dX = 12
	dY = *(*int32)(unsafe.Add(a, uint32(b+dX)))
	b5 = 8
	dZ = *(*int32)(unsafe.Add(a, uint32(b+b5)))
	b6 = 4
	d0 = *(*int32)(unsafe.Add(a, uint32(b+b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	b8 = 19
	g = 25
	h = 26
	au = ((dR+(dS+(dT+(dV+(dW+(dY+(dZ+(d0+(b2+int32(uint32(b7*b8+16777216)>>(uint(g)%32)))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+b7)>>(uint(g)%32)*b8 + b2
	*(*uint8)(unsafe.Add(a, uint32(b+288))) = uint8(au)
	b9 = 2
	hz = int32(uint32(au) >> (uint(b4) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+290))) = uint8(hz)
	d1 = 1
	hA = int32(uint32(au) >> (uint(b5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+289))) = uint8(hA)
	ca = 5
	av = d0 + au>>(uint(h)%32)
	hB = int32(uint32(av) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b+293))) = uint8(hB)
	cb = 6
	hC = int32(uint32(av) >> (uint(cb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+292))) = uint8(hC)
	bk = 3
	hD = int32(uint32(au)>>(uint(b3)%32))&bk | av<<(uint(b9)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+291))) = uint8(hD)
	aw = dZ + av>>(uint(g)%32)
	d2 = 13
	hE = int32(uint32(aw) >> (uint(d2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+296))) = uint8(hE)
	hF = int32(uint32(aw) >> (uint(ca) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+295))) = uint8(hF)
	hG = aw<<(uint(bk)%32) | int32(uint32(av&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b+294))) = uint8(hG)
	ax = dY + aw>>(uint(h)%32)
	hH = int32(uint32(ax) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b+299))) = uint8(hH)
	d3 = 10
	hI = int32(uint32(ax) >> (uint(bk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+298))) = uint8(hI)
	d4 = 21
	hJ = ax<<(uint(ca)%32) | int32(uint32(aw&65011712)>>(uint(d4)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+297))) = uint8(hJ)
	ay = dW + ax>>(uint(g)%32)
	d5 = 18
	hK = int32(uint32(ay) >> (uint(d5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+303))) = uint8(hK)
	hL = int32(uint32(ay) >> (uint(d3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+302))) = uint8(hL)
	hM = int32(uint32(ay) >> (uint(b9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+301))) = uint8(hM)
	az = dV + ay>>(uint(h)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+304))) = uint8(az)
	hN = ay<<(uint(cb)%32) | int32(uint32(ax&33030144)>>(uint(b8)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+300))) = uint8(hN)
	hO = int32(uint32(az) >> (uint(b4) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+306))) = uint8(hO)
	hP = int32(uint32(az) >> (uint(b5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+305))) = uint8(hP)
	aA = dT + az>>(uint(g)%32)
	hQ = int32(uint32(aA) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b+309))) = uint8(hQ)
	hR = int32(uint32(aA) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b+308))) = uint8(hR)
	hS = int32(uint32(az)>>(uint(b3)%32))&d1 | aA<<(uint(d1)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+307))) = uint8(hS)
	aB = dS + aA>>(uint(h)%32)
	hT = int32(uint32(aB) >> (uint(d2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+312))) = uint8(hT)
	hU = int32(uint32(aB) >> (uint(ca) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+311))) = uint8(hU)
	hV = aB<<(uint(bk)%32) | int32(uint32(aA&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b+310))) = uint8(hV)
	aC = dR + aB>>(uint(g)%32)
	hW = int32(uint32(aC) >> (uint(dX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+315))) = uint8(hW)
	hX = int32(uint32(aC) >> (uint(b6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+314))) = uint8(hX)
	hY = aC<<(uint(b6)%32) | int32(uint32(aB&31457280)>>(uint(d4)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+313))) = uint8(hY)
	bl = b7 + aC>>(uint(h)%32)
	hZ = int32(uint32(bl) >> (uint(d3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+318))) = uint8(hZ)
	h0 = int32(uint32(bl) >> (uint(b9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+317))) = uint8(h0)
	h1 = int32(uint32(bl&33292288) >> (uint(d5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+319))) = uint8(h1)
	h2 = bl<<(uint(cb)%32) | int32(uint32(aC&66060288)>>(uint(dU)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+316))) = uint8(h2)
	d6 = 0
	h3 = m.G0
	i = h3 - 16
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(d6)
	cc = d6
g:
	bm = b + 288 + cc
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	h6 = h4 | h5
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(h6)
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	h9 = h7 | h8
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(h9)
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bm+2))))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	ic = ia | ib
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(ic)
	id = int32(*(*uint8)(unsafe.Add(a, uint32(bm+3))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	ig = id | ie
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(ig)
	d7 = cc + 4
	if 32 != d7 {
		cc = d7
		goto g
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	if int32(uint32(ih-1)>>31) == 0 {
		ex = -1
		goto f
	}
	Fn27483(m, l0, l0, 24424928)
	a = m.M
	goto c
d:
	l = 0
	iO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l - iO
	eo = l0 + 36
	iP = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = l - iP
	ep = l0 + 32
	iQ = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = l - iQ
	eq = l0 + 28
	iR = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = l - iR
	er = l0 + 24
	iS = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = l - iS
	es = l0 + 20
	iT = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = l - iT
	et = l0 + 16
	iU = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = l - iU
	eu = l0 + 12
	iV = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = l - iV
	ev = l0 + 8
	iW = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = l - iW
	ew = l0 + 4
	iX = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = l - iX
	goto e
}
func Fn27693(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var T, c, p, U, V, W, X, q, Y, Z, aa, ab, ac, ad, r, ae int32
	var af, s, t, u, b, v, j, ag, w, ah, x, g, e, y, ai, aj int32
	var z, k, A, ak, h, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var B, aw, ax, ay, az, C, aA, aB, d int32
	var D, E, F, i, G, aC, H, l, I, J, K, aD, aE, aF, aG, aH int64
	var aI, n, aJ, L, N, aK, O, P, Q, o, R, S, f int64
	_ = al
	T = m.G0
	c = T - 48
	m.G0 = c
	if l4 == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if U == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if V == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if W == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if X != 0 {
		goto m
	}
e:
	q = 0
	if l5 != 0 {
		goto n
	}
o:
	d = q
a:
	m.G0 = c + 48
	return d
l:
	p = 0
	if l5 != 0 {
		goto p
	}
q:
	d = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto q
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if Y == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if ab == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if ac == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	if ad != 0 {
		goto g
	}
c:
	r = 0
	if l5 != 0 {
		goto r
	}
s:
	d = r
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto o
g:
	if l0 != 0 {
		goto t
	}
	if l1 != 0 {
		goto h
	}
	t = 0
	if l5 != 0 {
		goto u
	}
v:
	d = t
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto s
h:
	if l2 < 0 {
		goto w
	}
	b = Fn28044(m, 176)
	a = m.M
	if b == 0 {
		goto x
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l0 == j {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	w = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w != 0 {
		goto i
	}
	x = 0
	if l5 != 0 {
		goto y
	}
z:
	Fn28045(m, b)
	a = m.M
	d = x
	goto a
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if ae != 0 {
		goto A
	}
B:
	s = 0
	if l5 != 0 {
		goto C
	}
D:
	d = s
	goto a
A:
	af = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	if af != 0 {
		goto h
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto D
u:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto v
w:
	u = 0
	if l5 != 0 {
		goto E
	}
F:
	d = u
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto F
x:
	v = 0
	if l5 != 0 {
		goto G
	}
H:
	d = v
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto H
i:
	D = 0
	if D < l3 {
		goto I
	}
	E = D
J:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = b + 32
	F = -1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if G != 0 {
		goto K
	}
L:
	e = b + 120
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	y = b + 96
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = 85899345927
	aj = m.G0
	z = aj - 16
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	k = c
	l = int64(1) << (uint(base.I64_extend_i32_u(int32(14))) % 64)
M:
	A = k + 4
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	I = int64(*(*int32)(unsafe.Add(a, uint32(k))))
	if 0 <= I {
		k = A
		l = l | int64(1)<<(uint(I)%64)
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | 63
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	ak = m.G0
	h = ak - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = J
	K = 1000000000
	al = Fn27780(m, 0, K, h+8)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aE = base.I64_div_u_s(aD, K)
	m.G0 = h + 16
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aE
	an = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, b, c+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	if ao == 0 {
		goto N
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ar == 0 {
		goto O
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if n&16 == 0 {
		goto P
	}
	N = n
Q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if av == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16639
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if uint64(O) < uint64(P+Q) {
		goto S
	}
	o = 540927
	if P != 0 {
		f = o
		goto b
	}
	if l3 != -2 {
		goto T
	}
U:
	if l2 != 0 {
		f = o
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ax == 0 {
		f = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if ay != 0 {
		goto V
	}
	S = 540927
W:
	f = S
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | 262144
	az = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if az == 0 {
		goto j
	}
	if f&256 == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | 393216
j:
	C = Fn27701(m, 18431, b, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto f
	}
	if C != 0 {
		d = C
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn28045(m, aB)
	a = m.M
k:
	Fn28045(m, b)
	a = m.M
	d = 0
	goto a
f:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto z
I:
	E = l3
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC | 4
	goto L
N:
	if l5 != 0 {
		goto X
	}
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn28045(m, aq)
	a = m.M
	goto k
X:
	aF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aF
	goto Y
O:
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if as == 0 {
		goto d
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if aG != 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if aH != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if at == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65535
	if e != 0 {
		goto Z
	}
aa:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f = aI
	goto b
d:
	if e != 0 {
		goto ab
	}
ac:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn28045(m, au)
	a = m.M
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto ac
P:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	L = n | 16
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = L
	goto Q
R:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f = aK | 524288
	goto b
S:
	B = 0
	if l5 != 0 {
		goto ad
	}
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn28045(m, aw)
	a = m.M
	Fn28045(m, b)
	a = m.M
	d = B
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto ae
T:
	R = O - Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N | 4
	goto U
V:
	S = 589823
	goto W
}
